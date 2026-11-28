package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultDataDirOutsideInstallation(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "Program Files", "DSH-MyGo.exe")
	got, err := defaultDataDirForExecutable(exe)
	if err != nil {
		t.Fatal(err)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(base, "DSH-MyGo") {
		t.Fatalf("installed data directory = %q", got)
	}
}

func TestPortableDataRequiresExistingDataOrMarker(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "DSH-MyGo.exe")
	if err := os.WriteFile(filepath.Join(dir, "dsh-mygo-portable"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := defaultDataDirForExecutable(exe)
	if err != nil || got != filepath.Join(dir, dataDirName) {
		t.Fatalf("portable = %q, %v", got, err)
	}
}

func TestResolveStateDirPrefersExplicitFlag(t *testing.T) {
	explicit := filepath.Join(t.TempDir(), "custom-state")
	t.Setenv(envDataDir, filepath.Join(t.TempDir(), "env-state"))
	got, err := resolveStateDir(explicit)
	if err != nil {
		t.Fatalf("resolveStateDir: %v", err)
	}
	absolute, err := filepath.Abs(explicit)
	if err != nil {
		t.Fatalf("Abs: %v", err)
	}
	if got != absolute {
		t.Fatalf("resolveStateDir = %q, want %q", got, absolute)
	}
	if info, err := os.Stat(got); err != nil || !info.IsDir() {
		t.Fatalf("state directory was not created: %v", err)
	}
}

func TestResolveStateDirUsesEnvironmentWhenNoFlag(t *testing.T) {
	envDir := filepath.Join(t.TempDir(), "env-state")
	t.Setenv(envDataDir, envDir)
	got, err := resolveStateDir("")
	if err != nil {
		t.Fatalf("resolveStateDir: %v", err)
	}
	absolute, err := filepath.Abs(envDir)
	if err != nil {
		t.Fatalf("Abs: %v", err)
	}
	if got != absolute {
		t.Fatalf("resolveStateDir = %q, want %q", got, absolute)
	}
}

func TestStartupLogPathSitsInsideDataDirectory(t *testing.T) {
	state := t.TempDir()
	if got, want := startupLogPath(state), filepath.Join(state, "logs", "startup-error.log"); got != want {
		t.Fatalf("startupLogPath = %q, want %q", got, want)
	}
	if startupLogPath("") != "" {
		t.Fatal("startupLogPath(\"\") should be empty")
	}
}
