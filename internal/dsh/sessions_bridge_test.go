package dsh

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestSessionForkAndSearchRequestValidation covers the client-side admission
// rules that must not reach the bridge. The package's existing helpers classify
// these as native/bad-request, the same code other methods use for malformed
// arguments.
func TestSessionForkAndSearchRequestValidation(t *testing.T) {
	ctx := context.Background()
	client := &Client{}
	for _, test := range []struct {
		name string
		call func() error
	}{
		{"fork without a session", func() error { _, err := client.ForkSession(ctx, ""); return err }},
		{"fork with a zero cut", func() error { _, err := client.ForkSession(ctx, "session-fixture", 0); return err }},
		{"fork options without a session", func() error {
			_, err := client.ForkSessionWith(ctx, "", ForkOptions{})
			return err
		}},
		{"fork options with a negative cut", func() error {
			_, err := client.ForkSessionWith(ctx, "session-fixture", ForkOptions{AtSeq: -1})
			return err
		}},
		{"search without a query", func() error { _, err := client.SearchSessions(ctx, "   "); return err }},
		{"search above the Host bound", func() error {
			_, err := client.SearchSessionsLimit(ctx, "fixture", 21)
			return err
		}},
		{"search with a negative limit", func() error {
			_, err := client.SearchSessionsLimit(ctx, "fixture", -1)
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			sdkRequestError(t, test.call(), "native/bad-request")
		})
	}
}

