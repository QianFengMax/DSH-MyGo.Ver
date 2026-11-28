package nativeplugin

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// refFixtureIR is the document the ref tests render: a field and three buttons
// that call into ref handles, a scroll container with three items, a measured
// box, and a conditional whose branch mounts two callback refs.
const refFixtureIR = `{
  "version": 0,
  "plugin": { "name": "@mygo-fixture/native-plugin-refs", "entry": "logic.js", "root": "r0" },
  "styles": {
    "s0": { "flexDirection": "column", "gap": 4, "padding": { "top": 8, "right": 8, "bottom": 8, "left": 8 } },
    "sScroll": { "flexDirection": "column", "height": 120, "overflow": "auto", "background": "#eeeeee" },
    "sItem": { "height": 60, "width": 200, "background": "#cccccc" },
    "sBox": { "width": 100, "height": 40, "background": "#dddddd" }
  },
  "components": { "comp0": { "render": "r0", "hooks": [{ "kind": "state", "slot": 0, "init": 0 }] } },
  "nodes": {
    "r0": { "kind": "element", "tag": "div", "style": "s0", "children": ["r1", "r2", "r3", "r4", "r5", "r6", "r7", "r8", "r9", "r30", "r10", "r20"] },
    "r1": { "kind": "element", "tag": "input", "ref": "queryInput", "props": { "placeholder": "query", "aria-label": "query" } },
    "r2": { "kind": "element", "tag": "button", "children": ["r2t"], "events": { "onClick": "h1" } },
    "r2t": { "kind": "text", "value": "focus" },
    "r3": { "kind": "element", "tag": "button", "children": ["r3t"], "events": { "onClick": "h2" } },
    "r3t": { "kind": "text", "value": "blur" },
    "r4": { "kind": "element", "tag": "button", "children": ["r4t"], "events": { "onClick": "h3" } },
    "r4t": { "kind": "text", "value": "scroll" },
    "r5": { "kind": "element", "tag": "button", "children": ["r5t"], "events": { "onClick": "h4" } },
    "r5t": { "kind": "text", "value": "toggle" },
    "r6": { "kind": "element", "tag": "button", "children": ["r6t"], "events": { "onClick": "h8" } },
    "r6t": { "kind": "text", "value": "probe" },
    "r7": { "kind": "element", "tag": "button", "children": ["r7t"], "events": { "onClick": "h12" } },
    "r7t": { "kind": "text", "value": "measure" },
    "r8": { "kind": "element", "tag": "button", "children": ["r8t"], "events": { "onClick": "h10" } },
    "r8t": { "kind": "text", "value": "current" },
    "r9": { "kind": "element", "tag": "button", "children": ["r9t"], "events": { "onClick": "h11" } },
    "r9t": { "kind": "text", "value": "canvas" },
    "r30": { "kind": "conditional", "expr": "e2", "children": ["r33", "r32"] },
    "r33": { "kind": "element", "tag": "div", "children": ["r31", "r34"] },
    "r31": { "kind": "element", "tag": "div", "refCallback": "h5", "children": ["r31t"] },
    "r31t": { "kind": "text", "value": "first mounted" },
    "r34": { "kind": "element", "tag": "div", "refCallback": "h6", "children": ["r34t"] },
    "r34t": { "kind": "text", "value": "second mounted" },
    "r32": { "kind": "text", "value": "" },
    "r10": { "kind": "element", "tag": "div", "style": "sScroll", "children": ["r11"] },
    "r11": { "kind": "element", "tag": "div", "children": ["r12", "r13", "r14"] },
    "r12": { "kind": "element", "tag": "div", "style": "sItem", "ref": "item1", "children": ["r12t"] },
    "r12t": { "kind": "text", "value": "item1" },
    "r13": { "kind": "element", "tag": "div", "style": "sItem", "ref": "item2", "children": ["r13t"] },
    "r13t": { "kind": "text", "value": "item2" },
    "r14": { "kind": "element", "tag": "div", "style": "sItem", "ref": "item3", "children": ["r14t"] },
    "r14t": { "kind": "text", "value": "item3" },
    "r20": { "kind": "element", "tag": "div", "style": "sBox", "ref": "box", "children": ["r20t"] },
    "r20t": { "kind": "text", "value": "box" }
  }
}`

