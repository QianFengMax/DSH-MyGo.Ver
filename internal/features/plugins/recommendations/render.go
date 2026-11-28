package recommendations

import "github.com/egoist/mygo/ui"

// Deps is what drawing needs from the shell: the resolved palette, the two
// glyphs, and the user's gestures. It carries no application package, so the
// native window and the tests draw the same card.
type Deps struct {
	// Palette is the shell's resolved theme; nil draws the light one.
	Palette *Palette
	// Icons supplies the glyphs the cards name; a missing key draws none.
	Icons map[IconKey]*ui.SVG
	// OnAction sends one Host action of the card.
	OnAction func(verb Verb)
	// OnRetryLookup repeats the plugin card's catalog read.
	OnRetryLookup func()
	// OnOpenPicker opens the location menu; the shell draws its entries from
	// Controls.Choices.
	OnOpenPicker func()
	// OnChoose records the picker entry the user picked.
	OnChoose func(choice Choice)
	// OnCustomText records an edit of the written placement.
	OnCustomText func(text string)
	// OnOpenInfo toggles the creation cost notice.
	OnOpenInfo func()
	// OnToggleBrief shows or hides the frame summary's whole brief.
	OnToggleBrief func()
	// OnToggleContent shows or hides the page's starting content.
	OnToggleContent func()
	// OnOpenDetails opens a plugin's details page without enabling it.
	OnOpenDetails func(plugin string)
}

// palette resolves the theme the card draws with.
func (d Deps) palette() Palette {
	if d.Palette == nil {
		return LightPalette()
	}
	return *d.Palette
}

// icon returns one glyph, or nil when the shell supplied none.
func (d Deps) icon(key IconKey) *ui.SVG { return d.Icons[key] }

// dispatch sends one button's action to the shell, routing the client-only
// catalog retry away from the Host verb handler
// (ui-plugin-recommendations/src/client/Card.tsx:146-149).
func (d Deps) dispatch(verb Verb) {
	switch {
	case verb == VerbRetryLookup && d.OnRetryLookup != nil:
		d.OnRetryLookup()
	case verb.Host() && d.OnAction != nil:
		d.OnAction(verb)
	}
}

// Draw renders one recommendation card: the shared frame around either body,
// or the frame's own fallback when the card's details failed its kind's
// schema. Drawing follows the official stylesheets' geometry, which style.go
// carries.
//
// Draw expects a presentation of an admitted card; a caller with no cards
// draws none at all (Empty, ui-action-cards/src/client/Card.tsx:97-102).
func Draw(c *ui.Context, deps Deps, p Presentation) ui.Element {
	pal := deps.palette()
	card := ui.Column(c).
		Background(pal.BgLayer1).
		Border(CardBorderWidth, pal.BorderL2).
		Radius(RadiusLG).
		Clip().
		MarginY(CardMarginY).
		Key(p.CardID)
	card.Children(func() {
		switch {
		case p.Fallback:
			drawFallback(c, deps, pal, p)
		case p.Kind == KindPlugin:
			drawPlugin(c, deps, pal, p)
		default:
			drawCreation(c, deps, pal, p)
		}
	})
	return card
}

// drawFallback draws the frame's own body: the summary, a dismissed receipt and
// Not now (ui-action-cards/src/client/Card.tsx:129-156).
func drawFallback(c *ui.Context, deps Deps, pal Palette, p Presentation) {
	body := ui.Column(c).Padding(CardBodyPaddingTop, CardBodyPaddingX, CardBodyPaddingBottom, CardBodyPaddingX)
	body.Children(func() {
		drawSummary(c, deps, pal, p)
		for _, line := range p.Lines {
			drawLine(c, pal, line, StatusGap, 0, false)
		}
		if p.Footer != nil && len(p.Footer.Actions) > 0 {
			drawFooterActions(c, deps, pal, p.Footer.Actions, CreationFooterGap)
		}
	})
}

// drawSummary draws the frame's title and folded brief
// (ui-action-cards/src/client/Card.tsx:115-118).
func drawSummary(c *ui.Context, deps Deps, pal Palette, p Presentation) {
	ui.Text(c, p.Title).FontSize(TitleSize).FixedLineHeight(TitleLine).
		FontWeight(TitleWeight).TextColor(pal.LabelPrimary)
	drawFolded(c, pal, foldedText{
		Text: p.Brief, Preview: p.BriefPreview, Folded: p.BriefFolded, Expanded: p.BriefExpanded,
		ExpandLabel: Text(NamespaceFrame, KeyExpandBrief), CollapseLabel: Text(NamespaceFrame, KeyCollapseBrief),
	}, deps.OnToggleBrief)
}

