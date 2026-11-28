package main

// officialShortcutDefinitions mirrors the consumers mounted by the desktop
// bundle. Fixed input operations reserve their physical combinations globally,
// as ShortcutRegistry.definitions does, even when their local control is idle.
func officialShortcutDefinitions(platform string) []officialShortcutDefinition {
	binding := func(code string, mods ...string) *officialShortcutBinding {
		b, _ := normalizeOfficialShortcut(&officialShortcutBinding{Code: code, Modifiers: mods}, platform)
		return b
	}
	command := func(id, zh, en, code string, mods ...string) officialShortcutDefinition {
		var value *officialShortcutBinding
		if code != "" {
			value = binding(code, mods...)
		}
		return officialShortcutDefinition{ID: id, Label: zh, English: en, Group: "application", Default: value}
	}
	rows := []officialShortcutDefinition{
		command("shortcuts.open", "打开快捷键", "Open shortcuts", "Slash", "primary"),
		command("session.new", "新建会话", "New session", "KeyN", "primary"),
		command("sidebar.left.toggle", "展开或收起侧边栏", "Toggle sidebar", "KeyB", "primary"),
		command("session.search", "搜索会话", "Search sessions", "KeyK", "primary"),
		command("workspace.add", "添加工作区", "Add workspace", "KeyO", "primary"),
		command("session.rename", "重命名会话", "Rename session", "KeyG", "primary", "alt"),
		command("session.fork", "分支会话", "Fork session", "KeyF", "primary", "alt"),
		command("session.archive", "归档会话", "Archive session", "KeyA", "primary", "shift"),
		command("settings.open", "打开设置", "Open settings", "Comma", "primary"),
		command("workspace.openLocal", "在文件管理器中打开工作目录", "Open working directory", "KeyO", "primary", "alt"),
		command("sidebar.right.toggle", "展开或收起右侧栏", "Toggle right sidebar", "KeyB", "primary", "alt"),
		command("workspace.files", "文件", "Files", "KeyP", "primary"),
		command("browser.new", "浏览器", "Browser", "KeyT", "primary"),
		command("terminal.new", "终端", "Terminal", "Backquote", "control"),
		command("pane.split", "拆分面板", "Split pane", "Backslash", "primary"),
		command("pane.fullscreen.toggle", "全屏显示面板", "Toggle pane fullscreen", "Enter", "primary", "alt"),
		command("page.refresh", "刷新当前页面", "Refresh current page", "KeyR", "primary"),
		command("page.close", "关闭当前页面或窗口", "Close current page or window", "KeyW", "primary"),
		command("session.toggleRead", "标记为已读或未读", "Mark read or unread", "KeyU", "primary", "shift"),
	}
	if platform == "linux" {
		for i := range rows {
			if rows[i].ID == "session.toggleRead" {
				rows[i].Default = nil
			}
		}
	}
	aliases := map[string][]string{"shortcuts.open": {"shortcuts", "keyboard shortcuts"}, "session.new": {"new session", "new chat"}, "session.search": {"search sessions"}, "workspace.add": {"add workspace", "open folder"}, "session.rename": {"rename session"}, "session.fork": {"fork session"}, "session.archive": {"archive session"}, "session.toggleRead": {"mark as read", "mark as unread", "toggle unread"}, "settings.open": {"settings", "preferences"}, "workspace.openLocal": {"open workspace locally", "open in app"}, "sidebar.left.toggle": {"sidebar", "toggle left sidebar"}, "sidebar.right.toggle": {"right sidebar", "toggle right panel"}, "workspace.files": {"workspace files", "files"}, "browser.new": {"browser", "new browser tab"}, "terminal.new": {"new terminal", "shell"}, "pane.split": {"split", "panel"}, "pane.fullscreen.toggle": {"fullscreen", "panel"}, "page.close": {"close", "page"}, "page.refresh": {"refresh", "page"}}
	for i := range rows {
		rows[i].Aliases = aliases[rows[i].ID]
	}
	fixed := func(id, zh, en, group, label string, bindings ...*officialShortcutBinding) officialShortcutDefinition {
		values := []officialShortcutBinding{}
		for _, b := range bindings {
			values = append(values, *b)
		}
		return officialShortcutDefinition{ID: id, Label: zh, English: en, Group: group, Fixed: values, FixedLabel: label}
	}
	rows = append(rows,
		fixed("fontSize.increase", "放大文字", "Increase text size", "application", "", binding("Equal", "primary"), binding("Equal", "primary", "shift")),
		fixed("fontSize.decrease", "缩小文字", "Decrease text size", "application", "", binding("Minus", "primary")),
		fixed("fixed.send", "发送", "Send", "input", "", binding("Enter")),
		fixed("fixed.newline", "换行", "New line", "input", "", binding("Enter", "shift")),
		fixed("fixed.complementary", "补充消息", "Add a message", "input", "", binding("Enter", "primary")),
		fixed("fixed.slash", "打开斜杠菜单", "Open slash menu", "input", "/", binding("Slash")),
		fixed("fixed.mention", "打开引用菜单", "Open mention menu", "input", "@", binding("Digit2", "shift")),
		fixed("response.stop", "停止回复", "Stop response", "input", "Esc Esc", binding("Escape")),
		fixed("fixed.move", "选择菜单项", "Move through items", "menu", "↑ ↓", binding("ArrowUp"), binding("ArrowDown")),
		fixed("fixed.select", "确认菜单项", "Select item", "menu", "", binding("Enter")),
		fixed("fixed.dismiss", "关闭菜单或对话框", "Dismiss menu or dialog", "menu", "", binding("Escape")),
		fixed("approval.allow", "允许", "Allow", "approval", "", binding("Enter")),
		fixed("approval.reject", "拒绝", "Reject", "approval", "", binding("Escape")),
	)
	order := []string{"shortcuts.open", "session.new", "sidebar.left.toggle", "session.search", "workspace.add", "session.rename", "session.fork", "session.archive", "settings.open", "fontSize.increase", "fontSize.decrease", "workspace.openLocal", "sidebar.right.toggle", "workspace.files", "browser.new", "terminal.new", "pane.split", "pane.fullscreen.toggle", "page.refresh", "page.close"}
	// Reference.tsx keeps product order for the core, then sorts IDs in a group.
	position := func(id string) int {
		for i, value := range order {
			if id == value {
				return i
			}
		}
		return len(order)
	}
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0; j-- {
			left, right := rows[j-1], rows[j]
			group := map[string]int{"application": 0, "input": 1, "menu": 2, "approval": 3}
			before := group[right.Group] < group[left.Group] || right.Group == left.Group && (position(right.ID) < position(left.ID) || position(right.ID) == position(left.ID) && right.ID < left.ID)
			if !before {
				break
			}
			rows[j-1], rows[j] = rows[j], rows[j-1]
		}
	}
	// Stop is the last fixed input action in the official reference.
	for i, row := range rows {
		if row.ID == "response.stop" {
			for j := i; j+1 < len(rows) && rows[j+1].Group == "input"; j++ {
				rows[j], rows[j+1] = rows[j+1], rows[j]
			}
			break
		}
	}
	return rows
}
