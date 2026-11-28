package workflowui

import (
	"strings"
	"testing"
)

// catalog returns the fixture the official candidate spec uses: three skills in
// host order, top-level source order 2.
func catalog() *Catalog {
	return NewCatalog([]Skill{
		{Name: "commit-helper", Description: "commit flow", ModelInvocable: true, UserInvocable: true},
		{Name: "code-review", Description: "review flow", ModelInvocable: true, UserInvocable: true},
		{Name: "deploy", Description: "deploy flow", ModelInvocable: true, UserInvocable: true},
		{Name: "dune-expert", Description: "fuzzy flow", ModelInvocable: true, UserInvocable: true},
	})
}

// names lists candidate names in order.
func names(candidates []Candidate) []string {
	rows := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		rows = append(rows, candidate.Name)
	}
	return rows
}

// TestCandidatesRankByTier covers ui-skill/src/client/index.ts:171-184 with the
// shared text-search rule: prefix, then substring, then a word-start subsequence,
// and descriptions never match.
func TestCandidatesRankByTier(t *testing.T) {
	copy := CopyZH()
	cases := []struct {
		query string
		want  []string
	}{
		{"", []string{"commit-helper", "code-review", "deploy", "dune-expert"}},
		{"co", []string{"commit-helper", "code-review"}},
		{"de", []string{"deploy", "code-review", "dune-expert"}},
		{"REV", []string{"code-review"}},
		{"zzz", nil},
		// Descriptions do not match: "flow" appears only in descriptions.
		{"flow", nil},
	}
	for _, test := range cases {
		got := names(catalog().Candidates(test.query, false, copy))
		if !equalStrings(got, test.want) {
			t.Errorf("Candidates(%q) = %v, want %v", test.query, got, test.want)
		}
	}
}

// equalStrings compares two name lists.
func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

// TestCandidatesSkipSubagentHistory covers
// ui-skill/src/client/index.ts:172: an addressed child gets no candidates.
func TestCandidatesSkipSubagentHistory(t *testing.T) {
	if got := catalog().Candidates("", true, CopyZH()); got != nil {
		t.Fatalf("addressed child candidates = %+v, want none", got)
	}
}

