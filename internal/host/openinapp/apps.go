package openinapp

// The application dictionary mirrors the official client's tables:
//
//	packages/client/ui-open-in-app/src/client/applications.ts  — id -> label key
//	packages/client/ui-open-in-app/src/client/locales.ts        — zh dictionary
//
// The host answers ids only (GET /open-in-app/apps); the browser package owns
// every label, and an id without a dictionary entry stays invisible ("the
// dictionaries gate the menu" in its README). This table is that dictionary:
// simplified Chinese, the key-set source of truth of the official table, under
// the official key "app." + id.
//
// Kind is not on the wire. It follows the four groups the host README names
// when it describes the catalog: per-platform file managers, editors and IDEs,
// Git GUIs, and terminals. The order below is the host catalog's menu order
// (catalog.ts), which is the order the host reports.

// appDefinition is one dictionary row.
type appDefinition struct {
	id    string
	label string
	kind  string
}

// appDictionary holds every id the official package can name, in catalog order.
var appDictionary = []appDefinition{
	{"finder", "访达", KindFileManager},
	{"explorer", "文件资源管理器", KindFileManager},
	{"filemanager", "文件管理器", KindFileManager},
	{"cursor", "Cursor", KindEditor},
	{"vscode", "VS Code", KindEditor},
	{"vscodeinsiders", "VS Code Insiders", KindEditor},
	{"windsurf", "Windsurf", KindEditor},
	{"zed", "Zed", KindEditor},
	{"sublimetext", "Sublime Text", KindEditor},
	{"xcode", "Xcode", KindEditor},
	{"androidstudio", "Android Studio", KindEditor},
	{"intellij", "IntelliJ IDEA", KindEditor},
	{"pycharm", "PyCharm", KindEditor},
	{"webstorm", "WebStorm", KindEditor},
	{"phpstorm", "PhpStorm", KindEditor},
	{"goland", "GoLand", KindEditor},
	{"rider", "Rider", KindEditor},
	{"rustrover", "RustRover", KindEditor},
	{"fork", "Fork", KindGit},
	{"sourcetree", "Sourcetree", KindGit},
	{"github", "GitHub Desktop", KindGit},
	{"tower", "Tower", KindGit},
	{"gitkraken", "GitKraken", KindGit},
	{"smartgit", "SmartGit", KindGit},
	{"sublimemerge", "Sublime Merge", KindGit},
	{"ghostty", "Ghostty", KindTerminal},
	{"warp", "Warp", KindTerminal},
	{"iterm", "iTerm2", KindTerminal},
	{"kitty", "kitty", KindTerminal},
	{"terminal", "终端", KindTerminal},
	{"windowsterminal", "Windows Terminal", KindTerminal},
	{"gitbash", "Git Bash", KindTerminal},
	{"gnometerminal", "GNOME Terminal", KindTerminal},
	{"konsole", "Konsole", KindTerminal},
}

// appByID is the dictionary indexed for lookups.
var appByID = func() map[string]appDefinition {
	byID := make(map[string]appDefinition, len(appDictionary))
	for _, definition := range appDictionary {
		byID[definition.id] = definition
	}
	return byID
}()

// appFor resolves one id into the App a menu renders. The second result is
// false for an id this dictionary cannot name, which is the official client's
// gate: the menu lists only ids it can label.
func appFor(id string) (App, bool) {
	definition, ok := appByID[id]
	if !ok {
		return App{}, false
	}
	return App{ID: definition.id, Label: definition.label, Kind: definition.kind}, true
}
