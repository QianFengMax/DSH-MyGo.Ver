package nativeplugin

import (
	"context"
	"fmt"
	"github.com/dop251/goja"
	"sync"
)

type resourceVM struct {
	owner    *ResourceRegistry
	binding  *ServiceBinding
	sources  map[string]*goja.Object
	closed   bool
	cleanups map[uint64]func()
	next     uint64
	consume  goja.Callable
}

// BindNativeService gives one VM its stable public face over the host owner.
func (r *ResourceRegistry) BindNativeService(binding *ServiceBinding) any {
	vm := binding.VM()
	if err := installSessionsAbort(vm); err != nil {
		panic(vm.NewGoError(err))
	}
	runner, err := vm.RunString(resourceConsumeJS)
	if err != nil {
		panic(vm.NewGoError(err))
	}
	consume, _ := goja.AssertFunction(runner)
	view := &resourceVM{owner: r, binding: binding, sources: map[string]*goja.Object{}, cleanups: map[uint64]func(){}, consume: consume}
	binding.OnDispose(view.dispose)
	object := vm.NewObject()
	_ = object.Set("source", view.source)
	_ = object.Set("register", view.register)
	_ = object.Set("pin", view.pin)
	_ = object.Set("dispose", view.dispose)
	return object
}
func (v *resourceVM) check() {
	if v.closed {
		panic(v.binding.vm.NewGoError(fmt.Errorf("resources: VM face is disposed")))
	}
}
func (v *resourceVM) own(cleanup func()) func() {
	v.next++
	id := v.next
	v.cleanups[id] = cleanup
	var once sync.Once
	return func() { once.Do(func() { delete(v.cleanups, id); cleanup() }) }
}
func (v *resourceVM) dispose() {
	if v.closed {
		return
	}
	v.closed = true
	cleanups := v.cleanups
	v.cleanups = map[uint64]func(){}
	for _, cleanup := range cleanups {
		cleanup()
	}
	v.sources = nil
}
func (v *resourceVM) source(address string) *goja.Object {
	v.check()
	if source := v.sources[address]; source != nil {
		return source
	}
	vm := v.binding.vm
	source := v.owner.Source(address)
	object := vm.NewObject()
	var snapshot *ResourceSnapshot
	var value goja.Value
	var lastGood *resourceValue
	goodValue := goja.Undefined()
	_ = object.Set("getSnapshot", func() goja.Value {
		current := source.Snapshot()
		if current == snapshot {
			return value
		}
		next := vm.NewObject()
		_ = next.Set("status", current.Status)
		if current.value != lastGood {
			lastGood = current.value
			goodValue = goja.Undefined()
			if lastGood != nil {
				if lastGood.data == nil {
					goodValue = goja.Null()
				} else {
					var err error
					goodValue, err = resourceWireValue(vm, lastGood.data)
					if err != nil {
						panic(vm.NewGoError(err))
					}
				}
			}
		}
		_ = next.Set("value", goodValue)
		for key, item := range map[string]any{"failure": current.Failure} {
			member := goja.Undefined()
			if item != nil {
				var err error
				member, err = nativeWireValue(vm, item)
				if err != nil {
					panic(vm.NewGoError(err))
				}
			}
			_ = next.Set(key, member)
		}
		snapshot = current
		value = next
		return next
	})
	_ = object.Set("subscribe", func(call goja.FunctionCall) goja.Value {
		v.check()
		listener, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(vm.NewTypeError("resources: subscribe requires a listener"))
		}
		off := v.own(v.binding.Observe(source.Subscribe, func() {
			if !v.closed {
				if _, err := listener(goja.Undefined()); err != nil {
					v.report(err)
				}
			}
		}))
		return vm.ToValue(off)
	})
	v.sources[address] = object
	return object
}
func (v *resourceVM) report(err error) {
	if runtime, ok := v.binding.host.api.(*Runtime); ok {
		runtime.report(&Error{Code: CodeLogicCall, Path: "resources.open", Detail: err.Error()})
	}
}
func (v *resourceVM) register(call goja.FunctionCall) goja.Value {
	v.check()
	vm := v.binding.vm
	provider := call.Argument(0).ToObject(vm)
	protocol := provider.Get("protocol")
	if !sessionsPresent(protocol) {
		panic(vm.NewTypeError("resources: provider requires protocol"))
	}
	if _, ok := goja.AssertFunction(provider.Get("open")); !ok {
		panic(vm.NewTypeError("resources: provider requires open"))
	}
	dispose, err := v.owner.RegisterResource(ResourceProvider{Protocol: protocol.String(), Open: func(address string, ctx context.Context, emit func(ResourceFrame)) error {
		// The provider may belong to a different VM from the holder. Always enqueue;
		// entering it from a goroutine or a reentrant owner notification is unsafe.
		v.binding.host.queueCompletion(func() {
			if ctx.Err() != nil || !v.binding.active() || v.closed {
				return
			}
			err := v.binding.Call(func() {
				controller, err := vm.New(vm.Get("AbortController"))
				if err != nil {
					v.report(err)
					return
				}
				abort, _ := goja.AssertFunction(controller.Get("abort"))
				stop := context.AfterFunc(ctx, func() {
					v.binding.host.queueCompletion(func() {
						if v.binding.active() {
							if _, err := abort(controller); err != nil {
								v.report(err)
							}
						}
					})
				})
				v.binding.OnDispose(func() { stop() })
				_, err = v.consume(goja.Undefined(), provider, vm.ToValue(address), controller.Get("signal"), vm.ToValue(func(frame goja.Value) {
					if ctx.Err() != nil {
						return
					}
					item := frame.ToObject(vm)
					ok := item.Get("ok").ToBoolean()
					emit(ResourceFrame{OK: ok, Value: exportValue(item.Get("value")), Failure: exportValue(item.Get("error"))})
				}), vm.ToValue(func(problem goja.Value) {
					if ctx.Err() == nil {
						v.report(fmt.Errorf("provider %s: %s", protocol.String(), problem.String()))
					}
				}))
				if err != nil {
					v.report(err)
				}
			})
			if err != nil && ctx.Err() == nil {
				v.report(err)
			}
		})
		return nil
	}})
	if err != nil {
		panic(vm.NewGoError(err))
	}
	return vm.ToValue(v.own(dispose))
}
func (v *resourceVM) pin(call goja.FunctionCall) goja.Value {
	v.check()
	vm := v.binding.vm
	address := call.Argument(0).String()
	signal := sessionsObject(vm, call.Argument(1))
	if signal == nil {
		panic(vm.NewTypeError("resources: pin requires an AbortSignal"))
	}
	if value := signal.Get("aborted"); sessionsPresent(value) && value.ToBoolean() {
		return goja.Undefined()
	}
	add, ok := goja.AssertFunction(signal.Get("addEventListener"))
	if !ok {
		panic(vm.NewTypeError("resources: pin requires an AbortSignal"))
	}
	release, err := v.owner.hold(address, nil)
	if err != nil {
		panic(vm.NewGoError(err))
	}
	var listener goja.Value
	off := v.own(func() {
		if remove, ok := goja.AssertFunction(signal.Get("removeEventListener")); ok {
			_, _ = remove(signal, vm.ToValue("abort"), listener)
		}
		release()
	})
	listener = vm.ToValue(off)
	if _, err := add(signal, vm.ToValue("abort"), listener, vm.ToValue(map[string]any{"once": true})); err != nil {
		off()
		panic(err)
	}
	return goja.Undefined()
}

