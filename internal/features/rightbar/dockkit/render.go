package dockkit

import "fmt"

// SlotWidth is the box between two chips: a 10px slot with a hairline down its
// centre, which a drag turns into the insertion caret so the chips around it
// never move (dockkit.module.css:323-330).
const SlotWidth = 10.0

// ChipBoxWidth is a chip at its floor in border-box terms: 80px of content plus
// 10px + 10px of padding (dockkit.module.css:357-366). It equals the width the
// room rule budgets for one chip (SPLIT_MINIMUMS.chip).
const ChipBoxWidth = TabMinWidth + 2*TabPaddingInline

// CloseControlSize is the chip's close control: a 20px icon button inset 4px
// from the chip's end, holding a 14px glyph (dockkit.module.css:410-430).
const CloseControlSize = 20.0

// Labels is every string the docking surface renders, already localized by the
// embedder. It is the Go projection of the official DockLabels
// (src/contract/adapter.ts:17): the kit owns no copy, and the locale dictionary
// lives with the embedder (ui-sidebar-right/client/locales.ts, keys `dock.*`).
type Labels struct {
	// EmptyPane is the body of a pane holding no tabs.
	EmptyPane string
	// SplitPane is the split control's label while splitting is allowed.
	SplitPane string
	// SplitPaneDisabled is the split control's label once the pane budget is
	// spent.
	SplitPaneDisabled string
	// SplitPaneNarrow is the split control's label while the pane is too narrow
	// for two working halves.
	SplitPaneNarrow string
	// CloseTab destroys a tab: the chip's close control and the menu's close
	// item.
	CloseTab string
	// AddTab is the strip's add control.
	AddTab string
	// DockFloat sends a floating panel back into the docked tree.
	DockFloat string
	// CloseFloat closes a floating panel.
	CloseFloat string
	// DropZone is the drop hint's caption for each body zone.
	DropZone map[DockZone]string
}

// Style carries the stylesheet values the embedder's toolkit needs to draw one
// element. Numeric fields hold dockkit.module.css's own pixels; token fields
// hold the unresolved design-token expression, because this package owns no
// colour and no radius. A zero numeric field means the stylesheet's default for
// that element, except the docked divider, whose zero layout width is its
// design.
type Style struct {
	// FlexGrow is the flex weight, used for the docked cells and the strip fill.
	FlexGrow float64
	// Width and Height are the element's box, where the stylesheet states one.
	Width  float64
	Height float64
	// MinWidth and MaxWidth bound a box that sizes to its content, such as a
	// chip.
	MinWidth float64
	MaxWidth float64
	// Padding, in CSS order.
	PadTop    float64
	PadRight  float64
	PadBottom float64
	PadLeft   float64
	// Gap is the row's spacing between children.
	Gap float64
	// FontSize and LineHeight are the type step.
	FontSize   float64
	LineHeight float64
	// Opacity, where a state dims the element (a dragged chip).
	Opacity float64
	// Radius is the corner token, such as var(--dsw-radius-sm).
	Radius string
	// Background, Color, and Shadow are token expressions.
	Background string
	Color      string
	Shadow     string
	// BorderWidth and BorderColor draw the element's hairline, where it has one.
	BorderWidth float64
	BorderColor string
	// Hidden marks a control the stylesheet hides rather than disables.
	Hidden bool
	// Disabled marks a control the stylesheet draws inert.
	Disabled bool
}

// Element is one node of the render tree. Kind names the role in the official
// DOM terms, Key is a stable identity for the embedder's diff, and Data holds
// the data-dockkit-* attributes the official components write.
type Element struct {
	// Kind is one of the element kinds this package renders.
	Kind string
	// Key is a stable identity for a keyed diff; empty when the element needs
	// none.
	Key string
	// Rect is the element's box in viewport coordinates.
	Rect Rect
	// Layer is the stacking level: LayerDock, LayerDockFullscreen, LayerFloat,
	// or LayerMenu.
	Layer int
	// Z orders elements inside one layer.
	Z int
	// Style carries the stylesheet values.
	Style Style
	// Text is the element's own text, already localized.
	Text string
	// A11y is the accessible name, already localized.
	A11y string
	// Data holds the official data attributes, by name without the prefix.
	Data map[string]string
	// Children are the element's children in draw order.
	Children []Element
}

