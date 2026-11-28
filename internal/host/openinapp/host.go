package openinapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
)

// The host routes of @deepseek-ai/dsh-host-open-in-app, verbatim from
// packages/host/open-in-app/src/shared.ts. The icon route
// ("/open-in-app/icon/<id>") is not part of the App value: a shell that draws
// icons requests it itself.
const (
	appsPath   = "/open-in-app/apps"
	openPath   = "/open-in-app/open"
	iconPrefix = "/open-in-app/icon/"
)

// connectPath is the API credential exchange of
// @deepseek-ai/dsh-host-authentication-token
// (packages/client/connection/src/connect-protocol.ts, CONNECT_PATH).
const connectPath = "/connect"

// jsonContentType is the only media type the open route accepts: it compares
// the essence exactly ("application/json", no parameters).
const jsonContentType = "application/json"

// maxErrorBody bounds the body read for a failure report.
const maxErrorBody = 64 << 10

// HostOpener is the Opener that drives the official host routes: it lists the
// ids the host resolved and posts launches to them.
//
// Every route declares required WebServer admission and an owner Peer, and the
// host's only credential carrier is a Cookie. The token therefore buys its
// Cookie through the official API exchange once per opener:
//
//	GET {base}/connect?token=<token> -> 302 + Set-Cookie dsh-auth-<authority>
//
// That exchange belongs to @deepseek-ai/dsh-host-authentication-token
// (authorizeConnect in browser-auth.ts); an empty token skips it and requests
// go out without a credential, which is what a composition serving anonymous
// routes needs. The composition @deepseek-ai/dsh-host-authentication-desktop
// authenticates with a private `dsh-desktop-session` Cookie minted for the
// Electron main process instead; this opener cannot obtain that Cookie, so such
// a host reads as ErrUnauthorized here.
//
// # Deliberate differences from the official browser controller
//
// The browser controller swallows every failure: a failed availability read
// publishes an empty list and a failed launch becomes the failure toast. This
// opener reports the failure instead, because the Go shell decides whether to
// hide the menu, log, or retry. It also does not cache the availability answer:
// the host resolves its catalog once per process, so a repeated List costs one
// request, and a caller that wants the official once-per-page behavior keeps
// the first answer.
type HostOpener struct {
	baseURL string
	base    *url.URL
	token   string
	client  *http.Client

	// mu serializes the one credential exchange; authed records its success.
	mu     sync.Mutex
	authed bool
}

