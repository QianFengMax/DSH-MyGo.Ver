package app

import (
	"bytes"
	"errors"
	"image/png"
	"path/filepath"
	"testing"

	"dsh-mygo/internal/host/dsh"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// TestOfficialShellQuitPromptUsesOfficialCopy pins the copy of
// apps/desktop/src/locale.ts:243-246 and the choice quit-confirmation.ts:15-21
// makes for every inspection answer.
func TestOfficialShellQuitPromptUsesOfficialCopy(t *testing.T) {
	cases := []struct {
		name       string
		inspection quitInspection
		unknown    bool
		want       quitPrompt
		text       string
	}{
		{"idle quits silently", quitInspection{}, false, quitPromptNone, ""},
		{"running tasks", quitInspection{ActiveTasks: true}, false, quitPromptActive, "当前正在运行的任务将会中断"},
		{"scheduled reminders", quitInspection{ScheduledTasks: true}, false, quitPromptScheduled, "应用关闭期间，定时任务不会运行"},
		{"both", quitInspection{ActiveTasks: true, ScheduledTasks: true}, false, quitPromptActiveAndScheduled,
			"当前正在运行的任务将会中断，且应用关闭期间，定时任务不会运行"},
		// A failed or late Host inspection warns about running tasks instead of
		// quitting silently (quit-confirmation.ts:13-16).
		{"unknown warns like running", quitInspection{}, true, quitPromptActive, "当前正在运行的任务将会中断"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveQuitPrompt(tc.inspection, tc.unknown); got != tc.want {
				t.Fatalf("resolveQuitPrompt(%+v, unknown=%t) = %v, want %v", tc.inspection, tc.unknown, got, tc.want)
			}
			if got := quitPromptText(tc.want); got != tc.text {
				t.Fatalf("quitPromptText(%v) = %q, want %q", tc.want, got, tc.text)
			}
		})
	}
}

