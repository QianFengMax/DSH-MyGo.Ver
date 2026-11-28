package main

import "github.com/egoist/mygo/ui"

type welcomeColors struct {
	primary, secondary, tertiary                                  ui.Color
	primaryFill, primaryHover, primaryText                        ui.Color
	secondaryFill, secondaryHover, secondaryText, secondaryBorder ui.Color
}

func welcomeColorsFor(dark bool) welcomeColors {
	if dark {
		return welcomeColors{
			primary: ui.Hex("#f9fafb"), secondary: ui.Hex("#cfd3d6"), tertiary: ui.Hex("#adb2b8"),
			primaryFill: ui.Hex("#f9fafb"), primaryHover: ui.Hex("#ebeef2"), primaryText: ui.Hex("#353638"),
			secondaryFill: ui.Hex("#43454a"), secondaryHover: ui.Hex("#353638"), secondaryText: ui.Hex("#f9fafb"),
			secondaryBorder: ui.RGBA(255, 255, 255, 31.0/255.0),
		}
	}
	return welcomeColors{
		primary: ui.Hex("#0f1115"), secondary: ui.Hex("#61666b"), tertiary: ui.Hex("#81858c"),
		primaryFill: ui.Hex("#353638"), primaryHover: ui.Hex("#43454a"), primaryText: ui.Hex("#f9fafb"),
		secondaryFill: ui.Hex("#ffffff"), secondaryHover: ui.Hex("#f1f3f5"), secondaryText: ui.Hex("#0f1115"),
		secondaryBorder: ui.Hex("#0000001a"),
	}
}

func welcomePageTint(a *desktop, c *ui.Context) ui.Color {
	if c.Theme().Dark {
		if a.nativeTransparencyAtLaunch {
			alpha := float32(.5)
			if a.nativeOpacityAtLaunch > 0 && a.nativeOpacityAtLaunch < 100 {
				alpha *= float32(a.nativeOpacityAtLaunch) / 100
			}
			return ui.RGBA(24, 25, 28, alpha)
		}
		return ui.Hex("#18191c")
	}
	if a.nativeTransparencyAtLaunch {
		alpha := float32(.4)
		if a.nativeOpacityAtLaunch > 0 && a.nativeOpacityAtLaunch < 100 {
			alpha *= float32(a.nativeOpacityAtLaunch) / 100
		}
		return ui.RGBA(255, 255, 255, alpha)
	}
	return ui.Hex("#ffffff")
}
