package ui

import (
	"image"
	"testing"
)

// backdropScene paints a black backdrop ending at x=60, and a 100×100 box
// 10 DIPs right of it, blurred by blur, with no background of its own.
func backdropScene(blur float32) func(c *Context) {
	return func(c *Context) {
		Box(c).Fill().Children(func() {
			Box(c).Absolute().Left(0).Top(0).Size(60, 120).Background(RGB(0, 0, 0))
			Box(c).Absolute().Left(70).Top(10).Size(100, 100).BackdropBlur(blur)
		})
	}
}

// A backdrop blur blurs what is behind the element, under its box and
// Radius, by a Gaussian of its sigma in DIPs, as CSS's backdrop-filter:
// blur() does.
func TestBackdropBlur(t *testing.T) {
	sharp := Render(backdropScene(0), 200, 120, 1)
	blurred := Render(backdropScene(8), 200, 120, 1)
	// 12 DIPs from the black edge, the blur lightens the backdrop's dark
	// side: the black is not there, and the white is darkened.
	if got, want := rgba(blurred, 72, 60), rgba(sharp, 72, 60); got[0] >= 250 || got[0] > want[0] {
		t.Errorf("12 DIPs from the edge %v, want darker than %v", got, want)
	}
	// Its reach is 3 sigma: 24 DIPs, so 75 DIPs inside the box nothing of
	// the edge shows.
	if got, want := rgba(blurred, 160, 60), rgba(sharp, 160, 60); got != want {
		t.Errorf("75 DIPs from the edge %v, want %v", got, want)
	}
	// The blur is clipped to the element's box.
	if got, want := rgba(blurred, 72, 115), rgba(sharp, 72, 115); got != want {
		t.Errorf("below the box %v, want %v", got, want)
	}
	// A larger sigma reaches further: at 12 DIPs it darkens more.
	more := Render(backdropScene(24), 200, 120, 1)
	if got, less := rgba(more, 72, 60), rgba(blurred, 72, 60); got[0]+10 >= less[0] {
		t.Errorf("sigma 24 at 12 DIPs %v, want darker than sigma 8's %v", got, less)
	}
	// The sigma is in DIPs: twice the scale, twice the pixels.
	scaled := Render(backdropScene(8), 400, 240, 2)
	if got, want := rgba(scaled, 144, 120), rgba(blurred, 72, 60); !nearRGBA8(got, want, 8) {
		t.Errorf("at scale 2 %v, want %v", got, want)
	}
}

// A backdrop blur is painted under the element's background, so a
// background painted whole hides it, and a translucent one shows it
// through.
func TestBackdropBlurUnderBackground(t *testing.T) {
	blurred := Render(backdropScene(8), 200, 120, 1)
	withBackground := func(bg Color) *image.RGBA {
		return Render(func(c *Context) {
			Box(c).Fill().Children(func() {
				Box(c).Absolute().Left(0).Top(0).Size(60, 120).Background(RGB(0, 0, 0))
				Box(c).Absolute().Left(70).Top(10).Size(100, 100).BackdropBlur(8).Background(bg)
			})
		}, 200, 120, 1)
	}
	if got := rgba(withBackground(RGB(255, 255, 255)), 72, 60); got != [4]uint8{255, 255, 255, 255} {
		t.Errorf("under an opaque background %v, want white", got)
	}
	through := rgba(withBackground(RGBA(255, 255, 255, 0.5)), 72, 60)
	if through[0] <= rgba(blurred, 72, 60)[0] || through[0] >= 255 {
		t.Errorf("under a translucent background %v, want between the blur %v and white", through, rgba(blurred, 72, 60))
	}
}

// A backdrop blur draws the backdrop's alpha: over what nothing painted,
// it stays transparent, and over something painted it shows.
func TestBackdropBlurTransparent(t *testing.T) {
	img := Render(func(c *Context) {
		c.SetTheme(&Theme{Background: Transparent})
		Box(c).Fill().Children(func() {
			Box(c).Absolute().Left(0).Top(0).Size(40, 40).Background(RGB(0, 0, 0))
			Box(c).Absolute().Left(40).Top(20).Size(100, 60).BackdropBlur(8)
		})
	}, 180, 100, 1)
	// 5 DIPs from the black square's edge, inside the box: the blur of its
	// alpha shows, black and not quite opaque.
	if got := rgba(img, 45, 25); got[3] < 20 || got[0] > 20 || got[1] > 20 || got[2] > 20 {
		t.Errorf("5 DIPs from the black square %v, want the blurred alpha", got)
	}
	// Past the blur's reach, over nothing: transparent, not black.
	if got := rgba(img, 130, 40); got[3] != 0 {
		t.Errorf("over nothing %v, want transparent", got)
	}
}

