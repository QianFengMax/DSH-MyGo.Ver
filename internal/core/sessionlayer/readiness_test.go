package sessionlayer

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
)

type readinessSession struct {
	*lifecycleFuncs
	wait func(context.Context, Options) error
}

func (s *readinessSession) WaitReady(ctx context.Context, opts Options) error {
	return s.wait(ctx, opts)
}

func TestColdReferenceReadyBeforeLaterInitialConnectionCompletes(t *testing.T) {
	r := New()
	openGate := make(chan struct{})
	openStarted := make(chan struct{})
	connectionGate := make(chan struct{})
	connectionStarted := make(chan struct{})
	disposed := make(chan struct{})
	var connected atomic.Bool
	var connectedWaits atomic.Int32
	session := &readinessSession{
		lifecycleFuncs: &lifecycleFuncs{
			changed: func(info Info) {
				if info.ConnectionCount > 0 && !connected.Load() {
					close(connectionStarted)
					<-connectionGate
					connected.Store(true)
				}
			},
			dispose: func() { close(disposed) },
		},
		wait: func(_ context.Context, opts Options) error {
			if !opts.Connection {
				return nil
			}
			connectedWaits.Add(1)
			if !connected.Load() {
				return errors.New("connected readiness ran before its lifecycle completed")
			}
			return nil
		},
	}
	r.SetOpener(func(string, Options) (any, any, error) {
		close(openStarted)
		<-openGate
		return session, nil, nil
	})
	cold := r.Retain("id", Options{Source: "gateway"})
	defer cold.Release()
	receive(t, openStarted)
	view := r.Retain("id", Options{Source: "view", Connection: true})
	defer view.Release()
	close(openGate)
	receive(t, connectionStarted)
	defer func() {
		close(connectionGate)
		waitReady(t, view)
		view.Release()
		cold.Release()
		receive(t, disposed)
	}()
	// Both retains preceded scope materialization. A later connected retain's
	// blocked lifecycle must not delay the earlier disconnected reference.
	waitReady(t, cold)
	if cold.Err() != nil || cold.Binding().Session != session {
		t.Fatalf("cold reference failed: error=%v binding=%+v", cold.Err(), cold.Binding())
	}
	select {
	case <-view.Ready:
		t.Fatal("connected reference became ready before its lifecycle completed")
	default:
	}
	if connectedWaits.Load() != 0 {
		t.Fatal("connected readiness started before its retain notification completed")
	}
}

