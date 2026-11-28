package exportbridge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf16"
)

// HTTPExporter is the HTTP implementation of Exporter. Build it with
// NewHTTPExporter or New.
type HTTPExporter struct {
	baseURL          *url.URL
	cookie           string
	maxResponseBytes int64
	client           *http.Client
	configErr        error
}

// NewHTTPExporter returns an exporter for one Host origin and credential.
//
// baseURL is the Host origin (for example "http://127.0.0.1:3080"), optionally
// with a mount path. token is either the official Desktop Host session secret
// or a complete Cookie header; see the package documentation. Invalid input is
// kept as a configuration error and reported by the first call, because this
// constructor cannot return an error.
func NewHTTPExporter(baseURL string, token string) *HTTPExporter {
	exporter, err := newHTTPExporter(Config{BaseURL: baseURL, Token: token})
	if err != nil {
		return &HTTPExporter{configErr: err}
	}
	return exporter
}

func newHTTPExporter(cfg Config) (*HTTPExporter, error) {
	base := strings.TrimSpace(cfg.BaseURL)
	if base == "" {
		return nil, newError(CodeInvalidConfig, "base URL is empty", nil)
	}
	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return nil, newError(CodeInvalidConfig, "token is empty", nil)
	}
	cookie, err := cookieHeader(token)
	if err != nil {
		return nil, err
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return nil, newError(CodeInvalidConfig, "base URL is not a URL: "+err.Error(), err)
	}
	if !strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https") {
		return nil, newError(CodeInvalidConfig, "base URL must use http or https", nil)
	}
	if parsed.Host == "" {
		return nil, newError(CodeInvalidConfig, "base URL has no host", nil)
	}
	if parsed.User != nil {
		return nil, newError(CodeInvalidConfig, "base URL must not contain userinfo", nil)
	}
	if parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.Opaque != "" {
		return nil, newError(CodeInvalidConfig, "base URL must not contain a query, fragment, or opaque part", nil)
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawPath = ""

	if cfg.MaxResponseBytes < 0 || cfg.MaxResponseBytes == math.MaxInt64 {
		return nil, newError(CodeInvalidConfig, "max response bytes must be non-negative and below the int64 limit", nil)
	}
	limit := cfg.MaxResponseBytes
	if limit == 0 {
		limit = DefaultMaxResponseBytes
	}

	var client *http.Client
	if cfg.Client != nil {
		clone := *cfg.Client
		clone.CheckRedirect = noRedirect
		// The Token is the single credential this bridge sends; an inherited
		// cookie jar must not add another Cookie header.
		clone.Jar = nil
		if clone.Transport == nil {
			clone.Transport = defaultHTTPTransport()
		}
		client = &clone
	} else {
		client = defaultHTTPClient()
	}

	return &HTTPExporter{
		baseURL:          parsed,
		cookie:           cookie,
		maxResponseBytes: limit,
		client:           client,
	}, nil
}

// CopyMarkdown implements Exporter by calling GET /api/session.markdown.
func (e *HTTPExporter) CopyMarkdown(ctx context.Context, sessionID string) (string, error) {
	if sessionID == "" {
		return "", newError(CodeInvalidArgument, "session id is empty", nil)
	}
	query := url.Values{"sessionId": {sessionID}}
	body, _, err := e.fetch(ctx, SessionMarkdownPath, query, MarkdownMediaType)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// DownloadLog implements Exporter by calling GET /api/session.export with
// includeDescendants=true, matching the official browser controller and the
// /export command.
func (e *HTTPExporter) DownloadLog(ctx context.Context, sessionID string) ([]byte, string, error) {
	if sessionID == "" {
		return nil, "", newError(CodeInvalidArgument, "session id is empty", nil)
	}
	query := url.Values{
		"sessionId":          {sessionID},
		"includeDescendants": {"true"},
	}
	body, header, err := e.fetch(ctx, SessionLogPath, query, ZipMediaType)
	if err != nil {
		return nil, "", err
	}
	return body, logFilename(header, sessionID), nil
}

// HeadLog performs the official HEAD preflight for the ZIP route: it validates
// the response and returns the suggested filename without transferring the body.
func (e *HTTPExporter) HeadLog(ctx context.Context, sessionID string) (string, error) {
	response, err := e.logRequest(ctx, http.MethodHead, sessionID)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", statusError(response.StatusCode)
	}
	if raw := response.Header.Get("Content-Type"); raw != "" {
		if err := requireMediaType(response.Header, ZipMediaType); err != nil {
			return "", err
		}
	}
	return logFilename(response.Header, sessionID), nil
}

