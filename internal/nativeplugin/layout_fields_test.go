package nativeplugin

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// layoutLogic is the empty module the hand-written layout documents use: they
// exercise geometry, not logic, so no handler is ever called.
const layoutLogic = `(function(){ globalThis.__np = {}; })();`

// newLayoutView parses one document, starts it, and renders it in a headless
// window of the given size.
func newLayoutView(t *testing.T, document string, width, height int) (*Runtime, *ui.Tester) {
	t.Helper()
	ir, err := ParseIR([]byte(document))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	runtime, err := New(ir, []byte(layoutLogic), Options{})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	return runtime, ui.NewTester(runtime.View, width, height)
}

// layoutRect finds the box of one text and fails the test when it is missing.
func layoutRect(t *testing.T, view *ui.Tester, text string) ui.Rect {
	t.Helper()
	rect, ok := view.Find(text)
	if !ok {
		t.Fatalf("text %q missing, texts = %q", text, view.Texts())
	}
	return rect
}

// layoutNear asserts one coordinate to within half a DIP.
func layoutNear(t *testing.T, what string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 0.5 {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func layoutNoProblems(t *testing.T, runtime *Runtime) {
	t.Helper()
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("render problems: %+v", problems)
	}
}

// TestPositionAbsoluteRelativeAndStatic covers the three flow behaviors the
// runtime can express: absolute leaves the parent's flow and is placed by its
// insets, relative moves in place without moving its siblings, and static
// ignores its insets.
func TestPositionAbsoluteRelativeAndStatic(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"styles": {
			"root": {"display":"flex","flexDirection":"column","width":200,"height":200},
			"flow": {"width":40,"height":20},
			"absolute": {"width":60,"height":40,
				"position":{"kind":"absolute","inset":{"top":50,"left":30},"zIndex":2}},
			"corner": {"width":40,"height":20,
				"position":{"kind":"absolute","inset":{"right":10,"bottom":10}}},
			"relative": {"width":40,"height":20,
				"position":{"kind":"relative","inset":{"top":5,"left":12}}},
			"static": {"width":40,"height":20,
				"position":{"kind":"static","inset":{"top":99,"left":99}}}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root",
				"children":["flow","absolute","corner","relative","after","static"]},
			"flow": {"kind":"element","tag":"div","style":"flow","children":["tflow"]},
			"tflow": {"kind":"text","value":"flow"},
			"absolute": {"kind":"element","tag":"div","style":"absolute","children":["tabs"]},
			"tabs": {"kind":"text","value":"abs"},
			"corner": {"kind":"element","tag":"div","style":"corner","children":["tcorner"]},
			"tcorner": {"kind":"text","value":"corner"},
			"relative": {"kind":"element","tag":"div","style":"relative","children":["trel"]},
			"trel": {"kind":"text","value":"moved"},
			"after": {"kind":"element","tag":"div","style":"flow","children":["tafter"]},
			"tafter": {"kind":"text","value":"after"},
			"static": {"kind":"element","tag":"div","style":"static","children":["tstatic"]},
			"tstatic": {"kind":"text","value":"static"}
		}
	}`
	runtime, view := newLayoutView(t, document, 200, 200)
	layoutNoProblems(t, runtime)

	layoutNear(t, "flow.x", layoutRect(t, view, "flow").X, 0)
	layoutNear(t, "flow.y", layoutRect(t, view, "flow").Y, 0)
	// The absolute child is placed by its insets, not by the column flow.
	layoutNear(t, "absolute.x", layoutRect(t, view, "abs").X, 30)
	layoutNear(t, "absolute.y", layoutRect(t, view, "abs").Y, 50)
	// Right and bottom count from the parent's edge; the window's right and
	// bottom edges here, since the root fills it.
	layoutNear(t, "corner.x", layoutRect(t, view, "corner").X, 150)
	layoutNear(t, "corner.y", layoutRect(t, view, "corner").Y, 170)
	// The relative child keeps its place in the flow (second line, y=20) and
	// moves from it by its insets.
	layoutNear(t, "relative.x", layoutRect(t, view, "moved").X, 12)
	layoutNear(t, "relative.y", layoutRect(t, view, "moved").Y, 25)
	// Its sibling follows it in the flow: y = 20 + 20, not moved by its insets.
	layoutNear(t, "after.y", layoutRect(t, view, "after").Y, 40)
	// Static ignores top/left: it stays on the next flow line.
	layoutNear(t, "static.x", layoutRect(t, view, "static").X, 0)
	layoutNear(t, "static.y", layoutRect(t, view, "static").Y, 60)
}

// TestPositionFixedUsesTheWindow checks that fixed is placed in the window, not
// in its IR parent: the parent's 70-DIP left padding and 30-DIP top padding do
// not move it.
func TestPositionFixedUsesTheWindow(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"styles": {
			"root": {"display":"flex","flexDirection":"column","width":300,"height":200,
				"padding":{"top":30,"right":0,"bottom":0,"left":70}},
			"flow": {"width":40,"height":20},
			"fixed": {"width":40,"height":20,
				"position":{"kind":"fixed","inset":{"top":10,"left":20},"zIndex":5}}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root","children":["flow","fixed"]},
			"flow": {"kind":"element","tag":"div","style":"flow","children":["tflow"]},
			"tflow": {"kind":"text","value":"flow"},
			"fixed": {"kind":"element","tag":"div","style":"fixed","children":["tfixed"]},
			"tfixed": {"kind":"text","value":"fixed"}
		}
	}`
	runtime, view := newLayoutView(t, document, 300, 200)
	layoutNoProblems(t, runtime)
	layoutNear(t, "flow.x", layoutRect(t, view, "flow").X, 70)
	layoutNear(t, "flow.y", layoutRect(t, view, "flow").Y, 30)
	layoutNear(t, "fixed.x", layoutRect(t, view, "fixed").X, 20)
	layoutNear(t, "fixed.y", layoutRect(t, view, "fixed").Y, 10)
}

