package main

// 官方：packages/client/ui-skill/src/client/SkillRow.tsx:1-174 —— `skill` 工具的
// 专用工具行：摘要行（加载技能 + 技能名）与可展开的说明卡。
// 官方：.../SkillRow.module.css:1-215 —— 尺寸（24px 行、16px 前导、13px/24px
// 标题、2x2 分隔点、260px 说明卡、11px 大写表头、11px/16px 代码）。
// 官方：.../locales.ts:4-31 —— 文案。
// 官方：packages/client/ui-tool/.../ToolRow 的文本契约由 resultText 复用
// （SkillRow.tsx:44-56）。
//
// 接线：工具的 keyed 渲染在 officialChatNodeRenderers 的 tool-call 键上
// （official_stream_nodes.go:136-140）。richview.go 的 toolView 归 conv-stream
// 块，本块不能改；所以 official_stream_turn.go 的 init 在全部注册之后覆盖这个
// 键：`skill` 调用走专用行，其余原样交回 toolView（见 installSkillToolRow）。

import (
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
)

const (
	// SkillRow.module.css:8-17, :29-44, :74-97.
	skillRowHeight       = float32(24)
	skillRowLeadingBox   = float32(16)
	skillRowLeadingGap   = float32(6)
	skillRowTitleSize    = float32(13)
	skillRowLine         = float32(24)
	skillRowSeparator    = float32(2)
	skillRowSeparatorGap = float32(8)

	// .instructionsCard (SkillRow.module.css:112-121).
	skillCardMaxHeight = float32(260)
	skillCardMargin    = float32(4)
	skillCardRadius    = float32(16) // --dsw-radius-lg

	// .instructionsHeader (SkillRow.module.css:123-134).
	skillHeaderPadX    = float32(12)
	skillHeaderPadY    = float32(8)
	skillHeaderSize    = float32(11)
	skillHeaderLine    = float32(16)
	skillHeaderWeight  = 500
	skillHeaderSpacing = float32(0.44) // 0.04em of 11px

	// .instructions (SkillRow.module.css:136-149).
	skillBodyPadTop    = float32(10)
	skillBodyPadBottom = float32(12)
)

// skillRowText resolves one string in the skill dictionary (locales.ts:4-31).
func skillRowText(c *ui.Context, text string) string {
	return officialTextFrom(c, "@deepseek-ai/dsh-client-ui-skill", text)
}

// skillRowStates are SkillRow.tsx:9-20's four states.
const (
	skillRowRunning = "running"
	skillRowOK      = "ok"
	skillRowError   = "error"
	skillRowStopped = "stopped"
)

// skillRowModel is SkillRow.tsx:15-20's view model.
type skillRowModel struct {
	Name         string
	Output       string
	HasOutput    bool
	ErrorSummary string
	State        string
}

// skillRowFirstLine is SkillRow.tsx:23-26's firstLine.
func skillRowFirstLine(text string) string {
	if newline := strings.IndexByte(text, '\n'); newline >= 0 {
		return text[:newline]
	}
	return text
}

// skillRowName is SkillRow.tsx:29-42's skillName: the `name` argument, else the
// raw argument text's first line, else the call id.
func skillRowName(argsRaw, callID string) string {
	var parsed struct {
		Name string `json:"name"`
	}
	if json.Unmarshal([]byte(argsRaw), &parsed) == nil && parsed.Name != "" {
		return skillRowFirstLine(parsed.Name)
	}
	if argsRaw == "" {
		return callID
	}
	return skillRowFirstLine(argsRaw)
}

// skillRowModelOf is SkillRow.tsx:59-74's skillRowModel. This build's tool
// record keeps the settled result text in Detail, the same text resultText
// flattens from the durable blocks (SkillRow.tsx:44-56).
func skillRowModelOf(tool *toolRecord, callID string) skillRowModel {
	argsRaw := ""
	if tool != nil {
		argsRaw = string(tool.Args)
	}
	state := skillRowOK
	if tool != nil {
		switch tool.Status {
		case "preparing", "running":
			state = skillRowRunning
		case "stopped":
			state = skillRowStopped
		case "error":
			state = skillRowError
		}
	}
	output, hasOutput := "", false
	if tool != nil && tool.Detail != "" {
		output, hasOutput = tool.Detail, true
	}
	model := skillRowModel{
		Name:      skillRowName(argsRaw, callID),
		Output:    output,
		HasOutput: hasOutput,
		State:     state,
	}
	if state == skillRowError && hasOutput {
		model.ErrorSummary = skillRowFirstLine(output)
	}
	return model
}

// skillRowSummary is SkillRow.tsx:121's summary line.
func skillRowSummary(c *ui.Context, model skillRowModel) string {
	switch {
	case model.State == skillRowStopped:
		return skillRowText(c, "skill 加载已中止")
	case model.ErrorSummary != "":
		return model.ErrorSummary
	default:
		return model.Name
	}
}

// skillRowStatus is SkillRow.tsx:90-96's visually hidden state copy.
func skillRowStatus(c *ui.Context, model skillRowModel) string {
	switch model.State {
	case skillRowRunning:
		return skillRowText(c, "正在加载 skill")
	case skillRowError:
		return skillRowText(c, "skill 加载失败")
	default:
		return ""
	}
}

