package nativeplugin

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/dop251/goja"
)

const sessionsHarnessLogic = `globalThis.__np={apply:function(ctx){globalThis.sessions=ctx.sessions;}};`

func newSessionsFaceHarness(t *testing.T, catalog SessionsCatalog) (*Runtime, *gojaHost) {
	t.Helper()
	runtime, err := LoadDocument([]byte(sessionsFaceDocument), []byte(sessionsHarnessLogic), Options{Host: HostServices{Sessions: catalog}})
	if err != nil {
		t.Fatal(err)
	}
	if problems := runtime.Problems(); len(problems) > 0 {
		t.Fatalf("apply: %+v", problems)
	}
	host, ok := runtime.logic.(*gojaHost)
	if !ok {
		t.Fatal("not Goja")
	}
	t.Cleanup(func() { runtime.Close() })
	return runtime, host
}

func sessionJS(t *testing.T, host *gojaHost, script string) goja.Value {
	t.Helper()
	host.mu.Lock()
	defer host.mu.Unlock()
	value, err := host.vm.RunString(script)
	if err != nil {
		t.Fatalf("JS: %v\n%s", err, script)
	}
	return value
}

func pumpSessionsUntil(t *testing.T, host *gojaHost, predicate string) {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		host.PumpHostCalls()
		if sessionJS(t, host, predicate).ToBoolean() {
			return
		}
		select {
		case <-deadline.C:
			t.Fatalf("did not settle: %s", predicate)
		case <-ticker.C:
		}
	}
}

func waitSessionsQueued(t *testing.T, host *gojaHost) {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		host.completionMu.Lock()
		queued := len(host.hostCalls) > 0
		host.completionMu.Unlock()
		if queued {
			return
		}
		select {
		case <-deadline.C:
			t.Fatal("no UI completion queued")
		case <-ticker.C:
		}
	}
}

type sessionsTestValue struct {
	mu        sync.Mutex
	value     any
	next      int
	listeners map[int]func(any)
}

func newSessionsTestValue(value any) *sessionsTestValue {
	return &sessionsTestValue{value: value, listeners: map[int]func(any){}}
}
func (source *sessionsTestValue) Snapshot() any {
	source.mu.Lock()
	defer source.mu.Unlock()
	return source.value
}
func (source *sessionsTestValue) Subscribe(listener func(any)) func() {
	source.mu.Lock()
	source.next++
	id := source.next
	source.listeners[id] = listener
	source.mu.Unlock()
	return func() { source.mu.Lock(); delete(source.listeners, id); source.mu.Unlock() }
}
func (source *sessionsTestValue) set(value any) {
	source.mu.Lock()
	source.value = value
	listeners := make([]func(any), 0, len(source.listeners))
	for _, listener := range source.listeners {
		listeners = append(listeners, listener)
	}
	source.mu.Unlock()
	for _, listener := range listeners {
		listener(value)
	}
}
func (source *sessionsTestValue) empty() bool {
	source.mu.Lock()
	defer source.mu.Unlock()
	return len(source.listeners) == 0
}

type sessionsTestEvents struct{ value *sessionsTestValue }

func (events *sessionsTestEvents) Snapshot() map[string]any {
	return events.value.Snapshot().(map[string]any)
}
func (events *sessionsTestEvents) Subscribe(listener func(map[string]any)) func() {
	return events.value.Subscribe(func(value any) { listener(value.(map[string]any)) })
}

type sessionsTestCatalog struct {
	mu         sync.Mutex
	leases     []*sessionsTestLease
	snapshot   *sessionsTestValue
	events     *sessionsTestEvents
	projection *sessionsTestValue
	list       *sessionsTestValue
	retention  *sessionsTestValue
	operation  func(context.Context, string, []any) (any, error)
	search     func(context.Context, string) (map[string]any, error)
}

