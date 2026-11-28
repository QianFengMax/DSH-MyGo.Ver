package openinapp

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// pathToken is the catalog's launch-argument token that carries the workspace
// directory (PATH_TOKEN in packages/host/open-in-app/src/catalog.ts).
const pathToken = "{path}"

// LocalOpener is the Opener that probes this machine itself and launches what
// it found, following the official host resolver's Windows and macOS entries
// (catalog.ts platform specs and resolver.ts locators). It exists because the
// official detection is host-local work: a Go desktop that serves the shell
// without a Node host repeats it instead of asking a host that is not there.
//
// Windows executable sources and macOS application bundles are supported.
// Linux resolution is not implemented by this desktop adapter.
//
// Resolution runs once per opener, like the host's once-per-process pass, and a
// launch whose executable vanished re-resolves that one entry and retries once,
// as the official open route does.
type LocalOpener struct {
	internals localInternals

	// mu guards the resolution pass; concurrent callers share the one pass.
	mu           sync.Mutex
	resolved     map[string]resolvedApp
	resolvedOnce bool
}

// resolvedApp is one detected entry: the value a menu renders and the launcher
// a launch uses.
type resolvedApp struct {
	app    App
	launch localLaunch
	icon   *localIconCache
}

// localLaunch is one verified launcher. `shellOpen` marks the file-manager
// entries, which the official catalog launches through the OS shell's open verb
// instead of a direct spawn ("a direct explorer.exe <dir> spawn does not
// reliably raise a window", catalog.ts).
type localLaunch struct {
	shellOpen   bool
	command     string
	args        []string
	env         []string
	windowsHide bool
	iconPath    string
	fallback    *localLaunch
}

// localInternals is the platform seam: every host command, PATH lookup, and
// process start is injectable so tests never touch the machine.
type localInternals struct {
	platform          string
	env               map[string]string
	home              string
	runHostCommand    func(ctx context.Context, name string, args ...string) (string, error)
	runLaunch         func(ctx context.Context, launch localLaunch) error
	resolveExecutable func(name string) (string, error)
	applicationRoots  []string
}

// NewLocalOpener returns an opener that probes and launches applications on
// this machine.
func NewLocalOpener() *LocalOpener {
	return newLocalOpener(localInternals{
		platform:          runtime.GOOS,
		env:               environment(os.Environ()),
		home:              homeDirectory(),
		runHostCommand:    runHostCommand,
		runLaunch:         launchProcess,
		resolveExecutable: exec.LookPath,
	})
}

// newLocalOpener completes the seam's defaults.
func newLocalOpener(internals localInternals) *LocalOpener {
	if internals.env == nil {
		internals.env = environment(os.Environ())
	}
	if internals.home == "" {
		internals.home = homeDirectory()
	}
	if internals.runHostCommand == nil {
		internals.runHostCommand = runHostCommand
	}
	if internals.runLaunch == nil {
		internals.runLaunch = launchProcess
	}
	if internals.resolveExecutable == nil {
		internals.resolveExecutable = exec.LookPath
	}
	if internals.applicationRoots == nil {
		internals.applicationRoots = []string{"/Applications", filepath.Join(internals.home, "Applications")}
	}
	return &LocalOpener{internals: internals}
}

// List answers the applications this machine actually has, in catalog order.
func (o *LocalOpener) List(ctx context.Context) ([]App, error) {
	resolved, err := o.resolution(ctx)
	if err != nil {
		return nil, err
	}
	apps := make([]App, 0, len(resolved))
	for _, entry := range localCatalogFor(o.internals.platform) {
		if found, ok := resolved[entry.id]; ok {
			apps = append(apps, found.app)
		}
	}
	return apps, nil
}

