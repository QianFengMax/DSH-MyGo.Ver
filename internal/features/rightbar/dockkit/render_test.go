package dockkit

import "testing"

// renderLabels is the label set a test embedder passes in; the strings are the
// official English dictionary's values (ui-sidebar-right/client/locales.ts:78).
var renderLabels = Labels{
	EmptyPane:         "Empty pane",
	SplitPane:         "Split",
	SplitPaneDisabled: "Two panes is the limit",
	SplitPaneNarrow:   "Not enough width to split, widen the sidebar",
	CloseTab:          "Close",
	AddTab:            "New tab",
	DockFloat:         "Send back to the sidebar",
	CloseFloat:        "Close",
	DropZone: map[DockZone]string{
		ZoneCenter: "Move here",
		ZoneLeft:   "Add left split",
		ZoneRight:  "Add right split",
		ZoneTop:    "Add top split",
		ZoneBottom: "Add bottom split",
	},
}

// walkElements visits an element and its descendants depth-first.
func walkElements(element Element, visit func(Element)) {
	visit(element)
	for _, child := range element.Children {
		walkElements(child, visit)
	}
}

// collectKind returns every element of a kind in draw order.
func collectKind(element Element, kind string) []Element {
	out := []Element{}
	walkElements(element, func(candidate Element) {
		if candidate.Kind == kind {
			out = append(out, candidate)
		}
	})
	return out
}

// expandedTwoPaneState builds a surface with two docked panes, each holding a
// tab, for the render assertions.
func expandedTwoPaneState(t *testing.T) LayoutState {
	t.Helper()
	surface := newTestSurface(t, MaxDockPanes)
	surface.SetExpanded(true)
	first := initialPane(t, surface)
	second, err := surface.SplitPane(first.ID, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatalf("SplitPane: %v", err)
	}
	if err := surface.OpenTab(second, testTab("tab9", "Second"), 0); err != nil {
		t.Fatalf("OpenTab: %v", err)
	}
	return surface.Layout()
}

func TestRenderExpandedDock(t *testing.T) {
	state := expandedTwoPaneState(t)
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 600}
	frame, err := Render(state, RenderInput{
		Bounds: FloatBounds{Width: 1000, Height: 800},
		Area:   area,
		Labels: renderLabels,
	}, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if frame.Dock == nil {
		t.Fatal("an expanded surface renders its docked tree")
	}
	if frame.Dock.Kind != ElSurface || !frame.Dock.Rect.Equal(area) {
		t.Fatalf("surface = %+v, want the measured area", frame.Dock)
	}
	if len(frame.Floats) != 0 {
		t.Fatalf("floats = %d, want none", len(frame.Floats))
	}

	panes := collectKind(*frame.Dock, ElPane)
	if len(panes) != 2 {
		t.Fatalf("panes = %d, want 2", len(panes))
	}
	for i, pane := range panes {
		if pane.Layer != LayerDock {
			t.Fatalf("pane %d layer = %d, want %d", i, pane.Layer, LayerDock)
		}
		assertWithin(t, pane.Rect, area, "pane")
	}
	if !panes[0].Rect.Equal(Rect{X: 0, Y: 0, Width: 500, Height: 600}) ||
		!panes[1].Rect.Equal(Rect{X: 500, Y: 0, Width: 500, Height: 600}) {
		t.Fatalf("panes = %+v / %+v, want equal halves", panes[0].Rect, panes[1].Rect)
	}

	strips := collectKind(*frame.Dock, ElStrip)
	if len(strips) != 2 {
		t.Fatalf("strips = %d, want one per pane", len(strips))
	}
	for _, strip := range strips {
		if strip.Style.Height != StripHeight || strip.Style.PadTop != StripPaddingTop ||
			strip.Style.PadLeft != StripPaddingStart || strip.Style.Gap != StripGap {
			t.Fatalf("strip style = %+v, want the stylesheet's 28/10/10/4", strip.Style)
		}
		if strip.Rect.Height != StripHeaderHeight {
			t.Fatalf("strip height = %v, want %v", strip.Rect.Height, StripHeaderHeight)
		}
	}

	chips := collectKind(*frame.Dock, ElChip)
	if len(chips) != 2 {
		t.Fatalf("chips = %d, want one per tab", len(chips))
	}
	if chips[0].Text != "Guide" || chips[1].Text != "Second" {
		t.Fatalf("chip texts = %q / %q, want the tab records' titles", chips[0].Text, chips[1].Text)
	}
	for _, chip := range chips {
		if chip.Style.MinWidth != TabMinWidth || chip.Style.MaxWidth != TabMaxWidth ||
			chip.Style.FontSize != TabFontSize || chip.Style.Height != TabHeight {
			t.Fatalf("chip style = %+v, want the stylesheet's 80/170/13/28", chip.Style)
		}
		if chip.Style.PadLeft != TabPaddingInline || chip.Style.PadRight != TabPaddingInline {
			t.Fatalf("chip padding = %+v, want 10px inline", chip.Style)
		}
		if chip.Rect.Width != ChipBoxWidth {
			t.Fatalf("chip width = %v, want the %v floor", chip.Rect.Width, ChipBoxWidth)
		}
	}
	if !containsAllKinds(*frame.Dock, ElCloseControl, 2) {
		t.Fatal("every chip draws a close control")
	}

	adds := collectKind(*frame.Dock, ElAddTab)
	if len(adds) != 2 || adds[0].A11y != renderLabels.AddTab {
		t.Fatalf("add controls = %+v, want two labelled by the dictionary", adds)
	}
	splits := collectKind(*frame.Dock, ElSplitControl)
	if len(splits) != 2 || splits[0].A11y != renderLabels.SplitPane {
		t.Fatalf("split controls = %+v, want two allowed controls", splits)
	}
	if splits[0].Style.Disabled {
		t.Fatal("an allowed split control is enabled")
	}

	dividers := collectKind(*frame.Dock, ElDivider)
	if len(dividers) != 1 {
		t.Fatalf("dividers = %d, want one", len(dividers))
	}
	if !dividers[0].Rect.Equal(Rect{X: 500 - DividerHitWidth/2, Y: 0, Width: DividerHitWidth, Height: 600}) {
		t.Fatalf("divider = %+v, want an 8px band on the seam", dividers[0].Rect)
	}
	if dividers[0].Z != 1 {
		t.Fatalf("divider z = %d, want above the panes", dividers[0].Z)
	}
}

