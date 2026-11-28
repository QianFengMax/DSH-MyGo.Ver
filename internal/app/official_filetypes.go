package app

import (
	"dsh-mygo/internal/ui/artwork"
	"github.com/egoist/mygo/ui"
)

func fileTypeIcon(c *ui.Context, name string, size float32) ui.Element {
	return artwork.FileTypeIcon(c, name, size)
}
func fileTypeImage(c *ui.Context, kind string, size float32) ui.Element {
	return artwork.FileTypeImage(c, kind, size)
}
func classifyFileType(name string) string { return artwork.ClassifyFileType(name) }
