package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// Chat uses process groups over the same ordered nodes as the official
// ui-chat/conversation-nodes/process-groups.ts: reasoning and tools are process
// content; an ordinary reply or user message ends the process group. The
// trajectory view keeps each node independently inspectable.
type flowRow struct {
	key      string
	messages []transcriptMessage
	process  bool
	// response marks an Assistant answer row (ChatView.module.css:89-98 keeps
	// its `data-chat-group-part="response"` gap at 12px; every other flow row
	// takes the 4px default, and the Turn header keeps 16px).
	response bool
}

func chatFlow(messages []transcriptMessage, trajectory bool) []flowRow {
	var rows []flowRow
	for _, m := range messages {
		process := !trajectory && (m.Kind == "reasoning" || m.Kind == "tool" || m.Role == "tool")
		if process && len(rows) > 0 && rows[len(rows)-1].process {
			rows[len(rows)-1].messages = append(rows[len(rows)-1].messages, m)
		} else {
			rows = append(rows, flowRow{key: m.ID, messages: []transcriptMessage{m}, process: process, response: !process && m.Role == "assistant"})
		}
	}
	return rows
}

// timelineView renders the conversation flow. The official ChatFlow keeps a
// keyed item list over the same ordered conversation nodes and re-renders the
// streaming seat on every frame (ui-chat/src/client/chat/ChatFlow.tsx,
// use-chat-scroll/use-scroll-follow). This renderer keeps that model with MyGo's
// own primitives: ui.List holds the stable keyed rows (a long session materializes
// only the rows in view), streaming deltas patch the one live row's text
// (transcript.applyChunk) instead of rebuilding the flow, and the Markdown body
// is drawn by the native renderer, so no DOM or CSS engine runs per token.
func (a *desktop) timelineView(c *ui.Context) {
	// The review tab replaces the flow with one Turn's changed files
	// (ui-deliverables ReviewTab.tsx:69-165); the composer below stays, so the
	// Session remains usable while reviewing. A Session without recorded
	// changes has no review tab and falls back to the conversation.
	if a.activeTab == "changes" && a.sessionHasChangedFiles() {
		a.reviewTabView(c)
		return
	}
	if a.activeTab == "trajectory" && !a.settings.developerTools {
		// A persisted or already-open trajectory view must fall back when the
		// developer-only setting is disabled outside the settings toggle frame.
		a.activeTab = ""
	}
	if a.activeTab == "trajectory" && a.settings.developerTools {
		a.trajectoryView(c)
		return
	}
	trajectory := a.activeTab == "trajectory"
	rows := chatFlow(a.transcript.rows, trajectory || a.chatTranscriptMode() == "verbose")
	if len(rows) == 0 {
		ui.Column(c).Grow(1).FillWidth().MinHeight(0).Center().Gap(12).Children(func() {
			appText(c, officialText(c, "从这个项目开始")).FontSize(26).Bold()
			small(c, officialText(c, "描述任务、提出问题，或继续上次的工作。"))
		})
		return
	}
	a.timeline.Key = func(i int) any { return rows[i].key }
	a.timeline.FollowEnd = true
	if gaps := chatNodeSeatGap(); len(gaps) > 0 {
		a.chatNodeSeatDiagnostics(c, gaps)
	}
	area := ui.Column(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch)
	area.Children(func() {
		ui.List(c, &a.timeline, len(rows), func(i int) {
			row := rows[i]
			ui.Column(c).FillWidth().MaxWidth(a.conversationWidth(c)).AlignSelf(ui.Center).Gap(6).
				Margin(conversationRowGap(rows, i), 0, 0, 0).Children(func() {
				if row.process {
					_, explicit := a.expanded["process:"+row.key]
					if !explicit && a.chatTranscriptMode() == "detailed" && a.chatDetailOpen("process:"+row.key, row.messages) {
						for _, message := range row.messages {
							a.messageView(c, message, false)
						}
					} else {
						a.processView(c, row)
					}
					return
				}
				for _, m := range row.messages {
					a.messageView(c, m, trajectory)
				}
			})
		}).Grow(1).MinHeight(0).Padding(16, 32, 16, 32).Label(officialText(c, "会话内容"))
		// The turn rail rides the transcript's trailing edge rather than the
		// start edge the newer upstream CSS uses: the requested reference puts
		// the ticks beside the scrollbar, out of the reading column's way.
		a.turnNavigator(c, rows)
	})
}

// conversationRowGap mirrors the official flow spacing
// (ui-chat/src/client/chat/ChatView.module.css:82-98, :130-144): process rows
// and the whole-Turn control take 16px from their neighbours, an answer or a
// user input 12px.
func conversationRowGap(rows []flowRow, index int) float32 {
	if index <= 0 {
		return 0
	}
	// ChatView.module.css:86-98,140-144: the flow gap defaults to 4px, a response
	// row takes 12px, and the Turn header (turn-process) keeps 16px from its
	// input and from the content that follows it.
	if rows[index].process || rows[index-1].process {
		return 16
	}
	if rows[index].response {
		return 12
	}
	return 4
}

