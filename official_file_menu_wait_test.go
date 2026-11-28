package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func fileMenuAssociationWaitView(t *testing.T, cached bool) (*ui.Tester, *fileActionApplication, *desktop) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "report.txt")
	if err := os.WriteFile(path, []byte("report"), 0o600); err != nil {
		t.Fatal(err)
	}
	state := &fileActionApplication{pending: true, cachedReady: cached}
	if cached {
		state.cached = []fileAssociationApplication{{officialFileApplication: officialFileApplication{ID: "editor", Name: "Editor", Default: true}}}
	}
	a := &desktop{}
	a.project.Path = root
	a.fileActions.applications = map[string]*fileActionApplication{path: state}
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		c.SetMenuPresentation(ui.PopoverMenus)
		ui.Column(c).Fill().Padding(20).Children(func() {
			a.mountFileActionMenu(c, ui.Button(c, "report.txt"), fileActionSource{Path: path})
		})
	}, 500, 420)
	return view, state, a
}

func TestFileMenuWaitsForFirstAssociationAnswer(t *testing.T) {
	view, state, _ := fileMenuAssociationWaitView(t, false)
	if err := view.RightClick("report.txt"); err != nil {
		t.Fatal(err)
	}
	view.Advance(299 * time.Millisecond)
	if len(view.Menu()) != 0 {
		t.Fatalf("first answer is still pending: %v", view.Menu())
	}
	state.pending, state.ready, state.cachedReady = false, true, true
	state.cached = []fileAssociationApplication{{officialFileApplication: officialFileApplication{ID: "editor", Name: "Editor", Default: true}}}
	view.Frame()
	if !view.HasText("用 Editor 打开") {
		t.Fatalf("answer was not displayed: %v", view.Menu())
	}
}

func TestFileMenuFirstAssociationWaitIsBounded(t *testing.T) {
	view, _, _ := fileMenuAssociationWaitView(t, false)
	if err := view.RightClick("report.txt"); err != nil {
		t.Fatal(err)
	}
	view.Advance(300 * time.Millisecond)
	if !view.HasText("使用默认应用打开") {
		t.Fatalf("menu did not fall back at the deadline: %v", view.Menu())
	}
}

func TestFileMenuSharedAssociationCacheKeepsNewestAnswer(t *testing.T) {
	view, _, a := fileMenuAssociationWaitView(t, false)
	newer := []fileAssociationApplication{{officialFileApplication: officialFileApplication{ID: "editor", Name: "Editor", Default: true}}}
	older := []fileAssociationApplication{{officialFileApplication: officialFileApplication{ID: "stale", Name: "Stale", Default: true}}}
	a.rememberFileApplicationAnswer(filepath.Join(a.project.Path, "other.txt"), newer, 2)
	a.rememberFileApplicationAnswer(filepath.Join(a.project.Path, "late.txt"), older, 1)
	if err := view.RightClick("report.txt"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("用 Editor 打开") || view.HasText("用 Stale 打开") {
		t.Fatalf("shared latest answer was not displayed immediately: %v", view.Menu())
	}
}

func TestFileMenuAssociationCacheKeepsExtensionlessPathsSeparate(t *testing.T) {
	a := &desktop{}
	apps := []fileAssociationApplication{{officialFileApplication: officialFileApplication{ID: "editor", Name: "Editor", Default: true}}}
	a.rememberFileApplicationAnswer(filepath.Join("workspace", "one", ".env"), apps, 1)
	if a.fileMenuApplicationState(filepath.Join("workspace", "two", ".env")).cachedReady {
		t.Fatal("dotfile borrowed another path's association")
	}
	if !a.fileMenuApplicationState(filepath.Join("workspace", "one", ".env")).cachedReady {
		t.Fatal("dotfile lost its own cached answer")
	}
}

func TestFileMenuCachedAssociationOpensImmediately(t *testing.T) {
	view, _, _ := fileMenuAssociationWaitView(t, true)
	if err := view.RightClick("report.txt"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("用 Editor 打开") {
		t.Fatalf("cached answer waited for refresh: %v", view.Menu())
	}
}
