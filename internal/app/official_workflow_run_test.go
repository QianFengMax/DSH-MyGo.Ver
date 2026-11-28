package app

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo/ui"
)

func workflowPhaseString(value string) *string { return &value }

// TestWorkflowRunPhaseSummaryFollowsOfficialRules checks
// WorkflowRunPanel.tsx:170-181: active statuses joined by " · ", the completed
// count when nothing is active, and the completed count joining an interruption.
func TestWorkflowRunPhaseSummaryFollowsOfficialRules(t *testing.T) {
	var ctx *ui.Context
	view := ui.NewTester(func(c *ui.Context) { ctx = c; c.SetTheme(workbenchTheme) }, 300, 200)
	view.Frame()
	cases := []struct {
		name    string
		members []workflowRunMember
		want    string
	}{
		{"all completed", []workflowRunMember{{Status: workflowStatusCompleted}, {Status: workflowStatusCompleted}}, "已完成 2"},
		{"running and failed", []workflowRunMember{{Status: workflowStatusRunning}, {Status: workflowStatusFailed}}, "运行中 1 · 失败 1"},
		{"interrupted with completions", []workflowRunMember{
			{Status: workflowStatusInterrupted}, {Status: workflowStatusCompleted}}, "已完成 1 · 已中断 1"},
		{"cancelled", []workflowRunMember{{Status: workflowStatusCancelled}}, "已取消 1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := workflowRunPhaseSummary(ctx, tc.members); got != tc.want {
				t.Fatalf("phase summary = %q; want %q", got, tc.want)
			}
		})
	}
	if got := workflowRunMemberCount(ctx, 1); got != "1 个成员" {
		t.Fatalf("member count = %q; want the zh dictionary copy", got)
	}
	if got := workflowRunMemberCount(ctx, 2); got != "2 个成员" {
		t.Fatalf("member count = %q; want the zh dictionary copy", got)
	}
}

// TestWorkflowRunDisclosureFollowsStatus checks WorkflowRunPanel.tsx:106-121:
// an abnormal or running run and phase start open, a clean one starts closed.
func TestWorkflowRunDisclosureFollowsStatus(t *testing.T) {
	run := workflowRunData{ID: "r1", Name: "审查", Status: workflowStatusCompleted, Phases: []workflowRunPhase{
		{Key: "phase:1", Phase: workflowPhaseString("分析"), Members: []workflowRunMember{{Label: "a", Status: workflowStatusCompleted}}},
	}}
	if got := workflowRunMode(run); got != workflowDisclosureClean {
		t.Fatalf("clean run mode = %q", got)
	}
	run.Status = workflowStatusRunning
	if got := workflowRunMode(run); got != workflowDisclosureRunning {
		t.Fatalf("running run mode = %q", got)
	}
	run.Phases[0].Members[0].Status = workflowStatusFailed
	if got := workflowRunMode(run); got != workflowDisclosureAbnormal {
		t.Fatalf("phase failure did not make the run abnormal: %q", got)
	}
	if got := workflowRunPhaseMode(run.Phases[0]); got != workflowDisclosureAbnormal {
		t.Fatalf("phase mode = %q", got)
	}
}

// TestWorkflowRunPanelRendersNestedRows draws an abnormal run and checks the
// run header, its phases and members, all open because the run is abnormal
// (WorkflowRunPanel.tsx:443-488, :292-348, :245-290).
func TestWorkflowRunPanelRendersNestedRows(t *testing.T) {
	a := &desktop{}
	run := workflowRunData{ID: "r1", Name: "代码审查", Status: workflowStatusFailed, Phases: []workflowRunPhase{
		{Key: "phase:1", Phase: workflowPhaseString("分析"), Members: []workflowRunMember{
			{Label: "阅读入口文件", Status: workflowStatusCompleted},
			{Label: "指出问题", Status: workflowStatusFailed},
		}},
		{Key: "phase:2", Phase: nil, Members: []workflowRunMember{{Label: "", Status: workflowStatusRunning}}},
	}}
	view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.workflowRunPanel(c, run) }, 900, 700)
	view.Frame()
	for _, want := range []string{
		"代码审查", "3 个成员", "失败", // run header
		"分析", "2 个成员", "阅读入口文件", "指出问题", "失败 1", // first phase
		"未分阶段", "空成员名", "运行中 1", // second phase
	} {
		if !view.HasText(want) {
			t.Fatalf("workflow run panel is missing %q: %v", want, view.Texts())
		}
	}
}

