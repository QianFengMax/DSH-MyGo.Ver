package main

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func secretBubbleHas(view *ui.Tester, text string) bool {
	_, ok := view.AccessByRole(ui.RoleText, text)
	return ok
}

func secretButtons(view *ui.Tester, label string) []ui.AccessInfo {
	var buttons []ui.AccessInfo
	for _, node := range view.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == label {
			buttons = append(buttons, node)
		}
	}
	return buttons
}

func pressSecret(t *testing.T, view *ui.Tester, label string, index int) {
	t.Helper()
	buttons := secretButtons(view, label)
	if index >= len(buttons) {
		t.Fatalf("missing %s %d; accessible nodes: %+v", label, index, view.AccessAll())
	}
	r := buttons[index].Bounds
	view.ClickAt(r.X+r.W/2, r.Y+r.H/2)
}

func requireSecretBubble(t *testing.T, view *ui.Tester, want string) {
	t.Helper()
	if !secretBubbleHas(view, want) {
		t.Fatalf("bubble should read %q; accessible nodes: %+v", want, view.AccessAll())
	}
}

func recordSecretMaskFrame(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	// Opt-in evidence from the same native renderer used by the interaction test.
	dir := os.Getenv("SECRET_MASK_EVIDENCE")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, view.Image())
	closeErr := file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestSecretMaskValuesRevealIndependentlyAndCopyOriginal(t *testing.T) {
	const raw = "前文 https://a:secret@host/path\n后文 https://b:secret@host/end 保留"
	const masked = "前文 https://a:******@host/path\n后文 https://b:******@host/end 保留"
	message := transcriptMessage{ID: "same-values", Role: "user", Kind: "text", Text: raw}
	a := &desktop{}
	a.transcript.rows = []transcriptMessage{message}
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).FillWidth().Children(func() { a.userNodeView(c, message) })
	}, 800, 280)
	requireSecretBubble(t, view, masked)
	if got := len(secretButtons(view, "显示凭据")); got != 2 {
		t.Fatalf("each value needs an inline reveal control, got %d", got)
	}
	recordSecretMaskFrame(t, view, "00-two-masked")
	pressSecret(t, view, "显示凭据", 0)
	requireSecretBubble(t, view, "前文 https://a:secret@host/path\n后文 https://b:******@host/end 保留")
	if buttons := secretButtons(view, "隐藏凭据"); len(buttons) != 1 || !buttons[0].Checked {
		t.Fatalf("first eye must be pressed alone: %+v", buttons)
	}
	recordSecretMaskFrame(t, view, "01-first-revealed")
	pressSecret(t, view, "显示凭据", 0)
	requireSecretBubble(t, view, raw)
	pressSecret(t, view, "隐藏凭据", 0)
	requireSecretBubble(t, view, "前文 https://a:******@host/path\n后文 https://b:secret@host/end 保留")
	pressSecret(t, view, "隐藏凭据", 0)
	requireSecretBubble(t, view, masked)
	if err := view.Click("复制"); err != nil {
		t.Fatal(err)
	}
	if view.Clipboard() != raw || a.transcript.rows[0].Text != raw {
		t.Fatal("per-value masking must preserve copy and model/edit input")
	}
}

func TestSecretMaskRemountMessageSessionAndRawChangesStartHidden(t *testing.T) {
	const raw = "https://alice:secret@host/path"
	message := transcriptMessage{ID: "user", Role: "user", Kind: "text", Text: raw}
	a := &desktop{sessionID: "one"}
	mounted := true
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).FillWidth().Children(func() {
			if mounted {
				a.userNodeView(c, message)
			}
		})
	}, 700, 220)
	for _, change := range []struct {
		name  string
		apply func()
	}{
		{"unmount", func() { mounted = false; view.Frame(); mounted = true }},
		{"different message", func() { message.ID = "other" }},
		{"different session with same message ID", func() { a.sessionID = "two" }},
		{"return to previous session", func() { a.sessionID = "one" }},
		{"replace original at the same position", func() { message.Text = "https://alice:second@host/path" }},
		{"restore an earlier original", func() { message.Text = raw }},
		{"different conversation view", func() { a.activeTab = "trajectory" }},
	} {
		t.Run(change.name, func(t *testing.T) {
			pressSecret(t, view, "显示凭据", 0)
			requireSecretBubble(t, view, message.Text)
			change.apply()
			view.Frame()
			requireSecretBubble(t, view, "https://alice:******@host/path")
			if secretBubbleHas(view, message.Text) || len(secretButtons(view, "隐藏凭据")) != 0 {
				t.Fatal("a new mounted identity or original inherited a revealed credential")
			}
		})
	}
}

func TestSecretMaskInlineEyesKeepMonospaceGeometryAndKeyboard(t *testing.T) {
	// A proportional font would give these equal-length passwords different widths.
	message := transcriptMessage{ID: "geometry", Role: "user", Kind: "text", Text: "https://a:WiiiWW@host https://b:iiiiii@host"}
	a := &desktop{}
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).FillWidth().Children(func() { a.secretTextView(c, message) })
	}, 900, 200)
	before := secretButtons(view, "显示凭据")
	if len(before) != 2 {
		t.Fatalf("two eyes expected: %+v", view.AccessAll())
	}
	view.Key(0, ui.KeyTab)
	view.Key(0, ui.KeyEnter)
	requireSecretBubble(t, view, "https://a:WiiiWW@host https://b:******@host")
	view.Key(0, ui.KeyTab)
	view.Key(0, ui.KeySpace)
	requireSecretBubble(t, view, message.Text)
	after := secretButtons(view, "隐藏凭据")
	for i := range before {
		if i >= len(after) || math.Abs(float64(before[i].Bounds.X-after[i].Bounds.X)) > .5 || math.Abs(float64(before[i].Bounds.Y-after[i].Bounds.Y)) > .5 {
			t.Fatalf("revealing changed the inline eye position, before=%+v after=%+v", before, after)
		}
	}
	recordSecretMaskFrame(t, view, "02-keyboard-revealed")
}

func TestSecretMaskMultilineBlocksPreserveLayout(t *testing.T) {
	const raw = "首行\r\n-----BEGIN PRIVATE KEY-----\r\nMIIEvQIBADANBg\r\n-----END PRIVATE KEY-----\r\n结尾\t原样"
	message := transcriptMessage{ID: "multiline", Role: "user", Kind: "text", Text: raw}
	a := &desktop{}
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).FillWidth().Children(func() { a.secretTextView(c, message) })
	}, 360, 340)
	want := "首行\r\n-----BEGIN PRIVATE KEY-----\r\n**************\r\n-----END PRIVATE KEY-----\r\n结尾\t原样"
	requireSecretBubble(t, view, want)
	masked, ok := view.AccessByRole(ui.RoleText, want)
	if !ok || masked.Bounds.H < 5*20 || masked.Bounds.W > 360.5 {
		t.Fatalf("multiline bubble lost line breaks or overflowed: %+v", masked)
	}
	pressSecret(t, view, "显示凭据", 0)
	requireSecretBubble(t, view, raw)
	revealed, _ := view.AccessByRole(ui.RoleText, raw)
	if math.Abs(float64(masked.Bounds.H-revealed.Bounds.H)) > .5 {
		t.Fatalf("revealing reflowed the key block: mask=%+v raw=%+v", masked.Bounds, revealed.Bounds)
	}
	recordSecretMaskFrame(t, view, "03-multiline-block")
	if strings.Count(want, "\r\n") != strings.Count(raw, "\r\n") {
		t.Fatal("test input lost line breaks")
	}
}