func TestColdGenerationLaterConnectedReferencesWaitIndependently(t *testing.T) {
	r := New()
	connectionGate := make(chan struct{})
	waitStarted := make(chan string, 4)
	disposed := make(chan struct{})
	var connected atomic.Bool
	var generationCtx context.Context
	wantErr := errors.New("only this reference failed")
	session := &readinessSession{
		lifecycleFuncs: &lifecycleFuncs{
			changed: func(info Info) { connected.Store(info.ConnectionCount > 0) },
			dispose: func() { close(disposed) },
		},
		wait: func(ctx context.Context, opts Options) error {
			if !opts.Connection {
				return nil
			}
			if !connected.Load() {
				return errors.New("readiness ran before its retain lifecycle transition")
			}
			waitStarted <- opts.Source
			if opts.Source == "fails" {
				return wantErr
			}
			select {
			case <-connectionGate:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}
	r.SetContextOpener(func(ctx context.Context, _ string, _ Options) (any, any, error) {
		generationCtx = ctx
		return session, nil, nil
	})
	cold := r.Retain("id", Options{Source: "gateway"})
	defer cold.Release()
	waitReady(t, cold)
	if cold.Err() != nil || connected.Load() {
		t.Fatalf("cold reference connected or failed: connected=%v error=%v", connected.Load(), cold.Err())
	}
	view := r.Retain("id", Options{Source: "view", Connection: true})
	defer view.Release()
	if source := receive(t, waitStarted); source != "view" {
		t.Fatalf("connected waiter=%q", source)
	}
	select {
	case <-view.Ready:
		t.Fatal("later connection reference reused the cold generation's readiness")
	default:
	}
	failed := r.Retain("id", Options{Source: "fails", Connection: true})
	defer failed.Release()
	if source := receive(t, waitStarted); source != "fails" {
		t.Fatalf("failed waiter=%q", source)
	}
	waitReady(t, failed)
	if !errors.Is(failed.Err(), wantErr) || cold.Err() != nil || view.Err() != nil {
		t.Fatalf("per-reference failure leaked: failed=%v cold=%v view=%v", failed.Err(), cold.Err(), view.Err())
	}
	close(connectionGate)
	waitReady(t, view)
	if view.Err() != nil || generationCtx.Err() != nil {
		t.Fatalf("surviving connected reference failed: %v generation=%v", view.Err(), generationCtx.Err())
	}
	view.Release()
	failed.Release()
	cold.Release()
	receive(t, disposed)
	if connected.Load() {
		t.Fatal("final zero retention did not disconnect external work")
	}
}

func TestReleaseCancelsOnlyItsReadinessWaiter(t *testing.T) {
	r := New()
	started := make(chan string, 2)
	canceled := make(chan string, 2)
	succeed := make(chan struct{})
	session := &readinessSession{
		lifecycleFuncs: &lifecycleFuncs{},
		wait: func(ctx context.Context, opts Options) error {
			started <- opts.Source
			select {
			case <-ctx.Done():
				canceled <- opts.Source
				return ctx.Err()
			case <-succeed:
				return nil
			}
		},
	}
	r.SetOpener(func(string, Options) (any, any, error) { return session, nil, nil })
	first := r.Retain("id", Options{Source: "first"})
	receive(t, started)
	second := r.Retain("id", Options{Source: "second"})
	defer second.Release()
	receive(t, started)
	first.Release()
	waitReady(t, first)
	if source := receive(t, canceled); source != "first" {
		t.Fatalf("release canceled another reference's wait: %q", source)
	}
	if !errors.Is(first.Err(), ErrReleased) {
		t.Fatalf("released readiness error=%v", first.Err())
	}
	select {
	case <-second.Ready:
		t.Fatal("one release settled another reference's readiness")
	default:
	}
	close(succeed)
	waitReady(t, second)
	if second.Err() != nil {
		t.Fatalf("surviving readiness failed: %v", second.Err())
	}
}

func TestReadinessReceivesOwnedReferenceOptions(t *testing.T) {
	r := New()
	gate := make(chan struct{})
	started := make(chan struct{})
	session := &readinessSession{
		lifecycleFuncs: &lifecycleFuncs{},
		wait: func(_ context.Context, opts Options) error {
			if !opts.Facets["conversation"] || opts.Source != "view" || !opts.Connection {
				return errors.New("reference readiness options were changed")
			}
			return nil
		},
	}
	r.SetOpener(func(_ string, opts Options) (any, any, error) {
		close(started)
		<-gate
		delete(opts.Facets, "conversation")
		return session, nil, nil
	})
	opts := Options{Source: "view", Connection: true, Facets: map[string]bool{"conversation": true}}
	ref := r.Retain("id", opts)
	defer ref.Release()
	receive(t, started)
	delete(opts.Facets, "conversation")
	close(gate)
	waitReady(t, ref)
	if ref.Err() != nil {
		t.Fatal(ref.Err())
	}
	if got := r.RetainInfo("id").RetainedFacets["conversation"]; got != 1 {
		t.Fatalf("caller/opener changed retained facets: %d", got)
	}
}

func TestReadinessPanicFailsOnlyThatReference(t *testing.T) {
	r := New()
	session := &readinessSession{
		lifecycleFuncs: &lifecycleFuncs{},
		wait: func(_ context.Context, opts Options) error {
			if opts.Source == "panics" {
				panic("readiness boom")
			}
			return nil
		},
	}
	r.SetOpener(func(string, Options) (any, any, error) { return session, nil, nil })
	failed := r.Retain("id", Options{Source: "panics"})
	defer failed.Release()
	healthy := r.Retain("id", Options{Source: "healthy"})
	defer healthy.Release()
	waitReady(t, failed)
	waitReady(t, healthy)
	if err := failed.Err(); err == nil || !strings.Contains(err.Error(), "readiness hook panicked") {
		t.Fatalf("readiness panic lost: %v", err)
	}
	if healthy.Err() != nil || healthy.Binding().Session != session {
		t.Fatalf("reference panic damaged shared generation: err=%v binding=%+v", healthy.Err(), healthy.Binding())
	}
}

func TestLifecycleFailureSettlesAlreadyWaitingReferences(t *testing.T) {
	r := New()
	gate := make(chan struct{})
	started := make(chan struct{})
	returned := make(chan struct{})
	disposed := make(chan struct{})
	var notifications int
	session := &readinessSession{
		lifecycleFuncs: &lifecycleFuncs{
			changed: func(Info) {
				notifications++
				if notifications == 2 {
					panic("connection lifecycle failed")
				}
			},
			dispose: func() { close(disposed) },
		},
		wait: func(context.Context, Options) error {
			close(started)
			<-gate // Registry failure must settle Ready even if this ignores cancel.
			defer close(returned)
			return nil
		},
	}
	r.SetOpener(func(string, Options) (any, any, error) { return session, nil, nil })
	first := r.Retain("id", Options{})
	defer first.Release()
	receive(t, started)
	second := r.Retain("id", Options{})
	defer second.Release()
	waitReady(t, first)
	waitReady(t, second)
	receive(t, disposed)
	if first.Err() == nil || second.Err() == nil || first.Binding().Session != nil {
		t.Fatalf("generation failure did not settle waiters: first=%v second=%v binding=%+v", first.Err(), second.Err(), first.Binding())
	}
	close(gate)
	receive(t, returned)
	if first.Err() == nil {
		t.Fatal("late readiness success cleared generation failure")
	}
}

func TestLateReadinessCannotSettleReplacementGeneration(t *testing.T) {
	r := New()
	oldGate := make(chan struct{})
	newGate := make(chan struct{})
	oldStarted := make(chan struct{})
	newStarted := make(chan struct{})
	oldReturned := make(chan struct{})
	var opens atomic.Int32
	oldSession := &readinessSession{
		lifecycleFuncs: &lifecycleFuncs{},
		wait: func(context.Context, Options) error {
			close(oldStarted)
			<-oldGate // Simulate an external waiter that completes after cancellation.
			defer close(oldReturned)
			return errors.New("stale readiness failure")
		},
	}
	newSession := &readinessSession{
		lifecycleFuncs: &lifecycleFuncs{},
		wait: func(context.Context, Options) error {
			close(newStarted)
			<-newGate
			return nil
		},
	}
	r.SetOpener(func(string, Options) (any, any, error) {
		if opens.Add(1) == 1 {
			return oldSession, nil, nil
		}
		return newSession, nil, nil
	})
	old := r.Retain("same", Options{})
	receive(t, oldStarted)
	old.Release()
	fresh := r.Retain("same", Options{})
	defer fresh.Release()
	receive(t, newStarted)
	close(oldGate)
	receive(t, oldReturned)
	select {
	case <-fresh.Ready:
		t.Fatal("old readiness completion settled the replacement")
	default:
	}
	if !errors.Is(old.Err(), ErrReleased) || fresh.Err() != nil || fresh.Binding().Session != newSession {
		t.Fatalf("late readiness crossed generations: old=%v fresh=%v binding=%+v", old.Err(), fresh.Err(), fresh.Binding())
	}
	close(newGate)
	waitReady(t, fresh)
	if fresh.Err() != nil {
		t.Fatalf("replacement readiness failed: %v", fresh.Err())
	}
}

func TestInflightEventCallbackCanFinishAfterRelease(t *testing.T) {
	r := New()
	ref := r.Retain("id", Options{})
	entered := make(chan struct{})
	unblock := make(chan struct{})
	finished := make(chan struct{})
	var calls atomic.Int32
	ref.Binding().EventSource.Subscribe(func(any) {
		calls.Add(1)
		close(entered)
		<-unblock
	})
	go func() {
		r.Publish("id", "inflight")
		close(finished)
	}()
	receive(t, entered)
	ref.Release()
	r.Publish("id", "released")
	close(unblock)
	receive(t, finished)
	if calls.Load() != 1 {
		t.Fatalf("released subscription received later event: %d", calls.Load())
	}
}
