package dockkit

import "testing"

func TestDockBoxesRowSplit(t *testing.T) {
	state, panes := rowSplitState(t, 0.25, 0.75)
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 600}
	boxes, err := DockBoxes(state, area)
	if err != nil {
		t.Fatalf("DockBoxes: %v", err)
	}
	if len(boxes) != 2 {
		t.Fatalf("boxes = %d, want one per docked pane", len(boxes))
	}

	first := boxes[0]
	if first.PaneID != panes[0] || first.Column != 0 {
		t.Fatalf("first box = %+v, want %s in column 0", first, panes[0])
	}
	if !first.Rect.Equal(Rect{X: 0, Y: 0, Width: 250, Height: 600}) {
		t.Fatalf("first pane box = %+v, want 250px wide", first.Rect)
	}
	// Column 0 draws the start-edge hairline, so its content starts 0.5px in.
	if !first.Strip.Equal(Rect{X: 0.5, Y: 0, Width: 249.5, Height: StripHeaderHeight}) {
		t.Fatalf("first strip = %+v", first.Strip)
	}
	if !first.ChipRow.Equal(Rect{X: 10.5, Y: 10, Width: 249.5 - StripPaddingStart - StripPaddingEnd, Height: 28}) {
		t.Fatalf("first chip row = %+v", first.ChipRow)
	}
	if !first.Body.Equal(Rect{X: 0.5, Y: 38, Width: 249.5, Height: 562}) {
		t.Fatalf("first body = %+v", first.Body)
	}

	second := boxes[1]
	if second.PaneID != panes[1] || second.Column != 1 {
		t.Fatalf("second box = %+v, want %s in column 1", second, panes[1])
	}
	if !second.Rect.Equal(Rect{X: 250, Y: 0, Width: 750, Height: 600}) {
		t.Fatalf("second pane box = %+v, want 750px wide", second.Rect)
	}
	if second.Strip.X != 250 {
		t.Fatalf("a non-first column draws no start border, strip x = %v", second.Strip.X)
	}
	if second.Body.Y != StripHeaderHeight {
		t.Fatalf("body y = %v, want the %vpx header", second.Body.Y, StripHeaderHeight)
	}
	if first.Rect.Right() != second.Rect.X {
		t.Fatalf("panes must abut: %v vs %v", first.Rect.Right(), second.Rect.X)
	}
}

func TestDockBoxesColumnSplit(t *testing.T) {
	nodes := []LayoutNode{
		PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
		PaneNode{ID: "pane2", Host: HostDock, Tabs: []TabID{"tab2"}, ActiveTabID: "tab2"},
		SplitNode{ID: "split1", Axis: AxisColumn, Children: []NodeID{"pane1", "pane2"}, Sizes: []float64{0.3, 0.7}},
	}
	state := manualState(t, "split1", nodes, []TabRecord{testTab("tab1", "A"), testTab("tab2", "B")}, nil, "pane1", true)
	boxes, err := DockBoxes(state, Rect{X: 0, Y: 0, Width: 400, Height: 600})
	if err != nil {
		t.Fatalf("DockBoxes: %v", err)
	}
	if !boxes[0].Rect.Equal(Rect{X: 0, Y: 0, Width: 400, Height: 180}) {
		t.Fatalf("top pane = %+v, want 30%% of the height", boxes[0].Rect)
	}
	if !boxes[1].Rect.Equal(Rect{X: 0, Y: 180, Width: 400, Height: 420}) {
		t.Fatalf("bottom pane = %+v, want 70%% of the height", boxes[1].Rect)
	}
	if boxes[0].Rect.Bottom() != boxes[1].Rect.Y {
		t.Fatal("stacked panes must abut")
	}
}

