package dsh

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The model boundary is the only double: this fixture requests the shipped
// spawn_teammate tool over Anthropic SSE. Team provisioning, durable state,
// child inbox and scheduler are all the installed SDK.
func TestInstalledSDKTeamAndSchedule(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	const parentPrompt, childPrompt = "native-team-fixture-spawn", "native-team-fixture-child"
	const followup, followupReply = "native-team-fixture-continue", "continuation reached the official child"
	const halt = "native-team-fixture-cancel"
	holding := make(chan struct{}, 1)
	interrupted := make(chan struct{}, 1)
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" || r.Method != "POST" {
			http.NotFound(w, r)
			return
		}
		var request struct {
			Model    string
			Messages []struct {
				Role    string
				Content json.RawMessage
			}
			Tools []struct{ Name string }
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Messages) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		last := string(request.Messages[len(request.Messages)-1].Content)
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, data map[string]any) {
			if data == nil {
				data = map[string]any{}
			}
			data["type"] = kind
			payload, _ := json.Marshal(data)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, payload)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{
			"id": "msg_mygo_fixture", "type": "message", "role": "assistant", "model": request.Model, "content": []any{}, "stop_reason": nil, "stop_sequence": nil,
			"usage": map[string]int{"input_tokens": 25, "output_tokens": 0},
		}})
		stop := "end_turn"
		tool := false
		for _, candidate := range request.Tools {
			tool = tool || candidate.Name == "spawn_teammate"
		}
		if strings.Contains(last, parentPrompt) && !strings.Contains(last, "Generate the session title") && !strings.Contains(last, "tool_result") {
			if !tool {
				t.Error("team composition did not advertise the official spawn_teammate tool")
			} else {
				stop = "tool_use"
				emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "tool_use", "id": "toolu_native_teammate", "name": "spawn_teammate", "input": map[string]any{}}})
				args, _ := json.Marshal(map[string]string{"name": "native-proof", "description": "Local integration proof", "prompt": childPrompt, "context": "fresh"})
				emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "input_json_delta", "partial_json": string(args)}})
			}
		}
		if stop != "tool_use" {
			text := "Local SDK fixture reply"
			if strings.Contains(last, followup) {
				text = followupReply
			}
			emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
			emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": text}})
			if strings.Contains(last, halt) {
				select {
				case holding <- struct{}{}:
				default:
				}
				select {
				case <-r.Context().Done():
					select {
					case interrupted <- struct{}{}:
					default:
					}
				case <-time.After(15 * time.Second):
					t.Error("child model connection was not interrupted")
				}
				return
			}
		}
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": stop, "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 12}})
		emit("message_stop", nil)
	}))
	defer model.Close()
	// Use only a non-secret test key and pin the deepseek-official adapter to
	// localhost. Account credentials and other APIs are not involved.
	t.Setenv("DEEPSEEK_API_KEY", "local-team-fixture-not-a-secret")
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	cfg.StateDir, cfg.Administration, cfg.PermissionMode = t.TempDir(), false, "read-only"
	cfg.InheritProviderCredentials = true
	project := sdkTestClient(t, ctx, cfg)
	create := func() Session {
		t.Helper()
		session, err := project.Create(ctx, cfg.WorkingDirectory)
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	lead := create()
	other := create()
	if got := sdkCall[string](t, ctx, project, "agentPresets", "select", other.ID, "minimal"); got != "minimal" {
		t.Fatalf("preset selection did not return selected preset: %v", got)
	}
	if got := sdkCall[map[string]any](t, ctx, project, "permissionPresets", "select", lead.ID, "workspace-write"); got["currentValue"] != "workspace-write" {
		t.Fatalf("permission selection = %v", got)
	}
	selection := sdkCall[map[string]any](t, ctx, project, "session", "selectModel", map[string]any{"sessionId": lead.ID, "provider": "deepseek-official", "model": "deepseek-flash"})
	if selection["selected"] == nil {
		t.Fatal("SDK did not select the requested session model")
	}
	if err := project.Send(ctx, lead.ID, parentPrompt); err != nil {
		t.Fatal(err)
	}
	childID := ""
	deadline := time.NewTimer(25 * time.Second)
	defer deadline.Stop()
	for childID == "" {
		select {
		case event, open := <-project.Events():
			if !open || event.Type == "error" && event.SessionID == lead.ID {
				t.Fatalf("SDK Team event stream: %v", event.Error)
			}
			if event.SessionID != lead.ID || event.Type != "projection" {
				continue
			}
			var delta struct {
				Key   string
				Value struct {
					Members []struct{ ID, Role, Name, Phase, Error string }
				}
			}
			if json.Unmarshal(event.Raw, &delta) == nil && delta.Key == "agentTeam" {
				for _, member := range delta.Value.Members {
					if member.Role == "teammate" && member.Name == "native-proof" {
						if member.Phase == "failed" {
							t.Fatalf("SDK teammate provisioning failed: %s", member.Error)
						}
						if member.Phase == "active" {
							childID = member.ID
						}
					}
				}
			}
		case <-deadline.C:
			t.Fatal("official Team projection never published the spawned child")
		}
	}
	if _, err := project.OpenSubagent(ctx, other.ID, childID, cfg.WorkingDirectory); err == nil {
		t.Fatal("unrelated parent was allowed to open a Team child")
	}
	if _, err := project.Open(ctx, cfg.WorkingDirectory, childID); err == nil {
		t.Fatal("generic session open bypassed parent ownership")
	}
	child, err := project.OpenSubagent(ctx, lead.ID, childID, cfg.WorkingDirectory)
	if err != nil || child.ID != childID {
		t.Fatalf("open continuable child: %v", err)
	}
	if err := project.Send(ctx, childID, followup); err != nil {
		t.Fatalf("continue official child: %v", err)
	}
	sdkWait(t, func() bool {
		var transcript Session
		if err := project.call(ctx, command{Op: "history", SessionID: childID}, &transcript); err != nil {
			t.Fatal(err)
		}
		for _, message := range transcript.Messages {
			if message.Role == "assistant" && strings.Contains(message.Text, followupReply) {
				return true
			}
		}
		return false
	}, "assistant reply in the child's journal")
	if err := project.Send(ctx, childID, halt); err != nil {
		t.Fatal(err)
	}
	select {
	case <-holding:
	case <-time.After(10 * time.Second):
		t.Fatal("child continuation did not start")
	}
	if err := project.Cancel(ctx, childID); err != nil {
		t.Fatal(err)
	}
	select {
	case <-interrupted:
	case <-time.After(10 * time.Second):
		t.Fatal("official child interrupt did not close the model stream")
	}

	checkInstalledSchedule(t, project, lead.ID)
}

