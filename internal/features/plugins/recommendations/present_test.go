package recommendations

import "testing"

// presentCard presents one proposal with its decision and browser state.
func presentCard(proposal Proposal, decision *Decision, ui UiState) Presentation {
	return Present(Card{Proposal: proposal, Decision: decision}, ui)
}

// actionOf finds one action of a list by its verb.
func actionOf(t *testing.T, actions []Action, verb Verb) Action {
	t.Helper()
	for _, action := range actions {
		if action.Verb == verb {
			return action
		}
	}
	t.Fatalf("no %q action in %+v", verb, actions)
	return Action{}
}

// actionAbsent fails when the verb is offered.
func actionAbsent(t *testing.T, actions []Action, verb Verb) {
	t.Helper()
	for _, action := range actions {
		if action.Verb == verb {
			t.Fatalf("%q is offered in %+v, want it absent", verb, actions)
		}
	}
}

// lineTexts lists a body's status and alert lines.
func lineTexts(lines []Line) []string {
	texts := make([]string, 0, len(lines))
	for _, line := range lines {
		texts = append(texts, line.Text)
	}
	return texts
}

// hasLine reports whether any line reads text.
func hasLine(lines []Line, text string) bool {
	for _, line := range lines {
		if line.Text == text {
			return true
		}
	}
	return false
}

// TestPresentCreationOffersTheRecommendedLocation covers an untouched card: the
// picker starts on the proposal's placement, the footer offers Not now and
// Create, and the cost notice opens until dismissed
// (ui-creation-recommendations/src/client/Card.tsx:85-90,105-151).
func TestPresentCreationOffersTheRecommendedLocation(t *testing.T) {
	presentation := presentCard(creationProposal("card", 0, 0, 0), nil, UiState{})
	if presentation.Fallback {
		t.Fatal("a valid card presented the frame fallback")
	}
	if presentation.Heading != "个性化页面" {
		t.Fatalf("heading = %q, want %q", presentation.Heading, "个性化页面")
	}
	if presentation.Controls == nil {
		t.Fatal("an unacted card offers no controls")
	}
	if presentation.Controls.Slot != SlotPage || presentation.Controls.Location != Choice(SlotPage) {
		t.Fatalf("picker = %q/%q, want the recommended %q", presentation.Controls.Location, presentation.Controls.Slot, SlotPage)
	}
	if presentation.Controls.Value != "会话 Tab" {
		t.Fatalf("picker value = %q, want %q", presentation.Controls.Value, "会话 Tab")
	}
	if got := len(presentation.Controls.Choices); got != 4 {
		t.Fatalf("picker offers %d entries, want 4", got)
	}
	create := actionOf(t, presentation.Controls.Actions, VerbCreate)
	if create.Label != "创建" || create.Disabled {
		t.Fatalf("create = %+v, want an enabled 创建", create)
	}
	dismiss := actionOf(t, presentation.Controls.Actions, VerbDismiss)
	if dismiss.Label != "暂不需要" || dismiss.Disabled {
		t.Fatalf("dismiss = %+v, want an enabled 暂不需要", dismiss)
	}
	if presentation.Info == nil || !presentation.Info.Open {
		t.Fatalf("cost notice = %+v, want it open before dismissal", presentation.Info)
	}
	if got := len(presentation.Info.Lines); got != 3 {
		t.Fatalf("cost notice has %d lines, want 3", got)
	}
	if presentation.Placement != nil {
		t.Fatalf("an unacted card shows the receipt %q", presentation.Placement.Text)
	}
}

