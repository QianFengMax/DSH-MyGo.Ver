package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
)

func TestSessionMetaPrefersNewerProjectionsOverPagedHistory(t *testing.T) {
	var m sessionMeta
	apply := func(wire string) { m.apply(json.RawMessage(wire)) }
	// Opening a session can receive a newer control frame before its follow
	// snapshot. Neither the snapshot nor its page of records may regress it.
	apply(`{"type":"projection","key":"tokenUsage","seq":45,"value":{"uncachedInputTokens":125,"outputTokens":200,"cacheReadTokens":0,"cacheWriteTokens":0}}`)
	apply(`{"type":"snapshot","cursor":40,"hasMore":true,"records":[],"header":{"origin":"subagent"},"projections":{"asOfSeq":40,"values":{"sessionStats":{"turns":1,"steps":4,"llmMs":107,"toolMs":61,"ttftMs":103,"ttftSteps":4,"decodeMs":4,"decodeTokens":160},"tokenUsage":{"uncachedInputTokens":100,"outputTokens":160,"cacheReadTokens":0,"cacheWriteTokens":0}}}}`)
	if m.Activity == nil || m.Activity.Turns != 1 || m.Activity.Steps != 4 || m.Origin != "subagent" {
		t.Fatalf("snapshot should fill older unrelated metadata: %+v, origin %q", m.Activity, m.Origin)
	}
	if m.Usage == nil || m.Usage.TotalTokens() != 325 {
		t.Fatalf("older page overwrote the newest token count: %+v", m.Usage)
	}
	if got, known := m.Activity.DecodeSpeed(); !known || got != 40_000 {
		t.Fatalf("decode throughput = %v, %v", got, known)
	}
	apply(`{"type":"assistant/message","seq":46,"data":{"turn":7,"step":2,"usage":{"inputTokens":625,"outputTokens":600}}}`)
	if m.Usage.TotalTokens() != 325 || m.Activity.Steps != 4 {
		t.Fatal("raw assistant events must not duplicate the SDK's cumulative projections")
	}
	apply(`{"type":"projection","key":"tokenUsage","seq":46,"value":{"uncachedInputTokens":-1,"outputTokens":0,"cacheReadTokens":0,"cacheWriteTokens":0}}`)
	if m.Usage.TotalTokens() != 325 {
		t.Fatal("invalid metadata replaced the last valid reading")
	}
	apply(`{"type":"projection-baseline","projections":{"asOfSeq":47,"values":{"tokenUsage":{"uncachedInputTokens":75,"outputTokens":200,"cacheReadTokens":50,"cacheWriteTokens":15}}}}`)
	if m.Usage == nil || m.Usage.TotalTokens() != 340 || m.Activity != nil {
		t.Fatalf("whole projection baseline was not replaced: usage=%+v activity=%+v", m.Usage, m.Activity)
	}
	if got, known := m.Usage.CacheHit(); !known || got != "36" {
		t.Fatalf("cache hit must divide by the entire prompt-side input, including writes: %q, %v", got, known)
	}
	apply(`{"type":"projection","key":"sessionStats","seq":42,"value":{"turns":1,"steps":5,"llmMs":117,"toolMs":61,"ttftMs":112,"ttftSteps":5,"decodeMs":5,"decodeTokens":200}}`)
	if m.Activity != nil {
		t.Fatal("late frame resurrected an omitted capability")
	}
	m.reset()
	apply(`{"type":"projection","key":"tokenUsage","seq":0,"value":{"uncachedInputTokens":5,"outputTokens":3,"cacheReadTokens":0,"cacheWriteTokens":0}}`)
	if m.Usage == nil || m.Usage.TotalTokens() != 8 || m.Activity != nil || m.Origin != "" {
		t.Fatalf("metadata or watermark leaked across sessions: %+v", m)
	}
}

