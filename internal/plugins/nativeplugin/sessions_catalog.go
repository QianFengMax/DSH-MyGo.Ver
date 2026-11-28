package nativeplugin

import "context"

// SessionsCatalog is the shell side of ctx.sessions. The native plugin runtime
// owns the JavaScript reference objects, Promises and event subscriptions; the
// shell owns session catalog data, Host calls, and the retained scope lifetime.
// A nil catalog makes ctx.sessions unavailable.
type SessionsCatalog interface {
	// List returns the catalog rows in display order.
	List() []map[string]any
	// Snapshot returns one session's SessionSnapshot-shaped value.
	Snapshot(id string) (map[string]any, bool)
	// Open loads a session's history, blocking until it is ready or failing.
	Open(id string) error
	// Retain acquires one reference. The lease is ready when Ready closes.
	Retain(id, source string, connection bool, facets []string) (SessionLease, error)
	// Create asks the Host for a new session.
	Create(cwd, preset string) (string, error)
	// Fork asks the Host to fork at the inclusive boundary, 0 for latest.
	Fork(id string, atSeq int64) (string, error)
	// Search runs the Host's visible message-content search.
	Search(query string) (map[string]any, error)
	// RetainInfo reports local reference counts for one session.
	RetainInfo(id string) map[string]any
}

// SessionLease is one shell-owned retained reference.
type SessionLease interface {
	SessionID() string
	// Ready closes once the initial history open settles.
	Ready() <-chan struct{}
	// Snapshot is the current SessionSnapshot-shaped value.
	Snapshot() map[string]any
	// Events is the contiguous event window source for this binding.
	Events() SessionEventSource
	// Release drops this reference once.
	Release()
}

// SessionLeaseReadiness reports the error once Ready closes.
type SessionLeaseReadiness interface{ Err() error }

// SessionLeaseOperations supplies session actions. beginSubmission and
// consumeOlder are local synchronous actions; all other actions may block.
// Callback arguments supplied by the VM are safe to invoke from any goroutine.
type SessionLeaseOperations interface {
	Call(context.Context, string, []any) (any, error)
}

// SessionLeaseSnapshots observes changes to a lease's session snapshot.
type SessionLeaseSnapshots interface {
	Subscribe(func(map[string]any)) func()
}

// SessionValueSource observes an arbitrary projection value; nil means absent.
type SessionValueSource interface {
	Snapshot() any
	Subscribe(func(any)) func()
}

// SessionLeaseProjections provides identity-stable projection sources.
type SessionLeaseProjections interface {
	Projection(string) SessionValueSource
}

// SessionsSearchContext gives each search an independent cancellation context.
type SessionsSearchContext interface {
	SearchContext(context.Context, string) (map[string]any, error)
}

// SessionsCatalogObservable observes the full catalog snapshot.
type SessionsCatalogObservable interface {
	ListSnapshot() map[string]any
	Subscribe(func()) func()
}

// SessionsRetainInfoObservable observes local reference count changes.
type SessionsRetainInfoObservable interface {
	SubscribeRetainInfo(string, func()) func()
}

// SessionEventSource is the observable event window behind one lease.
type SessionEventSource interface {
	Snapshot() map[string]any
	Subscribe(listener func(map[string]any)) func()
}
