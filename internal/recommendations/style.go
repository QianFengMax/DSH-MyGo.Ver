package recommendations

import "github.com/egoist/mygo/ui"

// The card metrics below are the official stylesheets' numbers, in DIPs: the
// shared frame (ui-action-cards/src/client/Card.module.css), the creation body
// (ui-creation-recommendations/src/client/Card.module.css) and the plugin body
// (ui-plugin-recommendations/src/client/Card.module.css).
const (
	// CardMarginY is `.card { margin: 16px 0 }`.
	CardMarginY float32 = 16
	// CardBorderWidth is `.card`'s 0.5px hairline.
	CardBorderWidth float32 = 0.5
	// Radius scale, from ui-theme/src/styles/base.css:18-23.
	RadiusXS float32 = 4  // --dsw-radius-xs
	RadiusSM float32 = 8  // --dsw-radius-sm
	RadiusMD float32 = 12 // --dsw-radius-md
	RadiusLG float32 = 16 // --dsw-radius-lg
	// Button metrics, from ui-primitives Button.module.css: the small size is
	// a 28 DIP row with 10 DIP side padding, 8 DIP corners and 12/18 text.
	ButtonHeightSM   float32 = 28
	ButtonPaddingX   float32 = 10
	ButtonFontSize   float32 = 12
	ButtonLineHeight float32 = 18
	// ButtonGap is the 4 DIP gap between a button's icon and its text.
	ButtonGap float32 = 4
	// CardBodyPaddingX and CardBodyPaddingBottom are `.body { padding: 12px 20px 20px }`.
	CardBodyPaddingX      float32 = 20
	CardBodyPaddingTop    float32 = 12
	CardBodyPaddingBottom float32 = 20
	// TitleSize is the 16/24 medium title of `.title` in both bodies.
	TitleSize   float32 = 16
	TitleLine   float32 = 24
	TitleWeight         = 500
	// BodyTextSize and BodyTextLine are the 13 DIP, 1.7 line-height text of a
	// brief, a catalog description and the cost notice.
	BodyTextSize float32 = 13
	BodyTextLine float32 = 22
	// SmallTextSize and SmallTextLine are the 12 DIP, 1.6 line-height status,
	// caption and header text.
	SmallTextSize float32 = 12
	SmallTextLine float32 = 19
	// HeaderLine is the 12 DIP, 1.5 line-height of both headers.
	HeaderLine float32 = 18
	// ToggleMinHeight is the folded-text toggle's minimum row.
	ToggleMinHeight float32 = 24
	// StatusGap is `.status`'s 12 DIP top margin in the frame and creation body.
	StatusGap float32 = 12
	// IconSize is the 14 DIP size of both card glyphs.
	IconSize float32 = 14
)

// The plugin card's metrics (ui-plugin-recommendations/src/client/Card.module.css).
const (
	PluginHeaderPaddingY float32 = 10
	PluginHeaderGap      float32 = 12
	PluginBodyPadding            = 20
	// DetailsInset is `.details`'s 8 DIP padding, cancelled by its -8 DIP
	// margin, and its 8 DIP corners.
	DetailsInset  float32 = 8
	DetailsRadius float32 = 8
	// DetailsFocusWidth is `.details:focus-visible`'s inset 2 DIP ring.
	DetailsFocusWidth float32 = 2
	// DescriptionGap is `.description { margin: 8px 0 0 }`.
	DescriptionGap float32 = 8
	// PlaceholderWidthRatio is `.placeholder { width: 50% }`.
	PlaceholderWidthRatio float32 = 0.5
	// PlaceholderHeight is `.placeholder { height: 0.8em }` of the 13 DIP text.
	PlaceholderHeight float32 = 10.4
	// PluginStatusGap is `.status { margin: 16px 0 0; padding-top: 12px }`.
	PluginStatusGap        float32 = 16
	PluginStatusPaddingTop float32 = 12
	// PluginFooterGap is `.footer { margin-top: 16px; padding-top: 16px }`.
	PluginFooterGap        float32 = 16
	PluginFooterPaddingTop float32 = 16
	// ActionsGap is `.actions { gap: 8px }`.
	ActionsGap float32 = 8
	// FooterGap is `.footer { gap: 12px }`.
	FooterGap float32 = 12
)

// The creation card's metrics (ui-creation-recommendations/src/client/Card.module.css).
const (
	CreationHeaderPaddingTop float32 = 12
	// HeaderGapX and HeaderGapY are `.header { gap: 8px 12px }`.
	HeaderGapX float32 = 12
	HeaderGapY float32 = 8
	// HeadingGap is `.heading { gap: 4px }`.
	HeadingGap float32 = 4
	// InfoButtonWidth is `.infoButton { width: 28px; padding: 0 }`.
	InfoButtonWidth float32 = 28
	// InfoMargin and InfoPadding are `.info { margin: 12px 20px 0; padding: 12px }`.
	InfoMargin  float32 = 12
	InfoPadding float32 = 12
	// InfoLineGap is `.info p + p { margin-top: 4px }`.
	InfoLineGap float32 = 4
	// InfoWeight is `.info strong { font-weight: 500 }`.
	InfoWeight = 500
	// ContentGap is `.content { margin-top: 12px }`.
	ContentGap float32 = 12
	// ControlsGap is `.controls { gap: 12px; margin-top: 16px; padding-top: 16px }`.
	ControlsGap        float32 = 12
	ControlsTop        float32 = 16
	ControlsPaddingTop float32 = 16
	// LocationGap is `.locationRow { gap: 8px }`.
	LocationGap float32 = 8
	// LocationButtonGap is `.locationButton { gap: 8px }` at 13 DIP text.
	LocationButtonGap  float32 = 8
	LocationButtonSize float32 = 13
	// LocationMenuWidth is `.locationMenu { width: 264px }`.
	LocationMenuWidth float32 = 264
	// LocationOptionGap is `.locationOption { gap: 2px }`.
	LocationOptionGap float32 = 2
	// CustomGap is `.customLocation { gap: 6px }`.
	CustomGap float32 = 6
	// CustomMinHeight is `.customLocation textarea { min-height: 72px }`.
	CustomMinHeight float32 = 72
	// CustomPaddingX and CustomPaddingY are the textarea's `padding: 8px 10px`.
	CustomPaddingX float32 = 10
	CustomPaddingY float32 = 8
	// CreationFooterGap is `.footer { gap: 12px; margin-top: 12px }`.
	CreationFooterGap float32 = 12
	// PlacementGap is `.placement { gap: 12px; margin-top: 16px; padding-top: 12px }`.
	PlacementGap        float32 = 12
	PlacementTop        float32 = 16
	PlacementPaddingTop float32 = 12
)

