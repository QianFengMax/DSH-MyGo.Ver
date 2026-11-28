package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// These fixtures exercise the real carrier and child-process signals without
// querying OS handlers or opening a file in an application.
func fileAssociationCancellationRuntime(t *testing.T, module string) (root, node, path string) {
	t.Helper()
	node = os.Getenv("DSH_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("set DSH_NODE to a Node executable for the isolated file-association carrier tests")
		}
	}
	// A Windows process can keep its module file for a moment after exit;
	// remove with retries so cleanup does not race the fixture's node.
	root, err := os.MkdirTemp("", "dsh-mygo-file-associations-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for i := 0; i < 40; i++ {
			if os.RemoveAll(root) == nil {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	})
	packageRoot := filepath.Join(root, "node_modules", "@deepseek-ai", "dsh-native-command")
	if err := os.MkdirAll(packageRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(root, "package.json"):        `{"private":true}`,
		filepath.Join(packageRoot, "package.json"): `{"type":"module","exports":"./index.mjs"}`,
		filepath.Join(packageRoot, "index.mjs"):    module,
	}
	for name, content := range files {
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	path = filepath.Join(root, "report.txt")
	if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root, node, path
}

func waitFileAssociationMarker(t *testing.T, path string, done <-chan error) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		select {
		case err := <-done:
			if err != nil && strings.Contains(err.Error(), "spawn EPERM") {
				t.Skipf("this confined environment cannot start the fixture's child process: %v", err)
			}
			t.Fatalf("carrier ended before readiness marker: %v", err)
		case <-timer.C:
			t.Fatal("carrier did not become ready")
		case <-ticker.C:
		}
	}
}

func TestOfficialFileAssociationCompletesWithStdinOpen(t *testing.T) {
	root, node, path := fileAssociationCancellationRuntime(t, `
export async function nativeFileApplications(path, signal) {
  signal.throwIfAborted()
  return [{ id: 'fixture', name: 'Fixture', default: true, icon: null }]
}
`)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	apps, err := runOfficialFileAssociation(ctx, root, node, officialFileAssociationRequest{Operation: "list-file-apps", Path: path})
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 1 || apps[0].ID != "fixture" || !apps[0].Default {
		t.Fatalf("carrier response = %+v", apps)
	}
}

func TestOfficialFileAssociationCancellationStopsNativeChild(t *testing.T) {
	root, node, path := fileAssociationCancellationRuntime(t, `
import { execFile } from 'node:child_process'
import { writeFileSync } from 'node:fs'
export function nativeFileApplications(path, signal) {
  const source = "import { writeFileSync } from 'node:fs'; writeFileSync(process.argv[1] + '.ready', 'ready'); setTimeout(() => process.exit(87), 8000)"
  return new Promise((resolve, reject) => {
    let failure
    const child = execFile(process.execPath, ['--input-type=module', '--eval', source, '--', path], { signal, windowsHide: true })
    child.on('error', error => { failure = error })
    child.on('close', () => {
      writeFileSync(path + '.closed', JSON.stringify({ aborted: signal.aborted }))
      if (failure) reject(failure)
      else resolve([])
    })
  })
}
`)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := runOfficialFileAssociation(ctx, root, node, officialFileAssociationRequest{Operation: "list-file-apps", Path: path})
		done <- err
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("carrier did not settle during cleanup")
		}
	})
	waitFileAssociationMarker(t, path+".ready", done)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled query error = %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("canceled query did not settle")
	}
	closed, err := os.ReadFile(path + ".closed")
	if err != nil {
		t.Fatalf("native child close was not observed before carrier exit: %v", err)
	}
	var result struct{ Aborted bool }
	if err := json.Unmarshal(closed, &result); err != nil || !result.Aborted {
		t.Fatalf("native child did not receive caller cancellation: %s (%v)", closed, err)
	}
}

func TestOfficialFileAssociationCancellationBoundsUnresponsiveCarrier(t *testing.T) {
	root, node, path := fileAssociationCancellationRuntime(t, `
import { writeFileSync } from 'node:fs'
export function nativeFileApplications(path, signal) {
  signal.addEventListener('abort', () => writeFileSync(path + '.aborted', 'aborted'), { once: true })
  writeFileSync(path + '.ready', 'ready')
  setInterval(() => {}, 1000)
  return new Promise(() => {})
}
`)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := runOfficialFileAssociation(ctx, root, node, officialFileAssociationRequest{Operation: "list-file-apps", Path: path})
		done <- err
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("carrier did not settle during cleanup")
		}
	})
	waitFileAssociationMarker(t, path+".ready", done)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("unresponsive carrier error = %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("unresponsive carrier exceeded the cancellation fallback")
	}
	if _, err := os.Stat(path + ".aborted"); err != nil {
		t.Fatalf("carrier was killed before receiving cancellation: %v", err)
	}
}

func TestOfficialFileAssociationEarlyCarrierExit(t *testing.T) {
	root, node, path := fileAssociationCancellationRuntime(t, `process.exit(0)`)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := runOfficialFileAssociation(ctx, root, node, officialFileAssociationRequest{Operation: "list-file-apps", Path: path})
	if err == nil || ctx.Err() != nil {
		t.Fatalf("early exit error = %v; context = %v", err, ctx.Err())
	}
}

