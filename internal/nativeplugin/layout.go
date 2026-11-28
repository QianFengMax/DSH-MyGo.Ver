package nativeplugin

import (
	"github.com/egoist/mygo/ui"
)

// containerKind is the native container a style asks for.
type containerKind uint8

const (
	containerColumn containerKind = iota
	containerRow
	containerScrollVertical
	containerScrollHorizontal
)

// containerOf maps display, flexDirection and overflow onto one native
// container. The mapping is total for every value the style validator accepts;
// the error arm exists for styles set at run time through ctx.setStyle, which
// are validated by the same rules.
func containerOf(style *Style) (containerKind, error) {
	if style == nil {
		return containerColumn, nil
	}
	direction := "column"
	if style.Display != nil {
		switch *style.Display {
		case "flex", "inline-flex", "block", "inline":
			direction = "column"
			if *style.Display == "flex" || *style.Display == "inline-flex" {
				if style.FlexDirection != nil {
					direction = *style.FlexDirection
				} else {
					direction = "row"
				}
			}
		case "none":
			return containerColumn, nil
		case "contents":
			// A contents node has no box; materialize.go flattens its
			// children into the parent before asking for a container. This
			// arm keeps the mapping total for a style resolved at run time.
			return containerColumn, nil
		default:
			return containerColumn, irError(CodeLayout, "style.display", "display %q is not supported", *style.Display)
		}
	} else if style.FlexDirection != nil {
		direction = *style.FlexDirection
	}
	row := direction == "row" || direction == "row-reverse"
	if style.Overflow != nil {
		switch *style.Overflow {
		case "auto", "scroll":
			if row {
				return containerScrollHorizontal, nil
			}
			return containerScrollVertical, nil
		}
	}
	if row {
		return containerRow, nil
	}
	return containerColumn, nil
}

// hidden reports whether a style removes its node from the tree.
func hidden(style *Style) bool {
	return style != nil && style.Display != nil && *style.Display == "none"
}

// contents reports whether a style generates no box of its own: the node's
// children take its place in the parent's layout, as CSS's display:contents
// does. The node's other box styles do not apply, because there is no box.
func contents(style *Style) bool {
	return style != nil && style.Display != nil && *style.Display == "contents"
}

// fixed reports whether a style places its node in the window rather than in
// its IR parent: materialize.go builds the node inside ui.Overlay, and
// applyStyle turns the position absolute inside that overlay.
func fixed(style *Style) bool {
	return style != nil && style.Position != nil && style.Position.Kind == "fixed"
}

// reversed reports whether a flex direction lays its children out backwards.
func reversed(style *Style) bool {
	if style == nil || style.FlexDirection == nil {
		return false
	}
	return *style.FlexDirection == "row-reverse" || *style.FlexDirection == "column-reverse"
}

func alignOf(field, value string) (ui.Align, error) {
	switch value {
	case "flex-start":
		return ui.Start, nil
	case "center":
		return ui.Center, nil
	case "flex-end":
		return ui.End, nil
	case "stretch":
		return ui.Stretch, nil
	case "baseline":
		return ui.Baseline, nil
	}
	return ui.Start, irError(CodeLayout, "style."+field, "alignment %q is not supported", value)
}

func justifyOf(value string) (ui.Align, error) {
	switch value {
	case "flex-start":
		return ui.Start, nil
	case "center":
		return ui.Center, nil
	case "flex-end":
		return ui.End, nil
	case "space-between":
		return ui.SpaceBetween, nil
	case "space-around":
		return ui.SpaceAround, nil
	case "space-evenly":
		return ui.SpaceEvenly, nil
	}
	return ui.Start, irError(CodeLayout, "style.justifyContent", "justification %q is not supported", value)
}

// newContainer builds the native container one style asks for. The caller
// styles it afterwards; this only picks the kind, because the constructor is
// what fixes the child layout axis in the ui package.
func newContainer(c *ui.Context, style *Style) (ui.Element, containerKind, error) {
	kind, err := containerOf(style)
	if err != nil {
		return ui.Element{}, kind, err
	}
	switch kind {
	case containerRow:
		return ui.Row(c), kind, nil
	case containerScrollVertical:
		return ui.Scroll(c), kind, nil
	case containerScrollHorizontal:
		return ui.ScrollHorizontal(c), kind, nil
	}
	return ui.Column(c), kind, nil
}
