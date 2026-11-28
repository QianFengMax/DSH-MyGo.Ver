package recommendations

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// gestures records the user gestures a drawn card reports.
type gestures struct {
	verbs   []Verb
	retries int
	pickers int
	choices []Choice
	texts   []string
	infos   int
	details []string
}

// deps returns the drawing dependencies the recorder collects.
func (g *gestures) deps() Deps {
	palette := LightPalette()
	return Deps{
		Palette:       &palette,
		OnAction:      func(verb Verb) { g.verbs = append(g.verbs, verb) },
		OnRetryLookup: func() { g.retries++ },
		OnOpenPicker:  func() { g.pickers++ },
		OnChoose:      func(choice Choice) { g.choices = append(g.choices, choice) },
		OnCustomText:  func(text string) { g.texts = append(g.texts, text) },
		OnOpenInfo:    func() { g.infos++ },
		OnOpenDetails: func(plugin string) { g.details = append(g.details, plugin) },
	}
}

// drawCard renders one card in a headless window and returns the tester.
func drawCard(t *testing.T, presentation Presentation, deps Deps) *ui.Tester {
	t.Helper()
	return ui.NewTester(func(c *ui.Context) {
		Draw(c, deps, presentation)
	}, 520, 900)
}

// shows reports whether the drawn card shows text.
func shows(view *ui.Tester, text string) bool {
	for _, shown := range view.Texts() {
		if shown == text {
			return true
		}
	}
	return false
}

// TestDrawCreationCardShowsItsCopyAndReportsGestures covers the open creation
// card: the header and cost notice, the summary, the picker and the footer
// buttons all draw, and each gesture reaches its handler
// (ui-creation-recommendations/src/client/Card.tsx:105-151).
func TestDrawCreationCardShowsItsCopyAndReportsGestures(t *testing.T) {
	recorder := &gestures{}
	presentation := presentCard(creationProposal("card", 0, 0, 0), nil, UiState{})
	view := drawCard(t, presentation, recorder.deps())
	for _, text := range []string{
		"个性化页面", "计数页", "把任务数一直显示出来", "添加到", "会话 Tab", "创建", "暂不需要",
		"用创造模式制作新页面，可随时移除", "创建可能耗时较长，并消耗大量 token",
	} {
		if !shows(view, text) {
			t.Fatalf("the card does not show %q, texts = %q", text, view.Texts())
		}
	}
	if err := view.Click("创建"); err != nil {
		t.Fatalf("click 创建: %v", err)
	}
	if err := view.Click("暂不需要"); err != nil {
		t.Fatalf("click 暂不需要: %v", err)
	}
	if err := view.Click("添加到: 会话 Tab"); err != nil {
		t.Fatalf("click the picker: %v", err)
	}
	if err := view.Click("创建方式与 token 消耗"); err != nil {
		t.Fatalf("click the cost notice button: %v", err)
	}
	if len(recorder.verbs) != 2 || recorder.verbs[0] != VerbCreate || recorder.verbs[1] != VerbDismiss {
		t.Fatalf("verbs = %v, want create and dismiss", recorder.verbs)
	}
	if recorder.pickers != 1 {
		t.Fatalf("picker opens = %d, want 1", recorder.pickers)
	}
	if recorder.infos != 1 {
		t.Fatalf("cost notice toggles = %d, want 1", recorder.infos)
	}
}

// TestDrawCreationCardRefusesCreateWithoutWrittenPlacement covers the written
// choice: the textarea draws and Create refuses the click while it is blank
// (ui-creation-recommendations/src/client/Card.tsx:139-149).
func TestDrawCreationCardRefusesCreateWithoutWrittenPlacement(t *testing.T) {
	recorder := &gestures{}
	selected := ChoiceCustom
	draft := ""
	presentation := presentCard(creationProposal("card", 0, 0, 0), nil, UiState{Selected: &selected, Custom: &draft})
	view := drawCard(t, presentation, recorder.deps())
	if !shows(view, "自行撰写") || !shows(view, "你希望放在哪里？") {
		t.Fatalf("the written choice does not draw, texts = %q", view.Texts())
	}
	if err := view.Click("创建"); err != nil {
		t.Fatalf("click 创建: %v", err)
	}
	if len(recorder.verbs) != 0 {
		t.Fatalf("a blank written placement started %v", recorder.verbs)
	}
}

