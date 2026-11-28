package app

import (
	"io"
	"sync"
	"sync/atomic"

	"dsh-mygo/internal/host/dsh"
	nativeterm "github.com/egoist/mygo/plugins/terminal"
)

// terminalTransport is one official attach stream. Closing an attachment leaves
// the shell alive; closing its tab separately calls terminal/close.
type terminalTransport interface {
	Frames() <-chan dsh.TerminalFrame
	Write([]byte) (int, error)
	WriteInput([]byte, bool) (int, error)
	Resize(cols, rows int) error
	Close() error
}

type terminalConnection struct {
	stream terminalTransport
	ready  chan struct{}
	stop   chan struct{}
	once   sync.Once
	bound  sync.Once
	view   *nativeterm.Terminal
	bytes  []byte
	ended  bool
	notify func(dsh.TerminalFrame)

	writable atomic.Bool
	mu       sync.Mutex
	cols     int
	rows     int
}

func newTerminalConnection(stream terminalTransport, notify func(dsh.TerminalFrame)) *terminalConnection {
	return &terminalConnection{stream: stream, ready: make(chan struct{}), stop: make(chan struct{}), notify: notify}
}

func (c *terminalConnection) bind(view *nativeterm.Terminal) {
	c.bound.Do(func() {
		c.view = view
		close(c.ready)
	})
}

func (c *terminalConnection) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	select {
	case <-c.stop:
		return 0, io.EOF
	case <-c.ready:
	}
	for len(c.bytes) == 0 {
		select {
		case <-c.stop:
			return 0, io.EOF
		case frame, ok := <-c.stream.Frames():
			select {
			case <-c.stop:
				return 0, io.EOF
			default:
			}
			if !ok {
				c.writable.Store(false)
				if !c.ended {
					c.notify(dsh.TerminalFrame{Type: "error", Error: "终端连接已结束，请重新连接。"})
				}
				return 0, io.EOF
			}
			switch frame.Type {
			case "snapshot", "state":
				if frame.Info != nil {
					c.view.Resize(frame.Info.Cols, frame.Info.Rows)
					c.ended = frame.Info.State == "exited" || frame.Info.State == "failed"
				}
				previous := c.writable.Swap(frame.Writable)
				c.notify(frame)
				if frame.Writable && !previous {
					go c.resizeCurrent()
				}
				if frame.Type == "snapshot" {
					// The snapshot is a complete serialized screen. Reset the local
					// emulator so reconnecting never appends a duplicate transcript.
					c.bytes = []byte("c" + frame.Screen)
				}
			case "output":
				c.bytes = []byte(frame.Data)
			case "error":
				c.writable.Store(false)
				c.notify(frame)
				return 0, io.EOF
			}
		}
	}
	n := copy(p, c.bytes)
	c.bytes = c.bytes[n:]
	return n, nil
}

func (c *terminalConnection) Write(p []byte) (int, error) {
	return c.WriteInput(p, false)
}

func (c *terminalConnection) WriteInput(p []byte, typed bool) (int, error) {
	select {
	case <-c.stop:
		return len(p), nil
	default:
	}
	if !c.writable.Load() {
		return len(p), nil
	}
	if _, err := c.stream.WriteInput(p, typed); err != nil {
		c.writable.Store(false)
		c.notify(dsh.TerminalFrame{Type: "error", Error: err.Error()})
	}
	// The native component owns one input queue for its lifetime. A refused
	// write must not terminate that queue or replay text after reconnection.
	return len(p), nil
}

func (c *terminalConnection) Resize(cols, rows int) error {
	c.mu.Lock()
	c.cols, c.rows = cols, rows
	c.mu.Unlock()
	if !c.writable.Load() {
		return nil
	}
	return c.resizeCurrent()
}

// Read the latest element size under the same lock that serializes resize sends.
// A delayed attach handshake must never overwrite a newer pane resize.
func (c *terminalConnection) resizeCurrent() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.stop:
		return nil
	default:
	}
	if !c.writable.Load() || c.cols < 2 || c.rows < 1 {
		return nil
	}
	if err := c.stream.Resize(c.cols, c.rows); err != nil {
		c.notify(dsh.TerminalFrame{Type: "error", Error: err.Error()})
		return err
	}
	return nil
}

func (c *terminalConnection) Close() error {
	var err error
	c.once.Do(func() {
		c.writable.Store(false)
		close(c.stop)
		err = c.stream.Close()
	})
	return err
}
