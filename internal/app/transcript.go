package app

import (
	"encoding/json"
	"strconv"
	"strings"

	"dsh-mygo/internal/features/conversation/workflowui"
)

// transcript keeps stable rows during live updates and suppresses replay of a
// durable event already shown by history. DSH remains the history owner.
type transcript struct {
	rows             []transcriptMessage
	index            map[string]int
	seen             map[int64]struct{}
	openTools        map[string]struct{}
	toolWaits        map[string]string
	attempt          *assistantAttempt
	closedAttempt    string
	streamRevision   int64
	tasks            []taskRecord
	goal             *goalRecord
	tasksThrough     int64
	goalThrough      int64
	workflowRuns     map[string]workflowRunRecord
	workflowTurn     int
	workflowStep     int
	workflowTurnEnds map[int]workflowui.TurnEnd
	bridgeErrors     int
}

type assistantAttempt struct {
	id         string
	turn, step *int
	next       int
	commitSeq  *int64
	rows       map[string]struct{}
	arguments  map[string]string
}

func (t *transcript) ensureInitialized() {
	if t.index == nil {
		t.set(nil)
	}
}

func (t *transcript) set(rows []transcriptMessage) {
	*t = transcript{
		index: make(map[string]int, len(rows)), seen: make(map[int64]struct{}),
		openTools: make(map[string]struct{}), toolWaits: make(map[string]string),
		tasksThrough: -1, goalThrough: -1,
	}
	for _, row := range rows {
		t.upsert(row)
	}
}

func (t *transcript) upsert(row transcriptMessage) {
	t.ensureInitialized()
	if index, ok := t.index[row.ID]; ok {
		t.rows[index] = row
		return
	}
	t.index[row.ID] = len(t.rows)
	t.rows = append(t.rows, row)
}

func (t *transcript) chunk(attempt string, index int, text string) {
	t.acceptChunk(attempt, index, streamChunk{Type: "text-delta", Text: text}, nil)
}

func (t *transcript) acceptChunk(attempt string, index int, chunk streamChunk, paths map[string]string) {
	t.ensureInitialized()
	if attempt == "" || (t.attempt == nil && attempt == t.closedAttempt) {
		return
	}
	if t.attempt == nil {
		// The legacy bridge also accepted a text delta without a start frame.
		t.attempt = &assistantAttempt{id: attempt}
	}
	a := t.attempt
	if a.id != attempt || a.commitSeq != nil || index < a.next {
		return
	}
	a.next = index + 1
	t.applyChunk(chunk, paths)
}

func (t *transcript) applyChunk(chunk streamChunk, paths map[string]string) {
	a := t.attempt
	id := blockID("live:"+a.id, chunk.Index)
	switch chunk.Type {
	case "text-delta", "reasoning-delta":
		if chunk.Text == "" {
			return
		}
		kind := strings.TrimSuffix(chunk.Type, "-delta")
		if i, ok := t.index[id]; ok && t.rows[i].Kind == kind {
			t.rows[i].Text += chunk.Text
			return
		}
		label := ""
		if kind == "reasoning" {
			label = "思考"
		}
		t.upsert(transcriptMessage{ID: id, Role: "assistant", Kind: kind, Text: chunk.Text, Live: true, Label: label})
		a.track(id)
	case "tool-call-delta":
		if chunk.ID == "" {
			return
		}
		key := toolRowID(chunk.ID)
		name := chunk.Name
		if name == "" {
			if i, ok := t.index[key]; ok && t.rows[i].Tool != nil {
				name = t.rows[i].Tool.Name
			}
		}
		if a.arguments == nil {
			a.arguments = make(map[string]string)
		}
		a.arguments[chunk.ID] += chunk.ArgumentsDelta
		t.projectCall(chunk.ID, name, a.arguments[chunk.ID], "preparing")
		a.track(key)
	case "block-end":
		var block contentBlock
		if json.Unmarshal(chunk.Block, &block) == nil {
			if block.Type == "tool-call" {
				id = toolRowID(block.ID)
			}
			t.projectBlock(blockID("live:"+a.id, chunk.Index), chunk.Block, paths, true, "")
			a.track(id)
		}
	}
}

func (a *assistantAttempt) track(id string) {
	if a.rows == nil {
		a.rows = make(map[string]struct{})
	}
	a.rows[id] = struct{}{}
}

func (t *transcript) settle(attempt string, sequence int64) {
	if t.attempt == nil || t.attempt.id != attempt {
		return
	}
	if sequence < 0 || sequence == 0 {
		t.clearAttempt()
		return
	}
	_, seen := t.seen[sequence]
	_, projected := t.index[strconv.FormatInt(sequence, 10)]
	if seen || projected {
		t.clearAttempt()
		return
	}
	// Keep the live prefix until the exact durable message arrives. The
	// final message can have a different number/order of content blocks.
	t.attempt.commitSeq = &sequence
}

