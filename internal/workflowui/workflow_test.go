package workflowui

import (
	"errors"
	"testing"
)

// phaseOf returns a pointer to a phase string, standing in for an event whose
// optional phase field was present.
func phaseOf(value string) *string { return &value }

// foldEvents folds a whole event slice through Apply the way the conversation
// assembler does, starting from no Context: an update-only head stays pending
// until a start arrives.
func foldEvents(t *testing.T, events []Event) (*State, bool) {
	t.Helper()
	var state *State
	started := false
	for _, event := range events {
		next, didStart, err := Apply(state, event)
		if err != nil {
			t.Fatalf("Apply(%s): %v", event.Kind, err)
		}
		if _, _, ok := Match(event); !ok {
			continue
		}
		if state == nil && !didStart {
			continue
		}
		state = &next
		started = started || didStart
	}
	return state, started
}

// completeEvents is the run the official spec folds: one empty phase, one absent
// phase, a completed member and a failed member.
func completeEvents() []Event {
	return []Event{
		{Kind: EventRunStart, RunID: "run-1", Name: "audit"},
		{Kind: EventAgentStart, RunID: "run-1", Seq: 1, Label: "first", Phase: phaseOf(""), ChildID: "child-1"},
		{Kind: EventAgentStart, RunID: "run-1", Seq: 2, Label: "second", ChildID: "child-2"},
		{Kind: EventAgentEnd, RunID: "run-1", Seq: 1, Outcome: OutcomeCompleted},
		{Kind: EventAgentEnd, RunID: "run-1", Seq: 2, Outcome: OutcomeFailed},
		{Kind: EventRunEnd, RunID: "run-1", StopReason: StopError},
	}
}

// TestProjectGroupsExactPhaseIdentities covers workflow-definition.ts:95-132: the
// empty string and the absent field stay two identities, in first-member order,
// and a settled member keeps its row.
func TestProjectGroupsExactPhaseIdentities(t *testing.T) {
	state, started := foldEvents(t, completeEvents())
	if state == nil || !started {
		t.Fatal("the run did not start")
	}
	run := Project(*state, Location{Kind: LocationTurn, TurnEnd: &TurnEnd{Reason: ReasonCompleted}})
	if run.Name != "audit" || run.Status != StatusFailed {
		t.Fatalf("run = %q/%q, want audit/failed", run.Name, run.Status)
	}
	if len(run.Phases) != 2 {
		t.Fatalf("phases = %d, want 2", len(run.Phases))
	}
	if key := run.Phases[0].Key; key != "value:0:" {
		t.Fatalf("first phase key = %q, want value:0:", key)
	}
	if run.Phases[0].Phase == nil || *run.Phases[0].Phase != "" {
		t.Fatalf("first phase = %v, want the empty string", run.Phases[0].Phase)
	}
	if got := run.Phases[0].Members; len(got) != 1 || got[0].Seq != 1 ||
		got[0].Status != StatusCompleted || got[0].ChildID != "child-1" {
		t.Fatalf("first phase members = %+v", got)
	}
	if run.Phases[1].Key != "missing" || run.Phases[1].Phase != nil {
		t.Fatalf("second phase = %q/%v, want missing/nil", run.Phases[1].Key, run.Phases[1].Phase)
	}
	if got := run.Phases[1].Members; len(got) != 1 || got[0].Status != StatusFailed {
		t.Fatalf("second phase members = %+v", got)
	}
}

// TestApplyKeepsUpdateOnlyTailPending covers workflow-definition.ts:154-198: an
// update-only tail has no Context until an older page supplies the start, and the
// prepended replay produces the same data as one complete pass.
func TestApplyKeepsUpdateOnlyTailPending(t *testing.T) {
	events := completeEvents()
	var tail *State
	for _, event := range events[1:] {
		if _, started, err := Apply(tail, event); err != nil || started {
			t.Fatalf("Apply(%s) = started %v, err %v; want a pending update", event.Kind, started, err)
		}
	}
	state, started := foldEvents(t, events)
	if !started {
		t.Fatal("the complete pass did not start the run")
	}
	complete := Project(*state, Location{Kind: LocationTurn})
	replayed, started := foldEvents(t, append([]Event{events[0]}, events[1:]...))
	if !started {
		t.Fatal("the replayed pass did not start the run")
	}
	if got := Project(*replayed, Location{Kind: LocationTurn}); !equalRuns(got, complete) {
		t.Fatalf("replayed run = %+v, want %+v", got, complete)
	}
}

// equalRuns compares two projections member for member.
func equalRuns(left, right Run) bool {
	if left.Name != right.Name || left.Status != right.Status || len(left.Phases) != len(right.Phases) {
		return false
	}
	for i := range left.Phases {
		a, b := left.Phases[i], right.Phases[i]
		if a.Key != b.Key || len(a.Members) != len(b.Members) {
			return false
		}
		switch {
		case a.Phase == nil && b.Phase != nil, a.Phase != nil && b.Phase == nil:
			return false
		case a.Phase != nil && *a.Phase != *b.Phase:
			return false
		}
		for j := range a.Members {
			if a.Members[j] != b.Members[j] {
				return false
			}
		}
	}
	return true
}