// TestWorkflowRunPanelCollapsesCleanRun checks the clean default: only the run
// header shows its name and member count, its phases stay folded.
func TestWorkflowRunPanelCollapsesCleanRun(t *testing.T) {
	a := &desktop{}
	run := workflowRunData{ID: "r2", Name: "整理资料", Status: workflowStatusCompleted, Phases: []workflowRunPhase{
		{Key: "phase:1", Phase: workflowPhaseString("收集"), Members: []workflowRunMember{{Label: "抓取页面", Status: workflowStatusCompleted}}},
	}}
	view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.workflowRunPanel(c, run) }, 900, 700)
	view.Frame()
	if !view.HasText("整理资料") || !view.HasText("1 个成员") {
		t.Fatalf("collapsed run header is missing its copy: %v", view.Texts())
	}
	for _, text := range view.Texts() {
		if strings.Contains(text, "抓取页面") || strings.Contains(text, "收集") {
			t.Fatalf("a clean run opened its phases: %v", view.Texts())
		}
	}
	if err := view.Click("整理资料"); err != nil {
		t.Fatalf("open the run: %v", err)
	}
	view.Frame()
	if !view.HasText("收集") {
		t.Fatalf("opening the run did not reveal its phases: %v", view.Texts())
	}
	// A clean phase stays folded until it is opened too
	// (initialDisclosureState, WorkflowRunPanel.tsx:119-121).
	if err := view.Click("收集"); err != nil {
		t.Fatalf("open the phase: %v", err)
	}
	view.Frame()
	if !view.HasText("抓取页面") {
		t.Fatalf("opening the phase did not reveal its members: %v", view.Texts())
	}
}

// TestWorkflowRunPanelEmptyRun checks t('run.empty') for a run without phases.
func TestWorkflowRunPanelEmptyRun(t *testing.T) {
	a := &desktop{}
	run := workflowRunData{ID: "r3", Name: "空运行", Status: workflowStatusRunning}
	view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.workflowRunPanel(c, run) }, 900, 700)
	view.Frame()
	if !view.HasText("没有启动成员") {
		t.Fatalf("empty run has no official empty copy: %v", view.Texts())
	}
}

func workflowFixtureEvents(t *testing.T) [][]byte {
	t.Helper()
	data, err := os.ReadFile("testdata/workflow-run-events.jsonl")
	if err != nil {
		t.Fatalf("read workflow event fixture: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	events := make([][]byte, 0, len(lines))
	for _, line := range lines {
		events = append(events, []byte(line))
	}
	return events
}

// TestWorkflowRunProjectsDurableFixture checks inspect-history and live follow
// replay with the same Session events and renders the resulting chat node.
func TestWorkflowRunProjectsDurableFixture(t *testing.T) {
	for _, live := range []bool{false, true} {
		name := "history"
		if live {
			name = "follow"
		}
		t.Run(name, func(t *testing.T) {
			var transcript transcript
			for _, raw := range workflowFixtureEvents(t) {
				if !live {
					transcript.applyHistory(dsh.Message{Raw: json.RawMessage(raw)})
					continue
				}
				var event struct {
					Type string
					Seq  int64
				}
				if err := json.Unmarshal(raw, &event); err != nil {
					t.Fatal(err)
				}
				seq := event.Seq
				transcript.applyEvent(dsh.Event{Type: event.Type, Seq: &seq, Raw: json.RawMessage(raw)})
			}
			if len(transcript.rows) != 1 || transcript.rows[0].Kind != "workflow-run" || transcript.rows[0].WorkflowRun == nil {
				t.Fatalf("fixture did not project one workflow chat row: %+v", transcript.rows)
			}
			run := transcript.rows[0].WorkflowRun
			if run.ID != "run-audit-1" || run.Name != "Audit release" || run.Status != workflowStatusFailed || len(run.Phases) != 2 {
				t.Fatalf("wrong run projection: %+v", run)
			}
			if run.Phases[0].Phase == nil || *run.Phases[0].Phase != "Review" || len(run.Phases[0].Members) != 1 || run.Phases[0].Members[0].Status != workflowStatusCompleted {
				t.Fatalf("wrong Review phase: %+v", run.Phases[0])
			}
			if run.Phases[1].Phase != nil || len(run.Phases[1].Members) != 1 || run.Phases[1].Members[0].ChildID != "child-tests-1" || run.Phases[1].Members[0].Status != workflowStatusFailed {
				t.Fatalf("wrong unphased failed member: %+v", run.Phases[1])
			}
			a := &desktop{}
			if got := a.nodeForMessage(transcript.rows[0], false, false).Kind; got != ChatNodeWorkflowRun {
				t.Fatalf("workflow transcript row dispatched as %q", got)
			}
			view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.messageView(c, transcript.rows[0], false) }, 900, 700)
			view.Frame()
			// A failing run opens its abnormal phase; the completed phase stays
			// collapsed until the user opens it (initialDisclosureState).
			for _, want := range []string{"Audit release", "Review", "Check tests", "失败"} {
				if !view.HasText(want) {
					t.Fatalf("workflow chat node missing %q: %v", want, view.Texts())
				}
			}
			if err := view.Click("Review"); err != nil {
				t.Fatalf("open the completed phase: %v", err)
			}
			view.Frame()
			if !view.HasText("Read changelog") {
				t.Fatalf("completed phase did not reveal its member: %v", view.Texts())
			}
		})
	}
}

