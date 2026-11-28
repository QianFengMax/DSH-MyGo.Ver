package app

import (
	"fmt"
	"math"
	"testing"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo/ui"
)

func dockBehaviorView(a *desktop, width int) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		a.prepareRightbarPresentationAt(c)
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).FillWidth().Height(40).Shrink(0)
			ui.Row(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() { ui.Box(c).Width(a.sidebarWidth(c)).Shrink(0); ui.Box(c).Grow(1).MinWidth(0); a.rightbarPane(c) })
		})
		a.rightbarFullscreenOverlay(c)
		a.rightbarFloatingOverlays(c)
	}, width, 800)
}

func dockDrag(t *testing.T, v *ui.Tester, label string, x, y float32) {
	t.Helper()
	r, ok := v.Find(label)
	if !ok {
		t.Fatalf("missing drag source %q: %v", label, v.Texts())
	}
	v.Press(r.X+min(40, r.W/2), r.Y+r.H/2)
	v.Move(r.X+min(40, r.W/2)+8, r.Y+r.H/2)
	v.Move(x, y)
	// A native pointer move paints its preview before the later release.
	v.Frame()
	v.Move(x, y)
	if v.FramePending() {
		t.Fatal("stationary drag preview does not settle before release")
	}
	v.Release(x, y)
	v.Frame()
}

