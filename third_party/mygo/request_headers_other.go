//go:build !windows || (!amd64 && !arm64)

package mygo

import "github.com/egoist/mygo/internal/platform"

func requestHeadersPage(page platform.Page) (platform.RequestHeadersPage, bool) {
	p, ok := page.(platform.RequestHeadersPage)
	return p, ok
}
