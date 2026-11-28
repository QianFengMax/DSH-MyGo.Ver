package nativeplugin

import "time"

// bridge.go is the host-facing glue: what a plugin may reach beyond its own
// tree. The runtime implements LogicAPI itself (state.go), and this file names
// the subset a shell wires up when it loads a plugin:
//
//	plugin := nativeplugin.New(ir, logic, nativeplugin.Options{
//	    Host: nativeplugin.HostServices{
//	        Translate:     func(text string) string { return officialText(c, text) },
//	        OpenURL:       func(url string) error { return openExternal(url) },
//	        ReadClipboard: func() string { return c.ReadClipboard() },
//	        WriteClipboard: func(text string) { c.WriteClipboard(text) },
//	        HostCall:      func(method string, payload any) (any, error) { return client.Call(method, payload) },
//	    },
//	})
//
// Until wired, every call has a safe default: translation is the identity,
// clipboard is empty, host calls fail with a named error rather than panicking.
// That is what lets a plugin render in a test without an application.

// Bridge is the host view of one plugin instance: the slot names it declares and
// the host services it reaches. A shell can hand it to plugin management UI.
type Bridge struct {
	runtime *Runtime
}

// Bridge returns the host view of this instance.
func (r *Runtime) Bridge() Bridge { return Bridge{runtime: r} }

// Slots lists what ctx.slots reports to the plugin.
func (b Bridge) Slots() []string { return b.runtime.SlotNames() }

// Contribute installs the declared slots and returns their cleanup.
func (b Bridge) Contribute() func() { return b.runtime.RegisterSlots() }

// Translate maps static UI copy through the host tables.
func (b Bridge) Translate(text string) string { return b.runtime.Translate(text) }

// OpenURL opens a link in the system browser.
func (b Bridge) OpenURL(url string) error { return b.runtime.OpenURL(url) }

// ReadClipboard reads the host clipboard.
func (b Bridge) ReadClipboard() string { return b.runtime.ReadClipboard() }

// WriteClipboard writes the host clipboard.
func (b Bridge) WriteClipboard(text string) { b.runtime.WriteClipboard(text) }

// HostCall reaches an internal/dsh protocol method.
func (b Bridge) HostCall(method string, payload any) (any, error) {
	return b.runtime.HostCall(method, payload)
}

// Now is the host clock.
func (b Bridge) Now() time.Time { return b.runtime.Now() }

// Engine reports which logic host runs the plugin, for the plugin panel.
func (b Bridge) Engine() string { return b.runtime.EngineName() }

// Problems lists the failures the plugin panel should show.
func (b Bridge) Problems() []Problem { return b.runtime.Problems() }

// MissingIcons lists artwork names the resolver did not serve, for coverage.
func (b Bridge) MissingIcons() []string { return b.runtime.MissingIcons() }