// TestDisplayContentsFlattensChildren checks that a contents node generates no
// box: its padding, margin, width and gap do not apply, and its children take
// its place between the parent's other children.
func TestDisplayContentsFlattensChildren(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"styles": {
			"root": {"display":"flex","flexDirection":"row","alignItems":"flex-start","width":300,"height":100},
			"contents": {"display":"contents","width":50,"height":50,
				"padding":{"top":10,"right":10,"bottom":10,"left":10},
				"margin":{"top":10,"right":10,"bottom":10,"left":10},
				"gap":10,"background":"#ff0000"},
			"box": {"width":40,"height":20}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root","children":["wrap","c"]},
			"wrap": {"kind":"element","tag":"div","style":"contents","children":["a","b"]},
			"a": {"kind":"element","tag":"div","style":"box","children":["ta"]},
			"ta": {"kind":"text","value":"a"},
			"b": {"kind":"element","tag":"div","style":"box","children":["tb"]},
			"tb": {"kind":"text","value":"b"},
			"c": {"kind":"element","tag":"div","style":"box","children":["tc"]},
			"tc": {"kind":"text","value":"c"}
		}
	}`
	runtime, view := newLayoutView(t, document, 300, 100)
	layoutNoProblems(t, runtime)
	layoutNear(t, "a.x", layoutRect(t, view, "a").X, 0)
	layoutNear(t, "b.x", layoutRect(t, view, "b").X, 40)
	layoutNear(t, "c.x", layoutRect(t, view, "c").X, 80)
	// The wrapper's padding and margin would put c further right if the
	// wrapper had a box; all three lines stay on the same row line.
	for _, text := range []string{"a", "b", "c"} {
		layoutNear(t, text+".y", layoutRect(t, view, text).Y, 0)
	}
}

// TestFragmentExpandsChildrenInOrder checks that a fragment adds no box: its
// children follow its place among the parent's children directly.
func TestFragmentExpandsChildrenInOrder(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"styles": {
			"root": {"display":"flex","flexDirection":"row","alignItems":"flex-start","width":300,"height":100},
			"box": {"width":40,"height":20}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root","children":["frag","tail"]},
			"frag": {"kind":"fragment","children":["a","b"]},
			"a": {"kind":"element","tag":"div","style":"box","children":["ta"]},
			"ta": {"kind":"text","value":"a"},
			"b": {"kind":"element","tag":"div","style":"box","children":["tb"]},
			"tb": {"kind":"text","value":"b"},
			"tail": {"kind":"element","tag":"div","style":"box","children":["ttail"]},
			"ttail": {"kind":"text","value":"tail"}
		}
	}`
	runtime, view := newLayoutView(t, document, 300, 100)
	layoutNoProblems(t, runtime)
	layoutNear(t, "a.x", layoutRect(t, view, "a").X, 0)
	layoutNear(t, "b.x", layoutRect(t, view, "b").X, 40)
	layoutNear(t, "tail.x", layoutRect(t, view, "tail").X, 80)
	for _, text := range []string{"a", "b", "tail"} {
		layoutNear(t, text+".y", layoutRect(t, view, text).Y, 0)
	}
}

