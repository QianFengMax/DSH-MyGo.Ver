package nativeplugin

import (
	"fmt"
	"reflect"

	"github.com/egoist/mygo/ui"
)

// node_props.go owns the recursive part of the component-prop grammar: a prop
// value may carry structural markers at any depth, and the runtime resolves
// them when a primitive reads the prop.
//
// A one-key {"node": "rN"} is materialised into the native element the node
// builds, exactly like a direct {node} prop; a one-key {"expr": "eN"} is
// evaluated into its value. Plain data is copied only when a marker inside it
// changed, so the IR document is never mutated and array order is preserved.
//
// Only a component's props are scanned. An element's props keep the flat
// handling materialize.go always had, and the runtime only enables the scan for
// a component node that resolves to a native primitive (the one place a native
// element has a build scope to land in); a plugin component still receives
// {node} as owner data.
//
// A prop nobody reads is never resolved: the walk happens on PrimitiveBinding.Attr,
// so an unread node stays unbuilt and is reported as an ignored prop.

// maxPropDepth bounds how deep one prop value is walked. A JSON prop nested
// deeper is a document mistake; the bound also stops a self-referential Go
// object from recursing forever.
const maxPropDepth = 64

// propPath joins one step of a prop value path, e.g. "help" + "content".
func propPath(base, key string) string {
	if base == "" {
		return key
	}
	return base + "." + key
}

// containerPointer identifies a map so the resolver can tell a self-reference
// from a value that merely appears twice. Slices are bounded by maxPropDepth
// instead: two slices may share a backing array without being a cycle.
func containerPointer(value any) uintptr {
	if object, ok := value.(map[string]any); ok {
		return reflect.ValueOf(object).Pointer()
	}
	return 0
}

// walkNodePropRefs calls visit for every {"node": "rN"} marker inside value,
// with the marker's path relative to the prop ("help.content", "items[0].icon").
// It follows objects and arrays, tolerates a self-referential object (it stops
// at one already on the stack) and is bounded by maxPropDepth.
func walkNodePropRefs(value any, path string, visit func(path string, reference nodeProp) error) error {
	stack := make(map[uintptr]bool)
	var walk func(value any, path string, depth int) error
	walk = func(value any, path string, depth int) error {
		if depth > maxPropDepth {
			return nil
		}
		switch typed := value.(type) {
		case nodeProp:
			return visit(path, typed)
		case map[string]any:
			if reference, ok := nodePropReference(typed); ok {
				return visit(path, reference)
			}
			if pointer := containerPointer(typed); pointer != 0 {
				if stack[pointer] {
					return nil
				}
				stack[pointer] = true
				defer delete(stack, pointer)
			}
			for _, key := range sortedMapKeys(typed) {
				if err := walk(typed[key], propPath(path, key), depth+1); err != nil {
					return err
				}
			}
		case []any:
			for index, item := range typed {
				if err := walk(item, fmt.Sprintf("%s[%d]", path, index), depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(value, path, 0)
}

// propResolver resolves one prop value: nested expressions are evaluated and
// nested nodes are materialised into the frame that is building. It is created
// per read (one resolver per Attr call) and never writes back into the IR.
type propResolver struct {
	frame *renderFrame
	// node is the IR node that owns the prop, so an expression failure names it.
	node string
	// walking is the stack of maps the resolver is inside, to turn a
	// self-referential object into an error instead of a hang.
	walking map[uintptr]string
}

// resolve returns value with every structural marker replaced, plus whether
// anything changed. Unchanged values are returned as they are; changed ones are
// rebuilt (copy-on-write), so the caller can cache the result without touching
// the document.
func (p *propResolver) resolve(value any, path string, depth int) (any, bool, error) {
	if depth > maxPropDepth {
		return nil, false, &Error{Code: CodeInvalidProp, Path: "props." + path, Detail: fmt.Sprintf("prop value nests more than %d levels deep", maxPropDepth)}
	}
	switch typed := value.(type) {
	case nodeProp:
		element, err := p.frame.materializeNodeProp(path, typed.Node)
		if err != nil {
			return nil, false, err
		}
		return element, true, nil
	case map[string]any:
		if _, hasNode := typed["node"]; hasNode {
			reference, valid := nodePropReference(typed)
			if !valid {
				return nil, false, &Error{Code: CodeInvalidProp, Path: "props." + path, Detail: `a node prop must be exactly {"node": "<node id>"}`}
			}
			element, err := p.frame.materializeNodeProp(path, reference.Node)
			if err != nil {
				return nil, false, err
			}
			return element, true, nil
		}
		if expr, ok := exprReference(typed); ok {
			if expr == "" {
				return nil, false, &Error{Code: CodeMissingField, Path: "props." + path, Detail: "expression reference needs a function id"}
			}
			evaluated, err := p.frame.evaluate(p.node, expr)
			if err != nil {
				return nil, false, err
			}
			return evaluated, true, nil
		}
		if pointer := containerPointer(typed); pointer != 0 {
			if first, seen := p.walking[pointer]; seen {
				return nil, false, &Error{Code: CodeCycle, Path: "props." + path, Detail: fmt.Sprintf("prop value refers to itself (it is already being walked at props.%s)", first)}
			}
			if p.walking == nil {
				p.walking = make(map[uintptr]string)
			}
			p.walking[pointer] = path
			defer delete(p.walking, pointer)
		}
		keys := sortedMapKeys(typed)
		resolved := make(map[string]any, len(typed))
		changed := false
		for _, key := range keys {
			child, childChanged, err := p.resolve(typed[key], propPath(path, key), depth+1)
			if err != nil {
				return nil, false, err
			}
			resolved[key] = child
			changed = changed || childChanged
		}
		if !changed {
			return typed, false, nil
		}
		return resolved, true, nil
	case []any:
		resolved := make([]any, len(typed))
		changed := false
		for index, item := range typed {
			child, childChanged, err := p.resolve(item, fmt.Sprintf("%s[%d]", path, index), depth+1)
			if err != nil {
				return nil, false, err
			}
			resolved[index] = child
			changed = changed || childChanged
		}
		if !changed {
			return typed, false, nil
		}
		return resolved, true, nil
	}
	return value, false, nil
}

// resolveComponentProp resolves every marker of one component prop value. The
// result is a new structure when a marker was replaced, never a mutation of the
// document.
func (f *renderFrame) resolveComponentProp(nodeID, path string, value any) (any, error) {
	resolver := propResolver{frame: f, node: nodeID}
	resolved, _, err := resolver.resolve(value, path, 0)
	if err != nil {
		return nil, err
	}
	return resolved, nil
}

// materializeNodeProp builds the node one `{node}` prop names and returns the
// element wrapping it, which is what a primitive reads as the prop value. It
// builds in the scope open at the read, so the wrapper lands inside whatever
// the primitive is building when it asks for the prop. path is the prop value
// path within the node's props ("icon", "help.content", "items[0].icon"); it
// names the failure and gives the wrapper a key of its own.
func (f *renderFrame) materializeNodeProp(path, nodeID string) (ui.Element, error) {
	if f.err != nil {
		// The frame already failed; building the subtree would only add empty
		// controls to a tree that is going to be reported as broken.
		return ui.Element{}, nil
	}
	if node := f.rt.ir.Nodes[nodeID]; node == nil {
		return ui.Element{}, &Error{Code: CodeUnknownNode, Path: "props." + path, Detail: fmt.Sprintf("node %q is not defined", nodeID)}
	}
	wrapper := ui.Box(f.c).Key(f.key(nodeID) + "/prop/" + path)
	return wrapper.Children(func() { f.node(nodeID) }), nil
}