// messageView dispatches one transcript row through the official
// `conversation.chat.node` seat (official_chat_node.go). The row projection
// stays in this file; the seat owns which renderer draws a row kind, so a plugin
// contribution can replace a built-in kind without a branch here.
func (a *desktop) messageView(c *ui.Context, m transcriptMessage, trajectory bool) {
	node := a.nodeForMessage(m, trajectory, false)
	if !a.renderChatNode(c, node) {
		a.unknownNodeView(c, "")
	}
}

// userNodeView is UserMessageNodeView (MessageItem.tsx:333-362): the right
// aligned bubble above a 28px actions row.
func (a *desktop) userNodeView(c *ui.Context, m transcriptMessage) {
	// userRow gap 6 with the actions row, userStack gap 8 between bubble and
	// attachments, bubble width min(chatWidth * .702, 82%)
	// (MessageItem.module.css:3-21, UserMessageBubble.module.css:1-11).
	row := ui.Column(c).FillWidth().AlignItems(ui.End).Gap(6)
	hovered := row.Hovered()
	latest := a.isLastUserMessage(m)
	row.Children(func() {
		// The stack takes the row width so a short bubble still measures its own
		// text instead of collapsing to one glyph per line.
		ui.Column(c).FillWidth().AlignItems(ui.End).Gap(8).Children(func() {
			if m.Text != "" {
				ui.Box(c).MaxWidth(a.conversationWidth(c)*.702).MaxWidthPercent(82).Padding(10, 16).Radius(20).Background(userBubbleBackground(c)).Children(func() {
					a.secretTextView(c, m)
				})
			}
			for _, att := range m.Attachments {
				a.attachmentView(c, att)
			}
		})
		// Every durable user row keeps its actions row; earlier rows reveal it
		// on hover only (MessageIconActions.module.css:39-61).
		actions := a.userActionsRow(c, m)
		if !latest && !hovered {
			actions.Opacity(0)
		}
	})
}

// assistantNodeView is AssistantNodeView + AssistantMarkdown: the reply body,
// its attachments, then the Turn footer once the Turn ended.
func (a *desktop) assistantNodeView(c *ui.Context, m transcriptMessage, trajectory bool) {
	if trajectory {
		small(c, officialText(c, "助手回复")).FontSize(12)
	}
	// ChatView.module.css:82-98 separates a response row from its neighbours by
	// 12px; the Turn tail's own 4px action offset then adds up to the official
	// 16px between the reply body and its icon row.
	body := ui.Column(c).FillWidth().Gap(12)
	hovered := body.Hovered()
	body.Children(func() {
		if m.Text != "" {
			if m.Live {
				markdown.Stream(c, m.Text, a.markdownStyle())
			} else {
				ui.Column(c).FillWidth().Children(func() { markdown.View(c, m.Text, a.markdownStyle()) })
			}
		}
		for _, att := range m.Attachments {
			a.attachmentView(c, att)
		}
		// A Turn's footer is its own chat node after the closing reply and only
		// once the Turn ended (conversation-nodes/turn-tail.ts:63-101). The
		// latest Turn keeps it visible; earlier Turns reveal it on hover
		// (TurnTailNodeView.tsx:36-42, :61).
		if turn, ok := a.turnTailTurn(m); ok {
			a.renderChatNode(c, chatNode{Kind: ChatNodeTurnTail, Message: m, Turn: turn,
				Open: a.isLatestTurn(turn) || hovered})
		}
	})
}

// userActionsRow is the user half of MessageIconActions: the 13px clock first,
// then the 28x28 copy control (MessageIconActions.tsx:58-64,
// MessageIconActions.module.css:13-19).
func (a *desktop) userActionsRow(c *ui.Context, m transcriptMessage) ui.Element {
	row := ui.Row(c).Height(28).Gap(8).AlignItems(ui.Center).Shrink(0)
	row.Children(func() {
		a.messageClockView(c, m, false)
		a.copyMessageAction(c, m, 15)
	})
	return row
}

// turnErrorView is ui-chat's TurnErrorItem (MessageItem.tsx:132-147): a 3-column
// row with a 10px error state dot, the 13px/20px copy, and an optional code.
// Title and message share the line; the title is the error tone and 600 weight.
func (a *desktop) turnErrorView(c *ui.Context, m transcriptMessage) {
	ui.Row(c).FillWidth().Padding(2, 0).Gap(8).AlignItems(ui.Start).Children(func() {
		ui.Box(c).Size(10, 10).Shrink(0).Radius(5).Margin(5, 0, 0, 0).Background(c.Theme().Danger)
		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Start).Children(func() {
			title := m.Label
			switch m.Label {
			case "", "运行失败":
				title = officialStreamText(c, "本轮运行失败", "Turn failed")
			case "运行中断":
				title = officialStreamText(c, "任务已停止", "Task stopped")
			}
			if title != "" {
				appText(c, title).FontSize(13).FixedLineHeight(20).FontWeight(600).
					TextColor(c.Theme().Danger).Margin(0, 6, 0, 0).Shrink(0)
			}
			appText(c, failureMessageText(m.Text)).FontSize(13).FixedLineHeight(20).
				TextColor(labelSecondary).Grow(1).MinWidth(0).Selectable()
		})
	})
}