// refFixtureLogic drives the fixture's handlers through ref handles.
const refFixtureLogic = `(function () {
  var root = (typeof globalThis !== 'undefined') ? globalThis : this;
  function refEvent(ctx, ev) {
    ev = ev || {};
    var mounted = ev.mounted === true;
    var hasHandle = !!(ev.ref && typeof ev.ref.id === 'string');
    var live = ctx.ref(ev.refId) ? 'yes' : 'no';
    ctx.log('ref ' + (mounted ? 'on' : 'off') + ' ' + ev.refId + ' handle=' + (hasHandle ? 'yes' : 'no') + ' ctx=' + live);
    if (!mounted) {
      try { ev.ref.focus(); ctx.log('stale no throw'); }
      catch (err) { ctx.log('stale throws ' + err.message); }
    }
  }
  root.__np = {
    e2: function (ctx) { return ctx.state(0) > 0; },
    l1: function (ctx) { return [1, 2]; },
    h1: function (ctx) {
      var ref = ctx.ref('queryInput');
      if (!ref) { ctx.log('focus no handle'); return; }
      ref.focus();
    },
    h2: function (ctx) {
      var ref = ctx.ref('queryInput');
      if (!ref) { ctx.log('blur no handle'); return; }
      ref.blur();
    },
    h3: function (ctx) {
      var ref = ctx.ref('item3');
      if (!ref) { ctx.log('scroll no handle'); return; }
      ref.scrollIntoView({ block: 'start' });
    },
    h4: function (ctx) { ctx.setState(0, ctx.state(0) > 0 ? 0 : 1); },
    h5: function (ctx, ev) { refEvent(ctx, ev); },
    h6: function (ctx, ev) { refEvent(ctx, ev); },
    h8: function (ctx) { ctx.log('probe ' + (ctx.ref('r31') ? 'live' : 'null')); },
    h10: function (ctx) {
      try { ctx.ref('queryInput').current = 1; ctx.log('current accepted'); }
      catch (err) { ctx.log('current throws ' + err.message); }
    },
    h11: function (ctx) {
      try { ctx.ref('queryInput').getContext('2d'); ctx.log('getContext accepted'); }
      catch (err) { ctx.log('getContext throws ' + err.message); }
    },
    h12: function (ctx) {
      var ref = ctx.ref('box');
      var rect = ref ? ref.rect() : null;
      if (!rect) { ctx.log('rect null'); return; }
      ctx.log('rect ' + rect.x + ',' + rect.y + ',' + rect.width + ',' + rect.height);
    }
  };
})();`

