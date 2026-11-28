package nativeplugin

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestTypertServiceDeclaredAndLookedUp(t *testing.T) {
	document := []byte(`{"version":0,"plugin":{"name":"typert-service-consumer","entry":"logic.js","root":"caption","inject":["typert"]},"components":{"body":{"render":"caption","hooks":[]}},"nodes":{"caption":{"kind":"text","expr":"result"}}}`)
	logic := []byte(`globalThis.__np={apply:function(ctx){globalThis.serviceResult='';try{var adapter={identity:function(value){return value},resolve:function(value){return value}};ctx.typert.contexts.registerClient('fixture',adapter);if(!ctx.hasService('typert'))throw Error('typert unavailable');if(ctx.get('typert')!==ctx.typert)throw Error('get returned another owner');if(ctx.inject('typert')!==ctx.typert)throw Error('inject returned another owner');if(ctx.serviceNames().indexOf('typert')<0)throw Error('typert absent from service names');if(ctx.get('typert').contexts.getClient('fixture')!==adapter)throw Error('registry identity changed');serviceResult='typert service ready'}catch(error){serviceResult=error.message}},result:function(){return serviceResult}}`)
	runtime, err := LoadDocument(document, logic, Options{StrictServices: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	if missing := runtime.MissingServices(); len(missing) != 0 {
		t.Errorf("declared typert missing: %v", missing)
	}
	view := ui.NewTester(runtime.View, 500, 100)
	ready := false
	for _, text := range view.Texts() {
		if text == "typert service ready" {
			ready = true
		}
	}
	if !ready {
		t.Fatalf("public service lookup: %v; problems: %v", view.Texts(), nonLogProblems(runtime))
	}
}
