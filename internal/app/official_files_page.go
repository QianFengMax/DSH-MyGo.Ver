package app

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"dsh-mygo/internal/features/sidebar/sidebarfiles"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// sidebarFilesPane is one Session's official files page: the ui-sidebar-files
// store and its controller, keyed by the right-sidebar pane it renders in.
type sidebarFilesPane struct {
	state      *sidebarfiles.FilesState
	controller *sidebarfiles.Controller
	deps       sidebarfiles.Deps
	// root and sessionID say which workspace and Session this pane belongs to:
	// a pane is one Session's view of one project, so switching either starts a
	// fresh navigator while the other Sessions keep theirs.
	root      string
	sessionID string
	// query is the search field's text; lastQuery is the value the controller
	// was last told about, so one frame's typing starts one search.
	query      string
	lastQuery  string
	searchOpen bool
	showHidden bool
	// treeView and searchTreeView keep each list's place and measured rows, so
	// a frame builds only the rows the window shows.
	treeView       *sidebarfiles.TreeView
	searchTreeView *sidebarfiles.TreeView
	// dockPane names the dock pane this navigator belongs to; a pane that the
	// surface merged away takes its navigator and its watchers with it.
	dockPane string
}

// sidebarFilesPage draws the official FilesBody page for one Session pane. The
// root is the project directory the Host reports; no watch capability is wired
// yet, so automatic reread stays off until the tree's reload control runs.
func (a *desktop) sidebarFilesPage(c *ui.Context, pane *nativeWorkspaceSession) {
	root := a.project.Path
	if root == "" {
		a.rightbarNote(c, rightbarCopy(c, "没有可浏览的工作区。", "No workspace to browse."))
		return
	}
	if a.sidebarFiles == nil {
		a.sidebarFiles = map[string]*sidebarFilesPane{}
	}
	relative := func(path string) string {
		if path == "" || path == root {
			return "."
		}
		if rel, err := filepath.Rel(root, path); err == nil {
			return rel
		}
		return path
	}
	// The navigator's view state (tree scroll, measured rows, search field) is
	// per docked pane, as the official store keys it by pane id: two panes of one
	// Session draw their own trees, and sharing one TreeView would bind its
	// scroll handles twice in a frame (store.ts:145-167, PreviewFrame.tsx:24-30).
	a.sweepSidebarFiles(a.sessionID)
	contentPane := a.rightbarContentPaneKey()
	paneKey := a.sessionID + "\x00" + pane.id + "\x00" + contentPane
	search := a.localWorkspaceSearch(root)
	files := a.sidebarFiles[paneKey]
	if files != nil && (files.root != root || files.sessionID != a.sessionID) {
		delete(a.sidebarFiles, paneKey)
		files = nil
	}
	if files == nil {
		files = &sidebarFilesPane{
			state:          sidebarfiles.NewFilesState(),
			root:           root,
			sessionID:      a.sessionID,
			treeView:       sidebarfiles.NewTreeView(),
			searchTreeView: sidebarfiles.NewTreeView(),
			dockPane:       contentPane,
		}
		mountEntryMenu := func(frame *ui.Context, target ui.Element, entry sidebarfiles.TreeEntry, directory bool) {
			path := filepath.FromSlash(entry.Path)
			if !filepath.IsAbs(path) {
				path = filepath.Join(root, path)
			}
			a.mountFileActionMenu(frame, target, fileActionSource{Path: path, DirectoryTarget: directory, SessionID: files.sessionID, ProjectPath: root})
		}
		deps := sidebarfiles.Deps{
			// List answers one directory level from the same filesystem reader the
			// pane's older tree used, so paths and failures stay comparable.
			List: func(dir string) (sidebarfiles.DirLevel, error) {
				contents := readNativeWorkspace(root, relative(dir), "")
				if contents.err != nil {
					return sidebarfiles.DirLevel{}, contents.err
				}
				level := sidebarfiles.DirLevel{}
				for _, entry := range contents.entries {
					kind := sidebarfiles.KindFile
					if entry.dir {
						kind = sidebarfiles.KindDirectory
					}
					level.Entries = append(level.Entries, sidebarfiles.WorkspaceDirectoryEntry{Name: entry.name, Type: kind})
				}
				return level, nil
			},
			Theme: c.Theme(),
			Glyph: glyph,
			FileIcon: func(path string, size float32) ui.Element {
				if path == "folder" {
					return fileTypeImage(c, "folder", size)
				}
				return fileTypeIcon(c, path, size)
			},
			// Watch drives the automatic reread the official page gets from its
			// directory watch (face.ts:44-80, directory-node.ts:118-132). The
			// watcher reports batches, so a burst of edits rereads once.
			Watch: func(dir string, changed func()) (func(), error) {
				// Views rendered without a running shell (unit tests, previews)
				// carry no desktop context; the watcher still needs a live one.
				parent := a.ctx
				if parent == nil {
					parent = context.Background()
				}
				ctx, cancel := context.WithCancel(parent)
				watcher, err := mygo.WatchFiles(ctx, dir, mygo.FileWatchOptions{
					Debounce:   150 * time.Millisecond,
					MaxEntries: 4096,
				})
				if err != nil {
					cancel()
					return nil, err
				}
				go func() {
					for {
						events, err := watcher.Next(ctx)
						if err != nil {
							return
						}
						if len(events) > 0 {
							changed()
						}
					}
				}()
				return func() {
					cancel()
					watcher.Close()
				}, nil
			},
			Open: func(entry sidebarfiles.TreeEntry) {
				a.openNativeWorkspaceFile(pane, relative(entry.Path))
				c.Invalidate()
			},
			FileMenu: func(frame *ui.Context, target ui.Element, entry sidebarfiles.TreeEntry) {
				mountEntryMenu(frame, target, entry, false)
			},
			DirectoryMenu: func(frame *ui.Context, target ui.Element, entry sidebarfiles.TreeEntry) {
				mountEntryMenu(frame, target, entry, true)
			},
			Redraw: c.Invalidate,
		}
		// The header's search toggle and the search bar's own tools keep their
		// state in this pane and ask for a redraw (FilesBody.tsx:98-114,
		// FileNavigator.tsx:349-391).
		deps.FocusSearch = func() {
			files.searchOpen = true
			c.Invalidate()
		}
		deps.SetSearchBarOpen = func(open bool) {
			files.searchOpen = open
			c.Invalidate()
		}
		deps.ClearSearch = func() {
			files.query = ""
			c.Invalidate()
		}
		deps.ToggleHiddenEntries = func() {
			files.showHidden = !files.showHidden
			c.Invalidate()
		}
		deps.RetrySearch = func() {
			files.controller.RetrySearch(search, a.sidebarFilesPrefs(files))
		}
		deps.Toggle = func(entry sidebarfiles.TreeEntry, expand bool) { files.controller.Toggle(entry, expand) }
		deps.Reload = func() { files.controller.Reload() }
		deps.SetAutoRefresh = func(enabled bool) { files.controller.SetAutoRefresh(enabled) }
		files.deps = deps
		files.controller = sidebarfiles.NewController(deps, files.state, a.sessionID, pane.id, root)
		files.controller.Start()
		a.sidebarFiles[paneKey] = files
	}
	autoRefresh := true
	var record *sidebarfiles.FilesPaneState
	if record = files.state.Pane(pane.id); record != nil && record.Tree != nil {
		autoRefresh = record.Tree.AutoRefresh
	}
	// Typing starts one search per changed query, as the official navigator does
	// when its query moves (FileNavigator.tsx:764-781).
	if trimmed := strings.TrimSpace(files.query); trimmed != files.lastQuery {
		files.lastQuery = trimmed
		files.state.Queried(pane.id, trimmed)
		if trimmed == "" {
			files.controller.CancelSearch()
		} else {
			files.controller.Search(search, a.sidebarFilesPrefs(files))
		}
	}
	navigator := sidebarfiles.NavigatorInput{
		Page:           true,
		Tree:           files.controller.TreeInput(pane.file),
		TreeView:       files.treeView,
		Query:          &files.query,
		ShowHidden:     files.showHidden,
		SearchBarOpen:  files.searchOpen,
		SearchTreeView: files.searchTreeView,
	}
	if record != nil {
		navigator.Search = record.Search
	}
	navigator.SearchTree = files.controller.SearchTreeInput(pane.file)
	sidebarfiles.Page(c, files.deps, sidebarfiles.PageInput{
		Workspace:   root,
		AutoRefresh: &autoRefresh,
		Navigator:   navigator,
		Actions: func(frame *ui.Context) {
			a.fileHeaderOpenAction(frame, fileActionSource{Path: root, DirectoryTarget: true, SessionID: files.sessionID, ProjectPath: root})
		},
	})
}