// TestOfficialShellQuitConfirmationRunningAndIdle covers the two states the
// confirmation must tell apart: running work asks before quitting, an idle
// application quits without a box (quit-confirmation.ts:68-77).
func TestOfficialShellQuitConfirmationRunningAndIdle(t *testing.T) {
	t.Run("idle quits without a box", func(t *testing.T) {
		shown := 0
		confirmation := &quitConfirmation{
			available: true,
			inspect:   func() (quitInspection, error) { return quitInspection{}, nil },
			show:      func(quitPrompt) bool { shown++; return false },
		}
		if !confirmation.confirm() {
			t.Fatal("an idle quit was blocked")
		}
		if shown != 0 {
			t.Fatalf("an idle quit opened %d confirmation boxes, want none", shown)
		}
	})

	t.Run("running tasks ask before quitting", func(t *testing.T) {
		var asked quitPrompt
		confirmation := &quitConfirmation{
			available: true,
			inspect:   func() (quitInspection, error) { return quitInspection{ActiveTasks: true}, nil },
			show:      func(prompt quitPrompt) bool { asked = prompt; return false },
		}
		if confirmation.confirm() {
			t.Fatal("cancelling the confirmation still quit")
		}
		if asked != quitPromptActive {
			t.Fatalf("confirmation prompt = %v, want the running-task explanation", asked)
		}

		confirmation = &quitConfirmation{
			available: true,
			inspect:   func() (quitInspection, error) { return quitInspection{ActiveTasks: true}, nil },
			show:      func(quitPrompt) bool { return true },
		}
		if !confirmation.confirm() {
			t.Fatal("choosing 退出 in the confirmation did not quit")
		}
	})

	t.Run("scheduled reminders ask", func(t *testing.T) {
		asked := quitPromptNone
		confirmation := &quitConfirmation{
			available: true,
			inspect:   func() (quitInspection, error) { return quitInspection{ScheduledTasks: true}, nil },
			show:      func(prompt quitPrompt) bool { asked = prompt; return false },
		}
		confirmation.confirm()
		if asked != quitPromptScheduled {
			t.Fatalf("confirmation prompt = %v, want the scheduled-task explanation", asked)
		}
	})

	t.Run("unknown inspection asks about running", func(t *testing.T) {
		asked := quitPromptNone
		confirmation := &quitConfirmation{
			available: true,
			inspect:   func() (quitInspection, error) { return quitInspection{}, errors.New("inspection timed out") },
			show:      func(prompt quitPrompt) bool { asked = prompt; return false },
		}
		confirmation.confirm()
		if asked != quitPromptActive {
			t.Fatalf("confirmation prompt = %v, want the running-task explanation", asked)
		}
	})

	t.Run("no Host quits without asking", func(t *testing.T) {
		confirmation := &quitConfirmation{
			available: false,
			inspect:   func() (quitInspection, error) { panic("inspect called without a Host") },
			show:      func(quitPrompt) bool { panic("confirmation shown without a Host") },
		}
		if !confirmation.confirm() {
			t.Fatal("a quit without a Host (nothing can run) was blocked")
		}
	})

	t.Run("a repeated request joins the open box", func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		shown := make(chan struct{}, 2)
		confirmation := &quitConfirmation{
			available: true,
			inspect: func() (quitInspection, error) {
				close(started)
				<-release
				return quitInspection{ActiveTasks: true}, nil
			},
			show: func(quitPrompt) bool { shown <- struct{}{}; return true },
		}
		done := make(chan bool, 1)
		go func() { done <- confirmation.confirm() }()
		<-started
		if confirmation.confirm() {
			t.Fatal("a repeated quit request quit on its own while the confirmation was open")
		}
		close(release)
		if !<-done {
			t.Fatal("the first confirmation did not resolve")
		}
		if len(shown) != 1 {
			t.Fatalf("the confirmation was shown %d times, want one open box (quit-confirmation.ts:51-58)", len(shown))
		}
	})

	t.Run("disposed refuses without a box", func(t *testing.T) {
		confirmation := &quitConfirmation{
			available: true,
			inspect:   func() (quitInspection, error) { return quitInspection{ActiveTasks: true}, nil },
			show:      func(quitPrompt) bool { panic("disposed confirmation showed a box") },
		}
		confirmation.dispose()
		if confirmation.confirm() {
			t.Fatal("a disposed confirmation approved a quit")
		}
	})
}

// TestOfficialShellActiveTasksNow covers the work this process tracks itself:
// a running turn, an undelivered message and a pending interaction all count
// (README.zh.md:80).
func TestOfficialShellActiveTasksNow(t *testing.T) {
	cases := []struct {
		name    string
		running map[string]bool
		sending map[string]bool
		pending map[string]*interaction
		want    bool
	}{
		{"nothing", map[string]bool{"chat": false}, map[string]bool{}, nil, false},
		{"running turn", map[string]bool{"chat": true}, map[string]bool{}, nil, true},
		{"sending message", map[string]bool{}, map[string]bool{"chat": true}, nil, true},
		{"pending interaction", map[string]bool{}, map[string]bool{}, map[string]*interaction{"chat": {}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := &desktop{running: tc.running, sending: tc.sending, pending: tc.pending}
			if got := a.activeTasksNow(); got != tc.want {
				t.Fatalf("activeTasksNow() = %t, want %t", got, tc.want)
			}
		})
	}
}

// TestOfficialShellQuitHostsAsksEachRuntimeOnce checks the inspection reaches
// every connected runtime once, the selected one included (main.ts:1266 has one
// host; this shell can hold one per opened project).
func TestOfficialShellQuitHostsAsksEachRuntimeOnce(t *testing.T) {
	client := &dsh.Client{}
	a := &desktop{client: client, runtimes: map[string]*projectRuntime{
		"first":  {client: client},
		"second": nil,
	}}
	if hosts := a.quitHosts(); len(hosts) != 1 {
		t.Fatalf("quitHosts() listed %d hosts, want the one connected runtime once", len(hosts))
	}
	if hosts := (&desktop{}).quitHosts(); len(hosts) != 0 {
		t.Fatalf("quitHosts() without a connection = %d, want none", len(hosts))
	}
}