func (t *transcript) commitAttempt(sequence int64, turn, step *int) {
	a := t.attempt
	if a == nil {
		return
	}
	if a.commitSeq != nil {
		if *a.commitSeq == sequence {
			t.clearAttempt()
		}
		return
	}
	if turn != nil && step != nil && a.turn != nil && a.step != nil && *turn == *a.turn && *step == *a.step {
		t.clearAttempt()
	}
}

func (t *transcript) clearAttempt() {
	a := t.attempt
	if a == nil {
		return
	}
	t.closedAttempt, t.attempt = a.id, nil
	for id := range a.rows {
		if i, exists := t.index[id]; exists && t.rows[i].Tool != nil && t.rows[i].Tool.Status != "preparing" {
			delete(a.rows, id)
		}
	}
	t.dropRows(a.rows)
}

func (t *transcript) dropRows(ids map[string]struct{}) {
	if len(ids) == 0 {
		return
	}
	kept := t.rows[:0]
	for _, row := range t.rows {
		if _, remove := ids[row.ID]; remove {
			delete(t.index, row.ID)
			delete(t.openTools, row.ID)
			continue
		}
		t.index[row.ID] = len(kept)
		kept = append(kept, row)
	}
	clear(t.rows[len(kept):])
	t.rows = kept
}

type streamChunk struct {
	Type           string          `json:"type"`
	Index          int             `json:"index"`
	Text           string          `json:"text"`
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	ArgumentsDelta string          `json:"argumentsDelta"`
	Block          json.RawMessage `json:"block"`
}

// streamRecord is the native replay shape used in a reconnect snapshot.
// Adjacent compact fragments share a block index and can be rendered together.
type streamRecord struct {
	Type            string
	Index           int
	ID, Name        string
	Texts, Args     []string
	Chunk           streamChunk
	AttachmentPaths map[string]string `json:"nativeAttachmentPaths"`
}

func (r streamRecord) chunk() streamChunk {
	switch r.Type {
	case "text-chunks":
		return streamChunk{Type: "text-delta", Index: r.Index, Text: strings.Join(r.Texts, "")}
	case "reasoning-chunks":
		return streamChunk{Type: "reasoning-delta", Index: r.Index, Text: strings.Join(r.Texts, "")}
	case "tool-call-chunks":
		return streamChunk{Type: "tool-call-delta", Index: r.Index, ID: r.ID, Name: r.Name, ArgumentsDelta: strings.Join(r.Args, "")}
	default:
		return r.Chunk
	}
}

type assistantFrame struct {
	Type            string            `json:"type"`
	AttemptID       string            `json:"attemptId"`
	Revision        int64             `json:"revision"`
	Index           int               `json:"index"`
	Turn            *int              `json:"turn"`
	Step            *int              `json:"step"`
	Chunk           streamChunk       `json:"chunk"`
	AttachmentPaths map[string]string `json:"nativeAttachmentPaths"`
	Outcome         struct {
		Kind      string `json:"kind"`
		EventType string `json:"eventType"`
		Seq       int64  `json:"seq"`
	} `json:"outcome"`
	Frame *assistantFrame `json:"frame"`
}

func (t *transcript) applyAssistantFrame(raw json.RawMessage, text string) {
	var frame assistantFrame
	if json.Unmarshal(raw, &frame) != nil {
		return
	}
	if frame.Frame != nil {
		frame = *frame.Frame
	}
	t.ensureInitialized()
	if frame.Revision > 0 {
		reset := frame.Type == "start" && frame.Revision == 1 && frame.AttemptID != t.closedAttempt && (t.attempt == nil || frame.AttemptID != t.attempt.id)
		if !reset && frame.Revision <= t.streamRevision {
			return
		}
		t.streamRevision = frame.Revision
	}
	switch frame.Type {
	case "start":
		t.clearAttempt()
		t.attempt = &assistantAttempt{id: frame.AttemptID, turn: frame.Turn, step: frame.Step}
	case "chunk":
		if frame.Chunk.Type == "text-delta" && frame.Chunk.Text == "" {
			frame.Chunk.Text = text
		}
		t.acceptChunk(frame.AttemptID, frame.Index, frame.Chunk, frame.AttachmentPaths)
	case "end":
		if frame.Outcome.Kind == "committed" {
			t.settle(frame.AttemptID, frame.Outcome.Seq)
		} else {
			t.settle(frame.AttemptID, 0)
		}
	}
}
