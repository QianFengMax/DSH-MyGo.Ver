package app

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
	"dsh-mygo/internal/testsupport"
	"github.com/egoist/mygo"
)

// feedbackBridgeMarker names the fake bridge program. `dsh.New` starts its
// bridge as `exec.Command(cfg.NodePath, cfg.BridgePath)`, and the one executable
// a Go test can rely on is the test binary itself; TestMain recognizes this
// marker as its own single argument and serves the line-JSON bridge protocol
// instead of running the suite again.
const feedbackBridgeMarker = "feedback-fake-bridge"

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && filepath.Base(os.Args[1]) == feedbackBridgeMarker {
		os.Exit(serveFeedbackFakeBridge(os.Stdin, os.Stdout))
	}
	// App integration fixtures and source audits use paths rooted at the repository.
	root, err := testsupport.RepositoryRoot()
	if err == nil {
		err = os.Chdir(root)
	}
	if err != nil {
		_, _ = io.WriteString(os.Stderr, err.Error()+"\n")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// serveFeedbackFakeBridge is the fake DSH bridge. It announces ready, echoes
// every Remote call back as a `fake/call` event (so a test asserts the exact
// wire arguments), answers `messageFeedback/put` and `messageFeedback/delete`
// with their committed business results, and exits on close.
func serveFeedbackFakeBridge(stdin io.Reader, stdout io.Writer) int {
	enc := json.NewEncoder(stdout)
	emit := func(value any) bool { return enc.Encode(value) == nil }
	if !emit(map[string]any{"kind": "ready"}) {
		return 1
	}
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64<<10), 4<<20)
	for scanner.Scan() {
		var request struct {
			RequestID string          `json:"requestId"`
			Op        string          `json:"op"`
			Service   string          `json:"service"`
			Method    string          `json:"method"`
			Args      json.RawMessage `json:"args"`
		}
		if json.Unmarshal(scanner.Bytes(), &request) != nil {
			continue
		}
		if request.Op == "close" {
			emit(map[string]any{"kind": "response", "id": request.RequestID, "ok": true})
			return 0
		}
		if request.Op != "call" {
			emit(map[string]any{"kind": "response", "id": request.RequestID, "ok": false,
				"error": map[string]any{"code": "fake/unsupported", "message": "unsupported op"}})
			continue
		}
		emit(map[string]any{"kind": "event", "event": map[string]any{
			"type": "fake/call",
			"raw":  json.RawMessage(scanner.Bytes()),
		}})
		value := json.RawMessage(`{"ok":true,"value":{}}`)
		switch request.Service + "/" + request.Method {
		case "messageFeedback/put":
			var args []struct {
				MessageID string `json:"messageId"`
			}
			_ = json.Unmarshal(request.Args, &args)
			item := map[string]any{
				"messageId": "", "rating": "positive", "version": "version-1",
				"createdAt": 1, "updatedAt": 1,
			}
			if len(args) > 0 {
				item["messageId"] = args[0].MessageID
			}
			value, _ = json.Marshal(map[string]any{"ok": true, "value": item})
		case "messageFeedback/delete":
			value = json.RawMessage(`{"ok":true,"value":{"absent":true}}`)
		}
		if !emit(map[string]any{"kind": "response", "id": request.RequestID, "ok": true, "value": value}) {
			return 1
		}
	}
	return 0
}

