package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

// The PATH algorithm is an unchanged copy of the official Electron Desktop's
// apps/desktop/scripts/command-path.ps1. The JS adapter only supplies MyGo's
// Node/public-CLI carrier when runtime/cli/command-manager.js is not packaged.
//
//go:embed official_cli_command_path.ps1 official_cli_command_worker.mjs
var cliManagementSources embed.FS

var cliFingerprint = regexp.MustCompile(`^[a-f0-9]{64}$`)
var cliPrivateEnvironment = regexp.MustCompile(`(?i)KEY|SECRET|TOKEN|PASSWORD|^NODE_OPTIONS$|^NODE_PATH$`)

// One process-wide operation matches DesktopCommandManager.show()/idle().
var cliManagementOperation struct {
	sync.Mutex
	done     chan struct{}
	stopping bool
}

type cliCommandState struct {
	Fingerprint      string
	Managed          bool
	Available        bool
	Destination      string
	Launcher         string
	Target           *string
	ActiveCommand    *string
	Backup           *string
	PreservedBackup  *string
	Occupied         bool
	SelectionUnknown bool
}

type cliCommandError struct {
	Code    string
	Message string
}

func (e *cliCommandError) Error() string { return e.Message }

// showCLIManagement is called by the native application menu, on the UI thread.
// All workers and blocking native dialogs run away from that thread.
func (a *desktop) showCLIManagement() {
	if a.window == nil || a.cliManagementQuitting() {
		return
	}
	cliManagementOperation.Lock()
	if cliManagementOperation.done != nil || cliManagementOperation.stopping {
		cliManagementOperation.Unlock()
		return
	}
	done := make(chan struct{})
	cliManagementOperation.done = done
	cliManagementOperation.Unlock()

	a.loadClientPreferences()
	messages := cliManagementMessages(a.nativeLocale())
	root, node, stateDir := a.runtimeDir, a.node, a.stateDir
	parent := a.window
	installing := a.settings.updateStatus == "installing"
	go func() {
		defer func() {
			cliManagementOperation.Lock()
			close(done)
			cliManagementOperation.done = nil
			cliManagementOperation.Unlock()
		}()
		show := func(options mygo.MessageOptions) (int, error) {
			if a.cliManagementQuitting() {
				return -1, nil
			}
			options.Parent = parent
			options.Title = messages["cliCommandTitle"]
			result, err := mygo.Dialog.Message(options)
			return result.Button, err
		}
		if installing {
			_, _ = show(mygo.MessageOptions{Type: mygo.MessageInfo, Message: messages["cliCommandUpdating"], Buttons: []string{messages["cliCommandClose"]}})
			return
		}
		worker, cleanup, err := resolveCLICommandWorker(root, node, stateDir)
		if err == nil {
			defer cleanup()
			err = a.runCLIManagement(worker, messages, show)
		}
		if err != nil && !a.cliManagementQuitting() {
			code := "EIO"
			var failure *cliCommandError
			if errors.As(err, &failure) {
				code = failure.Code
			}
			if code == "ECANCELED" {
				return
			}
			if code == "EINSTALLLOCATION" {
				_, _ = show(mygo.MessageOptions{Type: mygo.MessageInfo, Message: messages["cliCommandInstallApp"], Buttons: []string{messages["cliCommandClose"]}})
				return
			}
			message := messages["cliCommandFailed"]
			if code == "ESTALE" {
				message = messages["cliCommandChanged"]
			} else if code == "EOWNERSHIP" {
				message = messages["cliCommandOwnershipError"]
			}
			_, _ = show(mygo.MessageOptions{Type: mygo.MessageError, Message: message,
				Detail: code + ": " + err.Error(), Buttons: []string{messages["cliCommandClose"]}})
		}
	}()
}

