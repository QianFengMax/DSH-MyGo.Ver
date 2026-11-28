package sidebarfiles

import "testing"

func TestFailureLine(t *testing.T) {
	cases := map[string]string{
		"workspace-file/not-found":         "这个目录不在了。可能已被移动或删除。",
		"workspace-file/outside-workspace": "这个目录在工作区之外，侧栏不会读取它。",
		"workspace-file/not-directory":     "这不是一个目录。",
	}
	for code, want := range cases {
		if got := FailureLine(RemoteFailure{Code: code, Message: "ignored"}, nil); got != want {
			t.Errorf("FailureLine(%q) = %q, want %q", code, got, want)
		}
	}
	other := FailureLine(RemoteFailure{Code: "gateway/internal", Message: "socket closed"}, nil)
	if other != "读取失败：socket closed" {
		t.Fatalf("unclassified failure = %q, want the unavailable line with its message", other)
	}
}

func TestTreeRootOf(t *testing.T) {
	cases := map[string]string{
		"/w/":    "/w",
		"/w":     "/w",
		"/":      "",
		`C:\`:    "C:",
		`C:\w\`:  `C:\w`,
		`C:/w//`: `C:/w`,
		"":       "",
	}
	for root, want := range cases {
		if got := TreeRootOf(root); got != want {
			t.Errorf("TreeRootOf(%q) = %q, want %q", root, got, want)
		}
	}
}

func TestStoreParentOf(t *testing.T) {
	tree := FilesTreeState{Root: "/w"}
	if got := StoreParentOf(tree, "/w/src"); got != "/w" {
		t.Fatalf("parent of a root child = %q, want the root as the store keeps it", got)
	}
	if got := StoreParentOf(tree, "/w/src/util"); got != "/w/src" {
		t.Fatalf("parent of a nested path = %q, want /w/src", got)
	}
	// A filesystem root's tree key is empty, and its children's parent is the
	// root as the store keeps it.
	if got := StoreParentOf(FilesTreeState{Root: "/"}, "/src"); got != "/" {
		t.Fatalf("parent of a filesystem root's child = %q, want /", got)
	}
}

func TestWorkspaceEntries(t *testing.T) {
	tree := readyTree("/w", map[string][]WorkspaceDirectoryEntry{
		"/w": {
			{Name: ".git", Type: KindDirectory},
			{Name: "src", Type: KindDirectory},
			{Name: "README.md", Type: KindFile},
		},
		"/w/.git": {
			{Name: "config", Type: KindFile},
		},
		"/w/src": {
			{Name: "main.go", Type: KindFile},
		},
	})
	rules := WorkspaceEntries(tree.Levels, false)
	want := []string{"/w/src", "/w/README.md", "/w/src/main.go"}
	got := make([]string, len(rules))
	for i, entry := range rules {
		got[i] = entry.Path
	}
	assertStrings(t, "drawn entries", got, want)
	for _, entry := range rules {
		if entry.Meta.Kind == nil {
			t.Fatalf("entry %q has no kind: %+v", entry.Path, entry)
		}
	}
	if rules[0].Meta.Kind != nil && *rules[0].Meta.Kind != KindDirectory {
		t.Fatalf("src kind = %v, want a directory", *rules[0].Meta.Kind)
	}
	// Showing hidden entries draws the hidden directory and its kept level.
	shown := WorkspaceEntries(tree.Levels, true)
	got = got[:0]
	for _, entry := range shown {
		got = append(got, entry.Path)
	}
	want = []string{"/w/.git", "/w/src", "/w/README.md", "/w/.git/config", "/w/src/main.go"}
	assertStrings(t, "entries with hidden", got, want)
}

