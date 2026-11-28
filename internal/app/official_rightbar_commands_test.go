package app

import (
	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestRightbarCloseShortcutTargetsFocusedDockedPage(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	var browser *rightbarTabRecord
	for _, tab := range state.tabs {
		if tab.kind == "browser" {
			browser = tab
		}
	}
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	if err := view.Click("浏览器"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("输入 HTTP(S) 地址"); err != nil {
		t.Fatal(err)
	}
	view.KeyAt(ui.Cmd, ui.KeyW)
	view.Frame()
	if state.record(browser.id) != nil {
		t.Fatal("Ctrl+W left the focused browser page open")
	}
	if len(state.tabs) != 3 || !a.rightbarPaneOpen() {
		t.Fatal("closing one page discarded another page or the sidebar")
	}
}

func TestRightbarCloseShortcutTargetsFocusedFloatingPage(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	var browser *rightbarTabRecord
	for _, tab := range state.tabs {
		if tab.kind == "browser" {
			browser = tab
		}
	}
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	rect := dockkit.FloatRect{X: 400, Y: 180, Width: 520, Height: 360}
	if _, err := state.dock.FloatTab(dockkit.TabID(browser.id), &rect); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("输入 HTTP(S) 地址"); err != nil {
		t.Fatal(err)
	}
	view.KeyAt(ui.Cmd, ui.KeyW)
	view.Frame()
	if state.record(browser.id) != nil || len(state.dock.Layout().Floats) != 0 {
		t.Fatal("Ctrl+W did not close the focused floating browser")
	}
	if len(state.tabs) != 3 {
		t.Fatal("closing a float discarded docked tabs")
	}
}

func TestRightbarCloseShortcutDismissesModalBeforePage(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	if err := view.Click("浏览器"); err != nil {
		t.Fatal(err)
	}
	a.panel = "settings"
	view.Frame()
	view.KeyAt(ui.Cmd, ui.KeyW)
	view.Frame()
	if a.panel != "" || len(state.tabs) != 4 {
		t.Fatal("close page ignored modal priority")
	}
}

func TestRightbarCommandPaletteConsumesCloseBeforePage(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	a.paletteOpen = true
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	view.KeyAt(ui.Cmd, ui.KeyW)
	view.Frame()
	if a.paletteOpen || len(state.tabs) != 4 {
		t.Fatal("Ctrl+W did not dismiss the command palette before the page")
	}
}

func TestRightbarFullscreenShortcutKeepsItsFocusedTarget(t *testing.T) {
	a := rightbarFixture(t)
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	if err := view.Click("浏览器"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("输入 HTTP(S) 地址"); err != nil {
		t.Fatal(err)
	}
	view.KeyAt(ui.Cmd|ui.Alt, ui.KeyEnter)
	view.Frame()
	if !view.HasText("右侧边栏全屏") {
		t.Fatal("focused pane fullscreen shortcut did not run")
	}
	view.KeyAt(ui.Cmd|ui.Alt, ui.KeyEnter)
	view.Frame()
	if view.HasText("右侧边栏全屏") {
		t.Fatal("fullscreen reparenting lost the shortcut target")
	}
}

func TestRightbarFloatingCoordinatesSurviveLeftSidebarToggle(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	view := dockBehaviorView(a, 1600)
	view.Frame()
	rect := dockkit.FloatRect{X: 420, Y: 160, Width: 520, Height: 360}
	floatID, err := state.dock.FloatTab(dockkit.TabID(state.tabs[2].id), &rect)
	if err != nil {
		t.Fatal(err)
	}
	view.Frame()
	before, ok := view.Find("dock-float-" + string(floatID))
	if !ok || before.X != float32(rect.X) {
		t.Fatalf("float must use viewport coordinates: %+v found=%v", before, ok)
	}
	a.sidebarCollapsed = true
	view.Frame()
	after, ok := view.Find("dock-float-" + string(floatID))
	if !ok || before != after {
		t.Fatalf("left-sidebar toggle moved the float: before=%+v after=%+v", before, after)
	}
	a.sidebarCollapsed = false
	view.Frame()
	again, _ := view.Find("dock-float-" + string(floatID))
	if again != before {
		t.Fatalf("restoring the left sidebar moved the float: %+v", again)
	}
}