// waitCLIManagement must run on a goroutine: native dialogs still need the main
// thread while an updater waits for the user's already-started operation.
func (a *desktop) waitCLIManagement() {
	cliManagementOperation.Lock()
	done := cliManagementOperation.done
	cliManagementOperation.Unlock()
	if done != nil {
		<-done
	}
}

func (a *desktop) cliManagementQuitting() bool {
	if (a.ctx != nil && a.ctx.Err() != nil) || shellWindow.quitting() {
		return true
	}
	cliManagementOperation.Lock()
	defer cliManagementOperation.Unlock()
	return cliManagementOperation.stopping
}

func (a *desktop) runCLIManagement(worker cliCommandWorker, messages map[string]string, show func(mygo.MessageOptions) (int, error)) error {
	state, err := worker.inspect()
	if err != nil || a.cliManagementQuitting() {
		return err
	}
	presentation := presentCLIManagement(state, messages)
	if worker.publicCLI {
		presentation.Detail += "\n\n" + messages["npmCarrier"]
	}
	choice, err := show(presentation)
	if err != nil || a.cliManagementQuitting() {
		return err
	}
	operation := ""
	if state.Managed {
		if choice == 1 {
			operation = "install"
		} else if choice == 2 {
			operation = "remove"
		}
	} else if choice == 0 {
		operation = "install"
	}
	if operation == "" {
		return nil
	}
	ownsSelection := state.Managed && (state.ActiveCommand == nil || sameCLICommand(*state.ActiveCommand, state.Destination))
	if operation == "install" && (state.SelectionUnknown || (!ownsSelection && (state.Occupied || state.ActiveCommand != nil))) {
		detail := messages["cliCommandSelectionUnknown"]
		if !state.SelectionUnknown {
			path := state.Destination
			if state.ActiveCommand != nil {
				path = *state.ActiveCommand
			}
			detail = cliPathMessage(messages["cliCommandSelected"], path)
		}
		choice, err = show(mygo.MessageOptions{Type: mygo.MessageWarning, Message: messages["cliCommandSwitch"],
			Detail:  detail + "\n\n" + messages["cliCommandPreserve"],
			Buttons: []string{messages["cliCommandContinue"], messages["cancel"]}, DefaultButton: 1, CancelButton: 1})
		if err != nil || choice != 0 || a.cliManagementQuitting() {
			return err
		}
	}
	// The updater may have started while the user reviewed the state. Read its
	// UI-owned flag on the UI thread before starting a mutation.
	installing := false
	mygo.RunOnMain(func() { installing = a.settings.updateStatus == "installing" })
	if a.cliManagementQuitting() {
		return nil
	}
	if installing {
		_, err = show(mygo.MessageOptions{Type: mygo.MessageInfo, Message: messages["cliCommandUpdating"], Buttons: []string{messages["cliCommandClose"]}})
		return err
	}
	result, err := worker.run(operation, state.Fingerprint, false)
	if err != nil || a.cliManagementQuitting() {
		return err
	}
	current, err := worker.inspect()
	if err != nil || a.cliManagementQuitting() {
		return err
	}
	message, detail := messages["cliCommandInstalled"], []string{messages["cliCommandNewTerminal"]}
	kind := mygo.MessageInfo
	if operation == "remove" {
		message = messages["cliCommandRemoved"]
		if state.Backup != nil && state.Managed {
			detail = []string{messages["cliCommandPreviousRestored"]}
		} else {
			detail = []string{messages["cliCommandOtherKept"]}
		}
	} else {
		if current.ActiveCommand != nil && !sameCLICommand(*current.ActiveCommand, current.Destination) {
			kind = mygo.MessageWarning
			detail = append(detail, cliPathMessage(messages["cliCommandSelected"], *current.ActiveCommand), messages["cliCommandShadowed"])
		}
		if current.SelectionUnknown {
			detail = append(detail, messages["cliCommandSelectionUnknown"])
		}
	}
	if result.PreservedBackup != nil {
		detail = append(detail, cliPathMessage(messages["cliCommandBackupKept"], *result.PreservedBackup))
	}
	_, err = show(mygo.MessageOptions{Type: kind, Message: message, Detail: strings.Join(detail, "\n\n"), Buttons: []string{messages["cliCommandClose"]}})
	return err
}

