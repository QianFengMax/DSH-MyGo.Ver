package app

import (
	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

// hasWorkspacePickerContributions reports whether a plugin declared the
// workspace picker flow. The native shell still owns the OS directory chooser;
// when a plugin contributes, the chooser opens behind a plugin panel instead of
// straight from the menu.
func (a *desktop) hasWorkspacePickerContributions() bool {
	for _, contribution := range nativeplugin.Contributions("workspace") {
		if contribution.Name == "workspace.picker" || contribution.Name == "workspace.picker.directoryFlow" {
			return true
		}
	}
	return false
}

// openWorkspacePicker opens the plugin-aware directory chooser.
func (a *desktop) openWorkspacePicker() {
	a.workspacePickerPath = a.project.Path
	a.workspacePickerOpen = true
}

// workspacePickerDialog renders the plugin picker panel over the shell. The path
// field and browse/add controls are the native fallback; plugin contributions
// render after them with the current path as owner data.
func (a *desktop) workspacePickerDialog(c *ui.Context) {
	if !a.workspacePickerOpen {
		return
	}
	open := true
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .55))
		panel.Column().Width(520).Padding(18).Gap(12).Radius(16).
			Background(c.Theme().Surface).Border(.5, c.Theme().Border)
		panel.Children(func() {
			appText(c, officialText(c, "选择项目文件夹")).FontSize(16).FontWeight(600)
			ui.TextInputBase(c, &a.workspacePickerPath).Label(officialText(c, "项目路径")).
				Placeholder(officialText(c, "输入或选择项目文件夹")).Height(34).Padding(0, 10).
				Radius(8).FontSize(13)
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if ui.Button(c, officialText(c, "浏览…")).Clicked() {
					a.pickProjectOS()
				}
				ui.Spacer(c)
				if ui.Button(c, officialText(c, "取消")).Clicked() {
					a.workspacePickerOpen = false
				}
				if ui.Button(c, officialText(c, "添加")).Clicked() {
					path := a.workspacePickerPath
					a.workspacePickerOpen = false
					if path != "" {
						a.selectProject(path)
					}
				}
			})
			for _, contribution := range nativeplugin.Contributions("workspace") {
				if contribution.Name != "workspace.picker" && contribution.Name != "workspace.picker.directoryFlow" {
					continue
				}
				contribution.Render(c, map[string]any{"path": a.workspacePickerPath})
			}
		})
	})
	if !open {
		a.workspacePickerOpen = false
	}
}
