package main

import (
	"errors"
	"fmt"
	"strings"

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
	if strings.TrimSpace(target) == "" || strings.ContainsRune(target, 0) {
		return errors.New("无法打开空地址或包含空字符的地址")
	}
	nativeErr := tryExternalOpen(native, target)
	if nativeErr == nil {
		return nil
	}
	if fallbackErr := tryExternalOpen(fallback, target); fallbackErr != nil {
		return fmt.Errorf("无法打开系统默认应用：%w", errors.Join(
			fmt.Errorf("native: %w", nativeErr),
			fmt.Errorf("fallback: %w", fallbackErr),
		))
	}
	return nil
}

func tryExternalOpen(open func(string) error, target string) (err error) {
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf("external opener panicked: %v", failure)
		}
	}()
	return open(target)
}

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
