//go:build !windows || (!amd64 && !arm64)

package mygo

import "github.com/egoist/mygo/internal/platform"

func moveNativeWebView(platform.WebView, platform.Surface) error {
	return platform.ErrUnsupported
}
