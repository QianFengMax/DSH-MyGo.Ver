// Command native-ui-seed creates durable SDK history for native GUI smoke tests.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"dsh-mygo/internal/host/dsh"
)

type seedResult struct {
	SessionID string `json:"sessionId"`
	Title     string `json:"title"`
}

func main() {
	runtimeRoot := flag.String("runtime", "", "installed DSH runtime root")
	state := flag.String("state", "", "native application's state directory")
	project := flag.String("project", "", "project directory to seed")
	node := flag.String("node", "node", "Node executable")
	flag.Parse()
	result, err := seed(*runtimeRoot, *state, *project, *node)
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(result)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "native-ui-seed:", err)
		os.Exit(1)
	}
}

// Keep this hash identical to install.go:runtimeStateDir.
func runtimeStateDir(state, project string) string {
	project = filepath.Clean(project)
	if runtime.GOOS == "windows" {
		project = strings.ToLower(project)
	}
	digest := sha256.Sum256([]byte(project))
	return filepath.Join(state, "runtimes", hex.EncodeToString(digest[:16]))
}

func seed(runtimeRoot, state, project, node string) (result seedResult, err error) {
	if runtimeRoot == "" || state == "" || project == "" {
		return result, errors.New("--runtime, --state and --project are required")
	}
	runtimeRoot, err = filepath.Abs(runtimeRoot)
	if err != nil {
		return result, err
	}
	state, err = filepath.Abs(state)
	if err != nil {
		return result, err
	}
	project, err = filepath.Abs(project)
	if err != nil {
		return result, err
	}
	if err = os.MkdirAll(project, 0700); err != nil {
		return result, err
	}
	project, err = filepath.EvalSymlinks(project)
	if err != nil {
		return result, err
	}
	node, err = exec.LookPath(node)
	if err != nil {
		return result, err
	}
	// The helper is a fixture process: preserve OS paths and the caller's fake
	// home, then expose only its local provider key and endpoint to the Host.
	keep := map[string]bool{"systemroot": true, "windir": true, "comspec": true, "path": true, "pathext": true, "temp": true, "tmp": true, "tmpdir": true, "userprofile": true, "home": true, "homedrive": true, "homepath": true, "appdata": true, "localappdata": true, "xdg_config_home": true, "xdg_cache_home": true, "lang": true, "lc_all": true}
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if key == "" {
			continue
		}
		if !keep[strings.ToLower(key)] {
			if err = os.Unsetenv(key); err != nil {
				return result, err
			}
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	model := httptest.NewServer(http.HandlerFunc(modelResponse))
	defer model.Close()
	if err = os.Setenv("DEEPSEEK_API_KEY", "native-ui-seed-local-fixture"); err != nil {
		return result, err
	}
	if err = os.Setenv("DEEPSEEK_BASE_URL", model.URL); err != nil {
		return result, err
	}
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: runtimeRoot, NodePath: node, StateDir: runtimeStateDir(state, project), ManagementStateDir: filepath.Join(state, "admin"), WorkingDirectory: project, InheritProviderCredentials: true, PermissionMode: "workspace-write"})
	if err != nil {
		return result, err
	}
	// No success JSON is emitted until the close handshake and process exit have
	// flushed the SDK journal and released the application's runtime state.
	defer func() { err = errors.Join(err, client.Close()); err = errors.Join(err, client.WaitClosed(ctx)) }()
	const title = "Native UI hover fixture"
	session, err := client.Create(ctx, project)
	if err != nil {
		return result, err
	}
	if err = client.Send(ctx, session.ID, title); err != nil {
		return result, err
	}
	complete := false
	for !complete {
		select {
		case <-ctx.Done():
			return result, fmt.Errorf("waiting for durable source turn: %w", ctx.Err())
		case event, open := <-client.Events():
			if !open {
				return result, errors.New("Host event stream closed before turn/end")
			}
			if event.Type == "error" {
				return result, fmt.Errorf("Host source turn failed: %+v", event.Error)
			}
			complete = event.SessionID == session.ID && event.Type == "turn/end"
		}
	}
	renamed, err := client.SessionCall(ctx, session.ID, "rename", []any{title})
	if err != nil {
		return result, err
	}
	receipt, ok := renamed.(map[string]any)
	if !ok || receipt["title"] != title {
		return result, fmt.Errorf("rename did not commit the stable title: %v", renamed)
	}
	// Read through the real SDK after turn/end; this also rejects a blank or
	// incomplete history before shutdown is allowed to report a successful seed.
	saved, err := client.Open(ctx, project, session.ID)
	if err != nil {
		return result, err
	}
	user, assistant := false, false
	for _, message := range saved.Messages {
		if message.Role == "user" && strings.TrimSpace(message.Text) != "" {
			user = true
		}
		if message.Role == "assistant" && strings.TrimSpace(message.Text) != "" {
			assistant = true
		}
	}
	if !user || !assistant || saved.Blank {
		return result, fmt.Errorf("SDK history not ready: user=%t assistant=%t blank=%t", user, assistant, saved.Blank)
	}
	// Open is a transcript snapshot; List owns the durable sidebar header.
	rows, err := client.List(ctx, project)
	if err != nil {
		return result, err
	}
	found := false
	for _, row := range rows {
		if row.ID == session.ID && row.Title == title {
			found = true
		}
	}
	if !found {
		return result, fmt.Errorf("stable sidebar title absent from SDK list: %+v", rows)
	}
	return seedResult{SessionID: session.ID, Title: title}, nil
}

func modelResponse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
		http.NotFound(w, r)
		return
	}
	var request struct {
		Model  string
		Stream bool
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Automatic naming can finish after Rename; both paths use the fixture title.
	const answer = "Native UI hover fixture"
	if !request.Stream {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "msg_native_ui_fixture", "type": "message", "role": "assistant", "model": request.Model, "content": []any{map[string]any{"type": "text", "text": answer}}, "stop_reason": "end_turn", "usage": map[string]any{"input_tokens": 4, "output_tokens": 1}})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	emit := func(kind string, fields map[string]any) {
		fields["type"] = kind
		data, _ := json.Marshal(fields)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, data)
		w.(http.Flusher).Flush()
	}
	emit("message_start", map[string]any{"message": map[string]any{"id": "msg_native_ui_fixture", "type": "message", "role": "assistant", "model": request.Model, "content": []any{}, "stop_reason": nil, "usage": map[string]any{"input_tokens": 4, "output_tokens": 0}}})
	emit("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
	emit("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "text_delta", "text": answer}})
	emit("content_block_stop", map[string]any{"index": 0})
	emit("message_delta", map[string]any{"delta": map[string]any{"stop_reason": "end_turn", "stop_sequence": nil}, "usage": map[string]any{"output_tokens": 1}})
	emit("message_stop", map[string]any{})
}
