package nativeplugin

import "testing"

func TestGojaEngineInstallsPreloadGlobals(t *testing.T) {
	host := NewGojaHost(GojaOptions{Preload: map[string]any{
		"__DSH_LOCALE__":     "ja",
		"__DSH_BOOT_READY__": true,
	}})
	defer func() { _ = host.Close() }()
	source := []byte("globalThis.__np = { read: function () { return window.__DSH_LOCALE__ + ':' + __DSH_LOCALE__ + ':' + (typeof window.__DSH_BOOT_READY__.then === 'function'); } };")
	if err := host.Start(source, newFakeAPI()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	result, err := host.Call("read", Call{})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if result != "ja:ja:true" {
		t.Fatalf("preload globals = %q, want ja:ja:true", result)
	}
}
