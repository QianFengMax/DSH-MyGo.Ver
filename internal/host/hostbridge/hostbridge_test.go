package hostbridge_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"dsh-mygo/internal/host/hostbridge"
)

// emptyEnv is a LookupEnv that reports no DSH_MYGO_HOST_* override.
func emptyEnv(string) (string, bool) { return "", false }

// envMap builds a LookupEnv over a fixed table.
func envMap(values map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		value, ok := values[name]
		return value, ok
	}
}

// writeFixture writes one temporary candidate file.
func writeFixture(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write fixture %s: %v", name, err)
	}
	return path
}

// mintHost serves the official launch-token mint: GET "/?token=<token>" answers
// 303 with Set-Cookie and Location "./", and any other token answers 401. Every
// token it saw is recorded.
type mintHost struct {
	URL string

	mu     sync.Mutex
	seen   []string
	server *http.Server
}

// newMintHost starts a mint host that accepts exactly token.
func newMintHost(t *testing.T, token string) *mintHost {
	t.Helper()
	host := &mintHost{}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		host.mu.Lock()
		host.seen = append(host.seen, r.URL.Query().Get("token"))
		host.mu.Unlock()
		if r.URL.Query().Get("token") != token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "dsh-auth-test", Value: "payload", Path: "/"})
		w.Header().Set("Location", "./")
		w.WriteHeader(http.StatusSeeOther)
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	host.server = &http.Server{Handler: mux}
	host.URL = "http://" + listener.Addr().String()
	go func() { _ = host.server.Serve(listener) }()
	t.Cleanup(func() { _ = host.server.Close() })
	return host
}

// tokens returns a snapshot of the tokens this host was asked for.
func (h *mintHost) tokens() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.seen...)
}

func TestCookieHeaderForms(t *testing.T) {
	cases := []struct{ name, token, want string }{
		{"desktop secret", "abcDEF-_123", "dsh-desktop-session=abcDEF-_123"},
		{"complete cookie", "dsh-auth-x=v1", "dsh-auth-x=v1"},
		{"multi pair cookie", "dsh-auth-x=v1; other=2", "dsh-auth-x=v1; other=2"},
		{"trimmed secret", "  secret-value  ", "dsh-desktop-session=secret-value"},
		{"single pair", "a=b", "a=b"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := hostbridge.CookieHeader(test.token); got != test.want {
				t.Fatalf("CookieHeader(%q) = %q, want %q", test.token, got, test.want)
			}
		})
	}
}

func TestDiscoverNoHost(t *testing.T) {
	endpoint, err := hostbridge.Discover(context.Background(), hostbridge.Config{LookupEnv: emptyEnv})
	if !errors.Is(err, hostbridge.ErrNoHost) {
		t.Fatalf("err = %v, want ErrNoHost", err)
	}
	if errors.Is(err, hostbridge.ErrNoCredential) {
		t.Fatalf("err = %v, must not classify as ErrNoCredential", err)
	}
	if endpoint != (hostbridge.Endpoint{}) {
		t.Fatalf("endpoint = %+v, want zero", endpoint)
	}
}

