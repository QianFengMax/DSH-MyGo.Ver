package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
)

// The document and conflict rules mirror client/shortcuts configuration.ts.
// secondCode means two simultaneously held physical keys, not a timed sequence.
type officialShortcutBinding struct {
	Code       string   `json:"code"`
	SecondCode string   `json:"secondCode,omitempty"`
	Modifiers  []string `json:"modifiers"`
}

type officialShortcutDocument struct {
	SchemaVersion int                                            `json:"schemaVersion"`
	Profiles      map[string]map[string]*officialShortcutBinding `json:"profiles"`
}

type officialShortcutDefinition struct {
	ID, Label, English, Group string
	Aliases                   []string
	Default                   *officialShortcutBinding
	Fixed                     []officialShortcutBinding
	FixedLabel                string
}

type officialShortcutRow struct {
	officialShortcutDefinition
	Binding   *officialShortcutBinding
	Modified  bool
	Issue     string
	Conflicts []string
}

var officialShortcutCodePattern = regexp.MustCompile(`^(Key[A-Z]|Digit[0-9]|F([1-9]|1[0-9]|2[0-4]))$`)
var officialShortcutCommandPattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9-]*(\.[a-zA-Z][a-zA-Z0-9-]*)+$`)
var officialShortcutProfilePattern = regexp.MustCompile(`^(desktop|web):(macos|windows|linux)$`)
var officialShortcutKeyNames = map[string]string{
	"Slash": "/", "Comma": ",", "Period": ".", "Backslash": "\\", "Backquote": "`", "Minus": "-", "Equal": "=",
	"BracketLeft": "[", "BracketRight": "]", "Semicolon": ";", "Quote": "'", "Enter": "Enter",
	"Escape": "Esc", "Space": "Space", "Tab": "Tab", "Backspace": "Backspace", "Delete": "Delete",
	"ArrowUp": "↑", "ArrowDown": "↓", "ArrowLeft": "←", "ArrowRight": "→",
}

func officialShortcutPlatform() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "windows":
		return "windows"
	default:
		return "linux"
	}
}

func normalizeOfficialShortcut(binding *officialShortcutBinding, platform string) (*officialShortcutBinding, error) {
	if binding == nil {
		return nil, nil
	}
	codes := []string{binding.Code}
	if binding.SecondCode != "" {
		codes = append(codes, binding.SecondCode)
	}
	sort.Strings(codes)
	for _, code := range codes {
		if _, ok := officialShortcutKeyNames[code]; !ok && !officialShortcutCodePattern.MatchString(code) {
			return nil, errors.New("unsupported-key")
		}
	}
	if len(codes) == 2 && codes[0] == codes[1] {
		return nil, errors.New("unsupported-key")
	}
	mods := map[string]bool{}
	for _, modifier := range binding.Modifiers {
		if modifier == "primary" {
			if platform == "macos" {
				modifier = "meta"
			} else {
				modifier = "control"
			}
		}
		switch modifier {
		case "control", "alt", "shift", "meta":
			mods[modifier] = true
		default:
			return nil, errors.New("unsupported-key")
		}
	}
	normal := &officialShortcutBinding{Code: codes[0], Modifiers: []string{}}
	if len(codes) == 2 {
		normal.SecondCode = codes[1]
	}
	for _, modifier := range []string{"control", "alt", "shift", "meta"} {
		if mods[modifier] {
			normal.Modifiers = append(normal.Modifiers, modifier)
		}
	}
	return normal, nil
}

func officialShortcutBindingKey(binding *officialShortcutBinding) string {
	if binding == nil {
		return ""
	}
	codes := []string{binding.Code}
	if binding.SecondCode != "" {
		codes = append(codes, binding.SecondCode)
		sort.Strings(codes)
	}
	return strings.Join(append(append([]string{}, binding.Modifiers...), codes...), "+")
}

