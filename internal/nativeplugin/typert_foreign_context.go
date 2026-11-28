package nativeplugin

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dop251/goja"
)

// nativeContextCapability identifies an existing native generation, never a
// foreign JavaScript value. The source is inspected only on its VM owner lane.
type nativeContextCapability struct{ source *sessionGeneration }

func contextCapability(generation *sessionGeneration) *nativeContextCapability {
	if generation.foreign != nil {
		return generation.foreign
	}
	return &nativeContextCapability{source: generation}
}

func (capability *nativeContextCapability) lease(caller *gojaHost, lifetime context.Context) SessionLease {
	var lease SessionLease
	err := caller.withForeignVM(capability.source.owner.host, func() error {
		if lifetime.Err() != nil || capability.source.ctx.Err() != nil || !capability.source.live {
			return fmt.Errorf("native Context generation released")
		}
		lease = capability.source.lease()
		return nil
	})
	if err != nil {
		panic(caller.vm.NewTypeError("%s", err))
	}
	return lease
}

func (s *sessionsVM) projectContext(capability *nativeContextCapability) *sessionGeneration {
	source := capability.source
	if source.owner == s {
		return source
	}
	if existing := s.foreignGenerations[source]; existing != nil && existing.live && existing.ctx.Err() == nil {
		return existing
	}
	lifetime, cancel := context.WithCancel(s.ctx)
	generation := &sessionGeneration{owner: s, id: source.id, ctx: lifetime, cancel: cancel, live: true, foreign: capability, refs: map[*sessionReference]struct{}{}, projections: map[string]*goja.Object{}}
	if s.foreignGenerations == nil {
		s.foreignGenerations = map[*sessionGeneration]*sessionGeneration{}
	}
	s.foreignGenerations[source] = generation
	generation.buildBinding()
	stop := context.AfterFunc(source.ctx, func() { s.host.queueCompletion(func() { s.discardContextProjection(source, generation) }) })
	priorCancel := generation.cancel
	generation.cancel = func() { stop(); priorCancel() }
	return generation
}

func (s *sessionsVM) discardContextProjection(source, generation *sessionGeneration) {
	if !generation.live {
		return
	}
	generation.live = false
	generation.cancel()
	if s.foreignGenerations[source] == generation {
		delete(s.foreignGenerations, source)
	}
	for subscription := range s.subscriptions {
		if subscription.generation == generation {
			subscription.stop()
		}
	}
}

type typertContextOwned struct {
	object  *goja.Object
	dispose goja.Callable
}

func (entry *typertClientContextEntry) releaseOwned(ticket uint64) error {
	owned := entry.owned[ticket]
	if owned == nil {
		return nil
	}
	delete(entry.owned, ticket)
	_, err := owned.dispose(owned.object)
	if err != nil {
		return fmt.Errorf("Context owned release: %s", describeJSError(err))
	}
	return nil
}

func (entry *typertClientContextEntry) disposeOwned() {
	for ticket := range entry.owned {
		if err := entry.releaseOwned(ticket); err != nil && entry.binding.host.api != nil {
			entry.binding.host.api.Log(err.Error())
		}
	}
}

func contextSymbol(vm *goja.Runtime, name string) *goja.Symbol {
	symbol := vm.Get("Symbol").ToObject(vm)
	if name == "dispose" {
		value, _ := symbol.Get(name).(*goja.Symbol)
		return value
	}
	function, _ := goja.AssertFunction(symbol.Get("for"))
	value, err := function(symbol, vm.ToValue(name))
	if err != nil {
		panic(err)
	}
	result, _ := value.(*goja.Symbol)
	return result
}

func contextWire(value goja.Value) ([]byte, bool, error) {
	if value == nil || goja.IsUndefined(value) {
		return nil, false, nil
	}
	raw, err := json.Marshal(exportValue(value))
	if err != nil {
		return nil, false, fmt.Errorf("Context identity is not a wire value: %s", err)
	}
	return raw, true, nil
}

func localContextWire(vm *goja.Runtime, raw []byte, present bool) goja.Value {
	if !present {
		return goja.Undefined()
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		panic(vm.NewTypeError("Context wire decode: %s", err))
	}
	result, err := nativeWireValue(vm, value)
	if err != nil {
		panic(vm.NewTypeError("Context wire decode: %s", err))
	}
	return result
}

