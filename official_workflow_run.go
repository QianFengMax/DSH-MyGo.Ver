package main

// 官方：packages/client/ui-workflow-run/src/client/WorkflowRunPanel.tsx:206-489 ——
// 一次持久工作流的运行头、按阶段嵌套的折叠、成员行与状态点。
// 官方：.../WorkflowRunPanel.module.css:1-275 —— 尺寸（32px 头、6px 间距、13px/24px
// 标题、2x2 分隔点、22px 缩进、24px 成员行、64px 状态列）。
// 官方：.../locales.ts:4-48 —— 文案。
// 官方：packages/client/ui-primitives/src/StateDot.tsx:36-77 + StateDot.module.css:1-46
// —— 状态点（进行中为圆环，其余为 10px 槽里的 6px 实心点）。
// 官方：.../workflow-definition.ts:154-197 —— 节点数据：运行名、状态、阶段与成员。
// Durable run/member state is folded by workflowui from the Session event log;
// this file renders the resulting chat-node data.

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// workflowRunText resolves one string in the workflowRun dictionary
// (locales.ts:4-48).
func workflowRunText(c *ui.Context, text string) string {
	return officialTextFrom(c, "@deepseek-ai/dsh-client-ui-workflow-run", text)
}

// workflowRunStatus is WorkflowRunStatus (workflow-definition.ts:12).
type workflowRunStatus string

const (
	workflowStatusRunning     workflowRunStatus = "running"
	workflowStatusCompleted   workflowRunStatus = "completed"
	workflowStatusFailed      workflowRunStatus = "failed"
	workflowStatusCancelled   workflowRunStatus = "cancelled"
	workflowStatusInterrupted workflowRunStatus = "interrupted"
)

// workflowRunMember is WorkflowRunMemberData (workflow-definition.ts:15-20).
type workflowRunMember struct {
	Seq     int
	Label   string
	ChildID string
	Status  workflowRunStatus
}

// workflowRunPhase is WorkflowRunPhaseData (workflow-definition.ts:23-28). A
// nil Phase is the absent field; the empty string stays a distinct identity.
type workflowRunPhase struct {
	Key     string
	Phase   *string
	Members []workflowRunMember
}

// workflowRunData is WorkflowRunChatData (workflow-definition.ts:31-35).
type workflowRunData struct {
	ID     string
	Name   string
	Status workflowRunStatus
	Phases []workflowRunPhase
}

const (
	// WorkflowRunPanel.module.css:1-6.
	workflowRunLeadingSize = float32(16)
	workflowRunIndent      = float32(22) // leading + 6
	// WorkflowRunPanel.module.css:8-19.
	workflowRunHeaderHeight = float32(32)
	workflowRunHeaderPadX   = float32(8)
	workflowRunHeaderGap    = float32(6)
	workflowRunHeaderRadius = float32(12) // --dsw-radius-md
	// WorkflowRunPanel.module.css:37-72.
	workflowRunTitleSize   = float32(13)
	workflowRunTitleLine   = float32(24)
	workflowRunTitleWeight = 510
	workflowRunTitleMaxPct = float32(42)
	workflowRunSummaryLine = float32(18)
	workflowRunTailHeight  = float32(20)
	workflowRunTailGap     = float32(4)
	workflowRunTailSize    = float32(11)
	workflowRunTailLine    = float32(16)
	workflowRunTailWeight  = 510
	// WorkflowRunPanel.module.css:113-136.
	workflowRunCountLine  = float32(20)
	workflowRunStatusWide = float32(132)
	// WorkflowRunPanel.module.css:138-145.
	workflowRunSeparatorSize = float32(2)
	// WorkflowRunPanel.module.css:147-165.
	workflowRunListGap    = float32(4)
	workflowRunListPadTop = float32(4)
	workflowRunListIndent = float32(8)
	workflowRunMembersGap = float32(2)
	// WorkflowRunPanel.module.css:167-260.
	workflowRunMemberGap       = float32(12)
	workflowRunMemberHeight    = float32(24)
	workflowRunMemberRadius    = float32(8) // --dsw-radius-sm
	workflowRunDotSlot         = float32(16)
	workflowRunMemberLabelSize = float32(14)
	workflowRunStatusWidth     = float32(64)
	// StateDot.tsx:50 + StateDot.module.css:1-15.
	workflowRunDotSize = float32(10)
	workflowRunDotCore = float32(6)
	workflowRunSpinner = float32(14)
)

// workflowRunDisclosureMode is WorkflowRunPanel.tsx:72's DisclosureMode.
type workflowRunDisclosureMode string

const (
	workflowDisclosureClean    workflowRunDisclosureMode = "clean"
	workflowDisclosureRunning  workflowRunDisclosureMode = "running"
	workflowDisclosureAbnormal workflowRunDisclosureMode = "abnormal"
)

