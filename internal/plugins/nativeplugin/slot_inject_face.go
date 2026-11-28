package nativeplugin

import (
	"fmt"
	"strconv"

	"github.com/dop251/goja"
)

// slot_inject_js.go is the JS half of ctx.slots.inject (slot_inject.go owns the
// cascade): arming one controller for a goja callback, and turning the value the
// callback returned into the disposers the cascade tears down.

// maxSlotInjectYields bounds how many values one generator callback may yield
// before the runtime treats it as a runaway iterable.
const maxSlotInjectYields = 1024

// slotFlightHost is the optional LogicHost capability deferred work needs: run a
// function against the module under the engine's own lock. The goja engine
// implements it; an engine that cannot defer reports that instead of silently
// dropping the wait.
type slotFlightHost interface {
	flight(fn func() error) error
}

// armSlotInjectFace turns one ctx.slots.inject(name, callback) call into a
// controller. The callback runs under the engine lock: immediately while the
// apply replay holds it (the declaration already exists, the official
// synchronous case), and otherwise when a declaration commits.
func (r *Runtime) armSlotInjectFace(vm *goja.Runtime, name, where string, callback goja.Callable) (func(), error) {
	host, canDefer := r.logic.(slotFlightHost)
	if !canDefer {
		return nil, &Error{
			Code:   CodeSlotOptionInvalid,
			Path:   where,
			Detail: "the logic engine cannot run a deferred callback, so the wait for the declaration could never resume",
		}
	}
	run := func() ([]func(), error) {
		var disposers []func()
		invoke := func() error {
			value, err := callback(goja.Undefined())
			if err != nil {
				return &Error{Code: CodeLogicCall, Path: where, Detail: describeJSError(err)}
			}
			drained, drainErr := r.slotInjectDisposers(vm, value, where)
			if drainErr != nil {
				return drainErr
			}
			disposers = drained
			return nil
		}
		if r.applyingNow() {
			return disposers, invoke()
		}
		return disposers, host.flight(invoke)
	}
	return r.beginSlotInject(name, where, run)
}

// slotInjectDisposers drains what one ctx.slots.inject callback returned: a
// disposer function, an array of them, the official generator form, or nothing.
// Every other value is a contract violation with the callback's location, never
// a silently ignored teardown.
func (r *Runtime) slotInjectDisposers(vm *goja.Runtime, value goja.Value, where string) ([]func(), error) {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil, nil
	}
	if callable, ok := goja.AssertFunction(value); ok {
		return []func(){r.slotInjectDisposer(callable, where)}, nil
	}
	object := value.ToObject(vm)
	if length := object.Get("length"); length != nil && !goja.IsUndefined(length) && !goja.IsNull(length) {
		count := int(length.ToInteger())
		disposers := make([]func(), 0, count)
		for index := 0; index < count; index++ {
			item := object.Get(strconv.Itoa(index))
			callable, ok := goja.AssertFunction(item)
			if !ok {
				return nil, &Error{
					Code:   CodeSlotOptionInvalid,
					Path:   where,
					Detail: fmt.Sprintf("the callback returned an array whose item %d is not a disposer function", index),
				}
			}
			disposers = append(disposers, r.slotInjectDisposer(callable, where))
		}
		return disposers, nil
	}
	if nextValue := object.Get("next"); nextValue != nil {
		if next, ok := goja.AssertFunction(nextValue); ok {
			return r.drainSlotInjectIterator(vm, next, where)
		}
	}
	return nil, &Error{
		Code:   CodeSlotOptionInvalid,
		Path:   where,
		Detail: "the callback must return a disposer function or an iterable of disposers (the official generator form)",
	}
}

// drainSlotInjectIterator runs one generator callback to completion, collecting
// each yielded disposer. The official form yields one teardown per contribution
// so a multi-contribution install rolls back atomically.
func (r *Runtime) drainSlotInjectIterator(vm *goja.Runtime, next goja.Callable, where string) ([]func(), error) {
	disposers := make([]func(), 0, 2)
	for step := 0; step < maxSlotInjectYields; step++ {
		value, err := next(goja.Undefined())
		if err != nil {
			return nil, &Error{Code: CodeLogicCall, Path: where, Detail: describeJSError(err)}
		}
		stepValue := value.ToObject(vm)
		if done := stepValue.Get("done"); done != nil && done.ToBoolean() {
			return disposers, nil
		}
		item := stepValue.Get("value")
		callable, ok := goja.AssertFunction(item)
		if !ok {
			return nil, &Error{
				Code:   CodeSlotOptionInvalid,
				Path:   where,
				Detail: fmt.Sprintf("the generator yielded a value at step %d that is not a disposer function", step),
			}
		}
		disposers = append(disposers, r.slotInjectDisposer(callable, where))
	}
	return nil, &Error{
		Code:   CodeSlotOptionInvalid,
		Path:   where,
		Detail: fmt.Sprintf("the callback's generator yielded more than %d disposers", maxSlotInjectYields),
	}
}

// slotInjectDisposer wraps one JS disposer so the cascade can run it later: the
// engine lock is taken again, and a failure reaches the plugin panel instead of
// being swallowed.
func (r *Runtime) slotInjectDisposer(callable goja.Callable, where string) func() {
	return func() {
		host, ok := r.logic.(slotFlightHost)
		if !ok {
			return
		}
		if err := host.flight(func() error {
			if _, err := callable(goja.Undefined()); err != nil {
				return &Error{Code: CodeLogicCall, Path: where, Detail: "a ctx.slots.inject disposer failed: " + describeJSError(err)}
			}
			return nil
		}); err != nil {
			r.report(err)
		}
	}
}
