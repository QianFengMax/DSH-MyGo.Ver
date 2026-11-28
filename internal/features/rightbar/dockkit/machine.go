package dockkit

import (
	"errors"
	"fmt"
)

// Machine errors. Every transition rejects a state it cannot produce, so an
// embedder that misroutes an intent sees the defect instead of a corrupt tree.
var (
	// ErrPaneBudget reports that the docked grid is already at its budget.
	ErrPaneBudget = errors.New("dockkit: docked pane budget is spent")
	// ErrSplitRequiresDock reports a split whose reference pane floats.
	ErrSplitRequiresDock = errors.New("dockkit: split requires a docked pane")
	// ErrFloatRequiresDock reports a float of a tab that is already floating.
	ErrFloatRequiresDock = errors.New("dockkit: float requires a docked tab")
	// ErrDockRequiresFloating reports a dock of a pane that is already docked.
	ErrDockRequiresFloating = errors.New("dockkit: dock requires a floating pane")
	// ErrNoDockPane reports an intent that needs a docked destination while the
	// tree holds none.
	ErrNoDockPane = errors.New("dockkit: no docked pane")
	// ErrTabNotFound reports a tab id no pane lists.
	ErrTabNotFound = errors.New("dockkit: tab not found")
	// ErrInvalidFloatRect reports a floating rectangle that is not a rectangle:
	// a size must be above zero.
	ErrInvalidFloatRect = errors.New("dockkit: floating rectangle must have a positive size")
)

// Phase is how one pane is currently presented. It is derived, never stored:
// the collapsed/expanded fact belongs to the docked area, and a floating pane
// ignores it (src/components/TabLayout.tsx:45: a tab is visible when it is
// active, selected, and either floating or expanded).
type Phase int

// Panel phases.
const (
	// PhaseDockCollapsed is a docked pane while the docked area is collapsed.
	PhaseDockCollapsed Phase = iota
	// PhaseDockExpanded is a docked pane while the docked area is expanded.
	PhaseDockExpanded
	// PhaseFloating is a pane drawn as a viewport overlay; it survives collapse.
	PhaseFloating
)

// String returns a name for the phase.
func (p Phase) String() string {
	switch p {
	case PhaseDockCollapsed:
		return "dock-collapsed"
	case PhaseDockExpanded:
		return "dock-expanded"
	case PhaseFloating:
		return "floating"
	default:
		return "unknown"
	}
}

// Surface is one docking surface's panel state machine: the layout it owns, the
// docked pane budget, the id source for the panes and tabs it creates, the
// viewport bounds its floating panels are projected into, and the placement
// policy a new floating panel follows.
//
// It mirrors the official DockController (src/engine/controller.ts:54) for the
// transitions a native embedder drives, without the history sequencer: the
// caller records what it wants to undo. Bounds and policy are settable because
// they belong to the window, not to the layout.
type Surface struct {
	layout LayoutState
	budget int
	minter *IDMinter
	bounds FloatBounds
	policy PlacementPolicy
}

// NewSurface builds a surface in the official initial state: collapsed, one
// docked pane, and whatever tab makeInitialTab supplies
// (src/engine/controller.ts:62). A budget below one is raised to one, so a
// surface always has a pane to show.
func NewSurface(minter *IDMinter, makeInitialTab TabFactory, mode DockMode, budget int, bounds FloatBounds, policy PlacementPolicy) *Surface {
	if budget < 1 {
		budget = 1
	}
	return &Surface{
		layout: CreateInitialState(minter, makeInitialTab, mode),
		budget: budget,
		minter: minter,
		bounds: bounds,
		policy: policy,
	}
}

// Layout returns the current layout. The value is the one this surface owns: a
// caller that keeps it must not mutate it, and a copy shares the node table
// with the surface.
func (s *Surface) Layout() LayoutState { return s.layout }

// SetBounds replaces the viewport region floating panels are projected into,
// after a window resize.
func (s *Surface) SetBounds(bounds FloatBounds) { s.bounds = bounds }

