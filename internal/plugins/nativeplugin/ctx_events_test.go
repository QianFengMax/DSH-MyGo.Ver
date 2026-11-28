package nativeplugin

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dop251/goja"
)

type eventBridgeSnapshot struct {
	value string
}

func (s *eventBridgeSnapshot) BindNativeService(binding *ServiceBinding) any {
	face := binding.VM().NewObject()
	_ = face.Set("value", s.value)
	return face
}

func eventBridgeProgram(body string) string {
	return "globalThis.__np={apply:function(ctx){" + body + "}};"
}

func pumpEventBridgeUntil(t *testing.T, host *gojaHost, predicate string) {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		host.PumpHostCalls()
		if commandMenuJS(t, host, predicate).ToBoolean() {
			return
		}
		select {
		case <-deadline.C:
			t.Fatalf("event bridge did not settle: %s", predicate)
		case <-ticker.C:
		}
	}
}

func TestEventEmitPreservesOrderedNativeServiceIdentityAndDisposal(t *testing.T) {
	hub := NewEventPublisher()
	first := &eventBridgeSnapshot{value: "first"}
	second := &eventBridgeSnapshot{value: "second"}
	logic := eventBridgeProgram(`
		globalThis.first=ctx.get('firstSnapshot');
		globalThis.second=ctx.get('secondSnapshot');
		globalThis.seen=[];
		globalThis.off=ctx.on('account-ui/change',function(state,reset){seen.push({state:state,reset:reset})});
	`)
	runtime := newHandRuntime(t, commandCopyDocument, logic, Options{
		Host:     HostServices{Events: hub},
		Services: map[string]any{"firstSnapshot": first, "secondSnapshot": second},
	})
	host := runtime.logic.(*gojaHost)
	hub.Emit("account-ui/change", first, true)
	hub.Emit("account-ui/change", second, false)
	pumpEventBridgeUntil(t, host, "seen.length===2")
	if got := commandMenuJS(t, host, `seen[0].state===first&&seen[0].state.value==='first'&&seen[0].reset===true&&seen[1].state===second&&seen[1].state.value==='second'&&seen[1].reset===false`); !got.ToBoolean() {
		t.Fatalf("event payload identity/order mismatch: %s", commandMenuJS(t, host, `JSON.stringify(seen.map(function(row){return {value:row.state.value,reset:row.reset}}))`).String())
	}
	commandMenuJS(t, host, `off();off()`)
	if err := hub.Publish(context.Background(), "account-ui/change", first, true); err != nil {
		t.Fatal(err)
	}
	if got := commandMenuJS(t, host, `seen.length===2`); !got.ToBoolean() {
		t.Fatal("disposed listener received another event")
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := newHandRuntime(t, commandCopyDocument, eventBridgeProgram(`globalThis.count=0;ctx.on('account-ui/change',function(){count++});`), Options{Host: HostServices{Events: hub}})
	freshHost := fresh.logic.(*gojaHost)
	hub.Emit("account-ui/change", map[string]any{"value": "new"}, true)
	pumpEventBridgeUntil(t, freshHost, "count===1")
}

func TestEventParallelAwaitsAllAndPropagatesRejection(t *testing.T) {
	hub := NewEventPublisher()
	logic := eventBridgeProgram(`
		globalThis.state={starts:0,done:false,error:''};
		ctx.on('account-ui/refresh',function(){state.starts++;return new Promise(function(resolve){globalThis.releaseRefresh=resolve})});
		ctx.on('account-ui/refresh',function(){state.starts++;return Promise.resolve()});
		globalThis.refresh=ctx.parallel('account-ui/refresh').then(function(){state.done=true},function(error){state.error=String(error)});
		ctx.on('account-ui/reject',function(){return Promise.reject(new Error('listener rejected'))});
		globalThis.rejection=ctx.parallel('account-ui/reject').then(function(){state.rejectDone=true},function(error){state.rejectError=String(error)});
	`)
	runtime := newHandRuntime(t, commandCopyDocument, logic, Options{Host: HostServices{Events: hub}})
	host := runtime.logic.(*gojaHost)
	pumpEventBridgeUntil(t, host, "state.starts===2&&String(state.rejectError||'').indexOf('listener rejected')>=0")
	if got := commandMenuJS(t, host, `!state.done&&state.starts===2`); !got.ToBoolean() {
		t.Fatalf("parallel resolved before all listeners: %s", commandMenuJS(t, host, `JSON.stringify(state)`).String())
	}
	commandMenuJS(t, host, `releaseRefresh()`)
	pumpEventBridgeUntil(t, host, "state.done===true")
	if got := commandMenuJS(t, host, `state.rejectDone!==true&&String(state.rejectError||'').indexOf('listener rejected')>=0`); !got.ToBoolean() {
		t.Fatalf("parallel rejection was not propagated: %s", commandMenuJS(t, host, `JSON.stringify(state)`).String())
	}
}

func TestEventParallelRejectsPendingOnUnloadAndFreshVMWorks(t *testing.T) {
	hub := NewEventPublisher()
	logic := eventBridgeProgram(`
		globalThis.pendingStarted=false;
		ctx.on('pending',function(){return new Promise(function(resolve){globalThis.pendingStarted=true;globalThis.releasePending=resolve})});
		globalThis.pending=ctx.parallel('pending');
	`)
	runtime := newHandRuntime(t, commandCopyDocument, logic, Options{Host: HostServices{Events: hub}})
	host := runtime.logic.(*gojaHost)
	pumpEventBridgeUntil(t, host, "pendingStarted===true")
	promise, ok := commandMenuJS(t, host, "pending").Export().(*goja.Promise)
	if !ok {
		t.Fatal("ctx.parallel did not return a Goja Promise")
	}
	if promise.State() != goja.PromiseStatePending {
		t.Fatalf("promise unexpectedly settled before unload: %v", promise.State())
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if promise.State() != goja.PromiseStateRejected {
		t.Fatalf("unload did not reject the pending parallel promise: %v", promise.State())
	}

	fresh := newHandRuntime(t, commandCopyDocument, eventBridgeProgram(`globalThis.freshCount=0;ctx.on('fresh',function(){freshCount++});`), Options{Host: HostServices{Events: hub}})
	freshHost := fresh.logic.(*gojaHost)
	hub.Emit("fresh")
	pumpEventBridgeUntil(t, freshHost, "freshCount===1")
}

func TestEventHubPublishAwaitsEveryListenerAndCloseIsIdempotent(t *testing.T) {
	hub := NewEventPublisher()
	firstDone := make(chan struct{})
	secondStarted := make(chan struct{})
	secondRelease := make(chan struct{})
	firstOff := hub.Subscribe("parallel", func(context.Context, []any) error {
		close(firstDone)
		return context.DeadlineExceeded
	})
	secondOff := hub.Subscribe("parallel", func(context.Context, []any) error {
		close(secondStarted)
		<-secondRelease
		return nil
	})
	result := make(chan error, 1)
	go func() { result <- hub.Publish(context.Background(), "parallel") }()
	select {
	case <-firstDone:
	case <-time.After(time.Second):
		t.Fatal("first listener did not run")
	}
	select {
	case <-secondStarted:
	case <-time.After(time.Second):
		t.Fatal("second listener did not start")
	}
	select {
	case err := <-result:
		t.Fatalf("Publish returned before all listeners settled: %v", err)
	default:
	}
	close(secondRelease)
	if err := <-result; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Publish error = %v", err)
	}
	firstOff()
	firstOff()
	secondOff()
	hub.Close()
	hub.Close()
	if err := hub.Publish(context.Background(), "parallel"); !errors.Is(err, errEventPublisherClosed) {
		t.Fatalf("closed publisher returned %v", err)
	}
}

func eventFinishProgram(body string) string {
	return "globalThis.__np={apply:function(ctx){" + body + "}};"
}

func pumpEventFinishUntil(t *testing.T, host *gojaHost, predicate string) {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		host.PumpHostCalls()
		if commandMenuJS(t, host, predicate).ToBoolean() {
			return
		}
		select {
		case <-deadline.C:
			t.Fatalf("event bridge did not reach: %s", predicate)
		case <-ticker.C:
		}
	}
}

