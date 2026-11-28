package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"debug/buildinfo"
	"debug/macho"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The application self-updater follows the desktop release flow rather than the
// runtime package updater in official_runtime_updater.go: a release manifest
// names the new shell binary, its SHA-256 and an optional mandatory minimum.
// Downloads stream to a staging file; installation swaps the running executable
// and relaunches. Without a configured manifest URL the old runtime updater is
// untouched.

// appUpdateManifest is the release feed for the shell binary.
type appUpdateManifest struct {
	Product   string `json:"product"`
	Format    string `json:"format,omitempty"`
	Target    string `json:"target,omitempty"`
	Version   string `json:"version"`
	URL       string `json:"url"`
	SHA256    string `json:"sha256"`
	Notes     string `json:"notes"`
	Mandatory *struct {
		MinVersion string `json:"minVersion"`
		Message    string `json:"message"`
	} `json:"mandatory"`
}

type appUpdateState struct {
	checking         bool
	downloading      bool
	ready            bool
	show             bool
	mandatory        bool
	version          string
	notes            string
	message          string
	error            string
	staged           string
	downloaded       int64
	installing       bool
	timer            *time.Timer
	polling          appUpdateScheduleConfig
	pollingDelay     time.Duration
	nextCheck        time.Time
	lifecycleStarted bool
	checkGeneration  uint64
	manualCheck      bool
}

// appUpdateURL reads the deployment-controlled release feed. Tests set it
// through the environment as well.
var defaultAppUpdateURL string // injected by the Go release builder; never the Electron feed

func (a *desktop) appUpdateURL() string {
	endpoint := strings.TrimSpace(os.Getenv("DSH_MYGO_APP_UPDATE_URL"))
	if endpoint == "" {
		endpoint = defaultAppUpdateURL
	}
	return strings.NewReplacer("{channel}", a.updateChannel(), "{os}", runtime.GOOS, "{arch}", runtime.GOARCH).Replace(endpoint)
}

