package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// ui-settings-subagent owns the 子智能体 page: the delegation limits over the
// `subagent` namespace and the models Agents may choose over
// `subagent-model-selection-settings`, on one page with one save
// (ui-settings-subagent/src/client/index.ts:43-92, README.zh.md:12,28,32).
const (
	settingsSubagentLocale     = "dsh-client-ui-settings-subagent"
	settingsSubagentLimitsNS   = "subagent"
	settingsSubagentModelsNS   = "subagent-model-selection-settings"
	settingsSubagentRoutesKey  = "allowedModels"
	settingsSubagentEnabledKey = "enabled"
)

// settingsSubagentPage is the 子智能体 settings page: 运行限制 (最大递归深度 and
// 子智能体并行数量上限, each with its rules) and 模型选择 (the permission switch
// and the exact adapter routes it authorizes).
func (a *desktop) settingsSubagentPage(c *ui.Context) {
	settingsPageHeader(c, settingsSubagentLocale, "子智能体", "设置子智能体的递归层级、数量和模型。", a.settings.dialogActive)
	if !a.settingsLoadState(c) {
		return
	}
	limits, hasLimits := a.settingsNamespace(settingsSubagentLimitsNS)
	models, hasModels := a.settingsNamespace(settingsSubagentModelsNS)
	settingsPageForm(c, "subagent", func() {
		if !hasLimits && !hasModels {
			settingsPageNote(c, settingsSubagentLocale, settingsPageUnavailableText)
			return
		}
		if !a.settings.writable {
			settingsPageNote(c, settingsSubagentLocale, settingsPageReadOnlyText)
		}
		var entries []settingsNamespaceView
		if hasLimits {
			entries = append(entries, limits)
			settingsPageSection(c, "subagent-limits", settingsPageCopy(c, settingsSubagentLocale, "运行限制"), true, func() {
				// SubagentLimitsFields.module.css:1-5 puts the two limits side by
				// side, stacking them on a narrow page.
				ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Start).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Children(func() {
						a.settingsPageNumberRowWith(c, limits, settingsSubagentLocale, "maxDepth",
							"最大递归深度", "", "请输入不小于 0 的整数。", 0, settingsPageNoBound(), true, true,
							func() {
								settingsPageHelp(c, "最大递归深度说明",
									"限制 Agent 创建子智能体的递归层级。",
									"0 · "+officialText(c, "禁用子智能体"),
									"1 · "+officialText(c, "仅允许主 Agent 创建子智能体"),
									"如果某个工具单独设置了最大递归深度，以该工具的设置为准。")
							})
					})
					ui.Column(c).Grow(1).MinWidth(0).Children(func() {
						a.settingsPageNumberRowWith(c, limits, settingsSubagentLocale, "maxActiveSubagents",
							"子智能体并行数量上限", "", "请输入不小于 1 的整数。", 1, settingsPageNoBound(), true, true,
							func() {
								settingsPageHelp(c, "子智能体并行数量上限说明",
									"同一主 Agent 下，所有递归层级同时存活的子智能体总数，主 Agent 不计入。达到上限时，新的启动请求会被拒绝。")
							})
					})
				})
			})
		}
		blocked := false
		if hasModels {
			entries = append(entries, models)
			enabled := false
			settingsPageSectionBreak(c)
			settingsPageSection(c, "subagent-models", settingsPageCopy(c, settingsSubagentLocale, "模型选择"), true, func() {
				choice := settingsPageCopy(c, settingsSubagentLocale, "开启后，Agent 可以从下方授权模型中，为每个子智能体选择提供方、模型和推理强度。修改会立即对所有会话生效。")
				if !a.subagentModelsEnabled(models) {
					choice = settingsPageCopy(c, settingsSubagentLocale, "关闭后，子智能体使用配置的默认模型或继承父 Agent 的模型；已选模型会保留。")
				}
				enabled = a.settingsPageSwitchRow(c, models, settingsSubagentEnabledKey,
					settingsPageCopy(c, settingsSubagentLocale, "允许 Agent 为子智能体选择模型"), choice, true)
				if !enabled {
					return
				}
				blocked = a.subagentModelChoices(c, models)
			})
		}
		a.settingsPageFooter(c, settingsSubagentLocale, blocked, entries...)
	})
}

// subagentModelsEnabled reports the staged or effective `enabled` value.
func (a *desktop) subagentModelsEnabled(entry settingsNamespaceView) bool {
	enabled, _ := a.settingsPageValue(entry, settingsSubagentEnabledKey).(bool)
	return enabled
}