// Bounds returns the viewport region floating panels are projected into.
func (s *Surface) Bounds() FloatBounds { return s.bounds }

// SetPlacementPolicy selects where new floating panels appear.
func (s *Surface) SetPlacementPolicy(policy PlacementPolicy) { s.policy = policy }

// PlacementPolicy returns the policy new floating panels follow.
func (s *Surface) PlacementPolicy() PlacementPolicy { return s.policy }

// Budget returns the docked pane budget.
func (s *Surface) Budget() int { return s.budget }

// SetBudget replaces the docked pane budget. The official kit caps the docked
// grid at MaxDockPanes and the shipped right Sidebar runs a budget of two; the
// value is the embedder's, so it is a field rather than a constant.
func (s *Surface) SetBudget(budget int) {
	if budget < 1 {
		budget = 1
	}
	s.budget = budget
}

// Expanded reports whether the docked area is expanded.
func (s *Surface) Expanded() bool { return s.layout.Expanded }

// SetExpanded expands or collapses the docked area. The official planner
// reports nothing when the value is already current; so does this, with
// changed=false (src/engine/planner.ts:117). Floating panels are unaffected.
func (s *Surface) SetExpanded(expanded bool) (changed bool) {
	if s.layout.Expanded == expanded {
		return false
	}
	next := cloneState(s.layout)
	next.Expanded = expanded
	s.layout = next
	return true
}

// ToggleExpanded flips the docked area between expanded and collapsed
// (src/engine/controller.ts:131).
func (s *Surface) ToggleExpanded() bool {
	return s.SetExpanded(!s.layout.Expanded)
}

// SetMode records how the docked area is presented (src/engine/controller.ts:139).
func (s *Surface) SetMode(mode DockMode) (changed bool) {
	if s.layout.Mode == mode {
		return false
	}
	next := cloneState(s.layout)
	next.Mode = mode
	s.layout = next
	return true
}

// Phase reports how one pane is presented.
func (s *Surface) Phase(paneID PaneID) (Phase, error) {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil {
		return 0, err
	}
	if pane.Host == HostFloat {
		return PhaseFloating, nil
	}
	if s.layout.Expanded {
		return PhaseDockExpanded, nil
	}
	return PhaseDockCollapsed, nil
}

// PaneVisible reports whether a pane draws its body. A floating pane draws
// whether or not the docked area is collapsed; a docked pane draws only while
// the docked area is expanded (src/components/TabLayout.tsx:45).
func (s *Surface) PaneVisible(paneID PaneID) (bool, error) {
	phase, err := s.Phase(paneID)
	if err != nil {
		return false, err
	}
	return phase != PhaseDockCollapsed, nil
}

// TabVisible reports whether a tab's body draws: the pane must be visible and
// the tab must be its pane's selected tab
// (src/components/TabLayout.tsx:45). A floating panel always selects its only
// tab.
func (s *Surface) TabVisible(tabID TabID) (bool, error) {
	pane, err := FindTabPane(s.layout, tabID)
	if err != nil {
		return false, err
	}
	visible, err := s.PaneVisible(pane.ID)
	if err != nil {
		return false, err
	}
	return visible && pane.ActiveTabID == tabID, nil
}

// ActiveDockPaneID is the pane a new tab lands in: the active pane when it is
// docked, else the first docked pane (src/engine/planner.ts:99).
func (s *Surface) ActiveDockPaneID() (PaneID, error) {
	pane, err := GetPane(s.layout, s.layout.ActivePaneID.NodeID())
	if err != nil {
		return "", err
	}
	if pane.Host == HostDock {
		return pane.ID, nil
	}
	first := FirstDockPaneID(s.layout)
	if first == "" {
		return "", ErrNoDockPane
	}
	return first, nil
}

