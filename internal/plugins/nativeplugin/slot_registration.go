package nativeplugin

import (
	"github.com/dop251/goja"
	"strconv"
)

// slotReplayRegistration carries a collected registration into its native seat.
type slotReplayRegistration struct {
	key         string
	disposed    bool
	disposeSeat func()
}

func (h *gojaHost) collectSlotRegistration(vm *goja.Runtime, collected *goja.Object, call goja.FunctionCall, release func()) goja.Value {
	entry := collectSlotEntry(vm, call)
	declarations, _, err := slotRegistrationsFromValue([]any{exportValue(entry)})
	if err != nil {
		panic(vm.NewGoError(err))
	}
	if len(declarations) != 1 {
		return goja.Undefined()
	}
	registration := &slotReplayRegistration{key: slotSeatKey(declarations[0])}
	h.replaySlots = append(h.replaySlots, registration)
	length := int(collected.Get("length").ToInteger())
	_ = collected.Set(strconv.Itoa(length), entry)
	disposer := func(goja.Value, ...goja.Value) (goja.Value, error) {
		if registration.disposed {
			return goja.Undefined(), nil
		}
		registration.disposed = true
		if registration.disposeSeat != nil {
			registration.disposeSeat()
		}
		if release != nil {
			release()
		}
		count := int(collected.Get("length").ToInteger())
		for index := 0; index < count; index++ {
			if collected.Get(strconv.Itoa(index)) != entry {
				continue
			}
			for next := index + 1; next < count; next++ {
				_ = collected.Set(strconv.Itoa(next-1), collected.Get(strconv.Itoa(next)))
			}
			_ = collected.Set("length", count-1)
			break
		}
		return goja.Undefined(), nil
	}
	h.applyEffects = append(h.applyEffects, disposer)
	return vm.ToValue(func(call goja.FunctionCall) goja.Value { value, _ := disposer(call.This); return value })
}

// bindSlotRegistration attaches teardown to the winning complete replay identity.
func (h *gojaHost) bindSlotRegistration(key string, dispose func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for index := len(h.replaySlots) - 1; index >= 0; index-- {
		registration := h.replaySlots[index]
		if registration.key == key && !registration.disposed {
			previous := registration.disposeSeat
			registration.disposeSeat = func() {
				dispose()
				if previous != nil {
					previous()
				}
			}
			return
		}
	}
}
