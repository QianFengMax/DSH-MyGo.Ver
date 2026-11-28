package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPermissionGateRequiresAcknowledgementAndCancelDoesNotCommit(t *testing.T) {
	for _, preset := range []string{"danger-full-access", "auto"} {
		t.Run(preset, func(t *testing.T) {
			a := &desktop{sessionID: "current"}
			commits := 0
			a.confirmPermissionChange(preset, false, func() { commits++ })
			view := ui.NewTester(func(c *ui.Context) { a.permissionDialogs(c) }, 800, 600)
			view.SetLocale("zh-CN")
			view.Frame()
			copy := permissionConfirmation(preset, false, false)
			button, ok := view.AccessByRole(ui.RoleButton, copy.confirm)
			if !ok || !button.Disabled {
				t.Fatal("confirmation was enabled before acknowledgement")
			}
			_ = view.Click(copy.confirm)
			if commits != 0 {
				t.Fatal("unacknowledged confirmation committed")
			}
			if err := view.Click(copy.cancel); err != nil {
				t.Fatal(err)
			}
			if commits != 0 || a.permissionGate.preset != "" {
				t.Fatal("cancel mutated permissions or left the dialog open")
			}
			a.confirmPermissionChange(preset, false, func() { commits++ })
			view.Frame()
			if err := view.Click(copy.acknowledge); err != nil {
				t.Fatal(err)
			}
			button, ok = view.AccessByRole(ui.RoleButton, copy.confirm)
			if !ok || button.Disabled {
				t.Fatal("acknowledgement did not enable confirmation")
			}
			if err := view.Click(copy.confirm); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if commits != 1 || a.permissionGate.preset != "" {
				t.Fatalf("confirmed change committed %d times or gate was not reset", commits)
			}
		})
	}
}

func TestPermissionGateSessionSwitchCancelsAndEscapeDoesNotStop(t *testing.T) {
	a := &desktop{sessionID: "old", running: map[string]bool{"old": true}}
	commits := 0
	a.confirmPermissionChange("danger-full-access", false, func() { commits++ })
	view := ui.NewTester(func(c *ui.Context) { a.permissionDialogs(c) }, 800, 600)
	view.SetLocale("zh-CN")
	view.Frame()
	a.sessionID = "new"
	view.Frame()
	if commits != 0 || a.permissionGate.preset != "" {
		t.Fatal("stale session gate was still actionable")
	}
	a.confirmPermissionChange("auto", false, func() { commits++ })
	view.Frame()
	view.Key(0, ui.KeyEscape)
	view.Frame()
	if commits != 0 || a.permissionGate.preset != "" || !a.running["old"] {
		t.Fatal("Escape did not cancel without changing the running session")
	}
}

func TestPermissionSelectionAndGeneralDefaultStageNothingBeforeAcknowledgement(t *testing.T) {
	a := &desktop{sessionID: "current"}
	a.settings.writable = true
	a.settings.namespaces = []settingsNamespaceView{{NS: "permission", Value: json.RawMessage(`{"defaultPreset":"workspace-write"}`)}}
	a.selectPermissionPreset("danger-full-access")
	if a.permissionGate.preset != "danger-full-access" || a.sessionMeta.PermissionPreset != "" || a.settings.error != "" {
		t.Fatal("current-session wrapper called the SDK before acknowledgement")
	}
	a.permissionGate = permissionGateState{}
	a.saveGeneralPreference("permission", "defaultPreset", "danger-full-access")
	if !a.permissionGate.defaults || len(a.settings.edits) != 0 || len(a.settings.drafts) != 0 {
		t.Fatal("General staged or saved a permission change before acknowledgement")
	}
	view := ui.NewTester(func(c *ui.Context) { a.permissionDialogs(c) }, 800, 600)
	view.SetLocale("zh-CN")
	view.Frame()
	if !view.HasText("启用完全权限后，新会话将减少确认步骤") {
		t.Fatal("General used the current-session description")
	}
	if err := view.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if len(a.settings.edits) != 0 || len(a.settings.drafts) != 0 || a.permissionGate.preset != "" {
		t.Fatal("cancel staged a General permission change")
	}
}

func TestPermissionGateKeepsOfficialLocaleContextsDistinct(t *testing.T) {
	for _, english := range []bool{false, true} {
		current := permissionConfirmation("danger-full-access", false, english)
		defaults := permissionConfirmation("danger-full-access", true, english)
		if current.description == defaults.description {
			t.Fatal("current and new-session descriptions were merged")
		}
		auto := permissionConfirmation("auto", false, english)
		if english && (!strings.Contains(current.description, "current task") || !strings.Contains(defaults.description, "new sessions") || !strings.Contains(auto.description, "additional tokens")) {
			t.Fatal("English official risk descriptions were not preserved")
		}
	}
}
