//go:build windows

package ui

import (
	"math"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/gpu/d3d11"
	"github.com/egoist/mygo/internal/scene"
)

// BenchmarkOnboardingConicSweepGPU draws the onboarding selected card's
// scene at 1448×838, 1.5 device pixels a DIP, into a Direct3D 11 window that
// never shows: whole, as a frame that changed everything draws it, and in
// part, as a frame that only turned the border's conic angle draws it. GPU-ms
// is what the GPU spent, by its timestamps; ns/op is the CPU's part of the
// submission, the GPU's wait included. The card is the onboarding's: 366×222,
// radius 32, the 32.609 blur under its translucent fill, two accent shadows,
// and the 2px conic border a 14s turn moves.
func BenchmarkOnboardingConicSweepGPU(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	tt, conic := onboardingSweepBenchScene(b)
	s := &tt.rt.scene
	o, err := d3d11.NewOffscreen(int(s.Width), int(s.Height))
	if err != nil {
		b.Skip("no Direct3D 11:", err)
	}
	defer o.Release()
	// The first frame draws the whole scene and compiles the blur's shader.
	if _, err := o.Render(s); err != nil {
		b.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		partial bool
	}{{"whole", false}, {"part", true}} {
		b.Run(c.name, func(b *testing.B) {
			var gpu time.Duration
			for i := 0; b.Loop(); i++ {
				conic.Gradient[2] += float32(math.Pi / 180) // a degree a frame
				if c.partial {
					o.MarkShown()
				}
				d, err := o.Render(s)
				if err != nil {
					b.Fatal(err)
				}
				gpu += d
				if i == 0 {
					b.Logf("first frame: %s", o.FrameInfo())
				}
			}
			b.ReportMetric(gpu.Seconds()*1000/float64(b.N), "GPU-ms")
		})
	}
}

// onboardingSweepBenchScene builds the onboarding card's scene and returns
// the operation of its conic border, whose angle the benchmark turns.
func onboardingSweepBenchScene(b *testing.B) (*Tester, *scene.Op) {
	b.Helper()
	tt := NewTester(func(c *Context) {
		Box(c).Fill().Background(Hex("#151517"))
		Column(c).Fill().Center().Children(func() {
			card := Box(c).Width(366).Height(222).Radius(32).
				Background(RGBA(44, 44, 46, 0.8)).BackdropBlur(32.609).
				Shadow(8, 8, 24, 0, RGBA(57, 100, 254, 0.08)).
				Shadow(4, 4, 12, 0, RGBA(57, 100, 254, 0.04)).
				Border(2, Color{}).BorderConicGradient(ConicGradient{Stops: []GradientStop{
				{Hex("#3964fe"), 0}, {Hex("#3964fe"), 0.1875}, {Hex("#398efe"), 0.5178},
				{Hex("#6dccff"), 0.86252}, {Hex("#3964fe"), 1},
			}}).BorderConicSweep(14 * time.Second)
			card.Children(func() {
				Text(c, "Office & creation").FontSize(20).FixedLineHeight(28)
			})
		})
	}, 1448, 838)
	tt.SetScale(1.5)
	s := &tt.rt.scene
	for i := range s.Ops {
		if s.Ops[i].Paint == scene.PaintConic {
			return tt, &s.Ops[i]
		}
	}
	b.Fatal("the card's conic border painted no conic operation")
	return tt, nil
}