func compareAppVersions(left, right string) int {
	split := func(value string) ([]string, string) {
		value = strings.TrimPrefix(strings.TrimSpace(value), "v")
		if value == "" || value == "dev" {
			value = "0"
		}
		value, _, _ = strings.Cut(value, "+")
		core, prerelease, _ := strings.Cut(value, "-")
		return strings.Split(core, "."), prerelease
	}
	compareNumber := func(x, y string) int {
		x, y = strings.TrimLeft(x, "0"), strings.TrimLeft(y, "0")
		if len(x) < len(y) {
			return -1
		}
		if len(x) > len(y) {
			return 1
		}
		return strings.Compare(x, y)
	}
	a, ap := split(left)
	b, bp := split(right)
	for i := 0; i < max(len(a), len(b)); i++ {
		x, y := "0", "0"
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if n := compareNumber(x, y); n != 0 {
			return n
		}
	}
	if ap == bp {
		return 0
	}
	if ap == "" {
		return 1
	}
	if bp == "" {
		return -1
	}
	ai, bi := strings.Split(ap, "."), strings.Split(bp, ".")
	numeric := func(s string) bool {
		if s == "" {
			return false
		}
		for _, r := range s {
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	}
	for i := 0; i < min(len(ai), len(bi)); i++ {
		x, y := ai[i], bi[i]
		xn, yn := numeric(x), numeric(y)
		if xn && yn {
			if n := compareNumber(x, y); n != 0 {
				return n
			}
		} else if xn != yn {
			if xn {
				return -1
			}
			return 1
		} else if n := strings.Compare(x, y); n != 0 {
			return n
		}
	}
	if len(ai) < len(bi) {
		return -1
	}
	if len(ai) > len(bi) {
		return 1
	}
	return 0
}

func fetchAppUpdateManifest(ctx context.Context, endpoint string) (appUpdateManifest, error) {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return appUpdateManifest{}, errors.New("Invalid update feed URL")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return appUpdateManifest{}, err
	}
	request.Header.Set("Accept", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return appUpdateManifest{}, fmt.Errorf("Update check network request failed.")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return appUpdateManifest{}, fmt.Errorf("Update feed request failed.")
	}
	if raw := response.Header.Get("Content-Type"); raw != "" {
		if mediaType, _, err := mime.ParseMediaType(raw); err != nil || mediaType != "application/json" {
			return appUpdateManifest{}, errors.New("Update feed returned an invalid content type")
		}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20+1))
	if err != nil || len(body) > 1<<20 {
		return appUpdateManifest{}, errors.New("Update feed manifest exceeds its size limit")
	}
	var manifest appUpdateManifest
	if err := json.Unmarshal(bytes.TrimPrefix(body, []byte{0xef, 0xbb, 0xbf}), &manifest); err != nil {
		return appUpdateManifest{}, errors.New("Update feed returned an invalid manifest")
	}
	if manifest.Product != desktopProductName {
		return appUpdateManifest{}, errors.New("update feed does not identify a DSH-MyGo release")
	}
	if manifest.Format != "" && manifest.Format != "shell" && manifest.Format != "bundle" {
		return appUpdateManifest{}, errors.New("unsupported update artifact format")
	}
	if manifest.Format == "bundle" && manifest.Target != runtime.GOOS+"-"+runtime.GOARCH {
		return appUpdateManifest{}, errors.New("update bundle target does not match this application")
	}
	if !validAppUpdateVersion(manifest.Version) {
		return appUpdateManifest{}, errors.New("update manifest has an invalid version")
	}
	if manifest.Version == "" || manifest.URL == "" {
		return appUpdateManifest{}, errors.New("Update manifest has no version or download URL")
	}
	if download, err := url.Parse(manifest.URL); err != nil || (download.Scheme != "http" && download.Scheme != "https") || download.Host == "" {
		return appUpdateManifest{}, errors.New("Update manifest has an invalid download URL")
	}
	if len(manifest.SHA256) != 64 {
		return appUpdateManifest{}, errors.New("Update manifest has no valid SHA-256")
	}
	if _, err := hex.DecodeString(manifest.SHA256); err != nil {
		return appUpdateManifest{}, errors.New("Update manifest has an invalid SHA-256")
	}
	return manifest, nil
}

// downloadAppUpdate streams the release binary to dest and verifies its hash.
// A failed verification removes the staged file.
func downloadAppUpdate(ctx context.Context, endpoint, dest, wantSHA string, progress func(int64)) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("Update download network request failed.")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Update download request failed.")
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	file, err := os.Create(dest)
	if err != nil {
		return err
	}
	hash := sha256.New()
	var written int64
	buffer := make([]byte, 256<<10)
	for {
		read, readErr := response.Body.Read(buffer)
		if read > 0 {
			if _, err := file.Write(buffer[:read]); err != nil {
				_ = file.Close()
				_ = os.Remove(dest)
				return err
			}
			_, _ = hash.Write(buffer[:read])
			written += int64(read)
			if progress != nil && written%(1<<20) < int64(read) {
				progress(written)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = file.Close()
			_ = os.Remove(dest)
			return fmt.Errorf("Update download failed: %w", readErr)
		}
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(dest)
		return err
	}
	if got := hex.EncodeToString(hash.Sum(nil)); !strings.EqualFold(got, wantSHA) {
		_ = os.Remove(dest)
		return errors.New("Update artifact SHA-256 verification failed")
	}
	return nil
}

