package app

import (
	"dsh-mygo/internal/features/sidebar/sidebarfiles"
	"dsh-mygo/internal/plugins/nativeplugin"
	"fmt"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
)

func nativeContributionRuntime(t *testing.T, document, source string, options nativeplugin.Options, unload ...*func()) *nativeplugin.Runtime {
	t.Helper()
	ir, err := nativeplugin.ParseIR([]byte(document))
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := nativeplugin.New(ir, []byte(source), options)
	if err != nil {
		t.Fatal(err)
	}
	runtime.SetSession("contribution-session")
	dispose := runtime.RegisterSlots()
	close := func() { dispose(); _ = runtime.Close() }
	if len(unload) != 0 && unload[0] != nil {
		*unload[0] = close
	}
	t.Cleanup(close)
	return runtime
}
func nativeContributionProblems(t *testing.T, runtime *nativeplugin.Runtime) {
	t.Helper()
	for _, problem := range runtime.Problems() {
		if problem.Code != "plugin_log" {
			t.Errorf("plugin problem: %+v", problem)
		}
	}
}

func TestNativeContributionsRightbarRegistrationActionNavigationCloseUnload(t *testing.T) {
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	document := `{
 "version":0,"plugin":{"name":"contribution/rightbar","entry":"logic.js","root":"launch"},
 "components":{"launcher":{"render":"launch","hooks":[]},"body":{"render":"body","hooks":[]},"title":{"render":"title","hooks":[]}},
 "nodes":{
  "launch":{"kind":"element","tag":"div","children":["open","reopen","dispose","status"]},
  "open":{"kind":"element","tag":"button","events":{"onClick":"open"},"children":["openLabel"]},"openLabel":{"kind":"text","value":"Open plugin page"},
  "reopen":{"kind":"element","tag":"button","events":{"onClick":"reopen"},"children":["reopenLabel"]},"reopenLabel":{"kind":"text","value":"Navigate plugin page"},
  "dispose":{"kind":"element","tag":"button","events":{"onClick":"dispose"},"children":["disposeLabel"]},"disposeLabel":{"kind":"text","value":"Remove plugin definition"},
  "status":{"kind":"text","expr":"status"},
  "body":{"kind":"element","tag":"div","children":["message","close"]},"message":{"kind":"text","expr":"message"},
  "close":{"kind":"element","tag":"button","events":{"onClick":"close"},"children":["closeLabel"]},"closeLabel":{"kind":"text","value":"Close plugin page"},
  "title":{"kind":"text","expr":"title"}
 },"slots":[{"name":"sidebar.right.pane.tab","component":"body","key":"contribution/rightbar/page"},{"name":"sidebar.right.pane.tab.title","component":"title","key":"contribution/rightbar/page"}]}
`
	source := `(function(){var rightbar,tabs,unregister,closed=0,signal;
 globalThis.__np={
 apply:function(ctx){rightbar=ctx.sidebarRight;tabs=ctx.sidebarRightTabs;unregister=tabs.register({id:'contribution/rightbar/page',kind:'contribution-page',title:function(){return 'Plugin page'}});rightbar.registerCloseHandler('contribution-page',function(session,tab){closed++;});},
 open:function(){rightbar.openTab('contribution-page',{params:{message:'first payload'}})},
 reopen:function(){rightbar.openTab('contribution-page',{params:{message:'second payload'}})},
 dispose:function(){unregister()},
 status:function(){return 'close events '+closed+'; signal '+(signal?String(signal.aborted):'unset')},
 message:function(ctx){var info=ctx.props.__hooks.tabInfo;signal=info.tab.signal;return info.tab.navigation.params.message+' revision '+info.tab.navigation.revision+' visible '+info.tab.visible},
 title:function(ctx){return 'Live title '+ctx.props.__hooks.tabInfo.tab.navigation.revision},
 close:function(ctx){ctx.props.__hooks.tabInfo.tab.actions.close()}
 };})();`
	var unload func()
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{"sidebarRight": a.nativeSidebarRightServiceFace(), "sidebarRightTabs": a.nativeSidebarRightTabsFace()}}, &unload)
	state := a.rightbarPanelOwner()
	independent := a.openRightbarRecord("browser", "", false)
	if independent == nil {
		t.Fatal("built-in browser registration missing")
	}
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			a.syncNativeRightbarTab()
			runtime.View(c)
			tab := state.active()
			if tab != nil && tab.kind == nativeSidebarKind("contribution-page") {
				def, _ := rightbarTab(tab.kind)
				def.TitleBody(a, c, tab)
				def.Body(a, c)
			}
		})
	}, 640, 480)
	if err := view.Click("Open plugin page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("first payload revision 1 visible true") || !view.HasText("Live title 1") {
		t.Fatalf("plugin page did not receive navigation/title hook: %v", view.Texts())
	}
	first := state.activeID
	if !a.rightbarPaneOpen() {
		t.Fatal("opening plugin page did not expand native sidebar")
	}
	if err := view.Click("Navigate plugin page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if state.activeID != first || !view.HasText("second payload revision 2 visible true") {
		t.Fatalf("same page did not reveal+navigate: id %s→%s texts %v", first, state.activeID, view.Texts())
	}
	if err := view.Click("Close plugin page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if state.record(first) != nil || !view.HasText("close events 1; signal true") {
		t.Fatalf("close did not remove native tab/abort its occurrence: %v", view.Texts())
	}
	if err := view.Click("Open plugin page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("Remove plugin definition"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if _, exists := rightbarTab(nativeSidebarKind("contribution-page")); exists {
		t.Fatal("disposed plugin definition remains in native registry")
	}
	if state.record(independent.id) == nil {
		t.Fatal("plugin disposal removed independent browser")
	}
	for _, tab := range state.tabs {
		if tab.kind == nativeSidebarKind("contribution-page") {
			t.Fatal("plugin tab survived registry disposal")
		}
	}
	nativeContributionProblems(t, runtime)
	unload()
	a.syncNativeRightbarTab()
	for _, seat := range nativeplugin.Contributions("sidebar") {
		if seat.Plugin == runtime.PluginName() {
			t.Fatalf("slot survived VM unload: %s", seat.Name)
		}
	}
	writeNativeContributionEvidence(t, "rightbar-registration-navigation-close-unload", map[string]any{"engine": runtime.EngineName(), "remainingTexts": view.Texts(), "nativeTabCount": len(state.tabs), "independentBrowserRetained": state.record(independent.id) != nil, "problems": runtime.Problems()})
	t.Logf("actual Goja register→click→native open/reveal/navigation/close→dispose verified; built-in browser %s retained", independent.id)
}

