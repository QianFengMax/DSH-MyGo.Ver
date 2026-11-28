package main

// The composer takeover cards for one pending human interaction. They port the
// official shared approval card (ui-approval ApprovalCard.tsx) and the question
// composer (ui-user-questions QuestionComposer.tsx), which both occupy the same
// seat above the input card instead of a full-width form block.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// questionRecommendSuffix is QuestionComposer.tsx's parseRecommendedLabel: the
// recommendation marker is display-only and never part of the answer value.
var questionRecommendSuffix = regexp.MustCompile(`(?i)\s*(?:\((?:recommended|推荐)\)|（(?:recommended|推荐)）)\s*$`)

func questionOptionCopy(label string) (string, bool) {
	if questionRecommendSuffix.MatchString(label) {
		return questionRecommendSuffix.ReplaceAllString(label, ""), true
	}
	return label, false
}

func (a *desktop) approvalCardView(c *ui.Context, pending *interaction) {
	warn := c.Theme().Warning
	dark := c.Theme().Dark
	title := strings.TrimSpace(pending.Text)
	if title == "" {
		tool := pending.ToolName
		if tool == "" {
			tool = strings.TrimPrefix(pending.Label, "DSH 请求授权 · ")
		}
		if tool == "" {
			title = "工具请求越权执行"
		} else {
			title = "工具 " + tool + " 请求越权执行"
		}
	}
	card := ui.Column(c).FillWidth().Radius(16).Clip().
		Border(1, warn.Alpha(.55)).Background(composerInputSurface(dark)).
		Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, .12))
	card.Children(func() {
		// ApprovalPanel.module.css .strip: warn tertiary fill, 10/16 inset,
		// 13/18 warn ink and the shared 8px state dot.
		ui.Row(c).FillWidth().Padding(10, 16).Gap(8).AlignItems(ui.Center).
			Background(warn.Alpha(.12)).Children(func() {
			ui.Box(c).Size(8, 8).Radius(4).Background(warn).Shrink(0)
			appText(c, officialText(c, "等待审批")).FontSize(13).FixedLineHeight(18).TextColor(warn)
		})
		// .body: 12/16/0, gap 6, the 15/24 500 headline and 13/20 description.
		ui.Column(c).FillWidth().Gap(6).Padding(12, 16, 0).Children(func() {
			appText(c, title).FontSize(15).FixedLineHeight(24).FontWeight(500).FillWidth()
			// conversation.approval.detail (ApprovalCommand.tsx): the shell or
			// terminal text the correlated tool call carries.
			if command := a.approvalToolCommand(pending.ID); command != "" {
				appText(c, command).Font(a.chatFonts().codeFamily).FontSize(13).
					FixedLineHeight(20).TextColor(c.Theme().TextMuted).FillWidth().MaxLines(4)
			}
		})
		// .actionRow: 14/16 inset, right-aligned outline reject + primary allow.
		ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Padding(14, 16).Children(func() {
			for i, choice := range pending.Choices {
				var button ui.Element
				if i == 0 {
					button = actionCardOutlineButton(c, choice.Label, pending.Submitting)
				} else {
					button = actionCardPrimaryButton(c, choice.Label, pending.Submitting)
				}
				if button.Clicked() && !pending.Submitting {
					a.respond(pending, choice.ID)
				}
			}
		})
	})
}

