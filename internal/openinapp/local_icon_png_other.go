//go:build !windows

package openinapp

import (
	"context"
	"io/fs"
)

func extractExecutableIcon(context.Context, string) (Icon, error) {
	return Icon{}, fs.ErrNotExist
}
