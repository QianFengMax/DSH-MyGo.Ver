package nativeplugin

// selector_value.go keeps one chain selector's elected value on the VM that
// produced it.
//
// The official ChainSelect (ui-slots/src/index.ts:819-824) returns the owner
// object itself, and a compiled module reads it back as `matched`: for
// conversation.composer that is the PendingApproval instance whose methods the
// panel then calls. LogicHost.Call exports every ordinary result, which turns a
// class instance into a plain map and drops its prototype methods, so a
// selector travels through Call's Selector mode instead: the function receives
// the render-site props bag, and the result is the raw value it returned
// (engine.go Call, Call.Selector).
//
// A selector therefore returns a logicValue: the raw goja value plus the VM
// that owns it. The runtime unwraps it only on that owner's lane; a foreign VM
// never receives a raw value from another runtime (typert_foreign_context.go:
// "identifies an existing native generation, never a foreign JavaScript
// value").

import (
	"github.com/dop251/goja"
)

// logicValue is one logic result that must stay on its owner VM.
type logicValue struct {
	owner *gojaHost
	value goja.Value
}

// selectorPropsValue builds the props bag one selector receives: a writable JS
// object over the same owner props, each value resolved on this VM. A value
// owned by another VM is reported and withheld (see logicValue and
// ownerPropsValue), never handed over.
func (h *gojaHost) selectorPropsValue(props map[string]any) goja.Value {
	object := h.vm.NewObject()
	for name, value := range props {
		if name == sessionAreaProp {
			continue
		}
		_ = object.Set(name, h.ownerPropsValue(value))
	}
	return object
}

// selectorValue turns one selector result into the dispatch "matched" value.
// The in-process engine returns a raw goja value: an object keeps its identity
// as a logicValue, and a primitive keeps the plain Go shape an ordinary Call
// would have returned, so existing selectors that elect a string stay
// unchanged. Another engine returns its own JSON-shaped result, which is
// already safe to carry.
func selectorValue(logic LogicHost, value any) (any, bool) {
	if value == nil {
		return nil, false
	}
	host, ok := logic.(*gojaHost)
	if !ok {
		return value, true
	}
	raw, ok := value.(goja.Value)
	if !ok {
		return value, true
	}
	if goja.IsNull(raw) || goja.IsUndefined(raw) {
		return nil, false
	}
	if _, isObject := raw.(*goja.Object); isObject {
		return &logicValue{owner: host, value: raw}, true
	}
	return exportValue(raw), true
}