// Open launches appID on target. Validation follows the official open route in
// this order: the application must be catalogued and available, then the target
// must be a non-empty absolute path, then it must name an existing directory.
//
// The route adds no containment check: an absolute path containing ".." is
// accepted once the operating system resolves it to a directory, and this
// implementation keeps that behavior rather than inventing a stricter rule.
func (o *LocalOpener) Open(ctx context.Context, appID, target string) error {
	resolved, err := o.resolution(ctx)
	if err != nil {
		return err
	}
	found, ok := resolved[appID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownApp, appID)
	}
	if err := validateTarget(target); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	launch := found.launch.withTarget(target)
	if launchErr := o.runLocalLaunch(ctx, launch); launchErr != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if !errors.Is(launchErr, fs.ErrNotExist) {
			return fmt.Errorf("%w: %s: %w", ErrLaunchFailed, appID, launchErr)
		}
		// The verified launcher is gone (uninstalled since resolution): refresh
		// this one entry and retry once, then drop it from later lists.
		fresh, stillThere := o.refresh(ctx, appID)
		if !stillThere {
			return fmt.Errorf("%w: %s: %w", ErrLaunchFailed, appID, launchErr)
		}
		if retryErr := o.runLocalLaunch(ctx, fresh.launch.withTarget(target)); retryErr != nil {
			return fmt.Errorf("%w: %s: %w", ErrLaunchFailed, appID, retryErr)
		}
	}
	return nil
}