// TestPresentCreationFollowsWrittenPlacement covers the written choice: the
// textarea appears, Create waits for non-blank text, and the sent placement is
// the recommended slot plus the trimmed text
// (ui-creation-recommendations/src/client/Card.tsx:139-149,
// ui-creation-recommendations/tests/card.client.spec.tsx:45-65).
func TestPresentCreationFollowsWrittenPlacement(t *testing.T) {
	selected := ChoiceCustom
	draft := "  左侧入口打开全屏日历  "
	presentation := presentCard(creationProposal("card", 0, 0, 0), nil, UiState{Selected: &selected, Custom: &draft})
	if presentation.Controls.Location != ChoiceCustom || presentation.Controls.Custom == nil {
		t.Fatalf("picker controls = %+v, want the written field", presentation.Controls)
	}
	if create := actionOf(t, presentation.Controls.Actions, VerbCreate); create.Disabled {
		t.Fatal("Create is disabled with a written placement")
	}
	location := presentation.SendLocation()
	if location.Slot != SlotPage || location.CustomLocation != "左侧入口打开全屏日历" {
		t.Fatalf("sent location = %+v, want the trimmed text and the recommended slot", location)
	}
	if !location.Valid() {
		t.Fatal("a valid written placement was rejected")
	}

	empty := ""
	presentation = presentCard(creationProposal("card", 0, 0, 0), nil, UiState{Selected: &selected, Custom: &empty})
	if create := actionOf(t, presentation.Controls.Actions, VerbCreate); !create.Disabled {
		t.Fatalf("create = %+v, want it disabled for an empty written placement", create)
	}
}

// TestPresentCreationSettledShowsRecordedPlacement covers a settled card: the
// recorded placement replaces the picker, and the phase's own action remains
// (ui-creation-recommendations/src/client/Card.tsx:152-157,
// ui-creation-recommendations/tests/card.client.spec.tsx:67-86).
func TestPresentCreationSettledShowsRecordedPlacement(t *testing.T) {
	decision := &Decision{CardID: "card", Phase: PhaseDismissed, Data: DecisionData{Slot: SlotRight}}
	presentation := presentCard(creationProposal("card", 0, 0, 0), decision, UiState{})
	if presentation.Controls != nil {
		t.Fatal("a settled card still offers the picker")
	}
	if presentation.Placement == nil || presentation.Placement.Text != "添加到 · 右侧栏" {
		t.Fatalf("receipt = %+v, want the recorded placement", presentation.Placement)
	}
	if presentation.PhaseText != "已忽略" {
		t.Fatalf("phase text = %q, want %q", presentation.PhaseText, "已忽略")
	}
	if len(presentation.Placement.Actions) != 0 {
		t.Fatalf("a dismissed card offers %+v, want no action", presentation.Placement.Actions)
	}

	written := &Decision{CardID: "card", Phase: PhaseInstalled, Data: DecisionData{Slot: SlotPage, CustomLocation: "右侧查看当前会话的 Context"}}
	presentation = presentCard(creationProposal("card", 0, 0, 0), written, UiState{})
	if presentation.Placement.Text != "添加到 · 右侧查看当前会话的 Context" {
		t.Fatalf("receipt = %q, want the recorded written placement", presentation.Placement.Text)
	}
	if undo := actionOf(t, presentation.Placement.Actions, VerbUndo); undo.Label != "撤销" {
		t.Fatalf("undo = %+v, want 撤销", undo)
	}
}

// TestPresentCreationOffersRetryAfterOpenPhases covers the phases that reopen
// Create, and the receipt of the phases that do not
// (ui-creation-recommendations/src/client/Card.tsx:88,154-156,177-182).
func TestPresentCreationOffersRetryAfterOpenPhases(t *testing.T) {
	for _, phase := range []Phase{PhaseCancelled, PhaseFailed, PhaseInterrupted, PhaseUnconfirmed} {
		decision := &Decision{CardID: "card", Phase: phase, Data: DecisionData{Slot: SlotPage}}
		presentation := presentCard(creationProposal("card", 0, 0, 0), decision, UiState{})
		if presentation.Controls == nil {
			t.Fatalf("%s: no controls, want the retry", phase)
		}
		if create := actionOf(t, presentation.Controls.Actions, VerbCreate); create.Label != "重新创建" {
			t.Fatalf("%s: create label = %q, want %q", phase, create.Label, "重新创建")
		}
	}

	cases := []struct {
		phase Phase
		verb  Verb
		label string
	}{
		{PhaseCreating, VerbCancel, "取消创建"},
		{PhaseInstalled, VerbUndo, "撤销"},
		{PhaseKept, VerbUndo, "撤销"},
		{PhaseRemoved, VerbRestore, "恢复"},
	}
	for _, c := range cases {
		decision := &Decision{CardID: "card", Phase: c.phase, Data: DecisionData{Slot: SlotPage}}
		presentation := presentCard(creationProposal("card", 0, 0, 0), decision, UiState{})
		if presentation.Controls != nil {
			t.Fatalf("%s: still offers controls", c.phase)
		}
		if action := actionOf(t, presentation.Placement.Actions, c.verb); action.Label != c.label {
			t.Fatalf("%s: action label = %q, want %q", c.phase, action.Label, c.label)
		}
	}

	// A pending action disables the receipt's button and relabels it.
	decision := &Decision{CardID: "card", Phase: PhaseCreating, Data: DecisionData{Slot: SlotPage}}
	presentation := presentCard(creationProposal("card", 0, 0, 0), decision, UiState{Pending: VerbCancel})
	cancel := actionOf(t, presentation.Placement.Actions, VerbCancel)
	if cancel.Label != "正在取消…" || !cancel.Disabled {
		t.Fatalf("pending cancel = %+v, want a disabled 正在取消…", cancel)
	}
}

