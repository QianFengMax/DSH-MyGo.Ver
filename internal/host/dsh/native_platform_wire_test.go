package dsh

import (
	"context"
	"encoding/json"
	"testing"
)

// The real SDK fixture covers account behavior; this transport fixture also
// checks that private methods use the existing array argument protocol.
type platformWireWriter struct {
	onWrite func([]byte)
}

func (w platformWireWriter) Write(data []byte) (int, error) {
	w.onWrite(data)
	return len(data), nil
}

func (w platformWireWriter) Close() error { return nil }

func TestNativePlatformPrivateCommandArguments(t *testing.T) {
	client := &Client{pending: make(map[string]chan response), done: make(chan struct{})}
	var seen []command
	client.stdin = platformWireWriter{onWrite: func(data []byte) {
		var request command
		if err := json.Unmarshal(data, &request); err != nil {
			t.Fatal(err)
		}
		seen = append(seen, request)
		payload := json.RawMessage("null")
		if request.Op == "platform-prepare" {
			payload = json.RawMessage(`{"generation":7,"origin":"https://platform.example.test","url":"https://platform.example.test/usage","token":"private-fixture-token","userId":null,"headers":{"x-client-locale":"en_US"},"locale":"en_US"}`)
		}
		client.pendingMu.Lock()
		reply := client.pending[request.CorrelationID]
		delete(client.pending, request.CorrelationID)
		client.pendingMu.Unlock()
		reply <- response{OK: true, Value: payload}
	}}
	metadata := map[string]any{"version": "fixture", "locale": "en-US", "timezoneOffsetSeconds": 0}
	document, err := client.PreparePlatform(context.Background(), "usage", metadata)
	if err != nil {
		t.Fatal(err)
	}
	if document.Generation != 7 || document.UserID != nil || document.Token != "private-fixture-token" || document.Headers["x-client-locale"] != "en_US" {
		t.Fatal("private platform response did not retain credentials and null identity")
	}
	if err := client.ReleasePlatform(context.Background(), document.Generation); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[0].Op != "platform-prepare" || len(seen[0].Args) != 2 || seen[0].Args[0] != "usage" || seen[1].Op != "platform-release" || len(seen[1].Args) != 1 || seen[1].Args[0] != float64(7) {
		t.Fatal("private platform methods changed the existing command argument layout")
	}
	gotMeta, ok := seen[0].Args[1].(map[string]any)
	if !ok || gotMeta["version"] != "fixture" || gotMeta["locale"] != "en-US" || gotMeta["timezoneOffsetSeconds"] != float64(0) {
		t.Fatal("platform prepare did not send client metadata as its second argument")
	}
}
