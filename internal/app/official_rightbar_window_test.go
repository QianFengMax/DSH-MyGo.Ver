package app

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"dsh-mygo/internal/core/workspace"
	"dsh-mygo/internal/features/rightbar/dockkit"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestRightbarNativeWindowKeepsOwnerWhenMainSessionAndProjectChange(t *testing.T) {
	a := rightbarFixture(t)
	owner := a.rightbarPanelOwner()
	browser := owner.tabs[2]
	browser.browser.address = "https://original.example/retained"
	rect := dockkit.FloatRect{X: 60, Y: 80, Width: 500, Height: 400}
	pane, err := owner.dock.FloatTab(dockkit.TabID(browser.id), &rect)
	if err != nil {
		t.Fatal(err)
	}
	w := &rightbarNativeWindow{app: a, owner: owner, pane: pane, tab: browser}
	w.host = a.newRightbarWindowHost(w)
	original := a.project
	a.project = workspace.Project{Path: t.TempDir(), Name: "Other workspace"}
	a.sessionID = "different-session"
	a.nativeWorkspace = nativeWorkspaceState{project: a.project.Path, sessions: map[string]*nativeWorkspaceSession{}}
	other := a.rightbarPanelOwner()
	if w.host.project.Path != original.Path || w.host.sessionID != owner.session || w.host.rightbarPanelOwner() != owner {
		t.Fatal("detached window followed main window selection")
	}
	view := ui.NewTester(w.view, 600, 450)
	view.SetLocale("zh-CN")
	view.Frame()
	if address, ok := view.AccessByRole(ui.RoleTextField, "输入 HTTP(S) 地址"); !ok || address.Value != "https://original.example/retained" {
		t.Fatalf("original browser draft missing: %+v", address)
	}
	if w.host.rightbarPanel().record(browser.id) != browser || other.record(browser.id) != nil {
		t.Fatal("detached render replaced the occurrence or crossed into another Session")
	}
	if a.project.Path == original.Path || a.sessionID == owner.session {
		t.Fatal("detached render changed main selection")
	}
}

func TestRightbarNativeWindowTracksReplacementBrowserForDocking(t *testing.T) {
	a := rightbarFixture(t)
	owner := a.rightbarPanelOwner()
	original := owner.tabs[2]
	original.browser.address = "https://original.example/"
	paneID, err := owner.dock.FloatTab(dockkit.TabID(original.id), nil)
	if err != nil {
		t.Fatal(err)
	}
	w := &rightbarNativeWindow{app: a, owner: owner, pane: paneID, tab: original}
	w.host = a.newRightbarWindowHost(w)
	view := ui.NewTester(w.view, 600, 450)
	view.SetLocale("zh-CN")
	view.Frame()

	// Use the public service's replacement flow: the floating pane survives,
	// but the original occurrence is disposed and a new browser owns its body.
	if err := a.nativeSidebarRightService().openPageIn(owner, "browser", map[string]any{"replaceTab": original.id}); err != nil {
		t.Fatal(err)
	}
	pane, err := dockkit.GetPane(owner.dock.Layout(), paneID.NodeID())
	if err != nil {
		t.Fatal(err)
	}
	replacement := owner.record(string(pane.ActiveTabID))
	if pane.Host != dockkit.HostFloat || replacement == nil || replacement == original || replacement.kind != "browser" || owner.record(original.id) != nil {
		t.Fatal("replacement did not retain the floating pane with a fresh browser occurrence")
	}
	replacement.browser.address = "https://replacement.example/retained"
	view.Frame()
	if address, ok := view.AccessByRole(ui.RoleTextField, "输入 HTTP(S) 地址"); !ok || address.Value != replacement.browser.address {
		t.Fatalf("replacement browser body was not rendered: %+v", address)
	}
	// API docking and undo migrate the last rendered occurrence before closing
	// its native host; retaining the disposed original would skip that move.
	if w.tab != replacement || w.owner.record(w.tab.id) != replacement {
		t.Fatal("native host retained the disposed browser instead of its rendered replacement for docking")
	}
}

func TestRightbarNativeWindowScreenBoundsSurviveRestartOutsideMain(t *testing.T) {
	dir := t.TempDir()
	a := rightbarPersistenceDesktop(t, dir)
	owner := rightbarPersistencePanel(filepath.Join(dir, "project"), "original-session")
	pane := dockkit.FirstDockPaneID(owner.dock.Layout())
	tab := rightbarPersistenceAdd(t, owner, pane, "browser", "", "sidebar://browser")
	float, err := owner.dock.FloatTab(tab, nil)
	if err != nil {
		t.Fatal(err)
	}
	outside := mygo.Rectangle{X: -1450, Y: 150, Width: 700, Height: 520}
	owner.windowBounds = map[dockkit.PaneID]mygo.Rectangle{float: outside}
	a.persistRightbarPanel(owner)
	restarted := rightbarPersistenceDesktop(t, dir)
	restored := &rightbarPanelState{project: owner.project, session: owner.session}
	if !restarted.restoreRightbarPanel(restored) {
		t.Fatalf("restore failed: %v", restored.persistence.err)
	}
	if restored.windowBounds[float] != outside {
		t.Fatalf("screen bounds lost or clamped to main window: %+v", restored.windowBounds)
	}
	// DockKit's layout remains in its own coordinate space. Only the native host
	// remembers monitor coordinates, including negative positions on a left display.
	if err := restored.dock.DockPane(float, nil); err != nil {
		t.Fatal(err)
	}
	saved, err := snapshotRightbarPanel(restored)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Windows) != 0 {
		t.Fatal("a docked pane retained a stale native window checkpoint")
	}
}

func TestRightbarNativeWindowRejectsCorruptScreenGeometry(t *testing.T) {
	owner := rightbarPersistencePanel(t.TempDir(), "original-session")
	pane := dockkit.FirstDockPaneID(owner.dock.Layout())
	tab := rightbarPersistenceAdd(t, owner, pane, "browser", "", "sidebar://browser")
	float, err := owner.dock.FloatTab(tab, nil)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := snapshotRightbarPanel(owner)
	if err != nil {
		t.Fatal(err)
	}
	saved.Windows = map[dockkit.PaneID]mygo.Rectangle{float: {X: 0, Y: 0, Width: 1 << 30, Height: 500}}
	wire, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	var decoded rightbarSavedPanel
	if err := decodeRightbarSnapshot(wire, &decoded); err != nil {
		t.Fatal(err)
	}
	if _, _, err := decoded.restore(); err == nil {
		t.Fatal("unsafe native window bounds accepted")
	}
}
