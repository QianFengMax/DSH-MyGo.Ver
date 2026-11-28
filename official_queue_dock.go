package main

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// The queue dock reproduces ui-conversation's QueueDock: the pending next-turn
// messages the Host keeps in the inbox, with edit, remove and steer actions
// (QueueDock.tsx:96-260; QueueDock.module.css:1-17,44-250). The wire value is
// the official inbox projection, so no local queue is invented.

// sessionQueuedItem is one pending user message in the inbox projection.
type sessionQueuedItem struct {
	ID    string
	Text  string
	RPCID string
	// Images and Files count attachment blocks; the dock shows their count
	// instead of loading thumbnails, which need the session attachment reader.
	Images, Files int
	Names         []string
}

// sessionInbox is the decoded inbox projection. The dock reads next-turn only,
// as the official QueueDock does (QueueDock.tsx:116).
type sessionInbox struct {
	NextTurn []sessionQueuedItem
	NextStep []sessionQueuedItem
}

type sessionInboxWire struct {
	NextTurn []sessionQueuedWire `json:"next-turn"`
	NextStep []sessionQueuedWire `json:"next-step"`
}

type sessionQueuedWire struct {
	ID      string `json:"id"`
	Content []struct {
		Type       string `json:"type"`
		Text       string `json:"text"`
		Attachment *struct {
			Name  string `json:"name"`
			Bytes int64  `json:"bytes"`
		} `json:"attachment"`
	} `json:"content"`
	Source struct {
		Kind  string `json:"kind"`
		RPCID string `json:"rpcId"`
	} `json:"source"`
}

func decodeSessionInbox(raw json.RawMessage) (*sessionInbox, bool) {
	if string(raw) == "null" {
		return nil, true
	}
	var wire sessionInboxWire
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, false
	}
	inbox := &sessionInbox{}
	for _, row := range wire.NextTurn {
		inbox.NextTurn = append(inbox.NextTurn, queuedItemFromWire(row))
	}
	for _, row := range wire.NextStep {
		inbox.NextStep = append(inbox.NextStep, queuedItemFromWire(row))
	}
	return inbox, true
}

func queuedItemFromWire(row sessionQueuedWire) sessionQueuedItem {
	item := sessionQueuedItem{ID: row.ID, RPCID: row.Source.RPCID}
	var text strings.Builder
	for _, block := range row.Content {
		switch block.Type {
		case "text":
			text.WriteString(block.Text)
		case "image":
			item.Images++
			if block.Attachment != nil && block.Attachment.Name != "" {
				item.Names = append(item.Names, block.Attachment.Name)
			}
		case "file":
			item.Files++
			if block.Attachment != nil {
				item.Names = append(item.Names, block.Attachment.Name)
			}
		}
	}
	item.Text = strings.TrimSpace(text.String())
	return item
}

