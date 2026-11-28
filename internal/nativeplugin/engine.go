package nativeplugin

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dop251/goja"
)

// LogicAPI is the host surface a logic module reaches through its ctx object.
// The runtime implements it; LogicHost implementations translate between it and
// the JS object they hand to the module, so a plugin's logic does not depend on
// which engine runs it.
type LogicAPI interface {
	// State reads hook slot state of one component instance.
	State(component string, slot int) (any, error)
	// SetState writes hook slot state and schedules the next frame.
	SetState(component string, slot int, value any) error
	// Local reads one render-local cell, creating it from init (when hasInit)
	// or the hook's JSON init the first time this render asks for it.
	Local(component string, slot int, init any, hasInit bool) (any, error)
	// SetLocal writes one render-local cell. It does not schedule a frame: the
	// cell only lives for the render in flight.
	SetLocal(component string, slot int, value any) error
	// SetStyle records a dynamic style for one IR node, as ctx.setStyle.
	SetStyle(node string, style any) error
	// Translate maps static UI copy through the host's locale tables.
	Translate(text string) string
	// OpenURL opens a link in the system browser.
	OpenURL(url string) error
	ReadClipboard() string
	WriteClipboard(text string)
	// HostCall reaches an existing internal/dsh protocol method.
	HostCall(method string, payload any) (any, error)
	Now() time.Time
	Log(message string)
	// SlotNames is what ctx.slots reports to the plugin.
	SlotNames() []string
	// Ref returns the handle of a mounted ref id, or nil when nothing is
	// mounted under that name: ctx.ref(id) (see ref.go).
	Ref(id string) *RefHandle
}

// HostCallWaker is the runtime side of an asynchronous host call: the engine
// calls it once a result is queued, so the runtime can schedule the frame that
// resolves the promise. It is implemented by *Runtime and called from the host
// call's goroutine, so it must be safe off the UI thread.
type HostCallWaker interface {
	WakeHostCall()
}

// HostCallPump is what a LogicHost with promise-returning ctx.hostCall exposes.
// The runtime pumps once at the start of every frame: that is the only place a
// pending result resolves, so a plugin's .then/await callback runs on the UI
// thread and its setState shows up in the frame being built.
type HostCallPump interface {
	// PumpHostCalls resolves every host call that finished since the last pump.
	PumpHostCalls()
	// PendingHostCalls is how many host calls are still running.
	PendingHostCalls() int
}

// Call is one logic invocation: the component whose handler runs, the event or
// list binding, and the owner props visible as ctx.props.
type Call struct {
	// Component is the component occurrence that owns the hooks: a plain
	// component name for a single legacy render, or an occurrence key for a
	// nested/slot instance. Definition names the IR component whose Hooks
	// declare those slots, so an occurrence never has to parse its key.
	Component  string
	Definition string
	// EffectDependencies requests a VM-owned array snapshot for Object.is checks.
	EffectDependencies bool `json:"-"`
	Event              any
	// EventName is the event's IR name ("onChange", "onDone"). A compiled
	// handler takes it as its second argument and the event object as its third,
	// so a handler can tell which event reached it. Expressions and effects
	// leave it empty.
	EventName string
	Props     map[string]any
	Item      any
	Index     int
	HasItem   bool
	// Effect names the cleanup key when the invocation is an effect body.
	Effect string
	// RefEvent is set when a callback ref runs: the handler receives it as its
	// event, with the handle under event.ref.
	RefEvent *RefEvent
	// Selector passes the render-site props bag and retains the elected VM value.
	Selector bool
}

// RefEvent is what one callback ref receives: which ref mounted or unmounted,
// and the handle itself. The engines hand the handle over as event.ref, the
// contract's "ev.ref is the handle"; event.refId carries the same id as a
// string so a handler can log it without touching the handle.
type RefEvent struct {
	ID      string
	Mounted bool
	Handle  *RefHandle
}

// LogicHost runs a plugin's logic module.
type LogicHost interface {
	// Start loads the module source and makes it ready for Call.
	Start(source []byte, api LogicAPI) error
	// Call passes the built ctx, or the owner props bag for a chain Selector.
	Call(fn string, call Call) (any, error)
	// RunCleanup runs the cleanup an effect registered with ctx.onCleanup.
	RunCleanup(key string) error
	// Name identifies the engine in reports.
	Name() string
	Close() error
}

// SlotApplier is the optional LogicHost capability behind the compiler's
// __np.apply(ctx) contract. The module's apply runs with a minimal ctx whose
// slots.register(options, component) records registrations into ctx.__slots;
// Apply reads that array back as SlotDecls. A module without apply returns no
// registrations, which leaves ir.slots as the fallback. A LogicHost that does
// not implement this interface simply never runs apply.
type SlotApplier interface {
	Apply() ([]SlotDecl, error)
}

// SlotOptionApplier is the optional LogicHost capability behind the dispatch
// options of an apply replay: the key, id, priority, select, children, store and
// locale members of the ctx.slots.register calls the last Apply collected.
// Apply keeps returning the SlotDecl identity, so an engine that predates this
// interface still registers its slots (without the kind-shaped options).
type SlotOptionApplier interface {
	AppliedOptions() []SlotOption
}

// GojaOptions tunes the in-process engine.
type GojaOptions struct {
	// Timeout interrupts one logic call that runs longer. Zero waits forever.
	Timeout time.Duration
	// SyncHostCalls keeps ctx.hostCall blocking, the behavior before promises:
	// the handler waits for the host and the frame that dispatched it waits too.
	// The default is asynchronous: ctx.hostCall returns a Promise immediately and
	// the host work runs on its own goroutine.
	SyncHostCalls bool
	// Preload installs the shell's preload globals (window.__DSH_* and the same
	// names on globalThis) before the logic module runs.
	Preload map[string]any
}

// NewGojaHost returns the in-process goja engine. It is the runtime's default:
// the plugin logic runs in the same process, so a handler's state change is
// visible to the very next frame without any IPC.
func NewGojaHost(options GojaOptions) LogicHost {
	return &gojaHost{
		timeout:       options.Timeout,
		syncHostCalls: options.SyncHostCalls,
		preload:       options.Preload,
		cleanups:      make(map[string]goja.Callable),
		closedCh:      make(chan struct{}),
	}
}

// hostCallResult is one finished host call waiting for the frame that resolves
// its promise.
type hostCallResult struct {
	completion func()
	resolve    func(any) error
	reject     func(any) error
	value      any
	err        error
}

type gojaHost struct {
	mu       sync.Mutex
	vm       *goja.Runtime
	api      LogicAPI
	timeout  time.Duration
	cleanups map[string]goja.Callable
	closed   bool
	started  bool
	// syncHostCalls keeps ctx.hostCall blocking; otherwise it returns a Promise.
	syncHostCalls bool
	// preload is the shell's preload globals, installed on window and globalThis.
	preload map[string]any
	// hostCalls carries finished host calls from the call's goroutine to the
	// next frame. pending counts the ones still running.
	completionMu     sync.Mutex
	hostCalls        []hostCallResult
	closedCh         chan struct{}
	pending          int32
	sessions         *sessionsVM
	serviceBindings  map[any]*ServiceBinding
	ownerProjections map[string]*nativeOwnerProjection
	commandActions   map[string]map[string]goja.Callable
	applyEffects     []goja.Callable
	replaySlots      []*slotReplayRegistration
	commandUI        *commandUIVM
	menuUI           *menuUIVM
	timers           *vmTimers
	nativeDOM        *nativeDocument
	localeUI         *localeUIVM
	// appliedOptions is the dispatch option set of the last apply replay.
	appliedOptions []SlotOption
	// commandCopy holds the function-valued copy members of the client commands
	// the apply body registered, keyed by command name and member (label,
	// description, available). The runtime re-evaluates them on every candidate
	// pass, so the panel follows the active locale (command_wiring.go).
	commandCopy map[string]map[string]goja.Callable
	// executing reports activity; only the active pinned vmOwnerThread grants
	// permission to reenter this VM without taking its mutex again.
	executing     atomic.Bool
	vmOwnerThread atomic.Uint64
}

func (h *gojaHost) Name() string { return "goja" }

