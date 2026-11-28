package nativeplugin

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/dop251/goja"
)

// inject_callback.go implements the Cordis ctx.inject(dependencies, callback)
// form next to the legacy ctx.inject(name) lookup. The legacy string form is
// answered by installServiceLookup and keeps returning the service face; this
// file owns the dependency-list form:
//
//   - every named dependency must already be served, otherwise the callback
//     stays pending and never runs (Cordis never activates an unsatisfied
//     fiber, and the runtime's service map does not change per VM);
//   - when every dependency is served the callback runs synchronously during
//     apply, exactly like the official compiled apply body;
//   - the callback argument is a child scope whose prototype is the apply ctx:
//     scope.shortcuts is the same face object as ctx.shortcuts, and the child
//     owns only its effect() (the official ui-approval block relies on this);
//   - the fiber owns every registration the callback makes. ctx.effect calls
//     on the child scope and direct scope.shortcuts.register/registerFixed
//     calls both contribute idempotent disposers, run by fiber.dispose() or by
//     the VM lifetime.

// callbackInjection is one ctx.inject(deps, callback) fiber. Its disposers run
// in reverse registration order, once, on the VM's execution lane.
type callbackInjection struct {
	runtime *Runtime
	owner   *ServiceBinding

	mu        sync.Mutex
	disposed  bool
	disposers []func()
}

// add records one disposer. A registration that arrives after disposal is
// released immediately instead of leaking into the closed VM.
func (f *callbackInjection) add(dispose func()) {
	if dispose == nil {
		return
	}
	f.mu.Lock()
	if !f.disposed {
		f.disposers = append(f.disposers, dispose)
		f.mu.Unlock()
		return
	}
	f.mu.Unlock()
	f.run(dispose)
}

func (f *callbackInjection) dispose() {
	f.mu.Lock()
	if f.disposed {
		f.mu.Unlock()
		return
	}
	f.disposed = true
	disposers := f.disposers
	f.disposers = nil
	f.mu.Unlock()
	if f.owner != nil {
		f.owner.forgetCallbackInjection(f)
	}
	for index := len(disposers) - 1; index >= 0; index-- {
		f.run(disposers[index])
	}
}

func (f *callbackInjection) run(dispose func()) {
	defer func() {
		if recovered := recover(); recovered != nil {
			f.report(fmt.Errorf("ctx.inject cleanup failed: %v", recovered))
		}
	}()
	dispose()
}

func (f *callbackInjection) report(err error) {
	if f.runtime == nil || err == nil {
		return
	}
	f.runtime.report(&Error{Code: CodeLogicCall, Path: "ctx.inject callback", Detail: err.Error()})
}

// armInjectCallback executes one ctx.inject(deps, callback) request. lookup is
// the runtime's own service resolver (the same one the legacy string form
// uses). Dependency activation also requires the existing service-presence check;
// a face can retain legacy lookup behavior without a backing host service.
func (r *Runtime) armInjectCallback(vm *goja.Runtime, ctx *goja.Object, names []string, callback goja.Callable, lookup func(string) goja.Value) goja.Value {
	handle := vm.NewObject()
	missing := make([]string, 0)
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		if !r.serviceProvided(name) || lookup(name) == nil {
			missing = append(missing, name)
		}
	}
	if len(missing) != 0 {
		// Cordis keeps the fiber pending instead of throwing: the plugin simply
		// never activates. The service map is fixed for one Runtime, so there is
		// no later availability event to wake.
		sort.Strings(missing)
		pending := vm.NewArray()
		for index, name := range missing {
			_ = pending.Set(fmt.Sprintf("%d", index), name)
		}
		_ = handle.Set("pending", true)
		_ = handle.Set("missing", pending)
		_ = handle.Set("dispose", func(goja.FunctionCall) goja.Value { return goja.Undefined() })
		return handle
	}
	_ = handle.Set("pending", false)

	fiber := &callbackInjection{runtime: r}
	if host, ok := r.logic.(*gojaHost); ok {
		fiber.owner = host.ownerServiceBinding()
	}
	// Tie the fiber to the apply lifetime through the existing apply effect
	// owner. This makes an Apply replay (and host Close, which disposes apply
	// effects first) run the fiber disposers while the VM is still alive. The
	// ServiceBinding owner is the VM-lifetime backstop for calls made outside
	// apply.
	r.ownInjectionLifetime(vm, ctx, fiber)
	_ = handle.Set("dispose", func(goja.FunctionCall) goja.Value {
		fiber.dispose()
		return goja.Undefined()
	})

	scope := vm.NewObject()
	if err := scope.SetPrototype(ctx); err != nil {
		fiber.dispose()
		panic(vm.NewGoError(&Error{Code: CodeLogicCall, Path: "ctx.inject", Detail: "cannot build the injection scope: " + err.Error()}))
	}
	effect, err := newOwnedEffectFace(vm, func(cleanup goja.Callable) {
		fiber.add(func() {
			if _, callErr := cleanup(goja.Undefined()); callErr != nil {
				fiber.report(fmt.Errorf("ctx.inject scope effect failed: %s", describeJSError(callErr)))
			}
		})
	})
	if err != nil {
		fiber.dispose()
		panic(vm.NewGoError(&Error{Code: CodeLogicCall, Path: "ctx.inject", Detail: "cannot build the injection effect owner: " + err.Error()}))
	}
	_ = scope.Set("effect", effect)

	end := func() {}
	if fiber.owner != nil {
		end = fiber.owner.beginCallbackInjection(fiber)
	}
	defer end()

	if _, callErr := callback(goja.Undefined(), scope); callErr != nil {
		// A throwing callback rolls back every registration it already made and
		// surfaces the original error as the apply failure.
		fiber.dispose()
		panic(vm.NewGoError(&Error{Code: CodeLogicCall, Path: "ctx.inject callback", Detail: describeJSError(callErr)}))
	}
	return handle
}

