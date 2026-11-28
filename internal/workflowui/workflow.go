package workflowui

import (
	"errors"
	"fmt"
	"strconv"
)

// Status is the status shown for a workflow, phase, or member
// (ui-workflow-run/src/client/workflow-definition.ts:11-12).
type Status string

// The five statuses of a run or member (workflow-definition.ts:12).
const (
	// StatusRunning means the subject has no terminal fact yet.
	StatusRunning Status = "running"
	// StatusCompleted means the subject finished successfully.
	StatusCompleted Status = "completed"
	// StatusFailed means the subject ended in error.
	StatusFailed Status = "failed"
	// StatusCancelled means the subject was cancelled.
	StatusCancelled Status = "cancelled"
	// StatusInterrupted means the owning Turn was abandoned before a terminal
	// fact was recorded (workflow-definition.ts:83-93).
	StatusInterrupted Status = "interrupted"
)

// Outcome is the terminal outcome of one workflow member, the official
// `WorkflowAgentOutcome` (workflow-definition.ts:73-81).
type Outcome string

// The three member outcomes carried by `tool-workflow/agent-end`.
const (
	// OutcomeCompleted is a member that finished.
	OutcomeCompleted Outcome = "completed"
	// OutcomeCancelled is a member that was cancelled.
	OutcomeCancelled Outcome = "cancelled"
	// OutcomeFailed is a member that failed.
	OutcomeFailed Outcome = "failed"
)

// StopReason is why a workflow run ended, the official `WorkflowStopReason`
// (workflow-definition.ts:63-71).
type StopReason string

// The three run stop reasons carried by `tool-workflow/run-end`. Note that the
// run's failure vocabulary is `error`, while a member's is `failed`.
const (
	// StopCompleted is a run that finished.
	StopCompleted StopReason = "completed"
	// StopCancelled is a run that was cancelled.
	StopCancelled StopReason = "cancelled"
	// StopError is a run that ended in error.
	StopError StopReason = "error"
)

// Member is the final renderer data for one member
// (workflow-definition.ts:14-20).
type Member struct {
	// Seq is the member's sequence number within the run; it keys the row.
	Seq int
	// Label is the member's task label; the empty string is a distinct value
	// rendered as 空成员名.
	Label string
	// ChildID is the member's child Session id.
	ChildID string
	// Status is the member's displayed status.
	Status Status
}

// Phase is the final renderer data for one exact phase identity
// (workflow-definition.ts:22-28).
type Phase struct {
	// Key is the collision-free phase key (PhaseKey).
	Key string
	// Phase is the exact phase string, or nil for an omitted field. The empty
	// string stays a distinct identity.
	Phase *string
	// Members are the members that started in this phase, in start order.
	Members []Member
}

// Run is the final keyed Chat payload for one workflow run
// (workflow-definition.ts:30-35).
type Run struct {
	// Name is the run name the header shows.
	Name string
	// Status is the run's displayed status.
	Status Status
	// Phases are the phases that members actually started in, in first-member
	// order.
	Phases []Phase
}

// PhaseKey builds a collision-free phase key that preserves the absent versus
// empty identity (workflow-definition.ts:54-61).
//
// The Web client measures a phase in UTF-16 code units; this implementation
// measures bytes. The key's contract is uniqueness, which both satisfy.
func PhaseKey(phase *string) string {
	if phase == nil {
		return "missing"
	}
	return "value:" + strconv.Itoa(len(*phase)) + ":" + *phase
}

// MemberState is one member accumulated from its start event and its optional
// end event (workflow-definition.ts:44-46).
type MemberState struct {
	// Seq is the member's sequence number.
	Seq int
	// Label is the member's task label.
	Label string
	// Phase is the exact phase string, or nil when the start carried none.
	Phase *string
	// ChildID is the member's child Session id.
	ChildID string
	// Outcome is the member's terminal outcome; nil while the member is open.
	Outcome *Outcome
}

// State is the folded durable state of one run, before projection
// (workflow-definition.ts:48-52).
type State struct {
	// Name is the run name from `tool-workflow/run-start`.
	Name string
	// StopReason is why the run ended; nil while the run is open.
	StopReason *StopReason
	// Members are the members in start order.
	Members []MemberState
}

// EventKind is one durable `tool-workflow/*` event family
// (workflow-definition.ts:157-164).
type EventKind string

// The four event families this Definition folds.
const (
	// EventRunStart creates the run's Context.
	EventRunStart EventKind = "tool-workflow/run-start"
	// EventAgentStart records one member that actually started.
	EventAgentStart EventKind = "tool-workflow/agent-start"
	// EventAgentEnd records one member's outcome.
	EventAgentEnd EventKind = "tool-workflow/agent-end"
	// EventRunEnd records the run's stop reason.
	EventRunEnd EventKind = "tool-workflow/run-end"
)

