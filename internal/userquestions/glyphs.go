package userquestions

import "github.com/egoist/mygo/ui"

// The card's own marks are painted as paths, not loaded from the icon sprite:
// the geometry is a few numbers and it scales to any control size. The path
// data is copied verbatim from ui-primitives/src/icons/artwork.ts, named on
// each entry, so a card glyph cannot drift from the sprite.
type cardGlyph struct {
	// min is the viewBox origin of the artwork.
	min float32
	// box is the viewBox side.
	box  float32
	path *ui.Path
}

// cardGlyphStroke is the artwork's 1 DIP stroke at 1:1.
const cardGlyphStroke float32 = 1

var (
	// 'chevron-down-outline' (viewBox 1 1 14 14), the minimize control.
	glyphChevronDown = newCardGlyph(1, 14,
		"M4 6L7.29289 9.29289C7.68342 9.68342 8.31658 9.68342 8.70711 9.29289L12 6")
	// 'chevron-up-outline', the maximize control.
	glyphChevronUp = newCardGlyph(1, 14,
		"M12 10L8.70711 6.70711C8.31658 6.31658 7.68342 6.31658 7.29289 6.70711L4 10")
	// 'chevron-left-outline', the pager's previous control.
	glyphChevronLeft = newCardGlyph(1, 14,
		"M10 4L6.70711 7.29289C6.31658 7.68342 6.31658 8.31658 6.70711 8.70711L10 12")
	// 'chevron-right-outline', the pager's next control.
	glyphChevronRight = newCardGlyph(1, 14,
		"M6 12L9.29289 8.70711C9.68342 8.31658 9.68342 7.68342 9.29289 7.29289L6 4")
	// 'close-outline' (viewBox 0 0 16 16), the panel's close/cancel control.
	glyphClose = newCardGlyph(0, 16,
		"M2.5 2.5L13.5 13.5M13.5 2.5L2.5 13.5")
	// 'check-outline' (viewBox 0 0 16 16), the multi-select check.
	glyphCheck = newCardGlyph(0, 16,
		"M2.25 8.5L5.49732 11.7473C5.90519 12.1552 6.57263 12.1344 6.95426 11.7018L13.75 4")
	// 'edit-outline' (viewBox 0 0 16 16), the single-select custom row seat.
	glyphEdit = newCardGlyph(0, 16,
		"M8.85596 2.19971H4.19971C3.09514 2.19971 2.19971 3.09514 2.19971 4.19971V11.8003C2.19971 12.9049 3.09514 13.8003 4.19971 13.8003H11.8003C12.9049 13.8003 13.8003 12.9049 13.8003 11.8003V7.89893"+
			"M7.7849 8.23878L13.888 2.13574")
	// 'copy-outline' (viewBox 0 0 16 16), the reply bubble's copy action: the
	// front sheet plus the back sheet's upper contour.
	glyphCopy = newCardGlyph(0, 16,
		"M3.02075 5.57373A1.5 1.5 0 0 1 4.52075 4.07373H10.41399A2 2 0 0 1 12.41399 6.07373V12.96695A1.5 1.5 0 0 1 10.91399 14.46695H4.52075A1.5 1.5 0 0 1 3.02075 12.96695Z"+
			"M5.9792 2.03296A1.5 1.5 0 0 1 7.4792 1.53296H12.4792A2 2 0 0 1 14.4792 3.53296V9.42847A1.5 1.5 0 0 1 12.9792 10.92847")
)

// newCardGlyph parses one artwork path.
func newCardGlyph(min, box float32, data string) cardGlyph {
	path, err := ui.ParsePath(data)
	if err != nil {
		// The path data is a compile-time constant of this package.
		panic("userquestions: glyph path: " + err.Error())
	}
	path.Cap(ui.RoundCap).Join(ui.RoundJoin)
	return cardGlyph{min: min, box: box, path: path}
}

// paintCardGlyph draws g scaled to the element's box in color, keeping the
// artwork's 1 DIP stroke at any size.
func paintCardGlyph(g cardGlyph, color ui.Color) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		side := r.W
		if r.H < side {
			side = r.H
		}
		if side <= 0 {
			return
		}
		scale := side / g.box
		p.Transform(ui.Scaling(scale, scale), r.X-g.min*scale, r.Y-g.min*scale, func() {
			p.StrokePath(g.path, cardGlyphStroke/scale, color)
		})
	}
}

// cardGlyphBox returns a box that draws g centered.
func cardGlyphBox(c *ui.Context, g cardGlyph, side float32, color ui.Color) ui.Element {
	return ui.Box(c).Size(side, side).Shrink(0).Draw(paintCardGlyph(g, color))
}
