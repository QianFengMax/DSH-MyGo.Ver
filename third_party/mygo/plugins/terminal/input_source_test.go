package terminal

import (
	"encoding/base64"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

type sourceWrite struct {
	data  string
	typed bool
}

type sourceConn struct {
	*pipe
	writes []sourceWrite
}

func (p *sourceConn) WriteInput(data []byte, typed bool) (int, error) {
	p.mu.Lock()
	p.writes = append(p.writes, sourceWrite{string(data), typed})
	p.mu.Unlock()
	return len(data), nil
}

func (p *sourceConn) takeInputs(term *Terminal) []sourceWrite {
	written(term)
	p.mu.Lock()
	defer p.mu.Unlock()
	out := p.writes
	p.writes = nil
	return out
}

func sourceTerminal(t *testing.T, opts Options) (*Terminal, *sourceConn) {
	t.Helper()
	loadLib(t)
	conn := &sourceConn{pipe: newPipe()}
	opts.Conn = conn
	term, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { term.Close() })
	return term, conn
}

func sourceBytes(t *testing.T, writes []sourceWrite, typed bool) string {
	t.Helper()
	if len(writes) == 0 {
		t.Fatal("no input reached the connection")
	}
	var data strings.Builder
	for _, write := range writes {
		if write.typed != typed {
			t.Errorf("input %q: typed = %v, want %v", write.data, write.typed, typed)
		}
		data.WriteString(write.data)
	}
	return data.String()
}

// Identical bytes can come from a VT query or deliberate input. The optional
// connection gets their origin, and retains ordering across both sources.
func TestConnInputSources(t *testing.T) {
	term, conn := sourceTerminal(t, Options{})
	term.Feed([]byte("\x1b[6n"))
	term.Send([]byte("\x1b[1;1R"))
	got := conn.takeInputs(term)
	want := []sourceWrite{{"\x1b[1;1R", false}, {"\x1b[1;1R", true}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("writes = %#v, want %#v", got, want)
	}
	if got := conn.take(term); got != "" {
		t.Errorf("optional connection also received Write: %q", got)
	}

	tt := ui.NewTester(func(c *ui.Context) { View(c, term).Fill().AutoFocus() }, 400, 200)
	tt.Frame()
	conn.takeInputs(term)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Type("输入")
	if got := sourceBytes(t, conn.takeInputs(term), true); got != "\x03输入" {
		t.Errorf("keyboard and IME sent %q", got)
	}
	term.Feed([]byte("\x1b[?2004h"))
	term.Paste("paste")
	if got := sourceBytes(t, conn.takeInputs(term), true); got != "\x1b[200~paste\x1b[201~" {
		t.Errorf("paste sent %q", got)
	}
	term.Feed([]byte("\x1b[?1000h\x1b[?1006h"))
	tt.Frame()
	x, y := cellCenter(term, 2, 3)
	tt.Press(x, y)
	tt.Release(x, y)
	if got := sourceBytes(t, conn.takeInputs(term), true); got != "\x1b[<0;3;4M\x1b[<0;3;4m" {
		t.Errorf("mouse sent %q", got)
	}
	// Reading with the wheel must not claim an agent-owned terminal.
	tt.Wheel(x, y, 0, -40)
	if got := sourceBytes(t, conn.takeInputs(term), false); !strings.HasPrefix(got, "\x1b[<64;") {
		t.Errorf("wheel sent %q", got)
	}
	term.Feed([]byte("\x1b[?1000l\x1b[?1006l\x1b[?1049h\x1b[?1007h"))
	tt.Frame()
	conn.takeInputs(term)
	tt.Wheel(x, y, 0, -40)
	if got := sourceBytes(t, conn.takeInputs(term), false); !strings.Contains(got, "\x1b[A") && !strings.Contains(got, "\x1bOA") {
		t.Errorf("alternate-screen wheel sent %q", got)
	}
}

func TestConnPointerHoverDoesNotTakeControl(t *testing.T) {
	term, conn := sourceTerminal(t, Options{})
	tt := ui.NewTester(func(c *ui.Context) { View(c, term).Fill().AutoFocus() }, 400, 200)
	tt.Frame()
	conn.takeInputs(term)
	term.Feed([]byte("\x1b[?1003h\x1b[?1006h"))
	tt.Frame()
	x, y := cellCenter(term, 2, 3)
	tt.Move(x, y)
	if got := sourceBytes(t, conn.takeInputs(term), false); !strings.Contains(got, "\x1b[<35;3;4M") {
		t.Errorf("hover report = %q", got)
	}
	tt.Press(x, y)
	sourceBytes(t, conn.takeInputs(term), true)
	tt.Move(cellCenter(term, 3, 3))
	sourceBytes(t, conn.takeInputs(term), true)
	tt.Release(cellCenter(term, 3, 3))
	sourceBytes(t, conn.takeInputs(term), true)
	tt.Move(cellCenter(term, 4, 3))
	sourceBytes(t, conn.takeInputs(term), false)
}

