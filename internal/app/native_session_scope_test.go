package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
	"dsh-mygo/internal/plugins/nativeplugin"
)

func TestNativeSessionScopeLoadOlderDeferredConsumptionPreservesConcurrentLive(t *testing.T) {
	conn := rootConnection(rootWireSnapshot(5, 6, true))
	requests := make(chan dsh.SessionPageRequest, 4)
	conn.page = func(ctx context.Context, r dsh.SessionPageRequest) (dsh.SessionHistoryPage, error) {
		requests <- r
		return dsh.SessionHistoryPage{Records: rootWireRecords(3, 4), HasMore: true}, nil
	}
	c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }})
	l := rootRetain(t, c, "s1", "conversation", true, "conversation")
	rootReady(t, l)
	rootEventually(t, "initial window", func() bool { return len(rootSeqs(l.Events().Snapshot())) == 2 })
	rootCall(t, l, "loadOlder", map[string]any{"deferConsumption": true})
	var req dsh.SessionPageRequest
	select {
	case req = <-requests:
	case <-time.After(time.Second):
		t.Fatal("older page did not read SDK history")
	}
	if req.BeforeSeq == nil || *req.BeforeSeq != 5 || req.MaxMessages != 500 || req.TurnWindow == nil || req.TurnWindow.MinMessages != 50 || req.TurnWindow.MinTurns != 2 {
		t.Fatalf("ordinary history params=%+v", req)
	}
	if got := l.Snapshot(); got["historyLoadStatus"] != "pendingConsumption" || got["loadingOlder"] != false {
		t.Fatalf("deferred status=%v", got)
	}
	rootAssertSeqs(t, l, 5, 6)
	conn.emit("{\"type\":\"assistant/message\",\"seq\":7,\"time\":20,\"data\":{\"text\":\"while paging\"}}")
	rootEventually(t, "live event while older pending", func() bool { return len(rootSeqs(l.Events().Snapshot())) == 3 })
	if got := rootCall(t, l, "consumeOlder"); got != true {
		t.Fatalf("consumeOlder=%v", got)
	}
	rootAssertSeqs(t, l, 3, 4, 5, 6, 7)
	if rootCall(t, l, "consumeOlder") != false {
		t.Fatal("same older page consumed twice")
	}
	if l.Snapshot()["historyLoadStatus"] != "idle" {
		t.Fatal("consumption did not return to idle")
	}
}

func TestNativeSessionScopeLoadThroughMultiplePagesKeepsConcurrentLive(t *testing.T) {
	conn := rootConnection(rootWireSnapshot(7, 8, true))
	enteredSecond := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	requests := make(chan dsh.SessionPageRequest, 4)
	conn.page = func(ctx context.Context, r dsh.SessionPageRequest) (dsh.SessionHistoryPage, error) {
		requests <- r
		if r.BeforeSeq == nil {
			return dsh.SessionHistoryPage{}, errors.New("missing history cursor")
		}
		switch *r.BeforeSeq {
		case 7:
			return dsh.SessionHistoryPage{Records: rootWireRecords(4, 6), HasMore: true}, nil
		case 4:
			close(enteredSecond)
			select {
			case <-release:
				return dsh.SessionHistoryPage{Records: rootWireRecords(1, 3), HasMore: false}, nil
			case <-ctx.Done():
				return dsh.SessionHistoryPage{}, ctx.Err()
			}
		default:
			return dsh.SessionHistoryPage{}, fmt.Errorf("unexpected beforeSeq %d", *r.BeforeSeq)
		}
	}
	c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }})
	l := rootRetain(t, c, "s1", "jump", true, "conversation")
	rootReady(t, l)
	done := make(chan error, 1)
	go func() {
		_, err := l.(nativeplugin.SessionLeaseOperations).Call(context.Background(), "loadThrough", []any{int64(1)})
		done <- err
	}()
	rootAwait(t, enteredSecond, "second through page")
	conn.emit("{\"type\":\"assistant/message\",\"seq\":9,\"time\":30,\"data\":{\"text\":\"live during jump\"}}")
	rootEventually(t, "concurrent live tail", func() bool { seqs := rootSeqs(l.Events().Snapshot()); return len(seqs) > 0 && seqs[len(seqs)-1] == 9 })
	once.Do(func() { close(release) })
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("through did not finish")
	}
	rootAssertSeqs(t, l, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	for _, before := range []int64{7, 4} {
		r := <-requests
		if r.BeforeSeq == nil || *r.BeforeSeq != before || r.MaxMessages != 500 || r.TurnWindow == nil || r.TurnWindow.MinMessages != 200 || r.TurnWindow.MinTurns != 2 {
			t.Fatalf("through page=%+v, want cursor %d", r, before)
		}
	}
	if got := l.Snapshot(); got["hasMore"] != false || got["loadingOlder"] != false || got["historyLoadStatus"] != "idle" || got["historyWasPartial"] != true {
		t.Fatalf("through completed snapshot=%v", got)
	}
}

