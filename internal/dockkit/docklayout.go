package dockkit

import "math"

// Numeric metrics of the docking stylesheet, dockkit.module.css. Only the
// values a rectangle computation needs are carried; colours and radii are
// tokens and stay in the render layer as token names.
const (
	// StripHeight is the .tabStrip row: chips fill its 28px content band, which
	// sits at the bottom of the box (dockkit.module.css:239-250).
	StripHeight = 28.0
	// StripPaddingTop is the strip's own top margin, inside its box.
	StripPaddingTop = 10.0
	// StripPaddingStart is the first chip's inset from the pane's start edge;
	// an embedder may widen it with --dsh-dockkit-strip-inline-start (10px
	// design value).
	StripPaddingStart = 10.0
	// StripPaddingEnd puts the last control's glyph 12px from the pane's end
	// edge.
	StripPaddingEnd = 6.0
	// StripGap is the spacing between chips and strip-end controls.
	StripGap = 4.0
	// StripHeaderHeight is the whole header box a docked pane or floating panel
	// spends above its body: the 10px padding plus the 28px row.
	StripHeaderHeight = StripPaddingTop + StripHeight
	// TabHeight is one chip's height.
	TabHeight = 28.0
	// TabMinWidth is a chip's floor: 80px of content plus 10px + 10px of
	// content-box padding, so the box never shrinks below 100px
	// (SPLIT_MINIMUMS.chip mirrors it).
	TabMinWidth = 80.0
	// TabMaxWidth is a chip's ceiling.
	TabMaxWidth = 170.0
	// TabPaddingInline is a chip's padding on each side.
	TabPaddingInline = 10.0
	// TabFontSize is the secondary content step the chip uses
	// (--dsh-content-font-size-secondary, 13px fallback).
	TabFontSize = 13.0
	// StripControlSize is the box of the add and split controls, and the
	// floating header's icon buttons: a 28px square.
	StripControlSize = 28.0
	// MenuMinWidth, MenuPadding, and MenuItemHeight/Inline are the tab context
	// menu's metrics (dockkit.module.css:551-574).
	MenuMinWidth     = 96.0
	MenuPadding      = 4.0
	MenuItemBlock    = 4.0
	MenuItemInline   = 7.0
	MenuItemFontSize = 12.0
	// PaneBorder is the hairline a docked pane draws on its start edge in the
	// first column only (dockkit.module.css:175-177). It is the one border the
	// room rule's border term can see.
	PaneBorder = 0.5
	// FloatResizeCorner is the floating panel's resize hit box
	// (dockkit.module.css:822-830).
	FloatResizeCorner = 20.0
	// DividerHitWidth is the pointer target of a hairline divider: the ::after
	// pseudo-element reaches 4px over each neighbour for an 8px band
	// (dockkit.module.css:75-80).
	DividerHitWidth = 8.0
	// EmptyBodyPadding and EmptyBodyFontSize are the empty-pane notice's insets
	// and type step (dockkit.module.css:597-602).
	EmptyBodyPadding  = 12.0
	EmptyBodyFontSize = 13.0
)

// PaneBox is one docked pane resolved to pixels: the pane's box, its tab
// strip, and the body under it.
type PaneBox struct {
	// PaneID is the pane this box belongs to.
	PaneID PaneID
	// Column is the pane's 0-based visual column, left to right. Column 0 is
	// the pane that draws the start-edge hairline.
	Column int
	// Rect is the pane's box, borders included.
	Rect Rect
	// Strip is the tab strip's box, its own padding included.
	Strip Rect
	// ChipRow is the 28px band the chips and strip-end controls occupy at the
	// bottom of the strip.
	ChipRow Rect
	// Body is the tab body's box below the strip.
	Body Rect
}

// DividerBox is one divider between two neighbouring children of a split.
type DividerBox struct {
	// SplitID is the split the divider belongs to.
	SplitID SplitID
	// Index is the boundary between children Index and Index+1.
	Index int
	// Seam is the zero-thickness box the hairline is painted on: the split's
	// axis coordinate, spanning the split's cross axis.
	Seam Rect
	// Hit is the pointer target: the seam widened to DividerHitWidth across the
	// axis.
	Hit Rect
}

// DockBoxes resolves every docked pane of state inside area into pixels
// (src/components/PaneTree.tsx:31: the official tree is nested flex runs sized
// by each split's fraction, and a split's divider takes no layout room). area
// is the docking surface's box, which the embedder measures.
//
// The recursion divides a split's extent exactly in proportion to its sizes, so
// fractions that sum to 1 tile the area without gaps or rounding budget. An
// empty or collapsed area still yields one box per pane, each of zero size.
func DockBoxes(state LayoutState, area Rect) ([]PaneBox, error) {
	boxes := make([]PaneBox, 0, 4)
	if err := dockBoxes(state, state.RootID, area, &boxes); err != nil {
		return nil, err
	}
	return boxes, nil
}

