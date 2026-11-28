package userquestions

import (
	"errors"
	"reflect"
	"testing"
)

// recommendedQuestions is the batch the composer starts with: a single-select
// question whose first option is recommended, an optionless one, and a
// multi-select one with two recommended choices.
func recommendedQuestions() []Question {
	return []Question{
		{
			ID:       "profile",
			Header:   "偏好",
			Question: "选择候选人类型",
			Detail:   "按当前空缺岗位的优先级选择。",
			Options: []Option{
				{Label: "工程落地型 (Recommended)", Description: "优先工程交付。"},
				{Label: "研究潜力型"},
			},
		},
		{ID: "detail", Question: "补充你的要求"},
		{
			ID: "signals", Question: "选择重要信号（可多选）", MultiSelect: true,
			Options: []Option{{Label: "系统设计"}, {Label: "代码质量"}, {Label: "产品判断"}},
		},
	}
}

// TestParseRecommendedLabel covers the English and Chinese suffixes and leaves
// ordinary labels alone (QuestionComposer.tsx:45-50).
func TestParseRecommendedLabel(t *testing.T) {
	cases := []struct {
		label       string
		wantDisplay string
		wantMarked  bool
	}{
		{"Fast (Recommended)", "Fast", true},
		{"Fast (recommended)", "Fast", true},
		{"Types（推荐）", "Types", true},
		{"Types(推荐)", "Types", true},
		{"Fast", "Fast", false},
		{"Fast (Recommended) mode", "Fast (Recommended) mode", false},
	}
	for _, test := range cases {
		display, marked := ParseRecommendedLabel(test.label)
		if display != test.wantDisplay || marked != test.wantMarked {
			t.Errorf("ParseRecommendedLabel(%q) = %q, %v; want %q, %v",
				test.label, display, marked, test.wantDisplay, test.wantMarked)
		}
	}
}

// TestRecommendedOptions covers the implicit draft selection: every marked
// choice of a multi-select question, only a marked first choice of a
// single-select one (QuestionComposer.tsx:56-60).
func TestRecommendedOptions(t *testing.T) {
	single := Question{
		ID: "first", Question: "First?",
		Options: []Option{{Label: "A (Recommended)"}, {Label: "B (Recommended)"}},
	}
	if got := RecommendedOptions(single); !reflect.DeepEqual(got, []string{"A (Recommended)"}) {
		t.Errorf("single-select defaults = %v, want only A", got)
	}
	multi := Question{
		ID: "checks", Question: "Which checks?", MultiSelect: true,
		Options: []Option{{Label: "Unit (Recommended)"}, {Label: "Lint"}, {Label: "Types（推荐）"}},
	}
	if got := RecommendedOptions(multi); !reflect.DeepEqual(got, []string{"Unit (Recommended)", "Types（推荐）"}) {
		t.Errorf("multi-select defaults = %v", got)
	}
}

// TestInitialDraftsRecordedAnswers covers the review card's drafts: the record
// echoes ids rather than order, and a recorded empty answer is a skip
// (QuestionComposer.tsx:183-196).
func TestInitialDraftsRecordedAnswers(t *testing.T) {
	recorded := []AnswerItem{
		{ID: "signals", Selected: []string{}},
		{ID: "profile", Selected: []string{"工程落地型 (Recommended)"}},
		{ID: "detail", Selected: []string{}, Custom: "要能独立排查线上问题"},
	}
	drafts := InitialDrafts(recommendedQuestions(), recorded, true)
	want := []DraftAnswer{
		{Selected: []string{"工程落地型 (Recommended)"}},
		{Selected: []string{}, Custom: "要能独立排查线上问题"},
		{Selected: []string{}, Skipped: true},
	}
	if !reflect.DeepEqual(drafts, want) {
		t.Errorf("drafts = %#v\nwant %#v", drafts, want)
	}
}

// TestInitialDraftsRecommendedDefaults checks the live card's implicit
// selection.
func TestInitialDraftsRecommendedDefaults(t *testing.T) {
	drafts := InitialDrafts([]Question{{
		ID: "checks", Question: "Which checks?", MultiSelect: true,
		Options: []Option{{Label: "Unit (Recommended)"}, {Label: "Lint"}},
	}}, nil, false)
	if !reflect.DeepEqual(drafts[0].Selected, []string{"Unit (Recommended)"}) {
		t.Errorf("defaults = %v", drafts[0].Selected)
	}
}

