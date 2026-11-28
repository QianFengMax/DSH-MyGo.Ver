package nativeplugin

import (
	"sync/atomic"
	"testing"
)

func TestInjectCallbackNestedScopeDisposesWithOuterFiber(t *testing.T) {
	service := newInjectShortcutRecorder()
	var applyCleanups atomic.Int32
	logic := `(function () {
		globalThis.__np = {
			apply: function (ctx) {
				ctx.effect(function () {
					return function () { ctx.reviewMarker.Dispose(); };
				}, 'review: apply marker');
				globalThis.legacyLookupWorks = ctx.inject('shortcuts') === ctx.shortcuts;
				globalThis.outer = ctx.inject(['shortcuts'], function (scope) {
					globalThis.outerFaceIsShared = scope.shortcuts === ctx.shortcuts;
					scope.shortcuts.registerFixed({ id: 'review.outer.before', label: function () { return 'Outer before'; }, keys: ['A'], bindings: [], group: 'review' });
					globalThis.nested = scope.inject(['shortcuts'], function (nested) {
						globalThis.nestedFaceIsShared = nested.shortcuts === ctx.shortcuts;
						nested.effect(function () {
							return nested.shortcuts.registerFixed({ id: 'review.nested.effect', label: function () { return 'Nested effect'; }, keys: ['B'], bindings: [], group: 'review' });
						}, 'review: nested effect');
						nested.shortcuts.registerFixed({ id: 'review.nested.direct', label: function () { return 'Nested direct'; }, keys: ['C'], bindings: [], group: 'review' });
					});
					scope.shortcuts.registerFixed({ id: 'review.outer.after', label: function () { return 'Outer after'; }, keys: ['D'], bindings: [], group: 'review' });
				});
			},
		};
	})();`
	runtime, host := loadInjectCallback(t, logic, Options{Services: map[string]any{
		"nativeShortcuts": service,
		"reviewMarker":    map[string]any{"Dispose": func() { applyCleanups.Add(1) }},
	}})
	if problems := runtime.Problems(); len(problems) != 0 {
		t.Fatalf("apply problems: %+v", problems)
	}
	if !injectCallbackJS(t, host, "legacyLookupWorks && outerFaceIsShared && nestedFaceIsShared").ToBoolean() {
		t.Fatal("legacy lookup or inherited shortcut face changed")
	}
	if active := service.activeRows(); active != 4 {
		t.Fatalf("active rows before outer dispose = %d, want 4", active)
	}
	injectCallbackJS(t, host, "outer.dispose()")
	if active := service.activeRows(); active != 0 {
		t.Fatalf("active rows after outer dispose = %d, want 0", active)
	}
	if disposed := service.disposedCount(); disposed != 4 {
		t.Fatalf("disposed after outer dispose = %d, want 4", disposed)
	}
	if got := applyCleanups.Load(); got != 0 {
		t.Fatalf("apply effect cleanup after outer dispose = %d, want 0", got)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if got := applyCleanups.Load(); got != 1 {
		t.Fatalf("apply effect cleanup after VM close = %d, want 1", got)
	}
	if disposed := service.disposedCount(); disposed != 4 {
		t.Fatalf("VM close re-disposed shortcut registrations: %d", disposed)
	}
}