func (h *gojaHost) Start(source []byte, api LogicAPI) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	leaveVM := h.enterVMExecution()
	defer leaveVM()
	if h.closed {
		return errors.New("nativeplugin: goja host is closed")
	}
	vm := goja.New()
	defer endCommandVMJob(vm)
	// Struct fields reach JS by their json tag, so an Event reads as ev.value
	// and ev.key exactly as the compiler's handlers expect.
	vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))
	if err := installSessionsAbort(vm); err != nil {
		return err
	}
	h.api = api
	if err := h.installTimers(vm); err != nil {
		return err
	}
	startSucceeded := false
	defer func() {
		if !startSucceeded {
			h.closeTimers()
		}
	}()
	if err := h.installNativeFetch(vm); err != nil {
		return err
	}
	// A rejected promise nobody handled is a plugin error, not a silent no-op:
	// an async handler that forgets a catch must still reach the plugin panel.
	vm.SetPromiseRejectionTracker(func(promise *goja.Promise, operation goja.PromiseRejectionOperation) {
		if operation != goja.PromiseRejectionReject || api == nil {
			return
		}
		reason := "unhandled promise rejection"
		if result := promise.Result(); result != nil && !goja.IsUndefined(result) {
			reason += ": " + result.String()
		}
		api.Log(reason)
	})
	console := vm.NewObject()
	logFn := func(call goja.FunctionCall) goja.Value {
		if api != nil && len(call.Arguments) > 0 {
			api.Log(call.Arguments[0].String())
		}
		return goja.Undefined()
	}
	_ = console.Set("log", logFn)
	_ = console.Set("warn", logFn)
	_ = console.Set("error", logFn)
	_ = vm.Set("console", console)
	if len(h.preload) > 0 {
		window := vm.NewObject()
		for name, value := range h.preload {
			var installed goja.Value
			if name == "__DSH_BOOT_READY__" {
				installed, _ = vm.RunString("Promise.resolve(true)")
			} else {
				installed = vm.ToValue(value)
			}
			_ = window.Set(name, installed)
			_ = vm.Set(name, installed)
		}
		_ = vm.Set("window", window)
	}
	if err := h.installNativeDocument(vm); err != nil {
		return err
	}
	h.vm = vm
	if _, err := vm.RunScript("logic.js", string(source)); err != nil {
		h.vm = nil
		return &Error{Code: CodeLogicLoad, Path: "logic.js", Detail: describeJSError(err)}
	}
	root := vm.Get("__np")
	if root == nil || goja.IsUndefined(root) || goja.IsNull(root) {
		h.vm = nil
		return &Error{Code: CodeLogicLoad, Path: "logic.js", Detail: "__np is not defined"}
	}
	h.started = true
	startSucceeded = true
	return nil
}

func (h *gojaHost) lookup(fn string) (goja.Callable, error) {
	vm := h.vm
	root := vm.Get("__np")
	if root == nil || goja.IsUndefined(root) {
		return nil, &Error{Code: CodeLogicCall, Path: fn, Detail: "__np is not defined"}
	}
	object := root.ToObject(vm)
	candidates := []func() goja.Value{
		func() goja.Value { return object.Get(fn) },
		func() goja.Value { return groupFunction(vm, object, "on", fn) },
		func() goja.Value { return groupFunction(vm, object, "expr", fn) },
		func() goja.Value { return groupFunction(vm, object, "list", fn) },
	}
	for _, candidate := range candidates {
		value := candidate()
		if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
			continue
		}
		if callable, ok := goja.AssertFunction(value); ok {
			return callable, nil
		}
	}
	return nil, &Error{Code: CodeLogicCall, Path: fn, Detail: "no logic function with this id"}
}

func groupFunction(vm *goja.Runtime, root *goja.Object, group, fn string) goja.Value {
	groupValue := root.Get(group)
	if groupValue == nil || goja.IsUndefined(groupValue) {
		return nil
	}
	return groupValue.ToObject(vm).Get(fn)
}

func (h *gojaHost) Call(fn string, call Call) (result any, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	leaveVM := h.enterVMExecution()
	defer leaveVM()
	if h.closed || !h.started {
		return nil, &Error{Code: CodeLogicCall, Path: fn, Detail: "logic host is not running"}
	}
	vm := h.vm
	defer endCommandVMJob(vm)
	callable, lookupErr := h.lookup(fn)
	if lookupErr != nil {
		return nil, lookupErr
	}
	if h.timeout > 0 {
		timer := time.AfterFunc(h.timeout, func() {
			vm.Interrupt(&Error{Code: CodeLogicTimeout, Path: fn, Detail: "logic call exceeded " + h.timeout.String()})
		})
		defer timer.Stop()
		defer vm.ClearInterrupt()
	}
	h.executing.Store(true)
	defer h.executing.Store(false)
	if h.nativeDOM != nil {
		h.nativeDOM.owner = call.Component
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = &Error{Code: CodeLogicPanic, Path: fn, Detail: fmt.Sprint(recovered)}
		}
	}()
	if call.Selector {
		value, callErr := callable(goja.Undefined(), h.selectorPropsValue(call.Props))
		if callErr != nil {
			return nil, &Error{Code: CodeLogicCall, Path: fn, Detail: describeJSError(callErr)}
		}
		return value, nil
	}
	ctx := h.buildContext(call)
	// Compiled handlers take (ctx, eventName, event) and their first line turns
	// a string second argument into the third one. A call that carries no event
	// name (an expression, an effect, or a direct Call from a test) keeps the
	// two-argument form (ctx, event). A callback ref is called as (ctx, event)
	// with the ref event, as the compiler emits it.
	var event goja.Value = goja.Undefined()
	if call.RefEvent != nil {
		event = refEventValue(vm, call.RefEvent)
	} else if native, ok := call.Event.(Event); ok {
		event = nativeControlEventValue(vm, native)
	} else if call.Event != nil {
		event = vm.ToValue(call.Event)
	}
	args := []goja.Value{ctx}
	if call.EventName != "" {
		args = append(args, vm.ToValue(call.EventName), event)
	} else if call.RefEvent != nil || call.Event != nil {
		args = append(args, event)
	}
	value, callErr := callable(goja.Undefined(), args...)
	if callErr != nil {
		return nil, &Error{Code: CodeLogicCall, Path: fn, Detail: describeJSError(callErr)}
	}
	if call.EffectDependencies {
		return evaluatedDependencies(vm, value)
	}
	return exportValue(value), nil
}

// Apply runs the module's __np.apply(ctx), the compiler's slot-registration
// replay. The ctx is minimal: slots.register(options, component) appends the
// registration to ctx.__slots, and Apply reads that array back. A module
// without apply has no registrations (nil, nil), so ir.slots stays the source.
// A throw is an error with no registrations, matching the sidecar engine; the
// runtime reports it and keeps ir.slots.
func (h *gojaHost) Apply() (declarations []SlotDecl, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	leaveVM := h.enterVMExecution()
	defer leaveVM()
	defer endCommandVMJob(h.vm)
	if h.closed || !h.started {
		return nil, &Error{Code: CodeLogicCall, Path: "apply", Detail: "logic host is not running"}
	}
	h.appliedOptions = nil
	// Copy members are bound by the replay that runs below; a replay that drops
	// a command drops its copy with it.
	h.executing.Store(true)
	defer h.executing.Store(false)
	if effectErr := h.disposeApplyEffects(); effectErr != nil {
		return nil, effectErr
	}
	h.replaySlots = nil
	h.commandCopy = nil
	if h.commandUI != nil {
		h.commandUI.dispose()
		h.commandUI = nil
	}
	if h.localeUI != nil {
		h.localeUI.dispose()
		h.localeUI = nil
	}
	if h.menuUI != nil {
		h.menuUI.dispose()
		h.menuUI = nil
	}
	h.commandActions = nil
	vm := h.vm
	callable, lookupErr := h.applyFunction()
	if lookupErr != nil {
		return nil, lookupErr
	}
	if callable == nil {
		return nil, nil
	}
	if h.timeout > 0 {
		timer := time.AfterFunc(h.timeout, func() {
			vm.Interrupt(&Error{Code: CodeLogicTimeout, Path: "apply", Detail: "logic call exceeded " + h.timeout.String()})
		})
		defer timer.Stop()
		defer vm.ClearInterrupt()
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			declarations = nil
			// A Go panic inside a host face is a runtime bug: keep the stack in
			// the diagnostic so the plugin panel (and the tests) name the frame.
			err = &Error{Code: CodeLogicPanic, Path: "apply", Detail: fmt.Sprint(recovered) + "\n" + panicStack()}
		}
		if err != nil {
			err = errors.Join(err, h.disposeApplyEffects())
		}
	}()
	ctx := vm.NewObject()
	_ = ctx.Set("log", func(message any) { h.api.Log(fmt.Sprint(message)) })
	if effectErr := h.installApplyEffects(ctx); effectErr != nil {
		return nil, effectErr
	}
	slots := vm.NewObject()
	collected := vm.NewArray()
	_ = slots.Set("register", func(call goja.FunctionCall) goja.Value {
		var releaseStore func()
		if runtime, ok := h.api.(*Runtime); ok {
			call, releaseStore = runtime.prepareStoreRegistration(vm, call)
			call, releaseStore = h.prepareSlotOwnerRegistration(vm, call, releaseStore)
		}
		retained := false
		defer func() {
			if !retained && releaseStore != nil {
				releaseStore()
			}
		}()
		// The same face serves both phases: during the replay the registration
		// joins ctx.__slots for the load pipeline, and after it — a deferred
		// ctx.slots.inject callback, or any later registration — it seats
		// live. One face, so a plugin cannot tell the phases apart.
		if runtime, ok := h.api.(*Runtime); ok && !runtime.applyingNow() {
			entry := collectSlotEntry(vm, call)
			declarations, options, err := slotRegistrationsFromValue([]any{exportValue(entry)})
			if err != nil {
				panic(vm.NewGoError(err))
			}
			if len(declarations) == 0 || len(options) == 0 {
				return goja.Undefined()
			}
			dispose, err := runtime.seatLive(declarations[len(declarations)-1], options[len(options)-1])
			if err != nil {
				panic(vm.NewGoError(err))
			}
			// The official ctx.slots.register returns its disposer; a deferred
			// inject callback returns that disposer so a declaration collapse
			// rolls the contribution back.
			retained = true
			return vm.ToValue(func(goja.FunctionCall) goja.Value {
				if dispose != nil {
					dispose()
				}
				if releaseStore != nil {
					releaseStore()
				}
				return goja.Undefined()
			})
		}
		disposer := h.collectSlotRegistration(vm, collected, call, releaseStore)
		retained = true
		return disposer
	})
	// The apply-world faces: the rest of the official ctx.slots, the command
	// registry, the store declaration and the service declaration. A LogicAPI
	// that is not this package's Runtime (a test double) keeps the minimal ctx.
	if runtime, ok := h.api.(*Runtime); ok {
		runtime.installApplyFaces(vm, ctx, slots, h)
	}
	_ = ctx.Set("slots", slots)
	_ = ctx.Set("__slots", collected)
	_, applyErr := callable(goja.Undefined(), ctx)
	if applyErr != nil {
		return nil, &Error{Code: CodeLogicCall, Path: "apply", Detail: describeJSError(applyErr)}
	}
	declarations, options, parseErr := slotRegistrationsFromValue(exportValue(ctx.Get("__slots")))
	h.appliedOptions = options
	return declarations, parseErr
}

