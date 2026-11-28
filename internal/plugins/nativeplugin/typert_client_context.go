package nativeplugin

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/dop251/goja"
	"sync"
	"sync/atomic"
)

// TypertContextRegistry is one application's Client Context provider owner.
// Share its pointer through HostServices.Services["typertContexts"].
type TypertContextRegistry struct {
	mu      sync.Mutex
	clients map[string]*typertClientContextEntry
}

type typertClientContextEntry struct {
	adapter   *goja.Object
	binding   *ServiceBinding
	active    atomic.Bool
	done      chan struct{}
	nextOwned uint64
	owned     map[uint64]*typertContextOwned
}

func (s *TypertContextRegistry) get(key string) *typertClientContextEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.clients[key]
}
func (s *TypertContextRegistry) add(key string, entry *typertClientContextEntry) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.clients == nil {
		s.clients = map[string]*typertClientContextEntry{}
	}
	if s.clients[key] != nil {
		return false
	}
	entry.done = make(chan struct{})
	entry.active.Store(true)
	s.clients[key] = entry
	return true
}
func (s *TypertContextRegistry) remove(key string, entry *typertClientContextEntry) {
	s.mu.Lock()
	if entry.active.Swap(false) {
		close(entry.done)
	}
	if s.clients[key] == entry {
		delete(s.clients, key)
	}
	s.mu.Unlock()
	entry.disposeOwned()
}

// installTypertClientContexts installs the Client adapter registry for one apply Context.
func (r *Runtime) installTypertClientContexts(vm *goja.Runtime, ctx *goja.Object) {
	symbol := vm.Get("Symbol").ToObject(vm)
	if !sessionsPresent(symbol.Get("dispose")) {
		_ = symbol.DefineDataProperty("dispose", goja.NewSymbol("Symbol.dispose"), goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_FALSE)
	}
	registry := &TypertContextRegistry{}
	if service, ok := r.hostService("typertContexts"); ok {
		var valid bool
		registry, valid = service.(*TypertContextRegistry)
		if !valid {
			panic(vm.NewTypeError("typertContexts must be a native Context registry"))
		}
	}
	owner, ok := r.logic.(*gojaHost)
	if !ok {
		panic(vm.NewTypeError("Client Context registry requires native VM owner"))
	}
	binding := owner.ownerServiceBinding()
	closed := false
	effect, ok := goja.AssertFunction(ctx.Get("effect"))
	if !ok {
		panic(vm.NewTypeError("typert.contexts requires the apply effect owner"))
	}
	if _, err := effect(ctx, vm.ToValue(func(goja.FunctionCall) goja.Value {
		return vm.ToValue(func(goja.FunctionCall) goja.Value {
			closed = true
			return goja.Undefined()
		})
	})); err != nil {
		panic(err)
	}
	typert := vm.NewObject()
	contexts := vm.NewObject()
	_ = contexts.Set("getClient", func(call goja.FunctionCall) goja.Value {
		keyValue := call.Argument(0)
		key, ok := keyValue.Export().(string)
		if !ok || key == "" {
			panic(vm.NewTypeError("typert.contexts.getClient needs a non-empty context key"))
		}
		entry := registry.get(key)
		if entry == nil {
			return goja.Undefined()
		}
		if entry.binding == binding {
			return entry.adapter
		}
		return r.foreignContextAdapter(vm, owner, entry)
	})
	_ = contexts.Set("registerClient", func(call goja.FunctionCall) goja.Value {
		if closed {
			panic(vm.NewTypeError("typert.contexts owner is disposed"))
		}
		keyValue := call.Argument(0)
		key, ok := keyValue.Export().(string)
		if !ok || key == "" {
			panic(vm.NewTypeError("typert.contexts.registerClient needs a non-empty context key"))
		}
		adapter, ok := call.Argument(1).(*goja.Object)
		if !ok {
			panic(vm.NewTypeError("typert.contexts.registerClient needs an adapter object"))
		}
		if _, ok := goja.AssertFunction(adapter.Get("identity")); !ok {
			panic(vm.NewTypeError("typert.contexts.registerClient adapter.identity must be a function"))
		}
		if _, ok := goja.AssertFunction(adapter.Get("resolve")); !ok {
			panic(vm.NewTypeError("typert.contexts.registerClient adapter.resolve must be a function"))
		}
		entry := &typertClientContextEntry{adapter: adapter, binding: binding}
		if !registry.add(key, entry) {
			panic(vm.NewTypeError("typert.contexts.registerClient adapter already registered: %s", key))
		}
		active := true
		dispose := func(goja.FunctionCall) goja.Value {
			if active {
				active = false
				registry.remove(key, entry)
			}
			return goja.Undefined()
		}
		cleanup := vm.ToValue(dispose)
		execute := vm.ToValue(func(goja.FunctionCall) goja.Value { return cleanup })
		if _, err := effect(ctx, execute, vm.ToValue("typert.contexts.register("+key+")")); err != nil {
			dispose(goja.FunctionCall{})
			panic(err)
		}
		return cleanup
	})
	_ = typert.Set("contexts", contexts)
	_ = ctx.Set("typert", typert)
	if host, ok := r.logic.(*gojaHost); ok && host.sessions != nil {
		host.sessions.applyCtx = ctx
		for _, generation := range host.sessions.generations {
			if generation.live {
				_ = generation.scope.SetPrototype(ctx)
				r.installServiceLookup(vm, generation.scope)
			}
		}
	}
}

