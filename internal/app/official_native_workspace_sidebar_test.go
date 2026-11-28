package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

func sidebarSearchFixture() *desktop {
	now := time.Now().UnixMilli()
	return &desktop{
		projects: []workspace.Project{{Path: "project-a", Name: "Alpha"}, {Path: "project-b", Name: "Beta"}},
		project:  workspace.Project{Path: "project-a", Name: "Alpha"},
		sessions: []dsh.Session{
			{ID: "title-match", Title: "Needle title", UpdatedAt: now - 120000},
			{ID: "body-match", Title: "Conversation history", UpdatedAt: now - 60000},
			{ID: "archived", Title: "Needle archived"},
			{ID: "child", Title: "Needle child", Origin: subagentOrigin},
		},
		workspaceSessions: map[string][]dsh.Session{"project-b": {{ID: "other-body", Title: "Other conversation"}}},
		archivedSessions:  map[string]bool{"archived": true},
		workspaceQuery:    "needle",
		nativeWorkspace: nativeWorkspaceState{sidebar: sidebarState{search: sidebarSearch{query: "needle", projects: map[string]*sidebarSearchPage{
			"project-a": {items: []sidebarSearchHit{{SessionID: "body-match", Snippet: "needle inside the conversation"}, {SessionID: "title-match", Snippet: "needle title and body"}, {SessionID: "body-match", Snippet: "duplicate"}, {SessionID: "child"}, {SessionID: "archived"}, {SessionID: "unknown"}, {SessionID: "other-body", Snippet: "wrong workspace"}}},
			"project-b": {items: []sidebarSearchHit{{SessionID: "other-body", Snippet: "needle in another workspace"}}},
		}}}},
	}
}

func sidebarResultIDs(rows []sidebarSearchRow) []string {
	ids := make([]string, len(rows))
	for i := range rows {
		ids[i] = rows[i].session.ID
	}
	return ids
}

func TestSidebarSearchMergesContentMatchesAndDeduplicatesSessions(t *testing.T) {
	a := sidebarSearchFixture()
	rows, more := a.sidebarSearchResults()
	want := []string{"title-match", "body-match", "other-body"}
	if more || !reflect.DeepEqual(sidebarResultIDs(rows), want) {
		t.Fatalf("rows=%v more=%v, want %v", sidebarResultIDs(rows), more, want)
	}
	if rows[0].snippet != "needle title and body" || rows[1].snippet != "needle inside the conversation" || rows[2].snippet != "needle in another workspace" {
		t.Fatalf("lost or crossed content snippets: %#v", rows)
	}
	a.showArchived = true
	rows, _ = a.sidebarSearchResults()
	if !reflect.DeepEqual(sidebarResultIDs(rows), []string{"title-match", "archived", "body-match", "other-body"}) {
		t.Fatalf("show archived results: %v", sidebarResultIDs(rows))
	}
}

func TestSidebarDoesNotPollAnUninitializedClient(t *testing.T) {
	a := &desktop{client: &dsh.Client{}, project: workspace.Project{Path: "project"}, projects: []workspace.Project{{Path: "project"}}, workspaceQuery: "needle"}
	if a.sidebarClient("project") != nil {
		t.Fatal("uninitialized runtime was treated as connected")
	}
	a.syncSidebarSearch()
	page := a.nativeWorkspace.sidebar.search.projects["project"]
	if page == nil || page.loading || page.err == nil {
		t.Fatalf("unconnected search did not expose its availability error: %#v", page)
	}
}

func TestSidebarProjectSwitchPreservesSidebarRequests(t *testing.T) {
	reading := &sidebarReading{ready: true}
	a := &desktop{project: workspace.Project{Path: "first"}, nativeWorkspace: nativeWorkspaceState{project: "first", sessions: map[string]*nativeWorkspaceSession{"old": {}}, sidebar: sidebarState{reading: map[string]*sidebarReading{"first": reading}, search: sidebarSearch{query: "needle"}}}}
	a.project.Path = "second"
	a.syncNativeWorkspace()
	if a.nativeWorkspace.project != "second" || a.nativeWorkspace.sessions != nil {
		t.Fatal("project switch retained old files pane")
	}
	if a.nativeWorkspace.sidebar.reading["first"] != reading || a.nativeWorkspace.sidebar.search.query != "needle" {
		t.Fatal("project switch discarded sidebar reading or search state")
	}
}

