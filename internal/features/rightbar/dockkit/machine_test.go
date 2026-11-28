package dockkit

import (
	"errors"
	"testing"
)

// initialPane is the pane a freshly built surface starts with.
func initialPane(t *testing.T, surface *Surface) PaneNode {
	t.Helper()
	return mustPane(t, surface.Layout(), surface.Layout().ActivePaneID)
}

// parentSplit reads the split holding a node or fails the test.
func parentSplit(t *testing.T, state LayoutState, id NodeID) SplitNode {
	t.Helper()
	parent := FindParent(state, id)
	if parent == nil {
		t.Fatalf("node %s has no parent split", id)
	}
	return *parent
}

// splitCount counts the split nodes in a layout.
func splitCount(state LayoutState) int {
	count := 0
	for _, node := range state.Nodes {
		if node.Kind() == KindSplit {
			count++
		}
	}
	return count
}

func TestSurfaceInitialState(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	layout := surface.Layout()
	if layout.Expanded {
		t.Fatal("a new surface is collapsed")
	}
	if surface.Budget() != MaxDockPanes {
		t.Fatalf("budget = %d, want %d", surface.Budget(), MaxDockPanes)
	}
	pane := initialPane(t, surface)
	phase, err := surface.Phase(pane.ID)
	if err != nil || phase != PhaseDockCollapsed {
		t.Fatalf("initial phase = %v, %v; want dock-collapsed", phase, err)
	}
	visible, err := surface.PaneVisible(pane.ID)
	if err != nil || visible {
		t.Fatalf("a collapsed docked pane is not visible: %v, %v", visible, err)
	}
	tabVisible, err := surface.TabVisible(pane.ActiveTabID)
	if err != nil || tabVisible {
		t.Fatalf("a collapsed tab is not visible: %v, %v", tabVisible, err)
	}
}

func TestSurfaceExpandCollapse(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)

	if !surface.SetExpanded(true) {
		t.Fatal("expanding a collapsed surface reports a change")
	}
	phase, _ := surface.Phase(pane.ID)
	if phase != PhaseDockExpanded {
		t.Fatalf("phase = %v, want dock-expanded", phase)
	}
	visible, _ := surface.PaneVisible(pane.ID)
	if !visible {
		t.Fatal("an expanded docked pane is visible")
	}
	tabVisible, _ := surface.TabVisible(pane.ActiveTabID)
	if !tabVisible {
		t.Fatal("the selected tab of an expanded pane is visible")
	}
	if surface.SetExpanded(true) {
		t.Fatal("expanding an expanded surface reports no change")
	}
	if !surface.ToggleExpanded() {
		t.Fatal("toggling reports a change")
	}
	if surface.Expanded() {
		t.Fatal("the toggle collapsed the surface")
	}
	if !surface.ToggleExpanded() {
		t.Fatal("the second toggle reports a change")
	}
}

func TestSurfaceMode(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	if surface.SetMode(ModePush) {
		t.Fatal("recording the current mode reports no change")
	}
	if !surface.SetMode(ModeFullscreen) {
		t.Fatal("switching the mode reports a change")
	}
	if got := surface.Layout().Mode; got != ModeFullscreen {
		t.Fatalf("mode = %v, want fullscreen", got)
	}
}

func TestSurfaceTabVisibilityFollowsSelection(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	surface.SetExpanded(true)
	second, ok, err := surface.AddTab(pane.ID, paneTabFactory("Second"))
	if err != nil || !ok {
		t.Fatalf("AddTab = %q, %v, %v", second, ok, err)
	}
	if visible, _ := surface.TabVisible(second); !visible {
		t.Fatal("the newly added tab is selected")
	}
	first := pane.ActiveTabID
	if err := surface.FocusTab(first); err != nil {
		t.Fatalf("FocusTab: %v", err)
	}
	if visible, _ := surface.TabVisible(second); visible {
		t.Fatal("an unselected tab is not visible")
	}
	if visible, _ := surface.TabVisible(first); !visible {
		t.Fatal("the selected tab is visible")
	}
}

