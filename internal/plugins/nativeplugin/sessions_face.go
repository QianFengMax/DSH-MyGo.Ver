package nativeplugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/dop251/goja"
)

// sessionsVM owns every session reference, observer and request of one VM.
// Its mutable state is accessed only by the engine UI thread.
type sessionsVM struct {
	host               *gojaHost
	vm                 *goja.Runtime
	catalog            SessionsCatalog
	face               *goja.Object
	applyCtx           *goja.Object
	ctx                context.Context
	cancel             context.CancelFunc
	closed             bool
	references         map[*sessionReference]struct{}
	generations        map[string]*sessionGeneration
	foreignGenerations map[*sessionGeneration]*sessionGeneration
	subscriptions      map[*sessionSubscription]struct{}
	requests           map[*sessionRequest]struct{}
}

type sessionRequest struct {
	cancel  context.CancelFunc
	detach  func()
	settled bool
	reason  goja.Value
}

type sessionGeneration struct {
	owner       *sessionsVM
	id          string
	binding     *goja.Object
	scope       *goja.Object
	refs        map[*sessionReference]struct{}
	current     *sessionReference
	projections map[string]*goja.Object
	ctx         context.Context
	cancel      context.CancelFunc
	live        bool
	foreign     *nativeContextCapability
}

type sessionReference struct {
	owner          *sessionsVM
	generation     *sessionGeneration
	lease          SessionLease
	object         *goja.Object
	ready          *goja.Promise
	resolve        func(any) error
	reject         func(any) error
	cancel         context.CancelFunc
	detachAbort    func()
	released       bool
	settled        bool
	readySucceeded bool
}

type sessionSubscription struct {
	owner      *sessionsVM
	generation *sessionGeneration
	active     atomic.Bool
	dispose    func()
	get        func() any
	subscribe  func(func(any)) func()
	listener   goja.Callable
	revision   uint64
}

func (r *Runtime) sessionsFace(vm *goja.Runtime) goja.Value {
	host, ok := r.logic.(*gojaHost)
	if !ok || r.options.Host.Sessions == nil {
		return vm.NewObject()
	}
	if host.sessions == nil {
		ctx, cancel := context.WithCancel(context.Background())
		host.sessions = &sessionsVM{host: host, vm: vm, catalog: r.options.Host.Sessions,
			ctx: ctx, cancel: cancel, references: map[*sessionReference]struct{}{},
			generations: map[string]*sessionGeneration{}, subscriptions: map[*sessionSubscription]struct{}{}, requests: map[*sessionRequest]struct{}{}}
		host.sessions.build()
	}
	return host.sessions.face
}

