package sidebarfiles

import "testing"

func TestParentOf(t *testing.T) {
	cases := []struct {
		path, root, want string
	}{
		{"/w/a/b", "/w", "/w/a"},
		{"/w/a", "/w", "/w"},
		{"a/b", "", "a"},
		{"a", "", ""},
		{"/w/a", "", "/w"},
	}
	for _, test := range cases {
		if got := ParentOf(test.path, test.root); got != test.want {
			t.Errorf("ParentOf(%q, %q) = %q, want %q", test.path, test.root, got, test.want)
		}
	}
}

func TestLevelsOfAddsImpliedDirectories(t *testing.T) {
	root := "/w"
	entries := []TreeEntry{
		{Path: "/w/src/main.go", Name: "main.go"},
		{Path: "/w/README.md", Name: "README.md"},
	}
	levels := LevelsOf(entries, root)
	if got := len(levels[root]); got != 2 {
		t.Fatalf("root level has %d nodes, want 2: %+v", got, levels[root])
	}
	src, ok := levels["/w/src"]
	if !ok {
		t.Fatalf("implied directory /w/src missing: %+v", levels)
	}
	if len(src) != 1 || src[0].Entry.Name != "main.go" || src[0].Kind != KindFile {
		t.Fatalf("implied directory level = %+v, want the file main.go", src)
	}
	implied := findNode(levels[root], "/w/src")
	if implied == nil || implied.Kind != KindDirectory {
		t.Fatalf("implied directory /w/src was not added as a directory: %+v", levels[root])
	}
	if implied.Entry.Name != "src" {
		t.Fatalf("implied directory name = %q, want %q", implied.Entry.Name, "src")
	}
	if _, empty := levels[""]; empty {
		t.Fatalf("the empty key must never be added: %+v", levels)
	}
}

func TestLevelsOfKeepsFirstDuplicateAndSkipsRoot(t *testing.T) {
	root := "/w"
	levels := LevelsOf([]TreeEntry{
		{Path: root, Name: "workspace"},
		{Path: "/w/a", Name: "first"},
		{Path: "/w/a", Name: "second"},
	}, root)
	if _, known := levels[root]; known {
		// The root key may hold the level's children, but never a row for itself.
		for _, node := range levels[root] {
			if node.Entry.Path == root {
				t.Fatalf("the root entry was listed as a row: %+v", node)
			}
		}
	}
	level := levels[root]
	if len(level) != 1 || level[0].Entry.Name != "first" {
		t.Fatalf("root level = %+v, want the first duplicate kept", level)
	}
}

func TestLevelsOfKindResolution(t *testing.T) {
	root := "/w"
	other := KindOther
	levels := LevelsOf([]TreeEntry{
		{Path: "/w/note.txt", Name: "note.txt", Meta: EntryMeta{Kind: &other}},
		{Path: "/w/folder", Name: "folder"},
		{Path: "/w/folder/child", Name: "child"},
	}, root)
	if node := findNode(levels[root], "/w/note.txt"); node == nil || node.Kind != KindOther {
		t.Fatalf("explicit kind other was not kept: %+v", node)
	}
	// An entry with entries below its path is a directory without a kind.
	if node := findNode(levels[root], "/w/folder"); node == nil || node.Kind != KindDirectory {
		t.Fatalf("entry with children resolved to %+v, want a directory", node)
	}
	if node := findNode(levels["/w/folder"], "/w/folder/child"); node == nil || node.Kind != KindFile {
		t.Fatalf("leaf entry resolved to %+v, want a file", node)
	}
}

func TestOrderOfDirectoriesFirstThenNaturalNames(t *testing.T) {
	root := "/w"
	levels := LevelsOf([]TreeEntry{
		{Path: "/w/file10", Name: "file10"},
		{Path: "/w/file2", Name: "file2"},
		{Path: "/w/zeta", Name: "zeta"},
		{Path: "/w/Alpha", Name: "Alpha"},
		{Path: "/w/dir1", Name: "dir1"},
		{Path: "/w/dir1/x", Name: "x"},
		{Path: "/w/bir", Name: "bir"},
		{Path: "/w/bir/y", Name: "y"},
	}, root)
	ordered := OrderLevel(levels[root])
	got := make([]string, len(ordered))
	for i, node := range ordered {
		got[i] = node.Entry.Name
	}
	want := []string{"bir", "dir1", "Alpha", "file2", "file10", "zeta"}
	if len(got) != len(want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestCompareNames(t *testing.T) {
	cases := []struct {
		left, right string
		want        int
	}{
		{"file2", "file10", -1},
		{"file10", "file2", 1},
		{"File", "file", 0},
		{"a", "b", -1},
		{"a", "a1", -1},
		{"file2", "file02", -1},
		{"", "a", -1},
		{"alpha", "Alpha", 0},
		{"src", "src/2", -1},
	}
	for _, test := range cases {
		got := CompareNames(test.left, test.right)
		if sign(got) != test.want {
			t.Errorf("CompareNames(%q, %q) = %d, want sign %d", test.left, test.right, got, test.want)
		}
	}
}

func TestSortedLevelPaths(t *testing.T) {
	levels := map[string]int{"b": 1, "a": 2, "c": 3}
	paths := SortedLevelPaths(levels)
	want := []string{"a", "b", "c"}
	if len(paths) != len(want) {
		t.Fatalf("SortedLevelPaths = %v, want %v", paths, want)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("SortedLevelPaths = %v, want %v", paths, want)
		}
	}
}

func TestEntryKindString(t *testing.T) {
	if KindFile.String() != "file" || KindDirectory.String() != "directory" || KindOther.String() != "other" {
		t.Fatalf("kind discriminants = %q %q %q", KindFile, KindDirectory, KindOther)
	}
}

// findNode returns the node at one path within a level.
func findNode(level []TreeNode, path string) *TreeNode {
	for i := range level {
		if level[i].Entry.Path == path {
			return &level[i]
		}
	}
	return nil
}

// sign folds a comparison into -1, 0, or 1.
func sign(value int) int {
	switch {
	case value < 0:
		return -1
	case value > 0:
		return 1
	}
	return 0
}
