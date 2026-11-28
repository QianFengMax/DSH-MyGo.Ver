package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func windowRecord(seq int64, kind string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf("{\"event\":{\"type\":%q,\"seq\":%d,\"time\":10,\"data\":{}}}", kind, seq))
}

func windowRange(first, last int64) []json.RawMessage {
	records := make([]json.RawMessage, 0, last-first+1)
	for seq := first; seq <= last; seq++ {
		records = append(records, windowRecord(seq, "user/message"))
	}
	return records
}

func windowTurns(turns int) []json.RawMessage {
	records := make([]json.RawMessage, 0, turns*3)
	for seq := 0; seq < turns*3; seq++ {
		kind := []string{"turn/start", "user/message", "assistant/message"}[seq%3]
		records = append(records, windowRecord(int64(seq), kind))
	}
	return records
}

func windowEntries(t *testing.T, snapshot map[string]any) []any {
	t.Helper()
	entries, ok := snapshot["entries"].([]any)
	if !ok {
		t.Fatalf("entries is %T", snapshot["entries"])
	}
	return entries
}

func windowSeqs(t *testing.T, snapshot map[string]any) []int64 {
	t.Helper()
	entries := windowEntries(t, snapshot)
	seqs := make([]int64, 0, len(entries))
	for _, entry := range entries {
		event := entry.(map[string]any)["event"].(map[string]any)
		switch seq := event["seq"].(type) {
		case int64:
			seqs = append(seqs, seq)
		case float64:
			seqs = append(seqs, int64(seq))
		default:
			t.Fatalf("seq is %T", seq)
		}
	}
	return seqs
}

func windowChange(t *testing.T, snapshot map[string]any, kind string, count int) {
	t.Helper()
	change := snapshot["change"].(map[string]any)
	if change["kind"] != kind || len(change["entries"].([]any)) != count {
		t.Fatalf("change=%v, want %s with %d entries", change, kind, count)
	}
}

func TestNativeSessionWindowRetainsMoreThanTwoThousandEvents(t *testing.T) {
	s := newNativeSessionEvents()
	records := windowRange(0, 3004)
	// The page overlaps itself and arrives unsorted, as snapshot/live reconciliation can.
	records[0], records[3004] = records[3004], records[0]
	records = append(records, windowRecord(1200, "user/message"))
	s.Replace(records, false)
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	snapshot := s.Snapshot()
	if len(windowEntries(t, snapshot)) != 3005 || s.BaseSeq() != 0 || s.LastSeq() != 3004 || s.HasMore() {
		t.Fatalf("lost history: count=%d, base=%d, last=%d, more=%v", len(windowEntries(t, snapshot)), s.BaseSeq(), s.LastSeq(), s.HasMore())
	}
	for i, seq := range windowSeqs(t, snapshot) {
		if seq != int64(i) {
			t.Fatalf("event %d has seq %d", i, seq)
		}
	}
	s.Append(windowRecord(3005, "assistant/message"))
	if len(windowEntries(t, s.Snapshot())) != 3006 {
		t.Fatal("live append truncated loaded history")
	}
}

func TestNativeSessionWindowSnapshotLiveDedupAndContiguousOutOfOrderTail(t *testing.T) {
	s := newNativeSessionEvents()
	s.Replace(windowRange(10, 12), true)
	s.Append(windowRecord(12, "user/message"))
	if s.Snapshot()["revision"] != 1 {
		t.Fatal("duplicate live event published a revision")
	}
	s.Append(windowRecord(14, "user/message"))
	if s.LastSeq() != 12 || s.Snapshot()["revision"] != 1 {
		t.Fatal("out-of-order gap became visible")
	}
	if through, ok := s.GapThrough(); !ok || through != 14 {
		t.Fatalf("gap=%d,%v", through, ok)
	}
	s.Append(windowRecord(13, "user/message"))
	snapshot := s.Snapshot()
	if !reflect.DeepEqual(windowSeqs(t, snapshot), []int64{10, 11, 12, 13, 14}) {
		t.Fatalf("unordered tail: %v", windowSeqs(t, snapshot))
	}
	windowChange(t, snapshot, "append", 2)
	if snapshot["revision"] != 2 {
		t.Fatalf("revision=%v", snapshot["revision"])
	}
	if _, ok := s.GapThrough(); ok {
		t.Fatal("completed gap still requests repair")
	}
	// A snapshot cut raced with seq 14 and must neither duplicate nor lose it.
	s.Replace(windowRange(9, 13), true)
	if !reflect.DeepEqual(windowSeqs(t, s.Snapshot()), []int64{9, 10, 11, 12, 13, 14}) {
		t.Fatalf("snapshot/live reconciliation=%v", s.Snapshot())
	}
	s.Append(windowRecord(13, "user/message"))
	if s.Snapshot()["revision"] != 3 {
		t.Fatal("replayed event changed the replacement")
	}
}

