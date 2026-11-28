package sessionlayer

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type lifecycleFuncs struct {
	changed func(Info)
	dispose func()
}

func (s *lifecycleFuncs) RetentionChanged(info Info) {
	if s.changed != nil {
		s.changed(info)
	}
}

func (s *lifecycleFuncs) Dispose() {
	if s.dispose != nil {
		s.dispose()
	}
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(waitTimeout):
		t.Fatal("timed out waiting for lifecycle progress")
		var zero T
		return zero
	}
}

func TestReleaseBeforeReadyOnlyRejectsReleasedReference(t *testing.T) {
	r := New()
	gate := make(chan struct{})
	started := make(chan context.Context, 1)
	var opens atomic.Int32
	r.SetContextOpener(func(ctx context.Context, _ string, _ Options) (any, any, error) {
		opens.Add(1)
		started <- ctx
		<-gate
		return "shared-session", "shared-context", nil
	})
	first := r.Retain("id", Options{Source: "first"})
	ctx := receive(t, started)
	second := r.Retain("id", Options{Source: "second"})
	defer second.Release()
	first.Release()
	waitReady(t, first)
	if !errors.Is(first.Err(), ErrReleased) || first.Binding() != nil {
		t.Fatalf("released waiter: error=%v binding=%+v", first.Err(), first.Binding())
	}
	select {
	case <-second.Ready:
		t.Fatal("releasing one waiter settled another waiter")
	case <-ctx.Done():
		t.Fatal("releasing one waiter canceled their shared opening")
	default:
	}
	close(gate)
	waitReady(t, second)
	if second.Err() != nil || second.Binding().Session != "shared-session" || opens.Load() != 1 {
		t.Fatalf("surviving reference failed: err=%v binding=%+v opens=%d", second.Err(), second.Binding(), opens.Load())
	}
	if err := ctx.Err(); err != nil {
		t.Fatalf("live successful generation context canceled: %v", err)
	}
	second.Release()
	receive(t, ctx.Done())
	if !errors.Is(second.Err(), ErrReleased) {
		t.Fatalf("released successful reference error=%v", second.Err())
	}
}

func TestLastReleaseCancelsOpeningAndDisposesLateResource(t *testing.T) {
	r := New()
	started := make(chan context.Context, 1)
	disposed := make(chan struct{})
	var snapshots []Info
	session := &lifecycleFuncs{
		changed: func(info Info) { snapshots = append(snapshots, info) },
		dispose: func() {
			// Disposal may call back into the registry and observes no old owner.
			r.RetainInfo("id")
			close(disposed)
		},
	}
	r.SetContextOpener(func(ctx context.Context, _ string, _ Options) (any, any, error) {
		started <- ctx
		<-ctx.Done()
		return session, nil, nil
	})
	ref := r.Retain("id", Options{Connection: true})
	ctx := receive(t, started)
	ref.Release()
	receive(t, ctx.Done())
	receive(t, disposed)
	if len(snapshots) != 2 || snapshots[0].ConnectionCount != 1 || snapshots[1].ReferenceCount != 0 {
		t.Fatalf("late session missed generation retention: %+v", snapshots)
	}
	if ref.Binding() != nil || !errors.Is(ref.Err(), ErrReleased) {
		t.Fatalf("released generation reappeared: binding=%+v error=%v", ref.Binding(), ref.Err())
	}
	requireZeroInfo(t, r.RetainInfo("id"))
}

func TestLateOpeningCannotOverwriteReplacementGeneration(t *testing.T) {
	for _, fails := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[fails], func(t *testing.T) {
			r := New()
			oldGate := make(chan struct{})
			oldStarted := make(chan context.Context, 1)
			oldDisposed := make(chan struct{})
			newDisposed := make(chan struct{})
			oldSession := &lifecycleFuncs{dispose: func() { close(oldDisposed) }}
			newSession := &lifecycleFuncs{dispose: func() { close(newDisposed) }}
			var opens atomic.Int32
			r.SetContextOpener(func(ctx context.Context, _ string, _ Options) (any, any, error) {
				if opens.Add(1) == 1 {
					oldStarted <- ctx
					<-oldGate
					if fails {
						return oldSession, "old", errors.New("old failure")
					}
					return oldSession, "old", nil
				}
				return newSession, "new", nil
			})
			old := r.Retain("same", Options{Source: "old"})
			oldCtx := receive(t, oldStarted)
			old.Release()
			receive(t, oldCtx.Done())
			fresh := r.Retain("same", Options{Source: "new", Connection: true})
			defer fresh.Release()
			waitReady(t, fresh)
			close(oldGate)
			receive(t, oldDisposed)
			if fresh.Err() != nil || fresh.Binding().Session != newSession || fresh.Binding().Context != "new" {
				t.Fatalf("old completion contaminated replacement: err=%v binding=%+v", fresh.Err(), fresh.Binding())
			}
			if info := r.RetainInfo("same"); info.ReferenceCount != 1 || info.RetainedBy["new"] != 1 {
				t.Fatalf("replacement ownership changed: %+v", info)
			}
			select {
			case <-newDisposed:
				t.Fatal("old completion disposed the replacement")
			default:
			}
			fresh.Release()
			receive(t, newDisposed)
		})
	}
}

