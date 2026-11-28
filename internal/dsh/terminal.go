package dsh

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

// TerminalShell is one verified shell the Host offers for a new terminal
// (packages/api/terminal-controller/src/types.ts TerminalShell).
type TerminalShell struct {
	Path string   `json:"path"`
	Name string   `json:"name"`
	Args []string `json:"args"`
}

// TerminalInfo is the Host-owned metadata carried by every screen baseline
// and state frame (packages/api/terminal-controller/src/types.ts
// WebTerminalInfo). A process exit never creates a replacement shell.
type TerminalInfo struct {
	ID          string        `json:"id"`
	Title       string        `json:"title"`
	Shell       TerminalShell `json:"shell"`
	CWD         string        `json:"cwd"`
	Cols        int           `json:"cols"`
	Rows        int           `json:"rows"`
	State       string        `json:"state"`
	ExitCode    *int          `json:"exitCode"`
	Error       string        `json:"error,omitempty"`
	Origin      string        `json:"origin"`
	Control     string        `json:"control"`
	SandboxMode string        `json:"sandboxMode,omitempty"`
}

// TerminalFrame is one frame of an official `terminal/attach` stream.
// Snapshot is a complete serialized screen; Output is ordered terminal bytes;
// State republishes metadata and writability; a local Error ends the stream
// after the Host connection failed.
type TerminalFrame struct {
	Type     string        `json:"type"`
	Sequence int64         `json:"sequence,omitempty"`
	Screen   string        `json:"screen,omitempty"`
	Data     string        `json:"data,omitempty"`
	Info     *TerminalInfo `json:"info,omitempty"`
	Writable bool          `json:"writable,omitempty"`
	Refusal  string        `json:"refusal,omitempty"`
	Error    string        `json:"error,omitempty"`
}

const terminalOutputMaxBytes = 2 * 1024 * 1024
const terminalOutputMaxFrames = 4096
const terminalOutputOverflow = "终端输出超过本次连接的缓冲上限；请重新连接以恢复当前屏幕"

type terminalQueuedFrame struct {
	frame TerminalFrame
	bytes int
}

// TerminalStream is one attachment's downlink. Closing it detaches this
// window; the shell stays alive until terminal/close.
type TerminalStream struct {
	id     string
	client *Client
	cancel context.CancelFunc
	out    chan TerminalFrame
	stop   chan struct{}
	done   chan struct{}

	mu             sync.Mutex
	cond           *sync.Cond
	queue          []terminalQueuedFrame
	bufferedBytes  int
	bufferedFrames int
	maxBytes       int
	maxFrames      int
	failure        string

	closed     bool
	closeOnce  sync.Once
	stopOnce   sync.Once
	detachOnce sync.Once
}

// AttachTerminal opens an official `terminal/attach` stream for one existing
// terminal. The returned stream owns the window's attachment: closing it never
// kills the shell.
func (c *Client) AttachTerminal(ctx context.Context, sessionID, terminalID string) (*TerminalStream, error) {
	if c == nil || c.closed.Load() {
		return nil, context.Canceled
	}
	if sessionID == "" || terminalID == "" {
		return nil, &RequestError{Code: "native/bad-request", Message: "session id and terminal id are required"}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stream := newTerminalStream(c, ctx, randomID())
	c.streamsMu.Lock()
	c.streams[stream.id] = stream
	c.streamsMu.Unlock()
	if err := c.call(ctx, command{Op: "terminal-attach", SessionID: sessionID, TerminalID: terminalID, StreamID: stream.id}, nil); err != nil {
		stream.discard()
		return nil, err
	}
	// Attach has been queued before cancellation can send detach. Starting this
	// watcher earlier could detach an unknown ID, then leave a late attach alive.
	go func() {
		select {
		case <-ctx.Done():
			_ = stream.Close()
		case <-stream.done:
		}
	}()
	return stream, nil
}

// Write sends raw terminal input over the attachment. The Go side speaks one
// request per line, so this is a synchronous uplink enqueue; the bridge assigns
// the official sequence number and acknowledgement window.
func (s *TerminalStream) Write(p []byte) (int, error) {
	return s.WriteInput(p, false)
}

// WriteInput preserves whether bytes came from a person or the emulator. Only
// person input transfers an agent terminal to user control.
func (s *TerminalStream) WriteInput(p []byte, typed bool) (int, error) {
	if s == nil || s.client == nil {
		return 0, context.Canceled
	}
	if len(p) == 0 {
		return 0, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	kind := "write"
	if typed {
		kind = "typed"
	}
	if err := s.client.call(ctx, command{Op: "terminal-input", StreamID: s.id, Input: kind, Data: string(p)}, nil); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Resize tells the Host's terminal the size the native view now shows.
func (s *TerminalStream) Resize(cols, rows int) error {
	if s == nil || s.client == nil {
		return context.Canceled
	}
	if cols < 2 || rows < 1 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.client.call(ctx, command{Op: "terminal-input", StreamID: s.id, Input: "resize", Cols: cols, Rows: rows}, nil)
}

// Frames yields snapshot, output and state frames until the attachment ends.
func (s *TerminalStream) Frames() <-chan TerminalFrame {
	if s == nil {
		return nil
	}
	return s.out
}

// Close detaches this window and releases its local emulator. The terminal
// process is left running for a later reconnect.
func (s *TerminalStream) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		s.closeLocal()
		s.detachRemote()
	})
	return nil
}

