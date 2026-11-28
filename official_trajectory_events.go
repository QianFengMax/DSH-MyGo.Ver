package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// trajectoryLogState retains durable envelopes independently of the chat projection.
// Request facts and superseded surface records must remain inspectable.
type trajectoryLogState struct {
	session    string
	events     map[int64]trajectoryDurableEvent
	hasMore    *bool
	generation uint64
}

type trajectoryDurableEvent struct {
	Seq        int64           `json:"seq"`
	Time       int64           `json:"time"`
	Type       string          `json:"type"`
	Data       json.RawMessage `json:"data"`
	SurfaceOp  json.RawMessage `json:"surfaceOp"`
	raw        json.RawMessage
	turn, step int
}

type trajectoryRequestRecord struct {
	number                             int
	key, purpose, status               string
	seq, resultSeq, started, completed int64
	turn, step                         int
	prompt, previous                   json.RawMessage
	raw                                []json.RawMessage
}

func (a *desktop) resetTrajectoryLog() {
	a.trajectoryLog = trajectoryLogState{session: a.sessionID, events: make(map[int64]trajectoryDurableEvent), generation: a.trajectoryLog.generation + 1}
	a.trajectorySession = ""
}

func (a *desktop) applyTrajectoryEvent(raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	if a.trajectoryLog.session != a.sessionID || a.trajectoryLog.events == nil {
		a.resetTrajectoryLog()
	}
	var wrapper struct {
		Event   json.RawMessage   `json:"event"`
		Records []json.RawMessage `json:"records"`
		Seq     *int64            `json:"seq"`
		Type    string            `json:"type"`
		HasMore *bool             `json:"hasMore"`
	}
	if json.Unmarshal(raw, &wrapper) != nil {
		return
	}
	if wrapper.Type == "transient" {
		return
	}
	if wrapper.HasMore != nil {
		value := *wrapper.HasMore
		a.trajectoryLog.hasMore = &value
	}
	if len(wrapper.Records) > 0 {
		for _, record := range wrapper.Records {
			a.applyTrajectoryEvent(record)
		}
		return
	}
	if len(wrapper.Event) > 0 {
		a.applyTrajectoryEvent(wrapper.Event)
		return
	}
	var event trajectoryDurableEvent
	if wrapper.Seq == nil || json.Unmarshal(raw, &event) != nil || event.Type == "" {
		return
	}
	// Control snapshots and transient stream records do not own a log sequence.
	if !strings.Contains(event.Type, "/") || strings.HasPrefix(event.Type, "chunkrow/") || event.Type == "assistant/live-chunk" {
		return
	}
	event.raw = append(json.RawMessage(nil), raw...)
	a.trajectoryLog.events[event.Seq] = event
}

func (a *desktop) trajectoryDurableEvents() []trajectoryDurableEvent {
	result := make([]trajectoryDurableEvent, 0, len(a.trajectoryLog.events))
	for _, event := range a.trajectoryLog.events {
		result = append(result, event)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Seq < result[j].Seq })
	turn, step := -1, 0
	for i := range result {
		var data struct {
			Turn *int `json:"turn"`
			Step int  `json:"step"`
		}
		_ = json.Unmarshal(result[i].Data, &data)
		if result[i].Type == "turn/start" {
			turn, step = -1, 0
		}
		if data.Turn != nil {
			turn = *data.Turn
		}
		if data.Step > 0 {
			step = data.Step
		}
		if result[i].Type == "step/start" && data.Step == 0 {
			step++
		}
		result[i].turn, result[i].step = turn, step
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(result[i].Data, &fields)
		if string(fields["turn"]) == "null" {
			result[i].turn = -1
		}
		if strings.HasPrefix(result[i].Type, "compaction/") {
			result[i].step = 0
		}
		if result[i].Type == "turn/end" {
			turn, step = -1, 0
		}
	}
	return result
}

func trajectoryPromptJSON(system string, config, tools json.RawMessage) json.RawMessage {
	value := map[string]any{"system": system}
	if json.Valid(config) {
		value["config"] = config
	}
	if json.Valid(tools) {
		value["tools"] = tools
	}
	raw, _ := json.Marshal(value)
	return raw
}

