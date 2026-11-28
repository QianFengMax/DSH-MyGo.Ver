// Package exportbridge adapts the two authenticated Host routes owned by
// @deepseek-ai/dsh-session-log-export to the MyGo desktop client.
//
// # Official routes
//
// The route paths are defined in
// packages/session-query/session-log-export/src/routes.ts and registered in
// src/index.ts. Both are exact Connection Fetch routes that support GET and
// HEAD. The Markdown copy controller calls GET directly; the ZIP download
// controller sends HEAD first as a preflight, then lets the browser download
// manager issue GET.
//
//	GET /api/session.markdown?sessionId=<id>
//	GET /api/session.export?sessionId=<id>[&includeDescendants=true|false]
//
// Markdown success is 200 text/markdown; charset=utf-8 with the complete
// committed transcript. The formatter's output always ends in exactly one
// newline. Missing or empty sessionId is 400. A missing Session is 404;
// session-query reports it with the stable code SESSION_QUERY_SESSION_NOT_FOUND.
// Every other read or persistence-metadata failure is a sanitized 500 whose
// body does not echo the host path.
//
// ZIP success is 200 application/zip with
// Content-Disposition: attachment; filename="dsh-session-<safe-id>.zip", where
// the id segment keeps only [A-Za-z0-9_-] (every other UTF-16 code unit becomes
// "_").
// Missing or empty sessionId, and includeDescendants other than "true" or
// "false", are 400. A missing root log is 404. Missing services or a root
// flush/open/read failure is a sanitized 500. The official browser controller
// always requests includeDescendants=true.
//
// # Authentication
//
// Neither route accepts an Authorization or Bearer header. Both are admitted by
// ConnectionAuthentication: the Web Host accepts a signed cookie named
// dsh-auth-<sha256(authority)>, either a v1 browser cookie minted by opening the
// token URL or a v2 API cookie minted by
// GET /connect?token=<launch-token>[&interactions=answer|none], which answers
// 302 with Set-Cookie and Location ./api/remote.mux. The official Desktop Host
// (apps/desktop-host plus packages/host/authentication-desktop) accepts
// Cookie: dsh-desktop-session=<43-character base64url secret>; the Electron main
// process generates that secret and delivers it over private IPC.
//
// NewHTTPExporter therefore sends a Cookie header, not Authorization. Its token
// argument is either a bare desktop session secret (sent as
// dsh-desktop-session=<token>) or a complete cookie header such as
// "dsh-auth-...=v1...", which is sent verbatim. A Web deployment whose caller
// holds only the launch token must perform the /connect exchange itself and pass
// the resulting cookie pair; this package does not exchange launch tokens. The
// signed cookie is bound to the request authority, so BaseURL must use the same
// host and port that minted it.
//
// # Deviations from the browser client
//
//   - DownloadLog issues GET directly. The browser download controller performs
//     a HEAD preflight before handing the same route to the browser's download
//     manager; this bridge reports the failure from the GET instead.
//   - Both methods buffer the complete response because the Exporter interface
//     returns string or []byte. DefaultMaxResponseBytes bounds that buffer. The
//     official routes do not impose a bridge-side size limit.
//   - A 200 response whose media type is not the route's declared type is
//     rejected as protocol failure instead of being returned to the UI.
//   - Redirects are not followed (the default client returns the 3xx and the
//     bridge maps it to a status error). The browser fetch follows redirects.
//   - DownloadLog returns the suggested filename from Content-Disposition, with
//     the official dsh-session-<safe-id>.zip fallback. The media type is fixed to
//     application/zip by the route, so it is not a separate return value.
//
// The zero Config selects Unavailable, which reports ErrNotConnected. The UI
// can match that sentinel with errors.Is and show its "未接入" state.
package exportbridge
