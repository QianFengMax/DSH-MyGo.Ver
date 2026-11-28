package nativeplugin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

// Edges is one box side group in DIPs, as CSS padding or margin.
type Edges struct {
	Top    float32 `json:"top"`
	Right  float32 `json:"right"`
	Bottom float32 `json:"bottom"`
	Left   float32 `json:"left"`
}

// Border is one uniform stroke width and color.
type Border struct {
	Width float32 `json:"width"`
	Color string  `json:"color"`
}

// BoxShadow is one shadow layer as MyGo paints it: a copy of the element's
// box, moved by X and Y DIPs, blurred by Blur DIPs, grown by Spread DIPs on
// every side (a negative spread shrinks it), painted in Color behind the
// element, or inside its edge when Inset.
//
// A style's boxShadow declaration accepts either one layer (the object form)
// or a CSS list of layers. style.go folds a list into the two shadows this
// runtime paints, one outer and one inset, so a Style carries at most two
// BoxShadow values: BoxShadow and BoxShadowInset.
type BoxShadow struct {
	X      float32 `json:"x"`
	Y      float32 `json:"y"`
	Blur   float32 `json:"blur"`
	Spread float32 `json:"spread"`
	Color  string  `json:"color"`
	Inset  bool    `json:"inset"`
}

// boxShadowFields is the strict key set of one shadow layer.
var boxShadowFields = map[string]bool{
	"x": true, "y": true, "blur": true, "spread": true, "color": true, "inset": true,
}

// shadowLayersMerged counts the box-shadow layers this process folded away
// instead of painting. A declaration that lists N layers and becomes M shadows
// adds N-M: a two-layer stack becomes one shadow and adds one, while an outer
// layer beside an inset one keeps both and adds none.
var shadowLayersMerged atomic.Int64

// RejectedShadowLayers reports how many box-shadow layers this process merged
// away (N-M, summed over every multi-layer declaration). The count is about
// what the IR folded to fit the runtime's outer/inset pair, for the compiler's
// coverage report; it is not an error count.
func RejectedShadowLayers() int64 { return shadowLayersMerged.Load() }

// UnmarshalJSON decodes one shadow layer, strictly: a key this runtime does not
// paint is a load error, not a silently dropped part of the shadow. A JSON list
// is a whole declaration, not a layer; Style.decode handles that form.
func (s *BoxShadow) UnmarshalJSON(data []byte) error {
	layer, err := decodeShadowLayer(data, "boxShadow")
	if err != nil {
		return err
	}
	if err := validateShadowLayer(layer, "boxShadow"); err != nil {
		return err
	}
	*s = layer
	return nil
}