// foldedText is one folded paragraph with its toggle labels.
type foldedText struct {
	Text          string
	Preview       string
	Folded        bool
	Expanded      bool
	ExpandLabel   string
	CollapseLabel string
}

// drawFolded draws a paragraph that shortens past the preview budget, with the
// toggle that shows the whole text (ui-action-cards/src/client/Card.tsx:61-65).
func drawFolded(c *ui.Context, pal Palette, folded foldedText, onToggle func()) {
	text := folded.Text
	if folded.Folded && !folded.Expanded {
		text = folded.Preview
	}
	ui.Text(c, text).FontSize(BodyTextSize).FixedLineHeight(BodyTextLine).
		TextColor(pal.LabelSecondary).PreserveSpaces().Margin(DescriptionGap, 0, 0, 0).Key(folded.Text)
	if !folded.Folded {
		return
	}
	toggle := ui.ButtonBase(c).MinHeight(ToggleMinHeight).PaddingX(0).FontSize(SmallTextSize).
		FixedLineHeight(ButtonLineHeight).TextColor(pal.LabelSecondary).Cursor(ui.CursorPointer).
		Label(toggleLabel(folded)).Expanded(folded.Expanded).FocusRing(true).
		Margin(DescriptionGap, 0, 0, 0)
	toggle.Children(func() {
		ui.Text(c, toggleLabel(folded))
	})
	if toggle.Clicked() && onToggle != nil {
		onToggle()
	}
}

// toggleLabel names the folded text's toggle.
func toggleLabel(folded foldedText) string {
	if folded.Expanded {
		return folded.CollapseLabel
	}
	return folded.ExpandLabel
}

// drawCreation draws the personalized page body: header with the cost notice,
// then the summary, the starting content, the status lines and either the
// open controls or the settled placement
// (ui-creation-recommendations/src/client/Card.tsx:105-158).
func drawCreation(c *ui.Context, deps Deps, pal Palette, p Presentation) {
	header := ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().
		GapX(HeaderGapX).GapY(HeaderGapY).
		Padding(CreationHeaderPaddingTop, CardBodyPaddingX, 0, CardBodyPaddingX)
	header.Children(func() {
		heading := ui.Row(c).AlignItems(ui.Center).Gap(HeadingGap)
		heading.Children(func() {
			ui.Text(c, p.Heading).FontSize(SmallTextSize).FixedLineHeight(HeaderLine).TextColor(pal.LabelSecondary)
			if p.Info != nil {
				drawInfoButton(c, deps, pal, p.Info)
			}
		})
		if p.PhaseText != "" {
			ui.Text(c, p.PhaseText).Role(ui.RoleStatus).FontSize(SmallTextSize).
				FixedLineHeight(HeaderLine).TextColor(pal.LabelPrimary)
		}
	})
	if p.Info != nil && p.Info.Open {
		drawInfoPanel(c, pal, p.Info)
	}
	body := ui.Column(c).Padding(CardBodyPaddingTop, CardBodyPaddingX, CardBodyPaddingBottom, CardBodyPaddingX)
	body.Children(func() {
		drawSummary(c, deps, pal, p)
		if p.Initial != nil {
			drawContent(c, deps, pal, *p.Initial)
		}
		for _, line := range p.Lines {
			drawLine(c, pal, line, StatusGap, 0, false)
		}
		if p.Controls != nil {
			drawControls(c, deps, pal, *p.Controls)
			return
		}
		if p.Placement != nil {
			drawPlacement(c, deps, pal, *p.Placement)
		}
	})
}

// drawInfoButton draws the 28 DIP warning-triangle button that opens the cost
// notice (ui-creation-recommendations/src/client/Card.tsx:107-115).
func drawInfoButton(c *ui.Context, deps Deps, pal Palette, info *CostNotice) {
	button := ui.ButtonBase(c).Size(InfoButtonWidth, ButtonHeightSM).Padding(0).
		Radius(RadiusSM).Background(ui.Transparent).TextColor(pal.LabelSecondary).
		Label(info.Label).Tooltip(info.Label).Expanded(info.Open).FocusRing(true).
		Cursor(ui.CursorPointer)
	button.Children(func() {
		if icon := deps.icon(info.Icon); icon != nil {
			ui.Box(c).Size(IconSize, IconSize).Center().Children(func() {
				ui.Icon(c, icon).Size(IconSize, IconSize)
			})
		}
	})
	if button.Clicked() && deps.OnOpenInfo != nil {
		deps.OnOpenInfo()
	}
}