func officialShortcutOverlap(left, right *officialShortcutBinding) bool {
	if left == nil || right == nil || !slices.Equal(left.Modifiers, right.Modifiers) {
		return false
	}
	if left.SecondCode != "" && right.SecondCode != "" {
		return officialShortcutBindingKey(left) == officialShortcutBindingKey(right)
	}
	return left.Code == right.Code || left.SecondCode != "" && left.SecondCode == right.Code || right.SecondCode != "" && right.SecondCode == left.Code
}

func officialShortcutBindingIssue(binding *officialShortcutBinding, platform string) string {
	if binding == nil || platform == "windows" || platform == "macos" {
		return ""
	}
	if binding.SecondCode != "" {
		return "unsupported-key"
	}
	mods := binding.Modifiers
	if len(mods) == 0 || len(mods) == 1 && mods[0] == "shift" {
		return "modifier-required"
	}
	primary := slices.Contains(mods, "control")
	reserved := []string{"Escape", "Tab", "Space", "Backspace", "Delete", "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight"}
	if slices.Contains(reserved, binding.Code) || binding.Code == "Enter" && !slices.Contains(mods, "alt") ||
		primary && slices.Contains([]string{"KeyC", "KeyV", "KeyX", "KeyZ", "KeyY", "KeyQ", "KeyH"}, binding.Code) ||
		primary && binding.Code == "KeyA" && !slices.Contains(mods, "shift") || slices.Contains(mods, "meta") ||
		slices.Contains(mods, "alt") && (binding.Code == "F4" || binding.Code == "F2") {
		return "reserved"
	}
	return ""
}

func officialShortcutLabel(binding *officialShortcutBinding, platform string) string {
	if binding == nil {
		return ""
	}
	labels := []string{}
	for _, modifier := range binding.Modifiers {
		if platform == "macos" {
			labels = append(labels, map[string]string{"control": "⌃", "alt": "⌥", "shift": "⇧", "meta": "⌘"}[modifier])
		} else {
			labels = append(labels, map[string]string{"control": "Ctrl", "alt": "Alt", "shift": "Shift", "meta": "Meta"}[modifier])
		}
	}
	name := func(code string) string {
		if label, ok := officialShortcutKeyNames[code]; ok {
			return label
		}
		return strings.TrimPrefix(strings.TrimPrefix(code, "Key"), "Digit")
	}
	labels = append(labels, name(binding.Code))
	separator := " "
	if platform == "windows" {
		separator = "+"
	}
	if platform == "macos" {
		separator = ""
	}
	label := strings.Join(labels, separator)
	if binding.SecondCode != "" {
		label += " " + name(binding.SecondCode)
	}
	return label
}

func parseOfficialShortcutBinding(raw json.RawMessage) (*officialShortcutBinding, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, errors.New("invalid")
	}
	for key := range fields {
		if key != "code" && key != "secondCode" && key != "modifiers" {
			return nil, errors.New("invalid")
		}
	}
	if len(fields["code"]) == 0 || fields["code"][0] != '"' || len(fields["modifiers"]) == 0 || fields["modifiers"][0] != '[' {
		return nil, errors.New("invalid")
	}
	if value, ok := fields["secondCode"]; ok && (len(value) == 0 || value[0] != '"') {
		return nil, errors.New("invalid")
	}
	var binding officialShortcutBinding
	if json.Unmarshal(raw, &binding) != nil || binding.Modifiers == nil {
		return nil, errors.New("invalid")
	}
	if _, ok := fields["secondCode"]; ok && binding.SecondCode == "" {
		return nil, errors.New("invalid")
	}
	if _, err := normalizeOfficialShortcut(&binding, "windows"); err != nil {
		return nil, errors.New("invalid")
	}
	return &binding, nil
}

