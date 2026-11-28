package nativeplugin

// ref.go owns the `ref` contract: the native control an element node names with
// "ref" (a handle the plugin reaches through ctx.ref) or with "refCallback" (a
// handler the runtime calls when the control mounts and when it unmounts).
//
// An IR `ref` names a handle, not a DOM node: a handle answers focus(), blur(),
// scrollIntoView() and rect(), and nothing else. The DOM surfaces a React
// component reaches through a ref (getContext, appendChild, .current, style,
// classList ...) throw, and rect() reports the native layout box of the last
// committed frame, not a DOM rect (see RefHandle.Rect).
//
// Who owns what: materialize.go binds the control a frame builds into the
// frame's own table, diff.go settles that table at the end of the frame, and
// this file keeps the mounted table, the handle the logic module sees, and the
// mount/unmount callbacks.

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// RefRect is the box RefHandle.Rect reports: the control's layout rectangle in
// window DIPs, as the last committed frame laid it out.
type RefRect struct {
	X      float32 `json:"x"`
	Y      float32 `json:"y"`
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
}

// RefHandle is the object ctx.ref(id) returns and a callback ref receives as
// event.ref: one mounted native control, addressed by its IR ref id.
//
// A handle is not a DOM node. It offers the four calls a native control can
// answer — focus, blur, scrollIntoView and rect — and reports every other DOM
// member as an unsupported call instead of answering with a plausible-looking
// value. A handle whose control unmounted throws on those calls; ctx.ref(id)
// returns null for it instead.
type RefHandle struct {
	slot *refSlot
}

// ID is the ref id the handle was mounted under: the node's "ref", or the IR
// node id when the node used a callback ref.
func (h *RefHandle) ID() string {
	if h == nil || h.slot == nil {
		return ""
	}
	return h.slot.id
}

// Mounted reports whether the control the handle names is still in the tree.
func (h *RefHandle) Mounted() bool {
	return h != nil && h.slot != nil && h.slot.mounted
}

// Focus gives the control the keyboard focus, as the web's element.focus does.
// A control that a frame has not built yet takes the focus in the frame that
// builds it; a control that is hidden keeps the request until it shows.
func (h *RefHandle) Focus() error {
	slot, err := h.mountedSlot()
	if err != nil {
		return err
	}
	if !slot.bound || slot.window == nil {
		// The frame registered the ref but built no control for it: display:none
		// or display:contents. There is nothing to focus, and saying so is
		// clearer than a silent no-op.
		return &Error{Code: CodeRefMissing, Path: slot.id, Detail: "the ref has no native control to focus in this frame"}
	}
	slot.handle.Focus(slot.window)
	return nil
}

// Blur takes the keyboard focus off the control. The focus clears in the next
// frame, where the runtime settles the desired-focus field every ref keeps.
//
// A ref is the only thing that can blur a native control: the ui package offers
// no imperative blur, so the runtime routes focus through the handle and blur
// through the element's desired-focus field (FocusBind), whose zero value is
// "no control of mine has the focus". The cost is that a ref'd control takes
// part in the focus system — a ref makes it focusable, as the web's focus() on
// a div does — and that blur() clears the window's focus rather than moving it
// to a neighbour.
func (h *RefHandle) Blur() error {
	slot, err := h.mountedSlot()
	if err != nil {
		return err
	}
	if !slot.focusBound {
		return &Error{Code: CodeRefMissing, Path: slot.id, Detail: "the ref has no native control to blur in this frame"}
	}
	slot.focus = 0
	slot.rt.requestFrame()
	return nil
}

// ScrollIntoView scrolls the containers around the control so that it shows, as
// the web's element.scrollIntoView does. block is "start", "center", "end" or
// "nearest" (the default, which scrolls as little as shows the control). The
// scroll happens in the next frame, because a native scroll request belongs to a
// frame's layout, and it is made once: a plugin that asks again scrolls again.
func (h *RefHandle) ScrollIntoView(block string) error {
	slot, err := h.mountedSlot()
	if err != nil {
		return err
	}
	if !slot.bound {
		return &Error{Code: CodeRefMissing, Path: slot.id, Detail: "the ref has no native control to scroll to in this frame"}
	}
	options, err := scrollIntoViewOptions(block)
	if err != nil {
		return &Error{Code: CodeRefUnsupported, Path: slot.id, Detail: err.Error()}
	}
	slot.scroll = &options
	slot.rt.requestFrame()
	return nil
}