// resourceWireValue keeps transient byte buffers native while producing ordinary
// JavaScript objects for Store consumers; resource values are not persisted JSON.
func resourceWireValue(vm *goja.Runtime, value any) (goja.Value, error) {
	switch data := value.(type) {
	case []byte:
		bytes := append([]byte(nil), data...)
		return vm.New(vm.Get("Uint8Array"), vm.ToValue(vm.NewArrayBuffer(bytes)))
	case map[string]any:
		result := vm.NewObject()
		for key, item := range data {
			child, err := resourceWireValue(vm, item)
			if err != nil {
				return nil, err
			}
			if err := result.DefineDataProperty(key, child, goja.FLAG_TRUE, goja.FLAG_TRUE, goja.FLAG_TRUE); err != nil {
				return nil, err
			}
		}
		return result, nil
	case []any:
		items := make([]any, len(data))
		for index, item := range data {
			child, err := resourceWireValue(vm, item)
			if err != nil {
				return nil, err
			}
			items[index] = child
		}
		return vm.NewArray(items...), nil
	default:
		return nativeWireValue(vm, value)
	}
}

const resourceConsumeJS = `(function(provider,address,signal,emit,fail){
 var stream,iterator,done=false;
 function end(){signal.removeEventListener('abort',cancel);}
 function error(reason){done=true;end();fail(reason);}
 function cancel(){if(done)return;done=true;end();if(iterator&&typeof iterator.return==='function')Promise.resolve(iterator.return()).catch(fail);}
 try {
  stream=provider.open(address,{signal:signal});
  var create=stream[Symbol.asyncIterator]||stream[Symbol.iterator];
  if(typeof create!=='function')throw new TypeError('resources: open must return an AsyncIterable');
  iterator=create.call(stream);
  signal.addEventListener('abort',cancel,{once:true});
  function step(){
   if(signal.aborted){cancel();return;}
   var result;try{result=iterator.next();}catch(reason){error(reason);return;}
   Promise.resolve(result).then(function(item){
    if(signal.aborted){cancel();return;}
    if(item.done){done=true;end();return;}
    emit(item.value);step();
   },error);
  }
  step();
 }catch(reason){error(reason);}
})`