func TestEventEmitDoesNotAwaitListenerPromise(t *testing.T) {
	hub := NewEventPublisher()
	logic := eventFinishProgram("globalThis.ctx=ctx;globalThis.calls=[];globalThis.firstStarted=false;globalThis.firstDone=false;ctx.on('sequence',function(value){if(value==='first')return new Promise(function(resolve){globalThis.releaseFirst=function(){firstDone=true;resolve()};firstStarted=true})});ctx.on('sequence',function(value){calls.push(value)});globalThis.rejectionContinued=false;ctx.on('reject',function(){return Promise.reject(new Error('emit reject'))});ctx.on('reject',function(){rejectionContinued=true});")
	runtime := newHandRuntime(t, commandCopyDocument, logic, Options{Host: HostServices{Events: hub}})
	defer func() { _ = runtime.Close() }()
	host := runtime.logic.(*gojaHost)
	commandMenuJS(t, host, "ctx.emit('sequence','first')")
	pumpEventFinishUntil(t, host, "firstStarted===true")
	commandMenuJS(t, host, "ctx.emit('sequence','later')")
	pumpEventFinishUntil(t, host, "calls.indexOf('later')>=0")
	if got := commandMenuJS(t, host, "!firstDone&&calls.join(',')==='first,later'"); !got.ToBoolean() {
		t.Fatalf("emit waited for pending listener or changed order: calls=%s firstDone=%v", commandMenuJS(t, host, "calls.join(',')").String(), commandMenuJS(t, host, "firstDone").ToBoolean())
	}
	commandMenuJS(t, host, "releaseFirst()")
	commandMenuJS(t, host, "ctx.emit('reject')")
	pumpEventFinishUntil(t, host, "rejectionContinued===true")
}

