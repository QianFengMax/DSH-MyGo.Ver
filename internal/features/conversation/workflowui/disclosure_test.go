package workflowui

import (
	"strings"
	"testing"
)

// memberOf builds one member row payload.
func memberOf(seq int, label string, status Status) Member {
	return Member{Seq: seq, Label: label, ChildID: "child-" + label, Status: status}
}

// runningRun is the fixture the official disclosure specs start from: one
// unphased phase with one running member.
func runningRun() Run {
	return Run{
		Name:   "audit",
		Status: StatusRunning,
		Phases: []Phase{{
			Key:     "missing",
			Members: []Member{memberOf(1, "worker", StatusRunning)},
		}},
	}
}

// statusesOf lists the row statuses in draw order.
func statusesOf(rows []Row) []Status {
	statuses := make([]Status, 0, len(rows))
	for _, row := range rows {
		statuses = append(statuses, row.Status)
	}
	return statuses
}

// TestPhaseFactsGroupsAttention covers WorkflowRunPanel.tsx:99-104.
func TestPhaseFactsGroupsAttention(t *testing.T) {
	cases := []struct {
		members []Member
		mode    DisclosureMode
		count   int
	}{
		{nil, ModeClean, 0},
		{[]Member{memberOf(1, "a", StatusCompleted)}, ModeClean, 1},
		{[]Member{memberOf(1, "a", StatusRunning)}, ModeRunning, 1},
		{[]Member{memberOf(1, "a", StatusCompleted), memberOf(2, "b", StatusRunning)}, ModeRunning, 2},
		{[]Member{memberOf(1, "a", StatusRunning), memberOf(2, "b", StatusFailed)}, ModeAbnormal, 2},
		{[]Member{memberOf(1, "a", StatusInterrupted)}, ModeAbnormal, 1},
		{[]Member{memberOf(1, "a", StatusCancelled)}, ModeAbnormal, 1},
	}
	for _, test := range cases {
		facts := PhaseFacts(Phase{Members: test.members})
		if facts.Mode != test.mode || facts.ActivityCount != test.count {
			t.Errorf("PhaseFacts(%d members) = %+v, want %q/%d", len(test.members), facts, test.mode, test.count)
		}
	}
}

// TestRunFactsAggregatesLevels covers WorkflowRunPanel.tsx:106-117.
func TestRunFactsAggregatesLevels(t *testing.T) {
	clean := DisclosureFacts{Mode: ModeClean, ActivityCount: 2}
	running := DisclosureFacts{Mode: ModeRunning, ActivityCount: 1}
	abnormal := DisclosureFacts{Mode: ModeAbnormal, ActivityCount: 1}
	cases := []struct {
		status Status
		phases []DisclosureFacts
		mode   DisclosureMode
		count  int
	}{
		{StatusCompleted, nil, ModeClean, 0},
		{StatusRunning, []DisclosureFacts{clean}, ModeRunning, 2},
		{StatusCompleted, []DisclosureFacts{clean, running}, ModeRunning, 3},
		{StatusCompleted, []DisclosureFacts{clean, abnormal}, ModeAbnormal, 3},
		{StatusFailed, []DisclosureFacts{clean}, ModeAbnormal, 2},
		{StatusInterrupted, nil, ModeAbnormal, 0},
		{StatusCancelled, nil, ModeAbnormal, 0},
	}
	for _, test := range cases {
		facts := RunFacts(test.status, test.phases)
		if facts.Mode != test.mode || facts.ActivityCount != test.count {
			t.Errorf("RunFacts(%q) = %+v, want %q/%d", test.status, facts, test.mode, test.count)
		}
	}
}

// TestInitialDisclosureOpensNonCleanLevels covers WorkflowRunPanel.tsx:119-121.
func TestInitialDisclosureOpensNonCleanLevels(t *testing.T) {
	for _, test := range []struct {
		mode DisclosureMode
		open bool
	}{
		{ModeClean, false},
		{ModeRunning, true},
		{ModeAbnormal, true},
	} {
		state := InitialDisclosure(DisclosureFacts{Mode: test.mode})
		if state.Open != test.open || state.PendingCleanCollapse {
			t.Errorf("InitialDisclosure(%q) = %+v, want open %v", test.mode, state, test.open)
		}
	}
}

