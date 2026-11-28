package dockkit

import (
	"errors"
	"testing"
)

func TestIDMinter(t *testing.T) {
	minter := NewIDMinter(0)
	if got := minter.Next("pane"); got != "pane1" {
		t.Fatalf("first id = %q, want pane1", got)
	}
	if got := minter.Next("tab"); got != "tab2" {
		t.Fatalf("second id = %q, want tab2: the counter is shared across prefixes", got)
	}
	if got := minter.Used(); got != 2 {
		t.Fatalf("Used() = %d, want 2", got)
	}
	seeded := NewIDMinter(7)
	if got := seeded.Next("float"); got != "float8" {
		t.Fatalf("a seeded minter continues from its seed, got %q", got)
	}
}

func TestCreateInitialState(t *testing.T) {
	minter := NewIDMinter(0)
	state := CreateInitialState(minter, paneTabFactory("Guide"), ModePush)

	if state.Expanded {
		t.Fatal("the initial state is collapsed")
	}
	if state.Mode != ModePush {
		t.Fatalf("mode = %v, want push", state.Mode)
	}
	if len(state.Floats) != 0 {
		t.Fatalf("floats = %v, want none", state.Floats)
	}
	if minter.Used() != 2 {
		t.Fatalf("minter used %d ids, want pane and tab", minter.Used())
	}
	pane := mustPane(t, state, state.ActivePaneID)
	if state.RootID != pane.ID.NodeID() {
		t.Fatalf("root = %s, want the initial pane %s", state.RootID, pane.ID)
	}
	if pane.Host != HostDock || len(pane.Tabs) != 1 || pane.ActiveTabID != pane.Tabs[0] {
		t.Fatalf("initial pane = %+v, want one docked tab selected", pane)
	}
	if pane.Rect != nil {
		t.Fatalf("a docked pane has no rectangle, got %+v", pane.Rect)
	}
	tab, err := GetTab(state, pane.ActiveTabID)
	if err != nil {
		t.Fatalf("GetTab: %v", err)
	}
	if tab.Title != "Guide" || tab.ContentID == "" {
		t.Fatalf("tab = %+v, want the factory's record", tab)
	}

	empty := CreateInitialState(NewIDMinter(0), nil, ModeFullscreen)
	pane = mustPane(t, empty, empty.ActivePaneID)
	if len(pane.Tabs) != 0 || pane.ActiveTabID != "" {
		t.Fatalf("an empty initial pane = %+v, want no tabs", pane)
	}
	if len(empty.Tabs) != 0 {
		t.Fatalf("tabs = %v, want none", empty.Tabs)
	}
	if empty.Mode != ModeFullscreen {
		t.Fatalf("mode = %v, want fullscreen", empty.Mode)
	}
}

func TestNodeReaders(t *testing.T) {
	state, panes := rowSplitState(t, 0.5, 0.5)

	if _, err := GetNode(state, "pane99"); !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("unknown node error = %v, want ErrUnknownNode", err)
	}
	if _, err := GetPane(state, "split1"); !errors.Is(err, ErrNotPane) {
		t.Fatalf("split as pane error = %v, want ErrNotPane", err)
	}
	if _, err := GetSplit(state, panes[0].NodeID()); !errors.Is(err, ErrNotSplit) {
		t.Fatalf("pane as split error = %v, want ErrNotSplit", err)
	}
	if _, err := GetTab(state, "tab99"); !errors.Is(err, ErrUnknownTab) {
		t.Fatalf("unknown tab error = %v, want ErrUnknownTab", err)
	}
	node, err := GetNode(state, state.RootID)
	if err != nil || node.Kind() != KindSplit || node.NodeID() != state.RootID {
		t.Fatalf("root node = %+v, %v", node, err)
	}
}

