package app

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"dsh-mygo/internal/host/dsh"
)

func assistantWire(value any) json.RawMessage { raw, _ := json.Marshal(value); return raw }
func assistantStreamWireFrame(kind, id string, revision int64, fields map[string]any) json.RawMessage {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["type"] = kind
	fields["attemptId"] = id
	fields["revision"] = revision
	return assistantWire(map[string]any{"type": "assistant-stream", "frame": fields})
}
func assistantSnapshot(first, last int64, revision int64, attempt any) json.RawMessage {
	var frame map[string]any
	_ = json.Unmarshal(rootWireSnapshot(first, last, true), &frame)
	baseline := map[string]any{"revision": revision}
	if attempt != nil {
		baseline["activeAttempt"] = attempt
	}
	frame["assistantStream"] = baseline
	return assistantWire(frame)
}
func assistantRows(snapshot map[string]any, kind string) []map[string]any {
	var out []map[string]any
	entries, _ := snapshot["entries"].([]any)
	for _, row := range entries {
		event := row.(map[string]any)["event"].(map[string]any)
		if event["type"] == kind {
			out = append(out, event)
		}
	}
	return out
}
func assistantTexts(snapshot map[string]any) string {
	var out strings.Builder
	for _, event := range assistantRows(snapshot, "assistant/live-chunk") {
		data := event["data"].(map[string]any)
		chunk := data["chunk"].(map[string]any)
		if chunk["type"] == "text-delta" {
			text, _ := chunk["text"].(string)
			out.WriteString(text)
		}
	}
	return out.String()
}
func assistantEvent(seq int64, kind string, turn, step int64, extra map[string]any) json.RawMessage {
	data := map[string]any{"turn": turn, "step": step}
	for key, value := range extra {
		data[key] = value
	}
	event := map[string]any{"type": kind, "seq": seq, "time": 100, "data": data}
	if kind == "assistant/message" {
		event["surfaceOp"] = "append"
	}
	return assistantWire(map[string]any{"type": "event", "event": event})
}