// AppliedOptions reports the dispatch options of the registrations the last
// Apply replay collected, in registration order (SlotOptionApplier).
func (h *gojaHost) AppliedOptions() []SlotOption {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]SlotOption(nil), h.appliedOptions...)
}

// flight runs fn against the module: inline when a logic call is already
// executing on this stack (a handler or an apply body reaching into the engine
// again), otherwise under the host lock. It is the only way work that arrives
// after apply may touch the VM — a deferred ctx.slots.inject callback and the
// live command copy both run through it — and goja is not goroutine-safe, so the
// lock-taking path is the normal one.
func (h *gojaHost) flight(fn func() error) error {
	if h.ownsVMExecution() {
		// The engine is already inside one of its own calls: the lock is held by
		// this stack, and taking it again would deadlock the module.
		return fn()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	leaveVM := h.enterVMExecution()
	defer leaveVM()
	if h.closed || !h.started {
		return &Error{Code: CodeLogicCall, Path: "flight", Detail: "logic host is not running"}
	}
	h.executing.Store(true)
	defer h.executing.Store(false)
	defer endCommandVMJob(h.vm)
	return fn()
}

// bindCommandCopy records one function-valued copy member the apply body
// registered. The caller holds the host lock (binding happens inside apply), so
// this must not take it again.
func (h *gojaHost) bindCommandCopy(name, member string, callable goja.Callable) {
	if h.commandCopy == nil {
		h.commandCopy = make(map[string]map[string]goja.Callable)
	}
	members, ok := h.commandCopy[name]
	if !ok {
		members = make(map[string]goja.Callable)
		h.commandCopy[name] = members
	}
	members[member] = callable
}

// commandCopyValue re-evaluates one function-valued copy member of one command
// contribution: the official contract reads label()/description()/available()
// on every candidate pass, so a locale switch reaches the next menu open
// without re-registration. The second result is false when the contribution
// declared no function for that member. A candidate pass reached from inside a
// logic call (a component body asking ctx.commandUi.names) runs inline, because
// the engine already holds its own lock there.
func (h *gojaHost) commandCopyValue(name, member string, args ...any) (any, bool, error) {
	if h.ownsVMExecution() {
		return h.commandCopyValueInline(name, member, args...)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	leaveVM := h.enterVMExecution()
	defer leaveVM()
	h.executing.Store(true)
	defer h.executing.Store(false)
	defer endCommandVMJob(h.vm)
	return h.commandCopyValueInline(name, member, args...)
}

// commandCopyValueInline is commandCopyValue's body: the caller guarantees the
// engine lock is held.
func (h *gojaHost) commandCopyValueInline(name, member string, args ...any) (any, bool, error) {
	if h.closed || !h.started {
		return nil, false, &Error{Code: CodeLogicCall, Path: "commandUi." + name, Detail: "logic host is not running"}
	}
	callable := h.commandCopy[name][member]
	if callable == nil {
		return nil, false, nil
	}
	values := make([]goja.Value, 0, len(args))
	for _, arg := range args {
		values = append(values, h.vm.ToValue(arg))
	}
	value, err := callable(goja.Undefined(), values...)
	if err != nil {
		return nil, true, &Error{Code: CodeCommandInvalid, Path: "commandUi." + name + "." + member, Detail: describeJSError(err)}
	}
	return exportValue(value), true, nil
}

// applyFunction finds __np.apply. A module without it is not an error: it is
// the pre-apply compiler output, for which ir.slots is the declaration.
func (h *gojaHost) applyFunction() (goja.Callable, error) {
	root := h.vm.Get("__np")
	if root == nil || goja.IsUndefined(root) || goja.IsNull(root) {
		return nil, &Error{Code: CodeLogicCall, Path: "apply", Detail: "__np is not defined"}
	}
	value := root.ToObject(h.vm).Get("apply")
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil, nil
	}
	callable, ok := goja.AssertFunction(value)
	if !ok {
		return nil, &Error{Code: CodeLogicCall, Path: "apply", Detail: "__np.apply is not a function"}
	}
	return callable, nil
}

// slotRegistrationFields are the ctx.slots.register option members the apply
// replay carries across the engine boundary: the registration identity plus the
// kind-shaped dispatch options and the shared seats.
var slotRegistrationFields = []string{
	"name", "id", "title", "icon", "order", "label", "key", "priority",
	"select", "children", "store", "locale", "registrant",
}

// collectSlot appends one slots.register(options, component) to ctx.__slots.
func collectSlot(vm *goja.Runtime, collected *goja.Object, call goja.FunctionCall) {
	entry := collectSlotEntry(vm, call)
	length := int(collected.Get("length").ToInteger())
	_ = collected.Set(strconv.Itoa(length), entry)
}

// collectSlotEntry builds the plain object one slots.register(options, component)
// call describes, the same shape ctx.__slots carries.
func collectSlotEntry(vm *goja.Runtime, call goja.FunctionCall) *goja.Object {
	entry := vm.NewObject()
	if options := call.Argument(0); options != nil && !goja.IsUndefined(options) && !goja.IsNull(options) {
		object := options.ToObject(vm)
		for _, field := range slotRegistrationFields {
			value := object.Get(field)
			if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
				continue
			}
			_ = entry.Set(field, value)
		}
	}
	_ = entry.Set("component", call.Argument(1))
	return entry
}

