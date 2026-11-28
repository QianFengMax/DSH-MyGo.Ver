package app

import (
	"encoding/json"

	"dsh-mygo/internal/core/shortcuts"
)

// Keep shell call sites local while the pure shortcut rules live in core.
type officialShortcutBinding = shortcuts.Binding
type officialShortcutDocument = shortcuts.Document
type officialShortcutDefinition = shortcuts.Definition
type officialShortcutRow = shortcuts.Row

func officialShortcutPlatform() string { return shortcuts.Platform() }

func normalizeOfficialShortcut(binding *officialShortcutBinding, platform string) (*officialShortcutBinding, error) {
	return shortcuts.Normalize(binding, platform)
}

func officialShortcutBindingKey(binding *officialShortcutBinding) string {
	return shortcuts.BindingKey(binding)
}

func officialShortcutOverlap(left, right *officialShortcutBinding) bool {
	return shortcuts.Overlap(left, right)
}

func officialShortcutBindingIssue(binding *officialShortcutBinding, platform string) string {
	return shortcuts.BindingIssue(binding, platform)
}

func officialShortcutLabel(binding *officialShortcutBinding, platform string) string {
	return shortcuts.Label(binding, platform)
}

func parseOfficialShortcutBinding(raw json.RawMessage) (*officialShortcutBinding, error) {
	return shortcuts.ParseBinding(raw)
}

func parseOfficialShortcutDocument(raw []byte) (officialShortcutDocument, string) {
	return shortcuts.ParseDocument(raw)
}

func effectiveOfficialShortcuts(definitions []officialShortcutDefinition, document officialShortcutDocument, platform string) []officialShortcutRow {
	return shortcuts.Effective(definitions, document, platform)
}

func officialShortcutCopyDocument(document officialShortcutDocument) officialShortcutDocument {
	return shortcuts.CopyDocument(document)
}

func officialShortcutConflictMessage(ids []string, definitions []officialShortcutDefinition, english bool) string {
	return shortcuts.ConflictMessage(ids, definitions, english)
}

// Preserve the plugin registration call without sharing the mutable regexp.
type officialShortcutCommandMatcher struct{}

func (officialShortcutCommandMatcher) MatchString(id string) bool {
	return shortcuts.ValidCommandID(id)
}

var officialShortcutCommandPattern officialShortcutCommandMatcher
