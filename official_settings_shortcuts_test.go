package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestSettingsShortcutReferenceIncludesSettingsSeat pins the settings entry's
// shortcut seat. ui-settings-general registers settings.open with the label
// 打开设置, the aliases settings/preferences and the desktop primary+Comma
// (ui-settings-general/src/client/index.ts:214-223); the account menu displays
// that seat (ui-settings-account AccountMenu.tsx:70-71) and the shortcut
// reference card lists every registered command, this one included
// (ui-shortcuts Reference.tsx ShortcutsRow). MyGo's own palette names the
// command 设置, so the seat keeps that label and adds the key.
func TestSettingsShortcutReferenceIncludesSettingsSeat(t *testing.T) {
	a := &desktop{stateDir: t.TempDir()}
	a.settings.shortcutsOpen = true
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		a.settingsShortcutsDialog(c)
	}, 800, 700)
	view.SetLocale("zh-CN")
	texts := strings.Join(view.Texts(), "\n")
	if !strings.Contains(texts, "设置") {
		t.Fatalf("shortcut reference is missing the settings entry: %v", view.Texts())
	}
	if !strings.Contains(texts, "Ctrl+,") {
		t.Fatalf("settings entry shows no shortcut: %v", view.Texts())
	}
	if !strings.Contains(texts, "快捷键") {
		t.Fatalf("shortcut reference lost its title: %v", view.Texts())
	}
}
