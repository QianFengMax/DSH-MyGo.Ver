//go:build !js

package mygo

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/ui"
)

func requestWithHeaders(fw *fake.Window, raw string, incoming http.Header) http.Header {
	return onMainValue(func() http.Header { return fw.RequestHeaders(raw, incoming) })
}

func TestRequestHeadersExactOriginAndRedirectPolicy(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{})
	input := map[string]string{"X-Deployment": "deployment-a", "X-Client-ID": "desktop"}
	if err := SetRequestHeadersForOrigin(w.Page(), "https://EXAMPLE.com:443/", input); err != nil {
		t.Fatal(err)
	}
	input["X-Deployment"] = "caller-changed"
	incoming := http.Header{"X-Deployment": {"stale", "duplicate"}, "Accept": {"application/json"}}
	got := requestWithHeaders(fw, "https://example.com/api?q=1", incoming)
	if got.Get("X-Deployment") != "deployment-a" || got.Get("X-Client-ID") != "desktop" || len(got.Values("X-Deployment")) != 1 || got.Get("Accept") != "application/json" {
		t.Fatal("the exact origin did not receive an isolated replacement of its managed headers")
	}
	for _, target := range []string{
		"https://sub.example.com/", "https://example.com.evil.test/", "https://example.com:444/",
		"http://example.com/", "https://other.test/", "https://example.com@other.test/", "data:,", "invalid",
	} {
		// Simulate headers inherited by a redirect, not a request starting empty.
		redirected := requestWithHeaders(fw, target, got)
		if redirected.Get("X-Deployment") != "" || redirected.Get("X-Client-ID") != "" || redirected.Get("Accept") != "application/json" {
			t.Errorf("managed headers escaped to an unmatched target %q", target)
		}
	}
	if incoming.Values("X-Deployment")[0] != "stale" {
		t.Fatal("a request changed the caller's incoming header map")
	}
	if err := SetRequestHeadersForOrigin(w.Page(), "https://other.test", map[string]string{"X-Deployment": "deployment-b"}); err != nil {
		t.Fatal(err)
	}
	other := requestWithHeaders(fw, "https://other.test/redirected", got)
	if other.Get("X-Deployment") != "deployment-b" || other.Get("X-Client-ID") != "" {
		t.Fatal("a redirect carried another origin's managed values")
	}
}

func TestRequestHeadersReplaceClearAndPageIsolation(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{})
	other, otherFW := testWindow(t, WindowOptions{})
	if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com", map[string]string{"X-Old": "old"}); err != nil {
		t.Fatal(err)
	}
	before := requestWithHeaders(fw, "https://example.com/", nil)
	if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com", map[string]string{"X-New": "new"}); err != nil {
		t.Fatal(err)
	}
	got := requestWithHeaders(fw, "https://example.com/", before)
	if got.Get("X-Old") != "" || got.Get("X-New") != "new" {
		t.Fatal("replacement left an old field or omitted the new value")
	}
	if got := requestWithHeaders(otherFW, "https://example.com/", nil); len(got) != 0 {
		t.Fatal("another page inherited this page's policy")
	}
	if err := SetRequestHeadersForOrigin(other.Page(), "https://example.com", map[string]string{"X-New": "other"}); err != nil {
		t.Fatal(err)
	}
	for _, empty := range []map[string]string{nil, {}} {
		if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com/", empty); err != nil {
			t.Fatal(err)
		}
		cleared := requestWithHeaders(fw, "https://example.com/", got)
		if cleared.Get("X-New") != "" || cleared.Get("X-Old") != "" {
			t.Fatal("clearing allowed an in-flight value back onto the wire")
		}
	}
	w.Destroy()
	if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com", nil); !errors.Is(err, errDestroyed) {
		t.Fatalf("destroyed page returned %v", err)
	}
	if kept := onMainValue(func() bool { return w.requestHeaderPolicy != nil }); kept {
		t.Fatal("destroyed page retained its managed policy")
	}
	if got := requestWithHeaders(otherFW, "https://example.com/", nil); got.Get("X-New") != "other" {
		t.Fatal("destroying a page changed another page's policy")
	}
}

func TestRequestHeadersWebViewBeforeLoadAndDestroy(t *testing.T) {
	w, _, s := contentWindow(t, func(c *ui.Context) {})
	v, err := w.NewWebView(WebViewOptions{})
	if err != nil {
		t.Fatal(err)
	}
	fv := s.WebViews()[0]
	var mainErr error
	onMain(func() {
		mainErr = SetRequestHeadersForOrigin(v.Page(), "http://127.0.0.1:9876", map[string]string{"X-Client": "desktop"})
	})
	if mainErr != nil {
		t.Fatal(mainErr)
	}
	v.Page().LoadURL("http://127.0.0.1:9876/")
	if got := requestWithHeaders(fv.Window, "http://127.0.0.1:9876/resource", nil); got.Get("X-Client") != "desktop" {
		t.Fatal("a web view's first request lacked its configured policy")
	}
	pw := v.w
	var policy *requestHeaderPolicy
	onMain(func() { policy = pw.requestHeaderPolicy })
	v.Destroy()
	if got := requestWithHeaders(fv.Window, "http://127.0.0.1:9876/", nil); len(got) != 0 {
		t.Fatal("a destroyed web view still injected headers")
	}
	onMain(func() {
		if policy == nil || !policy.closed || len(policy.origins) != 0 || len(policy.names) != 0 {
			t.Error("destroy did not release managed names and values")
		}
		if pw.requestHeaderPolicy != nil {
			t.Error("destroyed web view retained its policy")
		}
	})
}

