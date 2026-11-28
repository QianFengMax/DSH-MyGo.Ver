package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

// HostApplicationConfig belongs to the native application, not the installed
// Tauri host or a project profile. HeapMB == 0 leaves Node's heap limit automatic.
type HostApplicationConfig struct {
	Port       int    `json:"port"`
	ProxyURL   string `json:"proxyURL"`
	HeapMB     int    `json:"heapMB"`
	CLIEnabled bool   `json:"cliEnabled"`
	AutoUpdate bool   `json:"autoUpdate"`
}

func defaultHostApplicationConfig() HostApplicationConfig {
	return HostApplicationConfig{Port: 3080, CLIEnabled: true, AutoUpdate: true}
}

// validateHostApplicationConfig accepts the surrounding whitespace that the
// official proxy Save action trims; load and save return/store the trimmed URL.
func validateHostApplicationConfig(config HostApplicationConfig) error {
	if config.Port < 1 || config.Port > 65535 {
		return fmt.Errorf("service port must be between 1 and 65535")
	}
	if config.HeapMB != 0 && (config.HeapMB < 1024 || config.HeapMB > 32768) {
		return fmt.Errorf("heap limit must be 0 (Auto) or between 1024 and 32768 MB")
	}
	proxy := strings.TrimSpace(config.ProxyURL)
	if proxy == "" {
		return nil
	}
	if strings.IndexFunc(proxy, unicode.IsSpace) >= 0 {
		return fmt.Errorf("proxy URL must not contain whitespace")
	}
	parsed, err := url.Parse(proxy)
	if err != nil {
		// Parsing errors can include credentials from the original URL.
		return fmt.Errorf("proxy URL is malformed")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if strings.HasPrefix(scheme, "socks") {
		return fmt.Errorf("SOCKS proxy is unsupported; use an http:// or https:// proxy URL")
	}
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("proxy URL must use http:// or https://")
	}
	if parsed.Opaque != "" || !strings.Contains(proxy, "://") || parsed.Hostname() == "" {
		return fmt.Errorf("proxy URL must include a host")
	}
	if strings.HasPrefix(parsed.Host, "[") {
		address, err := netip.ParseAddr(parsed.Hostname())
		if err != nil || !address.Is6() || address.Zone() != "" {
			return fmt.Errorf("proxy URL has an invalid IPv6 host")
		}
	} else if strings.Contains(parsed.Hostname(), ":") {
		return fmt.Errorf("IPv6 proxy hosts must be enclosed in brackets")
	}
	if (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.ForceQuery || strings.Contains(proxy, "#") {
		return fmt.Errorf("proxy URL must not include a path, query, or fragment")
	}
	if port := parsed.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return fmt.Errorf("proxy port must be between 1 and 65535")
		}
	}
	return nil
}

func hostApplicationConfigPath(stateDir string) (string, error) {
	if strings.TrimSpace(stateDir) == "" {
		return "", fmt.Errorf("native application state directory is required")
	}
	return filepath.Join(stateDir, "admin", "host-config.json"), nil
}

// loadHostApplicationConfig does not create directories or rewrite the file.
// Missing files and missing fields retain the official defaults; corrupt or
// invalid saved values return an error instead of silently resetting settings.
func loadHostApplicationConfig(stateDir string) (HostApplicationConfig, error) {
	path, err := hostApplicationConfigPath(stateDir)
	if err != nil {
		return HostApplicationConfig{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		// Windows also reports a missing path when an existing ancestor is a
		// regular file. Verify the nearest existing parent before defaulting.
		for directory := filepath.Dir(path); ; directory = filepath.Dir(directory) {
			info, parentErr := os.Stat(directory)
			if parentErr == nil {
				if !info.IsDir() {
					return HostApplicationConfig{}, fmt.Errorf("read host application configuration: parent %q is not a directory", directory)
				}
				return defaultHostApplicationConfig(), nil
			}
			if !errors.Is(parentErr, os.ErrNotExist) {
				return HostApplicationConfig{}, fmt.Errorf("inspect host application configuration directory: %w", parentErr)
			}
			if filepath.Dir(directory) == directory {
				return HostApplicationConfig{}, fmt.Errorf("read host application configuration: %w", err)
			}
		}
	}
	if err != nil {
		return HostApplicationConfig{}, fmt.Errorf("read host application configuration: %w", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return HostApplicationConfig{}, fmt.Errorf("decode host application configuration: %w", err)
	}
	if fields == nil {
		return HostApplicationConfig{}, fmt.Errorf("host application configuration must be a JSON object")
	}
	for name, value := range fields {
		switch name {
		case "port", "proxyURL", "heapMB", "cliEnabled", "autoUpdate":
		default:
			return HostApplicationConfig{}, fmt.Errorf("unknown host application configuration field %q", name)
		}
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return HostApplicationConfig{}, fmt.Errorf("host application configuration field %q must not be null", name)
		}
	}
	config := defaultHostApplicationConfig()
	if err := json.Unmarshal(data, &config); err != nil {
		return HostApplicationConfig{}, fmt.Errorf("decode host application configuration: %w", err)
	}
	config.ProxyURL = strings.TrimSpace(config.ProxyURL)
	if err := validateHostApplicationConfig(config); err != nil {
		return HostApplicationConfig{}, fmt.Errorf("invalid host application configuration: %w", err)
	}
	return config, nil
}

// saveHostApplicationConfig validates before touching the filesystem, then
// replaces the destination from a flushed temporary file in the same directory.
func saveHostApplicationConfig(stateDir string, config HostApplicationConfig) error {
	path, err := hostApplicationConfigPath(stateDir)
	if err != nil {
		return err
	}
	config.ProxyURL = strings.TrimSpace(config.ProxyURL)
	if err := validateHostApplicationConfig(config); err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("encode host application configuration: %w", err)
	}
	data = append(data, '\n')
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create host application configuration directory: %w", err)
	}
	temporary, err := os.CreateTemp(directory, ".host-config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary host application configuration: %w", err)
	}
	defer func() {
		_ = temporary.Close()
		_ = os.Remove(temporary.Name())
	}()
	if _, err := temporary.Write(data); err != nil {
		return fmt.Errorf("write host application configuration: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		return fmt.Errorf("flush host application configuration: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close host application configuration: %w", err)
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return fmt.Errorf("replace host application configuration: %w", err)
	}
	return nil
}