func TestNativeSessionScopeHistoryFailurePreservesVisibleWindow(t *testing.T) {
	for _, test := range []struct {
		name string
		page dsh.SessionHistoryPage
		err  error
	}{{"transport", dsh.SessionHistoryPage{}, errors.New("disk unavailable")}, {"no-progress", dsh.SessionHistoryPage{Records: rootWireRecords(5, 6), HasMore: true}, nil}} {
		t.Run(test.name, func(t *testing.T) {
			conn := rootConnection(rootWireSnapshot(5, 6, true))
			conn.page = func(context.Context, dsh.SessionPageRequest) (dsh.SessionHistoryPage, error) {
				return test.page, test.err
			}
			c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }})
			l := rootRetain(t, c, "s1", "history", true)
			rootReady(t, l)
			rootCall(t, l, "loadOlder")
			rootAssertSeqs(t, l, 5, 6)
			if s := l.Snapshot(); s["historyLoadStatus"] != "error" || s["loadingOlder"] != false || s["hasMore"] != true {
				t.Fatalf("failed history state=%v", s)
			}
			if rootCall(t, l, "consumeOlder") != false {
				t.Fatal("failed page remained consumable")
			}
		})
	}
}

func TestNativeSessionScopeConversationReleaseBuffersAndRestoresHistory(t *testing.T) {
	records := rootWireRecords(1, 200)
	for i := range records {
		if i%10 == 0 {
			records[i] = json.RawMessage(fmt.Sprintf("{\"event\":{\"type\":\"turn/start\",\"seq\":%d,\"time\":10,\"data\":{}}}", i+1))
		}
	}
	raw, _ := json.Marshal(map[string]any{"type": "snapshot", "records": records, "hasMore": false})
	conn := rootConnection(raw)
	var remoteReads atomic.Int32
	conn.page = func(context.Context, dsh.SessionPageRequest) (dsh.SessionHistoryPage, error) {
		remoteReads.Add(1)
		return dsh.SessionHistoryPage{}, errors.New("buffered history must be recoverable locally")
	}
	c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }})
	conversation := rootRetain(t, c, "s1", "conversation", true, "conversation")
	rootReady(t, conversation)
	background := rootRetain(t, c, "s1", "background", true)
	rootReady(t, background)
	rootEventually(t, "complete history", func() bool { return len(rootSeqs(background.Events().Snapshot())) == 200 })
	conversation.Release()
	rootEventually(t, "ordinary tail after conversation release", func() bool {
		s := rootSeqs(background.Events().Snapshot())
		return len(s) >= 50 && len(s) < 200 && s[len(s)-1] == 200
	})
	tail := rootSeqs(background.Events().Snapshot())
	for i, seq := range tail {
		if seq != int64(201-len(tail)+i) {
			t.Fatalf("buffered tail has a gap: %v", tail)
		}
	}
	if background.Snapshot()["hasMore"] != true {
		t.Fatal("buffered history was not exposed as older content")
	}
	select {
	case <-conn.closed:
		t.Fatal("facet release closed retained connection")
	default:
	}
	restored := rootRetain(t, c, "s1", "conversation-again", true, "conversation")
	rootReady(t, restored)
	rootCall(t, restored, "loadThrough", int64(1))
	seqs := rootSeqs(restored.Events().Snapshot())
	if len(seqs) != 200 {
		t.Fatalf("restored %d events, want 200", len(seqs))
	}
	for i, seq := range seqs {
		if seq != int64(i+1) {
			t.Fatalf("restore lost seq %d: %v", i+1, seqs)
		}
	}
	if remoteReads.Load() != 0 || restored.Snapshot()["hasMore"] != false {
		t.Fatalf("buffer restore read SDK=%d, snapshot=%v", remoteReads.Load(), restored.Snapshot())
	}
}

