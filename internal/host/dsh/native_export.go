package dsh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ExportSession runs the official project-side Markdown or ZIP exporter and
// streams its result to dst through a private staging file. ZIP data never
// travels over the JSON command protocol or accumulates in Go memory.
func (c *Client) ExportSession(ctx context.Context, sessionID, format string, dst io.Writer, includeDescendants bool) (string, error) {
	if format != "head" && format != "markdown" && format != "zip" {
		return "", &RequestError{Code: "native/bad-request", Message: "unsupported session export format"}
	}
	if sessionID == "" {
		return "", &RequestError{Code: "native/bad-request", Message: "session id is required"}
	}
	if format != "head" && dst == nil {
		return "", &RequestError{Code: "native/bad-request", Message: "export destination is required"}
	}
	stageDir, err := os.MkdirTemp("", "dsh-session-export-")
	if err != nil {
		return "", fmt.Errorf("dsh: create private export staging directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(stageDir) }()
	stagePath := ""
	if format != "head" {
		stagePath = filepath.Join(stageDir, "session-export")
	}
	var result SessionExport
	request := command{Op: "export-session", SessionID: sessionID, ExportFormat: format, OutputPath: stagePath, IncludeDescendants: includeDescendants}
	if err := c.call(ctx, request, &result); err != nil {
		return "", err
	}
	if result.Filename == "" {
		return "", errors.New("dsh: session export returned no filename")
	}
	if format == "head" {
		if result.Path != "" {
			return "", errors.New("dsh: filename preflight unexpectedly wrote a file")
		}
		return result.Filename, nil
	}
	if result.Path != stagePath {
		return "", errors.New("dsh: session export wrote outside its private staging file")
	}
	staged, err := os.Open(stagePath)
	if err != nil {
		return "", fmt.Errorf("dsh: open staged session export: %w", err)
	}
	_, copyErr := io.Copy(dst, staged)
	closeErr := staged.Close()
	if copyErr != nil {
		return "", fmt.Errorf("dsh: stream session export: %w", copyErr)
	}
	if closeErr != nil {
		return "", fmt.Errorf("dsh: close staged session export: %w", closeErr)
	}
	return result.Filename, nil
}

// HeadSessionLog returns the filename selected by the installed official exporter.
func (c *Client) HeadSessionLog(ctx context.Context, sessionID string) (string, error) {
	return c.ExportSession(ctx, sessionID, "head", nil, true)
}

// CopySessionMarkdown returns the official Markdown projection of one Session.
func (c *Client) CopySessionMarkdown(ctx context.Context, sessionID string) (string, error) {
	var output bytes.Buffer
	_, err := c.ExportSession(ctx, sessionID, "markdown", &output, false)
	if err != nil {
		return "", err
	}
	return output.String(), nil
}

// DownloadSessionLogTo writes one official ZIP archive while bounding memory use.
func (c *Client) DownloadSessionLogTo(ctx context.Context, sessionID string, dst io.Writer) (string, error) {
	return c.ExportSession(ctx, sessionID, "zip", dst, true)
}

// SessionExport is the filename and temporary path produced by the project's own
// session-log-export service. The staged file remains owned by the caller.
type SessionExport struct {
	Filename string
	Path     string
}