// TestProjectKeepsBackgroundRunRunning covers workflow-definition.ts:83-93: a
// normally closed Step and Turn prove nothing about a run that outlives them.
func TestProjectKeepsBackgroundRunRunning(t *testing.T) {
	events := []Event{
		{Kind: EventRunStart, RunID: "run-1", Name: "audit"},
		{Kind: EventAgentStart, RunID: "run-1", Seq: 1, Label: "worker", ChildID: "child-1"},
	}
	state, _ := foldEvents(t, events)
	for _, location := range []Location{
		{Kind: LocationStep},
		{Kind: LocationTurn, TurnEnd: &TurnEnd{Reason: ReasonCompleted}},
		{Kind: LocationTurn, TurnEnd: &TurnEnd{Reason: ReasonAborted}},
		{Kind: LocationSession},
		{Kind: LocationIntent},
		{Kind: LocationUnresolved},
	} {
		run := Project(*state, location)
		if run.Status != StatusRunning {
			t.Fatalf("location %+v: status = %q, want running", location, run.Status)
		}
		if run.Phases[0].Members[0].Status != StatusRunning {
			t.Fatalf("location %+v: member status = %q, want running", location, run.Phases[0].Members[0].Status)
		}
	}
}

// TestProjectMarksAbandonedTurnInterrupted covers workflow-definition.ts:89-93 and
// the official spec's interrupted/forked table: only a crash or a fork boundary
// proves an open run stopped.
func TestProjectMarksAbandonedTurnInterrupted(t *testing.T) {
	events := []Event{
		{Kind: EventRunStart, RunID: "run-1", Name: "audit"},
		{Kind: EventAgentStart, RunID: "run-1", Seq: 1, Label: "worker", ChildID: "child-1"},
	}
	state, _ := foldEvents(t, events)
	for _, reason := range []TurnEndReason{ReasonInterrupted, ReasonForked} {
		for _, kind := range []LocationKind{LocationStep, LocationTurn} {
			run := Project(*state, Location{Kind: kind, TurnEnd: &TurnEnd{Reason: reason}})
			if run.Status != StatusInterrupted {
				t.Fatalf("%s under %s: status = %q, want interrupted", reason, kind, run.Status)
			}
			if run.Phases[0].Members[0].Status != StatusInterrupted {
				t.Fatalf("%s under %s: member status = %q, want interrupted", reason, kind, run.Phases[0].Members[0].Status)
			}
		}
	}
}

// TestProjectRetainsZeroMemberRun covers the official spec's empty run: it stays
// its own node with no phases.
func TestProjectRetainsZeroMemberRun(t *testing.T) {
	state, _ := foldEvents(t, []Event{
		{Kind: EventRunStart, RunID: "empty", Name: "empty"},
		{Kind: EventRunEnd, RunID: "empty", StopReason: StopCompleted},
	})
	run := Project(*state, Location{Kind: LocationTurn})
	if run.Name != "empty" || run.Status != StatusCompleted || len(run.Phases) != 0 {
		t.Fatalf("run = %+v, want the completed zero-member node", run)
	}
}

// TestProjectFoldsCancellationAndInterruption covers the official spec's
// cancellation fold: one phase keeps both members, cancelled then completed.
func TestProjectFoldsCancellationAndInterruption(t *testing.T) {
	state, _ := foldEvents(t, []Event{
		{Kind: EventRunStart, RunID: "run-1", Name: "cancelled"},
		{Kind: EventAgentStart, RunID: "run-1", Seq: 1, Label: "one", Phase: phaseOf("Research"), ChildID: "child-1"},
		{Kind: EventAgentStart, RunID: "run-1", Seq: 2, Label: "two", Phase: phaseOf("Research"), ChildID: "child-2"},
		{Kind: EventAgentEnd, RunID: "run-1", Seq: 1, Outcome: OutcomeCancelled},
		{Kind: EventAgentEnd, RunID: "run-1", Seq: 2, Outcome: OutcomeCompleted},
		{Kind: EventRunEnd, RunID: "run-1", StopReason: StopCancelled},
	})
	run := Project(*state, Location{Kind: LocationTurn})
	if run.Status != StatusCancelled || len(run.Phases) != 1 || *run.Phases[0].Phase != "Research" {
		t.Fatalf("run = %+v, want one cancelled Research phase", run)
	}
	members := run.Phases[0].Members
	if len(members) != 2 || members[0].Status != StatusCancelled || members[1].Status != StatusCompleted {
		t.Fatalf("members = %+v", members)
	}
}

