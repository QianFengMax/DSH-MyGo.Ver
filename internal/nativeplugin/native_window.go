package nativeplugin

import (
	"fmt"
	"time"

	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
)

// nativeDocument belongs to one logic VM. The existing window observer delivers
// native input here; a plugin never installs a second application observer.
type nativeDocument struct {
	vm                              *goja.Runtime
	host                            *gojaHost
	document, window, nodePrototype *goja.Object
	owner                           string
	listeners                       []*nativeDOMListener
	active                          goja.Value
	pointer                         string
	captureStopped                  bool
	captureKind                     ui.InputKind
	captureKey                      ui.Key
	now                             time.Time
	frameWindow                     *ui.Context
	timerNext                       int64
	timerEntries                    map[int64]*nativeDOMTimer
}
type nativeDOMListener struct {
	target, event, owner string
	window               *ui.Context
	value                goja.Value
	call                 goja.Callable
	capture              bool
}

func (h *gojaHost) installNativeDocument(vm *goja.Runtime) error {
	constructor, err := vm.RunString("(function NativeNode(){})")
	if err != nil {
		return err
	}
	prototype := constructor.ToObject(vm).Get("prototype").ToObject(vm)
	_ = vm.Set("Node", constructor)
	_ = vm.Set("Element", constructor)
	_ = vm.Set("HTMLElement", constructor)
	doc := vm.NewObject()
	_ = doc.SetPrototype(prototype)
	window := vm.NewObject()
	if existing := vm.Get("window"); existing != nil && !goja.IsUndefined(existing) && !goja.IsNull(existing) {
		window = existing.ToObject(vm)
	}
	dom := &nativeDocument{vm: vm, host: h, document: doc, window: window, nodePrototype: prototype, active: goja.Null(), pointer: "mouse"}
	dom.timerEntries = make(map[int64]*nativeDOMTimer)
	vm.SetTimeSource(func() time.Time {
		if !dom.now.IsZero() {
			return dom.now
		}
		return time.Now()
	})
	h.nativeDOM = dom
	for name, target := range map[string]*goja.Object{"document": doc, "window": window} {
		name, target := name, target
		_ = target.Set("addEventListener", func(call goja.FunctionCall) goja.Value { return dom.addListener(name, call) })
		_ = target.Set("removeEventListener", func(call goja.FunctionCall) goja.Value { return dom.removeListener(name, call) })
	}
	root := vm.NewObject()
	_ = root.SetPrototype(prototype)
	_ = root.Set("ownerDocument", doc)
	_ = doc.Set("documentElement", root)
	_ = doc.Set("body", root)
	_ = doc.Set("activeElement", goja.Null())
	_ = doc.Set("visibilityState", "visible")
	dom.installPluginStyles()
	_ = doc.Set("defaultView", window)
	_ = window.Set("document", doc)
	_ = window.Set("window", window)
	globalSet, globalClear := vm.Get("setTimeout"), vm.Get("clearTimeout")
	globalSetCall, _ := goja.AssertFunction(globalSet)
	globalClearCall, _ := goja.AssertFunction(globalClear)
	_ = vm.Set("setTimeout", func(call goja.FunctionCall) goja.Value {
		if dom.frameWindow != nil && dom.owner != "" {
			return dom.setWindowTimeout(call)
		}
		value, err := globalSetCall(goja.Undefined(), call.Arguments...)
		if err != nil {
			panic(err)
		}
		return value
	})
	_ = vm.Set("clearTimeout", func(call goja.FunctionCall) goja.Value {
		id := call.Argument(0).ToInteger()
		if _, exists := dom.timerEntries[id]; exists {
			delete(dom.timerEntries, id)
			return goja.Undefined()
		}
		value, err := globalClearCall(goja.Undefined(), call.Arguments...)
		if err != nil {
			panic(err)
		}
		return value
	})
	_ = window.Set("setTimeout", dom.setWindowTimeout)
	_ = window.Set("clearTimeout", func(id int64) { delete(dom.timerEntries, id) })
	_ = window.Set("matchMedia", func(query string) map[string]any {
		if query != "(any-hover: hover)" {
			panic(vm.NewTypeError("unsupported native media query %q", query))
		}
		return map[string]any{"matches": dom.pointer != "touch", "media": query}
	})
	_ = vm.Set("document", doc)
	_ = vm.Set("window", window)
	return nil
}