func newSessionsTestCatalog() *sessionsTestCatalog {
	return &sessionsTestCatalog{
		snapshot:   newSessionsTestValue(map[string]any{"sessionId": "s1", "title": "initial", "running": false}),
		events:     &sessionsTestEvents{newSessionsTestValue(map[string]any{"entries": []any{}, "revision": 0, "hasMore": true})},
		projection: newSessionsTestValue(nil),
		list:       newSessionsTestValue(map[string]any{"ids": []any{"s1"}, "byId": map[string]any{"s1": map[string]any{"id": "s1", "displayTitle": "initial"}}, "phase": "ready"}),
		retention:  newSessionsTestValue(map[string]any{"referenceCount": 0}),
	}
}
func (catalog *sessionsTestCatalog) List() []map[string]any { return []map[string]any{{"id": "s1"}} }
func (catalog *sessionsTestCatalog) ListSnapshot() map[string]any {
	return catalog.list.Snapshot().(map[string]any)
}
func (catalog *sessionsTestCatalog) Subscribe(listener func()) func() {
	return catalog.list.Subscribe(func(any) { listener() })
}
func (catalog *sessionsTestCatalog) Snapshot(string) (map[string]any, bool) {
	return catalog.snapshot.Snapshot().(map[string]any), true
}
func (catalog *sessionsTestCatalog) Open(string) error { return nil }
func (catalog *sessionsTestCatalog) Retain(id, source string, connection bool, facets []string) (SessionLease, error) {
	lease := &sessionsTestLease{id: id, catalog: catalog, ready: make(chan struct{}), released: make(chan struct{})}
	catalog.mu.Lock()
	catalog.leases = append(catalog.leases, lease)
	catalog.mu.Unlock()
	return lease, nil
}
func (catalog *sessionsTestCatalog) Create(cwd, preset string) (string, error) { return "created", nil }
func (catalog *sessionsTestCatalog) Fork(id string, seq int64) (string, error) { return "forked", nil }
func (catalog *sessionsTestCatalog) Search(query string) (map[string]any, error) {
	return catalog.SearchContext(context.Background(), query)
}
func (catalog *sessionsTestCatalog) SearchContext(ctx context.Context, query string) (map[string]any, error) {
	if catalog.search != nil {
		return catalog.search(ctx, query)
	}
	return map[string]any{"items": []any{map[string]any{"snippet": query}}, "hasMore": false}, nil
}
func (catalog *sessionsTestCatalog) RetainInfo(string) map[string]any {
	return catalog.retention.Snapshot().(map[string]any)
}
func (catalog *sessionsTestCatalog) SubscribeRetainInfo(_ string, listener func()) func() {
	return catalog.retention.Subscribe(func(any) { listener() })
}
func (catalog *sessionsTestCatalog) lease(index int) *sessionsTestLease {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	return catalog.leases[index]
}

type sessionsTestLease struct {
	id          string
	catalog     *sessionsTestCatalog
	ready       chan struct{}
	released    chan struct{}
	openOnce    sync.Once
	releaseOnce sync.Once
	err         error
}

func (lease *sessionsTestLease) SessionID() string      { return lease.id }
func (lease *sessionsTestLease) Ready() <-chan struct{} { return lease.ready }
func (lease *sessionsTestLease) Err() error             { return lease.err }
func (lease *sessionsTestLease) open(err error) {
	lease.openOnce.Do(func() { lease.err = err; close(lease.ready) })
}
func (lease *sessionsTestLease) Snapshot() map[string]any {
	return lease.catalog.snapshot.Snapshot().(map[string]any)
}
func (lease *sessionsTestLease) Subscribe(listener func(map[string]any)) func() {
	return lease.catalog.snapshot.Subscribe(func(value any) { listener(value.(map[string]any)) })
}
func (lease *sessionsTestLease) Events() SessionEventSource { return lease.catalog.events }
func (lease *sessionsTestLease) Projection(string) SessionValueSource {
	return lease.catalog.projection
}
func (lease *sessionsTestLease) Release() { lease.releaseOnce.Do(func() { close(lease.released) }) }
func (lease *sessionsTestLease) Call(ctx context.Context, method string, args []any) (any, error) {
	if lease.catalog.operation != nil {
		return lease.catalog.operation(ctx, method, args)
	}
	return nil, fmt.Errorf("unexpected method %s", method)
}
func (lease *sessionsTestLease) isReleased() bool {
	select {
	case <-lease.released:
		return true
	default:
		return false
	}
}

