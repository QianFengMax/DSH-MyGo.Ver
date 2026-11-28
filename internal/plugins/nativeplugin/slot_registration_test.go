package nativeplugin

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSlotCollectedRegistrationDisposesOwnPublishedEntry(t *testing.T) {
	document := []byte(`{"version":0,"plugin":{"name":"collected-disposal","entry":"logic.js","root":"seat"},"components":{"body":{"render":"caption","hooks":[]}},"nodes":{"seat":{"kind":"slot","name":"shell.overlay"},"caption":{"kind":"text","expr":"label"}}}`)
	logic := []byte(`var dropFirst;globalThis.__np={label:function(ctx){return ctx.props.label},apply:function(ctx){dropFirst=ctx.slots.register({name:'shell.overlay',id:'first',inject:function(){return{label:'first'}}},'body');ctx.slots.register({name:'shell.overlay',id:'second',inject:function(){return{label:'second'}}},'body')}}`)
	instance, err := LoadDocument(document, logic, Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Close() })
	unpublish := instance.RegisterSlots()
	t.Cleanup(unpublish)
	view := ui.NewTester(instance.View, 400, 140)
	if !view.HasText("first") || !view.HasText("second") {
		t.Fatalf("before disposal: %v", view.Texts())
	}
	uiSessionJS(t, instance.logic.(*gojaHost), "dropFirst();dropFirst()")
	view.Frame()
	if view.HasText("first") || !view.HasText("second") {
		t.Fatalf("disposed entry or sibling: %v", view.Texts())
	}
	entries := registeredSlotContents("shell.overlay")
	if len(entries) != 1 || entries[0].ID != "second" {
		t.Fatalf("published registration orphaned or sibling removed: %+v", entries)
	}
	if problems := instance.Problems(); len(problems) != 0 {
		t.Fatalf("disposal diagnostics: %+v", problems)
	}
}
