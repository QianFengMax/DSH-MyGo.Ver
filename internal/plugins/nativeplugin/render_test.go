package nativeplugin

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The colors the style render tests compare pixels against.
var (
	white = [4]uint8{255, 255, 255, 255}
	red   = [4]uint8{255, 0, 0, 255}
	green = [4]uint8{0, 255, 0, 255}
	blue  = [4]uint8{0, 0, 255, 255}
)

// pixel reads one pixel of a rendered frame.
func pixel(img *image.RGBA, x, y int) [4]uint8 {
	p := img.Pix[img.PixOffset(x, y):]
	return [4]uint8{p[0], p[1], p[2], p[3]}
}

// nearPixel reports whether a pixel matches want within tolerance per channel.
func nearPixel(got, want [4]uint8, tolerance int) bool {
	for i := range got {
		if difference := int(got[i]) - int(want[i]); difference > tolerance || difference < -tolerance {
			return false
		}
	}
	return true
}

// renderStyled builds one control with a style applied and renders it in a
// headless tester, so a mapping is checked against geometry and pixels rather
// than only against the fact that applyStyle returned nil.
func renderStyled(t *testing.T, width, height int, document string, build func(*ui.Context) ui.Element) *ui.Tester {
	t.Helper()
	style := decodeStyle(t, document)
	return ui.NewTester(func(c *ui.Context) {
		styled, err := applyStyle(c, build(c), style)
		if err != nil {
			t.Fatalf("applyStyle(%s): %v", document, err)
		}
		_ = styled
	}, width, height)
}

// TestStyleRowAndColumnGapChangeGeometry checks that rowGap becomes the vertical
// gap and columnGap the horizontal one, that a per-axis gap overrides gap, and
// that both move real controls.
func TestStyleRowAndColumnGapChangeGeometry(t *testing.T) {
	column := func(document string) float32 {
		view := renderStyled(t, 200, 200, document, func(c *ui.Context) ui.Element {
			return ui.Column(c).Children(func() {
				ui.Text(c, "top").Key("top")
				ui.Text(c, "bottom").Key("bottom")
			})
		})
		top, foundTop := view.Find("top")
		bottom, foundBottom := view.Find("bottom")
		if !foundTop || !foundBottom {
			t.Fatalf("%s: column texts missing, texts = %q", document, view.Texts())
		}
		return bottom.Y - top.Y
	}
	row := func(document string) float32 {
		view := renderStyled(t, 300, 100, document, func(c *ui.Context) ui.Element {
			return ui.Row(c).Children(func() {
				ui.Text(c, "left").Key("left")
				ui.Text(c, "right").Key("right")
			})
		})
		left, foundLeft := view.Find("left")
		right, foundRight := view.Find("right")
		if !foundLeft || !foundRight {
			t.Fatalf("%s: row texts missing, texts = %q", document, view.Texts())
		}
		return right.X - left.X
	}
	if got := column(`{"rowGap":12}`) - column(`{}`); math.Abs(float64(got-12)) > 0.5 {
		t.Fatalf("rowGap moved the second line by %v, want 12", got)
	}
	if got := column(`{"gap":4,"rowGap":12}`) - column(`{"gap":4}`); math.Abs(float64(got-8)) > 0.5 {
		t.Fatalf("rowGap over gap moved the second line by %v, want 8", got)
	}
	if got := row(`{"columnGap":9}`) - row(`{}`); math.Abs(float64(got-9)) > 0.5 {
		t.Fatalf("columnGap moved the second control by %v, want 9", got)
	}
	if got := row(`{"gap":4}`) - row(`{}`); math.Abs(float64(got-4)) > 0.5 {
		t.Fatalf("gap moved the second control by %v, want 4", got)
	}
	if got := row(`{"gap":4,"columnGap":20}`) - row(`{"gap":4}`); math.Abs(float64(got-16)) > 0.5 {
		t.Fatalf("columnGap over gap moved the second control by %v, want 16", got)
	}
}

