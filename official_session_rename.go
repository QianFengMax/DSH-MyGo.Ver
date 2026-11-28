package main

import "github.com/egoist/mygo/ui"

// sessionRenameDialog edits one session's display title (SessionMenu 重命名).
// The official menu renames through the session controller; this desktop keeps
// the label in its own state until the controller exposes a rename call.
func (a *desktop) sessionRenameDialog(c *ui.Context) {
	if a.renameSessionID == "" {
		return
	}
	viewportWidth, _ := c.Size()
	open := true
	pageDialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .5))
		panel.Column().Width(min(float32(400), viewportWidth-48)).Padding(24).Gap(16).Radius(16).
			Background(a.adaptiveSurface(c, "#252527")).Border(.5, c.Theme().Border).Label(officialText(c, "重命名会话")).Children(func() {
			appText(c, officialText(c, "重命名会话")).FontSize(16).FontWeight(500)
			input := ui.TextInput(c, &a.renameDraft).Label(officialText(c, "会话名称")).Placeholder(officialText(c, "输入会话名称")).FillWidth().Height(36)
			input.AutoFocus()
			ui.Row(c).FillWidth().Justify(ui.End).Gap(12).Children(func() {
				if accountButton(c, "取消", false).Clicked() {
					a.renameSessionID = ""
				}
				save := accountButton(c, "保存", true).Disabled(stringsTrimSpace(a.renameDraft) == "")
				if save.Clicked() {
					a.existsOrInitSessionState()
					a.sessionNames[a.renameSessionID] = stringsTrimSpace(a.renameDraft)
					a.renameSessionID = ""
				}
			})
		})
	})
	if !open {
		a.renameSessionID = ""
	}
}

// stringsTrimSpace trims surrounding whitespace without pulling the package in
// every call site.
func stringsTrimSpace(value string) string {
	start, end := 0, len(value)
	for start < end && (value[start] == ' ' || value[start] == '\t' || value[start] == '\n' || value[start] == '\r') {
		start++
	}
	for end > start && (value[end-1] == ' ' || value[end-1] == '\t' || value[end-1] == '\n' || value[end-1] == '\r') {
		end--
	}
	return value[start:end]
}
