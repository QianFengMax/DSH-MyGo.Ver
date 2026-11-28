package contextmenus

import (
	"fmt"
	"net/url"
	"sort"
	"sync"
)

type providerLifetime struct {
	mu        sync.Mutex
	dead      bool
	next      int
	listeners map[int]func()
}

func newProviderLifetime() *providerLifetime { return &providerLifetime{listeners: map[int]func(){}} }
func (p *providerLifetime) subscribe(fn func()) func() {
	p.mu.Lock()
	if p.dead {
		p.mu.Unlock()
		fn()
		return func() {}
	}
	id := p.next
	p.next++
	p.listeners[id] = fn
	p.mu.Unlock()
	return func() { p.mu.Lock(); delete(p.listeners, id); p.mu.Unlock() }
}
func (p *providerLifetime) dispose() {
	p.mu.Lock()
	if p.dead {
		p.mu.Unlock()
		return
	}
	p.dead = true
	callbacks := p.listeners
	p.listeners = map[int]func(){}
	p.mu.Unlock()
	for _, fn := range callbacks {
		fn()
	}
}

type preparation struct {
	row     dynamicRegistration
	cancel  chan struct{}
	items   []Item
	settled bool
	dead    bool
	off     []func()
}

// Resolution owns the callbacks, observations and pending work of one captured target.
type Resolution struct {
	mu        sync.Mutex
	target    Target
	providers []*preparation
	disposed  bool
	ready     chan struct{}
	readyOnce sync.Once
	listeners map[int]func()
	next      int
	failed    func(error)
}

// NewResolution captures currently registered providers; later registrations affect later openings.
func (r *Registry) NewResolution(target Target, failed func(error)) *Resolution {
	r.mu.Lock()
	rows := append([]dynamicRegistration(nil), r.dynamic...)
	r.mu.Unlock()
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].value.Order == rows[j].value.Order {
			return rows[i].value.ID < rows[j].value.ID
		}
		return rows[i].value.Order < rows[j].value.Order
	})
	target.Value = cloneMap(target.Value)
	value := &Resolution{target: target, ready: make(chan struct{}), listeners: map[int]func(){}, failed: failed}
	for _, row := range rows {
		if row.value.Target == target.Kind {
			value.providers = append(value.providers, &preparation{row: row})
		}
	}
	for _, p := range value.providers {
		off := p.row.lifetime.subscribe(func() { value.withdraw(p) })
		value.attach(p, off)
		if p.row.value.ObserveTarget != nil {
			value.attach(p, p.row.value.ObserveTarget(target, func() { value.prepare(p) }))
		} else if p.row.value.Observe != nil {
			value.attach(p, p.row.value.Observe(func() { value.prepare(p) }))
		}
		value.prepare(p)
	}
	value.checkReady()
	return value
}
func (r *Resolution) attach(p *preparation, off func()) {
	if off == nil {
		return
	}
	r.mu.Lock()
	dead := r.disposed || p.dead
	if !dead {
		p.off = append(p.off, off)
	}
	r.mu.Unlock()
	if dead {
		off()
	}
}
func (r *Resolution) prepare(p *preparation) {
	r.mu.Lock()
	if r.disposed || p.dead {
		r.mu.Unlock()
		return
	}
	if p.cancel != nil {
		close(p.cancel)
	}
	cancel := make(chan struct{})
	p.cancel = cancel
	p.settled = false
	p.items = nil
	r.mu.Unlock()
	r.publish()
	settle := func(items []Item, err error) {
		r.mu.Lock()
		if r.disposed || p.dead || p.cancel != cancel {
			r.mu.Unlock()
			return
		}
		p.settled = true
		if err == nil {
			items, err = namespaceItems(items, url.PathEscape(p.row.value.ID), map[string]bool{})
			if err == nil {
				p.items = items
			}
		}
		r.mu.Unlock()
		if err != nil && r.failed != nil {
			r.failed(err)
		}
		r.checkReady()
		r.publish()
	}
	if p.row.value.ResolveAsync != nil {
		p.row.value.ResolveAsync(r.target, cancel, settle)
	} else {
		items, err := p.row.value.Resolve(r.target, cancel)
		settle(items, err)
	}
}
func namespaceItems(items []Item, parent string, seen map[string]bool) ([]Item, error) {
	result := make([]Item, 0, len(items))
	for _, item := range items {
		id := item.ID
		if id == "" {
			id = item.Key
		}
		if id == "" {
			return nil, fmt.Errorf("contextmenus: action needs an id")
		}
		item.ID = parent + "/" + url.PathEscape(id)
		item.Key = item.ID
		if seen[item.ID] {
			return nil, fmt.Errorf("contextmenus: duplicate action %s", item.ID)
		}
		seen[item.ID] = true
		if item.Submenu != nil {
			children, err := namespaceItems(item.Submenu, item.ID, seen)
			if err != nil {
				return nil, err
			}
			item.Submenu = children
		}
		result = append(result, item)
	}
	return result, nil
}
func (r *Resolution) withdraw(p *preparation) {
	r.mu.Lock()
	if p.dead {
		r.mu.Unlock()
		return
	}
	p.dead = true
	p.settled = true
	p.items = nil
	if p.cancel != nil {
		close(p.cancel)
		p.cancel = nil
	}
	offs := p.off
	p.off = nil
	r.mu.Unlock()
	for _, off := range offs {
		off()
	}
	r.checkReady()
	r.publish()
}
func (r *Resolution) checkReady() {
	r.mu.Lock()
	ready := true
	for _, p := range r.providers {
		if !p.settled && !p.dead {
			ready = false
		}
	}
	r.mu.Unlock()
	if ready {
		r.readyOnce.Do(func() { close(r.ready) })
	}
}

