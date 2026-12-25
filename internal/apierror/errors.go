// specification has no dedicated "not found" status, so KindNotFound intentionally maps to 400 as well
package apierror

import (
	"fmt"
	"net/http"
)

// Kind classifies an error into one of the HTTP-status buckets defined by API specification
type Kind int

const (
	KindBadRequest Kind = iota
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindMethodNotAllowed
	KindInternal
	KindNotImplemented
)

func (k Kind) HTTPStatus() int {
	switch k {
	case KindBadRequest:
		return http.StatusBadRequest
	case KindUnauthorized:
		return http.StatusUnauthorized
	case KindForbidden:
		return http.StatusForbidden
	case KindNotFound:
		return http.StatusBadRequest
	case KindMethodNotAllowed:
		return http.StatusMethodNotAllowed
	case KindNotImplemented:
		return http.StatusNotImplemented
	case KindInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// Error: application-level error type carried through handlers and services
// Code: application-specific numeric error code reported to API clients in envelopes "error.code" field; it is independent
// of the HTTP status
type Error struct {
	Kind    Kind
	Code    int
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap exposes wrapped error so errors.Is/errors.As work through it
func (e *Error) Unwrap() error {
	return e.Err
}

// HTTPStatus returns the HTTP status that corresponds to errors kind
func (e *Error) HTTPStatus() int {
	return e.Kind.HTTPStatus()
}

// New creates an *Error without wrapped cause
func New(kind Kind, code int, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

// Wrap creates *Error that retains underlying cause for logging
func Wrap(kind Kind, code int, message string, err error) *Error {
	return &Error{Kind: kind, Code: code, Message: message, Err: err}
}

func BadRequest(code int, message string) *Error {
	return New(KindBadRequest, code, message)
}

func Unauthorized(code int, message string) *Error {
	return New(KindUnauthorized, code, message)
}

func Forbidden(code int, message string) *Error {
	return New(KindForbidden, code, message)
}

func NotFound(code int, message string) *Error {
	return New(KindNotFound, code, message)
}

func MethodNotAllowed(code int, message string) *Error {
	return New(KindMethodNotAllowed, code, message)
}

func NotImplemented(code int, message string) *Error {
	return New(KindNotImplemented, code, message)
}

// Internal wraps an internal error
func Internal(code int, message string, err error) *Error {
	return Wrap(KindInternal, code, message, err)
}
