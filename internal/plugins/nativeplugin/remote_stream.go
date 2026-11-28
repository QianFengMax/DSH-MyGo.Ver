package nativeplugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/dop251/goja"
)

// RemoteStream is a Host-owned generation. Implementations perform I/O only;
// Goja values and promise settlement remain on the plugin's completion queue.
type RemoteStream interface {
	Next(context.Context) (any, bool, error)
	Send(context.Context, ...any) error
	End(context.Context) error
	Close() error
}

type remoteAbortWireCause struct {
	reason any
	has    bool
}

func (cause remoteAbortWireCause) Error() string                   { return "Remote request cancelled" }
func (cause remoteAbortWireCause) RemoteCancelReason() (any, bool) { return cause.reason, cause.has }

// remoteInvocation owns cancellation metadata on the VM lane. Only its JSON-safe
// projection enters context cancellation; the original Goja value never leaves
// the owner and is used only to reject a pending iterator read.
type remoteInvocation struct {
	ctx            context.Context
	cancel         context.CancelCauseFunc
	binding        *ServiceBinding
	task           uint64
	detach         func()
	finished       bool
	cancelMu       sync.Mutex
	cancelled      bool
	abortReason    goja.Value
	hasAbortReason bool
	abortHandler   func(goja.Value)
}

// Called only by the VM owner. Signal listeners cancel native work; workers
// never inspect the signal object or call flight to infer ownership.
func (r *Runtime) remoteInvocation(vm *goja.Runtime, callerCtx *goja.Object, signal goja.Value, contextName string) (*remoteInvocation, error) {
	host, ok := r.logic.(*gojaHost)
	if !ok {
		return nil, errors.New("Remote requires a native VM owner")
	}
	parent := context.Background()
	if host.sessions != nil {
		if generation := host.sessions.scopeGeneration(callerCtx); generation != nil {
			parent = generation.ctx
		}
	}
	ctx, cancel := context.WithCancelCause(parent)
	invocation := &remoteInvocation{ctx: ctx, cancel: cancel, binding: host.ownerServiceBinding(), detach: func() {}}
	// Binding task cleanup runs on this VM owner, including Runtime.Close.
	invocation.task, ok = invocation.binding.addTask(invocation.closeOwner)
	if !ok {
		cancel(nil)
		return nil, errors.New("Remote caller is disposed")
	}
	if sessionsPresent(signal) {
		object, ok := signal.(*goja.Object)
		if !ok {
			invocation.finish()
			return nil, errors.New("Remote cancellation argument must be an AbortSignal")
		}
		add, addOK := goja.AssertFunction(object.Get("addEventListener"))
		remove, removeOK := goja.AssertFunction(object.Get("removeEventListener"))
		if !addOK || !removeOK || !sessionsPresent(object.Get("aborted")) {
			invocation.finish()
			return nil, errors.New("Remote cancellation argument must be an AbortSignal")
		}
		listener := vm.ToValue(func() {
			reason := object.Get("reason")
			projection, hasProjection := nativeRemoteAbortProjection(vm, reason)
			invocation.abort(reason, projection, hasProjection)
		})
		if _, err := add(object, vm.ToValue("abort"), listener); err != nil {
			invocation.finish()
			return nil, err
		}
		invocation.detach = func() { _, _ = remove(object, vm.ToValue("abort"), listener) }
		if object.Get("aborted").ToBoolean() {
			reason := object.Get("reason")
			projection, hasProjection := nativeRemoteAbortProjection(vm, reason)
			invocation.abort(reason, projection, hasProjection)
		}
	}
	if contextName != "" {
		if source, ok := r.hostService("typertContexts"); ok {
			if registry, ok := source.(*TypertContextRegistry); ok {
				if entry := registry.get(contextName); entry != nil {
					providerDone := entry.done
					go func() {
						select {
						case <-providerDone:
							invocation.cancelQuiet()
						case <-ctx.Done():
						}
					}()
				}
			}
		}
	}
	return invocation, nil
}

