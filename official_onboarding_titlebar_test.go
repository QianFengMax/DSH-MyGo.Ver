package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestOnboardingTitlebarUsesShellCaption covers O1: the onboarding surface lays
// the shell's own 40px caption over its page (apps/desktop/src/windows-layout.ts:4)
// instead of drawing a second, shorter title bar, so all four steps and the main
// window share one caption.
func TestOnboardingTitlebarUsesShellCaption(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingWelcomeStep)
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	view.Frame()

	menu, ok := view.Find("应用")
	if !ok {
		t.Fatalf("onboarding has no application menu: %q", view.Texts())
	}
	if menu.Y < 0 || menu.Y+menu.H > 40 {
		t.Fatalf("onboarding caption menu at y %.1f..%.1f, want inside the shell's 40px strip", menu.Y, menu.Y+menu.H)
	}
	toggle, ok := view.Find("收起侧边栏")
	if !ok {
		t.Fatalf("onboarding caption is missing its sidebar toggle: %q", view.Texts())
	}
	if toggle.X != 12 || toggle.Y != 6 || toggle.W != 28 || toggle.H != 28 {
		t.Fatalf("onboarding caption toggle rect = %.1f,%.1f %.1fx%.1f, want the shell's 12,6 28x28", toggle.X, toggle.Y, toggle.W, toggle.H)
	}
}

// TestOnboardingStartPageTitleStripTakesThePageTint covers O2/S4: the start page
// uses the shell's 40px caption (windows-layout.ts:4) instead of its own 36px
// two-button strip (renderer/welcome.css:74-77), and the strip takes the page's
// tint the way the official transparent caption overlay does
// (welcome-window.ts:34-38, window-material.css:4-11), so no light-theme seam
// separates the caption from the page.
func TestOnboardingStartPageTitleStripTakesThePageTint(t *testing.T) {
	cases := []struct {
		name   string
		dark   bool
		chrome ui.Color
	}{
		{"light theme", false, ui.Hex("#f9fafb")}, // --dsw-specific-sidebar-fill, design-platform.css:320
		{"dark theme", true, ui.Hex("#1b1b1c")},   // design-platform.css:471
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			old := railChromeBackground
			railChromeBackground = tc.chrome
			t.Cleanup(func() { railChromeBackground = old })

			a := &desktop{stateDir: t.TempDir()}
			view := ui.NewTester(func(c *ui.Context) {
				if tc.dark {
					c.SetTheme(ui.DarkTheme())
				} else {
					c.SetTheme(ui.LightTheme())
				}
				a.welcomeView(c)
			}, 1448, 838)
			view.SetLocale("zh-CN")
			view.Frame()

			// The caption owns the application menu inside its 40 pixels.
			menu, ok := view.Find("应用")
			if !ok {
				t.Fatalf("start page has no application menu: %q", view.Texts())
			}
			if menu.Y < 0 || menu.Y+menu.H > 40 {
				t.Fatalf("caption menu at y %.1f..%.1f, want inside the 40px strip", menu.Y, menu.Y+menu.H)
			}
			toggle, ok := view.Find("收起侧边栏")
			if !ok {
				t.Fatalf("caption is missing its sidebar toggle: %q", view.Texts())
			}
			if toggle.X != 12 || toggle.Y != 6 || toggle.W != 28 || toggle.H != 28 {
				t.Fatalf("caption toggle rect = %.1f,%.1f %.1fx%.1f, want the shell's 12,6 28x28", toggle.X, toggle.Y, toggle.W, toggle.H)
			}
			// The page no longer draws its own window controls: the native
			// overlay keeps identical controls on both windows (main.ts:271-276).
			for _, gone := range []string{"最小化", "关闭"} {
				if _, ok := view.Find(gone); ok {
					t.Fatalf("start page still draws its own window control %q", gone)
				}
			}

			// No seam: the strip fill is the page tint, not the sidebar fill.
			image := view.Image()
			tintColor := ui.Hex("#ffffff")
			if tc.dark {
				tintColor = ui.Hex("#18191c")
			}
			tint := onboardingRGBA(tintColor)
			strip := onboardingPixel(image, 700, 20)
			if !onboardingNear(strip, tint, 1) {
				t.Fatalf("caption fill = %v, want the start page tint %v (no seam)", strip, tint)
			}
			page := onboardingPixel(image, 700, 100)
			if !onboardingNear(page, tint, 1) {
				t.Fatalf("page fill below the caption = %v, want the same tint %v", page, tint)
			}
			if onboardingNear(strip, onboardingRGBA(tc.chrome), 1) {
				t.Fatalf("caption kept the sidebar fill %v instead of the page tint", onboardingRGBA(tc.chrome))
			}
			colors := welcomeColorsFor(tc.dark)
			if tc.dark {
				if !onboardingNear(onboardingRGBA(colors.primary), onboardingRGBA(ui.Hex("#f9fafb")), 0) || !onboardingNear(onboardingRGBA(colors.primaryFill), onboardingRGBA(ui.Hex("#f9fafb")), 0) {
					t.Fatalf("dark welcome palette primary/fill = %v/%v", onboardingRGBA(colors.primary), onboardingRGBA(colors.primaryFill))
				}
			} else if !onboardingNear(onboardingRGBA(colors.primary), onboardingRGBA(ui.Hex("#0f1115")), 0) || !onboardingNear(onboardingRGBA(colors.primaryFill), onboardingRGBA(ui.Hex("#353638")), 0) {
				t.Fatalf("light welcome palette primary/fill = %v/%v", onboardingRGBA(colors.primary), onboardingRGBA(colors.primaryFill))
			}
		})
	}
}