// sweepSidebarFiles releases the navigator state of dock panes the surface has
// merged away. Their controllers own directory watches, so a closed split must
// not leave a tree listing a pane nothing draws.
func (a *desktop) sweepSidebarFiles(sessionID string) {
	if len(a.sidebarFiles) == 0 {
		return
	}
	live := map[string]bool{}
	if state := a.rightbarPanel(); state.dock != nil {
		for _, id := range dockkit.DockPaneIDs(state.dock.Layout()) {
			live[string(id)] = true
		}
	}
	for key, files := range a.sidebarFiles {
		if files.sessionID != sessionID || files.dockPane == "" || live[files.dockPane] {
			continue
		}
		if files.controller != nil {
			files.controller.Close()
		}
		delete(a.sidebarFiles, key)
	}
}

// rightbarContentPaneKey names the dock pane the current tab is drawn in. The
// files navigator keeps one view state per pane, so a split (or a float) never
// binds one tree's scroll handles twice in a frame; before the dock exists the
// empty key keeps the earlier per-Session behavior.
func (a *desktop) rightbarContentPaneKey() string {
	state := a.rightbarPanel()
	if state.dock == nil {
		return ""
	}
	tab := a.rightbarCurrentTab()
	if tab == nil {
		return ""
	}
	pane, err := dockkit.FindTabPane(state.dock.Layout(), dockkit.TabID(tab.id))
	if err != nil {
		return ""
	}
	return string(pane.ID)
}

