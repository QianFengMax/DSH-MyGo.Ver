package nativeplugin

import (
	"errors"
	"github.com/dop251/goja"
)

const ownedEffectFactoryJS = `(function(register) {
  return function effect(execute) {
    if (typeof execute !== 'function') throw new TypeError('effect requires a function');
    var cleanups = [], disposed = false, pending, teardown;
    function collect(value) {
      if (typeof value === 'function') {
        if (disposed) return value();
        cleanups.push(value); return;
      }
      if (value && typeof value.then === 'function') return value.then(collect);
      if (value && typeof value === 'object' && typeof value[Symbol.iterator] === 'function') {
        var iterator = value[Symbol.iterator](), result, task;
        while (!(result = iterator.next()).done) {
          if (task) { (function(item) { task = task.then(function() { return collect(item); }); })(result.value); }
          else task = collect(result.value);
        }
        return task;
      }
      if (value && Symbol.asyncIterator && typeof value[Symbol.asyncIterator] === 'function') {
        var asyncIterator = value[Symbol.asyncIterator]();
        function next() { return Promise.resolve(asyncIterator.next()).then(function(item) {
          if (item.done) return;
          return Promise.resolve(collect(item.value)).then(next);
        }); }
        return next();
      }
      throw new TypeError('Invalid effect result');
    }
    function dispose() {
      if (disposed) return teardown;
      disposed = true;
      function drain() {
        var task, failure;
        while (cleanups.length) {
          var cleanup = cleanups.pop();
          if (task) { (function(fn) { task = task.then(fn, function(error) { failure = failure || error; return fn(); }); })(cleanup); }
          else { try { var result = cleanup(); if (result && typeof result.then === 'function') task = Promise.resolve(result); } catch (error) { failure = failure || error; } }
        }
        if (task) return Promise.resolve(task).then(function() { if (failure) throw failure; });
        if (failure) throw failure;
      }
      teardown = pending ? Promise.resolve(pending).then(drain, function(error) { return Promise.resolve(drain()).then(function() { throw error; }); }) : drain();
      return teardown;
    }
    try { pending = collect(execute()); } catch (error) { dispose(); throw error; }
    register(dispose);
    return dispose;
  };
})`

// newOwnedEffectFace leaves execution/collection semantics shared, while the
// caller owns when its registered disposers run.
func newOwnedEffectFace(vm *goja.Runtime, register func(goja.Callable)) (goja.Value, error) {
	makeEffect, err := vm.RunString(ownedEffectFactoryJS)
	if err != nil {
		return nil, err
	}
	create, _ := goja.AssertFunction(makeEffect)
	return create(goja.Undefined(), vm.ToValue(func(value goja.Value) {
		if cleanup, ok := goja.AssertFunction(value); ok {
			register(cleanup)
		}
	}))
}
func (h *gojaHost) installApplyEffects(ctx *goja.Object) error {
	face, err := newOwnedEffectFace(h.vm, func(cleanup goja.Callable) { h.applyEffects = append(h.applyEffects, cleanup) })
	if err != nil {
		return err
	}
	return ctx.Set("effect", face)
}

func (h *gojaHost) disposeApplyEffects() error {
	effects := h.applyEffects
	h.applyEffects = nil
	var result error
	for i := len(effects) - 1; i >= 0; i-- {
		if _, err := effects[i](goja.Undefined()); err != nil {
			result = errors.Join(result, err)
		}
	}
	return result
}
