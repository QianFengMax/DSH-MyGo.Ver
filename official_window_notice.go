package main

import (
	"github.com/egoist/mygo/ui"
)

// beginBackgroundNotice opens the one process-wide first-hide decision. It is
// deliberately separate from the native window callback so the decision is
// rendered by the themed application surface and remains cancelable by Escape
// or the dialog backdrop.
func (w *windowChrome) beginBackgroundNotice(stateDir string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.backgroundAcknowledged || w.hidePending {
		return false
	}
	w.hidePending = true
	w.backgroundStateDir = stateDir
	return true
}

// backgroundNotice returns a consistent snapshot for one view pass.
func (w *windowChrome) backgroundNotice() (open bool, stateDir string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.hidePending, w.backgroundStateDir
}

// cancelBackgroundNotice leaves the window and all running work untouched.
func (w *windowChrome) cancelBackgroundNotice() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.hidePending {
		return false
	}
	w.hidePending = false
	w.backgroundStateDir = ""
	return true
}

// confirmBackgroundNotice consumes the one open decision. The caller records
// the marker only after this returns true, so cancellation can never write it.
func (w *windowChrome) confirmBackgroundNotice() (stateDir string, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.hidePending || w.backgroundAcknowledged {
		return "", false
	}
	stateDir = w.backgroundStateDir
	w.hidePending = false
	w.backgroundStateDir = ""
	w.backgroundAcknowledged = true
	return stateDir, true
}

// backgroundNoticeView is the themed first-hide confirmation. Keep this hook
// at the end of desktop.view, after all shell and WebView surfaces, so the
// modal backdrop covers browser WebViews as well as native UI.
func (a *desktop) backgroundNoticeView(c *ui.Context) {
	open, _ := shellWindow.backgroundNotice()
	if !open {
		return
	}
	visible := true
	confirmed := false
	locale := a.nativeLocale()
	ui.DialogBase(c.Key("background-close-notice"), &visible, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .52))
		panel.Column().Width(440).MaxWidth(440).Padding(24).Gap(14).Radius(16).
			Background(c.Theme().Surface).Border(.5, c.Theme().Border).
			Label(desktopProductName).Children(func() {
			appText(c, desktopProductName).FontSize(18).FontWeight(600).FillWidth()
			appText(c, nativeDesktopText(locale, "backgroundNoticeBody")).FontSize(13).
				FixedLineHeight(20).TextColor(c.Theme().TextMuted).FillWidth().Wrap()
			ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
				// The official notice has one acknowledgement action. Escape,
				// backdrop click, and the window close path all cancel it.
				if ui.PrimaryButton(c, nativeDesktopText(locale, "backgroundNoticeConfirm")).AutoFocus().Clicked() {
					confirmed = true
					visible = false
				}
			})
		})
	})
	if visible {
		return
	}
	if !confirmed {
		shellWindow.cancelBackgroundNotice()
		return
	}
	dir, ok := shellWindow.confirmBackgroundNotice()
	if !ok {
		return
	}
	// A failed marker write only affects the next launch; the current run was
	// already acknowledged and must hide exactly once.
	_ = recordBackgroundCloseConfirmed(dir)
	if a.window != nil {
		a.window.Hide()
	}
}
