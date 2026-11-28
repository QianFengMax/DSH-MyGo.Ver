package nativeplugin

import "testing"

func TestNativeCommandBridgeKeepsOriginalOptionsAndConsumesOnlySuccessfulSelection(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	consumed, focused := 0, 0
	runtime := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.picked=[];ctx.commandUi.register({name:'bridge',label:'Bridge',ui:{kind:'popupSelect',searchLabels:function(){return {placeholder:'Find option',empty:'No options',noResults:'No matching options'}},options:async function(session,signal){globalThis.signal=signal;return [{id:'b',label:'Beta',payload:{secret:'original'},group:{name:'provider',label:'Provider'},confirmation:{title:'Choose Beta?',description:'Changes this session',acknowledgeLabel:'I understand',cancelLabel:'Back',confirmLabel:'Apply'}},{id:'a',label:'Alpha'}]},onSelect:async function(option,session){picked.push(session.sessionId+':'+option.payload.secret)}}})}}`, Options{Session: testSession("s1"), Host: HostServices{Sessions: catalog, ConsumeCommandToken: func(id string, segment map[string]any) bool {
		if id != "s1" {
			t.Errorf("consumed wrong session: %s", id)
		}
		consumed++
		return true
	}, FocusCommandComposer: func(id string) { focused++ }}})
	if err := runtime.ActivateCommand("bridge", "s1", map[string]any{"via": "enter", "token": "/bridge"}); err != nil {
		t.Fatal(err)
	}
	state, err := runtime.CommandPopup("s1")
	if err != nil || !state.Open || len(state.Options) != 2 || state.Options[0].Group.Label != "Provider" || state.SearchLabels.Placeholder != "Find option" {
		t.Fatalf("popup=%+v err=%v", state, err)
	}
	if consumed != 0 {
		t.Fatal("opening a popup consumed the draft")
	}
	if err := runtime.CommandPopupInput("s1", "setSearch", "Beta"); err != nil {
		t.Fatal(err)
	}
	state, _ = runtime.CommandPopup("s1")
	if len(state.Options) != 1 {
		t.Fatalf("search did not filter: %+v", state)
	}
	_ = runtime.CommandPopupInput("s1", "select", 0)
	state, _ = runtime.CommandPopup("s1")
	if state.Confirming == nil || consumed != 0 {
		t.Fatal("selection bypassed confirmation")
	}
	_ = runtime.CommandPopupInput("s1", "confirm")
	if consumed != 0 {
		t.Fatal("confirmation bypassed acknowledgment")
	}
	_ = runtime.CommandPopupInput("s1", "acknowledge", true)
	_ = runtime.CommandPopupInput("s1", "confirm")
	state, _ = runtime.CommandPopup("s1")
	if state.Open || consumed != 1 || focused != 1 || catalog.retained != catalog.released {
		t.Fatalf("settlement popup=%+v consumed=%d focused=%d retain=%d release=%d", state, consumed, focused, catalog.retained, catalog.released)
	}
	host := runtime.logic.(*gojaHost)
	if !commandMenuJS(t, host, `picked.join(',')==='s1:original'`).ToBoolean() {
		t.Fatal("selection lost original option payload")
	}
}

func TestNativeCommandBridgeCancellationReleasesAndRejectsLateResult(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	runtime := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;ctx.commandUi.register({name:'late',ui:{kind:'popupSelect',options:function(session,signal){globalThis.signal=signal;return new Promise(function(resolve){globalThis.finish=resolve})},onSelect:function(){throw Error('must not run')}}})}}`, Options{Session: testSession("s1"), Host: HostServices{Sessions: catalog}})
	if err := runtime.ActivateCommand("late", "s1", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	_ = runtime.DismissOtherCommandPopups("s2")
	host := runtime.logic.(*gojaHost)
	if !commandMenuJS(t, host, `signal.aborted`).ToBoolean() {
		t.Fatal("session switch did not abort options")
	}
	commandMenuJS(t, host, `finish([{id:'late',label:'Late'}])`)
	state, err := runtime.CommandPopup("s1")
	if err != nil || state.Open || catalog.retained != catalog.released {
		t.Fatalf("late result resurrected popup=%+v err=%v retained=%d released=%d", state, err, catalog.retained, catalog.released)
	}
}

func TestLocaleOwnedDisposerAndCallableBind(t *testing.T) {
	runtime := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;var first=ctx.locale.register('owned',{en:{hello:'Hello {name}'}});globalThis.bound=ctx.locale.bind('owned');if(bound!==ctx.locale.bind('owned')||bound('hello',{name:'SDK'})!=='Hello SDK')throw Error('unstable or noncallable translator');first();globalThis.second=ctx.locale.register('owned',{en:{hello:'Replacement'}});first();if(bound('hello')!=='Replacement')throw Error('stale disposer deleted newer owner');ctx.effect(function(){return second},'owned dictionary')}}`, Options{})
	if len(nonLogProblems(runtime)) != 0 {
		t.Fatalf("locale problems=%v", runtime.Problems())
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if runtime.locale.hasNamespace("owned") {
		t.Fatal("close leaked locale registration")
	}
}