func (h *gojaHost) buildContext(call Call) goja.Value {
	vm := h.vm
	api := h.api
	ctx := vm.NewObject()
	owner := h.ownerPropsForCall(call)
	_ = ctx.Set("props", owner)
	// ctx.slots keeps its historical array-of-names shape (a module that reads
	// it as a list still works) with the service methods attached: entries,
	// spec, snapshot, names, inject. Registering here is an error: a
	// registration happens in apply.
	if runtime, ok := api.(*Runtime); ok {
		runtime.installRenderFaces(vm, ctx, api.SlotNames())
	} else {
		_ = ctx.Set("slots", api.SlotNames())
	}
	if call.HasItem {
		_ = ctx.Set("item", call.Item)
		_ = ctx.Set("index", call.Index)
	}
	canMutate := func() bool { return true }
	if runtime, ok := api.(*Runtime); ok {
		canMutate = runtime.instanceMutationCheck(call.Component)
	}
	_ = ctx.Set("state", func(slot int) (any, error) { return api.State(call.Component, slot) })
	_ = ctx.Set("setState", func(args goja.FunctionCall) goja.Value {
		if !canMutate() {
			return goja.Undefined()
		}
		if err := setNativeHookState(vm, api, call.Component, int(args.Argument(0).ToInteger()), args.Argument(1)); err != nil {
			panic(vm.NewGoError(err))
		}
		return goja.Undefined()
	})
	// ctx.local is the render-local cell a compiled component-body `let` reads;
	// ctx.setLocal writes it. The optional second argument is a computed
	// initializer: the runtime keeps the first value this render created.
	_ = ctx.Set("local", func(slot int, init ...any) (any, error) {
		if !canMutate() {
			return nil, nil
		}
		if len(init) > 0 {
			return api.Local(call.Component, slot, init[0], true)
		}
		return api.Local(call.Component, slot, nil, false)
	})
	_ = ctx.Set("setLocal", func(slot int, value any) error {
		if !canMutate() {
			return nil
		}
		return api.SetLocal(call.Component, slot, value)
	})
	_ = ctx.Set("setStyle", func(node string, style any) error {
		if !canMutate() {
			return nil
		}
		return api.SetStyle(node, style)
	})
	// ctx.t is the locale seat: a registration that declared `locale:` resolves
	// the copy through that namespace's dictionary (the document carries the
	// dictionaries), and an undeclared one falls back to the host table.
	var translate goja.Value
	if owner != nil && !goja.IsUndefined(owner) && !goja.IsNull(owner) {
		translate = owner.ToObject(vm).Get("t")
	}
	if _, ok := goja.AssertFunction(translate); ok {
		// The declared t seat travels through child props with its namespace.
		_ = ctx.Set("t", translate)
	} else if translator, ok := api.(componentTranslator); ok {
		component := call.Definition
		if component == "" {
			component = call.Component
		}
		_ = ctx.Set("t", func(fc goja.FunctionCall) goja.Value {
			text := fc.Argument(0).String()
			return vm.ToValue(translator.TranslateComponent(component, text, paramsFromValue(fc.Argument(1))))
		})
	} else {
		_ = ctx.Set("t", func(text string) string { return api.Translate(text) })
	}
	_ = ctx.Set("openURL", func(url string) error { return api.OpenURL(url) })
	_ = ctx.Set("readClipboard", func() string { return api.ReadClipboard() })
	_ = ctx.Set("writeClipboard", func(text string) { api.WriteClipboard(text) })
	if h.syncHostCalls {
		_ = ctx.Set("hostCall", func(method string, payload any) (any, error) { return api.HostCall(method, payload) })
	} else {
		// hostCall hands back a Promise at once: the host work runs on its own
		// goroutine and the runtime resolves it from the next frame (see
		// PumpHostCalls), so a slow host never stalls the frame that called it.
		_ = ctx.Set("hostCall", func(fc goja.FunctionCall) goja.Value {
			method := fc.Argument(0).String()
			payload := exportValue(fc.Argument(1))
			promise, resolve, reject := vm.NewPromise()
			h.startHostCall(method, payload, resolve, reject)
			return vm.ToValue(promise)
		})
	}
	_ = ctx.Set("now", func() string { return api.Now().Format(time.RFC3339Nano) })
	_ = ctx.Set("log", func(message string) { api.Log(message) })
	// ctx.ref(id) is the handle of a mounted ref, or null when nothing is
	// mounted under the id (ref.go). The handle is rebuilt per lookup, so a
	// plugin cannot keep a stale object alive across a remount of the same id.
	_ = ctx.Set("ref", func(fc goja.FunctionCall) goja.Value {
		id := fc.Argument(0).String()
		// The runtime resolves a ref inside the occurrence that asked for it: a
		// raw id may be mounted by several component instances at once.
		var handle *RefHandle
		if scoped, ok := api.(scopedRefLookup); ok && call.Component != "" {
			handle = scoped.refFor(call.Component, id)
		} else {
			handle = api.Ref(id)
		}
		if handle == nil {
			return goja.Null()
		}
		return refHandleValue(vm, handle)
	})
	_ = ctx.Set("onCleanup", func(value goja.Value) {
		if call.Effect == "" {
			return
		}
		if cleanup, ok := goja.AssertFunction(value); ok {
			h.cleanups[call.Effect] = cleanup
		}
	})
	return ctx
}

// domOnlyMembers are the DOM surfaces a ref handle refuses. A native control has
// no canvas, no child nodes and no CSS box model to read or write, so each of
// these throws with a message naming the member instead of answering undefined:
// a plugin that reached for the DOM learns why the moment it runs.
var domOnlyMembers = []string{
	"getContext", "appendChild", "removeChild", "insertBefore", "replaceChild",
	"querySelector", "querySelectorAll", "addEventListener", "removeEventListener",
	"dispatchEvent", "getBoundingClientRect", "setAttribute", "removeAttribute",
	"style", "classList", "innerHTML", "innerText", "textContent",
	"scrollTop", "scrollLeft", "offsetWidth", "offsetHeight", "current",
}

// domOnlyMessage is what reading or writing one of domOnlyMembers throws.
func domOnlyMessage(name string) string {
	if name == "current" {
		return "nativeplugin: a native ref handle has no .current; a refCallback receives the handle as event.ref instead"
	}
	return "nativeplugin: a native ref handle is not a DOM node, so " + name + " is not available; use focus(), blur(), scrollIntoView() or rect()"
}

// refHandleValue builds the object ctx.ref(id) returns and a callback ref
// receives as event.ref: the four native calls, the ref id, and a throw for
// every DOM member.
func refHandleValue(vm *goja.Runtime, handle *RefHandle) goja.Value {
	object := vm.NewObject()
	_ = object.Set("id", handle.ID())
	if handle.slot != nil {
		// Hidden unique identity: DOM-like contains() compares it because the
		// public id repeats across component occurrences.
		_ = object.Set(nativeRefKeyProperty, handle.slot.tableKey)
	}
	_ = object.Set("focus", func() error { return handle.Focus() })
	_ = object.Set("blur", func() error { return handle.Blur() })
	_ = object.Set("scrollIntoView", func(call goja.FunctionCall) error {
		return handle.ScrollIntoView(scrollBlockArgument(vm, call.Argument(0)))
	})
	_ = object.Set("rect", func() (any, error) {
		box, ok := handle.Rect()
		if !ok {
			return nil, nil
		}
		return map[string]float32{"x": box.X, "y": box.Y, "width": box.Width, "height": box.Height}, nil
	})
	for _, name := range domOnlyMembers {
		name := name
		reject := func(goja.FunctionCall) goja.Value {
			panic(vm.NewTypeError("%s", domOnlyMessage(name)))
		}
		_ = object.DefineAccessorProperty(name, vm.ToValue(reject), vm.ToValue(reject), goja.FLAG_FALSE, goja.FLAG_FALSE)
	}
	installNativeRefQueries(vm, object, handle)
	return object
}

// refEventValue builds the event a callback ref receives: type "ref", the
// handle as .ref, the id as .refId, and whether the control mounted.
func refEventValue(vm *goja.Runtime, event *RefEvent) goja.Value {
	object := vm.NewObject()
	_ = object.Set("type", "ref")
	_ = object.Set("refId", event.ID)
	_ = object.Set("mounted", event.Mounted)
	if event.Handle != nil {
		_ = object.Set("ref", refHandleValue(vm, event.Handle))
	} else {
		_ = object.Set("ref", goja.Null())
	}
	return object
}

// scrollBlockArgument reads the block option of scrollIntoView({block}) and
// also accepts the option itself as a bare string.
func scrollBlockArgument(vm *goja.Runtime, value goja.Value) string {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return ""
	}
	if text, ok := value.Export().(string); ok {
		return text
	}
	block := value.ToObject(vm).Get("block")
	if block == nil || goja.IsUndefined(block) || goja.IsNull(block) {
		return ""
	}
	return block.String()
}

// startHostCall runs one host call on its own goroutine and queues the result
// for the next frame. The JS promise is resolved by PumpHostCalls, never here:
// a goja runtime is not goroutine-safe.
func (h *gojaHost) startHostCall(method string, payload any, resolve, reject func(any) error) {
	h.scheduleHostCall(func() (any, error) { return h.api.HostCall(method, payload) }, func(value any, err error) {
		h.settleHostCall(hostCallResult{resolve: resolve, reject: reject, value: value, err: err})
	})
}

// scheduleHostCall runs host work off the VM and settles it through the UI pump.
func (h *gojaHost) scheduleHostCall(work func() (any, error), complete func(any, error)) {
	atomic.AddInt32(&h.pending, 1)
	go func() {
		defer atomic.AddInt32(&h.pending, -1)
		value, err := work()
		h.queueCompletion(func() { complete(value, err) })
	}()
}