// TestOfficialShellBackgroundCloseMarker pins the one-time hide acknowledgement
// file under the user data directory (main.ts:1261-1262, background-notice.ts:33).
func TestOfficialShellBackgroundCloseMarker(t *testing.T) {
	dir := t.TempDir()
	if backgroundCloseConfirmed(dir) {
		t.Fatal("a fresh user data directory already recorded the background confirmation")
	}
	if err := recordBackgroundCloseConfirmed(dir); err != nil {
		t.Fatalf("record background confirmation: %v", err)
	}
	if !backgroundCloseConfirmed(dir) {
		t.Fatal("the recorded background confirmation was not found")
	}
	if got, want := backgroundCloseMarker(dir), filepath.Join(dir, "background-close-confirmed"); got != want {
		t.Fatalf("marker path = %q, want %q", got, want)
	}
	if backgroundCloseConfirmed("") {
		t.Fatal("an empty user data directory reported a confirmation")
	}
}

// TestOfficialShellTrayUsesOfficialICO checks the embedded official tray bitmap:
// the ICO packs PNG entries at 16-64 pixels (README.zh.md:78) and the tray takes
// the 32px one as a PNG (third_party/mygo/modules.go:886).
func TestOfficialShellTrayUsesOfficialICO(t *testing.T) {
	icon := trayIconPNG(officialTrayICO)
	if len(icon) == 0 {
		t.Fatal("assets/official/tray.ico yielded no PNG bitmap")
	}
	if width, height := trayIconSize(icon); width != 32 || height != 32 {
		t.Fatalf("tray bitmap = %dx%d, want the official 32x32 entry", width, height)
	}
	if _, err := png.DecodeConfig(bytes.NewReader(icon)); err != nil {
		t.Fatalf("tray bitmap is not a PNG: %v", err)
	}
	if got := trayIconPNG([]byte("not an icon")); got != nil {
		t.Fatalf("garbage produced a %d-byte tray bitmap", len(got))
	}
	if trayIconPNG(nil) != nil {
		t.Fatal("nil data produced a tray bitmap")
	}
}

// TestOfficialShellTrayMenuKeepsOfficialRows pins the tray context menu: 打开
// <product>, a separator, 退出 <product> (tray.ts:35-39).
func TestOfficialShellTrayMenuKeepsOfficialRows(t *testing.T) {
	a := &desktop{}
	items := a.trayMenu().Items()
	if len(items) != 3 {
		t.Fatalf("tray menu has %d rows, want 3", len(items))
	}
	if items[0].Label != "打开 DSH-MyGo" {
		t.Errorf("tray row 1 = %q, want 打开 DSH-MyGo", items[0].Label)
	}
	if items[1].Type != mygo.Separator().Type {
		t.Errorf("tray row 2 is not a separator: %+v", items[1])
	}
	if items[2].Label != "退出 DSH-MyGo" {
		t.Errorf("tray row 3 = %q, want 退出 DSH-MyGo", items[2].Label)
	}
	if items[0].Click == nil || items[2].Click == nil {
		t.Error("tray rows have no actions")
	}
}

// TestOfficialShellTitleStripRolesFollowFill checks the caption's contrast
// switch: the start page's dark tint takes the dark sheet's label and hover
// roles even in a light theme, while the light sidebar takes the theme's
// interactive-bg-hover (preload-menu.ts:20-24, design-platform.css:394/411).
func TestOfficialShellTitleStripRolesFollowFill(t *testing.T) {
	if !surfaceIsDark(ui.Hex("#363738")) {
		t.Error("the start page tint #363738 did not count as a dark caption fill")
	}
	if surfaceIsDark(ui.Hex("#f9fafb")) {
		t.Error("the light sidebar fill #f9fafb counted as a dark caption fill")
	}
	if surfaceIsDark(ui.Hex("#1b1b1c")) == false {
		t.Error("the dark sidebar fill #1b1b1c did not count as a dark caption fill")
	}
}
