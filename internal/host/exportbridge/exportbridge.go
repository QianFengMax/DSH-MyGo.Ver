package exportbridge

import (
	"context"
	"io"
	"net/http"
)

// Official route paths and response media types. They mirror
// SESSION_MARKDOWN_EXPORT_PATH, SESSION_LOG_EXPORT_PATH, and the content types
// set by session-log-export/src/index.ts.
const (
	// SessionMarkdownPath is the Markdown copy route.
	SessionMarkdownPath = "/api/session.markdown"
	// SessionLogPath is the ZIP download route.
	SessionLogPath = "/api/session.export"
	// MarkdownMediaType is the Markdown route's success media type.
	MarkdownMediaType = "text/markdown"
	// ZipMediaType is the ZIP route's success media type.
	ZipMediaType = "application/zip"
	// DesktopSessionCookie is the cookie name the official Desktop Host's
	// authentication-desktop provider accepts.
	DesktopSessionCookie = "dsh-desktop-session"
	// DefaultMaxResponseBytes bounds one buffered response: 128 MiB. It is a
	// bridge memory-safety policy, not an official route limit.
	DefaultMaxResponseBytes int64 = 128 << 20
)

// StreamingExporter is the desktop download path: the browser controller sends
// HEAD first for the filename, then streams GET into the system download. The
// buffered Exporter remains for callers that need the bytes in memory.
type StreamingExporter interface {
	// HeadLog performs the official HEAD preflight and returns the suggested
	// archive filename.
	HeadLog(ctx context.Context, sessionID string) (string, error)
	// DownloadLogTo streams one Session's ZIP archive into w and returns the
	// suggested filename. The caller owns w.
	DownloadLogTo(ctx context.Context, sessionID string, w io.Writer) (string, error)
}

// Exporter reads the two official session export surfaces.
type Exporter interface {
	// CopyMarkdown returns the complete committed transcript for one Session as
	// Markdown, ending in exactly one newline.
	CopyMarkdown(ctx context.Context, sessionID string) (string, error)
	// DownloadLog returns one Session's ZIP archive (the Session log, its
	// descendants, and referenced attachments) and the suggested filename from
	// the route's Content-Disposition header. The media type is always
	// application/zip, so it is not returned separately.
	DownloadLog(ctx context.Context, sessionID string) ([]byte, string, error)
}

// Config describes the Host connection used by New.
//
// The zero value means no bridge is attached and selects Unavailable. A
// partially filled Config is invalid and New reports ErrInvalidConfig.
type Config struct {
	// BaseURL is the Host origin, optionally with a mount path, for example
	// "http://127.0.0.1:3080". Only http and https are accepted; userinfo,
	// queries, and fragments are rejected. The cookie is a bearer credential, so
	// use https for any non-loopback authority.
	BaseURL string
	// Token is the official Desktop Host session secret, or a complete Cookie
	// header ("name=value[; name=value...]"). See the package documentation for
	// why this is a cookie and not an Authorization bearer token.
	Token string
	// MaxResponseBytes bounds one buffered response body. Zero uses
	// DefaultMaxResponseBytes; negative values are invalid.
	MaxResponseBytes int64
	// Client optionally supplies the HTTP client. The exporter shallow-copies it,
	// disables redirect following, and ignores its cookie jar; Token remains the
	// single credential. A nil Transport uses the bridge default (direct, no
	// proxy); a supplied Transport is shared. Nil Client uses the bridge default
	// client.
	Client *http.Client
}

// Unavailable is the Exporter used when no Host bridge is attached. Every call
// returns ErrNotConnected so the UI can match it with errors.Is and show its
// "未接入" state without treating the absence as a transport failure.
type Unavailable struct{}

// CopyMarkdown implements Exporter.
func (Unavailable) CopyMarkdown(context.Context, string) (string, error) {
	return "", ErrNotConnected
}

// DownloadLog implements Exporter.
func (Unavailable) DownloadLog(context.Context, string) ([]byte, string, error) {
	return nil, "", ErrNotConnected
}

// HeadLog implements StreamingExporter.
func (Unavailable) HeadLog(context.Context, string) (string, error) { return "", ErrNotConnected }

// DownloadLogTo implements StreamingExporter.
func (Unavailable) DownloadLogTo(context.Context, string, io.Writer) (string, error) {
	return "", ErrNotConnected
}

// New builds the bridge selected by cfg. An empty cfg returns Unavailable and a
// nil error; a partially filled or malformed cfg returns ErrInvalidConfig.
func New(cfg Config) (Exporter, error) {
	if cfg.isZero() {
		return Unavailable{}, nil
	}
	exporter, err := newHTTPExporter(cfg)
	if err != nil {
		return nil, err
	}
	return exporter, nil
}

func (c Config) isZero() bool {
	return c.BaseURL == "" &&
		c.Token == "" &&
		c.MaxResponseBytes == 0 &&
		c.Client == nil
}

var (
	_ Exporter          = Unavailable{}
	_ Exporter          = (*HTTPExporter)(nil)
	_ StreamingExporter = Unavailable{}
	_ StreamingExporter = (*HTTPExporter)(nil)
)
