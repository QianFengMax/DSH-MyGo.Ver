package workflowui

// DisclosureMode is the attention a run or phase needs, which decides whether
// its disclosure is open by default (WorkflowRunPanel.tsx:72).
type DisclosureMode string

// The three modes of one disclosure level.
const (
	// ModeClean means every member below settled successfully.
	ModeClean DisclosureMode = "clean"
	// ModeRunning means some member is still running.
	ModeRunning DisclosureMode = "running"
	// ModeAbnormal means some member failed, was cancelled, or was interrupted.
	ModeAbnormal DisclosureMode = "abnormal"
)

// DisclosureFacts are the facts one disclosure level derives from its data
// (WorkflowRunPanel.tsx:74-77).
type DisclosureFacts struct {
	// Mode is the attention the level needs.
	Mode DisclosureMode
	// ActivityCount is the number of members the level accounts for.
	ActivityCount int
}

// DisclosureState is one level's facts plus the user's choice
// (WorkflowRunPanel.tsx:79-82).
type DisclosureState struct {
	DisclosureFacts
	// Open is whether the level currently shows its content.
	Open bool
	// PendingCleanCollapse is a normal completion whose automatic close waits
	// for focus to leave the content (WorkflowRunPanel.tsx:119-141).
	PendingCleanCollapse bool
}

// Focus reports whether keyboard or pointer focus currently sits inside one
// level's content. A completion that arrives while focus stays inside defers its
// automatic close (WorkflowRunPanel.tsx:143-146).
type Focus struct {
	// Run is whether focus is inside the run's content.
	Run bool
	// Phases keys the phases whose content holds focus.
	Phases map[string]bool
}

// focusWithin reports whether the phase with this key holds focus.
func (f Focus) focusWithin(key string) bool {
	return f.Phases[key]
}

// Abnormal reports whether a status is one the user must look at
// (WorkflowRunPanel.tsx:95-97).
func Abnormal(status Status) bool {
	return status == StatusFailed || status == StatusCancelled || status == StatusInterrupted
}

// PhaseFacts derives one phase's disclosure facts
// (WorkflowRunPanel.tsx:99-104).
func PhaseFacts(phase Phase) DisclosureFacts {
	mode := ModeClean
	for _, member := range phase.Members {
		if Abnormal(member.Status) {
			mode = ModeAbnormal
			break
		}
		if member.Status == StatusRunning {
			mode = ModeRunning
		}
	}
	return DisclosureFacts{Mode: mode, ActivityCount: len(phase.Members)}
}

// RunFacts derives the run's disclosure facts from its status and its phases'
// facts (WorkflowRunPanel.tsx:106-117).
func RunFacts(status Status, phases []DisclosureFacts) DisclosureFacts {
	mode := ModeClean
	abnormalPhase := false
	runningPhase := false
	count := 0
	for _, facts := range phases {
		if facts.Mode == ModeAbnormal {
			abnormalPhase = true
		}
		if facts.Mode == ModeRunning {
			runningPhase = true
		}
		count += facts.ActivityCount
	}
	switch {
	case Abnormal(status) || abnormalPhase:
		mode = ModeAbnormal
	case status == StatusRunning || runningPhase:
		mode = ModeRunning
	}
	return DisclosureFacts{Mode: mode, ActivityCount: count}
}

// InitialDisclosure is the choice a level has before the user touches it: every
// level that is not clean starts open (WorkflowRunPanel.tsx:119-121).
func InitialDisclosure(facts DisclosureFacts) DisclosureState {
	return DisclosureState{DisclosureFacts: facts, Open: facts.Mode != ModeClean}
}

// AdvanceDisclosure folds new facts into one level's state
// (WorkflowRunPanel.tsx:123-141).
//
// The ordinary cases: unchanged facts keep the user's choice; a normal
// completion collapses once (deferred while focus stays inside); a fresh clean
// cycle reopens; the first abnormal edge opens once and later abnormal updates
// keep the user's choice.
func AdvanceDisclosure(current DisclosureState, facts DisclosureFacts, focusWithin bool) DisclosureState {
	sameFacts := current.Mode == facts.Mode && current.ActivityCount == facts.ActivityCount
	if sameFacts {
		if !current.PendingCleanCollapse || focusWithin {
			return current
		}
		return DisclosureState{DisclosureFacts: current.DisclosureFacts, Open: false}
	}
	if facts.Mode == ModeClean {
		deferCollapse := current.Open && focusWithin
		return DisclosureState{
			DisclosureFacts:      facts,
			Open:                 deferCollapse,
			PendingCleanCollapse: deferCollapse,
		}
	}
	if current.Mode == ModeClean || (facts.Mode == ModeAbnormal && current.Mode != ModeAbnormal) {
		return DisclosureState{DisclosureFacts: facts, Open: true}
	}
	return DisclosureState{DisclosureFacts: facts, Open: current.Open}
}

