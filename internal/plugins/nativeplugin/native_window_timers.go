package nativeplugin

import (
	"time"

	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
)

type nativeDOMTimer struct {
	window *ui.Context
	owner  string
	due    time.Time
	call   goja.Callable
	args   []goja.Value
}

func (dom *nativeDocument) setWindowTimeout(call goja.FunctionCall) goja.Value {
	callback, ok := goja.AssertFunction(call.Argument(0))
	if !ok {
		panic(dom.vm.NewTypeError("window.setTimeout requires a function"))
	}
	window := dom.frameWindow
	if runtime, ok := dom.host.api.(*Runtime); ok {
		for _, slot := range runtime.nativeEventRefs(nil, dom.owner) {
			window = slot.window
			break
		}
	}
	if window == nil {
		panic(dom.vm.NewTypeError("window.setTimeout has no live native window"))
	}
	delay := timerDelay(call.Argument(1))
	dom.timerNext++
	id := dom.timerNext
	dom.timerEntries[id] = &nativeDOMTimer{window: window, owner: dom.owner, due: dom.now.Add(delay), call: callback, args: append([]goja.Value(nil), call.Arguments[2:]...)}
	window.After(delay)
	return dom.vm.ToValue(id)
}

func (r *Runtime) nativeFrameClock(c *ui.Context, fire bool) {
	r.mu.Lock()
	logic := r.logic
	r.mu.Unlock()
	host, ok := logic.(*gojaHost)
	if !ok {
		return
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	if host.closed || !host.started || host.nativeDOM == nil {
		return
	}
	dom := host.nativeDOM
	dom.now, dom.frameWindow = c.Now(), c
	if !fire {
		return
	}
	leave := host.enterVMExecution()
	defer leave()
	defer endCommandVMJob(host.vm)
	var ready []int64
	for id, timer := range dom.timerEntries {
		if timer.window != c {
			continue
		}
		if !timer.due.After(dom.now) {
			ready = append(ready, id)
		} else {
			c.After(timer.due.Sub(dom.now))
		}
	}
	for _, id := range ready {
		timer := dom.timerEntries[id]
		delete(dom.timerEntries, id)
		if len(r.nativeEventRefs(c, timer.owner)) == 0 {
			continue
		}
		dom.owner = timer.owner
		if _, err := timer.call(dom.window, timer.args...); err != nil {
			r.report(&Error{Code: CodeLogicCall, Path: "window.setTimeout", Detail: describeJSError(err)})
		}
	}
}