// TestAdvanceDisclosureFoldsEdges covers the state machine of
// WorkflowRunPanel.tsx:123-141 case by case.
func TestAdvanceDisclosureFoldsEdges(t *testing.T) {
	running := DisclosureFacts{Mode: ModeRunning, ActivityCount: 1}
	runningTwo := DisclosureFacts{Mode: ModeRunning, ActivityCount: 2}
	clean := DisclosureFacts{Mode: ModeClean, ActivityCount: 1}
	abnormal := DisclosureFacts{Mode: ModeAbnormal, ActivityCount: 1}
	abnormalTwo := DisclosureFacts{Mode: ModeAbnormal, ActivityCount: 2}
	cases := []struct {
		name        string
		current     DisclosureState
		facts       DisclosureFacts
		focusWithin bool
		want        DisclosureState
	}{
		{
			name:    "unchanged facts keep the manual choice",
			current: DisclosureState{DisclosureFacts: running, Open: false},
			facts:   running,
			want:    DisclosureState{DisclosureFacts: running, Open: false},
		},
		{
			name:        "unchanged facts keep a deferred close while focus stays inside",
			current:     DisclosureState{DisclosureFacts: clean, Open: true, PendingCleanCollapse: true},
			facts:       clean,
			focusWithin: true,
			want:        DisclosureState{DisclosureFacts: clean, Open: true, PendingCleanCollapse: true},
		},
		{
			name:    "unchanged facts settle a deferred close once focus left",
			current: DisclosureState{DisclosureFacts: clean, Open: true, PendingCleanCollapse: true},
			facts:   clean,
			want:    DisclosureState{DisclosureFacts: clean, Open: false},
		},
		{
			name:    "a normal completion closes once",
			current: DisclosureState{DisclosureFacts: running, Open: true},
			facts:   clean,
			want:    DisclosureState{DisclosureFacts: clean, Open: false},
		},
		{
			name:        "a normal completion defers while focus stays inside",
			current:     DisclosureState{DisclosureFacts: running, Open: true},
			facts:       clean,
			focusWithin: true,
			want:        DisclosureState{DisclosureFacts: clean, Open: true, PendingCleanCollapse: true},
		},
		{
			name:    "a closed level stays closed on completion",
			current: DisclosureState{DisclosureFacts: running, Open: false},
			facts:   clean,
			want:    DisclosureState{DisclosureFacts: clean, Open: false},
		},
		{
			name:    "a fresh clean cycle reopens",
			current: DisclosureState{DisclosureFacts: clean, Open: false},
			facts:   running,
			want:    DisclosureState{DisclosureFacts: running, Open: true},
		},
		{
			name:    "the first abnormal edge opens once",
			current: DisclosureState{DisclosureFacts: running, Open: false},
			facts:   abnormal,
			want:    DisclosureState{DisclosureFacts: abnormal, Open: true},
		},
		{
			name:    "a later abnormal update keeps the manual choice",
			current: DisclosureState{DisclosureFacts: abnormal, Open: false},
			facts:   abnormalTwo,
			want:    DisclosureState{DisclosureFacts: abnormalTwo, Open: false},
		},
		{
			name:    "an ordinary update keeps an open level open",
			current: DisclosureState{DisclosureFacts: running, Open: true},
			facts:   runningTwo,
			want:    DisclosureState{DisclosureFacts: runningTwo, Open: true},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := AdvanceDisclosure(test.current, test.facts, test.focusWithin)
			if got != test.want {
				t.Fatalf("AdvanceDisclosure = %+v, want %+v", got, test.want)
			}
		})
	}
}

// TestCollapsePendingSettlesOnlyDeferredCloses covers
// WorkflowRunPanel.tsx:148-151.
func TestCollapsePendingSettlesOnlyDeferredCloses(t *testing.T) {
	open := DisclosureState{Open: true}
	if got := CollapsePending(open); got != open {
		t.Fatalf("CollapsePending(%+v) = %+v, want unchanged", open, got)
	}
	deferred := DisclosureState{Open: true, PendingCleanCollapse: true}
	got := CollapsePending(deferred)
	if got.Open || got.PendingCleanCollapse {
		t.Fatalf("CollapsePending(%+v) = %+v, want closed", deferred, got)
	}
}

