package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func hostDisplayRelativeLuminance(color ui.Color) float64 {
	linear := func(value uint8) float64 {
		channel := float64(value) / 255
		if channel <= 0.04045 {
			return channel / 12.92
		}
		return math.Pow((channel+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(color.R) + 0.7152*linear(color.G) + 0.0722*linear(color.B)
}

func TestHostDisplayPalettesChangeTheActualNativeTheme(t *testing.T) {
	for _, entry := range hostDisplayPalettes {
		for _, dark := range []bool{false, true} {
			t.Run(entry.Name+map[bool]string{true: "-dark", false: "-light"}[dark], func(t *testing.T) {
				oldRail, oldChrome, oldRow := railBackground, railChromeBackground, activeRow
				oldSecondary, oldCaption, oldMark := labelSecondary, labelCaption, documentMark
				t.Cleanup(func() {
					railBackground, railChromeBackground, activeRow = oldRail, oldChrome, oldRow
					labelSecondary, labelCaption, documentMark = oldSecondary, oldCaption, oldMark
				})
				stateDir := t.TempDir()
				preferences := defaultHostDisplayPreferences()
				preferences.Palette = entry.Name
				if err := saveHostDisplayPreferences(stateDir, preferences); err != nil {
					t.Fatal(err)
				}
				app := &desktop{stateDir: stateDir}
				app.prepareHostDisplayWindow("windows")
				if dark {
					app.settings.theme = "dark"
				} else {
					app.settings.theme = "light"
				}
				var got ui.Theme
				view := ui.NewTester(func(c *ui.Context) {
					if dark {
						c.SetTheme(workbenchTheme)
					} else {
						c.SetTheme(ui.LightTheme())
					}
					app.applyHostDisplayPreferences(c)
					got = *c.Theme()
					ui.Box(c).Fill()
				}, 800, 500)
				want, err := hostDisplayColors(entry.Name, dark)
				if err != nil {
					t.Fatal(err)
				}
				if got.Background != ui.Hex(want.Canvas) || got.Surface != ui.Hex(want.Surface) || got.Text != ui.Hex(want.Text) || got.TextMuted != ui.Hex(want.Muted) || got.Accent != ui.Hex(want.Accent) {
					t.Fatalf("native theme did not adopt %s roles: %+v; palette=%+v", entry.Name, got, want)
				}
				if want.Border != "" && got.Border != ui.Hex(want.Border) {
					t.Fatalf("native border = %+v, want %s", got.Border, want.Border)
				}
				contrastText := hostDisplayContrastingText(want.Accent)
				accentLuminance, textLuminance := hostDisplayRelativeLuminance(got.Accent), hostDisplayRelativeLuminance(contrastText)
				if accentLuminance > textLuminance {
					accentLuminance, textLuminance = textLuminance, accentLuminance
				}
				contrast := (textLuminance + 0.05) / (accentLuminance + 0.05)
				if got.AccentText != contrastText || contrast < 4.5 {
					t.Fatalf("accent text contrast = %.2f (%+v on %+v), want >= 4.5", contrast, got.AccentText, got.Accent)
				}
				view.Frame()
			})
		}
	}
}
