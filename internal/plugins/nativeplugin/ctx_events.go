package nativeplugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/dop251/goja"
)

// EventPublisher connects plugin VM contexts to the desktop instance's events.
// Emit queues ordered notifications without waiting for UI callbacks; Publish
// waits until every subscribed listener has settled.
type EventPublisher interface {
	Subscribe(name string, listener func(context.Context, []any) error) func()
	Publish(ctx context.Context, name string, args ...any) error
	Emit(name string, args ...any)
}

var errEventPublisherClosed = errors.New("nativeplugin: event publisher is closed")

type eventSubscription struct {
	id       uint64
	name     string
	listener func(context.Context, []any) error
	active   atomic.Bool
}

type queuedEvent struct {
	name string
	args []any
}

type eventDispatchModeKey struct{}

type eventDispatchMode uint8

const eventDispatchEmit eventDispatchMode = 1

type vmEventPayload struct {
	owner         *goja.Runtime
	reference     goja.Value
	projection    any
	projectionErr string
}

// EventHub owns subscriptions shared by the plugins in one desktop instance.
type EventHub struct {
	mu            sync.Mutex
	subscriptions map[uint64]*eventSubscription
	nextID        uint64
	closed        bool
	closeCtx      context.Context
	cancel        context.CancelFunc
	emits         []queuedEvent
	draining      bool
}

// NewEventPublisher creates one event publisher for a desktop application instance.
func NewEventPublisher() *EventHub {
	ctx, cancel := context.WithCancel(context.Background())
	return &EventHub{subscriptions: make(map[uint64]*eventSubscription), closeCtx: ctx, cancel: cancel}
}

// Subscribe registers a listener and returns an idempotent disposer.
func (h *EventHub) Subscribe(name string, listener func(context.Context, []any) error) func() {
	name = strings.TrimSpace(name)
	if h == nil || name == "" || listener == nil {
		return func() {}
	}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return func() {}
	}
	h.nextID++
	subscription := &eventSubscription{id: h.nextID, name: name, listener: listener}
	subscription.active.Store(true)
	h.subscriptions[subscription.id] = subscription
	h.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			subscription.active.Store(false)
			h.mu.Lock()
			delete(h.subscriptions, subscription.id)
			h.mu.Unlock()
		})
	}
}

// Publish invokes every listener and waits for all of them, returning the first
// listener error after the complete listener set has settled.
func (h *EventHub) Publish(ctx context.Context, name string, args ...any) error {
	if h == nil {
		return errEventPublisherClosed
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("nativeplugin: event name is empty")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	h.mu.Lock()
	closed := h.closed
	h.mu.Unlock()
	if closed {
		return errEventPublisherClosed
	}
	publishCtx, cancel := context.WithCancel(ctx)
	stopClose := context.AfterFunc(h.closeCtx, cancel)
	defer func() {
		stopClose()
		cancel()
	}()
	if err := publishCtx.Err(); err != nil {
		return err
	}
	listeners, err := h.listeners(name)
	if err != nil {
		return err
	}
	if len(listeners) == 0 {
		return nil
	}
	payload := append([]any(nil), args...)
	results := make(chan error, len(listeners))
	for _, subscription := range listeners {
		go func(subscription *eventSubscription) {
			if !subscription.active.Load() {
				results <- nil
				return
			}
			var listenerErr error
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						listenerErr = fmt.Errorf("nativeplugin: event listener panicked: %v", recovered)
					}
				}()
				listenerErr = subscription.listener(publishCtx, append([]any(nil), payload...))
			}()
			results <- listenerErr
		}(subscription)
	}
	var firstErr error
	for range listeners {
		select {
		case listenerErr := <-results:
			if firstErr == nil && listenerErr != nil {
				firstErr = listenerErr
			}
		case <-publishCtx.Done():
			return publishCtx.Err()
		}
	}
	return firstErr
}

func (h *EventHub) listeners(name string) ([]*eventSubscription, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, errEventPublisherClosed
	}
	listeners := make([]*eventSubscription, 0)
	for _, subscription := range h.subscriptions {
		if subscription.name == name && subscription.active.Load() {
			listeners = append(listeners, subscription)
		}
	}
	sort.Slice(listeners, func(left, right int) bool { return listeners[left].id < listeners[right].id })
	return listeners, nil
}

