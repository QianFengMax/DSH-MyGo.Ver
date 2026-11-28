package app

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

func TestReleaseDiagnosticPendingThenSaved(t *testing.T) {
	state := t.TempDir()
	release := make(chan struct{})
	report := beginHostDiagnostic(func() (string, error) {
		<-release
		return writeHostDiagnostic(state, "project", "SDK", "node", errors.New("original failure"))
	})
	report.wait(0)
	pending := report.snapshot()
	text, buttons := hostRecoveryPresentation("original failure", "en", pending)
	if !pending.pending || !strings.Contains(text, nativeDesktopText("en", "reportPending")) || len(buttons) != 4 {
		t.Fatalf("pending presentation: %s / %v", text, buttons)
	}
	close(release)
	<-report.done
	saved := report.snapshot()
	if saved.pending || saved.err != nil || saved.path == "" {
		t.Fatalf("saved state: %+v", saved)
	}
	data, err := os.ReadFile(saved.path)
	if err != nil || !strings.Contains(string(data), "original failure") {
		t.Fatalf("report: %s / %v", data, err)
	}
	text, buttons = hostRecoveryPresentation("listen EADDRINUSE: port busy", "en", saved)
	if !strings.Contains(text, nativeDesktopText("en", "startupAddressInUse")) || len(buttons) != 3 || strings.Contains(strings.Join(buttons, " "), "Disable third-party") {
		t.Fatalf("port conflict: %s / %v", text, buttons)
	}
	_, buttons = hostRecoveryPresentation("failure", "en", hostDiagnosticStatus{err: os.ErrPermission})
	if len(buttons) != 3 {
		t.Fatalf("unavailable report action: %v", buttons)
	}
}

func TestReleaseDiagnosticsRetainNewestAndLeaveOtherFiles(t *testing.T) {
	state := t.TempDir()
	dir := filepath.Join(appLogDir(state), "diagnostics")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 13; i++ {
		path := filepath.Join(dir, fmt.Sprintf("host-%d.json", 100+i))
		if err := os.WriteFile(path, []byte("report"), 0600); err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(int64(i), 0)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	other := filepath.Join(dir, "host-personal.json")
	if err := os.WriteFile(other, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "host-1.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := pruneHostDiagnostics(state, 10); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 13; i++ {
		_, err := os.Stat(filepath.Join(dir, fmt.Sprintf("host-%d.json", 100+i)))
		if i < 3 && !os.IsNotExist(err) || i >= 3 && err != nil {
			t.Fatalf("report %d: %v", i, err)
		}
	}
	if data, err := os.ReadFile(other); err != nil || string(data) != "keep" {
		t.Fatalf("unrelated report: %s / %v", data, err)
	}
	if info, err := os.Stat(filepath.Join(dir, "host-1.json")); err != nil || !info.IsDir() {
		t.Fatalf("unrelated directory changed: %v", err)
	}
}

func TestReleaseLateQuitCannotOverrideUpdateOrRecovery(t *testing.T) {
	var window windowChrome
	if !window.ordinaryQuitCurrent(0) {
		t.Fatal("ordinary quit initially blocked")
	}
	first := window.beginExclusiveQuit()
	if window.ordinaryQuitCurrent(0) {
		t.Fatal("late quit survived update ownership")
	}
	second := window.beginExclusiveQuit()
	window.releaseExclusiveQuit(first)
	if window.ordinaryQuitCurrent(second) {
		t.Fatal("old update released recovery ownership")
	}
	window.releaseExclusiveQuit(second)
	if !window.ordinaryQuitCurrent(second) || window.ordinaryQuitCurrent(0) {
		t.Fatal("new quit decision did not replace stale decision")
	}
	for _, idle := range []bool{true, false} {
		q := &quitConfirmation{available: true}
		q.inspect = func() (quitInspection, error) {
			if idle {
				q.dispose()
			}
			return quitInspection{ActiveTasks: !idle}, nil
		}
		q.show = func(quitPrompt) bool { q.dispose(); return true }
		if q.confirm() {
			t.Fatalf("disposed quit accepted (idle=%v)", idle)
		}
	}
}

func TestReleaseStartupDiagnosticHonorsConfiguredDataAndWriteFailure(t *testing.T) {
	state := t.TempDir()
	t.Setenv(envDataDir, state)
	if got := startupReportStateDir(); got != state {
		t.Fatalf("startup directory = %q", got)
	}
	path, err := writeStartupDiagnostic(state, "startup failed")
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "startup failed\n" {
		t.Fatalf("startup report: %s / %v", data, err)
	}
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if path, err := writeStartupDiagnostic(blocked, "failure"); err == nil || path != "" {
		t.Fatalf("false saved report: %q / %v", path, err)
	}
}

func TestReleaseUpdateScheduleLongIntervalUsesMatchingDefaultCap(t *testing.T) {
	t.Setenv("DSH_MYGO_UPDATE_CHECK_INTERVAL_MS", "7200000")
	t.Setenv("DSH_MYGO_UPDATE_CHECK_MAX_BACKOFF_MS", "")
	config, err := resolveAppUpdateSchedule()
	if err != nil || config.maxBackoff != 2*time.Hour {
		t.Fatalf("long interval: %+v / %v", config, err)
	}
}

func TestReleaseUpdateDialogUsesAllDesktopLanguages(t *testing.T) {
	for _, locale := range []string{"en", "zh-CN", "ja", "es", "fr", "de", "ru", "pt"} {
		t.Run(locale, func(t *testing.T) {
			a := &desktop{}
			a.settings.locale = locale
			a.appUpdate = appUpdateState{show: true, version: "1.2.3", downloading: true, downloaded: 1024}
			view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.appUpdateDialog(c) }, 640, 420)
			view.SetLocale(locale)
			if !view.HasText(nativeDesktopText(locale, "updateDownloadInProgress") + " · 1 KB") {
				t.Fatalf("download locale missing: %v", view.Texts())
			}
		})
	}
}

