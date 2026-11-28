package nativeplugin

import (
	"context"
	"errors"
	"github.com/dop251/goja"
)

// NativeFetchResult is one native document route's HTTP-equivalent response.
type NativeFetchResult struct {
	Status int `json:"status"`
	Body   any `json:"body"`
}

// NativeDocumentFetcher resolves an authorized route on the UI lane before asynchronous I/O.
type NativeDocumentFetcher interface {
	PrepareNativeFetch(address, method string) (func(context.Context) (NativeFetchResult, error), error)
}

func (h *gojaHost) installNativeFetch(vm *goja.Runtime) error {
	if err := vm.Set("__nativeDocumentFetch", func(call goja.FunctionCall) goja.Value {
		runtime, ok := h.api.(*Runtime)
		if !ok {
			panic(vm.NewGoError(errors.New("nativeplugin: no document fetch owner")))
		}
		service, _ := runtime.hostService("nativeDocumentFetch")
		provider, ok := service.(NativeDocumentFetcher)
		if !ok {
			promise, resolve, _ := vm.NewPromise()
			_ = resolve(NativeFetchResult{Status: 503})
			return vm.ToValue(promise)
		}
		address := call.Argument(0).String()
		method := "GET"
		var signal goja.Value
		if options := sessionsObject(vm, call.Argument(1)); options != nil {
			if value := options.Get("method"); sessionsPresent(value) {
				method = value.String()
			}
			signal = options.Get("signal")
		}
		work, err := provider.PrepareNativeFetch(address, method)
		if err != nil {
			promise, _, reject := vm.NewPromise()
			_ = reject(vm.NewGoError(err))
			return vm.ToValue(promise)
		}
		parent, cancel := context.WithCancel(context.Background())
		detach := func() {}
		if object := sessionsObject(vm, signal); object != nil {
			if value := object.Get("aborted"); sessionsPresent(value) && value.ToBoolean() {
				cancel()
			}
			callback := vm.ToValue(func() { cancel() })
			if add, ok := goja.AssertFunction(object.Get("addEventListener")); ok {
				_, _ = add(object, vm.ToValue("abort"), callback)
				detach = func() {
					if remove, ok := goja.AssertFunction(object.Get("removeEventListener")); ok {
						_, _ = remove(object, vm.ToValue("abort"), callback)
					}
				}
			}
		}
		binding := h.bindingFor(service)
		cleanup := func() { detach(); cancel() }
		binding.OnDispose(cleanup)
		promise := binding.Async(func(ctx context.Context) (any, error) {
			stop := context.AfterFunc(ctx, cancel)
			defer stop()
			if err := parent.Err(); err != nil {
				return nil, err
			}
			return work(parent)
		}, func(any, error) { cleanup() })
		return vm.ToValue(promise)
	}); err != nil {
		return err
	}
	_, err := vm.RunString(`(function(nativeFetch){globalThis.fetch=function(address,options){return nativeFetch(String(address),options).then(function(result){return {ok:result.status>=200&&result.status<300,status:result.status,json:function(){return Promise.resolve(result.body)}}},function(error){if(options&&options.signal&&options.signal.aborted)throw options.signal.reason;throw error})}})(__nativeDocumentFetch);delete globalThis.__nativeDocumentFetch`)
	return err
}
