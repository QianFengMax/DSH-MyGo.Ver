package app

import (
	"encoding/json"
	"testing"

	"dsh-mygo/internal/host/dsh"
)

// toolWorkflowEvent builds one durable tool-workflow envelope with the fields
// the installed tool writes (packages/tool-workflow/lib/types/types.d.ts).
func toolWorkflowEvent(t *testing.T, seq int, kind string, data string) transcriptMessage {
	t.Helper()
	var tr transcript
	raw := json.RawMessage(`{"seq":` + itoa(seq) + `,"type":"` + kind + `","data":` + data + `}`)
	tr.applyEvent(dsh.Event{Type: kind, Raw: raw})
	if len(tr.rows) != 1 {
		t.Fatalf("applyEvent(%s) produced %d rows, want 1: %#v", kind, len(tr.rows), tr.rows)
	}
	return tr.rows[0]
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := ""
	for value > 0 {
		digits = string(rune('0'+value%10)) + digits
		value /= 10
	}
	return digits
}

// One run folds from the four durable records into a single workflow-run row:
// the member start records its label and child, the end settles it, and the run
// end settles the run itself.
func TestTranscriptFoldsWorkflowRunRecords(t *testing.T) {
	var tr transcript
	events := []struct {
		seq        int
		kind, data string
	}{
		{1, "tool-workflow/run-start", `{"runId":"run-1","name":"build the thing"}`},
		{2, "tool-workflow/agent-start", `{"runId":"run-1","seq":1,"label":"first child","phase":"work","childId":"child-1"}`},
		{3, "tool-workflow/agent-end", `{"runId":"run-1","seq":1,"outcome":"completed"}`},
		{4, "tool-workflow/run-end", `{"runId":"run-1","stopReason":"completed"}`},
	}
	for _, event := range events {
		raw := json.RawMessage(`{"seq":` + itoa(event.seq) + `,"type":"` + event.kind + `","data":` + event.data + `}`)
		tr.applyEvent(dsh.Event{Type: event.kind, Raw: raw})
	}
	if len(tr.rows) != 1 {
		t.Fatalf("workflow records produced %d rows, want one run row: %#v", len(tr.rows), tr.rows)
	}
	run := tr.rows[0].WorkflowRun
	if run == nil {
		t.Fatalf("row %#v carries no workflow run", tr.rows[0])
	}
	if tr.rows[0].Kind != "workflow-run" || run.Name != "build the thing" || run.Status != workflowStatusCompleted {
		t.Fatalf("run = %#v kind = %q", run, tr.rows[0].Kind)
	}
	if len(run.Phases) != 1 || run.Phases[0].Phase == nil || *run.Phases[0].Phase != "work" {
		t.Fatalf("phases = %#v", run.Phases)
	}
	members := run.Phases[0].Members
	if len(members) != 1 || members[0].Label != "first child" || members[0].ChildID != "child-1" ||
		members[0].Status != workflowStatusCompleted {
		t.Fatalf("members = %#v", members)
	}
}

// A recorded decision reaches the assistant row whose durable message id is the
// card id, and a later decision replaces it.
func TestTranscriptAppliesActionCardDecisionToItsRow(t *testing.T) {
	var tr transcript
	message := json.RawMessage(`{"seq":1,"type":"assistant/message","data":{"message":{"id":"msg-7","content":[{"type":"text","text":"done"}]}}}`)
	tr.applyEvent(dsh.Event{Type: "assistant/message", Raw: message})
	decision := json.RawMessage(`{"seq":2,"type":"action-cards/decision","data":{"cardId":"msg-7","action":"enable_official_plugin","phase":"dismissed"}}`)
	tr.applyEvent(dsh.Event{Type: "action-cards/decision", Raw: decision})
	if len(tr.rows) != 1 || tr.rows[0].CardPhase != "dismissed" {
		t.Fatalf("rows after decision = %#v", tr.rows)
	}
	updated := json.RawMessage(`{"seq":3,"type":"action-cards/decision","data":{"cardId":"msg-7","action":"enable_official_plugin","phase":"enabled"}}`)
	tr.applyEvent(dsh.Event{Type: "action-cards/decision", Raw: updated})
	if tr.rows[0].CardPhase != "enabled" {
		t.Fatalf("later decision did not replace the earlier one: %#v", tr.rows[0])
	}
}

// A bridge error is a visible running-failure row; two errors keep two rows so a
// repeated failure is not silently collapsed into one.
func TestTranscriptProjectsBridgeErrors(t *testing.T) {
	var tr transcript
	tr.applyEvent(dsh.Event{Type: "error", Error: &dsh.RuntimeError{Code: "agent/error", Message: "model call failed"}})
	tr.applyEvent(dsh.Event{Type: "error", Text: "event stream closed"})
	if len(tr.rows) != 2 {
		t.Fatalf("bridge errors produced %d rows, want 2: %#v", len(tr.rows), tr.rows)
	}
	if tr.rows[0].Kind != "error" || tr.rows[0].Text != "model call failed" {
		t.Fatalf("first error row = %#v", tr.rows[0])
	}
	if tr.rows[1].Text != "event stream closed" {
		t.Fatalf("second error row = %#v", tr.rows[1])
	}
}
