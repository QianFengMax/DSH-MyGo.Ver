package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"golang.org/x/text/unicode/norm"
)

func (a *desktop) settingsShortcutsRow(c *ui.Context) {
	settingsDesktopRow(c, "general-shortcuts", officialShortcutText(c, "title"), officialShortcutText(c, "description"), func() {
		label := officialShortcutText(c, "view")
		button := ui.ButtonBase(c).Row().Height(36).Padding(0, 14).MinWidth(90).Radius(12).Center().Background(surfaceSelector(c.Theme().Dark)).TextColor(c.Theme().Text).Label(label).Cursor(ui.CursorPointer)
		if button.Hovered() {
			button.Background(c.Theme().SurfaceHover)
		}
		button.Children(func() { appText(c, label).FontSize(14).FixedLineHeight(22).TextColor(c.Theme().Text) })
		if button.Clicked() {
			a.settings.shortcutsOpen = true
			a.settings.shortcutsQuery = ""
			a.closeShortcutEditor()
			a.shortcutState().notice = ""
		}
	})
}

// The reference retains the existing 480x600 card. Editable application actions
// and read-only fixed input operations share the official grouped catalog.
func (a *desktop) settingsShortcutsDialog(c *ui.Context) {
	if !a.settings.shortcutsOpen {
		return
	}
	s := a.shortcutState()
	viewportWidth, viewportHeight := c.Size()
	width := min(float32(480), viewportWidth-32)
	height := min(float32(600), viewportHeight-48)
	open := true
	// Raw recording owns every supported desktop combination, including Tab;
	// do not install pageDialogBase's hard-coded Ctrl+W over the recorder.
	ui.DialogBase(c.Key("shortcut-reference"), &open, func(backdrop, panel ui.Element) {
		panel.Bind(&s.referenceDialog)
		backdrop.Background(ui.RGBA(0, 0, 0, .5))
		panel.Column().Width(width).Height(height).Gap(0).Radius(16).Background(c.Theme().Surface).Border(.5, c.Theme().Border).Label(officialShortcutText(c, "title")).Children(func() {
			ui.Row(c).FillWidth().Padding(18, 20, 8).AlignItems(ui.Center).Gap(8).Children(func() {
				appText(c, officialShortcutText(c, "title")).FontSize(16).FontWeight(500).Grow(1)
				if iconButton(c, "close-outline-regular", officialShortcutText(c, "close")).Clicked() {
					a.closeShortcutReference()
				}
			})
			search := ui.TextInputBase(c.Key("shortcut-search"), &a.settings.shortcutsQuery).Label(officialShortcutText(c, "search")).Placeholder(officialShortcutText(c, "search")).FillWidth().Height(34).Padding(0, 10).Radius(8).Margin(0, 20).Disabled(s.resetAll).AutoFocus()
			if s.focusSearch {
				search.Focus()
				s.focusSearch = false
			}
			search.Changed()
			if s.status != "ready" {
				small(c, a.shortcutFeedback(c, s.readError, nil)).FontSize(12).FixedLineHeight(18).FillWidth().Padding(8, 20).TextColor(c.Theme().TextMuted)
			}
			rows := a.shortcutRows()
			modified := 0
			for _, row := range rows {
				if row.Fixed == nil && row.Modified {
					modified++
				}
			}
			ui.Scroll(c.Key("shortcut-list")).Grow(1).MinHeight(0).FillWidth().Padding(0, 20, 12).Children(func() {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					count := 0
					for _, group := range []string{"application", "input", "menu", "approval"} {
						type match struct {
							row   officialShortcutRow
							score int
						}
						matches := []match{}
						for _, row := range rows {
							if row.Group == group {
								if score := officialShortcutSearch(row, a.settings.shortcutsQuery, s.platform); score >= 0 {
									matches = append(matches, match{row, score})
								}
							}
						}
						sort.SliceStable(matches, func(i, j int) bool { return matches[i].score < matches[j].score })
						if len(matches) == 0 {
							continue
						}
						if group != "application" {
							small(c, officialShortcutText(c, group)).FontSize(12).FixedLineHeight(18).FillWidth().Padding(14, 8, 6).TextColor(c.Theme().TextMuted)
						}
						for _, match := range matches {
							a.shortcutReferenceRow(c, match.row)
							count++
						}
					}
					if count == 0 {
						small(c, officialShortcutText(c, "empty")).FontSize(13).FillWidth().Padding(8, 0)
					}
				})
			})
			ui.Row(c.Key("shortcut-footer")).FillWidth().Padding(10, 20).BorderWidth(.5, 0, 0, 0).BorderColor(c.Theme().Border).Gap(8).AlignItems(ui.Center).Children(func() {
				if officialShortcutAction(c, "shortcut-reset-all", officialShortcutText(c, "reset-all"), s.status != "ready" || modified == 0 || s.resetAll).Clicked() {
					a.closeShortcutEditor()
					s.resetAll = true
					s.resetRevision = s.revision
					s.notice = ""
				}
				ui.Spacer(c).Grow(1)
				if modified > 0 {
					label := fmt.Sprintf("%d 项已自定义", modified)
					if officialLanguageID(c.Locale()) == "en" {
						label = fmt.Sprintf("%d customized", modified)
					}
					small(c, label).FontSize(12).FixedLineHeight(18)
				}
			})
			if s.notice != "" {
				ui.Row(c).FillWidth().Padding(0, 20, 10).Gap(8).AlignItems(ui.Center).Children(func() {
					small(c, a.shortcutFeedback(c, s.notice, nil)).FontSize(12).FixedLineHeight(18).Grow(1).MinWidth(0)
					if iconButton(c, "close-outline-regular", officialShortcutText(c, "close")).Clicked() {
						s.notice = ""
					}
				})
			}
		})
	})
	if !open {
		a.closeShortcutReference()
	}
	if s.resetAll && a.settings.shortcutsOpen {
		a.shortcutResetConfirmation(c)
	}
}

