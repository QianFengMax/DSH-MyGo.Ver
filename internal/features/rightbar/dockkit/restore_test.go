package dockkit

import "testing"

func TestRestoreSurfaceKeepsPaneOrderSelectionModeAndFloat(t *testing.T) {
	minter := NewIDMinter(0)
	surface := NewSurface(minter, nil, ModeFullscreen, 2, FloatBounds{Top: 60, Width: 1400, Height: 900}, CascadePlacement)
	first := FirstDockPaneID(surface.Layout())
	if err := surface.OpenTab(first, TabRecord{ID: "tab100", Kind: "browser", ContentID: "https://example.com"}, 0); err != nil {
		t.Fatal(err)
	}
	if err := surface.OpenTab(first, TabRecord{ID: "tab101", Kind: "terminal", ContentID: "sidebar://terminal/content/1"}, 1); err != nil {
		t.Fatal(err)
	}
	second, err := surface.SplitPane(first, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatal(err)
	}
	if err := surface.OpenTab(second, TabRecord{ID: "tab102", Kind: "text", ContentID: "file:///notes.md"}, 0); err != nil {
		t.Fatal(err)
	}
	floating, err := surface.FloatTab("tab101", nil)
	if err != nil {
		t.Fatal(err)
	}
	surface.SetExpanded(true)
	original := surface.Layout()
	restored, err := RestoreSurface(original, NewIDMinter(200), 2, surface.Bounds(), CascadePlacement)
	if err != nil {
		t.Fatal(err)
	}
	got := restored.Layout()
	if got.Mode != ModeFullscreen || !got.Expanded || got.ActivePaneID != floating || len(got.Floats) != 1 || len(DockPaneIDs(got)) != 2 {
		t.Fatalf("restored presentation lost: %+v", got)
	}
	// Mutating caller-owned slices/rectangles cannot modify the restored surface.
	pane := original.Nodes[first.NodeID()].(PaneNode)
	pane.Tabs[0] = "corrupted"
	split := original.Nodes[original.RootID].(SplitNode)
	split.Sizes[0] = .9
	float := original.Nodes[floating.NodeID()].(PaneNode)
	float.Rect.X = 999
	kept, _ := GetPane(restored.Layout(), first.NodeID())
	keptSplit, _ := GetSplit(restored.Layout(), restored.Layout().RootID)
	keptFloat, _ := GetPane(restored.Layout(), floating.NodeID())
	if kept.Tabs[0] != "tab100" || keptSplit.Sizes[0] != .5 || keptFloat.Rect.X == 999 {
		t.Fatal("restored layout shares mutable storage with caller")
	}
}

func TestRestoreSurfaceRejectsDanglingDuplicateAndUnsupportedLayout(t *testing.T) {
	cases := []struct {
		name        string
		breakLayout func(*LayoutState)
	}{
		{"dangling root", func(s *LayoutState) { s.RootID = "missing" }},
		{"invalid active pane", func(s *LayoutState) { s.ActivePaneID = "missing" }},
		{"invalid selected tab", func(s *LayoutState) {
			p := s.Nodes[s.RootID].(PaneNode)
			p.ActiveTabID = "missing"
			s.Nodes[s.RootID] = p
		}},
		{"orphan tab", func(s *LayoutState) { s.Tabs["orphan"] = TabRecord{ID: "orphan"} }},
		{"duplicate tab", func(s *LayoutState) {
			p := s.Nodes[s.RootID].(PaneNode)
			p.Tabs = append(p.Tabs, p.Tabs[0])
			s.Nodes[s.RootID] = p
		}},
		{"float without rectangle", func(s *LayoutState) {
			id := PaneID("float99")
			s.Nodes[id.NodeID()] = PaneNode{ID: id, Host: HostFloat, Tabs: []TabID{"float-tab"}, ActiveTabID: "float-tab"}
			s.Tabs["float-tab"] = TabRecord{ID: "float-tab"}
			s.Floats = []PaneID{id}
		}},
		{"cycle", func(s *LayoutState) {
			s.Nodes[s.RootID] = SplitNode{ID: SplitID(s.RootID), Axis: AxisRow, Children: []NodeID{s.RootID, s.RootID}, Sizes: []float64{.5, .5}}
		}},
		{"vertical split", func(s *LayoutState) {
			s.Nodes[s.RootID] = SplitNode{ID: SplitID(s.RootID), Axis: AxisColumn, Children: []NodeID{"a", "b"}, Sizes: []float64{.5, .5}}
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			minter := NewIDMinter(0)
			layout := CreateInitialState(minter, func(id TabID) TabRecord { return TabRecord{ID: id, Kind: "files", ContentID: "sidebar://files"} }, ModePush)
			tt.breakLayout(&layout)
			if _, err := RestoreSurface(layout, minter, 2, FloatBounds{Width: 1000, Height: 800}, CascadePlacement); err == nil {
				t.Fatal("invalid persisted layout accepted")
			}
		})
	}
}
