package nativeplugin

import (
	"dsh-mygo/internal/ui/contextmenus"
	"fmt"
	"github.com/dop251/goja"
	"strings"
)

// menuUIVM owns shared and embedded occurrences for one plugin VM.
type menuUIVM struct {
	runtime         *Runtime
	host            *gojaHost
	face            *goja.Object
	active          *contextmenus.Resolution
	activeSnapshot  goja.Value
	kindsSnapshot   goja.Value
	target          contextmenus.Target
	occurrences     map[*contextmenus.Resolution]struct{}
	activeListeners map[int]goja.Callable
	kindsListeners  map[int]goja.Callable
	next            int
	disposed        bool
}

func (m *menuUIVM) dispose() {
	wasExecuting := m.host.executing.Swap(true)
	defer m.host.executing.Store(wasExecuting)
	m.disposed = true
	for value := range m.occurrences {
		value.Dispose()
	}
	m.occurrences = map[*contextmenus.Resolution]struct{}{}
	m.active = nil
	m.activeListeners = nil
	m.kindsListeners = nil
}
func (r *Runtime) newContextMenusFace(vm *goja.Runtime) goja.Value {
	host, ok := r.logic.(*gojaHost)
	if !ok {
		return vm.NewObject()
	}
	if host.menuUI != nil {
		return host.menuUI.face
	}
	m := &menuUIVM{runtime: r, host: host, face: vm.NewObject(), occurrences: map[*contextmenus.Resolution]struct{}{}, activeListeners: map[int]goja.Callable{}, kindsListeners: map[int]goja.Callable{}}
	host.menuUI = m
	m.activeSnapshot = goja.Null()
	r.mu.Lock()
	registry := r.menus
	r.mu.Unlock()
	if registry != nil {
		m.kindsSnapshot = vm.ToValue(registry.RegisteredKinds())
	} else {
		m.kindsSnapshot = vm.NewArray()
	}
	face := m.face
	_ = face.Set("register", func(call goja.FunctionCall) goja.Value {
		raw := call.Argument(0)
		if !sessionsPresent(raw) {
			panic(vm.NewTypeError("contextMenus.register needs an object"))
		}
		object := raw.ToObject(vm)
		var dispose func()
		var err error
		if ctxString(object, "target") != "" {
			var contribution contextmenus.Contribution
			contribution, err = dynamicMenuFromValue(vm, raw, host)
			if err == nil {
				dispose, err = r.registerDynamicMenuHandle(contribution)
			}
		} else {
			var menu contextmenus.Menu
			menu, err = menuFromValue(raw)
			if err == nil {
				dispose, err = r.registerMenuHandle(menu)
			}
		}
		if err != nil {
			panic(vm.NewGoError(err))
		}
		m.publishKinds()
		return vm.ToValue(func() { dispose(); m.publishKinds() })
	})
	_ = face.Set("resolve", func(call goja.FunctionCall) goja.Value {
		return m.resolution(contextMenuTargetFromValue(call.Argument(0)))
	})
	_ = face.Set("open", func(call goja.FunctionCall) {
		target := contextMenuTargetFromValue(call.Argument(0))
		m.close()
		m.target = target
		value := r.ResolveContextMenu(target)
		m.active = value
		m.occurrences[value] = struct{}{}
		m.publishActive()
	})
	_ = face.Set("close", m.close)
	_ = face.Set("notify", func(call goja.FunctionCall) {
		text := gojaValueString(call.Argument(0))
		success := false
		if options, ok := call.Argument(1).(*goja.Object); ok {
			if value := options.Get("success"); sessionsPresent(value) {
				success = value.ToBoolean()
			}
		}
		if r.options.Host.NotifyContextMenu != nil {
			r.options.Host.NotifyContextMenu(text, success)
		} else {
			r.Log(text)
		}
	})
	active := vm.NewObject()
	_ = active.Set("getSnapshot", func() goja.Value { return m.activeSnapshot })
	_ = active.Set("subscribe", func(call goja.FunctionCall) goja.Value { return m.subscribe(call.Argument(0), m.activeListeners) })
	_ = face.Set("active", active)
	kinds := vm.NewObject()
	_ = kinds.Set("getSnapshot", func() goja.Value { return m.kindsSnapshot })
	_ = kinds.Set("subscribe", func(call goja.FunctionCall) goja.Value { return m.subscribe(call.Argument(0), m.kindsListeners) })
	_ = face.Set("registeredKinds", kinds)
	_ = face.Set("items", func(scope string) []map[string]any { return menuViews(r.MenuItems(contextmenus.Scope(scope))) })
	_ = face.Set("has", func(scope string) bool { return len(r.MenuItems(contextmenus.Scope(scope))) > 0 })
	return face
}
func (m *menuUIVM) subscribe(raw goja.Value, listeners map[int]goja.Callable) goja.Value {
	fn, ok := goja.AssertFunction(raw)
	if !ok {
		panic(m.host.vm.NewTypeError("subscribe needs a callback"))
	}
	id := m.next
	m.next++
	listeners[id] = fn
	return m.host.vm.ToValue(func() { delete(listeners, id) })
}
func (m *menuUIVM) publish(listeners map[int]goja.Callable) {
	copy := []goja.Callable{}
	for _, fn := range listeners {
		copy = append(copy, fn)
	}
	for _, fn := range copy {
		if _, err := fn(goja.Undefined()); err != nil {
			m.runtime.report(err)
		}
	}
}
func (m *menuUIVM) publishKinds() {
	m.runtime.mu.Lock()
	registry := m.runtime.menus
	m.runtime.mu.Unlock()
	if registry != nil {
		m.kindsSnapshot = m.host.vm.ToValue(registry.RegisteredKinds())
	}
	m.publish(m.kindsListeners)
}
func (m *menuUIVM) publishActive() {
	m.activeSnapshot = goja.Null()
	if m.active != nil {
		m.activeSnapshot = m.host.vm.ToValue(map[string]any{"kind": m.target.Kind, "value": m.target.Value})
	}
	m.publish(m.activeListeners)
}
func (m *menuUIVM) close() {
	if m.active != nil {
		value := m.active
		m.active = nil
		value.Dispose()
		delete(m.occurrences, value)
		m.publishActive()
	}
}
func (m *menuUIVM) resolution(target contextmenus.Target) goja.Value {
	vm := m.host.vm
	value := m.runtime.ResolveContextMenu(target)
	m.occurrences[value] = struct{}{}
	face := vm.NewObject()
	source := vm.NewObject()
	var snapshot goja.Value
	var revision uint64
	update := func() { snapshot = vm.ToValue(menuViews(value.Items())); revision++ }
	update()
	_ = source.Set("getSnapshot", func() goja.Value { return snapshot })
	_ = source.Set("subscribe", func(call goja.FunctionCall) goja.Value {
		fn, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(vm.NewTypeError("subscribe needs a callback"))
		}
		off := value.Observe(func() {
			update()
			if _, err := fn(goja.Undefined()); err != nil {
				m.runtime.report(err)
			}
		})
		return vm.ToValue(off)
	})
	// Keep snapshot current even when no consumer is subscribed yet.
	off := value.Observe(update)
	promise, resolve, _ := vm.NewPromise()
	select {
	case <-value.Ready():
		_ = resolve(goja.Undefined())
	default:
		go func() { <-value.Ready(); m.host.queueCompletion(func() { _ = resolve(goja.Undefined()) }) }()
	}
	_ = face.Set("source", source)
	_ = face.Set("ready", promise)
	_ = face.Set("select", func(id string) {
		if err := value.Select(id); err != nil {
			m.runtime.report(err)
		}
		off()
		delete(m.occurrences, value)
	})
	_ = face.Set("dispose", func() { value.Dispose(); off(); delete(m.occurrences, value) })
	_ = revision
	return face
}
func menuViews(items []contextmenus.Item) []map[string]any {
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		row := map[string]any{"id": item.ID, "label": item.Label, "disabled": item.Disabled, "separatorBefore": item.SeparatorBefore, "danger": item.Danger, "afterContent": item.AfterContent}
		if item.IconKey != "" {
			row["icon"] = map[string]any{"key": item.IconKey}
		}
		if item.CommandID != "" {
			row["commandId"] = item.CommandID
		}
		if item.Submenu != nil {
			row["children"] = menuViews(item.Submenu)
		}
		rows = append(rows, row)
	}
	return rows
}