func TestRightbarDockPointerReorderSplitMoveAndDivider(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	surface := state.dock
	view := dockBehaviorView(a, 2400)
	view.Frame()
	first := dockkit.FirstDockPaneID(surface.Layout())
	original, _ := dockkit.GetPane(surface.Layout(), first.NodeID())
	r, _ := view.Find("文件")
	dockDrag(t, view, "终端", r.X+2, r.Y+r.H/2)
	reordered, _ := dockkit.GetPane(surface.Layout(), first.NodeID())
	if reordered.Tabs[0] != original.Tabs[1] {
		t.Fatalf("pointer reorder failed: %v", reordered.Tabs)
	}
	if err := view.Click("分割面板"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	ids := dockkit.DockPaneIDs(surface.Layout())
	if len(ids) != 2 {
		t.Fatalf("split did not create two panes: %v", ids)
	}
	browser := state.tabs[2]
	browser.browser.address = "stable occurrence draft"
	secondRect, ok := view.Find("dock-pane-" + string(ids[1]))
	if !ok {
		t.Fatal("second pane is not drawn")
	}
	// Reveal a source chip past the short first strip, then drag its body to pane two.
	firstRect, _ := view.Find("dock-pane-" + string(ids[0]))
	view.Wheel(firstRect.X+35, firstRect.Y+20, 0, 180)
	dockDrag(t, view, "浏览器", secondRect.X+secondRect.W/2, secondRect.Y+180)
	host, err := dockkit.FindTabPane(surface.Layout(), dockkit.TabID(browser.id))
	if err != nil || host.ID != ids[1] {
		t.Fatalf("cross-pane move failed: %+v %v; first=%+v second=%+v", host, err, firstRect, secondRect)
	}
	if state.record(browser.id) != browser || browser.browser.address != "stable occurrence draft" {
		t.Fatal("moving a tab replaced its content occurrence")
	}
	split := surface.Layout().Nodes[surface.Layout().RootID].(dockkit.SplitNode)
	divider, _ := view.Find("dock-divider-" + string(split.ID))
	before := split.Sizes[0]
	beforeLeft, _ := view.Find("dock-pane-" + string(split.Children[0]))
	view.Press(divider.X+4, divider.Y+200)
	view.Move(divider.X+84, divider.Y+200)
	view.Release(divider.X+84, divider.Y+200)
	view.Frame()
	resized := surface.Layout().Nodes[surface.Layout().RootID].(dockkit.SplitNode)
	if resized.Sizes[0] <= before {
		t.Fatalf("divider did not move: %v -> %v", before, resized.Sizes[0])
	}
	divider, _ = view.Find("dock-divider-" + string(split.ID))
	left, _ := view.Find("dock-pane-" + string(split.Children[0]))
	right, _ := view.Find("dock-pane-" + string(split.Children[1]))
	if left.W <= beforeLeft.W || math.Abs(float64(left.X+left.W-(divider.X+4))) > 1 || math.Abs(float64(right.X-(divider.X+4))) > 1 {
		t.Fatalf("divider moved without resizing rendered panes: before=%+v left=%+v right=%+v divider=%+v", beforeLeft, left, right, divider)
	}
	stable := resized.Sizes[0]
	view.Press(divider.X+4, divider.Y+200)
	view.Move(divider.X+64, divider.Y+200)
	view.CancelPress()
	view.Frame()
	resized = state.dock.Layout().Nodes[state.dock.Layout().RootID].(dockkit.SplitNode)
	if resized.Sizes[0] != stable {
		t.Fatalf("canceled divider committed: %v -> %v", stable, resized.Sizes[0])
	}
}

func TestRightbarDockTearOffMoveResizeCollapseAndReturn(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	browser := state.tabs[2]
	for _, tab := range append([]*rightbarTabRecord(nil), state.tabs...) {
		if tab != browser {
			a.removeRightbarRecord(state, tab.id)
		}
	}
	browser.browser.address = "preserved address"
	view := dockBehaviorView(a, 1800)
	view.Frame()
	dockDrag(t, view, "浏览器", 500, 260)
	if len(state.dock.Layout().Floats) != 1 {
		t.Fatalf("tear off did not create float: %+v", state.dock.Layout())
	}
	id := state.dock.Layout().Floats[0]
	pane, _ := dockkit.GetPane(state.dock.Layout(), id.NodeID())
	start := *pane.Rect
	grip, _ := view.Find("dock-float-grip-" + string(id))
	view.Press(grip.X+30, grip.Y+14)
	view.Move(grip.X+100, grip.Y+54)
	view.Release(grip.X+100, grip.Y+54)
	view.Frame()
	pane, _ = dockkit.GetPane(state.dock.Layout(), id.NodeID())
	moved := *pane.Rect
	if moved.X <= start.X || moved.Y <= start.Y {
		t.Fatalf("floating header did not move: %+v -> %+v", start, moved)
	}
	resize, _ := view.Find("调整面板大小")
	view.Press(resize.X+8, resize.Y+8)
	view.Move(resize.X+68, resize.Y+48)
	view.Release(resize.X+68, resize.Y+48)
	view.Frame()
	pane, _ = dockkit.GetPane(state.dock.Layout(), id.NodeID())
	if pane.Rect.Width <= moved.Width || pane.Rect.Height <= moved.Height {
		t.Fatalf("float did not resize: %+v -> %+v", moved, pane.Rect)
	}
	a.nativeWorkspace.sessions[a.sessionID].open = false
	view.Frame()
	if _, ok := view.Find("dock-float-" + string(id)); !ok {
		t.Fatal("collapsing rightbar hid floating content")
	}
	if err := view.Click("停靠面板"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if len(state.dock.Layout().Floats) != 0 {
		t.Fatal("send-back left floating pane")
	}
	if state.record(browser.id) != browser || browser.browser.address != "preserved address" {
		t.Fatal("float round trip replaced the content occurrence")
	}
}

func TestRightbarDockGuidesRetainIndependentScrollAndReplaceInClickedPane(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	for _, tab := range append([]*rightbarTabRecord(nil), state.tabs...) {
		a.removeRightbarRecord(state, tab.id)
	}
	leftGuide := a.openRightbarRecord("guide", "", false)
	first := dockkit.FirstDockPaneID(state.dock.Layout())
	second, err := state.dock.SplitPane(first, dockkit.AxisRow, dockkit.DirectionAfter)
	if err != nil {
		t.Fatal(err)
	}
	state.dock.FocusPane(second)
	rightGuide := a.openRightbarRecord("guide", "", false)
	view := dockBehaviorView(a, 2400)
	view.Frame()
	leftRect, _ := view.Find("dock-pane-" + string(first))
	rightRect, _ := view.Find("dock-pane-" + string(second))
	entry, ok := view.Find("工作区文件")
	if !ok {
		t.Fatal("guide action missing")
	}
	view.ClickAt(entry.X+entry.W/2+(rightRect.X-leftRect.X), entry.Y+entry.H/2)
	view.Frame()
	rightPane, _ := dockkit.GetPane(state.dock.Layout(), second.NodeID())
	if state.record(leftGuide.id) != leftGuide || state.record(rightGuide.id) != nil || state.record(string(rightPane.ActiveTabID)).kind != "files" {
		t.Fatal("guide action replaced a tab in the wrong pane")
	}
}

func TestRightbarDockOwnEdgeSplitBackfillsDefaultAndKeepsOccurrence(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	browser := state.tabs[2]
	for _, tab := range append([]*rightbarTabRecord(nil), state.tabs...) {
		if tab != browser {
			a.removeRightbarRecord(state, tab.id)
		}
	}
	view := dockBehaviorView(a, 2400)
	view.Frame()
	first := dockkit.FirstDockPaneID(state.dock.Layout())
	r, _ := view.Find("dock-pane-" + string(first))
	dockDrag(t, view, "浏览器", r.X+r.W-25, r.Y+180)
	ids := dockkit.DockPaneIDs(state.dock.Layout())
	if len(ids) != 2 {
		t.Fatalf("own-edge drop did not retain split: %v", ids)
	}
	source, _ := dockkit.GetPane(state.dock.Layout(), first.NodeID())
	if len(source.Tabs) != 1 || state.record(string(source.Tabs[0])).kind != "guide" {
		t.Fatalf("empty source was not seeded: %+v", source)
	}
	if state.record(browser.id) != browser {
		t.Fatal("edge drop replaced content occurrence")
	}
}

func TestRightbarDockKeyboardFollowsFocusedChip(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	view := dockBehaviorView(a, 2400)
	view.Frame()
	if err := view.Click("文件"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyRight)
	view.Frame()
	if state.active().kind != "files" || !view.Focused("终端") {
		t.Fatal("first arrow must move focus without selecting")
	}
	view.Key(0, ui.KeyRight)
	view.Frame()
	if state.active().kind != "files" || !view.Focused("浏览器") {
		t.Fatal("second arrow must follow the focused chip without selecting")
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	if state.active().kind != "browser" {
		t.Fatal("Enter did not activate the focused chip")
	}
	view.Key(0, ui.KeyHome)
	view.Frame()
	if state.active().kind != "browser" || !view.Focused("文件") {
		t.Fatal("Home must focus the first chip without selecting")
	}
	view.Key(0, ui.KeySpace)
	view.Frame()
	if state.active().kind != "files" {
		t.Fatal("Space did not activate the focused chip")
	}
}

func TestRightbarDockFullscreenControlsRunBeforeContentBuild(t *testing.T) {
	for _, width := range []int{699, 1800} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a := rightbarFixture(t)
			state := a.rightbarPanel()
			selected := state.active().id
			view := dockBehaviorView(a, width)
			view.Frame()
			label := "全屏"
			if width < 768 {
				label = "退出全屏"
			}
			if err := view.Click(label); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if width < 768 {
				if a.rightbarPaneOpen() {
					t.Fatalf("automatic fullscreen remained open; mode=%v expanded=%v", state.dock.Layout().Mode, state.dock.Expanded())
				}
			} else {
				if state.dock.Layout().Mode != dockkit.ModeFullscreen {
					t.Fatal("desktop toggle did not enter fullscreen")
				}
				if err := view.Click("退出全屏"); err != nil {
					t.Fatal(err)
				}
				view.Frame()
				if state.dock.Layout().Mode != dockkit.ModePush {
					t.Fatal("desktop toggle did not leave fullscreen")
				}
			}
			if state.active().id != selected {
				t.Fatal("presentation changed selected occurrence")
			}
		})
	}
}

func TestRightbarDockContextMenuClosesClickedTabAndProtectsLastGuide(t *testing.T) {
	a := rightbarFixture(t)
	state := a.rightbarPanel()
	view := dockBehaviorView(a, 2400)
	view.Frame()
	browser := state.tabs[2]
	if err := view.RightClick("浏览器"); err != nil {
		t.Fatal(err)
	}
	if err := view.ChooseMenuItem("关闭标签页"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if state.record(browser.id) != nil {
		t.Fatal("context menu did not close clicked tab")
	}
	for _, tab := range append([]*rightbarTabRecord(nil), state.tabs...) {
		a.removeRightbarRecord(state, tab.id)
	}
	guide := a.openRightbarRecord("guide", "", false)
	ui.NewTester(func(c *ui.Context) { a.rightbarCloseTab(c, guide.id) }, 800, 600).Frame()
	if state.record(guide.id) != guide {
		t.Fatal("last docked guide was closed")
	}
}