// queueCompletion never enters Goja; PumpHostCalls owns all VM callbacks.
func (h *gojaHost) queueCompletion(complete func()) {
	h.completionMu.Lock()
	select {
	case <-h.closedCh:
		h.completionMu.Unlock()
		return
	default:
	}
	h.hostCalls = append(h.hostCalls, hostCallResult{completion: complete})
	h.completionMu.Unlock()
	if waker, ok := h.api.(HostCallWaker); ok {
		waker.WakeHostCall()
	}
}

// PumpHostCalls resolves the host calls that finished since the last frame.
// Promise callbacks run here, on the UI thread, so a setState they make lands in
// the frame being built.
func (h *gojaHost) PumpHostCalls() {
	h.mu.Lock()
	defer h.mu.Unlock()
	leaveVM := h.enterVMExecution()
	defer leaveVM()
	defer endCommandVMJob(h.vm)
	if h.closed || h.vm == nil {
		return
	}
	h.executing.Store(true)
	defer h.executing.Store(false)
	for {
		h.completionMu.Lock()
		batch := h.hostCalls
		h.hostCalls = nil
		h.completionMu.Unlock()
		if len(batch) == 0 {
			return
		}
		for _, result := range batch {
			if result.completion != nil {
				result.completion()
			} else {
				h.settleHostCall(result)
			}
		}
	}
}

// PendingHostCalls is how many host calls are still running.
func (h *gojaHost) PendingHostCalls() int {
	return int(atomic.LoadInt32(&h.pending))
}

func (h *gojaHost) settleHostCall(result hostCallResult) {
	var err error
	if result.err != nil {
		err = result.reject(h.vm.NewGoError(result.err))
	} else {
		value, decodeErr := nativeWireValue(h.vm, result.value)
		if decodeErr != nil {
			err = result.reject(h.vm.NewGoError(decodeErr))
		} else {
			err = result.resolve(value)
		}
	}
	if err != nil && h.api != nil {
		// Only uncatchable errors reach here (an interrupt or a stack overflow):
		// a JS exception in a callback becomes a rejection the plugin can catch.
		h.api.Log("nativeplugin: promise callback failed: " + describeJSError(err))
	}
}

func (h *gojaHost) RunCleanup(key string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	leaveVM := h.enterVMExecution()
	defer leaveVM()
	defer endCommandVMJob(h.vm)
	cleanup, ok := h.cleanups[key]
	if !ok {
		return nil
	}
	delete(h.cleanups, key)
	if h.closed || h.vm == nil {
		return nil
	}
	if _, err := cleanup(goja.Undefined()); err != nil {
		return &Error{Code: CodeLogicPanic, Path: key, Detail: describeJSError(err)}
	}
	return nil
}

func (h *gojaHost) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	leaveVM := h.enterVMExecution()
	defer leaveVM()
	if h.closed {
		return nil
	}
	wasExecuting := h.executing.Swap(true)
	effectErr := h.disposeApplyEffects()
	h.executing.Store(wasExecuting)
	h.closed = true
	h.closeTimers()
	h.started = false
	h.completionMu.Lock()
	close(h.closedCh)
	h.hostCalls = nil
	h.completionMu.Unlock()
	if h.sessions != nil {
		h.sessions.close()
		h.sessions = nil
	}
	h.closeServiceBindings()
	if h.commandUI != nil {
		h.commandUI.dispose()
		h.commandUI = nil
	}
	if h.localeUI != nil {
		h.localeUI.dispose()
		h.localeUI = nil
	}
	if h.menuUI != nil {
		h.menuUI.dispose()
		h.menuUI = nil
	}
	h.commandActions = nil
	discardCommandVMCompat(h.vm)
	h.vm = nil
	h.cleanups = make(map[string]goja.Callable)
	h.ownerProjections = nil
	return effectErr
}

func describeJSError(err error) string {
	var exception *goja.Exception
	if errors.As(err, &exception) {
		return exception.String()
	}
	return err.Error()
}

// panicStack renders the current stack for a recovered host panic, so a Go bug
// reaching the plugin panel names the frame instead of only the panic value.
func panicStack() string {
	const depth = 24
	frames := make([]uintptr, depth)
	count := runtime.Callers(3, frames)
	if count == 0 {
		return ""
	}
	var builder strings.Builder
	iter := runtime.CallersFrames(frames[:count])
	for {
		frame, more := iter.Next()
		builder.WriteString(fmt.Sprintf("  %s\n    %s:%d\n", frame.Function, frame.File, frame.Line))
		if !more {
			break
		}
	}
	return builder.String()
}

// exportValue converts a goja value into plain Go data so both engines return
// the same types for the same module behavior.
func exportValue(value goja.Value) any {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil
	}
	exported := value.Export()
	switch typed := exported.(type) {
	case int64:
		return float64(typed)
	case int32:
		return float64(typed)
	case int:
		return float64(typed)
	}
	return exported
}

// slotDeclarationsFromValue reads the ctx.__slots array a __np.apply replay
// produced. Both engines hand over JSON-shaped data (a []any of maps), so one
// decoder keeps their behavior identical. Entries that name no slot or no
// component are reported and dropped; the rest still count.
func slotRegistrationsFromValue(value any) ([]SlotDecl, []SlotOption, error) {
	if value == nil {
		return nil, nil, nil
	}
	items, ok := value.([]any)
	if !ok {
		return nil, nil, &Error{Code: CodeLogicCall, Path: "apply", Detail: fmt.Sprintf("ctx.__slots is %T, not an array", value)}
	}
	declarations := make([]SlotDecl, 0, len(items))
	options := make([]SlotOption, 0, len(items))
	failures := make([]string, 0)
	for index, item := range items {
		object, ok := item.(map[string]any)
		if !ok {
			failures = append(failures, fmt.Sprintf("registration %d is %T, not an object", index, item))
			continue
		}
		declaration := SlotDecl{
			Name:      strings.TrimSpace(slotStringField(object, "name")),
			Component: strings.TrimSpace(slotStringField(object, "component")),
			ID:        strings.TrimSpace(slotStringField(object, "id")),
			Title:     slotStringField(object, "title"),
			Icon:      slotStringField(object, "icon"),
			Order:     slotOrderField(object, "order"),
		}
		if declaration.Name == "" {
			failures = append(failures, fmt.Sprintf("registration %d needs a name", index))
			continue
		}
		if declaration.Component == "" {
			failures = append(failures, fmt.Sprintf("registration %d (%s) needs a component", index, declaration.Name))
			continue
		}
		declarations = append(declarations, declaration)
		option := SlotOption{
			Index:     index,
			Name:      declaration.Name,
			Component: declaration.Component,
			Where:     fmt.Sprintf("apply.slots[%d] (%s)", index, LogicFileName),
		}
		if err := readSlotOptionMap(object, &option); err != nil {
			failures = append(failures, fmt.Sprintf("registration %d (%s): %v", index, declaration.Name, err))
			continue
		}
		options = append(options, option)
	}
	if len(failures) > 0 {
		return declarations, options, &Error{Code: CodeLogicCall, Path: "apply", Detail: strings.Join(failures, "; ")}
	}
	return declarations, options, nil
}

// readSlotOptionMap decodes one apply replay's registration object with the same
// reader the IR document uses, so both halves accept the same member spellings.
func readSlotOptionMap(object map[string]any, option *SlotOption) error {
	encoded, err := json.Marshal(object)
	if err != nil {
		return err
	}
	entries := make(map[string]json.RawMessage)
	if err := json.Unmarshal(encoded, &entries); err != nil {
		return err
	}
	return readSlotOption(entries, option)
}

func slotStringField(object map[string]any, name string) string {
	value, _ := object[name].(string)
	return value
}

func slotOrderField(object map[string]any, name string) int {
	switch value := object[name].(type) {
	case float64:
		return int(value)
	case int64:
		return int(value)
	case int:
		return value
	case json.Number:
		if parsed, err := value.Int64(); err == nil {
			return int(parsed)
		}
	}
	return 0
}

// NodeOptions tunes the sidecar engine.
type NodeOptions struct {
	// Path is the node executable; empty means "node" from PATH.
	Path string
	// Timeout bounds one logic call; zero waits forever.
	Timeout time.Duration
	// Env replaces the child environment when non-nil.
	Env []string
	// SyncHostCalls keeps ctx.hostCall blocking in the sidecar, as it was before
	// promises. The default is asynchronous: the child gets a Promise and the
	// result is written back by PumpHostCalls.
	SyncHostCalls bool
}

