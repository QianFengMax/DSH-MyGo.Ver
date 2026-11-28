package nativeplugin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// PositionTry preserves one named CSS position-try declaration in source order.
type PositionTry struct {
	Name        string  `json:"name"`
	Inset       *Inset  `json:"inset,omitempty"`
	AlignSelf   *string `json:"alignSelf,omitempty"`
	JustifySelf *string `json:"justifySelf,omitempty"`
}

func (p *PositionTry) UnmarshalJSON(data []byte) error {
	type plain PositionTry
	var value plain
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	if value.Inset != nil {
		var raw struct {
			Inset map[string]json.RawMessage `json:"inset"`
		}
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
		for field := range raw.Inset {
			if !insetFields[field] {
				return fmt.Errorf("position-try inset: unsupported key %q", field)
			}
		}
	}
	*p = PositionTry(value)
	return nil
}

func validAnchorName(name string) bool {
	if name == "none" {
		return true
	}
	if !strings.HasPrefix(name, "--") || len(name) == 2 {
		return false
	}
	for _, ch := range name[2:] {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-' || ch == '_') {
			return false
		}
	}
	return true
}

// controlTextLabel exposes the visible text of native Button children.
func (f *renderFrame) controlTextLabel(node *Node) string {
	var text strings.Builder
	var walk func(string)
	walk = func(id string) {
		child := f.rt.ir.Nodes[id]
		if child == nil {
			return
		}
		switch child.Kind {
		case KindText:
			if child.Expr == "" {
				text.WriteString(child.Value)
			} else {
				value, err := f.evaluate(id, child.Expr)
				if err != nil {
					f.fail(err)
					return
				}
				text.WriteString(textOf(value))
			}
		case KindElement, KindFragment:
			for _, id := range child.Children {
				walk(id)
			}
		case KindComponent:
			if primitiveRegistered(child.Ref) {
				for _, id := range child.Children {
					walk(id)
				}
			}
		case KindConditional:
			value, err := f.evaluate(id, child.Expr)
			if err != nil {
				f.fail(err)
				return
			}
			branch := 0
			if !truthy(value) {
				branch = 1
			}
			if branch < len(child.Children) {
				walk(child.Children[branch])
			}
		}
	}
	for _, id := range node.Children {
		walk(id)
	}
	return text.String()
}

func nativeSelfAlignment(value string) string {
	value = strings.TrimPrefix(value, "safe ")
	switch value {
	case "start":
		return "flex-start"
	case "end":
		return "flex-end"
	}
	return value
}

func validSelfAlignment(value string) bool {
	switch value {
	case "start", "end", "safe start", "safe end", "flex-start", "flex-end":
		return true
	}
	return false
}

func (s *Style) validateAnchors(path string) error {
	at := func(field string) string {
		if path == "" {
			return field
		}
		return path + "." + field
	}
	for _, field := range []struct {
		name  string
		value *string
	}{{"anchorName", s.AnchorName}, {"positionAnchor", s.PositionAnchor}} {
		if field.value != nil && !validAnchorName(*field.value) {
			return irError(CodeStyleValue, at(field.name), "expected one dashed anchor name or none")
		}
	}
	if s.JustifySelf != nil && !validSelfAlignment(*s.JustifySelf) {
		return irError(CodeStyleValue, at("justifySelf"), "unsupported self alignment %q", *s.JustifySelf)
	}
	names := map[string]bool{}
	for i, fallback := range s.PositionTryFallbacks {
		where := fmt.Sprintf("%s[%d]", at("positionTryFallbacks"), i)
		if !validAnchorName(fallback.Name) || fallback.Name == "none" || names[fallback.Name] {
			return irError(CodeStyleValue, where+".name", "expected a unique dashed position-try name")
		}
		names[fallback.Name] = true
		if fallback.Inset == nil && fallback.AlignSelf == nil && fallback.JustifySelf == nil {
			return irError(CodeStyleValue, where, "position-try declaration is empty")
		}
		for _, value := range []*string{fallback.AlignSelf, fallback.JustifySelf} {
			if value != nil && !validSelfAlignment(*value) {
				return irError(CodeStyleValue, where, "unsupported self alignment %q", *value)
			}
		}
		if fallback.Inset != nil {
			if err := (&Position{Kind: "fixed", Inset: fallback.Inset}).validate(where); err != nil {
				return err
			}
		}
	}
	for _, field := range []struct {
		name  string
		value *Dim
	}{{"width", s.Width}, {"height", s.Height}, {"minWidth", s.MinWidth}, {"minHeight", s.MinHeight}, {"maxWidth", s.MaxWidth}, {"maxHeight", s.MaxHeight}, {"flexBasis", s.FlexBasis}} {
		if field.value != nil && hasAnchor(*field.value) {
			return irError(CodeStyleValue, at(field.name), "anchor() is supported only in positioned insets")
		}
	}
	return nil
}

