package app

import (
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func trajectoryParityEvent(seq int64, kind string, data any) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{"seq": seq, "time": int64(1700000000000) + seq*1000, "type": kind, "data": data, "surfaceOp": "append"})
	return raw
}

func trajectoryParityMessage(id, role, text string) map[string]any {
	return map[string]any{"id": id, "role": role, "content": []any{map[string]any{"type": "text", "text": text}}}
}

func trajectoryParityDesktop() *desktop {
	a := &desktop{activeTab: "trajectory", sessionID: "trajectory-parity"}
	a.settings.developerTools = true
	records := []json.RawMessage{
		trajectoryParityEvent(1, "turn/start", map[string]any{"turn": 1}),
		trajectoryParityEvent(2, "step/start", map[string]any{"turn": 1, "step": 1}),
		trajectoryParityEvent(3, "system/message", map[string]any{"turn": 1, "step": 1, "message": trajectoryParityMessage("system-a", "system", "Original system prompt")}),
		trajectoryParityEvent(4, "request/header", map[string]any{"reason": "initial", "header": map[string]any{"config": map[string]any{"provider": "fixture", "model": "first-model"}, "tools": []any{map[string]any{"name": "read", "description": "Read a path", "parameters": map[string]any{"type": "object", "properties": map[string]any{"path": map[string]any{"type": "string"}}}}}}}),
		trajectoryParityEvent(5, "user/message", trajectoryParityMessage("u1", "user", "Inspect the durable request")),
		trajectoryParityEvent(6, "assistant/message", map[string]any{"turn": 1, "step": 1, "message": trajectoryParityMessage("a1", "assistant", "First answer")}),
		trajectoryParityEvent(7, "step/end", map[string]any{"turn": 1, "step": 1}),
		trajectoryParityEvent(8, "step/start", map[string]any{"turn": 1, "step": 2}),
		trajectoryParityEvent(9, "system/message", map[string]any{"turn": 1, "step": 2, "message": trajectoryParityMessage("system-b", "system", "Extra instruction")}),
		trajectoryParityEvent(10, "request/header", map[string]any{"reason": "change", "header": map[string]any{"config": map[string]any{"provider": "fixture", "model": "second-model"}, "tools": []any{map[string]any{"name": "read", "description": "Read with limit", "parameters": map[string]any{"type": "object", "properties": map[string]any{"limit": map[string]any{"type": "integer"}}}}}}}),
		trajectoryParityEvent(11, "assistant/message", map[string]any{"turn": 1, "step": 2, "message": trajectoryParityMessage("a2", "assistant", "Second answer")}),
		trajectoryParityEvent(12, "step/end", map[string]any{"turn": 1, "step": 2}),
	}
	for _, raw := range records {
		a.applyTrajectoryEvent(raw)
		a.transcript.applyDurable(raw)
		a.sessionMeta.apply(raw)
	}
	return a
}

