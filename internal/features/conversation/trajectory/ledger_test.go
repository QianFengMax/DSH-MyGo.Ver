package trajectory_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"dsh-mygo/internal/features/conversation/trajectory"
)

func durable(t *testing.T, seq int64, kind string, data any, surface ...any) json.RawMessage {
	t.Helper()
	var op any = "append"
	if len(surface) > 0 {
		op = surface[0]
	}
	raw, err := json.Marshal(map[string]any{"seq": seq, "time": int64(1700000000000) + seq*1000, "type": kind, "data": data, "surfaceOp": op})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func message(text string) map[string]any {
	return map[string]any{"message": map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}}}
}

func load(t *testing.T, records ...json.RawMessage) *trajectory.Ledger {
	t.Helper()
	ledger := &trajectory.Ledger{}
	for _, raw := range records {
		ledger.Apply("session", raw)
	}
	return ledger
}

func TestLedgerSnapshotCompletionRejectsTransientAndControlOverwrites(t *testing.T) {
	var ledger trajectory.Ledger
	if ledger.Apply("session", nil) || ledger.Generation() != 0 {
		t.Fatal("an empty payload initialized a new session")
	}
	record := durable(t, 3, "request/header", map[string]any{"header": map[string]any{"config": map[string]any{"model": "original"}}})
	snapshot, err := json.Marshal(map[string]any{"type": "snapshot", "hasMore": false, "records": []any{map[string]any{"type": "event", "event": record}}})
	if err != nil {
		t.Fatal(err)
	}
	if !ledger.Apply("session", snapshot) || ledger.Generation() != 1 {
		t.Fatal("first snapshot did not establish one session generation")
	}
	if value, known := ledger.HasMore(); !known || value {
		t.Fatal("snapshot completion hint was lost")
	}
	transient, _ := json.Marshal(map[string]any{"type": "transient", "hasMore": true, "event": durable(t, 3, "assistant/message", message("transient"))})
	for _, raw := range []json.RawMessage{
		transient,
		durable(t, 3, "assistant/live-chunk", message("live")),
		durable(t, 3, "chunkrow/update", message("stream")),
		durable(t, 3, "snapshot", message("control")),
		json.RawMessage(`{"type":"request/header","data":{}}`),
		json.RawMessage("invalid"),
	} {
		if ledger.Apply("session", raw) {
			t.Fatal("same-session input reset the page generation")
		}
	}
	events := ledger.Events()
	if len(events) != 1 || events[0].Seq != 3 || events[0].Type != "request/header" {
		t.Fatalf("non-durable input replaced a durable envelope: %+v", events)
	}
	if value, known := ledger.HasMore(); !known || value || ledger.Generation() != 1 {
		t.Fatal("transient input changed accepted completion or generation")
	}
	old := ledger.Generation()
	ledger.Reset("session")
	if _, known := ledger.HasMore(); known || len(ledger.Events()) != 0 || ledger.Generation() <= old {
		t.Fatal("same-session reset retained durable state or history completion")
	}
	ledger.SetHasMore(true)
	if !ledger.Apply("next", json.RawMessage("invalid")) || len(ledger.Events()) != 0 {
		t.Fatal("a new session did not invalidate the previous generation")
	}
	if _, known := ledger.HasMore(); known {
		t.Fatal("new session inherited the previous history hint")
	}
}

func TestLedgerOrdersDeduplicatesAndInfersTurnStepBoundaries(t *testing.T) {
	records := []json.RawMessage{
		durable(t, 0, "system/message", message("prefix")),
		durable(t, 1, "turn/start", map[string]any{"turn": 7}),
		durable(t, 2, "step/start", map[string]any{}),
		durable(t, 3, "compaction/start", map[string]any{"turn": nil, "compactionId": "c"}),
		durable(t, 4, "assistant/message", message("continues the assistant step")),
		durable(t, 5, "step/start", map[string]any{"step": 3}),
		durable(t, 6, "turn/end", map[string]any{}),
		durable(t, 7, "request/header", map[string]any{}),
		durable(t, 8, "turn/start", map[string]any{}),
	}
	var ledger trajectory.Ledger
	for i := len(records) - 1; i >= 0; i-- {
		ledger.Apply("session", records[i])
	}
	ledger.Apply("session", durable(t, 4, "assistant/message", message("overlapping page wins")))
	events := ledger.Events()
	if len(events) != len(records) {
		t.Fatalf("overlapping history duplicated a seq: %d", len(events))
	}
	want := [][2]int{{-1, 0}, {7, 0}, {7, 1}, {-1, 0}, {7, 1}, {7, 3}, {7, 3}, {-1, 0}, {-1, 0}}
	for i, event := range events {
		if event.Seq != int64(i) || event.Turn != want[i][0] || event.Step != want[i][1] {
			t.Fatalf("seq %d inferred turn/step %d/%d, want %v", event.Seq, event.Turn, event.Step, want[i])
		}
	}
	if trajectory.MessageText(events[4].Data) != "overlapping page wins" {
		t.Fatal("same-sequence update was not retained")
	}
}

func TestLedgerOwnsInputAndDetachedSnapshotBytes(t *testing.T) {
	raw := durable(t, 0, "system/message", message("original"))
	ledger := load(t, raw)
	want := ledger.Events()
	raw[0] = '!'
	view := ledger.Events()
	view[0].Raw[0], view[0].Data[0], view[0].SurfaceOp[0] = '!', '!', '!'
	view[0].Turn, view[0].Type = 99, "changed/type"
	if got := ledger.Events(); !reflect.DeepEqual(got, want) {
		t.Fatal("caller bytes or a returned snapshot changed the owned durable log")
	}
	ledger.Apply("session", json.RawMessage(`{"seq":1,"type":"request/header","data":{},"Turn":99,"Step":99,"Raw":"forged"}`))
	if event := ledger.Events()[1]; event.Turn != -1 || event.Step != 0 || !json.Valid(event.Raw) {
		t.Fatalf("payload overwrote inferred/raw snapshot metadata: %+v", event)
	}
}

func TestPageProgressRequiresAnEarlierNumericSequence(t *testing.T) {
	boundary := durable(t, 5, "request/header", map[string]any{})
	invalid := []json.RawMessage{json.RawMessage("bad"), json.RawMessage(`{"seq":"4"}`), json.RawMessage(`{"type":"event"}`), boundary}
	if trajectory.PagePrecedes(invalid, 5) || trajectory.PagePrecedes(nil, 5) {
		t.Fatal("an invalid or overlapping page was accepted as backwards progress")
	}
	if !trajectory.PagePrecedes(append(invalid, durable(t, 4, "system/message", message("older"))), 5) {
		t.Fatal("an older durable prefix was not recognized")
	}
	for _, kind := range []string{"turn/start", "turn/end", "step/end", "assistant/chunk", "assistant/live-chunk", "assistant/usage", "assistant/attempt"} {
		if trajectory.Auxiliary(kind) {
			t.Errorf("%q unexpectedly owns a separate auxiliary row", kind)
		}
	}
	for _, kind := range []string{"request/header", "system/message", "tool/call", "compaction/summary"} {
		if !trajectory.Auxiliary(kind) {
			t.Errorf("%q lost its separate durable row", kind)
		}
	}
}
