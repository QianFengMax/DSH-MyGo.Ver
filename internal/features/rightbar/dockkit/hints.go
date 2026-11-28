package dockkit

// DropZones is which landing regions a pane body offers a dragged tab
// (DockSurfaceProps.dropZones, src/components/DockSurface.tsx:40): every edge
// band and the centre, or left/right halves with whole-pane moves once
// splitting is unavailable.
type DropZones int

// Drop zone regimes.
const (
	// DropZonesEdges offers all five regions, sized by the edge bands.
	DropZonesEdges DropZones = iota
	// DropZonesHorizontal offers left and right halves plus the centre.
	DropZonesHorizontal
)

// Drop hint metrics, dockkit.module.css:604-708.
const (
	// DropHintInset keeps a card 8px clear of the body's edges and 4px clear of
	// the seam between two horizontal halves.
	DropHintInset = 8.0
	// DropHintSeamInset is the seam-side clearance of a horizontal half, half of
	// DropHintInset, so two neighbouring cards sit 8px apart.
	DropHintSeamInset = 4.0
	// DropHintCardPadding is the card's own inset around its glyph and caption.
	DropHintCardPadding = 12.0
	// DropHintGap spaces the glyph from its caption.
	DropHintGap = 8.0
	// DropHintBand is the share of the body an edge band covers, for the top and
	// bottom bands and for the left and right regions outside the horizontal
	// regime.
	DropHintBand = 0.4
	// DropHintHalf is the share of the body each left or right half covers in the
	// horizontal regime.
	DropHintHalf = 0.5
	// DropHintFontSize is the caption's type step.
	DropHintFontSize = TabFontSize
	// DropHintBorderWidth is the card's dashed frame.
	DropHintBorderWidth = 1.5
)

// DropHint is one landing region's frame and the card drawn inside it.
type DropHint struct {
	// Zone is the region a release in the frame resolves to.
	Zone DockZone
	// Frame is the region a release fills.
	Frame Rect
	// Card is the dashed card the eye lands on: the frame inset by its padding.
	Card Rect
}

// DropHintBoxes resolves the landing regions of one pane body
// (dockkit.module.css:629-746).
//
// The centre frame covers the whole body. Under DropZonesEdges the four bands
// take 40% of the body; under DropZonesHorizontal the two halves take 50% each
// and give up 4px on the seam side, so neighbouring cards stay 8px apart.
// Every card is the frame inset by DropHintInset, and a frame too small to keep
// its inset yields an empty card rather than a negative one.
func DropHintBoxes(body Rect, zones DropZones) []DropHint {
	hints := make([]DropHint, 0, 5)
	hints = append(hints, DropHint{Zone: ZoneCenter, Frame: body, Card: body.Inset(DropHintInset, DropHintInset, DropHintInset, DropHintInset)})
	if zones == DropZonesHorizontal {
		half := body.Width * DropHintHalf
		leftFrame := Rect{X: body.X, Y: body.Y, Width: half, Height: body.Height}
		rightFrame := Rect{X: body.X + half, Y: body.Y, Width: body.Width - half, Height: body.Height}
		hints = append(hints,
			DropHint{
				Zone:  ZoneLeft,
				Frame: leftFrame,
				Card:  leftFrame.Inset(DropHintInset, DropHintSeamInset, DropHintInset, DropHintInset),
			},
			DropHint{
				Zone:  ZoneRight,
				Frame: rightFrame,
				Card:  rightFrame.Inset(DropHintInset, DropHintInset, DropHintInset, DropHintSeamInset),
			},
		)
		return hints
	}
	bandHeight := body.Height * DropHintBand
	bandWidth := body.Width * DropHintBand
	hints = append(hints,
		DropHint{
			Zone:  ZoneLeft,
			Frame: Rect{X: body.X, Y: body.Y, Width: bandWidth, Height: body.Height},
			Card:  Rect{X: body.X, Y: body.Y, Width: bandWidth, Height: body.Height}.Inset(DropHintInset, DropHintInset, DropHintInset, DropHintInset),
		},
		DropHint{
			Zone:  ZoneRight,
			Frame: Rect{X: body.Right() - bandWidth, Y: body.Y, Width: bandWidth, Height: body.Height},
			Card:  Rect{X: body.Right() - bandWidth, Y: body.Y, Width: bandWidth, Height: body.Height}.Inset(DropHintInset, DropHintInset, DropHintInset, DropHintInset),
		},
		DropHint{
			Zone:  ZoneTop,
			Frame: Rect{X: body.X, Y: body.Y, Width: body.Width, Height: bandHeight},
			Card:  Rect{X: body.X, Y: body.Y, Width: body.Width, Height: bandHeight}.Inset(DropHintInset, DropHintInset, DropHintInset, DropHintInset),
		},
		DropHint{
			Zone:  ZoneBottom,
			Frame: Rect{X: body.X, Y: body.Bottom() - bandHeight, Width: body.Width, Height: bandHeight},
			Card:  Rect{X: body.X, Y: body.Bottom() - bandHeight, Width: body.Width, Height: bandHeight}.Inset(DropHintInset, DropHintInset, DropHintInset, DropHintInset),
		},
	)
	return hints
}

