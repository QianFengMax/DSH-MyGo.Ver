package nativeplugin

import (
	"context"
	"sync"
	"testing"
)

func TestResourcesCancelledPinRestoresFreshStreamImmediately(t *testing.T) {
	owner := NewResourceRegistry()
	defer owner.Dispose()
	var mu sync.Mutex
	var streams []context.Context
	_, err := owner.RegisterResource(ResourceProvider{Protocol: "file", Open: func(address string, ctx context.Context, emit func(ResourceFrame)) error {
		mu.Lock()
		streams = append(streams, ctx)
		version := len(streams)
		mu.Unlock()
		emit(ResourceFrame{OK: true, Value: version})
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	first, closeFirst := context.WithCancel(context.Background())
	if err := owner.PinResource("dsh-resource://file/restored", first); err != nil {
		t.Fatal(err)
	}
	closeFirst()
	second, closeSecond := context.WithCancel(context.Background())
	defer closeSecond()
	if err := owner.PinResource("dsh-resource://file/restored", second); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(streams) != 2 || streams[0].Err() == nil || streams[1].Err() != nil || owner.Source("dsh-resource://file/restored").Snapshot().Value != 2 {
		t.Fatalf("immediate close/restore reused stale provider: streams=%d snapshot=%+v", len(streams), owner.Source("dsh-resource://file/restored").Snapshot())
	}
}