// newRefTester renders the ref fixture in a 400x600 window.
func newRefTester(t *testing.T) (*Runtime, *ui.Tester) {
	t.Helper()
	ir, err := ParseIR([]byte(refFixtureIR))
	if err != nil {
		t.Fatalf("parse ref fixture: %v", err)
	}
	runtime, err := New(ir, []byte(refFixtureLogic), Options{})
	if err != nil {
		t.Fatalf("new runtime: %v", err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	view := ui.NewTester(runtime.View, 400, 600)
	return runtime, view
}

// refLogs is the plugin's own log lines, in the order the runtime recorded them.
func refLogs(runtime *Runtime) []string {
	lines := make([]string, 0)
	for _, problem := range runtime.Problems() {
		if problem.Code == "plugin_log" {
			lines = append(lines, problem.Message)
		}
	}
	return lines
}

// lastRefLog is the newest log line that starts with prefix.
func lastRefLog(lines []string, prefix string) (string, bool) {
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(lines[i], prefix) {
			return lines[i], true
		}
	}
	return "", false
}

// TestRefFocusAndBlur checks that ctx.ref(id).focus() moves the keyboard focus
// to the control and .blur() takes it away again, as the ui package reports it.
func TestRefFocusAndBlur(t *testing.T) {
	runtime, view := newRefTester(t)
	if view.HasText("focus") == false {
		t.Fatalf("fixture did not render, texts = %q", view.Texts())
	}
	if view.Focused("query") {
		t.Fatal("the field started focused")
	}
	if err := view.Click("focus"); err != nil {
		t.Fatalf("click focus: %v", err)
	}
	view.Frame()
	if !view.Focused("query") {
		t.Fatalf("ref.focus() did not focus the field, problems = %+v", runtime.Problems())
	}
	if os.Getenv("NP_SHOTS") == "1" {
		writeScreenshot(t, view, "runtime-ref-handles.png")
	}
	if err := view.Click("blur"); err != nil {
		t.Fatalf("click blur: %v", err)
	}
	view.Frame()
	if view.Focused("query") {
		t.Fatalf("ref.blur() left the field focused, problems = %+v", runtime.Problems())
	}
	// Tab still leaves the ref'd field for the next control: the ref did not
	// take the field out of the Tab order.
	if err := view.Click("focus"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.Focused("query") {
		t.Fatal("second focus did not take")
	}
	view.Key(0, ui.KeyTab)
	view.Frame()
	if view.Focused("query") {
		t.Fatal("Tab did not leave the ref'd field")
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("unexpected problems: %+v", problems)
	}
}

// TestRefScrollIntoView checks that scrollIntoView({block:'start'}) scrolls the
// container so the control lines up with its start, read back through rect().
func TestRefScrollIntoView(t *testing.T) {
	runtime, view := newRefTester(t)
	before, ok := view.Find("item3")
	if !ok {
		t.Fatalf("item3 not laid out, texts = %q", view.Texts())
	}
	if err := view.Click("scroll"); err != nil {
		t.Fatalf("click scroll: %v", err)
	}
	view.Frame()
	after, ok := view.Find("item3")
	if !ok {
		t.Fatal("item3 disappeared")
	}
	if after.Y >= before.Y-8 {
		t.Fatalf("scrollIntoView did not scroll the container: item3 y %v -> %v (problems %+v)", before.Y, after.Y, runtime.Problems())
	}
	// The container is 120 tall and scrolls its 180 tall content by 60: the
	// third item's top lines up with the container's, so it moved by one item.
	if moved := before.Y - after.Y; moved < 40 {
		t.Fatalf("scrollIntoView moved item3 by %v, want about one item (60)", moved)
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("scrollIntoView reported problems: %+v", problems)
	}
}

// TestRefRectReportsLayout checks rect() against the ui package's own layout:
// the same box width and height, and an origin inside the window where the
// Tester laid the box out.
func TestRefRectReportsLayout(t *testing.T) {
	runtime, view := newRefTester(t)
	label, ok := view.Find("box")
	if !ok {
		t.Fatalf("box not laid out, texts = %q", view.Texts())
	}
	if err := view.Click("measure"); err != nil {
		t.Fatalf("click measure: %v", err)
	}
	view.Frame()
	line, ok := lastRefLog(refLogs(runtime), "rect ")
	if !ok || strings.HasPrefix(line, "rect null") {
		t.Fatalf("rect() reported nothing: %q, problems %+v", line, runtime.Problems())
	}
	parts := strings.Split(strings.TrimSpace(strings.TrimPrefix(line, "rect ")), ",")
	if len(parts) != 4 {
		t.Fatalf("rect log %q is not x,y,width,height", line)
	}
	value := make([]float64, 4)
	for i, part := range parts {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			t.Fatalf("rect log %q: %v", line, err)
		}
		value[i] = parsed
	}
	if value[2] != 100 || value[3] != 40 {
		t.Fatalf("rect = %vx%v, want the style's 100x40", value[2], value[3])
	}
	// The text inside the box sits at the box's content origin, so the two
	// rectangles share their top left within the text's ascent.
	if diff := value[0] - float64(label.X); diff > 6 || diff < -6 {
		t.Fatalf("rect x %v is not the laid out box x %v", value[0], label.X)
	}
	if diff := value[1] - float64(label.Y); diff > 8 || diff < -8 {
		t.Fatalf("rect y %v is not the laid out box y %v", value[1], label.Y)
	}
	if value[0] <= 0 || value[1] <= 0 {
		t.Fatalf("rect %v looks like the window origin, not the box's place in the tree", value)
	}
}

// TestRefCallbacksMountAndUnmountInOrder checks the callback ref contract: the
// handler runs once per mount and once per unmount, with the handle as ev.ref,
// the mounted controls in build order and the unmounted ones deepest first, and
// ctx.ref answering for the state the callback runs in.
func TestRefCallbacksMountAndUnmountInOrder(t *testing.T) {
	runtime, view := newRefTester(t)
	if lines := refLogs(runtime); len(lines) != 0 {
		t.Fatalf("the first frame ran ref callbacks: %v", lines)
	}
	if err := view.Click("toggle"); err != nil {
		t.Fatalf("click toggle: %v", err)
	}
	view.Frame()
	logs := refLogs(runtime)
	mounted, ok := lastRefLog(logs, "ref on")
	if !ok {
		t.Fatalf("no mount callback ran, logs = %v, problems = %+v", logs, runtime.Problems())
	}
	if !strings.Contains(mounted, "handle=yes ctx=yes") {
		t.Fatalf("mount callback did not receive the handle and ctx.ref: %q", mounted)
	}
	mounts := filterLogs(logs, "ref on")
	if len(mounts) != 2 {
		t.Fatalf("mount callbacks = %v, want one per ref", mounts)
	}
	if !strings.HasPrefix(mounts[0], "ref on r31 ") || !strings.HasPrefix(mounts[1], "ref on r34 ") {
		t.Fatalf("mount order = %v, want the build order r31 then r34", mounts)
	}

	// A resize rebuilds the tree without unmounting anything: no callback runs.
	view.SetSize(420, 600)
	view.Frame()
	if extra := filterLogs(refLogs(runtime), "ref on"); len(extra) != 2 {
		t.Fatalf("a resize remounted controls: %v", extra)
	}
	if extra := filterLogs(refLogs(runtime), "ref off"); len(extra) != 0 {
		t.Fatalf("a resize unmounted controls: %v", extra)
	}

	if err := view.Click("toggle"); err != nil {
		t.Fatalf("click toggle again: %v", err)
	}
	view.Frame()
	unmounts := filterLogs(refLogs(runtime), "ref off")
	if len(unmounts) != 2 {
		t.Fatalf("unmount callbacks = %v, want one per ref", unmounts)
	}
	if !strings.HasPrefix(unmounts[0], "ref off r34 ") || !strings.HasPrefix(unmounts[1], "ref off r31 ") {
		t.Fatalf("unmount order = %v, want deepest first: r34 then r31", unmounts)
	}
	for _, line := range unmounts {
		if !strings.Contains(line, "handle=yes ctx=no") {
			t.Fatalf("unmount callback = %q, want the handle as ev.ref and ctx.ref null", line)
		}
	}
	if stale := filterLogs(refLogs(runtime), "stale throws"); len(stale) != 2 {
		t.Fatalf("a stale handle did not refuse its calls: %v", stale)
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("unexpected problems: %+v", problems)
	}
}

// containsString reports whether the list holds value.
func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// filterLogs keeps the lines that start with prefix.
func filterLogs(lines []string, prefix string) []string {
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			kept = append(kept, line)
		}
	}
	return kept
}

