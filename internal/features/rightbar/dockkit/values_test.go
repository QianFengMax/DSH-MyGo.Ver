package dockkit

import "testing"

// TestValueNames pins the enum names that travel into data attributes, CSS
// selectors, and locale keys (dockkit.module.css:638, locales.ts:41), so a
// rename cannot silently break the embedder's selector or its copy lookup.
func TestValueNames(t *testing.T) {
	zones := map[DockZone]string{
		ZoneCenter: "center",
		ZoneTop:    "top",
		ZoneRight:  "right",
		ZoneBottom: "bottom",
		ZoneLeft:   "left",
	}
	for zone, want := range zones {
		if got := zone.String(); got != want {
			t.Fatalf("DockZone(%d).String() = %q, want %q", int(zone), got, want)
		}
	}
	if got := DockZone(99).String(); got != "unknown" {
		t.Fatalf("an unknown zone reads %q", got)
	}
	if got := AxisRow.String(); got != "row" {
		t.Fatalf("AxisRow = %q", got)
	}
	if got := AxisColumn.String(); got != "column" {
		t.Fatalf("AxisColumn = %q", got)
	}
	if got := DirectionBefore.String(); got != "before" {
		t.Fatalf("DirectionBefore = %q", got)
	}
	if got := DirectionAfter.String(); got != "after" {
		t.Fatalf("DirectionAfter = %q", got)
	}
	if got := ModePush.String(); got != "push" {
		t.Fatalf("ModePush = %q", got)
	}
	if got := ModeFullscreen.String(); got != "fullscreen" {
		t.Fatalf("ModeFullscreen = %q", got)
	}
	if got := HostDock.String(); got != "dock" {
		t.Fatalf("HostDock = %q", got)
	}
	if got := HostFloat.String(); got != "float" {
		t.Fatalf("HostFloat = %q", got)
	}
	phases := map[Phase]string{
		PhaseDockCollapsed: "dock-collapsed",
		PhaseDockExpanded:  "dock-expanded",
		PhaseFloating:      "floating",
	}
	for phase, want := range phases {
		if got := phase.String(); got != want {
			t.Fatalf("Phase(%d).String() = %q, want %q", int(phase), got, want)
		}
	}
	if got := Phase(99).String(); got != "unknown" {
		t.Fatalf("an unknown phase reads %q", got)
	}
	if len(DockZones) != 5 {
		t.Fatalf("DockZones = %v, want the five official regions", DockZones)
	}
	for i, want := range []DockZone{ZoneCenter, ZoneTop, ZoneRight, ZoneBottom, ZoneLeft} {
		if DockZones[i] != want {
			t.Fatalf("DockZones[%d] = %v, want %v in the official order", i, DockZones[i], want)
		}
	}
}

func TestValueSizesAndNames(t *testing.T) {
	rect := FloatRect{X: 10, Y: 20, Width: 30, Height: 40}
	if !rect.Size().SameSize(Size{Width: 30, Height: 40}) {
		t.Fatalf("FloatRect.Size = %+v", rect.Size())
	}
	if rect.Size().SameSize(Size{Width: 30, Height: 41}) {
		t.Fatal("different sizes must not compare equal")
	}
	x, y := Rect{X: 10, Y: 20, Width: 30, Height: 40}.Center()
	if x != 25 || y != 40 {
		t.Fatalf("Center = (%v, %v), want (25, 40)", x, y)
	}
	if got := FloatRectOf(Rect{X: 1, Y: 2, Width: 3, Height: 4}); !got.Equal(FloatRect{X: 1, Y: 2, Width: 3, Height: 4}) {
		t.Fatalf("FloatRectOf = %+v", got)
	}
}
