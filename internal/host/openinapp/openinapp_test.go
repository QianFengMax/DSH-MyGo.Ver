package openinapp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// The host tests run against an httptest server that answers the official routes
// the way packages/host/open-in-app/src/index.ts and
// packages/host/authentication-token/src/browser-auth.ts answer them: /connect
// mints a Cookie through a 302, the apps route reports ids, and the open route
// validates and acknowledges. No test reaches the network or a real host.

// recordedRequest is one request the fake host received.
type recordedRequest struct {
	method      string
	path        string
	query       url.Values
	cookie      string
	accept      string
	contentType string
	body        string
}

// fakeHost is an httptest server speaking the official answers with
// controllable statuses and payloads.
type fakeHost struct {
	server *httptest.Server

	mu       sync.Mutex
	requests []recordedRequest

	// token is the launch token /connect accepts.
	token string
	// appsStatus and appsBody answer GET /open-in-app/apps.
	appsStatus int
	appsBody   string
	// openStatus and openBody answer POST /open-in-app/open.
	openStatus int
	openBody   string
}

// newFakeHost starts the fixture and stops it when the test ends.
func newFakeHost(t *testing.T) *fakeHost {
	t.Helper()
	host := &fakeHost{
		token:      "launch-token",
		appsStatus: http.StatusOK,
		appsBody:   `{"apps":["vscode","explorer"]}`,
		openStatus: http.StatusOK,
		openBody:   `{"ok":true}`,
	}
	mux := http.NewServeMux()
	mux.HandleFunc(connectPath, func(writer http.ResponseWriter, request *http.Request) {
		host.record(request)
		if request.URL.Query().Get("token") != host.token {
			writer.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(writer, "dsh web authentication required\n")
			return
		}
		http.SetCookie(writer, &http.Cookie{Name: "dsh-auth-fixture", Value: "v1.body.signature", Path: "/"})
		writer.Header().Set("Location", "./api/remote.mux")
		writer.WriteHeader(http.StatusFound)
	})
	mux.HandleFunc(appsPath, func(writer http.ResponseWriter, request *http.Request) {
		host.record(request)
		writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		writer.WriteHeader(host.appsStatus)
		_, _ = io.WriteString(writer, host.appsBody)
	})
	mux.HandleFunc(openPath, func(writer http.ResponseWriter, request *http.Request) {
		host.record(request)
		writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		writer.WriteHeader(host.openStatus)
		_, _ = io.WriteString(writer, host.openBody)
	})
	mux.HandleFunc(iconPrefix, func(writer http.ResponseWriter, request *http.Request) {
		host.record(request)
		writer.Header().Set("Content-Type", "image/png")
		_, _ = writer.Write([]byte("icon-bytes"))
	})
	host.server = httptest.NewServer(mux)
	t.Cleanup(host.server.Close)
	return host
}

// record captures one request for later assertions.
func (h *fakeHost) record(request *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(request.Body, 1<<20))
	entry := recordedRequest{
		method:      request.Method,
		path:        request.URL.Path,
		query:       request.URL.Query(),
		cookie:      request.Header.Get("Cookie"),
		accept:      request.Header.Get("Accept"),
		contentType: request.Header.Get("Content-Type"),
		body:        string(body),
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.requests = append(h.requests, entry)
}

// count reports how many recorded requests used one method and path.
func (h *fakeHost) count(method, path string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	matches := 0
	for _, request := range h.requests {
		if request.method == method && request.path == path {
			matches++
		}
	}
	return matches
}

// last reports the last recorded request for one method and path.
func (h *fakeHost) last(t *testing.T, method, path string) recordedRequest {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	for index := len(h.requests) - 1; index >= 0; index-- {
		if h.requests[index].method == method && h.requests[index].path == path {
			return h.requests[index]
		}
	}
	t.Fatalf("no %s %s request was recorded", method, path)
	return recordedRequest{}
}

