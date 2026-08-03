package shelfwatch

import "fmt"

// Error is the base error type for all ShelfWatch SDK errors.
type Error struct {
	Message    string
	StatusCode int
	Body       any
}

func (e *Error) Error() string {
	return formatError(e.StatusCode, e.Message)
}

func formatError(statusCode int, message string) string {
	if statusCode != 0 {
		return fmt.Sprintf("[%d] %s", statusCode, message)
	}
	return message
}

// ValidationError is raised on 400 responses (invalid parameters)
// or invalid client configuration.
type ValidationError struct {
	Message    string
	StatusCode int
	Body       any
}

func (e *ValidationError) Error() string {
	return formatError(e.StatusCode, e.Message)
}

// AuthenticationError is raised on 401 responses.
type AuthenticationError struct {
	Message    string
	StatusCode int
	Body       any
}

func (e *AuthenticationError) Error() string {
	return formatError(e.StatusCode, e.Message)
}

// ForbiddenError is raised on 403 responses.
type ForbiddenError struct {
	Message    string
	StatusCode int
	Body       any
}

func (e *ForbiddenError) Error() string {
	return formatError(e.StatusCode, e.Message)
}

// NotFoundError is raised on 404 responses.
type NotFoundError struct {
	Message    string
	StatusCode int
	Body       any
}

func (e *NotFoundError) Error() string {
	return formatError(e.StatusCode, e.Message)
}

// RateLimitError is raised on 429 responses.
type RateLimitError struct {
	Message    string
	StatusCode int
	Body       any
}

func (e *RateLimitError) Error() string {
	return formatError(e.StatusCode, e.Message)
}

// ServerError is raised on 5xx responses.
type ServerError struct {
	Message    string
	StatusCode int
	Body       any
}

func (e *ServerError) Error() string {
	return formatError(e.StatusCode, e.Message)
}

func newError(status int, message string, body any) error {
	switch {
	case status == 400:
		return &ValidationError{Message: message, StatusCode: status, Body: body}
	case status == 401:
		return &AuthenticationError{Message: message, StatusCode: status, Body: body}
	case status == 403:
		return &ForbiddenError{Message: message, StatusCode: status, Body: body}
	case status == 404:
		return &NotFoundError{Message: message, StatusCode: status, Body: body}
	case status == 429:
		return &RateLimitError{Message: message, StatusCode: status, Body: body}
	case status >= 500:
		return &ServerError{Message: message, StatusCode: status, Body: body}
	default:
		return &Error{Message: message, StatusCode: status, Body: body}
	}
}

func newValidation(message string) error {
	return &ValidationError{Message: message}
}