func TestSurfaceSplitBudget(t *testing.T) {
	surface := newTestSurface(t, 2)
	pane := initialPane(t, surface)
	created, err := surface.SplitPane(pane.ID, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatalf("SplitPane: %v", err)
	}
	layout := surface.Layout()
	if count := DockPaneCount(layout); count != 2 {
		t.Fatalf("docked panes = %d, want 2", count)
	}
	split := parentSplit(t, layout, created.NodeID())
	if len(split.Children) != 2 || split.Children[1] != created.NodeID() {
		t.Fatalf("split children = %v, want the new pane after the reference", split.Children)
	}
	if split.Sizes[0] != 0.5 || split.Sizes[1] != 0.5 {
		t.Fatalf("split sizes = %v, want equal halves", split.Sizes)
	}
	if _, err := surface.SplitPane(created, AxisRow, DirectionAfter); !errors.Is(err, ErrPaneBudget) {
		t.Fatalf("budget error = %v, want ErrPaneBudget", err)
	}

	t.Run("a wider budget adds a third pane to the same row", func(t *testing.T) {
		wide := newTestSurface(t, 4)
		first := initialPane(t, wide)
		second, err := wide.SplitPane(first.ID, AxisRow, DirectionAfter)
		if err != nil {
			t.Fatalf("second SplitPane: %v", err)
		}
		third, err := wide.SplitPane(second, AxisRow, DirectionAfter)
		if err != nil {
			t.Fatalf("third SplitPane: %v", err)
		}
		layout := wide.Layout()
		if count := DockPaneCount(layout); count != 3 {
			t.Fatalf("docked panes = %d, want 3", count)
		}
		ids := DockPaneIDs(layout)
		if ids[0] != first.ID || ids[1] != second || ids[2] != third {
			t.Fatalf("visual order = %v, want the split order", ids)
		}
		split := parentSplit(t, layout, third.NodeID())
		if len(split.Children) != 3 {
			t.Fatalf("children = %d, want the row to gain a slot", len(split.Children))
		}
		total := 0.0
		for _, size := range split.Sizes {
			total += size
		}
		approx(t, total, 1, 1e-12)
		if split.Sizes[1] != 0.25 || split.Sizes[2] != 0.25 {
			t.Fatalf("sizes = %v, want the reference pane's share halved twice", split.Sizes)
		}
	})

	t.Run("a column reference wraps in a new split", func(t *testing.T) {
		column := newTestSurface(t, 4)
		first := initialPane(t, column)
		created, err := column.SplitPane(first.ID, AxisColumn, DirectionBefore)
		if err != nil {
			t.Fatalf("SplitPane: %v", err)
		}
		split := parentSplit(t, column.Layout(), created.NodeID())
		if split.Axis != AxisColumn || split.Children[0] != created.NodeID() {
			t.Fatalf("split = %+v, want a column split with the new pane before", split)
		}
		if split.Children[1] != first.ID.NodeID() {
			t.Fatalf("split = %+v, want the reference pane after the new one", split)
		}
	})

	t.Run("an explicit budget of one refuses every split", func(t *testing.T) {
		single := newTestSurface(t, 1)
		first := initialPane(t, single)
		if _, err := single.SplitPane(first.ID, AxisRow, DirectionAfter); !errors.Is(err, ErrPaneBudget) {
			t.Fatalf("error = %v, want ErrPaneBudget", err)
		}
	})
}

func TestSurfaceSplitRejectsFloatingPane(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	floatID, err := surface.FloatTab(pane.ActiveTabID, nil)
	if err != nil {
		t.Fatalf("FloatTab: %v", err)
	}
	if _, err := surface.SplitPane(floatID, AxisRow, DirectionAfter); !errors.Is(err, ErrSplitRequiresDock) {
		t.Fatalf("error = %v, want ErrSplitRequiresDock", err)
	}
}

