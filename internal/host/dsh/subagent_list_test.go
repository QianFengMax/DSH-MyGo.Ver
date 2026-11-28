package dsh

import (
	"encoding/json"
	"testing"
)

// The list bridge adds the direct subagent totals to each Session summary and
// marks child rows; these JSON names are the contract with bridge.mjs.
func TestSessionSubagentFieldsMatchBridgeList(t *testing.T) {
	payload := `[{
		"id": "parent",
		"cwd": "C:\\\\work",
		"title": "parent",
		"state": "ready",
		"updatedAt": 1700000000000,
		"subagentCount": 2,
		"runningSubagentCount": 1
	}, {
		"id": "plain",
		"cwd": "C:\\\\work",
		"state": "cold"
	}, {
		"id": "child",
		"cwd": "C:\\\\work",
		"state": "running",
		"origin": "subagent"
	}]`
	var sessions []Session
	if err := json.Unmarshal([]byte(payload), &sessions); err != nil {
		t.Fatalf("decode bridge list: %v", err)
	}
	if len(sessions) != 3 {
		t.Fatalf("decoded %d sessions, want 3", len(sessions))
	}
	parent := sessions[0]
	if parent.SubagentCount != 2 || parent.RunningSubagentCount != 1 {
		t.Fatalf("subagent totals = %d/%d, want 2/1", parent.SubagentCount, parent.RunningSubagentCount)
	}
	plain := sessions[1]
	if plain.SubagentCount != 0 || plain.RunningSubagentCount != 0 {
		t.Fatalf("empty subagent fields decoded as %+v", plain)
	}
	if plain.Origin != "" {
		t.Fatalf("a top-level row carried origin %q", plain.Origin)
	}
	if child := sessions[2]; child.Origin != "subagent" {
		t.Fatalf("child origin = %q, want subagent", child.Origin)
	}
}
