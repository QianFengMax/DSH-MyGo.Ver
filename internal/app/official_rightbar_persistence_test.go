package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/features/rightbar/dockkit"
)

func rightbarPersistenceDesktop(t *testing.T, dir string) *desktop {
	t.Helper()
	store, err := workspace.Open(filepath.Join(dir, "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	return &desktop{store: store, stateDir: dir}
}

func rightbarPersistencePanel(project, session string) *rightbarPanelState {
	minter := dockkit.NewIDMinter(0)
	surface := dockkit.NewSurface(minter, func(id dockkit.TabID) dockkit.TabRecord {
		return dockkit.TabRecord{ID: id, Kind: "files", ContentID: "sidebar://files", Title: "Files"}
	}, dockkit.ModePush, 2, dockkit.FloatBounds{Width: 1200, Height: 800}, dockkit.CascadePlacement)
	state := &rightbarPanelState{project: project, session: session, dock: surface, minter: minter}
	for id, tab := range surface.Layout().Tabs {
		state.tabs = append(state.tabs, &rightbarTabRecord{id: string(id), kind: tab.Kind})
	}
	return state
}

func rightbarPersistenceAdd(t *testing.T, state *rightbarPanelState, pane dockkit.PaneID, kind, resource, content string) dockkit.TabID {
	t.Helper()
	id := dockkit.TabID(state.minter.Next("tab"))
	if err := state.dock.OpenTab(pane, dockkit.TabRecord{ID: id, Kind: kind, ContentID: content}, -1); err != nil {
		t.Fatal(err)
	}
	state.tabs = append(state.tabs, &rightbarTabRecord{id: string(id), kind: kind, resource: resource, document: documentPreviewState{wrap: true}})
	return id
}

func TestRightbarPersistenceRestartKeepsLayoutAndStableBindings(t *testing.T) {
	dir := t.TempDir()
	a := rightbarPersistenceDesktop(t, dir)
	project := filepath.Join(dir, "project")
	state := rightbarPersistencePanel(project, "session-one")
	first := dockkit.FirstDockPaneID(state.dock.Layout())
	second, err := state.dock.SplitPane(first, dockkit.AxisRow, dockkit.DirectionAfter)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(project, "hello.md")
	text := rightbarPersistenceAdd(t, state, second, "text", file, file)
	browser := rightbarPersistenceAdd(t, state, first, "browser", "", "sidebar://browser")
	state.tabs[len(state.tabs)-1].browser.restoreURL = "https://example.com/"
	state.tabs[len(state.tabs)-1].browser.restoreTitle = "Example"
	float, err := state.dock.FloatTab(browser, &dockkit.FloatRect{X: 35, Y: 45, Width: 400, Height: 300})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.dock.FocusTab(text); err != nil {
		t.Fatal(err)
	}
	state.dock.SetExpanded(true)
	state.dock.SetMode(dockkit.ModeFullscreen)
	a.persistRightbarPanel(state)
	if a.storageError != "" {
		t.Fatal(a.storageError)
	}
	path := a.rightbarPersistencePath(state)
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	restarted := rightbarPersistenceDesktop(t, dir)
	restored := &rightbarPanelState{project: project, session: "session-one"}
	if !restarted.restoreRightbarPanel(restored) {
		t.Fatalf("restore: %s", restarted.storageError)
	}
	if !reflect.DeepEqual(restored.dock.Layout(), state.dock.Layout()) {
		t.Fatalf("layout lost across restart: %#v", restored.dock.Layout())
	}
	if restored.activeID != string(text) || restored.minter.Used() != state.minter.Used() {
		t.Fatal("selection or ID allocation changed")
	}
	pane, _ := dockkit.GetPane(restored.dock.Layout(), dockkit.NodeID(float))
	if pane.Rect == nil || pane.Rect.X != 35 || pane.Rect.Width != 400 {
		t.Fatalf("float geometry lost: %#v", pane)
	}
	for _, tab := range restored.tabs {
		if tab.id == string(text) && tab.resource != file {
			t.Fatal("document resource binding lost")
		}
		if tab.id == string(browser) && (tab.resource != "" || tab.browser.restoreURL != "https://example.com/" || tab.browser.restoreTitle != "Example") {
			t.Fatal("browser checkpoint was lost or placed in resource")
		}
		if tab.browser.page != nil || tab.browser.view != nil || tab.terminal.client != nil || tab.terminal.id != "" || tab.document.text != "" {
			t.Fatal("runtime content restored")
		}
	}
	// A subsequent committed change replaces the existing snapshot on disk.
	restored.dock.SetMode(dockkit.ModePush)
	restarted.persistRightbarPanel(restored)
	third := rightbarPersistenceDesktop(t, dir)
	thirdState := &rightbarPanelState{project: project, session: "session-one"}
	if !third.restoreRightbarPanel(thirdState) || thirdState.dock.Layout().Mode != dockkit.ModePush {
		t.Fatal("replacement did not survive restart")
	}
	if !third.removeRightbarRecord(thirdState, string(browser)) {
		t.Fatal("browser tab could not close")
	}
	third.persistRightbarPanel(thirdState)
	fourth := rightbarPersistenceDesktop(t, dir)
	afterClose := &rightbarPanelState{project: project, session: "session-one"}
	if !fourth.restoreRightbarPanel(afterClose) {
		t.Fatal(fourth.storageError)
	}
	for _, tab := range afterClose.tabs {
		if tab.kind == "browser" || tab.browser.restoreURL != "" {
			t.Fatal("closed browser checkpoint returned after restart")
		}
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("temporary files leaked: %v", entries)
	}
}

func TestRightbarPersistenceProjectsSessionsAndStateDirsAreIsolated(t *testing.T) {
	dir := t.TempDir()
	a := rightbarPersistenceDesktop(t, dir)
	project := filepath.Join(dir, "project")
	state := rightbarPersistencePanel(project, "same-session")
	a.persistRightbarPanel(state)
	for _, scope := range []*rightbarPanelState{{project: project, session: "other-session"}, {project: filepath.Join(dir, "other-project"), session: "same-session"}} {
		if a.restoreRightbarPanel(scope) || scope.dock != nil {
			t.Fatal("restored another scope")
		}
	}
	other := rightbarPersistenceDesktop(t, t.TempDir())
	if other.restoreRightbarPanel(&rightbarPanelState{project: project, session: "same-session"}) {
		t.Fatal("read another app state directory")
	}
	// The exact identity in the envelope must match even when a file is misplaced.
	wrong := &rightbarPanelState{project: project, session: "other-session"}
	data, err := os.ReadFile(a.rightbarPersistencePath(state))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a.rightbarPersistencePath(wrong), data, 0600); err != nil {
		t.Fatal(err)
	}
	if a.restoreRightbarPanel(wrong) || a.storageError == "" {
		t.Fatal("accepted misplaced session data")
	}
}

func TestRightbarPersistenceFiltersWindowContentAndCollapsesEmptyRoot(t *testing.T) {
	dir := t.TempDir()
	a := rightbarPersistenceDesktop(t, dir)
	state := rightbarPersistencePanel(filepath.Join(dir, "project"), "session")
	pane := dockkit.FirstDockPaneID(state.dock.Layout())
	transient := rightbarPersistenceAdd(t, state, pane, "text", "", "sidebar://text/content/window-1")
	file := filepath.Join(state.project, "kept.txt")
	stable := rightbarPersistenceAdd(t, state, pane, "text", file, file)
	a.persistRightbarPanel(state)
	restored := &rightbarPanelState{project: state.project, session: state.session}
	if !a.restoreRightbarPanel(restored) {
		t.Fatal(a.storageError)
	}
	if _, ok := restored.dock.Layout().Tabs[transient]; ok {
		t.Fatal("window content survived restart")
	}
	if _, ok := restored.dock.Layout().Tabs[stable]; !ok {
		t.Fatal("stable resource was filtered")
	}
	for id := range state.dock.Layout().Tabs {
		if id != transient {
			if err := state.dock.CloseTab(id); err != nil {
				t.Fatal(err)
			}
		}
	}
	state.tabs = []*rightbarTabRecord{{id: string(transient), kind: "text"}}
	state.dock.SetExpanded(true)
	state.dock.SetMode(dockkit.ModeFullscreen)
	a.persistRightbarPanel(state)
	empty := &rightbarPanelState{project: state.project, session: state.session}
	if !a.restoreRightbarPanel(empty) {
		t.Fatal(a.storageError)
	}
	if len(empty.tabs) != 0 || empty.dock.Expanded() || empty.dock.Layout().Mode != dockkit.ModePush {
		t.Fatal("empty restored root must collapse in push mode")
	}
}

func TestRightbarPersistenceRejectsDamagedFilesWithoutReplacingThem(t *testing.T) {
	// Hand-authored input exercises the durable boundary independently of the writer.
	const layout = `{"version":1,"project":"PROJECT","session":"s","minted":2,"layout":{"nodes":{"pane1":{"kind":"pane","id":"pane1","host":"dock","tabs":["tab2"],"activeTabId":"tab2"}},"tabs":{"tab2":{"ID":"tab2","Kind":"files","ContentID":"sidebar://files","Title":"Files"}},"rootId":"pane1","floats":[],"activePaneId":"pane1","expanded":true,"mode":"push"}}`
	cases := map[string]string{
		"broken-json":             "{",
		"dangling-root":           strings.Replace(layout, `"rootId":"pane1"`, `"rootId":"pane9"`, 1),
		"active-tab":              strings.Replace(layout, `"activeTabId":"tab2"`, `"activeTabId":"tab1"`, 1),
		"minted-behind":           strings.Replace(layout, `"minted":2`, `"minted":1`, 1),
		"minted-overflow":         strings.Replace(layout, `"minted":2`, `"minted":9223372036854775807`, 1),
		"unknown-mode":            strings.Replace(layout, `"mode":"push"`, `"mode":"overlay"`, 1),
		"orphan-tab":              strings.Replace(layout, `"tabs":["tab2"]`, `"tabs":[]`, 1),
		"missing-required":        strings.Replace(layout, `"expanded":true,`, "", 1),
		"float-without-rectangle": strings.Replace(strings.Replace(layout, `"host":"dock"`, `"host":"float"`, 1), `"floats":[]`, `"floats":["pane1"]`, 1),
		"cyclic-split":            `{"version":1,"project":"PROJECT","session":"s","minted":3,"layout":{"nodes":{"split3":{"kind":"split","id":"split3","axis":"row","children":["split3","pane1"],"sizes":[0.5,0.5]},"pane1":{"kind":"pane","id":"pane1","host":"dock","tabs":[]}},"tabs":{},"rootId":"split3","floats":[],"activePaneId":"pane1","expanded":true,"mode":"push"}}`,
		"unnormalized-split":      `{"version":1,"project":"PROJECT","session":"s","minted":3,"layout":{"nodes":{"split3":{"kind":"split","id":"split3","axis":"row","children":["pane1","pane2"],"sizes":[0.6,0.6]},"pane1":{"kind":"pane","id":"pane1","host":"dock"},"pane2":{"kind":"pane","id":"pane2","host":"dock"}},"tabs":{},"rootId":"split3","floats":[],"activePaneId":"pane1","expanded":true,"mode":"push"}}`,
		"trailing-json":           layout + ` {}`,
		"orphan-checkpoint":       strings.TrimSuffix(layout, "}") + `,"browser":{"tab9":{"url":"https://example.com/","title":"orphan"}}}`,
		"unsafe-checkpoint-url":   strings.Replace(strings.TrimSuffix(layout, "}")+`,"browser":{"tab2":{"url":"javascript:alert(1)","title":"unsafe"}}}`, `"Kind":"files"`, `"Kind":"browser"`, 1),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			a := rightbarPersistenceDesktop(t, dir)
			state := rightbarPersistencePanel(filepath.Join(dir, "project"), "s")
			projectJSON, _ := json.Marshal(state.project)
			data := []byte(strings.ReplaceAll(raw, `"PROJECT"`, string(projectJSON)))
			path := a.rightbarPersistencePath(state)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			if a.restoreRightbarPanel(state) || a.storageError == "" {
				t.Fatal("damaged layout was accepted silently")
			}
			a.persistRightbarPanel(state)
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(after, data) {
				t.Fatal("damaged original was destroyed by default state")
			}
		})
	}
}

