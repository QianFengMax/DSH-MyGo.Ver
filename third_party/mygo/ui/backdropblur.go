package ui

import (
	"math"

	"github.com/egoist/mygo/internal/scene"
)

// BackdropBlur blurs what was painted behind the element, as CSS's
// backdrop-filter: blur() does: sigma is the standard deviation of a
// Gaussian, in DIPs, as Blur's is, clipped to the element's border box and
// Radius, and painted under its background, border and children, so a
// background painted whole hides it:
//
//	ui.Row(c).Padding(8, 16).Radius(22).BackdropBlur(16).
//		Background(ui.RGBA(255, 255, 255, 0.62))
//
// What it reads is what the frame painted before the element, and the
// element's own shadows are not of it: a card over a scrolling list blurs
// the list under it. An element painted into a layer, as one with an
// Effect, a Blur or a Cache is, has that layer's pixels behind it rather
// than the window's, so put the blur outside such an element. At an
// opacity below 1 the blur and the background over it paint each at that
// opacity, where CSS paints the two as one group. The blur costs a
// capture of the area around the element and a Gaussian over it each
// frame the element paints, on the CPU or the GPU; the effect is compiled
// the first time the GPU draws it (Windows keeps it in its shader cache).
func (e *node) BackdropBlur(sigma float32) *node {
	e.backdropBlur = max(sigma, 0)
	return e
}

// backdropBlur paints what was painted behind e, blurred by its
// BackdropBlur, under its background: an effect of the element's box and
// Radius, whose blur the renderers' backdrop passes compute
// (scene.BackdropOf).
func (p *Painter) backdropBlur(e *node, box Rect) {
	if e.backdropBlur <= 0 || box.W <= 0 || box.H <= 0 {
		return
	}
	p.Effect(backdropBlurEffect, box, e.radius, e.backdropBlur*p.scale, [5][4]float32{})
}

// backdropBlurEffect draws the element's backdrop, blurred, with its
// alpha: the renderers capture and blur the ops painted before it, as
// they do for the glass plugin's blur, and the effect samples the result.
// The shaders are blur.metal, blur.hlsl and blur.glsl of package glass,
// without its mask and tone.
var backdropBlurEffect = &scene.Effect{
	Name:     "backdrop blur",
	Backdrop: true,
	Metal:    scene.EffectCode{Source: backdropBlurMetal},
	HLSL:     scene.EffectCode{Source: backdropBlurHLSL},
	GLSL:     backdropBlurGLSL,
	Pixels:   func() scene.EffectPixels { return backdropBlurPixels{} },
}

// backdropBlurPixels draws the effect on the CPU, as its shaders do on the
// GPU: the backdrop, with its alpha.
type backdropBlurPixels struct{}

// Begin readies drawing an effect, which this one reads nothing of.
func (backdropBlurPixels) Begin(*scene.EffectOp, scene.Rect, [4]float32) {}

// Color returns the backdrop at the pixel center (x, y), premultiplied.
func (backdropBlurPixels) Color(x, y float32, b *scene.BackdropImage) [4]float32 {
	if b == nil || b.W <= 0 || b.H <= 0 || len(b.Pix) < 4*b.W*b.H {
		return [4]float32{}
	}
	return sampleBackdropRGBA(b, x, y)
}

// sampleBackdropRGBA returns the backdrop at (x, y), in the pixels the
// effect is drawn in, with its alpha, premultiplied: filtered bilinearly
// from its texels and clamped to its edges, as scene.BackdropImage.Sample
// filters the color, and as the shaders' blurSample does.
func sampleBackdropRGBA(b *scene.BackdropImage, x, y float32) [4]float32 {
	x, y = b.Transform.Point(x, y)
	k := float32(b.Down)
	u := (x-float32(b.Area.Min.X))/k - 0.5
	v := (y-float32(b.Area.Min.Y))/k - 0.5
	fu, fv := floor32(u), floor32(v)
	tx, ty := u-fu, v-fv
	x0, y0 := min(max(int(fu), 0), b.W-1), min(max(int(fv), 0), b.H-1)
	x1, y1 := min(max(int(fu)+1, 0), b.W-1), min(max(int(fv)+1, 0), b.H-1)
	p00, p10 := b.Pix[4*(y0*b.W+x0):][:4], b.Pix[4*(y0*b.W+x1):][:4]
	p01, p11 := b.Pix[4*(y1*b.W+x0):][:4], b.Pix[4*(y1*b.W+x1):][:4]
	var c [4]float32
	for i := range c {
		top := p00[i]*(1-tx) + p10[i]*tx
		bot := p01[i]*(1-tx) + p11[i]*tx
		c[i] = top*(1-ty) + bot*ty
	}
	return c
}

