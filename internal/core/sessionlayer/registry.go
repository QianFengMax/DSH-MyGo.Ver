// Package sessionlayer owns retained client session generations. References to
// one live generation share an asynchronous opening, but settle independently.
package sessionlayer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Options describes what one reference keeps alive.
type Options struct {
	// Source identifies the consumer that owns the reference.
	Source string
	// Connection reports whether this reference keeps the session connection.
	Connection bool
	// Facets lists independently counted work. Only true entries are retained.
	Facets map[string]bool
}

// Info is an owned snapshot of one generation's retention counts. Maps may be
// modified by the recipient without changing the registry or later snapshots.
type Info struct {
	ReferenceCount  int
	RetainedBy      map[string]int
	ConnectionCount int
	RetainedFacets  map[string]int
}

// SessionBinding is the borrowed session view exposed by one Reference.
// EventSource belongs to that reference and closes when it is released.
type SessionBinding struct {
	Session     any
	EventSource *EventSource
	Context     any
}

// Opener creates the shared session and scoped context for a generation, using
// the first reference's options. Use ContextOpener for cancellable opening.
type Opener func(sessionID string, opts Options) (session any, sessionContext any, err error)

// ContextOpener constructs one generation. SetContextOpener runs it in the
// background; SetMaterializer uses it only for synchronous lightweight scope
// construction. ctx lives until the last reference is released, or initialization
// fails. An opener that returns resources with an error must return its Session
// implementing Lifecycle so the registry can dispose those resources.
type ContextOpener func(ctx context.Context, sessionID string, opts Options) (session any, sessionContext any, err error)

// Lifecycle is implemented by an opener's Session to own external session work.
// RetentionChanged receives every retain/release snapshot in generation order,
// including changes made while opening, and finally a zero snapshot. Dispose
// follows that final notification, or cleans up an opening failure. Both run
// serially outside registry locks and may reenter registry methods. A blocking
// hook delays this generation's notifications, never Retain or Release. Without
// ReferenceReadiness, initial notifications finish before references are ready.
// With it, each reference can finish after its own retain notification, without
// waiting for later notifications. A hook panic becomes Reference.Err and stops
// retention delivery, but Dispose is still attempted exactly once.
type Lifecycle interface {
	RetentionChanged(Info)
	Dispose()
}

// ReferenceReadiness optionally gates each reference after its own retain has
// reached Lifecycle. A disconnected reference can become ready immediately,
// while a later connected reference waits for its connection attempt. Failures
// affect only that reference. ctx cancels on release or when WaitReady returns;
// persistent work must use the ContextOpener's generation context instead.
// WaitReady runs outside locks and lifecycle delivery, and may reenter Registry.
type ReferenceReadiness interface {
	WaitReady(ctx context.Context, opts Options) error
}

// ErrNilOperation is returned by Using when its operation callback is nil.
var ErrNilOperation = errors.New("sessionlayer: nil operation")

// ErrReleased is returned by a released reference, including during opening.
var ErrReleased = errors.New("sessionlayer: reference released")

type retentionChange struct {
	info Info
	ref  *Reference // Only retain notifications activate a readiness waiter.
}

type entry struct {
	id     string
	ctx    context.Context
	cancel context.CancelFunc
	wake   chan struct{}

	// All mutable generation and Reference state is protected by Registry.mu.
	refs           map[*Reference]struct{}
	session        any
	sessionContext any
	openErr        error
	settled        bool
	retired        bool
	finished       bool
	notifications  []retentionChange
	readiness      ReferenceReadiness
}

// Registry owns one live generation per id. Its zero value is ready to use.
type Registry struct {
	mu           sync.Mutex
	entries      map[string]*entry
	opener       ContextOpener
	materializer ContextOpener
}

// New returns an empty registry. Without an opener or materializer, references
// are ready synchronously and expose no external Session or Context.
func New() *Registry {
	return &Registry{entries: make(map[string]*entry)}
}

// SetOpener installs a legacy opener for future generations. Passing nil
// restores immediate opening. Already-created generations keep their opener.
func (r *Registry) SetOpener(opener Opener) {
	if opener == nil {
		r.SetContextOpener(nil)
		return
	}
	r.SetContextOpener(func(_ context.Context, id string, opts Options) (any, any, error) {
		return opener(id, opts)
	})
}

