package sessionlayer

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestMaterializerExposesBindingBeforeBackgroundOpeningFinishes(t *testing.T) {
	r := New()
	networkGate := make(chan struct{})
	networkStarted := make(chan struct{})
	disposed := make(chan struct{})
	var first sync.Once
	var generationCtx context.Context
	session := &lifecycleFuncs{
		changed: func(Info) {
			first.Do(func() { close(networkStarted) })
			<-networkGate
		},
		dispose: func() { close(disposed) },
	}
	r.SetMaterializer(func(ctx context.Context, id string, opts Options) (any, any, error) {
		generationCtx = ctx
		return session, "scope:" + id + ":" + opts.Source, nil
	})
	retained := make(chan *Reference, 1)
	go func() { retained <- r.Retain("id", Options{Source: "view", Connection: true}) }()
	ref := receive(t, retained)
	defer func() {
		close(networkGate)
		ref.Release()
		receive(t, disposed)
	}()
	// Borrow immediately in the same operation, without waiting for Ready.
	binding := ref.Binding()
	if binding == nil || binding.Session != session || binding.Context != "scope:id:view" {
		t.Fatalf("Retain did not synchronously expose the materialized scope: %+v", binding)
	}
	receive(t, networkStarted)
	select {
	case <-ref.Ready:
		t.Fatal("background opening was bypassed by synchronous scope construction")
	default:
	}
	if generationCtx.Err() != nil || ref.Err() != nil || r.RetainInfo("id").ConnectionCount != 1 {
		t.Fatalf("materialized generation is not live: generation=%v reference=%v", generationCtx.Err(), ref.Err())
	}
}

func TestConcurrentRetainSharesOneMaterializedScope(t *testing.T) {
	r := New()
	gate := make(chan struct{})
	disposed := make(chan *lifecycleFuncs, 2)
	var constructions atomic.Int32
	r.SetMaterializer(func(context.Context, string, Options) (any, any, error) {
		constructions.Add(1)
		session := &lifecycleFuncs{}
		session.changed = func(Info) { <-gate }
		session.dispose = func() { disposed <- session }
		return session, nil, nil
	})
	anchor := r.Retain("same", Options{Source: "anchor"})
	shared := anchor.Binding().Session
	const workers = 32
	bindings := make(chan any, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			ref := r.Retain("same", Options{Source: "worker"})
			bindings <- ref.Binding().Session
			ref.Release()
		}()
	}
	wg.Wait()
	close(bindings)
	for binding := range bindings {
		if binding == nil || binding != shared {
			t.Fatalf("concurrent retain observed another materialized scope: %v / %v", binding, shared)
		}
	}
	if constructions.Load() != 1 {
		t.Fatalf("one generation constructed %d scopes", constructions.Load())
	}
	close(gate)
	waitReady(t, anchor)
	anchor.Release()
	if got := receive(t, disposed); got != shared {
		t.Fatal("released generation disposed another scope")
	}
	fresh := r.Retain("same", Options{})
	if fresh.Binding().Session == nil || fresh.Binding().Session == shared || constructions.Load() != 2 {
		t.Fatalf("replacement did not synchronously construct a fresh scope: %+v", fresh.Binding())
	}
	fresh.Release()
	receive(t, disposed)
}

func TestMaterializerFailureDisposesPartialScopeAndCanBeReplaced(t *testing.T) {
	r := New()
	wantErr := errors.New("scope registration failed")
	disposed := make(chan error, 1)
	var generationCtx context.Context
	session := &lifecycleFuncs{dispose: func() { disposed <- generationCtx.Err() }}
	r.SetMaterializer(func(ctx context.Context, _ string, _ Options) (any, any, error) {
		generationCtx = ctx
		return session, nil, wantErr
	})
	ref := r.Retain("id", Options{})
	waitReady(t, ref)
	if !errors.Is(ref.Err(), wantErr) || ref.Binding().Session != nil {
		t.Fatalf("partial scope was published: error=%v binding=%+v", ref.Err(), ref.Binding())
	}
	if err := receive(t, disposed); err != context.Canceled {
		t.Fatalf("partial materialization was not canceled before disposal: %v", err)
	}
	ref.Release()
	r.SetOpener(nil)
	fresh := r.Retain("id", Options{})
	defer fresh.Release()
	waitReady(t, fresh)
	if fresh.Err() != nil || fresh.Binding().Session != nil {
		t.Fatalf("SetOpener did not replace materializer: %+v error=%v", fresh.Binding(), fresh.Err())
	}
}

func TestMaterializerPanicDoesNotLeaveRegistryLocked(t *testing.T) {
	r := New()
	r.SetMaterializer(func(context.Context, string, Options) (any, any, error) {
		panic("materialization failed")
	})
	ref := r.Retain("id", Options{})
	waitReady(t, ref)
	if err := ref.Err(); err == nil || !strings.Contains(err.Error(), "materialization failed") {
		t.Fatalf("materialization panic not reported: %v", err)
	}
	ref.Release()
	r.SetMaterializer(nil)
	fresh := r.Retain("id", Options{})
	defer fresh.Release()
	waitReady(t, fresh)
	if fresh.Err() != nil {
		t.Fatalf("registry remained unusable after materializer panic: %v", fresh.Err())
	}
}
