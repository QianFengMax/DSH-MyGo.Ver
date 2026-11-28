package attachmentdrop

import "math"

// Metrics are the numeric style values of the official attachment UI, copied
// from its CSS modules so a Go renderer can reproduce the same layout without a
// browser. Token names in comments are the `--dsw-*` design tokens the CSS
// consumes; a native renderer substitutes its own palette there.
type Metrics struct {
	Description string
	DropOverlay DropOverlayMetrics
	FileCard    FileCardMetrics
	Thumbnail   ThumbnailMetrics
	Rail        RailMetrics
	Gallery     GalleryMetrics
}

// DropOverlayMetrics is DropOverlay.module.css.
type DropOverlayMetrics struct {
	// MaskZIndex is the stacking order of the full-viewport mask (:4).
	MaskZIndex int
	// MaskBlur is the backdrop blur radius in pixels (:12).
	MaskBlur float64
	// FadeInMS is the mask's fade-in duration (:13).
	FadeInMS int
	// WrapMarginTopPercent pulls the content above center (:31).
	WrapMarginTopPercent float64
	// WrapPaddingX is the horizontal padding of the content column (:32).
	WrapPaddingX float64
	// IllustrationWidth and IllustrationHeight size the illustration box (:38-39).
	IllustrationWidth  float64
	IllustrationHeight float64
	// TitleMarginTop and DescMarginTop separate the stacked lines (:43, :48).
	TitleMarginTop float64
	DescMarginTop  float64
	// TitleFont and DescFont name the official font shorthands (:44, :49).
	TitleFont string
	DescFont  string
}

// FileCardMetrics is FileCard.module.css.
type FileCardMetrics struct {
	// Width and Height size one pending-file card (:6-7).
	Width  float64
	Height float64
	// PaddingX is the horizontal content padding (:8).
	PaddingX float64
	// Gap separates the type glyph from the text column (:5).
	Gap float64
	// BorderWidth is the hairline border (:9).
	BorderWidth float64
	// IconBox is the square glyph slot (:25).
	IconBox float64
	// SpinnerDiameter, SpinnerBorderWidth, and SpinnerPeriodMS describe the
	// uploading spinner (:30-36).
	SpinnerDiameter    float64
	SpinnerBorderWidth float64
	SpinnerPeriodMS    int
	// BodyPaddingY is the vertical padding of the text column (:48).
	BodyPaddingY float64
	// NameFontSize, NameFontWeight, and NameLineHeight style the file name (:66-68).
	NameFontSize   float64
	NameFontWeight int
	NameLineHeight float64
	// MetaFontSize and MetaLineHeight style the size or status line (:75-76).
	MetaFontSize   float64
	MetaLineHeight float64
	// RemoveSize, RemoveTop, and RemoveRight place the remove control (:85-93).
	RemoveSize  float64
	RemoveTop   float64
	RemoveRight float64
	// RemoveTransitionMS is the opacity transition of the remove control (:101).
	RemoveTransitionMS int
	// HoverNamePaddingRight reserves room for the remove control on hover (:126-133).
	HoverNamePaddingRight float64
	// ProgressInsetX, ProgressBottom, ProgressHeight, and ProgressRadius place the
	// upload progress track (:142-150).
	ProgressInsetX float64
	ProgressBottom float64
	ProgressHeight float64
	ProgressRadius float64
	// ProgressIdleWidthPercent is the indeterminate bar width (:155).
	ProgressIdleWidthPercent float64
	// ProgressPeriodMS is one direction of the indeterminate animation (:159, :166-169).
	ProgressPeriodMS int
}

// ThumbnailMetrics is the image draft item of ComposerAttachments.module.css.
type ThumbnailMetrics struct {
	// Size is the square thumbnail edge (:9-16).
	Size float64
	// BorderWidth is the hairline border (:20).
	BorderWidth float64
	// RemoveSize, RemoveTop, and RemoveRight place the remove control (:84-93).
	RemoveSize  float64
	RemoveTop   float64
	RemoveRight float64
	// ProgressInsetX and ProgressBottom place the progress track (:54-61).
	ProgressInsetX float64
	ProgressBottom float64
	// ProgressHeight and ProgressRadius size the track (:57-59).
	ProgressHeight float64
	ProgressRadius float64
	// FailedImageOpacity dims the thumbnail of a failed upload (:39).
	FailedImageOpacity float64
	// RemoveTransitionMS is the opacity transition of the remove control (:101).
	RemoveTransitionMS int
}

// RailMetrics is AttachmentRail.module.css and the rail wrapper.
type RailMetrics struct {
	// Gap separates items (:9).
	Gap float64
	// ItemHeight is one item slot (:27).
	ItemHeight float64
	// ItemWidth is one image thumbnail slot, from the composer rail (:9-13).
	ItemWidth float64
	// RailPaddingTop and RailPaddingX are the wrapper's padding
	// (ComposerAttachments.module.css:3).
	RailPaddingTop float64
	RailPaddingX   float64
	// RailMarginBottom pulls the rail toward the draft text (:6).
	RailMarginBottom float64
	// ArrowSize is the square of an edge paging arrow (:95-96).
	ArrowSize float64
	// ArrowInset is the arrow's distance from the rail edge (:116-121).
	ArrowInset float64
	// EdgeSlack is the pixel slack at each scroll edge (:72-73).
	EdgeSlack float64
	// PageKeepCard is the context card left visible when paging (:134).
	PageKeepCard float64
	// PageFloor is the minimum paging distance (:134).
	PageFloor float64
	// WheelLinePixels converts a line-mode wheel delta (:29).
	WheelLinePixels float64
	// WheelMaxStep caps one wheel tick (:118).
	WheelMaxStep float64
}

