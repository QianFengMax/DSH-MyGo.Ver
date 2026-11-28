package sidebarfiles

// SearchMatch is one entry a search matched (search-tree.ts:12-18).
type SearchMatch struct {
	// Path is the `/`-separated path relative to the workspace root, without a
	// leading or trailing `/`.
	Path string
	// Kind is whether the entry is a file, a directory, or something else.
	Kind EntryKind
}

// BuildSearchTree draws search results as a fully expanded tree
// (search-tree.ts:20-59).
//
// Every directory the results pass through gets a ready level: the root, each
// result's ancestors, and each result that is itself a directory. A level
// lists the children the results put there, once each, in first-seen order; a
// name that is an ancestor anywhere is a directory. A directory that matched
// but holds no matching descendant has a level with no entries, which the
// navigator draws differently from an empty listed directory. Every level is
// expanded, no level is truncated, and the tree does not refresh itself.
func BuildSearchTree(root string, entries []SearchMatch) FilesTreeState {
	children := map[string]*searchNames{root: {kind: map[string]EntryKind{}}}
	order := []string{root}
	directory := func(path string) *searchNames {
		names, known := children[path]
		if known {
			return names
		}
		names = &searchNames{kind: map[string]EntryKind{}}
		children[path] = names
		order = append(order, path)
		return names
	}
	for _, entry := range entries {
		parts := splitPath(entry.Path)
		parent := root
		for index, name := range parts {
			kind := entry.Kind
			if index != len(parts)-1 {
				kind = KindDirectory
			}
			directory(parent).add(name, kind)
			parent = ChildPath(parent, name)
			if kind == KindDirectory {
				directory(parent)
			}
		}
	}
	levels := make(map[string]LevelState, len(children))
	for path, names := range children {
		levels[path] = ReadyLevel(DirLevel{Entries: names.entries(), Truncated: false})
	}
	return FilesTreeState{AutoRefresh: false, Root: root, Levels: levels, Expanded: order}
}

// searchNames is one drawing level while a search tree is built: the names it
// lists in first-seen order, and each one's kind (search-tree.ts:35-41).
type searchNames struct {
	order []string
	kind  map[string]EntryKind
}

// add lists a name once; a name that is an ancestor anywhere is a directory,
// whichever result names it first (search-tree.ts:48).
func (n *searchNames) add(name string, kind EntryKind) {
	if _, known := n.kind[name]; !known {
		n.order = append(n.order, name)
		n.kind[name] = kind
		return
	}
	if kind == KindDirectory {
		n.kind[name] = KindDirectory
	}
}

// entries returns the level's entries in first-seen order.
func (n *searchNames) entries() []WorkspaceDirectoryEntry {
	entries := make([]WorkspaceDirectoryEntry, len(n.order))
	for i, name := range n.order {
		entries[i] = WorkspaceDirectoryEntry{Name: name, Type: n.kind[name]}
	}
	return entries
}

// splitPath splits a `/`-separated relative path, ignoring a leading or
// trailing separator and empty segments.
func splitPath(path string) []string {
	parts := make([]string, 0, 4)
	start := 0
	for i := 0; i <= len(path); i++ {
		if i < len(path) && path[i] != '/' {
			continue
		}
		if i > start {
			parts = append(parts, path[start:i])
		}
		start = i + 1
	}
	return parts
}

// MatchRanges returns where the query occurs in one name, for highlighting
// (search-tree.ts:61-74).
//
// Matching ignores case by Unicode simple case folding; the ranges index the
// name as given, in runes rather than the official UTF-16 code units. An empty
// query has no occurrence. Ranges are non-overlapping and left to right.
func MatchRanges(name, query string) [][2]int {
	if query == "" {
		return nil
	}
	runes, pattern := []rune(name), []rune(query)
	var ranges [][2]int
	for at := 0; at+len(pattern) <= len(runes); {
		if equalFoldRunes(runes[at:at+len(pattern)], pattern) {
			ranges = append(ranges, [2]int{at, at + len(pattern)})
			at += len(pattern)
			continue
		}
		at++
	}
	return ranges
}

// equalFoldRunes reports whether two equal-length rune slices match ignoring
// case.
func equalFoldRunes(left, right []rune) bool {
	for i, r := range left {
		if compareFoldedRune(r, right[i]) != 0 {
			return false
		}
	}
	return true
}

// NameParts splits a name into the runs a highlighted row draws: the text
// before each match, the match itself, and the text after the last one
// (FileTree.tsx:204-217, `Name`).
type NamePart struct {
	// Text is the run's text.
	Text string
	// Match says the run is an occurrence of the highlighted text.
	Match bool
}

// NameParts splits a name at the occurrences of the text to highlight. It
// returns one unmatched part for an empty highlight or a name without one.
func NameParts(name, highlight string) []NamePart {
	ranges := MatchRanges(name, highlight)
	if len(ranges) == 0 {
		return []NamePart{{Text: name}}
	}
	runes := []rune(name)
	parts := make([]NamePart, 0, len(ranges)*2+1)
	at := 0
	for _, span := range ranges {
		if span[0] > at {
			parts = append(parts, NamePart{Text: string(runes[at:span[0]])})
		}
		parts = append(parts, NamePart{Text: string(runes[span[0]:span[1]]), Match: true})
		at = span[1]
	}
	if at < len(runes) {
		parts = append(parts, NamePart{Text: string(runes[at:])})
	}
	return parts
}

// EmptySearchHint returns the hint key for a settled search that found
// nothing, or "" when the search left nothing out (FileNavigator.tsx:80-91).
func EmptySearchHint(hiddenLeftOut, excluded, ignored bool) Key {
	switch {
	case hiddenLeftOut && excluded && ignored:
		return KeySearchHintAll
	case hiddenLeftOut && excluded:
		return KeySearchHintBoth
	case hiddenLeftOut && ignored:
		return KeySearchHintHiddenIgnored
	case excluded && ignored:
		return KeySearchHintExcludedIgnored
	case hiddenLeftOut:
		return KeySearchHintHidden
	case excluded:
		return KeySearchHintExcluded
	case ignored:
		return KeySearchHintIgnored
	}
	return ""
}