func TestWorkflowRunTurnAbandonmentProjectsInterruptedState(t *testing.T) {
	for _, reason := range []string{"interrupted", "forked", "aborted"} {
		t.Run(reason, func(t *testing.T) {
			var transcript transcript
			for _, event := range []string{
				`{"seq":1,"type":"turn/start","data":{"turn":1}}`,
				`{"seq":2,"type":"step/start","data":{"turn":1,"step":1}}`,
				`{"seq":3,"type":"tool-workflow/run-start","data":{"runId":"open","name":"Open run"}}`,
				`{"seq":4,"type":"tool-workflow/agent-start","data":{"runId":"open","seq":1,"label":"Worker","childId":"child-open"}}`,
				`{"seq":5,"type":"turn/end","data":{"turn":1,"reason":{"kind":"` + reason + `"}}}`,
			} {
				transcript.applyHistory(dsh.Message{Raw: json.RawMessage(event)})
			}
			run := transcript.rows[0].WorkflowRun
			want := workflowStatusInterrupted
			if reason == "aborted" {
				want = workflowStatusRunning
			}
			if run == nil || run.Status != want || run.Phases[0].Members[0].Status != want {
				t.Fatalf("reason %q projected run %+v; want %q", reason, run, want)
			}
		})
	}
}

func TestWorkflowEventAndBridgeErrorsRemainVisible(t *testing.T) {
	var transcript transcript
	transcript.applyHistory(dsh.Message{Raw: json.RawMessage(`{"seq":1,"type":"tool-workflow/run-start","data":{"runId":"bad","name":"Bad run"}}`)})
	transcript.applyHistory(dsh.Message{Raw: json.RawMessage(`{"seq":2,"type":"tool-workflow/run-end","data":{"runId":"bad","stopReason":"unknown"}}`)})
	if len(transcript.rows) != 2 || transcript.rows[1].Kind != "error" || !strings.Contains(transcript.rows[1].Text, "unknown workflow stop reason") {
		t.Fatalf("invalid workflow event error was not retained: %+v", transcript.rows)
	}
	transcript.applyEvent(dsh.Event{Type: "error", Error: &dsh.RuntimeError{Code: "session/follow", Message: "follow stream disconnected"}})
	row := transcript.rows[len(transcript.rows)-1]
	if row.Kind != "error" || row.Text != "follow stream disconnected" {
		t.Fatalf("bridge event error was not retained: %+v", row)
	}
	a := &desktop{}
	view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.messageView(c, row, false) }, 900, 120)
	view.Frame()
	if !view.HasText("follow stream disconnected") {
		t.Fatalf("bridge error is not visible in the conversation: %v", view.Texts())
	}
}
