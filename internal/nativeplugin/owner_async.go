package nativeplugin

import (
	"context"
	"github.com/dop251/goja"
	"github.com/egoist/mygo/ui"
	"reflect"
	"sync"
)

// AsyncOwnerAction begins on the UI thread and returns work settled through the VM pump.
type AsyncOwnerAction func(args []any) OwnerActionTask

// OwnerActionTask publishes the UI result before its JavaScript Promise settles.
type OwnerActionTask struct {
	Work     func(context.Context) (any, error)
	Complete func(any, error)
}

func nativeOwnerNeedsBinding(value any) bool {
	switch value := value.(type) {
	case NativeServiceFace, AsyncOwnerAction, *logicValue, *goja.Object:
		return true
	case map[string]any:
		for _, child := range value {
			if nativeOwnerNeedsBinding(child) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if nativeOwnerNeedsBinding(child) {
				return true
			}
		}
	}
	return value != nil && reflect.TypeOf(value).Kind() == reflect.Func
}

// ownedObjectValue hands one raw object over only when this VM owns it. A value
// from another runtime is a cross-VM touch: it is reported and withheld, so a
// consumer (a chain selector, a component) safely declines instead of operating
// on a foreign VM's object. Cross-VM data travels through an owner projection
// (the uiSession service copies) or a native capability, never as a raw value.
func (h *gojaHost) ownedObjectValue(value *goja.Object) (result goja.Value) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if runtime, ok := h.api.(*Runtime); ok {
				runtime.report(&Error{Code: CodeLogicCall, Path: "props", Detail: "an object owned by another plugin VM cannot be passed as owner props; project it through a service instead"})
			}
			result = goja.Undefined()
		}
	}()
	return h.vm.ToValue(value)
}

func (h *gojaHost) ownerPropsValue(value any) goja.Value {
	return h.projectOwnerProps(value, nil, nil)
}

// nativeOwnerProjection belongs to one mounted occurrence on this VM. reflect.Value
// retains the complete Go closure value, including its captures, rather than only
// its code pointer. A whole props projection replaces the retained set at once.
type nativeOwnerProjection struct {
	lifetime  *componentLifetime
	functions map[reflect.Value]goja.Value
}

func (h *gojaHost) ownerPropsForCall(call Call) goja.Value {
	runtime, ok := h.api.(*Runtime)
	if !ok || call.Component == "" {
		return h.ownerPropsValue(call.Props)
	}
	runtime.mu.Lock()
	lifetime := runtime.instanceLifetimes[call.Component]
	runtime.mu.Unlock()
	if lifetime == nil {
		return h.ownerPropsValue(call.Props)
	}
	if h.ownerProjections == nil {
		h.ownerProjections = map[string]*nativeOwnerProjection{}
	}
	projection := h.ownerProjections[call.Component]
	if projection == nil || projection.lifetime != lifetime {
		projection = &nativeOwnerProjection{lifetime: lifetime}
		h.ownerProjections[call.Component] = projection
	}
	next := make(map[reflect.Value]goja.Value)
	value := h.projectOwnerProps(call.Props, projection.functions, next)
	projection.functions = next
	return value
}

func (h *gojaHost) projectOwnerProps(value any, previous, next map[reflect.Value]goja.Value) goja.Value {
	if next != nil {
		function := reflect.ValueOf(value)
		if function.IsValid() && function.Kind() == reflect.Func && !function.IsNil() {
			projected := next[function]
			if projected == nil {
				projected = previous[function]
			}
			if projected == nil {
				projected = h.ownerPropsValue(value)
			}
			next[function] = projected
			return projected
		}
	}
	if props, ok := value.(map[string]any); ok {
		if _, internal := props[sessionAreaProp]; internal {
			clean := make(map[string]any, len(props)-1)
			for key, item := range props {
				if key != sessionAreaProp {
					clean[key] = item
				}
			}
			value = clean
		}
	}
	if !nativeOwnerNeedsBinding(value) {
		return h.vm.ToValue(value)
	}
	switch value := value.(type) {
	case *logicValue:
		// A chain selector's elected object reaches the component it elected as
		// the same instance, but only on the VM that elected it: a foreign VM
		// never receives a raw value from another runtime
		// (typert_foreign_context.go: an existing native generation, never a
		// foreign JavaScript value).
		if value.owner == h {
			return value.value
		}
		if runtime, ok := h.api.(*Runtime); ok {
			runtime.report(&Error{Code: CodeLogicCall, Path: "props", Detail: "a logic value elected in another plugin VM cannot be passed as owner props"})
		}
		return goja.Undefined()
	case *goja.Object:
		return h.ownedObjectValue(value)
	case NativeServiceFace:
		return h.vm.ToValue(value.BindNativeService(h.bindingFor(value)))
	case AsyncOwnerAction:
		return h.vm.ToValue(func(call goja.FunctionCall) goja.Value {
			args := make([]any, len(call.Arguments))
			for i, arg := range call.Arguments {
				args[i] = arg.Export()
			}
			task := value(args)
			work := task.Work
			if work == nil {
				work = func(context.Context) (any, error) { return nil, nil }
			}
			binding := h.bindingFor("owner-actions")
			var once sync.Once
			complete := func(value any, err error) {
				once.Do(func() {
					if task.Complete != nil {
						task.Complete(value, err)
					}
				})
			}
			binding.OnDispose(func() { complete(nil, context.Canceled) })
			return h.vm.ToValue(binding.Async(work, complete))
		})
	case map[string]any:
		object := h.vm.NewObject()
		for key, child := range value {
			_ = object.Set(key, h.projectOwnerProps(child, previous, next))
		}
		return object
	case []any:
		children := make([]any, len(value))
		for i, child := range value {
			children[i] = h.projectOwnerProps(child, previous, next)
		}
		return h.vm.NewArray(children...)
	default:
		return h.vm.ToValue(value)
	}
}

// RenderAt preserves a distinct component occurrence for each native owner.
func (contribution SlotContribution) RenderAt(c *ui.Context, props map[string]any, identity string) {
	if contribution.renderAt != nil {
		contribution.renderAt(c, props, identity)
		return
	}
	if contribution.Render != nil {
		contribution.Render(c, props)
	}
}
