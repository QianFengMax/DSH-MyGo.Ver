package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// rectsIntersect reports whether two boxes share any area.
func rectsIntersect(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// TestSessionPanelContentTopFollowsHeader pins the overlay's containing top to
// the header the Chat view renders: the titled 76px header, and the blank
// Session's 40px title row (ConversationRoot.module.css:17-45).
func TestSessionPanelContentTopFollowsHeader(t *testing.T) {
	a := nativeViewFixture()
	if got := a.sessionPanelContentTop(); got != sessionPanelHeaderHeight {
		t.Fatalf("titled Session content top = %v, want the 76px header", got)
	}
	a.transcript.set(nil)
	if got := a.sessionPanelContentTop(); got != sessionPanelBlankHeaderHeight {
		t.Fatalf("blank Session content top = %v, want the 40px title row", got)
	}
}

// TestSessionPanelOverlayClearsHeaderToggle pins the floating presentation's
// geometry against the conversation header's toggle: the official panel floats
// in the Chat view's aside layer, whose top is the content-area top below the
// header, so top: 12px starts below the header utilities row rather than over it
// (SessionPanel.module.css:55-58; ConversationRoot.module.css:17-31,500-508).
// A pointer press on the toggle must reach the toggle, not the panel.
func TestSessionPanelOverlayClearsHeaderToggle(t *testing.T) {
	a := nativeViewFixture()
	a.sessionID = "session-panel-geometry"
	sessionPanel = sessionPanelState{session: a.sessionID, open: true}
	t.Cleanup(func() { sessionPanel = sessionPanelState{} })

	view := ui.NewTester(a.view, 1448, 838)
	toggle, ok := view.Find("隐藏会话面板")
	if !ok {
		t.Fatalf("header session-panel toggle missing: %v", view.Texts())
	}
	panel, ok := view.Find("会话面板")
	if !ok {
		t.Fatalf("overlay panel missing while open: %v", view.Texts())
	}
	t.Logf("1448x838 toggle=%+v panel=%+v", toggle, panel)
	if toggle.W != 28 || toggle.H != 28 {
		t.Fatalf("toggle = %+v, want the official 28x28 header control", toggle)
	}
	if rectsIntersect(panel, toggle) {
		t.Fatalf("overlay %+v covers the header toggle %+v; the panel must start below the header", panel, toggle)
	}
	if panel.Y < toggle.Y+toggle.H {
		t.Fatalf("overlay top %v does not clear the header toggle's bottom %v", panel.Y, toggle.Y+toggle.H)
	}
	// The bug was a pointer press that landed on the panel: a real click must
	// reach the toggle and close the overlay.
	if err := view.Click("隐藏会话面板"); err != nil {
		t.Fatalf("pointer press cannot reach the header toggle: %v", err)
	}
	view.Frame()
	if _, open := view.Find("会话面板"); open {
		t.Fatal("the overlay stayed open after its toggle was pressed")
	}
}
