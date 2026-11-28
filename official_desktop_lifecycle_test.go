package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDesktopUpdateScheduleRejectsInvalidConfiguration(t *testing.T) {
	for _, value := range []string{"0", "999", "-1", "nan", "86400001"} {
		t.Setenv("DSH_MYGO_UPDATE_CHECK_INTERVAL_MS", value)
		if _, err := resolveAppUpdateSchedule(); err == nil {
			t.Fatalf("invalid interval %q accepted", value)
		}
	}
	t.Setenv("DSH_MYGO_UPDATE_CHECK_INTERVAL_MS", "600000")
	for _, value := range []string{"NaN", "Inf", "-0.1", "1.01"} {
		t.Setenv("DSH_MYGO_UPDATE_CHECK_JITTER", value)
		if _, err := resolveAppUpdateSchedule(); err == nil {
			t.Fatalf("invalid jitter %q accepted", value)
		}
	}
}

func TestDesktopUpdateBackoffRecoversAndCaps(t *testing.T) {
	config := appUpdateScheduleConfig{10 * time.Minute, time.Hour, .2}
	delay := config.interval
	for i := 0; i < 10; i++ {
		var wait time.Duration
		delay, wait = appUpdateDelay(config, delay, true, 0.999)
		if wait > time.Hour || wait < time.Second {
			t.Fatalf("retry delay %s outside bounds", wait)
		}
	}
	if delay != time.Hour {
		t.Fatalf("retry delay did not cap: %s", delay)
	}
	delay, wait := appUpdateDelay(config, delay, false, .5)
	if delay != 10*time.Minute || wait != 10*time.Minute {
		t.Fatalf("successful check did not reset retry: %s/%s", delay, wait)
	}
}

func TestNativeDesktopLanguagesCoverDialogsAndCLI(t *testing.T) {
	for _, locale := range []string{"en", "zh-CN", "ja", "es", "fr", "de", "ru", "pt"} {
		messages := cliManagementMessages(locale)
		for _, key := range []string{"cliCommandTitle", "cliCommandInstall", "cliCommandRemove", "npmCarrier", "quitTitle", "quitActiveTasks", "backgroundNoticeBody", "startupFailed", "restartApplication"} {
			if messages[key] == "" {
				t.Errorf("%s missing %s", locale, key)
			}
		}
		if locale != "zh-CN" && messages["quitTitle"] == nativeDesktopMessages("zh")["quitTitle"] {
			t.Fatalf("%s fell back to Chinese", locale)
		}
		presentation := presentCLIManagement(cliCommandState{Destination: filepath.Join(t.TempDir(), "dsh.cmd")}, messages)
		if presentation.Buttons[0] != messages["cliCommandInstall"] || presentation.Buttons[1] != messages["cancel"] {
			t.Fatalf("%s CLI actions mismatch", locale)
		}
		if strings.Contains(nativeDesktopText(locale, "quitTitle"), "DeepSeek Harness") {
			t.Fatalf("%s has wrong product", locale)
		}
	}
}

func TestHostDiagnosticPreservesFailureAndShortensNativeDetail(t *testing.T) {
	failure := strings.Repeat("important full diagnostic\n", 40) + "final cause"
	path, err := writeHostDiagnostic(t.TempDir(), "test project", "SDK root", "Node", errors.New(failure))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Failure string
		Version string
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Failure != failure {
		t.Fatal("diagnostic lost error details")
	}
	detail := recoveryDialogDetail(failure, "en")
	if len([]rune(detail)) > 1000 || !strings.Contains(detail, "final cause") || !strings.Contains(detail, "shortened") {
		t.Fatalf("native error detail = %q", detail)
	}
}

func TestRecoveryUsesInstalledSDKAndPreservesBackups(t *testing.T) {
	root := os.Getenv("DSH_MYGO_TEST_RUNTIME")
	if root == "" {
		t.Skip("set DSH_MYGO_TEST_RUNTIME to the real installed SDK root")
	}
	node := os.Getenv("DSH_MYGO_TEST_NODE")
	if node == "" {
		node = discoverNode()
	}
	state := t.TempDir()
	profile := filepath.Join(state, "admin", "profiles", "native-desktop")
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	manifest := []byte("{\"name\":\"recovery-test\",\"private\":true,\"dsh\":{\"profile\":{\"bundles\":[\"third-party-bundle\"]}}}\n")
	if err := os.WriteFile(filepath.Join(profile, "package.json"), manifest, 0600); err != nil {
		t.Fatal(err)
	}
	patch := []byte("- id: third-party\n  disabled: false\n")
	if err := os.WriteFile(filepath.Join(profile, "cordis.patch.yml"), patch, 0600); err != nil {
		t.Fatal(err)
	}
	plugins := filepath.Join(state, "native-plugins")
	if err := os.Mkdir(plugins, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plugins, "broken.js"), []byte("throw new Error('broken')"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := disableRecoveryPlugins(node, root, state); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(profile, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "third-party-bundle") || !strings.Contains(string(data), "@deepseek-ai/dsh-base") {
		t.Fatalf("profile recovery did not disable external bundle: %s", data)
	}
	backups, err := filepath.Glob(filepath.Join(profile, "cordis.patch.yml.bak-*"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("patch backups = %v, %v", backups, err)
	}
	saved, err := os.ReadFile(backups[0])
	if err != nil || string(saved) != string(patch) {
		t.Fatalf("patch backup lost: %s, %v", saved, err)
	}
	entries, err := os.ReadDir(plugins)
	if err != nil || len(entries) != 0 {
		t.Fatalf("native plugins were not disabled: %v, %v", entries, err)
	}
}