func TestHostOpenerListReadsHostOrderAndDropsUnnamedIDs(t *testing.T) {
	host := newFakeHost(t)
	host.appsBody = `{"apps":["vscode","unknown-app","explorer"]}`
	opener := NewHostOpener(host.server.URL+"/", "launch-token")

	apps, err := opener.List(context.Background())
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	want := []App{
		{ID: "vscode", Label: "VS Code", Kind: KindEditor},
		{ID: "explorer", Label: "文件资源管理器", Kind: KindFileManager},
	}
	if !slices.Equal(apps, want) {
		t.Fatalf("List = %+v, want %+v", apps, want)
	}

	// A second read costs one apps request: the credential exchange is per
	// opener, and this opener keeps no catalog cache (the host resolves once).
	if _, err := opener.List(context.Background()); err != nil {
		t.Fatalf("second List failed: %v", err)
	}
	if connects := host.count(http.MethodGet, connectPath); connects != 1 {
		t.Fatalf("credential exchanges = %d, want 1", connects)
	}
	if lists := host.count(http.MethodGet, appsPath); lists != 2 {
		t.Fatalf("apps reads = %d, want 2", lists)
	}
	connect := host.last(t, http.MethodGet, connectPath)
	if got := connect.query.Get("token"); got != "launch-token" {
		t.Fatalf("connect token = %q, want the launch token", got)
	}
	list := host.last(t, http.MethodGet, appsPath)
	if !strings.Contains(list.cookie, "dsh-auth-fixture=") {
		t.Fatalf("apps request cookie = %q, want the exchanged cookie", list.cookie)
	}
	if list.accept != jsonContentType {
		t.Fatalf("apps request accept = %q, want %q", list.accept, jsonContentType)
	}
}

func TestHostOpenerListSkipsTheExchangeWithoutAToken(t *testing.T) {
	host := newFakeHost(t)
	opener := NewHostOpener(host.server.URL, "")

	apps, err := opener.List(context.Background())
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(apps) != 2 {
		t.Fatalf("List returned %d apps, want 2", len(apps))
	}
	if connects := host.count(http.MethodGet, connectPath); connects != 0 {
		t.Fatalf("credential exchanges = %d, want none without a token", connects)
	}
}

func TestHostOpenerReportsRefusedCredential(t *testing.T) {
	host := newFakeHost(t)
	opener := NewHostOpener(host.server.URL, "wrong-token")

	_, err := opener.List(context.Background())
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("List error = %v, want ErrUnauthorized", err)
	}
	var failure *HostError
	if !errors.As(err, &failure) {
		t.Fatalf("List error = %v, want a *HostError", err)
	}
	if failure.Status != http.StatusUnauthorized || failure.Path != connectPath {
		t.Fatalf("failure = %+v, want the 401 credential exchange", failure)
	}
	if reads := host.count(http.MethodGet, appsPath); reads != 0 {
		t.Fatalf("apps reads = %d; a refused exchange must not reach the routes", reads)
	}
}

func TestHostOpenerReportsAMissingCapability(t *testing.T) {
	host := newFakeHost(t)
	host.appsStatus = http.StatusNotFound
	host.appsBody = `{"code":"not-found","message":"no route"}`
	opener := NewHostOpener(host.server.URL, "launch-token")

	_, err := opener.List(context.Background())
	if !errors.Is(err, ErrNotConnected) {
		t.Fatalf("List error = %v, want ErrNotConnected", err)
	}
	var failure *HostError
	if !errors.As(err, &failure) || failure.Status != http.StatusNotFound {
		t.Fatalf("List error = %v, want a 404 HostError", err)
	}
}

func TestHostOpenerRejectsAnUnreadableAppsPayload(t *testing.T) {
	host := newFakeHost(t)
	host.appsBody = `{"apps":"nope"}`
	opener := NewHostOpener(host.server.URL, "launch-token")

	apps, err := opener.List(context.Background())
	if err == nil {
		t.Fatal("List accepted a non-array apps member")
	}
	if apps != nil {
		t.Fatalf("List returned %+v alongside its error", apps)
	}
}

func TestHostOpenerReportsAMissingTokenChannel(t *testing.T) {
	host := newFakeHost(t)
	// A mount the host serves nothing under answers 404 for the exchange route,
	// which means the token channel is absent rather than that a credential was
	// wrong.
	opener := NewHostOpener(host.server.URL+"/no-such-mount", "launch-token")

	_, err := opener.List(context.Background())
	if !errors.Is(err, ErrNotConnected) {
		t.Fatalf("List error = %v, want ErrNotConnected", err)
	}
	var failure *HostError
	if !errors.As(err, &failure) || failure.Path != connectPath || failure.Status != http.StatusNotFound {
		t.Fatalf("List error = %v, want a 404 HostError for %s", err, connectPath)
	}
}

