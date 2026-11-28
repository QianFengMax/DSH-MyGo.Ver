package dockkit

import "math"

// PlacementPolicy selects where a newly floated panel appears.
type PlacementPolicy int

const (
	// CascadePlacement is the official placement: every new panel steps
	// FloatCascadeStep down and right from the previous one
	// (src/engine/planner.ts:317-339). Panels therefore overlap once more than
	// one is open, which the official design accepts because a lifted panel and
	// its shadow tell them apart.
	CascadePlacement PlacementPolicy = iota
	// AvoidOverlap keeps the cascade's starting point but walks a
	// FloatCascadeStep grid from there until it finds a rectangle that shares no
	// positive area with an open panel, and falls back to the cascade rectangle
	// when the viewport has no such slot. A native window has no shadow to
	// separate two panels, so an embedder may choose this policy; it is not the
	// official default.
	AvoidOverlap
)

// CascadeRect returns where the index-th floating panel appears under the
// official cascade, projected into the viewport: FloatOrigin stepped by
// FloatCascadeStep per open panel, at the given size
// (src/engine/planner.ts:330).
func CascadeRect(index int, size Size, bounds FloatBounds) FloatRect {
	step := float64(index) * FloatCascadeStep
	return LegalFloatRect(FloatRect{
		X:      FloatOrigin.Width + step,
		Y:      FloatOrigin.Height + step,
		Width:  size.Width,
		Height: size.Height,
	}, bounds)
}

// PlaceFloat returns the rectangle a newly floated panel takes. index is how
// many panels are already open, size the panel's size, and existing the
// rectangles the open panels currently draw at; policy picks the cascade or the
// overlap-avoiding walk.
//
// Under CascadePlacement the result is exactly CascadeRect. Under AvoidOverlap
// the walk starts at that same rectangle, so the first panel and any panel with
// a free slot near the cascade origin are placed identically; the result always
// lies inside bounds, and never shares positive area with existing when the
// grid holds a free slot.
func PlaceFloat(index int, existing []FloatRect, size Size, bounds FloatBounds, policy PlacementPolicy) FloatRect {
	start := CascadeRect(index, size, bounds)
	if policy != AvoidOverlap || !overlapsAny(start, existing) {
		return start
	}
	width := math.Min(size.Width, bounds.Width)
	height := math.Min(size.Height, bounds.Height-bounds.Top)
	if !(width > 0) || !(height > 0) {
		return start
	}
	maxX := bounds.Width - width
	maxY := bounds.Height - height
	for y := start.Y; y <= maxY; y += FloatCascadeStep {
		for x := start.X; x <= maxX; x += FloatCascadeStep {
			candidate := FloatRect{X: x, Y: y, Width: width, Height: height}
			if !overlapsAny(candidate, existing) {
				return candidate
			}
		}
	}
	return start
}

// overlapsAny reports whether rect shares positive area with any existing
// rectangle.
func overlapsAny(rect FloatRect, existing []FloatRect) bool {
	for _, other := range existing {
		if rect.Rect().Intersects(other.Rect()) {
			return true
		}
	}
	return false
}

// RaisePane moves a pane to the top of the floating z order, leaving the order
// of the others alone (src/engine/operations.ts:31). A pane that is not listed
// is appended, so a caller that raises a pane it did not find still ends with a
// valid order.
func RaisePane(floats []PaneID, id PaneID) []PaneID {
	out := make([]PaneID, 0, len(floats)+1)
	for _, pane := range floats {
		if pane != id {
			out = append(out, pane)
		}
	}
	return append(out, id)
}

// FloatZ returns a floating panel's z-index within the float layer: depth+1 for
// a resting panel, count+1 for the panel a gesture has lifted
// (src/components/FloatLayer.tsx:372). count is the number of floating panels.
func FloatZ(depth, count int, lifted bool) int {
	if lifted {
		return count + 1
	}
	return depth + 1
}

// Z-order layers of the docking surface, in the stylesheet's own numbers.
//
// The docked tree sits at 10, the floating panels at 60, and the tab menu at 70,
// which is why a menu opened from a tab never sits under a panel
// (dockkit.module.css:149, 161, 553). The right Sidebar publishes the first two
// on its panel (ui-sidebar-right shell/SidebarRight.module.css:39-40); in
// fullscreen it raises the docked layer to 40 while floats stay at 60
// (dockkit.module.css:102). The menu layer lives outside the float layer's
// stacking context, so its 70 is absolute.
const (
	// LayerDock is the docked split tree's stacking level.
	LayerDock = 10
	// LayerDockFullscreen is the docked tree's level when the panel covers the
	// viewport: above frame overlays (20), below floating panels (60).
	LayerDockFullscreen = 40
	// LayerFloat is the floating layer's stacking level.
	LayerFloat = 60
	// LayerMenu is the tab context menu's stacking level, above floats.
	LayerMenu = 70
)
