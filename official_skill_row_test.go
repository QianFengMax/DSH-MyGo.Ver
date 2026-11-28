package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestSkillRowModelFollowsOfficialDerivation checks SkillRow.tsx:29-74: the
// name comes from the `name` argument, else the raw argument's first line,
// else the call id; an interrupted call is stopped, an isError call is an
// error whose summary is the result's first line.
func TestSkillRowModelFollowsOfficialDerivation(t *testing.T) {
	cases := []struct {
		name      string
		tool      *toolRecord
		wantName  string
		wantState string
		wantSumm  string
	}{
		{"name argument", &toolRecord{Name: "skill", Status: "done",
			Args: json.RawMessage(`{"name":"codex-film-method"}`), Detail: "loaded"}, "codex-film-method", skillRowOK, ""},
		{"truncated arguments", &toolRecord{Name: "skill", Status: "done",
			Args: json.RawMessage(`{"name":"`), Detail: "loaded"}, `{"name":"`, skillRowOK, ""},
		{"no arguments uses call id", &toolRecord{Name: "skill", Status: "preparing"}, "c1", skillRowRunning, ""},
		{"error summary", &toolRecord{Name: "skill", Status: "error", CallID: "c2",
			Args: json.RawMessage(`{"name":"x"}`), Detail: "boom\nmore"}, "x", skillRowError, "boom"},
		{"stopped", &toolRecord{Name: "skill", Status: "stopped", CallID: "c3",
			Args: json.RawMessage(`{"name":"y"}`), Detail: "partial"}, "y", skillRowStopped, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			callID := tc.tool.CallID
			if callID == "" {
				callID = "c1"
			}
			model := skillRowModelOf(tc.tool, callID)
			if model.Name != tc.wantName || model.State != tc.wantState {
				t.Fatalf("model = %+v; want name %q state %q", model, tc.wantName, tc.wantState)
			}
			if model.ErrorSummary != tc.wantSumm {
				t.Fatalf("error summary = %q; want %q", model.ErrorSummary, tc.wantSumm)
			}
		})
	}
}

// TestSkillRowStoppedSummaryIsOfficialCopy checks SkillRow.tsx:121: a stopped
// call shows the row.stopped copy instead of its result text.
func TestSkillRowStoppedSummaryIsOfficialCopy(t *testing.T) {
	var ctx *ui.Context
	view := ui.NewTester(func(c *ui.Context) { ctx = c; c.SetTheme(workbenchTheme) }, 300, 200)
	view.Frame()
	model := skillRowModelOf(&toolRecord{Name: "skill", Status: "stopped", CallID: "c1",
		Args: json.RawMessage(`{"name":"y"}`), Detail: "partial"}, "c1")
	if got := skillRowSummary(ctx, model); got != "skill 加载已中止" {
		t.Fatalf("stopped summary = %q; want the official copy", got)
	}
}

// TestSkillRowRendersSummaryAndInstructions draws a settled skill call and
// checks the official summary row, then the instructions card and its header
// after the row opens (SkillRow.tsx:139-172).
func TestSkillRowRendersSummaryAndInstructions(t *testing.T) {
	a := &desktop{}
	// The tool row lives inside a process group; verbose mode renders the group's
	// rows inline, as the official transcriptView=verbose does.
	a.settings.drafts = map[string]map[string]any{"ui-chat": {"transcriptView": "verbose"}}
	a.transcript.rows = []transcriptMessage{{
		ID: "tool:c1", Role: "tool", Kind: "tool",
		Tool: &toolRecord{CallID: "c1", Name: "skill", Status: "done",
			Args:   json.RawMessage(`{"name":"codex-film-method"}`),
			Detail: "第一步：写脚本\n第二步：配音"},
	}}
	view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.timelineView(c) }, 900, 700)
	view.Frame()
	for _, want := range []string{"加载技能", "codex-film-method"} {
		if !view.HasText(want) {
			t.Fatalf("skill row is missing %q: %v", want, view.Texts())
		}
	}
	if view.HasText("第二步：配音") {
		t.Fatalf("collapsed skill row already shows the instructions: %v", view.Texts())
	}
	if err := view.Click("codex-film-method"); err != nil {
		t.Fatalf("open the skill row: %v", err)
	}
	view.Frame()
	for _, want := range []string{"说明", "第一步：写脚本", "第二步：配音"} {
		if !view.HasText(want) {
			t.Fatalf("skill instructions are missing %q: %v", want, view.Texts())
		}
	}
}

