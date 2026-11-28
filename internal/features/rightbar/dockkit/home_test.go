package dockkit

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

func TestDockPaneHomeReturnsToOriginalPaneAndTabSlot(t *testing.T) {
	surface, home, tabs := threeTabSurface(t)
	other, err := surface.SplitPane(home, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := surface.AddTab(other, paneTabFactory("Other")); err != nil || !ok {
		t.Fatalf("AddTab: %v", err)
	}
	floating, err := surface.FloatTab(tabs[1], nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := surface.FocusPane(other); err != nil {
		t.Fatal(err)
	}
	before := surface.Layout().Tabs[tabs[1]]
	if err := surface.DockPaneHome(floating); err != nil {
		t.Fatal(err)
	}
	got := mustPane(t, surface.Layout(), home)
	if !reflect.DeepEqual(got.Tabs, tabs) || got.ActiveTabID != tabs[1] || surface.Layout().ActivePaneID != home {
		t.Fatalf("returned pane = %+v; want original strip %v focused", got, tabs)
	}
	if surface.Layout().Tabs[tabs[1]] != before || len(surface.Layout().Floats) != 0 || got.ReturnSlot != nil {
		t.Fatal("return changed the tab record or retained floating metadata")
	}
	if _, err := GetNode(surface.Layout(), floating.NodeID()); err == nil {
		t.Fatal("floating host survived return")
	}
}

func TestDockPaneHomeAfterReplaceTabInFloatingPane(t *testing.T) {
	for _, settle := range []bool{false, true} {
		name := "source-alive"
		if settle {
			name = "source-settled"
		}
		t.Run(name, func(t *testing.T) {
			surface, home, tabs := threeTabSurface(t)
			other, err := surface.SplitPane(home, AxisRow, DirectionAfter)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok, err := surface.AddTab(other, paneTabFactory("Sibling")); err != nil || !ok {
				t.Fatal(err)
			}
			floating, err := surface.FloatTab(tabs[1], nil)
			if err != nil {
				t.Fatal(err)
			}
			if settle {
				for _, id := range []TabID{tabs[0], tabs[2]} {
					if err := surface.CloseTab(id); err != nil {
						t.Fatal(err)
					}
				}
				surface.Settle()
			}
			// The embedder replaces an occurrence by rebuilding the surface while
			// retaining this floating host and its historical return location.
			layout := cloneState(surface.Layout())
			replacement := testTab(TabID(surface.minter.Next("tab")), "Replacement browser")
			delete(layout.Tabs, tabs[1])
			layout.Tabs[replacement.ID] = replacement
			pane := mustPane(t, layout, floating)
			pane.Tabs, pane.ActiveTabID = []TabID{replacement.ID}, replacement.ID
			layout.Nodes[floating.NodeID()] = pane
			restored, err := RestoreSurface(layout, surface.minter, 2, surface.Bounds(), surface.PlacementPolicy())
			if err != nil {
				t.Fatal(err)
			}
			if err := restored.DockPaneHome(floating); err != nil {
				t.Fatal(err)
			}
			want := []TabID{tabs[0], replacement.ID, tabs[2]}
			if settle {
				want = []TabID{replacement.ID}
			}
			if got := mustPane(t, restored.Layout(), home); !reflect.DeepEqual(got.Tabs, want) || got.ActiveTabID != replacement.ID {
				t.Fatalf("replacement returned to %+v, want %v", got, want)
			}
			if _, exists := restored.Layout().Tabs[tabs[1]]; exists {
				t.Fatal("return resurrected the replaced occurrence")
			}
			if restored.Layout().Tabs[replacement.ID] != replacement {
				t.Fatal("replacement record changed on return")
			}
		})
	}
}

func TestDockPaneHomeMultipleFloatsKeepOriginalOrder(t *testing.T) {
	for _, order := range [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		t.Run(fmt.Sprint(order), func(t *testing.T) {
			surface, home, tabs := threeTabSurface(t)
			other, err := surface.SplitPane(home, AxisRow, DirectionAfter)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok, err := surface.AddTab(other, paneTabFactory("Sibling")); err != nil || !ok {
				t.Fatal(err)
			}
			var floats []PaneID
			for _, tab := range tabs {
				id, err := surface.FloatTab(tab, nil)
				if err != nil {
					t.Fatal(err)
				}
				floats = append(floats, id)
			}
			surface.Settle()
			returned := map[TabID]bool{}
			for _, index := range order {
				if err := surface.DockPaneHome(floats[index]); err != nil {
					t.Fatal(err)
				}
				returned[tabs[index]] = true
				var want []TabID
				for _, tab := range tabs {
					if returned[tab] {
						want = append(want, tab)
					}
				}
				if got := mustPane(t, surface.Layout(), home).Tabs; !reflect.DeepEqual(got, want) {
					t.Fatalf("return %v: strip = %v, want %v", order, got, want)
				}
			}
		})
	}
}

func TestDockPaneHomeTracksSurvivingTabNeighbours(t *testing.T) {
	cases := []struct {
		name   string
		change func(*testing.T, *Surface, PaneID, []TabID) []TabID
	}{
		{"prefix inserted", func(t *testing.T, s *Surface, home PaneID, tabs []TabID) []TabID {
			if err := s.OpenTab(home, testTab("new", "New"), 0); err != nil {
				t.Fatal(err)
			}
			return []TabID{"new", tabs[0], tabs[1], tabs[2]}
		}},
		{"right neighbour closed", func(t *testing.T, s *Surface, home PaneID, tabs []TabID) []TabID {
			if err := s.CloseTab(tabs[2]); err != nil {
				t.Fatal(err)
			}
			if err := s.OpenTab(home, testTab("new", "New"), 0); err != nil {
				t.Fatal(err)
			}
			return []TabID{"new", tabs[0], tabs[1]}
		}},
		{"left neighbour closed", func(t *testing.T, s *Surface, home PaneID, tabs []TabID) []TabID {
			if err := s.CloseTab(tabs[0]); err != nil {
				t.Fatal(err)
			}
			if err := s.OpenTab(home, testTab("new", "New"), 0); err != nil {
				t.Fatal(err)
			}
			return []TabID{"new", tabs[1], tabs[2]}
		}},
		{"both neighbours closed", func(t *testing.T, s *Surface, home PaneID, tabs []TabID) []TabID {
			for _, id := range []TabID{tabs[0], tabs[2]} {
				if err := s.CloseTab(id); err != nil {
					t.Fatal(err)
				}
			}
			for i, id := range []TabID{"new1", "new2"} {
				if err := s.OpenTab(home, testTab(id, string(id)), i); err != nil {
					t.Fatal(err)
				}
			}
			return []TabID{"new1", tabs[1], "new2"}
		}},
		{"right neighbour moved elsewhere", func(t *testing.T, s *Surface, home PaneID, tabs []TabID) []TabID {
			other, err := s.SplitPane(home, AxisRow, DirectionAfter)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.MoveTab(tabs[2], other, 0); err != nil {
				t.Fatal(err)
			}
			return []TabID{tabs[0], tabs[1]}
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			surface, home, tabs := threeTabSurface(t)
			floating, err := surface.FloatTab(tabs[1], nil)
			if err != nil {
				t.Fatal(err)
			}
			want := tt.change(t, surface, home, tabs)
			if err := surface.DockPaneHome(floating); err != nil {
				t.Fatal(err)
			}
			if got := mustPane(t, surface.Layout(), home).Tabs; !reflect.DeepEqual(got, want) {
				t.Fatalf("strip = %v, want %v", got, want)
			}
		})
	}
}

func TestDockPaneHomeRecreatesSettledPaneAndSplit(t *testing.T) {
	for _, axis := range []SplitAxis{AxisRow, AxisColumn} {
		for _, direction := range []SplitDirection{DirectionBefore, DirectionAfter} {
			t.Run(axis.String()+"/"+direction.String(), func(t *testing.T) {
				surface := newTestSurface(t, 2)
				first := initialPane(t, surface)
				home, err := surface.SplitPane(first.ID, axis, direction)
				if err != nil {
					t.Fatal(err)
				}
				tab, ok, err := surface.AddTab(home, paneTabFactory("Detached"))
				if err != nil || !ok {
					t.Fatalf("AddTab: %v", err)
				}
				split := parentSplit(t, surface.Layout(), home.NodeID())
				if err := surface.ResizeSplit(split.ID, []float64{.3, .7}, 0); err != nil {
					t.Fatal(err)
				}
				before := mustSplit(t, surface.Layout(), split.ID)
				floating, err := surface.FloatTab(tab, nil)
				if err != nil {
					t.Fatal(err)
				}
				if !surface.Settle() {
					t.Fatal("empty source pane did not settle")
				}
				if _, err := GetNode(surface.Layout(), home.NodeID()); err == nil {
					t.Fatal("source pane still exists")
				}
				used := surface.minter.Used()
				if err := surface.DockPaneHome(floating); err != nil {
					t.Fatal(err)
				}
				got := mustSplit(t, surface.Layout(), split.ID)
				if !reflect.DeepEqual(got, before) || surface.Layout().RootID != before.ID.NodeID() {
					t.Fatalf("split = %+v, want %+v", got, before)
				}
				if p := mustPane(t, surface.Layout(), home); len(p.Tabs) != 1 || p.ActiveTabID != tab || p.ReturnSlot != nil {
					t.Fatalf("returned pane = %+v", p)
				}
				if got := mustPane(t, surface.Layout(), first.ID); got.ActiveTabID != first.ActiveTabID {
					t.Fatal("sibling content changed")
				}
				if surface.minter.Used() != used {
					t.Fatal("return minted identities instead of restoring the old pane")
				}
			})
		}
	}
}

func TestDockPaneHomeReinsertsIntoSurvivingSplit(t *testing.T) {
	surface := newTestSurface(t, 3)
	first := initialPane(t, surface)
	home, err := surface.SplitPane(first.ID, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatal(err)
	}
	third, err := surface.SplitPane(home, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []PaneID{home, third} {
		if _, ok, err := surface.AddTab(id, paneTabFactory(string(id))); err != nil || !ok {
			t.Fatal(err)
		}
	}
	before := parentSplit(t, surface.Layout(), home.NodeID())
	floating, err := surface.FloatTab(mustPane(t, surface.Layout(), home).ActiveTabID, nil)
	if err != nil {
		t.Fatal(err)
	}
	surface.Settle()
	if err := surface.DockPaneHome(floating); err != nil {
		t.Fatal(err)
	}
	if got := mustSplit(t, surface.Layout(), before.ID); !reflect.DeepEqual(got, before) {
		t.Fatalf("split = %+v, want %+v", got, before)
	}
}

func TestDockPaneHomeFallbackAndExplicitDestination(t *testing.T) {
	for _, mode := range []string{"explicit pane", "explicit index", "legacy", "budget", "missing sibling"} {
		t.Run(mode, func(t *testing.T) {
			surface, home, tabs := threeTabSurface(t)
			other, err := surface.SplitPane(home, AxisRow, DirectionAfter)
			if err != nil {
				t.Fatal(err)
			}
			otherTab, ok, err := surface.AddTab(other, paneTabFactory("Other"))
			if err != nil || !ok {
				t.Fatal(err)
			}
			floating, err := surface.FloatTab(tabs[1], nil)
			if err != nil {
				t.Fatal(err)
			}
			want := []TabID{otherTab, tabs[1]}
			switch mode {
			case "explicit pane":
				err = surface.DockPane(floating, &other)
			case "explicit index":
				err = surface.DockPaneAt(floating, &other, 0)
				want = []TabID{tabs[1], otherTab}
			case "legacy":
				p := mustPane(t, surface.Layout(), floating)
				p.ReturnSlot = nil
				surface.layout.Nodes[floating.NodeID()] = p
				_, _ = surface.FocusPane(other)
				err = surface.DockPaneHome(floating)
			case "budget", "missing sibling":
				for _, id := range []TabID{tabs[0], tabs[2]} {
					if err := surface.CloseTab(id); err != nil {
						t.Fatal(err)
					}
				}
				surface.Settle()
				if mode == "budget" {
					surface.SetBudget(1)
				} else {
					p := mustPane(t, surface.Layout(), floating)
					p.ReturnSlot.Split.Children[1] = "removed"
				}
				err = surface.DockPaneHome(floating)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := mustPane(t, surface.Layout(), other).Tabs; !reflect.DeepEqual(got, want) {
				t.Fatalf("destination strip = %v, want %v", got, want)
			}
		})
	}
}

func TestDockPaneHomeSurvivesJSONRestartAfterSettle(t *testing.T) {
	surface := newTestSurface(t, 2)
	first := initialPane(t, surface)
	home, err := surface.SplitPane(first.ID, AxisRow, DirectionBefore)
	if err != nil {
		t.Fatal(err)
	}
	tab, ok, err := surface.AddTab(home, paneTabFactory("Detached"))
	if err != nil || !ok {
		t.Fatal(err)
	}
	split := parentSplit(t, surface.Layout(), home.NodeID())
	if err := surface.ResizeSplit(split.ID, []float64{.35, .65}, 0); err != nil {
		t.Fatal(err)
	}
	floating, err := surface.FloatTab(tab, nil)
	if err != nil {
		t.Fatal(err)
	}
	surface.Settle()
	// LayoutNode is an interface, so use the concrete pane wire type, as the
	// application's persistence boundary does after a two-child split settles.
	wire := struct {
		Nodes        map[NodeID]PaneNode
		Tabs         map[TabID]TabRecord
		RootID       NodeID
		Floats       []PaneID
		ActivePaneID PaneID
	}{Nodes: map[NodeID]PaneNode{}, Tabs: surface.Layout().Tabs, RootID: surface.Layout().RootID, Floats: surface.Layout().Floats, ActivePaneID: floating}
	for id, node := range surface.Layout().Nodes {
		wire.Nodes[id] = node.(PaneNode)
	}
	data, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	layout := LayoutState{Nodes: map[NodeID]LayoutNode{}, Tabs: wire.Tabs, RootID: wire.RootID, Floats: wire.Floats, ActivePaneID: wire.ActivePaneID, Mode: ModePush}
	for id, pane := range wire.Nodes {
		layout.Nodes[id] = pane
	}
	restored, err := RestoreSurface(layout, NewIDMinter(surface.minter.Used()), 2, surface.Bounds(), surface.PlacementPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if err := restored.DockPaneHome(floating); err != nil {
		t.Fatal(err)
	}
	if got := DockPaneIDs(restored.Layout()); !reflect.DeepEqual(got, []PaneID{home, first.ID}) {
		t.Fatalf("restored order = %v", got)
	}
	got := mustSplit(t, restored.Layout(), split.ID)
	if !reflect.DeepEqual(got.Sizes, []float64{.35, .65}) || mustPane(t, restored.Layout(), home).ActiveTabID != tab {
		t.Fatal("restart lost split ratio or returned content")
	}
}

func TestRestoreSurfaceCopiesAndValidatesReturnSlots(t *testing.T) {
	surface := newTestSurface(t, 2)
	home := initialPane(t, surface)
	other, err := surface.SplitPane(home.ID, AxisRow, DirectionAfter)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := surface.AddTab(other, paneTabFactory("Other")); err != nil || !ok {
		t.Fatal(err)
	}
	floating, err := surface.FloatTab(home.ActiveTabID, nil)
	if err != nil {
		t.Fatal(err)
	}
	surface.Settle()
	original := surface.Layout()
	restored, err := RestoreSurface(original, NewIDMinter(100), 2, surface.Bounds(), surface.PlacementPolicy())
	if err != nil {
		t.Fatal(err)
	}
	p := mustPane(t, original, floating)
	p.ReturnSlot.Index = 99
	p.ReturnSlot.TabOrder[0] = "corrupted"
	p.ReturnSlot.Split.Children[0] = "corrupted"
	p.ReturnSlot.Split.Sizes[0] = .99
	if err := restored.DockPaneHome(floating); err != nil {
		t.Fatal(err)
	}
	if got := DockPaneIDs(restored.Layout()); !reflect.DeepEqual(got, []PaneID{home.ID, other}) {
		t.Fatal("restored return slot shares caller storage")
	}
	for _, name := range []string{"negative index", "duplicate child", "invalid ratio", "invalid axis", "self reference", "docked slot"} {
		t.Run(name, func(t *testing.T) {
			layout := cloneState(restored.Layout())
			s := &Surface{layout: layout, minter: NewIDMinter(100), budget: 2, bounds: surface.Bounds()}
			id, err := s.FloatTab(home.ActiveTabID, nil)
			if err != nil {
				t.Fatal(err)
			}
			p := mustPane(t, s.Layout(), id)
			switch name {
			case "negative index":
				p.ReturnSlot.Index = -1
			case "duplicate child":
				p.ReturnSlot.Split.Children[1] = p.ReturnSlot.Split.Children[0]
			case "invalid ratio":
				p.ReturnSlot.Split.Sizes = []float64{.9, .9}
			case "invalid axis":
				p.ReturnSlot.Split.Axis = SplitAxis(99)
			case "self reference":
				p.ReturnSlot.PaneID = id
			case "docked slot":
				docked := mustPane(t, s.Layout(), other)
				docked.ReturnSlot = p.ReturnSlot
				s.layout.Nodes[other.NodeID()] = docked
			}
			if _, err := RestoreSurface(s.Layout(), NewIDMinter(200), 2, s.Bounds(), s.PlacementPolicy()); err == nil {
				t.Fatal("malformed return slot restored")
			}
		})
	}
}
