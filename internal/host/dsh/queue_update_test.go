package dsh

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestInstalledSDKQueueUpdate proves the queue dock's data path against the
// real installed Host: a queued prompt appears in the inbox projection, and
// session/updateQueue removes it. The model transport is the only double; it
// holds the first turn open so the queued message stays pending.
func TestInstalledSDKQueueUpdate(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	const first, queued = "native-queue-first", "native-queue-visible"
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		var payload struct {
			Model    string
			Messages []struct {
				Content json.RawMessage
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.Messages) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		last := string(payload.Messages[len(payload.Messages)-1].Content)
		isFirst := strings.Contains(last, first)
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			raw, _ := json.Marshal(fields)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{
			"id": "msg_queue_fixture", "type": "message", "role": "assistant", "model": payload.Model,
			"content": []any{}, "stop_reason": nil, "usage": map[string]int{"input_tokens": 20, "output_tokens": 0},
		}})
		emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
		if isFirst {
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": "reply"}})
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 4}})
		emit("message_stop", map[string]any{})
	}))
	defer model.Close()
	defer unblock()
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	t.Setenv("DEEPSEEK_API_KEY", "local-queue-fixture-not-a-real-key")
	cfg.ManagementStateDir, cfg.Administration, cfg.InheritProviderCredentials = "", false, true
	client := sdkTestClient(t, ctx, cfg)
	session, err := client.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	sdkCall[json.RawMessage](t, ctx, client, "session", "selectModel", map[string]string{
		"sessionId": session.ID, "provider": "deepseek-official", "model": "deepseek-flash",
	})
	if err := client.Send(ctx, session.ID, first); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("the first turn never started")
	}
	if err := client.SendWithMode(ctx, session.ID, queued, "queue"); err != nil {
		t.Fatal(err)
	}

	// The inbox projection carries the pending row and its durable id.
	waitInbox := func(want bool) string {
		t.Helper()
		deadline := time.NewTimer(15 * time.Second)
		defer deadline.Stop()
		for {
			select {
			case event := <-client.Events():
				if event.SessionID != session.ID || event.Type != "projection" {
					continue
				}
				var frame struct {
					Key   string `json:"key"`
					Value struct {
						NextTurn []struct {
							ID      string `json:"id"`
							Content []struct {
								Text string `json:"text"`
							} `json:"content"`
						} `json:"next-turn"`
					} `json:"value"`
				}
				if json.Unmarshal(event.Raw, &frame) != nil || frame.Key != "inbox" {
					continue
				}
				for _, row := range frame.Value.NextTurn {
					text := ""
					for _, block := range row.Content {
						text += block.Text
					}
					if strings.Contains(text, queued) {
						if want {
							return row.ID
						}
						continue
					}
				}
				if !want {
					return ""
				}
			case <-deadline.C:
				t.Fatalf("inbox projection did not show queued row present=%v", want)
			}
		}
	}
	id := waitInbox(true)
	if id == "" {
		t.Fatal("queued row has no durable id")
	}
	if err := client.UpdateQueue(ctx, session.ID, id, map[string]any{"kind": "remove"}); err != nil {
		t.Fatalf("session/updateQueue remove: %v", err)
	}
	waitInbox(false)

	// The trajectory's backwards pager reads the same durable log through the
	// follow cursor the bridge recorded when the session opened.
	page, err := client.PageHistory(ctx, session.ID, 0, 50)
	if err != nil {
		t.Fatalf("session/page: %v", err)
	}
	if len(page.Events) == 0 {
		t.Fatal("session/page returned no durable events")
	}
	unblock()
}
