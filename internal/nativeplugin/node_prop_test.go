package nativeplugin

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// node_prop_test.go covers the `{"node": "rN"}` prop value: a JSX value in a
// component prop position. A primitive reads it through Attr and receives the
// materialized native element; the node is built only when the prop is read.

// nodePropDocument renders a primitive with one node-valued prop whose node is
// not otherwise in the tree, so the rendered text proves the prop built it.
const nodePropDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/node-prop", "entry": "logic.js", "root": "r0"},
	"nodes": {
		"r0": {"kind": "element", "tag": "div", "children": ["r1"]},
		"r1": {"kind": "component", "ref": "NodeProbe", "props": {"icon": {"node": "r2"}}},
		"r2": {"kind": "text", "value": "probe-child"}
	}
}`

const emptyLogic = `(function () { globalThis.__np = {}; })();`

// TestNodePropMaterializesElementForPrimitive is the contract: a primitive that
// reads the prop gets a native element built from the referenced node, and the
// node's content is part of the tree.
func TestNodePropMaterializesElementForPrimitive(t *testing.T) {
	var (
		gotElement bool
		gotValid   bool
	)
	cleanup := RegisterPrimitive("NodeProbe", func(p *PrimitiveBinding) ui.Element {
		value, ok := p.Attr("icon")
		if ok {
			if element, isElement := value.(ui.Element); isElement {
				gotElement = true
				gotValid = element.Valid()
			}
		}
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()
	runtime := newHandRuntime(t, nodePropDocument, emptyLogic, Options{})
	view := ui.NewTester(runtime.View, 400, 200)
	if !gotElement {
		t.Fatal("Attr(\"icon\") did not return a ui.Element for a {node} prop")
	}
	if !gotValid {
		t.Fatal("the materialized element does not belong to the frame being built")
	}
	if !view.HasText("probe-child") {
		t.Fatalf("the referenced node was not materialized into the tree: texts = %q", view.Texts())
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("problems: %+v", problems)
	}
	if os.Getenv("NP_SHOTS") == "1" {
		writeScreenshot(t, view, "runtime-node-prop.png")
	}
}

// TestNodePropNobodyReadsIsReportedNotBuilt checks the other half: a primitive
// that does not read the prop builds nothing and the runtime records one
// diagnostic naming the prop instead of failing or drawing stray content.
func TestNodePropNobodyReadsIsReportedNotBuilt(t *testing.T) {
	cleanup := RegisterPrimitive("NodeProbe", func(p *PrimitiveBinding) ui.Element {
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()
	runtime := newHandRuntime(t, nodePropDocument, emptyLogic, Options{})
	view := ui.NewTester(runtime.View, 400, 200)
	if view.HasText("probe-child") {
		t.Fatalf("an unread node prop was materialized anyway: texts = %q", view.Texts())
	}
	problems := nonLogProblems(runtime)
	if len(problems) != 1 {
		t.Fatalf("problems = %+v, want one ignored-prop note", problems)
	}
	if problems[0].Code != CodePropIgnored {
		t.Fatalf("problem code = %q, want %q", problems[0].Code, CodePropIgnored)
	}
	if problems[0].Where != "nodes.r1.props.icon" {
		t.Fatalf("problem where = %q, want nodes.r1.props.icon", problems[0].Where)
	}
	if !strings.Contains(problems[0].Message, "NodeProbe") || !strings.Contains(problems[0].Message, "icon") {
		t.Fatalf("problem message = %q, want the primitive and prop names", problems[0].Message)
	}
	t.Logf("ignored node prop problem: %s at %s: %s", problems[0].Code, problems[0].Where, problems[0].Message)
}

// TestNodePropOnComponentStaysData checks that a node-valued prop passed to a
// plugin component is not materialized there: a component has no DOM position
// for it in IR v0, so the value stays owner data and reaches logic's ctx.props.
func TestNodePropOnComponentStaysData(t *testing.T) {
	document := `{
		"version": 0,
		"plugin": {"name": "@mygo-fixture/node-prop-component", "entry": "logic.js", "root": "r1"},
		"components": {"c0": {"render": "r0", "hooks": []}},
		"nodes": {
			"r0": {"kind": "text", "expr": "e0"},
			"r1": {"kind": "component", "ref": "c0", "props": {"icon": {"node": "r2"}}},
			"r2": {"kind": "text", "value": "probe-child"}
		}
	}`
	logic := `(function () {
		globalThis.__np = { e0: function (ctx) { return 'prop:' + ctx.props.icon.node; } };
	})();`
	runtime := newHandRuntime(t, document, logic, Options{})
	view := ui.NewTester(runtime.View, 400, 200)
	if !view.HasText("prop:r2") {
		t.Fatalf("ctx.props.icon did not keep the node reference: texts = %q", view.Texts())
	}
	if view.HasText("probe-child") {
		t.Fatalf("a component prop materialized a node it cannot place: texts = %q", view.Texts())
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("problems: %+v", problems)
	}
}

// TestNodePropLoadErrors checks the load-time rules: the reference must name a
// node the document defines and must be exactly the direct {"node": "rN"}
// shape.
func TestNodePropLoadErrors(t *testing.T) {
	cases := []struct {
		name   string
		props  string
		code   string
		needle string
	}{
		{
			name:   "unknown node",
			props:  `{"icon": {"node": "r9"}}`,
			code:   CodeUnknownNode,
			needle: "r9",
		},
		{
			name:   "node id is not a string",
			props:  `{"icon": {"node": 42}}`,
			code:   CodeInvalidProp,
			needle: "icon",
		},
		{
			name:   "empty node id",
			props:  `{"icon": {"node": ""}}`,
			code:   CodeInvalidProp,
			needle: "icon",
		},
		{
			name:   "extra keys in the node object",
			props:  `{"icon": {"node": "r2", "fallback": null}}`,
			code:   CodeInvalidProp,
			needle: "icon",
		},
	}
	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			document := `{
				"version": 0,
				"plugin": {"name": "@mygo-fixture/node-prop-bad", "entry": "logic.js", "root": "r0"},
				"nodes": {
					"r0": {"kind": "element", "tag": "div"},
					"r1": {"kind": "element", "tag": "div", "props": ` + testcase.props + `},
					"r2": {"kind": "text", "value": "x"}
				}
			}`
			_, err := ParseIR([]byte(document))
			assertCode(t, err, testcase.code)
			if !strings.Contains(err.Error(), testcase.needle) {
				t.Fatalf("error %v does not mention %q", err, testcase.needle)
			}
			if !strings.Contains(err.Error(), " at ") {
				t.Fatalf("error does not carry a document path: %v", err)
			}
		})
	}
}
