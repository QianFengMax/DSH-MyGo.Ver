package nativeplugin

import "strings"

// BindSessionStoreScope associates memory instances with one retained Session
// Context generation. A replacement resets its predecessor; a stale disposer
// cannot clear the replacement. Call it and its disposer on the UI thread.
func (r *Runtime) BindSessionStoreScope(id string, generation uint64) func() {
	id = strings.TrimSpace(id)
	r.mu.Lock()
	stores := r.stores
	r.mu.Unlock()
	if id == "" || stores == nil {
		return func() {}
	}
	stores.scopeMu.Lock()
	if current, exists := stores.scopeOwners[id]; !exists || current != generation {
		if exists {
			r.ReleaseSessionStores(id)
		}
		if stores.scopeOwners == nil {
			stores.scopeOwners = make(map[string]uint64)
		}
		stores.scopeOwners[id] = generation
	}
	stores.scopeMu.Unlock()
	return func() {
		r.mu.Lock()
		currentStores := r.stores
		r.mu.Unlock()
		if currentStores != stores {
			return
		}
		stores.scopeMu.Lock()
		defer stores.scopeMu.Unlock()
		if current, exists := stores.scopeOwners[id]; !exists || current != generation {
			return
		}
		delete(stores.scopeOwners, id)
		r.ReleaseSessionStores(id)
	}
}
