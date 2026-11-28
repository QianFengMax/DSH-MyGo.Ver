package ui

import (
	"testing"
	"time"
)

// TestBorderConicSweepPaintsWithoutBuilding checks that a turning conic
// border is a paint-time animation: the view is built once, and the frames
// that follow paint the border again at its new angle without building the
// view.
func TestBorderConicSweepPaintsWithoutBuilding(t *testing.T) {
	builds := 0
	tt := NewTester(func(c *Context) {
		builds++
		Box(c).Size(100, 100).Background(RGB(255, 255, 255)).Border(8, Color{}).
			BorderConicGradient(ConicGradient{Stops: []GradientStop{{gRed, 0}, {gBlue, 0.5}, {gRed, 1}}}).
			BorderConicSweep(time.Second)
	}, 100, 100)
	// The Tester settles its first frames by building each one; the frames
	// a window draws after that are the ones this checks.
	builds = 0
	start := tt.Image()
	paints := tt.rt.paintFrames
	tt.Advance(250 * time.Millisecond)
	if builds != 0 {
		t.Errorf("the view was built %d times over 250 ms of the turn, want none", builds)
	}
	if got := tt.rt.paintFrames - paints; got < 3 {
		t.Errorf("%d frames painted the turning border over 250 ms, want about 5", got)
	}
	end := tt.Image()
	moved := 0
	for _, p := range [][2]int{{50, 3}, {96, 50}, {50, 96}, {3, 50}} {
		a, b := rgba(start, p[0], p[1]), rgba(end, p[0], p[1])
		d := max(absInt(int(a[0])-int(b[0])), absInt(int(a[1])-int(b[1])), absInt(int(a[2])-int(b[2])))
		if d > 10 {
			moved++
		}
	}
	if moved < 2 {
		t.Errorf("%d of 4 border points moved over a quarter of the turn, want the border turning", moved)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// TestBorderConicSweepPauses checks that an inactive or covered window, or
// one whose desktop asks for less motion, paints no frames for the turn.
func TestBorderConicSweepPauses(t *testing.T) {
	build := func(c *Context) {
		Box(c).Size(100, 100).Background(RGB(255, 255, 255)).Border(8, Color{}).
			BorderConicGradient(ConicGradient{Stops: []GradientStop{{gRed, 0}, {gBlue, 1}}}).
			BorderConicSweep(time.Second)
	}
	tt := NewTester(build, 100, 100)
	tt.SetWindowActive(false)
	paints := tt.rt.paintFrames
	tt.Advance(time.Second)
	if got := tt.rt.paintFrames - paints; got != 0 {
		t.Errorf("an inactive window painted %d frames of the turn, want none", got)
	}
	tt.SetWindowActive(true)
	tt.SetWindowHidden(true)
	paints = tt.rt.paintFrames
	tt.Advance(time.Second)
	if got := tt.rt.paintFrames - paints; got != 0 {
		t.Errorf("a hidden window painted %d frames of the turn, want none", got)
	}

	still := NewTesterWith(build, 100, 100, TesterOptions{Preferences: Preferences{ReduceMotion: true, TextScale: 1}})
	paints = still.rt.paintFrames
	still.Advance(time.Second)
	if got := still.rt.paintFrames - paints; got != 0 {
		t.Errorf("under reduced motion %d frames painted the turn, want none", got)
	}
}
