package openinapp

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// platformWindows is the one platform the local catalog declares, matching the
// win32 specs of packages/host/open-in-app/src/catalog.ts.
const platformWindows = "windows"

// localAppSpec is one catalog entry's Windows launcher sources, tried in order;
// the first locator that yields an artifact this host actually holds wins.
type localAppSpec struct {
	id       string
	locators []locator
}

// locatorKind names one way to derive a verified launcher, following the
// official locator union. The kinds the win32 specs never use (a macOS .app
// bundle, Xcode, an XDG desktop entry) are absent.
type locatorKind uint8

const (
	// locatorShellOpen is the OS shell's open verb (the file managers).
	locatorShellOpen locatorKind = iota
	// locatorCLI resolves a PATH name in process (PATH and PATHEXT).
	locatorCLI
	// locatorFile takes the first existing file candidate.
	locatorFile
	// locatorScan picks the newest matching versioned install directory.
	locatorScan
	// locatorAppPaths reads the Windows App Paths registry keys.
	locatorAppPaths
	// locatorInstallRecord reads a Windows Uninstall record and verifies the
	// executable it points at.
	locatorInstallRecord
	// locatorGitHubDesktop resolves GitHub Desktop's versioned executable and
	// its packaged CLI together.
	locatorGitHubDesktop
)

// locator is one launcher source. The fields a kind does not use stay zero.
type locator struct {
	kind              locatorKind
	name              string   // locatorCLI: PATH name
	candidates        []string // locatorFile: candidate templates
	root              string   // locatorScan, locatorGitHubDesktop: install root template
	namePrefix        string   // locatorScan: versioned directory prefix
	relativeLauncher  string   // locatorScan, locatorInstallRecord: launcher under the directory
	exe               string   // locatorAppPaths: registered executable name
	displayNamePrefix string   // locatorInstallRecord: DisplayName prefix
	args              []string // launch argv, may carry {path}
}

// shellOpenLocator launches through the OS shell's open verb.
var shellOpenLocator = locator{kind: locatorShellOpen}

func cliLocator(name string, args ...string) locator {
	return locator{kind: locatorCLI, name: name, args: args}
}

func fileLocator(candidates []string, args ...string) locator {
	return locator{kind: locatorFile, candidates: candidates, args: args}
}

func appPathsLocator(exe string, args ...string) locator {
	return locator{kind: locatorAppPaths, exe: exe, args: args}
}

func installRecordLocator(displayNamePrefix, relativeLauncher string, args ...string) locator {
	return locator{kind: locatorInstallRecord, displayNamePrefix: displayNamePrefix,
		relativeLauncher: relativeLauncher, args: args}
}

func scanLocator(root, namePrefix, relativeLauncher string) locator {
	return locator{kind: locatorScan, root: root, namePrefix: namePrefix, relativeLauncher: relativeLauncher}
}

func githubDesktopLocator(root string) locator {
	return locator{kind: locatorGitHubDesktop, root: root}
}

// jetBrainsApp is one JetBrains product: the newest versioned
// %ProgramFiles%\JetBrains install or a verified Uninstall record, both
// launching bin\<winExe> (jetBrains in catalog.ts, which also declares the macOS
// and Linux sources this implementation does not cover).
func jetBrainsApp(id, productName, winExe string) localAppSpec {
	return localAppSpec{id: id, locators: []locator{
		scanLocator("${ProgramFiles}/JetBrains", productName, "bin/"+winExe),
		installRecordLocator(productName, "bin/"+winExe),
	}}
}

