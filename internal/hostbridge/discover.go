package hostbridge

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// maxScanBytes bounds how much of a candidate file is read. A captured Host
// log only needs its newest lines, so the tail is enough and a log that grew to
// gigabytes never becomes a discovery cost.
const maxScanBytes int64 = 8 << 20

// Config describes one discovery attempt.
//
// The zero Config finds nothing unless the environment overrides are set: no
// file, log, or process is inspected unless the caller names it. That keeps the
// package hermetic and puts the choice of locations where the platform evidence
// lives, in the caller.
type Config struct {
	// Files lists candidate files, in preference order. Each is read from its
	// tail and searched for either a captured Host stdout line carrying a launch
	// URL ("dsh web: http://127.0.0.1:3081/?token=..."), which is exchanged for
	// its admitted Cookie, or a single cached origin such as
	// "http://127.0.0.1:43129". A missing or unreadable file is skipped.
	Files []string
	// CommandLines lists process command lines, for example a snapshot the
	// caller took with a platform service. A line is used only when it names a
	// DSH Host invocation with a concrete --port; the origin is derived from
	// --host (default 127.0.0.1, the composition default) and --port. A command
	// line carries no credential, so such a line can only produce a BaseURL-only
	// Endpoint, which Config.AllowMissingCredential must permit.
	CommandLines []string
	// AllowMissingCredential permits returning an origin without a credential.
	// Without it, an origin alone is reported as ErrNoCredential, because none of
	// the Host's authenticated routes can be called with it.
	AllowMissingCredential bool
	// LookupEnv reads the DSH_MYGO_HOST_* overrides. Nil uses os.LookupEnv.
	LookupEnv func(string) (string, bool)
	// Client performs a launch-token exchange. Nil uses a direct loopback client
	// that does not follow redirects.
	Client *http.Client
	// ExchangeTimeout bounds one launch-token exchange. Zero uses
	// DefaultExchangeTimeout.
	ExchangeTimeout time.Duration
}

// Discover finds a Host the caller can call. See Config for the places it looks
// and the precedence it applies: environment overrides first, then Config.Files
// in order, then Config.CommandLines.
//
// Every successful result carries a Cookie unless Config.AllowMissingCredential
// was set and only an origin was found. A Web launch URL is exchanged for its
// admitted Cookie before it is returned, so a stale line whose Host is gone
// never becomes an Endpoint.
//
// Absence is reported as ErrNoHost; an origin found without a credential is
// reported as ErrNoCredential. Both are sentinels, so callers match them with
// errors.Is.
func Discover(ctx context.Context, cfg Config) (Endpoint, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Endpoint{}, err
	}
	if endpoint, found, err := endpointFromEnv(cfg.lookupEnv(), cfg.AllowMissingCredential); err != nil {
		return Endpoint{}, err
	} else if found {
		return endpoint, nil
	}

	client := cfg.Client
	if client == nil {
		client = defaultHTTPClient()
	}
	var (
		// missingOrigin is the first origin found without a credential.
		missingOrigin string
		// exchangeErr is the newest launch-token exchange failure, kept so a
		// stale captured URL is reported with its cause instead of as a bare
		// absence.
		exchangeErr error
	)
	for _, path := range cfg.Files {
		text, err := readTail(path, maxScanBytes)
		if err != nil || text == "" {
			continue
		}
		if launchURL, ok := newestLaunchURL(text); ok {
			endpoint, err := admit(ctx, launchURL, client, cfg.ExchangeTimeout)
			if err != nil {
				exchangeErr = err
				continue
			}
			return endpoint, nil
		}
		if missingOrigin == "" {
			if found, ok := originFromText(text); ok {
				missingOrigin = found
			}
		}
	}
	for _, line := range cfg.CommandLines {
		if missingOrigin != "" {
			break
		}
		if found, ok := originFromCommandLine(line); ok {
			missingOrigin = found
		}
	}
	if missingOrigin != "" {
		if cfg.AllowMissingCredential {
			return Endpoint{BaseURL: missingOrigin}, nil
		}
		return Endpoint{}, fmt.Errorf("%w at %s", ErrNoCredential, missingOrigin)
	}
	if exchangeErr != nil {
		return Endpoint{}, fmt.Errorf("%w: %w", ErrNoHost, exchangeErr)
	}
	return Endpoint{}, ErrNoHost
}

