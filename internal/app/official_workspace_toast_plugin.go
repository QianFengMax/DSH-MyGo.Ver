package app

import (
	"dsh-mygo/internal/plugins/nativeplugin"
	"fmt"
	"github.com/egoist/mygo/ui"
)

// Each notice owns its dismissal; a delayed callback cannot dismiss a newer one.
func (a *desktop) showNativeWorkspaceToast(notice map[string]any) {
	if _, ok := notice["kind"].(string); !ok {
		return
	}
	a.nativePlugins.ToastSequence++
	snapshot := make(map[string]any, len(notice)+1)
	for key, value := range notice {
		snapshot[key] = value
	}
	snapshot["seq"] = a.nativePlugins.ToastSequence
	a.nativePlugins.Toast = snapshot
	if a.window != nil {
		a.window.Invalidate()
	}
}
func (a *desktop) nativeWorkspaceToastProps() map[string]any {
	notice := a.nativePlugins.Toast
	if notice == nil {
		return nil
	}
	sequence := notice["seq"]
	props := make(map[string]any, len(notice)+1)
	for key, value := range notice {
		props[key] = value
	}
	props["dismissToast"] = func() {
		if a.nativePlugins.Toast != nil && a.nativePlugins.Toast["seq"] == sequence {
			a.nativePlugins.Toast = nil
			if a.window != nil {
				a.window.Invalidate()
			}
		}
	}
	return props
}
func (a *desktop) nativeWorkspaceToast(c *ui.Context) {
	props := a.nativeWorkspaceToastProps()
	if props == nil {
		return
	}
	kind, _ := props["kind"].(string)
	for _, contribution := range nativeplugin.Contributions("workspace") {
		if contribution.Name == "workspace.toast" && contribution.HasKey && contribution.Key == kind {
			contribution.RenderAt(c, props, fmt.Sprint("workspace-toast:", props["seq"]))
			return
		}
	}
}
