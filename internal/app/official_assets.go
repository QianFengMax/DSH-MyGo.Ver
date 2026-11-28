package app

import (
	bundledassets "dsh-mygo/assets"
	"dsh-mygo/internal/ui/artwork"
	"github.com/egoist/mygo/ui"
)

var officialArtwork = bundledassets.Files()

func officialIcon(name string) *ui.SVG { return artwork.Icon(name) }

func mustReadArtwork(name string) []byte {
	data, err := officialArtwork.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}
