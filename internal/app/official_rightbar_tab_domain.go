package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"

	"dsh-mygo/internal/features/rightbar/dockkit"
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/dop251/goja"
)

// The domain retains navigation and lifetime metadata, never a second layout.
type nativeSidebarTabDomain struct {
	service *nativeSidebarRightService
	held    map[nativeSidebarDomainKey]*nativeSidebarDomainOccurrence
	stop    func()
	// Cancellation releases the resource owner's one occurrence pin.
	pin      func(string, context.Context) error
	pinError error
}
type nativeSidebarDomainKey struct{ project, session, tab string }
type nativeSidebarDomainOccurrence struct {
	domain                    *nativeSidebarTabDomain
	key                       nativeSidebarDomainKey
	id                        string
	owner                     *rightbarPanelState
	record                    *rightbarTabRecord
	lifetime                  *nativeplugin.LifetimeSignal
	active                    atomic.Bool
	address                   string
	params                    any
	revision, nativeRevision  uint64
	pinned                    bool
	releasePin                func()
	mu                        sync.Mutex
	next                      uint64
	listeners, abortListeners map[uint64]func()
	observerStops             map[uint64]func()
	faces                     map[*nativeplugin.ServiceBinding]*goja.Object
}

func (s *nativeSidebarRightService) ensureTabDomain() *nativeSidebarTabDomain {
	if s.tabDomain == nil {
		s.tabDomain = &nativeSidebarTabDomain{service: s, held: map[nativeSidebarDomainKey]*nativeSidebarDomainOccurrence{}, pin: s.desktop.nativeResourcesService().PinResource}
		s.tabDomain.watch()
	}
	return s.tabDomain
}
func (s *nativeSidebarRightService) bindTabDomain(binding *nativeplugin.ServiceBinding) any {
	d := s.ensureTabDomain()
	return map[string]any{
		"occurrence": func(session string, tab map[string]any) (*goja.Object, error) {
			id, _ := tab["id"].(string)
			d.refresh()
			h := d.held[d.key(session, id)]
			if h == nil || !h.active.Load() {
				return nil, fmt.Errorf("sidebarRight: tab %q has no committed occurrence in session %q", id, session)
			}
			return h.bind(binding), nil
		},
		"navigate": func(session, id string, target map[string]any) {
			d.navigate(session, id, target["address"], target["params"])
		},
		"sync": func(session string, layout map[string]any) error {
			data, err := json.Marshal(layout)
			if err != nil {
				return err
			}
			// Domain reconciliation needs committed tab membership only. LayoutNode
			// is polymorphic; geometry and selection stay with the existing owner.
			var state struct {
				Tabs map[dockkit.TabID]dockkit.TabRecord
			}
			if err = json.Unmarshal(data, &state); err != nil {
				return err
			}
			return d.sync(session, dockkit.LayoutState{Tabs: state.Tabs})
		},
		"dispose": d.dispose,
	}
}
func (d *nativeSidebarTabDomain) key(session, id string) nativeSidebarDomainKey {
	return nativeSidebarDomainKey{d.service.desktop.project.Path, session, id}
}
func (d *nativeSidebarTabDomain) watch() {
	if d.stop == nil {
		d.stop = d.service.subscribe(d.refresh)
		d.refresh()
	}
}
func (d *nativeSidebarTabDomain) hold(key nativeSidebarDomainKey, owner *rightbarPanelState, record *rightbarTabRecord, address string, params any, revision uint64) *nativeSidebarDomainOccurrence {
	h := &nativeSidebarDomainOccurrence{domain: d, key: key, id: rand.Text(), owner: owner, record: record, address: address, params: params, revision: revision, listeners: map[uint64]func(){}, abortListeners: map[uint64]func(){}, observerStops: map[uint64]func(){}, faces: map[*nativeplugin.ServiceBinding]*goja.Object{}}
	if record != nil {
		if record.lifetime == nil {
			record.lifetime = nativeplugin.NewLifetimeSignal()
		}
		h.lifetime = record.lifetime
		h.nativeRevision = record.navigationRevision
	} else {
		h.lifetime = nativeplugin.NewLifetimeSignal()
	}
	h.active.Store(true)
	d.held[key] = h
	return h
}
func (d *nativeSidebarTabDomain) refresh() {
	if d.stop == nil {
		return
	}
	for key, h := range d.held {
		if h.record != nil && (h.owner.record(key.tab) != h.record || h.owner.dock == nil) {
			delete(d.held, key)
			h.release()
		}
	}
	for _, owner := range d.service.desktop.rightbar.sessions {
		if owner.dock == nil {
			continue
		}
		layout := owner.dock.Layout()
		for _, record := range owner.tabs {
			if _, ok := layout.Tabs[dockkit.TabID(record.id)]; !ok {
				continue
			}
			key := nativeSidebarDomainKey{owner.project, owner.session, record.id}
			h := d.held[key]
			if h != nil && h.record != nil && h.record != record {
				delete(d.held, key)
				h.release()
				h = nil
			}
			if h == nil {
				h = d.hold(key, owner, record, nativeSidebarContentID(record), record.navigationParams, record.navigationRevision)
			} else if h.record == nil {
				h.owner, h.record = owner, record
				record.lifetime = h.lifetime
				record.navigationAddress, record.navigationParams = h.address, h.params
				record.navigationRevision++
				h.nativeRevision = record.navigationRevision
			} else if h.nativeRevision != record.navigationRevision {
				h.nativeRevision = record.navigationRevision
				if !owner.historyRestoring {
					h.address, h.params = nativeSidebarContentID(record), record.navigationParams
					h.revision++
					h.notify()
				}
			}
			if d.pin != nil {
				if err := d.pinOnce(h); err != nil {
					d.pinError = err
					d.service.desktop.notice = err.Error()
				}
			}
		}
	}
}
func (d *nativeSidebarTabDomain) navigate(session, id string, addressValue, params any) {
	d.watch()
	key := d.key(session, id)
	address, _ := addressValue.(string)
	h := d.held[key]
	if h == nil {
		owner := d.service.sessionState(session)
		var record *rightbarTabRecord
		if owner != nil {
			record = owner.record(id)
		}
		h = d.hold(key, owner, record, address, params, 0)
	}
	h.address, h.params = address, params
	h.revision++
	if h.record != nil {
		h.record.navigationAddress, h.record.navigationParams = address, params
		h.record.navigationRevision++
		h.nativeRevision = h.record.navigationRevision
	}
	h.notify()
	d.service.changed()
}
func (d *nativeSidebarTabDomain) sync(session string, layout dockkit.LayoutState) error {
	d.watch()
	key := d.key(session, "")
	for k, h := range d.held {
		if k.project != key.project || k.session != session {
			continue
		}
		if _, ok := layout.Tabs[dockkit.TabID(k.tab)]; !ok {
			delete(d.held, k)
			h.release()
		}
	}
	owner := d.service.sessionState(session)
	for id, tab := range layout.Tabs {
		k := d.key(session, string(id))
		h := d.held[k]
		if h == nil {
			var record *rightbarTabRecord
			if owner != nil {
				record = owner.record(string(id))
			}
			h = d.hold(k, owner, record, tab.ContentID, nil, 0)
		}
		if err := d.pinOnce(h); err != nil {
			d.pinError = err
			return err
		}
	}
	return nil
}
func (d *nativeSidebarTabDomain) pinOnce(h *nativeSidebarDomainOccurrence) error {
	if h.pinned {
		return nil
	}
	if d.pin == nil {
		return fmt.Errorf("sidebarRight.tabDomain: resource pin capability is required for %q", h.address)
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.pinned = true
	h.releasePin = cancel
	if err := d.pin(h.address, ctx); err != nil {
		cancel()
		h.pinned = false
		h.releasePin = nil
		return err
	}
	return nil
}
func (d *nativeSidebarTabDomain) restored(owner *rightbarPanelState, record *rightbarTabRecord) {
	key := nativeSidebarDomainKey{owner.project, owner.session, record.id}
	if old := d.held[key]; old != nil {
		old.release()
	}
	d.hold(key, owner, record, nativeSidebarContentID(record), nil, 0)
}
func (d *nativeSidebarTabDomain) releaseRecord(owner *rightbarPanelState, record *rightbarTabRecord) {
	key := nativeSidebarDomainKey{owner.project, owner.session, record.id}
	if h := d.held[key]; h != nil && h.record == record {
		delete(d.held, key)
		h.release()
	}
}
func (d *nativeSidebarTabDomain) dispose() {
	if d.stop != nil {
		d.stop()
		d.stop = nil
	}
	held := d.held
	d.held = map[nativeSidebarDomainKey]*nativeSidebarDomainOccurrence{}
	for _, h := range held {
		h.release()
	}
}
func (h *nativeSidebarDomainOccurrence) subscribe(toAbort bool, fn func()) func() {
	h.mu.Lock()
	if !h.active.Load() {
		h.mu.Unlock()
		return func() {}
	}
	h.next++
	id := h.next
	if toAbort {
		h.abortListeners[id] = fn
	} else {
		h.listeners[id] = fn
	}
	h.mu.Unlock()
	return func() { h.mu.Lock(); delete(h.listeners, id); delete(h.abortListeners, id); h.mu.Unlock() }
}
func (h *nativeSidebarDomainOccurrence) notify() {
	h.mu.Lock()
	listeners := make([]func(), 0, len(h.listeners))
	for _, fn := range h.listeners {
		listeners = append(listeners, fn)
	}
	h.mu.Unlock()
	for _, fn := range listeners {
		fn()
	}
}
func (h *nativeSidebarDomainOccurrence) release() {
	if !h.active.Swap(false) {
		return
	}
	h.mu.Lock()
	stops := h.observerStops
	h.observerStops = map[uint64]func(){}
	aborts := h.abortListeners
	h.abortListeners = map[uint64]func(){}
	h.listeners = map[uint64]func(){}
	h.faces = map[*nativeplugin.ServiceBinding]*goja.Object{}
	h.mu.Unlock()
	for _, off := range stops {
		off()
	}
	h.lifetime.Abort(nil)
	if h.record != nil && h.record.lifetime == h.lifetime {
		h.record.lifetime = nil
	}
	if h.releasePin != nil {
		h.releasePin()
		h.releasePin = nil
	}
	if h.record != nil {
		delete(h.domain.service.commands, nativeSidebarOccurrence{h.owner, h.record})
	}
	for _, fn := range aborts {
		fn()
	}
}
func (h *nativeSidebarDomainOccurrence) bind(binding *nativeplugin.ServiceBinding) *goja.Object {
	h.mu.Lock()
	cached := h.faces[binding]
	h.mu.Unlock()
	if cached != nil {
		return cached
	}
	vm := binding.VM()
	face := vm.NewObject()
	navigation := vm.NewObject()
	signal := h.bindSignal(binding)
	_ = face.Set("id", h.id)
	_ = face.Set("sessionId", h.key.session)
	_ = face.Set("tabId", h.key.tab)
	_ = face.Set("signal", signal)
	var snapshot *goja.Object
	var snapshotRevision uint64
	_ = navigation.Set("getSnapshot", func() goja.Value {
		if snapshot == nil || snapshotRevision != h.revision {
			snapshot = vm.NewObject()
			snapshotRevision = h.revision
			_ = snapshot.Set("address", h.address)
			if h.params == nil {
				_ = snapshot.Set("params", goja.Undefined())
			} else {
				_ = snapshot.Set("params", h.params)
			}
			_ = snapshot.Set("revision", h.revision)
		}
		return snapshot
	})
	_ = navigation.Set("subscribe", func(listener func()) func() {
		if !h.active.Load() {
			return func() {}
		}
		off := binding.Observe(func(fn func()) func() { return h.subscribe(false, fn) }, listener)
		h.mu.Lock()
		h.next++
		id := h.next
		h.observerStops[id] = off
		h.mu.Unlock()
		var once sync.Once
		stop := func() { once.Do(func() { off(); h.mu.Lock(); delete(h.observerStops, id); h.mu.Unlock() }) }
		binding.OnDispose(stop)
		return stop
	})
	_ = face.Set("navigation", navigation)
	_ = face.Set("tabActions", h.bindActions(binding))
	_ = face.DefineAccessorProperty("commands", vm.ToValue(func() any {
		if !h.active.Load() || h.record == nil {
			return map[string]any{}
		}
		if commands := h.domain.service.commands[nativeSidebarOccurrence{h.owner, h.record}]; commands != nil {
			return map[string]any{"refresh": func() error { return nativeSidebarBindingCall(commands.binding, commands.commands.Refresh) }}
		}
		return map[string]any{}
	}), goja.Undefined(), goja.FLAG_TRUE, goja.FLAG_TRUE)
	h.mu.Lock()
	h.faces[binding] = face
	h.mu.Unlock()
	binding.OnDispose(func() { h.mu.Lock(); delete(h.faces, binding); h.mu.Unlock() })
	return face
}
func (h *nativeSidebarDomainOccurrence) bindActions(binding *nativeplugin.ServiceBinding) any {
	vm := binding.VM()
	actions := vm.NewObject()
	for _, name := range []string{"bindCommands", "close", "openResource", "openTab"} {
		name := name
		_ = actions.Set(name, func(call goja.FunctionCall) goja.Value {
			if !h.active.Load() || h.record == nil || h.owner.record(h.key.tab) != h.record {
				if name == "bindCommands" {
					return vm.ToValue(func() {})
				}
				return goja.Undefined()
			}
			raw := (&nativeSidebarTabActionsFace{service: h.domain.service, owner: h.owner, tab: h.record}).BindNativeService(binding)
			object := vm.ToValue(raw).ToObject(vm)
			fn, ok := goja.AssertFunction(object.Get(name))
			if !ok {
				return goja.Undefined()
			}
			value, err := fn(object, call.Arguments...)
			if err != nil {
				panic(err)
			}
			return value
		})
	}
	return actions
}
func (h *nativeSidebarDomainOccurrence) bindSignal(binding *nativeplugin.ServiceBinding) *goja.Object {
	vm := binding.VM()
	signal := vm.NewObject()
	var reason goja.Value
	getReason := func() goja.Value {
		if h.active.Load() {
			return goja.Undefined()
		}
		if reason == nil {
			value, err := vm.New(vm.Get("Error"), vm.ToValue("This operation was aborted"))
			if err != nil {
				panic(vm.NewGoError(err))
			}
			_ = value.Set("name", "AbortError")
			_ = value.Set("code", 20)
			reason = value
		}
		return reason
	}
	_ = signal.DefineAccessorProperty("aborted", vm.ToValue(func() bool { return !h.active.Load() }), goja.Undefined(), goja.FLAG_TRUE, goja.FLAG_TRUE)
	_ = signal.DefineAccessorProperty("reason", vm.ToValue(getReason), goja.Undefined(), goja.FLAG_TRUE, goja.FLAG_TRUE)
	_ = signal.Set("throwIfAborted", func(goja.FunctionCall) goja.Value {
		if !h.active.Load() {
			panic(getReason())
		}
		return goja.Undefined()
	})
	_ = signal.Set("onabort", goja.Null())
	type listener struct {
		value    goja.Value
		callback goja.Callable
		once     bool
	}
	listeners := []listener{}
	_ = signal.Set("addEventListener", func(call goja.FunctionCall) goja.Value {
		if call.Argument(0).String() != "abort" {
			return goja.Undefined()
		}
		value := call.Argument(1)
		fn, ok := goja.AssertFunction(value)
		if !ok {
			return goja.Undefined()
		}
		for _, item := range listeners {
			if item.value.StrictEquals(value) {
				return goja.Undefined()
			}
		}
		once := false
		if options, ok := call.Argument(2).(*goja.Object); ok {
			v := options.Get("once")
			once = v != nil && !goja.IsUndefined(v) && v.ToBoolean()
		}
		listeners = append(listeners, listener{value, fn, once})
		return goja.Undefined()
	})
	_ = signal.Set("removeEventListener", func(call goja.FunctionCall) goja.Value {
		if call.Argument(0).String() == "abort" {
			for i, item := range listeners {
				if item.value.StrictEquals(call.Argument(1)) {
					listeners = append(listeners[:i], listeners[i+1:]...)
					break
				}
			}
		}
		return goja.Undefined()
	})
	var off func()
	off = binding.Observe(func(fn func()) func() { return h.subscribe(true, fn) }, func() {
		event := vm.ToValue(map[string]any{"type": "abort", "target": signal})
		if fn, ok := goja.AssertFunction(signal.Get("onabort")); ok {
			_, _ = fn(signal, event)
		}
		for _, item := range append([]listener(nil), listeners...) {
			_, _ = item.callback(signal, event)
		}
		listeners = nil
		off()
	})
	binding.OnDispose(func() { listeners = nil })
	return signal
}
