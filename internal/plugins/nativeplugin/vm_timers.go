package nativeplugin

import (
	"github.com/dop251/goja"
	"math"
	"time"
)

// vmTimers belongs to one VM. Its entries are read and changed only on the host lane.
// Timer goroutines carry an id to queueCompletion, never JS values or VM calls.
type vmTimers struct {
	vm      *goja.Runtime
	next    int64
	entries map[int64]*vmTimer
	closed  bool
}

type vmTimer struct {
	clock    *time.Timer
	callback goja.Callable
	args     []goja.Value
}

func (h *gojaHost) installTimers(vm *goja.Runtime) error {
	h.closeTimers()
	timers := &vmTimers{vm: vm, entries: make(map[int64]*vmTimer)}
	h.timers = timers
	if err := vm.Set("setTimeout", func(call goja.FunctionCall) goja.Value {
		if timers.closed {
			panic(vm.NewTypeError("timer VM is disposed"))
		}
		callback, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(vm.NewTypeError("setTimeout callback must be a function"))
		}
		delay := timerDelay(call.Argument(1))
		timers.next++
		id := timers.next
		entry := &vmTimer{callback: callback}
		if len(call.Arguments) > 2 {
			entry.args = append([]goja.Value(nil), call.Arguments[2:]...)
		}
		timers.entries[id] = entry
		entry.clock = time.AfterFunc(delay, func() { h.queueCompletion(func() { h.fireTimer(timers, id) }) })
		return vm.ToValue(id)
	}); err != nil {
		h.closeTimers()
		return err
	}
	if err := vm.Set("clearTimeout", func(call goja.FunctionCall) goja.Value {
		timers.clear(call.Argument(0).ToInteger())
		return goja.Undefined()
	}); err != nil {
		h.closeTimers()
		return err
	}
	return nil
}

// HTML timers convert delay through signed WebIDL long, then clamp negative values.
func timerDelay(value goja.Value) time.Duration {
	number := value.ToFloat()
	if math.IsNaN(number) || math.IsInf(number, 0) || number == 0 {
		return 0
	}
	number = math.Mod(math.Trunc(number), 4294967296)
	if number < 0 {
		number += 4294967296
	}
	if number >= 2147483648 {
		number -= 4294967296
	}
	if number < 0 {
		number = 0
	}
	return time.Duration(number) * time.Millisecond
}

func (timers *vmTimers) clear(id int64) {
	entry := timers.entries[id]
	if entry == nil {
		return
	}
	delete(timers.entries, id)
	entry.clock.Stop()
	entry.callback = nil
	entry.args = nil
}

func (h *gojaHost) closeTimers() {
	if h.timers == nil {
		return
	}
	timers := h.timers
	timers.closed = true
	for id := range timers.entries {
		timers.clear(id)
	}
	h.timers = nil
}

func (h *gojaHost) fireTimer(timers *vmTimers, id int64) {
	if timers.closed || h.closed || h.vm != timers.vm {
		return
	}
	entry := timers.entries[id]
	if entry == nil {
		return
	}
	delete(timers.entries, id)
	_, err := entry.callback(timers.vm.GlobalObject(), entry.args...)
	entry.callback = nil
	entry.args = nil
	if err != nil && h.api != nil {
		h.api.Log("setTimeout callback: " + describeJSError(err))
	}
}
