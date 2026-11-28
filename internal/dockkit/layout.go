package dockkit

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
)

// TabID is the identity of one open tab; distinct copies of one content share
// ContentID, never TabID (src/contract/types.ts:26).
type TabID string

// PaneID is the identity of a pane node in LayoutState.Nodes
// (src/contract/types.ts:17).
type PaneID string

// SplitID is the identity of a split node in LayoutState.Nodes
// (src/contract/types.ts:20).
type SplitID string

// NodeID is the identity of any node in LayoutState.Nodes
// (src/contract/types.ts:23).
type NodeID string

// TabRecord is one open tab (src/contract/types.ts:93). Kind selects the
// embedder's content family and is never interpreted here; ContentID is the
// identity that opening de-duplicates against.
type TabRecord struct {
	ID        TabID
	Kind      string
	ContentID string
	Title     string
}

// PaneHost is where a pane is drawn: inside the docked split tree, or as a
// viewport overlay (src/contract/types.ts:68).
type PaneHost int

// Pane hosts.
const (
	HostDock PaneHost = iota
	HostFloat
)

// String returns the official host name.
func (h PaneHost) String() string {
	if h == HostFloat {
		return "float"
	}
	return "dock"
}

// LayoutNode is either kind of tree node (src/contract/types.ts:84).
type LayoutNode interface {
	// Kind is whether the node is a pane or a split.
	Kind() NodeKind
	// NodeID is the node's own id.
	NodeID() NodeID
}

// NodeKind distinguishes the two node kinds.
type NodeKind int

// Node kinds.
const (
	KindPane NodeKind = iota
	KindSplit
)

// PaneNode is a leaf node: an ordered tab list with at most one active tab
// (src/contract/types.ts:71). Rect is set exactly when Host is HostFloat.
type PaneNode struct {
	ID          PaneID
	Host        PaneHost
	Tabs        []TabID
	ActiveTabID TabID
	Rect        *FloatRect
	// ReturnSlot remembers where FloatTab detached this pane's tab. It is nil
	// for docked panes and for floating panes from older saved layouts.
	ReturnSlot *ReturnSlot
}

// ReturnSlot is a floating tab's original docked location. Neighbour identities
// take precedence over Index when its original tab strip has changed. Split
// records the source pane's parent before Settle can remove the empty pane.
type ReturnSlot struct {
	PaneID      PaneID `json:"paneId"`
	Index       int    `json:"index"`
	BeforeTabID TabID  `json:"beforeTabId,omitempty"`
	AfterTabID  TabID  `json:"afterTabId,omitempty"`
	// TabOrder includes tabs already detached from this same source, so return
	// order does not change their original relative positions.
	TabOrder []TabID    `json:"tabOrder,omitempty"`
	Split    *SplitNode `json:"split,omitempty"`
}

// Kind reports KindPane.
func (p PaneNode) Kind() NodeKind { return KindPane }

// NodeID is the pane's id as a tree node id.
func (p PaneNode) NodeID() NodeID { return NodeID(p.ID) }

// SplitNode is an interior node: an ordered run of children along one axis with
// fractional sizes (src/contract/types.ts:57). Children and Sizes are the same
// length, every size is above zero, and they sum to 1.
type SplitNode struct {
	ID       SplitID
	Axis     SplitAxis
	Children []NodeID
	Sizes    []float64
}

// Kind reports KindSplit.
func (s SplitNode) Kind() NodeKind { return KindSplit }

// NodeID is the split's id as a tree node id.
func (s SplitNode) NodeID() NodeID { return NodeID(s.ID) }

// LayoutState is the whole layout of one docking surface
// (src/contract/types.ts:105). Every update replaces the field it changes;
// untouched nodes keep their identity.
type LayoutState struct {
	// Nodes holds every split and pane keyed by id.
	Nodes map[NodeID]LayoutNode
	// Tabs holds every open tab record keyed by id.
	Tabs map[TabID]TabRecord
	// RootID is the root of the docked tree.
	RootID NodeID
	// Floats lists floating panes bottom-to-top; the last entry is on top.
	Floats []PaneID
	// ActivePaneID is the focused pane, docked or floating.
	ActivePaneID PaneID
	// Expanded is whether the docked area is expanded; floating panes ignore it.
	Expanded bool
	// Mode is how the docked area is presented; floating panes ignore it.
	Mode DockMode
}