// drawInfoPanel draws the cost notice below the header
// (ui-creation-recommendations/src/client/Card.tsx:119-124).
func drawInfoPanel(c *ui.Context, pal Palette, info *CostNotice) {
	panel := ui.Column(c).Background(pal.BgModulePlatform).Radius(RadiusMD).
		Margin(InfoMargin, CardBodyPaddingX, 0, CardBodyPaddingX).
		Padding(InfoPadding).GapY(InfoLineGap).Role(ui.RoleRegion).Label(info.Label)
	panel.Children(func() {
		for _, line := range info.Lines {
			paragraph := ui.Text(c, line.Text).FontSize(BodyTextSize).FixedLineHeight(BodyTextLine).
				TextColor(pal.LabelSecondary)
			if line.Bold {
				paragraph = paragraph.FontWeight(InfoWeight)
			}
		}
	})
}

// drawContent draws the page's starting content, folded like the frame's brief
// (ui-creation-recommendations/src/client/Card.tsx:127-130).
func drawContent(c *ui.Context, deps Deps, pal Palette, content ContentBlock) {
	block := ui.Column(c).Margin(ContentGap, 0, 0, 0)
	block.Children(func() {
		ui.Text(c, content.Label).FontSize(SmallTextSize).FixedLineHeight(SmallTextLine).TextColor(pal.LabelSecondary)
		drawFolded(c, pal, foldedText{
			Text: content.Text, Preview: content.Preview, Folded: content.Folded, Expanded: content.Expanded,
			ExpandLabel: content.ExpandLabel, CollapseLabel: content.CollapseLabel,
		}, deps.OnToggleContent)
	})
}

// drawControls draws the open creation card's picker, written placement and
// footer (ui-creation-recommendations/src/client/Card.tsx:134-151).
func drawControls(c *ui.Context, deps Deps, pal Palette, controls Controls) {
	section := ui.Column(c).GapY(ControlsGap).
		Margin(ControlsTop, 0, 0, 0).Padding(ControlsPaddingTop, 0, 0, 0).
		Border(CardBorderWidth, ui.Transparent).
		InsetShadow(0, -CardBorderWidth, 0, 0, pal.BorderL1)
	section.Children(func() {
		row := ui.Row(c).AlignItems(ui.Center).Gap(LocationGap)
		row.Children(func() {
			ui.Text(c, controls.Label).FontSize(SmallTextSize).FixedLineHeight(SmallTextLine).
				TextColor(pal.LabelSecondary)
			drawPicker(c, deps, pal, controls)
		})
		if controls.Custom != nil {
			drawCustom(c, deps, pal, *controls.Custom)
		}
		drawFooterActions(c, deps, pal, controls.Actions, CreationFooterGap)
	})
}

// drawPicker draws the location picker's outline button with its chevron
// (ui-creation-recommendations/src/client/Card.tsx:56-60).
func drawPicker(c *ui.Context, deps Deps, pal Palette, controls Controls) {
	button := ui.ButtonBase(c).Height(ButtonHeightSM).PaddingX(ButtonPaddingX).
		Radius(RadiusSM).Gap(LocationButtonGap).
		FontSize(LocationButtonSize).FixedLineHeight(ButtonLineHeight).
		Border(CardBorderWidth, ui.Transparent).
		InsetShadow(0, 0, 0, CardBorderWidth, pal.BorderL2).
		Background(ui.Transparent).TextColor(pal.LabelPrimary).
		Label(controls.Label + ": " + controls.Value).
		HasPopup(ui.PopupMenu).Cursor(ui.CursorPointer)
	if controls.Disabled {
		button = button.Disabled(true).Opacity(0.4).Cursor(ui.CursorNotAllowed)
	}
	button.Children(func() {
		ui.Text(c, controls.Value)
		if icon := deps.icon(controls.Icon); icon != nil {
			ui.Box(c).Size(IconSize, IconSize).Center().Children(func() {
				ui.Icon(c, icon).Size(IconSize, IconSize)
			})
		}
	})
	if !controls.Disabled && button.Clicked() && deps.OnOpenPicker != nil {
		deps.OnOpenPicker()
	}
}

