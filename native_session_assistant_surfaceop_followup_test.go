package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
)

func TestNativeAssistantSurfaceReplacementSurvivesSnapshotAndLiveWindow(t *testing.T) {
	// SurfaceOp's declared replacement carries op. The consumer's endpoint-only
	// representation is opaque to the journal and must also survive unchanged.
	for _, op := range []map[string]any{{"op": "replace", "startSeq": 0, "endSeq": 0}, {"startSeq": 0, "endSeq": 0}} {
		for _, kind := range []string{"system/message", "user/message", "assistant/message"} {
			t.Run(fmt.Sprintf("%s/op=%v", kind, op["op"]), func(t *testing.T) {
				encode := func(value any) json.RawMessage {
					raw, err := json.Marshal(value)
					if err != nil {
						t.Fatal(err)
					}
					return raw
				}
				first := encode(map[string]any{"type": "event", "event": map[string]any{"seq": 0, "time": 1700000012000, "type": "user/message", "surfaceOp": "append", "data": map[string]any{"turn": 1, "step": 1, "role": "user", "content": []any{map[string]any{"type": "text", "text": "Original context"}}}}})
				transient := encode(map[string]any{"type": "transient", "event": map[string]any{"seq": 0.5, "time": 1700000012500, "type": "assistant/live-chunk", "data": map[string]any{"attemptId": "active", "turn": 1, "step": 1, "chunk": map[string]any{"type": "text-delta", "index": 0, "text": "live prefix"}}}})
				replacement := encode(map[string]any{"type": "event", "event": map[string]any{"seq": 1, "time": 1700000013000, "type": kind, "surfaceOp": op, "sourceEventSeqs": []int{0}, "data": map[string]any{"id": "replace", "turn": 1, "step": 1, "role": "user", "content": []any{map[string]any{"type": "text", "text": "Replacement context"}}, "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "text", "text": "Replacement context"}}}}}})
				verify := func(window *nativeSessionEvents) {
					t.Helper()
					if err := window.Err(); err != nil {
						t.Fatal(err)
					}
					entries := window.Snapshot()["entries"].([]any)
					if len(entries) != 3 || window.LastSeq() != 1 {
						t.Fatalf("replacement lost journal rows or retired active stream: %v", window.Snapshot())
					}
					visible := false
					for _, value := range entries {
						row := value.(map[string]any)
						event := row["event"].(map[string]any)
						if event["type"] == kind && event["seq"] == int64(1) {
							visible = true
							actual, _ := json.Marshal(event["surfaceOp"])
							expected, _ := json.Marshal(op)
							if !bytes.Equal(actual, expected) {
								t.Fatalf("surface replacement endpoints changed: %s != %s", actual, expected)
							}
							sources, _ := json.Marshal(event["sourceEventSeqs"])
							if string(sources) != "[0]" {
								t.Fatalf("source links changed: %s", sources)
							}
							data := event["data"].(map[string]any)
							if data["id"] != "replace" {
								t.Fatalf("replacement payload lost: %v", event)
							}
						}
					}
					if !visible {
						t.Fatalf("replacement is absent from visible journal: %v", window.Snapshot())
					}
				}
				snapshot := newNativeSessionEvents()
				snapshot.Replace([]json.RawMessage{first, transient, replacement}, false)
				verify(snapshot)
				live := newNativeSessionEvents()
				live.Replace([]json.RawMessage{first}, false)
				live.Append(transient)
				live.Append(replacement)
				verify(live)
			})
		}
	}
}
