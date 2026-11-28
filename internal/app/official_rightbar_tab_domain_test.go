package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

func sidebarTabDomainConsumers(t *testing.T) string {
	t.Helper()
	read := func(pkg, match string) string {
		text, err := os.ReadFile(filepath.Join(".research", "upstream", "dsh-full", "packages", "client", pkg, "src", "client", "index.ts"))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(text), "\n") {
			if strings.Contains(line, match) {
				return strings.TrimSpace(line)
			}
		}
		t.Fatalf("official %s consumer missing %s", pkg, match)
		return ""
	}
	files := strings.TrimPrefix(read("ui-sidebar-files", "const source = ctx.sidebarRight.tabDomain.occurrence"), "const source = ")
	params := strings.ReplaceAll(read("ui-sidebar-terminal", ".navigation.getSnapshot().params"), " as TabId", "")
	address := strings.TrimPrefix(strings.ReplaceAll(read("ui-sidebar-terminal", "const contentId = ctx.sidebarRight.tabDomain.occurrence"), " as TabId", ""), "const contentId = ")
	return "function fileSource(sessionId,tabId){return " + files + ";}function terminalParams(sessionId,key){return " + params + ";}function terminalAddress(sessionId,key){return " + address + ";}"
}

func sidebarTabDomainRuntime(t *testing.T, a *desktop, program string) *nativeplugin.Runtime {
	return sidebarTabDomainRuntimeRegistered(t, a, program, true)
}

func sidebarTabDomainRuntimeRegistered(t *testing.T, a *desktop, program string, register bool) *nativeplugin.Runtime {
	t.Helper()
	document := `{"version":0,"plugin":{"name":"contribution/tab-domain","entry":"logic.js","root":"root"},"components":{"root":{"render":"root","hooks":[{"kind":"state","slot":0,"init":"idle"}]}},"nodes":{"root":{"kind":"element","tag":"div","children":["run","status"]},"run":{"kind":"element","tag":"button","events":{"onClick":"run"},"children":["label"]},"label":{"kind":"text","value":"Exercise tab domain"},"status":{"kind":"text","expr":"status"}}}`
	registration := ""
	if register {
		registration = `ctx.sidebarRightTabs.register({id:"tab-domain/page",kind:"domain-page",multiple:true,title:function(){return "Domain page"}});`
	}
	source := `var owner;globalThis.__np={apply:function(ctx){owner=ctx;` + registration + `},status:function(ctx){return ctx.state(0)},run:function(event){var ctx=owner,side=ctx.sidebarRight;function require(value,message){if(!value)throw Error(message)};` + sidebarTabDomainConsumers(t) + program + `;event.setState(0,"domain passed");}}`
	return nativeContributionRuntime(t, document, source, nativeplugin.Options{Services: map[string]any{"sidebarRight": a.nativeSidebarRightServiceFace(), "sidebarRightTabs": a.nativeSidebarRightTabsFace(), "domainProbe": map[string]any{"layout": func(session string) string {
		state := a.nativeSidebarRightService().sessionState(session)
		if state == nil || state.dock == nil {
			return `{}`
		}
		data, err := json.Marshal(state.dock.Layout())
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}}}})
}

