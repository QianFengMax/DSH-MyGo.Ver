package dockkit

import (
	"fmt"
	"math"
)

func captureReturnSlot(state LayoutState, source PaneNode, index int) *ReturnSlot {
	tabID := source.Tabs[index]
	order := append([]TabID(nil), source.Tabs...)
	for _, id := range state.Floats {
		pane, err := GetPane(state, id.NodeID())
		if err != nil || pane.ReturnSlot == nil || pane.ReturnSlot.PaneID != source.ID || len(pane.Tabs) != 1 || indexOfTab(order, pane.Tabs[0]) >= 0 {
			continue
		}
		order = InsertAt(order, returnTabIndex(pane.ReturnSlot, order), pane.Tabs[0])
	}
	index = indexOfTab(order, tabID)
	slot := &ReturnSlot{PaneID: source.ID, Index: index, TabOrder: order, Split: FindParent(state, source.ID.NodeID())}
	if index > 0 {
		slot.BeforeTabID = order[index-1]
	}
	if index+1 < len(order) {
		slot.AfterTabID = order[index+1]
	}
	return cloneReturnSlot(slot)
}

func cloneReturnSlot(slot *ReturnSlot) *ReturnSlot {
	if slot == nil {
		return nil
	}
	copied := *slot
	copied.TabOrder = append([]TabID(nil), slot.TabOrder...)
	if slot.Split != nil {
		split := *slot.Split
		split.Children = append([]NodeID(nil), split.Children...)
		split.Sizes = append([]float64(nil), split.Sizes...)
		copied.Split = &split
	}
	return &copied
}

// DockPaneHome returns a floating tab to its original pane and strip position.
// If Settle removed that pane, its original split position is recreated when
// a sibling survives and the pane budget permits it. Old layouts without a
// ReturnSlot, and locations displaced by later edits, use DockPane's default.
// Explicit DockPane/DockPaneAt destinations never consult this metadata.
func (s *Surface) DockPaneHome(paneID PaneID) error {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil {
		return err
	}
	if pane.Host != HostFloat {
		return fmt.Errorf("%w: %s", ErrDockRequiresFloating, paneID)
	}
	if err := validateReturnSlot(pane); err != nil {
		return err
	}
	slot := pane.ReturnSlot
	if slot == nil {
		return s.DockPane(paneID, nil)
	}
	// Rebuilding a missing pane and transferring the tab are one state change:
	// a rejected floating pane must not leave an empty replacement behind.
	next := *s
	next.layout = cloneState(s.layout)
	target, err := GetPane(next.layout, slot.PaneID.NodeID())
	if err != nil || target.Host != HostDock {
		if !next.restoreReturnPane(slot) {
			return s.DockPane(paneID, nil)
		}
		target, _ = GetPane(next.layout, slot.PaneID.NodeID())
	}
	if err := next.DockPaneAt(paneID, &target.ID, returnTabIndex(slot, target.Tabs)); err != nil {
		return err
	}
	s.layout = next.layout
	return nil
}

// returnTabIndex finds the nearest surviving original neighbour in this strip.
// References to closed tabs or tabs now in another pane are simply skipped.
func returnTabIndex(slot *ReturnSlot, tabs []TabID) int {
	if slot.Index >= 0 && slot.Index < len(slot.TabOrder) {
		for i := slot.Index + 1; i < len(slot.TabOrder); i++ {
			if at := indexOfTab(tabs, slot.TabOrder[i]); at >= 0 {
				return at
			}
		}
		for i := slot.Index - 1; i >= 0; i-- {
			if at := indexOfTab(tabs, slot.TabOrder[i]); at >= 0 {
				return at + 1
			}
		}
	}
	if at := indexOfTab(tabs, slot.AfterTabID); at >= 0 {
		return at
	}
	if at := indexOfTab(tabs, slot.BeforeTabID); at >= 0 {
		return at + 1
	}
	return slot.Index
}