func TestNativeAssistantBaselineDenseContinuationPrependAndSettlement(t *testing.T) {
	attempt := map[string]any{"attemptId": "attempt-a", "startedAfterSeq": 6, "turn": 2, "step": 3, "nextIndex": 5, "stream": []any{
		map[string]any{"type": "chunk", "time": 10, "chunk": map[string]any{"type": "block-start", "index": 0, "blockType": "text"}},
		map[string]any{"type": "text-chunks", "index": 0, "time0": 11, "dt": []int{-2}, "texts": []string{"first", "第二"}},
		map[string]any{"type": "reasoning-chunks", "index": 1, "time0": 12, "dt": []int{}, "texts": []string{"why"}},
		map[string]any{"type": "tool-call-chunks", "index": 2, "time0": 13, "dt": []int{}, "id": "call-a", "name": "read", "args": []string{"{}"}},
	}}
	conn := rootConnection(assistantSnapshot(5, 6, 6, attempt))
	conn.page = func(context.Context, dsh.SessionPageRequest) (dsh.SessionHistoryPage, error) {
		return dsh.SessionHistoryPage{Records: rootWireRecords(1, 4)}, nil
	}
	c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }})
	lease := rootRetain(t, c, "s1", "assistant-baseline", true, "conversation")
	rootReady(t, lease)
	scope := lease.(*nativeSessionLease).boundScope()
	snapshot := lease.Events().Snapshot()
	chunks := assistantRows(snapshot, "assistant/live-chunk")
	if len(chunks) != 5 || assistantTexts(snapshot) != "first第二" {
		t.Fatalf("baseline did not reconstruct compact stream: %v", snapshot)
	}
	times := []int64{}
	last := float64(6)
	for _, chunk := range chunks {
		seq, _ := chunk["seq"].(float64)
		if !(seq > last && seq < 7) {
			t.Fatalf("transient order=%v", snapshot)
		}
		last = seq
		times = append(times, nativeSessionNumber(chunk["time"]))
		data := chunk["data"].(map[string]any)
		if data["attemptId"] != "attempt-a" || nativeSessionNumber(data["turn"]) != 2 || nativeSessionNumber(data["step"]) != 3 {
			t.Fatal(data)
		}
	}
	if !reflect.DeepEqual(times, []int64{10, 11, 9, 12, 13}) {
		t.Fatalf("lost compact timestamps: %v", times)
	}
	tool := chunks[4]["data"].(map[string]any)["chunk"].(map[string]any)
	if tool["type"] != "tool-call-delta" || tool["id"] != "call-a" || tool["name"] != "read" || tool["argumentsDelta"] != "{}" {
		t.Fatal(tool)
	}
	rootCall(t, lease, "loadOlder")
	if scope.events.BaseSeq() != 1 || scope.events.LastSeq() != 6 || assistantTexts(lease.Events().Snapshot()) != "first第二" {
		t.Fatal("prepend disturbed active stream")
	}
	scope.applyFrame(assistantStreamWireFrame("chunk", "attempt-a", 7, map[string]any{"index": 5, "time": 14, "chunk": map[string]any{"type": "text-delta", "index": 0, "text": " tail"}}))
	settlement := assistantEvent(7, "assistant/message", 2, 3, map[string]any{"content": []any{map[string]any{"type": "text", "text": "first第二 tail"}}})
	before := lease.Events().Snapshot()["revision"]
	scope.applyFrame(settlement)
	if len(assistantRows(lease.Events().Snapshot(), "assistant/message")) != 0 || lease.Events().Snapshot()["revision"] != before {
		t.Fatal("durable was published before its named stream end")
	}
	scope.applyFrame(assistantStreamWireFrame("end", "attempt-a", 8, map[string]any{"index": 6, "outcome": map[string]any{"kind": "committed", "eventType": "assistant/message", "seq": 7}}))
	if len(assistantRows(lease.Events().Snapshot(), "assistant/message")) != 1 || assistantTexts(lease.Events().Snapshot()) != "first第二 tail" {
		t.Fatal("successful settlement did not retain live chunks through Step end")
	}
	scope.applyFrame(assistantEvent(8, "step/end", 99, 3, nil))
	if assistantTexts(lease.Events().Snapshot()) == "" {
		t.Fatal("unrelated Turn retired attempt")
	}
	scope.applyFrame(assistantEvent(9, "step/end", 2, 3, nil))
	if len(assistantRows(lease.Events().Snapshot(), "assistant/live-chunk")) != 0 {
		t.Fatal("owning Step did not retire chunks")
	}
	before = lease.Events().Snapshot()["revision"]
	scope.applyFrame(settlement)
	if lease.Events().Snapshot()["revision"] != before {
		t.Fatal("replayed durable settlement duplicated")
	}
}

