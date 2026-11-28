package main

import (
	"context"
	"errors"
	"sync"

	"dsh-mygo/internal/nativeplugin"
	"dsh-mygo/internal/sessionlayer"
)

type nativeSessionLease struct {
	catalog     *nativeSessionCatalog
	ref         *sessionlayer.Reference
	ctx         context.Context
	cancel      context.CancelFunc
	mu          sync.Mutex
	scope       *nativeSessionScope
	released    bool
	ready       chan struct{}
	readyClosed bool
	stops       []func()
	snapshots   *nativeSessionMapSource
	events      *nativeSessionMapSource
	projections map[string]*nativeSessionValue
}

func newNativeSessionLease(c *nativeSessionCatalog, ref *sessionlayer.Reference) *nativeSessionLease {
	ctx, cancel := context.WithCancel(c.ctx)
	snapshot := nativeColdSessionSnapshot(ref.SessionID)
	snapshot["openState"] = "loading"
	l := &nativeSessionLease{catalog: c, ref: ref, ctx: ctx, cancel: cancel, ready: make(chan struct{}), snapshots: newNativeSessionMapSource(snapshot), events: newNativeSessionMapSource(map[string]any{"entries": []any{}, "hasMore": false, "revision": 0, "change": map[string]any{"kind": "replace", "entries": []any{}}}), projections: map[string]*nativeSessionValue{}}
	go func() {
		defer l.settleReady()
		select {
		case <-ctx.Done():
			l.Release()
			return
		case <-ref.Ready:
		}
		if ref.Err() != nil {
			return
		}
		binding := ref.Binding()
		if binding == nil {
			return
		}
		scope, _ := binding.Session.(*nativeSessionScope)
		if scope != nil {
			l.attach(scope)
		}
	}()
	return l
}
func (l *nativeSessionLease) attach(scope *nativeSessionScope) {
	l.mu.Lock()
	if l.released {
		l.mu.Unlock()
		return
	}
	l.scope = scope
	l.stops = append(l.stops, scope.stateSource.Subscribe(func(snapshot map[string]any) { l.snapshots.set(snapshot) }), scope.events.Subscribe(func(snapshot map[string]any) { l.events.set(snapshot) }))
	initial := []func(){func() { l.snapshots.set(scope.Snapshot()) }, func() { l.events.set(scope.events.Snapshot()) }}
	for key, target := range l.projections {
		source := scope.projections.source(key)
		target := target
		l.stops = append(l.stops, source.Subscribe(func(value any) { target.set(value) }))
		initial = append(initial, func() { target.set(source.Snapshot()) })
	}
	l.mu.Unlock()
	for _, update := range initial {
		update()
	}
}
func (l *nativeSessionLease) SessionID() string      { return l.ref.SessionID }
func (l *nativeSessionLease) Ready() <-chan struct{} { return l.ready }
func (l *nativeSessionLease) settleReady() {
	l.mu.Lock()
	if !l.readyClosed {
		l.readyClosed = true
		close(l.ready)
	}
	l.mu.Unlock()
}
func (l *nativeSessionLease) Err() error { return l.ref.Err() }
func (l *nativeSessionLease) Snapshot() map[string]any {
	if scope := l.boundScope(); scope != nil {
		return scope.Snapshot()
	}
	return l.snapshots.Snapshot()
}
func (l *nativeSessionLease) Events() nativeplugin.SessionEventSource { return l.events }
func (l *nativeSessionLease) Subscribe(f func(map[string]any)) func() {
	return l.snapshots.Subscribe(f)
}
func (l *nativeSessionLease) boundScope() *nativeSessionScope {
	l.mu.Lock()
	scope := l.scope
	released := l.released
	l.mu.Unlock()
	if released {
		return nil
	}
	if scope != nil {
		return scope
	}
	if binding := l.ref.Binding(); binding != nil {
		scope, _ = binding.Session.(*nativeSessionScope)
	}
	return scope
}
func (l *nativeSessionLease) Call(ctx context.Context, method string, args []any) (any, error) {
	if method != "beginSubmission" && method != "consumeOlder" {
		if ctx == nil {
			ctx = context.Background()
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-l.ctx.Done():
			return nil, sessionlayer.ErrReleased
		case <-l.ready:
		}
	}
	if err := l.ref.Err(); err != nil {
		return nil, err
	}
	scope := l.boundScope()
	if scope == nil {
		return nil, errors.New("session binding is not ready")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return scope.Call(ctx, method, args)
}
func (l *nativeSessionLease) Projection(key string) nativeplugin.SessionValueSource {
	l.mu.Lock()
	if value := l.projections[key]; value != nil {
		l.mu.Unlock()
		return value
	}
	target := newNativeSessionValue(nil)
	l.projections[key] = target
	scope := l.scope
	if scope != nil && !l.released {
		source := scope.projections.source(key)
		l.stops = append(l.stops, source.Subscribe(func(value any) { target.set(value) }))
		l.mu.Unlock()
		target.set(source.Snapshot())
		return target
	}
	released := l.released
	l.mu.Unlock()
	if released {
		target.close()
	}
	return target
}
func (l *nativeSessionLease) Release() {
	l.mu.Lock()
	if l.released {
		l.mu.Unlock()
		return
	}
	l.released = true
	stops := l.stops
	l.stops = nil
	values := []*nativeSessionValue{}
	for _, value := range l.projections {
		values = append(values, value)
	}
	l.mu.Unlock()
	l.cancel()
	l.settleReady()
	for _, stop := range stops {
		stop()
	}
	l.snapshots.close()
	l.events.close()
	for _, value := range values {
		value.close()
	}
	l.ref.Release()
	l.catalog.notifyRetention(l.SessionID())
}