// OpenTab seats a tab record at a slot in a docked pane and focuses it
// (src/engine/operations.ts:148). The tab id must be free and the pane docked.
func (s *Surface) OpenTab(paneID PaneID, tab TabRecord, index int) error {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil {
		return err
	}
	if pane.Host != HostDock {
		return fmt.Errorf("%w: openTab requires a docked pane", ErrSplitRequiresDock)
	}
	if _, exists := s.layout.Tabs[tab.ID]; exists {
		return fmt.Errorf("dockkit: tab %s already exists", tab.ID)
	}
	next := cloneState(s.layout)
	next.Tabs[tab.ID] = tab
	pane = PaneWithTabs(pane, InsertAt(pane.Tabs, index, tab.ID), tab.ID)
	next.Nodes[pane.ID.NodeID()] = pane
	next.ActivePaneID = pane.ID
	s.layout = next
	return nil
}

// AddTab seats the tab makeTab builds at the end of a docked pane's strip
// (src/engine/planner.ts:173). It reports false when the pane is not docked.
func (s *Surface) AddTab(paneID PaneID, makeTab TabFactory) (TabID, bool, error) {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil {
		return "", false, err
	}
	if pane.Host != HostDock || makeTab == nil {
		return "", false, nil
	}
	tab := makeTab(TabID(s.minter.Next("tab")))
	if err := s.OpenTab(paneID, tab, len(pane.Tabs)); err != nil {
		return "", false, err
	}
	return tab.ID, true, nil
}

// SplitPane gives a docked pane a new empty sibling along a row and returns the
// new pane's id (src/engine/planner.ts:139). The pane budget is the only limit
// enforced here; the width rule belongs to the renderer, which knows the pixels
// (see HalvesFitOf).
func (s *Surface) SplitPane(paneID PaneID, axis SplitAxis, direction SplitDirection) (PaneID, error) {
	target := paneID
	if target == "" {
		active, err := s.ActiveDockPaneID()
		if err != nil {
			return "", err
		}
		target = active
	}
	pane, err := GetPane(s.layout, target.NodeID())
	if err != nil {
		return "", err
	}
	if pane.Host != HostDock {
		return "", fmt.Errorf("%w: %s", ErrSplitRequiresDock, target)
	}
	if !CanSplit(s.layout, s.budget) {
		return "", ErrPaneBudget
	}
	newPaneID := PaneID(s.minter.Next("pane"))
	next := cloneState(s.layout)
	next.Nodes[newPaneID.NodeID()] = PaneNode{ID: newPaneID, Host: HostDock, Tabs: []TabID{}, Rect: nil}

	parent := FindParent(s.layout, target.NodeID())
	if parent != nil && parent.Axis == axis {
		index := indexOfNode(parent.Children, target.NodeID())
		at := index
		if direction == DirectionAfter {
			at = index + 1
		}
		children := InsertAt(parent.Children, at, newPaneID.NodeID())
		sizes := make([]float64, 0, len(children))
		for i, size := range parent.Sizes {
			if i == index {
				sizes = append(sizes, size/2, size/2)
			} else {
				sizes = append(sizes, size)
			}
		}
		split := *parent
		split.Children = children
		split.Sizes = sizes
		next.Nodes[split.ID.NodeID()] = split
		s.layout = next
		return newPaneID, nil
	}

	newSplitID := SplitID(s.minter.Next("split"))
	children := []NodeID{target.NodeID(), newPaneID.NodeID()}
	if direction == DirectionBefore {
		children = []NodeID{newPaneID.NodeID(), target.NodeID()}
	}
	split := SplitNode{ID: newSplitID, Axis: axis, Children: children, Sizes: []float64{0.5, 0.5}}
	next, err = replaceInParent(next, target.NodeID(), newSplitID.NodeID())
	if err != nil {
		return "", err
	}
	next.Nodes[newSplitID.NodeID()] = split
	s.layout = next
	return newPaneID, nil
}

