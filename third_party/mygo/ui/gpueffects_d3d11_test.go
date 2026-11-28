//go:build windows

package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/gpu/d3d11"
	"github.com/egoist/mygo/internal/scene"
)

// gpuEffectsHost is a frame's host without a screen, which keeps the scene
// it draws for the GPU to draw as well.
type gpuEffectsHost struct {
	*headless
	scene *scene.Scene
}

func (h *gpuEffectsHost) present(s *scene.Scene) { h.scene = s }

// gpuEffectsFrame builds view at w×h DIPs and returns the scene the
// renderer painted, and the CPU renderer's pixels of it.
func gpuEffectsFrame(t *testing.T, w, h int, view func(*Context)) (*scene.Scene, *image.RGBA) {
	t.Helper()
	host := &gpuEffectsHost{headless: &headless{w: float32(w), h: float32(h), scale: 1, hz: 60}}
	rt := newRuntime(func(c *context) { view(makeContext(c)) }, host)
	rt.clock = func() time.Time { return time.Unix(1000, 0) }
	rt.runFrame()
	if host.scene == nil {
		t.Fatal("no frame drawn")
	}
	host.img.Render(host.scene)
	return host.scene, host.image()
}

// gpuImage draws s with Direct3D 11 into a window that never shows and
// returns its pixels, or false if the machine has no Direct3D 11, which a
// test skips on.
func gpuImage(t *testing.T, s *scene.Scene) (*image.RGBA, bool) {
	t.Helper()
	pix, stride, err := d3d11.RenderOffscreen(s)
	if err != nil {
		t.Logf("no Direct3D 11, skipping the GPU half: %v", err)
		return nil, false
	}
	img := image.NewRGBA(image.Rect(0, 0, s.Width, s.Height))
	for y := range s.Height {
		row := pix[y*stride:]
		for x := range s.Width {
			// Premultiplied BGRA to RGBA.
			p := row[4*x:]
			img.SetRGBA(x, y, color.RGBA{R: p[2], G: p[1], B: p[0], A: p[3]})
		}
	}
	return img, true
}

// conicScene fills a 200×200 box with a red, green, blue, red conic
// gradient turned by angle.
func conicScene(angle float32) func(c *Context) {
	return func(c *Context) {
		Box(c).Fill().Size(200, 200).ConicGradient(ConicGradient{
			Stops: []GradientStop{{gRed, 0}, {gGreen, 0.25}, {gBlue, 0.5}, {gRed, 1}},
			Angle: angle,
		})
	}
}

// TestGPUAdapter reports which adapter Direct3D 11 draws with, so that the
// frame times and screenshots can say whether a GPU or WARP drew them.
func TestGPUAdapter(t *testing.T) {
	f, err := d3d11.NewFrames(8, 8)
	if err != nil {
		t.Skip("no Direct3D 11:", err)
	}
	defer f.Release()
	t.Logf("Direct3D 11 adapter: %q (software: %v)", f.Name(), f.Software())
}

// TestConicGradientGPU checks that Direct3D 11 computes a conic gradient
// as the CPU renderer does, its angle and the stops around the center
// included: the shader's atan2 and stops texture against raster's.
func TestConicGradientGPU(t *testing.T) {
	for _, c := range []struct {
		angle        float32
		top, right   [4]uint8
		bottom, left [4]uint8
	}{
		{0, [4]uint8{255, 0, 0, 255}, [4]uint8{0, 255, 0, 255}, [4]uint8{0, 0, 255, 255}, [4]uint8{128, 0, 128, 255}},
		{90, [4]uint8{128, 0, 128, 255}, [4]uint8{255, 0, 0, 255}, [4]uint8{0, 255, 0, 255}, [4]uint8{0, 0, 255, 255}},
		{180, [4]uint8{0, 0, 255, 255}, [4]uint8{128, 0, 128, 255}, [4]uint8{255, 0, 0, 255}, [4]uint8{0, 255, 0, 255}},
	} {
		s, cpu := gpuEffectsFrame(t, 200, 200, conicScene(c.angle))
		gpu, ok := gpuImage(t, s)
		if !ok {
			t.Skip("no Direct3D 11")
		}
		// 5 DIPs inside each edge, off the anti-aliased boundary.
		for _, p := range []struct {
			x, y int
			want [4]uint8
		}{{100, 5, c.top}, {195, 100, c.right}, {100, 195, c.bottom}, {5, 100, c.left}} {
			if got := rgba(gpu, p.x, p.y); !nearRGBA8(got, p.want, 24) {
				t.Errorf("angle %g at (%d, %d) = %v, want %v", c.angle, p.x, p.y, got, p.want)
			}
		}
		for _, p := range []struct{ x, y int }{{100, 5}, {150, 100}, {195, 100}, {100, 195}, {5, 100}, {40, 40}, {160, 160}} {
			if got, want := rgba(gpu, p.x, p.y), rgba(cpu, p.x, p.y); !nearRGBA8(got, want, 12) {
				t.Errorf("angle %g: Direct3D 11 at (%d, %d) = %v, the CPU renderer %v", c.angle, p.x, p.y, got, want)
			}
		}
	}
}

