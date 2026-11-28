package app

import (
	"fmt"
	"strings"

	"dsh-mygo/internal/plugins/nativeplugin"
	"github.com/egoist/mygo/ui"
)

// official_plugins_native.go draws the 「原生插件」 block of the plugin
// management page: one card per plugin the native runtime loaded and one per
// plugin that did not load. The cards use the installed-plugin card language
// (title row, tag chips, a chevron that expands the details), so the section
// reads as part of the page rather than a debug dump.
//
// What a card reports is the contract the runtime exposes: the plugin name, the
// slots it declares, its load state, Problems() and MissingIcons(); expanding it
// shows every problem's code, location and message.

// nativePluginsGroup draws the whole section. It is a no-op until the launch
// has run (a frame in a test that never started plugins shows nothing rather
// than an empty heading).
func (a *desktop) nativePluginsGroup(c *ui.Context) {
	state := &a.nativePlugins
	if !state.Started && !state.Loaded {
		return
	}
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			appText(c, officialText(c, "原生插件")).FontSize(14).FontWeight(500).FixedLineHeight(22).Grow(1)
			if state.Loading {
				pluginTag(c, "读取中")
			} else {
				pluginTag(c, fmt.Sprintf("已加载 %d", len(state.Runtimes)))
				if len(state.Failures) > 0 {
					pluginTag(c, fmt.Sprintf("加载失败 %d", len(state.Failures)))
				}
			}
		})
		if state.Dir != "" {
			small(c, "读取自 "+state.Dir).FontSize(11).SingleLine()
		}
		if state.Loading {
			small(c, officialText(c, "正在读取原生插件…")).FontSize(13)
			return
		}
		if state.Error != "" {
			appText(c, state.Error).FontSize(12).TextColor(c.Theme().Danger).FillWidth().Selectable()
		}
		if len(state.Runtimes) == 0 && len(state.Failures) == 0 {
			small(c, officialText(c, "还没有安装原生插件。把 plugin.ir.json 和 logic.js 放进上面这个目录即可。")).FontSize(13)
		}
		for _, runtime := range state.Runtimes {
			a.nativePluginCard(c, runtime)
		}
		for _, failure := range state.Failures {
			a.nativePluginFailureCard(c, failure)
		}
		sidebar, conversation, tool, root := nativeSlotCounts()
		if sidebar+conversation+tool+root > 0 {
			small(c, fmt.Sprintf("本版本不渲染 sidebar / conversation / tool 槽位，已登记：sidebar %d · conversation %d · tool %d · root %d",
				sidebar, conversation, tool, root)).FontSize(11).FillWidth()
		}
	})
}

// nativePluginCard is one loaded plugin. The card body is the expander, so the
// error details are reachable without hunting for a small target; the reload
// control is a sibling button, so pressing it reloads the directory without
// toggling the card.
func (a *desktop) nativePluginCard(c *ui.Context, runtime *nativeplugin.Runtime) {
	state := &a.nativePlugins
	if state.Expanded == nil {
		state.Expanded = map[string]bool{}
	}
	name := runtime.PluginName()
	if name == "" {
		name = "未命名原生插件"
	}
	slots := runtime.SlotNames()
	problems := runtime.Problems()
	missing := runtime.MissingIcons()
	title := nativePluginDisplayTitle(runtime)
	key := "runtime:" + name
	open := state.Expanded[key]
	reloadError := state.ReloadErrors[runtime]
	ui.Column(c).FillWidth().Radius(12).Border(.5, c.Theme().Border).Background(c.Theme().SurfaceHover).Children(func() {
		ui.Row(c).FillWidth().Padding(12).Gap(8).AlignItems(ui.Start).Children(func() {
			button := ui.ButtonBase(c).Column().Justify(ui.Start).AlignItems(ui.Start).Grow(1).MinWidth(0).Gap(6).
				Label(nativePluginCardLabel(name, true)).Cursor(ui.CursorPointer)
			button.Children(func() {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					appText(c, title).FontSize(13).FontWeight(500).SingleLine().Grow(1).MinWidth(0)
					pluginTag(c, nativePluginStateLabel(true))
					if len(problems) > 0 {
						pluginTag(c, fmt.Sprintf("错误 %d", len(problems)))
					}
					if len(missing) > 0 {
						pluginTag(c, fmt.Sprintf("缺图标 %d", len(missing)))
					}
					glyph(c, nativePluginChevron(open), 12)
				})
				if len(slots) > 0 {
					small(c, "槽位 "+strings.Join(slots, " · ")).FontSize(11).SingleLine()
				} else {
					small(c, officialText(c, "槽位 无（插件自有页面）")).FontSize(11)
				}
				small(c, "引擎 "+runtime.EngineName()).FontSize(11).SingleLine()
			})
			if button.Clicked() {
				state.Expanded[key] = !open
			}
			a.nativePluginReloadButton(c, runtime)
		})
		if reloadError != "" {
			ui.Column(c).FillWidth().Padding(0, 12, 12, 12).Children(func() {
				appText(c, "重新加载失败："+reloadError).FontSize(12).FixedLineHeight(18).FillWidth().MaxLines(2).
					TextColor(c.Theme().Danger)
			})
		}
		if open {
			a.nativePluginDetails(c, problems, missing, runtime.Partials())
		}
	})
}

