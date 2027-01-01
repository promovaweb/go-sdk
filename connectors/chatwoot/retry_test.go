package chatwoot

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"
)

// TestRetryPolicyAndIdempotency verifies that writes never auto-retry and validates retry policy helpers.
func TestRetryPolicyAndIdempotency(t *testing.T) {
	// Only GET, HEAD, OPTIONS are retryable; writes NEVER auto-retry.
	for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		if !isIdempotentRequest(m, nil) {
			t.Fatalf("expected %s to be retryable", m)
		}
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		h := http.Header{"Idempotency-Key": []string{"k"}}
		if isIdempotentRequest(m, h) {
			t.Fatalf("expected write method %s never to auto-retry", m)
		}
	}

	if err := (RetryPolicy{MaxAttempts: 0}).validate(); err == nil {
		t.Fatal("expected error for MaxAttempts=0")
	}
	if err := (RetryPolicy{MaxAttempts: 2, MinDelay: -1}).validate(); err == nil {
		t.Fatal("expected error for negative MinDelay")
	}
	if err := (RetryPolicy{MaxAttempts: 2, MaxDelay: -1}).validate(); err == nil {
		t.Fatal("expected error for negative MaxDelay")
	}
	if err := (RetryPolicy{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second}).validate(); err == nil {
		t.Fatal("expected error for MinDelay > MaxDelay")
	}
	if err := NoRetry().validate(); err != nil {
		t.Fatalf("NoRetry validate: %v", err)
	}

	// Retryable errors vs non-retryable.
	ctx := context.Background()
	if isRetryableError(ctx, nil) || isRetryableError(ctx, context.Canceled) || isRetryableError(ctx, errRedirectBlocked) {
		t.Fatal("expected nil/canceled/redirect to be non-retryable")
	}
	if isRetryableError(ctx, &authError{err: errors.New("bad")}) {
		t.Fatal("expected authError to be non-retryable")
	}
	if isRetryableError(ctx, x509.UnknownAuthorityError{}) || isRetryableError(ctx, tls.RecordHeaderError{}) {
		t.Fatal("expected TLS errors to be non-retryable")
	}
	if !isRetryableError(ctx, io.ErrUnexpectedEOF) || !isRetryableError(ctx, context.DeadlineExceeded) {
		t.Fatal("expected UnexpectedEOF and DeadlineExceeded to be retryable")
	}

	// Backoff and Retry-After parsing.
	p := DefaultRetryPolicy()
	if d := p.backoffDelay(2); d < 0 || d > p.MaxDelay {
		t.Fatalf("unexpected backoff delay: %v", d)
	}
	now := time.Unix(1735689600, 0).UTC()
	if d, ok := parseRetryAfter("12", now); !ok || d != 12*time.Second {
		t.Fatalf("want 12s, got %v %v", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(5*time.Second).Format(http.TimeFormat), now); !ok || d != 5*time.Second {
		t.Fatalf("want 5s from HTTP-date, got %v %v", d, ok)
	}
	if _, ok := parseRetryAfter("-1", now); ok {
		t.Fatal("expected negative Retry-After to fail")
	}

	// waitRetry respects canceled context.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitRetry(cctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}