func (a *desktop) questionCardView(c *ui.Context, pending *interaction) {
	if len(pending.Questions) == 0 {
		return
	}
	if pending.Page < 0 {
		pending.Page = 0
	}
	if pending.Page >= len(pending.Questions) {
		pending.Page = len(pending.Questions) - 1
	}
	page := pending.Page
	q := &pending.Questions[page]
	dark := c.Theme().Dark
	last := page == len(pending.Questions)-1
	card := ui.Column(c).FillWidth().Radius(16).Clip().
		Border(0.5, officialBorderL2(dark)).Background(composerInputSurface(dark)).
		Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, .12))
	card.Children(func() {
		// .header: 20/20/0/24. The eyebrow (or the question title while
		// collapsed) leads; the countdown, 「慢慢回答」, collapse and close
		// actions trail, as QuestionComposer's headerActions.
		ui.Row(c).FillWidth().Padding(20, 20, 0, 24).Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				if pending.Minimized {
					appText(c, q.Question).FontSize(16).FixedLineHeight(22).
						FontWeight(500).MaxLines(2)
				} else if q.Header != "" {
					appText(c, q.Header).FontSize(11).FixedLineHeight(16).
						TextColor(c.Theme().TextMuted).SingleLine()
				}
			})
			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				if status := questionWaitStatus(pending); status != "" {
					appText(c, status).FontSize(12).FixedLineHeight(24).
						TextColor(c.Theme().TextMuted).Shrink(0)
				}
				if pending.Timed && !pending.Held && !pending.Continued && !pending.Engaged {
					if take := actionCardOutlineButton(c, "慢慢回答", false); take.Clicked() {
						pending.Held = true
						a.scheduleQuestionCountdown(pending)
						c.Invalidate()
					}
				}
				chevron, label := "chevron-down-outline-regular", "收起问题卡片"
				if pending.Minimized {
					chevron, label = "chevron-up-outline-regular", "展开问题卡片"
				}
				minimize := iconButton(c, chevron, label)
				minimize.Size(24, 24)
				if minimize.Clicked() {
					pending.Minimized = !pending.Minimized
					c.Invalidate()
				}
				close := iconButton(c, "close-outline-regular", "收起问题面板")
				close.Size(24, 24)
				if close.Clicked() {
					pending.Hidden = true
					c.Invalidate()
				}
			})
		})
		if pending.Minimized {
			return
		}
		// .body: the 16/22 title, detail, then one option row per choice. The
		// official card caps itself against the viewport and scrolls this body
		// so the header and footer actions stay reachable (QuestionComposer
		// .card max-height min(60vh, 520px), .body overflow-y auto).
		ui.Scroll(c).FillWidth().MaxHeight(380).Children(func() {
			ui.Column(c).FillWidth().Padding(0, 24).Gap(4).Children(func() {
				appText(c, q.Question).FontSize(16).FixedLineHeight(22).FontWeight(500).
					FillWidth().Margin(5, 0, 0, 0)
				if q.Detail != "" {
					appText(c, q.Detail).FontSize(13).FixedLineHeight(20).
						TextColor(c.Theme().TextMuted).FillWidth().MaxLines(6)
				}
				ui.Column(c).FillWidth().Gap(1).Padding(4, 0).Children(func() {
					for i := range q.Options {
						option := &q.Options[i]
						label, recommended := questionOptionCopy(option.Label)
						selected := option.Selected
						row := ui.ButtonBase(c).Row().FillWidth().MinHeight(40).
							Padding(8, 12, 8, 8).Gap(8).AlignItems(ui.Start).Radius(8).
							Label(label).Cursor(ui.CursorPointer)
						if selected {
							row.Background(c.Theme().SurfaceHover).Border(0.5, officialBorderL2(dark))
						} else if row.Hovered() {
							row.Background(c.Theme().SurfaceHover)
						}
						row.Children(func() {
							if q.MultiSelect {
								questionCheckbox(c, selected, dark)
							} else {
								questionNumber(c, i+1, dark)
							}
							ui.Column(c).Grow(1).MinWidth(0).AlignItems(ui.Stretch).Children(func() {
								ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
									appText(c, label).FontSize(14).FixedLineHeight(24).FontWeight(500)
									if recommended {
										appText(c, officialText(c, "推荐")).FontSize(11).FixedLineHeight(18).
											Padding(0, 4).Radius(4).Background(c.Theme().Accent.Alpha(.14)).
											TextColor(c.Theme().Accent).FontWeight(600)
									}
								})
								if option.Description != "" {
									appText(c, option.Description).FontSize(13).FixedLineHeight(20).
										TextColor(c.Theme().TextMuted).SingleLine()
								}
							})
						})
						if row.Clicked() {
							pending.Engaged = true
							a.scheduleQuestionCountdown(pending)
							q.Skipped = false
							if q.MultiSelect {
								option.Selected = !selected
							} else {
								for k := range q.Options {
									q.Options[k].Selected = k == i
								}
								q.Custom = ""
								if !last {
									pending.Page = page + 1
								}
							}
							pending.Notice = ""
							c.Invalidate()
						}
					}
				})
				// The custom-answer row shares the option row's shape; a single
				// question's typed answer clears its selection.
				row := ui.Row(c).FillWidth().MinHeight(40).Padding(8, 12, 8, 8).
					Gap(8).AlignItems(ui.Center).Radius(8)
				if q.Custom != "" {
					row.Background(c.Theme().SurfaceHover)
				}
				row.Children(func() {
					if q.MultiSelect {
						questionCheckbox(c, q.Custom != "", dark)
					} else {
						ui.Box(c).Size(20, 20).Center().Radius(4).
							Background(surfaceSelector(dark)).Shrink(0).Children(func() {
							glyph(c, "edit-outline-regular", 12).TextColor(c.Theme().TextMuted)
						})
					}
					field := ui.TextInputBase(c, &q.Custom).Label(officialText(c, "补充回答")).
						Placeholder("输入你的答案").FillWidth().Height(28).FontSize(14).
						Border(0, ui.Transparent).Background(ui.Transparent)
					if field.Changed() {
						pending.Engaged = true
						a.scheduleQuestionCountdown(pending)
						q.Skipped = false
						if !q.MultiSelect {
							for k := range q.Options {
								q.Options[k].Selected = false
							}
						}
						pending.Notice = ""
					}
				})
				if pending.Notice != "" {
					appText(c, pending.Notice).FontSize(13).FixedLineHeight(20).
						TextColor(c.Theme().Danger).FillWidth()
				}
			})
		})
		// .footer: the pager on the leading side, then Skip and the
		// continue/submit action.
		ui.Row(c).FillWidth().Padding(14, 20, 14, 20).Gap(8).AlignItems(ui.Center).Children(func() {
			prev := iconButton(c, "chevron-left-outline-regular", "上一题")
			prev.Disabled(page == 0 || pending.Submitting)
			if prev.Clicked() && page > 0 {
				pending.Page = page - 1
				pending.Notice = ""
				c.Invalidate()
			}
			appText(c, fmt.Sprintf("%d / %d", page+1, len(pending.Questions))).FontSize(14).
				FixedLineHeight(24).FontWeight(500).TextColor(c.Theme().TextMuted)
			next := iconButton(c, "chevron-right-outline-regular", "下一题")
			next.Disabled(last || pending.Submitting)
			if next.Clicked() && !last {
				pending.Page = page + 1
				pending.Notice = ""
				c.Invalidate()
			}
			ui.Spacer(c)
			if skip := actionCardOutlineButton(c, "跳过", pending.Submitting); skip.Clicked() && !pending.Submitting {
				q.Skipped = true
				q.Custom = ""
				for k := range q.Options {
					q.Options[k].Selected = false
				}
				if last {
					a.respond(pending, "")
				} else {
					pending.Page = page + 1
				}
				pending.Notice = ""
				c.Invalidate()
			}
			label := "下一题"
			if last {
				label = "提交回答"
			}
			answered := q.Skipped || q.Custom != "" || questionOptionSelected(q)
			action := actionCardPrimaryButton(c, label, pending.Submitting || (!answered && !last))
			if action.Clicked() && !pending.Submitting {
				if last {
					a.respond(pending, "")
				} else if answered {
					pending.Page = page + 1
					pending.Notice = ""
					c.Invalidate()
				}
			}
		})
	})
}