func hasAnchor(dim Dim) bool {
	if dim.Expr == nil {
		return false
	}
	if dim.Expr.Kind == "anchor" {
		return true
	}
	for _, term := range dim.Expr.Terms {
		if hasAnchor(term) {
			return true
		}
	}
	for _, term := range []*Dim{dim.Expr.Min, dim.Expr.Value, dim.Expr.Max} {
		if term != nil && hasAnchor(*term) {
			return true
		}
	}
	return false
}

// anchorInset separates the attachment point, DIP gap and window clearance.
// Other expressions fail instead of resolving anchor coordinates as zero.
func anchorInset(dim *Dim, c *ui.Context) (side string, gap, edge float32, err error) {
	if dim == nil {
		return
	}
	if !hasAnchor(*dim) {
		edge, _ = resolveDim(*dim, c)
		return
	}
	expr := dim.Expr
	if expr.Kind == "anchor" {
		side = expr.Side
		return
	}
	if expr.Kind == "max" {
		for _, term := range expr.Terms {
			if hasAnchor(term) {
				if side != "" {
					err = fmt.Errorf("multiple anchor terms in inset")
					return
				}
				side, gap, _, err = anchorInset(&term, c)
				if err != nil {
					return
				}
			} else {
				value, ok := resolveDim(term, c)
				if !ok {
					err = fmt.Errorf("unresolved edge clearance")
					return
				}
				edge = max(edge, value)
			}
		}
		return
	}
	if expr.Kind == "calc" && (expr.Op == "add" || expr.Op == "sub") {
		for i, term := range expr.Terms {
			sign := float32(1)
			if expr.Op == "sub" && i > 0 {
				sign = -1
			}
			if hasAnchor(term) {
				if side != "" || sign < 0 {
					err = fmt.Errorf("unsupported anchor arithmetic")
					return
				}
				var delta float32
				side, delta, _, err = anchorInset(&term, c)
				if err != nil {
					return
				}
				gap += delta
			} else {
				value, ok := resolveDim(term, c)
				if !ok {
					err = fmt.Errorf("unresolved anchor gap")
					return
				}
				gap += sign * value
			}
		}
		return
	}
	err = fmt.Errorf("anchor expression %q cannot attach a native panel", expr.Kind)
	return
}

func (f *renderFrame) anchorStyle(id string, style *Style) *Style {
	node := f.rt.ir.Nodes[id]
	if node == nil || node.AnchorNameExpr == "" && node.PositionAnchorExpr == "" {
		return style
	}
	resolved := Style{}
	if style != nil {
		resolved = *style
	}
	for _, field := range []struct {
		name, expr string
		target     **string
	}{{"anchorName", node.AnchorNameExpr, &resolved.AnchorName}, {"positionAnchor", node.PositionAnchorExpr, &resolved.PositionAnchor}} {
		if field.expr == "" {
			continue
		}
		value, err := f.evaluate(id, field.expr)
		if err != nil {
			f.fail(err)
			return nil
		}
		name, ok := value.(string)
		if !ok || !validAnchorName(name) {
			f.fail(irError(CodeStyleValue, "nodes."+id+"."+field.name, "anchor expression must return one dashed name or none"))
			return nil
		}
		*field.target = &name
	}
	return &resolved
}

