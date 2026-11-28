package app

import (
	"context"
	"errors"
	"io"
	"os"

	"dsh-mygo/internal/host/exportbridge"
	"dsh-mygo/internal/host/hostbridge"
	"dsh-mygo/internal/host/openinapp"
	"github.com/egoist/mygo/ui"
)

// The shell calls capabilities through these interfaces; the bridging layer
// provides the implementations (official host routes or local system actions).
// Until a bridge is wired the unavailable implementation returns
// ErrBridgeNotConnected, which the UI surfaces instead of pretending success.
var ErrBridgeNotConnected = errors.New("bridge: capability not connected")

// exportBridge is the session export capability (official
// packages/session-query/session-log-export registers the Markdown and ZIP
// session-log host routes).
type exportBridge interface {
	// CopyMarkdown returns the portable Markdown record of one session.
	CopyMarkdown(ctx context.Context, sessionID string) (string, error)
	// DownloadLog returns the session log archive bytes and a suggested name.
	DownloadLog(ctx context.Context, sessionID string) (content []byte, filename string, err error)
	// HeadLog performs the official HEAD preflight for the archive route.
	HeadLog(ctx context.Context, sessionID string) (filename string, err error)
	// DownloadLogTo streams the archive into w and returns its suggested name.
	DownloadLogTo(ctx context.Context, sessionID string, w io.Writer) (filename string, err error)
}

// openApp is one detected local application for the "在应用中打开" submenu.
type openApp struct {
	ID    string
	Label string
}

// openInBridge is the open-in-application capability (official ui-open-in-app).
type openInBridge interface {
	List(ctx context.Context) ([]openApp, error)
	Open(ctx context.Context, appID, target string) error
	// Icon reads one application icon; a runtime without the icon route
	// returns ErrBridgeNotConnected and the menu falls back to its glyph.
	Icon(ctx context.Context, appID string) (ui.ImageSource, error)
}

// shellBridge groups the capabilities the shell UI calls.
type shellBridge struct {
	Export exportBridge
	OpenIn openInBridge
}

// unavailableBridge fails every capability with ErrBridgeNotConnected.
type unavailableBridge struct{}

func (unavailableBridge) CopyMarkdown(context.Context, string) (string, error) {
	return "", ErrBridgeNotConnected
}

func (unavailableBridge) DownloadLog(context.Context, string) ([]byte, string, error) {
	return nil, "", ErrBridgeNotConnected
}

func (unavailableBridge) HeadLog(context.Context, string) (string, error) {
	return "", ErrBridgeNotConnected
}

func (unavailableBridge) DownloadLogTo(context.Context, string, io.Writer) (string, error) {
	return "", ErrBridgeNotConnected
}

func (unavailableBridge) List(context.Context) ([]openApp, error) { return nil, ErrBridgeNotConnected }

func (unavailableBridge) Open(context.Context, string, string) error { return ErrBridgeNotConnected }

func (unavailableBridge) Icon(context.Context, string) (ui.ImageSource, error) {
	return nil, ErrBridgeNotConnected
}

// ensureBridge connects local application opening and the selected project's
// own exporter, then upgrades both from an explicitly resolved external Host endpoint. Resolution follows the official launch model
// (packages/bundle/web-app prints `dsh web: <url>?token=`, the token exchanges
// for a cookie on the root page): environment first, then the captured launch
// URL logs, and only when explicitly enabled — a discovered Host belongs to
// whichever shell started it, so it is never assumed to be ours.
func (a *desktop) ensureBridge() {
	if a.bridge != nil {
		if exporter, ok := a.bridge.Export.(*nativeRuntimeExport); ok && exporter.client != a.client {
			a.bridge.Export = &nativeRuntimeExport{client: a.client}
		}
		return
	}
	a.bridge = &shellBridge{Export: &nativeRuntimeExport{client: a.client}, OpenIn: &openInAdapter{opener: openinapp.NewLocalOpener()}}
	endpoint, err := a.resolveHostEndpoint()
	if err != nil || endpoint.BaseURL == "" {
		return
	}
	credential := endpoint.Cookie
	if credential == "" {
		credential = endpoint.Token
	}
	if credential == "" {
		return
	}
	if exporter, exportErr := exportbridge.New(exportbridge.Config{BaseURL: endpoint.BaseURL, Token: credential}); exportErr == nil {
		if full, ok := exporter.(exportBridge); ok {
			a.bridge.Export = full
		} else {
			a.notice = "导出桥接缺少流式下载能力"
		}
	} else {
		a.notice = "导出桥接配置无效：" + exportErr.Error()
	}
	a.bridge.OpenIn = &openInAdapter{opener: openinapp.NewHostOpener(endpoint.BaseURL, credential)}
}

// resolveHostEndpoint asks the bridge discovery for a running Host. Discovery
// is opt-in: DSH_MYGO_HOST_URL/TOKEN/COOKIE always count, while the log scan is
// gated by DSH_MYGO_HOST_DISCOVER so we never silently attach to another shell.
func (a *desktop) resolveHostEndpoint() (hostbridge.Endpoint, error) {
	cfg := hostbridge.Config{LookupEnv: os.LookupEnv}
	if os.Getenv("DSH_MYGO_HOST_DISCOVER") != "" {
		cfg.Files = hostbridge.DefaultLocations()
	}
	return hostbridge.Discover(a.ctx, cfg)
}