// TestRefAfterUnmountIsNull checks that ctx.ref returns null once the control
// left the tree, and that the id is gone from the mounted table.
func TestRefAfterUnmountIsNull(t *testing.T) {
	runtime, view := newRefTester(t)
	if refs := runtime.Refs(); !containsString(refs, "queryInput") {
		t.Fatalf("mounted refs = %v, want queryInput", refs)
	}
	if err := view.Click("toggle"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if refs := runtime.Refs(); !containsString(refs, "r31") || !containsString(refs, "r34") {
		t.Fatalf("callback refs did not mount: %v", refs)
	}
	if err := view.Click("toggle"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if refs := runtime.Refs(); containsString(refs, "r31") || containsString(refs, "r34") {
		t.Fatalf("unmounted refs are still mounted: %v", refs)
	}
	if handle := runtime.Ref("r31"); handle != nil {
		t.Fatalf("ctx.ref answered for an unmounted ref: %v", handle.ID())
	}
	if err := view.Click("probe"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	line, ok := lastRefLog(refLogs(runtime), "probe ")
	if !ok || line != "probe null" {
		t.Fatalf("probe logged %q, want ctx.ref null after unmount", line)
	}
}

// TestRefDomMembersAreReported checks the documented limit: a handle is not a
// DOM node, so .current cannot be written, canvas/DOM calls throw, and an
// uncaught one reaches the plugin panel.
func TestRefDomMembersAreReported(t *testing.T) {
	runtime, view := newRefTester(t)
	if err := view.Click("current"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	line, ok := lastRefLog(refLogs(runtime), "current throws")
	if !ok || !strings.Contains(line, "no .current") {
		t.Fatalf("writing .current did not throw: %q", line)
	}
	if err := view.Click("canvas"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	line, ok = lastRefLog(refLogs(runtime), "getContext throws")
	if !ok || !strings.Contains(line, "not a DOM node") {
		t.Fatalf("getContext did not throw: %q", line)
	}
}

// TestRefAppendChildReachesProblems checks that a DOM call a plugin does not
// catch is isolated into the plugin panel instead of crashing the frame.
func TestRefAppendChildReachesProblems(t *testing.T) {
	ir, err := ParseIR([]byte(refFixtureIR))
	if err != nil {
		t.Fatal(err)
	}
	source := []byte(`(function () {
		var root = (typeof globalThis !== 'undefined') ? globalThis : this;
		root.__np = {
			e2: function (ctx) { return false; },
			l1: function (ctx) { return []; },
			h1: function (ctx) {},
			h2: function (ctx) {},
			h3: function (ctx) {},
			h4: function (ctx) {},
			h5: function (ctx) {},
			h6: function (ctx) {},
			h8: function (ctx) {},
			h10: function (ctx) {},
			h11: function (ctx) {},
			h12: function (ctx) { ctx.ref('queryInput').appendChild({}); }
		};
	})();`)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 400, 600)
	if err := view.Click("measure"); err != nil {
		t.Fatalf("click measure: %v", err)
	}
	view.Frame()
	problems := nonLogProblems(runtime)
	if len(problems) == 0 {
		t.Fatal("appendChild on a handle did not report a problem")
	}
	if !strings.Contains(problems[0].Message, "not a DOM node") {
		t.Fatalf("problem does not explain the DOM call: %+v", problems[0])
	}
}

// TestRefDuplicateInsideFrame checks that one handle id claimed by two controls
// in one frame is an error, and that the first control keeps the ref.
func TestRefDuplicateInsideFrame(t *testing.T) {
	document := `{
	  "version": 0,
	  "plugin": { "name": "@mygo-fixture/native-plugin-refs-dup", "entry": "logic.js", "root": "r0" },
	  "components": { "comp0": { "render": "r0" } },
	  "nodes": {
	    "r0": { "kind": "element", "tag": "div", "children": ["r1", "r2"] },
	    "r1": { "kind": "element", "tag": "div", "ref": "dup" },
	    "r2": { "kind": "element", "tag": "div", "ref": "dup" }
	  }
	}`
	ir, err := ParseIR([]byte(document))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	runtime, err := New(ir, []byte(`(function(){ globalThis.__np = {}; })();`), Options{})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	ui.NewTester(runtime.View, 200, 200).Frame()
	if refs := runtime.Refs(); len(refs) != 1 || refs[0] != "dup" {
		t.Fatalf("mounted refs = %v, want the first claim only", refs)
	}
	problems := runtime.Problems()
	if len(problems) == 0 || problems[0].Code != CodeDuplicateRef {
		t.Fatalf("duplicate ref id was not reported: %+v", problems)
	}
	if !strings.Contains(problems[0].Message, `"dup"`) {
		t.Fatalf("duplicate message does not name the id: %+v", problems[0])
	}
}

// TestRefRepeatedByListTemplateIsAnError checks the frame-level rule where it
// matters most: one IR node rendered once per item cannot name one handle.
func TestRefRepeatedByListTemplateIsAnError(t *testing.T) {
	document := `{
	  "version": 0,
	  "plugin": { "name": "@mygo-fixture/native-plugin-refs-list", "entry": "logic.js", "root": "r0" },
	  "components": { "comp0": { "render": "r0" } },
	  "nodes": {
	    "r0": { "kind": "element", "tag": "div", "children": ["r1"] },
	    "r1": { "kind": "list", "expr": "l1", "children": ["r2"] },
	    "r2": { "kind": "element", "tag": "div", "ref": "row", "children": ["r3"] },
	    "r3": { "kind": "text", "expr": "e1" }
	  }
	}`
	ir, err := ParseIR([]byte(document))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	source := []byte(`(function(){ globalThis.__np = {
		l1: function (ctx) { return [1, 2, 3]; },
		e1: function (ctx) { return String(ctx.item); }
	}; })();`)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 200, 200)
	view.Frame()
	if refs := runtime.Refs(); len(refs) != 1 {
		t.Fatalf("refs = %v, want the first item's handle", refs)
	}
	found := false
	for _, problem := range runtime.Problems() {
		if problem.Code == CodeDuplicateRef {
			found = true
		}
	}
	if !found {
		t.Fatalf("a list template's repeated ref id was accepted: %+v", runtime.Problems())
	}
	if !view.HasText("1") {
		t.Fatalf("the frame did not render after the duplicate: %q", view.Texts())
	}
}

// TestIRRefValidation covers the load-time rules: a ref must be a non-empty
// string, a refCallback must be a handler id, a node carries one or the other,
// and only an element node can name a handle.
func TestIRRefValidation(t *testing.T) {
	cases := []struct {
		name string
		node string
	}{
		{"empty ref", `{"kind":"element","tag":"div","ref":""}`},
		{"blank ref", `{"kind":"element","tag":"div","ref":"   "}`},
		{"numeric ref", `{"kind":"element","tag":"div","ref":42}`},
		{"ref and refCallback", `{"kind":"element","tag":"div","ref":"r1","refCallback":"h1"}`},
		{"refCallback not a handler", `{"kind":"element","tag":"div","refCallback":"e1"}`},
		{"refCallback without digits", `{"kind":"element","tag":"div","refCallback":"h"}`},
		{"ref on a text node", `{"kind":"text","value":"x","ref":"r1"}`},
		{"ref on a list node", `{"kind":"list","expr":"l1","children":["r0"],"ref":"r1"}`},
		{"refCallback on a fragment", `{"kind":"fragment","children":["r0"],"refCallback":"h1"}`},
	}
	for _, testCase := range cases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			document := `{
			  "version": 0,
			  "plugin": { "name": "@mygo-fixture/native-plugin-refs-ir", "entry": "logic.js", "root": "r0" },
			  "components": { "comp0": { "render": "r0" } },
			  "nodes": { "r0": ` + testCase.node + ` }
			}`
			_, err := ParseIR([]byte(document))
			if err == nil {
				t.Fatalf("%s was accepted", testCase.name)
			}
			var pluginErr *Error
			if !errors.As(err, &pluginErr) {
				t.Fatalf("%s: %T is not a plugin error", testCase.name, err)
			}
			if pluginErr.Code != CodeInvalidRef {
				t.Fatalf("%s: code = %s (%v)", testCase.name, pluginErr.Code, err)
			}
		})
	}
}

