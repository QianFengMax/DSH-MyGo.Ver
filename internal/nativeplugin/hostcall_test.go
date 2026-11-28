package nativeplugin

import (
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// hostcall_test.go covers the promise-returning ctx.hostCall: the handler must
// get a Promise at once, the host work must run off the UI thread, and the
// result must land in the frame that resolves it (so a setState from .then/await
// is visible). Options.SyncHostCalls keeps the old blocking behavior.

// asyncHostAPI is fakeAPI plus a HostCall the test controls: it reports that it
// started and then blocks until released, which makes "did the frame wait for
// the host?" a deterministic question instead of a timing one.
type asyncHostAPI struct {
	*fakeAPI
	started chan struct{}
	release chan struct{}
	value   any
	once    sync.Once
}

func newAsyncHostAPI(value any) *asyncHostAPI {
	return &asyncHostAPI{
		fakeAPI: newFakeAPI(),
		started: make(chan struct{}),
		release: make(chan struct{}),
		value:   value,
	}
}

func (a *asyncHostAPI) HostCall(method string, payload any) (any, error) {
	a.once.Do(func() { close(a.started) })
	<-a.release
	return a.value, nil
}

// counterLogic returns the counter's handlers with h1 replaced by body.
func counterLogic(body string) []byte {
	prefix := `(function(){ globalThis.__np = {
	e1: function(ctx){ return ctx.state(0); },
	e2: function(ctx){ return ctx.state(0) % 2 === 0; },
	e3: function(ctx){ return ctx.item + '/' + ctx.index; },
	e4: function(ctx){ return ''; },
	l1: function(ctx){ return []; },
	h1: `
	suffix := `,
	h2: function(ctx){},
	h4: function(ctx){},
	h5: function(ctx){},
	h6: function(ctx){},
	h7: function(ctx){}
}; })();`
	return []byte(prefix + body + suffix)
}

// waitForPending polls the runtime until it reports want running host calls.
func waitForPending(t *testing.T, runtime *Runtime, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for runtime.PendingHostCalls() != want {
		if time.Now().After(deadline) {
			t.Fatalf("pending host calls stayed %d, want %d", runtime.PendingHostCalls(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

// awaitSignal waits for a goroutine to finish and fails if it is still blocked,
// which is how a synchronous host call shows up here.
func awaitSignal(t *testing.T, what string, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s did not finish: it is blocking on the host call", what)
	}
}

// TestAsyncHostCallPromiseThenSetState is the acceptance case: a click handler
// calls ctx.hostCall, gets a Promise, and its .then setState lands in the next
// frame, while the frame that dispatched it never waits for the host.
func TestAsyncHostCallPromiseThenSetState(t *testing.T) {
	ir, _ := loadCounter(t)
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	started := make(chan struct{})
	var startedOnce sync.Once
	runtime, err := New(ir, counterLogic(`function (ctx) {
		return ctx.hostCall('demo.slow', { n: 1 }).then(function (value) { ctx.setState(0, value); });
	}`), Options{Host: HostServices{HostCall: func(method string, payload any) (any, error) {
		startedOnce.Do(func() { close(started) })
		<-release
		return "42", nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 900, 600)
	if !view.HasText("0") {
		t.Fatalf("initial count missing, texts = %q", view.Texts())
	}
	clicked := make(chan struct{})
	go func() {
		_ = view.Click("加一")
		close(clicked)
	}()
	awaitSignal(t, "the click frame", clicked)
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the host call never started")
	}
	if got := runtime.PendingHostCalls(); got != 1 {
		t.Fatalf("pending host calls = %d, want 1 while the host is still busy", got)
	}
	// The frame that dispatched the handler built with the old state: the click
	// did not wait for the host's answer.
	if !view.HasText("0") {
		t.Fatalf("the frame shows the host result before it arrived: %q", view.Texts())
	}
	releaseOnce.Do(func() { close(release) })
	waitForPending(t, runtime, 0)
	// The next frame resolves the promise and builds with what .then set.
	view.Frame()
	if !view.HasText("42") {
		t.Fatalf("the .then setState did not reach the frame, texts = %q", view.Texts())
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("unexpected problems: %+v", problems)
	}
}

// TestAsyncHostCallAwaitSetState is the same contract for an async handler that
// awaits the promise instead of chaining .then.
func TestAsyncHostCallAwaitSetState(t *testing.T) {
	ir, _ := loadCounter(t)
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	started := make(chan struct{})
	var startedOnce sync.Once
	runtime, err := New(ir, counterLogic(`async function (ctx) {
		var value = await ctx.hostCall('demo.slow', {});
		ctx.setState(0, value);
	}`), Options{Host: HostServices{HostCall: func(method string, payload any) (any, error) {
		startedOnce.Do(func() { close(started) })
		<-release
		return "7", nil
	}}})
	if err != nil {
		t.Fatalf("async handlers are not supported by this engine: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 900, 600)
	clicked := make(chan struct{})
	go func() {
		_ = view.Click("加一")
		close(clicked)
	}()
	awaitSignal(t, "the click frame", clicked)
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the host call never started")
	}
	if got := runtime.PendingHostCalls(); got != 1 {
		t.Fatalf("pending host calls = %d, want 1", got)
	}
	releaseOnce.Do(func() { close(release) })
	waitForPending(t, runtime, 0)
	view.Frame()
	if !view.HasText("7") {
		t.Fatalf("the await continuation's setState did not reach the frame, texts = %q", view.Texts())
	}
}

// TestAsyncHostCallRejectionIsCatchable covers the failure half of the promise
// contract: a host error rejects the promise with a JS Error, so the plugin's
// .catch runs and can show what went wrong.
func TestAsyncHostCallRejectionIsCatchable(t *testing.T) {
	ir, _ := loadCounter(t)
	runtime, err := New(ir, counterLogic(`function (ctx) {
		return ctx.hostCall('demo.fail', {}).catch(function (err) {
			ctx.setState(0, String(err && err.message ? err.message : err));
		});
	}`), Options{Host: HostServices{HostCall: func(method string, payload any) (any, error) {
		return nil, errors.New("host exploded")
	}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 900, 600)
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	waitForPending(t, runtime, 0)
	view.Frame()
	if !view.HasText("host exploded") {
		t.Fatalf("the rejection did not reach .catch, texts = %q", view.Texts())
	}
}

// TestSyncHostCallsOptionKeepsBlockingBehavior covers the downgrade switch: the
// handler reads the host's answer directly, as it did before promises.
func TestSyncHostCallsOptionKeepsBlockingBehavior(t *testing.T) {
	ir, _ := loadCounter(t)
	runtime, err := New(ir, counterLogic(`function (ctx) { ctx.setState(0, ctx.hostCall('demo.fast', {})); }`),
		Options{
			SyncHostCalls: true,
			Host: HostServices{HostCall: func(method string, payload any) (any, error) {
				return "7", nil
			}},
		})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 900, 600)
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	if !view.HasText("7") {
		t.Fatalf("sync host call did not update state, texts = %q", view.Texts())
	}
	if got := runtime.PendingHostCalls(); got != 0 {
		t.Fatalf("a synchronous host call left %d pending", got)
	}
}

// TestGojaHostCallReturnsPromise pins the JS shape: ctx.hostCall hands back a
// thenable immediately, not a value.
func TestGojaHostCallReturnsPromise(t *testing.T) {
	host := NewGojaHost(GojaOptions{})
	defer func() { _ = host.Close() }()
	api := newFakeAPI()
	source := []byte(`(function(){ globalThis.__np = {
		h1: function (ctx) {
			var p = ctx.hostCall('demo.fast', {});
			return typeof p.then === 'function' && typeof p.catch === 'function';
		}
	}; })();`)
	if err := host.Start(source, api); err != nil {
		t.Fatal(err)
	}
	value, err := host.Call("h1", Call{Component: "comp0"})
	if err != nil {
		t.Fatal(err)
	}
	if value != true {
		t.Fatalf("ctx.hostCall returned %T (%v), want a Promise", value, value)
	}
	pump, ok := host.(HostCallPump)
	if !ok {
		t.Fatal("the goja host does not implement HostCallPump")
	}
	deadline := time.Now().Add(5 * time.Second)
	for pump.PendingHostCalls() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("host call stayed pending (%d)", pump.PendingHostCalls())
		}
		time.Sleep(time.Millisecond)
	}
	pump.PumpHostCalls()
}

// TestNodeHostAsyncHostCall covers the sidecar's promise semantics: the handler
// gets a Promise, the result is written back by PumpHostCalls, and the await
// continuation's setState reaches the host API.
func TestNodeHostAsyncHostCall(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed; the sidecar engine cannot run")
	}
	api := newAsyncHostAPI("42")
	close(api.release)
	host := NewNodeHost(NodeOptions{Timeout: 10 * time.Second})
	defer func() { _ = host.Close() }()
	source := []byte(`(function(){ globalThis.__np = {
		h1: async function (ctx) {
			var value = await ctx.hostCall('demo.echo', {});
			ctx.setState(0, value);
		}
	}; })();`)
	if err := host.Start(source, api); err != nil {
		t.Fatal(err)
	}
	if _, err := host.Call("h1", Call{Component: "comp0"}); err != nil {
		t.Fatal(err)
	}
	pump, ok := host.(HostCallPump)
	if !ok {
		t.Fatal("the node host does not implement HostCallPump")
	}
	deadline := time.Now().Add(5 * time.Second)
	for pump.PendingHostCalls() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("host call stayed pending (%d)", pump.PendingHostCalls())
		}
		time.Sleep(time.Millisecond)
	}
	pump.PumpHostCalls()
	deadline = time.Now().Add(5 * time.Second)
	for {
		value, _ := api.State("comp0", 0)
		if got := fmt.Sprint(value); got == "42" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the await continuation's setState never reached the host: state = %v", value)
		}
		time.Sleep(time.Millisecond)
	}
}

// TestNodeHostSyncHostCall covers the sidecar's downgrade switch as well.
func TestNodeHostSyncHostCall(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed; the sidecar engine cannot run")
	}
	api := newAsyncHostAPI("7")
	close(api.release)
	host := NewNodeHost(NodeOptions{Timeout: 10 * time.Second, SyncHostCalls: true})
	defer func() { _ = host.Close() }()
	source := []byte(`(function(){ globalThis.__np = {
		h1: function (ctx) { ctx.setState(0, ctx.hostCall('demo.fast', {})); }
	}; })();`)
	if err := host.Start(source, api); err != nil {
		t.Fatal(err)
	}
	if _, err := host.Call("h1", Call{Component: "comp0"}); err != nil {
		t.Fatal(err)
	}
	value, _ := api.State("comp0", 0)
	if got := fmt.Sprint(value); got != "7" {
		t.Fatalf("sync host call set state %v, want 7", value)
	}
}