// TestDrawCreationReceiptShowsThePhaseAction covers a settled creation card:
// its receipt and the phase's action draw, and the action reports its verb
// (ui-creation-recommendations/src/client/Card.tsx:152-157).
func TestDrawCreationReceiptShowsThePhaseAction(t *testing.T) {
	recorder := &gestures{}
	decision := &Decision{CardID: "card", Phase: PhaseInstalled, Data: DecisionData{Slot: SlotPage}}
	presentation := presentCard(creationProposal("card", 0, 0, 0), decision, UiState{})
	view := drawCard(t, presentation, recorder.deps())
	for _, text := range []string{"已安装", "添加到 · 会话 Tab", "撤销"} {
		if !shows(view, text) {
			t.Fatalf("the receipt does not show %q, texts = %q", text, view.Texts())
		}
	}
	if err := view.Click("撤销"); err != nil {
		t.Fatalf("click 撤销: %v", err)
	}
	if len(recorder.verbs) != 1 || recorder.verbs[0] != VerbUndo {
		t.Fatalf("verbs = %v, want undo", recorder.verbs)
	}
	if shows(view, "创建") {
		t.Fatalf("the settled card still shows Create, texts = %q", view.Texts())
	}
}

// TestDrawPluginCardShowsCatalogTextAndReportsGestures covers the plugin card:
// the official badge, the details target, the scope line and Enable draw, and
// each click reaches its handler
// (ui-plugin-recommendations/src/client/Card.tsx:129-157).
func TestDrawPluginCardShowsCatalogTextAndReportsGestures(t *testing.T) {
	recorder := &gestures{}
	presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{
		Lookup: Lookup{Status: LookupAvailable, Entry: CatalogEntry{
			Name: "official-search", Title: "会话搜索", Description: "检索过去的会话",
		}},
	})
	view := drawCard(t, presentation, recorder.deps())
	for _, text := range []string{"推荐插件", "官方", "会话搜索", "检索过去的会话", "启用后可在所有会话中使用", "暂不需要", "启用"} {
		if !shows(view, text) {
			t.Fatalf("the card does not show %q, texts = %q", text, view.Texts())
		}
	}
	if err := view.Click("查看详情：会话搜索"); err != nil {
		t.Fatalf("click the details target: %v", err)
	}
	if err := view.Click("启用"); err != nil {
		t.Fatalf("click 启用: %v", err)
	}
	if len(recorder.details) != 1 || recorder.details[0] != "official-search" {
		t.Fatalf("details = %v, want the plugin name", recorder.details)
	}
	if len(recorder.verbs) != 1 || recorder.verbs[0] != VerbEnable {
		t.Fatalf("verbs = %v, want enable", recorder.verbs)
	}
}

