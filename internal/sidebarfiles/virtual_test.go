package sidebarfiles

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// manyEntries returns a tree of count files directly under the workspace root,
// named so their order is their index.
func manyEntries(count int) TreeInput {
	entries := make([]TreeEntry, count)
	for i := range entries {
		name := fmt.Sprintf("file-%05d.txt", i)
		entries[i] = TreeEntry{Path: "/w/" + name, Name: name}
	}
	return TreeInput{Root: "/w", Entries: entries, Expanded: []string{"/w"}}
}

// drawnRows returns the entry names the tree drew in the tester's last frame.
func drawnRows(view *ui.Tester) []string {
	names := make([]string, 0, 32)
	for _, text := range view.Texts() {
		if strings.HasPrefix(text, "file-") {
			names = append(names, text)
		}
	}
	return names
}

// TestTreeBuildsOnlyTheRowsInView is the file tree's virtualization: a
// directory of thousands of entries builds the rows its window shows, not all
// of them, and scrolling builds the rows that come in and drops those that go.
func TestTreeBuildsOnlyTheRowsInView(t *testing.T) {
	deps := newTreeDeps()
	const total = 5000
	input := manyEntries(total)
	tree := NewTreeView()
	view := ui.NewTester(func(c *ui.Context) { Tree(c, deps.Deps, input, tree) }, 320, 300)
	first, last := tree.list.Visible()
	if first != 0 {
		t.Fatalf("the first frame shows row %d at the top, want row 0", first)
	}
	shown := last - first + 1
	if shown <= 0 || shown >= total/10 {
		t.Fatalf("rows in view = %d, want far fewer than the %d rows of the tree", shown, total)
	}
	if drawn := len(drawnRows(view)); drawn > 2*shown+8 {
		t.Fatalf("%d rows drawn for %d in view, want the window and little else", drawn, shown)
	}
	if view.HasText("file-02500.txt") {
		t.Fatal("a row thousands below the window was drawn")
	}
	// Row 2's place is kept for the comparison after scrolling back.
	before, found := view.Find("file-00002.txt")
	if !found {
		t.Fatal("row 2 is not drawn in the first frame")
	}
	// Scrolling builds the rows that come into view and drops the first ones.
	tree.list.ScrollTo(total/2, ui.Start)
	view.Frame()
	middle := fmt.Sprintf("file-%05d.txt", total/2)
	if !view.HasText(middle) {
		t.Fatalf("%s is not drawn after scrolling to it: %v", middle, drawnRows(view))
	}
	if view.HasText("file-00000.txt") {
		t.Fatalf("the first row is still drawn after scrolling away: %v", drawnRows(view))
	}
	// Scrolling back shows the first rows again, and their measured heights put
	// them where they were.
	tree.list.ScrollTo(0, ui.Start)
	view.Frame()
	after, foundAgain := view.Find("file-00002.txt")
	if !foundAgain {
		t.Fatal("row 2 is not drawn after scrolling back")
	}
	if before != after {
		t.Fatalf("row 2 sits at %+v after scrolling back, was %+v", after, before)
	}
	if drawn := len(drawnRows(view)); drawn >= total/10 {
		t.Fatalf("%d rows drawn after scrolling back, want the window only", drawn)
	}
}

// TestTreeDrawsTheSearchNotesBelowTheRows keeps the official body's order: the
// matches' tree, then the lines the search adds, in the same scrolling list
// (FileNavigator.tsx:397-422).
func TestTreeDrawsTheSearchNotesBelowTheRows(t *testing.T) {
	deps := newTreeDeps()
	result := SearchResultOf("main", "/w", WorkspaceSearchAnswer{
		Matches:   []SearchMatch{{Path: "src/main.go", Kind: KindFile}},
		Truncated: true,
	}, DefaultSearchPreferences())
	input := SearchTreeInput(*result.Tree, result.Query, "", false)
	lines := searchNoteLines(result, nil)
	if len(lines) != 1 {
		t.Fatalf("note lines = %v, want the truncation line", lines)
	}
	tree := NewTreeView()
	view := ui.NewTester(func(c *ui.Context) {
		TreeWithNotes(c, deps.Deps, input, lines, tree)
	}, 320, 400)
	rows := VisibleRows(input, nil)
	first, last := tree.list.Visible()
	if got := last - first + 1; got != len(rows)+len(lines) {
		t.Fatalf("list rows = %d, want the %d tree rows and %d notes", got, len(rows), len(lines))
	}
	if !view.HasText(lines[0]) {
		t.Fatalf("the note is not drawn: %v", view.Texts())
	}
}
