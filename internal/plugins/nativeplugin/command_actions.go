package nativeplugin

import (
	"dsh-mygo/internal/ui/contextmenus"
	"fmt"
	"github.com/dop251/goja"
	"sync"
)

// commandActionBinder retains callback functions from command UI registrations.
// The engine owns invocation so callbacks always run on the Goja execution lane.
type commandActionBinder interface {
	bindCommandAction(name, member string, callable goja.Callable)
	InvokeCommandAction(name, member string, args ...any) (any, error)
}

// bindCommandAction stores a command behavior callback during apply. It is kept
// separate from command copy callbacks because behavior callbacks may return a
// Promise and must not be evaluated during candidate synthesis.
func (h *gojaHost) bindCommandAction(name, member string, callable goja.Callable) {
	if h.commandActions == nil {
		h.commandActions = make(map[string]map[string]goja.Callable)
	}
	members := h.commandActions[name]
	if members == nil {
		members = make(map[string]goja.Callable)
		h.commandActions[name] = members
	}
	members[member] = callable
}

// InvokeCommandAction executes one registered UI callback with the captured
// session/option arguments. Promise values are returned intact for the caller
// to observe through the engine's normal pump.
func (h *gojaHost) InvokeCommandAction(name, member string, args ...any) (result any, err error) {
	var value goja.Value
	err = h.flight(func() error {
		callable := h.commandActions[name][member]
		if callable == nil {
			return &Error{Code: CodeCommandInvalid, Path: fmt.Sprintf("commandUi.%s.%s", name, member), Detail: "callback is not registered"}
		}
		values := make([]goja.Value, 0, len(args))
		for _, arg := range args {
			if signal, ok := arg.(commandCancellation); ok {
				value, signalErr := h.commandSignal(signal.cancel)
				if signalErr != nil {
					return signalErr
				}
				values = append(values, value)
				continue
			}
			if value, ok := arg.(goja.Value); ok {
				values = append(values, value)
			} else {
				values = append(values, h.vm.ToValue(arg))
			}
		}
		value, err = callable(goja.Undefined(), values...)
		if err != nil {
			return &Error{Code: CodeCommandInvalid, Path: fmt.Sprintf("commandUi.%s.%s", name, member), Detail: describeJSError(err)}
		}
		if sessionsPresent(value) {
			object := value.ToObject(h.vm)
			if then, ok := goja.AssertFunction(object.Get("then")); ok {
				_, thenErr := then(object, goja.Undefined(), h.vm.ToValue(func(call goja.FunctionCall) goja.Value {
					if runtime, ok := h.api.(*Runtime); ok {
						runtime.report(&Error{Code: CodeCommandInvalid, Path: "commandUi." + name + "." + member, Detail: call.Argument(0).String()})
					}
					return goja.Undefined()
				}))
				if thenErr != nil {
					return thenErr
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return exportValue(value), nil
}

type commandCancellation struct{ cancel <-chan struct{} }

// invokeUI keeps callable results and Promise continuations on the owning VM lane.
func (h *gojaHost) invokeUI(callable goja.Callable, args []any, complete func(goja.Value, error)) error {
	return h.flight(func() error {
		values := make([]goja.Value, 0, len(args))
		var done sync.Once
		finish := func(value goja.Value, err error) { done.Do(func() { complete(value, err) }) }
		for _, arg := range args {
			if signal, ok := arg.(commandCancellation); ok {
				if err := installSessionsAbort(h.vm); err != nil {
					return err
				}
				constructor, ok := goja.AssertConstructor(h.vm.Get("AbortController"))
				if !ok {
					return fmt.Errorf("AbortController unavailable")
				}
				controller, err := constructor(nil)
				if err != nil {
					return err
				}
				values = append(values, controller.Get("signal"))
				abort, _ := goja.AssertFunction(controller.Get("abort"))
				cancel := func() { _, _ = abort(controller); finish(goja.Undefined(), contextmenus.ErrCancelled) }
				if signal.cancel != nil {
					select {
					case <-signal.cancel:
						cancel()
						return nil
					default:
					}
					go func(cancel <-chan struct{}, abort func()) {
						select {
						case <-cancel:
							h.queueCompletion(abort)
						case <-h.closedCh:
						}
					}(signal.cancel, cancel)
				}
			} else if value, ok := arg.(goja.Value); ok {
				values = append(values, value)
			} else {
				values = append(values, h.vm.ToValue(arg))
			}
		}
		value, err := callable(goja.Undefined(), values...)
		if err != nil {
			finish(goja.Undefined(), err)
			return nil
		}
		if sessionsPresent(value) {
			object := value.ToObject(h.vm)
			if then, ok := goja.AssertFunction(object.Get("then")); ok {
				_, err = then(object, h.vm.ToValue(func(call goja.FunctionCall) goja.Value { finish(call.Argument(0), nil); return goja.Undefined() }), h.vm.ToValue(func(call goja.FunctionCall) goja.Value {
					finish(goja.Undefined(), fmt.Errorf("%s", call.Argument(0).String()))
					return goja.Undefined()
				}))
				if err != nil {
					finish(goja.Undefined(), err)
				}
				return nil
			}
		}
		finish(value, nil)
		return nil
	})
}

func (h *gojaHost) commandSignal(cancel <-chan struct{}) (goja.Value, error) {
	if err := installSessionsAbort(h.vm); err != nil {
		return nil, err
	}
	constructor, _ := goja.AssertConstructor(h.vm.Get("AbortController"))
	controller, err := constructor(nil)
	if err != nil {
		return nil, err
	}
	abort, _ := goja.AssertFunction(controller.Get("abort"))
	if cancel != nil {
		select {
		case <-cancel:
			_, _ = abort(controller)
		default:
			go func() {
				select {
				case <-cancel:
					h.queueCompletion(func() { _, _ = abort(controller) })
				case <-h.closedCh:
				}
			}()
		}
	}
	return controller.Get("signal"), nil
}
