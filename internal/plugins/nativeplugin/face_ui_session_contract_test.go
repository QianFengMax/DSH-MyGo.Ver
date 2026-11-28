package nativeplugin

import (
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUiSessionContractSourcesShareGeneration(t *testing.T) {
	service := NewUiSessionService(UiSessionOptions{})
	_, host := newUiSessionHarness(t, service, uiSessionHarnessLogic, nil)
	uiSessionJS(t, host, `
 var one=sessions.retain('s1',{source:'first'}),two=sessions.retain('s1',{source:'second'});
 var source=uiSession.bindingSource(one),other=uiSession.bindingSource(two),changes=0;
 if(source!==other)throw Error('one live generation must share one binding source');
 if(source.getSnapshot().key!=='s1')throw Error('live binding absent');
 if(uiSession.bindingSource(undefined)!==uiSession.bindingSource(undefined))throw Error('absence source identity');
 source.subscribe(()=>changes++);one.release();
 if(source.getSnapshot().key!=='s1'||changes!==0)throw Error('one reference retired the shared generation');
 two.release();
 `)
	host.PumpHostCalls()
	uiSessionJS(t, host, `
 if(source.getSnapshot().key!==undefined||changes!==1)throw Error('last release did not withdraw generation');
 `)
}

func TestUiSessionContractAdapterDrivesOfficialSidebarViews(t *testing.T) {
	bundle := officialUiSessionSidebarProgram(t)
	// The selection effect and both view classes are read from fixed official source.
	logic := string(bundle) + `
 globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.uiSession=ctx.uiSession;globalThis.sessions=ctx.sessions;
 globalThis.views=new __officialSidebarViews.SidebarSessionViews(ctx.sessions);
 ctx.effect(()=>{
  const current=ctx.uiSession.adapter.current;
  const sync=()=>{views.select(current.getSnapshot().key)};
  const unsubscribe=current.subscribe(sync);sync();
  return()=>{unsubscribe();views.dispose()};
 },'ui-sidebar-right: retained Session views');
 }};
 `
	service := NewUiSessionService(UiSessionOptions{})
	runtime, host := newUiSessionHarness(t, service, logic, nil)
	uiSessionJS(t, host, `if(views.source.getSnapshot().length!==0)throw Error('unexpected initial view');`)
	runtime.SetSession("s1")
	host.PumpHostCalls()
	uiSessionJS(t, host, `
 var firstView=views.source.getSnapshot()[0];
 if(!firstView||firstView.sessionId!=='s1'||!firstView.selected)throw Error('native current binding did not select sidebar');
 var tabLifetime=new AbortController(),releaseTab=firstView.retainTab('tab-1',tabLifetime.signal);
 var marker={native:'children'},emptyCalls=0;
 if(uiSession.adapter.renderArea(uiSession.adapter.current.getSnapshot(),{children:marker,empty:()=>{emptyCalls++;return 'empty'}})!==marker||emptyCalls)throw Error('live renderArea branch');
 if(uiSession.adapter.renderArea(uiSession.adapter.bindingSource(undefined).getSnapshot(),{children:marker,empty:()=>{emptyCalls++;return 'empty'}})!=='empty'||emptyCalls!==1)throw Error('empty renderArea branch');
 `)
	runtime.SetSession("s2")
	host.PumpHostCalls()
	uiSessionJS(t, host, `
 var rows=views.source.getSnapshot();
 if(rows.length!==2||!rows.some(x=>x.sessionId==='s2'&&x.selected)||!rows.some(x=>x.sessionId==='s1'&&!x.selected))throw Error('retained background and selected foreground diverged');
 `)
	runtime.SetSession("")
	host.PumpHostCalls()
	uiSessionJS(t, host, `
 if(uiSession.adapter.current.getSnapshot().key!==undefined)throw Error('current selection was retained by its own mainView reference');
 var rows=views.source.getSnapshot();if(rows.length!==1||rows[0].sessionId!=='s1'||rows[0].selected)throw Error('background view kept as foreground');
 releaseTab();if(views.source.getSnapshot().length!==0)throw Error('retired sidebar view leaked');
 `)
}

func TestUiSessionContractCompiledHooksReadNativeSources(t *testing.T) {
	output := uiSessionCompileContract(t)
	service := NewUiSessionService(UiSessionOptions{Access: func(id, action string) bool { return id == "s1" && action == "session/prompt" }})
	producer, host := newUiSessionHarness(t, service, uiSessionHarnessLogic, nil)
	uiSessionJS(t, host, `
 var subscribers=new Set(),snapshot={title:'plan-one',text:'chat-one'};
 var shared={getSnapshot:()=>snapshot,subscribe:listener=>{subscribers.add(listener);return()=>subscribers.delete(listener)}};
 var title={getSnapshot:()=>snapshot.title,subscribe:shared.subscribe};
 var lookups=[];
 uiSession.provide({hooks:['conversation'],keyedHooks:['plans'],resolve:binding=>({
  hooks:{conversation:shared},keyedHooks:{plans:(key,member)=>{lookups.push([key,member]);return key==='plan'?(member==='title'?title:shared):undefined}}
 })});
 globalThis.push=value=>{snapshot={title:'plan-'+value,text:'chat-'+value};for(const listener of [...subscribers])listener()};
 `)
	document, err := os.ReadFile(filepath.Join(output, "plugin.ir.json"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(output, "logic.js"))
	if err != nil {
		t.Fatal(err)
	}
	source = append(source, []byte(";var originalApply=__np.apply;__np.apply=function(ctx){globalThis.ctx=ctx;return originalApply(ctx)};")...)
	consumer, err := LoadDocument(document, source, Options{Session: testSession("s1"), Host: HostServices{Sessions: &fakeSessionsCatalog{}}, Services: map[string]any{"uiSession": service}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = consumer.Close() })
	t.Cleanup(consumer.RegisterSlots())
	view := ui.NewTester(func(c *ui.Context) { consumer.RenderSlot(c, "conversation.approval.detail", nil) }, 900, 200)
	if !view.HasText("allowed") || !view.HasText("scope-allowed") || !view.HasText("plan-one") || !view.HasText("chat-one") {
		t.Fatalf("compiled source consumer did not read native hooks: texts=%q problems=%+v", view.Texts(), consumer.Problems())
	}
	uiSessionJS(t, host, "if(!lookups.some(x=>x[0]==='plan'&&x[1]==='title'))throw Error('compiled keyed member was dropped')")
	consumerHost := consumer.logic.(*gojaHost)
	uiSessionJS(t, consumerHost, `
 var reference=ctx.sessions.retain('s1',{source:'keyed-contract'});
 var lookup=ctx.uiSession.adapter.bindingSource(reference).getSnapshot().keyedHooks.plans;
 if(lookup('plan')!==lookup('plan'))throw Error('same live keyed source changed identity');
 if(lookup('plan','title').getSnapshot()!=='plan-one'||lookup('missing')!==undefined)throw Error('member or absent keyed source lost');
 reference.release();
 `)
	uiSessionJS(t, host, `push('two');`)
	for index := 0; index < 4; index++ {
		consumerHost.PumpHostCalls()
		view.Frame()
	}
	if !view.HasText("plan-two") || !view.HasText("chat-two") {
		t.Fatalf("source change did not reach compiled component: %q %+v", view.Texts(), consumer.Problems())
	}
	if err := consumer.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		host.PumpHostCalls()
		if uiSessionJS(t, host, "subscribers.size").ToInteger() == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("compiled consumer kept provider subscriptions after scope disposal")
		}
		time.Sleep(time.Millisecond)
	}
	if problems := producer.Problems(); len(problems) > 0 {
		t.Fatalf("provider diagnostics: %+v", problems)
	}
	if problems := consumer.Problems(); len(problems) > 0 {
		t.Fatalf("consumer diagnostics: %+v", problems)
	}
}

func TestUiSessionContractCompiledOwnerSnapshotsKeepMemberAndSelector(t *testing.T) {
	output := uiSessionCompileContract(t)
	runtime, err := LoadDir(output, Options{Session: testSession("s1"), Host: HostServices{OwnerProps: func(string) map[string]any {
		return map[string]any{"__hooks": map[string]any{
			"sessionAccess": map[string]any{"s1": map[string]any{"session/prompt": false}},
			"access":        map[string]any{"session/prompt": false},
			"plans":         map[string]any{"plan": map[string]any{"title": "legacy-plan"}},
			"conversation":  map[string]any{"text": "legacy-chat"},
		}}
	}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	t.Cleanup(runtime.RegisterSlots())
	view := ui.NewTester(func(c *ui.Context) { runtime.RenderSlot(c, "conversation.approval.detail", nil) }, 900, 200)
	if !view.HasText("denied") || !view.HasText("scope-denied") || !view.HasText("legacy-plan") || !view.HasText("legacy-chat") {
		t.Fatalf("owner hook data lost selector/member: texts=%q problems=%+v", view.Texts(), runtime.Problems())
	}
}
