package workflowui

import (
	"strconv"
	"strings"
)

// Copy is one locale's complete dictionary for the two namespaces this package
// renders: `workflowRun` (ui-workflow-run/src/client/locales.ts) and `skill`
// (ui-skill/src/client/locales.ts).
//
// Templates carry the official `{name}` / `{count}` placeholders; the methods
// fill them. A missing entry renders as empty text rather than silently falling
// back to another language: CopyZH and CopyEN are complete, and a new locale is
// a new constructor.
type Copy struct {
	// RunTitle is `run.title`: the run name itself ({name}).
	RunTitle string
	// RunMembersOne and RunMembersOther are `run.members.one` / `.other`.
	RunMembersOne   string
	RunMembersOther string
	// RunEmpty is `run.empty`, shown when the run started no members.
	RunEmpty string
	// PhaseUnassigned is `phase.unassigned` (the absent phase field).
	PhaseUnassigned string
	// PhaseEmpty is `phase.empty` (the empty-string phase identity).
	PhaseEmpty string
	// StatusCount* are `statusCount.<status>`: the per-status member counts a
	// phase header summarizes.
	StatusCountRunning     string
	StatusCountCompleted   string
	StatusCountFailed      string
	StatusCountCancelled   string
	StatusCountInterrupted string
	// MemberEmpty is `member.empty` (an empty member label).
	MemberEmpty string
	// MemberOpen is `member.open`, the accessible name of a navigable member
	// row ({name}).
	MemberOpen string
	// Status* are `status.<status>`: the status word beside a run or member.
	StatusRunning     string
	StatusCompleted   string
	StatusFailed      string
	StatusCancelled   string
	StatusInterrupted string

	// SkillTitle is `row.title` ("加载技能").
	SkillTitle string
	// SkillRunning is `row.running`, the visually hidden running state text.
	SkillRunning string
	// SkillPreparing is `row.preparing`.
	SkillPreparing string
	// SkillFailed is `row.failed`, the visually hidden error state text.
	SkillFailed string
	// SkillStopped is `row.stopped`, the summary of an interrupted load.
	SkillStopped string
	// SkillInstructions is `row.instructions`, the disclosure card's header and
	// accessible name.
	SkillInstructions string
	// SkillInspect is `row.inspect`, the trajectory affordance.
	SkillInspect string
	// SkillUserOnly is `menu.userOnly`, the marker prefixed to a skill the model
	// cannot invoke.
	SkillUserOnly string
}

// CopyZH is the official Simplified Chinese dictionary, copied verbatim from
// ui-workflow-run/src/client/locales.ts:7-26 and ui-skill/src/client/locales.ts:7-16.
func CopyZH() Copy {
	return Copy{
		RunTitle:               "{name}",
		RunMembersOne:          "{count} 个成员",
		RunMembersOther:        "{count} 个成员",
		RunEmpty:               "没有启动成员",
		PhaseUnassigned:        "未分阶段",
		PhaseEmpty:             "空阶段名",
		StatusCountRunning:     "运行中 {count}",
		StatusCountCompleted:   "已完成 {count}",
		StatusCountFailed:      "失败 {count}",
		StatusCountCancelled:   "已取消 {count}",
		StatusCountInterrupted: "已中断 {count}",
		MemberEmpty:            "空成员名",
		MemberOpen:             "打开 {name}",
		StatusRunning:          "运行中",
		StatusCompleted:        "已完成",
		StatusFailed:           "失败",
		StatusCancelled:        "已取消",
		StatusInterrupted:      "已中断",

		SkillTitle:        "加载技能",
		SkillRunning:      "正在加载 skill",
		SkillPreparing:    "准备加载技能",
		SkillFailed:       "skill 加载失败",
		SkillStopped:      "skill 加载已中止",
		SkillInstructions: "说明",
		SkillInspect:      "查看",
		SkillUserOnly:     "仅用户",
	}
}

