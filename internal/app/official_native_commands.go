package app

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"dsh-mygo/internal/plugins/kernel/slots"
	"dsh-mygo/internal/plugins/nativeplugin"
	"dsh-mygo/internal/ui/commandui"
	"github.com/egoist/mygo/ui"
)

const nativeCommandPrefix = "native-command:"

type nativeCommandCandidate struct {
	runtime *nativeplugin.Runtime
	command commandui.Candidate
}

func (a *desktop) nativeCommandCandidates() []nativeCommandCandidate {
	if a.sessionID == "" {
		return nil
	}
	var result []nativeCommandCandidate
	for _, runtime := range a.nativePlugins.Runtimes {
		commands, err := runtime.Commands()
		if err != nil {
			continue
		}
		for _, command := range commands {
			spec := command.UI
			if command.Host {
				spec = command.Decoration
			}
			if spec.Action != nil || spec.PopupSelect != nil {
				result = append(result, nativeCommandCandidate{runtime, command})
			}
		}
	}
	return result
}
func (a *desktop) activateNativeCommand(candidate nativeCommandCandidate, sessionID string, segment map[string]any) {
	if sessionID == "" || a.sessionID != sessionID {
		return
	}
	for _, runtime := range a.nativePlugins.Runtimes {
		_ = runtime.DismissOtherCommandPopups(sessionID)
		_ = runtime.CommandPopupInput(sessionID, "dismiss")
	}
	if err := candidate.runtime.ActivateCommand(candidate.command.Name, sessionID, segment); err != nil {
		a.notice = err.Error()
	}
}
func (a *desktop) nativeCommandPaletteItems() []slots.Command {
	candidates := a.nativeCommandCandidates()
	items := make([]slots.Command, 0, len(candidates))
	sessionID := a.sessionID
	for _, candidate := range candidates {
		candidate := candidate
		command := candidate.command
		items = append(items, slots.Command{ID: nativeCommandPrefix + candidate.runtime.PluginName() + ":" + command.Name, Label: command.Label, Shortcut: "/" + command.Name, Keywords: []string{command.Name, command.Description}, Run: func() { a.activateNativeCommand(candidate, sessionID, map[string]any{"via": "palette"}) }})
	}
	return items
}
func (a *desktop) mergeNativeSlashCommands(items []triggerItem, query string) []triggerItem {
	for _, candidate := range a.nativeCommandCandidates() {
		candidate := candidate
		command := candidate.command
		// A client UI decoration replaces the host's default run/claim row.
		for i := 0; i < len(items); i++ {
			if items[i].command == command.Name {
				items = append(items[:i], items[i+1:]...)
				i--
			}
		}
		if query != "" {
			if _, ok := searchScore(triggerSearchKeys{fuzzy: []string{command.Name, command.Label}, substring: []string{command.Description}}, query); !ok {
				continue
			}
		}
		sessionID := a.sessionID
		section := sectionNone
		if query == "" {
			section = sectionCommands
		}
		items = append(items, triggerItem{name: command.Label, alias: "/" + command.Name, description: command.Description, icon: command.Icon, command: command.Name, section: section, activate: func(segment map[string]any) { a.activateNativeCommand(candidate, sessionID, segment) }})
	}
	return items
}
func (a *desktop) nativeCommandSegment(start, end int) map[string]any {
	runes := []rune(a.draft)
	start = max(0, min(start, len(runes)))
	end = max(start, min(end, len(runes)))
	return map[string]any{"via": "menu", "span": map[string]any{"draftRev": int64(a.composerDraftDocument().Version()), "start": len(utf16.Encode(runes[:start])), "end": len(utf16.Encode(runes[:end]))}}
}
func (a *desktop) submitNativeCommandLine() bool {
	token := strings.TrimSpace(a.draft)
	if !strings.HasPrefix(token, "/") || strings.ContainsAny(token, " \t\r\n") {
		return false
	}
	for _, candidate := range a.nativeCommandCandidates() {
		if token == "/"+candidate.command.Name || token == "/"+candidate.command.Label {
			a.activateNativeCommand(candidate, a.sessionID, map[string]any{"via": "enter", "token": token})
			return true
		}
	}
	return false
}

