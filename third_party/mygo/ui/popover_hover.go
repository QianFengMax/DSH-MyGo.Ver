package ui

import "time"

// hoverLingerKey keeps a hover popover's linger state apart from the app's
// Local values on the same anchor.
type hoverLingerKey struct{}

type hoverLinger struct {
	leftAt time.Time
}

// PopoverBaseHover shows a PopoverBase whose panel outlives the pointer
// leaving its anchor and its panel, for a card that the pointer can enter:
// while the pointer is over either, the panel stays; after it leaves both, the
// panel closes once linger has passed. That grace lets the pointer cross the gap
// from the anchor to the panel, or come back within it, without the panel
// vanishing. A press outside the panel and the anchor, or Escape, still closes
// it at once, as PopoverBase's does. A caller that keeps *open true past a frame
// must build it every frame, as it does with PopoverBase.
func corePopoverBaseHover(c *context, anchor *node, open *bool, linger time.Duration, fn func(panel *node)) *node {
	if !*open {
		return nil
	}
	panel := popover(c, anchor, open, false, fn)
	if panel == nil || !*open {
		return panel
	}
	// The anchor is rebuilt every frame the caller keeps the panel open, so its
	// Local holds the grace across frames; the overlay panel itself is opened
	// afresh each pass and cannot.
	st := coreLocal(anchor, hoverLingerKey{}, func() hoverLinger { return hoverLinger{} })
	now := c.Now()
	if panel.Hovered() || anchor.Hovered() {
		st.leftAt = time.Time{}
		return panel
	}
	if st.leftAt.IsZero() {
		st.leftAt = now
		c.After(linger)
		return panel
	}
	if remaining := linger - now.Sub(st.leftAt); remaining > 0 {
		c.After(remaining)
		return panel
	}
	*open = false
	// The panel is still in this frame; ask for the one that drops it.
	c.Invalidate()
	return panel
}
