package nativeplugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// loadCounter loads the hand-written fixture the runtime's tests share.
func loadCounter(t *testing.T) (*IR, []byte) {
	t.Helper()
	ir, source, _, err := readPlugin(filepath.Join("testdata", "counter"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return ir, source
}

func TestIRLoadsHandWrittenDocument(t *testing.T) {
	ir, source := loadCounter(t)
	if ir.Version != IRVersion {
		t.Fatalf("version = %d", ir.Version)
	}
	if ir.Plugin.Name != "@deepseek-ai/dsh-client-ui-counter" {
		t.Fatalf("plugin name = %q", ir.Plugin.Name)
	}
	if len(source) == 0 {
		t.Fatal("logic source is empty")
	}
	if got, err := ir.RootNode(); err != nil || got != "r0" {
		t.Fatalf("root = %q, %v", got, err)
	}
	if got := ir.RootComponent(); got != "comp0" {
		t.Fatalf("root component = %q", got)
	}
	kinds := make(map[NodeKind]bool)
	for _, node := range ir.Nodes {
		kinds[node.Kind] = true
	}
	for _, want := range []NodeKind{KindElement, KindText, KindComponent, KindSVGUse, KindConditional, KindList} {
		if !kinds[want] {
			t.Errorf("fixture does not cover node kind %q", want)
		}
	}
	tags := make(map[string]bool)
	for _, node := range ir.Nodes {
		if node.Kind == KindElement {
			tags[node.Tag] = true
		}
	}
	for _, want := range []string{"div", "button", "input"} {
		if !tags[want] {
			t.Errorf("fixture does not cover tag %q", want)
		}
	}
	events := make(map[string]bool)
	for _, node := range ir.Nodes {
		for name := range node.Events {
			events[name] = true
		}
	}
	for _, want := range []string{EventClick, EventChange, EventKeyDown, EventFocus, EventBlur, EventPointerEnter} {
		if !events[want] {
			t.Errorf("fixture does not cover event %q", want)
		}
	}
}

func TestIRVersionMismatchFails(t *testing.T) {
	document := []byte(`{"version":1,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"text","value":"x"}}}`)
	_, err := ParseIR(document)
	assertCode(t, err, CodeVersion)
	if !strings.Contains(err.Error(), "version") {
		t.Fatalf("error does not name the version path: %v", err)
	}
}

// TestIRDecodesGapShadowAndGradient covers the three style fields the compiler
// needs to emit CSS row/column gaps, box shadows and gradients: each decodes
// with the units and defaults the runtime maps onto ui.
func TestIRDecodesGapShadowAndGradient(t *testing.T) {
	document := []byte(`{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},
		"styles":{"s0":{
			"rowGap":12,"columnGap":7,
			"boxShadow":[{"x":0,"y":2,"blur":4,"spread":1,"color":"#00000080","inset":true}],
			"backgroundImage":{"kind":"linear","angle":90,"from":"#ff0000","to":"#0000ff",
				"stops":[{"pos":0,"color":"#ff0000"},{"pos":0.5,"color":"#00ff00"},{"pos":1,"color":"#0000ff"}]}
		}},
		"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`)
	ir, err := ParseIR(document)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	style := ir.Styles["s0"]
	if style.RowGap == nil || *style.RowGap != 12 {
		t.Fatalf("rowGap = %v", style.RowGap)
	}
	if style.ColumnGap == nil || *style.ColumnGap != 7 {
		t.Fatalf("columnGap = %v", style.ColumnGap)
	}
	shadow := style.BoxShadow
	if shadow == nil {
		t.Fatal("boxShadow did not decode")
	}
	if shadow.X != 0 || shadow.Y != 2 || shadow.Blur != 4 || shadow.Spread != 1 || shadow.Color != "#00000080" || !shadow.Inset {
		t.Fatalf("boxShadow = %+v", *shadow)
	}
	// A one-layer list is the same declaration as the object form: no second
	// half, no merge.
	if style.BoxShadowInset != nil || style.ShadowLayers != 1 || style.ShadowCount != 1 {
		t.Fatalf("single-layer boxShadow = %+v (inset %+v, %d -> %d)", *shadow, style.BoxShadowInset, style.ShadowLayers, style.ShadowCount)
	}
	image := style.BackgroundImage
	if image == nil {
		t.Fatal("backgroundImage did not decode")
	}
	if image.Kind != "linear" || image.Angle == nil || *image.Angle != 90 {
		t.Fatalf("backgroundImage = %+v", *image)
	}
	if image.From != "#ff0000" || image.To != "#0000ff" {
		t.Fatalf("backgroundImage colors = %q, %q", image.From, image.To)
	}
	if len(image.Stops) != 3 || image.Stops[1].Color != "#00ff00" || image.Stops[1].Pos != 0.5 {
		t.Fatalf("backgroundImage stops = %+v", image.Stops)
	}
}

// TestMultiLayerShadowIsMergedNotRefused checks that a shadow stack loads and
// is folded to the layer MyGo paints, and that the folded-away layer is counted
// for the compiler's coverage report.
func TestMultiLayerShadowIsMergedNotRefused(t *testing.T) {
	before := RejectedShadowLayers()
	document := []byte(`{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},
		"styles":{"s0":{"boxShadow":[
			{"x":0,"y":1,"blur":2,"spread":0,"color":"#000000"},
			{"x":4,"y":3,"blur":6,"spread":2,"color":"#ffffff"}]}},
		"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`)
	ir, err := ParseIR(document)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	style := ir.Styles["s0"]
	if style.BoxShadow == nil || style.BoxShadow.Inset {
		t.Fatalf("merged shadow = %+v", style.BoxShadow)
	}
	if style.ShadowLayers != 2 || style.ShadowCount != 1 {
		t.Fatalf("shadow layers = %d -> %d, want 2 -> 1", style.ShadowLayers, style.ShadowCount)
	}
	if got := RejectedShadowLayers(); got != before+1 {
		t.Fatalf("merged-away shadow layers = %d, want %d", got, before+1)
	}
	notes := ir.ShadowMergeNotes()
	if len(notes) != 1 || !strings.Contains(notes[0], "2 layers merged into 1 shadow") {
		t.Fatalf("shadow merge notes = %q", notes)
	}
}

func TestIRRejectsUnknownStructures(t *testing.T) {
	cases := []struct {
		name   string
		doc    string
		code   string
		needle string
	}{
		{
			// Portal is a supported kind now; an unknown kind still reports its
			// own code with the kind named.
			name:   "unknown kind",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"portal-unknown"}}}`,
			code:   CodeUnknownKind,
			needle: "portal-unknown",
		},
		{
			name:   "portal wrong target",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"portal","target":"main","children":["r1"]},"r1":{"kind":"text","value":"x"}}}`,
			code:   CodeInvalidProp,
			needle: "target must be body",
		},
		{
			name:   "unknown tag",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"element","tag":"marquee"}}}`,
			code:   CodeUnknownTag,
			needle: "marquee",
		},
		{
			name:   "unknown event",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"element","tag":"div","events":{"onWheel":"h1"}}}}`,
			code:   CodeUnknownEvent,
			needle: "onWheel",
		},
		{
			name:   "missing child",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"element","tag":"div","children":["r9"]}}}`,
			code:   CodeUnknownNode,
			needle: "r9",
		},
		{
			name:   "unknown component",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"component","ref":"comp9"}}}`,
			code:   CodeUnknownComponent,
			needle: "comp9",
		},
		{
			name:   "missing expression",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"conditional","expr":""}}}`,
			code:   CodeMissingField,
			needle: "expr",
		},
		{
			name:   "style not defined",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{"r0":{"kind":"text","value":"x","style":"s9"}}}`,
			code:   CodeUnknownStyle,
			needle: "s9",
		},
		{
			name:   "unknown style property",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"transform":"scale(2)"}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleProperty,
			needle: "transform",
		},
		{
			name:   "unsupported style value",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"justifyContent":"start"}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "justifyContent",
		},
		{
			name:   "empty shadow list",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"boxShadow":[]}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "empty layer list",
		},
		{
			name:   "unknown shadow key",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"boxShadow":{"x":0,"color":"#000000","tint":"#ffffff"}}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "tint",
		},
		{
			name:   "shadow without color",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"boxShadow":{"x":0,"y":1,"blur":2}}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "boxShadow.color",
		},
		{
			name:   "negative shadow blur",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"boxShadow":{"x":0,"y":1,"blur":-2,"color":"#000000"}}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "boxShadow.blur",
		},
		{
			name:   "unknown shadow key in a layer list",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"boxShadow":[{"color":"#000000"},{"color":"#ffffff","tint":"#000000"}]}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "boxShadow[1]",
		},
		{
			name:   "shadow without color in a layer list",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"boxShadow":[{"x":0,"color":"#000000"},{"x":2,"y":1}]}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "boxShadow[1].color",
		},
		{
			name:   "negative shadow blur in a layer list",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"boxShadow":[{"color":"#000000"},{"color":"#ffffff"},{"x":2,"y":1,"blur":-3,"color":"#000000"}]}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "boxShadow[2].blur",
		},
		{
			name:   "radial gradient",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"backgroundImage":{"kind":"radial","stops":[{"pos":0,"color":"#ff0000"},{"pos":1,"color":"#0000ff"}]}}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "radial",
		},
		{
			name:   "gradient stop outside the line",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"backgroundImage":{"kind":"linear","stops":[{"pos":0,"color":"#ff0000"},{"pos":2,"color":"#0000ff"}]}}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "outside 0..1",
		},
		{
			name:   "gradient stops out of order",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"backgroundImage":{"kind":"linear","stops":[{"pos":0.75,"color":"#ff0000"},{"pos":0.25,"color":"#0000ff"}]}}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "order",
		},
		{
			name:   "gradient without colors",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"backgroundImage":{"kind":"linear","angle":90}}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "from and to",
		},
		{
			name:   "gradient with one stop",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"backgroundImage":{"kind":"linear","stops":[{"pos":0,"color":"#ff0000"}]}}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "at least two",
		},
		{
			name:   "negative gap",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"styles":{"s0":{"rowGap":-2}},"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`,
			code:   CodeStyleValue,
			needle: "negative gap",
		},
		{
			name:   "unknown slot",
			doc:    `{"version":0,"plugin":{"name":"x","entry":"logic.js"},"nodes":{"r0":{"kind":"text","value":"x"}},"components":{"c0":{"render":"r0"}},"slots":[{"name":"menu.item","component":"c0"}]}`,
			code:   CodeLayout,
			needle: "menu.item",
		},
	}
	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			_, err := ParseIR([]byte(testcase.doc))
			assertCode(t, err, testcase.code)
			if !strings.Contains(err.Error(), testcase.needle) {
				t.Fatalf("error %v does not mention %q", err, testcase.needle)
			}
			if !strings.Contains(err.Error(), " at ") {
				t.Fatalf("error does not carry a document path: %v", err)
			}
		})
	}
}

