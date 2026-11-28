package main

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// The four official plugin settings pages (终端, Agent 循环, 子智能体,
// 网页搜索与获取) share one form frame: the shared SettingsForm of
// ui-primitives draws the read-only notice, the controls and the one save,
// while the page draws its own title and one-liner above it
// (SettingsForm.tsx:3-11,50-73). Each page owns a dictionary, but these lines
// resolve to the same sentence in all four:
//
//   - unavailable/readOnly/save/saving/saveFailed:
//     ui-settings-shell/src/client/locales.ts:22-27,
//     ui-settings-agent-loop/src/client/locales.ts:19-24,
//     ui-settings-subagent/src/client/locales.ts:28-32,
//     ui-settings-web-search/src/client/locales.ts:51-56.
//   - overridden/reset: fields.tsx:79-93 renders them beside an overridden field.
const (
	settingsPageUnavailableText = "该插件当前未加载，暂时无法配置。"
	settingsPageReadOnlyText    = "本部署的设置为只读。"
	settingsPageSaveFailedText  = "本部署没有接受这些值，已保留供你修改。"
	settingsPageSaveText        = "保存"
	settingsPageSavingText      = "保存中…"
	settingsPageOverriddenText  = "已覆盖"
	settingsPageResetText       = "恢复默认"
	settingsPageKeyUnsetText    = "未配置密钥。"
	settingsPageKeySetText      = "已配置密钥。"
)

// settingsPageCopy localizes one page's static copy through the package that
// owns the page, so an ambiguous word resolves to that page's English: 终端 is
// Shell on ui-settings-shell and Terminal elsewhere.
func settingsPageCopy(c *ui.Context, owner, zh string) string {
	return officialTextFrom(c, owner, zh)
}

// settingsPageHeader draws a plugin page's title and one-liner; the settings
// shell draws neither for a contributed page (SettingsForm.tsx:3-5). The modal
// leaves the title out because its navigation already names the page, as every
// other built-in page does.
func settingsPageHeader(c *ui.Context, owner, title, description string, dialogActive bool) {
	if !dialogActive {
		appText(c, settingsPageCopy(c, owner, title)).FontSize(18).FontWeight(500)
	}
	appText(c, settingsPageCopy(c, owner, description)).FontSize(13).FixedLineHeight(20).TextColor(c.Theme().TextMuted).FillWidth()
}

// settingsPageNote is the muted 12/1.5 status line the form frame renders for a
// read-only document or a namespace the Host stopped serving
// (SettingsForm.module.css:8-14).
func settingsPageNote(c *ui.Context, owner, text string) {
	appText(c, settingsPageCopy(c, owner, text)).FontSize(12).FixedLineHeight(18).FillWidth().TextColor(c.Theme().TextMuted)
}

// settingsPageForm groups one page's rows the way the shared form does: one
// column with no gap, because every row carries its own 12px vertical padding
// and bottom rule (SettingsForm.module.css:3-6, fields.module.css:3-12).
func settingsPageForm(c *ui.Context, key string, body func()) {
	ui.Column(c.Key("settings-page/" + key)).FillWidth().Children(body)
}

// settingsPageSection is one titled group inside a page. The subagent page
// titles its two groups at 13/600 (SubagentCard.module.css:6-12); the web page
// titles its provider sections at 14/500 (WebSearchCard.module.css:20-26).
func settingsPageSection(c *ui.Context, key, title string, compact bool, body func()) {
	size, weight, line := float32(14), 500, float32(20)
	if compact {
		size, weight, line = 13, 600, 20
	}
	ui.Column(c.Key("settings-page-section/" + key)).FillWidth().Gap(0).Children(func() {
		appText(c, title).FontSize(size).FontWeight(weight).FixedLineHeight(line).FillWidth()
		body()
	})
}

// settingsPageSectionBreak separates two sections. The web page puts 32px
// between its provider sections (WebSearchCard.module.css:16-18); the rows'
// own 12px padding supplies the rest.
func settingsPageSectionBreak(c *ui.Context) {
	ui.Box(c).FillWidth().Height(20).Shrink(0)
}

// settingsPageRow is one SettingsValueField: 12px vertical padding, a 6px gap
// between its label line, control and hint, and the 0.5px rule above every row
// after the first (fields.module.css:3-12,141-152).
func settingsPageRow(c *ui.Context, key string, first bool, body func()) {
	row := ui.Column(c.Key("settings-page-row/"+key)).FillWidth().Padding(12, 0).Gap(6)
	if !first {
		row.BorderWidth(.5, 0, 0, 0).BorderColor(c.Theme().Border)
	}
	row.Children(body)
}