// GalleryMetrics is MessageImage.module.css, the historical message gallery that
// shares the attachment vocabulary.
type GalleryMetrics struct {
	// Gap is the wrap gap of one gallery (:4).
	Gap float64
	// SingleLongEdge is the long edge of a lone image (MessageImage.tsx:31-35).
	SingleLongEdge float64
	// TileSize is one cropped tile (:32-36).
	TileSize float64
	// ThumbnailSize is one uncropped list thumbnail (:71-83).
	ThumbnailSize float64
	// SpinnerPeriodMS is one rotation of the thumbnail spinner (:89-95).
	SpinnerPeriodMS int
	// ErrorMaxWidth and ErrorPadding are the failure button's box (:53-57).
	ErrorMaxWidth float64
	ErrorPaddingX float64
	ErrorPaddingY float64
}

// OfficialMetrics returns the values of the official CSS modules.
//
// Sources: packages/client/ui-attachment/src/DropOverlay.module.css,
// FileCard.module.css, AttachmentRail.module.css,
// client/ComposerAttachments.module.css.
func OfficialMetrics() Metrics {
	return Metrics{
		Description: "ui-attachment CSS modules",
		DropOverlay: DropOverlayMetrics{
			MaskZIndex:           1000,
			MaskBlur:             10,
			FadeInMS:             160,
			WrapMarginTopPercent: -3,
			WrapPaddingX:         40,
			IllustrationWidth:    115,
			IllustrationHeight:   84,
			TitleMarginTop:       16,
			DescMarginTop:        16,
			TitleFont:            "var(--dsw-font-l-20)",
			DescFont:             "var(--dsw-font-s-14)",
		},
		FileCard: FileCardMetrics{
			Width:                    240,
			Height:                   64,
			PaddingX:                 12,
			Gap:                      10,
			BorderWidth:              0.5,
			IconBox:                  28,
			SpinnerDiameter:          20,
			SpinnerBorderWidth:       2,
			SpinnerPeriodMS:          800,
			BodyPaddingY:             8,
			NameFontSize:             14,
			NameFontWeight:           500,
			NameLineHeight:           22,
			MetaFontSize:             12,
			MetaLineHeight:           15,
			RemoveSize:               18,
			RemoveTop:                6,
			RemoveRight:              6,
			RemoveTransitionMS:       200,
			HoverNamePaddingRight:    18,
			ProgressInsetX:           12,
			ProgressBottom:           5,
			ProgressHeight:           2,
			ProgressRadius:           1,
			ProgressIdleWidthPercent: 35,
			ProgressPeriodMS:         1200,
		},
		Thumbnail: ThumbnailMetrics{
			Size:               64,
			BorderWidth:        0.5,
			RemoveSize:         18,
			RemoveTop:          4,
			RemoveRight:        4,
			ProgressInsetX:     8,
			ProgressBottom:     6,
			ProgressHeight:     2,
			ProgressRadius:     1,
			FailedImageOpacity: 0.4,
			RemoveTransitionMS: 200,
		},
		Rail: RailMetrics{
			Gap:              10,
			ItemHeight:       64,
			ItemWidth:        64,
			RailPaddingTop:   2,
			RailPaddingX:     10,
			RailMarginBottom: -6,
			ArrowSize:        24,
			ArrowInset:       4,
			EdgeSlack:        1,
			PageKeepCard:     64,
			PageFloor:        200,
			WheelLinePixels:  16,
			WheelMaxStep:     60,
		},
		Gallery: GalleryMetrics{
			Gap:             10,
			SingleLongEdge:  240,
			TileSize:        64,
			ThumbnailSize:   48,
			SpinnerPeriodMS: 900,
			ErrorMaxWidth:   240,
			ErrorPaddingX:   12,
			ErrorPaddingY:   10,
		},
	}
}

// SingleImageFit is the display box of a lone message image, from
// MessageImage.tsx:36-48: the long edge is 240px, the rendered aspect ratio is
// clamped to [0.25, 4] and the overflow is cropped, the image is never upscaled
// past its natural size, and the crop anchor keeps the top of very tall images
// and the left of very wide ones.
//
// It returns the box in CSS pixels and the `object-position` value the renderer
// applies when the box crops the image. Callers with unknown dimensions use the
// square fallback of the official component (240x240, centered).
func SingleImageFit(width, height int) (boxWidth, boxHeight int, objectPosition string) {
	if width <= 0 || height <= 0 {
		return 240, 240, "center"
	}
	natural := float64(width) / float64(height)
	ratio := math.Min(4, math.Max(0.25, natural))
	boxW, boxH := 240.0, 240/ratio
	if ratio < 1 {
		boxW, boxH = 240*ratio, 240
	}
	scale := math.Min(1, math.Min(float64(width)/boxW, float64(height)/boxH))
	position := "center"
	switch {
	case natural < 0.25:
		position = "center top"
	case natural > 4:
		position = "left center"
	}
	return max(1, int(math.Round(boxW*scale))), max(1, int(math.Round(boxH*scale))), position
}
