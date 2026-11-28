package app

import (
	"context"
	"fmt"

	"dsh-mygo/internal/host/openinapp"
	"github.com/egoist/mygo/ui"
)

// openInAdapter adapts an openinapp.Opener to the shell's openInBridge face.
type openInAdapter struct {
	opener openinapp.Opener
}

func (a *openInAdapter) List(ctx context.Context) ([]openApp, error) {
	apps, err := a.opener.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]openApp, 0, len(apps))
	for _, app := range apps {
		result = append(result, openApp{ID: app.ID, Label: app.Label})
	}
	return result, nil
}

func (a *openInAdapter) Open(ctx context.Context, appID, target string) error {
	return a.opener.Open(ctx, appID, target)
}

// openInIconOpener is the optional host-icon face of an opener. The local
// opener has no icon route, so it deliberately does not implement it.
type openInIconOpener interface {
	Icon(ctx context.Context, appID string) (openinapp.Icon, error)
}

func (a *openInAdapter) Icon(ctx context.Context, appID string) (ui.ImageSource, error) {
	provider, ok := a.opener.(openInIconOpener)
	if !ok {
		return nil, ErrBridgeNotConnected
	}
	icon, err := provider.Icon(ctx, appID)
	if err != nil {
		return nil, err
	}
	if icon.ContentType != "image/png" && icon.ContentType != "" {
		return nil, fmt.Errorf("openinapp: unsupported icon type %q", icon.ContentType)
	}
	decoded, err := ui.DecodeImage(icon.Bytes)
	if err != nil {
		return nil, fmt.Errorf("openinapp: decode icon: %w", err)
	}
	return decoded, nil
}
