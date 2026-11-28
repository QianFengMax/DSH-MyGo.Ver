package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The purpose cards' file-type glyphs, the sweeping border and the card fill are
// things a reader only sees: these tests measure them in the rendered window, at
// the numbers the official stylesheet states, because MyGo draws the surface
// itself and has no stylesheet to compare against.

// onboardingPixel returns the rendered pixel at a DIP.
func onboardingPixel(img *image.RGBA, x, y float32) color.RGBA {
	return img.RGBAAt(int(x), int(y))
}

// onboardingColorDistance is the largest channel difference between two pixels.
func onboardingColorDistance(a, b color.RGBA) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x) - int(y)
		}
		return int(y) - int(x)
	}
	return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B))
}

func onboardingNear(a, b color.RGBA, tolerance int) bool {
	return onboardingColorDistance(a, b) <= tolerance
}

// onboardingRGBA is a ui.Color as the rendered window's pixel values.
func onboardingRGBA(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

// TestOnboardingFileTypeArtwork checks the ten glyphs the purpose cards draw: each
// parses from the embedded release artwork, draws at the size the official
// FileTypeIcon uses (28px, OnboardingPurposeStep.tsx line 55), and leaves nothing
// of its SVG out.
func TestOnboardingFileTypeArtwork(t *testing.T) {
	kinds := append(append([]string{}, onboardingOfficeFileIcons[:]...), onboardingDevelopmentFileIcons[:]...)
	if len(kinds) != 10 {
		t.Fatalf("the two rows name %d kinds, want the official five and five", len(kinds))
	}
	for _, kind := range kinds {
		icon := onboardingFileIcon(kind)
		if icon == nil {
			t.Fatalf("%s: no artwork", kind)
		}
		if missing := icon.Unsupported(); len(missing) > 0 {
			t.Errorf("%s: MyGo leaves out %v", kind, missing)
		}
		width, height := icon.Size()
		if width != height || (width != 28 && width != 20) {
			t.Errorf("%s: artwork is %.0fx%.0f, want a square 28 or 20 viewBox", kind, width, height)
		}
	}
	// The office row is FileTypeIcon's document set and the development row its code
	// set, which the official component draws through two different glyph families.
	if !onboardingFileIconsAreCode(onboardingDevelopmentFileIcons[:]) {
		t.Error("the development row is not the code-file set")
	}
	if !onboardingFileIconsAreCode(onboardingOfficeFileIcons[:]) {
		t.Error("the office row is not the document set")
	}
}

// onboardingFileIconsAreCode reports whether every kind of a row resolves the way
// the official FileTypeIcon resolves it: the code set through CodeFileIcon, whose
// artwork is square 20x20, and the document set through a 28x28 FileGlyph.
func onboardingFileIconsAreCode(kinds []string) bool {
	for _, kind := range kinds {
		width, _ := onboardingFileIcon(kind).Size()
		code := kind == "typescript" || kind == "javascript" || kind == "sql" || kind == "python" || kind == "cpp"
		if code && width != 20 {
			return false
		}
		if !code && width != 28 {
			return false
		}
	}
	return true
}

// TestOnboardingPurposeCardFileIcons renders a selected office card and counts the
// five category colours in its 40px icon row: the row's glyphs at 28px with
// clamp(2px, 0.56vw, 8px) of space (DesktopOnboarding.module.css lines 212-217).
func TestOnboardingPurposeCardFileIcons(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingPurposeStep)
	a.onboardingPurpose = "office"
	view := newOnboardingTestView(t, a)
	card := onboardingButtonBounds(t, view, "办公与创作")
	img := view.Image()
	// The row: the card's 48.5px top padding inside, 32.5px from its left edge
	// (line 155), 172px wide at 1448px of window.
	left, top := card.X+32.5, card.Y+48.5
	width := float32(5*onboardingFileIconSize) + 4*onboardingFileIconsGap(1448)
	colors := map[string]color.RGBA{
		"word":  {R: 0x56, G: 0x86, B: 0xFE, A: 0xFF},
		"ppt":   {R: 0xF5, G: 0x9E, B: 0x0B, A: 0xFF},
		"excel": {R: 0x22, G: 0xC5, B: 0x5E, A: 0xFF},
		"pdf":   {R: 0xEC, G: 0x13, B: 0x13, A: 0xFF},
		"image": {R: 0x8B, G: 0x76, B: 0xF6, A: 0xFF},
	}
	counts := map[string]int{}
	for y := top; y < top+40; y++ {
		for x := left; x < left+width; x++ {
			pixel := onboardingPixel(img, x, y)
			for kind, want := range colors {
				if onboardingNear(pixel, want, 2) {
					counts[kind]++
				}
			}
		}
	}
	for kind := range colors {
		if counts[kind] < 25 {
			t.Errorf("%s: %d pixels of its category colour in the icon row, want the glyph drawn", kind, counts[kind])
		}
	}
	// The row leaves the card where it was: the icon swap does not change the box.
	if again := onboardingButtonBounds(t, view, "办公与创作"); again != card {
		t.Errorf("the selected card moved to %+v from %+v", again, card)
	}
}

