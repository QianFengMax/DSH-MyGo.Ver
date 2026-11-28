package nativeplugin

import (
	"strings"
	"testing"
	"time"
)

const idlePumpDocument = `{
  "version": 0,
  "plugin": {"name": "@mygo-fixture/idle-pump", "entry": "logic.js", "root": "r0"},
  "components": {"c0": {"render": "r0", "hooks": []}},
  "nodes": {"r0": {"kind": "text", "value": "root"}}
}`

const idlePumpLogic = `(function(){ globalThis.__np = { apply: function() {}, h1: function(ctx) {
  ctx.hostCall('demo.fast', {}).then(function(value) { ctx.log(value); });
} }; })();`

func newIdlePumpRuntime(t *testing.T, identity string) *Runtime {
	t.Helper()
	runtime, err := LoadDocument([]byte(idlePumpDocument), []byte(idlePumpLogic), Options{Host: HostServices{HostCall: func(string, any) (any, error) { return identity, nil }}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	return runtime
}

func waitIdlePumpWork(t *testing.T, runtime *Runtime) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for runtime.PendingHostCalls() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("host work did not finish")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestRuntimeWakeUsesHostSchedulerWithoutView(t *testing.T) {
	wake := make(chan struct{}, 1)
	runtime, err := LoadDocument([]byte(idlePumpDocument), []byte(idlePumpLogic), Options{Host: HostServices{
		HostCall: func(string, any) (any, error) { return "wake", nil },
		WakeFrame: func() {
			select {
			case wake <- struct{}{}:
			default:
			}
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	if _, err := runtime.logic.Call("h1", Call{Component: "c0"}); err != nil {
		t.Fatal(err)
	}
	waitIdlePumpWork(t, runtime)
	select {
	case <-wake:
	case <-time.After(5 * time.Second):
		t.Fatal("host scheduler was not woken without a rendered view")
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	runtime.WakeHostCall()
	select {
	case <-wake:
		t.Fatal("closed runtime woke the host scheduler")
	default:
	}
}

func TestRuntimeFramePumpDrainsEachIdleOwner(t *testing.T) {
	first := newIdlePumpRuntime(t, "first-owner")
	second := newIdlePumpRuntime(t, "second-owner")
	if _, err := first.logic.Call("h1", Call{Component: "c0"}); err != nil {
		t.Fatal(err)
	}
	if _, err := second.logic.Call("h1", Call{Component: "c0"}); err != nil {
		t.Fatal(err)
	}
	waitIdlePumpWork(t, first)
	waitIdlePumpWork(t, second)

	first.PumpHostCalls()
	if got := first.ProblemsText(); !strings.Contains(got, "first-owner") {
		t.Fatalf("first owner did not settle on its frame lane: %q", got)
	}
	if got := second.ProblemsText(); got != "" {
		t.Fatalf("pumping first owner entered second VM: %q", got)
	}

	second.PumpHostCalls()
	if got := second.ProblemsText(); !strings.Contains(got, "second-owner") {
		t.Fatalf("second owner did not settle on its frame lane: %q", got)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	first.PumpHostCalls()
}