// CollapsePending settles a deferred normal-completion close
// (WorkflowRunPanel.tsx:148-151).
func CollapsePending(state DisclosureState) DisclosureState {
	if !state.PendingCleanCollapse {
		return state
	}
	state.Open = false
	state.PendingCleanCollapse = false
	return state
}

// RowKind is what one visible row draws (WorkflowRunPanel.tsx:443-488).
type RowKind string

// The four kinds of row the panel flattens the execution tree into.
const (
	// RowRun is the run header, always visible.
	RowRun RowKind = "run"
	// RowPhase is one phase header, visible while the run is open.
	RowPhase RowKind = "phase"
	// RowMember is one member, visible while its phase is open.
	RowMember RowKind = "member"
	// RowEmpty is the "没有启动成员" line an open run with no phases shows.
	RowEmpty RowKind = "empty"
)

// Row is one visible line of the panel, with the copy already resolved: the
// renderer needs no locale and no data walking.
type Row struct {
	// Kind is what this row draws.
	Kind RowKind
	// Key is the phase key for a phase row (and for its members' rows).
	Key string
	// Seq is the member sequence number for a member row.
	Seq int
	// ChildID is the member's child Session id.
	ChildID string
	// Title is the run name, the readable phase title, or the readable member
	// label.
	Title string
	// Count is the localized member count for run and phase headers.
	Count string
	// Tail is the run's status word, a phase's aggregate status, or a member's
	// status word.
	Tail string
	// Status is the row's semantic status (the dot a member row draws, and the
	// status the run tail draws).
	Status Status
	// Open is a header row's disclosure state.
	Open bool
}

// SessionTarget is the navigation target of one member row: the official
// `SessionTarget`'s child form (WorkflowRunPanel.tsx:277-285).
type SessionTarget struct {
	// ParentSessionID is the Session the panel renders in.
	ParentSessionID string
	// ChildSessionID is the member's child Session.
	ChildSessionID string
	// Mode is the child identity's mode (`one-shot` or `continuable`).
	Mode string
}

// ChildSession is the listed-session facts the navigation decision reads.
type ChildSession struct {
	// ID is the child Session id.
	ID string
	// ParentID is the Session recorded as its parent; empty when it has none.
	ParentID string
	// Running is the Session summary's running flag.
	Running bool
}

// Subagent is the child's subagent identity projection.
type Subagent struct {
	// Mode is the child's own navigation mode.
	Mode string
}

// Sessions is the minimal client-session surface the run panel reads. The host
// adapts its Session list and unified status snapshot to it
// (WorkflowRunPanel.tsx:185-204).
type Sessions interface {
	// Child returns the listed child Session; ok is false for an unknown id.
	Child(id string) (ChildSession, bool)
	// Subagent returns the child's subagent identity; ok is false when the
	// projection is absent or not ready.
	Subagent(childID string) (Subagent, bool)
	// Running reports the unified status's running flag, falling back to the
	// Session summary when the status has no entry for the id.
	Running(sessionID string, fallback bool) bool
}

// NavigableMembers returns the members that can open their child Session,
// keyed by child id and valued by the child's mode
// (WorkflowRunPanel.tsx:185-204).
//
// A row navigates only when the member is running, the child belongs to this
// Session, the child's subagent identity is available, and the child is running
// right now. Terminal members stay visible for review and never open a cold
// Session, which is the node's declared limit (README.md:92).
func NavigableMembers(run Run, sessions Sessions, parentSessionID string) map[string]string {
	if sessions == nil {
		return nil
	}
	navigable := map[string]string{}
	for _, phase := range run.Phases {
		for _, member := range phase.Members {
			if member.Status != StatusRunning {
				continue
			}
			child, ok := sessions.Child(member.ChildID)
			if !ok || child.ParentID != parentSessionID {
				continue
			}
			identity, ok := sessions.Subagent(member.ChildID)
			if !ok || identity.Mode == "" {
				continue
			}
			if !sessions.Running(child.ID, child.Running) {
				continue
			}
			navigable[member.ChildID] = identity.Mode
		}
	}
	return navigable
}

