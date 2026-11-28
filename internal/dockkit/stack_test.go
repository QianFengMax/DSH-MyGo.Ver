package dockkit

import "testing"

// stackBounds is the viewport the stack tests place panels in.
var stackBounds = FloatBounds{Top: 0, Width: 1000, Height: 800}

func TestCascadeRect(t *testing.T) {
	cases := []struct {
		name  string
		index int
		want  FloatRect
	}{
		{"first panel at the origin", 0, FloatRect{X: 160, Y: 120, Width: 380, Height: 300}},
		{"second panel steps 24px", 1, FloatRect{X: 184, Y: 144, Width: 380, Height: 300}},
		{"third panel steps again", 2, FloatRect{X: 208, Y: 168, Width: 380, Height: 300}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CascadeRect(tc.index, FloatDefaultSize, stackBounds)
			if !got.Equal(tc.want) {
				t.Fatalf("CascadeRect(%d) = %+v, want %+v", tc.index, got, tc.want)
			}
		})
	}

	t.Run("a deep cascade is projected into the viewport", func(t *testing.T) {
		got := CascadeRect(100, FloatDefaultSize, stackBounds)
		assertWithin(t, got.Rect(), Rect{Width: stackBounds.Width, Height: stackBounds.Height}, "cascade")
		if got.X != stackBounds.Width-got.Width || got.Y != stackBounds.Height-got.Height {
			t.Fatalf("cascade = %+v, want the bottom-right limit", got)
		}
	})

	t.Run("a smaller viewport caps the panel", func(t *testing.T) {
		got := CascadeRect(0, FloatDefaultSize, FloatBounds{Top: 40, Width: 300, Height: 250})
		if got.Width != 300 || got.Height != 210 || got.Y != 40 {
			t.Fatalf("cascade = %+v, want the 300x210 region below the 40px floor", got)
		}
	})
}

func TestPlaceFloatCascade(t *testing.T) {
	existing := []FloatRect{FloatRectOf(CascadeRect(0, FloatDefaultSize, stackBounds).Rect())}
	got := PlaceFloat(1, existing, FloatDefaultSize, stackBounds, CascadePlacement)
	want := CascadeRect(1, FloatDefaultSize, stackBounds)
	if !got.Equal(want) {
		t.Fatalf("cascade policy = %+v, want the official %+v even though it overlaps", got, want)
	}
	if !got.Rect().Intersects(existing[0].Rect()) {
		t.Fatal("the official cascade is expected to overlap; the test asserts the documented behavior")
	}
}

func TestPlaceFloatAvoidOverlap(t *testing.T) {
	existing := make([]FloatRect, 0, 4)
	for index := 0; index < 4; index++ {
		placed := PlaceFloat(index, existing, FloatDefaultSize, stackBounds, AvoidOverlap)
		assertWithin(t, placed.Rect(), Rect{Width: stackBounds.Width, Height: stackBounds.Height}, "avoid-overlap panel")
		for i, other := range existing {
			if placed.Rect().Intersects(other.Rect()) {
				t.Fatalf("panel %d at %+v overlaps panel %d at %+v", index, placed, i, other)
			}
		}
		again := PlaceFloat(index, existing, FloatDefaultSize, stackBounds, AvoidOverlap)
		if !again.Equal(placed) {
			t.Fatalf("placement is not deterministic: %+v then %+v", placed, again)
		}
		existing = append(existing, placed)
	}

	t.Run("the first panel matches the cascade", func(t *testing.T) {
		got := PlaceFloat(0, nil, FloatDefaultSize, stackBounds, AvoidOverlap)
		want := CascadeRect(0, FloatDefaultSize, stackBounds)
		if !got.Equal(want) {
			t.Fatalf("first panel = %+v, want the cascade origin %+v", got, want)
		}
	})

	t.Run("a viewport without a free slot falls back to the cascade", func(t *testing.T) {
		full := []FloatRect{{X: 0, Y: 0, Width: 1000, Height: 800}}
		got := PlaceFloat(1, full, FloatDefaultSize, stackBounds, AvoidOverlap)
		want := CascadeRect(1, FloatDefaultSize, stackBounds)
		if !got.Equal(want) {
			t.Fatalf("got %+v, want the cascade fallback %+v", got, want)
		}
		assertWithin(t, got.Rect(), Rect{Width: stackBounds.Width, Height: stackBounds.Height}, "fallback")
	})

	t.Run("a panel wider than the viewport is capped", func(t *testing.T) {
		small := FloatBounds{Top: 20, Width: 300, Height: 300}
		got := PlaceFloat(0, nil, Size{Width: 600, Height: 600}, small, AvoidOverlap)
		if got.Width != 300 || got.Height != 280 || got.Y != 20 {
			t.Fatalf("got %+v, want the 300x280 region below the 20px floor", got)
		}
	})
}

func TestRaisePane(t *testing.T) {
	floats := []PaneID{"float1", "float2", "float3"}
	raised := RaisePane(floats, "float1")
	want := []PaneID{"float2", "float3", "float1"}
	if len(raised) != 3 || raised[0] != want[0] || raised[1] != want[1] || raised[2] != want[2] {
		t.Fatalf("RaisePane = %v, want %v", raised, want)
	}
	if floats[0] != "float1" {
		t.Fatalf("RaisePane mutated its input: %v", floats)
	}
	if got := RaisePane([]PaneID{"float1"}, "float2"); len(got) != 2 || got[1] != "float2" {
		t.Fatalf("raising an unlisted pane appends it, got %v", got)
	}
}

func TestFloatZ(t *testing.T) {
	if got := FloatZ(0, 2, false); got != 1 {
		t.Fatalf("bottom resting panel z = %d, want 1", got)
	}
	if got := FloatZ(1, 2, false); got != 2 {
		t.Fatalf("top resting panel z = %d, want 2", got)
	}
	if got := FloatZ(0, 2, true); got != 3 {
		t.Fatalf("a lifted panel z = %d, want count+1", got)
	}
}

func TestLayerConstants(t *testing.T) {
	if LayerDock != 10 || LayerFloat != 60 || LayerMenu != 70 || LayerDockFullscreen != 40 {
		t.Fatalf("layers = dock %d, fullscreen %d, float %d, menu %d; want 10/40/60/70 from the stylesheet",
			LayerDock, LayerDockFullscreen, LayerFloat, LayerMenu)
	}
	if LayerMenu <= LayerFloat {
		t.Fatal("a tab menu must sit above the floating panels")
	}
	if LayerFloat <= LayerDockFullscreen || LayerDockFullscreen <= LayerDock {
		t.Fatal("floats must sit above a fullscreen dock, which sits above the docked tree")
	}
}
