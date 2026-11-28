package app

import (
	"testing"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func TestNativeContributionsRightbarExplicitDestinationKeepsOccurrence(t *testing.T) {
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	s := a.nativeSidebarRightService()
	owner := a.rightbarPanelOwner()
	address := "dsh-resource://test/report"
	// Register through the actual Goja service rather than the native fallback registry.
	document := `{"version":0,"plugin":{"name":"contribution/placement","entry":"logic.js","root":"body"},"components":{"body":{"render":"body","hooks":[]}},"nodes":{"body":{"kind":"text","value":"placement"}}}`
	runtime := nativeContributionRuntime(t, document, `globalThis.__np={apply:function(ctx){ctx.sidebarRightTabs.register({id:'contribution/placement',kind:'placement',patterns:['dsh-resource://test/**'],title:function(){return 'Placement'}})}}`, nativeplugin.Options{Services: map[string]any{"sidebarRightTabs": a.nativeSidebarRightTabsFace()}})
	defer func() { _ = runtime.Close(); a.syncNativeRightbarTab() }()
	if err := s.open(address, nil); err != nil {
		t.Fatal(err)
	}
	first := owner.active()
	signal := first.lifetime
	a.nativeSidebarRightSetExpanded(false)
	if err := s.open(address, map[string]any{"destination": "float", "paneId": "ignored", "replaceTab": first.id, "params": "floating"}); err != nil {
		t.Fatal(err)
	}
	pane, err := dockkit.FindTabPane(owner.dock.Layout(), dockkit.TabID(first.id))
	if err != nil || pane.Host != dockkit.HostFloat || len(owner.tabs) != 1 || owner.active() != first || first.lifetime != signal || first.navigationParams != "floating" || owner.dock.Expanded() {
		t.Fatalf("explicit float lost occurrence or expanded column: pane=%+v err=%v tabs=%d", pane, err, len(owner.tabs))
	}
	if err := s.open(address, map[string]any{"destination": "sidebar", "revealIfOpened": false, "params": "docked"}); err != nil {
		t.Fatal(err)
	}
	pane, err = dockkit.FindTabPane(owner.dock.Layout(), dockkit.TabID(first.id))
	if err != nil || pane.Host != dockkit.HostDock || len(owner.tabs) != 1 || owner.active() != first || first.lifetime != signal || first.navigationRevision != 3 || !owner.dock.Expanded() {
		t.Fatalf("explicit sidebar did not move retained occurrence: pane=%+v err=%v tabs=%d revision=%d", pane, err, len(owner.tabs), first.navigationRevision)
	}
	nativeContributionProblems(t, runtime)
}

func TestNativeContributionsRightbarReplaceTabUsesOfficialTabID(t *testing.T) {
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	s := a.nativeSidebarRightService()
	if err := s.openPage("browser", nil); err != nil {
		t.Fatal(err)
	}
	owner := a.rightbarPanelOwner()
	previous := owner.active()
	previous.lifetime = nativeplugin.NewLifetimeSignal()
	rect := dockkit.FloatRect{X: 100, Y: 100, Width: 700, Height: 480}
	paneID, err := owner.dock.FloatTab(dockkit.TabID(previous.id), &rect)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.openPage("browser", map[string]any{"replaceTab": previous.id}); err != nil {
		t.Fatal(err)
	}
	current := owner.active()
	pane, err := dockkit.FindTabPane(owner.dock.Layout(), dockkit.TabID(current.id))
	if err != nil || current == previous || owner.record(previous.id) != nil || pane.ID != paneID || pane.Host != dockkit.HostFloat {
		t.Fatalf("tab id replacement did not preserve floating pane: previous=%s current=%s pane=%+v err=%v", previous.id, current.id, pane, err)
	}
}

func TestNativeContributionsRightbarCrossSessionUsesAdoptedWorkspace(t *testing.T) {
	a := &desktop{sessionID: "original"}
	a.project.Path = t.TempDir()
	original := a.rightbarPanelOwner()
	a.sessionID = "contribution-session"
	foreground := a.rightbarPanelOwner()
	document := `{"version":0,"plugin":{"name":"contribution/cross-session","entry":"logic.js","root":"open"},"components":{"open":{"render":"open","hooks":[]}},"nodes":{"open":{"kind":"element","tag":"button","events":{"onClick":"open"},"children":["label"]},"label":{"kind":"text","value":"Open original Session"}}}`
	runtime := nativeContributionRuntime(t, document, `var side;globalThis.__np={apply:function(ctx){side=ctx.sidebarRight;ctx.sidebarRightTabs.register({id:'cross-session',kind:'cross-session',title:function(){return 'Cross Session'},patterns:['dsh-resource://cross/**']})},open:function(){side.openTabIn('unknown','browser');side.openResourceIn('unknown','dsh-resource://cross/ignored');side.closeIn('unknown','ignored');side.openTabIn('original','browser',{params:{owned:true}});if(side.tabsIn('original').length!==1)throw Error('missing original tab');side.openResourceIn('original','dsh-resource://cross/owned');var rows=side.tabsIn('original');if(rows.length!==2)throw Error('missing original resource');side.closeIn('original',rows[1].id);if(side.tabsIn('original').length!==1)throw Error('cross-session close missed owner')}}`, nativeplugin.Options{Services: map[string]any{"sidebarRight": a.nativeSidebarRightServiceFace(), "sidebarRightTabs": a.nativeSidebarRightTabsFace()}})
	defer func() { _ = runtime.Close(); a.syncNativeRightbarTab() }()
	view := ui.NewTester(runtime.View, 480, 120)
	if err := view.Click("Open original Session"); err != nil {
		t.Fatal(err)
	}
	if len(original.tabs) != 1 || len(foreground.tabs) != 0 || a.sessionID != "contribution-session" || len(a.rightbar.sessions) != 2 {
		t.Fatalf("cross-session call changed foreground or adopted an unknown Session: original=%d foreground=%d stores=%d", len(original.tabs), len(foreground.tabs), len(a.rightbar.sessions))
	}
	nativeContributionProblems(t, runtime)
}
