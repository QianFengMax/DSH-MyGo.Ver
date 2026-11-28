// Package hostbridge discovers, launches, and authenticates the official DSH
// Host so a MyGo shell can call its authenticated HTTP routes (session export,
// open-in-app, and anything else the Host admits over HTTP).
//
// # What the official Host exposes
//
// The Host is the ordinary dsh Web application: @deepseek-ai/dsh-host-webserver
// listens on one loopback literal and prints nothing itself
// (packages/host/webserver/src/index.ts:5-6, 480-512), while
// @deepseek-ai/dsh-web-app announces the ready entry URL with its launch token
// on stdout (packages/bundle/web-app/src/index.ts:228-242). The listen address
// and port come from the web-app rows' defaults, "127.0.0.1" and 3080, or from
// --host/--port (packages/bundle/web-app/cordis.patch.yml:194-199,
// packages/bundle/web-app/src/startup.ts:59-81). Port 0 asks the OS for a free
// port, so the printed URL is the only place the bound port appears.
//
// Two credential forms admit those routes, and they are not interchangeable:
//
//   - Desktop form. The official Electron shell generates a 32-byte base64url
//     secret (apps/desktop/src/parent-authentication.ts:7), delivers it to the
//     owned Host over a private Node IPC channel (parent-authentication.ts:15-28,
//     apps/desktop-host/src/authentication.ts:33-69), and the Host admits the
//     Cookie "dsh-desktop-session=<secret>" (parent-authentication.ts:34-38,
//     apps/desktop-host/src/index.ts:159-168). The URL and the Cookie exist only
//     in the parent process's memory: nothing writes them to disk.
//   - Web form. A Host started as an ordinary profile (dsh web, or a launcher
//     that runs the desktop profile through profile-boot) mints a browser cookie
//     for the authority when the printed launch URL is opened: a GET on
//     "/?token=<launch token>" answers 303 with Set-Cookie
//     "dsh-auth-<sha256(authority)>=<signed payload>"
//     (packages/host/authentication-token/src/browser-auth.ts:299-349). The
//     launch token is a random 32-byte value held in process memory
//     (browser-auth.ts:73-79), so it too exists outside the process only in the
//     printed line, and only while that Host runs.
//
// # What this package therefore does
//
// Discover looks for a credential in this order: the DSH_MYGO_HOST_* environment
// variables, then files that a launcher wrote (a captured stdout log line with
// the launch URL, or a cached origin), then a caller-supplied process command
// line snapshot. A launch URL is exchanged for its admitted Cookie before it is
// returned, so every successful discovery is directly usable. Absence is
// reported as ErrNoHost; an origin found without any credential is reported as
// ErrNoCredential, or returned as a BaseURL-only Endpoint when Config allows it.
//
// Launch starts a Host itself (default: dsh --profile web --port 0 --no-open),
// waits for the printed launch URL, exchanges it, and returns the admitted
// Endpoint. The process lives as long as the caller's context: the context owns
// the Host, and cancelling it terminates the child. A readiness deadline is
// reported as ErrLaunchTimeout.
//
// CookieHeader maps a credential to a Cookie request-header value: a bare
// Desktop secret becomes "dsh-desktop-session=<secret>", and a value that
// already contains "=" is a complete Cookie header and is returned unchanged.
// That is the same two-form contract exportbridge.Config.Token accepts, so
// Endpoint.Cookie and Endpoint.Token can be passed to it directly.
//
// # Deliberately not implemented
//
// Discovery of an already-running official Desktop Host is impossible, not
// merely missing: its secret and ready URL never leave the Electron main process
// (apps/desktop/src/main.ts:545-552 keeps them in local state). This package
// therefore does not read a Desktop secret from any location, does not speak the
// Desktop host's private IPC handshake, and does not guess a port from
// --port 0 command lines. It also does not enumerate processes itself: callers
// pass the command lines they obtained, because process enumeration is a
// platform service this package has no evidence to own.
package hostbridge
