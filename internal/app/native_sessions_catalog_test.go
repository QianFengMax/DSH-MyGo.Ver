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

	"dsh-mygo/internal/core/sessionlayer"
	"dsh-mygo/internal/host/dsh"
	"dsh-mygo/internal/plugins/nativeplugin"
)

// Only the SDK transport is substituted. Registry, scopes, windows and leases
// are production objects, so the assertions exercise the consumer's data path.
type rootSessionBackend struct {
	connect func(context.Context, string) (nativeSessionConnection, error)
	call    func(context.Context, string, string, []any) (any, error)
	search  func(context.Context, string) (dsh.SessionSearchResult, error)
	create  func(context.Context, string, string) (string, error)
	fork    func(context.Context, string, int64) (string, error)
}

func (b *rootSessionBackend) Connect(ctx context.Context, id string) (nativeSessionConnection, error) {
	if b.connect == nil {
		return nil, errors.New("unexpected connect: " + id)
	}
	return b.connect(ctx, id)
}
func (b *rootSessionBackend) Call(ctx context.Context, id, method string, args []any) (any, error) {
	if b.call == nil {
		return nil, fmt.Errorf("unexpected call: %s/%s", id, method)
	}
	return b.call(ctx, id, method, args)
}
func (b *rootSessionBackend) Search(ctx context.Context, q string) (dsh.SessionSearchResult, error) {
	if b.search == nil {
		return dsh.SessionSearchResult{}, errors.New("unexpected search")
	}
	return b.search(ctx, q)
}
func (b *rootSessionBackend) Create(ctx context.Context, cwd, preset string) (string, error) {
	if b.create == nil {
		return "", errors.New("unexpected create")
	}
	return b.create(ctx, cwd, preset)
}
func (b *rootSessionBackend) Fork(ctx context.Context, id string, seq int64) (string, error) {
	if b.fork == nil {
		return "", errors.New("unexpected fork")
	}
	return b.fork(ctx, id, seq)
}

type rootSessionConnection struct {
	snapshot   json.RawMessage
	events     chan dsh.Event
	closed     chan struct{}
	once       sync.Once
	closeCount atomic.Int32
	page       func(context.Context, dsh.SessionPageRequest) (dsh.SessionHistoryPage, error)
}

func rootConnection(snapshot json.RawMessage) *rootSessionConnection {
	return &rootSessionConnection{snapshot: snapshot, events: make(chan dsh.Event, 64), closed: make(chan struct{})}
}
func (c *rootSessionConnection) CurrentSnapshot() json.RawMessage {
	return append(json.RawMessage(nil), c.snapshot...)
}
func (c *rootSessionConnection) Events() <-chan dsh.Event { return c.events }
func (c *rootSessionConnection) SetConnected(context.Context, bool) error {
	return errors.New("unexpected foreground connection mutation")
}
func (c *rootSessionConnection) Page(ctx context.Context, r dsh.SessionPageRequest) (dsh.SessionHistoryPage, error) {
	if c.page == nil {
		return dsh.SessionHistoryPage{}, errors.New("unexpected history read")
	}
	return c.page(ctx, r)
}
func (c *rootSessionConnection) Close() error {
	c.closeCount.Add(1)
	c.once.Do(func() { close(c.closed); close(c.events) })
	return nil
}
func (c *rootSessionConnection) emit(raw string) { c.events <- dsh.Event{Raw: json.RawMessage(raw)} }