func (invocation *remoteInvocation) abort(reason goja.Value, projection any, hasProjection bool) {
	invocation.cancelMu.Lock()
	if invocation.cancelled || invocation.ctx.Err() != nil {
		invocation.cancelled = true
		invocation.cancelMu.Unlock()
		return
	}
	invocation.cancelled = true
	invocation.abortReason = reason
	invocation.hasAbortReason = true
	handler := invocation.abortHandler
	if hasProjection {
		invocation.cancel(remoteAbortWireCause{reason: projection, has: true})
	} else {
		invocation.cancel(nil)
	}
	invocation.cancelMu.Unlock()
	if handler != nil {
		handler(reason)
	}
}

func (invocation *remoteInvocation) setAbortHandler(handler func(goja.Value)) {
	invocation.cancelMu.Lock()
	invocation.abortHandler = handler
	reason, hasReason := invocation.abortReason, invocation.hasAbortReason
	invocation.cancelMu.Unlock()
	if hasReason && handler != nil {
		handler(reason)
	}
}

func (invocation *remoteInvocation) cancelQuiet() {
	invocation.cancelMu.Lock()
	if !invocation.cancelled {
		invocation.cancelled = true
		invocation.cancel(nil)
	}
	invocation.cancelMu.Unlock()
}

func (invocation *remoteInvocation) closeOwner() {
	invocation.cancelQuiet()
	invocation.detach()
	invocation.cancelMu.Lock()
	invocation.abortHandler = nil
	invocation.abortReason = nil
	invocation.hasAbortReason = false
	invocation.cancelMu.Unlock()
}

func (invocation *remoteInvocation) finish() {
	if invocation.finished {
		return
	}
	invocation.finished = true
	invocation.closeOwner()
	invocation.binding.removeTask(invocation.task)
}

func nativeRemoteAbortProjection(vm *goja.Runtime, reason goja.Value) (any, bool) {
	if reason == nil || goja.IsUndefined(reason) {
		return nil, false
	}
	// Validate with the installed carrier's lossless JSON rule, and serialize
	// entirely on the owner. Errors use the bridge's code/message/details
	// projection; an unrepresentable sentinel still stays exact in this VM.
	projector, err := vm.RunString(nativeRemoteUplinkValidation + `
	(function(reason) {
		if (isRemoteJsonValue(reason)) return JSON.stringify(reason);
		if (!(reason instanceof Error)) return undefined;
		if (reason.name === "AbortError" && reason.message === "The operation was aborted") return undefined;
		var error = {code: typeof reason.code === "string" ? reason.code : "runtime/error", message: typeof reason.message === "string" ? reason.message : String(reason), name: typeof reason.name === "string" ? reason.name : "Error"};
		if (isRemoteJsonValue(reason.details)) error.details = reason.details;
		return JSON.stringify(error);
	});`)
	if err != nil {
		return nil, false
	}
	project, ok := goja.AssertFunction(projector)
	if !ok {
		return nil, false
	}
	raw, err := project(goja.Undefined(), reason)
	if err != nil || goja.IsUndefined(raw) {
		return nil, false
	}
	var projection any
	if err = json.Unmarshal([]byte(raw.String()), &projection); err != nil {
		return nil, false
	}
	return projection, true
}

type remoteStreamRead struct {
	value any
	done  bool
}
type remoteStreamWaiter struct{ resolve, reject func(any) error }
type remoteStreamControl struct {
	args []any
	end  bool
}
type nativeRemoteStream struct {
	vm                                                                *goja.Runtime
	host                                                              *gojaHost
	helpers                                                           *nativeRemoteHelpers
	carrierDone                                                       <-chan struct{}
	invocation                                                        *remoteInvocation
	source                                                            RemoteStream
	disposed, terminal, consumed, reading, controlBusy, ended, primed bool
	failure                                                           error
	failureValue                                                      goja.Value
	hasFailureValue                                                   bool
	ready                                                             *remoteStreamRead
	waiting                                                           []remoteStreamWaiter
	controls                                                          []remoteStreamControl
}

