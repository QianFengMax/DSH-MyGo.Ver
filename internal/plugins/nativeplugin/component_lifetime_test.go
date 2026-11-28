package nativeplugin

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNativeOldSetterCannotMutateRemountedOccurrence(t *testing.T) {
	const document = `{
		"version":0,"plugin":{"name":"stale-setter","entry":"logic.js","root":"root"},
		"components":{
			"outer":{"render":"root","hooks":[]},
			"child":{"render":"childBody","hooks":[
				{"kind":"state","slot":0,"init":0},
				{"kind":"local","slot":1,"init":11},
				{"kind":"local","slot":2,"init":22},
				{"kind":"effect","slot":3,"run":"h2"}
			]}
		},
		"nodes":{
			"root":{"kind":"fragment","children":["rows","fire","report"]},
			"rows":{"kind":"list","expr":"l0","children":["item"]},
			"item":{"kind":"component","ref":"child","keyExpr":"e3"},
			"childBody":{"kind":"fragment","children":["value","marker","remember"]},
			"value":{"kind":"text","expr":"e1"},
			"marker":{"kind":"element","tag":"div","children":["markerLabel"]},
			"markerLabel":{"kind":"text","value":"Visible marker"},
			"remember":{"kind":"element","tag":"button","events":{"onClick":"h0"},"children":["rememberLabel"]},
			"rememberLabel":{"kind":"text","value":"Remember setter"},
			"fire":{"kind":"element","tag":"button","events":{"onClick":"h1"},"children":["fireLabel"]},
			"fireLabel":{"kind":"text","value":"Apply remembered setter"},
			"report":{"kind":"text","expr":"e2"}
		}
	}`
	cases := []struct {
		name, remember, apply, want string
		duringRender                bool
		hiddenMarker                bool
	}{
		{"setState", "ctx.setState", "remembered(0,37)", "value:37;local:11;init:22", false, false},
		{"functional state", "ctx.setState", "remembered(0,function(value){functionalCalls++;return value+37;})", "value:37;local:11;init:22", false, false},
		{"setLocal", "ctx.setLocal", "remembered(1,37)", "value:0;local:37;init:22", true, false},
		{"local initializer", "ctx.local", "remembered(2,37)", "value:0;local:11;init:37", true, false},
		{"setStyle", "ctx.setStyle", "remembered('marker',{display:'none'})", "value:0;local:11;init:22", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logic := fmt.Sprintf(`
				var remembered, pending=false, functionalCalls=0, cleanupSeen='none';
				function applyRemembered(){%s;}
				globalThis.__np={
					l0:function(ctx){return ctx.props.show?[{id:'same-key'}]:[];},
					e3:function(ctx){return ctx.item.id;},
					e1:function(ctx){
						if(pending){applyRemembered();}
						return 'value:'+ctx.state(0)+';local:'+ctx.local(1)+';init:'+ctx.local(2);
					},
					e2:function(){return 'functional:'+functionalCalls+';cleanup:'+cleanupSeen;},
					h0:function(ctx){pending=false;remembered=%s;},
					h1:function(){if(%t){pending=true;}else{applyRemembered();}},
					h2:function(ctx){ctx.onCleanup(function(){
						var before=ctx.state(0);
						ctx.setState(0,before+1);
						cleanupSeen=before+'->'+ctx.state(0);
					});}
				};`, tc.apply, tc.remember, tc.duringRender)
			runtime, err := LoadDocument([]byte(document), []byte(logic), Options{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = runtime.Close() })
			shown := true
			view := ui.NewTester(func(c *ui.Context) {
				runtime.RenderComponent(c, "outer", map[string]any{"show": shown})
			}, 500, 300)
			click := func(label string) {
				t.Helper()
				if err := view.Click(label); err != nil {
					t.Fatal(err)
				}
				view.Frame()
				if problems := runtime.ProblemsText(); problems != "" {
					t.Fatal(problems)
				}
			}
			assertFresh := func(stage string) {
				t.Helper()
				if !view.HasText("value:0;local:11;init:22") || !view.HasText("Visible marker") || !view.HasText("functional:0;cleanup:0->1") {
					t.Fatalf("%s: old closure affected the remounted keyed occurrence: %q", stage, view.Texts())
				}
			}
			click("Remember setter")
			shown = false
			view.Frame()
			// State/style calls can arrive between renders. Local calls are replayed
			// inside the new row's render, before that render first reads its cells.
			if !tc.duringRender {
				click("Apply remembered setter")
				if !view.HasText("functional:0;cleanup:0->1") {
					t.Fatalf("retired updater ran or cleanup lost its old state: %q", view.Texts())
				}
			}
			shown = true
			view.Frame()
			assertFresh("remount")
			click("Apply remembered setter")
			assertFresh("late call")
			click("Remember setter")
			click("Apply remembered setter")
			if !view.HasText(tc.want) || view.HasText("Visible marker") == tc.hiddenMarker {
				t.Fatalf("new occurrence closure did not work: %q", view.Texts())
			}
			wantCalls := 0
			if tc.name == "functional state" {
				wantCalls = 1
			}
			if !view.HasText(fmt.Sprintf("functional:%d;cleanup:0->1", wantCalls)) {
				t.Fatalf("functional updater evaluated an unexpected number of times: %q", view.Texts())
			}
		})
	}
}