func officialShortcutAction(c *ui.Context, key, label string, disabled bool) ui.Element {
	button := ui.ButtonBase(c.Key(key)).Row().Height(30).Padding(0, 8).Radius(8).Center().Label(label).Disabled(disabled).Cursor(ui.CursorPointer)
	if !disabled && button.Hovered() {
		button.Background(c.Theme().SurfaceHover)
	}
	button.Children(func() { appText(c, label).FontSize(12).FixedLineHeight(18) })
	return button
}

func (a *desktop) shortcutReferenceRow(c *ui.Context, row officialShortcutRow) {
	s := a.shortcutState()
	label := row.Label
	if officialLanguageID(c.Locale()) == "en" {
		label = row.English
	}
	keys := officialShortcutLabel(row.Binding, s.platform)
	if row.Fixed != nil {
		keys = row.FixedLabel
		if keys == "" && len(row.Fixed) > 0 {
			keys = officialShortcutLabel(&row.Fixed[0], s.platform)
		}
		ui.Row(c.Key("shortcut/"+row.ID)).FillWidth().MinHeight(36).Padding(4, 8).Gap(12).AlignItems(ui.Center).Children(func() {
			appText(c, label).FontSize(14).FixedLineHeight(22).Grow(1).MinWidth(0)
			small(c, keys).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().TextMuted)
		})
		return
	}
	if s.editor.target == row.ID {
		ui.Column(c.Key("shortcut/" + row.ID)).FillWidth().Padding(8).Gap(6).Radius(8).Background(surfaceSelector(c.Theme().Dark)).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				appText(c, label).FontSize(14).FixedLineHeight(22).Grow(1).MinWidth(0)
				if iconButton(c, "close-outline-regular", officialShortcutText(c, "done")).Clicked() {
					a.closeShortcutEditor()
				}
			})
			if s.editor.target == row.ID {
				a.shortcutEditorControls(c, row)
			}
		})
		return
	}
	editLabel := "修改" + label + "快捷键"
	if officialLanguageID(c.Locale()) == "en" {
		editLabel = "Edit shortcut for " + label
	}
	button := ui.ButtonBase(c.Key("shortcut/"+row.ID)).Row().FillWidth().MinHeight(36).Padding(4, 8).Gap(12).AlignItems(ui.Center).Radius(8).Disabled(s.status != "ready" || s.resetAll).Label(editLabel).Cursor(ui.CursorPointer)
	if button.Hovered() {
		button.Background(c.Theme().SurfaceHover)
	}
	button.Children(func() {
		appText(c, label).FontSize(14).FixedLineHeight(22).Grow(1).MinWidth(0)
		if keys == "" {
			keys = officialShortcutText(c, "unbound")
		}
		if button.Hovered() {
			glyph(c, "edit-outline-regular", 12)
		}
		small(c, keys).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().TextMuted)
	})
	if button.Clicked() {
		a.beginShortcutEdit(row.ID)
	}
}

