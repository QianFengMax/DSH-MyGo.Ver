package nativeplugin

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
)

// requireShadow fails unless shadow carries exactly the fields named.
func requireShadow(t *testing.T, shadow *BoxShadow, x, y, blur, spread float32, color string, inset bool) {
	t.Helper()
	if shadow == nil {
		t.Fatal("shadow is nil")
	}
	if shadow.X != x || shadow.Y != y || shadow.Blur != blur || shadow.Spread != spread || shadow.Color != color || shadow.Inset != inset {
		t.Fatalf("shadow = %+v, want x=%v y=%v blur=%v spread=%v color=%s inset=%v", *shadow, x, y, blur, spread, color, inset)
	}
}

// TestBoxShadowTwoOuterLayersMerge checks the merge rules on the common case:
// blur and spread take the maximum, x and y the alpha-weighted mean, and the
// color the layer with the highest alpha.
func TestBoxShadowTwoOuterLayersMerge(t *testing.T) {
	before := RejectedShadowLayers()
	style := decodeStyle(t, `{"boxShadow":[
		{"x":0,"y":0,"blur":1,"spread":0,"color":"#ff000055"},
		{"x":12,"y":6,"blur":5,"spread":2,"color":"#00ff00aa"}]}`)

	// Alpha 0x55 is one third and 0xaa two thirds of the weight, so the offset
	// lands at two thirds of the second layer's: x=8, y=4. The second layer has
	// the higher alpha, so it keeps its color.
	requireShadow(t, style.BoxShadow, 8, 4, 5, 2, "#00ff00aa", false)
	if style.BoxShadowInset != nil {
		t.Fatalf("an all-outer list grew an inset shadow: %+v", style.BoxShadowInset)
	}
	if style.ShadowLayers != 2 || style.ShadowCount != 1 {
		t.Fatalf("shadow layers = %d -> %d, want 2 -> 1", style.ShadowLayers, style.ShadowCount)
	}
	if got := RejectedShadowLayers(); got != before+1 {
		t.Fatalf("merged-away layers = %d, want %d", got, before+1)
	}
	notes := (&IR{Styles: map[string]*Style{"s0": style}}).ShadowMergeNotes()
	if len(notes) != 1 || notes[0] != "styles.s0.boxShadow: 2 layers merged into 1 shadow" {
		t.Fatalf("merge notes = %q", notes)
	}
}

// TestBoxShadowThreeOuterLayersMerge checks that a three-layer stack folds the
// same way, including a negative spread that must not be replaced by zero and
// a transparent layer that carries no weight.
func TestBoxShadowThreeOuterLayersMerge(t *testing.T) {
	before := RejectedShadowLayers()
	style := decodeStyle(t, `{"boxShadow":[
		{"x":4,"y":6,"blur":2,"spread":-2,"color":"#ff0000ff"},
		{"x":8,"y":2,"blur":10,"spread":-1,"color":"#00ff00ff"},
		{"x":100,"y":100,"blur":1,"spread":-7,"color":"#0000ff00"}]}`)

	// The first two layers have the same alpha, so their offset is the plain
	// mean; the transparent third layer is ignored by the weighting. The color
	// tie goes to the first layer, the one CSS paints on top.
	requireShadow(t, style.BoxShadow, 6, 4, 10, -1, "#ff0000ff", false)
	if style.ShadowLayers != 3 || style.ShadowCount != 1 {
		t.Fatalf("shadow layers = %d -> %d, want 3 -> 1", style.ShadowLayers, style.ShadowCount)
	}
	if got := RejectedShadowLayers(); got != before+2 {
		t.Fatalf("merged-away layers = %d, want %d", got, before+2)
	}
	notes := (&IR{Styles: map[string]*Style{"s7": style}}).ShadowMergeNotes()
	if len(notes) != 1 || notes[0] != "styles.s7.boxShadow: 3 layers merged into 1 shadow" {
		t.Fatalf("merge notes = %q", notes)
	}
}

