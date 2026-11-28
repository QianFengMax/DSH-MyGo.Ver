//go:build windows && (amd64 || arm64)

package mygo

import (
	"github.com/egoist/mygo/internal/platform"
	win "github.com/egoist/mygo/internal/windows"
)

func moveNativeWebView(view platform.WebView, dst platform.Surface) error {
	return win.MoveWebView(view, dst)
}