// TestOnboardingCardGradients pins the per-card stop overrides: .officeCard is
// violet while the development purpose card keeps the blue default, and the three
// process cards are violet, blue and cyan (DesktopOnboarding.module.css lines
// 197-198).
func TestOnboardingCardGradients(t *testing.T) {
	cases := []struct {
		name string
		got  onboardingCardGradient
		want onboardingCardGradient
	}{
		{"purpose office", onboardingPurposeCardGradient("office"), onboardingCardViolet},
		{"purpose development", onboardingPurposeCardGradient("development"), onboardingCardBlue},
		{"process compact", onboardingProcessCardGradient("compact"), onboardingCardViolet},
		{"process standard", onboardingProcessCardGradient("standard"), onboardingCardBlue},
		{"process detailed", onboardingProcessCardGradient("detailed"), onboardingCardCyan},
	}
	for _, test := range cases {
		if test.got != test.want {
			t.Errorf("%s uses gradient %d, want %d", test.name, test.got, test.want)
		}
	}
}

// TestOnboardingCardBorderSweep covers .card::after: a 2px conic ring
// (DesktopOnboarding.module.css lines 178-209) that the borderSweep keyframe turns
// from 90deg to 450deg over 14s, linearly and forever (lines 196, 206-209). The
// surface reads that angle off the frame's clock with Element.LoopRate, so the ring
// moves frame by frame rather than standing at the keyframe's start, at 30 frames a
// second rather than at each refresh. The same
// branch paints the office card's violet stops, the development card's blue ones,
// and the violet, blue and cyan ones of the process cards, so both card pages are
// checked here.
func TestOnboardingCardBorderSweep(t *testing.T) {
	// The keyframe's angle: 90deg at the start, a quarter of the turn later, half,
	// three quarters, and a whole turn back at the start.
	for _, test := range []struct {
		progress float32
		angle    float32
	}{{0, 90}, {0.25, 180}, {0.5, 270}, {0.75, 360}, {1, 450}} {
		if got := onboardingBorderAngleAt(test.progress); got != test.angle {
			t.Errorf("at %v of the turn the angle is %g, want %g", test.progress, got, test.angle)
		}
	}
	if onboardingBorderSweepPeriod != 14*time.Second {
		t.Errorf("the turn takes %v, want borderSweep's 14s", onboardingBorderSweepPeriod)
	}

	cases := []struct {
		name  string
		step  int
		label string
		setup func(a *desktop)
	}{
		{"purpose", onboardingPurposeStep, "办公与创作", func(a *desktop) { a.onboardingPurpose = "office" }},
		{"process", onboardingProcessStep, "完整过程", func(a *desktop) { a.onboardingProcessMode = "detailed" }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			a := newOnboardingTestDesktop(t, test.step)
			test.setup(a)
			view := newOnboardingTestView(t, a)
			card := onboardingButtonBounds(t, view, test.label)
			fill := onboardingRGBA(a.onboardingPalette().cardFill.Over(a.onboardingPalette().background))
			start := view.Image()
			// The ring ends at 2px: 3px inside the card's edge is its flat fill again.
			if inside := onboardingPixel(start, card.X+3, card.Y+card.H/2); !onboardingNear(inside, fill, 2) {
				t.Errorf("3px inside the left edge is %v, want the card fill %v (a 2px ring)", inside, fill)
			}
			points := onboardingRingPoints(card)
			// A second on the clock is 360/14 = 25.7deg of the sweep.
			view.Advance(time.Second)
			view.Frame()
			after := view.Image()
			moved := 0
			for _, point := range points {
				if onboardingColorDistance(onboardingPixel(start, point[0], point[1]), onboardingPixel(after, point[0], point[1])) > 4 {
					moved++
				}
			}
			if moved < 3 {
				t.Errorf("%d of %d ring points moved over 1s of the 14s turn; want the sweep turning", moved, len(points))
			}
			// The card asks for its next frame at the sweep's own rate
			// (LoopRate's 30 fps), so a frame comes when its next tick is
			// due and moves the ring on; it is not asked for at each of the
			// display's refreshes, which is what keeps the turn cheap.
			past := view.Image()
			view.Advance(500 * time.Millisecond)
			view.Frame()
			again := view.Image()
			movedOn := 0
			for _, point := range points {
				if onboardingColorDistance(onboardingPixel(past, point[0], point[1]), onboardingPixel(again, point[0], point[1])) > 4 {
					movedOn++
				}
			}
			if movedOn < 3 {
				t.Errorf("%d of %d ring points moved over the next 500 ms of the 14s turn; want the sweep turning", movedOn, len(points))
			}
			// The ring keeps its width while it turns.
			if inside := onboardingPixel(after, card.X+3, card.Y+card.H/2); !onboardingNear(inside, fill, 2) {
				t.Errorf("after 1s, 3px inside the left edge is %v, want the card fill %v", inside, fill)
			}
			for _, point := range points[:4] {
				t.Logf("%s ring at %.0f,%.0f: 90deg %v, after 1s %v", test.name,
					point[0], point[1], onboardingPixel(start, point[0], point[1]), onboardingPixel(after, point[0], point[1]))
			}
		})
	}
}