// CopyEN is the official English dictionary, copied from
// ui-workflow-run/src/client/locales.ts:29-48 and ui-skill/src/client/locales.ts:22-31.
func CopyEN() Copy {
	return Copy{
		RunTitle:               "{name}",
		RunMembersOne:          "{count} member",
		RunMembersOther:        "{count} members",
		RunEmpty:               "No members started",
		PhaseUnassigned:        "Unphased",
		PhaseEmpty:             "Empty phase name",
		StatusCountRunning:     "Running {count}",
		StatusCountCompleted:   "Completed {count}",
		StatusCountFailed:      "Failed {count}",
		StatusCountCancelled:   "Cancelled {count}",
		StatusCountInterrupted: "Interrupted {count}",
		MemberEmpty:            "Empty member name",
		MemberOpen:             "Open {name}",
		StatusRunning:          "Running",
		StatusCompleted:        "Completed",
		StatusFailed:           "Failed",
		StatusCancelled:        "Cancelled",
		StatusInterrupted:      "Interrupted",

		SkillTitle:        "Skill",
		SkillRunning:      "Loading skill",
		SkillPreparing:    "Preparing to load a skill",
		SkillFailed:       "Skill load failed",
		SkillStopped:      "Skill load stopped",
		SkillInstructions: "Instructions",
		SkillInspect:      "Inspect",
		SkillUserOnly:     "user-only",
	}
}

// RunTitleText expands `run.title` for one run name.
func (c Copy) RunTitleText(name string) string { return fillTemplate(c.RunTitle, "name", name) }

// MemberCount expands the singular or plural member count, as `memberCount`
// does at WorkflowRunPanel.tsx:68-70.
func (c Copy) MemberCount(count int) string {
	template := c.RunMembersOther
	if count == 1 {
		template = c.RunMembersOne
	}
	return fillTemplate(template, "count", strconv.Itoa(count))
}

// StatusLabel is the `status.<status>` word for one status, as STATUS_KEYS
// selects it at WorkflowRunPanel.tsx:31-37.
func (c Copy) StatusLabel(status Status) string {
	switch status {
	case StatusRunning:
		return c.StatusRunning
	case StatusCompleted:
		return c.StatusCompleted
	case StatusFailed:
		return c.StatusFailed
	case StatusCancelled:
		return c.StatusCancelled
	case StatusInterrupted:
		return c.StatusInterrupted
	}
	return ""
}

// StatusCountLabel expands `statusCount.<status>` for one member count.
func (c Copy) StatusCountLabel(status Status, count int) string {
	var template string
	switch status {
	case StatusRunning:
		template = c.StatusCountRunning
	case StatusCompleted:
		template = c.StatusCountCompleted
	case StatusFailed:
		template = c.StatusCountFailed
	case StatusCancelled:
		template = c.StatusCountCancelled
	case StatusInterrupted:
		template = c.StatusCountInterrupted
	}
	return fillTemplate(template, "count", strconv.Itoa(count))
}

// PhaseLabel is the readable phase title: the absent field reads 未分阶段, the
// empty string 空阶段名, and any other value verbatim
// (WorkflowRunPanel.tsx:51-54).
func (c Copy) PhaseLabel(phase *string) string {
	if phase == nil {
		return c.PhaseUnassigned
	}
	if *phase == "" {
		return c.PhaseEmpty
	}
	return *phase
}

// MemberLabel is the readable member name (WorkflowRunPanel.tsx:56-58).
func (c Copy) MemberLabel(label string) string {
	if label == "" {
		return c.MemberEmpty
	}
	return label
}

// MemberOpenLabel expands the accessible name of a navigable member row.
func (c Copy) MemberOpenLabel(name string) string { return fillTemplate(c.MemberOpen, "name", name) }

// fillTemplate replaces the `{key}` placeholders of one official template. The
// official dictionaries use at most one placeholder per string; a repeated
// placeholder is expanded at every occurrence.
func fillTemplate(template, key, value string) string {
	if template == "" {
		return ""
	}
	return strings.ReplaceAll(template, "{"+key+"}", value)
}
