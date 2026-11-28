package nativeplugin

import (
	"dsh-mygo/internal/ui/contextmenus"
	"github.com/dop251/goja"
	"os"
	"path/filepath"
	"testing"
)

func commandMenuJS(t *testing.T, h *gojaHost, script string) goja.Value {
	t.Helper()
	var value goja.Value
	err := h.flight(func() error { var err error; value, err = h.vm.RunString(script); return err })
	if err != nil {
		t.Fatalf("JS: %v\n%s", err, script)
	}
	return value
}
func TestOfficialMenuActionObservesCapturedTargetAndWithdrawal(t *testing.T) {
	runtime := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.menus=ctx.contextMenus;globalThis.inputs=new Set();globalThis.copy='first';globalThis.ran=[];globalThis.unreg=menus.register({id:'real-plugin',target:'file',order:100,observe:function(target){globalThis.observed=target.path;return [{getSnapshot:function(){return copy},subscribe:function(fn){inputs.add(fn);return function(){inputs.delete(fn)}}}]},resolve:async function(target,signal){signal.throwIfAborted();var label=copy;return [{id:'open',label:label,icon:{key:'open'},run:async function(){ran.push(target.path+':'+label)}}]}})}}`, Options{})
	host := runtime.logic.(*gojaHost)
	commandMenuJS(t, host, `var occurrence=menus.resolve({kind:'file',value:{path:'captured.txt',sessionId:'s1'}});var ready=false;occurrence.ready.then(function(){ready=true});`)
	pumpSessionsUntil(t, host, "ready")
	if got := commandMenuJS(t, host, `ready&&observed==='captured.txt'&&inputs.size===1&&occurrence.source.getSnapshot()[0].label==='first'`); !got.ToBoolean() {
		t.Fatalf("official resolution did not publish its async initial action: %s problems=%+v", commandMenuJS(t, host, `JSON.stringify({ready:ready,observed:observed,inputs:inputs.size,rows:occurrence.source.getSnapshot()})`).String(), runtime.Problems())
	}
	commandMenuJS(t, host, `copy='second';Array.from(inputs).forEach(function(fn){fn()});`)
	if got := commandMenuJS(t, host, `occurrence.source.getSnapshot()[0].label==='second'`); !got.ToBoolean() {
		t.Fatal("observed source did not re-resolve")
	}
	commandMenuJS(t, host, `var id=occurrence.source.getSnapshot()[0].id;occurrence.select(id);occurrence.select(id)`)
	if got := commandMenuJS(t, host, `ran.length===1&&ran[0]==='captured.txt:second'&&inputs.size===0`); !got.ToBoolean() {
		t.Fatal("action did not run once against captured target or observation leaked")
	}
	commandMenuJS(t, host, `var withdrawn=menus.resolve({kind:'file',value:{path:'withdrawn.txt'}})`)
	commandMenuJS(t, host, `var withdrawnID=withdrawn.source.getSnapshot()[0].id;unreg();withdrawn.select(withdrawnID)`)
	if got := commandMenuJS(t, host, `ran.length===1&&withdrawn.source.getSnapshot().length===0&&menus.registeredKinds.getSnapshot().length===0&&inputs.size===0`); !got.ToBoolean() {
		t.Fatal("unregister retained an actionable row, kind or subscription")
	}
}
func TestOfficialMenuCancellationRejectsLatePromise(t *testing.T) {
	runtime := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.menus=ctx.contextMenus;globalThis.ran=0;globalThis.signals=[];globalThis.pending=[];menus.register({id:'async',target:'image',resolve:function(target,signal){signals.push(signal);return new Promise(function(resolve){pending.push(resolve)})}})}}`, Options{})
	host := runtime.logic.(*gojaHost)
	value := runtime.ResolveContextMenu(contextmenus.Target{Kind: "image", Value: map[string]any{"url": "captured.png"}})
	value.Dispose()
	waitSessionsQueued(t, host)
	host.PumpHostCalls()
	if got := commandMenuJS(t, host, `signals[0].aborted&&typeof signals[0].throwIfAborted==='function'`); !got.ToBoolean() {
		t.Fatal("dismissal did not abort the live AbortSignal")
	}
	commandMenuJS(t, host, `pending[0]([{id:'late',label:'Late',run:function(){ran++}}])`)
	if len(value.Items()) != 0 {
		t.Fatal("late options repopulated a disposed occurrence")
	}
}
func TestOfficialMenuNestedActionsUseProviderNamespace(t *testing.T) {
	runtime := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.menus=ctx.contextMenus;globalThis.ran=[];['a','b'].forEach(function(provider){menus.register({id:provider,target:'file',order:1,resolve:function(){return [{id:'same',label:provider,children:[{id:'child',label:'Child',run:function(){ran.push(provider)}}]}]}})})}}`, Options{})
	host := runtime.logic.(*gojaHost)
	commandMenuJS(t, host, `var occurrence=menus.resolve({kind:'file',value:{path:'file.txt'}});var rows=occurrence.source.getSnapshot();occurrence.select(rows[1].children[0].id)`)
	if got := commandMenuJS(t, host, `rows.length===2&&rows[0].id!==rows[1].id&&ran.join(',')==='b'`); !got.ToBoolean() {
		t.Fatal("provider IDs collided or nested action did not execute")
	}
}
func TestPopupForRetainedSessionIsolationAndDismiss(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	runtime := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.ref=ctx.sessions.retain('s1',{source:'commands'});globalThis.ref2=ctx.sessions.retain('s2',{source:'commands'});globalThis.selected=[]}}`, Options{Host: HostServices{Sessions: catalog}})
	host := runtime.logic.(*gojaHost)
	pumpSessionsUntil(t, host, "ctx.sessions.scope('s1')!==undefined&&ctx.sessions.scope('s2')!==undefined")
	commandMenuJS(t, host, `var a=ctx.commandUi.popupFor(ctx.sessions.scope('s1')),b=ctx.commandUi.popupFor(ctx.sessions.scope('s2'));var signal;var spec={options:async function(session,s){signal=s;return [{id:'safe',label:'Safe',active:true,confirmation:{title:'Risk'}}]},onSelect:async function(option,session){selected.push(session.sessionId+':'+option.id)}};a.open('test',spec,{sessionId:'s1'},{via:'enter',token:'/test'})`)
	commandMenuJS(t, host, `a.select(0)`)
	if got := commandMenuJS(t, host, `a===ctx.commandUi.popupFor(ctx.sessions.scope('s1'))&&a!==b&&!b.state.getSnapshot().open&&a.state.getSnapshot().confirming.id==='safe'&&selected.length===0`); !got.ToBoolean() {
		t.Fatal("popup session identity or confirmation gate is incorrect")
	}
	commandMenuJS(t, host, `a.acknowledge(true);a.confirm()`)
	if got := commandMenuJS(t, host, `selected.join(',')==='s1:safe'&&!a.state.getSnapshot().open`); !got.ToBoolean() {
		t.Fatal("popup did not run accepted option with captured session")
	}
	commandMenuJS(t, host, `a.open('test',spec,{sessionId:'s1'},{});ctx.commandUi.dismiss('test')`)
	if got := commandMenuJS(t, host, `!a.state.getSnapshot().open&&signal.aborted`); !got.ToBoolean() {
		t.Fatal("command dismissal did not close and abort popup")
	}
	if got := commandMenuJS(t, host, `var rejected=false;try{ctx.commandUi.popupFor({sessionId:'s1'})}catch(error){rejected=true};rejected`); !got.ToBoolean() {
		t.Fatal("popup accepted an unretained lookalike scope")
	}
}