// Event is the durable `tool-workflow/*` event data this package folds. One
// field group applies per Kind; the others stay zero.
type Event struct {
	// Kind selects the event family.
	Kind EventKind
	// RunID keys the run's Context for every Kind.
	RunID string
	// Name rides EventRunStart.
	Name string
	// Seq, Label, Phase and ChildID ride EventAgentStart; Seq rides
	// EventAgentEnd.
	Seq     int
	Label   string
	Phase   *string
	ChildID string
	// Outcome rides EventAgentEnd.
	Outcome Outcome
	// StopReason rides EventRunEnd.
	StopReason StopReason
}

// MatchRole is whether one event starts the run's Context or updates it
// (workflow-definition.ts:157-165).
type MatchRole string

// The two match roles of the Definition.
const (
	// RoleStart creates the Context from `tool-workflow/run-start`.
	RoleStart MatchRole = "start"
	// RoleUpdate folds a later event into an existing Context.
	RoleUpdate MatchRole = "update"
)

// Match reports whether the event belongs to this Definition, its Context id and
// its role (workflow-definition.ts:157-165).
func Match(event Event) (id string, role MatchRole, ok bool) {
	switch event.Kind {
	case EventRunStart:
		return event.RunID, RoleStart, true
	case EventAgentStart, EventAgentEnd, EventRunEnd:
		return event.RunID, RoleUpdate, true
	}
	return "", "", false
}

// ErrNotRunStart reports a Start call for an event that is not
// `tool-workflow/run-start` (workflow-definition.ts:166-169).
var ErrNotRunStart = errors.New("workflowui: workflow-run start requires tool-workflow/run-start")

// Start folds the run-start event into a fresh State
// (workflow-definition.ts:166-171).
func Start(event Event) (State, error) {
	if event.Kind != EventRunStart {
		return State{}, fmt.Errorf("%w: %s", ErrNotRunStart, event.Kind)
	}
	return State{Name: event.Name}, nil
}

// Update folds one agent-start, agent-end or run-end event into state
// (workflow-definition.ts:172-183). An unrelated event returns state unchanged,
// as the official Definition does.
func Update(state State, event Event) (State, error) {
	switch event.Kind {
	case EventAgentStart:
		return updateAgentStart(state, event), nil
	case EventAgentEnd:
		return updateAgentEnd(state, event)
	case EventRunEnd:
		if _, err := statusFromStopReason(event.StopReason); err != nil {
			return state, err
		}
		stop := event.StopReason
		state.StopReason = &stop
		return state, nil
	}
	return state, nil
}

// updateAgentStart appends one started member
// (workflow-definition.ts:134-142). The phase field is copied only when the
// event carried it, so an omitted phase stays absent.
func updateAgentStart(state State, event Event) State {
	member := MemberState{Seq: event.Seq, Label: event.Label, ChildID: event.ChildID}
	if event.Phase != nil {
		phase := *event.Phase
		member.Phase = &phase
	}
	state.Members = append(append([]MemberState(nil), state.Members...), member)
	return state
}

// updateAgentEnd records one member's outcome
// (workflow-definition.ts:144-151).
func updateAgentEnd(state State, event Event) (State, error) {
	if _, err := statusFromOutcome(event.Outcome); err != nil {
		return state, err
	}
	outcome := event.Outcome
	members := make([]MemberState, len(state.Members))
	copy(members, state.Members)
	for i := range members {
		if members[i].Seq == event.Seq {
			members[i].Outcome = &outcome
		}
	}
	state.Members = members
	return state, nil
}

// statusFromStopReason maps a run's stop reason to a displayed status
// (workflow-definition.ts:63-71). An unknown reason fails loudly instead of
// rendering a wrong status.
func statusFromStopReason(reason StopReason) (Status, error) {
	switch reason {
	case StopCompleted:
		return StatusCompleted, nil
	case StopCancelled:
		return StatusCancelled, nil
	case StopError:
		return StatusFailed, nil
	}
	return "", fmt.Errorf("workflowui: unknown workflow stop reason %q", reason)
}

// statusFromOutcome maps a member's outcome to a displayed status
// (workflow-definition.ts:73-81).
func statusFromOutcome(outcome Outcome) (Status, error) {
	switch outcome {
	case OutcomeCompleted:
		return StatusCompleted, nil
	case OutcomeCancelled:
		return StatusCancelled, nil
	case OutcomeFailed:
		return StatusFailed, nil
	}
	return "", fmt.Errorf("workflowui: unknown workflow agent outcome %q", outcome)
}

// LocationKind is the placement of a durable event, the subset of the official
// `ConversationLocation.kind` the run projection reads
// (workflow-definition.ts:89-93).
type LocationKind string