func TestDiscoverEnvironmentOverridesFilesAndCommandLines(t *testing.T) {
	host := newMintHost(t, "from-file")
	fixture := writeFixture(t, "captured.log", "dsh web: "+host.URL+"/?token=from-file\n")
	cfg := hostbridge.Config{
		Files: []string{fixture},
		CommandLines: []string{
			`"node" "C:\core\node_modules\@deepseek-ai\dsh\lib\bin.js" --profile web --port 3999 --no-open`,
		},
		LookupEnv: envMap(map[string]string{
			hostbridge.EnvHostURL:   "http://127.0.0.1:3080",
			hostbridge.EnvHostToken: "env-secret",
		}),
	}
	endpoint, err := hostbridge.Discover(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	want := hostbridge.Endpoint{
		BaseURL: "http://127.0.0.1:3080",
		Cookie:  "dsh-desktop-session=env-secret",
		Token:   "env-secret",
	}
	if endpoint != want {
		t.Fatalf("endpoint = %+v, want %+v", endpoint, want)
	}
	if tokens := host.tokens(); len(tokens) != 0 {
		t.Fatalf("the file candidate was exchanged (%v) although the environment named the host", tokens)
	}
}

func TestDiscoverEnvironmentCookieWinsOverToken(t *testing.T) {
	endpoint, err := hostbridge.Discover(context.Background(), hostbridge.Config{
		LookupEnv: envMap(map[string]string{
			hostbridge.EnvHostURL:    "http://127.0.0.1:3081/",
			hostbridge.EnvHostCookie: "dsh-auth-abc=v2-payload",
			hostbridge.EnvHostToken:  "ignored-secret",
		}),
	})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if endpoint.BaseURL != "http://127.0.0.1:3081" {
		t.Fatalf("BaseURL = %q, want normalized origin", endpoint.BaseURL)
	}
	if endpoint.Cookie != "dsh-auth-abc=v2-payload" {
		t.Fatalf("Cookie = %q, want the supplied header verbatim", endpoint.Cookie)
	}
	if endpoint.Token != "" {
		t.Fatalf("Token = %q, want empty for a complete Cookie header", endpoint.Token)
	}
}

func TestDiscoverEnvironmentURLWithoutCredential(t *testing.T) {
	cfg := hostbridge.Config{LookupEnv: envMap(map[string]string{
		hostbridge.EnvHostURL: "http://127.0.0.1:3080",
	})}
	if _, err := hostbridge.Discover(context.Background(), cfg); !errors.Is(err, hostbridge.ErrNoCredential) {
		t.Fatalf("err = %v, want ErrNoCredential", err)
	} else if errors.Is(err, hostbridge.ErrNoHost) {
		t.Fatalf("err = %v, must not classify as ErrNoHost", err)
	}
	cfg.AllowMissingCredential = true
	endpoint, err := hostbridge.Discover(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Discover with AllowMissingCredential: %v", err)
	}
	if endpoint.BaseURL != "http://127.0.0.1:3080" || endpoint.Cookie != "" {
		t.Fatalf("endpoint = %+v, want origin only", endpoint)
	}
}

func TestDiscoverLaunchURLFromCapturedLog(t *testing.T) {
	host := newMintHost(t, "launch-token")
	fixture := writeFixture(t, "desktop.log",
		"2026-11-03 21:26:00.000Z  INFO main::service::workflow::launch: Harness process spawned and registered: pid=1, attempt=1\n"+
			"2026-11-03 21:27:45.936Z  INFO dsh: dsh web: "+host.URL+"/?token=launch-token\n")
	endpoint, err := hostbridge.Discover(context.Background(), hostbridge.Config{
		Files:     []string{fixture},
		LookupEnv: emptyEnv,
	})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if endpoint.BaseURL != host.URL {
		t.Fatalf("BaseURL = %q, want %q", endpoint.BaseURL, host.URL)
	}
	if endpoint.Token != "launch-token" {
		t.Fatalf("Token = %q, want the launch token", endpoint.Token)
	}
	if endpoint.Cookie != "dsh-auth-test=payload" {
		t.Fatalf("Cookie = %q, want the minted cookie pair", endpoint.Cookie)
	}
}

func TestDiscoverUsesNewestLaunchLine(t *testing.T) {
	host := newMintHost(t, "new-token")
	fixture := writeFixture(t, "harness.log",
		"[stdout] dsh web: "+host.URL+"/?token=old-token\n"+
			"[stdout] dsh web: "+host.URL+"/?token=new-token\n")
	endpoint, err := hostbridge.Discover(context.Background(), hostbridge.Config{
		Files:     []string{fixture},
		LookupEnv: emptyEnv,
	})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if endpoint.Token != "new-token" {
		t.Fatalf("Token = %q, want new-token", endpoint.Token)
	}
	for _, token := range host.tokens() {
		if token == "old-token" {
			t.Fatalf("the stale token was exchanged: %v", host.tokens())
		}
	}
}

func TestDiscoverStaleLaunchURLIsNoHost(t *testing.T) {
	fixture := writeFixture(t, "desktop.log", "dsh web: "+unusedLoopbackURL(t)+"/?token=gone\n")
	endpoint, err := hostbridge.Discover(context.Background(), hostbridge.Config{
		Files:     []string{fixture},
		LookupEnv: emptyEnv,
	})
	if !errors.Is(err, hostbridge.ErrNoHost) {
		t.Fatalf("err = %v, want ErrNoHost for a captured URL whose Host is gone", err)
	}
	if endpoint != (hostbridge.Endpoint{}) {
		t.Fatalf("endpoint = %+v, want zero", endpoint)
	}
}

// unusedLoopbackURL returns a loopback origin nothing listens on.
func unusedLoopbackURL(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return "http://" + address
}

func TestDiscoverCachedOriginNeedsCredential(t *testing.T) {
	fixture := writeFixture(t, "http-cache-origin", "http://127.0.0.1:43129")
	cfg := hostbridge.Config{Files: []string{fixture}, LookupEnv: emptyEnv}
	if _, err := hostbridge.Discover(context.Background(), cfg); !errors.Is(err, hostbridge.ErrNoCredential) {
		t.Fatalf("err = %v, want ErrNoCredential", err)
	}
	cfg.AllowMissingCredential = true
	endpoint, err := hostbridge.Discover(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if endpoint.BaseURL != "http://127.0.0.1:43129" || endpoint.Cookie != "" || endpoint.Token != "" {
		t.Fatalf("endpoint = %+v, want the cached origin only", endpoint)
	}
}

func TestDiscoverCommandLines(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
	}{
		{
			"captured log owner line",
			`"node"  "C:\Users\me\AppData\Roaming\dsh-tauri\dependencies\dsh\deepseek-harness-pkg-windows.asar\node_modules\@deepseek-ai\dsh\lib\bin.js" --profile web --port 3081 --no-open`,
			"http://127.0.0.1:3081",
		},
		{
			"explicit loopback host",
			`node bin.js --profile desktop --host 127.0.0.1 --port 3082 --no-open`,
			"http://127.0.0.1:3082",
		},
		{
			"equals form",
			`dsh --profile=web --port=3083 --no-open`,
			"http://127.0.0.1:3083",
		},
		{
			"patch overlay between profile and port",
			`dsh --profile desktop --patch C:\patches\a.yml --port 3084 --no-open`,
			"http://127.0.0.1:3084",
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			endpoint, err := hostbridge.Discover(context.Background(), hostbridge.Config{
				CommandLines: []string{test.line},
				// A command line carries no credential.
				AllowMissingCredential: true,
				LookupEnv:              emptyEnv,
			})
			if err != nil {
				t.Fatalf("Discover: %v", err)
			}
			if endpoint.BaseURL != test.want {
				t.Fatalf("BaseURL = %q, want %q", endpoint.BaseURL, test.want)
			}
		})
	}
}

