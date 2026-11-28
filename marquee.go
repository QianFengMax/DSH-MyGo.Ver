package main

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Hover marquee for single-line text that its cell clips: while the pointer is
// on the owning row, the text travels to its far edge, and leaving returns it
// to the start. The official UI builds it from useHoverMarquee + MarqueeText
// (ui-primitives/src/Marquee.tsx) and Marquee.module.css; the browser measures
// scrollWidth against clientWidth, which a Go UI cannot read, so the equivalent
// measures the text with the painter and takes the cell width from the caller.
// Numbers from that source:
//   - overflow of at most 8px stays put (Marquee.tsx:10-12);
//   - travel at 0.03 px per ms, i.e. 30 px/s, duration rounded to ms
//     (Marquee.tsx:14-15,37-44);
//   - the text rests as one ellipsized line; while marqueing the ellipsis drops
//     and the inner line travels by -range over that duration
//     (Marquee.module.css:5-34);
//   - reduced motion shows the far edge at once (Marquee.module.css:36-46),
//     which MyGo's animation helpers already do when the desktop asks for less
//     motion (ui.Animation's ReduceMotion handling).
//
// Deviations, documented for the block report: the 12px gradient fades on both
// clipping edges need a mask-image gradient per glyph line, which MyGo text
// does not expose, so the cell hard-clips instead; and the travel is a linear
// Animate rather than a CSS keyframe, so it restarts from the start line after
// the pointer leaves, as the official hook does by resetting to rest.
const (
	marqueeMinReveal = float32(8)    // MIN_REVEAL_PX
	marqueePXPerMS   = float32(0.03) // PX_PER_MS, 30 px/s
)

// marqueeTextStyle is the type the caller paints the title with. Color is the
// resting ink; the marquee does not change it.
type marqueeTextStyle struct {
	Font   string
	Size   float32
	Weight int
	Color  ui.Color
}

// marqueeTravel is the DOM-free equivalent of useHoverMarquee's travel():
// the overflow distance, the time it takes at 30 px/s, and whether the text
// moves at all. Overflow of at most 8px does not (Marquee.tsx:37-44).
func marqueeTravel(textWidth, cellWidth float32) (distance float32, duration time.Duration, moving bool) {
	overflow := textWidth - cellWidth
	if overflow <= marqueeMinReveal {
		return 0, 0, false
	}
	return overflow, time.Duration(math.Round(float64(overflow/marqueePXPerMS))) * time.Millisecond, true
}

// hoverMarqueeState remembers whether this cell is mid-travel, so the first
// hovered frame can start the animation from the resting position (Animate
// starts a value at its first target) and leaving can snap back once.
type hoverMarqueeState struct {
	travelling bool
}

// hoverMarquee draws one line of text that clips with an ellipsis at rest and,
// while hovered, travels left until its tail is visible (MarqueeText +
// useHoverMarquee). cellWidth is the clipping cell's width in DIPs, lineHeight
// the row's fixed line box, and hovered the owning row's hover state. A caller
// with an open row menu can pass hovered || menuOpen to keep the title
// travelling, as the hook's hold option does (Marquee.tsx:26-29,69-92).
func hoverMarquee(c *ui.Context, text string, cellWidth, lineHeight float32, hovered bool, style marqueeTextStyle) ui.Element {
	cell := ui.Box(c).Width(cellWidth).Height(lineHeight).Shrink(0).
		AlignItems(ui.Start).Justify(ui.Start).ClipX()
	cell.Children(func() {
		textWidth, _ := c.MeasureText(0, ui.Span{Text: text, Font: style.Font, Size: style.Size, Weight: style.Weight})
		distance, duration, moving := marqueeTravel(textWidth, cellWidth)
		state := ui.Local(cell, "hover-marquee", func() hoverMarqueeState { return hoverMarqueeState{} })
		line := ui.Text(c, text).Font(style.Font).FontSize(style.Size).FontWeight(style.Weight).
			TextColor(style.Color).SingleLine().Shrink(0)
		if moving && hovered {
			// Laying the line out at its measured width keeps the whole string
			// available under the moving clip; a cell-constrained line would
			// carry its ellipsis along instead of revealing the tail.
			line.Width(textWidth)
			if !state.travelling {
				line.Jump("marquee", 0)
				state.travelling = true
			}
			line.Translate(line.AnimateWith("marquee", -distance, duration, ui.Linear), 0)
		} else {
			line.MaxWidth(cellWidth)
			if state.travelling {
				line.Jump("marquee", 0)
				state.travelling = false
			}
		}
	})
	return cell
}
