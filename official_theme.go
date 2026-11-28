package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// Values are resolved from the official frontend source checked into
// .research/upstream/dsh-full (0.2.3-alpha.2): ui-theme/src/styles/{base,
// design-platform,gradient-shadow-text}.css and apps/desktop/src/main.ts. The
// 0.2.2 copy under .research/official-022 resolves every token used here to the
// same value (design-platform.css is byte-identical). The Windows sidebar uses
// the platform token, not the macOS material override.
const (
	railWidth    = 280
	readingWidth = 680
	bodySize     = 14
	metaSize     = 13
	smallRadius  = 8
)

// surfaceSelector is --dsw-specific-selector, the round composer "+" chip:
// neutral-bluish-60 in light and neutral-bluish-800 in dark
// (design-platform.css; ui-conversation InputBar.module.css `.add`).
func surfaceSelector(dark bool) ui.Color {
	if dark {
		return ui.Hex("#353638")
	}
	return ui.Hex("#f5f6f7")
}

// surfaceSelectorHover is --dsw-alias-interactive-bg-hover-solid, the chip's
// hover fill: neutral-bluish-75 light, neutral-bluish-800 dark.
func surfaceSelectorHover(dark bool) ui.Color {
	if dark {
		return ui.Hex("#353638")
	}
	return ui.Hex("#f1f3f5")
}

// surfaceMenu is --dsw-specific-menu, the floating menu/card fill used by the
// todo panel and goal rows: rgba(248,249,250,.94) light and
// rgba(48,49,54,.94) dark (design-platform.css).
func surfaceMenu(dark bool) ui.Color {
	if dark {
		return ui.RGBA(48, 49, 54, 0.94)
	}
	return ui.RGBA(248, 249, 250, 0.94)
}

// hostDisplayAliasRoles are the design-platform aliases the host shell needs
// but the fill palettes in host_display_preferences.go cannot carry: the
// official client ships one light and one dark sheet, so these roles are the
// same whichever of our palettes is active. Values are the body /
// body[data-ds-dark-theme] blocks of ui-theme/src/styles/design-platform.css in
// .research/upstream/dsh-full (0.2.3-alpha.2).
type hostDisplayAliasRoles struct {
	LabelSecondary ui.Color // --dsw-alias-label-secondary
	LabelCaption   ui.Color // --dsw-alias-label-caption
	Tooltip        ui.Color // --dsw-alias-tooltip-bg
	TooltipText    ui.Color // --dsw-alias-tooltip-label
	Danger         ui.Color // --dsw-alias-state-error-primary
	Warning        ui.Color // --dsw-alias-state-warn-primary
	Success        ui.Color // --dsw-alias-state-success-primary
	NavItemActive  ui.Color // --dsw-specific-sidebar-nav-item-active
}

func hostDisplayAliases(dark bool) hostDisplayAliasRoles {
	if dark {
		return hostDisplayAliasRoles{
			LabelSecondary: ui.Hex("#cfd3d6"), // neutral-bluish-300
			LabelCaption:   ui.Hex("#81858c"), // neutral-bluish-600
			Tooltip:        ui.Hex("#43454a"), // neutral-bluish-750
			TooltipText:    ui.Hex("#ffffff"), // neutral-bluish-00
			Danger:         ui.Hex("#f25a5a"), // red-400
			Warning:        ui.Hex("#f59e0b"), // amber-500
			Success:        ui.Hex("#22c55e"), // green-500
			NavItemActive:  ui.Hex("#43454a"), // neutral-bluish-750
		}
	}
	return hostDisplayAliasRoles{
		LabelSecondary: ui.Hex("#61666b"), // neutral-bluish-700
		LabelCaption:   ui.Hex("#adb2b8"), // neutral-bluish-400
		Tooltip:        ui.Hex("#2c2c2e"), // neutral-bluish-850
		TooltipText:    ui.Hex("#ffffff"), // neutral-bluish-00
		Danger:         ui.Hex("#ec1313"), // red-600
		Warning:        ui.Hex("#f59e0b"), // amber-500
		Success:        ui.Hex("#22c55e"), // green-500
		NavItemActive:  ui.Hex("#ebeef2"), // neutral-bluish-100
	}
}

