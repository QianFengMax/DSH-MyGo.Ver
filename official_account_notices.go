package main

import (
	"encoding/json"
	"time"

	"github.com/egoist/mygo/ui"
)

// The published account client owns a server-ordered stack and acknowledges only
// notices that have actually been painted. Nothing is persisted by the UI.
type accountBonusNotice struct {
	Title     string `json:"title"`
	OrderID   string `json:"orderId"`
	ExpiresAt string `json:"expiresAt"`
	Message   string `json:"message"`
}
type accountBonusState struct {
	generation uint64
	request    uint64
	accountID  string
	notices    []accountBonusNotice
	pending    []string
	reported   map[string]bool
	seenOrder  string
	ackBusy    bool
	ackDelay   time.Duration
	ackTimer   *time.Timer
}

func accountBonusExpired(value string, now time.Time) bool {
	if value == "" {
		return false
	}
	expires, err := time.Parse(time.RFC3339Nano, value)
	return err == nil && !expires.After(now)
}
func (a *desktop) resetAccountBonuses() {
	b := &a.account.bonuses
	if b.ackTimer != nil {
		b.ackTimer.Stop()
	}
	generation := b.generation + 1
	*b = accountBonusState{generation: generation}
}
func (a *desktop) refreshAccountBonuses() {
	b := &a.account.bonuses
	b.request++
	generation, request := b.generation, b.request
	a.accountCall("account", "getUnnotifiedBonuses", []any{a.accountMetadata()}, func(raw json.RawMessage, err error) {
		if err != nil || generation != b.generation || request != b.request || a.account.view == nil || a.account.view.Status != "credential-stored" {
			return
		}
		var batch *struct {
			AccountID string               `json:"accountId"`
			Bonuses   []accountBonusNotice `json:"bonuses"`
		}
		if json.Unmarshal(raw, &batch) != nil || batch == nil {
			return
		}
		if b.accountID != batch.AccountID {
			b.generation++
			if b.ackTimer != nil {
				b.ackTimer.Stop()
			}
			b.accountID = batch.AccountID
			b.pending = nil
			b.reported = map[string]bool{}
			b.ackBusy = false
			b.ackDelay = 0
			b.seenOrder = ""
			b.notices = nil
		}
		candidates := []accountBonusNotice{}
		for _, notice := range batch.Bonuses {
			if notice.OrderID != "" && !accountBonusExpired(notice.ExpiresAt, time.Now()) {
				candidates = append(candidates, notice)
			}
		}
		if len(candidates) > 0 {
			b.notices = candidates
		} else if len(b.notices) > 0 && b.reported[b.notices[0].OrderID] {
			b.notices = b.notices[:1]
		} else {
			b.notices = nil
		}
	})
}
func (a *desktop) accountBonusShown(orderID string) {
	b := &a.account.bonuses
	if b.accountID == "" || b.reported[orderID] {
		return
	}
	if b.reported == nil {
		b.reported = map[string]bool{}
	}
	b.reported[orderID] = true
	b.pending = append(b.pending, orderID)
	a.ackAccountBonus()
}
func (a *desktop) ackAccountBonus() {
	b := &a.account.bonuses
	if b.ackBusy || len(b.pending) == 0 || b.accountID == "" {
		return
	}
	generation, accountID, orderID := b.generation, b.accountID, b.pending[0]
	b.ackBusy = true
	a.accountCall("account", "ackBonusNotified", []any{accountID, orderID, a.accountMetadata()}, func(raw json.RawMessage, err error) {
		if generation != b.generation || b.accountID != accountID {
			return
		}
		b.ackBusy = false
		if err != nil {
			if b.ackDelay <= 0 {
				b.ackDelay = time.Second
			}
			delay := b.ackDelay
			b.ackDelay = min(delay*2, time.Minute)
			if a.window != nil {
				b.ackTimer = time.AfterFunc(delay, func() {
					if a.ctx.Err() == nil {
						a.window.Update(func() { a.ackAccountBonus() })
					}
				})
			}
			return
		}
		var accepted bool
		_ = json.Unmarshal(raw, &accepted)
		if len(b.pending) > 0 && b.pending[0] == orderID {
			b.pending = b.pending[1:]
		}
		b.ackDelay = time.Second
		if accepted {
			a.ackAccountBonus()
		}
	})
}
func (a *desktop) accountNotices(c *ui.Context, anchor ui.Element) {
	b := &a.account.bonuses
	for len(b.notices) > 0 && accountBonusExpired(b.notices[0].ExpiresAt, time.Now()) {
		b.notices = b.notices[1:]
	}
	if len(b.notices) == 0 || a.account.view == nil || a.account.view.Status != "credential-stored" {
		b.seenOrder = ""
		return
	}
	notice := b.notices[0]
	width, _ := c.Size()
	bounds := anchor.Bounds()
	if bounds.W <= 0 || c.WindowHidden() {
		return
	}
	if b.seenOrder != notice.OrderID {
		b.seenOrder = notice.OrderID
		c.After(time.Millisecond * 16)
	} else {
		a.accountBonusShown(notice.OrderID)
	}
	ui.Overlay(c, func() {
		ui.Column(c).Absolute().Left(max(float32(8), min(bounds.X, width-288))).Bottom(max(float32(8), func() float32 { _, height := c.Size(); return height - bounds.Y + 4 }())).Width(min(float32(280), width-16)).Padding(20).Gap(2).Radius(16).Background(c.Theme().Surface).Shadow(0, 6, 20, 0, ui.RGBA(0, 0, 0, .18)).Label(officialText(c, "赠金通知")).Children(func() {
			title := notice.Title
			if title == "" {
				title = "赠金已到账"
			}
			ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(2).Children(func() {
				glyph(c, "warning-outline-regular", 14).TextColor(c.Theme().Accent)
				appText(c, title).FontSize(14).FontWeight(500).FixedLineHeight(20).Grow(1).MinWidth(0)
				if iconButton(c, "close-outline-regular", "关闭赠金通知").Size(18, 18).Clicked() {
					a.accountBonusShown(notice.OrderID)
					if len(b.notices) > 0 && b.notices[0].OrderID == notice.OrderID {
						b.notices = b.notices[1:]
					}
					b.seenOrder = ""
				}
			})
			appText(c, notice.Message).FontSize(14).FixedLineHeight(22).TextColor(c.Theme().TextMuted).FillWidth()
		})
	})
}
