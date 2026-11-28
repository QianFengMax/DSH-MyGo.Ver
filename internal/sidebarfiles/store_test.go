package sidebarfiles

import "testing"

func TestStartSeedsRootExpanded(t *testing.T) {
	state := NewFilesState()
	state.Start("pane", "/w")
	pane, known := state.ByPane["pane"]
	if !known || pane.Tree == nil {
		t.Fatalf("start made no tree: %+v", state.ByPane)
	}
	if pane.Width != DefaultNavigatorWidth {
		t.Fatalf("width = %v, want the default %v", pane.Width, DefaultNavigatorWidth)
	}
	if len(pane.Tree.Expanded) != 1 || pane.Tree.Expanded[0] != "/w" || !pane.Tree.AutoRefresh {
		t.Fatalf("tree = %+v, want the root expanded and automatic refresh on", pane.Tree)
	}
	if pane.Open != nil {
		t.Fatalf("a fresh pane's navigator = %v, want unset", pane.Open)
	}
}

func TestLoadingKeepsReadyListing(t *testing.T) {
	state := NewFilesState()
	state.Start("pane", "/w")
	state.Loaded("pane", "/w", DirLevel{Entries: []WorkspaceDirectoryEntry{{Name: "a", Type: KindFile}}})
	state.Loading("pane", "/w")
	level := state.ByPane["pane"].Tree.Levels["/w"]
	if level.Kind != LevelReady || !level.Refreshing || len(level.Level.Entries) != 1 {
		t.Fatalf("reloading level = %+v, want the kept listing marked refreshing", level)
	}
	// A marked level is not marked twice, and an unlisted one becomes loading.
	state.Loading("pane", "/w")
	if !state.ByPane["pane"].Tree.Levels["/w"].Refreshing {
		t.Fatal("a second loading call cleared the refresh mark")
	}
	state.Loading("pane", "/w/src")
	if got := state.ByPane["pane"].Tree.Levels["/w/src"].Kind; got != LevelLoading {
		t.Fatalf("a never-listed directory = %v, want loading", got)
	}
}

func TestLoadedDropsRemovedDirectories(t *testing.T) {
	state := NewFilesState()
	state.Start("pane", "/w")
	tree := state.ByPane["pane"].Tree
	tree.Expanded = []string{"/w", "/w/src", "/w/src/util", "/w/old", "/w/older/deep"}
	// The previous listing named both directories the new one drops.
	tree.Levels["/w"] = ReadyLevel(DirLevel{Entries: []WorkspaceDirectoryEntry{
		{Name: "src", Type: KindDirectory},
		{Name: "old", Type: KindDirectory},
		{Name: "older", Type: KindDirectory},
	}})
	for _, path := range []string{"/w/src", "/w/src/util", "/w/old", "/w/older/deep"} {
		tree.Levels[path] = ReadyLevel(DirLevel{})
	}
	state.Loaded("pane", "/w", DirLevel{Entries: []WorkspaceDirectoryEntry{
		{Name: "src", Type: KindDirectory},
		{Name: "kept.txt", Type: KindFile},
	}})
	for _, gone := range []string{"/w/old", "/w/older/deep"} {
		if _, known := tree.Levels[gone]; known {
			t.Fatalf("level %q survived a listing that dropped it: %+v", gone, tree.Levels)
		}
		if containsPath(tree.Expanded, gone) {
			t.Fatalf("expansion %q survived a listing that dropped it: %+v", gone, tree.Expanded)
		}
	}
	for _, kept := range []string{"/w/src", "/w/src/util"} {
		if _, known := tree.Levels[kept]; !known {
			t.Fatalf("level %q was dropped with an unrelated directory: %+v", kept, tree.Levels)
		}
	}
}

func TestFailedClearsRefreshingBelow(t *testing.T) {
	state := NewFilesState()
	state.Start("pane", "/w")
	tree := state.ByPane["pane"].Tree
	tree.Levels["/w"] = ReadyLevel(DirLevel{})
	tree.Levels["/w/src"] = LevelState{Kind: LevelReady, Refreshing: true}
	tree.Levels["/w/src/util"] = LevelState{Kind: LevelReady, Refreshing: true}
	state.Failed("pane", "/w", RemoteFailure{Code: "gateway/internal", Message: "boom"})
	root := tree.Levels["/w"]
	if root.Kind != LevelReady || root.Failure == nil || root.Failure.Message != "boom" {
		t.Fatalf("root level = %+v, want the kept listing with its failure", root)
	}
	for _, path := range []string{"/w/src", "/w/src/util"} {
		if tree.Levels[path].Refreshing {
			t.Fatalf("level %q still refreshes below a failed directory: %+v", path, tree.Levels[path])
		}
	}
	// A never-listed directory records the failure itself.
	state.Failed("pane", "/w/gone", RemoteFailure{Code: "workspace-file/not-found"})
	if got := tree.Levels["/w/gone"]; got.Kind != LevelFailed || got.Failure == nil {
		t.Fatalf("unlisted failure = %+v, want a failed level", got)
	}
}