// discard closes a stream whose attach did not settle. A cancellation can
// arrive while the bridge is still resolving the Session, so send detach too:
// the bridge registers the stream before its first await and can abort it.
func (s *TerminalStream) discard() {
	s.closeOnce.Do(func() {
		s.closeLocal()
		s.detachRemote()
	})
}

// closeLocal wakes the pump even when it is idle. Closing stop alone does not:
// the pump waits on the condition variable with an empty queue.
func (s *TerminalStream) closeLocal() {
	s.stopOnce.Do(func() { close(s.stop) })
	s.cancel()
	s.mu.Lock()
	s.closed = true
	s.queue = nil
	s.cond.Signal()
	s.mu.Unlock()
	s.client.removeStream(s.id)
}

func newTerminalStream(client *Client, parent context.Context, id string) *TerminalStream {
	_, cancel := context.WithCancel(parent)
	stream := &TerminalStream{
		id: id, client: client, cancel: cancel,
		out: make(chan TerminalFrame), stop: make(chan struct{}), done: make(chan struct{}),
		maxBytes: terminalOutputMaxBytes, maxFrames: terminalOutputMaxFrames,
	}
	stream.cond = sync.NewCond(&stream.mu)
	go stream.pump()
	return stream
}

// detachRemote never runs on the shared stdout reader after a capacity failure.
func (s *TerminalStream) detachRemote() {
	s.detachOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.client.call(ctx, command{Op: "terminal-detach", StreamID: s.id}, nil)
	})
}

func (s *TerminalStream) pump() {
	defer close(s.done)
	defer close(s.out)
	defer s.cancel()
	defer s.client.removeStream(s.id)
	for {
		s.mu.Lock()
		for len(s.queue) == 0 && !s.closed {
			s.cond.Wait()
		}
		if len(s.queue) == 0 && s.closed {
			failure := s.failure
			s.mu.Unlock()
			if failure != "" {
				select {
				case s.out <- TerminalFrame{Type: "error", Error: failure}:
				case <-s.stop:
				}
			}
			return
		}
		next := s.queue[0]
		s.queue[0] = terminalQueuedFrame{}
		s.queue = s.queue[1:]
		s.mu.Unlock()
		select {
		case <-s.stop:
			return
		default:
		}
		select {
		case s.out <- next.frame:
			// The unbuffered send completes only when the consumer receives it.
			// Count this in-flight frame until then, even after dequeueing it.
			s.mu.Lock()
			s.bufferedBytes -= next.bytes
			s.bufferedFrames--
			s.mu.Unlock()
		case <-s.stop:
			return
		}
	}
}

func (s *TerminalStream) push(frame TerminalFrame) {
	encoded, _ := json.Marshal(frame)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if s.bufferedBytes+len(encoded) > s.maxBytes || s.bufferedFrames >= s.maxFrames {
		// Keep the accepted prefix and a reserved final error. Never resume this
		// generation after a missing frame; reattach recovers the Host screen.
		s.closed = true
		s.failure = terminalOutputOverflow
		s.cond.Signal()
		s.mu.Unlock()
		s.client.removeStream(s.id)
		go s.detachRemote()
		return
	}
	s.queue = append(s.queue, terminalQueuedFrame{frame: frame, bytes: len(encoded)})
	s.bufferedBytes += len(encoded)
	s.bufferedFrames++
	s.cond.Signal()
	s.mu.Unlock()
}

func (s *TerminalStream) finish(errText string) {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		s.failure = errText
		s.cond.Signal()
	}
	s.mu.Unlock()
}

func (c *Client) removeStream(id string) {
	c.streamsMu.Lock()
	delete(c.streams, id)
	c.streamsMu.Unlock()
}

func (c *Client) failStreams(message string) {
	c.streamsMu.Lock()
	streams := make([]*TerminalStream, 0, len(c.streams))
	for id, stream := range c.streams {
		delete(c.streams, id)
		streams = append(streams, stream)
	}
	c.streamsMu.Unlock()
	for _, stream := range streams {
		stream.finish(message)
	}
}