func TestDockBoxesNested(t *testing.T) {
	nodes := []LayoutNode{
		PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
		PaneNode{ID: "pane2", Host: HostDock, Tabs: []TabID{"tab2"}, ActiveTabID: "tab2"},
		PaneNode{ID: "pane3", Host: HostDock, Tabs: []TabID{"tab3"}, ActiveTabID: "tab3"},
		SplitNode{ID: "split2", Axis: AxisColumn, Children: []NodeID{"pane2", "pane3"}, Sizes: []float64{0.5, 0.5}},
		SplitNode{ID: "split1", Axis: AxisRow, Children: []NodeID{"pane1", "split2"}, Sizes: []float64{0.5, 0.5}},
	}
	state := manualState(t, "split1", nodes,
		[]TabRecord{testTab("tab1", "A"), testTab("tab2", "B"), testTab("tab3", "C")}, nil, "pane1", true)
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 600}
	boxes, err := DockBoxes(state, area)
	if err != nil {
		t.Fatalf("DockBoxes: %v", err)
	}
	want := []Rect{
		{X: 0, Y: 0, Width: 500, Height: 600},
		{X: 500, Y: 0, Width: 500, Height: 300},
		{X: 500, Y: 300, Width: 500, Height: 300},
	}
	for i, box := range boxes {
		if !box.Rect.Equal(want[i]) {
			t.Fatalf("box %d = %+v, want %+v", i, box.Rect, want[i])
		}
	}
	rects, err := DockNodeRects(state, area)
	if err != nil {
		t.Fatalf("DockNodeRects: %v", err)
	}
	if !rects["split2"].Equal(Rect{X: 500, Y: 0, Width: 500, Height: 600}) {
		t.Fatalf("nested split rect = %+v", rects["split2"])
	}
	if !rects["split1"].Equal(area) {
		t.Fatalf("root split rect = %+v, want the whole area", rects["split1"])
	}
}

func TestDockBoxesTileTheSurface(t *testing.T) {
	cases := []struct {
		name  string
		nodes []LayoutNode
		sizes []float64
		area  Rect
	}{
		{
			name: "two equal row panes",
			nodes: []LayoutNode{
				PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
				PaneNode{ID: "pane2", Host: HostDock, Tabs: []TabID{"tab2"}, ActiveTabID: "tab2"},
				SplitNode{ID: "split1", Axis: AxisRow, Children: []NodeID{"pane1", "pane2"}, Sizes: []float64{0.5, 0.5}},
			},
			area: Rect{X: 40, Y: 60, Width: 720, Height: 480},
		},
		{
			name: "three panes, uneven shares",
			nodes: []LayoutNode{
				PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
				PaneNode{ID: "pane2", Host: HostDock, Tabs: []TabID{"tab2"}, ActiveTabID: "tab2"},
				PaneNode{ID: "pane3", Host: HostDock, Tabs: []TabID{"tab3"}, ActiveTabID: "tab3"},
				SplitNode{ID: "split1", Axis: AxisRow, Children: []NodeID{"pane1", "pane2", "pane3"}, Sizes: []float64{0.12, 0.33, 0.55}},
			},
			area: Rect{X: 0, Y: 0, Width: 901, Height: 377},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := manualState(t, "split1", tc.nodes,
				[]TabRecord{testTab("tab1", "A"), testTab("tab2", "B"), testTab("tab3", "C")}, nil, "pane1", true)
			boxes, err := DockBoxes(state, tc.area)
			if err != nil {
				t.Fatalf("DockBoxes: %v", err)
			}
			total := 0.0
			for i, box := range boxes {
				assertWithin(t, box.Rect, tc.area, "pane box")
				total += box.Rect.Width * box.Rect.Height
				for j := i + 1; j < len(boxes); j++ {
					if box.Rect.Intersects(boxes[j].Rect) {
						t.Fatalf("panes %d and %d overlap: %+v / %+v", i, j, box.Rect, boxes[j].Rect)
					}
				}
			}
			approx(t, total, tc.area.Width*tc.area.Height, 1e-6)
		})
	}
}