func (dom *nativeDocument) addListener(target string, call goja.FunctionCall) goja.Value {
	callback, ok := goja.AssertFunction(call.Argument(1))
	if !ok {
		panic(dom.vm.NewTypeError("native event listener must be a function"))
	}
	event := call.Argument(0).String()
	switch event {
	case "keydown", "keyup", "focusin", "pointerdown", "blur", "compositionstart", "compositionend", "visibilitychange":
	default:
		panic(dom.vm.NewTypeError("unsupported native document event %q", event))
	}
	capture := call.Argument(2).ToBoolean()
	var window *ui.Context
	if runtime, ok := dom.host.api.(*Runtime); ok {
		for _, slot := range runtime.nativeEventRefs(nil, dom.owner) {
			if window != nil && window != slot.window {
				panic(dom.vm.NewTypeError("native listener owner is mounted in several windows"))
			}
			window = slot.window
		}
	}
	if window == nil {
		panic(dom.vm.NewTypeError("native listener owner has no mounted control"))
	}
	for _, listener := range dom.listeners {
		if listener.target == target && listener.event == event && listener.capture == capture && listener.value.StrictEquals(call.Argument(1)) {
			return goja.Undefined()
		}
	}
	dom.listeners = append(dom.listeners, &nativeDOMListener{target: target, event: event, owner: dom.owner, window: window, value: call.Argument(1), call: callback, capture: capture})
	return goja.Undefined()
}

func (dom *nativeDocument) removeListener(target string, call goja.FunctionCall) goja.Value {
	event, capture := call.Argument(0).String(), call.Argument(2).ToBoolean()
	for i := len(dom.listeners) - 1; i >= 0; i-- {
		listener := dom.listeners[i]
		if listener.target == target && listener.event == event && listener.capture == capture && listener.value.StrictEquals(call.Argument(1)) {
			dom.listeners = append(dom.listeners[:i], dom.listeners[i+1:]...)
		}
	}
	return goja.Undefined()
}

func (r *Runtime) nativeEventRefs(c *ui.Context, owner string) []*refSlot {
	r.mu.Lock()
	defer r.mu.Unlock()
	slots := make([]*refSlot, 0, len(r.refs))
	for _, slot := range r.refs {
		if !slot.mounted || !slot.bound || slot.window == nil || owner != "" && slot.component != owner || c != nil && slot.window != c {
			continue
		}
		if slot.window.Valid() {
			if !slot.window.Resolve(slot.handle).Valid() {
				continue
			}
		} else {
			// Element values expire after a build. Input callbacks query the
			// committed Handle, scoped to this exact stable window context.
			bounds := slot.handle.Bounds(slot.window)
			if bounds.W <= 0 || bounds.H <= 0 {
				continue
			}
		}
		slots = append(slots, slot)
	}
	return slots
}

func (dom *nativeDocument) node(id string) *goja.Object {
	node := dom.vm.NewObject()
	_ = node.SetPrototype(dom.nodePrototype)
	_ = node.Set("id", id)
	_ = node.Set("ownerDocument", dom.document)
	return node
}

func (dom *nativeDocument) inputTarget(r *Runtime, c *ui.Context, input ui.InputEvent) goja.Value {
	var best *refSlot
	var area float32
	for _, slot := range r.nativeEventRefs(c, "") {
		if input.Kind == ui.InputPointerDown {
			box := slot.handle.Bounds(c)
			if input.X < box.X || input.Y < box.Y || input.X >= box.X+box.W || input.Y >= box.Y+box.H {
				continue
			}
			candidate := box.W * box.H
			if best == nil || candidate < area {
				best, area = slot, candidate
			}
		} else {
			if slot.handle.Focused(c) {
				best = slot
				break
			}
			if slot.handle.FocusWithin(c) {
				box := slot.handle.Bounds(c)
				candidate := box.W * box.H
				if best == nil || candidate < area {
					best, area = slot, candidate
				}
			}
		}
	}
	if best != nil {
		return refHandleValue(dom.vm, &RefHandle{slot: best})
	}
	return dom.node(fmt.Sprintf("native-outside-%d", input.FocusID))
}

// ObserveWindowInput is called by the application's existing observer, after
// local native handlers. It returns whether original plugin listeners prevent
// the input's default action; a consumed event must still be sent to siblings.
func (r *Runtime) ObserveWindowInput(c *ui.Context, input ui.InputEvent, prevented bool) bool {
	r.mu.Lock()
	logic := r.logic
	closed := r.closed
	r.mu.Unlock()
	host, ok := logic.(*gojaHost)
	if !ok || closed {
		return false
	}
	return host.observeNativeWindowInput(r, c, input, prevented, false)
}

// CaptureWindowInput fans out the original document capture listeners before
// local native controls and shortcut claims through the existing host capture.
func (r *Runtime) CaptureWindowInput(c *ui.Context, input ui.InputEvent, prevented bool) bool {
	r.mu.Lock()
	logic, closed := r.logic, r.closed
	r.mu.Unlock()
	host, ok := logic.(*gojaHost)
	if !ok || closed {
		return false
	}
	return host.observeNativeWindowInput(r, c, input, prevented, true)
}