func TestTreeNavigation(t *testing.T) {
	state, panes := rowSplitState(t, 0.5, 0.5)

	if got := DockPaneIDs(state); len(got) != 2 || got[0] != panes[0] || got[1] != panes[1] {
		t.Fatalf("DockPaneIDs = %v, want %v in visual order", got, panes)
	}
	if got := DockPaneCount(state); got != 2 {
		t.Fatalf("DockPaneCount = %d, want 2", got)
	}
	if got := FirstDockPaneID(state); got != panes[0] {
		t.Fatalf("FirstDockPaneID = %s, want %s", got, panes[0])
	}
	if got := TopRightPaneID(state); got != panes[1] {
		t.Fatalf("TopRightPaneID = %s, want the row's last child %s", got, panes[1])
	}
	parent := FindParent(state, panes[1].NodeID())
	if parent == nil || parent.ID != "split1" {
		t.Fatalf("parent = %+v, want split1", parent)
	}
	if FindParent(state, state.RootID) != nil {
		t.Fatal("the root has no parent")
	}
	found, err := FindTabPane(state, testTab("tab1", "").ID)
	if err != nil || found.ID != panes[0] {
		t.Fatalf("FindTabPane = %v, %v", found.ID, err)
	}
	if _, err := FindTabPane(state, "tab99"); !errors.Is(err, ErrTabHasNoPane) {
		t.Fatalf("unknown tab pane error = %v, want ErrTabHasNoPane", err)
	}
}

func TestColumnTopRight(t *testing.T) {
	nodes := []LayoutNode{
		PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
		PaneNode{ID: "pane2", Host: HostDock, Tabs: []TabID{"tab2"}, ActiveTabID: "tab2"},
		SplitNode{ID: "split1", Axis: AxisColumn, Children: []NodeID{"pane1", "pane2"}, Sizes: []float64{0.5, 0.5}},
	}
	state := manualState(t, "split1", nodes, []TabRecord{testTab("tab1", "A"), testTab("tab2", "B")}, nil, "pane1", true)
	if got := TopRightPaneID(state); got != "pane1" {
		t.Fatalf("TopRightPaneID = %s, want the column's first child pane1", got)
	}
	if got := FirstDockPaneID(state); got != "pane1" {
		t.Fatalf("FirstDockPaneID = %s, want pane1", got)
	}
}

func TestFloatHelpers(t *testing.T) {
	rect := FloatRect{X: 10, Y: 20, Width: 300, Height: 200}
	floating := PaneNode{ID: "float1", Host: HostFloat, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1", Rect: &rect}
	docked := PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"}

	got, err := PaneFloatRect(floating)
	if err != nil || !got.Equal(rect) {
		t.Fatalf("PaneFloatRect = %+v, %v", got, err)
	}
	if _, err := PaneFloatRect(docked); !errors.Is(err, ErrNotFloating) {
		t.Fatalf("docked pane rect error = %v, want ErrNotFloating", err)
	}
	if id, err := OnlyTabID(floating); err != nil || id != "tab1" {
		t.Fatalf("OnlyTabID = %q, %v", id, err)
	}
	if id, err := OnlyTabID(docked); err != nil || id != "tab1" {
		t.Fatalf("a docked pane's only tab reads too: %q, %v", id, err)
	}
	twoTabs := PaneNode{ID: "pane2", Host: HostDock, Tabs: []TabID{"a", "b"}, ActiveTabID: "a"}
	if _, err := OnlyTabID(twoTabs); !errors.Is(err, ErrNotExactlyOneTab) {
		t.Fatalf("two-tab pane error = %v, want ErrNotExactlyOneTab", err)
	}
	empty := PaneNode{ID: "pane3", Host: HostDock}
	if _, err := OnlyTabID(empty); !errors.Is(err, ErrNotExactlyOneTab) {
		t.Fatalf("empty pane tab error = %v, want ErrNotExactlyOneTab", err)
	}

	state := manualState(t, "pane1", []LayoutNode{
		PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
		floating,
	}, []TabRecord{testTab("tab1", "A")}, []PaneID{"float1"}, "float1", true)
	if index, err := FloatIndex(state, "float1"); err != nil || index != 0 {
		t.Fatalf("FloatIndex = %d, %v", index, err)
	}
	if _, err := FloatIndex(state, "pane1"); !errors.Is(err, ErrNotInZOrder) {
		t.Fatalf("docked pane z error = %v, want ErrNotInZOrder", err)
	}
}

func TestNormalizeSizes(t *testing.T) {
	cases := []struct {
		name  string
		sizes []float64
		want  []float64
	}{
		{"already normalized is copied unchanged", []float64{0.25, 0.75}, []float64{0.25, 0.75}},
		{"weights are scaled", []float64{1, 3}, []float64{0.25, 0.75}},
		{"three weights", []float64{2, 1, 1}, []float64{0.5, 0.25, 0.25}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeSizes(tc.sizes)
			if err != nil {
				t.Fatalf("NormalizeSizes: %v", err)
			}
			for i := range got {
				approx(t, got[i], tc.want[i], 1e-12)
			}
			if &got[0] == &tc.sizes[0] {
				t.Fatal("the result must be a fresh slice")
			}
		})
	}
	if _, err := NormalizeSizes(nil); !errors.Is(err, ErrSizesNotNormalizable) {
		t.Fatalf("empty sizes error = %v, want ErrSizesNotNormalizable", err)
	}
	if _, err := NormalizeSizes([]float64{0, 0}); !errors.Is(err, ErrSizesNotNormalizable) {
		t.Fatalf("zero sizes error = %v, want ErrSizesNotNormalizable", err)
	}
}

