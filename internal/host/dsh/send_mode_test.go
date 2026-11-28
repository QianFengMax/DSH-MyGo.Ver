package dsh

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSendWithModeRejectsUnknownDelivery(t *testing.T) {
	var client *Client
	for _, mode := range []string{"", "interrupt", "QUEUE", " steer"} {
		sdkRequestError(t, client.SendWithMode(context.Background(), "session", "prompt", mode), "native/bad-request")
	}
}

// Only the model transport is a local double. The installed SDK owns the live
// inbox: steering must run at the next step of the current turn, while queue
// input waits for a new turn.
func TestInstalledSDKSendWithModeWhileRunning(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	const first, queued, steered = "native-mode-start", "native-mode-queued", "native-mode-steered"
	started := make(chan string, 8)
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		var payload struct {
			Model    string
			Messages []struct {
				Role    string
				Content json.RawMessage
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.Messages) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		last := string(payload.Messages[len(payload.Messages)-1].Content)
		label := "title"
		if !strings.Contains(last, "Generate the session title") {
			switch {
			case strings.Contains(last, queued):
				label = queued
			case strings.Contains(last, steered):
				label = steered
			case strings.Contains(last, first):
				label = first
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			raw, _ := json.Marshal(fields)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{"id": "msg_native_send_mode", "type": "message", "role": "assistant", "model": payload.Model, "content": []any{}, "stop_reason": nil, "usage": map[string]int{"input_tokens": 20, "output_tokens": 0}}})
		emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
		if label != "title" {
			started <- label
		}
		if label == first {
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": "reply: " + label}})
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 8}})
		emit("message_stop", map[string]any{})
	}))
	defer model.Close()
	defer unblock()
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	t.Setenv("DEEPSEEK_API_KEY", "local-send-mode-fixture-not-a-real-key")
	cfg.ManagementStateDir, cfg.Administration, cfg.InheritProviderCredentials = "", false, true
	client := sdkTestClient(t, ctx, cfg)
	defer client.Close()
	session, err := client.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	sdkCall[json.RawMessage](t, ctx, client, "session", "selectModel", map[string]string{"sessionId": session.ID, "provider": "deepseek-official", "model": "deepseek-flash"})
	if err := client.Send(ctx, session.ID, first); err != nil {
		t.Fatal(err)
	}
	next := func(want string) {
		t.Helper()
		select {
		case got := <-started:
			if got != want {
				t.Fatalf("next model step = %q; want %q", got, want)
			}
		case <-time.After(8 * time.Second):
			t.Fatalf("no model step for %s", want)
		}
	}
	next(first)
	for _, delivery := range []struct{ prompt, mode string }{{queued, "queue"}, {steered, "steer"}} {
		admission, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := client.SendWithMode(admission, session.ID, delivery.prompt, delivery.mode)
		cancel()
		if err != nil {
			t.Fatalf("busy %s admission: %v", delivery.mode, err)
		}
	}
	unblock()
	next(steered)
	next(queued)

	turn := 0
	observed := map[string]int{}
	timer := time.NewTimer(8 * time.Second)
	defer timer.Stop()
	for len(observed) < 3 {
		select {
		case event := <-client.Events():
			if event.SessionID != session.ID {
				continue
			}
			if event.Type == "turn/start" {
				turn++
			}
			if event.Type == "user/message" {
				for _, prompt := range []string{first, queued, steered} {
					if strings.Contains(event.Text, prompt) {
						observed[prompt] = turn
					}
				}
			}
		case <-timer.C:
			t.Fatalf("missing durable input boundaries: %v", observed)
		}
	}
	if observed[first] != 1 || observed[steered] != 1 || observed[queued] != 2 {
		t.Fatalf("official queue/steer turn boundaries = %v", observed)
	}
}