// TestViewportLengthsFollowResize checks vw, vh, vmin and vmax in widths and
// insets, and that a resize re-resolves them in the next frame.
func TestViewportLengthsFollowResize(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"styles": {
			"root": {"display":"flex","flexDirection":"row","width":400,"height":300},
			"sizer": {"width":"50vw","height":"10vh"},
			"min": {"width":"10vmin","height":20},
			"max": {"width":"10vmax","height":20},
			"after": {"width":20,"height":20},
			"vh": {"width":10,"height":10,
				"position":{"kind":"absolute","inset":{"top":"10vh","left":0}}}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root",
				"children":["sizer","min","max","after","vh"]},
			"sizer": {"kind":"element","tag":"div","style":"sizer","children":["tsizer"]},
			"tsizer": {"kind":"text","value":"sizer"},
			"min": {"kind":"element","tag":"div","style":"min","children":["tmin"]},
			"tmin": {"kind":"text","value":"min"},
			"max": {"kind":"element","tag":"div","style":"max","children":["tmax"]},
			"tmax": {"kind":"text","value":"max"},
			"after": {"kind":"element","tag":"div","style":"after","children":["tafter"]},
			"tafter": {"kind":"text","value":"after"},
			"vh": {"kind":"element","tag":"div","style":"vh","children":["tvh"]},
			"tvh": {"kind":"text","value":"vh"}
		}
	}`
	runtime, view := newLayoutView(t, document, 400, 300)
	layoutNoProblems(t, runtime)
	// 50vw = 200, 10vmin = 10% of min(400,300) = 30, 10vmax = 10% of 400 =
	// 40, so the tail starts at 270. The absolute line is 10vh = 30 down.
	layoutNear(t, "min.x", layoutRect(t, view, "min").X, 200)
	layoutNear(t, "max.x", layoutRect(t, view, "max").X, 230)
	layoutNear(t, "after.x", layoutRect(t, view, "after").X, 270)
	layoutNear(t, "vh.y", layoutRect(t, view, "vh").Y, 30)

	view.SetSize(200, 100)
	// 50vw = 100, 10vmin = 10% of 100 = 10, 10vmax = 10% of 200 = 20, so
	// the tail starts at 130; 10vh = 10.
	layoutNear(t, "min.x after resize", layoutRect(t, view, "min").X, 100)
	layoutNear(t, "max.x after resize", layoutRect(t, view, "max").X, 110)
	layoutNear(t, "after.x after resize", layoutRect(t, view, "after").X, 130)
	layoutNear(t, "vh.y after resize", layoutRect(t, view, "vh").Y, 10)
}

// TestMediaBreakpointSelectsAndFollowsResize checks a root breakpoint and a
// style media patch: the patch applies at or below its max width, a narrower
// patch wins over a broader one, and a resize re-selects.
func TestMediaBreakpointSelectsAndFollowsResize(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"breakpoints": {"wide": 500, "narrow": 300},
		"styles": {
			"root": {"display":"flex","flexDirection":"row","width":400,"height":100},
			"card": {"width":100,"height":20,
				"media":{
					"wide":{"width":40},
					"narrow":{"width":20}
				},
				"states":{"hover":{"width":120}}},
			"gone": {"width":40,"height":20,"media":{"wide":{"display":"none"}}},
			"after": {"width":20,"height":20}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root","children":["card","after","gone"]},
			"card": {"kind":"element","tag":"div","style":"card","children":["tcard"]},
			"tcard": {"kind":"text","value":"card"},
			"after": {"kind":"element","tag":"div","style":"after","children":["tafter"]},
			"tafter": {"kind":"text","value":"after"},
			"gone": {"kind":"element","tag":"div","style":"gone","children":["tgone"]},
			"tgone": {"kind":"text","value":"gone"}
		}
	}`
	runtime, view := newLayoutView(t, document, 900, 300)
	layoutNoProblems(t, runtime)
	layoutNear(t, "after.x at 900", layoutRect(t, view, "after").X, 100)
	if !view.HasText("gone") {
		t.Fatalf("the wide-only hide applied at 900: texts = %q", view.Texts())
	}

	view.SetSize(400, 300)
	layoutNear(t, "after.x at 400", layoutRect(t, view, "after").X, 40)
	if view.HasText("gone") {
		t.Fatalf("the wide patch did not hide the box at 400: texts = %q", view.Texts())
	}
	// The narrow patch is narrower than 400, so it does not apply yet.
	style, err := runtime.styleFor("card", visualState{})
	if err != nil {
		t.Fatal(err)
	}
	if style.Width == nil || style.Width.Value != 40 {
		t.Fatalf("width at 400 = %+v, want the wide patch's 40", style.Width)
	}
	// A patch's own hover state merges over the base state's.
	hover, err := runtime.styleFor("card", visualState{hover: true})
	if err != nil {
		t.Fatal(err)
	}
	if hover.Width == nil || hover.Width.Value != 120 {
		t.Fatalf("hover width at 400 = %+v, want the base state's 120", hover.Width)
	}

	view.SetSize(300, 300)
	layoutNear(t, "after.x at 300", layoutRect(t, view, "after").X, 20)

	view.SetSize(900, 300)
	layoutNear(t, "after.x back at 900", layoutRect(t, view, "after").X, 100)
	if !view.HasText("gone") {
		t.Fatalf("the hide stayed after growing back: texts = %q", view.Texts())
	}
}