// queueDock is conversation.input.dock: the pending queue strip above the
// composer card. An empty queue renders nothing.
func (a *desktop) queueDock(c *ui.Context) {
	inbox := a.sessionMeta.Inbox
	if inbox == nil || len(inbox.NextTurn) == 0 {
		return
	}
	rows := inbox.NextTurn
	root := ui.Column(c).Key("queue-dock").FillWidth().Padding(0, 16)
	state := ui.Local(root, "queue-dock", func() queueDockState {
		return queueDockState{EditingID: ""}
	})
	if state == nil {
		return
	}
	if len(rows) == 1 {
		state.Expanded = true
	}
	mutable := a.client != nil && a.sessionID != ""
	interacting := state.EditingID != "" || state.Busy != ""
	expanded := len(rows) == 1 || state.Expanded || interacting

	root.Children(func() {
		panel := ui.Column(c).FillWidth().MaxWidth(a.composerCardWidth(c)-32).
			AlignSelf(ui.Center).Padding(2, 0).Radius(16).
			Background(c.Theme().Surface).Border(.5, c.Theme().Border)
		panel.Children(func() {
			if len(rows) > 1 {
				countText := strings.ReplaceAll(officialText(c, "{n} 条排队消息"), "{n}", strconv.Itoa(len(rows)))
				header := ui.ButtonBase(c).Row().FillWidth().Height(36).Padding(4, 12).Gap(10).
					AlignItems(ui.Center).Label(countText).Cursor(ui.CursorPointer).Disabled(interacting)
				header.Children(func() {
					glyph(c, "queue-outline-regular", 14)
					appText(c, countText).FontSize(13).FontWeight(500).FixedLineHeight(24).Grow(1).MinWidth(0)
					arrow := "chevron-up-outline-regular"
					if expanded {
						arrow = "chevron-down-outline-regular"
					}
					glyph(c, arrow, 14).TextColor(c.Theme().TextMuted)
				})
				if header.Clicked() {
					state.Expanded = !state.Expanded
				}
			}
			if !expanded {
				return
			}
			for _, row := range rows {
				item := row
				ui.Row(c).Key("queue-row-"+item.ID).FillWidth().MinHeight(36).Padding(4, 5, 4, 12).
					Gap(10).AlignItems(ui.Center).BorderWidth(.5, 0, 0, 0).BorderColor(c.Theme().Border).Children(func() {
					if len(rows) == 1 {
						glyph(c, "queue-outline-regular", 14).TextColor(c.Theme().TextMuted)
					}
					if state.EditingID == item.ID {
						ui.TextInput(c, &state.EditText).Label(officialText(c, "编辑排队消息")).
							FillWidth().Height(32).Grow(1).MinWidth(0)
						actionButton(c, "check-outline-regular", officialText(c, "保存排队消息"), false, func() {
							if strings.TrimSpace(state.EditText) == "" {
								return
							}
							a.updateQueuedItem(state, item.ID, map[string]any{
								"kind":    "edit",
								"content": []any{map[string]any{"type": "text", "text": state.EditText}},
							}, officialText(c, "保存排队消息"))
						})
						actionButton(c, "close-outline-regular", officialText(c, "取消编辑"), false, func() {
							state.EditingID, state.EditText = "", ""
						})
						return
					}
					if attachments := item.Images + item.Files; attachments > 0 {
						glyph(c, "paperclip-outline-regular", 14).TextColor(c.Theme().TextMuted)
						appText(c, strconv.Itoa(attachments)).FontSize(12).TextColor(c.Theme().TextMuted).Shrink(0)
					}
					preview := item.Text
					if preview == "" {
						preview = officialText(c, "排队消息图片")
					}
					appText(c, preview).FontSize(13).FixedLineHeight(24).TextColor(labelSecondary).
						Grow(1).MinWidth(0).SingleLine()
					if !mutable {
						return
					}
					actionButton(c, "edit-outline-regular", officialText(c, "编辑排队消息"), item.Text == "", func() {
						state.EditingID, state.EditText = item.ID, item.Text
					})
					actionButton(c, "trash-outline-regular", officialText(c, "删除排队消息"), false, func() {
						a.updateQueuedItem(state, item.ID, map[string]any{"kind": "remove"}, officialText(c, "删除排队消息"))
					})
					running := a.running[a.sessionID]
					actionButton(c, "send-outline-regular", officialText(c, "插话发送"), !running, func() {
						a.updateQueuedItem(state, item.ID, map[string]any{"kind": "steer"}, officialText(c, "插话发送失败，请重试。"))
					})
				})
			}
		})
	})
}

type queueDockState struct {
	Expanded  bool
	EditingID string
	EditText  string
	Busy      string
}

// updateQueuedItem sends one official QueueAction and clears the transient
// state only after the Host accepts it.
func (a *desktop) updateQueuedItem(state *queueDockState, id string, action map[string]any, failure string) {
	client, session := a.client, a.sessionID
	if client == nil || session == "" || state.Busy != "" {
		return
	}
	state.Busy = id
	go func() {
		ctx, cancel := context.WithTimeout(a.appContext(), 15*time.Second)
		defer cancel()
		err := client.UpdateQueue(ctx, session, id, action)
		if a.window == nil {
			return
		}
		a.window.Update(func() {
			state.Busy = ""
			if err == nil {
				state.EditingID, state.EditText = "", ""
				return
			}
			a.notice = failure + "：" + err.Error()
		})
	}()
}

func actionButton(c *ui.Context, icon, label string, disabled bool, action func()) {
	button := ui.ButtonBase(c).Size(28, 28).Center().Shrink(0).Radius(14).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer).TextColor(labelCaption).Disabled(disabled)
	if !disabled && button.Hovered() {
		button.Background(c.Theme().SurfaceHover).TextColor(labelSecondary)
	}
	button.Children(func() { glyph(c, icon, 14) })
	if button.Clicked() && !disabled {
		action()
	}
}