func TestEventEmitPreservesSameVMObjectAndFunctionValues(t *testing.T) {
	hub := NewEventPublisher()
	logic := eventFinishProgram("globalThis.ctx=ctx;globalThis.payload={value:7,run:function(){return 'original'}};globalThis.callback=function(){return 'callback'};globalThis.seen=false;ctx.on('identity',function(value,fn){globalThis.seen=value===payload&&value.run===payload.run&&fn===callback&&value.run()==='original'});")
	runtime := newHandRuntime(t, commandCopyDocument, logic, Options{Host: HostServices{Events: hub}})
	defer func() { _ = runtime.Close() }()
	host := runtime.logic.(*gojaHost)
	commandMenuJS(t, host, "ctx.emit('identity',payload,callback)")
	pumpEventFinishUntil(t, host, "seen===true")
	if !commandMenuJS(t, host, "seen===true").ToBoolean() {
		t.Fatal("same-VM event lost object/function identity")
	}
}
func TestEventEmitProjectsForeignVMPayloadOnReceiverOwner(t *testing.T) {
	hub := NewEventPublisher()
	source := newHandRuntime(t, commandCopyDocument, eventFinishProgram("globalThis.ctx=ctx;globalThis.payload={value:7,run:function(){return 'source'}};"), Options{Host: HostServices{Events: hub}})
	defer func() { _ = source.Close() }()
	receiver := newHandRuntime(t, commandCopyDocument, eventFinishProgram("globalThis.ctx=ctx;globalThis.received=null;ctx.on('wire',function(value){received=value});"), Options{Host: HostServices{Events: hub}})
	defer func() { _ = receiver.Close() }()
	sourceHost := source.logic.(*gojaHost)
	receiverHost := receiver.logic.(*gojaHost)
	commandMenuJS(t, sourceHost, "ctx.emit('wire',payload)")
	pumpEventFinishUntil(t, receiverHost, "received!==null")
	if !commandMenuJS(t, receiverHost, "received.value===7&&typeof received.run==='undefined'").ToBoolean() {
		t.Fatal("cross-VM event did not use the native wire projection")
	}
}