func TestOpeningRetentionChangesDriveConnectionAndHistoryLifecycle(t *testing.T) {
	r := New()
	gate := make(chan struct{})
	started := make(chan struct{})
	disposed := make(chan struct{})
	var snapshots []Info
	var actions []string
	var connection context.Context
	var disconnect context.CancelFunc
	olderPages := []string{"older-page"}
	previous := newInfo()
	session := &lifecycleFuncs{
		changed: func(info Info) {
			snapshots = append(snapshots, info)
			if previous.ConnectionCount == 0 && info.ConnectionCount > 0 {
				connection, disconnect = context.WithCancel(context.Background())
				actions = append(actions, "connect")
			}
			if previous.ConnectionCount > 0 && info.ConnectionCount == 0 {
				disconnect()
				actions = append(actions, "disconnect")
			}
			if previous.RetainedFacets["conversation"] > 0 && info.RetainedFacets["conversation"] == 0 {
				olderPages = nil
				actions = append(actions, "bufferOlder")
			}
			previous = info
		},
		dispose: func() { close(disposed) },
	}
	r.SetContextOpener(func(context.Context, string, Options) (any, any, error) {
		close(started)
		<-gate
		return session, nil, nil
	})
	view := r.Retain("id", Options{Source: "view", Connection: true, Facets: map[string]bool{"conversation": true}})
	receive(t, started)
	keeper := r.Retain("id", Options{Source: "gateway"})
	view.Release()
	reconnected := r.Retain("id", Options{Source: "follow", Connection: true})
	reconnected.Release()
	close(gate)
	waitReady(t, keeper)
	if keeper.Err() != nil {
		t.Fatal(keeper.Err())
	}
	wantActions := []string{"connect", "disconnect", "bufferOlder", "connect", "disconnect"}
	if !reflect.DeepEqual(actions, wantActions) {
		t.Fatalf("external lifecycle actions=%v, want %v", actions, wantActions)
	}
	if olderPages != nil || connection.Err() != context.Canceled {
		t.Fatalf("released work still active: pages=%v connection=%v", olderPages, connection.Err())
	}
	var counts []int
	for _, info := range snapshots {
		counts = append(counts, info.ReferenceCount)
	}
	if !reflect.DeepEqual(counts, []int{1, 2, 1, 2, 1}) {
		t.Fatalf("opening changes were coalesced or reordered: %v", counts)
	}
	keeper.Release()
	receive(t, disposed)
	if snapshots[len(snapshots)-1].ReferenceCount != 0 {
		t.Fatalf("Dispose preceded zero retention: %+v", snapshots)
	}
}

func TestLifecycleHooksAreSerializedNonblockingAndReentrant(t *testing.T) {
	r := New()
	entered := make(chan struct{})
	unblock := make(chan struct{})
	disposed := make(chan struct{})
	var snapshots []Info
	var inHook atomic.Int32
	var concurrent atomic.Bool
	session := &lifecycleFuncs{}
	session.changed = func(info Info) {
		if inHook.Add(1) != 1 {
			concurrent.Store(true)
		}
		defer inHook.Add(-1)
		r.RetainInfo("id")
		snapshots = append(snapshots, info)
		if len(snapshots) == 1 {
			joined := r.Retain("id", Options{Source: "reentrant"})
			joined.Release()
			close(entered)
			<-unblock
		}
	}
	session.dispose = func() {
		r.RetainInfo("id")
		close(disposed)
	}
	r.SetOpener(func(string, Options) (any, any, error) { return session, nil, nil })
	ref := r.Retain("id", Options{Source: "initial"})
	receive(t, entered)
	select {
	case <-ref.Ready:
		t.Fatal("Ready closed before initial retention hooks completed")
	default:
	}
	// A blocked external hook cannot hold registry locks or block mutators.
	mutated := make(chan struct{})
	go func() {
		other := r.Retain("id", Options{Source: "parallel"})
		other.Release()
		close(mutated)
	}()
	receive(t, mutated)
	close(unblock)
	waitReady(t, ref)
	ref.Release()
	receive(t, disposed)
	var counts []int
	for _, info := range snapshots {
		counts = append(counts, info.ReferenceCount)
	}
	if concurrent.Load() || !reflect.DeepEqual(counts, []int{1, 2, 1, 2, 1, 0}) {
		t.Fatalf("callbacks overlapped/reordered: concurrent=%v counts=%v", concurrent.Load(), counts)
	}
}

