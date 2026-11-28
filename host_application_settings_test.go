package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostApplicationConfigMissingFileUsesOfficialDefaults(t *testing.T) {
	state := t.TempDir()
	got, err := loadHostApplicationConfig(state)
	if err != nil {
		t.Fatal(err)
	}
	want := HostApplicationConfig{Port: 3080, ProxyURL: "", HeapMB: 0, CLIEnabled: true, AutoUpdate: true}
	if got != want {
		t.Fatalf("defaults = %+v, want %+v", got, want)
	}
	if _, err := os.Stat(filepath.Join(state, "admin")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("loading missing settings created files: %v", err)
	}
}

func TestHostApplicationConfigRoundTripAndReplaceRealFile(t *testing.T) {
	state := t.TempDir()
	config := HostApplicationConfig{Port: 4080, ProxyURL: " https://user:pass@[::1]:8443/ ", HeapMB: 2048, CLIEnabled: false, AutoUpdate: false}
	if err := saveHostApplicationConfig(state, config); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(state, "admin", "host-config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if len(document) != 5 || document["port"] != float64(4080) || document["proxyURL"] != "https://user:pass@[::1]:8443/" || document["heapMB"] != float64(2048) || document["cliEnabled"] != false || document["autoUpdate"] != false {
		t.Fatalf("wrong persisted schema or lost false values: %s", data)
	}
	config.ProxyURL = strings.TrimSpace(config.ProxyURL)
	got, err := loadHostApplicationConfig(state)
	if err != nil || got != config {
		t.Fatalf("round trip = %+v, %v; want %+v", got, err, config)
	}
	config.Port, config.HeapMB, config.ProxyURL, config.AutoUpdate = 65535, 32768, "", true
	if err := saveHostApplicationConfig(state, config); err != nil {
		t.Fatal(err)
	}
	got, err = loadHostApplicationConfig(state)
	if err != nil || got != config {
		t.Fatalf("replacement = %+v, %v; want %+v", got, err, config)
	}
}

func writeHostApplicationFixture(t *testing.T, state, content string) string {
	t.Helper()
	directory := filepath.Join(state, "admin")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "host-config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestHostApplicationConfigMissingFieldsKeepDefaultsAndExplicitFalse(t *testing.T) {
	state := t.TempDir()
	path := writeHostApplicationFixture(t, state, `{"cliEnabled":false,"proxyURL":"  http://127.0.0.1:7897  "}`)
	got, err := loadHostApplicationConfig(state)
	want := HostApplicationConfig{Port: 3080, ProxyURL: "http://127.0.0.1:7897", HeapMB: 0, CLIEnabled: false, AutoUpdate: true}
	if err != nil || got != want {
		t.Fatalf("partial document = %+v, %v; want %+v", got, err, want)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != `{"cliEnabled":false,"proxyURL":"  http://127.0.0.1:7897  "}` {
		t.Fatalf("load rewrote the original document: %s, %v", data, err)
	}
}

func TestHostApplicationConfigValidation(t *testing.T) {
	cases := []struct {
		name       string
		port, heap int
		proxy      string
		invalid    bool
		message    string
	}{
		{"minimum", 1, 1024, "", false, ""},
		{"maximum", 65535, 32768, "", false, ""},
		{"automatic heap", 3080, 0, "", false, ""},
		{"HTTP", 3080, 2048, "http://127.0.0.1:7897", false, ""},
		{"HTTPS auth and root", 3080, 2048, " https://user:pass@proxy.example:443/ ", false, ""},
		{"IPv6", 3080, 2048, "http://[::1]:8080", false, ""},
		{"scheme case", 3080, 2048, "HTTPS://proxy.example", false, ""},
		{"port zero", 0, 0, "", true, "port"},
		{"port negative", -1, 0, "", true, "port"},
		{"port above limit", 65536, 0, "", true, "port"},
		{"heap negative", 3080, -1, "", true, "heap"},
		{"heap below limit", 3080, 1023, "", true, "heap"},
		{"heap above limit", 3080, 32769, "", true, "heap"},
		{"SOCKS5", 3080, 0, "socks5://127.0.0.1:1080", true, "SOCKS"},
		{"SOCKS5H", 3080, 0, "socks5h://127.0.0.1:1080", true, "SOCKS"},
		{"FTP", 3080, 0, "ftp://proxy.example", true, "http"},
		{"no scheme", 3080, 0, "127.0.0.1:8080", true, "proxy"},
		{"missing host", 3080, 0, "http://", true, "host"},
		{"path", 3080, 0, "https://proxy.example/api", true, "path"},
		{"query", 3080, 0, "https://proxy.example?x=1", true, "query"},
		{"fragment", 3080, 0, "https://proxy.example/#x", true, "fragment"},
		{"whitespace", 3080, 0, "http://proxy .example", true, "whitespace"},
		{"proxy port zero", 3080, 0, "http://proxy.example:0", true, "port"},
		{"proxy port above limit", 3080, 0, "http://proxy.example:65536", true, "port"},
		{"proxy port not numeric", 3080, 0, "http://proxy.example:abc", true, "malformed"},
		{"bad IPv6", 3080, 0, "http://[not-an-ip]:8080", true, "proxy"},
		{"unbracketed IPv6", 3080, 0, "http://::1", true, "proxy"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateHostApplicationConfig(HostApplicationConfig{Port: tc.port, HeapMB: tc.heap, ProxyURL: tc.proxy})
			if (err != nil) != tc.invalid {
				t.Fatalf("validation error = %v, want invalid=%v", err, tc.invalid)
			}
			if err != nil && !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("error %q does not explain %q", err, tc.message)
			}
		})
	}
	err := validateHostApplicationConfig(HostApplicationConfig{Port: 3080, ProxyURL: "http://user:private-secret@proxy.example:bad"})
	if err == nil || strings.Contains(err.Error(), "private-secret") {
		t.Fatalf("invalid proxy error exposed credentials: %v", err)
	}
}

