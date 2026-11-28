package dockkit

import "math"

// DockZone is one of the five drop regions a pane offers a dragged tab, the
// official `DockZone` of src/contract/types.ts:36.
type DockZone int

// The five dock regions, in the official DOCK_ZONES order
// (src/engine/constraints.ts:43).
const (
	ZoneCenter DockZone = iota
	ZoneTop
	ZoneRight
	ZoneBottom
	ZoneLeft
)

// String returns the zone's official name, the one the CSS data attribute and
// the locale keys use (dockkit.module.css:638, locales.ts:41).
func (z DockZone) String() string {
	switch z {
	case ZoneCenter:
		return "center"
	case ZoneTop:
		return "top"
	case ZoneRight:
		return "right"
	case ZoneBottom:
		return "bottom"
	case ZoneLeft:
		return "left"
	default:
		return "unknown"
	}
}

// DockZones lists the five regions in the official order.
var DockZones = []DockZone{ZoneCenter, ZoneTop, ZoneRight, ZoneBottom, ZoneLeft}

// SplitAxis is the direction a split lays its children out in
// (src/contract/types.ts:30).
type SplitAxis int

// Split axes.
const (
	AxisRow SplitAxis = iota
	AxisColumn
)

// String returns the official axis name.
func (a SplitAxis) String() string {
	if a == AxisColumn {
		return "column"
	}
	return "row"
}

// SplitDirection is which side of the reference pane a new pane takes
// (src/contract/types.ts:33).
type SplitDirection int

// Split directions.
const (
	DirectionBefore SplitDirection = iota
	DirectionAfter
)

// String returns the official direction name.
func (d SplitDirection) String() string {
	if d == DirectionAfter {
		return "after"
	}
	return "before"
}

// DockMode is how the docked area is presented (src/contract/types.ts:47).
// The kit records the choice; the embedder positions the surface.
type DockMode int

// Presentation modes.
const (
	ModePush DockMode = iota
	ModeFullscreen
)

// String returns the official mode name.
func (m DockMode) String() string {
	if m == ModeFullscreen {
		return "fullscreen"
	}
	return "push"
}

// Interaction limits and float geometry, src/engine/constraints.ts:9-22.
const (
	// MaxDockPanes caps the docked grid; floating panes do not count. The
	// official kit caps at four; the shipped right Sidebar passes a budget of
	// two through canSplit, so the cap is a parameter of the machine.
	MaxDockPanes = 4
	// MinPaneFraction is the smallest fraction a divider drag may leave a
	// pane, as a share of its split.
	MinPaneFraction = 0.12
	// DockEdgeFraction is the fraction of a pane's width or height that counts
	// as its dock edge.
	DockEdgeFraction = 0.25
	// DragThreshold is how far a pointer must travel before a press becomes a
	// drag, in pixels (src/engine/geometry.ts:141).
	DragThreshold = 4
)

// FloatDefaultSize is the size a tab takes when it first floats, in CSS
// pixels (src/engine/constraints.ts:16).
var FloatDefaultSize = Size{Width: 380, Height: 300}

// FloatMinSize is the smallest size a floating panel may be resized to, in
// CSS pixels (src/engine/constraints.ts:19).
var FloatMinSize = Size{Width: 220, Height: 140}

// FloatResistance is how far past an edge the resistance lets a dragged panel
// travel, at most, in CSS pixels (src/engine/geometry.ts:220).
const FloatResistance = 120

// Float origin and cascade step (src/engine/planner.ts:31-34).
var (
	// FloatOrigin is where the first floating panel appears, in viewport
	// pixels.
	FloatOrigin = Size{Width: 160, Height: 120}
	// FloatCascadeStep is the distance each newly floated panel steps down
	// and right from the last.
	FloatCascadeStep = 24.0
)

// GrabOffset is how far a new panel's origin sits above and left of the drop
// point (src/engine/geometry.ts:317).
var GrabOffset = Size{Width: 60, Height: 14}

