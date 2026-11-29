package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The desktop's own renderer choice. Native UI draws with OpenGL on Linux; a
// GPU that only offers OpenGL ES (most ARM SoCs) is answered by Mesa's
// software renderer instead of failing, so the flavor is probed once rather
// than assumed. The probe's answer is remembered so the row can say what draws
// and so a user who knows their machine can skip the probe.
const (
	renderModeAuto = "auto"
	renderModeGPU  = "gpu"
	renderModeCPU  = "cpu"
)

// renderProbeView is what the first window found, persisted beside the mode.
type renderProbeView struct {
	Hardware bool   `json:"hardware,omitempty"`
	Renderer string `json:"renderer,omitempty"`
	Failure  string `json:"failure,omitempty"`
	ES       bool   `json:"es,omitempty"`
}

// renderModeChoice is the sidecar file that remembers the mode across starts.
// It lives beside client-preferences.json instead of inside it because the
// renderer is chosen before the window exists: Run reads it and hands it to
// MyGo, and only then can a preferences file be rewritten safely.
const renderModeFile = "render-mode.json"

// loadRenderMode reads the stored choice before the first window exists.
// loadClientPreferences is idempotent, so reading preferences here and again
// for the settings pages costs nothing.
func (a *desktop) loadRenderMode() {
	a.loadClientPreferences()
	if a.settings.renderMode == "" {
		a.settings.renderMode = renderModeAuto
	}
}

// applyRenderMode tells MyGo how native UI draws, before Run creates a window.
func (a *desktop) applyRenderMode() {
	mode := a.settings.renderMode
	switch mode {
	case renderModeGPU, renderModeCPU:
	default:
		mode = renderModeAuto
	}
	mygo.App.SetNativeUIMode(mygo.NativeUIMode(mode))
	mygo.App.OnRenderProbed(func(p mygo.RenderProbe) {
		a.settings.renderProbe = renderProbeView{
			Hardware: p.Hardware, Renderer: p.Renderer, Failure: p.Failure, ES: p.ES,
		}
		// Remembering the answer costs one file write per process at most.
		a.saveClientPreferences()
		if a.window != nil {
			a.window.Invalidate()
		}
	})
}

// setRenderMode records a choice and applies it after a restart. A renderer
// cannot change inside a process: the GtkGLArea of every window already exists,
// so the row says so rather than pretending the window redrew.
func (a *desktop) setRenderMode(mode string) {
	switch mode {
	case renderModeGPU, renderModeCPU, renderModeAuto:
	default:
		return
	}
	if a.settings.renderMode == mode {
		return
	}
	a.settings.renderMode = mode
	a.saveClientPreferences()
}

// settingsRenderRow is the General row that switches the renderer.
func (a *desktop) settingsRenderRow(c *ui.Context) {
	mode := a.settings.renderMode
	if mode == "" {
		mode = renderModeAuto
	}
	selected := officialText(c, "自动")
	switch mode {
	case renderModeGPU:
		selected = officialText(c, "硬渲染（GPU）")
	case renderModeCPU:
		selected = officialText(c, "软渲染（CPU）")
	}
	settingsDesktopRow(c, "general-render-mode", officialText(c, "图形渲染"),
		a.renderRowDescription(c), func() {
			labels := []string{
				officialText(c, "自动"),
				officialText(c, "硬渲染（GPU）"),
				officialText(c, "软渲染（CPU）"),
			}
			selector := ui.Select(c, &selected, labels).Label(officialText(c, "图形渲染")).
				MinWidth(132).Height(36).Shrink(0).Padding(0, 14).Radius(12).
				BorderWidth(0).Background(surfaceSelector(c.Theme().Dark))
			if selector.Changed() {
				switch selected {
				case labels[0]:
					a.setRenderMode(renderModeAuto)
				case labels[1]:
					a.setRenderMode(renderModeGPU)
				case labels[2]:
					a.setRenderMode(renderModeCPU)
				}
			}
		})
}

// renderRowDescription says what draws now, so the row is not a blind switch:
// the probe's renderer names the GPU, and a forced mode says it needs a restart.
func (a *desktop) renderRowDescription(c *ui.Context) string {
	probe := a.settings.renderProbe
	var now string
	switch {
	case probe.Renderer != "" && probe.Hardware:
		if probe.ES {
			now = officialText(c, "当前用 GPU 绘制（OpenGL ES）：") + probe.Renderer
		} else {
			now = officialText(c, "当前用 GPU 绘制：") + probe.Renderer
		}
	case probe.Renderer != "":
		now = officialText(c, "当前用 CPU 绘制（软件渲染）：") + probe.Renderer
	case probe.Failure != "":
		now = officialText(c, "当前用 CPU 绘制：") + probe.Failure
	default:
		now = officialText(c, "当前渲染方式尚未探测。")
	}
	return officialText(c, "自动会在首次启动时静默探测，识别不到 GPU 才回退到 CPU。切换后需重启应用生效。") + " " + now
}
