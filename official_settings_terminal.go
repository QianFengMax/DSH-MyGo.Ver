package main

import (
	"github.com/egoist/mygo/ui"
)

// ui-settings-shell owns the 终端 page: the command timeout and the per-stream
// output cap over the `shell` namespace the composed executor registers
// (ui-settings-shell/src/client/index.ts:39-52, README.zh.md:12,28).
const (
	settingsShellLocale = "dsh-client-ui-settings-shell"
	// The base bundle composes exactly one shell executor per platform
	// (shell-card-controller.ts:10-12).
	settingsShellBashNS = "bash-sandbox"
	settingsShellPwshNS = "pwsh-sandbox"
)

// settingsTerminalEntry resolves the served shell executor: the page binds the
// PowerShell entry when the Host serves it, otherwise the POSIX one
// (index.ts:46-51).
func (a *desktop) settingsTerminalEntry() (settingsNamespaceView, bool) {
	if entry, ok := a.settingsNamespace(settingsShellPwshNS); ok {
		return entry, true
	}
	return a.settingsNamespace(settingsShellBashNS)
}

// settingsTerminalPage is the 终端 settings page: 命令超时（毫秒）and
// 单流输出上限（字节）, each with its hint, override badge and reset
// (ShellCard.tsx:27-52, locales.ts:32-45).
func (a *desktop) settingsTerminalPage(c *ui.Context) {
	settingsPageHeader(c, settingsShellLocale, "终端", "限制每条命令最多能跑多久、最多输出多少内容。", a.settings.dialogActive)
	if !a.settingsLoadState(c) {
		return
	}
	settingsPageForm(c, "shell", func() {
		entry, ok := a.settingsTerminalEntry()
		if !ok {
			settingsPageNote(c, settingsShellLocale, settingsPageUnavailableText)
			return
		}
		if !a.settings.writable {
			settingsPageNote(c, settingsShellLocale, settingsPageReadOnlyText)
		}
		a.settingsPageNumberRow(c, entry, settingsShellLocale, "timeoutMs",
			"命令超时（毫秒）", "单条命令允许运行多久，超时即终止。",
			"请填数字；留空表示使用默认值。", settingsPageNoBound(), settingsPageNoBound(), false, true)
		a.settingsPageNumberRow(c, entry, settingsShellLocale, "maxOutputBytes",
			"单流输出上限（字节）", "超出部分会转存到临时文件，而不是被丢弃。",
			"请填数字；留空表示使用默认值。", settingsPageNoBound(), settingsPageNoBound(), false, false)
		a.settingsPageFooter(c, settingsShellLocale, false, entry)
	})
}