func TestReleaseManifestRejectsForeignAndUnsafeArtifacts(t *testing.T) {
	for _, tc := range []struct{ name, field, value string }{
		{"foreign product", "product", "DeepSeek Harness"}, {"path version", "version", "../escape"}, {"missing hash", "sha256", ""}, {"invalid URL", "url", "file:///tmp/update"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				manifest := map[string]string{"product": desktopProductName, "version": "1.2.3", "url": "https://example.invalid/DSH-MyGo.exe", "sha256": strings.Repeat("a", 64)}
				manifest[tc.field] = tc.value
				_ = json.NewEncoder(w).Encode(manifest)
			}))
			defer server.Close()
			if _, err := fetchAppUpdateManifest(context.Background(), server.URL); err == nil {
				t.Fatal("invalid release accepted")
			}
		})
	}
}

func TestReleaseStagedRuntimeBootsWithoutGlobalNode(t *testing.T) {
	root := os.Getenv("DSH_MYGO_TEST_STAGED_RUNTIME")
	if root == "" {
		t.Skip("set DSH_MYGO_TEST_STAGED_RUNTIME to a staged Windows SDK root")
	}
	t.Setenv("PATH", filepath.Join(os.Getenv("SystemRoot"), "System32"))
	node := filepath.Join(root, "node", "bin", "node.exe")
	state, project := t.TempDir(), t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: root, NodePath: node, StateDir: state, ManagementStateDir: filepath.Join(state, "admin"), WorkingDirectory: project})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	}()
	inspected, err := client.InspectQuit(ctx)
	if err != nil || inspected.ActiveTasks || inspected.ScheduledTasks {
		t.Fatalf("fresh packaged Host inspection: %+v / %v", inspected, err)
	}
	session, err := client.Create(ctx, project)
	if err != nil || session.ID == "" {
		t.Fatalf("packaged Host session: %+v / %v", session, err)
	}
	t.Logf("real packaged Host boot and Session create passed: %s", root)
}

func TestReleaseBundleExtractionRejectsTraversalLinksAndDuplicates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mode  os.FileMode
		paths []string
	}{
		{"parent", 0644, []string{"../escape"}}, {"backslash", 0644, []string{"dir" + string(rune(92)) + "escape"}}, {"alternate stream", 0644, []string{"name:stream"}}, {"symlink", os.ModeSymlink | 0777, []string{"link"}}, {"duplicate", 0644, []string{"same", "same"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buffer bytes.Buffer
			archive := zip.NewWriter(&buffer)
			for _, name := range tc.paths {
				header := &zip.FileHeader{Name: name}
				header.SetMode(tc.mode)
				file, err := archive.CreateHeader(header)
				if err != nil {
					t.Fatal(err)
				}
				_, _ = file.Write([]byte("payload"))
			}
			if err := archive.Close(); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "bundle.zip")
			if err := os.WriteFile(path, buffer.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			dest := t.TempDir()
			if err := extractAppBundle(path, dest); err == nil {
				t.Fatal("unsafe archive accepted")
			}
		})
	}
}

func releaseFixtureBundle(t *testing.T, root, marker string) {
	t.Helper()
	fixture := os.Getenv("DSH_MYGO_TEST_RELEASE_FIXTURE")
	staged := os.Getenv("DSH_MYGO_TEST_STAGED_RUNTIME")
	if fixture == "" || staged == "" {
		t.Skip("release fixture and staged SDK are required")
	}
	runtimeRoot := filepath.Join(root, "runtime")
	for _, dir := range []string{root, filepath.Join(runtimeRoot, "node", "bin"), filepath.Join(runtimeRoot, "node_modules", "@deepseek-ai", "dsh", "lib")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := copyFileContents(fixture, filepath.Join(root, "DSH-MyGo.exe")); err != nil {
		t.Fatal(err)
	}
	node := filepath.Join(runtimeRoot, "node", "bin", "node.exe")
	if err := os.Link(filepath.Join(staged, "node", "bin", "node.exe"), node); err != nil {
		if err := copyFileContents(filepath.Join(staged, "node", "bin", "node.exe"), node); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"package.json", filepath.Join("node_modules", "@deepseek-ai", "dsh", "lib", "profile-boot.js")} {
		data, err := os.ReadFile(filepath.Join(staged, path))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(runtimeRoot, path), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	metadata, err := json.Marshal(map[string]string{"product": desktopProductName, "target": "windows-amd64", "runtimeVersion": marker})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runtimeRoot, "mygo-runtime.json"), metadata, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runtimeRoot, "marker.txt"), []byte(marker), 0644); err != nil {
		t.Fatal(err)
	}
}

