package sessionlayer

import "sync"

type subscriber struct {
	fn     func(any)
	active bool
}

// EventSource delivers events to subscriptions owned by one reference.
// Subscribe is safe for concurrent use and after the source is closed; a
// subscription created after close never receives an event. The returned
// unsubscribe function is idempotent.
type EventSource struct {
	mu          sync.Mutex
	closed      bool
	subscribers []*subscriber
}

func newEventSource() *EventSource {
	return &EventSource{}
}

// Subscribe registers fn for events published to the owning reference. It
// returns a function that removes the subscription. A nil callback is ignored.
func (s *EventSource) Subscribe(fn func(any)) func() {
	if s == nil || fn == nil {
		return func() {}
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	sub := &subscriber{fn: fn, active: true}
	s.subscribers = append(s.subscribers, sub)
	s.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() { s.unsubscribe(sub) })
	}
}

func (s *EventSource) unsubscribe(sub *subscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !sub.active {
		return
	}
	sub.active = false
	sub.fn = nil
	for i, candidate := range s.subscribers {
		if candidate == sub {
			copy(s.subscribers[i:], s.subscribers[i+1:])
			s.subscribers[len(s.subscribers)-1] = nil
			s.subscribers = s.subscribers[:len(s.subscribers)-1]
			break
		}
	}
}

func (s *EventSource) publish(event any) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	subscribers := make([]*subscriber, len(s.subscribers))
	copy(subscribers, s.subscribers)
	s.mu.Unlock()

	for _, sub := range subscribers {
		s.mu.Lock()
		if s.closed || !sub.active {
			s.mu.Unlock()
			continue
		}
		fn := sub.fn
		s.mu.Unlock()
		fn(event)
	}
}

func (s *EventSource) close() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.closed = true
	for _, sub := range s.subscribers {
		sub.active = false
		sub.fn = nil
	}
	s.subscribers = nil
}
