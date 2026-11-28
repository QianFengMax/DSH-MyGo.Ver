package sidebarfiles

import "strings"

// Key is one `sidebarFiles` dictionary key (locales.ts:22-76).
type Key string

// The namespace's keys, in the Simplified Chinese dictionary's order
// (locales.ts:23-75).
const (
	KeyShortcutNoSession  Key = "shortcut.noSession"
	KeyTypeLabel          Key = "type.label"
	KeyGuideTitle         Key = "guide.title"
	KeyGuideDescription   Key = "guide.description"
	KeyLoading            Key = "loading"
	KeyEmpty              Key = "empty"
	KeyEmptyHidden        Key = "emptyHidden"
	KeyTruncated          Key = "truncated"
	KeyNoWorkspace        Key = "noWorkspace"
	KeyReload             Key = "reload"
	KeyAutoRefresh        Key = "autoRefresh"
	KeyAutoRefreshEnable  Key = "autoRefresh.enable"
	KeyAutoRefreshDisable Key = "autoRefresh.disable"
	KeyEntryOther         Key = "entry.other"
	KeyEntryNoViewer      Key = "entry.noViewer"
	KeyNavigatorShow      Key = "navigator.show"
	KeyNavigatorHide      Key = "navigator.hide"
	KeyNavigatorResize    Key = "navigator.resize"
	KeyErrorNotFound      Key = "error.notFound"
	KeyErrorOutside       Key = "error.outsideWorkspace"
	KeyErrorNotDirectory  Key = "error.notDirectory"
	KeyErrorUnavailable   Key = "error.unavailable"
	KeySearchPlaceholder  Key = "search.placeholder"
	KeySearchSettings     Key = "search.settings"
	KeySearchClear        Key = "search.clear"
	KeySearchShowHidden   Key = "search.showHidden"
	KeySearchResults      Key = "search.results"
	KeySearchEmpty        Key = "search.empty"
	KeySearchHintHidden   Key = "search.emptyHint.hidden"
	KeySearchHintExcluded Key = "search.emptyHint.excluded"
	KeySearchHintBoth     Key = "search.emptyHint.both"
	KeySearchHintIgnored  Key = "search.emptyHint.ignored"

	KeySearchHintHiddenIgnored   Key = "search.emptyHint.hiddenIgnored"
	KeySearchHintExcludedIgnored Key = "search.emptyHint.excludedIgnored"
	KeySearchHintAll             Key = "search.emptyHint.all"
	KeySearchHintLabel           Key = "search.emptyHint.label"
	KeySearchTruncated           Key = "search.truncated"
	KeySearchIncomplete          Key = "search.incomplete"
	KeySearchFailed              Key = "search.failed"
	KeySearchRetry               Key = "search.retry"
	KeySettingsTitle             Key = "settings.title"
	KeySettingsDescription       Key = "settings.description"
	KeySettingsRespectGitignore  Key = "settings.respectGitignore"
	KeySettingsAdd               Key = "settings.add"
	KeySettingsClose             Key = "settings.close"
	KeySettingsRestore           Key = "settings.restore"
	KeySettingsRemove            Key = "settings.remove"
	KeySettingsToggle            Key = "settings.toggle"
	KeySettingsInvalidEmpty      Key = "settings.invalid.empty"
	KeySettingsInvalidNul        Key = "settings.invalid.nul"
	KeySettingsInvalidAbsolute   Key = "settings.invalid.absolute"
	KeySettingsInvalidParent     Key = "settings.invalid.parent"
	KeySettingsInvalidGlob       Key = "settings.invalid.glob"
)