func floor32(v float32) float32 { return float32(math.Floor(float64(v))) }

// backdropBlurHLSL is the effect in HLSL, as blur.hlsl is the glass's
// blur: the backdrop's texels with their alpha, sampled as sampleBackdrop
// samples them.
const backdropBlurHLSL = `
float4 blurTexel(int2 p, int2 size) {
	return backdropTex.Load(int3(clamp(p, int2(0, 0), size - 1), 0));
}

float4 blurSample(Effect e, float2 q) {
	q = framePoint(e, q);
	float2 u = (q - e.area.xy) / e.down - 0.5;
	float2 f = floor(u);
	float2 w = u - f;
	int2 p = int2(f);
	int2 size = int2(e.area.zw);
	float4 top = blurTexel(p, size) * (1 - w.x) + blurTexel(p + int2(1, 0), size) * w.x;
	float4 bot = blurTexel(p + int2(0, 1), size) * (1 - w.x) + blurTexel(p + int2(1, 1), size) * w.x;
	return top * (1 - w.y) + bot * w.y;
}

float4 effect(float2 p, Effect e) {
	return blurSample(e, p);
}
`

// backdropBlurGLSL is the effect in GLSL 3.30, as blur.glsl is the
// glass's blur.
const backdropBlurGLSL = `
vec4 blurTexel(ivec2 p, ivec2 size) {
	return texelFetch(uBackdrop, clamp(p, ivec2(0), size - 1), 0);
}

vec4 blurSample(Effect e, vec2 q) {
	q = framePoint(e, q);
	vec2 u = (q - e.area.xy) / e.down - 0.5;
	vec2 f = floor(u);
	vec2 w = u - f;
	ivec2 p = ivec2(f);
	ivec2 size = ivec2(e.area.zw);
	vec4 top = blurTexel(p, size) * (1.0 - w.x) + blurTexel(p + ivec2(1, 0), size) * w.x;
	vec4 bot = blurTexel(p + ivec2(0, 1), size) * (1.0 - w.x) + blurTexel(p + ivec2(1, 1), size) * w.x;
	return top * (1.0 - w.y) + bot * w.y;
}

vec4 effect(vec2 p, Effect e) {
	return blurSample(e, p);
}
`

// backdropBlurMetal is the effect in Metal Shading Language, as
// blur.metal is the glass's blur.
const backdropBlurMetal = `
float4 blurTexel(texture2d<float> t, int2 p, int2 size) {
	return t.read(uint2(clamp(p, int2(0), size - 1)));
}

float4 blurSample(texture2d<float> t, Effect e, float2 q) {
	q = framePoint(e, q);
	float2 u = (q - e.area.xy) / e.down - 0.5f;
	float2 f = floor(u);
	float2 w = u - f;
	int2 p = int2(f);
	int2 size = int2(e.area.zw);
	float4 top = blurTexel(t, p, size) * (1.0f - w.x) + blurTexel(t, p + int2(1, 0), size) * w.x;
	float4 bot = blurTexel(t, p + int2(0, 1), size) * (1.0f - w.x) + blurTexel(t, p + int2(1, 1), size) * w.x;
	return top * (1.0f - w.y) + bot * w.y;
}

float4 effect(float2 p, Effect e, texture2d<float> backdrop) {
	return blurSample(backdrop, e, p);
}
`
