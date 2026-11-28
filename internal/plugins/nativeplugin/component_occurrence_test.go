package nativeplugin

import (
	"strconv"
	"strings"
	"testing"

	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
)

// These tests are about occurrence ownership, not layout coverage: one
// definition mounted twice must own separate hooks, refs, effects and cleanup.

const occurrenceStateDocument = `{
  "version": 0,
  "plugin": {"name": "occurrence-state", "entry": "logic.js", "root": "root"},
  "styles": {
    "row": {"display": "flex", "flexDirection": "column", "padding": {"top": 2, "bottom": 2}},
    "ref": {"width": 40, "height": 5, "background": "#333333"},
    "spacer": {"height": 30}
  },
  "components": {
    "owner": {"render": "content", "hooks": [{"kind": "state", "slot": 0, "init": 0}]}
  },
  "nodes": {
    "root": {"kind": "fragment", "children": ["one", "spacer", "two"]},
    "one": {"kind": "component", "ref": "owner", "props": {"label": "first"}},
    "two": {"kind": "component", "ref": "owner", "props": {"label": "second"}},
    "spacer": {"kind": "element", "tag": "div", "style": "spacer"},
    "content": {"kind": "fragment", "children": ["box", "label", "where", "count", "button"]},
    "box": {"kind": "element", "tag": "div", "style": "ref", "ref": "r1"},
    "label": {"kind": "text", "expr": "e0"},
    "where": {"kind": "text", "expr": "e2"},
    "count": {"kind": "text", "expr": "e1"},
    "button": {"kind": "element", "tag": "button", "events": {"onClick": "h0"}, "children": ["bump"]},
    "bump": {"kind": "text", "value": "bump"}
  }
}`

const occurrenceStateLogic = `globalThis.__np = {
  e0: function (ctx) { return ctx.props.label; },
  e1: function (ctx) { return ctx.props.label + ":" + ctx.state(0); },
  e2: function (ctx) {
    var handle = ctx.ref("r1");
    var rect = handle && handle.rect();
    return ctx.props.label + "@" + (rect ? Math.round(rect.y) : -1);
  },
  h0: function (ctx) { ctx.setState(0, ctx.state(0) + 1); }
};`

func occurrenceY(t *testing.T, view *ui.Tester, label string) int {
	t.Helper()
	prefix := label + "@"
	for _, text := range view.Texts() {
		if !strings.HasPrefix(text, prefix) {
			continue
		}
		value, err := strconv.Atoi(strings.TrimPrefix(text, prefix))
		if err != nil {
			t.Fatalf("row text %q: %v", text, err)
		}
		return value
	}
	t.Fatalf("no %q row text in %q", prefix, view.Texts())
	return 0
}

func TestNativeComponentOccurrencesOwnStateAndRefs(t *testing.T) {
	runtime, err := LoadDocument([]byte(occurrenceStateDocument), []byte(occurrenceStateLogic), Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	view := ui.NewTester(runtime.View, 400, 200)
	// A ref mounts at the end of the first frame; the expression reads the
	// committed table from the next one.
	view.Frame()
	view.Frame()
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("occurrence render: %s", problems)
	}
	first, second := occurrenceY(t, view, "first"), occurrenceY(t, view, "second")
	if first < 0 || second <= first {
		t.Fatalf("each occurrence must see its own ref box: first=%d second=%d texts=%q", first, second, view.Texts())
	}
	if err := view.Click("bump"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("bump"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("first:2") || !view.HasText("second:0") {
		t.Fatalf("state aliased across occurrences: %q", view.Texts())
	}
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("occurrence state: %s", problems)
	}
}

// TestNativeActualWarningOccurrencesOpenIndependently mounts the unchanged
// compiled Warning component twice in one window and drives them through the
// native controls: state, refs and the portal must belong to one occurrence.
func TestNativeActualWarningOccurrencesOpenIndependently(t *testing.T) {
	runtime := actualWarningRuntime(t)
	first := actualWarningProps()
	first["warning"].(map[string]any)["label"] = "Open A"
	first["warning"].(map[string]any)["title"] = "Alpha access"
	second := actualWarningProps()
	second["warning"].(map[string]any)["label"] = "Open B"
	second["warning"].(map[string]any)["title"] = "Beta access"
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			runtime.renderComponentAt(c, "comp1", first, "occurrence-a")
			runtime.renderComponentAt(c, "comp1", second, "occurrence-b")
		})
	}, 400, 600)
	view.SetDark(true)
	view.Frame()
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("two Warning occurrences render: %s", problems)
	}
	if _, found := view.Find("Alpha access"); found {
		t.Fatal("A opened before input")
	}
	if _, found := view.Find("Beta access"); found {
		t.Fatal("B opened before input")
	}
	if err := view.Click("Open A"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if _, found := view.Find("Alpha access"); !found {
		t.Fatalf("clicking A did not open A: %q", view.Texts())
	}
	if _, found := view.Find("Beta access"); found {
		t.Fatalf("clicking A also opened B: %q", view.Texts())
	}
	if err := view.Click("Open B"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if _, found := view.Find("Beta access"); !found {
		t.Fatalf("clicking B did not open B: %q", view.Texts())
	}
	if _, found := view.Find("Alpha access"); !found {
		t.Fatalf("opening B closed A's independent occurrence: %q", view.Texts())
	}
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("two Warning occurrences: %s", problems)
	}
}