func TestHostOpenerOpenPostsTheOfficialBody(t *testing.T) {
	host := newFakeHost(t)
	opener := NewHostOpener(host.server.URL, "launch-token")
	target := `C:\work\session`

	if err := opener.Open(context.Background(), "vscode", target); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	request := host.last(t, http.MethodPost, openPath)
	if request.contentType != jsonContentType {
		t.Fatalf("open content-type = %q, want %q", request.contentType, jsonContentType)
	}
	var payload struct {
		App  string `json:"app"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(request.body), &payload); err != nil {
		t.Fatalf("open body %q is not the official payload: %v", request.body, err)
	}
	if payload.App != "vscode" || payload.Path != target {
		t.Fatalf("open body = %+v, want app vscode and path %q", payload, target)
	}
	if !strings.Contains(request.cookie, "dsh-auth-fixture=") {
		t.Fatalf("open request cookie = %q, want the exchanged cookie", request.cookie)
	}
}

func TestHostOpenerClassifiesOpenRefusals(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"unknown app", http.StatusBadRequest, `{"code":"bad-request","message":"unknown or unavailable app: none"}`, ErrRejected},
		{"missing directory", http.StatusNotFound, `{"code":"not-found","message":"directory does not exist"}`, ErrTargetNotFound},
		{"oversize body", http.StatusRequestEntityTooLarge, `{"code":"payload-too-large","message":"request body is too large"}`, ErrRejected},
		{"wrong media type", http.StatusUnsupportedMediaType, `{"code":"unsupported-media-type","message":"content-type must be application/json"}`, ErrRejected},
		{"launch failed", http.StatusBadGateway, `{"code":"launch-failed","message":"failed to launch vscode"}`, ErrLaunchFailed},
		{"owner required", http.StatusForbidden, `{"code":"forbidden","message":"owner access required"}`, ErrUnauthorized},
		{"unclassified", http.StatusInternalServerError, `{"code":"internal"}`, nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			host := newFakeHost(t)
			host.openStatus = testCase.status
			host.openBody = testCase.body
			opener := NewHostOpener(host.server.URL, "launch-token")

			err := opener.Open(context.Background(), "vscode", `C:\work`)
			if err == nil {
				t.Fatalf("Open accepted status %d", testCase.status)
			}
			if testCase.want == nil {
				if errors.Is(err, ErrNotConnected) || errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrRejected) ||
					errors.Is(err, ErrLaunchFailed) || errors.Is(err, ErrUnknownApp) ||
					errors.Is(err, ErrInvalidTarget) || errors.Is(err, ErrTargetNotFound) {
					t.Fatalf("Open error = %v, want an unclassified failure", err)
				}
				return
			}
			if !errors.Is(err, testCase.want) {
				t.Fatalf("Open error = %v, want %v", err, testCase.want)
			}
			var failure *HostError
			if !errors.As(err, &failure) {
				t.Fatalf("Open error = %v, want a *HostError", err)
			}
			if failure.Status != testCase.status {
				t.Fatalf("failure status = %d, want %d", failure.Status, testCase.status)
			}
		})
	}
}

func TestHostOpenerReportsAnUnreachableHost(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	unreachable := server.URL
	server.Close()
	opener := NewHostOpener(unreachable, "")

	_, err := opener.List(context.Background())
	if !errors.Is(err, ErrNotConnected) {
		t.Fatalf("List error = %v, want ErrNotConnected", err)
	}
	if err := opener.Open(context.Background(), "vscode", `C:\work`); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("Open error = %v, want ErrNotConnected", err)
	}
}

func TestHostOpenerHonorsContextCancellation(t *testing.T) {
	host := newFakeHost(t)
	opener := NewHostOpener(host.server.URL, "launch-token")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := opener.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("List error = %v, want context.Canceled", err)
	}
}

func TestHostOpenerRequiresAnAbsoluteBaseURL(t *testing.T) {
	opener := NewHostOpener("127.0.0.1:3080", "")
	_, err := opener.List(context.Background())
	if err == nil || !strings.Contains(err.Error(), "base URL") {
		t.Fatalf("List error = %v, want a missing base URL report", err)
	}
}

func TestHostOpenerRoutesKeepAMountPath(t *testing.T) {
	opener := NewHostOpener("http://127.0.0.1:3080/mount/", "")
	for route, want := range map[string]string{
		appsPath:    "/mount/open-in-app/apps",
		openPath:    "/mount/open-in-app/open",
		connectPath: "/mount/connect",
	} {
		endpoint, err := opener.endpoint(route)
		if err != nil {
			t.Fatalf("endpoint(%q) failed: %v", route, err)
		}
		if endpoint.Path != want {
			t.Fatalf("endpoint(%q) path = %q, want %q", route, endpoint.Path, want)
		}
		if endpoint.Host != "127.0.0.1:3080" {
			t.Fatalf("endpoint(%q) host = %q, want the base authority", route, endpoint.Host)
		}
	}
}

func TestUnavailableReportsNotConnected(t *testing.T) {
	var unavailable Unavailable
	ctx := context.Background()

	apps, err := unavailable.List(ctx)
	if apps != nil || !errors.Is(err, ErrNotConnected) {
		t.Fatalf("List = (%+v, %v), want (nil, ErrNotConnected)", apps, err)
	}
	if err := unavailable.Open(ctx, "vscode", `C:\work`); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("Open error = %v, want ErrNotConnected", err)
	}
	// The interface form the shell holds also reports the sentinel.
	var opener Opener = Unavailable{}
	if err := opener.Open(ctx, "explorer", `/`); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("interface Open error = %v, want ErrNotConnected", err)
	}
}

func TestAppDictionaryNamesEveryOfficialID(t *testing.T) {
	if len(appDictionary) != 34 {
		t.Fatalf("dictionary rows = %d, want the official 34 ids", len(appDictionary))
	}
	seen := make(map[string]bool, len(appDictionary))
	for _, definition := range appDictionary {
		if definition.id == "" || definition.label == "" || definition.kind == "" {
			t.Fatalf("incomplete dictionary row: %+v", definition)
		}
		if seen[definition.id] {
			t.Fatalf("duplicate dictionary id %q", definition.id)
		}
		seen[definition.id] = true
		app, ok := appFor(definition.id)
		if !ok || app.Label != definition.label || app.Kind != definition.kind || app.ID != definition.id {
			t.Fatalf("appFor(%q) = (%+v, %v), want the dictionary row", definition.id, app, ok)
		}
	}
	if _, ok := appFor("unknown-app"); ok {
		t.Fatal("appFor named an id outside the dictionary")
	}
}

func TestLocalCatalogNamesOnlyDictionaryIDs(t *testing.T) {
	if len(localCatalog) != 19 {
		t.Fatalf("local catalog rows = %d, want the official 19 Windows entries", len(localCatalog))
	}
	seen := make(map[string]bool, len(localCatalog))
	for _, entry := range localCatalog {
		if seen[entry.id] {
			t.Fatalf("duplicate local catalog id %q", entry.id)
		}
		seen[entry.id] = true
		if _, ok := appFor(entry.id); !ok {
			t.Fatalf("local catalog id %q has no dictionary row", entry.id)
		}
		if len(entry.locators) == 0 {
			t.Fatalf("local catalog id %q declares no launcher source", entry.id)
		}
	}
}

// localFixture is an isolated Windows-like machine: every environment root
// points under one temp directory, and every side effect — the registry read,
// the PATH lookup, and the process start — is a recording stub, so a test never
// runs reg.exe, resolves a real PATH name, or starts a program.
type localFixture struct {
	t    *testing.T
	root string

	// env is the process environment the catalog templates expand against.
	env map[string]string
	// pathLookup answers PATH resolution (locatorCLI).
	pathLookup map[string]string
	// registryDumps answers reg.exe by the root argument it queried.
	registryDumps map[string]string
	// hostCommands records every host command the resolution ran.
	hostCommands []string
	// launches records every launch the opener requested.
	launches []localLaunch
	// launchErrors is consumed one entry per launch, nil meaning success.
	launchErrors []error
}

// newLocalFixture prepares the isolated machine.
func newLocalFixture(t *testing.T) *localFixture {
	t.Helper()
	root := t.TempDir()
	return &localFixture{
		t:             t,
		root:          root,
		pathLookup:    map[string]string{},
		registryDumps: map[string]string{},
		env: map[string]string{
			"LOCALAPPDATA":      filepath.Join(root, "local"),
			"ProgramFiles":      filepath.Join(root, "programs"),
			"ProgramFiles(x86)": filepath.Join(root, "programs86"),
			"SystemRoot":        filepath.Join(root, "windows"),
		},
	}
}

// internals builds the injectable seam closed over this fixture, so a test may
// change the machine between calls.
func (f *localFixture) internals() localInternals {
	return localInternals{
		platform: platformWindows,
		env:      f.env,
		home:     filepath.Join(f.root, "home"),
		runHostCommand: func(_ context.Context, name string, args ...string) (string, error) {
			f.hostCommands = append(f.hostCommands, name+" "+strings.Join(args, " "))
			for root, dump := range f.registryDumps {
				if slices.Contains(args, root) {
					return dump, nil
				}
			}
			return "", errors.New("fixture has no registry dump for this root")
		},
		runLaunch: func(_ context.Context, launch localLaunch) error {
			f.launches = append(f.launches, launch)
			if len(f.launchErrors) == 0 {
				return nil
			}
			err := f.launchErrors[0]
			f.launchErrors = f.launchErrors[1:]
			return err
		},
		resolveExecutable: func(name string) (string, error) {
			if path, ok := f.pathLookup[name]; ok {
				return path, nil
			}
			return "", fs.ErrNotExist
		},
	}
}

// opener builds a LocalOpener over this fixture.
func (f *localFixture) opener() *LocalOpener {
	return newLocalOpener(f.internals())
}

// mkdir creates one directory below the fixture root and returns its path.
func (f *localFixture) mkdir(parts ...string) string {
	f.t.Helper()
	path := filepath.Join(append([]string{f.root}, parts...)...)
	if err := os.MkdirAll(path, 0o755); err != nil {
		f.t.Fatalf("mkdir %s: %v", path, err)
	}
	return path
}

// writeFile creates one file below the fixture root and returns its path.
func (f *localFixture) writeFile(parts ...string) string {
	f.t.Helper()
	path := filepath.Join(append([]string{f.root}, parts...)...)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte("fixture"), 0o644); err != nil {
		f.t.Fatalf("write %s: %v", path, err)
	}
	return path
}

// appIDs projects a list to its ids for order assertions.
func appIDs(apps []App) []string {
	ids := make([]string, len(apps))
	for index, app := range apps {
		ids[index] = app.ID
	}
	return ids
}

// appPathsDump renders one reg.exe /s dump for an App Paths subkey, in the
// localized-default form reg.exe prints.
func appPathsDump(exeName, target string) string {
	return strings.Join([]string{
		`HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\App Paths\` + exeName,
		`    (Default)    REG_SZ    ` + target,
	}, "\r\n")
}

func TestLocalOpenerListsTheResolvedWindowsCatalogOnce(t *testing.T) {
	f := newLocalFixture(t)
	cursor := f.writeFile("cursor", "Cursor.exe")
	f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	f.writeFile("programs", "Git", "git-bash.exe")
	f.pathLookup["wt"] = f.writeFile("bin", "wt.exe")
	f.registryDumps[appPathsRoots[0]] = appPathsDump(`Cursor.exe`, cursor)
	opener := f.opener()

	apps, err := opener.List(context.Background())
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	wantIDs := []string{"explorer", "cursor", "vscode", "windowsterminal", "gitbash"}
	if got := appIDs(apps); !slices.Equal(got, wantIDs) {
		t.Fatalf("List ids = %v, want the catalog order %v", got, wantIDs)
	}
	wantLabels := []string{"文件资源管理器", "Cursor", "VS Code", "Windows Terminal", "Git Bash"}
	for index, app := range apps {
		if app.Label != wantLabels[index] {
			t.Fatalf("%s label = %q, want %q", app.ID, app.Label, wantLabels[index])
		}
	}
	wantKinds := []string{KindFileManager, KindEditor, KindEditor, KindTerminal, KindTerminal}
	for index, app := range apps {
		if app.Kind != wantKinds[index] {
			t.Fatalf("%s kind = %q, want %q", app.ID, app.Kind, wantKinds[index])
		}
	}
	// One pass: two App Paths roots and three Uninstall roots.
	if calls := len(f.hostCommands); calls != 5 {
		t.Fatalf("registry commands = %d (%v), want 5", calls, f.hostCommands)
	}

	// The second read reuses the pass instead of probing again.
	again, err := opener.List(context.Background())
	if err != nil {
		t.Fatalf("second List failed: %v", err)
	}
	if !slices.Equal(again, apps) {
		t.Fatalf("second List = %+v, want the first answer", again)
	}
	if calls := len(f.hostCommands); calls != 5 {
		t.Fatalf("registry commands after a second List = %d, want the one pass", calls)
	}
}

func TestLocalOpenerResolvesNoCatalogOnUnsupportedPlatform(t *testing.T) {
	f := newLocalFixture(t)
	f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	internals := f.internals()
	internals.platform = "freebsd"
	opener := newLocalOpener(internals)

	apps, err := opener.List(context.Background())
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(apps) != 0 {
		t.Fatalf("List = %v, want the empty catalog of a platform with no entries", appIDs(apps))
	}
	if len(f.hostCommands) != 0 {
		t.Fatalf("registry commands = %v, want none off Windows", f.hostCommands)
	}
}

func TestLocalOpenerRejectsTargetsTheOfficialRouteRejects(t *testing.T) {
	f := newLocalFixture(t)
	f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	work := f.mkdir("work")
	file := f.writeFile("work", "notes.txt")
	opener := f.opener()

	cases := []struct {
		name   string
		appID  string
		target string
		want   error
	}{
		{"relative path", "vscode", "work", ErrInvalidTarget},
		{"empty path", "vscode", "", ErrInvalidTarget},
		{"missing directory", "vscode", filepath.Join(work, "missing"), ErrTargetNotFound},
		{"file target", "vscode", file, ErrTargetNotFound},
		{"unknown application", "zed", work, ErrUnknownApp},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := opener.Open(context.Background(), testCase.appID, testCase.target)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("Open(%q) error = %v, want %v", testCase.target, err, testCase.want)
			}
			if len(f.launches) != 0 {
				t.Fatalf("a refused target still launched %+v", f.launches)
			}
		})
	}
}

func TestLocalOpenerAcceptsAnAbsolutePathWithParentReference(t *testing.T) {
	f := newLocalFixture(t)
	code := f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	child := f.mkdir("work", "child")
	// The official open route checks only "absolute" and "stats as a directory";
	// a parent reference is resolved by the operating system, not rejected.
	target := child + string(filepath.Separator) + ".."
	opener := f.opener()

	if err := opener.Open(context.Background(), "vscode", target); err != nil {
		t.Fatalf("Open failed on an absolute directory with a parent reference: %v", err)
	}
	if len(f.launches) != 1 {
		t.Fatalf("launches = %d, want 1", len(f.launches))
	}
	launch := f.launches[0]
	if launch.command != code {
		t.Fatalf("launch command = %q, want the detected executable %q", launch.command, code)
	}
	// The target travels unchanged: the official launcher appends the captured
	// directory and never cleans it.
	if len(launch.args) != 1 || launch.args[0] != target {
		t.Fatalf("launch args = %v, want the unchanged target %q", launch.args, target)
	}
}

func TestLocalOpenerSubstitutesThePathToken(t *testing.T) {
	f := newLocalFixture(t)
	gitBash := f.writeFile("programs", "Git", "git-bash.exe")
	work := f.mkdir("work")

	if err := f.opener().Open(context.Background(), "gitbash", work); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	launch := f.launches[0]
	if launch.command != gitBash {
		t.Fatalf("launch command = %q, want %q", launch.command, gitBash)
	}
	if len(launch.args) != 1 || launch.args[0] != "--cd="+work {
		t.Fatalf("launch args = %v, want the substituted --cd token", launch.args)
	}
}

func TestLocalOpenerResolvesTheNewestVersionedInstall(t *testing.T) {
	f := newLocalFixture(t)
	f.writeFile("local", "GitHubDesktop", "app-3.4.2", "GitHubDesktop.exe")
	f.writeFile("local", "GitHubDesktop", "app-3.4.2", "resources", "app", "cli.js")
	executable := f.writeFile("local", "GitHubDesktop", "app-3.4.10", "GitHubDesktop.exe")
	cli := f.writeFile("local", "GitHubDesktop", "app-3.4.10", "resources", "app", "cli.js")
	work := f.mkdir("work")

	if err := f.opener().Open(context.Background(), "github", work); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	launch := f.launches[0]
	if launch.command != executable {
		t.Fatalf("launch command = %q, want the newest app-3.4.10 executable %q", launch.command, executable)
	}
	wantArgs := []string{cli, "open", work}
	if !slices.Equal(launch.args, wantArgs) {
		t.Fatalf("launch args = %v, want %v", launch.args, wantArgs)
	}
	if !slices.Equal(launch.env, []string{"ELECTRON_RUN_AS_NODE=1"}) {
		t.Fatalf("launch env = %v, want the adapter's ELECTRON_RUN_AS_NODE entry", launch.env)
	}
	if !launch.windowsHide {
		t.Fatal("the GitHub Desktop adapter must hide its CLI process window")
	}
}

func TestLocalOpenerDropsAStaleLauncherAfterOneRefresh(t *testing.T) {
	f := newLocalFixture(t)
	code := f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	work := f.mkdir("work")
	opener := f.opener()
	if _, err := opener.List(context.Background()); err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if err := os.Remove(code); err != nil {
		t.Fatalf("remove %s: %v", code, err)
	}
	f.launchErrors = []error{fs.ErrNotExist}
	err := opener.Open(context.Background(), "vscode", work)
	if !errors.Is(err, ErrLaunchFailed) {
		t.Fatalf("Open error = %v, want ErrLaunchFailed after the refresh proves nothing", err)
	}
	if len(f.launches) != 1 {
		t.Fatalf("launch attempts = %d, want the one stale attempt", len(f.launches))
	}
	apps, err := opener.List(context.Background())
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if slices.Contains(appIDs(apps), "vscode") {
		t.Fatalf("List still offers vscode after its executable vanished: %v", appIDs(apps))
	}
}

func TestLocalOpenerRetriesOnceAfterARefresh(t *testing.T) {
	f := newLocalFixture(t)
	f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	work := f.mkdir("work")
	// The first launch finds the executable gone; the refresh proves it again,
	// and the retry succeeds.
	f.launchErrors = []error{fs.ErrNotExist}

	if err := f.opener().Open(context.Background(), "vscode", work); err != nil {
		t.Fatalf("Open failed after the refresh: %v", err)
	}
	if len(f.launches) != 2 {
		t.Fatalf("launch attempts = %d, want the stale attempt and its retry", len(f.launches))
	}
}

func TestLocalOpenerHonorsACancelledContext(t *testing.T) {
	f := newLocalFixture(t)
	f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	work := f.mkdir("work")
	opener := f.opener()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := opener.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("List error = %v, want context.Canceled", err)
	}
	if err := opener.Open(ctx, "vscode", work); !errors.Is(err, context.Canceled) {
		t.Fatalf("Open error = %v, want context.Canceled", err)
	}
	if len(f.launches) != 0 {
		t.Fatalf("a cancelled call still launched %+v", f.launches)
	}
}

func TestLocalOpenerReportsALaunchFailure(t *testing.T) {
	f := newLocalFixture(t)
	f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	work := f.mkdir("work")
	f.launchErrors = []error{errors.New("spawn denied")}

	err := f.opener().Open(context.Background(), "vscode", work)
	if !errors.Is(err, ErrLaunchFailed) {
		t.Fatalf("Open error = %v, want ErrLaunchFailed", err)
	}
	if !strings.Contains(err.Error(), "spawn denied") {
		t.Fatalf("Open error = %v, want the launcher's failure", err)
	}
}

func TestLocalOpenerShellOpenHandsExplorerAFileURI(t *testing.T) {
	f := newLocalFixture(t)
	work := f.mkdir("work")

	if err := f.opener().Open(context.Background(), "explorer", work); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	launch := f.launches[0]
	if launch.command != "explorer.exe" {
		t.Fatalf("launch command = %q, want explorer.exe", launch.command)
	}
	if len(launch.args) != 1 || !strings.HasPrefix(launch.args[0], "file:///") {
		t.Fatalf("launch args = %v, want one file URI target", launch.args)
	}
	if strings.ContainsAny(launch.args[0], ",=") {
		t.Fatalf("explorer target %q still carries an unescaped field separator", launch.args[0])
	}
}

func TestExplorerTargetEscapesFieldSeparatorsAndKeepsNonASCII(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{"drive path", `C:\work`, "file:///C:/work"},
		{"field separators", `C:\work,a=b`, "file:///C:/work%2Ca%3Db"},
		{"non-ASCII", `C:\工作\x`, "file:///C:/工作/x"},
		{"space", `C:\work dir\x`, "file:///C:/work%20dir/x"},
		{"UNC", `\\server\share\dir`, "file://server/share/dir"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := explorerTarget(testCase.path); got != testCase.want {
				t.Fatalf("explorerTarget(%q) = %q, want %q", testCase.path, got, testCase.want)
			}
		})
	}
}

func TestParseRegistryDumpReadsTheLocalizedDefaultMarker(t *testing.T) {
	dump := strings.Join([]string{
		`HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\App Paths\Code.exe`,
		`    (默认)    REG_SZ    C:\Apps\Code.exe`,
		``,
		`HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\App Paths\Cursor.exe`,
		`    (Default)    REG_EXPAND_SZ    %LOCALAPPDATA%\Programs\cursor\Cursor.exe`,
		`    Publisher    REG_SZ    Example`,
	}, "\r\n")

	keys := parseRegistryDump(dump)
	if len(keys) != 2 {
		t.Fatalf("parsed keys = %d, want 2", len(keys))
	}
	if got := keys[0].values["(Default)"]; got != `C:\Apps\Code.exe` {
		t.Fatalf("localized default value = %q, want the data column", got)
	}
	if got := keys[1].values["(Default)"]; got != `%LOCALAPPDATA%\Programs\cursor\Cursor.exe` {
		t.Fatalf("expand-string default value = %q", got)
	}
	if got := keys[1].values["Publisher"]; got != "Example" {
		t.Fatalf("named value = %q, want Example", got)
	}
}

func TestRecordLauncherVerifiesTheExecutableAnInstallRecordProves(t *testing.T) {
	f := newLocalFixture(t)
	executable := f.writeFile("install", "App", "app.exe")
	f.env["APPINSTALL"] = filepath.Dir(executable)

	launcher, ok := recordLauncher(
		installRecord{displayName: "App", installLocation: `"%APPINSTALL%"`}, "app.exe", f.env)
	if !ok || launcher != executable {
		t.Fatalf("recordLauncher(InstallLocation) = (%q, %v), want %q", launcher, ok, executable)
	}

	launcher, ok = recordLauncher(
		installRecord{displayName: "App", displayIcon: `"` + executable + `",0`}, "", f.env)
	if !ok || launcher != executable {
		t.Fatalf("recordLauncher(DisplayIcon) = (%q, %v), want %q", launcher, ok, executable)
	}

	if _, ok := recordLauncher(installRecord{displayName: "App", displayIcon: `C:\missing\app.exe`}, "", f.env); ok {
		t.Fatal("recordLauncher proved an executable that is not on disk")
	}
}

func TestExpandCandidateReportsUnsetVariables(t *testing.T) {
	env := map[string]string{"LOCALAPPDATA": `C:\Users\me\AppData\Local`}
	home := `C:\Users\me`

	if path, ok := expandCandidate("${NOPE}/x", env, home); ok || path != "" {
		t.Fatalf("expandCandidate with an unset variable = (%q, %v), want nothing", path, ok)
	}
	if path, ok := expandCandidate("${localappdata}/Programs/x", env, home); !ok ||
		path != filepath.Join(`C:\Users\me\AppData\Local`, "Programs", "x") {
		t.Fatalf("expandCandidate with a case-insensitive name = (%q, %v)", path, ok)
	}
	if path, ok := expandCandidate("~/tool/x", env, home); !ok || path != filepath.Join(home, "tool/x") {
		t.Fatalf("expandCandidate with a home prefix = (%q, %v)", path, ok)
	}
}

func TestChildEnvScrubsCredentialsAndHarnessNames(t *testing.T) {
	t.Setenv("DSH_TEST_SECRET_TOKEN", "do-not-leak")
	t.Setenv("OPENINAPP_TEST_PASSWORD", "hidden")
	t.Setenv("OPENINAPP_TEST_KEY", "hidden")
	t.Setenv("OPENINAPP_TEST_PLAIN", "kept")
	t.Setenv("ELECTRON_RUN_AS_NODE", "1")

	env := childEnv([]string{"ELECTRON_RUN_AS_NODE=1"})
	joined := strings.Join(env, "\n")
	for _, banned := range []string{"DSH_TEST_SECRET_TOKEN", "OPENINAPP_TEST_PASSWORD", "OPENINAPP_TEST_KEY", "do-not-leak"} {
		if strings.Contains(joined, banned) {
			t.Fatalf("child environment still carries %q", banned)
		}
	}
	if !strings.Contains(joined, "OPENINAPP_TEST_PLAIN=kept") {
		t.Fatal("child environment dropped an ordinary variable")
	}
	// The parent's ELECTRON_RUN_AS_NODE is filtered; the adapter's explicit one
	// is the only copy.
	if copies := strings.Count(joined, "ELECTRON_RUN_AS_NODE="); copies != 1 {
		t.Fatalf("ELECTRON_RUN_AS_NODE entries = %d, want only the adapter's", copies)
	}
	if !envHasName(env, "PATH") {
		t.Fatal("child environment dropped PATH")
	}
}

// envHasName reports one environment entry by name, case-insensitively.
func envHasName(env []string, name string) bool {
	for _, entry := range env {
		entryName, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(entryName, name) {
			return true
		}
	}
	return false
}

func TestNewLocalOpenerIsUsable(t *testing.T) {
	opener := NewLocalOpener()
	if opener == nil || opener.internals.resolveExecutable == nil || opener.internals.runLaunch == nil {
		t.Fatal("NewLocalOpener returned an incomplete opener")
	}
	if opener.internals.platform == "" {
		t.Fatal("NewLocalOpener did not record the host platform")
	}
}

func TestHostOpenerReadsAnIcon(t *testing.T) {
	host := newFakeHost(t)
	opener := NewHostOpener(host.server.URL, "launch-token")
	icon, err := opener.Icon(context.Background(), "vscode")
	if err != nil {
		t.Fatalf("Icon() error = %v", err)
	}
	if string(icon.Bytes) != "icon-bytes" || icon.ContentType != "image/png" {
		t.Fatalf("Icon() = %q, %q", icon.Bytes, icon.ContentType)
	}
	if host.count(http.MethodGet, iconPrefix+"vscode") != 1 {
		t.Fatalf("icon route was not requested: %+v", host.requests)
	}
}

func TestLaunchProcessReportsAnEarlyFailure(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the launch watch test uses cmd.exe")
	}
	err := launchProcess(context.Background(), localLaunch{command: "cmd.exe", args: []string{"/c", "exit", "1"}})
	if err == nil {
		t.Fatal("a launcher that exits 1 was reported as a successful handoff")
	}
}

func TestLaunchProcessKeepsADetachedApplication(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the launch watch test uses cmd.exe")
	}
	err := launchProcess(context.Background(), localLaunch{command: "cmd.exe", args: []string{"/c", "ping -n 3 127.0.0.1 >nul"}})
	if err != nil {
		t.Fatalf("a still-running application was reported as failed: %v", err)
	}
}