// installAppUpdate replaces target with staged. The running binary is renamed
// first, which Windows allows; a failed copy restores it.
func installAppUpdate(staged, target string) error {
	file, err := os.CreateTemp(filepath.Dir(target), ".dsh-mygo-update-*")
	if err != nil {
		return err
	}
	prepared := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(prepared)
		return err
	}
	defer os.Remove(prepared)
	if err := copyFileContents(staged, prepared); err != nil {
		return fmt.Errorf("cannot prepare update: %w", err)
	}
	backup := target + ".old"
	if err := os.Remove(backup); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cannot remove previous update backup: %w", err)
	}
	if err := os.Rename(target, backup); err != nil {
		return fmt.Errorf("cannot back up current application: %w", err)
	}
	if err := os.Rename(prepared, target); err != nil {
		restore := os.Rename(backup, target)
		return errors.Join(fmt.Errorf("cannot install application update: %w", err), restore)
	}
	return nil
}

func copyFileContents(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if err := out.Chmod(0755); err != nil {
		_ = out.Close()
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// checkAppUpdate reads the release feed and opens the update dialog when the
// published version is newer than this build.
func (a *desktop) checkAppUpdate(manual bool) {
	endpoint := a.appUpdateURL()
	if endpoint == "" {
		if manual {
			a.notice = nativeDesktopText(a.nativeLocale(), "updateConfigurationFailed")
		}
		return
	}
	state := &a.appUpdate
	if state.checking {
		state.manualCheck = state.manualCheck || manual
		return
	}
	if shellWindow.quitting() || state.downloading || state.installing || state.ready {
		return
	}
	if state.timer != nil {
		state.timer.Stop()
	}
	state.manualCheck = manual
	state.checking, state.error = true, ""
	state.checkGeneration++
	generation := state.checkGeneration
	a.settings.updateStatus, a.settings.updateError = "checking", ""
	go func() {
		ctx, cancel := context.WithTimeout(a.appContext(), 20*time.Second)
		defer cancel()
		manifest, err := fetchAppUpdateManifest(ctx, endpoint)
		if a.window == nil {
			return
		}
		a.window.Update(func() {
			if state.checkGeneration != generation || shellWindow.quitting() || a.appContext().Err() != nil {
				return
			}
			manual := state.manualCheck
			state.manualCheck = false
			state.checking = false
			a.scheduleAppUpdateCheck(err != nil)
			if err != nil {
				state.error = appUpdateFailureText(a.nativeLocale(), "updateCheckFailed", err)
				a.settings.updateStatus, a.settings.updateError = "failed", state.error
				if manual {
					a.notice = state.error
				}
				return
			}
			if compareAppVersions(manifest.Version, appVersion) <= 0 {
				a.settings.updateStatus = "current"
				if manual {
					a.notice = nativeDesktopText(a.nativeLocale(), "updateCurrent")
				}
				return
			}
			state.version, state.notes = manifest.Version, manifest.Notes
			a.settings.updateStatus, a.settings.updateLatest = "available", manifest.Version
			state.mandatory, state.message = false, ""
			if manifest.Mandatory != nil && compareAppVersions(manifest.Mandatory.MinVersion, appVersion) > 0 {
				state.mandatory = true
				state.message = manifest.Mandatory.Message
			}
			state.show = true
			a.pendingAppUpdate = &manifest
		})
	}()
}

// startAppUpdateDownload streams the advertised release into the update
// staging directory.
func (a *desktop) startAppUpdateDownload() {
	state, manifest := &a.appUpdate, a.pendingAppUpdate
	if state.downloading || state.ready || manifest == nil {
		return
	}
	name := "DSH-MyGo"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if manifest.Format == "bundle" {
		name = "DSH-MyGo.zip"
	}
	target := filepath.Join(a.stateDir, "updates", manifest.Version, name)
	state.downloading, state.error, state.downloaded = true, "", 0
	a.settings.updateStatus = "downloading"
	go func() {
		ctx, cancel := context.WithTimeout(a.appContext(), 30*time.Minute)
		defer cancel()
		err := downloadAppUpdate(ctx, manifest.URL, target, manifest.SHA256, func(written int64) {
			if a.window != nil {
				a.window.Update(func() { state.downloaded = written })
			}
		})
		if a.window == nil {
			return
		}
		a.window.Update(func() {
			state.downloading = false
			if err != nil {
				state.error = appUpdateFailureText(a.nativeLocale(), "updateDownloadFailed", err)
				a.settings.updateStatus, a.settings.updateError = "failed", state.error
				return
			}
			state.ready = true
			a.settings.updateStatus = "ready"
			state.staged = target
		})
	}()
}

// installAppUpdateAndRestart inspects twice and stops every Host before swapping.
func (a *desktop) installAppUpdateAndRestart() {
	state := &a.appUpdate
	if state.staged == "" || state.installing {
		return
	}
	if !a.flushDraft() {
		return
	}
	current, err := os.Executable()
	if err != nil {
		state.error = err.Error()
		return
	}
	hosts, localActive, locale, staged := a.quitHosts(), a.activeTasksNow(), a.nativeLocale(), state.staged
	manifest := a.pendingAppUpdate
	if manifest == nil {
		return
	}
	release := *manifest
	epoch := shellWindow.beginExclusiveQuit()
	state.installing, state.error = true, ""
	a.settings.updateStatus = "installing"
	go func() {
		var plan *appBundleUpdatePlan
		shutdownAttempted := false
		var err error
		if release.Format == "bundle" {
			plan, err = prepareAppBundleUpdate(staged, current, release)
		} else {
			err = validateAppShell(staged, runtime.GOOS, runtime.GOARCH)
		}
		if err == nil {
			err = inspectUpdateTasks(hosts, localActive, locale)
		}
		if err == nil {
			cliManagementOperation.Lock()
			cliManagementOperation.stopping = true
			cliManagementOperation.Unlock()
			a.waitCLIManagement()
			shutdownAttempted = true
			err = a.shutdownHostsForRestart()
			if err == nil {
				if plan != nil {
					err = startAppBundleUpdateHelper(current, staged, plan)
				} else {
					err = installAppUpdate(staged, current)
				}

			}
		}
		if err != nil {
			if shutdownAttempted {
				a.restoreHostsAfterRestartFailure()
			}
			if plan != nil {
				_ = os.RemoveAll(plan.Prepared)
			}
			shellWindow.releaseExclusiveQuit(epoch)
			cliManagementOperation.Lock()
			cliManagementOperation.stopping = false
			cliManagementOperation.Unlock()
			if a.window != nil {
				a.window.Update(func() {
					state.installing = false
					a.settings.updateStatus = "ready"
					if !errors.Is(err, errAppUpdateCancelled) {
						state.error = appUpdateFailureText(locale, "updateInstallFailed", err)
					}
				})
			}
			return
		}
		mygo.RunOnMain(func() {
			if plan != nil {
				finishDesktopShutdown(mygo.App.Quit)
			} else {
				finishDesktopShutdown(func() { mygo.App.Relaunch(os.Args[1:]...) })
			}
		})
	}()
}

var errAppUpdateCancelled = errors.New("update cancelled")

// This double inspection detects newly active work but is not an atomic Host lock.
func inspectUpdateTasks(hosts []quitHost, localActive bool, locale string) error {
	first, err := inspectQuitHosts(hosts, quitInspectionDeadline)
	if err != nil {
		return fmt.Errorf("%s: %w", nativeDesktopText(locale, "updateTasksUnavailable"), err)
	}
	acceptedActive := first.ActiveTasks || localActive
	if acceptedActive {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{Type: mygo.MessageWarning, Title: desktopProductName, Message: nativeDesktopText(locale, "updateActiveTasks"), Detail: nativeDesktopText(locale, "updateActiveTasksDetail"), Buttons: []string{nativeDesktopText(locale, "updateStopTasks"), nativeDesktopText(locale, "cancel")}, DefaultButton: 1, CancelButton: 1})
		if err != nil {
			return err
		}
		if result.Button != 0 {
			return errAppUpdateCancelled
		}
	}
	second, err := inspectQuitHosts(hosts, quitInspectionDeadline)
	if err != nil {
		return fmt.Errorf("%s: %w", nativeDesktopText(locale, "updateTasksUnavailable"), err)
	}
	if second.ActiveTasks && !acceptedActive {
		return errors.New(nativeDesktopText(locale, "updateTasksChanged"))
	}
	return nil
}

func appUpdateFailureText(locale, key string, err error) string {
	message := nativeDesktopText(locale, key)
	if err != nil {
		message += "\n" + err.Error()
	}
	return message
}

// appUpdateDialog is the shell-owned update prompt. A mandatory update has no
// dismiss path; an ordinary one can be postponed.
func (a *desktop) appUpdateDialog(c *ui.Context) {
	state := &a.appUpdate
	if !state.show && !state.mandatory {
		return
	}
	open := true
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .55))
		panel.Column().Width(420).Padding(20).Gap(12).Radius(16).
			Background(c.Theme().Surface).Border(.5, c.Theme().Border)
		locale := a.settings.locale
		if officialLanguageID(locale) == "" {
			locale = c.Locale()
		}
		text := func(key string) string { return nativeDesktopText(locale, key) }
		title := text("updateTitle")
		if state.mandatory {
			title = text("mandatoryTitle")
		}
		panel.Children(func() {
			appText(c, title).FontSize(18).FontWeight(600)
			if state.message != "" {
				appText(c, state.message).FontSize(13).FixedLineHeight(20).TextColor(c.Theme().TextMuted)
			}
			small(c, strings.ReplaceAll(text("updateAvailable"), "{version}", state.version)).FontSize(13)
			if state.notes != "" {
				appText(c, state.notes).FontSize(12).FixedLineHeight(18).TextColor(c.Theme().TextMuted).MaxLines(6)
			}
			if state.error != "" {
				appText(c, state.error).FontSize(12).TextColor(c.Theme().Danger)
			}
			switch {
			case state.installing:
				small(c, text("updateInstalling")).FontSize(12)
			case state.downloading:
				small(c, fmt.Sprintf("%s · %d KB", text("updateDownloadInProgress"), state.downloaded/1024)).FontSize(12)
			case state.ready:
				small(c, text("updateDownloadedDetail")).FontSize(12)
			}
			ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
				if !state.mandatory && !state.downloading && !state.installing {
					if ui.Button(c, text("later")).Clicked() {
						state.show = false
					}
				}
				switch {
				case state.ready:
					if !state.installing && ui.Button(c, text("installAndRestart")).Clicked() {
						a.installAppUpdateAndRestart()
					}
				case !state.downloading:
					if ui.Button(c, text("updateDownload")).Clicked() {
						a.startAppUpdateDownload()
					}
				}
			})
		})
	})
	if !open && !state.mandatory {
		state.show = false
	}
}