// feedbackFakeBridge starts one fake bridge and returns the connected client.
func feedbackFakeBridge(t *testing.T) *dsh.Client {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve the test binary: %v", err)
	}
	runtimeRoot := t.TempDir()
	// normalizeConfig only proves the installed runtime exists; this test never
	// boots it.
	profile := filepath.Join(runtimeRoot, "node_modules", "@deepseek-ai", "dsh", "lib")
	if err := os.MkdirAll(profile, 0o755); err != nil {
		t.Fatalf("create the runtime directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(profile, "profile-boot.js"), []byte("// fake\n"), 0o600); err != nil {
		t.Fatalf("write the runtime marker: %v", err)
	}
	bridge := filepath.Join(t.TempDir(), feedbackBridgeMarker)
	if err := os.WriteFile(bridge, []byte("fake bridge\n"), 0o600); err != nil {
		t.Fatalf("write the bridge marker: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	client, err := dsh.New(ctx, dsh.Config{
		NodePath:         exe,
		RuntimeRoot:      runtimeRoot,
		BridgePath:       bridge,
		StateDir:         t.TempDir(),
		WorkingDirectory: t.TempDir(),
		PermissionMode:   "read-only",
	})
	if err != nil {
		t.Fatalf("start the fake bridge: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// nextFeedbackCall waits for the fake bridge's echo of one Remote call and
// returns its arguments.
func nextFeedbackCall(t *testing.T, client *dsh.Client, service, method string) []json.RawMessage {
	t.Helper()
	timeout := time.After(30 * time.Second)
	for {
		select {
		case event, ok := <-client.Events():
			if !ok {
				t.Fatalf("the fake bridge closed before %s/%s", service, method)
			}
			if event.Type != "fake/call" {
				continue
			}
			var call struct {
				Service string            `json:"service"`
				Method  string            `json:"method"`
				Args    []json.RawMessage `json:"args"`
			}
			if err := json.Unmarshal(event.Raw, &call); err != nil {
				t.Fatalf("decode the fake bridge call: %v", err)
			}
			if call.Service == service && call.Method == method {
				return call.Args
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s/%s", service, method)
		}
	}
}

// feedbackRequest is the argument object of `messageFeedback/put` and
// `messageFeedback/delete` (packages/feedback/message-feedback/src/types.ts:
// 74-98): messageId is the assistant message UUID, never the transcript row id.
type feedbackRequest struct {
	SessionID string  `json:"sessionId"`
	MessageID string  `json:"messageId"`
	Rating    string  `json:"rating"`
	Note      string  `json:"note"`
	Category  string  `json:"category"`
	IfVersion *string `json:"ifVersion"`
}

func decodeFeedbackRequest(t *testing.T, args []json.RawMessage) feedbackRequest {
	t.Helper()
	if len(args) != 1 {
		t.Fatalf("the Remote call carried %d arguments; want one request object", len(args))
	}
	var request feedbackRequest
	if err := json.Unmarshal(args[0], &request); err != nil {
		t.Fatalf("decode the feedback request: %v", err)
	}
	return request
}

// TestConversationFeedbackPutAddressesMessageUUID drives the real
// `submitFeedbackDraft` call path over a fake bridge and asserts the wire
// target: `messageFeedback/put` must carry the assistant message UUID. The
// regression sent the transcript row's event seq, which the official Host
// rejects as `target-not-found` (packages/feedback/message-feedback/src/
// index.ts:172-175 maps a non-`deriveEventMessage(event)?.id` to that code).
func TestConversationFeedbackPutAddressesMessageUUID(t *testing.T) {
	client := feedbackFakeBridge(t)
	a := &desktop{sessionID: "s1", client: client, window: &mygo.Window{}}
	meta := &sessionMeta{FeedbackDialog: &feedbackDialogState{
		Open: true, Target: feedbackTestMessageUUID, Rating: "positive",
		Text: "回答没有引用行号", Category: "task-result",
	}}
	a.sessionMetas = map[string]*sessionMeta{"s1": meta}
	a.sessionMeta = *meta

	a.submitFeedbackDraft()
	request := decodeFeedbackRequest(t, nextFeedbackCall(t, client, "messageFeedback", "put"))
	if request.MessageID != feedbackTestMessageUUID {
		t.Fatalf("put messageId = %q; want the assistant message UUID %q", request.MessageID, feedbackTestMessageUUID)
	}
	if request.SessionID != "s1" || request.Rating != "positive" ||
		request.Note != "回答没有引用行号" || request.Category != "task-result" {
		t.Fatalf("put carries the dialog draft incompletely: %+v", request)
	}
	if request.IfVersion != nil {
		t.Fatalf("put ifVersion = %q; want null while no item is recorded", *request.IfVersion)
	}

	// Retracting the recorded item addresses the same UUID with its version.
	recorded := feedbackItem{MessageID: feedbackTestMessageUUID, Rating: "positive", Version: "version-1"}
	a.retractMessageFeedback(transcriptMessage{ID: "42", Role: "assistant", Kind: "text", MessageID: feedbackTestMessageUUID}, recorded)
	deletion := decodeFeedbackRequest(t, nextFeedbackCall(t, client, "messageFeedback", "delete"))
	if deletion.MessageID != feedbackTestMessageUUID {
		t.Fatalf("delete messageId = %q; want the assistant message UUID %q", deletion.MessageID, feedbackTestMessageUUID)
	}
	if deletion.IfVersion == nil || *deletion.IfVersion != "version-1" {
		t.Fatalf("delete ifVersion = %v; want the recorded version", deletion.IfVersion)
	}
}