// Emit schedules one ordered notification without waiting for async listeners.
func (h *EventHub) Emit(name string, args ...any) {
	if h == nil {
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.emits = append(h.emits, queuedEvent{name: name, args: append([]any(nil), args...)})
	if h.draining {
		h.mu.Unlock()
		return
	}
	h.draining = true
	h.mu.Unlock()
	go h.drainEmits()
}

func (h *EventHub) drainEmits() {
	for {
		h.mu.Lock()
		if h.closed || len(h.emits) == 0 {
			h.emits = nil
			h.draining = false
			h.mu.Unlock()
			return
		}
		event := h.emits[0]
		h.emits[0] = queuedEvent{}
		h.emits = h.emits[1:]
		h.mu.Unlock()
		h.emitNow(event.name, event.args...)
	}
}

func (h *EventHub) emitNow(name string, args ...any) {
	ctx, cancel := context.WithCancel(context.Background())
	stopClose := context.AfterFunc(h.closeCtx, cancel)
	defer func() {
		stopClose()
		cancel()
	}()
	ctx = context.WithValue(ctx, eventDispatchModeKey{}, eventDispatchEmit)
	listeners, err := h.listeners(name)
	if err != nil {
		return
	}
	for _, subscription := range listeners {
		if !subscription.active.Load() {
			continue
		}
		func() {
			defer func() { _ = recover() }()
			_ = subscription.listener(ctx, append([]any(nil), args...))
		}()
	}
}

// Close stops queued publication and cancels listeners currently awaiting work.
func (h *EventHub) Close() {
	if h == nil {
		return
	}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	h.subscriptions = nil
	h.emits = nil
	h.mu.Unlock()
	h.cancel()
}

func (r *Runtime) installEventFaces(vm *goja.Runtime, ctx *goja.Object) {
	publisher := r.options.Host.Events
	if publisher == nil {
		return
	}
	host, ok := r.logic.(*gojaHost)
	if !ok {
		return
	}
	binding := host.bindingFor("event-context")
	if binding == nil {
		return
	}
	_ = ctx.Set("on", func(call goja.FunctionCall) goja.Value {
		name := strings.TrimSpace(call.Argument(0).String())
		if name == "" {
			panic(vm.NewTypeError("ctx.on needs an event name"))
		}
		listener, ok := goja.AssertFunction(call.Argument(1))
		if !ok {
			panic(vm.NewTypeError("ctx.on needs a listener function"))
		}
		lifetime, cancelLifetime := context.WithCancel(context.Background())
		off := publisher.Subscribe(name, func(ctx context.Context, args []any) error {
			callCtx, cancel := eventCallContext(ctx, lifetime)
			defer cancel()
			return binding.invokeEvent(callCtx, listener, args)
		})
		var once sync.Once
		dispose := func() {
			once.Do(func() {
				cancelLifetime()
				off()
			})
		}
		binding.OnDispose(dispose)
		return vm.ToValue(dispose)
	})
	_ = ctx.Set("emit", func(call goja.FunctionCall) goja.Value {
		name, args := eventArguments(vm, call)
		if name == "" {
			panic(vm.NewTypeError("ctx.emit needs an event name"))
		}
		publisher.Emit(name, args...)
		return goja.Undefined()
	})
	_ = ctx.Set("parallel", func(call goja.FunctionCall) goja.Value {
		name, args := eventArguments(vm, call)
		if name == "" {
			panic(vm.NewTypeError("ctx.parallel needs an event name"))
		}
		return vm.ToValue(eventParallel(vm, binding, publisher, name, args))
	})
}

func eventProjection(vm *goja.Runtime, value goja.Value) (any, string) {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil, ""
	}
	jsonValue := vm.Get("JSON")
	if jsonValue == nil || goja.IsUndefined(jsonValue) || goja.IsNull(jsonValue) {
		return nil, "JSON is unavailable in the source VM"
	}
	stringify, ok := goja.AssertFunction(jsonValue.ToObject(vm).Get("stringify"))
	if !ok {
		return nil, "JSON.stringify is unavailable in the source VM"
	}
	serialized, err := stringify(jsonValue, value)
	if err != nil {
		return nil, err.Error()
	}
	if serialized == nil || goja.IsUndefined(serialized) || goja.IsNull(serialized) {
		return nil, "event value has no JSON projection"
	}
	var projection any
	if err := json.Unmarshal([]byte(serialized.String()), &projection); err != nil {
		return nil, err.Error()
	}
	return projection, ""
}