func (r *Runtime) remoteStreamHandle(vm *goja.Runtime, invocation *remoteInvocation, payload map[string]any, contextName string, identityWork func() (any, error), helpers *nativeRemoteHelpers) goja.Value {
	host := r.logic.(*gojaHost)
	stream := &nativeRemoteStream{vm: vm, host: host, invocation: invocation, helpers: helpers}
	face := vm.NewObject()
	validator, err := vm.RunString(nativeRemoteUplinkValidation)
	if err != nil {
		panic(err)
	}
	isUplink, _ := goja.AssertFunction(validator)
	_ = face.Set("dispose", func() { stream.dispose() })
	_ = face.Set("send", func(call goja.FunctionCall) goja.Value {
		if stream.terminal || stream.disposed || stream.ended {
			panic(vm.NewTypeError("Remote stream uplink is closed"))
		}
		valid, err := isUplink(goja.Undefined(), call.Argument(0))
		if err != nil || !valid.ToBoolean() {
			panic(vm.NewTypeError("Remote uplink must be lossless JSON"))
		}
		var args []any
		if !goja.IsUndefined(call.Argument(0)) {
			args = []any{exportValue(call.Argument(0))}
		}
		if len(stream.controls) >= 128 {
			panic(vm.NewTypeError("Remote stream uplink queue is full"))
		}
		stream.controls = append(stream.controls, remoteStreamControl{args: args})
		stream.flushControl()
		return goja.Undefined()
	})
	_ = face.Set("end", func() {
		if stream.terminal || stream.disposed || stream.ended {
			return
		}
		stream.ended = true
		stream.controls = append(stream.controls, remoteStreamControl{end: true})
		stream.flushControl()
	})
	symbol := vm.Get("Symbol").ToObject(vm).Get("asyncIterator").(*goja.Symbol)
	_ = face.SetSymbol(symbol, vm.ToValue(func() goja.Value {
		if stream.consumed {
			panic(vm.NewTypeError("Remote stream has one consumer"))
		}
		stream.consumed = true
		iterator := vm.NewObject()
		_ = iterator.Set("next", func() goja.Value { return stream.next() })
		_ = iterator.Set("return", func() goja.Value { stream.dispose(); return stream.donePromise() })
		return iterator
	}))
	invocation.setAbortHandler(stream.failAbort)
	if stream.terminal {
		return face
	}
	go func() {
		<-invocation.ctx.Done()
		host.queueCompletion(func() {
			if !stream.terminal && !stream.disposed {
				stream.fail(invocation.ctx.Err())
			}
		})
	}()
	host.scheduleHostCall(func() (any, error) {
		if identityWork != nil {
			identity, err := identityWork()
			if err != nil {
				return nil, err
			}
			payload["context"] = map[string]any{"name": contextName, "identity": identity}
		}
		if err := invocation.ctx.Err(); err != nil {
			return nil, err
		}
		if r.options.Host.OpenRemoteStream == nil {
			return nil, errors.New("Host does not support Remote streams")
		}
		return r.options.Host.OpenRemoteStream(invocation.ctx, payload)
	}, func(value any, err error) {
		if err != nil {
			if !stream.disposed {
				stream.fail(err)
			}
			return
		}
		source, ok := value.(RemoteStream)
		if !ok {
			stream.fail(errors.New("Host returned an invalid Remote stream"))
			return
		}
		if stream.disposed || stream.terminal {
			host.scheduleHostCall(func() (any, error) { return nil, source.Close() }, func(any, error) {})
			return
		}
		stream.source = source
		if transport, ok := source.(interface{ CarrierDone() <-chan struct{} }); ok {
			stream.carrierDone = transport.CarrierDone()
		}
		if helpers != nil {
			if err := helpers.observe(source); err != nil {
				stream.fail(err)
				return
			}
		}
		if stream.disposed || stream.terminal {
			host.scheduleHostCall(func() (any, error) { return nil, source.Close() }, func(any, error) {})
			return
		}
		stream.flushControl()
		stream.read() // The installed handle eagerly primes its first item.
	})
	return face
}