func cliPathMessage(text, path string) string { return strings.Replace(text, "{path}", path, 1) }

func sameCLICommand(left, right string) bool {
	left, right = filepath.Clean(left), filepath.Clean(right)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(left, right)
	}
	return left == right
}

// Button positions and defaults are the official presentCommandManagement
// indices: Close/Repair/Remove or Install/Cancel, with Cancel on takeover.
func presentCLIManagement(state cliCommandState, messages map[string]string) mygo.MessageOptions {
	detail := []string{cliPathMessage(messages["cliCommandLocation"], state.Destination)}
	if state.ActiveCommand != nil {
		detail = append(detail, cliPathMessage(messages["cliCommandSelected"], *state.ActiveCommand))
	}
	if state.Target != nil {
		detail = append(detail, cliPathMessage(messages["cliCommandTarget"], *state.Target))
	}
	kind := mygo.MessageInfo
	if state.ActiveCommand != nil && !sameCLICommand(*state.ActiveCommand, state.Destination) {
		kind = mygo.MessageWarning
		detail = append(detail, messages["cliCommandShadowed"])
	}
	if state.SelectionUnknown {
		detail = append(detail, messages["cliCommandSelectionUnknown"])
	}
	options := mygo.MessageOptions{Type: kind, Message: messages["cliCommandNotInstalled"], Detail: strings.Join(detail, "\n\n"),
		Buttons: []string{messages["cliCommandInstall"], messages["cancel"]}, DefaultButton: 0, CancelButton: 1}
	if state.Managed {
		options.Message = messages["cliCommandInstalled"]
		if !state.Available {
			options.Message = messages["cliCommandBroken"]
		}
		options.Buttons = []string{messages["cliCommandClose"], messages["cliCommandRepair"], messages["cliCommandRemove"]}
		options.CancelButton = 0
	}
	return options
}

type cliCommandWorker struct {
	node, entry string
	// Only the npm carrier has extra arguments. Packaged workers retain their
	// original entry/operation/fingerprint protocol and fixed resource paths.
	carrierArgs []string
	publicCLI   bool
}

