package nativeplugin

import "testing"

const shortcutFaceDocument = `{
	"version": 0,
	"plugin": {"name": "@mygo-fixture/shortcut-face", "entry": "logic.js", "root": "r0"},
	"nodes": {"r0": {"kind": "text", "value": "shortcut-face"}}
}`

func TestShortcutsFaceRegistersAHostCommand(t *testing.T) {
	logic := `(function () {
		globalThis.__np = {
			apply: function (ctx) {
				ctx.shortcuts.register({
					id: 'fixture.run',
					label: function () { return 'Run fixture'; },
					defaults: {'desktop:windows': {code: 'KeyY', modifiers: ['primary']}},
					resolve: function (context) {
						return {status: 'handled', run: function () { globalThis.__shortcutRan = true; }};
					}
				});
			}
		};
	})();`
	var captured ShortcutRegistration
	runtime, err := LoadDocument([]byte(shortcutFaceDocument), []byte(logic), Options{
		Host: HostServices{RegisterShortcut: func(registration ShortcutRegistration) func() {
			captured = registration
			return func() {}
		}},
	})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	if captured.ID != "fixture.run" || captured.Label != "Run fixture" {
		t.Fatalf("registration = %+v", captured)
	}
	if captured.Code != "KeyY" || len(captured.Modifiers) != 1 || captured.Modifiers[0] != "primary" {
		t.Fatalf("binding = %s %v", captured.Code, captured.Modifiers)
	}
	if captured.Run == nil || !captured.Run() {
		t.Fatal("host run did not report the handled shortcut")
	}
	if value := runtime.View; value == nil {
		t.Fatal("runtime has no view")
	}
}

func TestShortcutsFaceKeepsCommandsWithoutCurrentProfileDefault(t *testing.T) {
	logic := `globalThis.__np={apply:function(ctx){ctx.shortcuts.register({id:'fixture.unbound',label:function(){return 'Unbound'},defaults:{},resolve:function(){return null}})}}`
	var captured ShortcutRegistration
	disposed := 0
	runtime, err := LoadDocument([]byte(shortcutFaceDocument), []byte(logic), Options{Host: HostServices{RegisterShortcut: func(registration ShortcutRegistration) func() { captured = registration; return func() { disposed++ } }}})
	if err != nil {
		t.Fatal(err)
	}
	if captured.ID != "fixture.unbound" || captured.Code != "" {
		t.Fatalf("unbound command=%+v", captured)
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
	if disposed != 1 {
		t.Fatalf("command disposal=%d", disposed)
	}
}

func TestShortcutsFaceRetainsSimultaneousPhysicalDefault(t *testing.T) {
	logic := `globalThis.__np={apply:function(ctx){ctx.shortcuts.register({id:'fixture.pair',label:function(){return 'Pair'},defaults:{'desktop:windows':{code:'KeyY',secondCode:'KeyU',modifiers:['primary']},'desktop:macos':{code:'KeyY',secondCode:'KeyU',modifiers:['primary']},'desktop:linux':{code:'KeyY',secondCode:'KeyU',modifiers:['primary']}},resolve:function(){return null}})}}`
	var captured ShortcutRegistration
	runtime, err := LoadDocument([]byte(shortcutFaceDocument), []byte(logic), Options{Host: HostServices{RegisterShortcut: func(registration ShortcutRegistration) func() { captured = registration; return func() {} }}})
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	if captured.Code != "KeyY" || captured.SecondCode != "KeyU" {
		t.Fatalf("physical pair=%+v", captured)
	}
}
