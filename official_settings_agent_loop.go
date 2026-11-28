package main

import (
	"github.com/egoist/mygo/ui"
)

// ui-settings-agent-loop owns the Agent 循环 page: the parallel tool-call cap
// over the `agent-loop` namespace the loop registers
// (ui-settings-agent-loop/src/client/index.ts:38-50, README.zh.md:12,28).
const settingsAgentLoopLocale = "dsh-client-ui-settings-agent-loop"

// settingsAgentLoopPage is the Agent 循环 settings page: one 并行工具调用数
// field, a whole number of at least 1 (AgentLoopCard.tsx:26-38,
// locales.ts:28-41, agent-loop/src/index.ts:295 maxParallelToolCalls is
// z.number().step(1).min(1)).
func (a *desktop) settingsAgentLoopPage(c *ui.Context) {
	settingsPageHeader(c, settingsAgentLoopLocale, "Agent 循环", "控制 Agent 派发工具调用的方式。", a.settings.dialogActive)
	if !a.settingsLoadState(c) {
		return
	}
	settingsPageForm(c, "agent-loop", func() {
		entry, ok := a.settingsNamespace("agent-loop")
		if !ok {
			settingsPageNote(c, settingsAgentLoopLocale, settingsPageUnavailableText)
			return
		}
		if !a.settings.writable {
			settingsPageNote(c, settingsAgentLoopLocale, settingsPageReadOnlyText)
		}
		a.settingsPageNumberRow(c, entry, settingsAgentLoopLocale, "maxParallelToolCalls",
			"并行工具调用数", "同一步内最多同时运行多少个可并行的调用。",
			"请填数字；留空表示使用默认值。", 1, settingsPageNoBound(), true, true)
		a.settingsPageFooter(c, settingsAgentLoopLocale, false, entry)
	})
}