func (s *sessionsVM) build() {
	vm, catalog := s.vm, s.catalog
	face := vm.NewObject()
	s.face = face
	var listSubscribe func(func(any)) func()
	listSnapshot := func() any { return catalog.List() }
	if observable, ok := catalog.(SessionsCatalogObservable); ok {
		listSnapshot = func() any { return observable.ListSnapshot() }
		listSubscribe = func(listener func(any)) func() {
			return observable.Subscribe(func() { listener(observable.ListSnapshot()) })
		}
	}
	_ = face.Set("list", s.observable(nil, listSnapshot, listSubscribe))
	_ = face.Set("searchResultLimit", 20)
	_ = face.Set("retainInfo", func(id string) goja.Value {
		var subscribe func(func(any)) func()
		if observable, ok := catalog.(SessionsRetainInfoObservable); ok {
			subscribe = func(listener func(any)) func() {
				return observable.SubscribeRetainInfo(id, func() { listener(catalog.RetainInfo(id)) })
			}
		}
		return s.observable(nil, func() any { return catalog.RetainInfo(id) }, subscribe)
	})
	_ = face.Set("retain", s.retain)
	_ = face.Set("retainAgentScope", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) == 0 {
			panic(vm.NewTypeError("retainAgentScope needs a session id"))
		}
		return s.retain(goja.FunctionCall{Arguments: []goja.Value{call.Argument(0), vm.ToValue(map[string]any{"source": "gateway", "connection": false})}})
	})
	// The upstream service passes the reference after readiness, retaining it
	// through assimilation of the callback's returned Promise.
	factory, err := vm.RunString(`(function(retain) { return function(target, options, operation) {
  var ref;
  try { ref = retain(target, options); } catch (error) { return Promise.reject(error); }
  return ref.ready.then(function(){ return operation(ref); }).then(
   function(value){ ref.release(); return value; },
   function(error){ ref.release(); throw error; });
 }; })`)
	if err != nil {
		panic(err)
	}
	createUsing, _ := goja.AssertFunction(factory)
	using, err := createUsing(goja.Undefined(), face.Get("retain"))
	if err != nil {
		panic(err)
	}
	_ = face.Set("using", using)
	_ = face.Set("create", func(call goja.FunctionCall) goja.Value {
		options := sessionsObject(vm, call.Argument(0))
		cwd, preset := sessionsStringMember(options, "cwd"), sessionsStringMember(options, "agentPreset")
		return s.async(s.ctx, nil, func(context.Context) (any, error) { return catalog.Create(cwd, preset) }, nil)
	})
	_ = face.Set("fork", func(call goja.FunctionCall) goja.Value {
		options := sessionsObject(vm, call.Argument(0))
		if options == nil {
			panic(vm.NewTypeError("fork needs an options object"))
		}
		id := sessionsStringMember(options, "sessionId")
		var seq int64
		if raw := options.Get("atSeq"); sessionsPresent(raw) {
			seq = raw.ToInteger()
		}
		return s.async(s.ctx, nil, func(context.Context) (any, error) { return catalog.Fork(id, seq) }, nil)
	})
	_ = face.Set("search", func(call goja.FunctionCall) goja.Value {
		query := strings.TrimSpace(call.Argument(0).String())
		// Accept the request-options form and the upstream direct AbortSignal form.
		signal := call.Argument(1)
		if object := sessionsObject(vm, signal); object != nil && sessionsPresent(object.Get("signal")) {
			signal = object.Get("signal")
		}
		return s.async(s.ctx, signal, func(ctx context.Context) (any, error) {
			if search, ok := catalog.(SessionsSearchContext); ok {
				return search.SearchContext(ctx, query)
			}
			return catalog.Search(query)
		}, nil)
	})
	_ = face.Set("binding", func(id string) goja.Value {
		if generation := s.generations[id]; generation != nil && generation.live {
			return generation.binding
		}
		return goja.Undefined()
	})
	_ = face.Set("scope", func(id string) goja.Value {
		if generation := s.generations[id]; generation != nil && generation.live {
			return generation.scope
		}
		return goja.Undefined()
	})
	_ = face.Set("scopeOf", func(call goja.FunctionCall) goja.Value {
		if generation := s.scopeGeneration(call.Argument(0)); generation != nil {
			return vm.ToValue(generation.id)
		}
		return goja.Undefined()
	})
	_ = face.Set("sessionOf", func(call goja.FunctionCall) goja.Value {
		if generation := s.scopeGeneration(call.Argument(0)); generation != nil {
			return generation.binding.Get("session")
		}
		return goja.Undefined()
	})
	_ = face.Set("subagentAddress", func(string) goja.Value { return goja.Undefined() })
	_ = face.Set("refresh", func() goja.Value {
		return s.async(s.ctx, nil, func(context.Context) (any, error) { return nil, nil }, nil)
	})
	_ = face.Set("refreshProjections", func(string) goja.Value {
		return s.async(s.ctx, nil, func(context.Context) (any, error) { return nil, nil }, nil)
	})
}

func (s *sessionsVM) scopeGeneration(value goja.Value) *sessionGeneration {
	for _, generation := range s.generations {
		if generation.live && generation.ctx.Err() == nil && value == generation.scope {
			return generation
		}
	}
	for _, generation := range s.foreignGenerations {
		if generation.live && generation.ctx.Err() == nil && generation.foreign.source.ctx.Err() == nil && value == generation.scope {
			return generation
		}
	}
	return nil
}