// pendingQuestionFor finds the Session's live question card for one tool call,
// which reopens from that call's transcript row after a hide.
func (a *desktop) pendingQuestionFor(callID string) *interaction {
	p := a.pending[a.sessionID]
	if p != nil && p.ID == callID && len(p.Questions) > 0 {
		return p
	}
	return nil
}

// questionWaitStatus is the header's countdown/answered copy
// (QuestionComposer wait.* and review.status).
func questionWaitStatus(p *interaction) string {
	if p.Continued {
		return "已继续工作，仍可回答"
	}
	if p.Held || p.Engaged {
		return "会一直等你回答"
	}
	if p.Timed && !p.Deadline.IsZero() {
		seconds := int(math.Ceil(time.Until(p.Deadline).Seconds()))
		if seconds < 0 {
			seconds = 0
		}
		return fmt.Sprintf("%d 秒后继续工作", seconds)
	}
	return ""
}

// scheduleQuestionCountdown ticks the Client countdown once a Host attachWait
// frame supplies the remaining duration. Held, engaged, continued and
// untimed cards never schedule one.
func (a *desktop) scheduleQuestionCountdown(p *interaction) {
	if p.countdown != nil {
		p.countdown.Stop()
		p.countdown = nil
	}
	if a.window == nil || !p.Timed || p.Continued || p.Held || p.Engaged || p.Deadline.IsZero() {
		return
	}
	remaining := time.Until(p.Deadline)
	if remaining <= 0 {
		a.questionCountdownExpired(p)
		return
	}
	delay := min(remaining, time.Second)
	p.countdown = time.AfterFunc(delay, func() {
		if a.ctx.Err() != nil {
			return
		}
		a.window.Update(func() {
			if a.pending[a.sessionID] != p {
				return
			}
			if time.Until(p.Deadline) <= 0 {
				a.questionCountdownExpired(p)
				return
			}
			a.scheduleQuestionCountdown(p)
		})
	})
}

