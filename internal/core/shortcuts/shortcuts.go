package shortcuts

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
type Binding struct {
	Code       string   `json:"code"`
	SecondCode string   `json:"secondCode,omitempty"`
	Modifiers  []string `json:"modifiers"`
}

type Document struct {
	SchemaVersion int                            `json:"schemaVersion"`
	Profiles      map[string]map[string]*Binding `json:"profiles"`
}

type Definition struct {
	ID, Label, English, Group string
	Aliases                   []string
	Default                   *Binding
	Fixed                     []Binding
	FixedLabel                string
}

type Row struct {
	Definition
	Binding   *Binding
	Modified  bool
	Issue     string
	Conflicts []string
}

var codePattern = regexp.MustCompile(`^(Key[A-Z]|Digit[0-9]|F([1-9]|1[0-9]|2[0-4]))$`)
var commandPattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9-]*(\.[a-zA-Z][a-zA-Z0-9-]*)+$`)
var profilePattern = regexp.MustCompile(`^(desktop|web):(macos|windows|linux)$`)
var keyNames = map[string]string{
	"Slash": "/", "Comma": ",", "Period": ".", "Backslash": "\\", "Backquote": "`", "Minus": "-", "Equal": "=",
	"BracketLeft": "[", "BracketRight": "]", "Semicolon": ";", "Quote": "'", "Enter": "Enter",
	"Escape": "Esc", "Space": "Space", "Tab": "Tab", "Backspace": "Backspace", "Delete": "Delete",
	"ArrowUp": "↑", "ArrowDown": "↓", "ArrowLeft": "←", "ArrowRight": "→",
}

func Platform() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "windows":
		return "windows"
	default:
		return "linux"
	}
}

func Normalize(binding *Binding, platform string) (*Binding, error) {
	if binding == nil {
		return nil, nil
	}
	codes := []string{binding.Code}
	if binding.SecondCode != "" {
		codes = append(codes, binding.SecondCode)
	}
	sort.Strings(codes)
	for _, code := range codes {
		if _, ok := keyNames[code]; !ok && !codePattern.MatchString(code) {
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
	normal := &Binding{Code: codes[0], Modifiers: []string{}}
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

func BindingKey(binding *Binding) string {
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

func Overlap(left, right *Binding) bool {
	if left == nil || right == nil || !slices.Equal(left.Modifiers, right.Modifiers) {
		return false
	}
	if left.SecondCode != "" && right.SecondCode != "" {
		return BindingKey(left) == BindingKey(right)
	}
	return left.Code == right.Code || left.SecondCode != "" && left.SecondCode == right.Code || right.SecondCode != "" && right.SecondCode == left.Code
}

func BindingIssue(binding *Binding, platform string) string {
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

func Label(binding *Binding, platform string) string {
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
		if label, ok := keyNames[code]; ok {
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

func ParseBinding(raw json.RawMessage) (*Binding, error) {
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
	var binding Binding
	if json.Unmarshal(raw, &binding) != nil || binding.Modifiers == nil {
		return nil, errors.New("invalid")
	}
	if _, ok := fields["secondCode"]; ok && binding.SecondCode == "" {
		return nil, errors.New("invalid")
	}
	if _, err := Normalize(&binding, "windows"); err != nil {
		return nil, errors.New("invalid")
	}
	return &binding, nil
}

// ParseDocument accepts dormant commands and every valid profile,
// while rejecting unknown fields, future schemas and version-1 chord documents.
func ParseDocument(raw []byte) (Document, string) {
	empty := Document{SchemaVersion: 1, Profiles: map[string]map[string]*Binding{}}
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
		if !profilePattern.MatchString(profile) || overrides == nil {
			return empty, "invalid"
		}
		parsed := map[string]*Binding{}
		for id, rawBinding := range overrides {
			if !commandPattern.MatchString(id) {
				return empty, "invalid"
			}
			binding, err := ParseBinding(rawBinding)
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

func Effective(definitions []Definition, document Document, platform string) []Row {
	overrides := document.Profiles["desktop:"+platform]
	rows := []Row{}
	for _, definition := range definitions {
		row := Row{Definition: definition}
		candidate, modified := overrides[definition.ID]
		if definition.Fixed == nil {
			row.Modified = modified
			if !modified {
				candidate = definition.Default
			}
			row.Binding, _ = Normalize(candidate, platform)
			row.Issue = BindingIssue(row.Binding, platform)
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
					normalized, _ := Normalize(&other.Fixed[i], platform)
					if Overlap(row.Binding, normalized) {
						row.Conflicts = append(row.Conflicts, other.ID)
						break
					}
				}
			} else if other.ID != row.ID && other.Issue == "" && (!row.Modified || other.Modified) && Overlap(row.Binding, other.Binding) {
				row.Conflicts = append(row.Conflicts, other.ID)
			}
		}
	}
	return rows
}

// CopyDocument returns an independent editable snapshot, including bindings.
func CopyDocument(document Document) Document {
	copy := Document{SchemaVersion: document.SchemaVersion, Profiles: map[string]map[string]*Binding{}}
	for profile, overrides := range document.Profiles {
		copy.Profiles[profile] = map[string]*Binding{}
		for id, binding := range overrides {
			if binding == nil {
				copy.Profiles[profile][id] = nil
				continue
			}
			value := *binding
			value.Modifiers = slices.Clone(binding.Modifiers)
			copy.Profiles[profile][id] = &value
		}
	}
	return copy
}

func ConflictMessage(ids []string, definitions []Definition, english bool) string {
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

// ValidCommandID reports whether id is a valid shortcut command identifier.
// The validation pattern stays private so callers cannot change document rules.
func ValidCommandID(id string) bool { return commandPattern.MatchString(id) }
