package sessionstate_test

import (
	"encoding/json"
	"reflect"
	"sync"
	"testing"

	"dsh-mygo/internal/core/sessionstate"
)

func TestMapSourceCommitNotifiesAfterOwnerUnlockAndKeepsReentrantOrder(t *testing.T) {
	source := sessionstate.NewMapSource(map[string]any{"value": 0})
	defer source.Close()
	var owner sync.Mutex
	var received []int
	source.Subscribe(func(snapshot map[string]any) {
		if !owner.TryLock() {
			t.Error("notification ran while the owning state mutex was locked")
			return
		}
		owner.Unlock()
		value := snapshot["value"].(int)
		received = append(received, value)
		// A listener may read and update the source without interrupting FIFO.
		_ = source.Snapshot()
		if value == 1 {
			source.Set(map[string]any{"value": 2})
		}
		snapshot["value"] = -1
	})
	input := map[string]any{"value": 1}
	owner.Lock()
	notify := source.Store(input)
	input["value"] = 99
	if len(received) != 0 || source.Snapshot()["value"] != 1 {
		t.Error("Store must commit a private snapshot without notifying under the owner lock")
	}
	owner.Unlock()
	notify()
	notify()
	if !reflect.DeepEqual(received, []int{1, 2}) || source.Snapshot()["value"] != 2 {
		t.Fatalf("reentrant publication order or snapshot isolation changed: %v, %v", received, source.Snapshot())
	}
}

func TestProjectionSourceSurvivesBaselinesAndRejectsStaleWrites(t *testing.T) {
	projections := sessionstate.NewProjections()
	defer projections.Close()
	source := projections.Source("title")
	var received []any
	source.Subscribe(func(value any) { received = append(received, value) })
	flush := projections.DeferNotifications()
	projections.Baseline(map[string]any{"title": "opening"}, 4)
	if len(received) != 0 || source.Snapshot() != "opening" {
		t.Fatal("deferred baseline did not commit before notification")
	}
	if projections.Apply("title", "stale", 3) {
		t.Fatal("an older live projection replaced the baseline")
	}
	projections.Baseline(map[string]any{}, 5)
	if source.Snapshot() != nil {
		t.Fatal("a removed projection left the subscribed source populated")
	}
	if !projections.Apply("title", "restored", 6) {
		t.Fatal("a later live projection did not restore its existing source")
	}
	flush()
	flush()
	if !reflect.DeepEqual(received, []any{"opening", nil, "restored"}) || source.Snapshot() != "restored" || projections.SeqOf("title") != 6 {
		t.Fatalf("projection subscription, sequence or FIFO changed: %v, %v", received, projections.Values())
	}
	values := projections.Values()
	values["title"] = "caller mutation"
	if source.Snapshot() != "restored" {
		t.Fatal("a consumer mutated the projection's state")
	}
}

func TestAssistantWindowPortPublishesInterruptedSettlementAtomically(t *testing.T) {
	window := sessionstate.NewWindow()
	defer window.Close()
	var assistant sessionstate.Assistant
	var owner sync.Mutex
	var snapshots []map[string]any
	window.Subscribe(func(snapshot map[string]any) {
		if !owner.TryLock() {
			t.Error("window callback ran under the session owner mutex")
			return
		}
		owner.Unlock()
		_ = window.Snapshot()
		snapshots = append(snapshots, snapshot)
	})
	owner.Lock()
	flush := window.DeferNotifications()
	window.ReplaceAssistant([]json.RawMessage{json.RawMessage(`{"event":{"type":"user/message","seq":0,"data":{}}}`)}, false, &assistant, nil)
	frames := []json.RawMessage{
		json.RawMessage(`{"type":"start","attemptId":"a","revision":1,"turn":1,"step":1,"startedAfterSeq":0}`),
		json.RawMessage(`{"type":"chunk","attemptId":"a","revision":2,"index":0,"time":10,"chunk":{"type":"text-delta","index":0,"text":"draft"}}`),
	}
	for _, frame := range frames {
		if window.ApplyAssistantFrame(&assistant, frame) {
			t.Error("a dense assistant frame requested baseline recovery")
		}
	}
	accepted, recover := window.AppendAssistantEvent(&assistant, json.RawMessage(`{"event":{"type":"assistant/message","seq":1,"surfaceOp":"append","data":{"turn":1,"step":1,"interrupted":true}}}`))
	if !accepted || recover || window.LastSeq() != 0 {
		t.Error("the durable result must wait for its matching assistant end frame")
	}
	if window.ApplyAssistantFrame(&assistant, json.RawMessage(`{"type":"end","attemptId":"a","revision":3,"index":1,"outcome":{"kind":"committed","eventType":"assistant/message","seq":1}}`)) {
		t.Error("a matching assistant settlement requested baseline recovery")
	}
	if len(snapshots) != 0 {
		t.Error("a deferred window callback escaped the owner transaction")
	}
	owner.Unlock()
	flush()
	if len(snapshots) != 3 || window.LastSeq() != 1 {
		t.Fatalf("unexpected visible window revisions: %d, %v", len(snapshots), window.Snapshot())
	}
	for _, snapshot := range snapshots {
		live, settled := false, false
		for _, value := range snapshot["entries"].([]any) {
			event := value.(map[string]any)["event"].(map[string]any)
			live = live || event["type"] == "assistant/live-chunk"
			settled = settled || event["type"] == "assistant/message"
		}
		if live && settled {
			t.Fatal("an interrupted final message and its retired draft were exposed together")
		}
	}
	before := window.Snapshot()["revision"]
	if !window.ApplyAssistantFrame(&assistant, json.RawMessage(`{"type":"start","attemptId":"b","revision":5,"turn":2,"step":1,"startedAfterSeq":1}`)) || window.Snapshot()["revision"] != before {
		t.Fatal("a dense stream gap must request recovery without publishing an invented row")
	}
}