// Rect reports the control's layout box in window DIPs, as the last committed
// frame laid it out, and whether the control has a box at all. The second result
// is false when the control is gone, hidden (display:none) or has no box
// (display:contents); ctx.ref's handle then reports rect() as null.
//
// This is not Element.getBoundingClientRect: it is the layout rectangle of a
// native control, so it carries no CSS transform and no web engine's
// border-box rounding. Its origin is the window's top left, the coordinates the
// ui package lays out in.
func (h *RefHandle) Rect() (RefRect, bool) {
	if h == nil || h.slot == nil || !h.slot.mounted || !h.slot.bound || h.slot.window == nil {
		return RefRect{}, false
	}
	box := h.slot.handle.Bounds(h.slot.window)
	return RefRect{X: box.X, Y: box.Y, Width: box.W, Height: box.H}, true
}

// mountedSlot is the slot the handle names, or the error its calls report once
// the control is gone.
func (h *RefHandle) mountedSlot() (*refSlot, error) {
	if h == nil || h.slot == nil {
		return nil, &Error{Code: CodeRefMissing, Detail: "ref handle is not bound to a control"}
	}
	if !h.slot.mounted {
		return nil, &Error{Code: CodeRefMissing, Path: h.slot.id, Detail: fmt.Sprintf("ref %q is not mounted", h.slot.id)}
	}
	return h.slot, nil
}

// refSlot is one mounted ref: the native control behind a handle, and the
// component state a mount or unmount callback has to run in.
type refSlot struct {
	rt *Runtime
	// tableKey is root+occurrence+raw id: the mounted table key. id stays the
	// public raw id (RefHandle.ID), which may repeat across occurrences.
	tableKey   string
	id         string
	instance   string
	definition string
	root       *rootLifecycle

	// callback is the hN handler a callback ref names, empty for a plain ref.
	callback string

	// The component scope of the frame that built the control, so a callback
	// ref runs where the element was rendered, with that ctx.props and list
	// item.
	component string
	props     map[string]any
	item      any
	index     int
	hasItem   bool

	// key and node name where the control was built, for diagnostics.
	key  string
	node string

	// handle is the ui identity of the control, bound in every frame that
	// builds it, and window the ui context it was built in.
	handle ui.Handle
	window *ui.Context

	// bound reports whether this frame built a control for the ref. A ref on a
	// display:none or display:contents node stays mounted without one.
	bound bool
	// focus is the element's desired-focus field: 1 while the plugin wants the
	// focus on the control, 0 when it does not. The ui package keeps it in step
	// with the actual focus, so blur() is a write of 0.
	focus      int
	focusBound bool
	// scroll is a scrollIntoView request waiting for the next build.
	scroll *ui.ScrollIntoViewOptions
	// build is the build pass the slot was last bound in: one ui build can open
	// several frames (slot content renders another component), and a ref id may
	// only be bound once in one of them.
	build uint64

	mounted bool
}

// nativeRefKeyProperty is the hidden member every native ref handle carries: the
// unique mounted slot key. DOM-like contains() compares it, because the public
// ref id repeats across component occurrences.
const nativeRefKeyProperty = "__npRefKey"

// occurrenceRefKey is the mounted-table key of one ref occurrence. The NUL keeps
// the occurrence and the raw id unambiguous (neither contains it).
func occurrenceRefKey(instance, id string) string {
	return instance + "\x00" + id
}

// refIdentity is the id and callback a node's ref fields name. Only an element
// node names a handle: a component node's "ref" is the component's name, so it
// must never become a handle id. A callback ref has no `ref` of its own, so its
// handle takes the IR node's id: the id the compiler puts in the callback's
// event.
func refIdentity(nodeID string, node *Node) (id, callback string) {
	if node.Kind != KindElement && !(node.Kind == KindComponent && primitiveRegistered(node.Ref)) {
		return "", ""
	}
	callback = strings.TrimSpace(node.RefCallback)
	if node.Kind == KindElement {
		id = strings.TrimSpace(node.Ref)
	}
	if id == "" && callback != "" {
		id = nodeID
	}
	return id, callback
}

