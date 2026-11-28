package nativeplugin

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// node_prop_recursive_test.go covers the recursive part of the component-prop
// grammar: a {node}/{expr} marker nested in an object or an array anywhere in a
// component's props. The runtime resolves it when a primitive reads the prop,
// builds each referenced node once per frame, and leaves data a spread produced
// alone.

const recursiveNodePropDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/node-prop-recursive", "entry": "logic.js", "root": "r0"},
	"nodes": {
		"r0": {"kind": "element", "tag": "div", "children": ["r1"]},
		"r1": {"kind": "component", "ref": "HelpProbe", "props": {
			"help": {
				"label": {"expr": "e0"},
				"content": {"node": "r2"},
				"count": 3,
				"plain": {"nested": "value"}
			},
			"items": [
				{"icon": {"node": "r3"}, "label": "a"},
				{"icon": {"node": "r4"}, "label": "b"},
				{"icon": {"node": "r5"}, "label": "c"}
			]
		}},
		"r2": {"kind": "text", "value": "nested-content"},
		"r3": {"kind": "text", "expr": "e1"},
		"r4": {"kind": "text", "value": "item-b"},
		"r5": {"kind": "text", "value": "item-c"}
	}
}`

const recursiveNodePropLogic = `(function () {
	var materializations = 0;
	globalThis.__np = {
		e0: function (ctx) { return 'depth-body'; },
		e1: function (ctx) { materializations++; return 'item-a'; },
		__materializations: function () { return materializations; }
	};
})();`

// TestNodePropRecursiveObjectAndArray is the contract: reading one component prop
// resolves every marker inside it, at any depth, and hands the primitive the
// evaluated expressions, the untouched primitives, and native elements.
func TestNodePropRecursiveObjectAndArray(t *testing.T) {
	var (
		help           map[string]any
		items          []any
		labels         []string
		iconElements   []ui.Element
		contentValid   bool
		iconsValid     bool
		secondReadSame bool
	)
	cleanup := RegisterPrimitive("HelpProbe", func(p *PrimitiveBinding) ui.Element {
		value, ok := p.Attr("help")
		if !ok {
			return ui.Row(p.Context()).Key(p.Key())
		}
		help, _ = value.(map[string]any)
		if content, ok := help["content"].(ui.Element); ok {
			contentValid = content.Valid()
		}
		value, _ = p.Attr("items")
		items, _ = value.([]any)
		for _, raw := range items {
			item, _ := raw.(map[string]any)
			if label, ok := item["label"].(string); ok {
				labels = append(labels, label)
			}
			if icon, ok := item["icon"].(ui.Element); ok {
				iconElements = append(iconElements, icon)
				iconsValid = iconsValid || icon.Valid()
			}
		}
		// A second read in the same frame must return the resolved value: the
		// runtime caches it on the binding and materialises nothing again.
		if again, ok := p.Attr("items"); ok {
			second, _ := again.([]any)
			secondReadSame = len(second) == len(items)
		}
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()

	runtime := newHandRuntime(t, recursiveNodePropDocument, recursiveNodePropLogic, Options{})
	view := ui.NewTester(runtime.View, 500, 300)

	if !secondReadSame {
		t.Fatalf("a second Attr call did not return the cached array")
	}
	if help == nil {
		t.Fatalf("Attr(\"help\") did not return the object")
	}
	if got := fmt.Sprint(help["label"]); got != "depth-body" {
		t.Fatalf("nested expression evaluated to %q, want depth-body", got)
	}
	if got := fmt.Sprint(help["count"]); got != "3" {
		t.Fatalf("plain number = %q, want 3", got)
	}
	if nested, ok := help["plain"].(map[string]any); !ok || nested["nested"] != "value" {
		t.Fatalf("plain object was not preserved: %#v", help["plain"])
	}
	if !contentValid {
		t.Fatalf("nested {node} did not become a valid element in the frame: %#v", help["content"])
	}
	if want := []string{"a", "b", "c"}; strings.Join(labels, ",") != strings.Join(want, ",") {
		t.Fatalf("array labels = %v, want %v (order must be preserved)", labels, want)
	}
	if len(iconElements) != 3 {
		t.Fatalf("array icons = %d elements, want 3", len(iconElements))
	}
	if !iconsValid {
		t.Fatalf("array icons are not valid elements in the frame")
	}
	for _, text := range []string{"nested-content", "item-a", "item-b", "item-c"} {
		if !view.HasText(text) {
			t.Fatalf("materialized text %q is missing from the tree: texts = %q", text, view.Texts())
		}
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("problems: %+v", problems)
	}
	// Three icons, two reads of the array: each referenced node is built once.
	if got := runtime.logicValue(t, "__materializations"); got != float64(1) {
		t.Fatalf("the referenced node built %v times, want once per frame", got)
	}
	view.Frame()
	if got := runtime.logicValue(t, "__materializations"); got != float64(2) {
		t.Fatalf("after a second frame the node built %v times, want one per frame", got)
	}
	if os.Getenv("NP_SHOTS") == "1" {
		writeScreenshot(t, view, "runtime-node-prop-recursive.png")
	}
}

// logicValue runs one exported helper of the logic module and returns its value.
func (r *Runtime) logicValue(t *testing.T, fn string) any {
	t.Helper()
	value, err := r.logic.Call(fn, Call{Component: "r1"})
	if err != nil {
		t.Fatalf("logic %s: %v", fn, err)
	}
	return value
}

// TestNodePropRecursiveLoadErrors checks that a nested marker is validated at the
// document level and that a missing node names its exact path.
func TestNodePropRecursiveLoadErrors(t *testing.T) {
	// The document names HelpProbe as an element's primitive, so the tag must
	// be registered for the document to get past the tag check; the recursive
	// validation happens on the node's props right after.
	cleanup := RegisterPrimitive("HelpProbe", func(p *PrimitiveBinding) ui.Element {
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()
	cases := []struct {
		name   string
		props  string
		code   string
		needle string
	}{
		{
			name:   "missing node in nested object",
			props:  `{"help": {"content": {"node": "r9"}}}`,
			code:   CodeUnknownNode,
			needle: "props.help.content",
		},
		{
			name:   "missing node in array item",
			props:  `{"items": [{"icon": {"node": "r8"}}]}`,
			code:   CodeUnknownNode,
			needle: "props.items[0].icon",
		},
		{
			name:   "extra keys in the nested marker",
			props:  `{"help": {"content": {"node": "r2", "x": 1}}}`,
			code:   CodeInvalidProp,
			needle: "props.help.content",
		},
		{
			name:   "nested node id is not a string",
			props:  `{"help": {"content": {"node": 3}}}`,
			code:   CodeInvalidProp,
			needle: "props.help.content",
		},
	}
	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			document := `{
				"version": 0,
				"plugin": {"name": "@mygo-fixture/node-prop-recursive-bad", "entry": "logic.js", "root": "r0"},
				"nodes": {
					"r0": {"kind": "element", "tag": "div", "children": ["r1"]},
					"r1": {"kind": "component", "ref": "HelpProbe", "props": ` + testcase.props + `},
					"r2": {"kind": "text", "value": "x"}
				}
			}`
			_, err := ParseIR([]byte(document))
			assertCode(t, err, testcase.code)
			if !strings.Contains(err.Error(), testcase.needle) {
				t.Fatalf("error %v does not mention %s", err, testcase.needle)
			}
		})
	}
}

// TestNodePropRecursiveUnreadStaysLazy checks the other half: a component that
// never reads a structured prop builds none of its nodes and each marker is
// reported by its path.
func TestNodePropRecursiveUnreadStaysLazy(t *testing.T) {
	cleanup := RegisterPrimitive("HelpProbe", func(p *PrimitiveBinding) ui.Element {
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()

	runtime := newHandRuntime(t, recursiveNodePropDocument, recursiveNodePropLogic, Options{})
	view := ui.NewTester(runtime.View, 500, 300)
	for _, text := range []string{"nested-content", "item-a", "item-b", "item-c"} {
		if view.HasText(text) {
			t.Fatalf("an unread prop materialized %q: texts = %q", text, view.Texts())
		}
	}
	if got := runtime.logicValue(t, "__materializations"); got != float64(0) {
		t.Fatalf("an unread prop evaluated its node: materializations = %v", got)
	}
	problems := nonLogProblems(runtime)
	want := []string{
		"nodes.r1.props.help.content",
		"nodes.r1.props.items[0].icon",
		"nodes.r1.props.items[1].icon",
		"nodes.r1.props.items[2].icon",
	}
	if len(problems) != len(want) {
		t.Fatalf("problems = %+v, want one ignored note per marker (%d)", problems, len(want))
	}
	for i, problem := range problems {
		if problem.Code != CodePropIgnored {
			t.Fatalf("problem code = %q, want %q", problem.Code, CodePropIgnored)
		}
		if problem.Where != want[i] {
			t.Fatalf("problem %d where = %q, want %q", i, problem.Where, want[i])
		}
	}
}

// TestNodePropRecursiveKeepsIRDocument checks copy-on-write: after a frame the
// document still holds the raw markers, never a native element.
func TestNodePropRecursiveKeepsIRDocument(t *testing.T) {
	cleanup := RegisterPrimitive("HelpProbe", func(p *PrimitiveBinding) ui.Element {
		_, _ = p.Attr("help")
		_, _ = p.Attr("items")
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()

	ir, err := ParseIR([]byte(recursiveNodePropDocument))
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := New(ir, []byte(recursiveNodePropLogic), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	_ = ui.NewTester(runtime.View, 500, 300)

	help, ok := ir.Nodes["r1"].Props["help"].(map[string]any)
	if !ok {
		t.Fatalf("document help prop is %T, want an object", ir.Nodes["r1"].Props["help"])
	}
	content, ok := help["content"].(map[string]any)
	if !ok {
		t.Fatalf("document content is %T, want the raw marker", help["content"])
	}
	if reference, ok := nodePropReference(content); !ok || reference.Node != "r2" {
		t.Fatalf("document content marker = %#v, want {\"node\":\"r2\"}", content)
	}
	items, ok := ir.Nodes["r1"].Props["items"].([]any)
	if !ok || len(items) != 3 {
		t.Fatalf("document items = %#v, want the raw three-item array", ir.Nodes["r1"].Props["items"])
	}
	first, _ := items[0].(map[string]any)
	if reference, ok := nodePropReference(first["icon"]); !ok || reference.Node != "r3" {
		t.Fatalf("document item icon = %#v, want the raw marker", first["icon"])
	}
}

// TestNodePropRecursiveSpreadDataIsNotScanned checks that an object a spread
// expression evaluated is data even when it looks like a marker: an evaluated
// value is never reinterpreted as a structural reference.
func TestNodePropRecursiveSpreadDataIsNotScanned(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "@mygo-fixture/node-prop-spread-data", "entry": "logic.js", "root": "r0"},
		"nodes": {
			"r0": {"kind": "element", "tag": "div", "children": ["r1"]},
			"r1": {"kind": "component", "ref": "HelpProbe", "spreads": ["e0"]},
			"r2": {"kind": "text", "value": "must-not-render"}
		}
	}`
	const logic = `(function () {
		globalThis.__np = {
			e0: function (ctx) { return {help: {node: 'r2'}}; }
		};
	})();`
	var (
		raw     any
		wasMap  bool
		wasElem bool
	)
	cleanup := RegisterPrimitive("HelpProbe", func(p *PrimitiveBinding) ui.Element {
		raw, _ = p.Attr("help")
		_, wasMap = raw.(map[string]any)
		_, wasElem = raw.(ui.Element)
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()

	runtime := newHandRuntime(t, document, logic, Options{})
	view := ui.NewTester(runtime.View, 400, 200)
	if wasElem {
		t.Fatalf("spread data was materialized into a native element")
	}
	if !wasMap {
		t.Fatalf("spread data reached the primitive as %T, want the object", raw)
	}
	if view.HasText("must-not-render") {
		t.Fatalf("spread data materialized a node: texts = %q", view.Texts())
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("problems: %+v", problems)
	}
}

// TestNodePropElementPropStaysFlat checks the strict half: only a component's
// props carry the recursive grammar. A nested marker in an element's prop stays
// data, is not materialized, and is not reported as an ignored node prop.
func TestNodePropElementPropStaysFlat(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "@mygo-fixture/node-prop-element-flat", "entry": "logic.js", "root": "r0"},
		"nodes": {
			"r0": {"kind": "element", "tag": "div", "children": ["r1"]},
			"r1": {"kind": "element", "tag": "ElementProbe", "props": {"data": {"inner": {"node": "r2"}}}},
			"r2": {"kind": "text", "value": "must-not-render"}
		}
	}`
	var raw any
	cleanup := RegisterPrimitive("ElementProbe", func(p *PrimitiveBinding) ui.Element {
		raw, _ = p.Attr("data")
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()

	runtime := newHandRuntime(t, document, emptyLogic, Options{})
	view := ui.NewTester(runtime.View, 400, 200)
	data, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("element prop reached the primitive as %T, want the raw object", raw)
	}
	inner, ok := data["inner"].(map[string]any)
	if !ok {
		t.Fatalf("element prop inner value = %#v, want the raw marker object", data["inner"])
	}
	if reference, ok := nodePropReference(inner); !ok || reference.Node != "r2" {
		t.Fatalf("element prop inner marker = %#v, want plain data", inner)
	}
	if view.HasText("must-not-render") {
		t.Fatalf("an element prop materialized a node: texts = %q", view.Texts())
	}
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("problems: %+v", problems)
	}
}

// TestNodePropRecursiveMissingAtRuntime checks the runtime failure path: a node
// that disappears after load is named by the prop path when the prop is read.
func TestNodePropRecursiveMissingAtRuntime(t *testing.T) {
	cleanup := RegisterPrimitive("HelpProbe", func(p *PrimitiveBinding) ui.Element {
		_, _ = p.Attr("help")
		return ui.Row(p.Context()).Key(p.Key())
	})
	defer cleanup()

	ir, err := ParseIR([]byte(recursiveNodePropDocument))
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := New(ir, []byte(recursiveNodePropLogic), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 500, 300)
	delete(ir.Nodes, "r2")
	view.Frame()

	problems := nonLogProblems(runtime)
	found := false
	for _, problem := range problems {
		if problem.Where == "props.help.content" {
			found = true
			if problem.Code != CodeUnknownNode {
				t.Fatalf("problem code = %q, want %q", problem.Code, CodeUnknownNode)
			}
			if !strings.Contains(problem.Message, "r2") {
				t.Fatalf("problem message does not name the node: %q", problem.Message)
			}
		}
	}
	if !found {
		t.Fatalf("missing node was not reported by its prop path: %+v", problems)
	}
}

// TestNodePropValueCycleIsRejected checks the recursion guard: a self-referential
// object is an error, not a hang.
func TestNodePropValueCycleIsRejected(t *testing.T) {
	cyclic := map[string]any{}
	cyclic["self"] = cyclic
	resolver := propResolver{}
	_, _, err := resolver.resolve(cyclic, "help", 0)
	assertCode(t, err, CodeCycle)
	if !strings.Contains(err.Error(), "props.help.self") {
		t.Fatalf("cycle error does not name the path: %v", err)
	}
}

// TestNodePropRefWalkStopsAtCycle checks the coverage walk terminates on a cyclic
// value and still names the markers it met on the way.
func TestNodePropRefWalkStopsAtCycle(t *testing.T) {
	cyclic := map[string]any{
		"icon": map[string]any{"node": "r2"},
	}
	cyclic["self"] = cyclic
	var paths []string
	if err := walkNodePropRefs(cyclic, "help", func(path string, _ nodeProp) error {
		paths = append(paths, path)
		return nil
	}); err != nil {
		t.Fatalf("walk: %v", err)
	}
	if len(paths) != 1 || paths[0] != "help.icon" {
		t.Fatalf("paths = %v, want [help.icon]", paths)
	}
}
