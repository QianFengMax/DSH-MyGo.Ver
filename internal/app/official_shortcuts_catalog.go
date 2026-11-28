package app

import "dsh-mygo/internal/core/shortcuts"

func officialShortcutDefinitions(platform string) []officialShortcutDefinition {
	return shortcuts.Definitions(platform)
}
