package nativeplugin

import (
	"encoding/json"
	"github.com/dop251/goja"
)

// nativeWireValue preserves the JSON wire contract. Official stores can freeze
// the ordinary JavaScript objects produced here, unlike Go map/slice proxies.
func nativeWireValue(vm *goja.Runtime, value any) (goja.Value, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var decoded any
	if err = json.Unmarshal(raw, &decoded); err != nil {
		return nil, err
	}
	return nativeWireObject(vm, decoded)
}
func nativeWireObject(vm *goja.Runtime, value any) (goja.Value, error) {
	switch data := value.(type) {
	case map[string]any:
		object := vm.NewObject()
		for key, item := range data {
			child, err := nativeWireObject(vm, item)
			if err != nil {
				return nil, err
			}
			if err = object.DefineDataProperty(key, child, goja.FLAG_TRUE, goja.FLAG_TRUE, goja.FLAG_TRUE); err != nil {
				return nil, err
			}
		}
		return object, nil
	case []any:
		items := make([]any, len(data))
		for index, item := range data {
			child, err := nativeWireObject(vm, item)
			if err != nil {
				return nil, err
			}
			items[index] = child
		}
		return vm.NewArray(items...), nil
	default:
		return vm.ToValue(value), nil
	}
}
