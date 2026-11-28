package openinapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type localIconCache struct {
	mu       sync.Mutex
	complete bool
	icon     Icon
	err      error
}

// Icon returns the resolved application's actual local icon as PNG (32px on
// Windows, at most 128px on macOS). Missing resources return fs.ErrNotExist;
// they are never replaced with a manufactured glyph. Extraction is cached until
// that application re-resolves. Caller cancellation does not poison the cache.
func (o *LocalOpener) Icon(ctx context.Context, appID string) (Icon, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, err := o.resolution(ctx); err != nil {
		return Icon{}, err
	}
	// A launch may refresh its entry while a menu requests its icon. Capture the
	// current entry under the resolution lock before doing extraction work.
	o.mu.Lock()
	found, ok := o.resolved[appID]
	o.mu.Unlock()
	if !ok {
		return Icon{}, fmt.Errorf("%w: %s", ErrUnknownApp, appID)
	}
	cache := found.icon
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Icon{}, err
	}
	if !cache.complete {
		extractionCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		var icon Icon
		var err error
		switch {
		case found.launch.iconPath == "":
			err = fs.ErrNotExist
		case o.internals.platform == platformDarwin:
			icon, err = o.bundleIcon(extractionCtx, found.launch.iconPath)
		case o.internals.platform == platformWindows:
			icon, err = extractExecutableIcon(extractionCtx, found.launch.iconPath)
		default:
			err = fs.ErrNotExist
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Icon{}, ctxErr
		}
		cache.icon, cache.err, cache.complete = icon, err, true
	}
	// A menu consumer may retain or transform the bytes; its writes must not
	// corrupt the next consumer's cached PNG.
	icon := cache.icon
	icon.Bytes = bytes.Clone(icon.Bytes)
	return icon, cache.err
}

// bundleIcon follows icons.ts: CFBundleIconFile, otherwise Resources/*.icns,
// then the stock sips converter. Both commands receive paths as argv elements.
func (o *LocalOpener) bundleIcon(ctx context.Context, bundle string) (Icon, error) {
	resources := filepath.Join(bundle, "Contents", "Resources")
	iconFile := ""
	plist, err := o.internals.runHostCommand(ctx, "plutil", "-convert", "json", "-o", "-", filepath.Join(bundle, "Contents", "Info.plist"))
	if err == nil {
		var info struct {
			IconFile string `json:"CFBundleIconFile"`
		}
		if json.Unmarshal([]byte(plist), &info) == nil && info.IconFile != "" {
			iconFile = info.IconFile
			if !strings.HasSuffix(iconFile, ".icns") {
				iconFile += ".icns"
			}
		}
	}
	if iconFile == "" {
		entries, err := os.ReadDir(resources)
		if err != nil {
			return Icon{}, fmt.Errorf("openinapp: bundle icon: %w", err)
		}
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".icns") {
				iconFile = entry.Name()
				break
			}
		}
	}
	source := filepath.Join(resources, iconFile)
	if iconFile == "" || !isFile(source) {
		return Icon{}, fmt.Errorf("openinapp: no bundle icon: %w", fs.ErrNotExist)
	}
	if err := ctx.Err(); err != nil {
		return Icon{}, err
	}
	work, err := os.MkdirTemp("", "dsh-open-in-app-")
	if err != nil {
		return Icon{}, fmt.Errorf("openinapp: icon workspace: %w", err)
	}
	defer os.RemoveAll(work)
	target := filepath.Join(work, "icon.png")
	if _, err := o.internals.runHostCommand(ctx, "sips", "-s", "format", "png", "-Z", "128", source, "--out", target); err != nil {
		return Icon{}, fmt.Errorf("openinapp: convert bundle icon: %w", err)
	}
	file, err := os.Open(target)
	if err != nil {
		return Icon{}, fmt.Errorf("openinapp: converted icon: %w", err)
	}
	defer file.Close()
	const maxIconBytes = 2 << 20
	data, err := io.ReadAll(io.LimitReader(file, maxIconBytes+1))
	if err != nil {
		return Icon{}, fmt.Errorf("openinapp: read converted icon: %w", err)
	}
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || len(data) > maxIconBytes || config.Width < 1 || config.Height < 1 || config.Width > 128 || config.Height > 128 {
		return Icon{}, fmt.Errorf("openinapp: converter did not return a bounded PNG")
	}
	return Icon{Bytes: data, ContentType: "image/png"}, nil
}
