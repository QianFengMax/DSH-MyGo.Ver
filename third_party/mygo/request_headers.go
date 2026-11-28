package mygo

import (
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/internal/platform"
)

// SetRequestHeadersForOrigin replaces the headers MyGo adds to requests to
// origin, for this page alone. Call it after NewWebView with an empty URL and
// before LoadURL to cover the first load. It waits until interception is ready
// and is safe from any goroutine, including the main thread.
//
// An origin is https://host[:port], or http://localhost[:port] (also literal
// loopback IPs, for development). A final slash is accepted; paths, credentials,
// queries, fragments and wildcards are not. Hosts are ASCII (punycode for IDNs).
// Scheme, host and default ports are normalized; subdomains and other ports
// are separate origins. Only requests to the exact origin receive its values.
// Cross-origin requests and redirect targets have the page's managed field
// names removed before their own origin's headers are applied.
//
// A nil or empty map clears this origin and releases its values. Managed names
// remain reserved until the page is destroyed, so in-flight redirects cannot
// carry old values. Destroying the page releases all names and values. Changes
// affect future requests, not requests already sent or resources in the cache.
// The map is copied before returning; do not mutate it during this call.
//
// Names must be HTTP tokens and values printable ASCII. Transport, routing,
// and browser security fields (including Host, Origin, Referer, Sec-* and
// Proxy-*) are rejected. Cookie is explicit: on the matching origin it merges
// with existing cookies by case-sensitive name, with these values winning;
// on other origins the entire managed Cookie field is stripped. Errors never
// include names, values or the URL.
//
// Windows requires WebView2 runtime 127 or later. Documents, their subresources
// and dedicated workers are covered; profile-wide service/shared workers and
// WebSockets are outside this API. Other backends return an error matching
// errors.ErrUnsupported. A destroyed page returns an error.
func SetRequestHeadersForOrigin(p *Page, origin string, headers map[string]string) error {
	key, err := requestHeaderOrigin(origin, true)
	if err != nil {
		return err
	}
	values, err := copyRequestHeaders(headers)
	if err != nil {
		return err
	}
	if p == nil || p.w == nil {
		return errDestroyed
	}
	return nativeCall(func(done func(nativeResult)) {
		if p.w.native == nil {
			done(nativeResult{err: errDestroyed})
			return
		}
		var page platform.Page = p.w.native
		if n, ok := p.w.native.(*webViewNative); ok {
			page = n.web
		}
		n, ok := requestHeadersPage(page)
		if !ok {
			done(nativeResult{err: platform.ErrUnsupported})
			return
		}
		policy := p.w.requestHeaderPolicy
		if policy == nil {
			policy = &requestHeaderPolicy{}
			p.w.requestHeaderPolicy = policy
			p.w.onClosed.add(func() {
				policy.close()
				p.w.requestHeaderPolicy = nil
				n.SetRequestHeaderHandler(nil, func(error) {})
			}, true)
		}
		n.SetRequestHeaderHandler(policy.forURL, func(err error) {
			if err == nil {
				if policy.closed || p.w.native == nil {
					err = errDestroyed
				} else {
					policy.replace(key, values)
				}
			}
			done(nativeResult{err: err})
		})
	}).err
}

// All policy state and handler calls stay on the main thread. The page owns
// its optional policy; normal page creation does not reach this code.
type requestHeaderPolicy struct {
	origins map[string]map[string]string
	names   []string // includes retired names until the page closes
	closed  bool
}

func (p *requestHeaderPolicy) replace(origin string, values map[string]string) {
	if len(values) == 0 {
		delete(p.origins, origin)
		return
	}
	if p.origins == nil {
		p.origins = make(map[string]map[string]string)
	}
	p.origins[origin] = values
	for name := range values {
		if !slices.Contains(p.names, name) {
			p.names = append(p.names, name)
		}
	}
	slices.Sort(p.names)
}

func (p *requestHeaderPolicy) forURL(raw, existingCookie string) platform.RequestHeaders {
	if p.closed {
		return platform.RequestHeaders{}
	}
	origin, err := requestHeaderOrigin(raw, false)
	var values map[string]string
	if err == nil {
		values = p.origins[origin]
	}
	if deploymentCookie, ok := values["cookie"]; ok {
		merged := make(map[string]string, len(values))
		for name, value := range values {
			merged[name] = value
		}
		merged["cookie"] = mergeRequestCookies(existingCookie, deploymentCookie)
		values = merged
	}
	return platform.RequestHeaders{Remove: p.names, Set: values}
}

func (p *requestHeaderPolicy) close() {
	clear(p.origins)
	p.origins, p.names, p.closed = nil, nil, true
}

