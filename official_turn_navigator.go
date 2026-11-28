package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// turnNavigator is ui-chat's TurnNavigator rail: a 28px absolute column on the
// transcript's trailing edge (12px inset, beside the scrollbar) whose 10px-pitch
// marks are one per Turn; a mark is a rounded 2px tick, widened and brightened
// on hover, and clicking it scrolls that Turn into view
// (TurnNavigator.module.css:31-124). The rail centers in the transcript band
// and never crosses the composer.
func (a *desktop) turnNavigator(c *ui.Context, rows []flowRow) {
	// TurnNavigator.tsx:227 hides the rail below two items, and its items are
	// Turns: one mark per Turn, anchored at that Turn's human input, not at every
	// Assistant reply row inside it.
	marks := make([]int, 0, len(rows))
	for i, row := range rows {
		for _, message := range row.messages {
			if message.Role == "user" {
				marks = append(marks, i)
				break
			}
		}
	}
	if len(marks) == 0 {
		// A triggered Turn may have no human row; keep one mark per response
		// row rather than dropping the rail entirely.
		for i, row := range rows {
			if row.response && len(row.messages) > 0 {
				marks = append(marks, i)
			}
		}
	}
	if len(marks) < 2 {
		return
	}
	// @container (max-width: 900px) { .frame { display: none } }
	// (TurnNavigator.module.css:208-212): a narrow transcript drops the rail.
	if transcriptWidth := float32(c.Root().Bounds().W) - a.sidebarWidth(c) - 64; transcriptWidth < 900 {
		return
	}
	// RAIL_INSET_PX = 6 at each end and TURN_SPACING_PX = 10 between marks
	// (TurnNavigator.tsx:28-33); the frame centers its ladder in the band.
	// The frame is capped to the visible band (TurnNavigator.module.css:21-47:
	// max-height min(band - 64, 420)); when the ladder overflows it, the ends
	// fade by FADE_PX = 24 (FADE_PX, .fadeTop/.fadeBottom), which MyGo expresses
	// natively through MaskLinearGradient (ui element.go: MaskLinearGradient).
	_, viewportHeight := c.Size()
	bandHeight := viewportHeight - 152 - 64
	if bandHeight < 40 {
		bandHeight = 40
	}
	ladderHeight := float32(len(marks))*10 + 12
	rail := ui.Column(c).Absolute().Right(12).Top(0).Bottom(0).Width(28).
		Justify(ui.Center).AlignItems(ui.End).Gap(0).Padding(6, 0, 6, 0).Label(officialText(c, "对话轮次"))
	if ladderHeight > bandHeight {
		rail.MaxHeight(bandHeight)
		fadeTop := float32(24) / ladderHeight
		fadeBottom := 1 - fadeTop
		clear := ui.RGBA(0, 0, 0, 0)
		opaque := ui.RGBA(0, 0, 0, 1)
		rail.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: clear, At: 0}, {Color: opaque, At: fadeTop}, {Color: opaque, At: fadeBottom}, {Color: clear, At: 1},
		}})
	}
	// The active mark follows the transcript: the last Turn row inside the
	// visible window is the one the reader is looking at (TurnNavigator.tsx
	// derives activeTurn from the viewport).

	visibleLast := len(rows) - 1
	if _, last := a.timeline.Visible(); last >= 0 && last < len(rows) {
		visibleLast = last
	}
	activeMark := 0
	for i, rowIndex := range marks {
		if rowIndex <= visibleLast {
			activeMark = i
		}
	}
	rail.Children(func() {
		for index, rowIndex := range marks {
			rowIndex := rowIndex
			// The hover preview is the official 300px card: the Turn's prompt on
			// one strong 13px line and its response on 12px caption lines
			// (.preview / .previewPrompt / .previewResponse, CSS 155-195).
			prompt, response := turnPreviewTexts(rows, rowIndex)
			label := fmt.Sprintf("第 %d 轮", index+1)
			mark := ui.ButtonBase(c).Size(20, 10).Center().Radius(8).
				Label(label).Tooltip(label).
				Cursor(ui.CursorPointer)
			// Mark states (TurnNavigator.module.css:98-130): 20px tick scaled to
			// 0.6 at rest (12px) in border-l4, 0.9 (18px) tertiary under the
			// pointer, 1.0 (20px) primary for the active Turn.
			active := index == activeMark
			hovered := mark.Hovered() || a.hoveredTurnMark == rowIndex
			if mark.Hovered() {
				a.hoveredTurnMark = rowIndex
			}
			mark.Children(func() {
				tick := ui.Box(c).Height(2).Radius(2)
				switch {
				case active:
					tick.Width(20).Background(c.Theme().Text)
				case hovered:
					tick.Width(18).Background(labelCaption)
				default:
					tick.Width(12).Background(c.Theme().Border)
				}
			})
			if mark.Hovered() {
				hovered := true
				ui.PopoverBase(c, mark, &hovered, func(panel ui.Element) {
					panel.Column().Width(300).MaxWidthPercent(70).Padding(10, 12).Gap(0).Radius(16).
						Background(a.adaptiveSurface(c, "#28282b")).Border(.5, c.Theme().Border).Children(func() {
						if prompt != "" {
							appText(c, prompt).FontSize(13).FontWeight(500).FixedLineHeight(20).
								TextColor(c.Theme().Text).SingleLine()
						}
						if response != "" {
							appText(c, response).FontSize(12).FixedLineHeight(18).
								TextColor(labelCaption).Margin(4, 0, 0, 0)
						}
					})
				})
			}
			if mark.Clicked() {
				a.timeline.ScrollIntoView(rowIndex)
			}
		}
	})
}

// turnPreviewText is the rail's hover preview: the first line of the Turn text,
// trimmed to a short caption.
func turnPreviewText(text string) string {
	text = strings.TrimSpace(text)
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		text = strings.TrimSpace(text[:index])
	}
	runes := []rune(text)
	if len(runes) > 60 {
		return string(runes[:60]) + "…"
	}
	return text
}

// turnPreviewTexts resolves the rail preview's prompt and response: the nearest
// earlier user message and the Turn's own response text, trimmed for the card.
func turnPreviewTexts(rows []flowRow, index int) (prompt, response string) {
	if index < 0 || index >= len(rows) {
		return "", ""
	}
	// A human-anchored mark previews its own prompt and the Turn's first reply.
	if messages := rows[index].messages; len(messages) > 0 {
		for _, message := range messages {
			if message.Role == "user" && strings.TrimSpace(message.Text) != "" {
				prompt = turnPreviewText(message.Text)
				break
			}
		}
		if prompt != "" {
			for i := index; i < len(rows); i++ {
				for _, message := range rows[i].messages {
					if message.Role == "assistant" && strings.TrimSpace(message.Text) != "" {
						return prompt, turnPreviewText(message.Text)
					}
				}
			}
			return prompt, ""
		}
	}
	if messages := rows[index].messages; len(messages) > 0 {
		response = turnPreviewText(messages[len(messages)-1].Text)
	}
	for i := index - 1; i >= 0; i-- {
		for _, message := range rows[i].messages {
			if message.Role == "user" && strings.TrimSpace(message.Text) != "" {
				return turnPreviewText(message.Text), response
			}
		}
	}
	return "", response
}