// Model errors. Every reader rejects a dangling id: the operation vocabulary is
// closed, so a miss is a caller defect, exactly as src/engine/tree.ts:27 does.
var (
	// ErrUnknownNode reports an id that is not in the tree.
	ErrUnknownNode = errors.New("dockkit: unknown node")
	// ErrNotPane reports an id that names a split where a pane was expected.
	ErrNotPane = errors.New("dockkit: not a pane")
	// ErrNotSplit reports an id that names a pane where a split was expected.
	ErrNotSplit = errors.New("dockkit: not a split")
	// ErrUnknownTab reports a tab id that is not open.
	ErrUnknownTab = errors.New("dockkit: unknown tab")
	// ErrNotFloating reports a pane that is docked where a floating pane was
	// expected.
	ErrNotFloating = errors.New("dockkit: pane is not floating")
	// ErrNotInZOrder reports a pane that is not listed in Floats.
	ErrNotInZOrder = errors.New("dockkit: pane is not in the z order")
	// ErrNotExactlyOneTab reports a floating pane that does not hold exactly
	// one tab.
	ErrNotExactlyOneTab = errors.New("dockkit: pane does not hold exactly one tab")
	// ErrTabHasNoPane reports a tab no pane lists.
	ErrTabHasNoPane = errors.New("dockkit: tab has no pane")
	// ErrSizesNotNormalizable reports fractions that cannot be normalized.
	ErrSizesNotNormalizable = errors.New("dockkit: sizes must sum above zero")
)

// GetNode reads any node (src/engine/tree.ts:27).
func GetNode(state LayoutState, id NodeID) (LayoutNode, error) {
	node, ok := state.Nodes[id]
	if !ok || node == nil {
		return nil, fmt.Errorf("%w: %s", ErrUnknownNode, id)
	}
	return node, nil
}

// GetPane reads a pane (src/engine/tree.ts:40).
func GetPane(state LayoutState, id NodeID) (PaneNode, error) {
	node, err := GetNode(state, id)
	if err != nil {
		return PaneNode{}, err
	}
	pane, ok := node.(PaneNode)
	if !ok {
		return PaneNode{}, fmt.Errorf("%w: %s", ErrNotPane, id)
	}
	return pane, nil
}

// GetSplit reads a split (src/engine/tree.ts:53).
func GetSplit(state LayoutState, id NodeID) (SplitNode, error) {
	node, err := GetNode(state, id)
	if err != nil {
		return SplitNode{}, err
	}
	split, ok := node.(SplitNode)
	if !ok {
		return SplitNode{}, fmt.Errorf("%w: %s", ErrNotSplit, id)
	}
	return split, nil
}

// GetTab reads a tab record (src/engine/tree.ts:66).
func GetTab(state LayoutState, id TabID) (TabRecord, error) {
	tab, ok := state.Tabs[id]
	if !ok {
		return TabRecord{}, fmt.Errorf("%w: %s", ErrUnknownTab, id)
	}
	return tab, nil
}

// PaneFloatRect reads a floating pane's rectangle (src/engine/tree.ts:78).
func PaneFloatRect(pane PaneNode) (FloatRect, error) {
	if pane.Host != HostFloat || pane.Rect == nil {
		return FloatRect{}, fmt.Errorf("%w: %s", ErrNotFloating, pane.ID)
	}
	return *pane.Rect, nil
}

// FloatIndex reads a floating pane's position in the z order, bottom first
// (src/engine/tree.ts:90).
func FloatIndex(state LayoutState, id PaneID) (int, error) {
	for i, candidate := range state.Floats {
		if candidate == id {
			return i, nil
		}
	}
	return 0, fmt.Errorf("%w: %s", ErrNotInZOrder, id)
}

// OnlyTabID reads the one tab a floating pane holds (src/engine/tree.ts:102).
func OnlyTabID(pane PaneNode) (TabID, error) {
	if len(pane.Tabs) != 1 || pane.Tabs[0] == "" {
		return "", fmt.Errorf("%w: %s", ErrNotExactlyOneTab, pane.ID)
	}
	return pane.Tabs[0], nil
}

// FindParent reads the split holding a node: nil for the docked root and for
// floating panes (src/engine/tree.ts:114). Node ids sort before the scan so a
// caller sees a deterministic parent when a broken tree lists one id twice.
func FindParent(state LayoutState, id NodeID) *SplitNode {
	ids := make([]string, 0, len(state.Nodes))
	for nodeID := range state.Nodes {
		ids = append(ids, string(nodeID))
	}
	sort.Strings(ids)
	for _, raw := range ids {
		node := state.Nodes[NodeID(raw)]
		split, ok := node.(SplitNode)
		if !ok {
			continue
		}
		for _, child := range split.Children {
			if child == id {
				found := split
				return &found
			}
		}
	}
	return nil
}