// TestDrawPluginCardHoldsLayoutWhileLoading covers the loading card: the
// placeholder title draws, Enable refuses the click, and a retry of the failed
// read reports its client-only gesture
// (ui-plugin-recommendations/src/client/Card.tsx:131-157,
// tests/card.client.spec.tsx:164-181).
func TestDrawPluginCardHoldsLayoutWhileLoading(t *testing.T) {
	recorder := &gestures{}
	presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{})
	view := drawCard(t, presentation, recorder.deps())
	if !shows(view, "搜索旧会话") {
		t.Fatalf("the loading card does not show the proposal's title, texts = %q", view.Texts())
	}
	if err := view.Click("启用"); err != nil {
		t.Fatalf("click 启用: %v", err)
	}
	if len(recorder.verbs) != 0 {
		t.Fatalf("a loading card sent %v", recorder.verbs)
	}

	failed := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{
		Lookup: Lookup{Status: LookupLost},
	})
	recorder = &gestures{}
	view = drawCard(t, failed, recorder.deps())
	if !shows(view, "无法读取插件信息，请重试。") {
		t.Fatalf("the failed read does not draw its alert, texts = %q", view.Texts())
	}
	if err := view.Click("重试"); err != nil {
		t.Fatalf("click 重试: %v", err)
	}
	if recorder.retries != 1 {
		t.Fatalf("catalog retries = %d, want 1", recorder.retries)
	}
}

// TestDrawFallbackShowsOnlyNotNow covers a card whose details failed its
// schema: the frame's summary and Not now draw, and nothing else
// (ui-action-cards/src/client/Card.tsx:129-156).
func TestDrawFallbackShowsOnlyNotNow(t *testing.T) {
	recorder := &gestures{}
	proposal := creationProposal("card", 0, 0, 0)
	proposal.Details.Slot = ""
	presentation := presentCard(proposal, nil, UiState{})
	view := drawCard(t, presentation, recorder.deps())
	for _, text := range []string{"计数页", "暂不需要"} {
		if !shows(view, text) {
			t.Fatalf("the fallback does not show %q, texts = %q", text, view.Texts())
		}
	}
	if shows(view, "个性化页面") || shows(view, "创建") {
		t.Fatalf("the fallback draws the body, texts = %q", view.Texts())
	}
	if err := view.Click("暂不需要"); err != nil {
		t.Fatalf("click 暂不需要: %v", err)
	}
	if len(recorder.verbs) != 1 || recorder.verbs[0] != VerbDismiss {
		t.Fatalf("verbs = %v, want dismiss", recorder.verbs)
	}
}

// TestDrawFoldedBriefReportsItsToggle covers the frame's folded brief: a long
// brief draws 展开 and its click reaches the shell, while an expanded one draws
// 收起 (ui-action-cards/src/client/Card.tsx:61-65).
func TestDrawFoldedBriefReportsItsToggle(t *testing.T) {
	recorder := &gestures{}
	toggles := 0
	deps := recorder.deps()
	deps.OnToggleBrief = func() { toggles++ }
	proposal := creationProposal("card", 0, 0, 0)
	proposal.Brief = strings.Repeat("条", 131)
	presentation := presentCard(proposal, nil, UiState{})
	view := drawCard(t, presentation, deps)
	if !shows(view, "展开") {
		t.Fatalf("the folded brief offers no 展开, texts = %q", view.Texts())
	}
	if err := view.Click("展开"); err != nil {
		t.Fatalf("click 展开: %v", err)
	}
	if toggles != 1 {
		t.Fatalf("brief toggles = %d, want 1", toggles)
	}
	expanded := presentCard(proposal, nil, UiState{BriefExpanded: true})
	view = drawCard(t, expanded, deps)
	if !shows(view, "收起") {
		t.Fatalf("the expanded brief offers no 收起, texts = %q", view.Texts())
	}
}

// TestDrawDarkPaletteDrawsTheSameCard covers the dark appearance: the same
// presentation draws with the dark palette's fills.
func TestDrawDarkPaletteDrawsTheSameCard(t *testing.T) {
	palette := DarkPalette()
	recorder := &gestures{}
	deps := recorder.deps()
	deps.Palette = &palette
	presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{
		Lookup: Lookup{Status: LookupAvailable, Entry: CatalogEntry{Name: "official-search", Title: "会话搜索"}},
	})
	view := drawCard(t, presentation, deps)
	if !shows(view, "会话搜索") || !shows(view, "启用") {
		t.Fatalf("the dark card does not draw, texts = %q", view.Texts())
	}
}