// refSlotFor is the slot one ref id builds into: the mounted slot when the ref
// stayed mounted, so its ui identity and focus field survive the frame, else a
// fresh one.
func (r *Runtime) refSlotFor(tableKey, id, callback, instance, definition string, props map[string]any, binding *listBinding, root *rootLifecycle) *refSlot {
	r.mu.Lock()
	slot := r.refs[tableKey]
	r.mu.Unlock()
	if slot == nil {
		slot = &refSlot{rt: r, tableKey: tableKey, id: id, instance: instance, definition: definition, root: root}
	}
	slot.callback = callback
	slot.component = instance
	slot.props = props
	slot.item, slot.index = binding.itemValue(), binding.indexValue()
	slot.hasItem = binding != nil
	return slot
}

// settleRefs ends one outermost frame: the refs it built become the mounted
// table, refs that left it unmount, and the callback refs run in the order a
// commit runs them — the unmounted controls bottom-up, then the mounted ones in
// build order.
func (r *Runtime) settleRefs(frame *renderFrame) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	next := frame.refs
	root := frame.root
	// The mounted controls this root no longer builds are unmounted deepest
	// first: the previous frame built them parent before child. Only this
	// root's slots are pruned; a sibling render root owns its own refs.
	unmounted := make([]*refSlot, 0)
	order := make([]string, 0, len(r.refOrder))
	for i := len(r.refOrder) - 1; i >= 0; i-- {
		tableKey := r.refOrder[i]
		slot := r.refs[tableKey]
		if slot == nil || slot.root != root {
			continue
		}
		if _, stays := next[tableKey]; stays {
			continue
		}
		slot.mounted = false
		slot.bound = false
		delete(r.refs, tableKey)
		unmounted = append(unmounted, slot)
	}
	// Keep the old global order for slots that stayed, then append this pass's
	// mounts in build order.
	nextSet := make(map[string]bool, len(next))
	for tableKey := range next {
		nextSet[tableKey] = true
	}
	for _, tableKey := range r.refOrder {
		slot := r.refs[tableKey]
		if slot == nil || slot.root != root {
			order = append(order, tableKey)
			continue
		}
		if slot.mounted {
			order = append(order, tableKey)
		}
	}
	mounted := make([]*refSlot, 0)
	for _, tableKey := range frame.refOrder {
		slot := next[tableKey]
		if slot == nil {
			continue
		}
		if !nextSet[tableKey] {
			continue
		}
		nextSet[tableKey] = false
		if r.refs[tableKey] == slot {
			slot.mounted = true
			continue
		}
		r.refs[tableKey] = slot
		slot.mounted = true
		order = append(order, tableKey)
		mounted = append(mounted, slot)
	}
	r.refOrder = order
	r.mu.Unlock()
	for _, slot := range unmounted {
		r.runRefCallback(slot, false)
	}
	for _, slot := range mounted {
		r.runRefCallback(slot, true)
	}
}

// runRefCallback calls one callback ref, with ctx.ref already answering for the
// new state: mounted while its handler runs on mount, gone while it runs on
// unmount.
func (r *Runtime) runRefCallback(slot *refSlot, mounted bool) {
	handler := strings.TrimSpace(slot.callback)
	if handler == "" {
		return
	}
	r.mu.Lock()
	if r.closed || r.logic == nil {
		r.mu.Unlock()
		return
	}
	if r.dispatchLevel >= dispatchDepth {
		r.mu.Unlock()
		r.report(&Error{Code: CodeLogicCall, Path: handler, Detail: "ref callback nested too deeply"})
		return
	}
	r.dispatchLevel++
	logic := r.logic
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		r.dispatchLevel--
		r.mu.Unlock()
	}()
	_, err := logic.Call(handler, Call{
		Component: slot.instance, Definition: slot.definition, Props: slot.props,
		Item: slot.item, Index: slot.index, HasItem: slot.hasItem,
		RefEvent: &RefEvent{ID: slot.id, Mounted: mounted, Handle: &RefHandle{slot: slot}},
	})
	if err != nil {
		r.report(err)
	}
	r.requestFrame()
}

