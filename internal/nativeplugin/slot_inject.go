package nativeplugin

import (
	"fmt"
	"strings"
)

// slot_inject.go implements the waiting half of ctx.slots.inject(name, callback),
// the Go counterpart of the official controller
// (packages/client/ui-renderer/src/client/registry.ts:218-295):
//
//   - the callback runs synchronously when the declaration already exists;
//   - otherwise it waits: the declaration's commit runs it, so a registration
//     into a seat that does not exist yet is not lost;
//   - the callback's disposers belong to one declaration lifetime. A collapse
//     tears them down, and a later declaration of the same key runs the
//     callback again;
//   - the callback is retired permanently after a setup failure (a delayed
//     failure never retries), and the runtime's unload disposes the wait and
//     whatever the callback installed;
//   - the disposer ctx.slots.inject returns is idempotent and does both.
//
// The declaration axis lives in internal/slotsapi: Registry.DeclarationEpoch
// advances on declaration and collapse and stays put through entry churn, which
// is exactly the lifetime this controller keys on. Because a callback may seat a
// contribution that declares another extension seat, the reconciler runs in
// bounded rounds instead of once.

// maxSlotInjectionRounds bounds one reconcile pump. A callback that declares a
// new seat runs in the next round; a chain that keeps declaring past this bound
// is reported rather than looped forever.
const maxSlotInjectionRounds = 8

// SlotInjectionCallback is one ctx.slots.inject(name, callback) body. It runs
// when the declaration exists and returns the disposers it installed, in
// install order; the runtime disposes them in reverse order.
type SlotInjectionCallback func() ([]func(), error)

// slotInjection is one ctx.slots.inject controller: the pending wait, the active
// effect of one declaration lifetime, and the teardown.
type slotInjection struct {
	key      string
	callback SlotInjectionCallback
	// active holds the disposers of the running effect, and activeEpoch is the
	// declaration epoch they belong to. Both are guarded by Runtime.mu.
	active      []func()
	activeEpoch int
	// activeGeneration is the ledger generation the active effect was installed
	// against: a rebound ledger restarts its declaration epochs, so the epoch
	// alone would look unchanged after a replay.
	activeGeneration int
	// running is true while the callback executes, so a nested reconcile (a
	// callback that registers a contribution which declares another seat)
	// cannot run the same callback twice.
	running bool
	// stopped retires the controller permanently (a setup failure, or a
	// disposer): a later declaration never runs it again.
	stopped bool
	// disposed records that the disposer ran, so it stays idempotent.
	disposed bool
	// where names the call site for a diagnostic.
	where string
}

// beginSlotInject arms one ctx.slots.inject controller and runs it once. A
// callback that fails while its declaration already exists returns the error,
// so the caller throws synchronously, exactly as the official controller does.
func (r *Runtime) beginSlotInject(key string, where string, callback SlotInjectionCallback) (func(), error) {
	key = strings.TrimSpace(key)
	if callback == nil {
		return nil, &Error{Code: CodeSlotOptionInvalid, Path: where, Detail: "ctx.slots.inject needs a callback function"}
	}
	if !supportedSlot(key) {
		return nil, &Error{
			Code:   CodeSlotDeclaration,
			Path:   where,
			Detail: fmt.Sprintf("slot %q has no native host, so waiting for its declaration can never succeed", key),
		}
	}
	injection := &slotInjection{key: key, callback: callback, where: where}
	r.mu.Lock()
	r.injections = append(r.injections, injection)
	r.mu.Unlock()
	if _, err := r.reconcileSlotInjection(injection); err != nil {
		r.disposeSlotInjection(injection)
		return nil, err
	}
	return func() { r.disposeSlotInjection(injection) }, nil
}

