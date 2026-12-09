package utils

import (
	"errors"
	"fmt"
	"net/http"
)

// Error codes shared by the API (see docs/design/architecture-decisions.md).
const (
	CodeBadRequest      = "BAD_REQUEST"
	CodeUnauthenticated = "UNAUTHENTICATED"
	CodeForbidden       = "FORBIDDEN"
	CodeNotFound        = "NOT_FOUND"
	CodeConflict        = "CONFLICT"
	CodeTooLarge        = "PAYLOAD_TOO_LARGE"
	CodeUnsupportedType = "UNSUPPORTED_MEDIA_TYPE"
	CodeValidation      = "VALIDATION_FAILED"
	CodeRateLimited     = "RATE_LIMITED"
	CodeAccountLocked   = "ACCOUNT_LOCKED"
	CodeInternal        = "INTERNAL_ERROR"
	CodeUnavailable     = "UNAVAILABLE"
)

// FieldError describes one invalid field in a validation failure.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// AppError is the one error type that crosses layer boundaries. Services return it,
// controllers hand it to responses.Error, which turns it into the JSON envelope.
type AppError struct {
	Status  int
	Code    string
	Message string
	Details []FieldError
	Err     error // underlying cause; logged but never sent to the client
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error { return e.Err }

func BadRequest(msg string) *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: CodeBadRequest, Message: msg}
}

func Unauthenticated(msg string) *AppError {
	if msg == "" {
		msg = "Please log in to continue."
	}
	return &AppError{Status: http.StatusUnauthorized, Code: CodeUnauthenticated, Message: msg}
}

func Forbidden(msg string) *AppError {
	if msg == "" {
		msg = "You do not have permission to do this."
	}
	return &AppError{Status: http.StatusForbidden, Code: CodeForbidden, Message: msg}
}

func NotFound(msg string) *AppError {
	if msg == "" {
		msg = "We could not find what you were looking for."
	}
	return &AppError{Status: http.StatusNotFound, Code: CodeNotFound, Message: msg}
}

func Conflict(msg string) *AppError {
	return &AppError{Status: http.StatusConflict, Code: CodeConflict, Message: msg}
}

func Validation(details ...FieldError) *AppError {
	return &AppError{Status: http.StatusUnprocessableEntity, Code: CodeValidation,
		Message: "Please correct the highlighted fields.", Details: details}
}

// FieldValidation is a shortcut for a validation error on a single field.
func FieldValidation(field, message string) *AppError {
	return Validation(FieldError{Field: field, Message: message})
}

func PayloadTooLarge(msg string) *AppError {
	return &AppError{Status: http.StatusRequestEntityTooLarge, Code: CodeTooLarge, Message: msg}
}

func UnsupportedMedia(msg string) *AppError {
	return &AppError{Status: http.StatusUnsupportedMediaType, Code: CodeUnsupportedType, Message: msg}
}

// Locked is returned while an account is temporarily locked after failed logins.
func Locked(msg string) *AppError {
	return &AppError{Status: http.StatusTooManyRequests, Code: CodeAccountLocked, Message: msg}
}

// RateLimited is returned when a client sends too many requests.
func RateLimited(msg string) *AppError {
	return &AppError{Status: http.StatusTooManyRequests, Code: CodeRateLimited, Message: msg}
}

func Unavailable(msg string, cause error) *AppError {
	return &AppError{Status: http.StatusServiceUnavailable, Code: CodeUnavailable, Message: msg, Err: cause}
}

// Internal wraps an unexpected error. The client only ever sees a generic message.
func Internal(cause error) *AppError {
	return &AppError{Status: http.StatusInternalServerError, Code: CodeInternal,
		Message: "Something went wrong on our side. Please try again.", Err: cause}
}

// AsAppError converts any error into an *AppError. Unknown errors become Internal.
func AsAppError(err error) *AppError {
	if err == nil {
		return nil
	}
	var ae *AppError
	if errors.As(err, &ae) {
		return ae
	}
	return Internal(err)
}
