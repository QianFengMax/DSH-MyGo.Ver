package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func runtimeStateDir(state, project string) string {
	project = filepath.Clean(project)
	if runtime.GOOS == "windows" {
		project = strings.ToLower(project)
	}
	digest := sha256.Sum256([]byte(project))
	return filepath.Join(state, "runtimes", hex.EncodeToString(digest[:16]))
}

// discoverRuntime looks only for the installed package, never for credentials or
// the old client's DSH_HOME. An explicit --runtime always takes precedence.
func discoverRuntime() string {
	var candidates []string
	if base := os.Getenv("DSH_TAURI_USER_DATA"); base != "" {
		candidates = append(candidates, filepath.Join(base, "dependencies", "dsh"))
	}
	var dependencies []string
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(dir, "runtime"), filepath.Join(dir, "..", "Resources", "runtime"))
		if drive := filepath.VolumeName(exe); drive != "" {
			dependencies = append(dependencies, filepath.Join(drive+string(os.PathSeparator), "DSH-Tauri-data", "dependencies"))
		}
	}
	if base := os.Getenv("DSH_TAURI_USER_DATA"); base != "" {
		dependencies = append(dependencies, filepath.Join(base, "dependencies"))
	}
	// The installed package keeps versioned siblings next to the plain "dsh"
	// entry, which may itself be an archive rather than a directory.
	for _, dir := range dependencies {
		candidates = append(candidates, dir, filepath.Join(dir, "dsh"))
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() && strings.HasPrefix(entry.Name(), "dsh-") {
				candidates = append(candidates, filepath.Join(dir, entry.Name()))
			}
		}
	}
	for _, dir := range candidates {
		boot := filepath.Join(dir, "node_modules", "@deepseek-ai", "dsh", "lib", "profile-boot.js")
		if info, err := os.Stat(boot); err == nil && !info.IsDir() {
			return dir
		}
	}
	return ""
}

func (a *desktop) activate() {
	if a.window.IsMinimized() {
		a.window.Restore()
	}
	a.window.Show()
	a.window.Focus()
}