// DownloadLogTo streams the ZIP route into w. It performs no in-memory buffering
// and leaves the response size to the Host and the destination writer.
func (e *HTTPExporter) DownloadLogTo(ctx context.Context, sessionID string, w io.Writer) (string, error) {
	if w == nil {
		return "", newError(CodeInvalidArgument, "destination writer is nil", nil)
	}
	response, err := e.logRequest(ctx, http.MethodGet, sessionID)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", statusError(response.StatusCode)
	}
	if err := requireMediaType(response.Header, ZipMediaType); err != nil {
		return "", err
	}
	if _, err := io.Copy(w, response.Body); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return "", canceledError(ctxErr)
		}
		return "", newError(CodeTransport, "read response body: "+err.Error(), err)
	}
	if err := ctx.Err(); err != nil {
		return "", canceledError(err)
	}
	return logFilename(response.Header, sessionID), nil
}

// logRequest builds the shared authenticated request for the ZIP route.
func (e *HTTPExporter) logRequest(ctx context.Context, method, sessionID string) (*http.Response, error) {
	if sessionID == "" {
		return nil, newError(CodeInvalidArgument, "session id is empty", nil)
	}
	if e == nil {
		return nil, newError(CodeInvalidConfig, "exporter is nil", nil)
	}
	if e.configErr != nil {
		return nil, e.configErr
	}
	if e.baseURL == nil || e.client == nil || e.cookie == "" {
		return nil, newError(CodeInvalidConfig, "exporter is not initialized", nil)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, canceledError(err)
	}
	query := url.Values{"sessionId": {sessionID}, "includeDescendants": {"true"}}
	request, err := http.NewRequestWithContext(ctx, method, e.endpoint(SessionLogPath, query), nil)
	if err != nil {
		return nil, newError(CodeInvalidConfig, "build request: "+err.Error(), err)
	}
	request.Header.Set("Cookie", e.cookie)
	request.Header.Set("Accept", ZipMediaType)
	response, err := e.client.Do(request)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, canceledError(ctxErr)
		}
		return nil, newError(CodeTransport, "request failed: "+err.Error(), err)
	}
	return response, nil
}

func (e *HTTPExporter) fetch(ctx context.Context, route string, query url.Values, mediaType string) ([]byte, http.Header, error) {
	if e == nil {
		return nil, nil, newError(CodeInvalidConfig, "exporter is nil", nil)
	}
	if e.configErr != nil {
		return nil, nil, e.configErr
	}
	if e.baseURL == nil || e.client == nil || e.cookie == "" || e.maxResponseBytes <= 0 {
		return nil, nil, newError(CodeInvalidConfig, "exporter is not initialized", nil)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, canceledError(err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, e.endpoint(route, query), nil)
	if err != nil {
		return nil, nil, newError(CodeInvalidConfig, "build request: "+err.Error(), err)
	}
	request.Header.Set("Cookie", e.cookie)
	request.Header.Set("Accept", mediaType)

	response, err := e.client.Do(request)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, nil, canceledError(ctxErr)
		}
		return nil, nil, newError(CodeTransport, "request failed: "+err.Error(), err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, nil, statusError(response.StatusCode)
	}
	if err := requireMediaType(response.Header, mediaType); err != nil {
		return nil, nil, err
	}
	if response.ContentLength > e.maxResponseBytes {
		return nil, nil, tooLargeError(e.maxResponseBytes)
	}
	body, err := readBounded(response.Body, e.maxResponseBytes)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, nil, canceledError(ctxErr)
		}
		if errorCode(err) == CodeResponseTooLarge {
			return nil, nil, err
		}
		return nil, nil, newError(CodeTransport, "read response body: "+err.Error(), err)
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, canceledError(err)
	}
	return body, response.Header, nil
}

func (e *HTTPExporter) endpoint(route string, query url.Values) string {
	target := *e.baseURL
	target.Path = target.Path + route
	target.RawPath = ""
	target.RawQuery = query.Encode()
	target.Fragment = ""
	return target.String()
}

func requireMediaType(header http.Header, want string) error {
	raw := header.Get("Content-Type")
	if raw == "" {
		return newError(CodeInvalidResponse, "response has no content type", nil)
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return newError(CodeInvalidResponse, "response has an invalid content type", err)
	}
	if mediaType != want {
		return newError(CodeInvalidResponse, "expected content type "+want+", got "+mediaType, nil)
	}
	return nil
}