func TestDockBoxesCollapsedArea(t *testing.T) {
	state, _ := rowSplitState(t, 0.5, 0.5)
	boxes, err := DockBoxes(state, Rect{})
	if err != nil {
		t.Fatalf("DockBoxes: %v", err)
	}
	if len(boxes) != 2 {
		t.Fatalf("boxes = %d, want one box per pane even at zero size", len(boxes))
	}
	for _, box := range boxes {
		if box.Rect.Width != 0 || box.Strip.Height != 0 || box.Body.Height != 0 {
			t.Fatalf("a zero-sized surface must yield zero boxes, got %+v", box)
		}
	}
}

func TestDockDividers(t *testing.T) {
	state, _ := rowSplitState(t, 0.25, 0.75)
	dividers, err := DockDividers(state, Rect{X: 0, Y: 0, Width: 1000, Height: 600})
	if err != nil {
		t.Fatalf("DockDividers: %v", err)
	}
	if len(dividers) != 1 {
		t.Fatalf("dividers = %d, want one between two panes", len(dividers))
	}
	divider := dividers[0]
	if divider.SplitID != "split1" || divider.Index != 0 {
		t.Fatalf("divider = %+v, want split1 at boundary 0", divider)
	}
	if !divider.Seam.Equal(Rect{X: 250, Y: 0, Width: 0, Height: 600}) {
		t.Fatalf("seam = %+v, want a zero-width hairline at x=250", divider.Seam)
	}
	if !divider.Hit.Equal(Rect{X: 250 - DividerHitWidth/2, Y: 0, Width: DividerHitWidth, Height: 600}) {
		t.Fatalf("hit band = %+v, want an 8px target", divider.Hit)
	}

	column := SplitNode{ID: "split2", Axis: AxisColumn, Children: []NodeID{"pane1", "pane2"}, Sizes: []float64{0.3, 0.7}}
	vertical := DividerFromRects(column, 0, Rect{X: 0, Y: 0, Width: 400, Height: 180}, Rect{X: 0, Y: 180, Width: 400, Height: 420})
	if !vertical.Seam.Equal(Rect{X: 0, Y: 180, Width: 400, Height: 0}) {
		t.Fatalf("column seam = %+v, want a zero-height hairline at y=180", vertical.Seam)
	}
	if vertical.Hit.Y != 180-DividerHitWidth/2 || vertical.Hit.Height != DividerHitWidth {
		t.Fatalf("column hit band = %+v", vertical.Hit)
	}
}

func TestFloatBoxes(t *testing.T) {
	inside := FloatRect{X: 200, Y: 150, Width: 380, Height: 300}
	outside := FloatRect{X: 900, Y: 700, Width: 380, Height: 300}
	nodes := []LayoutNode{
		PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
		PaneNode{ID: "float1", Host: HostFloat, Tabs: []TabID{"tab2"}, ActiveTabID: "tab2", Rect: &inside},
		PaneNode{ID: "float2", Host: HostFloat, Tabs: []TabID{"tab3"}, ActiveTabID: "tab3", Rect: &outside},
	}
	state := manualState(t, "pane1", nodes,
		[]TabRecord{testTab("tab1", "A"), testTab("tab2", "B"), testTab("tab3", "C")},
		[]PaneID{"float1", "float2"}, "float2", true)
	bounds := FloatBounds{Top: 0, Width: 1000, Height: 800}
	boxes, err := FloatBoxes(state, bounds)
	if err != nil {
		t.Fatalf("FloatBoxes: %v", err)
	}
	if len(boxes) != 2 {
		t.Fatalf("boxes = %d, want both floating panes", len(boxes))
	}
	first := boxes[0]
	if first.PaneID != "float1" || first.Depth != 0 || first.Z != 1 {
		t.Fatalf("first float = %+v, want depth 0 and z 1", first)
	}
	if !first.Rect.Equal(inside.Rect()) {
		t.Fatalf("a panel inside the viewport keeps its rectangle, got %+v", first.Rect)
	}
	if !first.Header.Equal(Rect{X: 200, Y: 150, Width: 380, Height: StripHeaderHeight}) {
		t.Fatalf("header = %+v", first.Header)
	}
	if !first.Body.Equal(Rect{X: 200, Y: 150 + StripHeaderHeight, Width: 380, Height: 300 - StripHeaderHeight}) {
		t.Fatalf("body = %+v", first.Body)
	}
	if !first.Resize.Equal(Rect{X: 200 + 380 - FloatResizeCorner, Y: 150 + 300 - FloatResizeCorner, Width: FloatResizeCorner, Height: FloatResizeCorner}) {
		t.Fatalf("resize corner = %+v", first.Resize)
	}

	second := boxes[1]
	if second.Depth != 1 || second.Z != 2 {
		t.Fatalf("second float = %+v, want depth 1 and z 2", second)
	}
	if !second.Rect.Equal(Rect{X: 620, Y: 500, Width: 380, Height: 300}) {
		t.Fatalf("an outside panel is projected into the viewport, got %+v", second.Rect)
	}
	for _, box := range boxes {
		assertWithin(t, box.Rect, Rect{X: 0, Y: 0, Width: bounds.Width, Height: bounds.Height}, "float")
	}

	one, err := FloatBoxFor(state, "float2", bounds)
	if err != nil {
		t.Fatalf("FloatBoxFor: %v", err)
	}
	if !one.Rect.Equal(second.Rect) {
		t.Fatalf("FloatBoxFor = %+v, want the layer's box %+v", one.Rect, second.Rect)
	}
	if _, err := FloatBoxFor(state, "pane1", bounds); err == nil {
		t.Fatal("a docked pane has no floating box")
	}
}

