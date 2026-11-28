# Popover

<!-- preview popover 240 -->

`ui.Popover` shows a panel its function builds below an element, its
anchor, while a `*bool` is true; pressing outside it or Escape sets it to
false. The press goes on to what is under the pointer, as with the web's
popovers: a click on another button closes the popover and presses the
button, and one on the anchor closes it, as the anchor toggles it. Where
there is no room below the anchor, the panel shows above it, and it
follows the anchor as the window scrolls.

```go
more := ui.Button(c, "More ▾")
if more.Clicked() {
	app.menu = !app.menu
}
ui.Popover(c, more, &app.menu, func() {
	if ui.Button(c, "Rename").Clicked() {
		app.menu, app.renaming = false, true
	}
	if ui.Button(c, "Duplicate").Clicked() {
		app.menu = false
		app.duplicate()
	}
})
```

`Dismissed` reports the frame a press outside or Escape closed the popover;
one that must stay open sets the `*bool` back to true then.

A popover's elements follow its anchor as Tab moves, and as it closes with
the focus in it, it gives the focus back to the element that had it. See
[overlays](overlays.md).

For a menu of the system's, use a [menu button](menu-button.md); for an
element's menu drawn in the window, with the keys of a menu, a
[`PopoverMenu`](context-menu.md#drawn-in-the-window), or a
[`PopoverMenuButton`](menu-button.md#drawn-in-the-window) below a button;
for a tip, a
[tooltip](tooltip.md). A popover shows in its window: one that must
extend beyond the window's edges shows in a [flyout](../windows.md#flyouts),
a window of its own placed next to the anchor.

## Without a look

`ui.PopoverBase` is a popover without a look: its function styles the panel
and builds its content. A top margin keeps the panel apart from the anchor,
on either side:

```go
ui.PopoverBase(c, anchor, &app.open, func(panel ui.Element) {
	panel.Margin(6, 0, 0, 0).Padding(8).Radius(12).Background(t.Background).Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.2))
	app.filters(c)
})
```

The panel goes elsewhere with `AttachTo`: to the right of the anchor, its
middles lined up, and to the left where there is no room on the right:

```go
ui.PopoverBase(c, anchor, &app.open, func(panel ui.Element) {
	panel.AttachTo(anchor, ui.AnchorRight, ui.AnchorLeft).Margin(0, 0, 0, 6)
	app.details(c)
})
```

Popovers of your own, as a hover card, are built in an overlay with
`AttachTo` and `PressedOutside`: see [overlays](overlays.md#your-own-overlays).

## Holding a hover card open

`ui.PopoverBaseHover` is a `PopoverBase` that outlives the pointer leaving
its anchor, for a card the pointer can move onto. While the pointer is over
the anchor or the panel, the panel stays; after it leaves both, the panel
closes once the grace passed. That grace crosses the gap between a row and
its card, and a pointer that comes back within it keeps the card:

```go
ui.PopoverBaseHover(c, row, &app.cardOpen, 180*time.Millisecond, func(panel ui.Element) {
	panel.AttachTo(row, ui.AnchorEnd, ui.AnchorStart).MarginStart(8)
	panel.Column().Selectable().Children(func() { app.cardDetails(c) })
})
```

The caller keeps `*open` true across frames, as with `PopoverBase`, and builds
it every frame while the card is up. A press outside the panel and the anchor,
or Escape, still closes it at once. `PopoverBase` itself is unchanged.

See [custom widgets](custom-widgets.md).

## Accessibility

Assistive technology sees the panel as a popup after its anchor.