func readBounded(body io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, tooLargeError(limit)
	}
	return data, nil
}

func tooLargeError(limit int64) *Error {
	return newError(CodeResponseTooLarge, fmt.Sprintf("response body exceeds %d bytes", limit), nil)
}

func errorCode(err error) string {
	var bridgeError *Error
	if errors.As(err, &bridgeError) {
		return bridgeError.Code
	}
	return ""
}

func canceledError(cause error) *Error {
	message := "request canceled"
	if errors.Is(cause, context.DeadlineExceeded) {
		message = "request deadline exceeded"
	}
	return newError(CodeCanceled, message, cause)
}

func noRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func defaultHTTPClient() *http.Client {
	return &http.Client{
		Transport:     defaultHTTPTransport(),
		CheckRedirect: noRedirect,
	}
}

func defaultHTTPTransport() *http.Transport {
	return &http.Transport{
		// The official Host is a loopback process; an environment proxy must
		// never receive the Host cookie.
		Proxy:                 nil,
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          4,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}
}

// cookieHeader builds the Cookie request-header value. A bare token is the
// official Desktop Host's dsh-desktop-session secret; a token containing "=" is
// treated as a complete cookie header supplied by a caller that already
// performed the Web /connect or root token exchange.
func cookieHeader(token string) (string, error) {
	if strings.Contains(token, "=") {
		if err := validateCookieHeader(token); err != nil {
			return "", err
		}
		return token, nil
	}
	if !validCookieValue(token) {
		return "", newError(CodeInvalidConfig, "token contains characters that cannot be sent in a Cookie header", nil)
	}
	return DesktopSessionCookie + "=" + token, nil
}

func validateCookieHeader(value string) error {
	invalid := newError(CodeInvalidConfig, "token is not a valid Cookie header", nil)
	found := false
	for _, segment := range strings.Split(value, ";") {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}
		name, cookieValue, ok := strings.Cut(segment, "=")
		if !ok {
			return invalid
		}
		name = strings.TrimSpace(name)
		if !validCookieName(name) || !validCookieValue(cookieValue) {
			return invalid
		}
		found = true
	}
	if !found {
		return invalid
	}
	return nil
}

func validCookieName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r <= 0x20 || r >= 0x7f || strings.ContainsRune("()<>@,;:\\\"/[]?={}", r) {
			return false
		}
	}
	return true
}

// validCookieValue reports whether value is a sequence of RFC 6265 cookie
// octets. It rejects whitespace, control characters, separators, and non-ASCII.
func validCookieValue(value string) bool {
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
	return true
}

// DefaultLogFilename reproduces sessionLogZipFilename from
// session-log-export/src/archive.ts: every UTF-16 code unit outside
// [A-Za-z0-9_-] becomes "_" (the official JavaScript regex has no u flag). It
// is the fallback when the response has no usable Content-Disposition.
func DefaultLogFilename(sessionID string) string {
	var name strings.Builder
	name.Grow(len("dsh-session-.zip") + len(sessionID))
	name.WriteString("dsh-session-")
	for _, unit := range utf16.Encode([]rune(sessionID)) {
		if (unit >= 'A' && unit <= 'Z') || (unit >= 'a' && unit <= 'z') || (unit >= '0' && unit <= '9') || unit == '_' || unit == '-' {
			name.WriteRune(rune(unit))
		} else {
			name.WriteByte('_')
		}
	}
	name.WriteString(".zip")
	return name.String()
}

func logFilename(header http.Header, sessionID string) string {
	disposition := header.Get("Content-Disposition")
	if disposition != "" {
		if _, params, err := mime.ParseMediaType(disposition); err == nil {
			if name := safeSuggestedFilename(params["filename"]); name != "" {
				return name
			}
		}
	}
	return DefaultLogFilename(sessionID)
}

// safeSuggestedFilename accepts only a plain filename that every supported
// desktop filesystem can create; the official Host sends
// dsh-session-<safe-id>.zip, so anything else falls back to the local
// reproduction of that name.
func safeSuggestedFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || len(name) > 255 {
		return ""
	}
	if strings.ContainsAny(name, `<>:"/\|?*`) {
		return ""
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return ""
		}
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return ""
	}
	return name
}