// TestMediaPatchStatesResolveOverBaseStates checks the cascade order through
// styleFor directly: a patch's :hover wins over the base :hover, and leaving
// the breakpoint brings the base state back.
func TestMediaPatchStatesResolveOverBaseStates(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"breakpoints": {"wide": 500},
		"styles": {
			"root": {"display":"flex","flexDirection":"row","width":400,"height":100},
			"card": {"width":100,"height":20,
				"states":{"hover":{"width":120}},
				"media":{"wide":{"width":40,"states":{"hover":{"width":60}}}}}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root","children":["card"]},
			"card": {"kind":"element","tag":"div","style":"card","children":["tcard"]},
			"tcard": {"kind":"text","value":"card"}
		}
	}`
	runtime, view := newLayoutView(t, document, 900, 100)
	base, err := runtime.styleFor("card", visualState{})
	if err != nil {
		t.Fatal(err)
	}
	if base.Width == nil || base.Width.Value != 100 {
		t.Fatalf("width at 900 = %+v, want 100", base.Width)
	}
	hoverWide, err := runtime.styleFor("card", visualState{hover: true})
	if err != nil {
		t.Fatal(err)
	}
	if hoverWide.Width == nil || hoverWide.Width.Value != 120 {
		t.Fatalf("hover width at 900 = %+v, want 120", hoverWide.Width)
	}

	view.SetSize(400, 100)
	base, err = runtime.styleFor("card", visualState{})
	if err != nil {
		t.Fatal(err)
	}
	if base.Width == nil || base.Width.Value != 40 {
		t.Fatalf("width at 400 = %+v, want the patch's 40", base.Width)
	}
	hoverNarrow, err := runtime.styleFor("card", visualState{hover: true})
	if err != nil {
		t.Fatal(err)
	}
	if hoverNarrow.Width == nil || hoverNarrow.Width.Value != 60 {
		t.Fatalf("hover width at 400 = %+v, want the patch state's 60", hoverNarrow.Width)
	}
}

// TestLengthExpressionsResolvePerFrame checks calc/min/max/clamp in insets and
// in a width, with the frame's window size.
func TestLengthExpressionsResolvePerFrame(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"styles": {
			"root": {"display":"flex","flexDirection":"row","width":400,"height":300},
			"calc": {"width":20,"height":20,
				"position":{"kind":"absolute","inset":{"top":0,
					"left":{"kind":"calc","op":"add","terms":[{"kind":"px","value":10},{"kind":"vw","value":10}]}}}},
			"clamp": {"width":20,"height":20,
				"position":{"kind":"absolute","inset":{"top":40,
					"left":{"kind":"clamp","min":10,"value":{"kind":"vw","value":10},"max":30}}}},
			"minimum": {"width":20,"height":20,
				"position":{"kind":"absolute","inset":{"top":80,
					"left":{"kind":"min","terms":[{"kind":"px","value":50},{"kind":"vw","value":10}]}}}},
			"maximum": {"width":20,"height":20,
				"position":{"kind":"absolute","inset":{"top":120,
					"left":{"kind":"max","terms":[{"kind":"px","value":10},{"kind":"vw","value":10}]}}}},
			"sizer": {"width":{"kind":"min","terms":[{"kind":"px","value":100},{"kind":"vw","value":50}]},"height":20},
			"after": {"width":20,"height":20}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root",
				"children":["sizer","after","calc","clamp","minimum","maximum"]},
			"sizer": {"kind":"element","tag":"div","style":"sizer","children":["tsizer"]},
			"tsizer": {"kind":"text","value":"sizer"},
			"after": {"kind":"element","tag":"div","style":"after","children":["tafter"]},
			"tafter": {"kind":"text","value":"after"},
			"calc": {"kind":"element","tag":"div","style":"calc","children":["tcalc"]},
			"tcalc": {"kind":"text","value":"calc"},
			"clamp": {"kind":"element","tag":"div","style":"clamp","children":["tclamp"]},
			"tclamp": {"kind":"text","value":"clamp"},
			"minimum": {"kind":"element","tag":"div","style":"minimum","children":["tminimum"]},
			"tminimum": {"kind":"text","value":"minimum"},
			"maximum": {"kind":"element","tag":"div","style":"maximum","children":["tmaximum"]},
			"tmaximum": {"kind":"text","value":"maximum"}
		}
	}`
	runtime, view := newLayoutView(t, document, 400, 300)
	layoutNoProblems(t, runtime)
	// At 400 wide: calc(10px + 10vw) = 50; clamp(10, 10vw, 30) = 30;
	// min(50px, 10vw) = 40; max(10px, 10vw) = 40. The sizer's
	// min(100px, 50vw) = 100, so the tail starts there.
	layoutNear(t, "sizer width", layoutRect(t, view, "after").X, 100)
	layoutNear(t, "calc.x", layoutRect(t, view, "calc").X, 50)
	layoutNear(t, "clamp.x", layoutRect(t, view, "clamp").X, 30)
	layoutNear(t, "minimum.x", layoutRect(t, view, "minimum").X, 40)
	layoutNear(t, "maximum.x", layoutRect(t, view, "maximum").X, 40)

	view.SetSize(100, 300)
	// 10vw = 10: calc = 20, clamp = 10, min = 10, max = 10; the sizer's
	// min(100px, 50vw) = 50.
	layoutNear(t, "sizer width after resize", layoutRect(t, view, "after").X, 50)
	layoutNear(t, "calc.x after resize", layoutRect(t, view, "calc").X, 20)
	layoutNear(t, "clamp.x after resize", layoutRect(t, view, "clamp").X, 10)
	layoutNear(t, "minimum.x after resize", layoutRect(t, view, "minimum").X, 10)
	layoutNear(t, "maximum.x after resize", layoutRect(t, view, "maximum").X, 10)
}

