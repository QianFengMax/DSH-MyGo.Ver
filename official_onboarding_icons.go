package main

import "github.com/egoist/mygo/ui"

// The file-type glyphs a selected purpose card shows in place of its category
// icon (OnboardingPurposeStep.tsx lines 53-56): ui-primitives' FileTypeIcon for
// the office documents and its CodeFileIcon for the development languages. The
// release draws both at 28px; the artwork itself is the official vector path set,
// written to assets/onboarding as standalone SVG documents by
// .research/tmp/extract-onboarding-icons.ps1.
const (
	// onboardingFileIconSize is FileTypeIcon size={28} at OnboardingPurposeStep.tsx
	// line 55, which the 40px card row centers (DesktopOnboarding.module.css line
	// 212 leaves 40px of height and 12px of gap before the card's title).
	onboardingFileIconSize = 28
	// onboardingFileIconGapMax and onboardingFileIconGapRatio are .fileIcons'
	// gap: clamp(2px, 0.56vw, 8px) (line 216), pinned to 3px under 1100px of window
	// width (line 299).
	onboardingFileIconGapMin    = 2
	onboardingFileIconGapMax    = 8
	onboardingFileIconGapRatio  = 0.0056
	onboardingFileIconGapNarrow = 3
)

// The five kinds each card's row draws, in the official order.
var (
	onboardingOfficeFileIcons      = [...]string{"word", "ppt", "excel", "pdf", "image"}
	onboardingDevelopmentFileIcons = [...]string{"typescript", "javascript", "sql", "python", "cpp"}
)

// onboardingFileIconKinds picks the row for a purpose card's value.
func onboardingFileIconKinds(value string) []string {
	if value == "development" {
		return onboardingDevelopmentFileIcons[:]
	}
	return onboardingOfficeFileIcons[:]
}

// onboardingFileIconsGap is .fileIcons gap: clamp(2px, 0.56vw, 8px) (line 216),
// 3px on a narrow window (line 299).
func onboardingFileIconsGap(width float32) float32 {
	if width <= 1100 {
		return onboardingFileIconGapNarrow
	}
	return clampFloat(onboardingFileIconGapMin, width*onboardingFileIconGapRatio, onboardingFileIconGapMax)
}

// onboardingFileTypeIcon is one FileTypeIcon glyph: the release's 28px vector
// artwork, drawn in its own colours.
func onboardingFileTypeIcon(kind string) *ui.SVG { return onboardingSVG("filetype-" + kind) }

// onboardingCodeFileIcon is one CodeFileIcon glyph: the same 28px box, whose
// artwork carries its own 20x20 viewBox and rounded plate.
func onboardingCodeFileIcon(kind string) *ui.SVG { return onboardingSVG("codefile-" + kind) }

// onboardingFileIcon resolves a kind of either row: the five code types come from
// CodeFileIcon and the rest from FileTypeIcon, as OnboardingPurposeStep.tsx mixes
// both components under one FileTypeIcon call.
func onboardingFileIcon(kind string) *ui.SVG {
	switch kind {
	case "typescript", "javascript", "sql", "python", "cpp":
		return onboardingCodeFileIcon(kind)
	}
	return onboardingFileTypeIcon(kind)
}

// onboardingFileIconRow draws the selected card's five glyphs: a row as tall as
// the card's icon row, spaced by .fileIcons' gap, each glyph flex: none at 28px
// (lines 216-217). When the surface paints frames, the glyphs enter as
// .iconsEntering > svg does: 200ms ease-in-out from 0.8 scale and zero opacity,
// staggered 30/50/62/70ms (DesktopOnboarding.module.css lines 217-227).
func (a *desktop) onboardingFileIconRow(c *ui.Context, width float32, value string) {
	animate := a.onboardingMotionEnabled()
	ui.Row(c).Height(40).AlignItems(ui.Center).Gap(onboardingFileIconsGap(width)).Children(func() {
		for index, kind := range onboardingFileIconKinds(value) {
			icon := ui.Image(c, onboardingFileIcon(kind)).Size(onboardingFileIconSize, onboardingFileIconSize).
				Fit(ui.Contain).Shrink(0)
			if !animate {
				continue
			}
			key := value + "-" + kind
			progress := float32(1)
			if !a.onboardingIconsStarted[key] {
				// The first frame registers the glyph at the animation's start.
				a.onboardingIconsStarted[key] = true
				progress = icon.AnimateTo("enter", 0, onboardingIconEnter)
			} else {
				entry := onboardingIconEnter
				entry.Delay = onboardingIconDelay(index)
				progress = icon.AnimateTo("enter", 1, entry)
			}
			icon.Opacity(progress).Scale(0.8+0.2*progress, 0.8+0.2*progress)
		}
	})
}
