// Package apperror defines the errors that are safe to show to API clients.
//
// Services return these errors, and one middleware turns them into HTTP
// responses. Any other error is treated as an internal failure: it is logged,
// and its details are hidden from the client.
package apperror

import "net/http"

// Error is an expected failure with an HTTP status and a public message.
type Error struct {
	Status  int    // HTTP status code
	Code    string // stable code the frontend can check, e.g. "not_found"
	Message string // human-readable message
}

// Error makes *Error satisfy Go's built-in error interface.
func (e *Error) Error() string { return e.Message }

// New creates an application error. Prefer the helpers below when one fits.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// NotFound is used when a record does not exist, and also when it belongs to
// another tenant, so that we never reveal that the record exists.
func NotFound(message string) *Error {
	return New(http.StatusNotFound, "not_found", message)
}

// Unavailable is used when something we depend on, like the database, is down.
func Unavailable(message string) *Error {
	return New(http.StatusServiceUnavailable, "service_unavailable", message)
}

// Internal is the generic answer for unexpected failures.
func Internal() *Error {
	return New(http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
}
