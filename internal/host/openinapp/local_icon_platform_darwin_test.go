//go:build darwin

package openinapp

import (
	"bytes"
	"context"
	"image/png"
	"testing"
)

// Runs the actual platform tools, not a substitute converter. Cross-compiling
// this test on Windows checks buildability only; execution requires macOS.
func TestLocalOpenerIconConvertsRealMacOSBundle(t *testing.T) {
	opener := NewLocalOpener()
	for _, id := range []string{"finder", "terminal"} {
		t.Run(id, func(t *testing.T) {
			icon, err := opener.Icon(context.Background(), id)
			if err != nil {
				t.Fatalf("default local %s icon: %v", id, err)
			}
			img, err := png.Decode(bytes.NewReader(icon.Bytes))
			if err != nil || icon.ContentType != "image/png" {
				t.Fatalf("%s PNG: type %q, error %v", id, icon.ContentType, err)
			}
			if img.Bounds().Dx() < 1 || img.Bounds().Dy() < 1 || img.Bounds().Dx() > 128 || img.Bounds().Dy() > 128 {
				t.Fatalf("%s bounds = %v", id, img.Bounds())
			}
		})
	}
}