// localCatalog is the official catalog's Windows subset in menu order. Entries
// whose specs declare no win32 source (Finder, Xcode, Zed, Sourcetree, Tower,
// GitKraken, SmartGit, Ghostty, Warp, iTerm2, kitty, Terminal, GNOME Terminal,
// Konsole, and the Linux file manager) are absent, exactly as specFor makes them
// unresolvable on Windows.
var localCatalog = []localAppSpec{
	{id: "explorer", locators: []locator{shellOpenLocator}},
	{id: "cursor", locators: []locator{
		appPathsLocator("Cursor.exe"),
		installRecordLocator("Cursor", ""),
		fileLocator([]string{"${LOCALAPPDATA}/Programs/cursor/Cursor.exe"}),
	}},
	{id: "vscode", locators: []locator{
		appPathsLocator("Code.exe"),
		installRecordLocator("Microsoft Visual Studio Code", "Code.exe"),
		fileLocator([]string{
			"${LOCALAPPDATA}/Programs/Microsoft VS Code/Code.exe",
			"${ProgramFiles}/Microsoft VS Code/Code.exe",
		}),
	}},
	{id: "vscodeinsiders", locators: []locator{
		appPathsLocator("Code - Insiders.exe"),
		installRecordLocator("Microsoft Visual Studio Code Insiders", "Code - Insiders.exe"),
		fileLocator([]string{"${LOCALAPPDATA}/Programs/Microsoft VS Code Insiders/Code - Insiders.exe"}),
	}},
	{id: "windsurf", locators: []locator{
		appPathsLocator("Windsurf.exe"),
		installRecordLocator("Windsurf", ""),
		fileLocator([]string{"${LOCALAPPDATA}/Programs/Windsurf/Windsurf.exe"}),
	}},
	{id: "sublimetext", locators: []locator{
		appPathsLocator("sublime_text.exe"),
		installRecordLocator("Sublime Text", ""),
		fileLocator([]string{"${ProgramFiles}/Sublime Text/sublime_text.exe"}),
	}},
	{id: "androidstudio", locators: []locator{
		installRecordLocator("Android Studio", "bin/studio64.exe"),
		fileLocator([]string{"${ProgramFiles}/Android/Android Studio/bin/studio64.exe"}),
	}},
	jetBrainsApp("intellij", "IntelliJ IDEA", "idea64.exe"),
	jetBrainsApp("pycharm", "PyCharm", "pycharm64.exe"),
	jetBrainsApp("webstorm", "WebStorm", "webstorm64.exe"),
	jetBrainsApp("phpstorm", "PhpStorm", "phpstorm64.exe"),
	jetBrainsApp("goland", "GoLand", "goland64.exe"),
	jetBrainsApp("rider", "Rider", "rider64.exe"),
	jetBrainsApp("rustrover", "RustRover", "rustrover64.exe"),
	{id: "fork", locators: []locator{
		installRecordLocator("Fork", ""),
		fileLocator([]string{"${LOCALAPPDATA}/Fork/Fork.exe"}),
	}},
	{id: "github", locators: []locator{githubDesktopLocator("${LOCALAPPDATA}/GitHubDesktop")}},
	{id: "sublimemerge", locators: []locator{
		appPathsLocator("sublime_merge.exe"),
		installRecordLocator("Sublime Merge", ""),
		fileLocator([]string{"${ProgramFiles}/Sublime Merge/sublime_merge.exe"}),
	}},
	{id: "windowsterminal", locators: []locator{cliLocator("wt", "-d")}},
	{id: "gitbash", locators: []locator{
		// Git for Windows registers as "Git version <x.y.z>"; the bare "Git"
		// prefix would also match "GitHub Desktop".
		installRecordLocator("Git version", "git-bash.exe", "--cd="+pathToken),
		fileLocator([]string{"${ProgramFiles}/Git/git-bash.exe"}, "--cd="+pathToken),
	}},
}

// localCatalogByID indexes the catalog for the refresh path.
var localCatalogByID = func() map[string]localAppSpec {
	byID := make(map[string]localAppSpec, len(localCatalog))
	for _, entry := range localCatalog {
		byID[entry.id] = entry
	}
	return byID
}()

// localEntry looks one catalog entry up by id.
func localEntry(id string) (localAppSpec, bool) {
	entry, ok := localCatalogByID[id]
	return entry, ok
}

// locate resolves one entry's locator chain.
func (o *LocalOpener) locate(ctx context.Context, entry localAppSpec, registry *registryReader) (localLaunch, bool) {
	if o.internals.platform == platformDarwin {
		return o.locateMac(ctx, entry)
	}
	for _, source := range entry.locators {
		if launch, found := o.locateOne(ctx, source, registry); found {
			if launch.shellOpen {
				launch.iconPath, _ = expandCandidate("${SystemRoot}/explorer.exe", o.internals.env, o.internals.home)
			} else {
				launch.iconPath = launch.command
			}
			return launch, true
		}
	}
	return localLaunch{}, false
}

