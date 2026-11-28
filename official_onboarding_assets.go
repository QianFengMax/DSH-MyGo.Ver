package main

import (
	"embed"
	"fmt"
	"sync"

	"github.com/egoist/mygo/ui"
)

// First-run artwork from the official onboarding package
// (packages/client/ui-settings-account/src/client/assets): both localized sets of
// the welcome and recharge illustrations exactly as the release ships them (WebP;
// the "-zh" pair is Chinese, the unsuffixed pair English), the step glyphs and the
// purpose cards' file-type glyphs as SVG, and the brand typeface (Montserrat)
// whose SIL Open Font License ships beside it in Montserrat-OFL.txt.
//
// The illustrations are 3x the CSS size (the welcome art draws 1331px wide, its
// source is 3993px). Decoding caps the long side at 2x, which stays sharp at any
// desktop scale while holding half the pixels of the 3x source.
//
//go:embed assets/onboarding/*.webp assets/onboarding/*.svg assets/onboarding/*.ttf assets/onboarding/*.txt
var onboardingArtwork embed.FS

const (
	onboardingArtworkDir  = "assets/onboarding"
	onboardingBrandFamily = "Montserrat"
)

var (
	onboardingImageSources = map[string]ui.ImageSource{}
	onboardingSVGs         = map[string]*ui.SVG{}
	onboardingBrandFont    sync.Once
)

// onboardingImageMaxSide bounds each picture's decoded long side; the recharge
// art draws 594px wide, so its 2x decode is 1190px.
var onboardingImageMaxSide = map[string]int{
	"onboarding-welcome-zh":       2662,
	"onboarding-welcome-zh-dark":  2662,
	"onboarding-welcome":          2662,
	"onboarding-welcome-dark":     2662,
	"onboarding-recharge-zh":      1190,
	"onboarding-recharge-zh-dark": 1190,
	"onboarding-recharge":         1190,
	"onboarding-recharge-dark":    1190,
}

// onboardingImage decodes one illustration on first use: a run that stays on the
// welcome step never decodes the recharge picture, and the other way round.
func onboardingImage(name string) ui.ImageSource {
	if source := onboardingImageSources[name]; source != nil {
		return source
	}
	data, err := onboardingArtwork.ReadFile(onboardingArtworkDir + "/" + name + ".webp")
	if err != nil {
		panic(err)
	}
	maxSide := onboardingImageMaxSide[name]
	var source ui.ImageSource
	if maxSide > 0 {
		source, err = ui.DecodeBitmapScaled(data, maxSide)
	} else {
		source, err = ui.DecodeImage(data)
	}
	if err != nil {
		panic(fmt.Errorf("decode onboarding %s: %w", name, err))
	}
	onboardingImageSources[name] = source
	return source
}

// onboardingSVG parses one step glyph on first use.
func onboardingSVG(name string) *ui.SVG {
	if glyph := onboardingSVGs[name]; glyph != nil {
		return glyph
	}
	data, err := onboardingArtwork.ReadFile(onboardingArtworkDir + "/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	glyph, err := ui.ParseSVG(data)
	if err != nil {
		panic(fmt.Errorf("parse onboarding %s: %w", name, err))
	}
	onboardingSVGs[name] = glyph
	return glyph
}

// registerOnboardingBrandFont adds the three Montserrat faces the official
// frontend loads through brand-font.css, so the product name in the titles draws
// in the brand typeface instead of the text family. A face the platform refuses
// leaves text on the theme's family, as the official font stack's fallbacks do.
func registerOnboardingBrandFont() {
	onboardingBrandFont.Do(func() {
		for _, name := range []string{"montserrat-light", "montserrat-regular", "montserrat-medium"} {
			data, err := onboardingArtwork.ReadFile(onboardingArtworkDir + "/" + name + ".ttf")
			if err != nil {
				panic(err)
			}
			if err := ui.RegisterFont(data, onboardingBrandFamily); err != nil {
				return
			}
		}
	})
}