// Element kinds, named after the official component structure
// (src/components/DockSurface.tsx, PaneTree.tsx, TabPanel.tsx,
// FloatLayer.tsx).
const (
	// ElSurface is the docked surface box.
	ElSurface = "surface"
	// ElSplit is one split's flex run.
	ElSplit = "split"
	// ElCell is one split child's flex cell.
	ElCell = "cell"
	// ElDivider is a split divider: zero layout width, a hairline on the seam,
	// and an 8px pointer band across it.
	ElDivider = "divider"
	// ElPane is one docked pane box.
	ElPane = "pane"
	// ElStrip is a pane's or floating panel's tab strip row.
	ElStrip = "strip"
	// ElChips is the strip's chip box, the row's one shrinking part.
	ElChips = "chips"
	// ElChip is one tab's chip.
	ElChip = "tab"
	// ElSlot is the box between two chips.
	ElSlot = "slot"
	// ElStripFill is the strip's free space.
	ElStripFill = "stripFill"
	// ElAddTab is the strip's add control.
	ElAddTab = "addTab"
	// ElSplitControl is the strip's split control.
	ElSplitControl = "splitControl"
	// ElCloseControl is a chip's close control.
	ElCloseControl = "closeControl"
	// ElBody is a pane's or floating panel's body box.
	ElBody = "body"
	// ElEmpty is the empty-pane notice.
	ElEmpty = "empty"
	// ElFloat is one floating panel.
	ElFloat = "float"
	// ElFloatHeader is a floating panel's move grip: the strip row.
	ElFloatHeader = "floatHeader"
	// ElFloatTitle is the one unclosable chip a floating panel's header shows.
	ElFloatTitle = "floatTitle"
	// ElDockControl is the floating header's send-back control.
	ElDockControl = "dockControl"
	// ElFloatClose is the floating header's close control.
	ElFloatClose = "floatClose"
	// ElResize is the floating panel's bottom-right resize corner.
	ElResize = "resize"
	// ElMenu is the tab context menu.
	ElMenu = "menu"
	// ElMenuItem is one row of the tab context menu.
	ElMenuItem = "menuItem"
	// ElDropScrim is the drop preview's translucent ground over a pane body.
	ElDropScrim = "dropScrim"
	// ElDropHint is one landing region's frame.
	ElDropHint = "dropHint"
	// ElDropHintCard is the dashed card a landing region draws.
	ElDropHintCard = "dropHintCard"
)

// RenderInput is everything Render needs beyond the layout: the viewport, the
// docked surface's box, the localized labels, and two content callbacks. The
// content callbacks are the only dependency the renderer takes on its
// embedder: a tab body arrives as already-built elements, so this package
// imports no widget toolkit and no root package.
type RenderInput struct {
	// Bounds is the viewport region floating panels are projected into.
	Bounds FloatBounds
	// Area is the docked surface's box, measured by the embedder.
	Area Rect
	// Labels holds every string the surface renders.
	Labels Labels
	// TabBody builds one tab's body elements; nil draws an empty body.
	TabBody func(tab TabRecord) []Element
	// TabTitle builds a chip's title content; nil draws the record's Title.
	TabTitle func(tab TabRecord) []Element
	// BudgetSpent reports that the docked pane budget is spent, so split
	// controls read disabled rather than merely absent.
	BudgetSpent bool
	// Room is the room rule's latest reading per pane; a pane absent from the
	// map fits, as an unmeasured pane does.
	Room map[PaneID]HalvesFit
	// HideSplitWhenBlocked hides a blocked split control instead of drawing it
	// disabled (DockSurfaceProps.hideSplitWhenBlocked).
	HideSplitWhenBlocked bool
	// DraggingTabID marks the chip a drag is carrying, drawn at half opacity.
	DraggingTabID TabID
}

// Frame is the render tree of one docking surface: the docked tree (nil while
// the docked area is collapsed), the floating panels bottom-to-top, and the
// optional tab menu.
type Frame struct {
	// Dock is the docked surface; nil when the docked area is collapsed.
	Dock *Element
	// Floats are the floating panels, bottom-to-top.
	Floats []Element
	// Menu is the tab context menu, when one is open.
	Menu *Element
}

