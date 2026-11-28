package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/host/dsh"
	mygoui "dsh-mygo/packages/mygo-ui"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// workspaceSwitchFixture is the window state just before a workspace switch:
// two known workspaces, 甲 connected and showing the shell, and 乙's runtime
// already being started. reconnect leaves that runtime entry pending while
// dsh.New runs (runtime.go:46-88), so the fixture seeds the same entry instead
// of spawning a Host from a unit test.
func workspaceSwitchFixture(t *testing.T) (a *desktop, current, next workspace.Project) {
	t.Helper()
	root := t.TempDir()
	first := filepath.Join(root, "甲工作区")
	second := filepath.Join(root, "乙工作区")
	for _, dir := range []string{first, second} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	store, err := workspace.Open(filepath.Join(t.TempDir(), "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	current, err = store.Select(first)
	if err != nil {
		t.Fatal(err)
	}
	next, err = store.Select(second)
	if err != nil {
		t.Fatal(err)
	}
	a = &desktop{
		ctx:      context.Background(),
		window:   &mygo.Window{},
		store:    store,
		stateDir: t.TempDir(),
		projects: store.Snapshot().Projects,
		project:  current,
		client:   &dsh.Client{},
		runtimes: map[string]*projectRuntime{
			next.Path: {active: map[string]struct{}{}},
		},
		sessions: []dsh.Session{{ID: "session-a", Title: "甲会话"}},
		workspaceSessions: map[string][]dsh.Session{
			next.Path: {{ID: "session-b", Title: "乙会话"}},
		},
	}
	// A unit test has no Host behind the client: every catalog the shell would
	// ask for starts loaded, so the frame never launches a Host request.
	a.account.loaded = true
	a.settings.presetsLoaded, a.settings.modelsLoaded, a.settings.permissionsLoaded = true, true, true
	return a, current, next
}

// requireWorkspaceSwitchKeptTheShell checks the state a workspace switch must
// leave: the new workspace selected, the previous project's connection released,
// and the window still showing the shell instead of the full-window startup
// screen, with the new workspace's known Session rows still listed.
func requireWorkspaceSwitchKeptTheShell(t *testing.T, a *desktop, current, next workspace.Project) {
	t.Helper()
	if a.project.Path != next.Path {
		t.Fatalf("selected workspace = %q, want %q", a.project.Path, next.Path)
	}
	if a.client != nil {
		t.Fatal("switching workspaces kept the previous workspace's connection")
	}
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	if view.HasText("正在启动 DSH…") {
		t.Fatalf("switching %q -> %q fell back to the startup screen: %q", current.Name, next.Name, view.Texts())
	}
	// The shell stays: the sidebar and its workspace rows, the local connecting
	// state inside the conversation area (official empty-session copy), and the
	// Session rows already known for the new workspace.
	for _, visible := range []string{"工作区", "新会话", current.Name, next.Name, "正在连接 DSH", "乙会话"} {
		if !view.HasText(visible) {
			t.Fatalf("switched window lost %q: %q", visible, view.Texts())
		}
	}
}

// Official WorkspaceBrowser.onToggle changes only group expansion. Both the
// current group and another group must leave the visible conversation alone.
func TestWorkspaceFoldersToggleWithoutSwitchingConversation(t *testing.T) {
	for _, width := range []int{1448, 820} {
		a, current, next := workspaceSwitchFixture(t)
		a.draft, a.savedDraft = "保留当前草稿", "保留当前草稿"
		client := a.client
		view := ui.NewTester(a.view, width, 838)
		view.SetLocale("zh-CN")
		if width == 820 {
			if err := view.Click("展开侧边栏"); err != nil {
				t.Fatal(err)
			}
			view.Advance(300 * time.Millisecond)
		}
		for _, name := range []string{next.Name, next.Name, next.Name, current.Name, current.Name} {
			if err := view.Click(name); err != nil {
				t.Fatalf("click folder %q: %v", name, err)
			}
			view.Frame()
			if a.project.Path != current.Path || a.client != client || a.draft != "保留当前草稿" {
				t.Fatalf("folder %q changed current conversation: project=%q draft=%q", name, a.project.Path, a.draft)
			}
			if view.HasText("正在启动 DSH…") || view.HasText("正在连接 DSH") {
				t.Fatalf("folder %q interrupted the connected shell: %q", name, view.Texts())
			}
		}
		if !view.HasText("甲会话") || !view.HasText("乙会话") {
			t.Fatalf("expanded folders lost their Sessions: %q", view.Texts())
		}
	}
}

// Explicit workspace selection reconnects in place and keeps the shell.
func TestWorkspaceSwitchesFromEveryEntryKeepTheShell(t *testing.T) {
	entries := []struct {
		name string
		pick func(t *testing.T, a *desktop, next workspace.Project)
	}{
		{
			name: "hero workspace picker",
			pick: func(t *testing.T, a *desktop, next workspace.Project) {
				// The new-session hero's picker lists the known workspaces and adds a
				// folder; it is the only picker when no Session is open yet.
				if a.sessionID != "" {
					t.Fatalf("hero picker needs the empty Session screen, got %q", a.sessionID)
				}
				hero := ui.NewTester(func(c *ui.Context) {
					c.SetMenuPresentation(ui.PopoverMenus)
					c.SetTheme(workbenchTheme)
					a.heroView(c)
				}, 1448, 838)
				hero.SetLocale("zh-CN")
				if err := hero.Click("选择工作区"); err != nil {
					t.Fatalf("hero workspace picker: %v; visible: %q", err, hero.Texts())
				}
				hero.Frame()
				if err := hero.Click(next.Name); err != nil {
					t.Fatalf("hero workspace entry %q: %v; visible: %q", next.Name, err, hero.Texts())
				}
			},
		},
		{
			name: "command palette",
			pick: func(t *testing.T, a *desktop, next workspace.Project) {
				// The palette runs the same host command the 工作区 rows expose.
				a.HostRunCommand(mygoui.CommandSelectWorkspace, next.Path)
			},
		},
	}
	for _, entry := range entries {
		t.Run(entry.name, func(t *testing.T) {
			a, current, next := workspaceSwitchFixture(t)
			entry.pick(t, a, next)
			requireWorkspaceSwitchKeptTheShell(t, a, current, next)
		})
	}
}

// The startup screen keeps its job: before this window has ever shown a
// connected shell, a selected project without a connection is what the user
// sees, including its retry and 打开项目文件夹 actions (view.go startupView).
func TestFirstConnectionStillShowsTheStartupScreen(t *testing.T) {
	a := &desktop{
		window:     &mygo.Window{},
		project:    workspace.Project{Path: `C:\工作区\甲工作区`, Name: "甲工作区"},
		connecting: true,
	}
	view := ui.NewTester(a.view, 1448, 838)
	view.SetLocale("zh-CN")
	if !view.HasText("正在启动 DSH…") {
		t.Fatalf("first connection is missing the startup screen: %q", view.Texts())
	}
}
