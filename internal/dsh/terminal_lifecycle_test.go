package dsh

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// Cancel at the precise wire write, before the attach request receives any
// reply. The only legal cleanup order is attach followed by detach.
type terminalCancelWriter struct {
	client *Client
	cancel context.CancelFunc
	ops    []string
}

func (w *terminalCancelWriter) Write(p []byte) (int, error) {
	var request command
	if err := json.Unmarshal(p, &request); err != nil {
		return 0, err
	}
	w.ops = append(w.ops, request.Op)
	if request.Op == "terminal-attach" {
		w.cancel()
	} else {
		w.client.pendingMu.Lock()
		reply := w.client.pending[request.CorrelationID]
		w.client.pendingMu.Unlock()
		reply <- response{OK: true}
	}
	return len(p), nil
}
func (w *terminalCancelWriter) Close() error { return nil }

func TestTerminalAttachCancellationWireOrder(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &Client{streams: map[string]*TerminalStream{}, pending: map[string]chan response{}, done: make(chan struct{})}
	w := &terminalCancelWriter{client: c, cancel: cancel}
	c.stdin = w
	stream, err := c.AttachTerminal(ctx, "session", "terminal")
	if stream != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("attach cancellation: %v, %v", stream, err)
	}
	if strings.Join(w.ops, ",") != "terminal-attach,terminal-detach" {
		t.Fatalf("wire order: %v", w.ops)
	}
	c.streamsMu.Lock()
	defer c.streamsMu.Unlock()
	if len(c.streams) != 0 {
		t.Fatal("canceled attach stayed registered")
	}
}

func TestTerminalAttachAlreadyCanceledDoesNotSend(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := &Client{streams: map[string]*TerminalStream{}}
	// No stdin exists: trying to send would panic.
	if stream, err := c.AttachTerminal(ctx, "session", "terminal"); stream != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("already canceled attach: %v, %v", stream, err)
	}
}

func TestInstalledSDKTerminalCancelAttach(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	cfg.Administration, cfg.ManagementStateDir = false, ""
	c := sdkTestClient(t, ctx, cfg)
	session, err := c.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	shells := sdkCall[[]TerminalShell](t, ctx, c, "terminal", "shells", session.ID)
	if len(shells) == 0 {
		t.Fatal("no shell")
	}
	const id = "cancel-attach"
	sdkCall[TerminalInfo](t, ctx, c, "terminal", "create", session.ID, map[string]any{"id": id, "cols": 80, "rows": 24, "shellPath": shells[0].Path})
	for i := 0; i < 4; i++ {
		attachCtx, cancel := context.WithCancel(ctx)
		go cancel()
		stream, err := c.AttachTerminal(attachCtx, session.ID, id)
		if err == nil {
			stream.Close()
		}
	}
	stream, err := c.AttachTerminal(ctx, session.ID, id)
	if err != nil {
		t.Fatal(err)
	}
	baseline := waitTerminalFrame(t, ctx, stream, func(f TerminalFrame) bool { return f.Type == "snapshot" })
	if !baseline.Writable {
		t.Fatal("canceled attachments kept control")
	}
	if _, err := stream.WriteInput([]byte("echo cancel-attach-ready\r"), true); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	waitTerminalFrame(t, ctx, stream, func(f TerminalFrame) bool {
		output.WriteString(f.Data)
		return strings.Contains(output.String(), "cancel-attach-ready")
	})
	stream.Close()
	if _, err := c.Call(ctx, "terminal", "close", session.ID, id); err != nil {
		t.Fatal(err)
	}
}

func TestInstalledSDKTerminalExit(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	cfg.Administration, cfg.ManagementStateDir = false, ""
	c := sdkTestClient(t, ctx, cfg)
	session, err := c.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	const id = "terminal-exit"
	sdkCall[TerminalInfo](t, ctx, c, "terminal", "create", session.ID, map[string]any{"id": id, "cols": 80, "rows": 24})
	stream, err := c.AttachTerminal(ctx, session.ID, id)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	waitTerminalFrame(t, ctx, stream, func(f TerminalFrame) bool { return f.Type == "snapshot" })
	if _, err := stream.WriteInput([]byte("echo terminal-final-tail\rexit 7\r"), true); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	exit := waitTerminalFrame(t, ctx, stream, func(f TerminalFrame) bool {
		output.WriteString(f.Data)
		return f.Info != nil && f.Info.State == "exited"
	})
	if exit.Info.ExitCode == nil || *exit.Info.ExitCode != 7 || !strings.Contains(output.String(), "terminal-final-tail") {
		t.Fatalf("exit lost output/code: %+v, %q", exit.Info, output.String())
	}
	stream.Close()
	if _, err := c.Call(ctx, "terminal", "close", session.ID, id); err != nil {
		t.Fatal(err)
	}
}

func TestInstalledSDKTerminalLifecycle(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	cfg.Administration, cfg.ManagementStateDir = false, ""
	c := sdkTestClient(t, ctx, cfg)
	session, err := c.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatal(err)
	}
	shells := sdkCall[[]TerminalShell](t, ctx, c, "terminal", "shells", session.ID)
	if len(shells) == 0 {
		t.Fatal("no shell")
	}
	for _, id := range []string{"lifecycle-first", "lifecycle-second"} {
		sdkCall[TerminalInfo](t, ctx, c, "terminal", "create", session.ID, map[string]any{"id": id, "cols": 80, "rows": 24, "shellPath": shells[0].Path})
	}
	first, err := c.AttachTerminal(ctx, session.ID, "lifecycle-first")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := c.AttachTerminal(ctx, session.ID, "lifecycle-second")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, stream := range []*TerminalStream{first, second} {
		baseline := waitTerminalFrame(t, ctx, stream, func(f TerminalFrame) bool { return f.Type == "snapshot" })
		if !baseline.Writable {
			t.Fatal("new attachment failed to acquire input")
		}
	}
	if _, err := first.WriteInput([]byte("echo terminal-first-only\r"), true); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	waitTerminalFrame(t, ctx, first, func(f TerminalFrame) bool {
		output.WriteString(f.Data)
		return strings.Contains(output.String(), "terminal-first-only")
	})
	second.Close()
	second, err = c.AttachTerminal(ctx, session.ID, "lifecycle-second")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	baseline := waitTerminalFrame(t, ctx, second, func(f TerminalFrame) bool { return f.Type == "snapshot" })
	if strings.Contains(baseline.Screen, "terminal-first-only") {
		t.Fatal("one terminal leaked output to another")
	}
	if _, err := second.WriteInput([]byte("echo terminal-second-ready\r"), true); err != nil {
		t.Fatal(err)
	}
	var secondOutput strings.Builder
	waitTerminalFrame(t, ctx, second, func(f TerminalFrame) bool {
		secondOutput.WriteString(f.Data)
		return strings.Contains(secondOutput.String(), "terminal-second-ready")
	})
	first.Close()
	second.Close()
	for _, id := range []string{"lifecycle-first", "lifecycle-second"} {
		if _, err := c.Call(ctx, "terminal", "close", session.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	sdkWait(t, func() bool {
		c.streamsMu.Lock()
		defer c.streamsMu.Unlock()
		return len(c.streams) == 0
	}, "all terminal attachments to release")
}
