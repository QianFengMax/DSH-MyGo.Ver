package dockkit

import "testing"

// testTab builds a tab record whose identity and content are distinct so a test
// can tell a copy apart from the original.
func testTab(id TabID, title string) TabRecord {
	return TabRecord{ID: id, Kind: "document", ContentID: "content:" + string(id), Title: title}
}

// paneTabFactory builds a tab for a seeded pane.
func paneTabFactory(title string) TabFactory {
	return func(id TabID) TabRecord { return testTab(id, title) }
}

// newTestSurface builds a surface with the default viewport and cascade policy,
// holding one seeded tab.
func newTestSurface(t *testing.T, budget int) *Surface {
	t.Helper()
	return NewSurface(NewIDMinter(0), paneTabFactory("Guide"), ModePush, budget,
		FloatBounds{Top: 0, Width: 1000, Height: 800}, CascadePlacement)
}

// manualState assembles a layout from explicit nodes, for the geometry tests
// that need a tree before any machine transition exists.
func manualState(t *testing.T, root NodeID, nodes []LayoutNode, tabs []TabRecord, floats []PaneID, active PaneID, expanded bool) LayoutState {
	t.Helper()
	state := LayoutState{
		Nodes:        map[NodeID]LayoutNode{},
		Tabs:         map[TabID]TabRecord{},
		RootID:       root,
		Floats:       floats,
		ActivePaneID: active,
		Expanded:     expanded,
		Mode:         ModePush,
	}
	for _, node := range nodes {
		state.Nodes[node.NodeID()] = node
	}
	for _, tab := range tabs {
		state.Tabs[tab.ID] = tab
	}
	if state.Floats == nil {
		state.Floats = []PaneID{}
	}
	return state
}

// rowSplitState is a two-pane row split with the given fractions, both panes
// docked and holding one tab each.
func rowSplitState(t *testing.T, sizes ...float64) (LayoutState, []PaneID) {
	t.Helper()
	children := make([]NodeID, 0, len(sizes))
	panes := make([]PaneID, 0, len(sizes))
	nodes := make([]LayoutNode, 0, len(sizes)+1)
	tabs := make([]TabRecord, 0, len(sizes))
	for i := range sizes {
		paneID := PaneID("pane" + string(rune('1'+i)))
		tabID := TabID("tab" + string(rune('1'+i)))
		tab := testTab(tabID, "Tab "+string(rune('A'+i)))
		tabs = append(tabs, tab)
		nodes = append(nodes, PaneNode{ID: paneID, Host: HostDock, Tabs: []TabID{tabID}, ActiveTabID: tabID})
		children = append(children, paneID.NodeID())
		panes = append(panes, paneID)
	}
	nodes = append(nodes, SplitNode{ID: "split1", Axis: AxisRow, Children: children, Sizes: sizes})
	state := manualState(t, "split1", nodes, tabs, nil, panes[0], true)
	return state, panes
}

// mustPane reads a pane or fails the test.
func mustPane(t *testing.T, state LayoutState, id PaneID) PaneNode {
	t.Helper()
	pane, err := GetPane(state, id.NodeID())
	if err != nil {
		t.Fatalf("GetPane(%s): %v", id, err)
	}
	return pane
}

// mustSplit reads a split or fails the test.
func mustSplit(t *testing.T, state LayoutState, id SplitID) SplitNode {
	t.Helper()
	split, err := GetSplit(state, id.NodeID())
	if err != nil {
		t.Fatalf("GetSplit(%s): %v", id, err)
	}
	return split
}

// threeTabSurface builds an expanded surface whose docked pane holds three
// tabs, and returns it with that pane's id and its tabs in strip order.
func threeTabSurface(t *testing.T) (*Surface, PaneID, []TabID) {
	t.Helper()
	surface := newTestSurface(t, MaxDockPanes)
	surface.SetExpanded(true)
	pane := initialPane(t, surface)
	for _, title := range []string{"Second", "Third"} {
		if _, ok, err := surface.AddTab(pane.ID, paneTabFactory(title)); err != nil || !ok {
			t.Fatalf("AddTab(%s): %v, %v", title, ok, err)
		}
	}
	return surface, pane.ID, mustPane(t, surface.Layout(), pane.ID).Tabs
}

// tabTitles maps a tab id list to its records' titles, for order assertions.
func tabTitles(t *testing.T, state LayoutState, tabs []TabID) []string {
	t.Helper()
	out := make([]string, 0, len(tabs))
	for _, id := range tabs {
		tab, err := GetTab(state, id)
		if err != nil {
			t.Fatalf("GetTab(%s): %v", id, err)
		}
		out = append(out, tab.Title)
	}
	return out
}

// equalTitles reports whether two title lists agree in order.
func equalTitles(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// assertWithin fails when rect escapes container.
func assertWithin(t *testing.T, rect, container Rect, label string) {
	t.Helper()
	const eps = 1e-9
	if rect.X < container.X-eps || rect.Y < container.Y-eps ||
		rect.Right() > container.Right()+eps || rect.Bottom() > container.Bottom()+eps {
		t.Fatalf("%s %+v escapes %+v", label, rect, container)
	}
}
