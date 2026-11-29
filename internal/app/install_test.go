package app

import (
	"os"
	"path/filepath"
	"testing"
)

// writeRuntimeRoot materialises the only marker discovery trusts.
func writeRuntimeRoot(t *testing.T, dir string) string {
	t.Helper()
	boot := filepath.Join(dir, "node_modules", "@deepseek-ai", "dsh", "lib")
	if err := os.MkdirAll(boot, 0o755); err != nil {
		t.Fatalf("mkdir runtime root: %v", err)
	}
	if err := os.WriteFile(filepath.Join(boot, "profile-boot.js"), []byte("// boot\n"), 0o644); err != nil {
		t.Fatalf("write boot entry: %v", err)
	}
	return dir
}

func TestIsInstalledRuntimeRootRequiresTheBootEntry(t *testing.T) {
	dir := t.TempDir()
	if isInstalledRuntimeRoot(dir) {
		t.Fatal("an empty directory must not pass as an installed runtime")
	}
	if isInstalledRuntimeRoot("") {
		t.Fatal("an empty path must not pass as an installed runtime")
	}
	root := writeRuntimeRoot(t, filepath.Join(dir, "sdk"))
	if !isInstalledRuntimeRoot(root) {
		t.Fatalf("runtime root with a boot entry was rejected: %s", root)
	}
	// The boot entry must be a file: a directory of that name is not executable
	// by Node and must not be accepted.
	fake := filepath.Join(dir, "fake", "node_modules", "@deepseek-ai", "dsh", "lib", "profile-boot.js")
	if err := os.MkdirAll(fake, 0o755); err != nil {
		t.Fatalf("mkdir fake boot entry: %v", err)
	}
	if isInstalledRuntimeRoot(filepath.Join(dir, "fake")) {
		t.Fatal("a directory named profile-boot.js must not be accepted")
	}
}

func TestDiscoverRuntimeUsesTheExplicitEnvironmentRoot(t *testing.T) {
	root := writeRuntimeRoot(t, filepath.Join(t.TempDir(), "explicit"))
	t.Setenv(runtimeRootEnv, root)
	if got := discoverRuntime(t.TempDir()); got != root {
		t.Fatalf("discoverRuntime() = %q, want %q", got, root)
	}
}

func TestDiscoverRuntimeFindsUpdaterInstalledVersionsNewestFirst(t *testing.T) {
	state := t.TempDir()
	old := writeRuntimeRoot(t, filepath.Join(state, "runtimes", "0.9.0"))
	newest := writeRuntimeRoot(t, filepath.Join(state, "runtimes", "0.10.0"))
	// The data directory also holds per-project state under the same parent.
	projectState := filepath.Join(state, "runtimes", "0123456789abcdef0123456789abcdef")
	if err := os.MkdirAll(projectState, 0o755); err != nil {
		t.Fatalf("mkdir project state: %v", err)
	}
	t.Setenv(runtimeRootEnv, "")
	t.Setenv("DSH_TAURI_USER_DATA", "")

	if got := discoverRuntime(state); got != newest {
		t.Fatalf("discoverRuntime() = %q, want newest version %q", got, newest)
	}
	if _, err := os.Stat(old); err != nil {
		t.Fatalf("old runtime should still exist: %v", err)
	}
	if isInstalledRuntimeRoot(projectState) {
		t.Fatal("per-project state directories must not pass as runtimes")
	}
}

func TestDiscoverRuntimeReturnsEmptyWhenNothingInstalled(t *testing.T) {
	t.Setenv(runtimeRootEnv, "")
	t.Setenv("DSH_TAURI_USER_DATA", "")
	if got := discoverRuntime(t.TempDir()); got != "" {
		t.Fatalf("discoverRuntime() = %q, want no runtime", got)
	}
}

func TestRuntimeRootCandidatesOrderExplicitFirst(t *testing.T) {
	explicit := filepath.Join(t.TempDir(), "explicit")
	t.Setenv(runtimeRootEnv, explicit)
	candidates := runtimeRootCandidates("")
	if len(candidates) == 0 || candidates[0] != explicit {
		t.Fatalf("explicit runtime root must come first, got %v", candidates)
	}
}
