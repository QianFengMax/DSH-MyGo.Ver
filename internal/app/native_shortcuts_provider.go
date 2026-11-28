package app

import (
	"sort"

	"dsh-mygo/internal/plugins/nativeplugin"
)

// nativePluginShortcut is one plugin command in the shell shortcut engine.
type nativePluginShortcut struct {
	registration nativeplugin.ShortcutRegistration
	definition   officialShortcutDefinition
}

// registerNativeShortcut adds a plugin command to shortcutRows. The plugin key
// engine already owns matching, conflict display and dispatch; this only adds a
// definition and runs the plugin's callback when the engine selects it.
func (a *desktop) registerNativeShortcut(registration nativeplugin.ShortcutRegistration) func() {
	platform := officialShortcutPlatform()
	var binding *officialShortcutBinding
	if registration.Code != "" {
		var err error
		binding, err = normalizeOfficialShortcut(&officialShortcutBinding{
			Code: registration.Code, SecondCode: registration.SecondCode, Modifiers: append([]string(nil), registration.Modifiers...),
		}, platform)
		if err != nil || binding == nil {
			return func() {}
		}
	}
	definition := officialShortcutDefinition{
		ID: registration.ID, Label: registration.Label, English: registration.Label,
		Group: "plugins", Default: binding,
	}
	a.nativeShortcutsMu.Lock()
	if a.pluginShortcuts == nil {
		a.pluginShortcuts = map[string]nativePluginShortcut{}
	}
	a.pluginShortcuts[registration.ID] = nativePluginShortcut{registration: registration, definition: definition}
	a.nativeShortcutsMu.Unlock()
	a.publishNativeShortcuts()
	if a.window != nil {
		a.window.Update(func() {})
	}
	return func() {
		a.nativeShortcutsMu.Lock()
		delete(a.pluginShortcuts, registration.ID)
		a.nativeShortcutsMu.Unlock()
		a.publishNativeShortcuts()
		if a.window != nil {
			a.window.Update(func() {})
		}
	}
}

// nativeShortcutDefinitions returns the plugin definitions for shortcutRows.
func (a *desktop) nativeShortcutDefinitions() []officialShortcutDefinition {
	a.nativeShortcutsMu.Lock()
	defer a.nativeShortcutsMu.Unlock()
	definitions := make([]officialShortcutDefinition, 0, len(a.pluginShortcuts))
	for _, shortcut := range a.pluginShortcuts {
		definitions = append(definitions, shortcut.definition)
	}
	definitions = append(definitions, a.nativeFixedShortcutDefinitions()...)
	sort.Slice(definitions, func(i, j int) bool { return definitions[i].ID < definitions[j].ID })
	return definitions
}

// nativeShortcutCatalog is ctx.shortcuts.catalog for plugin code.
func (a *desktop) nativeShortcutCatalog() []map[string]any {
	rows := a.shortcutRows()
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		entry := map[string]any{
			"id": row.ID, "label": row.Label, "aliases": row.Aliases,
			"keys": []string{}, "modified": row.Modified,
			"conflicts": row.Conflicts, "issue": nil,
		}
		if row.Binding != nil {
			entry["binding"] = map[string]any{
				"code": row.Binding.Code, "secondCode": row.Binding.SecondCode,
				"modifiers": row.Binding.Modifiers,
			}
			entry["keys"] = []string{officialShortcutLabel(row.Binding, officialShortcutPlatform())}
		}
		if row.Issue != "" {
			entry["issue"] = row.Issue
		}
		out = append(out, entry)
	}
	return out
}

// describeNativeShortcut normalizes one candidate binding for plugin UI.
func (a *desktop) describeNativeShortcut(code string, modifiers []string) map[string]any {
	platform := officialShortcutPlatform()
	normal, err := normalizeOfficialShortcut(&officialShortcutBinding{Code: code, Modifiers: modifiers}, platform)
	if err != nil || normal == nil {
		return map[string]any{"binding": nil, "keys": []string{}, "issue": "unsupported-key", "conflicts": []string{}}
	}
	issue := officialShortcutBindingIssue(normal, platform)
	keys := officialShortcutLabel(normal, platform)
	return map[string]any{
		"binding": map[string]any{
			"code": normal.Code, "secondCode": normal.SecondCode, "modifiers": normal.Modifiers,
		},
		"keys": []string{keys}, "issue": issue, "conflicts": []string{},
	}
}

// closeNativeWindow is ctx.shortcuts.closeWindow.
func (a *desktop) closeNativeWindow() error {
	if a.window == nil {
		return nil
	}
	a.window.Close()
	return nil
}
