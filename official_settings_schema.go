package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Keep the property order published by schemastery. Ranging over Go maps would
// move controls between frames and give the focused editor another field's ID.
func settingsOrderedSchema(raw json.RawMessage) map[string]any {
	var schema map[string]any
	if json.Unmarshal(raw, &schema) != nil {
		return nil
	}
	var envelope struct {
		Refs map[string]json.RawMessage `json:"refs"`
	}
	if json.Unmarshal(raw, &envelope) != nil {
		return schema
	}
	refs := settingsSchemaRefs(schema)
	for id, rawNode := range envelope.Refs {
		var node struct {
			Dict json.RawMessage `json:"dict"`
		}
		if json.Unmarshal(rawNode, &node) != nil || len(node.Dict) == 0 {
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(node.Dict))
		if _, err := decoder.Token(); err != nil {
			continue
		}
		keys := []string{}
		for decoder.More() {
			token, err := decoder.Token()
			if err != nil {
				break
			}
			key, ok := token.(string)
			if !ok {
				break
			}
			var ignored json.RawMessage
			if decoder.Decode(&ignored) != nil {
				break
			}
			keys = append(keys, key)
		}
		if object := settingsMap(refs[id]); object != nil {
			object["_propertyOrder"] = keys
		}
	}
	return schema
}
func settingsSchemaKeys(node map[string]any) []string {
	dict := settingsMap(node["dict"])
	if ordered, ok := node["_propertyOrder"].([]string); ok && len(ordered) == len(dict) {
		return ordered
	}
	keys := make([]string, 0, len(dict))
	for key := range dict {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
func settingsDefaultNode(refs map[string]any, node map[string]any, depth int) any {
	if depth > 12 {
		return nil
	}
	var defaults any
	if value, ok := settingsMeta(node)["default"]; ok {
		raw, _ := json.Marshal(value)
		_ = json.Unmarshal(raw, &defaults)
		if node["type"] != "object" {
			return defaults
		}
	}
	switch node["type"] {
	case "object":
		object := settingsMap(defaults)
		if object == nil {
			object = map[string]any{}
		}
		for _, key := range settingsSchemaKeys(node) {
			if _, exists := object[key]; exists {
				continue
			}
			child := settingsSchemaNode(refs, settingsMap(node["dict"])[key])
			if value := settingsDefaultNode(refs, child, depth+1); value != nil {
				object[key] = value
			}
		}
		return object
	case "array":
		return []any{}
	case "dict":
		return map[string]any{}
	case "boolean":
		return false
	case "number", "integer":
		return float64(0)
	case "string":
		return ""
	case "const":
		return node["value"]
	case "union":
		if list, ok := node["list"].([]any); ok && len(list) > 0 {
			return settingsDefaultNode(refs, settingsSchemaNode(refs, list[0]), depth+1)
		}
	}
	return nil
}
func settingsPathKey(ns string, path []string) string {
	raw, _ := json.Marshal(path)
	return ns + ":" + string(raw)
}
func (a *desktop) settingFieldText(ns string, path []string, fallback string) string {
	if value, ok := a.settings.fieldTexts[settingsPathKey(ns, path)]; ok {
		return value
	}
	return fallback
}
func (a *desktop) rememberSettingText(ns string, path []string, value string) {
	if a.settings.fieldTexts == nil {
		a.settings.fieldTexts = map[string]string{}
	}
	a.settings.fieldTexts[settingsPathKey(ns, path)] = value
}
func (a *desktop) settingsArrayField(c *ui.Context, entry settingsNamespaceView, refs map[string]any, path []string, label string, node map[string]any, depth int) {
	values, _ := settingsValueAt(a.settings.drafts[entry.NS], path).([]any)
	inner := settingsSchemaNode(refs, node["inner"])
	if inner == nil {
		inner = map[string]any{"type": "any"}
	}
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		for index := range values {
			ui.Column(c).FillWidth().Padding(10, 12).Gap(6).Radius(8).Border(.5, c.Theme().Border).Children(func() {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					small(c, fmt.Sprintf("%s %d", label, index+1)).Grow(1)
					if ui.Button(c, officialText(c, "移除")).Label(fmt.Sprintf("移除 %s %d", label, index+1)).Height(28).Clicked() {
						updated := append([]any{}, values[:index]...)
						updated = append(updated, values[index+1:]...)
						a.stageSettingPath(entry.NS, path, updated)
					}
				})
				childPath := append(append([]string{}, path...), strconv.Itoa(index))
				a.settingsSchemaField(c, entry, refs, childPath, fmt.Sprintf("%s %d", label, index+1), inner, depth+1)
			})
		}
		if ui.Button(c, officialText(c, "添加一项")).Label("添加 " + label).Height(30).Clicked() {
			updated := append(append([]any{}, values...), settingsDefaultNode(refs, inner, 0))
			a.stageSettingPath(entry.NS, path, updated)
		}
	})
}
func (a *desktop) settingsDictionaryField(c *ui.Context, entry settingsNamespaceView, refs map[string]any, path []string, label string, node map[string]any, depth int) {
	values := settingsMap(settingsValueAt(a.settings.drafts[entry.NS], path))
	inner := settingsSchemaNode(refs, node["inner"])
	if inner == nil {
		inner = map[string]any{"type": "any"}
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		for _, key := range keys {
			ui.Column(c).FillWidth().Padding(10, 12).Gap(6).Radius(8).Border(.5, c.Theme().Border).Children(func() {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					appText(c, key).FontSize(13).Grow(1)
					if ui.Button(c, officialText(c, "移除")).Label("移除 " + key).Height(28).Clicked() {
						updated := map[string]any{}
						for k, v := range values {
							if k != key {
								updated[k] = v
							}
						}
						a.stageSettingPath(entry.NS, path, updated)
					}
				})
				childPath := append(append([]string{}, path...), key)
				if inner != nil {
					a.settingsSchemaField(c, entry, refs, childPath, key, inner, depth+1)
				}
			})
		}
		addPath := append(append([]string{}, path...), "$newKey")
		text := a.settingFieldText(entry.NS, addPath, "")
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			input := ui.TextInput(c, &text).Label("新建 " + label + " 名称").Placeholder(officialText(c, "名称")).Grow(1).MinWidth(0).Height(32)
			if input.Changed() {
				a.rememberSettingText(entry.NS, addPath, text)
			}
			if ui.Button(c, officialText(c, "添加")).Label("添加 " + label).Height(32).Disabled(strings.TrimSpace(text) == "" || values[text] != nil).Clicked() {
				updated := map[string]any{}
				for k, v := range values {
					updated[k] = v
				}
				updated[text] = settingsDefaultNode(refs, inner, 0)
				a.stageSettingPath(entry.NS, path, updated)
				a.rememberSettingText(entry.NS, addPath, "")
			}
		})
	})
}
func settingsValueReplace(value any, path []string, replacement any) any {
	if len(path) == 0 {
		return replacement
	}
	switch object := value.(type) {
	case []any:
		index, err := strconv.Atoi(path[0])
		if err == nil && index >= 0 && index < len(object) {
			object[index] = settingsValueReplace(object[index], path[1:], replacement)
		}
		return object
	case map[string]any:
		object[path[0]] = settingsValueReplace(object[path[0]], path[1:], replacement)
		return object
	default:
		created := map[string]any{}
		created[path[0]] = settingsValueReplace(nil, path[1:], replacement)
		return created
	}
}
func settingsPathPrefix(parent, child []string) bool {
	if len(parent) > len(child) {
		return false
	}
	for i, key := range parent {
		if child[i] != key {
			return false
		}
	}
	return true
}

