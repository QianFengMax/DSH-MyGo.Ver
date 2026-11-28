package app

import (
	"encoding/json"
	"testing"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func TestNativeContributionsRightbarCommandsMenuFlashAndHistory(t *testing.T) {
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	document := `{"version":0,"plugin":{"name":"contribution/commands","entry":"logic.js","root":"root"},"components":{"root":{"render":"root","hooks":[{"kind":"state","slot":0,"init":"idle"}]}},"nodes":{"root":{"kind":"element","tag":"div","children":["run","status"]},"run":{"kind":"element","tag":"button","events":{"onClick":"run"},"children":["label"]},"label":{"kind":"text","value":"Exercise official commands"},"status":{"kind":"text","expr":"status"}}}`
	source := `var side;globalThis.__np={apply:function(ctx){side=ctx.sidebarRight;ctx.sidebarRightTabs.register({id:'commands/fixed',kind:'fixed',title:function(){return 'Fixed'}});ctx.sidebarRightTabs.register({id:'commands/other',kind:'other',title:function(){return 'Other'}})},status:function(ctx){return ctx.state(0)},run:function(ctx){
 function require(value,message){if(!value)throw Error(message)}
 require(side.focusedTarget()===undefined,'outside focus used selected page');
 side.openTab('fixed');var first=side.commandTarget();require(side.isTargetCurrent(first)&&side.canCloseTarget(first),'fresh target rejected');
 require(first.occurrence===side.commandTarget().occurrence,'occurrence identity unstable');
 var held=first.occurrence,flash=side.flashOf('contribution-session'),notifications=0,off=flash.subscribe(function(){notifications++});
 require(flash.getSnapshot()===undefined,'new page flashed');
 side.openTab('fixed',{params:{version:2}});require(!side.isTargetCurrent(first),'navigation did not stale target');
 require(side.closeTarget(first)==='stale','stale target closed page');
 var mark=flash.getSnapshot();require(mark.serial===1&&mark.paneId===first.paneId,'visible reveal did not flash');
 var second=side.commandTarget();side.openTabFromTarget('other',second);var other=side.commandTarget();
 var menu=side.menuTabs(other.sessionId,other.paneId,first.tabId);require(menu.close&&menu.all.length===1&&menu.right[0]===other.tabId,'menu ids do not follow clicked pane');
 require(side.menuTabs(other.sessionId,'missing',first.tabId).all.length===0,'stale menu anchor retained ids');
 require(side.closeTarget(other)==='closed'&&other.occurrence.signal.aborted,'close did not abort occurrence');
 side._undo();var restored=side.commandTarget();require(restored.tabId===other.tabId&&restored.occurrence!==other.occurrence&&!restored.occurrence.signal.aborted,'undo did not restore fresh occurrence');
 require(!side.isTargetCurrent(other),'closed target became valid after undo');
 side._redo();require(!side.isTargetCurrent(restored)&&restored.occurrence.signal.aborted,'redo kept restored occurrence alive');
 side.openTab('fixed');var current=side.commandTarget();require(side.splitBlock(current)===undefined,'unmeasured populated pane refused split');
 side.toggleFullscreen(current);require(side.isExpanded(),'fullscreen collapsed expanded owner');side._undo();side._redo();
 var before=notifications;off();side.openTab('fixed');require(notifications===before,'disposed flash observer fired');
 require(side.isTargetCurrent(side.commandTarget({outside:true})),'outside command did not choose dock pane');
 require(side.commandTarget({sessionId:'stale-session',paneId:current.paneId})===undefined,'stale sidebar element fell back to dock');
 require(held.signal.aborted===false,'unrelated occurrence was aborted');ctx.setState(0,'commands passed');}}`
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{"sidebarRight": a.nativeSidebarRightServiceFace(), "sidebarRightTabs": a.nativeSidebarRightTabsFace()}})
	defer func() { _ = runtime.Close(); a.syncNativeRightbarTab() }()
	view := ui.NewTester(runtime.View, 640, 160)
	if err := view.Click("Exercise official commands"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("commands passed") {
		t.Fatalf("command sequence did not complete: texts=%v problems=%+v", view.Texts(), runtime.Problems())
	}
	nativeContributionProblems(t, runtime)
}

