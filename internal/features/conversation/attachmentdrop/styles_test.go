package attachmentdrop

import "testing"

// The metrics are transcribed from the official CSS modules; these are the
// values a renderer must not drift from (DropOverlay.module.css,
// FileCard.module.css, AttachmentRail.module.css,
// client/ComposerAttachments.module.css).
func TestOfficialMetrics(t *testing.T) {
	metrics := OfficialMetrics()
	overlay := metrics.DropOverlay
	if overlay.MaskZIndex != 1000 || overlay.MaskBlur != 10 || overlay.FadeInMS != 160 {
		t.Fatalf("overlay mask = %+v", overlay)
	}
	if overlay.IllustrationWidth != 115 || overlay.IllustrationHeight != 84 {
		t.Fatalf("illustration = %vx%v", overlay.IllustrationWidth, overlay.IllustrationHeight)
	}
	if overlay.TitleMarginTop != 16 || overlay.DescMarginTop != 16 || overlay.WrapMarginTopPercent != -3 {
		t.Fatalf("overlay spacing = %+v", overlay)
	}
	card := metrics.FileCard
	if card.Width != 240 || card.Height != 64 || card.PaddingX != 12 || card.Gap != 10 {
		t.Fatalf("card box = %+v", card)
	}
	if card.NameFontSize != 14 || card.NameFontWeight != 500 || card.NameLineHeight != 22 {
		t.Fatalf("card name type = %+v", card)
	}
	if card.MetaFontSize != 12 || card.MetaLineHeight != 15 {
		t.Fatalf("card meta type = %+v", card)
	}
	if card.RemoveSize != 18 || card.RemoveTop != 6 || card.RemoveRight != 6 {
		t.Fatalf("card remove = %+v", card)
	}
	if card.ProgressHeight != 2 || card.ProgressRadius != 1 || card.ProgressIdleWidthPercent != 35 || card.ProgressPeriodMS != 1200 {
		t.Fatalf("card progress = %+v", card)
	}
	if card.ProgressInsetX != 12 || card.ProgressBottom != 5 {
		t.Fatalf("card progress placement = %+v", card)
	}
	thumb := metrics.Thumbnail
	if thumb.Size != 64 || thumb.BorderWidth != 0.5 {
		t.Fatalf("thumbnail = %+v", thumb)
	}
	if thumb.RemoveSize != 18 || thumb.RemoveTop != 4 || thumb.RemoveRight != 4 {
		t.Fatalf("thumbnail remove = %+v", thumb)
	}
	if thumb.ProgressInsetX != 8 || thumb.ProgressBottom != 6 || thumb.ProgressHeight != 2 {
		t.Fatalf("thumbnail progress = %+v", thumb)
	}
	rail := metrics.Rail
	if rail.Gap != 10 || rail.ItemHeight != 64 || rail.ItemWidth != 64 {
		t.Fatalf("rail = %+v", rail)
	}
	if rail.ArrowSize != 24 || rail.ArrowInset != 4 {
		t.Fatalf("rail arrows = %+v", rail)
	}
	if rail.PageKeepCard != 64 || rail.PageFloor != 200 || rail.WheelLinePixels != 16 || rail.WheelMaxStep != 60 {
		t.Fatalf("rail paging = %+v", rail)
	}
	// One card, one thumbnail, and one rail slot share the same 64px height.
	if card.Height != thumb.Size || thumb.Size != rail.ItemHeight {
		t.Fatalf("row heights disagree: %v %v %v", card.Height, thumb.Size, rail.ItemHeight)
	}
	gallery := metrics.Gallery
	if gallery.Gap != 10 || gallery.SingleLongEdge != 240 || gallery.TileSize != 64 || gallery.ThumbnailSize != 48 {
		t.Fatalf("gallery = %+v", gallery)
	}
	if gallery.SpinnerPeriodMS != 900 || gallery.ErrorMaxWidth != 240 {
		t.Fatalf("gallery timing = %+v", gallery)
	}
}

// A lone image keeps the official 240px long edge, clamps the aspect ratio to
// [0.25, 4], never upscales, and crops from the informative edge
// (MessageImage.tsx:36-48).
func TestSingleImageFit(t *testing.T) {
	cases := []struct {
		width, height int
		wantW, wantH  int
		position      string
	}{
		{800, 800, 240, 240, "center"},
		{1000, 100, 240, 60, "left center"},
		{100, 1000, 60, 240, "center top"},
		{100, 50, 100, 50, "center"},
		{0, 0, 240, 240, "center"},
	}
	for _, c := range cases {
		width, height, position := SingleImageFit(c.width, c.height)
		if width != c.wantW || height != c.wantH || position != c.position {
			t.Errorf("SingleImageFit(%d, %d) = %dx%d %q, want %dx%d %q",
				c.width, c.height, width, height, position, c.wantW, c.wantH, c.position)
		}
	}
}