// zhCopy is the Simplified Chinese dictionary, the namespace's key-set source
// of truth (locales.ts:22-76). Keys and order match the official object.
var zhCopy = map[Key]string{
	KeyShortcutNoSession:  "请先选择会话",
	KeyTypeLabel:          "文件",
	KeyGuideTitle:         "工作区文件",
	KeyGuideDescription:   "浏览会话工作区的文件",
	KeyLoading:            "正在读取…",
	KeyEmpty:              "空目录",
	KeyEmptyHidden:        "隐藏项未显示",
	KeyTruncated:          "条目太多，只显示了一部分。",
	KeyNoWorkspace:        "这个会话没有工作区目录。",
	KeyReload:             "重新读取",
	KeyAutoRefresh:        "自动刷新",
	KeyAutoRefreshEnable:  "开启自动刷新",
	KeyAutoRefreshDisable: "关闭自动刷新",
	KeyEntryOther:         "这不是文件或目录，没法打开。",
	KeyEntryNoViewer:      "没有可以打开此文件的查看器。",
	KeyNavigatorShow:      "显示文件树",
	KeyNavigatorHide:      "隐藏文件树",
	KeyNavigatorResize:    "调整文件树宽度",
	KeyErrorNotFound:      "这个目录不在了。可能已被移动或删除。",
	KeyErrorOutside:       "这个目录在工作区之外，侧栏不会读取它。",
	KeyErrorNotDirectory:  "这不是一个目录。",
	KeyErrorUnavailable:   "读取失败：{message}",
	KeySearchPlaceholder:  "搜索文件",
	KeySearchSettings:     "搜索设置",
	KeySearchClear:        "清空搜索",
	KeySearchShowHidden:   "显示隐藏项",
	KeySearchResults:      "{count} 个结果",
	KeySearchEmpty:        "没有匹配项",
	KeySearchHintHidden:   "隐藏项不会显示。",
	KeySearchHintExcluded: "排除的文件和目录不会显示。",
	KeySearchHintBoth:     "隐藏项以及排除的文件和目录不会显示。",
	KeySearchHintIgnored:  "被忽略文件（如 .gitignore）忽略的文件和目录不会显示。",

	KeySearchHintHiddenIgnored:   "隐藏项，以及被忽略文件（如 .gitignore）忽略的文件和目录不会显示。",
	KeySearchHintExcludedIgnored: "排除的文件和目录，以及被忽略文件（如 .gitignore）忽略的文件和目录不会显示。",
	KeySearchHintAll:             "隐藏项、排除的文件和目录，以及被忽略文件（如 .gitignore）忽略的文件和目录不会显示。",
	KeySearchHintLabel:           "为什么没有匹配项",
	KeySearchTruncated:           "只显示前 {count} 个结果，请缩小搜索范围。",
	KeySearchIncomplete:          "文件数超过搜索上限，或部分目录未能读取，因此结果可能不完整。",
	KeySearchFailed:              "搜索失败：{message}",
	KeySearchRetry:               "重试",
	KeySettingsTitle:             "排除的文件和目录",
	KeySettingsDescription:       "只影响搜索结果，不影响文件树。",
	KeySettingsRespectGitignore:  "尊重忽略文件（.gitignore 等）",
	KeySettingsAdd:               "添加文件或目录",
	KeySettingsClose:             "关闭",
	KeySettingsRestore:           "还原默认列表",
	KeySettingsRemove:            "删除 {path}",
	KeySettingsToggle:            "排除 {path}",
	KeySettingsInvalidEmpty:      "请输入名称或相对路径。",
	KeySettingsInvalidNul:        "路径不能包含 NUL 字符。",
	KeySettingsInvalidAbsolute:   "请使用相对于工作区的路径。",
	KeySettingsInvalidParent:     "路径不能包含 . 或 .. 段。",
	KeySettingsInvalidGlob:       "路径不能包含通配符 * ? [ ] { } !。",
}

// KV is one placeholder value for a dictionary line: the `{message}` and
// `{count}` parameters the official `t` calls pass (locales.ts:44,49,59,61,69,70).
type KV struct {
	Name  string
	Value string
}

// Text resolves one dictionary key, substituting the given placeholders. A nil
// Text reads the Simplified Chinese dictionary, which is the key-set source of
// truth. It is the native analogue of the `t` seat
// (FileTree.tsx:200, FileNavigator.tsx:370).
type Text func(key Key, vars ...KV) string

// Zh returns the Simplified Chinese copy for one key, or the key itself when
// the dictionary has no line for it (locales.ts:22-76).
func Zh(key Key, vars ...KV) string {
	line, ok := zhCopy[key]
	if !ok {
		return string(key)
	}
	return Fmt(line, vars...)
}

// ZhDictionary returns a copy of the Simplified Chinese dictionary, for a
// shell that keeps one table per namespace (index.ts:163).
func ZhDictionary() map[Key]string {
	out := make(map[Key]string, len(zhCopy))
	for key, line := range zhCopy {
		out[key] = line
	}
	return out
}

// Fmt substitutes `{name}` placeholders in text. A placeholder with no value
// stays as written, so a missing argument shows instead of vanishing
// (locales.ts:44 `error.unavailable`, 49 `search.results`).
func Fmt(text string, vars ...KV) string {
	if len(vars) == 0 || !strings.ContainsRune(text, '{') {
		return text
	}
	for _, kv := range vars {
		text = strings.ReplaceAll(text, "{"+kv.Name+"}", kv.Value)
	}
	return text
}

// textOr returns t, or the Chinese dictionary when the caller passed none.
func textOr(t Text) Text {
	if t == nil {
		return Zh
	}
	return t
}
