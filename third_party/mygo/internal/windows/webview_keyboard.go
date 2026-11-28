//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"syscall"

	"github.com/egoist/mygo/internal/platform"
)

// WebView2's accelerator event omits character keys and Shift. A low-level
// hook, installed only while embedded web views exist, offers physical keys
// to the native window's capture before the browser receives them. Windows
// calls it on the installing UI thread. No key data is logged or persisted.
var (
	webViewKeyboardHookHandle  uintptr
	webViewKeyboardCallback    uintptr // syscall callbacks are allocated once
	webViewKeyboardViews       int
	webViewKeyboardDispatching bool
)

const whKeyboardLL = 13

// keyboardLL is KBDLLHOOKSTRUCT. Its scan code and extended flag, never the
// current layout or virtual key, determine Code.
type keyboardLL struct {
	virtualKey, scanCode, flags, time uint32
	extraInfo                         uintptr
}

type webViewKeyCapture struct {
	composing bool // trusted isolated-world IME state, not native UI state
	// held is transient press state for Repeat and matching consumed keyups.
	held map[platform.KeyCode]bool
	// latest lets the old unhandled-key route skip a second global capture.
	// It is cleared when the page loses focus, rather than kept as history.
	latest [256]bool
}

func (w *window) attachKeyboardCapture() error {
	if webViewKeyboardHookHandle == 0 {
		if webViewKeyboardCallback == 0 {
			webViewKeyboardCallback = syscall.NewCallback(webViewKeyboardHook)
		}
		h, _, err := procSetWindowsHookExW.Call(whKeyboardLL, webViewKeyboardCallback, instance(), 0)
		if h == 0 {
			return fmt.Errorf("mygo: capturing embedded web view keys: %w", err)
		}
		webViewKeyboardHookHandle = h
	}
	w.keyCapture = &webViewKeyCapture{held: make(map[platform.KeyCode]bool)}
	webViewKeyboardViews++
	return nil
}

func (w *window) detachKeyboardCapture() {
	if w.keyCapture == nil {
		return
	}
	w.blurKeyboardCapture()
	w.keyCapture = nil
	webViewKeyboardViews--
	if webViewKeyboardViews == 0 && webViewKeyboardHookHandle != 0 {
		if ok, _, _ := procUnhookWindowsHookEx.Call(webViewKeyboardHookHandle); ok != 0 {
			webViewKeyboardHookHandle = 0
		}
	}
}

func (w *window) blurKeyboardCapture() {
	if w.keyCapture == nil {
		return
	}
	notify := w.focused || len(w.keyCapture.held) != 0
	w.setWebViewComposing(false)
	clear(w.keyCapture.held)
	clear(w.keyCapture.latest[:])
	if notify && w.host != nil && !w.host.closed && w.host.surface != nil {
		w.host.surface.send(platform.SurfaceEvent{Kind: platform.SurfaceBlur, WebView: w})
	}
}

// setWebViewComposing sends only a state transition, so composition start
// resets a partial chord/recording without exposing any IME text.
func (w *window) setWebViewComposing(composing bool) {
	state := w.keyCapture
	if state == nil || state.composing == composing {
		return
	}
	state.composing = composing
	clear(state.held)
	clear(state.latest[:])
	if w.host != nil && !w.host.closed && w.host.surface != nil {
		w.host.surface.send(platform.SurfaceEvent{Kind: platform.WebViewComposition, WebView: w, Composing: composing})
	}
}

func webViewKeyboardHook(code, message, data uintptr) uintptr {
	next := func() uintptr {
		r, _, _ := procCallNextHookEx.Call(0, code, message, data)
		return r
	}
	if int32(code) < 0 || webViewKeyboardDispatching || theBackend == nil || theBackend.exiting {
		return next()
	}
	if message != wmKeyDown && message != wmSysKeyDown && message != wmKeyUp && message != wmSysKeyUp {
		return next()
	}
	// Filter before even reading KBDLLHOOKSTRUCT. An exact HWND registry
	// match excludes other processes, their pages and all unrelated windows.
	foreground, _, _ := procGetForegroundWindow.Call()
	host := theBackend.windows[foreground]
	if host == nil || host.closed || host.hidden || host.surface == nil || host.inMenu || host.menusHaveKeyboard {
		return next()
	}
	view := host.focusedWebView()
	if view == nil || !view.shown || view.controller == 0 || view.keyCapture == nil || view.keyCapture.composing {
		return next()
	}
	key := (*keyboardLL)(native(data))
	up := message == wmKeyUp || message == wmSysKeyUp
	lp := uintptr(key.scanCode&0xff) << 16
	if key.flags&1 != 0 { // LLKHF_EXTENDED -> key message's extended flag
		lp |= 1 << 24
	}
	position := keyCode(uintptr(key.virtualKey), lp)
	state := view.keyCapture
	if key.virtualKey < uint32(len(state.latest)) && !up {
		state.latest[key.virtualKey] = false
	}
	if position == platform.CodeUnknown || key.scanCode > 0xff {
		return next() // missing/unknown scan codes are never guessed from VK
	}
	modifiers := webViewKeyboardModifiers(state, position, up)
	_, physical, _ := keyAndPosition(uintptr(key.virtualKey), lp, up, modifiers)
	if key.virtualKey < uint32(len(state.latest)) {
		state.latest[key.virtualKey] = true
	}
	consumed, held := state.held[position]
	kind := platform.RawKeyPressed
	if up {
		kind = platform.RawKeyReleased
		delete(state.held, position)
	} else {
		state.held[position] = consumed
	}
	webViewKeyboardDispatching = true
	taken := host.surface.send(platform.SurfaceEvent{
		Kind: kind, Key: vkKey(uintptr(key.virtualKey)), PhysicalKey: physical,
		Code: position, Mods: modifiers, Repeat: !up && held, WebView: view,
	})
	webViewKeyboardDispatching = false
	if !up && !held && view.keyCapture == state {
		// A consumed press keeps its repeats and release out of the page.
		if _, stillHeld := state.held[position]; stillHeld {
			state.held[position] = consumed || taken
		}
	}
	if consumed || !up && taken {
		return 1
	}
	return next()
}

// A low-level hook runs before the current key updates asynchronous key
// state. Read the other keys' state and apply this modifier transition by
// physical side, so releasing left Ctrl keeps a held right Ctrl active.
func webViewKeyboardModifiers(state *webViewKeyCapture, current platform.KeyCode, up bool) platform.Modifiers {
	down := func(vk uintptr, code platform.KeyCode) bool {
		if code == current {
			return !up
		}
		if _, held := state.held[code]; held {
			return true // a consumed modifier may not update system key state
		}
		r, _, _ := procGetAsyncKeyState.Call(vk)
		return r&0x8000 != 0
	}
	var m platform.Modifiers
	if down(0xa0, platform.CodeShiftLeft) || down(0xa1, platform.CodeShiftRight) {
		m |= platform.ModShift
	}
	if down(0xa2, platform.CodeControlLeft) || down(0xa3, platform.CodeControlRight) {
		m |= platform.ModCtrl
	}
	if down(0xa4, platform.CodeAltLeft) || down(0xa5, platform.CodeAltRight) {
		m |= platform.ModAlt
	}
	if down(vkLWin, platform.CodeSuperLeft) || down(vkRWin, platform.CodeSuperRight) {
		m |= platform.ModSuper
	}
	return m
}