func TestNativeContributionsRightbarSplitReasonsAndGuideClose(t *testing.T) {
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	s := a.nativeSidebarRightService()
	if err := s.openPage("guide", nil); err != nil {
		t.Fatal(err)
	}
	state := a.rightbarPanelOwner()
	pane, _ := dockkit.GetPane(state.dock.Layout(), dockkit.NodeID(s.activePaneIDIn(state)))
	target := s.target(state, pane, string(pane.ActiveTabID))
	state.dockUI.commands = map[dockkit.PaneID]*rightbarPaneCommands{pane.ID: {width: 100}}
	if got := s.splitBlock(target); got != "width" {
		t.Fatalf("narrow split=%v", got)
	}
	state.dockUI.commands[pane.ID].width = 1400
	s.toggleFullscreen(target)
	if state.dock.Layout().Mode != dockkit.ModeFullscreen {
		t.Fatal("fullscreen service did not use owner surface")
	}
	s.toggleFullscreen(target)
	if state.dock.Layout().Mode != dockkit.ModePush {
		t.Fatal("fullscreen did not return to push")
	}
	if outcome, err := s.closeTarget(target); err != nil || outcome != "closed" || state.dock.Expanded() || state.record(target["tabId"].(string)) == nil {
		t.Fatalf("sole guide close=%s err=%v expanded=%v", outcome, err, state.dock.Expanded())
	}
	if got := s.splitBlock(target); got != "collapsed" {
		t.Fatalf("collapsed split=%v", got)
	}
	a.nativeSidebarRightSetExpanded(true)
	state.dockUI.commands[pane.ID].width = 1400
	second, err := state.dock.SplitPane(pane.ID, dockkit.AxisRow, dockkit.DirectionAfter)
	if err != nil {
		t.Fatal(err)
	}
	a.rightbarDockCommit(state)
	if got := s.splitBlock(target); got != "budget" {
		t.Fatalf("pane budget split=%v", got)
	}
	empty, _ := dockkit.GetPane(state.dock.Layout(), second.NodeID())
	if got := s.splitBlock(s.target(state, empty, "")); got != "empty" {
		t.Fatalf("empty split=%v", got)
	}
	a.sessionID = "different"
	if _, _, ok := s.currentTarget(target); ok {
		t.Fatal("captured target survived Session switch")
	}
}