func TestNativeSidebarTabDomainOfficialConsumers(t *testing.T) {
	a := &desktop{sessionID: "domain-session"}
	a.project.Path = t.TempDir()
	runtime := sidebarTabDomainRuntime(t, a, `side.openTab("domain-page",{params:{terminalId:"terminal-one",shellPath:"/bin/sh"}});var target=side.commandTarget();var source=fileSource(target.sessionId,target.tabId);var params=terminalParams(target.sessionId,target.tabId);require(params.terminalId==="terminal-one"&&params.shellPath==="/bin/sh","actual terminal consumer lost params");require(terminalAddress(target.sessionId,target.tabId)===source.getSnapshot().address,"actual file/terminal consumers disagree");require(source.getSnapshot()===source.getSnapshot(),"navigation snapshot identity changed without navigation");`)
	defer func() { _ = runtime.Close(); a.syncNativeRightbarTab() }()
	view := ui.NewTester(runtime.View, 700, 180)
	if err := view.Click("Exercise tab domain"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("domain passed") {
		t.Fatalf("actual file/terminal consumers: texts=%v problems=%+v", view.Texts(), runtime.Problems())
	}
	nativeContributionProblems(t, runtime)
}

func TestNativeSidebarTabDomainNavigationCloseRestoreAndDispose(t *testing.T) {
	a := &desktop{sessionID: "domain-session"}
	a.project.Path = t.TempDir()
	runtime := sidebarTabDomainRuntime(t, a,
		`var d=side.tabDomain,missing=false;try{d.occurrence("domain-session",{id:"missing"})}catch(e){missing=e.message.indexOf("no committed occurrence")>=0}require(missing,"unknown occurrence did not fail");
 var address="dsh-resource://session/shared",session="domain-session";
 side.openResource(address,{kind:"domain-page",revealIfOpened:false,params:{terminalId:"one"}});var first=side.commandTarget(),held=d.occurrence(session,{id:first.tabId}),source=fileSource(session,first.tabId);
 require(held===first.occurrence,"command target returned another domain occurrence");
 var snapshot=source.getSnapshot();d.navigate(session,first.tabId,{address:address,params:{terminalId:"two",shellPath:"/bin/sh"}});
 require(source.getSnapshot()!==snapshot&&source.getSnapshot().revision===snapshot.revision+1,"navigation did not publish exactly one new snapshot");require(terminalParams(session,first.tabId).terminalId==="two","terminal did not read domain write");require(side.commandTarget().occurrence.navigation.getSnapshot()===source.getSnapshot(),"owner command face diverged");
 side.openResource(address,{kind:"domain-page",revealIfOpened:false,params:{terminalId:"other"}});var second=side.commandTarget(),sibling=d.occurrence(session,{id:second.tabId});
 require(first.tabId!==second.tabId&&held!==sibling&&held.id!==sibling.id,"same address merged independent occurrences");require(fileSource(session,first.tabId)===source&&terminalParams(session,first.tabId).terminalId==="two","selection redirected arbitrary tab lookup");
 var errors=0,off=source.subscribe(function(){errors++;throw Error("retired navigation observer fired")});
 side.closeIn(session,first.tabId);require(held.signal.aborted&&!sibling.signal.aborted,"close aborted wrong occurrence");var oldReason=held.signal.reason;try{held.signal.throwIfAborted();require(false,"missing abort throw")}catch(e){require(e===oldReason&&e.name==="AbortError","abort reason identity lost")}
 side._undo();var restored=d.occurrence(session,{id:first.tabId});require(restored!==held&&restored.id!==held.id&&!restored.signal.aborted,"undo revived closed lifetime");require(restored.navigation.getSnapshot().params===undefined&&restored.navigation.getSnapshot().revision===0,"undo leaked native historical params/revision into compatibility domain");
 require(!sibling.signal.aborted,"undo replaced unrelated occurrence");var count=side.tabsIn(session).length;held.tabActions.openTab("domain-page");require(side.tabsIn(session).length===count,"old actions revived a closed record");
 var live=fileSource(session,first.tabId);live.subscribe(function(){throw Error("disposed queued navigation observer fired")});d.navigate(session,first.tabId,{address:address,params:{terminalId:"after"}});d.dispose();
 require(restored.signal.aborted&&sibling.signal.aborted,"dispose left a session occurrence alive");missing=false;try{d.occurrence(session,{id:second.tabId})}catch(e){missing=true}require(missing,"dispose kept occurrence lookup alive");off();off();require(errors===0,"retired source notified");`)
	defer func() { _ = runtime.Close(); a.syncNativeRightbarTab() }()
	view := ui.NewTester(runtime.View, 700, 180)
	if err := view.Click("Exercise tab domain"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("domain passed") {
		t.Fatalf("domain lifecycle: texts=%v problems=%+v", view.Texts(), runtime.Problems())
	}
	nativeContributionProblems(t, runtime)
	d := a.nativePlugins.Rightbar.tabDomain
	if len(d.held) != 0 || d.stop != nil {
		t.Fatalf("dispose retained held=%d watch=%v", len(d.held), d.stop != nil)
	}
	if len(a.nativePlugins.Rightbar.listeners) != 0 {
		t.Fatalf("dispose retained %d owner subscriptions", len(a.nativePlugins.Rightbar.listeners))
	}
}

func TestNativeSidebarTabDomainCrossVMConsumerDisposal(t *testing.T) {
	a := &desktop{sessionID: "domain-session"}
	a.project.Path = t.TempDir()
	s := a.nativeSidebarRightService()
	if err := s.openPage("browser", nil); err != nil {
		t.Fatal(err)
	}
	first := sidebarTabDomainRuntimeRegistered(t, a, `var target=side.commandTarget();ctx.held=side.tabDomain.occurrence(target.sessionId,{id:target.tabId});ctx.source=fileSource(target.sessionId,target.tabId);ctx.source.subscribe(function(){event.setState(0,"observed "+terminalParams(target.sessionId,target.tabId).terminalId)});`, false)
	defer first.Close()
	av := ui.NewTester(first.View, 700, 180)
	if err := av.Click("Exercise tab domain"); err != nil {
		t.Fatal(err)
	}
	second := sidebarTabDomainRuntimeRegistered(t, a, `var target=side.commandTarget(),held=side.tabDomain.occurrence(target.sessionId,{id:target.tabId});require(!held.signal.aborted,"consumer disposal cancelled shared owner");side.tabDomain.navigate(target.sessionId,target.tabId,{address:held.navigation.getSnapshot().address,params:{terminalId:"terminal-two"}});require(terminalParams(target.sessionId,target.tabId).terminalId==="terminal-two","second VM did not see owner mutation");`, false)
	defer second.Close()
	bv := ui.NewTester(second.View, 700, 180)
	if err := bv.Click("Exercise tab domain"); err != nil {
		t.Fatal(err)
	}
	av.Frame()
	if !av.HasText("observed terminal-two") {
		t.Fatalf("first consumer did not observe second: %v problems=%+v", av.Texts(), first.Problems())
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if err := bv.Click("Exercise tab domain"); err != nil {
		t.Fatal(err)
	}
	if !bv.HasText("domain passed") {
		t.Fatalf("second consumer lost owner: %v problems=%+v", bv.Texts(), second.Problems())
	}
	for _, h := range s.tabDomain.held {
		h.mu.Lock()
		count := len(h.listeners)
		h.mu.Unlock()
		if count != 0 {
			t.Fatalf("closed consumer kept %d navigation observers", count)
		}
	}
	nativeContributionProblems(t, second)
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	a.disposeRightbar()
	if len(s.listeners) != 0 || len(s.tabDomain.held) != 0 {
		t.Fatalf("owner disposal retained subscriptions=%d records=%d", len(s.listeners), len(s.tabDomain.held))
	}
}

func TestNativeSidebarTabDomainPendingSyncRequiresResourcePin(t *testing.T) {
	a := &desktop{sessionID: "domain-session"}
	a.project.Path = t.TempDir()
	runtime := sidebarTabDomainRuntime(t, a, `side.openTab("domain-page");var current=side.commandTarget(),d=side.tabDomain,layout=JSON.parse(ctx.domainProbe.layout(current.sessionId));
 d.navigate(current.sessionId,"future-record",{address:"dsh-resource://session/future",params:{terminalId:"pending"}});var pending=d.occurrence(current.sessionId,{id:"future-record"});require(pending.navigation.getSnapshot().revision===1&&terminalParams(current.sessionId,"future-record").terminalId==="pending","pre-commit navigation was not retained");
 var required=false,failure="no error";try{d.sync(current.sessionId,layout)}catch(e){failure=e.message;required=e.message.indexOf("resource pin capability is required")>=0}require(required,"sync pretended a missing resource owner pinned content: "+failure+" layout="+JSON.stringify(layout));require(pending.signal.aborted,"committed sync did not discard vanished pending record");`)
	defer runtime.Close()
	a.nativePlugins.Rightbar.tabDomain.pin = nil
	view := ui.NewTester(runtime.View, 700, 180)
	if err := view.Click("Exercise tab domain"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("domain passed") {
		t.Fatalf("pending/sync/pin: %v problems=%+v", view.Texts(), runtime.Problems())
	}
	nativeContributionProblems(t, runtime)
}