// TestBorderConicGradientGPU checks the conic border on the GPU: the
// border ring takes the gradient's colors, where a fill would show the
// backdrop.
func TestBorderConicGradientGPU(t *testing.T) {
	view := func(c *Context) {
		Box(c).Fill().Background(RGB(10, 12, 16)).Children(func() {
			Box(c).Absolute().Left(40).Top(40).Size(120, 80).Radius(16).
				Background(RGB(255, 255, 255)).
				Border(4, Color{}).
				BorderConicGradient(ConicGradient{
					Stops: []GradientStop{{gRed, 0}, {gGreen, 0.25}, {gBlue, 0.5}, {gRed, 1}},
				})
		})
	}
	s, cpu := gpuEffectsFrame(t, 200, 200, view)
	gpu, ok := gpuImage(t, s)
	if !ok {
		t.Skip("no Direct3D 11")
	}
	// The 4 DIP border's middle: the top is the first stop, the right a
	// quarter around.
	for _, p := range []struct {
		x, y int
		want [4]uint8
	}{{100, 41, [4]uint8{255, 0, 0, 255}}, {159, 80, [4]uint8{0, 255, 0, 255}}, {100, 118, [4]uint8{0, 0, 255, 255}}} {
		if got := rgba(gpu, p.x, p.y); !nearRGBA8(got, p.want, 30) {
			t.Errorf("the border at (%d, %d) = %v, want %v", p.x, p.y, got, p.want)
		}
		if got, want := rgba(gpu, p.x, p.y), rgba(cpu, p.x, p.y); !nearRGBA8(got, want, 12) {
			t.Errorf("Direct3D 11 at (%d, %d) = %v, the CPU renderer %v", p.x, p.y, got, want)
		}
	}
}

// TestBackdropBlurGPURadius checks the blur's radius on the GPU: farther
// from the backdrop's edge a larger sigma still mixes the white in, where
// a smaller one has died out, and both stay clipped to the element.
func TestBackdropBlurGPURadius(t *testing.T) {
	frame := func(sigma float32) (*image.RGBA, *image.RGBA, bool) {
		view := func(c *Context) {
			Box(c).Fill().Children(func() {
				Box(c).Absolute().Left(0).Top(0).Size(150, 200).Background(RGB(0, 0, 0))
				Box(c).Absolute().Left(150).Top(0).Size(150, 200).Background(RGB(255, 255, 255))
				Box(c).Absolute().Left(100).Top(40).Size(100, 100).BackdropBlur(sigma)
			})
		}
		s, cpu := gpuEffectsFrame(t, 300, 200, view)
		gpu, ok := gpuImage(t, s)
		return gpu, cpu, ok
	}
	small, smallCPU, ok := frame(8)
	if !ok {
		t.Skip("no Direct3D 11")
	}
	large, largeCPU, ok := frame(24)
	if !ok {
		t.Skip("no Direct3D 11")
	}
	// 20 DIPs left of the black/white edge at x=150: sigma 8's reach is 24
	// DIPs but its weight there is small, sigma 24's is not.
	const x, y = 130, 90
	if a, b := rgba(small, x, y), rgba(large, x, y); b[0] <= a[0]+10 {
		t.Errorf("at 20 DIPs from the edge sigma 8 = %v, sigma 24 = %v: the larger radius reached no farther", a, b)
	}
	for _, f := range []struct {
		name     string
		gpu, cpu *image.RGBA
	}{{"sigma 8", small, smallCPU}, {"sigma 24", large, largeCPU}} {
		for _, p := range []struct{ x, y int }{{130, 90}, {145, 90}, {160, 90}, {250, 90}} {
			if got, want := rgba(f.gpu, p.x, p.y), rgba(f.cpu, p.x, p.y); !nearRGBA8(got, want, 14) {
				t.Errorf("%s: Direct3D 11 at (%d, %d) = %v, the CPU renderer %v", f.name, p.x, p.y, got, want)
			}
		}
	}
	// Outside the element no blur paints: the boundary stays sharp.
	for _, p := range []struct{ x, y int }{{95, 90}, {205, 90}} {
		if got, want := rgba(large, p.x, p.y), rgba(small, p.x, p.y); got != want {
			t.Errorf("outside the element at (%d, %d): sigma 24 = %v, sigma 8 = %v", p.x, p.y, got, want)
		}
	}
}