// TestTreeStartsWithFactsAndFlattens covers WorkflowRunPanel.tsx:360-363 and
// :413-488: a running tree shows run, phase and member rows, and a closed level
// hides its children.
func TestTreeStartsWithFactsAndFlattens(t *testing.T) {
	copy := CopyZH()
	tree := NewTree(runningRun())
	rows := tree.VisibleRows(copy)
	if len(rows) != 3 {
		t.Fatalf("rows = %d (%+v), want run, phase, member", len(rows), rows)
	}
	if rows[0].Kind != RowRun || !rows[0].Open || rows[0].Title != "audit" || rows[0].Count != "1 个成员" ||
		rows[0].Tail != "运行中" {
		t.Fatalf("run row = %+v", rows[0])
	}
	if rows[1].Kind != RowPhase || rows[1].Title != "未分阶段" || rows[1].Tail != "运行中 1" {
		t.Fatalf("phase row = %+v", rows[1])
	}
	if rows[2].Kind != RowMember || rows[2].Title != "worker" || rows[2].Tail != "运行中" ||
		rows[2].Seq != 1 || rows[2].ChildID != "child-worker" {
		t.Fatalf("member row = %+v", rows[2])
	}

	tree.TogglePhase("missing")
	if rows := tree.VisibleRows(copy); len(rows) != 2 || rows[1].Open {
		t.Fatalf("after closing the phase rows = %+v", rows)
	}
	tree.TogglePhase("missing")
	tree.ToggleRun()
	rows = tree.VisibleRows(copy)
	if len(rows) != 1 {
		t.Fatalf("after closing the run rows = %d, want the header only", len(rows))
	}
	tree.ToggleRun()
	tree.TogglePhase("unknown")
	if got := len(tree.VisibleRows(copy)); got != 3 {
		t.Fatalf("an unknown phase key changed the rows: %d", got)
	}
}

// TestTreeShowsEmptyLineForAMemberlessRun covers WorkflowRunPanel.tsx:461-462.
func TestTreeShowsEmptyLineForAMemberlessRun(t *testing.T) {
	tree := NewTree(Run{Name: "empty", Status: StatusRunning})
	rows := tree.VisibleRows(CopyZH())
	if len(rows) != 2 || rows[1].Kind != RowEmpty || rows[1].Title != "没有启动成员" {
		t.Fatalf("rows = %+v, want the run header and the empty line", rows)
	}
	tree.ToggleRun()
	if rows := tree.VisibleRows(CopyZH()); len(rows) != 1 {
		t.Fatalf("a closed empty run rows = %+v, want the header only", rows)
	}
}

// TestTreeAdvanceFoldsCompletion covers WorkflowRunPanel.tsx:426-447: a normal
// completion folds each level once, keeps the manual reopen, and folds again when
// the run itself settles.
func TestTreeAdvanceFoldsCompletion(t *testing.T) {
	copy := CopyZH()
	tree := NewTree(runningRun())
	tree.TogglePhase("missing")
	tree.TogglePhase("missing") // a manual reopen before completion
	if rows := tree.VisibleRows(copy); len(rows) != 3 {
		t.Fatalf("manual reopen rows = %d, want 3", len(rows))
	}
	completed := runningRun()
	completed.Phases[0].Members[0].Status = StatusCompleted
	tree.SetRun(completed)
	tree.Advance(Focus{})
	rows := tree.VisibleRows(copy)
	if len(rows) != 2 || rows[1].Open {
		t.Fatalf("completed phase rows = %+v, want a closed phase", rows)
	}
	if rows[0].Tail != "运行中" {
		t.Fatalf("run tail = %q, want the still-running run", rows[0].Tail)
	}
	tree.TogglePhase("missing")
	if rows := tree.VisibleRows(copy); len(rows) != 3 {
		t.Fatalf("manual reopen after completion rows = %d, want 3", len(rows))
	}

	settled := completed
	settled.Status = StatusCompleted
	tree.SetRun(settled)
	tree.Advance(Focus{})
	rows = tree.VisibleRows(copy)
	if len(rows) != 1 || rows[0].Open || rows[0].Tail != "已完成" {
		t.Fatalf("settled run rows = %+v, want the closed header only", rows)
	}
}