// locateOne resolves one locator to a verified launcher.
func (o *LocalOpener) locateOne(ctx context.Context, source locator, registry *registryReader) (localLaunch, bool) {
	switch source.kind {
	case locatorShellOpen:
		return localLaunch{shellOpen: true}, true
	case locatorCLI:
		found, err := o.internals.resolveExecutable(source.name)
		if err != nil || found == "" {
			// A PATH name that does not resolve has exactly one meaning here:
			// unavailable.
			return localLaunch{}, false
		}
		return localLaunch{command: found, args: source.args}, true
	case locatorFile:
		for _, candidate := range source.candidates {
			path, ok := expandCandidate(candidate, o.internals.env, o.internals.home)
			if ok && isFile(path) {
				return localLaunch{command: path, args: source.args}, true
			}
		}
		return localLaunch{}, false
	case locatorScan:
		root, ok := expandCandidate(source.root, o.internals.env, o.internals.home)
		if !ok {
			return localLaunch{}, false
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			return localLaunch{}, false
		}
		versions := make([]string, 0, len(entries))
		for _, entry := range entries {
			if entry.IsDir() && strings.HasPrefix(entry.Name(), source.namePrefix) {
				versions = append(versions, entry.Name())
			}
		}
		sortNewestFirst(versions)
		for _, version := range versions {
			launcher := filepath.Join(root, version, filepath.FromSlash(source.relativeLauncher))
			if isFile(launcher) {
				return localLaunch{command: launcher, args: source.args}, true
			}
		}
		return localLaunch{}, false
	case locatorAppPaths:
		view := registry.get(ctx)
		target, known := view.appPaths[strings.ToLower(source.exe)]
		if !known || !isFile(target) {
			return localLaunch{}, false
		}
		return localLaunch{command: target, args: source.args}, true
	case locatorInstallRecord:
		view := registry.get(ctx)
		for _, record := range view.installRecords {
			if !strings.HasPrefix(record.displayName, source.displayNamePrefix) {
				continue
			}
			launcher, ok := recordLauncher(record, source.relativeLauncher, o.internals.env)
			if !ok {
				continue
			}
			return localLaunch{command: launcher, args: source.args}, true
		}
		return localLaunch{}, false
	case locatorGitHubDesktop:
		root, ok := expandCandidate(source.root, o.internals.env, o.internals.home)
		if !ok {
			return localLaunch{}, false
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			return localLaunch{}, false
		}
		versions := make([]string, 0, len(entries))
		for _, entry := range entries {
			if entry.IsDir() && strings.HasPrefix(entry.Name(), "app-") {
				versions = append(versions, entry.Name())
			}
		}
		sortNewestFirst(versions)
		for _, version := range versions {
			directory := filepath.Join(root, version)
			executable := filepath.Join(directory, "GitHubDesktop.exe")
			cli := filepath.Join(directory, "resources", "app", "cli.js")
			if !isFile(executable) || !isFile(cli) {
				continue
			}
			return localLaunch{
				command:     executable,
				args:        []string{cli, "open"},
				env:         []string{"ELECTRON_RUN_AS_NODE=1"},
				windowsHide: true,
			}, true
		}
		return localLaunch{}, false
	default:
		return localLaunch{}, false
	}
}

// shellOpenCommand is the OS shell's open verb for one directory. On Windows the
// official opener hands explorer.exe the target's file URI as one argv element
// (path-opener.ts, openWindowsPath) rather than a raw path, because Explorer
// splits its own command line.
func shellOpenCommand(target string) (string, []string) {
	return "explorer.exe", []string{explorerTarget(target)}
}

// nonASCIIEscapeRun matches a run of percent escapes whose every byte starts
// above ASCII: one non-ASCII character in UTF-8.
var nonASCIIEscapeRun = regexp.MustCompile(`(?i)(?:%[89A-F][0-9A-F])+`)

// explorerTarget spells one path as the target Explorer accepts: a file URI,
// with Explorer's two field separators escaped and non-ASCII escapes decoded
// back to the characters Explorer resolves (path-opener.ts, explorerTarget).
func explorerTarget(target string) string {
	slashed := filepath.ToSlash(target)
	parsed := &url.URL{Scheme: "file"}
	if strings.HasPrefix(slashed, "//") {
		host, tail, _ := strings.Cut(strings.TrimPrefix(slashed, "//"), "/")
		parsed.Host = host
		parsed.Path = "/" + tail
	} else {
		if !strings.HasPrefix(slashed, "/") {
			slashed = "/" + slashed
		}
		parsed.Path = slashed
	}
	href := nonASCIIEscapeRun.ReplaceAllStringFunc(parsed.String(), func(run string) string {
		decoded, err := url.PathUnescape(run)
		if err != nil {
			return run
		}
		return decoded
	})
	href = strings.ReplaceAll(href, ",", "%2C")
	return strings.ReplaceAll(href, "=", "%3D")
}

// isFile reports an existing regular file; an unreadable candidate is not a
// launcher.
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// environmentToken matches the catalog's ${VAR} templates.
var environmentToken = regexp.MustCompile(`\$\{([^}]+)\}`)

// registryToken matches a %VAR% reference inside a registry value.
var registryToken = regexp.MustCompile(`%([^%]+)%`)