// ownInjectionLifetime registers one apply effect whose only job is to dispose
// the fiber. The effect body runs immediately and returns the disposer, so the
// registration happens on this call, before the callback starts.
func (r *Runtime) ownInjectionLifetime(vm *goja.Runtime, ctx *goja.Object, fiber *callbackInjection) {
	effect, ok := goja.AssertFunction(ctx.Get("effect"))
	if !ok {
		// ctx.inject is normally reached from apply, where ctx.effect exists. A
		// call from a render/handler has no apply owner; the ServiceBinding close
		// still releases the fiber with the VM.
		return
	}
	execute := vm.ToValue(func(goja.FunctionCall) goja.Value {
		return vm.ToValue(func(goja.FunctionCall) goja.Value {
			fiber.dispose()
			return goja.Undefined()
		})
	})
	if _, err := effect(ctx, execute); err != nil {
		fiber.report(fmt.Errorf("ctx.inject lifetime effect failed: %s", describeJSError(err)))
	}
}

// ownInjectionDispose is called by the registration faces. It records the
// disposer on the innermost synchronization callback only; outside one it
// reports false and the face keeps its existing VM-lifetime cleanup.
func (r *Runtime) ownInjectionDispose(dispose func()) bool {
	host, ok := r.logic.(*gojaHost)
	if !ok {
		return false
	}
	binding := host.ownerServiceBinding()
	if binding == nil {
		return false
	}
	return binding.ownCallbackInjectionDispose(dispose)
}

// injectionDependencyForm reports whether the first argument is the Cordis
// dependency declaration rather than the legacy literal service name.
func injectionDependencyForm(value goja.Value) bool {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return false
	}
	switch value.Export().(type) {
	case []string, []any, map[string]any:
		return true
	default:
		return false
	}
}

// injectionDependencyNames decodes the first argument of the Cordis form: an
// array of service names or a name -> config object (the configs are ignored,
// as this host has no per-dependency interceptor). A literal string is the
// legacy ctx.inject(name) form and is handled before this decoder.
func injectionDependencyNames(value goja.Value) ([]string, error) {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil, &Error{Code: CodeLogicCall, Path: "ctx.inject", Detail: "dependencies must be an array of service names or a name map"}
	}
	names := make([]string, 0)
	appendName := func(raw string) error {
		name := strings.TrimSpace(raw)
		if name == "" {
			return &Error{Code: CodeLogicCall, Path: "ctx.inject", Detail: "a dependency name must not be empty"}
		}
		names = append(names, name)
		return nil
	}
	switch dependencies := value.Export().(type) {
	case []string:
		for _, name := range dependencies {
			if err := appendName(name); err != nil {
				return nil, err
			}
		}
	case []any:
		for _, item := range dependencies {
			name, ok := item.(string)
			if !ok {
				return nil, &Error{Code: CodeLogicCall, Path: "ctx.inject", Detail: fmt.Sprintf("dependency %v is not a service name", item)}
			}
			if err := appendName(name); err != nil {
				return nil, err
			}
		}
	case map[string]any:
		for name := range dependencies {
			if err := appendName(name); err != nil {
				return nil, err
			}
		}
	default:
		return nil, &Error{Code: CodeLogicCall, Path: "ctx.inject", Detail: fmt.Sprintf("dependencies must be an array or name map, got %T", dependencies)}
	}
	return names, nil
}
