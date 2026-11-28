package dsh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInstalledSDKRemotionAdministration(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	admin := sdkTestClient(t, ctx, cfg)
	request := func(payload map[string]any) json.RawMessage {
		return sdkCall[json.RawMessage](t, ctx, admin, "remotionWorkbench", "request", payload)
	}
	type catalog struct {
		Projects    []struct{ ID string }
		Templates   []json.RawMessage
		Environment struct {
			Ready   bool
			Version string
		}
	}
	var list catalog
	if err := json.Unmarshal(request(map[string]any{"action": "list"}), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Projects) != 0 || len(list.Templates) < 3 || list.Environment.Version == "" {
		t.Fatalf("real empty Remotion catalog: %+v", list)
	}
	fields := map[string]any{"template": "title", "title": "Native admin smoke", "body": "Isolated embedded plugin", "format": "landscape", "duration": 3}
	var project struct {
		ID       string
		Revision int
	}
	if err := json.Unmarshal(request(map[string]any{"action": "create", "fields": fields}), &project); err != nil {
		t.Fatal(err)
	}
	if project.ID == "" || project.Revision != 1 {
		t.Fatalf("create project: %+v", project)
	}
	request(map[string]any{"action": "update", "id": project.ID, "revision": 1, "fields": fields})
	_, err := admin.Call(ctx, "remotionWorkbench", "request", map[string]any{"action": "update", "id": project.ID, "revision": 1, "fields": fields})
	var conflict *RequestError
	if !errors.As(err, &conflict) || conflict.Code != "remotion/http-error" {
		t.Fatalf("expected Remotion conflict: %v", err)
	}
	var details struct{ Status int }
	if err := json.Unmarshal(conflict.Details, &details); err != nil || details.Status != 409 {
		t.Fatalf("lost HTTP status: %s / %v", conflict.Details, err)
	}
	target := filepath.Join(cfg.StateDir, "native-source.zip")
	receipt := sdkCall[struct {
		Path  string
		Bytes int64
	}](t, ctx, admin, "remotionWorkbench", "download", map[string]any{"id": project.ID, "kind": "source", "path": target})
	bytes, err := os.ReadFile(target)
	if err != nil || len(bytes) < 100 || string(bytes[:2]) != "PK" || receipt.Bytes != int64(len(bytes)) {
		t.Fatalf("real source export %v / %+v", err, receipt)
	}
	projectCfg := cfg
	projectCfg.StateDir, projectCfg.Administration = t.TempDir(), false
	projectClient := sdkTestClient(t, ctx, projectCfg)
	_, err = projectClient.Call(ctx, "remotionWorkbench", "request", map[string]any{"action": "list"})
	sdkRequestError(t, err, "native/wrong-runtime")
	t.Logf("Remotion %s: isolated admin list/create/update/409/source-download and project-plane rejection verified", list.Environment.Version)
}

// Explicit opt-in: downloads only the pinned upstream CLI dependency set into
// a fresh managed home, then uses the real Studio and renderer, never a user
// DSH profile. Run where Node child stdio pipes and loopback servers are allowed.
func TestInstalledSDKRemotionRenderSmoke(t *testing.T) {
	if os.Getenv("DSH_REMOTION_LIVE_RENDER") != "1" {
		t.Skip("set DSH_REMOTION_LIVE_RENDER=1 to download the pinned renderer and run real Studio/MP4 smoke")
	}
	_, cfg := sdkTestConfig(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Minute)
	defer cancel()
	admin := sdkTestClient(t, ctx, cfg)
	type job struct {
		ID, Kind, State, Stage, Message, URL string
		Lines                                []string
	}
	request := func(payload map[string]any) json.RawMessage {
		return sdkCall[json.RawMessage](t, ctx, admin, "remotionWorkbench", "request", payload)
	}
	readJob := func(id string) job {
		var value job
		if err := json.Unmarshal(request(map[string]any{"action": "job", "job": id}), &value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	start := func(payload map[string]any) job {
		var value job
		if err := json.Unmarshal(request(payload), &value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	wait := func(id string, preview bool) job {
		previous := ""
		for {
			value := readJob(id)
			status := value.State + " " + value.Stage
			if status != previous {
				t.Logf("%s: %s", value.Kind, status)
				previous = status
			}
			if preview && value.URL != "" {
				return value
			}
			if value.State != "running" {
				if value.State != "done" {
					t.Fatalf("%s failed: %s %s %v", value.Kind, value.State, value.Message, value.Lines)
				}
				return value
			}
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(300 * time.Millisecond):
			}
		}
	}
	prepared := start(map[string]any{"action": "prepare"})
	wait(prepared.ID, false)
	var project struct {
		ID       string
		Revision int
		Renders  []struct{ ID string }
	}
	fields := map[string]any{"template": "title", "title": "Native Remotion smoke", "body": "Real isolated CLI / Studio / MP4", "format": "landscape", "duration": 3}
	if err := json.Unmarshal(request(map[string]any{"action": "create", "fields": fields}), &project); err != nil {
		t.Fatal(err)
	}
	preview := start(map[string]any{"action": "preview", "id": project.ID, "revision": project.Revision})
	ready := wait(preview.ID, true)
	response, err := http.Get(ready.URL)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("Studio readiness returned %d", response.StatusCode)
	}
	request(map[string]any{"action": "cancel", "job": preview.ID})
	for {
		value := readJob(preview.ID)
		if value.State != "running" {
			if value.State != "cancelled" {
				t.Fatalf("cancel state %s", value.State)
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}
	rendered := start(map[string]any{"action": "render", "id": project.ID, "revision": project.Revision})
	wait(rendered.ID, false)
	if err := json.Unmarshal(request(map[string]any{"action": "get", "id": project.ID}), &project); err != nil {
		t.Fatal(err)
	}
	if len(project.Renders) != 1 {
		t.Fatalf("render records: %+v", project.Renders)
	}
	path := filepath.Join(cfg.StateDir, "real-smoke.mp4")
	receipt := sdkCall[struct {
		Path  string
		Bytes int64
	}](t, ctx, admin, "remotionWorkbench", "download", map[string]any{"id": project.ID, "kind": "mp4", "render": project.Renders[0].ID, "path": path})
	bytes, err := os.ReadFile(path)
	if err != nil || len(bytes) < 100 || string(bytes[4:8]) != "ftyp" || receipt.Bytes != int64(len(bytes)) {
		t.Fatal(fmt.Sprintf("invalid real MP4 export: %+v %v", receipt, err))
	}
	t.Logf("real CLI prepare, Studio HTTP 200, cancellation, render and %d-byte MP4 download verified", receipt.Bytes)
}
