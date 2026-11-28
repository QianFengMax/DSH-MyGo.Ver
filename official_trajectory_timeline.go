package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"

	"github.com/egoist/mygo/ui"
)

// The interactive trajectory overview follows ui-trajectory's
// TrajectoryTimeline: one span per record in three lanes, wheel zoom around the
// pointer, left-drag focus ranges, right-drag panning, click-to-record and
// double-click/Escape reset (TrajectoryTimeline.tsx:240-610; timeline.ts:70-205).

type trajectoryTimelineSpan struct {
	start, end float64
	key        string
	group      int
	lane       int
	isError    bool
}

type trajectoryTimelineModel struct {
	start, end float64
	spans      []trajectoryTimelineSpan
	boundaries []float64
}

func trajectoryTimelineLane(message transcriptMessage) int {
	switch {
	case message.Tool != nil || message.Role == "tool":
		return 2
	case message.Role == "assistant" && message.Kind != "reasoning":
		return 1
	}
	return 0
}

func trajectoryTimelineKey(message transcriptMessage, index int) string {
	if message.ID != "" {
		return "event:" + message.ID
	}
	return "event:" + strconv.Itoa(index)
}

func (a *desktop) trajectoryTimelineModelFor(groups []trajectoryGroup, timed bool) trajectoryTimelineModel {
	if timed {
		if model := a.trajectoryTimedModel(groups); len(model.spans) >= 2 {
			return model
		}
	}
	var model trajectoryTimelineModel
	index := 0
	position := 0.0
	for groupIndex, group := range groups {
		first := true
		for _, event := range group.events {
			message := event.message
			key := trajectoryTimelineKey(message, index)
			index++
			model.spans = append(model.spans, trajectoryTimelineSpan{
				start: position, end: position + 1, key: key, group: groupIndex,
				lane: trajectoryTimelineLane(message), isError: message.Kind == "error",
			})
			if first && group.turn > 0 {
				model.boundaries = append(model.boundaries, position)
				first = false
			}
			position++
		}
	}
	model.start, model.end = 0, position
	if model.end <= model.start {
		model.end = model.start + 1
	}
	return model
}

func (a *desktop) trajectoryTimedModel(groups []trajectoryGroup) trajectoryTimelineModel {
	return a.trajectoryTimedModelMode(groups, true, true)
}

func (a *desktop) trajectoryTimedModelMode(groups []trajectoryGroup, actualDuration, compressIdle bool) trajectoryTimelineModel {
	var model trajectoryTimelineModel
	index := 0
	for groupIndex, group := range groups {
		for _, event := range group.events {
			key := trajectoryTimelineKey(event.message, index)
			index++
			at, ok := trajectoryEventTimestamp(a, event)
			if !ok {
				continue
			}
			start, end := float64(at), float64(at)
			if event.request != nil && event.message.Role == "assistant" && event.message.Tool == nil {
				start = float64(event.request.started)
				if event.request.completed > 0 {
					end = float64(event.request.completed)
				} else {
					end = start
				}
			} else if event.message.Tool != nil && len(event.raw) > 1 {
				var last trajectoryDurableEvent
				if json.Unmarshal(event.raw[len(event.raw)-1], &last) == nil {
					end = float64(last.Time)
				}
			}
			if end < start {
				end = start
			}
			model.spans = append(model.spans, trajectoryTimelineSpan{start: start, end: end, key: key, group: groupIndex, lane: trajectoryTimelineLane(event.message), isError: event.message.Kind == "error"})
		}
	}
	if len(model.spans) == 0 {
		return model
	}
	sort.SliceStable(model.spans, func(i, j int) bool { return model.spans[i].start < model.spans[j].start })
	removed, covered := 0.0, model.spans[0].start
	seen := map[int]bool{}
	for i := range model.spans {
		span := &model.spans[i]
		rawStart, rawEnd := span.start, span.end
		if compressIdle && rawStart > covered {
			removed += rawStart - covered
		}
		covered = math.Max(covered, rawEnd)
		span.start = rawStart - removed
		if actualDuration {
			span.end = rawEnd - removed
		} else {
			span.end = span.start
		}
		if !seen[span.group] {
			seen[span.group] = true
			model.boundaries = append(model.boundaries, span.start)
		}
		if i == 0 {
			model.start = span.start
			model.end = span.end
		} else {
			model.end = math.Max(model.end, span.end)
		}
	}
	if model.end <= model.start {
		model.end = model.start + 1
	}
	return model
}

