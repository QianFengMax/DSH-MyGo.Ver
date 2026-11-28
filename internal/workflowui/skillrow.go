package workflowui

import (
	"bytes"
	"encoding/json"
	"strings"
)

// RowState is the skill row lifecycle derived solely from the durable call
// slice (ui-skill/src/client/SkillRow.tsx:9-10).
type RowState string

// The four lifecycle states of one skill call.
const (
	// RowStateRunning is a call whose result has not settled.
	RowStateRunning RowState = "running"
	// RowStateOK is a settled call that loaded the skill.
	RowStateOK RowState = "ok"
	// RowStateError is a settled call that failed.
	RowStateError RowState = "error"
	// RowStateStopped is a settled call interrupted before it could finish.
	RowStateStopped RowState = "stopped"
)

// ToolContent is one durable result part of the skill call
// (StartedToolCallViewProps['block'].content).
type ToolContent struct {
	// Type is the part discriminator (`text`, `reasoning`, …).
	Type string `json:"type"`
	// Text is the part text; it is what a text part contributes to the row body.
	Text string `json:"text,omitempty"`
	// Raw is the part exactly as logged. A non-text part pretty-prints Raw when
	// present and this struct otherwise, matching the row's
	// `JSON.stringify(item, null, 2)`.
	Raw json.RawMessage `json:"-"`
}

// ToolError is the logged error identity (`error.name`, `error.code`).
type ToolError struct {
	// Name is the error's name.
	Name string
	// Code is the error's stable code; `interrupted` is what marks a stopped
	// load.
	Code string
}

// ToolBlock is the durable call/result slice the skill row renders: ui-tool's
// unstarted or started call block (SkillRow.tsx:46-74).
type ToolBlock struct {
	// Started reports the started (result) variant: the official `'kind' in
	// block` test.
	Started bool
	// CallID keys the row and stands in for a missing skill name.
	CallID string
	// ArgsRaw is the durable arguments: the started variant reads
	// `block.call.argsRaw` and an unstarted block its own argsRaw.
	ArgsRaw string
	// IsError reports a settled error result.
	IsError bool
	// Error is the logged error identity, when the result carried one.
	Error *ToolError
	// Content is the durable result content.
	Content []ToolContent
}

// RowModel is the compact, replay-stable view model of one skill row
// (SkillRow.tsx:14-20).
type RowModel struct {
	// Name is the requested skill name, or the durable argument fallback.
	Name string
	// Output is the disclosure body, nil when the row cannot expand.
	Output *string
	// ErrorSummary is the first line of a failed result, nil otherwise.
	ErrorSummary *string
	// State is the derived lifecycle state.
	State RowState
}

// DeriveRow builds the row model from the durable call slice alone
// (SkillRow.tsx:58-74). It never consults the live skill catalog, so replay
// stays stable when installed skills change.
func DeriveRow(block ToolBlock) RowModel {
	state := RowStateRunning
	if block.Started {
		switch {
		case block.Error != nil && block.Error.Code == "interrupted":
			state = RowStateStopped
		case block.IsError:
			state = RowStateError
		default:
			state = RowStateOK
		}
	}
	output := ResultText(block)
	model := RowModel{
		Name:   SkillName(block.ArgsRaw, block.CallID),
		Output: output,
		State:  state,
	}
	if state == RowStateError && output != nil {
		summary := FirstLine(*output)
		model.ErrorSummary = &summary
	}
	return model
}

// RowSummary is the row's summary text: the explicit stopped copy, the first
// failure line, or the requested skill name (SkillRow.tsx:121).
func RowSummary(model RowModel, copy Copy) string {
	switch {
	case model.State == RowStateStopped:
		return copy.SkillStopped
	case model.ErrorSummary != nil:
		return *model.ErrorSummary
	}
	return model.Name
}

// RowStateText is the visually hidden state copy a color-only state would
// otherwise carry (SkillRow.tsx:90-96). ok is false for states that need none.
func RowStateText(state RowState, copy Copy) (string, bool) {
	switch state {
	case RowStateRunning:
		return copy.SkillRunning, true
	case RowStateError:
		return copy.SkillFailed, true
	}
	return "", false
}

// FirstLine returns the first physical line of text
// (SkillRow.tsx:23-26).
func FirstLine(text string) string {
	if newline := strings.IndexByte(text, '\n'); newline >= 0 {
		return text[:newline]
	}
	return text
}

// SkillName is the only call argument the compact row presents
// (SkillRow.tsx:29-42): the parsed `name`, its first line, or a fallback to the
// raw arguments and then the call id. A truncated JSON prefix during streaming
// still shows its first line instead of replacing the row with a catalog lookup.
func SkillName(argsRaw, callID string) string {
	var parsed any
	if err := json.Unmarshal([]byte(argsRaw), &parsed); err == nil {
		if object, ok := parsed.(map[string]any); ok {
			if name, ok := object["name"].(string); ok && name != "" {
				return FirstLine(name)
			}
		}
	}
	if argsRaw == "" {
		return callID
	}
	return FirstLine(argsRaw)
}

// ResultText flattens the durable result content under the generic tool-row
// text contract (SkillRow.tsx:46-56), keeping aligned with ui-tool's
// `resultText`. It returns nil for an unstarted block or an empty body.
func ResultText(block ToolBlock) *string {
	if !block.Started {
		return nil
	}
	parts := make([]string, 0, len(block.Content)+1)
	for _, item := range block.Content {
		if item.Type == "text" {
			parts = append(parts, item.Text)
			continue
		}
		parts = append(parts, prettyJSON(item))
	}
	if len(parts) == 0 && block.Error != nil {
		parts = append(parts, block.Error.Name+": "+block.Error.Code)
	}
	joined := strings.Join(parts, "\n")
	if joined == "" {
		return nil
	}
	return &joined
}

// prettyJSON indents one structured part by two spaces, as
// `JSON.stringify(item, null, 2)` does.
func prettyJSON(item ToolContent) string {
	if len(item.Raw) > 0 {
		var buffer bytes.Buffer
		if err := json.Indent(&buffer, item.Raw, "", "  "); err == nil {
			return buffer.String()
		}
	}
	encoded, err := json.MarshalIndent(item, "", "  ")
	if err != nil {
		return ""
	}
	return string(encoded)
}