// workflowRunAbnormal is WorkflowRunPanel.tsx:95-97.
func workflowRunAbnormal(status workflowRunStatus) bool {
	return status == workflowStatusFailed || status == workflowStatusCancelled || status == workflowStatusInterrupted
}

// workflowRunPhaseMode is phaseDisclosureFacts' mode (WorkflowRunPanel.tsx:99-104).
func workflowRunPhaseMode(phase workflowRunPhase) workflowRunDisclosureMode {
	mode := workflowDisclosureClean
	for _, member := range phase.Members {
		if workflowRunAbnormal(member.Status) {
			return workflowDisclosureAbnormal
		}
		if member.Status == workflowStatusRunning {
			mode = workflowDisclosureRunning
		}
	}
	return mode
}

// workflowRunMode is runDisclosureFacts' mode (WorkflowRunPanel.tsx:106-117).
func workflowRunMode(run workflowRunData) workflowRunDisclosureMode {
	mode := workflowDisclosureClean
	if workflowRunAbnormal(run.Status) {
		mode = workflowDisclosureAbnormal
	}
	if run.Status == workflowStatusRunning && mode == workflowDisclosureClean {
		mode = workflowDisclosureRunning
	}
	for _, phase := range run.Phases {
		switch workflowRunPhaseMode(phase) {
		case workflowDisclosureAbnormal:
			return workflowDisclosureAbnormal
		case workflowDisclosureRunning:
			if mode == workflowDisclosureClean {
				mode = workflowDisclosureRunning
			}
		}
	}
	return mode
}

// workflowRunMemberCount is memberCount (WorkflowRunPanel.tsx:68-70): the zh
// dictionary uses one form for both counts, English distinguishes them.
func workflowRunMemberCount(c *ui.Context, count int) string {
	label := "{count} 个成员"
	if officialLanguageID(c.Locale()) == "en" {
		label = "{count} members"
		if count == 1 {
			label = "{count} member"
		}
	}
	return strings.ReplaceAll(label, "{count}", fmt.Sprintf("%d", count))
}

// workflowRunStatusCount is statusCount (WorkflowRunPanel.tsx:60-66).
func workflowRunStatusCount(c *ui.Context, status workflowRunStatus, count int) string {
	label := workflowRunText(c, "运行中 {count}")
	switch status {
	case workflowStatusCompleted:
		label = workflowRunText(c, "已完成 {count}")
	case workflowStatusFailed:
		label = workflowRunText(c, "失败 {count}")
	case workflowStatusCancelled:
		label = workflowRunText(c, "已取消 {count}")
	case workflowStatusInterrupted:
		label = workflowRunText(c, "已中断 {count}")
	}
	return strings.ReplaceAll(label, "{count}", fmt.Sprintf("%d", count))
}

// workflowRunStatusLabel is STATUS_KEYS (WorkflowRunPanel.tsx:31-37).
func workflowRunStatusLabel(c *ui.Context, status workflowRunStatus) string {
	switch status {
	case workflowStatusRunning:
		return workflowRunText(c, "运行中")
	case workflowStatusCompleted:
		return workflowRunText(c, "已完成")
	case workflowStatusFailed:
		return workflowRunText(c, "失败")
	case workflowStatusCancelled:
		return workflowRunText(c, "已取消")
	case workflowStatusInterrupted:
		return workflowRunText(c, "已中断")
	}
	return ""
}

// workflowRunPhaseTitle is readablePhase (WorkflowRunPanel.tsx:51-54).
func workflowRunPhaseTitle(c *ui.Context, phase *string) string {
	if phase == nil {
		return workflowRunText(c, "未分阶段")
	}
	if *phase == "" {
		return workflowRunText(c, "空阶段名")
	}
	return *phase
}

// workflowRunMemberLabel is readableMember (WorkflowRunPanel.tsx:56-58).
func workflowRunMemberLabel(c *ui.Context, label string) string {
	if label == "" {
		return workflowRunText(c, "空成员名")
	}
	return label
}

// workflowRunPhaseSummary is phaseStatusSummary (WorkflowRunPanel.tsx:170-181):
// the active statuses joined by " · ", or the completed count when nothing is
// active; an interruption alongside completions also reports the completions.
func workflowRunPhaseSummary(c *ui.Context, members []workflowRunMember) string {
	counts := map[workflowRunStatus]int{}
	for _, member := range members {
		counts[member.Status]++
	}
	active := []workflowRunStatus{}
	for _, status := range [...]workflowRunStatus{workflowStatusRunning, workflowStatusFailed, workflowStatusCancelled, workflowStatusInterrupted} {
		if counts[status] > 0 {
			active = append(active, status)
		}
	}
	if len(active) == 0 {
		return workflowRunStatusCount(c, workflowStatusCompleted, counts[workflowStatusCompleted])
	}
	visible := active
	if counts[workflowStatusInterrupted] > 0 && counts[workflowStatusCompleted] > 0 {
		visible = append([]workflowRunStatus{workflowStatusCompleted}, active...)
	}
	parts := make([]string, 0, len(visible))
	for _, status := range visible {
		parts = append(parts, workflowRunStatusCount(c, status, counts[status]))
	}
	return strings.Join(parts, " · ")
}

