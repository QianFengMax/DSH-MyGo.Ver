package nativeplugin

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/dop251/goja"
)

// NativeServiceFace binds a host-owned service to one Goja VM lifetime.
type NativeServiceFace interface {
	BindNativeService(binding *ServiceBinding) any
}

// ServiceBinding serializes callbacks and asynchronous settlements with one plugin VM.
type ServiceBinding struct {
	host *gojaHost
	vm   *goja.Runtime
	face goja.Value

	mu       sync.Mutex
	closed   bool
	nextTask uint64
	cancels  map[uint64]context.CancelFunc
	cleanups []func()
	// callbackInjections are the live ctx.inject(deps, callback) fibers owned
	// by this VM; callbackInjectionStack is the innermost callback being run.
	callbackInjections     []*callbackInjection
	callbackInjectionStack []*callbackInjection
}

// bindingFor returns the VM-local binding for one comparable service identity.
func (h *gojaHost) bindingFor(key any) *ServiceBinding {
	if key == nil || !reflect.TypeOf(key).Comparable() {
		return nil
	}
	get := func() *ServiceBinding {
		if h.closed || !h.started || h.vm == nil {
			return nil
		}
		if h.serviceBindings == nil {
			h.serviceBindings = make(map[any]*ServiceBinding)
		}
		binding := h.serviceBindings[key]
		if binding == nil {
			binding = &ServiceBinding{host: h, vm: h.vm, cancels: make(map[uint64]context.CancelFunc)}
			h.serviceBindings[key] = binding
		}
		return binding
	}
	if h.ownsVMExecution() {
		return get()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return get()
}

// ownerServiceBinding returns the stable binding used by owner callbacks.
func (h *gojaHost) ownerServiceBinding() *ServiceBinding {
	return h.bindingFor("owner-actions")
}

// bindServiceFace converts a host service to a VM-local JS face when it supports binding.
func (r *Runtime) bindServiceFace(vm *goja.Runtime, service any) goja.Value {
	if binder, ok := service.(NativeServiceFace); ok {
		host, ok := r.logic.(*gojaHost)
		if ok {
			if binding := host.bindingFor(service); binding != nil {
				if binding.face == nil {
					binding.face = vm.ToValue(binder.BindNativeService(binding))
				}
				return binding.face
			}
		}
	}
	return vm.ToValue(service)
}

// VM returns the VM while binding a face or running a serialized callback.
// Callers must not use it from asynchronous work.
func (b *ServiceBinding) VM() *goja.Runtime { return b.vm }

// Call runs a service callback on the VM's serialized execution lane.
func (b *ServiceBinding) Call(fn func()) error {
	if fn == nil {
		return errors.New("nativeplugin: service callback is nil")
	}
	if !b.active() {
		return errors.New("nativeplugin: service binding is closed")
	}
	return b.host.flight(func() error {
		if !b.active() || b.vm == nil || b.host.vm != b.vm {
			return errors.New("nativeplugin: service binding is closed")
		}
		fn()
		return nil
	})
}

// Async performs work away from Goja and settles its promise on the VM pump.
// Plain JSON data resolves to ordinary JS objects; live values retain identity and methods.
func (b *ServiceBinding) Async(work func(context.Context) (any, error), complete ...func(any, error)) *goja.Promise {
	if work == nil || !b.active() || b.vm == nil {
		return nil
	}
	promise, resolve, reject := b.vm.NewPromise()
	ctx, cancel := context.WithCancel(context.Background())
	id, ok := b.addTask(cancel)
	if !ok {
		cancel()
		return nil
	}
	var onComplete func(any, error)
	if len(complete) != 0 {
		onComplete = complete[0]
	}
	b.host.scheduleHostCall(func() (value any, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fmt.Errorf("nativeplugin: asynchronous service failed: %v", recovered)
			}
		}()
		return work(ctx)
	}, func(value any, err error) {
		if !b.removeTask(id) {
			return
		}
		if onComplete != nil {
			onComplete(value, err)
		}
		if err != nil {
			_ = reject(b.vm.NewGoError(err))
		} else {
			_ = resolve(serviceAsyncResult(b.vm, value))
		}
	})
	return promise
}

// Async also returns VM-local values and live handles. Only data without
// methods or function fields may use the JSON conversion shared by RPC results.
func serviceAsyncResult(vm *goja.Runtime, value any) goja.Value {
	if serviceAsyncData(reflect.ValueOf(value), make(map[serviceAsyncVisit]bool)) {
		if result, err := nativeWireValue(vm, value); err == nil {
			return result
		}
	}
	return vm.ToValue(value)
}

type serviceAsyncVisit struct {
	typ reflect.Type
	ptr uintptr
}