func TestDiscoverRejectsUnusableCommandLines(t *testing.T) {
	lines := []string{
		// OS-assigned port: the real port is only knowable from the printed URL.
		`dsh --profile web --port 0 --no-open`,
		// Not the DSH entry point.
		`python -m http.server --profile web --port 8000`,
		// Not loopback.
		`dsh --profile web --host 10.0.0.7 --port 3080 --no-open`,
		// No profile.
		`dsh --port 3080`,
	}
	if _, err := hostbridge.Discover(context.Background(), hostbridge.Config{
		CommandLines:           lines,
		AllowMissingCredential: true,
		LookupEnv:              emptyEnv,
	}); !errors.Is(err, hostbridge.ErrNoHost) {
		t.Fatalf("err = %v, want ErrNoHost", err)
	}
}

func TestLaunchEnvironmentOverrideDoesNotSpawn(t *testing.T) {
	endpoint, err := hostbridge.Launch(context.Background(), hostbridge.LaunchConfig{
		Command: filepath.Join(t.TempDir(), "does-not-exist"),
		LookupEnv: envMap(map[string]string{
			hostbridge.EnvHostURL:   "http://127.0.0.1:3080",
			hostbridge.EnvHostToken: "env-secret",
		}),
	})
	if err != nil {
		t.Fatalf("Launch: %v", err)
	}
	if endpoint.BaseURL != "http://127.0.0.1:3080" || endpoint.Cookie != "dsh-desktop-session=env-secret" {
		t.Fatalf("endpoint = %+v, want the environment endpoint", endpoint)
	}
}