// workflowRunDisclosureOpen is initialDisclosureState (WorkflowRunPanel.tsx:119-121)
// plus this build's explicit toggle: an abnormal or running disclosure starts
// open, a clean one starts closed, and the user's toggle wins.
func (a *desktop) workflowRunDisclosureOpen(key string, mode workflowRunDisclosureMode) bool {
	if explicit, ok := a.expanded[key]; ok {
		return explicit
	}
	return mode != workflowDisclosureClean
}

// workflowRunDot is StateDot (StateDot.tsx:36-77). A running subject draws the
// 14px ring; this build's glyph set has no animated ring, so the same slot
// shows the refresh glyph in the loader's tertiary ink.
func workflowRunDot(c *ui.Context, status workflowRunStatus) {
	if status == workflowStatusRunning {
		glyph(c, "refresh-outline-regular", workflowRunSpinner).TextColor(c.Theme().TextMuted)
		return
	}
	color := c.Theme().TextMuted
	switch status {
	case workflowStatusCompleted:
		color = c.Theme().Success
	case workflowStatusFailed:
		color = c.Theme().Danger
	case workflowStatusCancelled, workflowStatusInterrupted:
		color = c.Theme().Warning
	}
	slot := ui.Box(c).Size(workflowRunDotSize, workflowRunDotSize).Center().Shrink(0)
	slot.Children(func() {
		ui.Box(c).Size(workflowRunDotCore, workflowRunDotCore).Radius(workflowRunDotCore / 2).Background(color)
	})
}

// workflowRunSeparator is .separator (WorkflowRunPanel.module.css:138-145).
func workflowRunSeparator(c *ui.Context) {
	ui.Box(c).Size(workflowRunSeparatorSize, workflowRunSeparatorSize).Shrink(0).Radius(1).
		Background(c.Theme().TextMuted)
}

// workflowRunLeading is the 16px disclosure leading box with its chevron
// (DisclosureRow.tsx:74-84, DisclosureRow.module.css:52-65).
func workflowRunLeading(c *ui.Context, open bool, color ui.Color) {
	box := ui.Row(c).Size(workflowRunLeadingSize, workflowRunLeadingSize).Center().Shrink(0)
	box.Children(func() {
		if open {
			glyph(c, "chevron-up-outline-regular", disclosureGlyph).TextColor(color)
			return
		}
		glyph(c, "chevron-down-outline-regular", disclosureGlyph).TextColor(color)
	})
}

// workflowRunPanel draws the whole run (WorkflowRunPanel.tsx:443-488).
func (a *desktop) workflowRunPanel(c *ui.Context, run workflowRunData) {
	dark := c.Theme().Dark
	runKey := "workflow:" + run.ID + ":run"
	runOpen := a.workflowRunDisclosureOpen(runKey, workflowRunMode(run))
	runColor := c.Theme().Text

	root := ui.Column(c).FillWidth().MinWidth(0)
	root.Children(func() {
		header := ui.ButtonBase(c).Row().FillWidth().Height(workflowRunHeaderHeight).
			Padding(0, workflowRunHeaderPadX).Gap(workflowRunHeaderGap).AlignItems(ui.Center).
			Radius(workflowRunHeaderRadius).Background(actionCardModulePlatform(dark)).
			Label(run.Name).Cursor(ui.CursorPointer)
		if header.Hovered() {
			header.Background(c.Theme().SurfaceHover)
		}
		header.Children(func() {
			workflowRunLeading(c, runOpen, runColor)
			appText(c, run.Name).FontSize(workflowRunTitleSize).FixedLineHeight(workflowRunTitleLine).
				FontWeight(workflowRunTitleWeight).TextColor(runColor).MaxWidthPercent(workflowRunTitleMaxPct).
				SingleLine().Shrink(0)
			workflowRunSeparator(c)
			appText(c, workflowRunMemberCount(c, len(workflowRunMembersOf(run)))).FontSize(workflowRunTitleSize).
				FixedLineHeight(workflowRunSummaryLine).TextColor(runColor).SingleLine().
				Grow(1).MinWidth(0)
			ui.Row(c).Height(workflowRunTailHeight).Gap(workflowRunTailGap).AlignItems(ui.Center).
				Shrink(0).Children(func() {
				workflowRunDot(c, run.Status)
				appText(c, workflowRunStatusLabel(c, run.Status)).FontSize(workflowRunTailSize).
					FixedLineHeight(workflowRunTailLine).FontWeight(workflowRunTailWeight).
					TextColor(runColor).SingleLine().Shrink(0)
			})
		})
		if header.Clicked() {
			a.setExpanded(runKey, !runOpen)
			runOpen = !runOpen
		}
		if !runOpen {
			return
		}
		// phaseList (WorkflowRunPanel.module.css:147-153).
		ui.Column(c).FillWidth().Gap(workflowRunListGap).Margin(workflowRunListPadTop, 0, 0, 0).
			Padding(0, 0, 0, workflowRunListIndent+workflowRunIndent).Children(func() {
			if len(run.Phases) == 0 {
				appText(c, workflowRunText(c, "没有启动成员")).FontSize(workflowRunTitleSize).
					FixedLineHeight(workflowRunCountLine).TextColor(c.Theme().TextMuted)
				return
			}
			for _, phase := range run.Phases {
				a.workflowRunPhase(c, run, phase)
			}
		})
	})
}

