package app

import (
	"math"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo/ui"
)

// The right column's width contract and the divider the user drags. The frame's
// right track is a two-child row split: the centre takes what is left and the
// right sidebar takes the resolved right track, so the separator behaves as a
// row split's divider — no layout width, a 0.5px hairline on the seam and an
// 8px pointer band across it, the arithmetic internal/dockkit already owns.
//
// Official sources:
//   - packages/client/ui-layout/src/client/columns.ts:11 — CENTER_MIN = 400,
//     the centre floor that decides whether the right track can show at all.
//   - columns.ts:27 — RIGHTBAR_MIN = 300, the drag clamp floor.
//   - columns.ts:29 — RIGHTBAR_MAX_RATIO = 0.7, the widest normal right panel
//     as a share of the frame.
//   - columns.ts:31 — RIGHTBAR_DEFAULT_RATIO = 0.45, the first-open width.
//   - columns.ts:40-42 — clampWidth: min(max, max(min, Math.round(px))).
//   - columns.ts:55-64 — computeColumns: no track when the preference is 0 or
//     the room left for it is under RIGHTBAR_MIN; otherwise the preference
//     clamped to [300, 70% of the frame] and cut to the available room.
//   - ui-layout/src/client/stores.ts:29-33 — the saved width preference is
//     null before the first opening and survives a frame resize and closing.
//   - stores.ts:125-128 — setRightbar clamps to
//     [300, max(300, 70% of the viewport)] and rounds.
//   - stores.ts:134 — the first opening seeds
//     max(300, round(viewport * 0.45)).
//   - ui-layout/src/client/AppFrame.tsx:184 — the preference is
//     `layoutInfo.rightbar ?? viewport * RIGHTBAR_DEFAULT_RATIO`.
//   - AppFrame.tsx:191-196,269,295-297 — the rendered width is computeColumns'
//     right track; the occupant gets it and the grid bids up to it.
//   - AppFrame.tsx:66-126 — the drag handle: pointer capture, rAF-throttled dx
//     against the drag-start origin, and one frozen drag base.
//   - AppFrame.tsx:202-204,257-260 — the base is the rendered width captured at
//     drag start, frozen for the gesture so deltas do not compound;
//     `setRightbar(base - dx)`, so dragging left widens the panel.
//   - AppFrame.tsx:338-340 — the handle exists only while the panel is shown,
//     not fullscreen, and the normal width is positive.
//   - AppFrame.module.css:214-230 — an 8px hit strip centred on the border via
//     `margin-left: -4px`, `cursor: col-resize`, `z-index: 11`, top/bottom 0.
//   - AppFrame.module.css:214-219 — no visible pill: "the right column never
//     had one".
//   - ui-dockkit/src/components/dockkit.module.css:39-80 — a row divider takes
//     no layout room, paints its 0.5px hairline on the seam and its ::after
//     reaches 4px over each neighbour, an 8px band.
//
// MyGo adaptation: ui.Split's divider owns the same arithmetic, but this frame
// is view.go's row (another block's file), whose children are sized by their own
// widths, so the handle drives the saved width here and the row lays out again
// on the next frame. No guide page, so no add-tab action changes the width.

// The official right-track contract (columns.ts:11-31).
const (
	// rightbarCenterMinWidth is CENTER_MIN: the centre column the right track
	// must leave open before it may show at all (columns.ts:11).
	rightbarCenterMinWidth = float32(400)
	// rightbarMinWidth is RIGHTBAR_MIN, the drag clamp floor (columns.ts:27).
	rightbarMinWidth = float32(300)
	// rightbarMaxRatio is RIGHTBAR_MAX_RATIO, the widest normal right panel as
	// a share of the frame (columns.ts:29).
	rightbarMaxRatio = float32(0.7)
	// rightbarDefaultRatio is RIGHTBAR_DEFAULT_RATIO, the first-open
	// preference (columns.ts:31).
	rightbarDefaultRatio = float32(0.45)
	// rightbarFrameFallback is the frame width MyGo assumes before the window
	// has measured itself, the same default official_rightbar.go's pre-dockkit
	// width used.
	rightbarFrameFallback = float32(1448)
)

// rightbarWidthState is the saved right panel width, the official
// `layoutInfo.rightbar` (stores.ts:29-33): unset before the first opening,
// then seeded from 45% of the frame and kept across a frame resize, a
// close and a Session switch because it is root-scoped in the official store.
// MyGo keeps it in process state: desktop's field list is desktop.go's
// (another block's), and a process runs one window.
type rightbarWidthState struct {
	// px is the saved preference, valid when set.
	px float32
	// set reports whether first opening or a drag saved the px preference.
	set bool
}

// rightbarWidthPreference is that saved width.
var rightbarWidthPreference rightbarWidthState

// rightbarDrag is the divider gesture's frozen base (AppFrame.tsx:202-204):
// the width the panel drew when the press landed, and the pointer travel since,
// so every frame resolves the same absolute width instead of compounding
// per-frame deltas and their rounding.
type rightbarDrag struct {
	// active reports that a press on the handle started this drag.
	active bool
	// base is the rendered width at the press, in DIPs.
	base float32
	// travel is the pointer travel since the press, positive to the right.
	travel float32
}

