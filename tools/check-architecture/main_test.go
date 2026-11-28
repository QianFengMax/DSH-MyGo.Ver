package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDependencyDirections(t *testing.T) {
	for _, test := range []struct {
		source, target string
		blocked        bool
	}{
		{"cmd/dsh-mygo/main.go", "dsh-mygo/internal/app", false},
		{"internal/app/view.go", "dsh-mygo/internal/features/conversation/trajectory", false},
		{"internal/features/conversation/trajectory/log.go", "dsh-mygo/internal/app", true},
		{"internal/core/sessionstate/state.go", "github.com/egoist/mygo/ui", true},
		{"internal/core/sessionstate/state.go", "dsh-mygo/internal/host/dsh", true},
		{"internal/core/sessionstate/state_test.go", "dsh-mygo/internal/core/sessionstate", false},
		{"internal/platform/process/attributes_windows.go", "syscall", false},
		{"internal/platform/process/attributes_other.go", "dsh-mygo/internal/features/sidebar/sidebarfiles", true},
		{"internal/ui/widgets/code.go", "dsh-mygo/internal/host/dsh", true},
		{"internal/host/dsh/client.go", "dsh-mygo/internal/plugins/nativeplugin", true},
		{"internal/plugins/nativeplugin/engine.go", "dsh-mygo/internal/features/plugins/recommendations", true},
		{"internal/plugins/nativeplugin/engine.go", "dsh-mygo/internal/host/dsh", false},
		{"internal/ui/artwork/icons.go", "dsh-mygo/assets", false},
	} {
		t.Run(test.source+"->"+test.target, func(t *testing.T) {
			if reason := importViolation(test.source, test.target); (reason != "") != test.blocked {
				t.Fatalf("blocked=%v, want %v; reason=%q", reason != "", test.blocked, reason)
			}
		})
	}
}

// Run the actual scanner against a valid temporary tree and deliberate
// regressions. The negative controls prove new directories and build-tagged
// source files are inspected instead of silently making the gate pass.
func TestScannerRejectsMisplacedFilesAndInactiveReverseImports(t *testing.T) {
	root := t.TempDir()
	for _, directory := range []string{"cmd", "internal/core/state", "packages", "assets", "testdata", "tools", "scripts"} {
		if err := os.MkdirAll(filepath.Join(root, directory), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("internal/core/state/state.go", "package state\nimport \"strings\"\n")
	if err := check(root); err != nil {
		t.Fatalf("valid tree rejected: %v", err)
	}
	write("main.go", "package main\n")
	if err := check(root); err == nil || !strings.Contains(err.Error(), "main.go:") {
		t.Fatalf("root file escaped gate: %v", err)
	}
	if err := os.Remove(filepath.Join(root, "main.go")); err != nil {
		t.Fatal(err)
	}
	write("internal/core/state/state_plan9.go", "//go:build plan9\n\npackage state\nimport \"dsh-mygo/internal/app\"\n")
	if err := check(root); err == nil || !strings.Contains(err.Error(), "state_plan9.go -> dsh-mygo/internal/app") {
		t.Fatalf("inactive reverse import escaped gate: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "unreviewed", "package"), 0700); err != nil {
		t.Fatal(err)
	}
	write("unreviewed/package/state.go", "package state\nimport \"strings\"\n")
	if err := check(root); err == nil || !strings.Contains(err.Error(), "unreviewed/package/state.go: Go files belong in") {
		t.Fatalf("a new top-level source directory escaped gate: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "internal", "unreviewed"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := check(root); err == nil || !strings.Contains(err.Error(), "internal/unreviewed: unknown architectural family") {
		t.Fatalf("a new internal family escaped gate: %v", err)
	}
}
