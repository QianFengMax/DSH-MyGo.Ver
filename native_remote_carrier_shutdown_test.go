package main

import (
	"context"
	"errors"
	"github.com/egoist/mygo"
	"os"
	"testing"
	"time"
)

func TestNativeRemoteCarrierIntentionalShutdownDoesNotRestart(t *testing.T) {
	for _, reason := range []string{"hostsClosing", "appQuit", "contextCancelled"} {
		t.Run(reason, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			a := &desktop{ctx: ctx, window: &mygo.Window{}, stateDir: t.TempDir(), runtimeDir: os.Getenv("DSH_MYGO_RUNTIME_ROOT"), node: os.Getenv("DSH_MYGO_TEST_NODE")}
			path := t.TempDir()
			uiCalls := make(chan func())
			a.runtimeUI = func(fn func()) {
				done := make(chan struct{})
				select {
				case uiCalls <- func() { defer close(done); fn() }:
					<-done
				case <-ctx.Done():
				}
			}
			await := func(label string, condition func() bool) {
				t.Helper()
				for !condition() {
					select {
					case fn := <-uiCalls:
						fn()
					case <-ctx.Done():
						t.Fatal(label, ctx.Err())
					}
				}
			}
			first := a.prepareNativeWorkspaceHost(path)
			second := a.prepareNativeWorkspaceHost(path)
			cancelled, stop := context.WithCancel(ctx)
			stop()
			if _, err := first(cancelled); !errors.Is(err, context.Canceled) {
				t.Fatal("waiter cancellation did not stay local", err)
			}
			await("actual project startup", func() bool { return a.runtimes[path] != nil && a.runtimes[path].client != nil })
			original, err := second(ctx)
			if err != nil {
				t.Fatal(err)
			}
			same, err := first(ctx)
			if err != nil || same != original {
				t.Fatal("cancelled waiter changed shared future", err)
			}
			t.Cleanup(func() { cancel(); a.hostStarts.Wait(); _ = original.Close() })
			switch reason {
			case "hostsClosing":
				a.restartMu.Lock()
				a.hostsClosing = true
				a.restartMu.Unlock()
			case "appQuit":
				shellWindow.mu.Lock()
				old := shellWindow.quitConfirmed
				shellWindow.quitConfirmed = true
				shellWindow.mu.Unlock()
				t.Cleanup(func() { shellWindow.mu.Lock(); shellWindow.quitConfirmed = old; shellWindow.mu.Unlock() })
			case "contextCancelled":
				cancel()
			}
			if err = original.Close(); err != nil {
				t.Fatal(err)
			}
			if reason != "contextCancelled" {
				await("owner disconnect transition", func() bool { return a.runtimes[path] == nil })
			}
			a.hostStarts.Wait()
			if len(a.runtimes) > 0 && a.runtimes[path].client != original {
				t.Fatal("intentional close installed a replacement")
			}
			if a.client != nil || a.connecting || a.admin.connecting {
				t.Fatal("intentional shutdown queued another startup")
			}
			t.Log("actual owned Client.Close with", reason, "did not recreate process; cancelling one waiter preserved shared future")
		})
	}
}
