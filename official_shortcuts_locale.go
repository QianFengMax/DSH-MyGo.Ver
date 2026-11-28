package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// Copy is owned by the shortcut editor and mirrors ui-shortcuts/locales.ts.
func officialShortcutText(c *ui.Context, key string) string {
	copy := map[string][2]string{
		"title": {"快捷键", "Keyboard shortcuts"}, "view": {"编辑快捷键", "Edit shortcuts"}, "description": {"查看和编辑当前可用的快捷键和输入操作", "View and edit available shortcuts and input actions"},
		"close": {"关闭快捷键", "Close keyboard shortcuts"}, "search": {"搜索快捷键", "Search shortcuts"}, "empty": {"没有匹配的快捷键", "No matching shortcuts"}, "unbound": {"暂无快捷键", "No shortcut"},
		"application": {"应用操作", "Application"}, "input": {"消息输入", "Message input"}, "menu": {"菜单与弹层", "Menus and dialogs"}, "approval": {"审批区域", "Approval area"},
		"record": {"按下快捷键", "Press a shortcut"}, "record-help": {"松开组合键即保存。Tab 切换操作，Esc 退出录键。", "Release the keys to save. Tab moves between actions; Esc cancels."},
		"unsupported-key": {"暂不支持这个按键。", "This key is not supported."}, "reserved": {"此组合由系统或文本编辑操作保留。", "This combination is reserved for system or text editing actions."},
		"modifier-required": {"请同时按下 Command、Ctrl 或 Alt 修饰键。", "Include Command, Ctrl, or Alt in the combination."}, "too-many-keys": {"最多同时按下两个非修饰键。请松开后重试。", "Hold at most two non-modifier keys. Release the keys to try again."},
		"saved": {"已修改", "Modified"}, "clear": {"移除", "Remove"}, "retry-save": {"重试保存", "Retry save"}, "reset": {"恢复默认", "Restore default"}, "reset-all": {"恢复全部默认", "Restore all defaults"},
		"reset-title": {"恢复全部默认快捷键？", "Restore all default shortcuts?"}, "reset-description": {"将恢复当前平台的默认快捷键。你修改或移除的快捷键都会恢复，其他平台不受影响。", "Restore the default shortcuts for this platform. All modified or removed shortcuts will be restored. Other platforms are unaffected."},
		"cancel": {"取消", "Cancel"}, "done": {"关闭录键", "Close shortcut editor"}, "reset-saved": {"已恢复默认快捷键", "Default shortcuts restored"}, "reset-failed": {"恢复默认失败。原快捷键已保留，请重试。", "Could not restore defaults. Your shortcuts are unchanged. Please retry."},
		"review": {"已核对最新配置", "I have reviewed the latest configuration"}, "stale": {"快捷键配置或可用命令已更新。请核对最新键位后再保存。", "Shortcut configuration or available commands changed. Review the latest bindings before saving."},
		"write-failed": {"保存失败。原快捷键和当前草稿已保留，请重试。", "Could not save. Your previous shortcuts and current draft are preserved. Please retry."}, "not-ready": {"快捷键尚未准备好，请稍后重试。", "Shortcuts are not ready. Please try again."},
		"read":           {"无法读取 {location}。请检查访问权限后重新启动 Harness。", "Could not read {location}. Check access permissions, then restart Harness."},
		"invalid":        {"{location} 的快捷键配置内容损坏。请先备份并修复该配置，然后重新启动 Harness。", "Shortcut configuration in {location} is damaged. Back up and repair this configuration, then restart Harness."},
		"future":         {"{location} 的快捷键配置由更新版本创建。请升级 Harness 后重试。", "Shortcut configuration in {location} was created by a newer version. Upgrade Harness and try again."},
		"using-defaults": {"当前使用默认键位。", "Default bindings are active."}, "using-accepted": {"当前继续使用上次读取成功的键位。", "The last successfully read bindings remain active."},
	}
	value, ok := copy[key]
	if !ok {
		return key
	}
	if c != nil && officialLanguageID(c.Locale()) == "en" {
		return value[1]
	}
	return value[0]
}

func (a *desktop) shortcutFeedback(c *ui.Context, kind string, conflicts []string) string {
	s := a.shortcutState()
	if kind == "conflict" {
		return officialShortcutConflictMessage(conflicts, officialShortcutDefinitions(s.platform), officialLanguageID(c.Locale()) == "en")
	}
	text := officialShortcutText(c, kind)
	if kind == "read" || kind == "invalid" || kind == "future" {
		text = strings.ReplaceAll(text, "{location}", s.path)
		suffix := "using-accepted"
		if s.usingDefaults {
			suffix = "using-defaults"
		}
		text += " " + officialShortcutText(c, suffix)
	}
	return text
}
