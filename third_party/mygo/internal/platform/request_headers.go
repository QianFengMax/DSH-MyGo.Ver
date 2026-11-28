package platform

// RequestHeaders is the change to one outgoing request. Remove is applied
// before Set; both use case-insensitive HTTP field names. Values must never
// be logged. The caller owns the data; the backend must not modify it.
type RequestHeaders struct {
	Remove []string
	Set    map[string]string
}

// RequestHeaderHandler runs on the main thread for each intercepted URL,
// including redirect targets. It returns only the policy of that exact URL.
type RequestHeaderHandler func(rawURL, existingCookie string) RequestHeaders

// RequestHeadersPage is optional: a Page without it is unsupported. Installing
// a handler waits for a web view and fails if complete interception of document
// requests (including cross-origin frames) is unavailable. done runs on the main
// thread exactly once. Passing nil releases the handler, even after Close.
// Service/shared workers belong to the profile and are outside this capability.
type RequestHeadersPage interface {
	SetRequestHeaderHandler(handler RequestHeaderHandler, done func(error))
}