func TestNativeSessionWindowPrependDeltaRevisionAndHasMore(t *testing.T) {
	s := newNativeSessionEvents()
	s.Replace(windowRange(4, 6), true)
	s.Prepend(windowRange(2, 4), true)
	snapshot := s.Snapshot()
	windowChange(t, snapshot, "prepend", 2)
	if snapshot["revision"] != 2 || s.BaseSeq() != 2 || !s.HasMore() {
		t.Fatalf("first prepend=%v", snapshot)
	}
	s.Prepend(windowRange(0, 2), false)
	snapshot = s.Snapshot()
	windowChange(t, snapshot, "prepend", 2)
	if snapshot["revision"] != 3 || s.BaseSeq() != 0 || s.HasMore() {
		t.Fatalf("final prepend=%v", snapshot)
	}
	s.Prepend(windowRange(0, 2), false)
	if s.Snapshot()["revision"] != 3 {
		t.Fatal("identical page published again")
	}
	s.Prepend(nil, true)
	snapshot = s.Snapshot()
	windowChange(t, snapshot, "prepend", 0)
	if snapshot["revision"] != 4 || !s.HasMore() {
		t.Fatal("metadata-only hasMore change was not published")
	}
}

func TestNativeSessionWindowBufferRestoresAllPagesAndHostHasMore(t *testing.T) {
	for _, hostMore := range []bool{false, true} {
		t.Run(fmt.Sprint(hostMore), func(t *testing.T) {
			s := newNativeSessionEvents()
			records := windowTurns(1010)
			s.Replace(records, hostMore)
			s.BufferOlder()
			if !s.HasBuffered() || !s.HasMore() || s.BaseSeq() <= 0 {
				t.Fatal("older segment was not buffered")
			}
			if count := len(windowEntries(t, s.Snapshot())); count != 75 {
				t.Fatalf("visible tail=%d, want turn-aligned 50 message/25 turn tail (75 events)", count)
			}
			pages := 0
			for {
				before := s.BaseSeq()
				revision := s.Snapshot()["revision"]
				page, more, ok := s.TakeBuffered()
				if !ok {
					break
				}
				pages++
				if s.BaseSeq() != before || s.Snapshot()["revision"] != revision {
					t.Fatal("deferred local read moved visible window")
				}
				s.Prepend(page, more)
				if s.Err() != nil {
					t.Fatal(s.Err())
				}
				if s.BaseSeq() >= before {
					t.Fatal("buffer page did not move cursor")
				}
			}
			if pages < 2 || s.HasBuffered() || s.HasMore() != hostMore || s.BaseSeq() != 0 {
				t.Fatalf("buffer restore pages=%d base=%d more=%v", pages, s.BaseSeq(), s.HasMore())
			}
			if got := len(windowEntries(t, s.Snapshot())); got != len(records) {
				t.Fatalf("restored %d of %d records", got, len(records))
			}
			for i, seq := range windowSeqs(t, s.Snapshot()) {
				if seq != int64(i) {
					t.Fatalf("restored seq at %d=%d", i, seq)
				}
			}
			// Releasing the facet again after restoration must remain lossless.
			s.BufferOlder()
			if !s.HasBuffered() {
				t.Fatal("buffer was not reusable after recovery")
			}
		})
	}
}