// SplitMinimums are the pixel minimums the room rule holds each half to
// (src/engine/geometry.ts:88), mirroring dockkit.module.css: the divider takes
// no layout width, a chip is 80px of content plus 10px + 10px of padding
// (content-box) = 100px, and a body needs 12px above and below one 13px
// secondary line at 1.6 line-height, 45px held to 48px.
type SplitMinimums struct {
	Divider float64
	Chip    float64
	Body    float64
}

// DefaultSplitMinimums is the stylesheet's minimum set
// (src/engine/geometry.ts:105).
var DefaultSplitMinimums = SplitMinimums{Divider: 0, Chip: 100, Body: 48}

// PaneMeasure is what one pane's strip measured, for the room rule
// (src/engine/geometry.ts:65).
type PaneMeasure struct {
	// Pane is the pane's box, borders included.
	Pane Rect
	// Strip is the strip's box, inside the borders; its height is what a
	// vertical half must carry.
	Strip Rect
	// ChipsWidth is the width of the chip box, the strip's one shrinking part.
	ChipsWidth float64
	// FillWidth is the width of the fill: free space, not a control.
	FillWidth float64
	// SplitControlWidth is the footprint of the rendered split control (its
	// width plus the strip's gap) for embedders that hide blocked split
	// controls; 0 keeps the control in the fixed part.
	SplitControlWidth float64
}

// HalvesFit is whether a pane's two halves after an equal split would each
// still work (src/engine/geometry.ts:108).
type HalvesFit struct {
	// Row is a row split: each half holds the strip's fixed controls and one
	// minimum chip.
	Row bool
	// Column is a column split: each half holds the strip and a minimum body.
	Column bool
}

// HalvesFitOf applies the room rule (src/engine/geometry.ts:127). After an
// equal split each half must hold what cannot shrink: horizontally the strip's
// fixed part plus one chip at its minimum; vertically the strip plus a minimum
// body. The borders are what the pane's box exceeds the strip's by. An
// unmeasured pane fits: the rule only blocks on a positive reading.
func HalvesFitOf(measure PaneMeasure, minimums SplitMinimums) HalvesFit {
	pane, strip := measure.Pane, measure.Strip
	if !(pane.Width > 0) || !(pane.Height > 0) || !(strip.Width > 0) {
		return HalvesFit{Row: true, Column: true}
	}
	borders := math.Max(0, pane.Width-strip.Width)
	fixed := math.Max(0, strip.Width-measure.ChipsWidth-measure.FillWidth-measure.SplitControlWidth)
	halfWidth := (pane.Width-minimums.Divider)/2 - borders
	halfHeight := (pane.Height-minimums.Divider)/2 - borders
	return HalvesFit{
		Row:    halfWidth >= fixed+minimums.Chip,
		Column: halfHeight >= strip.Height+minimums.Body,
	}
}

// ZoneAt reports which dock region a pointer sits in, from its position as a
// fraction of the pane (src/engine/constraints.ts:52). The closest edge wins
// when the pointer is inside its band; otherwise the region is the center.
// An edge of zero never yields an edge zone.
func ZoneAt(x, y, edge float64) DockZone {
	zone := ZoneLeft
	distance := x
	if 1-x < distance {
		zone, distance = ZoneRight, 1-x
	}
	if y < distance {
		zone, distance = ZoneTop, y
	}
	if 1-y < distance {
		zone, distance = ZoneBottom, 1-y
	}
	if distance < edge {
		return zone
	}
	return ZoneCenter
}

// ZoneInRect reports the dock region of a point relative to one pane's
// rectangle (src/engine/geometry.ts:44). A collapsed rectangle is all centre.
func ZoneInRect(rect Rect, x, y, edge float64) DockZone {
	if !(rect.Width > 0) || !(rect.Height > 0) {
		return ZoneCenter
	}
	return ZoneAt((x-rect.X)/rect.Width, (y-rect.Y)/rect.Height, edge)
}