// reconcileSlotInjection aligns one controller with the current declaration of
// its key: it tears down the previous lifetime when the epoch moved, and runs
// the callback when a declaration now exists. The first result reports whether
// anything ran or was disposed, which is what the pump's loop watches.
func (r *Runtime) reconcileSlotInjection(injection *slotInjection) (bool, error) {
	r.mu.Lock()
	if injection.disposed || injection.stopped || injection.running {
		r.mu.Unlock()
		return false, nil
	}
	ledger := r.ledger
	generation := r.ledgerGeneration
	r.mu.Unlock()

	declared := false
	epoch := 0
	if ledger != nil {
		_, declared = ledger.liveSpec(injection.key)
		epoch = ledger.declarationEpoch(injection.key)
	}

	r.mu.Lock()
	if injection.disposed || injection.stopped {
		r.mu.Unlock()
		return false, nil
	}
	if injection.active != nil && injection.activeEpoch == epoch && injection.activeGeneration == generation {
		r.mu.Unlock()
		return false, nil
	}
	previous := injection.active
	injection.active = nil
	injection.activeEpoch = 0
	injection.activeGeneration = 0
	injection.running = true
	r.mu.Unlock()
	disposeSlotInjectionEffects(previous)
	if !declared {
		r.mu.Lock()
		injection.running = false
		r.mu.Unlock()
		return len(previous) > 0, nil
	}
	disposers, err := injection.callback()
	if err != nil {
		// A setup failure retires the controller permanently, as the official
		// controller's `stop()` does: a later declaration never retries it.
		r.mu.Lock()
		injection.running = false
		r.mu.Unlock()
		disposeSlotInjectionEffects(r.stopSlotInjection(injection))
		return true, &Error{
			Code:   CodeSlotOptionInvalid,
			Path:   injection.where,
			Detail: fmt.Sprintf("the ctx.slots.inject callback for slot %q failed: %v", injection.key, err),
		}
	}
	r.mu.Lock()
	injection.running = false
	if injection.disposed || injection.stopped {
		r.mu.Unlock()
		disposeSlotInjectionEffects(disposers)
		return true, nil
	}
	injection.active = disposers
	injection.activeEpoch = epoch
	injection.activeGeneration = generation
	r.mu.Unlock()
	return true, nil
}

// pumpSlotInjections reconciles every controller until no round changes
// anything. It runs after the load rebuild and after a live registration,
// because those are the two operations that can commit a declaration. A pump
// already in progress owns the reconciliation: a registration made from inside a
// callback joins its next round instead of re-entering the engine lock.
func (r *Runtime) pumpSlotInjections() {
	r.mu.Lock()
	if r.pumping {
		r.mu.Unlock()
		return
	}
	r.pumping = true
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		r.pumping = false
		r.mu.Unlock()
	}()
	for round := 0; round < maxSlotInjectionRounds; round++ {
		r.mu.Lock()
		list := append([]*slotInjection(nil), r.injections...)
		r.mu.Unlock()
		if len(list) == 0 {
			return
		}
		changed := false
		for _, injection := range list {
			didChange, err := r.reconcileSlotInjection(injection)
			if err != nil {
				r.report(err)
				continue
			}
			changed = changed || didChange
		}
		if !changed {
			return
		}
	}
	r.report(&Error{
		Code:   CodeSlotDeclaration,
		Path:   "ctx.slots.inject",
		Detail: fmt.Sprintf("ctx.slots.inject callbacks still installed contributions after %d rounds; the cascade was cut off", maxSlotInjectionRounds),
	})
}

// stopSlotInjection retires one controller permanently: it marks it stopped,
// removes it from the live list and returns the disposers of its active effect so
// the caller can run them outside the runtime lock. The same flag pair makes the
// later disposer a no-op.
func (r *Runtime) stopSlotInjection(injection *slotInjection) []func() {
	r.mu.Lock()
	alreadyStopped := injection.stopped || injection.disposed
	injection.stopped = true
	previous := injection.active
	injection.active = nil
	injection.activeEpoch = 0
	injection.activeGeneration = 0
	if !alreadyStopped {
		remaining := r.injections[:0]
		for _, candidate := range r.injections {
			if candidate != injection {
				remaining = append(remaining, candidate)
			}
		}
		r.injections = remaining
	}
	r.mu.Unlock()
	if alreadyStopped {
		return nil
	}
	return previous
}

// disposeSlotInjection is the disposer ctx.slots.inject returns: it cancels the
// wait and removes whatever the callback installed. It is idempotent.
func (r *Runtime) disposeSlotInjection(injection *slotInjection) {
	disposeSlotInjectionEffects(r.stopSlotInjection(injection))
}

// disposeSlotInjections retires every controller, the plugin unload half of the
// cascade: a pending wait is cancelled and an active contribution is removed.
func (r *Runtime) disposeSlotInjections() {
	r.mu.Lock()
	list := r.injections
	r.injections = nil
	for _, injection := range list {
		injection.disposed = true
		injection.stopped = true
	}
	r.mu.Unlock()
	for _, injection := range list {
		r.mu.Lock()
		previous := injection.active
		injection.active = nil
		injection.activeEpoch = 0
		injection.activeGeneration = 0
		r.mu.Unlock()
		disposeSlotInjectionEffects(previous)
	}
}

// disposeSlotInjectionEffects disposes one lifetime's installs in reverse
// install order, the official transactional teardown.
func disposeSlotInjectionEffects(disposers []func()) {
	for index := len(disposers) - 1; index >= 0; index-- {
		if disposers[index] != nil {
			disposers[index]()
		}
	}
}

// slotInjectionKeys lists the keys this runtime is waiting on or observing, for
// diagnostics and tests.
func (r *Runtime) slotInjectionKeys() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	keys := make([]string, 0, len(r.injections))
	for _, injection := range r.injections {
		keys = append(keys, injection.key)
	}
	return keys
}
