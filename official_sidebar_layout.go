package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// columns.ts:13-17 — SIDEBAR_MIN, SIDEBAR_MAX and SIDEBAR_DEFAULT. The left
// track keeps a saved width clamped to this range, as the right track does
// (official_rightbar_layout.go).
const (
	sidebarMinWidth     = float32(264)
	sidebarMaxWidth     = float32(420)
	sidebarDefaultWidth = float32(280)
)

// sidebarWidthState is the saved left sidebar width: the preference
// computeColumns clamps (columns.ts:58), not the width a collapsed or narrow
// frame draws.
type sidebarWidthState struct {
	px  float32
	set bool
}

// sidebarClampWidth rounds to whole DIPs and clamps to [SIDEBAR_MIN, SIDEBAR_MAX].
func sidebarClampWidth(px float32) float32 {
	return min(sidebarMaxWidth, max(sidebarMinWidth, float32(math.Round(float64(px)))))
}

// sidebarPanelWidth is computeColumns' sidebar term on an expanded frame:
// SIDEBAR_DEFAULT before any drag, otherwise the saved width inside the
// official range.
func (a *desktop) sidebarPanelWidth() float32 {
	if !a.sidebarWidthPref.set {
		return sidebarDefaultWidth
	}
	return sidebarClampWidth(a.sidebarWidthPref.px)
}

// sidebarSetWidth records a dragged width the way the official store does:
// rounded and clamped to the drag range.
func (a *desktop) sidebarSetWidth(px float32) {
	a.sidebarWidthPref = sidebarWidthState{px: sidebarClampWidth(px), set: true}
}

// toggleExpandedSidebar matches layout-store toggleSidebar: collapsing writes
// zero, so reopening uses SIDEBAR_DEFAULT rather than the prior drag width.
func (a *desktop) toggleExpandedSidebar() {
	a.sidebarCollapsed = !a.sidebarCollapsed
	a.sidebarMotion.trackAnimated = true
	a.sidebarWidthPref = sidebarWidthState{}
	a.sidebarDrag = sidebarDragState{}
}

// sidebarDragState is the gesture: the width the press froze, plus the travel
// since then.
type sidebarDragState struct {
	active       bool
	base, travel float32
}

// sidebarResizeHandle draws and drives the frame divider between the sidebar
// and the centre column: an invisible 8px strip over the seam, with the
// col-resize pointer the official handle declares (AppFrame.module.css:214-227).
// The gesture is AppFrame.tsx's: the press freezes the drawn width, pointer
// travel moves it, and the preference clamps every write.
func (a *desktop) sidebarResizeHandle(c *ui.Context, width float32) {
	handle := ui.Box(c).Absolute().Top(0).Bottom(0).Left(width - 4).Width(8).Cursor(ui.CursorResizeColumn)
	if dx, _, held := handle.Dragged(); held {
		if !a.sidebarDrag.active {
			a.sidebarDrag = sidebarDragState{active: true, base: width}
		}
		if dx != 0 {
			a.sidebarDrag.travel += dx
			a.sidebarSetWidth(a.sidebarDrag.base + a.sidebarDrag.travel)
			c.Invalidate()
		}
	} else if a.sidebarDrag.active {
		a.sidebarDrag = sidebarDragState{}
	}
}