func rootWireRecords(first, last int64) []json.RawMessage {
	out := []json.RawMessage{}
	for seq := first; seq <= last; seq++ {
		out = append(out, json.RawMessage(fmt.Sprintf("{\"event\":{\"type\":\"user/message\",\"seq\":%d,\"time\":10,\"data\":{\"text\":\"message-%d\"}}}", seq, seq)))
	}
	return out
}
func rootWireSnapshot(first, last int64, more bool) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{"type": "snapshot", "records": rootWireRecords(first, last), "hasMore": more, "header": map[string]any{"id": "s1", "blank": false}, "projections": map[string]any{"asOfSeq": last, "values": map[string]any{"title": "One"}}})
	return raw
}
func rootCatalog(t *testing.T, b *rootSessionBackend) *nativeSessionCatalog {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return newNativeSessionCatalog(ctx, b, "E:/fixture-workspace")
}
func rootRetain(t *testing.T, c *nativeSessionCatalog, id, source string, connected bool, facets ...string) nativeplugin.SessionLease {
	t.Helper()
	lease, err := c.Retain(id, source, connected, facets)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(lease.Release)
	return lease
}
func rootAwait(t *testing.T, ch <-chan struct{}, subject string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatal("timeout: " + subject)
	}
}
func rootReady(t *testing.T, l nativeplugin.SessionLease) {
	t.Helper()
	rootAwait(t, l.Ready(), "reference ready")
	if err := l.(nativeplugin.SessionLeaseReadiness).Err(); err != nil {
		t.Fatal(err)
	}
}
func rootEventually(t *testing.T, subject string, check func() bool) {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for !check() {
		select {
		case <-deadline.C:
			t.Fatal("timeout: " + subject)
		case <-tick.C:
		}
	}
}
func rootSeqs(snapshot map[string]any) []int64 {
	entries, _ := snapshot["entries"].([]any)
	out := make([]int64, 0, len(entries))
	for _, entry := range entries {
		row, _ := entry.(map[string]any)
		event, _ := row["event"].(map[string]any)
		out = append(out, nativeSessionNumber(event["seq"]))
	}
	return out
}
func rootAssertSeqs(t *testing.T, l nativeplugin.SessionLease, want ...int64) {
	t.Helper()
	if got := rootSeqs(l.Events().Snapshot()); !reflect.DeepEqual(got, want) {
		t.Fatalf("window seqs=%v, want %v; snapshot=%v", got, want, l.Events().Snapshot())
	}
}
func rootCall(t *testing.T, l nativeplugin.SessionLease, method string, args ...any) any {
	t.Helper()
	v, err := l.(nativeplugin.SessionLeaseOperations).Call(context.Background(), method, args)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	return v
}

func TestNativeSessionCatalogRetainSharesOpeningAndSettlesReferencesIndependently(t *testing.T) {
	started := make(chan struct{})
	unblock := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(unblock) }) })
	conn := rootConnection(rootWireSnapshot(1, 2, false))
	var opens atomic.Int32
	c := rootCatalog(t, &rootSessionBackend{connect: func(ctx context.Context, id string) (nativeSessionConnection, error) {
		opens.Add(1)
		close(started)
		select {
		case <-unblock:
			return conn, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}})
	// A blocked SDK opening must not hold Retain, including a second subscriber.
	returned := make(chan nativeplugin.SessionLease, 1)
	go func() {
		l, err := c.Retain("s1", "first", true, []string{"conversation"})
		if err != nil {
			returned <- nil
			return
		}
		returned <- l
	}()
	var first nativeplugin.SessionLease
	select {
	case first = <-returned:
	case <-time.After(time.Second):
		t.Fatal("retain blocked on SDK opening")
	}
	if first == nil {
		t.Fatal("retain failed")
	}
	t.Cleanup(first.Release)
	rootAwait(t, started, "SDK connect")
	second := rootRetain(t, c, "s1", "second", true)
	select {
	case <-first.Ready():
		t.Fatal("opening reference became ready before SDK snapshot")
	default:
	}
	select {
	case <-second.Ready():
		t.Fatal("shared reference became ready before SDK snapshot")
	default:
	}
	first.Release()
	rootAwait(t, first.Ready(), "released reference ready rejection")
	if !errors.Is(first.(nativeplugin.SessionLeaseReadiness).Err(), sessionlayer.ErrReleased) {
		t.Fatalf("released readiness=%v", first.(nativeplugin.SessionLeaseReadiness).Err())
	}
	once.Do(func() { close(unblock) })
	rootReady(t, second)
	rootEventually(t, "shared opening snapshot", func() bool { return len(rootSeqs(second.Events().Snapshot())) == 2 })
	rootAssertSeqs(t, second, 1, 2)
	if opens.Load() != 1 {
		t.Fatalf("shared retain opened %d SDK owners", opens.Load())
	}
	if info := c.RetainInfo("s1"); info["referenceCount"] != 1 || info["connectionCount"] != 1 {
		t.Fatalf("retention=%v", info)
	}
	select {
	case <-conn.closed:
		t.Fatal("one release closed sibling's connection")
	default:
	}
	conn.emit("{\"type\":\"assistant/message\",\"seq\":3,\"time\":20,\"data\":{\"text\":\"live\"}}")
	rootEventually(t, "live SDK event", func() bool { return len(rootSeqs(second.Events().Snapshot())) == 3 })
	rootAssertSeqs(t, second, 1, 2, 3)
	second.Release()
	rootAwait(t, conn.closed, "final resource close")
	if conn.closeCount.Load() != 1 {
		t.Fatalf("connection closed %d times", conn.closeCount.Load())
	}
	if c.RetainInfo("s1")["referenceCount"] != 0 {
		t.Fatal("final release retained a reference")
	}
}