// TestTreeAdvanceDefersCollapseWhileFocused covers
// WorkflowRunPanel.tsx:135-138 and :696-765: a phase completion waits for focus
// to leave, then settles without a second data change.
func TestTreeAdvanceDefersCollapseWhileFocused(t *testing.T) {
	copy := CopyZH()
	tree := NewTree(runningRun())
	completed := runningRun()
	completed.Phases[0].Members[0].Status = StatusCompleted
	tree.SetRun(completed)
	tree.Advance(Focus{Phases: map[string]bool{"missing": true}})
	rows := tree.VisibleRows(copy)
	if len(rows) != 3 || !rows[1].Open {
		t.Fatalf("focused completion rows = %+v, want both levels still open", rows)
	}
	if state, _ := tree.PhaseDisclosure("missing"); !state.PendingCleanCollapse {
		t.Fatalf("phase state = %+v, want a pending close", state)
	}
	// The run is still running, so its own facts did not change and it keeps its
	// choice; the deferred phase close is what focus is holding.
	if state := tree.RunDisclosure(); !state.Open {
		t.Fatalf("run state = %+v, want the run still open", state)
	}
	// Focus leaves the content; the same facts now settle the deferred close.
	tree.Advance(Focus{})
	rows = tree.VisibleRows(copy)
	if len(rows) != 2 || rows[1].Open {
		t.Fatalf("settled rows = %+v, want the closed phase", rows)
	}
	if state, _ := tree.PhaseDisclosure("missing"); state.PendingCleanCollapse {
		t.Fatalf("phase state = %+v, want the pending close cleared", state)
	}

	// A run-level completion while focus stays inside defers the run's close too.
	settled := completed
	settled.Status = StatusCompleted
	tree.SetRun(settled)
	tree.Advance(Focus{Run: true})
	if state := tree.RunDisclosure(); !state.Open || !state.PendingCleanCollapse {
		t.Fatalf("run state = %+v, want a deferred close", state)
	}
	tree.Advance(Focus{})
	if state := tree.RunDisclosure(); state.Open || state.PendingCleanCollapse {
		t.Fatalf("run state = %+v, want the deferred close settled", state)
	}
}

// TestTreeAdvanceSettlesDeferredCloseByBlur covers
// WorkflowRunPanel.tsx:424-441: a host that drives blur explicitly closes the
// deferred levels without waiting for the next fact change.
func TestTreeAdvanceSettlesDeferredCloseByBlur(t *testing.T) {
	copy := CopyZH()
	tree := NewTree(runningRun())
	completed := runningRun()
	completed.Phases[0].Members[0].Status = StatusCompleted
	tree.SetRun(completed)
	tree.Advance(Focus{Phases: map[string]bool{"missing": true}})
	tree.SettlePhaseBlur("missing")
	tree.SettleRunBlur()
	rows := tree.VisibleRows(copy)
	if len(rows) != 2 || rows[1].Open {
		t.Fatalf("rows after blur = %+v, want a closed phase", rows)
	}
	if state, _ := tree.PhaseDisclosure("missing"); state.PendingCleanCollapse {
		t.Fatalf("phase state = %+v, want the pending close cleared", state)
	}
}

// TestTreeAdvanceReopensForANewCleanCycle covers WorkflowRunPanel.tsx:385-397 and
// :502-538: a complete cycle arriving in one clean update folds the phase but
// opens the outer run once.
func TestTreeAdvanceReopensForANewCleanCycle(t *testing.T) {
	copy := CopyZH()
	first := Member{Seq: 1, Label: "first", ChildID: "child-1", Status: StatusCompleted}
	run := Run{Name: "phase-cycle", Status: StatusRunning, Phases: []Phase{{Key: "missing", Members: []Member{first}}}}
	tree := NewTree(run)
	tree.ToggleRun() // the user closed the outer run
	if rows := tree.VisibleRows(copy); len(rows) != 1 {
		t.Fatalf("closed run rows = %d, want 1", len(rows))
	}
	second := Member{Seq: 2, Label: "second", ChildID: "child-2", Status: StatusCompleted}
	renewed := run
	renewed.Phases = []Phase{{Key: "missing", Members: []Member{first, second}}}
	tree.SetRun(renewed)
	tree.Advance(Focus{})
	rows := tree.VisibleRows(copy)
	if len(rows) != 2 || !rows[0].Open || rows[1].Open {
		t.Fatalf("rows = %+v, want the run open showing a folded phase", rows)
	}
	if rows[0].Count != "2 个成员" {
		t.Fatalf("run count = %q, want the updated summary", rows[0].Count)
	}
}

