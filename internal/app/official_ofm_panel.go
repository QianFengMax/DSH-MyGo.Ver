package app

// The Our Free Model panel.
//
// The plugin ships its settings page as a React bundle (client.js) that the
// official Web client loads through window.__ModuleLoader__. The native shell
// draws its own settings pages in Go and mounts no Web client, so that bundle
// has nowhere to run. Carrying the whole @deepseek-ai/dsh-web-app for one page
// would drag in 135 packages and the browser transport this shell deliberately
// does not have.
//
// Instead the panel hosts the one page in a web view: internal/host/dsh/ofm-shell
// supplies React and a shim that implements only the five faces client.js
// touches (slots.inject, slots.register, locale.register, locale.bind, effect).
// The plugin's own UI then renders unmodified, so upstream updates keep working.

import (
	"embed"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dsh-mygo/internal/plugins/kernel/slots"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed all:ofm-shell
var ofmShellFS embed.FS

// ofmPanelState is the panel's lifetime: created on first open, kept while the
// user works elsewhere, destroyed when the shell shuts the panel down.
type ofmPanelState struct {
	view *mygo.WebView
	page *mygo.Page
}

// ofmPluginDir is the installed plugin inside the profile this shell boots.
func (a *desktop) ofmPluginDir() string {
	dir := filepath.Join(a.stateDir, "admin", "profiles", "native-desktop", "node_modules", "dsh-our-free-model")
	if info, err := os.Stat(filepath.Join(dir, "client.js")); err == nil && !info.IsDir() {
		return dir
	}
	return ""
}

// ofmShellHandler serves the shell page and the plugin's client from one origin.
// A web view cannot fetch file:// siblings, and the page addresses its vendor
// scripts relatively, so everything it needs comes from here.
func (a *desktop) ofmShellHandler() http.Handler {
	mux := http.NewServeMux()
	shell, err := fs.Sub(ofmShellFS, "ofm-shell")
	if err != nil {
		return mux
	}
	mux.Handle("/", http.FileServer(http.FS(shell)))
	// The plugin API lives on the bridge loopback listener; the page cannot
	// reach it across origins, so it is proxied here and shares one origin.
	mux.HandleFunc("/api/our-free-model/", a.ofmAPIProxy)
	mux.HandleFunc("/api/our-free-model", a.ofmAPIProxy)
	mux.HandleFunc("/client.js", func(w http.ResponseWriter, r *http.Request) {
		root := a.ofmPluginDir()
		if root == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		http.ServeFile(w, r, filepath.Join(root, "client.js"))
	})
	return mux
}

// openOFMPanel creates the web view if there is none, or reopens the existing
// one. The page stays loaded while the panel is hidden, so reopening is instant.
func (a *desktop) openOFMPanel() {
	if a.window == nil {
		return
	}
	if a.ofmPanel != nil && a.ofmPanel.view != nil && !a.ofmPanel.view.IsDestroyed() {
		a.panel = ofmPanelID
		a.scheduleOFMIdleDestroy()
		return
	}
	// A real HTTP origin is what module scripts and same-origin fetch need;
	// binding it to loopback keeps it off the user's ports.
	// The plugin's API lives on the administration runtime's own loopback
	// listener; remember where, so the shell server can proxy to it.
	if client := a.nativePluginAdminClient("webServer"); client != nil {
		a.ofmOriginMu.Lock()
		a.ofmOrigin = client.APIOrigin()
		a.ofmOriginMu.Unlock()
	}
	srv := httptest.NewServer(a.ofmShellHandler())
	view, err := a.window.NewWebView(mygo.WebViewOptions{URL: srv.URL + "/"})
	if err != nil {
		srv.Close()
		return
	}
	a.ofmPanel = &ofmPanelState{view: view, page: view.Page()}
	a.ofmServer = srv
	a.panel = ofmPanelID
	a.scheduleOFMIdleDestroy()
}

// closeOFMPanel hides the panel without discarding the page.
func (a *desktop) closeOFMPanel() {
	if a.panel == ofmPanelID {
		a.panel = ""
		a.scheduleOFMIdleDestroy()
	}
}

// destroyOFMPanel releases the web view and the server behind it.
func (a *desktop) destroyOFMPanel() {
	state := a.ofmPanel
	a.ofmPanel = nil
	if state != nil && state.view != nil && !state.view.IsDestroyed() {
		state.view.Destroy()
	}
	if a.ofmServer != nil {
		a.ofmServer.Close()
		a.ofmServer = nil
	}
	if a.panel == ofmPanelID {
		a.panel = ""
	}
}

// ofmPanelID names the shell panel this file owns.
const ofmPanelID = "ofm"

// ofmPanelView draws the panel's body in the main pane.
func (a *desktop) ofmPanelView(c *ui.Context) {
	state := a.ofmPanel
	if state == nil || state.view == nil || state.view.IsDestroyed() {
		a.ofmPanelMissing(c)
		return
	}
	ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
		a.ofmPanelHeader(c)
		ui.Column(c).Grow(1).MinHeight(0).Children(func() {
			ui.WebView(c, state.view).Fill()
		})
	})
}

