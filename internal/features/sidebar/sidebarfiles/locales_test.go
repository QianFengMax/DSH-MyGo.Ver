package sidebarfiles

import "testing"

// officialKeys is the namespace's key set, copied from locales.ts:22-76 in the
// dictionary's order. It pins every Key constant's string, which a dictionary
// keyed by the same constant could not catch on its own.
var officialKeys = []Key{
	"shortcut.noSession", "type.label", "guide.title", "guide.description",
	"loading", "empty", "emptyHidden", "truncated", "noWorkspace", "reload",
	"autoRefresh", "autoRefresh.enable", "autoRefresh.disable",
	"entry.other", "entry.noViewer",
	"navigator.show", "navigator.hide", "navigator.resize",
	"error.notFound", "error.outsideWorkspace", "error.notDirectory", "error.unavailable",
	"search.placeholder", "search.settings", "search.clear", "search.showHidden",
	"search.results", "search.empty",
	"search.emptyHint.hidden", "search.emptyHint.excluded", "search.emptyHint.both",
	"search.emptyHint.ignored", "search.emptyHint.hiddenIgnored",
	"search.emptyHint.excludedIgnored", "search.emptyHint.all", "search.emptyHint.label",
	"search.truncated", "search.incomplete", "search.failed", "search.retry",
	"settings.title", "settings.description", "settings.respectGitignore",
	"settings.add", "settings.close", "settings.restore", "settings.remove", "settings.toggle",
	"settings.invalid.empty", "settings.invalid.nul", "settings.invalid.absolute",
	"settings.invalid.parent", "settings.invalid.glob",
}

func TestZhCoversTheOfficialKeySet(t *testing.T) {
	dictionary := ZhDictionary()
	if len(dictionary) != len(officialKeys) {
		t.Fatalf("dictionary has %d lines, want %d", len(dictionary), len(officialKeys))
	}
	for _, key := range officialKeys {
		line, known := dictionary[key]
		if !known {
			t.Errorf("the dictionary has no line for %q", key)
			continue
		}
		if line == "" {
			t.Errorf("the line for %q is empty", key)
		}
		if got := Zh(key); got != line {
			t.Errorf("Zh(%q) = %q, want the dictionary's %q", key, got, line)
		}
	}
	// An unknown key shows itself instead of vanishing.
	if got := Zh("unknown.key"); got != "unknown.key" {
		t.Fatalf("Zh(unknown.key) = %q, want the key back", got)
	}
}

func TestZhKeepsTheOfficialChineseCopy(t *testing.T) {
	cases := map[Key]string{
		KeyTypeLabel:         "文件",
		KeyGuideTitle:        "工作区文件",
		KeyLoading:           "正在读取…",
		KeyEmpty:             "空目录",
		KeyEmptyHidden:       "隐藏项未显示",
		KeyNoWorkspace:       "这个会话没有工作区目录。",
		KeyReload:            "重新读取",
		KeyEntryNoViewer:     "没有可以打开此文件的查看器。",
		KeyNavigatorShow:     "显示文件树",
		KeyNavigatorHide:     "隐藏文件树",
		KeyErrorNotFound:     "这个目录不在了。可能已被移动或删除。",
		KeySearchPlaceholder: "搜索文件",
		KeySearchEmpty:       "没有匹配项",
		KeySettingsTitle:     "排除的文件和目录",
	}
	for key, want := range cases {
		if got := Zh(key); got != want {
			t.Errorf("Zh(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestFmtSubstitutesPlaceholders(t *testing.T) {
	if got := Zh(KeyErrorUnavailable, KV{Name: "message", Value: "boom"}); got != "读取失败：boom" {
		t.Fatalf("error.unavailable = %q", got)
	}
	if got := Zh(KeySearchResults, KV{Name: "count", Value: "3"}); got != "3 个结果" {
		t.Fatalf("search.results = %q", got)
	}
	if got := Zh(KeySettingsRemove, KV{Name: "path", Value: "node_modules"}); got != "删除 node_modules" {
		t.Fatalf("settings.remove = %q", got)
	}
	// A missing value leaves the placeholder visible instead of vanishing.
	if got := Fmt("{path} and {other}", KV{Name: "path", Value: "a"}); got != "a and {other}" {
		t.Fatalf("Fmt = %q, want the unknown placeholder kept", got)
	}
	if got := Fmt("no placeholders"); got != "no placeholders" {
		t.Fatalf("Fmt = %q", got)
	}
}

func TestZhDictionaryIsACopy(t *testing.T) {
	dictionary := ZhDictionary()
	dictionary[KeyEmpty] = "changed"
	if Zh(KeyEmpty) != "空目录" {
		t.Fatal("ZhDictionary exposes the package's own map")
	}
}
