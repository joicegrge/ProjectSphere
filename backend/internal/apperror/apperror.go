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

	// Fields holds one message per invalid form field, for validation errors.
	Fields map[string]string
}

// Error makes *Error satisfy Go's built-in error interface.
func (e *Error) Error() string { return e.Message }

// New creates an application error. Prefer the helpers below when one fits.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// Validation is used when the request data breaks a rule.
func Validation(fields map[string]string) *Error {
	err := New(http.StatusUnprocessableEntity, "validation_failed", "Please check the highlighted fields.")
	err.Fields = fields
	return err
}

// BadRequest is used when the request cannot be read at all.
func BadRequest(message string) *Error {
	return New(http.StatusBadRequest, "bad_request", message)
}

// Unauthorized (401) means "we do not know who you are": please log in.
func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, "unauthorized", message)
}

// Forbidden (403) means "we know who you are, but you may not do this".
func Forbidden(message string) *Error {
	return New(http.StatusForbidden, "forbidden", message)
}

// NotFound is used when a record does not exist, and also when it belongs to
// another tenant, so that we never reveal that the record exists.
func NotFound(message string) *Error {
	return New(http.StatusNotFound, "not_found", message)
}

// Conflict is used when the request does not fit the current data, for example when
// an email is already taken. Fields may name the form fields that cause it.
func Conflict(message string, fields map[string]string) *Error {
	err := New(http.StatusConflict, "conflict", message)
	err.Fields = fields
	return err
}

// Unavailable is used when something we depend on, like the database, is down.
func Unavailable(message string) *Error {
	return New(http.StatusServiceUnavailable, "service_unavailable", message)
}

// Internal is the generic answer for unexpected failures.
func Internal() *Error {
	return New(http.StatusInternalServerError, "internal_error", "Something went wrong. Please try again.")
}
