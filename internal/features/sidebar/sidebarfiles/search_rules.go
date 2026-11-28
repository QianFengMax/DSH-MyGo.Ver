package sidebarfiles

import "strings"

// ExclusionRule is one exclusion rule as the settings list shows and stores it
// (search-rules.ts:16-22).
type ExclusionRule struct {
	// Path is the normalized name or `/`-separated workspace-relative path of
	// a file or directory.
	Path string
	// Enabled says whether the search leaves this path out now.
	Enabled bool
}

// InvalidReason is why a typed rule path was refused; each reason has its own
// `settings.invalid.*` line (search-rules.ts:24-25, locales.ts:71-75).
type InvalidReason uint8

const (
	// InvalidNone means the path was accepted.
	InvalidNone InvalidReason = iota
	// InvalidEmpty is a path with nothing in it.
	InvalidEmpty
	// InvalidNul is a path containing a NUL character.
	InvalidNul
	// InvalidAbsolute is an absolute path, a drive path, or `~`.
	InvalidAbsolute
	// InvalidParent is a path with a `.` or `..` segment.
	InvalidParent
	// InvalidGlob is a path containing a glob character.
	InvalidGlob
)

// String returns the official reason discriminant
// (search-rules.ts:25: empty, nul, absolute, parent, glob).
func (r InvalidReason) String() string {
	switch r {
	case InvalidEmpty:
		return "empty"
	case InvalidNul:
		return "nul"
	case InvalidAbsolute:
		return "absolute"
	case InvalidParent:
		return "parent"
	case InvalidGlob:
		return "glob"
	}
	return ""
}

// Key returns the dictionary line that explains this reason
// (locales.ts:71-75, `settings.invalid.*`).
func (r InvalidReason) Key() Key {
	switch r {
	case InvalidEmpty:
		return KeySettingsInvalidEmpty
	case InvalidNul:
		return KeySettingsInvalidNul
	case InvalidAbsolute:
		return KeySettingsInvalidAbsolute
	case InvalidParent:
		return KeySettingsInvalidParent
	case InvalidGlob:
		return KeySettingsInvalidGlob
	}
	return ""
}

// RulePath is a typed rule path after normalization, or why it was refused
// (search-rules.ts:27-30, `RulePathResult`).
type RulePath struct {
	// Path is the normalized path; empty when the input was refused.
	Path string
	// Reason is why the input was refused; InvalidNone when it was accepted.
	Reason InvalidReason
}

// OK reports whether the input was accepted.
func (r RulePath) OK() bool { return r.Reason == InvalidNone }

// defaultExcludedPaths are the names excluded until the reader changes the
// list: version-control, package-manager, and build-output directories, then
// the metadata files and directories macOS and Windows write into folders and
// volumes (search-rules.ts:42-51).
var defaultExcludedPaths = []string{
	".git", ".hg", ".next", ".pnpm-store", ".svn", ".turbo", ".yarn", "build", "coverage", "dist", "node_modules",
	".DS_Store", ".Spotlight-V100", ".Trashes", ".fseventsd", "Thumbs.db", "desktop.ini", "$RECYCLE.BIN", "System Volume Information",
}

// DefaultExcludedPaths returns the default name and path list in default order
// (search-rules.ts:48-51).
func DefaultExcludedPaths() []string {
	return append([]string(nil), defaultExcludedPaths...)
}