// ZoneSplit reports how a dock region splits the pane it targets: the axis and
// direction, or ok=false for the centre, which moves the tab into the pane
// instead (src/engine/constraints.ts:66).
func ZoneSplit(zone DockZone) (axis SplitAxis, direction SplitDirection, ok bool) {
	switch zone {
	case ZoneLeft:
		return AxisRow, DirectionBefore, true
	case ZoneRight:
		return AxisRow, DirectionAfter, true
	case ZoneTop:
		return AxisColumn, DirectionBefore, true
	case ZoneBottom:
		return AxisColumn, DirectionAfter, true
	case ZoneCenter:
		return AxisRow, DirectionAfter, false
	default:
		return AxisRow, DirectionAfter, false
	}
}

// InsertionIndex is the slot a tab would take in a strip, by comparing the
// pointer with each tab's midpoint (src/engine/geometry.ts:55). The result
// ranges from 0 to len(tabRects).
func InsertionIndex(tabRects []Rect, x float64) int {
	index := 0
	for _, rect := range tabRects {
		if x < rect.X+rect.Width/2 {
			break
		}
		index++
	}
	return index
}

// PassedThreshold reports whether a press has travelled far enough to be a
// drag: either axis moved at least DragThreshold (src/engine/geometry.ts:151).
func PassedThreshold(startX, startY, x, y float64) bool {
	return math.Abs(x-startX) >= DragThreshold || math.Abs(y-startY) >= DragThreshold
}

// DividerSizes returns the split fractions after a divider drag
// (src/engine/geometry.ts:162). The two neighbours at index and index+1 absorb
// the whole change; an index without a pair leaves the fractions alone. The
// result is a fresh slice.
func DividerSizes(sizes []float64, index int, delta float64) []float64 {
	next := append([]float64(nil), sizes...)
	if index < 0 || index+1 >= len(next) {
		return next
	}
	next[index] += delta
	next[index+1] -= delta
	return next
}

// ClampSizes clamps divider sizes so no pane falls under minimum
// (src/engine/constraints.ts:84). Shares are normalized to sum to 1, every
// entry below the floor is pinned at the floor, and the remainder is handed to
// the others in proportion. The floor never exceeds 1/len(sizes), so at least
// one share stays free and the loop terminates.
func ClampSizes(sizes []float64, minimum float64) []float64 {
	if len(sizes) == 0 {
		return []float64{}
	}
	floor := math.Min(minimum, 1/float64(len(sizes)))
	positive := make([]float64, len(sizes))
	total := 0.0
	for i, size := range sizes {
		if size > 0 {
			positive[i] = size
			total += size
		}
	}
	shares := make([]float64, len(sizes))
	for i := range positive {
		if total > 0 {
			shares[i] = positive[i] / total
		} else {
			shares[i] = 1 / float64(len(sizes))
		}
	}
	pinned := make([]bool, len(shares))
	for {
		under := make([]int, 0, len(shares))
		for i, share := range shares {
			if !pinned[i] && share < floor {
				under = append(under, i)
			}
		}
		if len(under) == 0 {
			return shares
		}
		for _, i := range under {
			pinned[i] = true
		}
		pinnedCount := 0
		freeTotal := 0.0
		for i, share := range shares {
			if pinned[i] {
				pinnedCount++
			} else {
				freeTotal += share
			}
		}
		remainder := 1 - float64(pinnedCount)*floor
		for i := range shares {
			if pinned[i] {
				shares[i] = floor
			} else {
				shares[i] = share1(shares[i], freeTotal) * remainder
			}
		}
	}
}

// share1 normalizes one free share against the free total. The free total is
// positive whenever a free share exists (the official loop's invariant), so a
// zero total can only come from a degenerate all-zero input; it then keeps the
// share at zero rather than producing NaN.
func share1(share, freeTotal float64) float64 {
	if !(freeTotal > 0) {
		return 0
	}
	return share / freeTotal
}
