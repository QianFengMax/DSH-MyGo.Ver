package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// settingsUpdatesFixture renders the General page's 当前版本 row and the settings
// header update indicator.
func settingsUpdatesFixture(t *testing.T) *desktop {
	t.Helper()
	a := &desktop{stateDir: t.TempDir(), panel: "settings"}
	a.settings.loaded, a.settings.writable = true, true
	a.settings.active = "general"
	return a
}

// TestSettingsVersionRowIsPlainCopy pins ui-settings-general CurrentVersionRow
// (order 100): the row is a plain 「当前版本：{version}」 line with 16px vertical
// padding and no action (CurrentVersionRow.tsx:10-14, .module.css:1-7). The
// desktop update control lives in the settings header instead.
func TestSettingsVersionRowIsPlainCopy(t *testing.T) {
	a := settingsUpdatesFixture(t)
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).Width(560).Children(func() { a.settingsVersionRow(c) })
	}, 600, 120)
	view.SetLocale("zh-CN")
	if !view.HasText("当前版本：") {
		t.Fatalf("version row draws no copy: %v", view.Texts())
	}
	if _, ok := view.AccessByRole(ui.RoleButton, "检查更新"); ok {
		t.Fatalf("version row must not carry an update action: %v", view.Texts())
	}
}

// TestSettingsHeaderUpdateIndicatorAppearsForActiveStates pins
// DesktopUpdateIndicator.tsx:70: the control is hidden while the desktop update
// state is idle and appears in the header for every other phase.
func TestSettingsHeaderUpdateIndicatorAppearsForActiveStates(t *testing.T) {
	for _, status := range []string{"checking", "downloading", "installing", "available", "ready", "failed"} {
		a := settingsUpdatesFixture(t)
		a.settings.updateStatus = status
		a.settings.updateLatest = "0.2.3"
		view := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(workbenchTheme)
			ui.Row(c).FillWidth().Children(func() { a.settingsHeaderUpdateIndicator(c) })
		}, 600, 80)
		view.SetLocale("zh-CN")
		if len(view.Texts()) == 0 {
			t.Fatalf("status %q draws no update indicator", status)
		}
	}
	a := settingsUpdatesFixture(t)
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Row(c).FillWidth().Children(func() { a.settingsHeaderUpdateIndicator(c) })
	}, 600, 80)
	view.SetLocale("zh-CN")
	if len(view.Texts()) != 0 {
		t.Fatalf("idle update state must draw nothing, got %v", view.Texts())
	}
}
