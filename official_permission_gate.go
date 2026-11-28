package main

import "github.com/egoist/mygo/ui"

type permissionGateState struct {
	preset                 string
	defaults, acknowledged bool
	commit                 func()
	valid                  func() bool
}

type permissionConfirmationCopy struct{ title, description, acknowledge, cancel, confirm string }

// The two official locale namespaces deliberately have different Full access
// descriptions. Keep their exact dictionaries separate from the global map.
func permissionConfirmation(preset string, defaults, english bool) permissionConfirmationCopy {
	if english {
		if preset == "auto" {
			return permissionConfirmationCopy{"Enable Auto review (experimental)?", "Auto review runs without a sandbox. Before every native tool call and PTC inner call, the same model as the current agent reviews whether to allow it; you approve or reject each call it denies. This feature is experimental, can falsely allow or deny actions, and uses additional tokens.", "I understand these risks and want to continue", "Cancel", "Enable Auto review"}
		}
		description := "Full access reduces confirmation steps and lets the agent perform more actions directly, including sensitive operations, file changes, or external commands. Only use it when you trust the current task."
		if defaults {
			description = "Full access lets new sessions reduce confirmation steps and perform more actions directly, including sensitive operations, file changes, or external commands. Only use it when you trust subsequent tasks."
		}
		return permissionConfirmationCopy{"Enable Full access?", description, "I understand the risks and want to continue", "Cancel", "Enable Full access"}
	}
	if preset == "auto" {
		return permissionConfirmationCopy{"确认启用自动审查（实验）？", "自动审查不使用沙箱。每次原生工具调用和 PTC 内层调用前，都会由与当前 agent 相同的模型进行审查；审查拒绝的调用由你批准或拒绝。此功能仍属实验性，可能误放行或误拒绝，并会消耗额外 token。", "我已了解这些风险，并愿意继续", "取消", "启用自动审查"}
	}
	description := "启用完全权限后，智能体将减少确认步骤，并且可以直接执行更多操作，包括敏感操作、文件修改或外部命令。仅建议在你信任当前任务时使用。"
	if defaults {
		description = "启用完全权限后，新会话将减少确认步骤，并且可以直接执行更多操作，包括敏感操作、文件修改或外部命令。仅建议在你信任后续任务时使用。"
	}
	return permissionConfirmationCopy{"确认启用完全权限？", description, "我已了解风险，并愿意继续", "取消", "启用完全权限"}
}

func (a *desktop) confirmPermissionChange(preset string, defaults bool, commit func()) {
	if preset != "danger-full-access" && (defaults || preset != "auto") {
		commit()
		return
	}
	client, sessionID, projectPath := a.client, a.sessionID, a.project.Path
	a.permissionGate = permissionGateState{preset: preset, defaults: defaults, commit: commit, valid: func() bool {
		return a.client == client && a.project.Path == projectPath && (defaults || a.sessionID == sessionID)
	}}
}

func (a *desktop) permissionDialogs(c *ui.Context) {
	gate := &a.permissionGate
	if gate.preset == "" {
		return
	}
	if gate.valid != nil && !gate.valid() {
		a.permissionGate = permissionGateState{}
		return
	}
	copy := permissionConfirmation(gate.preset, gate.defaults, officialLanguageID(c.Locale()) == "en")
	open := true
	pageDialogBase(c.Key("official-permission-confirmation"), &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .4))
		panel.Column().Width(520).MaxWidthPercent(92).Padding(24).Gap(18).Radius(12).
			Background(c.Theme().Surface).Border(1, c.Theme().Border).Label(copy.title).Children(func() {
			appText(c, copy.title).FontSize(18).FontWeight(600).FillWidth()
			appText(c, copy.description).FontSize(14).LineHeight(1.6).FillWidth()
			ui.Checkbox(c, &gate.acknowledged, copy.acknowledge).FillWidth()
			ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
				if ui.Button(c, copy.cancel).Height(34).Clicked() {
					a.permissionGate = permissionGateState{}
					return
				}
				if ui.Button(c, copy.confirm).Height(34).Disabled(!gate.acknowledged).Clicked() {
					commit, valid := gate.commit, gate.valid
					a.permissionGate = permissionGateState{}
					if commit != nil && (valid == nil || valid()) {
						commit()
					}
				}
			})
		})
	})
	if !open {
		a.permissionGate = permissionGateState{}
	}
}