func TestRightbarPersistenceUnchangedAndInvalidSnapshotsPreserveFile(t *testing.T) {
	dir := t.TempDir()
	a := rightbarPersistenceDesktop(t, dir)
	state := rightbarPersistencePanel(filepath.Join(dir, "project"), "s")
	a.persistRightbarPanel(state)
	path := a.rightbarPersistencePath(state)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	marker := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	if err := os.Chtimes(path, marker, marker); err != nil {
		t.Fatal(err)
	}
	a.persistRightbarPanel(state)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(marker) {
		t.Fatal("unchanged layout rewrote the file")
	}
	state.tabs = nil
	a.persistRightbarPanel(state)
	if a.storageError == "" {
		t.Fatal("invalid content references were silently saved")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, after) {
		t.Fatal("failed save replaced the prior snapshot")
	}
}

func TestRightbarPersistenceRealPanelInitializationRestoresBeforeDefaults(t *testing.T) {
	dir := t.TempDir()
	a := rightbarPersistenceDesktop(t, dir)
	a.project = workspace.Project{Path: filepath.Join(dir, "project")}
	a.sessionID = "session"
	a.syncNativeWorkspace()
	state := a.rightbarPanel()
	tab := a.openRightbarRecord("files", "", false)
	if tab == nil {
		t.Fatal("files tab not registered")
	}
	state.dock.SetExpanded(true)
	state.dock.SetMode(dockkit.ModeFullscreen)
	a.persistRightbarPanel(state)
	if a.storageError != "" {
		t.Fatal(a.storageError)
	}
	restarted := rightbarPersistenceDesktop(t, dir)
	restarted.project, restarted.sessionID = a.project, a.sessionID
	restarted.syncNativeWorkspace()
	restored := restarted.rightbarPanel()
	if len(restored.tabs) != 1 || restored.activeID != tab.id || restored.tab != "files" {
		t.Fatal("initialization replaced saved selection with defaults")
	}
	if !restarted.rightbarPaneOpen() || restored.dock.Layout().Mode != dockkit.ModeFullscreen {
		t.Fatal("initialization did not reopen saved expanded panel")
	}
	newTab := restarted.openRightbarRecord("browser", "", false)
	if newTab == nil || newTab.id == tab.id {
		t.Fatal("restored ID allocator reused an existing ID")
	}
	if restarted.storageError != "" {
		t.Fatal(restarted.storageError)
	}
}

