package app

import (
	"bytes"
	"context"
	"io"

	"dsh-mygo/internal/host/dsh"
)

// nativeRuntimeExport uses the captured project's own Host and official exporter.
// Each action keeps this instance while navigation may select another project.
type nativeRuntimeExport struct{ client *dsh.Client }

func (e *nativeRuntimeExport) CopyMarkdown(ctx context.Context, sessionID string) (string, error) {
	if e.client == nil {
		return "", ErrBridgeNotConnected
	}
	return e.client.CopySessionMarkdown(ctx, sessionID)
}
func (e *nativeRuntimeExport) HeadLog(ctx context.Context, sessionID string) (string, error) {
	if e.client == nil {
		return "", ErrBridgeNotConnected
	}
	return e.client.HeadSessionLog(ctx, sessionID)
}
func (e *nativeRuntimeExport) DownloadLogTo(ctx context.Context, sessionID string, dst io.Writer) (string, error) {
	if e.client == nil {
		return "", ErrBridgeNotConnected
	}
	return e.client.DownloadSessionLogTo(ctx, sessionID, dst)
}
func (e *nativeRuntimeExport) DownloadLog(ctx context.Context, sessionID string) ([]byte, string, error) {
	var dst bytes.Buffer
	name, err := e.DownloadLogTo(ctx, sessionID, &dst)
	if err != nil {
		return nil, "", err
	}
	return dst.Bytes(), name, nil
}
