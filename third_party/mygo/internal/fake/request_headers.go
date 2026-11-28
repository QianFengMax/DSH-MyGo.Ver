package fake

import (
	"errors"
	"net/http"

	"github.com/egoist/mygo/internal/platform"
)

func (w *Window) SetRequestHeaderHandler(handler platform.RequestHeaderHandler, done func(error)) {
	if handler == nil {
		w.requestHeaderHandler = nil
		done(nil)
		return
	}
	if w.IsClosed() {
		done(errors.New("fake: page closed"))
		return
	}
	w.requestHeaderHandler = handler
	done(nil)
}

// RequestHeaders applies the installed core policy to a copy of incoming
// headers, as a backend receiving a fresh request or redirect target would.
// Main thread only. It exercises policy, not WebView2 or a real network stack.
func (w *Window) RequestHeaders(rawURL string, incoming http.Header) http.Header {
	out := incoming.Clone()
	if out == nil {
		out = make(http.Header)
	}
	if handler := w.requestHeaderHandler; handler != nil && !w.IsClosed() {
		change := handler(rawURL, out.Get("Cookie"))
		for _, name := range change.Remove {
			out.Del(name)
		}
		for name, value := range change.Set {
			out.Set(name, value)
		}
	}
	return out
}