// drawCustom draws the written-placement textarea
// (ui-creation-recommendations/src/client/Card.tsx:139-143).
func drawCustom(c *ui.Context, deps Deps, pal Palette, field CustomField) {
	column := ui.Column(c).GapY(CustomGap).Grow(1)
	column.Children(func() {
		ui.Text(c, field.Label).FontSize(SmallTextSize).FixedLineHeight(SmallTextLine).
			TextColor(pal.LabelSecondary)
		area := ui.TextArea(c, field.Value).
			Placeholder(field.Placeholder).
			MaxLength(field.MaxLength).
			MinHeight(CustomMinHeight).
			Padding(CustomPaddingY, CustomPaddingX).
			Border(CardBorderWidth, pal.BorderL4).
			Radius(RadiusMD).
			Background(pal.BgLayer1).
			TextColor(pal.LabelPrimary).
			FontSize(BodyTextSize).
			FixedLineHeight(BodyTextLine)
		area.Label(field.Label)
		if field.Disabled {
			area = area.Disabled(true)
			return
		}
		if area.Changed() && field.Value != nil && deps.OnCustomText != nil {
			deps.OnCustomText(*field.Value)
		}
	})
}

// drawPlacement draws the settled creation receipt: the recorded placement and
// the one action the phase offers
// (ui-creation-recommendations/src/client/Card.tsx:152-157).
func drawPlacement(c *ui.Context, deps Deps, pal Palette, placement Placement) {
	row := ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().
		Gap(PlacementGap).Margin(PlacementTop, 0, 0, 0).Padding(PlacementPaddingTop, 0, 0, 0).
		Border(CardBorderWidth, ui.Transparent).
		InsetShadow(0, -CardBorderWidth, 0, 0, pal.BorderL1)
	row.Children(func() {
		ui.Text(c, placement.Text).FontSize(SmallTextSize).FixedLineHeight(SmallTextLine).
			TextColor(pal.LabelSecondary)
		if len(placement.Actions) > 0 {
			actions := ui.Row(c).AlignItems(ui.Center).Gap(ActionsGap)
			actions.Children(func() {
				for _, action := range placement.Actions {
					drawAction(c, deps, pal, action)
				}
			})
		}
	})
}

// drawPlugin draws the official plugin body: header with the official badge,
// the details target, the status lines and the scope footer
// (ui-plugin-recommendations/src/client/Card.tsx:129-158).
func drawPlugin(c *ui.Context, deps Deps, pal Palette, p Presentation) {
	header := ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(PluginHeaderGap).
		Padding(PluginHeaderPaddingY, CardBodyPaddingX).Background(pal.BgModulePlatform)
	header.Children(func() {
		ui.Text(c, p.Heading).FontSize(SmallTextSize).FixedLineHeight(HeaderLine).TextColor(pal.LabelSecondary)
		if p.Badge != "" {
			ui.Text(c, p.Badge).FontSize(SmallTextSize).FixedLineHeight(HeaderLine).TextColor(pal.LabelSecondary)
		}
	})
	body := ui.Column(c).Padding(PluginBodyPadding).Busy(p.Loading)
	body.Children(func() {
		if p.Detail != nil {
			drawDetail(c, deps, pal, *p.Detail)
		}
		for _, line := range p.Lines {
			drawLine(c, pal, line, PluginStatusGap, PluginStatusPaddingTop, true)
		}
		if p.Footer == nil {
			return
		}
		footer := ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().
			Gap(FooterGap).Margin(PluginFooterGap, 0, 0, 0).Padding(PluginFooterPaddingTop, 0, 0, 0).
			Border(CardBorderWidth, ui.Transparent).
			InsetShadow(0, -CardBorderWidth, 0, 0, pal.BorderL1)
		footer.Children(func() {
			ui.Text(c, p.Footer.Scope).FontSize(SmallTextSize).FixedLineHeight(HeaderLine).
				TextColor(pal.LabelSecondary)
			actions := ui.Row(c).AlignItems(ui.Center).Gap(ActionsGap)
			actions.Children(func() {
				for _, action := range p.Footer.Actions {
					drawAction(c, deps, pal, action)
				}
			})
		})
	})
}

