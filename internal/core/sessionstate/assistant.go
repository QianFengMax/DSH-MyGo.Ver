package sessionstate

import (
	"encoding/json"
	"fmt"
	"math"
)

// Assistant mirrors the installed ClientAssistantStream fold. The
// scope feed mutex owns it; history prepends never reset its dense live cursor.
type Assistant struct {
	active    *nativeAssistantAttempt
	retained  *nativeAssistantAttempt
	pending   map[int64]nativeWindowEntry
	published map[int64]bool
	cursor    int64
	gap       int64
	revision  int64
}
type nativeAssistantAttempt struct {
	AttemptID       string            `json:"attemptId"`
	StartedAfterSeq int64             `json:"startedAfterSeq"`
	Turn            int64             `json:"turn"`
	Step            int64             `json:"step"`
	NextIndex       int64             `json:"nextIndex"`
	Stream          []json.RawMessage `json:"stream"`
}
type nativeAssistantFrame struct {
	Type            string          `json:"type"`
	AttemptID       string          `json:"attemptId"`
	Revision        int64           `json:"revision"`
	StartedAfterSeq int64           `json:"startedAfterSeq"`
	Turn            int64           `json:"turn"`
	Step            int64           `json:"step"`
	Index           int64           `json:"index"`
	Time            int64           `json:"time"`
	Chunk           json.RawMessage `json:"chunk"`
	Outcome         struct {
		Kind      string `json:"kind"`
		EventType string `json:"eventType"`
		Seq       int64  `json:"seq"`
	} `json:"outcome"`
}
type nativeAssistantResult struct {
	entry      *nativeWindowEntry
	retire     string
	rebaseline bool
}
type nativeAssistantMember struct {
	time  int64
	chunk json.RawMessage
}

// Reset discards the previous connection's assistant baseline and live cursor.
// The owning session must serialize this with Window's assistant operations.
func (s *Assistant) Reset() {
	_, _ = s.replace(nil, nil)
}

func (s *Assistant) replace(entries []nativeWindowEntry, baseline json.RawMessage) ([]nativeWindowEntry, error) {
	next := Assistant{pending: map[int64]nativeWindowEntry{}, published: map[int64]bool{}, cursor: -1}
	for _, entry := range entries {
		if entry.durable {
			next.published[entry.last] = true
			if entry.last > next.cursor {
				next.cursor = entry.last
			}
		}
	}
	var opening struct {
		Revision int64                   `json:"revision"`
		Active   *nativeAssistantAttempt `json:"activeAttempt"`
	}
	if len(baseline) > 0 && string(baseline) != "null" {
		if err := json.Unmarshal(baseline, &opening); err != nil {
			return nil, fmt.Errorf("decode assistant baseline: %w", err)
		}
	}
	next.revision = opening.Revision
	next.active = opening.Active
	var transient []nativeWindowEntry
	if next.active != nil {
		if next.active.AttemptID == "" || next.active.NextIndex < 0 {
			return nil, fmt.Errorf("invalid assistant baseline attempt")
		}
		members, err := nativeExpandAssistantStream(next.active.Stream)
		if err != nil {
			return nil, err
		}
		if int64(len(members)) < next.active.NextIndex {
			return nil, fmt.Errorf("assistant baseline has %d chunks, wants %d", len(members), next.active.NextIndex)
		}
		for index, member := range members {
			if int64(index) >= next.active.NextIndex {
				break
			}
			entry, err := next.transient(next.active, member.time, member.chunk)
			if err != nil {
				return nil, err
			}
			transient = append(transient, entry)
		}
	}
	*s = next
	return transient, nil
}
func (s *Assistant) acceptDurable(entry nativeWindowEntry) nativeAssistantResult {
	if !entry.durable {
		return nativeAssistantResult{entry: &entry}
	}
	if s.pending == nil {
		_, _ = s.replace(nil, nil)
	}
	if s.published[entry.last] {
		return nativeAssistantResult{}
	}
	if _, exists := s.pending[entry.last]; exists {
		return nativeAssistantResult{rebaseline: true}
	}
	if entry.last > s.cursor {
		s.cursor = entry.last
	}
	s.gap = 0
	attempt := s.active
	var event struct {
		SurfaceOp string `json:"surfaceOp"`
		Data      struct {
			Turn int64 `json:"turn"`
			Step int64 `json:"step"`
		} `json:"data"`
	}
	raw, _ := json.Marshal(entry.value["event"])
	_ = json.Unmarshal(raw, &event)
	if attempt != nil && (entry.kind == "assistant/attempt" || entry.kind == "assistant/message" && event.SurfaceOp == "append") && entry.last > attempt.StartedAfterSeq && event.Data.Turn == attempt.Turn && event.Data.Step == attempt.Step {
		s.pending[entry.last] = entry
		return nativeAssistantResult{}
	}
	return s.publish(entry)
}
func (s *Assistant) publish(entry nativeWindowEntry) nativeAssistantResult {
	s.published[entry.last] = true
	result := nativeAssistantResult{entry: &entry}
	if attempt := s.retained; attempt != nil && entry.kind == "step/end" && entry.turn == fmt.Sprint(attempt.Turn) && entry.step == fmt.Sprint(attempt.Step) {
		result.retire = attempt.AttemptID
		s.retained = nil
	}
	return result
}
func (s *Assistant) acceptFrame(raw json.RawMessage) nativeAssistantResult {
	var frame nativeAssistantFrame
	if json.Unmarshal(raw, &frame) != nil || frame.AttemptID == "" || frame.Revision != s.revision+1 {
		return nativeAssistantResult{rebaseline: true}
	}
	s.revision = frame.Revision
	switch frame.Type {
	case "start":
		if s.active != nil || s.retained != nil || len(s.pending) > 0 {
			return nativeAssistantResult{rebaseline: true}
		}
		s.active = &nativeAssistantAttempt{AttemptID: frame.AttemptID, StartedAfterSeq: frame.StartedAfterSeq, Turn: frame.Turn, Step: frame.Step}
	case "chunk":
		attempt := s.active
		if attempt == nil || attempt.AttemptID != frame.AttemptID {
			return nativeAssistantResult{}
		}
		if frame.Index != attempt.NextIndex {
			return nativeAssistantResult{rebaseline: true}
		}
		entry, err := s.transient(attempt, frame.Time, frame.Chunk)
		if err != nil {
			return nativeAssistantResult{rebaseline: true}
		}
		attempt.NextIndex++
		return nativeAssistantResult{entry: &entry}
	case "end":
		attempt := s.active
		if attempt == nil || attempt.AttemptID != frame.AttemptID {
			return nativeAssistantResult{}
		}
		s.active = nil
		if frame.Index != attempt.NextIndex {
			return nativeAssistantResult{rebaseline: true}
		}
		if frame.Outcome.Kind == "abandoned" {
			if len(s.pending) > 0 {
				return nativeAssistantResult{rebaseline: true}
			}
			return nativeAssistantResult{retire: attempt.AttemptID}
		}
		if frame.Outcome.Kind != "committed" {
			return nativeAssistantResult{rebaseline: true}
		}
		if s.published[frame.Outcome.Seq] {
			return nativeAssistantResult{}
		}
		entry, ok := s.pending[frame.Outcome.Seq]
		if !ok || entry.kind != frame.Outcome.EventType {
			return nativeAssistantResult{rebaseline: true}
		}
		delete(s.pending, frame.Outcome.Seq)
		data, _ := entry.value["event"].(map[string]any)["data"].(map[string]any)
		if entry.kind == "assistant/message" && data["interrupted"] != true {
			s.retained = attempt
			return s.publish(entry)
		}
		s.published[entry.last] = true
		return nativeAssistantResult{entry: &entry, retire: attempt.AttemptID}
	default:
		return nativeAssistantResult{rebaseline: true}
	}
	return nativeAssistantResult{}
}
func (s *Assistant) transient(attempt *nativeAssistantAttempt, time int64, chunk json.RawMessage) (nativeWindowEntry, error) {
	if len(chunk) == 0 || chunk[0] != '{' {
		return nativeWindowEntry{}, fmt.Errorf("invalid assistant chunk")
	}
	s.gap++
	raw, err := json.Marshal(map[string]any{"type": "transient", "event": map[string]any{"type": "assistant/live-chunk", "seq": float64(s.cursor) + 1 - 1/float64(s.gap+1), "time": time, "data": map[string]any{"attemptId": attempt.AttemptID, "turn": attempt.Turn, "step": attempt.Step, "chunk": chunk}}})
	if err != nil {
		return nativeWindowEntry{}, err
	}
	entry, ok, err := nativeWindowRecord(raw)
	if !ok && err == nil {
		err = fmt.Errorf("invalid assistant transient")
	}
	entry.managed = true
	return entry, err
}