func TestNativeSessionCatalogIndependentSessionReadiness(t *testing.T) {
	gate := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(gate) }) })
	blocked := make(chan struct{})
	c := rootCatalog(t, &rootSessionBackend{connect: func(ctx context.Context, id string) (nativeSessionConnection, error) {
		if id == "slow" {
			close(blocked)
			select {
			case <-gate:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return rootConnection(rootWireSnapshot(1, 1, false)), nil
	}})
	slow := rootRetain(t, c, "slow", "slow", true)
	rootAwait(t, blocked, "slow opening")
	fast := rootRetain(t, c, "fast", "fast", true)
	rootReady(t, fast)
	if fast.Snapshot()["openState"] != "open" || fast.SessionID() != "fast" {
		t.Fatalf("fast=%v", fast.Snapshot())
	}
	select {
	case <-slow.Ready():
		t.Fatal("unrelated opening settled slow reference")
	default:
	}
	once.Do(func() { close(gate) })
	rootReady(t, slow)
}

func TestNativeSessionCatalogFinalReleaseBeforeReadyClosesLateResource(t *testing.T) {
	started := make(chan struct{})
	gate := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(gate) }) })
	conn := rootConnection(rootWireSnapshot(1, 1, false))
	c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) {
		close(started)
		<-gate
		return conn, nil
	}})
	l := rootRetain(t, c, "s1", "released-before-ready", true)
	rootAwait(t, started, "opening")
	l.Release()
	rootAwait(t, l.Ready(), "release settlement")
	if !errors.Is(l.(nativeplugin.SessionLeaseReadiness).Err(), sessionlayer.ErrReleased) {
		t.Fatal("released opening did not reject")
	}
	once.Do(func() { close(gate) })
	rootAwait(t, conn.closed, "late SDK resource disposal")
	rootEventually(t, "released late scope removal", func() bool { _, ok := c.Snapshot("s1"); return !ok })
}