func (stream *nativeRemoteStream) donePromise() goja.Value {
	promise, resolve, _ := stream.vm.NewPromise()
	_ = resolve(map[string]any{"done": true})
	return stream.vm.ToValue(promise)
}
func (stream *nativeRemoteStream) next() goja.Value {
	if stream.disposed || (stream.terminal && stream.failure == nil && !stream.hasFailureValue) {
		return stream.donePromise()
	}
	promise, resolve, reject := stream.vm.NewPromise()
	stream.waiting = append(stream.waiting, remoteStreamWaiter{resolve, reject})
	stream.deliver()
	stream.read()
	return stream.vm.ToValue(promise)
}
func (stream *nativeRemoteStream) read() {
	if stream.source == nil || stream.reading || stream.ready != nil || stream.terminal || stream.disposed {
		return
	}
	if stream.primed && len(stream.waiting) == 0 {
		return
	}
	stream.primed = true
	stream.reading = true
	source, ctx := stream.source, stream.invocation.ctx
	stream.host.scheduleHostCall(func() (any, error) {
		value, done, err := source.Next(ctx)
		return remoteStreamRead{value, done}, err
	}, func(value any, err error) {
		stream.reading = false
		if stream.disposed || stream.terminal {
			return
		}
		if err != nil {
			stream.fail(err)
			return
		}
		result := value.(remoteStreamRead)
		stream.ready = &result
		if result.done {
			stream.terminal = true
			stream.finish()
		}
		stream.deliver()
	})
}
func (stream *nativeRemoteStream) deliver() {
	for len(stream.waiting) > 0 {
		waiter := stream.waiting[0]
		if stream.disposed {
			stream.waiting = stream.waiting[1:]
			_ = waiter.resolve(map[string]any{"done": true})
			continue
		}
		if stream.hasFailureValue {
			stream.waiting = stream.waiting[1:]
			reason := stream.failureValue
			stream.failureValue = nil
			stream.hasFailureValue = false
			_ = waiter.reject(reason)
			continue
		}
		if stream.failure != nil {
			stream.waiting = stream.waiting[1:]
			_ = waiter.reject(stream.errorValue(stream.failure))
			stream.failure = nil
			continue
		}
		if stream.ready != nil {
			result := stream.ready
			stream.ready = nil
			stream.waiting = stream.waiting[1:]
			if result.done {
				stream.terminal = true
				stream.finish()
				_ = waiter.resolve(map[string]any{"done": true})
			} else {
				value, err := nativeWireValue(stream.vm, result.value)
				if err != nil {
					stream.terminal = true
					stream.finish()
					_ = waiter.reject(remoteErrorValue(stream.vm, err))
					continue
				}
				item := stream.vm.NewObject()
				_ = item.Set("done", false)
				_ = item.Set("value", value)
				_ = waiter.resolve(item)
			}
			continue
		}
		if stream.terminal {
			stream.waiting = stream.waiting[1:]
			_ = waiter.resolve(map[string]any{"done": true})
			continue
		}
		break
	}
	if len(stream.waiting) > 0 {
		stream.read()
	}
}
func (stream *nativeRemoteStream) fail(err error) {
	if stream.terminal || stream.disposed {
		return
	}
	stream.terminal = true
	stream.failure = err
	stream.failureValue = nil
	stream.hasFailureValue = false
	stream.ready = nil
	stream.finish()
	stream.deliver()
}
func (stream *nativeRemoteStream) failAbort(reason goja.Value) {
	if stream.terminal || stream.disposed {
		return
	}
	stream.terminal = true
	stream.failure = nil
	stream.failureValue = reason
	stream.hasFailureValue = true
	stream.ready = nil
	stream.finish()
	stream.deliver()
}
func (stream *nativeRemoteStream) dispose() {
	if stream.disposed {
		return
	}
	stream.disposed = true
	stream.ready = nil
	stream.failure = nil
	stream.failureValue = nil
	stream.hasFailureValue = false
	stream.finish()
	stream.deliver()
}
func (stream *nativeRemoteStream) finish() {
	stream.controls = nil
	stream.invocation.finish()
	if stream.source != nil {
		source := stream.source
		stream.source = nil
		stream.host.scheduleHostCall(func() (any, error) { return nil, source.Close() }, func(any, error) {})
	}
}
func (stream *nativeRemoteStream) flushControl() {
	if stream.source == nil || stream.controlBusy || len(stream.controls) == 0 || stream.terminal || stream.disposed {
		return
	}
	control := stream.controls[0]
	stream.controls = stream.controls[1:]
	stream.controlBusy = true
	source, ctx := stream.source, stream.invocation.ctx
	stream.host.scheduleHostCall(func() (any, error) {
		if control.end {
			return nil, source.End(ctx)
		}
		return nil, source.Send(ctx, control.args...)
	}, func(_ any, err error) {
		stream.controlBusy = false
		if err != nil {
			stream.fail(err)
			return
		}
		stream.flushControl()
	})
}

