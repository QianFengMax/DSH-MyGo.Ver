package app

import (
	"context"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
)

type nativeSessionRaceAttempt struct {
	ctx      context.Context
	complete chan nativeSessionConnection
}

// The transport can deliberately return a connection after cancellation. All
// reference, lifecycle, history and readiness objects remain production code.
func nativeSessionRaceBackend(t *testing.T) (*rootSessionBackend, <-chan *nativeSessionRaceAttempt) {
	t.Helper()
	done := make(chan struct{})
	t.Cleanup(func() { close(done) })
	attempts := make(chan *nativeSessionRaceAttempt, 4)
	backend := &rootSessionBackend{connect: func(ctx context.Context, _ string) (nativeSessionConnection, error) {
		attempt := &nativeSessionRaceAttempt{ctx: ctx, complete: make(chan nativeSessionConnection, 1)}
		select {
		case attempts <- attempt:
		case <-done:
			return nil, context.Canceled
		}
		select {
		case connection := <-attempt.complete:
			return connection, nil
		case <-done:
			return nil, context.Canceled
		}
	}}
	return backend, attempts
}

func nativeSessionRaceNext(t *testing.T, attempts <-chan *nativeSessionRaceAttempt) *nativeSessionRaceAttempt {
	t.Helper()
	select {
	case attempt := <-attempts:
		return attempt
	case <-time.After(3 * time.Second):
		t.Fatal("no connection attempt")
		return nil
	}
}

func nativeSessionRaceIntent(t *testing.T, scope *nativeSessionScope, desired bool, minVersion uint64) {
	t.Helper()
	rootEventually(t, "connection intent applied", func() bool {
		scope.mu.Lock()
		defer scope.mu.Unlock()
		return scope.connectionDesired == desired && scope.connectionVersion >= minVersion
	})
}

func nativeSessionRaceSend(t *testing.T, connection *rootSessionConnection, event dsh.Event) {
	t.Helper()
	select {
	case connection.events <- event:
	case <-time.After(3 * time.Second):
		t.Fatal("old connection did not consume event")
	}
}

func TestNativeSessionConnectionPendingFalseReturnsCold(t *testing.T) {
	t.Run("cancel pending connect without blocking false reference", func(t *testing.T) {
		started := make(chan context.Context, 1)
		cancelled := make(chan struct{})
		var once sync.Once
		c := rootCatalog(t, &rootSessionBackend{connect: func(ctx context.Context, _ string) (nativeSessionConnection, error) {
			started <- ctx
			<-ctx.Done()
			once.Do(func() { close(cancelled) })
			return nil, ctx.Err()
		}})
		guard := rootRetain(t, c, "s1", "guard", false)
		rootReady(t, guard)
		connected := rootRetain(t, c, "s1", "pending", true)
		var attemptContext context.Context
		select {
		case attemptContext = <-started:
		case <-time.After(3 * time.Second):
			t.Fatal("pending connect did not start")
		}
		// This reference's own lifecycle hook must run while the network is blocked.
		disconnected := rootRetain(t, c, "s1", "disconnected", false)
		rootReady(t, disconnected)
		connected.Release()
		rootAwait(t, attemptContext.Done(), "pending attempt cancellation")
		rootAwait(t, cancelled, "pending transport returned")
		rootEventually(t, "false intent clears loading", func() bool { return guard.Snapshot()["openState"] == "cold" })
		if guard.Snapshot()["openError"] != nil {
			t.Fatalf("cancelled attempt became an opening error: %v", guard.Snapshot())
		}
		if seqs := rootSeqs(guard.Events().Snapshot()); len(seqs) != 0 {
			t.Fatalf("cold reference retained event window: %v", seqs)
		}
	})
	t.Run("initial true false intents coalesce before worker can connect", func(t *testing.T) {
		attempted := make(chan struct{}, 1)
		c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) {
			attempted <- struct{}{}
			return rootConnection(rootWireSnapshot(99, 99, false)), nil
		}})
		guard := rootRetain(t, c, "s1", "guard", false)
		rootReady(t, guard)
		scope := guard.(*nativeSessionLease).boundScope()
		scope.connectionMu.Lock()
		locked := true
		defer func() {
			if locked {
				scope.connectionMu.Unlock()
			}
		}()
		connected := rootRetain(t, c, "s1", "transient", true)
		nativeSessionRaceIntent(t, scope, true, 1)
		connected.Release()
		nativeSessionRaceIntent(t, scope, false, 2)
		scope.connectionMu.Unlock()
		locked = false
		rootEventually(t, "coalesced false intent reaches cold", func() bool { return guard.Snapshot()["openState"] == "cold" })
		select {
		case <-attempted:
			t.Fatal("superseded true intent opened a transport")
		default:
		}
	})
}