// NewNodeHost returns the sidecar engine: it runs logic.js in a Node process and
// speaks NDJSON over stdio. It exists for a build without goja; the runtime
// picks goja by default because the sidecar pays a process and an IPC round trip
// per call.
func NewNodeHost(options NodeOptions) LogicHost {
	path := options.Path
	if path == "" {
		path = "node"
	}
	return &nodeHost{
		path:          path,
		timeout:       options.Timeout,
		env:           options.Env,
		syncHostCalls: options.SyncHostCalls,
		results:       make(chan nodeEnvelope, 8),
		asyncResults:  make(chan map[string]any, 64),
		done:          make(chan struct{}),
		closedCh:      make(chan struct{}),
	}
}

type nodeEnvelope struct {
	Op     string          `json:"op"`
	ID     int             `json:"id"`
	Method string          `json:"method"`
	Args   []any           `json:"args"`
	Value  json.RawMessage `json:"value"`
	OK     bool            `json:"ok"`
	Error  string          `json:"error"`
	// Async marks a host call the child does not wait for; the reply is an
	// apiResolve line written on a later frame.
	Async bool `json:"async"`
}

type nodeHost struct {
	mu      sync.Mutex
	path    string
	timeout time.Duration
	env     []string
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	writeMu sync.Mutex
	results chan nodeEnvelope
	api     LogicAPI
	closed  bool
	started bool
	stderr  strings.Builder
	// runnerPath is the temporary runner script, removed on Close.
	runnerPath string
	// syncHostCalls keeps ctx.hostCall blocking in the child.
	syncHostCalls bool
	// asyncResults carries finished host calls to PumpHostCalls.
	asyncResults chan map[string]any
	pending      int32
	// done closes when the child's stdout ends, so an exchange stops waiting.
	done     chan struct{}
	closedCh chan struct{}
	// appliedOptions is the dispatch option set of the last apply replay.
	appliedOptions []SlotOption
}

func (h *nodeHost) Name() string { return "node" }

func (h *nodeHost) Start(source []byte, api LogicAPI) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return errors.New("nativeplugin: node host is closed")
	}
	// The runner is a file rather than a -e argument: a Windows command line
	// caps at 32767 characters and a compiled logic module is not the only
	// thing that grows.
	runner, err := os.CreateTemp("", "nativeplugin-runner-*.js")
	if err != nil {
		return &Error{Code: CodeLogicLoad, Path: "node", Detail: err.Error()}
	}
	if _, err := runner.WriteString(nodeRunnerSource); err != nil {
		_ = runner.Close()
		_ = os.Remove(runner.Name())
		return &Error{Code: CodeLogicLoad, Path: "node", Detail: err.Error()}
	}
	if err := runner.Close(); err != nil {
		_ = os.Remove(runner.Name())
		return &Error{Code: CodeLogicLoad, Path: "node", Detail: err.Error()}
	}
	h.runnerPath = runner.Name()
	cmd := exec.Command(h.path, h.runnerPath)
	if h.env != nil {
		cmd.Env = h.env
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return &Error{Code: CodeLogicLoad, Path: "node", Detail: err.Error()}
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return &Error{Code: CodeLogicLoad, Path: "node", Detail: err.Error()}
	}
	cmd.Stderr = &h.stderr
	if err := cmd.Start(); err != nil {
		return &Error{Code: CodeLogicLoad, Path: "node", Detail: err.Error()}
	}
	h.cmd = cmd
	h.stdin = stdin
	h.api = api
	go h.pump(stdout)
	request := map[string]any{"op": "load", "source": string(source), "syncHostCalls": h.syncHostCalls}
	if _, err := h.exchange(request); err != nil {
		h.kill()
		detail := err.Error()
		if stderr := strings.TrimSpace(h.stderr.String()); stderr != "" {
			detail += ": " + stderr
		}
		return &Error{Code: CodeLogicLoad, Path: "logic.js", Detail: detail}
	}
	h.started = true
	return nil
}

// pump reads the child's stdout for the whole life of the sidecar. It serves the
// child's API requests here rather than inside exchange, because a promise
// callback that runs between two calls can reach the host at any time.
func (h *nodeHost) pump(stdout io.Reader) {
	reader := bufio.NewReader(stdout)
	for {
		line, err := reader.ReadString('\n')
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			var envelope nodeEnvelope
			if json.Unmarshal([]byte(trimmed), &envelope) == nil {
				h.route(envelope)
			}
		}
		if err != nil {
			close(h.done)
			return
		}
	}
}

func (h *nodeHost) route(envelope nodeEnvelope) {
	switch envelope.Op {
	case "api":
		if envelope.Method == "hostCall" && !h.syncHostCalls {
			h.startAsyncHostCall(envelope)
			return
		}
		h.serveAPI(envelope)
	case "result":
		select {
		case h.results <- envelope:
		case <-h.closedCh:
		case <-h.done:
		}
	}
}

// writeEnvelope serializes one NDJSON line to the child. The pump goroutine (API
// replies) and the UI thread (async resolutions) both write, so the lock is the
// single writer.
func (h *nodeHost) writeEnvelope(message map[string]any) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	_, err = h.stdin.Write(encoded)
	return err
}

// exchange writes one request and waits for the child's result. API requests the
// child makes meanwhile are served by pump, not here, so an async host call can
// resolve between two exchanges.
func (h *nodeHost) exchange(request map[string]any) (json.RawMessage, error) {
	if err := h.writeEnvelope(request); err != nil {
		return nil, err
	}
	var timer *time.Timer
	var timeout <-chan time.Time
	if h.timeout > 0 {
		timer = time.NewTimer(h.timeout)
		defer timer.Stop()
		timeout = timer.C
	}
	for {
		select {
		case envelope := <-h.results:
			if envelope.Op != "result" {
				continue
			}
			if !envelope.OK {
				return nil, errors.New(envelope.Error)
			}
			return envelope.Value, nil
		case <-h.done:
			return nil, errors.New("node sidecar exited")
		case <-timeout:
			h.kill()
			return nil, &Error{Code: CodeLogicTimeout, Path: "node", Detail: "logic call exceeded " + h.timeout.String()}
		}
	}
}

func (h *nodeHost) serveAPI(envelope nodeEnvelope) {
	reply := map[string]any{"op": "apiResult", "id": envelope.ID, "ok": true}
	value, err := h.callAPI(envelope.Method, envelope.Args)
	if err != nil {
		reply["ok"] = false
		reply["error"] = err.Error()
	} else {
		reply["value"] = value
	}
	_ = h.writeEnvelope(reply)
}

// startAsyncHostCall runs one promise-returning ctx.hostCall for the child and
// queues its apiResolve line for the next frame.
func (h *nodeHost) startAsyncHostCall(envelope nodeEnvelope) {
	api := h.api
	atomic.AddInt32(&h.pending, 1)
	go func() {
		value, err := h.callAPI("hostCall", envelope.Args)
		reply := map[string]any{"op": "apiResolve", "id": envelope.ID, "ok": err == nil}
		if err != nil {
			reply["error"] = err.Error()
		} else {
			reply["value"] = value
		}
		select {
		case h.asyncResults <- reply:
		case <-h.closedCh:
			atomic.AddInt32(&h.pending, -1)
			return
		}
		atomic.AddInt32(&h.pending, -1)
		if waker, ok := api.(HostCallWaker); ok {
			waker.WakeHostCall()
		}
	}()
}

// PumpHostCalls hands the finished host calls back to the child.
func (h *nodeHost) PumpHostCalls() {
	for {
		select {
		case reply := <-h.asyncResults:
			_ = h.writeEnvelope(reply)
		default:
			return
		}
	}
}

// PendingHostCalls is how many host calls are still running.
func (h *nodeHost) PendingHostCalls() int {
	return int(atomic.LoadInt32(&h.pending))
}

