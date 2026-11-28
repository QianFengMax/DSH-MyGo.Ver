package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Stat dialogs from ui-chat StatsPills.tsx + stat-dialog.module.css: the
// Activity pill opens 会话统计 (model/tool time, TTFT, TPS) and the Usage pill
// opens Token 用量 (cache hit and the three prompt-side buckets plus output).
// The panel is 16px padded, radius lg, menu surface, 12/18 secondary copy, a
// primary-weight heading with a tabular headline value, a hairline rule, and a
// two-column detail grid (min 76px label column, 6px/16px gaps).
func (a *desktop) statDialogView(c *ui.Context) {
	if a.statDialog == "" {
		return
	}
	open := true
	pageDialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .50))
		panel.Column().Width(320).MaxWidthPercent(92).Padding(16).Radius(16).
			Background(a.adaptiveSurface(c, "#28282b")).Border(.5, c.Theme().Border).Children(func() {
			switch a.statDialog {
			case "activity":
				a.activityStatDialog(c)
			case "usage":
				a.usageStatDialog(c)
			}
		})
	})
	if !open {
		a.statDialog = ""
	}
}

// statDialogTitle is the heading row: icon, section name, headline value.
func statDialogTitle(c *ui.Context, icon, label, value string) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Margin(0, 0, 8, 0).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).MinWidth(0).Children(func() {
			glyph(c, icon, 14).TextColor(c.Theme().Text)
			appText(c, label).FontSize(12).FontWeight(500).FixedLineHeight(18).TextColor(c.Theme().Text).SingleLine()
		})
		if value != "" {
			appText(c, value).FontSize(12).FontWeight(500).FixedLineHeight(18).TextColor(c.Theme().Text).SingleLine()
		}
	})
	ui.Box(c).FillWidth().Height(.5).Margin(0, 0, 10, 0).Background(c.Theme().Border)
}

// statDialogRow is one detail row of the two-column grid.
func statDialogRow(c *ui.Context, label, value string) {
	ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Gap(16).Children(func() {
		appText(c, label).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().TextMuted).MinWidth(76)
		appText(c, value).FontSize(12).FixedLineHeight(18).TextColor(labelSecondary).SingleLine()
	})
}

func (a *desktop) activityStatDialog(c *ui.Context) {
	activity := a.sessionMeta.Activity
	counts := officialTemplate(c, "{turns} 轮 {steps} 步", "turns", "0", "steps", "0")
	speed, speedKnown := 0.0, false
	if activity != nil {
		counts = officialTemplate(c, "{turns} 轮 {steps} 步",
			"turns", fmt.Sprintf("%d", activity.Turns), "steps", fmt.Sprintf("%d", activity.Steps))
		speed, speedKnown = activity.DecodeSpeed()
	}
	statDialogTitle(c, "gauge-outline-regular", officialText(c, "会话统计"), counts)
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		if activity != nil && activity.LLMMs > 0 {
			statDialogRow(c, officialText(c, "模型用时"), durationCompact(activity.LLMMs))
		}
		if activity != nil && activity.ToolMs > 0 {
			statDialogRow(c, officialText(c, "工具调用用时"), durationCompact(activity.ToolMs))
		}
		if activity != nil && activity.TTFTSteps > 0 {
			statDialogRow(c, officialText(c, "首 token 平均（TTFT）"), durationCompact(activity.TTFTMs/float64(activity.TTFTSteps)))
		}
		if speedKnown {
			precision := 0
			if speed < 10 {
				precision = 1
			}
			statDialogRow(c, officialText(c, "输出速度（TPS）"), fmt.Sprintf("%.*f tok/s", precision, speed))
		}
	})
}

func (a *desktop) usageStatDialog(c *ui.Context) {
	usage := a.sessionMeta.Usage
	if usage == nil {
		return
	}
	total := usage.TotalTokens()
	statDialogTitle(c, "database-outline-regular", officialText(c, "Token 用量"), exactTokens(total))
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		if ratio, known := usage.CacheHit(); known {
			statDialogRow(c, officialText(c, "缓存命中"), ratio+"%")
		}
		statDialogRow(c, officialText(c, "未缓存输入"), exactTokens(usage.UncachedInputTokens))
		statDialogRow(c, officialText(c, "缓存读取"), exactTokens(usage.CacheReadTokens))
		if usage.CacheWriteTokens != 0 {
			statDialogRow(c, officialText(c, "缓存写入"), exactTokens(usage.CacheWriteTokens))
		}
		statDialogRow(c, officialText(c, "输出"), exactTokens(usage.OutputTokens))
	})
}

// durationCompact mirrors StatsPills.formatDuration: one decimal below a
// minute, whole minutes plus seconds above it.
func durationCompact(ms float64) string {
	seconds := ms / 1000
	if seconds < 60 {
		return fmt.Sprintf("%.1fs", seconds)
	}
	whole := int64(seconds + 0.5)
	return fmt.Sprintf("%dm%ds", whole/60, whole%60)
}

// exactTokens groups an exact token count with thousands separators
// (StatsPills.formatExactTokens).
func exactTokens(value int64) string {
	text := fmt.Sprintf("%d", value)
	if value < 1000 && value > -1000 {
		return text
	}
	negative := strings.HasPrefix(text, "-")
	if negative {
		text = text[1:]
	}
	var groups []string
	for len(text) > 3 {
		groups = append([]string{text[len(text)-3:]}, groups...)
		text = text[:len(text)-3]
	}
	groups = append([]string{text}, groups...)
	joined := strings.Join(groups, ",")
	if negative {
		return "-" + joined
	}
	return joined
}