// A backdrop blur is clipped to the element's Radius: its corners show
// what is behind sharp.
func TestBackdropBlurRadius(t *testing.T) {
	img := Render(func(c *Context) {
		Box(c).Fill().Children(func() {
			// A black backdrop up to x=71, white after, under the corner
			// of the 30 DIP-radius box.
			Box(c).Absolute().Left(0).Top(0).Size(71, 120).Background(RGB(0, 0, 0))
			Box(c).Absolute().Left(70).Top(10).Size(100, 100).Radius(30).BackdropBlur(8)
		})
	}, 200, 120, 1)
	// 2 DIPs inside the box's corner, outside its rounded shape: the
	// backdrop is white there, and not blurred.
	if got := rgba(img, 71, 11); got[0] < 250 {
		t.Errorf("outside the rounded corner %v, want the backdrop's white", got)
	}
	// On the left edge's flat part, near the black: blurred, so gray.
	if got := rgba(img, 72, 40); got[0] < 40 || got[0] > 240 {
		t.Errorf("inside the box near the black %v, want a mix", got)
	}
}

// A backdrop blur follows what is painted behind it from frame to frame:
// the layer the renderers redraw covers the blur's backdrop too.
func TestBackdropBlurFollowsTheBackdrop(t *testing.T) {
	dark := false
	tt := NewTester(func(c *Context) {
		Box(c).Fill().Children(func() {
			backdrop := RGB(255, 255, 255)
			if dark {
				backdrop = RGB(0, 0, 0)
			}
			Box(c).Absolute().Left(0).Top(0).Size(100, 100).Background(backdrop)
			Box(c).Absolute().Left(60).Top(10).Size(100, 100).BackdropBlur(8)
		})
	}, 200, 120)
	// (95, 60) is 5 DIPs from the backdrop's edge, inside the box: the
	// blur of the white edge, then of the black one.
	if got := rgba(tt.Image(), 95, 60)[0]; got < 200 {
		t.Errorf("over the white backdrop %d, want nearly white", got)
	}
	dark = true
	tt.Frame()
	if got := rgba(tt.Image(), 95, 60)[0]; got > 100 {
		t.Errorf("over the black backdrop %d, want dark: the blur did not follow", got)
	}
}

// A backdrop blur takes the pointer as the element would: it changes what
// shows, not what the element is.
func TestBackdropBlurHitTesting(t *testing.T) {
	clicked := false
	tt := NewTester(func(c *Context) {
		Box(c).Fill().Background(RGB(255, 255, 255)).Children(func() {
			b := Box(c).Absolute().Left(20).Top(20).Size(60, 60).BackdropBlur(12).Label("Blurred")
			if b.Clicked() {
				clicked = true
			}
		})
	}, 100, 100)
	if err := tt.Click("Blurred"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Error("the blurred element took no click")
	}
}

// A backdrop blur of 0 draws nothing, as an element without one.
func TestBackdropBlurZero(t *testing.T) {
	with := Render(func(c *Context) {
		Box(c).Fill().Children(func() {
			Box(c).Absolute().Left(0).Top(0).Size(100, 100).Background(RGB(0, 0, 0))
			Box(c).Absolute().Left(20).Top(20).Size(60, 60).BackdropBlur(0)
		})
	}, 100, 100, 1)
	without := Render(func(c *Context) {
		Box(c).Fill().Children(func() {
			Box(c).Absolute().Left(0).Top(0).Size(100, 100).Background(RGB(0, 0, 0))
			Box(c).Absolute().Left(20).Top(20).Size(60, 60)
		})
	}, 100, 100, 1)
	if string(with.Pix) != string(without.Pix) {
		t.Error("BackdropBlur(0) painted")
	}
}