// FindTabPane reads the pane holding a tab (src/engine/tree.ts:128).
func FindTabPane(state LayoutState, tabID TabID) (PaneNode, error) {
	ids := make([]string, 0, len(state.Nodes))
	for nodeID := range state.Nodes {
		ids = append(ids, string(nodeID))
	}
	sort.Strings(ids)
	for _, raw := range ids {
		pane, ok := state.Nodes[NodeID(raw)].(PaneNode)
		if !ok {
			continue
		}
		for _, tab := range pane.Tabs {
			if tab == tabID {
				return pane, nil
			}
		}
	}
	return PaneNode{}, fmt.Errorf("%w: %s", ErrTabHasNoPane, tabID)
}

// DockPaneIDs lists every docked pane's id in visual order, depth-first
// through the split tree (src/engine/tree.ts:140).
func DockPaneIDs(state LayoutState) []PaneID {
	out := make([]PaneID, 0, 4)
	var walk func(id NodeID)
	walk = func(id NodeID) {
		node, err := GetNode(state, id)
		if err != nil {
			return
		}
		if pane, ok := node.(PaneNode); ok {
			out = append(out, pane.ID)
			return
		}
		split := node.(SplitNode)
		for _, child := range split.Children {
			walk(child)
		}
	}
	walk(state.RootID)
	return out
}

// DockPaneCount counts the docked panes; floating panes do not count
// (src/engine/constraints.ts:29).
func DockPaneCount(state LayoutState) int {
	return len(DockPaneIDs(state))
}

// CanSplit reports whether another docked pane is allowed under budget
// (src/engine/constraints.ts:38).
func CanSplit(state LayoutState, budget int) bool {
	return DockPaneCount(state) < budget
}

// NormalizeSizes scales sizes so they sum to 1 (src/engine/tree.ts:161). Input
// that already sums to 1 is copied unchanged, so restoring recorded sizes never
// drifts.
func NormalizeSizes(sizes []float64) ([]float64, error) {
	total := 0.0
	for _, size := range sizes {
		total += size
	}
	if !(total > 0) {
		return nil, ErrSizesNotNormalizable
	}
	if math.Abs(total-1) < 1e-12 {
		return append([]float64(nil), sizes...), nil
	}
	out := make([]float64, len(sizes))
	for i, size := range sizes {
		out[i] = size / total
	}
	return out, nil
}

// InsertAt inserts a value into a list, clamping the slot to the list's bounds
// (src/engine/tree.ts:234).
func InsertAt[T any](items []T, index int, value T) []T {
	at := index
	if at < 0 {
		at = 0
	}
	if at > len(items) {
		at = len(items)
	}
	out := make([]T, 0, len(items)+1)
	out = append(out, items[:at]...)
	out = append(out, value)
	out = append(out, items[at:]...)
	return out
}

// RemoveAt removes one entry from a list (src/engine/tree.ts:245). An index
// outside the list returns a copy unchanged.
func RemoveAt[T any](items []T, index int) []T {
	if index < 0 || index >= len(items) {
		return append([]T(nil), items...)
	}
	out := make([]T, 0, len(items)-1)
	out = append(out, items[:index]...)
	out = append(out, items[index+1:]...)
	return out
}

// NeighbourTabID is which tab a pane focuses after one leaves it: the previous
// neighbour when one exists, otherwise the next, otherwise the empty TabID
// (src/engine/tree.ts:255).
func NeighbourTabID(tabs []TabID, removedIndex int) TabID {
	remaining := RemoveAt(tabs, removedIndex)
	if len(remaining) == 0 {
		return ""
	}
	index := removedIndex - 1
	if index < 0 {
		index = 0
	}
	if index >= len(remaining) {
		index = len(remaining) - 1
	}
	return remaining[index]
}

// PaneWithTabs copies a pane with a new tab list and active tab
// (src/engine/tree.ts:268).
func PaneWithTabs(pane PaneNode, tabs []TabID, activeTabID TabID) PaneNode {
	pane.Tabs = tabs
	pane.ActiveTabID = activeTabID
	return pane
}

// replaceInParent swaps a node for another in its parent's slot, or makes the
// replacement the docked root (src/engine/tree.ts:280).
func replaceInParent(state LayoutState, targetID, replacementID NodeID) (LayoutState, error) {
	parent := FindParent(state, targetID)
	if parent == nil {
		if state.RootID != targetID {
			return state, fmt.Errorf("dockkit: %s is neither rooted nor parented", targetID)
		}
		state.RootID = replacementID
		return state, nil
	}
	children := make([]NodeID, len(parent.Children))
	for i, child := range parent.Children {
		if child == targetID {
			children[i] = replacementID
		} else {
			children[i] = child
		}
	}
	split := *parent
	split.Children = children
	state.Nodes[split.ID.NodeID()] = split
	return state, nil
}

