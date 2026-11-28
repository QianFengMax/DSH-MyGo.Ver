package app

import (
	"fmt"
	"testing"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo/ui"
)

func TestRightbarResidualCommitKeepsDetachedProjectClosed(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	state.dock.SetExpanded(false)
	a.nativeWorkspace.project = state.project + "-other"
	a.nativeWorkspace.sessions = map[string]*nativeWorkspaceSession{state.session: {id: state.session, open: true}}
	a.rightbarDockCommit(state)
	if state.dock.Expanded() {
		t.Fatal("committing a detached project copied another project's open state")
	}
}

func TestRightbarResidualCloseSoleGuideCollapses(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	for _, tab := range append([]*rightbarTabRecord(nil), state.tabs...) {
		a.removeRightbarRecord(state, tab.id)
	}
	guide := a.openRightbarRecord("guide", "", false)
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	if err := view.Click("开始"); err != nil {
		t.Fatal(err)
	}
	view.KeyAt(ui.Cmd, ui.KeyW)
	view.Frame()
	if a.rightbarPaneOpen() || state.dock.Expanded() {
		t.Fatal("Ctrl+W must consume the sole guide close by collapsing the sidebar")
	}
	if state.record(guide.id) != guide {
		t.Fatal("closing the sole guide discarded its occurrence")
	}
}

func TestRightbarResidualCloseTargetsFocusedInactiveChip(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	files, browser := state.tabs[0], state.tabs[2]
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	if err := view.Click("文件"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyRight)
	view.Frame()
	view.Key(0, ui.KeyRight)
	view.Frame()
	view.KeyAt(ui.Cmd, ui.KeyW)
	view.Frame()
	if state.record(browser.id) != nil || state.record(files.id) != files || state.active() != files {
		t.Fatal("Ctrl+W must close the focused chip and retain the selected page")
	}
}

func TestRightbarResidualNormalPanelStaysClosedAfterLosingRoom(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	selected := state.active()
	view := ui.NewTester(a.view, 900, 800)
	view.Frame()
	if !view.HasText("收起右侧边栏") {
		t.Fatal("900px panel did not start open")
	}
	a.narrowExpanded = true
	view.Frame()
	if a.rightbarPaneOpen() || state.dock.Expanded() {
		t.Fatal("normal panel with only 220px of room remained logically open")
	}
	a.narrowExpanded = false
	view.Frame()
	view.SetSize(1600, 800)
	view.Frame()
	if a.rightbarPaneOpen() || view.HasText("收起右侧边栏") {
		t.Fatal("restoring room reopened the collapsed panel")
	}
	if state.active() != selected {
		t.Fatal("responsive collapse replaced the selected content")
	}
}

func TestRightbarResidualHeaderDropsStayDocked(t *testing.T) {
	for _, target := range []string{"分割面板", "全屏", "收起右侧边栏", "strip-inset"} {
		t.Run(target, func(t *testing.T) {
			a := rightbarFixture(t)
			state := a.rightbarPanel()
			view := dockBehaviorView(a, 2400)
			view.Frame()
			x, y := float32(0), float32(0)
			if target == "strip-inset" {
				pane, _ := view.Find("dock-pane-" + string(dockkit.FirstDockPaneID(state.dock.Layout())))
				x, y = pane.X+2, pane.Y+2
			} else {
				button, ok := view.Find(target)
				if !ok {
					t.Fatal("missing drop target")
				}
				x, y = button.X+button.W/2, button.Y+button.H/2
			}
			dockDrag(t, view, "浏览器", x, y)
			if len(state.dock.Layout().Floats) != 0 {
				t.Fatal("a drop inside the tab strip unexpectedly floated the page")
			}
			if !a.rightbarPaneOpen() || state.dock.Layout().Mode != dockkit.ModePush || len(dockkit.DockPaneIDs(state.dock.Layout())) != 1 {
				t.Fatal("dropping on a header control activated it")
			}
		})
	}
}

func TestRightbarResidualBodyHalvesSplit(t *testing.T) {
	for _, fraction := range []float32{.35, .65} {
		t.Run(fmt.Sprint(fraction), func(t *testing.T) {
			a := rightbarFixture(t)
			state := a.rightbarPanel()
			browser := state.tabs[2]
			view := dockBehaviorView(a, 2400)
			view.Frame()
			first := dockkit.FirstDockPaneID(state.dock.Layout())
			body, _ := view.Find("dock-body-" + string(first))
			dockDrag(t, view, "浏览器", body.X+body.W*fraction, body.Y+100)
			panes := dockkit.DockPaneIDs(state.dock.Layout())
			if len(panes) != 2 {
				t.Fatal("body half did not split the pane")
			}
			host, err := dockkit.FindTabPane(state.dock.Layout(), dockkit.TabID(browser.id))
			index := 0
			if fraction > .5 {
				index = 1
			}
			if err != nil || host.ID != panes[index] || state.record(browser.id) != browser {
				t.Fatal("body split landed on the wrong side or replaced the page")
			}
		})
	}
}