// TestOnboardingCardBorderStillUnderReduceMotion covers the keyframe's media query:
// @media (prefers-reduced-motion: reduce) sets .selected::after's animation to none
// (DesktopOnboarding.module.css line 309), so the ring holds the @property's
// initial 90deg (line 203) and the window settles instead of drawing frames.
func TestOnboardingCardBorderStillUnderReduceMotion(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingPurposeStep)
	a.onboardingPurpose = "office"
	view := ui.NewTesterWith(a.view, onboardingTestWidth, onboardingTestHeight,
		ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	view.Frame()
	card := onboardingButtonBounds(t, view, "办公与创作")
	points := onboardingRingPoints(card)
	start := view.Image()
	view.Advance(time.Second)
	view.Frame()
	after := view.Image()
	for _, point := range points {
		if onboardingColorDistance(onboardingPixel(start, point[0], point[1]), onboardingPixel(after, point[0], point[1])) > 4 {
			t.Errorf("the ring moved at %.0f,%.0f under reduce motion: %v to %v",
				point[0], point[1], onboardingPixel(start, point[0], point[1]), onboardingPixel(after, point[0], point[1]))
		}
	}
	view.Frame()
	if view.FramePending() {
		t.Error("the surface still asks for frames under reduce motion; the window never settles")
	}
}

