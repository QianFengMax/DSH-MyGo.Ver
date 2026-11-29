//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestGPUDevice(t *testing.T) {
	system := func(t *testing.T, devices []string, drivers map[string]string) string {
		root := t.TempDir()
		for _, d := range devices {
			p := filepath.Join(root, "dev", d)
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, nil, 0o644)
		}
		for node, driver := range drivers {
			dev := filepath.Join(root, "sys", "class", "drm", node, "device")
			os.MkdirAll(dev, 0o755)
			if err := os.Symlink(filepath.Join("..", "..", "bus", "pci", "drivers", driver), filepath.Join(dev, "driver")); err != nil {
				t.Fatal(err)
			}
		}
		return root
	}
	for _, c := range []struct {
		name    string
		devices []string
		drivers map[string]string
		gallium string
		want    bool
	}{
		{"nothing", nil, nil, "", false},
		{"Intel", []string{"dri/renderD128"}, map[string]string{"renderD128": "i915"}, "", true},
		{"AMD and simpledrm", nil, map[string]string{"renderD128": "simpledrm", "renderD129": "amdgpu"}, "", true},
		{"a virtual machine", []string{"dri/card0"}, map[string]string{"renderD128": "bochs-drm"}, "", false},
		{"NVIDIA", []string{"nvidia0"}, nil, "", true},
		{"WSL", []string{"dxg"}, nil, "", false},
		{"WSL with d3d12", []string{"dxg"}, nil, "d3d12", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := gpuDeviceIn(system(t, c.devices, c.drivers), c.gallium); got != c.want {
				t.Errorf("gpuDevice = %v, want %v", got, c.want)
			}
		})
	}
}
func TestGLFlavorIsRecordedOnce(t *testing.T) {
	// Read the fields instead of copying the struct: it holds a sync.Once.
	glFlavor.once = sync.Once{}
	glFlavor.known, glFlavor.es = false, false
	t.Cleanup(func() {
		glFlavor.once = sync.Once{}
		glFlavor.known, glFlavor.es = false, false
	})
	setGLFlavor(true)
	if !glFlavor.known || !glFlavor.es {
		t.Fatalf("first choice not recorded: known=%v es=%v", glFlavor.known, glFlavor.es)
	}
	// A later window must use the flavor the probe decided, not override it.
	setGLFlavor(false)
	if !glFlavor.es {
		t.Fatal("a later call changed the recorded flavor")
	}
}

func TestSoftwareGL(t *testing.T) {
	for _, name := range []string{"llvmpipe (LLVM 21.1.8, 128 bits)", "softpipe", "SWRast", "Software Rasterizer"} {
		if !softwareGL(name) {
			t.Errorf("softwareGL(%q) = false", name)
		}
	}
	for _, name := range []string{"FD740", "Mali-G715", "Panfrost", "NVIDIA GeForce RTX 4090", "AMD Radeon 780M", "Apple M3"} {
		if softwareGL(name) {
			t.Errorf("softwareGL(%q) = true; a GPU renderer must not be taken for the CPU", name)
		}
	}
}

// A forced flavor must be recorded like a probed one: later windows reuse it
// and the probe reports whether the context was OpenGL ES.
func TestSetGLFlavorRecordsForcedChoice(t *testing.T) {
	glFlavor.once = sync.Once{}
	glFlavor.known, glFlavor.es = false, false
	t.Cleanup(func() {
		glFlavor.once = sync.Once{}
		glFlavor.known, glFlavor.es = false, false
	})
	setGLFlavor(true)
	setGLFlavor(false)
	if !glFlavor.known || !glFlavor.es {
		t.Fatalf("forced flavor not kept: known=%v es=%v", glFlavor.known, glFlavor.es)
	}
}

func TestDescribeProbe(t *testing.T) {
	for _, c := range []struct{ renderer, failure, want string }{
		{"", "no GPU device", "no GPU device"},
		{"", "", "no OpenGL context"},
		{"FD740", "", "OpenGL drew with FD740"},
		{"FD740", "GDK has no OpenGL", "GDK has no OpenGL (FD740)"},
	} {
		if got := describeProbe(c.renderer, c.failure); got != c.want {
			t.Errorf("describeProbe(%q, %q) = %q, want %q", c.renderer, c.failure, got, c.want)
		}
	}
}
