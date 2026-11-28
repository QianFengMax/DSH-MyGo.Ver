package nativeplugin

import (
	"encoding/json"
	"os/exec"
	"sync"
	"testing"
	"time"
)

// fakeAPI is a LogicAPI that keeps state in memory, so both engines can run the
// same logic module without a window.
type fakeAPI struct {
	mu     sync.Mutex
	state  map[string]map[int]any
	locals map[string]map[int]any
	styles map[string]any
	logs   []string
}

func newFakeAPI() *fakeAPI {
	return &fakeAPI{
		state:  make(map[string]map[int]any),
		locals: make(map[string]map[int]any),
		styles: make(map[string]any),
	}
}

func (a *fakeAPI) State(component string, slot int) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	slots, ok := a.state[component]
	if !ok {
		return nil, nil
	}
	return slots[slot], nil
}

func (a *fakeAPI) SetState(component string, slot int, value any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	slots, ok := a.state[component]
	if !ok {
		slots = make(map[int]any)
		a.state[component] = slots
	}
	slots[slot] = value
	return nil
}

func (a *fakeAPI) Local(component string, slot int, init any, hasInit bool) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	slots := a.locals[component]
	if slots == nil {
		slots = make(map[int]any)
		a.locals[component] = slots
	}
	if value, ok := slots[slot]; ok {
		return value, nil
	}
	if !hasInit {
		init = nil
	}
	slots[slot] = init
	return init, nil
}

func (a *fakeAPI) SetLocal(component string, slot int, value any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	slots := a.locals[component]
	if slots == nil {
		slots = make(map[int]any)
		a.locals[component] = slots
	}
	slots[slot] = value
	return nil
}

func (a *fakeAPI) SetStyle(node string, style any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.styles[node] = style
	return nil
}

func (a *fakeAPI) Translate(text string) string { return text }

func (a *fakeAPI) OpenURL(url string) error { return nil }

func (a *fakeAPI) ReadClipboard() string { return "" }

func (a *fakeAPI) WriteClipboard(text string) {}

func (a *fakeAPI) HostCall(method string, payload any) (any, error) { return nil, nil }

func (a *fakeAPI) Now() time.Time { return time.Unix(1700000000, 0).UTC() }

func (a *fakeAPI) Log(message string) {
	a.mu.Lock()
	a.logs = append(a.logs, message)
	a.mu.Unlock()
}

func (a *fakeAPI) SlotNames() []string { return []string{"settings.general.section"} }

// Ref is what the engines call for ctx.ref; the fake has no window, so nothing
// is ever mounted.
func (a *fakeAPI) Ref(id string) *RefHandle { return nil }

const engineFixtureLogic = `
(function () {
  var root = (typeof globalThis !== 'undefined') ? globalThis : this;
  root.__np = {
    e1: function (ctx) { return ctx.state(0); },
    e2: function (ctx) { return ctx.state(0) % 2 === 0; },
    e3: function (ctx) { return ctx.item + '/' + ctx.index; },
    e4: function (ctx) { return ctx.local(1, 5); },
    e5: function (ctx) { return ctx.local(1); },
    l1: function (ctx) { var n = ctx.state(0); var out = []; for (var i = 0; i < n; i++) { out.push(i + 1); } return out; },
    h1: function (ctx) { ctx.setState(0, ctx.state(0) + 1); },
    h2: function (ctx, ev) { if (typeof ev === 'string') { ev = arguments[2] || {}; } ctx.log('changed:' + ev.value); },
    h3: function (ctx) { ctx.onCleanup(function () { ctx.log('cleanup'); }); },
    h4: function (ctx) { ctx.setLocal(1, ctx.local(1) + 1); }
  };
})();
`