// FloatTab takes a docked tab out into a floating panel and returns the new
// pane's id (src/engine/planner.ts:317). A nil rect asks for the cascade (or the
// surface's placement policy); an explicit rectangle is projected into the
// viewport. The panel is appended to the z order and focused.
func (s *Surface) FloatTab(tabID TabID, rect *FloatRect) (PaneID, error) {
	source, err := FindTabPane(s.layout, tabID)
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrTabNotFound, tabID)
	}
	if source.Host != HostDock {
		return "", fmt.Errorf("%w: %s", ErrFloatRequiresDock, tabID)
	}
	newPaneID := PaneID(s.minter.Next("float"))
	var chosen FloatRect
	if rect != nil {
		if !(rect.Width > 0) || !(rect.Height > 0) {
			return "", ErrInvalidFloatRect
		}
		chosen = LegalFloatRect(*rect, s.bounds)
	} else {
		boxes, err := FloatBoxes(s.layout, s.bounds)
		if err != nil {
			return "", err
		}
		existing := make([]FloatRect, 0, len(boxes))
		for _, box := range boxes {
			existing = append(existing, FloatRectOf(box.Rect))
		}
		chosen = PlaceFloat(len(s.layout.Floats), existing, FloatDefaultSize, s.bounds, s.policy)
	}
	index := indexOfTab(source.Tabs, tabID)
	activeTabID := source.ActiveTabID
	if activeTabID == tabID {
		activeTabID = NeighbourTabID(source.Tabs, index)
	}
	next := cloneState(s.layout)
	next.Nodes[source.ID.NodeID()] = PaneWithTabs(source, RemoveAt(source.Tabs, index), activeTabID)
	next.Nodes[newPaneID.NodeID()] = PaneNode{
		ID: newPaneID, Host: HostFloat,
		Tabs: []TabID{tabID}, ActiveTabID: tabID, Rect: &chosen,
		ReturnSlot: captureReturnSlot(s.layout, source, index),
	}
	next.Floats = append(next.Floats, newPaneID)
	next.ActivePaneID = newPaneID
	s.layout = next
	return newPaneID, nil
}

// DockPane sends a floating panel's only tab back into the docked tree at the
// end of the active docked pane's strip, and destroys the floating pane
// (src/engine/planner.ts:348). The destination defaults to the active docked
// pane.
func (s *Surface) DockPane(paneID PaneID, toPaneID *PaneID) error {
	return s.DockPaneAt(paneID, toPaneID, -1)
}

// DockPaneAt sends a floating panel's only tab back into the docked tree at an
// explicit strip slot; a negative index appends, as DockPane does. The official
// unfloat operation carries the slot the drop resolved to, so a drop on a strip
// lands at the caret rather than at the end.
func (s *Surface) DockPaneAt(paneID PaneID, toPaneID *PaneID, index int) error {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil {
		return err
	}
	if pane.Host != HostFloat {
		return fmt.Errorf("%w: %s", ErrDockRequiresFloating, paneID)
	}
	tabID, err := OnlyTabID(pane)
	if err != nil {
		return err
	}
	destination := PaneID("")
	if toPaneID != nil {
		destination = *toPaneID
	} else {
		destination, err = s.ActiveDockPaneID()
		if err != nil {
			return err
		}
	}
	target, err := GetPane(s.layout, destination.NodeID())
	if err != nil {
		return err
	}
	if target.Host != HostDock {
		return fmt.Errorf("%w: destination %s is not docked", ErrDockRequiresFloating, destination)
	}
	zIndex, err := FloatIndex(s.layout, paneID)
	if err != nil {
		return err
	}
	at := index
	if at < 0 {
		at = len(target.Tabs)
	}
	next := cloneState(s.layout)
	delete(next.Nodes, paneID.NodeID())
	next.Floats = RemoveAt(next.Floats, zIndex)
	next.Nodes[target.ID.NodeID()] = PaneWithTabs(target, InsertAt(target.Tabs, at, tabID), tabID)
	next.ActivePaneID = target.ID
	s.layout = next
	return nil
}

