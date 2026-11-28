package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The composer selector chip and floating menu surfaces must follow the
// official theme tokens in both themes; hardcoding the dark values is what
// painted black blocks in the light theme.
func TestSurfaceSelectorFollowsOfficialTokens(t *testing.T) {
	if got := surfaceSelector(false); got != ui.Hex("#f5f6f7") {
		t.Fatalf("light selector = %v, want #f5f6f7 (--dsw-static-neutral-bluish-60)", got)
	}
	if got := surfaceSelector(true); got != ui.Hex("#353638") {
		t.Fatalf("dark selector = %v, want #353638 (--dsw-static-neutral-bluish-800)", got)
	}
	if got := surfaceSelectorHover(false); got != ui.Hex("#f1f3f5") {
		t.Fatalf("light selector hover = %v, want #f1f3f5 (bluish-75)", got)
	}
	if got := surfaceSelectorHover(true); got != ui.Hex("#353638") {
		t.Fatalf("dark selector hover = %v, want #353638 (bluish-800)", got)
	}
}

func TestSurfaceMenuFollowsOfficialTokens(t *testing.T) {
	if got := surfaceMenu(false); got != ui.RGBA(248, 249, 250, 0.94) {
		t.Fatalf("light menu surface = %v, want rgba(248,249,250,.94)", got)
	}
	if got := surfaceMenu(true); got != ui.RGBA(48, 49, 54, 0.94) {
		t.Fatalf("dark menu surface = %v, want rgba(48,49,54,.94)", got)
	}
}
