package nativeplugin

import (
	"context"
	"fmt"

	"github.com/dop251/goja"
)

func (u *uiSessionVM) sessions() *sessionsVM {
	runtime, ok := u.binding.host.api.(*Runtime)
	if !ok {
		return nil
	}
	runtime.sessionsFace(u.binding.vm)
	return u.binding.host.sessions
}
func (u *uiSessionVM) reference(value goja.Value) *sessionReference {
	sessions := u.sessions()
	if sessions == nil {
		return nil
	}
	for reference := range sessions.references {
		if reference.object == value && !reference.released {
			return reference
		}
	}
	return nil
}
func (u *uiSessionVM) viewGeneration(id string) *sessionGeneration {
	if id == "" {
		if u.view != nil {
			u.view.release(nil)
			u.view = nil
		}
		return nil
	}
	sessions := u.sessions()
	if sessions == nil {
		return nil
	}
	if u.view != nil && u.view.generation.id != id {
		u.view.release(nil)
		u.view = nil
	}
	if u.view != nil && !u.view.released && u.view.generation.live {
		return u.view.generation
	}
	options := u.binding.vm.ToValue(map[string]any{"source": "mainView", "connection": true, "facets": map[string]any{"conversation": true}})
	value := sessions.retain(goja.FunctionCall{Arguments: []goja.Value{u.binding.vm.ToValue(id), options}})
	u.view = u.reference(value)
	if u.view == nil {
		return nil
	}
	return u.view.generation
}

func (u *uiSessionVM) bindingSource(call goja.FunctionCall) goja.Value {
	reference := u.reference(call.Argument(0))
	if reference == nil {
		if sessionsPresent(call.Argument(0)) {
			u.fail("uiSession.bindingSource needs an owned live Session reference")
		}
		if u.absent == nil {
			u.absent = u.bindingObservable(nil, func() *sessionGeneration { return nil })
		}
		return u.absent
	}
	generation := reference.generation
	if source := u.sources[generation]; source != nil {
		return source
	}
	source := u.bindingObservable(generation, func() *sessionGeneration {
		if generation.live {
			return generation
		}
		return nil
	})
	u.sources[generation] = source
	return source
}
func (u *uiSessionVM) bindingObservable(owner *sessionGeneration, resolve func() *sessionGeneration) *goja.Object {
	vm := u.binding.vm
	source := vm.NewObject()
	listeners := map[uint64]goja.Callable{}
	var next uint64
	var cached goja.Value
	current := func() goja.Value {
		value, err := u.standardBinding(resolve())
		if err != nil {
			panic(vm.NewGoError(err))
		}
		if cached != nil && uiSessionBindingsSame(cached, value) {
			return cached
		}
		cached = value
		return value
	}
	changed := func() {
		before := cached
		after := current()
		if before == after {
			return
		}
		callbacks := make([]goja.Callable, 0, len(listeners))
		for _, listener := range listeners {
			callbacks = append(callbacks, listener)
		}
		for _, listener := range callbacks {
			_, _ = listener(goja.Undefined())
		}
	}
	_ = source.Set("getSnapshot", current)
	_ = source.Set("subscribe", func(call goja.FunctionCall) goja.Value {
		listener, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(vm.NewTypeError("bindingSource.subscribe needs a listener"))
		}
		next++
		id := next
		listeners[id] = listener
		return vm.ToValue(func() { delete(listeners, id) })
	})
	stop := u.binding.Observe(u.service.subscribe, changed)
	if owner != nil {
		u.generationEffect(owner, func() { delete(u.sources, owner); changed(); stop() })
	}
	return source
}