// decodeShadowLayer decodes one object of a boxShadow declaration. The at
// prefix names the layer in an error, e.g. "boxShadow" or "boxShadow[1]".
func decodeShadowLayer(data []byte, at string) (BoxShadow, error) {
	text := bytes.TrimSpace(data)
	if len(text) > 0 && text[0] == '[' {
		return BoxShadow{}, fmt.Errorf("%s: a layer list belongs to a style declaration, not to one layer", at)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(text, &fields); err != nil {
		return BoxShadow{}, fmt.Errorf("%s: %v", at, err)
	}
	for key := range fields {
		if !boxShadowFields[key] {
			return BoxShadow{}, fmt.Errorf("%s: unsupported key %q, use one of x, y, blur, spread, color, inset", at, key)
		}
	}
	type plain BoxShadow
	var decoded plain
	if err := json.Unmarshal(text, &decoded); err != nil {
		return BoxShadow{}, fmt.Errorf("%s: %v", at, err)
	}
	return BoxShadow(decoded), nil
}

// validateShadowLayer checks the values of one layer before a list is merged:
// after merging, a missing color or a negative blur could hide behind the
// layer that won the merge.
func validateShadowLayer(layer BoxShadow, at string) error {
	if strings.TrimSpace(layer.Color) == "" {
		return fmt.Errorf("%s.color is required", at)
	}
	if _, err := parseColor(layer.Color); err != nil {
		return fmt.Errorf("%s.color: %v", at, err)
	}
	if layer.Blur < 0 {
		return fmt.Errorf("%s.blur: negative blur %v", at, layer.Blur)
	}
	return nil
}

// decodeShadowDeclaration decodes the object or list form of boxShadow into the
// two shadows MyGo paints. layers is the number of layers the document listed
// and shadows is how many are returned (1 or 2); a declaration that drops a
// layer adds the difference to RejectedShadowLayers.
func decodeShadowDeclaration(data []byte) (primary, inset *BoxShadow, layers, shadows int, err error) {
	text := bytes.TrimSpace(data)
	if len(text) == 0 || text[0] != '[' {
		layer, err := decodeShadowLayer(text, "boxShadow")
		if err != nil {
			return nil, nil, 0, 0, err
		}
		if err := validateShadowLayer(layer, "boxShadow"); err != nil {
			return nil, nil, 0, 0, err
		}
		return &layer, nil, 1, 1, nil
	}
	var encoded []json.RawMessage
	if err := json.Unmarshal(text, &encoded); err != nil {
		return nil, nil, 0, 0, fmt.Errorf("boxShadow: %v", err)
	}
	if len(encoded) == 0 {
		return nil, nil, 0, 0, fmt.Errorf("boxShadow: an empty layer list says nothing; omit boxShadow for no shadow")
	}
	listed := make([]BoxShadow, len(encoded))
	for i, raw := range encoded {
		at := fmt.Sprintf("boxShadow[%d]", i)
		layer, err := decodeShadowLayer(raw, at)
		if err != nil {
			return nil, nil, 0, 0, err
		}
		if err := validateShadowLayer(layer, at); err != nil {
			return nil, nil, 0, 0, err
		}
		listed[i] = layer
	}
	outer := make([]BoxShadow, 0, len(listed))
	inner := make([]BoxShadow, 0, len(listed))
	for _, layer := range listed {
		if layer.Inset {
			inner = append(inner, layer)
		} else {
			outer = append(outer, layer)
		}
	}
	if len(outer) > 0 {
		merged := mergeShadowLayers(outer)
		primary = &merged
		shadows++
	}
	if len(inner) > 0 {
		merged := mergeShadowLayers(inner)
		if primary == nil {
			primary = &merged
		} else {
			inset = &merged
		}
		shadows++
	}
	if len(listed) > shadows {
		shadowLayersMerged.Add(int64(len(listed) - shadows))
	}
	return primary, inset, len(listed), shadows, nil
}

// mergeShadowLayers folds layers of one kind (all outer or all inset) into the
// single shadow this runtime paints for that kind. The rules are deliberately
// simple and explainable:
//   - Blur and Spread take the largest value: the merged shadow must reach at
//     least as far as the widest layer, or a visible halo disappears.
//   - X and Y take the alpha-weighted mean: a transparent layer barely moves
//     the result, an opaque one pulls it, so the merged offset sits where the
//     visible weight of the stack is.
//   - Color is the layer with the highest alpha: the most visible layer keeps
//     its color. On a tie the first layer wins, the one CSS paints on top.
//
// The result is order-independent except for that tie, and a one-layer group
// comes back unchanged.
func mergeShadowLayers(layers []BoxShadow) BoxShadow {
	if len(layers) == 0 {
		return BoxShadow{}
	}
	merged := layers[0]
	totalWeight := 0.0
	weightedX, weightedY := 0.0, 0.0
	bestAlpha := -1.0
	for _, layer := range layers {
		if layer.Blur > merged.Blur {
			merged.Blur = layer.Blur
		}
		if layer.Spread > merged.Spread {
			merged.Spread = layer.Spread
		}
		alpha := shadowAlpha(layer.Color)
		totalWeight += alpha
		weightedX += float64(layer.X) * alpha
		weightedY += float64(layer.Y) * alpha
		if alpha > bestAlpha {
			bestAlpha = alpha
			merged.Color = layer.Color
		}
	}
	if totalWeight > 0 {
		merged.X = float32(weightedX / totalWeight)
		merged.Y = float32(weightedY / totalWeight)
		return merged
	}
	// Every layer is fully transparent: no color carries weight, so use the
	// plain mean instead of dividing by zero. The shadow is invisible either
	// way, but keeping a finite offset makes the result explainable.
	var sumX, sumY float64
	for _, layer := range layers {
		sumX += float64(layer.X)
		sumY += float64(layer.Y)
	}
	merged.X = float32(sumX / float64(len(layers)))
	merged.Y = float32(sumY / float64(len(layers)))
	return merged
}

// shadowAlpha is a color's straight alpha in 0..1. decodeShadowDeclaration has
// already checked the color, so an unparsable one here is a bug; treating it as
// transparent keeps rendering from failing on it.
func shadowAlpha(color string) float64 {
	parsed, err := parseColor(color)
	if err != nil {
		return 0
	}
	return float64(parsed.A) / 255
}

// BackgroundImage is the gradient an element paints, as CSS's background-image.
// The IR carries a linear gradient: two colors through From and To, or any
// number of Stops, in the direction Angle.
//
// Angle is CSS degrees clockwise from upwards: 0 paints to the top, 90 to the
// right, 180 (the default when unset) to the bottom, 270 to the left, and any
// other number points between them. Stops, once it has two entries, replaces
// From and To; a compiler may fill From and To with the first and last stop.
type BackgroundImage struct {
	Kind  string         `json:"kind"`
	From  string         `json:"from"`
	To    string         `json:"to"`
	Angle *float32       `json:"angle"`
	Stops []GradientStop `json:"stops"`
}

// GradientStop is one color of a gradient and its place along the line, from 0
// at the start to 1 at the end, as CSS's color stops are.
type GradientStop struct {
	Pos   float32 `json:"pos"`
	Color string  `json:"color"`
}

// backgroundImageFields and gradientStopFields are the strict key sets of the
// gradient and of one stop.
var (
	backgroundImageFields = map[string]bool{
		"kind": true, "from": true, "to": true, "angle": true, "stops": true,
	}
	gradientStopFields = map[string]bool{"pos": true, "color": true}
)

// maxGradientStops is how many stops ui.GradientStop carries; a gradient with
// more is a value the renderer would clip, so it is a load error.
const maxGradientStops = 32

// UnmarshalJSON decodes a background image, strictly.
func (b *BackgroundImage) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("backgroundImage: %v", err)
	}
	for key := range fields {
		if !backgroundImageFields[key] {
			return fmt.Errorf("backgroundImage: unsupported key %q, use one of kind, from, to, angle, stops", key)
		}
	}
	var raw struct {
		Kind  string            `json:"kind"`
		From  string            `json:"from"`
		To    string            `json:"to"`
		Angle *float32          `json:"angle"`
		Stops []json.RawMessage `json:"stops"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("backgroundImage: %v", err)
	}
	stops := make([]GradientStop, len(raw.Stops))
	for i, encoded := range raw.Stops {
		var stopFields map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &stopFields); err != nil {
			return fmt.Errorf("backgroundImage.stops[%d]: %v", i, err)
		}
		for key := range stopFields {
			if !gradientStopFields[key] {
				return fmt.Errorf("backgroundImage.stops[%d]: unsupported key %q, use pos and color", i, key)
			}
		}
		var stop GradientStop
		if err := json.Unmarshal(encoded, &stop); err != nil {
			return fmt.Errorf("backgroundImage.stops[%d]: %v", i, err)
		}
		stops[i] = stop
	}
	*b = BackgroundImage{Kind: raw.Kind, From: raw.From, To: raw.To, Angle: raw.Angle, Stops: stops}
	return nil
}

// linear returns the ui gradient this background image paints. Validation has
// already checked every color and stop, so an error here is a bug in the
// validator rather than a document the runtime accepts.
func (b *BackgroundImage) linear() (ui.LinearGradient, error) {
	gradient := ui.LinearGradient{Angle: 180}
	if b.Angle != nil {
		gradient.Angle = *b.Angle
	}
	if len(b.Stops) >= 2 {
		gradient.Stops = make([]ui.GradientStop, len(b.Stops))
		for i, stop := range b.Stops {
			color, err := parseColor(stop.Color)
			if err != nil {
				return ui.LinearGradient{}, err
			}
			gradient.Stops[i] = ui.GradientStop{Color: color, At: stop.Pos}
		}
		return gradient, nil
	}
	from, err := parseColor(b.From)
	if err != nil {
		return ui.LinearGradient{}, err
	}
	to, err := parseColor(b.To)
	if err != nil {
		return ui.LinearGradient{}, err
	}
	gradient.From, gradient.To = from, to
	return gradient, nil
}

// validate checks the gradient a style paints.
func (b *BackgroundImage) validate(path string) error {
	at := func(field string) string { return path + "." + field }
	if b.Kind != "linear" {
		return irError(CodeStyleValue, at("kind"), "%q is not supported, use \"linear\": MyGo paints linear gradients (ui.LinearGradient); radial and conic ones would need a different IR field", b.Kind)
	}
	if len(b.Stops) > 0 {
		if len(b.Stops) < 2 {
			return irError(CodeStyleValue, at("stops"), "a gradient needs at least two color stops, or from and to")
		}
		if len(b.Stops) > maxGradientStops {
			return irError(CodeStyleValue, at("stops"), "%d color stops is more than the %d ui carries", len(b.Stops), maxGradientStops)
		}
		previous := float32(0)
		for i, stop := range b.Stops {
			if _, err := parseColor(stop.Color); err != nil {
				return irError(CodeStyleValue, fmt.Sprintf("%s[%d].color", at("stops"), i), "%v", err)
			}
			if stop.Pos < 0 || stop.Pos > 1 {
				return irError(CodeStyleValue, fmt.Sprintf("%s[%d].pos", at("stops"), i), "stop position %v is outside 0..1", stop.Pos)
			}
			if i > 0 && stop.Pos < previous {
				return irError(CodeStyleValue, fmt.Sprintf("%s[%d].pos", at("stops"), i), "stops must be in order: %v comes after %v", stop.Pos, previous)
			}
			previous = stop.Pos
		}
		return nil
	}
	for _, color := range []struct{ field, value string }{{"from", b.From}, {"to", b.To}} {
		if color.value == "" {
			return irError(CodeStyleValue, at(color.field), "a linear gradient needs from and to, or at least two stops")
		}
		if _, err := parseColor(color.value); err != nil {
			return irError(CodeStyleValue, at(color.field), "%v", err)
		}
	}
	return nil
}

// Inset is the four sides a positioned element is placed by, as CSS's top,
// right, bottom and left. Each is an IrLength; nil leaves the side unset.
type Inset struct {
	Top    *Dim `json:"top"`
	Right  *Dim `json:"right"`
	Bottom *Dim `json:"bottom"`
	Left   *Dim `json:"left"`
}

// Position is CSS position plus its insets and paint order. Its JSON form is
//
//	{"kind":"absolute","inset":{"top":12,"left":"50vw"},"zIndex":2}
//
// kinds:
//   - "static" and "relative" keep the element in its parent's flow; relative
//     insets move the element alone, leaving its siblings where they are.
//   - "absolute" takes the element out of the flow and places it in its IR
//     parent's padding box. CSS's nearest positioned ancestor is approximated
//     by that parent: they agree when the parent is itself positioned, which
//     is what the compiler should ensure.
//   - "fixed" takes the element out of the flow and places it in the window,
//     through ui.Overlay, so no ancestor's layout or scroll moves it.
//
// "sticky" is rejected: ui has sticky holding for its own widgets, but the IR
// does not model the scroll container a sticky element would need.
type Position struct {
	Kind   string `json:"kind"`
	Inset  *Inset `json:"inset"`
	ZIndex *int   `json:"zIndex"`
}

var (
	positionFields = map[string]bool{"kind": true, "inset": true, "zIndex": true}
	insetFields    = map[string]bool{"top": true, "right": true, "bottom": true, "left": true}
)

// UnmarshalJSON decodes a position object strictly.
func (p *Position) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("position: %v", err)
	}
	for key := range fields {
		if !positionFields[key] {
			return fmt.Errorf("position: unsupported key %q, use one of kind, inset, zIndex", key)
		}
	}
	var raw struct {
		Kind   string          `json:"kind"`
		Inset  json.RawMessage `json:"inset"`
		ZIndex *int            `json:"zIndex"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("position: %v", err)
	}
	position := Position{Kind: raw.Kind, ZIndex: raw.ZIndex}
	if len(bytes.TrimSpace(raw.Inset)) > 0 && string(bytes.TrimSpace(raw.Inset)) != "null" {
		var insetFieldsRaw map[string]json.RawMessage
		if err := json.Unmarshal(raw.Inset, &insetFieldsRaw); err != nil {
			return fmt.Errorf("position.inset: %v", err)
		}
		for key := range insetFieldsRaw {
			if !insetFields[key] {
				return fmt.Errorf("position.inset: unsupported key %q, use one of top, right, bottom, left", key)
			}
		}
		var inset Inset
		if err := json.Unmarshal(raw.Inset, &inset); err != nil {
			return fmt.Errorf("position.inset: %v", err)
		}
		position.Inset = &inset
	}
	*p = position
	return nil
}