func (s *sessionsVM) retain(call goja.FunctionCall) goja.Value {
	vm := s.vm
	if s.closed {
		panic(vm.NewTypeError("Session Controller is disposed"))
	}
	id := sessionsTargetID(vm, call.Argument(0))
	if id == "" {
		panic(vm.NewTypeError("retain needs a session id"))
	}
	source, connection, facets := sessionsRetainOptions(vm, call.Argument(1))
	var signal goja.Value
	if options := sessionsObject(vm, call.Argument(1)); options != nil {
		signal = options.Get("signal")
	}
	if reason, aborted := s.abortReason(signal); aborted {
		panic(reason)
	}
	lease, err := s.catalog.Retain(id, source, connection, facets)
	if err != nil || lease == nil {
		panic(vm.NewGoError(sessionsError("ctx.sessions.retain", err)))
	}
	generation := s.generations[id]
	if generation == nil || !generation.live {
		ctx, cancel := context.WithCancel(s.ctx)
		generation = &sessionGeneration{owner: s, id: id, refs: map[*sessionReference]struct{}{}, projections: map[string]*goja.Object{}, ctx: ctx, cancel: cancel, live: true}
		s.generations[id] = generation
	}
	ctx, cancel := context.WithCancel(generation.ctx)
	ready, resolve, reject := vm.NewPromise()
	reference := &sessionReference{owner: s, generation: generation, lease: lease, object: vm.NewObject(), ready: ready, resolve: resolve, reject: reject, cancel: cancel}
	s.references[reference] = struct{}{}
	generation.refs[reference] = struct{}{}
	if generation.current == nil {
		generation.current = reference
	}
	if generation.binding == nil {
		generation.buildBinding()
	}
	_ = reference.object.Set("sessionId", id)
	_ = reference.object.DefineAccessorProperty("binding", vm.ToValue(func() goja.Value {
		if reference.released || !generation.live {
			panic(vm.NewTypeError("Session reference %q is released", id))
		}
		return generation.binding
	}), goja.Undefined(), goja.FLAG_FALSE, goja.FLAG_FALSE)
	_ = reference.object.Set("ready", ready)
	_ = reference.object.Set("release", func() { reference.release(nil) })
	// An unused readiness Promise must not create an unhandled-rejection report.
	if catch, ok := goja.AssertFunction(vm.ToValue(ready).ToObject(vm).Get("catch")); ok {
		_, _ = catch(vm.ToValue(ready), vm.ToValue(func(goja.Value) {}))
	}
	reference.detachAbort = s.watchAbort(signal, func(reason goja.Value) { reference.release(reason) })
	s.host.scheduleHostCall(func() (any, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-lease.Ready():
		}
		if readiness, ok := lease.(SessionLeaseReadiness); ok {
			return nil, readiness.Err()
		}
		return nil, nil
	}, func(_ any, err error) {
		if reference.released || reference.settled {
			return
		}
		reference.settled = true
		if reference.detachAbort != nil {
			reference.detachAbort()
			reference.detachAbort = nil
		}
		if err != nil {
			_ = reject(vm.NewGoError(err))
		} else {
			reference.readySucceeded = true
			if generation.current != reference && (generation.current == nil || !generation.current.readySucceeded) {
				generation.current = reference
				generation.rebindObservers()
			}
			_ = resolve(generation.binding)
		}
	})
	return reference.object
}

func (reference *sessionReference) release(reason goja.Value) {
	if reference.released {
		return
	}
	reference.released = true
	reference.cancel()
	if reference.detachAbort != nil {
		reference.detachAbort()
		reference.detachAbort = nil
	}
	reference.lease.Release()
	s, generation := reference.owner, reference.generation
	delete(s.references, reference)
	delete(generation.refs, reference)
	if !reference.settled {
		reference.settled = true
		if reason == nil {
			reason = s.vm.NewGoError(fmt.Errorf("Session reference %q is released", generation.id))
		}
		s.host.queueCompletion(func() { _ = reference.reject(reason) })
	}
	if len(generation.refs) == 0 {
		generation.live = false
		generation.cancel()
		delete(s.generations, generation.id)
		for subscription := range s.subscriptions {
			if subscription.generation == generation {
				subscription.stop()
			}
		}
	} else if generation.current == reference {
		generation.current = nil
		generation.lease()
		generation.rebindObservers()
	}
}

