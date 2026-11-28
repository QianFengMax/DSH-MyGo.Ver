package nativeplugin

import (
	"encoding/json"
	"strings"

	"github.com/dop251/goja"
)

// installPluginStyles keeps the stylesheet resources emitted by installed client
// bundles on their owning VM. They are metadata: native controls still use the
// compiled styles and retain their explicit refusal of DOM node operations.
func (dom *nativeDocument) installPluginStyles() {
	vm := dom.vm
	head := vm.NewObject()
	_ = head.SetPrototype(dom.nodePrototype)
	_ = head.Set("ownerDocument", dom.document)
	_ = dom.document.Set("head", head)
	created := make(map[*goja.Object]bool)
	var attached []*goja.Object
	_ = dom.document.Set("createElement", func(tag string) goja.Value {
		if tag != "style" {
			panic(vm.NewTypeError("native document createElement only supports stylesheet resources, not %q", tag))
		}
		style := vm.NewObject()
		_ = style.SetPrototype(dom.nodePrototype)
		_ = style.Set("ownerDocument", dom.document)
		_ = style.Set("tagName", "STYLE")
		_ = style.Set("dataset", vm.NewObject())
		_ = style.Set("textContent", "")
		created[style] = true
		return style
	})
	_ = head.Set("appendChild", func(value goja.Value) goja.Value {
		style, ok := value.(*goja.Object)
		if !ok || !created[style] {
			panic(vm.NewTypeError("native document head only accepts its own stylesheet resources"))
		}
		for _, existing := range attached {
			if existing == style {
				return style
			}
		}
		attached = append(attached, style)
		return style
	})
	_ = head.Set("removeChild", func(value goja.Value) goja.Value {
		for index, style := range attached {
			if style.StrictEquals(value) {
				attached = append(attached[:index], attached[index+1:]...)
				return style
			}
		}
		panic(vm.NewTypeError("stylesheet resource is not attached to this native document head"))
	})
	_ = dom.document.Set("querySelector", func(selector string) goja.Value {
		const prefix = "style[data-plugin-css="
		var id *string
		if !strings.HasPrefix(selector, prefix) || !strings.HasSuffix(selector, "]") ||
			json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(selector, prefix), "]")), &id) != nil || id == nil {
			panic(vm.NewTypeError("unsupported native document selector %q; only style[data-plugin-css=\"...\"] stylesheet resources are queryable", selector))
		}
		for _, style := range attached {
			dataset := style.Get("dataset")
			if dataset == nil || goja.IsNull(dataset) || goja.IsUndefined(dataset) {
				continue
			}
			value := dataset.ToObject(vm).Get("pluginCss")
			if value != nil && !goja.IsUndefined(value) && value.String() == *id {
				return style
			}
		}
		return goja.Null()
	})
}