// Palette is the resolved set of design tokens the two card stylesheets read.
// The shell builds it from its theme; DefaultPalette is the light one. Fields
// keep the stylesheets' `--dsw-alias-*` names.
type Palette struct {
	// BgLayer1 is `--dsw-alias-bg-layer-1`, the card's fill.
	BgLayer1 ui.Color
	// BgModulePlatform is `--dsw-alias-bg-module-platform`, the headers' and
	// the cost notice's fill.
	BgModulePlatform ui.Color
	// BgSkeleton is `--dsw-alias-bg-skeleton`, the loading placeholder.
	BgSkeleton ui.Color
	// LabelPrimary is `--dsw-alias-label-primary`, the title and phase text.
	LabelPrimary ui.Color
	// LabelSecondary is `--dsw-alias-label-secondary`, every other line.
	LabelSecondary ui.Color
	// LabelPrimaryForeground is `--dsw-alias-label-primary-foreground`, the
	// primary button's text.
	LabelPrimaryForeground ui.Color
	// BorderL1, BorderL2 and BorderL4 are the hairlines: section rules, the
	// card stroke and the textarea's stroke.
	BorderL1 ui.Color
	BorderL2 ui.Color
	BorderL4 ui.Color
	// InteractiveBgHover is `--dsw-alias-interactive-bg-hover`, the hover and
	// focus fill of the details target and the ghost buttons.
	InteractiveBgHover ui.Color
	// ButtonPrimaryFill and ButtonPrimaryHover are the primary button's face.
	ButtonPrimaryFill  ui.Color
	ButtonPrimaryHover ui.Color
	// FocusRing is `--dsw-focus-ring-color`.
	FocusRing ui.Color
}

// LightPalette resolves the tokens for the light appearance. Values cite
// ui-theme/src/styles/design-platform.css, as the shared primitives' palette
// does.
func LightPalette() Palette {
	return Palette{
		BgLayer1:               ui.Hex("#ffffff"),         // design-platform.css:181
		BgModulePlatform:       ui.Hex("#f5f6f7"),         // design-platform.css:189
		BgSkeleton:             ui.RGBA(0, 0, 0, 0.04),    // design-platform.css:192
		LabelPrimary:           ui.Hex("#0f1115"),         // design-platform.css:259
		LabelSecondary:         ui.Hex("#61666b"),         // design-platform.css:260
		LabelPrimaryForeground: ui.Hex("#ffffff"),         // design-platform.css:257
		BorderL1:               ui.RGBA(0, 0, 0, 0.04),    // design-platform.css:195
		BorderL2:               ui.RGBA(0, 0, 0, 0.1),     // design-platform.css:197
		BorderL4:               ui.RGBA(0, 0, 0, 0.16),    // design-platform.css:199
		InteractiveBgHover:     ui.RGBA(38, 49, 72, 0.06), // design-platform.css:242
		ButtonPrimaryFill:      ui.Hex("#0f1115"),         // design-platform.css:215
		ButtonPrimaryHover:     ui.Hex("#43454a"),         // design-platform.css:216
		FocusRing:              ui.Hex("#4176e6"),         // design-platform.css:277
	}
}

// DarkPalette resolves the tokens for the dark appearance
// (ui-theme/src/styles/design-platform.css:333-450).
func DarkPalette() Palette {
	return Palette{
		BgLayer1:               ui.Hex("#232324"),            // design-platform.css:333
		BgModulePlatform:       ui.Hex("#353638"),            // design-platform.css:341
		BgSkeleton:             ui.RGBA(255, 255, 255, 0.08), // design-platform.css:344
		LabelPrimary:           ui.Hex("#f9fafb"),            // design-platform.css:411
		LabelSecondary:         ui.Hex("#cfd3d6"),            // design-platform.css:412
		LabelPrimaryForeground: ui.Hex("#0f1115"),            // design-platform.css:409
		BorderL1:               ui.RGBA(255, 255, 255, 0.06), // design-platform.css:347
		BorderL2:               ui.RGBA(255, 255, 255, 0.12), // design-platform.css:349
		BorderL4:               ui.RGBA(255, 255, 255, 0.2),  // design-platform.css:351
		InteractiveBgHover:     ui.RGBA(255, 255, 255, 0.08), // design-platform.css:394
		ButtonPrimaryFill:      ui.Hex("#f9fafb"),            // design-platform.css:367
		ButtonPrimaryHover:     ui.Hex("#ebeef2"),            // design-platform.css:368
		FocusRing:              ui.Hex("#7aaaff"),            // design-platform.css:429
	}
}

// PaletteFor returns the dark palette or the light one.
func PaletteFor(dark bool) Palette {
	if dark {
		return DarkPalette()
	}
	return LightPalette()
}