func trajectoryClampFraction(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

// trajectoryTimelineInteractive draws the overview track and owns its pointer
// input. The model is rebuilt from the loaded transcript each frame; zoom and
// focus live in the view state so they survive rebuilds.
func (a *desktop) trajectoryTimelineInteractive(c *ui.Context, state *trajectoryViewState, groups []trajectoryGroup, rows []trajectoryDisplayRow) {
	model := a.trajectoryTimelineModelFor(groups, state.timelineDuration)
	if state.timelineDuration || state.timelineActualTime {
		model = a.trajectoryTimedModelMode(groups, state.timelineDuration, !state.timelineActualTime)
	}
	if len(model.spans) == 0 {
		return
	}
	full := model.end - model.start
	if full <= 0 {
		full = 1
	}
	start, end := model.start, model.end
	if state.timelineZoomEnd > state.timelineZoomStart {
		duration := math.Min(full, state.timelineZoomEnd-state.timelineZoomStart)
		start = math.Max(model.start, math.Min(state.timelineZoomStart, model.end-duration))
		end = start + duration
	}
	duration := end - start
	if duration <= 0 {
		duration = full
		start, end = model.start, model.end
	}
	windowWidth, _ := c.Size()
	trackWidth := float64(windowWidth - 2*trajectoryPagePad - 88)
	if trackWidth < 80 {
		trackWidth = 80
	}
	selectedKey := state.selected
	fraction := func(x float32) float64 {
		return trajectoryClampFraction(float64(x) / trackWidth)
	}
	domainAt := func(value float64) float64 { return start + value*duration }
	applyZoom := func(anchor float64, factor float64) {
		nextDuration := duration * factor
		minimum := math.Min(full, 4)
		if state.timelineDuration || state.timelineActualTime {
			minimum = math.Min(full, 20)
		}
		switch {
		case nextDuration >= full*0.999:
			state.timelineZoomStart, state.timelineZoomEnd = 0, 0
			return
		case nextDuration < minimum:
			nextDuration = minimum
		}
		anchorTime := start + anchor*duration
		nextStart := math.Max(model.start, math.Min(anchorTime-anchor*duration*factor, model.end-nextDuration))
		state.timelineZoomStart = nextStart
		state.timelineZoomEnd = nextStart + nextDuration
	}
	clearFocus := func() {
		state.timelineFocusSet = false
		state.timelineFocusKeys = nil
		state.timelineFocusStart, state.timelineFocusEnd = 0, 0
	}
	selectSpan := func(span trajectoryTimelineSpan) {
		state.selected = span.key
		state.selectedRequest = ""
		if span.group >= 0 && span.group < len(groups) && state.collapsedTurns != nil {
			delete(state.collapsedTurns, groups[span.group].turn)
		}
		found := false
		for i, row := range rows {
			if row.key != span.key || !row.hasEvent {
				continue
			}
			found = true
			state.list.ScrollTo(i, ui.Center)
			if row.event.message.Tool != nil {
				if state.expanded == nil {
					state.expanded = map[string]bool{}
				}
				state.expanded[span.key] = true
			}
			break
		}
		if !found {
			state.scrollGroup, state.scrollPending = span.group, true
		}
	}
	setFocus := func(lo, hi float64) {
		keys := make(map[string]bool)
		for _, span := range model.spans {
			if span.start <= hi && span.end >= lo {
				keys[span.key] = true
			}
		}
		if len(keys) == 0 {
			clearFocus()
			return
		}
		state.timelineFocusStart, state.timelineFocusEnd = lo, hi
		state.timelineFocusSet = true
		state.timelineFocusKeys = keys
	}
	spanColor := func(span trajectoryTimelineSpan) ui.Color {
		if span.isError {
			return c.Theme().Danger
		}
		if span.key == selectedKey {
			return c.Theme().Accent
		}
		switch span.lane {
		case 1:
			return c.Theme().Accent.Alpha(.6)
		case 2:
			return c.Theme().Accent.Alpha(.42)
		}
		return c.Theme().TextMuted.Alpha(.55)
	}

	bar := ui.Row(c).FillWidth().Shrink(0).Height(trajectoryTimelineHeight).Padding(0, trajectoryPagePad).
		Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, .5, 0).BorderColor(c.Theme().Border)
	bar.Children(func() {
		ui.Column(c).Width(22).Height(32).Justify(ui.Center).Gap(1).Children(func() {
			glyph(c, "think-outline-regular", 9).TextColor(c.Theme().TextMuted)
			glyph(c, "new-chat-outline-regular", 9).TextColor(c.Theme().TextMuted)
			glyph(c, "plugin-artwork-terminal", 9).TextColor(c.Theme().TextMuted)
		})
		track := ui.Box(c).Grow(1).Height(32).Radius(4).
			Label(officialStreamText(c, "轨迹时间线", "Trajectory timeline")).
			Description(officialStreamText(c, "水平拖动聚焦事件，滚轮缩放，右键拖动平移",
				"Drag horizontally to focus events; wheel to zoom; right-drag to pan")).
			Background(c.Theme().Surface.Alpha(.55)).Cursor(ui.CursorPointer)
		track.Bind(&state.timelineHandle)
		track.HandleInput(func(ev ui.InputEvent) bool {
			if width := state.timelineHandle.Bounds(c).W; width > 0 {
				trackWidth = float64(width)
			}
			switch ev.Kind {
			case ui.InputScroll:
				applyZoom(fraction(ev.X), math.Exp(float64(ev.DY)*0.0015))
				c.Invalidate()
				return true
			case ui.InputPointerDown:
				switch ev.Button {
				case 1:
					state.timelinePan = true
					state.timelinePanAnchorX = ev.X
					state.timelinePanStart = start
					return true
				case 0:
					if ev.Clicks >= 2 {
						clearFocus()
						state.timelineZoomStart, state.timelineZoomEnd = 0, 0
						c.Invalidate()
						return true
					}
					state.timelineDrag = true
					state.timelineDragAnchorX = ev.X
					state.timelineDragAnchor = domainAt(fraction(ev.X))
					state.timelineDragCurrent = state.timelineDragAnchor
					return true
				}
			case ui.InputPointerMove:
				state.timelineHover, state.timelineHoverOn = fraction(ev.X), true
				if state.timelinePan {
					delta := float64(ev.X-state.timelinePanAnchorX) / trackWidth * duration
					nextStart := math.Max(model.start, math.Min(state.timelinePanStart-delta, model.end-duration))
					state.timelineZoomStart = nextStart
					state.timelineZoomEnd = nextStart + duration
					return true
				}
				if state.timelineDrag {
					nextStart := start
					if state.timelineZoomEnd > state.timelineZoomStart {
						edge := math.Min(32, math.Max(1, trackWidth*.08))
						direction, strength := 0.0, 0.0
						if float64(ev.X) < edge {
							direction = -1
							strength = trajectoryClampFraction((edge - float64(ev.X)) / edge)
						} else if float64(ev.X) > trackWidth-edge {
							direction = 1
							strength = trajectoryClampFraction((float64(ev.X) - (trackWidth - edge)) / edge)
						}
						nextStart = math.Max(model.start, math.Min(start+direction*duration*.025*math.Max(.2, strength), model.end-duration))
						state.timelineZoomStart, state.timelineZoomEnd = nextStart, nextStart+duration
					}
					state.timelineDragCurrent = nextStart + fraction(ev.X)*duration
					c.Invalidate()
					return true
				}
				return true
			case ui.InputPointerUp:
				if ev.Canceled {
					state.timelinePan, state.timelineDrag = false, false
					c.Invalidate()
					return true
				}
				if state.timelinePan {
					state.timelinePan = false
					return true
				}
				if !state.timelineDrag {
					return false
				}
				state.timelineDrag = false
				releaseStart := start
				if state.timelineZoomEnd > state.timelineZoomStart {
					releaseStart = state.timelineZoomStart
				}
				lo, hi := state.timelineDragAnchor, releaseStart+fraction(ev.X)*duration
				if lo > hi {
					lo, hi = hi, lo
				}
				if math.Abs(float64(ev.X-state.timelineDragAnchorX)) < 3 {
					nearest := 0
					best := math.MaxFloat64
					point := lo
					for i, span := range model.spans {
						dist := math.Max(0, math.Max(span.start-point, point-span.end))
						if dist < best {
							best, nearest = dist, i
						}
					}
					if nearest < len(model.spans) {
						selectSpan(model.spans[nearest])
					}
					state.timelineFocusSet = false
					state.timelineFocusKeys = nil
				} else {
					setFocus(lo, hi)
				}
				c.Invalidate()
				return true
			case ui.InputKeyDown:
				if ev.Key == ui.KeyEscape {
					clearFocus()
					state.timelineZoomStart, state.timelineZoomEnd = 0, 0
					c.Invalidate()
					return true
				}
			}
			return false
		})
		track.Children(func() {
			for _, span := range model.spans {
				if span.end < start || span.start > end {
					continue
				}
				left := (span.start - start) / duration * 100
				width := (span.end - span.start) / duration * 100
				if width < 0.35 {
					width = 0.35
				}
				if left < 0 {
					width += left
					left = 0
				}
				if left+width > 100 {
					width = 100 - left
				}
				if width <= 0 {
					continue
				}
				ui.Box(c).Absolute().LeftPercent(float32(left)).WidthPercent(float32(width)).
					Top(float32(3 + span.lane*10)).Height(7).Radius(2).
					Background(spanColor(span))
			}
			for _, boundary := range model.boundaries {
				if boundary < start || boundary > end {
					continue
				}
				ui.Box(c).Absolute().LeftPercent(float32((boundary - start) / duration * 100)).
					Top(1).Height(30).Width(1).Background(c.Theme().Border)
			}
			if state.timelineFocusSet {
				lo, hi := state.timelineFocusStart, state.timelineFocusEnd
				if hi >= start && lo <= end {
					left := (math.Max(lo, start) - start) / duration * 100
					width := (math.Min(hi, end) - math.Max(lo, start)) / duration * 100
					ui.Box(c).Absolute().LeftPercent(float32(left)).WidthPercent(float32(width)).
						Top(0).Height(32).Background(c.Theme().Accent.Alpha(.12)).
						Border(.5, c.Theme().Accent.Alpha(.5))
				}
			}
			if state.timelineDrag {
				lo, hi := state.timelineDragAnchor, state.timelineDragCurrent
				if lo > hi {
					lo, hi = hi, lo
				}
				left := (math.Max(lo, start) - start) / duration * 100
				width := (math.Min(hi, end) - math.Max(lo, start)) / duration * 100
				ui.Box(c).Absolute().LeftPercent(float32(left)).WidthPercent(float32(math.Max(0, width))).
					Top(0).Height(32).Background(c.Theme().Accent.Alpha(.18)).
					Border(.5, c.Theme().Accent)
			}
			if state.timelineHoverOn && !state.timelineDrag {
				ui.Box(c).Absolute().LeftPercent(float32(state.timelineHover * 100)).
					Top(1).Height(30).Width(1).Background(c.Theme().TextMuted.Alpha(.7))
			}
		})
		ui.Column(c).Width(34).Height(32).Justify(ui.Center).Gap(2).Children(func() {
			for _, control := range []struct {
				label  string
				factor float64
			}{{"+", 0.5}, {"-", 2}} {
				button := ui.ButtonBase(c).Size(16, 14).Center().Radius(3).Label(control.label).
					Tooltip(officialStreamText(c, "缩放时间线", "Zoom timeline")).
					Cursor(ui.CursorPointer).TextColor(c.Theme().TextMuted)
				if button.Hovered() {
					button.Background(c.Theme().SurfaceHover).TextColor(c.Theme().Text)
				}
				button.Children(func() {
					appText(c, control.label).FontSize(11).FixedLineHeight(14)
				})
				if button.Clicked() {
					applyZoom(0.5, control.factor)
				}
			}
		})
	})
	zoomed := state.timelineZoomEnd > state.timelineZoomStart
	if state.timelineFocusSet || zoomed {
		ui.Row(c).FillWidth().Shrink(0).Height(22).Padding(0, trajectoryPagePad).Gap(6).
			AlignItems(ui.Center).Children(func() {
			if zoomed {
				small(c, fmt.Sprintf("%d%%", int(math.Round(full/duration*100)))).
					FontSize(11).TextColor(c.Theme().TextMuted)
				reset := ui.ButtonBase(c).Height(18).Padding(0, 6).Radius(4).
					Label(officialStreamText(c, "重置缩放", "Reset zoom")).
					Cursor(ui.CursorPointer).TextColor(c.Theme().TextMuted)
				reset.Children(func() {
					small(c, officialStreamText(c, "重置缩放", "Reset zoom")).FontSize(11)
				})
				if reset.Clicked() {
					state.timelineZoomStart, state.timelineZoomEnd = 0, 0
					c.Invalidate()
				}
			}
			if state.timelineFocusSet {
				small(c, fmt.Sprintf("%s %d", officialStreamText(c, "已聚焦", "Focused"), len(state.timelineFocusKeys))).
					FontSize(11).TextColor(c.Theme().TextMuted)
				clear := ui.ButtonBase(c).Height(18).Padding(0, 6).Radius(4).
					Label(officialStreamText(c, "清除", "Clear")).Cursor(ui.CursorPointer).TextColor(c.Theme().TextMuted)
				clear.Children(func() {
					small(c, officialStreamText(c, "清除", "Clear")).FontSize(11)
				})
				if clear.Clicked() {
					clearFocus()
				}
			}
			small(c, officialStreamText(c, "拖动选择范围，滚轮缩放，右键拖动平移", "Drag to focus, wheel to zoom, right-drag to pan")).
				FontSize(10).TextColor(c.Theme().TextMuted).Grow(1).SingleLine()
		})
	}
}
