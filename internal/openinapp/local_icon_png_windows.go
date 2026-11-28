//go:build windows

package openinapp

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	iconKernel32 = syscall.NewLazyDLL("kernel32.dll") // KnownDLL
	iconUser32   = iconSystemDLL("user32.dll")
	iconGDI32    = iconSystemDLL("gdi32.dll")
	iconShell32  = iconSystemDLL("shell32.dll")

	iconExtractIconEx    = iconShell32.NewProc("ExtractIconExW")
	iconDestroyIcon      = iconUser32.NewProc("DestroyIcon")
	iconDrawIconEx       = iconUser32.NewProc("DrawIconEx")
	iconCreateDC         = iconGDI32.NewProc("CreateCompatibleDC")
	iconDeleteDC         = iconGDI32.NewProc("DeleteDC")
	iconCreateDIBSection = iconGDI32.NewProc("CreateDIBSection")
	iconSelectObject     = iconGDI32.NewProc("SelectObject")
	iconDeleteObject     = iconGDI32.NewProc("DeleteObject")
	iconGDIFlush         = iconGDI32.NewProc("GdiFlush")
)

func iconSystemDLL(name string) *syscall.LazyDLL {
	var directory [32768]uint16
	n, _, err := iconKernel32.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&directory[0])), uintptr(len(directory)))
	if n == 0 || n >= uintptr(len(directory)) {
		panic(fmt.Sprintf("openinapp: Windows system directory: %v", err))
	}
	return syscall.NewLazyDLL(filepath.Join(syscall.UTF16ToString(directory[:n]), name))
}

// ExtractIconExW reads the real binary's first icon resource. Unlike shell
// association APIs, it does not substitute a stock application icon when the
// executable has no artwork. Every returned HICON belongs to this call.
func extractExecutableIcon(ctx context.Context, source string) (Icon, error) {
	if err := ctx.Err(); err != nil {
		return Icon{}, err
	}
	if !isFile(source) {
		return Icon{}, fmt.Errorf("openinapp: executable icon: %w", fs.ErrNotExist)
	}
	path, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return Icon{}, fmt.Errorf("openinapp: icon path: %w", err)
	}
	// A memory DC created from a nil HDC belongs to its creating thread. Keep
	// extraction, drawing, and disposal on that thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var large, small uintptr
	count, _, _ := iconExtractIconEx.Call(uintptr(unsafe.Pointer(path)), 0,
		uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1)
	if large != 0 {
		defer iconDestroyIcon.Call(large)
	}
	if small != 0 && small != large {
		defer iconDestroyIcon.Call(small)
	}
	if count == 0 || count == ^uintptr(0) || (large == 0 && small == 0) {
		return Icon{}, fmt.Errorf("openinapp: executable has no icon resource: %w", fs.ErrNotExist)
	}
	handle := large
	if handle == 0 {
		handle = small
	}
	black, err := renderLocalIcon(handle, 0)
	if err != nil {
		return Icon{}, err
	}
	white, err := renderLocalIcon(handle, 255)
	if err != nil {
		return Icon{}, err
	}
	if err := ctx.Err(); err != nil {
		return Icon{}, err
	}
	// Two backgrounds recover both modern alpha and legacy AND-mask icons.
	// DrawIconEx composites premultiplied RGB; PNG's NRGBA needs straight RGB.
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for offset := 0; offset < len(black); offset += 4 {
		difference := 0
		for channel := 0; channel < 3; channel++ {
			if delta := int(white[offset+channel]) - int(black[offset+channel]); delta > difference {
				difference = delta
			}
		}
		alpha := 255 - difference
		img.Pix[offset+3] = byte(alpha)
		if alpha == 0 {
			continue
		}
		for channel := 0; channel < 3; channel++ {
			value := (int(black[offset+2-channel])*255 + alpha/2) / alpha
			if value > 255 {
				value = 255
			}
			img.Pix[offset+channel] = byte(value)
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return Icon{}, fmt.Errorf("openinapp: encode executable icon: %w", err)
	}
	return Icon{Bytes: encoded.Bytes(), ContentType: "image/png"}, nil
}

type iconBitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

func renderLocalIcon(handle uintptr, background byte) ([]byte, error) {
	const size = 32
	dc, _, err := iconCreateDC.Call(0)
	if dc == 0 {
		return nil, fmt.Errorf("openinapp: icon device context: %v", err)
	}
	defer iconDeleteDC.Call(dc)
	header := iconBitmapInfoHeader{Width: size, Height: -size, Planes: 1, BitCount: 32}
	header.Size = uint32(unsafe.Sizeof(header))
	var bits unsafe.Pointer
	bitmap, _, err := iconCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap != 0 {
		defer iconDeleteObject.Call(bitmap)
	}
	if bitmap == 0 || bits == nil {
		return nil, fmt.Errorf("openinapp: icon bitmap: %v", err)
	}
	previous, _, err := iconSelectObject.Call(dc, bitmap)
	if previous == 0 || previous == ^uintptr(0) {
		return nil, fmt.Errorf("openinapp: select icon bitmap: %v", err)
	}
	// Restore the original object before deleting the DIB or its memory DC.
	defer iconSelectObject.Call(dc, previous)
	pixels := unsafe.Slice((*byte)(bits), size*size*4)
	for offset := 0; offset < len(pixels); offset += 4 {
		pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3] = background, background, background, 255
	}
	const drawNormal = 0x0003
	ok, _, err := iconDrawIconEx.Call(dc, 0, 0, handle, size, size, 0, 0, drawNormal)
	if ok == 0 {
		return nil, fmt.Errorf("openinapp: draw icon: %v", err)
	}
	iconGDIFlush.Call()
	return bytes.Clone(pixels), nil
}
