package api_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/api"
)

func TestAPIErrorSentinelsAndFormatting(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		wantErr  error
		notMatch error
	}{
		{"unauthorized", http.StatusUnauthorized, api.ErrUnauthorized, api.ErrForbidden},
		{"forbidden", http.StatusForbidden, api.ErrForbidden, api.ErrUnauthorized},
		{"not found", http.StatusNotFound, api.ErrNotFound, api.ErrServer},
		{"rate limited", http.StatusTooManyRequests, api.ErrRateLimited, api.ErrServer},
		{"internal server error", http.StatusInternalServerError, api.ErrServer, api.ErrNotFound},
		{"service unavailable", http.StatusServiceUnavailable, api.ErrServer, api.ErrRateLimited},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			apiErr := &api.APIError{
				StatusCode: tc.status,
				Code:       "err_code",
				Message:    "something went wrong",
				RequestID:  "req_123",
				RetryAfter: 2 * time.Second,
			}

			if !errors.Is(apiErr, tc.wantErr) {
				t.Fatalf("errors.Is(%v, %v) = false, want true", apiErr, tc.wantErr)
			}
			if errors.Is(apiErr, tc.notMatch) {
				t.Fatalf("errors.Is(%v, %v) = true, want false", apiErr, tc.notMatch)
			}

			msg := apiErr.Error()
			for _, want := range []string{"err_code", "something went wrong", "req_123"} {
				if !strings.Contains(msg, want) {
					t.Errorf("Error() = %q, missing %q", msg, want)
				}
			}
		})
	}
}