// validate checks the kind and every inset length.
func (p *Position) validate(path string) error {
	if p == nil {
		return nil
	}
	at := func(suffix string) string {
		if path == "" {
			return suffix
		}
		return path + "." + suffix
	}
	switch p.Kind {
	case "static", "relative", "absolute", "fixed":
	case "sticky":
		return irError(CodeStyleValue, at("kind"), "sticky is not supported: the IR does not model the scroll container a sticky element needs")
	default:
		return irError(CodeStyleValue, at("kind"), "%q is not supported, use one of static, relative, absolute, fixed", p.Kind)
	}
	if p.Inset != nil {
		for _, side := range []struct {
			name string
			dim  *Dim
		}{
			{"top", p.Inset.Top}, {"right", p.Inset.Right},
			{"bottom", p.Inset.Bottom}, {"left", p.Inset.Left},
		} {
			if side.dim == nil {
				continue
			}
			if err := validateDim(*side.dim, at("inset."+side.name)); err != nil {
				return err
			}
		}
	}
	return nil
}

// DimUnit is how a width or height resolves.
type DimUnit uint8

const (
	// DimAuto takes the content's size.
	DimAuto DimUnit = iota
	// DimPx is an absolute DIP count.
	DimPx
	// DimPercent is a percentage of the parent.
	DimPercent
	// DimVW, DimVH, DimVMin and DimVMax are percentages of the window's
	// width, height, smaller side and larger side.
	DimVW
	DimVH
	DimVMin
	DimVMax
	// DimNumber is a unitless factor inside a calc() multiplication or
	// division. It is never a length on its own.
	DimNumber
	// DimExpr is a computed length held in Dim.Expr.
	DimExpr
	DimMaxContent
	DimMinContent
)

// LengthExpr is a computed length: CSS's calc(), min(), max() or clamp().
// Percentages are not allowed inside one, because the runtime would have to
// know the parent's size; the compiler resolves those or keeps the plain
// percentage form.
type LengthExpr struct {
	Kind  string `json:"kind"`
	Side  string `json:"side,omitempty"`
	Op    string `json:"op,omitempty"`
	Terms []Dim  `json:"terms,omitempty"`
	Min   *Dim   `json:"min,omitempty"`
	Value *Dim   `json:"value,omitempty"`
	Max   *Dim   `json:"max,omitempty"`
}

// Dim is a length: a number of DIPs, "auto", a percentage, a viewport unit, or
// a computed expression. Its JSON forms are:
//
//	12                        DIPs
//	"auto" / "fill" / "50%"   content size, parent width, or a percentage
//	"12px" / "12vw" / "12vh" / "12vmin" / "12vmax"
//	{"kind":"vw","value":12}
//	{"kind":"calc","op":"add","terms":[{"kind":"px","value":8},{"kind":"vw","value":2}]}
//	{"kind":"min","terms":[...]} / {"kind":"max","terms":[...]}
//	{"kind":"clamp","min":...,"value":...,"max":...}
//
// Viewport lengths resolve against the current window each frame, through
// ui.Context.Size, so a resize re-resolves them in the frame that follows.
type Dim struct {
	Value float32
	Unit  DimUnit
	// Expr is the computed length when Unit is DimExpr.
	Expr *LengthExpr
}

// lengthObjectFields is the strict key set of one {"kind": ...} length.
var lengthObjectFields = map[string]bool{
	"kind": true, "value": true, "op": true, "terms": true, "min": true, "max": true, "side": true,
}

// UnmarshalJSON accepts a number, a length string, or a {"kind": ...} object.
func (d *Dim) UnmarshalJSON(data []byte) error {
	text := strings.TrimSpace(string(data))
	if text == "null" {
		*d = Dim{}
		return nil
	}
	if strings.HasPrefix(text, `"`) {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		parsed, err := parseDimToken(value)
		if err != nil {
			return err
		}
		*d = parsed
		return nil
	}
	if strings.HasPrefix(text, "{") {
		parsed, err := parseLengthObject(data)
		if err != nil {
			return err
		}
		*d = parsed
		return nil
	}
	var number float32
	if err := json.Unmarshal(data, &number); err != nil {
		return fmt.Errorf("invalid length %s", text)
	}
	if math.IsNaN(float64(number)) || math.IsInf(float64(number), 0) {
		return fmt.Errorf("invalid length %s", text)
	}
	*d = Dim{Value: number, Unit: DimPx}
	return nil
}

// parseDimToken reads the string form of a length.
func parseDimToken(value string) (Dim, error) {
	token := strings.TrimSpace(value)
	lower := strings.ToLower(token)
	switch lower {
	case "", "auto":
		return Dim{}, nil
	case "fill":
		return Dim{Value: 100, Unit: DimPercent}, nil
	case "max-content", "fit-content":
		return Dim{Unit: DimMaxContent}, nil
	case "min-content":
		return Dim{Unit: DimMinContent}, nil
	}
	for _, unit := range []struct {
		suffix string
		unit   DimUnit
	}{
		{"%", DimPercent}, {"px", DimPx}, {"vw", DimVW}, {"vh", DimVH},
		{"vmin", DimVMin}, {"vmax", DimVMax},
	} {
		if !strings.HasSuffix(lower, unit.suffix) {
			continue
		}
		number, err := parseLengthNumber(strings.TrimSpace(token[:len(token)-len(unit.suffix)]))
		if err != nil {
			return Dim{}, fmt.Errorf("invalid length %q", value)
		}
		return Dim{Value: number, Unit: unit.unit}, nil
	}
	return Dim{}, fmt.Errorf("invalid length %q", value)
}

func parseLengthNumber(text string) (float32, error) {
	if text == "" {
		return 0, fmt.Errorf("empty length number")
	}
	value, err := strconv.ParseFloat(text, 32)
	if err != nil {
		return 0, err
	}
	number := float32(value)
	if math.IsNaN(float64(number)) || math.IsInf(float64(number), 0) {
		return 0, fmt.Errorf("non-finite length %q", text)
	}
	return number, nil
}

// parseLengthObject reads the {"kind": ...} form of a length.
func parseLengthObject(data []byte) (Dim, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return Dim{}, fmt.Errorf("invalid length object: %v", err)
	}
	for key := range fields {
		if !lengthObjectFields[key] {
			return Dim{}, fmt.Errorf("invalid length object: unsupported key %q", key)
		}
	}
	var kind string
	if raw, ok := fields["kind"]; ok {
		if err := json.Unmarshal(raw, &kind); err != nil {
			return Dim{}, fmt.Errorf("length kind: %v", err)
		}
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	has := func(name string) bool { _, ok := fields[name]; return ok }
	reject := func(names ...string) error {
		for _, name := range names {
			if has(name) {
				return fmt.Errorf("length kind %q does not take %q", kind, name)
			}
		}
		return nil
	}
	simple := map[string]DimUnit{
		"px": DimPx, "percent": DimPercent,
		"vw": DimVW, "vh": DimVH, "vmin": DimVMin, "vmax": DimVMax,
		"number": DimNumber,
	}
	if unit, ok := simple[kind]; ok {
		if err := reject("op", "terms", "min", "max", "side"); err != nil {
			return Dim{}, err
		}
		if !has("value") {
			return Dim{}, fmt.Errorf("length kind %q needs value", kind)
		}
		var number float32
		if err := json.Unmarshal(fields["value"], &number); err != nil {
			return Dim{}, fmt.Errorf("length kind %q value: %v", kind, err)
		}
		if math.IsNaN(float64(number)) || math.IsInf(float64(number), 0) {
			return Dim{}, fmt.Errorf("length kind %q has a non-finite value", kind)
		}
		return Dim{Value: number, Unit: unit}, nil
	}
	if kind != "anchor" && has("side") {
		return Dim{}, fmt.Errorf("length kind %q does not take side", kind)
	}
	switch kind {
	case "anchor":
		if err := reject("value", "op", "terms", "min", "max"); err != nil {
			return Dim{}, err
		}
		var side string
		if err := json.Unmarshal(fields["side"], &side); err != nil {
			return Dim{}, fmt.Errorf("anchor side: %v", err)
		}
		expr := &LengthExpr{Kind: "anchor", Side: side}
		if err := validateLengthExpr(expr, "anchor"); err != nil {
			return Dim{}, err
		}
		return Dim{Unit: DimExpr, Expr: expr}, nil
	case "calc":
		if err := reject("value", "min", "max"); err != nil {
			return Dim{}, err
		}
		var op string
		if raw, ok := fields["op"]; ok {
			if err := json.Unmarshal(raw, &op); err != nil {
				return Dim{}, fmt.Errorf("calc op: %v", err)
			}
		}
		op = strings.ToLower(strings.TrimSpace(op))
		switch op {
		case "add", "sub", "mul", "div":
		default:
			return Dim{}, fmt.Errorf("calc op %q is not one of add, sub, mul, div", op)
		}
		terms, err := decodeLengthTerms(fields["terms"])
		if err != nil {
			return Dim{}, fmt.Errorf("calc terms: %v", err)
		}
		return Dim{Unit: DimExpr, Expr: &LengthExpr{Kind: "calc", Op: op, Terms: terms}}, nil
	case "min", "max":
		if err := reject("value", "op", "min", "max"); err != nil {
			return Dim{}, err
		}
		terms, err := decodeLengthTerms(fields["terms"])
		if err != nil {
			return Dim{}, fmt.Errorf("%s terms: %v", kind, err)
		}
		return Dim{Unit: DimExpr, Expr: &LengthExpr{Kind: kind, Terms: terms}}, nil
	case "clamp":
		if err := reject("op", "terms"); err != nil {
			return Dim{}, err
		}
		clamp := &LengthExpr{Kind: "clamp"}
		for _, field := range []struct {
			name   string
			target **Dim
		}{
			{"min", &clamp.Min},
			{"value", &clamp.Value},
			{"max", &clamp.Max},
		} {
			raw, ok := fields[field.name]
			if !ok {
				return Dim{}, fmt.Errorf("clamp needs %s", field.name)
			}
			dim := new(Dim)
			if err := json.Unmarshal(raw, dim); err != nil {
				return Dim{}, fmt.Errorf("clamp %s: %v", field.name, err)
			}
			*field.target = dim
		}
		return Dim{Unit: DimExpr, Expr: clamp}, nil
	}
	return Dim{}, fmt.Errorf("unsupported length kind %q", kind)
}

