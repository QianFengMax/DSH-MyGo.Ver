package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
)

// Runtime updates install a packaged dsh release into a versioned directory
// under the data directory. The shell starts the host from that directory after
// a restart, so an installed version never replaces a runtime that is loaded.
const runtimeRegistry = "https://registry.npmmirror.com"

// runtimeInstallDir is the versioned installation target for a release.
func (a *desktop) runtimeInstallDir(version string) string {
	return filepath.Join(a.stateDir, "runtimes", version)
}

// npmCommand resolves the npm CLI next to the Node executable the shell runs.
func (a *desktop) npmCommand() string {
	name := "npm"
	if runtime.GOOS == "windows" {
		name += ".cmd"
	}
	if a.node != "" {
		candidate := filepath.Join(filepath.Dir(a.node), name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return name
}

// installRuntimeUpdate installs the checked version and records it as the
// runtime launched after the next restart.
func (a *desktop) installRuntimeUpdate() {
	version := a.settings.updateLatest
	if version == "" || a.settings.updateStatus == "installing" {
		return
	}
	target := a.runtimeInstallDir(version)
	a.settings.updateStatus, a.settings.updateError = "installing", ""
	if a.window != nil {
		a.window.Update(func() {})
	}
	npm := a.npmCommand()
	go func() {
		// Official Desktop prepareToQuit waits for commandManager.idle().
		a.waitCLIManagement()
		if a.cliManagementQuitting() {
			return
		}
		err := installRuntimePackage(npm, target, version)
		if a.window == nil {
			return
		}
		a.window.Update(func() {
			if err != nil {
				a.settings.updateStatus = "failed"
				a.settings.updateError = err.Error()
				return
			}
			a.settings.updateStatus = "ready"
			a.settings.pendingRuntimeDir = target
			// Persist the choice so the next launch uses the installed runtime.
			a.saveRuntimePreference(target)
		})
	}()
}

// saveRuntimePreference stores the runtime directory without disturbing the
// theme, locale and update fields already persisted in client preferences.
func (a *desktop) saveRuntimePreference(dir string) {
	a.loadClientPreferences()
	a.settings.runtimeDirPreference = dir
	a.saveClientPreferences()
}

// installRuntimePackage runs a production npm install of the packaged runtime.
func installRuntimePackage(npm, target, version string) error {
	if err := os.MkdirAll(target, 0o700); err != nil {
		return fmt.Errorf("安装更新失败，无法创建目录：%v", err)
	}
	manifest := map[string]any{
		"name":    "dsh-mygo-runtime",
		"private": true,
		"dependencies": map[string]string{
			"@deepseek-ai/dsh": version,
		},
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("安装更新失败：%v", err)
	}
	if err := os.WriteFile(filepath.Join(target, "package.json"), data, 0o600); err != nil {
		return fmt.Errorf("安装更新失败，无法写入清单：%v", err)
	}
	command := exec.Command(npm, "install", "--omit=dev", "--no-audit", "--no-fund", "--loglevel=error",
		"--registry="+runtimeRegistry)
	command.Dir = target
	command.SysProcAttr = hiddenCommandAttr()
	output, err := command.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if len(message) > 400 {
			message = message[len(message)-400:]
		}
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("安装更新失败：%s", message)
	}
	return nil
}

// restartWithPendingRuntime quits through the approved shutdown path, then
// relaunches after the old instance stops accepting second-instance arguments.
func (a *desktop) restartWithPendingRuntime() {
	target := a.settings.pendingRuntimeDir
	if target == "" || a.cliManagementQuitting() {
		return
	}
	args := make([]string, 0, len(os.Args))
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "-runtime" || os.Args[i] == "--runtime" {
			i++ // drop the flag and its value
			continue
		}
		if strings.HasPrefix(os.Args[i], "-runtime=") || strings.HasPrefix(os.Args[i], "--runtime=") {
			continue
		}
		args = append(args, os.Args[i])
	}
	args = append(args, "-runtime", target)
	a.requestQuitWithAction(func() { mygo.App.Relaunch(args...) })
}

// workingDirectory reports the launch directory of this process so a restart
// keeps the same relative-path behavior.
func workingDirectory() string {
	if dir, err := os.Getwd(); err == nil {
		return dir
	}
	return "."
}
