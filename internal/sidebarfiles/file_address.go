package sidebarfiles

import (
	"net/url"
	"strings"
)

// The scheme and type every file address opens with
// (util-workspace-path file-address.ts:41-42).
const fileAddressPrefix = "dsh-resource://file/"

// FileScope is which scope a file address names
// (util-workspace-path file-address.ts:27-39).
type FileScope uint8

const (
	// FileScopeSession names a file by a path the Session's workspace root
	// resolves.
	FileScopeSession FileScope = iota
	// FileScopeAbsolute names a file by its absolute path.
	FileScopeAbsolute
)

// FileAddress is a parsed `dsh-resource://file/…` address
// (util-workspace-path file-address.ts:8-39).
type FileAddress struct {
	// Scope is which scope the address names.
	Scope FileScope
	// SessionID is the Session whose Host workspace resolves the path, in the
	// session scope.
	SessionID string
	// Path is the `/`-separated path: absolute or workspace-relative in the
	// session scope, always absolute in the absolute scope.
	Path string
}

// IsAbsoluteWorkspacePath reports whether a path is absolute in either
// spelling the Host accepts: POSIX (`/a/b`) or Windows drive or UNC
// (util-workspace-path index.ts:8-13).
func IsAbsoluteWorkspacePath(path string) bool {
	if strings.HasPrefix(path, "/") {
		return true
	}
	if len(path) >= 3 && isASCIILetter(path[0]) && path[1] == ':' && (path[2] == '/' || path[2] == '\\') {
		return true
	}
	return strings.HasPrefix(path, `\\`)
}

// SessionFileAddress builds the address of a file read through one Session
// (util-workspace-path file-address.ts:59-68).
func SessionFileAddress(sessionID, path string) string {
	normalized := strings.ReplaceAll(path, `\`, "/")
	for strings.HasPrefix(normalized, "./") {
		normalized = normalized[2:]
	}
	return fileAddressPrefix + "session/" + encodeSegment(sessionID) + "/" + encodePath(normalized)
}

// AbsoluteFileAddress builds the address of a file by its absolute path
// (util-workspace-path file-address.ts:70-81).
func AbsoluteFileAddress(path string) string {
	normalized := strings.ReplaceAll(path, `\`, "/")
	unc := strings.HasPrefix(normalized, "//")
	absolute := strings.TrimLeft(normalized, "/")
	prefix := ""
	if unc {
		prefix = "/"
	}
	return fileAddressPrefix + "absolute/" + prefix + encodePath(absolute)
}

// ParseFileAddress reads a file address back into its parts without resolving
// `.` or `..`. Query and fragment suffixes are ignored; encoded path segments
// are decoded (util-workspace-path file-address.ts:83-112).
func ParseFileAddress(address string) (FileAddress, bool) {
	if !strings.HasPrefix(address, fileAddressPrefix) {
		return FileAddress{}, false
	}
	rest := address[len(fileAddressPrefix):]
	if end := strings.IndexAny(rest, "?#"); end >= 0 {
		rest = rest[:end]
	}
	segments := strings.Split(rest, "/")
	scope := segments[0]
	parts := segments[1:]
	switch scope {
	case "session":
		if len(parts) < 2 || parts[0] == "" {
			return FileAddress{}, false
		}
		sessionID, err := url.PathUnescape(parts[0])
		if err != nil {
			return FileAddress{}, false
		}
		path, ok := decodeSegments(parts[1:])
		if !ok {
			return FileAddress{}, false
		}
		return FileAddress{Scope: FileScopeSession, SessionID: sessionID, Path: strings.Join(path, "/")}, true
	case "absolute":
		if len(parts) == 0 {
			return FileAddress{}, false
		}
		// An empty first segment with more behind it is a UNC path's `//`; alone
		// it is no path.
		unc := parts[0] == "" && len(parts) > 1
		if unc {
			parts = parts[1:]
		}
		decoded, ok := decodeSegments(parts)
		if !ok || len(decoded) == 0 || decoded[0] == "" {
			return FileAddress{}, false
		}
		if unc {
			return FileAddress{Scope: FileScopeAbsolute, Path: "//" + strings.Join(decoded, "/")}, true
		}
		if len(decoded[0]) == 2 && isASCIILetter(decoded[0][0]) && decoded[0][1] == ':' {
			return FileAddress{Scope: FileScopeAbsolute, Path: strings.Join(decoded, "/")}, true
		}
		return FileAddress{Scope: FileScopeAbsolute, Path: "/" + strings.Join(decoded, "/")}, true
	}
	return FileAddress{}, false
}

// decodeSegments percent-decodes each path segment, failing as
// `decodeURIComponent` throws on a malformed escape.
func decodeSegments(segments []string) ([]string, bool) {
	decoded := make([]string, len(segments))
	for i, segment := range segments {
		value, err := url.PathUnescape(segment)
		if err != nil {
			return nil, false
		}
		decoded[i] = value
	}
	return decoded, true
}

// encodeSegment percent-encodes one id or path segment as `encodeURIComponent`
// does, keeping `:` literal for drive letters
// (util-workspace-path file-address.ts:44-47).
func encodeSegment(segment string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(segment))
	for i := 0; i < len(segment); i++ {
		char := segment[i]
		if isURIComponentByte(char) {
			b.WriteByte(char)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[char>>4])
		b.WriteByte(hex[char&0x0f])
	}
	return b.String()
}

// encodePath encodes a `/`-separated path segment by segment
// (util-workspace-path file-address.ts:49-52).
func encodePath(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		segments[i] = encodeSegment(segment)
	}
	return strings.Join(segments, "/")
}

// isURIComponentByte reports whether `encodeURIComponent` leaves a byte as
// written: the unreserved characters and `:`.
func isURIComponentByte(char byte) bool {
	switch {
	case char >= 'A' && char <= 'Z', char >= 'a' && char <= 'z', char >= '0' && char <= '9':
		return true
	}
	switch char {
	case '-', '_', '.', '!', '~', '*', '\'', '(', ')', ':':
		return true
	}
	return false
}