// TestPresentCreationApplicationCopy covers the change-outcome lines: they
// speak about the change, and a failed creation leaves that to its phase line
// (ui-creation-recommendations/src/client/Card.tsx:34-37,131-132,218-230).
func TestPresentCreationApplicationCopy(t *testing.T) {
	cases := []struct {
		phase       Phase
		application Application
		want        string
	}{
		{PhaseInstalled, ApplicationRestartRequired, "变更已保存，重启 DSH 后生效"},
		{PhaseKept, ApplicationCancelled, "上一步更改已取消"},
		{PhaseRemoved, ApplicationOverridden, "其他配置覆盖了本次变更"},
		{PhaseInstalled, ApplicationFailed, "上一步更改未生效，请到插件页查看"},
	}
	for _, c := range cases {
		decision := &Decision{CardID: "card", Phase: c.phase, Data: DecisionData{Slot: SlotPage, Application: c.application}}
		presentation := presentCard(creationProposal("card", 0, 0, 0), decision, UiState{})
		if !hasLine(presentation.Lines, c.want) {
			t.Fatalf("%s/%s: lines = %v, want %q", c.phase, c.application, lineTexts(presentation.Lines), c.want)
		}
	}
	failed := &Decision{CardID: "card", Phase: PhaseFailed, Data: DecisionData{Slot: SlotPage, Application: ApplicationFailed}}
	presentation := presentCard(creationProposal("card", 0, 0, 0), failed, UiState{})
	if len(presentation.Lines) != 0 {
		t.Fatalf("failed creation lines = %v, want only the phase copy", lineTexts(presentation.Lines))
	}
	if presentation.PhaseText != "创建失败，可重试" {
		t.Fatalf("phase text = %q, want the creation failure copy", presentation.PhaseText)
	}
}

// TestPresentCreationCostNotice covers the notice's stored preference, its
// reopening, and the line that appears once a bundle exists
// (ui-creation-recommendations/src/client/Card.tsx:107-124,
// tests/card.client.spec.tsx:88-102,155-162).
func TestPresentCreationCostNotice(t *testing.T) {
	presentation := presentCard(creationProposal("card", 0, 0, 0), nil, UiState{NoticeDismissed: true})
	if presentation.Info.Open {
		t.Fatal("the notice reopened after its stored dismissal")
	}
	open := true
	presentation = presentCard(creationProposal("card", 0, 0, 0), nil, UiState{NoticeDismissed: true, Info: &open})
	if !presentation.Info.Open {
		t.Fatal("the notice did not reopen")
	}
	decision := &Decision{CardID: "card", Phase: PhaseCreating, Data: DecisionData{Slot: SlotPage, BundleName: "@dsh-local/view-fixture"}}
	presentation = presentCard(creationProposal("card", 0, 0, 0), decision, UiState{})
	if got := len(presentation.Info.Lines); got != 4 {
		t.Fatalf("notice lines = %d, want 4 with the retained-source line", got)
	}
	if !hasLine(presentation.Info.Lines, "撤销后，源码仍保留在原工作区的 .dsh-created-plugins/ 文件夹中") {
		t.Fatalf("notice lines = %+v, want the retained-source line", presentation.Info.Lines)
	}
}

