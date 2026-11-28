package exportbridge

import (
	"errors"
	"net/http"
	"strconv"
)

// Stable machine-readable failure codes. Each sentinel's message is its code,
// so errors.Is matches an *Error carrying that code.
const (
	// CodeNotConnected is returned by Unavailable: no Host bridge is attached.
	CodeNotConnected = "export_not_connected"
	// CodeInvalidConfig reports a Config that cannot address the Host.
	CodeInvalidConfig = "export_invalid_config"
	// CodeInvalidArgument reports an empty session id before any request.
	CodeInvalidArgument = "export_invalid_argument"
	// CodeUnauthorized maps the official 401 response.
	CodeUnauthorized = "export_unauthorized"
	// CodeForbidden maps the origin/trust fence's 403 response.
	CodeForbidden = "export_forbidden"
	// CodeBadRequest maps the official 400 query-validation response.
	CodeBadRequest = "export_bad_request"
	// CodeNotFound maps the official 404 response (unknown Session).
	CodeNotFound = "export_not_found"
	// CodeServerError maps every official 5xx response.
	CodeServerError = "export_server_error"
	// CodeUnexpectedStatus maps any other non-200 response, including 3xx.
	CodeUnexpectedStatus = "export_unexpected_status"
	// CodeResponseTooLarge reports a body above Config.MaxResponseBytes.
	CodeResponseTooLarge = "export_response_too_large"
	// CodeInvalidResponse reports a 200 whose media type or headers do not
	// match the route contract.
	CodeInvalidResponse = "export_invalid_response"
	// CodeTransport reports a connection, TLS, or body-read failure.
	CodeTransport = "export_transport"
	// CodeCanceled reports a canceled context or an expired deadline.
	CodeCanceled = "export_canceled"
)

// Sentinel errors, one per code. Compare with errors.Is; the wrapped cause of an
// *Error remains reachable through errors.Is as well (for example
// context.Canceled).
var (
	ErrNotConnected     = errors.New(CodeNotConnected)
	ErrInvalidConfig    = errors.New(CodeInvalidConfig)
	ErrInvalidArgument  = errors.New(CodeInvalidArgument)
	ErrUnauthorized     = errors.New(CodeUnauthorized)
	ErrForbidden        = errors.New(CodeForbidden)
	ErrBadRequest       = errors.New(CodeBadRequest)
	ErrNotFound         = errors.New(CodeNotFound)
	ErrServerError      = errors.New(CodeServerError)
	ErrUnexpectedStatus = errors.New(CodeUnexpectedStatus)
	ErrResponseTooLarge = errors.New(CodeResponseTooLarge)
	ErrInvalidResponse  = errors.New(CodeInvalidResponse)
	ErrTransport        = errors.New(CodeTransport)
	ErrCanceled         = errors.New(CodeCanceled)
)

// Error is one stable bridge failure. Code identifies the failure for the UI,
// Status carries the HTTP status when the failure came from a response, and Err
// carries the underlying cause (context cancellation, transport error, or a
// media-type parse error).
type Error struct {
	// Code is one of the Code* constants.
	Code string
	// Status is the HTTP status code, or 0 when no response was received.
	Status int
	// Message is the human-readable sentence, without the code prefix.
	Message string
	// Err is the wrapped cause, if any.
	Err error
}

// Error renders "<code>: <message>".
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message == "" {
		return e.Code
	}
	return e.Code + ": " + e.Message
}

// Unwrap returns the underlying cause so errors.Is(err, context.Canceled) and
// errors.As(err, *url.Error) keep working.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Is matches a sentinel by code, which lets errors.Is(err, ErrNotFound) work
// without callers inspecting the concrete type.
func (e *Error) Is(target error) bool {
	if e == nil || target == nil || e.Code == "" {
		return false
	}
	return e.Code == target.Error()
}

func newError(code, message string, cause error) *Error {
	return &Error{Code: code, Message: message, Err: cause}
}

// statusError maps one non-200 response to the official route's meaning.
func statusError(status int) *Error {
	detail := "HTTP " + strconv.Itoa(status)
	if text := http.StatusText(status); text != "" {
		detail += " " + text
	}
	switch {
	case status == http.StatusBadRequest:
		return &Error{Code: CodeBadRequest, Status: status, Message: "host rejected the request (" + detail + ")"}
	case status == http.StatusUnauthorized:
		return &Error{Code: CodeUnauthorized, Status: status, Message: "host rejected the credential (" + detail + ")"}
	case status == http.StatusForbidden:
		return &Error{Code: CodeForbidden, Status: status, Message: "host refused the request (" + detail + ")"}
	case status == http.StatusNotFound:
		return &Error{Code: CodeNotFound, Status: status, Message: "session not found (" + detail + ")"}
	case status >= 500 && status <= 599:
		return &Error{Code: CodeServerError, Status: status, Message: "host failed to prepare the export (" + detail + ")"}
	default:
		return &Error{Code: CodeUnexpectedStatus, Status: status, Message: "host returned " + detail}
	}
}