// TestTreeAdvanceUnfoldsANewPhase covers WorkflowRunPanel.tsx:540-560: a phase
// first observed in a running run initializes open before it is interactive.
func TestTreeAdvanceUnfoldsANewPhase(t *testing.T) {
	copy := CopyZH()
	run := Run{Name: "dynamic", Status: StatusRunning, Phases: []Phase{
		{Key: "research", Phase: phaseOf("Research"), Members: []Member{memberOf(1, "worker", StatusRunning)}},
	}}
	tree := NewTree(run)
	build := Phase{Key: "value:5:Build", Phase: phaseOf("Build"), Members: []Member{{
		Seq: 2, Label: "builder", ChildID: "child-2", Status: StatusRunning,
	}}}
	next := run
	next.Phases = append(append([]Phase(nil), run.Phases...), build)
	tree.SetRun(next)
	tree.Advance(Focus{})
	rows := tree.VisibleRows(copy)
	found := false
	for _, row := range rows {
		if row.Kind == RowPhase && row.Title == "Build" {
			found = true
			if !row.Open {
				t.Fatalf("Build row = %+v, want open", row)
			}
		}
	}
	if !found {
		t.Fatalf("rows = %+v, want the new Build phase", rows)
	}
	tree.TogglePhase(build.Key)
	if state, _ := tree.PhaseDisclosure(build.Key); state.Open {
		t.Fatalf("Build state = %+v, want the manual close", state)
	}
}

// TestTreeAdvanceDropsVanishedPhases checks that the phase map follows the
// projection instead of accumulating history.
func TestTreeAdvanceDropsVanishedPhases(t *testing.T) {
	tree := NewTree(Run{Name: "audit", Status: StatusRunning, Phases: []Phase{
		{Key: "a", Phase: phaseOf("A"), Members: []Member{memberOf(1, "one", StatusRunning)}},
		{Key: "value:1:b", Phase: phaseOf("B"), Members: []Member{memberOf(2, "two", StatusRunning)}},
	}})
	if _, ok := tree.PhaseDisclosure("a"); !ok {
		t.Fatal("phase a missing before the change")
	}
	tree.SetRun(Run{Name: "audit", Status: StatusRunning, Phases: []Phase{
		{Key: "value:1:b", Phase: phaseOf("B"), Members: []Member{memberOf(2, "two", StatusRunning)}},
	}})
	tree.Advance(Focus{})
	if _, ok := tree.PhaseDisclosure("a"); ok {
		t.Fatal("phase a survived the projection change")
	}
	if state, ok := tree.PhaseDisclosure("value:1:b"); !ok || !state.Open {
		t.Fatalf("phase b = %+v/%v, want an open phase", state, ok)
	}
}

// TestTreeVisibleRowsAttributesRunStatuses covers the panel's status attributes
// (WorkflowRunPanel.tsx:444-451) and the phase summary (:170-181).
func TestTreeVisibleRowsAttributesRunStatuses(t *testing.T) {
	run := Run{Name: "repo-audit", Status: StatusFailed, Phases: []Phase{{
		Key: "missing",
		Members: []Member{
			memberOf(1, "failed", StatusFailed),
			memberOf(2, "cancelled", StatusCancelled),
		},
	}}}
	rows := NewTree(run).VisibleRows(CopyZH())
	if rows[0].Status != StatusFailed || rows[1].Tail != "失败 1 · 已取消 1" {
		t.Fatalf("rows = %+v", rows)
	}
	if got := statusesOf(rows); len(got) != 4 || got[2] != StatusFailed || got[3] != StatusCancelled {
		t.Fatalf("statuses = %v", got)
	}

	interrupted := Run{Name: "repo-audit", Status: StatusInterrupted, Phases: []Phase{{
		Key: "missing",
		Members: []Member{
			memberOf(1, "done", StatusCompleted),
			memberOf(2, "interrupted", StatusInterrupted),
		},
	}}}
	rows = NewTree(interrupted).VisibleRows(CopyZH())
	if rows[1].Tail != "已完成 1 · 已中断 1" {
		t.Fatalf("interrupted summary = %q, want 已完成 1 · 已中断 1", rows[1].Tail)
	}
}