func serviceAsyncData(value reflect.Value, active map[serviceAsyncVisit]bool) bool {
	if !value.IsValid() {
		return true
	}
	if value.Type().NumMethod() != 0 {
		return false
	}
	switch value.Kind() {
	case reflect.Interface:
		return serviceAsyncData(value.Elem(), active)
	case reflect.Pointer, reflect.Map, reflect.Slice:
		if value.IsNil() {
			return true
		}
		visit := serviceAsyncVisit{typ: value.Type(), ptr: uintptr(value.UnsafePointer())}
		if active[visit] {
			return false
		}
		active[visit] = true
		defer delete(active, visit)
	}
	switch value.Kind() {
	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	case reflect.Pointer:
		return serviceAsyncData(value.Elem(), active)
	case reflect.Map:
		entries := value.MapRange()
		for entries.Next() {
			if !serviceAsyncData(entries.Key(), active) || !serviceAsyncData(entries.Value(), active) {
				return false
			}
		}
		return true
	case reflect.Array, reflect.Slice:
		for index := 0; index < value.Len(); index++ {
			if !serviceAsyncData(value.Index(index), active) {
				return false
			}
		}
		return true
	case reflect.Struct:
		for index := 0; index < value.NumField(); index++ {
			field := value.Type().Field(index)
			if (field.PkgPath == "" || field.Anonymous) && field.Tag.Get("json") != "-" && !serviceAsyncData(value.Field(index), active) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// Observe forwards source changes through the VM completion queue and disposes with the VM.
func (b *ServiceBinding) Observe(subscribe func(func()) func(), listener func()) func() {
	if subscribe == nil || listener == nil || !b.active() {
		return func() {}
	}
	var active atomic.Bool
	active.Store(true)
	off := subscribe(func() {
		if !active.Load() || !b.active() {
			return
		}
		b.host.queueCompletion(func() {
			if active.Load() && b.active() {
				listener()
			}
		})
	})
	var once sync.Once
	dispose := func() {
		once.Do(func() {
			active.Store(false)
			if off != nil {
				off()
			}
		})
	}
	b.OnDispose(dispose)
	return dispose
}

// OnDispose registers one cleanup owned by this VM binding.
func (b *ServiceBinding) OnDispose(cleanup func()) {
	if cleanup == nil {
		return
	}
	b.mu.Lock()
	if !b.closed {
		b.cleanups = append(b.cleanups, cleanup)
		b.mu.Unlock()
		return
	}
	b.mu.Unlock()
	cleanup()
}

func (b *ServiceBinding) active() bool {
	if b == nil || b.host == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.closed
}

func (b *ServiceBinding) addTask(cancel context.CancelFunc) (uint64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return 0, false
	}
	b.nextTask++
	id := b.nextTask
	b.cancels[id] = cancel
	return id, true
}

func (b *ServiceBinding) removeTask(id uint64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	cancel, ok := b.cancels[id]
	if !ok || b.closed {
		return false
	}
	delete(b.cancels, id)
	cancel()
	return true
}

// beginCallbackInjection enters one ctx.inject(deps, callback) callback. The
// returned function leaves it; nested callbacks form a stack so a registration
// joins the innermost fiber.
func (b *ServiceBinding) beginCallbackInjection(injection *callbackInjection) func() {
	if injection == nil {
		return func() {}
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return func() {}
	}
	b.callbackInjections = append(b.callbackInjections, injection)
	b.callbackInjectionStack = append(b.callbackInjectionStack, injection)
	b.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			for index := len(b.callbackInjectionStack) - 1; index >= 0; index-- {
				if b.callbackInjectionStack[index] == injection {
					b.callbackInjectionStack = append(b.callbackInjectionStack[:index], b.callbackInjectionStack[index+1:]...)
					break
				}
			}
		})
	}
}

// ownCallbackInjectionDispose records one registration with the innermost
// running callback. It answers false outside a callback so the face keeps its
// existing VM-lifetime cleanup.
func (b *ServiceBinding) ownCallbackInjectionDispose(dispose func()) bool {
	if dispose == nil {
		return false
	}
	b.mu.Lock()
	var active *callbackInjection
	if count := len(b.callbackInjectionStack); count != 0 {
		active = b.callbackInjectionStack[count-1]
	}
	b.mu.Unlock()
	if active == nil {
		return false
	}
	active.add(dispose)
	return true
}

func (b *ServiceBinding) forgetCallbackInjection(injection *callbackInjection) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for index := range b.callbackInjections {
		if b.callbackInjections[index] == injection {
			b.callbackInjections = append(b.callbackInjections[:index], b.callbackInjections[index+1:]...)
			return
		}
	}
}

// closeServiceBindings cancels pending work and releases VM-owned subscriptions.
func (h *gojaHost) closeServiceBindings() {
	bindings := make([]*ServiceBinding, 0, len(h.serviceBindings))
	for _, binding := range h.serviceBindings {
		bindings = append(bindings, binding)
	}
	h.serviceBindings = nil
	for _, binding := range bindings {
		binding.close()
	}
}

func (b *ServiceBinding) close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	cancels := make([]context.CancelFunc, 0, len(b.cancels))
	for _, cancel := range b.cancels {
		cancels = append(cancels, cancel)
	}
	b.cancels = nil
	cleanups := append([]func(){}, b.cleanups...)
	b.cleanups = nil
	injections := append([]*callbackInjection(nil), b.callbackInjections...)
	b.callbackInjections = nil
	b.callbackInjectionStack = nil
	b.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	for index := len(cleanups) - 1; index >= 0; index-- {
		cleanups[index]()
	}
	// A fiber whose registration path did not get an apply effect (ctx.inject
	// reached from outside apply) still releases with the VM lifetime.
	for index := len(injections) - 1; index >= 0; index-- {
		injections[index].dispose()
	}
}
