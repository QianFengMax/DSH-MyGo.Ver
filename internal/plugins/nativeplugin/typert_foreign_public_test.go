package nativeplugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dop251/goja"
)

func installedForeignContextSource(t *testing.T) string {
	t.Helper()
	root := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if root == "" {
		t.Fatal("DSH_MYGO_RUNTIME_ROOT required")
	}
	raw, err := os.ReadFile(filepath.Join(root, "node_modules/@deepseek-ai/dsh-api-session-controller/lib/client.js"))
	if err != nil {
		t.Fatal(err)
	}
	source := string(raw)
	section := func(start, end string) string {
		a := strings.Index(source, start)
		if a < 0 {
			t.Fatal(start)
		}
		b := strings.Index(source[a:], end)
		if b < 0 {
			t.Fatal(end)
		}
		return source[a : a+b]
	}
	return section("const TYPERT_OWNED_VALUE =", "//#endregion") + "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;const sessions=ctx.sessions;" + section(`ctx.typert.contexts.registerClient("agent",`, "ctx.effect(() => async () =>") + "}}"
}

func TestForeignContextInstalledPublicResolveIdentity(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	registry := &TypertContextRegistry{}
	options := Options{Host: HostServices{Sessions: catalog, Services: map[string]any{"typertContexts": registry}}}
	provider := newHandRuntime(t, commandCopyDocument, installedForeignContextSource(t), options)
	consumer := newHandRuntime(t, commandCopyDocument, "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx}}", options)
	if len(provider.Problems()) != 0 || len(consumer.Problems()) != 0 {
		t.Fatalf("apply: %v %v", provider.Problems(), consumer.Problems())
	}
	caller := consumer.logic.(*gojaHost)
	if !commandMenuJS(t, caller, `(function(){globalThis.adapter=ctx.typert.contexts.getClient('agent');globalThis.a=adapter.resolve('foreign-a');globalThis.b=adapter.resolve('foreign-b');return a[Symbol.for('dsh.typert.owned-value')]&&b[Symbol.for('dsh.typert.owned-value')]&&!(a instanceof Promise)&&adapter.identity(a.value)==='foreign-a'&&adapter.identity(b.value)==='foreign-b'&&ctx.sessions.sessionOf(a.value).sessionId==='foreign-a'})()`).ToBoolean() {
		t.Fatal("unchanged installed adapter did not resolve independent native scopes synchronously")
	}
	commandMenuJS(t, caller, `globalThis.old=a.value;a[Symbol.dispose]();a[Symbol.dispose]();`)
	if !commandMenuJS(t, caller, `adapter.identity(old)===undefined&&adapter.identity(b.value)==='foreign-b'`).ToBoolean() {
		t.Fatal("release invalidated wrong generation")
	}
	commandMenuJS(t, caller, `b[Symbol.dispose]();b[Symbol.dispose]()`)
	if catalog.retained != catalog.released {
		t.Fatalf("owned lease leak: %d/%d", catalog.retained, catalog.released)
	}
	if err := provider.Close(); err != nil {
		t.Fatal(err)
	}
	if !commandMenuJS(t, caller, `ctx.typert.contexts.getClient('agent')===undefined`).ToBoolean() {
		t.Fatal("provider registration leaked")
	}
	if err := consumer.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("installed original public synchronous resolve/identity; owned leases %d/%d", catalog.retained, catalog.released)
}