// TestCandidatesMarkUserOnlySkills covers index.ts:180-183 and the official
// "user-only marking" spec: only a model-invocable false skill wears the marker.
func TestCandidatesMarkUserOnlySkills(t *testing.T) {
	catalogue := NewCatalog([]Skill{
		{Name: "shared-skill", Description: "both surfaces", ModelInvocable: true, UserInvocable: true},
		{Name: "user-only-skill", Description: "user surface only", ModelInvocable: false, UserInvocable: true},
	})
	got := catalogue.Candidates("", false, CopyZH())
	want := []Candidate{
		{Name: "shared-skill", Description: "both surfaces"},
		{Name: "user-only-skill", Description: "仅用户 · user surface only"},
	}
	if len(got) != len(want) {
		t.Fatalf("candidates = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("candidate %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// TestSearchNormalizesWidthCaseAndDiacritics covers the folding rules
// (util/text-search/src/index.ts:61-102).
func TestSearchNormalizesWidthCaseAndDiacritics(t *testing.T) {
	skills := []Skill{
		{Name: "Łódź-guide", Description: "city"},
		{Name: "ＷＥＢ-helper", Description: "web"},
		{Name: "Compact", Description: "small"},
	}
	if got := namesOf(rankSkills(skills, "lodz")); !equalStrings(got, []string{"Łódź-guide"}) {
		t.Errorf("rankSkills(lodz) = %v", got)
	}
	if got := namesOf(rankSkills(skills, "web")); !equalStrings(got, []string{"ＷＥＢ-helper"}) {
		t.Errorf("rankSkills(web) = %v", got)
	}
	if got := namesOf(rankSkills(skills, "cpt")); !equalStrings(got, []string{"Compact"}) {
		t.Errorf("rankSkills(cpt) = %v, want the word-start subsequence", got)
	}
	if got := namesOf(rankSkills(skills, "CT")); !equalStrings(got, []string{"Compact"}) {
		t.Errorf("rankSkills(CT) = %v", got)
	}
	if got := namesOf(rankSkills([]Skill{{Name: "Refactor build"}}, "fab")); len(got) != 0 {
		t.Errorf("rankSkills(fab) = %v, want no mid-word subsequence", got)
	}
}

// namesOf lists skill names in order.
func namesOf(skills []Skill) []string {
	rows := make([]string, 0, len(skills))
	for _, skill := range skills {
		rows = append(rows, skill.Name)
	}
	return rows
}

// TestSearchRequiresEveryTerm covers the shared rule's all-terms requirement.
func TestSearchRequiresEveryTerm(t *testing.T) {
	skills := []Skill{{Name: "commit-helper"}, {Name: "code-review"}}
	if got := namesOf(rankSkills(skills, "co review")); !equalStrings(got, []string{"code-review"}) {
		t.Errorf("rankSkills(co review) = %v", got)
	}
	if got := namesOf(rankSkills(skills, "co nope")); len(got) != 0 {
		t.Errorf("rankSkills(co nope) = %v, want none", got)
	}
	if got := namesOf(rankSkills(skills, "   ")); !equalStrings(got, []string{"commit-helper", "code-review"}) {
		t.Errorf("rankSkills(blank) = %v, want host order", got)
	}
}

// TestLexiconFindAndPreview cover index.ts:191-222.
func TestLexiconFindAndPreview(t *testing.T) {
	skills := []Skill{
		{Name: "review", Description: "Review", Path: "/skills/review/SKILL.md"},
		{Name: "virtual", Description: "Virtual"},
	}
	catalogue := NewCatalog(skills)
	skills[0].Name = "mutated"
	if got := catalogue.Skills(); !equalStrings(namesOf(got), []string{"review", "virtual"}) {
		t.Errorf("Skills = %v, want the catalog's own copy", namesOf(got))
	}
	returned := catalogue.Skills()
	returned[0].Name = "mutated-again"
	if got := catalogue.Skills(); got[0].Name != "review" {
		t.Errorf("Skills() handed out its storage: %+v", got)
	}
	if got := catalogue.Lexicon(); !equalStrings(got, []string{"review", "virtual"}) {
		t.Errorf("Lexicon = %v", got)
	}
	if skill, ok := catalogue.Find("virtual"); !ok || skill.Description != "Virtual" {
		t.Errorf("Find(virtual) = %+v/%v", skill, ok)
	}
	if _, ok := catalogue.Find("missing"); ok {
		t.Error("Find(missing) found an entry")
	}
	if path, ok := catalogue.PreviewPath("/review"); !ok || path != "/skills/review/SKILL.md" {
		t.Errorf("PreviewPath(/review) = %q/%v", path, ok)
	}
	if path, ok := catalogue.PreviewPath("/virtual"); ok || path != "" {
		t.Errorf("PreviewPath(/virtual) = %q/%v, want no file preview", path, ok)
	}
	if _, ok := catalogue.PreviewPath("/missing"); ok {
		t.Error("PreviewPath(/missing) resolved an unknown name")
	}
	if got := PickText("review"); got != "/review " {
		t.Errorf("PickText = %q", got)
	}
	if got := ReferenceLabel("review"); got != "/review" {
		t.Errorf("ReferenceLabel = %q", got)
	}
	var nilCatalog *Catalog
	if got := nilCatalog.Candidates("", false, CopyZH()); got != nil {
		t.Errorf("nil catalog candidates = %+v", got)
	}
	if got := nilCatalog.Lexicon(); got != nil {
		t.Errorf("nil catalog lexicon = %+v", got)
	}
}

// TestScanReference covers ui-skill/src/client/user-text-rules.ts:17-36.
func TestScanReference(t *testing.T) {
	names := []string{"deploy", "review", "skill_2-x"}
	cases := []struct {
		text  string
		from  int
		names []string
		want  string
		found bool
	}{
		{"/deploy", 0, names, "deploy", true},
		{"please /review it", 0, names, "review", true},
		{"hi /deploy and /review", 11, names, "review", true},
		{"/skill_2-x", 0, names, "skill_2-x", true},
		{"\t/deploy", 0, names, "deploy", true},
		{"/deploy\u3000rest", 0, names, "deploy", true},
		{"上/deploy", 0, names, "", false},
		{"x/deploy", 0, names, "", false},
		{"/deploy.", 0, names, "", false},
		{"/deploy,", 0, names, "", false},
		{"a /deploy/b", 0, names, "", false},
		{"/unknown", 0, names, "", false},
		{"/deploy", 0, nil, "", false},
		{"no token here", 0, names, "", false},
		{"", 0, names, "", false},
	}
	for _, test := range cases {
		reference, found := ScanReference(test.text, test.from, test.names)
		if found != test.found || reference.Name != test.want {
			t.Errorf("ScanReference(%q, %d) = %+v/%v, want %q/%v",
				test.text, test.from, reference, found, test.want, test.found)
		}
		if found && (reference.Start < 0 || reference.End <= reference.Start) {
			t.Errorf("ScanReference(%q) offsets = %d..%d", test.text, reference.Start, reference.End)
		}
	}
}

// skillBlock is the durable call slice the official row spec builds.
func skillBlock() ToolBlock {
	return ToolBlock{
		Started: true,
		CallID:  "call-skill",
		ArgsRaw: `{"name":"dsh-manage-issues"}`,
		Content: []ToolContent{{Type: "text", Text: "Follow the issue workflow.\nKeep project fields in sync."}},
	}
}

// TestDeriveRowRunning covers SkillRow.tsx:58-74 for a call without a result: it
// stays compact and cannot expand.
func TestDeriveRowRunning(t *testing.T) {
	model := DeriveRow(ToolBlock{CallID: "call-skill", ArgsRaw: `{"name":"dsh-manage-issues"}`})
	if model.State != RowStateRunning || model.Name != "dsh-manage-issues" || model.Output != nil {
		t.Fatalf("model = %+v", model)
	}
	if model.ErrorSummary != nil {
		t.Fatalf("error summary = %v, want nil", model.ErrorSummary)
	}
	if text, ok := RowStateText(model.State, CopyZH()); !ok || text != "正在加载 skill" {
		t.Fatalf("RowStateText(running) = %q/%v", text, ok)
	}
}

// TestDeriveRowOK covers the exact durable body and the summary the row shows.
func TestDeriveRowOK(t *testing.T) {
	model := DeriveRow(skillBlock())
	if model.State != RowStateOK {
		t.Fatalf("state = %q, want ok", model.State)
	}
	if model.Output == nil || *model.Output != "Follow the issue workflow.\nKeep project fields in sync." {
		t.Fatalf("output = %v", model.Output)
	}
	if model.ErrorSummary != nil {
		t.Fatalf("error summary = %v", model.ErrorSummary)
	}
	if got := RowSummary(model, CopyZH()); got != "dsh-manage-issues" {
		t.Fatalf("summary = %q", got)
	}
	if _, ok := RowStateText(model.State, CopyZH()); ok {
		t.Fatal("a successful row announced a state")
	}
}

// TestDeriveRowError covers SkillRow.tsx:71: the summary is the first failure
// line while the disclosure keeps the whole body.
func TestDeriveRowError(t *testing.T) {
	block := skillBlock()
	block.IsError = true
	block.Error = &ToolError{Name: "SkillError", Code: "missing"}
	block.Content = []ToolContent{{Type: "text", Text: "SkillError: missing resource\nCheck SKILL.md."}}
	model := DeriveRow(block)
	if model.State != RowStateError {
		t.Fatalf("state = %q, want error", model.State)
	}
	if model.ErrorSummary == nil || *model.ErrorSummary != "SkillError: missing resource" {
		t.Fatalf("error summary = %v", model.ErrorSummary)
	}
	if model.Output == nil || *model.Output != "SkillError: missing resource\nCheck SKILL.md." {
		t.Fatalf("output = %v", model.Output)
	}
	if text, ok := RowStateText(model.State, CopyZH()); !ok || text != "skill 加载失败" {
		t.Fatalf("RowStateText(error) = %q/%v", text, ok)
	}
}

// TestDeriveRowStopped covers the interrupted result: the row keeps its explicit
// stopped copy instead of the error text.
func TestDeriveRowStopped(t *testing.T) {
	block := skillBlock()
	block.Error = &ToolError{Name: "InterruptedError", Code: "interrupted"}
	model := DeriveRow(block)
	if model.State != RowStateStopped || model.ErrorSummary != nil {
		t.Fatalf("model = %+v", model)
	}
	if got := RowSummary(model, CopyZH()); got != "skill 加载已中止" {
		t.Fatalf("summary = %q", got)
	}
}

// TestResultTextStructuredAndErrored covers SkillRow.tsx:46-56: structured parts
// pretty-print, and an error without content contributes its identity.
func TestResultTextStructuredAndErrored(t *testing.T) {
	structured := ToolBlock{Started: true, Content: []ToolContent{
		{Type: "reasoning", Text: "structured instruction note"},
	}}
	text := ResultText(structured)
	if text == nil || !strings.Contains(*text, `"type": "reasoning"`) {
		t.Fatalf("structured text = %v", text)
	}
	errored := ToolBlock{Started: true, IsError: true, Error: &ToolError{Name: "SkillError", Code: "missing"}}
	text = ResultText(errored)
	if text == nil || *text != "SkillError: missing" {
		t.Fatalf("errored text = %v", text)
	}
	empty := ToolBlock{Started: true}
	if text := ResultText(empty); text != nil {
		t.Fatalf("empty text = %v, want nil", text)
	}
	if text := ResultText(ToolBlock{ArgsRaw: "{}"}); text != nil {
		t.Fatalf("unstarted text = %v, want nil", text)
	}

	raw := ToolBlock{Started: true, Content: []ToolContent{
		{Type: "reasoning", Raw: []byte(`{"kind":"note","depth":2}`)},
	}}
	text = ResultText(raw)
	if text == nil || !strings.Contains(*text, "\"kind\": \"note\"") {
		t.Fatalf("raw text = %v", text)
	}
}

// TestSkillNameFallbacks covers SkillRow.tsx:29-42: the parsed name, its first
// line, then the durable arguments and the call id.
func TestSkillNameFallbacks(t *testing.T) {
	cases := []struct {
		argsRaw string
		callID  string
		want    string
	}{
		{`{"name":"dsh-manage-issues"}`, "call-skill", "dsh-manage-issues"},
		{"{\"name\":\"a\\nb\"}", "call-skill", "a"},
		{"{\"name\":\n", "call-skill", `{"name":`},
		{`"raw-name"`, "call-skill", `"raw-name"`},
		{`{"name":""}`, "call-skill", `{"name":""}`},
		{"", "call-skill", "call-skill"},
		{`{"other":1}`, "call-skill", `{"other":1}`},
	}
	for _, test := range cases {
		if got := SkillName(test.argsRaw, test.callID); got != test.want {
			t.Errorf("SkillName(%q) = %q, want %q", test.argsRaw, got, test.want)
		}
	}
	if got := FirstLine("one\ntwo"); got != "one" {
		t.Errorf("FirstLine = %q", got)
	}
}

// TestSkillCopyResolvesOfficialZh covers the skill namespace of
// ui-skill/src/client/locales.ts:7-16.
func TestSkillCopyResolvesOfficialZh(t *testing.T) {
	copy := CopyZH()
	for key, want := range map[string]string{
		"title":        copy.SkillTitle,
		"running":      copy.SkillRunning,
		"preparing":    copy.SkillPreparing,
		"failed":       copy.SkillFailed,
		"stopped":      copy.SkillStopped,
		"instructions": copy.SkillInstructions,
		"inspect":      copy.SkillInspect,
		"userOnly":     copy.SkillUserOnly,
	} {
		if want == "" {
			t.Errorf("zh skill copy %s is empty", key)
		}
	}
	wants := map[string]string{
		"title": "加载技能", "running": "正在加载 skill", "preparing": "准备加载技能",
		"failed": "skill 加载失败", "stopped": "skill 加载已中止", "instructions": "说明",
		"inspect": "查看", "userOnly": "仅用户",
	}
	actual := map[string]string{
		"title": copy.SkillTitle, "running": copy.SkillRunning, "preparing": copy.SkillPreparing,
		"failed": copy.SkillFailed, "stopped": copy.SkillStopped, "instructions": copy.SkillInstructions,
		"inspect": copy.SkillInspect, "userOnly": copy.SkillUserOnly,
	}
	for key, want := range wants {
		if actual[key] != want {
			t.Errorf("zh skill copy %s = %q, want %q", key, actual[key], want)
		}
	}
	if got := CopyEN().SkillTitle; got != "Skill" {
		t.Errorf("English skill title = %q", got)
	}
}