func TestNativeSessionCatalogConnectionUpgradeDisconnectAndReconnect(t *testing.T) {
	first := rootConnection(rootWireSnapshot(1, 2, false))
	next := rootConnection(rootWireSnapshot(1, 3, false))
	gate := make(chan struct{})
	started := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(gate) }) })
	var opens atomic.Int32
	c := rootCatalog(t, &rootSessionBackend{connect: func(ctx context.Context, id string) (nativeSessionConnection, error) {
		if opens.Add(1) == 1 {
			close(started)
			select {
			case <-gate:
				return first, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return next, nil
	}})
	observer := rootRetain(t, c, "s1", "metadata", false)
	rootReady(t, observer)
	if observer.Snapshot()["openState"] != "cold" || opens.Load() != 0 {
		t.Fatalf("connection=false acquired SDK resources: %v", observer.Snapshot())
	}
	online := rootRetain(t, c, "s1", "online", true)
	rootAwait(t, started, "upgrade connect")
	select {
	case <-online.Ready():
		t.Fatal("upgrade ready resolved before real connect")
	default:
	}
	if observer.Snapshot()["openState"] != "loading" {
		t.Fatalf("metadata missed loading transition: %v", observer.Snapshot())
	}
	once.Do(func() { close(gate) })
	rootReady(t, online)
	rootEventually(t, "opened snapshot", func() bool { return len(rootSeqs(online.Events().Snapshot())) == 2 })
	online.Release()
	rootAwait(t, first.closed, "connection owner close while metadata retained")
	rootEventually(t, "cold disconnected snapshot", func() bool {
		return observer.Snapshot()["openState"] == "cold" && len(rootSeqs(observer.Events().Snapshot())) == 0
	})
	reconnected := rootRetain(t, c, "s1", "reconnected", true)
	rootReady(t, reconnected)
	rootEventually(t, "new SDK snapshot", func() bool { return len(rootSeqs(reconnected.Events().Snapshot())) == 3 })
	rootAssertSeqs(t, reconnected, 1, 2, 3)
	if opens.Load() != 2 {
		t.Fatalf("reconnect used %d real SDK owners", opens.Load())
	}
	reconnected.Release()
	rootAwait(t, next.closed, "reconnected owner close")
	if c.RetainInfo("s1")["referenceCount"] != 1 {
		t.Fatal("metadata reference was lost on reconnect")
	}
}

func TestNativeSessionCatalogSearchCancellationIsRequestLocal(t *testing.T) {
	started := make(chan string, 3)
	finish := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(finish) }) })
	c := rootCatalog(t, &rootSessionBackend{search: func(ctx context.Context, q string) (dsh.SessionSearchResult, error) {
		started <- q
		select {
		case <-ctx.Done():
			return dsh.SessionSearchResult{}, ctx.Err()
		case <-finish:
			return dsh.SessionSearchResult{Items: []dsh.SessionSearchHit{{SessionID: "found-" + q, Snippet: "exact " + q}}, HasMore: true}, nil
		}
	}})
	firstCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := make(chan error, 1)
	second := make(chan map[string]any, 1)
	secondErr := make(chan error, 1)
	go func() { _, err := c.SearchContext(firstCtx, "first"); first <- err }()
	go func() { v, err := c.SearchContext(context.Background(), "second"); second <- v; secondErr <- err }()
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("search did not enter transport")
		}
	}
	cancel()
	select {
	case err := <-first:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled search=%v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("search cancellation did not reach transport")
	}
	select {
	case v := <-second:
		t.Fatalf("sibling search settled on another request cancellation: %v", v)
	default:
	}
	once.Do(func() { close(finish) })
	var got map[string]any
	select {
	case got = <-second:
	case <-time.After(time.Second):
		t.Fatal("sibling search did not finish")
	}
	if err := <-secondErr; err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"ok": true, "value": map[string]any{"items": []any{map[string]any{"sessionId": "found-second", "snippet": "exact second"}}, "hasMore": true}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("search=%v, want %v", got, want)
	}
}

func TestNativeSessionCatalogCreateAndForkForwardOwnedParameters(t *testing.T) {
	type creation struct{ cwd, preset string }
	creates := make(chan creation, 2)
	forks := make(chan struct {
		id  string
		seq int64
	}, 2)
	c := rootCatalog(t, &rootSessionBackend{create: func(ctx context.Context, cwd, preset string) (string, error) {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		creates <- creation{cwd, preset}
		return "created", nil
	}, fork: func(ctx context.Context, id string, seq int64) (string, error) {
		forks <- struct {
			id  string
			seq int64
		}{id, seq}
		return "forked", nil
	}})
	c.active = "active-owned"
	for _, test := range []struct{ cwd, preset, want string }{{"", "agent", "E:/fixture-workspace"}, {"D:/other", "review", "D:/other"}} {
		id, err := c.Create(test.cwd, test.preset)
		if err != nil || id != "created" {
			t.Fatalf("create=%q,%v", id, err)
		}
		if got := <-creates; got != (creation{test.want, test.preset}) {
			t.Fatalf("create params=%v", got)
		}
	}
	for _, test := range []struct {
		id, want string
		seq      int64
	}{{"", "active-owned", 0}, {"source", "source", 42}} {
		id, err := c.Fork(test.id, test.seq)
		if err != nil || id != "forked" {
			t.Fatalf("fork=%q,%v", id, err)
		}
		got := <-forks
		if got.id != test.want || got.seq != test.seq {
			t.Fatalf("fork params=%v", got)
		}
	}
}