// nativeCommandPopup renders the official controller's current presentation.
// The root overlay calls this even when a plugin has no shell.overlay seat.
func (a *desktop) nativeCommandPopup(c *ui.Context) {
	for _, runtime := range a.nativePlugins.Runtimes {
		_ = runtime.DismissOtherCommandPopups(a.sessionID)
		snapshot, err := runtime.CommandPopup(a.sessionID)
		if err != nil || !snapshot.Open {
			continue
		}
		runtime := runtime
		sessionID := a.sessionID
		act := func(method string, args ...any) {
			if err := runtime.CommandPopupInput(sessionID, method, args...); err != nil {
				a.notice = err.Error()
			}
		}
		open := true
		ui.DialogBase(c.Key("native-command-popup/"+runtime.PluginName()), &open, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, .28))
			width, _ := c.Size()
			panel.Label("/"+snapshot.Command).Column().Width(min(float32(540), max(float32(280), width-32))).Padding(12).Gap(8).Radius(16).Background(c.Theme().Surface).Border(.5, c.Theme().Border)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				appText(c, "/"+snapshot.Command).FontSize(15).FontWeight(500).Grow(1)
				close := ui.ButtonBase(c).Label(officialText(c, "关闭")).Padding(6, 10).Radius(8).Disabled(snapshot.Submitting)
				close.Children(func() { appText(c, "×") })
				if close.Clicked() {
					act("dismiss", map[string]any{"focusComposer": true})
				}
			})
			if panel.OverlayShortcut(ui.Cmd, ui.KeyW) {
				act("dismiss", map[string]any{"focusComposer": true})
			}
			if snapshot.Error != "" {
				appText(c, snapshot.Error).TextColor(c.Theme().Danger).FontSize(13).FillWidth()
			}
			if option := snapshot.Confirming; option != nil {
				confirmation := option.Confirmation
				if confirmation == nil {
					return
				}
				appText(c, confirmation.Title).FontWeight(500).FillWidth()
				appText(c, confirmation.Description).FontSize(13).FillWidth()
				acknowledge := ui.ButtonBase(c).Label(confirmation.AcknowledgeLabel).FillWidth().Padding(8).Radius(8).Disabled(snapshot.Submitting)
				acknowledge.Children(func() {
					mark := "□ "
					if snapshot.Acknowledged {
						mark = "☑ "
					}
					appText(c, mark+confirmation.AcknowledgeLabel).FontSize(13).FillWidth()
				})
				if acknowledge.Clicked() {
					act("acknowledge", !snapshot.Acknowledged)
				}
				ui.Row(c).Gap(8).Children(func() {
					cancel := ui.ButtonBase(c).Label(confirmation.CancelLabel).Padding(8, 12).Disabled(snapshot.Submitting)
					cancel.Children(func() { appText(c, confirmation.CancelLabel) })
					if cancel.Clicked() {
						act("cancelConfirmation")
					}
					confirm := ui.ButtonBase(c).Label(confirmation.ConfirmLabel).Padding(8, 12).Disabled(!snapshot.Acknowledged || snapshot.Submitting)
					confirm.Children(func() { appText(c, confirmation.ConfirmLabel) })
					if confirm.Clicked() {
						act("confirm")
					}
				})
				return
			}
			if snapshot.Status == "pending" {
				appText(c, officialText(c, "加载中…")).FontSize(13)
				return
			}
			if snapshot.Status == "failed" {
				retry := ui.ButtonBase(c).Label(officialText(c, "重试")).Padding(8, 12)
				retry.Children(func() { appText(c, officialText(c, "重试")) })
				if retry.Clicked() {
					act("retry")
				}
				return
			}
			placeholder, empty, noResults := "搜索…", "暂无可选项", "没有匹配项"
			if officialLanguageID(c.Locale()) == "en" {
				placeholder, empty, noResults = "Search…", "No options available", "No matches"
			}
			if labels := snapshot.SearchLabels; labels != nil {
				placeholder, empty, noResults = labels.Placeholder, labels.Empty, labels.NoResults
			}
			query := snapshot.Search
			input := ui.TextInput(c, &query).AutoFocus().FillWidth().Height(36).Label(placeholder).Placeholder(placeholder).Disabled(snapshot.Submitting)
			if input.Changed() {
				act("setSearch", query)
			}
			if input.Shortcut(0, ui.KeyDown) {
				act("move", 1)
			}
			if input.Shortcut(0, ui.KeyUp) {
				act("move", -1)
			}
			if input.Submitted() {
				act("select", snapshot.Active)
			}
			if len(snapshot.Options) == 0 {
				text := empty
				if query != "" {
					text = noResults
				}
				appText(c, text).FontSize(13).Padding(8)
				return
			}
			ui.Scroll(c).FillWidth().MaxHeight(360).Children(func() {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					group := ""
					for index, option := range snapshot.Options {
						if option.Group != nil && option.Group.Name != group {
							group = option.Group.Name
							appText(c, option.Group.Label).FontSize(11).TextColor(c.Theme().TextMuted).Padding(6, 8)
						}
						row := ui.ButtonBase(c.Key(fmt.Sprint(index))).Label(option.Label).Row().FillWidth().MinHeight(38).Padding(6, 10).Gap(8).Radius(10).Disabled(snapshot.Submitting)
						if index == snapshot.Active {
							row.Background(c.Theme().SurfaceHover)
						}
						row.Children(func() {
							ui.Column(c).Grow(1).MinWidth(0).Children(func() {
								appText(c, option.Label).FontSize(13).SingleLine()
								if option.Detail != "" {
									appText(c, option.Detail).FontSize(12).TextColor(c.Theme().TextMuted).SingleLine()
								}
							})
							if option.Badge != "" {
								small(c, option.Badge).FontSize(11)
							}
							if option.Active {
								appText(c, "✓")
							}
						})
						if row.Clicked() {
							act("select", index)
						}
					}
				})
			})
		})
		if !open {
			act("dismiss", map[string]any{"focusComposer": true})
		}
	}
}