func TestSessionMetaUsesRecordedContextAndSeparateHeaderCapabilities(t *testing.T) {
	var m sessionMeta
	apply := func(wire string) { m.apply(json.RawMessage(wire)) }
	// The compact rich E2E capture had 85 projected tokens, not 25 pressure
	// tokens nor the heuristic sum of the composition breakdown.
	apply(`{"type":"snapshot","projections":{"asOfSeq":45,"values":{"contextPressure":{"projectedTokens":85,"pressureTokens":25,"contextWindow":1048576},"contextBreakdown":{"systemTokens":671,"toolsTokens":5629,"messageTokens":801},"permissions":{"currentValue":"workspace-write"},"subagentCatalog":[]}}}`)
	if used, capacity, percent, known := m.Context.Occupancy(); !known || used != 85 || capacity != 1048576 || percent != 0 {
		t.Fatalf("restored context occupancy = %d/%d (%d%%), known=%v", used, capacity, percent, known)
	}
	if m.ContextBreakdown == nil || m.ContextBreakdown.ToolsTokens != 5629 {
		t.Fatalf("missing SDK context composition: %+v", m.ContextBreakdown)
	}
	if m.PermissionPreset != "workspace-write" || m.AgentPreset != "" || m.Subagents == nil || len(m.Subagents) != 0 || m.Team != nil {
		t.Fatalf("permission, preset, catalog, or team presence conflated: %+v", m)
	}
	apply(`{"type":"projection","seq":46,"key":"agentPreset","value":"code"}`)
	apply(`{"type":"projection","seq":46,"key":"subagentCatalog","value":[{"id":"child-1","label":"设计核对","mode":"one-shot"}]}`)
	apply(`{"type":"projection","seq":46,"key":"agentTeam","value":{"members":[{"id":"session","name":"lead","role":"lead","phase":"active"},{"id":"child-2","name":"checker","role":"teammate","phase":"provisioning"}],"tasks":[]}}`)
	if m.AgentPreset != "code" || m.PermissionPreset != "workspace-write" || len(m.Subagents) != 1 || m.Subagents[0].ID != "child-1" || m.Team == nil || len(m.Team.Members) != 2 || m.Team.Members[1].Phase != "provisioning" {
		t.Fatalf("did not restore independent official header metadata: %+v", m)
	}
	apply(`{"type":"projection","seq":47,"key":"agentPreset","value":null}`)
	apply(`{"type":"projection","seq":47,"key":"contextPressure","value":{"pressureTokens":25}}`)
	if _, _, _, known := m.Context.Occupancy(); known || m.AgentPreset != "" {
		t.Fatal("a replacement reused omitted capacity or an old agent preset")
	}
}

func TestSessionMetaProjectionPresetOutranksCreationHeader(t *testing.T) {
	var m sessionMeta
	m.apply(json.RawMessage(`{"type":"snapshot","header":{"agentPreset":"standard"},"projections":{"asOfSeq":4,"values":{"agentPreset":"cordis"}}}`))
	if m.AgentPreset != "cordis" {
		t.Fatalf("snapshot restored creation preset over current projection: %q", m.AgentPreset)
	}
	m.apply(json.RawMessage(`{"type":"snapshot","header":{"agentPreset":"standard"},"projections":{"asOfSeq":8,"values":{"agentPreset":"code"}}}`))
	if m.AgentPreset != "code" {
		t.Fatalf("later snapshot regressed the current preset: %q", m.AgentPreset)
	}
	m.reset()
	m.apply(json.RawMessage(`{"type":"snapshot","header":{"agentPreset":"standard"}}`))
	if m.AgentPreset != "standard" {
		t.Fatalf("creation header was not used without a preset projection: %q", m.AgentPreset)
	}
}

func TestSessionMetaCacheHitDoesNotRoundPartialHitsToFull(t *testing.T) {
	for _, tc := range []struct {
		name   string
		read   int64
		missed int64
		label  string
	}{
		{"no prompt sample", 0, 0, ""},
		{"uncached", 0, 125, "0"},
		{"true full hit", 1000, 0, "100"},
		{"partial hit at integer tie", 995, 5, "99.5"},
		{"partial hit needs deeper precision", 99999, 1, "99.999"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usage := sessionUsage{UncachedInputTokens: tc.missed, CacheReadTokens: tc.read}
			if got, known := usage.CacheHit(); got != tc.label || known != (tc.label != "") {
				t.Fatalf("cache hit = %q (%v), want %q", got, known, tc.label)
			}
		})
	}
}