func dockBoxes(state LayoutState, id NodeID, rect Rect, boxes *[]PaneBox) error {
	node, err := GetNode(state, id)
	if err != nil {
		return err
	}
	if pane, ok := node.(PaneNode); ok {
		*boxes = append(*boxes, paneBox(pane, rect, len(*boxes)))
		return nil
	}
	split := node.(SplitNode)
	extent := rect.Width
	if split.Axis == AxisColumn {
		extent = rect.Height
	}
	offset := 0.0
	for i, child := range split.Children {
		size := 0.0
		if i < len(split.Sizes) {
			size = split.Sizes[i]
		}
		var cell Rect
		if split.Axis == AxisColumn {
			cell = Rect{X: rect.X, Y: rect.Y + offset, Width: rect.Width, Height: extent * size}
		} else {
			cell = Rect{X: rect.X + offset, Y: rect.Y, Width: extent * size, Height: rect.Height}
		}
		offset += extent * size
		if err := dockBoxes(state, child, cell, boxes); err != nil {
			return err
		}
	}
	return nil
}

// paneBox derives one pane's strip and body from its cell.
func paneBox(pane PaneNode, cell Rect, column int) PaneBox {
	border := 0.0
	if column == 0 {
		border = PaneBorder
	}
	inner := Rect{X: cell.X + border, Y: cell.Y, Width: math.Max(0, cell.Width-border), Height: cell.Height}
	strip := Rect{X: inner.X, Y: inner.Y, Width: inner.Width, Height: math.Min(StripHeaderHeight, inner.Height)}
	chipRow := Rect{
		X:      strip.X + StripPaddingStart,
		Y:      strip.Y + StripPaddingTop,
		Width:  math.Max(0, strip.Width-StripPaddingStart-StripPaddingEnd),
		Height: math.Max(0, strip.Height-StripPaddingTop),
	}
	bodyHeight := math.Max(0, inner.Height-strip.Height)
	return PaneBox{
		PaneID:  pane.ID,
		Column:  column,
		Rect:    cell,
		Strip:   strip,
		ChipRow: chipRow,
		Body:    Rect{X: inner.X, Y: inner.Y + strip.Height, Width: inner.Width, Height: bodyHeight},
	}
}

// DockNodeRects resolves every node of the docked tree 鈥?splits and panes 鈥?to
// its pixel box inside area. It is the same walk DockBoxes performs, kept
// separate because a renderer needs the split boxes too: a divider seam and a
// split's own flex run both sit on them.
func DockNodeRects(state LayoutState, area Rect) (map[NodeID]Rect, error) {
	rects := make(map[NodeID]Rect, len(state.Nodes))
	if err := dockNodeRects(state, state.RootID, area, rects); err != nil {
		return nil, err
	}
	return rects, nil
}

func dockNodeRects(state LayoutState, id NodeID, rect Rect, rects map[NodeID]Rect) error {
	node, err := GetNode(state, id)
	if err != nil {
		return err
	}
	rects[id] = rect
	split, ok := node.(SplitNode)
	if !ok {
		return nil
	}
	extent := rect.Width
	if split.Axis == AxisColumn {
		extent = rect.Height
	}
	offset := 0.0
	for i, child := range split.Children {
		size := 0.0
		if i < len(split.Sizes) {
			size = split.Sizes[i]
		}
		var cell Rect
		if split.Axis == AxisColumn {
			cell = Rect{X: rect.X, Y: rect.Y + offset, Width: rect.Width, Height: extent * size}
		} else {
			cell = Rect{X: rect.X + offset, Y: rect.Y, Width: extent * size, Height: rect.Height}
		}
		offset += extent * size
		if err := dockNodeRects(state, child, cell, rects); err != nil {
			return err
		}
	}
	return nil
}

// DividerFromRects derives one divider's seam and pointer band from the boxes
// of the two children it separates: zero layout width on the seam, an 8px band
// across it.
func DividerFromRects(split SplitNode, index int, before, after Rect) DividerBox {
	box := DividerBox{SplitID: split.ID, Index: index}
	if split.Axis == AxisColumn {
		box.Seam = Rect{X: before.X, Y: after.Y, Width: before.Width, Height: 0}
		box.Hit = Rect{X: before.X, Y: after.Y - DividerHitWidth/2, Width: before.Width, Height: DividerHitWidth}
		return box
	}
	box.Seam = Rect{X: after.X, Y: before.Y, Width: 0, Height: before.Height}
	box.Hit = Rect{X: after.X - DividerHitWidth/2, Y: before.Y, Width: DividerHitWidth, Height: before.Height}
	return box
}

// DockDividers resolves every divider of the docked tree inside area to pixels,
// in the order the tree draws them (src/components/PaneTree.tsx:40-47). Each
// divider is placed at the seam between two neighbours: zero layout width, a
// hairline painted on the seam, and an 8px pointer band across it.
func DockDividers(state LayoutState, area Rect) ([]DividerBox, error) {
	dividers := make([]DividerBox, 0, 3)
	if err := dockDividers(state, state.RootID, area, &dividers); err != nil {
		return nil, err
	}
	return dividers, nil
}

