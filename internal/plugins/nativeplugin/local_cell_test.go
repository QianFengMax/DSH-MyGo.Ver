package nativeplugin

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// local_cell_test.go covers the render-local cell the compiler lowers a
// component-body `let x` to: a value that lives for exactly one render, is
// shared by every read and write of that render, and starts from Init again on
// the next frame.

const localCellDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/local-cell", "entry": "logic.js", "root": "r0"},
	"components": {
		"parent": {"render": "r0", "hooks": [
			{"kind": "local", "slot": 0, "init": 0},
			{"kind": "state", "slot": 1, "init": 7}
		]},
		"child": {"render": "r1", "hooks": [
			{"kind": "local", "slot": 0, "init": 100}
		]}
	},
	"nodes": {
		"r0": {"kind": "element", "tag": "div", "children": ["r2", "r3"]},
		"r2": {"kind": "text", "expr": "e0"},
		"r3": {"kind": "component", "ref": "child"},
		"r1": {"kind": "text", "expr": "e1"}
	}
}`

const localCellLogic = `(function () {
	globalThis.__np = {
		e0: function (ctx) {
			ctx.setLocal(0, ctx.local(0) + 1);
			ctx.setLocal(0, ctx.local(0) + 1);
			return 'parent=' + ctx.local(0) + ';state=' + ctx.state(1);
		},
		e1: function (ctx) {
			ctx.setLocal(0, ctx.local(0) + 1);
			return 'child=' + ctx.local(0);
		}
	};
})();`

// TestLocalCellLivesForOneRender is the core contract: reads and writes in one
// render see one value, a nested component has cells of its own, the state slot
// keeps its instance value, and the next render starts from Init again.
func TestLocalCellLivesForOneRender(t *testing.T) {
	runtime := newHandRuntime(t, localCellDocument, localCellLogic, Options{})
	view := ui.NewTester(runtime.View, 500, 300)

	for _, want := range []string{"parent=2;state=7", "child=101"} {
		if !view.HasText(want) {
			t.Fatalf("first render misses %q: texts = %q", want, view.Texts())
		}
	}
	// A local write is not a state change: it must not bump the revision or
	// schedule a frame of its own.
	if revision := runtime.Revision(); revision != 0 {
		t.Fatalf("render-local writes bumped the revision to %d", revision)
	}
	view.Frame()
	for _, want := range []string{"parent=2;state=7", "child=101"} {
		if !view.HasText(want) {
			t.Fatalf("second render misses %q (a cell leaked across renders): texts = %q", want, view.Texts())
		}
	}
	if revision := runtime.Revision(); revision != 0 {
		t.Fatalf("render-local writes bumped the revision to %d after two frames", revision)
	}
	if renders := runtime.Renders(); renders != 2 {
		t.Fatalf("renders = %d, want 2", renders)
	}
	if os.Getenv("NP_SHOTS") == "1" {
		writeScreenshot(t, view, "runtime-local-cell.png")
	}
}

const localInitDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/local-cell-init", "entry": "logic.js", "root": "r0"},
	"components": {
		"c0": {"render": "r0", "hooks": [
			{"kind": "local", "slot": 0, "init": 5},
			{"kind": "local", "slot": 1, "init": 5}
		]}
	},
	"nodes": {
		"r0": {"kind": "element", "tag": "div", "children": ["r1", "r2"]},
		"r1": {"kind": "text", "expr": "e0"},
		"r2": {"kind": "text", "expr": "e1"}
	}
}`

const localInitLogic = `(function () {
	globalThis.__np = {
		e0: function (ctx) { return 'ir=' + ctx.local(0) + ',call=' + ctx.local(1, 9); },
		e1: function (ctx) { ctx.setLocal(0, 8); return 'writeFirst=' + ctx.local(0); }
	};
})();`

// TestLocalCellInitSources covers where a cell's first value comes from: the
// hook's JSON init when the call passes none, the call's own value otherwise,
// and a write before any read.
func TestLocalCellInitSources(t *testing.T) {
	runtime := newHandRuntime(t, localInitDocument, localInitLogic, Options{})
	view := ui.NewTester(runtime.View, 400, 200)
	for _, want := range []string{"ir=5,call=9", "writeFirst=8"} {
		if !view.HasText(want) {
			t.Fatalf("first render misses %q: texts = %q", want, view.Texts())
		}
	}
	view.Frame()
	for _, want := range []string{"ir=5,call=9", "writeFirst=8"} {
		if !view.HasText(want) {
			t.Fatalf("second render misses %q: texts = %q", want, view.Texts())
		}
	}
}