func resolveCLICommandWorker(root, node, stateDir string) (cliCommandWorker, func(), error) {
	var candidates []string
	if root != "" {
		absolute, err := filepath.Abs(root)
		if err != nil {
			return cliCommandWorker{}, nil, err
		}
		for candidate, depth := absolute, 0; depth < 7; depth++ {
			candidates = append(candidates, candidate)
			parent := filepath.Dir(candidate)
			if parent == candidate {
				break
			}
			candidate = parent
		}
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "resources"), filepath.Dir(exe))
		if runtime.GOOS == "darwin" {
			candidates = append(candidates, filepath.Clean(filepath.Join(filepath.Dir(exe), "..", "Resources")))
		}
	}
	for _, resources := range candidates {
		entry := filepath.Join(resources, "runtime", "cli", "command-manager.js")
		if !cliRegularFile(entry) {
			continue
		}
		name := "node"
		if runtime.GOOS == "windows" {
			name = "node.exe"
		}
		packagedNode := filepath.Join(resources, "runtime", "primary-runtime", "dependencies", "node", "bin", name)
		if !cliRegularFile(packagedNode) {
			return cliCommandWorker{}, nil, &cliCommandError{"ENOENT", "The packaged command manager has no primary Node runtime: " + packagedNode}
		}
		if runtime.GOOS == "windows" && !cliRegularFile(filepath.Join(resources, "runtime", "cli", "command-path.ps1")) {
			return cliCommandWorker{}, nil, &cliCommandError{"ENOENT", "The packaged command manager is missing runtime/cli/command-path.ps1."}
		}
		if runtime.GOOS == "darwin" && !strings.Contains(filepath.ToSlash(resources), "/Applications/") {
			return cliCommandWorker{}, nil, &cliCommandError{"EINSTALLLOCATION", "Install Desktop in your Applications folder before managing the dsh command."}
		}
		return cliCommandWorker{node: packagedNode, entry: entry}, func() {}, nil
	}
	if runtime.GOOS != "windows" {
		return cliCommandWorker{}, nil, &cliCommandError{"EUNSUPPORTED", "The installed runtime does not contain runtime/cli/command-manager.js; the public npm CLI carrier is currently available on Windows only."}
	}
	if root == "" || stateDir == "" {
		return cliCommandWorker{}, nil, &cliCommandError{"ENOENT", "No installed DSH runtime or application state directory is configured."}
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return cliCommandWorker{}, nil, err
	}
	stateDir, err = filepath.Abs(stateDir)
	if err != nil {
		return cliCommandWorker{}, nil, err
	}
	if node == "" {
		node = discoverNode()
	}
	if node == "" {
		return cliCommandWorker{}, nil, &cliCommandError{"ENOENT", "The configured Node runtime is unavailable."}
	}
	node, err = exec.LookPath(node)
	if err != nil {
		return cliCommandWorker{}, nil, err
	}
	node, err = filepath.Abs(node)
	if err != nil {
		return cliCommandWorker{}, nil, err
	}
	packageDir := filepath.Join(root, "node_modules", "@deepseek-ai", "dsh")
	entry := filepath.Join(packageDir, "lib", "bin.js")
	// The worker validates this package's public bin before an install. Keep
	// inspection/removal available when an already-registered CLI is missing.
	// Runtime-specific immutable launchers leave the previous command intact
	// while the official PATH worker changes which installation it owns.
	digest := sha256.Sum256([]byte(node + "\x00" + entry))
	directory := filepath.Join(stateDir, "cli", hex.EncodeToString(digest[:16]), "bin")
	temp, err := os.MkdirTemp("", "dsh-mygo-command-")
	if err != nil {
		return cliCommandWorker{}, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(temp) }
	for _, name := range []string{"official_cli_command_path.ps1", "official_cli_command_worker.mjs"} {
		data, err := cliManagementSources.ReadFile(name)
		if err == nil {
			err = os.WriteFile(filepath.Join(temp, name), data, 0o600)
		}
		if err != nil {
			cleanup()
			return cliCommandWorker{}, nil, err
		}
	}
	worker := cliCommandWorker{node: node, entry: filepath.Join(temp, "official_cli_command_worker.mjs"), publicCLI: true,
		carrierArgs: []string{directory, node, entry, filepath.Join(temp, "official_cli_command_path.ps1")}}
	return worker, cleanup, nil
}

func cliRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// cliOutput keeps the official worker's 64 KiB process-output bound.
type cliOutput struct {
	buffer   bytes.Buffer
	exceeded bool
}

func (b *cliOutput) Write(value []byte) (int, error) {
	if b.buffer.Len()+len(value) > 65536 {
		b.exceeded = true
		return 0, errors.New("command-manager output exceeded its limit")
	}
	return b.buffer.Write(value)
}
func (b *cliOutput) Bytes() []byte  { return b.buffer.Bytes() }
func (b *cliOutput) String() string { return b.buffer.String() }

func cliCommandEnvironment() []string {
	env := make([]string, 0)
	for _, pair := range os.Environ() {
		name, _, _ := strings.Cut(pair, "=")
		if !cliPrivateEnvironment.MatchString(name) {
			env = append(env, pair)
		}
	}
	return env
}

