package main

import "os"

// nativePreloadGlobals mirrors the renderer preload values the official desktop
// exposes before plugin code runs. The native runtime keeps its own process, so
// these are the facts it can answer without a BrowserWindow: locale, transport,
// host paths and boot readiness.
func (a *desktop) nativePreloadGlobals() map[string]any {
	locale := a.nativePluginLocale()
	home, _ := os.UserHomeDir()
	paths := map[string]any{
		"home":      home,
		"state":     a.stateDir,
		"workspace": a.project.Path,
	}
	return map[string]any{
		"__DSH_LOCALE__":     locale,
		"__DSH_HOST_PATHS__": paths,
		"__DSH_BOOT__": map[string]any{
			"locale":    locale,
			"platform":  "desktop",
			"transport": "native",
			"desktop":   true,
		},
		"__DSH_BOOT_READY__":   true,
		"__DSH_TRANSPORT__":    map[string]any{"kind": "native"},
		"__DSH_PDFJS_ASSETS__": "",
	}
}