// TestPositionInStatesAndMedia checks that position takes part in the cascade:
// a media patch moves the resting element, and a hover state still wins over
// both the base and the patch.
func TestPositionInStatesAndMedia(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "root"},
		"breakpoints": {"narrow": 500},
		"styles": {
			"root": {"display":"flex","flexDirection":"row","width":400,"height":100},
			"box": {"width":40,"height":20,
				"position":{"kind":"relative","inset":{"left":0}},
				"states":{"hover":{"position":{"kind":"relative","inset":{"left":25}}}},
				"media":{"narrow":{"position":{"kind":"relative","inset":{"left":10}}}}}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"root","children":["box"]},
			"box": {"kind":"element","tag":"div","style":"box","children":["tbox"]},
			"tbox": {"kind":"text","value":"box"}
		}
	}`
	runtime, view := newLayoutView(t, document, 900, 100)
	leftOf := func(states visualState) float32 {
		t.Helper()
		style, err := runtime.styleFor("box", states)
		if err != nil {
			t.Fatal(err)
		}
		if style.Position == nil || style.Position.Inset == nil || style.Position.Inset.Left == nil {
			t.Fatalf("position is missing: %+v", style.Position)
		}
		return style.Position.Inset.Left.Value
	}
	layoutNear(t, "left at 900", leftOf(visualState{}), 0)
	layoutNear(t, "hover left at 900", leftOf(visualState{hover: true}), 25)

	view.SetSize(400, 100)
	layoutNear(t, "left at 400", leftOf(visualState{}), 10)
	layoutNear(t, "hover left at 400", leftOf(visualState{hover: true}), 25)
}

// TestIRDecodesLayoutFields is the positive contract check: position with
// insets and zIndex, display:contents, breakpoints and a media patch all decode
// with the units the runtime maps.
func TestIRDecodesLayoutFields(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "x", "entry": "logic.js", "root": "r0"},
		"breakpoints": {"md": 500},
		"styles": {
			"pos": {"position":{"kind":"fixed",
				"inset":{"top":"10vh","right":{"kind":"vw","value":5}},
				"zIndex":-3}},
			"cont": {"display":"contents"},
			"resp": {"width":100,"media":{"md":{"width":"50%",
				"states":{"hover":{"width":40}}}}}
		},
		"nodes": {
			"r0": {"kind":"text","value":"x","style":"pos"},
			"r1": {"kind":"text","value":"y","style":"cont"},
			"r2": {"kind":"text","value":"z","style":"resp"}
		}
	}`
	ir, err := ParseIR([]byte(document))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := ir.Breakpoints["md"]; got != 500 {
		t.Fatalf("breakpoint md = %v, want 500", got)
	}
	position := ir.Styles["pos"].Position
	if position == nil || position.Kind != "fixed" {
		t.Fatalf("position = %+v", position)
	}
	if position.Inset == nil || position.Inset.Top == nil || position.Inset.Top.Unit != DimVH {
		t.Fatalf("position top = %+v, want a vh length", position.Inset)
	}
	if position.Inset.Right == nil || position.Inset.Right.Unit != DimVW || position.Inset.Right.Value != 5 {
		t.Fatalf("position right = %+v, want 5vw", position.Inset.Right)
	}
	if position.ZIndex == nil || *position.ZIndex != -3 {
		t.Fatalf("zIndex = %v, want -3", position.ZIndex)
	}
	display := ir.Styles["cont"].Display
	if display == nil || *display != "contents" {
		t.Fatalf("display = %v, want contents", display)
	}
	patch := ir.Styles["resp"].Media["md"]
	if patch == nil {
		t.Fatal("media patch md did not decode")
	}
	if patch.Width == nil || patch.Width.Unit != DimPercent || patch.Width.Value != 50 {
		t.Fatalf("patch width = %+v, want 50%%", patch.Width)
	}
	if hover := patch.States["hover"]; hover == nil || hover.Width == nil || hover.Width.Value != 40 {
		t.Fatalf("patch hover = %+v", patch.States)
	}
}