// TestPresentCreationUnknownPhaseIsSettledUnnamed covers a phase the card does
// not know: it is settled, shows the recorded placement, and names no status
// (ui-creation-recommendations/tests/card.client.spec.tsx:258-267).
func TestPresentCreationUnknownPhaseIsSettledUnnamed(t *testing.T) {
	decision := &Decision{CardID: "card", Phase: "archived", Data: DecisionData{Slot: "elsewhere"}}
	presentation := presentCard(creationProposal("card", 0, 0, 0), decision, UiState{})
	if presentation.PhaseText != "" {
		t.Fatalf("phase text = %q, want none", presentation.PhaseText)
	}
	if presentation.Controls != nil {
		t.Fatal("an unknown phase reopened the card")
	}
	if presentation.Placement.Text != "添加到 · 会话 Tab" {
		t.Fatalf("receipt = %q, want the proposal's placement", presentation.Placement.Text)
	}
	if len(presentation.Lines) != 0 {
		t.Fatalf("lines = %v, want none", lineTexts(presentation.Lines))
	}
}

// TestPresentCreationErrorCopy covers a refused or lost action: the card keeps
// its controls, adds an alert line, and reads an unnamed reason as unavailable
// (ui-creation-recommendations/src/client/Card.tsx:30-32,97-103,232-243).
func TestPresentCreationErrorCopy(t *testing.T) {
	cases := []struct {
		reason Reason
		want   string
	}{
		{ReasonUnavailable, "暂时无法执行，请到插件页面查看"},
		{ReasonReadOnly, "当前会话为只读模式，创建页面需要切换权限预设"},
		{ReasonSourceMissing, "页面文件已不在，需要重新提案"},
		{ReasonTransport, "暂时无法确认结果，请重新连接并查看卡片状态后再重试"},
		{ReasonUnknown, "这条推荐已不可用"},
	}
	for _, c := range cases {
		presentation := presentCard(creationProposal("card", 0, 0, 0), nil, UiState{Err: c.reason})
		if !hasLine(presentation.Lines, c.want) {
			t.Fatalf("%s: lines = %v, want %q", c.reason, lineTexts(presentation.Lines), c.want)
		}
		if !presentation.Lines[0].Alert {
			t.Fatalf("%s: the action error is not an alert", c.reason)
		}
	}
}

// TestPresentCreationStartingContent covers the folded starting content: it is
// absent when the proposal carries none and shortened past the budget
// (ui-creation-recommendations/src/client/Card.tsx:127-130,
// tests/card.client.spec.tsx:245-256).
func TestPresentCreationStartingContent(t *testing.T) {
	presentation := presentCard(creationProposal("card", 0, 0, 0), nil, UiState{})
	if presentation.Initial != nil {
		t.Fatalf("initial content = %+v, want none", presentation.Initial)
	}
	proposal := creationProposal("card", 0, 0, 0)
	proposal.Details.InitialContent = "1. 导出成功\n2. 断网提示清楚"
	proposal.Details.HasInitialContent = true
	presentation = presentCard(proposal, nil, UiState{})
	if presentation.Initial == nil || presentation.Initial.Folded {
		t.Fatalf("initial content = %+v, want a short unfolded block", presentation.Initial)
	}
	if presentation.Initial.Label != "预填内容" || presentation.Initial.ExpandLabel != "展开内容" {
		t.Fatalf("initial content copy = %+v", presentation.Initial)
	}
	long := ""
	for i := 0; i < 131; i++ {
		long += "条"
	}
	proposal.Details.InitialContent = long
	presentation = presentCard(proposal, nil, UiState{})
	if !presentation.Initial.Folded {
		t.Fatal("131 wide graphemes did not fold the starting content")
	}
}

