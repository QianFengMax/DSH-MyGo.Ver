package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Message clocks mirror ui-chat's MessageIconActions: the user row's clock is
// 13px/24px with 12px padding on its right and sits before the copy control;
// the assistant tail's clock is 12px (secondary - 1px), joins the end info with
// an 8px gap and an 8px left margin, and sits after the icons
// (MessageIconActions.module.css:13-37, :100-104 of the component).
const (
	messageUserClockSize      = float32(13)
	messageAssistantClockSize = float32(12)
	messageClockLineHeight    = float32(24)
)

// messageTimestamp finds the event time recorded for a durable message row.
// Rows of one assistant message carry the message seq with a block suffix, so
// the id is cut at its first colon. Live blocks have no durable event yet and
// therefore no clock, as MessageIconActions.tsx:50-54 omits time for transient
// messages.
func (a *desktop) messageTimestamp(m transcriptMessage) (int64, bool) {
	if m.Live {
		return 0, false
	}
	id := m.ID
	if i := strings.IndexByte(id, ':'); i >= 0 {
		id = id[:i]
	}
	seq, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return 0, false
	}
	ms, ok := a.sessionMeta.messageTimes[seq]
	if !ok || ms <= 0 {
		return 0, false
	}
	return ms, true
}

// messageClockText is ui-chat's message-chrome.ts:86-99 formatMessageClock:
// today is HH:mm, an earlier day this year adds the localized month/day, and
// another year adds the year. Templates follow the official dictionaries
// (ui-chat/src/client/locale.ts's clock.md/clock.ymd).
func messageClockText(ms int64, now time.Time, english bool) string {
	stamp := time.UnixMilli(ms)
	clock := fmt.Sprintf("%02d:%02d", stamp.Hour(), stamp.Minute())
	sameDay := stamp.Year() == now.Year() && stamp.Month() == now.Month() && stamp.Day() == now.Day()
	if sameDay {
		return clock
	}
	if english {
		if stamp.Year() == now.Year() {
			return fmt.Sprintf("%d/%d %s", int(stamp.Month()), stamp.Day(), clock)
		}
		return fmt.Sprintf("%d-%02d-%02d %s", stamp.Year(), int(stamp.Month()), stamp.Day(), clock)
	}
	if stamp.Year() == now.Year() {
		return fmt.Sprintf("%d月%d日 %s", int(stamp.Month()), stamp.Day(), clock)
	}
	return fmt.Sprintf("%d年%d月%d日 %s", stamp.Year(), int(stamp.Month()), stamp.Day(), clock)
}

// messageClockNow is the reference instant for the date-aware clock; a test
// pins it so a run at midnight cannot turn today's HH:mm into a date label.
var messageClockNow = time.Now

// messageClockView draws one clock inside a message's 28px actions row.
func (a *desktop) messageClockView(c *ui.Context, m transcriptMessage, assistant bool) {
	ms, ok := a.messageTimestamp(m)
	if !ok {
		return
	}
	text := messageClockText(ms, messageClockNow(), officialLanguageID(c.Locale()) == "en")
	if assistant {
		ui.Row(c).Gap(8).Margin(8, 0, 0, 0).AlignItems(ui.Center).Shrink(0).Children(func() {
			messageClockTextElement(c, text, true)
		})
		return
	}
	messageClockTextElement(c, text, false)
}

func messageClockTextElement(c *ui.Context, text string, assistant bool) {
	label := appText(c, text).FixedLineHeight(messageClockLineHeight).
		TextColor(labelCaption).Shrink(0).SingleLine()
	if assistant {
		label.FontSize(messageAssistantClockSize)
		return
	}
	label.FontSize(messageUserClockSize).Padding(0, 12, 0, 0)
}