func TestNativeContributionsScopedTabRefreshAndCloseKeepOriginalSession(t *testing.T) {
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	document := `{"version":0,"plugin":{"name":"contribution/scoped-actions","entry":"logic.js","root":"launch"},"components":{"launcher":{"render":"launch","hooks":[]},"body":{"render":"body","hooks":[]}},"nodes":{"launch":{"kind":"element","tag":"div","children":["open","closeOld","status"]},"open":{"kind":"element","tag":"button","events":{"onClick":"open"},"children":["openLabel"]},"openLabel":{"kind":"text","value":"Open scoped page"},"closeOld":{"kind":"element","tag":"button","events":{"onClick":"closeOld"},"children":["closeLabel"]},"closeLabel":{"kind":"text","value":"Close original page"},"status":{"kind":"text","expr":"status"},"body":{"kind":"element","tag":"button","events":{"onClick":"bind"},"children":["bindLabel"]},"bindLabel":{"kind":"text","value":"Bind page refresh"}},"slots":[{"name":"sidebar.right.pane.tab","component":"body","key":"contribution/scoped-actions"}]}`
	source := `(function(){var rightbar,held,releases=[],refreshed=0;globalThis.__np={apply:function(ctx){rightbar=ctx.sidebarRight;ctx.sidebarRightTabs.register({id:'contribution/scoped-actions',kind:'scoped-page',title:function(){return 'Scoped'}})},open:function(){rightbar.openTab('scoped-page')},bind:function(ctx){held=ctx.props.__hooks.tabInfo.tab.actions;var first=held.bindCommands({refresh:function(){throw Error('stale refresh')}});releases.push(held.bindCommands({refresh:function(){refreshed++}}));first()},status:function(){return 'refreshed '+refreshed},closeOld:function(){held.close();held.bindCommands({refresh:function(){throw Error('closed refresh')}});held.openTab('scoped-page')}}})();`
	var unload func()
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{"sidebarRight": a.nativeSidebarRightServiceFace(), "sidebarRightTabs": a.nativeSidebarRightTabsFace()}}, &unload)
	firstOwner := a.rightbarPanelOwner()
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			a.syncNativeRightbarTab()
			runtime.View(c)
			if tab := a.rightbarPanelOwner().active(); tab != nil && tab.kind == nativeSidebarKind("scoped-page") {
				def, _ := rightbarTab(tab.kind)
				def.Body(a, c)
			}
		})
	}, 640, 480)
	if err := view.Click("Open scoped page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	original := firstOwner.active()
	if err := view.Click("Bind page refresh"); err != nil {
		t.Fatal(err)
	}
	if !a.nativeSidebarCanRefreshTab(original.id) || !a.nativeSidebarRefreshTab(original.id) {
		t.Fatal("page refresh capability is absent")
	}
	view.Frame()
	if !view.HasText("refreshed 1") {
		t.Fatalf("new refresh binding was lost: %v problems %+v", view.Texts(), runtime.Problems())
	}
	a.sessionID = "other-session"
	secondOwner := a.rightbarPanelOwner()
	independent := a.openRightbarRecord("browser", "", false)
	if err := view.Click("Close original page"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if firstOwner.record(original.id) != nil {
		t.Fatal("held close did not close its original session tab")
	}
	if secondOwner.record(independent.id) != independent {
		t.Fatal("held close changed the foreground Session")
	}
	for key := range a.nativePlugins.Rightbar.commands {
		if key.panel == firstOwner && key.tab == original {
			t.Fatal("closed occurrence retained or rebound commands")
		}
	}
	nativeContributionProblems(t, runtime)
	writeNativeContributionEvidence(t, "rightbar-scoped-actions", map[string]any{"refreshed": 1, "originalSessionClosed": true, "foregroundBrowserRetained": true, "problems": runtime.Problems()})
}
func TestNativeContributionsBuiltinDefinitionsOpenThroughSidebarService(t *testing.T) {
	a := &desktop{sessionID: "contribution-session"}
	a.project.Path = t.TempDir()
	document := `{"version":0,"plugin":{"name":"contribution/builtin-open","entry":"logic.js","root":"launch"},"components":{"launcher":{"render":"launch","hooks":[]}},"nodes":{"launch":{"kind":"element","tag":"div","children":["openBrowser","openFile"]},"openBrowser":{"kind":"element","tag":"button","events":{"onClick":"openBrowser"},"children":["browserLabel"]},"browserLabel":{"kind":"text","value":"Open native browser"},"openFile":{"kind":"element","tag":"button","events":{"onClick":"openFile"},"children":["fileLabel"]},"fileLabel":{"kind":"text","value":"Open native document"}}}`
	path := filepath.Join(a.project.Path, "native.txt")
	if err := os.WriteFile(path, []byte("native document content"), 0644); err != nil {
		t.Fatal(err)
	}
	source := fmt.Sprintf(`(function(){var sidebar;globalThis.__np={apply:function(ctx){sidebar=ctx.sidebarRight;if(!ctx.sidebarRightTabs.get('browser')||!ctx.sidebarRightTabs.get('text'))throw Error('native builtin missing')},openBrowser:function(){sidebar.openTab('browser')},openFile:function(){sidebar.openResource(%q)}}})();`, sidebarfiles.SessionFileAddress(a.sessionID, "native.txt"))
	var unload func()
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{"sidebarRight": a.nativeSidebarRightServiceFace(), "sidebarRightTabs": a.nativeSidebarRightTabsFace()}}, &unload)
	view := ui.NewTester(runtime.View, 640, 240)
	if err := view.Click("Open native browser"); err != nil {
		t.Fatal(err)
	}
	first := a.rightbarPanelOwner().active()
	if first == nil || first.kind != "browser" {
		t.Fatalf("native browser was not opened: %+v", first)
	}
	if err := view.Click("Open native browser"); err != nil {
		t.Fatal(err)
	}
	second := a.rightbarPanelOwner().active()
	if second == nil || second.id == first.id || nativeSidebarContentID(first) == nativeSidebarContentID(second) {
		t.Fatal("multiple native browser pages share occurrence/content identity")
	}
	if err := view.Click("Open native document"); err != nil {
		t.Fatal(err)
	}
	doc := a.rightbarPanelOwner().active()
	if doc == nil || doc.kind != "text" || doc.resource != "native.txt" {
		t.Fatalf("file resource did not reach native document owner: %+v", doc)
	}
	if nativeSidebarContentID(doc) != sidebarfiles.SessionFileAddress(a.sessionID, "native.txt") {
		t.Fatal("native document lost its resource content address")
	}
	nativeContributionProblems(t, runtime)
}