// TestChoose covers the single-select replacement and the multi-select toggle
// (QuestionComposer.tsx:357-367).
func TestChoose(t *testing.T) {
	single := Question{ID: "mode", Question: "Mode", Options: []Option{{Label: "A"}, {Label: "B"}}}
	draft := DraftAnswer{Selected: []string{"A"}, Custom: "typed"}
	next, advance := Choose(single, draft, "B")
	if !advance {
		t.Error("a single-select choice does not advance")
	}
	if !reflect.DeepEqual(next.Selected, []string{"B"}) || next.Custom != "" {
		t.Errorf("single-select draft = %#v, want B and no custom", next)
	}

	multi := Question{ID: "checks", Question: "Checks", MultiSelect: true,
		Options: []Option{{Label: "A"}, {Label: "B"}}}
	draft = DraftAnswer{Selected: []string{"A"}, Custom: "note"}
	next, advance = Choose(multi, draft, "B")
	if advance {
		t.Error("a multi-select choice advances")
	}
	if !reflect.DeepEqual(next.Selected, []string{"A", "B"}) || next.Custom != "note" {
		t.Errorf("multi-select draft = %#v, want A, B and the custom text", next)
	}
	next, _ = Choose(multi, next, "A")
	if !reflect.DeepEqual(next.Selected, []string{"B"}) {
		t.Errorf("toggled-off draft = %#v, want B", next)
	}
}

// TestEditCustom covers the two custom-answer shapes
// (QuestionComposer.tsx:434-442).
func TestEditCustom(t *testing.T) {
	single := Question{ID: "mode", Question: "Mode", Options: []Option{{Label: "A"}}}
	draft := EditCustom(single, DraftAnswer{Selected: []string{"A"}}, "typed")
	if len(draft.Selected) != 0 || draft.Custom != "typed" {
		t.Errorf("single-select custom draft = %#v, want selection cleared", draft)
	}
	multi := Question{ID: "checks", Question: "Checks", MultiSelect: true}
	draft = EditCustom(multi, DraftAnswer{Selected: []string{"A"}}, "typed")
	if !reflect.DeepEqual(draft.Selected, []string{"A"}) || draft.Custom != "typed" {
		t.Errorf("multi-select custom draft = %#v, want the labels kept", draft)
	}
}

// TestBuildAnswerMultiSelect is the multi-select submission content: checked
// labels plus the custom text reach the wire together
// (QuestionComposer.tsx:311-358).
func TestBuildAnswerMultiSelect(t *testing.T) {
	questions := []Question{
		{ID: "checks", Question: "Which checks?", MultiSelect: true,
			Options: []Option{{Label: "系统设计"}, {Label: "代码质量"}, {Label: "产品判断"}}},
	}
	drafts := []DraftAnswer{{Selected: []string{"系统设计", "代码质量"}, Custom: "  沟通能力 "}}
	answer, err := BuildAnswer(questions, drafts)
	if err != nil {
		t.Fatalf("BuildAnswer: %v", err)
	}
	want := Answer{Answers: []AnswerItem{
		{ID: "checks", Selected: []string{"系统设计", "代码质量"}, Custom: "沟通能力"},
	}}
	if !reflect.DeepEqual(answer, want) {
		t.Errorf("answer = %#v\nwant %#v", answer, want)
	}
	if err := ValidateAnswer(questions, answer); err != nil {
		t.Errorf("ValidateAnswer rejected the batch: %v", err)
	}
}

