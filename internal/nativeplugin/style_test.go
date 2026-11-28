package nativeplugin

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func decodeStyle(t *testing.T, document string) *Style {
	t.Helper()
	style := new(Style)
	if err := json.Unmarshal([]byte(document), style); err != nil {
		t.Fatalf("decode style: %v", err)
	}
	return style
}

func TestStyleStrictProperties(t *testing.T) {
	_, err := ParseIR([]byte(`{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},
		"styles":{"s0":{"filter":"blur(2px)"}},
		"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`))
	assertCode(t, err, CodeStyleProperty)
	if !strings.Contains(err.Error(), "styles.s0") {
		t.Fatalf("error does not name the style: %v", err)
	}
}

func TestStyleRejectsUnsupportedValues(t *testing.T) {
	cases := []struct {
		doc    string
		needle string
	}{
		{`{"flexDirection":"diagonal"}`, "flexDirection"},
		{`{"background":"rgb(1,2,3)"}`, "background"},
		{`{"cursor":"wait"}`, "cursor"},
		{`{"whiteSpace":"break-spaces"}`, "whiteSpace"},
		{`{"states":{"visited":{}}}`, "visited"},
		{`{"width":"wide"}`, "invalid length"},
	}
	for _, testcase := range cases {
		style := new(Style)
		err := json.Unmarshal([]byte(testcase.doc), style)
		if err == nil {
			t.Errorf("%s: expected an error", testcase.doc)
			continue
		}
		if !strings.Contains(err.Error(), testcase.needle) {
			t.Errorf("%s: error %v does not mention %q", testcase.doc, err, testcase.needle)
		}
	}
}

func TestStyleStatesResolveInCSSOrder(t *testing.T) {
	style := decodeStyle(t, `{
		"background":"#111111",
		"opacity":1,
		"states":{
			"hover":{"background":"#222222"},
			"focus":{"border":{"width":2,"color":"#00ff00"}},
			"active":{"background":"#333333"},
			"disabled":{"opacity":0.4}
		}
	}`)
	base := style.Resolved(visualState{})
	if base.Background == nil || *base.Background != "#111111" {
		t.Fatalf("base background = %v", base.Background)
	}
	hover := style.Resolved(visualState{hover: true})
	if *hover.Background != "#222222" {
		t.Fatalf("hover background = %q", *hover.Background)
	}
	both := style.Resolved(visualState{hover: true, active: true, focus: true, disabled: true})
	if *both.Background != "#222222" {
		t.Fatalf("hover should win over active, got %q", *both.Background)
	}
	if both.Border == nil || both.Border.Width != 2 {
		t.Fatalf("focus border missing: %+v", both.Border)
	}
	if both.Opacity == nil || *both.Opacity != 0.4 {
		t.Fatalf("disabled opacity missing: %v", both.Opacity)
	}
	if style.States == nil {
		t.Fatal("Resolved mutated the source style")
	}
}

// TestStyleGapShadowAndGradientCascade checks that the three fields the
// compiler emits for CSS gap, box-shadow and gradient take part in the cascade:
// a state variant overrides them, and resolving a state does not change the
// base style.
func TestStyleGapShadowAndGradientCascade(t *testing.T) {
	style := decodeStyle(t, `{
		"rowGap":4,"columnGap":6,
		"boxShadow":{"x":1,"y":2,"blur":3,"spread":4,"color":"#111111"},
		"backgroundImage":{"kind":"linear","angle":90,"from":"#ff0000","to":"#0000ff"},
		"states":{
			"hover":{
				"rowGap":12,"columnGap":14,
				"boxShadow":{"x":0,"y":0,"blur":0,"spread":8,"color":"#222222","inset":true},
				"backgroundImage":{"kind":"linear","angle":180,"stops":[
					{"pos":0,"color":"#ff0000"},{"pos":0.5,"color":"#00ff00"},{"pos":1,"color":"#0000ff"}
				]}
			}
		}
	}`)
	base := style.Resolved(visualState{})
	if base.RowGap == nil || *base.RowGap != 4 || base.ColumnGap == nil || *base.ColumnGap != 6 {
		t.Fatalf("base gaps = %v, %v", base.RowGap, base.ColumnGap)
	}
	if base.BoxShadow == nil || base.BoxShadow.Inset || base.BoxShadow.Spread != 4 {
		t.Fatalf("base shadow = %+v", base.BoxShadow)
	}
	if base.BackgroundImage == nil || base.BackgroundImage.Angle == nil || *base.BackgroundImage.Angle != 90 {
		t.Fatalf("base gradient = %+v", base.BackgroundImage)
	}
	hover := style.Resolved(visualState{hover: true})
	if hover.RowGap == nil || *hover.RowGap != 12 || hover.ColumnGap == nil || *hover.ColumnGap != 14 {
		t.Fatalf("hover gaps = %v, %v", hover.RowGap, hover.ColumnGap)
	}
	if hover.BoxShadow == nil || !hover.BoxShadow.Inset || hover.BoxShadow.Color != "#222222" {
		t.Fatalf("hover shadow = %+v", hover.BoxShadow)
	}
	if hover.BackgroundImage == nil || len(hover.BackgroundImage.Stops) != 3 {
		t.Fatalf("hover gradient = %+v", hover.BackgroundImage)
	}
	if style.States == nil || style.RowGap == nil || *style.RowGap != 4 {
		t.Fatal("Resolved mutated the source style")
	}
}