func (a *desktop) ofmPanelHeader(c *ui.Context) {
	ui.Row(c).FillWidth().Padding(12, 14).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "Our Free Model").FontSize(15).FontWeight(600)
		ui.Row(c).Grow(1)
		if ui.Button(c, "刷新").Height(32).Clicked() && a.ofmPanel != nil && a.ofmPanel.page != nil {
			a.ofmPanel.page.Reload()
		}
		if ui.Button(c, "关闭").Height(32).Clicked() {
			a.closeOFMPanel()
		}
	})
}

func (a *desktop) ofmPanelMissing(c *ui.Context) {
	ui.Column(c).Fill().Padding(24).Gap(10).Children(func() {
		ui.Text(c, "Our Free Model 面板未载入").FontSize(15).FontWeight(500)
		ui.Text(c, "插件未安装，或 Web 视图不可用。").FontSize(12)
		if ui.Button(c, "重试").Height(32).Clicked() {
			a.openOFMPanel()
		}
	})
}

// registerOFMSection puts the Our Free Model row in the settings navigation.
//
// The row is registered by the shell rather than by a native plugin: a plugin's
// onClick reaches only host.call, which speaks to the admin host service and
// cannot change this window's panel state. The row exists only when the plugin
// is installed, so a machine without it sees no dangling entry.
func (a *desktop) registerOFMSection() {
	if a.ofmPluginDir() == "" || a.ofmSectionRegistered {
		return
	}
	a.ofmSectionRegistered = true
	slots.RegisterSettingsSection(slots.SettingsSection{
		ID:         ofmPanelID,
		Owner:      "dsh-mygo",
		Title:      "Our Free Model",
		Icon:       "apps-outline-regular",
		Order:      35,
		OpensPanel: ofmPanelID,
		Render: func(c *ui.Context, host slots.SettingsSectionHost) {
			a.ofmPanelView(c)
		},
	})
}

// ofmPanelIdle is how long a hidden panel keeps its page before the shell
// releases the web view. Long enough that switching panels and back is
// instant; short enough that a forgotten panel does not hold a renderer.
const ofmPanelIdle = 10 * time.Minute

// scheduleOFMIdleDestroy arms the idle release. Every open re-arms it, so the
// clock runs from the last time the panel was actually used.
func (a *desktop) scheduleOFMIdleDestroy() {
	a.ofmIdleGen++
	gen := a.ofmIdleGen
	time.AfterFunc(ofmPanelIdle, func() {
		a.onRuntimeUI(func() {
			if a.ofmIdleGen != gen || a.panel == ofmPanelID {
				return
			}
			a.destroyOFMPanel()
		})
	})
}

// ofmAPIProxy forwards one plugin API request to the bridge listener and copies
// its answer back. The prefix and the exact path both land here: the plugin
// registers a prefix route (/api/our-free-model) and one exact route
// (/api/our-free-model/events) behind it.
func (a *desktop) ofmAPIProxy(w http.ResponseWriter, r *http.Request) {
	origin := a.ofmAPIOrigin()
	if origin == "" {
		http.Error(w, "plugin backend is not listening", http.StatusServiceUnavailable)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), r.Method, origin+r.URL.RequestURI(), r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	// The plugin's fence requires Origin/Referer to name the same authority as
	// Host (src/trust.js structuralReason), and refuses a cross-site fetch. The
	// page and this proxy share one origin, but the upstream listener has its
	// own: forwarding the browser's headers would name this server while Host
	// names the upstream, and every request would read as cross-origin. The
	// markers are therefore dropped as the headers are copied, not before —
	// deleting them first would only be undone by the copy loop below.
	upstream := strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://")
	req.Host = upstream
	for name, values := range r.Header {
		if isProxyOwnedHeader(name) {
			continue
		}
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for name, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	// SSE must reach the page as it is written, so each read is flushed.
	flusher, _ := w.(http.Flusher)
	buffer := make([]byte, 32*1024)
	for {
		n, readErr := resp.Body.Read(buffer)
		if n > 0 {
			if _, writeErr := w.Write(buffer[:n]); writeErr != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			return
		}
	}
}

// ofmAPIOrigin is where the bridge listens for the plugin's routes.
func (a *desktop) ofmAPIOrigin() string {
	a.ofmOriginMu.Lock()
	defer a.ofmOriginMu.Unlock()
	return a.ofmOrigin
}

// isProxyOwnedHeader reports the request headers this proxy rewrites: the
// browser named itself, and the upstream must see a plain same-origin call.
// Connection handling headers are dropped too, since the transport owns them.
func isProxyOwnedHeader(name string) bool {
	switch strings.ToLower(name) {
	case "origin", "referer", "sec-fetch-site", "sec-fetch-mode", "sec-fetch-dest",
		"host", "connection", "keep-alive", "transfer-encoding", "upgrade", "content-length":
		return true
	}
	return false
}