func (generation *sessionGeneration) lease() SessionLease {
	if generation.foreign != nil {
		return generation.foreign.lease(generation.owner.host, generation.ctx)
	}
	if !generation.live {
		panic(generation.owner.vm.NewTypeError("Session generation %q is released", generation.id))
	}
	if generation.current != nil && !generation.current.released {
		return generation.current.lease
	}
	var fallback *sessionReference
	for reference := range generation.refs {
		if reference.released {
			continue
		}
		if reference.readySucceeded {
			generation.current = reference
			return reference.lease
		}
		fallback = reference
	}
	if fallback != nil {
		generation.current = fallback
		return fallback.lease
	}
	panic(generation.owner.vm.NewTypeError("Session generation %q is released", generation.id))
}

func (generation *sessionGeneration) rebindObservers() {
	if generation.owner.closed {
		return
	}
	for subscription := range generation.owner.subscriptions {
		if subscription.generation == generation {
			subscription.bind(true)
		}
	}
}

func (generation *sessionGeneration) buildBinding() {
	s, vm := generation.owner, generation.owner.vm
	snapshot := func() any { return generation.lease().Snapshot() }
	subscribe := func(listener func(any)) func() {
		if observable, ok := generation.lease().(SessionLeaseSnapshots); ok {
			return observable.Subscribe(func(value map[string]any) { listener(value) })
		}
		return func() {}
	}
	session := s.observable(generation, snapshot, subscribe)
	_ = session.Set("sessionId", generation.id)
	projections := vm.NewObject()
	_ = projections.Set("faceOf", func(key string) goja.Value {
		generation.lease()
		if face := generation.projections[key]; face != nil {
			return face
		}
		source := func() SessionValueSource {
			if provider, ok := generation.lease().(SessionLeaseProjections); ok {
				return provider.Projection(key)
			}
			return nil
		}
		get := func() any {
			if value := source(); value != nil {
				return value.Snapshot()
			}
			return nil
		}
		subscribe := func(listener func(any)) func() {
			if value := source(); value != nil {
				return value.Subscribe(listener)
			}
			return func() {}
		}
		face := s.observable(generation, get, subscribe)
		generation.projections[key] = face
		return face
	})
	_ = session.Set("projections", projections)
	for _, method := range []string{"beginSubmission", "prompt", "readAttachment", "updateQueue", "cancel", "rename", "loadOlder", "consumeOlder", "loadThrough", "command"} {
		method := method
		_ = session.Set(method, func(call goja.FunctionCall) goja.Value {
			lease := generation.lease()
			operations, ok := lease.(SessionLeaseOperations)
			if !ok {
				panic(vm.NewGoError(&Error{Code: CodeServiceMissing, Path: "ctx.sessions.session." + method, Detail: "session actions are unavailable"}))
			}
			args := make([]any, len(call.Arguments))
			var signal goja.Value
			for i, value := range call.Arguments {
				if method == "prompt" && i == 2 {
					signal = value
					continue
				}
				args[i] = s.exportArgument(value, generation)
			}
			if method == "beginSubmission" || method == "consumeOlder" {
				value, err := operations.Call(generation.ctx, method, args)
				if err != nil {
					panic(vm.NewGoError(err))
				}
				return s.jsValue(value)
			}
			return s.async(generation.ctx, signal, func(ctx context.Context) (any, error) { return operations.Call(ctx, method, args) }, generation)
		})
	}
	events := s.observable(generation, func() any {
		if eventSource := generation.lease().Events(); eventSource != nil {
			return eventSource.Snapshot()
		}
		return map[string]any{"entries": []any{}, "hasMore": false, "revision": 0, "change": map[string]any{"kind": "replace", "entries": []any{}}}
	}, func(listener func(any)) func() {
		if eventSource := generation.lease().Events(); eventSource != nil {
			return eventSource.Subscribe(func(value map[string]any) { listener(value) })
		}
		return func() {}
	})
	binding := vm.NewObject()
	generation.scope = vm.NewObject()
	if s.applyCtx != nil {
		_ = generation.scope.SetPrototype(s.applyCtx)
		if runtime, ok := s.host.api.(*Runtime); ok {
			runtime.installServiceLookup(vm, generation.scope)
		}
	}
	_ = binding.Set("sessionId", generation.id)
	_ = binding.Set("session", session)
	_ = binding.Set("eventSource", events)
	_ = binding.Set("ctx", generation.scope)
	generation.binding = binding
	generation.installSessionBindingEffects()
}