// Tree owns one rendered run's disclosure choices, exactly as WorkflowRunPanel
// owns them in React state (README.md:52: "WorkflowRunPanel owns the phase
// choices, so closing and reopening the outer run does not reset them").
//
// The zero Tree is not usable; construct one with NewTree. A renderer remount
// reconstructs every initial choice from durable facts, which is why the state
// lives here and not in the data.
type Tree struct {
	run      Run
	runState DisclosureState
	phases   map[string]DisclosureState
}

// NewTree returns the tree of one projected run with every initial choice
// derived from its facts (WorkflowRunPanel.tsx:360-363).
func NewTree(run Run) *Tree {
	tree := &Tree{run: run, phases: make(map[string]DisclosureState, len(run.Phases))}
	facts := make([]DisclosureFacts, 0, len(run.Phases))
	for _, phase := range run.Phases {
		phaseFacts := PhaseFacts(phase)
		tree.phases[phase.Key] = InitialDisclosure(phaseFacts)
		facts = append(facts, phaseFacts)
	}
	tree.runState = InitialDisclosure(RunFacts(run.Status, facts))
	return tree
}

// Run returns the projected data this tree renders.
func (t *Tree) Run() Run { return t.run }

// RunDisclosure returns the run level's disclosure state.
func (t *Tree) RunDisclosure() DisclosureState { return t.runState }

// PhaseDisclosure returns one phase's disclosure state and whether the phase is
// still part of the current projection.
func (t *Tree) PhaseDisclosure(key string) (DisclosureState, bool) {
	state, ok := t.phases[key]
	return state, ok
}

// SetRun replaces the projected data while keeping the user's choices; the next
// Advance reconciles them with the new facts. The host calls it whenever the
// durable node data changes.
func (t *Tree) SetRun(run Run) {
	t.run = run
}

// Advance reconciles the disclosure choices with the current data
// (WorkflowRunPanel.tsx:373-400).
//
// Unchanged facts keep the choice. A new phase initializes before it becomes
// interactive. A phase that started a new clean activity cycle opens the outer
// run once, so a complete cycle arriving in one update stays visible even
// though the phase itself folds.
func (t *Tree) Advance(focus Focus) {
	facts := make([]DisclosureFacts, 0, len(t.run.Phases))
	phases := make(map[string]DisclosureState, len(t.run.Phases))
	// A phase that vanished from the projection is a change even when the
	// count still matches (WorkflowRunPanel.tsx:376 compares sizes only).
	changed := len(t.phases) != len(t.run.Phases)
	phaseStartedCycle := false
	for _, phase := range t.run.Phases {
		phaseFacts := PhaseFacts(phase)
		facts = append(facts, phaseFacts)
		previous, exists := t.phases[phase.Key]
		var next DisclosureState
		if !exists {
			next = InitialDisclosure(phaseFacts)
			changed = true
		} else {
			next = AdvanceDisclosure(previous, phaseFacts, focus.focusWithin(phase.Key))
			if next != previous {
				changed = true
			}
			if previous.Mode == ModeClean &&
				(phaseFacts.Mode != ModeClean || phaseFacts.ActivityCount != previous.ActivityCount) {
				phaseStartedCycle = true
			}
		}
		phases[phase.Key] = next
	}
	if len(phases) != len(t.phases) {
		changed = true
	}
	if !changed {
		// A phase replaced by another at the same count still changes the tree.
		for key := range t.phases {
			if _, ok := phases[key]; !ok {
				changed = true
				break
			}
		}
	}
	runFacts := RunFacts(t.run.Status, facts)
	run := AdvanceDisclosure(t.runState, runFacts, focus.Run)
	if phaseStartedCycle && runFacts.Mode != ModeClean && !run.Open {
		run.Open = true
		run.PendingCleanCollapse = false
	}
	if run != t.runState || changed {
		t.runState = run
		t.phases = phases
	}
}

// ToggleRun flips the run's disclosure choice and clears any deferred close
// (WorkflowRunPanel.tsx:402-411).
func (t *Tree) ToggleRun() {
	t.runState.Open = !t.runState.Open
	t.runState.PendingCleanCollapse = false
}

// TogglePhase flips one phase's disclosure choice. An unknown key (a row from a
// previous projection) is ignored: rows are drawn from VisibleRows, so a live
// panel never passes one.
func (t *Tree) TogglePhase(key string) {
	phase, ok := t.phases[key]
	if !ok {
		return
	}
	phase.Open = !phase.Open
	phase.PendingCleanCollapse = false
	t.phases[key] = phase
}