// failureMessageText maps the bridge's failure text to the official failure
// dictionary where the codes are known (MessageItem.tsx:52-62). The bridge does
// not forward the code, so only the messages it already localizes pass through.
func failureMessageText(text string) string { return text }

// messageActions draws the official IconActions row under a message: 28px tall,
// 8px gap, one 28x28 button with 8px corners (MessageIconActions.module.css:5-94).
// The user clock (13px) comes before the copy control; the assistant tail clock
// (12px) follows it inside the end-info group. Fork stays absent because the
// Host bridge exposes no fork operation (see the block report).
func (a *desktop) messageActions(c *ui.Context, m transcriptMessage, glyphSize float32) {
	ui.Row(c).Height(28).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
		if m.Role == "user" {
			a.messageClockView(c, m, false)
		}
		a.copyMessageAction(c, m, glyphSize)
		if m.Role != "user" {
			a.messageClockView(c, m, true)
		}
	})
}

// copyFlash is the transient "copied" window of one copy control, as
// use-clipboard-copy.ts:18-43 holds it for one second.
type copyFlash struct{ until time.Time }

const copyFeedbackDuration = time.Second

func (a *desktop) copyMessageAction(c *ui.Context, m transcriptMessage, glyphSize float32) {
	label := officialText(c, "复制")
	button := ui.ButtonBase(c).Size(28, 28).Center().Shrink(0).Radius(8).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer).TextColor(labelCaption)
	flash := ui.Local(button, "copy-flash", func() copyFlash { return copyFlash{} })
	copied := flash != nil && time.Now().Before(flash.until)
	if button.Hovered() {
		button.Background(c.Theme().SurfaceHover).TextColor(labelSecondary)
	}
	button.Children(func() {
		if copied {
			glyph(c, "check-outline-regular", glyphSize)
		} else {
			glyph(c, "copy-outline-regular", glyphSize)
		}
	})
	if button.Clicked() {
		c.WriteClipboardThen(m.Text, func(err error) {
			if err == nil && flash != nil {
				flash.until = time.Now().Add(copyFeedbackDuration)
			}
		})
		a.repaintAfter(copyFeedbackDuration)
	}
}

// repaintAfter rebuilds the window when transient feedback ends.
func (a *desktop) repaintAfter(d time.Duration) {
	if a.window == nil {
		return
	}
	time.AfterFunc(d, func() { a.window.Update(func() {}) })
}

// isLastUserMessage reports the one user row whose actions the official UI keeps
// visible at rest; older rows reveal them on hover only
// (MessageIconActions.module.css:42-60).
func (a *desktop) isLastUserMessage(m transcriptMessage) bool {
	if m.Role != "user" {
		return false
	}
	for i := len(a.transcript.rows) - 1; i >= 0; i-- {
		if a.transcript.rows[i].Role == "user" {
			return a.transcript.rows[i].ID == m.ID
		}
	}
	return false
}

// isConversationTail reports the settled assistant reply that owns the Turn's
// tail actions row (TurnTailNodeView.tsx:57-78).
func (a *desktop) isConversationTail(m transcriptMessage) bool {
	if m.Role != "assistant" || m.Kind != "text" || m.Live || a.isRunning() {
		return false
	}
	rows := a.transcript.rows
	return len(rows) > 0 && rows[len(rows)-1].ID == m.ID
}

// setExpanded records one row's explicit open state. The table is created by the
// view before any row builds; this keeps the rows usable on their own too.
func (a *desktop) setExpanded(key string, open bool) {
	if a.expanded == nil {
		a.expanded = map[string]bool{}
	}
	a.expanded[key] = open
}

func (a *desktop) processView(c *ui.Context, row flowRow) {
	// A running Turn has no process control (TurnProcessNodeView.tsx:18
	// returns null until the Turn closes): its closed step rows stay in the
	// flow, each its own initially collapsed disclosure. Only the settled Turn
	// folds them behind the control.
	if processRowRunning(row) {
		for _, message := range row.messages {
			a.messageView(c, message, false)
		}
		return
	}
	// The Turn's process control always renders, even when the Turn produced a
	// single process row (TurnProcessNodeView.tsx:1-50); its children appear
	// only once the control is open.
	key := "process:" + row.key
	open := a.chatDetailOpen(key, row.messages)
	a.renderChatNode(c, chatNode{Kind: ChatNodeTurnProcess, Row: row, Open: open})
	if !open {
		return
	}
	ui.Column(c).FillWidth().Gap(4).Padding(4, 0, 8, 0).Children(func() {
		for _, m := range row.messages {
			a.messageView(c, m, false)
		}
	})
}

