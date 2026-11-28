package app

import (
	"testing"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestRightbarWindowMoveIgnoresResizeCancelAndProgrammaticMove(t *testing.T) {
	origin := mygo.Rectangle{X: 50, Y: 60, Width: 500, Height: 400}
	for _, tc := range []struct {
		name                 string
		begin, moved, cancel bool
		bounds               mygo.Rectangle
		want                 bool
	}{
		{"move", true, true, false, mygo.Rectangle{X: 100, Y: 160, Width: 500, Height: 400}, true},
		{"resize", true, false, false, mygo.Rectangle{X: 30, Y: 40, Width: 600, Height: 450}, false},
		{"escape", true, true, true, mygo.Rectangle{X: 100, Y: 160, Width: 500, Height: 400}, false},
		{"native escape restores origin", true, true, false, origin, false},
		{"programmatic", false, true, false, mygo.Rectangle{X: 100, Y: 160, Width: 500, Height: 400}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var move rightbarWindowMove
			if tc.begin {
				move.begin(origin)
			}
			move.moved, move.canceled = tc.moved, tc.cancel
			if got := move.finish(tc.bounds); got != tc.want {
				t.Fatalf("drop=%v, want %v", got, tc.want)
			}
			if move.finish(tc.bounds) {
				t.Fatal("one move returned its pane twice")
			}
		})
	}
}

func TestRightbarWindowDockReturnsOnlyToOriginalProjectAndSession(t *testing.T) {
	a := rightbarFixture(t)
	owner := a.rightbarPanelOwner()
	browser := owner.tabs[2]
	original, err := dockkit.FindTabPane(owner.dock.Layout(), dockkit.TabID(browser.id))
	if err != nil {
		t.Fatal(err)
	}
	pane, err := owner.dock.FloatTab(dockkit.TabID(browser.id), nil)
	if err != nil {
		t.Fatal(err)
	}
	w := &rightbarNativeWindow{app: a, owner: owner, pane: pane, tab: browser}
	w.host = a.newRightbarWindowHost(w)
	browser.browser.address = "https://owner.example/retained"
	a.project = workspace.Project{Path: t.TempDir(), Name: "Other project"}
	a.sessionID = "other-session"
	a.nativeWorkspace = nativeWorkspaceState{project: a.project.Path, sessions: map[string]*nativeWorkspaceSession{}}
	other := a.rightbarPanelOwner()
	before := a.rightbarDockSurface(other).Layout()
	w.dock()
	returned, err := dockkit.FindTabPane(owner.dock.Layout(), dockkit.TabID(browser.id))
	if err != nil || returned.Host != dockkit.HostDock || returned.ID != original.ID {
		t.Fatalf("original location not restored: %+v, %v", returned, err)
	}
	if owner.record(browser.id) != browser || browser.browser.address != "https://owner.example/retained" {
		t.Fatal("return replaced the retained browser")
	}
	if a.sessionID != "other-session" || a.project.Path == owner.project || other.record(browser.id) != nil {
		t.Fatal("return changed or contaminated the main selection")
	}
	if len(other.dock.Layout().Floats) != len(before.Floats) || len(other.dock.Layout().Tabs) != len(before.Tabs) {
		t.Fatal("return modified another owner")
	}
	if !w.closing || !owner.dock.Expanded() {
		t.Fatal("return left the floating host open or original pane collapsed")
	}
}

func TestRightbarReturnPreviewShowsOriginalOwner(t *testing.T) {
	a := rightbarFixture(t)
	owner := a.rightbarPanelOwner()
	w := &rightbarNativeWindow{app: a, owner: owner}
	w.setReturnHover(true)
	view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.rightbarReturnPreview(c) }, 700, 500)
	view.SetLocale("zh-CN")
	view.Frame()
	if !view.HasText("松开以返回原对话") {
		t.Fatalf("missing drop feedback: %v", view.Texts())
	}
	w.setReturnHover(false)
	view.Frame()
	if view.HasText("松开以返回原对话") {
		t.Fatal("drop feedback survived leaving the target")
	}
}