// TestOnboardingCardEffectsScreenshots writes the two card pages' selected cards as
// PNGs when DSH_MYGO_ONBOARDING_GPU_SHOTS names a directory: the two GPU primitives
// the surface draws are then visible beside the measured geometry — BorderConicGradient
// for the 2px turning sweep and BackdropBlur for the .card backdrop-filter of
// 32.609px — with a second frame of each card showing the sweep moved on. The
// renderer under ui.Tester is the software twin of the Direct3D 11 one, so these
// captures are deterministic; the window's own D3D11 output is captured beside them
// by .research/native-plugin/shots/capture-onboarding.mjs.
func TestOnboardingCardEffectsScreenshots(t *testing.T) {
	dir := os.Getenv("DSH_MYGO_ONBOARDING_GPU_SHOTS")
	if dir == "" {
		t.Skip("set DSH_MYGO_ONBOARDING_GPU_SHOTS to a directory to write the card captures")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create %s: %v", dir, err)
	}
	write := func(t *testing.T, name string, img image.Image) {
		t.Helper()
		path := filepath.Join(dir, name)
		file, err := os.Create(path)
		if err != nil {
			t.Fatalf("create %s: %v", path, err)
		}
		defer file.Close()
		if err := png.Encode(file, img); err != nil {
			t.Fatalf("encode %s: %v", path, err)
		}
		t.Logf("wrote %s", path)
	}
	cases := []struct {
		name  string
		theme string
		step  int
		label string
		setup func(a *desktop)
	}{
		{"purpose", "dark", onboardingPurposeStep, "办公与创作", func(a *desktop) { a.onboardingPurpose = "office" }},
		{"process", "dark", onboardingProcessStep, "完整过程", func(a *desktop) { a.onboardingProcessMode = "detailed" }},
		{"purpose-light", "light", onboardingPurposeStep, "代码与开发", func(a *desktop) { a.onboardingPurpose = "development" }},
	}
	for _, test := range cases {
		a := newOnboardingTestDesktop(t, test.step)
		a.settings.theme = test.theme
		test.setup(a)
		view := newOnboardingTestView(t, a)
		card := onboardingButtonBounds(t, view, test.label)
		write(t, "onboarding-gpu-render-"+test.name+".png", view.Image())
		// The card and 8px around it: the 2px ring, and the blurred backdrop that
		// reaches the translucent fill.
		crop := image.Rect(int(card.X)-8, int(card.Y)-8, int(card.X+card.W)+8, int(card.Y+card.H)+8)
		write(t, "onboarding-gpu-render-"+test.name+"-card.png", view.Image().SubImage(crop))
		view.Advance(2 * time.Second) // 51.4deg of the 14s turn
		view.Frame()
		write(t, "onboarding-gpu-render-"+test.name+"-card-2s.png", view.Image().SubImage(crop))
	}
}

// onboardingRingPoints samples the 2px ring of a selected card: sixteen points on
// its four edges, 0.5px and 1.5px inside the card's border box.
func onboardingRingPoints(card ui.Rect) [][2]float32 {
	points := make([][2]float32, 0, 16)
	for _, inset := range []float32{0.5, 1.5} {
		for step := 0; step < 4; step++ {
			eighth := float32(2*step+1) / 8
			points = append(points,
				[2]float32{card.X + card.W*eighth, card.Y + inset},
				[2]float32{card.X + card.W*eighth, card.Y + card.H - inset},
				[2]float32{card.X + inset, card.Y + card.H*eighth},
				[2]float32{card.X + card.W - inset, card.Y + card.H*eighth},
			)
		}
	}
	return points
}

