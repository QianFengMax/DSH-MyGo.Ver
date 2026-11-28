package ui

import (
	"math"
	"testing"
	"time"
)

// TestLoopRatePacesAndPauses covers LoopRate: a loop that asks for frames at
// the rate it is given rather than at each refresh, asks for none while the
// window is inactive or hidden, and holds its start under reduced motion.
func TestLoopRatePacesAndPauses(t *testing.T) {
	var values []float32
	frames := 0
	tt := coreNewTesterWith(func(c *context) {
		frames++
		values = append(values, coreBox(c).LoopRate(30, "sweep", time.Second, Linear))
	}, 100, 100, TesterOptions{})
	if frames != 1 {
		t.Fatalf("the first frame built the view %d times, want one", frames)
	}
	if tt.FramePending() {
		t.Fatal("LoopRate asked for another frame at once, not at its rate")
	}
	if tt.h.afterAt.IsZero() {
		t.Fatal("LoopRate asked for no frame after its first tick")
	}

	frames = 0
	tt.Advance(250 * time.Millisecond)
	if frames < 6 || frames > 9 {
		t.Errorf("250 ms at 30 frames a second built %d frames, want about 7", frames)
	}
	tt.Frame()
	if got := values[len(values)-1]; math.Abs(float64(got)-0.25) > 0.001 {
		t.Errorf("after 250 ms of a 1s loop the value is %v, want 0.25", got)
	}
	if tt.FramePending() {
		t.Error("LoopRate asked for a frame at each refresh")
	}

	// An inactive window draws none: the value stands where its last frame
	// found it.
	tt.SetWindowActive(false)
	tt.Frame()
	frames = 0
	tt.Advance(500 * time.Millisecond)
	if frames != 0 {
		t.Errorf("an inactive window built %d frames, want none", frames)
	}

	// So does a hidden one, and showing it again resumes.
	tt.SetWindowActive(true)
	tt.SetWindowHidden(true)
	frames = 0
	tt.Advance(500 * time.Millisecond)
	if frames != 0 {
		t.Errorf("a hidden window built %d frames, want none", frames)
	}
	tt.SetWindowHidden(false)
	if frames == 0 {
		t.Error("showing the window did not resume the loop")
	}
}

// TestLoopRateReduceMotion checks that LoopRate holds its start and asks for
// no frames when the desktop asks for less motion.
func TestLoopRateReduceMotion(t *testing.T) {
	var values []float32
	frames := 0
	tt := coreNewTesterWith(func(c *context) {
		frames++
		values = append(values, coreBox(c).LoopRate(30, "sweep", time.Second, Linear))
	}, 100, 100, TesterOptions{Preferences: Preferences{ReduceMotion: true, TextScale: 1}})
	for _, v := range values {
		if v != 0 {
			t.Fatalf("under reduced motion LoopRate returned %v, want its start", v)
		}
	}
	if !tt.h.afterAt.IsZero() {
		t.Error("under reduced motion LoopRate asked for a frame")
	}
	frames = 0
	tt.Advance(time.Second)
	if frames != 0 {
		t.Errorf("under reduced motion %d frames came, want none", frames)
	}
}
