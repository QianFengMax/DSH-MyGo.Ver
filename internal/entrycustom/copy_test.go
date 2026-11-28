package entrycustom

import (
	"reflect"
	"testing"
)

// The namespace ships the same seven keys in eight languages, in the official
// registration order (src/client/index.ts:30, src/client/locales.ts:2-87).
func TestLanguagesAndKeys(t *testing.T) {
	wantLanguages := []Lang{LangEN, LangZH, LangJA, LangES, LangFR, LangDE, LangRU, LangPT}
	if got := Languages(); !reflect.DeepEqual(got, wantLanguages) {
		t.Fatalf("Languages() = %v, want %v", got, wantLanguages)
	}
	wantKeys := []Key{
		KeyPinTooltip, KeyPin, KeyInstall, KeyCreate,
		KeyCreatePromptSidebar, KeyCreatePromptConversation, KeyCreatePromptRightbar,
	}
	if got := Keys(); !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("Keys() = %v, want %v", got, wantKeys)
	}
	for _, language := range Languages() {
		if !language.Valid() {
			t.Fatalf("%q.Valid() = false", language)
		}
		for _, key := range Keys() {
			if !key.Valid() {
				t.Fatalf("%q.Valid() = false", key)
			}
			if Translate(language, key, nil) == "" {
				t.Fatalf("Translate(%q, %q) is empty", language, key)
			}
		}
	}
	for _, language := range []Lang{"", "xx"} {
		if language.Valid() {
			t.Fatalf("%q.Valid() = true", language)
		}
	}
	if Key("entryCustomization.missing").Valid() {
		t.Fatal("unknown key reported valid")
	}
}

// The dictionaries carry the official copy verbatim.
func TestOfficialDictionaries(t *testing.T) {
	want := map[Lang]map[Key]string{
		LangEN: {
			KeyPinTooltip:               "Pin to left sidebar",
			KeyPin:                      "Pin {name} to sidebar",
			KeyInstall:                  "Browse other plugins",
			KeyCreate:                   "Create your plugin",
			KeyCreatePromptSidebar:      "Create a DSH plugin with a left sidebar entry.",
			KeyCreatePromptConversation: "Create a DSH conversation view plugin.",
			KeyCreatePromptRightbar:     "Create a DSH plugin with a right sidebar entry.",
		},
		LangZH: {
			KeyPinTooltip:               "固定到左侧栏",
			KeyPin:                      "将{name}固定到侧边栏",
			KeyInstall:                  "浏览更多插件",
			KeyCreate:                   "创建你的插件",
			KeyCreatePromptSidebar:      "创建一个带左侧栏入口的 DSH 插件。",
			KeyCreatePromptConversation: "创建一个 DSH 会话视图插件。",
			KeyCreatePromptRightbar:     "创建一个带右侧栏入口的 DSH 插件。",
		},
		LangJA: {
			KeyPinTooltip:               "左サイドバーに固定",
			KeyPin:                      "{name}をサイドバーに固定",
			KeyInstall:                  "他のプラグインを探す",
			KeyCreate:                   "プラグインを作成",
			KeyCreatePromptSidebar:      "左サイドバーにエントリを持つ DSH プラグインを作成します。",
			KeyCreatePromptConversation: "DSH 会話ビュープラグインを作成します。",
			KeyCreatePromptRightbar:     "右サイドバーにエントリを持つ DSH プラグインを作成します。",
		},
		LangES: {
			KeyPinTooltip:               "Fijar a la barra lateral izquierda",
			KeyPin:                      "Fijar {name} en la barra lateral",
			KeyInstall:                  "Explorar otros complementos",
			KeyCreate:                   "Crea tu complemento",
			KeyCreatePromptSidebar:      "Cree un complemento DSH con una entrada en la barra lateral izquierda.",
			KeyCreatePromptConversation: "Cree un complemento de vista de conversación DSH.",
			KeyCreatePromptRightbar:     "Cree un complemento DSH con una entrada en la barra lateral derecha.",
		},
		LangFR: {
			KeyPinTooltip:               "Épingler sur la barre latérale gauche",
			KeyPin:                      "Épingler {name} à la barre latérale",
			KeyInstall:                  "Parcourir d'autres plugins",
			KeyCreate:                   "Créez votre plugin",
			KeyCreatePromptSidebar:      "Créez un plugin DSH avec une entrée dans la barre latérale gauche.",
			KeyCreatePromptConversation: "Créez un plugin d'affichage de conversation DSH.",
			KeyCreatePromptRightbar:     "Créez un plugin DSH avec une entrée dans la barre latérale droite.",
		},
		LangDE: {
			KeyPinTooltip:               "An die linke Seitenleiste anpinnen",
			KeyPin:                      "{name} an der Seitenleiste anheften",
			KeyInstall:                  "Durchsuchen Sie andere Plugins",
			KeyCreate:                   "Erstellen Sie Ihr Plugin",
			KeyCreatePromptSidebar:      "Erstellen Sie ein DSH-Plugin mit einem Eintrag in der linken Seitenleiste.",
			KeyCreatePromptConversation: "Erstellen Sie ein DSH-Plugin für die Konversationsansicht.",
			KeyCreatePromptRightbar:     "Erstellen Sie ein DSH-Plugin mit einem Eintrag in der rechten Seitenleiste.",
		},
		LangRU: {
			KeyPinTooltip:               "Закрепить на левой боковой панели",
			KeyPin:                      "Закрепить {name} на боковой панели",
			KeyInstall:                  "Просмотрите другие плагины",
			KeyCreate:                   "Создайте свой плагин",
			KeyCreatePromptSidebar:      "Создайте плагин DSH с записью на левой боковой панели.",
			KeyCreatePromptConversation: "Создайте плагин просмотра диалога DSH.",
			KeyCreatePromptRightbar:     "Создайте плагин DSH с записью на правой боковой панели.",
		},
		LangPT: {
			KeyPinTooltip:               "Fixar na barra lateral esquerda",
			KeyPin:                      "Fixar {name} na barra lateral",
			KeyInstall:                  "Procure outros plug-ins",
			KeyCreate:                   "Crie seu plug-in",
			KeyCreatePromptSidebar:      "Crie um plug-in DSH com uma entrada na barra lateral esquerda.",
			KeyCreatePromptConversation: "Crie um plug-in de visualização de conversa DSH.",
			KeyCreatePromptRightbar:     "Crie um plug-in DSH com uma entrada na barra lateral direita.",
		},
	}
	for language, dictionary := range want {
		if got := dictionaries[language]; !reflect.DeepEqual(got, dictionary) {
			t.Fatalf("%s dictionary differs from the official copy:\n got %#v\nwant %#v", language, got, dictionary)
		}
	}
	if len(dictionaries) != len(want) {
		t.Fatalf("dictionary count = %d, want %d", len(dictionaries), len(want))
	}
}