// MoveTab moves a tab to a different docked pane and focuses it there
// (src/engine/operations.ts:271). The source must be docked; a floating source
// returns through DockPaneAt instead, so one drop cannot both destroy a panel
// and leave its tab behind.
func (s *Surface) MoveTab(tabID TabID, toPaneID PaneID, index int) error {
	from, err := FindTabPane(s.layout, tabID)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrTabNotFound, tabID)
	}
	if from.Host != HostDock {
		return fmt.Errorf("%w: moveTab source must be docked; use DockPane", ErrFloatRequiresDock)
	}
	to, err := GetPane(s.layout, toPaneID.NodeID())
	if err != nil {
		return err
	}
	if to.Host != HostDock {
		return fmt.Errorf("%w: moveTab target must be docked", ErrDockRequiresFloating)
	}
	if to.ID == from.ID {
		return fmt.Errorf("dockkit: moveTab across one pane; use ReorderTab")
	}
	fromIndex := indexOfTab(from.Tabs, tabID)
	activeTabID := from.ActiveTabID
	if activeTabID == tabID {
		activeTabID = NeighbourTabID(from.Tabs, fromIndex)
	}
	next := cloneState(s.layout)
	next.Nodes[from.ID.NodeID()] = PaneWithTabs(from, RemoveAt(from.Tabs, fromIndex), activeTabID)
	next.Nodes[to.ID.NodeID()] = PaneWithTabs(to, InsertAt(to.Tabs, index, tabID), tabID)
	next.ActivePaneID = to.ID
	s.layout = next
	return nil
}

// ReorderTab moves a tab within its own pane (src/engine/operations.ts:291).
// index counts the strip without the tab, so it is the slot the caller computed
// after removing the chip.
func (s *Surface) ReorderTab(tabID TabID, index int) error {
	pane, err := FindTabPane(s.layout, tabID)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrTabNotFound, tabID)
	}
	from := indexOfTab(pane.Tabs, tabID)
	next := cloneState(s.layout)
	next.Nodes[pane.ID.NodeID()] = PaneWithTabs(pane, InsertAt(RemoveAt(pane.Tabs, from), index, tabID), pane.ActiveTabID)
	s.layout = next
	return nil
}

// PlaceTab puts a tab at an explicit strip slot: a reorder inside its own pane,
// otherwise a move, or a return when it currently floats
// (src/engine/planner.ts:237). index is the caret slot counted over the
// destination strip's chips as drawn — the dragged chip included when the
// destination is its own pane, so the slot just before or just after it is where
// it already sits.
//
// It reports false when the placement changes nothing or the destination is not
// a docked pane.
func (s *Surface) PlaceTab(tabID TabID, toPaneID PaneID, index int) (bool, error) {
	source, err := FindTabPane(s.layout, tabID)
	if err != nil {
		return false, fmt.Errorf("%w: %s", ErrTabNotFound, tabID)
	}
	target, err := GetPane(s.layout, toPaneID.NodeID())
	if err != nil {
		return false, err
	}
	if target.Host != HostDock {
		return false, nil
	}
	if source.ID == toPaneID {
		// The caret counts the dragged chip, so a caret past it names one slot the
		// chip itself vacates.
		from := indexOfTab(source.Tabs, tabID)
		to := index
		if index > from {
			to = index - 1
		}
		if to == from {
			return false, nil
		}
		if err := s.ReorderTab(tabID, to); err != nil {
			return false, err
		}
		return true, nil
	}
	if source.Host == HostFloat {
		if err := s.DockPaneAt(source.ID, &toPaneID, index); err != nil {
			return false, err
		}
		return true, nil
	}
	if err := s.MoveTab(tabID, toPaneID, index); err != nil {
		return false, err
	}
	return true, nil
}

