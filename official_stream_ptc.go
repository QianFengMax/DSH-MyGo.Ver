package main

import "encoding/json"

// PTC subcalls use the same tool record/result projection as top-level calls.
// Source: core/tool-executor-ptc/src/types.ts:11-27. The normalized arguments
// are JSON values, unlike tool/call's serialized argument string.
func (t *transcript) projectPTCDispatch(event sessionEvent) {
	var data struct {
		RootCallID, ParentCallID, SubCallID, Name string
		Arguments                                 json.RawMessage
		Content                                   json.RawMessage
		Meta                                      json.RawMessage
		IsError                                   bool
		Error                                     json.RawMessage
	}
	if json.Unmarshal(event.Data, &data) != nil || data.ParentCallID == "" || data.SubCallID == "" || data.Name == "" {
		return
	}
	t.projectCall(data.SubCallID, data.Name, string(data.Arguments), "running", data.ParentCallID)
	if event.Type == "tool/ptc-dispatch-start" {
		return
	}
	message := struct {
		ToolCallID string          `json:"toolCallId"`
		Content    json.RawMessage `json:"content"`
		IsError    bool            `json:"isError"`
	}{data.SubCallID, data.Content, data.IsError}
	payload, err := json.Marshal(struct {
		Message      any             `json:"message"`
		Meta         json.RawMessage `json:"meta,omitempty"`
		Error        json.RawMessage `json:"error,omitempty"`
		ParentCallID string          `json:"parentCallId"`
	}{message, data.Meta, data.Error, data.ParentCallID})
	if err != nil {
		return
	}
	event.Data = payload
	t.projectResult(event)
}
