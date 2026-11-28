package nativeplugin

import "github.com/dop251/goja"

type uiSessionReader struct {
	sources map[*goja.Object]goja.Callable
}
type uiSessionAccessKey struct{ id, action string }

func (u *uiSessionVM) generationEffect(generation *sessionGeneration, cleanup func()) {
	if generation == nil {
		u.effect(cleanup)
		return
	}
	effect, ok := goja.AssertFunction(generation.scope.Get("effect"))
	if !ok {
		u.fail("Session binding effect owner is unavailable")
	}
	_, err := effect(generation.scope, u.binding.vm.ToValue(func() goja.Value {
		return u.binding.vm.ToValue(func() { cleanup() })
	}))
	if err != nil {
		panic(err)
	}
}
func (u *uiSessionVM) installAdapter(adapter *goja.Object) {
	vm := u.binding.vm
	u.current = u.bindingObservable(nil, func() *sessionGeneration {
		if u.closed {
			return nil
		}
		if runtime, ok := u.binding.host.api.(*Runtime); ok {
			id, _ := runtime.SessionBinding()
			return u.viewGeneration(id)
		}
		return nil
	})
	_ = adapter.Set("current", u.current)
	_ = adapter.Set("bindingSource", u.bindingSource)
	_ = adapter.Set("renderArea", func(call goja.FunctionCall) goja.Value {
		binding, props := call.Argument(0).ToObject(vm), call.Argument(1).ToObject(vm)
		if !sessionsPresent(binding.Get("key")) {
			if empty, ok := goja.AssertFunction(props.Get("empty")); ok {
				value, err := empty(goja.Undefined())
				if err != nil {
					panic(err)
				}
				return value
			}
			return goja.Null()
		}
		return props.Get("children")
	})
}
func (u *uiSessionVM) keyedProxy(owner *uiSessionVM, value goja.Value) goja.Value {
	if owner == u {
		return value
	}
	vm := u.binding.vm
	cache := map[*goja.Object]goja.Value{}
	return vm.ToValue(func(call goja.FunctionCall) goja.Value {
		var resolved goja.Value
		var failure error
		err := owner.binding.Call(func() {
			factory, ok := goja.AssertFunction(value)
			if !ok {
				return
			}
			args := []goja.Value{uiSessionCopy(u, owner, call.Argument(0))}
			if sessionsPresent(call.Argument(1)) {
				args = append(args, uiSessionCopy(u, owner, call.Argument(1)))
			}
			resolved, failure = factory(goja.Undefined(), args...)
		})
		if err != nil {
			panic(vm.NewGoError(err))
		}
		if failure != nil {
			panic(failure)
		}
		if !sessionsPresent(resolved) {
			return goja.Undefined()
		}
		object, ok := resolved.(*goja.Object)
		if !ok {
			u.fail("keyed source resolver returned a non-observable")
		}
		if cached := cache[object]; cached != nil {
			return cached
		}
		proxy := u.observableProxy(owner, resolved)
		cache[object] = proxy
		return proxy
	})
}
func (u *uiSessionVM) watchSource(value goja.Value, generation *sessionGeneration) {
	if !sessionsPresent(value) {
		return
	}
	source, ok := value.(*goja.Object)
	if !ok {
		return
	}
	if u.readers == nil {
		u.readers = map[*sessionGeneration]*uiSessionReader{}
	}
	reader := u.readers[generation]
	if reader == nil {
		reader = &uiSessionReader{sources: map[*goja.Object]goja.Callable{}}
		u.readers[generation] = reader
		u.generationEffect(generation, func() {
			delete(u.readers, generation)
			for _, off := range reader.sources {
				_, _ = off(goja.Undefined())
			}
			reader.sources = nil
		})
	}
	if _, exists := reader.sources[source]; exists {
		return
	}
	subscribe, ok := goja.AssertFunction(source.Get("subscribe"))
	if !ok {
		return
	}
	off, err := subscribe(source, u.binding.vm.ToValue(func() { u.notify() }))
	if err != nil {
		panic(err)
	}
	cleanup, ok := goja.AssertFunction(off)
	if !ok {
		u.fail("observable.subscribe must return a disposer")
	}
	reader.sources[source] = cleanup
}
func (u *uiSessionVM) keyedHook(value, defaultKey goja.Value, generation *sessionGeneration) goja.Value {
	vm := u.binding.vm
	return vm.ToValue(func(call goja.FunctionCall) goja.Value {
		factory, ok := goja.AssertFunction(value)
		if !ok {
			return goja.Undefined()
		}
		key, second := call.Argument(0), call.Argument(1)
		selector := second
		if _, isString := key.Export().(string); !isString {
			key, selector = defaultKey, key
		}
		if !sessionsPresent(key) {
			return goja.Undefined()
		}
		args := []goja.Value{key}
		if _, isMember := second.Export().(string); isMember {
			args = append(args, second)
			selector = goja.Undefined()
		}
		source, err := factory(goja.Undefined(), args...)
		if err != nil {
			panic(err)
		}
		u.watchSource(source, generation)
		return uiSessionSelect(vm, source, selector)
	})
}
func (u *uiSessionVM) accessSource(id, action string) *goja.Object {
	if u.accessSources == nil {
		u.accessSources = map[uiSessionAccessKey]*goja.Object{}
	}
	key := uiSessionAccessKey{id, action}
	if source := u.accessSources[key]; source != nil {
		return source
	}
	vm := u.binding.vm
	source := vm.NewObject()
	read := func() bool { return u.service.options.Access == nil || u.service.options.Access(id, action) }
	_ = source.Set("getSnapshot", read)
	_ = source.Set("subscribe", func(call goja.FunctionCall) goja.Value {
		listener, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			u.fail("access source needs a listener")
		}
		previous := read()
		return vm.ToValue(u.binding.Observe(u.service.subscribe, func() {
			next := read()
			if next != previous {
				previous = next
				_, _ = listener(goja.Undefined())
			}
		}))
	})
	u.accessSources[key] = source
	return source
}
