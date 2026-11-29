package app

import (
	"context"
	"dsh-mygo/internal/host/dsh"
	"errors"
	"path/filepath"
	"time"
)

// startProjectRuntime runs on the UI owner. Foreground and plugin navigation
// share this one startup and the existing project runtime table.
func (a *desktop) startProjectRuntime(path string) (*projectRuntime, error) {
	if path == "" {
		return nil, errors.New("Workspace directory is required")
	}
	if a.hostsAreClosing() {
		return nil, errors.New("Host is stopping for restart")
	}
	if runtime := a.runtimes[path]; runtime != nil {
		return runtime, nil
	}
	config, err := loadHostApplicationConfig(a.stateDir)
	if err != nil {
		return nil, err
	}
	if a.runtimes == nil {
		a.runtimes = map[string]*projectRuntime{}
	}
	if a.running == nil {
		a.running = map[string]bool{}
	}
	if a.sending == nil {
		a.sending = map[string]bool{}
	}
	if a.pending == nil {
		a.pending = map[string]*interaction{}
	}
	// A runtime can disappear between launch and the first connect (an update
	// replaced it, a portable archive moved). Re-discover once before handing the
	// host a root it will reject.
	a.ensureRuntimeDir()
	runtime := &projectRuntime{active: map[string]struct{}{}, ready: make(chan struct{}), startupErr: context.Canceled}
	a.runtimes[path] = runtime
	cfg := dsh.Config{RuntimeRoot: a.runtimeDir, NodePath: a.node, StateDir: runtimeStateDir(a.stateDir, path), ManagementStateDir: filepath.Join(a.stateDir, "admin"), WorkingDirectory: path, InheritProviderCredentials: a.providerEnv, PermissionMode: a.permissionMode, HeapMB: config.HeapMB, ProxyURL: config.ProxyURL}
	a.hostStarts.Add(1)
	go func() {
		defer a.hostStarts.Done()
		defer close(runtime.ready)
		ctx, cancel := context.WithTimeout(a.appContext(), 45*time.Second)
		defer cancel()
		client, err := dsh.New(ctx, cfg)
		installed := false
		a.onRuntimeUI(func() {
			if a.appContext().Err() != nil || a.hostsAreClosing() || a.runtimes[path] != runtime {
				return
			}
			runtime.startupErr = err
			if err != nil {
				delete(a.runtimes, path)
				if a.project.Path == path {
					a.connecting = false
					// Name the fix when the runtime itself is what is missing; every
					// other host failure keeps its own diagnostic.
					if !isInstalledRuntimeRoot(a.runtimeDir) {
						a.notice = a.runtimeUnavailableNotice()
					} else {
						a.notice = "DSH 启动失败。" + err.Error()
					}
				}
			} else {
				installed = true
				runtime.client = client
				go a.follow(path, runtime)
				if a.project.Path == path {
					a.client, a.connecting = client, false
					a.publishNativeRemoteGeneration()
					a.refreshNativeSessionCatalog()
					a.loadProject()
					a.trackAppLaunch()
				}
			}
			a.refreshNativeWorkspaces()
			if a.window != nil {
				a.window.Invalidate()
			}
		})
		if client != nil && !installed {
			_ = client.Close()
		}
	}()
	return runtime, nil
}

// prepareNativeWorkspaceHost captures a project-specific future on the UI
// thread. Worker cancellation cancels only that waiter, never the shared Host.
func (a *desktop) prepareNativeWorkspaceHost(path string) func(context.Context) (*dsh.Client, error) {
	runtime, err := a.startProjectRuntime(path)
	if err != nil {
		return func(context.Context) (*dsh.Client, error) { return nil, err }
	}
	ready := runtime.ready
	client := runtime.client
	return func(ctx context.Context) (*dsh.Client, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if client != nil {
			return client, nil
		}
		if ready == nil {
			return nil, errors.New("Workspace Host has no active startup")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ready:
		}
		if runtime.startupErr != nil {
			return nil, runtime.startupErr
		}
		if runtime.client == nil {
			return nil, errors.New("Workspace Host closed before it could be installed")
		}
		return runtime.client, nil
	}
}

func (a *desktop) updateRuntimeUI(fn func()) {
	a.onRuntimeUI(func() {
		fn()
		if a.window != nil {
			a.window.Invalidate()
		}
	})
}
