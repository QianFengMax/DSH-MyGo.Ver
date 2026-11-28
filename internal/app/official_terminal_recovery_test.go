package app

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"dsh-mygo/internal/host/dsh"
)

type terminalRecoveryCall struct {
	namespace string
	method    string
	args      []any
}

type terminalRecoveryCaller struct {
	response json.RawMessage
	calls    []terminalRecoveryCall
}

func (c *terminalRecoveryCaller) Call(_ context.Context, namespace, method string, args ...any) (json.RawMessage, error) {
	c.calls = append(c.calls, terminalRecoveryCall{namespace: namespace, method: method, args: args})
	if namespace != "terminal" || method != "list" {
		return nil, errors.New("unexpected terminal operation")
	}
	return c.response, nil
}

func TestFindRightbarTerminalForRecoveryListsAndReturnsExistingID(t *testing.T) {
	response, err := json.Marshal([]dsh.TerminalInfo{
		{ID: "other", Title: "Other", State: "running"},
		{ID: "saved", Title: "Saved", State: "running", Shell: dsh.TerminalShell{Path: "/bin/sh"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	client := &terminalRecoveryCaller{response: response}

	info, err := findRightbarTerminalForRecovery(context.Background(), client, "session-1", "saved")
	if err != nil {
		t.Fatalf("find terminal: %v", err)
	}
	if info.ID != "saved" || info.Title != "Saved" || info.Shell.Path != "/bin/sh" {
		t.Fatalf("unexpected recovered info: %#v", info)
	}
	if len(client.calls) != 1 || client.calls[0].namespace != "terminal" || client.calls[0].method != "list" || !reflect.DeepEqual(client.calls[0].args, []any{"session-1"}) {
		t.Fatalf("expected only terminal.list(session), got %#v", client.calls)
	}
}

func TestFindRightbarTerminalForRecoveryMissingNeverCreates(t *testing.T) {
	client := &terminalRecoveryCaller{response: json.RawMessage("[]")}

	_, err := findRightbarTerminalForRecovery(context.Background(), client, "session-1", "gone")
	if !errors.Is(err, errRightbarTerminalMissing) {
		t.Fatalf("expected missing sentinel, got %v", err)
	}
	if len(client.calls) != 1 || client.calls[0].method != "list" {
		t.Fatalf("recovery must list only and never allocate, got %#v", client.calls)
	}
}

func TestRightbarTerminalCheckpointRestoresBindingAndConfirmedInfo(t *testing.T) {
	live := &terminalPanelState{id: "saved", title: "Saved title", shellPath: "/bin/sh", created: true}
	checkpoint, ok := checkpointRightbarTerminal(live)
	if !ok {
		t.Fatal("expected created terminal checkpoint")
	}
	if _, ok := checkpointRightbarTerminal(&terminalPanelState{id: "pending", created: false}); !ok {
		t.Fatal("binding must be persisted before Host allocation completes")
	}

	var restored terminalPanelState
	if !applyRightbarTerminalCheckpoint(&restored, checkpoint) {
		t.Fatal("expected saved binding to apply")
	}
	info := dsh.TerminalInfo{ID: "saved", Title: "Live title", Shell: dsh.TerminalShell{Path: "/bin/zsh"}, CWD: "/work", State: "running"}
	if !applyRightbarTerminalInfo(&restored, info) {
		t.Fatal("expected matching listed terminal info to apply")
	}
	if restored.id != "saved" || restored.title != "Live title" || restored.shellPath != "/bin/zsh" || !restored.created || restored.phase != "running" {
		t.Fatalf("unexpected restored terminal state: %#v", restored)
	}
}