func validateAppShell(path, platform, arch string) error {
	info, err := buildinfo.ReadFile(path)
	if err != nil || info.Path != "dsh-mygo" {
		return errors.New("update is not a DSH-MyGo application binary; installers are not shell updates")
	}
	settings := make(map[string]string)
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	if settings["GOOS"] != platform || settings["GOARCH"] != arch {
		return errors.New("application binary target does not match this installation")
	}
	return nil
}

func appBundlePaths(platform string) (string, string) {
	if platform == "darwin" {
		return filepath.Join("Contents", "MacOS", "DSH-MyGo"), filepath.Join("Contents", "Resources", "runtime")
	}
	return "DSH-MyGo.exe", "runtime"
}

func validateAppBundle(root, platform, arch string) error {
	executable, runtimePath := appBundlePaths(platform)
	if err := validateAppShell(filepath.Join(root, executable), platform, arch); err != nil {
		return err
	}
	runtimePath = filepath.Join(root, runtimePath)
	var metadata struct {
		Product        string
		Target         string
		RuntimeVersion string
	}
	data, err := os.ReadFile(filepath.Join(runtimePath, "mygo-runtime.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), &metadata); err != nil {
		return err
	}
	if metadata.Product != desktopProductName || metadata.Target != platform+"-"+arch || metadata.RuntimeVersion == "" {
		return errors.New("bundle runtime metadata does not match the application target")
	}
	for _, path := range []string{filepath.Join(runtimePath, "node_modules", "@deepseek-ai", "dsh", "lib", "profile-boot.js"), filepath.Join(runtimePath, "package.json")} {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("bundle runtime file is missing: %s", path)
		}
	}
	node := filepath.Join(runtimePath, "node", "bin", "node")
	if platform == "windows" {
		binary, err := pe.Open(node + ".exe")
		if err != nil {
			return fmt.Errorf("invalid bundled Node: %w", err)
		}
		defer binary.Close()
		if binary.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || arch != "amd64" {
			return errors.New("bundled Windows Node architecture mismatch")
		}
	} else if platform == "darwin" {
		binary, err := macho.Open(node)
		if err != nil {
			return fmt.Errorf("invalid bundled Node: %w", err)
		}
		defer binary.Close()
		expected := macho.CpuAmd64
		if arch == "arm64" {
			expected = macho.CpuArm64
		}
		if binary.Cpu != expected {
			return errors.New("bundled macOS Node architecture mismatch")
		}
		if _, err := os.Stat(filepath.Join(root, "Contents", "Info.plist")); err != nil {
			return err
		}
	} else {
		return errors.New("unsupported bundle update platform")
	}
	return nil
}

