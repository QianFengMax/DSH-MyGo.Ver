package nativeplugin

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/dop251/goja"
)

// inject_callback_contract_test.go drives the real LoadDocument path (real
// Goja Runtime, real apply replay, real shortcutsFace) for the Cordis
// ctx.inject(dependencies, callback) form. The logic sources are the
// authoritative unchanged ui-approval apply block and small generic cases.

const injectCallbackDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/inject-callback", "entry": "logic.js", "root": "r0"},
	"nodes": {"r0": {"kind": "text", "value": "inject-callback"}}
}`

// injectShortcutRecorder is the narrow nativeShortcuts port: the fixed rows the
// unchanged ctx.shortcuts.registerFixed face would hand the shell.
type injectShortcutRecorder struct {
	mu       sync.Mutex
	rows     []map[string]any
	active   map[string]int
	disposed int
}

func newInjectShortcutRecorder() *injectShortcutRecorder {
	return &injectShortcutRecorder{active: map[string]int{}}
}

func (s *injectShortcutRecorder) GetShortcutSnapshot() map[string]any {
	return map[string]any{"catalog": []any{}, "fixedCatalog": []any{}, "config": map[string]any{}}
}
func (s *injectShortcutRecorder) SubscribeShortcuts(func()) func() { return func() {} }
func (s *injectShortcutRecorder) EditShortcuts(context.Context, map[string]any, any) (map[string]any, error) {
	return map[string]any{}, nil
}
func (s *injectShortcutRecorder) SetShortcutRecording(any, bool) error { return nil }
func (s *injectShortcutRecorder) RegisterFixedShortcut(entry map[string]any) (func(), error) {
	copied := make(map[string]any, len(entry))
	for key, value := range entry {
		copied[key] = value
	}
	id := fmt.Sprint(entry["id"])
	s.mu.Lock()
	s.rows = append(s.rows, copied)
	s.active[id]++
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			s.active[id]--
			s.disposed++
			s.mu.Unlock()
		})
	}, nil
}
func (s *injectShortcutRecorder) ObserveFixedShortcut(func(map[string]any) bool) func() {
	return func() {}
}
func (s *injectShortcutRecorder) DescribeShortcutBinding(any) (map[string]any, error) {
	return map[string]any{}, nil
}

func (s *injectShortcutRecorder) snapshot() []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]any(nil), s.rows...)
}
func (s *injectShortcutRecorder) activeRows() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, count := range s.active {
		total += count
	}
	return total
}
func (s *injectShortcutRecorder) disposedCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.disposed
}

func loadInjectCallback(t *testing.T, logic string, options Options) (*Runtime, *gojaHost) {
	t.Helper()
	runtime, err := LoadDocument([]byte(injectCallbackDocument), []byte(logic), options)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	host, ok := runtime.logic.(*gojaHost)
	if !ok {
		t.Fatal("missing Goja host")
	}
	return runtime, host
}

func injectCallbackJS(t *testing.T, host *gojaHost, source string) goja.Value {
	t.Helper()
	host.mu.Lock()
	defer host.mu.Unlock()
	leaveVM := host.enterVMExecution()
	defer leaveVM()
	host.executing.Store(true)
	defer host.executing.Store(false)
	value, err := host.vm.RunString(source)
	if err != nil {
		t.Fatalf("JS: %v\n%s", err, source)
	}
	return value
}

// The unchanged ui-approval apply block (packages/client/ui-approval/src/client/
// index.ts lines 80-89): the inject callback owns two fixed shortcut rows
// through scope.effect and scope.shortcuts.registerFixed.
const injectApprovalBlockLogic = `(function () {
	const NS = 'approval';
	globalThis.__np = {
		apply: function (ctx) {
			ctx.effect(() => ctx.locale.register(NS, { en: { allow: 'Allow', reject: 'Reject' } }), 'ui-approval: dictionaries');
			globalThis.injection = ctx.inject(['shortcuts'], (scope) => {
				globalThis.scopeIsApplyCtx = scope.shortcuts === ctx.shortcuts;
				const t = ctx.locale.bind(NS);
				scope.effect(() => scope.shortcuts.registerFixed({
					id: 'approval.allow', label: () => t('allow'), keys: ['Enter'], bindings: [{ code: 'Enter', modifiers: [] }], group: 'approval',
				}), 'ui-approval: fixed allow reference');
				scope.effect(() => scope.shortcuts.registerFixed({
					id: 'approval.reject', label: () => t('reject'), keys: ['Esc'], bindings: [{ code: 'Escape', modifiers: [] }], group: 'approval',
				}), 'ui-approval: fixed reject reference');
			});
		},
	};
})();`

func TestInjectCallbackOriginalApprovalBlockRegistersAndDisposesOnVMClose(t *testing.T) {
	service := newInjectShortcutRecorder()
	runtime, host := loadInjectCallback(t, injectApprovalBlockLogic, Options{Services: map[string]any{"nativeShortcuts": service}})
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("apply problems: %+v", problems)
	}
	if !injectCallbackJS(t, host, "globalThis.scopeIsApplyCtx===true").ToBoolean() {
		t.Fatal("scope.shortcuts is not the apply ctx face")
	}
	rows := service.snapshot()
	if len(rows) != 2 {
		t.Fatalf("registered rows = %d, want 2: %+v", len(rows), rows)
	}
	if rows[0]["id"] != "approval.allow" || rows[0]["label"] != "Allow" || rows[0]["group"] != "approval" {
		t.Fatalf("allow row = %+v", rows[0])
	}
	if rows[1]["id"] != "approval.reject" || rows[1]["label"] != "Reject" || rows[1]["group"] != "approval" {
		t.Fatalf("reject row = %+v", rows[1])
	}
	if keys, ok := rows[0]["keys"].([]any); !ok || len(keys) != 1 || keys[0] != "Enter" {
		t.Fatalf("allow keys = %#v", rows[0]["keys"])
	}
	bindings, ok := rows[1]["bindings"].([]any)
	if !ok || len(bindings) != 1 || bindings[0].(map[string]any)["code"] != "Escape" {
		t.Fatalf("reject bindings = %#v", rows[1]["bindings"])
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if active := service.activeRows(); active != 0 {
		t.Fatalf("active rows after VM close = %d", active)
	}
	if disposed := service.disposedCount(); disposed != 2 {
		t.Fatalf("disposed after VM close = %d, want 2", disposed)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if disposed := service.disposedCount(); disposed != 2 {
		t.Fatalf("second close disposed again: %d", disposed)
	}
}

func TestInjectCallbackGenericTwoServicesAndIdempotentDispose(t *testing.T) {
	service := newInjectShortcutRecorder()
	logic := `(function () {
	globalThis.__np = {
		apply: function (ctx) {
			globalThis.legacyFace = ctx.inject('shortcuts');
			globalThis.legacyCallbackRan = false;
			globalThis.legacyWithCallback = ctx.inject('shortcuts', function () { globalThis.legacyCallbackRan = true; });
			globalThis.injection = ctx.inject(['shortcuts', 'fixture'], function (scope) {
				globalThis.scopeFace = scope.shortcuts;
				globalThis.twoServices = scope.fixture.Ping() === 'pong' && scope.shortcuts === ctx.shortcuts;
				scope.effect(function () {
					return scope.shortcuts.registerFixed({ id: 'fixture.effect', label: function () { return 'Effect' }, keys: ['A'], bindings: [], group: 'fixture' });
				}, 'fixture effect-owned row');
				globalThis.directDispose = scope.shortcuts.registerFixed({ id: 'fixture.direct', label: function () { return 'Direct' }, keys: ['B'], bindings: [], group: 'fixture' });
			});
		},
	};
})();`
	_, host := loadInjectCallback(t, logic, Options{Services: map[string]any{
		"nativeShortcuts": service,
		"fixture":         map[string]any{"Ping": func() string { return "pong" }},
	}})
	if !injectCallbackJS(t, host, "twoServices===true && legacyCallbackRan===false && legacyFace===legacyWithCallback && legacyFace===scopeFace").ToBoolean() {
		t.Fatal("array dependency or legacy string semantics changed")
	}
	if rows := service.snapshot(); len(rows) != 2 || rows[0]["id"] != "fixture.effect" || rows[1]["id"] != "fixture.direct" {
		t.Fatalf("generic rows = %+v", rows)
	}
	injectCallbackJS(t, host, "injection.dispose(); injection.dispose();")
	if active := service.activeRows(); active != 0 {
		t.Fatalf("active rows after fiber dispose = %d", active)
	}
	if disposed := service.disposedCount(); disposed != 2 {
		t.Fatalf("disposed after fiber dispose = %d, want 2", disposed)
	}
	if rows := service.snapshot(); len(rows) != 2 {
		t.Fatalf("dispose lost the recorded rows: %+v", rows)
	}
}

func TestInjectCallbackMissingRequiredStaysPending(t *testing.T) {
	service := newInjectShortcutRecorder()
	logic := `(function () {
	globalThis.__np = {
		apply: function (ctx) {
			globalThis.missingCallbackRan = false;
			globalThis.injection = ctx.inject(['shortcuts', 'notServed'], function () { globalThis.missingCallbackRan = true; });
		},
	};
})();`
	runtime, host := loadInjectCallback(t, logic, Options{Services: map[string]any{"nativeShortcuts": service}})
	if injectCallbackJS(t, host, "missingCallbackRan===true").ToBoolean() {
		t.Fatal("callback ran with a missing dependency")
	}
	if !injectCallbackJS(t, host, "injection.pending===true && injection.missing[0]==='notServed'").ToBoolean() {
		t.Fatal("missing dependency did not produce a pending fiber")
	}
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("pending injection reported a load problem: %+v", problems)
	}
	injectCallbackJS(t, host, "injection.dispose()")
	if rows := service.snapshot(); len(rows) != 0 {
		t.Fatalf("pending callback registered rows: %+v", rows)
	}
}

func TestInjectCallbackThrowRollsBackRegistrations(t *testing.T) {
	service := newInjectShortcutRecorder()
	logic := `(function () {
	globalThis.__np = {
		apply: function (ctx) {
			ctx.inject(['shortcuts'], function (scope) {
				scope.effect(function () {
					return scope.shortcuts.registerFixed({ id: 'fixture.rollback', label: function () { return 'Rollback' }, keys: ['C'], bindings: [], group: 'fixture' });
				});
				throw new Error('callback exploded');
			});
		},
	};
})();`
	runtime, _ := loadInjectCallback(t, logic, Options{Services: map[string]any{"nativeShortcuts": service}})
	if rows := service.snapshot(); len(rows) != 1 || service.activeRows() != 0 || service.disposedCount() != 1 {
		t.Fatalf("throw rollback rows=%+v active=%d disposed=%d", rows, service.activeRows(), service.disposedCount())
	}
	problems := runtime.Problems()
	if len(problems) != 1 || problems[0].Code != CodeLogicCall {
		t.Fatalf("throw problem = %+v", problems)
	}
}

func TestInjectCallbackApplyReplayDisposesPreviousFiber(t *testing.T) {
	service := newInjectShortcutRecorder()
	runtime, host := loadInjectCallback(t, injectApprovalBlockLogic, Options{Services: map[string]any{"nativeShortcuts": service}})
	if _, err := host.Apply(); err != nil {
		t.Fatalf("second apply: %v", err)
	}
	if rows := service.snapshot(); len(rows) != 4 {
		t.Fatalf("rows after replay = %d, want 4 (2 old disposed + 2 new)", len(rows))
	}
	if active := service.activeRows(); active != 2 {
		t.Fatalf("active rows after replay = %d, want 2", active)
	}
	if disposed := service.disposedCount(); disposed != 2 {
		t.Fatalf("previous fiber after replay disposed = %d, want 2", disposed)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if active := service.activeRows(); active != 0 {
		t.Fatalf("active rows after close = %d", active)
	}
	if disposed := service.disposedCount(); disposed != 4 {
		t.Fatalf("disposed after close = %d, want 4", disposed)
	}
}