// lookupEnv resolves the override reader, defaulting to the process environment.
func (c Config) lookupEnv() func(string) (string, bool) {
	if c.LookupEnv != nil {
		return c.LookupEnv
	}
	return os.LookupEnv
}

// endpointFromEnv builds the Endpoint the DSH_MYGO_HOST_* overrides describe.
// found reports that EnvHostURL was set, so an unset environment falls through
// to file discovery while a set but unusable one reports its own error.
func endpointFromEnv(lookup func(string) (string, bool), allowMissing bool) (endpoint Endpoint, found bool, err error) {
	rawURL, ok := lookup(EnvHostURL)
	if !ok || strings.TrimSpace(rawURL) == "" {
		return Endpoint{}, false, nil
	}
	base, err := origin(rawURL)
	if err != nil {
		return Endpoint{}, true, fmt.Errorf("%s: %w", EnvHostURL, err)
	}
	rawCookie, _ := lookup(EnvHostCookie)
	rawToken, _ := lookup(EnvHostToken)
	cookie := strings.TrimSpace(rawCookie)
	token := strings.TrimSpace(rawToken)
	switch {
	case cookie != "":
		// A complete Cookie header is already what the Host admits, so it wins
		// over the token it would otherwise be derived from.
		if err := validateCredential(cookie); err != nil {
			return Endpoint{}, true, fmt.Errorf("%s: %w", EnvHostCookie, err)
		}
		return Endpoint{BaseURL: base, Cookie: cookie}, true, nil
	case token != "":
		if err := validateCredential(token); err != nil {
			return Endpoint{}, true, fmt.Errorf("%s: %w", EnvHostToken, err)
		}
		return Endpoint{BaseURL: base, Cookie: CookieHeader(token), Token: token}, true, nil
	}
	if allowMissing {
		return Endpoint{BaseURL: base}, true, nil
	}
	return Endpoint{}, true, fmt.Errorf("%w: %s", ErrNoCredential, base)
}

// readTail returns at most limit trailing bytes of path as text. A shorter file
// is returned whole; a longer one starts at the first line boundary inside the
// tail so a truncated line is never parsed.
func readTail(path string, limit int64) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	size := info.Size()
	offset := int64(0)
	if size > limit {
		offset = size - limit
	}
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil {
		return "", err
	}
	text := string(data)
	if offset > 0 {
		if at := strings.IndexByte(text, '\n'); at >= 0 {
			text = text[at+1:]
		}
	}
	return text, nil
}

// newestLaunchURL returns the launch URL on the newest line of text that carries
// one. A captured log appends, so the last valid line belongs to the Host that
// is running now, and earlier tokens belong to processes that are gone.
func newestLaunchURL(text string) (string, bool) {
	lines := strings.Split(text, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if launchURL, ok := launchURLInLine(lines[i]); ok {
			return launchURL, true
		}
	}
	return "", false
}

// launchURLInLine extracts the first loopback launch URL carrying a token from
// one line of captured output. The official announcement is
// "dsh web: http://127.0.0.1:<port>/?token=<token>"
// (packages/bundle/web-app/src/index.ts:241 with the label and URL contributed
// by packages/host/authentication-token/src/index.ts:153-155); a logger may
// prefix the line, so the URL is searched for rather than assumed to start it.
func launchURLInLine(line string) (string, bool) {
	for _, field := range strings.Fields(line) {
		candidate := strings.Trim(field, "\"'`()[]<>,;")
		if !strings.HasPrefix(candidate, "http://") && !strings.HasPrefix(candidate, "https://") {
			continue
		}
		parsed, err := url.Parse(candidate)
		if err != nil || parsed.Host == "" || parsed.User != nil {
			continue
		}
		if !loopbackHost(parsed.Hostname()) {
			continue
		}
		if parsed.Query().Get(launchTokenQuery) == "" {
			continue
		}
		if _, err := origin(parsed.Scheme + "://" + parsed.Host); err != nil {
			continue
		}
		return parsed.String(), true
	}
	return "", false
}