// MenuItem is one row of the tab context menu.
type MenuItem struct {
	// Label is the row's text, already localized.
	Label string
	// Disabled draws the row inert.
	Disabled bool
}

// MenuInput opens the tab context menu at a viewport point.
type MenuInput struct {
	// X and Y are the viewport position of the menu's top-left corner.
	X float64
	Y float64
	// Items are the rows, top to bottom.
	Items []MenuItem
}

// Render builds the render tree of one docking surface.
//
// The docked tree is drawn only while the docked area is expanded; floating
// panels draw whether or not it is (src/components/TabLayout.tsx:45). Every
// rectangle comes from DockNodeRects or FloatBoxes, so a caller can assert the
// whole frame against the viewport without a browser.
//
// menu is optional: nil leaves Frame.Menu nil.
func Render(state LayoutState, input RenderInput, menu *MenuInput) (Frame, error) {
	frame := Frame{}
	if state.Expanded {
		dock, err := renderDock(state, input)
		if err != nil {
			return Frame{}, err
		}
		frame.Dock = &dock
	}
	floats, err := renderFloats(state, input)
	if err != nil {
		return Frame{}, err
	}
	frame.Floats = floats
	if menu != nil && len(menu.Items) > 0 {
		built := renderMenu(*menu)
		frame.Menu = &built
	}
	return frame, nil
}

// renderDock builds the docked surface: one element per split and pane, sized
// by the layout resolution.
func renderDock(state LayoutState, input RenderInput) (Element, error) {
	rects, err := DockNodeRects(state, input.Area)
	if err != nil {
		return Element{}, err
	}
	boxes, err := DockBoxes(state, input.Area)
	if err != nil {
		return Element{}, err
	}
	byPane := make(map[PaneID]PaneBox, len(boxes))
	for _, box := range boxes {
		byPane[box.PaneID] = box
	}
	layer := LayerDock
	if state.Mode == ModeFullscreen {
		layer = LayerDockFullscreen
	}
	root, err := renderDockNode(state, state.RootID, rects, byPane, input, layer)
	if err != nil {
		return Element{}, err
	}
	return Element{
		Kind:     ElSurface,
		Rect:     input.Area,
		Layer:    layer,
		Style:    Style{Background: "var(--dsw-alias-bg-base)"},
		Data:     map[string]string{"dockkit-surface": ""},
		Children: []Element{root},
	}, nil
}

// renderDockNode builds one node of the docked tree: a pane draws itself, a
// split draws its children with a divider between each pair.
func renderDockNode(
	state LayoutState,
	id NodeID,
	rects map[NodeID]Rect,
	byPane map[PaneID]PaneBox,
	input RenderInput,
	layer int,
) (Element, error) {
	node, err := GetNode(state, id)
	if err != nil {
		return Element{}, err
	}
	if pane, ok := node.(PaneNode); ok {
		box, found := byPane[pane.ID]
		if !found {
			return Element{}, fmt.Errorf("dockkit: pane %s has no box", pane.ID)
		}
		return renderPane(state, pane, box, input, layer), nil
	}
	split := node.(SplitNode)
	element := Element{
		Kind:  ElSplit,
		Key:   string(split.ID),
		Rect:  rects[id],
		Layer: layer,
		Style: Style{FlexGrow: 1},
		Data: map[string]string{
			"dockkit-split": string(split.ID),
			"axis":          split.Axis.String(),
		},
	}
	for i, child := range split.Children {
		if i > 0 {
			divider := DividerFromRects(split, i-1, rects[split.Children[i-1]], rects[child])
			element.Children = append(element.Children, Element{
				Kind:  ElDivider,
				Key:   fmt.Sprintf("%s:%d", split.ID, i-1),
				Rect:  divider.Hit,
				Layer: layer,
				Z:     1,
				Style: Style{BorderWidth: 0.5, BorderColor: "var(--dsw-alias-border-l4)"},
				Data: map[string]string{
					"dockkit-divider": fmt.Sprintf("%s:%d", split.ID, i-1),
					"seam":            fmt.Sprintf("%g,%g", divider.Seam.X, divider.Seam.Y),
				},
			})
		}
		childElement, err := renderDockNode(state, child, rects, byPane, input, layer)
		if err != nil {
			return Element{}, err
		}
		element.Children = append(element.Children, Element{
			Kind:     ElCell,
			Key:      string(child),
			Rect:     rects[child],
			Layer:    layer,
			Style:    Style{FlexGrow: split.Sizes[i]},
			Data:     map[string]string{"dockkit-cell": fmt.Sprintf("%s:%d", split.ID, i)},
			Children: []Element{childElement},
		})
	}
	return element, nil
}