func TestSurfaceFloatAndDock(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	tabID := pane.ActiveTabID

	floatID, err := surface.FloatTab(tabID, nil)
	if err != nil {
		t.Fatalf("FloatTab: %v", err)
	}
	layout := surface.Layout()
	if len(layout.Floats) != 1 || layout.Floats[0] != floatID {
		t.Fatalf("floats = %v, want [%s]", layout.Floats, floatID)
	}
	if layout.ActivePaneID != floatID {
		t.Fatalf("active pane = %s, want the new float", layout.ActivePaneID)
	}
	floating := mustPane(t, layout, floatID)
	if floating.Host != HostFloat || len(floating.Tabs) != 1 || floating.Tabs[0] != tabID {
		t.Fatalf("floating pane = %+v, want the floated tab alone", floating)
	}
	rect, err := PaneFloatRect(floating)
	if err != nil {
		t.Fatalf("PaneFloatRect: %v", err)
	}
	if !rect.Equal(CascadeRect(0, FloatDefaultSize, surface.Bounds())) {
		t.Fatalf("float rect = %+v, want the first cascade position", rect)
	}
	docked := mustPane(t, layout, pane.ID)
	if len(docked.Tabs) != 0 {
		t.Fatalf("the source pane still holds %v", docked.Tabs)
	}
	phase, _ := surface.Phase(floatID)
	if phase != PhaseFloating {
		t.Fatalf("phase = %v, want floating", phase)
	}
	visible, _ := surface.PaneVisible(floatID)
	if !visible {
		t.Fatal("a floating panel is visible while the docked area is collapsed")
	}
	if tabVisible, _ := surface.TabVisible(tabID); !tabVisible {
		t.Fatal("a floating panel's only tab is visible")
	}

	if _, err := surface.FloatTab(tabID, nil); !errors.Is(err, ErrFloatRequiresDock) {
		t.Fatalf("floating a floating tab error = %v, want ErrFloatRequiresDock", err)
	}

	if err := surface.DockPane(floatID, nil); err != nil {
		t.Fatalf("DockPane: %v", err)
	}
	layout = surface.Layout()
	if len(layout.Floats) != 0 {
		t.Fatalf("floats = %v, want none after docking", layout.Floats)
	}
	if layout.ActivePaneID != pane.ID {
		t.Fatalf("active pane = %s, want the docked destination", layout.ActivePaneID)
	}
	if _, err := GetPane(layout, floatID.NodeID()); !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("the floating pane must be destroyed, got %v", err)
	}
	docked = mustPane(t, layout, pane.ID)
	if len(docked.Tabs) != 1 || docked.Tabs[0] != tabID || docked.ActiveTabID != tabID {
		t.Fatalf("docked pane = %+v, want the returned tab selected", docked)
	}

	if err := surface.DockPane(pane.ID, nil); !errors.Is(err, ErrDockRequiresFloating) {
		t.Fatalf("docking a docked pane error = %v, want ErrDockRequiresFloating", err)
	}
}

func TestSurfaceFloatCascadeAndPlacement(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	if _, ok, err := surface.AddTab(pane.ID, paneTabFactory("Second")); err != nil || !ok {
		t.Fatalf("AddTab: %v, %v", ok, err)
	}
	layout := surface.Layout()
	tabs := mustPane(t, layout, pane.ID).Tabs

	first, err := surface.FloatTab(tabs[0], nil)
	if err != nil {
		t.Fatalf("first FloatTab: %v", err)
	}
	second, err := surface.FloatTab(tabs[1], nil)
	if err != nil {
		t.Fatalf("second FloatTab: %v", err)
	}
	layout = surface.Layout()
	if len(layout.Floats) != 2 || layout.Floats[0] != first || layout.Floats[1] != second {
		t.Fatalf("floats = %v, want both panels bottom-to-top", layout.Floats)
	}
	firstRect, _ := PaneFloatRect(mustPane(t, layout, first))
	secondRect, _ := PaneFloatRect(mustPane(t, layout, second))
	if !secondRect.Equal(CascadeRect(1, FloatDefaultSize, surface.Bounds())) {
		t.Fatalf("second panel = %+v, want the cascade's second step", secondRect)
	}
	if !firstRect.Rect().Intersects(secondRect.Rect()) {
		t.Fatal("the documented cascade overlaps; the test pins that behavior")
	}

	t.Run("an explicit rectangle is projected into the viewport", func(t *testing.T) {
		extra, ok, err := surface.AddTab(pane.ID, paneTabFactory("Extra"))
		if err != nil || !ok {
			t.Fatalf("AddTab: %v, %v", ok, err)
		}
		explicit := FloatRect{X: 5000, Y: -200, Width: 400, Height: 250}
		id, err := surface.FloatTab(extra, &explicit)
		if err != nil {
			t.Fatalf("FloatTab with a rect: %v", err)
		}
		rect, _ := PaneFloatRect(mustPane(t, surface.Layout(), id))
		assertWithin(t, rect.Rect(), Rect{Width: surface.Bounds().Width, Height: surface.Bounds().Height}, "explicit float")
		if rect.Width != 400 || rect.Height != 250 {
			t.Fatalf("size = %vx%v, want the explicit 400x250", rect.Width, rect.Height)
		}
	})

	t.Run("an invalid rectangle is rejected", func(t *testing.T) {
		extra, ok, err := surface.AddTab(pane.ID, paneTabFactory("Another"))
		if err != nil || !ok {
			t.Fatalf("AddTab: %v, %v", ok, err)
		}
		bad := FloatRect{X: 0, Y: 0, Width: 0, Height: 100}
		if _, err := surface.FloatTab(extra, &bad); !errors.Is(err, ErrInvalidFloatRect) {
			t.Fatalf("error = %v, want ErrInvalidFloatRect", err)
		}
	})

	t.Run("avoid-overlap keeps the panels apart", func(t *testing.T) {
		tight := newTestSurface(t, MaxDockPanes)
		tight.SetPlacementPolicy(AvoidOverlap)
		tightPane := initialPane(t, tight)
		for i := 0; i < 3; i++ {
			if _, ok, err := tight.AddTab(tightPane.ID, paneTabFactory("Extra")); err != nil || !ok {
				t.Fatalf("AddTab: %v, %v", ok, err)
			}
		}
		tabs := mustPane(t, tight.Layout(), tightPane.ID).Tabs
		placed := make([]FloatRect, 0, len(tabs))
		for _, tab := range tabs {
			if _, err := tight.FloatTab(tab, nil); err != nil {
				t.Fatalf("FloatTab: %v", err)
			}
			layout := tight.Layout()
			rect, err := PaneFloatRect(mustPane(t, layout, layout.Floats[len(layout.Floats)-1]))
			if err != nil {
				t.Fatalf("PaneFloatRect: %v", err)
			}
			for i, other := range placed {
				if rect.Rect().Intersects(other.Rect()) {
					t.Fatalf("panel %d at %+v overlaps panel %d at %+v", len(placed), rect, i, other)
				}
			}
			placed = append(placed, rect)
		}
		if tight.PlacementPolicy() != AvoidOverlap {
			t.Fatal("the policy is readable back")
		}
	})
}

