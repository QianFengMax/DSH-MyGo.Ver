package nativeplugin

import (
	"errors"
	"testing"
)

// Each acquired lease owns its mirror cells, as the shell adapter does. Releasing
// one closes its observers without ending other leases of the same generation.
type sessionsOwnedSourcesCatalog struct {
	*sessionsTestCatalog
	owned []*sessionsOwnedSourcesLease
}
type sessionsOwnedSourcesLease struct {
	*sessionsTestLease
	snapshot   *sessionsTestValue
	events     *sessionsTestEvents
	projection *sessionsTestValue
	stops      []func()
}

func (catalog *sessionsOwnedSourcesCatalog) Retain(id, source string, connection bool, facets []string) (SessionLease, error) {
	acquired, err := catalog.sessionsTestCatalog.Retain(id, source, connection, facets)
	if err != nil {
		return nil, err
	}
	lease := &sessionsOwnedSourcesLease{sessionsTestLease: acquired.(*sessionsTestLease), snapshot: newSessionsTestValue(map[string]any{"sessionId": id, "title": "initial"}), events: &sessionsTestEvents{newSessionsTestValue(map[string]any{"entries": []any{}, "revision": 0})}, projection: newSessionsTestValue(nil)}
	catalog.owned = append(catalog.owned, lease)
	return lease, nil
}
func (lease *sessionsOwnedSourcesLease) Snapshot() map[string]any {
	return lease.snapshot.Snapshot().(map[string]any)
}
func (lease *sessionsOwnedSourcesLease) Subscribe(listener func(map[string]any)) func() {
	stop := lease.snapshot.Subscribe(func(value any) { listener(value.(map[string]any)) })
	lease.stops = append(lease.stops, stop)
	return stop
}
func (lease *sessionsOwnedSourcesLease) Events() SessionEventSource { return lease.events }
func (lease *sessionsOwnedSourcesLease) Projection(string) SessionValueSource {
	return lease.projection
}
func (lease *sessionsOwnedSourcesLease) Release() {
	lease.sessionsTestLease.Release()
	for _, stop := range lease.stops {
		stop()
	}
	lease.stops = nil
	// Mirrors withdraw their listeners when their lease is released.
	for _, source := range []*sessionsTestValue{lease.events.value, lease.projection} {
		source.mu.Lock()
		source.listeners = map[int]func(any){}
		source.mu.Unlock()
	}
}

func TestSessionsSharedBindingRebindsPerLeaseSourcesAfterRelease(t *testing.T) {
	catalog := &sessionsOwnedSourcesCatalog{sessionsTestCatalog: newSessionsTestCatalog()}
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var first=sessions.retain('s1',{source:'first'}),second=sessions.retain('s1',{source:'second'});
 var binding=first.binding,projection=binding.session.projections.faceOf('plan'),states=[],events=[],plans=[];
 binding.session.subscribe(value=>states.push(value.title));
 binding.eventSource.subscribe(value=>events.push(value.revision));
 projection.subscribe(value=>plans.push(value===null?'absent':value.status));
 if(binding!==second.binding)throw Error('binding not shared');`)
	first, second := catalog.owned[0], catalog.owned[1]
	first.snapshot.set(map[string]any{"title": "old"})
	first.events.value.set(map[string]any{"revision": 1})
	first.projection.set(map[string]any{"status": "old"})
	host.PumpHostCalls()
	second.snapshot.set(map[string]any{"title": "survivor"})
	second.events.value.set(map[string]any{"revision": 2})
	second.projection.set(map[string]any{"status": "survivor"})
	// A value from the old source is already queued when the owner releases it.
	first.events.value.set(map[string]any{"revision": 99})
	sessionJS(t, host, `first.release();
 if(second.binding!==binding||projection!==binding.session.projections.faceOf('plan'))throw Error('identity changed');
 if(binding.session.get().title!=='survivor'||binding.eventSource.get().revision!==2||projection.get().status!=='survivor')throw Error('snapshot used released source');
 if(states.length!==1||events.length!==1||plans.length!==1)throw Error('rebind callback ran outside pump');`)
	host.PumpHostCalls()
	sessionJS(t, host, `if(states.join(',')!=='old,survivor'||events.join(',')!=='1,2'||plans.join(',')!=='old,survivor')throw Error(JSON.stringify([states,events,plans]));`)
	if !first.snapshot.empty() || !first.events.value.empty() || !first.projection.empty() {
		t.Fatal("old lease sources still observed")
	}
	second.snapshot.set(map[string]any{"title": "live"})
	second.events.value.set(map[string]any{"revision": 3})
	second.projection.set(map[string]any{"status": "live"})
	host.PumpHostCalls()
	sessionJS(t, host, `if(states.join(',')!=='old,survivor,live'||events.join(',')!=='1,2,3'||plans.join(',')!=='old,survivor,live')throw Error('surviving ref stopped updating');second.release();`)
	if !second.snapshot.empty() || !second.events.value.empty() || !second.projection.empty() {
		t.Fatal("last release kept rebound subscriptions")
	}
}

func TestSessionsSharedBindingSelectsSuccessfulLeaseAfterOpeningFailure(t *testing.T) {
	catalog := &sessionsOwnedSourcesCatalog{sessionsTestCatalog: newSessionsTestCatalog()}
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var first=sessions.retain('s1',{source:'failed'});var binding=first.binding,projection=binding.session.projections.faceOf('plan');var observed=[],firstError,secondReady=false;
 binding.eventSource.subscribe(value=>observed.push(value.revision));
 first.ready.catch(error=>firstError=String(error));
 var second=sessions.retain('s1',{source:'retry'});second.ready.then(value=>{if(value!==binding)throw Error('replaced shared binding');secondReady=true;});`)
	first, second := catalog.owned[0], catalog.owned[1]
	first.open(errors.New("first opening failed"))
	pumpSessionsUntil(t, host, "firstError!==undefined")
	second.snapshot.set(map[string]any{"title": "retry ready"})
	second.events.value.set(map[string]any{"revision": 4})
	second.projection.set(map[string]any{"status": "retry ready"})
	second.open(nil)
	pumpSessionsUntil(t, host, "secondReady")
	sessionJS(t, host, `if(binding.eventSource.get().revision!==4||projection.get().status!=='retry ready'||observed.join(',')!=='4')throw Error('successful lease did not become source');`)
	second.events.value.set(map[string]any{"revision": 5})
	host.PumpHostCalls()
	sessionJS(t, host, `if(observed.join(',')!=='4,5')throw Error('retry source stopped updating');`)
}
