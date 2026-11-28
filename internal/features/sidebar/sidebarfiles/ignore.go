package sidebarfiles

// Ignore files, as the Host's search reads them.
//
// The official search runs ripgrep with its native ignore rules and passes
// `--no-ignore` only when the pane's `respectGitignore` preference is off
// (.research/upstream/dsh-full/packages/api/workspace-files/src/search.ts:77-88,
// types.ts:144-150): nested and parent `.gitignore` files, the root
// `.git/info/exclude`, global Git excludes, and `.ignore`, with case-sensitive
// matching because the service does not read `core.ignorecase` (types.ts:148).
// The Client only sends the preference and draws the matches
// (ui-sidebar-files/src/client/face.ts:520,532, search-workspace.ts:1-7).
//
// This file is the local equivalent for the patterns the walk can read itself:
// a `.gitignore` file's comments, blank lines, `!` negations, trailing `/`
// directory rules, leading `/` anchoring, `*`/`?`/`[...]`/`**` wildcards, and
// the root `.git/info/exclude`. What it cannot read is stated in
// `localWorkspaceSearch` (official_files_page.go), which is the only caller.

import (
	"os"
	"path/filepath"
	"strings"
)

// IgnoreRule is one pattern line of an ignore file (gitignore(5), "PATTERN
// FORMAT").
type IgnoreRule struct {
	// Pattern is the line without its `!` negation mark, its trailing `/`
	// directory mark, and its leading `/` anchor.
	Pattern string
	// Negate says the line starts with `!`: a matching path is not ignored by
	// this rule, overriding the rules before it.
	Negate bool
	// DirOnly says the line ends with `/`: only a directory matches.
	DirOnly bool
	// Anchored says the pattern carries a `/` at its start or inside it, so it
	// matches from the ignore file's own directory rather than at any depth.
	Anchored bool
}

// IgnoreFile is one ignore file's rules and the directory they apply under.
type IgnoreFile struct {
	// Base is the workspace-relative `/`-joined directory holding the file; the
	// empty string is the workspace root.
	Base string
	// Rules are the file's rules in file order, the last match deciding.
	Rules []IgnoreRule
}

// ParseIgnoreFile parses one ignore file's text as the rules of the directory
// base, which is workspace-relative and `/`-joined (gitignore(5)).
//
// A line starting with `#` is a comment, and `\#` starts a pattern with a hash;
// blank lines are skipped; trailing spaces are dropped unless a backslash
// escapes them; `!` negates; a trailing `/` makes the rule directory-only; a
// leading or inner `/` anchors it to base.
func ParseIgnoreFile(base string, data []byte) IgnoreFile {
	file := IgnoreFile{Base: base}
	text := strings.TrimPrefix(string(data), "\ufeff")
	for _, line := range strings.Split(text, "\n") {
		if rule, ok := parseIgnoreLine(line); ok {
			file.Rules = append(file.Rules, rule)
		}
	}
	return file
}

// parseIgnoreLine parses one ignore file line, reporting false for a comment,
// a blank line, or a line whose pattern is empty.
func parseIgnoreLine(line string) (IgnoreRule, bool) {
	line = strings.TrimSuffix(line, "\r")
	if line == "" || line[0] == '#' {
		return IgnoreRule{}, false
	}
	rule := IgnoreRule{}
	switch {
	case line[0] == '!':
		rule.Negate = true
		line = line[1:]
	case strings.HasPrefix(line, `\!`), strings.HasPrefix(line, `\#`):
		// An escaped mark is the pattern's first character, not a comment or a
		// negation.
		line = line[1:]
	}
	line = trimIgnoreSpaces(line)
	if line == "" {
		return IgnoreRule{}, false
	}
	if trimmed, ok := strings.CutSuffix(line, "/"); ok {
		rule.DirOnly = true
		line = trimmed
	}
	if trimmed, ok := strings.CutPrefix(line, "/"); ok {
		rule.Anchored = true
		line = trimmed
	} else if strings.Contains(line, "/") {
		rule.Anchored = true
	}
	if line == "" {
		return IgnoreRule{}, false
	}
	rule.Pattern = line
	return rule, true
}

