package app

import (
	"math"
	"testing"
	"time"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

func sidebarMotionFixture() *desktop {
	a := sidebarNavigationFixture()
	a.projects = append(a.projects, workspace.Project{Path: "second-workspace", Name: "乙工作区"})
	return a
}

func sidebarBox(t *testing.T, view *ui.Tester, label string) ui.Rect {
	t.Helper()
	box, ok := view.Find(label)
	if !ok {
		t.Fatalf("missing %q", label)
	}
	return box
}

func TestSidebarRowsAnimateOnlyAfterListInput(t *testing.T) {
	a := sidebarMotionFixture()
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	before := sidebarBox(t, view, "乙工作区")
	a.sessions = append(a.sessions, dsh.Session{ID: "background-session", Title: "后台新会话"})
	view.Frame()
	loaded := sidebarBox(t, view, "乙工作区")
	if loaded.Y-before.Y != 34 {
		t.Fatalf("cold list did not settle immediately: before=%v after=%v", before.Y, loaded.Y)
	}
	if err := view.Click(a.project.Name); err != nil {
		t.Fatal(err)
	}
	start := sidebarBox(t, view, "乙工作区")
	if math.Abs(float64(start.Y-loaded.Y)) > 1 {
		t.Fatalf("collapse jumped before its motion: before=%v after=%v", loaded.Y, start.Y)
	}
	if _, ok := view.AccessByRole(ui.RoleTreeItem, a.sessionTitle); ok {
		t.Fatal("an exiting session still accepts accessibility input")
	}
	view.Advance(100 * time.Millisecond)
	middle := sidebarBox(t, view, "乙工作区")
	view.Advance(100 * time.Millisecond)
	end := sidebarBox(t, view, "乙工作区")
	if !(start.Y > middle.Y && middle.Y > end.Y) || math.Abs(float64(loaded.Y-end.Y-102)) > 1 {
		t.Fatalf("200ms row movement did not match the layout: start=%v middle=%v end=%v", start.Y, middle.Y, end.Y)
	}
}

func TestSidebarSessionEntryFadesFor100Milliseconds(t *testing.T) {
	a := sidebarMotionFixture()
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	box := sidebarBox(t, view, a.sessionTitle)
	x, y := int(box.X+4), int(box.Y+16)
	settled := view.Image().RGBAAt(x, y)
	if err := view.Click(a.project.Name); err != nil {
		t.Fatal(err)
	}
	view.Advance(200 * time.Millisecond)
	if err := view.Click(a.project.Name); err != nil {
		t.Fatal(err)
	}
	start := view.Image().RGBAAt(x, y)
	view.Advance(50 * time.Millisecond)
	middle := view.Image().RGBAAt(x, y)
	view.Advance(50 * time.Millisecond)
	end := view.Image().RGBAAt(x, y)
	if start == middle || middle == end || end != settled {
		t.Fatalf("entry opacity did not fade to its original 100ms end: start=%v middle=%v end=%v want=%v", start, middle, end, settled)
	}
}

func TestSidebarTrackToggleUses300MillisecondsAndInterrupts(t *testing.T) {
	a := sidebarMotionFixture()
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	before := sidebarBox(t, view, "消息")
	a.toggleExpandedSidebar()
	view.Frame()
	start := sidebarBox(t, view, "消息")
	view.Advance(150 * time.Millisecond)
	middle := sidebarBox(t, view, "消息")
	view.Advance(150 * time.Millisecond)
	end := sidebarBox(t, view, "消息")
	static := sidebarMotionFixture()
	static.sidebarCollapsed = true
	staticView := ui.NewTester(static.view, 1448, 838)
	staticView.SetLocale("zh-CN")
	want := sidebarBox(t, staticView, "消息")
	if start.X != before.X || !(start.X > middle.X && middle.X > end.X) || math.Abs(float64(end.X-want.X)) > 1 {
		t.Fatalf("300ms track transition: start=%v middle=%v end=%v", start.X, middle.X, end.X)
	}
	a.toggleExpandedSidebar()
	view.Frame()
	view.Advance(100 * time.Millisecond)
	partial := sidebarBox(t, view, "消息")
	a.toggleExpandedSidebar()
	view.Frame()
	reversed := sidebarBox(t, view, "消息")
	if math.Abs(float64(partial.X-reversed.X)) > 1 {
		t.Fatalf("reversing snapped the track: before=%v after=%v", partial.X, reversed.X)
	}
	view.Advance(300 * time.Millisecond)
	if got := sidebarBox(t, view, "消息"); math.Abs(float64(got.X-end.X)) > 1 {
		t.Fatalf("reversal did not settle: got=%v want=%v", got.X, end.X)
	}
}

func TestSidebarReducedMotionSettlesTracksAndRows(t *testing.T) {
	a := sidebarMotionFixture()
	view := ui.NewTesterWith(a.view, 1448, 838, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	view.SetLocale("zh-CN")
	before := sidebarBox(t, view, "乙工作区")
	if err := view.Click(a.project.Name); err != nil {
		t.Fatal(err)
	}
	end := sidebarBox(t, view, "乙工作区")
	if before.Y-end.Y != 68 {
		t.Fatalf("reduced-motion rows did not settle: before=%v after=%v", before.Y, end.Y)
	}
	a.toggleExpandedSidebar()
	view.Frame()
	static := sidebarMotionFixture()
	static.sidebarCollapsed = true
	staticView := ui.NewTester(static.view, 1448, 838)
	staticView.SetLocale("zh-CN")
	want := sidebarBox(t, staticView, "消息")
	if got := sidebarBox(t, view, "消息"); math.Abs(float64(got.X-want.X)) > 1 {
		t.Fatalf("reduced-motion track did not settle: got=%v want=%v", got.X, want.X)
	}
}

func TestSidebarSearchExpandsAndClearsLikeOfficial(t *testing.T) {
	a := sidebarMotionFixture()
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	before := sidebarBox(t, view, "搜索会话")
	if err := view.Click("搜索会话"); err != nil {
		t.Fatal(err)
	}
	view.Advance(90 * time.Millisecond)
	middle := sidebarBox(t, view, "搜索会话")
	view.Advance(90 * time.Millisecond)
	end := sidebarBox(t, view, "搜索会话")
	if !(before.X > middle.X && middle.X > end.X) {
		t.Fatalf("search did not expand across 180ms: before=%v middle=%v end=%v", before.X, middle.X, end.X)
	}
	if !view.Focused("搜索会话名称") {
		t.Fatal("expanded search did not receive focus")
	}
	view.Type(a.sessionTitle)
	if a.workspaceQuery != a.sessionTitle {
		t.Fatal("search input did not update")
	}
	saveSidebarEvidence(t, view, "sidebar-feedback-search.png")
	if err := view.Click("清除搜索"); err != nil {
		t.Fatal(err)
	}
	view.Advance(180 * time.Millisecond)
	if a.workspaceSearching || a.workspaceQuery != "" {
		t.Fatal("clear did not collapse and reset search")
	}
	if got := sidebarBox(t, view, "搜索会话"); math.Abs(float64(got.X-before.X)) > 1 {
		t.Fatal("search did not return to its closed geometry")
	}
}

func TestSidebarSearchResultUpdatesRemainInstant(t *testing.T) {
	a := sidebarNavigationFixture()
	a.sessionTitle = "会话一"
	a.sessions = []dsh.Session{{ID: a.sessionID, Title: a.sessionTitle}, {ID: "search-two", Title: "会话二"}}
	a.workspaceSearching, a.workspaceQuery = true, "会话"
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	if err := view.Click("会话一"); err != nil {
		t.Fatal(err)
	}
	a.sessions = append(a.sessions, dsh.Session{ID: "search-three", Title: "会话三"})
	view.Frame()
	if _, ok := view.Find("会话三"); !ok {
		t.Fatal("search results acquired a list-entry fade that the official search does not have")
	}
}

func TestSidebarWindowsFoldHidesRailAndWideContentFades(t *testing.T) {
	a := sidebarMotionFixture()
	a.panel = "schedules"
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	box := sidebarBox(t, view, "自动化任务")
	x, y := int(box.X+5), int(box.Y+16)
	settled := view.Image().RGBAAt(x, y)
	a.toggleExpandedSidebar()
	view.Frame()
	if _, ok := view.AccessByRole(ui.RoleButton, "自动化任务"); ok {
		t.Fatal("Windows close exposed the web rail during the track transition")
	}
	view.Advance(300 * time.Millisecond)
	a.toggleExpandedSidebar()
	view.Frame()
	view.Advance(100 * time.Millisecond)
	middle := view.Image().RGBAAt(x, y)
	view.Advance(100 * time.Millisecond)
	end := view.Image().RGBAAt(x, y)
	if middle == settled || end != settled {
		t.Fatalf("wide content did not finish its 200ms fade: middle=%v end=%v want=%v", middle, end, settled)
	}
}

func TestSidebarRapidGroupReentryCompletesFadeAt100Milliseconds(t *testing.T) {
	a := sidebarMotionFixture()
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	box := sidebarBox(t, view, a.sessionTitle)
	x, y := int(box.X+4), int(box.Y+16)
	settled := view.Image().RGBAAt(x, y)
	if err := view.Click(a.project.Name); err != nil {
		t.Fatal(err)
	}
	view.Advance(50 * time.Millisecond)
	if err := view.Click(a.project.Name); err != nil {
		t.Fatal(err)
	}
	view.Advance(100 * time.Millisecond)
	if got := view.Image().RGBAAt(x, y); got != settled {
		t.Fatalf("rapid reentry still has a native opacity tail after100ms: got=%v want=%v", got, settled)
	}
}

func TestSidebarResizeAndDragRemainImmediate(t *testing.T) {
	a := sidebarMotionFixture()
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	static := sidebarMotionFixture()
	static.sidebarSetWidth(340)
	staticView := ui.NewTester(static.view, 1448, 838)
	staticView.SetLocale("zh-CN")
	want := sidebarBox(t, staticView, "消息")
	a.sidebarDrag.active = true
	a.sidebarSetWidth(340)
	view.Frame()
	if got := sidebarBox(t, view, "消息"); math.Abs(float64(got.X-want.X)) > 1 {
		t.Fatalf("dragged track lagged: got=%v want=%v", got.X, want.X)
	}
	a.sidebarDrag.active = false
	view.SetSize(900, 838)
	if _, ok := view.AccessByRole(ui.RoleTreeItem, a.project.Name); ok {
		t.Fatal("viewport resize animated instead of hiding the narrow sidebar immediately")
	}
}
