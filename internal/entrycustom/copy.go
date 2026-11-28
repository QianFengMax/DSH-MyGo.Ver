package entrycustom

import (
	"sort"
	"strings"
)

// Lang is one shipped interface language, in the official registration order
// (src/client/index.ts:30).
type Lang string

// The eight languages the package registers.
const (
	LangEN Lang = "en"
	LangZH Lang = "zh"
	LangJA Lang = "ja"
	LangES Lang = "es"
	LangFR Lang = "fr"
	LangDE Lang = "de"
	LangRU Lang = "ru"
	LangPT Lang = "pt"
)

// Languages returns the shipped languages in registration order. The result is a
// fresh slice.
func Languages() []Lang {
	return []Lang{LangEN, LangZH, LangJA, LangES, LangFR, LangDE, LangRU, LangPT}
}

// Valid reports whether the language ships with this package.
func (l Lang) Valid() bool {
	_, ok := dictionaries[l]
	return ok
}

// Key is one dictionary key of the entryCustomization namespace
// (src/client/locales.ts:2-87).
type Key string

// The seven dictionary keys.
const (
	// KeyPinTooltip is the pin button's tooltip.
	KeyPinTooltip Key = "pinTooltip"
	// KeyPin is the pin button's accessible name, with a {name} placeholder.
	KeyPin Key = "pin"
	// KeyInstall labels the browse row.
	KeyInstall Key = "install"
	// KeyCreate labels the create row.
	KeyCreate Key = "create"
	// KeyCreatePromptSidebar is the Creator request for the left sidebar.
	KeyCreatePromptSidebar Key = "createPrompt.sidebar"
	// KeyCreatePromptConversation is the Creator request for Conversation Views.
	KeyCreatePromptConversation Key = "createPrompt.conversation"
	// KeyCreatePromptRightbar is the Creator request for the right sidebar.
	KeyCreatePromptRightbar Key = "createPrompt.rightbar"
)

// Keys returns the dictionary keys in file order. The result is a fresh slice.
func Keys() []Key {
	return []Key{
		KeyPinTooltip, KeyPin, KeyInstall, KeyCreate,
		KeyCreatePromptSidebar, KeyCreatePromptConversation, KeyCreatePromptRightbar,
	}
}

// Valid reports whether the key belongs to the namespace.
func (k Key) Valid() bool {
	_, ok := dictionaries[LangEN][k]
	return ok
}

// Args are the interpolation values for one dictionary entry. The namespace uses
// one placeholder, {name}; unknown placeholders stay literal.
type Args map[string]string

// dictionaries holds the official copy verbatim (src/client/locales.ts:2-87).
var dictionaries = map[Lang]map[Key]string{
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

// Translate resolves one key for one language. A language that does not ship
// falls back to English, and a key English lacks falls back to the key itself;
// the shipped dictionaries are complete, so the last case only guards a host
// that passes a key from a newer vocabulary.
func Translate(lang Lang, key Key, args Args) string {
	text, ok := dictionaries[lang][key]
	if !ok {
		text, ok = dictionaries[LangEN][key]
	}
	if !ok {
		return string(key)
	}
	if len(args) == 0 || !strings.ContainsRune(text, '{') {
		return text
	}
	names := make([]string, 0, len(args))
	for name := range args {
		names = append(names, name)
	}
	sort.Strings(names)
	pairs := make([]string, 0, len(names)*2)
	for _, name := range names {
		pairs = append(pairs, "{"+name+"}", args[name])
	}
	return strings.NewReplacer(pairs...).Replace(text)
}

// createPromptKeys maps one region to its Creator request key.
var createPromptKeys = map[Region]Key{
	RegionSidebar:      KeyCreatePromptSidebar,
	RegionConversation: KeyCreatePromptConversation,
	RegionRightbar:     KeyCreatePromptRightbar,
}

// CreatePromptKey returns the Creator request key for one region.
func CreatePromptKey(region Region) (Key, bool) {
	key, ok := createPromptKeys[region]
	return key, ok
}

// CreatePrompt returns the localized Creator request for one region. An unknown
// region falls back to the sidebar request, matching the host's existing
// fallback (official_sidebar.go:310-314).
func CreatePrompt(region Region, lang Lang) string {
	key, ok := CreatePromptKey(region)
	if !ok {
		key = KeyCreatePromptSidebar
	}
	return Translate(lang, key, nil)
}

// Meta is the plugin-detail title and description the locale JSON files carry
// (locale/<lang>.json).
type Meta struct {
	// Title is the plugin detail title.
	Title string
	// Description is the plugin detail description.
	Description string
}

// metas holds the official metadata copy verbatim (locale/*.json).
var metas = map[Lang]Meta{
	LangEN: {Title: "Interface customization", Description: "Customize plugin entries in the left sidebar, conversation views, and right sidebar, and quickly create new plugins."},
	LangZH: {Title: "界面自定义", Description: "自定义左侧栏、会话视图和右侧栏显示的插件入口，并快捷创建新插件。"},
	LangJA: {Title: "UI カスタマイズ", Description: "左サイドバー、会話ビュー、右サイドバーのプラグイン項目をカスタマイズし、新しいプラグインをすばやく作成します。"},
	LangES: {Title: "Personalización de la interfaz", Description: "Personalice las entradas de complementos en la barra lateral izquierda, las vistas de conversación y la barra lateral derecha, y cree rápidamente nuevos complementos."},
	LangFR: {Title: "Personnalisation de l'interface", Description: "Personnalisez les entrées de plugin dans la barre latérale gauche, les vues de conversation et la barre latérale droite, et créez rapidement de nouveaux plugins."},
	LangDE: {Title: "Anpassung der Benutzeroberfläche", Description: "Passen Sie Plugin-Einträge in der linken Seitenleiste, den Konversationsansichten und der rechten Seitenleiste an und erstellen Sie schnell neue Plugins."},
	LangRU: {Title: "Настройка интерфейса", Description: "Настраивайте записи плагинов на левой боковой панели, в представлениях бесед и на правой боковой панели и быстро создавайте новые плагины."},
	LangPT: {Title: "Personalização da interface", Description: "Personalize as entradas de plug-ins na barra lateral esquerda, nas visualizações de conversas e na barra lateral direita e crie novos plug-ins rapidamente."},
}

// PackageMeta returns the plugin-detail copy for one language; an unknown
// language falls back to English.
func PackageMeta(lang Lang) Meta {
	if meta, ok := metas[lang]; ok {
		return meta
	}
	return metas[LangEN]
}