// TestPresentInvalidDetailsFallBack covers a card whose details fail its
// kind's schema: it presents the frame's fallback, whose only action is Not now
// (ui-creation-recommendations/src/client/Card.tsx:83,
// ui-plugin-recommendations/src/client/Card.tsx:215-222).
func TestPresentInvalidDetailsFallBack(t *testing.T) {
	proposal := creationProposal("card", 0, 0, 0)
	proposal.Details.Slot = ""
	presentation := presentCard(proposal, nil, UiState{})
	if !presentation.Fallback || presentation.Controls != nil {
		t.Fatalf("invalid creation details presented %+v, want the fallback", presentation)
	}
	dismiss := actionOf(t, presentation.Footer.Actions, VerbDismiss)
	if dismiss.Label != "暂不需要" {
		t.Fatalf("fallback dismiss = %+v, want 暂不需要", dismiss)
	}

	plugin := pluginProposal("card", 0, 0, 0, "")
	presentation = presentCard(plugin, nil, UiState{})
	if !presentation.Fallback || presentation.Detail != nil {
		t.Fatalf("invalid plugin details presented %+v, want the fallback", presentation)
	}
	if len(presentation.Footer.Actions) != 1 {
		t.Fatalf("fallback actions = %+v, want only Not now", presentation.Footer.Actions)
	}
}

// TestPresentPluginShowsCatalogText covers an available plugin: its catalog
// title and description fill one details target, and the footer offers Not now
// and Enable
// (ui-plugin-recommendations/src/client/Card.tsx:129-157,
// tests/card.client.spec.tsx:57-74).
func TestPresentPluginShowsCatalogText(t *testing.T) {
	ui := UiState{Lookup: Lookup{Status: LookupAvailable, Entry: CatalogEntry{
		Name: "official-search", Title: "会话搜索", Description: "检索过去的会话",
	}}}
	presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, ui)
	if presentation.Heading != "推荐插件" || presentation.Badge != "官方" {
		t.Fatalf("header = %q/%q, want 推荐插件/官方", presentation.Heading, presentation.Badge)
	}
	if presentation.Fallback || presentation.Loading {
		t.Fatalf("presentation = %+v, want a loaded body", presentation)
	}
	detail := presentation.Detail
	if detail == nil || detail.Title != "会话搜索" || detail.Label != "查看详情：会话搜索" {
		t.Fatalf("details target = %+v, want the catalog title", detail)
	}
	if !detail.HasDescription || detail.Placeholder || detail.Description != "检索过去的会话" {
		t.Fatalf("description = %+v, want the catalog description", detail)
	}
	if presentation.Footer.Scope != "启用后可在所有会话中使用" {
		t.Fatalf("scope = %q", presentation.Footer.Scope)
	}
	if enable := actionOf(t, presentation.Footer.Actions, VerbEnable); enable.Label != "启用" || enable.Disabled {
		t.Fatalf("enable = %+v, want an enabled 启用", enable)
	}
	if dismiss := actionOf(t, presentation.Footer.Actions, VerbDismiss); dismiss.Label != "暂不需要" {
		t.Fatalf("dismiss = %+v, want 暂不需要", dismiss)
	}
	if len(presentation.Lines) != 0 {
		t.Fatalf("lines = %v, want none", lineTexts(presentation.Lines))
	}
}

// TestPresentPluginLoadingHoldsLayout covers the first lookup: the proposal's
// title, a placeholder, and disabled actions keep the final layout while the
// Host answers (ui-plugin-recommendations/src/client/Card.tsx:80-84,131-157,
// tests/card.client.spec.tsx:164-181).
func TestPresentPluginLoadingHoldsLayout(t *testing.T) {
	presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{})
	if !presentation.Loading {
		t.Fatal("a pending lookup did not hold the layout")
	}
	detail := presentation.Detail
	if detail.Title != "搜索旧会话" {
		t.Fatalf("title = %q, want the proposal's title while loading", detail.Title)
	}
	if !detail.HasDescription || !detail.Placeholder {
		t.Fatalf("description = %+v, want the placeholder", detail)
	}
	for _, verb := range []Verb{VerbEnable, VerbDismiss} {
		if action := actionOf(t, presentation.Footer.Actions, verb); !action.Disabled {
			t.Fatalf("%s = %+v, want it disabled while loading", verb, action)
		}
	}
	actionAbsent(t, presentation.Footer.Actions, VerbRetryLookup)
}