func TestConnAutomaticInputSources(t *testing.T) {
	term, conn := sourceTerminal(t, Options{Theme: LightTheme()})
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			View(c, term).FillWidth().Grow(1).AutoFocus()
			ui.Button(c, "Elsewhere").Height(28)
		})
	}, 400, 200)
	tt.Frame()
	conn.takeInputs(term)
	term.Feed([]byte("\x1b[?1004h"))
	if err := tt.Click("Elsewhere"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := sourceBytes(t, conn.takeInputs(term), false); got != "\x1b[O" {
		t.Errorf("focus report = %q", got)
	}
	term.Feed([]byte("\x1b[?2031h"))
	term.UseTheme(DarkTheme())
	if got := sourceBytes(t, conn.takeInputs(term), false); got != "\x1b[?997;1n" {
		t.Errorf("color report = %q", got)
	}
}

func TestConnClipboardInputSources(t *testing.T) {
	for _, policy := range []ClipboardAccess{ClipboardDeny, ClipboardAllow} {
		t.Run(map[ClipboardAccess]string{ClipboardDeny: "deny", ClipboardAllow: "allow"}[policy], func(t *testing.T) {
			term, conn := sourceTerminal(t, Options{ClipboardRead: policy})
			tt := ui.NewTester(func(c *ui.Context) { View(c, term).Fill().AutoFocus() }, 400, 200)
			tt.SetClipboard("hello")
			term.Feed([]byte("\x1b]52;c;?\x1b\\"))
			tt.Frame()
			payload := ""
			if policy == ClipboardAllow {
				payload = base64.StdEncoding.EncodeToString([]byte("hello"))
			}
			if got := sourceBytes(t, conn.takeInputs(term), false); got != "\x1b]52;c;"+payload+"\x1b\\" {
				t.Errorf("clipboard reply = %q", got)
			}
		})
	}
}

func TestConnKittyPasteInputSources(t *testing.T) {
	term, conn := sourceTerminal(t, Options{})
	term.Feed([]byte("\x1b[?5522h"))
	payload := strings.Repeat("paste-data", 10_000)
	term.Paste(payload)
	event := sourceBytes(t, conn.takeInputs(term), true)
	_, after, ok := strings.Cut(event, ":pw=")
	if !ok || !strings.Contains(after, "\x1b") {
		t.Fatalf("no paste password in %q", event)
	}
	password := after[:strings.Index(after, "\x1b")]
	mime := base64.StdEncoding.EncodeToString([]byte("text/plain"))
	name := base64.StdEncoding.EncodeToString([]byte("Paste event"))
	term.Feed([]byte("\x1b]5522;type=read:pw=" + password + ":name=" + name + ";" + mime + "\x1b\\"))
	writes := conn.takeInputs(term)
	reply := sourceBytes(t, writes, true)
	if len(writes) < 2 {
		t.Fatalf("large paste did not cross queue writes: %d", len(writes))
	}
	var decoded strings.Builder
	for _, packet := range strings.Split(reply, "\x1b\\") {
		if _, data, ok := strings.Cut(packet, "status=DATA:mime="+mime+";"); ok {
			bytes, err := base64.StdEncoding.DecodeString(data)
			if err != nil {
				t.Fatal(err)
			}
			decoded.Write(bytes)
		}
	}
	if decoded.String() != payload || !strings.HasSuffix(reply, "status=DONE\x1b\\") {
		t.Fatal("paste reply lost data or its completion")
	}
	// The paste's synchronous callback scope and offered-data reply have ended.
	term.Feed([]byte("\x1b[6n"))
	sourceBytes(t, conn.takeInputs(term), false)
}

func TestConnInputSourcesFallback(t *testing.T) {
	loadLib(t)
	conn := newPipe()
	term, err := New(Options{Conn: conn})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Send([]byte("typed"))
	term.Feed([]byte("\x1b[6n"))
	if got := conn.take(term); got != "typed\x1b[1;1R" {
		t.Fatalf("legacy Write got %q", got)
	}
}