func uiSessionBindingsSame(left, right goja.Value) bool {
	a, b := left.ToObject(nil), right.ToObject(nil)
	for _, section := range []string{"hooks", "keyedHooks", "props"} {
		x, y := a.Get(section).ToObject(nil), b.Get(section).ToObject(nil)
		keys := x.Keys()
		if len(keys) != len(y.Keys()) {
			return false
		}
		for _, key := range keys {
			if !x.Get(key).SameAs(y.Get(key)) {
				return false
			}
		}
	}
	return true
}
func (u *uiSessionVM) providerResolution(provider *uiSessionProvider, generation *sessionGeneration) (*uiSessionResolution, error) {
	if cached := provider.resolutions[generation]; cached != nil {
		return cached, nil
	}
	owner := provider.owner
	var result *uiSessionResolution
	var resultErr error
	err := owner.binding.Call(func() {
		sessions := owner.sessions()
		if sessions == nil {
			resultErr = fmt.Errorf("uiSession requires the Session Controller")
			return
		}
		local := sessions.generations[generation.id]
		var owned *sessionReference
		if local == nil || !local.live {
			value := sessions.retain(goja.FunctionCall{Arguments: []goja.Value{owner.binding.vm.ToValue(generation.id), owner.binding.vm.ToValue(map[string]any{"source": "uiSessionSource", "connection": false})}})
			owned = owner.reference(value)
			if owned == nil {
				resultErr = fmt.Errorf("uiSession could not retain source binding %q", generation.id)
				return
			}
			local = owned.generation
		}
		value, err := provider.resolve(goja.Undefined(), local.binding)
		if err != nil {
			if owned != nil {
				owned.release(nil)
			}
			resultErr = err
			return
		}
		object := sessionsObject(owner.binding.vm, value)
		if object == nil {
			resultErr = fmt.Errorf("uiSession.provide.resolve returned no binding")
			if owned != nil {
				owned.release(nil)
			}
			return
		}
		result = &uiSessionResolution{binding: local.binding, value: object}
		provider.resolutions[generation] = result
		if owned != nil {
			ref := owned
			result.stop = func() { _ = owner.binding.Call(func() { ref.release(nil) }) }
		}
		for section, names := range map[string][]string{"hooks": provider.hooks, "keyedHooks": provider.keyed} {
			members := sessionsObject(owner.binding.vm, object.Get(section))
			if len(names) > 0 && members == nil {
				resultErr = fmt.Errorf("ui-session: provide.resolve omitted %s", section)
				break
			}
			for _, name := range names {
				if section == "keyedHooks" {
					if _, ok := goja.AssertFunction(members.Get(name)); !ok {
						resultErr = fmt.Errorf("ui-session: keyedHooks.%s is not a resolver", name)
					}
					continue
				}
				member := sessionsObject(owner.binding.vm, members.Get(name))
				if member == nil {
					resultErr = fmt.Errorf("ui-session: provide.resolve omitted %s.%s", section, name)
					break
				}
				subscribe, ok := goja.AssertFunction(member.Get("subscribe"))
				if !ok {
					resultErr = fmt.Errorf("ui-session: %s.%s is not observable", section, name)
					break
				}
				off, err := subscribe(member, owner.binding.vm.ToValue(func() { owner.notify() }))
				if err != nil {
					resultErr = err
					break
				}
				if cleanup, ok := goja.AssertFunction(off); ok {
					result.subscriptions = append(result.subscriptions, func() { _ = owner.binding.Call(func() { _, _ = cleanup(goja.Undefined()) }) })
				}
			}
		}
		if resultErr != nil {
			delete(provider.resolutions, generation)
			if result.stop != nil {
				result.stop()
			}
			for _, off := range result.subscriptions {
				off()
			}
			return
		}
		context.AfterFunc(generation.ctx, func() {
			owner.binding.host.queueCompletion(func() {
				if provider.resolutions[generation] != result {
					return
				}
				delete(provider.resolutions, generation)
				if result.stop != nil {
					result.stop()
				}
				for _, off := range result.subscriptions {
					off()
				}
			})
		})
	})
	if err != nil {
		return nil, err
	}
	return result, resultErr
}

type uiSessionStandard struct {
	revision uint64
	value    goja.Value
}

