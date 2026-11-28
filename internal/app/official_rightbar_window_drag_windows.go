package app

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"github.com/egoist/mygo"
)

var (
	rightbarDragUser32     = syscall.NewLazyDLL("user32.dll")
	rightbarDragComctl32   = syscall.NewLazyDLL("comctl32.dll")
	rightbarSetSubclass    = rightbarDragComctl32.NewProc("SetWindowSubclass")
	rightbarRemoveSubclass = rightbarDragComctl32.NewProc("RemoveWindowSubclass")
	rightbarDefSubclass    = rightbarDragComctl32.NewProc("DefSubclassProc")
	rightbarGetCursorPos   = rightbarDragUser32.NewProc("GetCursorPos")
	rightbarScreenToClient = rightbarDragUser32.NewProc("ScreenToClient")
	rightbarGetClientRect  = rightbarDragUser32.NewProc("GetClientRect")
	rightbarGetDpi         = rightbarDragUser32.NewProc("GetDpiForWindow")
	rightbarGetKey         = rightbarDragUser32.NewProc("GetAsyncKeyState")
	// One callback per process; per-window state stays on the native UI thread.
	rightbarDragCallback uintptr
	rightbarDragOnce     sync.Once
	rightbarDragWindows  = map[uintptr]*rightbarNativeDrag{}
)

const rightbarReturnSubclassID = 0x44534852

type rightbarNativeDrag struct {
	window *rightbarNativeWindow
	move   rightbarWindowMove
}

type rightbarNativePoint struct{ x, y int32 }
type rightbarNativeRect struct{ left, top, right, bottom int32 }

func (w *rightbarNativeWindow) installReturnDrag() (func(), error) {
	rightbarDragOnce.Do(func() { rightbarDragCallback = syscall.NewCallback(rightbarReturnWindowProc) })
	hwnd := w.window.NativeHandle()
	state := &rightbarNativeDrag{window: w}
	rightbarDragWindows[hwnd] = state
	ok, _, err := rightbarSetSubclass.Call(hwnd, rightbarDragCallback, rightbarReturnSubclassID, 0)
	if ok == 0 {
		delete(rightbarDragWindows, hwnd)
		return nil, fmt.Errorf("enable sidebar window drag: %w", err)
	}
	return func() {
		w.setReturnHover(false)
		if rightbarDragWindows[hwnd] != state {
			return
		}
		delete(rightbarDragWindows, hwnd)
		rightbarRemoveSubclass.Call(hwnd, rightbarDragCallback, rightbarReturnSubclassID)
	}, nil
}

// The dragged HWND covers the pointer, so hit-test the main client coordinates
// rather than WindowFromPoint. Bounds are physical pixels at the main DPI;
// ScreenToClient handles monitors to the left and mixed display scales.
func (w *rightbarNativeWindow) returnDropInsideMain() bool {
	main := w.app.window
	if w.closing || main == nil || main.IsDestroyed() || !main.IsVisible() || main.IsMinimized() {
		return false
	}
	hwnd := main.NativeHandle()
	point, rect := rightbarNativePoint{}, rightbarNativeRect{}
	if ok, _, _ := rightbarGetCursorPos.Call(uintptr(unsafe.Pointer(&point))); ok == 0 {
		return false
	}
	if ok, _, _ := rightbarScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&point))); ok == 0 {
		return false
	}
	if ok, _, _ := rightbarGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
		return false
	}
	dpi, _, _ := rightbarGetDpi.Call(hwnd)
	if dpi == 0 {
		dpi = 96
	}
	return point.x >= rect.left && point.x < rect.right && point.y >= int32(40*dpi/96) && point.y < rect.bottom
}

func rightbarReturnWindowProc(hwnd, message, wp, lp, id, data uintptr) uintptr {
	state := rightbarDragWindows[hwnd]
	if state == nil {
		result, _, _ := rightbarDefSubclass.Call(hwnd, message, wp, lp)
		return result
	}
	w := state.window
	switch message {
	case 0x0231: // WM_ENTERSIZEMOVE: also sent for resizing; WM_MOVING opts in.
		state.move.begin(w.window.Bounds())
	case 0x0216: // WM_MOVING
		if state.move.active {
			state.move.moved = true
			w.setReturnHover(w.returnDropInsideMain())
		}
	case 0x001f: // WM_CANCELMODE
		state.move.canceled = true
		w.setReturnHover(false)
	case 0x0100, 0x0104: // WM_KEYDOWN / WM_SYSKEYDOWN
		if wp == 0x1b {
			state.move.canceled = true
			w.setReturnHover(false)
		}
	case 0x0082: // WM_NCDESTROY
		w.setReturnHover(false)
		delete(rightbarDragWindows, hwnd)
		rightbarRemoveSubclass.Call(hwnd, rightbarDragCallback, rightbarReturnSubclassID)
	}
	result, _, _ := rightbarDefSubclass.Call(hwnd, message, wp, lp)
	if message == 0x0232 { // WM_EXITSIZEMOVE: wait for release, never dock during move.
		escape, _, _ := rightbarGetKey.Call(0x1b)
		if escape&0x8000 != 0 {
			state.move.canceled = true
		}
		moved := state.move.finish(w.window.Bounds())
		inside := moved && w.returnDropInsideMain()
		w.setReturnHover(false)
		if inside {
			// Native window destruction and WebView reparenting must wait until this
			// native message callback has unwound. The retained owner never changes.
			go mygo.RunOnMain(func() {
				if !w.closing && w.app.window != nil && !w.app.window.IsDestroyed() {
					w.dock()
				}
			})
		}
	}
	return result
}