func TestNativeContributionsWorkspaceToastKindPayloadDismissal(t *testing.T) {
	document := `{"version":0,"plugin":{"name":"contribution/toast","entry":"logic.js","root":"toast"},"components":{"match":{"render":"toast","hooks":[]},"other":{"render":"other","hooks":[]}},"nodes":{"toast":{"kind":"element","tag":"button","props":{"aria-label":"Dismiss workspace notice"},"events":{"onClick":"dismiss"},"children":["payload"]},"payload":{"kind":"text","expr":"payload"},"other":{"kind":"text","value":"wrong keyed toast"}},"slots":[{"name":"workspace.toast","component":"match","key":"createFailed"},{"name":"workspace.toast","component":"other","key":"sessionIdCopied"}]}`
	source := `globalThis.__np={payload:function(ctx){if(typeof ctx.props.seq!=='number')throw Error('missing official occurrence seq');return ctx.props.kind+': '+ctx.props.message},dismiss:function(ctx){ctx.props.dismissToast()}}`
	var unload func()
	runtime := nativeContributionRuntime(t, document, source, nativeplugin.Options{}, &unload)
	a := &desktop{}
	view := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill(); a.nativePluginOverlays(c) }, 640, 480)
	if len(view.Texts()) != 0 {
		t.Fatalf("toast rendered before notice: %v", view.Texts())
	}
	a.showNativeWorkspaceToast(map[string]any{"kind": "createFailed", "message": "Host refusal code"})
	view.Frame()
	if !view.HasText("createFailed: Host refusal code") || view.HasText("wrong keyed toast") {
		t.Fatalf("toast dispatch/payload: %v", view.Texts())
	}
	previous := a.nativeWorkspaceToastProps()["dismissToast"].(func())
	a.showNativeWorkspaceToast(map[string]any{"kind": "createFailed", "message": "new failure"})
	previous()
	view.Frame()
	if !view.HasText("createFailed: new failure") {
		t.Fatalf("stale dismissal removed newer toast: %v", view.Texts())
	}
	if err := view.Click("Dismiss workspace notice"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if a.nativePlugins.Toast != nil || len(view.Texts()) != 0 {
		t.Fatalf("plugin dismissal did not change owning state: %v", view.Texts())
	}
	nativeContributionProblems(t, runtime)
	unload()
	a.showNativeWorkspaceToast(map[string]any{"kind": "createFailed", "message": "after unload"})
	view.Frame()
	if len(view.Texts()) != 0 {
		t.Fatalf("unloaded toast still renders: %v", view.Texts())
	}
	writeNativeContributionEvidence(t, "workspace-toast-payload-dismissal-unload", map[string]any{"engine": runtime.EngineName(), "toastKind": "createFailed", "staleDismissalPreservedNewNotice": true, "remainingTexts": view.Texts(), "problems": runtime.Problems()})
	t.Log(fmt.Sprint("actual Goja toast selected by notice.kind, payload visible, dismissal and unload verified"))
}