// TestPresentPluginRemembersCatalog covers a revisited card: remembered catalog
// text renders at once, before this card's own lookup returns
// (ui-plugin-recommendations/src/client/Card.tsx:76-79,196-208).
func TestPresentPluginRemembersCatalog(t *testing.T) {
	catalog := NewCatalog()
	catalog.Put(CatalogEntry{Name: "official-search", Title: "会话搜索", Description: "检索过去的会话"})
	presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{Catalog: catalog})
	if presentation.Loading {
		t.Fatal("remembered catalog text still showed the loading layout")
	}
	if presentation.Detail.Title != "会话搜索" || presentation.Detail.Placeholder {
		t.Fatalf("details target = %+v, want the remembered text", presentation.Detail)
	}
	if enable := actionOf(t, presentation.Footer.Actions, VerbEnable); enable.Disabled {
		t.Fatalf("enable = %+v, want it enabled", enable)
	}
}

// TestPresentPluginRefusedOrLostLookup covers a failed catalog read: the card
// keeps Not now and a retry of the read, but not Enable, and names the problem
// (ui-plugin-recommendations/src/client/Card.tsx:101-113,146-149,
// tests/card.client.spec.tsx:131-154).
func TestPresentPluginRefusedOrLostLookup(t *testing.T) {
	cached := NewCatalog()
	cached.Put(CatalogEntry{Name: "official-search", Title: "会话搜索", Description: "检索过去的会话"})
	refused := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{
		Catalog: cached, Lookup: Lookup{Status: LookupRefused, Reason: ReasonUnavailable},
	})
	if !hasLine(refused.Lines, "这个插件当前无法启用，请在插件页检查。") {
		t.Fatalf("refused lines = %v", lineTexts(refused.Lines))
	}
	if refused.Detail.Title != "搜索旧会话" {
		t.Fatalf("refused title = %q, want the proposal's title", refused.Detail.Title)
	}
	actionOf(t, refused.Footer.Actions, VerbRetryLookup)
	actionAbsent(t, refused.Footer.Actions, VerbEnable)
	if !refused.Lines[len(refused.Lines)-1].Alert {
		t.Fatal("the lookup problem is not an alert")
	}

	lost := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{
		Lookup: Lookup{Status: LookupLost},
	})
	if !hasLine(lost.Lines, "无法读取插件信息，请重试。") {
		t.Fatalf("lost lines = %v", lineTexts(lost.Lines))
	}
	actionOf(t, lost.Footer.Actions, VerbRetryLookup)
}

// TestPresentPluginSettledStatuses covers a settled card: the recorded phase's
// copy, no actions, and a restart-required enable reading as such
// (ui-plugin-recommendations/src/client/Card.tsx:53-60,92-102).
func TestPresentPluginSettledStatuses(t *testing.T) {
	cases := []struct {
		decision *Decision
		want     string
	}{
		{&Decision{CardID: "card", Phase: PhaseEnabled}, "已启用"},
		{&Decision{CardID: "card", Phase: PhaseEnabled, Data: DecisionData{Application: ApplicationRestartRequired}}, "已保存，重启 DSH 后生效"},
		{&Decision{CardID: "card", Phase: PhaseAlreadyEnabled}, "已在插件页开启，可查看详情了解运行状态"},
		{&Decision{CardID: "card", Phase: PhaseDismissed}, "已忽略"},
	}
	for _, c := range cases {
		presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), c.decision,
			UiState{Lookup: Lookup{Status: LookupAvailable, Entry: CatalogEntry{Name: "official-search", Title: "会话搜索"}}})
		if !hasLine(presentation.Lines, c.want) {
			t.Fatalf("%s: lines = %v, want %q", c.decision.Phase, lineTexts(presentation.Lines), c.want)
		}
		if presentation.Footer != nil {
			t.Fatalf("%s: settled card offers %+v, want no actions", c.decision.Phase, presentation.Footer.Actions)
		}
	}
	future := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), &Decision{CardID: "card", Phase: "future-phase"}, UiState{})
	if len(future.Lines) != 0 || future.Footer != nil {
		t.Fatalf("unknown phase presented lines %v and footer %+v, want neither", lineTexts(future.Lines), future.Footer)
	}
}