func extractAppBundle(archivePath, destination string) error {
	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer archive.Close()
	if len(archive.File) > 200000 {
		return errors.New("update bundle has too many entries")
	}
	var total uint64
	seen := make(map[string]bool)
	for _, file := range archive.File {
		name := strings.TrimSuffix(file.Name, "/")
		if name == "" || strings.ContainsAny(name, "\\:") || !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("unsafe bundle path: %s", file.Name)
		}
		key := strings.ToLower(filepath.Clean(name))
		if seen[key] {
			return fmt.Errorf("duplicate bundle path: %s", file.Name)
		}
		seen[key] = true
		total += file.UncompressedSize64
		if file.UncompressedSize64 > 1<<30 || total > 8<<30 {
			return errors.New("update bundle exceeds its extraction size limit")
		}
		path := filepath.Join(destination, filepath.FromSlash(name))
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0755); err != nil {
				return err
			}
			continue
		}
		if !file.Mode().IsRegular() {
			return fmt.Errorf("bundle contains a link or special file: %s", file.Name)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		input, err := file.Open()
		if err != nil {
			return err
		}
		mode := file.Mode().Perm()&0755 | 0600
		output, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			input.Close()
			return err
		}
		_, copyErr := io.Copy(output, io.LimitReader(input, int64(file.UncompressedSize64)+1))
		inputErr, syncErr, closeErr := input.Close(), output.Sync(), output.Close()
		if err := errors.Join(copyErr, inputErr, syncErr, closeErr); err != nil {
			return err
		}
	}
	return nil
}

