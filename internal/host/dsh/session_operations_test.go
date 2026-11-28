package dsh

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The installed Host, journals, projections and attachment store are real; only
// the external model transport is local and deterministic.
func TestInstalledSDKSessionOperationsConnectionHistory(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	cfg.Administration = false
	cfg.StateDir = t.TempDir()
	cfg.InheritProviderCredentials = true
	started := make(chan struct{}, 1)
	cancelled := make(chan struct{}, 1)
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
			Stream   bool
			Messages []struct{ Content json.RawMessage }
		}
		if json.NewDecoder(r.Body).Decode(&payload) != nil {
			w.WriteHeader(400)
			return
		}
		if !payload.Stream {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"id":"msg_session_ops","type":"message","role":"assistant","model":%q,"content":[{"type":"text","text":"fixture answer"}],"stop_reason":"end_turn","usage":{"input_tokens":4,"output_tokens":1}}`, payload.Model)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			raw, _ := json.Marshal(fields)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{"id": "msg_session_ops", "type": "message", "role": "assistant", "model": payload.Model, "content": []any{}, "stop_reason": nil, "usage": map[string]int{"input_tokens": 4, "output_tokens": 0}}})
		emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
		if len(payload.Messages) > 0 && strings.Contains(string(payload.Messages[len(payload.Messages)-1].Content), "session-hold-fixture") {
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-r.Context().Done():
				select {
				case cancelled <- struct{}{}:
				default:
				}
				return
			case <-release:
			}
		}
		emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": "fixture answer"}})
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 1}})
		emit("message_stop", map[string]any{})
	}))
	defer model.Close()
	defer unblock()
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	t.Setenv("DEEPSEEK_API_KEY", "local-session-operations-fixture")
	client := sdkTestClient(t, ctx, cfg)
	foreground, err := client.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	session, err := client.CreateDetached(ctx, cfg.WorkingDirectory, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = client.Open(ctx, cfg.WorkingDirectory, foreground.ID); err != nil {
		t.Fatal(err)
	}
	sdkCall[json.RawMessage](t, ctx, client, "session", "selectModel", map[string]string{"sessionId": session.ID, "provider": "deepseek-official", "model": "deepseek-flash"})
	conn, err := client.RetainSessionWith(ctx, session.ID, SessionConnectionOptions{MaxMessages: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var opening map[string]json.RawMessage
	if err = json.Unmarshal(conn.CurrentSnapshot(), &opening); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"header", "cursor", "records", "hasMore", "projections", "assistantStream"} {
		if _, ok := opening[key]; !ok {
			t.Fatalf("opening snapshot missing %s: %s", key, conn.CurrentSnapshot())
		}
	}
	call := func(method string, args ...any) any {
		t.Helper()
		v, e := client.SessionCall(ctx, session.ID, method, args)
		if e != nil {
			t.Fatalf("SessionCall %s: %v", method, e)
		}
		return v
	}
	_, err = client.SessionCall(ctx, session.ID, "beginSubmission", []any{map[string]any{"text": "echo"}})
	sdkRequestError(t, err, "native/client-local-operation")
	renamed := call("rename", "  independent SDK title  ").(map[string]any)
	if renamed["title"] != "independent SDK title" {
		t.Fatalf("rename did not normalize: %v", renamed)
	}
	waitEvent := func(want string) Event {
		t.Helper()
		timer := time.NewTimer(20 * time.Second)
		defer timer.Stop()
		for {
			select {
			case e, ok := <-conn.Events():
				if !ok {
					t.Fatal("session stream closed")
				}
				if e.Type == "error" {
					t.Fatalf("session stream error: %+v", e.Error)
				}
				if e.Type == want {
					return e
				}
			case <-timer.C:
				t.Fatalf("missing connection event %s", want)
			}
		}
	}
	for turn := 0; turn < 4; turn++ {
		call("prompt", []any{map[string]any{"type": "text", "text": fmt.Sprintf("session-page-fixture-%d", turn)}}, "queue", fmt.Sprintf("session-ops-request-%d", turn))
		waitEvent("turn/end")
	}
	second, err := client.RetainSessionWith(ctx, session.ID, SessionConnectionOptions{MaxMessages: 1})
	if err != nil {
		t.Fatal(err)
	}
	var tail struct {
		Cursor  int64
		Records []json.RawMessage
		HasMore bool
	}
	if err = json.Unmarshal(second.CurrentSnapshot(), &tail); err != nil {
		t.Fatal(err)
	}
	if !tail.HasMore {
		t.Fatalf("one-message tail did not preserve older history: %s", second.CurrentSnapshot())
	}
	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}
	// Closing the old generation must not detach the newer owner's follower.
	_, err = client.SessionCall(ctx, session.ID, "rename", []any{"after old owner release"})
	if err != nil {
		t.Fatal(err)
	}
	ownerTimer := time.NewTimer(10 * time.Second)
	observedRename := false
	for !observedRename {
		select {
		case e := <-second.Events():
			if e.Type == "error" {
				t.Fatal(e.Error)
			}
			observedRename = strings.Contains(string(e.Raw), "after old owner release")
		case <-ownerTimer.C:
			t.Fatal("new owner stopped after old Close")
		}
	}
	ownerTimer.Stop()
	conn = second
	defer conn.Close()
	if err = conn.SetConnected(ctx, false); err != nil {
		t.Fatal(err)
	}
	// The read stays pinned to the owner's cut and works with no follower.
	through := tail.Cursor
	before := int64(0)
	if len(tail.Records) > 0 {
		before = sessionRecordSeq(t, tail.Records[0])
	}
	all := append([]json.RawMessage(nil), tail.Records...)
	hasMore := tail.HasMore
	pages := 0
	for hasMore {
		page, err := conn.Page(ctx, SessionPageRequest{ThroughSeq: &through, BeforeSeq: &before, MaxMessages: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Records) == 0 {
			t.Fatal("history page made no progress")
		}
		next := sessionRecordSeq(t, page.Records[0])
		if next >= before {
			t.Fatalf("older page did not move backwards: %d >= %d", next, before)
		}
		all = append(page.Records, all...)
		before = next
		hasMore = page.HasMore
		pages++
		if pages > 30 {
			t.Fatal("history did not exhaust")
		}
	}
	joined := string(mustJSON(t, all))
	for turn := 0; turn < 4; turn++ {
		if !strings.Contains(joined, fmt.Sprintf("session-ops-request-%d", turn)) {
			t.Fatalf("paged history lost prompt rpcId %d", turn)
		}
		if !strings.Contains(joined, fmt.Sprintf("session-page-fixture-%d", turn)) {
			t.Fatalf("paged history lost prompt %d", turn)
		}
	}
	last := int64(-1)
	for _, record := range all {
		seq := sessionRecordSeq(t, record)
		if seq <= last {
			t.Fatalf("nonmonotonic/duplicate history %d after %d", seq, last)
		}
		last = seq
	}
	disconnected := false
	offline, err := client.RetainSessionWith(ctx, session.ID, SessionConnectionOptions{Connect: &disconnected, MaxMessages: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = offline.Page(ctx, SessionPageRequest{MaxMessages: 1}); err != nil {
		t.Fatalf("connect=false initial owner cannot page: %v", err)
	}
	if err = offline.Close(); err != nil {
		t.Fatal(err)
	}
	if err = conn.SetConnected(ctx, true); err != nil {
		t.Fatal(err)
	}
	if e := waitEvent("snapshot"); len(e.Raw) == 0 {
		t.Fatal("reconnect lost full snapshot")
	}
	command := call("command", "/missing-session-fixture-command").(map[string]any)
	if command["matched"] != false {
		t.Fatalf("unknown command matched: %v", command)
	}
	knownCommand := call("command", "/permission").(map[string]any)
	if knownCommand["matched"] != true {
		t.Fatalf("installed permission command not matched: %v", knownCommand)
	}
	completion := waitEvent("command/done")
	var completed struct {
		Data struct {
			CommandID string `json:"commandId"`
			Kind      string `json:"kind"`
		}
	}
	if err = json.Unmarshal(completion.Raw, &completed); err != nil || completed.Data.CommandID == "" || (completed.Data.Kind != "success" && completed.Data.Kind != "error") {
		t.Fatalf("command omitted its durable completion: %s (%v)", completion.Raw, err)
	}
	// Real attachment storage verifies bytes, dimensions and metadata.
	var pngBytes bytes.Buffer
	picture := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	picture.Set(0, 0, color.NRGBA{R: 255, A: 255})
	if err = png.Encode(&pngBytes, picture); err != nil {
		t.Fatal(err)
	}
	encodedPNG := base64.StdEncoding.EncodeToString(pngBytes.Bytes())
	uploaded := sdkCall[map[string]any](t, ctx, client, "fileUploads", "uploadImage", session.ID, encodedPNG, "image/png", "tiny.png")
	t.Logf("image upload fields: %s", mustJSON(t, uploaded))
	image := uploaded["attachment"]
	if image == nil {
		image = uploaded["image"]
	}
	if image == nil {
		t.Fatalf("image upload omitted attachment: %v", uploaded)
	}
	call("prompt", []any{map[string]any{"type": "text", "text": "session image fixture"}, map[string]any{"type": "image", "mediaType": "image/png", "data": encodedPNG, "name": "tiny.png"}}, "queue", "session-ops-image-request")
	waitEvent("turn/end")
	stored := call("readAttachment", image).(map[string]any)
	bytes, err := base64.StdEncoding.DecodeString(stored["data"].(string))
	if err != nil || base64.StdEncoding.EncodeToString(bytes) != encodedPNG {
		t.Fatalf("readAttachment invalid bytes: %v", err)
	}
	call("prompt", []any{map[string]any{"type": "text", "text": "session-hold-fixture"}}, "queue", "session-ops-held-request")
	select {
	case <-started:
	case <-time.After(15 * time.Second):
		t.Fatal("held model never started")
	}
	call("prompt", []any{map[string]any{"type": "text", "text": "session-queue-fixture"}}, "queue", "session-ops-queued-request")
	// A fresh snapshot captures the real inbox projection, independent of UI events.
	queued, err := client.RetainSession(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	var queueSnapshot struct {
		Projections struct{ Values map[string]json.RawMessage }
	}
	json.Unmarshal(queued.CurrentSnapshot(), &queueSnapshot)
	queued.Close()
	var inbox struct {
		NextTurn []struct {
			ID string `json:"id"`
		} `json:"next-turn"`
	}
	json.Unmarshal(queueSnapshot.Projections.Values["inbox"], &inbox)
	if len(inbox.NextTurn) != 1 {
		t.Fatalf("expected pending inbox row: %s", queueSnapshot.Projections.Values["inbox"])
	}
	call("updateQueue", inbox.NextTurn[0].ID, map[string]any{"kind": "remove"})
	removed, err := client.RetainSession(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	var removedSnapshot struct {
		Projections struct{ Values map[string]json.RawMessage }
	}
	if err = json.Unmarshal(removed.CurrentSnapshot(), &removedSnapshot); err != nil {
		t.Fatal(err)
	}
	pendingInbox := removedSnapshot.Projections.Values["inbox"]
	if len(pendingInbox) == 0 || strings.Contains(string(pendingInbox), inbox.NextTurn[0].ID) {
		t.Fatalf("removed queue occurrence remained pending: %s", pendingInbox)
	}
	removed.Close()
	call("cancel")
	select {
	case <-cancelled:
	case <-time.After(15 * time.Second):
		t.Fatal("cancel did not abort actual model transport")
	}
	waitEvent("turn/end")
	// The foreground follower remains live after independent-owner close.
	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = client.SessionCall(ctx, foreground.ID, "rename", []any{"foreground remains attached"})
	if err != nil {
		t.Fatal(err)
	}
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	found := false
	for !found {
		select {
		case e := <-client.Events():
			found = e.SessionID == foreground.ID && e.Type == "session/title"
			if e.SessionID == foreground.ID && e.Type == "projection" && strings.Contains(string(e.Raw), "foreground remains attached") {
				found = true
			}
		case <-timer.C:
			t.Fatal("independent detach stopped foreground follower")
		}
	}
	t.Logf("real SDK: paged %d older pages / %d ordered records; independent release/reconnect, prompt rpcId, rename, command, image bytes=%d, queue removal and actual model cancellation verified", pages, len(all), len(bytes))
}
func sessionRecordSeq(t *testing.T, raw json.RawMessage) int64 {
	t.Helper()
	var row struct{ Event struct{ Seq int64 } }
	if err := json.Unmarshal(raw, &row); err != nil {
		t.Fatal(err)
	}
	return row.Event.Seq
}
func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Delay only the real provider's first list read, then observe cancellation
// inside the installed Host search. No successful search result is fabricated.
func TestInstalledSDKSessionSearchContextCancellation(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	cfg.Administration = false
	cfg.StateDir = t.TempDir()
	readyPath := filepath.Join(t.TempDir(), "host-search-started")
	abortPath := filepath.Join(t.TempDir(), "host-search-aborted")
	dir := t.TempDir()
	for _, name := range bridgeSourceNames {
		raw, err := bridgeSources.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if name == "bridge.mjs" {
			readyJSON, _ := json.Marshal(readyPath)
			abortJSON, _ := json.Marshal(abortPath)
			injection := fmt.Sprintf(`