func checkInstalledSchedule(t *testing.T, c *Client, sessionID string) {
	t.Helper()
	ctx := t.Context()
	record := sdkCall[map[string]any](t, ctx, c, "schedule", "create", sessionID, map[string]any{"title": "Recurring", "prompt": "Local reminder", "every_seconds": 3600})
	id := record["id"]
	if id == nil {
		t.Fatal("no id on persisted schedule")
	}
	listed := sdkCall[[]map[string]any](t, ctx, c, "schedule", "list", map[string]any{"sessionId": sessionID})
	if len(listed) != 1 || listed[0]["id"] != id {
		t.Fatal("official schedule is not bound to its original session")
	}
	request := map[string]any{"sessionId": sessionID, "id": id, "expected": record, "title": "Updated recurring"}
	if got := sdkCall[map[string]any](t, ctx, c, "schedule", "update", request); got["updated"] != true {
		t.Fatalf("compare and update unsuccessful: %v", got)
	}
	if got := sdkCall[map[string]any](t, ctx, c, "schedule", "update", request); got["code"] != "schedule_conflict" {
		t.Fatalf("stale edit was not rejected: %v", got)
	}
	sdkCall[any](t, ctx, c, "schedule", "delete", map[string]any{"sessionId": sessionID, "id": id})
	ones := sdkCall[map[string]any](t, ctx, c, "schedule", "create", sessionID, map[string]any{"title": "Due soon", "prompt": "Local delivery proof", "after_seconds": 1})
	sdkWait(t, func() bool {
		rows := sdkCall[[]map[string]any](t, ctx, c, "schedule", "catalog")
		return len(rows) == 1 && rows[0]["id"] == ones["id"] && rows[0]["sessionId"] == sessionID && rows[0]["status"] == "inactive" && rows[0]["lastDelivery"] != nil
	}, "one-shot due delivery and natural inactive status")
	history := sdkCall[struct{ Records []json.RawMessage }](t, ctx, c, "schedule", "history", map[string]any{"sessionId": sessionID, "id": ones["id"], "limit": 10})
	if len(history.Records) != 1 {
		t.Fatalf("one-shot delivery history count = %d", len(history.Records))
	}
	_, err := c.Call(ctx, "schedule", "runNow", ones["id"])
	sdkRequestError(t, err, "native/method-not-allowed")
}