// Translation interpolates {name}, falls back to English for a missing language,
// and falls back to the key only when English lacks it too (client/locale
// src/client/index.ts:102-110).
func TestTranslate(t *testing.T) {
	cases := []struct {
		name string
		lang Lang
		key  Key
		args Args
		want string
	}{
		{"english interpolation", LangEN, KeyPin, Args{"name": "Notes"}, "Pin Notes to sidebar"},
		{"chinese interpolation", LangZH, KeyPin, Args{"name": "任务"}, "将任务固定到侧边栏"},
		{"placeholder without args", LangEN, KeyPin, nil, "Pin {name} to sidebar"},
		{"unknown language falls back to English", Lang("xx"), KeyInstall, nil, "Browse other plugins"},
		{"unknown key returns the key", LangEN, Key("missing"), nil, "missing"},
		{"unknown key ignores English", LangFR, Key("missing"), nil, "missing"},
		{"replacement text is not reprocessed", LangEN, KeyPin, Args{"name": "{other}", "other": "X"}, "Pin {other} to sidebar"},
		{"unused args are ignored", LangEN, KeyInstall, Args{"name": "X"}, "Browse other plugins"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Translate(testCase.lang, testCase.key, testCase.args); got != testCase.want {
				t.Fatalf("Translate() = %q, want %q", got, testCase.want)
			}
		})
	}
}

// Each region maps to its Creator request, and an unknown region falls back to
// the sidebar request (official_sidebar.go:310-314).
func TestCreatePrompt(t *testing.T) {
	cases := []struct {
		region Region
		lang   Lang
		want   string
	}{
		{RegionSidebar, LangEN, "Create a DSH plugin with a left sidebar entry."},
		{RegionConversation, LangEN, "Create a DSH conversation view plugin."},
		{RegionRightbar, LangEN, "Create a DSH plugin with a right sidebar entry."},
		{RegionSidebar, LangZH, "创建一个带左侧栏入口的 DSH 插件。"},
		{RegionConversation, LangZH, "创建一个 DSH 会话视图插件。"},
		{RegionRightbar, LangZH, "创建一个带右侧栏入口的 DSH 插件。"},
		{Region("unknown"), LangZH, "创建一个带左侧栏入口的 DSH 插件。"},
	}
	for _, testCase := range cases {
		if got := CreatePrompt(testCase.region, testCase.lang); got != testCase.want {
			t.Fatalf("CreatePrompt(%q, %q) = %q, want %q", testCase.region, testCase.lang, got, testCase.want)
		}
	}
	for _, region := range Regions() {
		if _, ok := CreatePromptKey(region); !ok {
			t.Fatalf("CreatePromptKey(%q) missing", region)
		}
	}
	if _, ok := CreatePromptKey(Region("unknown")); ok {
		t.Fatal("CreatePromptKey accepted an unknown region")
	}
}

// The plugin-detail metadata ships for every language; an unknown language falls
// back to English (locale/*.json).
func TestPackageMeta(t *testing.T) {
	for _, language := range Languages() {
		meta := PackageMeta(language)
		if meta.Title == "" || meta.Description == "" {
			t.Fatalf("%q metadata is incomplete: %#v", language, meta)
		}
	}
	if got, want := PackageMeta(Lang("xx")), PackageMeta(LangEN); got != want {
		t.Fatalf("unknown language metadata = %#v, want English %#v", got, want)
	}
	if got, want := PackageMeta(LangZH).Title, "界面自定义"; got != want {
		t.Fatalf("Chinese title = %q, want %q", got, want)
	}
}