func TestOpeningFailureDisposesPartialSessionAndCancelsContext(t *testing.T) {
	r := New()
	wantErr := errors.New("history failed")
	disposed := make(chan error, 1)
	var ctx context.Context
	session := &lifecycleFuncs{dispose: func() {
		r.RetainInfo("id")
		disposed <- ctx.Err()
	}}
	r.SetContextOpener(func(openCtx context.Context, _ string, _ Options) (any, any, error) {
		ctx = openCtx
		return session, "partial", wantErr
	})
	ref := r.Retain("id", Options{})
	defer ref.Release()
	waitReady(t, ref)
	if !errors.Is(ref.Err(), wantErr) || ref.Binding().Session != nil || ref.Binding().Context != nil {
		t.Fatalf("failed resource published: err=%v binding=%+v", ref.Err(), ref.Binding())
	}
	if err := receive(t, disposed); err != context.Canceled {
		t.Fatalf("partial session disposed before cancellation: %v", err)
	}
}

func TestRetentionHookPanicReportsFailureAndStillDisposes(t *testing.T) {
	r := New()
	disposed := make(chan error, 1)
	var ctx context.Context
	session := &lifecycleFuncs{
		changed: func(Info) { panic("hook boom") },
		dispose: func() { disposed <- ctx.Err() },
	}
	r.SetContextOpener(func(openCtx context.Context, _ string, _ Options) (any, any, error) {
		ctx = openCtx
		return session, nil, nil
	})
	ref := r.Retain("id", Options{})
	defer ref.Release()
	waitReady(t, ref)
	if err := ref.Err(); err == nil || !strings.Contains(err.Error(), "retention hook panicked") {
		t.Fatalf("hook failure not observable: %v", err)
	}
	if ref.Binding().Session != nil {
		t.Fatal("disposed session remained borrowed after lifecycle failure")
	}
	if err := receive(t, disposed); err != context.Canceled {
		t.Fatalf("hook failure did not cancel context before disposal: %v", err)
	}
}

func TestConcurrentRetentionPreservesGenerationNotificationOrder(t *testing.T) {
	r := New()
	gate := make(chan struct{})
	disposed := make(chan struct{})
	var snapshots []Info
	var inHook atomic.Int32
	var overlapped atomic.Bool
	session := &lifecycleFuncs{
		changed: func(info Info) {
			if inHook.Add(1) != 1 {
				overlapped.Store(true)
			}
			snapshots = append(snapshots, info)
			r.RetainInfo("id")
			inHook.Add(-1)
		},
		dispose: func() { close(disposed) },
	}
	r.SetContextOpener(func(context.Context, string, Options) (any, any, error) {
		<-gate
		return session, nil, nil
	})
	anchor := r.Retain("id", Options{Source: "anchor"})
	const workers = 32
	var acquired sync.WaitGroup
	var done sync.WaitGroup
	acquired.Add(workers)
	done.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer done.Done()
			ref := r.Retain("id", Options{Source: "worker", Connection: true, Facets: map[string]bool{"conversation": true}})
			acquired.Done()
			<-ref.Ready
			r.Publish("id", "progress")
			ref.Release()
			ref.Release()
		}()
	}
	acquired.Wait()
	close(gate)
	done.Wait()
	waitReady(t, anchor)
	anchor.Release()
	receive(t, disposed)
	if overlapped.Load() || len(snapshots) != 2*(workers+1) {
		t.Fatalf("lost/overlapping notifications: overlap=%v count=%d", overlapped.Load(), len(snapshots))
	}
	previous := 0
	for _, info := range snapshots {
		step := info.ReferenceCount - previous
		if step != 1 && step != -1 {
			t.Fatalf("retention notification reordered: previous=%d snapshot=%+v", previous, info)
		}
		if info.ReferenceCount != info.RetainedBy["anchor"]+info.RetainedBy["worker"] || info.ConnectionCount != info.RetainedBy["worker"] || info.RetainedFacets["conversation"] != info.ConnectionCount {
			t.Fatalf("incoherent retention snapshot: %+v", info)
		}
		previous = info.ReferenceCount
	}
	if previous != 0 {
		t.Fatalf("Dispose did not follow final release: %+v", snapshots[len(snapshots)-1])
	}
}

func TestEventCallbackCanReleaseItsReference(t *testing.T) {
	r := New()
	ref := r.Retain("id", Options{})
	called := make(chan struct{})
	ref.Binding().EventSource.Subscribe(func(any) {
		ref.Release()
		r.RetainInfo("id")
		close(called)
	})
	r.Publish("id", "event")
	receive(t, called)
	r.Publish("id", "ignored")
}