// NormalizeRulePath normalizes a typed rule path: it trims it, turns `\` into
// `/`, merges repeated `/`, and drops leading `./`, trailing `/`, and
// whitespace exposed at either edge. Internal whitespace stays unchanged
// (search-rules.ts:56-81).
//
// It refuses an empty path, one containing NUL, an absolute one (leading `/`,
// a drive letter such as `C:`, or `~`, including prefixes exposed by dropping
// leading `./` and whitespace), one with a `.` or `..` segment, and one
// containing a glob character (`* ? [ ] { } !`). Other characters, such as `$`
// and spaces, are kept literally.
func NormalizeRulePath(input string) RulePath {
	slashed := strings.ReplaceAll(trimJSSpace(input), `\`, "/")
	if slashed == "" {
		return RulePath{Reason: InvalidEmpty}
	}
	if strings.IndexByte(slashed, 0) >= 0 {
		return RulePath{Reason: InvalidNul}
	}
	relative := collapseSlashes(slashed)
	relative = trimLeadingSpaceDotSlash(relative)
	if strings.HasPrefix(slashed, "/") || hasAbsolutePrefix(relative) {
		return RulePath{Reason: InvalidAbsolute}
	}
	path := trimTrailingSpaceSlash(relative)
	if strings.ContainsAny(path, "*?[]{}!") {
		return RulePath{Reason: InvalidGlob}
	}
	if path == "" {
		return RulePath{Reason: InvalidEmpty}
	}
	if hasDotSegment(path) {
		return RulePath{Reason: InvalidParent}
	}
	return RulePath{Path: path}
}

// collapseSlashes merges repeated `/` (search-rules.ts:73 `/\/{2,}/g`).
func collapseSlashes(path string) string {
	if !strings.Contains(path, "//") {
		return path
	}
	var b strings.Builder
	b.Grow(len(path))
	previousSlash := false
	for _, r := range path {
		if r == '/' {
			if previousSlash {
				continue
			}
			previousSlash = true
		} else {
			previousSlash = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// trimLeadingSpaceDotSlash drops repeated leading whitespace and `./`
// (search-rules.ts:73 `/^(?:\s|\.\/)+/`).
func trimLeadingSpaceDotSlash(path string) string {
	for {
		trimmed := strings.TrimLeftFunc(path, isJSSpaceRune)
		if strings.HasPrefix(trimmed, "./") {
			path = trimmed[2:]
			continue
		}
		return trimmed
	}
}

// trimTrailingSpaceSlash drops the trailing run of whitespace and `/`, as
// `/^(.*[^\s/])?[\s/]*$/s` keeps everything up to the last other character
// (search-rules.ts:76).
func trimTrailingSpaceSlash(path string) string {
	return strings.TrimRightFunc(path, func(r rune) bool { return r == '/' || isJSSpaceRune(r) })
}

// hasAbsolutePrefix reports whether a normalized-relative path still starts
// absolutely: `/`, `~`, or a drive letter (search-rules.ts:74
// `/^(?:\/|~|[A-Za-z]:)/`).
func hasAbsolutePrefix(path string) bool {
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, "~") {
		return true
	}
	return len(path) >= 2 && isASCIILetter(path[0]) && path[1] == ':'
}

// hasDotSegment reports whether any `/`-separated segment is `.` or `..`
// (search-rules.ts:79).
func hasDotSegment(path string) bool {
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			return true
		}
	}
	return false
}

// trimJSSpace trims the characters JavaScript's `String.prototype.trim` and
// the `\s` class treat as whitespace, which includes the BOM
// (search-rules.ts:70).
func trimJSSpace(s string) string { return strings.TrimFunc(s, isJSSpaceRune) }

// isJSSpaceRune reports whether a rune is whitespace to JavaScript's `\s`.
func isJSSpaceRune(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00a0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// isASCIILetter reports whether a byte is one of `A`-`Z` or `a`-`z`.
func isASCIILetter(b byte) bool { return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') }

// DefaultRules returns the default rule list, every rule enabled
// (search-rules.ts:83-89).
func DefaultRules() []ExclusionRule {
	rules := make([]ExclusionRule, len(defaultExcludedPaths))
	for i, path := range defaultExcludedPaths {
		rules[i] = ExclusionRule{Path: path, Enabled: true}
	}
	return rules
}

// SearchPreferences are the search panel's persisted choices
// (search-rules.ts:32-40).
type SearchPreferences struct {
	// Rules are the exclusion rules, newest first.
	Rules []ExclusionRule
	// ShowHidden says whether results include hidden entries.
	ShowHidden bool
	// RespectGitignore says whether the search leaves out entries the
	// workspace's `.gitignore` files ignore.
	RespectGitignore bool
}

// DefaultSearchPreferences returns the preferences before the reader changes
// anything: the default rules, hidden entries not shown, and `.gitignore`
// respected (search-rules.ts:91-97).
func DefaultSearchPreferences() SearchPreferences {
	return SearchPreferences{Rules: DefaultRules(), ShowHidden: false, RespectGitignore: true}
}

// AddRule adds a typed rule at the top of the list, enabled
// (search-rules.ts:99-116).
//
// A rule whose normalized path is already listed, enabled or not, is enabled
// and moved to the top instead of being listed twice; paths compare exactly.
// The returned reason is InvalidNone when the rule was added.
func AddRule(rules []ExclusionRule, input string) ([]ExclusionRule, InvalidReason) {
	normalized := NormalizeRulePath(input)
	if !normalized.OK() {
		return rules, normalized.Reason
	}
	next := make([]ExclusionRule, 0, len(rules)+1)
	next = append(next, ExclusionRule{Path: normalized.Path, Enabled: true})
	for _, rule := range rules {
		if rule.Path != normalized.Path {
			next = append(next, rule)
		}
	}
	return next, InvalidNone
}

// RemoveRule removes one rule; an unlisted path leaves the list as it was
// (search-rules.ts:118-126).
func RemoveRule(rules []ExclusionRule, path string) []ExclusionRule {
	next := make([]ExclusionRule, 0, len(rules))
	for _, rule := range rules {
		if rule.Path != path {
			next = append(next, rule)
		}
	}
	return next
}

// SetRuleEnabled enables or disables one rule in place; an unlisted path
// leaves the list as it was (search-rules.ts:128-137).
func SetRuleEnabled(rules []ExclusionRule, path string, enabled bool) []ExclusionRule {
	next := make([]ExclusionRule, len(rules))
	for i, rule := range rules {
		next[i] = rule
		if rule.Path == path && rule.Enabled != enabled {
			next[i] = ExclusionRule{Path: path, Enabled: enabled}
		}
	}
	return next
}

// EnabledPaths returns the enabled rules' paths in list order
// (search-rules.ts:139-146).
func EnabledPaths(rules []ExclusionRule) []string {
	paths := make([]string, 0, len(rules))
	for _, rule := range rules {
		if rule.Enabled {
			paths = append(paths, rule.Path)
		}
	}
	return paths
}

// IsDefaultRules reports whether a rule list equals the default list: the same
// paths in the same order, every rule enabled (search-rules.ts:148-157).
func IsDefaultRules(rules []ExclusionRule) bool {
	if len(rules) != len(defaultExcludedPaths) {
		return false
	}
	for i, rule := range rules {
		if rule.Path != defaultExcludedPaths[i] || !rule.Enabled {
			return false
		}
	}
	return true
}

// ReadSearchPreferences reads preferences back from a value browser storage
// holds, after its JSON text was parsed (search-rules.ts:159-186).
//
// Each field is read on its own: a missing or mistyped `rules` array,
// `showHidden`, or `respectGitignore` takes the current default. A value that
// is not a JSON object (`map[string]any`) gives the defaults. Inside a `rules`
// array, a rule that is not an object with a string `path` and a boolean
// `enabled`, or whose path NormalizeRulePath refuses, is dropped; a rule whose
// normalized path repeats an earlier one is dropped too. A stored empty list
// stays empty.
func ReadSearchPreferences(value any) SearchPreferences {
	defaults := DefaultSearchPreferences()
	object, ok := value.(map[string]any)
	if !ok {
		return defaults
	}
	preferences := defaults
	if rules, present := object["rules"]; present {
		if list, isList := rules.([]any); isList {
			preferences.Rules = readRules(list)
		}
	}
	if showHidden, present := object["showHidden"]; present {
		if flag, isBool := showHidden.(bool); isBool {
			preferences.ShowHidden = flag
		}
	}
	if respect, present := object["respectGitignore"]; present {
		if flag, isBool := respect.(bool); isBool {
			preferences.RespectGitignore = flag
		}
	}
	return preferences
}

// readRules keeps the well-formed rules of a stored list, normalized, in
// stored order (search-rules.ts:188-204).
func readRules(rules []any) []ExclusionRule {
	parsed := make([]ExclusionRule, 0, len(rules))
	for _, stored := range rules {
		object, ok := stored.(map[string]any)
		if !ok {
			continue
		}
		path, pathOK := object["path"].(string)
		enabled, enabledOK := object["enabled"].(bool)
		if !pathOK || !enabledOK {
			continue
		}
		normalized := NormalizeRulePath(path)
		if !normalized.OK() {
			continue
		}
		duplicate := false
		for _, kept := range parsed {
			if kept.Path == normalized.Path {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		parsed = append(parsed, ExclusionRule{Path: normalized.Path, Enabled: enabled})
	}
	return parsed
}

// ChangedSearchPreferences returns the fields of preferences that differ from
// the defaults, as browser storage keeps them: a field equal to its default is
// left out, so a later build's default reaches it. The second result is false
// when nothing differs (search-rules.ts:206-220).
func ChangedSearchPreferences(preferences SearchPreferences) (map[string]any, bool) {
	defaults := DefaultSearchPreferences()
	changed := make(map[string]any, 3)
	if !IsDefaultRules(preferences.Rules) {
		rules := make([]any, len(preferences.Rules))
		for i, rule := range preferences.Rules {
			rules[i] = map[string]any{"path": rule.Path, "enabled": rule.Enabled}
		}
		changed["rules"] = rules
	}
	if preferences.ShowHidden != defaults.ShowHidden {
		changed["showHidden"] = preferences.ShowHidden
	}
	if preferences.RespectGitignore != defaults.RespectGitignore {
		changed["respectGitignore"] = preferences.RespectGitignore
	}
	return changed, len(changed) > 0
}

// IsHiddenEntry reports whether the tree treats an entry as hidden: its name
// starts with `.`. The tree lists names one level at a time under the
// workspace root, so a name is judged on its own (search-rules.ts:222-233).
func IsHiddenEntry(name string) bool { return strings.HasPrefix(name, ".") }

// SearchPreferencesStorageKey is the storage key every workspace's preferences
// are kept under (search-preferences.ts:19-28).
const SearchPreferencesStorageKey = "dsh.sidebar-files.workspace-search.v1"

// WorkspaceKey returns the storage key of one workspace root: the root as the
// Host reports it, with trailing `/` and `\` removed except the one that makes
// a filesystem root (`/`, `C:\`, `C:/`). Case and separators are otherwise
// kept, so two spellings of one directory keep separate preferences
// (search-preferences.ts:30-43).
func WorkspaceKey(cwd string) string {
	trimmed := strings.TrimRight(cwd, `/\`)
	if trimmed == "" {
		if cwd == "" {
			return ""
		}
		return cwd[:1]
	}
	if len(trimmed) == 2 && isASCIILetter(trimmed[0]) && trimmed[1] == ':' && len(cwd) > len(trimmed) {
		return cwd[:3]
	}
	return trimmed
}