func requestHeaderOrigin(raw string, originOnly bool) (string, error) {
	bad := func() (string, error) { return "", fmt.Errorf("mygo: request headers: invalid origin") }
	for _, c := range []byte(raw) {
		if c <= 32 || c >= 127 || c == 92 {
			return bad()
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.User != nil || u.Host == "" {
		return bad()
	}
	if originOnly && (u.Path != "" && u.Path != "/" || u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || strings.ContainsAny(raw, "?#")) {
		return bad()
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return bad()
	}
	host := strings.ToLower(u.Hostname())
	addr, ip := netip.ParseAddr(host)
	loopback := host == "localhost"
	if ip == nil {
		if addr.Zone() != "" || addr.Is4() && strings.ContainsAny(u.Host, "[]") {
			return bad()
		}
		loopback = addr.IsLoopback()
		host = addr.String()
		if addr.Is6() {
			host = "[" + host + "]"
		}
	} else {
		if strings.ContainsAny(u.Host, "[]:") && u.Port() == "" || !requestHeaderDNSHost(host) {
			return bad()
		}
	}
	if u.Scheme == "http" && !loopback {
		return bad()
	}
	port := u.Port()
	if strings.HasSuffix(u.Host, ":") {
		return bad()
	}
	if port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return bad()
		}
		port = strconv.Itoa(n)
	}
	if port == "443" && u.Scheme == "https" || port == "80" && u.Scheme == "http" {
		port = ""
	}
	if port != "" {
		host += ":" + port
	}
	return u.Scheme + "://" + host, nil
}

func requestHeaderDNSHost(host string) bool {
	if host == "" || len(host) > 253 {
		return false
	}
	// Chromium accepts legacy numeric IPv4 spellings; do not let DNS parsing
	// mistake them for a different origin or a loopback development address.
	numeric := true
	for _, c := range []byte(host) {
		if c != '.' && (c < '0' || c > '9') {
			numeric = false
		}
	}
	if numeric {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range []byte(label) {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

func copyRequestHeaders(headers map[string]string) (map[string]string, error) {
	values := make(map[string]string, len(headers))
	for name, value := range headers {
		if name == "" {
			return nil, fmt.Errorf("mygo: request headers: invalid field name")
		}
		for _, c := range []byte(name) {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", rune(c))) {
				return nil, fmt.Errorf("mygo: request headers: invalid field name")
			}
		}
		name = strings.ToLower(name)
		switch name {
		case "host", "connection", "content-length", "transfer-encoding", "trailer", "te", "upgrade", "keep-alive", "cookie2", "origin", "referer":
			return nil, fmt.Errorf("mygo: request headers: reserved field name")
		}
		if strings.HasPrefix(name, "sec-") || strings.HasPrefix(name, "proxy-") {
			return nil, fmt.Errorf("mygo: request headers: reserved field name")
		}
		if _, duplicate := values[name]; duplicate {
			return nil, fmt.Errorf("mygo: request headers: duplicate field name")
		}
		for _, c := range []byte(value) {
			if c < 32 || c >= 127 {
				return nil, fmt.Errorf("mygo: request headers: invalid field value")
			}
		}
		if name == "cookie" {
			if _, ok := requestCookies(value); !ok {
				return nil, fmt.Errorf("mygo: request headers: invalid cookie field")
			}
		}
		values[name] = value
	}
	return values, nil
}

type requestCookie struct{ name, value string }

// Strict request Cookie grammar: a cookie-pair uses a token name and RFC 6265
// cookie-octets, optionally quoted. Bad configured input never reaches the wire.
func requestCookies(raw string) ([]requestCookie, bool) {
	if raw == "" {
		return nil, true
	}
	var cookies []requestCookie
	for _, part := range strings.Split(raw, ";") {
		name, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok || name == "" {
			return nil, false
		}
		for _, c := range []byte(name) {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", rune(c))) {
				return nil, false
			}
		}
		unquoted := value
		if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
			unquoted = value[1 : len(value)-1]
		}
		for _, c := range []byte(unquoted) {
			if c < 0x21 || c > 0x7e || c == '"' || c == ',' || c == ';' || c == 92 {
				return nil, false
			}
		}
		cookies = append(cookies, requestCookie{name, value})
	}
	return cookies, true
}

func mergeRequestCookies(existing, deployment string) string {
	// A malformed existing field is discarded; deployment has been checked.
	cookies, _ := requestCookies(existing)
	managed, _ := requestCookies(deployment)
	order := make([]string, 0, len(cookies)+len(managed))
	values := make(map[string]string, len(cookies)+len(managed))
	for _, group := range [][]requestCookie{cookies, managed} {
		for _, cookie := range group {
			if _, seen := values[cookie.name]; !seen {
				order = append(order, cookie.name)
			}
			values[cookie.name] = cookie.value
		}
	}
	var out strings.Builder
	for _, name := range order {
		if out.Len() != 0 {
			out.WriteString("; ")
		}
		out.WriteString(name)
		out.WriteByte('=')
		out.WriteString(values[name])
	}
	return out.String()
}
