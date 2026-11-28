package app

import (
	"testing"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

func sidebarNavigationFixture() *desktop {
	a := nativeViewFixture()
	a.projects = append(a.projects, a.project)
	a.sessions = []dsh.Session{{ID: a.sessionID, Title: a.sessionTitle}, {ID: "other-session", Title: "另一个会话"}}
	return a
}

func TestSidebarSelectionFollowsVisiblePage(t *testing.T) {
	for _, panel := range []string{"", "plugins", "schedules", "settings", "runtime-config"} {
		t.Run(panel, func(t *testing.T) {
			a := sidebarNavigationFixture()
			a.panel = panel
			view := renderSidebar(a)
			view.SetLocale("zh-CN")
			row, ok := view.AccessByRole(ui.RoleTreeItem, a.sessionTitle)
			want := panel == "" || panel == "settings" || panel == "runtime-config"
			if !ok || row.Selected != want {
				t.Fatalf("session selected=%v present=%v, want %v on panel %q", row.Selected, ok, want, panel)
			}
			other, ok := view.AccessByRole(ui.RoleTreeItem, "另一个会话")
			if !ok || other.Selected {
				t.Fatal("another session became selected")
			}
			for name, id := range map[string]string{"插件": "plugins", "自动化任务": "schedules"} {
				entry, ok := view.AccessByRole(ui.RoleButton, name)
				if !ok || (entry.Current == ui.CurrentPage) != (panel == id) {
					t.Fatalf("entry %q current=%v present=%v on panel %q", name, entry.Current, ok, panel)
				}
			}
		})
	}
}

func TestSidebarPaintSeparatesSelectionFromHover(t *testing.T) {
	a := sidebarNavigationFixture()
	view := renderSidebar(a)
	box := sidebarBox(t, view, a.sessionTitle)
	x, y := int(box.X+4), int(box.Y+16)
	selected := view.Image().RGBAAt(x, y)
	plain := view.Image().RGBAAt(2, y)
	if selected == plain {
		t.Fatal("the selected conversation has no visual feedback")
	}
	a.panel = "schedules"
	view.Frame()
	if got := view.Image().RGBAAt(x, y); got != plain {
		t.Fatalf("session stayed painted as selected under a panel: got=%v want=%v", got, plain)
	}
	saveSidebarEvidence(t, view, "sidebar-feedback-panel.png")
	view.Move(box.X+40, box.Y+16)
	view.Frame()
	if got := view.Image().RGBAAt(x, y); got != selected {
		t.Fatalf("hover feedback differs from the official row fill: got=%v want=%v", got, selected)
	}
	view.Move(400, 800)
	view.Frame()
	if got := view.Image().RGBAAt(x, y); got != plain {
		t.Fatal("hover feedback remained after the pointer left")
	}
}

func TestSidebarKeyboardCanReachSessionActions(t *testing.T) {
	a := sidebarNavigationFixture()
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	view.Move(1000, 400)
	for i := 0; i < 60 && !view.Focused(a.sessionTitle); i++ {
		view.Key(0, ui.KeyTab)
	}
	if !view.Focused(a.sessionTitle) {
		t.Fatal("keyboard cannot reach the selected session")
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("会话选项") {
		t.Fatal("tabbing into session actions unmounted the focused button")
	}
	view.Key(0, ui.KeyEnter)
	if !view.HasText("重命名") {
		t.Fatalf("keyboard cannot open session options: %q", view.Texts())
	}
}

func TestSidebarPointerNavigationHidesKeyboardSessionActions(t *testing.T) {
	a := sidebarNavigationFixture()
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	view.Move(1000, 400)
	for i := 0; i < 60 && !view.Focused(a.sessionTitle); i++ {
		view.Key(0, ui.KeyTab)
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("会话选项") {
		t.Fatal("keyboard actions were not reachable")
	}
	if err := view.Click("自动化任务"); err != nil {
		t.Fatal(err)
	}
	view.Move(1000, 400)
	view.Frame()
	if _, ok := view.Find("会话选项"); ok {
		t.Fatal("pointer navigation retained keyboard-only session actions")
	}
}

func TestSidebarPanelNavigationClearsOnlySessionHighlight(t *testing.T) {
	a := sidebarNavigationFixture()
	a.draft = "返回后继续编辑"
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	sessionID := a.sessionID
	if err := view.Click("自动化任务"); err != nil {
		t.Fatal(err)
	}
	view.Move(800, 400)
	view.Frame()
	row, _ := view.AccessByRole(ui.RoleTreeItem, a.sessionTitle)
	entry, _ := view.AccessByRole(ui.RoleButton, "自动化任务")
	if row.Selected || entry.Current != ui.CurrentPage {
		t.Fatalf("panel and session feedback conflict: selected=%v current=%v", row.Selected, entry.Current)
	}
	if a.sessionID != sessionID || a.draft != "返回后继续编辑" {
		t.Fatal("opening a panel discarded the retained conversation")
	}
	box, _ := view.Find(a.sessionTitle)
	view.Move(box.X+40, box.Y+16)
	view.Frame()
	row, _ = view.AccessByRole(ui.RoleTreeItem, a.sessionTitle)
	if row.Selected {
		t.Fatal("hover advertised a selection")
	}
	if err := view.Click(a.sessionTitle); err != nil {
		t.Fatal(err)
	}
	view.Move(800, 400)
	view.Frame()
	row, _ = view.AccessByRole(ui.RoleTreeItem, a.sessionTitle)
	entry, _ = view.AccessByRole(ui.RoleButton, "自动化任务")
	if !row.Selected || entry.Current != ui.CurrentNone || a.draft != "返回后继续编辑" || !view.HasText("布局和输出组件已接入。") {
		t.Fatal("returning to the retained conversation lost its state or selection")
	}
}