func TestNativeSessionWindowSpanOwnsCursorAndSurvivesLocalBuffer(t *testing.T) {
	s := newNativeSessionEvents()
	s.Replace([]json.RawMessage{json.RawMessage(`{"event":{"type":"assistant/message","seq":19,"data":{}},"span":{"firstSeq":10,"lastSeq":19,"tag":"keep"}}`), windowRecord(20, "turn/start")}, true)
	if s.BaseSeq() != 10 || s.LastSeq() != 20 {
		t.Fatalf("span cursors=%d..%d", s.BaseSeq(), s.LastSeq())
	}
	s.Append(windowRecord(18, "assistant/message"))
	if len(windowEntries(t, s.Snapshot())) != 2 {
		t.Fatal("live event already represented by a span was duplicated")
	}
	s.Prepend([]json.RawMessage{json.RawMessage(`{"event":{"type":"user/message","seq":9,"data":{}},"span":{"firstSeq":5,"lastSeq":9}}`)}, true)
	if s.BaseSeq() != 5 {
		t.Fatal("prepend used representative event seq instead of span.firstSeq")
	}
	span := windowEntries(t, s.Snapshot())[1].(map[string]any)["span"].(map[string]any)
	if span["tag"] != "keep" {
		t.Fatal("record span metadata was dropped")
	}
	tail := windowTurns(30)
	for i := range tail {
		tail[i] = windowRecord(int64(i+21), []string{"turn/start", "user/message", "assistant/message"}[i%3])
	}
	for _, record := range tail {
		s.Append(record)
	}
	s.BufferOlder()
	page, _, ok := s.TakeBuffered()
	if !ok {
		t.Fatal("span page was not buffered")
	}
	joined := string(bytesJoinWindow(page))
	if !strings.Contains(joined, `"tag":"keep"`) || !strings.Contains(joined, `"firstSeq":10`) {
		t.Fatalf("span lost in buffer: %s", joined)
	}
}

func bytesJoinWindow(records []json.RawMessage) []byte {
	var out []byte
	for _, record := range records {
		out = append(out, record...)
	}
	return out
}

func TestNativeSessionWindowControlFramesTransientAndSettlement(t *testing.T) {
	s := newNativeSessionEvents()
	s.Append(json.RawMessage(`{"type":"user/message","seq":null,"data":{}}`))
	if len(windowEntries(t, s.Snapshot())) != 0 || s.Snapshot()["revision"] != 0 {
		t.Fatal("null cursor became durable seq zero")
	}
	s.Replace(windowRange(0, 0), false)
	for _, kind := range []string{"snapshot", "projection", "projection-baseline", "header", "status", "assistant-stream", "heartbeat"} {
		s.Append(json.RawMessage(fmt.Sprintf("{\"type\":%q,\"seq\":1}", kind)))
	}
	if s.LastSeq() != 0 || s.Snapshot()["revision"] != 1 {
		t.Fatal("control frame entered durable history")
	}
	transient := json.RawMessage(`{"type":"transient","event":{"type":"assistant/live-chunk","seq":0.5,"time":20,"data":{"attemptId":"a","turn":1,"step":1,"chunk":{"type":"text","text":"hi"}}}}`)
	s.Append(transient)
	s.Append(transient)
	if s.BaseSeq() != 0 || s.LastSeq() != 0 || len(windowEntries(t, s.Snapshot())) != 2 {
		t.Fatal("transient affected durable cursor or duplicated")
	}
	s.Append(json.RawMessage(`{"type":"transient","event":{"type":"assistant/live-chunk","seq":0.75,"data":{"attemptId":"b","turn":1,"step":1}}}`))
	s.Append(json.RawMessage(`{"type":"assistant/message","seq":1,"surfaceOp":"append","data":{"attemptId":"a","turn":1,"step":1}}`))
	entries := windowEntries(t, s.Snapshot())
	if len(entries) != 3 || s.LastSeq() != 1 {
		t.Fatalf("settlement did not replace only matching transient: %v", entries)
	}
	for _, value := range entries {
		e := value.(map[string]any)
		if e["type"] == "transient" && e["event"].(map[string]any)["data"].(map[string]any)["attemptId"] != "b" {
			t.Fatal("settled attempt remains visible")
		}
	}
	s.Append(transient)
	if len(windowEntries(t, s.Snapshot())) != 3 {
		t.Fatal("late settled chunk resurrected")
	}
	// Durable settlement may name turn/step rather than carrying process-local attemptId.
	s.Append(json.RawMessage(`{"type":"assistant/attempt","seq":2,"data":{"turn":1,"step":1}}`))
	if len(windowEntries(t, s.Snapshot())) != 3 {
		t.Fatal("turn/step settlement did not retire transient")
	}
	s.Append(json.RawMessage(`{"type":"user/message","seq":3.5,"data":{}}`))
	if s.Err() == nil || s.LastSeq() != 2 {
		t.Fatal("fractional durable seq entered cursor algebra")
	}
}