func TestSurfaceFocusRaisesFloats(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	if _, ok, err := surface.AddTab(pane.ID, paneTabFactory("Second")); err != nil || !ok {
		t.Fatalf("AddTab: %v, %v", ok, err)
	}
	tabs := mustPane(t, surface.Layout(), pane.ID).Tabs
	first, _ := surface.FloatTab(tabs[0], nil)
	second, _ := surface.FloatTab(tabs[1], nil)
	if surface.Layout().Floats[1] != second {
		t.Fatalf("floats = %v, want %s on top", surface.Layout().Floats, second)
	}

	changed, err := surface.FocusPane(first)
	if err != nil || !changed {
		t.Fatalf("FocusPane = %v, %v; want a change", changed, err)
	}
	if got := surface.Layout().Floats; got[1] != first {
		t.Fatalf("floats = %v, want %s raised", got, first)
	}
	if changed, err := surface.FocusPane(first); err != nil || changed {
		t.Fatalf("raising the raised panel = %v, %v; want no change", changed, err)
	}

	dockPane := mustPane(t, surface.Layout(), pane.ID)
	changed, err = surface.FocusPane(dockPane.ID)
	if err != nil || !changed {
		t.Fatalf("focusing the docked pane = %v, %v; want a change", changed, err)
	}
	if surface.Layout().ActivePaneID != dockPane.ID {
		t.Fatalf("active pane = %s, want %s", surface.Layout().ActivePaneID, dockPane.ID)
	}
	if changed, _ := surface.FocusPane(dockPane.ID); changed {
		t.Fatal("focusing the focused docked pane reports no change")
	}
}

func TestSurfaceMoveFloat(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	floatID, err := surface.FloatTab(pane.ActiveTabID, nil)
	if err != nil {
		t.Fatalf("FloatTab: %v", err)
	}
	if err := surface.MoveFloat(floatID, 300, 240); err != nil {
		t.Fatalf("MoveFloat: %v", err)
	}
	rect, _ := PaneFloatRect(mustPane(t, surface.Layout(), floatID))
	if rect.X != 300 || rect.Y != 240 {
		t.Fatalf("rect = %+v, want (300, 240)", rect)
	}
	if rect.Width != FloatDefaultSize.Width || rect.Height != FloatDefaultSize.Height {
		t.Fatalf("a move keeps the size, got %vx%v", rect.Width, rect.Height)
	}
	if err := surface.MoveFloat(floatID, 5000, 5000); err != nil {
		t.Fatalf("MoveFloat past the edge: %v", err)
	}
	rect, _ = PaneFloatRect(mustPane(t, surface.Layout(), floatID))
	if rect.X != 620 || rect.Y != 500 {
		t.Fatalf("rect = %+v, want the 620/500 bottom-right limit", rect)
	}
	if err := surface.MoveFloat(pane.ID, 0, 0); err == nil {
		t.Fatal("moving a docked pane must fail")
	}
}