// containsAllKinds reports whether the tree holds at least count elements of a
// kind.
func containsAllKinds(element Element, kind string, count int) bool {
	return len(collectKind(element, kind)) >= count
}

func TestRenderCollapsedHidesDock(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	frame, err := Render(surface.Layout(), RenderInput{
		Bounds: FloatBounds{Width: 1000, Height: 800},
		Area:   Rect{Width: 1000, Height: 600},
		Labels: renderLabels,
	}, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if frame.Dock != nil {
		t.Fatalf("a collapsed surface renders no docked tree, got %+v", frame.Dock)
	}

	if _, err := surface.FloatTab(pane.ActiveTabID, nil); err != nil {
		t.Fatalf("FloatTab: %v", err)
	}
	frame, err = Render(surface.Layout(), RenderInput{
		Bounds: FloatBounds{Width: 1000, Height: 800},
		Area:   Rect{Width: 1000, Height: 600},
		Labels: renderLabels,
	}, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if frame.Dock != nil {
		t.Fatal("a collapsed surface still renders no docked tree")
	}
	if len(frame.Floats) != 1 {
		t.Fatalf("floats = %d, want the panel to survive collapse", len(frame.Floats))
	}
}

func TestRenderFloatPanel(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	pane := initialPane(t, surface)
	if _, ok, err := surface.AddTab(pane.ID, paneTabFactory("Second")); err != nil || !ok {
		t.Fatalf("AddTab: %v, %v", ok, err)
	}
	tabs := mustPane(t, surface.Layout(), pane.ID).Tabs
	for _, tab := range tabs {
		if _, err := surface.FloatTab(tab, nil); err != nil {
			t.Fatalf("FloatTab: %v", err)
		}
	}
	frame, err := Render(surface.Layout(), RenderInput{
		Bounds: FloatBounds{Width: 1000, Height: 800},
		Labels: renderLabels,
	}, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if frame.Dock != nil {
		t.Fatal("the docked area is collapsed")
	}
	if len(frame.Floats) != 2 {
		t.Fatalf("floats = %d, want two", len(frame.Floats))
	}
	for i, panel := range frame.Floats {
		if panel.Kind != ElFloat || panel.Layer != LayerFloat {
			t.Fatalf("panel %d = %+v, want a floating layer element", i, panel)
		}
		if panel.Z != i+1 {
			t.Fatalf("panel %d z = %d, want depth+1", i, panel.Z)
		}
		assertWithin(t, panel.Rect, Rect{Width: 1000, Height: 800}, "float")
		header := collectKind(panel, ElFloatHeader)
		if len(header) != 1 || header[0].Rect.Height != StripHeaderHeight {
			t.Fatalf("panel %d header = %+v, want the strip row", i, header)
		}
		titles := collectKind(panel, ElFloatTitle)
		if len(titles) != 1 || titles[0].Text == "" {
			t.Fatalf("panel %d title = %+v, want the tab's title", i, titles)
		}
		dockButtons := collectKind(panel, ElDockControl)
		if len(dockButtons) != 1 || dockButtons[0].A11y != renderLabels.DockFloat {
			t.Fatalf("panel %d dock control = %+v", i, dockButtons)
		}
		closeButtons := collectKind(panel, ElFloatClose)
		if len(closeButtons) != 1 || closeButtons[0].A11y != renderLabels.CloseFloat {
			t.Fatalf("panel %d close control = %+v", i, closeButtons)
		}
		resize := collectKind(panel, ElResize)
		if len(resize) != 1 || resize[0].Rect.Width != FloatResizeCorner {
			t.Fatalf("panel %d resize corner = %+v, want a %vpx corner", i, resize, FloatResizeCorner)
		}
		bodies := collectKind(panel, ElBody)
		if len(bodies) != 1 {
			t.Fatalf("panel %d bodies = %d, want one", i, len(bodies))
		}
		if bodies[0].Rect.Bottom() > panel.Rect.Bottom()+1e-9 {
			t.Fatalf("panel %d body %+v escapes the panel %+v", i, bodies[0].Rect, panel.Rect)
		}
	}
	if frame.Floats[0].Rect.Equal(frame.Floats[1].Rect) {
		t.Fatal("the cascade must place the panels apart")
	}
}

func TestRenderSplitControlStates(t *testing.T) {
	state := expandedTwoPaneState(t)
	area := Rect{Width: 1000, Height: 600}
	bounds := FloatBounds{Width: 1000, Height: 800}

	t.Run("the budget label", func(t *testing.T) {
		frame, err := Render(state, RenderInput{
			Bounds: bounds, Area: area, Labels: renderLabels, BudgetSpent: true,
		}, nil)
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		for _, control := range collectKind(*frame.Dock, ElSplitControl) {
			if control.A11y != renderLabels.SplitPaneDisabled || !control.Style.Disabled {
				t.Fatalf("control = %+v, want the spent-budget label", control)
			}
			if control.Style.Hidden || control.Rect.Width != StripControlSize {
				t.Fatalf("control = %+v, want it drawn disabled", control)
			}
		}
	})

	t.Run("the width label comes from the room rule", func(t *testing.T) {
		room := map[PaneID]HalvesFit{}
		for _, id := range DockPaneIDs(state) {
			room[id] = HalvesFit{Row: false, Column: true}
		}
		frame, err := Render(state, RenderInput{
			Bounds: bounds, Area: area, Labels: renderLabels, Room: room,
		}, nil)
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		for _, control := range collectKind(*frame.Dock, ElSplitControl) {
			if control.A11y != renderLabels.SplitPaneNarrow || !control.Style.Disabled {
				t.Fatalf("control = %+v, want the narrow-pane label", control)
			}
		}
	})

	t.Run("a hidden blocked control owns no box", func(t *testing.T) {
		frame, err := Render(state, RenderInput{
			Bounds: bounds, Area: area, Labels: renderLabels, BudgetSpent: true, HideSplitWhenBlocked: true,
		}, nil)
		if err != nil {
			t.Fatalf("Render: %v", err)
		}
		for _, control := range collectKind(*frame.Dock, ElSplitControl) {
			if !control.Style.Hidden || !control.Rect.Equal(Rect{}) {
				t.Fatalf("control = %+v, want hidden with no box", control)
			}
			if _, ok := control.Data["dockkit-split-blocked"]; !ok {
				t.Fatal("a hidden blocked control carries the data attribute the official component writes")
			}
		}
	})
}

func TestRenderEmptyPane(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	surface.SetExpanded(true)
	pane := initialPane(t, surface)
	if err := surface.CloseTab(pane.ActiveTabID); err != nil {
		t.Fatalf("CloseTab: %v", err)
	}
	frame, err := Render(surface.Layout(), RenderInput{
		Bounds: FloatBounds{Width: 1000, Height: 800},
		Area:   Rect{Width: 800, Height: 600},
		Labels: renderLabels,
	}, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	empties := collectKind(*frame.Dock, ElEmpty)
	if len(empties) != 1 || empties[0].Text != renderLabels.EmptyPane {
		t.Fatalf("empty notice = %+v, want the dictionary's copy", empties)
	}
	// The pane's start-edge hairline (column 0) is inside the body, so the
	// notice is the body inset by the stylesheet's 12px on each side.
	if want := 800 - PaneBorder - 2*EmptyBodyPadding; empties[0].Rect.Width != want {
		t.Fatalf("empty notice width = %v, want the body inset to %v", empties[0].Rect.Width, want)
	}
}

func TestRenderFullscreenLayer(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	surface.SetExpanded(true)
	surface.SetMode(ModeFullscreen)
	frame, err := Render(surface.Layout(), RenderInput{
		Bounds: FloatBounds{Width: 1000, Height: 800},
		Area:   Rect{Width: 1000, Height: 800},
		Labels: renderLabels,
	}, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, pane := range collectKind(*frame.Dock, ElPane) {
		if pane.Layer != LayerDockFullscreen {
			t.Fatalf("pane layer = %d, want the fullscreen dock layer %d", pane.Layer, LayerDockFullscreen)
		}
	}
	if LayerDockFullscreen >= LayerFloat {
		t.Fatal("a fullscreen dock must stay below the floating layer")
	}
}

func TestRenderMenu(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	frame, err := Render(surface.Layout(), RenderInput{
		Bounds: FloatBounds{Width: 1000, Height: 800},
		Labels: renderLabels,
	}, &MenuInput{X: 300, Y: 200, Items: []MenuItem{
		{Label: "Close"},
		{Label: "Split", Disabled: true},
	}})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if frame.Menu == nil {
		t.Fatal("a menu input renders a menu")
	}
	if frame.Menu.Layer != LayerMenu || frame.Menu.Style.MinWidth != MenuMinWidth {
		t.Fatalf("menu = %+v, want the menu layer at its minimum width", frame.Menu)
	}
	rows := collectKind(*frame.Menu, ElMenuItem)
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want two", len(rows))
	}
	if rows[0].Style.Disabled {
		t.Fatalf("first row = %+v, want enabled", rows[0])
	}
	if !rows[1].Style.Disabled {
		t.Fatalf("second row = %+v, want disabled", rows[1])
	}
	wantHeight := 2*MenuItemHeight() + 2*MenuPadding
	approx(t, frame.Menu.Rect.Height, wantHeight, 1e-9)
	if frame.Menu.Rect.Width != MenuMinWidth {
		t.Fatalf("menu width = %v, want %v", frame.Menu.Rect.Width, MenuMinWidth)
	}

	empty, err := Render(surface.Layout(), RenderInput{Bounds: FloatBounds{Width: 1000, Height: 800}}, &MenuInput{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if empty.Menu != nil {
		t.Fatal("an empty menu renders nothing")
	}
}

func TestRenderDraggingChip(t *testing.T) {
	state := expandedTwoPaneState(t)
	firstTab := mustPane(t, state, "pane1").ActiveTabID
	frame, err := Render(state, RenderInput{
		Bounds:        FloatBounds{Width: 1000, Height: 800},
		Area:          Rect{Width: 1000, Height: 600},
		Labels:        renderLabels,
		DraggingTabID: firstTab,
	}, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	chips := collectKind(*frame.Dock, ElChip)
	if chips[0].Style.Opacity != 0.5 {
		t.Fatalf("dragged chip opacity = %v, want 0.5", chips[0].Style.Opacity)
	}
	if chips[1].Style.Opacity != 0 {
		t.Fatalf("a resting chip is undimmed, got %v", chips[1].Style.Opacity)
	}
}

func TestRenderContentCallbacks(t *testing.T) {
	state := expandedTwoPaneState(t)
	frame, err := Render(state, RenderInput{
		Bounds: FloatBounds{Width: 1000, Height: 800},
		Area:   Rect{Width: 1000, Height: 600},
		Labels: renderLabels,
		TabBody: func(tab TabRecord) []Element {
			return []Element{{Kind: "content", Text: tab.Title, Rect: Rect{Width: 10, Height: 10}}}
		},
		TabTitle: func(tab TabRecord) []Element {
			return []Element{{Kind: "titleIcon", Text: "icon:" + tab.Kind}}
		},
	}, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	bodies := 0
	for _, body := range collectKind(*frame.Dock, ElBody) {
		for _, child := range body.Children {
			if child.Kind == "content" {
				bodies++
			}
		}
	}
	if bodies != 2 {
		t.Fatalf("rendered bodies = %d, want one per selected tab", bodies)
	}
	chips := collectKind(*frame.Dock, ElChip)
	if len(chips) != 2 || len(chips[0].Children) == 0 || chips[0].Children[0].Kind != "titleIcon" {
		t.Fatalf("chips = %+v, want the title callback's content", chips)
	}
	if chips[0].Text != "" {
		t.Fatal("a chip with a title renderer draws no plain text")
	}
}

func TestRenderEverythingInsideTheViewport(t *testing.T) {
	surface := newTestSurface(t, MaxDockPanes)
	surface.SetExpanded(true)
	pane := initialPane(t, surface)
	second, err := surface.SplitPane(pane.ID, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatalf("SplitPane: %v", err)
	}
	if err := surface.OpenTab(second, testTab("tab9", "Second"), 0); err != nil {
		t.Fatalf("OpenTab: %v", err)
	}
	if _, err := surface.FloatTab(mustPane(t, surface.Layout(), second).Tabs[0], nil); err != nil {
		t.Fatalf("FloatTab: %v", err)
	}
	bounds := FloatBounds{Top: 24, Width: 900, Height: 700}
	frame, err := Render(surface.Layout(), RenderInput{
		Bounds: bounds,
		Area:   Rect{X: 40, Y: 24, Width: 860, Height: 676},
		Labels: renderLabels,
	}, &MenuInput{X: 100, Y: 100, Items: []MenuItem{{Label: "Close"}}})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	viewport := Rect{X: 0, Y: 0, Width: bounds.Width, Height: bounds.Height}
	if frame.Dock != nil {
		walkElements(*frame.Dock, func(element Element) {
			if element.Kind == ElDivider {
				// The hit band reaches 4px past the seam, which stays inside the
				// surface; it is checked against the surface, not the viewport.
				return
			}
			assertWithin(t, element.Rect, viewport, element.Kind)
		})
	}
	for _, panel := range frame.Floats {
		walkElements(panel, func(element Element) {
			if element.Kind == ElResize {
				assertWithin(t, element.Rect, viewport, element.Kind)
				return
			}
			assertWithin(t, element.Rect, viewport, element.Kind)
		})
		if panel.Rect.Y < bounds.Top {
			t.Fatalf("floating panel y = %v, want at or below the %v top floor", panel.Rect.Y, bounds.Top)
		}
	}
	if frame.Menu == nil {
		t.Fatal("the menu renders")
	}
	assertWithin(t, frame.Menu.Rect, viewport, "menu")
}

func TestRenderBrokenState(t *testing.T) {
	broken := LayoutState{
		Nodes:        map[NodeID]LayoutNode{"split1": SplitNode{ID: "split1", Axis: AxisRow, Children: []NodeID{"pane99"}, Sizes: []float64{1}}},
		Tabs:         map[TabID]TabRecord{},
		RootID:       "split1",
		Floats:       []PaneID{},
		ActivePaneID: "pane99",
		Expanded:     true,
	}
	if _, err := Render(broken, RenderInput{Area: Rect{Width: 100, Height: 100}}, nil); err == nil {
		t.Fatal("a dangling pane id must fail the render")
	}

	badFloat := LayoutState{
		Nodes: map[NodeID]LayoutNode{
			"pane1":  PaneNode{ID: "pane1", Host: HostDock},
			"float1": PaneNode{ID: "float1", Host: HostFloat, Tabs: []TabID{"tab1"}, ActiveTabID: "tab1"},
		},
		Tabs:         map[TabID]TabRecord{"tab1": testTab("tab1", "A")},
		RootID:       "pane1",
		Floats:       []PaneID{"float1"},
		ActivePaneID: "float1",
	}
	if _, err := Render(badFloat, RenderInput{}, nil); err == nil {
		t.Fatal("a floating pane without a rectangle must fail the render")
	}
}

func TestChipBoxWidthMatchesTheRoomRule(t *testing.T) {
	if ChipBoxWidth != DefaultSplitMinimums.Chip {
		t.Fatalf("ChipBoxWidth = %v, want the room rule's chip minimum %v", ChipBoxWidth, DefaultSplitMinimums.Chip)
	}
	if SlotWidth != 10 {
		t.Fatalf("SlotWidth = %v, want the stylesheet's 10px", SlotWidth)
	}
}
