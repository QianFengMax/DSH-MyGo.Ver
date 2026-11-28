package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

// Each mounted credential starts masked and its inline eye changes only display.
func TestSecretMaskUserBubbleRevealsOnDemand(t *testing.T) {
	cases := []struct {
		name string
		text string
		mask string
	}{
		{"provider", "key sk-abcdefghijklmnopqrstuvwxyz1", "key sk-abcde**********************"},
		{"address", "https://alice:secret@host/path", "https://alice:******@host/path"},
		{"JWT", "Bearer eyJabcdefgh.eyJijklmnop.qrstuvwx", "Bearer eyJabcde************************"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			message := transcriptMessage{ID: "u-secret", Role: "user", Kind: "text", Text: tc.text}
			a := &desktop{}
			a.transcript.rows = []transcriptMessage{message}
			view := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(workbenchTheme)
				ui.Column(c).FillWidth().Children(func() { a.userNodeView(c, message) })
			}, 640, 240)
			if !secretBubbleHas(view, tc.mask) || secretBubbleHas(view, tc.text) {
				t.Fatalf("bubble should initially mask the credential; texts: %q", view.Texts())
			}
			if err := view.Click("显示凭据"); err != nil {
				t.Fatalf("reveal control: %v; texts: %q", err, view.Texts())
			}
			if !secretBubbleHas(view, tc.text) {
				t.Fatalf("reveal did not show the raw value; texts: %q", view.Texts())
			}
			if err := view.Click("隐藏凭据"); err != nil {
				t.Fatalf("hide control: %v; texts: %q", err, view.Texts())
			}
			if !secretBubbleHas(view, tc.mask) || secretBubbleHas(view, tc.text) {
				t.Fatalf("hide did not restore the mask; texts: %q", view.Texts())
			}
			if a.transcript.rows[0].Text != tc.text {
				t.Fatal("display masking changed the original message")
			}
		})
	}
}