const occurrenceKeyedDocument = `{
  "version": 0,
  "plugin": {"name": "occurrence-keyed", "entry": "logic.js", "root": "unused"},
  "styles": {"row": {"display": "flex", "flexDirection": "column"}},
  "components": {
    "app": {"render": "appBody", "hooks": [{"kind": "state", "slot": 0, "init": [{"id": "a", "label": "A"}, {"id": "b", "label": "B"}]}]},
    "owner": {"render": "content", "hooks": [{"kind": "state", "slot": 0, "init": 0}]}
  },
  "nodes": {
    "unused": {"kind": "text", "value": "unused"},
    "appBody": {"kind": "fragment", "children": ["reorder", "insert", "list"]},
    "reorder": {"kind": "element", "tag": "button", "events": {"onClick": "h1"}, "children": ["reorderLabel"]},
    "reorderLabel": {"kind": "text", "value": "reorder"},
    "insert": {"kind": "element", "tag": "button", "events": {"onClick": "h2"}, "children": ["insertLabel"]},
    "insertLabel": {"kind": "text", "value": "insert"},
    "list": {"kind": "list", "expr": "l0", "children": ["row"]},
    "row": {"kind": "component", "ref": "owner", "props": {"item": {"expr": "e3"}}, "keyExpr": "e4"},
    "content": {"kind": "element", "tag": "div", "style": "row", "children": ["rowText", "rowButton"]},
    "rowText": {"kind": "text", "expr": "e1"},
    "rowButton": {"kind": "element", "tag": "button", "props": {"aria-label": {"expr": "e2"}}, "events": {"onClick": "h0"}, "children": ["rowButtonLabel"]},
    "rowButtonLabel": {"kind": "text", "expr": "e2"}
  }
}`

const occurrenceKeyedLogic = `globalThis.__np = {
  l0: function (ctx) { return ctx.state(0); },
  e1: function (ctx) { return ctx.props.item.label + ":" + ctx.state(0); },
  e2: function (ctx) { return "bump " + ctx.props.item.label; },
  e3: function (ctx) { return ctx.item; },
  e4: function (ctx) { return ctx.item.id; },
  h0: function (ctx) { ctx.setState(0, ctx.state(0) + 1); },
  h1: function (ctx) { var s = ctx.state(0); ctx.setState(0, [s[1], s[0]]); },
  h2: function (ctx) { var s = ctx.state(0); ctx.setState(0, s.concat([{id: "c", label: "C"}])); }
};`

