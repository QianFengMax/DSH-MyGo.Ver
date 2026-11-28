package app

import (
	"dsh-mygo/internal/ui/artwork"
	"github.com/egoist/mygo/ui"
)

const onboardingBrandFamily = artwork.OnboardingBrandFamily

func onboardingImage(name string) ui.ImageSource { return artwork.OnboardingImage(name) }
func onboardingSVG(name string) *ui.SVG          { return artwork.OnboardingSVG(name) }
func registerOnboardingBrandFont()               { artwork.RegisterOnboardingBrandFont() }