// TestBuildAnswerSingleSelect covers the single-select encodings: a chosen
// label, a custom answer that replaces the selection, and an explicit skip.
func TestBuildAnswerSingleSelect(t *testing.T) {
	questions := []Question{
		{ID: "mode", Question: "Mode", Options: []Option{{Label: "Fast"}, {Label: "Slow"}}},
		{ID: "extra", Question: "Anything else?"},
		{ID: "checks", Question: "Checks", MultiSelect: true, Options: []Option{{Label: "Lint"}}},
	}
	drafts := []DraftAnswer{
		{Selected: []string{"Fast"}},
		{Custom: "be careful"},
		{Skipped: true},
	}
	answer, err := BuildAnswer(questions, drafts)
	if err != nil {
		t.Fatalf("BuildAnswer: %v", err)
	}
	want := Answer{Answers: []AnswerItem{
		{ID: "mode", Selected: []string{"Fast"}},
		{ID: "extra", Selected: []string{}, Custom: "be careful"},
		{ID: "checks", Selected: []string{}},
	}}
	if !reflect.DeepEqual(answer, want) {
		t.Errorf("answer = %#v\nwant %#v", answer, want)
	}

	// A single-select draft that somehow carries both drops the selection, as
	// the official encoder does.
	answer, err = BuildAnswer(questions[:1], []DraftAnswer{{Selected: []string{"Fast"}, Custom: "typed"}})
	if err != nil {
		t.Fatalf("BuildAnswer: %v", err)
	}
	if len(answer.Answers[0].Selected) != 0 || answer.Answers[0].Custom != "typed" {
		t.Errorf("combined draft = %#v, want custom only", answer.Answers[0])
	}
}

// TestBuildAnswerIncomplete reports the first question that is neither answered
// nor skipped (QuestionComposer.tsx:374-380).
func TestBuildAnswerIncomplete(t *testing.T) {
	questions := recommendedQuestions()
	drafts := InitialDrafts(questions, nil, false)
	drafts[1] = DraftAnswer{}
	_, err := BuildAnswer(questions, drafts)
	var failure *AnswerError
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v, want *AnswerError", err)
	}
	if failure.Index != 1 || failure.QuestionID != "detail" || failure.Reason != ReasonIncomplete {
		t.Errorf("failure = %+v, want question 1 incomplete", failure)
	}
}

// TestBuildAnswerRejectsMismatchedDrafts covers the batch-level guard.
func TestBuildAnswerRejectsMismatchedDrafts(t *testing.T) {
	_, err := BuildAnswer(recommendedQuestions(), nil)
	var failure *AnswerError
	if !errors.As(err, &failure) || failure.Index != -1 {
		t.Fatalf("err = %v, want a batch-level *AnswerError", err)
	}
}

// TestValidateAnswer covers the option and encoding checks at the wire
// boundary.
func TestValidateAnswer(t *testing.T) {
	questions := []Question{
		{ID: "mode", Question: "Mode", Options: []Option{{Label: "Fast"}, {Label: "Slow"}}},
		{ID: "checks", Question: "Checks", MultiSelect: true, Options: []Option{{Label: "Lint"}, {Label: "Types"}}},
	}
	valid := Answer{Answers: []AnswerItem{
		{ID: "mode", Selected: []string{"Fast"}},
		{ID: "checks", Selected: []string{"Lint", "Types"}, Custom: "and build"},
	}}
	if err := ValidateAnswer(questions, valid); err != nil {
		t.Fatalf("valid batch rejected: %v", err)
	}
	cases := map[string]Answer{
		"unknown option": {Answers: []AnswerItem{
			{ID: "mode", Selected: []string{"Turbo"}},
			{ID: "checks", Selected: []string{}},
		}},
		"duplicate option": {Answers: []AnswerItem{
			{ID: "mode", Selected: []string{"Fast"}},
			{ID: "checks", Selected: []string{"Lint", "Lint"}},
		}},
		"single-select takes one": {Answers: []AnswerItem{
			{ID: "mode", Selected: []string{"Fast", "Slow"}},
			{ID: "checks", Selected: []string{}},
		}},
		"single-select combines custom": {Answers: []AnswerItem{
			{ID: "mode", Selected: []string{"Fast"}, Custom: "typed"},
			{ID: "checks", Selected: []string{}},
		}},
		"unknown question": {Answers: []AnswerItem{
			{ID: "other", Selected: []string{}},
			{ID: "checks", Selected: []string{}},
		}},
		"duplicate answer": {Answers: []AnswerItem{
			{ID: "mode", Selected: []string{"Fast"}},
			{ID: "mode", Selected: []string{"Fast"}},
		}},
		"blank custom": {Answers: []AnswerItem{
			{ID: "mode", Selected: []string{}, Custom: "   "},
			{ID: "checks", Selected: []string{}},
		}},
		"wrong count": {Answers: []AnswerItem{{ID: "mode", Selected: []string{"Fast"}}}},
	}
	for name, answer := range cases {
		t.Run(name, func(t *testing.T) {
			if err := ValidateAnswer(questions, answer); err == nil {
				t.Error("ValidateAnswer accepted an invalid batch")
			}
		})
	}
}

