package sidebarfiles

import "testing"

func TestBuildSearchTreeSynthesizesLevels(t *testing.T) {
	root := "/w"
	tree := BuildSearchTree(root, []SearchMatch{
		{Path: "src/main.go", Kind: KindFile},
		{Path: "src/util/x.go", Kind: KindFile},
		{Path: "docs", Kind: KindDirectory},
	})
	if tree.Root != root {
		t.Fatalf("root = %q, want %q", tree.Root, root)
	}
	if tree.AutoRefresh {
		t.Fatal("a search tree never refreshes itself")
	}
	// Every directory the results pass through has a level, and every level is
	// expanded.
	wantLevels := []string{"/w", "/w/src", "/w/src/util", "/w/docs"}
	assertStrings(t, "expanded", tree.Expanded, wantLevels)
	for _, path := range wantLevels {
		if _, known := tree.Levels[path]; !known {
			t.Fatalf("missing level for %q: %+v", path, tree.Levels)
		}
	}
	rootLevel := tree.Levels[root]
	if rootLevel.Kind != LevelReady || rootLevel.Level.Truncated {
		t.Fatalf("root level = %+v, want a ready, untruncated one", rootLevel)
	}
	assertEntries(t, "root", rootLevel.Level.Entries, []WorkspaceDirectoryEntry{
		{Name: "src", Type: KindDirectory},
		{Name: "docs", Type: KindDirectory},
	})
	// A level lists the children the results put there in first-seen order.
	assertEntries(t, "src", tree.Levels["/w/src"].Level.Entries, []WorkspaceDirectoryEntry{
		{Name: "main.go", Type: KindFile},
		{Name: "util", Type: KindDirectory},
	})
	if got := tree.Levels["/w/docs"].Level.Entries; len(got) != 0 {
		t.Fatalf("a matched directory without matches holds %+v, want none", got)
	}
}

func TestBuildSearchTreeDirectoryWins(t *testing.T) {
	tree := BuildSearchTree("/w", []SearchMatch{
		{Path: "a/b", Kind: KindFile},
		{Path: "a", Kind: KindOther},
	})
	if got := tree.Levels["/w"].Level.Entries; len(got) != 1 || got[0].Type != KindDirectory {
		t.Fatalf("root entries = %+v, want a single directory a", got)
	}
}

func TestMatchRanges(t *testing.T) {
	cases := []struct {
		name, query string
		want        [][2]int
	}{
		{"main.go", "", nil},
		{"main.go", "main", [][2]int{{0, 4}}},
		{"Main.go", "main", [][2]int{{0, 4}}},
		{"aMAINb", "main", [][2]int{{1, 5}}},
		{"aaaa", "aa", [][2]int{{0, 2}, {2, 4}}},
		{"src/main.go", "/", [][2]int{{3, 4}}},
		{"文件树", "文件", [][2]int{{0, 2}}},
		{"no match", "xyz", nil},
	}
	for _, test := range cases {
		got := MatchRanges(test.name, test.query)
		if len(got) != len(test.want) {
			t.Errorf("MatchRanges(%q, %q) = %v, want %v", test.name, test.query, got, test.want)
			continue
		}
		for i := range test.want {
			if got[i] != test.want[i] {
				t.Errorf("MatchRanges(%q, %q) = %v, want %v", test.name, test.query, got, test.want)
			}
		}
	}
}

func TestNameParts(t *testing.T) {
	parts := NameParts("main.go", "IN")
	want := []NamePart{{Text: "ma"}, {Text: "in", Match: true}, {Text: ".go"}}
	if len(parts) != len(want) {
		t.Fatalf("NameParts = %+v, want %+v", parts, want)
	}
	for i := range want {
		if parts[i] != want[i] {
			t.Fatalf("NameParts = %+v, want %+v", parts, want)
		}
	}
	if got := NameParts("main.go", ""); len(got) != 1 || got[0].Match || got[0].Text != "main.go" {
		t.Fatalf("NameParts without a highlight = %+v, want one unmatched part", got)
	}
	if got := NameParts("", "x"); len(got) != 1 || got[0].Text != "" {
		t.Fatalf("NameParts of an empty name = %+v, want one empty part", got)
	}
}

func TestEmptySearchHint(t *testing.T) {
	cases := []struct {
		hidden, excluded, ignored bool
		want                      Key
	}{
		{false, false, false, ""},
		{true, false, false, KeySearchHintHidden},
		{false, true, false, KeySearchHintExcluded},
		{false, false, true, KeySearchHintIgnored},
		{true, true, false, KeySearchHintBoth},
		{true, false, true, KeySearchHintHiddenIgnored},
		{false, true, true, KeySearchHintExcludedIgnored},
		{true, true, true, KeySearchHintAll},
	}
	for _, test := range cases {
		if got := EmptySearchHint(test.hidden, test.excluded, test.ignored); got != test.want {
			t.Errorf("EmptySearchHint(%v, %v, %v) = %q, want %q", test.hidden, test.excluded, test.ignored, got, test.want)
		}
	}
}

func TestSearchResultOf(t *testing.T) {
	preferences := DefaultSearchPreferences()
	preferences.ShowHidden = true
	answer := WorkspaceSearchAnswer{
		Matches:    []SearchMatch{{Path: "src/main.go", Kind: KindFile}},
		Truncated:  true,
		Incomplete: true,
	}
	result := SearchResultOf("main", "/w", answer, preferences)
	if result.Kind != SearchFound || result.Query != "main" || result.Count != 1 {
		t.Fatalf("result = %+v, want one found match for main", result)
	}
	if !result.Truncated || !result.Incomplete {
		t.Fatalf("result = %+v, want truncated and incomplete", result)
	}
	if result.HiddenLeftOut {
		t.Fatal("showing hidden entries must clear hiddenLeftOut")
	}
	if !result.Excluded || !result.Ignored {
		t.Fatalf("result = %+v, want the applied filters recorded", result)
	}
	if result.Tree == nil || result.Tree.Root != "/w" {
		t.Fatalf("result tree = %+v, want one rooted at the workspace", result.Tree)
	}
	failure := SearchFailureOf("main", RemoteFailure{Code: "gateway/internal", Message: "boom"})
	if failure.Kind != SearchFailed || failure.Failure == nil || failure.Failure.Message != "boom" {
		t.Fatalf("failure = %+v, want the failed branch", failure)
	}
}

func TestSearchRequestOf(t *testing.T) {
	preferences := DefaultSearchPreferences()
	preferences.Rules = SetRuleEnabled(preferences.Rules, ".git", false)
	request := SearchRequestOf("  needle ", preferences)
	if request.Query != "  needle " {
		t.Fatalf("query = %q; trimming is the caller's job", request.Query)
	}
	if request.IncludeHidden || !request.RespectGitignore {
		t.Fatalf("request = %+v, want hidden left out and ignore files respected", request)
	}
	for _, path := range request.ExcludedPaths {
		if path == ".git" {
			t.Fatalf("a disabled rule was sent: %v", request.ExcludedPaths)
		}
	}
}

// assertEntries compares two listing slices.
func assertEntries(t *testing.T, label string, got, want []WorkspaceDirectoryEntry) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s entries = %+v, want %+v", label, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s entries = %+v, want %+v", label, got, want)
		}
	}
}
