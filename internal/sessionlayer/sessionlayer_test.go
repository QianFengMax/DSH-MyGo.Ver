package sessionlayer

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const waitTimeout = 2 * time.Second

func waitReady(t *testing.T, ref *Reference) {
	t.Helper()
	select {
	case <-ref.Ready:
	case <-time.After(waitTimeout):
		t.Fatal("timed out waiting for reference readiness")
	}
}

func requireZeroInfo(t *testing.T, info Info) {
	t.Helper()
	if info.ReferenceCount != 0 || info.ConnectionCount != 0 {
		t.Fatalf("info counts = %+v, want zero", info)
	}
	if len(info.RetainedBy) != 0 || len(info.RetainedFacets) != 0 {
		t.Fatalf("info maps = %+v, want empty", info)
	}
}

func TestRetainSharesOpeningWithIndependentReadiness(t *testing.T) {
	registry := New()
	var opens atomic.Int32
	gate := make(chan struct{})
	started := make(chan struct{})
	registry.SetOpener(func(id string, opts Options) (any, any, error) {
		if got := opens.Add(1); got == 1 {
			close(started)
		}
		<-gate
		return "session:" + id, "context:" + opts.Source, nil
	})

	first := registry.Retain("s1", Options{Source: "first"})
	<-started
	second := registry.Retain("s1", Options{Source: "second"})

	if first.Ready == second.Ready {
		t.Fatal("references share readiness and cannot settle independently")
	}
	select {
	case <-first.Ready:
		t.Fatal("Ready closed before the shared opening finished")
	default:
	}

	info := registry.RetainInfo("s1")
	if info.ReferenceCount != 2 {
		t.Fatalf("ReferenceCount = %d, want 2", info.ReferenceCount)
	}
	if info.RetainedBy["first"] != 1 || info.RetainedBy["second"] != 1 {
		t.Fatalf("RetainedBy = %v", info.RetainedBy)
	}

	close(gate)
	waitReady(t, first)
	waitReady(t, second)
	if got := opens.Load(); got != 1 {
		t.Fatalf("opener called %d times, want 1", got)
	}
	if got := first.Binding().Session; got != "session:s1" {
		t.Fatalf("first Session = %v", got)
	}
	if got := second.Binding().Context; got != "context:first" {
		t.Fatalf("second Context = %v", got)
	}

	first.Release()
	second.Release()
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestRetainInfoTracksSourcesConnectionAndFacets(t *testing.T) {
	registry := New()
	first := registry.Retain("s1", Options{
		Source:     "mainView",
		Connection: true,
		Facets: map[string]bool{
			"conversation": true,
			"draft":        true,
			"ignored":      false,
		},
	})
	second := registry.Retain("s1", Options{
		Source:     "mainView",
		Connection: true,
		Facets:     map[string]bool{"conversation": true},
	})
	third := registry.Retain("s1", Options{Source: "gateway"})

	info := registry.RetainInfo("s1")
	if info.ReferenceCount != 3 {
		t.Fatalf("ReferenceCount = %d, want 3", info.ReferenceCount)
	}
	if info.RetainedBy["mainView"] != 2 || info.RetainedBy["gateway"] != 1 {
		t.Fatalf("RetainedBy = %v", info.RetainedBy)
	}
	if info.ConnectionCount != 2 {
		t.Fatalf("ConnectionCount = %d, want 2", info.ConnectionCount)
	}
	if info.RetainedFacets["conversation"] != 2 || info.RetainedFacets["draft"] != 1 {
		t.Fatalf("RetainedFacets = %v", info.RetainedFacets)
	}
	if _, ok := info.RetainedFacets["ignored"]; ok {
		t.Fatal("false facet was counted")
	}

	first.Release()
	info = registry.RetainInfo("s1")
	if info.ReferenceCount != 2 || info.ConnectionCount != 1 {
		t.Fatalf("after first release: %+v", info)
	}
	if info.RetainedBy["mainView"] != 1 {
		t.Fatalf("after first release RetainedBy = %v", info.RetainedBy)
	}

	first.Release()
	if got := registry.RetainInfo("s1").ReferenceCount; got != 2 {
		t.Fatalf("duplicate release changed count to %d", got)
	}

	second.Release()
	third.Release()
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestReleaseIsIdempotentAndInvalidatesBinding(t *testing.T) {
	registry := New()
	registry.SetOpener(func(string, Options) (any, any, error) {
		return "session", "context", nil
	})
	ref := registry.Retain("s1", Options{Source: "test"})
	waitReady(t, ref)

	binding := ref.Binding()
	if binding == nil || binding.Session != "session" || binding.Context != "context" {
		t.Fatalf("Binding = %+v", binding)
	}

	ref.Release()
	ref.Release()
	if binding := ref.Binding(); binding != nil {
		t.Fatalf("Binding after release = %+v, want nil", binding)
	}
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestReleaseBeforeOpeningClosesReady(t *testing.T) {
	registry := New()
	gate := make(chan struct{})
	started := make(chan struct{})
	registry.SetOpener(func(string, Options) (any, any, error) {
		close(started)
		<-gate
		return "session", "context", nil
	})

	ref := registry.Retain("s1", Options{Source: "test"})
	<-started
	ref.Release()

	select {
	case <-ref.Ready:
	case <-time.After(waitTimeout):
		t.Fatal("final release did not close Ready")
	}
	if binding := ref.Binding(); binding != nil {
		t.Fatalf("Binding after early release = %+v, want nil", binding)
	}
	close(gate)
}

func TestPublishTargetsLiveReferencesAndSubscriptionsStopOnRelease(t *testing.T) {
	registry := New()
	first := registry.Retain("s1", Options{Source: "first"})
	second := registry.Retain("s1", Options{Source: "second"})
	waitReady(t, first)
	waitReady(t, second)

	firstBinding := first.Binding()
	secondBinding := second.Binding()
	var firstEvents, secondEvents []any
	unsubscribeFirst := firstBinding.EventSource.Subscribe(func(event any) {
		firstEvents = append(firstEvents, event)
	})
	unsubscribeSecond := secondBinding.EventSource.Subscribe(func(event any) {
		secondEvents = append(secondEvents, event)
	})

	registry.Publish("s1", "one")
	if len(firstEvents) != 1 || len(secondEvents) != 1 {
		t.Fatalf("initial delivery = %v / %v", firstEvents, secondEvents)
	}

	unsubscribeFirst()
	unsubscribeFirst()
	registry.Publish("s1", "two")
	if len(firstEvents) != 1 || len(secondEvents) != 2 {
		t.Fatalf("delivery after unsubscribe = %v / %v", firstEvents, secondEvents)
	}

	first.Release()
	registry.Publish("s1", "three")
	if len(firstEvents) != 1 {
		t.Fatalf("released reference received events: %v", firstEvents)
	}
	if len(secondEvents) != 3 {
		t.Fatalf("live reference missed event: %v", secondEvents)
	}

	lateEvents := 0
	unsubscribeLate := firstBinding.EventSource.Subscribe(func(any) {
		lateEvents++
	})
	registry.Publish("s1", "four")
	unsubscribeLate()
	if lateEvents != 0 {
		t.Fatalf("subscription on released source received %d events", lateEvents)
	}

	unsubscribeSecond()
	registry.Publish("s1", "five")
	if len(secondEvents) != 4 {
		t.Fatalf("unsubscribed live reference received events: %v", secondEvents)
	}
	second.Release()
	if info := registry.RetainInfo("s1"); info.ReferenceCount != 0 {
		t.Fatalf("ReferenceCount = %d, want 0", info.ReferenceCount)
	}
}

func TestUsingReleasesOnSuccessErrorAndPanic(t *testing.T) {
	registry := New()
	registry.SetOpener(func(string, Options) (any, any, error) {
		return "session", "context", nil
	})

	var sawReady bool
	err := registry.Using(context.Background(), "s1", Options{Source: "success"}, func(ref *Reference) error {
		select {
		case <-ref.Ready:
			sawReady = true
		default:
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Using success error = %v", err)
	}
	if !sawReady {
		t.Fatal("operation ran before Ready closed")
	}
	requireZeroInfo(t, registry.RetainInfo("s1"))

	wantErr := errors.New("operation failed")
	err = registry.Using(context.Background(), "s1", Options{Source: "error"}, func(*Reference) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Using error = %v, want %v", err, wantErr)
	}
	requireZeroInfo(t, registry.RetainInfo("s1"))

	func() {
		defer func() {
			if recovered := recover(); recovered != "boom" {
				t.Fatalf("recovered = %v, want boom", recovered)
			}
		}()
		_ = registry.Using(context.Background(), "s1", Options{Source: "panic"}, func(*Reference) error {
			panic("boom")
		})
	}()
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestUsingReturnsContextCancellationAndSkipsOperation(t *testing.T) {
	registry := New()
	gate := make(chan struct{})
	started := make(chan struct{})
	registry.SetOpener(func(string, Options) (any, any, error) {
		close(started)
		<-gate
		return "session", "context", nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	opCalled := false
	done := make(chan error, 1)
	go func() {
		done <- registry.Using(ctx, "s1", Options{Source: "cancel"}, func(*Reference) error {
			opCalled = true
			return nil
		})
	}()

	<-started
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Using cancellation error = %v", err)
		}
	case <-time.After(waitTimeout):
		t.Fatal("Using did not return after context cancellation")
	}
	if opCalled {
		t.Fatal("operation ran after context cancellation")
	}
	requireZeroInfo(t, registry.RetainInfo("s1"))
	close(gate)
}

func TestUsingReturnsSharedOpeningError(t *testing.T) {
	registry := New()
	wantErr := errors.New("open failed")
	registry.SetOpener(func(string, Options) (any, any, error) {
		return nil, nil, wantErr
	})

	err := registry.Using(context.Background(), "s1", Options{Source: "open"}, func(*Reference) error {
		t.Fatal("operation ran after opening error")
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Using open error = %v, want %v", err, wantErr)
	}
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestUsingRejectsNilOperationWithoutRetaining(t *testing.T) {
	registry := New()
	if err := registry.Using(context.Background(), "s1", Options{}, nil); !errors.Is(err, ErrNilOperation) {
		t.Fatalf("Using nil operation error = %v", err)
	}
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestRegistryConcurrentRetainReleaseAndPublish(t *testing.T) {
	registry := New()
	registry.SetOpener(func(string, Options) (any, any, error) {
		return "session", "context", nil
	})

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			opts := Options{
				Source:     []string{"a", "b", "c"}[i%3],
				Connection: i%2 == 0,
				Facets:     map[string]bool{"conversation": i%4 == 0},
			}
			ref := registry.Retain("s1", opts)
			<-ref.Ready
			registry.Publish("s1", i)
			_ = registry.RetainInfo("s1")
			_ = ref.Binding()
			ref.Release()
			ref.Release()
		}()
	}
	wg.Wait()
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestFinalReleaseAllowsFreshGeneration(t *testing.T) {
	registry := New()
	var opens atomic.Int32
	registry.SetOpener(func(id string, _ Options) (any, any, error) {
		opens.Add(1)
		return id, nil, nil
	})

	first := registry.Retain("s1", Options{Source: "first"})
	waitReady(t, first)
	firstReady := first.Ready
	first.Release()

	second := registry.Retain("s1", Options{Source: "second"})
	if second.Ready == firstReady {
		t.Fatal("replacement generation reused the old Ready channel")
	}
	waitReady(t, second)
	if got := opens.Load(); got != 2 {
		t.Fatalf("opener calls = %d, want 2", got)
	}
	if info := registry.RetainInfo("s1"); info.ReferenceCount != 1 ||
		info.RetainedBy["second"] != 1 || info.RetainedBy["first"] != 0 {
		t.Fatalf("replacement info = %+v", info)
	}

	first.Release()
	if info := registry.RetainInfo("s1"); info.ReferenceCount != 1 {
		t.Fatalf("late release of old generation changed replacement: %+v", info)
	}
	second.Release()
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestOpenerPanicBecomesReadyError(t *testing.T) {
	registry := New()
	registry.SetOpener(func(string, Options) (any, any, error) {
		panic("open boom")
	})

	ref := registry.Retain("s1", Options{Source: "panic"})
	waitReady(t, ref)
	err := ref.Err()
	if err == nil || !strings.Contains(err.Error(), "opener panicked") {
		t.Fatalf("Err = %v, want opener panic error", err)
	}
	if binding := ref.Binding(); binding == nil || binding.Session != nil {
		t.Fatalf("binding after opener panic = %+v", binding)
	}
	ref.Release()
	requireZeroInfo(t, registry.RetainInfo("s1"))
}

func TestZeroRegistryIsUsable(t *testing.T) {
	var registry Registry
	ref := registry.Retain("s1", Options{Source: "zero"})
	select {
	case <-ref.Ready:
	default:
		t.Fatal("default generation was not ready synchronously")
	}
	if binding := ref.Binding(); binding == nil || binding.EventSource == nil {
		t.Fatalf("Binding = %+v, want event source", binding)
	}
	ref.Release()
	requireZeroInfo(t, registry.RetainInfo("s1"))
}