// exportArgument replaces callbacks before arguments leave the UI thread.
func (s *sessionsVM) exportArgument(value goja.Value, generation *sessionGeneration) any {
	if !sessionsPresent(value) {
		return nil
	}
	if callback, ok := goja.AssertFunction(value); ok {
		return func(value any) {
			s.host.queueCompletion(func() {
				if !s.closed && generation.live {
					s.invoke(callback, value)
				}
			})
		}
	}
	if object, ok := value.(*goja.Object); ok {
		if object.ClassName() == "Array" {
			count := int(object.Get("length").ToInteger())
			result := make([]any, count)
			for i := range result {
				result[i] = s.exportArgument(object.Get(fmt.Sprint(i)), generation)
			}
			return result
		}
		if object.ClassName() == "Object" {
			result := map[string]any{}
			for _, key := range object.Keys() {
				result[key] = s.exportArgument(object.Get(key), generation)
			}
			return result
		}
	}
	if bytes, ok := value.Export().([]byte); ok {
		return append([]byte(nil), bytes...)
	}
	return value.Export()
}

func (s *sessionsVM) observable(generation *sessionGeneration, get func() any, subscribe func(func(any)) func()) *goja.Object {
	object := s.vm.NewObject()
	read := func() goja.Value {
		if generation != nil {
			generation.lease()
		}
		value := get()
		if value == nil {
			return goja.Undefined()
		}
		return s.jsValue(value)
	}
	_ = object.Set("get", read)
	_ = object.Set("getSnapshot", read)
	_ = object.Set("subscribe", func(call goja.FunctionCall) goja.Value {
		if generation != nil {
			generation.lease()
		}
		listener, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(s.vm.NewTypeError("subscribe needs a callback"))
		}
		subscription := &sessionSubscription{owner: s, generation: generation, get: get, subscribe: subscribe, listener: listener}
		subscription.active.Store(true)
		s.subscriptions[subscription] = struct{}{}
		subscription.bind(false)
		return s.vm.ToValue(subscription.stop)
	})
	return object
}

// bind transfers an observer to the current lease on the VM thread. Each
// callback captures its binding revision so queued old-source values are inert.
func (subscription *sessionSubscription) bind(notify bool) {
	if subscription.dispose != nil {
		subscription.dispose()
		subscription.dispose = nil
	}
	subscription.revision++
	revision := subscription.revision
	deliver := func(value any) {
		if !subscription.active.Load() {
			return
		}
		subscription.owner.host.queueCompletion(func() {
			s, generation := subscription.owner, subscription.generation
			if subscription.active.Load() && subscription.revision == revision && !s.closed && (generation == nil || generation.live) {
				s.invoke(subscription.listener, value)
			}
		})
	}
	if subscription.subscribe != nil {
		subscription.dispose = subscription.subscribe(deliver)
	}
	if notify {
		deliver(subscription.get())
	}
}

func (subscription *sessionSubscription) stop() {
	if !subscription.active.Swap(false) {
		return
	}
	delete(subscription.owner.subscriptions, subscription)
	if subscription.dispose != nil {
		subscription.dispose()
		subscription.dispose = nil
	}
}

func (s *sessionsVM) invoke(callback goja.Callable, value any) {
	if _, err := callback(goja.Undefined(), s.jsValue(value)); err != nil && s.host.api != nil {
		s.host.api.Log("nativeplugin: session callback failed: " + describeJSError(err))
	}
}

