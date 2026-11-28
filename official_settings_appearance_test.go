package main

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSettingsOfficialTypographyDisclosure(t *testing.T) {
	entry := settingsNamespaceView{NS: "ui-theme", Value: json.RawMessage(`{"fontSize":14,"codeFontSize":11,"terminalFontSize":13,"textFontFamily":"","codeFontFamily":"","terminalFontFamily":""}`)}
	a := &desktop{}
	a.settings.loaded = true
	a.settings.namespaces = []settingsNamespaceView{entry}
	view := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(workbenchTheme)
		ui.Column(c).Fill().Children(func() { a.settingsOfficialTypography(c, entry) })
	}, 720, 800)
	view.Frame()
	if !view.HasText("字号大小") || view.HasText("正文字体") || view.HasText("代码字号") || view.HasText("终端字号") {
		t.Fatalf("collapsed font group did not contain only the text size row: %v", view.Texts())
	}
	if err := view.Click("更多字体设置"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	for _, title := range []string{"正文字体", "代码字体", "代码字号", "终端字体", "终端字号"} {
		if !view.HasText(title) {
			t.Errorf("expanded font group missing %s: %v", title, view.Texts())
		}
	}
	if err := view.Click("更多字体设置"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if view.HasText("正文字体") || view.HasText("终端字号") {
		t.Fatal("font group did not collapse")
	}
}

func TestSettingsFontFamilyNormalization(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"  Microsoft   YaHei , monospace ,, ", `"Microsoft YaHei", monospace`},
		{`"Segoe UI", 'Consolas', system-ui`, `"Segoe UI", "Consolas", system-ui`},
		{"<bad>\\font\x00, ui-monospace", `"badfont", ui-monospace`},
		{" , , ", ""},
	} {
		got := settingsNormalizeFontFamily(tc.input)
		if got != tc.want {
			t.Errorf("normalize %q = %q, want %q", tc.input, got, tc.want)
		}
		if again := settingsNormalizeFontFamily(got); again != got {
			t.Errorf("normalization was not idempotent: %q -> %q", got, again)
		}
	}
}
