package nativeplugin

import (
	"testing"
)

const typertOwnedValueTestJS = `typertOwnedValue=function(value,release){var active=true;var owned={value:value};owned[Symbol.for("dsh.typert.owned-value")]=true;owned[Symbol.dispose]=function(){if(!active)return;active=false;release()};return owned};`

func TestTypertPublicContextAdapterAndOwnership(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	logic := typertOwnedValueTestJS + `globalThis.__np={apply:function(ctx){
    globalThis.ctx=ctx;
    globalThis.adapter=ctx.typert.contexts.getClient('agent');
    globalThis.unregister=ctx.typert.contexts.registerClient('agent',{
      identity:function(candidate){return ctx.sessions.sessionOf(candidate)?.sessionId},
      resolve:function(sessionId){var reference=ctx.sessions.retainAgentScope(sessionId);return typertOwnedValue(reference.binding.ctx,function(){reference.release()})}
    });
    globalThis.adapter=ctx.typert.contexts.getClient('agent');
  }}`
	runtime := newHandRuntime(t, commandCopyDocument, logic, Options{Host: HostServices{Sessions: catalog}})
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("public registerClient call failed: %v", problems)
	}
	host := runtime.logic.(*gojaHost)
	if !commandMenuJS(t, host, `(function(){var reference=ctx.sessions.retainAgentScope('agent-public');try{if(adapter.identity(reference.binding.ctx)!=='agent-public')return false}finally{reference.release()}var owned=adapter.resolve('agent-public');try{return owned[Symbol.for('dsh.typert.owned-value')]===true&&adapter.identity(owned.value)==='agent-public'}finally{owned[Symbol.dispose]();owned[Symbol.dispose]()}})()`).ToBoolean() {
		t.Fatal("Client adapter identity/owned resolver did not preserve the retained Agent scope")
	}
	if catalog.retained != catalog.released {
		t.Fatalf("owned invocation leaked Session refs: retained=%d released=%d", catalog.retained, catalog.released)
	}
	if !commandMenuJS(t, host, `(function(){unregister();return ctx.typert.contexts.getClient('agent')===undefined})()`).ToBoolean() {
		t.Fatal("Client adapter disposer left the registration visible")
	}
}

func TestTypertContextRegistryReplayAndVMIsolation(t *testing.T) {
	logic := "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.adapter={identity:function(value){return value},resolve:function(){}};globalThis.stop=ctx.typert.contexts.registerClient('agent',adapter)}}"
	first := newHandRuntime(t, commandCopyDocument, logic, Options{})
	second := newHandRuntime(t, commandCopyDocument, logic, Options{})
	host := first.logic.(*gojaHost)
	commandMenuJS(t, host, "globalThis.oldCtx=ctx;globalThis.oldStop=stop;stop();globalThis.newAdapter={identity:function(){return 'new'},resolve:function(){}};ctx.typert.contexts.registerClient('agent',newAdapter);oldStop()")
	if !commandMenuJS(t, host, "ctx.typert.contexts.getClient('agent')===newAdapter").ToBoolean() {
		t.Fatal("stale disposer removed replacement")
	}
	if _, err := host.Apply(); err != nil {
		t.Fatal(err)
	}
	if !commandMenuJS(t, host, "oldCtx.typert.contexts.getClient('agent')===undefined && ctx.typert.contexts.getClient('agent')===adapter").ToBoolean() {
		t.Fatal("apply replay retained old registry")
	}
	if !commandMenuJS(t, host, "(function(){try{oldCtx.typert.contexts.registerClient('late',adapter);return false}catch(e){return /disposed/.test(String(e))}})()").ToBoolean() {
		t.Fatal("disposed owner accepted registration")
	}
	if err := host.Close(); err != nil {
		t.Fatal(err)
	}
	other := second.logic.(*gojaHost)
	if !commandMenuJS(t, other, "ctx.typert.contexts.getClient('agent')===adapter").ToBoolean() {
		t.Fatal("closing one VM removed another VM registration")
	}
}

func TestTypertContextIdentityRejectsReleasedAndForgedScopes(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	logic := typertOwnedValueTestJS + "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;ctx.typert.contexts.registerClient('agent',{identity:function(value){return ctx.sessions.sessionOf(value)?.sessionId},resolve:function(id){var ref=ctx.sessions.retainAgentScope(id);return typertOwnedValue(ref.binding.ctx,function(){ref.release()})}});globalThis.adapter=ctx.typert.contexts.getClient('agent')}}"
	runtime := newHandRuntime(t, commandCopyDocument, logic, Options{Host: HostServices{Sessions: catalog}})
	if p := runtime.Problems(); len(p) != 0 {
		t.Fatal(p)
	}
	host := runtime.logic.(*gojaHost)
	if !commandMenuJS(t, host, "(function(){var a=adapter.resolve('scope-a'),b=adapter.resolve('scope-b');var ok=adapter.identity(a.value)==='scope-a'&&adapter.identity(b.value)==='scope-b'&&adapter.identity({sessionId:'scope-a'})===undefined;var old=a.value;a[Symbol.dispose]();a[Symbol.dispose]();ok=ok&&adapter.identity(old)===undefined&&adapter.identity(b.value)==='scope-b';b[Symbol.dispose]();return ok})()").ToBoolean() {
		t.Fatal("context identity leaked between retained generations or accepted a forged scope")
	}
	if catalog.retained != catalog.released {
		t.Fatalf("references leaked: retained=%d released=%d", catalog.retained, catalog.released)
	}
}