// restoreReturnPane changes only the candidate layout. Historical split sizes
// preserve the returned pane's share; later changes to surviving siblings keep
// their relative shares. A collapsed two-child split recovers its original ID.
func (s *Surface) restoreReturnPane(slot *ReturnSlot) bool {
	if slot.Split == nil || !CanSplit(s.layout, s.budget) {
		return false
	}
	if _, exists := s.layout.Nodes[slot.PaneID.NodeID()]; exists {
		return false
	}
	original := slot.Split
	homeIndex := indexOfNode(original.Children, slot.PaneID.NodeID())
	if homeIndex < 0 {
		return false
	}
	if node, exists := s.layout.Nodes[original.ID.NodeID()]; exists {
		parent, ok := node.(SplitNode)
		if !ok || parent.Axis != original.Axis {
			return false
		}
		at := -1
		// Prefer the next surviving sibling, then the previous one.
		for i := homeIndex + 1; i < len(original.Children); i++ {
			if index := indexOfNode(parent.Children, original.Children[i]); index >= 0 {
				at = index
				break
			}
		}
		if at < 0 {
			for i := homeIndex - 1; i >= 0; i-- {
				if index := indexOfNode(parent.Children, original.Children[i]); index >= 0 {
					at = index + 1
					break
				}
			}
		}
		if at < 0 {
			return false
		}
		share := original.Sizes[homeIndex]
		sizes := make([]float64, len(parent.Sizes))
		for i, size := range parent.Sizes {
			sizes[i] = size * (1 - share)
		}
		parent.Children = InsertAt(parent.Children, at, slot.PaneID.NodeID())
		parent.Sizes = InsertAt(sizes, at, share)
		s.layout.Nodes[parent.ID.NodeID()] = parent
	} else {
		siblingIndex := -1
		for distance := 1; distance < len(original.Children); distance++ {
			for _, index := range []int{homeIndex + distance, homeIndex - distance} {
				if index >= 0 && index < len(original.Children) && isDockedNode(s.layout, original.Children[index]) {
					siblingIndex = index
					break
				}
			}
			if siblingIndex >= 0 {
				break
			}
		}
		if siblingIndex < 0 {
			return false
		}
		siblingID := original.Children[siblingIndex]
		children := []NodeID{slot.PaneID.NodeID(), siblingID}
		sizes := []float64{original.Sizes[homeIndex], original.Sizes[siblingIndex]}
		if siblingIndex < homeIndex {
			children[0], children[1] = children[1], children[0]
			sizes[0], sizes[1] = sizes[1], sizes[0]
		}
		sizes, err := NormalizeSizes(sizes)
		if err != nil {
			return false
		}
		next, err := replaceInParent(s.layout, siblingID, original.ID.NodeID())
		if err != nil {
			return false
		}
		s.layout = next
		s.layout.Nodes[original.ID.NodeID()] = SplitNode{ID: original.ID, Axis: original.Axis, Children: children, Sizes: sizes}
	}
	s.layout.Nodes[slot.PaneID.NodeID()] = PaneNode{ID: slot.PaneID, Host: HostDock, Tabs: []TabID{}}
	return true
}

func isDockedNode(state LayoutState, id NodeID) bool {
	node, ok := state.Nodes[id]
	if !ok || node == nil {
		return false
	}
	if pane, ok := node.(PaneNode); ok && pane.Host != HostDock {
		return false
	}
	return state.RootID == id || FindParent(state, id) != nil
}

// Historical references may legitimately name closed tabs and settled nodes;
// validate their shape, not their presence in the current tree.
func validateReturnSlot(pane PaneNode) error {
	slot := pane.ReturnSlot
	if slot == nil {
		return nil
	}
	invalid := func() error { return fmt.Errorf("dockkit: invalid return slot for %s", pane.ID) }
	if pane.Host != HostFloat || slot.PaneID == "" || slot.PaneID == pane.ID || slot.Index < 0 || slot.BeforeTabID != "" && slot.BeforeTabID == slot.AfterTabID {
		return invalid()
	}
	for _, id := range pane.Tabs {
		if id == slot.BeforeTabID || id == slot.AfterTabID {
			return invalid()
		}
	}
	if len(slot.TabOrder) > 0 {
		// The current occurrence can be replaced while its floating host keeps
		// this historical slot; the old tab ID need not match its new content.
		if slot.Index >= len(slot.TabOrder) || len(pane.Tabs) != 1 {
			return invalid()
		}
		seen := map[TabID]bool{}
		for _, id := range slot.TabOrder {
			if id == "" || seen[id] {
				return invalid()
			}
			seen[id] = true
		}
	}
	if split := slot.Split; split != nil {
		if split.ID == "" || split.ID.NodeID() == slot.PaneID.NodeID() || split.Axis != AxisRow && split.Axis != AxisColumn || len(split.Children) < 2 || len(split.Children) != len(split.Sizes) {
			return invalid()
		}
		seen := map[NodeID]bool{}
		sum := 0.0
		for i, child := range split.Children {
			size := split.Sizes[i]
			if child == "" || child == split.ID.NodeID() || child == pane.ID.NodeID() || seen[child] || !finiteRestore(size) || size <= 0 {
				return invalid()
			}
			seen[child] = true
			sum += size
		}
		if !seen[slot.PaneID.NodeID()] || math.Abs(sum-1) > 1e-9 {
			return invalid()
		}
	}
	return nil
}
