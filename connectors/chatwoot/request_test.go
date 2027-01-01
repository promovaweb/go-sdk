package chatwoot

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestTransportRetryRedirectAndErrors verifies retry, redirect, empty body, and error parsing behavior.
func TestTransportRetryRedirectAndErrors(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/retry-ok":
			if attempts.Add(1) < 2 {
				w.Header().Set("Retry-After", "0")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"Too many requests","retry_after":0}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/api/v1/redirect-ok":
			http.Redirect(w, r, "/api/v1/final", http.StatusFound)
		case "/api/v1/final":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/api/v1/redirect-cross":
			http.Redirect(w, r, "https://other.example.com/x", http.StatusFound)
		case "/api/v1/redirect-loop":
			http.Redirect(w, r, "/api/v1/redirect-loop", http.StatusFound)
		case "/api/v1/empty":
			w.WriteHeader(http.StatusNoContent)
		case "/api/v1/trailing":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true} {"extra":1}`))
		case "/api/v1/err-record-invalid":
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Request-Id", "req-422")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"Email is invalid","attributes":["email"]}`))
		case "/api/v1/err-retry-json":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"Too many requests","retry_after":30}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithBearerToken(NewSecret("tok")),
		WithLogger(slog.Default()),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 10 * time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	// Retry succeeds on second attempt.
	var res map[string]bool
	if _, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "retry-ok"}}, &res); err != nil || !res["ok"] {
		t.Fatalf("retry-ok: res=%v err=%v", res, err)
	}

	// Same-origin GET redirect succeeds.
	res = nil
	if _, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "redirect-ok"}}, &res); err != nil || !res["ok"] {
		t.Fatalf("redirect-ok: res=%v err=%v", res, err)
	}

	// Cross-origin and loop redirects are blocked.
	if _, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "redirect-cross"}}, &res); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("want errRedirectBlocked for cross-origin, got %v", err)
	}
	if _, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "redirect-loop"}}, &res); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("want errRedirectBlocked for loop, got %v", err)
	}

	// Empty body rejected unless allowEmptyBody is set.
	if _, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "empty"}}, &res); err == nil {
		t.Fatal("expected error for unexpected empty body")
	}
	if _, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "empty"}, allowEmptyBody: true}, &res); err != nil {
		t.Fatalf("allowEmptyBody should succeed, got %v", err)
	}

	// Trailing JSON data rejected.
	if _, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "trailing"}}, &res); err == nil {
		t.Fatal("expected error for trailing JSON data")
	}

	// 422 ActiveRecord::RecordInvalid shape parsed.
	_, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "err-record-invalid"}}, &res)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, ErrUnprocessableEntity) || apiErr.Message != "Email is invalid" || apiErr.RequestID != "req-422" {
		t.Fatalf("unexpected 422 error: %v", err)
	}

	// 429 JSON retry_after parsed and stops retrying when > MaxDelay.
	_, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "err-retry-json"}}, &res)
	if !errors.As(err, &apiErr) || !errors.Is(err, ErrRateLimited) || apiErr.RetryAfter != 30*time.Second {
		t.Fatalf("unexpected 429 error: %v", err)
	}

	// Invalid path segments and nil context rejected.
	if _, err = c.transport.do(nil, requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); err == nil { //nolint:staticcheck // testing nil context guard
		t.Fatal("expected error for nil context")
	}
	for _, seg := range []string{"", ".", ".."} {
		if _, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{seg}}, nil); err == nil {
			t.Fatalf("expected error for invalid path segment %q", seg)
		}
	}

	// Auth error stops immediately.
	badAuthClient, _ := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(AuthenticatorFunc(func(context.Context, *http.Request) error { return errors.New("bad cred") })),
	)
	if _, err = badAuthClient.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "final"}}, &res); err == nil || !strings.Contains(err.Error(), "authenticate request") {
		t.Fatalf("expected auth error, got %v", err)
	}
}
