package nativeplugin

import (
	"weak"

	"github.com/dop251/goja"
)

// Keep the job state on its VM, rather than in a process-wide map keyed by VM.
// A closed or otherwise unreachable runtime therefore has no global GC root.
var commandVMCompatSymbol = goja.NewSymbol("nativeplugin.commandVMCompat")

type commandVMCompat struct {
	kept map[*goja.Object]struct{}
}

// Cordis stores non-owning fiber metadata in WeakRef. Goja does not currently
// expose the ECMAScript constructor, so use real Go weak pointers and preserve
// targets only until the current outermost VM job (including microtasks) ends.
func installCommandVMCompat(vm *goja.Runtime) {
	if value := vm.Get("WeakRef"); value != nil && !goja.IsUndefined(value) {
		return
	}
	state := &commandVMCompat{kept: make(map[*goja.Object]struct{})}
	_ = vm.GlobalObject().DefineDataPropertySymbol(commandVMCompatSymbol, vm.ToValue(state), goja.FLAG_FALSE, goja.FLAG_TRUE, goja.FLAG_FALSE)
	_ = vm.Set("WeakRef", func(call goja.ConstructorCall) *goja.Object {
		target, ok := call.Argument(0).(*goja.Object)
		if !ok {
			panic(vm.NewTypeError("WeakRef target must be an object"))
		}
		pointer := weak.Make(target)
		state.kept[target] = struct{}{}
		_ = call.This.Set("deref", weakDeref(pointer, state))
		return call.This
	})
}

func weakDeref(pointer weak.Pointer[goja.Object], state *commandVMCompat) func(goja.FunctionCall) goja.Value {
	return func(goja.FunctionCall) goja.Value {
		if target := pointer.Value(); target != nil {
			state.kept[target] = struct{}{}
			return target
		}
		return goja.Undefined()
	}
}

// endCommandVMJob runs on the VM execution lane after the outermost host entry
// returns. Nested/reentrant calls and promise microtasks belong to the same job.
func endCommandVMJob(vm *goja.Runtime) {
	if vm == nil {
		return
	}
	if value := vm.GlobalObject().GetSymbol(commandVMCompatSymbol); value != nil && !goja.IsUndefined(value) {
		if state, ok := value.Export().(*commandVMCompat); ok {
			clear(state.kept)
		}
	}
}

// discardCommandVMCompat releases the final job and its VM-local bookkeeping.
// Close calls this after all JS cleanup callbacks and before dropping h.vm.
func discardCommandVMCompat(vm *goja.Runtime) {
	if vm == nil {
		return
	}
	endCommandVMJob(vm)
	_ = vm.GlobalObject().DeleteSymbol(commandVMCompatSymbol)
}