// businessScene is a 1080p page: a striped, blocked backdrop with a
// 300×200 rounded card over it whose fill is translucent and whose border
// is a conic gradient turned by angle, blurred by radius. It is the
// example the report's frame times and screenshots use.
func businessScene(radius, angle float32) func(c *Context) {
	return func(c *Context) {
		Box(c).Fill().Background(RGB(13, 17, 24)).Children(func() {
			// Behind the card: a warm block, a cool block, and bands, so a
			// blur shows at the card's edges and inside it.
			Box(c).Absolute().Left(0).Top(0).Size(960, 1080).Background(RGB(224, 96, 60))
			Box(c).Absolute().Left(960).Top(0).Size(960, 1080).Background(RGB(40, 110, 214))
			for i := range 12 {
				Box(c).Absolute().Left(float32(i*160)).Top(float32(i%2)*740).Size(80, 340).
					Background(RGBA(255, 255, 255, 0.10))
			}
			Box(c).Absolute().Left(620).Top(250).Size(340, 340).Radius(170).
				Background(RGB(52, 196, 141))
			Box(c).Absolute().Left(1050).Top(700).Size(300, 300).Radius(150).
				Background(RGB(242, 201, 76))
			// A conic disc, the fill primitive on its own, in vivid colors
			// so that its angle shows.
			Box(c).Absolute().Left(150).Top(720).Size(220, 220).Radius(110).
				ConicGradient(ConicGradient{
					Stops: []GradientStop{
						{RGB(255, 64, 64), 0}, {RGB(64, 220, 120), 0.25},
						{RGB(64, 120, 255), 0.5}, {RGB(255, 64, 64), 0.75}, {RGB(255, 64, 64), 1},
					},
					Angle: angle,
				})
			Box(c).Absolute().Left(810).Top(440).Size(300, 200).Radius(24).
				BackdropBlur(radius).
				Background(RGBA(255, 255, 255, 0.26)).
				Border(2, Color{}).
				BorderConicGradient(ConicGradient{
					Stops: []GradientStop{
						{RGB(57, 100, 254), 0}, {RGB(109, 204, 255), 0.25},
						{RGB(139, 118, 246), 0.5}, {RGB(57, 100, 254), 0.75}, {RGB(57, 100, 254), 1},
					},
					Angle: angle,
				})
		})
	}
}

// gpuEffectsDir returns where the test writes its screenshots, or "" to
// write none: MYGO_GPU_EFFECTS_DIR, so that a plain `go test` leaves the
// tree untouched.
func gpuEffectsDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("MYGO_GPU_EFFECTS_DIR")
	if dir == "" {
		return ""
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// crop returns the pixels of img in r.
func crop(img *image.RGBA, r image.Rectangle) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := range r.Dy() {
		copy(out.Pix[y*out.Stride:(y+1)*out.Stride], img.Pix[(r.Min.Y+y)*img.Stride+r.Min.X*4:][:r.Dx()*4])
	}
	return out
}

// grid lays images out cols across, with a gap of the frame's dark color
// between them, for a contact sheet of the cards.
func grid(imgs []*image.RGBA, cols int) *image.RGBA {
	const gap = 8
	w, h := imgs[0].Rect.Dx(), imgs[0].Rect.Dy()
	rows := (len(imgs) + cols - 1) / cols
	out := image.NewRGBA(image.Rect(0, 0, cols*w+(cols+1)*gap, rows*h+(rows+1)*gap))
	for i := range out.Pix {
		if i%4 == 3 {
			out.Pix[i] = 255
		}
	}
	for i, img := range imgs {
		x0, y0 := gap+(i%cols)*(w+gap), gap+(i/cols)*(h+gap)
		for y := range h {
			copy(out.Pix[(y0+y)*out.Stride+x0*4:], img.Pix[y*img.Stride:][:w*4])
		}
	}
	return out
}

// saveEffectPNG writes img to dir/name, if dir is not "".
func saveEffectPNG(t *testing.T, dir, name string, img *image.RGBA) {
	t.Helper()
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// diffStats returns the mean absolute difference of the RGB channels of a
// and b over r, and the largest, in 8-bit steps.
func diffStats(a, b *image.RGBA, r image.Rectangle) (mean float64, max int) {
	var sum, n int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			pa := a.Pix[a.PixOffset(x, y):]
			pb := b.Pix[b.PixOffset(x, y):]
			for ch := range 3 {
				d := int(pa[ch]) - int(pb[ch])
				if d < 0 {
					d = -d
				}
				sum += d
				n++
				if d > max {
					max = d
				}
			}
		}
	}
	return float64(sum) / float64(n), max
}

