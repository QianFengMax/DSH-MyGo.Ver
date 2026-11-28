package nativeplugin

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHTMLImageLoadsDataAndRetainsAspectRatio(t *testing.T) {
	const document = `{"version":0,"plugin":{"name":"image-consumer","entry":"logic.js","root":"image"},"components":{"body":{"render":"image","hooks":[]}},"nodes":{"image":{"kind":"element","tag":"img","props":{"src":{"expr":"e0"},"alt":"Original image","width":40}}}}`
	const logic = `globalThis.__np={e0:function(ctx){return ctx.props.source;}};`
	runtime := newHandRuntime(t, document, logic, Options{})
	address := `data:image/svg+xml,%3Csvg xmlns="http://www.w3.org/2000/svg" width="20" height="10"%3E%3Crect width="20" height="10" fill="red"/%3E%3C/svg%3E`
	view := ui.NewTester(func(c *ui.Context) { runtime.RenderComponent(c, "body", map[string]any{"source": address}) }, 100, 100)
	assertImage := func(want color.RGBA) {
		t.Helper()
		info, ok := view.Find("Original image")
		if !ok || info.W != 40 || info.H != 20 {
			t.Fatalf("image geometry = %+v, found=%v", info, ok)
		}
		actual := color.RGBAModel.Convert(view.Image().At(int(info.X+20), int(info.Y+10))).(color.RGBA)
		if actual != want {
			t.Fatalf("decoded image center = %v, want %v", actual, want)
		}
		if problems := runtime.ProblemsText(); problems != "" {
			t.Fatal(problems)
		}
	}
	assertImage(color.RGBA{R: 255, A: 255})
	address = `data:image/svg+xml,%3Csvg xmlns="http://www.w3.org/2000/svg" width="20" height="10"%3E%3Crect width="20" height="10" fill="blue"/%3E%3C/svg%3E`
	view.Frame()
	assertImage(color.RGBA{B: 255, A: 255})
}
