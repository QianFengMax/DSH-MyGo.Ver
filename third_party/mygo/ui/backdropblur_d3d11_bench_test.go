//go:build windows

package ui

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/gpu/d3d11"
	"github.com/egoist/mygo/internal/scene"
)

// BenchmarkBackdropBlurGPU draws the frames of the blur's scene at 1080p
// with Direct3D 11 into a window that never shows: GPU-ms is what the GPU
// spent drawing a frame, by its timestamps, and ms/op the CPU building,
// laying out and painting the scene, the GPU's wait included.
func BenchmarkBackdropBlurGPU(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for _, sigma := range []float32{0, 4, 8, 16, 24, 32, 48, 64} {
		b.Run(fmt.Sprintf("sigma%g", sigma), func(b *testing.B) {
			o, err := d3d11.NewOffscreen(blurBenchW, blurBenchH)
			if err != nil {
				b.Skip("no Direct3D 11:", err)
			}
			defer o.Release()
			var gpu time.Duration
			f := newBlurBenchFrames(sigma, func(s *scene.Scene) {
				d, err := o.Render(s)
				if err != nil {
					b.Fatal(err)
				}
				gpu += d
			})
			gpu = 0
			for b.Loop() {
				f.next()
			}
			b.ReportMetric(gpu.Seconds()*1000/float64(b.N), "GPU-ms")
		})
	}
}

// BenchmarkBackdropBlurCompile times compiling the effect's HLSL, as the
// first frame drawing a backdrop blur does before Windows keeps it in its
// shader cache.
func BenchmarkBackdropBlurCompile(b *testing.B) {
	for b.Loop() {
		if _, err := d3d11.CompileEffect(backdropBlurHLSL); err != nil {
			b.Fatal(err)
		}
	}
}
