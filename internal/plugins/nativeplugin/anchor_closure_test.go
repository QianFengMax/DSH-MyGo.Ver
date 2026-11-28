package nativeplugin

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const nativeAnchorStyle = `"panel":{"position":{"kind":"fixed","inset":{"top":12,"bottom":{"kind":"max","terms":[12,{"kind":"calc","op":"add","terms":[{"kind":"anchor","side":"top"},8]}]},"left":12,"right":{"kind":"max","terms":[12,{"kind":"anchor","side":"right"}]}},"zIndex":1100},"width":160,"height":80,"background":"#ffff00","positionAnchor":"--warning","positionTryFallbacks":[{"name":"--below","inset":{"top":{"kind":"max","terms":[12,{"kind":"calc","op":"add","terms":[{"kind":"anchor","side":"bottom"},8]}]},"bottom":12},"alignSelf":"start"}]}`

func TestNativeAnchorPortalAttachesFlipsAndFits(t *testing.T) {
	for _, y := range []int{20, 270} {
		t.Run(fmt.Sprint(y), func(t *testing.T) {
			document := fmt.Sprintf(`{"version":0,"plugin":{"name":"native-anchor","entry":"logic.js","root":"root"},"styles":{"trigger":{"anchorName":"--warning","width":80,"height":24,"margin":{"left":310}},%s},"nodes":{"root":{"kind":"fragment","children":["space","trigger","portal"]},"space":{"kind":"element","tag":"div","style":"space"},"trigger":{"kind":"element","tag":"button","style":"trigger","ref":"trigger","children":["label"]},"label":{"kind":"text","value":"warning"},"portal":{"kind":"portal","target":"body","children":["panel"]},"panel":{"kind":"element","tag":"div","style":"panel","ref":"panel","children":["copy"]},"copy":{"kind":"text","value":"risk"}}}`, nativeAnchorStyle)
			document = insertNativeAnchorSpacer(t, document, y)
			runtime, view := newLayoutView(t, document, 400, 320)
			layoutNoProblems(t, runtime)
			if err := view.Click("warning"); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			trigger, _ := runtime.Ref("trigger").Rect()
			panel, _ := runtime.Ref("panel").Rect()
			if panel.X < 12 || panel.Y < 12 || panel.X+panel.Width > 388.1 || panel.Y+panel.Height > 308.1 {
				t.Fatalf("panel does not fit window: %+v", panel)
			}
			if y == 270 && panel.Y+panel.Height > trigger.Y-7.9 {
				t.Fatalf("above gap lost trigger=%+v panel=%+v", trigger, panel)
			}
			if y == 20 && panel.Y < trigger.Y+trigger.Height+7.9 {
				t.Fatalf("below flip lost trigger=%+v panel=%+v", trigger, panel)
			}
			t.Logf("400x320 trigger=%+v panel=%+v", trigger, panel)
		})
	}
}

func insertNativeAnchorSpacer(t *testing.T, document string, y int) string {
	t.Helper()
	return strings.Replace(document, `"styles":{`, fmt.Sprintf(`"styles":{"space":{"height":%d},`, y), 1)
}

func TestNativeAnchorNamesStayWithComponentOccurrence(t *testing.T) {
	document := `{"version":0,"plugin":{"name":"scoped-native-anchor","entry":"logic.js","root":"root"},"styles":{"trigger":{"anchorName":"--same","width":80,"height":24},"panel":{"position":{"kind":"fixed","inset":{"bottom":{"kind":"calc","op":"add","terms":[{"kind":"anchor","side":"top"},8]},"right":{"kind":"anchor","side":"right"},"left":12,"top":12}},"positionAnchor":"--same","width":100,"height":40}},"components":{"owner":{"render":"content","hooks":[]}},"nodes":{"root":{"kind":"element","tag":"div","children":["one","spacer","two"]},"one":{"kind":"component","ref":"owner","props":{"label":"first"}},"two":{"kind":"component","ref":"owner","props":{"label":"second"}},"spacer":{"kind":"element","tag":"div","style":"space"},"content":{"kind":"fragment","children":["trigger","portal"]},"trigger":{"kind":"element","tag":"button","style":"trigger","children":["label"]},"label":{"kind":"text","expr":"label"},"portal":{"kind":"portal","target":"body","children":["panel"]},"panel":{"kind":"element","tag":"div","style":"panel","children":["copy"]},"copy":{"kind":"text","expr":"copy"}}}`
	document = insertNativeAnchorSpacer(t, document, 100)
	runtime, err := LoadDocument([]byte(document), []byte(`globalThis.__np={label:function(ctx){return ctx.props.label},copy:function(ctx){return ctx.props.label+" risk"}}`), Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { runtime.Close() })
	view := ui.NewTester(runtime.View, 400, 320)
	layoutNoProblems(t, runtime)
	first, second := layoutRect(t, view, "first"), layoutRect(t, view, "second")
	firstRisk, secondRisk := layoutRect(t, view, "first risk"), layoutRect(t, view, "second risk")
	if second.Y-first.Y < 90 || secondRisk.Y-firstRisk.Y < 30 {
		t.Fatalf("component anchors merged: first=%+v second=%+v firstRisk=%+v secondRisk=%+v", first, second, firstRisk, secondRisk)
	}
}

func TestNativeAnchorStrictSchema(t *testing.T) {
	for _, style := range []string{`{"anchorName":"warning"}`, `{"width":{"kind":"anchor","side":"top"}}`, `{"positionTryFallbacks":[{"name":"--fallback","unknown":1}]}`, `{"positionTryFallbacks":[{"name":"--fallback"}]}`, `{"position":{"kind":"fixed","inset":{"bottom":{"kind":"anchor","side":"middle"}}}}`} {
		var parsed Style
		if err := json.Unmarshal([]byte(style), &parsed); err == nil {
			t.Fatalf("invalid anchor style accepted: %s", style)
		}
	}
}