// resolution runs the detection pass once and shares it with concurrent
// callers.
func (o *LocalOpener) resolution(ctx context.Context) (map[string]resolvedApp, error) {
	if ctx == nil {
		// Shell views can render before a window exists; a missing context means
		// "no cancellation", not a nil dereference.
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.resolvedOnce {
		return o.resolved, nil
	}
	probed := o.probe(ctx)
	if err := ctx.Err(); err != nil {
		// A cancelled pass may have resolved only part of the catalog; keep it
		// out of the cache so the next call probes again.
		return nil, err
	}
	o.resolved = probed
	o.resolvedOnce = true
	return o.resolved, nil
}

// probe resolves every catalog entry against this machine.
func (o *LocalOpener) probe(ctx context.Context) map[string]resolvedApp {
	resolved := make(map[string]resolvedApp, len(localCatalog))
	if o.internals.platform != platformWindows && o.internals.platform != platformDarwin {
		return resolved
	}
	// A detection child that cannot answer (blocked, hung, or missing) must not
	// stall the render that reads the capability list. The partial result is
	// cached by resolution, so the next read does not re-probe.
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	registry := &registryReader{internals: o.internals}
	for _, entry := range localCatalogFor(o.internals.platform) {
		launch, found := o.locate(ctx, entry, registry)
		if !found {
			continue
		}
		app, known := appFor(entry.id)
		if !known {
			continue
		}
		resolved[entry.id] = resolvedApp{app: app, launch: launch, icon: &localIconCache{}}
	}
	return resolved
}

// refresh re-resolves one entry after a missing launcher, replacing or removing
// its resolution in place.
func (o *LocalOpener) refresh(ctx context.Context, appID string) (resolvedApp, bool) {
	if err := ctx.Err(); err != nil {
		return resolvedApp{}, false
	}
	entry, known := localEntryFor(o.internals.platform, appID)
	if !known {
		return resolvedApp{}, false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	registry := &registryReader{internals: o.internals}
	launch, found := o.locate(ctx, entry, registry)
	if !found {
		delete(o.resolved, appID)
		return resolvedApp{}, false
	}
	app, _ := appFor(appID)
	fresh := resolvedApp{app: app, launch: launch, icon: &localIconCache{}}
	o.resolved[appID] = fresh
	return fresh, true
}

// validateTarget applies the official open route's path rules.
func validateTarget(target string) error {
	if target == "" || !filepath.IsAbs(target) {
		return fmt.Errorf("%w: %q", ErrInvalidTarget, target)
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("%w: %q", ErrTargetNotFound, target)
	}
	return nil
}

// withTarget substitutes the directory token into the launch argv, appending
// the directory when no argument carries one (launchArgs in resolver.ts). The
// target string itself is never cleaned or rewritten, matching the official
// launcher.
func (l localLaunch) withTarget(target string) localLaunch {
	out := l
	if l.fallback != nil {
		fallback := l.fallback.withTarget(target)
		out.fallback = &fallback
	}
	if l.shellOpen {
		out.command, out.args = shellOpenCommand(target)
		return out
	}
	carries := false
	for _, arg := range l.args {
		if strings.Contains(arg, pathToken) {
			carries = true
			break
		}
	}
	if !carries {
		out.args = append(append([]string{}, l.args...), target)
		return out
	}
	out.args = make([]string, len(l.args))
	for index, arg := range l.args {
		out.args[index] = strings.ReplaceAll(arg, pathToken, target)
	}
	return out
}

// launchProcess starts one detached application. The child keeps the scrubbed
// environment, holds no stdio pipe, and outlives this process; the caller's
// context is checked before the start and never kills the child afterwards,
// because the official launcher does not kill either.
func launchProcess(ctx context.Context, launch localLaunch) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	command := exec.Command(launch.command, launch.args...)
	command.Env = childEnv(launch.env)
	command.SysProcAttr = detachedProcAttr(launch.windowsHide)
	if err := command.Start(); err != nil {
		return err
	}
	// Official launchWatchMs: an application that exits immediately with a
	// failure is reported instead of pretending the handoff succeeded. Explorer
	// exits 1 on a normal shell-open, which the official launcher also ignores.
	const launchWatch = 700 * time.Millisecond
	exited := make(chan error, 1)
	go func() { exited <- command.Wait() }()
	select {
	case err := <-exited:
		if err == nil {
			return nil
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && strings.EqualFold(filepath.Base(command.Path), "explorer.exe") && exitErr.ExitCode() == 1 {
			return nil
		}
		return fmt.Errorf("openinapp: launcher exited: %w", err)
	case <-time.After(launchWatch):
		return command.Process.Release()
	}
}

// runHostCommand runs one bounded host command (reg.exe) with a hidden window,
// as the official resolver runs its own detection commands.
func runHostCommand(ctx context.Context, name string, args ...string) (string, error) {
	command := exec.CommandContext(ctx, name, args...)
	// A detached grandchild that inherited the pipe cannot keep Wait alive.
	command.WaitDelay = 2 * time.Second
	command.SysProcAttr = hiddenProcAttr()
	output, err := command.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// environment turns a process environment list into a name-value map.
func environment(entries []string) map[string]string {
	env := make(map[string]string, len(entries))
	for _, entry := range entries {
		name, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		env[name] = value
	}
	return env
}

// homeDirectory is the directory the catalog's "~/" candidates expand against.
func homeDirectory() string {
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return ""
}

// childEnv is the launched application's environment: the parent environment
// minus credential-shaped names and minus every DSH_ name, plus the adapter's
// explicit entries. It mirrors scrubbedParentEnv
// (packages/subprocess/subprocess/src/index.ts: SENSITIVE_ENV_PATTERN
// /KEY|PASSWORD|SECRET|TOKEN/i, case-insensitive, and the DSH_ prefix), plus the
// launcher's own ELECTRON_RUN_AS_NODE removal: the Desktop runs this process
// with ELECTRON_RUN_AS_NODE=1, and inheriting it starts Electron applications
// such as VS Code in Node mode (resolver.ts, launchDetachedApp).
func childEnv(explicit []string) []string {
	parent := os.Environ()
	env := make([]string, 0, len(parent)+len(explicit))
	for _, entry := range parent {
		name, _, _ := strings.Cut(entry, "=")
		if sensitiveEnvName(name) || strings.HasPrefix(strings.ToUpper(name), "DSH_") ||
			strings.EqualFold(name, "ELECTRON_RUN_AS_NODE") {
			continue
		}
		env = append(env, entry)
	}
	return append(env, explicit...)
}

// sensitiveEnvName reports a credential-shaped environment name.
func sensitiveEnvName(name string) bool {
	upper := strings.ToUpper(name)
	return strings.Contains(upper, "KEY") || strings.Contains(upper, "PASSWORD") ||
		strings.Contains(upper, "SECRET") || strings.Contains(upper, "TOKEN")
}
