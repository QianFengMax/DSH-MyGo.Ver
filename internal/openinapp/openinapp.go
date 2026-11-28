// Package openinapp is the Go bridge for the official "在应用中打开" (Open in)
// application submenu: the browser half is
// @deepseek-ai/dsh-client-ui-open-in-app and the capability it consumes is
// @deepseek-ai/dsh-host-open-in-app.
//
// Upstream sources read for this bridge:
//
//	.research/upstream/dsh-full/packages/host/open-in-app/README.md
//	.research/upstream/dsh-full/packages/host/open-in-app/src/index.ts
//	.research/upstream/dsh-full/packages/host/open-in-app/src/shared.ts
//	.research/upstream/dsh-full/packages/host/open-in-app/src/catalog.ts
//	.research/upstream/dsh-full/packages/host/open-in-app/src/resolver.ts
//	.research/upstream/dsh-full/packages/host/open-in-app/tests/host-routes.spec.ts
//	.research/upstream/dsh-full/packages/client/ui-open-in-app/README.md
//	.research/upstream/dsh-full/packages/client/ui-open-in-app/src/client/applications.ts
//	.research/upstream/dsh-full/packages/client/ui-open-in-app/src/client/controller.ts
//	.research/upstream/dsh-full/packages/client/ui-open-in-app/src/client/session-open-with.ts
//	.research/upstream/dsh-full/packages/client/ui-open-in-app/src/client/locales.ts
//	.research/upstream/dsh-full/packages/client/ui-open-in-app/tests/controller.client.spec.ts
//	.research/upstream/dsh-full/packages/host/authentication-token/src/browser-auth.ts
//	.research/upstream/dsh-full/packages/util/native-command/src/path-opener.ts
//	.research/upstream/dsh-full/packages/subprocess/subprocess/src/index.ts
//
// The capability has one transport: three host WebServer routes
// (GET /open-in-app/apps, GET /open-in-app/icon/<id>, POST /open-in-app/open).
// No Desktop IPC or host service carries it; apps/desktop registers no
// open-in-app channel. The host resolves a compile-time catalog against the
// local machine once per host process and answers with ids only: labels, kinds,
// and icons are the client's own. HostOpener speaks those routes; LocalOpener
// repeats the host's Windows resolution locally for a composition that has no
// Node host. README.md in this directory records the evidence for both.
package openinapp

import (
	"context"
	"errors"
)

// Icon is one app icon served by the host's icon route.
type Icon struct {
	Bytes       []byte
	ContentType string
}

// App is one application the submenu can open a workspace directory with.
type App struct {
	// ID is the host catalog id ("vscode", "explorer", ...). It is the wire
	// identity: the open request sends it back unchanged.
	ID string
	// Label is the display name. The host reports ids only, so the name comes
	// from this package's copy of the official client dictionary; its key there
	// is "app." + ID, which a caller with another locale can re-resolve.
	Label string
	// Kind groups the entry for menu rendering. It is derived from the four
	// groups the host README names; the wire carries no kind.
	Kind string
}

// Application groups, in the order the host README lists the catalog.
const (
	// KindFileManager is the operating system's file manager (Explorer,
	// Finder, xdg-open), which the host launches through the OS shell's open
	// verb.
	KindFileManager = "file-manager"
	// KindEditor is an editor or IDE.
	KindEditor = "editor"
	// KindGit is a Git GUI.
	KindGit = "git"
	// KindTerminal is a terminal emulator or shell launcher.
	KindTerminal = "terminal"
)

// Opener lists the applications this composition can open a directory with and
// runs one launch.
type Opener interface {
	// List answers the installed applications in menu order. An empty result
	// means "no Open in item", never an error.
	List(ctx context.Context) ([]App, error)
	// Open launches appID on target, an absolute path naming an existing
	// directory. The official routes acknowledge the handoff, not a finished
	// application start.
	Open(ctx context.Context, appID, target string) error
}

// Failure classes a shell maps to its own message. Every launch failure is one
// toast in the official client, so the distinctions here serve logging and the
// decision to hide the menu rather than separate copy.
var (
	// ErrNotConnected reports that the host capability is not reachable: the
	// composition does not mount @deepseek-ai/dsh-host-open-in-app, the host
	// cannot be reached, or the credential exchange route is absent. Unavailable
	// always answers this sentinel.
	ErrNotConnected = errors.New("openinapp: host capability not connected")
	// ErrUnauthorized reports that the host refused the credential (HTTP 401 or
	// 403, including the owner-principal check on every route).
	ErrUnauthorized = errors.New("openinapp: host refused the credential")
	// ErrRejected reports that the host rejected the request as malformed (HTTP
	// 400, 405, 413, or 415). The host answers 400 both for an unknown or
	// unavailable application and for a bad path, so a caller that needs the
	// difference reads HostError.Message.
	ErrRejected = errors.New("openinapp: host rejected the request")
	// ErrLaunchFailed reports that the host accepted the request but the
	// application did not start (HTTP 502 launch-failed), or that the local
	// launcher failed.
	ErrLaunchFailed = errors.New("openinapp: launching the application failed")
	// ErrUnknownApp reports an application id this composition does not offer.
	ErrUnknownApp = errors.New("openinapp: unknown or unavailable application")
	// ErrInvalidTarget reports a target the official open route refuses for its
	// form: empty or not absolute.
	ErrInvalidTarget = errors.New("openinapp: target must be an absolute path")
	// ErrTargetNotFound reports an absolute target that is not an existing
	// directory, the official open route's 404 case.
	ErrTargetNotFound = errors.New("openinapp: target is not an existing directory")
)

// Compile-time assertions that every implementation satisfies Opener.
var (
	_ Opener = (*HostOpener)(nil)
	_ Opener = Unavailable{}
	_ Opener = (*LocalOpener)(nil)
)