// TestLocalCellOutsideRenderIsAnError checks the lifetime bound: the cell only
// exists while a build is in flight, so a read or write with no frame fails
// instead of inventing a value.
func TestLocalCellOutsideRenderIsAnError(t *testing.T) {
	runtime := newHandRuntime(t, localCellDocument, localCellLogic, Options{})
	_ = ui.NewTester(runtime.View, 500, 300)
	if _, err := runtime.Local("parent", 0, nil, false); err == nil {
		t.Fatal("ctx.local outside a render did not fail")
	} else if !strings.Contains(err.Error(), "only exists while") {
		t.Fatalf("outside-render read error = %v", err)
	}
	if err := runtime.SetLocal("parent", 0, 1); err == nil {
		t.Fatal("ctx.setLocal outside a render did not fail")
	} else if !strings.Contains(err.Error(), "only exists while") {
		t.Fatalf("outside-render write error = %v", err)
	}
}

// TestLocalCellAndStateSlotDoNotMix checks the separation: a local slot is not
// readable through ctx.state, and a state slot is not readable through
// ctx.local.
func TestLocalCellAndStateSlotDoNotMix(t *testing.T) {
	documents := []struct {
		name   string
		hooks  string
		expr   string
		needle string
	}{
		{
			name:   "state reads a local slot",
			hooks:  `[{"kind": "local", "slot": 0, "init": 0}]`,
			expr:   `ctx.state(0)`,
			needle: "render-local cell",
		},
		{
			name:   "local reads a state slot",
			hooks:  `[{"kind": "state", "slot": 0, "init": 0}]`,
			expr:   `ctx.local(0)`,
			needle: "not a render-local cell",
		},
		{
			name:   "setState writes a local slot",
			hooks:  `[{"kind": "local", "slot": 0, "init": 0}]`,
			expr:   `ctx.setState(0, 1)`,
			needle: "render-local cell",
		},
		{
			name:   "setLocal writes a state slot",
			hooks:  `[{"kind": "state", "slot": 0, "init": 0}]`,
			expr:   `ctx.setLocal(0, 1)`,
			needle: "not a render-local cell",
		},
	}
	for _, testcase := range documents {
		t.Run(testcase.name, func(t *testing.T) {
			document := `{
				"version": 0,
				"plugin": {"name": "@mygo-fixture/local-cell-mix", "entry": "logic.js", "root": "r0"},
				"components": {"c0": {"render": "r0", "hooks": ` + testcase.hooks + `}},
				"nodes": {"r0": {"kind": "text", "expr": "e0"}}
			}`
			logic := `(function () {
				globalThis.__np = { e0: function (ctx) { return ` + testcase.expr + `; } };
			})();`
			runtime := newHandRuntime(t, document, logic, Options{})
			_ = ui.NewTester(runtime.View, 300, 100)
			problems := nonLogProblems(runtime)
			if len(problems) == 0 {
				t.Fatalf("mixing local and state slots was not reported")
			}
			found := false
			for _, problem := range problems {
				if problem.Code == CodeLogicCall && strings.Contains(problem.Message, testcase.needle) {
					found = true
				}
			}
			if !found {
				t.Fatalf("problems = %+v, want a logic error mentioning %q", problems, testcase.needle)
			}
		})
	}
}

// TestLocalCellDoesNotLeakAfterRenderFailure checks the failure path: a render
// that writes a cell and then throws must not leave the value behind for the
// next frame.
func TestLocalCellDoesNotLeakAfterRenderFailure(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "@mygo-fixture/local-cell-failure", "entry": "logic.js", "root": "r0"},
		"components": {"c0": {"render": "r0", "hooks": [
			{"kind": "local", "slot": 0, "init": 0}
		]}},
		"nodes": {"r0": {"kind": "text", "expr": "e0"}}
	}`
	const logic = `(function () {
		var first = true;
		globalThis.__np = {
			e0: function (ctx) {
				if (first) {
					first = false;
					ctx.setLocal(0, 42);
					throw new Error('boom');
				}
				return 'after=' + ctx.local(0);
			}
		};
	})();`
	runtime := newHandRuntime(t, document, logic, Options{})
	view := ui.NewTester(runtime.View, 300, 100)
	if view.HasText("after=") {
		t.Fatalf("the throwing render also rendered text: %q", view.Texts())
	}
	view.Frame()
	if !view.HasText("after=0") {
		t.Fatalf("the next render did not start from init: texts = %q", view.Texts())
	}
}

// TestLocalCellResetEachRenderAlias checks the compatibility spelling the
// compiler may emit while rolling the change out: a state hook with
// resetEachRender is a local cell, not a per-instance slot.
func TestLocalCellResetEachRenderAlias(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "@mygo-fixture/local-cell-alias", "entry": "logic.js", "root": "r0"},
		"components": {"c0": {"render": "r0", "hooks": [
			{"kind": "state", "slot": 0, "init": 3, "resetEachRender": true}
		]}},
		"nodes": {"r0": {"kind": "text", "expr": "e0"}}
	}`
	const logic = `(function () {
		globalThis.__np = {
			e0: function (ctx) {
				ctx.setLocal(0, ctx.local(0) + 1);
				return 'alias=' + ctx.local(0);
			}
		};
	})();`
	runtime := newHandRuntime(t, document, logic, Options{})
	view := ui.NewTester(runtime.View, 300, 100)
	if !view.HasText("alias=4") {
		t.Fatalf("first render = %q, want alias=4", view.Texts())
	}
	view.Frame()
	if !view.HasText("alias=4") {
		t.Fatalf("the alias cell was not reset: %q", view.Texts())
	}
}

