package app

import (
	"context"
	"dsh-mygo/internal/plugins/nativeplugin/testdata"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
)

var nativeAppRemoteCancelFixture = string(fixtures.MustRead("remote_stream_fixture.mjs"))

type nativeAppRemoteCancelCause struct{ reason any }

func (c *nativeAppRemoteCancelCause) Error() string                   { return "native application request cancelled" }
func (c *nativeAppRemoteCancelCause) RemoteCancelReason() (any, bool) { return c.reason, true }

// The caller and receiver are real: only the external waiting service is test-owned.
func TestNativeRemoteAppHostServicesPreserveCancelReason(t *testing.T) {
	root := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if root == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT for installed SDK")
	}
	ctx, stop := context.WithTimeout(context.Background(), 60*time.Second)
	defer stop()
	bridge := t.TempDir()
	files, err := filepath.Glob("internal/host/dsh/*.mjs")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Base(file) == "bridge.mjs" {
			marker := "emit({ kind: \"ready\","
			if strings.Count(string(raw), marker) != 1 {
				t.Fatal("expected exactly one original Host ready marker")
			}
			raw = []byte(strings.Replace(string(raw), marker, nativeAppRemoteCancelFixture+"\n"+marker, 1))
		}
		if err = os.WriteFile(filepath.Join(bridge, filepath.Base(file)), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	client, err := dsh.New(ctx, dsh.Config{RuntimeRoot: root, NodePath: os.Getenv("DSH_MYGO_TEST_NODE"), StateDir: t.TempDir(), WorkingDirectory: t.TempDir(), BridgePath: filepath.Join(bridge, "bridge.mjs")})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	app := &desktop{ctx: ctx, client: client}
	uiCalls := make(chan func())
	app.runtimeUI = nativeCarrierTestDispatcher(ctx, uiCalls)
	host := app.nativePluginHostServices()
	defer app.nativePlugins.Events.(interface{ Close() }).Close()
	caller, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	result := make(chan error, 1)
	go func() {
		_, err := host.HostCallContext(caller, "remote.invoke", map[string]any{"namespace": "streamFixture", "method": "wait", "args": []any{map[string]any{"key": "app-owned-cancel"}}})
		result <- err
	}()
	stats := func() map[string]any {
		t.Helper()
		raw, err := client.Call(ctx, "remote", "invoke", map[string]any{"namespace": "streamFixture", "method": "stats", "args": []any{"app-owned-cancel"}})
		if err != nil {
			t.Fatal(err)
		}
		var value map[string]any
		if err = json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	await := func(field string) map[string]any {
		t.Helper()
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case fn := <-uiCalls:
				fn()
			default:
			}
			value := stats()
			if value[field] == float64(1) {
				return value
			}
			select {
			case fn := <-uiCalls:
				fn()
			case <-ticker.C:
			case <-ctx.Done():
				t.Fatal(field, ctx.Err())
			}
		}
	}
	await("opened")
	reason := map[string]any{"source": "native-app", "id": "project-window", "details": []any{"é", true, nil}}
	cancel(&nativeAppRemoteCancelCause{reason: reason})
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("caller completion: %v", err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	value := await("aborted")
	if !reflect.DeepEqual(value["abortReason"], reason) {
		t.Fatalf("application owner adapter lost cancellation reason: got %#v want %#v", value["abortReason"], reason)
	}
	t.Log("actual App HostServices -> existing Client.Call -> installed Gateway Host preserved structured cancellation reason")
}