func TestSessionsReadyWaitsForLeaseAndUIPump(t *testing.T) {
	catalog := newSessionsTestCatalog()
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var ref=sessions.retain('s1',{source:'test'});var readyState='pending';var borrowed=ref.binding;
 ref.ready.then(binding=>{if(binding!==borrowed)throw Error('binding identity');readyState=binding.session.get().title;},error=>{readyState=String(error);});`)
	if value := sessionJS(t, host, "readyState").String(); value != "pending" {
		t.Fatal(value)
	}
	catalog.lease(0).open(nil)
	waitSessionsQueued(t, host)
	if value := sessionJS(t, host, "readyState").String(); value != "pending" {
		t.Fatalf("settled outside UI pump: %s", value)
	}
	pumpSessionsUntil(t, host, "readyState==='initial'")
}

func TestSessionsUsingAwaitsReadyAndCallbackSettlement(t *testing.T) {
	catalog := newSessionsTestCatalog()
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var trace=[];var finishUsing;var usingResult;
 sessions.using('s1',{source:'test'},function(ref){
  if(typeof ref.release!=='function'||ref.binding.session.sessionId!=='s1')throw Error('callback must receive reference');
  trace.push('callback');return new Promise(resolve=>{finishUsing=resolve;});
 }).then(value=>{usingResult=value;trace.push('settled');});`)
	sessionJS(t, host, `if(trace.length!==0)throw Error('callback ran before ready');`)
	lease := catalog.lease(0)
	lease.open(nil)
	pumpSessionsUntil(t, host, "trace.length===1")
	if lease.isReleased() {
		t.Fatal("released before callback Promise settled")
	}
	sessionJS(t, host, `finishUsing('done');`)
	pumpSessionsUntil(t, host, "usingResult==='done'")
	if !lease.isReleased() {
		t.Fatal("using failed to release its borrowed generation")
	}
	sessionJS(t, host, `if(sessions.binding('s1')!==undefined)throw Error('borrowed binding survived using');`)
}

func TestSessionsUsingReleasesOnOpeningAndCallbackFailures(t *testing.T) {
	for _, openingFails := range []bool{true, false} {
		t.Run(fmt.Sprint(openingFails), func(t *testing.T) {
			catalog := newSessionsTestCatalog()
			_, host := newSessionsFaceHarness(t, catalog)
			sessionJS(t, host, `var callbackRan=false;var failure;
  sessions.using('s1',{source:'test'},function(){callbackRan=true;throw Error('callback failed');}).catch(error=>{failure=String(error);});`)
			var err error
			if openingFails {
				err = errors.New("open failed")
			}
			catalog.lease(0).open(err)
			pumpSessionsUntil(t, host, "failure!==undefined")
			expected := "callback failed"
			if openingFails {
				expected = "open failed"
			}
			sessionJS(t, host, fmt.Sprintf("if(!failure.includes(%q)||callbackRan!==%t)throw Error(failure);", expected, !openingFails))
			if !catalog.lease(0).isReleased() {
				t.Fatal("failed using retained its lease")
			}
		})
	}
}

func TestSessionsReleasePreemptsQueuedReadinessAndRetiresGeneration(t *testing.T) {
	catalog := newSessionsTestCatalog()
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var ref=sessions.retain('s1',{source:'test'});var oldBinding=ref.binding;var state='pending';
 ref.ready.then(()=>{state='resolved';},error=>{state=String(error);});`)
	catalog.lease(0).open(nil)
	waitSessionsQueued(t, host)
	sessionJS(t, host, `ref.release();ref.release();
 var threw=false;try{ref.binding;}catch(error){threw=true;}
 if(!threw)throw Error('released reference binding was readable');
 if(sessions.scopeOf(oldBinding.ctx)!==undefined||sessions.sessionOf(oldBinding.ctx)!==undefined)throw Error('dead scope remained addressable');
 var next=sessions.retain('s1',{source:'next'});
 if(next.binding===oldBinding)throw Error('reused retired generation');
 try{oldBinding.session.get();throw Error('stale snapshot readable');}catch(error){if(error.message==='stale snapshot readable')throw error;}
 `)
	pumpSessionsUntil(t, host, "state!=='pending'")
	sessionJS(t, host, `if(!state.includes('released'))throw Error(state);`)
}

func TestSessionsSharedBindingSurvivesOnlyItsFinalReference(t *testing.T) {
	catalog := newSessionsTestCatalog()
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var first=sessions.retain('s1',{source:'first'}),second=sessions.retain('s1',{source:'second'});
 var binding=first.binding;if(binding!==second.binding)throw Error('unshared binding');
 first.release();if(second.binding.session.get().title!=='initial')throw Error('other reference was cancelled');
 second.release();if(sessions.binding('s1')!==undefined)throw Error('generation did not retire');`)
}