func trajectoryParityCapture(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	directory := os.Getenv("TRAJECTORY_TEST_EVIDENCE")
	if directory == "" {
		return
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(directory, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(file, view.Image()); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTrajectoryDurableFactsSurviveChatProjectionAndPrepend(t *testing.T) {
	a := trajectoryParityDesktop()
	// The ledger must survive releasing the entire display transcript.
	a.transcript.set(nil)
	groups := a.trajectoryGroups()
	view := trajectoryTestView(a)
	view.SetLocale("zh-CN")
	view.Frame()
	for _, want := range []string{"First answer", "Second answer", "request/header", "Original system prompt", "请求 #1", "请求 #2"} {
		if !view.HasText(want) {
			t.Fatalf("durable ledger lost %q after chat was released: %v", want, view.Texts())
		}
	}
	count := a.trajectoryEventCount()
	a.applyTrajectoryEvent(trajectoryParityEvent(4, "request/header", map[string]any{"reason": "initial", "header": map[string]any{"config": map[string]any{"provider": "fixture", "model": "first-model"}}}))
	if got := a.trajectoryEventCount(); got != count {
		t.Fatalf("overlapping page duplicated ledger rows: %d -> %d", count, got)
	}
	for _, group := range groups {
		for _, event := range group.events {
			if len(event.raw) == 0 {
				t.Fatalf("restored durable row has no raw event: %+v", event.message)
			}
		}
	}
	if a.trajectoryOldestSeq() != 1 {
		t.Fatalf("pager cursor skipped the non-chat prefix: %d", a.trajectoryOldestSeq())
	}
	trajectoryParityCapture(t, view, "durable-ledger")
}

func TestTrajectoryRequestBoundaryAndOffsetControls(t *testing.T) {
	a := trajectoryParityDesktop()
	view := trajectoryTestView(a)
	view.SetLocale("zh-CN")
	view.Frame()
	trajectoryClickRole(t, view, ui.RoleButton, "请求 #1")
	view.Frame()
	for _, want := range []string{"请求头", "Original system prompt", "1700000002.000"} {
		if want == "1700000002.000" {
			continue
		}
		found := false
		for _, text := range view.Texts() {
			if strings.Contains(text, want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("request selection did not expose %q: %v", want, view.Texts())
		}
	}
	trajectoryClickRole(t, view, ui.RoleButton, "config {2}")
	view.Frame()
	if !view.HasText("model: \"first-model\"") {
		t.Fatalf("request header config did not expand: %v", view.Texts())
	}
	trajectoryClickRole(t, view, ui.RoleButton, "显示 Unix 时间戳")
	view.Frame()
	if !view.HasText("1700000002.000") {
		t.Fatalf("request timestamp did not switch to Unix: %v", view.Texts())
	}
	field, ok := view.AccessByRole(ui.RoleTextField, "请求定位")
	if !ok {
		t.Fatal("request locator is missing")
	}
	view.ClickAt(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	view.Type("+1")
	view.Frame()
	trajectoryClickRole(t, view, ui.RoleButton, "定位请求")
	view.Frame()
	if !view.HasText("请求 #2") || !view.HasText("1700000008.000") {
		t.Fatalf("relative request location did not select request 2: %v", view.Texts())
	}
	trajectoryParityCapture(t, view, "request-offset")
	trajectoryClickRole(t, view, ui.RoleButton, "上一请求")
	view.Frame()
	if !view.HasText("1700000002.000") {
		t.Fatalf("previous request did not return to request 1: %v", view.Texts())
	}
	trajectoryClickRole(t, view, ui.RoleButton, "关闭详情")
	view.Frame()
	if view.HasText("事件详情") {
		t.Fatal("request inspector did not close")
	}
}

func TestTrajectoryHistoricalHeadersSchemaAndJSONDiff(t *testing.T) {
	a := trajectoryParityDesktop()
	requests := trajectoryRequests(a.trajectoryDurableEvents())
	if len(requests) != 2 {
		t.Fatalf("wanted two actual requests, got %d", len(requests))
	}
	first, second := requests[0], requests[1]
	if !strings.Contains(string(first.prompt), "first-model") || strings.Contains(string(first.prompt), "Extra instruction") {
		t.Fatalf("first request borrowed later prompt: %s", first.prompt)
	}
	if !strings.Contains(string(second.prompt), "Original system prompt\\n\\nExtra instruction") || !strings.Contains(string(second.prompt), "second-model") {
		t.Fatalf("later request did not inherit system sections: %s", second.prompt)
	}
	if schema := string(trajectoryRecordedSchema(&first, "read")); !strings.Contains(schema, "path") || strings.Contains(schema, "limit") {
		t.Fatalf("historical schema borrowed latest registry: %s", schema)
	}
	diff := trajectoryJSONDiff(second.previous, second.prompt)
	var changes []trajectoryJSONChange
	if err := json.Unmarshal(diff, &changes); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, change := range changes {
		if change.Path == "/config/model" && change.Change == "changed" && change.Before == "first-model" && change.After == "second-model" {
			found = true
		}
	}
	if !found {
		t.Fatalf("request JSON diff missed changed model: %s", diff)
	}
}

func TestTrajectoryJSONTreeExpandsPagesAndPreservesScalars(t *testing.T) {
	a := &desktop{}
	state := &trajectoryViewState{}
	items := make([]any, 43)
	for i := range items {
		items[i] = fmt.Sprintf("row-%02d", i)
	}
	raw := trajectoryJSONBytes(map[string]any{"items": items, "large": json.Number("9007199254740993"), "long": strings.Repeat("字", 260)})
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).Fill().Children(func() { a.trajectoryJSONTree(c, state, "paging", raw, "empty") })
	}, 680, 900)
	view.SetLocale("zh-CN")
	view.Frame()
	trajectoryClickRole(t, view, ui.RoleButton, "items [43]")
	view.Frame()
	if !view.HasText("0: \"row-00\"") || view.HasText("20: \"row-20\"") {
		t.Fatalf("tree did not page its first array window: %v", view.Texts())
	}
	trajectoryParityCapture(t, view, "tree-page-1")
	trajectoryClickRole(t, view, ui.RoleButton, "下一页 items")
	view.Frame()
	if view.HasText("0: \"row-00\"") || !view.HasText("20: \"row-20\"") {
		t.Fatalf("tree next page did not replace the displayed window: %v", view.Texts())
	}
	trajectoryParityCapture(t, view, "tree-page-2")
	trajectoryClickRole(t, view, ui.RoleButton, "下一页 items")
	view.Frame()
	if !view.HasText("42: \"row-42\"") {
		t.Fatalf("last array page lost its final item: %v", view.Texts())
	}
	trajectoryClickRole(t, view, ui.RoleButton, "items [43]")
	view.Frame()
	if view.HasText("42: \"row-42\"") {
		t.Fatal("collapsing the array left child values visible")
	}
	if !view.HasText("large: 9007199254740993") {
		t.Fatalf("JSON tree rounded an integer: %v", view.Texts())
	}
	trajectoryClickRole(t, view, ui.RoleButton, "展开字符串 long")
	view.Frame()
	if !view.HasText("long: " + trajectoryParityQuote(strings.Repeat("字", 260))) {
		t.Fatal("expanding a string lost its full content")
	}
	trajectoryClickRole(t, view, ui.RoleButton, "字符串换行")
	view.Frame()
	if _, ok := view.AccessByRole(ui.RoleButton, "字符串单行"); !ok {
		t.Fatal("string wrapping toggle did not update")
	}
	trajectoryParityCapture(t, view, "tree-collapsed-and-string")
}

func trajectoryParityQuote(value string) string { raw, _ := json.Marshal(value); return string(raw) }

func TestTrajectoryTimelineEdgeDragReachesOutsideViewport(t *testing.T) {
	a := trajectoryTestDesktop()
	groups := a.trajectoryGroups()
	state := &trajectoryViewState{expanded: map[string]bool{}, timelineZoomStart: 1, timelineZoomEnd: 4}
	rows, _, _ := trajectoryRows(groups, state)
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).Fill().Children(func() { a.trajectoryTimelineInteractive(c, state, groups, rows) })
	}, 900, 150)
	view.SetLocale("zh-CN")
	view.Frame()
	track, ok := view.AccessByRole(ui.RoleGroup, "轨迹时间线")
	if !ok {
		t.Fatal("no timeline")
	}
	y := track.Bounds.Y + track.Bounds.H/2
	view.Press(track.Bounds.X+track.Bounds.W*.5, y)
	for i := 0; i < 24; i++ {
		view.Move(track.Bounds.X+track.Bounds.W-1-float32(i%2), y)
		view.Frame()
	}
	view.Release(track.Bounds.X+track.Bounds.W-1, y)
	view.Frame()
	// Event 6 lives outside the starting domain [1,4]. A real pointer drag must
	// make it part of the focused range, rather than merely painting a rectangle.
	if !state.timelineFocusKeys["event:6"] {
		t.Fatalf("edge drag could not reach the next turn: %+v", state.timelineFocusKeys)
	}
	if !view.HasText("已聚焦 4") {
		t.Fatalf("edge selection did not report its focused events: %v", view.Texts())
	}
	trajectoryParityCapture(t, view, "timeline-edge-pan")
}