func TestToggled(t *testing.T) {
	state := NewFilesState()
	state.Start("pane", "/w")
	state.Toggled("pane", "/w/src")
	if !containsPath(state.ByPane["pane"].Tree.Expanded, "/w/src") {
		t.Fatal("toggle did not expand the directory")
	}
	state.Toggled("pane", "/w/src")
	if containsPath(state.ByPane["pane"].Tree.Expanded, "/w/src") {
		t.Fatal("toggle did not collapse the directory")
	}
}

func TestShownResizedAndForget(t *testing.T) {
	state := NewFilesState()
	state.Shown("pane", true)
	state.SearchBarShown("pane", true)
	state.Resized("pane", 320)
	pane := state.ByPane["pane"]
	if pane.Open == nil || !*pane.Open || !pane.SearchBarOpen || pane.Width != 320 {
		t.Fatalf("pane = %+v, want it shown, with a bar and 320px", pane)
	}
	state.Forget("pane")
	if _, known := state.ByPane["pane"]; known {
		t.Fatal("forget kept the pane's record")
	}
}

func TestQueriedEndsSearchOnBlank(t *testing.T) {
	state := NewFilesState()
	state.Queried("pane", "needle")
	if got := state.ByPane["pane"].Query; got != "needle" {
		t.Fatalf("query = %q", got)
	}
	state.Searching("pane")
	if state.ByPane["pane"].Search == nil || !state.ByPane["pane"].Search.Pending {
		t.Fatalf("search = %+v, want a pending one", state.ByPane["pane"].Search)
	}
	state.Searched("pane", FilesSearchResult{Kind: SearchFound, Query: "needle", Count: 2})
	search := state.ByPane["pane"].Search
	if search.Pending || search.Result == nil || search.Result.Count != 2 {
		t.Fatalf("search = %+v, want the settled result", search)
	}
	// A blank query ends the search and drops the result.
	state.Queried("pane", "  ")
	if state.ByPane["pane"].Search != nil {
		t.Fatalf("search = %+v after a blank query, want none", state.ByPane["pane"].Search)
	}
	// A blank query also ignores later writes.
	state.Searching("pane")
	state.Searched("pane", FilesSearchResult{Kind: SearchFound})
	if state.ByPane["pane"].Search != nil {
		t.Fatal("a blank query recorded a search")
	}
}

func TestSearchingKeepsAFoundResultOnly(t *testing.T) {
	state := NewFilesState()
	state.Queried("pane", "needle")
	state.Searched("pane", FilesSearchResult{Kind: SearchFound, Count: 1})
	state.Searching("pane")
	if search := state.ByPane["pane"].Search; search.Result == nil || !search.Pending {
		t.Fatalf("search = %+v, want the last found result kept while pending", search)
	}
	state.Searched("pane", FilesSearchResult{Kind: SearchFailed})
	state.Searching("pane")
	if search := state.ByPane["pane"].Search; search.Result != nil {
		t.Fatalf("search = %+v, want a failed result dropped when searching again", search)
	}
}

func TestSearchToggledUsesTheResultTree(t *testing.T) {
	state := NewFilesState()
	state.Queried("pane", "needle")
	failed := SearchFailureOf("needle", RemoteFailure{Code: "gateway/internal"})
	state.Searched("pane", failed)
	state.SearchToggled("pane", "/w/src")
	if state.ByPane["pane"].Search.Result.Tree != nil {
		t.Fatal("a failed result has no tree to toggle")
	}
	tree := BuildSearchTree("/w", []SearchMatch{{Path: "src/main.go", Kind: KindFile}})
	state.Searched("pane", FilesSearchResult{Kind: SearchFound, Query: "needle", Tree: &tree, Count: 1})
	state.SearchToggled("pane", "/w/src")
	if containsPath(state.ByPane["pane"].Search.Result.Tree.Expanded, "/w/src") {
		t.Fatal("search toggle did not collapse the directory")
	}
	state.SearchToggled("pane", "/w/src")
	if !containsPath(state.ByPane["pane"].Search.Result.Tree.Expanded, "/w/src") {
		t.Fatal("search toggle did not reopen the directory")
	}
}

