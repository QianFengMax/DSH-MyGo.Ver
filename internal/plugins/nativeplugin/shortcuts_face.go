package nativeplugin

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"sync"

	"github.com/dop251/goja"
)

// ShortcutService is the shell-owned persistence, catalog and locally arbitrated input face.
type ShortcutService interface {
	GetShortcutSnapshot() map[string]any
	SubscribeShortcuts(func()) func()
	EditShortcuts(context.Context, map[string]any, any) (map[string]any, error)
	SetShortcutRecording(any, bool) error
	RegisterFixedShortcut(map[string]any) (func(), error)
	ObserveFixedShortcut(func(map[string]any) bool) func()
	DescribeShortcutBinding(any) (map[string]any, error)
}

type nativeShortcut struct {
	id             string
	label, resolve goja.Callable
	disposer       func()
}
type nativeFixedShortcut struct {
	entry    map[string]any
	disposer func()
}

func nativeShortcutPlatform() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "windows":
		return "windows"
	default:
		return "linux"
	}
}

func (r *Runtime) shortcutsFace(vm *goja.Runtime) goja.Value {
	face := vm.NewObject()
	var binding *ServiceBinding
	if host, ok := r.logic.(*gojaHost); ok {
		binding = host.bindingFor("shortcuts")
		if binding != nil && binding.face != nil {
			return binding.face
		}
	}
	raw, _ := r.hostService("nativeShortcuts")
	service, _ := raw.(ShortcutService)
	require := func() {
		if service == nil || binding == nil {
			panic(vm.NewGoError(&Error{Code: CodeServiceMissing, Path: "ctx.shortcuts", Detail: "the host shortcut service is unavailable"}))
		}
	}
	_ = face.Set("platform", nativeShortcutPlatform())
	_ = face.Set("runtime", "desktop")
	_ = face.Set("stopSequenceMs", 500)
	_ = face.Set("register", func(call goja.FunctionCall) goja.Value {
		command := call.Argument(0)
		if command == nil || goja.IsUndefined(command) || goja.IsNull(command) {
			panic(vm.NewTypeError("shortcut registration needs an object"))
		}
		object := command.ToObject(vm)
		id := strings.TrimSpace(object.Get("id").String())
		if id == "" || id == "undefined" {
			panic(vm.NewTypeError("shortcut command needs an id"))
		}
		label, ok := goja.AssertFunction(object.Get("label"))
		if !ok {
			panic(vm.NewTypeError("shortcut label must be a function"))
		}
		resolve, ok := goja.AssertFunction(object.Get("resolve"))
		if !ok {
			panic(vm.NewTypeError("shortcut resolve must be a function"))
		}
		r.mu.Lock()
		duplicate := r.shortcuts[id] != nil
		r.mu.Unlock()
		if duplicate {
			panic(vm.NewTypeError("duplicate shortcut command: %s", id))
		}
		code, secondCode, modifiers := nativeShortcutDefault(vm, object.Get("defaults"))
		value, err := label(goja.Undefined())
		if err != nil {
			panic(err)
		}
		entry := &nativeShortcut{id: id, label: label, resolve: resolve}
		run := func() bool {
			handled := false
			action := func() {
				result, err := resolve(goja.Undefined(), vm.ToValue(map[string]any{"source": "keyboard", "region": "page", "modal": nil, "target": nil}))
				if err != nil || result == nil || goja.IsNull(result) || goja.IsUndefined(result) {
					return
				}
				object := result.ToObject(vm)
				if object.Get("status").String() != "handled" {
					return
				}
				if fn, ok := goja.AssertFunction(object.Get("run")); ok {
					_, err = fn(goja.Undefined())
					handled = err == nil
				}
			}
			if binding != nil {
				_ = binding.Call(action)
			} else {
				action()
			}
			return handled
		}
		if r.options.Host.RegisterShortcut == nil {
			panic(vm.NewGoError(&Error{Code: CodeServiceMissing, Path: "ctx.shortcuts.register", Detail: "the host has no shortcut engine"}))
		}
		entry.disposer = r.options.Host.RegisterShortcut(ShortcutRegistration{ID: id, Label: value.String(), Code: code, SecondCode: secondCode, Modifiers: modifiers, Run: run})
		r.mu.Lock()
		if r.shortcuts == nil {
			r.shortcuts = map[string]*nativeShortcut{}
		}
		r.shortcuts[id] = entry
		r.mu.Unlock()
		var once sync.Once
		dispose := func() {
			once.Do(func() {
				if entry.disposer != nil {
					entry.disposer()
				}
				r.mu.Lock()
				if r.shortcuts[id] == entry {
					delete(r.shortcuts, id)
				}
				r.mu.Unlock()
			})
		}
		if binding != nil {
			binding.OnDispose(dispose)
		}
		// A registration made by an armed ctx.inject(deps, callback) belongs to
		// that fiber too, so disposing the fiber rolls this command back.
		r.ownInjectionDispose(dispose)
		return vm.ToValue(dispose)
	})
	_ = face.Set("registerFixed", func(call goja.FunctionCall) goja.Value {
		require()
		object := call.Argument(0).ToObject(vm)
		label, ok := goja.AssertFunction(object.Get("label"))
		if !ok {
			panic(vm.NewTypeError("fixed shortcut label must be a function"))
		}
		value, err := label(goja.Undefined())
		if err != nil {
			panic(err)
		}
		entry := map[string]any{"id": object.Get("id").String(), "label": value.String(), "keys": object.Get("keys").Export(), "bindings": object.Get("bindings").Export(), "group": object.Get("group").String()}
		off, err := service.RegisterFixedShortcut(entry)
		if err != nil {
			panic(vm.NewGoError(err))
		}
		var once sync.Once
		dispose := func() { once.Do(off) }
		binding.OnDispose(dispose)
		r.ownInjectionDispose(dispose)
		return vm.ToValue(dispose)
	})
	_ = face.Set("describeBinding", func(call goja.FunctionCall) goja.Value {
		if service != nil {
			var raw any
			if arg := call.Argument(0); arg != nil && !goja.IsNull(arg) && !goja.IsUndefined(arg) {
				raw = arg.Export()
			}
			result, err := service.DescribeShortcutBinding(raw)
			if err != nil {
				panic(vm.NewGoError(err))
			}
			return vm.ToValue(result)
		}
		arg := call.Argument(0)
		if arg == nil || goja.IsNull(arg) || goja.IsUndefined(arg) {
			return vm.ToValue(map[string]any{"binding": nil, "keys": []string{}, "issue": nil, "conflicts": []string{}})
		}
		code, mods := nativeShortcutBinding(vm, arg)
		if r.options.Host.DescribeShortcut != nil {
			return vm.ToValue(r.options.Host.DescribeShortcut(code, mods))
		}
		panic(vm.NewGoError(&Error{Code: CodeServiceMissing, Path: "ctx.shortcuts.describeBinding", Detail: "the host has no shortcut engine"}))
	})
	for _, name := range []string{"catalog", "fixedCatalog", "config"} {
		name := name
		observable := vm.NewObject()
		var cached goja.Value
		signature := ""
		get := func() goja.Value {
			var snapshot any
			if service != nil {
				snapshot = service.GetShortcutSnapshot()[name]
			} else if name == "catalog" && r.options.Host.ShortcutCatalog != nil {
				snapshot = r.options.Host.ShortcutCatalog()
			} else {
				snapshot = []any{}
			}
			raw, _ := json.Marshal(snapshot)
			if cached == nil || signature != string(raw) {
				signature = string(raw)
				cached = vm.ToValue(snapshot)
			}
			return cached
		}
		_ = observable.Set("getSnapshot", get)
		_ = observable.Set("get", get)
		_ = observable.Set("subscribe", func(listener func()) func() { require(); return binding.Observe(service.SubscribeShortcuts, listener) })
		_ = face.Set(name, observable)
	}
	_ = face.Set("edit", func(call goja.FunctionCall) goja.Value {
		require()
		operation, ok := call.Argument(0).Export().(map[string]any)
		if !ok {
			panic(vm.NewTypeError("shortcut edit needs an operation"))
		}
		revision := call.Argument(1).Export()
		return vm.ToValue(binding.Async(func(ctx context.Context) (any, error) { return service.EditShortcuts(ctx, operation, revision) }))
	})
	_ = face.Set("recording", func(active bool) *goja.Promise {
		require()
		// Change the gate before the next key arrives; completion still returns a Promise.
		err := service.SetShortcutRecording(binding, active)
		return binding.Async(func(context.Context) (any, error) { return nil, err })
	})
	if service != nil && binding != nil {
		binding.OnDispose(func() { _ = service.SetShortcutRecording(binding, false) })
	}
	_ = face.Set("observeFixedInput", func(call goja.FunctionCall) goja.Value {
		require()
		listener, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(vm.NewTypeError("fixed input observer must be a function"))
		}
		off := service.ObserveFixedShortcut(func(input map[string]any) bool {
			consumed := false
			_ = binding.Call(func() {
				event := vm.ToValue(input).ToObject(vm)
				if input["type"] == "keydown" {
					_ = event.Set("consume", func() { consumed = true })
				}
				_, _ = listener(goja.Undefined(), event)
			})
			return consumed
		})
		var once sync.Once
		dispose := func() { once.Do(off) }
		binding.OnDispose(dispose)
		return vm.ToValue(dispose)
	})
	_ = face.Set("closeWindow", func() *goja.Promise {
		if binding == nil || r.options.Host.CloseWindow == nil {
			panic(vm.NewGoError(&Error{Code: CodeServiceMissing, Path: "ctx.shortcuts.closeWindow", Detail: "the host has no window"}))
		}
		return binding.Async(func(context.Context) (any, error) { return nil, r.options.Host.CloseWindow() })
	})
	if binding != nil {
		binding.face = face
	}
	return face
}

func nativeShortcutDefault(vm *goja.Runtime, value goja.Value) (string, string, []string) {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return "", "", nil
	}
	profiles := value.ToObject(vm)
	raw := profiles.Get("desktop:" + nativeShortcutPlatform())
	if raw == nil || goja.IsUndefined(raw) || goja.IsNull(raw) {
		return "", "", nil
	}
	code, modifiers := nativeShortcutBinding(vm, raw)
	second := ""
	if field := raw.ToObject(vm).Get("secondCode"); field != nil && !goja.IsUndefined(field) && !goja.IsNull(field) {
		second = field.String()
	}
	return code, second, modifiers
}
func nativeShortcutBinding(vm *goja.Runtime, value goja.Value) (string, []string) {
	object := value.ToObject(vm)
	return strings.TrimSpace(object.Get("code").String()), stringSliceFromValue(object.Get("modifiers"))
}
func stringSliceFromValue(value goja.Value) []string {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil
	}
	if result, ok := value.Export().([]string); ok {
		return result
	}
	raw, ok := value.Export().([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if text, ok := item.(string); ok {
			out = append(out, text)
		}
	}
	return out
}
