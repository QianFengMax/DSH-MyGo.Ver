package app

import (
	"path/filepath"
	"testing"
	"time"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

func TestSidebarHoverActionsFollowOfficialGeometry(t *testing.T) {
	resetHoverCardRest()
	resetWorkspaceHoverCardRest()
	t.Cleanup(resetHoverCardRest)
	t.Cleanup(resetWorkspaceHoverCardRest)
	a := testSidebarDesktop(t)
	a.sessions = []dsh.Session{{ID: "official-actions", Title: "会话操作"}}
	view := renderSidebar(a)
	if _, ok := view.Find("会话选项"); ok {
		t.Fatal("row actions are visible before hover")
	}
	row, _ := view.Find("会话操作")
	view.Move(row.X+50, row.Y+16)
	view.Frame()
	labels := []string{"会话选项", "归档会话", "置顶会话"}
	var previous ui.Rect
	for i, label := range labels {
		box, ok := view.Find(label)
		if _, accessible := view.AccessByRole(ui.RoleButton, label); !accessible {
			t.Fatalf("%s is missing from the native accessibility tree", label)
		}
		if !ok || box.W != 24 || box.H != 24 {
			t.Fatalf("%s bounds=%+v visible=%v", label, box, ok)
		}
		if i > 0 && box.X-previous.X != 29 {
			t.Fatalf("%s action spacing=%.1f, want 29", label, box.X-previous.X)
		}
		previous = box
	}
	writeSidebarShot(t, view, "sidebar-source-actions.png")
}

func TestSidebarHoverCardAlignsAtRowTopAndSwitchesImmediately(t *testing.T) {
	resetHoverCardRest()
	resetWorkspaceHoverCardRest()
	t.Cleanup(resetHoverCardRest)
	t.Cleanup(resetWorkspaceHoverCardRest)
	a := testSidebarDesktop(t)
	a.sessions = []dsh.Session{{ID: "source-hover", Title: "源码悬停会话", CWD: "source-session-directory", UpdatedAt: 1700000000000}}
	view := renderSidebar(a)
	row, _ := view.Find("源码悬停会话")
	view.Move(row.X+50, row.Y+16)
	view.Frame()
	view.Advance(800 * time.Millisecond)
	path, ok := view.Find("source-session-directory")
	if !ok {
		t.Fatal("session hover card did not appear")
	}
	if path.X != row.X+row.W+24 || path.Y != row.Y+40 {
		t.Fatalf("path=%+v row=%+v; want right+8+16 and top+12+20+8", path, row)
	}
	writeSidebarShot(t, view, "sidebar-source-session-hover.png")
	project, _ := view.Find(a.project.Name)
	view.Move(project.X+50, project.Y+16)
	view.Frame()
	if !view.HasText(a.project.Path) || view.HasText("source-session-directory") {
		t.Fatalf("grouped card switch did not replace content immediately: %q", view.Texts())
	}
	projectPath, _ := view.Find(a.project.Path)
	if projectPath.X != project.X+project.W+24 || projectPath.Y != project.Y+40 {
		t.Fatalf("workspace hover not top aligned: path=%+v row=%+v", projectPath, project)
	}
	writeSidebarShot(t, view, "sidebar-source-workspace-hover.png")
}

func TestWorkspaceHoverActionsKeepMenuOpenAndRename(t *testing.T) {
	resetHoverCardRest()
	resetWorkspaceHoverCardRest()
	t.Cleanup(resetHoverCardRest)
	t.Cleanup(resetWorkspaceHoverCardRest)
	store, err := workspace.Open(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}
	project, err := store.Select(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := &desktop{store: store, project: project, projects: store.Snapshot().Projects}
	view := renderSidebar(a)
	row, _ := view.Find(project.Name)
	view.Move(row.X+50, row.Y+16)
	view.Frame()
	options, ok := view.Find("工作区选项")
	if !ok {
		t.Fatal("workspace ellipsis missing")
	}
	create, ok := view.Find("在工作区中新建会话")
	if !ok || create.X-options.X != 29 {
		t.Fatalf("create action bounds=%+v options=%+v", create, options)
	}
	if err := view.Click("工作区选项"); err != nil {
		t.Fatal(err)
	}
	view.Move(600, 400)
	view.Frame()
	if !view.HasText("重命名") || a.nativeWorkspace.sidebar.workspaceMenu != project.Path {
		t.Fatal("workspace menu closed when pointer left row")
	}
	if err := view.Click("重命名"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	a.nativeWorkspace.sidebar.renameDraft = "源码对齐工作区"
	view.Frame()
	if err := view.Click("保存"); err != nil {
		t.Fatal(err)
	}
	if a.project.Name != "源码对齐工作区" || store.Snapshot().Projects[0].Name != "源码对齐工作区" {
		t.Fatal("workspace rename did not persist")
	}
}

func TestGroupedSessionHoverOmitsInheritedOrMissingDirectory(t *testing.T) {
	for _, cwd := range []string{"", "workspace"} {
		if got := hoverCardPath("workspace", dsh.Session{CWD: cwd}); got != "" {
			t.Fatalf("inherited cwd appears twice: %q", got)
		}
	}
	if got := hoverCardPath("workspace", dsh.Session{CWD: "nested"}); got != "nested" {
		t.Fatalf("session directory lost: %q", got)
	}
}
