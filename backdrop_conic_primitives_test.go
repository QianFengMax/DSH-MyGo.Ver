package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

// cssPrimitiveScene draws what a selected onboarding card shows: a striped
// page behind a 240×160 card whose fill is translucent and whose 2 DIP
// border is a conic gradient, turned by angle. blur is the card's
// BackdropBlur, in DIPs.
func cssPrimitiveScene(angle, blur float32) func(c *ui.Context) {
	return func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.RGB(18, 22, 30)).Children(func() {
			for i := range 16 {
				ui.Box(c).Absolute().Left(float32(i*20)).Top(0).Size(10, 240).
					Background(ui.RGB(240, 160, 40))
			}
			ui.Box(c).Absolute().Left(40).Top(40).Size(240, 160).Radius(24).
				BackdropBlur(blur).
				Background(ui.RGBA(255, 255, 255, 0.25)).
				Border(2, ui.Color{}).
				BorderConicGradient(ui.ConicGradient{
					Stops: []ui.GradientStop{
						{Color: ui.RGB(255, 0, 0), At: 0},
						{Color: ui.RGB(0, 0, 255), At: 0.5},
						{Color: ui.RGB(255, 0, 0), At: 1},
					},
					Angle: angle,
				})
		})
	}
}

// cssPixel returns the rendered pixel at (x, y).
func cssPixel(img *image.RGBA, x, y int) [4]uint8 {
	p := img.Pix[img.PixOffset(x, y):]
	return [4]uint8{p[0], p[1], p[2], p[3]}
}

// TestEngineCSSBackdropBlur checks the native renderer's backdrop blur from
// the app's module: a card's translucent fill shows the page behind it
// blurred by BackdropBlur, where without the blur the page stays sharp.
func TestEngineCSSBackdropBlur(t *testing.T) {
	sharp := ui.Render(cssPrimitiveScene(0, 0), 320, 240, 1)
	blurred := ui.Render(cssPrimitiveScene(0, 24), 320, 240, 1)
	// (155, 120) is the dark page between two orange stripes: sharp, it is
	// the dark page under the 25% white fill; blurred, the stripes warm it.
	const x, y = 155, 120
	a, b := cssPixel(sharp, x, y), cssPixel(blurred, x, y)
	if a == b {
		t.Fatalf("BackdropBlur(24) left the card's interior at %v", b)
	}
	if int(b[0])-int(a[0]) < 8 || int(b[0]) <= int(b[2]) {
		t.Errorf("the blurred interior %v, want warmer than the sharp %v", b, a)
	}
	// Outside the card the blur paints nothing: the stripes stay sharp.
	if got, want := cssPixel(blurred, 200, 200), cssPixel(sharp, 200, 200); got != want {
		t.Errorf("below the card %v, want %v", got, want)
	}
}

// TestEngineCSSConicBorder checks the conic border turns frame by frame: the
// top of the 2 DIP border is the gradient's first stop, and setting the
// angle as the view rebuilds moves the stops around the card.
func TestEngineCSSConicBorder(t *testing.T) {
	// The card is at y=40 with a 2 DIP border: (160, 41) is its top border.
	atTop := func(angle float32) [4]uint8 {
		return cssPixel(ui.Render(cssPrimitiveScene(angle, 0), 320, 240, 1), 160, 41)
	}
	red, blue := atTop(0), atTop(180)
	if red[0] < 180 || red[2] > 80 {
		t.Errorf("the border's top at 0° %v, want red", red)
	}
	if blue[2] < 180 || blue[0] > 80 {
		t.Errorf("the border's top at 180° %v, want blue", blue)
	}
	// 6° a frame, as a flowing border turns: the color at the top moves
	// without a new element or a second gradient.
	for _, frame := range []float32{6, 12, 24} {
		if got := atTop(frame); got == red {
			t.Errorf("the border's top at %g° %v, want it turned from 0°'s %v", frame, got, red)
		}
	}
}