// TestSkillRowShowsErrorFirstLine checks SkillRow.tsx:71-72, :150-155: an error
// row's summary is the first line of the result, in the error tone.
func TestSkillRowShowsErrorFirstLine(t *testing.T) {
	a := &desktop{}
	// The tool row lives inside a process group; verbose mode renders the group's
	// rows inline, as the official transcriptView=verbose does.
	a.settings.drafts = map[string]map[string]any{"ui-chat": {"transcriptView": "verbose"}}
	a.transcript.rows = []transcriptMessage{{
		ID: "tool:c1", Role: "tool", Kind: "tool",
		Tool: &toolRecord{CallID: "c1", Name: "skill", Status: "error",
			Args: json.RawMessage(`{"name":"broken-skill"}`), Detail: "ENOENT: no such file\nat load"},
	}}
	view := ui.NewTester(func(c *ui.Context) { c.SetTheme(workbenchTheme); a.timelineView(c) }, 900, 700)
	view.Frame()
	if !view.HasText("ENOENT: no such file") {
		t.Fatalf("error summary missing: %v", view.Texts())
	}
	for _, text := range view.Texts() {
		if strings.Contains(text, "at load") {
			t.Fatalf("collapsed error row shows more than its first line: %v", view.Texts())
		}
	}
}

// The leading artwork follows the pointer only when instructions can be opened.
func TestSkillRowDisclosureArtwork(t *testing.T) {
	for _, output := range []string{"第一步：核对界面", ""} {
		t.Run(map[bool]string{true: "expandable", false: "without output"}[output != ""], func(t *testing.T) {
			a := &desktop{}
			tool := &toolRecord{CallID: "hover", Name: "skill", Status: "done", Args: json.RawMessage("{\"name\":\"hover-check\"}"), Detail: output}
			view := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(workbenchTheme)
				ui.Column(c).Fill().Padding(20).Children(func() { a.skillRowView(c, transcriptMessage{ID: "hover"}, tool) })
			}, 400, 200)
			check := func(name string, hovered bool) {
				t.Helper()
				ref := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(workbenchTheme)
					ui.Column(c).Fill().Padding(20).Children(func() {
						ui.Row(c).Height(24).AlignItems(ui.Center).Children(func() {
							ui.Row(c).Size(16, 16).Center().Children(func() { glyph(c, name, 14).TextColor(disclosureColor(c, hovered)) })
						})
					})
				}, 400, 200)
				got, want := view.Image(), ref.Image()
				for y := 20; y < 44; y++ {
					for x := 20; x < 36; x++ {
						if got.RGBAAt(x, y) != want.RGBAAt(x, y) {
							t.Fatalf("leading artwork should be %s (hovered=%v), differs at %d,%d", name, hovered, x, y)
						}
					}
				}
			}
			check("skill-outline-regular", false)
			view.Move(100, 32)
			if output == "" {
				check("skill-outline-regular", true)
				view.ClickAt(100, 32)
				if view.HasText("说明") {
					t.Fatal("empty output must not open instructions")
				}
				return
			}
			check("chevron-down-outline-regular", true)
			view.ClickAt(100, 32)
			if !view.HasText(output) {
				t.Fatal("click did not open the instructions")
			}
			view.Move(380, 180)
			check("chevron-down-outline-regular", false)
			view.ClickAt(100, 32)
			view.Move(380, 180)
			check("skill-outline-regular", false)
			if view.HasText(output) {
				t.Fatal("second click did not close the instructions")
			}
		})
	}
}
