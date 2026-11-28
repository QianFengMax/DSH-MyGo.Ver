package nativeplugin

import (
	"fmt"
	"runtime"
)

// enterVMExecution grants authority only while this locked engine entry is on
// the pinned calling thread. A worker cannot borrow another entry's authority.
func (h *gojaHost) enterVMExecution() func() {
	runtime.LockOSThread()
	thread := currentVMThread()
	previous := h.vmOwnerThread.Swap(thread)
	if thread == 0 || (previous != 0 && previous != thread) {
		h.vmOwnerThread.Store(previous)
		runtime.UnlockOSThread()
		panic("nativeplugin: conflicting VM execution authority")
	}
	return func() { h.vmOwnerThread.Store(previous); runtime.UnlockOSThread() }
}

func (h *gojaHost) ownsVMExecution() bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	thread := currentVMThread()
	return thread != 0 && h.vmOwnerThread.Load() == thread
}

// withForeignVM transfers this active owner's stack to an idle VM. It never
// waits for a completion queue or a mutex held by a different owner.
func (caller *gojaHost) withForeignVM(target *gojaHost, operation func() error) error {
	if caller == nil || !caller.ownsVMExecution() {
		return fmt.Errorf("nativeplugin: foreign Context call requires current VM owner authority")
	}
	if target == nil {
		return fmt.Errorf("nativeplugin: foreign Context owner unavailable")
	}
	if target.ownsVMExecution() {
		if target.closed || !target.started {
			return fmt.Errorf("nativeplugin: foreign Context owner disposed")
		}
		return operation()
	}
	if !target.mu.TryLock() {
		return fmt.Errorf("nativeplugin: foreign Context owner busy")
	}
	defer target.mu.Unlock()
	if target.closed || !target.started || target.vm == nil {
		return fmt.Errorf("nativeplugin: foreign Context owner disposed")
	}
	leave := target.enterVMExecution()
	defer leave()
	wasExecuting := target.executing.Swap(true)
	defer target.executing.Store(wasExecuting)
	defer endCommandVMJob(target.vm)
	return operation()
}