func TestHostApplicationConfigLoadRejectsInvalidDocumentsWithoutRewriting(t *testing.T) {
	for _, content := range []string{"", `{`, `[]`, `null`, `{"port":null}`, `{"port":"3080"}`, `{"port":0}`, `{"heapMB":1023}`, `{"proxyURL":"socks5://127.0.0.1:1080"}`, `{"cliEnabled":null}`, `{"autoUpdate":"false"}`, `{"port":3080} {}`, `{"unknown":true}`} {
		t.Run(content, func(t *testing.T) {
			state := t.TempDir()
			path := writeHostApplicationFixture(t, state, content)
			if _, err := loadHostApplicationConfig(state); err == nil {
				t.Fatalf("accepted invalid saved configuration %q", content)
			}
			data, err := os.ReadFile(path)
			if err != nil || string(data) != content {
				t.Fatalf("invalid saved configuration was modified: %s, %v", data, err)
			}
		})
	}
}

func TestHostApplicationConfigInvalidSavePreservesPreviousFile(t *testing.T) {
	state := t.TempDir()
	initial := HostApplicationConfig{Port: 3080, HeapMB: 1024, CLIEnabled: true, AutoUpdate: false}
	if err := saveHostApplicationConfig(state, initial); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(state, "admin", "host-config.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	invalid := initial
	invalid.ProxyURL = "socks5h://127.0.0.1:1080"
	if err := saveHostApplicationConfig(state, invalid); err == nil || !strings.Contains(err.Error(), "SOCKS") {
		t.Fatalf("SOCKS save did not report unsupported: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(before) {
		t.Fatalf("failed save damaged previous settings: %s, %v", after, err)
	}
	got, err := loadHostApplicationConfig(state)
	if err != nil || got != initial {
		t.Fatalf("failed save changed settings: %+v, %v", got, err)
	}
	fresh := t.TempDir()
	invalid = initial
	invalid.Port = 65536
	if err := saveHostApplicationConfig(fresh, invalid); err == nil {
		t.Fatal("invalid initial save succeeded")
	}
	if _, err := os.Stat(filepath.Join(fresh, "admin")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid initial save touched filesystem: %v", err)
	}
}

func TestHostApplicationConfigFilesystemErrorsAreReturned(t *testing.T) {
	state := t.TempDir()
	path := filepath.Join(state, "admin", "host-config.json")
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := loadHostApplicationConfig(state); err == nil {
		t.Fatal("read error was replaced with defaults")
	}
	if err := saveHostApplicationConfig(state, defaultHostApplicationConfig()); err == nil {
		t.Fatal("replacement error was swallowed")
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		t.Fatalf("failed save removed original target: %v", err)
	}
	state = t.TempDir()
	admin := filepath.Join(state, "admin")
	if err := os.WriteFile(admin, []byte("preserve me"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saveHostApplicationConfig(state, defaultHostApplicationConfig()); err == nil {
		t.Fatal("directory creation error was swallowed")
	}
	if _, err := loadHostApplicationConfig(state); err == nil {
		t.Fatal("a regular file blocking the configuration directory was treated as missing settings")
	}
	data, err := os.ReadFile(admin)
	if err != nil || string(data) != "preserve me" {
		t.Fatalf("failed save changed obstructing file: %s, %v", data, err)
	}
	if _, err := loadHostApplicationConfig(""); err == nil {
		t.Fatal("load accepted empty state directory")
	}
	if err := saveHostApplicationConfig("", defaultHostApplicationConfig()); err == nil {
		t.Fatal("save accepted empty state directory")
	}
}