// processHeader is TurnProcessNodeView: the 33px row over a hairline, a
// 14px/24px tertiary label, and a 14px chevron 4px after it, pointing up while
// open (ui-chat/src/client/chat/TurnProcessNodeView.module.css:1-50).
// processRowRunning reports whether any row under the process fold still
// belongs to an open Turn: a live reasoning or assistant row, or a tool that
// has not settled.
func processRowRunning(row flowRow) bool {
	for _, message := range row.messages {
		if message.Live {
			return true
		}
		if message.Tool != nil && (message.Tool.Status == "running" || message.Tool.Status == "preparing") {
			return true
		}
	}
	return false
}

func (a *desktop) processHeader(c *ui.Context, row flowRow, open bool) {
	key := "process:" + row.key
	label, _ := a.processTitle(c, row.messages)
	button := ui.ButtonBase(c).Row().Justify(ui.Start).FillWidth().Height(33).
		Padding(0, 0, 8, 0).AlignItems(ui.Center).Gap(4).
		BorderWidth(0, 0, .5, 0).BorderColor(c.Theme().Border).
		Cursor(ui.CursorPointer).Label(label)
	hovered := button.Hovered()
	color := disclosureColor(c, hovered)
	button.TextColor(color)
	button.Children(func() {
		a.processTitleView(c, row.messages, color)
		if open {
			glyph(c, "chevron-up-outline-regular", disclosureGlyph).TextColor(color)
		} else {
			glyph(c, "chevron-down-outline-regular", disclosureGlyph).TextColor(color)
		}
	})
	if button.Clicked() {
		a.setExpanded(key, !open)
	}
}