// expandCandidate expands ${VAR} references and a leading "~/". A candidate with
// an unset variable expands to nothing (resolver.ts, expandCandidate).
func expandCandidate(template string, env map[string]string, home string) (string, bool) {
	unset := false
	expanded := environmentToken.ReplaceAllStringFunc(template, func(token string) string {
		name := token[2 : len(token)-1]
		value, ok := lookupEnv(env, name)
		if !ok {
			unset = true
			return token
		}
		return value
	})
	if unset {
		return "", false
	}
	if strings.HasPrefix(expanded, "~/") {
		return filepath.Join(home, expanded[2:]), true
	}
	// The templates spell separators with "/" (catalog.ts); Windows accepts both,
	// and Clean keeps the launcher path the one spelling the rest of this package
	// compares and reports.
	return filepath.Clean(expanded), true
}

// expandRegistryValue expands %VAR% references in one registry value; a value
// with an unset variable expands to nothing.
func expandRegistryValue(value string, env map[string]string) (string, bool) {
	unset := false
	expanded := registryToken.ReplaceAllStringFunc(value, func(token string) string {
		name := token[1 : len(token)-1]
		found, ok := lookupEnv(env, name)
		if !ok {
			unset = true
			return token
		}
		return found
	})
	if unset {
		return "", false
	}
	return expanded, true
}

// lookupEnv resolves one name case-insensitively, because Windows environment
// names are, and the official resolver reads Node's process.env on the same
// platform.
func lookupEnv(env map[string]string, name string) (string, bool) {
	if value, ok := env[name]; ok {
		return value, true
	}
	for key, value := range env {
		if strings.EqualFold(key, name) {
			return value, true
		}
	}
	return "", false
}

// registryReader holds the registry facts of one resolution pass: the official
// pass-scoped RegistryViewOnce reads reg.exe at most once per pass, so one
// registration is not queried per catalog entry.
type registryReader struct {
	internals localInternals
	read      bool
	view      windowsRegistry
}

// get answers the pass's registry view, reading it on first use.
func (r *registryReader) get(ctx context.Context) windowsRegistry {
	if r.read {
		return r.view
	}
	r.read = true
	r.view = readWindowsRegistry(ctx, r.internals)
	return r.view
}

// windowsRegistry is the Windows registry facts one resolution pass needs.
type windowsRegistry struct {
	// appPaths maps a lower-cased registered executable name to its App Paths
	// default value.
	appPaths map[string]string
	// installRecords are the Uninstall records, in dump order.
	installRecords []installRecord
}

// installRecord is one Uninstall record's fields relevant to launcher
// derivation.
type installRecord struct {
	displayName     string
	installLocation string
	displayIcon     string
}

// Registry roots, user hive first (resolver.ts: APP_PATHS_ROOTS,
// UNINSTALL_ROOTS — user hive, 64-bit machine hive, 32-bit machine view).
var (
	appPathsRoots = []string{
		`HKCU\Software\Microsoft\Windows\CurrentVersion\App Paths`,
		`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths`,
	}
	uninstallRoots = []string{
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall`,
		`HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
		`HKLM\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
	}
)

// readWindowsRegistry builds one pass's registry facts: one "reg.exe query
// <root> /s" per root, a root that fails or is absent contributing nothing.
func readWindowsRegistry(ctx context.Context, internals localInternals) windowsRegistry {
	view := windowsRegistry{appPaths: make(map[string]string)}
	for _, root := range appPathsRoots {
		dump, err := internals.runHostCommand(ctx, "reg.exe", "query", root, "/s")
		if err != nil {
			continue
		}
		for _, key := range parseRegistryDump(dump) {
			name := key.path[strings.LastIndex(key.path, `\`)+1:]
			exe := strings.ToLower(name)
			target, hasTarget := key.values["(Default)"]
			if !strings.HasSuffix(exe, ".exe") || !hasTarget {
				continue
			}
			if _, exists := view.appPaths[exe]; exists {
				continue
			}
			expanded, ok := expandRegistryValue(strings.Trim(target, `"`), internals.env)
			if ok {
				view.appPaths[exe] = expanded
			}
		}
	}
	for _, root := range uninstallRoots {
		dump, err := internals.runHostCommand(ctx, "reg.exe", "query", root, "/s")
		if err != nil {
			continue
		}
		for _, key := range parseRegistryDump(dump) {
			displayName, ok := key.values["DisplayName"]
			if !ok {
				continue
			}
			view.installRecords = append(view.installRecords, installRecord{
				displayName:     displayName,
				installLocation: key.values["InstallLocation"],
				displayIcon:     key.values["DisplayIcon"],
			})
		}
	}
	return view
}