func TestNativeSessionWindowRejectsDisconnectedPagesAndRepairsGap(t *testing.T) {
	s := newNativeSessionEvents()
	s.Replace(windowRange(5, 7), true)
	s.Prepend(windowRange(0, 2), false)
	if s.Err() == nil || s.BaseSeq() != 5 || !s.HasMore() || s.Snapshot()["revision"] != 1 {
		t.Fatal("disconnected prepend changed published history")
	}
	s.Replace([]json.RawMessage{windowRecord(3, "user/message"), windowRecord(5, "user/message")}, false)
	if s.Err() == nil || s.BaseSeq() != 5 {
		t.Fatal("invalid replacement was published")
	}
	s.Append(windowRecord(10, "user/message"))
	s.Replace(windowRange(4, 9), true)
	if s.Err() != nil || s.BaseSeq() != 4 || s.LastSeq() != 10 {
		t.Fatalf("gap repair=%v, error=%v", s.Snapshot(), s.Err())
	}
	if _, ok := s.GapThrough(); ok {
		t.Fatal("repair retained already-applied gap")
	}
}

func TestNativeSessionWindowSubscriptionIsolationAndClose(t *testing.T) {
	s := newNativeSessionEvents()
	calls := 0
	stop := s.Subscribe(func(snapshot map[string]any) {
		calls++
		_ = s.Snapshot()
		windowEntries(t, snapshot)[0].(map[string]any)["event"].(map[string]any)["type"] = "mutated"
	})
	s.Replace(windowRange(0, 0), false)
	if windowEntries(t, s.Snapshot())[0].(map[string]any)["event"].(map[string]any)["type"] != "user/message" {
		t.Fatal("subscriber mutated source")
	}
	snapshot := s.Snapshot()
	windowEntries(t, snapshot)[0].(map[string]any)["event"].(map[string]any)["type"] = "mutated-again"
	if windowEntries(t, s.Snapshot())[0].(map[string]any)["event"].(map[string]any)["type"] != "user/message" {
		t.Fatal("caller mutated source")
	}
	stop()
	stop()
	s.Append(windowRecord(1, "user/message"))
	if calls != 1 {
		t.Fatal("unsubscribe did not stop callback")
	}
	s.close()
	s.Append(windowRecord(2, "user/message"))
	s.Replace(windowRange(0, 4), false)
	s.Prepend(nil, true)
	s.BufferOlder()
	if s.LastSeq() != 1 || calls != 1 {
		t.Fatal("closed source changed")
	}
	s.Subscribe(func(map[string]any) { t.Fatal("closed source accepted callback") })()
}

func TestNativeSessionWindowInsertingBeforeTransientPublishesExactDelta(t *testing.T) {
	s := newNativeSessionEvents()
	s.Replace(windowRange(0, 0), false)
	for index := 0; index < 4; index++ {
		s.Append(json.RawMessage(fmt.Sprintf("{\"type\":\"transient\",\"event\":{\"type\":\"assistant/live-chunk\",\"seq\":1.%d,\"data\":{\"attemptId\":\"a\",\"turn\":1,\"step\":1}}}", index+1)))
	}
	s.Append(windowRecord(1, "plugin/event"))
	snapshot := s.Snapshot()
	windowChange(t, snapshot, "replace", 6)
	if windowSeqs(t, snapshot)[1] != 1 {
		t.Fatal("durable insertion did not sort before later transient chunks")
	}
}

func TestNativeSessionWindowOpaquePluginDataAndPartialSpanRejection(t *testing.T) {
	s := newNativeSessionEvents()
	s.Replace([]json.RawMessage{json.RawMessage(`{"event":{"type":"plugin/event","seq":0,"data":["opaque",1]}}`)}, false)
	if s.Err() != nil || s.LastSeq() != 0 {
		t.Fatalf("opaque plugin data rejected: %v", s.Err())
	}
	s.Append(json.RawMessage(`{"event":{"type":"plugin/event","seq":4,"data":"payload"},"span":{"firstSeq":1,"lastSeq":4}}`))
	if s.Err() != nil || s.LastSeq() != 4 {
		t.Fatalf("contiguous span rejected: %v", s.Err())
	}
	revision := s.Snapshot()["revision"]
	s.Replace(windowRange(0, 2), false)
	if s.Err() == nil || s.LastSeq() != 4 || s.Snapshot()["revision"] != revision {
		t.Fatal("snapshot cut split a previously accepted durable span")
	}
	s.Append(json.RawMessage(`{"event":{"type":"plugin/event","seq":7,"data":null},"span":{"firstSeq":4,"lastSeq":7}}`))
	if s.Err() == nil || s.LastSeq() != 4 {
		t.Fatal("partially overlapping live range changed durable cursor")
	}
}