// renderPane builds one docked pane: its strip with chips and controls, then
// its body.
func renderPane(state LayoutState, pane PaneNode, box PaneBox, input RenderInput, layer int) Element {
	element := Element{
		Kind:  ElPane,
		Key:   string(pane.ID),
		Rect:  box.Rect,
		Layer: layer,
		Style: Style{Background: "var(--dsw-alias-bg-base)"},
		Data: map[string]string{
			"dockkit-pane":   string(pane.ID),
			"dockkit-column": fmt.Sprintf("%d", box.Column),
			"dockkit-host":   "dock",
		},
	}
	element.Children = append(element.Children, renderStrip(state, pane, box, input, layer))
	element.Children = append(element.Children, renderBody(state, pane, box.Body, input, layer))
	return element
}

// renderStrip builds a pane's tab strip row: the chips, the fill, the add
// control, and the split control.
func renderStrip(state LayoutState, pane PaneNode, box PaneBox, input RenderInput, layer int) Element {
	strip := Element{
		Kind:  ElStrip,
		Key:   "strip:" + string(pane.ID),
		Rect:  box.Strip,
		Layer: layer,
		Style: Style{
			Height:   StripHeight,
			PadTop:   StripPaddingTop,
			PadRight: StripPaddingEnd,
			PadLeft:  StripPaddingStart,
			Gap:      StripGap,
		},
		Data: map[string]string{"dockkit-strip": string(pane.ID)},
	}
	chips := Element{
		Kind:  ElChips,
		Key:   "chips:" + string(pane.ID),
		Rect:  box.ChipRow,
		Layer: layer,
		Style: Style{Height: TabHeight},
		Data:  map[string]string{"dockkit-strip-tabs": string(pane.ID)},
	}
	x := box.ChipRow.X
	for i, tabID := range pane.Tabs {
		if i > 0 {
			x += StripGap
			chips.Children = append(chips.Children, Element{
				Kind:  ElSlot,
				Key:   fmt.Sprintf("slot:%s:%d", pane.ID, i),
				Rect:  Rect{X: x, Y: box.ChipRow.Y, Width: SlotWidth, Height: TabHeight},
				Layer: layer,
				Style: Style{Width: SlotWidth, Height: TabHeight},
			})
			x += SlotWidth + StripGap
		}
		chips.Children = append(chips.Children, renderChip(state, pane, tabID, Rect{
			X: x, Y: box.ChipRow.Y, Width: ChipBoxWidth, Height: TabHeight,
		}, input, layer))
		x += ChipBoxWidth
	}
	strip.Children = append(strip.Children, chips)

	splitX := box.ChipRow.Right() - StripControlSize
	addX := splitX - StripGap - StripControlSize
	strip.Children = append(strip.Children, Element{
		Kind:  ElStripFill,
		Key:   "fill:" + string(pane.ID),
		Rect:  Rect{X: x + StripGap, Y: box.ChipRow.Y, Width: maxFloat(0, addX-StripGap-x-StripGap), Height: TabHeight},
		Layer: layer,
		Style: Style{FlexGrow: 1},
		Data:  map[string]string{"dockkit-strip-fill": string(pane.ID)},
	})
	strip.Children = append(strip.Children, Element{
		Kind:  ElAddTab,
		Key:   "add:" + string(pane.ID),
		Rect:  Rect{X: addX, Y: box.ChipRow.Y, Width: StripControlSize, Height: StripControlSize},
		Layer: layer,
		Style: Style{Width: StripControlSize, Height: StripControlSize, Radius: "var(--dsw-radius-sm)"},
		A11y:  input.Labels.AddTab,
		Data:  map[string]string{"dockkit-add-tab": string(pane.ID)},
	})
	strip.Children = append(strip.Children, renderSplitControl(pane, Rect{
		X: splitX, Y: box.ChipRow.Y, Width: StripControlSize, Height: StripControlSize,
	}, input, layer))
	return strip
}