func TestWorkspaceDirectories(t *testing.T) {
	tree := FilesTreeState{
		Root:     "/w",
		Expanded: []string{"/w", "/w/src", "/w/empty"},
		Levels: map[string]LevelState{
			"/w":      ReadyLevel(DirLevel{Entries: []WorkspaceDirectoryEntry{{Name: "src", Type: KindDirectory}}}),
			"/w/src":  ReadyLevel(DirLevel{Entries: []WorkspaceDirectoryEntry{{Name: "main.go", Type: KindFile}}, Truncated: true}),
			"/w/hid":  ReadyLevel(DirLevel{Entries: []WorkspaceDirectoryEntry{{Name: ".env", Type: KindFile}}}),
			"/w/gone": FailedLevel(RemoteFailure{Code: "workspace-file/not-found", Message: "gone"}),
			"/w/soft": {Kind: LevelReady, Level: DirLevel{}, Failure: &RemoteFailure{Code: "workspace-file/not-directory", Message: "file"}},
			"/w/busy": LoadingLevel(),
		},
	}
	directories := WorkspaceDirectories(tree, false, nil)
	if state := directories["/w"]; state.Loading || state.Failure != "" || state.Truncated || state.Omitted != OmittedNone {
		t.Fatalf("listed root = %+v, want a complete, empty state", state)
	}
	if state := directories["/w/src"]; !state.Truncated || state.Loading {
		t.Fatalf("src = %+v, want truncated and not loading", state)
	}
	if state := directories["/w/empty"]; !state.Loading {
		t.Fatalf("an expanded directory without a level = %+v, want loading", state)
	}
	if state := directories["/w/hid"]; state.Omitted != OmittedHidden {
		t.Fatalf("a directory of hidden entries = %+v, want the hidden omission", state)
	}
	if state := directories["/w/gone"]; state.Failure != "这个目录不在了。可能已被移动或删除。" {
		t.Fatalf("a failed level = %+v, want the not-found line", state)
	}
	if state := directories["/w/soft"]; state.Failure != "这不是一个目录。" {
		t.Fatalf("a ready level with a failure = %+v, want the not-directory line", state)
	}
	if state := directories["/w/busy"]; !state.Loading {
		t.Fatalf("a loading level = %+v, want loading", state)
	}
	// With hidden entries shown, the hidden-only level says nothing.
	if state := WorkspaceDirectories(tree, true, nil)["/w/hid"]; state.Omitted != OmittedNone {
		t.Fatalf("hidden entries shown = %+v, want no omission", state)
	}
}

func TestSearchDirectories(t *testing.T) {
	tree := FilesTreeState{Root: "/w", Levels: map[string]LevelState{
		"/w":     ReadyLevel(DirLevel{}),
		"/w/src": ReadyLevel(DirLevel{}),
	}}
	directories := SearchDirectories(tree)
	if len(directories) != 2 {
		t.Fatalf("search directories = %+v, want one per level", directories)
	}
	for path, state := range directories {
		if state.Omitted != OmittedUnmatched {
			t.Fatalf("search directory %q = %+v, want the unmatched omission", path, state)
		}
	}
}

func TestWorkspaceTreeInputComposition(t *testing.T) {
	tree := readyTree("/w", map[string][]WorkspaceDirectoryEntry{
		"/w": {{Name: "src", Type: KindDirectory}},
	})
	tree.Expanded = []string{"/w"}
	input := WorkspaceTreeInput(*tree, false, "/w/src", nil)
	if input.Root != "/w" || input.Current != "/w/src" {
		t.Fatalf("input = %+v, want the tree root and current file", input)
	}
	if len(input.Entries) != 1 || input.Entries[0].Path != "/w/src" {
		t.Fatalf("input entries = %+v, want src", input.Entries)
	}
	if state, known := input.Directories["/w"]; !known || state.Loading {
		t.Fatalf("root state = %+v, want a complete listing", state)
	}

	searchTree := BuildSearchTree("/w", []SearchMatch{{Path: "src/main.go", Kind: KindFile}})
	searchInput := SearchTreeInput(searchTree, "MAIN", "/w/src/main.go", false)
	if searchInput.Highlight != "MAIN" {
		t.Fatalf("highlight = %q, want the query", searchInput.Highlight)
	}
	if state := searchInput.Directories["/w"]; state.Omitted != OmittedUnmatched {
		t.Fatalf("search root state = %+v, want the unmatched omission", state)
	}
	if len(searchInput.Entries) != 2 {
		t.Fatalf("search entries = %+v, want the synthesized src and main.go", searchInput.Entries)
	}
}

// readyTree builds a tree whose every listed level is ready.
func readyTree(root string, levels map[string][]WorkspaceDirectoryEntry) *FilesTreeState {
	tree := NewFilesTreeState(root)
	for path, entries := range levels {
		tree.Levels[path] = ReadyLevel(DirLevel{Entries: entries})
	}
	return tree
}