// TestIRRefCallbackAccepted checks the positive side of the same rules.
func TestIRRefCallbackAccepted(t *testing.T) {
	document := `{
	  "version": 0,
	  "plugin": { "name": "@mygo-fixture/native-plugin-refs-ir", "entry": "logic.js", "root": "r0" },
	  "components": { "comp0": { "render": "r0" } },
	  "nodes": {
	    "r0": { "kind": "element", "tag": "div", "children": ["r1"] },
	    "r1": { "kind": "element", "tag": "input", "ref": "field" },
	    "r2": { "kind": "element", "tag": "div", "refCallback": "h12" }
	  }
	}`
	ir, err := ParseIR([]byte(document))
	if err != nil {
		t.Fatalf("a valid ref document was rejected: %v", err)
	}
	if ir.Nodes["r1"].Ref != "field" || ir.Nodes["r2"].RefCallback != "h12" {
		t.Fatalf("ref fields did not decode: %+v %+v", ir.Nodes["r1"], ir.Nodes["r2"])
	}
}

// TestRefRectNullWithoutBox checks the documented difference from the DOM: a
// control that draws no box has no rectangle, so rect() answers null.
func TestRefRectNullWithoutBox(t *testing.T) {
	document := `{
	  "version": 0,
	  "plugin": { "name": "@mygo-fixture/native-plugin-refs-hidden", "entry": "logic.js", "root": "r0" },
	  "styles": { "hidden": { "display": "none" } },
	  "components": { "comp0": { "render": "r0" } },
	  "nodes": {
	    "r0": { "kind": "element", "tag": "div", "children": ["r1"] },
	    "r1": { "kind": "element", "tag": "div", "style": "hidden", "ref": "ghost" }
	  }
	}`
	ir, err := ParseIR([]byte(document))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	source := []byte(`(function(){ globalThis.__np = {
		e1: function (ctx) { return ctx.ref('ghost') ? 'live' : 'null'; }
	}; })();`)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	ui.NewTester(runtime.View, 200, 200).Frame()
	handle := runtime.Ref("ghost")
	if handle == nil {
		t.Fatalf("a display:none control unmounted its ref, refs = %v", runtime.Refs())
	}
	if _, ok := handle.Rect(); ok {
		t.Fatal("rect() reported a box for a display:none control")
	}
	if err := handle.Focus(); err == nil {
		t.Fatal("focus() succeeded on a display:none control")
	}
	// The plugin's own expression sees the same handle.
	value, err := runtime.logic.Call("e1", Call{Component: "comp0", Props: map[string]any{}})
	if err != nil {
		t.Fatalf("expression: %v", err)
	}
	if value != "live" {
		t.Fatalf("ctx.ref for a hidden control = %v, want the handle", value)
	}
}

