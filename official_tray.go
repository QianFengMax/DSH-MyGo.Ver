package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"image/png"

	"github.com/egoist/mygo"
)

// The official Windows tray bitmap. apps/desktop renderers draw it from
// resources/icon-windows.svg at 16, 20, 24, 32, 40, 48 and 64 pixels and pack
// the results as resources/tray.ico (apps/desktop/README.zh.md:78); the
// unmodified resource is kept here as assets/official/tray.ico, under the
// release's MIT license in assets/official/LICENSE.txt (official_assets.go:16-18).
//
//go:embed assets/official/tray.ico
var officialTrayICO []byte

// pngSignature starts every PNG stream the Windows ICO entries hold.
var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// trayIconPNG returns the PNG bitmap a tray icon shows, taken from the official
// multi-size ICO. MyGo's tray takes a PNG (third_party/mygo/modules.go:886) and
// Windows picks the bitmap for the display scale from the sizes the ICO carries
// (apps/desktop/README.zh.md:78); the 32px entry is the 1x desktop size, and the
// notification area scales it for other DPI settings. It returns nil when the
// ICO holds no PNG entry, and the tray then installs without a bitmap.
func trayIconPNG(ico []byte) []byte {
	if len(ico) < 6 || ico[0] != 0 || ico[1] != 0 || ico[2] != 1 || ico[3] != 0 {
		return nil
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	const iconDirEntrySize = 16
	best, bestSize, bestDistance := -1, 0, 1<<30
	for i := 0; i < count; i++ {
		entry := 6 + i*iconDirEntrySize
		if entry+iconDirEntrySize > len(ico) {
			break
		}
		width := int(ico[entry])
		if width == 0 { // 0 means 256 pixels in an ICO directory entry
			width = 256
		}
		size := int(binary.LittleEndian.Uint32(ico[entry+8:]))
		offset := int(binary.LittleEndian.Uint32(ico[entry+12:]))
		if size <= 0 || offset < 0 || offset+size > len(ico) {
			continue
		}
		data := ico[offset : offset+size]
		if !bytes.HasPrefix(data, pngSignature) {
			continue // a BMP entry; the official ICO packs PNG for every size
		}
		distance := width - 32
		if distance < 0 {
			distance = -distance
		}
		if distance < bestDistance {
			best, bestSize, bestDistance = offset, size, distance
		}
	}
	if best < 0 {
		return nil
	}
	return ico[best : best+bestSize]
}

// trayIconSize reports the PNG entry's size, 0 when data is no PNG. The ICO
// directory promises a size; the bitmap is what Windows draws.
func trayIconSize(data []byte) (width, height int) {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

// installTray adds the always-present notification-area icon: the way back to a
// hidden window and the explicit quit entry (apps/desktop/README.zh.md:78,
// tray.ts:17). The icon stays for the whole run; a failure leaves the window
// reachable by launching the application again (main.ts:1254-1258).
func (a *desktop) installTray() {
	icon := trayIconPNG(officialTrayICO)
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "dsh-mygo",
		Icon:    icon,
		ToolTip: desktopProductName, // tray.setToolTip(messages.aboutProduct), tray.ts:34
		Menu:    a.trayMenu(),
	})
	if err != nil {
		return
	}
	// A single click shows and focuses the window (tray.ts:25); the context menu
	// belongs to the right click (tray.ts:35-39).
	tray.OnClick(func() { a.activate() })
	shellWindow.mu.Lock()
	shellWindow.tray = tray
	shellWindow.mu.Unlock()
	mygo.App.OnLocaleChanged(func(string) {
		if !shellWindow.quitting() {
			tray.SetMenu(a.trayMenu())
		}
	})
}

// trayMenu is the tray's context menu: 打开 <product>, a separator, 退出 <product>
// (tray.ts:35-39 with messages.openApplication/quitApplication, locale.ts:239-240).
func (a *desktop) trayMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: nativeDesktopText(a.nativeLocale(), "openApplication"), Click: func(*mygo.MenuItem, *mygo.Window) { a.activate() }},
		mygo.Separator(),
		// The tray's quit runs the same confirmation as every other quit entry
		// (tray.ts:14, README.zh.md:80).
		{Label: nativeDesktopText(a.nativeLocale(), "quitApplication"), Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
}