// async races each request against its own signal and generation lifetime.
func (s *sessionsVM) async(parent context.Context, signal goja.Value, work func(context.Context) (any, error), generation *sessionGeneration) goja.Value {
	ctx, cancel := context.WithCancel(parent)
	promise, resolve, reject := s.vm.NewPromise()
	request := &sessionRequest{cancel: cancel}
	s.requests[request] = struct{}{}
	finish := func(value any, err error) {
		if request.settled || s.closed {
			return
		}
		reason := request.reason
		if err == nil {
			err = ctx.Err()
		}
		request.stop(s)
		if reason != nil {
			_ = reject(reason)
		} else if err != nil {
			_ = reject(s.vm.NewGoError(err))
		} else {
			_ = resolve(s.jsValue(value))
		}
	}
	if reason, aborted := s.abortReason(signal); aborted {
		request.reason = reason
		cancel()
		s.host.queueCompletion(func() { finish(nil, nil) })
		return s.vm.ToValue(promise)
	}
	request.detach = s.watchAbort(signal, func(reason goja.Value) {
		request.reason = reason
		cancel()
		s.host.queueCompletion(func() { finish(nil, nil) })
	})
	s.host.scheduleHostCall(func() (any, error) {
		type result struct {
			value any
			err   error
		}
		done := make(chan result, 1)
		go func() { value, err := work(ctx); done <- result{value, err} }()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case result := <-done:
			return result.value, result.err
		}
	}, finish)
	return s.vm.ToValue(promise)
}

func (request *sessionRequest) stop(s *sessionsVM) {
	request.settled = true
	request.cancel()
	if request.detach != nil {
		request.detach()
		request.detach = nil
	}
	delete(s.requests, request)
}

// jsValue preserves attachment bytes and gives decoded JSON its JavaScript types.
func (s *sessionsVM) jsValue(value any) goja.Value {
	switch value := value.(type) {
	case json.Number:
		number, _ := value.Float64()
		return s.vm.ToValue(number)
	case []byte:
		copyOfBytes := append([]byte(nil), value...)
		array, err := s.vm.New(s.vm.Get("Uint8Array"), s.vm.ToValue(s.vm.NewArrayBuffer(copyOfBytes)))
		if err != nil {
			panic(err)
		}
		return array
	case map[string]any:
		object := s.vm.NewObject()
		for key, item := range value {
			_ = object.DefineDataProperty(key, s.jsValue(item), goja.FLAG_TRUE, goja.FLAG_TRUE, goja.FLAG_TRUE)
		}
		return object
	case []map[string]any:
		array := s.vm.NewArray()
		for index, item := range value {
			_ = array.Set(fmt.Sprint(index), s.jsValue(item))
		}
		return array
	case []any:
		array := s.vm.NewArray()
		for index, item := range value {
			_ = array.Set(fmt.Sprint(index), s.jsValue(item))
		}
		return array
	case goja.Value:
		return value
	default:
		// Typed backend snapshots follow the same JSON contract as RPC results.
		if plain, err := nativeWireValue(s.vm, value); err == nil {
			return plain
		}
		return s.vm.ToValue(value)
	}
}

func (s *sessionsVM) abortReason(signal goja.Value) (goja.Value, bool) {
	object := sessionsObject(s.vm, signal)
	if object == nil || !sessionsPresent(object.Get("aborted")) || !object.Get("aborted").ToBoolean() {
		return nil, false
	}
	reason := object.Get("reason")
	if reason == nil {
		reason = s.vm.NewGoError(context.Canceled)
	}
	return reason, true
}

// watchAbort is installed and removed on the VM thread. Abort events are VM
// events too; only their context cancellation escapes this thread.
func (s *sessionsVM) watchAbort(signal goja.Value, abort func(goja.Value)) func() {
	object := sessionsObject(s.vm, signal)
	if object == nil {
		return nil
	}
	add, ok := goja.AssertFunction(object.Get("addEventListener"))
	if !ok {
		return nil
	}
	listener := s.vm.ToValue(func() { reason, _ := s.abortReason(signal); abort(reason) })
	if _, err := add(object, s.vm.ToValue("abort"), listener); err != nil {
		panic(err)
	}
	return func() {
		if remove, ok := goja.AssertFunction(object.Get("removeEventListener")); ok {
			_, _ = remove(object, s.vm.ToValue("abort"), listener)
		}
	}
}

