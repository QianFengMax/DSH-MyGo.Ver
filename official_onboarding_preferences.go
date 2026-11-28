package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Device-local first-run progress, the shape the official desktop keeps in its
// settings document (ui-settings-account/src/onboarding-settings.ts):
// OnboardingProgress { version, step, purpose, process, completion, usage,
// developerTools }.
//
// It is stored beside client-preferences.json in the same state directory, in
// its own file, because that file's writer (official_settings.go's
// saveClientPreferences) marshals one fixed struct: onboarding fields added to it
// would be dropped by the next settings save.
type onboardingProgress struct {
	Version        int    `json:"version"`
	Step           string `json:"step"`
	Purpose        string `json:"purpose,omitempty"`
	Process        string `json:"process,omitempty"`
	Completion     string `json:"completion,omitempty"`
	Usage          string `json:"usage"`
	DeveloperTools bool   `json:"developerTools"`
	// Applied records that the chosen work-process preferences reached the Host
	// settings document; it stays false while the runtime is not reachable.
	Applied bool `json:"applied,omitempty"`
	// DeveloperToolsApplied records an accepted ui-settings write.
	// DeveloperToolsBlocked remains readable for older progress files; new failed
	// completions keep their retry state on the visible onboarding surface.
	DeveloperToolsApplied bool   `json:"developerToolsApplied,omitempty"`
	DeveloperToolsBlocked string `json:"developerToolsBlocked,omitempty"`
}

// onboardingStepNames maps the durable step names to the step counters the
// desktop drives; the index matches the onboarding*Step constants.
var onboardingStepNames = [...]string{"welcome", "credit", "purpose", "process", "done"}

func onboardingStepIndex(name string) int {
	for index, candidate := range onboardingStepNames {
		if candidate == name {
			return index
		}
	}
	return onboardingWelcomeStep
}

func freshOnboardingProgress() onboardingProgress {
	return onboardingProgress{Version: 1, Step: onboardingStepNames[onboardingWelcomeStep], Usage: "compact"}
}

// onboardingCompletion keeps an uncommitted exit and its one pending mutation.
type onboardingCompletion struct {
	next    onboardingProgress
	waiting string
	error   string
}

// The single desktop window owns its durable progress and pending completion.
var onboardingResume struct {
	owner      *desktop
	progress   onboardingProgress
	completion *onboardingCompletion
}

func (a *desktop) onboardingProgressPath() string {
	return filepath.Join(a.stateDir, "onboarding-preferences.json")
}

func (a *desktop) readOnboardingProgress() onboardingProgress {
	progress := freshOnboardingProgress()
	data, err := os.ReadFile(a.onboardingProgressPath())
	if err != nil {
		return progress
	}
	if json.Unmarshal(data, &progress) != nil {
		return freshOnboardingProgress()
	}
	switch progress.Purpose {
	case "office", "development", "both":
	default:
		progress.Purpose = ""
	}
	switch progress.Process {
	case "compact", "standard", "detailed":
	default:
		progress.Process = ""
	}
	if progress.Usage != "detailed" {
		progress.Usage = "compact"
	}
	return progress
}

// storedOnboarding returns this desktop's progress, reading the file once and
// mirroring it into the step fields the surface draws. Stored values fill only what
// the window has not decided yet, so a choice made before the first read survives.
func (a *desktop) storedOnboarding() *onboardingProgress {
	if onboardingResume.owner != a {
		progress := a.readOnboardingProgress()
		onboardingResume.owner, onboardingResume.progress = a, progress
		onboardingResume.completion = nil
		a.onboardingStep = onboardingStepIndex(progress.Step)
		if a.onboardingPurpose == "" {
			a.onboardingPurpose = progress.Purpose
		}
		if a.onboardingProcessMode == "" {
			a.onboardingProcessMode = progress.Process
		}
	}
	return &onboardingResume.progress
}

// onboardingPersistDisabled keeps preview runs (DSH_MYGO_ONBOARDING,
// DSH_MYGO_FORCE_ONBOARDING) from spending the one-time introduction.
func (a *desktop) onboardingPersistDisabled() bool {
	return a.onboardingPreview || os.Getenv("DSH_MYGO_FORCE_ONBOARDING") == "1"
}

func (a *desktop) saveOnboardingProgress(progress onboardingProgress) bool {
	if !a.onboardingPersistDisabled() && a.stateDir != "" {
		data, err := json.MarshalIndent(progress, "", "  ")
		if err == nil {
			err = writeStateFile(a.onboardingProgressPath(), append(data, '\n'), 0o600)
		}
		if err != nil {
			a.storageError = "保存首次设置进度失败：" + err.Error()
			return false
		}
	}
	onboardingResume.owner, onboardingResume.progress = a, progress
	return true
}

// recordOnboardingStep writes the current step and choices, the way the official
// controller persists every previewed change (update()).
func (a *desktop) recordOnboardingStep() {
	progress := *a.storedOnboarding()
	if a.onboardingBusy() {
		return
	}
	onboardingResume.completion = nil
	progress.Version = 1
	if a.onboardingStep >= 0 && a.onboardingStep < len(onboardingStepNames) {
		progress.Step = onboardingStepNames[a.onboardingStep]
	}
	progress.Purpose = a.onboardingPurpose
	progress.Process = a.onboardingProcessMode
	a.saveOnboardingProgress(progress)
}