func TestCommandDisposerInvalidatesRenderedCandidateAndDuplicateDoesNotReplace(t *testing.T) {
	runtime := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.ran=[];globalThis.remove=ctx.commandUi.register({name:'capture',label:'Capture',ui:{kind:'action',run:function(session){ran.push('first:'+session.sessionId)}}})}}`, Options{Session: testSession("original")})
	host := runtime.logic.(*gojaHost)
	candidates, err := runtime.Commands()
	if err != nil || len(candidates) != 1 {
		t.Fatalf("candidates=%v err=%v", candidates, err)
	}
	old := candidates[0]
	commandMenuJS(t, host, `var duplicateRejected=false;try{ctx.commandUi.register({name:'capture',label:'Bad replacement',ui:{kind:'action',run:function(){ran.push('wrong')}}})}catch(error){duplicateRejected=true}`)
	old.UI.Action.Run(runtime.commandSession())
	commandMenuJS(t, host, `remove()`)
	old.UI.Action.Run(runtime.commandSession())
	if got := commandMenuJS(t, host, `duplicateRejected&&ran.join(',')==='first:original'`); !got.ToBoolean() {
		t.Fatal("duplicate registration replaced action or stale candidate remained executable")
	}
}

// Exercise the installed official business callbacks; the model directory is a keyless host fixture.
func TestCommandSDKModelSelectionRunsOfficialCallbacks(t *testing.T) {
	root := os.Getenv("DSH_PARITY_SDK_ROOT")
	if root == "" {
		root = "E:/DSH-Tauri-data/dependencies/dsh-0.2.1-rc.5-41234040595"
	}
	source, err := os.ReadFile(filepath.Join(root, "node_modules/@deepseek-ai/dsh-client-ui-model-selection/lib/client.js"))
	if os.IsNotExist(err) {
		t.Skip("installed SDK fixture is unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	loader := `globalThis.window={__ModuleLoader__:{load:function(def){globalThis.sdk=def.factory(function(name){if(name==='@deepseek-ai/cordis')return {Service:class Service{}};return {IconDataOutlineRegular:function IconDataOutlineRegular(){}}})}}};`
	apply := `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.ref=ctx.sessions.retain('sdk-session',{source:'official-model-command'});globalThis.picked=[];globalThis.catalog={groups:[{id:'fixture-provider',name:'Fixture provider',models:[{id:'fixture-model',name:'Fixture model',reasoning:{defaultEffort:'medium'}}]}],current:null,failures:[]};var directory={load:async function(){return catalog},store:{getSnapshot:function(){return catalog}},select:async function(selection){picked.push(selection);return {ok:true}}};var register=ctx.commandUi.register;ctx.commandUi.register=function(value){globalThis.sdkCommand=value;return register(value)};ctx.plugin=function(){};ctx.inject=function(names,callback){if(names[0]!=='commandUi')return;var scope=Object.create(ctx);scope.modelDirectories={directoryFor:function(id){if(id!=='sdk-session')throw new Error('wrong captured session');return directory}};callback(scope)};sdk.apply(ctx)}}`
	runtime := newHandRuntime(t, commandCopyDocument, loader+string(source)+"\n"+apply, Options{Session: testSession("sdk-session"), Host: HostServices{Sessions: &fakeSessionsCatalog{}}})
	host := runtime.logic.(*gojaHost)
	candidates, err := runtime.Commands()
	if err != nil || len(candidates) != 1 || candidates[0].Name != "model" {
		t.Fatalf("official command did not register: %+v err=%v problems=%v", candidates, err, runtime.Problems())
	}
	pumpSessionsUntil(t, host, "ctx.sessions.scope('sdk-session')!==undefined")
	commandMenuJS(t, host, `var popup=ctx.commandUi.popupFor(ctx.sessions.scope('sdk-session'));popup.open('model',sdkCommand.ui,{sessionId:'sdk-session'},{via:'enter',token:'/model'})`)
	if got := commandMenuJS(t, host, `popup.state.getSnapshot().options[0].label==='Fixture model'`); !got.ToBoolean() {
		t.Fatal("official options callback did not reach directory")
	}
	commandMenuJS(t, host, `popup.select(0)`)
	if got := commandMenuJS(t, host, `picked.length===1&&picked[0].provider==='fixture-provider'&&picked[0].model==='fixture-model'&&picked[0].reasoningEffort==='medium'&&!popup.state.getSnapshot().open`); !got.ToBoolean() {
		t.Fatal("official onSelect callback did not execute the captured model choice")
	}
}
