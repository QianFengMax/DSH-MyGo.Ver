package exportbridge_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"dsh-mygo/internal/host/exportbridge"
)

func newServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func TestCopyMarkdownSuccess(t *testing.T) {
	const sessionID = "sess-1"
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if r.URL.Path != exportbridge.SessionMarkdownPath {
			t.Errorf("path = %q, want %q", r.URL.Path, exportbridge.SessionMarkdownPath)
		}
		if got := r.URL.Query().Get("sessionId"); got != sessionID {
			t.Errorf("sessionId = %q, want %q", got, sessionID)
		}
		if got := r.Header.Get("Cookie"); got != "dsh-desktop-session=test-token" {
			t.Errorf("Cookie = %q, want desktop session cookie", got)
		}
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("Authorization = %q, want no Authorization header", got)
		}
		if got := r.Header.Get("Accept"); got != exportbridge.MarkdownMediaType {
			t.Errorf("Accept = %q, want %q", got, exportbridge.MarkdownMediaType)
		}
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = io.WriteString(w, "# Session title\n\n> Question\n\nAnswer\n")
	})

	exporter := exportbridge.NewHTTPExporter(server.URL, "test-token")
	markdown, err := exporter.CopyMarkdown(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("CopyMarkdown() error = %v", err)
	}
	const want = "# Session title\n\n> Question\n\nAnswer\n"
	if markdown != want {
		t.Fatalf("CopyMarkdown() = %q, want %q", markdown, want)
	}
}

func TestCompleteCookieHeaderIsSentVerbatim(t *testing.T) {
	const cookie = "dsh-auth-fixture=v1.payload.signature"
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Cookie"); got != cookie {
			t.Errorf("Cookie = %q, want %q", got, cookie)
		}
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = io.WriteString(w, "# Title\n")
	})

	exporter := exportbridge.NewHTTPExporter(server.URL, cookie)
	if _, err := exporter.CopyMarkdown(context.Background(), "sess-1"); err != nil {
		t.Fatalf("CopyMarkdown() error = %v", err)
	}
}