// Both status lines take copy the page wrote in Chinese, so they resolve it
// through the official dictionary before drawing it; a caller that already
// passed localized text keeps it.
func settingsPageHint(c *ui.Context, text string) {
	appText(c, officialText(c, text)).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().TextMuted).FillWidth()
}

func settingsPageInvalid(c *ui.Context, text string) {
	appText(c, officialText(c, text)).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().Danger).FillWidth()
}

// settingsPageHelp is the rules block a field discloses: 12/1.6 secondary text
// under the field (fields.module.css:73-86). The official control hides it
// behind an information button; a native page shows it beneath the field.
func settingsPageHelp(c *ui.Context, label string, lines ...string) {
	ui.Column(c).FillWidth().Padding(10, 0, 0, 0).Gap(4).Children(func() {
		if label != "" {
			appText(c, officialText(c, label)).FontSize(11).FixedLineHeight(17).TextColor(c.Theme().TextMuted).FillWidth()
		}
		for _, line := range lines {
			appText(c, officialText(c, line)).FontSize(12).FixedLineHeight(19).TextColor(labelSecondary).FillWidth()
		}
	})
}

// settingsPageRowHead draws a field's label line and, while the user layer or a
// staged edit carries the field, the 已覆盖 tag with its 恢复默认 control
// (fields.tsx:64-94, fields.module.css:14-40,88-103, Tag.module.css:4-14,26-29).
func (a *desktop) settingsPageRowHead(c *ui.Context, entry settingsNamespaceView, owner, key, label string, disabled bool) {
	overridden := a.settingsFieldOverridden(entry, key)
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		appText(c, label).FontSize(13).FontWeight(500).FixedLineHeight(20).Grow(1).MinWidth(0)
		if !overridden {
			return
		}
		resetLabel := settingsPageCopy(c, owner, settingsPageResetText)
		appText(c, settingsPageCopy(c, owner, settingsPageOverriddenText)).FontSize(11).FontWeight(500).
			FixedLineHeight(17).Padding(1, 8).Radius(999).Shrink(0).
			Background(surfaceSelector(c.Theme().Dark)).TextColor(labelSecondary)
		reset := ui.ButtonBase(c).Height(18).Padding(0).Shrink(0).Label(resetLabel).
			Cursor(ui.CursorPointer).Disabled(disabled)
		reset.Children(func() {
			appText(c, resetLabel).FontSize(12).FixedLineHeight(18).TextColor(labelSecondary)
		})
		if reset.Clicked() {
			a.resetSettingPath(entry, []string{key})
		}
	})
}

// settingsFieldOverridden reports whether saving would leave a user-layer entry
// for one field. Presence in the user layer, or a staged edit that sets a value,
// is what marks a field overridden — an override equal to the composed default
// is still an override (form-model.ts:10-13,253-268,385-388).
func (a *desktop) settingsFieldOverridden(entry settingsNamespaceView, key string) bool {
	if op, ok := a.settings.edits[entry.NS][settingsPathKey(entry.NS, []string{key})]; ok {
		return op.Op == "set"
	}
	var user map[string]any
	_ = json.Unmarshal(entry.User, &user)
	_, stored := user[key]
	return stored
}

// settingsPageDraft is the page's editable view of one namespace: the effective
// value the describe call published, seeded once so a page never writes a
// document that dropped the fields it did not touch (official_settings.go's
// settingsNamespaceForm seeds its draft the same way).
func (a *desktop) settingsPageDraft(entry settingsNamespaceView) map[string]any {
	if a.settings.drafts == nil {
		a.settings.drafts = map[string]map[string]any{}
	}
	if a.settings.edits == nil {
		a.settings.edits = map[string]map[string]settingsPathOp{}
	}
	if a.settings.drafts[entry.NS] == nil {
		var value map[string]any
		_ = json.Unmarshal(entry.Value, &value)
		if value == nil {
			value = map[string]any{}
		}
		a.settings.drafts[entry.NS] = value
	}
	return a.settings.drafts[entry.NS]
}

