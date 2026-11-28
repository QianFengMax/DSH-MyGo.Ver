package main

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBrandBadgePixels(t *testing.T) {
	for _, tc := range []struct {
		name      string
		dark      bool
		badgeText color.RGBA
	}{
		{name: "dark", dark: true, badgeText: color.RGBA{R: 0x35, G: 0x36, B: 0x38, A: 0xff}},
		{name: "light", dark: false, badgeText: color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := ui.NewTester(func(c *ui.Context) {
				if tc.dark {
					c.SetTheme(ui.DarkTheme())
				} else {
					c.SetTheme(ui.LightTheme())
				}
				ui.Row(c).Children(func() { brandWordmarkDraw(c, 24).Label("brand") })
			}, 220, 40)
			view.Frame()
			bounds, ok := view.Find("brand")
			if !ok {
				t.Fatal("wordmark is missing")
			}
			pixels := view.Image()
			ink := 0
			// The badge occupies x=129..181 in the source viewBox. A blank
			// rounded rectangle has no pixels of the theme-specific badge text.
			for y := int(bounds.Y) + 5; y < int(bounds.Y)+20; y++ {
				for x := int(bounds.X) + 129; x < int(bounds.X)+182; x++ {
					if pixels.RGBAAt(x, y) == tc.badgeText {
						ink++
					}
				}
			}
			if ink == 0 {
				t.Fatalf("HARNESS badge text is missing in %s theme", tc.name)
			}
		})
	}
}
