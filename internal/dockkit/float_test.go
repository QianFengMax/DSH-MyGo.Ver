package dockkit

import (
	"math"
	"testing"
)

// The viewport and panel the official float-bounds spec uses
// (float-bounds.client.spec.ts:13-14).
var (
	testViewport = FloatBounds{Top: 0, Width: 1000, Height: 800}
	testPanel    = FloatRect{X: 100, Y: 80, Width: 300, Height: 200}
)

func TestLegalFloatRect(t *testing.T) {
	t.Run("a panel already inside is kept", func(t *testing.T) {
		got := LegalFloatRect(testPanel, testViewport)
		if !got.Equal(testPanel) {
			t.Fatalf("got %+v, want %+v", got, testPanel)
		}
	})

	edges := []struct {
		name string
		rect FloatRect
		want FloatRect
	}{
		{"left", FloatRect{X: -50, Y: 80, Width: 300, Height: 200}, FloatRect{X: 0, Y: 80, Width: 300, Height: 200}},
		{"right", FloatRect{X: 900, Y: 80, Width: 300, Height: 200}, FloatRect{X: 700, Y: 80, Width: 300, Height: 200}},
		{"top", FloatRect{X: 100, Y: -10, Width: 300, Height: 200}, FloatRect{X: 100, Y: 0, Width: 300, Height: 200}},
		{"bottom", FloatRect{X: 100, Y: 700, Width: 300, Height: 200}, FloatRect{X: 100, Y: 600, Width: 300, Height: 200}},
		{"corner", FloatRect{X: 2000, Y: -400, Width: 300, Height: 200}, FloatRect{X: 700, Y: 0, Width: 300, Height: 200}},
	}
	for _, tc := range edges {
		t.Run("moves a panel past the "+tc.name+" edge by the overflow only", func(t *testing.T) {
			got := LegalFloatRect(tc.rect, testViewport)
			if !got.Equal(tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}

	t.Run("honours the top floor that keeps the header below window chrome", func(t *testing.T) {
		got := LegalFloatRect(FloatRect{X: 100, Y: 10, Width: 300, Height: 200}, FloatBounds{Top: 60, Width: 1000, Height: 800})
		if got.Y != 60 {
			t.Fatalf("y = %v, want the 60px floor", got.Y)
		}
	})

	t.Run("draws an oversized panel at the viewport size", func(t *testing.T) {
		got := LegalFloatRect(FloatRect{X: 300, Y: 300, Width: 1200, Height: 900}, FloatBounds{Top: 20, Width: 1000, Height: 800})
		want := FloatRect{X: 0, Y: 20, Width: 1000, Height: 780}
		if !got.Equal(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("caps only the axis that does not fit", func(t *testing.T) {
		got := LegalFloatRect(FloatRect{X: 900, Y: 80, Width: 1200, Height: 200}, testViewport)
		want := FloatRect{X: 0, Y: 80, Width: 1000, Height: 200}
		if !got.Equal(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("is idempotent", func(t *testing.T) {
		for _, rect := range []FloatRect{
			{X: -500, Y: 2000, Width: 300, Height: 200},
			{X: 100, Y: 80, Width: 300, Height: 200},
			{X: 0, Y: 0, Width: 2000, Height: 2000},
		} {
			once := LegalFloatRect(rect, testViewport)
			twice := LegalFloatRect(once, testViewport)
			if !once.Equal(twice) {
				t.Fatalf("projection of %+v is not idempotent: %+v then %+v", rect, once, twice)
			}
		}
	})
}

func TestResistedRect(t *testing.T) {
	t.Run("is the desired rectangle while it is legal", func(t *testing.T) {
		got := ResistedRect(testPanel, testViewport)
		if !got.Equal(testPanel) {
			t.Fatalf("got %+v, want %+v", got, testPanel)
		}
	})

	cases := []struct {
		name     string
		overflow float64
		shown    float64
	}{
		{"small overflow", 10, 9.2308},
		{"40px", 40, 30},
		{"120px", 120, 60},
		{"400px", 400, 92.3077},
	}
	for _, tc := range cases {
		t.Run("draws "+tc.name+" of pointer overflow", func(t *testing.T) {
			right := ResistedRect(FloatRect{X: 700 + tc.overflow, Y: 80, Width: 300, Height: 200}, testViewport)
			approx(t, right.X-700, tc.shown, 1e-3)
			left := ResistedRect(FloatRect{X: -tc.overflow, Y: 80, Width: 300, Height: 200}, testViewport)
			approx(t, left.X, -tc.shown, 1e-3)
		})
	}

	t.Run("starts with slope 1 and never reaches the limit", func(t *testing.T) {
		previous := 0.0
		for overflow := 1.0; overflow <= 5000; overflow *= 2 {
			shown := ResistedRect(FloatRect{X: 100, Y: 600 + overflow, Width: 300, Height: 200}, testViewport).Y - 600
			if !(shown > previous) {
				t.Fatalf("overflow %v drew %v, not above %v", overflow, shown, previous)
			}
			if shown >= FloatResistance {
				t.Fatalf("overflow %v drew %v, at or past the %v limit", overflow, shown, FloatResistance)
			}
			previous = shown
		}
		approx(t, ResistedRect(FloatRect{X: 100, Y: 600.001, Width: 300, Height: 200}, testViewport).Y-600, 0.001, 1e-6)
	})

	t.Run("resists each axis independently", func(t *testing.T) {
		shown := ResistedRect(FloatRect{X: 820, Y: 80, Width: 300, Height: 200}, testViewport)
		if shown.Y != 80 {
			t.Fatalf("a legal axis moved to %v", shown.Y)
		}
		approx(t, shown.X, 760, 1e-9)
	})

	t.Run("draws at the legal size when the panel no longer fits", func(t *testing.T) {
		narrow := FloatBounds{Top: 0, Width: 500, Height: 800}
		got := ResistedRect(FloatRect{X: 60, Y: 80, Width: 700, Height: 200}, narrow)
		want := FloatRect{X: 40, Y: 80, Width: 500, Height: 200}
		if !got.Equal(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})
}

func TestUnresistedRect(t *testing.T) {
	t.Run("inverts the resistance", func(t *testing.T) {
		for _, desired := range []FloatRect{
			{X: 760, Y: 80, Width: 300, Height: 200},
			{X: -300, Y: 950, Width: 300, Height: 200},
			testPanel,
		} {
			drawn := ResistedRect(desired, testViewport)
			start := UnresistedRect(drawn, testViewport)
			approx(t, start.X, desired.X, 1e-6)
			approx(t, start.Y, desired.Y, 1e-6)
		}
	})

	t.Run("caps a displacement at the resistance limit", func(t *testing.T) {
		start := UnresistedRect(FloatRect{X: 700 + FloatResistance*2, Y: 80, Width: 300, Height: 200}, testViewport)
		if math.IsInf(start.X, 0) || math.IsNaN(start.X) {
			t.Fatalf("start.x = %v, want a finite inverse", start.X)
		}
		approx(t, start.X-700, FloatResistance*99, 1e-6)
	})

	t.Run("keeps the legal rectangle's size", func(t *testing.T) {
		start := UnresistedRect(FloatRect{X: 0, Y: 0, Width: 2000, Height: 2000}, testViewport)
		if start.Width != 1000 || start.Height != 800 {
			t.Fatalf("size = %vx%v, want the viewport's 1000x800", start.Width, start.Height)
		}
	})
}

func TestBoundedResize(t *testing.T) {
	t.Run("keeps the bottom-right corner inside the viewport", func(t *testing.T) {
		got := BoundedResize(FloatRect{X: 100, Y: 80, Width: 2000, Height: 2000}, testViewport, FloatMinSize)
		want := FloatRect{X: 100, Y: 80, Width: 900, Height: 720}
		if !got.Equal(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("never shrinks below the minimum size", func(t *testing.T) {
		got := BoundedResize(FloatRect{X: 950, Y: 780, Width: 400, Height: 400}, testViewport, FloatMinSize)
		want := FloatRect{X: 950, Y: 780, Width: FloatMinSize.Width, Height: FloatMinSize.Height}
		if !got.Equal(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("leaves a fitting size unchanged", func(t *testing.T) {
		got := BoundedResize(testPanel, testViewport, FloatMinSize)
		if !got.Equal(testPanel) {
			t.Fatalf("got %+v, want %+v", got, testPanel)
		}
	})
}

func TestMovedAndResizedRect(t *testing.T) {
	t.Run("moves without changing the size", func(t *testing.T) {
		got := MovedRect(testPanel, 25, -15)
		want := FloatRect{X: 125, Y: 65, Width: 300, Height: 200}
		if !got.Equal(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("resizes from the origin and honours the minimum", func(t *testing.T) {
		got := ResizedRect(testPanel, 40, 30, FloatMinSize)
		want := FloatRect{X: 100, Y: 80, Width: 340, Height: 230}
		if !got.Equal(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
		shrunk := ResizedRect(testPanel, -1000, -1000, FloatMinSize)
		if shrunk.Width != FloatMinSize.Width || shrunk.Height != FloatMinSize.Height {
			t.Fatalf("got %+v, want the minimum size", shrunk)
		}
	})
}

func TestFloatRectAt(t *testing.T) {
	dropped := FloatRectAt(400, 300, FloatDefaultSize)
	if dropped.Width != FloatDefaultSize.Width || dropped.Height != FloatDefaultSize.Height {
		t.Fatalf("size = %vx%v, want the default float size", dropped.Width, dropped.Height)
	}
	if dropped.X != 340 || dropped.Y != 286 {
		t.Fatalf("origin = (%v, %v), want (340, 286): the header sits under the drop point", dropped.X, dropped.Y)
	}
	near := FloatRectAt(5, 5, FloatDefaultSize)
	if near.X != 0 || near.Y != 0 {
		t.Fatalf("origin = (%v, %v), want (0, 0): the origin never goes negative", near.X, near.Y)
	}
}

func TestFloatGestureAndReach(t *testing.T) {
	start := FloatRect{X: 100, Y: 100, Width: 300, Height: 200}

	t.Run("a move follows the pointer travel", func(t *testing.T) {
		gesture := FloatGesture{Mode: GestureMove, OriginX: 200, OriginY: 200, Rect: start}
		got := DraggedRect(gesture, 230, 180)
		want := FloatRect{X: 130, Y: 80, Width: 300, Height: 200}
		if !got.Equal(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("a resize honours the minimum size", func(t *testing.T) {
		gesture := FloatGesture{Mode: GestureResize, OriginX: 200, OriginY: 200, Rect: start}
		got := DraggedRect(gesture, 0, 0)
		if got.Width != FloatMinSize.Width || got.Height != FloatMinSize.Height {
			t.Fatalf("got %+v, want the minimum size", got)
		}
	})

	t.Run("a move past an edge draws resisted and records legal", func(t *testing.T) {
		gesture := FloatGesture{Mode: GestureMove, OriginX: 0, OriginY: 0, Rect: start}
		drawn, legal := FloatReach(gesture, 2000, 100, testViewport, false)
		if legal.X != 700 {
			t.Fatalf("legal x = %v, want 700", legal.X)
		}
		if !(drawn.X > 700 && drawn.X < 700+FloatResistance) {
			t.Fatalf("drawn x = %v, want inside the resistance band past 700", drawn.X)
		}
	})

	t.Run("reduced motion draws the legal rectangle", func(t *testing.T) {
		gesture := FloatGesture{Mode: GestureMove, OriginX: 0, OriginY: 0, Rect: start}
		drawn, legal := FloatReach(gesture, 2000, 100, testViewport, true)
		if !drawn.Equal(legal) {
			t.Fatalf("drawn %+v differs from legal %+v under reduced motion", drawn, legal)
		}
	})

	t.Run("a resize stays inside the viewport and loses its lift", func(t *testing.T) {
		gesture := FloatGesture{Mode: GestureResize, OriginX: 0, OriginY: 0, Rect: start}
		drawn, legal := FloatReach(gesture, 2000, 2000, testViewport, false)
		if legal.Rect().Right() > testViewport.Width || legal.Rect().Bottom() > testViewport.Height {
			t.Fatalf("legal %+v escapes the viewport", legal)
		}
		// A resize keeps its origin, so the drawn rectangle may extend past the
		// edge while the release records the bounded one.
		if !(drawn.Width >= legal.Width) {
			t.Fatalf("drawn %+v is smaller than legal %+v", drawn, legal)
		}
	})
}
