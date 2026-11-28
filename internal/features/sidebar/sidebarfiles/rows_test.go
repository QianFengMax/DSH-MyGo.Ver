package sidebarfiles

import (
	"strings"
	"testing"
)

// sampleTree is the tree the row tests walk: two directories and a file at the
// root, a directory holding one file under src, and one file under util.
func sampleTree() TreeInput {
	return TreeInput{
		Root: "/w",
		Entries: []TreeEntry{
			{Path: "/w/src/main.go", Name: "main.go"},
			{Path: "/w/src/util/x.go", Name: "x.go"},
			{Path: "/w/README.md", Name: "README.md"},
		},
		Expanded: []string{"/w"},
	}
}

func TestVisibleRowsCollapsedRoot(t *testing.T) {
	rows := VisibleRows(sampleTree(), nil)
	got := rowNames(rows)
	want := []string{"src", "README.md"}
	assertStrings(t, "rows", got, want)
	for _, row := range rows {
		if row.Kind != RowEntry || row.Depth != 0 {
			t.Fatalf("root rows must all be entries at depth 0: %+v", row)
		}
	}
	if rows[0].Expanded {
		t.Fatalf("src must not be expanded: %+v", rows[0])
	}
}

func TestVisibleRowsExpandsOneLevel(t *testing.T) {
	input := sampleTree()
	input.Expanded = append(input.Expanded, "/w/src")
	rows := VisibleRows(input, nil)
	got := rowNames(rows)
	// Directories first, then files, each by name; the expanded directory's
	// children follow it.
	want := []string{"src", "util", "main.go", "README.md"}
	assertStrings(t, "rows", got, want)
	wantDepths := []int{0, 1, 1, 0}
	for i, depth := range wantDepths {
		if rows[i].Depth != depth {
			t.Fatalf("row %q depth = %d, want %d", rows[i].Node.Entry.Name, rows[i].Depth, depth)
		}
	}
	if !rows[0].Expanded {
		t.Fatalf("src must be marked expanded: %+v", rows[0])
	}
	if got := rows[1].Node.Entry.Path; got != "/w/src/util" {
		t.Fatalf("first child = %q, want the implied directory /w/src/util", got)
	}
}

func TestVisibleRowsCollapsesAgain(t *testing.T) {
	input := sampleTree()
	input.Expanded = append(input.Expanded, "/w/src", "/w/src/util")
	if got := len(VisibleRows(input, nil)); got != 5 {
		t.Fatalf("three expanded levels drew %d rows, want 5", got)
	}
	input.Expanded = []string{"/w"}
	if got := rowNames(VisibleRows(input, nil)); len(got) != 2 {
		t.Fatalf("collapsed tree drew %v, want two root rows", got)
	}
}

func TestVisibleRowsLoadingNoteReplacesEntries(t *testing.T) {
	input := sampleTree()
	input.Directories = map[string]DirectoryState{"/w": {Loading: true}}
	rows := VisibleRows(input, nil)
	if len(rows) != 1 || rows[0].Kind != RowNote || rows[0].Note != NoteLoading {
		t.Fatalf("loading level drew %+v, want one loading note", rows)
	}
	if rows[0].Text != "正在读取…" {
		t.Fatalf("loading note = %q, want the Chinese dictionary's line", rows[0].Text)
	}
}

func TestVisibleRowsFailureKeepsKnownEntries(t *testing.T) {
	input := sampleTree()
	input.Directories = map[string]DirectoryState{"/w": {Failure: "读取失败：boom"}}
	rows := VisibleRows(input, nil)
	if rows[0].Kind != RowNote || rows[0].Note != NoteFailed || rows[0].Text != "读取失败：boom" {
		t.Fatalf("first row = %+v, want the failure note", rows[0])
	}
	if got := rowNames(rows[1:]); len(got) != 2 {
		t.Fatalf("the known entries must still show, got %v", got)
	}
}

func TestVisibleRowsEmptyAndHiddenOnlyNotes(t *testing.T) {
	cases := []struct {
		name  string
		state DirectoryState
		want  NoteKind
		text  string
	}{
		{"empty", DirectoryState{}, NoteEmpty, "空目录"},
		{"hidden-only", DirectoryState{Omitted: OmittedHidden}, NoteHiddenOnly, "隐藏项未显示"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			input := TreeInput{Root: "/w", Expanded: []string{"/w"}, Directories: map[string]DirectoryState{"/w": test.state}}
			rows := VisibleRows(input, nil)
			if len(rows) != 1 || rows[0].Note != test.want || rows[0].Text != test.text {
				t.Fatalf("rows = %+v, want one %v note with %q", rows, test.want, test.text)
			}
		})
	}
}

