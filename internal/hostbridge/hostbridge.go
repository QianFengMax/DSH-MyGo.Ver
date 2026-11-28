package hostbridge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Environment variables that override discovery. A URL alone is not enough:
// the caller must also supply the credential, in Desktop form (a bare session
// secret) or as a complete Cookie header.
const (
	// EnvHostURL names the Host origin, for example "http://127.0.0.1:3080".
	EnvHostURL = "DSH_MYGO_HOST_URL"
	// EnvHostToken names the raw credential the Cookie is derived from: the
	// official Desktop session secret, or a Web launch token.
	EnvHostToken = "DSH_MYGO_HOST_TOKEN"
	// EnvHostCookie names a complete Cookie header value. It wins over
	// EnvHostToken because it is already what the Host admits.
	EnvHostCookie = "DSH_MYGO_HOST_COOKIE"
)

// SessionCookieName is the Cookie the official Desktop Host's authentication
// provider accepts (apps/desktop/src/parent-authentication.ts:37 and
// packages/host/authentication-desktop/src/index.ts:33).
const SessionCookieName = "dsh-desktop-session"

// launchTokenQuery is the query parameter that carries a Web launch token in
// the printed entry URL (packages/host/authentication-token/src/browser-auth.ts:18).
// The API exchange of that token lives on the Host's /connect route
// (CONNECT_PATH in packages/client/connection/src/connect-protocol.ts); this
// package uses the root page mint instead, because that is the URL a launcher
// prints.
const launchTokenQuery = "token"

// DefaultExchangeTimeout bounds one launch-token exchange.
const DefaultExchangeTimeout = 15 * time.Second

var (
	// ErrNoHost reports that no usable Host was found. Every absence path wraps
	// it, so errors.Is answers it.
	ErrNoHost = errors.New("hostbridge: no DSH Host found")
	// ErrNoCredential reports that a Host origin was found but no credential
	// for its authenticated routes was, and Config.AllowMissingCredential is
	// false. The origin is named in the error, never in the Endpoint.
	ErrNoCredential = errors.New("hostbridge: DSH Host found without a credential")
	// ErrLaunch reports that a Host launch failed: the command did not start,
	// exited before it announced a launch URL, or announced a URL that could not
	// be exchanged for a Cookie.
	ErrLaunch = errors.New("hostbridge: DSH Host launch failed")
	// ErrLaunchTimeout reports that a Host did not announce its launch URL
	// within the readiness deadline. It wraps context.DeadlineExceeded, so both
	// sentinels answer errors.Is.
	ErrLaunchTimeout = errors.New("hostbridge: DSH Host did not become ready in time")
)

// Endpoint is one Host HTTP origin together with the credential its
// authenticated routes admit.
type Endpoint struct {
	// BaseURL is the Host origin: scheme, host, and port, with no trailing
	// slash, path, query, or fragment, for example "http://127.0.0.1:3080".
	BaseURL string
	// Cookie is the complete Cookie request-header value the Host admits, for
	// example "dsh-desktop-session=<secret>" or "dsh-auth-<digest>=<payload>".
	// It is empty only when Config.AllowMissingCredential returned an origin
	// without a credential.
	Cookie string
	// Token is the raw credential Cookie was derived from, when it is known: a
	// Desktop session secret, or the Web launch token a Cookie was minted for.
	// It is empty when the caller supplied a complete Cookie header.
	Token string
}

// CookieHeader returns the Cookie request-header value for token.
//
// A bare session secret becomes "dsh-desktop-session=<secret>". A value that
// already contains "=" is a complete Cookie header and is returned unchanged,
// which covers the Web form ("dsh-auth-<digest>=<payload>") and any multi-pair
// header. Surrounding whitespace is trimmed.
func CookieHeader(token string) string {
	token = strings.TrimSpace(token)
	if strings.Contains(token, "=") {
		return token
	}
	return SessionCookieName + "=" + token
}

// validateCredential rejects a credential that cannot travel in a Cookie
// header. It is the same rule the official sessions satisfy: base64url
// characters only for the bare form, and RFC 6265 octets for the header form.
func validateCredential(token string) error {
	if token == "" {
		return errors.New("hostbridge: credential is empty")
	}
	if strings.Contains(token, "=") {
		for _, pair := range strings.Split(token, ";") {
			pair = strings.TrimSpace(pair)
			if pair == "" {
				continue
			}
			name, value, ok := strings.Cut(pair, "=")
			if !ok || !cookieName(strings.TrimSpace(name)) || !cookieOctets(value) {
				return errors.New("hostbridge: credential is not a valid Cookie header")
			}
		}
		return nil
	}
	if !cookieOctets(token) {
		return errors.New("hostbridge: credential contains characters a Cookie header cannot carry")
	}
	return nil
}

// cookieName reports whether name is a non-empty RFC 6265 cookie name: no
// control characters, whitespace, separators, or "=".
func cookieName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r <= 0x20 || r >= 0x7f:
			return false
		case strings.ContainsRune("()<>@,;:\\\"/[]?={}", r):
			return false
		}
	}
	return true
}