// Ready settles after all opening providers have settled or been withdrawn.
func (r *Resolution) Ready() <-chan struct{} { return r.ready }

// Items returns the latest presentation, retaining callbacks privately for Select.
func (r *Resolution) Items() []Item {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]Item, 0)
	if r.disposed {
		return items
	}
	for _, p := range r.providers {
		items = append(items, p.items...)
	}
	return items
}
func (r *Resolution) publish() {
	r.mu.Lock()
	callbacks := make([]func(), 0, len(r.listeners))
	for _, fn := range r.listeners {
		callbacks = append(callbacks, fn)
	}
	r.mu.Unlock()
	for _, fn := range callbacks {
		fn()
	}
}

// Observe subscribes to successful preparations and provider withdrawal.
func (r *Resolution) Observe(fn func()) func() {
	r.mu.Lock()
	id := r.next
	r.next++
	r.listeners[id] = fn
	r.mu.Unlock()
	return func() { r.mu.Lock(); delete(r.listeners, id); r.mu.Unlock() }
}

// Select executes at most one enabled leaf from the current preparation.
func (r *Resolution) Select(id string) error {
	r.mu.Lock()
	if r.disposed {
		r.mu.Unlock()
		return nil
	}
	var selected *Item
	var find func([]Item)
	find = func(items []Item) {
		for i := range items {
			item := items[i]
			if item.ID == id && !item.Disabled && item.Submenu == nil {
				copy := item
				selected = &copy
			}
			if !item.Disabled {
				find(item.Submenu)
			}
		}
	}
	for _, p := range r.providers {
		if !p.dead {
			find(p.items)
		}
	}
	r.mu.Unlock()
	if selected == nil {
		return nil
	}
	r.Dispose()
	if selected.RunValue != nil {
		return selected.RunValue(r.target)
	}
	if selected.Run != nil {
		selected.Run(capturedSession(fmt.Sprint(r.target.Value["sessionId"])))
	}
	return nil
}

type capturedSession string

func (s capturedSession) SessionID() string { return string(s) }

// Dispose aborts preparations and removes all subscriptions and action callbacks.
func (r *Resolution) Dispose() {
	r.mu.Lock()
	if r.disposed {
		r.mu.Unlock()
		return
	}
	r.disposed = true
	offs := []func(){}
	for _, p := range r.providers {
		if p.cancel != nil {
			close(p.cancel)
			p.cancel = nil
		}
		p.items = nil
		p.settled = true
		offs = append(offs, p.off...)
		p.off = nil
	}
	r.listeners = map[int]func(){}
	r.mu.Unlock()
	for _, off := range offs {
		off()
	}
	r.readyOnce.Do(func() { close(r.ready) })
}

// RegisteredKinds lists target families independently of action resolution.
func (r *Registry) RegisteredKinds() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := map[string]bool{}
	for _, p := range r.dynamic {
		seen[p.value.Target] = true
	}
	kinds := make([]string, 0, len(seen))
	for kind := range seen {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	return kinds
}