// TestIRRejectsInvalidLayoutFields covers every new field's invalid values.
func TestIRRejectsInvalidLayoutFields(t *testing.T) {
	styleDoc := func(breakpoints, style string) string {
		return `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},
			"breakpoints":` + breakpoints + `,
			"styles":{"s0":` + style + `},
			"nodes":{"r0":{"kind":"text","value":"x","style":"s0"}}}`
	}
	nodeDoc := func(nodes string) string {
		return `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},"nodes":` + nodes + `}`
	}
	cases := []struct {
		name   string
		doc    string
		code   string
		needle string
	}{
		{
			name:   "sticky rejected",
			doc:    styleDoc("{}", `{"position":{"kind":"sticky","inset":{"top":0}}}`),
			code:   CodeStyleValue,
			needle: "sticky",
		},
		{
			name:   "unknown position kind",
			doc:    styleDoc("{}", `{"position":{"kind":"fixedx"}}`),
			code:   CodeStyleValue,
			needle: "fixedx",
		},
		{
			name:   "unknown inset key",
			doc:    styleDoc("{}", `{"position":{"kind":"absolute","inset":{"top":0,"start":1}}}`),
			code:   CodeStyleValue,
			needle: "start",
		},
		{
			name:   "bad viewport length",
			doc:    styleDoc("{}", `{"width":"12vx"}`),
			code:   CodeStyleValue,
			needle: "invalid length",
		},
		{
			name:   "percent inside calc",
			doc:    styleDoc("{}", `{"width":{"kind":"calc","op":"add","terms":[{"kind":"percent","value":50},{"kind":"px","value":10}]}}`),
			code:   CodeStyleValue,
			needle: "percentage",
		},
		{
			name:   "calc division by zero",
			doc:    styleDoc("{}", `{"width":{"kind":"calc","op":"div","terms":[{"kind":"px","value":10},{"kind":"number","value":0}]}}`),
			code:   CodeStyleValue,
			needle: "div by zero",
		},
		{
			name:   "clamp without max",
			doc:    styleDoc("{}", `{"width":{"kind":"clamp","min":1,"value":2}}`),
			code:   CodeStyleValue,
			needle: "clamp needs max",
		},
		{
			name:   "undeclared breakpoint",
			doc:    styleDoc(`{"md":500}`, `{"width":10,"media":{"lg":{"width":5}}}`),
			code:   CodeStyleValue,
			needle: "lg",
		},
		{
			name:   "negative breakpoint",
			doc:    styleDoc(`{"md":-1}`, `{"width":10}`),
			code:   CodeStyleValue,
			needle: "negative max width",
		},
		{
			name:   "nested media",
			doc:    styleDoc(`{"md":500}`, `{"width":10,"media":{"md":{"media":{"md":{"width":5}}}}}`),
			code:   CodeStyleValue,
			needle: "media patches of its own",
		},
		{
			name:   "empty media",
			doc:    styleDoc(`{"md":500}`, `{"width":10,"media":{}}`),
			code:   CodeStyleValue,
			needle: "empty media map",
		},
		{
			name:   "grid still rejected",
			doc:    styleDoc("{}", `{"display":"grid"}`),
			code:   CodeStyleValue,
			needle: "grid",
		},
		{
			name: "fragment without children",
			doc:  nodeDoc(`{"r0":{"kind":"fragment","children":[]}}`),
			code: CodeMissingField, needle: "at least one child",
		},
		{
			name: "fragment with a style",
			doc: `{"version":0,"plugin":{"name":"x","entry":"logic.js","root":"r0"},
				"styles":{"s0":{"width":10}},
				"nodes":{"r0":{"kind":"fragment","style":"s0","children":["r1"]},
					"r1":{"kind":"text","value":"x"}}}`,
			code: CodeInvalidProp, needle: "no box",
		},
		{
			name: "fragment with events",
			doc: nodeDoc(`{"r0":{"kind":"fragment","events":{"onClick":"h1"},"children":["r1"]},
				"r1":{"kind":"text","value":"x"}}`),
			code: CodeInvalidProp, needle: "no control",
		},
	}
	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			_, err := ParseIR([]byte(testcase.doc))
			assertCode(t, err, testcase.code)
			if !strings.Contains(err.Error(), testcase.needle) {
				t.Fatalf("error %v does not mention %q", err, testcase.needle)
			}
		})
	}
}