// TestOnboardingCardBorderOnlyWhenSelected checks the ring's other state: the
// unselected cards keep the 0.5px border-l2 (line 177) while the selected one draws
// its own gradient, and each gradient kind keeps its own stops (line 197-198).
func TestOnboardingCardBorderOnlyWhenSelected(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingProcessStep)
	a.onboardingProcessMode = "detailed"
	view := newOnboardingTestView(t, a)
	img := view.Image()
	fill := onboardingRGBA(a.onboardingPalette().cardFill.Over(a.onboardingPalette().background))
	compact := onboardingButtonBounds(t, view, "聚焦结果")
	// 1px inside an unselected card's edge: the 0.5px border-l2 over the page, so a
	// near-page colour rather than a saturated gradient stop.
	edge := onboardingPixel(img, compact.X+1, compact.Y+compact.H/2)
	if onboardingColorDistance(edge, fill) > 12 {
		t.Errorf("unselected card edge is %v, close neither to the page nor to the fill %v", edge, fill)
	}
	detailed := onboardingButtonBounds(t, view, "完整过程")
	ring := onboardingPixel(img, detailed.X+1, detailed.Y+detailed.H/2)
	cyan := false
	for _, stop := range []color.RGBA{
		{R: 0x02, G: 0x93, B: 0xB4, A: 0xFF}, // --dsw-gradient-onboarding-cyan-stops
		{R: 0x2D, G: 0xC8, B: 0xEB, A: 0xFF},
		{R: 0xAF, G: 0xF0, B: 0xFF, A: 0xFF},
	} {
		if onboardingColorDistance(ring, stop) <= 70 {
			cyan = true
		}
	}
	if !cyan {
		t.Errorf("the selected card's edge is %v, want one of the cyan gradient's stops", ring)
	}
}

// TestOnboardingCardHoverRing covers .card:hover::after: an unselected card previews
// its gradient ring at 35% (DesktopOnboarding.module.css line 188) while keeping the
// hairline border-l4 (line 186).
func TestOnboardingCardHoverRing(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingProcessStep)
	view := newOnboardingTestView(t, a)
	compact := onboardingButtonBounds(t, view, "聚焦结果")
	atRest := onboardingPixel(view.Image(), compact.X+1, compact.Y+compact.H/2)
	view.Move(compact.X+compact.W/2, compact.Y+compact.H/2)
	view.Frame()
	hovered := onboardingPixel(view.Image(), compact.X+1, compact.Y+compact.H/2)
	if onboardingColorDistance(atRest, hovered) < 12 {
		t.Errorf("the hovered card's edge stayed %v, want the 35%% gradient ring over it", atRest)
	}
	// Away from the cards the ring is gone again.
	view.Move(20, 20)
	view.Frame()
	if again := onboardingPixel(view.Image(), compact.X+1, compact.Y+compact.H/2); onboardingColorDistance(again, atRest) > 12 {
		t.Errorf("the ring stayed after the pointer left: %v, want %v", again, atRest)
	}
}

// TestOnboardingConfirmationDismissal checks that the dialog closes without
// completing, as the Modal's onClose does on a backdrop click (OnboardingConfirmation
// .tsx line 23): the page behind keeps its step and nothing is recorded.
func TestOnboardingConfirmationDismissal(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingPurposeStep)
	view := newOnboardingTestView(t, a)
	recorded := a.readOnboardingProgress().Step
	view.Click("跳过")
	if got := a.onboardingConfirmation(); got != onboardingConfirmationSkip {
		t.Fatalf("confirmation = %q, want the skip dialog", got)
	}
	// A corner of the window is the backdrop, outside the 380px panel.
	view.ClickAt(24, 24)
	if got := a.onboardingConfirmation(); got != "" {
		t.Errorf("confirmation = %q after a backdrop click, want closed", got)
	}
	if a.onboardingStep != onboardingPurposeStep || a.welcomeDismissed {
		t.Errorf("the backdrop click changed the flow: step %d", a.onboardingStep)
	}
	if stored := a.readOnboardingProgress().Step; stored != recorded {
		t.Errorf("the backdrop click recorded step %q, want the unchanged %q", stored, recorded)
	}
}

