package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Sentinel errors returned via errors.Is against *APIError values.
var (
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("api: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("api: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("api: not found")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("api: rate limited")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("api: server error")
)

// APIError represents an unsuccessful HTTP response returned by an upstream API.
// Use errors.As to inspect fields and errors.Is to match against ErrUnauthorized,
// ErrForbidden, ErrNotFound, ErrRateLimited, or ErrServer.
type APIError struct {
	StatusCode int           `json:"status_code"`
	Code       string        `json:"code,omitempty"`
	Message    string        `json:"message,omitempty"`
	RequestID  string        `json:"request_id,omitempty"`
	RetryAfter time.Duration `json:"retry_after,omitempty"`
	Body       string        `json:"body,omitempty"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "api: status %d", e.StatusCode)
	if text := http.StatusText(e.StatusCode); text != "" {
		b.WriteByte(' ')
		b.WriteString(text)
	}
	if e.Code != "" {
		fmt.Fprintf(&b, " (%s)", e.Code)
	}
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	if e.RequestID != "" {
		fmt.Fprintf(&b, " [request_id=%s]", e.RequestID)
	}
	return b.String()
}

// Is reports whether e matches one of the sentinel errors defined by this package.
func (e *APIError) Is(target error) bool {
	if e == nil {
		return false
	}
	switch target {
	case ErrUnauthorized:
		return e.StatusCode == http.StatusUnauthorized
	case ErrForbidden:
		return e.StatusCode == http.StatusForbidden
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrRateLimited:
		return e.StatusCode == http.StatusTooManyRequests
	case ErrServer:
		return e.StatusCode >= http.StatusInternalServerError && e.StatusCode <= 599
	default:
		return false
	}
}