// Compact records and timestamps are those shipped by dsh-llm, including
// negative dt and tool-call name/id fields; delta boundaries remain intact.
func nativeExpandAssistantStream(records []json.RawMessage) ([]nativeAssistantMember, error) {
	var out []nativeAssistantMember
	for _, raw := range records {
		var record struct {
			Type  string          `json:"type"`
			Time  int64           `json:"time"`
			Time0 int64           `json:"time0"`
			Index int64           `json:"index"`
			DT    []int64         `json:"dt"`
			Texts []string        `json:"texts"`
			Args  []string        `json:"args"`
			ID    string          `json:"id"`
			Name  *string         `json:"name"`
			Chunk json.RawMessage `json:"chunk"`
		}
		if err := json.Unmarshal(raw, &record); err != nil {
			return nil, fmt.Errorf("decode compact assistant stream: %w", err)
		}
		if record.Type == "chunk" {
			if len(record.Chunk) == 0 || record.Chunk[0] != '{' || math.Abs(float64(record.Time)) > 9007199254740991 {
				return nil, fmt.Errorf("invalid compact raw assistant chunk")
			}
			out = append(out, nativeAssistantMember{record.Time, record.Chunk})
			continue
		}
		members := record.Texts
		kind := ""
		switch record.Type {
		case "text-chunks":
			kind = "text-delta"
		case "reasoning-chunks":
			kind = "reasoning-delta"
		case "tool-call-chunks":
			kind = "tool-call-delta"
			members = record.Args
		default:
			return nil, fmt.Errorf("unsupported compact assistant record %q", record.Type)
		}
		if len(members) == 0 || len(record.DT) != len(members)-1 || record.Index < 0 {
			return nil, fmt.Errorf("invalid compact assistant run")
		}
		if kind == "tool-call-delta" && (record.ID == "" || record.Name != nil && *record.Name == "") {
			return nil, fmt.Errorf("invalid compact assistant tool call")
		}
		time := record.Time0
		for i, member := range members {
			if i > 0 {
				time += record.DT[i-1]
			}
			if math.Abs(float64(time)) > 9007199254740991 {
				return nil, fmt.Errorf("invalid compact assistant time")
			}
			chunk := map[string]any{"type": kind, "index": record.Index}
			if kind == "tool-call-delta" {
				chunk["id"] = record.ID
				chunk["argumentsDelta"] = member
				if record.Name != nil {
					chunk["name"] = *record.Name
				}
			} else {
				chunk["text"] = member
			}
			encoded, _ := json.Marshal(chunk)
			out = append(out, nativeAssistantMember{time, encoded})
		}
	}
	return out, nil
}
