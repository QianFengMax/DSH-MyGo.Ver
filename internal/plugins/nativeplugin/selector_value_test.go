package nativeplugin

import (
	"reflect"
	"testing"
	"time"
)

func TestSelectorOwnerPropsAndFalsyMatchesAcrossEngines(t *testing.T) {
	for _, host := range []LogicHost{NewGojaHost(GojaOptions{}), NewNodeHost(NodeOptions{Timeout: 10 * time.Second})} {
		t.Run(host.Name(), func(t *testing.T) {
			defer host.Close()
			if err := host.Start([]byte(`globalThis.__np={s0:function(owner){if(!Object.prototype.hasOwnProperty.call(owner,'value'))throw Error('selector requires owner props');return owner.value;}};`), newFakeAPI()); err != nil {
				t.Fatal(err)
			}
			for _, value := range []any{false, float64(0), "", nil} {
				raw, err := host.Call("s0", Call{Selector: true, Props: map[string]any{"value": value}})
				if err != nil {
					t.Fatal(err)
				}
				matched, ok := selectorValue(host, raw)
				if ok != (value != nil) || !reflect.DeepEqual(matched, value) {
					t.Fatalf("owner value %v: matched=%#v elected=%v", value, matched, ok)
				}
			}
		})
	}
}