// decodeLengthTerms reads the terms array of calc, min or max.
func decodeLengthTerms(raw json.RawMessage) ([]Dim, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil, fmt.Errorf("terms are required")
	}
	var encoded []json.RawMessage
	if err := json.Unmarshal(trimmed, &encoded); err != nil {
		return nil, err
	}
	terms := make([]Dim, len(encoded))
	for i, item := range encoded {
		if err := json.Unmarshal(item, &terms[i]); err != nil {
			return nil, fmt.Errorf("term %d: %v", i, err)
		}
	}
	return terms, nil
}

// MarshalJSON writes the shortest form, so a document round-trips.
func (d Dim) MarshalJSON() ([]byte, error) {
	if d.Expr != nil {
		return json.Marshal(d.Expr)
	}
	switch d.Unit {
	case DimMaxContent:
		return json.Marshal("max-content")
	case DimMinContent:
		return json.Marshal("min-content")
	case DimPercent:
		return json.Marshal(fmt.Sprintf("%g%%", d.Value))
	case DimPx:
		return json.Marshal(d.Value)
	case DimVW, DimVH, DimVMin, DimVMax:
		return json.Marshal(fmt.Sprintf("%g%s", d.Value, dimUnitSuffix(d.Unit)))
	case DimNumber:
		return json.Marshal(struct {
			Kind  string  `json:"kind"`
			Value float32 `json:"value"`
		}{"number", d.Value})
	}
	return json.Marshal("auto")
}

func dimUnitSuffix(unit DimUnit) string {
	switch unit {
	case DimVW:
		return "vw"
	case DimVH:
		return "vh"
	case DimVMin:
		return "vmin"
	case DimVMax:
		return "vmax"
	}
	return ""
}

// validateDim checks one length a style uses. Percent and auto are valid as a
// plain width, but not inside an expression; unitless numbers are only valid
// inside calc() multiplication and division.
func validateDim(dim Dim, path string) error {
	if dim.Expr != nil {
		return validateLengthExpr(dim.Expr, path)
	}
	return nil
}

// validateLengthExpr checks a computed length's operators and operands.
func validateLengthExpr(expr *LengthExpr, path string) error {
	if expr == nil {
		return irError(CodeStyleValue, path, "empty length expression")
	}
	at := func(suffix string) string {
		if path == "" {
			return suffix
		}
		return path + "." + suffix
	}
	switch expr.Kind {
	case "anchor":
		switch expr.Side {
		case "top", "right", "bottom", "left":
		default:
			return irError(CodeStyleValue, at("side"), "anchor side %q is not supported", expr.Side)
		}
	case "calc":
		switch expr.Op {
		case "add", "sub":
			if len(expr.Terms) == 0 {
				return irError(CodeStyleValue, at("terms"), "calc(%s) needs at least one term", expr.Op)
			}
			for i, term := range expr.Terms {
				if err := validateLengthOperand(term, fmt.Sprintf("%s[%d]", at("terms"), i)); err != nil {
					return err
				}
			}
		case "mul", "div":
			if len(expr.Terms) != 2 {
				return irError(CodeStyleValue, at("terms"), "calc %s needs exactly two terms: one length and one number", expr.Op)
			}
			lengths, numbers := 0, 0
			for i, term := range expr.Terms {
				if term.Expr == nil && term.Unit == DimNumber {
					numbers++
					continue
				}
				if err := validateLengthOperand(term, fmt.Sprintf("%s[%d]", at("terms"), i)); err != nil {
					return err
				}
				lengths++
			}
			if lengths != 1 || numbers != 1 {
				return irError(CodeStyleValue, at("terms"), "calc %s needs one length and one number, not %d and %d", expr.Op, lengths, numbers)
			}
			if expr.Op == "div" {
				divisor := expr.Terms[1]
				if divisor.Expr != nil || divisor.Unit != DimNumber {
					return irError(CodeStyleValue, at("terms[1]"), "calc div takes the number as its second term")
				}
				if divisor.Value == 0 {
					return irError(CodeStyleValue, at("terms[1]"), "calc div by zero")
				}
			}
		default:
			return irError(CodeStyleValue, at("op"), "calc op %q is not one of add, sub, mul, div", expr.Op)
		}
	case "min", "max":
		if len(expr.Terms) == 0 {
			return irError(CodeStyleValue, at("terms"), "%s needs at least one term", expr.Kind)
		}
		for i, term := range expr.Terms {
			if err := validateLengthOperand(term, fmt.Sprintf("%s[%d]", at("terms"), i)); err != nil {
				return err
			}
		}
	case "clamp":
		for _, field := range []struct {
			name string
			dim  *Dim
		}{{"min", expr.Min}, {"value", expr.Value}, {"max", expr.Max}} {
			if field.dim == nil {
				return irError(CodeStyleValue, at(field.name), "clamp needs %s", field.name)
			}
			if err := validateLengthOperand(*field.dim, at(field.name)); err != nil {
				return err
			}
		}
	default:
		return irError(CodeStyleValue, path, "length expression %q is not supported, use calc, min, max or clamp", expr.Kind)
	}
	return nil
}

// validateLengthOperand rejects the values an expression cannot resolve.
func validateLengthOperand(dim Dim, path string) error {
	if dim.Expr != nil {
		return validateLengthExpr(dim.Expr, path)
	}
	switch dim.Unit {
	case DimAuto:
		return irError(CodeStyleValue, path, "auto is not allowed inside calc/min/max/clamp")
	case DimPercent:
		return irError(CodeStyleValue, path, "a percentage is not allowed inside calc/min/max/clamp: the runtime does not know the parent size")
	case DimNumber:
		return irError(CodeStyleValue, path, "a unitless number is only allowed as the factor of calc multiplication or division")
	}
	return nil
}

// resolveDim returns a length's value in DIPs for this frame. ok is false for
// auto and percentages, which resolve against the parent in the ui package.
func resolveDim(dim Dim, c *ui.Context) (float32, bool) {
	if dim.Expr != nil {
		return evalLengthExpr(dim.Expr, c), true
	}
	switch dim.Unit {
	case DimPx:
		return dim.Value, true
	case DimNumber:
		return dim.Value, true
	case DimVW, DimVH, DimVMin, DimVMax:
		width, height := float32(0), float32(0)
		if c != nil {
			width, height = c.Size()
		}
		switch dim.Unit {
		case DimVW:
			return width * dim.Value / 100, true
		case DimVH:
			return height * dim.Value / 100, true
		case DimVMin:
			return min(width, height) * dim.Value / 100, true
		default:
			return max(width, height) * dim.Value / 100, true
		}
	}
	return 0, false
}

