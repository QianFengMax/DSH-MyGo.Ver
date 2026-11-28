package nativeplugin

import (
	"testing"
	"time"
)

func TestTypertSharedProjectionRunsOnlyOnOwnerPump(t *testing.T) {
	catalog := &fakeSessionsCatalog{}
	shared := HostServices{Sessions: catalog, Services: map[string]any{"typertContexts": &TypertContextRegistry{}}}
	controller := newHandRuntime(t, commandCopyDocument, typertOwnedValueTestJS+"globalThis.calls=0;globalThis.__np={apply:function(ctx){globalThis.ctx=ctx;ctx.typert.contexts.registerClient('agent',{identity:function(candidate){calls++;return ctx.sessions.sessionOf(candidate)?.sessionId},resolve:function(id){var ref=ctx.sessions.retainAgentScope(id);return typertOwnedValue(ref.binding.ctx,function(){ref.release()})}})}}", Options{Host: shared})
	if p := controller.Problems(); len(p) != 0 {
		t.Fatal(p)
	}
	consumer := newHandRuntime(t, commandCopyDocument, "globalThis.__np={apply:function(ctx){globalThis.ctx=ctx}}", Options{Host: shared})
	if p := consumer.Problems(); len(p) != 0 {
		t.Fatal(p)
	}
	owner := controller.logic.(*gojaHost)
	caller := consumer.logic.(*gojaHost)
	commandMenuJS(t, caller, "globalThis.reference=ctx.sessions.retainAgentScope('cross-plugin')")
	caller.mu.Lock()
	scope := caller.sessions.generations["cross-plugin"].scope
	work, err := consumer.contextIdentityWork(caller.vm, scope, "agent")
	caller.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	type reply struct {
		value any
		err   error
	}
	done := make(chan reply, 1)
	go func() { value, err := work(); done <- reply{value, err} }()
	waitSessionsQueued(t, owner)
	if commandMenuJS(t, owner, "calls").ToInteger() != 0 {
		t.Fatal("worker entered adapter before owner pump")
	}
	select {
	case <-done:
		t.Fatal("projection settled before owner pump")
	default:
	}
	owner.PumpHostCalls()
	select {
	case result := <-done:
		if result.err != nil || result.value != "cross-plugin" {
			t.Fatalf("shared identity result: %#v %v", result.value, result.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("owner pump did not settle projection")
	}
	commandMenuJS(t, caller, "reference.release()")
	if catalog.retained != catalog.released {
		t.Fatalf("native projections leaked: retained=%d released=%d", catalog.retained, catalog.released)
	}
	commandMenuJS(t, caller, "globalThis.reference=ctx.sessions.retainAgentScope('cross-plugin')")
	caller.mu.Lock()
	work, err = consumer.contextIdentityWork(caller.vm, caller.sessions.generations["cross-plugin"].scope, "agent")
	caller.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	commandMenuJS(t, caller, "reference.release()")
	go func() { value, err := work(); done <- reply{value, err} }()
	select {
	case result := <-done:
		if result.err == nil {
			t.Fatal("released originating scope projected identity")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("scope release stranded worker")
	}
	owner.PumpHostCalls()
	if commandMenuJS(t, owner, "calls").ToInteger() != 1 {
		t.Fatal("adapter ran after caller scope released")
	}
	commandMenuJS(t, caller, "globalThis.reference=ctx.sessions.retainAgentScope('cross-plugin')")
	caller.mu.Lock()
	work, err = consumer.contextIdentityWork(caller.vm, caller.sessions.generations["cross-plugin"].scope, "agent")
	caller.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	go func() { value, err := work(); done <- reply{value, err} }()
	waitSessionsQueued(t, owner)
	if err = owner.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-done:
		if result.err == nil {
			t.Fatal("provider Close did not cancel queued projection")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("provider Close stranded projection worker")
	}
	if !commandMenuJS(t, caller, "ctx.typert.contexts.getClient('agent')===undefined").ToBoolean() {
		t.Fatal("controller unload left shared registration")
	}
	commandMenuJS(t, caller, "reference.release()")
	if catalog.retained != catalog.released {
		t.Fatalf("Close leaked references: %d/%d", catalog.retained, catalog.released)
	}
}