// processLabel is the whole-Turn caption (TurnProcessNodeView.tsx:20-33): the
// stopped or failed outcome, otherwise "已完成". A duration is unavailable
// because the transcript keeps no Turn start time.
func processLabel(messages []transcriptMessage) string {
	for _, m := range messages {
		if m.Tool != nil && (m.Tool.Status == "running" || m.Tool.Status == "preparing") {
			return "正在处理"
		}
	}
	for _, m := range messages {
		if m.Tool == nil {
			continue
		}
		switch m.Tool.Status {
		case "error":
			return "处理失败"
		case "stopped":
			return "已停止"
		}
	}
	return "已完成"
}
func toolActivity(name string) (string, string) {
	switch shortToolName(name) {
	case "read", "read_image", "glob", "grep":
		if shortToolName(name) == "glob" || shortToolName(name) == "grep" {
			return "搜索代码", "search"
		}
		return "读取文件", "tool-read"
	case "write", "edit":
		return "修改文件", "tool-write"
	case "pwsh", "bash", "exec", "exec_command":
		return "执行命令", "terminal"
	case "web_search", "web_fetch":
		return "搜索资料", "search"
	case "todo_write":
		return "更新计划", "tasks"
	case "create_goal", "update_goal", "get_goal":
		return "更新目标", "goal"
	case "subagent", "subagent_fork", "spawn_teammate", "send_message":
		return "协作", "users"
	default:
		return "调用工具", "terminal"
	}
}
func (a *desktop) displayToolPath(path string) string {
	if filepath.IsAbs(path) && a.project.Path != "" {
		if relative, err := filepath.Rel(a.project.Path, path); err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return relative
		}
	}
	return path
}
func shortToolName(name string) string {
	if p := strings.LastIndexAny(name, "./:"); p >= 0 {
		return name[p+1:]
	}
	return name
}
func (a *desktop) reasoningView(c *ui.Context, m transcriptMessage) {
	text, hidden := reasoningDisplayText(m.Text)
	if hidden {
		return
	}
	key := "reasoning:" + m.ID
	// ReasoningRow owns an initially collapsed disclosure (ui-chat
	// use-disclosure.ts:11-21): the transcript mode only decides whether the
	// closed row previews its summary, never whether it starts open.
	open := a.expanded[key]
	summary := reasoningSummary(text, m.Live)
	// Only the modes the presentation policy marks settledReasoningPreview show a
	// collapsed preview; a running row always previews
	// (presentation-policy.ts:25-54, ReasoningRow.tsx:66-67).
	preview := m.Live || a.chatTranscriptMode() != "compact"
	// ReasoningRow's .root wraps the header and the body in one column
	// (ReasoningRow.module.css:1-4), which bounds a sticky header: once this
	// reasoning block ends, the next process row pushes the header out. MyGo has
	// no CSS, but ui.Element.Sticky has the same containing-block rule against
	// its parent's content box, so rebuilding .root keeps that behaviour.
	root := ui.Column(c).FillWidth()
	root.Children(func() {
		// ReasoningRow + DisclosureRow: 24px row, 16px leading box, 13px/24px
		// title, then a 2x2 dot and the 13px/20px collapsed preview
		// (ReasoningRow.module.css:6-77, DisclosureRow.module.css:30-109).
		row := ui.ButtonBase(c).Row().Justify(ui.Start).FillWidth().Height(disclosureRowHeight).
			Padding(0).Gap(0).AlignItems(ui.Center).TextColor(c.Theme().TextMuted).
			Label("思考").Cursor(ui.CursorPointer)
		if open {
			// ReasoningRow.module.css:15-22 pins the expanded row's header with
			// position:sticky, top:0, z-index:1 over the bg-base surface. MyGo's
			// ui.Sticky is the equivalent for a List's scrollport: the header
			// stays in flow at 24px, shifts no further than .root's content box,
			// and paints above the body, so the collapse toggle stays reachable
			// while the Markdown scrolls under it.
			row.Sticky().Top(0).ZIndex(1).Background(c.Theme().Background)
		}
		hovered := row.Hovered()
		color := disclosureColor(c, hovered)
		row.TextColor(color)
		row.Children(func() {
			disclosureLeadingBox(c, "think", open, hovered, color)
			disclosureTitle(c, "思考", color)
			if !open && preview && summary != "" {
				disclosureSummary(c, summary, color)
				if m.Live {
					// ReasoningRow.module.css:59-66 masks a streaming summary
					// with linear-gradient(to right, black calc(100% - 48px),
					// transparent). MyGo text has no mask-image, so the same
					// pixels come from an absolute 48px scrim over the row's
					// right edge; it takes no layout room, as the mask doesn't.
					reasoningStreamFadeLayer(c, c.Theme().Background)
				}
			}
		})
		if row.Clicked() {
			a.setExpanded(key, !open)
		}
		if open {
			// .thinkBody indents under the title: padding 4px 0 4px 22px.
			ui.Column(c).FillWidth().Padding(4, 0, 4, 22).Children(func() {
				ui.Column(c).FillWidth().Children(func() {
					if m.Live {
						markdown.Stream(c, text, a.markdownStyle())
					} else {
						markdown.View(c, text, a.markdownStyle())
					}
				})
			})
		}
	})
}
func (a *desktop) toolView(c *ui.Context, m transcriptMessage) {
	tool := m.Tool
	if tool == nil {
		tool = &toolRecord{Name: m.Label, Detail: m.Text, Status: "done"}
	}
	name := shortToolName(tool.Name)
	category, icon := toolActivity(name)
	verb := category
	switch name {
	case "write":
		verb = "写入"
	case "edit":
		verb = "修改"
	case "read":
		verb = "读取"
	case "glob", "grep":
		verb = "搜索"
	case "pwsh", "bash", "exec", "exec_command":
		verb = "执行"
	case "todo_write":
		verb = "更新计划"
	case "ask_user_question":
		verb = "提问"
		icon = "question-outline-regular"
	}
	askPending := a.pendingQuestionFor(tool.CallID)
	status := tool.Status
	isError := status == "error"
	running := status == "running" || status == "preparing"
	key := "tool:" + m.ID
	// ToolRow starts collapsed too (ui-tool ToolRow.tsx useDisclosure); the
	// transcript mode does not open a call the reader has not expanded.
	open := a.expanded[key]
	// ToolRow's summary line: [16 leading] 6 [13px/24px title] 8 [2x2 dot] 8
	// [13px/24px summary, truncated] (ui-tool/src/client/tool/components/
	// ToolRow.module.css:1-42, DisclosureRow.module.css:30-109).
	row := ui.ButtonBase(c).Row().Justify(ui.Start).FillWidth().Height(disclosureRowHeight).
		Padding(0).Gap(0).AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Label(toolLabel(tool)).TextColor(c.Theme().TextMuted)
	hovered := row.Hovered()
	color := disclosureColor(c, hovered)
	row.TextColor(color)
	row.Children(func() {
		disclosureLeadingBox(c, icon, open, hovered, color)
		disclosureTitle(c, verb, color)
		disclosureDot(c)
		if tool.Path != "" {
			appText(c, a.displayToolPath(tool.Path)).FontSize(disclosureTitleSize).
				FixedLineHeight(disclosureRowHeight).TextColor(color).SingleLine().
				Grow(1).MinWidth(0).Underline().Tooltip(tool.Path)
		} else {
			detail := tool.Summary
			if detail == "" && isTerminalTool(tool.Name) {
				// ToolRow's collapsed terminal summary is the command's first
				// line (ToolRow.tsx normalSummary -> terminal description).
				if command := strings.TrimSpace(toolCommand(tool)); command != "" {
					detail, _, _ = strings.Cut(command, "\n")
				}
			}
			if askPending != nil {
				// QuestionToolRow: a pending call summarizes its wait state and
				// carries the panel entry point on the collapsed row.
				if askPending.Continued {
					detail = "已继续工作，仍可回答"
				} else {
					detail = "等待回答"
				}
			}
			if detail == "" {
				detail = tool.Name
			}
			appText(c, detail).FontSize(disclosureTitleSize).FixedLineHeight(disclosureRowHeight).
				TextColor(color).SingleLine().Grow(1).MinWidth(0)
		}
		if askPending != nil {
			answer := ui.ButtonBase(c).Height(22).Padding(0, 8).Shrink(0).Radius(6).
				Margin(8, 0, 0, 0).Border(0.5, officialBorderL2(c.Theme().Dark)).
				Label("回答").Cursor(ui.CursorPointer)
			if answer.Hovered() {
				answer.Background(c.Theme().SurfaceHover)
			}
			answer.Children(func() {
				appText(c, officialText(c, "回答")).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().Text)
			})
			if answer.Clicked() {
				askPending.Hidden = false
				askPending.Minimized = false
				c.Invalidate()
			}
		}
		if (name == "write" || name == "edit") && !isError && status != "stopped" {
			if n := toolContentSize(tool); n > 0 {
				small(c, fmt.Sprintf("%dKB", n)).FontSize(12).Shrink(0).Margin(8, 0, 0, 0)
			}
			if len(tool.Diffs) > 0 {
				// The +/- totals take their semantic colors only while the row is
				// hovered or open (ToolRow.module.css:70-88).
				added, removed := color, color
				if hovered || open {
					added, removed = c.Theme().Success, c.Theme().Danger
				}
				appText(c, fmt.Sprintf("+%d", tool.Added)).FontSize(11).TextColor(added).Shrink(0).Margin(10, 0, 0, 0)
				appText(c, fmt.Sprintf("−%d", tool.Removed)).FontSize(11).TextColor(removed).Shrink(0).Margin(6, 0, 0, 0)
			}
		}
		if isError {
			small(c, officialText(c, "失败")).TextColor(c.Theme().Danger).Shrink(0).Margin(8, 0, 0, 0)
		} else if running {
			small(c, officialText(c, "运行中")).Shrink(0).Margin(8, 0, 0, 0)
		}
	})
	if row.Clicked() {
		a.setExpanded(key, !open)
	}
	if !open {
		return
	}
	a.toolDetailsView(c, tool, m.Attachments, running)
}
func toolLabel(t *toolRecord) string {
	if t.Path != "" {
		return shortToolName(t.Name) + " · " + t.Path
	}
	if t.Summary != "" {
		return t.Summary
	}
	return t.Name
}
func toolContentSize(t *toolRecord) int {
	var args map[string]any
	if json.Unmarshal(t.Args, &args) != nil {
		return 0
	}
	count := 0
	for _, key := range []string{"content", "old_string", "new_string"} {
		if s, ok := args[key].(string); ok {
			count += len(utf16.Encode([]rune(s)))
		}
	}
	return (count + 1023) / 1024
}

