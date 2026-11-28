package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/scene"
)

// The backdrop blur's measurements: a 1080p window with a striped
// backdrop, and a 300×200 DIP card over it whose 2 DIP conic border
// turns every frame, as a card's flowing border does, so that the card
// and the backdrop under it are painted each frame. The card blurs what
// is behind it, or, with a sigma of 0, does not: the difference between
// a frame and sigma 0's is what the backdrop blur costs.
const (
	blurBenchW, blurBenchH = 1920, 1080
	blurCardW, blurCardH   = 300, 200
)

// blurStops is the card's border, four colors around it.
var blurStops = []GradientStop{
	{RGB(57, 100, 254), 0}, {RGB(109, 204, 255), .25}, {RGB(139, 118, 246), .5}, {RGB(57, 100, 254), .75}, {RGB(57, 100, 254), 1},
}

// blurBenchView returns a stress scene's view and step drawing the
// backdrop and the card, whose border turns by 6° a frame.
func blurBenchView(sigma float32) func() (func(c *Context), func()) {
	return func() (func(c *Context), func()) {
		frame := 0
		view := func(c *Context) {
			Box(c).Fill().Background(RGB(18, 22, 30)).Children(func() {
				for i := range 40 {
					Box(c).Absolute().Left(float32(i*48)).Top(0).Size(24, blurBenchH).
						Background(RGB(210, 96, 64))
				}
				for i := range 20 {
					Box(c).Absolute().Left(0).Top(float32(i*54)).Size(blurBenchW, 27).
						Background(RGBA(255, 255, 255, 0.04))
				}
				card := Box(c).Absolute().Left(800).Top(400).Size(blurCardW, blurCardH).Radius(24).
					Background(RGBA(255, 255, 255, 0.35)).Border(2, Color{}).
					BorderConicGradient(ConicGradient{Stops: blurStops, Angle: float32(frame * 6 % 360)})
				if sigma > 0 {
					card.BackdropBlur(sigma)
				}
			})
		}
		return view, func() { frame++ }
	}
}

// blurBenchHost is a window's host without a screen: it hands each
// frame's scene to render if set, or draws it with the software renderer
// as a Tester's host does.
type blurBenchHost struct {
	*headless
	render func(*scene.Scene)
}

func (h *blurBenchHost) present(s *scene.Scene) {
	if h.render != nil {
		h.render(s)
		return
	}
	h.headless.present(s)
}

// newBlurBenchFrames runs the frames of the blur's scene, handing each to
// render if set, or drawing it in memory otherwise.
func newBlurBenchFrames(sigma float32, render func(*scene.Scene)) *stressFrames {
	view, step := blurBenchView(sigma)()
	h := &blurBenchHost{headless: &headless{w: blurBenchW, h: blurBenchH, scale: 1, hz: 60}, render: render}
	f := &stressFrames{step: step, now: time.Unix(1000, 0)}
	f.rt = newRuntime(func(c *context) { view(makeContext(c)) }, h)
	f.rt.clock = func() time.Time { return f.now }
	// The first frames lay out and cache what the next ones reuse.
	for range 3 {
		f.next()
	}
	return f
}

// BenchmarkBackdropBlurFrame builds, lays out, paints and rasterizes the
// frames at 1080p, with the card blurring or not: the difference between
// a sigma's frame and sigma 0's is what the backdrop blur costs on the
// CPU, its capture and Gaussian included.
func BenchmarkBackdropBlurFrame(b *testing.B) {
	for _, sigma := range []float32{0, 4, 8, 16, 24, 32, 48, 64} {
		b.Run(fmt.Sprintf("sigma%g", sigma), func(b *testing.B) {
			f := newBlurBenchFrames(sigma, nil)
			b.ReportAllocs()
			for b.Loop() {
				f.next()
			}
		})
	}
}