// trimIgnoreSpaces drops a line's trailing spaces unless a backslash escapes
// them, which makes the space part of the pattern (gitignore(5)).
func trimIgnoreSpaces(line string) string {
	for len(line) > 0 && line[len(line)-1] == ' ' {
		escaped := 0
		for i := len(line) - 2; i >= 0 && line[i] == '\\'; i-- {
			escaped++
		}
		if escaped%2 == 1 {
			return line
		}
		line = line[:len(line)-1]
	}
	return line
}

// matches reports whether the rule, declared in base, matches the
// workspace-relative `/`-joined path.
func (r IgnoreRule) matches(base, path string, isDir bool) bool {
	relative := path
	if base != "" {
		trimmed, ok := strings.CutPrefix(path, base+"/")
		if !ok {
			return false
		}
		relative = trimmed
	}
	if relative == "" {
		return false
	}
	if r.DirOnly && !isDir {
		return false
	}
	if r.Anchored {
		return matchIgnoreGlob(r.Pattern, relative)
	}
	// A pattern without a `/` matches an entry's own name at any depth below
	// the ignore file's directory (gitignore(5)).
	return matchIgnoreGlob(r.Pattern, relative[strings.LastIndexByte(relative, '/')+1:])
}

// matchIgnoreGlob reports whether a `/`-joined name matches a `/`-joined
// pattern, where `**` spans directory separators and other wildcards do not.
func matchIgnoreGlob(pattern, name string) bool {
	return matchIgnorePath(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

// matchIgnorePath matches path segments against pattern segments.
func matchIgnorePath(pattern, name []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			if len(pattern) == 1 {
				// A trailing `/**` matches everything inside the directory, not
				// the directory itself (gitignore(5)).
				return len(name) > 0
			}
			for i := 0; i <= len(name); i++ {
				if matchIgnorePath(pattern[1:], name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 || !matchIgnoreSegment(pattern[0], name[0]) {
			return false
		}
		pattern, name = pattern[1:], name[1:]
	}
	return len(name) == 0
}

// matchIgnoreSegment matches one path segment against one pattern segment:
// `*` takes any run, `?` one character, `[...]` a character class, and a
// backslash makes the character after it literal (gitignore(5), wildmatch).
func matchIgnoreSegment(pattern, name string) bool {
	return matchSegmentRunes([]rune(pattern), []rune(name))
}

// matchSegmentRunes matches runes so a multi-byte name counts one character
// per `?` and per class membership.
func matchSegmentRunes(pattern, name []rune) bool {
	for len(pattern) > 0 {
		switch pattern[0] {
		case '*':
			for len(pattern) > 1 && pattern[1] == '*' {
				pattern = pattern[1:]
			}
			if len(pattern) == 1 {
				return true
			}
			for i := 0; i <= len(name); i++ {
				if matchSegmentRunes(pattern[1:], name[i:]) {
					return true
				}
			}
			return false
		case '?':
			if len(name) == 0 {
				return false
			}
			pattern, name = pattern[1:], name[1:]
		case '[':
			if len(name) == 0 {
				return false
			}
			end, closed, matched := matchRuneClass(pattern, name[0])
			if !closed {
				// A class without its closing bracket is a literal `[`.
				if name[0] != '[' {
					return false
				}
				pattern, name = pattern[1:], name[1:]
				continue
			}
			if !matched {
				return false
			}
			pattern, name = pattern[end:], name[1:]
		case '\\':
			if len(pattern) > 1 {
				if len(name) == 0 || name[0] != pattern[1] {
					return false
				}
				pattern, name = pattern[2:], name[1:]
				continue
			}
			if len(name) == 0 || name[0] != '\\' {
				return false
			}
			pattern, name = pattern[1:], name[1:]
		default:
			if len(name) == 0 || name[0] != pattern[0] {
				return false
			}
			pattern, name = pattern[1:], name[1:]
		}
	}
	return len(name) == 0
}

// matchRuneClass matches one rune against the `[...]` class starting at
// pattern[0], returning the class's length, whether it closes, and whether it
// matches. `!` or `^` right after the bracket negates it, a `-` between two
// characters spans them, and a backslash makes the next character literal.
func matchRuneClass(pattern []rune, r rune) (end int, closed, matched bool) {
	i := 1
	negate := false
	if i < len(pattern) && (pattern[i] == '!' || pattern[i] == '^') {
		negate = true
		i++
	}
	// An unescaped `]` in the class's first place is a literal one.
	if i < len(pattern) && pattern[i] == ']' {
		if r == ']' {
			matched = true
		}
		i++
	}
	for i < len(pattern) {
		if pattern[i] == ']' {
			if negate {
				matched = !matched
			}
			return i + 1, true, matched
		}
		low, width := pattern[i], 1
		if low == '\\' && i+1 < len(pattern) {
			low, width = pattern[i+1], 2
		}
		i += width
		if i+1 < len(pattern) && pattern[i] == '-' && pattern[i+1] != ']' {
			high, highWidth := pattern[i+1], 1
			if high == '\\' && i+2 < len(pattern) {
				high, highWidth = pattern[i+2], 2
			}
			if r >= low && r <= high {
				matched = true
			}
			i += 1 + highWidth
			continue
		}
		if r == low {
			matched = true
		}
	}
	return 0, false, false
}

// IgnoreMatcher reports which workspace paths the workspace's ignore files
// leave out. It reads each ignore file once, so one matcher serves one walk;
// a new walk takes a new matcher and sees edited ignore files.
type IgnoreMatcher struct {
	root  string
	files map[string]IgnoreFile
}

// NewIgnoreMatcher returns a matcher for the workspace rooted at root.
func NewIgnoreMatcher(root string) *IgnoreMatcher {
	return &IgnoreMatcher{root: root, files: make(map[string]IgnoreFile, 4)}
}

// Ignored reports whether path, `/`-joined and relative to the workspace root,
// is left out by the workspace's ignore files.
//
// The rules of the root's `.git/info/exclude` apply first, then each
// `.gitignore` from the root down to the path's own directory, so a deeper
// file overrides a shallower one and, inside one file, the last matching rule
// decides (gitignore(5), "PATTERN FORMAT"). An ignored directory takes its
// subtree with it, as it does for ripgrep: a `!` rule below it re-includes
// nothing, because the walk never enters it.
func (m *IgnoreMatcher) Ignored(path string, isDir bool) bool {
	path = strings.TrimPrefix(strings.TrimPrefix(path, "./"), "/")
	if path == "" || path == "." {
		return false
	}
	segments := strings.Split(path, "/")
	for i := 1; i < len(segments); i++ {
		if m.ignoredSelf(strings.Join(segments[:i], "/"), true) {
			return true
		}
	}
	return m.ignoredSelf(path, isDir)
}

// ignoredSelf applies the ignore files of path's directories to the path
// itself, deepest last.
func (m *IgnoreMatcher) ignoredSelf(path string, isDir bool) bool {
	ignored := false
	for _, file := range m.filesFor(path) {
		for _, rule := range file.Rules {
			if rule.matches(file.Base, path, isDir) {
				ignored = !rule.Negate
			}
		}
	}
	return ignored
}

// filesFor returns the ignore files that govern path, outmost first: the root's
// `.git/info/exclude`, the root's `.gitignore`, then each directory's
// `.gitignore` from the root down to path's parent.
func (m *IgnoreMatcher) filesFor(path string) []IgnoreFile {
	files := make([]IgnoreFile, 0, 4)
	files = append(files, m.read("", ".git/info/exclude"), m.read("", ".gitignore"))
	segments := strings.Split(path, "/")
	base := ""
	for _, segment := range segments[:len(segments)-1] {
		if base == "" {
			base = segment
		} else {
			base += "/" + segment
		}
		files = append(files, m.read(base, ".gitignore"))
	}
	return files
}

// read returns one ignore file's rules, or an empty file when it does not
// exist or cannot be read; the answer is cached for the matcher's lifetime.
func (m *IgnoreMatcher) read(base, name string) IgnoreFile {
	key := base + "\x00" + name
	if file, cached := m.files[key]; cached {
		return file
	}
	file := IgnoreFile{Base: base}
	path := filepath.Join(m.root, filepath.FromSlash(base), name)
	if data, err := os.ReadFile(path); err == nil {
		file = ParseIgnoreFile(base, data)
	}
	m.files[key] = file
	return file
}
