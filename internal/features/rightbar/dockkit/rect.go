package dockkit

import "math"

// Rect is a measured rectangle in viewport coordinates, the official
// `Rect` of src/engine/geometry.ts:11.
type Rect struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// Size is a width/height pair used as a floating-panel bound, the official
// `Size` of src/engine/geometry.ts:176.
type Size struct {
	Width  float64
	Height float64
}

// FloatRect is a floating pane's viewport rectangle in CSS pixels, the
// official `FloatRect` of src/contract/types.ts:50.
type FloatRect struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// FloatBounds is the viewport region floating panels stay inside:
// [0, width] horizontally and [top, height] vertically, where top keeps the
// panel header clear of window chrome. Mirrors src/engine/geometry.ts:213.
type FloatBounds struct {
	Top    float64
	Width  float64
	Height float64
}

// Size of a floating rectangle.
func (r FloatRect) Size() Size {
	return Size{Width: r.Width, Height: r.Height}
}

// Rect converts the floating rectangle to a measured rectangle, for the
// rectangle helpers and for hit tests.
func (r FloatRect) Rect() Rect {
	return Rect{X: r.X, Y: r.Y, Width: r.Width, Height: r.Height}
}

// FloatRectOf converts a measured rectangle to a floating rectangle.
func FloatRectOf(r Rect) FloatRect {
	return FloatRect{X: r.X, Y: r.Y, Width: r.Width, Height: r.Height}
}

// Right edge of the rectangle.
func (r Rect) Right() float64 { return r.X + r.Width }

// Bottom edge of the rectangle.
func (r Rect) Bottom() float64 { return r.Y + r.Height }

// Center of the rectangle.
func (r Rect) Center() (x, y float64) {
	return r.X + r.Width/2, r.Y + r.Height/2
}

// Contains reports whether the point lies on or inside the rectangle, edges
// included: the official containsPoint (src/engine/geometry.ts:32).
func (r Rect) Contains(x, y float64) bool {
	return x >= r.X && x <= r.X+r.Width && y >= r.Y && y <= r.Y+r.Height
}

// Intersects reports whether two rectangles share positive area. Rectangles
// that only touch along an edge do not intersect, so abutted panes never
// report an overlap.
func (r Rect) Intersects(other Rect) bool {
	return r.X < other.Right() && other.X < r.Right() && r.Y < other.Bottom() && other.Y < r.Bottom()
}

// Inset returns the rectangle shrunk by the given edges; a negative result
// clamps at zero size.
func (r Rect) Inset(top, right, bottom, left float64) Rect {
	return Rect{
		X:      r.X + left,
		Y:      r.Y + top,
		Width:  math.Max(0, r.Width-left-right),
		Height: math.Max(0, r.Height-top-bottom),
	}
}

// SplitHorizontally divides the rectangle at x into a left and a right part.
// x is clamped to the rectangle so neither part is negative.
func (r Rect) SplitHorizontally(x float64) (left, right Rect) {
	at := clampAxis(x, r.X, r.Right())
	left = Rect{X: r.X, Y: r.Y, Width: at - r.X, Height: r.Height}
	right = Rect{X: at, Y: r.Y, Width: r.Right() - at, Height: r.Height}
	return left, right
}

// SplitVertically divides the rectangle at y into a top and a bottom part.
func (r Rect) SplitVertically(y float64) (top, bottom Rect) {
	at := clampAxis(y, r.Y, r.Bottom())
	top = Rect{X: r.X, Y: r.Y, Width: r.Width, Height: at - r.Y}
	bottom = Rect{X: r.X, Y: at, Width: r.Width, Height: r.Bottom() - at}
	return top, bottom
}

// Equal reports whether two rectangles agree in every coordinate. Floating
// panels compare rectangles to decide whether a gesture settled a change,
// mirroring sameRect in src/components/FloatLayer.tsx:66.
func (r Rect) Equal(other Rect) bool {
	return r.X == other.X && r.Y == other.Y && r.Width == other.Width && r.Height == other.Height
}

// Equal reports whether two floating rectangles agree in every coordinate.
func (r FloatRect) Equal(other FloatRect) bool {
	return r.X == other.X && r.Y == other.Y && r.Width == other.Width && r.Height == other.Height
}

// clampAxis clamps one axis into [min, max]; an empty span pins it at min,
// the official clampAxis (src/engine/geometry.ts:223).
func clampAxis(value, min, max float64) float64 {
	return math.Max(min, math.Min(value, max))
}

// SameSize reports whether two sizes agree in both dimensions.
func (s Size) SameSize(other Size) bool {
	return s.Width == other.Width && s.Height == other.Height
}
