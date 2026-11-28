package app

import "dsh-mygo/internal/plugins/nativeplugin"

// Scope callbacks may run during a worker teardown. Window.Update queues work
// without waiting for the UI, so scope disposal never waits for a frame.
func (a *desktop) installNativeSessionStoreScopes(catalog *nativeSessionCatalog) {
	catalog.mu.Lock()
	catalog.scopeOpened = func(scope *nativeSessionScope) {
		a.postNativeStoreScopeUpdate(func() {
			for _, runtime := range a.nativePlugins.Runtimes {
				a.bindNativeSessionStoreScope(scope, runtime)
			}
		})
	}
	catalog.scopeClosed = func(scope *nativeSessionScope) {
		a.postNativeStoreScopeUpdate(func() {
			scope.mu.Lock()
			disposers := scope.storeDisposers
			scope.storeDisposers = nil
			scope.mu.Unlock()
			for _, dispose := range disposers {
				dispose()
			}
		})
	}
	catalog.mu.Unlock()
}

func (a *desktop) postNativeStoreScopeUpdate(update func()) {
	if a.window != nil {
		a.window.Update(update)
		return
	}
	update()
}

// bindNativePluginStoreScopes runs after adoption or Reload on the UI thread.
func (a *desktop) bindNativePluginStoreScopes(runtime *nativeplugin.Runtime) {
	catalog := a.sessionCatalog
	if catalog == nil || runtime == nil {
		return
	}
	catalog.mu.Lock()
	scopes := make([]*nativeSessionScope, 0, len(catalog.scopes))
	for _, scope := range catalog.scopes {
		scopes = append(scopes, scope)
	}
	catalog.mu.Unlock()
	for _, scope := range scopes {
		a.bindNativeSessionStoreScope(scope, runtime)
	}
}

func (a *desktop) bindNativeSessionStoreScope(scope *nativeSessionScope, runtime *nativeplugin.Runtime) {
	catalog := scope.catalog
	if catalog != a.sessionCatalog {
		return
	}
	catalog.mu.Lock()
	current := catalog.scopes[scope.id] == scope
	catalog.mu.Unlock()
	if !current {
		return
	}
	scope.mu.Lock()
	defer scope.mu.Unlock()
	if scope.disposed {
		return
	}
	if scope.storeDisposers == nil {
		scope.storeDisposers = make(map[*nativeplugin.Runtime]func())
	}
	scope.storeDisposers[runtime] = runtime.BindSessionStoreScope(scope.id, scope.storeGeneration)
}
