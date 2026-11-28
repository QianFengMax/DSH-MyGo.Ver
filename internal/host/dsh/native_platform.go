package dsh

import "context"

// PreparedPlatformDocument holds private Host credentials for one controlled
// Platform document. Never return it through a renderer or account RPC.
type PreparedPlatformDocument struct {
	Generation uint64            `json:"generation"`
	Origin     string            `json:"origin"`
	URL        string            `json:"url"`
	Token      string            `json:"token"`
	UserID     *string           `json:"userId"`
	Headers    map[string]string `json:"headers"`
	Locale     string            `json:"locale"`
}

// PreparePlatform prepares usage or top-up in the administration runtime.
// Metadata carries version, locale and timezoneOffsetSeconds for this request.
// A successful preparation invalidates the previous Platform generation.
func (c *Client) PreparePlatform(ctx context.Context, page string, metadata map[string]any) (PreparedPlatformDocument, error) {
	if ctx != nil && ctx.Err() != nil {
		return PreparedPlatformDocument{}, ctx.Err()
	}
	var document PreparedPlatformDocument
	if err := c.call(ctx, command{Op: "platform-prepare", Args: []any{page, metadata}}, &document); err != nil {
		return PreparedPlatformDocument{}, err
	}
	return document, nil
}

// ReleasePlatform releases only the named generation; stale releases are harmless.
func (c *Client) ReleasePlatform(ctx context.Context, generation uint64) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return c.call(ctx, command{Op: "platform-release", Args: []any{generation}}, nil)
}