func TestNativeSessionConnectionMergedReplacementRejectsOldOwner(t *testing.T) {
	t.Run("late cancelled connect cannot publish its snapshot", func(t *testing.T) {
		backend, attempts := nativeSessionRaceBackend(t)
		c := rootCatalog(t, backend)
		guard := rootRetain(t, c, "s1", "guard", false)
		rootReady(t, guard)
		scope := guard.(*nativeSessionLease).boundScope()
		var stale atomic.Bool
		stop := scope.events.Subscribe(func(window map[string]any) {
			for _, seq := range rootSeqs(window) {
				if seq == 900 {
					stale.Store(true)
				}
			}
		})
		defer stop()
		old := rootRetain(t, c, "s1", "old", true)
		first := nativeSessionRaceNext(t, attempts)
		old.Release()
		nativeSessionRaceIntent(t, scope, false, 2)
		fresh := rootRetain(t, c, "s1", "fresh", true)
		nativeSessionRaceIntent(t, scope, true, 3)
		rootAwait(t, first.ctx.Done(), "old attempt context cancellation")
		late := rootConnection(rootWireSnapshot(900, 900, false))
		first.complete <- late
		rootAwait(t, late.closed, "late connection discarded")
		next := nativeSessionRaceNext(t, attempts)
		select {
		case <-fresh.Ready():
			t.Fatal("replacement became ready from stale snapshot")
		default:
		}
		live := rootConnection(rootWireSnapshot(7, 8, false))
		next.complete <- live
		rootReady(t, fresh)
		rootAssertSeqs(t, fresh, 7, 8)
		if stale.Load() {
			t.Fatal("cancelled candidate snapshot was published")
		}
		if fresh.Snapshot()["openState"] != "open" || fresh.Snapshot()["openError"] != nil {
			t.Fatalf("replacement is not ready: %v", fresh.Snapshot())
		}
	})
	t.Run("old follow errors frames and eof cannot overwrite replacement intent", func(t *testing.T) {
		backend, attempts := nativeSessionRaceBackend(t)
		c := rootCatalog(t, backend)
		guard := rootRetain(t, c, "s1", "guard", false)
		rootReady(t, guard)
		scope := guard.(*nativeSessionLease).boundScope()
		active := rootRetain(t, c, "s1", "old", true)
		first := nativeSessionRaceNext(t, attempts)
		old := rootConnection(rootWireSnapshot(1, 1, false))
		old.events = make(chan dsh.Event)
		first.complete <- old
		rootReady(t, active)
		var stale atomic.Bool
		stop := scope.events.Subscribe(func(window map[string]any) {
			for _, seq := range rootSeqs(window) {
				if seq == 900 {
					stale.Store(true)
				}
			}
		})
		defer stop()
		scope.connectionMu.Lock()
		locked := true
		defer func() {
			if locked {
				scope.connectionMu.Unlock()
			}
		}()
		active.Release()
		nativeSessionRaceIntent(t, scope, false, 2)
		fresh := rootRetain(t, c, "s1", "fresh", true)
		nativeSessionRaceIntent(t, scope, true, 3)
		rootAwait(t, first.ctx.Done(), "old live connection cancelled")
		nativeSessionRaceSend(t, old, dsh.Event{Error: &dsh.RuntimeError{Code: "transport_closed", Message: "old owner failure"}})
		// An unbuffered sentinel can be received only after the previous handler exits.
		nativeSessionRaceSend(t, old, dsh.Event{})
		if snapshot := guard.Snapshot(); snapshot["openState"] != "loading" || snapshot["openError"] != nil {
			t.Fatalf("old error replaced new loading state: %v", snapshot)
		}
		nativeSessionRaceSend(t, old, dsh.Event{Raw: rootWireSnapshot(900, 900, false)})
		nativeSessionRaceSend(t, old, dsh.Event{})
		if stale.Load() {
			t.Fatal("old connection frame changed the generation window")
		}
		_ = old.Close()
		// Execute the same production EOF path to completion, without timing sleeps.
		scope.follow(old)
		if snapshot := guard.Snapshot(); snapshot["openState"] != "loading" || snapshot["openError"] != nil {
			t.Fatalf("old EOF replaced new loading state: %v", snapshot)
		}
		select {
		case <-fresh.Ready():
			t.Fatal("replacement reused cancelled owner readiness")
		default:
		}
		scope.connectionMu.Unlock()
		locked = false
		next := nativeSessionRaceNext(t, attempts)
		live := rootConnection(rootWireSnapshot(7, 8, false))
		next.complete <- live
		rootReady(t, fresh)
		rootAssertSeqs(t, fresh, 7, 8)
		if snapshot := fresh.Snapshot(); snapshot["openState"] != "open" || snapshot["openError"] != nil {
			t.Fatalf("old owner poisoned replacement: %v", snapshot)
		}
		if !reflect.DeepEqual(rootSeqs(fresh.Events().Snapshot()), []int64{7, 8}) {
			t.Fatal("replacement history changed")
		}
	})
}