// settingsPageValue is the effective value of one field: the user layer over the
// composition layer over the schema default (form-model.ts:10-13).
func (a *desktop) settingsPageValue(entry settingsNamespaceView, key string) any {
	if value, ok := a.settingsPageDraft(entry)[key]; ok && value != nil {
		return value
	}
	schema := settingsOrderedSchema(entry.Schema)
	root := settingsSchemaRoot(schema)
	if root == nil || root["type"] != "object" {
		return nil
	}
	node := settingsSchemaNode(settingsSchemaRefs(schema), settingsMap(root["dict"])[key])
	if node == nil {
		return nil
	}
	return settingsMeta(node)["default"]
}

// settingsPageValueText renders a stored number or string as draft text, and an
// absent value as the empty draft (form-model.ts:156-169,177-186).
func settingsPageValueText(value any) string {
	switch typed := value.(type) {
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case json.Number:
		return typed.String()
	case string:
		return typed
	case nil:
		return ""
	default:
		return ""
	}
}

func settingsPageString(value any) string {
	text, _ := value.(string)
	return text
}

// settingsPageStageClear stages the clear a reset writes: an unset op only while
// the user layer carries the field, so clearing a field the deployment owns
// stages nothing (form-model.ts:341-344).
func (a *desktop) settingsPageStageClear(entry settingsNamespaceView, key string) {
	ns, path := entry.NS, []string{key}
	delete(a.settings.edits[ns], settingsPathKey(ns, path))
	var user map[string]any
	_ = json.Unmarshal(entry.User, &user)
	if _, stored := user[key]; !stored {
		return
	}
	if a.settings.edits[ns] == nil {
		a.settings.edits[ns] = map[string]settingsPathOp{}
	}
	a.settings.edits[ns][settingsPathKey(ns, path)] = settingsPathOp{Op: "unset", Path: path}
}

// settingsPageNoBound marks a numeric row with no lower or upper bound: the
// terminal page accepts any number and only refuses text that is not one
// (ui-settings-shell/src/client/locales.ts:45).
func settingsPageNoBound() float64 { return math.NaN() }

// settingsPageNumberRow is one numeric SettingsValueField. A draft that is not a
// number the field accepts blocks the save and shows the field's invalid copy;
// an empty draft saved means reset (fields.tsx:42-115;
// ui-settings-shell/src/client/locales.ts:45; README.zh.md:28「清空字段并保存等于重置」).
func (a *desktop) settingsPageNumberRow(c *ui.Context, entry settingsNamespaceView, owner, key, label, hint, invalid string, minimum, maximum float64, integer, first bool) {
	a.settingsPageNumberRowWith(c, entry, owner, key, label, hint, invalid, minimum, maximum, integer, first, nil)
}

// settingsPageNumberRowWith is settingsPageNumberRow with one more block inside
// the row, for a field whose rules sit behind the official information button
// (SubagentLimitsFields.tsx:24-52).
func (a *desktop) settingsPageNumberRowWith(c *ui.Context, entry settingsNamespaceView, owner, key, label, hint, invalid string, minimum, maximum float64, integer, first bool, extra func()) {
	ns, path := entry.NS, []string{key}
	label = officialText(c, label)
	disabled := !a.settings.writable || a.settings.saving[ns]
	text := a.settingFieldText(ns, path, settingsPageValueText(a.settingsPageValue(entry, key)))
	settingsPageRow(c, key, first, func() {
		a.settingsPageRowHead(c, entry, owner, key, label, disabled)
		input := ui.TextInput(c, &text).Label(label).FillWidth().Height(34).Disabled(disabled)
		if input.Changed() {
			a.rememberSettingText(ns, path, text)
			a.settingsPageStageNumber(entry, key, text, minimum, maximum, integer, invalid)
		}
		if message := a.settings.fieldErrors[settingsPathKey(ns, path)]; message != "" {
			settingsPageInvalid(c, message)
			return
		}
		if hint != "" {
			settingsPageHint(c, hint)
		}
		if extra != nil {
			extra()
		}
	})
}

// settingsPageStageNumber stages one numeric draft, or the invalid message that
// blocks the save while the draft is not a value the field accepts.
func (a *desktop) settingsPageStageNumber(entry settingsNamespaceView, key, text string, minimum, maximum float64, integer bool, invalid string) {
	ns, path := entry.NS, []string{key}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		a.setSettingsFieldError(ns, path, "")
		a.settingsPageStageClear(entry, key)
		return
	}
	number, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) ||
		integer && math.Trunc(number) != number ||
		!math.IsNaN(minimum) && number < minimum ||
		!math.IsNaN(maximum) && number > maximum {
		a.setSettingsFieldError(ns, path, invalid)
		return
	}
	a.setSettingsFieldError(ns, path, "")
	if settingsPageValueText(number) == settingsPageValueText(a.settingsPageValue(entry, key)) {
		// Typing the effective value stages no write (form-model.ts:345).
		delete(a.settings.edits[ns], settingsPathKey(ns, path))
		return
	}
	a.stageSettingPath(ns, path, number)
}