func trajectoryEventMessageText(raw json.RawMessage) string {
	var value struct {
		Message json.RawMessage `json:"message"`
		Text    string          `json:"text"`
		Summary string          `json:"summary"`
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if json.Unmarshal(raw, &value) != nil {
		return string(raw)
	}
	if len(value.Message) > 0 {
		return trajectoryEventMessageText(value.Message)
	}
	parts := []string{}
	for _, block := range value.Content {
		if block.Text != "" {
			parts = append(parts, block.Text)
		}
	}
	return firstNonempty(strings.Join(parts, "\n"), value.Text, value.Summary)
}

// trajectoryRequests rebuilds historical request prompts in sequence order, so
// prepending history can supply a header without borrowing the current schema.
func trajectoryRequests(events []trajectoryDurableEvent) []trajectoryRequestRecord {
	requests := []trajectoryRequestRecord{}
	byKey := map[string]int{}
	current := -1
	var config, tools json.RawMessage
	previous := map[string]json.RawMessage{}
	systemSections := map[int64]string{}
	replacements := map[int64]int64{}
	uncertain := false
	systemKnown := len(events) > 0 && events[0].Seq == 0
	snapshotPrompt := func() json.RawMessage {
		positions := []int64{}
		for at := range systemSections {
			positions = append(positions, at)
		}
		sort.Slice(positions, func(i, j int) bool { return positions[i] < positions[j] })
		parts := []string{}
		for _, at := range positions {
			if systemSections[at] != "" {
				parts = append(parts, systemSections[at])
			}
		}
		raw := trajectoryPromptJSON(strings.Join(parts, "\n\n"), config, tools)
		if uncertain || !systemKnown {
			var value map[string]any
			_ = json.Unmarshal(raw, &value)
			value["system"] = nil
			raw = trajectoryJSONBytes(value)
		}
		return raw
	}
	add := func(event trajectoryDurableEvent, purpose, key string) int {
		request := trajectoryRequestRecord{number: len(requests) + 1, key: key, purpose: purpose, status: "running", seq: event.Seq, started: event.Time, turn: event.turn, step: event.step, prompt: snapshotPrompt(), previous: previous[purpose], raw: []json.RawMessage{event.raw}}
		if purpose == "compaction" {
			request.step = 0
			request.prompt = trajectoryJSONBytes(map[string]any{"config": map[string]any{"purpose": "compaction"}, "system": nil})
		}
		requests = append(requests, request)
		index := len(requests) - 1
		byKey[key] = index
		return index
	}
	finish := func(index int, event trajectoryDurableEvent) {
		request := &requests[index]
		request.completed = event.Time
		request.status = "complete"
		request.raw = append(request.raw, event.raw)
		var data struct {
			Error  json.RawMessage `json:"error"`
			Reason json.RawMessage `json:"reason"`
		}
		_ = json.Unmarshal(event.Data, &data)
		if (len(data.Error) > 0 && string(data.Error) != "null") || strings.Contains(string(data.Reason), "error") || strings.Contains(string(data.Reason), "aborted") {
			request.status = "error"
		}
		previous[request.purpose] = append(json.RawMessage(nil), request.prompt...)
	}
	for _, event := range events {
		position := event.Seq
		if len(event.SurfaceOp) > 0 && string(event.SurfaceOp) != "\"append\"" && string(event.SurfaceOp) != "null" {
			var op struct {
				Start int64 `json:"startSeq"`
				End   int64 `json:"endSeq"`
			}
			if json.Unmarshal(event.SurfaceOp, &op) == nil {
				lo, hi := op.Start, op.End
				if at, ok := replacements[lo]; ok {
					lo = at
				}
				if at, ok := replacements[hi]; ok {
					hi = at
				}
				if len(events) > 0 && (lo < events[0].Seq || hi < events[0].Seq) {
					uncertain = true
				}
				position = lo
				for at := range systemSections {
					if at >= lo && at <= hi {
						delete(systemSections, at)
					}
				}
				for seq, at := range replacements {
					if at >= lo && at <= hi {
						delete(replacements, seq)
					}
				}
				replacements[event.Seq] = position
			}
		}
		assistantKey := fmt.Sprintf("assistant:%d:%d", event.turn, event.step)
		compactKey := trajectoryCompactionKey(event)
		switch event.Type {
		case "system/message":
			systemSections[position] = trajectoryEventMessageText(event.Data)
			systemKnown = true
			if current >= 0 && requests[current].status == "running" {
				requests[current].raw = append(requests[current].raw, event.raw)
			}
		case "request/header":
			var data struct {
				Header struct {
					Config json.RawMessage `json:"config"`
					Tools  json.RawMessage `json:"tools"`
				} `json:"header"`
			}
			if json.Unmarshal(event.Data, &data) == nil {
				if len(data.Header.Config) > 0 {
					config = append(json.RawMessage(nil), data.Header.Config...)
				}
				if len(data.Header.Tools) > 0 {
					tools = append(json.RawMessage(nil), data.Header.Tools...)
				}
			}
			if current >= 0 && requests[current].status == "running" {
				requests[current].raw = append(requests[current].raw, event.raw)
			}
		case "step/start":
			current = add(event, "assistant", assistantKey)
		case "assistant/message":
			index, ok := byKey[assistantKey]
			if !ok {
				index = add(event, "assistant", assistantKey)
			}
			current = index
			requests[index].resultSeq = event.Seq
			requests[index].completed = event.Time
			if len(requests[index].raw) == 0 || requests[index].seq != event.Seq {
				requests[index].raw = append(requests[index].raw, event.raw)
			}
		case "step/end":
			if index, ok := byKey[assistantKey]; ok {
				requests[index].prompt = snapshotPrompt()
				finish(index, event)
			}
		case "assistant/retry", "assistant/usage", "assistant/attempt":
			if current >= 0 {
				requests[current].raw = append(requests[current].raw, event.raw)
			}
		case "compaction/start":
			add(event, "compaction", compactKey)
		case "compaction/summary":
			if index, ok := byKey[compactKey]; ok {
				request := &requests[index]
				request.resultSeq = event.Seq
				request.raw = append(request.raw, event.raw)
				var data map[string]any
				_ = json.Unmarshal(event.Data, &data)
				config := map[string]any{"purpose": "compaction"}
				for _, key := range []string{"provider", "model", "maxTokens"} {
					if value, ok := data[key]; ok {
						config[key] = value
					}
				}
				request.prompt = trajectoryJSONBytes(map[string]any{"config": config, "system": nil, "summary": data["summary"], "usage": data["usage"], "rawOutput": data["rawOutput"]})
			}
		case "compaction/end":
			if index, ok := byKey[compactKey]; ok {
				finish(index, event)
			}
		case "turn/end", "session/end-seed":
			for i := range requests {
				if requests[i].status == "running" && (event.Type == "session/end-seed" || requests[i].turn == event.turn) {
					requests[i].status = "interrupted"
					requests[i].completed = event.Time
				}
			}
		}
		if current >= 0 && requests[current].status == "running" {
			requests[current].prompt = snapshotPrompt()
		}
	}
	return requests
}

func trajectoryCompactionKey(event trajectoryDurableEvent) string {
	var data struct {
		ID     string `json:"compactionId"`
		Source struct {
			ID string `json:"compactionId"`
		} `json:"source"`
	}
	_ = json.Unmarshal(event.Data, &data)
	return "compaction:" + firstNonempty(data.ID, data.Source.ID, strconv.FormatInt(event.Seq, 10))
}

func trajectoryRequestForEvent(requests []trajectoryRequestRecord, event trajectoryDurableEvent) *trajectoryRequestRecord {
	if strings.HasPrefix(event.Type, "compaction/") || strings.Contains(string(event.Data), "compact-checkpoint") {
		key := trajectoryCompactionKey(event)
		for i := range requests {
			if requests[i].key == key {
				return &requests[i]
			}
		}
	}
	return trajectoryRequestFor(requests, event.Seq, event.turn, event.step)
}

func trajectoryRequestFor(requests []trajectoryRequestRecord, seq int64, turn, step int) *trajectoryRequestRecord {
	for i := len(requests) - 1; i >= 0; i-- {
		request := &requests[i]
		if request.seq <= seq && request.turn == turn && request.purpose == "assistant" && request.step == step {
			return request
		}
	}
	return nil
}

func trajectoryDurableAuxiliary(event trajectoryDurableEvent) bool {
	switch event.Type {
	case "turn/start", "turn/end", "step/end", "assistant/chunk", "assistant/live-chunk", "assistant/usage", "assistant/attempt":
		return false
	}
	return true
}

func (a *desktop) trajectorySourceEvents() []trajectoryEvent {
	messages := append(append([]transcriptMessage{}, a.trajectoryOlder...), a.transcript.rows...)
	durable := a.trajectoryDurableEvents()
	requests := trajectoryRequests(durable)
	if len(durable) > 0 {
		projected := transcript{}
		for _, event := range durable {
			projected.applyDurable(event.raw)
		}
		seenIDs := map[string]bool{}
		merged := append([]transcriptMessage{}, projected.rows...)
		for _, message := range merged {
			seenIDs[message.ID] = true
		}
		for _, message := range messages {
			if !seenIDs[message.ID] {
				merged = append(merged, message)
				seenIDs[message.ID] = true
			}
		}
		messages = merged
	}
	bySeq := make(map[int64]trajectoryDurableEvent, len(durable))
	calls := map[string][]trajectoryDurableEvent{}
	for _, event := range durable {
		bySeq[event.Seq] = event
		var data struct {
			CallID  string `json:"callId"`
			ID      string `json:"id"`
			Message struct {
				CallID     string `json:"callId"`
				ToolCallID string `json:"toolCallId"`
				Content    []struct {
					Type string `json:"type"`
					ID   string `json:"id"`
				} `json:"content"`
			} `json:"message"`
		}
		_ = json.Unmarshal(event.Data, &data)
		callID := firstNonempty(data.CallID, data.ID, data.Message.CallID, data.Message.ToolCallID)
		if event.Type == "assistant/message" {
			for _, block := range data.Message.Content {
				if block.Type == "tool-call" && block.ID != "" {
					calls[block.ID] = append(calls[block.ID], event)
				}
			}
		}
		if strings.HasPrefix(event.Type, "tool/") && callID != "" {
			calls[callID] = append(calls[callID], event)
		}
	}
	result := make([]trajectoryEvent, 0, len(messages)+len(durable))
	seen := map[int64]bool{}
	for i, message := range messages {
		turn, known := a.sessionMeta.turnOfMessage(message)
		if !known {
			turn = -1
		}
		event := trajectoryEvent{message: message, turn: turn, step: a.sessionMeta.stepOfMessage(message), index: i}
		seq, err := strconv.ParseInt(trajectorySeq(message), 10, 64)
		if err == nil {
			if raw, ok := bySeq[seq]; ok {
				event.seq, event.at, event.raw, event.turn, event.step = raw.Seq, raw.Time, []json.RawMessage{raw.raw}, raw.turn, raw.step
				seen[seq] = true
			}
		}
		if message.Tool != nil {
			for _, raw := range calls[message.Tool.CallID] {
				if len(event.raw) == 0 {
					event.seq, event.at, event.turn, event.step = raw.Seq, raw.Time, raw.turn, raw.step
				}
				event.raw = append(event.raw, raw.raw)
				seen[raw.Seq] = true
			}
		}
		event.request = trajectoryRequestFor(requests, event.seq, event.turn, event.step)
		if source, ok := bySeq[event.seq]; ok && len(event.raw) > 0 {
			event.request = trajectoryRequestForEvent(requests, source)
		}
		result = append(result, event)
	}
	for _, raw := range durable {
		if seen[raw.Seq] || !trajectoryDurableAuxiliary(raw) {
			continue
		}
		text := trajectoryEventMessageText(raw.Data)
		if text == "" {
			text = string(raw.Data)
		}
		label := raw.Type
		message := transcriptMessage{ID: fmt.Sprintf("durable:%d", raw.Seq), Role: "system", Kind: raw.Type, Label: label, Text: text}
		// A superseded message is absent from chat but still belongs to the ledger.
		if raw.Type == "user/message" || raw.Type == "assistant/message" {
			message.Role = strings.TrimSuffix(raw.Type, "/message")
			message.Kind = "text"
		}
		result = append(result, trajectoryEvent{message: message, turn: raw.turn, step: raw.step, index: len(result), seq: raw.Seq, at: raw.Time, raw: []json.RawMessage{raw.raw}, request: trajectoryRequestForEvent(requests, raw)})
	}
	// Durable ordering is independent of grouping in the display transcript.
	sort.SliceStable(result, func(i, j int) bool {
		if len(result[i].raw) > 0 && len(result[j].raw) > 0 {
			return result[i].seq < result[j].seq
		}
		if len(result[i].raw) > 0 {
			return true
		}
		return false
	})
	return result
}

const officialHistoryProgressError = "History page made no backwards progress"

func trajectoryPagePrecedes(events []json.RawMessage, before int64) bool {
	for _, raw := range events {
		var event struct {
			Seq *int64 `json:"seq"`
		}
		if json.Unmarshal(raw, &event) == nil && event.Seq != nil && *event.Seq < before {
			return true
		}
	}
	return false
}

func trajectoryEventRaw(event trajectoryEvent) string {
	if len(event.raw) == 1 {
		return trajectoryPrettyJSON(event.raw[0])
	}
	if len(event.raw) > 1 {
		raw, _ := json.Marshal(event.raw)
		return trajectoryPrettyJSON(raw)
	}
	return trajectoryRawEvent(event.message)
}

func trajectoryEventTimestamp(a *desktop, event trajectoryEvent) (int64, bool) {
	if len(event.raw) > 0 {
		return event.at, true
	}
	return a.messageTimestamp(event.message)
}
