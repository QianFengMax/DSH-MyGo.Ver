package sidebarfiles

import (
	"sort"
	"strings"
	"unicode"
)

// EntryKind is what a row is: a directory toggles, a file opens, and anything
// else is listed without either (FileTree.tsx:21-22, `TreeEntryKind`).
type EntryKind uint8

const (
	// KindFile is a file a viewer may open.
	KindFile EntryKind = iota
	// KindDirectory is a directory a press expands or collapses.
	KindDirectory
	// KindOther is listed so its directory is reported whole, but opens nothing.
	KindOther
)

// String returns the official discriminant, also the `data-files-entry`
// attribute the tree writes on a row (FileTree.tsx:228,244,261).
func (k EntryKind) String() string {
	switch k {
	case KindDirectory:
		return "directory"
	case KindOther:
		return "other"
	}
	return "file"
}

// EntryMeta is the standard facts the tree reads about an entry; every field
// is optional (FileTree.tsx:24-32, `TreeEntryMeta`).
type EntryMeta struct {
	// Kind says what the entry is. Nil means: an entry with other entries below
	// its path is a directory, and any other is a file (FileTree.tsx:26-27,178).
	Kind *EntryKind
	// Hidden draws the row in the secondary ink; the entry and those below it
	// are still listed (FileTree.tsx:28-29).
	Hidden bool
	// Size is the size in bytes; HasSize says whether it is known. The tree
	// does not draw it.
	Size    int64
	HasSize bool
}

// DirectoryKind returns meta with the directory kind set; the tree adds the
// directories the paths imply with it (FileTree.tsx:166).
func DirectoryKind() EntryMeta {
	kind := KindDirectory
	return EntryMeta{Kind: &kind}
}

// TreeEntry is one tree entry: `Path` identifies it and places it, `Name` is
// what the row shows (FileTree.tsx:34-46, `TreeEntry`).
type TreeEntry struct {
	// Path is the entry's key; only `/` separates levels.
	Path string
	// Name is the name drawn on the row and need not be the end of Path.
	Name string
	// Meta is the standard facts the tree reads.
	Meta EntryMeta
}

// TreeNode is one entry with the kind the tree resolved for it
// (FileTree.tsx:134-138).
type TreeNode struct {
	Entry TreeEntry
	Kind  EntryKind
}

// ParentOf returns the key of the level an entry is listed in: the part of
// `path` before its last `/`, or `root` when it has none (FileTree.tsx:143-152).
func ParentOf(path, root string) string {
	if slash := strings.LastIndexByte(path, '/'); slash >= 0 {
		return path[:slash]
	}
	return root
}

// LevelsOf groups entries under their parent keys, adding the directories
// their paths imply (FileTree.tsx:154-181, `levelsOf`).
//
// A repeated `path` keeps its first entry, an entry whose path equals `root`
// is ignored, and a parent key below the root without an entry of its own
// gets a directory entry named after the key's last segment. The empty key is
// never added.
func LevelsOf(entries []TreeEntry, root string) map[string][]TreeNode {
	byPath := make(map[string]TreeEntry, len(entries))
	added := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.Path == root {
			continue
		}
		if _, seen := byPath[entry.Path]; seen {
			continue
		}
		byPath[entry.Path] = entry
		added = append(added, entry.Path)
	}
	// A parent key below the root that no entry names becomes a directory. The
	// walk stops at the first key already present, which the entry below it
	// covers (FileTree.tsx:163-168).
	for _, path := range added {
		for parent := ParentOf(path, root); parent != root && parent != ""; parent = ParentOf(parent, root) {
			if _, seen := byPath[parent]; seen {
				break
			}
			byPath[parent] = TreeEntry{
				Path: parent,
				Name: parent[strings.LastIndexByte(parent, '/')+1:],
				Meta: DirectoryKind(),
			}
			added = append(added, parent)
		}
	}
	groups := make(map[string][]TreeEntry, len(byPath))
	for _, path := range added {
		entry := byPath[path]
		parent := ParentOf(entry.Path, root)
		groups[parent] = append(groups[parent], entry)
	}
	levels := make(map[string][]TreeNode, len(groups))
	for parent, group := range groups {
		level := make([]TreeNode, len(group))
		for i, entry := range group {
			level[i] = TreeNode{Entry: entry, Kind: resolvedKind(entry, groups)}
		}
		levels[parent] = level
	}
	return levels
}

