package app

import (
	"fmt"
	"testing"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo/ui"
)

func rightbarPresentationView(a *desktop, width int) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		a.prepareRightbarPresentationAt(c)
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).Height(40).Shrink(0)
			ui.Row(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
				ui.Box(c).Width(a.sidebarWidth(c)).Shrink(0)
				ui.Box(c).Grow(1).MinWidth(0).Label("conversation-under-sidebar")
				a.rightbarPane(c)
			})
		})
		a.rightbarFullscreenOverlay(c)
		a.rightbarFloatingOverlays(c)
	}, width, 800)
}

func TestRightbarNarrowWindowAutomaticallyUsesFullscreen(t *testing.T) {
	for _, width := range []int{420, 699, 767} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a := rightbarFixture(t)
			view := rightbarPresentationView(a, width)
			view.Frame()
			panel, ok := view.Find("右侧边栏全屏")
			if !ok || panel.X != 0 || panel.Y != 40 || panel.W != float32(width) || panel.H != 760 {
				t.Fatalf("narrow panel = %+v, found=%v; want full available frame", panel, ok)
			}
			center, ok := view.Find("conversation-under-sidebar")
			if !ok || center.W != float32(width) {
				t.Fatalf("automatic fullscreen reserved a dock track: %+v", center)
			}
			if a.rightbarPanel().dock.Layout().Mode != dockkit.ModePush {
				t.Fatal("narrow presentation rewrote the saved desktop mode")
			}
			if !view.HasText("收起右侧边栏") {
				t.Fatalf("sidebar became unreachable in a narrow window: %v", view.Texts())
			}
		})
	}
}

func TestRightbarFullscreenButtonPreservesTrackAndSelection(t *testing.T) {
	a := rightbarFixture(t)
	rightbarWidthPreference = rightbarWidthState{px: 610, set: true}
	selected := a.rightbarPanel().active().id
	view := rightbarPresentationView(a, 1600)
	view.Frame()
	if err := view.Click("全屏"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	panel, ok := view.Find("右侧边栏全屏")
	if !ok || panel.X != 280 || panel.W != 1320 || panel.Y != 40 || panel.H != 760 {
		t.Fatalf("desktop fullscreen panel = %+v, found=%v", panel, ok)
	}
	center, ok := view.Find("conversation-under-sidebar")
	if !ok || center.W != 710 {
		t.Fatalf("fullscreen did not retain the 610px dock track: %+v", center)
	}
	if err := view.Click("退出全屏"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if view.HasText("右侧边栏全屏") || a.rightbarPanel().active().id != selected {
		t.Fatal("leaving fullscreen lost the original tab or overlay")
	}
	if rightbarWidthPreference.px != 610 {
		t.Fatalf("fullscreen rewrote preferred width: %v", rightbarWidthPreference.px)
	}
}

func TestRightbarLeavingAutomaticFullscreenClosesWithoutLosingTabs(t *testing.T) {
	a := rightbarFixture(t)
	selected := a.rightbarPanel().active().id
	view := rightbarPresentationView(a, 699)
	view.Frame()
	if err := view.Click("退出全屏"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if a.rightbarPaneOpen() || view.HasText("右侧边栏全屏") {
		t.Fatal("leaving automatic fullscreen did not close the panel")
	}
	if a.rightbarPanel().active().id != selected {
		t.Fatal("closing the panel discarded its selected tab")
	}
	view.SetSize(1600, 800)
	a.nativeWorkspace.sessions[a.sessionID].open = true
	view.Frame()
	if view.HasText("右侧边栏全屏") || !view.HasText("收起右侧边栏") {
		t.Fatal("reopening at desktop width did not return to docked mode")
	}
}

func TestRightbarOpeningDismissesNarrowLeftSidebar(t *testing.T) {
	for _, width := range []int{740, 780, 900, 1023} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a := rightbarFixture(t)
			a.narrowExpanded = true
			a.nativeWorkspace.sessions[a.sessionID].open = false
			a.rightbarPanel().dock.SetExpanded(false)
			view := ui.NewTester(a.view, width, 800)
			view.Frame()
			view.KeyAt(ui.Cmd|ui.Alt, ui.KeyB)
			view.Frame()
			if a.narrowExpanded || !a.rightbarPaneOpen() || !view.HasText("收起右侧边栏") {
				t.Fatalf("opening right panel left it unreachable: expanded=%v open=%v texts=%v", a.narrowExpanded, a.rightbarPaneOpen(), view.Texts())
			}
			view.SetSize(1600, 800)
			view.Frame()
			if a.sidebarCollapsed {
				t.Fatal("opening a narrow right panel changed the wide left-sidebar preference")
			}
		})
	}
}