// SplitBlock names why a pane's split control is blocked: the pane budget
// first, then the pane's own width (DockSurface.tsx:221).
type SplitBlock int

// Split control blocks.
const (
	// SplitAllowed means the control is live.
	SplitAllowed SplitBlock = iota
	// SplitBlockedBudget means the docked pane budget is spent.
	SplitBlockedBudget
	// SplitBlockedWidth means the pane is too narrow for two working halves.
	SplitBlockedWidth
)

// SplitBlockOf reports why a pane cannot split right now: the budget first, then
// its own width, the official splitBlock order
// (src/components/DockSurface.tsx:221).
func SplitBlockOf(pane PaneNode, input RenderInput) SplitBlock {
	if input.BudgetSpent {
		return SplitBlockedBudget
	}
	if fit, measured := input.Room[pane.ID]; measured && !fit.Row {
		return SplitBlockedWidth
	}
	return SplitAllowed
}

// renderSplitControl builds a pane's split control, labelled for the reason it
// is blocked.
func renderSplitControl(pane PaneNode, rect Rect, input RenderInput, layer int) Element {
	element := Element{
		Kind:  ElSplitControl,
		Key:   "split:" + string(pane.ID),
		Rect:  rect,
		Layer: layer,
		Style: Style{Width: StripControlSize, Height: StripControlSize, Radius: "var(--dsw-radius-sm)"},
		A11y:  input.Labels.SplitPane,
		Data:  map[string]string{"dockkit-split-button": string(pane.ID)},
	}
	switch SplitBlockOf(pane, input) {
	case SplitBlockedBudget:
		element.A11y = input.Labels.SplitPaneDisabled
		element.Style.Disabled = true
	case SplitBlockedWidth:
		element.A11y = input.Labels.SplitPaneNarrow
		element.Style.Disabled = true
	}
	if element.Style.Disabled && input.HideSplitWhenBlocked {
		// A hidden control owns no box; the chips recover its footprint.
		element.Style.Hidden = true
		element.Rect = Rect{}
		element.Data["dockkit-split-blocked"] = ""
	}
	return element
}

// renderChip builds one tab's chip: its title and, over the title's end, the
// close control.
func renderChip(state LayoutState, pane PaneNode, tabID TabID, rect Rect, input RenderInput, layer int) Element {
	tab, err := GetTab(state, tabID)
	active := pane.ActiveTabID == tabID
	chip := Element{
		Kind:  ElChip,
		Key:   string(tabID),
		Rect:  rect,
		Layer: layer,
		Style: Style{
			Width: ChipBoxWidth, Height: TabHeight, MinWidth: TabMinWidth, MaxWidth: TabMaxWidth,
			PadLeft: TabPaddingInline, PadRight: TabPaddingInline,
			FontSize: TabFontSize, LineHeight: 1, Radius: "var(--dsw-radius-sm)",
			Color: "var(--dsw-alias-label-secondary)",
		},
		Data: map[string]string{"dockkit-tab": string(tabID)},
	}
	if active {
		chip.Style.Color = "var(--dsw-alias-label-primary)"
		chip.Style.Background = "var(--dsw-alias-markdown-tag)"
		chip.Data["active"] = ""
	}
	if input.DraggingTabID == tabID {
		chip.Style.Opacity = 0.5
	}
	if err == nil && input.TabTitle != nil {
		chip.Children = append(chip.Children, input.TabTitle(tab)...)
	} else if err == nil {
		chip.Text = tab.Title
	}
	chip.Children = append(chip.Children, Element{
		Kind:  ElCloseControl,
		Key:   "close:" + string(tabID),
		Rect:  Rect{X: rect.Right() - 4 - CloseControlSize, Y: rect.Y + 4, Width: CloseControlSize, Height: CloseControlSize},
		Layer: layer,
		Style: Style{Width: CloseControlSize, Height: CloseControlSize, Radius: "var(--dsw-radius-sm)", Color: "var(--dsw-alias-label-tertiary)"},
		A11y:  input.Labels.CloseTab,
		Data:  map[string]string{"dockkit-tab-close": string(tabID)},
	})
	return chip
}

