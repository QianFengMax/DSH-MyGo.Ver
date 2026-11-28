package app

import (
	platformshell "dsh-mygo/internal/platform/shell"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Keep the native calls at this boundary so every application entry point uses
// the same fallback and tests can exercise failures without opening a browser.
var (
	externalURLNative  = mygo.Shell.OpenExternal
	externalPathNative = mygo.Shell.OpenPath
	externalFallback   = openExternalFallback
)

func openExternalURL(target string) error {
	return openExternalUsing(target, externalURLNative, externalFallback)
}

func openExternalPath(target string) error {
	return openExternalUsing(target, externalPathNative, externalFallback)
}

func openExternalUsing(target string, native, fallback func(string) error) error {
	return platformshell.OpenUsing(target, native, fallback)
}

func openExternalFallback(target string) error { return platformshell.OpenFallback(target) }

// externalLinkButton keeps all native UI links on the same checked opener as
// Markdown and account links. ButtonBase also preserves mouse and keyboard
// activation without letting ui.Link bypass the application's fallback.
func externalLinkButton(c *ui.Context, label, target string, configure func(ui.Element) ui.Element, failed func(error)) ui.Element {
	button := ui.ButtonBase(c).Label(label).Cursor(ui.CursorPointer)
	if configure != nil {
		button = configure(button)
	}
	button.Children(func() { appText(c, label).FillWidth().MinWidth(0).Wrap() })
	if button.Clicked() {
		if err := openExternalURL(target); err != nil && failed != nil {
			failed(err)
		}
	}
	return button
}