// TestDraftStorePersistsAndClears covers the store's replace, clear and prune
// operations (draft-store.client.spec.ts).
func TestDraftStorePersistsAndClears(t *testing.T) {
	store := NewDraftStore()
	first := DraftProgress{Index: 1, Drafts: []DraftAnswer{{Selected: []string{"Fast"}}}}
	store.Replace("question:one", first)
	if progress, ok := store.Progress("question:one"); !ok || progress.Index != 1 {
		t.Fatalf("progress = %+v, %v", progress, ok)
	}
	store.Clear("question:older")
	if len(store.Snapshot()) != 1 {
		t.Errorf("snapshot = %+v, want one draft", store.Snapshot())
	}
	store.Clear("question:one")
	if len(store.Snapshot()) != 0 {
		t.Errorf("snapshot after clear = %+v, want empty", store.Snapshot())
	}
}

// TestDraftStoreIsolatesRequests covers simultaneous request drafts and pruning
// of drafts no live card owns.
func TestDraftStoreIsolatesRequests(t *testing.T) {
	store := NewDraftStore()
	store.Replace("question:session-one:call-live", DraftProgress{Index: 0, Drafts: []DraftAnswer{{}}})
	store.Replace("question:session-one:call-closed", DraftProgress{Index: 0, Drafts: []DraftAnswer{{}}})
	store.Replace("question:7", DraftProgress{Index: 0, Drafts: []DraftAnswer{{}}})
	store.Prune([]string{"question:session-one:call-live"})
	snapshot := store.Snapshot()
	if len(snapshot) != 1 {
		t.Fatalf("snapshot = %+v, want one draft", snapshot)
	}
	if _, ok := snapshot["question:session-one:call-live"]; !ok {
		t.Errorf("pruned the live draft: %+v", snapshot)
	}
}

// TestDraftStoreCopiesValues checks that caller slices cannot mutate stored
// drafts.
func TestDraftStoreCopiesValues(t *testing.T) {
	store := NewDraftStore()
	selected := []string{"Fast"}
	store.Replace("question:one", DraftProgress{Index: 0, Drafts: []DraftAnswer{{Selected: selected}}})
	selected[0] = "Slow"
	progress, _ := store.Progress("question:one")
	if progress.Drafts[0].Selected[0] != "Fast" {
		t.Errorf("stored selection = %v, want a copy", progress.Drafts[0].Selected)
	}
}

// TestValidProgress covers the persisted-progress gate
// (QuestionComposer.tsx:63-76).
func TestValidProgress(t *testing.T) {
	valid := DraftProgress{Index: 1, Drafts: []DraftAnswer{{}, {Custom: "x"}}}
	if !ValidProgress(valid, 2) {
		t.Error("a matching progress was rejected")
	}
	cases := map[string]struct {
		progress DraftProgress
		count    int
	}{
		"index out of range": {DraftProgress{Index: 2, Drafts: []DraftAnswer{{}, {}}}, 2},
		"negative index":     {DraftProgress{Index: -1, Drafts: []DraftAnswer{{}, {}}}, 2},
		"wrong draft count":  {DraftProgress{Index: 0, Drafts: []DraftAnswer{{}}}, 2},
		"unknown wait":       {DraftProgress{Index: 0, Drafts: []DraftAnswer{{}, {}}, Wait: "later"}, 2},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			if ValidProgress(test.progress, test.count) {
				t.Error("an invalid progress passed")
			}
		})
	}
	if !ValidProgress(DraftProgress{Index: 0, Drafts: []DraftAnswer{{}}, Wait: WaitDispositionEditing}, 1) {
		t.Error("the editing wait disposition was rejected")
	}
}