// nativePluginDisplayTitle is the name a loaded plugin's card shows. It reads
// the same SlotContribution.Title the settings navigation uses, so card and
// navigation never disagree (`settings-session-log`, `action-cards`). A plugin
// without slots falls back to the same package-tail rule.
func nativePluginDisplayTitle(runtime *nativeplugin.Runtime) string {
	for _, contribution := range runtime.Slots() {
		if title := strings.TrimSpace(contribution.Title()); title != "" {
			return title
		}
	}
	return nativePluginTitle(runtime.PluginName())
}

// nativePluginReloadButton re-reads one plugin's directory through the
// runtime's Reload. It sits beside the expander so a click reloads rather than
// expands; the card is rebuilt from the new document on the next frame. While a
// reload is in flight the control is disabled and says so, so a second press
// cannot start the same reload twice.
func (a *desktop) nativePluginReloadButton(c *ui.Context, runtime *nativeplugin.Runtime) {
	title := nativePluginDisplayTitle(runtime)
	reloading := a.nativePlugins.Reloading[runtime]
	label, text := nativePluginReloadLabel(title), "重新加载"
	if reloading {
		label, text = "重新加载中… "+title, "重新加载中…"
	}
	button := ui.ButtonBase(c).Height(26).Padding(0, 10).Radius(8).Shrink(0).Border(.5, c.Theme().Border).
		Label(label).Tooltip("重新读取 " + runtime.PluginName()).Cursor(ui.CursorPointer).Disabled(reloading)
	if button.Hovered() && !reloading {
		button.Background(c.Theme().Surface)
	}
	button.Children(func() { small(c, text).FontSize(11) })
	if button.Clicked() {
		a.reloadNativePlugin(runtime)
	}
}

// nativePluginReloadLabel is the reload control's accessible name: it names
// the plugin so a test (and a screen reader) know which card it reloads.
func nativePluginReloadLabel(title string) string {
	return "重新加载 " + title
}