func TestSessionsSubscriptionsObserveBackgroundChangesOnUIPump(t *testing.T) {
	catalog := newSessionsTestCatalog()
	runtime, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var ref=sessions.retain('s1',{source:'test'}),binding=ref.binding,seen=[];
 var projection=binding.session.projections.faceOf('plan');
 if(projection!==binding.session.projections.faceOf('plan')||projection.get()!==undefined)throw Error('projection face');
 binding.session.subscribe(snapshot=>seen.push('session:'+snapshot.title));
 binding.eventSource.subscribe(window=>seen.push('events:'+window.revision));
 projection.subscribe(value=>seen.push('projection:'+value.status));
 sessions.list.subscribe(list=>seen.push('list:'+list.phase));
 sessions.retainInfo('s1').subscribe(info=>seen.push('retention:'+info.referenceCount));`)
	emitted := make(chan struct{})
	go func() {
		catalog.snapshot.set(map[string]any{"sessionId": "s1", "title": "live"})
		catalog.events.value.set(map[string]any{"entries": []any{map[string]any{"seq": 8}}, "revision": 1, "hasMore": false})
		catalog.projection.set(map[string]any{"status": "working"})
		catalog.list.set(map[string]any{"phase": "refreshing"})
		catalog.retention.set(map[string]any{"referenceCount": 2})
		close(emitted)
	}()
	<-emitted
	sessionJS(t, host, `if(seen.length!==0)throw Error('background goroutine entered Goja');`)
	host.PumpHostCalls()
	sessionJS(t, host, `if(seen.join('|')!=='session:live|events:1|projection:working|list:refreshing|retention:2')throw Error(seen.join('|'));
 if(binding.session.get().title!=='live'||projection.get().status!=='working')throw Error('snapshot was fake');`)
	// Notifications already queued for an old generation must not reach its VM callback.
	catalog.snapshot.set(map[string]any{"title": "late"})
	sessionJS(t, host, "ref.release();")
	host.PumpHostCalls()
	sessionJS(t, host, `if(seen.length!==5)throw Error('stale queued notification');`)
	if !catalog.snapshot.empty() || !catalog.events.value.empty() || !catalog.projection.empty() {
		t.Fatal("generation subscribers survived final release")
	}
	runtime.Close()
	if !catalog.list.empty() || !catalog.retention.empty() {
		t.Fatal("catalog subscribers survived close")
	}
}

func TestSessionsActionsKeepLocalResultsAndForwardAsyncResults(t *testing.T) {
	catalog := newSessionsTestCatalog()
	retired := make(chan func(any), 1)
	catalog.operation = func(ctx context.Context, method string, args []any) (any, error) {
		switch method {
		case "beginSubmission":
			input := args[0].(map[string]any)
			retired <- input["onRetire"].(func(any))
			return map[string]any{"requestId": "request-1", "abandon": func() { catalog.snapshot.set(map[string]any{"title": "abandoned"}) }}, nil
		case "consumeOlder":
			return true, nil
		case "readAttachment":
			return map[string]any{"ok": true, "value": map[string]any{"attachment": args[0], "data": []byte{0, 128, 255}}}, nil
		case "loadOlder", "loadThrough":
			catalog.events.value.set(map[string]any{"entries": []any{map[string]any{"seq": 1}}, "revision": 1})
			return nil, nil
		default:
			return map[string]any{"ok": true, "value": map[string]any{"method": method, "args": args}}, nil
		}
	}
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var ref=sessions.retain('s1',{source:'test'}),session=ref.binding.session;var retirement;
 var submission=session.beginSubmission({content:[{type:'text',text:'hi'}],onRetire:value=>{retirement=value.reason;}});
 if(submission.requestId!=='request-1'||typeof submission.abandon!=='function')throw Error('not synchronous submission handle');
 if(session.consumeOlder()!==true)throw Error('consumeOlder must return boolean synchronously');
 var actionsDone=false;
 Promise.all([
 session.prompt([{type:'text',text:'hi'}],'queue',undefined,submission.requestId),
 session.readAttachment({id:'image'}),session.updateQueue('item',{type:'remove'}),session.cancel(),session.rename('new title'),
 session.loadOlder({deferConsumption:true}),session.loadThrough(1),session.command('/help')
 ]).then(results=>{
  if(results[0].value.args[3]!=='request-1')throw Error('request identity');
  if(!(results[1].value.data instanceof Uint8Array)||results[1].value.data.join(',')!=='0,128,255')throw Error('attachment bytes');
  if(results[2].value.method!=='updateQueue'||results[3].value.method!=='cancel'||results[4].value.args[0]!=='new title'||results[7].value.args[0]!=='/help')throw Error('forwarding');
  actionsDone=true;
 });`)
	callback := <-retired
	emitted := make(chan struct{})
	go func() { callback(map[string]any{"reason": "observed"}); close(emitted) }()
	<-emitted
	sessionJS(t, host, `if(retirement!==undefined)throw Error('submission callback ran off UI');`)
	pumpSessionsUntil(t, host, "actionsDone && retirement==='observed'")
	sessionJS(t, host, `submission.abandon();if(session.get().title!=='abandoned')throw Error('abandon not wired');`)
}

