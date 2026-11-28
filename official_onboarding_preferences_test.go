package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

// These controller tests hold requests in the existing administration queue, then
// deliver the Host contract's responses. They do not start a runtime or a window.
func newOnboardingHostTestDesktop(t *testing.T, step int) *desktop {
	t.Helper()
	a := &desktop{ctx: context.Background(), stateDir: t.TempDir(), expanded: map[string]bool{}}
	a.storedOnboarding()
	a.onboardingStep = step
	a.account.loaded = true
	a.account.view = &accountView{Status: "credential-stored"}
	a.admin.connecting = true
	a.settings.loaded, a.settings.writable = true, true
	a.settings.namespaces = []settingsNamespaceView{
		{NS: "ui-chat", Revision: 1, Value: json.RawMessage(`{"transcriptView":"compact","performanceUsage":"compact"}`)},
		{NS: "ui-settings", Revision: 1, Value: json.RawMessage(`{"enabled":false}`)},
	}
	return a
}

func takeOnboardingSettingsRequest(t *testing.T, a *desktop, method, ns string) adminRequest {
	t.Helper()
	if len(a.admin.queue) != 1 {
		t.Fatalf("pending requests = %d, want one %s %s request", len(a.admin.queue), method, ns)
	}
	request := a.admin.queue[0]
	a.admin.queue = nil
	if request.service != "settings" || request.method != method || ns != "" && (len(request.args) == 0 || request.args[0] != ns) {
		t.Fatalf("request = %s.%s(%v), want settings.%s %s", request.service, request.method, request.args, method, ns)
	}
	return request
}

func acceptOnboardingSettings(t *testing.T, a *desktop, ns, value string) {
	t.Helper()
	request := takeOnboardingSettingsRequest(t, a, "mutate", ns)
	raw, err := json.Marshal(settingsNamespaceView{NS: ns, Revision: 2, Value: json.RawMessage(value)})
	if err != nil {
		t.Fatal(err)
	}
	request.done(raw, nil)
	a.applyOnboardingPreferences()
}

func requireOnboardingIncomplete(t *testing.T, a *desktop) {
	t.Helper()
	stored := a.readOnboardingProgress()
	if a.onboardingStep == onboardingDone || a.welcomeDismissed || stored.Step == "done" || stored.Completion != "" || stored.Applied || stored.DeveloperToolsApplied {
		t.Fatalf("setup completed before preferences were accepted: step=%d dismissed=%v progress=%+v", a.onboardingStep, a.welcomeDismissed, stored)
	}
}

func TestOnboardingCompletionWaitsForAcceptedPreferences(t *testing.T) {
	a := newOnboardingHostTestDesktop(t, onboardingProcessStep)
	a.onboardingPurpose, a.onboardingProcessMode = "development", "detailed"
	a.recordOnboardingStep()
	a.finishOnboarding(false)
	requireOnboardingIncomplete(t, a)
	if !a.onboardingBusy() {
		t.Fatal("setup did not stay busy while chat preferences were in flight")
	}
	// Repeated completion gestures must not queue a second mutation.
	a.finishOnboarding(false)
	acceptOnboardingSettings(t, a, "ui-chat", `{"transcriptView":"detailed","performanceUsage":"detailed"}`)
	requireOnboardingIncomplete(t, a)
	if !a.onboardingBusy() {
		t.Fatal("setup stopped waiting before developer tools were accepted")
	}
	acceptOnboardingSettings(t, a, "ui-settings", `{"enabled":true}`)
	stored := a.readOnboardingProgress()
	if a.onboardingStep != onboardingDone || !a.welcomeDismissed || stored.Step != "done" || !stored.Applied || !stored.DeveloperToolsApplied {
		t.Fatalf("accepted preferences did not complete setup: %+v", stored)
	}
}

