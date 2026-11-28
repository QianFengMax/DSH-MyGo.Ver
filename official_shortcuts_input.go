package main

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Adapters supply physical codes and exact modifiers before local text/terminal
// input. Owner changes, blur and IME input discard incomplete simultaneous chords.
type officialShortcutEvent struct {
	Code                                    string
	Mods                                    []string
	Down, Repeat, Composing, AltGraph, Blur bool
	Owner                                   string
}

type officialShortcutDispatch struct {
	CommandID                 string
	Consumed, Blocked, Repeat bool
}

func officialShortcutModifier(code string) string {
	for _, prefix := range []string{"Control", "Alt", "Shift", "Meta", "Super"} {
		if strings.HasPrefix(code, prefix) {
			if prefix == "Super" {
				return "meta"
			}
			return strings.ToLower(prefix)
		}
	}
	return ""
}

func officialShortcutEventFromUI(event ui.InputEvent) officialShortcutEvent {
	mods := []string{}
	for _, modifier := range []struct {
		mask ui.Modifiers
		name string
	}{{ui.Ctrl, "control"}, {ui.Alt, "alt"}, {ui.Shift, "shift"}, {ui.Super, "meta"}} {
		if event.Mods&modifier.mask != 0 {
			mods = append(mods, modifier.name)
		}
	}
	return officialShortcutEvent{
		Code:      officialShortcutCodeFromUI(event.Code),
		Mods:      mods,
		Down:      event.Kind == ui.InputKeyDown,
		Repeat:    event.Repeat,
		Composing: event.Kind == ui.InputCompose || event.Composing,
		Blur:      event.Kind == ui.InputFocus || event.Kind == ui.InputBlur,
		Owner:     strconv.FormatUint(event.FocusID, 10),
	}
}

// UI Events and MyGo use the same physical USB HID positions; never infer a
// binding from layout-dependent Key or the character inserted by an IME.
func officialShortcutCodeFromUI(code ui.KeyCode) string {
	if code >= ui.CodeKeyA && code <= ui.CodeKeyZ {
		return fmt.Sprintf("Key%c", 'A'+rune(code-ui.CodeKeyA))
	}
	if code >= ui.CodeDigit1 && code <= ui.CodeDigit9 {
		return fmt.Sprintf("Digit%d", 1+int(code-ui.CodeDigit1))
	}
	if code == ui.CodeDigit0 {
		return "Digit0"
	}
	if code >= ui.CodeF1 && code <= ui.CodeF12 {
		return fmt.Sprintf("F%d", 1+int(code-ui.CodeF1))
	}
	if code >= ui.CodeF13 && code <= ui.CodeF24 {
		return fmt.Sprintf("F%d", 13+int(code-ui.CodeF13))
	}
	return map[ui.KeyCode]string{
		ui.CodeEnter: "Enter", ui.CodeEscape: "Escape", ui.CodeBackspace: "Backspace", ui.CodeTab: "Tab", ui.CodeSpace: "Space", ui.CodeDelete: "Delete",
		ui.CodeMinus: "Minus", ui.CodeEqual: "Equal", ui.CodeComma: "Comma", ui.CodePeriod: "Period", ui.CodeSlash: "Slash", ui.CodeBackslash: "Backslash",
		ui.CodeBackquote: "Backquote", ui.CodeBracketLeft: "BracketLeft", ui.CodeBracketRight: "BracketRight", ui.CodeSemicolon: "Semicolon", ui.CodeQuote: "Quote",
		ui.CodeArrowUp: "ArrowUp", ui.CodeArrowDown: "ArrowDown", ui.CodeArrowLeft: "ArrowLeft", ui.CodeArrowRight: "ArrowRight",
		ui.CodeControlLeft: "ControlLeft", ui.CodeControlRight: "ControlRight", ui.CodeShiftLeft: "ShiftLeft", ui.CodeShiftRight: "ShiftRight",
		ui.CodeAltLeft: "AltLeft", ui.CodeAltRight: "AltRight", ui.CodeSuperLeft: "MetaLeft", ui.CodeSuperRight: "MetaRight",
	}[code]
}

