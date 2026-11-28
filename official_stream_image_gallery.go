package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// attachmentImageView is shared by read_image and message attachments through
// attachmentView. It opens the already decoded image; no synthetic runtime or
// duplicate attachment fetch is needed for the gallery's enlarged view.
func (a *desktop) attachmentImageView(c *ui.Context, att attachmentRecord, image ui.ImageSource, width, height float32) {
	root := ui.Column(c).AlignItems(ui.Start)
	state := ui.Local(root, "image-gallery", func() attachmentGalleryState { return attachmentGalleryState{} })
	root.Children(func() {
		label := officialStreamText(c, "查看图片 · ", "View image · ") + att.Name
		button := ui.ButtonBase(c).Padding(0).Radius(12).Label(label).Cursor(ui.CursorPointer)
		button.Children(func() { ui.Image(c, image).Size(width, height).Fit(ui.Contain).Radius(12).Label(att.Name) })
		source := fileActionSource{Path: att.Path, MediaType: att.MediaType, ImageTarget: true, SessionID: a.sessionID, ProjectPath: a.project.Path}
		a.mountFileActionMenu(c, button, source)
		a.mountImageFileDrag(c, button, source)
		if button.Clicked() {
			state.open, state.original = true, false
		}
		pageDialogBase(c, &state.open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, .72))
			bounds := c.Root().Bounds()
			maxWidth, maxHeight := max(float32(240), bounds.W*.92), max(float32(200), bounds.H*.9)
			panel.Column().Width(maxWidth).Height(maxHeight).MaxWidthPercent(96).MaxHeightPercent(94).
				Radius(16).Clip().Background(c.Theme().Background).Border(.5, c.Theme().Border).Label(officialStreamText(c, "图片预览", "Image preview"))
			ui.Row(c).FillWidth().MinHeight(48).Padding(8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
				appText(c, att.Name).FontSize(13).SingleLine().Grow(1).MinWidth(0)
				w, h := ui.ImageSize(image)
				appText(c, fmt.Sprintf("%dx%dpx", int(w), int(h))).FontSize(11).TextColor(c.Theme().TextMuted)
				label := officialStreamText(c, "原始尺寸", "Actual size")
				if state.original {
					label = officialStreamText(c, "适应窗口", "Fit to window")
				}
				if ui.Button(c, label).Height(28).FontSize(12).Clicked() {
					state.original = !state.original
				}
				if iconButton(c, "close-outline-regular", officialStreamText(c, "关闭图片预览", "Close image preview")).Clicked() {
					state.open = false
				}
			})
			horizontalRule(c)
			ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
				ui.ScrollHorizontal(c).FillWidth().Children(func() {
					w, h := attachmentGallerySize(image, maxWidth-32, maxHeight-72, state.original)
					preview := ui.Image(c, image).Size(w, h).Fit(ui.Contain).Label(att.Name).Margin(12, 16).Focusable()
					a.mountFileActionMenu(c, preview, source)
					a.mountImageFileDrag(c, preview, source)
				})
			})
		})
	})
}

type attachmentGalleryState struct{ open, original bool }

func attachmentGallerySize(image ui.ImageSource, availableWidth, availableHeight float32, original bool) (float32, float32) {
	width, height := ui.ImageSize(image)
	if !original && width > 0 && height > 0 {
		scale := min(float32(1), min(max(float32(1), availableWidth)/width, max(float32(1), availableHeight)/height))
		width, height = width*scale, height*scale
	}
	return width, height
}