func TestStyleDimAndColors(t *testing.T) {
	style := decodeStyle(t, `{"width":"50%","height":24,"minWidth":"fill","maxHeight":"auto"}`)
	if style.Width.Unit != DimPercent || style.Width.Value != 50 {
		t.Fatalf("width = %+v", style.Width)
	}
	if style.Height.Unit != DimPx || style.Height.Value != 24 {
		t.Fatalf("height = %+v", style.Height)
	}
	if style.MinWidth.Unit != DimPercent || style.MinWidth.Value != 100 {
		t.Fatalf("minWidth = %+v", style.MinWidth)
	}
	if style.MaxHeight.Unit != DimAuto {
		t.Fatalf("maxHeight = %+v", style.MaxHeight)
	}
	for _, color := range []string{"#fff", "#ffffff", "#ffffff1f", "#ffff"} {
		if _, err := parseColor(color); err != nil {
			t.Errorf("%s: %v", color, err)
		}
	}
	for _, color := range []string{"#ff", "#gggggg", "white", "#1234567"} {
		if _, err := parseColor(color); err == nil {
			t.Errorf("%s: expected an error", color)
		}
	}
}

// TestStyleMapsOntoUIProperties renders a styled control and asserts the native
// properties took effect, not just that the mapper returned nil.
func TestStyleMapsOntoUIProperties(t *testing.T) {
	style := decodeStyle(t, `{
		"width":200,"height":64,
		"padding":{"top":8,"right":8,"bottom":8,"left":8},
		"gap":4,"radius":8,"background":"#101010",
		"fontSize":14,"lineHeight":20,"color":"#eeeeee"
	}`)
	view := ui.NewTester(func(c *ui.Context) {
		styled, err := applyStyle(c, ui.Text(c, "styled").Key("styled"), style)
		if err != nil {
			t.Fatalf("applyStyle: %v", err)
		}
		_ = styled
	}, 400, 200)
	rect, ok := view.Find("styled")
	if !ok {
		t.Fatal("styled text not found")
	}
	if rect.W != 200 || rect.H != 64 {
		t.Fatalf("bounds = %+v, want 200x64", rect)
	}
}

func TestLayoutContainerMapping(t *testing.T) {
	cases := []struct {
		style string
		want  containerKind
	}{
		{`{"display":"flex","flexDirection":"row"}`, containerRow},
		{`{"display":"flex"}`, containerRow},
		{`{"display":"flex","flexDirection":"column"}`, containerColumn},
		{`{"display":"block"}`, containerColumn},
		{`{"display":"none"}`, containerColumn},
		{`{"display":"flex","flexDirection":"row","overflow":"auto"}`, containerScrollHorizontal},
		{`{"overflow":"scroll"}`, containerScrollVertical},
	}
	for _, testcase := range cases {
		style := decodeStyle(t, testcase.style)
		got, err := containerOf(style)
		if err != nil {
			t.Errorf("%s: %v", testcase.style, err)
			continue
		}
		if got != testcase.want {
			t.Errorf("%s: container = %v, want %v", testcase.style, got, testcase.want)
		}
	}
	if !hidden(decodeStyle(t, `{"display":"none"}`)) {
		t.Error("display none should hide the node")
	}
	if hidden(decodeStyle(t, `{"display":"flex"}`)) {
		t.Error("display flex must not hide the node")
	}
}

func TestDynamicStyleIsValidatedAndMerged(t *testing.T) {
	ir, source := loadCounter(t)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	if err := runtime.SetStyle("r0", map[string]any{"background": "#010203"}); err != nil {
		t.Fatalf("setStyle: %v", err)
	}
	if err := runtime.SetStyle("r0", map[string]any{"rowGap": 9}); err != nil {
		t.Fatalf("setStyle rowGap: %v", err)
	}
	if err := runtime.SetStyle("r0", map[string]any{"transform": "scale(2)"}); err == nil {
		t.Fatal("unsupported dynamic style was accepted")
	}
	if err := runtime.SetStyle("r0", map[string]any{"backgroundImage": map[string]any{"kind": "radial"}}); err == nil {
		t.Fatal("unsupported dynamic gradient was accepted")
	}
	style, err := runtime.styleFor("r0", visualState{})
	if err != nil {
		t.Fatal(err)
	}
	if style.Background == nil || *style.Background != "#010203" {
		t.Fatalf("dynamic background = %v", style.Background)
	}
	if style.RowGap == nil || *style.RowGap != 9 {
		t.Fatalf("dynamic rowGap lost: %v", style.RowGap)
	}
	if style.Padding == nil || style.Padding.Top != 16 {
		t.Fatalf("static padding lost: %+v", style.Padding)
	}
	if problems := runtime.Problems(); len(problems) == 0 || problems[0].Code != CodeStyleProperty {
		t.Fatalf("unsupported style was not reported: %+v", problems)
	}
}