// A backend implementing only platform.Window must fail explicitly rather
// than silently ignore the opt-in API. Embedding the interface hides fake's
// optional capability without replacing any policy under test.
type pageWithoutRequestHeaders struct{ platform.Window }

func TestRequestHeadersUnsupported(t *testing.T) {
	w, _ := testWindow(t, WindowOptions{})
	onMain(func() { w.native = &pageWithoutRequestHeaders{w.native} })
	if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com", nil); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("backend without the capability returned %v", err)
	}
}

func TestRequestHeadersConcurrentCallers(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com", map[string]string{"X-Client": "desktop"}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := requestWithHeaders(fw, "https://example.com/", nil); got.Get("X-Client") != "desktop" {
		t.Fatal("goroutine callers did not install a complete policy")
	}
}

func TestRequestHeadersWireValidation(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{})
	badOrigins := []string{
		"", "example.com", "https:example.com", "https://", "https://user:password@example.com", "https://example.com/path",
		"https://example.com?", "https://example.com#", "https://example.com/?x=1", "https://*.example.com", "https://example.com" + string(rune(92)) + "evil",
		"https://example.com\r\nX-Leak: x", "https://example.com:0", "https://example.com:65536", "https://example.com:",
		"https://example.com:abc", "https://-example.com", "https://example..com", "https://example.com.", "https://é.test",
		"https://[example.com]", "https://[127.0.0.1]", "https://[::1%25zone]", "http://example.com", "http://localhost.evil.test",
		"http://127.0.0.1.evil.test", "http://0.0.0.0", "http://192.168.1.1", "http://127.1", "http://2130706433", "file://localhost/", "mygo://localhost/",
	}
	for _, origin := range badOrigins {
		if err := SetRequestHeadersForOrigin(w.Page(), origin, map[string]string{"X-Test": "secret-value"}); err == nil || strings.Contains(err.Error(), "secret-value") {
			t.Errorf("origin was accepted or its value disclosed: %q", origin)
		}
	}
	for _, fields := range []map[string]string{
		{"": "x"}, {"X Bad": "x"}, {"X:Bad": "x"}, {"X-\r\nBad": "x"}, {"X-Ü": "x"},
		{"X-Test": "secret-value\r\nInjected: yes"}, {"X-Test": "secret-value\x00"}, {"X-Test": "secret-value\t"}, {"X-Test": "é"},
		{"Host": "other.test"}, {"Content-Length": "20"}, {"Connection": "close"}, {"Transfer-Encoding": "chunked"},
		{"Origin": "https://other.test"}, {"Referer": "https://other.test"}, {"Cookie": "invalid-cookie"}, {"Sec-Fetch-Site": "same-origin"},
		{"Proxy-Authorization": "secret-value"}, {"X-Test": "one", "x-test": "two"},
	} {
		if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com", fields); err == nil || strings.Contains(err.Error(), "secret-value") {
			t.Error("invalid fields were accepted or their value disclosed")
		}
	}
	if got := requestWithHeaders(fw, "https://example.com/", nil); len(got) != 0 {
		t.Fatal("rejected input changed the installed policy")
	}
}

func TestRequestHeadersManagedCookies(t *testing.T) {
	w, fw := testWindow(t, WindowOptions{})
	if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com", map[string]string{"Cookie": "session=deployment; Client=desktop", "X-Client": "desktop"}); err != nil {
		t.Fatal(err)
	}
	incoming := http.Header{"Cookie": {"session=browser; Session=case-sensitive; user=kept"}}
	got := requestWithHeaders(fw, "https://example.com/start", incoming)
	if got.Get("Cookie") != "session=deployment; Session=case-sensitive; user=kept; Client=desktop" {
		t.Fatal("deployment cookies did not merge by case-sensitive name")
	}
	cross := requestWithHeaders(fw, "https://other.test/redirect-target", got)
	if cross.Get("Cookie") != "" || cross.Get("X-Client") != "" {
		t.Fatal("cross-origin redirect carried a managed deployment cookie")
	}
	if err := SetRequestHeadersForOrigin(w.Page(), "https://example.com", nil); err != nil {
		t.Fatal(err)
	}
	if cleared := requestWithHeaders(fw, "https://example.com/after-clear", got); cleared.Get("Cookie") != "" {
		t.Fatal("clearing left a managed deployment cookie on an in-flight request")
	}
}

func TestRequestHeadersAllowedOrigins(t *testing.T) {
	for _, tc := range []struct{ origin, request string }{
		{"HTTPS://EXAMPLE.COM:443/", "https://example.com/resource"},
		{"http://localhost:80", "http://LOCALHOST/path"},
		{"http://127.0.0.1:9876", "http://127.0.0.1:9876/path"},
		{"http://127.4.5.6", "http://127.4.5.6/path"},
		{"http://[::1]:9876", "http://[0:0:0:0:0:0:0:1]:9876/path"},
		{"https://xn--xample-9ua.test", "https://xn--xample-9ua.test/path"},
	} {
		w, fw := testWindow(t, WindowOptions{})
		if err := SetRequestHeadersForOrigin(w.Page(), tc.origin, map[string]string{"X-Client": "desktop", "X-Empty": ""}); err != nil {
			t.Errorf("valid origin %q: %v", tc.origin, err)
			continue
		}
		if got := requestWithHeaders(fw, tc.request, nil); got.Get("X-Client") != "desktop" {
			t.Errorf("normalized origin did not match %q", tc.request)
		}
	}
}