// evalLengthExpr evaluates a computed length with the window size the frame
// builds at. Validation already rejected anything this cannot resolve, so an
// impossible operand counts as zero rather than failing the frame.
func evalLengthExpr(expr *LengthExpr, c *ui.Context) float32 {
	if expr == nil {
		return 0
	}
	length := func(dim Dim) float32 {
		value, _ := resolveDim(dim, c)
		return value
	}
	switch expr.Kind {
	case "calc":
		switch expr.Op {
		case "add", "sub":
			if len(expr.Terms) == 0 {
				return 0
			}
			total := length(expr.Terms[0])
			for _, term := range expr.Terms[1:] {
				if expr.Op == "add" {
					total += length(term)
				} else {
					total -= length(term)
				}
			}
			return total
		case "mul":
			total := float32(1)
			for _, term := range expr.Terms {
				if term.Expr == nil && term.Unit == DimNumber {
					total *= term.Value
					continue
				}
				total *= length(term)
			}
			return total
		case "div":
			if len(expr.Terms) != 2 || expr.Terms[1].Value == 0 {
				return 0
			}
			return length(expr.Terms[0]) / expr.Terms[1].Value
		}
	case "min":
		if len(expr.Terms) == 0 {
			return 0
		}
		result := length(expr.Terms[0])
		for _, term := range expr.Terms[1:] {
			result = min(result, length(term))
		}
		return result
	case "max":
		if len(expr.Terms) == 0 {
			return 0
		}
		result := length(expr.Terms[0])
		for _, term := range expr.Terms[1:] {
			result = max(result, length(term))
		}
		return result
	case "clamp":
		if expr.Min == nil || expr.Value == nil || expr.Max == nil {
			return 0
		}
		return max(length(*expr.Min), min(length(*expr.Value), length(*expr.Max)))
	}
	return 0
}

// Style is one compiled CSS Modules rule set. Every field is optional; the
// compiler resolves the cascade and this runtime only maps the result. The
// document is decoded strictly: a property this runtime cannot map is a load
// error, never a silent omission.
type Style struct {
	Display         *string          `json:"display"`
	FlexDirection   *string          `json:"flexDirection"`
	FlexWrap        *string          `json:"flexWrap"`
	AlignItems      *string          `json:"alignItems"`
	AlignSelf       *string          `json:"alignSelf"`
	JustifyContent  *string          `json:"justifyContent"`
	Gap             *float32         `json:"gap"`
	RowGap          *float32         `json:"rowGap"`
	ColumnGap       *float32         `json:"columnGap"`
	Padding         *Edges           `json:"padding"`
	Margin          *Edges           `json:"margin"`
	Radius          *float32         `json:"radius"`
	Background      *string          `json:"background"`
	BackgroundImage *BackgroundImage `json:"backgroundImage"`
	BoxShadow       *BoxShadow       `json:"boxShadow"`
	// BoxShadowInset is the inset half of a declaration that listed both outer
	// and inset layers; it is nil when the declaration had one kind only. Both
	// halves come from the same boxShadow field, so it has no JSON tag of its
	// own.
	BoxShadowInset *BoxShadow `json:"-"`
	// ShadowLayers is how many layers the boxShadow declaration listed and
	// ShadowCount how many shadows they became (1 or 2); both are 0 when the
	// style has no shadow. They are the numbers behind "N layers merged into M
	// shadows" (see IR.ShadowMergeNotes).
	ShadowLayers         int           `json:"-"`
	ShadowCount          int           `json:"-"`
	Border               *Border       `json:"border"`
	BorderTop            *Border       `json:"borderTop"`
	BorderRight          *Border       `json:"borderRight"`
	BorderBottom         *Border       `json:"borderBottom"`
	BorderLeft           *Border       `json:"borderLeft"`
	FontSize             *float32      `json:"fontSize"`
	FontWeight           *int          `json:"fontWeight"`
	FontFamily           *string       `json:"fontFamily"`
	LineHeight           *float32      `json:"lineHeight"`
	LetterSpacing        *float32      `json:"letterSpacing"`
	Color                *string       `json:"color"`
	Opacity              *float32      `json:"opacity"`
	Overflow             *string       `json:"overflow"`
	Width                *Dim          `json:"width"`
	Height               *Dim          `json:"height"`
	MinWidth             *Dim          `json:"minWidth"`
	MinHeight            *Dim          `json:"minHeight"`
	MaxWidth             *Dim          `json:"maxWidth"`
	MaxHeight            *Dim          `json:"maxHeight"`
	FlexGrow             *float32      `json:"flexGrow"`
	FlexShrink           *float32      `json:"flexShrink"`
	FlexBasis            *Dim          `json:"flexBasis"`
	TextAlign            *string       `json:"textAlign"`
	WhiteSpace           *string       `json:"whiteSpace"`
	TextOverflow         *string       `json:"textOverflow"`
	Cursor               *string       `json:"cursor"`
	Position             *Position     `json:"position"`
	AnchorName           *string       `json:"anchorName"`
	PositionAnchor       *string       `json:"positionAnchor"`
	PositionTryFallbacks []PositionTry `json:"positionTryFallbacks"`
	JustifySelf          *string       `json:"justifySelf"`
	// Media holds this style's patches, keyed by a breakpoint declared in the
	// document's root breakpoints map. A patch applies when the window is at
	// most that breakpoint's width; broader patches merge first, so the
	// narrowest matching one wins. A patch has no media of its own.
	Media  map[string]*Style `json:"media"`
	States map[string]*Style `json:"states"`
}

// styleFields is the strict field set of Style. Keeping it beside the struct is
// what makes an unknown CSS property a load error.
var styleFields = map[string]bool{
	"display": true, "flexDirection": true, "flexWrap": true,
	"alignItems": true, "alignSelf": true, "justifyContent": true,
	"gap": true, "rowGap": true, "columnGap": true,
	"padding": true, "margin": true, "radius": true,
	"background": true, "backgroundImage": true, "boxShadow": true,
	"border": true, "borderTop": true, "borderRight": true,
	"borderBottom": true, "borderLeft": true,
	"fontSize": true, "fontWeight": true, "fontFamily": true, "lineHeight": true,
	"letterSpacing": true, "color": true, "opacity": true, "overflow": true,
	"width": true, "height": true, "minWidth": true, "minHeight": true,
	"maxWidth": true, "maxHeight": true,
	"flexGrow": true, "flexShrink": true, "flexBasis": true,
	"textAlign": true, "whiteSpace": true, "textOverflow": true, "cursor": true,
	"position": true, "media": true,
	"anchorName": true, "positionAnchor": true, "positionTryFallbacks": true, "justifySelf": true,
	"states": true,
}

// styleStates is the supported interaction set.
var styleStates = map[string]string{
	"hover":         "hover",
	"focus":         "focus",
	"focus-visible": "focus",
	"active":        "active",
	"disabled":      "disabled",
}

// UnmarshalJSON decodes a style object strictly: every key must be one this
// runtime maps, and every enum or color must parse.
func (s *Style) UnmarshalJSON(data []byte) error {
	return s.decode(data, "")
}

// decode is UnmarshalJSON with the document path the failure should name.
func (s *Style) decode(data []byte, path string) error {
	return s.decodeStyle(data, path, true)
}

// stylePath appends one field to a document path.
func stylePath(path, field string) string {
	if path == "" {
		return field
	}
	return path + "." + field
}

// decodeStyle decodes one style object. allowMedia is false for a media patch:
// patches do not nest, so a media inside one is a load error.
func (s *Style) decodeStyle(data []byte, path string, allowMedia bool) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return irError(CodeInvalidJSON, path, "%v", err)
	}
	unknown := make([]string, 0)
	for key := range fields {
		if !styleFields[key] {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		return irError(CodeStyleProperty, path, "unsupported style propert%s: %s", plural(len(unknown)), strings.Join(sortedStrings(unknown), ", "))
	}
	// boxShadow is decoded on its own: a layer list folds into one or two
	// BoxShadow values, which a plain struct field cannot carry.
	shadowRaw, hasShadow := fields["boxShadow"]
	if hasShadow {
		delete(fields, "boxShadow")
		if string(bytes.TrimSpace(shadowRaw)) == "null" {
			hasShadow = false
		}
	}
	// Media patches are decoded on their own, so each patch names its own
	// document path and a patch cannot carry patches of its own.
	mediaRaw, hasMedia := fields["media"]
	if hasMedia {
		delete(fields, "media")
		if !allowMedia {
			return irError(CodeStyleValue, stylePath(path, "media"), "a media patch cannot have media patches of its own")
		}
		if string(bytes.TrimSpace(mediaRaw)) == "null" {
			hasMedia = false
		}
	}
	rest, err := json.Marshal(fields)
	if err != nil {
		return irError(CodeInvalidJSON, path, "%v", err)
	}
	type plain Style
	var decoded plain
	if err := json.Unmarshal(rest, &decoded); err != nil {
		return irError(CodeStyleValue, path, "%v", err)
	}
	if hasShadow {
		primary, inset, layers, shadows, err := decodeShadowDeclaration(shadowRaw)
		if err != nil {
			return irError(CodeStyleValue, path, "%v", err)
		}
		decoded.BoxShadow = primary
		decoded.BoxShadowInset = inset
		decoded.ShadowLayers = layers
		decoded.ShadowCount = shadows
	}
	if hasMedia {
		media, err := decodeMedia(mediaRaw, path)
		if err != nil {
			return err
		}
		decoded.Media = media
	}
	*s = Style(decoded)
	return s.validate(path)
}

