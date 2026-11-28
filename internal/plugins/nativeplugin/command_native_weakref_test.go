package nativeplugin

import (
	"runtime"
	"testing"
	"weak"

	"github.com/dop251/goja"
)

func commandWeakRefVM(t *testing.T) *goja.Runtime {
	t.Helper()
	vm := goja.New()
	installCommandVMCompat(vm)
	if err := vm.Set("forceGC", func() { runtime.GC() }); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { discardCommandVMCompat(vm) })
	return vm
}

func commandWeakRefJob(t *testing.T, vm *goja.Runtime, script string) bool {
	t.Helper()
	defer endCommandVMJob(vm)
	value, err := vm.RunString(script)
	if err != nil {
		t.Fatal(err)
	}
	return value.ToBoolean()
}

func commandWeakRefCollected(t *testing.T, vm *goja.Runtime) {
	t.Helper()
	for attempt := 0; attempt < 20; attempt++ {
		runtime.GC()
		if commandWeakRefJob(t, vm, "reference.deref() === undefined") {
			return
		}
	}
	t.Fatal("WeakRef retained its unreachable target after job completion and GC")
}

func TestCommandWeakRefCollectedAfterJob(t *testing.T) {
	vm := commandWeakRefVM(t)
	commandWeakRefJob(t, vm, "globalThis.reference = new WeakRef({ marker: 42 }); true")
	commandWeakRefCollected(t, vm)
}

func TestCommandWeakRefStrongIdentity(t *testing.T) {
	vm := commandWeakRefVM(t)
	commandWeakRefJob(t, vm, "globalThis.strong = { marker: 42 }; globalThis.reference = new WeakRef(strong); true")
	for attempt := 0; attempt < 3; attempt++ {
		runtime.GC()
		if !commandWeakRefJob(t, vm, "reference.deref() === strong && reference.deref().marker === 42") {
			t.Fatal("WeakRef changed the identity of a strongly retained target")
		}
	}
	commandWeakRefJob(t, vm, "strong = null; true")
	commandWeakRefCollected(t, vm)
}

func TestCommandWeakRefKeepsTargetDuringJob(t *testing.T) {
	vm := commandWeakRefVM(t)
	// Construction keeps an otherwise unreachable object alive through native GC
	// and the promise microtask checkpoint of this same host entry.
	if !commandWeakRefJob(t, vm, `globalThis.reference = new WeakRef({ marker: 42 });
forceGC(); forceGC();
Promise.resolve().then(() => { forceGC(); globalThis.microtaskAlive = reference.deref()?.marker === 42; });
reference.deref()?.marker === 42`) || !commandWeakRefJob(t, vm, "microtaskAlive") {
		t.Fatal("WeakRef constructor did not keep its target through the current job")
	}
	commandWeakRefCollected(t, vm)

	commandWeakRefJob(t, vm, "globalThis.strong = { marker: 43 }; reference = new WeakRef(strong); true")
	// A successful deref in a later job must add its target to that job's kept set.
	if !commandWeakRefJob(t, vm, `(() => {
let observed = reference.deref();
strong = null; observed = null;
forceGC(); forceGC();
return reference.deref()?.marker === 43;
})()`) {
		t.Fatal("WeakRef deref did not keep its target through the current job")
	}
	commandWeakRefCollected(t, vm)
}

func TestCommandWeakRefDoesNotRetainRuntime(t *testing.T) {
	makeRuntime := func() weak.Pointer[goja.Runtime] {
		vm := goja.New()
		installCommandVMCompat(vm)
		if _, err := vm.RunString("globalThis.reference = new WeakRef({ marker: 42 })"); err != nil {
			t.Fatal(err)
		}
		endCommandVMJob(vm)
		return weak.Make(vm)
	}
	pointer := makeRuntime()
	for attempt := 0; attempt < 20; attempt++ {
		runtime.GC()
		if pointer.Value() == nil {
			return
		}
	}
	t.Fatal("WeakRef compatibility bookkeeping retained an unreachable runtime")
}