func TestTrajectoryTimestampToggleAndTurnDisclosure(t *testing.T) {
	a := trajectoryTestDesktop()
	view := trajectoryTestView(a)
	view.SetLocale("zh-CN")
	view.Frame()
	trajectoryClickRole(t, view, ui.RoleButton, "第 1 轮")
	view.Frame()
	if view.HasText("请检查 main.go") {
		t.Fatal("folding a turn left its messages visible")
	}
	trajectoryClickRole(t, view, ui.RoleButton, "第 1 轮")
	view.Frame()
	if !view.HasText("请检查 main.go") {
		t.Fatal("expanding a turn did not restore its messages")
	}
	if err := view.Click("助手消息"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	trajectoryClickRole(t, view, ui.RoleButton, "显示 Unix 时间戳")
	view.Frame()
	if !view.HasText("1700000004.000") {
		t.Fatalf("timestamp control did not expose milliseconds: %v", view.Texts())
	}
	trajectoryClickRole(t, view, ui.RoleButton, "显示本地时间")
	view.Frame()
	found := false
	for _, text := range view.Texts() {
		if strings.HasSuffix(text, ".000") && strings.Contains(text, "-") {
			found = true
		}
	}
	if !found {
		t.Fatalf("local millisecond time did not return: %v", view.Texts())
	}
}

func TestTrajectorySurfaceReplacementRetainsRawAndRebuildsPrompts(t *testing.T) {
	a := trajectoryParityDesktop()
	replacement := map[string]any{"seq": 13, "time": int64(1700000013000), "type": "user/message", "surfaceOp": map[string]any{"op": "replace", "startSeq": 3, "endSeq": 3}, "data": trajectoryParityMessage("replace", "user", "Replacement context")}
	raw, _ := json.Marshal(replacement)
	a.applyTrajectoryEvent(raw)
	a.applyTrajectoryEvent(trajectoryParityEvent(14, "step/start", map[string]any{"turn": 1, "step": 3}))
	a.applyTrajectoryEvent(trajectoryParityEvent(15, "assistant/message", map[string]any{"turn": 1, "step": 3, "message": trajectoryParityMessage("a3", "assistant", "Third answer")}))
	requests := trajectoryRequests(a.trajectoryDurableEvents())
	if len(requests) != 3 {
		t.Fatalf("replacement was not accepted: %d", len(requests))
	}
	if strings.Contains(string(requests[2].prompt), "Original system prompt") || !strings.Contains(string(requests[2].prompt), "Extra instruction") {
		t.Fatalf("ordinary replacement failed to remove system text: %s", requests[2].prompt)
	}
	a.transcript.set(nil)
	found := false
	for _, group := range a.trajectoryGroups() {
		for _, event := range group.events {
			if event.seq == 3 && strings.Contains(trajectoryEventRaw(event), "Original system prompt") {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("surface replacement erased the earlier raw system event")
	}
}

func TestTrajectoryIndependentTimeProjectionPreservesIdleAndOwnDurations(t *testing.T) {
	a := &desktop{}
	first := trajectoryEvent{message: transcriptMessage{ID: "1", Role: "assistant"}, at: 1000, raw: []json.RawMessage{json.RawMessage("{}")}, request: &trajectoryRequestRecord{started: 1000, completed: 2000}}
	second := trajectoryEvent{message: transcriptMessage{ID: "2", Role: "assistant"}, at: 10000, raw: []json.RawMessage{json.RawMessage("{}")}, request: &trajectoryRequestRecord{started: 10000, completed: 12000}}
	groups := []trajectoryGroup{{turn: 1, events: []trajectoryEvent{first, second}}}
	compressed := a.trajectoryTimedModelMode(groups, true, true)
	complete := a.trajectoryTimedModelMode(groups, true, false)
	if complete.end-complete.start != 11000 || compressed.end-compressed.start != 3000 {
		t.Fatalf("idle projection used inter-message gaps as operation durations: complete=%+v compressed=%+v", complete, compressed)
	}
	point := a.trajectoryTimedModelMode(groups, false, false)
	if point.spans[0].end != point.spans[0].start || point.spans[1].start != 10000 {
		t.Fatalf("equal-duration actual time projection changed timestamps: %+v", point)
	}
}

func TestTrajectoryCompactionDoesNotCaptureAdjacentAssistantRequest(t *testing.T) {
	a := trajectoryParityDesktop()
	events := []json.RawMessage{
		trajectoryParityEvent(13, "step/start", map[string]any{"turn": 2, "step": 1}),
		trajectoryParityEvent(14, "compaction/start", map[string]any{"turn": nil, "compactionId": "compact-1"}),
		trajectoryParityEvent(15, "compaction/summary", map[string]any{"turn": nil, "compactionId": "compact-1", "provider": "fixture", "model": "compact-model", "summary": "A compacted context", "usage": map[string]any{"outputTokens": 5}}),
		trajectoryParityEvent(16, "compaction/end", map[string]any{"turn": nil, "compactionId": "compact-1"}),
		trajectoryParityEvent(17, "assistant/message", map[string]any{"turn": 2, "step": 1, "message": trajectoryParityMessage("a3", "assistant", "Assistant after compaction")}),
		trajectoryParityEvent(18, "step/end", map[string]any{"turn": 2, "step": 1}),
	}
	for _, event := range events {
		a.applyTrajectoryEvent(event)
	}
	requests := trajectoryRequests(a.trajectoryDurableEvents())
	if len(requests) != 4 {
		t.Fatalf("compaction split or merged an adjacent request: %+v", requests)
	}
	assistant, compact := requests[2], requests[3]
	if assistant.purpose != "assistant" || assistant.resultSeq != 17 || assistant.status != "complete" || !strings.Contains(string(assistant.prompt), "second-model") {
		t.Fatalf("assistant facts were lost to compaction: %+v", assistant)
	}
	if compact.purpose != "compaction" || compact.turn != -1 || compact.step != 0 || compact.resultSeq != 15 || compact.status != "complete" || !strings.Contains(string(compact.prompt), "compact-model") {
		t.Fatalf("compaction facts are incomplete: %+v", compact)
	}
	for _, group := range a.trajectoryGroups() {
		for _, event := range group.events {
			if event.seq == 15 && (event.request == nil || event.request.key != compact.key) {
				t.Fatalf("compaction summary selected another request: %+v", event)
			}
		}
	}
}

func TestTrajectorySnapshotCompletionAndTransientIsolation(t *testing.T) {
	a := &desktop{sessionID: "snapshot"}
	record := trajectoryParityEvent(3, "request/header", map[string]any{"header": map[string]any{"config": map[string]any{"model": "original"}}})
	snapshot := trajectoryJSONBytes(map[string]any{"type": "snapshot", "hasMore": false, "records": []any{map[string]any{"type": "event", "event": record}}})
	a.readDisplayMetadata(snapshot)
	a.ensureTrajectorySession()
	if a.trajectoryHasMore || len(a.trajectoryLog.Events()) != 1 {
		t.Fatalf("snapshot history completion was ignored: %+v", a.trajectoryLog)
	}
	transient := trajectoryJSONBytes(map[string]any{"type": "transient", "event": trajectoryParityEvent(3, "assistant/live-chunk", map[string]any{"text": "temporary"})})
	a.applyTrajectoryEvent(transient)
	if events := a.trajectoryLog.Events(); len(events) != 1 || events[0].Seq != 3 || events[0].Type != "request/header" {
		t.Fatal("a transient integer seq overwrote durable history")
	}
	old := a.trajectoryLog.Generation()
	a.sessionID = "next"
	a.resetTrajectoryLog()
	if _, known := a.trajectoryLog.HasMore(); len(a.trajectoryLog.Events()) != 0 || a.trajectoryLog.Generation() <= old || known {
		t.Fatalf("new Session retained another Session's raw facts: %+v", a.trajectoryLog)
	}
	if trajectoryPagePrecedes([]json.RawMessage{record}, 3) || !trajectoryPagePrecedes([]json.RawMessage{record}, 4) {
		t.Fatal("history progress guard does not compare the durable prefix")
	}
}

func TestTrajectoryInspectorTabRemainsAvailableAfterSelectingMessage(t *testing.T) {
	a := trajectoryTestDesktop()
	a.toolSchemas = map[string]json.RawMessage{"read": json.RawMessage("{\"name\":\"read\",\"parameters\":{\"type\":\"object\"}}")}
	view := trajectoryTestView(a)
	view.SetLocale("zh-CN")
	view.Frame()
	if err := view.Click("read"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	schema, ok := view.AccessByRole(ui.RoleButton, "Schema")
	if !ok {
		t.Fatal("tool inspector has no schema tab")
	}
	// The detail payload puts these tabs below the 700px viewport. Scroll the
	// actual inspector before clicking; accessibility bounds include clipped nodes.
	view.Scroll(schema.Bounds.X+schema.Bounds.W/2, 600, 0, 650)
	view.Frame()
	schema, ok = view.AccessByRole(ui.RoleButton, "Schema")
	if !ok || schema.Bounds.Y < 0 || schema.Bounds.Y+schema.Bounds.H > 700 {
		t.Fatalf("schema tab is outside the viewport after scrolling: %+v", schema.Bounds)
	}
	trajectoryClickRole(t, view, ui.RoleButton, "Schema")
	view.Frame()
	if !view.HasText("parameters {1}") {
		t.Fatalf("schema tab did not expose a tree: %v", view.Texts())
	}
	trajectoryParityCapture(t, view, "tool-schema-scrolled")
	if err := view.Click("用户消息"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("id: \"1\"") {
		t.Fatalf("message inspector retained an unavailable schema tab: %v", view.Texts())
	}
	trajectoryParityCapture(t, view, "message-raw-after-schema")
}