func (a *desktop) shortcutEvent(event officialShortcutEvent) officialShortcutDispatch {
	s := a.shortcutState()
	if event.Blur || event.Composing || event.AltGraph {
		a.resetShortcutInput()
		return officialShortcutDispatch{}
	}
	if s.owner != "" && event.Owner != "" && s.owner != event.Owner {
		a.resetShortcutInput()
	}
	if event.Owner != "" {
		s.owner = event.Owner
	}
	if s.editor.target != "" {
		if s.editor.focused {
			return a.recordShortcutEvent(event)
		}
		return officialShortcutDispatch{}
	}
	if event.Code == "" {
		return officialShortcutDispatch{}
	}
	if !event.Down {
		consumed := s.consumed[event.Code]
		delete(s.consumed, event.Code)
		delete(s.held, event.Code)
		if officialShortcutModifier(event.Code) != "" {
			s.held = map[string]bool{}
		}
		return officialShortcutDispatch{Consumed: consumed}
	}
	if _, consumed := s.consumed[event.Code]; event.Repeat && consumed {
		return officialShortcutDispatch{Consumed: true, Repeat: true}
	}
	if !event.Repeat {
		delete(s.consumed, event.Code)
	}
	if officialShortcutModifier(event.Code) != "" {
		s.held = map[string]bool{}
		return officialShortcutDispatch{}
	}
	if s.held == nil {
		s.held = map[string]bool{}
	}
	s.held[event.Code] = true
	codes := []string{}
	for code := range s.held {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	var single, pair *officialShortcutRow
	rows := a.shortcutRows()
	for index := range rows {
		row := &rows[index]
		if row.Fixed != nil || row.Binding == nil || row.Issue != "" {
			continue
		}
		candidate := &officialShortcutBinding{Code: event.Code, Modifiers: event.Mods}
		normal, err := normalizeOfficialShortcut(candidate, s.platform)
		if err != nil {
			continue
		}
		if row.Binding.SecondCode == "" && officialShortcutBindingKey(row.Binding) == officialShortcutBindingKey(normal) && (single == nil || len(single.Conflicts) > 0 && len(row.Conflicts) == 0) {
			single = row
		}
		if len(codes) == 2 && row.Binding.SecondCode != "" {
			normal.Code = codes[0]
			normal.SecondCode = codes[1]
			if officialShortcutBindingKey(row.Binding) == officialShortcutBindingKey(normal) && (pair == nil || len(pair.Conflicts) > 0 && len(row.Conflicts) == 0) {
				pair = row
			}
		}
	}
	row := pair
	if row == nil {
		row = single
	}
	if row == nil {
		return officialShortcutDispatch{}
	}
	if s.consumed == nil {
		s.consumed = map[string]bool{}
	}
	if pair != nil {
		s.consumed[pair.Binding.Code] = false
		s.consumed[pair.Binding.SecondCode] = false
	}
	s.consumed[event.Code] = true
	preserveHeld := false
	if len(row.Conflicts) > 0 {
		for _, candidate := range rows {
			if candidate.Fixed == nil && candidate.Binding != nil && candidate.Binding.SecondCode != "" && candidate.Issue == "" && len(candidate.Conflicts) == 0 && slices.Equal(candidate.Binding.Modifiers, row.Binding.Modifiers) && (candidate.Binding.Code == event.Code || candidate.Binding.SecondCode == event.Code) {
				preserveHeld = true
				break
			}
		}
	}
	if !preserveHeld {
		s.held = map[string]bool{}
	}
	return officialShortcutDispatch{CommandID: row.ID, Consumed: true, Blocked: len(row.Conflicts) > 0, Repeat: event.Repeat}
}

// recordShortcutEvent saves a valid candidate when any of its constituent keys
// is released. A failed write retains the candidate and a retry action.
func (a *desktop) recordShortcutEvent(event officialShortcutEvent) officialShortcutDispatch {
	s := a.shortcutState()
	editor := &s.editor
	if editor.target == "" || !editor.focused {
		return officialShortcutDispatch{}
	}
	if event.Composing || event.AltGraph || event.Blur {
		a.resetShortcutInput()
		return officialShortcutDispatch{}
	}
	modifier := officialShortcutModifier(event.Code)
	if !event.Down {
		delete(editor.held, event.Code)
		pending := editor.pending
		if pending != nil && (pending.Code == event.Code || pending.SecondCode == event.Code || modifier != "" && slices.Contains(pending.Modifiers, modifier)) {
			editor.pending = nil
			editor.blocked = true
			a.saveShortcutEditor("set", pending, editor.revision)
		}
		if len(editor.held) == 0 || s.platform == "macos" && modifier == "meta" {
			editor.held = map[string]bool{}
			editor.blocked = false
		}
		return officialShortcutDispatch{Consumed: true}
	}
	if event.Repeat || editor.blocked {
		return officialShortcutDispatch{Consumed: true, Repeat: event.Repeat}
	}
	if modifier != "" {
		editor.pending = nil
		editor.candidate = nil
		editor.captured = false
		editor.held = map[string]bool{}
		return officialShortcutDispatch{Consumed: true}
	}
	if editor.held == nil {
		editor.held = map[string]bool{}
	}
	editor.held[event.Code] = true
	if len(editor.held) > 2 {
		editor.pending = nil
		editor.blocked = true
		editor.message = "too-many-keys"
		editor.conflicts = nil
		return officialShortcutDispatch{Consumed: true}
	}
	codes := []string{}
	for code := range editor.held {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	candidate := &officialShortcutBinding{Code: codes[0], Modifiers: append([]string{}, event.Mods...)}
	if len(codes) == 2 {
		candidate.SecondCode = codes[1]
	}
	normal, err := normalizeOfficialShortcut(candidate, s.platform)
	if err != nil {
		editor.pending = nil
		editor.blocked = true
		editor.message = "unsupported-key"
		editor.conflicts = nil
		return officialShortcutDispatch{Consumed: true}
	}
	if s.platform != "windows" && s.platform != "macos" && normal.SecondCode != "" {
		editor.pending = nil
		editor.blocked = true
		editor.message = "unsupported-key"
		return officialShortcutDispatch{Consumed: true}
	}
	editor.candidate = normal
	editor.captured = true
	editor.pending = normal
	editor.retry = nil
	editor.retrySet = false
	editor.message = ""
	editor.conflicts = nil
	// Do not enable stale/invalid candidates for the release-to-save action.
	document := officialShortcutCopyDocument(s.document)
	profile := "desktop:" + s.platform
	if document.Profiles[profile] == nil {
		document.Profiles[profile] = map[string]*officialShortcutBinding{}
	}
	document.Profiles[profile][editor.target] = normal
	for _, row := range effectiveOfficialShortcuts(officialShortcutDefinitions(s.platform), document, s.platform) {
		if row.ID == editor.target {
			if row.Issue != "" {
				editor.message = row.Issue
			} else if len(row.Conflicts) > 0 {
				editor.message = "conflict"
				editor.conflicts = row.Conflicts
			}
		}
	}
	if editor.message == "" && editor.revision != s.revision {
		editor.message = "stale"
		editor.retry = normal
		editor.retrySet = true
	}
	if editor.message == "" && s.status != "ready" {
		editor.message = s.readError
		if editor.message == "" {
			editor.message = "not-ready"
		}
	}
	if editor.message != "" {
		editor.pending = nil
	}
	return officialShortcutDispatch{Consumed: true}
}