func (u *uiSessionVM) standardBinding(generation *sessionGeneration) (goja.Value, error) {
	u.service.mu.Lock()
	revision := u.service.providerRevision
	u.service.mu.Unlock()
	if u.standards == nil {
		u.standards = map[*sessionGeneration]uiSessionStandard{}
	}
	if cached, ok := u.standards[generation]; ok && cached.revision == revision {
		return cached.value, nil
	}
	vm := u.binding.vm
	result := vm.NewObject()
	hooks, keyed, props := vm.NewObject(), vm.NewObject(), vm.NewObject()
	_ = result.Set("hooks", hooks)
	_ = result.Set("keyedHooks", keyed)
	_ = result.Set("props", props)
	_ = result.Set("key", goja.Undefined())
	_ = hooks.Set("session", goja.Undefined())
	_ = keyed.Set("projection", goja.Undefined())
	_ = keyed.Set("access", goja.Undefined())
	_ = props.Set("sessionId", goja.Undefined())
	if generation != nil && generation.live {
		_ = result.Set("key", generation.id)
		_ = result.Set("ctx", generation.scope)
	}
	sessions := u.sessions()
	if sessions != nil {
		_ = hooks.Set("sessions", sessions.face.Get("list"))
	}
	if generation != nil && generation.live {
		_ = props.Set("sessionId", generation.id)
		_ = hooks.Set("session", generation.binding.Get("session"))
		_ = keyed.Set("projection", generation.binding.Get("session").ToObject(vm).Get("projections").ToObject(vm).Get("faceOf"))
		_ = props.Set("useAccess", func(action string) bool {
			if u.service.options.Access == nil {
				return true
			}
			return u.service.options.Access(generation.id, action)
		})
	}
	u.service.mu.Lock()
	providers := append([]*uiSessionProvider(nil), u.service.providers...)
	u.service.mu.Unlock()
	for _, provider := range providers {
		if !provider.active {
			continue
		}
		var resolved *uiSessionResolution
		if generation != nil && generation.live {
			value, err := u.providerResolution(provider, generation)
			if err != nil {
				return nil, err
			}
			resolved = value
		}
		for _, item := range []struct {
			names   []string
			section string
			target  *goja.Object
		}{{provider.hooks, "hooks", hooks}, {provider.keyed, "keyedHooks", keyed}} {
			for _, name := range item.names {
				if resolved == nil {
					_ = item.target.Set(name, goja.Undefined())
					continue
				}
				members := resolved.value.Get(item.section).ToObject(provider.owner.binding.vm)
				member := members.Get(name)
				if item.section == "keyedHooks" {
					_ = item.target.Set(name, u.keyedProxy(provider.owner, member))
				} else {
					_ = item.target.Set(name, u.observableProxy(provider.owner, member))
				}
			}
		}
		for _, name := range provider.props {
			if resolved == nil {
				_ = props.Set(name, goja.Undefined())
				continue
			}
			members := sessionsObject(provider.owner.binding.vm, resolved.value.Get("props"))
			if members == nil {
				return nil, fmt.Errorf("ui-session: provide.resolve omitted props.%s", name)
			}
			_ = props.Set(name, uiSessionCopy(provider.owner, u, members.Get(name)))
		}
	}
	if generation != nil && generation.live && goja.IsUndefined(keyed.Get("access")) {
		_ = keyed.Set("access", vm.ToValue(func(call goja.FunctionCall) goja.Value {
			return u.accessSource(generation.id, call.Argument(0).String())
		}))
	}
	u.standards[generation] = uiSessionStandard{revision: revision, value: result}
	return result, nil
}
func (u *uiSessionVM) emptySource() *goja.Object {
	vm := u.binding.vm
	source := vm.NewObject()
	_ = source.Set("getSnapshot", func() goja.Value { return goja.Undefined() })
	_ = source.Set("subscribe", func() func() { return func() {} })
	return source
}
func (u *uiSessionVM) observableProxy(owner *uiSessionVM, value goja.Value) goja.Value {
	if owner == u {
		return value
	}
	vm := u.binding.vm
	object := value.ToObject(owner.binding.vm)
	source := vm.NewObject()
	var previous, cached goja.Value
	_ = source.Set("getSnapshot", func() goja.Value {
		var current goja.Value
		_ = owner.binding.Call(func() {
			getter, ok := goja.AssertFunction(object.Get("getSnapshot"))
			if !ok {
				current = goja.Undefined()
				return
			}
			current, _ = getter(object)
		})
		if current == nil {
			current = goja.Undefined()
		}
		if previous != nil && previous.SameAs(current) {
			return cached
		}
		previous = current
		cached = uiSessionCopy(owner, u, current)
		return cached
	})
	_ = source.Set("subscribe", func(call goja.FunctionCall) goja.Value {
		callback, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			return vm.ToValue(func() {})
		}
		var cleanup goja.Callable
		_ = owner.binding.Call(func() {
			subscribe, ok := goja.AssertFunction(object.Get("subscribe"))
			if !ok {
				return
			}
			off, _ := subscribe(object, owner.binding.vm.ToValue(func() { u.binding.host.queueCompletion(func() { _, _ = callback(goja.Undefined()) }) }))
			cleanup, _ = goja.AssertFunction(off)
		})
		return vm.ToValue(func() {
			if cleanup != nil {
				_ = owner.binding.Call(func() { _, _ = cleanup(goja.Undefined()) })
				cleanup = nil
			}
		})
	})
	return source
}
func uiSessionCopy(owner, target *uiSessionVM, value goja.Value) goja.Value {
	vm := target.binding.vm
	if value == nil || goja.IsUndefined(value) {
		return goja.Undefined()
	}
	if goja.IsNull(value) {
		return goja.Null()
	}
	if owner == target {
		return value
	}
	if function, ok := goja.AssertFunction(value); ok {
		return vm.ToValue(func(call goja.FunctionCall) goja.Value {
			var result goja.Value
			var failure error
			err := owner.binding.Call(func() {
				arguments := make([]goja.Value, len(call.Arguments))
				for index, argument := range call.Arguments {
					arguments[index] = uiSessionCopy(target, owner, argument)
				}
				result, failure = function(goja.Undefined(), arguments...)
			})
			if err != nil {
				panic(vm.NewGoError(err))
			}
			if failure != nil {
				panic(vm.NewGoError(failure))
			}
			return uiSessionCopy(owner, target, result)
		})
	}
	if promise, ok := value.Export().(*goja.Promise); ok {
		result, resolve, reject := vm.NewPromise()
		settle := func(value goja.Value, failure bool) {
			target.binding.host.queueCompletion(func() {
				if failure {
					_ = reject(uiSessionCopy(owner, target, value))
				} else {
					_ = resolve(uiSessionCopy(owner, target, value))
				}
			})
		}
		if promise.State() == goja.PromiseStateFulfilled {
			settle(promise.Result(), false)
		} else if promise.State() == goja.PromiseStateRejected {
			settle(promise.Result(), true)
		} else {
			_ = owner.binding.Call(func() {
				then, _ := goja.AssertFunction(value.ToObject(owner.binding.vm).Get("then"))
				_, _ = then(value, owner.binding.vm.ToValue(func(value goja.Value) { settle(value, false) }), owner.binding.vm.ToValue(func(value goja.Value) { settle(value, true) }))
			})
		}
		return vm.ToValue(result)
	}
	if object, ok := value.(*goja.Object); ok {
		if object.ClassName() == "Array" {
			array := vm.NewArray()
			length := object.Get("length").ToInteger()
			for index := int64(0); index < length; index++ {
				_ = array.Set(fmt.Sprint(index), uiSessionCopy(owner, target, object.Get(fmt.Sprint(index))))
			}
			return array
		}
		copy := vm.NewObject()
		for _, key := range object.Keys() {
			_ = copy.Set(key, uiSessionCopy(owner, target, object.Get(key)))
		}
		return copy
	}
	return vm.ToValue(value.Export())
}
func (s *UiSessionService) UiSessionSeat(binding *ServiceBinding, id string, root bool) (map[string]any, error) {
	owner := s.vm(binding)
	var generation *sessionGeneration
	if !root {
		generation = owner.viewGeneration(id)
	}
	return owner.standardSeat(generation)
}
func (owner *uiSessionVM) standardSeat(generation *sessionGeneration) (map[string]any, error) {
	binding := owner.binding
	standard, err := owner.standardBinding(generation)
	if err != nil {
		return nil, err
	}
	object := standard.ToObject(binding.vm)
	props := map[string]any{}
	values := object.Get("props").ToObject(binding.vm)
	for _, name := range values.Keys() {
		props[name] = values.Get(name)
	}
	for _, section := range []string{"hooks", "keyedHooks"} {
		members := object.Get(section).ToObject(binding.vm)
		for _, name := range members.Keys() {
			source := members.Get(name)
			if section == "keyedHooks" {
				props["use"+uiSessionCap(name)] = owner.keyedHook(source, object.Get("key"), generation)
			} else {
				props["use"+uiSessionCap(name)] = binding.vm.ToValue(func(call goja.FunctionCall) goja.Value {
					owner.watchSource(source, generation)
					return uiSessionSelect(binding.vm, source, call.Argument(0))
				})
			}
		}
	}
	props["useSessionStatus"] = binding.vm.ToValue(func(call goja.FunctionCall) goja.Value {
		owner.watchSource(owner.status, generation)
		return uiSessionSelect(binding.vm, owner.status, call.Argument(0))
	})
	sessions := owner.sessions()
	if sessions != nil {
		retain := binding.vm.ToValue(func(call goja.FunctionCall) goja.Value {
			get, _ := goja.AssertFunction(sessions.face.Get("retainInfo"))
			value, err := get(sessions.face, call.Argument(0))
			if err != nil {
				panic(err)
			}
			return value
		})
		props["useSessionRetainInfo"] = owner.keyedHook(retain, object.Get("key"), generation)
	}
	access := binding.vm.ToValue(func(call goja.FunctionCall) goja.Value {
		if !sessionsPresent(call.Argument(1)) {
			return goja.Undefined()
		}
		return owner.accessSource(call.Argument(0).String(), call.Argument(1).String())
	})
	props["useSessionAccess"] = owner.keyedHook(access, object.Get("key"), generation)
	return props, nil
}

func uiSessionSelect(vm *goja.Runtime, source, selector goja.Value) goja.Value {
	object := sessionsObject(vm, source)
	if object == nil {
		return goja.Undefined()
	}
	get, ok := goja.AssertFunction(object.Get("getSnapshot"))
	if !ok {
		return goja.Undefined()
	}
	value, err := get(object)
	if err != nil {
		panic(err)
	}
	if selectValue, ok := goja.AssertFunction(selector); ok {
		result, err := selectValue(goja.Undefined(), value)
		if err != nil {
			panic(err)
		}
		return result
	}
	return value
}