func TestNativeSessionScopeProjectionSubscriptionUsesSequenceAndNotEventWindow(t *testing.T) {
	gate := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(gate) }) })
	conn := rootConnection(rootWireSnapshot(1, 2, false))
	c := rootCatalog(t, &rootSessionBackend{connect: func(ctx context.Context, id string) (nativeSessionConnection, error) {
		select {
		case <-gate:
			return conn, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}})
	l := rootRetain(t, c, "s1", "projection", true)
	title := l.(nativeplugin.SessionLeaseProjections).Projection("title")
	var mu sync.Mutex
	values := []any{}
	stop := title.Subscribe(func(v any) { mu.Lock(); values = append(values, v); mu.Unlock() })
	defer stop()
	once.Do(func() { close(gate) })
	rootReady(t, l)
	if title.Snapshot() != "One" {
		t.Fatalf("pre-ready projection source did not seed: %v", title.Snapshot())
	}
	conn.emit("{\"type\":\"projection\",\"seq\":4,\"changes\":[{\"key\":\"title\",\"val\":\"New\"}]}")
	conn.emit("{\"type\":\"projection\",\"seq\":3,\"changes\":[{\"key\":\"title\",\"val\":\"Stale\"}]}")
	conn.emit("{\"type\":\"projection\",\"seq\":4,\"changes\":[{\"key\":\"title\",\"val\":\"Duplicate\"}]}")
	conn.emit("{\"type\":\"projection\",\"seq\":5,\"changes\":[{\"key\":\"title\",\"val\":\"Final\"}]}")
	rootEventually(t, "projection live sequence", func() bool { return title.Snapshot() == "Final" })
	mu.Lock()
	got := append([]any(nil), values...)
	mu.Unlock()
	for _, v := range got {
		if v == "Stale" || v == "Duplicate" {
			t.Fatalf("out-of-order projection published: %v", got)
		}
	}
	foundNew := false
	for _, v := range got {
		foundNew = foundNew || v == "New"
	}
	if !foundNew {
		t.Fatalf("projection callback missed live value: %v", got)
	}
	rootAssertSeqs(t, l, 1, 2)
	if l.(nativeplugin.SessionLeaseProjections).Projection("title") != title {
		t.Fatal("projection observable identity changed")
	}
}

func TestNativeSessionCatalogFailedConnectionDoesNotRejectDisconnectedReference(t *testing.T) {
	gate := make(chan struct{})
	started := make(chan struct{})
	var once, startedOnce sync.Once
	t.Cleanup(func() { once.Do(func() { close(gate) }) })
	c := rootCatalog(t, &rootSessionBackend{connect: func(ctx context.Context, id string) (nativeSessionConnection, error) {
		startedOnce.Do(func() { close(started) })
		select {
		case <-gate:
			return nil, errors.New("fixture connection failed")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}})
	connected := rootRetain(t, c, "s1", "connected", true)
	rootAwait(t, started, "connection attempt")
	metadata := rootRetain(t, c, "s1", "metadata", false)
	once.Do(func() { close(gate) })
	rootAwait(t, connected.Ready(), "failed connected reference")
	if connected.(nativeplugin.SessionLeaseReadiness).Err() == nil {
		t.Fatal("connection failure resolved ready")
	}
	rootReady(t, metadata)
	if s := metadata.Snapshot(); s["openState"] != "error" || s["openError"] == nil {
		t.Fatalf("connection error not observable: %v", s)
	}
}

func TestNativeSessionScopeActionsForwardParametersAndDecodeAttachment(t *testing.T) {
	type operation struct {
		id, method string
		args       []any
	}
	calls := make(chan operation, 10)
	conn := rootConnection(rootWireSnapshot(1, 2, false))
	c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }, call: func(ctx context.Context, id, method string, args []any) (any, error) {
		calls <- operation{id, method, args}
		switch method {
		case "readAttachment":
			return map[string]any{"attachment": args[0], "data": "AID/"}, nil
		case "rename":
			return map[string]any{"title": "Renamed", "seq": int64(20)}, nil
		default:
			return map[string]any{"method": method}, nil
		}
	}})
	l := rootRetain(t, c, "s1", "operations", true)
	rootReady(t, l)
	content := []any{map[string]any{"type": "text", "text": "hello"}}
	attachment := map[string]any{"id": "binary", "mimeType": "application/octet-stream"}
	change := map[string]any{"kind": "remove"}
	for _, test := range []struct {
		method     string
		args, want []any
	}{{"prompt", []any{content, "queue", nil, "request-1"}, []any{content, "queue", "request-1"}}, {"cancel", nil, nil}, {"updateQueue", []any{"item-7", change}, []any{"item-7", change}}, {"command", []any{"/help"}, []any{"/help"}}, {"rename", []any{"Renamed"}, []any{"Renamed"}}, {"readAttachment", []any{attachment}, []any{attachment}}} {
		result := rootCall(t, l, test.method, test.args...).(map[string]any)
		if result["ok"] != true {
			t.Fatalf("%s result=%v", test.method, result)
		}
		got := <-calls
		if got.id != "s1" || got.method != test.method || !reflect.DeepEqual(got.args, test.want) {
			t.Fatalf("%s route=%+v, want args=%v", test.method, got, test.want)
		}
		if test.method == "readAttachment" {
			value := result["value"].(map[string]any)
			if !reflect.DeepEqual(value["data"], []byte{0, 128, 255}) || !reflect.DeepEqual(value["attachment"], attachment) {
				t.Fatalf("attachment result=%v", value)
			}
		}
	}
	if l.(nativeplugin.SessionLeaseProjections).Projection("title").Snapshot() != "Renamed" {
		t.Fatal("rename result did not update title projection")
	}
	if s := l.Snapshot(); s["promptAttempted"] != true || s["blank"] != false {
		t.Fatalf("prompt result not reflected in state: %v", s)
	}
}

