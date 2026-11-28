//go:build windows && (amd64 || arm64)

package windows

import (
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

// ICoreWebView2HttpRequestHeaders vtable indices from WebView2.h.
const (
	headersGetHeader = 3
	headersContains  = 5
	headersSetHeader = 6
)

// RequestHeadersForPage opts a Windows page into request interception. The
// adapter keeps the opt-in method off window, whose exported methods an app
// using reflective IPC would otherwise all retain.
func RequestHeadersForPage(page platform.Page) (platform.RequestHeadersPage, bool) {
	w, ok := page.(*window)
	if !ok {
		return nil, false
	}
	return requestHeadersPage{w}, true
}

type requestHeadersPage struct{ w *window }

func (p requestHeadersPage) SetRequestHeaderHandler(handler platform.RequestHeaderHandler, done func(error)) {
	w := p.w
	if handler == nil {
		w.requestHeaderHandler = nil
		done(nil)
		return
	}
	w.withWebViewOr(func() {
		if w.requestHeaderHandler == nil {
			// Older filters omit cross-origin iframes. Never accept a policy
			// while silently leaving those requests (and redirects) uncovered.
			wv22 := queryInterface(w.webview, &iidICoreWebView2_22)
			if wv22 == 0 {
				done(platform.ErrUnsupported)
				return
			}
			const contextAll = 0
			hr := comCall(wv22, wv22AddWebResourceRequestedFilterWithRequestSourceKinds,
				uintptr(unsafe.Pointer(u16("*"))), contextAll, requestSourceDocument)
			release(wv22)
			if failed(hr) {
				done(hresultError("installing the request header filter", hr))
				return
			}
		}
		w.requestHeaderHandler = handler
		managedRequestHeaders.apply, managedRequestHeaders.clear = applyWebViewHeaders, clearWebViewHeaders
		done(nil)
	}, done)
}

func clearWebViewHeaders(w *window) { w.requestHeaderHandler = nil }

// applyWebViewHeaders runs in the existing WebResourceRequested callback,
// before a request can reach the network or a custom-scheme handler. A header
// mutation error answers locally, never forwarding a partially stripped request.
func applyWebViewHeaders(w *window, args, req uintptr, uri string) bool {
	handler := w.requestHeaderHandler
	if handler == nil {
		return false
	}
	var headers uintptr
	if hr := comCall(req, reqGetHeaders, uintptr(unsafe.Pointer(&headers))); failed(hr) || headers == 0 {
		w.respond(args, 0, 403, nil, nil)
		return true
	}
	defer release(headers)
	var hasCookie int32
	if failed(comCall(headers, headersContains, uintptr(unsafe.Pointer(u16("Cookie"))), uintptr(unsafe.Pointer(&hasCookie)))) {
		w.respond(args, 0, 403, nil, nil)
		return true
	}
	var cookie uintptr
	if hasCookie != 0 && failed(comCall(headers, headersGetHeader, uintptr(unsafe.Pointer(u16("Cookie"))), uintptr(unsafe.Pointer(&cookie)))) {
		w.respond(args, 0, 403, nil, nil)
		return true
	}
	change := handler(uri, takeWstr(cookie))
	for _, name := range change.Remove {
		var present int32
		if failed(comCall(headers, headersContains, uintptr(unsafe.Pointer(u16(name))), uintptr(unsafe.Pointer(&present)))) {
			w.respond(args, 0, 403, nil, nil)
			return true
		}
		if present != 0 && failed(comCall(headers, headersRemoveHeader, uintptr(unsafe.Pointer(u16(name))))) {
			w.respond(args, 0, 403, nil, nil)
			return true
		}
	}
	for name, value := range change.Set {
		if failed(comCall(headers, headersSetHeader, uintptr(unsafe.Pointer(u16(name))), uintptr(unsafe.Pointer(u16(value))))) {
			w.respond(args, 0, 403, nil, nil)
			return true
		}
	}
	return false
}