// registryKey is one subkey of a reg.exe dump with its string values.
type registryKey struct {
	path   string
	values map[string]string
}

// registryValueLine matches reg.exe's value rows: an indented name, a REG_* type
// token, and the data. The type token anchors the columns because the
// default-value marker is localized.
var registryValueLine = regexp.MustCompile(`^\s+(.*?)\s+(REG_SZ|REG_EXPAND_SZ)\s+(.*)$`)

// localizedDefaultValue matches the parentheses-wrapped default-value marker in
// any locale ((Default), (默认), ...).
var localizedDefaultValue = regexp.MustCompile(`^\(.*\)$`)

// parseRegistryDump parses "reg.exe query <root> /s" output into per-subkey
// string values, in dump order. The default value is stored under the name
// "(Default)" regardless of locale (resolver.ts, parseRegistryDump).
func parseRegistryDump(dump string) []registryKey {
	normalized := strings.ReplaceAll(dump, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	keys := make([]registryKey, 0, len(lines)/8+1)
	current := -1
	for _, line := range lines {
		if strings.HasPrefix(line, "HK") {
			keys = append(keys, registryKey{path: strings.TrimSpace(line), values: make(map[string]string, 4)})
			current = len(keys) - 1
			continue
		}
		match := registryValueLine.FindStringSubmatch(line)
		if match == nil || current < 0 {
			continue
		}
		name := match[1]
		if localizedDefaultValue.MatchString(name) {
			name = "(Default)"
		}
		keys[current].values[name] = strings.TrimSpace(match[3])
	}
	return keys
}

// registryDisplayIconIndex strips DisplayIcon's ",<index>" suffix.
var registryDisplayIconIndex = regexp.MustCompile(`,-?\d+$`)

// recordLauncher is the executable one Uninstall record proves: the launcher
// under its InstallLocation, otherwise the executable its DisplayIcon names.
func recordLauncher(record installRecord, relativeLauncher string, env map[string]string) (string, bool) {
	if relativeLauncher != "" && record.installLocation != "" {
		if expanded, ok := expandRegistryValue(strings.Trim(record.installLocation, `"`), env); ok {
			candidate := filepath.Join(expanded, filepath.FromSlash(relativeLauncher))
			if isFile(candidate) {
				return candidate, true
			}
		}
	}
	if record.displayIcon != "" {
		bare := registryDisplayIconIndex.ReplaceAllString(record.displayIcon, "")
		bare = strings.TrimSpace(strings.Trim(bare, `"`))
		expanded, ok := expandRegistryValue(bare, env)
		if ok && strings.HasSuffix(strings.ToLower(expanded), ".exe") && isFile(expanded) {
			return expanded, true
		}
	}
	return "", false
}

// sortNewestFirst orders version-suffixed directory names newest first.
func sortNewestFirst(versions []string) {
	sort.SliceStable(versions, func(left, right int) bool {
		return compareVersionNames(versions[left], versions[right]) > 0
	})
}

// compareVersionNames compares two version-suffixed names the way the official
// localeCompare(name, 'en', {numeric: true}) does: a digit run compares
// numerically, so "2024.1.10" outranks "2024.1.9", and the rest compares
// byte-wise. Case and locale collation details differ; catalog version
// directory names are ASCII digits and letters only.
func compareVersionNames(left, right string) int {
	leftIndex, rightIndex := 0, 0
	for leftIndex < len(left) && rightIndex < len(right) {
		leftByte, rightByte := left[leftIndex], right[rightIndex]
		if isDigit(leftByte) && isDigit(rightByte) {
			leftStart, rightStart := leftIndex, rightIndex
			for leftIndex < len(left) && isDigit(left[leftIndex]) {
				leftIndex++
			}
			for rightIndex < len(right) && isDigit(right[rightIndex]) {
				rightIndex++
			}
			leftRun := strings.TrimLeft(left[leftStart:leftIndex], "0")
			rightRun := strings.TrimLeft(right[rightStart:rightIndex], "0")
			if len(leftRun) != len(rightRun) {
				if len(leftRun) > len(rightRun) {
					return 1
				}
				return -1
			}
			if leftRun != rightRun {
				if leftRun > rightRun {
					return 1
				}
				return -1
			}
			continue
		}
		if leftByte != rightByte {
			if leftByte > rightByte {
				return 1
			}
			return -1
		}
		leftIndex++
		rightIndex++
	}
	switch {
	case leftIndex < len(left):
		return 1
	case rightIndex < len(right):
		return -1
	default:
		return 0
	}
}

// isDigit reports an ASCII decimal digit.
func isDigit(value byte) bool {
	return value >= '0' && value <= '9'
}