func TestNativeSessionWindowClearDiscardsDisconnectedHistory(t *testing.T) {
	s := newNativeSessionEvents()
	s.Replace(windowTurns(30), true)
	s.BufferOlder()
	s.Append(windowRecord(95, "user/message"))
	s.Clear()
	snapshot := s.Snapshot()
	windowChange(t, snapshot, "replace", 0)
	if len(windowEntries(t, snapshot)) != 0 || s.HasMore() || s.HasBuffered() || s.BaseSeq() != 0 || s.LastSeq() != -1 || s.Err() != nil {
		t.Fatalf("disconnect retained history: %v", snapshot)
	}
	if _, ok := s.GapThrough(); ok {
		t.Fatal("disconnected live gap survived Clear")
	}
	if _, _, ok := s.TakeBuffered(); ok {
		t.Fatal("disconnected local buffer survived Clear")
	}
	s.Replace(windowRange(5, 7), true)
	if len(windowEntries(t, s.Snapshot())) != 3 || s.LastSeq() != 7 {
		t.Fatal("reconnect restored an old live suffix")
	}
}

func TestNativeSessionWindowDeferredNotificationsKeepEachRevision(t *testing.T) {
	s := newNativeSessionEvents()
	var feedMu sync.Mutex
	var seen []map[string]any
	var repeatEnd func()
	s.Subscribe(func(snapshot map[string]any) {
		repeatEnd() // Idempotent end may itself be reentered by its drain callback.
		feedMu.Lock()
		defer feedMu.Unlock()
		seen = append(seen, snapshot)
		_ = s.Snapshot()
	})
	feedMu.Lock()
	outer := s.DeferNotifications()
	s.Replace(windowRange(0, 0), true)
	inner := s.DeferNotifications()
	repeatEnd = inner
	s.Append(windowRecord(1, "user/message"))
	s.Prepend(nil, false)
	if len(seen) != 0 || s.Snapshot()["revision"] != 3 {
		t.Fatal("notification was not deferred while the new revision committed")
	}
	feedMu.Unlock()
	outer()
	outer()
	if len(seen) != 0 {
		t.Fatal("outer end released an outstanding nested hold")
	}
	inner()
	inner()
	if len(seen) != 3 {
		t.Fatalf("delivered %d of 3 committed revisions", len(seen))
	}
	for index, snapshot := range seen {
		if snapshot["revision"] != index+1 {
			t.Fatalf("delivery order=%v", seen)
		}
		count := 2
		if index == 0 {
			count = 1
		}
		if len(windowEntries(t, snapshot)) != count || snapshot["hasMore"] != (index < 2) {
			t.Fatalf("revision %d did not keep its own committed snapshot: %v", index+1, snapshot)
		}
	}
	windowChange(t, seen[0], "replace", 1)
	windowChange(t, seen[1], "append", 1)
	windowChange(t, seen[2], "prepend", 0)
	windowEntries(t, seen[0])[0].(map[string]any)["event"].(map[string]any)["type"] = "consumer-mutation"
	if windowEntries(t, seen[1])[0].(map[string]any)["event"].(map[string]any)["type"] != "user/message" {
		t.Fatal("queued revision snapshots shared mutable data")
	}
}

func TestNativeSessionWindowReentrantNotificationsAreSerialized(t *testing.T) {
	s := newNativeSessionEvents()
	var active atomic.Int32
	var concurrent atomic.Bool
	var mu sync.Mutex
	var revisions []int
	publish := true
	for listener := 0; listener < 2; listener++ {
		owner := listener
		s.Subscribe(func(snapshot map[string]any) {
			if active.Add(1) != 1 {
				concurrent.Store(true)
			}
			defer active.Add(-1)
			revision := snapshot["revision"].(int)
			mu.Lock()
			revisions = append(revisions, revision)
			mu.Unlock()
			if owner == 0 && revision == 1 && publish {
				publish = false
				s.Append(windowRecord(1, "user/message"))
			}
		})
	}
	s.Replace(windowRange(0, 0), false)
	if concurrent.Load() {
		t.Fatal("reentrant publication recursively entered a notification callback")
	}
	if !reflect.DeepEqual(revisions, []int{1, 1, 2, 2}) {
		t.Fatalf("one revision overtook another subscriber: %v", revisions)
	}
}