func TestDownloadLogSuccess(t *testing.T) {
	payload := []byte("PK\x03\x04fixture-zip")
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if r.URL.Path != exportbridge.SessionLogPath {
			t.Errorf("path = %q, want %q", r.URL.Path, exportbridge.SessionLogPath)
		}
		query := r.URL.Query()
		if got := query.Get("sessionId"); got != "sess_1" {
			t.Errorf("sessionId = %q, want sess_1", got)
		}
		if got := query.Get("includeDescendants"); got != "true" {
			t.Errorf("includeDescendants = %q, want true", got)
		}
		if got := r.Header.Get("Accept"); got != exportbridge.ZipMediaType {
			t.Errorf("Accept = %q, want %q", got, exportbridge.ZipMediaType)
		}
		if got := r.Header.Get("Cookie"); got != "dsh-desktop-session=test-token" {
			t.Errorf("Cookie = %q, want desktop session cookie", got)
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="dsh-session-sess_1.zip"`)
		_, _ = w.Write(payload)
	})

	exporter := exportbridge.NewHTTPExporter(server.URL, "test-token")
	archive, filename, err := exporter.DownloadLog(context.Background(), "sess_1")
	if err != nil {
		t.Fatalf("DownloadLog() error = %v", err)
	}
	if !bytes.Equal(archive, payload) {
		t.Fatalf("DownloadLog() bytes = %q, want %q", archive, payload)
	}
	if filename != "dsh-session-sess_1.zip" {
		t.Fatalf("DownloadLog() filename = %q, want dsh-session-sess_1.zip", filename)
	}
}

func TestDownloadLogFilenameFallback(t *testing.T) {
	tests := []struct {
		name        string
		disposition string
		sessionID   string
		want        string
	}{
		{
			name:      "no content disposition",
			sessionID: "sess_1",
			want:      "dsh-session-sess_1.zip",
		},
		{
			name:        "unsafe server filename",
			disposition: `attachment; filename="../evil.zip"`,
			sessionID:   "sess_1",
			want:        "dsh-session-sess_1.zip",
		},
		{
			name:      "untrusted session id is sanitized",
			sessionID: "../evil id",
			want:      "dsh-session-___evil_id.zip",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/zip")
				if test.disposition != "" {
					w.Header().Set("Content-Disposition", test.disposition)
				}
				_, _ = io.WriteString(w, "zip")
			})
			exporter := exportbridge.NewHTTPExporter(server.URL, "token")
			_, filename, err := exporter.DownloadLog(context.Background(), test.sessionID)
			if err != nil {
				t.Fatalf("DownloadLog() error = %v", err)
			}
			if filename != test.want {
				t.Fatalf("DownloadLog() filename = %q, want %q", filename, test.want)
			}
		})
	}
}

func TestStatusMapping(t *testing.T) {
	tests := []struct {
		status int
		want   error
		code   string
	}{
		{http.StatusBadRequest, exportbridge.ErrBadRequest, exportbridge.CodeBadRequest},
		{http.StatusUnauthorized, exportbridge.ErrUnauthorized, exportbridge.CodeUnauthorized},
		{http.StatusForbidden, exportbridge.ErrForbidden, exportbridge.CodeForbidden},
		{http.StatusNotFound, exportbridge.ErrNotFound, exportbridge.CodeNotFound},
		{http.StatusInternalServerError, exportbridge.ErrServerError, exportbridge.CodeServerError},
		{http.StatusServiceUnavailable, exportbridge.ErrServerError, exportbridge.CodeServerError},
		{http.StatusFound, exportbridge.ErrUnexpectedStatus, exportbridge.CodeUnexpectedStatus},
	}
	for _, test := range tests {
		t.Run(strconv.Itoa(test.status), func(t *testing.T) {
			server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				if test.status == http.StatusFound {
					w.Header().Set("Location", "/elsewhere")
				}
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, "host failure")
			})
			exporter := exportbridge.NewHTTPExporter(server.URL, "token")
			_, err := exporter.CopyMarkdown(context.Background(), "sess-1")
			if err == nil {
				t.Fatal("CopyMarkdown() error = nil, want failure")
			}
			if !errors.Is(err, test.want) {
				t.Fatalf("errors.Is(%v, %v) = false", err, test.want)
			}
			var bridgeError *exportbridge.Error
			if !errors.As(err, &bridgeError) {
				t.Fatalf("errors.As(%v, *exportbridge.Error) = false", err)
			}
			if bridgeError.Status != test.status {
				t.Fatalf("Status = %d, want %d", bridgeError.Status, test.status)
			}
			if bridgeError.Code != test.code {
				t.Fatalf("Code = %q, want %q", bridgeError.Code, test.code)
			}
		})
	}
}

func TestResponseTooLarge(t *testing.T) {
	tests := []struct {
		name      string
		mediaType string
		flush     bool
		call      func(exportbridge.Exporter) error
	}{
		{
			name:      "markdown",
			mediaType: exportbridge.MarkdownMediaType,
			flush:     true,
			call: func(exporter exportbridge.Exporter) error {
				_, err := exporter.CopyMarkdown(context.Background(), "sess-1")
				return err
			},
		},
		{
			name:      "markdown with declared length",
			mediaType: exportbridge.MarkdownMediaType,
			call: func(exporter exportbridge.Exporter) error {
				_, err := exporter.CopyMarkdown(context.Background(), "sess-1")
				return err
			},
		},
		{
			name:      "zip",
			mediaType: exportbridge.ZipMediaType,
			flush:     true,
			call: func(exporter exportbridge.Exporter) error {
				_, _, err := exporter.DownloadLog(context.Background(), "sess-1")
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", test.mediaType)
				w.WriteHeader(http.StatusOK)
				if test.flush {
					if flusher, ok := w.(http.Flusher); ok {
						flusher.Flush()
					}
				}
				_, _ = io.WriteString(w, strings.Repeat("x", 64))
			})
			exporter, err := exportbridge.New(exportbridge.Config{
				BaseURL:          server.URL,
				Token:            "token",
				MaxResponseBytes: 8,
			})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			err = test.call(exporter)
			if !errors.Is(err, exportbridge.ErrResponseTooLarge) {
				t.Fatalf("errors.Is(%v, ErrResponseTooLarge) = false", err)
			}
			var bridgeError *exportbridge.Error
			if !errors.As(err, &bridgeError) || bridgeError.Code != exportbridge.CodeResponseTooLarge {
				t.Fatalf("error = %v, want code %q", err, exportbridge.CodeResponseTooLarge)
			}
		})
	}
}

func TestResponseAtLimit(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = io.WriteString(w, "12345678")
	})
	exporter, err := exportbridge.New(exportbridge.Config{
		BaseURL:          server.URL,
		Token:            "token",
		MaxResponseBytes: 8,
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	markdown, err := exporter.CopyMarkdown(context.Background(), "sess-1")
	if err != nil {
		t.Fatalf("CopyMarkdown() error = %v", err)
	}
	if markdown != "12345678" {
		t.Fatalf("CopyMarkdown() = %q, want 12345678", markdown)
	}
}

func TestContextCancellation(t *testing.T) {
	started := make(chan struct{})
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	})
	exporter := exportbridge.NewHTTPExporter(server.URL, "token")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := make(chan error, 1)
	go func() {
		_, err := exporter.CopyMarkdown(ctx, "sess-1")
		result <- err
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("request did not reach the test server")
	}
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("errors.Is(%v, context.Canceled) = false", err)
		}
		var bridgeError *exportbridge.Error
		if !errors.As(err, &bridgeError) || bridgeError.Code != exportbridge.CodeCanceled {
			t.Fatalf("error = %v, want code %q", err, exportbridge.CodeCanceled)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("canceled request did not return")
	}
}

func TestExpiredDeadline(t *testing.T) {
	exporter := exportbridge.NewHTTPExporter("http://127.0.0.1:1", "token")
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err := exporter.CopyMarkdown(ctx, "sess-1")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("errors.Is(%v, context.DeadlineExceeded) = false", err)
	}
	if !errors.Is(err, exportbridge.ErrCanceled) {
		t.Fatalf("errors.Is(%v, ErrCanceled) = false", err)
	}
}

func TestUnavailable(t *testing.T) {
	exporter, err := exportbridge.New(exportbridge.Config{})
	if err != nil {
		t.Fatalf("New(Config{}) error = %v", err)
	}
	if _, ok := exporter.(exportbridge.Unavailable); !ok {
		t.Fatalf("New(Config{}) = %T, want exportbridge.Unavailable", exporter)
	}

	_, err = exporter.CopyMarkdown(context.Background(), "sess-1")
	if !errors.Is(err, exportbridge.ErrNotConnected) {
		t.Fatalf("errors.Is(%v, ErrNotConnected) = false", err)
	}
	_, _, err = exporter.DownloadLog(context.Background(), "sess-1")
	if !errors.Is(err, exportbridge.ErrNotConnected) {
		t.Fatalf("errors.Is(%v, ErrNotConnected) = false", err)
	}

	wrapped := fmt.Errorf("ui state: %w", err)
	if !errors.Is(wrapped, exportbridge.ErrNotConnected) {
		t.Fatalf("errors.Is(wrapped, ErrNotConnected) = false")
	}
}

func TestNewInvalidConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  exportbridge.Config
	}{
		{name: "missing token", cfg: exportbridge.Config{BaseURL: "http://127.0.0.1:3080"}},
		{name: "missing base URL", cfg: exportbridge.Config{Token: "token"}},
		{name: "relative base URL", cfg: exportbridge.Config{BaseURL: "127.0.0.1:3080", Token: "token"}},
		{name: "unsupported scheme", cfg: exportbridge.Config{BaseURL: "ftp://127.0.0.1:3080", Token: "token"}},
		{name: "userinfo", cfg: exportbridge.Config{BaseURL: "http://user:pass@127.0.0.1:3080", Token: "token"}},
		{name: "query", cfg: exportbridge.Config{BaseURL: "http://127.0.0.1:3080?token=x", Token: "token"}},
		{name: "empty query marker", cfg: exportbridge.Config{BaseURL: "http://127.0.0.1:3080?", Token: "token"}},
		{name: "negative limit", cfg: exportbridge.Config{BaseURL: "http://127.0.0.1:3080", Token: "token", MaxResponseBytes: -1}},
		{name: "header injection", cfg: exportbridge.Config{BaseURL: "http://127.0.0.1:3080", Token: "value\r\nInjected: 1"}},
		{name: "space in bare token", cfg: exportbridge.Config{BaseURL: "http://127.0.0.1:3080", Token: "value with space"}},
		{name: "invalid cookie header", cfg: exportbridge.Config{BaseURL: "http://127.0.0.1:3080", Token: "=value"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := exportbridge.New(test.cfg)
			if !errors.Is(err, exportbridge.ErrInvalidConfig) {
				t.Fatalf("errors.Is(%v, ErrInvalidConfig) = false", err)
			}
			var bridgeError *exportbridge.Error
			if !errors.As(err, &bridgeError) || bridgeError.Code != exportbridge.CodeInvalidConfig {
				t.Fatalf("error = %v, want code %q", err, exportbridge.CodeInvalidConfig)
			}
		})
	}
}

func TestNewHTTPExporterReportsConfigErrorOnCall(t *testing.T) {
	exporter := exportbridge.NewHTTPExporter("://bad", "token")
	_, err := exporter.CopyMarkdown(context.Background(), "sess-1")
	if !errors.Is(err, exportbridge.ErrInvalidConfig) {
		t.Fatalf("errors.Is(%v, ErrInvalidConfig) = false", err)
	}
}

func TestInvalidResponseMediaType(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<html>not an export</html>")
	})
	exporter := exportbridge.NewHTTPExporter(server.URL, "token")
	_, err := exporter.CopyMarkdown(context.Background(), "sess-1")
	if !errors.Is(err, exportbridge.ErrInvalidResponse) {
		t.Fatalf("errors.Is(%v, ErrInvalidResponse) = false", err)
	}
}

func TestEmptySessionID(t *testing.T) {
	exporter := exportbridge.NewHTTPExporter("http://127.0.0.1:1", "token")
	if _, err := exporter.CopyMarkdown(context.Background(), ""); !errors.Is(err, exportbridge.ErrInvalidArgument) {
		t.Fatalf("errors.Is(%v, ErrInvalidArgument) = false", err)
	}
	if _, _, err := exporter.DownloadLog(context.Background(), ""); !errors.Is(err, exportbridge.ErrInvalidArgument) {
		t.Fatalf("errors.Is(%v, ErrInvalidArgument) = false", err)
	}
}

func TestNewWithSuppliedClient(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		_, _ = io.WriteString(w, "# Title\n")
	})
	exporter, err := exportbridge.New(exportbridge.Config{
		BaseURL: server.URL,
		Token:   "token",
		Client:  server.Client(),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := exporter.CopyMarkdown(context.Background(), "sess-1"); err != nil {
		t.Fatalf("CopyMarkdown() error = %v", err)
	}
}

func TestSuppliedClientDoesNotFollowRedirects(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
			_, _ = io.WriteString(w, "# Redirected\n")
			return
		}
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(http.StatusFound)
	})
	exporter, err := exportbridge.New(exportbridge.Config{
		BaseURL: server.URL,
		Token:   "token",
		Client:  server.Client(),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = exporter.CopyMarkdown(context.Background(), "sess-1")
	if !errors.Is(err, exportbridge.ErrUnexpectedStatus) {
		t.Fatalf("errors.Is(%v, ErrUnexpectedStatus) = false", err)
	}
}

func TestDefaultLogFilename(t *testing.T) {
	tests := []struct {
		sessionID string
		want      string
	}{
		{sessionID: "sess-1", want: "dsh-session-sess-1.zip"},
		{sessionID: "../evil id", want: "dsh-session-___evil_id.zip"},
		{sessionID: "会话", want: "dsh-session-__.zip"},
		{sessionID: "a😀b", want: "dsh-session-a__b.zip"},
	}
	for _, test := range tests {
		if got := exportbridge.DefaultLogFilename(test.sessionID); got != test.want {
			t.Errorf("DefaultLogFilename(%q) = %q, want %q", test.sessionID, got, test.want)
		}
	}
}

func TestStreamingExportHeadAndBody(t *testing.T) {
	payload := []byte("PK\x03\x04streamed-zip")
	var methods []string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		if r.URL.Path != exportbridge.SessionLogPath {
			t.Errorf("path = %q, want %q", r.URL.Path, exportbridge.SessionLogPath)
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="dsh-session-sess_2.zip"`)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(payload)
	})
	exporter := exportbridge.NewHTTPExporter(server.URL, "test-token")
	streaming := exporter
	filename, err := streaming.HeadLog(context.Background(), "sess_2")
	if err != nil || filename != "dsh-session-sess_2.zip" {
		t.Fatalf("HeadLog() = %q, %v", filename, err)
	}
	var body bytes.Buffer
	filename, err = streaming.DownloadLogTo(context.Background(), "sess_2", &body)
	if err != nil {
		t.Fatalf("DownloadLogTo() error = %v", err)
	}
	if filename != "dsh-session-sess_2.zip" || !bytes.Equal(body.Bytes(), payload) {
		t.Fatalf("DownloadLogTo() = %q, %q", filename, body.Bytes())
	}
	if len(methods) != 2 || methods[0] != http.MethodHead || methods[1] != http.MethodGet {
		t.Fatalf("methods = %v, want HEAD then GET", methods)
	}
}
