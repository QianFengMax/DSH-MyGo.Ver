package app

import (
	"encoding/json"
	"sync"
	"time"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/dop251/goja"
)

// nativeAccountUIService projects the existing desktop account owner without another stream.
type nativeAccountUIService struct {
	owner   *desktop
	mu      sync.Mutex
	current *nativeAccountSnapshot
}

type nativeAccountView struct {
	raw    string
	mu     sync.Mutex
	values map[*goja.Runtime]goja.Value
}

type nativeAccountSnapshot struct {
	view   *nativeAccountView
	raw    string
	failed bool
	mu     sync.Mutex
	values map[*goja.Runtime]goja.Value
}

func (a *desktop) nativePublicEvents() nativeplugin.EventPublisher {
	if a.nativePlugins.Events == nil {
		a.nativePlugins.Events = nativeplugin.NewEventPublisher()
	}
	return a.nativePlugins.Events
}

func (a *desktop) nativeAccountUI() *nativeAccountUIService {
	if a.account.publicUI == nil {
		a.account.publicUI = &nativeAccountUIService{owner: a}
		a.account.publicUI.commit()
	}
	return a.account.publicUI
}

func (s *nativeAccountUIService) commit() *nativeAccountSnapshot {
	raw := ""
	if s.owner.account.view != nil {
		data, _ := json.Marshal(s.owner.account.view)
		raw = string(data)
	}
	failed := s.owner.account.notifications.streamFailure != ""
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == nil || s.current.raw != raw || s.current.failed != failed {
		var view *nativeAccountView
		if raw != "" {
			if s.current != nil && s.current.raw == raw {
				view = s.current.view
			} else {
				view = &nativeAccountView{raw: raw, values: make(map[*goja.Runtime]goja.Value)}
			}
		}
		s.current = &nativeAccountSnapshot{view: view, raw: raw, failed: failed, values: make(map[*goja.Runtime]goja.Value)}
	}
	return s.current
}

func (s *nativeAccountUIService) failed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current.failed
}

func (a *desktop) publishAccountUI(reset bool) {
	state := a.nativeAccountUI().commit()
	a.nativePublicEvents().Emit("account-ui/change", state, reset)
}

func (s *nativeAccountUIService) BindNativeService(binding *nativeplugin.ServiceBinding) any {
	return map[string]any{
		"getSnapshot": func() goja.Value {
			s.mu.Lock()
			current := s.current
			s.mu.Unlock()
			return current.BindNativeService(binding).(goja.Value)
		},
		"clientMetadata": func(locale string) map[string]any { return accountClientMetadata(locale, appVersion, time.Now()) },
	}
}

func (s *nativeAccountSnapshot) BindNativeService(binding *nativeplugin.ServiceBinding) any {
	vm := binding.VM()
	s.mu.Lock()
	if value := s.values[vm]; value != nil {
		s.mu.Unlock()
		return value
	}
	object := vm.NewObject()
	view := goja.Undefined()
	if s.view != nil {
		view = s.view.bind(binding)
	}
	_ = object.Set("view", view)
	_ = object.Set("failed", s.failed)
	freeze, err := vm.RunString("(function freeze(v){if(v&&typeof v==='object'){Object.keys(v).forEach(function(k){freeze(v[k])});Object.freeze(v)}return v})")
	if err != nil {
		s.mu.Unlock()
		panic(vm.NewGoError(err))
	}
	fn, _ := goja.AssertFunction(freeze)
	_, err = fn(goja.Undefined(), object)
	if err != nil {
		s.mu.Unlock()
		panic(vm.NewGoError(err))
	}
	s.values[vm] = object
	s.mu.Unlock()
	binding.OnDispose(func() { s.mu.Lock(); delete(s.values, vm); s.mu.Unlock() })
	return goja.Value(object)
}

func (v *nativeAccountView) bind(binding *nativeplugin.ServiceBinding) goja.Value {
	vm := binding.VM()
	v.mu.Lock()
	if value := v.values[vm]; value != nil {
		v.mu.Unlock()
		return value
	}
	parse, _ := goja.AssertFunction(vm.Get("JSON").ToObject(vm).Get("parse"))
	value, err := parse(goja.Undefined(), vm.ToValue(v.raw))
	if err != nil {
		v.mu.Unlock()
		panic(vm.NewGoError(err))
	}
	v.values[vm] = value
	v.mu.Unlock()
	binding.OnDispose(func() { v.mu.Lock(); delete(v.values, vm); v.mu.Unlock() })
	return value
}