// sidebarFilesPrefs builds the search preferences one local search runs with.
func (a *desktop) sidebarFilesPrefs(files *sidebarFilesPane) sidebarfiles.SearchPreferences {
	preferences := sidebarfiles.DefaultSearchPreferences()
	preferences.ShowHidden = files.showHidden
	return preferences
}

// localWorkspaceSearch answers a files search from the local filesystem: the
// official page asks the Host's `workspaceFiles.search`, which walks the
// Session's workspace with the query, the exclusion rules, the hidden-entry
// choice, and `.gitignore` (search-workspace.ts:1-7, face.ts:520-532).
//
// The Host leaves ignore files to ripgrep's native rules
// (packages/api/workspace-files/src/search.ts:77-88): nested and parent
// `.gitignore` files, `.git/info/exclude`, global Git excludes, and `.ignore`,
// with `--no-ignore` when `respectGitignore` is false, and case-sensitive
// matching because `core.ignorecase` is not read (types.ts:144-150). VCS
// metadata is excluded either way (search.ts:36,82).
//
// This build serves no Host, so the walk applies the same rules it can read
// itself through sidebarfiles.IgnoreMatcher: the workspace's `.gitignore`
// files and its root `.git/info/exclude`. What it cannot read stays a gap:
// global Git excludes, `.ignore` files, and `.gitignore` files above the
// workspace root. Like ripgrep, an ignored directory is not entered, so a `!`
// rule inside it re-includes nothing.
//
// Two differences remain, both because ripgrep settles them itself: it applies
// `.gitignore` only inside a detected Git repository (`require-git`, on by
// default), and it reads the repository's parent ignore files. The local walk
// has no repository gate and reads the workspace's own files only, so a
// workspace without `.git` still hides what its `.gitignore` names.
func (a *desktop) localWorkspaceSearch(root string) sidebarfiles.SearchWorkspace {
	return func(_ string, request sidebarfiles.WorkspaceSearchRequest, canceled <-chan struct{}) (sidebarfiles.WorkspaceSearchAnswer, *sidebarfiles.RemoteFailure) {
		query := strings.TrimSpace(request.Query)
		if query == "" {
			return sidebarfiles.WorkspaceSearchAnswer{}, nil
		}
		// The Host lists a bounded file set, then matches names or paths and
		// trims the matches; a search past the file cap is incomplete rather
		// than silently shorter (search.ts:44-60,112-120).
		const maxEntries, maxResults = 20000, 2000
		var ignores *sidebarfiles.IgnoreMatcher
		if request.RespectGitignore {
			ignores = sidebarfiles.NewIgnoreMatcher(root)
		}
		excluded := func(rel string) bool {
			for _, path := range request.ExcludedPaths {
				path = strings.Trim(path, "/")
				if path == "" {
					continue
				}
				// A rule with a `/` excludes that exact workspace-relative path
				// and what is below it; a rule without one excludes that name
				// at any depth (workspace-files/src/types.ts:136-141).
				if path == rel || strings.HasPrefix(rel, path+"/") {
					return true
				}
				if strings.Contains(path, "/") {
					continue
				}
				if strings.HasSuffix(rel, "/"+path) || strings.Contains(rel, "/"+path+"/") {
					return true
				}
			}
			return false
		}
		answer := sidebarfiles.WorkspaceSearchAnswer{}
		files := make([]string, 0, 256)
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				// A directory the walk cannot read leaves part of the workspace
				// unsearched (search.ts:48-53,119).
				answer.Incomplete = true
				if path != "" && path != root {
					if entry != nil && entry.IsDir() {
						return filepath.SkipDir
					}
				}
				return nil
			}
			if path == root {
				return nil
			}
			select {
			case <-canceled:
				return filepath.SkipAll
			default:
			}
			if isDir := entry.IsDir(); !request.IncludeHidden && sidebarfiles.IsHiddenEntry(entry.Name()) {
				if isDir {
					return filepath.SkipDir
				}
				return nil
			}
			// A version-control directory never contributes entries, hidden
			// entries shown or not (search.ts:36,82).
			if vcsMetadataNames[entry.Name()] {
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			relative, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return nil
			}
			slash := filepath.ToSlash(relative)
			if skip := excluded(slash); skip {
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if ignores != nil && ignores.Ignored(slash, entry.IsDir()) {
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.IsDir() {
				return nil
			}
			if len(files) >= maxEntries {
				answer.Incomplete = true
				return filepath.SkipAll
			}
			files = append(files, slash)
			return nil
		})
		matches := sidebarfiles.SearchMatchList(query, files)
		if len(matches) > maxResults {
			matches = matches[:maxResults]
			answer.Truncated = true
		}
		answer.Matches = matches
		return answer, nil
	}
}

// vcsMetadataNames are the version-control directories a workspace search
// never lists, hidden entries shown or not (search.ts:36).
var vcsMetadataNames = map[string]bool{
	".git": true, ".svn": true, ".hg": true, ".bzr": true, ".jj": true, ".sl": true,
}