func (w cliCommandWorker) run(operation, expected string, elevated bool) (cliCommandState, error) {
	if operation != "inspect" && operation != "install" && operation != "remove" {
		return cliCommandState{}, &cliCommandError{"EINVAL", "Invalid command-management operation."}
	}
	if operation != "inspect" && !cliFingerprint.MatchString(expected) {
		return cliCommandState{}, &cliCommandError{"EINVAL", "Missing command confirmation."}
	}
	args := []string{w.entry, operation}
	if expected != "" || w.publicCLI {
		args = append(args, expected)
	}
	args = append(args, w.carrierArgs...)
	// A started worker is allowed to settle even when quitting begins, matching
	// DesktopCommandManager.idle(); UI cancellation never interrupts registry IO.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, w.node, args...)
	command.Env = cliCommandEnvironment()
	command.SysProcAttr = hiddenCommandAttr()
	if elevated {
		appleScript := "on run argv\nset cmd to \"/usr/bin/env -i \" & quoted form of (item 1 of argv) & \" \" & quoted form of (item 2 of argv) & \" \" & quoted form of (item 3 of argv) & \" \" & quoted form of (item 4 of argv)\ndo shell script cmd with administrator privileges\nend run"
		command = exec.Command("/usr/bin/osascript", "-e", appleScript, w.node, w.entry, operation, expected)
		command.Env = cliCommandEnvironment()
	}
	var stdout, stderr cliOutput
	command.Stdout, command.Stderr = &stdout, &stderr
	command.WaitDelay = time.Second
	err := command.Run()
	if elevated && err != nil && regexp.MustCompile(`\(-128\)\s*$`).MatchString(stderr.String()) {
		return cliCommandState{}, &cliCommandError{"ECANCELED", "Command authorization was cancelled."}
	}
	text := bytes.TrimSpace(stdout.Bytes())
	if stdout.exceeded || stderr.exceeded || (err != nil && (len(text) == 0 || text[0] != '{')) {
		return cliCommandState{}, &cliCommandError{"EIO", "Command-manager process failed."}
	}
	var response struct {
		OK      *bool           `json:"ok"`
		Code    string          `json:"code"`
		Message string          `json:"message"`
		State   json.RawMessage `json:"state"`
	}
	if json.Unmarshal(text, &response) != nil || response.OK == nil {
		return cliCommandState{}, &cliCommandError{"EIO", "Invalid command-manager response."}
	}
	if !*response.OK {
		if !elevated && runtime.GOOS == "darwin" && operation != "inspect" && (response.Code == "EACCES" || response.Code == "EPERM") {
			return w.run(operation, expected, true)
		}
		if response.Code == "" {
			response.Code = "EIO"
		}
		if response.Message == "" {
			response.Message = "Command management failed."
		}
		return cliCommandState{}, &cliCommandError{response.Code, response.Message}
	}
	return parseCLICommandState(response.State)
}

func parseCLICommandState(data []byte) (cliCommandState, error) {
	var value struct {
		Fingerprint     string  `json:"fingerprint"`
		Managed         *bool   `json:"managed"`
		Available       *bool   `json:"available"`
		Directory       *string `json:"directory"`
		Destination     string  `json:"destination"`
		Launcher        string  `json:"launcher"`
		Kind            string  `json:"kind"`
		Target          *string `json:"target"`
		ActiveCommand   *string `json:"activeCommand"`
		Backup          *string `json:"backup"`
		PreservedBackup *string `json:"preservedBackup"`
	}
	invalid := &cliCommandError{"EIO", "Invalid command-manager response."}
	if json.Unmarshal(data, &value) != nil || !cliFingerprint.MatchString(value.Fingerprint) || value.Managed == nil || value.Available == nil {
		return cliCommandState{}, invalid
	}
	if runtime.GOOS == "windows" {
		if value.Directory != nil {
			value.Destination = filepath.Join(*value.Directory, "dsh.cmd")
		}
		value.Launcher = value.Destination
	}
	if !filepath.IsAbs(value.Destination) || !filepath.IsAbs(value.Launcher) {
		return cliCommandState{}, &cliCommandError{"EIO", "Invalid command-manager locations."}
	}
	occupied := value.Kind != "missing"
	if runtime.GOOS == "windows" {
		occupied = value.ActiveCommand != nil
	}
	return cliCommandState{Fingerprint: value.Fingerprint, Managed: *value.Managed, Available: *value.Available,
		Destination: value.Destination, Launcher: value.Launcher, Target: value.Target, ActiveCommand: value.ActiveCommand,
		Backup: value.Backup, PreservedBackup: value.PreservedBackup, Occupied: occupied}, nil
}