// TestInstalledSDKSessionForkAndSearch proves the adapter's fork and content
// search against the real installed Host: a completed turn is searchable from
// the SQLite session-query index, a fork inherits that prefix (with the
// client-side title increment), and an out-of-range cut surfaces the Host's
// session/fork-unavailable. The model transport is the only double.
//
// This boots a *project* runtime under the managed desktop profile. That
// profile layer is what turns on session-query-sqlite (native_profile.mjs
// sessionQueryOverride); the unmanaged composition keeps it at openAt: never
// (dsh-base/cordis.patch.yml:149-161), where search answers gateway/internal
// with SESSION_QUERY_SEARCH_DISABLED. As in the queue test, the model stub keeps
// the turn cheap and keyless.
func TestInstalledSDKSessionForkAndSearch(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	cfg.Administration = false
	cfg.StateDir = t.TempDir()
	cfg.InheritProviderCredentials = true
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		var payload struct {
			Model    string
			Stream   bool
			Messages []struct {
				Content json.RawMessage
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.Messages) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if !payload.Stream {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"id":"msg_fork_search_fixture","type":"message","role":"assistant","model":%q,"content":[{"type":"text","text":"received"}],"stop_reason":"end_turn","usage":{"input_tokens":4,"output_tokens":1}}`, payload.Model)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(kind string, fields map[string]any) {
			fields["type"] = kind
			raw, _ := json.Marshal(fields)
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
			w.(http.Flusher).Flush()
		}
		emit("message_start", map[string]any{"message": map[string]any{
			"id": "msg_fork_search_fixture", "type": "message", "role": "assistant", "model": payload.Model,
			"content": []any{}, "stop_reason": nil, "usage": map[string]int{"input_tokens": 4, "output_tokens": 0},
		}})
		emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
		emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": "received"}})
		emit("content_block_stop", map[string]any{"index": 0})
		emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]int{"output_tokens": 1}})
		emit("message_stop", map[string]any{})
	}))
	defer model.Close()
	t.Setenv("DEEPSEEK_BASE_URL", model.URL)
	t.Setenv("DEEPSEEK_API_KEY", "local-fork-search-fixture-not-a-real-key")

	client := sdkTestClient(t, ctx, cfg)
	session, err := client.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	sdkCall[json.RawMessage](t, ctx, client, "session", "selectModel", map[string]string{
		"sessionId": session.ID, "provider": "deepseek-official", "model": "deepseek-flash",
	})
	token := fmt.Sprintf("forksearchfixture%d", time.Now().UnixNano())
	ended := turnEnd(t, client, session.ID)
	if err := client.Send(ctx, session.ID, "Please remember the fixture phrase "+token); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-ctx.Done():
		t.Fatal("the source turn never completed")
	}

	search := func() SessionSearchResult {
		t.Helper()
		var lastErr error
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) {
			result, err := client.SearchSessions(ctx, token)
			if err == nil && containsHit(result.Items, session.ID, token) {
				return result
			}
			if err != nil {
				lastErr = err
			}
			select {
			case <-ctx.Done():
				t.Fatalf("session search was cancelled: %v", ctx.Err())
			case <-time.After(200 * time.Millisecond):
			}
		}
		t.Fatalf("session search never returned the source session; last error: %v", lastErr)
		return SessionSearchResult{}
	}
	first := search()
	if first.HasMore {
		t.Fatalf("one session should not report hasMore: %#v", first)
	}
	t.Logf("content search before fork: %d hit(s); snippet %q", len(first.Items), first.Items[0].Snippet)

	sourceTitle := ""
	sdkWait(t, func() bool {
		list, err := client.List(ctx, cfg.WorkingDirectory)
		if err != nil {
			return false
		}
		for _, item := range list {
			if item.ID == session.ID && item.Title != "" {
				sourceTitle = item.Title
				return true
			}
		}
		return false
	}, "the source session title projection")

	forked, err := client.ForkSessionWith(ctx, session.ID, ForkOptions{IncreaseTitle: true})
	if err != nil {
		t.Fatalf("session-fork: %v", err)
	}
	if forked.ChildID == "" || forked.ChildID == session.ID {
		t.Fatalf("fork returned an invalid child id %q", forked.ChildID)
	}
	t.Logf("fork child %s inherited title %q", forked.ChildID, forked.Title)
	if want := sourceTitle + " (1)"; forked.Title != want {
		t.Fatalf("forked title = %q; want %q (source %q)", forked.Title, want, sourceTitle)
	}
	child, err := client.Open(ctx, cfg.WorkingDirectory, forked.ChildID)
	if err != nil {
		t.Fatalf("open forked child: %v", err)
	}
	if !sessionHasText(child, token) {
		t.Fatalf("forked child did not inherit the source prompt: %#v", child.Messages)
	}
	sdkWait(t, func() bool {
		list, err := client.List(ctx, cfg.WorkingDirectory)
		if err != nil {
			return false
		}
		for _, item := range list {
			if item.ID == forked.ChildID {
				return item.Title == forked.Title
			}
		}
		return false
	}, "the forked child title projection")

	// atSeq is forwarded, not dropped: an event past the source's log is a
	// Host-side fork-unavailable rather than a fork at the latest prefix.
	_, err = client.ForkSession(ctx, session.ID, 999999)
	sdkRequestError(t, err, "session/fork-unavailable")

	// The Host fixes search at 20 hits; a smaller page must still report that
	// more matches exist. Any error from the search above would already have
	// failed this test, so the post-fork page is a plain read.
	full, err := client.SearchSessions(ctx, token)
	if err != nil {
		t.Fatalf("search after fork: %v", err)
	}
	limited, err := client.SearchSessionsLimit(ctx, token, 1)
	if err != nil {
		t.Fatalf("limited search after fork: %v", err)
	}
	if len(limited.Items) > 1 {
		t.Fatalf("limit=1 returned %d items", len(limited.Items))
	}
	t.Logf("content search after fork: %d hit(s); limit=1 hasMore=%v", len(full.Items), limited.HasMore)
	if len(full.Items) > 1 && !limited.HasMore {
		t.Fatalf("local truncation did not set hasMore: full=%d limited=%d", len(full.Items), len(limited.Items))
	}
}

// turnEnd reports the first completed top-level turn of one session. It owns
// the client's event stream for the rest of the test; these tests read history
// through the request/response operations instead of events.
func turnEnd(t *testing.T, client *Client, sessionID string) <-chan struct{} {
	t.Helper()
	ended := make(chan struct{})
	go func() {
		closed := false
		for event := range client.Events() {
			if closed || event.SessionID != sessionID || event.Type != "turn/end" {
				continue
			}
			closed = true
			close(ended)
		}
	}()
	return ended
}

func containsHit(items []SessionSearchHit, sessionID, token string) bool {
	for _, item := range items {
		if item.SessionID == sessionID && strings.Contains(item.Snippet, token) {
			return true
		}
	}
	return false
}

func sessionHasText(session Session, text string) bool {
	for _, message := range session.Messages {
		if strings.Contains(message.Text, text) {
			return true
		}
	}
	return false
}