func TestNativeKeyedListRowStateFollowsExplicitKey(t *testing.T) {
	runtime, err := LoadDocument([]byte(occurrenceKeyedDocument), []byte(occurrenceKeyedLogic), Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	view := ui.NewTester(func(c *ui.Context) { runtime.RenderComponent(c, "app", nil) }, 400, 300)
	view.Frame()
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("keyed list render: %s", problems)
	}
	if err := view.Click("bump A"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("bump A"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("A:2") || !view.HasText("B:0") {
		t.Fatalf("row state before reorder: %q", view.Texts())
	}
	if err := view.Click("reorder"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("A:2") || !view.HasText("B:0") {
		t.Fatalf("reorder lost keyed row state: %q", view.Texts())
	}
	if err := view.Click("insert"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("A:2") || !view.HasText("C:0") {
		t.Fatalf("insert lost keyed row state: %q", view.Texts())
	}
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("keyed list state: %s", problems)
	}
}

const occurrenceRootDocument = `{
  "version": 0,
  "plugin": {"name": "occurrence-roots", "entry": "logic.js", "root": "unused"},
  "styles": {
    "box": {"width": 60, "height": 6, "background": "#444444"}
  },
  "components": {
    "compA": {"render": "aBody", "hooks": [
      {"kind": "state", "slot": 0, "init": 0},
      {"kind": "ref", "slot": 1, "init": {}},
      {"kind": "effect", "slot": 2, "run": "h0"}
    ]},
    "compB": {"render": "bBody", "hooks": [
      {"kind": "state", "slot": 0, "init": 0},
      {"kind": "ref", "slot": 1, "init": {}},
      {"kind": "effect", "slot": 2, "run": "h3"}
    ]}
  },
  "nodes": {
    "unused": {"kind": "text", "value": "unused"},
    "aBody": {"kind": "fragment", "children": ["aBox", "aText", "aButton"]},
    "aBox": {"kind": "element", "tag": "div", "style": "box", "refCallback": "h2"},
    "aText": {"kind": "text", "expr": "e0"},
    "aButton": {"kind": "element", "tag": "button", "events": {"onClick": "h1"}, "children": ["aLabel"]},
    "aLabel": {"kind": "text", "value": "bump A"},
    "bBody": {"kind": "fragment", "children": ["bBox", "bText", "bButton"]},
    "bBox": {"kind": "element", "tag": "div", "style": "box", "refCallback": "h5"},
    "bText": {"kind": "text", "expr": "e1"},
    "bButton": {"kind": "element", "tag": "button", "events": {"onClick": "h4"}, "children": ["bLabel"]},
    "bLabel": {"kind": "text", "value": "bump B"}
  }
}`

const occurrenceRootLogic = `globalThis.__np = {
  e0: function (ctx) { return "A:" + ctx.state(0); },
  e1: function (ctx) { return "B:" + ctx.state(0); },
  h0: function (ctx) {
    globalThis.mountA = (globalThis.mountA || 0) + 1;
    var listener = function () {};
    globalThis.keyA = listener;
    document.addEventListener("keydown", listener);
    globalThis.timerA = setTimeout(function () {
      globalThis.lateA = (globalThis.lateA || 0) + 1;
      ctx.setState(0, 99);
    }, 10000);
    ctx.onCleanup(function () {
      globalThis.cleanupA = (globalThis.cleanupA || 0) + 1;
      document.removeEventListener("keydown", listener);
    });
  },
  h1: function (ctx) { ctx.setState(0, ctx.state(0) + 1); },
  h2: function (ctx, ev) {
    globalThis.refA = ev.mounted !== false;
    ctx.setState(1, {current: ev.mounted === false ? null : ev.ref});
  },
  h3: function (ctx) {
    globalThis.mountB = (globalThis.mountB || 0) + 1;
    var listener = function () {};
    globalThis.keyB = listener;
    document.addEventListener("keydown", listener);
    globalThis.timerB = setTimeout(function () {
      globalThis.lateB = (globalThis.lateB || 0) + 1;
      ctx.setState(0, 77);
    }, 10000);
    ctx.onCleanup(function () {
      globalThis.cleanupB = (globalThis.cleanupB || 0) + 1;
      document.removeEventListener("keydown", listener);
    });
  },
  h4: function (ctx) { ctx.setState(0, ctx.state(0) + 1); },
  h5: function (ctx, ev) {
    globalThis.refB = ev.mounted !== false;
    ctx.setState(1, {current: ev.mounted === false ? null : ev.ref});
  }
};`

func nativeGlobalInt(t *testing.T, runtime *Runtime, name string) int {
	t.Helper()
	host, ok := runtime.logic.(*gojaHost)
	if !ok {
		t.Fatal("native globals need the goja engine")
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	value := host.vm.Get(name)
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return -1
	}
	return int(value.ToInteger())
}

func nativeOwnerCounts(t *testing.T, runtime *Runtime) (listeners, timers map[string]int) {
	t.Helper()
	host, ok := runtime.logic.(*gojaHost)
	if !ok {
		t.Fatal("native listeners need the goja engine")
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	listeners, timers = make(map[string]int), make(map[string]int)
	if host.nativeDOM == nil {
		return listeners, timers
	}
	for _, listener := range host.nativeDOM.listeners {
		listeners[listener.owner]++
	}
	for _, timer := range host.nativeDOM.timerEntries {
		timers[timer.owner]++
	}
	return listeners, timers
}

func TestNativeRootUnmountCleansOnlyItsOccurrenceAndRemountIsFresh(t *testing.T) {
	runtime, err := LoadDocument([]byte(occurrenceRootDocument), []byte(occurrenceRootLogic), Options{})
	if err != nil {
		t.Fatal(err)
	}
	showA := true
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			if showA {
				runtime.RenderComponent(c, "compA", nil)
			}
			runtime.RenderComponent(c, "compB", nil)
		})
	}, 400, 240)
	view.Frame()
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("root occurrences render: %s", problems)
	}
	listeners, timers := nativeOwnerCounts(t, runtime)
	if listeners["compA"] != 1 || listeners["compB"] != 1 || timers["compA"] != 1 || timers["compB"] != 1 {
		t.Fatalf("mount listeners=%v timers=%v", listeners, timers)
	}
	if nativeGlobalInt(t, runtime, "mountA") != 1 || nativeGlobalInt(t, runtime, "refA") != 1 {
		t.Fatalf("A did not mount once: mount=%d ref=%d", nativeGlobalInt(t, runtime, "mountA"), nativeGlobalInt(t, runtime, "refA"))
	}
	if err := view.Click("bump A"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if err := view.Click("bump B"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("A:1") || !view.HasText("B:1") {
		t.Fatalf("two root instances share state: %q", view.Texts())
	}

	showA = false
	view.Frame()
	listeners, timers = nativeOwnerCounts(t, runtime)
	if listeners["compA"] != 0 || timers["compA"] != 0 {
		t.Fatalf("unmounted A left listeners=%v timers=%v", listeners, timers)
	}
	if nativeGlobalInt(t, runtime, "cleanupA") != 1 {
		t.Fatalf("A effect cleanup ran %d times", nativeGlobalInt(t, runtime, "cleanupA"))
	}
	if nativeGlobalInt(t, runtime, "refA") != 0 {
		t.Fatalf("A ref callback did not see null: %d", nativeGlobalInt(t, runtime, "refA"))
	}
	if listeners["compB"] != 1 || timers["compB"] != 1 || !view.HasText("B:1") {
		t.Fatalf("hiding A disturbed B: listeners=%v timers=%v texts=%q", listeners, timers, view.Texts())
	}
	if err := view.Click("bump B"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("B:2") {
		t.Fatalf("B stopped working after A unmounted: %q", view.Texts())
	}
	view.Advance(1000)
	if nativeGlobalInt(t, runtime, "lateA") != -1 {
		t.Fatalf("A's timer survived unmount: %d", nativeGlobalInt(t, runtime, "lateA"))
	}

	showA = true
	view.Frame()
	if !view.HasText("A:0") {
		t.Fatalf("remounted A kept state: %q", view.Texts())
	}
	listeners, timers = nativeOwnerCounts(t, runtime)
	if listeners["compA"] != 1 || timers["compA"] != 1 {
		t.Fatalf("remounted A duplicated listeners=%v timers=%v", listeners, timers)
	}
	if nativeGlobalInt(t, runtime, "mountA") != 2 || nativeGlobalInt(t, runtime, "cleanupA") != 1 {
		t.Fatalf("remount mountA=%d cleanupA=%d", nativeGlobalInt(t, runtime, "mountA"), nativeGlobalInt(t, runtime, "cleanupA"))
	}
	if nativeGlobalInt(t, runtime, "refA") != 1 || !view.HasText("B:2") {
		t.Fatalf("remount refA=%d texts=%q", nativeGlobalInt(t, runtime, "refA"), view.Texts())
	}
	if err := view.Click("bump A"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !view.HasText("A:1") || !view.HasText("B:2") {
		t.Fatalf("remounted A and B interfere: %q", view.Texts())
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if refs := runtime.Refs(); len(refs) != 0 {
		t.Fatalf("Close left %d mounted refs: %v", len(refs), refs)
	}
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("root occurrence lifecycle: %s", problems)
	}
}

const occurrenceWindowDocument = `{
  "version": 0,
  "plugin": {"name": "occurrence-windows", "entry": "logic.js", "root": "unused"},
  "styles": {"box": {"width": 40, "height": 6, "background": "#555555"}},
  "components": {
    "seat": {"render": "seatBody", "hooks": [
      {"kind": "state", "slot": 0, "init": 0},
      {"kind": "ref", "slot": 1, "init": {}},
      {"kind": "effect", "slot": 2, "run": "h0"}
    ]}
  },
  "nodes": {
    "unused": {"kind": "text", "value": "unused"},
    "seatBody": {"kind": "fragment", "children": ["seatBox", "seatText", "seatButton"]},
    "seatBox": {"kind": "element", "tag": "div", "style": "box", "ref": "r1"},
    "seatText": {"kind": "text", "expr": "e0"},
    "seatButton": {"kind": "element", "tag": "button", "props": {"aria-label": {"expr": "e1"}}, "events": {"onClick": "h1"}, "children": ["seatButtonLabel"]},
    "seatButtonLabel": {"kind": "text", "expr": "e1"}
  }
}`

const occurrenceWindowLogic = `globalThis.__np = {
  e0: function (ctx) { return ctx.props.label + ":" + ctx.state(0); },
  e1: function (ctx) { return "bump " + ctx.props.label; },
  h0: function (ctx) {
    var label = ctx.props.label;
    var listener = function () {};
    globalThis["key" + label] = listener;
    document.addEventListener("keydown", listener);
    globalThis["timer" + label] = setTimeout(function () {
      globalThis["late" + label] = (globalThis["late" + label] || 0) + 1;
      ctx.setState(0, 99);
    }, 10000);
    ctx.onCleanup(function () {
      globalThis["cleanup" + label] = (globalThis["cleanup" + label] || 0) + 1;
      document.removeEventListener("keydown", listener);
    });
  },
  h1: function (ctx) { ctx.setState(0, ctx.state(0) + 1); }
};`

func occurrenceInstances(t *testing.T, runtime *Runtime, definition string) []string {
	t.Helper()
	runtime.mu.Lock()
	defer runtime.mu.Unlock()
	instances := make([]string, 0)
	for instance, def := range runtime.instanceDef {
		if def == definition {
			instances = append(instances, instance)
		}
	}
	return instances
}

func nativeOwnerTotal(counts map[string]int) int {
	total := 0
	for _, count := range counts {
		total += count
	}
	return total
}

// TestNativeTwoWindowsSameSlotSiteStayIndependent pins the window half of an
// occurrence identity: the same renderComponentAt prefix in two windows is two
// instances, and unmounting one leaves the other's state, refs, effects,
// listeners and timers untouched.
func TestNativeTwoWindowsSameSlotSiteStayIndependent(t *testing.T) {
	runtime, err := LoadDocument([]byte(occurrenceWindowDocument), []byte(occurrenceWindowLogic), Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	showA := true
	renderA := func(c *ui.Context) {
		if showA {
			runtime.renderComponentAt(c, "seat", map[string]any{"label": "A"}, "shared-slot-site")
		}
	}
	viewA := ui.NewTester(renderA, 400, 200)
	viewB := ui.NewTester(func(c *ui.Context) {
		runtime.renderComponentAt(c, "seat", map[string]any{"label": "B"}, "shared-slot-site")
	}, 400, 200)
	viewA.Frame()
	viewB.Frame()
	if problems := runtime.ProblemsText(); problems != "" {
		t.Fatalf("two window seats render: %s", problems)
	}
	if !viewA.HasText("A:0") || !viewB.HasText("B:0") {
		t.Fatalf("window seats did not mount independently: A=%q B=%q", viewA.Texts(), viewB.Texts())
	}
	listeners, timers := nativeOwnerCounts(t, runtime)
	if nativeOwnerTotal(listeners) != 2 || nativeOwnerTotal(timers) != 2 {
		t.Fatalf("window seat owners listeners=%v timers=%v", listeners, timers)
	}
	instances := occurrenceInstances(t, runtime, "seat")
	if len(instances) != 2 {
		t.Fatalf("two windows share one instance: %v", instances)
	}
	for _, instance := range instances {
		if runtime.refFor(instance, "r1") == nil {
			t.Fatalf("instance %q has no scoped ref", instance)
		}
	}

	if err := viewA.Click("bump A"); err != nil {
		t.Fatal(err)
	}
	viewA.Frame()
	if !viewA.HasText("A:1") || !viewB.HasText("B:0") {
		t.Fatalf("windows share hook state: A=%q B=%q", viewA.Texts(), viewB.Texts())
	}
	// Only A has been bumped, so its state (1) names window A's instance.
	var instanceA, instanceB string
	for _, instance := range instances {
		value, _ := runtime.State(instance, 0)
		if textOf(value) == "1" {
			instanceA = instance
		} else {
			instanceB = instance
		}
	}
	if instanceA == "" || instanceB == "" {
		t.Fatalf("could not identify the two window instances: %v", instances)
	}
	if err := viewB.Click("bump B"); err != nil {
		t.Fatal(err)
	}
	viewB.Frame()

	showA = false
	viewA.Frame()
	listeners, timers = nativeOwnerCounts(t, runtime)
	if listeners[instanceA] != 0 || timers[instanceA] != 0 {
		t.Fatalf("closed window seat left listeners=%v timers=%v", listeners, timers)
	}
	if nativeGlobalInt(t, runtime, "cleanupA") != 1 {
		t.Fatalf("A effect cleanup ran %d times", nativeGlobalInt(t, runtime, "cleanupA"))
	}
	if runtime.refFor(instanceA, "r1") != nil {
		t.Fatal("closed window seat kept its ref")
	}
	if listeners[instanceB] != 1 || timers[instanceB] != 1 {
		t.Fatalf("closing A disturbed B: listeners=%v timers=%v", listeners, timers)
	}
	if runtime.refFor(instanceB, "r1") == nil || !viewB.HasText("B:1") {
		t.Fatalf("B lost ref/state after A closed: B=%q", viewB.Texts())
	}
	if err := viewB.Click("bump B"); err != nil {
		t.Fatal(err)
	}
	viewB.Frame()
	if !viewB.HasText("B:2") {
		t.Fatalf("B stopped working after A closed: %q", viewB.Texts())
	}
	if nativeGlobalInt(t, runtime, "lateA") != -1 {
		t.Fatalf("A timer survived its window: %d", nativeGlobalInt(t, runtime, "lateA"))
	}

	showA = true
	viewA.Frame()
	if !viewA.HasText("A:0") {
		t.Fatalf("remounted window seat kept state: %q", viewA.Texts())
	}
	listeners, timers = nativeOwnerCounts(t, runtime)
	if nativeOwnerTotal(listeners) != 2 || nativeOwnerTotal(timers) != 2 {
		t.Fatalf("remount duplicated owners: listeners=%v timers=%v", listeners, timers)
	}
	if nativeGlobalInt(t, runtime, "cleanupA") != 1 {
		t.Fatalf("remount re-ran old cleanup: %d", nativeGlobalInt(t, runtime, "cleanupA"))
	}
	if runtime.refFor(instanceA, "r1") == nil {
		t.Fatal("remounted window seat has no ref")
	}
	if err := viewA.Click("bump A"); err != nil {
		t.Fatal(err)
	}
	viewA.Frame()
	if !viewA.HasText("A:1") || !viewB.HasText("B:2") {
		t.Fatalf("remounted A and B interfere: A=%q B=%q", viewA.Texts(), viewB.Texts())
	}
}
