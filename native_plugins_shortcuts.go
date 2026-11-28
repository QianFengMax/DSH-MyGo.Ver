package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// nativeShortcutsService shares the shell's accepted preference file and input lifecycle.
type nativeShortcutsService struct {
	desktop   *desktop
	mu        sync.Mutex
	editMu    sync.Mutex
	snapshot  map[string]any
	listeners map[uint64]func()
	inputs    map[uint64]func(map[string]any) bool
	next      uint64
	fixed     map[string]map[string]any
	recording map[any]bool
	raw       string
	rawKnown  bool
	modal     string
}

func (a *desktop) nativeShortcutsService() *nativeShortcutsService {
	if a.nativeShortcutProvider == nil {
		a.nativeShortcutProvider = &nativeShortcutsService{desktop: a, listeners: map[uint64]func(){}, inputs: map[uint64]func(map[string]any) bool{}, fixed: map[string]map[string]any{}, recording: map[any]bool{}}
		a.publishNativeShortcuts()
	}
	return a.nativeShortcutProvider
}

func (a *desktop) publishNativeShortcuts() {
	s := a.nativeShortcutProvider
	if s == nil {
		return
	}
	if a.window != nil {
		a.window.Update(func() { s.publishOnUI() })
		return
	}
	s.publishOnUI()
}

func (s *nativeShortcutsService) publishOnUI() {
	a := s.desktop
	state := a.shortcutState()
	state.read()
	contents, readErr := os.ReadFile(state.path)
	rawIdentity := string(contents)
	if readErr != nil {
		rawIdentity = "error:" + readErr.Error()
	}
	allRows := a.nativeShortcutCatalog()
	rows := make([]map[string]any, 0, len(allRows))
	fixedIDs := map[string]bool{}
	for _, row := range a.shortcutRows() {
		if row.Fixed != nil {
			fixedIDs[row.ID] = true
		}
	}
	for _, row := range allRows {
		if !fixedIDs[fmt.Sprint(row["id"])] {
			rows = append(rows, row)
		}
	}
	fixed := []map[string]any{}
	for _, row := range a.shortcutRows() {
		if row.Fixed != nil {
			fixed = append(fixed, map[string]any{"id": row.ID, "label": row.Label, "keys": []string{row.FixedLabel}, "bindings": row.Fixed, "group": row.Group})
		}
	}
	sort.Slice(fixed, func(i, j int) bool { return fmt.Sprint(fixed[i]["id"]) < fmt.Sprint(fixed[j]["id"]) })
	s.mu.Lock()
	for _, row := range s.fixed {
		for i := range fixed {
			if fixed[i]["id"] == row["id"] {
				fixed[i] = nativeConfigClone(row)
				break
			}
		}
	}
	if s.snapshot != nil && (s.rawKnown && s.raw != rawIdentity || !reflect.DeepEqual(s.snapshot["catalog"], rows) || !reflect.DeepEqual(s.snapshot["fixedCatalog"], fixed)) {
		state.revision++
	}
	s.raw, s.rawKnown = rawIdentity, true
	var readError any
	if state.readError != "" {
		readError = state.readError
	}
	next := map[string]any{"catalog": rows, "fixedCatalog": fixed, "config": map[string]any{"revision": strconv.FormatUint(state.revision, 10), "sequence": state.revision, "document": nativeConfigClone(state.document), "status": state.status, "error": readError, "usingDefaults": state.usingDefaults}}
	if reflect.DeepEqual(s.snapshot, next) {
		s.mu.Unlock()
		return
	}
	s.snapshot = next
	listeners := make([]func(), 0, len(s.listeners))
	for _, listener := range s.listeners {
		listeners = append(listeners, listener)
	}
	s.mu.Unlock()
	nativeConfigNotify(listeners)
}