// resolvedKind settles one entry's kind: the caller's, else a directory when
// entries sit below its path, else a file (FileTree.tsx:178).
func resolvedKind(entry TreeEntry, groups map[string][]TreeEntry) EntryKind {
	if entry.Meta.Kind != nil {
		return *entry.Meta.Kind
	}
	if _, below := groups[entry.Path]; below {
		return KindDirectory
	}
	return KindFile
}

// OrderOf returns one level's children in display order: directories first,
// then everything else, each by name (FileTree.tsx:183-193, `orderOf`).
func OrderOf(level []TreeNode) []int {
	order := make([]int, len(level))
	for i := range level {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		left, right := level[order[a]], level[order[b]]
		if leftDir, rightDir := left.Kind == KindDirectory, right.Kind == KindDirectory; leftDir != rightDir {
			return leftDir
		}
		return CompareNames(left.Entry.Name, right.Entry.Name) < 0
	})
	return order
}

// OrderLevel returns the level itself in display order, as OrderOf sorts it.
func OrderLevel(level []TreeNode) []TreeNode {
	order := OrderOf(level)
	ordered := make([]TreeNode, len(order))
	for i, index := range order {
		ordered[i] = level[index]
	}
	return ordered
}

// CompareNames orders names the way the tree does: natural and
// case-insensitive, so `file2` precedes `file10`
// (FileTree.tsx:140-141, `Intl.Collator(undefined, {numeric: true,
// sensitivity: 'base'})`).
//
// Digit runs compare by value, and runs of equal value by fewer leading zeros,
// so the order is total. Case differences compare equal, as `sensitivity:
// 'base'` makes them. Only ASCII digits are numeric, which is what file names
// in this client are.
func CompareNames(a, b string) int {
	left, right := []rune(a), []rune(b)
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if isASCIIDigit(left[i]) && isASCIIDigit(right[j]) {
			endLeft, endRight := i, j
			for endLeft < len(left) && isASCIIDigit(left[endLeft]) {
				endLeft++
			}
			for endRight < len(right) && isASCIIDigit(right[endRight]) {
				endRight++
			}
			if order := compareDigitRuns(left[i:endLeft], right[j:endRight]); order != 0 {
				return order
			}
			i, j = endLeft, endRight
			continue
		}
		if order := compareFoldedRune(left[i], right[j]); order != 0 {
			return order
		}
		i++
		j++
	}
	switch {
	case i < len(left):
		return 1
	case j < len(right):
		return -1
	}
	return 0
}

// compareDigitRuns compares two digit runs by numeric value, then by how many
// leading zeros they carry, so the order stays total.
func compareDigitRuns(left, right []rune) int {
	trimmedLeft, trimmedRight := trimLeadingZeros(left), trimLeadingZeros(right)
	if len(trimmedLeft) != len(trimmedRight) {
		if len(trimmedLeft) < len(trimmedRight) {
			return -1
		}
		return 1
	}
	for i := range trimmedLeft {
		if trimmedLeft[i] != trimmedRight[i] {
			if trimmedLeft[i] < trimmedRight[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(left) < len(right):
		return -1
	case len(left) > len(right):
		return 1
	}
	return 0
}

// trimLeadingZeros drops a digit run's leading zeros, keeping one digit.
func trimLeadingZeros(digits []rune) []rune {
	for len(digits) > 1 && digits[0] == '0' {
		digits = digits[1:]
	}
	return digits
}

// compareFoldedRune compares two runes ignoring case, as a base-sensitivity
// collator does.
func compareFoldedRune(left, right rune) int {
	if left == right {
		return 0
	}
	lowerLeft, lowerRight := unicode.ToLower(left), unicode.ToLower(right)
	switch {
	case lowerLeft < lowerRight:
		return -1
	case lowerLeft > lowerRight:
		return 1
	}
	return 0
}

// isASCIIDigit reports whether a rune is one of `0`-`9`.
func isASCIIDigit(r rune) bool { return r >= '0' && r <= '9' }

// SortedLevelPaths returns a map's keys in sorted order, so a walk over level
// states is deterministic. The official code keeps JavaScript's insertion
// order; native code keeps lexical order instead.
func SortedLevelPaths[V any](levels map[string]V) []string {
	paths := make([]string, 0, len(levels))
	for path := range levels {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}