func (a *desktop) shortcutEditorControls(c *ui.Context, row officialShortcutRow) {
	s := a.shortcutState()
	editor := &s.editor
	readonly := s.status != "ready" || editor.revision != s.revision || s.resetAll
	ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
		if officialShortcutAction(c, "shortcut-reset", officialShortcutText(c, "reset"), readonly).Clicked() {
			a.saveShortcutEditor("reset", nil, editor.revision)
		}
		if editor.target == "" {
			return
		}
		if row.Binding != nil {
			if officialShortcutAction(c, "shortcut-clear", officialShortcutText(c, "clear"), readonly).Clicked() {
				a.saveShortcutEditor("set", nil, editor.revision)
			}
		}
		if editor.target == "" {
			return
		}
		ui.Spacer(c).Grow(1)
		label := officialShortcutText(c, "record")
		if editor.captured && editor.message == "" && editor.candidate != nil {
			label = officialShortcutLabel(editor.candidate, s.platform)
		}
		recorder := ui.ButtonBase(c.Key("shortcut-recorder/"+row.ID)).Row().MinWidth(120).Height(32).Padding(0, 10).Radius(8).Center().Label(officialShortcutText(c, "record")).Focusable().AutoFocus().Border(1, c.Theme().Border).Background(c.Theme().Surface)
		recorder.Children(func() { appText(c, label).FontSize(12).FixedLineHeight(18) })
		editor.focused = recorder.Focused()
		if recorder.Clicked() {
			a.resetShortcutInput()
			editor.captured = false
			editor.message = ""
			editor.conflicts = nil
			editor.retry = nil
			editor.retrySet = false
			editor.focused = true
			recorder.Focus()
		}
		if recorder.FocusLeft() {
			a.resetShortcutInput()
			editor.focused = false
		}
		recorder.HandleInput(func(event ui.InputEvent) bool {
			if s.editor.target != row.ID {
				return false
			}
			if event.Kind == ui.InputCompose {
				a.resetShortcutInput()
				return false
			}
			if event.Kind != ui.InputKeyDown && event.Kind != ui.InputKeyUp {
				return false
			}
			s.editor.focused = true
			return a.recordShortcutEvent(officialShortcutEventFromUI(event)).Consumed
		})
	})
	if editor.target == "" {
		return
	}
	if editor.message != "" {
		small(c, a.shortcutFeedback(c, editor.message, editor.conflicts)).FontSize(12).FixedLineHeight(18).FillWidth().TextColor(c.Theme().TextMuted)
	}
	if editor.revision != s.revision {
		if officialShortcutAction(c, "shortcut-review", officialShortcutText(c, "review"), false).Clicked() {
			editor.revision = s.revision
			editor.message = ""
		}
	}
	if editor.retrySet {
		if officialShortcutAction(c, "shortcut-retry", officialShortcutText(c, "retry-save"), readonly).Clicked() {
			a.saveShortcutEditor("set", editor.retry, editor.revision)
		}
	}
}

func (a *desktop) shortcutResetConfirmation(c *ui.Context) {
	s := a.shortcutState()
	open := true
	viewportWidth, _ := c.Size()
	ui.DialogBase(c.Key("shortcut-reset-confirmation"), &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .5))
		panel.Column().Width(min(float32(440), viewportWidth-32)).Padding(24).Gap(14).Radius(16).Background(c.Theme().Surface).Border(.5, c.Theme().Border).Label(officialShortcutText(c, "reset-title")).Children(func() {
			appText(c, officialShortcutText(c, "reset-title")).FontSize(16).FontWeight(500).FillWidth()
			small(c, officialShortcutText(c, "reset-description")).FontSize(13).FixedLineHeight(20).FillWidth()
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				ui.Spacer(c).Grow(1)
				if officialShortcutAction(c, "shortcut-reset-cancel", officialShortcutText(c, "cancel"), false).AutoFocus().Clicked() {
					s.resetAll = false
				}
				if officialShortcutAction(c, "shortcut-reset-confirm", officialShortcutText(c, "reset"), s.status != "ready").Clicked() {
					result := a.editShortcut("reset-all", "", nil, s.resetRevision)
					switch result.Status {
					case "saved":
						s.resetAll = false
						s.notice = "reset-saved"
					case "stale":
						s.resetAll = false
						s.notice = "stale"
					default:
						s.notice = "reset-failed"
					}
				}
			})
			if s.notice == "reset-failed" {
				small(c, officialShortcutText(c, "reset-failed")).FontSize(12).FixedLineHeight(18).FillWidth()
			}
		})
	})
	if !open {
		s.resetAll = false
	}
}

// Search the labels, readable IDs and rendered physical keys in both languages.
// Names also allow word-start fuzzy subsequences, matching the client search rule.
func officialShortcutSearch(row officialShortcutRow, query, platform string) int {
	fold := func(value string) string {
		var b strings.Builder
		for _, r := range norm.NFKD.String(strings.ToLower(value)) {
			if !unicode.Is(unicode.Mn, r) {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	terms := strings.Fields(fold(query))
	if len(terms) == 0 {
		return 0
	}
	keys := officialShortcutLabel(row.Binding, platform)
	if row.Fixed != nil {
		keys = row.FixedLabel
		if keys == "" && len(row.Fixed) > 0 {
			keys = officialShortcutLabel(&row.Fixed[0], platform)
		}
	}
	values := []string{row.Label, row.English, row.ID, keys, strings.ReplaceAll(keys, "+", ""), strings.ReplaceAll(keys, " ", "")}
	values = append(values, row.Aliases...)
	score := 0
	for _, term := range terms {
		best := 4
		for _, value := range values {
			value = fold(value)
			if strings.HasPrefix(value, term) {
				best = 0
				break
			}
			if strings.Contains(value, term) {
				best = min(best, 1)
				continue
			}
			letters := []rune(value)
			needle := []rune(term)
			for start := 0; start < len(letters); start++ {
				if start > 0 && (unicode.IsLetter(letters[start-1]) || unicode.IsDigit(letters[start-1])) {
					continue
				}
				index := 0
				for _, letter := range letters[start:] {
					if index < len(needle) && letter == needle[index] {
						index++
					}
				}
				if index == len(needle) {
					best = min(best, 2)
					break
				}
			}
		}
		if best == 4 {
			return -1
		}
		score += best
	}
	return score
}