func TestSessionsSearchCancellationIsRequestLocal(t *testing.T) {
	catalog := newSessionsTestCatalog()
	started := make(chan string, 2)
	cancelled := make(chan string, 2)
	finish := make(chan struct{})
	catalog.search = func(ctx context.Context, query string) (map[string]any, error) {
		started <- query
		select {
		case <-ctx.Done():
			cancelled <- query
			return nil, ctx.Err()
		case <-finish:
			return map[string]any{"items": []any{query}}, nil
		}
	}
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var a=new AbortController(),b=new AbortController(),firstResult,secondResult;
 sessions.search('first',{signal:a.signal}).then(()=>{firstResult='wrong';},error=>{firstResult=error;});
 sessions.search('second',{signal:b.signal}).then(value=>{secondResult=value.items[0];});`)
	<-started
	<-started
	sessionJS(t, host, `a.abort('superseded');`)
	select {
	case query := <-cancelled:
		if query != "first" {
			t.Fatal(query)
		}
	case <-time.After(time.Second):
		t.Fatal("search transport not cancelled")
	}
	pumpSessionsUntil(t, host, "firstResult==='superseded'")
	sessionJS(t, host, `if(secondResult!==undefined)throw Error('cancelled another search');`)
	close(finish)
	pumpSessionsUntil(t, host, "secondResult==='second'")
	sessionJS(t, host, `if(a.signal._listeners.length||b.signal._listeners.length)throw Error('search signal listener leaked');`)
}

func TestSessionsRetainAbortAndCloseReleaseOwnedResources(t *testing.T) {
	catalog := newSessionsTestCatalog()
	runtime, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var controller=new AbortController(),status='pending';
 var ref=sessions.retain('s1',{source:'test',signal:controller.signal});
 ref.binding.session.subscribe(()=>{throw Error('disposed listener');});
 ref.ready.then(()=>status='wrong',error=>status=error);
 controller.abort('gone');`)
	pumpSessionsUntil(t, host, "status==='gone'")
	if !catalog.lease(0).isReleased() || !catalog.snapshot.empty() {
		t.Fatal("aborted retain kept lease or subscription")
	}
	sessionJS(t, host, `var nextController=new AbortController();var next=sessions.retain('s1',{source:'next',signal:nextController.signal});
 next.binding.session.subscribe(()=>{});sessions.list.subscribe(()=>{});`)
	runtime.Close()
	if !catalog.lease(1).isReleased() || !catalog.snapshot.empty() || !catalog.list.empty() {
		t.Fatal("close retained resources")
	}
	// Publishing after close is harmless, including a producer racing disposal.
	catalog.snapshot.set(map[string]any{"title": "after close"})
	host.PumpHostCalls()
}