func TestSidebarSearchDropsSupersededContentAndUsesRenamedTitles(t *testing.T) {
	a := sidebarSearchFixture()
	a.workspaceQuery = "renamed"
	a.sessionNames = map[string]string{"body-match": "Renamed conversation"}
	rows, _ := a.sidebarSearchResults()
	if !reflect.DeepEqual(sidebarResultIDs(rows), []string{"body-match"}) || rows[0].snippet != "" {
		t.Fatalf("stale content result survived query change: %#v", rows)
	}
	a.workspaceQuery = " "
	rows, more := a.sidebarSearchResults()
	if len(rows) != 0 || more {
		t.Fatalf("cleared query retained rows: %#v", rows)
	}
}

func TestSidebarSearchBoundsTheCompleteMergedResult(t *testing.T) {
	a := sidebarSearchFixture()
	a.sessions = nil
	for i := 0; i < sidebarSearchLimit+3; i++ {
		a.sessions = append(a.sessions, dsh.Session{ID: fmt.Sprintf("match-%d", i), Title: "Needle title", UpdatedAt: int64(i)})
	}
	rows, more := a.sidebarSearchResults()
	if len(rows) != sidebarSearchLimit || !more || rows[0].session.ID != "match-22" {
		t.Fatalf("merged limit/order: rows=%v more=%v", sidebarResultIDs(rows), more)
	}
}

func TestSidebarSearchMatchesVisibleNamesAndOpaqueIDs(t *testing.T) {
	for _, tc := range []struct {
		query, title, workspace, id string
		match                       bool
	}{
		{"CAFE", "Ｃａｆé conversation", "", "", true},
		{"cpt", "Compact history", "", "", true},
		{"omp", "Compact history", "", "", true},
		{"mpt", "Compact history", "", "", false},
		{"needle beta", "Needle history", "Beta", "", true},
		{"1234", "Conversation", "Alpha", "session-1234-ab", true},
		{"s14", "Conversation", "Alpha", "session-1234-ab", false},
	} {
		if got := sidebarSearchScore(tc.query, tc.title, tc.workspace, tc.id) > 0; got != tc.match {
			t.Errorf("query %q title %q workspace %q id %q = %v, want %v", tc.query, tc.title, tc.workspace, tc.id, got, tc.match)
		}
	}
}

func TestSidebarManualUnreadRequiresReentryAndVisibleCompletedTurn(t *testing.T) {
	a := &desktop{}
	record := sidebarReadRecord{SessionID: "chat", CompletedTurn: 4, ReadTurn: 4, ManualUnread: true}
	if _, ok := a.sidebarAcknowledgement(record, false); ok {
		t.Fatal("manual unread cleared just by rendering its current Session")
	}
	if _, ok := a.sidebarAcknowledgement(record, true); ok {
		t.Fatal("Session acknowledged a completed turn before its events arrived")
	}
	a.sessionMeta.turnEnds = map[int]int64{4: 1}
	action, ok := a.sidebarAcknowledgement(record, true)
	if !ok || action.Type != "read" || action.ThroughTurn == nil || *action.ThroughTurn != 4 {
		t.Fatalf("reentry did not explicitly clear reminder: %#v, %v", action, ok)
	}
	record.ReadTurn = 3
	action, ok = a.sidebarAcknowledgement(record, false)
	if !ok || action.Type != "acknowledge" {
		t.Fatalf("visible new completion was not acknowledged: %#v, %v", action, ok)
	}
	a.sessionMeta.turnEnds = nil
	a.sessionMeta.turnStarts = map[int]int64{5: 1}
	if _, ok := a.sidebarAcknowledgement(record, false); !ok {
		t.Fatal("following turn did not confirm earlier completion reached view")
	}
}