func (s *nativeShortcutsService) GetShortcutSnapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.snapshot == nil {
		return map[string]any{"catalog": []any{}, "fixedCatalog": []any{}, "config": map[string]any{"revision": "0", "sequence": 0, "document": officialShortcutDocument{SchemaVersion: 1, Profiles: map[string]map[string]*officialShortcutBinding{}}, "status": "loading", "error": nil, "usingDefaults": true}}
	}
	return nativeConfigClone(s.snapshot)
}
func (s *nativeShortcutsService) SubscribeShortcuts(listener func()) func() {
	s.mu.Lock()
	s.next++
	id := s.next
	s.listeners[id] = listener
	s.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { s.mu.Lock(); delete(s.listeners, id); s.mu.Unlock() }) }
}
func (s *nativeShortcutsService) ui(ctx context.Context, run func()) error {
	if s.desktop.window == nil {
		run()
		return nil
	}
	done := make(chan struct{})
	s.desktop.window.Update(func() {
		defer close(done)
		if ctx.Err() == nil {
			run()
		}
	})
	select {
	case <-done:
		return ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (s *nativeShortcutsService) SetShortcutRecording(owner any, active bool) error {
	s.mu.Lock()
	if active {
		s.recording[owner] = true
	} else {
		delete(s.recording, owner)
	}
	s.mu.Unlock()
	reset := func() {
		s.desktop.resetShortcutInput()
		s.desktop.resetStopShortcut()
		s.dispatchInput(map[string]any{"type": "reset"})
	}
	if s.desktop.window != nil {
		s.desktop.window.Update(reset)
	} else {
		reset()
	}
	return nil
}
func (s *nativeShortcutsService) isRecording() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.recording) > 0
}
func (s *nativeShortcutsService) ObserveFixedShortcut(listener func(map[string]any) bool) func() {
	s.mu.Lock()
	s.next++
	id := s.next
	s.inputs[id] = listener
	s.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { s.mu.Lock(); delete(s.inputs, id); s.mu.Unlock() }) }
}
func (s *nativeShortcutsService) dispatchInput(input map[string]any) bool {
	s.mu.Lock()
	ids := make([]uint64, 0, len(s.inputs))
	for id := range s.inputs {
		ids = append(ids, id)
	}
	s.mu.Unlock()
	// Registration order defines fixed-owner consumption order.
	for i := 1; i < len(ids); i++ {
		for j := i; j > 0 && ids[j] < ids[j-1]; j-- {
			ids[j], ids[j-1] = ids[j-1], ids[j]
		}
	}
	consumed := false
	for _, id := range ids {
		s.mu.Lock()
		listener := s.inputs[id]
		s.mu.Unlock()
		if listener == nil {
			continue
		}
		owned := nativeConfigClone(input)
		if gesture, ok := owned["gesture"].(map[string]any); ok {
			prevented, _ := gesture["defaultPrevented"].(bool)
			gesture["defaultPrevented"] = prevented || consumed
		}
		func() {
			defer func() { _ = recover() }()
			if listener(owned) {
				consumed = true
			}
		}()
	}
	return consumed
}
func (s *nativeShortcutsService) RegisterFixedShortcut(entry map[string]any) (func(), error) {
	id, _ := entry["id"].(string)
	if !officialShortcutCommandPattern.MatchString(id) {
		return nil, errors.New("invalid fixed shortcut id")
	}
	var bindings []officialShortcutBinding
	raw, _ := json.Marshal(entry["bindings"])
	if json.Unmarshal(raw, &bindings) != nil || len(bindings) == 0 {
		return nil, errors.New("fixed shortcut requires physical bindings")
	}
	for i := range bindings {
		normal, err := normalizeOfficialShortcut(&bindings[i], officialShortcutPlatform())
		if err != nil {
			return nil, err
		}
		bindings[i] = *normal
	}
	entry = nativeConfigClone(entry)
	entry["bindings"] = bindings
	snapshot := s.GetShortcutSnapshot()
	for _, name := range []string{"catalog", "fixedCatalog"} {
		rows, _ := snapshot[name].([]any)
		for _, value := range rows {
			if row, ok := value.(map[string]any); ok && row["id"] == id {
				return nil, fmt.Errorf("duplicate shortcut command: %s", id)
			}
		}
	}
	s.mu.Lock()
	if _, ok := s.fixed[id]; ok {
		s.mu.Unlock()
		return nil, fmt.Errorf("duplicate shortcut command: %s", id)
	}
	s.fixed[id] = entry
	s.mu.Unlock()
	s.desktop.publishNativeShortcuts()
	var once sync.Once
	return func() {
		once.Do(func() { s.mu.Lock(); delete(s.fixed, id); s.mu.Unlock(); s.desktop.publishNativeShortcuts() })
	}, nil
}
func (s *nativeShortcutsService) DescribeShortcutBinding(raw any) (map[string]any, error) {
	if raw == nil {
		return map[string]any{"binding": nil, "keys": []string{}, "issue": nil, "conflicts": []string{}}, nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	binding, err := parseOfficialShortcutBinding(encoded)
	if err != nil {
		return nil, err
	}
	normal, err := normalizeOfficialShortcut(binding, officialShortcutPlatform())
	if err != nil {
		return nil, err
	}
	conflicts := []string{}
	snapshot := s.GetShortcutSnapshot()
	for _, name := range []string{"catalog", "fixedCatalog"} {
		rows, _ := snapshot[name].([]any)
		for _, value := range rows {
			row, ok := value.(map[string]any)
			if !ok {
				continue
			}
			matched := false
			if candidate := row["binding"]; candidate != nil {
				data, _ := json.Marshal(candidate)
				var binding officialShortcutBinding
				if json.Unmarshal(data, &binding) == nil {
					matched = officialShortcutOverlap(&binding, normal)
				}
			}
			if values, ok := row["bindings"].([]any); ok {
				for _, candidate := range values {
					data, _ := json.Marshal(candidate)
					var binding officialShortcutBinding
					if json.Unmarshal(data, &binding) == nil && officialShortcutOverlap(&binding, normal) {
						matched = true
					}
				}
			}
			if matched {
				conflicts = append(conflicts, fmt.Sprint(row["id"]))
			}
		}
	}
	var issue any
	if text := officialShortcutBindingIssue(normal, officialShortcutPlatform()); text != "" {
		issue = text
	}
	return map[string]any{"binding": normal, "keys": []string{officialShortcutLabel(normal, officialShortcutPlatform())}, "issue": issue, "conflicts": conflicts}, nil
}
func (s *nativeShortcutsService) EditShortcuts(ctx context.Context, operation map[string]any, revision any) (map[string]any, error) {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	operation = nativeConfigClone(operation)
	var result map[string]any
	err := s.ui(ctx, func() {
		a := s.desktop
		state := a.shortcutState()
		outcome := func(status string) map[string]any {
			return map[string]any{"status": status, "snapshot": s.GetShortcutSnapshot()["config"]}
		}
		// Re-read before comparing: an external edit must invalidate an open editor.
		s.publishOnUI()
		if fmt.Sprint(revision) != strconv.FormatUint(state.revision, 10) {
			result = outcome("stale")
			return
		}
		if state.status != "ready" {
			result = outcome("unreadable")
			return
		}
		kind, _ := operation["type"].(string)
		id, _ := operation["id"].(string)
		definitions := append(officialShortcutDefinitions(state.platform), a.nativeShortcutDefinitions()...)
		found := false
		for _, row := range definitions {
			if row.ID == id && row.Fixed == nil {
				found = true
			}
		}
		if kind != "reset-all" && !found {
			result = outcome("not-ready")
			return
		}
		if kind != "reset-all" && kind != "set" && kind != "reset" {
			result = outcome("not-ready")
			return
		}
		var binding *officialShortcutBinding
		if kind == "set" && operation["binding"] != nil {
			raw, _ := json.Marshal(operation["binding"])
			var err error
			binding, err = parseOfficialShortcutBinding(raw)
			if err == nil {
				binding, err = normalizeOfficialShortcut(binding, state.platform)
			}
			if err != nil {
				result = outcome("conflict")
				result["issue"] = "unsupported-key"
				return
			}
		}
		next := officialShortcutCopyDocument(state.document)
		profile := "desktop:" + state.platform
		if next.Profiles[profile] == nil {
			next.Profiles[profile] = map[string]*officialShortcutBinding{}
		}
		switch kind {
		case "set":
			next.Profiles[profile][id] = binding
		case "reset":
			delete(next.Profiles[profile], id)
		case "reset-all":
			next.Profiles[profile] = map[string]*officialShortcutBinding{}
		}
		rows := effectiveOfficialShortcuts(definitions, next, state.platform)
		for _, row := range rows {
			displaced := false
			for _, conflict := range row.Conflicts {
				if kind == "set" && conflict == id {
					displaced = true
				}
			}
			if row.Fixed == nil && ((kind == "reset-all" || row.ID == id) && (row.Issue != "" || len(row.Conflicts) > 0) || displaced) {
				result = outcome("conflict")
				if row.Issue != "" {
					result["issue"] = row.Issue
				}
				result["conflicts"] = row.Conflicts
				if displaced {
					result["conflicts"] = []string{row.ID}
				}
				return
			}
		}
		if state.platform == "windows" || state.platform == "macos" {
			next.SchemaVersion = 2
		}
		raw, encodeErr := json.MarshalIndent(next, "", "  ")
		if encodeErr != nil || writeOfficialShortcutFile(state.path, append(raw, 10)) != nil {
			result = outcome("write-failed")
			return
		}
		state.document = next
		state.usingDefaults = false
		state.revision++
		a.resetShortcutInput()
		s.publishOnUI()
		result = outcome("saved")
	})
	return result, err
}

func (a *desktop) nativeFixedShortcutDefinitions() []officialShortcutDefinition {
	s := a.nativeShortcutProvider
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	definitions := make([]officialShortcutDefinition, 0, len(s.fixed))
	for id, row := range s.fixed {
		data, _ := json.Marshal(row["bindings"])
		var bindings []officialShortcutBinding
		_ = json.Unmarshal(data, &bindings)
		keys, _ := row["keys"].([]any)
		labels := make([]string, 0, len(keys))
		for _, key := range keys {
			labels = append(labels, fmt.Sprint(key))
		}
		definitions = append(definitions, officialShortcutDefinition{ID: id, Label: fmt.Sprint(row["label"]), English: fmt.Sprint(row["label"]), Group: fmt.Sprint(row["group"]), Fixed: bindings, FixedLabel: strings.Join(labels, " ")})
	}
	return definitions
}

func (s *nativeShortcutsService) observeModal(modal string) {
	s.mu.Lock()
	changed := s.modal != modal
	s.modal = modal
	s.mu.Unlock()
	if changed {
		s.dispatchInput(map[string]any{"type": "reset"})
	}
}

func (a *desktop) nativeShortcutInput(input ui.InputEvent, context map[string]any, prevented bool) bool {
	s := a.nativeShortcutProvider
	if s == nil {
		return false
	}
	switch input.Kind {
	case ui.InputBlur, ui.InputFocus, ui.InputFocusChanged, ui.InputPointerDown, ui.InputCompose, ui.InputText:
		return s.dispatchInput(map[string]any{"type": "reset"})
	case ui.InputKeyDown:
		if s.isRecording() {
			return false
		}
		event := officialShortcutEventFromUI(input)
		gesture := map[string]any{"code": event.Code, "control": input.Mods&ui.Ctrl != 0, "alt": input.Mods&ui.Alt != 0, "shift": input.Mods&ui.Shift != 0, "meta": input.Mods&ui.Super != 0, "repeat": input.Repeat, "composing": input.Composing, "defaultPrevented": prevented}
		return s.dispatchInput(map[string]any{"type": "keydown", "gesture": gesture, "context": context})
	}
	return false
}