func TestRightbarPersistenceWithoutConfiguredStateDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	state := rightbarPersistencePanel(filepath.Join(dir, "project"), "s")
	for _, a := range []*desktop{{}, {stateDir: dir}, rightbarPersistenceDesktop(t, dir)} {
		if a.store != nil {
			a.stateDir = ""
		}
		if a.restoreRightbarPanel(state) {
			t.Fatal("restored with no configured state")
		}
		a.persistRightbarPanel(state)
		if a.storageError != "" || a.rightbarPersistencePath(state) != "" {
			t.Fatal("unexpected persistence without state")
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "sidebar-right")); !os.IsNotExist(err) {
		t.Fatalf("unconfigured state created files: %v", err)
	}
}

func TestRightbarPersistenceRetainsDetachedReturnSlot(t *testing.T) {
	for _, settle := range []bool{false, true} {
		name := "source-alive"
		if settle {
			name = "source-settled"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			a := rightbarPersistenceDesktop(t, dir)
			state := rightbarPersistencePanel(filepath.Join(dir, "project"), "home")
			first := dockkit.FirstDockPaneID(state.dock.Layout())
			home, err := state.dock.SplitPane(first, dockkit.AxisRow, dockkit.DirectionBefore)
			if err != nil {
				t.Fatal(err)
			}
			root := state.dock.Layout().RootID
			if err := state.dock.ResizeSplit(dockkit.SplitID(root), []float64{.3, .7}, 0); err != nil {
				t.Fatal(err)
			}
			var before, after dockkit.TabID
			if !settle {
				before = rightbarPersistenceAdd(t, state, home, "text", "before.md", "before.md")
			}
			tab := rightbarPersistenceAdd(t, state, home, "text", "detached.md", "detached.md")
			if !settle {
				after = rightbarPersistenceAdd(t, state, home, "text", "after.md", "after.md")
				for index, id := range []dockkit.TabID{before, tab, after} {
					if err := state.dock.ReorderTab(id, index); err != nil {
						t.Fatal(err)
					}
				}
			}
			floating, err := state.dock.FloatTab(tab, nil)
			if err != nil {
				t.Fatal(err)
			}
			state.dock.Settle()
			a.persistRightbarPanel(state)
			if a.storageError != "" {
				t.Fatal(a.storageError)
			}
			data, err := os.ReadFile(a.rightbarPersistencePath(state))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(data, []byte("returnSlot")) {
				t.Fatal("snapshot omitted return location")
			}
			restarted := rightbarPersistenceDesktop(t, dir)
			restored := &rightbarPanelState{project: state.project, session: state.session}
			if !restarted.restoreRightbarPanel(restored) {
				t.Fatal(restarted.storageError)
			}
			if err := restored.dock.DockPaneHome(floating); err != nil {
				t.Fatal(err)
			}
			pane, err := dockkit.GetPane(restored.dock.Layout(), home.NodeID())
			if err != nil {
				t.Fatal(err)
			}
			want := []dockkit.TabID{tab}
			if !settle {
				want = []dockkit.TabID{before, tab, after}
			}
			if !reflect.DeepEqual(pane.Tabs, want) || pane.ActiveTabID != tab {
				t.Fatalf("returned strip = %v, want %v", pane.Tabs, want)
			}
			split, err := dockkit.GetSplit(restored.dock.Layout(), root)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(split.Children, []dockkit.NodeID{home.NodeID(), first.NodeID()}) || !reflect.DeepEqual(split.Sizes, []float64{.3, .7}) {
				t.Fatalf("return lost split position: %+v", split)
			}
		})
	}
}