func (f *renderFrame) applyAnchors(el ui.Element, style *Style) ui.Element {
	if style == nil {
		return el
	}
	if style.AnchorName != nil && *style.AnchorName != "none" {
		key := f.anchorScope + "|" + *style.AnchorName
		if existing, ok := f.anchors[key]; ok && f.c.Resolve(existing).ID() != el.ID() {
			f.fail(irError(CodeLayout, "style.anchorName", "anchor %q is already bound in this component instance", *style.AnchorName))
			return el
		}
		handle := f.anchors[key]
		el = el.Bind(&handle)
		f.anchors[key] = handle
	}
	if style.PositionAnchor == nil || *style.PositionAnchor == "none" {
		return el
	}
	name := *style.PositionAnchor
	handle, ok := f.anchors[f.anchorScope+"|"+name]
	if !ok {
		f.fail(irError(CodeLayout, "style.positionAnchor", "anchor %q was not built in this component instance", name))
		return el
	}
	target := f.c.Resolve(handle)
	if !target.Valid() {
		f.fail(irError(CodeLayout, "style.positionAnchor", "anchor %q has no live control in this window", name))
		return el
	}
	if style.Position == nil || style.Position.Kind != "fixed" || style.Position.Inset == nil {
		f.fail(irError(CodeLayout, "style.positionAnchor", "native anchored panels need fixed position with insets"))
		return el
	}
	inset := style.Position.Inset
	top, tgap, te, err := anchorInset(inset.Top, f.c)
	if err != nil {
		f.fail(err)
		return el
	}
	bottom, bgap, be, err := anchorInset(inset.Bottom, f.c)
	if err != nil {
		f.fail(err)
		return el
	}
	left, _, le, err := anchorInset(inset.Left, f.c)
	if err != nil {
		f.fail(err)
		return el
	}
	right, _, re, err := anchorInset(inset.Right, f.c)
	if err != nil {
		f.fail(err)
		return el
	}
	edge := float32(0)
	for _, clearance := range []float32{te, be, le, re} {
		if clearance > 0 && (edge == 0 || clearance < edge) {
			edge = clearance
		}
	}
	at, self := ui.AnchorTopRight, ui.AnchorBottomRight
	gap := bgap
	switch {
	case bottom == "top" && top == "":
	case top == "bottom" && bottom == "":
		at, self, gap = ui.AnchorBottomRight, ui.AnchorTopRight, tgap
	default:
		f.fail(irError(CodeLayout, "style.positionAnchor", "expected bottom:anchor(top) or top:anchor(bottom)"))
		return el
	}
	if left == "left" && right == "" {
		if bottom == "top" {
			at, self = ui.AnchorTopLeft, ui.AnchorBottomLeft
		} else {
			at, self = ui.AnchorBottomLeft, ui.AnchorTopLeft
		}
	} else if right != "right" || left != "" {
		f.fail(irError(CodeLayout, "style.positionAnchor", "expected right:anchor(right) or left:anchor(left)"))
		return el
	}
	// A taller title region reserves only the top edge. Raising every edge
	// to that value would push a full-width notice out of the window.
	if te > edge {
		box := target.Bounds()
		if box.H > 0 && box.Y+box.H+gap < te {
			gap = te - box.Y - box.H
		}
	}
	el = el.AttachTo(target, at, self).AttachEdgeMargin(edge)
	if bottom == "top" {
		el = el.Margin(0, 0, gap, 0)
	} else {
		el = el.Margin(gap, 0, 0, 0)
	}
	if style.Position.ZIndex != nil {
		el = el.ZIndex(*style.Position.ZIndex)
	}
	return el
}