func (r *Runtime) foreignContextAdapter(vm *goja.Runtime, caller *gojaHost, entry *typertClientContextEntry) goja.Value {
	face := vm.NewObject()
	provider := entry.binding.host
	require := func() error {
		if !entry.active.Load() {
			return fmt.Errorf("Context provider disposed")
		}
		return nil
	}
	fail := func(err error) {
		if err != nil {
			panic(vm.NewTypeError("%s", err))
		}
	}
	_ = face.Set("identity", func(call goja.FunctionCall) goja.Value {
		if !caller.ownsVMExecution() {
			panic(vm.NewTypeError("Context identity requires current VM owner authority"))
		}
		if caller.sessions == nil {
			return goja.Undefined()
		}
		generation := caller.sessions.scopeGeneration(call.Argument(0))
		if generation == nil {
			return goja.Undefined()
		}
		capability := contextCapability(generation)
		var raw []byte
		var present bool
		err := caller.withForeignVM(provider, func() error {
			if err := require(); err != nil {
				return err
			}
			if provider.sessions == nil || capability.source.ctx.Err() != nil {
				return fmt.Errorf("native Context generation released")
			}
			existing := provider.sessions.foreignGenerations[capability.source]
			projected := provider.sessions.projectContext(capability)
			// A temporary native representation carries no additional retained lease.
			temporary := projected.foreign != nil && existing == nil
			if temporary {
				defer provider.sessions.discardContextProjection(capability.source, projected)
			}
			identity, ok := goja.AssertFunction(entry.adapter.Get("identity"))
			if !ok {
				return fmt.Errorf("Context adapter identity unavailable")
			}
			value, err := identity(entry.adapter, projected.scope)
			if err != nil {
				return fmt.Errorf("Context identity: %s", describeJSError(err))
			}
			raw, present, err = contextWire(value)
			return err
		})
		fail(err)
		return localContextWire(vm, raw, present)
	})
	_ = face.Set("resolve", func(call goja.FunctionCall) goja.Value {
		if !caller.ownsVMExecution() {
			panic(vm.NewTypeError("Context resolve requires current VM owner authority"))
		}
		if caller.sessions == nil {
			panic(vm.NewTypeError("Context caller has no native session capability owner"))
		}
		raw, present, err := contextWire(call.Argument(0))
		fail(err)
		if !present {
			panic(vm.NewTypeError("Context resolve needs a wire identity"))
		}
		var capability *nativeContextCapability
		var owned bool
		var ticket uint64
		err = caller.withForeignVM(provider, func() error {
			if err := require(); err != nil {
				return err
			}
			if provider.sessions == nil {
				return fmt.Errorf("Context provider has no native session capability owner")
			}
			resolve, ok := goja.AssertFunction(entry.adapter.Get("resolve"))
			if !ok {
				return fmt.Errorf("Context adapter resolve unavailable")
			}
			value, err := resolve(entry.adapter, localContextWire(provider.vm, raw, true))
			if err != nil {
				return fmt.Errorf("Context resolve: %s", describeJSError(err))
			}
			if !sessionsPresent(value) {
				return nil
			}
			payload := value
			var ownedValue *typertContextOwned
			if object, ok := value.(*goja.Object); ok && sessionsPresent(object.GetSymbol(contextSymbol(provider.vm, "dsh.typert.owned-value"))) && object.GetSymbol(contextSymbol(provider.vm, "dsh.typert.owned-value")).ToBoolean() {
				dispose, ok := goja.AssertFunction(object.GetSymbol(contextSymbol(provider.vm, "dispose")))
				if !ok {
					return fmt.Errorf("Context owned value has no synchronous disposer")
				}
				ownedValue = &typertContextOwned{object: object, dispose: dispose}
				payload = object.Get("value")
			}
			accepted := false
			defer func() {
				if !accepted && ownedValue != nil {
					_, _ = ownedValue.dispose(ownedValue.object)
				}
			}()
			generation := provider.sessions.scopeGeneration(payload)
			if generation == nil {
				return fmt.Errorf("Context resolve returned an unrepresentable Context; a live native session scope is required")
			}
			capability = contextCapability(generation)
			if ownedValue != nil {
				if entry.owned == nil {
					entry.owned = map[uint64]*typertContextOwned{}
				}
				entry.nextOwned++
				ticket = entry.nextOwned
				entry.owned[ticket] = ownedValue
				owned = true
			}
			accepted = true
			return nil
		})
		fail(err)
		if capability == nil {
			return goja.Undefined()
		}
		if caller.sessions == nil {
			panic(vm.NewTypeError("Context caller has no native session capability owner"))
		}
		generation := caller.sessions.projectContext(capability)
		if !owned {
			return generation.scope
		}
		object := vm.NewObject()
		_ = object.SetSymbol(contextSymbol(vm, "dsh.typert.owned-value"), true)
		_ = object.Set("value", generation.scope)
		active := true
		dispose := func() {
			if !active {
				return
			}
			active = false
			if err := caller.withForeignVM(provider, func() error { return entry.releaseOwned(ticket) }); err != nil {
				// A busy owner cannot be synchronously entered during another execution.
				// Queue only cleanup; never block the UI waiting for its own next pump.
				provider.queueCompletion(func() {
					if err := entry.releaseOwned(ticket); err != nil && provider.api != nil {
						provider.api.Log(err.Error())
					}
				})
			}
		}
		_ = object.SetSymbol(contextSymbol(vm, "dispose"), dispose)
		caller.ownerServiceBinding().OnDispose(dispose)
		return object
	})
	return face
}