// TestPresentPluginFailureCopy covers a failed enable: the status line and the
// error code's own alert, and the retry label
// (ui-plugin-recommendations/src/client/Card.tsx:113-114,154,
// tests/card.client.spec.tsx:110-122).
func TestPresentPluginFailureCopy(t *testing.T) {
	version := presentCard(pluginProposal("card", 0, 0, 0, "official-search"),
		&Decision{CardID: "card", Phase: PhaseFailed, Data: DecisionData{ErrorCode: "incompatible-version"}},
		UiState{Lookup: Lookup{Status: LookupAvailable, Entry: CatalogEntry{Name: "official-search", Title: "会话搜索"}}})
	if !hasLine(version.Lines, "启用失败。可重试或在插件页检查。") {
		t.Fatalf("failed lines = %v", lineTexts(version.Lines))
	}
	if !hasLine(version.Lines, "插件与当前 DSH 版本不兼容，请更新 DSH 后重试。") {
		t.Fatalf("failed lines = %v, want the version error", lineTexts(version.Lines))
	}
	if enable := actionOf(t, version.Footer.Actions, VerbEnable); enable.Label != "重试启用" {
		t.Fatalf("enable label = %q, want 重试启用", enable.Label)
	}

	management := presentCard(pluginProposal("card", 0, 0, 0, "official-search"),
		&Decision{CardID: "card", Phase: PhaseFailed, Data: DecisionData{ErrorCode: "operation-error"}},
		UiState{Lookup: Lookup{Status: LookupAvailable, Entry: CatalogEntry{Name: "official-search", Title: "会话搜索"}}})
	if !hasLine(management.Lines, "无法启用插件，请打开详情检查错误后重试。") {
		t.Fatalf("failed lines = %v, want the management error", lineTexts(management.Lines))
	}

	plain := presentCard(pluginProposal("card", 0, 0, 0, "official-search"),
		&Decision{CardID: "card", Phase: PhaseFailed}, UiState{})
	if len(plain.Lines) != 1 {
		t.Fatalf("lines = %v, want only the status", lineTexts(plain.Lines))
	}
}

// TestPresentPluginAlreadyOn covers a plugin already selected in Plugins: it
// shows that state without any action
// (ui-plugin-recommendations/tests/card.client.spec.tsx:124-129).
func TestPresentPluginAlreadyOn(t *testing.T) {
	presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, UiState{
		Lookup: Lookup{Status: LookupAvailable, Entry: CatalogEntry{Name: "official-search", Title: "会话搜索", Enabled: true}},
	})
	if !hasLine(presentation.Lines, "已在插件页开启，可查看详情了解运行状态") {
		t.Fatalf("lines = %v", lineTexts(presentation.Lines))
	}
	if presentation.Footer != nil {
		t.Fatalf("an enabled plugin offers %+v, want no actions", presentation.Footer.Actions)
	}
}

// TestPresentPluginActionError covers an unsuccessful click: the card keeps its
// actions and explains the refusal, reading a reason the plugin list does not
// name as unavailable (ui-plugin-recommendations/src/client/Card.tsx:47-51,116-127,224-235).
func TestPresentPluginActionError(t *testing.T) {
	ui := UiState{
		Lookup: Lookup{Status: LookupAvailable, Entry: CatalogEntry{Name: "official-search", Title: "会话搜索"}},
		Err:    ReasonReadOnly,
	}
	presentation := presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, ui)
	if !hasLine(presentation.Lines, "这个插件当前无法启用，请在插件页检查。") {
		t.Fatalf("lines = %v, want the unavailable copy", lineTexts(presentation.Lines))
	}
	actionOf(t, presentation.Footer.Actions, VerbEnable)

	ui.Err = ReasonAccessDenied
	presentation = presentCard(pluginProposal("card", 0, 0, 0, "official-search"), nil, ui)
	if !hasLine(presentation.Lines, "没有修改此配置的权限。") {
		t.Fatalf("lines = %v, want the access-denied copy", lineTexts(presentation.Lines))
	}
}