// decodeMedia reads the breakpoint patches of one style.
func decodeMedia(data []byte, path string) (map[string]*Style, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, irError(CodeStyleValue, stylePath(path, "media"), "%v", err)
	}
	if len(fields) == 0 {
		return nil, irError(CodeStyleValue, stylePath(path, "media"), "an empty media map says nothing; omit media when there is no patch")
	}
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	patches := make(map[string]*Style, len(fields))
	for _, name := range sortedStrings(names) {
		where := stylePath(stylePath(path, "media"), name)
		if strings.TrimSpace(name) == "" {
			return nil, irError(CodeStyleValue, stylePath(path, "media"), "a media patch needs a breakpoint name")
		}
		raw := bytes.TrimSpace(fields[name])
		if len(raw) == 0 || string(raw) == "null" {
			return nil, irError(CodeStyleValue, where, "a media patch needs a style object")
		}
		patch := new(Style)
		if err := patch.decodeStyle(raw, where, false); err != nil {
			return nil, err
		}
		patches[name] = patch
	}
	return patches, nil
}

// validate checks every value the mapper has to translate. The path is the
// document path of the style, so the error names where to fix it.
func (s *Style) validate(path string) error {
	at := func(field string) string {
		if path == "" {
			return field
		}
		return path + "." + field
	}
	enum := func(field string, value *string, allowed ...string) error {
		if value == nil {
			return nil
		}
		for _, candidate := range allowed {
			if *value == candidate {
				return nil
			}
		}
		return irError(CodeStyleValue, at(field), "%q is not supported, use one of %s", *value, strings.Join(allowed, ", "))
	}
	if err := enum("display", s.Display, "flex", "inline-flex", "block", "inline", "none", "contents"); err != nil {
		return err
	}
	if err := enum("flexDirection", s.FlexDirection, "row", "column", "row-reverse", "column-reverse"); err != nil {
		return err
	}
	if err := enum("flexWrap", s.FlexWrap, "wrap", "nowrap", "wrap-reverse"); err != nil {
		return err
	}
	if err := enum("alignItems", s.AlignItems, "flex-start", "center", "flex-end", "stretch", "baseline"); err != nil {
		return err
	}
	if err := enum("alignSelf", s.AlignSelf, "flex-start", "center", "flex-end", "stretch", "baseline", "start", "end", "safe start", "safe end"); err != nil {
		return err
	}
	if err := enum("justifyContent", s.JustifyContent, "flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly"); err != nil {
		return err
	}
	if err := enum("overflow", s.Overflow, "visible", "hidden", "auto", "scroll"); err != nil {
		return err
	}
	if err := enum("textAlign", s.TextAlign, "left", "center", "right", "end"); err != nil {
		return err
	}
	if err := enum("whiteSpace", s.WhiteSpace, "normal", "nowrap", "pre-wrap", "pre"); err != nil {
		return err
	}
	if err := enum("textOverflow", s.TextOverflow, "ellipsis", "clip"); err != nil {
		return err
	}
	if err := enum("cursor", s.Cursor, "default", "pointer", "text", "not-allowed", "grab"); err != nil {
		return err
	}
	for _, gap := range []struct {
		field string
		value *float32
	}{{"gap", s.Gap}, {"rowGap", s.RowGap}, {"columnGap", s.ColumnGap}} {
		if gap.value != nil && *gap.value < 0 {
			return irError(CodeStyleValue, at(gap.field), "negative gap %v", *gap.value)
		}
	}
	for _, shadow := range []*BoxShadow{s.BoxShadow, s.BoxShadowInset} {
		if shadow == nil {
			continue
		}
		if shadow.Blur < 0 {
			return irError(CodeStyleValue, at("boxShadow")+".blur", "negative blur %v", shadow.Blur)
		}
		if _, err := parseColor(shadow.Color); err != nil {
			return irError(CodeStyleValue, at("boxShadow")+".color", "%v", err)
		}
	}
	if image := s.BackgroundImage; image != nil {
		if err := image.validate(at("backgroundImage")); err != nil {
			return err
		}
	}
	for field, color := range map[string]*string{"background": s.Background, "color": s.Color} {
		if color == nil {
			continue
		}
		if _, err := parseColor(*color); err != nil {
			return irError(CodeStyleValue, at(field), "%v", err)
		}
	}
	borders := map[string]*Border{"border": s.Border, "borderTop": s.BorderTop, "borderRight": s.BorderRight, "borderBottom": s.BorderBottom, "borderLeft": s.BorderLeft}
	for field, border := range borders {
		if border == nil {
			continue
		}
		if border.Color != "" {
			if _, err := parseColor(border.Color); err != nil {
				return irError(CodeStyleValue, at(field)+".color", "%v", err)
			}
		}
		if border.Width < 0 {
			return irError(CodeStyleValue, at(field)+".width", "negative width")
		}
	}
	for _, dim := range []struct {
		field string
		value *Dim
	}{
		{"width", s.Width}, {"height", s.Height},
		{"minWidth", s.MinWidth}, {"minHeight", s.MinHeight},
		{"maxWidth", s.MaxWidth}, {"maxHeight", s.MaxHeight},
		{"flexBasis", s.FlexBasis},
	} {
		if dim.value == nil {
			continue
		}
		if err := validateDim(*dim.value, at(dim.field)); err != nil {
			return err
		}
	}
	if err := s.validateAnchors(path); err != nil {
		return err
	}
	if err := s.Position.validate(at("position")); err != nil {
		return err
	}
	for name, state := range s.States {
		canonical, ok := styleStates[name]
		if !ok {
			return irError(CodeStyleValue, at("states."+name), "unknown interaction state")
		}
		if state == nil {
			return irError(CodeStyleValue, at("states."+name), "null state")
		}
		if err := state.validate(at("states." + canonical)); err != nil {
			return err
		}
		if len(state.States) > 0 {
			return irError(CodeStyleValue, at("states."+canonical+".states"), "nested states are not supported")
		}
		if len(state.Media) > 0 {
			return irError(CodeStyleValue, at("states."+canonical+".media"), "an interaction state cannot have media patches")
		}
	}
	return nil
}

// merge overlays the properties the other style sets; unset fields of the
// overlay keep this style's value.
func (s *Style) merge(other *Style) {
	if other == nil {
		return
	}
	if other.Display != nil {
		s.Display = other.Display
	}
	if other.FlexDirection != nil {
		s.FlexDirection = other.FlexDirection
	}
	if other.FlexWrap != nil {
		s.FlexWrap = other.FlexWrap
	}
	if other.AlignItems != nil {
		s.AlignItems = other.AlignItems
	}
	if other.AlignSelf != nil {
		s.AlignSelf = other.AlignSelf
	}
	if other.JustifyContent != nil {
		s.JustifyContent = other.JustifyContent
	}
	if other.Gap != nil {
		s.Gap = other.Gap
	}
	if other.RowGap != nil {
		s.RowGap = other.RowGap
	}
	if other.ColumnGap != nil {
		s.ColumnGap = other.ColumnGap
	}
	if other.Padding != nil {
		s.Padding = other.Padding
	}
	if other.Margin != nil {
		s.Margin = other.Margin
	}
	if other.Radius != nil {
		s.Radius = other.Radius
	}
	if other.Background != nil {
		s.Background = other.Background
	}
	if other.BackgroundImage != nil {
		s.BackgroundImage = other.BackgroundImage
	}
	if other.BoxShadow != nil {
		s.BoxShadow = other.BoxShadow
		s.BoxShadowInset = other.BoxShadowInset
		s.ShadowLayers = other.ShadowLayers
		s.ShadowCount = other.ShadowCount
	}
	if other.Border != nil {
		s.Border = other.Border
	}
	if other.BorderTop != nil {
		s.BorderTop = other.BorderTop
	}
	if other.BorderRight != nil {
		s.BorderRight = other.BorderRight
	}
	if other.BorderBottom != nil {
		s.BorderBottom = other.BorderBottom
	}
	if other.BorderLeft != nil {
		s.BorderLeft = other.BorderLeft
	}
	if other.FontSize != nil {
		s.FontSize = other.FontSize
	}
	if other.FontWeight != nil {
		s.FontWeight = other.FontWeight
	}
	if other.FontFamily != nil {
		s.FontFamily = other.FontFamily
	}
	if other.LineHeight != nil {
		s.LineHeight = other.LineHeight
	}
	if other.LetterSpacing != nil {
		s.LetterSpacing = other.LetterSpacing
	}
	if other.Color != nil {
		s.Color = other.Color
	}
	if other.Opacity != nil {
		s.Opacity = other.Opacity
	}
	if other.Overflow != nil {
		s.Overflow = other.Overflow
	}
	if other.Width != nil {
		s.Width = other.Width
	}
	if other.Height != nil {
		s.Height = other.Height
	}
	if other.MinWidth != nil {
		s.MinWidth = other.MinWidth
	}
	if other.MinHeight != nil {
		s.MinHeight = other.MinHeight
	}
	if other.MaxWidth != nil {
		s.MaxWidth = other.MaxWidth
	}
	if other.MaxHeight != nil {
		s.MaxHeight = other.MaxHeight
	}
	if other.FlexGrow != nil {
		s.FlexGrow = other.FlexGrow
	}
	if other.FlexShrink != nil {
		s.FlexShrink = other.FlexShrink
	}
	if other.FlexBasis != nil {
		s.FlexBasis = other.FlexBasis
	}
	if other.TextAlign != nil {
		s.TextAlign = other.TextAlign
	}
	if other.WhiteSpace != nil {
		s.WhiteSpace = other.WhiteSpace
	}
	if other.TextOverflow != nil {
		s.TextOverflow = other.TextOverflow
	}
	if other.Cursor != nil {
		s.Cursor = other.Cursor
	}
	if other.Position != nil {
		s.Position = other.Position
	}
	if other.AnchorName != nil {
		s.AnchorName = other.AnchorName
	}
	if other.PositionAnchor != nil {
		s.PositionAnchor = other.PositionAnchor
	}
	if other.PositionTryFallbacks != nil {
		s.PositionTryFallbacks = other.PositionTryFallbacks
	}
	if other.JustifySelf != nil {
		s.JustifySelf = other.JustifySelf
	}
	if len(other.Media) > 0 {
		// Build a new map: s.Media may be the document's own map, shared by
		// the copy styleFor resolves from.
		media := make(map[string]*Style, len(s.Media)+len(other.Media))
		for name, patch := range s.Media {
			media[name] = patch
		}
		for name, patch := range other.Media {
			media[name] = patch
		}
		s.Media = media
	}
}