// TestLayoutFieldsScreenshot writes the acceptance screenshot of the new layout
// fields when NP_SHOTS=1, so a normal test run leaves no file.
func TestLayoutFieldsScreenshot(t *testing.T) {
	if os.Getenv("NP_SHOTS") != "1" {
		t.Skip("set NP_SHOTS=1 to write the layout screenshot")
	}
	const document = `{
		"version": 0,
		"plugin": {"name": "@deepseek-ai/dsh-client-ui-layout-fields", "entry": "logic.js", "root": "root"},
		"breakpoints": {"narrow": 420},
		"styles": {
			"page": {"display":"flex","flexDirection":"column","gap":8,
				"padding":{"top":12,"right":12,"bottom":12,"left":12},
				"background":"#f7f7f8","width":"100%","height":"100%"},
			"bar": {"display":"flex","flexDirection":"row","gap":6},
			"red": {"width":"10vw","height":24,"background":"#c0392b"},
			"green": {"width":"10vw","height":24,"background":"#27ae60"},
			"blue": {"width":"10vw","height":24,"background":"#2980b9",
				"media":{"narrow":{"width":40}}},
			"stage": {"display":"flex","flexDirection":"row","alignItems":"flex-start",
				"width":"100%","height":120,"background":"#ffffff"},
			"flow": {"width":80,"height":40,"background":"#bdc3c7"},
			"relative": {"width":60,"height":20,"background":"#f39c12",
				"position":{"kind":"relative","inset":{"top":10,"left":12}}},
			"absolute": {"width":"20vw","height":40,"background":"#8e44ad",
				"position":{"kind":"absolute","inset":{"top":20,"left":"25vw"},"zIndex":2}},
			"contentsRow": {"display":"flex","flexDirection":"row","alignItems":"flex-start",
				"height":24,"background":"#ffffff"},
			"contents": {"display":"contents","padding":{"top":20,"right":20,"bottom":20,"left":20},
				"margin":{"top":20,"right":20,"bottom":20,"left":20},"gap":20,"background":"#ff00ff"},
			"cell": {"width":40,"height":20,"background":"#16a085"},
			"badge": {"width":"12vw","height":24,"background":"#2c3e50",
				"position":{"kind":"fixed","inset":{"top":16,"right":16},"zIndex":9}},
			"caption": {"fontSize":11,"color":"#333333"}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"page",
				"children":["bar","stage","contentsRow","badge","caption"]},
			"bar": {"kind":"element","tag":"div","style":"bar","children":["frag"]},
			"frag": {"kind":"fragment","children":["red","green","blue"]},
			"red": {"kind":"element","tag":"div","style":"red"},
			"green": {"kind":"element","tag":"div","style":"green"},
			"blue": {"kind":"element","tag":"div","style":"blue"},
			"stage": {"kind":"element","tag":"div","style":"stage",
				"children":["flow","relative","absolute"]},
			"flow": {"kind":"element","tag":"div","style":"flow"},
			"relative": {"kind":"element","tag":"div","style":"relative"},
			"absolute": {"kind":"element","tag":"div","style":"absolute"},
			"contentsRow": {"kind":"element","tag":"div","style":"contentsRow",
				"children":["contentsWrap","cell3"]},
			"contentsWrap": {"kind":"element","tag":"div","style":"contents","children":["cell1","cell2"]},
			"cell1": {"kind":"element","tag":"div","style":"cell"},
			"cell2": {"kind":"element","tag":"div","style":"cell"},
			"cell3": {"kind":"element","tag":"div","style":"cell"},
			"badge": {"kind":"element","tag":"div","style":"badge"},
			"caption": {"kind":"text","value":"fragment row, vw widths, relative/absolute/fixed position, display:contents row",
				"style":"caption"}
		}
	}`
	runtime, view := newLayoutView(t, document, 640, 360)
	layoutNoProblems(t, runtime)
	writeScreenshot(t, view, "runtime-ir-layout.png")
}