func settingsLocalizedField(key string) string {
	labels := map[string]string{
		"fontSize": "正文字号", "codeFontSize": "代码字号", "terminalFontSize": "终端字号", "textFontFamily": "正文字体", "codeFontFamily": "代码字体", "terminalFontFamily": "终端字体", "defaultPreset": "默认权限", "preference": "偏好", "transcriptView": "对话显示", "collapseTiming": "工具折叠时机", "performanceUsage": "性能与用量", "linkOpening": "打开链接", "busyEnter": "任务运行时按 Enter", "maxParallelToolCalls": "并行工具调用数", "maxDepth": "最大深度", "maxActiveSubagents": "同时运行的子代理数", "enabled": "启用", "searchProvider": "搜索提供商", "fetchProvider": "网页读取提供商", "apiKey": "API Key", "apiKeyEnv": "API Key 环境变量", "baseURL": "API 地址", "model": "模型", "models": "模型列表", "reasoningEffort": "推理强度", "thinking": "深度思考", "maxTokens": "最大输出 Token", "defaultContextWindow": "默认上下文窗口", "timeoutMs": "默认超时（毫秒）", "maxTimeoutMs": "最大超时（毫秒）", "maxOutputBytes": "最大输出字节", "maxSpillBytes": "最大溢出文件字节", "graceMs": "退出等待（毫秒）", "pwshPath": "PowerShell 路径", "cwd": "工作目录", "selectedDefault": "默认 Agent 预设", "allowedModels": "可用模型", "provider": "提供商", "id": "ID", "name": "名称", "count": "结果数量", "sendOriginalQuestion": "发送原始问题", "version": "版本", "step": "步骤", "purpose": "用途", "process": "流程", "completion": "完成状态", "usage": "用量显示", "developerTools": "开发者工具", "indexes": "插件索引源",
	}
	if label := labels[key]; label != "" {
		return label
	}
	return key
}
