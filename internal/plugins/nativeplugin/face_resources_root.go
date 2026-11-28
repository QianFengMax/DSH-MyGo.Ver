package nativeplugin

import (
	"fmt"
	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
	"strings"
)

type rootSourceContribution struct{ hooks, keyed *goja.Object }
type rootSourceRead struct {
	source *goja.Object
	off    goja.Callable
	root   string
}

// rootSourceRegistry binds generic root observables to the existing use<Name>
// prop lowering. It belongs to a Runtime, independently of session generations.
type rootSourceRegistry struct {
	runtime       *Runtime
	vm            *goja.Runtime
	contributions []*rootSourceContribution
	reads         map[string]*rootSourceRead
	closed        bool
}

func (r *Runtime) installRootSourceMethods(vm *goja.Runtime, slots *goja.Object, apply bool) {
	if r.rootSources == nil || r.rootSources.closed || r.rootSources.vm != vm {
		registry := &rootSourceRegistry{runtime: r, vm: vm, reads: map[string]*rootSourceRead{}}
		r.rootSources = registry
		if host, ok := r.logic.(*gojaHost); ok {
			host.bindingFor(registry).OnDispose(registry.close)
		}
	}
	registry := r.rootSources
	_ = slots.Set("provideRoot", func(call goja.FunctionCall) goja.Value {
		if !apply {
			panic(vm.NewTypeError("slots.provideRoot is an apply-world registration"))
		}
		input := call.Argument(0).ToObject(vm)
		contribution := &rootSourceContribution{hooks: sessionsObject(vm, input.Get("hooks")), keyed: sessionsObject(vm, input.Get("keyedHooks"))}
		if contribution.hooks == nil && contribution.keyed == nil {
			panic(vm.NewTypeError("slots.provideRoot requires hooks or keyedHooks"))
		}
		registry.contributions = append(registry.contributions, contribution)
		r.WakeHostCall()
		active := true
		return vm.ToValue(func() {
			if !active {
				return
			}
			active = false
			for i, item := range registry.contributions {
				if item == contribution {
					registry.contributions = append(registry.contributions[:i], registry.contributions[i+1:]...)
					break
				}
			}
			registry.dropReads("")
			r.WakeHostCall()
		})
	})
}
func rootHookName(name string) string {
	if name == "" {
		return ""
	}
	return "use" + strings.ToUpper(name[:1]) + name[1:]
}

func (r *Runtime) rootSourceSeat(props map[string]any) map[string]any {
	registry := r.rootSources
	if registry == nil || registry.closed {
		return props
	}
	host, ok := r.logic.(*gojaHost)
	if !ok {
		return props
	}
	additions := map[string]any{}
	err := host.bindingFor(registry).Call(func() {
		vm := registry.vm
		// The native host owns resources even when the web resources plugin is not
		// installed. An explicit provideRoot contribution can supply the same seat.
		if service, exists := r.hostService("resources"); exists {
			face := r.bindServiceFace(vm, service)
			source := face.ToObject(vm).Get("source")
			additions["useResource"] = registry.keyedHook(source, face)
		}
		for _, contribution := range registry.contributions {
			if contribution.hooks != nil {
				for _, name := range contribution.hooks.Keys() {
					source := contribution.hooks.Get(name)
					additions[rootHookName(name)] = vm.ToValue(func(call goja.FunctionCall) goja.Value {
						registry.read(source)
						return uiSessionSelect(vm, source, call.Argument(0))
					})
				}
			}
			if contribution.keyed != nil {
				for _, name := range contribution.keyed.Keys() {
					additions[rootHookName(name)] = registry.keyedHook(contribution.keyed.Get(name), goja.Undefined())
				}
			}
		}
	})
	if err != nil {
		r.report(err)
		return props
	}
	merged := map[string]any{}
	for name, value := range props {
		merged[name] = value
	}
	for name, value := range additions {
		merged[name] = value
	}
	return merged
}
func (g *rootSourceRegistry) keyedHook(factory goja.Value, this goja.Value) goja.Value {
	return g.vm.ToValue(func(call goja.FunctionCall) goja.Value {
		resolve, ok := goja.AssertFunction(factory)
		if !ok {
			panic(g.vm.NewTypeError("root keyedHook requires a resolver"))
		}
		args := []goja.Value{call.Argument(0)}
		selector := call.Argument(1)
		if _, member := selector.Export().(string); member {
			args = append(args, selector)
			selector = goja.Undefined()
		}
		source, err := resolve(this, args...)
		if err != nil {
			panic(err)
		}
		if !sessionsPresent(source) {
			return goja.Undefined()
		}
		g.read(source)
		return uiSessionSelect(g.vm, source, selector)
	})
}
func (g *rootSourceRegistry) read(value goja.Value) {
	if g.closed {
		return
	}
	source := sessionsObject(g.vm, value)
	if source == nil {
		return
	}
	r := g.runtime
	r.mu.Lock()
	frame := r.frame
	r.mu.Unlock()
	if frame == nil {
		return
	}
	key := fmt.Sprintf("%s/root-source/%p", frame.key(""), source)
	frame.seen[key] = true
	if record := g.reads[key]; record != nil {
		return
	}
	subscribe, ok := goja.AssertFunction(source.Get("subscribe"))
	if !ok {
		panic(g.vm.NewTypeError("root source must be observable"))
	}
	off, err := subscribe(source, g.vm.ToValue(func() { r.WakeHostCall() }))
	if err != nil {
		panic(err)
	}
	cleanup, ok := goja.AssertFunction(off)
	if !ok {
		panic(g.vm.NewTypeError("observable.subscribe must return a disposer"))
	}
	g.reads[key] = &rootSourceRead{source: source, off: cleanup, root: frame.scopeRoot}
}
func (g *rootSourceRegistry) dropReads(root string) {
	for key, record := range g.reads {
		if root == "" || record.root == root {
			delete(g.reads, key)
			if _, err := record.off(goja.Undefined()); err != nil {
				g.runtime.report(err)
			}
		}
	}
}
func (g *rootSourceRegistry) close() {
	if g.closed {
		return
	}
	g.closed = true
	g.dropReads("")
	g.contributions = nil
}

// finishRootSourceFrame releases sources omitted from the actual rendered tree.
// The native node owns the remaining readers when the whole render site leaves.
func (r *Runtime) finishRootSourceFrame(frame *renderFrame) {
	registry := r.rootSources
	if registry == nil || registry.closed {
		return
	}
	host, ok := r.logic.(*gojaHost)
	if !ok {
		return
	}
	_ = host.bindingFor(registry).Call(func() {
		for key, record := range registry.reads {
			if record.root == frame.scopeRoot && !frame.seen[key] {
				delete(registry.reads, key)
				if _, err := record.off(goja.Undefined()); err != nil {
					r.report(err)
				}
			}
		}
	})
	root := frame.scopeRoot
	hasReaders := false
	_ = host.bindingFor(registry).Call(func() {
		for _, record := range registry.reads {
			if record.root == root {
				hasReaders = true
				break
			}
		}
	})
	if !hasReaders {
		return
	}
	ui.Box(frame.c).Key(fmt.Sprintf("native-root-sources/%p/%s", r, root)).Absolute().AccessHidden(true).Width(0).Height(0).OnUnmount(func() {
		_ = host.bindingFor(registry).Call(func() { registry.dropReads(root) })
	})
}