// Ref implements LogicAPI: it is what the logic module's ctx.ref(id) reads. A
// ref that is not mounted — never mounted, or unmounted — answers null.
func (r *Runtime) Ref(id string) *RefHandle {
	if r == nil {
		return nil
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	r.mu.Lock()
	frame := r.frame
	mounted := r.refs
	order := append([]string(nil), r.refOrder...)
	r.mu.Unlock()
	// A frame that is still building holds the refs it has already rebuilt, so a
	// handler in that frame reaches a control that stayed mounted. A ref that
	// mounts for the first time answers null here and becomes visible when the
	// frame settles, which is when its mount callback runs. Between frames the
	// settled table answers.
	var found *refSlot
	for f := frame; f != nil; f = f.parent {
		if slot := frameRefWithID(f, id); slot != nil {
			return &RefHandle{slot: slot}
		}
	}
	for _, tableKey := range order {
		slot := mounted[tableKey]
		if slot == nil || !slot.mounted || slot.id != id {
			continue
		}
		if found != nil {
			// The raw id names several occurrences: the public lookup is
			// ambiguous, and answering one of them would let A's handler touch
			// B's control.
			return nil
		}
		found = slot
	}
	if found != nil {
		return &RefHandle{slot: found}
	}
	return nil
}

// scopedRefLookup is the optional LogicAPI extension the engines use for
// ctx.ref: the runtime resolves the raw id inside the asking occurrence. It is
// optional so a host's or a test's LogicAPI keeps compiling without it.
type scopedRefLookup interface {
	refFor(instance, id string) *RefHandle
}

// refFor implements scopedRefLookup: the exact occurrence's ref when it is
// mounted, else nil. The frame still building answers first, for a callback that
// mounted earlier in the same pass.
func (r *Runtime) refFor(instance, id string) *RefHandle {
	if r == nil {
		return nil
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	tableKey := occurrenceRefKey(instance, id)
	r.mu.Lock()
	frame := r.frame
	slot, mounted := r.refs[tableKey]
	r.mu.Unlock()
	for f := frame; f != nil; f = f.parent {
		if candidate, ok := f.refs[tableKey]; ok && candidate.mounted {
			return &RefHandle{slot: candidate}
		}
	}
	if mounted && slot.mounted {
		return &RefHandle{slot: slot}
	}
	return nil
}

// frameRefWithID finds the one slot of a raw id in a building frame. A frame may
// hold the same raw id under several occurrences; that is ambiguous, so the
// public lookup answers nothing in that case.
func frameRefWithID(frame *renderFrame, id string) *refSlot {
	var found *refSlot
	for _, slot := range frame.refs {
		if slot == nil || slot.id != id || !slot.mounted {
			continue
		}
		if found != nil {
			return nil
		}
		found = slot
	}
	return found
}

// Refs lists the refs mounted after the last frame, in build order. A host's
// diagnostics panel and tests read it; the plugin's own code sees the same set
// through ctx.ref.
func (r *Runtime) Refs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	ids := make([]string, 0, len(r.refOrder))
	for _, tableKey := range r.refOrder {
		if slot := r.refs[tableKey]; slot != nil && slot.mounted {
			ids = append(ids, slot.id)
		}
	}
	return ids
}

// scrollIntoViewOptions maps the JS block option onto the ui package's
// alignment, the web's ScrollLogicalPosition names.
func scrollIntoViewOptions(block string) (ui.ScrollIntoViewOptions, error) {
	switch strings.ToLower(strings.TrimSpace(block)) {
	case "", "nearest":
		return ui.ScrollIntoViewOptions{Block: ui.ScrollNearest}, nil
	case "start":
		return ui.ScrollIntoViewOptions{Block: ui.ScrollStart}, nil
	case "center":
		return ui.ScrollIntoViewOptions{Block: ui.ScrollCenter}, nil
	case "end":
		return ui.ScrollIntoViewOptions{Block: ui.ScrollEnd}, nil
	}
	return ui.ScrollIntoViewOptions{}, fmt.Errorf("scrollIntoView block must be start, center, end or nearest, got %q", block)
}

// refKeepsTabStop says how a ref'd element takes part in the Tab order. A ref
// makes a control focusable (the ui package's handle and its focus bindings both
// do), so an element that is not a Tab stop on its own is taken out of the order
// again: a container with a ref is HTML's tabindex="-1", focusable by a click
// and by focus(), skipped by Tab. A button, a link and a text field keep stopping
// Tab where they did. A tag a primitive renders is left to the primitive, which
// builds its control with its own focus flags.
func refKeepsTabStop(tag string) (tabStop, known bool) {
	switch tag {
	case "button", "input", "a":
		return true, true
	case "div", "span", "label", "ul", "li", "p", "h1", "h2", "h3", "svg", "path", "use":
		return false, true
	}
	return false, false
}
