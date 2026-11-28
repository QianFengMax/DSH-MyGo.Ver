package main

import (
	"encoding/json"
	"sync"
)

// nativeSessionValue owns immutable observable values outside the UI thread.
type nativeSessionValue struct {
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

func newNativeSessionValue(value any) *nativeSessionValue {
	return &nativeSessionValue{value: cloneNativeSessionValue(value), listeners: map[uint64]func(any){}}
}
func cloneNativeSessionValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = cloneNativeSessionValue(x)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = cloneNativeSessionValue(x)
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
func (s *nativeSessionValue) Snapshot() any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneNativeSessionValue(s.value)
}
func (s *nativeSessionValue) set(value any) { s.store(value)() }

// store commits under the owning state lock; notifications may safely reenter.
func (s *nativeSessionValue) store(value any) func() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	s.value = cloneNativeSessionValue(value)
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
func (s *nativeSessionValue) drain() {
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
			f(cloneNativeSessionValue(item.value))
		}
	}
}
func (s *nativeSessionValue) DeferNotifications() func() {
	s.mu.Lock()
	s.deferred++
	s.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { s.mu.Lock(); s.deferred--; s.mu.Unlock(); s.drain() }) }
}
func (s *nativeSessionValue) Subscribe(f func(any)) func() {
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
func (s *nativeSessionValue) close() {
	s.mu.Lock()
	s.closed = true
	s.notifications = nil
	s.listeners = map[uint64]func(any){}
	s.mu.Unlock()
}

type nativeSessionMapSource struct{ value *nativeSessionValue }

func newNativeSessionMapSource(value map[string]any) *nativeSessionMapSource {
	return &nativeSessionMapSource{newNativeSessionValue(value)}
}
func (s *nativeSessionMapSource) Snapshot() map[string]any {
	value, _ := s.value.Snapshot().(map[string]any)
	return value
}
func (s *nativeSessionMapSource) Subscribe(f func(map[string]any)) func() {
	if f == nil {
		return func() {}
	}
	return s.value.Subscribe(func(value any) { v, _ := value.(map[string]any); f(v) })
}
func (s *nativeSessionMapSource) set(value map[string]any) { s.value.set(value) }
func (s *nativeSessionMapSource) close()                   { s.value.close() }

// Projection cells remain stable while higher sequence writes replace values.
type nativeSessionProjection struct {
	source  *nativeSessionValue
	seq     int64
	present bool
}
type nativeSessionProjections struct {
	mu       sync.Mutex
	cells    map[string]*nativeSessionProjection
	deferred int
}

func newNativeSessionProjections() *nativeSessionProjections {
	return &nativeSessionProjections{cells: map[string]*nativeSessionProjection{}}
}
func (p *nativeSessionProjections) cellLocked(key string) *nativeSessionProjection {
	cell := p.cells[key]
	if cell == nil {
		cell = &nativeSessionProjection{source: newNativeSessionValue(nil), seq: -1}
		cell.source.deferred = p.deferred
		p.cells[key] = cell
	}
	return cell
}
func (p *nativeSessionProjections) source(key string) *nativeSessionValue {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cellLocked(key).source
}
func (p *nativeSessionProjections) seqOf(key string) int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if cell := p.cells[key]; cell != nil {
		return cell.seq
	}
	return -1
}
func (p *nativeSessionProjections) apply(key string, value any, seq int64) bool {
	p.mu.Lock()
	cell := p.cellLocked(key)
	if cell.present && seq <= cell.seq {
		p.mu.Unlock()
		return false
	}
	cell.seq = seq
	cell.present = true
	notify := cell.source.store(value)
	p.mu.Unlock()
	notify()
	return true
}
func (p *nativeSessionProjections) baseline(values map[string]any, seq int64) {
	p.mu.Lock()
	updates := []func(){}
	for key, cell := range p.cells {
		if _, ok := values[key]; !ok && (!cell.present || cell.seq <= seq) {
			cell.present = false
			cell.seq = seq
			updates = append(updates, cell.source.store(nil))
		}
	}
	for key, value := range values {
		cell := p.cellLocked(key)
		if !cell.present || seq > cell.seq {
			cell.present = true
			cell.seq = seq
			updates = append(updates, cell.source.store(value))
		}
	}
	p.mu.Unlock()
	for _, notify := range updates {
		notify()
	}
}
func (p *nativeSessionProjections) values() map[string]any {
	p.mu.Lock()
	sources := map[string]*nativeSessionValue{}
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
func (p *nativeSessionProjections) DeferNotifications() func() {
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
			sources := []*nativeSessionValue{}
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
func (p *nativeSessionProjections) close() {
	p.mu.Lock()
	sources := []*nativeSessionValue{}
	for _, cell := range p.cells {
		sources = append(sources, cell.source)
	}
	p.mu.Unlock()
	for _, source := range sources {
		source.close()
	}
}