func TestFloatBoxesClampTopFloor(t *testing.T) {
	stored := FloatRect{X: 100, Y: 10, Width: 300, Height: 200}
	nodes := []LayoutNode{
		PaneNode{ID: "pane1", Host: HostDock, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
		PaneNode{ID: "float1", Host: HostFloat, Tabs: []TabID{"tab2"}, ActiveTabID: "tab2", Rect: &stored},
	}
	state := manualState(t, "pane1", nodes, []TabRecord{testTab("tab1", "A"), testTab("tab2", "B")}, []PaneID{"float1"}, "pane1", true)
	boxes, err := FloatBoxes(state, FloatBounds{Top: 60, Width: 1000, Height: 800})
	if err != nil {
		t.Fatalf("FloatBoxes: %v", err)
	}
	if boxes[0].Rect.Y != 60 {
		t.Fatalf("y = %v, want the 60px caption floor", boxes[0].Rect.Y)
	}
}

func TestDockGeometryErrors(t *testing.T) {
	broken := LayoutState{
		Nodes:        map[NodeID]LayoutNode{"split1": SplitNode{ID: "split1", Axis: AxisRow, Children: []NodeID{"pane99"}, Sizes: []float64{1}}},
		Tabs:         map[TabID]TabRecord{},
		RootID:       "split1",
		Floats:       []PaneID{},
		ActivePaneID: "pane99",
	}
	if _, err := DockBoxes(broken, Rect{Width: 100, Height: 100}); err == nil {
		t.Fatal("a dangling child id must fail the layout walk")
	}
	if _, err := DockNodeRects(broken, Rect{Width: 100, Height: 100}); err == nil {
		t.Fatal("a dangling child id must fail the node walk")
	}
	if _, err := DockDividers(broken, Rect{Width: 100, Height: 100}); err == nil {
		t.Fatal("a dangling child id must fail the divider walk")
	}
}

func TestFloatBoxesError(t *testing.T) {
	badRect := PaneNode{ID: "float1", Host: HostFloat, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"}
	state := manualState(t, "pane1", []LayoutNode{
		PaneNode{ID: "pane1", Host: HostDock},
		badRect,
	}, []TabRecord{testTab("tab1", "A")}, []PaneID{"float1"}, "float1", true)
	if _, err := FloatBoxes(state, FloatBounds{Width: 1000, Height: 800}); err == nil {
		t.Fatal("a floating pane without a rectangle must fail")
	}
}
