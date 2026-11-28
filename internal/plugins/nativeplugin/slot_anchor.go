package nativeplugin

import (
	"github.com/egoist/mygo/ui"
)

// slot_anchor.go owns the layout role of one slot render site's wrapper, the
// native counterpart of the official anchor choice
// (packages/client/ui-renderer/src/client/scoped-slots.tsx:1313-1366):
//
//	inline: false   <div data-slot="key" style="display:contents">…</div>
//	inline: true    <span data-slot="key" style="display:contents">…</span>
//
// Both official anchors are layout-neutral (`display: contents`); the element
// name only decides which HTML content model may host them. A native tree has no
// content model, so the honest translation of "layout-neutral anchor" is the
// one this runtime already has for `display: contents` (materialize.go:118-130):
// no wrapper at all, the content takes the render site's place in the parent's
// layout. The block seat keeps the wrapper box it always had.
//
// The empty and error faces follow the same rule: a block seat keeps its styled
// placeholder box (so the surrounding layout keeps its shape), while an inline
// seat draws nothing, exactly as the official `<span data-slot-error>` with
// `display: contents` takes no room.
//
// A hoc layer is the one place the flag cannot change the tree: a layer wraps the
// content it is decorated onto, so the native tree needs a container for it. The
// official layer's span anchor is layout-neutral for the same reason its div
// anchor is, so nothing visible is lost.

// slotAnchorInline reports whether a slot render site draws an inline anchor:
// the official declaration's `inline: true`, or the document's own declaration
// of an extension seat.
func (f *renderFrame) slotAnchorInline(name string) bool {
	return f.rt.slotInlineOf(name)
}

// slotAnchorPlaceholder draws the empty/error face of one slot render site. An
// inline seat draws nothing (its anchor takes no room); a block seat keeps the
// styled placeholder box, which the node's own style still shapes.
func (f *renderFrame) slotAnchorPlaceholder(id string, node *Node, key string, inline bool) {
	if inline {
		return
	}
	f.slotPlaceholder(id, node, key)
}

// slotAnchorBody renders one slot body inside the anchor the seat declares. An
// inline seat renders the body directly in the parent's frame; a block seat
// wraps it in a box of its own, which is what gives several renderings of one
// name distinct parents (and therefore distinct element keys).
func (f *renderFrame) slotAnchorBody(inline bool, contentKey string, render func()) {
	if inline {
		render()
		return
	}
	ui.Box(f.c).Key(contentKey).Children(render)
}