func TestVisibleRowsUnmatchedOmissionSaysNothing(t *testing.T) {
	input := TreeInput{
		Root:        "/w",
		Expanded:    []string{"/w"},
		Directories: map[string]DirectoryState{"/w": {Omitted: OmittedUnmatched}},
	}
	if rows := VisibleRows(input, nil); len(rows) != 0 {
		t.Fatalf("an unmatched omission drew %+v, want no row", rows)
	}
}

func TestVisibleRowsTruncatedNoteLast(t *testing.T) {
	input := sampleTree()
	input.Directories = map[string]DirectoryState{"/w": {Truncated: true}}
	rows := VisibleRows(input, nil)
	last := rows[len(rows)-1]
	if last.Kind != RowNote || last.Note != NoteTruncated || last.Text != "条目太多，只显示了一部分。" {
		t.Fatalf("last row = %+v, want the truncated note", last)
	}
}

func TestVisibleRowsMarksCurrentAndInactive(t *testing.T) {
	input := sampleTree()
	input.Expanded = append(input.Expanded, "/w/src")
	input.Current = "/w/src/main.go"
	other := KindOther
	input.Entries = append(input.Entries, TreeEntry{Path: "/w/socket", Name: "socket", Meta: EntryMeta{Kind: &other}})
	input.CanOpen = func(entry TreeEntry) bool { return entry.Name != "main.go" }
	rows := VisibleRows(input, nil)
	byName := map[string]Row{}
	for _, row := range rows {
		if row.Kind == RowEntry {
			byName[row.Node.Entry.Name] = row
		}
	}
	main, known := byName["main.go"]
	if !known {
		t.Fatalf("main.go is not drawn: %v", rowNames(rows))
	}
	if !main.Current {
		t.Fatalf("the current file is not marked: %+v", main)
	}
	if !main.Inactive || main.Title != "没有可以打开此文件的查看器。" {
		t.Fatalf("a refused file = %+v, want the inactive state and the no-viewer line", main)
	}
	socket := byName["socket"]
	if !socket.Inactive || socket.Title != "这不是文件或目录，没法打开。" {
		t.Fatalf("an other entry = %+v, want the inactive state and the other line", socket)
	}
	if readme := byName["README.md"]; readme.Inactive || readme.Current {
		t.Fatalf("an openable file must be neither inactive nor current: %+v", readme)
	}
}

func TestVisibleRowsHiddenEntryUsesSecondaryInk(t *testing.T) {
	input := TreeInput{
		Root: "/w",
		Entries: []TreeEntry{
			{Path: "/w/.env", Name: ".env", Meta: EntryMeta{Hidden: true}},
			{Path: "/w/readme", Name: "readme"},
		},
		Expanded: []string{"/w"},
	}
	rows := VisibleRows(input, nil)
	for _, row := range rows {
		if row.Node.Entry.Name == ".env" && !row.Hidden {
			t.Fatalf(".env is not marked hidden: %+v", row)
		}
	}
}

func TestVisibleRowsUsesGivenCopy(t *testing.T) {
	english := func(key Key, vars ...KV) string {
		if key == KeyEmpty {
			return "Empty directory"
		}
		return Zh(key, vars...)
	}
	input := TreeInput{Root: "/w", Expanded: []string{"/w"}}
	rows := VisibleRows(input, english)
	if len(rows) != 1 || rows[0].Text != "Empty directory" {
		t.Fatalf("rows = %+v, want the caller's copy", rows)
	}
}

func TestNoteKindDiscriminants(t *testing.T) {
	want := map[NoteKind]string{
		NoteLoading: "loading", NoteFailed: "failed", NoteEmpty: "empty",
		NoteHiddenOnly: "hidden-only", NoteTruncated: "truncated",
	}
	for kind, discriminant := range want {
		if got := kind.String(); got != discriminant {
			t.Errorf("%v.String() = %q, want %q", kind, got, discriminant)
		}
	}
}

// rowNames returns the entry names the rows draw, in order.
func rowNames(rows []Row) []string {
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.Kind == RowEntry {
			names = append(names, row.Node.Entry.Name)
			continue
		}
		names = append(names, "@"+row.Note.String())
	}
	return names
}

// assertStrings compares two string slices, naming the first difference.
func assertStrings(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %v, want %v", label, got, want)
		}
	}
}

// containsText reports whether any text carries the substring.
func containsText(texts []string, substring string) bool {
	for _, text := range texts {
		if strings.Contains(text, substring) {
			return true
		}
	}
	return false
}
