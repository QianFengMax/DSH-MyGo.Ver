package nativeplugin

import "github.com/dop251/goja"

// installSessionBindingEffects gives the retained generation the resources its
// SDK consumers acquire. Root apply replay does not own these resources.
func (generation *sessionGeneration) installSessionBindingEffects() {
	owner, vm := generation.owner, generation.owner.vm
	cleanups := []goja.Callable{}
	disposed := false
	report := func(err error) {
		if err == nil {
			return
		}
		if runtime, ok := owner.host.api.(*Runtime); ok {
			runtime.report(&Error{Code: CodeLogicCall, Path: "sessions.binding.ctx.effect", Detail: describeJSError(err)})
		}
	}
	observe := func(value goja.Value) {
		if !sessionsPresent(value) {
			return
		}
		if _, ok := value.Export().(*goja.Promise); !ok {
			return
		}
		object := value.ToObject(vm)
		then, ok := goja.AssertFunction(object.Get("then"))
		if !ok {
			return
		}
		_, err := then(value, goja.Undefined(), vm.ToValue(func(reason goja.Value) {
			text := reason.String()
			if object := sessionsObject(vm, reason); object != nil {
				if stack := object.Get("stack"); sessionsPresent(stack) {
					text = stack.String()
				}
			}
			if runtime, ok := owner.host.api.(*Runtime); ok {
				runtime.report(&Error{Code: CodeLogicCall, Path: "sessions.binding.ctx.effect", Detail: text})
			}
		}))
		report(err)
	}
	invoke := func(cleanup goja.Callable) {
		value, err := cleanup(goja.Undefined())
		report(err)
		if err == nil {
			observe(value)
		}
	}
	face, err := newOwnedEffectFace(vm, func(cleanup goja.Callable) {
		if disposed {
			invoke(cleanup)
		} else {
			cleanups = append(cleanups, cleanup)
		}
	})
	if err != nil {
		panic(vm.NewGoError(err))
	}
	execute, _ := goja.AssertFunction(face)
	_ = generation.scope.Set("effect", func(call goja.FunctionCall) goja.Value {
		if disposed || !generation.live {
			panic(vm.NewTypeError("Session binding scope is disposed"))
		}
		value, err := execute(generation.scope, call.Arguments...)
		if err != nil {
			panic(err)
		}
		return value
	})
	controller, err := vm.New(vm.Get("AbortController"))
	if err != nil {
		panic(vm.NewGoError(err))
	}
	_ = generation.scope.Set("signal", controller.Get("signal"))
	previousCancel := generation.cancel
	generation.cancel = func() {
		if disposed {
			return
		}
		disposed = true
		previousCancel()
		wasExecuting := owner.host.executing.Swap(true)
		defer owner.host.executing.Store(wasExecuting)
		if abort, ok := goja.AssertFunction(controller.Get("abort")); ok {
			_, err := abort(controller, vm.ToValue("Session binding released"))
			report(err)
		}
		pending := cleanups
		cleanups = nil
		for index := len(pending) - 1; index >= 0; index-- {
			invoke(pending[index])
		}
	}
}