// finishOnboarding applies both Host preference namespaces before committing the
// durable completion marker (onboarding-state.ts lines 158-183).
func (a *desktop) finishOnboarding(skipped bool) {
	if a.onboardingBusy() {
		return
	}
	progress := *a.storedOnboarding()
	progress.Purpose, progress.Process = a.onboardingPurpose, a.onboardingProcessMode
	office := !skipped && progress.Purpose == "office"
	development := !skipped && !office
	process := progress.Process
	switch {
	case skipped:
		process = "standard"
	case office:
		process = "compact"
	case process == "":
		return
	}
	progress.Version = 1
	progress.Step = "done"
	progress.Process = process
	progress.Usage = "compact"
	if development {
		progress.Usage = "detailed"
	}
	progress.DeveloperTools = development
	progress.Completion = "completed"
	if skipped {
		progress.Completion = "skipped"
	}
	progress.Applied, progress.DeveloperToolsApplied = false, false
	progress.DeveloperToolsBlocked = ""
	onboardingResume.completion = &onboardingCompletion{next: progress}
	a.closeOnboardingConfirmation()
	if !a.onboardingPersistDisabled() {
		a.ensureSettingsLoaded(false)
	}
	a.applyOnboardingPreferences()
}

func (a *desktop) onboardingBusy() bool {
	return onboardingResume.owner == a && onboardingResume.completion != nil && onboardingResume.completion.error == ""
}

func (a *desktop) onboardingSaveError() string {
	if onboardingResume.owner == a && onboardingResume.completion != nil {
		return onboardingResume.completion.error
	}
	return ""
}

// retryOnboarding refreshes Host revisions and reapplies the selected preferences
// before retrying completion, matching onboarding-state.ts retry().
func (a *desktop) retryOnboarding() {
	if a.onboardingSaveError() == "" {
		return
	}
	pending := onboardingResume.completion
	pending.error, pending.waiting = "", ""
	pending.next.Applied, pending.next.DeveloperToolsApplied = false, false
	delete(a.settings.stale, "ui-chat")
	delete(a.settings.stale, "ui-settings")
	a.ensureSettingsLoaded(true)
	a.applyOnboardingPreferences()
}

// applyOnboardingPreferences advances the pending completion on each frame.
// commitSettingsNamespace owns mutation dispatch and response validation; only
// its accepted namespace snapshot satisfies the completion checks below.
func (a *desktop) applyOnboardingPreferences() {
	a.storedOnboarding()
	pending := onboardingResume.completion
	if pending == nil || pending.error != "" {
		return
	}
	if !a.onboardingPersistDisabled() {
		if !a.accountSignedIn() {
			pending.error = "Account signed out before setup completed"
			return
		}
		if a.settings.loading {
			return
		}
		if a.settings.loadError != "" || !a.settings.loaded || !a.settings.writable {
			pending.error = "Host settings are unavailable or read-only"
			return
		}
		if !pending.next.Applied {
			if !a.applyOnboardingNamespace(pending, "ui-chat") {
				return
			}
			pending.next.Applied = true
		}
		if !pending.next.DeveloperToolsApplied {
			if !a.applyOnboardingNamespace(pending, "ui-settings") {
				return
			}
			pending.next.DeveloperToolsApplied = true
		}
	}
	if !a.saveOnboardingProgress(pending.next) {
		pending.error = a.storageError
		return
	}
	a.onboardingPurpose, a.onboardingProcessMode = pending.next.Purpose, pending.next.Process
	a.onboardingStep = onboardingDone
	a.welcomeDismissed = true
	onboardingResume.completion = nil
}

func (a *desktop) applyOnboardingNamespace(pending *onboardingCompletion, ns string) bool {
	entry, ok := a.settingsNamespace(ns)
	if !ok || a.settings.stale[ns] {
		pending.error = "Host settings namespace unavailable or stale: " + ns
		return false
	}
	if pending.waiting != ns {
		if a.settings.saving[ns] {
			return false
		}
		if ns == "ui-chat" {
			a.stageSetting(ns, "transcriptView", pending.next.Process)
			a.stageSetting(ns, "performanceUsage", pending.next.Usage)
		} else {
			a.stageSetting(ns, "enabled", pending.next.DeveloperTools)
		}
		pending.waiting = ns
		a.commitSettingsNamespace(entry)
	}
	if a.settings.saving[ns] {
		return false
	}
	pending.waiting = ""
	if a.settings.saveFailed[ns] {
		pending.error = a.settings.error
		if pending.error == "" {
			pending.error = "Host settings mutation failed: " + ns
		}
		return false
	}
	// Check the accepted namespace, not the staged draft. The official
	// controller also rejects successful RPCs that return different values.
	entry, _ = a.settingsNamespace(ns)
	var value map[string]any
	if json.Unmarshal(entry.Value, &value) != nil || value == nil {
		pending.error = "Host settings mutation was not confirmed: " + ns
		return false
	}
	matches := value["enabled"] == pending.next.DeveloperTools
	if ns == "ui-chat" {
		matches = value["transcriptView"] == pending.next.Process && value["performanceUsage"] == pending.next.Usage
	}
	if !matches {
		pending.error = "Host settings mutation returned different preferences: " + ns
		return false
	}
	return true
}