// The placements a run node can carry. Only Step and Turn placement can prove a
// run stopped; every other placement is treated as "not abandoned".
const (
	// LocationUnresolved is an event with no placement yet.
	LocationUnresolved LocationKind = "unresolved"
	// LocationIntent is the Session intent level.
	LocationIntent LocationKind = "intent"
	// LocationStep is inside one Tool Step.
	LocationStep LocationKind = "step"
	// LocationTurn is the Turn level.
	LocationTurn LocationKind = "turn"
	// LocationSession is the Session level.
	LocationSession LocationKind = "session"
)

// TurnEndReason is why a Turn closed, the official `turn/end`
// `reason.kind`.
type TurnEndReason string

// The reasons a Turn closes. A crash or a fork boundary abandons an open run;
// every normal closure says nothing about liveness
// (workflow-definition.ts:83-93).
const (
	// ReasonCompleted is a normally completed Turn.
	ReasonCompleted TurnEndReason = "completed"
	// ReasonInterrupted is a Turn closed by a crash.
	ReasonInterrupted TurnEndReason = "interrupted"
	// ReasonForked is a Turn closed at a fork boundary.
	ReasonForked TurnEndReason = "forked"
	// ReasonAborted is a Turn the user aborted; a background run outlives it.
	ReasonAborted TurnEndReason = "aborted"
	// ReasonMaxTokens is a Turn closed by the token budget.
	ReasonMaxTokens TurnEndReason = "max-tokens"
	// ReasonError is a Turn closed by an error the session survived.
	ReasonError TurnEndReason = "error"
)

// TurnEnd is the `turn.end` fact of one event placement.
type TurnEnd struct {
	// Reason is `turn.end.data.reason.kind`.
	Reason TurnEndReason
}

// Location is the ConversationLocation subset a run projection reads
// (workflow-definition.ts:89-93).
type Location struct {
	// Kind is the placement kind.
	Kind LocationKind
	// TurnEnd is the enclosing Turn's closing fact, or nil while it is open.
	TurnEnd *TurnEnd
}

// TurnAbandoned reports whether the placement proves a run without a run-end
// stopped (workflow-definition.ts:83-93). A foreground run writes its run-end
// before its Tool Step ends and a background run outlives that Step, so only a
// Turn closed after a crash or at a fork boundary proves abandonment.
func TurnAbandoned(location Location) bool {
	if location.Kind != LocationStep && location.Kind != LocationTurn {
		return false
	}
	if location.TurnEnd == nil {
		return false
	}
	return location.TurnEnd.Reason == ReasonInterrupted || location.TurnEnd.Reason == ReasonForked
}

// Project builds the keyed Chat data from a folded State and its placement
// (workflow-definition.ts:95-132).
//
// Members are grouped by exact phase identity in first-member order. Settlement
// never removes or reorders a member. A member without an outcome is running,
// or interrupted when the placement proves the owning Turn was abandoned.
func Project(state State, location Location) Run {
	interrupted := state.StopReason == nil && TurnAbandoned(location)
	run := Run{Name: state.Name, Status: StatusRunning}
	if interrupted {
		run.Status = StatusInterrupted
	}
	if state.StopReason != nil {
		// The reason was validated by Update; an unvalidated State falls back to
		// the running status rather than inventing one.
		if status, err := statusFromStopReason(*state.StopReason); err == nil {
			run.Status = status
		}
	}
	groups := make([]Phase, 0, len(state.Members))
	index := make(map[string]int, len(state.Members))
	for _, member := range state.Members {
		phase := member.Phase
		key := PhaseKey(phase)
		group, ok := index[key]
		if !ok {
			group = len(groups)
			index[key] = group
			groups = append(groups, Phase{Key: key, Phase: phase})
		}
		status := StatusRunning
		if interrupted {
			status = StatusInterrupted
		}
		if member.Outcome != nil {
			if settled, err := statusFromOutcome(*member.Outcome); err == nil {
				status = settled
			}
		}
		groups[group].Members = append(groups[group].Members, Member{
			Seq: member.Seq, Label: member.Label, ChildID: member.ChildID, Status: status,
		})
	}
	run.Phases = groups
	return run
}

// Apply folds one event into a run Context: the first run-start creates the state
// and any other member of the family updates it, exactly as the conversation
// Definition's start/update pair does (workflow-definition.ts:166-183).
//
// state is nil before the run started. The second return reports whether this
// call started the run. A second run-start for the same id is ignored: the
// Context keeps its unique start (the assembler's start is the oldest one).
func Apply(state *State, event Event) (State, bool, error) {
	_, role, ok := Match(event)
	if !ok {
		if state == nil {
			return State{}, false, nil
		}
		return *state, false, nil
	}
	if role == RoleStart {
		if state != nil {
			return *state, false, nil
		}
		started, err := Start(event)
		return started, err == nil, err
	}
	if state == nil {
		// An update-only tail stays pending until an older page supplies the
		// unique start; the caller keeps no Context for it.
		return State{}, false, nil
	}
	updated, err := Update(*state, event)
	return updated, false, err
}
