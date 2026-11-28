//go:build windows && (amd64 || arm64)

package mygo

import (
	"github.com/egoist/mygo/internal/platform"
	win "github.com/egoist/mygo/internal/windows"
)

func requestHeadersPage(page platform.Page) (platform.RequestHeadersPage, bool) {
	if p, ok := page.(platform.RequestHeadersPage); ok { // internal/fake
		return p, true
	}
	return win.RequestHeadersForPage(page)
}