func TestSurfaceResizeFloat(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	floatID, _ := surface.FloatTab(pane.ActiveTabID, nil)

	if err := surface.ResizeFloat(floatID, FloatRect{X: 100, Y: 100, Width: 500, Height: 400}); err != nil {
		t.Fatalf("ResizeFloat: %v", err)
	}
	rect, _ := PaneFloatRect(mustPane(t, surface.Layout(), floatID))
	if rect.Width != 500 || rect.Height != 400 {
		t.Fatalf("rect = %+v, want the recorded size", rect)
	}

	if err := surface.ResizeFloat(floatID, FloatRect{X: 100, Y: 100, Width: 5000, Height: 5000}); err != nil {
		t.Fatalf("ResizeFloat past the edge: %v", err)
	}
	rect, _ = PaneFloatRect(mustPane(t, surface.Layout(), floatID))
	assertWithin(t, rect.Rect(), Rect{Width: surface.Bounds().Width, Height: surface.Bounds().Height}, "resized float")
	if rect.X != 100 || rect.Y != 100 {
		t.Fatalf("a resize keeps its origin, got %+v", rect)
	}

	if err := surface.ResizeFloat(floatID, FloatRect{X: 100, Y: 100, Width: 1, Height: 1}); err != nil {
		t.Fatalf("ResizeFloat below the minimum: %v", err)
	}
	rect, _ = PaneFloatRect(mustPane(t, surface.Layout(), floatID))
	if rect.Width != FloatMinSize.Width || rect.Height != FloatMinSize.Height {
		t.Fatalf("rect = %+v, want the minimum size", rect)
	}

	if err := surface.ResizeFloat(floatID, FloatRect{X: 0, Y: 0, Width: 0, Height: 100}); !errors.Is(err, ErrInvalidFloatRect) {
		t.Fatalf("error = %v, want ErrInvalidFloatRect", err)
	}
	if err := surface.ResizeFloat(pane.ID, FloatRect{Width: 100, Height: 100}); err == nil {
		t.Fatal("resizing a docked pane must fail")
	}
}

func TestSurfaceResizeSplit(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	created, err := surface.SplitPane(pane.ID, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatalf("SplitPane: %v", err)
	}
	splitID := parentSplit(t, surface.Layout(), created.NodeID()).ID

	if err := surface.ResizeSplit(splitID, []float64{0.3, 0.7}, MinPaneFraction); err != nil {
		t.Fatalf("ResizeSplit: %v", err)
	}
	split := mustSplit(t, surface.Layout(), splitID)
	approx(t, split.Sizes[0], 0.3, 1e-12)
	approx(t, split.Sizes[1], 0.7, 1e-12)

	if err := surface.ResizeSplit(splitID, []float64{0.02, 0.98}, MinPaneFraction); err != nil {
		t.Fatalf("ResizeSplit under the floor: %v", err)
	}
	split = mustSplit(t, surface.Layout(), splitID)
	approx(t, split.Sizes[0], MinPaneFraction, 1e-9)
	approx(t, split.Sizes[1], 1-MinPaneFraction, 1e-9)

	if err := surface.ResizeSplit(splitID, []float64{1}, MinPaneFraction); err == nil {
		t.Fatal("a size list that does not match the split must fail")
	}
	if err := surface.ResizeSplit("split99", []float64{0.5, 0.5}, MinPaneFraction); err == nil {
		t.Fatal("an unknown split must fail")
	}
}

func TestSurfaceCloseTab(t *testing.T) {
	t.Run("a floating panel closes with its tab", func(t *testing.T) {
		surface := newTestSurface(t, MaxDockPanes)
		pane := initialPane(t, surface)
		floatID, _ := surface.FloatTab(pane.ActiveTabID, nil)
		layout := surface.Layout()
		floating := mustPane(t, layout, floatID)
		if err := surface.CloseTab(floating.Tabs[0]); err != nil {
			t.Fatalf("CloseTab: %v", err)
		}
		layout = surface.Layout()
		if len(layout.Floats) != 0 {
			t.Fatalf("floats = %v, want none", layout.Floats)
		}
		if _, err := GetPane(layout, floatID.NodeID()); !errors.Is(err, ErrUnknownNode) {
			t.Fatalf("the panel must be destroyed, got %v", err)
		}
		if layout.ActivePaneID != pane.ID {
			t.Fatalf("active pane = %s, want focus reseated to %s", layout.ActivePaneID, pane.ID)
		}
	})

	t.Run("a docked pane keeps its neighbour selected", func(t *testing.T) {
		surface := newTestSurface(t, MaxDockPanes)
		pane := initialPane(t, surface)
		first := pane.ActiveTabID
		second, _, _ := surface.AddTab(pane.ID, paneTabFactory("Second"))
		third, _, _ := surface.AddTab(pane.ID, paneTabFactory("Third"))
		if err := surface.CloseTab(third); err != nil {
			t.Fatalf("CloseTab: %v", err)
		}
		docked := mustPane(t, surface.Layout(), pane.ID)
		if docked.ActiveTabID != second {
			t.Fatalf("active tab = %s, want the previous neighbour %s", docked.ActiveTabID, second)
		}
		if err := surface.CloseTab(second); err != nil {
			t.Fatalf("CloseTab: %v", err)
		}
		docked = mustPane(t, surface.Layout(), pane.ID)
		if docked.ActiveTabID != first {
			t.Fatalf("active tab = %s, want %s", docked.ActiveTabID, first)
		}
		if err := surface.CloseTab("tab99"); !errors.Is(err, ErrTabNotFound) {
			t.Fatalf("error = %v, want ErrTabNotFound", err)
		}
	})
}

