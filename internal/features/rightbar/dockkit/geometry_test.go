package dockkit

import (
	"math"
	"testing"
)

// approx compares two floats with the tolerance the official vitest
// assertions use (toBeCloseTo with 3 to 6 digits).
func approx(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("got %v, want %v (tolerance %v)", got, want, tolerance)
	}
}

func TestContainsPoint(t *testing.T) {
	pane := Rect{X: 100, Y: 200, Width: 400, Height: 300}
	cases := []struct {
		name    string
		x, y    float64
		contain bool
	}{
		{"top-left corner", 100, 200, true},
		{"bottom-right corner", 500, 500, true},
		{"inside", 300, 350, true},
		{"left of the rectangle", 99, 350, false},
		{"below the rectangle", 300, 501, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pane.Contains(tc.x, tc.y); got != tc.contain {
				t.Fatalf("Contains(%v, %v) = %v, want %v", tc.x, tc.y, got, tc.contain)
			}
		})
	}
}

func TestZoneAt(t *testing.T) {
	cases := []struct {
		name string
		x, y float64
		want DockZone
	}{
		{"centre", 0.5, 0.5, ZoneCenter},
		{"left band", 0.1, 0.5, ZoneLeft},
		{"right band", 0.9, 0.5, ZoneRight},
		{"top band", 0.5, 0.1, ZoneTop},
		{"bottom band", 0.5, 0.9, ZoneBottom},
		{"closest edge wins: top-left corner", 0.05, 0.2, ZoneLeft},
		{"closest edge wins: top at 0.05 beats right at 0.1", 0.9, 0.05, ZoneTop},
		{"band boundary is exclusive", 0.25, 0.5, ZoneCenter},
		{"inside the band just under the fraction", 0.249, 0.5, ZoneLeft},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ZoneAt(tc.x, tc.y, DockEdgeFraction); got != tc.want {
				t.Fatalf("ZoneAt(%v, %v) = %v, want %v", tc.x, tc.y, got, tc.want)
			}
		})
	}
	if got := ZoneAt(0.2, 0.5, 0); got != ZoneCenter {
		t.Fatalf("a zero edge band must never yield an edge zone, got %v", got)
	}
	if got := ZoneAt(0.1, 0.5, 0.5); got != ZoneLeft {
		t.Fatalf("a wide edge band yields its region, got %v", got)
	}
}

func TestZoneInRect(t *testing.T) {
	pane := Rect{X: 100, Y: 200, Width: 400, Height: 300}
	cases := []struct {
		name string
		x, y float64
		want DockZone
	}{
		{"middle", 300, 350, ZoneCenter},
		{"left", 110, 350, ZoneLeft},
		{"right", 490, 350, ZoneRight},
		{"top", 300, 210, ZoneTop},
		{"bottom", 300, 490, ZoneBottom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ZoneInRect(pane, tc.x, tc.y, DockEdgeFraction); got != tc.want {
				t.Fatalf("ZoneInRect = %v, want %v", got, tc.want)
			}
		})
	}
	if got := ZoneInRect(Rect{}, 0, 0, DockEdgeFraction); got != ZoneCenter {
		t.Fatalf("a collapsed rectangle is all centre, got %v", got)
	}
}

func TestZoneSplit(t *testing.T) {
	cases := []struct {
		zone      DockZone
		axis      SplitAxis
		direction SplitDirection
		ok        bool
	}{
		{ZoneLeft, AxisRow, DirectionBefore, true},
		{ZoneRight, AxisRow, DirectionAfter, true},
		{ZoneTop, AxisColumn, DirectionBefore, true},
		{ZoneBottom, AxisColumn, DirectionAfter, true},
		{ZoneCenter, AxisRow, DirectionAfter, false},
	}
	for _, tc := range cases {
		t.Run(tc.zone.String(), func(t *testing.T) {
			axis, direction, ok := ZoneSplit(tc.zone)
			if axis != tc.axis || direction != tc.direction || ok != tc.ok {
				t.Fatalf("ZoneSplit(%v) = (%v, %v, %v), want (%v, %v, %v)",
					tc.zone, axis, direction, ok, tc.axis, tc.direction, tc.ok)
			}
		})
	}
}