func remoteErrorValue(vm *goja.Runtime, err error) goja.Value {
	code, message, details := remoteFailure(err)
	result := vm.NewObject()
	setRemoteFailure(vm, result, code, message, details)
	return result.Get("error")
}

func installRemoteAbortComposition(vm *goja.Runtime) {
	_, err := vm.RunString(`(function(){if(typeof Symbol.asyncIterator!=='symbol')Object.defineProperty(Symbol,'asyncIterator',{value:Symbol('Symbol.asyncIterator')});if(typeof AbortSignal.any==='function')return;AbortSignal.any=function(signals){var controller=new AbortController(),records=[];function finish(signal){if(controller.signal.aborted)return;controller.abort(signal.reason);records.forEach(function(record){record.signal.removeEventListener('abort',record.callback)});records=[]}signals.forEach(function(signal){if(!signal||typeof signal.addEventListener!=='function')throw new TypeError('Expected AbortSignal');if(signal.aborted){finish(signal);return}if(controller.signal.aborted)return;var callback=function(){finish(signal)};records.push({signal:signal,callback:callback});signal.addEventListener('abort',callback)});return controller.signal}})();`)
	if err != nil {
		panic(vm.NewGoError(fmt.Errorf("Remote AbortSignal composition: %w", err)))
	}
}

// Same lossless boundary check as the installed dsh-typert-protocol json-value.js.
const nativeRemoteUplinkValidation = `/**
 * Lossless JSON checks every Remote carrier shares: the Client handle before it
 * queues an uplink item, the Gateway at its wire and codec-less uplink
 * boundaries, and the in-process mock.
 */
/**
 * Test whether a value crosses JSON transport without coercion or omission.
 * @param value - candidate boundary value.
 * @returns whether the value is losslessly JSON-compatible.
 */
function isRemoteJsonValue(value) {
    return visitJsonValue(value, new Set());
}
/**
 * Test whether a value may travel as one uplink item: a lossless JSON value, or
 * a top-level undefined, which the wire carries as an item frame without
 * value. Nested undefined, NaN, and infinities stay rejected.
 * @param value - candidate uplink item.
 * @returns whether the item crosses every carrier unchanged.
 */
function isRemoteUplinkItem(value) {
    return value === undefined || isRemoteJsonValue(value);
}
function visitJsonValue(value, ancestors) {
    if (value === null || typeof value === 'string' || typeof value === 'boolean')
        return true;
    if (typeof value === 'number')
        return Number.isFinite(value) && !Object.is(value, -0);
    if (typeof value !== 'object')
        return false;
    if (ancestors.has(value))
        return false;
    ancestors.add(value);
    try {
        if (Array.isArray(value)) {
            if (Object.getPrototypeOf(value) !== Array.prototype
                || Reflect.ownKeys(value).length !== value.length + 1)
                return false;
            for (let index = 0; index < value.length; index++) {
                if (!Object.hasOwn(value, index) || !visitJsonValue(value[index], ancestors))
                    return false;
            }
            return true;
        }
        const prototype = Object.getPrototypeOf(value);
        if (prototype !== Object.prototype && prototype !== null)
            return false;
        for (const key of Reflect.ownKeys(value)) {
            if (typeof key !== 'string')
                return false;
            const descriptor = Object.getOwnPropertyDescriptor(value, key);
            if (descriptor?.enumerable !== true || !visitJsonValue(Reflect.get(value, key), ancestors))
                return false;
        }
        return true;
    }
    finally {
        ancestors.delete(value);
    }
}
isRemoteUplinkItem;`

func (stream *nativeRemoteStream) errorValue(err error) goja.Value {
	if stream.helpers != nil {
		return stream.helpers.errorValue(err, stream.carrierDone)
	}
	return remoteErrorValue(stream.vm, err)
}