type appBundleUpdatePlan struct {
	Product          string
	Target           string
	Version          string
	ParentPID        int
	Root             string
	Stage            string
	Prepared         string
	Backup           string
	Args             []string
	WorkingDirectory string
	ResultPath       string
}

func prepareAppBundleUpdate(staged, current string, manifest appUpdateManifest) (_ *appBundleUpdatePlan, failure error) {
	if manifest.Target != runtime.GOOS+"-"+runtime.GOARCH {
		return nil, errors.New("update bundle target mismatch")
	}
	root := filepath.Dir(current)
	if runtime.GOOS == "darwin" {
		root = filepath.Clean(filepath.Join(root, "..", ".."))
		if !strings.HasSuffix(root, ".app") {
			return nil, errors.New("bundle updates require an installed .app")
		}
	} else if !strings.EqualFold(filepath.Base(current), "DSH-MyGo.exe") {
		return nil, errors.New("bundle updates require an installed DSH-MyGo.exe")
	}
	if err := validateAppBundle(root, runtime.GOOS, runtime.GOARCH); err != nil {
		return nil, fmt.Errorf("current installation is not a complete desktop bundle: %w", err)
	}
	stage, err := os.MkdirTemp(filepath.Dir(root), ".DSH-MyGo-update-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if failure != nil {
			_ = os.RemoveAll(stage)
		}
	}()
	if err := extractAppBundle(staged, stage); err != nil {
		return nil, err
	}
	prepared := stage
	if runtime.GOOS == "darwin" {
		prepared = filepath.Join(stage, "DSH-MyGo.app")
	}
	if err := validateAppBundle(prepared, runtime.GOOS, runtime.GOARCH); err != nil {
		return nil, err
	}
	cwd, _ := os.Getwd()
	plan := &appBundleUpdatePlan{Product: desktopProductName, Target: manifest.Target, Version: manifest.Version, ParentPID: os.Getpid(), Root: root, Stage: stage, Prepared: prepared, Backup: root + ".previous-" + filepath.Base(stage), Args: append([]string(nil), os.Args[1:]...), WorkingDirectory: cwd}
	return plan, nil
}