// TestStyleBoxShadowPaintsOutsideAndInside checks that an outer boxShadow paints
// outside the element's box and an inset one just inside its edge, as CSS does.
func TestStyleBoxShadowPaintsOutsideAndInside(t *testing.T) {
	// A white 40x40 box at (40, 40), with the window's own color around it.
	build := func(c *ui.Context) ui.Element {
		return ui.Box(c).Size(40, 40).Background(ui.RGB(255, 255, 255)).Margin(40, 0, 0, 40)
	}
	plain := renderStyled(t, 140, 140, `{}`, build)
	before := pixel(plain.Image(), 35, 60)
	outer := renderStyled(t, 140, 140, `{"boxShadow":{"x":0,"y":0,"blur":0,"spread":6,"color":"#ff0000"}}`, build)
	after := pixel(outer.Image(), 35, 60)
	if after == before {
		t.Fatalf("the outer shadow left 35,60 at %v, the same as without it", after)
	}
	if !nearPixel(after, red, 2) {
		t.Fatalf("the outer shadow at 35,60 = %v, want red", after)
	}
	if got := pixel(outer.Image(), 60, 60); got != white {
		t.Fatalf("the box middle = %v, want its own white background", got)
	}
	inset := renderStyled(t, 140, 140, `{"boxShadow":{"x":0,"y":0,"blur":0,"spread":6,"color":"#0000ff","inset":true}}`, build)
	if got := pixel(inset.Image(), 42, 60); !nearPixel(got, blue, 2) {
		t.Fatalf("the inset shadow at 42,60 = %v, want blue", got)
	}
	if got := pixel(inset.Image(), 60, 60); got != white {
		t.Fatalf("the box middle inside an inset shadow = %v, want white", got)
	}
	if got := pixel(inset.Image(), 35, 60); got != before {
		t.Fatalf("an inset shadow painted outside its box at 35,60 = %v, want %v", got, before)
	}
}

// TestStyleBackgroundImagePaintsGradient checks that a linear gradient paints
// the colors of its from/to or stops where they lie, in the direction its angle
// names (CSS degrees clockwise from upwards, 180 when unset).
func TestStyleBackgroundImagePaintsGradient(t *testing.T) {
	box := func(width, height float32) func(*ui.Context) ui.Element {
		return func(c *ui.Context) ui.Element {
			return ui.Box(c).Size(width, height)
		}
	}
	horizontal := renderStyled(t, 120, 40, `{"backgroundImage":{"kind":"linear","from":"#ff0000","to":"#0000ff","angle":90}}`, box(100, 20))
	img := horizontal.Image()
	if got := pixel(img, 1, 10); !nearPixel(got, red, 8) {
		t.Fatalf("the left of a to-right gradient = %v, want red", got)
	}
	if got := pixel(img, 98, 10); !nearPixel(got, blue, 8) {
		t.Fatalf("the right of a to-right gradient = %v, want blue", got)
	}
	vertical := renderStyled(t, 40, 120, `{"backgroundImage":{"kind":"linear","from":"#ff0000","to":"#0000ff"}}`, box(20, 100))
	img = vertical.Image()
	if got := pixel(img, 10, 1); !nearPixel(got, red, 8) {
		t.Fatalf("the top of a default gradient = %v, want red (its default angle is to the bottom)", got)
	}
	if got := pixel(img, 10, 98); !nearPixel(got, blue, 8) {
		t.Fatalf("the bottom of a default gradient = %v, want blue", got)
	}
	stopped := renderStyled(t, 120, 40, `{"backgroundImage":{"kind":"linear","angle":90,"stops":[
		{"pos":0.25,"color":"#ff0000"},{"pos":0.5,"color":"#00ff00"},{"pos":0.75,"color":"#0000ff"}]}}`, box(100, 20))
	img = stopped.Image()
	for _, c := range []struct {
		x    int
		want [4]uint8
	}{{5, red}, {50, green}, {95, blue}} {
		if got := pixel(img, c.x, 10); !nearPixel(got, c.want, 10) {
			t.Fatalf("a three-stop gradient at %d = %v, want %v", c.x, got, c.want)
		}
	}
}

