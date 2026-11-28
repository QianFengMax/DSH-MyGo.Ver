package main

import (
	"encoding/json"

	"github.com/egoist/mygo/ui"
)

// SkillRow.tsx:164-169 receives inspect from the ToolCallTree owner. The
// callback inspects the recorded call, independently of the live skill catalog.
func (a *desktop) toolCallInspection(tool *toolRecord) func() {
	if tool == nil || tool.CallID == "" {
		return nil
	}
	fallback := *tool
	return func() {
		current := &fallback
		for _, row := range a.transcript.rows {
			if row.Tool != nil && row.Tool.CallID == fallback.CallID {
				current = row.Tool
				break
			}
		}
		a.previewTitle = current.Name + " · " + current.CallID
		a.previewText = toolInspectionDocument(current)
		a.previewDiff = nil
		a.previewScroll = ui.ScrollState{}
		a.previewOpen = true
	}
}

func toolInspectionDocument(tool *toolRecord) string {
	value := map[string]any{"callId": tool.CallID, "tool": tool.Name, "status": tool.Status}
	if tool.ParentCallID != "" {
		value["parentCallId"] = tool.ParentCallID
	}
	for key, raw := range map[string]json.RawMessage{"arguments": tool.Args, "content": tool.Result, "meta": tool.Meta} {
		if len(raw) == 0 {
			continue
		}
		var decoded any
		if json.Unmarshal(raw, &decoded) == nil {
			value[key] = decoded
		} else {
			value[key] = string(raw)
		}
	}
	if len(tool.Result) == 0 && tool.Detail != "" {
		value["content"] = []map[string]string{{"type": "text", "text": tool.Detail}}
	}
	document, _ := json.MarshalIndent(value, "", "  ")
	return string(document)
}

// SkillRow.module.css:161-192: a hover/focus-revealed 11/16 pill under the
// instructions, with a 4px gap, 2px/8px padding and the official inspect glyph.
func (a *desktop) skillInspectButton(c *ui.Context, card ui.Element, inspect func()) {
	dark := c.Theme().Dark
	border := ui.RGBA(0, 0, 0, .16)
	if dark {
		border = ui.RGBA(255, 255, 255, .2)
	}
	button := ui.ButtonBase(c).Row().AlignSelf(ui.Start).AlignItems(ui.Center).Gap(4).
		Margin(4, 0, 2, 4).Padding(2, 8).Radius(999).Border(.5, border).
		Background(c.Theme().Background).Label(skillRowText(c, "查看")).Cursor(ui.CursorPointer)
	if !card.Hovered() && !button.Focused() {
		button.Opacity(0)
	}
	if button.Hovered() {
		button.Background(toolCardHover(dark))
	}
	button.Children(func() {
		glyph(c, "inspect-outline-regular", 12).TextColor(toolCardSecondary(dark))
		appText(c, skillRowText(c, "查看")).FontSize(11).FixedLineHeight(16).TextColor(toolCardSecondary(dark))
	})
	if button.Clicked() {
		inspect()
	}
}