// skillRowView is SkillRow / StartedSkillRow (SkillRow.tsx:98-174).
func (a *desktop) skillRowView(c *ui.Context, message transcriptMessage, tool *toolRecord, inspect ...func()) {
	callID := message.ID
	if tool != nil && tool.CallID != "" {
		callID = tool.CallID
	}
	model := skillRowModelOf(tool, callID)
	key := "skill:" + message.ID
	open := a.expanded[key] && model.HasOutput
	dark := c.Theme().Dark
	rowColor := disclosureColor(c, false)

	card := ui.Column(c).FillWidth()
	card.Children(func() {
		row := ui.ButtonBase(c).Row().Justify(ui.Start).FillWidth().Height(skillRowHeight).
			Padding(0).Gap(0).AlignItems(ui.Center).Cursor(ui.CursorPointer).
			Label(skillRowSummary(c, model))
		hovered := row.Hovered()
		rowColor = disclosureColor(c, hovered)
		row.TextColor(rowColor)
		row.Children(func() {
			// leading (SkillRow.module.css:29-44): a 16px box holding the 14px
			// skill glyph, replaced by the chevron on hover if expandable or while open.
			leading := ui.Row(c).Size(skillRowLeadingBox, skillRowLeadingBox).Center().Shrink(0).
				Margin(0, skillRowLeadingGap, 0, 0)
			leading.Children(func() {
				if open || (model.HasOutput && hovered) {
					glyph(c, "chevron-down-outline-regular", disclosureGlyph).TextColor(rowColor)
					return
				}
				glyph(c, "skill-outline-regular", disclosureGlyph).TextColor(rowColor)
			})
			if status := skillRowStatus(c, model); status != "" {
				row.Description(status)
			}
			disclosureTitle(c, skillRowText(c, "加载技能"), rowColor)
			ui.Box(c).Size(skillRowSeparator, skillRowSeparator).Shrink(0).Radius(1).
				Margin(0, skillRowSeparatorGap, 0, skillRowSeparatorGap).Background(labelCaption)
			summaryColor := rowColor
			if model.State == skillRowError {
				summaryColor = c.Theme().Danger
			} else if model.State == skillRowStopped {
				summaryColor = c.Theme().Warning
			}
			appText(c, skillRowSummary(c, model)).FontSize(skillRowTitleSize).
				FixedLineHeight(skillRowLine).TextColor(summaryColor).SingleLine().
				Grow(1).MinWidth(0)
		})
		if row.Clicked() && model.HasOutput {
			if a.expanded == nil {
				a.expanded = map[string]bool{}
			}
			a.expanded[key] = !open
			open = !open
		}
		if !open {
			return
		}
		// instructionsCard (SkillRow.module.css:112-149): a 260px-bounded
		// card, its uppercase caption strip, then the code text.
		ui.Column(c).FillWidth().MaxHeight(skillCardMaxHeight).Clip().
			Margin(skillCardMargin, 0, skillCardMargin, skillCardMargin).
			Border(0.5, officialBorderL1(dark)).Radius(skillCardRadius).
			Background(officialCodeBlockSurface(dark)).Children(func() {
			ui.Row(c).FillWidth().Padding(skillHeaderPadY, skillHeaderPadX).
				BorderWidth(0, 0, 0.5, 0).BorderColor(officialBorderL2(dark)).
				Background(officialCodeBlockBanner(dark)).Children(func() {
				actionCardBareText(c, skillRowInstructionsLabel(c), skillHeaderSize, skillHeaderLine, labelCaption).
					FontWeight(skillHeaderWeight).LetterSpacing(skillHeaderSpacing)
			})
			ui.Scroll(c).FillWidth().Children(func() {
				text := appText(c, model.Output).FontSize(a.chatFonts().codeSize).
					FixedLineHeight(a.chatFonts().codeSize+5).
					Padding(skillBodyPadTop, skillHeaderPadX, skillBodyPadBottom, skillHeaderPadX).
					TextColor(labelSecondary).Selectable()
				if model.State == skillRowError {
					text.TextColor(c.Theme().Danger)
				}
			})
		})
		if len(inspect) > 0 && inspect[0] != nil {
			a.skillInspectButton(c, card, inspect[0])
		}
	})
}

// skillRowInstructionsLabel is t('row.instructions') under the caption strip's
// `text-transform: uppercase` (SkillRow.module.css:132): English shows the
// transformed text, Chinese has no case to change.
func skillRowInstructionsLabel(c *ui.Context) string {
	label := skillRowText(c, "说明")
	if officialLanguageID(c.Locale()) == "en" {
		return strings.ToUpper(label)
	}
	return label
}

// officialCodeBlockBanner is --dsw-alias-markdown-code-block-banner:
// neutral-bluish-50 in light and neutral-bluish-850 in dark
// (design-platform.css:266, :418 with :65, :73).
func officialCodeBlockBanner(dark bool) ui.Color {
	if dark {
		return ui.Hex("#2c2c2e")
	}
	return ui.Hex("#f9fafb")
}

// installSkillToolRow re-registers the tool-call renderer so a `skill` call
// draws the dedicated row and every other call keeps toolView. 官方：
// ui-tool/src/client/apply.ts 把每个工具 keyed toolview 注册到同一位置，
// ui-skill 只是 `skill` 的 toolview（ui-skill/src/client/index.ts）。
func installSkillToolRow() {
	registerOfficialChatNode(chatNodeRenderer{
		Kind:   ChatNodeToolCall,
		Source: "ui-skill/src/client/SkillRow.tsx + ui-tool/src/client/tool/ToolCallTree.tsx",
		Render: func(a *desktop, c *ui.Context, node chatNode) {
			if node.Message.Tool != nil && shortToolName(node.Message.Tool.Name) == "skill" {
				a.skillRowView(c, node.Message, node.Message.Tool, a.toolCallInspection(node.Message.Tool))
				return
			}
			a.toolView(c, node.Message)
		},
	})
}