// nativePluginFailureCard is one plugin that did not load. It reports the
// failure the loader returned, and expanding it shows the whole error.
func (a *desktop) nativePluginFailureCard(c *ui.Context, failure nativeplugin.LoadFailure) {
	state := &a.nativePlugins
	if state.Expanded == nil {
		state.Expanded = map[string]bool{}
	}
	name := failure.Plugin
	if name == "" {
		name = nativePluginBaseName(failure.Dir)
	}
	if name == "" {
		name = "未命名原生插件"
	}
	key := "failure:" + failure.Dir + ":" + name
	open := state.Expanded[key]
	message := ""
	if failure.Err != nil {
		message = failure.Err.Error()
	}
	ui.Column(c).FillWidth().Radius(12).Border(.5, c.Theme().Border).Background(c.Theme().SurfaceHover).Children(func() {
		button := ui.ButtonBase(c).Column().Justify(ui.Start).AlignItems(ui.Start).FillWidth().Padding(12).Gap(6).
			Label(nativePluginCardLabel(name, false)).Cursor(ui.CursorPointer)
		button.Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				appText(c, nativePluginTitle(name)).FontSize(13).FontWeight(500).SingleLine().Grow(1).MinWidth(0)
				pluginTag(c, nativePluginStateLabel(false))
				glyph(c, nativePluginChevron(open), 12)
			})
			if message != "" {
				appText(c, message).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().Danger).FillWidth().MaxLines(2)
			}
		})
		if button.Clicked() {
			state.Expanded[key] = !open
		}
		if open {
			ui.Column(c).FillWidth().Padding(0, 12, 12, 12).Gap(8).Children(func() {
				if failure.Dir != "" {
					ui.Column(c).FillWidth().Gap(2).Children(func() {
						small(c, officialText(c, "目录")).FontSize(11)
						appText(c, failure.Dir).FontSize(12).FixedLineHeight(18).FillWidth().Selectable()
					})
				}
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					small(c, officialText(c, "错误")).FontSize(11)
					appText(c, message).FontSize(12).FixedLineHeight(18).FillWidth().Selectable().TextColor(c.Theme().Danger)
				})
			})
		}
	})
}

// nativePluginDetails is the expanded body: every runtime problem, then the
// artwork the resolver could not serve, then the partially implemented
// components the plugin used.
func (a *desktop) nativePluginDetails(c *ui.Context, problems []nativeplugin.Problem, missing, partials []string) {
	ui.Column(c).FillWidth().Padding(0, 12, 12, 12).Gap(8).Children(func() {
		if len(problems) == 0 && len(missing) == 0 && len(partials) == 0 {
			small(c, officialText(c, "没有报告问题。")).FontSize(12)
			return
		}
		for _, problem := range problems {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				small(c, strings.TrimSpace(problem.Code+" "+problem.Where)).FontSize(11)
				appText(c, problem.Message).FontSize(12).FixedLineHeight(18).FillWidth().Selectable().TextColor(c.Theme().Danger)
			})
		}
		if len(missing) > 0 {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				small(c, fmt.Sprintf("缺失图标 %d", len(missing))).FontSize(11)
				appText(c, strings.Join(missing, " · ")).FontSize(12).FixedLineHeight(18).FillWidth().Selectable().TextColor(c.Theme().Warning)
			})
		}
		if len(partials) > 0 {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				small(c, officialText(c, "部分实现的组件")).FontSize(11)
				appText(c, strings.Join(partials, " · ")).FontSize(12).FixedLineHeight(18).FillWidth().Selectable()
			})
		}
	})
}

// nativePluginStateLabel is the load status a card shows.
func nativePluginStateLabel(loaded bool) string {
	if loaded {
		return "已加载"
	}
	return "加载失败"
}

// nativePluginChevron is the expander glyph for a card's current state.
func nativePluginChevron(open bool) string {
	if open {
		return "chevron-up"
	}
	return "chevron-down"
}

// nativePluginCardLabel is one plugin card's label, which is also its
// accessibility name, so the page and a test name the same card.
func nativePluginCardLabel(name string, loaded bool) string {
	return "原生插件 " + nativePluginTitle(name) + ", " + nativePluginStateLabel(loaded)
}

// nativePluginTitle is the plugin's short display name from the runtime's own
// naming rule (package tail without the official `dsh-client-ui-` prefix), used
// where only a package name is at hand: a load failure or a plugin with no slots.
func nativePluginTitle(name string) string {
	if strings.TrimSpace(name) == "" {
		return name
	}
	return nativeplugin.SlotTitle(name, "")
}

// nativePluginBaseName is the last path element of a plugin directory.
func nativePluginBaseName(dir string) string {
	dir = strings.TrimRight(strings.ReplaceAll(dir, "\\", "/"), "/")
	if index := strings.LastIndexByte(dir, '/'); index >= 0 {
		return dir[index+1:]
	}
	return dir
}
