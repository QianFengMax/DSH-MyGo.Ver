//go:build windows

package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/gpu/d3d11"
	"github.com/egoist/mygo/internal/scene"
)

// TestBackdropBlurGPU checks that Direct3D 11 draws a backdrop blur as
// the CPU renderer does, its alpha included: what it reads of the frame
// before it, blurred, under the element.
func TestBackdropBlurGPU(t *testing.T) {
	var last *scene.Scene
	h := &blurBenchHost{headless: &headless{w: 180, h: 100, scale: 1, hz: 60},
		render: func(s *scene.Scene) { last = s }}
	rt := newRuntime(func(c *context) {
		view := func(c *Context) {
			c.SetTheme(&Theme{Background: Transparent})
			Box(c).Fill().Children(func() {
				Box(c).Absolute().Left(0).Top(0).Size(40, 40).Background(RGB(0, 0, 0))
				Box(c).Absolute().Left(40).Top(20).Size(100, 60).BackdropBlur(8)
			})
		}
		view(makeContext(c))
	}, h)
	rt.clock = func() time.Time { return time.Unix(1000, 0) }
	rt.runFrame()
	if last == nil {
		t.Fatal("no frame drawn")
	}
	pix, stride, err := d3d11.RenderOffscreen(last)
	if err != nil {
		t.Skip("no Direct3D 11:", err)
	}
	// The same scene in memory.
	h.img.Render(last)
	cpu := h.image()
	// Premultiplied BGRA.
	gpu := func(x, y int) [4]uint8 {
		p := pix[y*stride+4*x:]
		return [4]uint8{p[2], p[1], p[0], p[3]}
	}
	if got := rgba(cpu, 45, 25); got[3] < 20 || got[0] > 20 || got[1] > 20 || got[2] > 20 {
		t.Fatalf("the CPU renderer at (45, 25) drew %v, want the blurred black", got)
	}
	if got := rgba(cpu, 130, 40); got[3] != 0 {
		t.Fatalf("the CPU renderer over nothing drew %v, want transparent", got)
	}
	for _, p := range []struct{ x, y int }{{45, 25}, {60, 40}, {70, 55}, {130, 40}, {10, 10}} {
		if got, want := gpu(p.x, p.y), rgba(cpu, p.x, p.y); !nearRGBA8(got, want, 8) {
			t.Errorf("Direct3D 11 at (%d, %d) drew %v, the CPU renderer %v", p.x, p.y, got, want)
		}
	}
}