// TestBoxShadowMixedLayersMerge checks that outer and inset layers become two
// shadows, each merged by the same rules, so nothing is lost.
func TestBoxShadowMixedLayersMerge(t *testing.T) {
	before := RejectedShadowLayers()
	style := decodeStyle(t, `{"boxShadow":[
		{"x":2,"y":4,"blur":6,"spread":1,"color":"#ff000080"},
		{"x":6,"y":8,"blur":2,"spread":3,"color":"#00ff0080"},
		{"x":0,"y":1,"blur":2,"spread":2,"color":"#0000ffff","inset":true}]}`)

	requireShadow(t, style.BoxShadow, 4, 6, 6, 3, "#ff000080", false)
	requireShadow(t, style.BoxShadowInset, 0, 1, 2, 2, "#0000ffff", true)
	if style.ShadowLayers != 3 || style.ShadowCount != 2 {
		t.Fatalf("shadow layers = %d -> %d, want 3 -> 2", style.ShadowLayers, style.ShadowCount)
	}
	if got := RejectedShadowLayers(); got != before+1 {
		t.Fatalf("merged-away layers = %d, want %d", got, before+1)
	}
	notes := (&IR{Styles: map[string]*Style{"s3": style}}).ShadowMergeNotes()
	if len(notes) != 1 || notes[0] != "styles.s3.boxShadow: 3 layers merged into 2 shadows" {
		t.Fatalf("merge notes = %q", notes)
	}
}

// TestBoxShadowAllInsetLayersMerge checks that an all-inset list keeps one
// inset shadow and no outer one.
func TestBoxShadowAllInsetLayersMerge(t *testing.T) {
	before := RejectedShadowLayers()
	style := decodeStyle(t, `{"boxShadow":[
		{"x":2,"y":2,"blur":3,"spread":1,"color":"#11223380","inset":true},
		{"x":6,"y":6,"blur":8,"spread":4,"color":"#44556680","inset":true}]}`)

	requireShadow(t, style.BoxShadow, 4, 4, 8, 4, "#11223380", true)
	if style.BoxShadowInset != nil {
		t.Fatalf("an all-inset list grew an outer shadow: %+v", style.BoxShadowInset)
	}
	if style.ShadowLayers != 2 || style.ShadowCount != 1 {
		t.Fatalf("shadow layers = %d -> %d, want 2 -> 1", style.ShadowLayers, style.ShadowCount)
	}
	if got := RejectedShadowLayers(); got != before+1 {
		t.Fatalf("merged-away layers = %d, want %d", got, before+1)
	}
}

// TestBoxShadowOuterPlusInsetKeepsBoth checks the boundary of the count: a
// two-layer list with one of each kind keeps both shadows, so no layer was
// merged away and the counter does not move.
func TestBoxShadowOuterPlusInsetKeepsBoth(t *testing.T) {
	before := RejectedShadowLayers()
	style := decodeStyle(t, `{"boxShadow":[
		{"x":0,"y":2,"blur":4,"spread":0,"color":"#000000ff"},
		{"x":0,"y":0,"blur":0,"spread":1,"color":"#ffffff80","inset":true}]}`)

	requireShadow(t, style.BoxShadow, 0, 2, 4, 0, "#000000ff", false)
	requireShadow(t, style.BoxShadowInset, 0, 0, 0, 1, "#ffffff80", true)
	if style.ShadowLayers != 2 || style.ShadowCount != 2 {
		t.Fatalf("shadow layers = %d -> %d, want 2 -> 2", style.ShadowLayers, style.ShadowCount)
	}
	if got := RejectedShadowLayers(); got != before {
		t.Fatalf("a kept outer and inset layer changed the count: %d, want %d", got, before)
	}
}

// TestBoxShadowSingleLayerUnchanged checks that the object form and a
// one-element list still produce exactly one shadow, with no merge count and no
// note.
func TestBoxShadowSingleLayerUnchanged(t *testing.T) {
	before := RejectedShadowLayers()
	object := decodeStyle(t, `{"boxShadow":{"x":1,"y":2,"blur":3,"spread":4,"color":"#111111"}}`)
	list := decodeStyle(t, `{"boxShadow":[{"x":1,"y":2,"blur":3,"spread":4,"color":"#111111"}]}`)
	requireShadow(t, object.BoxShadow, 1, 2, 3, 4, "#111111", false)
	requireShadow(t, list.BoxShadow, 1, 2, 3, 4, "#111111", false)
	for name, style := range map[string]*Style{"object": object, "list": list} {
		if style.BoxShadowInset != nil || style.ShadowLayers != 1 || style.ShadowCount != 1 {
			t.Fatalf("%s single-layer shadow = %+v (inset %+v, %d -> %d)", name, style.BoxShadow, style.BoxShadowInset, style.ShadowLayers, style.ShadowCount)
		}
	}
	if got := RejectedShadowLayers(); got != before {
		t.Fatalf("single-layer shadows changed the count: %d, want %d", got, before)
	}
	notes := (&IR{Styles: map[string]*Style{"s0": object, "s1": list}}).ShadowMergeNotes()
	if len(notes) != 0 {
		t.Fatalf("single-layer styles produced merge notes: %q", notes)
	}

	// Null still means no shadow, as an absent field does.
	empty := decodeStyle(t, `{"boxShadow":null}`)
	if empty.BoxShadow != nil || empty.BoxShadowInset != nil || empty.ShadowLayers != 0 || empty.ShadowCount != 0 {
		t.Fatalf("null boxShadow = %+v (inset %+v, %d -> %d)", empty.BoxShadow, empty.BoxShadowInset, empty.ShadowLayers, empty.ShadowCount)
	}
}