// renderBody builds the body under a strip: the selected tab's content, or the
// empty-pane notice.
func renderBody(state LayoutState, pane PaneNode, rect Rect, input RenderInput, layer int) Element {
	body := Element{
		Kind:  ElBody,
		Key:   "body:" + string(pane.ID),
		Rect:  rect,
		Layer: layer,
		Data:  map[string]string{"dockkit-pane-body": string(pane.ID)},
	}
	if pane.ActiveTabID == "" {
		body.Children = append(body.Children, Element{
			Kind:  ElEmpty,
			Key:   "empty:" + string(pane.ID),
			Rect:  rect.Inset(EmptyBodyPadding, EmptyBodyPadding, EmptyBodyPadding, EmptyBodyPadding),
			Layer: layer,
			Style: Style{
				FontSize: EmptyBodyFontSize, PadTop: EmptyBodyPadding, PadLeft: EmptyBodyPadding,
				Color: "var(--dsw-alias-label-tertiary)",
			},
			Text: input.Labels.EmptyPane,
		})
		return body
	}
	if tab, err := GetTab(state, pane.ActiveTabID); err == nil && input.TabBody != nil {
		body.Children = append(body.Children, input.TabBody(tab)...)
	}
	return body
}

// renderFloats builds the floating layer, bottom-to-top.
func renderFloats(state LayoutState, input RenderInput) ([]Element, error) {
	boxes, err := FloatBoxes(state, input.Bounds)
	if err != nil {
		return nil, err
	}
	out := make([]Element, 0, len(boxes))
	for _, box := range boxes {
		pane, err := GetPane(state, box.PaneID.NodeID())
		if err != nil {
			return nil, err
		}
		tabID, err := OnlyTabID(pane)
		if err != nil {
			return nil, err
		}
		tab, tabErr := GetTab(state, tabID)
		panel := Element{
			Kind:  ElFloat,
			Key:   string(box.PaneID),
			Rect:  box.Rect,
			Layer: LayerFloat,
			Z:     FloatZ(box.Depth, len(boxes), false),
			Style: Style{
				Radius:     "var(--dsw-radius-panel)",
				Background: "var(--dsw-alias-bg-layer-2)",
				Shadow:     "var(--dsw-elevation-prominent)",
			},
			Data: map[string]string{"dockkit-float": string(box.PaneID)},
		}
		if state.ActivePaneID == box.PaneID {
			panel.Data["dockkit-float-active"] = ""
		}
		header := Element{
			Kind:  ElFloatHeader,
			Key:   "floatHeader:" + string(box.PaneID),
			Rect:  box.Header,
			Layer: LayerFloat,
			Style: Style{
				Height: StripHeight, PadTop: StripPaddingTop, PadRight: StripPaddingEnd,
				PadLeft: StripPaddingStart, Gap: StripGap,
			},
			Data: map[string]string{"dockkit-float-grip": string(box.PaneID)},
		}
		if tabErr == nil {
			title := Element{
				Kind: ElFloatTitle,
				Key:  "floatTitle:" + string(tabID),
				Rect: Rect{
					X: box.Header.X + StripPaddingStart, Y: box.Header.Y + StripPaddingTop,
					Width: ChipBoxWidth, Height: TabHeight,
				},
				Layer: LayerFloat,
				Style: Style{
					Width: ChipBoxWidth, Height: TabHeight, MinWidth: TabMinWidth, MaxWidth: TabMaxWidth,
					PadLeft: TabPaddingInline, PadRight: TabPaddingInline,
					FontSize: TabFontSize, LineHeight: 1,
					Color: "var(--dsw-alias-label-primary)",
				},
			}
			if input.TabTitle != nil {
				title.Children = append(title.Children, input.TabTitle(tab)...)
			} else {
				title.Text = tab.Title
			}
			header.Children = append(header.Children, title)
		}
		closeX := box.Header.Right() - StripPaddingEnd - StripControlSize
		dockX := closeX - StripGap - StripControlSize
		controlY := box.Header.Y + StripPaddingTop
		header.Children = append(header.Children,
			Element{
				Kind:  ElDockControl,
				Key:   "dock:" + string(box.PaneID),
				Rect:  Rect{X: dockX, Y: controlY, Width: StripControlSize, Height: StripControlSize},
				Layer: LayerFloat,
				Style: Style{Width: StripControlSize, Height: StripControlSize},
				A11y:  input.Labels.DockFloat,
				Data:  map[string]string{"dockkit-float-dock": string(box.PaneID)},
			},
			Element{
				Kind:  ElFloatClose,
				Key:   "floatClose:" + string(box.PaneID),
				Rect:  Rect{X: closeX, Y: controlY, Width: StripControlSize, Height: StripControlSize},
				Layer: LayerFloat,
				Style: Style{Width: StripControlSize, Height: StripControlSize},
				A11y:  input.Labels.CloseFloat,
				Data:  map[string]string{"dockkit-float-close": string(box.PaneID)},
			},
		)
		panel.Children = append(panel.Children, header)
		if tabErr == nil {
			body := Element{
				Kind:  ElBody,
				Key:   "floatBody:" + string(box.PaneID),
				Rect:  box.Body,
				Layer: LayerFloat,
				Data:  map[string]string{"dockkit-float-body": string(box.PaneID)},
			}
			if input.TabBody != nil {
				body.Children = append(body.Children, input.TabBody(tab)...)
			}
			panel.Children = append(panel.Children, body)
		}
		panel.Children = append(panel.Children, Element{
			Kind:  ElResize,
			Key:   "resize:" + string(box.PaneID),
			Rect:  box.Resize,
			Layer: LayerFloat,
			Style: Style{BorderWidth: 1.5, BorderColor: "var(--dsw-alias-label-caption)"},
			Data:  map[string]string{"dockkit-float-resize": string(box.PaneID)},
		})
		out = append(out, panel)
	}
	return out, nil
}