// FocusPane focuses a pane and raises it when it floats
// (src/engine/operations.ts:311). Raising a pane that is already focused and on
// top reports changed=false and records nothing.
func (s *Surface) FocusPane(paneID PaneID) (changed bool, err error) {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil {
		return false, err
	}
	onTop := len(s.layout.Floats) == 0 || s.layout.Floats[len(s.layout.Floats)-1] == paneID
	if pane.Host == HostDock && s.layout.ActivePaneID == paneID {
		return false, nil
	}
	if pane.Host == HostFloat && s.layout.ActivePaneID == paneID && onTop {
		return false, nil
	}
	next := cloneState(s.layout)
	next.ActivePaneID = paneID
	if pane.Host == HostFloat {
		next.Floats = RaisePane(next.Floats, paneID)
	}
	s.layout = next
	return true, nil
}

// FocusTab focuses a tab, its pane, and raises that pane when it floats
// (src/engine/operations.ts:302).
func (s *Surface) FocusTab(tabID TabID) error {
	pane, err := FindTabPane(s.layout, tabID)
	if err != nil {
		return err
	}
	unchanged := pane.ActiveTabID == tabID && s.layout.ActivePaneID == pane.ID
	if unchanged && pane.Host == HostDock {
		return nil
	}
	next := cloneState(s.layout)
	pane = PaneWithTabs(pane, pane.Tabs, tabID)
	next.Nodes[pane.ID.NodeID()] = pane
	next.ActivePaneID = pane.ID
	if pane.Host == HostFloat {
		next.Floats = RaisePane(next.Floats, pane.ID)
	}
	s.layout = next
	return nil
}

// CloseTab destroys a tab and its content state; a floating host pane goes with
// it (src/engine/operations.ts:178). A docked pane that loses its last tab is
// left empty; call Settle to merge it away.
func (s *Surface) CloseTab(tabID TabID) error {
	pane, err := FindTabPane(s.layout, tabID)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrTabNotFound, tabID)
	}
	index := indexOfTab(pane.Tabs, tabID)
	next := cloneState(s.layout)
	if pane.Host == HostFloat {
		zIndex, err := FloatIndex(s.layout, pane.ID)
		if err != nil {
			return err
		}
		delete(next.Nodes, pane.ID.NodeID())
		delete(next.Tabs, tabID)
		next.Floats = RemoveAt(next.Floats, zIndex)
		if next.ActivePaneID == pane.ID {
			next.ActivePaneID = FirstDockPaneID(next)
		}
		s.layout = next
		return nil
	}
	activeTabID := pane.ActiveTabID
	if activeTabID == tabID {
		activeTabID = NeighbourTabID(pane.Tabs, index)
	}
	next.Nodes[pane.ID.NodeID()] = PaneWithTabs(pane, RemoveAt(pane.Tabs, index), activeTabID)
	delete(next.Tabs, tabID)
	s.layout = next
	return nil
}

// MoveFloat records the net position of a floating-panel drag, projects it into
// the viewport, and focuses and raises the panel
// (src/engine/operations.ts:380). The size is unchanged.
func (s *Surface) MoveFloat(paneID PaneID, x, y float64) error {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil {
		return err
	}
	stored, err := PaneFloatRect(pane)
	if err != nil {
		return err
	}
	legal := LegalFloatRect(FloatRect{X: x, Y: y, Width: stored.Width, Height: stored.Height}, s.bounds)
	return s.reshapeFloat(pane, legal)
}

// ResizeFloat records the net rectangle of a floating-panel resize, bounded by
// the viewport and the minimum size, and focuses and raises the panel
// (src/engine/operations.ts:390).
func (s *Surface) ResizeFloat(paneID PaneID, rect FloatRect) error {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil {
		return err
	}
	if _, err := PaneFloatRect(pane); err != nil {
		return err
	}
	if !(rect.Width > 0) || !(rect.Height > 0) {
		return ErrInvalidFloatRect
	}
	bounded := BoundedResize(rect, s.bounds, FloatMinSize)
	return s.reshapeFloat(pane, LegalFloatRect(bounded, s.bounds))
}