func TestRightbarPersistenceLegacyFloatAndInvalidReturnSlot(t *testing.T) {
	state := rightbarPersistencePanel("project", "legacy")
	first := dockkit.FirstDockPaneID(state.dock.Layout())
	tab := rightbarPersistenceAdd(t, state, first, "text", "kept.md", "kept.md")
	floating, err := state.dock.FloatTab(tab, nil)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := snapshotRightbarPanel(state)
	if err != nil {
		t.Fatal(err)
	}
	node := saved.Layout.Nodes[floating.NodeID()]
	valid := *node.ReturnSlot
	for _, name := range []string{"unminted source", "negative index", "duplicate neighbour"} {
		t.Run(name, func(t *testing.T) {
			slot := valid
			switch name {
			case "unminted source":
				slot.PaneID = "pane999999"
			case "negative index":
				slot.Index = -1
			case "duplicate neighbour":
				slot.BeforeTabID, slot.AfterTabID = "tab2", "tab2"
			}
			node.ReturnSlot = &slot
			saved.Layout.Nodes[floating.NodeID()] = node
			if _, _, err := saved.restore(); err == nil {
				t.Fatal("invalid historical return location accepted")
			}
		})
	}
	node.ReturnSlot = nil
	saved.Layout.Nodes[floating.NodeID()] = node
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("returnSlot")) {
		t.Fatal("legacy snapshot acquired a required return slot")
	}
	var legacy rightbarSavedPanel
	if err := decodeRightbarSnapshot(data, &legacy); err != nil {
		t.Fatal(err)
	}
	restored, _, err := legacy.restore()
	if err != nil {
		t.Fatal(err)
	}
	if err := restored.DockPaneHome(floating); err != nil {
		t.Fatal(err)
	}
	pane, _ := dockkit.GetPane(restored.Layout(), first.NodeID())
	if !reflect.DeepEqual(pane.Tabs, []dockkit.TabID{"tab2", tab}) {
		t.Fatalf("legacy fallback strip = %v", pane.Tabs)
	}
}