func releaseFixturePlan(t *testing.T) *appBundleUpdatePlan {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("Windows packaging fixture")
	}
	parent := t.TempDir()
	root := filepath.Join(parent, "installed")
	stage, err := os.MkdirTemp(parent, ".DSH-MyGo-update-")
	if err != nil {
		t.Fatal(err)
	}
	releaseFixtureBundle(t, root, "old")
	releaseFixtureBundle(t, stage, "new")
	return &appBundleUpdatePlan{Product: desktopProductName, Target: "windows-amd64", Version: "1.2.3", ParentPID: os.Getpid(), Root: root, Stage: stage, Prepared: stage, Backup: root + ".previous-" + filepath.Base(stage)}
}

func TestReleaseBundleReplacesWholeRuntimeAndRollsBack(t *testing.T) {
	plan := releaseFixturePlan(t)
	dataDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dataDir, "session.json"), []byte("user data"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := applyAppBundleUpdate(plan); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(plan.Root, "runtime", "marker.txt")); err != nil || string(data) != "new" {
		t.Fatalf("new runtime not installed: %s / %v", data, err)
	}
	if err := rollbackAppBundleUpdate(plan); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(plan.Root, "runtime", "marker.txt")); err != nil || string(data) != "old" {
		t.Fatalf("old runtime not restored: %s / %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(dataDir, "session.json")); err != nil || string(data) != "user data" {
		t.Fatalf("user data changed: %s / %v", data, err)
	}
	if err := os.Remove(filepath.Join(plan.Prepared, "runtime", "mygo-runtime.json")); err != nil {
		t.Fatal(err)
	}
	if err := applyAppBundleUpdate(plan); err == nil {
		t.Fatal("incomplete runtime installed")
	}
	if data, err := os.ReadFile(filepath.Join(plan.Root, "runtime", "marker.txt")); err != nil || string(data) != "old" {
		t.Fatalf("failed update changed installed runtime: %s / %v", data, err)
	}
}

func TestReleaseRealHelperWaitsThenReplacesAndRelaunches(t *testing.T) {
	helper := os.Getenv("DSH_MYGO_TEST_UPDATE_HELPER")
	if helper == "" {
		t.Skip("set DSH_MYGO_TEST_UPDATE_HELPER to the built desktop binary")
	}
	plan := releaseFixturePlan(t)
	gate := filepath.Join(t.TempDir(), "release")
	held := exec.Command(os.Getenv("DSH_MYGO_TEST_RELEASE_FIXTURE"), "--hold", gate)
	held.SysProcAttr = hiddenCommandAttr()
	if err := held.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.Process.Kill(); _, _ = held.Process.Wait() }()
	plan.ParentPID = held.Process.Pid
	plan.WorkingDirectory = filepath.Dir(gate)
	marker := filepath.Join(filepath.Dir(gate), "restarted")
	plan.Args = []string{"--marker", marker}
	plan.ResultPath = filepath.Join(filepath.Dir(gate), "result.json")
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(gate), "plan.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(helper, "--dsh-mygo-update-helper", path)
	command.SysProcAttr = hiddenCommandAttr()
	var output bytes.Buffer
	command.Stdout, command.Stderr = &output, &output
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = command.Process.Kill() }()
	waitForReleaseFile(t, path+".ready")
	if data, err := os.ReadFile(filepath.Join(plan.Root, "runtime", "marker.txt")); err != nil || string(data) != "old" {
		t.Fatalf("helper installed before parent exit: %s / %v", data, err)
	}
	if err := os.WriteFile(gate, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := held.Wait(); err != nil {
		t.Fatal(err)
	}
	if err := command.Wait(); err != nil {
		t.Fatalf("real helper failed: %v / %s", err, output.String())
	}
	waitForReleaseFile(t, marker)
	data, err = os.ReadFile(plan.ResultPath)
	var result struct{ Installed bool }
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &result); err != nil || !result.Installed {
		t.Fatalf("helper result: %s / %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(plan.Root, "runtime", "marker.txt")); err != nil || string(data) != "new" {
		t.Fatalf("real helper did not replace runtime: %s / %v", data, err)
	}
}

func waitForReleaseFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.NewTimer(30 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		select {
		case <-deadline.C:
			t.Fatalf("file was never produced: %s", path)
		case <-tick.C:
		}
	}
}