// TestBoxShadowLayerDecoder checks that a BoxShadow still decodes one object
// and that the type refuses a whole declaration list, which only a Style may
// fold.
func TestBoxShadowLayerDecoder(t *testing.T) {
	var layer BoxShadow
	if err := json.Unmarshal([]byte(`{"x":1,"y":2,"blur":3,"spread":4,"color":"#111111","inset":true}`), &layer); err != nil {
		t.Fatalf("decode one layer: %v", err)
	}
	requireShadow(t, &layer, 1, 2, 3, 4, "#111111", true)
	if err := json.Unmarshal([]byte(`[{"color":"#000000"}]`), &layer); err == nil {
		t.Fatal("a layer list decoded as one BoxShadow")
	}
}

// TestBoxShadowStateOverridesBothHalves checks that a state variant replaces
// the whole declaration: a single hover shadow must not leave the base style's
// inset half behind.
func TestBoxShadowStateOverridesBothHalves(t *testing.T) {
	style := decodeStyle(t, `{
		"boxShadow":[
			{"x":0,"y":2,"blur":4,"spread":0,"color":"#000000ff"},
			{"x":0,"y":0,"blur":0,"spread":1,"color":"#ffffff80","inset":true}],
		"states":{"hover":{"boxShadow":{"x":0,"y":0,"blur":0,"spread":2,"color":"#111111ff"}}}}`)
	base := style.Resolved(visualState{})
	requireShadow(t, base.BoxShadow, 0, 2, 4, 0, "#000000ff", false)
	requireShadow(t, base.BoxShadowInset, 0, 0, 0, 1, "#ffffff80", true)
	hover := style.Resolved(visualState{hover: true})
	requireShadow(t, hover.BoxShadow, 0, 0, 0, 2, "#111111ff", false)
	if hover.BoxShadowInset != nil {
		t.Fatalf("a single hover shadow kept the base inset half: %+v", hover.BoxShadowInset)
	}
	if hover.ShadowLayers != 1 || hover.ShadowCount != 1 {
		t.Fatalf("hover shadow layers = %d -> %d, want 1 -> 1", hover.ShadowLayers, hover.ShadowCount)
	}
}

// TestBoxShadowMixedDeclarationPaintsBothHalves renders a mixed declaration and
// checks both halves on screen: the merged outer shadow outside the box and the
// inset shadow just inside its edge.
func TestBoxShadowMixedDeclarationPaintsBothHalves(t *testing.T) {
	// A white 40x40 box at (40, 40), with the window's own color around it.
	build := func(c *ui.Context) ui.Element {
		return ui.Box(c).Size(40, 40).Background(ui.RGB(255, 255, 255)).Margin(40, 0, 0, 40)
	}
	view := renderStyled(t, 140, 140, `{"boxShadow":[
		{"x":0,"y":0,"blur":0,"spread":6,"color":"#ff0000"},
		{"x":0,"y":0,"blur":0,"spread":3,"color":"#00ff00"},
		{"x":0,"y":0,"blur":0,"spread":6,"color":"#0000ff","inset":true}]}`, build)

	// The two outer layers tie on alpha, so the first one's red survives; the
	// widest spread (6) must reach 35,60.
	if got := pixel(view.Image(), 35, 60); !nearPixel(got, red, 2) {
		t.Fatalf("the merged outer shadow at 35,60 = %v, want red", got)
	}
	if got := pixel(view.Image(), 42, 60); !nearPixel(got, blue, 2) {
		t.Fatalf("the inset shadow at 42,60 = %v, want blue", got)
	}
	if got := pixel(view.Image(), 60, 60); got != white {
		t.Fatalf("the box middle = %v, want its own white background", got)
	}
}
