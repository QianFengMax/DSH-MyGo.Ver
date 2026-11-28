// Package sessionstate owns observable session values, event windows, live
// assistant reconciliation and pending submissions without UI or transport code.
package sessionstate

import (
	"encoding/json"
	"sync"
)

// ValueSource exposes an owner's immutable snapshots and subscriptions. A
// projection consumer cannot use it to write the projection cell.
type ValueSource interface {
	Snapshot() any
	Subscribe(func(any)) func()
}

// Value owns immutable observable values outside the UI thread.
type Value struct {
	mu            sync.Mutex
	value         any
	listeners     map[uint64]func(any)
	next          uint64
	closed        bool
	delivering    bool
	deferred      int
	notifications []nativeSessionNotification
}

type nativeSessionNotification struct {
	value     any
	listeners []func(any)
}

func NewValue(value any) *Value {
	return &Value{value: CloneValue(value), listeners: map[uint64]func(any){}}
}
func CloneValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = CloneValue(x)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = CloneValue(x)
		}
		return out
	case []byte:
		return append([]byte(nil), v...)
	case json.RawMessage:
		return append(json.RawMessage(nil), v...)
	default:
		return value
	}
}
func (s *Value) Snapshot() any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return CloneValue(s.value)
}
func (s *Value) Set(value any) { s.Store(value)() }

// Store commits a cloned value without dispatching callbacks. Invoke the returned
// drain after releasing the owning state lock; listeners may safely reenter.
func (s *Value) Store(value any) func() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	s.value = CloneValue(value)
	listeners := make([]func(any), 0, len(s.listeners))
	for _, f := range s.listeners {
		listeners = append(listeners, f)
	}
	if len(listeners) > 0 {
		s.notifications = append(s.notifications, nativeSessionNotification{s.value, listeners})
	}
	s.mu.Unlock()
	return s.drain
}
func (s *Value) drain() {
	s.mu.Lock()
	if s.delivering || s.closed || s.deferred > 0 {
		s.mu.Unlock()
		return
	}
	s.delivering = true
	s.mu.Unlock()
	for {
		s.mu.Lock()
		if s.closed || s.deferred > 0 || len(s.notifications) == 0 {
			s.delivering = false
			s.mu.Unlock()
			return
		}
		item := s.notifications[0]
		s.notifications[0] = nativeSessionNotification{}
		s.notifications = s.notifications[1:]
		s.mu.Unlock()
		for _, f := range item.listeners {
			f(CloneValue(item.value))
		}
	}
}
func (s *Value) DeferNotifications() func() {
	s.mu.Lock()
	s.deferred++
	s.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { s.mu.Lock(); s.deferred--; s.mu.Unlock(); s.drain() }) }
}
func (s *Value) Subscribe(f func(any)) func() {
	if f == nil {
		return func() {}
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	s.next++
	id := s.next
	s.listeners[id] = f
	s.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { s.mu.Lock(); delete(s.listeners, id); s.mu.Unlock() }) }
}
func (s *Value) Close() {
	s.mu.Lock()
	s.closed = true
	s.notifications = nil
	s.listeners = map[uint64]func(any){}
	s.mu.Unlock()
}

type MapSource struct{ value *Value }

func NewMapSource(value map[string]any) *MapSource {
	return &MapSource{NewValue(value)}
}
func (s *MapSource) Snapshot() map[string]any {
	value, _ := s.value.Snapshot().(map[string]any)
	return value
}
func (s *MapSource) Subscribe(f func(map[string]any)) func() {
	if f == nil {
		return func() {}
	}
	return s.value.Subscribe(func(value any) { v, _ := value.(map[string]any); f(v) })
}
func (s *MapSource) Set(value map[string]any) { s.value.Set(value) }

// Store commits a cloned value immediately and returns the notification drain.
// A caller holding its own state mutex must unlock before invoking that drain.
func (s *MapSource) Store(value map[string]any) func() { return s.value.Store(value) }

// DeferNotifications delays callbacks until the returned idempotent release.
func (s *MapSource) DeferNotifications() func() { return s.value.DeferNotifications() }

func (s *MapSource) Close() { s.value.Close() }

// Projection cells remain stable while higher sequence writes replace values.
type nativeSessionProjection struct {
	source  *Value
	seq     int64
	present bool
}
type Projections struct {
	mu       sync.Mutex
	cells    map[string]*nativeSessionProjection
	deferred int
}

func NewProjections() *Projections {
	return &Projections{cells: map[string]*nativeSessionProjection{}}
}
func (p *Projections) cellLocked(key string) *nativeSessionProjection {
	cell := p.cells[key]
	if cell == nil {
		cell = &nativeSessionProjection{source: NewValue(nil), seq: -1}
		cell.source.deferred = p.deferred
		p.cells[key] = cell
	}
	return cell
}
func (p *Projections) Source(key string) ValueSource {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cellLocked(key).source
}
func (p *Projections) SeqOf(key string) int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if cell := p.cells[key]; cell != nil {
		return cell.seq
	}
	return -1
}
func (p *Projections) Apply(key string, value any, seq int64) bool {
	p.mu.Lock()
	cell := p.cellLocked(key)
	if cell.present && seq <= cell.seq {
		p.mu.Unlock()
		return false
	}
	cell.seq = seq
	cell.present = true
	notify := cell.source.Store(value)
	p.mu.Unlock()
	notify()
	return true
}
func (p *Projections) Baseline(values map[string]any, seq int64) {
	p.mu.Lock()
	updates := []func(){}
	for key, cell := range p.cells {
		if _, ok := values[key]; !ok && (!cell.present || cell.seq <= seq) {
			cell.present = false
			cell.seq = seq
			updates = append(updates, cell.source.Store(nil))
		}
	}
	for key, value := range values {
		cell := p.cellLocked(key)
		if !cell.present || seq > cell.seq {
			cell.present = true
			cell.seq = seq
			updates = append(updates, cell.source.Store(value))
		}
	}
	p.mu.Unlock()
	for _, notify := range updates {
		notify()
	}
}
func (p *Projections) Values() map[string]any {
	p.mu.Lock()
	sources := map[string]*Value{}
	for key, cell := range p.cells {
		if cell.present {
			sources[key] = cell.source
		}
	}
	p.mu.Unlock()
	values := map[string]any{}
	for key, source := range sources {
		values[key] = source.Snapshot()
	}
	return values
}
func (p *Projections) DeferNotifications() func() {
	p.mu.Lock()
	p.deferred++
	for _, cell := range p.cells {
		cell.source.mu.Lock()
		cell.source.deferred++
		cell.source.mu.Unlock()
	}
	p.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			p.mu.Lock()
			p.deferred--
			sources := []*Value{}
			for _, cell := range p.cells {
				cell.source.mu.Lock()
				cell.source.deferred--
				cell.source.mu.Unlock()
				sources = append(sources, cell.source)
			}
			p.mu.Unlock()
			for _, source := range sources {
				source.drain()
			}
		})
	}
}
func (p *Projections) Close() {
	p.mu.Lock()
	sources := []*Value{}
	for _, cell := range p.cells {
		sources = append(sources, cell.source)
	}
	p.mu.Unlock()
	for _, source := range sources {
		source.Close()
	}
}