func TestNativeContributionsFloatingCommandsKeepOriginalSession(t *testing.T) {
	root := &desktop{sessionID: "floating-session"}
	root.project.Path = t.TempDir()
	shared := root.nativeSidebarRightService()
	if err := shared.openPage("browser", nil); err != nil {
		t.Fatal(err)
	}
	owner := root.rightbarPanelOwner()
	original := owner.active()
	paneID, err := owner.dock.FloatTab(dockkit.TabID(original.id), nil)
	if err != nil {
		t.Fatal(err)
	}
	w := &rightbarNativeWindow{app: root, owner: owner, pane: paneID}
	host := &desktop{project: root.project, sessionID: owner.session, rightbar: root.rightbar, detachedRightbar: w}
	host.initNativeRightbarWindowPluginFacade(root)
	w.host = host
	root.rightbar.windows = map[rightbarNativeWindowKey]*rightbarNativeWindow{{owner: owner, pane: paneID}: w}
	windowService := host.nativeSidebarRightService()

	root.sessionID = "main-session"
	root.project.Path = t.TempDir()
	if err := shared.openPage("browser", nil); err != nil {
		t.Fatal(err)
	}
	mainOwner := root.rightbarPanelOwner()
	mainTab := mainOwner.active()
	before, err := json.Marshal(mainOwner.dock.Layout())
	if err != nil {
		t.Fatal(err)
	}
	document := `{"version":0,"plugin":{"name":"contribution/floating-command-owner","entry":"logic.js","root":"root"},"components":{"root":{"render":"root","hooks":[]}},"nodes":{"root":{"kind":"element","tag":"div","children":["duplicate","close","status"]},"duplicate":{"kind":"element","tag":"button","events":{"onClick":"duplicate"},"children":["duplicateLabel"]},"duplicateLabel":{"kind":"text","value":"Duplicate floating original"},"close":{"kind":"element","tag":"button","events":{"onClick":"close"},"children":["closeLabel"]},"closeLabel":{"kind":"text","value":"Close floating original"},"status":{"kind":"text","expr":"status"}}}`
	source := `var side,held,refreshes=0;globalThis.__np={apply:function(ctx){side=ctx.sidebarRight;ctx.originalActions.bindCommands({refresh:function(){refreshes++}})},duplicate:function(){held=side.commandTarget();if(!held||held.sessionId!=="floating-session"||held.host!=="float")throw Error("root-bound command followed main Session");if(!side.isTargetCurrent(held))throw Error("original target rejected after main switch");side.openTabFromTarget("browser",held)},close:function(){if(side.closeTarget(held)!=="closed")throw Error("original close rejected outside host scope")},status:function(){return "refreshes "+refreshes}}`
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{
		"sidebarRight":    root.nativeSidebarRightServiceFace(),
		"originalActions": &nativeSidebarTabActionsFace{service: shared, owner: owner, tab: original},
	}})
	defer runtime.Close()
	inHost := true
	view := ui.NewTester(func(c *ui.Context) {
		if inHost {
			restore := host.enterNativeRightbarPluginCommandScope()
			defer restore()
			host.nativeSidebarCaptureContext(c)
		}
		runtime.View(c)
	}, 720, 180)
	if err := view.Click("Duplicate floating original"); err != nil {
		t.Fatal(err)
	}
	if len(owner.tabs) != 2 || owner.record(original.id) != original {
		t.Fatalf("duplicate missed original Session: %+v", owner.tabs)
	}
	if !host.nativeSidebarCanRefreshTab(original.id) || !host.nativeSidebarRefreshTab(original.id) {
		t.Fatal("floating facade lost the original shared refresh binding")
	}
	view.Frame()
	if !view.HasText("refreshes 1") {
		t.Fatalf("refresh did not invoke original plugin: texts=%v problems=%v", view.Texts(), runtime.Problems())
	}
	if target := windowService.commandTarget(nil); target == nil || target["tabId"] != original.id || target["paneId"] != string(paneID) {
		t.Fatalf("floating fallback followed active dock pane: %v", target)
	}
	heldTarget := windowService.commandTarget(nil)
	w.closing = true
	if _, _, current := shared.currentTarget(heldTarget); current {
		t.Fatal("closing floating window retained an actionable target")
	}
	w.closing = false
	if shared.frameContext != nil {
		t.Fatal("floating draw overwrote the root focus context")
	}
	// A retained root-bound callback must keep its captured window owner even
	// when invoked after the floating frame has returned.
	inHost = false
	if err := view.Click("Close floating original"); err != nil {
		t.Fatal(err)
	}
	if owner.record(original.id) != nil || len(owner.tabs) != 1 {
		t.Fatal("floating close did not remove only its original occurrence")
	}
	after, err := json.Marshal(mainOwner.dock.Layout())
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) || len(mainOwner.tabs) != 1 || mainOwner.active() != mainTab || root.sessionID != "main-session" {
		t.Fatal("floating commands mutated main Session layout or selection")
	}
	if target := shared.commandTarget(nil); target == nil || target["tabId"] != mainTab.id {
		t.Fatalf("root command behavior changed: %v", target)
	}
	if windowService.commandTarget(nil) != nil {
		t.Fatal("closed floating pane fell back to a dock command target")
	}
	nativeContributionProblems(t, runtime)
}

func TestNativeContributionsRightbarFocusedTargetUsesNativeControl(t *testing.T) {
	a := rightbarFixture(t)
	s := a.nativeSidebarRightService()
	view := ui.NewTester(a.view, 1600, 800)
	view.Frame()
	if err := view.Click("浏览器"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("输入 HTTP(S) 地址"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	target := s.focusedTarget(nil)
	if target == nil {
		t.Fatal("focused native descendant did not resolve owner")
	}
	state, _, ok := s.currentTarget(target)
	if !ok || state.record(target["tabId"].(string)).kind != "browser" {
		t.Fatalf("wrong focused target=%v", target)
	}
	if result, err := s.closeTarget(target); err != nil || result != "closed" {
		t.Fatalf("focused close=%s err=%v", result, err)
	}
	if _, _, ok := s.currentTarget(target); ok {
		t.Fatal("focused target survived closing its occurrence")
	}
}