// contextIdentityWork captures native scope provenance on the caller lane. The work
// must run off that lane; it serializes only the provider VM and returns wire data.
func (r *Runtime) contextIdentityWork(vm *goja.Runtime, callerCtx *goja.Object, name string, lifetimes ...context.Context) (func() (any, error), error) {
	ctx := context.Background()
	if len(lifetimes) > 0 {
		ctx = lifetimes[0]
	}
	caller, ok := r.logic.(*gojaHost)
	if !ok || caller.sessions == nil {
		return nil, fmt.Errorf("Context %s has no native scope", name)
	}
	generation := caller.sessions.scopeGeneration(callerCtx)
	if generation == nil {
		return nil, fmt.Errorf("Context %s requires a live native scope", name)
	}
	sessionID := generation.id
	scopeDone := generation.ctx.Done()
	service, ok := r.hostService("typertContexts")
	if !ok {
		return nil, fmt.Errorf("Context %s has no shared native registry", name)
	}
	registry, ok := service.(*TypertContextRegistry)
	if !ok {
		return nil, fmt.Errorf("invalid native Context registry")
	}
	entry := registry.get(name)
	if entry == nil {
		return nil, fmt.Errorf("Context %s has no Client adapter", name)
	}
	return func() (any, error) {
		host := entry.binding.host
		type outcome struct {
			value any
			err   error
		}
		result := make(chan outcome, 1)
		host.queueCompletion(func() {
			value, err := func() (any, error) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-caller.closedCh:
					return nil, fmt.Errorf("Context caller closed")
				case <-scopeDone:
					return nil, fmt.Errorf("Context scope released")
				default:
				}
				if host.closed || !entry.active.Load() {
					return nil, fmt.Errorf("Context %s provider disposed", name)
				}
				sessions := host.sessions
				if sessions == nil {
					return nil, fmt.Errorf("Context provider has no native Session owner")
				}
				refValue := sessions.retain(goja.FunctionCall{Arguments: []goja.Value{host.vm.ToValue(sessionID), host.vm.ToValue(map[string]any{"source": "gateway", "connection": false})}})
				var reference *sessionReference
				for candidate := range sessions.references {
					if candidate.object == refValue {
						reference = candidate
						break
					}
				}
				if reference == nil {
					return nil, fmt.Errorf("native Context projection retention failed")
				}
				defer reference.release(nil)
				identity, ok := goja.AssertFunction(entry.adapter.Get("identity"))
				if !ok {
					return nil, fmt.Errorf("Context adapter identity unavailable")
				}
				value, err := identity(entry.adapter, reference.generation.scope)
				if err != nil {
					return nil, err
				}
				if !sessionsPresent(value) {
					return nil, fmt.Errorf("Context %s identity unavailable", name)
				}
				// Identity is a wire value; serializing it prevents capabilities escaping its VM.
				raw, err := json.Marshal(exportValue(value))
				if err != nil {
					return nil, err
				}
				var wire any
				if err = json.Unmarshal(raw, &wire); err != nil {
					return nil, err
				}
				return wire, nil
			}()
			result <- outcome{value, err}
		})
		select {
		case reply := <-result:
			return reply.value, reply.err
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-entry.done:
			return nil, fmt.Errorf("Context %s provider withdrawn", name)
		case <-host.closedCh:
			return nil, fmt.Errorf("Context %s provider closed", name)
		case <-scopeDone:
			return nil, fmt.Errorf("Context %s scope released", name)
		case <-caller.closedCh:
			return nil, fmt.Errorf("Context %s caller closed", name)
		}
	}, nil
}