// settingsPageTextRow is one free-text SettingsValueField. Emptying the control
// and saving is the same gesture as resetting it (form-model.ts:171-186).
func (a *desktop) settingsPageTextRow(c *ui.Context, entry settingsNamespaceView, owner, key, label, hint string, first bool) {
	ns, path := entry.NS, []string{key}
	label = officialText(c, label)
	disabled := !a.settings.writable || a.settings.saving[ns]
	text := a.settingFieldText(ns, path, settingsPageValueText(a.settingsPageValue(entry, key)))
	settingsPageRow(c, key, first, func() {
		a.settingsPageRowHead(c, entry, owner, key, label, disabled)
		input := ui.TextInput(c, &text).Label(label).FillWidth().Height(34).Disabled(disabled)
		if input.Changed() {
			a.rememberSettingText(ns, path, text)
			trimmed := strings.TrimSpace(text)
			if trimmed == "" {
				a.setSettingsFieldError(ns, path, "")
				a.settingsPageStageClear(entry, key)
			} else if trimmed != settingsPageValueText(a.settingsPageValue(entry, key)) {
				a.setSettingsFieldError(ns, path, "")
				a.stageSettingPath(ns, path, trimmed)
			} else {
				a.setSettingsFieldError(ns, path, "")
				delete(a.settings.edits[ns], settingsPathKey(ns, path))
			}
		}
		if hint != "" {
			settingsPageHint(c, hint)
		}
	})
}

// settingsPageSecretRow is the write-only credential control: the value never
// rides a response, so the control starts blank and a blank draft writes
// nothing (fields.tsx:117-150).
func (a *desktop) settingsPageSecretRow(c *ui.Context, entry settingsNamespaceView, owner, key, label, hint string, first bool) {
	ns, path := entry.NS, []string{key}
	label = officialText(c, label)
	configured := settingsSecretSet(entry.Secrets, path)
	disabled := !a.settings.writable || a.settings.saving[ns]
	text := a.settingFieldText(ns, path, "")
	settingsPageRow(c, key, first, func() {
		state := settingsPageCopy(c, owner, settingsPageKeyUnsetText)
		if configured {
			state = settingsPageCopy(c, owner, settingsPageKeySetText)
		}
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			appText(c, label).FontSize(13).FontWeight(500).FixedLineHeight(20).Grow(1).MinWidth(0)
			appText(c, state).FontSize(11).FixedLineHeight(17).Padding(1, 8).Radius(999).Shrink(0).
				Background(surfaceSelector(c.Theme().Dark)).TextColor(labelSecondary)
		})
		input := ui.TextInput(c, &text).Password().Label(label).FillWidth().Height(34).
			Placeholder(officialText(c, "请输入 API 密钥；留空则保持已存储的密钥。")).Disabled(disabled)
		if input.Changed() {
			a.rememberSettingText(ns, path, text)
			if strings.TrimSpace(text) == "" {
				delete(a.settings.edits[ns], settingsPathKey(ns, path))
			} else {
				a.stageSettingPath(ns, path, text)
			}
		}
		if hint != "" {
			settingsPageHint(c, hint)
		}
	})
}

// settingsPageSwitchRow is one switch row bound to a boolean field; the switch
// stages its value and the page's save writes it
// (SubagentModelSelectionFields.tsx:63-76).
func (a *desktop) settingsPageSwitchRow(c *ui.Context, entry settingsNamespaceView, key, label, hint string, first bool) bool {
	ns, path := entry.NS, []string{key}
	label = officialText(c, label)
	on, _ := a.settingsPageValue(entry, key).(bool)
	disabled := !a.settings.writable || a.settings.saving[ns]
	settingsPageRow(c, key, first, func() {
		ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
				appText(c, label).FontSize(13).FontWeight(500).FixedLineHeight(20).FillWidth()
				if hint != "" {
					settingsPageHint(c, hint)
				}
			})
			toggle := ui.Switch(c, &on).Label(label).Disabled(disabled)
			if toggle.Changed() {
				a.stageSettingPath(ns, path, on)
			}
		})
	})
	return on
}

// settingsPageChoice is one entry of a settings dropdown.
type settingsPageChoice struct {
	Value string
	Label string
}

