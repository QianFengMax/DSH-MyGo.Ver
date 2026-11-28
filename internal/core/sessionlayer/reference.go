package sessionlayer

import "context"

// Reference is one independently settled use of a generation. It is safe for
// concurrent use, must not be copied, and becomes inert after Release.
type Reference struct {
	// SessionID identifies the retained session.
	SessionID string
	// Ready closes after opening and retention delivery settle, followed by this
	// reference's optional WaitReady, or immediately on release. With WaitReady,
	// only this reference's retain notification must finish. Check Err.
	// Each reference has its own channel, even when opening is shared.
	Ready <-chan struct{}

	registry    *Registry
	entry       *entry
	eventSource *EventSource
	source      string
	connection  bool
	facets      []string
	ready       chan struct{}
	readyClosed bool
	released    bool
	activated   bool
	waiting     bool
	readyErr    error
	ctx         context.Context
	cancel      context.CancelFunc
	opts        Options
}

// Binding returns the borrowed session binding, or nil after release. Session
// and Context may be nil while opening is pending or after an opening failure.
// EventSource is available immediately and belongs only to this reference.
func (ref *Reference) Binding() *SessionBinding {
	if ref == nil || ref.registry == nil {
		return nil
	}
	r := ref.registry
	r.mu.Lock()
	defer r.mu.Unlock()
	if ref.released || ref.entry == nil || ref.entry.retired {
		return nil
	}
	return &SessionBinding{
		Session: ref.entry.session, Context: ref.entry.sessionContext,
		EventSource: ref.eventSource,
	}
}

// Err returns ErrReleased after release, a generation opening/lifecycle failure,
// or this reference's readiness failure. It returns nil while pending or after
// success. A per-reference readiness failure does not affect other references.
func (ref *Reference) Err() error {
	if ref == nil || ref.registry == nil {
		return ErrReleased
	}
	r := ref.registry
	r.mu.Lock()
	defer r.mu.Unlock()
	if ref.released || ref.entry == nil || ref.entry.retired {
		return ErrReleased
	}
	if ref.entry.openErr != nil {
		return ref.entry.openErr
	}
	return ref.readyErr
}

// Release idempotently ends this reference, closes its Ready, and invalidates
// its subscriptions. The last release removes its generation and cancels its
// context immediately; ordered final notifications and disposal run outside
// registry locks. A replacement generation can open before old work returns.
func (ref *Reference) Release() {
	if ref == nil || ref.registry == nil {
		return
	}
	r := ref.registry
	r.mu.Lock()
	if ref.released {
		r.mu.Unlock()
		return
	}
	ref.released = true
	ref.settleLocked()
	e := ref.entry
	var cancel func()
	if e != nil && !e.retired {
		delete(e.refs, ref)
		if len(e.refs) == 0 {
			e.retired = true
			if r.entries[e.id] == e {
				delete(r.entries, e.id)
			}
			e.session, e.sessionContext = nil, nil
			e.readiness = nil
			cancel = e.cancel
		}
		r.retentionChangedLocked(e, nil)
	}
	ref.entry = nil
	r.mu.Unlock()
	ref.cancel()
	if cancel != nil {
		cancel()
	}
	ref.eventSource.close()
}

func (ref *Reference) waitReady(readiness ReferenceReadiness) {
	var err error
	if panicErr := invokeLifecycle("readiness hook", func() { err = readiness.WaitReady(ref.ctx, ref.opts) }); panicErr != nil {
		err = panicErr
	}
	ref.cancel()
	r := ref.registry
	r.mu.Lock()
	if !ref.released && !ref.readyClosed {
		ref.readyErr = err
		ref.settleLocked()
	}
	r.mu.Unlock()
}

func (ref *Reference) settleLocked() {
	if !ref.readyClosed {
		ref.readyClosed = true
		close(ref.ready)
	}
}