func TestVMExecutionAuthorityCannotBorrowActiveEntry(t *testing.T) {
	runtime := newHandRuntime(t, commandCopyDocument, "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx}}", Options{})
	host := runtime.logic.(*gojaHost)
	other := newHandRuntime(t, commandCopyDocument, "globalThis.__np={apply:function(ctx){}}", Options{}).logic.(*gojaHost)
	err := host.flight(func() error {
		if !host.ownsVMExecution() || !host.executing.Load() {
			t.Fatal("active entry lacks owner authority")
		}
		type response struct {
			err     error
			entered bool
		}
		done := make(chan response, 1)
		go func() {
			entered := false
			err := host.withForeignVM(other, func() error { entered = true; return nil })
			done <- response{err, entered}
		}()
		select {
		case result := <-done:
			if result.err == nil || result.entered {
				t.Fatal("worker borrowed executing entry")
			}
		case <-time.After(time.Second):
			t.Fatal("worker authority rejection blocked")
		}
		if err := host.flight(func() error {
			if !host.ownsVMExecution() {
				t.Fatal("same owner reentry lost authority")
			}
			return nil
		}); err != nil {
			return err
		}
		if err := host.withForeignVM(other, func() error {
			if !other.ownsVMExecution() || !host.ownsVMExecution() {
				t.Fatal("nested transfer lost suspended caller authority")
			}
			return other.withForeignVM(host, func() error {
				if !host.ownsVMExecution() {
					t.Fatal("roundtrip lost caller owner")
				}
				return nil
			})
		}); err != nil {
			return err
		}
		if !host.ownsVMExecution() || other.ownsVMExecution() {
			t.Fatal("nested transfer did not restore caller")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if host.ownsVMExecution() || other.ownsVMExecution() {
		t.Fatal("authority escaped active entry")
	}
	t.Log("worker denied while executing=true; same-owner and A/B/A reentry restore authority")
}

func TestForeignContextCustomAdaptersBusyAndTeardown(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	registry := &TypertContextRegistry{}
	options := Options{Host: HostServices{Sessions: catalog, Services: map[string]any{"typertContexts": registry}}}
	original := installedForeignContextSource(t)
	owned := original[:strings.Index(original, "globalThis.__np=")]
	provider := newHandRuntime(t, commandCopyDocument, owned+`globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.releases=0;globalThis.identities=0;globalThis.resolves=0;
 ctx.typert.contexts.registerClient('custom',{tag:'receiver',identity:function(candidate){if(this.tag!=='receiver')throw Error('receiver lost');identities++;var session=ctx.sessions.sessionOf(candidate);return session?{token:session.sessionId.slice(7)}:undefined},resolve:function(wire){resolves++;if(wire.token==='absent')return undefined;if(wire.token==='throw')throw Error('original custom failure');var reference=ctx.sessions.retainAgentScope('mapped:'+wire.token);return typertOwnedValue(reference.binding.ctx,function(){releases++;reference.release()})}});
 ctx.typert.contexts.registerClient('unrepresentable',{identity:function(){return 'wrong'},resolve:function(){return typertOwnedValue({sessionId:'forged'},function(){releases++})}});
 ctx.typert.contexts.registerClient('nested',{identity:function(candidate){return ctx.typert.contexts.getClient('back').identity(candidate)},resolve:function(){}});
}}`, options)
	consumer := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;ctx.typert.contexts.registerClient('back',{identity:function(candidate){return ctx.typert.contexts.getClient('custom').identity(candidate)},resolve:function(){}})}}`, options)
	if len(provider.Problems()) != 0 || len(consumer.Problems()) != 0 {
		t.Fatalf("apply: %v %v", provider.Problems(), consumer.Problems())
	}
	owner := provider.logic.(*gojaHost)
	caller := consumer.logic.(*gojaHost)
	if !commandMenuJS(t, caller, `(function(){globalThis.custom=ctx.typert.contexts.getClient('custom');globalThis.first=custom.resolve({token:'a'});globalThis.second=custom.resolve({token:'a'});return first.value===second.value&&custom.identity(first.value).token==='a'&&ctx.sessions.sessionOf(first.value).getSnapshot().sessionId==='mapped:a'&&custom.resolve({token:'absent'})===undefined})()`).ToBoolean() {
		t.Fatal("custom adapter mapping receiver wire or native capability changed")
	}
	if catalog.retained != 2 || catalog.released != 0 {
		t.Fatalf("projection added or released a native retain: %d/%d", catalog.retained, catalog.released)
	}
	commandMenuJS(t, caller, `first[Symbol.dispose]();first[Symbol.dispose]()`)
	if catalog.released != 1 || !commandMenuJS(t, caller, `custom.identity(second.value).token==='a'`).ToBoolean() {
		t.Fatal("one owned release invalidated shared generation")
	}
	if !commandMenuJS(t, caller, `(function(){try{custom.resolve({token:'throw'});return false}catch(error){return String(error).includes('original custom failure')}})()`).ToBoolean() {
		t.Fatal("custom exception changed")
	}
	if !commandMenuJS(t, caller, `(function(){try{ctx.typert.contexts.getClient('unrepresentable').resolve('x');return false}catch(error){return String(error).includes('unrepresentable Context')}})()`).ToBoolean() {
		t.Fatal("JSON object accepted as Context")
	}
	if commandMenuJS(t, owner, "releases").ToInteger() != 2 {
		t.Fatal("unrepresentable owned payload was not released exactly once")
	}
	owner.mu.Lock()
	start := time.Now()
	value, err := func() (bool, error) {
		var result bool
		err := caller.flight(func() error {
			value, err := caller.vm.RunString(`(function(){try{custom.resolve({token:'busy'});return false}catch(error){return String(error).includes('owner busy')}})()`)
			if err == nil {
				result = value.ToBoolean()
			}
			return err
		})
		return result, err
	}()
	owner.mu.Unlock()
	if err != nil || !value || time.Since(start) > time.Second {
		t.Fatalf("busy target did not reject promptly: %v %v %v", value, err, time.Since(start))
	}
	if catalog.retained != 2 {
		t.Fatal("busy call entered provider adapter")
	}
	if !commandMenuJS(t, caller, `(function(){var ref=ctx.sessions.retainAgentScope('mapped:nested');try{return ctx.typert.contexts.getClient('nested').identity(ref.binding.ctx).token==='nested'}finally{ref.release()}})()`).ToBoolean() {
		t.Fatal("public A/B/A custom identity failed")
	}
	if err := consumer.Close(); err != nil {
		t.Fatal(err)
	}
	if catalog.retained != 3 || catalog.released != 3 {
		t.Fatalf("caller Close did not release original owners: %d/%d", catalog.retained, catalog.released)
	}
	if commandMenuJS(t, owner, "releases").ToInteger() != 3 {
		t.Fatal("caller Close duplicated original owned disposer")
	}
	if err := provider.Close(); err != nil {
		t.Fatal(err)
	}
	if len(registry.clients) != 0 {
		t.Fatal("unload left registrations")
	}
	t.Logf("custom object wire mapping; repeated generation; receiver/errors/undefined; busy rejected; A/B/A identity; owned rejection cleanup; caller Close leases %d/%d", catalog.retained, catalog.released)
}

func TestForeignContextBorrowedGenerationAndProviderUnload(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	registry := &TypertContextRegistry{}
	options := Options{Host: HostServices{Sessions: catalog, Services: map[string]any{"typertContexts": registry}}}
	provider := newHandRuntime(t, commandCopyDocument, installedForeignContextSource(t), options)
	consumer := newHandRuntime(t, commandCopyDocument, "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx}}", options)
	owner := provider.logic.(*gojaHost)
	caller := consumer.logic.(*gojaHost)
	commandMenuJS(t, owner, `globalThis.borrowed=ctx.sessions.retainAgentScope('reused');ctx.typert.contexts.registerClient('borrowed',{identity:function(candidate){return ctx.sessions.scopeOf(candidate)},resolve:function(){return borrowed.binding.ctx}})`)
	if !commandMenuJS(t, caller, `(function(){globalThis.borrowAdapter=ctx.typert.contexts.getClient('borrowed');globalThis.oldScope=borrowAdapter.resolve('ignored');return oldScope===borrowAdapter.resolve('ignored')&&!oldScope[Symbol.for('dsh.typert.owned-value')]&&borrowAdapter.identity(oldScope)==='reused'})()`).ToBoolean() {
		t.Fatal("borrowed context ownership or identity changed")
	}
	if catalog.retained != 1 || catalog.released != 0 {
		t.Fatalf("borrowed context added retains: %d/%d", catalog.retained, catalog.released)
	}
	commandMenuJS(t, owner, `borrowed.release();globalThis.borrowed=ctx.sessions.retainAgentScope('reused')`)
	if !commandMenuJS(t, caller, `(function(){globalThis.newScope=borrowAdapter.resolve('ignored');return oldScope!==newScope&&borrowAdapter.identity(oldScope)===undefined&&borrowAdapter.identity(newScope)==='reused'})()`).ToBoolean() {
		t.Fatal("released scope aliased replacement generation")
	}
	commandMenuJS(t, caller, `globalThis.agentAdapter=ctx.typert.contexts.getClient('agent');globalThis.pendingOwned=agentAdapter.resolve('provider-unload');globalThis.unloadScope=pendingOwned.value`)
	if catalog.retained != 3 || catalog.released != 1 {
		t.Fatalf("before unload leases: %d/%d", catalog.retained, catalog.released)
	}
	if err := provider.Close(); err != nil {
		t.Fatal(err)
	}
	if catalog.released != 3 {
		t.Fatalf("provider unload did not release native owners: %d/%d", catalog.retained, catalog.released)
	}
	if !commandMenuJS(t, caller, `ctx.typert.contexts.getClient('agent')===undefined&&ctx.typert.contexts.getClient('borrowed')===undefined&&agentAdapter.identity(unloadScope)===undefined&&borrowAdapter.identity(newScope)===undefined`).ToBoolean() {
		t.Fatal("provider unload left visible registration or live capability")
	}
	commandMenuJS(t, caller, `pendingOwned[Symbol.dispose]();pendingOwned[Symbol.dispose]()`)
	if catalog.released != 3 {
		t.Fatal("late owned dispose duplicated provider release")
	}
	if err := consumer.Close(); err != nil {
		t.Fatal(err)
	}
	if catalog.retained != 3 || catalog.released != 3 || len(registry.clients) != 0 {
		t.Fatalf("final teardown: leases %d/%d registrations %d", catalog.retained, catalog.released, len(registry.clients))
	}
	t.Log("borrowed context has no extra retain; same ID creates fresh generation; provider unload releases outstanding owned scopes; duplicate late dispose stays exact 3/3")
}

func TestForeignContextAuthorityAtEngineEntries(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	options := Options{Host: HostServices{Sessions: catalog, Services: map[string]any{"typertContexts": &TypertContextRegistry{}}}}
	provider := newHandRuntime(t, commandCopyDocument, installedForeignContextSource(t), options)
	consumer := newHandRuntime(t, commandCopyDocument, `globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.phases=[];globalThis.probe=function(phase){var adapter=ctx.typert.contexts.getClient('agent');var value=adapter.resolve('entry-'+phase);try{if(adapter.identity(value.value)!=='entry-'+phase)throw Error('identity');phases.push(phase);return true}finally{value[Symbol.dispose]()}};globalThis.cleanupProbe=function(){return probe('cleanup')};ctx.effect(function(){return function(){probe('close')}});probe('apply')},on:{probe:function(){return probe('call')}}}`, options)
	if len(consumer.Problems()) != 0 {
		t.Fatal(consumer.Problems())
	}
	host := consumer.logic.(*gojaHost)
	if value, err := host.Call("probe", Call{}); err != nil || value != true {
		t.Fatalf("Call owner authority: %v %v", value, err)
	}
	var pumpError error
	host.queueCompletion(func() { _, pumpError = host.vm.RunString("probe('pump')") })
	host.PumpHostCalls()
	if pumpError != nil {
		t.Fatal(pumpError)
	}
	if err := host.flight(func() error {
		host.cleanups["foreign-proof"], _ = goja.AssertFunction(host.vm.Get("cleanupProbe"))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := host.RunCleanup("foreign-proof"); err != nil {
		t.Fatal(err)
	}
	if commandMenuJS(t, host, "phases.join(',')").String() != "apply,call,pump,cleanup" {
		t.Fatal("engine entry phase missing")
	}
	if err := consumer.Close(); err != nil {
		t.Fatal(err)
	}
	if catalog.retained != 5 || catalog.released != 5 {
		t.Fatalf("Apply/Call/Pump/cleanup/Close did not run original owned operations exactly: %d/%d", catalog.retained, catalog.released)
	}
	if err := provider.Close(); err != nil {
		t.Fatal(err)
	}
	t.Log("real public owned adapter executes during Apply, Call, PumpHostCalls, RunCleanup, and Close effect; leases 5/5")
}

// This case records the bounded limitation: a contended owned disposer is
// deferred to its existing provider pump, while provider Close remains final.
func TestForeignContextContendedCleanupHasOwnerFallback(t *testing.T) {
	for _, closeBeforePump := range []bool{false, true} {
		name := "provider-pump"
		if closeBeforePump {
			name = "provider-close"
		}
		t.Run(name, func(t *testing.T) {
			catalog := &fakeSessionsCatalog{}
			registry := &TypertContextRegistry{}
			options := Options{Host: HostServices{Sessions: catalog, Services: map[string]any{"typertContexts": registry}}}
			provider := newHandRuntime(t, commandCopyDocument, installedForeignContextSource(t), options)
			consumer := newHandRuntime(t, commandCopyDocument, "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx}}", options)
			owner := provider.logic.(*gojaHost)
			caller := consumer.logic.(*gojaHost)
			commandMenuJS(t, caller, `globalThis.owned=ctx.typert.contexts.getClient('agent').resolve('contended')`)
			owner.mu.Lock()
			closeErr := consumer.Close()
			owner.mu.Unlock()
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			if catalog.retained != 1 || catalog.released != 0 {
				t.Fatalf("busy provider ran cleanup on caller lane: %d/%d", catalog.retained, catalog.released)
			}
			if closeBeforePump {
				if err := provider.Close(); err != nil {
					t.Fatal(err)
				}
			} else {
				owner.PumpHostCalls()
				if err := provider.Close(); err != nil {
					t.Fatal(err)
				}
			}
			if catalog.retained != 1 || catalog.released != 1 || len(registry.clients) != 0 {
				t.Fatalf("cleanup lost or duplicated: %d/%d registrations %d", catalog.retained, catalog.released, len(registry.clients))
			}
			t.Log("busy owner cleanup deferred explicitly; original lease released once on owner pump or provider Close, never caller/worker VM entry")
		})
	}
}