func (s *sessionsVM) close() {
	if s.closed {
		return
	}
	s.closed = true
	s.cancel()
	for source, generation := range s.foreignGenerations {
		generation.live = false
		generation.cancel()
		delete(s.foreignGenerations, source)
	}
	for request := range s.requests {
		request.stop(s)
	}
	for reference := range s.references {
		reference.release(nil)
	}
	for subscription := range s.subscriptions {
		subscription.stop()
	}
}

func sessionsPresent(value goja.Value) bool {
	return value != nil && !goja.IsUndefined(value) && !goja.IsNull(value)
}
func sessionsObject(vm *goja.Runtime, value goja.Value) *goja.Object {
	if !sessionsPresent(value) {
		return nil
	}
	return value.ToObject(vm)
}

func sessionsStringMember(object *goja.Object, key string) string {
	if object == nil {
		return ""
	}
	value := object.Get(key)
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return ""
	}
	return strings.TrimSpace(value.String())
}

func sessionsTargetID(vm *goja.Runtime, value goja.Value) string {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return ""
	}
	if text, ok := value.Export().(string); ok {
		return strings.TrimSpace(text)
	}
	object := value.ToObject(vm)
	if object == nil {
		return ""
	}
	for _, key := range []string{"sessionId", "id"} {
		if id := sessionsStringMember(object, key); id != "" {
			return id
		}
	}
	return ""
}

func sessionsRetainOptions(vm *goja.Runtime, value goja.Value) (string, bool, []string) {
	source, connection, facets := "plugin", true, []string(nil)
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return source, connection, facets
	}
	object := value.ToObject(vm)
	if object == nil {
		return source, connection, facets
	}
	if text := sessionsStringMember(object, "source"); text != "" {
		source = text
	}
	if raw := object.Get("connection"); raw != nil && !goja.IsUndefined(raw) && !goja.IsNull(raw) {
		connection = raw.ToBoolean()
	}
	if raw := object.Get("facets"); raw != nil {
		if exported, ok := raw.Export().(map[string]any); ok {
			for name, enabled := range exported {
				if flag, ok := enabled.(bool); ok && flag {
					facets = append(facets, name)
				}
			}
		}
	}
	return source, connection, facets
}

func sessionsError(path string, err error) error {
	if err == nil {
		return &Error{Code: CodeServiceMissing, Path: path, Detail: "session operation failed"}
	}
	return err
}

// Goja has no browser AbortController. Keep its event handlers on the same VM
// thread as plugin calls; host cancellation only observes Go contexts.
func installSessionsAbort(vm *goja.Runtime) error {
	if sessionsPresent(vm.Get("AbortController")) {
		return nil
	}
	_, err := vm.RunString(`(function(){
  class AbortSignal {
   constructor(){this.aborted=false;this.reason=undefined;this._listeners=[];this.onabort=null;}
   addEventListener(type,fn){if(type==='abort'&&typeof fn==='function'&&this._listeners.indexOf(fn)<0)this._listeners.push(fn);}
   removeEventListener(type,fn){if(type==='abort')this._listeners=this._listeners.filter(function(item){return item!==fn;});}
   throwIfAborted(){if(this.aborted)throw this.reason;}
   static abort(reason){var controller=new AbortController();controller.abort(reason);return controller.signal;}
  }
  class AbortController {
   constructor(){this.signal=new AbortSignal();}
   abort(reason){var signal=this.signal;if(signal.aborted)return;signal.aborted=true;signal.reason=reason===undefined?Object.assign(new Error('The operation was aborted'),{name:'AbortError'}):reason;var event={type:'abort',target:signal};signal._listeners.slice().forEach(function(fn){fn.call(signal,event);});if(typeof signal.onabort==='function')signal.onabort(event);}
  }
  globalThis.AbortController=AbortController;globalThis.AbortSignal=AbortSignal;
 })()`)
	if err != nil {
		return errors.New("nativeplugin: install AbortController: " + err.Error())
	}
	return nil
}