// reshapeFloat is the one operation a floating-panel drag records: the new
// rectangle, plus focus and a raise (src/engine/operations.ts:374).
func (s *Surface) reshapeFloat(pane PaneNode, rect FloatRect) error {
	next := cloneState(s.layout)
	updated := pane
	updated.Rect = &rect
	next.Nodes[pane.ID.NodeID()] = updated
	next.ActivePaneID = pane.ID
	next.Floats = RaisePane(next.Floats, pane.ID)
	s.layout = next
	return nil
}

// ResizeSplit records the net fractions of a divider drag, clamped to the pane
// minimum (src/engine/planner.ts:364).
func (s *Surface) ResizeSplit(splitID SplitID, sizes []float64, minimum float64) error {
	split, err := GetSplit(s.layout, splitID.NodeID())
	if err != nil {
		return err
	}
	if len(sizes) != len(split.Children) {
		return fmt.Errorf("dockkit: resize sizes do not match split %s", splitID)
	}
	normalized, err := NormalizeSizes(ClampSizes(sizes, minimum))
	if err != nil {
		return err
	}
	next := cloneState(s.layout)
	split.Sizes = normalized
	next.Nodes[split.ID.NodeID()] = split
	s.layout = next
	return nil
}

// Settle keeps the docked area populated after an intent: every docked pane the
// intent left empty is merged away, innermost first
// (src/engine/planner.ts:382). The root pane cannot be merged, so it is left
// empty for the embedder to reseed. Settle reports whether it changed anything.
func (s *Surface) Settle() bool {
	changed := false
	for {
		emptied := PaneID("")
		for _, id := range DockPaneIDs(s.layout) {
			if id.NodeID() == s.layout.RootID {
				continue
			}
			pane, err := GetPane(s.layout, id.NodeID())
			if err != nil {
				continue
			}
			if len(pane.Tabs) == 0 {
				emptied = id
				break
			}
		}
		if emptied == "" {
			return changed
		}
		if !s.mergePane(emptied) {
			return changed
		}
		changed = true
	}
}

// mergePane drops an empty docked pane and collapses the split it leaves
// behind (src/engine/operations.ts:95). A split with more than two children
// simply loses one; a two-child split collapses into its surviving child.
func (s *Surface) mergePane(paneID PaneID) bool {
	pane, err := GetPane(s.layout, paneID.NodeID())
	if err != nil || pane.Host == HostFloat || len(pane.Tabs) > 0 {
		return false
	}
	parent := FindParent(s.layout, paneID.NodeID())
	if parent == nil {
		return false
	}
	index := indexOfNode(parent.Children, paneID.NodeID())
	if index < 0 {
		return false
	}
	next := cloneState(s.layout)
	if len(parent.Children) > 2 {
		children := RemoveAt(parent.Children, index)
		sizes, err := NormalizeSizes(RemoveAt(parent.Sizes, index))
		if err != nil {
			return false
		}
		split := *parent
		split.Children = children
		split.Sizes = sizes
		next.Nodes[split.ID.NodeID()] = split
		delete(next.Nodes, paneID.NodeID())
	} else {
		siblingID := parent.Children[1-index]
		next, err = replaceInParent(next, parent.ID.NodeID(), siblingID)
		if err != nil {
			return false
		}
		delete(next.Nodes, paneID.NodeID())
		delete(next.Nodes, parent.ID.NodeID())
	}
	if next.ActivePaneID == paneID {
		next.ActivePaneID = FirstDockPaneID(next)
	}
	s.layout = next
	return true
}

// indexOfNode returns the index of id in ids, or -1.
func indexOfNode(ids []NodeID, id NodeID) int {
	for i, candidate := range ids {
		if candidate == id {
			return i
		}
	}
	return -1
}

// indexOfTab returns the index of id in tabs, or -1.
func indexOfTab(tabs []TabID, id TabID) int {
	for i, candidate := range tabs {
		if candidate == id {
			return i
		}
	}
	return -1
}
