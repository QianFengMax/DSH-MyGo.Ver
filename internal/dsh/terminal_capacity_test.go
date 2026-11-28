package dsh

import (
	"context"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"
)

func terminalCapacityStream(t *testing.T) *TerminalStream {
	t.Helper()
	c := &Client{streams: map[string]*TerminalStream{}}
	c.closed.Store(true)
	s := newTerminalStream(c, context.Background(), "capacity")
	c.streamsMu.Lock()
	c.streams[s.id] = s
	c.streamsMu.Unlock()
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func terminalDrain(t *testing.T, s *TerminalStream) []TerminalFrame {
	t.Helper()
	var frames []TerminalFrame
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case frame, ok := <-s.Frames():
			if !ok {
				return frames
			}
			frames = append(frames, frame)
		case <-deadline.C:
			t.Fatal("terminal stream did not terminate")
		}
	}
}

func TestTerminalStreamCapacity(t *testing.T) {
	frame := TerminalFrame{Type: "snapshot", Screen: "你好\x1b[0m", Info: &TerminalInfo{ID: "screen", Title: "终端"}}
	encoded, err := json.Marshal(frame)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		limit    int
		pushes   int
		accepted int
	}{
		{"exact-full-envelope", 2 * len(encoded), 2, 2},
		{"cumulative-one-byte-over", 2*len(encoded) - 1, 2, 1},
		{"single-frame-one-byte-over", len(encoded) - 1, 1, 0},
		{"utf8-and-metadata-count", len(frame.Screen), 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := terminalCapacityStream(t)
			s.maxBytes = tc.limit
			for i := 0; i < tc.pushes; i++ {
				s.push(frame)
			}
			s.finish("")
			frames := terminalDrain(t, s)
			want := make([]TerminalFrame, tc.accepted)
			for i := range want {
				want[i] = frame
			}
			if tc.accepted != tc.pushes {
				want = append(want, TerminalFrame{Type: "error", Error: terminalOutputOverflow})
			}
			if !reflect.DeepEqual(frames, want) {
				t.Fatalf("capacity delivery: got %+v, want %+v", frames, want)
			}
		})
	}
}

func TestTerminalStreamCapacityIncludesInFlight(t *testing.T) {
	s := terminalCapacityStream(t)
	first := TerminalFrame{Type: "output", Data: "first"}
	encoded, _ := json.Marshal(first)
	s.maxBytes = len(encoded)
	s.push(first)
	// Let the pump dequeue the first frame without receiving it. Its bytes
	// must still prevent a second frame from fitting in this attachment.
	sdkWait(t, func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return len(s.queue) == 0
	}, "the first frame to be in flight")
	s.push(TerminalFrame{Type: "output", Data: "second"})
	s.finish("")
	frames := terminalDrain(t, s)
	want := []TerminalFrame{first, {Type: "error", Error: terminalOutputOverflow}}
	if !reflect.DeepEqual(frames, want) {
		t.Fatalf("in-flight bytes escaped capacity: %+v", frames)
	}
}

func TestTerminalStreamFrameCountBound(t *testing.T) {
	s := terminalCapacityStream(t)
	for i := 0; i <= terminalOutputMaxFrames; i++ {
		s.push(TerminalFrame{Type: "state", Sequence: int64(i + 1)})
	}
	s.finish("")
	frames := terminalDrain(t, s)
	if len(frames) != terminalOutputMaxFrames+1 || frames[len(frames)-1].Type != "error" {
		t.Fatalf("tiny frames escaped cumulative capacity: %d frames, last %+v", len(frames), frames[len(frames)-1])
	}
	for i, frame := range frames[:terminalOutputMaxFrames] {
		if frame.Sequence != int64(i+1) {
			t.Fatalf("ordered prefix changed at %d: %+v", i, frame)
		}
	}
}

func TestTerminalStreamFinishPreservesExitAndIgnoresLateFrames(t *testing.T) {
	s := terminalCapacityStream(t)
	code := 7
	want := []TerminalFrame{{Type: "output", Data: "tail"}, {Type: "state", Info: &TerminalInfo{State: "exited", ExitCode: &code}}}
	for _, frame := range want {
		s.push(frame)
	}
	s.finish("")
	s.push(TerminalFrame{Type: "output", Data: "late"})
	s.finish("late failure")
	if got := terminalDrain(t, s); !reflect.DeepEqual(got, want) {
		t.Fatalf("normal finish lost the tail/exit state: %+v", got)
	}
}

func TestTerminalStreamCloseStopsBlockedDelivery(t *testing.T) {
	for _, overflow := range []bool{false, true} {
		s := terminalCapacityStream(t)
		s.maxFrames = 1
		s.push(TerminalFrame{Type: "output", Data: "blocked"})
		if overflow {
			s.push(TerminalFrame{Type: "output", Data: "overflow"})
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-s.done:
		case <-time.After(2 * time.Second):
			t.Fatal("Close left a blocked terminal pump")
		}
		if got := terminalDrain(t, s); len(got) != 0 {
			t.Fatalf("explicit Close replayed abandoned output: %+v", got)
		}
	}
}

type terminalBlockedDetachWriter struct {
	client  *Client
	started chan struct{}
	release chan struct{}
}

func (w *terminalBlockedDetachWriter) Write(p []byte) (int, error) {
	var request command
	if err := json.Unmarshal(p, &request); err != nil {
		return 0, err
	}
	close(w.started)
	<-w.release
	w.client.pendingMu.Lock()
	reply := w.client.pending[request.CorrelationID]
	w.client.pendingMu.Unlock()
	if reply != nil {
		reply <- response{OK: true}
	}
	return len(p), nil
}
func (w *terminalBlockedDetachWriter) Close() error { return nil }

func TestTerminalStreamOverflowDoesNotBlockRPCReader(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	reply := make(chan response, 1)
	c := &Client{stdout: reader, done: make(chan struct{}), streams: map[string]*TerminalStream{}, pending: map[string]chan response{"unrelated": reply}, maxLine: 4 << 20}
	stdin := &terminalBlockedDetachWriter{client: c, started: make(chan struct{}), release: make(chan struct{})}
	c.stdin = stdin
	s := newTerminalStream(c, context.Background(), "blocked-consumer")
	s.maxBytes = 64
	c.streams[s.id] = s
	go c.readStdout(make(chan error, 1))
	defer func() { close(stdin.release); _ = s.Close() }()
	encoder := json.NewEncoder(writer)
	if err := encoder.Encode(map[string]any{"kind": "stream", "id": s.id, "frame": TerminalFrame{Type: "output", Data: strings.Repeat("x", 65)}}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-stdin.started:
	case <-time.After(2 * time.Second):
		t.Fatal("overflow did not detach the remote attachment")
	}
	written := make(chan error, 1)
	go func() { written <- encoder.Encode(response{Kind: "response", ID: "unrelated", OK: true}) }()
	select {
	case got := <-reply:
		if !got.OK {
			t.Fatal("unrelated response changed")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("terminal detach blocked the shared stdout RPC reader")
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
	frames := terminalDrain(t, s)
	if len(frames) != 1 || frames[0].Type != "error" || !strings.Contains(frames[0].Error, "重新连接") {
		t.Fatalf("slow consumer ended without a reconnect error: %+v", frames)
	}
}