func TestSurfaceSettle(t *testing.T) {
	t.Run("an emptied pane is merged away", func(t *testing.T) {
		surface := newTestSurface(t, MaxDockPanes)
		pane := initialPane(t, surface)
		second, err := surface.SplitPane(pane.ID, AxisRow, DirectionAfter)
		if err != nil {
			t.Fatalf("SplitPane: %v", err)
		}
		if err := surface.OpenTab(second, testTab("tab9", "Second"), 0); err != nil {
			t.Fatalf("OpenTab: %v", err)
		}
		if surface.Settle() {
			t.Fatal("a second pane holding a tab settles nothing")
		}
		if err := surface.CloseTab("tab9"); err != nil {
			t.Fatalf("CloseTab: %v", err)
		}
		if count := DockPaneCount(surface.Layout()); count != 2 {
			t.Fatalf("docked panes = %d, want the emptied pane still present before settling", count)
		}
		if !surface.Settle() {
			t.Fatal("Settle must merge the emptied pane")
		}
		layout := surface.Layout()
		if count := DockPaneCount(layout); count != 1 {
			t.Fatalf("docked panes = %d, want one after settling", count)
		}
		if layout.RootID != pane.ID.NodeID() {
			t.Fatalf("root = %s, want the surviving pane", layout.RootID)
		}
		if count := splitCount(layout); count != 0 {
			t.Fatalf("splits = %d, want the split collapsed away", count)
		}
		if layout.ActivePaneID != pane.ID {
			t.Fatalf("active pane = %s, want focus moved to the survivor", layout.ActivePaneID)
		}
	})

	t.Run("the root pane is left empty", func(t *testing.T) {
		surface := newTestSurface(t, MaxDockPanes)
		pane := initialPane(t, surface)
		if err := surface.CloseTab(pane.ActiveTabID); err != nil {
			t.Fatalf("CloseTab: %v", err)
		}
		if surface.Settle() {
			t.Fatal("the root pane cannot be merged, so settling changes nothing")
		}
		if got := DockPaneCount(surface.Layout()); got != 1 {
			t.Fatalf("docked panes = %d, want the empty root", got)
		}
	})

	t.Run("a three-way split loses one child and renormalizes", func(t *testing.T) {
		surface := newTestSurface(t, MaxDockPanes)
		pane := initialPane(t, surface)
		second, _ := surface.SplitPane(pane.ID, AxisRow, DirectionAfter)
		third, _ := surface.SplitPane(second, AxisRow, DirectionAfter)
		if err := surface.OpenTab(second, testTab("tab9", "Middle"), 0); err != nil {
			t.Fatalf("OpenTab: %v", err)
		}
		if err := surface.OpenTab(third, testTab("tab8", "Last"), 0); err != nil {
			t.Fatalf("OpenTab: %v", err)
		}
		if err := surface.CloseTab("tab9"); err != nil {
			t.Fatalf("CloseTab: %v", err)
		}
		if !surface.Settle() {
			t.Fatal("Settle must merge the emptied middle pane")
		}
		layout := surface.Layout()
		if count := DockPaneCount(layout); count != 2 {
			t.Fatalf("docked panes = %d, want two", count)
		}
		split := parentSplit(t, layout, third.NodeID())
		total := 0.0
		for _, size := range split.Sizes {
			total += size
		}
		approx(t, total, 1, 1e-12)
	})
}