// runMembers flattens the run's members for its count (runFacts.activityCount,
// WorkflowRunPanel.tsx:115).
func workflowRunMembersOf(run workflowRunData) []workflowRunMember {
	var members []workflowRunMember
	for _, phase := range run.Phases {
		members = append(members, phase.Members...)
	}
	return members
}

// workflowRunPhase draws one phase section (WorkflowRunPanel.tsx:292-348).
func (a *desktop) workflowRunPhase(c *ui.Context, run workflowRunData, phase workflowRunPhase) {
	key := "workflow:" + run.ID + ":phase:" + phase.Key
	open := a.workflowRunDisclosureOpen(key, workflowRunPhaseMode(phase))
	color := c.Theme().Text
	ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		header := ui.ButtonBase(c).Row().FillWidth().Height(workflowRunHeaderHeight).
			Gap(workflowRunHeaderGap).AlignItems(ui.Center).Cursor(ui.CursorPointer).
			Label(workflowRunPhaseTitle(c, phase.Phase))
		if header.Hovered() {
			header.Background(c.Theme().SurfaceHover)
		}
		header.Children(func() {
			workflowRunLeading(c, open, color)
			appText(c, workflowRunPhaseTitle(c, phase.Phase)).FontSize(workflowRunTitleSize).
				FixedLineHeight(workflowRunTitleLine).TextColor(color).MaxWidthPercent(workflowRunTitleMaxPct).
				SingleLine().Shrink(0)
			workflowRunSeparator(c)
			appText(c, workflowRunMemberCount(c, len(phase.Members))).FontSize(workflowRunTitleSize).
				FixedLineHeight(workflowRunCountLine).TextColor(color).SingleLine().
				Grow(1).MinWidth(0)
			ui.Box(c).Width(workflowRunStatusWide).Shrink(0).Children(func() {
				appText(c, workflowRunPhaseSummary(c, phase.Members)).FontSize(workflowRunTitleSize).
					FixedLineHeight(workflowRunCountLine).TextColor(color).TextAlign(ui.End).SingleLine()
			})
		})
		if header.Clicked() {
			a.setExpanded(key, !open)
			open = !open
		}
		if !open {
			return
		}
		// members (WorkflowRunPanel.module.css:159-165, :167-260).
		ui.Column(c).FillWidth().Gap(workflowRunMembersGap).
			Padding(0, 0, 0, workflowRunIndent).Children(func() {
			for _, member := range phase.Members {
				ui.Row(c).FillWidth().MinHeight(workflowRunMemberHeight).
					Padding(0).Gap(workflowRunMemberGap).AlignItems(ui.Center).
					Radius(workflowRunMemberRadius).Children(func() {
					ui.Row(c).Size(workflowRunDotSlot, workflowRunMemberHeight).Center().Shrink(0).
						Children(func() { workflowRunDot(c, member.Status) })
					appText(c, workflowRunMemberLabel(c, member.Label)).FontSize(workflowRunMemberLabelSize).
						FixedLineHeight(workflowRunMemberHeight).TextColor(labelSecondary).
						SingleLine().Grow(1).MinWidth(0)
					ui.Box(c).Width(workflowRunStatusWidth).Shrink(0).Children(func() {
						appText(c, workflowRunStatusLabel(c, member.Status)).FontSize(workflowRunTitleSize).
							FixedLineHeight(workflowRunCountLine).TextColor(labelSecondary).
							TextAlign(ui.End).SingleLine()
					})
				})
			}
		})
	})
}

// WorkflowRunPanel is registered as the workflow-run chat-node renderer in
// official_stream_nodes.go.