// subagentModelChoices renders the adapter routes Agents may choose from, grouped
// by provider, with the stored routes no adapter advertises any more in their own
// group. It reports whether the page blocks saving because the permission is on
// without any authorized model (SubagentModelSelectionFields.tsx:22-127;
// locales.ts:96-99).
func (a *desktop) subagentModelChoices(c *ui.Context, entry settingsNamespaceView) bool {
	a.loadModelCatalog()
	allowed := a.subagentRoutes(entry)
	selected := map[string]bool{}
	for _, route := range allowed {
		selected[route.provider+"\x00"+route.model] = true
	}
	appText(c, settingsPageCopy(c, settingsSubagentLocale, "Agent 可选择的模型")).FontSize(12).
		FixedLineHeight(18).TextColor(labelSecondary).FillWidth()
	if len(a.settings.models.Groups) > 0 {
		// The list sits in the bordered, scrollable fieldset the official page
		// draws (SubagentModelSelectionFields.module.css:63-73).
		ui.Column(c).FillWidth().Padding(10).Gap(6).Radius(12).Border(.5, c.Theme().Border).Children(func() {
			a.subagentModelGroup(c, entry, selected)
		})
	}
	switch {
	case a.settings.modelsLoading:
		settingsPageHint(c, settingsPageCopy(c, settingsSubagentLocale, "正在加载模型…"))
	case a.settings.modelsError != "":
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			appText(c, settingsPageCopy(c, settingsSubagentLocale, "无法加载模型。")).FontSize(12).
				FixedLineHeight(18).TextColor(c.Theme().Danger).Grow(1).MinWidth(0)
			if ui.Button(c, settingsPageCopy(c, settingsSubagentLocale, "重试")).Height(28).Clicked() {
				a.invalidateModelCatalog()
				a.loadModelCatalog()
			}
		})
	case len(a.settings.models.Groups) == 0:
		settingsPageHint(c, settingsPageCopy(c, settingsSubagentLocale, "当前没有模型提供方公布模型。"))
	}
	if len(allowed) == 0 {
		settingsPageInvalid(c, settingsPageCopy(c, settingsSubagentLocale, "保存前请至少选择一个模型。"))
		return true
	}
	return false
}

// subagentModelGroup renders every advertised provider group and then the routes
// the document stores that no adapter advertises
// (SubagentModelSelectionFields.tsx:96-114).
func (a *desktop) subagentModelGroup(c *ui.Context, entry settingsNamespaceView, selected map[string]bool) {
	known := map[string]bool{}
	for _, group := range a.settings.models.Groups {
		appText(c, group.Name).FontSize(11).FontWeight(500).FixedLineHeight(17).
			TextColor(c.Theme().TextMuted).FillWidth()
		for _, model := range group.Models {
			key := group.ID + "\x00" + model.ID
			known[key] = true
			a.subagentModelChoice(c, entry, key, model.Name, group.Name+" · "+group.ID+"/"+model.ID, selected[key])
		}
	}
	var stored []subagentRoute
	for _, route := range a.subagentRoutes(entry) {
		if known[route.provider+"\x00"+route.model] {
			continue
		}
		stored = append(stored, route)
	}
	if len(stored) == 0 {
		return
	}
	appText(c, settingsPageCopy(c, settingsSubagentLocale, "已保存但当前不可用")).FontSize(11).
		FontWeight(500).FixedLineHeight(17).TextColor(c.Theme().TextMuted).FillWidth()
	for _, route := range stored {
		a.subagentModelChoice(c, entry, route.provider+"\x00"+route.model, route.model,
			settingsPageCopy(c, settingsSubagentLocale, "当前不可用")+" · "+route.provider+"/"+route.model, true)
	}
}

// subagentModelChoice is one adapter route's checkbox and its route line
// (SubagentModelSelectionFields.module.css:99-133).
func (a *desktop) subagentModelChoice(c *ui.Context, entry settingsNamespaceView, key, name, route string, checked bool) {
	disabled := !a.settings.writable || a.settings.saving[entry.NS]
	value := checked
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		box := ui.Checkbox(c.Key("subagent-route/"+key), &value, name).Disabled(disabled)
		if box.Changed() {
			parts := strings.Split(key, "\x00")
			if len(parts) == 2 {
				a.stageSubagentRoute(entry, parts[0], parts[1], value)
			}
		}
		appText(c, route).FontSize(11).FixedLineHeight(17).TextColor(c.Theme().TextMuted).Grow(1).MinWidth(0).SingleLine()
	})
}

// subagentRoute is one stored adapter route Agents may choose.
type subagentRoute struct {
	provider string
	model    string
}

// subagentRoutes reads the staged or effective authorized routes.
func (a *desktop) subagentRoutes(entry settingsNamespaceView) []subagentRoute {
	value := a.settingsPageValue(entry, settingsSubagentRoutesKey)
	list, _ := value.([]any)
	routes := make([]subagentRoute, 0, len(list))
	for _, item := range list {
		object, _ := item.(map[string]any)
		provider, _ := object["provider"].(string)
		model, _ := object["model"].(string)
		if provider == "" || model == "" {
			continue
		}
		routes = append(routes, subagentRoute{provider: provider, model: model})
	}
	return routes
}

// stageSubagentRoute adds or removes one exact route from the authorized list,
// keeping every other stored route and its order
// (subagent-model-selection-card-controller.ts:227-236).
func (a *desktop) stageSubagentRoute(entry settingsNamespaceView, provider, model string, allowed bool) {
	ns := entry.NS
	routes := a.subagentRoutes(entry)
	next := make([]any, 0, len(routes)+1)
	found := false
	for _, route := range routes {
		if route.provider == provider && route.model == model {
			found = true
			if !allowed {
				continue
			}
		}
		next = append(next, map[string]any{"provider": route.provider, "model": route.model})
	}
	if allowed && !found {
		next = append(next, map[string]any{"provider": provider, "model": model})
	}
	if len(next) == len(routes) {
		return
	}
	a.stageSettingPath(ns, []string{settingsSubagentRoutesKey}, next)
}
