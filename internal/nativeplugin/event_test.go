package nativeplugin

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestClickDispatchesHandlerAndRerenders(t *testing.T) {
	runtime, view := newCounterTester(t)
	if !view.HasText("0") {
		t.Fatalf("initial count missing, texts = %q", view.Texts())
	}
	if view.HasText("项 1 / 0") {
		t.Fatalf("list rendered before any count: %q", view.Texts())
	}
	before := runtime.Revision()
	if err := view.Click("加一"); err != nil {
		t.Fatalf("click: %v", err)
	}
	if got := runtime.Revision(); got <= before {
		t.Fatalf("click did not change state (revision %d -> %d)", before, got)
	}
	if !view.HasText("1") {
		t.Fatalf("count did not update, texts = %q", view.Texts())
	}
	if !view.HasText("项 1 / 0") {
		t.Fatalf("list did not re-render from state, texts = %q", view.Texts())
	}
	if !view.HasText("奇数") {
		t.Fatalf("conditional did not switch branches, texts = %q", view.Texts())
	}
	if err := view.Click("加一"); err != nil {
		t.Fatalf("second click: %v", err)
	}
	if runtime.Revision() <= before+1 {
		t.Fatalf("second click did not change state (revision %d)", runtime.Revision())
	}
	if !view.HasText("2") || !view.HasText("项 2 / 1") || !view.HasText("偶数") {
		t.Fatalf("second click did not re-render, texts = %q", view.Texts())
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("unexpected problems: %+v", problems)
	}
}

// nonLogProblems filters the plugin's own ctx.log lines, which are expected.
func nonLogProblems(runtime *Runtime) []Problem {
	kept := make([]Problem, 0)
	for _, problem := range runtime.Problems() {
		if problem.Code != "plugin_log" {
			kept = append(kept, problem)
		}
	}
	return kept
}

func TestPointerEnterDispatchesDynamicStyle(t *testing.T) {
	runtime, view := newCounterTester(t)
	button, ok := view.Find("加一")
	if !ok {
		t.Fatal("button not found")
	}
	before := runtime.Revision()
	view.Move(button.X+button.W/2, button.Y+button.H/2)
	if runtime.Revision() == before {
		t.Fatal("onPointerEnter did not run its handler")
	}
	style, err := runtime.styleFor("r0", visualState{})
	if err != nil {
		t.Fatal(err)
	}
	if style.Background == nil || *style.Background != "#123456" {
		t.Fatalf("dynamic style not applied: %v", style.Background)
	}
}

func TestKeyDownAndFocusDispatch(t *testing.T) {
	runtime, view := newCounterTester(t)
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyEnter)
	logs := logLines(runtime)
	if !containsLine(logs, "key Enter") {
		t.Fatalf("onKeyDown did not run, logs = %v", logs)
	}
	if !containsLine(logs, "focus") {
		t.Fatalf("onFocus did not run after the button took focus, logs = %v", logs)
	}
}

func TestChangeDispatchesEditedValue(t *testing.T) {
	runtime, view := newCounterTester(t)
	input, ok := view.Find("备注")
	if !ok {
		t.Fatal("input not found")
	}
	view.ClickAt(input.X+input.W/2, input.Y+input.H/2)
	view.Type("abc")
	logs := logLines(runtime)
	if !containsLine(logs, "changed abc") {
		t.Fatalf("onChange did not report the edit, logs = %v, problems = %+v", logs, runtime.Problems())
	}
}

func logLines(runtime *Runtime) []string {
	lines := make([]string, 0)
	for _, problem := range runtime.Problems() {
		if problem.Code == "plugin_log" {
			lines = append(lines, problem.Message)
		}
	}
	return lines
}

func containsLine(lines []string, want string) bool {
	for _, line := range lines {
		if strings.Contains(line, want) {
			return true
		}
	}
	return false
}

func TestEventErrorsAreIsolated(t *testing.T) {
	ir, _ := loadCounter(t)
	source := []byte(`(function(){ globalThis.__np = {
		e1: function(ctx){ return 0; },
		e2: function(ctx){ return true; },
		l1: function(ctx){ return []; },
		e3: function(ctx){ return ""; },
		e4: function(ctx){ return ""; },
		h1: function(ctx){ throw new Error("handler exploded"); },
		h2: function(ctx){ ctx.setState(99, 1); },
		h4: function(ctx){},
		h5: function(ctx){},
		h6: function(ctx){},
		h7: function(ctx){}
	}; })();`)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 900, 600)
	if err := view.Click("加一"); err != nil {
		t.Fatal(err)
	}
	problems := runtime.Problems()
	if len(problems) == 0 {
		t.Fatal("throwing handler was not isolated into a problem")
	}
	if !strings.Contains(problems[0].Message, "handler exploded") {
		t.Fatalf("problem does not carry the JS error: %+v", problems[0])
	}
	// The frame still renders after the failure.
	if !view.HasText("计数器") {
		t.Fatalf("tree disappeared after a handler failure: %q", view.Texts())
	}
}

func TestNestedDispatchIsBounded(t *testing.T) {
	ir, _ := loadCounter(t)
	source := []byte(`(function(){ globalThis.__np = {
		e1: function(ctx){ return 0; }, e2: function(ctx){ return true; },
		l1: function(ctx){ return []; }, e3: function(ctx){ return ""; }, e4: function(ctx){ return ""; },
		h1: function(ctx, ev){ ctx.setStyle("r0", {background: "#ff0000"}); },
		h2: function(ctx){}, h4: function(ctx){}, h5: function(ctx){}, h6: function(ctx){}, h7: function(ctx){}
	}; })();`)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	frame := &renderFrame{rt: runtime, component: "comp0"}
	node := ir.Nodes["r5"]
	for i := 0; i < 20; i++ {
		runtime.dispatch(frame, "k", node, Event{Type: EventClick})
	}
	if len(runtime.Problems()) != 0 {
		t.Fatalf("non-recursive dispatch reported problems: %+v", runtime.Problems())
	}
}