func (a *desktop) taskDock(c *ui.Context) {
	tasks := a.transcript.tasks
	if len(tasks) == 0 {
		return
	}
	done, running, pending := 0, 0, 0
	for _, t := range tasks {
		switch t.Status {
		case "completed":
			done++
		case "in_progress":
			running++
		default:
			pending++
		}
	}
	summary := fmt.Sprintf("%d 已完成", done)
	if running > 0 {
		summary += fmt.Sprintf(" · %d 进行中", running)
	}
	if pending > 0 {
		summary += fmt.Sprintf(" · %d 待处理", pending)
	}
	// TodoPanel.module.css: --dsw-specific-menu surface, radius-lg.
	ui.Column(c).FillWidth().Padding(6, 12).Background(surfaceMenu(c.Theme().Dark)).Radius(12).Children(func() {
		row := ui.ButtonBase(c).Row().Justify(ui.Start).FillWidth().Height(24).AlignItems(ui.Center).Gap(8).Label(officialText(c, "任务")).Description(summary).Cursor(ui.CursorPointer)
		row.Children(func() {
			glyph(c, "checklist-outline-regular", 16).TextColor(c.Theme().TextMuted)
			appText(c, officialText(c, "任务")).FontSize(13)
			small(c, fmt.Sprintf("%d 已完成", done)).FontSize(13)
			if running > 0 {
				small(c, fmt.Sprintf("· %d 进行中", running)).FontSize(13)
			}
			if pending > 0 {
				small(c, fmt.Sprintf("· %d 待处理", pending)).FontSize(13)
			}
			ui.Spacer(c)
			if a.tasksExpanded {
				glyph(c, "chevron-down-outline-regular", 14)
			} else {
				glyph(c, "chevron-up-outline-regular", 14)
			}
		})
		if row.Clicked() {
			a.tasksExpanded = !a.tasksExpanded
		}
		if a.tasksExpanded {
			ui.Scroll(c).FillWidth().MaxHeight(180).Children(func() {
				ui.Column(c).FillWidth().Padding(8, 0, 4).Gap(6).Children(func() {
					for _, task := range tasks {
						ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
							icon := "clock"
							color := c.Theme().TextMuted
							if task.Status == "completed" {
								icon = "check"
								color = c.Theme().Success
							}
							if task.Status == "in_progress" {
								icon = "refresh"
								color = c.Theme().Accent
							}
							glyph(c, icon, 14).TextColor(color).Margin(3, 0, 0)
							appText(c, task.Content).FontSize(13).Grow(1).MinWidth(0)
						})
					}
				})
			})
		}
	})
}
func (a *desktop) goalDock(c *ui.Context) {
	goal := a.transcript.goal
	if goal == nil || goal.Objective == "" {
		return
	}
	title := "目标"
	switch goal.Phase {
	case "paused":
		title = "已暂停的目标"
	case "completed":
		title = "已完成的目标"
	case "blocked":
		title = "受阻的目标"
	}
	// Goal rows use the same floating surface as the todo panel.
	row := ui.ButtonBase(c).Row().Justify(ui.Start).FillWidth().Height(36).Padding(0, 12).AlignItems(ui.Center).Gap(8).Background(surfaceMenu(c.Theme().Dark)).Radius(12).Label(title).Tooltip(goal.Objective).Cursor(ui.CursorPointer)
	row.Children(func() {
		glyph(c, "goal-outline-regular", 16).TextColor(c.Theme().TextMuted)
		appText(c, title).FontSize(13).Shrink(0)
		small(c, goal.Objective).SingleLine().FontSize(13).Grow(1).MinWidth(0)
		glyph(c, "chevron-right-outline-regular", 14)
	})
	if row.Clicked() {
		a.previewTitle = title
		a.previewText = goal.Objective
		a.previewDiff = nil
		a.previewOpen = true
	}
}
func (a *desktop) markdownStyle() *markdown.Options {
	if a.markdownOptions == nil {
		a.markdownOptions = &markdown.Options{LoadImage: markdown.FileImages(a.project.Path), OnLink: func(dest string) {
			if u, err := url.Parse(dest); err == nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "mailto") {
				if err := openExternalURL(dest); err != nil {
					a.notice = err.Error()
				}
				return
			}
			path := dest
			if u, err := url.Parse(dest); err == nil && u.Scheme == "file" {
				path = u.Path
				if u.Opaque != "" {
					path = u.Opaque
				}
				if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
					if len(u.Host) == 2 && u.Host[1] == ':' {
						path = u.Host + path
					} else {
						path = "//" + u.Host + path
					}
				}
				// file:///C:/... carries a URL slash before the drive letter.
				if strings.HasPrefix(path, "/") && filepath.IsAbs(path[1:]) {
					path = path[1:]
				}
			}
			path = filepath.FromSlash(path)
			if !filepath.IsAbs(path) {
				path = filepath.Join(a.project.Path, filepath.FromSlash(path))
			}
			a.openFilePreview(path)
		}}
	}
	fonts := a.chatFonts()
	theme := markdownTheme
	a.ensureHostDisplayLoaded()
	if colors, err := hostDisplayColors(a.hostDisplay.Palette, a.clientTheme() != "light"); err == nil {
		theme.Text = ui.Hex(colors.Text)
		theme.Muted = ui.Hex(colors.Muted)
		theme.Link = ui.Hex(colors.Accent)
		theme.Code = ui.Hex(colors.Text)
		theme.CodeBackground = ui.Hex(colors.Surface)
		blockAlpha := float32(1)
		if a.nativeTransparencyAtLaunch && a.nativeOpacityAtLaunch < 100 && !a.nativeSidebarOnlyAtLaunch {
			blockAlpha = float32(a.nativeOpacityAtLaunch) / 100
		}
		theme.CodeBlockBackground = ui.Hex(colors.Panel).Alpha(blockAlpha)
		if colors.Border != "" {
			theme.CodeBlockBorder = ui.Hex(colors.Border)
		} else {
			theme.CodeBlockBorder = ui.Hex(colors.Panel).Alpha(0.18)
		}
	}
	theme.FontSize, theme.Font, theme.CodeFont = fonts.textSize, fonts.textFamily, fonts.codeFamily
	theme.LineHeight = (fonts.textSize + 10) / fonts.textSize
	// The official markdown ladder (16px block gap, heading scale, code block
	// 16px radius/padding, 18px list indent) replaces the generic spacing.
	officialStreamMarkdownTheme(&theme, a.clientTheme() != "light", fonts.textSize, fonts.codeSize)
	a.markdownOptions.Theme = &theme
	a.markdownOptions.CodeBlock = a.markdownCodeBlock
	return a.markdownOptions
}
func (a *desktop) attachmentView(c *ui.Context, att attachmentRecord) {
	isImage := strings.HasPrefix(att.MediaType, "image/") && att.Path != ""
	if isImage {
		a.requestImage(att.Path)
		if image := a.images[att.Path]; image != nil {
			w, h := ui.ImageSize(image)
			width := min(w, min(float32(400), a.conversationWidth(c)))
			height := width
			if w > 0 && h > 0 {
				height = width * h / w
			}
			if height > 280 {
				width *= 280 / height
				height = 280
			}
			a.attachmentImageView(c, att, image, width, height)
			return
		}
	}
	label := att.Name
	if label == "" {
		label = "附件"
	}
	row := ui.ButtonBase(c).Row().Justify(ui.Start).MaxWidth(400).MinHeight(46).Padding(8, 12).Gap(10).AlignItems(ui.Center).Radius(12).Background(railBackground).Border(0.5, c.Theme().Border).Label(label).Cursor(ui.CursorPointer)
	row.Children(func() {
		if isImage && a.imageErrors[att.Path] != "" {
			glyph(c, "refresh-outline-regular", 20).TextColor(c.Theme().TextMuted)
		} else {
			fileTypeImage(c, "other", 20).TextColor(c.Theme().TextMuted)
		}
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			appText(c, label).SingleLine()
			detail := att.MediaType
			if att.Bytes > 0 {
				detail += fmt.Sprintf(" · %.1f KB", float64(att.Bytes)/1024)
			}
			if isImage && a.imageErrors[att.Path] != "" {
				detail = officialStreamText(c, "图片未能加载，点击重试", "Image could not be loaded. Click to retry")
			}
			small(c, detail).FontSize(12).SingleLine()
		})
	})
	if row.Clicked() {
		if isImage {
			if a.imageErrors[att.Path] != "" {
				delete(a.imageErrors, att.Path)
				a.requestImage(att.Path)
				c.Invalidate()
			}
			return
		}
		if att.Path != "" {
			if err := openExternalPath(att.Path); err != nil {
				a.notice = err.Error()
			}
		} else {
			a.notice = "附件尚未在当前会话中解析。"
		}
	}
}
func (a *desktop) requestImage(path string) {
	if a.images == nil {
		a.images = map[string]ui.ImageSource{}
		a.imagePending = map[string]bool{}
		a.imageErrors = map[string]string{}
	}
	if a.images[path] != nil || a.imagePending[path] || a.imageErrors[path] != "" {
		return
	}
	a.imagePending[path] = true
	load := func() (ui.ImageSource, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return ui.DecodeImage(data)
	}
	apply := func(image ui.ImageSource, err error) {
		delete(a.imagePending, path)
		if err != nil {
			a.imageErrors[path] = err.Error()
		} else {
			delete(a.imageErrors, path)
			a.images[path] = image
		}
	}
	if a.window == nil {
		image, err := load()
		apply(image, err)
		return
	}
	go func() { image, err := load(); a.window.Update(func() { apply(image, err) }) }()
}
func (a *desktop) showDiff(diff fileDiff, _ int) {
	old := ""
	if diff.OldText != nil {
		old = *diff.OldText
	}
	a.previewTitle = diff.Path
	a.previewText = ""
	a.previewOpen = true
	a.previewDiff = &editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(diff.NewText), Layout: editor.DiffUnified, Wrap: true, ContextLines: 3, Font: ui.Font{Family: a.chatFonts().codeFamily, Size: a.chatFonts().codeSize}}
}
func (a *desktop) openFilePreview(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		a.notice = err.Error()
		return
	}
	if len(data) > 2*1024*1024 {
		if err := openExternalPath(path); err != nil {
			a.notice = err.Error()
		}
		return
	}
	a.previewTitle = path
	a.previewText = string(data)
	a.previewDiff = nil
	a.previewOpen = true
}
func (a *desktop) previewView(c *ui.Context) {
	pageDialogBase(c, &a.previewOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 100.0/255.0))
		height := c.Root().Bounds().H
		if height == 0 {
			height = 838
		}
		panel.Column().Width(920).MaxWidthPercent(92).Height(min(float32(680), height*.8)).Radius(16).Background(c.Theme().Background).Border(0.5, c.Theme().Border).Label(officialText(c, "内容预览"))
		ui.Row(c).FillWidth().Height(52).Padding(0, 16).AlignItems(ui.Center).Gap(12).Children(func() {
			fileTypeImage(c, "other", 16)
			appText(c, a.previewTitle).SingleLine().Grow(1).MinWidth(0)
			if iconButton(c, "close-outline-regular", "关闭预览").Clicked() {
				a.previewOpen = false
			}
		})
		horizontalRule(c)
		if a.previewDiff != nil {
			a.previewDiff.Font = ui.Font{Family: a.chatFonts().codeFamily, Size: a.chatFonts().codeSize}
			editor.DiffView(c, a.previewDiff).Grow(1).MinHeight(0).FillWidth()
		} else {
			ui.Scroll(c).Grow(1).MinHeight(0).TrackScroll(&a.previewScroll).Children(func() {
				appText(c, a.previewText).Font(a.chatFonts().codeFamily).FontSize(a.chatFonts().codeSize).Selectable().FillWidth().Padding(16).LineHeight(1.5)
			})
		}
		horizontalRule(c)
		ui.Row(c).FillWidth().Height(44).Padding(0, 16).Gap(12).AlignItems(ui.Center).Children(func() {
			small(c, officialText(c, "Esc 关闭")).FontSize(12)
			ui.Spacer(c)
			if ui.Button(c, officialText(c, "复制")).Height(28).Clicked() {
				text := a.previewText
				if a.previewDiff != nil {
					text = a.previewDiff.New.String()
				}
				mygo.Clipboard.WriteText(text)
			}
		})
	})
}

// userBubbleBackground follows UserMessageBubble.module.css: the bubble is
// --dsw-specific-bubble (dark = --dsw-static-neutral-bluish-850, rgb(44,44,46)),
// radius --dsw-radius-xl = 20px, padding 10px 16px, 14/22 label-primary.
func userBubbleBackground(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return ui.Hex("#2c2c2e")
	}
	return c.Theme().Surface
}