func TestLaunchAnnouncesAndAdmits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	endpoint, err := hostbridge.Launch(ctx, hostbridge.LaunchConfig{
		Command: os.Args[0],
		Args:    []string{"-test.run=TestHostHelperProcess", "--"},
		Env: []string{
			"HOSTBRIDGE_HELPER=serve",
			"HOSTBRIDGE_HELPER_TOKEN=helper-launch-token",
		},
		Timeout:   60 * time.Second,
		LookupEnv: emptyEnv,
	})
	if err != nil {
		t.Fatalf("Launch: %v", err)
	}
	if !strings.HasPrefix(endpoint.BaseURL, "http://127.0.0.1:") {
		t.Fatalf("BaseURL = %q, want a loopback origin", endpoint.BaseURL)
	}
	if endpoint.Token != "helper-launch-token" {
		t.Fatalf("Token = %q, want the announced launch token", endpoint.Token)
	}
	if endpoint.Cookie != "dsh-auth-helper=payload" {
		t.Fatalf("Cookie = %q, want the minted cookie pair", endpoint.Cookie)
	}
}

func TestLaunchTimeoutIsDistinguishable(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	_, err := hostbridge.Launch(ctx, hostbridge.LaunchConfig{
		Command:   os.Args[0],
		Args:      []string{"-test.run=TestHostHelperProcess", "--"},
		Env:       []string{"HOSTBRIDGE_HELPER=silent"},
		Timeout:   500 * time.Millisecond,
		LookupEnv: emptyEnv,
	})
	if !errors.Is(err, hostbridge.ErrLaunchTimeout) {
		t.Fatalf("err = %v, want ErrLaunchTimeout", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want it to wrap context.DeadlineExceeded", err)
	}
	if errors.Is(err, hostbridge.ErrLaunch) {
		t.Fatalf("err = %v, must not classify as ErrLaunch", err)
	}
}

func TestLaunchExitBeforeReady(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	_, err := hostbridge.Launch(ctx, hostbridge.LaunchConfig{
		Command:   os.Args[0],
		Args:      []string{"-test.run=TestHostHelperProcess", "--"},
		Env:       []string{"HOSTBRIDGE_HELPER=exit"},
		Timeout:   30 * time.Second,
		LookupEnv: emptyEnv,
	})
	if !errors.Is(err, hostbridge.ErrLaunch) {
		t.Fatalf("err = %v, want ErrLaunch", err)
	}
	if errors.Is(err, hostbridge.ErrLaunchTimeout) {
		t.Fatalf("err = %v, must not classify as ErrLaunchTimeout", err)
	}
}

// TestHostHelperProcess is the stand-in Host Launch drives: the test binary
// re-executed as a child. Its mode comes from HOSTBRIDGE_HELPER.
func TestHostHelperProcess(t *testing.T) {
	mode := os.Getenv("HOSTBRIDGE_HELPER")
	if mode == "" {
		t.Skip("helper process only; driven by TestLaunch*")
	}
	token := os.Getenv("HOSTBRIDGE_HELPER_TOKEN")
	if token == "" {
		token = "helper-token"
	}
	switch mode {
	case "serve":
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Fprintln(os.Stderr, "helper listen:", err)
			os.Exit(2)
		}
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("token") != token {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "dsh-auth-helper", Value: "payload", Path: "/"})
			w.Header().Set("Location", "./")
			w.WriteHeader(http.StatusSeeOther)
		})
		fmt.Fprintf(os.Stdout, "dsh web: http://%s/?token=%s\n", listener.Addr().String(), token)
		if err := http.Serve(listener, handler); err != nil {
			fmt.Fprintln(os.Stderr, "helper serve:", err)
			os.Exit(2)
		}
	case "silent":
		time.Sleep(30 * time.Second)
	case "exit":
		fmt.Fprintln(os.Stderr, "helper exiting before readiness")
		os.Exit(3)
	default:
		fmt.Fprintln(os.Stderr, "unknown helper mode", mode)
		os.Exit(2)
	}
}
