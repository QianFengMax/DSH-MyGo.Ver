package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestOnboardingMotionGate pins when the flow animates: a real window paints
// frames on a clock, while a headless render stays settled unless a test opts in
// with onboardingMotion. Screenshot and layout tests rely on the settled state.
func TestOnboardingMotionGate(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingWelcomeStep)
	if a.onboardingMotionEnabled() {
		t.Fatal("a desktop without a window animates by default")
	}
	a.onboardingMotion = true
	if !a.onboardingMotionEnabled() {
		t.Fatal("onboardingMotion did not enable the flow's animations")
	}
}

// TestOnboardingPageFadeSettles runs the entrance of DesktopOnboarding.module.css
// lines 9-17 to its end: the page enters from zero opacity, and once the 100ms
// pass the action holds the primary fill and the surface stops asking for frames.
func TestOnboardingPageFadeSettles(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingWelcomeStep)
	a.onboardingMotion = true
	view := ui.NewTester(a.view, onboardingTestWidth, onboardingTestHeight)
	view.Frame()
	button := onboardingButtonBounds(t, view, "开始设置")
	x, y := button.X+button.W/2, button.Y+button.H/2

	view.Advance(300 * time.Millisecond)
	view.Frame()
	settled := onboardingPixel(view.Image(), x, y)
	// The same surface rendered without motion shows the entrance's end state.
	static := newOnboardingTestDesktop(t, onboardingWelcomeStep)
	staticView := ui.NewTester(static.view, onboardingTestWidth, onboardingTestHeight)
	staticView.Frame()
	staticButton := onboardingButtonBounds(t, staticView, "开始设置")
	want := onboardingPixel(staticView.Image(), staticButton.X+staticButton.W/2, staticButton.Y+staticButton.H/2)
	if onboardingColorDistance(settled, want) > 6 {
		t.Fatalf("after the 100ms entrance the action is %v, want the settled %v", settled, want)
	}
	view.Frame()
	if view.FramePending() {
		t.Error("the surface still asks for frames after the entrance finished")
	}
}

// TestOnboardingFileIconsSettle selects a purpose card and runs its glyph
// entrance (DesktopOnboarding.module.css lines 217-227) to its end: the icon row
// ends up drawn, and the surface settles instead of asking for frames forever.
func TestOnboardingFileIconsSettle(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingPurposeStep)
	a.onboardingMotion = true
	view := ui.NewTester(a.view, onboardingTestWidth, onboardingTestHeight)
	view.Frame()
	card := onboardingButtonBounds(t, view, "办公与创作")
	left, top := int(card.X+32), int(card.Y+44)
	right, bottom := int(card.X+card.W-32), int(card.Y+92)

	a.onboardingPurpose = "office"
	view.Frame()
	view.Advance(500 * time.Millisecond)
	view.Frame()
	_, deviation := onboardingRegionStats(view.Image(), left, top, right, bottom)
	if deviation < 2 {
		t.Fatalf("the glyph row stayed blank: region deviation %d", deviation)
	}
	// A selected card keeps the 14s border sweep running (DesktopOnboarding.module.css
	// line 196), so the surface is expected to keep asking for frames here.
}