func TestNavigatorGeometry(t *testing.T) {
	measured := func(value float32) *float32 { return &value }
	cases := []struct {
		name      string
		available *float32
		width     float32
		want      Geometry
	}{
		{"unmeasured narrow", nil, 100, Geometry{Minimum: 180, Maximum: 180, Width: 180}},
		{"unmeasured wide", nil, 300, Geometry{Minimum: 180, Maximum: 300, Width: 300}},
		{"narrow row floats", measured(500), 260, Geometry{Minimum: 180, Maximum: 380, Width: 260}},
		{"narrow row clamps", measured(500), 500, Geometry{Minimum: 180, Maximum: 380, Width: 380}},
		{"narrow row minimum", measured(300), 260, Geometry{Minimum: 180, Maximum: 180, Width: 180}},
		{"wide row pushes", measured(700), 260, Geometry{Minimum: 180, Maximum: 364, Width: 260}},
		{"wide row clamps", measured(700), 700, Geometry{Minimum: 180, Maximum: 364, Width: 364}},
		{"wide row room", measured(560), 260, Geometry{Minimum: 180, Maximum: 224, Width: 224}},
		{"no room", measured(100), 260, Geometry{Minimum: 0, Maximum: 0, Width: 0}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := NavigatorGeometry(test.available, test.width); got != test.want {
				t.Fatalf("NavigatorGeometry = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestChildPath(t *testing.T) {
	cases := []struct{ parent, name, want string }{
		{"/w", "a", "/w/a"},
		{"/w/", "a", "/w/a"},
		{`C:\w\`, "a", `C:\w/a`},
		{"/", "a", "/a"},
		{"", "a", "/a"},
	}
	for _, test := range cases {
		if got := ChildPath(test.parent, test.name); got != test.want {
			t.Errorf("ChildPath(%q, %q) = %q, want %q", test.parent, test.name, got, test.want)
		}
	}
}

func TestLocateFile(t *testing.T) {
	tree := readyTree("/w", map[string][]WorkspaceDirectoryEntry{
		"/w": {
			{Name: "src", Type: KindDirectory},
			{Name: "README.md", Type: KindFile},
		},
		"/w/src": {
			{Name: "main.go", Type: KindFile},
		},
	})
	location, pending := LocateFile(*tree, "src/main.go")
	if pending {
		t.Fatal("a fully listed file must not be pending")
	}
	if location.Current != "/w/src/main.go" {
		t.Fatalf("current = %q, want the file's tree key", location.Current)
	}
	if len(location.Ancestors) != 1 || location.Ancestors[0].Parent != "/w" || location.Ancestors[0].Path != "/w/src" {
		t.Fatalf("ancestors = %+v, want one listed ancestor", location.Ancestors)
	}
	// A missing ancestor level is pending while it loads, and settled when it is
	// simply absent.
	delete(tree.Levels, "/w/src")
	if _, pending := LocateFile(*tree, "src/main.go"); !pending {
		t.Fatal("an unlisted ancestor level must report pending")
	}
	tree.Levels["/w/src"] = ReadyLevel(DirLevel{Entries: []WorkspaceDirectoryEntry{{Name: "other.go", Type: KindFile}}})
	location, pending = LocateFile(*tree, "src/main.go")
	if pending || location.Current != "" {
		t.Fatalf("location = %+v pending=%v, want an absent file", location, pending)
	}
	// A refreshing level may yet list the name, so it reports pending.
	tree.Levels["/w/src"] = LevelState{Kind: LevelReady, Refreshing: true}
	if _, pending := LocateFile(*tree, "src/main.go"); !pending {
		t.Fatal("a refreshing level must report pending for a missing name")
	}
	if _, pending := LocateFile(*tree, ""); pending {
		t.Fatal("an empty relative path is not pending")
	}
}

func TestLocateFileMatchesWindowsNamesCaselessly(t *testing.T) {
	tree := readyTree(`C:\w`, map[string][]WorkspaceDirectoryEntry{
		`C:\w`:     {{Name: "Src", Type: KindDirectory}},
		`C:\w/Src`: {{Name: "Main.go", Type: KindFile}},
	})
	location, _ := LocateFile(*tree, "src/main.go")
	if location.Current != `C:\w/Src/Main.go` {
		t.Fatalf("current = %q, want the listing's spelling", location.Current)
	}
}

func TestRelativeFileOf(t *testing.T) {
	root := "/w"
	cases := []struct {
		address, session, root, want string
		ok                           bool
	}{
		{SessionFileAddress("s1", "src/main.go"), "s1", root, "src/main.go", true},
		{SessionFileAddress("s1", "/w/src/main.go"), "s1", root, "src/main.go", true},
		{SessionFileAddress("s2", "src/main.go"), "s1", root, "", false},
		{SessionFileAddress("s1", "/other/src/main.go"), "s1", root, "", false},
		{AbsoluteFileAddress("/w/src/main.go"), "s1", root, "", false},
		{SessionFileAddress("s1", "../escape"), "s1", root, "", false},
		{SessionFileAddress("s1", ""), "s1", root, "", false},
		{"not-an-address", "s1", root, "", false},
		{SessionFileAddress("s1", `src\main.go`), "s1", root, "src/main.go", true},
	}
	for _, test := range cases {
		got, ok := RelativeFileOf(test.address, test.session, test.root)
		if ok != test.ok || got != test.want {
			t.Errorf("RelativeFileOf(%q, %q) = (%q, %v), want (%q, %v)", test.address, test.session, got, ok, test.want, test.ok)
		}
	}
	// A Windows root matches its children regardless of case.
	if got, ok := RelativeFileOf(SessionFileAddress("s1", `C:/W/Src/Main.go`), "s1", `C:\w`); !ok || got != "Src/Main.go" {
		t.Fatalf("windows relative = (%q, %v), want Src/Main.go", got, ok)
	}
}
