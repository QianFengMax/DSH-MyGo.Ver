package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Official interactive-bg-hover is translucent in both sheets. An opaque
// Surface/Text mix erases whichever component surface is behind the row.
// This checks native pixels over two backings, not only copied constants.
func TestHostDisplayOfficialHoverPreservesItsBacking(t *testing.T) {
	for _, appearance := range []string{"light", "dark"} {
		t.Run(appearance, func(t *testing.T) {
			oldRail, oldChrome, oldRow := railBackground, railChromeBackground, activeRow
			oldSecondary, oldCaption, oldMark := labelSecondary, labelCaption, documentMark
			t.Cleanup(func() {
				railBackground, railChromeBackground, activeRow = oldRail, oldChrome, oldRow
				labelSecondary, labelCaption, documentMark = oldSecondary, oldCaption, oldMark
			})
			a := &desktop{}
			a.settings.theme = appearance
			var got ui.Theme
			view := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(workbenchTheme)
				a.applyClientPreferences(c)
				a.applyHostDisplayPreferences(c)
				got = *c.Theme()
				ui.Row(c).Fill().Children(func() {
					for _, backing := range []ui.Color{ui.Hex("#ffffff"), ui.Hex("#25364a")} {
						ui.Box(c).Size(100, 80).Background(backing).Children(func() {
							ui.Box(c).Fill().Background(c.Theme().SurfaceHover)
						})
					}
				})
			}, 200, 80)
			first := view.Image().RGBAAt(25, 25)
			second := view.Image().RGBAAt(125, 25)
			if first == second {
				t.Fatalf("hover erased both backings to %v; official row hover is an alpha overlay", first)
			}
			var hover, pressed, border ui.Color
			if appearance == "dark" {
				hover, pressed, border = ui.RGBA(255, 255, 255, .08), ui.RGBA(255, 255, 255, .14), ui.RGBA(255, 255, 255, .12)
			} else {
				hover, pressed, border = ui.RGBA(38, 49, 72, .06), ui.RGBA(38, 49, 72, .1), ui.RGBA(0, 0, 0, .1)
			}
			if got.SurfaceHover != hover || got.SurfacePressed != pressed || got.Border != border {
				t.Fatalf("pointer/border roles=%v/%v/%v; want %v/%v/%v from design-platform.css", got.SurfaceHover, got.SurfacePressed, got.Border, hover, pressed, border)
			}
		})
	}
}
