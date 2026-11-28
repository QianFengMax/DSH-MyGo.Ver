package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

var hostRecovery struct {
	sync.Mutex
	active bool
}

//go:embed official_recovery_worker.mjs
var recoveryWorker []byte

// handleHostFailure runs on the UI thread after a failed Host was detached.
func (a *desktop) handleHostFailure(path string, failure error) {
	if failure == nil {
		failure = errors.New("Host connection closed unexpectedly")
	}
	if a.ctx != nil && a.ctx.Err() != nil || shellWindow.quitting() {
		go func() { _, _ = writeHostDiagnostic(a.stateDir, path, a.runtimeDir, a.node, failure) }()
		return
	}
	hostRecovery.Lock()
	if hostRecovery.active {
		hostRecovery.Unlock()
		return
	}
	hostRecovery.active = true
	hostRecovery.Unlock()
	shellWindow.beginExclusiveQuit()
	locale, stateDir, runtimeDir, node := a.nativeLocale(), a.stateDir, a.runtimeDir, a.node
	detail := failure.Error()
	go func() {
		report := beginHostDiagnostic(func() (string, error) { return writeHostDiagnostic(stateDir, path, runtimeDir, node, failure) })
		report.wait(time.Second)
		message := nativeDesktopText(locale, "fatalSummary")
		for {
			status := report.snapshot()
			text, buttons := hostRecoveryPresentation(detail, locale, status)
			reportButton := -1
			if status.pending || status.err == nil {
				reportButton = len(buttons) - 1
			}
			result, err := mygo.Dialog.Message(mygo.MessageOptions{Type: mygo.MessageError, Title: nativeDesktopText(locale, "startupFailed"), Message: message, Detail: text, Buttons: buttons, DefaultButton: 1, CancelButton: 0})
			if err != nil {
				return
			}
			if reportButton >= 0 && result.Button == reportButton {
				report.wait(time.Second)
				status = report.snapshot()
				if !status.pending && status.err == nil {
					if err := revealDiagnosticReport(status.path); err != nil {
						message = nativeDesktopText(locale, "reportRevealFailed")
					} else {
						message = nativeDesktopText(locale, "reportShareHint")
					}
				}
				continue
			}
			cliManagementOperation.Lock()
			cliManagementOperation.stopping = true
			cliManagementOperation.Unlock()
			a.waitCLIManagement()
			err = a.shutdownHostsForRestart()
			if result.Button == 0 {
				mygo.RunOnMain(func() { finishDesktopShutdown(mygo.App.Quit) })
				return
			}
			if err == nil && result.Button == 2 {
				err = disableRecoveryPlugins(node, runtimeDir, stateDir)
			}
			if err != nil {
				message, detail = nativeDesktopText(locale, "recoveryOperationFailed"), err.Error()
				continue
			}
			mygo.RunOnMain(func() { finishDesktopShutdown(func() { mygo.App.Relaunch(os.Args[1:]...) }) })
			return
		}
	}()
}

type hostDiagnosticStatus struct {
	path    string
	err     error
	pending bool
}

type hostDiagnosticWrite struct {
	done   chan struct{}
	status hostDiagnosticStatus
}

func beginHostDiagnostic(write func() (string, error)) *hostDiagnosticWrite {
	report := &hostDiagnosticWrite{done: make(chan struct{})}
	go func() {
		report.status.path, report.status.err = write()
		close(report.done)
	}()
	return report
}

func (report *hostDiagnosticWrite) wait(deadline time.Duration) {
	timer := time.NewTimer(deadline)
	defer timer.Stop()
	select {
	case <-report.done:
	case <-timer.C:
	}
}

func (report *hostDiagnosticWrite) snapshot() hostDiagnosticStatus {
	select {
	case <-report.done:
		return report.status
	default:
		return hostDiagnosticStatus{pending: true}
	}
}