func TestSurfaceOpenTabGuards(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	if err := surface.OpenTab(pane.ID, testTab(pane.ActiveTabID, "Duplicate"), 0); err == nil {
		t.Fatal("reusing a tab id must fail")
	}
	if err := surface.OpenTab("pane99", testTab("tab99", "Nope"), 0); !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("error = %v, want ErrUnknownNode", err)
	}
	if _, ok, err := surface.AddTab(pane.ID, nil); err != nil || ok {
		t.Fatalf("AddTab without a factory = %v, %v; want no change", ok, err)
	}
	floatID, _ := surface.FloatTab(pane.ActiveTabID, nil)
	if _, ok, err := surface.AddTab(floatID, paneTabFactory("Nope")); err != nil || ok {
		t.Fatalf("AddTab on a floating pane = %v, %v; want no change", ok, err)
	}
	if err := surface.OpenTab(floatID, testTab("tab98", "Nope"), 0); !errors.Is(err, ErrSplitRequiresDock) {
		t.Fatalf("OpenTab on a floating pane error = %v, want ErrSplitRequiresDock", err)
	}
}

func TestSurfaceActiveDockPane(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	active, err := surface.ActiveDockPaneID()
	if err != nil || active != pane.ID {
		t.Fatalf("ActiveDockPaneID = %s, %v; want %s", active, err, pane.ID)
	}
	floatID, _ := surface.FloatTab(pane.ActiveTabID, nil)
	active, err = surface.ActiveDockPaneID()
	if err != nil || active != pane.ID {
		t.Fatalf("with a float focused ActiveDockPaneID = %s, %v; want the docked pane", active, err)
	}
	if layout := surface.Layout(); layout.ActivePaneID != floatID {
		t.Fatalf("active pane = %s, want the float", layout.ActivePaneID)
	}
}

func TestSurfaceMoveReorderAndPlaceTab(t *testing.T) {
	t.Run("a cross-pane move takes the neighbour selection", func(t *testing.T) {
		surface, paneID, tabs := threeTabSurface(t)
		second, err := surface.SplitPane(paneID, AxisRow, DirectionAfter)
		if err != nil {
			t.Fatalf("SplitPane: %v", err)
		}
		if err := surface.MoveTab(tabs[1], second, 0); err != nil {
			t.Fatalf("MoveTab: %v", err)
		}
		layout := surface.Layout()
		source := mustPane(t, layout, paneID)
		if len(source.Tabs) != 2 || source.Tabs[0] != tabs[0] || source.Tabs[1] != tabs[2] {
			t.Fatalf("source strip = %v, want the remaining two tabs", source.Tabs)
		}
		if source.ActiveTabID != tabs[0] && source.ActiveTabID != tabs[2] {
			t.Fatalf("source active tab = %s, want one of the remaining tabs", source.ActiveTabID)
		}
		target := mustPane(t, layout, second)
		if len(target.Tabs) != 1 || target.Tabs[0] != tabs[1] || target.ActiveTabID != tabs[1] {
			t.Fatalf("target strip = %v, want the moved tab selected", target.Tabs)
		}
		if layout.ActivePaneID != second {
			t.Fatalf("active pane = %s, want the destination", layout.ActivePaneID)
		}

		if err := surface.MoveTab(tabs[0], paneID, 0); err == nil {
			t.Fatal("moving inside one pane must fail; ReorderTab owns that")
		}
		floatID, err := surface.FloatTab(tabs[0], nil)
		if err != nil {
			t.Fatalf("FloatTab: %v", err)
		}
		if err := surface.MoveTab(tabs[2], floatID, 0); err == nil {
			t.Fatal("a floating destination must fail")
		}
		if err := surface.MoveTab(tabs[0], second, 0); err == nil {
			t.Fatal("a floating source must fail; DockPane owns that")
		}
	})

	t.Run("a reorder moves the chip to the slot without it", func(t *testing.T) {
		surface, paneID, tabs := threeTabSurface(t)
		if err := surface.ReorderTab(tabs[0], 2); err != nil {
			t.Fatalf("ReorderTab: %v", err)
		}
		strip := mustPane(t, surface.Layout(), paneID).Tabs
		if !equalTitles(tabTitles(t, surface.Layout(), strip), []string{"Second", "Third", "Guide"}) {
			t.Fatalf("strip = %v, want the first tab at the end", tabTitles(t, surface.Layout(), strip))
		}
		if err := surface.ReorderTab("tab99", 0); !errors.Is(err, ErrTabNotFound) {
			t.Fatalf("error = %v, want ErrTabNotFound", err)
		}
	})

	t.Run("a place inside its own pane reports no change at its own slot", func(t *testing.T) {
		surface, paneID, tabs := threeTabSurface(t)
		if changed, err := surface.PlaceTab(tabs[0], paneID, 0); err != nil || changed {
			t.Fatalf("PlaceTab at its own slot = %v, %v; want no change", changed, err)
		}
		if changed, err := surface.PlaceTab(tabs[1], paneID, 2); err != nil || changed {
			t.Fatalf("PlaceTab just past its own chip = %v, %v; want no change", changed, err)
		}
		if changed, err := surface.PlaceTab(tabs[1], paneID, 3); err != nil || !changed {
			t.Fatalf("PlaceTab after the last chip = %v, %v; want a change", changed, err)
		}
		strip := mustPane(t, surface.Layout(), paneID).Tabs
		if !equalTitles(tabTitles(t, surface.Layout(), strip), []string{"Guide", "Third", "Second"}) {
			t.Fatalf("strip = %v, want the second tab moved to the end", tabTitles(t, surface.Layout(), strip))
		}
	})

	t.Run("a place from a floating panel docks at the slot", func(t *testing.T) {
		surface, paneID, tabs := threeTabSurface(t)
		floatID, err := surface.FloatTab(tabs[0], nil)
		if err != nil {
			t.Fatalf("FloatTab: %v", err)
		}
		if changed, err := surface.PlaceTab(tabs[0], paneID, 1); err != nil || !changed {
			t.Fatalf("PlaceTab from a float = %v, %v; want a change", changed, err)
		}
		layout := surface.Layout()
		if len(layout.Floats) != 0 {
			t.Fatalf("floats = %v, want the panel destroyed by the return", layout.Floats)
		}
		if _, err := GetPane(layout, floatID.NodeID()); !errors.Is(err, ErrUnknownNode) {
			t.Fatalf("the floating pane must be gone, got %v", err)
		}
		strip := mustPane(t, layout, paneID).Tabs
		if !equalTitles(tabTitles(t, layout, strip), []string{"Second", "Guide", "Third"}) {
			t.Fatalf("strip = %v, want the returned tab at slot 1", tabTitles(t, layout, strip))
		}
	})

	t.Run("a floating destination plans nothing", func(t *testing.T) {
		surface, _, tabs := threeTabSurface(t)
		floatID, err := surface.FloatTab(tabs[0], nil)
		if err != nil {
			t.Fatalf("FloatTab: %v", err)
		}
		if changed, err := surface.PlaceTab(tabs[1], floatID, 0); err != nil || changed {
			t.Fatalf("PlaceTab on a float = %v, %v; want no change", changed, err)
		}
	})
}