// NewHostOpener returns an opener for the host at baseURL (for example
// "http://127.0.0.1:3080"), authenticating with token through the official
// /connect exchange. Construction never fails; an unusable baseURL surfaces on
// the first List or Open.
func NewHostOpener(baseURL, token string) *HostOpener {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	opener := &HostOpener{baseURL: trimmed, token: strings.TrimSpace(token)}
	if parsed, err := url.Parse(trimmed); err == nil && parsed.Host != "" &&
		(parsed.Scheme == "http" || parsed.Scheme == "https") {
		opener.base = parsed
	}
	// Without options net/http's cookie jar cannot fail; a jar keeps the signed
	// Cookie's host and path attributes authoritative.
	jar, _ := cookiejar.New(nil)
	opener.client = &http.Client{
		Jar: jar,
		// The credential exchange answers 302 to the API mux; following it would
		// open a Socket this HTTP client has no use for. The routes themselves
		// never redirect.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return opener
}

// List reads the host's resolved application ids in menu order and maps the
// ids this dictionary can name. Ids a newer host adds stay invisible, exactly as
// they do in the official client until its dictionaries grow.
func (o *HostOpener) List(ctx context.Context) ([]App, error) {
	response, err := o.do(ctx, http.MethodGet, appsPath, nil, "")
	if err != nil {
		return nil, err
	}
	defer drainClose(response)
	if response.StatusCode != http.StatusOK {
		return nil, responseError(appsPath, response)
	}
	var payload struct {
		Apps []string `json:"apps"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("openinapp: GET %s answered an unreadable payload: %w", appsPath, err)
	}
	apps := make([]App, 0, len(payload.Apps))
	for _, id := range payload.Apps {
		if app, ok := appFor(id); ok {
			apps = append(apps, app)
		}
	}
	return apps, nil
}

// Icon reads the host-extracted icon for appID. The route answers a 32px PNG on
// Windows (128px on macOS); a missing icon is a 404 and reads as unavailable.
func (o *HostOpener) Icon(ctx context.Context, appID string) (Icon, error) {
	if appID == "" {
		return Icon{}, fmt.Errorf("openinapp: empty app id")
	}
	response, err := o.do(ctx, http.MethodGet, iconPrefix+url.PathEscape(appID), nil, "")
	if err != nil {
		return Icon{}, err
	}
	defer drainClose(response)
	if response.StatusCode != http.StatusOK {
		return Icon{}, responseError(iconPrefix+appID, response)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return Icon{}, fmt.Errorf("openinapp: read icon: %w", err)
	}
	return Icon{Bytes: data, ContentType: response.Header.Get("Content-Type")}, nil
}

// Open asks the host to launch appID on target. The host validates the request
// at the wire (application/json, a known and available id, an absolute path
// naming an existing directory) and launches the verified launcher it already
// resolved; a 2xx answer means the host accepted the handoff, not that the
// application finished loading.
//
// The target travels unchanged, because the official browser controller sends
// the captured directory as-is: validating it here would duplicate a rule the
// serving host owns.
func (o *HostOpener) Open(ctx context.Context, appID, target string) error {
	body, err := json.Marshal(struct {
		App  string `json:"app"`
		Path string `json:"path"`
	}{App: appID, Path: target})
	if err != nil {
		// Two strings cannot fail to marshal; the arm keeps the handler total.
		return fmt.Errorf("openinapp: encoding the open request: %w", err)
	}
	response, err := o.do(ctx, http.MethodPost, openPath, bytes.NewReader(body), jsonContentType)
	if err != nil {
		return err
	}
	defer drainClose(response)
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return responseError(openPath, response)
	}
	return nil
}

// do authenticates, builds one route request against the base URL, and returns
// a transport-level failure already classified.
func (o *HostOpener) do(ctx context.Context, method, route string, body io.Reader, contentType string) (*http.Response, error) {
	endpoint, err := o.endpoint(route)
	if err != nil {
		return nil, err
	}
	if err := o.authenticate(ctx); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), body)
	if err != nil {
		return nil, fmt.Errorf("openinapp: %s %s: %w", method, route, err)
	}
	request.Header.Set("Accept", jsonContentType)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response, err := o.client.Do(request)
	if err != nil {
		return nil, transportError(ctx, method, route, err)
	}
	return response, nil
}

// endpoint resolves one route against the configured base URL, keeping any
// mount path the caller supplied.
func (o *HostOpener) endpoint(route string) (*url.URL, error) {
	if o == nil || o.base == nil {
		return nil, fmt.Errorf("openinapp: host opener needs an absolute http(s) base URL, got %q", o.baseURL)
	}
	endpoint := *o.base
	endpoint.Path = strings.TrimRight(o.base.Path, "/") + route
	endpoint.RawQuery = ""
	endpoint.Fragment = ""
	return &endpoint, nil
}

// authenticate performs the credential exchange once per opener life.
func (o *HostOpener) authenticate(ctx context.Context) error {
	if o.token == "" {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.authed {
		return nil
	}
	endpoint, err := o.endpoint(connectPath)
	if err != nil {
		return err
	}
	query := endpoint.Query()
	query.Set("token", o.token)
	endpoint.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return fmt.Errorf("openinapp: GET %s: %w", connectPath, err)
	}
	response, err := o.client.Do(request)
	if err != nil {
		return transportError(ctx, http.MethodGet, connectPath, err)
	}
	defer drainClose(response)
	// The route answers 302 with the signed Cookie on success, 400 for a
	// malformed interactions declaration, and 401 for a token mismatch.
	if response.StatusCode < 300 || response.StatusCode >= 400 {
		return responseError(connectPath, response)
	}
	if len(o.client.Jar.Cookies(endpoint)) == 0 {
		return &HostError{
			Path:    connectPath,
			Status:  response.StatusCode,
			Class:   ErrUnauthorized,
			Message: "the credential exchange answered without setting a cookie",
		}
	}
	o.authed = true
	return nil
}

// HostError is one refused route request: the status, the wire code and message
// when the body carried them, and the failure class it maps to.
type HostError struct {
	// Path is the route that refused the request.
	Path string
	// Status is the HTTP status.
	Status int
	// Code is the response's "code" member ("forbidden", "bad-request",
	// "not-found", "launch-failed", ...), empty when the body carried none.
	Code string
	// Message is the response's "message" member, or a trimmed text body.
	Message string
	// Class is the sentinel this failure classifies as, nil when the status maps
	// to no class. Unwrap returns it, so errors.Is answers the sentinel.
	Class error
}

// Error implements error.
func (e *HostError) Error() string {
	if e == nil {
		return ""
	}
	var report strings.Builder
	fmt.Fprintf(&report, "openinapp: %s answered %d", e.Path, e.Status)
	if e.Code != "" {
		fmt.Fprintf(&report, " (%s)", e.Code)
	}
	if e.Message != "" {
		fmt.Fprintf(&report, ": %s", e.Message)
	}
	return report.String()
}

// Unwrap reports the classified sentinel for errors.Is.
func (e *HostError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Class
}

// responseError turns one non-success response into a HostError, reading the
// body once for its code and message.
func responseError(route string, response *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBody))
	failure := &HostError{Path: route, Status: response.StatusCode, Class: classifyFailure(route, response.StatusCode)}
	var wire struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &wire) == nil {
		failure.Code = wire.Code
		failure.Message = strings.TrimSpace(wire.Message)
	} else {
		// The /connect refusal is plain text, and admission refusals are empty.
		failure.Message = strings.TrimSpace(string(body))
	}
	return failure
}

// classifyFailure maps one status to the sentinel a caller can test.
func classifyFailure(route string, status int) error {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrUnauthorized
	case http.StatusBadRequest, http.StatusMethodNotAllowed, http.StatusRequestEntityTooLarge,
		http.StatusUnsupportedMediaType:
		return ErrRejected
	case http.StatusNotFound:
		// A missing apps route is a composition without the capability, and a
		// missing connect route is a composition without the token channel. The
		// open route's 404 is its "directory does not exist" answer; a
		// composition without the plugin answers 404 there too, but its apps
		// route already reads as ErrNotConnected, so the menu never reaches that
		// call.
		if route == openPath {
			return ErrTargetNotFound
		}
		return ErrNotConnected
	case http.StatusBadGateway:
		return ErrLaunchFailed
	default:
		return nil
	}
}

// transportError classifies a transport-level failure: a cancelled caller is
// its own answer, everything else leaves the capability unreachable.
func transportError(ctx context.Context, method, route string, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return fmt.Errorf("%w: %s %s: %w", ErrNotConnected, method, route, err)
}

// drainClose consumes a bounded remainder so the connection can be reused.
func drainClose(response *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxErrorBody))
	_ = response.Body.Close()
}
