package nativeplugin

import (
	"fmt"

	"github.com/dop251/goja"
)

// evaluatedEffectDeps stores VM values on the logic host lane. SameAs is the
// JavaScript Object.is comparison, including NaN and signed zero.
type evaluatedEffectDeps struct {
	every  bool
	values []goja.Value
}

func evaluatedDependencies(vm *goja.Runtime, value goja.Value) (*evaluatedEffectDeps, error) {
	if value == nil || goja.IsUndefined(value) {
		return &evaluatedEffectDeps{every: true}, nil
	}
	object, ok := value.(*goja.Object)
	if !ok || object.ClassName() != "Array" {
		return nil, fmt.Errorf("effect depsExpr must return an array or undefined")
	}
	count := object.Get("length").ToInteger()
	deps := &evaluatedEffectDeps{values: make([]goja.Value, count)}
	for i := int64(0); i < count; i++ {
		deps.values[i] = object.Get(fmt.Sprint(i))
	}
	return deps, nil
}
func (deps *evaluatedEffectDeps) equal(previous *evaluatedEffectDeps) bool {
	if deps == nil || previous == nil || deps.every || previous.every || len(deps.values) != len(previous.values) {
		return false
	}
	for i, value := range deps.values {
		if !value.SameAs(previous.values[i]) {
			return false
		}
	}
	return true
}
func (r *Runtime) evaluatedDeps(scope callScope, hook Hook) (*evaluatedEffectDeps, error) {
	call := scope.call("")
	call.EffectDependencies = true
	value, err := r.logic.Call(hook.DepsExpr, call)
	if err != nil {
		return nil, err
	}
	deps, ok := value.(*evaluatedEffectDeps)
	if !ok {
		return nil, fmt.Errorf("logic host does not support evaluated effect dependencies")
	}
	return deps, nil
}