func TestNativeSessionScopeLateOlderPageCannotPolluteReplacementSnapshot(t *testing.T) {
	conn := rootConnection(rootWireSnapshot(5, 6, true))
	started := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(gate) }) })
	// A transport may finish its old read after a new SDK baseline cancelled it.
	conn.page = func(context.Context, dsh.SessionPageRequest) (dsh.SessionHistoryPage, error) {
		close(started)
		<-gate
		return dsh.SessionHistoryPage{Records: rootWireRecords(3, 4), HasMore: true}, nil
	}
	c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }})
	l := rootRetain(t, c, "s1", "history-race", true, "conversation")
	rootReady(t, l)
	finished := make(chan error, 1)
	go func() {
		_, err := l.(nativeplugin.SessionLeaseOperations).Call(context.Background(), "loadOlder", []any{map[string]any{"deferConsumption": true}})
		finished <- err
	}()
	rootAwait(t, started, "old history read")
	conn.emit(string(rootWireSnapshot(20, 21, false)))
	rootEventually(t, "replacement baseline", func() bool { return reflect.DeepEqual(rootSeqs(l.Events().Snapshot()), []int64{20, 21}) })
	once.Do(func() { close(gate) })
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("old page waiter did not settle")
	}
	if rootCall(t, l, "consumeOlder") != false {
		t.Fatal("old generation page remained consumable")
	}
	rootAssertSeqs(t, l, 20, 21)
	if s := l.Snapshot(); s["hasMore"] != false || s["loadingOlder"] != false || s["historyLoadStatus"] != "idle" {
		t.Fatalf("late page polluted baseline metadata: %v", s)
	}
}

func TestNativeSessionCatalogBeginSubmissionIsAvailableInRetainTurn(t *testing.T) {
	gate := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(gate) }) })
	retired := make(chan any, 1)
	c := rootCatalog(t, &rootSessionBackend{connect: func(ctx context.Context, id string) (nativeSessionConnection, error) {
		select {
		case <-gate:
			return rootConnection(rootWireSnapshot(1, 1, false)), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}})
	l := rootRetain(t, c, "s1", "same-turn", true)
	handle := rootCall(t, l, "beginSubmission", map[string]any{"text": "same turn", "attachments": []any{}, "onRetire": func(value any) { retired <- value }}).(map[string]any)
	if id, _ := handle["requestId"].(string); id == "" {
		t.Fatalf("same-turn submission=%v", handle)
	}
	select {
	case <-l.Ready():
		t.Fatal("ready resolved while connection gate was closed")
	default:
	}
	abandon, ok := handle["abandon"].(func())
	if !ok {
		t.Fatalf("abandon=%T", handle["abandon"])
	}
	abandon()
	select {
	case v := <-retired:
		if result, ok := v.(map[string]any); !ok || result["reason"] != "failed" {
			t.Fatalf("abandon retirement=%v", v)
		}
	case <-time.After(time.Second):
		t.Fatal("local submission abandon did not retire")
	}
	once.Do(func() { close(gate) })
	rootReady(t, l)
}

func TestNativeSessionCatalogDisconnectedReferenceReadyDoesNotWaitForBlockedConnect(t *testing.T) {
	started := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(gate) }) })
	c := rootCatalog(t, &rootSessionBackend{connect: func(ctx context.Context, id string) (nativeSessionConnection, error) {
		close(started)
		select {
		case <-gate:
			return rootConnection(rootWireSnapshot(1, 2, false)), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}})
	connected := rootRetain(t, c, "s1", "network", true)
	rootAwait(t, started, "blocked SDK connection")
	metadata := rootRetain(t, c, "s1", "metadata", false)
	rootReady(t, metadata)
	if s := metadata.Snapshot(); s["sessionId"] != "s1" || s["openState"] != "loading" {
		t.Fatalf("metadata while connecting=%v", s)
	}
	select {
	case <-connected.Ready():
		t.Fatal("connected reference ignored blocked SDK opening")
	default:
	}
	once.Do(func() { close(gate) })
	rootReady(t, connected)
	rootAssertSeqs(t, connected, 1, 2)
}
