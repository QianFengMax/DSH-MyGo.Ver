package nativeplugin

import (
	"testing"
	"time"
)

func TestInstalledSDKRemoteStreamContextOwnerQueue(t *testing.T) {
	fixture := newInstalledRemoteFixture(t)
	catalog := &fakeSessionsCatalog{}
	shared := fixture.host
	shared.Sessions = catalog
	shared.Services = map[string]any{"typertContexts": &TypertContextRegistry{}}
	controller := newHandRuntime(t, commandCopyDocument, typertOwnedValueTestJS+
		"globalThis.identityCalls=0;globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;globalThis.adapter={identity:function(scope){identityCalls++;return ctx.sessions.sessionOf(scope)?.sessionId},resolve:function(id){var reference=ctx.sessions.retainAgentScope(id);return typertOwnedValue(reference.binding.ctx,function(){reference.release()})}};globalThis.stop=ctx.typert.contexts.registerClient('agent',adapter)}}", Options{Host: shared})
	t.Cleanup(func() { _ = controller.Close() })
	consumer := newHandRuntime(t, commandCopyDocument, "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx}}", Options{Host: shared})
	t.Cleanup(func() { _ = consumer.Close() })
	owner, caller := controller.logic.(*gojaHost), consumer.logic.(*gojaHost)
	if len(controller.Problems())+len(consumer.Problems()) != 0 {
		t.Fatalf("provider %v consumer %v", controller.Problems(), consumer.Problems())
	}

	// A supplied abort cancels a queued projection without pumping the provider.
	commandMenuJS(t, caller, "globalThis.reference=ctx.sessions.retainAgentScope('native-remote-stream-scope');globalThis.abort=new AbortController();globalThis.stream=reference.binding.ctx.remote.streamFixture.contextSequence({key:'queued-abort',block:true},abort.signal);globalThis.iterator=stream[Symbol.asyncIterator]();globalThis.settled=false;iterator.next().then(function(value){globalThis.item=value;settled=true},function(error){globalThis.failure=error;settled=true})")
	waitSessionsQueued(t, owner)
	if commandMenuJS(t, owner, "identityCalls").ToInteger() != 0 {
		t.Fatal("projection executed before provider owner pump")
	}
	commandMenuJS(t, caller, "abort.abort()")
	remotePumpUntil(t, caller, "settled")
	if !commandMenuJS(t, caller, "failure===abort.signal.reason&&failure.name==='AbortError'").ToBoolean() {
		t.Fatal("queued projection abort failed")
	}
	if commandMenuJS(t, owner, "identityCalls").ToInteger() != 0 {
		t.Fatal("abort required provider execution")
	}
	owner.PumpHostCalls()
	if commandMenuJS(t, owner, "identityCalls").ToInteger() != 0 {
		t.Fatal("cancelled projection callback executed later")
	}
	if fixture.stats(t, "queued-abort")["opened"] != float64(0) {
		t.Fatal("cancelled projection reached Host service")
	}
	commandMenuJS(t, caller, "reference.release()")

	// Withdrawal invalidates an already open generation, not only future lookups.
	commandMenuJS(t, caller, "globalThis.reference=ctx.sessions.retainAgentScope('native-remote-stream-scope');globalThis.stream=reference.binding.ctx.remote.streamFixture.contextSequence({key:'provider-withdraw',block:true});globalThis.iterator=stream[Symbol.asyncIterator]();globalThis.settled=false;iterator.next().then(function(value){globalThis.item=value;settled=true},function(error){globalThis.failure=error;settled=true})")
	waitSessionsQueued(t, owner)
	if commandMenuJS(t, owner, "identityCalls").ToInteger() != 0 {
		t.Fatal("worker ran provider projection")
	}
	owner.PumpHostCalls()
	deadline := time.Now().Add(5 * time.Second)
	for fixture.stats(t, "provider-withdraw")["pulls"] != float64(1) && time.Now().Before(deadline) {
		caller.PumpHostCalls()
		time.Sleep(time.Millisecond)
	}
	fixture.waitStat(t, "provider-withdraw", "pulls", 1)
	if fixture.stats(t, "provider-withdraw")["scope"] != "native-remote-stream-scope" {
		t.Fatal("real Host Context identity was not forwarded")
	}
	commandMenuJS(t, owner, "stop()")
	fixture.waitStat(t, "provider-withdraw", "aborted", 1)
	remotePumpUntil(t, caller, "settled")
	if !commandMenuJS(t, caller, "failure.code==='gateway/cancelled'").ToBoolean() {
		t.Fatal("provider withdrawal did not terminate live stream")
	}
	commandMenuJS(t, caller, "reference.release()")

	commandMenuJS(t, owner, "globalThis.stop=ctx.typert.contexts.registerClient('agent',adapter)")
	commandMenuJS(t, caller, "globalThis.reference=ctx.sessions.retainAgentScope('native-remote-stream-scope');globalThis.stream=reference.binding.ctx.remote.streamFixture.contextSequence({key:'provider-close',block:true});globalThis.iterator=stream[Symbol.asyncIterator]();globalThis.settled=false;iterator.next().then(function(value){globalThis.item=value;settled=true},function(error){globalThis.failure=error;settled=true})")
	waitSessionsQueued(t, owner)
	owner.PumpHostCalls()
	deadline = time.Now().Add(5 * time.Second)
	for fixture.stats(t, "provider-close")["pulls"] != float64(1) && time.Now().Before(deadline) {
		caller.PumpHostCalls()
		time.Sleep(time.Millisecond)
	}
	fixture.waitStat(t, "provider-close", "pulls", 1)
	if err := controller.Close(); err != nil {
		t.Fatal(err)
	}
	fixture.waitStat(t, "provider-close", "aborted", 1)
	remotePumpUntil(t, caller, "settled")
	if !commandMenuJS(t, caller, "failure.code==='gateway/cancelled'").ToBoolean() {
		t.Fatal("provider unload did not terminate stream")
	}
	commandMenuJS(t, caller, "reference.release()")
	if catalog.retained != catalog.released {
		t.Fatalf("Context generation retention leaked %d/%d", catalog.retained, catalog.released)
	}
	t.Log("real Host Context forwarding; no provider execution before owner pump; queued supplied abort; registration withdrawal; provider unload; retention balanced")
}