// rightbarDragState is the one gesture the handle can be running.
var rightbarDragState rightbarDrag

// rightbarFrameWidth uses the live content size (mygo/ui/context.go:420-421),
// which is available before the first layout. Root.Bounds is the preceding
// layout and must not seed the first-open preference from a fallback.
func rightbarFrameWidth(c *ui.Context) float32 {
	frame, _ := c.Size()
	if frame <= 0 {
		return rightbarFrameFallback
	}
	return frame
}

// rightbarClampWidth is columns.ts:40-42 clampWidth: round the request and hold
// it between min and max, max winning when the two cross.
func rightbarClampWidth(px, minPx, maxPx float32) float32 {
	return min(maxPx, max(minPx, float32(math.Round(float64(px)))))
}

// rightbarPanelWidth is the right track of computeColumns (columns.ts:55-64):
// the saved preference — the 45% first-open width before any drag
// (stores.ts:134, AppFrame.tsx:184) — clamped to [300, 70% of the frame]
// (stores.ts:125-128) and cut to the room left after the centre's 400px floor.
// The track closes instead of squeezing the conversation below that floor
// (columns.ts:60-62).
func (a *desktop) rightbarPanelWidth(c *ui.Context) float32 {
	frame := rightbarFrameWidth(c)
	preference := frame * rightbarDefaultRatio
	if !rightbarWidthPreference.set && a.rightbarPaneOpen() {
		// Opening seeds a px value once; responsive concessions and closing
		// do not rewrite it (stores.ts:129-137).
		rightbarWidthPreference = rightbarWidthState{
			px:  max(rightbarMinWidth, float32(math.Round(float64(preference)))),
			set: true,
		}
	}
	if rightbarWidthPreference.set {
		preference = rightbarWidthPreference.px
	}
	available := frame - a.sidebarWidth(c) - rightbarCenterMinWidth
	if available < rightbarMinWidth {
		return 0
	}
	return min(available, rightbarClampWidth(preference, rightbarMinWidth, frame*rightbarMaxRatio))
}

// rightbarSetWidth records a dragged width as actions.setRightbar does
// (stores.ts:125-128): rounded and clamped to [300, max(300, 70% of the
// frame)]. The track may still render narrower than this when the centre's
// floor needs the room (computeColumns), which is why the saved preference
// must not be the rendered width.
func (a *desktop) rightbarSetWidth(c *ui.Context, px float32) {
	frame := rightbarFrameWidth(c)
	rightbarWidthPreference = rightbarWidthState{
		px:  rightbarClampWidth(px, rightbarMinWidth, max(rightbarMinWidth, frame*rightbarMaxRatio)),
		set: true,
	}
}

// rightbarDividerBandAt resolves the frame's column divider in the panel's own
// coordinates: the seam sits at the panel's start edge, x 0, and dockkit owns
// the box a row divider draws there — the zero-width seam and the 8px pointer
// strip centred on it (dockkit.module.css:75-80, DividerFromRects). The
// result's Hit.X is negative: the strip overhangs the centre column. The
// split's fractions are not read by a divider's box.
func rightbarDividerBandAt(width float32) dockkit.DividerBox {
	split := dockkit.SplitNode{
		ID:       "rightbar-frame",
		Axis:     dockkit.AxisRow,
		Children: []dockkit.NodeID{"center", "rightbar"},
		Sizes:    []float64{0.5, 0.5},
	}
	before := dockkit.Rect{X: -1, Width: 1, Height: 1}
	after := dockkit.Rect{X: 0, Width: float64(width), Height: 1}
	return dockkit.DividerFromRects(split, 0, before, after)
}

// rightbarResizeHandle draws and drives the frame's column divider: an invisible
// 8px strip over the panel's start edge (AppFrame.module.css:214-219 — the right
// column never had a visible pill), the col-resize pointer the official handle
// declares (:227), spanning the frame's height (:222-225).
//
// The gesture is AppFrame.tsx's: the press freezes the width the panel draws at,
// pointer travel is subtracted from it and written through the preference's
// clamp. Clicks, including a double click, do not change the width
// (AppFrame.tsx:113-124 has only pointer gesture handlers).
func (a *desktop) rightbarResizeHandle(c *ui.Context, width float32) {
	band := rightbarDividerBandAt(width)
	handle := ui.Box(c).Absolute().Top(0).Bottom(0).
		Start(float32(band.Hit.X)).Width(float32(band.Hit.Width)).
		Cursor(ui.CursorResizeColumn)
	if dx, _, held := handle.Dragged(); held {
		if !rightbarDragState.active {
			rightbarDragState = rightbarDrag{active: true, base: width}
		}
		if dx != 0 {
			rightbarDragState.travel += dx
			a.rightbarSetWidth(c, rightbarDragState.base-rightbarDragState.travel)
			c.Invalidate()
		}
	} else if rightbarDragState.active {
		// The press ended: the last written width stands (a release without a
		// last move writes nothing, as the official pointerup's final report
		// would resolve the same width the moves already wrote).
		rightbarDragState = rightbarDrag{}
	}
}
