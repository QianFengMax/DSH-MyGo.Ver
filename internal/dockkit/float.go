package dockkit

import "math"

// LegalFloatRect returns the nearest rectangle that lies inside the bounds,
// per axis (src/engine/geometry.ts:235). A panel larger than the bounds on an
// axis takes the bounds' size on that axis, so its header controls and resize
// corner stay reachable.
func LegalFloatRect(rect FloatRect, bounds FloatBounds) FloatRect {
	width := math.Min(rect.Width, bounds.Width)
	height := math.Min(rect.Height, bounds.Height-bounds.Top)
	return FloatRect{
		X:      clampAxis(rect.X, 0, bounds.Width-width),
		Y:      clampAxis(rect.Y, bounds.Top, bounds.Height-height),
		Width:  width,
		Height: height,
	}
}

// resist is the displacement past an edge for a pointer overflow: slope 1 at
// the edge, approaching FloatResistance (src/engine/geometry.ts:247).
func resist(overflow float64) float64 {
	return math.Copysign(FloatResistance*math.Abs(overflow)/(FloatResistance+math.Abs(overflow)), overflow)
}

// ResistedRect returns where a dragged panel draws when the pointer has taken
// it past an edge: the legal rectangle plus a resisted share of the overflow on
// each axis (src/engine/geometry.ts:258). While the desired rectangle is legal
// the result equals it.
func ResistedRect(desired FloatRect, bounds FloatBounds) FloatRect {
	legal := LegalFloatRect(desired, bounds)
	return FloatRect{
		X:      legal.X + resist(desired.X-legal.X),
		Y:      legal.Y + resist(desired.Y-legal.Y),
		Width:  legal.Width,
		Height: legal.Height,
	}
}

// maxInvertible is the largest displacement UnresistedRect inverts; resist only
// approaches FloatResistance (src/engine/geometry.ts:264).
const maxInvertible = FloatResistance * 0.99

// unresist maps a displacement back to the pointer overflow that produces it,
// capped at maxInvertible (src/engine/geometry.ts:271).
func unresist(displacement float64) float64 {
	shown := math.Min(math.Abs(displacement), maxInvertible)
	return math.Copysign(FloatResistance*shown/(FloatResistance-shown), displacement)
}

// UnresistedRect returns the rectangle a drag must start from so that zero
// pointer travel draws drawn: the inverse of ResistedRect, so a press on a panel
// still outside the bounds picks it up where it is
// (src/engine/geometry.ts:284).
func UnresistedRect(drawn FloatRect, bounds FloatBounds) FloatRect {
	legal := LegalFloatRect(drawn, bounds)
	return FloatRect{
		X:      legal.X + unresist(drawn.X-legal.X),
		Y:      legal.Y + unresist(drawn.Y-legal.Y),
		Width:  legal.Width,
		Height: legal.Height,
	}
}

// BoundedResize returns a resized rectangle whose bottom-right corner stays
// inside the bounds, never below the minimum size (src/engine/geometry.ts:297).
// The origin is unchanged; only the size is capped.
func BoundedResize(rect FloatRect, bounds FloatBounds, min Size) FloatRect {
	return FloatRect{
		X:      rect.X,
		Y:      rect.Y,
		Width:  math.Max(min.Width, math.Min(rect.Width, bounds.Width-rect.X)),
		Height: math.Max(min.Height, math.Min(rect.Height, bounds.Height-rect.Y)),
	}
}

// MovedRect returns a floating panel's rectangle after a drag
// (src/engine/geometry.ts:189). The size is unchanged.
func MovedRect(rect FloatRect, dx, dy float64) FloatRect {
	return FloatRect{X: rect.X + dx, Y: rect.Y + dy, Width: rect.Width, Height: rect.Height}
}

// ResizedRect returns a floating panel's rectangle after a bottom-right resize
// (src/engine/geometry.ts:201). The origin is unchanged and the size never
// drops below min.
func ResizedRect(rect FloatRect, dx, dy float64, min Size) FloatRect {
	return FloatRect{
		X:      rect.X,
		Y:      rect.Y,
		Width:  math.Max(min.Width, rect.Width+dx),
		Height: math.Max(min.Height, rect.Height+dy),
	}
}

// FloatRectAt returns where a panel should appear when a tab is dropped outside
// the docked area: a rectangle whose header sits under the drop point
// (src/engine/geometry.ts:312). The origin never goes negative on either axis.
func FloatRectAt(x, y float64, size Size) FloatRect {
	return FloatRect{
		X:      math.Max(0, x-GrabOffset.Width),
		Y:      math.Max(0, y-GrabOffset.Height),
		Width:  size.Width,
		Height: size.Height,
	}
}

// FloatGesture is one floating-panel gesture: a move of the grip or a resize
// from the bottom-right corner, and the rectangle it started from
// (src/components/FloatLayer.tsx:49).
type FloatGesture struct {
	// Mode is whether the gesture moves or resizes.
	Mode FloatGestureMode
	// OriginX and OriginY are the pointer position at the press.
	OriginX float64
	OriginY float64
	// Rect is the rectangle the gesture started from.
	Rect FloatRect
}

// FloatGestureMode is which floating-panel gesture is in flight.
type FloatGestureMode int

// Floating-panel gesture modes.
const (
	// GestureMove drags the panel's header grip.
	GestureMove FloatGestureMode = iota
	// GestureResize drags the panel's bottom-right corner.
	GestureResize
)

// DraggedRect returns the rectangle the pointer travel asks for, before the
// viewport has its say (src/components/FloatLayer.tsx:57).
func DraggedRect(gesture FloatGesture, x, y float64) FloatRect {
	dx, dy := x-gesture.OriginX, y-gesture.OriginY
	if gesture.Mode == GestureResize {
		return ResizedRect(gesture.Rect, dx, dy, FloatMinSize)
	}
	return MovedRect(gesture.Rect, dx, dy)
}

// FloatReach reports the rectangle a floating panel draws at for a pointer
// position, and the legal rectangle a release there records
// (src/components/FloatLayer.tsx:273).
//
// A move draws with resistance past an edge and records the legal rectangle. A
// resize keeps its origin, which lies outside the viewport when the press
// caught a returning panel or the viewport shrank mid-gesture; the release
// records the legal rectangle and the caller springs the panel there. With
// reducedMotion both draw the legal rectangle, so no motion is invented when
// the platform asks for none.
func FloatReach(gesture FloatGesture, x, y float64, bounds FloatBounds, reducedMotion bool) (drawn, legal FloatRect) {
	desired := DraggedRect(gesture, x, y)
	if gesture.Mode == GestureResize {
		resized := BoundedResize(desired, bounds, FloatMinSize)
		legal = LegalFloatRect(resized, bounds)
		if reducedMotion {
			return legal, legal
		}
		return resized, legal
	}
	legal = LegalFloatRect(desired, bounds)
	if reducedMotion {
		return legal, legal
	}
	return ResistedRect(desired, bounds), legal
}