func validateAppBundlePlan(plan *appBundleUpdatePlan) error {
	if plan.Product != desktopProductName || plan.Target != runtime.GOOS+"-"+runtime.GOARCH || !validAppUpdateVersion(plan.Version) || plan.ParentPID < 1 {
		return errors.New("invalid bundle update plan")
	}
	root, stage, prepared := filepath.Clean(plan.Root), filepath.Clean(plan.Stage), filepath.Clean(plan.Prepared)
	if !filepath.IsAbs(root) || !filepath.IsAbs(stage) || root == filepath.Dir(root) || filepath.Dir(stage) != filepath.Dir(root) || !strings.HasPrefix(filepath.Base(stage), ".DSH-MyGo-update-") {
		return errors.New("bundle replacement must stay in the installation parent directory")
	}
	expected := stage
	if runtime.GOOS == "darwin" {
		expected = filepath.Join(stage, "DSH-MyGo.app")
	}
	if prepared != expected || plan.Backup != root+".previous-"+filepath.Base(stage) {
		return errors.New("invalid prepared bundle or backup path")
	}
	if _, err := os.Lstat(plan.Backup); !errors.Is(err, os.ErrNotExist) {
		return errors.New("bundle backup path already exists")
	}
	return validateAppBundle(prepared, runtime.GOOS, runtime.GOARCH)
}

func applyAppBundleUpdate(plan *appBundleUpdatePlan) error {
	if err := validateAppBundlePlan(plan); err != nil {
		return err
	}
	if err := os.Rename(plan.Root, plan.Backup); err != nil {
		return fmt.Errorf("cannot back up installed bundle: %w", err)
	}
	if err := os.Rename(plan.Prepared, plan.Root); err != nil {
		return errors.Join(fmt.Errorf("cannot activate update bundle: %w", err), os.Rename(plan.Backup, plan.Root))
	}
	return nil
}

func rollbackAppBundleUpdate(plan *appBundleUpdatePlan) error {
	if err := os.Rename(plan.Root, plan.Prepared); err != nil {
		return err
	}
	return os.Rename(plan.Backup, plan.Root)
}

