package app

import (
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"dsh-mygo/internal/host/dsh"
	nativeterm "github.com/egoist/mygo/plugins/terminal"
)

type terminalTestTransport struct {
	frames chan dsh.TerminalFrame
	mu     sync.Mutex
	writes []bool
	sizes  [][2]int
	closed int
}

func (s *terminalTestTransport) Frames() <-chan dsh.TerminalFrame { return s.frames }
func (s *terminalTestTransport) Write(p []byte) (int, error)      { return s.WriteInput(p, false) }
func (s *terminalTestTransport) WriteInput(p []byte, typed bool) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes = append(s.writes, typed)
	return len(p), nil
}
func (s *terminalTestTransport) Resize(cols, rows int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sizes = append(s.sizes, [2]int{cols, rows})
	return nil
}
func (s *terminalTestTransport) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed++
	return nil
}

func TestTerminalConnectionInputOriginAndClose(t *testing.T) {
	s := &terminalTestTransport{}
	c := newTerminalConnection(s, func(dsh.TerminalFrame) {})
	c.writable.Store(true)
	c.Write([]byte("\x1b[1;1R"))
	c.WriteInput([]byte("人类输入"), true)
	c.Close()
	c.WriteInput([]byte("closed"), true)
	c.Close()
	if len(s.writes) != 2 || s.writes[0] || !s.writes[1] || s.closed != 1 {
		t.Fatalf("input origin/close mismatch: %+v, close=%d", s.writes, s.closed)
	}
}

func TestTerminalConnectionCloseBeforeBind(t *testing.T) {
	c := newTerminalConnection(&terminalTestTransport{}, func(dsh.TerminalFrame) {})
	done := make(chan error, 1)
	go func() { _, err := c.Read(make([]byte, 4)); done <- err }()
	c.Close()
	select {
	case err := <-done:
		if err != io.EOF {
			t.Fatalf("read after close: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("closing before bind left reader blocked")
	}
}

func TestTerminalConnectionLatestPaneSize(t *testing.T) {
	s := &terminalTestTransport{}
	c := newTerminalConnection(s, func(dsh.TerminalFrame) {})
	c.Resize(80, 24) // hidden/connecting view, no ownership yet
	c.Resize(42, 15) // actual split pane replaces startup size
	c.writable.Store(true)
	c.resizeCurrent()
	c.Resize(95, 32) // floating pane bounds
	if len(s.sizes) != 2 || s.sizes[0] != [2]int{42, 15} || s.sizes[1] != [2]int{95, 32} {
		t.Fatalf("pane size updates: %v", s.sizes)
	}
	c.Close()
	c.Resize(120, 40)
	if len(s.sizes) != 2 {
		t.Fatal("closed attachment sent resize")
	}
}

type terminalObservedInput struct {
	typed bool
	data  string
}

type terminalObservedSDK struct {
	*dsh.TerminalStream
	typed chan terminalObservedInput
}

func (s *terminalObservedSDK) WriteInput(p []byte, typed bool) (int, error) {
	s.typed <- terminalObservedInput{typed: typed, data: string(p)}
	return s.TerminalStream.WriteInput(p, typed)
}

func TestInstalledSDKTerminalNativeEmulator(t *testing.T) {
	runtime := os.Getenv("DSH_MYGO_RUNTIME_ROOT")
	if runtime == "" {
		t.Skip("set DSH_MYGO_RUNTIME_ROOT for native emulator integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c, err := dsh.New(ctx, dsh.Config{RuntimeRoot: runtime, StateDir: t.TempDir(), WorkingDirectory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	}()
	session, err := c.Create(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	const id = "native-emulator-integration"
	var info dsh.TerminalInfo
	if err := terminalCall(ctx, c, "create", &info, session.ID, map[string]any{"id": id, "cols": 80, "rows": 24}); err != nil {
		t.Fatal(err)
	}
	stream, err := c.AttachTerminal(ctx, session.ID, id)
	if err != nil {
		t.Fatal(err)
	}
	observed := &terminalObservedSDK{TerminalStream: stream, typed: make(chan terminalObservedInput, 100)}
	frames := make(chan dsh.TerminalFrame, 100)
	conn := newTerminalConnection(observed, func(f dsh.TerminalFrame) { frames <- f })
	view, err := nativeterm.New(nativeterm.Options{Conn: conn, ResizeByConn: true, NoExitMessage: true})
	if err != nil {
		t.Fatal(err)
	}
	defer view.Close()
	conn.bind(view)
	for {
		select {
		case f := <-frames:
			if f.Type == "error" {
				t.Fatal(f.Error)
			}
			if f.Type == "snapshot" {
				goto ready
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
ready:
	view.Send([]byte("echo mygo-native-emulator-ok\r"))
	for {
		select {
		case input := <-observed.typed:
			if strings.Contains(input.data, "mygo-native-emulator-ok") {
				if !input.typed {
					t.Fatal("native person input lost its typed flag")
				}
				goto sent
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
sent:
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for !strings.Contains(view.Text(), "mygo-native-emulator-ok") {
		select {
		case <-tick.C:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if err := conn.Resize(44, 16); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case f := <-frames:
			if f.Info != nil && f.Info.Cols == 44 && f.Info.Rows == 16 {
				goto resized
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
resized:
	view.Close()
	if err := terminalCall(ctx, c, "close", nil, session.ID, id); err != nil {
		t.Fatal(err)
	}
}