// TestGPUEffectsBusinessCard draws the business scene at 1080p with
// Direct3D 11 for several backdrop blur radii and conic angles: it checks
// the card's blur and border on the GPU against the CPU renderer, and
// writes the frames and card crops to MYGO_GPU_EFFECTS_DIR.
func TestGPUEffectsBusinessCard(t *testing.T) {
	dir := gpuEffectsDir(t)
	card := image.Rect(800, 430, 1120, 650) // the card and 10 DIPs of context

	radiusFrame := func(radius float32) (*image.RGBA, *image.RGBA, bool) {
		s, cpu := gpuEffectsFrame(t, 1920, 1080, businessScene(radius, 0))
		gpu, ok := gpuImage(t, s)
		if !ok {
			return nil, nil, false
		}
		return gpu, cpu, true
	}

	sharp, sharpCPU, ok := radiusFrame(0)
	if !ok {
		t.Skip("no Direct3D 11")
	}
	cards := []*image.RGBA{crop(sharp, card)}
	for _, radius := range []float32{8, 24, 64} {
		gpu, cpu, ok := radiusFrame(radius)
		if !ok {
			t.Skip("no Direct3D 11")
		}
		// The card's interior over the warm and cool halves: the blur
		// mixes them at the boundary, where the sharp frame steps.
		for _, p := range []struct{ x, y int }{{900, 500}, {940, 540}, {980, 560}, {1080, 600}, {860, 480}} {
			if got, want := rgba(gpu, p.x, p.y), rgba(cpu, p.x, p.y); !nearRGBA8(got, want, 14) {
				t.Errorf("radius %g: Direct3D 11 at (%d, %d) = %v, the CPU renderer %v", radius, p.x, p.y, got, want)
			}
		}
		// A blur changes the card's interior: at the orange/blue boundary
		// the sharp card shows the step, the blurred one a mix of both.
		if got, want := rgba(gpu, 959, 540), rgba(sharp, 959, 540); got == want {
			t.Errorf("radius %g left the boundary at %v, as sharp as radius 0", radius, got)
		}
		saveEffectPNG(t, dir, "business-r"+formatRadius(radius)+"-gpu.png", gpu)
		saveEffectPNG(t, dir, "business-r"+formatRadius(radius)+"-card-gpu.png", crop(gpu, card))
		saveEffectPNG(t, dir, "business-r"+formatRadius(radius)+"-card-cpu.png", crop(cpu, card))
		cards = append(cards, crop(gpu, card))
		if radius == 24 {
			mean, max := diffStats(gpu, cpu, card)
			t.Logf("radius 24 over the card: GPU vs CPU mean %.2f/255, max %d/255", mean, max)
			if mean > 8 || max > 64 {
				t.Errorf("radius 24: GPU vs CPU mean %.2f/255, max %d/255, too far apart", mean, max)
			}
		}
	}
	saveEffectPNG(t, dir, "business-r0-gpu.png", sharp)
	saveEffectPNG(t, dir, "business-r0-card-gpu.png", crop(sharp, card))
	saveEffectPNG(t, dir, "business-r0-card-cpu.png", crop(sharpCPU, card))
	// The radii in a 2×2 sheet, sharp first: 0, 8, 24 and 64 DIPs.
	saveEffectPNG(t, dir, "radius-grid.png", grid(cards, 2))

	// The border turns: the top border's color moves with the angle.
	disc := image.Rect(140, 710, 390, 950)
	var top0 [4]uint8
	for i, angle := range []float32{0, 90, 180, 270} {
		s, cpu := gpuEffectsFrame(t, 1920, 1080, businessScene(24, angle))
		gpu, ok := gpuImage(t, s)
		if !ok {
			t.Skip("no Direct3D 11")
		}
		top := rgba(gpu, 960, 441)
		if got, want := top, rgba(cpu, 960, 441); !nearRGBA8(got, want, 14) {
			t.Errorf("angle %g: Direct3D 11's top border %v, the CPU renderer's %v", angle, got, want)
		}
		if i == 0 {
			top0 = top
		} else if angle == 180 && top == top0 {
			t.Errorf("the top border at 180° is %v, as at 0°: the angle moved nothing", top)
		}
		saveEffectPNG(t, dir, "conic-angle-"+formatRadius(angle)+"-card-gpu.png", crop(gpu, card))
		saveEffectPNG(t, dir, "conic-angle-"+formatRadius(angle)+"-disc-gpu.png", crop(gpu, disc))
	}
	// The disc is the conic fill alone, for the screenshots.
	s, _ := gpuEffectsFrame(t, 1920, 1080, businessScene(24, 45))
	if gpu, ok := gpuImage(t, s); ok {
		saveEffectPNG(t, dir, "conic-disc-gpu.png", crop(gpu, disc))
	}
}

// formatRadius writes radius without a trailing ".0".
func formatRadius(v float32) string { return fmt.Sprintf("%g", v) }
