package dsh

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestInstalledSDKTerminalAttach exercises the same Host path the native
// rightbar terminal uses: the official terminal controller allocates a shell,
// `terminal/attach` streams its screen and command output, resize reaches the
// Host, detaching preserves the screen for reattachment, and closing removes
// the terminal from the Host list. It is skipped unless an installed runtime
// is named, like the other real SDK tests.
func TestInstalledSDKTerminalAttach(t *testing.T) {
	ctx, cfg := sdkTestConfig(t)
	cfg.Administration = false
	cfg.ManagementStateDir = ""
	client := sdkTestClient(t, ctx, cfg)

	session, err := client.Create(ctx, cfg.WorkingDirectory)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	var shells []TerminalShell
	raw, err := client.Call(ctx, "terminal", "shells", session.ID)
	if err != nil {
		t.Fatalf("terminal/shells: %v", err)
	}
	if err := json.Unmarshal(raw, &shells); err != nil || len(shells) == 0 {
		t.Fatalf("decode shells (%d): %v", len(shells), err)
	}
	const id = "native-attach-test"
	request := map[string]any{"id": id, "cols": 80, "rows": 24, "shellPath": shells[0].Path}
	raw, err = client.Call(ctx, "terminal", "create", session.ID, request)
	if err != nil {
		t.Fatalf("terminal/create: %v", err)
	}
	var info TerminalInfo
	if err := json.Unmarshal(raw, &info); err != nil || info.ID != id || info.State != "running" {
		t.Fatalf("unexpected created terminal: %s (%v)", raw, err)
	}

	stream, err := client.AttachTerminal(ctx, session.ID, id)
	if err != nil {
		t.Fatalf("terminal/attach: %v", err)
	}
	first := waitTerminalFrame(t, ctx, stream, func(frame TerminalFrame) bool { return frame.Type == "snapshot" })
	if first.Info == nil || first.Info.ID != id || !first.Writable {
		t.Fatalf("unexpected initial screen frame: %+v", first)
	}

	const marker = "mygo-terminal-attach-ok"
	// cmd, PowerShell and POSIX shells preserve the single quotes inside this
	// double-quoted expression. Echoing the command cannot produce the marker.
	const command = `node -p "['mygo','terminal','attach','ok'].join('-')"`
	if _, err := stream.Write([]byte(command + "\r")); err != nil {
		t.Fatalf("write terminal input: %v", err)
	}
	var output strings.Builder
	waitTerminalFrame(t, ctx, stream, func(frame TerminalFrame) bool {
		if frame.Type != "output" {
			return false
		}
		output.WriteString(frame.Data)
		return strings.Contains(output.String(), marker)
	})

	if err := stream.Resize(100, 30); err != nil {
		t.Fatalf("resize terminal: %v", err)
	}
	sdkWait(t, func() bool {
		var rows []TerminalInfo
		raw, err := client.Call(ctx, "terminal", "list", session.ID)
		if err != nil || json.Unmarshal(raw, &rows) != nil {
			return false
		}
		for _, row := range rows {
			if row.ID == id {
				return row.Cols == 100 && row.Rows == 30
			}
		}
		return false
	}, "terminal resize to reach the Host")

	if err := stream.Close(); err != nil {
		t.Fatalf("detach terminal: %v", err)
	}
	reconnected, err := client.AttachTerminal(ctx, session.ID, id)
	if err != nil {
		t.Fatalf("reattach terminal: %v", err)
	}
	again := waitTerminalFrame(t, ctx, reconnected, func(frame TerminalFrame) bool { return frame.Type == "snapshot" })
	if !strings.Contains(again.Screen, marker) {
		t.Fatalf("reattached screen lost prior output: %q", again.Screen)
	}
	if err := reconnected.Close(); err != nil {
		t.Fatalf("detach reconnected terminal: %v", err)
	}
	if _, err := client.Call(ctx, "terminal", "close", session.ID, id); err != nil {
		t.Fatalf("terminal/close: %v", err)
	}
	sdkWait(t, func() bool {
		raw, err := client.Call(ctx, "terminal", "list", session.ID)
		if err != nil {
			return false
		}
		var rows []TerminalInfo
		return json.Unmarshal(raw, &rows) == nil && len(rows) == 0
	}, "terminal close to remove the row")
}

// A closed attachment must wake an idle pump: Close used to close stop while
// the pump waited on the empty-queue condition variable, leaking a goroutine
// per closed terminal.
func TestTerminalStreamCloseStopsIdlePump(t *testing.T) {
	c := &Client{streams: map[string]*TerminalStream{}}
	c.closed.Store(true) // discard's detach call settles without a live bridge.
	stream := newTerminalStream(c, context.Background(), "close-pump")
	c.streams[stream.id] = stream
	stream.discard()
	select {
	case <-stream.done:
	case <-time.After(2 * time.Second):
		t.Fatal("terminal stream pump stayed blocked after discard")
	}
	if _, ok := c.streams[stream.id]; ok {
		t.Fatal("discarded terminal stream stayed registered")
	}
}

func TestTerminalStreamFinishDrainsOutput(t *testing.T) {
	c := &Client{streams: map[string]*TerminalStream{}}
	c.closed.Store(true)
	stream := newTerminalStream(c, context.Background(), "drain")
	c.streamsMu.Lock()
	c.streams[stream.id] = stream
	c.streamsMu.Unlock()
	for i := 0; i < 1024; i++ {
		stream.push(TerminalFrame{Type: "output", Data: fmt.Sprintf("行-%04d", i)})
	}
	stream.finish("connection lost")
	for i := 0; i < 1024; i++ {
		frame := <-stream.Frames()
		if frame.Type != "output" || frame.Data != fmt.Sprintf("行-%04d", i) {
			t.Fatalf("output %d lost or reordered: %+v", i, frame)
		}
	}
	if frame := <-stream.Frames(); frame.Type != "error" || frame.Error != "connection lost" {
		t.Fatalf("missing final error: %+v", frame)
	}
	if _, ok := <-stream.Frames(); ok {
		t.Fatal("stream did not finish")
	}
	<-stream.done
	c.streamsMu.Lock()
	defer c.streamsMu.Unlock()
	if len(c.streams) != 0 {
		t.Fatal("finished stream retained its registration")
	}
}

func waitTerminalFrame(t *testing.T, ctx context.Context, stream *TerminalStream, match func(TerminalFrame) bool) TerminalFrame {
	t.Helper()
	timer := time.NewTimer(45 * time.Second)
	defer timer.Stop()
	for {
		select {
		case frame, ok := <-stream.Frames():
			if !ok {
				t.Fatalf("terminal stream ended before a matching frame")
			}
			if frame.Type == "error" {
				t.Fatalf("terminal stream failed: %s", frame.Error)
			}
			if match(frame) {
				return frame
			}
		case <-timer.C:
			t.Fatalf("timed out waiting for terminal frame")
		case <-ctx.Done():
			t.Fatalf("terminal context ended: %v", ctx.Err())
		}
	}
}