// questionCountdownExpired settles the foreground wait with ASK_TIMED_OUT
// while keeping the card answerable through the continued path
// (QuestionComposer timeout -> channel.reject).
func (a *desktop) questionCountdownExpired(p *interaction) {
	if p.Continued || p.Submitting {
		return
	}
	p.Continued = true
	p.Deadline = time.Time{}
	if p.countdown != nil {
		p.countdown.Stop()
		p.countdown = nil
	}
	client, session := a.client, a.sessionID
	if client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
		defer cancel()
		if err := client.TimeoutQuestion(ctx, session, p.ID); err != nil {
			a.window.Update(func() {
				if a.pending[session] == p {
					p.Continued = false
					p.Notice = "无法结束计时：" + err.Error()
				}
			})
		}
	}()
}

func (a *desktop) approvalToolCommand(callID string) string {
	if callID == "" {
		return ""
	}
	for _, message := range a.transcript.rows {
		tool := message.Tool
		if tool == nil || tool.CallID != callID {
			continue
		}
		if shortToolName(tool.Name) == "terminal_send" {
			var args struct {
				Text string `json:"text"`
			}
			if json.Unmarshal(tool.Args, &args) == nil {
				return strings.TrimSpace(args.Text)
			}
			return ""
		}
		if isTerminalTool(tool.Name) {
			return strings.TrimSpace(toolCommand(tool))
		}
		return ""
	}
	return ""
}

func questionOptionSelected(q *questionForm) bool {
	for _, option := range q.Options {
		if option.Selected {
			return true
		}
	}
	return false
}

func questionNumber(c *ui.Context, number int, dark bool) {
	ui.Box(c).Size(20, 20).Center().Radius(4).Shrink(0).
		Background(surfaceSelector(dark)).Children(func() {
		appText(c, strconv.Itoa(number)).FontSize(12).FixedLineHeight(18).
			FontWeight(500).TextColor(c.Theme().TextMuted)
	})
}

func questionCheckbox(c *ui.Context, checked bool, dark bool) {
	box := ui.Box(c).Size(14, 14).Center().Radius(4).Shrink(0)
	if checked {
		box.Background(c.Theme().Text).Children(func() {
			glyph(c, "check-outline-regular", 12).TextColor(c.Theme().Background)
		})
	} else {
		box.Border(0.5, officialBorderL3(dark))
	}
}