func TestSurfaceDockPaneAt(t *testing.T) {
	surface, paneID, tabs := threeTabSurface(t)
	floatID, err := surface.FloatTab(tabs[0], nil)
	if err != nil {
		t.Fatalf("FloatTab: %v", err)
	}
	if err := surface.DockPaneAt(floatID, &paneID, 0); err != nil {
		t.Fatalf("DockPaneAt: %v", err)
	}
	strip := mustPane(t, surface.Layout(), paneID).Tabs
	if !equalTitles(tabTitles(t, surface.Layout(), strip), []string{"Guide", "Second", "Third"}) {
		t.Fatalf("strip = %v, want the returned tab first", tabTitles(t, surface.Layout(), strip))
	}
	if _, err := GetPane(surface.Layout(), floatID.NodeID()); !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("the floating pane must be gone, got %v", err)
	}
}

func TestSurfacePhaseErrors(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	if _, err := surface.Phase("pane99"); !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("error = %v, want ErrUnknownNode", err)
	}
	if _, err := surface.PaneVisible("pane99"); !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("error = %v, want ErrUnknownNode", err)
	}
	if _, err := surface.TabVisible("tab99"); !errors.Is(err, ErrTabHasNoPane) {
		t.Fatalf("error = %v, want ErrTabHasNoPane", err)
	}
}

func TestSurfaceBoundsAndBudgetMutation(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	surface.SetBounds(FloatBounds{Top: 50, Width: 500, Height: 400})
	if got := surface.Bounds(); got.Top != 50 || got.Width != 500 {
		t.Fatalf("bounds = %+v", got)
	}
	pane := initialPane(t, surface)
	floatID, _ := surface.FloatTab(pane.ActiveTabID, nil)
	rect, _ := PaneFloatRect(mustPane(t, surface.Layout(), floatID))
	if rect.Y < 50 || rect.Width > 500 {
		t.Fatalf("a panel placed after the resize = %+v, want it inside the new viewport", rect)
	}
	surface.SetBudget(0)
	if surface.Budget() != 1 {
		t.Fatalf("a budget below one is raised to one, got %d", surface.Budget())
	}
	surface.SetBudget(3)
	if surface.Budget() != 3 {
		t.Fatalf("budget = %d, want 3", surface.Budget())
	}
}