func TestNativeSessionWindowConcurrentNotificationsStayInCommitOrder(t *testing.T) {
	s := newNativeSessionEvents()
	const commits = 16
	entered := make(chan struct{})
	release := make(chan struct{})
	initialDone := make(chan struct{})
	var mu sync.Mutex
	var revisions []int
	var counts []int
	var active atomic.Int32
	var concurrent atomic.Bool
	s.Subscribe(func(snapshot map[string]any) {
		if active.Add(1) != 1 {
			concurrent.Store(true)
		}
		defer active.Add(-1)
		revision := snapshot["revision"].(int)
		mu.Lock()
		revisions = append(revisions, revision)
		counts = append(counts, len(snapshot["entries"].([]any)))
		mu.Unlock()
		if revision == 1 {
			close(entered)
			<-release
		}
	})
	go func() { s.Replace(windowRange(0, 0), false); close(initialDone) }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("initial callback did not start")
	}
	var workers sync.WaitGroup
	for index := 0; index < commits; index++ {
		workers.Add(1)
		go func() { defer workers.Done(); s.Clear() }()
	}
	committed := make(chan struct{})
	go func() { workers.Wait(); close(committed) }()
	select {
	case <-committed:
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("commits waited for an active observer callback")
	}
	mu.Lock()
	beforeRelease := len(revisions)
	mu.Unlock()
	close(release)
	select {
	case <-initialDone:
	case <-time.After(5 * time.Second):
		t.Fatal("notification FIFO did not drain")
	}
	if concurrent.Load() || beforeRelease != 1 {
		t.Fatalf("concurrent dispatch while revision 1 was held: concurrent=%v count=%d", concurrent.Load(), beforeRelease)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(revisions) != commits+1 {
		t.Fatalf("lost committed notifications: %v", revisions)
	}
	for index, revision := range revisions {
		if revision != index+1 {
			t.Fatalf("commit order=%v", revisions)
		}
		expected := 0
		if index == 0 {
			expected = 1
		}
		if counts[index] != expected {
			t.Fatalf("revision %d used a later mutable snapshot: counts=%v", revision, counts)
		}
	}
}

func TestNativeSessionWindowCallbackCanPauseAndResumeDraining(t *testing.T) {
	s := newNativeSessionEvents()
	var end func()
	var revisions []int
	s.Subscribe(func(snapshot map[string]any) {
		revision := snapshot["revision"].(int)
		revisions = append(revisions, revision)
		if revision == 1 {
			end = s.DeferNotifications()
			s.Append(windowRecord(1, "user/message"))
		}
	})
	s.Replace(windowRange(0, 0), false)
	if !reflect.DeepEqual(revisions, []int{1}) || s.Snapshot()["revision"] != 2 {
		t.Fatalf("callback deferral was ignored: %v", revisions)
	}
	end()
	if !reflect.DeepEqual(revisions, []int{1, 2}) {
		t.Fatalf("paused drainer did not resume: %v", revisions)
	}
	stop := s.DeferNotifications()
	s.Append(windowRecord(2, "user/message"))
	s.close()
	stop()
	stop()
	if !reflect.DeepEqual(revisions, []int{1, 2}) {
		t.Fatal("closed source delivered deferred notifications")
	}
	s.DeferNotifications()()
}

func TestNativeSessionWindowListenerPanicLeavesSourceDrainable(t *testing.T) {
	s := newNativeSessionEvents()
	calls := 0
	s.Subscribe(func(map[string]any) {
		calls++
		if calls == 1 {
			panic("observer failure")
		}
	})
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("listener panic was silently swallowed")
			}
		}()
		s.Replace(windowRange(0, 0), false)
	}()
	s.Append(windowRecord(1, "user/message"))
	if calls != 2 {
		t.Fatal("listener panic left the notification drainer latched")
	}
}

func TestNativeSessionWindowKeepsInt64CursorPrecision(t *testing.T) {
	const first int64 = 9007199254740992
	s := newNativeSessionEvents()
	s.Replace(windowRange(first, first+2), true)
	if s.BaseSeq() != first || s.LastSeq() != first+2 {
		t.Fatal("durable cursor lost integer precision")
	}
	s.Append(json.RawMessage(`{"event":{"type":"plugin/event","seq":9007199254740995,"data":{"source":9007199254740993}}}`))
	encoded, err := json.Marshal(s.Snapshot())
	if err != nil || !strings.Contains(string(encoded), `"source":9007199254740993`) {
		t.Fatalf("event seq rounded across JSON roundtrip: %s, %v", encoded, err)
	}
}