func (r *Runtime) registerDynamicMenuHandle(value contextmenus.Contribution) (func(), error) {
	r.mu.Lock()
	registry := r.menus
	r.mu.Unlock()
	if registry == nil {
		return nil, fmt.Errorf("contextMenus: runtime is not started")
	}
	dispose, err := registry.RegisterContribution(value)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.menuDisposers = append(r.menuDisposers, dispose)
	r.mu.Unlock()
	return dispose, nil
}
func (r *Runtime) registerDynamicMenu(value contextmenus.Contribution) error {
	_, err := r.registerDynamicMenuHandle(value)
	return err
}
func dynamicMenuFromValue(vm *goja.Runtime, value goja.Value, actions commandActionBinder) (contextmenus.Contribution, error) {
	contribution := contextmenus.Contribution{}
	object := value.ToObject(vm)
	contribution.Target = strings.TrimSpace(ctxString(object, "target"))
	contribution.ID = strings.TrimSpace(ctxString(object, "id"))
	if contribution.Target == "" || contribution.ID == "" {
		return contribution, fmt.Errorf("contextMenus: target and id are required")
	}
	if order := object.Get("order"); sessionsPresent(order) {
		contribution.Order = int(order.ToInteger())
	}
	resolve, ok := goja.AssertFunction(object.Get("resolve"))
	host, hostOK := actions.(*gojaHost)
	if !ok || !hostOK {
		return contribution, fmt.Errorf("contextMenus: resolve must be a Goja callback")
	}
	contribution.ResolveAsync = func(target contextmenus.Target, cancel <-chan struct{}, settle func([]contextmenus.Item, error)) {
		err := host.invokeUI(resolve, []any{target.Value, commandCancellation{cancel}}, func(value goja.Value, err error) {
			if err != nil {
				settle(nil, err)
				return
			}
			items, parseErr := host.menuItems(value)
			settle(items, parseErr)
		})
		if err != nil {
			settle(nil, err)
		}
	}
	if observe, ok := goja.AssertFunction(object.Get("observe")); ok {
		contribution.ObserveTarget = func(target contextmenus.Target, changed func()) func() {
			var offs []goja.Callable
			err := host.flight(func() error {
				result, err := observe(goja.Undefined(), vm.ToValue(target.Value))
				if err != nil {
					return err
				}
				if !sessionsPresent(result) {
					return nil
				}
				list := result.ToObject(vm)
				for i, n := int64(0), list.Get("length").ToInteger(); i < n; i++ {
					source := list.Get(fmt.Sprint(i)).ToObject(vm)
					subscribe, ok := goja.AssertFunction(source.Get("subscribe"))
					if !ok {
						return fmt.Errorf("contextMenus: observable needs subscribe")
					}
					off, err := subscribe(source, vm.ToValue(func() { changed() }))
					if err != nil {
						return err
					}
					if fn, ok := goja.AssertFunction(off); ok {
						offs = append(offs, fn)
					}
				}
				return nil
			})
			if err != nil {
				if r, ok := host.api.(*Runtime); ok {
					r.report(err)
				}
			}
			return func() {
				_ = host.flight(func() error {
					for _, off := range offs {
						if _, err := off(goja.Undefined()); err != nil {
							return err
						}
					}
					offs = nil
					return nil
				})
			}
		}
	}
	return contribution, nil
}
func (h *gojaHost) menuItems(value goja.Value) ([]contextmenus.Item, error) {
	if !sessionsPresent(value) {
		return []contextmenus.Item{}, nil
	}
	array := value.ToObject(h.vm)
	length := array.Get("length")
	if !sessionsPresent(length) {
		return nil, fmt.Errorf("contextMenus: resolve must return an array")
	}
	items := make([]contextmenus.Item, 0, length.ToInteger())
	for i := int64(0); i < length.ToInteger(); i++ {
		raw := array.Get(fmt.Sprint(i))
		if !sessionsPresent(raw) {
			return nil, fmt.Errorf("contextMenus: action needs an object")
		}
		object := raw.ToObject(h.vm)
		item := contextmenus.Item{ID: ctxString(object, "id"), Label: ctxString(object, "label"), FailureLabel: ctxString(object, "failureLabel"), CommandID: ctxString(object, "commandId")}
		if item.ID == "" {
			item.ID = ctxString(object, "key")
		}
		item.Key = item.ID
		if item.Label == "" {
			item.Label = ctxString(object, "content")
		}
		item.Content = item.Label
		for _, field := range []struct {
			name string
			ptr  *bool
		}{{"disabled", &item.Disabled}, {"separatorBefore", &item.SeparatorBefore}, {"danger", &item.Danger}, {"afterContent", &item.AfterContent}} {
			if v := object.Get(field.name); sessionsPresent(v) {
				*field.ptr = v.ToBoolean()
			}
		}
		if icon := object.Get("icon"); sessionsPresent(icon) {
			if obj, ok := icon.(*goja.Object); ok {
				item.IconKey = ctxString(obj, "key")
			} else {
				item.IconKey = icon.String()
			}
		}
		if children := object.Get("children"); sessionsPresent(children) {
			var err error
			item.Submenu, err = h.menuItems(children)
			if err != nil {
				return nil, err
			}
		}
		if run, ok := goja.AssertFunction(object.Get("run")); ok {
			failure := item.FailureLabel
			item.RunValue = func(contextmenus.Target) error {
				return h.invokeUI(run, nil, func(_ goja.Value, err error) {
					if err != nil {
						if runtime, ok := h.api.(*Runtime); ok {
							runtime.report(fmt.Errorf("%s: %w", failure, err))
						}
					}
				})
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// ResolveContextMenu creates an independent native occurrence for a captured business target.
func (r *Runtime) ResolveContextMenu(target contextmenus.Target) *contextmenus.Resolution {
	r.mu.Lock()
	registry := r.menus
	r.mu.Unlock()
	if registry == nil {
		registry = contextmenus.New()
	}
	return registry.NewResolution(target, r.report)
}
func (r *Runtime) contextMenuOpen(target contextmenus.Target) (*contextmenus.ActiveSnapshot, error) {
	r.mu.Lock()
	registry := r.menus
	r.mu.Unlock()
	if registry == nil {
		return nil, fmt.Errorf("contextMenus unavailable")
	}
	return registry.Open(target)
}
func (r *Runtime) contextMenuResolve(target contextmenus.Target) ([]contextmenus.Item, error) {
	value := r.ResolveContextMenu(target)
	defer value.Dispose()
	return value.Items(), nil
}
func (r *Runtime) registerMenu(menu contextmenus.Menu) error {
	_, err := r.registerMenuHandle(menu)
	return err
}
func (r *Runtime) MenuItems(scope contextmenus.Scope) []contextmenus.Item {
	r.mu.Lock()
	registry := r.menus
	r.mu.Unlock()
	if registry == nil {
		return nil
	}
	return registry.Items(scope)
}
func (r *Runtime) disposeMenus() {
	r.mu.Lock()
	disposers := r.menuDisposers
	r.menuDisposers = nil
	registry := r.menus
	r.menus = contextmenus.New()
	r.mu.Unlock()
	for _, dispose := range disposers {
		dispose()
	}
	if registry != nil {
		registry.Close()
	}
}
