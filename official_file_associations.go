package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// The installed dsh-native-command owns discovery, registration validation, and
// Shell invocation. This carrier never changes the shared Session runtime.
//
//go:embed official_file_associations.mjs
var officialFileAssociationCarrier string

type officialFileApplication struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Default bool    `json:"default"`
	Icon    *string `json:"icon"`
}

type officialFileAssociationRequest struct {
	Operation   string `json:"operation"`
	Path        string `json:"path"`
	Application string `json:"application,omitempty"`
}

// officialFileAssociationOutput bounds complete process output, including icons.
type officialFileAssociationOutput struct {
	buffer bytes.Buffer
}

func (b *officialFileAssociationOutput) Write(value []byte) (int, error) {
	if b.buffer.Len()+len(value) > 8*1024*1024 {
		return 0, errors.New("file association output exceeded its limit")
	}
	return b.buffer.Write(value)
}

func (b *officialFileAssociationOutput) Bytes() []byte { return b.buffer.Bytes() }

func runOfficialFileAssociation(parent context.Context, root, node string, request officialFileAssociationRequest) ([]officialFileApplication, error) {
	switch request.Operation {
	case "list-file-apps", "open", "reveal":
	case "open-with":
		if request.Application == "" {
			return nil, errors.New("file application is required")
		}
	default:
		return nil, errors.New("invalid file association operation")
	}
	if root == "" || node == "" || !filepath.IsAbs(request.Path) {
		return nil, errors.New("installed runtime and absolute file path are required")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	input, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	if err := parent.Err(); err != nil {
		return nil, err
	}
	if len(input) > 65536 {
		return nil, errors.New("file association request exceeded its limit")
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	// Run the carrier as a staged module instead of a --eval argument: the
	// ordinary "node" on PATH can be a shim (node.cmd) whose command line
	// truncates a multi-kilobyte eval source, which exits 0 with no response.
	carrier, err := os.CreateTemp("", "dsh-mygo-file-associations-*.mjs")
	if err != nil {
		return nil, fmt.Errorf("stage official file association carrier: %w", err)
	}
	carrierPath := carrier.Name()
	if _, err := carrier.WriteString(officialFileAssociationCarrier); err != nil {
		_ = carrier.Close()
		_ = os.Remove(carrierPath)
		return nil, fmt.Errorf("stage official file association carrier: %w", err)
	}
	if err := carrier.Close(); err != nil {
		_ = os.Remove(carrierPath)
		return nil, fmt.Errorf("stage official file association carrier: %w", err)
	}
	defer os.Remove(carrierPath)
	command := exec.CommandContext(ctx, node, carrierPath, root)
	command.Dir = root
	stdin, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	defer stdin.Close()
	// EOF lets the carrier abort the official native command before WaitDelay
	// falls back to killing a carrier that does not respond to cancellation.
	command.Cancel = stdin.Close
	command.SysProcAttr = hiddenCommandAttr()
	// A caller's Node preload must not replace the installed official module.
	for _, pair := range os.Environ() {
		name, _, _ := strings.Cut(pair, "=")
		if !strings.EqualFold(name, "NODE_OPTIONS") && !strings.EqualFold(name, "NODE_PATH") {
			command.Env = append(command.Env, pair)
		}
	}
	var stdout, stderr officialFileAssociationOutput
	command.Stdout, command.Stderr = &stdout, &stderr
	command.WaitDelay = time.Second
	if err := command.Start(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("start official file association process: %w", err)
	}
	// Keep stdin open after the single JSON line: its EOF is caller lifetime,
	// not the request delimiter. Closing it also interrupts a blocked write.
	_, writeErr := stdin.Write(append(input, '\n'))
	if writeErr != nil {
		_ = stdin.Close()
		if ctx.Err() == nil {
			_ = command.Process.Kill()
		}
	}
	runErr := command.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if writeErr != nil {
		return nil, fmt.Errorf("write official file association request: %w", writeErr)
	}
	var response struct {
		OK           *bool           `json:"ok"`
		Message      string          `json:"message"`
		Applications json.RawMessage `json:"applications"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil || response.OK == nil {
		return nil, fmt.Errorf("invalid official file association response (process: %v)", runErr)
	}
	if !*response.OK {
		return nil, fmt.Errorf("official file association failed: %s", response.Message)
	}
	if runErr != nil {
		return nil, fmt.Errorf("official file association process failed: %w", runErr)
	}
	if request.Operation != "list-file-apps" {
		return nil, nil
	}
	return parseOfficialFileApplications(response.Applications)
}

func parseOfficialFileApplications(data []byte) ([]officialFileApplication, error) {
	var wire []struct {
		ID      *string         `json:"id"`
		Name    *string         `json:"name"`
		Default *bool           `json:"default"`
		Icon    json.RawMessage `json:"icon"`
	}
	if len(data) == 0 || data[0] != '[' || json.Unmarshal(data, &wire) != nil {
		return nil, errors.New("invalid official file application list")
	}
	apps := make([]officialFileApplication, 0, len(wire))
	for _, entry := range wire {
		if entry.ID == nil || *entry.ID == "" || entry.Name == nil || entry.Default == nil || len(entry.Icon) == 0 {
			return nil, errors.New("invalid official file application entry")
		}
		var icon *string
		if json.Unmarshal(entry.Icon, &icon) != nil {
			return nil, errors.New("invalid official file application icon")
		}
		if icon != nil && !strings.HasPrefix(*icon, "data:image/png;base64,") && !strings.HasPrefix(*icon, "data:image/svg+xml;base64,") {
			return nil, errors.New("invalid official file application icon")
		}
		apps = append(apps, officialFileApplication{ID: *entry.ID, Name: *entry.Name, Default: *entry.Default, Icon: icon})
	}
	return apps, nil
}
