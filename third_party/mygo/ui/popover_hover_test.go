package ui

import (
	"testing"
	"time"
)

// A PopoverBaseHover panel stays while the pointer is on its anchor or on the
// panel, survives a return within the grace, and closes after the grace when
// the pointer leaves both.
func TestPopoverBaseHoverLingers(t *testing.T) {
	var open bool
	tt := NewTester(func(c *Context) {
		row := ButtonBase(c).Key("row").Size(100, 30).Label("row")
		if row.Hovered() {
			open = true
		}
		if open {
			PopoverBaseHover(c, row, &open, 100*time.Millisecond, func(panel Element) {
				panel.AttachTo(row, AnchorEnd, AnchorStart).MarginStart(8)
				panel.Column().Width(120).Padding(10).Gap(4).Children(func() {
					Text(c, "card title")
					Text(c, "card path")
				})
			})
		}
	}, 400, 300)

	tt.Move(50, 15)
	tt.Frame()
	if !tt.HasText("card path") {
		t.Fatalf("card did not open on the anchor; texts: %q", tt.Texts())
	}
	card, ok := tt.Find("card path")
	if !ok {
		t.Fatalf("card path has no box; texts: %q", tt.Texts())
	}
	// Onto the card.
	tt.Move(card.X+5, card.Y+5)
	tt.Frame()
	if !tt.HasText("card path") {
		t.Fatalf("card closed when the pointer moved onto it; texts: %q", tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("card path") {
		t.Fatalf("card closed while the pointer rested on it; texts: %q", tt.Texts())
	}
	// Out of both, then back within the grace.
	tt.Move(300, 250)
	tt.Frame()
	if !tt.HasText("card path") {
		t.Fatalf("card closed before the grace; texts: %q", tt.Texts())
	}
	tt.Advance(40 * time.Millisecond)
	tt.Move(card.X+5, card.Y+5)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("card path") {
		t.Fatalf("card closed after a return within the grace; texts: %q", tt.Texts())
	}
	// Out of both for longer than the grace.
	tt.Move(300, 250)
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	// The closing frame sets the state; settle the frame it asked for.
	tt.Frame()
	if tt.HasText("card path") {
		t.Fatalf("card stayed after the grace; texts: %q", tt.Texts())
	}
}