// drawDetail draws the plugin card's details target: the catalog title and
// description as one button that opens the plugin's page, with the loading
// placeholder holding the description line before the first lookup returns
// (ui-plugin-recommendations/src/client/Card.tsx:132-138).
func drawDetail(c *ui.Context, deps Deps, pal Palette, detail DetailTarget) {
	button := ui.ButtonBase(c).Column().Padding(DetailsInset).Grow(1).
		Radius(DetailsRadius).AlignItems(ui.Start).GapY(DescriptionGap).
		Background(ui.Transparent).TextColor(pal.LabelPrimary).
		Label(detail.Label).FocusRing(true).FocusRingColor(pal.FocusRing).
		Cursor(ui.CursorPointer)
	if button.Hovered() {
		button = button.Background(pal.InteractiveBgHover)
	}
	button.Children(func() {
		ui.Text(c, detail.Title).FontSize(TitleSize).FixedLineHeight(TitleLine).
			FontWeight(TitleWeight).TextColor(pal.LabelPrimary)
		switch {
		case detail.HasDescription && !detail.Placeholder:
			ui.Text(c, detail.Description).FontSize(BodyTextSize).FixedLineHeight(BodyTextLine).
				TextColor(pal.LabelSecondary).Description(detail.Description)
		case detail.HasDescription:
			ui.Box(c).WidthPercent(PlaceholderWidthRatio * 100).Height(PlaceholderHeight).
				Radius(RadiusXS).Background(pal.BgSkeleton)
		}
	})
	if button.Clicked() && deps.OnOpenDetails != nil {
		deps.OnOpenDetails(detail.Plugin)
	}
}

// drawLine draws one status or alert line. The plugin body's lines carry their
// own top rule, while the frame's and creation body's lines are plain status
// text (ui-plugin-recommendations/src/client/Card.module.css:13,
// ui-creation-recommendations/src/client/Card.module.css:16).
func drawLine(c *ui.Context, pal Palette, line Line, gap, paddingTop float32, rule bool) {
	text := ui.Text(c, line.Text).FontSize(SmallTextSize).FixedLineHeight(SmallTextLine).
		TextColor(pal.LabelSecondary).Margin(gap, 0, 0, 0)
	if paddingTop > 0 {
		text = text.Padding(paddingTop, 0, 0, 0)
	}
	if rule {
		text = text.Border(CardBorderWidth, ui.Transparent).
			InsetShadow(0, -CardBorderWidth, 0, 0, pal.BorderL1)
	}
	if line.Alert {
		text = text.Role(ui.RoleAlert)
		return
	}
	text.Role(ui.RoleStatus)
}

// drawFooterActions draws a body's footer buttons, pushed to the end
// (ui-action-cards/src/client/Card.module.css:7,
// ui-plugin-recommendations/src/client/Card.module.css:12).
func drawFooterActions(c *ui.Context, deps Deps, pal Palette, actions []Action, gap float32) {
	row := ui.Row(c).Justify(ui.End).AlignItems(ui.Center).Gap(ActionsGap).Margin(gap, 0, 0, 0)
	row.Children(func() {
		for _, action := range actions {
			drawAction(c, deps, pal, action)
		}
	})
}

// drawAction draws one card button: the shared button's small size in its ghost
// or primary face, fading and refusing input while disabled.
func drawAction(c *ui.Context, deps Deps, pal Palette, action Action) {
	button := ui.ButtonBase(c).Height(ButtonHeightSM).PaddingX(ButtonPaddingX).
		Radius(RadiusSM).FontSize(ButtonFontSize).FixedLineHeight(ButtonLineHeight).
		Shrink(0).Gap(ButtonGap).Label(action.Label).FocusRing(true).
		FocusRingColor(pal.FocusRing)
	fill := ui.Transparent
	hover := pal.InteractiveBgHover
	foreground := pal.LabelPrimary
	if action.Variant == VariantPrimary {
		fill = pal.ButtonPrimaryFill
		hover = pal.ButtonPrimaryHover
		foreground = pal.LabelPrimaryForeground
	}
	if action.Disabled {
		button = button.Disabled(true).DimDisabled(false).Opacity(0.4).Cursor(ui.CursorNotAllowed)
	} else {
		button = button.Cursor(ui.CursorPointer)
		if button.Hovered() {
			fill = hover
		}
	}
	button = button.Background(fill).TextColor(foreground)
	button.Children(func() {
		ui.Text(c, action.Label)
	})
	if !action.Disabled && button.Clicked() {
		deps.dispatch(action.Verb)
	}
}
