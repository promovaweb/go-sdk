package supabase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// TestConfigurationErrorsHideValues proves that invalid configuration is
// reported without echoing values that may contain credentials.
func TestConfigurationErrorsHideValues(t *testing.T) {
	t.Setenv("SUPABASE_ACCESS_TOKEN", "k")
	t.Setenv("SUPABASE_TIMEOUT", "sk_live_wrong_variable")
	_, err := NewManagementClientFromEnv()
	if err == nil || strings.Contains(err.Error(), "sk_live") || !strings.Contains(err.Error(), "SUPABASE_TIMEOUT") {
		t.Errorf("NewManagementClientFromEnv() error = %v, want the variable name without its value", err)
	}

	_, err = NewManagementClient(WithBaseURL("https://user:sk_live_pass@api.supabase.example/%zz"))
	if err == nil || strings.Contains(err.Error(), "sk_live") {
		t.Errorf("NewManagementClient() error = %v, want an error without the URL", err)
	}
}

// TestNilOptionIsAnError proves that a nil [Option] is reported instead of
// being silently ignored.
func TestNilOptionIsAnError(t *testing.T) {
	t.Parallel()

	if _, err := NewManagementClient(nil); err == nil {
		t.Error("NewManagementClient(nil) error = nil, want an error")
	}
}

// TestAuthenticationFailureIsNotRetried proves that a network failure inside an
// [Authenticator] stops the call after one attempt.
func TestAuthenticationFailureIsNotRetried(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	client, err := NewManagementClient(
		WithRetry(RetryPolicy{MaxAttempts: 3}),
		WithAuth(AuthenticatorFunc(func(context.Context, *http.Request) error {
			calls.Add(1)
			return fmt.Errorf("token endpoint: %w", context.DeadlineExceeded)
		})),
	)
	if err != nil {
		t.Fatalf("NewManagementClient() error = %v", err)
	}
	_, _, err = testGetItem(t.Context(), client, "item_1")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("testGetItem() error = %v, want the authenticator cause", err)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("authenticator ran %d times, want 1", got)
	}
}

// TestLargeErrorBodyKeepsStatus proves that an error response larger than the
// limits is still reported as an [*APIError] with a truncated body.
func TestLargeErrorBodyKeepsStatus(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, strings.Repeat("x", 2*maxErrorBodyBytes))
	}))
	t.Cleanup(srv.Close)

	client, err := NewManagementClient(WithBaseURL(srv.URL), WithMaxResponseBytes(16))
	if err != nil {
		t.Fatalf("NewManagementClient() error = %v", err)
	}
	_, _, err = testGetItem(t.Context(), client, "item_1")
	apiErr, ok := errors.AsType[*APIError](err)
	if !ok || !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("testGetItem() error = %v, want ErrUnauthorized", err)
	}
	if got := len(apiErr.Body); got != maxErrorBodyBytes {
		t.Errorf("len(Body) = %d, want %d", got, maxErrorBodyBytes)
	}
}

// TestTruncatedResponseIsRetried proves that a connection closed in the middle
// of a successful response is retried for idempotent requests.
func TestTruncatedResponseIsRetried(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Content-Length", "100")
			_, _ = io.WriteString(w, `{"id":`)
			return
		}
		_, _ = io.WriteString(w, `{"id":"cus_1"}`)
	}))
	t.Cleanup(srv.Close)

	client, err := NewManagementClient(WithBaseURL(srv.URL), WithRetry(RetryPolicy{MaxAttempts: 2}))
	if err != nil {
		t.Fatalf("NewManagementClient() error = %v", err)
	}
	item, _, err := testGetItem(t.Context(), client, "item_1")
	if err != nil || item.ID != "cus_1" {
		t.Errorf("testGetItem() = %+v, %v, want cus_1 after a retry", item, err)
	}
}