func TestOnboardingPreferenceFailureCanRetryFromThePage(t *testing.T) {
	for _, test := range []struct {
		name, ns, response string
		err                error
	}{
		{name: "chat transport", ns: "ui-chat", err: errors.New("settings refused")},
		{name: "invalid response", ns: "ui-chat", response: `{"ns":"wrong","value":{}}`},
		{name: "different chat values", ns: "ui-chat", response: `{"ns":"ui-chat","value":{"transcriptView":"compact","performanceUsage":"compact"}}`},
		{name: "developer tools transport", ns: "ui-settings", err: errors.New("settings refused")},
		{name: "different developer tools value", ns: "ui-settings", response: `{"ns":"ui-settings","value":{"enabled":false}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			a := newOnboardingHostTestDesktop(t, onboardingProcessStep)
			a.onboardingPurpose, a.onboardingProcessMode = "development", "detailed"
			a.recordOnboardingStep()
			a.finishOnboarding(false)
			if test.ns == "ui-settings" {
				acceptOnboardingSettings(t, a, "ui-chat", `{"transcriptView":"detailed","performanceUsage":"detailed"}`)
			}
			request := takeOnboardingSettingsRequest(t, a, "mutate", test.ns)
			request.done(json.RawMessage(test.response), test.err)
			a.applyOnboardingPreferences()
			requireOnboardingIncomplete(t, a)
			if a.onboardingBusy() || a.onboardingSaveError() == "" {
				t.Fatal("failure did not leave setup ready to retry")
			}
			view := ui.NewTester(a.onboardingView, onboardingTestWidth, onboardingTestHeight)
			view.Frame()
			if _, ok := view.AccessByRole(ui.RoleButton, "重试"); !ok {
				t.Fatal("the failed setup shows no retry action")
			}
			view.Click("重试")
			describe := takeOnboardingSettingsRequest(t, a, "describe", "")
			raw, err := json.Marshal(settingsDescribeView{Writable: true, HasDocument: true, Namespaces: a.settings.namespaces})
			if err != nil {
				t.Fatal(err)
			}
			describe.done(raw, nil)
			a.applyOnboardingPreferences()
			acceptOnboardingSettings(t, a, "ui-chat", `{"transcriptView":"detailed","performanceUsage":"detailed"}`)
			requireOnboardingIncomplete(t, a)
			acceptOnboardingSettings(t, a, "ui-settings", `{"enabled":true}`)
			if stored := a.readOnboardingProgress(); stored.Step != "done" || stored.Completion != "completed" || !stored.DeveloperToolsApplied {
				t.Fatalf("retry did not commit setup: %+v", stored)
			}
		})
	}
}

func TestOnboardingUnavailableSettingsDoNotComplete(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing namespace", true: "read only"}[readOnly], func(t *testing.T) {
			a := newOnboardingHostTestDesktop(t, onboardingProcessStep)
			a.onboardingPurpose, a.onboardingProcessMode = "development", "detailed"
			a.recordOnboardingStep()
			if readOnly {
				a.settings.writable = false
			} else {
				a.settings.namespaces = nil
			}
			a.finishOnboarding(false)
			requireOnboardingIncomplete(t, a)
			if a.onboardingSaveError() == "" {
				t.Fatal("unavailable Host settings did not report failure")
			}
		})
	}
}

func TestOnboardingCompletionRequiresDurableProgress(t *testing.T) {
	a := newOnboardingHostTestDesktop(t, onboardingProcessStep)
	a.onboardingPurpose, a.onboardingProcessMode = "development", "detailed"
	// A directory at the file destination forces the final device write to fail.
	if err := os.Mkdir(a.onboardingProgressPath(), 0o700); err != nil {
		t.Fatal(err)
	}
	a.finishOnboarding(false)
	acceptOnboardingSettings(t, a, "ui-chat", `{"transcriptView":"detailed","performanceUsage":"detailed"}`)
	acceptOnboardingSettings(t, a, "ui-settings", `{"enabled":true}`)
	requireOnboardingIncomplete(t, a)
	if a.onboardingSaveError() == "" {
		t.Fatal("failed durable progress write hid the setup")
	}
}