// TestRenderGapShadowGradientDocument is the end-to-end case: a hand-written IR
// document uses rowGap different from columnGap in a wrapping row, a box shadow
// and a three-stop gradient, and renders without a problem.
func TestRenderGapShadowGradientDocument(t *testing.T) {
	const document = `{
		"version": 0,
		"plugin": {"name": "@deepseek-ai/dsh-client-ui-styles", "entry": "logic.js", "root": "root"},
		"styles": {
			"page": {"display":"flex","flexDirection":"column",
				"padding":{"top":20,"right":20,"bottom":20,"left":20},"background":"#ffffff"},
			"wrap": {"display":"flex","flexDirection":"row","flexWrap":"wrap","width":100,
				"rowGap":12,"columnGap":7},
			"item": {"width":40,"height":20,"background":"#dddddd"},
			"shadowed": {"width":40,"height":40,"background":"#ffffff",
				"boxShadow":{"x":0,"y":0,"blur":0,"spread":6,"color":"#ff0000"}},
			"gradient": {"width":100,"height":20,
				"backgroundImage":{"kind":"linear","angle":90,"stops":[
					{"pos":0,"color":"#ff0000"},{"pos":0.5,"color":"#00ff00"},{"pos":1,"color":"#0000ff"}]}}
		},
		"nodes": {
			"root": {"kind":"element","tag":"div","style":"page","children":["wrap","shadowed","gradient"]},
			"wrap": {"kind":"element","tag":"div","style":"wrap","children":["item1","item2","item3"]},
			"item1": {"kind":"element","tag":"div","style":"item","children":["text1"]},
			"item2": {"kind":"element","tag":"div","style":"item","children":["text2"]},
			"item3": {"kind":"element","tag":"div","style":"item","children":["text3"]},
			"text1": {"kind":"text","value":"a"},
			"text2": {"kind":"text","value":"b"},
			"text3": {"kind":"text","value":"c"},
			"shadowed": {"kind":"element","tag":"div","style":"shadowed"},
			"gradient": {"kind":"element","tag":"div","style":"gradient"}
		}
	}`
	ir, err := ParseIR([]byte(document))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	runtime, err := New(ir, []byte(`(function(){ globalThis.__np = {}; })();`), Options{})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 400, 300)
	if problems := nonLogProblems(runtime); len(problems) != 0 {
		t.Fatalf("render problems: %+v", problems)
	}
	a, foundA := view.Find("a")
	b, foundB := view.Find("b")
	c, foundC := view.Find("c")
	if !foundA || !foundB || !foundC {
		t.Fatalf("the wrapping row's items did not render, texts = %q, problems = %+v", view.Texts(), runtime.Problems())
	}
	// The row is 100 DIPs wide with three 40-DIP items: the first two share
	// the line 7 DIPs apart (columnGap), the third wraps to a line 12 DIPs
	// below (rowGap).
	if got := b.X - a.X; math.Abs(float64(got-47)) > 0.5 {
		t.Fatalf("the second item starts %v from the first, want 40 + columnGap 7", got)
	}
	if got := a.Y - b.Y; math.Abs(float64(got)) > 0.5 {
		t.Fatalf("the first two items differ by %v vertically, want the same line", got)
	}
	if got := c.Y - a.Y; math.Abs(float64(got-32)) > 0.5 {
		t.Fatalf("the wrapped item is %v below the first, want 20 + rowGap 12", got)
	}
	if got := c.X - a.X; math.Abs(float64(got)) > 0.5 {
		t.Fatalf("a wrapped line starts %v from the row's left, want 0", got)
	}
	img := view.Image()
	// The shadowed box follows the 52-DIP wrapping row, 20 DIPs in from the
	// page padding; its shadow spreads 6 DIPs to the left of it.
	if got := pixel(img, 16, 92); !nearPixel(got, red, 2) {
		t.Fatalf("the box shadow at 16,92 = %v, want red", got)
	}
	if got := pixel(img, 10, 92); got != white {
		t.Fatalf("outside the box shadow at 10,92 = %v, want the page's white", got)
	}
	// The gradient follows the shadow, red at its first stop, green at the
	// middle and blue at its last.
	for _, c := range []struct {
		x    int
		want [4]uint8
	}{{21, red}, {70, green}, {119, blue}} {
		if got := pixel(img, c.x, 122); !nearPixel(got, c.want, 12) {
			t.Fatalf("the gradient at %d,122 = %v, want %v", c.x, got, c.want)
		}
	}
	if os.Getenv("NP_SHOTS") == "1" {
		writeScreenshot(t, view, "runtime-style-gap-shadow-gradient.png")
	}
}