// TestPhaseStatusSummary covers every branch of the aggregate text
// (WorkflowRunPanel.tsx:170-181).
func TestPhaseStatusSummary(t *testing.T) {
	copy := CopyZH()
	cases := []struct {
		members []Member
		want    string
	}{
		{nil, "已完成 0"},
		{[]Member{memberOf(1, "a", StatusCompleted)}, "已完成 1"},
		{[]Member{memberOf(1, "a", StatusRunning), memberOf(2, "b", StatusRunning)}, "运行中 2"},
		{[]Member{memberOf(1, "a", StatusRunning), memberOf(2, "b", StatusFailed)}, "运行中 1 · 失败 1"},
		{[]Member{memberOf(1, "a", StatusFailed), memberOf(2, "b", StatusCancelled)}, "失败 1 · 已取消 1"},
		{
			[]Member{memberOf(1, "a", StatusCompleted), memberOf(2, "b", StatusInterrupted)},
			"已完成 1 · 已中断 1",
		},
		{
			[]Member{
				memberOf(1, "a", StatusCompleted), memberOf(2, "b", StatusInterrupted),
				memberOf(3, "c", StatusCompleted),
			},
			"已完成 2 · 已中断 1",
		},
		{
			// A completed count next to a plain failure stays hidden, as upstream.
			[]Member{memberOf(1, "a", StatusCompleted), memberOf(2, "b", StatusFailed)},
			"失败 1",
		},
	}
	for _, test := range cases {
		if got := PhaseStatusSummary(test.members, copy); got != test.want {
			t.Errorf("PhaseStatusSummary(%d members) = %q, want %q", len(test.members), got, test.want)
		}
	}
}

// TestCopyResolvesOfficialDictionaries covers the zh copy the panel renders
// (ui-workflow-run/src/client/locales.ts:7-26).
func TestCopyResolvesOfficialDictionaries(t *testing.T) {
	copy := CopyZH()
	if got := copy.RunTitleText("audit"); got != "audit" {
		t.Errorf("RunTitleText = %q", got)
	}
	if got := copy.MemberCount(1); got != "1 个成员" {
		t.Errorf("MemberCount(1) = %q", got)
	}
	if got := copy.MemberCount(3); got != "3 个成员" {
		t.Errorf("MemberCount(3) = %q", got)
	}
	if got := copy.MemberOpenLabel("worker"); got != "打开 worker" {
		t.Errorf("MemberOpenLabel = %q", got)
	}
	if got := copy.PhaseLabel(nil); got != "未分阶段" {
		t.Errorf("PhaseLabel(nil) = %q", got)
	}
	empty := ""
	if got := copy.PhaseLabel(&empty); got != "空阶段名" {
		t.Errorf("PhaseLabel(empty) = %q", got)
	}
	if got := copy.PhaseLabel(phaseOf("Research")); got != "Research" {
		t.Errorf("PhaseLabel(Research) = %q", got)
	}
	if got := copy.MemberLabel(""); got != "空成员名" {
		t.Errorf("MemberLabel(empty) = %q", got)
	}
	if got := copy.StatusLabel(StatusInterrupted); got != "已中断" {
		t.Errorf("StatusLabel(interrupted) = %q", got)
	}
	if got := copy.StatusCountLabel(StatusCancelled, 2); got != "已取消 2" {
		t.Errorf("StatusCountLabel(cancelled, 2) = %q", got)
	}
	english := CopyEN()
	if got := english.MemberCount(1); got != "1 member" {
		t.Errorf("English MemberCount(1) = %q", got)
	}
	if got := english.MemberCount(2); got != "2 members" {
		t.Errorf("English MemberCount(2) = %q", got)
	}
}

// fakeSessions is a test Sessions face.
type fakeSessions struct {
	children map[string]ChildSession
	subagent map[string]Subagent
	statuses map[string]bool
}

// Child implements Sessions.
func (f fakeSessions) Child(id string) (ChildSession, bool) {
	child, ok := f.children[id]
	return child, ok
}

// Subagent implements Sessions.
func (f fakeSessions) Subagent(childID string) (Subagent, bool) {
	identity, ok := f.subagent[childID]
	return identity, ok
}

// Running implements Sessions.
func (f fakeSessions) Running(sessionID string, fallback bool) bool {
	if running, ok := f.statuses[sessionID]; ok {
		return running
	}
	return fallback
}