func eventArguments(vm *goja.Runtime, call goja.FunctionCall) (string, []any) {
	if len(call.Arguments) == 0 {
		return "", nil
	}
	args := make([]any, len(call.Arguments)-1)
	for index, value := range call.Arguments[1:] {
		projection, projectionErr := eventProjection(vm, value)
		args[index] = vmEventPayload{owner: vm, reference: value, projection: projection, projectionErr: projectionErr}
	}
	return strings.TrimSpace(call.Argument(0).String()), args
}

func eventCallContext(ctx, lifetime context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	callCtx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(lifetime, cancel)
	return callCtx, func() {
		stop()
		cancel()
	}
}

func eventParallel(vm *goja.Runtime, binding *ServiceBinding, publisher EventPublisher, name string, args []any) *goja.Promise {
	promise, resolve, reject := vm.NewPromise()
	var once sync.Once
	settle := func(value any, err error) {
		once.Do(func() {
			if err != nil {
				_ = reject(vm.NewGoError(err))
				return
			}
			_ = resolve(serviceAsyncResult(vm, value))
		})
	}
	binding.OnDispose(func() { settle(nil, context.Canceled) })
	work := func(ctx context.Context) (any, error) {
		return nil, publisher.Publish(ctx, name, args...)
	}
	if binding.Async(work, settle) == nil {
		settle(nil, errors.New("nativeplugin: event binding is closed"))
	}
	return promise
}

func (b *ServiceBinding) invokeEvent(ctx context.Context, listener goja.Callable, args []any) error {
	if !b.active() {
		return errors.New("nativeplugin: event binding is closed")
	}
	result := make(chan error, 1)
	b.host.queueCompletion(func() {
		var callErr error
		defer func() {
			if recovered := recover(); recovered != nil {
				callErr = fmt.Errorf("nativeplugin: event callback failed: %v", recovered)
				result <- callErr
			}
		}()
		if err := ctx.Err(); err != nil {
			result <- err
			return
		}
		if !b.active() || b.host.vm != b.vm {
			result <- errors.New("nativeplugin: event binding is closed")
			return
		}
		values := make([]goja.Value, len(args))
		for index, arg := range args {
			value, err := b.host.eventValue(b.vm, arg)
			if err != nil {
				result <- err
				return
			}
			values[index] = value
		}
		value, err := listener(goja.Undefined(), values...)
		if err != nil {
			result <- err
			return
		}
		emitMode, _ := ctx.Value(eventDispatchModeKey{}).(eventDispatchMode)
		if emitMode == eventDispatchEmit || !awaitEventPromise(b.vm, value, result) {
			result <- nil
		}
	})
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *gojaHost) eventValue(vm *goja.Runtime, value any) (goja.Value, error) {
	if payload, ok := value.(vmEventPayload); ok {
		if payload.owner == vm {
			return payload.reference, nil
		}
		if payload.projectionErr != "" {
			return nil, fmt.Errorf("nativeplugin: event payload cannot be projected: %s", payload.projectionErr)
		}
		return nativeWireValue(vm, payload.projection)
	}
	if service, ok := value.(NativeServiceFace); ok {
		runtime, ok := h.api.(*Runtime)
		if !ok {
			return nil, errors.New("nativeplugin: event service cannot bind to this logic host")
		}
		return runtime.bindServiceFace(vm, service), nil
	}
	return nativeWireValue(vm, value)
}

func awaitEventPromise(vm *goja.Runtime, value goja.Value, result chan<- error) bool {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return false
	}
	if _, ok := value.Export().(*goja.Promise); !ok {
		return false
	}
	var once sync.Once
	settle := func(err error) {
		once.Do(func() { result <- err })
	}
	then, ok := goja.AssertFunction(value.ToObject(vm).Get("then"))
	if !ok {
		settle(errors.New("nativeplugin: event listener promise has no then method"))
		return true
	}
	fulfilled := vm.ToValue(func(goja.FunctionCall) goja.Value {
		settle(nil)
		return goja.Undefined()
	})
	rejected := vm.ToValue(func(call goja.FunctionCall) goja.Value {
		message := "event listener rejected"
		if reason := call.Argument(0); reason != nil && !goja.IsUndefined(reason) {
			message = reason.String()
		}
		settle(fmt.Errorf("nativeplugin: event listener rejected: %s", message))
		return goja.Undefined()
	})
	if _, err := then(value, fulfilled, rejected); err != nil {
		settle(err)
	}
	return true
}