// parseOfficialShortcutDocument accepts dormant commands and every valid profile,
// while rejecting unknown fields, future schemas and version-1 chord documents.
func parseOfficialShortcutDocument(raw []byte) (officialShortcutDocument, string) {
	empty := officialShortcutDocument{SchemaVersion: 1, Profiles: map[string]map[string]*officialShortcutBinding{}}
	if raw == nil {
		return empty, ""
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return empty, "invalid"
	}
	var version float64
	if json.Unmarshal(fields["schemaVersion"], &version) != nil {
		return empty, "invalid"
	}
	if version > 2 {
		return empty, "future"
	}
	if version != 1 && version != 2 || len(fields) != 2 {
		return empty, "invalid"
	}
	var profiles map[string]map[string]json.RawMessage
	if json.Unmarshal(fields["profiles"], &profiles) != nil || profiles == nil {
		return empty, "invalid"
	}
	for profile, overrides := range profiles {
		if !officialShortcutProfilePattern.MatchString(profile) || overrides == nil {
			return empty, "invalid"
		}
		parsed := map[string]*officialShortcutBinding{}
		for id, rawBinding := range overrides {
			if !officialShortcutCommandPattern.MatchString(id) {
				return empty, "invalid"
			}
			binding, err := parseOfficialShortcutBinding(rawBinding)
			if err != nil || version == 1 && binding != nil && binding.SecondCode != "" {
				return empty, "invalid"
			}
			parsed[id] = binding
		}
		empty.Profiles[profile] = parsed
	}
	empty.SchemaVersion = int(version)
	return empty, ""
}

func effectiveOfficialShortcuts(definitions []officialShortcutDefinition, document officialShortcutDocument, platform string) []officialShortcutRow {
	overrides := document.Profiles["desktop:"+platform]
	rows := []officialShortcutRow{}
	for _, definition := range definitions {
		row := officialShortcutRow{officialShortcutDefinition: definition}
		candidate, modified := overrides[definition.ID]
		if definition.Fixed == nil {
			row.Modified = modified
			if !modified {
				candidate = definition.Default
			}
			row.Binding, _ = normalizeOfficialShortcut(candidate, platform)
			row.Issue = officialShortcutBindingIssue(row.Binding, platform)
		}
		rows = append(rows, row)
	}
	for index := range rows {
		row := &rows[index]
		if row.Fixed != nil || row.Binding == nil {
			continue
		}
		for _, other := range rows {
			if other.Fixed != nil {
				for i := range other.Fixed {
					normalized, _ := normalizeOfficialShortcut(&other.Fixed[i], platform)
					if officialShortcutOverlap(row.Binding, normalized) {
						row.Conflicts = append(row.Conflicts, other.ID)
						break
					}
				}
			} else if other.ID != row.ID && other.Issue == "" && (!row.Modified || other.Modified) && officialShortcutOverlap(row.Binding, other.Binding) {
				row.Conflicts = append(row.Conflicts, other.ID)
			}
		}
	}
	return rows
}

func officialShortcutCopyDocument(document officialShortcutDocument) officialShortcutDocument {
	copy := officialShortcutDocument{SchemaVersion: document.SchemaVersion, Profiles: map[string]map[string]*officialShortcutBinding{}}
	for profile, overrides := range document.Profiles {
		copy.Profiles[profile] = map[string]*officialShortcutBinding{}
		for id, binding := range overrides {
			copy.Profiles[profile][id] = binding
		}
	}
	return copy
}

func officialShortcutConflictMessage(ids []string, definitions []officialShortcutDefinition, english bool) string {
	labels := []string{}
	for _, id := range ids {
		label := id
		for _, definition := range definitions {
			if definition.ID == id {
				label = definition.Label
				if english {
					label = definition.English
				}
				break
			}
		}
		labels = append(labels, label)
	}
	if english {
		return fmt.Sprintf("Already used by “%s”", strings.Join(labels, ", "))
	}
	return fmt.Sprintf("已被「%s」占用", strings.Join(labels, "、"))
}