// ApplyMedia merges the media patches that match width into style, broadest
// first so the narrowest breakpoint wins. breakpoints maps a patch name to the
// widest window it applies at. The caller resolves states afterwards, so a
// patch's states take part in the same CSS order as the base style's.
func (s *Style) ApplyMedia(breakpoints map[string]float32, width float32) {
	if s == nil || len(s.Media) == 0 || width < 0 {
		return
	}
	names := make([]string, 0, len(s.Media))
	for name, patch := range s.Media {
		if patch == nil {
			continue
		}
		limit, ok := breakpoints[name]
		if !ok || width > limit {
			continue
		}
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		left, right := breakpoints[names[i]], breakpoints[names[j]]
		if left != right {
			// Broadest first, so the narrowest matching breakpoint merges
			// last and wins, as the later @media (max-width) rule does.
			return left > right
		}
		return names[i] < names[j]
	})
	for _, name := range names {
		patch := s.Media[name]
		s.merge(patch)
		mergeStateStyles(s, patch)
	}
	s.Media = nil
}

// mergeStateStyles folds one patch's interaction states over a style's, so a
// patch can change what hover or focus looks like. It copies the state map
// first: the base style's map belongs to the document and must not change.
func mergeStateStyles(into *Style, patch *Style) {
	if into == nil || patch == nil || len(patch.States) == 0 {
		return
	}
	states := make(map[string]*Style, len(into.States)+len(patch.States))
	for name, state := range into.States {
		states[name] = state
	}
	for name, state := range patch.States {
		if existing := states[name]; existing != nil {
			merged := *existing
			merged.States = nil
			merged.merge(state)
			states[name] = &merged
			continue
		}
		states[name] = state
	}
	into.States = states
}

// Resolved returns the style with the interaction states that apply now
// overlaid, in CSS order: active, hover, focus, then disabled last. Media
// patches are resolved by ApplyMedia before this call, with the frame's
// window width; Resolved clears them so a returned style carries only the
// values that apply.
func (s *Style) Resolved(states visualState) *Style {
	resolved := *s
	resolved.States = nil
	resolved.Media = nil
	if s.States != nil {
		if states.active {
			resolved.merge(s.States["active"])
		}
		if states.hover {
			resolved.merge(s.States["hover"])
		}
		if states.focus {
			resolved.merge(s.States["focus"])
			resolved.merge(s.States["focus-visible"])
		}
		if states.disabled {
			resolved.merge(s.States["disabled"])
		}
	}
	return &resolved
}

// visualState is which interaction states one element is in this frame.
type visualState struct {
	hover    bool
	focus    bool
	active   bool
	disabled bool
}

// applyStyle maps one resolved style onto an element. It returns an error for a
// property the mapper cannot express, so the caller can report it instead of
// dropping it: a silently ignored style is a plugin that looks wrong.
func applyStyle(c *ui.Context, el ui.Element, style *Style) (ui.Element, error) {
	if style == nil {
		return el, nil
	}
	if style.Padding != nil {
		padding := style.Padding
		el = el.Padding(padding.Top, padding.Right, padding.Bottom, padding.Left)
	}
	if style.Margin != nil {
		margin := style.Margin
		el = el.Margin(margin.Top, margin.Right, margin.Bottom, margin.Left)
	}
	if style.Gap != nil {
		el = el.Gap(*style.Gap)
	}
	// A per-axis gap overrides the uniform one, as CSS's row-gap and
	// column-gap do over gap. Row gaps are vertical (GapY), column gaps
	// horizontal (GapX).
	if style.RowGap != nil {
		el = el.GapY(*style.RowGap)
	}
	if style.ColumnGap != nil {
		el = el.GapX(*style.ColumnGap)
	}
	if style.Radius != nil {
		el = el.Radius(*style.Radius)
	}
	if style.Background != nil {
		color, err := parseColor(*style.Background)
		if err != nil {
			return el, err
		}
		el = el.Background(color)
	}
	// The gradient paints over the background color, as CSS layers
	// background-image over background-color. ui carries one fill, so a
	// translucent gradient shows no solid color underneath it.
	if style.BackgroundImage != nil {
		gradient, err := style.BackgroundImage.linear()
		if err != nil {
			return el, err
		}
		el = el.LinearGradient(gradient)
	}
	if style.BoxShadow != nil || style.BoxShadowInset != nil {
		for _, shadow := range []*BoxShadow{style.BoxShadow, style.BoxShadowInset} {
			if shadow == nil {
				continue
			}
			color, err := parseColor(shadow.Color)
			if err != nil {
				return el, err
			}
			if shadow.Inset {
				el = el.InsetShadow(shadow.X, shadow.Y, shadow.Blur, shadow.Spread, color)
			} else {
				el = el.Shadow(shadow.X, shadow.Y, shadow.Blur, shadow.Spread, color)
			}
		}
	}
	if style.Border != nil || style.BorderTop != nil || style.BorderRight != nil || style.BorderBottom != nil || style.BorderLeft != nil {
		widths := [4]float32{}
		color := ""
		edges := [4]*Border{style.BorderTop, style.BorderRight, style.BorderBottom, style.BorderLeft}
		for i, border := range edges {
			if border == nil {
				continue
			}
			widths[i] = border.Width
			if border.Color != "" {
				if color != "" && !strings.EqualFold(color, border.Color) {
					return el, irError(CodeLayout, "style.border", "per-side border colors differ (%s, %s); MyGo draws one stroke color per element", color, border.Color)
				}
				color = border.Color
			}
		}
		if style.Border != nil {
			for i := range widths {
				if widths[i] == 0 {
					widths[i] = style.Border.Width
				}
			}
			if style.Border.Color != "" {
				if color != "" && !strings.EqualFold(color, style.Border.Color) {
					return el, irError(CodeLayout, "style.border", "per-side border colors differ (%s, %s); MyGo draws one stroke color per element", color, style.Border.Color)
				}
				color = style.Border.Color
			}
		}
		if widths != [4]float32{} {
			el = el.BorderWidth(widths[0], widths[1], widths[2], widths[3])
		}
		if color != "" {
			parsed, err := parseColor(color)
			if err != nil {
				return el, err
			}
			el = el.BorderColor(parsed)
		}
	}
	if style.FontSize != nil {
		el = el.FontSize(*style.FontSize)
	}
	if style.FontWeight != nil {
		el = el.FontWeight(*style.FontWeight)
	}
	if style.FontFamily != nil && *style.FontFamily != "" {
		el = el.Font(*style.FontFamily)
	}
	if style.LineHeight != nil {
		el = el.FixedLineHeight(*style.LineHeight)
	}
	if style.LetterSpacing != nil {
		el = el.LetterSpacing(*style.LetterSpacing)
	}
	if style.Color != nil {
		color, err := parseColor(*style.Color)
		if err != nil {
			return el, err
		}
		el = el.TextColor(color)
	}
	if style.Opacity != nil {
		el = el.Opacity(*style.Opacity)
	}
	if style.AlignItems != nil {
		align, err := alignOf("alignItems", *style.AlignItems)
		if err != nil {
			return el, err
		}
		el = el.AlignItems(align)
	}
	if style.AlignSelf != nil {
		align, err := alignOf("alignSelf", nativeSelfAlignment(*style.AlignSelf))
		if err != nil {
			return el, err
		}
		el = el.AlignSelf(align)
	}
	if style.JustifyContent != nil {
		align, err := justifyOf(*style.JustifyContent)
		if err != nil {
			return el, err
		}
		el = el.Justify(align)
	}
	if style.FlexWrap != nil {
		switch *style.FlexWrap {
		case "wrap":
			el = el.Wrap()
		case "wrap-reverse":
			el = el.WrapReverse()
		}
	}
	if style.Overflow != nil && *style.Overflow == "hidden" {
		el = el.Clip()
	}
	if style.Position != nil && (style.PositionAnchor == nil || *style.PositionAnchor == "none") {
		el = applyPosition(c, el, style.Position)
	}
	if style.Width != nil {
		el = applyDim(c, el, *style.Width, dimWidth)
	}
	if style.Height != nil {
		el = applyDim(c, el, *style.Height, dimHeight)
	}
	if style.MinWidth != nil {
		el = applyMinMax(c, el, *style.MinWidth, dimMinWidth)
	}
	if style.MinHeight != nil {
		el = applyMinMax(c, el, *style.MinHeight, dimMinHeight)
	}
	if style.MaxWidth != nil {
		el = applyMinMax(c, el, *style.MaxWidth, dimMaxWidth)
	}
	if style.MaxHeight != nil {
		el = applyMinMax(c, el, *style.MaxHeight, dimMaxHeight)
	}
	if style.FlexGrow != nil {
		el = el.Grow(*style.FlexGrow)
	}
	if style.FlexShrink != nil {
		el = el.Shrink(*style.FlexShrink)
	}
	if style.FlexBasis != nil {
		if style.FlexBasis.Unit == DimPercent {
			el = el.BasisPercent(style.FlexBasis.Value)
		} else if value, ok := resolveDim(*style.FlexBasis, c); ok {
			el = el.Basis(value)
		}
	}
	if style.TextAlign != nil {
		el = el.TextAlign(textAlignOf(*style.TextAlign))
	}
	if style.WhiteSpace != nil {
		switch *style.WhiteSpace {
		case "nowrap":
			el = el.NoWrap()
		case "pre-wrap", "pre":
			el = el.PreserveSpaces()
		}
	}
	if style.TextOverflow != nil && *style.TextOverflow == "ellipsis" {
		el = el.Ellipsis("…")
	}
	if style.Cursor != nil {
		el = el.Cursor(cursorOf(*style.Cursor))
	}
	return el, nil
}