// TestRefHandlesWithNodeEngine runs the same ref contract on the sidecar engine:
// ctx.ref proxies to the host, focus works, and a callback ref receives the
// handle and the mounted/unmounted transitions. Both engines hand the plugin the
// same object, so a plugin that runs on either behaves the same.
func TestRefHandlesWithNodeEngine(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed; the sidecar engine cannot run")
	}
	ir, err := ParseIR([]byte(refFixtureIR))
	if err != nil {
		t.Fatalf("parse ref fixture: %v", err)
	}
	runtime, err := New(ir, []byte(refFixtureLogic), Options{
		NewLogic: func() LogicHost {
			return NewNodeHost(NodeOptions{Timeout: 10 * time.Second})
		},
	})
	if err != nil {
		t.Fatalf("new runtime: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 400, 600)
	if err := view.Click("focus"); err != nil {
		t.Fatalf("click focus: %v", err)
	}
	view.Frame()
	if !view.Focused("query") {
		t.Fatalf("node engine: ref.focus() did not focus, problems = %+v", runtime.Problems())
	}
	if err := view.Click("toggle"); err != nil {
		t.Fatalf("click toggle: %v", err)
	}
	view.Frame()
	if mounts := filterLogs(refLogs(runtime), "ref on"); len(mounts) != 2 {
		t.Fatalf("node engine: mount callbacks = %v", mounts)
	}
	if err := view.Click("toggle"); err != nil {
		t.Fatalf("click toggle again: %v", err)
	}
	view.Frame()
	unmounts := filterLogs(refLogs(runtime), "ref off")
	if len(unmounts) != 2 {
		t.Fatalf("node engine: unmount callbacks = %v, problems = %+v", unmounts, runtime.Problems())
	}
	for _, line := range unmounts {
		if !strings.Contains(line, "handle=yes ctx=no") {
			t.Fatalf("node engine: unmount callback = %q", line)
		}
	}
	// The handle a callback ref receives refuses DOM members here too.
	if err := view.Click("canvas"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	line, ok := lastRefLog(refLogs(runtime), "getContext throws")
	if !ok || !strings.Contains(line, "not a DOM node") {
		t.Fatalf("node engine: getContext did not throw: %q", line)
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("node engine: unexpected problems: %+v", problems)
	}
}

// TestRefComponentNodeIsNotAHandle checks the field's other meaning: a
// component node's "ref" is the component's name, so it must never mount a
// handle with that name — a hidden primitive component included.
func TestRefComponentNodeIsNotAHandle(t *testing.T) {
	document := `{
	  "version": 0,
	  "plugin": { "name": "@mygo-fixture/native-plugin-refs-component", "entry": "logic.js", "root": "r0" },
	  "styles": { "hidden": { "display": "none" } },
	  "components": { "comp0": { "render": "r0" } },
	  "nodes": {
	    "r0": { "kind": "element", "tag": "div", "children": ["r1"] },
	    "r1": { "kind": "component", "ref": "Button", "style": "hidden" }
	  }
	}`
	ir, err := ParseIR([]byte(document))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	runtime, err := New(ir, []byte(`(function(){ globalThis.__np = {}; })();`), Options{})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	ui.NewTester(runtime.View, 200, 200).Frame()
	if refs := runtime.Refs(); len(refs) != 0 {
		t.Fatalf("a component node's ref mounted handles: %v", refs)
	}
}

// TestRefIRDocumentRoundTrip keeps the fixture itself honest: the document the
// tests render is the JSON a compiler could emit.
func TestRefIRDocumentRoundTrip(t *testing.T) {
	var decoded map[string]any
	if err := json.Unmarshal([]byte(refFixtureIR), &decoded); err != nil {
		t.Fatalf("fixture is not JSON: %v", err)
	}
	if _, ok := decoded["nodes"]; !ok {
		t.Fatal("fixture has no nodes")
	}
}