// This opt-in check goes through the real installed runtime, bridge control
// carrier, durable archive, and follow carrier. The loopback fixture supplies
// only the provider SSE response; it does not supply projection frames.
func TestSessionMetaInstalledSDKLiveAndColdReplay(t *testing.T) {
	runtimeRoot := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if runtimeRoot == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT to exercise live and persisted SDK metadata")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	workdir, state, fixtureDir := t.TempDir(), t.TempDir(), t.TempDir()
	portFile := filepath.Join(fixtureDir, "model-port.txt")
	fixture := exec.CommandContext(ctx, node, "scripts/fixtures/test-model.mjs", portFile)
	fixture.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot"), "TEMP=" + fixtureDir, "TMP=" + fixtureDir}
	// Discard the fixture's output: inheriting this process's stdout would keep
	// the go test output pipe open past the binary's exit.
	fixture.Stdout, fixture.Stderr = nil, nil
	if err := fixture.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fixture.Process.Kill(); _ = fixture.Wait() }()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	var port int
	for port == 0 {
		if b, err := os.ReadFile(portFile); err == nil {
			if _, err := fmt.Sscanf(strings.TrimSpace(string(b)), "%d", &port); err != nil || port < 1 || port > 65535 {
				t.Fatalf("invalid fixture port %q: %v", b, err)
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("fixture port not published: %v", ctx.Err())
		case <-tick.C:
		}
	}
	t.Setenv("DEEPSEEK_API_KEY", "mygo-local-fixture-not-a-secret")
	t.Setenv("DEEPSEEK_BASE_URL", fmt.Sprintf("http://127.0.0.1:%d", port))
	config := dsh.Config{RuntimeRoot: runtimeRoot, NodePath: node, StateDir: state, WorkingDirectory: workdir, PermissionMode: "read-only", InheritProviderCredentials: true}
	open := func() *dsh.Client {
		t.Helper()
		client, err := dsh.New(ctx, config)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		return client
	}
	client := open()
	session, err := client.Create(ctx, workdir)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Send(ctx, session.ID, "验收会话用量。请用一句话说明当前是本机测试。"); err != nil {
		t.Fatal(err)
	}
	waitFor := func(client *dsh.Client, ready func(dsh.Event) bool) {
		t.Helper()
		for {
			select {
			case <-ctx.Done():
				t.Fatalf("timed out waiting for real SDK metadata: %v", ctx.Err())
			case event, ok := <-client.Events():
				if !ok || event.Type == "error" {
					t.Fatalf("SDK event stream stopped: open=%v error=%+v", ok, event.Error)
				}
				if event.SessionID == session.ID && ready(event) {
					return
				}
			}
		}
	}
	var live sessionMeta
	var end bool
	keys := make(map[string]bool)
	waitFor(client, func(event dsh.Event) bool {
		live.apply(event.Raw)
		if event.Type == "turn/end" {
			end = true
		}
		if event.Type == "projection" {
			var delta struct{ Key string }
			if err := json.Unmarshal(event.Raw, &delta); err != nil {
				t.Fatal(err)
			}
			keys[delta.Key] = true
		}
		_, _, _, contextKnown := live.Context.Occupancy()
		return end && keys["sessionStats"] && keys["tokenUsage"] && keys["contextPressure"] &&
			live.Usage != nil && live.Usage.TotalTokens() > 0 && live.Activity != nil && live.Activity.Steps > 0 && contextKnown
	})
	if want := (sessionUsage{UncachedInputTokens: 25, OutputTokens: 40}); *live.Usage != want {
		t.Fatalf("live provider usage = %+v, want %+v", live.Usage, want)
	}
	if speed, ok := live.Activity.DecodeSpeed(); !ok || speed <= 0 || live.Activity.Turns != 1 || live.Activity.Steps != 1 || live.Activity.DecodeTokens != 40 {
		t.Fatalf("live official timing = %+v, speed=%v (%v)", live.Activity, speed, ok)
	}
	if live.AgentPreset != "" || live.Team != nil || live.Subagents == nil || len(live.Subagents) != 0 || live.PermissionPreset != "read-only" {
		t.Fatalf("unexpected deployment capabilities: preset=%q team=%+v catalog=%+v permission=%q", live.AgentPreset, live.Team, live.Subagents, live.PermissionPreset)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	cold := open()
	if _, err := cold.Open(ctx, workdir, session.ID); err != nil {
		t.Fatal(err)
	}
	var recovered sessionMeta
	waitFor(cold, func(event dsh.Event) bool {
		if event.Type != "snapshot" {
			return false
		}
		recovered.apply(event.Raw)
		return true
	})
	if !reflect.DeepEqual(recovered.Activity, live.Activity) || !reflect.DeepEqual(recovered.Usage, live.Usage) || !reflect.DeepEqual(recovered.Context, live.Context) || !reflect.DeepEqual(recovered.ContextBreakdown, live.ContextBreakdown) {
		t.Fatalf("cold SDK projection diverged: activity=%+v usage=%+v context=%+v breakdown=%+v", recovered.Activity, recovered.Usage, recovered.Context, recovered.ContextBreakdown)
	}
	used, capacity, percent, _ := recovered.Context.Occupancy()
	t.Logf("real SDK live+reopen: turns=%d steps=%d tokens=%d context=%d/%d (%d%%)", recovered.Activity.Turns, recovered.Activity.Steps, recovered.Usage.TotalTokens(), used, capacity, percent)
}