// TestOnboardingCardBackdropBlur measures the card fill against its own
// definition: color-mix(in srgb, neutral 80%, transparent) over a backdrop-filter
// blur of 32.609px (DesktopOnboarding.module.css lines 158, 165), which the card
// draws with Element.BackdropBlur and a translucent fill.
//
// The blur's input on the card pages is the page: nothing but the surface's one
// colour sits behind a card, because the illustrations belong to the pages without
// cards. The test proves that on the rendered window — the backdrop beside the cards
// has no variance, so a Gaussian blur of any radius returns the same colour — and
// then checks the card's interior against the 80% fill composited over that blurred
// backdrop, within one 8-bit step. A blurred Gaussian of one colour is that colour,
// which is why the flat backdrop is the honest input here; the primitive itself is
// covered on a striped scene in backdrop_conic_primitives_test.go.
func TestOnboardingCardBackdropBlur(t *testing.T) {
	a := newOnboardingTestDesktop(t, onboardingPurposeStep)
	view := newOnboardingTestView(t, a)
	img := view.Image()
	palette := a.onboardingPalette()
	// The backdrop: a band of the page beside the cards, wide enough for a 32.609px
	// blur to reach the page colour at every pixel of it.
	mean, deviation := onboardingRegionStats(img, 40, 120, onboardingTestWidth-40, 200)
	if deviation != 0 {
		t.Fatalf("the backdrop beside the cards has variance %d, want the one page colour", deviation)
	}
	blurred := onboardingBoxBlurApproximation(img, image.Rect(40, 120, onboardingTestWidth-40, 200), onboardingCardBlurRadius)
	blurredMean, blurredDeviation := onboardingRegionStats(blurred, 40, 120, onboardingTestWidth-40, 200)
	if blurredDeviation != 0 || blurredMean != mean {
		t.Errorf("blurring the uniform backdrop changed it: %v/%d to %v/%d",
			mean, deviation, blurredMean, blurredDeviation)
	}
	// The composite the blur produces, and the card's own pixel.
	want := onboardingRGBA(palette.cardFill.Over(ui.RGB(mean.R, mean.G, mean.B)))
	office := onboardingButtonBounds(t, view, "办公与创作")
	// The far bottom-right of the card is its 64.5px padding, clear of text.
	got := onboardingPixel(img, office.X+office.W-20, office.Y+office.H-20)
	if onboardingColorDistance(got, want) > 1 {
		t.Errorf("card interior = %v, want %v: the 80%% fill over the blurred backdrop", got, want)
	}
	// The fill is translucent, so the backdrop reaches it: the card is not painted
	// with the layer's neutral.
	if opaque := onboardingRGBA(ui.RGBA(44, 44, 46, 1)); onboardingColorDistance(got, opaque) == 0 {
		t.Error("the card interior is the opaque neutral, so no backdrop reaches the fill")
	}
}

// onboardingBoxBlurApproximation applies three box blurs whose widths approximate a
// Gaussian of the given standard deviation, the usual three-pass approximation:
// CSS's blur(r) is a Gaussian with a standard deviation of r.
func onboardingBoxBlurApproximation(img *image.RGBA, region image.Rectangle, sigma float32) *image.RGBA {
	if sigma <= 0 {
		return img
	}
	out := img
	for pass := 1; pass <= 3; pass++ {
		diameter := int(math.Floor(2*float64(sigma)*0.57735*float64(pass) + 1))
		if diameter%2 == 0 {
			diameter++
		}
		out = onboardingBoxPass(out, region, diameter/2)
	}
	return out
}

// onboardingBoxPass averages every pixel of a region over the box's radius and
// writes it back: one separable pass of a box blur.
func onboardingBoxPass(img *image.RGBA, region image.Rectangle, radius int) *image.RGBA {
	bounds := region.Intersect(img.Bounds())
	out := image.NewRGBA(img.Bounds())
	copy(out.Pix, img.Pix)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var sumR, sumG, sumB, n int
			for dy := -radius; dy <= radius; dy++ {
				for dx := -radius; dx <= radius; dx++ {
					sx, sy := x+dx, y+dy
					if sx < bounds.Min.X || sx >= bounds.Max.X || sy < bounds.Min.Y || sy >= bounds.Max.Y {
						continue
					}
					pixel := img.RGBAAt(sx, sy)
					sumR += int(pixel.R)
					sumG += int(pixel.G)
					sumB += int(pixel.B)
					n++
				}
			}
			out.SetRGBA(x, y, color.RGBA{R: uint8(sumR / n), G: uint8(sumG / n), B: uint8(sumB / n), A: 0xFF})
		}
	}
	return out
}

