package sidebarfiles

import (
	"reflect"
	"testing"
)

func TestSearchMatchListMatchesNamesUnlessTheQueryNamesAPath(t *testing.T) {
	files := []string{"src/main.go", "test/main_test.go", "README.md", "a/b/c.txt"}
	cases := []struct {
		query string
		want  []SearchMatch
	}{
		// No "/": only entry names count, so a file below a matching directory
		// does not match through its parent (search.ts:44-47,66-71).
		{"src", []SearchMatch{{Path: "src", Kind: KindDirectory}}},
		{"main", []SearchMatch{{Path: "src/main.go", Kind: KindFile}, {Path: "test/main_test.go", Kind: KindFile}}},
		{"readme", []SearchMatch{{Path: "README.md", Kind: KindFile}}},
		// A query with "/" matches the /-joined workspace-relative path.
		{"src/main", []SearchMatch{{Path: "src/main.go", Kind: KindFile}}},
		{"a/b", []SearchMatch{{Path: "a/b", Kind: KindDirectory}, {Path: "a/b/c.txt", Kind: KindFile}}},
		{"", nil},
	}
	for _, tc := range cases {
		got := SearchMatchList(tc.query, files)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("SearchMatchList(%q) = %+v, want %+v", tc.query, got, tc.want)
		}
	}
}

// TestSearchMatchListAdmitsMatchingAncestors proves the ancestors rg --files
// implies join the result when their own name matches (search.ts:92-98).
func TestSearchMatchListAdmitsMatchingAncestors(t *testing.T) {
	got := SearchMatchList("pkg", []string{"pkg/lib/read.go"})
	want := []SearchMatch{{Path: "pkg", Kind: KindDirectory}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SearchMatchList(pkg) = %+v, want %+v", got, want)
	}
}

// TestSearchMatchListOrdersByDepthThenPath pins the Host's order
// (search.ts:112-115): shallow matches first, then paths.
func TestSearchMatchListOrdersByDepthThenPath(t *testing.T) {
	files := []string{"z/deep/leaf.txt", "z/leaf.txt", "top.txt"}
	got := SearchMatchList("leaf", files)
	want := []SearchMatch{
		{Path: "z/leaf.txt", Kind: KindFile},
		{Path: "z/deep/leaf.txt", Kind: KindFile},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SearchMatchList(leaf) = %+v, want %+v", got, want)
	}
	// "top" is shallower than both "leaf" matches.
	order := SearchMatchList("t", files)
	for i := 1; i < len(order); i++ {
		left, right := order[i-1].Path, order[i].Path
		if depth := len(splitPath(left)); depth > len(splitPath(right)) {
			t.Fatalf("match %q (depth %d) precedes %q (depth %d)", left, depth, right, len(splitPath(right)))
		}
	}
}

// TestSearchMatchListNeverInventsDirectories proves a directory appears only as
// an ancestor of a listed file, matching rg --files discovery (search.ts:35-43).
func TestSearchMatchListNeverInventsDirectories(t *testing.T) {
	if got := SearchMatchList("empty", []string{"empty/child.txt"}); len(got) != 1 ||
		got[0] != (SearchMatch{Path: "empty", Kind: KindDirectory}) {
		t.Fatalf("SearchMatchList(empty) = %+v, want only the ancestor directory", got)
	}
}