func hostRecoveryPresentation(detail, locale string, status hostDiagnosticStatus) (string, []string) {
	reportLine := nativeDesktopText(locale, "reportPending")
	if !status.pending {
		reportLine = nativeDesktopText(locale, "reportUnavailable")
		if status.err == nil {
			reportLine = strings.ReplaceAll(nativeDesktopText(locale, "reportWrittenTo"), "{path}", status.path)
		}
	}
	buttons := []string{nativeDesktopText(locale, "exitApplication"), nativeDesktopText(locale, "restartApplication")}
	addressInUse := strings.Contains(detail, "listen EADDRINUSE")
	if !addressInUse {
		buttons = append(buttons, nativeDesktopText(locale, "disableThirdPartyPlugins"))
	}
	if status.pending || status.err == nil {
		buttons = append(buttons, nativeDesktopText(locale, "getDiagnosticReport"))
	}
	if addressInUse {
		return nativeDesktopText(locale, "startupAddressInUse") + "\n\n" + reportLine, buttons
	}
	suffix := "\n\n" + reportLine + "\n\n" + nativeDesktopText(locale, "startupReinstallAdvice")
	text := recoveryDialogDetail(detail, locale)
	budget := max(0, 1200-len([]rune(suffix)))
	if runes := []rune(text); len(runes) > budget {
		text = string(runes[len(runes)-budget:])
	}
	return text + suffix, buttons
}

func finishDesktopShutdown(finish func()) {
	shellWindow.mu.Lock()
	shellWindow.quitConfirmed = true
	tray := shellWindow.tray
	shellWindow.tray = nil
	shellWindow.mu.Unlock()
	if tray != nil {
		tray.Destroy()
	}
	finish()
}

func recoveryDialogDetail(text, locale string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	shortened := false
	if len(lines) > 8 {
		lines = lines[len(lines)-8:]
		shortened = true
	}
	runes := []rune(strings.Join(lines, "\n"))
	if len(runes) > 900 {
		runes = runes[len(runes)-900:]
		shortened = true
	}
	if shortened {
		return nativeDesktopText(locale, "diagnosticTruncated") + "\n" + string(runes)
	}
	return string(runes)
}

func writeHostDiagnostic(stateDir, project, runtimeDir, node string, failure error) (string, error) {
	dir := filepath.Join(appLogDir(stateDir), "diagnostics")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	report := struct {
		Version  string `json:"version"`
		Time     string `json:"time"`
		Platform string `json:"platform"`
		Project  string `json:"project"`
		Runtime  string `json:"runtime"`
		Node     string `json:"node"`
		Failure  string `json:"failure"`
	}{appVersion, time.Now().UTC().Format(time.RFC3339Nano), runtime.GOOS + "/" + runtime.GOARCH, project, runtimeDir, node, failure.Error()}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "host-*.json")
	if err != nil {
		return "", err
	}
	if err := f.Chmod(0600); err != nil {
		_ = f.Close()
		return "", err
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	_ = pruneHostDiagnostics(stateDir, 10)
	return f.Name(), nil
}

var hostDiagnosticName = regexp.MustCompile(`^host-[0-9]+\.json$`)
var hostDiagnosticPrune sync.Mutex

func pruneHostDiagnostics(stateDir string, retained int) error {
	hostDiagnosticPrune.Lock()
	defer hostDiagnosticPrune.Unlock()
	dir := filepath.Join(appLogDir(stateDir), "diagnostics")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	type report struct {
		name     string
		modified time.Time
	}
	var reports []report
	for _, entry := range entries {
		if !hostDiagnosticName.MatchString(entry.Name()) || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		reports = append(reports, report{entry.Name(), info.ModTime()})
	}
	sort.Slice(reports, func(i, j int) bool {
		if reports[i].modified.Equal(reports[j].modified) {
			return reports[i].name > reports[j].name
		}
		return reports[i].modified.After(reports[j].modified)
	})
	var failures error
	for _, report := range reports[min(len(reports), max(0, retained)):] {
		failures = errors.Join(failures, os.Remove(filepath.Join(dir, report.name)))
	}
	return failures
}

func revealDiagnosticReport(path string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("explorer.exe", "/select,"+path)
	case "darwin":
		command = exec.Command("open", "-R", path)
	default:
		command = exec.Command("xdg-open", filepath.Dir(path))
	}
	return command.Start()
}

func disableRecoveryPlugins(node, runtimeDir, stateDir string) error {
	if node == "" || runtimeDir == "" || stateDir == "" {
		return errors.New("recovery requires the configured Node, runtime and data directory")
	}
	dir := filepath.Join(stateDir, "recovery")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	worker := filepath.Join(dir, "disable-plugins.mjs")
	if err := os.WriteFile(worker, recoveryWorker, 0600); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, node, worker, runtimeDir, stateDir)
	command.Env = cliCommandEnvironment()
	command.SysProcAttr = hiddenCommandAttr()
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("plugin recovery failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return os.WriteFile(filepath.Join(dir, "last-result.json"), output, 0600)
}