func (w cliCommandWorker) inspect() (cliCommandState, error) {
	state, err := w.run("inspect", "", false)
	if err != nil || runtime.GOOS != "darwin" {
		return state, err
	}
	// userInfo().shell and its login/interactive lookup mirror the official
	// shellCommand(); aliases or failed shells remain explicitly unknown.
	script := `const { userInfo } = require('node:os'); const { execFile } = require('node:child_process'); const shell = userInfo().shell; if (!shell) process.exit(1); execFile(shell, ['-ilc', "printf '\\0DSH_COMMAND\\0'; command -v dsh; printf '\\0'"], { timeout: 5000, maxBuffer: 65536 }, (error, stdout) => { if (error) process.exitCode = 1; else process.stdout.write(stdout) });`
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, w.node, "-e", script)
	command.Env = cliCommandEnvironment()
	var stdout, stderr cliOutput
	command.Stdout, command.Stderr = &stdout, &stderr
	command.WaitDelay = time.Second
	if command.Run() != nil || stdout.exceeded || stderr.exceeded {
		state.SelectionUnknown = true
		return state, nil
	}
	_, value, found := strings.Cut(stdout.String(), "\x00DSH_COMMAND\x00")
	if !found {
		state.SelectionUnknown = true
		return state, nil
	}
	value, _, _ = strings.Cut(value, "\x00")
	value = strings.TrimSpace(value)
	if value == "" {
		state.ActiveCommand = nil
		return state, nil
	}
	if !filepath.IsAbs(value) || strings.ContainsAny(value, "\r\n") {
		state.SelectionUnknown = true
		return state, nil
	}
	state.ActiveCommand = &value
	return state, nil
}

var cliManagementEN = cliManagementMessages("en")
var cliManagementZH = cliManagementMessages("zh")

func cliManagementMessages(locale string) map[string]string {
	source := nativeDesktopMessages(locale)
	messages := make(map[string]string, len(source)+1)
	for key, value := range source {
		messages[key] = value
	}
	messages["npmCarrier"] = cliCarrierMessages[officialLanguageID(locale)]
	if messages["npmCarrier"] == "" {
		messages["npmCarrier"] = cliCarrierMessages["en"]
	}
	return messages
}

var cliCarrierMessages = map[string]string{
	"en": "This runtime uses the installed official dsh CLI module. The Electron Desktop command carrier is not bundled.",
	"zh": "当前运行时使用已安装的官方 dsh CLI 模块，未包含 Electron Desktop 的命令载体。",
	"ja": "このランタイムはインストール済みの公式 dsh CLI モジュールを使用します。Electron Desktop のコマンドランチャーは含まれていません。",
	"es": "Este entorno usa el módulo oficial dsh CLI instalado. No incluye el lanzador de comandos de Electron Desktop.",
	"fr": "Cet environnement utilise le module officiel dsh CLI installé. Le lanceur de commandes Electron Desktop n’est pas inclus.",
	"de": "Diese Laufzeit verwendet das installierte offizielle dsh-CLI-Modul. Der Befehlsstarter von Electron Desktop ist nicht enthalten.",
	"ru": "Эта среда использует установленный официальный модуль dsh CLI. Средство запуска команд Electron Desktop не включено.",
	"pt": "Este ambiente usa o módulo oficial dsh CLI instalado. O iniciador de comandos do Electron Desktop não está incluído.",
}
