package dockkit

import (
	"fmt"
	"math"
)

// RestoreSurface validates and copies a persisted right-sidebar layout. It does
// not settle empty panes; the owner applies its transient-content policy first.
func RestoreSurface(layout LayoutState, minter *IDMinter, budget int, bounds FloatBounds, policy PlacementPolicy) (*Surface, error) {
	if minter == nil || budget < 1 || budget > 2 {
		return nil, fmt.Errorf("dockkit: invalid restore configuration")
	}
	if layout.Mode != ModePush && layout.Mode != ModeFullscreen {
		return nil, fmt.Errorf("dockkit: invalid mode")
	}
	seen := map[NodeID]bool{}
	tabs := map[TabID]bool{}
	dockCount := 0
	var visit func(NodeID, PaneHost) error
	visit = func(id NodeID, host PaneHost) error {
		if id == "" || seen[id] {
			return fmt.Errorf("dockkit: duplicate or empty node %s", id)
		}
		seen[id] = true
		node, ok := layout.Nodes[id]
		if !ok || node == nil || node.NodeID() != id {
			return fmt.Errorf("dockkit: invalid node %s", id)
		}
		switch n := node.(type) {
		case PaneNode:
			if err := validateReturnSlot(n); err != nil {
				return err
			}
			if n.Host != host {
				return fmt.Errorf("dockkit: wrong pane host %s", id)
			}
			if host == HostDock {
				dockCount++
				if n.Rect != nil {
					return fmt.Errorf("dockkit: docked rectangle")
				}
			} else {
				if len(n.Tabs) != 1 || n.Rect == nil {
					return fmt.Errorf("dockkit: invalid float %s", id)
				}
				r := *n.Rect
				if !finiteRestore(r.X) || !finiteRestore(r.Y) || !finiteRestore(r.Width) || !finiteRestore(r.Height) || r.Width <= 0 || r.Height <= 0 {
					return fmt.Errorf("dockkit: invalid float rectangle")
				}
			}
			active := n.ActiveTabID == "" && len(n.Tabs) == 0
			for _, tabID := range n.Tabs {
				tab, exists := layout.Tabs[tabID]
				if tabID == "" || !exists || tab.ID != tabID || tabs[tabID] {
					return fmt.Errorf("dockkit: invalid tab %s", tabID)
				}
				tabs[tabID] = true
				active = active || tabID == n.ActiveTabID
			}
			if !active {
				return fmt.Errorf("dockkit: invalid active tab")
			}
		case SplitNode:
			if host != HostDock || n.Axis != AxisRow || len(n.Children) != 2 || len(n.Sizes) != 2 {
				return fmt.Errorf("dockkit: only two horizontal dock panes supported")
			}
			sum := 0.0
			for _, v := range n.Sizes {
				if !finiteRestore(v) || v <= 0 {
					return fmt.Errorf("dockkit: invalid split size")
				}
				sum += v
			}
			if math.Abs(sum-1) > 1e-9 {
				return fmt.Errorf("dockkit: unnormalized split sizes")
			}
			for _, child := range n.Children {
				if err := visit(child, HostDock); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("dockkit: unsupported node")
		}
		return nil
	}
	if err := visit(layout.RootID, HostDock); err != nil {
		return nil, err
	}
	for _, id := range layout.Floats {
		if err := visit(id.NodeID(), HostFloat); err != nil {
			return nil, err
		}
	}
	if dockCount > budget || len(seen) != len(layout.Nodes) || len(tabs) != len(layout.Tabs) {
		return nil, fmt.Errorf("dockkit: orphaned layout or pane budget exceeded")
	}
	if _, err := GetPane(layout, layout.ActivePaneID.NodeID()); err != nil {
		return nil, err
	}
	copied := cloneState(layout)
	for id, node := range copied.Nodes {
		switch n := node.(type) {
		case PaneNode:
			n.Tabs = append([]TabID(nil), n.Tabs...)
			if n.Rect != nil {
				r := *n.Rect
				n.Rect = &r
			}
			copied.Nodes[id] = n
		case SplitNode:
			n.Children = append([]NodeID(nil), n.Children...)
			n.Sizes = append([]float64(nil), n.Sizes...)
			copied.Nodes[id] = n
		}
	}
	return &Surface{layout: copied, minter: minter, budget: budget, bounds: bounds, policy: policy}, nil
}

func finiteRestore(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