func TestInsertionIndex(t *testing.T) {
	tabs := []Rect{
		{X: 0, Y: 0, Width: 100, Height: 30},
		{X: 100, Y: 0, Width: 100, Height: 30},
		{X: 200, Y: 0, Width: 100, Height: 30},
	}
	cases := []struct {
		name string
		x    float64
		want int
	}{
		{"before the first midpoint", 10, 0},
		{"just before the first midpoint", 49, 0},
		{"past the first midpoint", 51, 1},
		{"past the second midpoint", 151, 2},
		{"past every midpoint", 400, 3},
		{"at the first midpoint", 50, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := InsertionIndex(tabs, tc.x); got != tc.want {
				t.Fatalf("InsertionIndex(%v) = %d, want %d", tc.x, got, tc.want)
			}
		})
	}
	if got := InsertionIndex(nil, 400); got != 0 {
		t.Fatalf("an empty strip takes slot 0, got %d", got)
	}
}

func TestPassedThreshold(t *testing.T) {
	cases := []struct {
		name           string
		startX, startY float64
		x, y           float64
		want           bool
	}{
		{"no travel", 10, 10, 10, 10, false},
		{"just under the threshold", 10, 10, 10 + DragThreshold - 1, 10, false},
		{"at the threshold on x", 10, 10, 10 + DragThreshold, 10, true},
		{"at the threshold on y, upward", 10, 10, 10, 10 - DragThreshold, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := PassedThreshold(tc.startX, tc.startY, tc.x, tc.y); got != tc.want {
				t.Fatalf("PassedThreshold = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDividerSizes(t *testing.T) {
	cases := []struct {
		name  string
		sizes []float64
		index int
		delta float64
		want  []float64
	}{
		{"two halves", []float64{0.5, 0.5}, 0, 0.1, []float64{0.6, 0.4}},
		{"middle of three", []float64{0.25, 0.25, 0.5}, 1, -0.05, []float64{0.25, 0.2, 0.55}},
		{"boundary without a pair", []float64{0.5, 0.5}, 1, 0.1, []float64{0.5, 0.5}},
		{"negative index", []float64{0.5, 0.5}, -1, 0.1, []float64{0.5, 0.5}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DividerSizes(tc.sizes, tc.index, tc.delta)
			if len(got) != len(tc.want) {
				t.Fatalf("length = %d, want %d", len(got), len(tc.want))
			}
			for i := range got {
				approx(t, got[i], tc.want[i], 1e-12)
			}
			if &got[0] == &tc.sizes[0] {
				t.Fatal("DividerSizes must return a fresh slice")
			}
		})
	}
}

func TestClampSizes(t *testing.T) {
	cases := []struct {
		name    string
		sizes   []float64
		minimum float64
		want    []float64
	}{
		{"already above the floor", []float64{0.5, 0.5}, MinPaneFraction, []float64{0.5, 0.5}},
		{"one share under the floor is pinned", []float64{0.02, 0.98}, MinPaneFraction, []float64{0.12, 0.88}},
		{"weights are normalized first", []float64{1, 3}, MinPaneFraction, []float64{0.25, 0.75}},
		{"both halves under a too-large floor pin at 1/n", []float64{0.1, 0.1}, 0.9, []float64{0.5, 0.5}},
		{"zero minimum leaves the shares alone", []float64{0.3, 0.7}, 0, []float64{0.3, 0.7}},
		{"three shares, one pinned", []float64{0.05, 0.4, 0.55}, MinPaneFraction, []float64{0.12, 0.37052631578947365, 0.5094736842105264}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClampSizes(tc.sizes, tc.minimum)
			if len(got) != len(tc.want) {
				t.Fatalf("length = %d, want %d", len(got), len(tc.want))
			}
			total := 0.0
			for i := range got {
				approx(t, got[i], tc.want[i], 1e-9)
				total += got[i]
			}
			approx(t, total, 1, 1e-9)
		})
	}
	if got := ClampSizes(nil, MinPaneFraction); len(got) != 0 {
		t.Fatalf("an empty split has no shares, got %v", got)
	}
}

func TestHalvesFit(t *testing.T) {
	// measure builds a pane whose strip shows fixed px of controls and one 60px
	// chip box; the fill takes the rest (geometry.client.spec.ts:111).
	measure := func(width, height, fixed float64) PaneMeasure {
		strip := Rect{X: 1, Y: 1, Width: width - 2, Height: 36}
		return PaneMeasure{
			Pane:       Rect{X: 0, Y: 0, Width: width, Height: height},
			Strip:      strip,
			ChipsWidth: 60,
			FillWidth:  math.Max(0, strip.Width-60-fixed),
		}
	}

	t.Run("an unmeasured pane fits", func(t *testing.T) {
		fit := HalvesFitOf(measure(0, 0, 104), DefaultSplitMinimums)
		if !fit.Row || !fit.Column {
			t.Fatalf("an unmeasured pane must fit both axes, got %+v", fit)
		}
	})

	t.Run("a row split needs the strip's fixed part plus one chip", func(t *testing.T) {
		cases := []struct {
			width float64
			fixed float64
			want  bool
		}{
			{520, 104, true},
			{208, 104, false},
			{412, 104, true},
			{411, 104, false},
			{291, 44, false},
			{292, 44, true},
		}
		for _, tc := range cases {
			fit := HalvesFitOf(measure(tc.width, 600, tc.fixed), DefaultSplitMinimums)
			if fit.Row != tc.want {
				t.Fatalf("width %v with %v fixed controls: Row = %v, want %v", tc.width, tc.fixed, fit.Row, tc.want)
			}
		}
	})

	t.Run("a column split needs the strip plus a minimum body", func(t *testing.T) {
		if !HalvesFitOf(measure(420, 172, 104), DefaultSplitMinimums).Column {
			t.Fatal("172px must leave 84px halves")
		}
		if HalvesFitOf(measure(420, 171, 104), DefaultSplitMinimums).Column {
			t.Fatal("171px must not leave 84px halves")
		}
	})

	t.Run("the minimums are parameters", func(t *testing.T) {
		if got := DefaultSplitMinimums; got != (SplitMinimums{Divider: 0, Chip: 100, Body: 48}) {
			t.Fatalf("DefaultSplitMinimums = %+v, want the stylesheet's 0/100/48", got)
		}
		zero := SplitMinimums{}
		if HalvesFitOf(measure(208, 600, 104), zero).Row {
			t.Fatal("208px must still be too narrow with zero minimums")
		}
		if !HalvesFitOf(measure(220, 600, 104), zero).Row {
			t.Fatal("220px must fit with zero minimums")
		}
	})

	t.Run("a hidden split control leaves the fixed part", func(t *testing.T) {
		// The shown reading counts the 32px control in the strip's fixed part;
		// the hidden reading measures the strip without it (the fill grows by its
		// footprint) and leaves it out of the rule, so the rule counts only the
		// controls a half would actually draw (geometry.ts:74-85).
		shown := measure(292, 600, 44)
		hidden := PaneMeasure{
			Pane: shown.Pane, Strip: shown.Strip,
			ChipsWidth:        shown.ChipsWidth,
			FillWidth:         shown.FillWidth + 32,
			SplitControlWidth: 32,
		}
		if !HalvesFitOf(shown, DefaultSplitMinimums).Row {
			t.Fatal("292px leaves 144px halves against the shown control's 44 + 100")
		}
		if !HalvesFitOf(hidden, DefaultSplitMinimums).Row {
			t.Fatal("a hidden control lowers the fixed part, so the same pane fits")
		}
		narrowShown := measure(291, 600, 44)
		narrowHidden := PaneMeasure{
			Pane: narrowShown.Pane, Strip: narrowShown.Strip,
			ChipsWidth:        narrowShown.ChipsWidth,
			FillWidth:         narrowShown.FillWidth + 32,
			SplitControlWidth: 32,
		}
		if HalvesFitOf(narrowShown, DefaultSplitMinimums).Row {
			t.Fatal("with the control counted, 291px is too narrow")
		}
		if !HalvesFitOf(narrowHidden, DefaultSplitMinimums).Row {
			t.Fatal("without it, the half needs only the remaining controls")
		}
	})
}