func fileAssociationCarrierInput(t *testing.T, root, node string, input []byte, closeInput bool) (bool, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Stage the carrier as a module, as the product does: a "node" shim
	// (node.cmd) truncates a multi-kilobyte --eval argument without an error.
	carrier, err := os.CreateTemp("", "dsh-mygo-file-associations-*.mjs")
	if err != nil {
		t.Fatal(err)
	}
	carrierPath := carrier.Name()
	if _, err := carrier.WriteString(officialFileAssociationCarrier); err != nil {
		_ = carrier.Close()
		_ = os.Remove(carrierPath)
		t.Fatal(err)
	}
	if err := carrier.Close(); err != nil {
		_ = os.Remove(carrierPath)
		t.Fatal(err)
	}
	defer os.Remove(carrierPath)
	command := exec.CommandContext(ctx, node, carrierPath, root)
	command.Dir, command.SysProcAttr = root, hiddenCommandAttr()
	command.WaitDelay = time.Second
	for _, pair := range os.Environ() {
		name, _, _ := strings.Cut(pair, "=")
		if !strings.EqualFold(name, "NODE_OPTIONS") && !strings.EqualFold(name, "NODE_PATH") {
			command.Env = append(command.Env, pair)
		}
	}
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	stdin, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	_, writeErr := stdin.Write(input)
	if closeInput || writeErr != nil {
		_ = stdin.Close()
	}
	runErr := command.Wait()
	if ctx.Err() != nil {
		t.Fatalf("carrier did not settle input: %v; stderr: %s", ctx.Err(), stderr.String())
	}
	var response struct {
		OK      *bool  `json:"ok"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil || response.OK == nil {
		t.Fatalf("invalid carrier response %q: %v; process: %v; write: %v; stderr: %s", stdout.String(), err, runErr, writeErr, stderr.String())
	}
	if *response.OK && (runErr != nil || writeErr != nil) {
		t.Fatalf("successful response with process/write failure: %v / %v", runErr, writeErr)
	}
	return *response.OK, response.Message
}

func TestOfficialFileAssociationCarrierInputByteLimit(t *testing.T) {
	root, node, path := fileAssociationCancellationRuntime(t, `export async function nativeFileApplications() { return [] }`)
	base, err := json.Marshal(map[string]string{"operation": "list-file-apps", "path": path, "padding": ""})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		bytes int
		rune  string
		want  bool
	}{
		{"exact-ascii", 65536, "x", true},
		{"exact-multibyte", 65536, "界", true},
		{"oversized-ascii", 65537, "x", false},
		{"oversized-multibyte", 65537, "界", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			paddingBytes := tc.bytes - len(base)
			padding := strings.Repeat(tc.rune, paddingBytes/len(tc.rune)) + strings.Repeat("x", paddingBytes%len(tc.rune))
			input := bytes.Replace(base, []byte(`"padding":""`), []byte(`"padding":"`+padding+`"`), 1)
			if len(input) != tc.bytes {
				t.Fatalf("fixture has %d bytes; want %d", len(input), tc.bytes)
			}
			ok, message := fileAssociationCarrierInput(t, root, node, append(input, '\n'), false)
			if ok != tc.want || (!ok && !strings.Contains(message, "too large")) {
				t.Fatalf("carrier input result = %v / %q; want success %v", ok, message, tc.want)
			}
		})
	}
	t.Run("oversized-without-delimiter", func(t *testing.T) {
		ok, message := fileAssociationCarrierInput(t, root, node, bytes.Repeat([]byte("x"), 65537), false)
		if ok || !strings.Contains(message, "too large") {
			t.Fatalf("unterminated oversized input result = %v / %q", ok, message)
		}
	})
}

func TestOfficialFileAssociationCarrierRejectsIncompleteInput(t *testing.T) {
	root, node, path := fileAssociationCancellationRuntime(t, `export async function nativeFileApplications() { return [] }`)
	input, err := json.Marshal(officialFileAssociationRequest{Operation: "list-file-apps", Path: path})
	if err != nil {
		t.Fatal(err)
	}
	ok, message := fileAssociationCarrierInput(t, root, node, input, true)
	if ok || !strings.Contains(message, "disconnected") {
		t.Fatalf("incomplete input result = %v / %q", ok, message)
	}
}

func TestOfficialFileAssociationRejectsOversizedRequestBeforeStart(t *testing.T) {
	root := t.TempDir()
	_, err := runOfficialFileAssociation(context.Background(), root, filepath.Join(root, "missing-node"), officialFileAssociationRequest{
		Operation: "list-file-apps", Path: filepath.Join(root, strings.Repeat("x", 65536)),
	})
	if err == nil || !strings.Contains(err.Error(), "request exceeded its limit") {
		t.Fatalf("oversized request error = %v", err)
	}
}

func TestOfficialFileAssociationAlreadyCanceledContextWins(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := runOfficialFileAssociation(ctx, root, filepath.Join(root, "missing-node"), officialFileAssociationRequest{Operation: "list-file-apps", Path: filepath.Join(root, "report.txt")})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context error = %v", err)
	}
}