var (
	// Official dark values: the sidebar --dsw-specific-sidebar-fill
	// (neutral-bluish-900 #1b1b1c) and the conversation surface
	// --dsw-alias-bg-base (neutral-bluish-950 #151517). The 0.2.2 baseline
	// renders exactly those two fills, 1.87M and 578k pixels of a 2172×1257
	// frame.
	railBackground       = ui.Hex("#1b1b1c")
	railChromeBackground = ui.Hex("#1b1b1c")
	activeRow            = ui.RGBA(255, 255, 255, 20.0/255.0)
	documentMark         = ui.Hex("#81858c")
	labelSecondary       = ui.Hex("#cfd3d6")
	labelCaption         = ui.Hex("#81858c")
	workbenchTheme       = func() *ui.Theme {
		t := *ui.DarkTheme()
		t.Background = ui.Hex("#151517")
		t.Surface = ui.Hex("#2c2c2e")
		t.SurfaceHover = ui.RGBA(255, 255, 255, 20.0/255.0)
		t.SurfacePressed = ui.RGBA(255, 255, 255, 36.0/255.0)
		t.Border = ui.RGBA(255, 255, 255, 31.0/255.0)
		t.Text = ui.Hex("#f9fafb")
		t.TextMuted = ui.Hex("#adb2b8")
		t.Accent = ui.Hex("#7aaaff")
		t.AccentHover = ui.Hex("#4176e6")
		t.AccentPressed = ui.Hex("#5686fe")
		t.AccentText = ui.Hex("#0f1115")
		t.InactiveAccent = t.Accent
		t.Focus = t.Accent
		t.Selection = t.Accent.Alpha(0.25)
		t.Success = ui.Hex("#22c55e")
		t.Warning = ui.Hex("#f59e0b")
		t.Danger = ui.Hex("#f25a5a")
		// Tips are dark in both official appearances: --dsw-alias-tooltip-bg
		// (neutral-bluish-750 #43454a in dark, 850 #2c2c2e in light) under
		// --dsw-alias-tooltip-label #ffffff, at Tooltip.module.css's 3px 7px
		// padding and --dsw-radius-sm 8px. Left unset they invert the theme,
		// which paints a near-white tip with near-black text on dark.
		t.Inverse = ui.Hex("#43454a")
		t.InverseText = ui.Hex("#ffffff")
		t.TooltipPaddingX = 7
		t.TooltipPaddingY = 3
		t.TooltipRadius = 8
		t.Radius = smallRadius
		t.FontSize = bodySize
		t.Font = "Segoe UI, Microsoft YaHei"
		t.ScrollbarWidth = 5
		return &t
	}()
	markdownTheme = markdown.Theme{
		FontSize: bodySize, Font: "Segoe UI, Microsoft YaHei", CodeFont: "Consolas", LineHeight: 24.0 / 14.0, BlockSpacing: 16.0 / 14.0,
		Text: ui.Hex("#f9fafb"), Muted: ui.Hex("#adb2b8"), Link: ui.Hex("#7aaaff"),
		Code: ui.Hex("#f9fafb"), CodeBackground: ui.Hex("#292929"),
		CodeBlockBackground: ui.Hex("#1b1b1c"), CodeBlockBorder: ui.RGBA(255, 255, 255, 15.0/255.0),
		CodeBlockRadius: 12, CodeBlockPadding: 0.85,
		Headings: [6]markdown.HeadingStyle{
			{Size: 1.5, Weight: 700, Top: 1.2, Bottom: 0.6},
			{Size: 1.29, Weight: 650, Top: 1.1, Bottom: 0.5},
			{Size: 1.14, Weight: 600, Top: 1, Bottom: 0.4},
		},
	}
)