// settingsPageChoiceRow is one dropdown row. Selecting the entry the deployment
// composes clears the stored override instead of writing a copy
// (web-search-card-controller.ts:601-612).
func (a *desktop) settingsPageChoiceRow(c *ui.Context, entry settingsNamespaceView, key, label, hint string, choices []settingsPageChoice, first bool) string {
	ns := entry.NS
	label = officialText(c, label)
	selected := settingsPageString(a.settingsPageValue(entry, key))
	labels := make([]string, 0, len(choices))
	shown := ""
	for _, choice := range choices {
		labels = append(labels, choice.Label)
		if choice.Value == selected {
			shown = choice.Label
		}
	}
	if shown == "" && len(choices) > 0 {
		shown = choices[0].Label
	}
	disabled := !a.settings.writable || a.settings.saving[ns]
	settingsPageRow(c, key, first, func() {
		if len(choices) == 0 {
			appText(c, label).FontSize(13).FontWeight(500).FixedLineHeight(20).FillWidth()
			return
		}
		selector := ui.Select(c, &shown, labels).Label(label).FillWidth().Height(34).Disabled(disabled)
		if selector.Changed() {
			for _, choice := range choices {
				if choice.Label == shown {
					a.settingsPageStageChoice(entry, key, choice.Value)
					break
				}
			}
		}
		if hint != "" {
			settingsPageHint(c, hint)
		}
	})
	return selected
}

// settingsPageStageChoice stages one dropdown choice, clearing the field when the
// choice is automatic (the empty id) or equal to the composed value.
func (a *desktop) settingsPageStageChoice(entry settingsNamespaceView, key, value string) {
	a.settingsPageStageChoiceDefault(entry, key, value, "")
}

// settingsPageStageChoiceDefault is settingsPageStageChoice for a field whose
// composition layer means something else when absent: billing reads as `auto`
// when the deployment composes no billing (web-search-card-controller.ts:620-625).
func (a *desktop) settingsPageStageChoiceDefault(entry settingsNamespaceView, key, value, composedDefault string) {
	ns, path := entry.NS, []string{key}
	var base map[string]any
	_ = json.Unmarshal(entry.Base, &base)
	composed, _ := base[key].(string)
	if composed == "" {
		composed = composedDefault
	}
	if value == "" || value == composed {
		a.settingsPageStageClear(entry, key)
		if a.settings.drafts[ns] == nil {
			a.settings.drafts[ns] = map[string]any{}
		}
		if composed == "" {
			delete(a.settings.drafts[ns], key)
		} else {
			a.settings.drafts[ns][key] = composed
		}
		delete(a.settings.fieldTexts, settingsPathKey(ns, path))
		return
	}
	a.stageSettingPath(ns, path, value)
}

// settingsPageFooter is the shared SettingsForm footer: the copy for a save the
// Host did not accept beside one save, disabled until something is staged and
// while a save crosses the wire (SettingsForm.tsx:56-72,
// SettingsForm.module.css:16-52).
func (a *desktop) settingsPageFooter(c *ui.Context, owner string, blocked bool, entries ...settingsNamespaceView) {
	dirty, saving, invalid, failed := false, false, blocked, false
	for _, entry := range entries {
		if len(a.settings.edits[entry.NS]) > 0 {
			dirty = true
		}
		if a.settings.saving[entry.NS] {
			saving = true
		}
		if a.settingsFieldsInvalid(entry.NS) {
			invalid = true
		}
		if a.settings.saveFailed[entry.NS] {
			failed = true
		}
	}
	ui.Row(c).FillWidth().Padding(16, 0, 0, 0).Gap(8).AlignItems(ui.Center).Children(func() {
		if failed {
			appText(c, settingsPageCopy(c, owner, settingsPageSaveFailedText)).FontSize(12).FixedLineHeight(18).
				TextColor(c.Theme().Danger).Grow(1).MinWidth(0).MaxLines(2)
		} else {
			ui.Spacer(c)
		}
		label := settingsPageCopy(c, owner, settingsPageSaveText)
		if saving {
			label = settingsPageCopy(c, owner, settingsPageSavingText)
		}
		if ui.PrimaryButton(c, label).Height(32).Disabled(!dirty || invalid || saving).Clicked() {
			for _, entry := range entries {
				if len(a.settings.edits[entry.NS]) > 0 {
					a.commitSettingsNamespace(entry)
				}
			}
		}
	})
}