// MenuItemHeight is one context-menu row's height: a 13px-minus-1 type step with
// 4px above and below (dockkit.module.css:565-573).
func MenuItemHeight() float64 {
	return MenuItemFontSize + 2*MenuItemBlock
}

// renderMenu builds the tab context menu at its viewport point. The menu is
// portalled beside the app root, so its layer is above every panel
// (dockkit.module.css:545-559).
func renderMenu(input MenuInput) Element {
	menu := Element{
		Kind:  ElMenu,
		Rect:  Rect{X: input.X, Y: input.Y, Width: MenuMinWidth},
		Layer: LayerMenu,
		Style: Style{
			MinWidth: MenuMinWidth, PadTop: MenuPadding, PadRight: MenuPadding,
			PadBottom: MenuPadding, PadLeft: MenuPadding,
			Radius: "var(--dsw-radius-md)", Background: "var(--dsw-alias-bg-layer-2)",
			BorderWidth: 0.5, BorderColor: "var(--dsw-alias-border-l2)",
		},
	}
	y := input.Y + MenuPadding
	for i, item := range input.Items {
		row := Element{
			Kind:  ElMenuItem,
			Key:   fmt.Sprintf("menuItem:%d", i),
			Rect:  Rect{X: input.X + MenuPadding, Y: y, Width: MenuMinWidth - 2*MenuPadding, Height: MenuItemHeight()},
			Layer: LayerMenu,
			Style: Style{
				PadTop: MenuItemBlock, PadBottom: MenuItemBlock,
				PadLeft: MenuItemInline, PadRight: MenuItemInline,
				FontSize: MenuItemFontSize, Radius: "var(--dsw-radius-md)",
				Color: "var(--dsw-alias-label-primary)",
			},
			Text: item.Label,
		}
		if item.Disabled {
			row.Style.Disabled = true
		}
		menu.Children = append(menu.Children, row)
		y += MenuItemHeight()
	}
	menu.Rect.Height = y - input.Y + MenuPadding
	return menu
}

// maxFloat keeps the render code readable without importing math for one call.
func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