func TestIRRejectsCyclicDocument(t *testing.T) {
	doc := `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":{
		"r0":{"kind":"element","tag":"div","children":["r1"]},
		"r1":{"kind":"component","ref":"comp0"}},
		"components":{"comp0":{"render":"r0"}}}`
	_, err := ParseIR([]byte(doc))
	assertCode(t, err, CodeCycle)
}

func TestIRLoadFailuresAreNotFatal(t *testing.T) {
	root := t.TempDir()
	plugins := filepath.Join(root, PluginsDirName)
	if err := os.MkdirAll(filepath.Join(plugins, "good"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(plugins, "broken"), 0o755); err != nil {
		t.Fatal(err)
	}
	document, err := os.ReadFile(filepath.Join("testdata", "counter", "plugin.ir.json"))
	if err != nil {
		t.Fatal(err)
	}
	logic, err := os.ReadFile(filepath.Join("testdata", "counter", "logic.js"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plugins, "good", IRFileName), document, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plugins, "good", LogicFileName), logic, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plugins, "broken", IRFileName), []byte(`{"version":9}`), 0o644); err != nil {
		t.Fatal(err)
	}
	runtimes, failures := LoadAll(root, Options{})
	defer func() {
		for _, runtime := range runtimes {
			_ = runtime.Close()
		}
	}()
	if len(runtimes) != 1 || runtimes[0].PluginName() != "@deepseek-ai/dsh-client-ui-counter" {
		t.Fatalf("loaded %d runtimes", len(runtimes))
	}
	if len(failures) != 1 || failures[0].Plugin != "broken" {
		t.Fatalf("failures = %+v", failures)
	}
	var pluginErr *Error
	if !asPluginError(failures[0].Err, &pluginErr) || pluginErr.Code != CodeVersion {
		t.Fatalf("broken plugin error = %v", failures[0].Err)
	}
}

// assertCode fails unless err is a *Error with the wanted code.
func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", code)
	}
	var pluginErr *Error
	if !asPluginError(err, &pluginErr) {
		t.Fatalf("error %v is not a plugin error", err)
	}
	if pluginErr.Code != code {
		t.Fatalf("code = %q, want %q (%v)", pluginErr.Code, code, err)
	}
}
