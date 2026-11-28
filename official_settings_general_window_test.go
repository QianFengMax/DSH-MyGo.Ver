package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// settingsGeneralWindowView renders the settings modal exactly as the GUI does:
// the desktop has a window, so a page body may not depend on `a.window == nil`.
func settingsGeneralWindowView(a *desktop) *ui.Tester {
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		a.settingsDialogView(c)
	}, 1448, 838)
	view.SetLocale("zh-CN")
	return view
}

// The GUI acceptance runner opens 设置 → 通用设置 and waits for 外观
// (scripts/test-admin-desktop.mjs:334-339 checkTheme). GeneralSection.tsx:14-19
// renders every settings.general.item contribution, and ui-permission-presets
// (index.ts:169-175), locale (index.ts:622-629) and ui-theme (index.ts:630-653)
// register theirs unconditionally, so a real window must keep the permission,
// language, appearance and font rows in the column.
func TestSettingsGeneralRowsRenderInWindowedDialog(t *testing.T) {
	a := settingsSelectsFixture(t)
	a.window = &mygo.Window{}
	view := settingsGeneralWindowView(a)
	if _, ok := view.AccessByRole(ui.RolePopUpButton, "权限"); !ok {
		t.Fatalf("windowed General page is missing the 权限 row: %v", view.AccessAll())
	}
	for _, check := range []struct {
		role  ui.Role
		label string
	}{
		{ui.RoleMenuButton, "语言: 中文"},
		{ui.RoleToggleButton, "浅色"},
		{ui.RoleToggleButton, "深色"},
		{ui.RoleToggleButton, "跟随系统"},
		{ui.RolePopUpButton, "工作步骤展示"},
	} {
		if _, ok := view.AccessByRole(check.role, check.label); !ok {
			t.Fatalf("windowed General page is missing %q: %v", check.label, view.AccessAll())
		}
	}
	for _, label := range []string{"外观", "字号大小", "仅影响会话内容的字号"} {
		if !view.HasText(label) {
			t.Fatalf("windowed General page is missing %q: %v", label, view.Texts())
		}
	}
	file, err := os.Create(filepath.Join(t.ArtifactDir(), "settings-general-windowed.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, view.Image()); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

// A Host that answers settings.describe with no namespaces still owes the page
// its client-owned rows: the language list and the theme cubes come from the
// client stores (LanguageRow.tsx:30-64, AppearanceRow.tsx:42-63), and the
// permission row keeps its 不可用 selector state instead of vanishing
// (PermissionRow.tsx:58-63). Only the reads stay disabled.
func TestSettingsGeneralRowsKeepDefaultsWithoutHostNamespaces(t *testing.T) {
	a := settingsSelectsFixture(t)
	a.window = &mygo.Window{}
	a.settings.namespaces = nil
	// The preset catalog is Host-backed too; with no connection the row keeps the
	// official 不可用 selector state instead of dropping out of the column.
	a.settings.permissionsLoaded = false
	a.settings.permissions = permissionCatalogView{}
	view := settingsGeneralWindowView(a)
	if view.HasText("加载中…") {
		t.Fatalf("loaded page showed the loading placeholder: %v", view.Texts())
	}
	for _, check := range []struct {
		role  ui.Role
		label string
	}{
		{ui.RoleMenuButton, "语言: 中文"},
		{ui.RoleToggleButton, "浅色"},
		{ui.RoleToggleButton, "跟随系统"},
	} {
		if _, ok := view.AccessByRole(check.role, check.label); !ok {
			t.Fatalf("Host-less General page is missing %q: %v", check.label, view.AccessAll())
		}
	}
	for _, label := range []string{"权限", "外观", "字号大小"} {
		if !view.HasText(label) {
			t.Fatalf("Host-less General page is missing %q: %v", label, view.Texts())
		}
	}
	if !view.HasText("不可用") {
		t.Fatalf("Host-less permission row lost its official 不可用 state: %v", view.Texts())
	}
	if button, ok := view.AccessByRole(ui.RolePopUpButton, "权限"); ok {
		t.Fatalf("Host-less permission row offered a live selector: %#v", button)
	}
}