// engineResults runs one engine through the same calls and returns the answers
// as JSON, so the two engines can be compared field by field.
func engineResults(t *testing.T, host LogicHost) string {
	t.Helper()
	api := newFakeAPI()
	if err := host.Start([]byte(engineFixtureLogic), api); err != nil {
		t.Fatalf("%s start: %v", host.Name(), err)
	}
	defer func() { _ = host.Close() }()
	answers := make(map[string]any)
	call := func(key, fn string, scope Call) {
		value, err := host.Call(fn, scope)
		if err != nil {
			t.Fatalf("%s call %s: %v", host.Name(), fn, err)
		}
		answers[key] = value
	}
	call("initial", "e1", Call{Component: "comp0"})
	call("increment", "h1", Call{Component: "comp0"})
	call("after-increment", "e1", Call{Component: "comp0"})
	call("even-after-increment", "e2", Call{Component: "comp0"})
	call("list", "l1", Call{Component: "comp0"})
	call("item", "e3", Call{Component: "comp0", Item: "row", Index: 3, HasItem: true})
	call("local-initial", "e4", Call{Component: "comp0"})
	call("local-increment", "h4", Call{Component: "comp0"})
	call("local-after-increment", "e5", Call{Component: "comp0"})
	call("change", "h2", Call{Component: "comp0", Event: map[string]any{"type": EventChange, "value": "abc"}})
	call("effect", "h3", Call{Component: "comp0", Effect: effectKey("comp0", 0)})
	if err := host.RunCleanup(effectKey("comp0", 0)); err != nil {
		t.Fatalf("%s cleanup: %v", host.Name(), err)
	}
	if err := host.RunCleanup(effectKey("comp0", 0)); err != nil {
		t.Fatalf("%s second cleanup: %v", host.Name(), err)
	}
	answers["logs"] = api.logs
	answers["state"] = api.state["comp0"]
	answers["locals"] = api.locals["comp0"]
	encoded, err := json.Marshal(answers)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestGojaAndNodeEnginesAgree(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed; the sidecar engine cannot run")
	}
	gojaResults := engineResults(t, NewGojaHost(GojaOptions{Timeout: 10 * time.Second}))
	nodeResults := engineResults(t, NewNodeHost(NodeOptions{Timeout: 10 * time.Second}))
	if gojaResults != nodeResults {
		t.Fatalf("engines disagree\n goja: %s\n node: %s", gojaResults, nodeResults)
	}
}

func TestGojaEngineReportsThrowingHandlers(t *testing.T) {
	host := NewGojaHost(GojaOptions{})
	defer func() { _ = host.Close() }()
	api := newFakeAPI()
	source := []byte(`(function(){ globalThis.__np = { h1: function(){ throw new Error("nope"); } }; })();`)
	if err := host.Start(source, api); err != nil {
		t.Fatal(err)
	}
	_, err := host.Call("h1", Call{Component: "comp0"})
	assertCode(t, err, CodeLogicCall)
	if err != nil && !contains(err.Error(), "nope") {
		t.Fatalf("error lost the JS message: %v", err)
	}
}

func TestGojaEngineTimeout(t *testing.T) {
	host := NewGojaHost(GojaOptions{Timeout: 100 * time.Millisecond})
	defer func() { _ = host.Close() }()
	api := newFakeAPI()
	source := []byte(`(function(){ globalThis.__np = { h1: function(){ for(;;){} } }; })();`)
	if err := host.Start(source, api); err != nil {
		t.Fatal(err)
	}
	_, err := host.Call("h1", Call{Component: "comp0"})
	if err == nil {
		t.Fatal("infinite handler did not time out")
	}
}

func TestEngineLoadFailures(t *testing.T) {
	for _, host := range []LogicHost{NewGojaHost(GojaOptions{})} {
		api := newFakeAPI()
		if err := host.Start([]byte(`syntax error here`), api); err == nil {
			t.Errorf("%s accepted a broken module", host.Name())
		} else {
			assertCode(t, err, CodeLogicLoad)
		}
		if err := host.Start([]byte(`var x = 1;`), api); err == nil {
			t.Errorf("%s accepted a module without __np", host.Name())
		}
	}
	// A missing node binary is a load failure, not a panic.
	missing := NewNodeHost(NodeOptions{Path: "definitely-not-node", Timeout: time.Second})
	if err := missing.Start([]byte(`var x = 1;`), newFakeAPI()); err == nil {
		t.Error("node host accepted a missing executable")
	}
}

func TestGojaDrainsPromiseJobs(t *testing.T) {
	host := NewGojaHost(GojaOptions{Timeout: 5 * time.Second})
	defer func() { _ = host.Close() }()
	api := newFakeAPI()
	source := []byte(`(function(){ globalThis.__np = {
		h1: function(ctx){
			return Promise.resolve().then(function(){ ctx.setState(0, 7); })
				.then(function(){ ctx.log('job'); });
		},
		e1: function(ctx){ return ctx.state(0); }
	}; })();`)
	if err := host.Start(source, api); err != nil {
		t.Fatal(err)
	}
	if _, err := host.Call("h1", Call{Component: "comp0"}); err != nil {
		t.Fatalf("call: %v", err)
	}
	// The handler's write happens in a promise job: it must be visible before
	// the next call, or a plugin that saves through an async API would lose it.
	value, err := host.Call("e1", Call{Component: "comp0"})
	if err != nil {
		t.Fatal(err)
	}
	if became, _ := value.(float64); became != 7 {
		t.Fatalf("promise job did not run before the next call: state = %v (logs %v)", value, api.logs)
	}
	if len(api.logs) == 0 || api.logs[0] != "job" {
		t.Fatalf("promise chain did not finish: logs = %v", api.logs)
	}
}

func contains(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