// applyPosition maps CSS position onto ui's positioning: Absolute takes an
// element out of its parent's flow, a bare inset moves one that stays in it, and
// ZIndex orders the paint. A fixed element is built in the window overlay by
// materialize.go, and here becomes absolute inside it.
func applyPosition(c *ui.Context, el ui.Element, position *Position) ui.Element {
	if position == nil {
		return el
	}
	switch position.Kind {
	case "absolute", "fixed":
		el = el.Absolute()
	case "relative", "static":
		// Relative uses the insets below, as CSS does; static ignores them.
	}
	if position.Inset != nil && position.Kind != "static" {
		el = applyInset(c, el, position.Inset.Top, insetTop)
		el = applyInset(c, el, position.Inset.Right, insetRight)
		el = applyInset(c, el, position.Inset.Bottom, insetBottom)
		el = applyInset(c, el, position.Inset.Left, insetLeft)
	}
	if position.ZIndex != nil {
		el = el.ZIndex(*position.ZIndex)
	}
	return el
}

type insetSide uint8

const (
	insetTop insetSide = iota
	insetRight
	insetBottom
	insetLeft
)

// applyInset places one side with a percentage of the parent, or with a DIP
// value resolved from px/vw/vh/vmin/vmax and computed lengths.
func applyInset(c *ui.Context, el ui.Element, dim *Dim, side insetSide) ui.Element {
	if dim == nil || dim.Unit == DimAuto {
		return el
	}
	if dim.Unit == DimPercent {
		switch side {
		case insetTop:
			return el.TopPercent(dim.Value)
		case insetRight:
			return el.RightPercent(dim.Value)
		case insetBottom:
			return el.BottomPercent(dim.Value)
		default:
			return el.LeftPercent(dim.Value)
		}
	}
	value, ok := resolveDim(*dim, c)
	if !ok {
		return el
	}
	switch side {
	case insetTop:
		return el.Top(value)
	case insetRight:
		return el.Right(value)
	case insetBottom:
		return el.Bottom(value)
	default:
		return el.Left(value)
	}
}

type dimTarget uint8

const (
	dimWidth dimTarget = iota
	dimHeight
	dimMinWidth
	dimMinHeight
	dimMaxWidth
	dimMaxHeight
)

func applyDim(c *ui.Context, el ui.Element, dim Dim, target dimTarget) ui.Element {
	if dim.Unit == DimPercent {
		if target == dimWidth {
			return el.WidthPercent(dim.Value)
		}
		return el.HeightPercent(dim.Value)
	}
	value, ok := resolveDim(dim, c)
	if !ok {
		return el
	}
	if target == dimWidth {
		return el.Width(value)
	}
	return el.Height(value)
}

func applyMinMax(c *ui.Context, el ui.Element, dim Dim, target dimTarget) ui.Element {
	if dim.Unit == DimAuto {
		return el
	}
	if dim.Unit == DimPercent {
		switch target {
		case dimMinWidth:
			return el.MinWidthPercent(dim.Value)
		case dimMinHeight:
			return el.MinHeightPercent(dim.Value)
		case dimMaxWidth:
			return el.MaxWidthPercent(dim.Value)
		case dimMaxHeight:
			return el.MaxHeightPercent(dim.Value)
		}
		return el
	}
	value, ok := resolveDim(dim, c)
	if !ok {
		return el
	}
	switch target {
	case dimMinWidth:
		return el.MinWidth(value)
	case dimMinHeight:
		return el.MinHeight(value)
	case dimMaxWidth:
		return el.MaxWidth(value)
	case dimMaxHeight:
		return el.MaxHeight(value)
	}
	return el
}

// parseColor accepts "#rgb", "#rgba", "#rrggbb" and "#rrggbbaa".
func parseColor(text string) (ui.Color, error) {
	trimmed := strings.TrimSpace(text)
	if len(trimmed) != 4 && len(trimmed) != 5 && len(trimmed) != 7 && len(trimmed) != 9 {
		return ui.Color{}, fmt.Errorf("invalid color %q", text)
	}
	if !strings.HasPrefix(trimmed, "#") {
		return ui.Color{}, fmt.Errorf("invalid color %q", text)
	}
	for _, digit := range trimmed[1:] {
		switch {
		case digit >= '0' && digit <= '9':
		case digit >= 'a' && digit <= 'f':
		case digit >= 'A' && digit <= 'F':
		default:
			return ui.Color{}, fmt.Errorf("invalid color %q", text)
		}
	}
	return ui.Hex(trimmed), nil
}

func textAlignOf(value string) ui.Align {
	switch value {
	case "center":
		return ui.Center
	case "right", "end":
		return ui.End
	}
	return ui.Start
}

func cursorOf(value string) ui.Cursor {
	switch value {
	case "pointer":
		return ui.CursorPointer
	case "text":
		return ui.CursorText
	case "not-allowed":
		return ui.CursorNotAllowed
	case "grab":
		return ui.CursorPointer
	}
	return ui.CursorDefault
}

func sortedStrings(values []string) []string {
	result := append([]string(nil), values...)
	for i := 1; i < len(result); i++ {
		for j := i; j > 0 && result[j] < result[j-1]; j-- {
			result[j], result[j-1] = result[j-1], result[j]
		}
	}
	return result
}

func plural(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}

// marshalStyle is used by tests and the coverage report to show a resolved
// style. It omits unset fields like the JSON form.
func marshalStyle(style *Style) string {
	if style == nil {
		return "{}"
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(style); err != nil {
		return "{}"
	}
	return strings.TrimSpace(buffer.String())
}