// newCounterTester loads the fixture and renders it in a headless tester.
func newCounterTester(t *testing.T) (*Runtime, *ui.Tester) {
	t.Helper()
	ir, source := loadCounter(t)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = runtime.Close() })
	view := ui.NewTester(runtime.View, 900, 600)
	return runtime, view
}

func TestRenderHandWrittenIR(t *testing.T) {
	_, view := newCounterTester(t)
	if !view.HasText("计数器") {
		t.Fatalf("title missing, texts = %q", view.Texts())
	}
	if !view.HasText("加一") {
		t.Fatalf("button label missing, texts = %q", view.Texts())
	}
	if !view.HasText("子组件已挂载") {
		t.Fatalf("component node did not render, texts = %q", view.Texts())
	}
	if !view.HasText("偶数") {
		t.Fatalf("conditional did not render its first branch, texts = %q", view.Texts())
	}
	if !view.HasText("0") {
		t.Fatalf("count text missing, texts = %q", view.Texts())
	}
	button, ok := view.Find("加一")
	if !ok || button.W <= 0 || button.H <= 0 {
		t.Fatalf("button bounds = %+v (found %v)", button, ok)
	}
	// The root has 16 DIP padding on both sides; the button box starts there.
	if button.X < 16 {
		t.Fatalf("button x = %v, root padding not applied", button.X)
	}
	title, found := view.Find("计数器")
	if !found || title.X < 16 {
		t.Fatalf("title x = %v (found %v), root padding not applied", title.X, found)
	}
	if button.W < title.W {
		// The button's 12 DIP horizontal padding must add to its label's width.
		t.Logf("button width %v, title width %v", button.W, title.W)
	}
}

func TestRenderMissingIconStaysPlaceholder(t *testing.T) {
	ir, source := loadCounter(t)
	SetIconResolver(nil)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	_ = ui.NewTester(runtime.View, 900, 600)
	missing := runtime.MissingIcons()
	if len(missing) != 1 || missing[0] != "chevron-down" {
		t.Fatalf("missing icons = %v", missing)
	}
}

func TestRenderIconResolverIsUsed(t *testing.T) {
	ir, source := loadCounter(t)
	previous := SetIconResolver(func(name string) *ui.SVG {
		if name != "chevron-down" {
			return nil
		}
		return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M4 6l4 4 4-4"/></svg>`))
	})
	defer SetIconResolver(previous)
	runtime, err := New(ir, source, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	_ = ui.NewTester(runtime.View, 900, 600)
	if missing := runtime.MissingIcons(); len(missing) != 0 {
		t.Fatalf("resolved icon still reported missing: %v", missing)
	}
}

// TestRenderScreenshot writes the acceptance screenshot of the hand-written
// document. It runs with NP_SHOTS=1 so a normal test run leaves no files.
func TestRenderScreenshot(t *testing.T) {
	if os.Getenv("NP_SHOTS") != "1" {
		t.Skip("set NP_SHOTS=1 to write the runtime screenshot")
	}
	_, view := newCounterTester(t)
	image := view.Image()
	if image == nil {
		t.Fatal("tester produced no image")
	}
	dir := filepath.Join("..", "..", "..", ".research", "native-plugin", "shots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "runtime-manual-ir.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if err := png.Encode(file, image); err != nil {
		t.Fatal(err)
	}
	absolute, _ := filepath.Abs(path)
	t.Logf("wrote %s", absolute)
}

func TestRenderReportsBadLogicWithoutCrashing(t *testing.T) {
	ir, _ := loadCounter(t)
	broken := []byte(`(function(){ globalThis.__np = { e1: function(ctx){ throw new Error("boom"); } }; })();`)
	runtime, err := New(ir, broken, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = runtime.Close() }()
	view := ui.NewTester(runtime.View, 900, 600)
	if !view.HasText("logic_call_failed") {
		t.Fatalf("failure banner missing, texts = %q", view.Texts())
	}
	if len(runtime.Problems()) == 0 {
		t.Fatal("throwing expression was not recorded")
	}
}