func TestNativeAssistantInterruptedFailedAndAbandonedAttemptsRetireAtomically(t *testing.T) {
	for _, kind := range []string{"interrupted", "failed", "abandoned"} {
		t.Run(kind, func(t *testing.T) {
			conn := rootConnection(assistantSnapshot(0, 0, 0, nil))
			c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) { return conn, nil }})
			lease := rootRetain(t, c, "s1", kind, true)
			rootReady(t, lease)
			scope := lease.(*nativeSessionLease).boundScope()
			scope.applyFrame(assistantStreamWireFrame("start", "a", 1, map[string]any{"turn": 1, "step": 1, "startedAfterSeq": 0}))
			scope.applyFrame(assistantStreamWireFrame("chunk", "a", 2, map[string]any{"index": 0, "time": 1, "chunk": map[string]any{"type": "text-delta", "index": 0, "text": "partial"}}))
			var inconsistent atomic.Bool
			stop := scope.events.Subscribe(func(snapshot map[string]any) {
				if len(assistantRows(snapshot, "assistant/live-chunk")) > 0 && (len(assistantRows(snapshot, "assistant/message")) > 0 || len(assistantRows(snapshot, "assistant/attempt")) > 0) {
					inconsistent.Store(true)
				}
			})
			defer stop()
			outcome := map[string]any{"kind": "abandoned"}
			if kind != "abandoned" {
				eventType := "assistant/message"
				extra := map[string]any{"interrupted": true}
				if kind == "failed" {
					eventType = "assistant/attempt"
					extra = map[string]any{"error": "failed"}
				}
				scope.applyFrame(assistantEvent(1, eventType, 1, 1, extra))
				outcome = map[string]any{"kind": "committed", "eventType": eventType, "seq": 1}
			}
			scope.applyFrame(assistantStreamWireFrame("end", "a", 3, map[string]any{"index": 1, "outcome": outcome}))
			if inconsistent.Load() || len(assistantRows(scope.events.Snapshot(), "assistant/live-chunk")) != 0 {
				t.Fatalf("non-atomic %s settlement: %v", kind, scope.events.Snapshot())
			}
		})
	}
}

func TestNativeAssistantDenseGapReopensBaselineAndRejectsOldGeneration(t *testing.T) {
	for _, gap := range []string{"revision", "index"} {
		t.Run(gap, func(t *testing.T) {
			first := rootConnection(assistantSnapshot(0, 0, 0, nil))
			attempt := map[string]any{"attemptId": "a", "startedAfterSeq": 0, "turn": 1, "step": 1, "nextIndex": 1, "stream": []any{map[string]any{"type": "text-chunks", "index": 0, "time0": 1, "dt": []int{}, "texts": []string{"recovered"}}}}
			second := rootConnection(assistantSnapshot(0, 0, 8, attempt))
			var connections atomic.Int32
			c := rootCatalog(t, &rootSessionBackend{connect: func(context.Context, string) (nativeSessionConnection, error) {
				if connections.Add(1) == 1 {
					return first, nil
				}
				return second, nil
			}})
			lease := rootRetain(t, c, "s1", gap, true)
			rootReady(t, lease)
			scope := lease.(*nativeSessionLease).boundScope()
			scope.applyFrameFrom(first, assistantStreamWireFrame("start", "a", 1, map[string]any{"turn": 1, "step": 1, "startedAfterSeq": 0}))
			revision, index := int64(2), int64(3)
			if gap == "revision" {
				revision, index = 4, 0
			}
			scope.applyFrameFrom(first, assistantStreamWireFrame("chunk", "a", revision, map[string]any{"index": index, "time": 1, "chunk": map[string]any{"type": "text-delta", "index": 0, "text": "lost"}}))
			rootEventually(t, "fresh atomic assistant baseline", func() bool {
				return assistantTexts(scope.events.Snapshot()) == "recovered" && lease.Snapshot()["openState"] == "open"
			})
			before := scope.events.Snapshot()["revision"]
			scope.applyFrameFrom(first, assistantStreamWireFrame("chunk", "a", 9, map[string]any{"index": 1, "time": 2, "chunk": map[string]any{"type": "text-delta", "index": 0, "text": "STALE"}}))
			if scope.events.Snapshot()["revision"] != before {
				t.Fatal("old generation appended into recovered stream")
			}
			scope.applyFrameFrom(second, assistantStreamWireFrame("chunk", "a", 9, map[string]any{"index": 1, "time": 2, "chunk": map[string]any{"type": "text-delta", "index": 0, "text": " fresh"}}))
			if assistantTexts(scope.events.Snapshot()) != "recovered fresh" {
				t.Fatal("fresh generation could not continue baseline")
			}
			if connections.Load() != 2 {
				t.Fatal(fmt.Sprint("unexpected reconnect count ", connections.Load()))
			}
		})
	}
}
