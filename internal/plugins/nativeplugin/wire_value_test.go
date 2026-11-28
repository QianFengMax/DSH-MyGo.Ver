package nativeplugin

import (
	"github.com/dop251/goja"
	"testing"
)

func TestHostRPCResultIsOrdinaryFreezableJSData(t *testing.T) {
	vm := goja.New()
	p, resolve, reject := vm.NewPromise()
	if err := vm.Set("wire", p); err != nil {
		t.Fatal(err)
	}
	_, err := vm.RunString("var wireProof='';wire.then(value=>{function freeze(x){if(x&&typeof x==='object'){Object.freeze(x);for(const key of Object.keys(x))freeze(x[key])}}freeze(value);if(Object.getPrototypeOf(value)!==Object.prototype||!Object.prototype.hasOwnProperty.call(value,'__proto__')||value.polluted!==undefined||value.groups[0].models[0]!=='local-model')throw Error('RPC object/prototype/array shape changed');wireProof='ok'}).catch(error=>{wireProof=String(error)})")
	if err != nil {
		t.Fatal(err)
	}
	host := &gojaHost{vm: vm}
	host.settleHostCall(hostCallResult{resolve: resolve, reject: reject, value: map[string]any{"groups": []any{map[string]any{"models": []string{"local-model"}}}, "__proto__": map[string]any{"polluted": true}}})
	if _, err := vm.RunString(""); err != nil {
		t.Fatal(err)
	}
	if value := vm.Get("wireProof"); value == nil || value.String() != "ok" {
		t.Fatalf("RPC payload cannot be consumed as ordinary frozen JavaScript data: %v", value)
	}
}
func TestSessionBindingTypedSnapshotSupportsOfficialFreeze(t *testing.T) {
	vm := goja.New()
	sessions := &sessionsVM{vm: vm}
	source := sessions.observable(nil, func() any {
		return map[string]map[string]string{"default": {"provider": "local-provider", "model": "local-model"}}
	}, func(func(any)) func() { return func() {} })
	if err := vm.Set("selection", source); err != nil {
		t.Fatal(err)
	}
	value, err := vm.RunString("const snapshot=selection.getSnapshot();Object.freeze(snapshot);Object.freeze(snapshot.default);snapshot.default.model==='local-model'&&Object.getPrototypeOf(snapshot)===Object.prototype")
	if err != nil || !value.ToBoolean() {
		t.Fatalf("official model selection snapshot freeze: value=%v error=%v", value, err)
	}
}