// originFromText returns the origin of a file whose only content is one URL,
// such as a cached origin file. A file with more content is not an origin file.
func originFromText(text string) (string, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "", false
	}
	if strings.ContainsAny(trimmed, "\r\n") {
		return "", false
	}
	found, err := origin(trimmed)
	if err != nil {
		return "", false
	}
	return found, true
}

// originFromCommandLine derives the Host origin from one process command line.
// Both launchers observed on this machine run the Host as
// "... --profile <profile> [--patch <file>] --port <port> --no-open"
// (see the package documentation), so --port is required, --host defaults to the
// composition's 127.0.0.1, and a line that also has --host 0 must be skipped:
// the OS-assigned port is only knowable from the printed URL.
func originFromCommandLine(line string) (string, bool) {
	args, ok := splitCommandLine(line)
	if !ok || len(args) == 0 {
		return "", false
	}
	host := "127.0.0.1"
	port := 0
	hasProfile := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, value, hasValue := strings.Cut(arg, "=")
		next := func() (string, bool) {
			if hasValue {
				return value, true
			}
			if i+1 < len(args) {
				i++
				return args[i], true
			}
			return "", false
		}
		switch name {
		case "--profile":
			if _, ok := next(); ok {
				hasProfile = true
			}
		case "--port":
			raw, ok := next()
			if !ok {
				return "", false
			}
			parsed, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil || parsed < 1 || parsed > 65535 {
				return "", false
			}
			port = parsed
		case "--host":
			raw, ok := next()
			if !ok {
				return "", false
			}
			host = strings.TrimSpace(raw)
		}
	}
	if port == 0 || !hasProfile {
		return "", false
	}
	if !looksLikeDSHHost(args) {
		return "", false
	}
	if !loopbackHost(host) {
		return "", false
	}
	found, err := origin("http://" + net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return "", false
	}
	return found, true
}

// looksLikeDSHHost reports whether args run the DSH entry point: its CLI
// (dsh / dsh.exe / dsh.cmd / dsh.ps1) or lib/bin.js inside an installed core.
func looksLikeDSHHost(args []string) bool {
	for _, arg := range args {
		normalized := strings.ReplaceAll(arg, "\\", "/")
		base := strings.ToLower(filepath.Base(normalized))
		switch base {
		case "dsh", "dsh.exe", "dsh.cmd", "dsh.ps1", "dsh.bat", "bin.js":
			return true
		}
	}
	return false
}

// splitCommandLine splits a command line into arguments, honoring the double
// quotes Windows command lines use around paths with spaces.
func splitCommandLine(line string) ([]string, bool) {
	var (
		args    []string
		current strings.Builder
		quoted  bool
		started bool
	)
	for _, r := range line {
		switch {
		case r == '"':
			quoted = !quoted
			started = true
		case r == '\t' || (r == ' ' && !quoted):
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(r)
			started = true
		}
	}
	if quoted {
		return nil, false
	}
	if started {
		args = append(args, current.String())
	}
	return args, true
}

// DefaultLocations returns the candidate files this machine's launchers write,
// in preference order: a live launch URL first, then a cached origin.
//
// The two log paths are captured Host stdout of the desktop launchers installed
// here: %APPDATA%/dsh-tauri/logs/desktop.log (a Tauri shell) and
// %APPDATA%/dsh-desktop/logs/harness.log (an Electron shell). Both contain the
// official "dsh web: http://127.0.0.1:<port>/?token=..." line, which is the only
// on-disk form a Host credential ever takes. The cached origin file gives an
// origin without a credential. Only existing paths are returned.
func DefaultLocations() []string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(appData, "dsh-tauri", "logs", "desktop.log"),
		filepath.Join(appData, "dsh-desktop", "logs", "harness.log"),
		filepath.Join(appData, "dsh-desktop", "http-cache-origin"),
	}
	existing := make([]string, 0, len(candidates))
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			existing = append(existing, path)
		}
	}
	return existing
}