// SettleRunBlur settles a deferred run close once focus left the run content
// (WorkflowRunPanel.tsx:424-430).
func (t *Tree) SettleRunBlur() {
	t.runState = CollapsePending(t.runState)
}

// SettlePhaseBlur settles a deferred phase close once focus left that phase's
// content (WorkflowRunPanel.tsx:431-441).
func (t *Tree) SettlePhaseBlur(key string) {
	phase, ok := t.phases[key]
	if !ok {
		return
	}
	next := CollapsePending(phase)
	if next == phase {
		return
	}
	t.phases[key] = next
}

// VisibleRows flattens the execution tree into the rows a renderer draws,
// applying the panel's disclosure choices
// (WorkflowRunPanel.tsx:443-488).
//
// The run header is always visible. An open run shows its phase headers, or the
// empty line when it started no members. An open phase shows its member rows.
// The returned slice is a fresh copy; the caller may keep it.
func (t *Tree) VisibleRows(copy Copy) []Row {
	rows := make([]Row, 0, 1+len(t.run.Phases))
	runTail := copy.StatusLabel(t.run.Status)
	rows = append(rows, Row{
		Kind:   RowRun,
		Title:  copy.RunTitleText(t.run.Name),
		Count:  copy.MemberCount(countRunMembers(t.run)),
		Tail:   runTail,
		Status: t.run.Status,
		Open:   t.runState.Open,
	})
	if !t.runState.Open {
		return rows
	}
	if len(t.run.Phases) == 0 {
		rows = append(rows, Row{Kind: RowEmpty, Title: copy.RunEmpty})
		return rows
	}
	for _, phase := range t.run.Phases {
		state := t.phases[phase.Key]
		rows = append(rows, Row{
			Kind:   RowPhase,
			Key:    phase.Key,
			Title:  copy.PhaseLabel(phase.Phase),
			Count:  copy.MemberCount(len(phase.Members)),
			Tail:   PhaseStatusSummary(phase.Members, copy),
			Status: phaseStatus(phase.Members),
			Open:   state.Open,
		})
		if !state.Open {
			continue
		}
		for _, member := range phase.Members {
			rows = append(rows, Row{
				Kind:    RowMember,
				Key:     phase.Key,
				Seq:     member.Seq,
				ChildID: member.ChildID,
				Title:   copy.MemberLabel(member.Label),
				Tail:    copy.StatusLabel(member.Status),
				Status:  member.Status,
			})
		}
	}
	return rows
}

// countRunMembers counts the members the run header summarizes: the run facts'
// activity count, which is every member that started
// (WorkflowRunPanel.tsx:359).
func countRunMembers(run Run) int {
	count := 0
	for _, phase := range run.Phases {
		count += len(phase.Members)
	}
	return count
}

// phaseStatus is the semantic status of one phase, used for the dot state and
// for the row's data attributes: abnormal when any member is, running when any
// is, otherwise completed (WorkflowRunPanel.tsx:99-104).
func phaseStatus(members []Member) Status {
	status := StatusCompleted
	for _, member := range members {
		if Abnormal(member.Status) {
			return member.Status
		}
		if member.Status == StatusRunning {
			status = StatusRunning
		}
	}
	return status
}

// PhaseStatusSummary is the aggregate status text of one phase header
// (WorkflowRunPanel.tsx:170-181).
//
// The active statuses (running, failed, cancelled, interrupted) are counted in
// that order and joined with " · ". A phase with none of them shows its
// completed count; a phase that also has completed members next to an
// interruption prepends that completed count, so attention stays visible.
func PhaseStatusSummary(members []Member, copy Copy) string {
	counts := map[Status]int{}
	for _, member := range members {
		counts[member.Status]++
	}
	active := make([]Status, 0, 4)
	for _, status := range []Status{StatusRunning, StatusFailed, StatusCancelled, StatusInterrupted} {
		if counts[status] > 0 {
			active = append(active, status)
		}
	}
	if len(active) == 0 {
		return copy.StatusCountLabel(StatusCompleted, counts[StatusCompleted])
	}
	visible := active
	if counts[StatusInterrupted] > 0 && counts[StatusCompleted] > 0 {
		visible = append([]Status{StatusCompleted}, active...)
	}
	summary := copy.StatusCountLabel(visible[0], counts[visible[0]])
	for _, status := range visible[1:] {
		summary += " · " + copy.StatusCountLabel(status, counts[status])
	}
	return summary
}