func dockDividers(state LayoutState, id NodeID, rect Rect, dividers *[]DividerBox) error {
	node, err := GetNode(state, id)
	if err != nil {
		return err
	}
	if _, ok := node.(PaneNode); ok {
		return nil
	}
	split := node.(SplitNode)
	extent := rect.Width
	if split.Axis == AxisColumn {
		extent = rect.Height
	}
	offset := 0.0
	for i, child := range split.Children {
		size := 0.0
		if i < len(split.Sizes) {
			size = split.Sizes[i]
		}
		if i > 0 {
			seam := offset
			box := DividerBox{SplitID: split.ID, Index: i - 1}
			if split.Axis == AxisColumn {
				box.Seam = Rect{X: rect.X, Y: rect.Y + seam, Width: rect.Width, Height: 0}
				box.Hit = Rect{X: rect.X, Y: rect.Y + seam - DividerHitWidth/2, Width: rect.Width, Height: DividerHitWidth}
			} else {
				box.Seam = Rect{X: rect.X + seam, Y: rect.Y, Width: 0, Height: rect.Height}
				box.Hit = Rect{X: rect.X + seam - DividerHitWidth/2, Y: rect.Y, Width: DividerHitWidth, Height: rect.Height}
			}
			*dividers = append(*dividers, box)
		}
		var cell Rect
		if split.Axis == AxisColumn {
			cell = Rect{X: rect.X, Y: rect.Y + offset, Width: rect.Width, Height: extent * size}
		} else {
			cell = Rect{X: rect.X + offset, Y: rect.Y, Width: extent * size, Height: rect.Height}
		}
		offset += extent * size
		if err := dockDividers(state, child, cell, dividers); err != nil {
			return err
		}
	}
	return nil
}

// FloatBox is one floating panel resolved to pixels.
type FloatBox struct {
	// PaneID is the floating pane.
	PaneID PaneID
	// Depth is the pane's position in the z order, 0 for the bottom panel.
	Depth int
	// Rect is the rectangle the panel draws at: its recorded rectangle
	// projected into the viewport (LegalFloatRect).
	Rect Rect
	// Header is the panel's move grip, the same strip row a docked pane has.
	Header Rect
	// Body is the tab body below the header.
	Body Rect
	// Resize is the bottom-right resize corner.
	Resize Rect
	// Z is the panel's z-index within the float layer: depth+1 for a resting
	// panel, count+1 for the lifted one (src/components/FloatLayer.tsx:372).
	Z int
}

// FloatBoxes resolves every floating panel, bottom-to-top, into the rectangles
// it draws at (src/components/FloatLayer.tsx:351). A panel's recorded rectangle
// is projected into bounds, so a shrink of the viewport pushes panels in without
// recording anything; a panel larger than the viewport draws at the viewport
// size.
func FloatBoxes(state LayoutState, bounds FloatBounds) ([]FloatBox, error) {
	boxes := make([]FloatBox, 0, len(state.Floats))
	for depth, paneID := range state.Floats {
		pane, err := GetPane(state, paneID.NodeID())
		if err != nil {
			return nil, err
		}
		stored, err := PaneFloatRect(pane)
		if err != nil {
			return nil, err
		}
		boxes = append(boxes, floatBox(paneID, depth, LegalFloatRect(stored, bounds).Rect()))
	}
	return boxes, nil
}

// FloatBoxFor resolves one floating panel, for a renderer that draws a lifted
// panel or a single panel without the whole layer.
func FloatBoxFor(state LayoutState, paneID PaneID, bounds FloatBounds) (FloatBox, error) {
	depth, err := FloatIndex(state, paneID)
	if err != nil {
		return FloatBox{}, err
	}
	pane, err := GetPane(state, paneID.NodeID())
	if err != nil {
		return FloatBox{}, err
	}
	stored, err := PaneFloatRect(pane)
	if err != nil {
		return FloatBox{}, err
	}
	return floatBox(paneID, depth, LegalFloatRect(stored, bounds).Rect()), nil
}

// floatBox derives a floating panel's header, body, and resize corner from its
// projected rectangle.
func floatBox(paneID PaneID, depth int, rect Rect) FloatBox {
	header := Rect{X: rect.X, Y: rect.Y, Width: rect.Width, Height: math.Min(StripHeaderHeight, rect.Height)}
	bodyHeight := math.Max(0, rect.Height-header.Height)
	corner := math.Min(FloatResizeCorner, math.Min(rect.Width, rect.Height))
	return FloatBox{
		PaneID: paneID,
		Depth:  depth,
		Rect:   rect,
		Header: header,
		Body:   Rect{X: rect.X, Y: rect.Y + header.Height, Width: rect.Width, Height: bodyHeight},
		Resize: Rect{
			X:      rect.Right() - corner,
			Y:      rect.Bottom() - corner,
			Width:  corner,
			Height: corner,
		},
		Z: depth + 1,
	}
}
