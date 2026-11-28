package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

func settingsJSONValue(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("请输入一个完整的 JSON 值")
	}
	return value, nil
}

func settingsNumberValue(text, typ string, node map[string]any) (float64, error) {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || typ == "integer" && math.Trunc(value) != value {
		if typ == "integer" {
			return 0, fmt.Errorf("请输入有效整数。")
		}
		return 0, fmt.Errorf("请输入有效数值。")
	}
	meta := settingsMeta(node)
	if minimum, ok := meta["min"].(float64); ok && value < minimum {
		return 0, fmt.Errorf("数值不能小于 %v。", minimum)
	}
	if maximum, ok := meta["max"].(float64); ok && value > maximum {
		return 0, fmt.Errorf("数值不能大于 %v。", maximum)
	}
	return value, nil
}

func settingsSecretWithin(secrets []settingsSecretView, path []string) bool {
	for _, secret := range secrets {
		if settingsPathPrefix(path, secret.Path) {
			return true
		}
	}
	return false
}

// Generic JSON editing is a last resort for an SDK schema extension. Never
// replace a redacted object: its absent secret values must stay in the vault.
func (a *desktop) settingsJSONField(c *ui.Context, entry settingsNamespaceView, path []string, label string, depth int) {
	value := settingsValueAt(a.settings.drafts[entry.NS], path)
	if settingsSecretWithin(entry.Secrets, path) {
		if settingsSecretPath(entry.Secrets, path) {
			a.settingsSecretField(c, entry, path, label, nil)
			return
		}
		object := map[string]any{}
		switch current := value.(type) {
		case map[string]any:
			for key, item := range current {
				object[key] = item
			}
		case []any:
			for i, item := range current {
				object[strconv.Itoa(i)] = item
			}
		}
		for _, secret := range entry.Secrets {
			if settingsPathPrefix(path, secret.Path) && len(secret.Path) > len(path) {
				key := secret.Path[len(path)]
				if _, exists := object[key]; !exists {
					object[key] = nil
				}
			}
		}
		for _, key := range settingsSchemaKeys(map[string]any{"dict": object}) {
			child := append(append([]string{}, path...), key)
			a.settingsSchemaField(c.Key(key), entry, nil, child, key, map[string]any{"type": "any"}, depth+1)
		}
		return
	}
	raw, _ := json.MarshalIndent(value, "", "  ")
	text := a.settingFieldText(entry.NS, path, string(raw))
	input := ui.TextArea(c, &text).Label(label + " JSON").FillWidth().Height(110).Disabled(!a.settings.writable || a.settings.saving[entry.NS])
	if input.Changed() {
		a.rememberSettingText(entry.NS, path, text)
		parsed, err := settingsJSONValue(text)
		if err != nil {
			a.setSettingsFieldError(entry.NS, path, "请输入有效 JSON："+err.Error())
		} else {
			a.setSettingsFieldError(entry.NS, path, "")
			a.stageSettingPath(entry.NS, path, parsed)
		}
	}
}

func settingsEqualValue(a, b any) bool {
	left, err := json.Marshal(a)
	if err != nil {
		return false
	}
	right, err := json.Marshal(b)
	return err == nil && bytes.Equal(left, right)
}

func settingsUnionBranchMatches(refs map[string]any, node map[string]any, value any) bool {
	switch node["type"] {
	case "const":
		return settingsEqualValue(value, node["value"])
	case "object":
		object, ok := value.(map[string]any)
		if !ok {
			return false
		}
		for key, ref := range settingsMap(node["dict"]) {
			child := settingsSchemaNode(refs, ref)
			if child["type"] == "const" && !settingsEqualValue(object[key], child["value"]) {
				return false
			}
		}
		return true
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "number", "integer":
		switch value.(type) {
		case float64, json.Number:
			return true
		}
	case "array":
		_, ok := value.([]any)
		return ok
	case "dict":
		_, ok := value.(map[string]any)
		return ok
	}
	return false
}

func settingsUnionBranchLabel(refs map[string]any, node map[string]any, index int) string {
	if label, _ := settingsMeta(node)["label"].(string); label != "" {
		return label
	}
	if node["type"] == "const" {
		if value, ok := node["value"].(string); ok {
			return value
		}
		raw, _ := json.Marshal(node["value"])
		return string(raw)
	}
	if node["type"] == "object" {
		for _, key := range settingsSchemaKeys(node) {
			child := settingsSchemaNode(refs, settingsMap(node["dict"])[key])
			if child["type"] == "const" {
				return fmt.Sprint(child["value"])
			}
		}
	}
	return fmt.Sprintf("%v %d", node["type"], index+1)
}

func (a *desktop) settingsUnionField(c *ui.Context, entry settingsNamespaceView, refs map[string]any, path []string, key string, node map[string]any, depth int) {
	list, _ := node["list"].([]any)
	if len(list) == 0 {
		a.settingsJSONField(c, entry, path, settingsFieldLabel(key, node), depth)
		return
	}
	branches := make([]map[string]any, 0, len(list))
	labels := make([]string, 0, len(list))
	current := settingsValueAt(a.settings.drafts[entry.NS], path)
	selectedIndex := -1
	for i, ref := range list {
		branch := settingsSchemaNode(refs, ref)
		if branch == nil {
			a.settingsJSONField(c, entry, path, settingsFieldLabel(key, node), depth)
			return
		}
		label := settingsUnionBranchLabel(refs, branch, i)
		for _, previous := range labels {
			if label == previous {
				label += fmt.Sprintf(" (%d)", i+1)
				break
			}
		}
		labels = append(labels, label)
		branches = append(branches, branch)
		if selectedIndex < 0 && settingsUnionBranchMatches(refs, branch, current) {
			selectedIndex = i
		}
	}
	selected := ""
	if selectedIndex >= 0 {
		selected = labels[selectedIndex]
	}
	selector := ui.Select(c.Key("variant"), &selected, labels).Label(settingsFieldLabel(key, node)).FillWidth().Height(34).Disabled(settingsSecretWithin(entry.Secrets, path))
	if selector.Changed() {
		for i, label := range labels {
			if label == selected {
				value := settingsDefaultNode(refs, branches[i], 0)
				raw, _ := json.Marshal(value)
				_ = json.Unmarshal(raw, &value)
				a.stageSettingPath(entry.NS, path, value)
				a.setSettingsFieldError(entry.NS, path, "")
				selectedIndex = i
				break
			}
		}
	}
	if selectedIndex >= 0 && branches[selectedIndex]["type"] != "const" {
		a.settingsSchemaField(c.Key("branch/"+selected), entry, refs, path, key, branches[selectedIndex], depth+1)
	} else if selectedIndex < 0 && current != nil {
		a.settingsJSONField(c, entry, path, settingsFieldLabel(key, node), depth)
	}
}
