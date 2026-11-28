package dockkit

import "testing"

func TestDropHintBoxesEdges(t *testing.T) {
	body := Rect{X: 40, Y: 60, Width: 600, Height: 400}
	hints := DropHintBoxes(body, DropZonesEdges)
	if len(hints) != 5 {
		t.Fatalf("hints = %d, want the five landing regions", len(hints))
	}
	byZone := map[DockZone]DropHint{}
	for _, hint := range hints {
		byZone[hint.Zone] = hint
		assertWithin(t, hint.Frame, body, "hint frame")
		assertWithin(t, hint.Card, hint.Frame, "hint card")
		if hint.Card.Width <= 0 || hint.Card.Height <= 0 {
			t.Fatalf("%s card = %+v, want a positive box", hint.Zone, hint.Card)
		}
		if hint.Zone != ZoneCenter && len(byZone) > 0 && byZone[ZoneCenter].Card.Equal(hint.Card) {
			t.Fatalf("%s card duplicates the centre card", hint.Zone)
		}
	}

	centre := byZone[ZoneCenter]
	if !centre.Frame.Equal(body) {
		t.Fatalf("centre frame = %+v, want the whole body", centre.Frame)
	}
	if !centre.Card.Equal(body.Inset(DropHintInset, DropHintInset, DropHintInset, DropHintInset)) {
		t.Fatalf("centre card = %+v, want the body inset by %v", centre.Card, DropHintInset)
	}

	left := byZone[ZoneLeft]
	approx(t, left.Frame.Width, body.Width*DropHintBand, 1e-9)
	if left.Frame.X != body.X || left.Frame.Height != body.Height {
		t.Fatalf("left frame = %+v, want the body's left 40%%", left.Frame)
	}
	right := byZone[ZoneRight]
	if right.Frame.Right() != body.Right() {
		t.Fatalf("right frame = %+v, want it flush with the body's right edge", right.Frame)
	}
	approx(t, right.Frame.Width, body.Width*DropHintBand, 1e-9)

	top := byZone[ZoneTop]
	approx(t, top.Frame.Height, body.Height*DropHintBand, 1e-9)
	if top.Frame.Width != body.Width {
		t.Fatalf("top frame = %+v, want the body's full width", top.Frame)
	}
	bottom := byZone[ZoneBottom]
	if bottom.Frame.Bottom() != body.Bottom() {
		t.Fatalf("bottom frame = %+v, want it flush with the body's bottom edge", bottom.Frame)
	}
}

func TestDropHintBoxesHorizontal(t *testing.T) {
	body := Rect{X: 0, Y: 0, Width: 500, Height: 300}
	hints := DropHintBoxes(body, DropZonesHorizontal)
	if len(hints) != 3 {
		t.Fatalf("hints = %d, want centre plus two halves", len(hints))
	}
	var left, right DropHint
	for _, hint := range hints {
		switch hint.Zone {
		case ZoneLeft:
			left = hint
		case ZoneRight:
			right = hint
		case ZoneTop, ZoneBottom:
			t.Fatalf("%s must not be offered in the horizontal regime", hint.Zone)
		}
	}
	approx(t, left.Frame.Width, body.Width*DropHintHalf, 1e-9)
	approx(t, right.Frame.Width, body.Width*DropHintHalf, 1e-9)
	if left.Frame.Right() != right.Frame.X {
		t.Fatalf("halves must abut: %v vs %v", left.Frame.Right(), right.Frame.X)
	}
	if left.Card.X != body.X+DropHintInset {
		t.Fatalf("left card starts at %v, want %v from the body's edge", left.Card.X, DropHintInset)
	}
	if gap := right.Card.X - left.Card.Right(); gap != 2*DropHintSeamInset {
		t.Fatalf("cards sit %v apart at the seam, want %v", gap, 2*DropHintSeamInset)
	}
	if right.Card.Right() != body.Right()-DropHintInset {
		t.Fatalf("right card ends at %v, want %v from the body's right edge", right.Card.Right(), DropHintInset)
	}
}

func TestDropHintBoxesTinyBody(t *testing.T) {
	hints := DropHintBoxes(Rect{Width: 10, Height: 6}, DropZonesEdges)
	for _, hint := range hints {
		if hint.Card.Width < 0 || hint.Card.Height < 0 {
			t.Fatalf("%s card = %+v, want a clamped non-negative box", hint.Zone, hint.Card)
		}
	}
}

func TestRenderDropHints(t *testing.T) {
	input := RenderInput{Labels: renderLabels}
	elements := RenderDropHints(Rect{X: 0, Y: 38, Width: 500, Height: 400}, input, ZoneLeft, DropZonesEdges, LayerDock)
	if len(elements) != 6 {
		t.Fatalf("elements = %d, want a scrim plus five regions", len(elements))
	}
	if elements[0].Kind != ElDropScrim || elements[0].Layer != LayerDock {
		t.Fatalf("scrim = %+v, want the docked layer", elements[0])
	}
	cards := 0
	active := 0
	for _, element := range elements[1:] {
		if element.Kind != ElDropHint {
			t.Fatalf("element = %+v, want a hint frame", element)
		}
		if element.Layer != LayerDock || element.Z != 10 {
			t.Fatalf("hint = %+v, want the pane-local overlay at z 10", element)
		}
		if len(element.Children) != 1 || element.Children[0].Kind != ElDropHintCard {
			t.Fatalf("hint = %+v, want exactly one card", element)
		}
		card := element.Children[0]
		cards++
		zone := element.Data["dockkit-dock-zone"]
		wantCaption := ""
		for candidate, caption := range renderLabels.DropZone {
			if candidate.String() == zone {
				wantCaption = caption
			}
		}
		if wantCaption == "" || card.Text != wantCaption {
			t.Fatalf("card %q = %q, want the zone's dictionary caption %q", zone, card.Text, wantCaption)
		}
		if card.Style.BorderWidth != DropHintBorderWidth || card.Style.Gap != DropHintGap {
			t.Fatalf("card style = %+v, want the stylesheet's dashed frame and gap", card.Style)
		}
		if _, ok := element.Data["dockkit-drop-active"]; ok {
			active++
			if element.Data["dockkit-dock-zone"] != ZoneLeft.String() {
				t.Fatalf("the active hint is %q, want the left region", element.Data["dockkit-dock-zone"])
			}
			if card.Style.BorderColor != "var(--dsw-alias-brand-primary-new-colorprimary-new-color)" {
				t.Fatalf("active card border = %q, want the accent token", card.Style.BorderColor)
			}
		}
	}
	if cards != 5 || active != 1 {
		t.Fatalf("cards = %d, active = %d; want five cards and one active", cards, active)
	}
}

func TestSplitBlockOf(t *testing.T) {
	pane := PaneNode{ID: "pane1", Host: HostDock}
	if got := SplitBlockOf(pane, RenderInput{}); got != SplitAllowed {
		t.Fatalf("SplitBlockOf = %v, want allowed", got)
	}
	if got := SplitBlockOf(pane, RenderInput{BudgetSpent: true}); got != SplitBlockedBudget {
		t.Fatalf("SplitBlockOf = %v, want the budget block", got)
	}
	room := map[PaneID]HalvesFit{"pane1": {Row: false, Column: true}}
	if got := SplitBlockOf(pane, RenderInput{Room: room}); got != SplitBlockedWidth {
		t.Fatalf("SplitBlockOf = %v, want the width block", got)
	}
	if got := SplitBlockOf(pane, RenderInput{Room: room, BudgetSpent: true}); got != SplitBlockedBudget {
		t.Fatalf("the budget block comes first, got %v", got)
	}
}
