package app

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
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

// runtimeRootEnv points an unpackaged build (a source checkout, a portable
// archive, or a package that does not ship a bundled runtime) at an installed
// DSH SDK root. It is the only ambient override; nothing here reads credentials.
const runtimeRootEnv = "DSH_MYGO_RUNTIME_ROOT"

// runtimeBootEntry is the file the host executes. Its presence, not the mere
// existence of a directory, is what makes a root an installed DSH project.
var runtimeBootEntry = []string{"node_modules", "@deepseek-ai", "dsh", "lib", "profile-boot.js"}

// isInstalledRuntimeRoot reports whether dir looks like an installed DSH project.
func isInstalledRuntimeRoot(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	parts := append([]string{dir}, runtimeBootEntry...)
	info, err := os.Stat(filepath.Join(parts...))
	return err == nil && !info.IsDir()
}

// runtimeRootCandidates lists every location an installed runtime is known to
// live in, in precedence order: explicit configuration, the layouts a packaged
// app produces, then the versioned runtimes the in-app updater writes into the
// data directory. Discovery failing on a location costs one stat, not an error.
func runtimeRootCandidates(stateDir string) []string {
	var candidates []string
	add := func(dirs ...string) {
		for _, dir := range dirs {
			if strings.TrimSpace(dir) != "" {
				candidates = append(candidates, dir)
			}
		}
	}

	add(os.Getenv(runtimeRootEnv))
	if base := os.Getenv("DSH_TAURI_USER_DATA"); base != "" {
		add(filepath.Join(base, "dependencies", "dsh"), filepath.Join(base, "dependencies"))
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		add(
			filepath.Join(dir, "runtime"),
			filepath.Join(dir, "..", "Resources", "runtime"),
			filepath.Join(dir, "runtime", "primary-runtime", "dependencies"),
			filepath.Join(dir, "..", "Resources", "runtime", "primary-runtime", "dependencies"),
			// A portable archive may carry the SDK beside the binary.
			filepath.Join(dir, "dsh"),
			filepath.Join(dir, "sdk"),
		)
		if drive := filepath.VolumeName(exe); drive != "" {
			add(filepath.Join(drive+string(os.PathSeparator), "DSH-Tauri-data", "dependencies"))
		}
	}
	// Runtimes installed by the in-app updater live under the data directory.
	// Before this, they were reachable only through a saved preference, so a
	// profile that lost that preference could not start an already installed SDK.
	if stateDir != "" {
		add(versionedRuntimeRoots(filepath.Join(stateDir, "runtimes"))...)
	}
	return candidates
}

// versionedRuntimeRoots returns versioned installations newest-first so an
// upgraded runtime wins over the one it replaced. The directory also holds the
// per-project state directories whose names are hex digests; those simply are
// not runtime roots and get filtered by isInstalledRuntimeRoot.
func versionedRuntimeRoots(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	// Version order, not byte order: "0.10.0" is newer than "0.9.0" even though
	// it sorts before it as a plain string.
	sort.Slice(names, func(i, j int) bool { return compareVersions(names[i], names[j]) > 0 })
	roots := make([]string, 0, len(names))
	for _, name := range names {
		roots = append(roots, filepath.Join(dir, name))
	}
	return roots
}

// compareVersions orders dotted version directory names numerically, returning
// a positive number when a is newer than b. Non-numeric segments fall back to a
// plain string comparison so unusual names still get a stable order.
func compareVersions(a, b string) int {
	as := strings.Split(strings.TrimPrefix(a, "v"), ".")
	bs := strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		ai, aerr := strconv.Atoi(as[i])
		bi, berr := strconv.Atoi(bs[i])
		if aerr == nil && berr == nil {
			if ai != bi {
				return ai - bi
			}
			continue
		}
		if cmp := strings.Compare(as[i], bs[i]); cmp != 0 {
			return cmp
		}
	}
	switch {
	case len(as) < len(bs):
		return -1
	case len(as) > len(bs):
		return 1
	}
	return 0
}

// discoverRuntime looks only for the installed package, never for credentials or
// the old client's DSH_HOME. An explicit -runtime always takes precedence.
func discoverRuntime(stateDir string) string {
	for _, dir := range runtimeRootCandidates(stateDir) {
		if isInstalledRuntimeRoot(dir) {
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