func TestInsertRemoveAt(t *testing.T) {
	items := []string{"a", "b", "c"}

	inserted := InsertAt(items, 1, "x")
	if len(inserted) != 4 || inserted[0] != "a" || inserted[1] != "x" || inserted[3] != "c" {
		t.Fatalf("InsertAt = %v", inserted)
	}
	if got := InsertAt(items, -5, "x"); got[0] != "x" {
		t.Fatalf("a negative slot clamps to the start, got %v", got)
	}
	if got := InsertAt(items, 99, "x"); got[len(got)-1] != "x" {
		t.Fatalf("a slot past the end clamps to the end, got %v", got)
	}
	if len(items) != 3 {
		t.Fatalf("InsertAt mutated its input: %v", items)
	}

	removed := RemoveAt(items, 1)
	if len(removed) != 2 || removed[0] != "a" || removed[1] != "c" {
		t.Fatalf("RemoveAt = %v", removed)
	}
	if got := RemoveAt(items, 99); len(got) != 3 {
		t.Fatalf("an out-of-range index returns a copy, got %v", got)
	}
	if got := RemoveAt(items, -1); len(got) != 3 {
		t.Fatalf("a negative index returns a copy, got %v", got)
	}
	if len(items) != 3 {
		t.Fatalf("RemoveAt mutated its input: %v", items)
	}
}

func TestNeighbourTabID(t *testing.T) {
	tabs := []TabID{"a", "b", "c"}
	cases := []struct {
		name  string
		index int
		want  TabID
	}{
		{"middle takes the previous neighbour", 1, "a"},
		{"first takes the new first", 0, "b"},
		{"last takes the previous", 2, "b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NeighbourTabID(tabs, tc.index); got != tc.want {
				t.Fatalf("NeighbourTabID(%d) = %q, want %q", tc.index, got, tc.want)
			}
		})
	}
	if got := NeighbourTabID([]TabID{"a"}, 0); got != "" {
		t.Fatalf("a pane losing its only tab has no neighbour, got %q", got)
	}
	if got := NeighbourTabID(nil, 0); got != "" {
		t.Fatalf("an empty strip has no neighbour, got %q", got)
	}
}

func TestRectHelpers(t *testing.T) {
	rect := Rect{X: 10, Y: 20, Width: 100, Height: 50}
	left, right := rect.SplitHorizontally(40)
	if left.Width != 30 || right.X != 40 || right.Width != 70 {
		t.Fatalf("SplitHorizontally = %+v / %+v", left, right)
	}
	top, bottom := rect.SplitVertically(30)
	if top.Height != 10 || bottom.Y != 30 || bottom.Height != 40 {
		t.Fatalf("SplitVertically = %+v / %+v", top, bottom)
	}
	if _, clamped := rect.SplitHorizontally(1000); clamped.Width != 0 {
		t.Fatalf("a split past the right edge leaves nothing, got %+v", clamped)
	}

	if !rect.Intersects(Rect{X: 50, Y: 30, Width: 100, Height: 100}) {
		t.Fatal("overlapping rectangles must intersect")
	}
	if rect.Intersects(Rect{X: 110, Y: 20, Width: 10, Height: 50}) {
		t.Fatal("rectangles that only touch must not intersect")
	}
	if rect.Intersects(Rect{X: 500, Y: 500, Width: 10, Height: 10}) {
		t.Fatal("distant rectangles must not intersect")
	}

	inset := rect.Inset(1, 2, 3, 4)
	want := Rect{X: 14, Y: 21, Width: 94, Height: 46}
	if !inset.Equal(want) {
		t.Fatalf("Inset = %+v, want %+v", inset, want)
	}
	if got := rect.Inset(1000, 1000, 1000, 1000); got.Width != 0 || got.Height != 0 {
		t.Fatalf("an oversized inset clamps at zero, got %+v", got)
	}
}