// onboardingRegionStats returns the mean pixel and the largest channel deviation
// from it over a rectangle of a rendered window.
func onboardingRegionStats(img *image.RGBA, left, top, right, bottom int) (color.RGBA, int) {
	bounds := image.Rect(left, top, right, bottom).Intersect(img.Bounds())
	var sumR, sumG, sumB, n int
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := img.RGBAAt(x, y)
			sumR += int(pixel.R)
			sumG += int(pixel.G)
			sumB += int(pixel.B)
			n++
		}
	}
	if n == 0 {
		return color.RGBA{}, 0
	}
	mean := color.RGBA{R: uint8(sumR / n), G: uint8(sumG / n), B: uint8(sumB / n), A: 0xFF}
	deviation := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			deviation = max(deviation, onboardingColorDistance(img.RGBAAt(x, y), mean))
		}
	}
	return mean, deviation
}

// TestOnboardingEnglishCopyAndArtwork covers the release's second locale: the
// English dictionary (locales/onboarding.ts onboardingEn) drives the copy, the
// unsuffixed artwork replaces the "-zh" pair (OnboardingWelcomeStep.tsx line 25),
// and the English page draws its copy in the brand family (lines 50-57).
func TestOnboardingEnglishCopyAndArtwork(t *testing.T) {
	for _, key := range []string{"onboardingWelcome", "onboardingStart", "onboardingIntroduction",
		"onboardingSkipTitle", "onboardingNoCreditTitle", "onboardingEnter", "onboardingGoTopUp"} {
		if onboardingZh[key] == "" || onboardingEn[key] == "" {
			t.Errorf("%s is missing from a dictionary", key)
		}
	}
	if len(onboardingZh) != len(onboardingEn) {
		t.Errorf("the dictionaries differ in size: %d and %d", len(onboardingZh), len(onboardingEn))
	}
	// Both localized sets decode: the English pair has no suffix, the Chinese pair
	// keeps "-zh" (OnboardingCreditStep.tsx line 24).
	for _, name := range []string{"onboarding-welcome", "onboarding-welcome-zh",
		"onboarding-recharge", "onboarding-recharge-zh"} {
		if source := onboardingImage(name); source == nil {
			t.Errorf("%s did not decode", name)
		}
	}

	// The window renders the English copy, and the same page in Chinese renders the
	// Chinese copy: the copy follows ui.Context's locale, which the desktop keeps in
	// step with its stored preference through mygo.App.SetLocale
	// (official_settings.go's applyClientPreferences). The tester sets the same value
	// through Tester.SetLocale, because no window is open in a test.
	english := newOnboardingTestDesktop(t, onboardingWelcomeStep)
	english.settings.locale = "en"
	englishView := newOnboardingTestView(t, english)
	englishView.SetLocale("en")
	englishView.Frame()
	if _, ok := englishView.AccessByRole(ui.RoleButton, "Get started"); !ok {
		t.Error("the English page shows no English start action")
	}
	if englishView.HasText("开始设置") {
		t.Error("the English page still shows the Chinese start action")
	}
	chinese := newOnboardingTestDesktop(t, onboardingWelcomeStep)
	chinese.settings.locale = "zh-CN"
	chineseView := newOnboardingTestView(t, chinese)
	chineseView.SetLocale("zh-CN")
	chineseView.Frame()
	if _, ok := chineseView.AccessByRole(ui.RoleButton, "开始设置"); !ok {
		t.Error("the Chinese page shows no Chinese start action")
	}
	// The two windows differ in their illustration, not just their copy.
	diff := 0
	englishImage, chineseImage := englishView.Image(), chineseView.Image()
	for y := 100; y < 500; y += 4 {
		for x := 700; x < 1400; x += 4 {
			if onboardingColorDistance(englishImage.RGBAAt(x, y), chineseImage.RGBAAt(x, y)) > 8 {
				diff++
			}
		}
	}
	if diff < 200 {
		t.Errorf("the English and Chinese welcome pages differ in %d sampled pixels, want two artworks", diff)
	}
}