// TestPhaseKeySeparatesAbsentFromEmpty covers workflow-definition.ts:54-61.
func TestPhaseKeySeparatesAbsentFromEmpty(t *testing.T) {
	empty := ""
	research := "Research"
	cases := []struct {
		phase *string
		want  string
	}{
		{nil, "missing"},
		{&empty, "value:0:"},
		{&research, "value:8:Research"},
		{phaseOf("a:b"), "value:3:a:b"},
	}
	for _, test := range cases {
		if got := PhaseKey(test.phase); got != test.want {
			t.Errorf("PhaseKey(%v) = %q, want %q", test.phase, got, test.want)
		}
	}
	if PhaseKey(nil) == PhaseKey(&empty) {
		t.Fatal("the absent and empty identities collide")
	}
}

// TestUpdateRejectsUnknownEnums covers the closed unions of
// workflow-definition.ts:63-81: an unknown value fails loudly instead of drawing
// a wrong status.
func TestUpdateRejectsUnknownEnums(t *testing.T) {
	state := State{Name: "audit"}
	if _, err := Update(state, Event{Kind: EventRunEnd, StopReason: "boom"}); err == nil {
		t.Fatal("an unknown stop reason was accepted")
	}
	if _, err := Update(state, Event{Kind: EventAgentEnd, Seq: 1, Outcome: "boom"}); err == nil {
		t.Fatal("an unknown member outcome was accepted")
	}
	if _, err := Start(Event{Kind: EventAgentStart}); !errors.Is(err, ErrNotRunStart) {
		t.Fatalf("Start(agent-start) error = %v, want ErrNotRunStart", err)
	}
}

// TestUpdateLeavesUnrelatedStatesAlone covers workflow-definition.ts:182: an
// unrelated update returns the same state.
func TestUpdateLeavesUnrelatedStatesAlone(t *testing.T) {
	state := State{Name: "audit"}
	got, err := Update(state, Event{Kind: "turn/start"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got.Name != state.Name || len(got.Members) != 0 || got.StopReason != nil {
		t.Fatalf("state = %+v, want the input unchanged", got)
	}
}

// TestApplyIgnoringSecondStart covers the Context's unique start: a duplicate
// run-start does not rewind the folded state.
func TestApplyIgnoringSecondStart(t *testing.T) {
	state, err := Start(Event{Kind: EventRunStart, RunID: "run-1", Name: "audit"})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	state, err = Update(state, Event{Kind: EventAgentStart, Seq: 1, Label: "one", ChildID: "child-1"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	again, started, err := Apply(&state, Event{Kind: EventRunStart, RunID: "run-1", Name: "other"})
	if err != nil {
		t.Fatalf("Apply(run-start): %v", err)
	}
	if started {
		t.Fatal("a second run-start reported a new start")
	}
	if again.Name != "audit" || len(again.Members) != 1 {
		t.Fatalf("state = %+v, want the original start kept", again)
	}
}

// TestMatchSelectsRunIdAndRole covers workflow-definition.ts:157-165.
func TestMatchSelectsRunIdAndRole(t *testing.T) {
	for _, test := range []struct {
		kind EventKind
		id   string
		role MatchRole
	}{
		{EventRunStart, "run-7", RoleStart},
		{EventAgentStart, "run-7", RoleUpdate},
		{EventAgentEnd, "run-7", RoleUpdate},
		{EventRunEnd, "run-7", RoleUpdate},
	} {
		id, role, ok := Match(Event{Kind: test.kind, RunID: "run-7"})
		if !ok || id != test.id || role != test.role {
			t.Errorf("Match(%s) = %q, %q, %v; want %q, %q, true", test.kind, id, role, ok, test.id, test.role)
		}
	}
	if _, _, ok := Match(Event{Kind: "turn/start"}); ok {
		t.Error("an unrelated event matched")
	}
}

// TestUpdateCopiesEventsWithoutAliasing covers the fold's value semantics: a
// caller reusing its own slices cannot rewrite a folded state.
func TestUpdateCopiesEventsWithoutAliasing(t *testing.T) {
	state, err := Start(Event{Kind: EventRunStart, RunID: "run-1", Name: "audit"})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	phase := "Research"
	state, err = Update(state, Event{Kind: EventAgentStart, Seq: 1, Label: "one", Phase: &phase, ChildID: "child-1"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	state, err = Update(state, Event{Kind: EventAgentStart, Seq: 2, Label: "two", Phase: &phase, ChildID: "child-2"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	phase = "Changed"
	if *state.Members[0].Phase != "Research" {
		t.Fatalf("stored phase = %q, want the value captured at update time", *state.Members[0].Phase)
	}
	outcome := OutcomeFailed
	settled, err := Update(state, Event{Kind: EventAgentEnd, Seq: 1, Outcome: outcome})
	if err != nil {
		t.Fatalf("Update(agent-end): %v", err)
	}
	outcome = OutcomeCompleted
	if got := *settled.Members[0].Outcome; got != OutcomeFailed {
		t.Fatalf("stored outcome = %q, want failed", got)
	}
	if settled.Members[1].Outcome != nil {
		t.Fatalf("second member outcome = %v, want nil", settled.Members[1].Outcome)
	}
	if state.Members[0].Outcome != nil {
		t.Fatal("the fold mutated the previous state value")
	}
}