func TestSidebarInstalledSDKReadingActionsAndSearch(t *testing.T) {
	root := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if root == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT to exercise actual Host reading state and content search")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	state, cwd := t.TempDir(), t.TempDir()
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: root, StateDir: state, ManagementStateDir: state, WorkingDirectory: cwd})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	})
	session, err := client.Create(ctx, cwd)
	if err != nil {
		t.Fatal(err)
	}
	project := workspace.Project{Path: cwd, Name: "Host reading test"}
	reading := &sidebarReading{client: client}
	a := &desktop{ctx: ctx, client: client, project: project, projects: []workspace.Project{project}, sessions: []dsh.Session{session}, nativeWorkspace: nativeWorkspaceState{sidebar: sidebarState{reading: map[string]*sidebarReading{cwd: reading}}}}
	a.refreshSidebarReading(cwd, reading, "", sidebarReadAction{})
	if !reading.ready {
		t.Fatalf("actual Host reading baseline unavailable: %v", reading.err)
	}
	a.markSidebarSession(cwd, session.ID, true)
	if !reading.ready || !reading.items[session.ID].ManualUnread {
		t.Fatalf("actual mark unread was not confirmed: %#v, %v", reading.items[session.ID], reading.err)
	}
	a.markSidebarSession(cwd, session.ID, false)
	if !reading.ready || reading.items[session.ID].ManualUnread {
		t.Fatalf("actual mark read was not confirmed: %#v, %v", reading.items[session.ID], reading.err)
	}
	a.workspaceQuery = "no-such-content-sidebar-regression"
	a.syncSidebarSearch()
	page := a.nativeWorkspace.sidebar.search.projects[cwd]
	if page == nil || page.loading || page.err != nil || len(page.items) != 0 {
		t.Fatalf("actual Host empty content search: %#v", page)
	}
	// A nonexistent Session is rejected by the same Host endpoint used by the menu.
	_, err = client.Call(ctx, "sessionStatus", "mark", "missing-sidebar-session", sidebarReadAction{Type: "unread"})
	if err == nil {
		t.Fatal("actual Host accepted a nonexistent Session")
	}
	a.markSidebarSession(cwd, session.ID, true)
	if !reading.ready || !reading.items[session.ID].ManualUnread {
		t.Fatalf("actual Host unread mark was not confirmed before disconnect: %#v, %v", reading.items[session.ID], reading.err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("close SDK to exercise a failed menu action: %v", err)
	}
	a.markSidebarSession(cwd, session.ID, false)
	if reading.ready || reading.err == nil || !reading.items[session.ID].ManualUnread || a.notice == "" {
		t.Fatalf("failed read mark was presented as success: ready=%v record=%#v err=%v notice=%q", reading.ready, reading.items[session.ID], reading.err, a.notice)
	}
}

func TestSidebarReadingRejectsUnconfirmedOrMalformedSnapshots(t *testing.T) {
	for _, raw := range []string{"{}", "null", `{"items":[{"sessionId":"chat","completedTurn":1,"readTurn":2}]}`, `{"items":[{"sessionId":""}]}`} {
		if _, err := decodeSidebarReading(json.RawMessage(raw)); err == nil {
			t.Errorf("accepted invalid Host snapshot %s", raw)
		}
	}
	items, err := decodeSidebarReading(json.RawMessage(`{"items":[{"sessionId":"chat","completedTurn":0,"readTurn":0,"manualUnread":true}]}`))
	if err != nil || !items["chat"].unread() {
		t.Fatalf("manual unread on an empty Session lost: %#v, %v", items, err)
	}
}

func saveSidebarEvidence(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	path := filepath.Join(".research", "builds", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, view.Image()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("saved native-render screenshot: %s", path)
}

func TestSidebarRightClickOffersReadingActionWithoutFalseSuccess(t *testing.T) {
	session := dsh.Session{ID: "menu-session", Title: "Right-click this conversation"}
	a := &desktop{project: workspace.Project{Path: "project"}, stateDir: t.TempDir()}
	view := ui.NewTester(func(c *ui.Context) {
		c.SetMenuPresentation(ui.PopoverMenus)
		ui.Column(c).Width(252).Children(func() { a.workspaceSession(c, "project", session) })
	}, 480, 440)
	view.SetLocale("zh-CN")
	if err := view.RightClick("Right-click this conversation"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("标为未读") || !view.HasText("分支会话") {
		t.Fatalf("right-click menu missing native actions: %q", view.Texts())
	}
	_ = view.Click("标为未读")
	if a.completedSessions[session.ID] || a.notice != "" {
		t.Fatal("unavailable Host action reported success")
	}
	saveSidebarEvidence(t, view, "agent-sidebar-menu.png")
}

func TestSidebarSearchRendersContentSnippetAndReportsUnavailableHistory(t *testing.T) {
	a := sidebarSearchFixture()
	a.nativeWorkspace.sidebar.search.projects["project-b"].err = errors.New("native session/search unavailable")
	view := ui.NewTester(func(c *ui.Context) { ui.Column(c).Width(252).Children(func() { a.sidebarSearchView(c) }) }, 480, 440)
	view.SetLocale("zh-CN")
	if !view.HasText("Conversation history") || !view.HasText("needle inside the conversation") || !view.HasText("会话历史搜索失败：Beta") {
		t.Fatalf("content result or truthful error missing: %q", view.Texts())
	}
	saveSidebarEvidence(t, view, "agent-sidebar-search.png")
	a.workspaceQuery = "not-found"
	a.nativeWorkspace.sidebar.search.query = "not-found"
	for _, page := range a.nativeWorkspace.sidebar.search.projects {
		page.items = nil
	}
	view.Frame()
	if view.HasText("无匹配会话") {
		t.Fatal("failed history request was presented as an authoritative empty search")
	}
}