func (h *gojaHost) observeNativeWindowInput(r *Runtime, c *ui.Context, input ui.InputEvent, prevented bool, capture bool) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || !h.started || h.nativeDOM == nil {
		return false
	}
	dom, vm := h.nativeDOM, h.vm
	if !input.Time.IsZero() {
		dom.now = input.Time
	}
	if capture {
		dom.captureStopped = false
		dom.captureKind = input.Kind
		dom.captureKey = input.Key
	}
	leave := h.enterVMExecution()
	defer leave()
	defer endCommandVMJob(vm)
	if h.timeout > 0 {
		timer := time.AfterFunc(h.timeout, func() { vm.Interrupt("native event listener timed out") })
		defer timer.Stop()
		defer vm.ClearInterrupt()
	}
	target := dom.inputTarget(r, c, input)
	previous := dom.active
	if input.Kind != ui.InputPointerDown {
		dom.active = target
		_ = dom.document.Set("activeElement", target)
	}
	_ = dom.window.Set("innerWidth", func() float32 { w, _ := c.Size(); return w }())
	_ = dom.window.Set("innerHeight", func() float32 { _, v := c.Size(); return v }())
	event := vm.NewObject()
	_ = event.Set("target", target)
	_ = event.Set("currentTarget", dom.document)
	_ = event.Set("relatedTarget", previous)
	_ = event.Set("defaultPrevented", prevented)
	_ = event.Set("preventDefault", func() { _ = event.Set("defaultPrevented", true) })
	stopped, immediate := false, false
	_ = event.Set("stopPropagation", func() { stopped = true })
	_ = event.Set("stopImmediatePropagation", func() { stopped, immediate = true, true })
	key := ""
	for _, watched := range watchedKeys {
		if watched.key == input.Key {
			key = watched.name
			break
		}
	}
	_ = event.Set("key", key)
	_ = event.Set("repeat", input.Repeat)
	_ = event.Set("isComposing", input.Composing)
	_ = event.Set("keyCode", 0)
	_ = event.Set("ctrlKey", input.Mods&ui.Ctrl != 0)
	_ = event.Set("altKey", input.Mods&ui.Alt != 0)
	_ = event.Set("metaKey", input.Mods&ui.Super != 0)
	_ = event.Set("shiftKey", input.Mods&ui.Shift != 0)
	_ = event.Set("clientX", input.X)
	_ = event.Set("clientY", input.Y)
	switch input.Pointer {
	case ui.PointerTouch:
		dom.pointer = "touch"
	case ui.PointerPen:
		dom.pointer = "pen"
	default:
		if input.Kind == ui.InputPointerDown {
			dom.pointer = "mouse"
		}
	}
	_ = event.Set("pointerType", dom.pointer)
	targetName, eventName := "document", ""
	switch input.Kind {
	case ui.InputKeyDown:
		eventName = "keydown"
	case ui.InputKeyUp:
		eventName = "keyup"
	case ui.InputPointerDown:
		eventName = "pointerdown"
	case ui.InputFocusChanged:
		eventName = "focusin"
	case ui.InputBlur:
		targetName, eventName = "window", "blur"
	case ui.InputCompose:
		if input.Text == "" {
			eventName = "compositionend"
		} else {
			eventName = "compositionstart"
		}
	}
	if eventName == "" {
		return false
	}
	_ = event.Set("type", eventName)
	// A copy permits a listener's cleanup to unregister itself while it runs.
	listeners := append([]*nativeDOMListener(nil), dom.listeners...)
	for _, listener := range listeners {
		// Native pointer and focus-change reset notifications have no earlier
		// keyboard capture hook. They dispatch their document listeners once here.
		notification := input.Kind == ui.InputPointerDown || input.Kind == ui.InputFocusChanged
		if capture && notification {
			continue
		}
		if !notification && listener.capture != capture {
			continue
		}
		if !capture && !notification && dom.captureStopped && dom.captureKind == input.Kind && dom.captureKey == input.Key {
			continue
		}
		if listener.target != targetName || listener.event != eventName || listener.window != c || len(r.nativeEventRefs(c, listener.owner)) == 0 {
			continue
		}
		present := false
		for _, current := range dom.listeners {
			if current == listener {
				present = true
				break
			}
		}
		if !present {
			continue
		}
		dom.owner = listener.owner
		receiver := dom.document
		if targetName == "window" {
			receiver = dom.window
		}
		_ = event.Set("currentTarget", receiver)
		if _, err := listener.call(receiver, event); err != nil {
			r.report(&Error{Code: CodeLogicCall, Path: "native." + eventName, Detail: describeJSError(err)})
		}
		// DOM stopPropagation preserves other capture listeners on this document.
		if immediate {
			break
		}
	}
	if capture {
		dom.captureStopped = stopped
	}
	return !prevented && (event.Get("defaultPrevented").ToBoolean() || capture && stopped)
}
