package nativeplugin

import (
	"context"
	_ "embed"
	"errors"

	"github.com/dop251/goja"
)

//go:embed remote_stream_helpers.js
var nativeRemoteStreamHelperScript string

// The only generation authority is the existing transport's closed channel.
// All observers and SDK callbacks run on the VM owner, as other native sources do.
type nativeRemoteHelpers struct {
	root         *nativeRemoteRoot
	owner        *gojaHost
	lifetime     *remoteInvocation
	factory      *goja.Object
	open         goja.Callable
	carrierError goja.Callable
	connection   *goja.Object
	snapshot     goja.Value
	done         <-chan struct{}
	stop         context.CancelFunc
	subscribed   bool
	unsubscribe  func()
	next         uint64
	listeners    map[uint64]goja.Callable
	face         goja.Value
	closed       bool
}

func (root *nativeRemoteRoot) streamFactory() goja.Value {
	if root.helpers != nil {
		return root.helpers.face
	}
	vm := root.vm
	lifetime, err := root.runtime.remoteInvocation(vm, root.callerCtx, goja.Undefined(), "")
	if err != nil {
		panic(vm.NewGoError(err))
	}
	value, err := vm.RunString(nativeRemoteStreamHelperScript)
	if err != nil {
		lifetime.finish()
		panic(vm.NewGoError(err))
	}
	factory := value.ToObject(vm)
	helpers := &nativeRemoteHelpers{root: root, owner: root.runtime.logic.(*gojaHost), lifetime: lifetime, factory: factory, snapshot: goja.Undefined(), listeners: make(map[uint64]goja.Callable)}
	helpers.open, _ = goja.AssertFunction(factory.Get("open"))
	helpers.carrierError, _ = goja.AssertFunction(factory.Get("carrierError"))
	generation := vm.NewObject()
	_ = generation.Set("getSnapshot", func() goja.Value { return helpers.snapshot })
	_ = generation.Set("subscribe", func(call goja.FunctionCall) goja.Value {
		listener, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(vm.NewTypeError("Remote generation.subscribe requires a callback"))
		}
		helpers.next++
		id := helpers.next
		helpers.listeners[id] = listener
		return vm.ToValue(func() { delete(helpers.listeners, id) })
	})
	connection := vm.NewObject()
	_ = connection.Set("generation", generation)
	helpers.connection = connection
	helpers.face = vm.ToValue(func(call goja.FunctionCall) goja.Value {
		result, err := helpers.open(factory, connection, call.Argument(0))
		if err != nil {
			panic(err)
		}
		object := result.ToObject(vm)
		invocation, err := root.runtime.remoteInvocation(vm, root.callerCtx, object.Get("signal"), "")
		if err != nil {
			panic(vm.NewGoError(err))
		}
		// Dispose an SDK generation only through the completion owner. Closing the
		// native scope independently cancels the real active Go stream immediately.
		go func() {
			<-invocation.ctx.Done()
			helpers.owner.queueCompletion(func() {
				if helpers.closed {
					return
				}
				if dispose, ok := goja.AssertFunction(object.Get("dispose")); ok {
					if _, err := dispose(object); err != nil {
						root.runtime.report(&Error{Code: CodeLogicCall, Path: "remote.$stream.dispose", Detail: err.Error()})
					}
				}
				invocation.finish()
			})
		}()
		return result
	})
	lifetime.binding.OnDispose(helpers.dispose)
	root.helpers = helpers
	if subscribe := root.runtime.options.Host.SubscribeRemoteGeneration; subscribe != nil {
		helpers.subscribed = true
		helpers.unsubscribe = subscribe(func(done <-chan struct{}) {
			helpers.owner.queueCompletion(func() {
				if !helpers.closed {
					helpers.observeDone(done)
				}
			})
		})
	}
	return helpers.face
}

func (helpers *nativeRemoteHelpers) observe(source RemoteStream) error {
	transport, ok := source.(interface{ CarrierDone() <-chan struct{} })
	if !ok || transport.CarrierDone() == nil {
		return errors.New("Remote helper requires the native transport generation source")
	}
	// Once attached, only the application owner may publish a replacement. A
	// late stream-open completion from the old client cannot overwrite it.
	if !helpers.subscribed {
		helpers.observeDone(transport.CarrierDone())
	}
	return nil
}

func (helpers *nativeRemoteHelpers) observeDone(done <-chan struct{}) {
	if helpers.done == done {
		return
	}
	if helpers.stop != nil {
		helpers.stop()
		helpers.stop = nil
	}
	helpers.done = done
	helpers.snapshot = goja.Undefined()
	if done == nil {
		helpers.notify()
		return
	}
	select {
	case <-done:
		helpers.notify()
		return
	default:
	}
	// The opaque snapshot changes only with the actual Client.done identity.
	helpers.snapshot = helpers.root.vm.NewObject()
	helpers.notify()
	ctx, cancel := context.WithCancel(helpers.lifetime.ctx)
	helpers.stop = cancel
	go func() {
		select {
		case <-done:
			helpers.owner.queueCompletion(func() {
				if !helpers.closed && helpers.done == done {
					helpers.snapshot = goja.Undefined()
					helpers.notify()
				}
			})
		case <-ctx.Done():
		}
	}()
}
func (helpers *nativeRemoteHelpers) notify() {
	callbacks := make([]goja.Callable, 0, len(helpers.listeners))
	for _, listener := range helpers.listeners {
		callbacks = append(callbacks, listener)
	}
	for _, listener := range callbacks {
		if _, err := listener(goja.Undefined()); err != nil {
			helpers.root.runtime.report(&Error{Code: CodeLogicCall, Path: "remote.$stream.generation", Detail: err.Error()})
		}
	}
}
func (helpers *nativeRemoteHelpers) errorValue(err error, carrier <-chan struct{}) goja.Value {
	if failure, ok := err.(interface{ CarrierDone() <-chan struct{} }); carrier == nil && ok {
		carrier = failure.CarrierDone()
	}
	if carrier == nil {
		carrier = helpers.done
	}
	if carrier != nil {
		select {
		case <-carrier:
			// Invalidate before the SDK catches this carrier error. The separate
			// closed-channel observer may still be queued behind this completion.
			if helpers.done == carrier {
				helpers.snapshot = goja.Undefined()
				helpers.notify()
			}
			if value, callErr := helpers.carrierError(helpers.factory, helpers.root.vm.ToValue(err.Error())); callErr == nil {
				return value
			}
		default:
		}
	}
	return remoteErrorValue(helpers.root.vm, err)
}

func (helpers *nativeRemoteHelpers) dispose() {
	if helpers.closed {
		return
	}
	helpers.closed = true
	if helpers.unsubscribe != nil {
		helpers.unsubscribe()
		helpers.unsubscribe = nil
	}
	if helpers.stop != nil {
		helpers.stop()
		helpers.stop = nil
	}
	helpers.lifetime.finish()
	helpers.listeners = nil
	helpers.root.helpers = nil
	helpers.factory = nil
	helpers.connection = nil
	helpers.face = goja.Undefined()
	helpers.snapshot = goja.Undefined()
}
