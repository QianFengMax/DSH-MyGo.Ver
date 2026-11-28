//go:build windows && (amd64 || arm64)

package windows

import (
	"errors"
	"slices"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

// MoveWebView reparents the existing composition controller. Each surface owns
// a DirectComposition device, so its visuals cannot move with the page.
// Build a new visual pair on the destination device, switching only the
// controller's parent and root; never recreate or navigate the page.
func MoveWebView(view platform.WebView, dst platform.Surface) error {
	w, sourceOK := view.(*window)
	s, targetOK := dst.(*surface)
	if !sourceOK || !targetOK || s.w.b != w.b {
		return platform.ErrUnsupported
	}
	if w.closed || w.host == nil || w.host.closed || s.w.closed {
		return errDestroyed
	}
	if w.host == s.w {
		return nil
	}
	if err := s.ensureWebLayer(); err != nil {
		return err
	}
	var clip, visual uintptr
	if hr := comCall(s.layer.dcomp, dcompDevCreateVisual, uintptr(unsafe.Pointer(&clip))); failed(hr) {
		return hresultError("IDCompositionDevice::CreateVisual", hr)
	}
	if hr := comCall(s.layer.dcomp, dcompDevCreateVisual, uintptr(unsafe.Pointer(&visual))); failed(hr) {
		release(clip)
		return hresultError("IDCompositionDevice::CreateVisual", hr)
	}
	adopted := false
	defer func() {
		if !adopted {
			release(visual)
			release(clip)
		}
	}()
	if hr := comCall(clip, dcompVisualAddVisual, visual, 1, 0); failed(hr) {
		return hresultError("IDCompositionVisual::AddVisual", hr)
	}
	old := w.host.surface
	visible := w.shown && !w.host.hidden
	focused := w.focused
	if w.controller != 0 {
		// Roll back native attachment before releasing the tentative visuals
		// if any part of the controller switch fails. Ownership changes only
		// once the native switch has completed.
		rollback := func(cause error) error {
			if hr := comCall(w.controller, ctlPutParentWindow, old.hwnd); failed(hr) {
				cause = errors.Join(cause, hresultError("restoring WebView2 parent", hr))
			}
			if hr := comCall(w.comp, compPutRootVisualTarget, w.webVis); failed(hr) {
				cause = errors.Join(cause, hresultError("restoring WebView2 visual", hr))
			}
			comCall(w.controller, ctlPutIsVisible, boolArg(visible))
			return cause
		}
		if hr := comCall(w.controller, ctlPutIsVisible, 0); failed(hr) {
			return hresultError("ICoreWebView2Controller::put_IsVisible", hr)
		}
		if hr := comCall(w.comp, compPutRootVisualTarget, 0); failed(hr) {
			comCall(w.controller, ctlPutIsVisible, boolArg(visible))
			return hresultError("ICoreWebView2CompositionController::put_RootVisualTarget", hr)
		}
		if hr := comCall(w.controller, ctlPutParentWindow, s.hwnd); failed(hr) {
			return rollback(hresultError("ICoreWebView2Controller::put_ParentWindow", hr))
		}
		if hr := comCall(w.comp, compPutRootVisualTarget, visual); failed(hr) {
			return rollback(hresultError("ICoreWebView2CompositionController::put_RootVisualTarget", hr))
		}
	}
	// Key capture resolves the current host dynamically. Keep its hook, but
	// clear pressed keys, composition, pointer capture and the old drag.
	w.blurKeyboardCapture()
	w.focused = false
	if focused {
		procSetFocus.Call(old.hwnd)
	}
	if old.webHover == w {
		old.mouseLeft()
	}
	if old.webCapture == w {
		old.webCapture = nil
		procReleaseCapture.Call()
	}
	if t := dropTargets[old.dropTarget]; t != nil && t.page == w {
		t.leavePage()
	}
	old.placed = slices.DeleteFunc(old.placed, func(p platform.WebViewPlacement) bool { return p.WebView == platform.WebView(w) })
	if i := slices.Index(old.stacked, w); i >= 0 {
		comCall(old.layer.root, dcompVisualRemoveVisual, w.clipVis)
		old.stacked = slices.Delete(slices.Clone(old.stacked), i, i+1)
		old.layer.commit()
	}
	w.host.webViews = slices.DeleteFunc(w.host.webViews, func(v *window) bool { return v == w })
	release(w.corners)
	release(w.effect)
	release(w.webVis)
	release(w.clipVis)
	w.corners, w.effect = 0, 0
	w.clipVis, w.webVis = clip, visual
	w.placement = platform.WebViewPlacement{}
	w.pageAt, w.pageScale = [2]float32{}, [2]float32{}
	w.shown, w.host = false, s.w
	s.w.webViews = append(s.w.webViews, w)
	adopted = true
	if w.controller != 0 {
		comCall(w.controller, ctlNotifyParentWindowPositionChanged)
	}
	procInvalidateRectW.Call(old.hwnd, 0, 0)
	procInvalidateRectW.Call(s.hwnd, 0, 0)
	return nil
}