func TestSessionsReloadEndsOldGenerationAndRejectsLateWork(t *testing.T) {
	catalog := newSessionsTestCatalog()
	runtime, oldHost := newSessionsFaceHarness(t, catalog)
	sessionJS(t, oldHost, `var ref=sessions.retain('s1',{source:'test'});ref.binding.session.subscribe(()=>{throw Error('old callback');});`)
	oldLease := catalog.lease(0)
	if err := runtime.reload(runtime.ir, []byte(sessionsHarnessLogic), nil); err != nil {
		t.Fatal(err)
	}
	if !oldLease.isReleased() || !catalog.snapshot.empty() {
		t.Fatal("reload retained old lease or listener")
	}
	oldLease.open(nil)
	catalog.snapshot.set(map[string]any{"sessionId": "s1", "title": "replacement"})
	newHost := runtime.logic.(*gojaHost)
	sessionJS(t, newHost, `var fresh=sessions.retain('s1',{source:'fresh'});var readyTitle;fresh.ready.then(binding=>readyTitle=binding.session.get().title);`)
	catalog.lease(1).open(nil)
	pumpSessionsUntil(t, newHost, "readyTitle==='replacement'")
	oldHost.completionMu.Lock()
	queued := len(oldHost.hostCalls)
	oldHost.completionMu.Unlock()
	if queued != 0 {
		t.Fatal("closed VM accepted late completion")
	}
}

func TestSessionsSearchAbortWinsQueuedSuccessAndPreservesNull(t *testing.T) {
	catalog := newSessionsTestCatalog()
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var controller=new AbortController(),result='pending';
 sessions.search('ready',controller.signal).then(()=>{result='success';},error=>{result=error;});`)
	waitSessionsQueued(t, host)
	sessionJS(t, host, `controller.abort(null);if(result!=='pending')throw Error('settled outside queue');`)
	pumpSessionsUntil(t, host, "result===null")
}

func TestSessionsPromptAbortIsLocalAndCloseCancelsRemainingWork(t *testing.T) {
	catalog := newSessionsTestCatalog()
	started := make(chan string, 3)
	cancelled := make(chan string, 3)
	catalog.operation = func(ctx context.Context, method string, args []any) (any, error) {
		id := args[3].(string)
		started <- id
		<-ctx.Done()
		cancelled <- id
		return nil, ctx.Err()
	}
	catalog.search = func(ctx context.Context, query string) (map[string]any, error) {
		started <- query
		<-ctx.Done()
		cancelled <- query
		return nil, ctx.Err()
	}
	runtime, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var ref=sessions.retain('s1',{source:'test'}),controller=new AbortController(),first='pending',second='pending';
 ref.binding.session.prompt([],'queue',controller.signal,'first').then(()=>first='bad',error=>first=error);
 ref.binding.session.prompt([],'queue',undefined,'second').then(()=>second='bad',error=>second='ended');
 sessions.search('search').catch(()=>{});`)
	for range 3 {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("operation did not start")
		}
	}
	sessionJS(t, host, `controller.abort('superseded');`)
	select {
	case id := <-cancelled:
		if id != "first" {
			t.Fatal(id)
		}
	case <-time.After(time.Second):
		t.Fatal("prompt signal was ignored")
	}
	pumpSessionsUntil(t, host, "first==='superseded'")
	sessionJS(t, host, `if(second!=='pending')throw Error('unrelated prompt cancelled');`)
	runtime.Close()
	remaining := map[string]bool{}
	for range 2 {
		select {
		case id := <-cancelled:
			remaining[id] = true
		case <-time.After(time.Second):
			t.Fatal("close did not cancel remaining work")
		}
	}
	if !remaining["second"] || !remaining["search"] {
		t.Fatalf("cancelled work: %v", remaining)
	}
}

func TestSessionsPreAbortedRetainDoesNotCreateGeneration(t *testing.T) {
	catalog := newSessionsTestCatalog()
	_, host := newSessionsFaceHarness(t, catalog)
	sessionJS(t, host, `var controller=new AbortController();controller.abort('already cancelled');var reason;
 try{sessions.retain('s1',{source:'test',signal:controller.signal});}catch(error){reason=error;}
 if(reason!=='already cancelled'||sessions.binding('s1')!==undefined)throw Error('pre-aborted retain created scope');`)
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	if len(catalog.leases) != 0 {
		t.Fatal("pre-aborted retain reached catalog")
	}
}