// TestNavigableMembers covers WorkflowRunPanel.tsx:185-204: a row opens its child
// only while both member and child are running, the child belongs to this
// Session, and its subagent identity is available.
func TestNavigableMembers(t *testing.T) {
	running := Run{Status: StatusRunning, Phases: []Phase{{Key: "missing", Members: []Member{
		{Seq: 1, Label: "worker", ChildID: "child-1", Status: StatusRunning},
	}}}}
	base := fakeSessions{
		children: map[string]ChildSession{
			"child-1": {ID: "child-1", ParentID: "parent", Running: true},
		},
		subagent: map[string]Subagent{"child-1": {Mode: "one-shot"}},
	}
	if got := NavigableMembers(running, base, "parent"); got["child-1"] != "one-shot" {
		t.Fatalf("navigable = %v, want child-1 one-shot", got)
	}
	if got := NavigableMembers(running, nil, "parent"); len(got) != 0 {
		t.Fatalf("nil sessions navigable = %v", got)
	}

	cases := []struct {
		name     string
		run      Run
		sessions fakeSessions
	}{
		{
			name:     "wrong parent",
			run:      running,
			sessions: fakeSessions{children: map[string]ChildSession{"child-1": {ID: "child-1", ParentID: "other", Running: true}}, subagent: base.subagent},
		},
		{
			name:     "identity absent",
			run:      running,
			sessions: fakeSessions{children: base.children},
		},
		{
			name: "identity invalid",
			run:  running,
			sessions: fakeSessions{
				children: base.children,
				subagent: map[string]Subagent{"child-1": {}},
			},
		},
		{
			name: "external execution",
			run:  running,
			sessions: fakeSessions{
				children: map[string]ChildSession{
					"parent": {ID: "parent", Running: true},
				},
				subagent: base.subagent,
			},
		},
		{
			name: "child inactive",
			run:  running,
			sessions: fakeSessions{
				children: map[string]ChildSession{"child-1": {ID: "child-1", ParentID: "parent", Running: false}},
				subagent: base.subagent,
			},
		},
		{
			name: "member terminal",
			run: Run{Status: StatusRunning, Phases: []Phase{{Key: "missing", Members: []Member{
				{Seq: 1, Label: "worker", ChildID: "child-1", Status: StatusCompleted},
			}}}},
			sessions: base,
		},
	}
	for _, test := range cases {
		if got := NavigableMembers(test.run, test.sessions, "parent"); len(got) != 0 {
			t.Errorf("%s: navigable = %v, want none", test.name, got)
		}
	}

	// The unified status overrides the Session summary's flag.
	observed := base
	observed.statuses = map[string]bool{"child-1": true}
	inactiveSummary := inactiveSummarySessions()
	if got := NavigableMembers(running, observed, "parent"); got["child-1"] != "one-shot" {
		t.Fatalf("observed running navigable = %v, want the status override", got)
	}
	observed.statuses = map[string]bool{"child-1": false}
	if got := NavigableMembers(running, observed, "parent"); len(got) != 0 {
		t.Fatalf("observed inactive navigable = %v, want none", got)
	}
	if got := NavigableMembers(running, inactiveSummary, "parent"); len(got) != 0 {
		t.Fatalf("inactive summary navigable = %v, want none", got)
	}
}

// inactiveSummarySessions is a Sessions face whose child summary says stopped and
// whose status snapshot has no entry, so the fallback decides.
func inactiveSummarySessions() fakeSessions {
	return fakeSessions{
		children: map[string]ChildSession{"child-1": {ID: "child-1", ParentID: "parent", Running: false}},
		subagent: map[string]Subagent{"child-1": {Mode: "one-shot"}},
	}
}

// TestTreeRunsFieldRoundTrip checks the accessor the renderer reads.
func TestTreeRunsFieldRoundTrip(t *testing.T) {
	run := runningRun()
	tree := NewTree(run)
	if tree.Run().Name != run.Name {
		t.Fatalf("Run() = %+v", tree.Run())
	}
	next := run
	next.Name = "renamed"
	tree.SetRun(next)
	tree.Advance(Focus{})
	if tree.Run().Name != "renamed" {
		t.Fatalf("Run() after SetRun = %+v", tree.Run())
	}
	if !strings.Contains(tree.VisibleRows(CopyZH())[0].Title, "renamed") {
		t.Fatalf("row title = %q", tree.VisibleRows(CopyZH())[0].Title)
	}
}