// TestLocalCellObjectInitStartsFresh checks that an object initializer is not
// shared between renders: a mutation of the cell must not leak into the hook's
// init, or the next render would see last render's object.
func TestLocalCellObjectInitStartsFresh(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "@mygo-fixture/local-cell-object", "entry": "logic.js", "root": "r0"},
		"components": {"c0": {"render": "r0", "hooks": [
			{"kind": "local", "slot": 0, "init": {}}
		]}},
		"nodes": {"r0": {"kind": "text", "expr": "e0"}}
	}`
	const logic = `(function () {
		globalThis.__np = {
			e0: function (ctx) {
				var cell = ctx.local(0);
				cell.a = (cell.a || 0) + 1;
				return 'obj=' + cell.a;
			}
		};
	})();`
	runtime := newHandRuntime(t, document, logic, Options{})
	view := ui.NewTester(runtime.View, 300, 100)
	if !view.HasText("obj=1") {
		t.Fatalf("first render = %q, want obj=1", view.Texts())
	}
	view.Frame()
	if !view.HasText("obj=1") {
		t.Fatalf("the object init was shared across renders: %q", view.Texts())
	}
}

// TestLocalCellLoadErrors checks the IR rules: a local slot cannot collide with
// a state slot, cannot defer its init to an expression, and resetEachRender only
// applies to state and local hooks.
func TestLocalCellLoadErrors(t *testing.T) {
	cases := []struct {
		name  string
		hooks string
		code  string
	}{
		{
			name:  "local slot collides with state slot",
			hooks: `[{"kind": "state", "slot": 0, "init": 0}, {"kind": "local", "slot": 0, "init": 0}]`,
			code:  CodeHookSlot,
		},
		{
			name:  "state slot collides with local slot",
			hooks: `[{"kind": "local", "slot": 0, "init": 0}, {"kind": "state", "slot": 0, "init": 0}]`,
			code:  CodeHookSlot,
		},
		{
			name:  "local slot collides with ref slot",
			hooks: `[{"kind": "ref", "slot": 0, "init": {}}, {"kind": "local", "slot": 0, "init": 0}]`,
			code:  CodeHookSlot,
		},
		{
			name:  "local hook has a deferred init",
			hooks: `[{"kind": "local", "slot": 0, "init": null, "initExpr": "e1"}]`,
			code:  CodeInvalidProp,
		},
		{
			name:  "memo hook carries resetEachRender",
			hooks: `[{"kind": "memo", "slot": 0, "init": 0, "resetEachRender": true}]`,
			code:  CodeInvalidProp,
		},
		{
			name:  "effect hook carries resetEachRender",
			hooks: `[{"kind": "effect", "slot": 0, "run": "h0", "resetEachRender": true}]`,
			code:  CodeInvalidProp,
		},
		{
			name:  "negative local slot",
			hooks: `[{"kind": "local", "slot": -1, "init": 0}]`,
			code:  CodeMissingField,
		},
	}
	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			document := `{
				"version": 0,
				"plugin": {"name": "@mygo-fixture/local-cell-bad", "entry": "logic.js", "root": "r0"},
				"components": {"c0": {"render": "r0", "hooks": ` + testcase.hooks + `}},
				"nodes": {"r0": {"kind": "text", "value": "x"}}
			}`
			_, err := ParseIR([]byte(document))
			assertCode(t, err, testcase.code)
			if !strings.Contains(err.Error(), "components.c0.hooks") {
				t.Fatalf("error %v does not name the hook", err)
			}
		})
	}
}
