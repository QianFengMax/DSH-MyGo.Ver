package dsh

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// This starts the installed SDK account provider and the private native bridge.
// All authorization, profile and page traffic stays on a fresh loopback fixture.
func TestInstalledSDKNativePlatformDocuments(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	const grant = "local-platform-fixture-not-a-real-grant"
	const deploymentSecret = "local-platform-fixture-header-secret"
	initRequests := make(chan map[string]string, 1)
	exchanges := make(chan map[string]string, 1)
	pages := make(chan string, 3)
	platform := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		read := func() map[string]string {
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode local authorization request: %v", err)
			}
			return body
		}
		origin := "http://" + r.Host
		var data any
		switch r.URL.Path {
		case "/auth-api/v0/dsh/auth_init":
			initRequests <- read()
			data = map[string]any{"authorize_url": origin + "/dsh/authorize", "authorize_id": "platform-fixture-attempt", "expires_in": 60}
		case "/auth-api/v0/dsh/auth_exchange":
			exchanges <- read()
			data = map[string]any{"token": grant, "authorized_url": origin + "/dsh/authorized"}
		case "/auth-api/v0/users/current":
			data = map[string]any{"id": "platform-fixture-user", "email": "local@example.invalid", "id_profile": map[string]string{"name": "Platform Fixture"}}
		case "/api/v0/users/get_user_summary":
			data = map[string]any{"normal_wallets": []any{}, "bonus_wallets": []any{}}
		case "/auth-api/v0/users/logout":
			data = nil
		case "/usage", "/top_up":
			if r.URL.Query().Get("dist") != "fixture branch&v=1" || len(r.URL.Query()) != 1 {
				t.Error("prepared URL did not preserve only the official dist parameter")
			}
			if r.Header.Get("x-fixture-secret") != deploymentSecret || r.Header.Get("x-client-platform") != "desktop-win" || r.Header.Get("x-client-locale") != "zh_CN" || r.Header.Get("x-client-version") != "fixture-1.2.3" || r.Header.Get("x-client-timezone-offset") != "28800" {
				t.Error("prepared document did not carry deployment and installed SDK client identity headers")
			}
			pages <- r.URL.Path
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<!doctype html><title>Local Platform</title>"))
			return
		default:
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "data": map[string]any{"biz_code": 0, "biz_data": data}})
	}))
	defer platform.Close()

	bootstrap := sdkTestClient(t, ctx, cfg)
	if err := bootstrap.Close(); err != nil {
		t.Fatal(err)
	}
	patchPath := filepath.Join(cfg.StateDir, "profiles", "native-desktop", "cordis.patch.yml")
	patch, err := os.ReadFile(patchPath)
	if err != nil {
		t.Fatal(err)
	}
	patch = append(patch, []byte(fmt.Sprintf("\n- id: deepseek-account\n  config:\n    platformOrigin: %q\n    inferenceOrigin: %q\n    allowLoopbackHttp: true\n    rewriteBrowserOrigin: true\n    embeddedPageDist: %q\n    requestHeaders:\n      x-fixture-secret: %q\n", platform.URL, platform.URL, "fixture branch&v=1", deploymentSecret))...)
	if err := os.WriteFile(patchPath, patch, 0o600); err != nil {
		t.Fatal(err)
	}
	client := sdkTestClient(t, ctx, cfg)
	meta := map[string]any{"version": "fixture-1.2.3", "locale": "zh-CN", "timezoneOffsetSeconds": 28800}
	if _, err := client.PreparePlatform(ctx, "usage", meta); err == nil {
		t.Fatal("signed-out runtime released a Platform document")
	} else {
		sdkRequestError(t, err, "platform/signed-out")
	}
	if _, err := client.PreparePlatform(ctx, "settings", meta); err == nil {
		t.Fatal("unsupported Platform page was accepted")
	} else {
		sdkRequestError(t, err, "platform/bad-request")
	}
	if _, err := client.Call(ctx, "account", "getPlatformSession"); err == nil {
		t.Fatal("ordinary account RPC exposed private Platform credentials")
	} else {
		sdkRequestError(t, err, "native/method-not-allowed")
	}
	state := sdkCall[map[string]any](t, ctx, client, "account", "getState")
	links, _ := state["links"].(map[string]any)
	if links["usageUrl"] != platform.URL+"/usage" {
		t.Fatal("refusing authorization outside the local Platform fixture")
	}
	sdkCall[json.RawMessage](t, ctx, client, "account", "startSignIn", meta)
	var init map[string]string
	select {
	case init = <-initRequests:
	case <-time.After(15 * time.Second):
		t.Fatal("local SDK authorization did not initialize")
	}
	sdkWait(t, func() bool {
		state := sdkCall[map[string]any](t, ctx, client, "account", "getState")
		attempt, _ := state["attempt"].(map[string]any)
		return attempt["phase"] == "waiting-browser"
	}, "local Platform PKCE callback")
	redirect, err := url.Parse(init["redirect_uri"])
	if err != nil || redirect.Scheme != "http" || redirect.Hostname() != "127.0.0.1" || redirect.Path != "/oauth/callback" || init["code_challenge_method"] != "S256" || init["state"] == "" {
		t.Fatal("SDK did not create a local PKCE callback")
	}
	redirect.RawQuery = url.Values{"state": {init["state"]}, "code": {"platform-fixture-code"}}.Encode()
	browser := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := browser.Get(redirect.String())
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusFound {
		t.Fatalf("local SDK callback returned HTTP %d", response.StatusCode)
	}
	select {
	case exchange := <-exchanges:
		digest := sha256.Sum256([]byte(exchange["code_verifier"]))
		if exchange["code"] != "platform-fixture-code" || base64.RawURLEncoding.EncodeToString(digest[:]) != init["code_challenge"] {
			t.Fatal("SDK did not exchange its original PKCE verifier")
		}
	default:
		t.Fatal("local SDK callback did not exchange authorization")
	}
	sdkWait(t, func() bool {
		return sdkCall[map[string]any](t, ctx, client, "account", "getState")["status"] == "credential-stored"
	}, "SDK credential commit")
	sdkCall[json.RawMessage](t, ctx, client, "account", "getProfile", meta)
	prepare := func(page string) PreparedPlatformDocument {
		t.Helper()
		var document PreparedPlatformDocument
		sdkWait(t, func() bool {
			var prepareErr error
			document, prepareErr = client.PreparePlatform(ctx, page, meta)
			if prepareErr != nil {
				var requestErr *RequestError
				if errors.As(prepareErr, &requestErr) && requestErr.Code == "platform/superseded" {
					return false
				}
				t.Fatalf("prepare local Platform document: %v", prepareErr)
			}
			return true
		}, "current Platform document")
		if document.Generation == 0 || document.Origin != platform.URL || document.Token != grant || document.UserID == nil || *document.UserID != "platform-fixture-user" || document.Locale != "zh_CN" {
			t.Fatal("private document omitted the installed SDK account snapshot")
		}
		return document
	}
	usage := prepare("usage")
	topUp := prepare("top-up")
	if topUp.Generation <= usage.Generation {
		t.Fatal("Platform preparation did not advance generation")
	}
	for _, document := range []PreparedPlatformDocument{usage, topUp} {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, document.URL, nil)
		if err != nil {
			t.Fatal("prepared URL is invalid")
		}
		for name, value := range document.Headers {
			request.Header.Set(name, value)
		}
		response, err := browser.Do(request)
		if err != nil {
			t.Fatal("prepared local document could not load")
		}
		_ = response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("prepared local page returned HTTP %d", response.StatusCode)
		}
	}
	for _, want := range []string{"/usage", "/top_up"} {
		select {
		case got := <-pages:
			if got != want {
				t.Fatalf("prepared page path = %s, want %s", got, want)
			}
		default:
			t.Fatal("prepared local page was not requested")
		}
	}
	if err := client.ReleasePlatform(ctx, usage.Generation); err != nil {
		t.Fatal(err)
	}
	sdkCall[json.RawMessage](t, ctx, client, "account", "signOut", meta)
	invalidated := map[uint64]int{}
	deadline := time.NewTimer(15 * time.Second)
	defer deadline.Stop()
	for invalidated[topUp.Generation] == 0 {
		select {
		case event := <-client.Events():
			wire, _ := json.Marshal(event)
			if strings.Contains(string(wire), grant) || strings.Contains(string(wire), deploymentSecret) {
				t.Fatal("private Platform credentials appeared in ordinary events")
			}
			if event.Type == "platform-invalidated" {
				var raw struct {
					Generation uint64 `json:"generation"`
				}
				if err := json.Unmarshal(event.Raw, &raw); err != nil {
					t.Fatal("invalid Platform invalidation event")
				}
				var fields map[string]any
				_ = json.Unmarshal(event.Raw, &fields)
				if len(fields) != 1 {
					t.Fatal("Platform invalidation exposed fields beyond generation")
				}
				invalidated[raw.Generation]++
			}
		case <-deadline.C:
			t.Fatal("SDK sign-out did not invalidate the active Platform document")
		}
	}
	if invalidated[usage.Generation] != 1 || invalidated[topUp.Generation] != 1 {
		t.Fatal("Platform generations were not invalidated exactly once")
	}
	if _, err := client.PreparePlatform(ctx, "usage", meta); err == nil {
		t.Fatal("signed-out SDK still released a private document")
	} else {
		sdkRequestError(t, err, "platform/signed-out")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := client.PreparePlatform(cancelled, "usage", meta); !errors.Is(err, context.Canceled) {
		t.Fatal("already cancelled Platform preparation was dispatched")
	}
	if err := client.ReleasePlatform(cancelled, topUp.Generation); !errors.Is(err, context.Canceled) {
		t.Fatal("already cancelled Platform release was dispatched")
	}
	projectConfig := cfg
	projectConfig.Administration = false
	projectConfig.StateDir = t.TempDir()
	project := sdkTestClient(t, ctx, projectConfig)
	if _, err := project.PreparePlatform(ctx, "usage", meta); err == nil {
		t.Fatal("project runtime released Host-only Platform credentials")
	} else {
		sdkRequestError(t, err, "native/wrong-runtime")
	}
	if err := project.ReleasePlatform(ctx, topUp.Generation); err == nil {
		t.Fatal("project runtime reached the administration Platform service")
	} else {
		sdkRequestError(t, err, "native/wrong-runtime")
	}
}
