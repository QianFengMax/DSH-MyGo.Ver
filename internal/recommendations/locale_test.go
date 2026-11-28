package recommendations

import "testing"

// TestDictionariesCoverTheirKeySets checks that every namespace's dictionary
// holds exactly the keys Keys lists, in one entry each
// (ui-action-cards/src/client/locales.ts:19-21,
// ui-creation-recommendations/src/client/locales.ts:44-78,
// ui-plugin-recommendations/src/client/locales.ts:2-27).
func TestDictionariesCoverTheirKeySets(t *testing.T) {
	for _, namespace := range []Namespace{NamespaceFrame, NamespaceCreation, NamespacePlugin} {
		keys := Keys(namespace)
		if len(keys) == 0 {
			t.Fatalf("%s: no keys", namespace)
		}
		seen := make(map[Key]bool, len(keys))
		for _, key := range keys {
			if seen[key] {
				t.Fatalf("%s: %q is listed twice", namespace, key)
			}
			seen[key] = true
			if text, ok := dictionaries[namespace][key]; !ok || text == "" {
				t.Fatalf("%s: %q has no copy", namespace, key)
			}
		}
		if got, want := len(dictionaries[namespace]), len(keys); got != want {
			t.Fatalf("%s: dictionary holds %d entries, Keys lists %d", namespace, got, want)
		}
	}
	if got := len(Keys("unknown")); got != 0 {
		t.Fatalf("an unknown namespace lists %d keys, want none", got)
	}
}

// TestCopyMatchesTheOfficialChineseDictionary checks the shared keys that read
// differently per namespace and a sample of the creation and plugin copy.
func TestCopyMatchesTheOfficialChineseDictionary(t *testing.T) {
	cases := []struct {
		namespace Namespace
		key       Key
		want      string
	}{
		{NamespaceFrame, KeyExpandBrief, "展开"},
		{NamespaceFrame, KeyCollapseBrief, "收起"},
		{NamespaceFrame, KeyDismiss, "暂不需要"},
		{NamespaceFrame, KeyUnavailable, "暂时无法执行，请到插件页面查看"},
		{NamespaceCreation, KeyHeading, "个性化页面"},
		{NamespaceCreation, KeyLocation, "添加到"},
		{NamespaceCreation, KeySlotPage, "会话 Tab"},
		{NamespaceCreation, KeyCustom, "自行撰写"},
		{NamespaceCreation, KeyCreating, "正在后台创建"},
		{NamespaceCreation, KeySourceRetained, "撤销后，源码仍保留在原工作区的 .dsh-created-plugins/ 文件夹中"},
		{NamespaceCreation, KeyUnavailable, "暂时无法执行，请到插件页面查看"},
		{NamespaceCreation, KeyUnknown, "这条推荐已不可用"},
		{NamespaceCreation, KeyReadOnly, "当前会话为只读模式，创建页面需要切换权限预设"},
		{NamespacePlugin, KeyHeading, "推荐插件"},
		{NamespacePlugin, KeyOfficial, "官方"},
		{NamespacePlugin, KeyScope, "启用后可在所有会话中使用"},
		{NamespacePlugin, KeyUnavailable, "这个插件当前无法启用，请在插件页检查。"},
		{NamespacePlugin, KeyUnknown, "找不到这条推荐，请重新打开会话。"},
		{NamespacePlugin, KeyLookupFailed, "无法读取插件信息，请重试。"},
	}
	for _, c := range cases {
		if got := Text(c.namespace, c.key); got != c.want {
			t.Fatalf("%s/%s = %q, want %q", c.namespace, c.key, got, c.want)
		}
	}
}

// TestTextFallsBackToTheKey covers an unregistered namespace or key: the client
// locale reads the key itself (ui-creation-recommendations/tests/mount.client.spec.tsx:37).
func TestTextFallsBackToTheKey(t *testing.T) {
	if got := Text(NamespaceCreation, "no-such-key"); got != "no-such-key" {
		t.Fatalf("unknown key = %q, want its spelling", got)
	}
	if got := Text("no-such-namespace", KeyHeading); got != "heading" {
		t.Fatalf("unknown namespace = %q, want the key's spelling", got)
	}
	if got := Text(NamespacePlugin, KeyCreate); got != "create" {
		t.Fatalf("key of another namespace = %q, want the key's spelling", got)
	}
}

// TestFormatFillsPlaceholders covers the plugin card's details label
// (ui-plugin-recommendations/src/client/Card.tsx:133).
func TestFormatFillsPlaceholders(t *testing.T) {
	got := Format(NamespacePlugin, KeyDetailsFor, map[string]string{"title": "会话搜索"})
	if got != "查看详情：会话搜索" {
		t.Fatalf("details label = %q, want the plugin title filled in", got)
	}
	if got := Format(NamespacePlugin, KeyDetailsFor, nil); got != "查看详情：{title}" {
		t.Fatalf("unfilled label = %q, want its placeholder untouched", got)
	}
}
