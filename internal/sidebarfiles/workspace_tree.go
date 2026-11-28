package sidebarfiles

import "strings"

// RemoteFailure is a settled Remote failure: the Host's code and its message
// (api-remotes `RemoteFailure`).
type RemoteFailure struct {
	// Code is the Host failure code, such as `workspace-file/not-found`.
	Code string
	// Message is the Host's message, shown inside the unavailable line.
	Message string
}

// FailureLine says why a directory could not be listed, in terms of the
// directory (workspace-tree.ts:23-38).
//
// The three workspace-file codes each name a different next step; carriage and
// unclassified host failures reach the reader as themselves.
func FailureLine(failure RemoteFailure, t Text) string {
	text := textOr(t)
	switch failure.Code {
	case "workspace-file/not-found":
		return text(KeyErrorNotFound)
	case "workspace-file/outside-workspace":
		return text(KeyErrorOutside)
	case "workspace-file/not-directory":
		return text(KeyErrorNotDirectory)
	}
	return text(KeyErrorUnavailable, KV{Name: "message", Value: failure.Message})
}

// TreeRootOf returns the tree key of a workspace root: the path without
// trailing separators, so `/` becomes the empty key and a Windows drive root
// `C:\` becomes `C:` (workspace-tree.ts:40-47).
func TreeRootOf(root string) string { return strings.TrimRight(root, `/\`) }

// StoreParentOf returns the store key of the directory a tree key's entry is
// listed in: the absolute path of its parent, the root spelled as the store
// keeps it (workspace-tree.ts:49-58).
func StoreParentOf(tree FilesTreeState, path string) string {
	slash := strings.LastIndexByte(path, '/')
	if slash < 0 {
		return tree.Root
	}
	parent := path[:slash]
	if parent == TreeRootOf(tree.Root) {
		return tree.Root
	}
	return parent
}

// DrawnEntries returns a listing's entries as drawn: without the hidden ones
// unless they are shown (workspace-tree.ts:60-68).
func DrawnEntries(level DirLevel, showHidden bool) []WorkspaceDirectoryEntry {
	if showHidden {
		return level.Entries
	}
	drawn := make([]WorkspaceDirectoryEntry, 0, len(level.Entries))
	for _, entry := range level.Entries {
		if !IsHiddenEntry(entry.Name) {
			drawn = append(drawn, entry)
		}
	}
	return drawn
}

// WorkspaceEntries returns every listed entry of a pane's tree, collapsed
// levels included, each named as its listing spells it
// (workspace-tree.ts:70-87).
//
// Unless hidden entries are drawn, the kept levels below a hidden directory are
// left out with it, so a directory listed while hidden entries were shown is
// not drawn again through its descendants.
func WorkspaceEntries(levels map[string]LevelState, showHidden bool) []TreeEntry {
	type ready struct {
		path  string
		level DirLevel
	}
	readyLevels := make([]ready, 0, len(levels))
	for _, path := range SortedLevelPaths(levels) {
		if level := levels[path]; level.Kind == LevelReady {
			readyLevels = append(readyLevels, ready{path: path, level: level.Level})
		}
	}
	hiddenPrefixes := make([]string, 0, len(readyLevels))
	if !showHidden {
		for _, held := range readyLevels {
			for _, entry := range held.level.Entries {
				if entry.Type == KindDirectory && IsHiddenEntry(entry.Name) {
					hiddenPrefixes = append(hiddenPrefixes, ChildPath(ChildPath(held.path, entry.Name), ""))
				}
			}
		}
	}
	entries := make([]TreeEntry, 0, len(readyLevels)*8)
	for _, held := range readyLevels {
		path := held.path + "/"
		hidden := false
		for _, prefix := range hiddenPrefixes {
			if strings.HasPrefix(path, prefix) {
				hidden = true
				break
			}
		}
		if hidden {
			continue
		}
		for _, entry := range DrawnEntries(held.level, showHidden) {
			kind := entry.Type
			entries = append(entries, TreeEntry{
				Path: ChildPath(held.path, entry.Name),
				Name: entry.Name,
				Meta: EntryMeta{Kind: &kind},
			})
		}
	}
	return entries
}

// WorkspaceDirectories returns each directory's listing state: loading until
// its first listing settles, then its latest failure, whether its listing is
// truncated, and whether it holds only hidden entries that are not drawn
// (workspace-tree.ts:89-120).
func WorkspaceDirectories(tree FilesTreeState, showHidden bool, t Text) map[string]DirectoryState {
	keyOf := func(path string) string {
		if path == tree.Root {
			return TreeRootOf(path)
		}
		return path
	}
	directories := make(map[string]DirectoryState, len(tree.Levels)+len(tree.Expanded))
	for _, path := range tree.Expanded {
		directories[keyOf(path)] = DirectoryState{Loading: true}
	}
	for _, path := range SortedLevelPaths(tree.Levels) {
		level := tree.Levels[path]
		key := keyOf(path)
		switch level.Kind {
		case LevelLoading:
			directories[key] = DirectoryState{Loading: true}
		case LevelFailed:
			directories[key] = DirectoryState{Failure: failureOf(level, t)}
		default:
			state := DirectoryState{}
			if level.Failure != nil {
				state.Failure = FailureLine(*level.Failure, t)
			}
			if level.Level.Truncated {
				state.Truncated = true
			}
			if len(level.Level.Entries) > 0 && len(DrawnEntries(level.Level, showHidden)) == 0 {
				state.Omitted = OmittedHidden
			}
			directories[key] = state
		}
	}
	return directories
}

// SearchDirectories returns each directory of a search's results, which holds
// only the matches below it, so a matched directory without matched
// descendants draws no empty line (workspace-tree.ts:122-131).
func SearchDirectories(tree FilesTreeState) map[string]DirectoryState {
	directories := make(map[string]DirectoryState, len(tree.Levels))
	for _, path := range SortedLevelPaths(tree.Levels) {
		key := path
		if path == tree.Root {
			key = TreeRootOf(path)
		}
		directories[key] = DirectoryState{Omitted: OmittedUnmatched}
	}
	return directories
}

// failureOf returns a level's failure line, or the unavailable line when a
// failed level carries no failure.
func failureOf(level LevelState, t Text) string {
	if level.Failure == nil {
		return FailureLine(RemoteFailure{}, t)
	}
	return FailureLine(*level.Failure, t)
}

// WorkspaceTreeInput turns one pane's listed tree into the tree's input, the
// navigator's own step (FileNavigator.tsx:230-264).
//
// showHidden comes from the workspace's search preferences, which also decide
// which entries the tree lists; current is the tab's file, found through
// LocateFile, and is empty when the file is not in the tree.
func WorkspaceTreeInput(tree FilesTreeState, showHidden bool, current string, t Text) TreeInput {
	return TreeInput{
		Root:        TreeRootOf(tree.Root),
		Entries:     WorkspaceEntries(tree.Levels, showHidden),
		Expanded:    tree.Expanded,
		Directories: WorkspaceDirectories(tree, showHidden, t),
		Current:     current,
	}
}

// SearchTreeInput turns a search's result tree into the tree's input, with the
// query highlighted and the tab's file marked current
// (FileNavigator.tsx:240-249, 411-418).
func SearchTreeInput(tree FilesTreeState, query, current string, showHidden bool) TreeInput {
	return TreeInput{
		Root:        TreeRootOf(tree.Root),
		Entries:     WorkspaceEntries(tree.Levels, showHidden),
		Expanded:    tree.Expanded,
		Directories: SearchDirectories(tree),
		Highlight:   query,
		Current:     current,
	}
}