func launchAppBundle(plan *appBundleUpdatePlan) error {
	executable, _ := appBundlePaths(runtime.GOOS)
	command := exec.Command(filepath.Join(plan.Root, executable), plan.Args...)
	if runtime.GOOS == "darwin" {
		command = exec.Command("/usr/bin/open", append([]string{"-n", plan.Root, "--args"}, plan.Args...)...)
	}
	if info, err := os.Stat(plan.WorkingDirectory); err == nil && info.IsDir() {
		command.Dir = plan.WorkingDirectory
	} else {
		command.Dir = filepath.Dir(plan.Root)
	}
	command.SysProcAttr = hiddenCommandAttr()
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

func startAppBundleUpdateHelper(current, staged string, plan *appBundleUpdatePlan) error {
	if err := validateAppBundlePlan(plan); err != nil {
		return err
	}
	helper, err := os.CreateTemp(filepath.Dir(staged), "DSH-MyGo-update-helper-*.exe")
	if err != nil {
		return err
	}
	helperPath := helper.Name()
	if err := helper.Close(); err != nil {
		return err
	}
	if err := copyFileContents(current, helperPath); err != nil {
		return err
	}
	planPath := helperPath + ".plan.json"
	plan.ResultPath = helperPath + ".result.json"
	data, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	if err := os.WriteFile(planPath, data, 0600); err != nil {
		return err
	}
	command := exec.Command(helperPath, "--dsh-mygo-update-helper", planPath)
	command.Dir = filepath.Dir(staged)
	command.SysProcAttr = hiddenCommandAttr()
	if err := command.Start(); err != nil {
		return err
	}
	defer command.Process.Release()
	readyPath := planPath + ".ready"
	deadline := time.NewTimer(15 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		if _, err := os.Stat(readyPath); err == nil {
			return nil
		}
		if data, err := os.ReadFile(plan.ResultPath); err == nil {
			return fmt.Errorf("bundle update helper failed: %s", data)
		}
		select {
		case <-deadline.C:
			_ = command.Process.Kill()
			_, _ = command.Process.Wait()
			return errors.New("bundle update helper did not become ready")
		case <-tick.C:
		}
	}
}

// The helper starts before normal application flags and never opens a window.
func runAppBundleUpdateHelper(args []string) (bool, error) {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(os.Stdout, appVersion)
		return true, nil
	}
	if len(args) == 0 || args[0] != "--dsh-mygo-update-helper" {
		return false, nil
	}
	if len(args) != 2 {
		return true, errors.New("update helper requires its plan")
	}
	data, err := os.ReadFile(args[1])
	if err != nil {
		return true, err
	}
	if len(data) > 1<<20 {
		return true, errors.New("update plan is too large")
	}
	var plan appBundleUpdatePlan
	if err := json.Unmarshal(data, &plan); err != nil {
		return true, err
	}
	if plan.ParentPID == os.Getpid() || !filepath.IsAbs(plan.ResultPath) || filepath.Dir(plan.ResultPath) != filepath.Dir(args[1]) {
		return true, errors.New("invalid update helper parent or result path")
	}
	writeResult := func(failure error) {
		result := map[string]any{"version": plan.Version, "installed": failure == nil, "time": time.Now().UTC().Format(time.RFC3339)}
		if failure != nil {
			result["error"] = failure.Error()
		}
		if result, err := json.Marshal(result); err == nil {
			_ = os.WriteFile(plan.ResultPath, result, 0600)
		}
	}
	if err := validateAppBundlePlan(&plan); err != nil {
		writeResult(err)
		return true, err
	}
	if err := os.WriteFile(args[1]+".ready", []byte("ready"), 0600); err != nil {
		writeResult(err)
		return true, err
	}
	if err := waitForAppUpdateParent(plan.ParentPID, 2*time.Minute); err != nil {
		writeResult(err)
		return true, err
	}
	if err := applyAppBundleUpdate(&plan); err != nil {
		writeResult(err)
		_ = launchAppBundle(&plan)
		return true, err
	}
	if err := launchAppBundle(&plan); err != nil {
		failure := errors.Join(err, rollbackAppBundleUpdate(&plan))
		writeResult(failure)
		_ = launchAppBundle(&plan)
		return true, failure
	}
	writeResult(nil)
	_ = os.RemoveAll(plan.Backup)
	_ = os.RemoveAll(plan.Stage)
	_ = os.Remove(args[1])
	_ = os.Remove(args[1] + ".ready")
	return true, nil
}