// cookieOctets reports whether value is a sequence of RFC 6265 cookie octets:
// no whitespace, control characters, separators, or non-ASCII.
func cookieOctets(value string) bool {
	for _, r := range value {
		switch {
		case r == 0x21:
		case r >= 0x23 && r <= 0x2B:
		case r >= 0x2D && r <= 0x3A:
		case r >= 0x3C && r <= 0x5B:
		case r >= 0x5D && r <= 0x7E:
		default:
			return false
		}
	}
	return value != ""
}

// origin normalizes raw into a loopback http(s) origin. Discovery only ever
// returns an origin the shell can reach on this machine, so a non-loopback
// authority is refused instead of silently producing a credential that would
// travel over a network.
func origin(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("hostbridge: host URL is empty")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("hostbridge: host URL is not a URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("hostbridge: host URL must use http or https, got %q", parsed.Scheme)
	}
	if parsed.Host == "" {
		return "", errors.New("hostbridge: host URL has no host")
	}
	if parsed.User != nil {
		return "", errors.New("hostbridge: host URL must not carry userinfo")
	}
	if parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", errors.New("hostbridge: host URL must not carry a query or fragment")
	}
	if path := strings.Trim(parsed.Path, "/"); path != "" {
		return "", fmt.Errorf("hostbridge: host URL must be an origin, got path %q", parsed.Path)
	}
	if !loopbackHost(parsed.Hostname()) {
		return "", fmt.Errorf("hostbridge: host %q is not a loopback address", parsed.Hostname())
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

// loopbackHost reports whether host is a loopback literal or the localhost
// name. 127/8 and ::1 are the two addresses the official shell accepts for an
// owned Host (apps/desktop/src/host-process.ts:65-75 checks 127.0.0.1).
func loopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// admit exchanges a Web launch URL for the Cookie the Host mints for its
// authority (packages/host/authentication-token/src/browser-auth.ts:299-349):
// one GET with redirects disabled answers 303, Set-Cookie with the signed
// cookie, and Location "./", which must stay on the same origin.
func admit(ctx context.Context, launchURL string, client *http.Client, timeout time.Duration) (Endpoint, error) {
	parsed, err := url.Parse(launchURL)
	if err != nil {
		return Endpoint{}, fmt.Errorf("hostbridge: launch URL is not a URL: %w", err)
	}
	base, err := origin(parsed.Scheme + "://" + parsed.Host)
	if err != nil {
		return Endpoint{}, err
	}
	token := parsed.Query().Get(launchTokenQuery)
	if token == "" {
		return Endpoint{}, errors.New("hostbridge: launch URL carries no token")
	}
	if client == nil {
		client = defaultHTTPClient()
	}
	if timeout <= 0 {
		timeout = DefaultExchangeTimeout
	}
	exchangeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(exchangeCtx, http.MethodGet, launchURL, nil)
	if err != nil {
		return Endpoint{}, fmt.Errorf("hostbridge: build launch request: %w", err)
	}
	request.Header.Set("Accept", "text/html")
	response, err := client.Do(request)
	if err != nil {
		return Endpoint{}, fmt.Errorf("hostbridge: open launch URL: %w", err)
	}
	defer drain(response)
	if response.StatusCode != http.StatusSeeOther {
		return Endpoint{}, fmt.Errorf("hostbridge: launch URL answered %d, want 303", response.StatusCode)
	}
	location, err := response.Location()
	if err != nil {
		return Endpoint{}, fmt.Errorf("hostbridge: launch URL answered no usable Location: %w", err)
	}
	if location.Scheme+"://"+location.Host != base {
		return Endpoint{}, errors.New("hostbridge: launch URL redirected outside its origin")
	}
	cookie := firstCookie(response.Header.Values("Set-Cookie"))
	if cookie == "" {
		return Endpoint{}, errors.New("hostbridge: launch URL answered no Set-Cookie")
	}
	if err := validateCredential(cookie); err != nil {
		return Endpoint{}, err
	}
	return Endpoint{BaseURL: base, Cookie: cookie, Token: token}, nil
}

// firstCookie returns the "name=value" pair of the first Set-Cookie header.
// The mint sends the new cookie first and any expired superseded names after it
// (packages/host/authentication-token/src/browser-auth.ts:341-347), so the first
// header is the admitted one.
func firstCookie(headers []string) string {
	if len(headers) == 0 {
		return ""
	}
	pair, _, _ := strings.Cut(headers[0], ";")
	return strings.TrimSpace(pair)
}

// drain consumes a bounded remainder so the connection can be reused.
func drain(response *http.Response) {
	if response == nil || response.Body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
	_ = response.Body.Close()
}

// defaultHTTPClient is the client every discovery exchange uses: loopback
// direct (never through an environment proxy, which must not receive the Host
// cookie) and without redirect following, because the mint's 303 is the answer.
func defaultHTTPClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy: nil,
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			MaxIdleConns:          2,
			IdleConnTimeout:       30 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: DefaultExchangeTimeout,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
