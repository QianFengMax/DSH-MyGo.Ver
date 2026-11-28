package dsh

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestNativeRemotionProxy(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	root, err := stageRemotionRuntime(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--test", "--test-isolation=none", "--test-reporter=tap", "native_remotion.test.mjs")
	cmd.Env = append(os.Environ(), "DSH_REMOTION_TEST_MODULE_ROOT="+root)
	output, err := cmd.CombinedOutput()
	t.Logf("%s", output)
	if err != nil {
		t.Fatalf("real vendored Remotion proxy behavior: %v", err)
	}
}

func TestNativeRemotionRuntimeIsEmbeddedAndReused(t *testing.T) {
	directory := t.TempDir()
	root, err := stageRemotionRuntime(directory)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"dsh-remotion/package.json", "dsh-remotion/LICENSE", "dsh-remotion/lib/media-workbench.js", "proper-lockfile/package.json", "fflate/package.json", "@stardustlc/dsh-updates/package.json"} {
		info, err := os.Lstat(filepath.Join(root, "node_modules", filepath.FromSlash(name)))
		if err != nil || !info.Mode().IsRegular() {
			t.Fatalf("missing original package file %s: %v", name, err)
		}
	}
	marker := filepath.Join(root, ".complete")
	before, err := os.Stat(marker)
	if err != nil {
		t.Fatal(err)
	}
	again, err := stageRemotionRuntime(directory)
	if err != nil || again != root {
		t.Fatalf("reuse embedded runtime: %s, %v", again, err)
	}
	after, err := os.Stat(marker)
	if err != nil || !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("unchanged distribution was rewritten")
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if _, err := stageRemotionRuntime(directory); err == nil {
		t.Fatal("accepted incomplete runtime")
	}
}

func TestRemotionStagingRequiresAndPackagesNPM(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows staging uses robocopy")
	}
	shell, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Fatal(err)
	}
	for _, includeNPM := range []bool{false, true} {
		name := "node-only-refused"
		if includeNPM {
			name = "complete-npm-staged"
		}
		t.Run(name, func(t *testing.T) {
			fixture := t.TempDir()
			sdk := filepath.Join(fixture, "sdk")
			node := filepath.Join(fixture, "node", "node.exe")
			destination := filepath.Join(fixture, "bundle")
			put := func(path string, data []byte) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			put(filepath.Join(sdk, "package.json"), []byte("{}"))
			put(filepath.Join(sdk, "node_modules", "@deepseek-ai", "dsh", "package.json"), []byte(`{"version":"fixture"}`))
			put(filepath.Join(sdk, "node_modules", "@deepseek-ai", "dsh", "lib", "profile-boot.js"), []byte("// staging fixture: not an executable SDK"))
			// Staging checks architecture but does not execute the target binary.
			header := make([]byte, 128)
			binary.LittleEndian.PutUint16(header, 0x5a4d)
			binary.LittleEndian.PutUint32(header[60:], 64)
			binary.LittleEndian.PutUint32(header[64:], 0x4550)
			binary.LittleEndian.PutUint16(header[68:], 0x8664)
			put(node, header)
			if includeNPM {
				put(filepath.Join(filepath.Dir(node), "node_modules", "npm", "bin", "npm-cli.js"), []byte("// original selected npm distribution"))
			}
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, shell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", filepath.Join("..", "..", "..", "scripts", "stage-runtime.ps1"), "-RuntimeSource", sdk, "-NodeSource", node, "-Destination", destination, "-Target", "windows-amd64")
			output, err := cmd.CombinedOutput()
			if !includeNPM {
				if err == nil || !strings.Contains(string(output), "requires Node with npm") {
					t.Fatalf("node-only bundle not rejected before copy: %v\n%s", err, output)
				}
				if _, err := os.Stat(destination); !os.IsNotExist(err) {
					t.Fatal("incomplete staging destination was created")
				}
				return
			}
			if err != nil {
				t.Fatalf("stage complete npm distribution: %v\n%s", err, output)
			}
			if _, err := os.Stat(filepath.Join(destination, "node", "bin", "node_modules", "npm", "bin", "npm-cli.js")); err != nil {
				t.Fatal(err)
			}
			metadata, err := os.ReadFile(filepath.Join(destination, "mygo-runtime.json"))
			if err != nil {
				t.Fatal(err)
			}
			var manifest struct{ NPMIncluded bool }
			if err := json.Unmarshal(metadata, &manifest); err != nil || !manifest.NPMIncluded {
				t.Fatalf("missing packaged npm readiness: %s %v", metadata, err)
			}
		})
	}
}
