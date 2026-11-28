//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// This subprocess only reports a failed local handler. It never activates one.
func TestExternalWindowsHelperProcess(t *testing.T) {
	if os.Getenv("DSH_EXTERNAL_TEST_HELPER") != "1" {
		return
	}
	fmt.Fprintln(os.Stderr, "local handler refused")
	os.Exit(23)
}

func TestExternalWindowsFallbackObservesProcessFailure(t *testing.T) {
	old := externalCommand
	t.Cleanup(func() { externalCommand = old })
	t.Setenv("DSH_EXTERNAL_TEST_HELPER", "1")
	target := "http://127.0.0.1:45678/authorize?state=local&next=%2Fdone#local"
	var command *exec.Cmd
	externalCommand = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		if !filepath.IsAbs(name) || !strings.EqualFold(filepath.Base(name), "powershell.exe") {
			t.Fatalf("untrusted fallback executable: %q", name)
		}
		if !slices.Contains(args, "-NoProfile") || !slices.Contains(args, "-NonInteractive") {
			t.Fatal("fallback depends on an interactive profile")
		}
		for _, arg := range args {
			if strings.Contains(arg, target) {
				t.Fatal("target was interpolated into command text")
			}
		}
		command = exec.CommandContext(ctx, os.Args[0], "-test.run=^TestExternalWindowsHelperProcess$")
		return command
	}
	err := openExternalFallback(target)
	if err == nil || !strings.Contains(err.Error(), "exit status 23") || !strings.Contains(err.Error(), "local handler refused") {
		t.Fatalf("process start was mistaken for successful activation: %v", err)
	}
	if command.ProcessState == nil || !command.ProcessState.Exited() {
		t.Fatal("fallback did not reap its handler process")
	}
	if !slices.Contains(command.Env, "DSH_EXTERNAL_OPEN_TARGET="+target) {
		t.Fatal("OAuth URL was changed before handler activation")
	}
}

func TestExternalWindowsFallbackScriptUsesLiteralTarget(t *testing.T) {
	old := externalCommand
	t.Cleanup(func() { externalCommand = old })
	target := `http://127.0.0.1:45678/local?state=%E6%B5%8B&next=';Write-Output INJECTED;#"`
	var output bytes.Buffer
	externalCommand = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		// Shadow Start-Process inside this test process. Run the production
		// script and capture the exact destination without starting a browser.
		args = slices.Clone(args)
		args[len(args)-1] = `function Start-Process { [CmdletBinding()] param([string]$FilePath) [Console]::Out.Write([Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($FilePath))); throw 'local spy handler refused' }` + "\n" + args[len(args)-1]
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Stdout = &output
		return cmd
	}
	err := openExternalFallback(target)
	if err == nil || !strings.Contains(err.Error(), "local spy handler refused") {
		t.Fatalf("script ignored handler refusal: %v", err)
	}
	if strings.TrimSpace(output.String()) != base64.StdEncoding.EncodeToString([]byte(target)) {
		t.Fatalf("handler received a changed target: %q", output.String())
	}
}

func TestExternalWindowsFallbackMissingSystemRootFails(t *testing.T) {
	t.Setenv("SystemRoot", "")
	if err := openExternalFallback("http://127.0.0.1:45678/local"); err == nil {
		t.Fatal("missing Windows shell reported success")
	}
}