// descend walks from the docked root to a pane, taking the child choose names
// at every split (src/engine/tree.ts:291).
func descend(state LayoutState, choose func(SplitNode) NodeID) PaneID {
	node, err := GetNode(state, state.RootID)
	if err != nil {
		return ""
	}
	for {
		pane, ok := node.(PaneNode)
		if ok {
			return pane.ID
		}
		next := choose(node.(SplitNode))
		node, err = GetNode(state, next)
		if err != nil {
			return ""
		}
	}
}

// FirstDockPaneID is the first docked pane in visual order: the docked root, or
// the first leaf under it (src/engine/tree.ts:309).
func FirstDockPaneID(state LayoutState) PaneID {
	return descend(state, func(split SplitNode) NodeID {
		if len(split.Children) == 0 {
			return ""
		}
		return split.Children[0]
	})
}

// TopRightPaneID is the docked pane in the top-right corner: from the root, the
// last child of every row split and the first child of every column split
// (src/engine/tree.ts:321). Its strip is where surface-wide controls sit.
func TopRightPaneID(state LayoutState) PaneID {
	return descend(state, func(split SplitNode) NodeID {
		if len(split.Children) == 0 {
			return ""
		}
		if split.Axis == AxisRow {
			return split.Children[len(split.Children)-1]
		}
		return split.Children[0]
	})
}

// NodeID of a split id, for parent lookups.
func (s SplitID) NodeID() NodeID { return NodeID(s) }

// NodeID of a pane id, for parent lookups.
func (p PaneID) NodeID() NodeID { return NodeID(p) }

// IDMinter is a monotonic id source; one instance belongs to one surface's
// sequence (src/engine/initial.ts:13). Ids are minted outside the state machine
// so a replay from the same initial state reproduces the same tree.
type IDMinter struct {
	counter int
}

// NewIDMinter creates an id source whose first id counts from seed
// (src/engine/initial.ts:23).
func NewIDMinter(seed int) *IDMinter {
	return &IDMinter{counter: seed}
}

// Next returns the next id under prefix: prefix and a counter, unique for the
// life of this minter. The prefix names the id's kind ("pane", "float", "tab",
// "split").
func (m *IDMinter) Next(prefix string) string {
	m.counter++
	return prefix + strconv.Itoa(m.counter)
}

// Used reports how many ids the minter has handed out; an embedder persists it
// so a restored surface keeps minting unique ids (ui-sidebar-right
// persistence.ts:25).
func (m *IDMinter) Used() int { return m.counter }

// TabFactory builds the tab record a newly seeded pane should hold
// (src/engine/initial.ts:35).
type TabFactory func(id TabID) TabRecord

// CreateInitialState builds the state a surface starts in: collapsed, one
// docked pane, and whatever tab makeInitialTab supplies
// (src/engine/initial.ts:48). The first tab belongs to the initial state rather
// than to an operation, so expanding and collapsing never accumulates copies of
// it.
func CreateInitialState(minter *IDMinter, makeInitialTab TabFactory, mode DockMode) LayoutState {
	paneID := PaneID(minter.Next("pane"))
	state := LayoutState{
		Nodes:        map[NodeID]LayoutNode{},
		Tabs:         map[TabID]TabRecord{},
		RootID:       paneID.NodeID(),
		Floats:       []PaneID{},
		ActivePaneID: paneID,
		Expanded:     false,
		Mode:         mode,
	}
	pane := PaneNode{ID: paneID, Host: HostDock, Tabs: []TabID{}, Rect: nil}
	if makeInitialTab != nil {
		tab := makeInitialTab(TabID(minter.Next("tab")))
		pane.Tabs = []TabID{tab.ID}
		pane.ActiveTabID = tab.ID
		state.Tabs[tab.ID] = tab
	}
	state.Nodes[pane.ID.NodeID()] = pane
	return state
}

// cloneState returns a state whose node table is new, so a caller may replace
// nodes without touching the state it read.
func cloneState(state LayoutState) LayoutState {
	nodes := make(map[NodeID]LayoutNode, len(state.Nodes))
	for id, node := range state.Nodes {
		if pane, ok := node.(PaneNode); ok && pane.ReturnSlot != nil {
			pane.ReturnSlot = cloneReturnSlot(pane.ReturnSlot)
			node = pane
		}
		nodes[id] = node
	}
	tabs := make(map[TabID]TabRecord, len(state.Tabs))
	for id, tab := range state.Tabs {
		tabs[id] = tab
	}
	state.Nodes = nodes
	state.Tabs = tabs
	state.Floats = append([]PaneID(nil), state.Floats...)
	return state
}