// RenderDropHints draws one pane's drop preview: a scrim over the body and one
// card per landing region, the card under the pointer taking the accent
// (dockkit.module.css:604-708). active is the region a release would resolve to
// now, or ZoneCenter when the pointer sits in the middle.
//
// The scrim and cards are an overlay: their layer sits at the docked layer's top
// (the stylesheet's `z-index: 10` inside the pane), and every caption comes from
// Labels.DropZone, so the embedder owns the copy.
func RenderDropHints(body Rect, input RenderInput, active DockZone, zones DropZones, layer int) []Element {
	scrim := Element{
		Kind:  ElDropScrim,
		Key:   "dropScrim",
		Rect:  body,
		Layer: layer,
		Z:     10,
		Style: Style{Background: "var(--dsw-alias-bg-base)", Opacity: 0.72},
		Data:  map[string]string{"dockkit-drop-scrim": ""},
	}
	out := []Element{scrim}
	for _, hint := range DropHintBoxes(body, zones) {
		hintLayer := Element{
			Kind:  ElDropHint,
			Key:   "dropHint:" + hint.Zone.String(),
			Rect:  hint.Frame,
			Layer: layer,
			Z:     10,
			Style: Style{PadTop: DropHintInset, PadRight: DropHintInset, PadBottom: DropHintInset, PadLeft: DropHintInset},
			Data:  map[string]string{"dockkit-dock-zone": hint.Zone.String()},
		}
		if hint.Zone == active {
			hintLayer.Data["dockkit-drop-active"] = ""
		}
		card := Element{
			Kind:  ElDropHintCard,
			Key:   "dropHintCard:" + hint.Zone.String(),
			Rect:  hint.Card,
			Layer: layer,
			Z:     10,
			Style: Style{
				PadTop: DropHintCardPadding, PadRight: DropHintCardPadding,
				PadBottom: DropHintCardPadding, PadLeft: DropHintCardPadding,
				Gap: DropHintGap, FontSize: DropHintFontSize,
				BorderWidth: DropHintBorderWidth,
				Color:       "var(--dsw-alias-label-tertiary)",
				BorderColor: "var(--dsw-alias-border-l2)",
				Radius:      "var(--dsw-radius-lg)",
			},
			Text: input.Labels.DropZone[hint.Zone],
		}
		if hint.Zone == active {
			card.Style.Color = "var(--dsw-alias-label-secondary)"
			card.Style.Background = "var(--dsw-alias-brand-primary-new-colorprimary-new-color)"
			card.Style.BorderColor = "var(--dsw-alias-brand-primary-new-colorprimary-new-color)"
		}
		hintLayer.Children = append(hintLayer.Children, card)
		out = append(out, hintLayer)
	}
	return out
}