// SetContextOpener installs a cancellable opener for future generations and
// replaces any legacy opener or materializer. Passing nil restores immediate opening.
func (r *Registry) SetContextOpener(opener ContextOpener) {
	r.mu.Lock()
	r.opener = opener
	r.materializer = nil
	r.mu.Unlock()
}

// SetMaterializer installs synchronous lightweight scope construction for future
// generations, replacing any opener. Retain calls it once under the registry
// lock, so it must not perform network work, call external callbacks, or reenter
// Registry. It may only construct/register the scope. Session and Context are
// borrowed immediately after Retain; lifecycle hooks and readiness still run in
// the background. Returned partial resources are disposed through Lifecycle on
// error. Passing nil restores immediate opening without a Session or Context.
func (r *Registry) SetMaterializer(materializer ContextOpener) {
	r.mu.Lock()
	r.materializer = materializer
	r.opener = nil
	r.mu.Unlock()
}

// Retain acquires an independent reference without waiting for network opening
// or lifecycle hooks. A configured materializer constructs its scope before
// returning. References for a live id share one scope and opening attempt.
func (r *Registry) Retain(id string, opts Options) *Reference {
	facets := trueFacets(opts.Facets)
	openOpts := cloneOptions(opts)
	r.mu.Lock()
	if r.entries == nil {
		r.entries = make(map[string]*entry)
	}
	e := r.entries[id]
	start := e == nil
	var opener ContextOpener
	if start {
		ctx, cancel := context.WithCancel(context.Background())
		opener = r.opener
		e = &entry{
			id: id, ctx: ctx, cancel: cancel,
			wake: make(chan struct{}, 1), refs: make(map[*Reference]struct{}),
			settled:  opener == nil && r.materializer == nil,
			finished: opener == nil && r.materializer == nil,
		}
		r.entries[id] = e
		if materializer := r.materializer; materializer != nil {
			session, sessionContext, err := invokeOpener(materializer, ctx, id, openOpts)
			if err == nil {
				e.session, e.sessionContext = session, sessionContext
			}
			// The background opening path owns lifecycle delivery and cleanup;
			// construction has already completed and must not run a second time.
			opener = func(context.Context, string, Options) (any, any, error) {
				return session, sessionContext, err
			}
		}
	}
	ready := make(chan struct{})
	refCtx, cancelRef := context.WithCancel(e.ctx)
	ref := &Reference{
		SessionID: id, Ready: ready, ready: ready,
		registry: r, entry: e, eventSource: newEventSource(),
		source: opts.Source, connection: opts.Connection, facets: facets,
		ctx: refCtx, cancel: cancelRef, opts: cloneOptions(opts),
	}
	e.refs[ref] = struct{}{}
	r.retentionChangedLocked(e, ref)
	r.mu.Unlock()
	if start && opener != nil {
		go r.openGeneration(e, openOpts, opener)
	}
	return ref
}

