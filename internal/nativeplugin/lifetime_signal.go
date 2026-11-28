package nativeplugin

import (
	"github.com/dop251/goja"
	"sync"
)

// LifetimeSignal is the live AbortSignal carried by one native tab occurrence.
type LifetimeSignal struct {
	mu        sync.Mutex
	aborted   bool
	reason    any
	next      uint64
	listeners map[uint64]func()
	faces     map[*ServiceBinding]*goja.Object
}

func NewLifetimeSignal() *LifetimeSignal { return &LifetimeSignal{listeners: map[uint64]func(){}} }
func (s *LifetimeSignal) Abort(reason any) {
	s.mu.Lock()
	if s.aborted {
		s.mu.Unlock()
		return
	}
	s.aborted = true
	s.reason = reason
	listeners := make([]func(), 0, len(s.listeners))
	for _, fn := range s.listeners {
		listeners = append(listeners, fn)
	}
	s.mu.Unlock()
	for _, fn := range listeners {
		fn()
	}
}
func (s *LifetimeSignal) snapshot() (bool, any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.aborted, s.reason
}
func (s *LifetimeSignal) subscribe(listener func()) func() {
	s.mu.Lock()
	s.next++
	id := s.next
	s.listeners[id] = listener
	s.mu.Unlock()
	return func() { s.mu.Lock(); delete(s.listeners, id); s.mu.Unlock() }
}
func (s *LifetimeSignal) BindNativeService(binding *ServiceBinding) any {
	s.mu.Lock()
	if face := s.faces[binding]; face != nil {
		s.mu.Unlock()
		return face
	}
	s.mu.Unlock()
	vm := binding.vm
	object := vm.NewObject()
	_ = object.DefineAccessorProperty("aborted", vm.ToValue(func() bool { aborted, _ := s.snapshot(); return aborted }), goja.Undefined(), goja.FLAG_TRUE, goja.FLAG_TRUE)
	var cachedReason goja.Value
	reasonValue := func() goja.Value {
		aborted, reason := s.snapshot()
		if !aborted {
			return goja.Undefined()
		}
		if cachedReason == nil {
			if reason == nil {
				value, err := vm.New(vm.Get("Error"), vm.ToValue("This operation was aborted"))
				if err != nil {
					panic(vm.NewGoError(err))
				}
				_ = value.Set("name", "AbortError")
				_ = value.Set("code", 20)
				cachedReason = value
			} else {
				cachedReason = vm.ToValue(reason)
			}
		}
		return cachedReason
	}
	_ = object.DefineAccessorProperty("reason", vm.ToValue(reasonValue), goja.Undefined(), goja.FLAG_TRUE, goja.FLAG_TRUE)
	type listenerRecord struct {
		value   goja.Value
		dispose func()
	}
	listeners := []listenerRecord{}
	_ = object.Set("onabort", goja.Null())
	binding.Observe(s.subscribe, func() {
		if callback, ok := goja.AssertFunction(object.Get("onabort")); ok {
			_, _ = callback(object, vm.ToValue(map[string]any{"type": "abort", "target": object}))
		}
	})
	_ = object.Set("addEventListener", func(call goja.FunctionCall) goja.Value {
		if call.Argument(0).String() != "abort" {
			return goja.Undefined()
		}
		value := call.Argument(1)
		callback, ok := goja.AssertFunction(value)
		if !ok {
			return goja.Undefined()
		}
		for _, record := range listeners {
			if record.value.StrictEquals(value) {
				return goja.Undefined()
			}
		}
		once := false
		if options := sessionsObject(vm, call.Argument(2)); options != nil {
			if value := options.Get("once"); sessionsPresent(value) {
				once = value.ToBoolean()
			}
		}
		var dispose func()
		dispose = binding.Observe(s.subscribe, func() {
			if once {
				dispose()
				for i, record := range listeners {
					if record.value.StrictEquals(value) {
						listeners = append(listeners[:i], listeners[i+1:]...)
						break
					}
				}
			}
			_, _ = callback(object, vm.ToValue(map[string]any{"type": "abort", "target": object}))
		})
		listeners = append(listeners, listenerRecord{value, dispose})
		return goja.Undefined()
	})
	_ = object.Set("removeEventListener", func(call goja.FunctionCall) goja.Value {
		if call.Argument(0).String() != "abort" {
			return goja.Undefined()
		}
		for i, record := range listeners {
			if record.value.StrictEquals(call.Argument(1)) {
				record.dispose()
				listeners = append(listeners[:i], listeners[i+1:]...)
				break
			}
		}
		return goja.Undefined()
	})
	_ = object.Set("throwIfAborted", func(goja.FunctionCall) goja.Value {
		if aborted, _ := s.snapshot(); aborted {
			panic(reasonValue())
		}
		return goja.Undefined()
	})
	s.mu.Lock()
	if s.faces == nil {
		s.faces = map[*ServiceBinding]*goja.Object{}
	}
	s.faces[binding] = object
	s.mu.Unlock()
	binding.OnDispose(func() { s.Abort("plugin unloaded"); s.mu.Lock(); delete(s.faces, binding); s.mu.Unlock() })
	return object
}
