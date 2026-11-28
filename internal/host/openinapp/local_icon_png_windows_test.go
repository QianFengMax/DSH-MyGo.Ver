//go:build windows

package openinapp

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLocalOpenerIconExtractsRealExplorerPNG(t *testing.T) {
	opener := NewLocalOpener()
	icon, err := opener.Icon(context.Background(), "explorer")
	if err != nil {
		t.Fatalf("default local Explorer icon: %v", err)
	}
	assertLocalPNG(t, icon, 32)
	source := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	direct, err := extractExecutableIcon(context.Background(), source)
	if err != nil || !bytes.Equal(icon.Bytes, direct.Bytes) {
		t.Fatalf("default icon does not match this machine's Explorer resource: %v", err)
	}
	// Consumers cannot mutate the cache through their returned byte slice.
	icon.Bytes[0] = 0
	again, err := opener.Icon(context.Background(), "explorer")
	if err != nil || !bytes.Equal(again.Bytes, direct.Bytes) {
		t.Fatalf("consumer corrupted cached PNG: %v", err)
	}
	if evidence := os.Getenv("OPENINAPP_ICON_EVIDENCE"); evidence != "" {
		if err := os.WriteFile(evidence, again.Bytes, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLocalOpenerIconUsesResolvedExecutableWithUnicodePath(t *testing.T) {
	f := newLocalFixture(t)
	path := f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	// Copy a genuine host executable with an embedded application icon into an
	// isolated, spaced install path; resolution and extraction remain real.
	source := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	unicodeRoot := f.mkdir("本机 应用")
	unicodePath := filepath.Join(unicodeRoot, "Code.exe")
	if err := os.WriteFile(unicodePath, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	f.registryDumps[appPathsRoots[0]] = `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\App Paths\Code.exe
    (Default)    REG_SZ    ` + unicodePath + "\n"
	icon, err := f.opener().Icon(context.Background(), "vscode")
	if err != nil {
		t.Fatalf("resolved unicode executable icon: %v", err)
	}
	assertLocalPNG(t, icon, 32)
	direct, err := extractExecutableIcon(context.Background(), source)
	if err != nil || !bytes.Equal(icon.Bytes, direct.Bytes) {
		t.Fatalf("resolved app did not use its installed executable's resource: %v", err)
	}
}

func TestLocalIconDoesNotInventArtworkForMissingResources(t *testing.T) {
	f := newLocalFixture(t)
	f.writeFile("local", "Programs", "Microsoft VS Code", "Code.exe")
	opener := f.opener()
	icon, err := opener.Icon(context.Background(), "vscode")
	if !errors.Is(err, fs.ErrNotExist) || len(icon.Bytes) != 0 {
		t.Fatalf("non-executable icon = %+v, %v; want unavailable", icon, err)
	}
	_, err = opener.Icon(context.Background(), "not-installed")
	if !errors.Is(err, ErrUnknownApp) {
		t.Fatalf("unknown app icon = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := opener.Icon(ctx, "explorer"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled icon extraction = %v", err)
	}
	missing, err := extractExecutableIcon(context.Background(), filepath.Join(f.root, "missing.exe"))
	if !errors.Is(err, fs.ErrNotExist) || len(missing.Bytes) != 0 {
		t.Fatalf("missing binary = %+v, %v", missing, err)
	}
}

func TestNativeIconExtractionReleasesUSERAndGDIHandles(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	source := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	// Load DLLs and let GDI initialize its process caches before measuring.
	if _, err := extractExecutableIcon(context.Background(), source); err != nil {
		t.Fatal(err)
	}
	resources := iconUser32.NewProc("GetGuiResources")
	currentProcess, _, _ := iconKernel32.NewProc("GetCurrentProcess").Call()
	counts := func() [2]uintptr {
		gdi, _, _ := resources.Call(currentProcess, 0)
		user, _, _ := resources.Call(currentProcess, 1)
		return [2]uintptr{gdi, user}
	}
	before := counts()
	for range 128 {
		if _, err := extractExecutableIcon(context.Background(), source); err != nil {
			t.Fatal(err)
		}
	}
	after := counts()
	t.Logf("128 extractions: GDI %d -> %d, USER %d -> %d", before[0], after[0], before[1], after[1])
	if after[0] > before[0]+1 || after[1] > before[1]+1 {
		t.Fatalf("native icon extraction leaked handles: before %v, after %v", before, after)
	}
}

func assertLocalPNG(t *testing.T, icon Icon, size int) {
	t.Helper()
	if icon.ContentType != "image/png" {
		t.Fatalf("ContentType = %q", icon.ContentType)
	}
	img, err := png.Decode(bytes.NewReader(icon.Bytes))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != size || img.Bounds().Dy() != size {
		t.Fatalf("icon bounds = %v, want %dx%d", img.Bounds(), size, size)
	}
	distinct := map[[4]uint32]bool{}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			distinct[[4]uint32{r, g, b, a}] = true
		}
	}
	if len(distinct) < 8 {
		t.Fatalf("expected actual application artwork, got only %d distinct pixels", len(distinct))
	}
}
