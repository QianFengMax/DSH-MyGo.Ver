package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// ContextMeter (ui-conversation ContextMeter.tsx + ContextMeter.module.css): a
// 14px ring whose arc is the provider-exact occupancy percent, followed by the
// percentage; the trigger is a 12/20 tertiary pill (1px 8px padding, 8px
// corners) that opens a 264px panel with the reading, the used/window figures,
// and a 4px occupancy bar. The breakdown legend only renders when the
// contextBreakdown projection exists, which our bridge does not project yet.
var contextRingCache = map[int]*ui.SVG{}

func contextRingSVG(percent int) *ui.SVG {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	if cached, ok := contextRingCache[percent]; ok {
		return cached
	}
	// Ring geometry from ContextMeter.tsx:14-19: 14px viewBox, r 5.5, 2px
	// stroke, fill arc drawn from -90° with a dash of circumference*percent.
	const radius = 5.5
	circumference := 2 * math.Pi * radius
	dash := circumference * float64(percent) / 100
	// Track uses --dsw-alias-border-l3 (white 12%), fill --dsw-alias-label-tertiary.
	markup := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 14 14"><circle cx="7" cy="7" r="%.1f" fill="none" stroke="#ffffff1f" stroke-width="2"/><circle cx="7" cy="7" r="%.1f" fill="none" stroke="#81858c" stroke-width="2" stroke-linecap="round" stroke-dasharray="%.4f %.4f" transform="rotate(-90 7 7)"/></svg>`,
		radius, radius, dash, circumference)
	svg, err := ui.ParseSVG([]byte(markup))
	if err != nil {
		return nil
	}
	contextRingCache[percent] = svg
	return svg
}

// contextMeter renders the dock's trailing occupancy control.
func (a *desktop) contextMeter(c *ui.Context) {
	used, capacity, percent, known := a.sessionMeta.Context.Occupancy()
	if !known {
		return
	}
	pill := ui.ButtonBase(c).Row().AlignItems(ui.Center).Gap(6).Padding(1, 8).Radius(8).
		Label(fmt.Sprintf("上下文已用 %d%%", percent)).Tooltip(fmt.Sprintf("~%s / %s token",
		compactTokenCount(used), compactTokenCount(capacity))).Cursor(ui.CursorPointer)
	if a.contextMeterOpen || pill.Hovered() {
		pill.Background(c.Theme().SurfaceHover)
	}
	pill.Children(func() {
		if ring := contextRingSVG(percent); ring != nil {
			ui.Image(c, ring).Size(14, 14).Fit(ui.Contain)
		}
		appText(c, fmt.Sprintf("%d%%", percent)).FontSize(12).FixedLineHeight(20).TextColor(labelCaption)
	})
	if pill.Clicked() {
		a.contextMeterOpen = !a.contextMeterOpen
	}
	ui.PopoverBase(c, pill, &a.contextMeterOpen, func(panel ui.Element) {
		panel.Column().Width(264).MaxWidthPercent(92).Padding(12).Radius(16).
			Background(a.adaptiveSurface(c, "#28282b")).Border(.5, c.Theme().Border).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				appText(c, officialText(c, "上下文已用")).FontSize(12).FixedLineHeight(20).TextColor(c.Theme().TextMuted)
				appText(c, fmt.Sprintf("%d%%", percent)).FontSize(12).FontWeight(500).FixedLineHeight(20).TextColor(c.Theme().Text)
				ui.Spacer(c)
				appText(c, fmt.Sprintf("~%s / %s", compactTokenCount(used), compactTokenCount(capacity))).
					FontSize(12).FontWeight(500).FixedLineHeight(20).TextColor(c.Theme().Text)
			})
			// .bar: 4px tall, 999px corners, hover-track fill, 10px/12px margins.
			track := ui.Row(c).FillWidth().Height(4).Margin(10, 0, 12, 0).Radius(999).
				Background(c.Theme().SurfaceHover)
			if percent > 0 {
				// The bar spans the panel content box (264px panel minus 2*12px padding).
				width := float32(264-24) * float32(percent) / 100
				track.Children(func() {
					ui.Box(c).Width(width).Height(4).Radius(2).Background(labelCaption)
				})
			}
		})
	})
}