const searchProvider = root.get("sessionQuery");
const originalListSessions = searchProvider.listSessions.bind(searchProvider);
searchProvider.listSessions = async function(signal) {
  if (signal === undefined) return originalListSessions(signal);
  const fs = await import("node:fs");
  fs.writeFileSync(%s, "inside installed Host listSessions");
  await new Promise((resolve, reject) => {
    const onAbort = () => { fs.writeFileSync(%s, "Host provider AbortSignal aborted"); reject(signal.reason); };
    if (signal.aborted) onAbort(); else signal.addEventListener("abort", onAbort, {once:true});
  });
  return originalListSessions(signal);
};
`, readyJSON, abortJSON)
			readyPrefix := "emit({ kind: \"ready\", profile: launch.profile, home: dshHome"
			if count := strings.Count(string(raw), readyPrefix); count != 1 {
				t.Fatalf("bridge ready prefix count = %d, want exactly one", count)
			}
			raw = []byte(strings.Replace(string(raw), readyPrefix, injection+"\n"+readyPrefix, 1))
		}
		if err = os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfg.BridgePath = filepath.Join(dir, "bridge.mjs")
	client := sdkTestClient(t, ctx, cfg)

	for _, gateway := range []bool{false, true} {
		t.Run(fmt.Sprintf("gateway=%v", gateway), func(t *testing.T) {
			for _, path := range []string{readyPath, abortPath} {
				if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
			}
			searchCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			result := make(chan error, 1)
			go func() {
				if gateway {
					_, err := client.Call(searchCtx, "session", "search", map[string]any{"query": "cancel-host-provider-fixture"})
					result <- err
				} else {
					_, err := client.SearchSessions(searchCtx, "cancel-host-provider-fixture")
					result <- err
				}
			}()
			sdkWait(t, func() bool { _, err := os.Stat(readyPath); return err == nil }, "search entering the installed Host provider")
			cancel()
			select {
			case err := <-result:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("search cancellation: %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("Go caller did not cancel")
			}
			sdkWait(t, func() bool { _, err := os.Stat(abortPath); return err == nil }, "cancellation reaching the real Host provider signal")
			if _, err := client.List(ctx, cfg.WorkingDirectory); err != nil {
				t.Fatalf("readline stayed blocked after cancellation: %v", err)
			}
			t.Log("Go context cancellation crossed Node readline and aborted the installed Host provider signal; a subsequent List completed")
		})
	}
}