func (h *nodeHost) callAPI(method string, args []any) (any, error) {
	api := h.api
	if api == nil {
		return nil, errors.New("no logic API")
	}
	arg := func(index int) any {
		if index < len(args) {
			return args[index]
		}
		return nil
	}
	asString := func(index int) string {
		value, _ := arg(index).(string)
		return value
	}
	asInt := func(index int) int {
		switch typed := arg(index).(type) {
		case float64:
			return int(typed)
		case int:
			return typed
		case int64:
			return int(typed)
		}
		return 0
	}
	asBool := func(index int) bool {
		value, _ := arg(index).(bool)
		return value
	}
	switch method {
	case "state":
		return api.State(asString(0), asInt(1))
	case "setState":
		return nil, api.SetState(asString(0), asInt(1), arg(2))
	case "local":
		return api.Local(asString(0), asInt(1), arg(2), asBool(3))
	case "setLocal":
		return nil, api.SetLocal(asString(0), asInt(1), arg(2))
	case "setStyle":
		return nil, api.SetStyle(asString(0), arg(1))
	case "translate":
		// The child sends [component, text, params]; an older runner sends
		// [text] only.
		if len(args) >= 2 {
			component := asString(0)
			text := asString(1)
			params, _ := arg(2).(map[string]any)
			if translator, ok := api.(componentTranslator); ok {
				return translator.TranslateComponent(component, text, params), nil
			}
			return api.Translate(text), nil
		}
		return api.Translate(asString(0)), nil
	case "openURL":
		return nil, api.OpenURL(asString(0))
	case "readClipboard":
		return api.ReadClipboard(), nil
	case "writeClipboard":
		api.WriteClipboard(asString(0))
		return nil, nil
	case "hostCall":
		return api.HostCall(asString(0), arg(1))
	case "now":
		return api.Now().Format(time.RFC3339Nano), nil
	case "log":
		api.Log(asString(0))
		return nil, nil
	case "slots":
		return api.SlotNames(), nil
	case "ref":
		// A mounted ref answers with its id; the child builds the handle object
		// that proxies the four calls back here. A scoped lookup prefers the
		// asking component occurrence, so a raw id mounted by several instances
		// resolves to the caller's own control.
		var handle *RefHandle
		if len(args) >= 2 {
			if scoped, ok := api.(scopedRefLookup); ok {
				handle = scoped.refFor(asString(0), asString(1))
			}
		}
		if handle == nil {
			handle = api.Ref(asString(len(args) - 1))
		}
		if handle == nil {
			return nil, nil
		}
		return map[string]any{"id": handle.ID()}, nil
	case "refFocus":
		return nil, refCall(api, asString(0), func(handle *RefHandle) error { return handle.Focus() })
	case "refBlur":
		return nil, refCall(api, asString(0), func(handle *RefHandle) error { return handle.Blur() })
	case "refScrollIntoView":
		return nil, refCall(api, asString(0), func(handle *RefHandle) error {
			return handle.ScrollIntoView(asString(1))
		})
	case "refRect":
		handle := api.Ref(asString(0))
		if handle == nil {
			return nil, &Error{Code: CodeRefMissing, Path: asString(0), Detail: "ref is not mounted"}
		}
		box, ok := handle.Rect()
		if !ok {
			return nil, nil
		}
		return map[string]any{"x": box.X, "y": box.Y, "width": box.Width, "height": box.Height}, nil
	}
	return nil, fmt.Errorf("unknown logic API method %q", method)
}

// refCall runs one handle call for the sidecar engine, with the missing-ref error
// the child reports when ctx.ref returned nothing.
func refCall(api LogicAPI, id string, call func(*RefHandle) error) error {
	handle := api.Ref(id)
	if handle == nil {
		return &Error{Code: CodeRefMissing, Path: id, Detail: "ref is not mounted"}
	}
	return call(handle)
}

func (h *nodeHost) Call(fn string, call Call) (any, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || !h.started {
		return nil, &Error{Code: CodeLogicCall, Path: fn, Detail: "logic host is not running"}
	}
	request := map[string]any{
		"op": "call",
		"fn": fn,
		"call": map[string]any{
			"component": call.Component,
			"event":     call.Event,
			"eventName": call.EventName,
			"props":     call.Props,
			"item":      call.Item,
			"index":     call.Index,
			"hasItem":   call.HasItem,
			"selector":  call.Selector,
			"effect":    call.Effect,
		},
	}
	if call.RefEvent != nil {
		// A handle has no JSON form: the child builds its own object from the
		// id and asks this side for the calls, exactly as ctx.ref does.
		request["call"].(map[string]any)["event"] = nil
		request["call"].(map[string]any)["refEvent"] = map[string]any{
			"id": call.RefEvent.ID, "mounted": call.RefEvent.Mounted,
		}
	}
	raw, err := h.exchange(request)
	if err != nil {
		if pluginErr, ok := err.(*Error); ok {
			return nil, pluginErr
		}
		return nil, &Error{Code: CodeLogicCall, Path: fn, Detail: err.Error()}
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, &Error{Code: CodeLogicCall, Path: fn, Detail: err.Error()}
	}
	return value, nil
}

// Apply runs __np.apply(ctx) in the sidecar with the same minimal ctx the
// in-process engine builds; the child returns the ctx.__slots array.
func (h *nodeHost) Apply() ([]SlotDecl, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || !h.started {
		return nil, &Error{Code: CodeLogicCall, Path: "apply", Detail: "logic host is not running"}
	}
	h.appliedOptions = nil
	raw, err := h.exchange(map[string]any{"op": "apply"})
	if err != nil {
		if pluginErr, ok := err.(*Error); ok {
			return nil, pluginErr
		}
		return nil, &Error{Code: CodeLogicCall, Path: "apply", Detail: err.Error()}
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, &Error{Code: CodeLogicCall, Path: "apply", Detail: err.Error()}
	}
	declarations, options, parseErr := slotRegistrationsFromValue(value)
	h.appliedOptions = options
	return declarations, parseErr
}

// AppliedOptions reports the dispatch options of the registrations the last
// Apply replay collected, in registration order (SlotOptionApplier).
func (h *nodeHost) AppliedOptions() []SlotOption {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]SlotOption(nil), h.appliedOptions...)
}

func (h *nodeHost) RunCleanup(key string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || !h.started {
		return nil
	}
	if _, err := h.exchange(map[string]any{"op": "cleanup", "key": key}); err != nil {
		return &Error{Code: CodeLogicPanic, Path: key, Detail: err.Error()}
	}
	return nil
}

func (h *nodeHost) kill() {
	if h.cmd != nil && h.cmd.Process != nil {
		_ = h.cmd.Process.Kill()
	}
	if h.stdin != nil {
		_ = h.stdin.Close()
	}
}

func (h *nodeHost) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	h.closed = true
	h.started = false
	close(h.closedCh)
	if h.stdin != nil {
		_ = h.writeEnvelope(map[string]any{"op": "close"})
		_ = h.stdin.Close()
	}
	if h.cmd != nil {
		done := make(chan struct{})
		go func() {
			_ = h.cmd.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			h.kill()
		}
	}
	if h.runnerPath != "" {
		_ = os.Remove(h.runnerPath)
		h.runnerPath = ""
	}
	return nil
}