// Using retains id, waits for readiness or ctx cancellation, calls op, and
// releases on every exit path. A panic from op propagates after release.
func (r *Registry) Using(ctx context.Context, id string, opts Options, op func(*Reference) error) error {
	if op == nil {
		return ErrNilOperation
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	ref := r.Retain(id, opts)
	defer ref.Release()
	select {
	case <-ref.Ready:
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ref.Err(); err != nil {
		return err
	}
	return op(ref)
}

// RetainInfo returns owned counts for id without creating a generation. An id
// without live references returns zero counts and empty maps.
func (r *Registry) RetainInfo(id string) Info {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e := r.entries[id]; e != nil {
		return retentionInfo(e)
	}
	return newInfo()
}

// Publish synchronously delivers an event to live references. Subscribers run
// outside registry locks; callbacks already in flight may finish after release.
func (r *Registry) Publish(id string, event any) {
	r.mu.Lock()
	e := r.entries[id]
	if e == nil {
		r.mu.Unlock()
		return
	}
	sources := make([]*EventSource, 0, len(e.refs))
	for ref := range e.refs {
		sources = append(sources, ref.eventSource)
	}
	r.mu.Unlock()
	for _, source := range sources {
		source.publish(event)
	}
}

func (r *Registry) retentionChangedLocked(e *entry, ref *Reference) {
	if e.finished {
		if ref != nil {
			ref.activated = true
			r.startReadinessLocked(ref)
		}
		return
	}
	e.notifications = append(e.notifications, retentionChange{info: retentionInfo(e), ref: ref})
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (r *Registry) settleLocked(e *entry) {
	e.settled = true
	for ref := range e.refs {
		r.startReadinessLocked(ref)
	}
}

func (r *Registry) startReadinessLocked(ref *Reference) {
	if ref.released || ref.readyClosed || !ref.entry.settled {
		return
	}
	if ref.entry.openErr != nil {
		ref.settleLocked()
		return
	}
	if ref.waiting || !ref.activated {
		return
	}
	if ref.entry.readiness == nil {
		ref.settleLocked()
		return
	}
	ref.waiting = true
	go ref.waitReady(ref.entry.readiness)
}

func (r *Registry) openGeneration(e *entry, opts Options, opener ContextOpener) {
	session, sessionContext, err := invokeOpener(opener, e.ctx, e.id, opts)
	lifecycle, _ := session.(Lifecycle)
	r.mu.Lock()
	if err != nil {
		e.openErr = err
		e.finished = true
		e.notifications = nil
		r.settleLocked(e)
		r.mu.Unlock()
		e.cancel()
		r.disposeGeneration(e, lifecycle)
		return
	}
	if !e.retired {
		e.session, e.sessionContext = session, sessionContext
		e.readiness, _ = session.(ReferenceReadiness)
		if e.readiness != nil {
			e.settled = true
		}
	}
	r.mu.Unlock()

	// This goroutine alone invokes this generation's lifecycle. Mutators only
	// append owned snapshots and signal wake, so callbacks can safely reenter.
	for {
		r.mu.Lock()
		pending := e.notifications
		e.notifications = nil
		if len(pending) == 0 {
			r.settleLocked(e)
			if e.retired || lifecycle == nil {
				e.finished = true
				retired := e.retired
				r.mu.Unlock()
				if retired {
					e.cancel()
				}
				r.disposeGeneration(e, lifecycle)
				return
			}
		}
		r.mu.Unlock()
		for _, change := range pending {
			var err error
			if lifecycle != nil {
				err = invokeLifecycle("retention hook", func() { lifecycle.RetentionChanged(change.info) })
			}
			if err != nil {
				r.mu.Lock()
				e.openErr = err
				e.session, e.sessionContext = nil, nil
				e.readiness = nil
				e.finished = true
				e.notifications = nil
				r.settleLocked(e)
				r.mu.Unlock()
				e.cancel()
				r.disposeGeneration(e, lifecycle)
				return
			}
			if change.ref != nil {
				r.mu.Lock()
				change.ref.activated = true
				r.startReadinessLocked(change.ref)
				r.mu.Unlock()
			}
		}
		if len(pending) == 0 {
			<-e.wake
		}
	}
}

func (r *Registry) disposeGeneration(e *entry, lifecycle Lifecycle) {
	if lifecycle == nil {
		return
	}
	if err := invokeLifecycle("dispose hook", lifecycle.Dispose); err != nil {
		r.mu.Lock()
		e.openErr = errors.Join(e.openErr, err)
		r.mu.Unlock()
	}
}

func invokeOpener(opener ContextOpener, ctx context.Context, id string, opts Options) (session, sessionContext any, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("sessionlayer: opener panicked: %v", recovered)
		}
	}()
	return opener(ctx, id, opts)
}

func invokeLifecycle(name string, fn func()) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("sessionlayer: %s panicked: %v", name, recovered)
		}
	}()
	fn()
	return nil
}

func retentionInfo(e *entry) Info {
	info := newInfo()
	info.ReferenceCount = len(e.refs)
	for ref := range e.refs {
		info.RetainedBy[ref.source]++
		if ref.connection {
			info.ConnectionCount++
		}
		for _, facet := range ref.facets {
			info.RetainedFacets[facet]++
		}
	}
	return info
}

func newInfo() Info {
	return Info{RetainedBy: make(map[string]int), RetainedFacets: make(map[string]int)}
}

func cloneOptions(opts Options) Options {
	cloned := opts
	if opts.Facets != nil {
		cloned.Facets = make(map[string]bool, len(opts.Facets))
		for name, retained := range opts.Facets {
			cloned.Facets[name] = retained
		}
	}
	return cloned
}

func trueFacets(facets map[string]bool) []string {
	var names []string
	for name, retained := range facets {
		if retained {
			names = append(names, name)
		}
	}
	return names
}