// nodeRunnerSource is the sidecar: it reads NDJSON requests from stdin, runs
// logic.js with a ctx object that reflects host API calls back over stdio, and
// writes one result line per request. I/O stays synchronous so the parent can
// treat one call as one exchange; a promise-returning ctx.hostCall is settled by
// a later apiResolve line, and Node's microtask queue is drained by hand because
// this loop never returns to its event loop.
const nodeRunnerSource = `
'use strict';
const fs = require('fs');
var buffer = Buffer.alloc(65536);
var pending = '';
var cleanups = Object.create(null);
var np = null;
var syncHostCalls = true;
var pendingHostCalls = Object.create(null);
var deferred = [];
var tickPending = false;
var nextID = 1;
function readLine() {
  while (true) {
    var index = pending.indexOf('\n');
    if (index >= 0) {
      var line = pending.slice(0, index);
      pending = pending.slice(index + 1);
      return line;
    }
    var read = 0;
    try { read = fs.readSync(0, buffer, 0, buffer.length, null); } catch (err) {
      if (err && err.code === 'EAGAIN') { continue; }
      return null;
    }
    if (read <= 0) { return null; }
    pending += buffer.toString('utf8', 0, read);
  }
}
function writeLine(value) {
  fs.writeSync(1, JSON.stringify(value) + '\n');
}
// nextLine prefers a line an apiCall pushed aside over reading the stream, so a
// request is never lost when it arrives while a synchronous host API call waits.
function nextLine() {
  if (deferred.length > 0) { return deferred.shift(); }
  return readLine();
}
function settleHostCall(reply) {
  var waiter = pendingHostCalls[reply.id];
  if (!waiter) { return; }
  delete pendingHostCalls[reply.id];
  if (reply.ok) { waiter.resolve(reply.value); }
  else { waiter.reject(new Error(reply.error || 'nativeplugin: host call failed')); }
  tickPending = true;
}
// pumpMicrotasks runs the await/.then continuations a resolved host call queued.
// Node has no public API for that outside its event loop, so the sidecar uses
// the same internal tick the runtime itself uses; if it ever disappears the
// synchronous mode (SyncHostCalls) stays available.
function pumpMicrotasks() {
  var guard = 0;
  while (tickPending && guard < 100) {
    tickPending = false;
    guard++;
    if (typeof process !== 'undefined' && typeof process._tickCallback === 'function') {
      try { process._tickCallback(); } catch (err) { /* surfaced as a rejected promise */ }
    }
  }
}
function apiCall(method, args) {
  var id = nextID++;
  writeLine({ op: 'api', id: id, method: method, args: args });
  while (true) {
    // apiCall reads the raw stream, never the deferred lines: a request that
    // arrived while this call waited belongs to the main loop, and re-reading it
    // here would spin.
    var line = readLine();
    if (line === null) { throw new Error('nativeplugin: host closed the sidecar'); }
    if (!line) { continue; }
    var reply;
    try { reply = JSON.parse(line); } catch (err) { continue; }
    if (reply.op === 'apiResolve') { settleHostCall(reply); continue; }
    if (reply.op !== 'apiResult' || reply.id !== id) { deferred.push(line); continue; }
    if (!reply.ok) { throw new Error(reply.error || 'nativeplugin: host API failed'); }
    return reply.value;
  }
}
// domOnlyMembers are the DOM surfaces a ref handle refuses in the sidecar, as
// the in-process engine refuses them: reading or writing one throws.
var domOnlyMembers = [
  'getContext', 'appendChild', 'removeChild', 'insertBefore', 'replaceChild',
  'querySelector', 'querySelectorAll', 'addEventListener', 'removeEventListener',
  'dispatchEvent', 'getBoundingClientRect', 'setAttribute', 'removeAttribute',
  'style', 'classList', 'innerHTML', 'innerText', 'textContent',
  'scrollTop', 'scrollLeft', 'offsetWidth', 'offsetHeight', 'current'
];
function domOnlyMessage(name) {
  if (name === 'current') {
    return 'nativeplugin: a native ref handle has no .current; a refCallback receives the handle as event.ref instead';
  }
  return 'nativeplugin: a native ref handle is not a DOM node, so ' + name +
    ' is not available; use focus(), blur(), scrollIntoView() or rect()';
}
// makeRef builds one handle: the four native calls proxy back to the host, and
// every DOM member throws when it is read or written.
function makeRef(id) {
  var ref = {
    id: id,
    focus: function () { apiCall('refFocus', [id]); },
    blur: function () { apiCall('refBlur', [id]); },
    scrollIntoView: function (options) {
      var block = '';
      if (typeof options === 'string') { block = options; }
      else if (options && typeof options === 'object' && options.block !== undefined && options.block !== null) {
        block = String(options.block);
      }
      apiCall('refScrollIntoView', [id, block]);
    },
    rect: function () {
      var box = apiCall('refRect', [id]);
      if (!box) { return null; }
      return { x: box.x, y: box.y, width: box.width, height: box.height };
    }
  };
  for (var i = 0; i < domOnlyMembers.length; i++) {
    (function (name) {
      Object.defineProperty(ref, name, {
        enumerable: false,
        configurable: false,
        get: function () { throw new Error(domOnlyMessage(name)); },
        set: function () { throw new Error(domOnlyMessage(name)); }
      });
    })(domOnlyMembers[i]);
  }
  return ref;
}
function makeContext(call) {
  var ctx = {    props: call.props || {},
    slots: apiCall('slots', []),
    item: call.item,
    index: call.index,
    state: function (slot) { return apiCall('state', [call.component, slot]); },
    setState: function (slot, value) { apiCall('setState', [call.component, slot, value]); },
    local: function (slot, init) {
      if (arguments.length > 1) { return apiCall('local', [call.component, slot, init, true]); }
      return apiCall('local', [call.component, slot, null, false]);
    },
    setLocal: function (slot, value) { apiCall('setLocal', [call.component, slot, value]); },
    setStyle: function (node, style) { apiCall('setStyle', [node, style]); },
    t: function (text, params) { return apiCall('translate', [call.component, text, params]); },
    openURL: function (url) { apiCall('openURL', [url]); },
    readClipboard: function () { return apiCall('readClipboard', []); },
    writeClipboard: function (text) { apiCall('writeClipboard', [text]); },
    hostCall: function (method, payload) {
      if (syncHostCalls) { return apiCall('hostCall', [method, payload]); }
      return new Promise(function (resolve, reject) {
        var id = nextID++;
        pendingHostCalls[id] = { resolve: resolve, reject: reject };
        writeLine({ op: 'api', id: id, method: 'hostCall', args: [method, payload], async: true });
      });
    },
    now: function () { return apiCall('now', []); },
    log: function (message) { apiCall('log', [message]); },
    ref: function (id) {
      var mounted = apiCall('ref', [call.component, id]);
      if (!mounted) { return null; }
      return makeRef(mounted.id);
    },
    onCleanup: function (fn) {
      if (call.effect) { cleanups[call.effect] = fn; }
    }
  };
  return ctx;
}
// applyRegistrations replays __np.apply(ctx): the minimal ctx records each
// slots.register(options, component) into ctx.__slots, which is returned as the
// apply result. A module without apply returns an empty list (ir.slots is the
// fallback on the Go side).
function applyRegistrations() {
  if (!np || typeof np.apply !== 'function') { return []; }
  var collected = [];
  var ctx = {
    slots: {
      register: function (options, component) {
        var entry = {};
        if (options && typeof options === 'object') {
          var fields = ['name', 'id', 'title', 'icon', 'order', 'label', 'key',
            'priority', 'select', 'children', 'store', 'locale', 'registrant'];
          for (var i = 0; i < fields.length; i++) {
            if (options[fields[i]] !== undefined) { entry[fields[i]] = options[fields[i]]; }
          }
        }
        entry.component = component;
        collected.push(entry);
      }
    },
    __slots: collected
  };
  np.apply(ctx);
  return ctx.__slots;
}
function lookup(id) {
  if (np && typeof np[id] === 'function') { return np[id]; }
  var groups = ['on', 'expr', 'list'];
  for (var i = 0; i < groups.length; i++) {
    var group = np && np[groups[i]];
    if (group && typeof group[id] === 'function') { return group[id]; }
  }
  return null;
}
function main() {
  while (true) {
    var line = nextLine();
    if (line === null) { return; }
    if (!line) { continue; }
    var request;
    try { request = JSON.parse(line); } catch (err) { continue; }
    if (request.op === 'apiResolve') { settleHostCall(request); pumpMicrotasks(); continue; }
    if (request.op === 'load') {
      try {
        syncHostCalls = request.syncHostCalls === true;
        (0, eval)(request.source);
        np = (typeof globalThis !== 'undefined' ? globalThis : this).__np;
        if (!np) { throw new Error('__np is not defined'); }
        writeLine({ op: 'result', ok: true, value: null });
      } catch (err) {
        writeLine({ op: 'result', ok: false, error: String(err && err.message ? err.message : err) });
      }
      pumpMicrotasks();
      continue;
    }
    if (request.op === 'apply') {
      try {
        writeLine({ op: 'result', ok: true, value: applyRegistrations() });
      } catch (err) {
        writeLine({ op: 'result', ok: false, error: String(err && err.message ? err.message : err) });
      }
      pumpMicrotasks();
      continue;
    }
    if (request.op === 'call') {
      try {
        var fn = lookup(request.fn);
        if (!fn) { throw new Error('no logic function with id ' + request.fn); }
        var ctx = makeContext(request.call || {});
        var call = request.call || {};
        var eventName = call.eventName;
        var event = call.event;
        if (eventName) {
          // Nothing to change: the compiled handler's first line moves the name
          // out of the way.
        } else if (call.refEvent && typeof call.refEvent === 'object') {
          event = {
            type: 'ref',
            refId: call.refEvent.id,
            mounted: call.refEvent.mounted === true
          };
          event.ref = makeRef(call.refEvent.id);
        }
        var args = [call.selector ? (call.props || {}) : ctx];
        if (eventName) { args.push(eventName, event); }
        else if (event !== null && event !== undefined) { args.push(event); }
        var result = fn.apply(null, args);
        writeLine({ op: 'result', ok: true, value: result === undefined ? null : result });
      } catch (err) {
        writeLine({ op: 'result', ok: false, error: String(err && err.message ? err.message : err) });
      }
      pumpMicrotasks();
      continue;
    }
    if (request.op === 'cleanup') {
      try {
        var cleanup = cleanups[request.key];
        delete cleanups[request.key];
        if (typeof cleanup === 'function') { cleanup(); }
        writeLine({ op: 'result', ok: true, value: null });
      } catch (err) {
        writeLine({ op: 'result', ok: false, error: String(err && err.message ? err.message : err) });
      }
      pumpMicrotasks();
      continue;
    }
    if (request.op === 'close') { return; }
  }
}
main();
`
