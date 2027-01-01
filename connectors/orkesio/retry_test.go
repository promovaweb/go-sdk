package orkesio

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// TestRetryPolicyValidate verifies RetryPolicy validation rules.
func TestRetryPolicyValidate(t *testing.T) {
	if err := DefaultRetryPolicy().validate(); err != nil {
		t.Fatalf("DefaultRetryPolicy: %v", err)
	}
	if err := NoRetry().validate(); err != nil {
		t.Fatalf("NoRetry: %v", err)
	}
	for _, bad := range []RetryPolicy{
		{MaxAttempts: 0},
		{MaxAttempts: 2, MinDelay: -1},
		{MaxAttempts: 2, MaxDelay: -1},
		{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second},
	} {
		if err := bad.validate(); err == nil {
			t.Fatalf("expected error for %+v", bad)
		}
	}
}

// TestIsIdempotentRequestOnlySafeMethods verifies only GET, HEAD, and OPTIONS retry automatically.
func TestIsIdempotentRequestOnlySafeMethods(t *testing.T) {
	for _, m := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		if !isIdempotentRequest(m) {
			t.Fatalf("expected %s to be retryable", m)
		}
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if isIdempotentRequest(m) {
			t.Fatalf("expected %s NEVER to be retried automatically", m)
		}
	}
}

// TestIsRetryableStatusAndError verifies retryable HTTP status codes and transport errors.
func TestIsRetryableStatusAndError(t *testing.T) {
	for _, st := range []int{408, 429, 502, 503, 504} {
		if !isRetryableStatus(st) {
			t.Fatalf("expected %d to be retryable", st)
		}
	}
	if isRetryableStatus(400) || isRetryableStatus(500) {
		t.Fatal("400 and 500 must not be retryable")
	}

	ctx := context.Background()
	canceled, cancel := context.WithCancel(ctx)
	cancel()

	if isRetryableError(ctx, nil) || isRetryableError(canceled, io.ErrUnexpectedEOF) {
		t.Fatal("nil or canceled ctx must not retry")
	}
	if isRetryableError(ctx, context.Canceled) || isRetryableError(ctx, errRedirectBlocked) {
		t.Fatal("canceled or redirectBlocked must not retry")
	}
	if isRetryableError(ctx, &authError{err: ErrMissingToken}) {
		t.Fatal("authError must not retry")
	}
	if !isRetryableError(ctx, io.ErrUnexpectedEOF) || !isRetryableError(ctx, context.DeadlineExceeded) {
		t.Fatal("ErrUnexpectedEOF and DeadlineExceeded should retry")
	}
	if isRetryableError(ctx, x509.UnknownAuthorityError{}) || isRetryableError(ctx, tls.RecordHeaderError{}) {
		t.Fatal("TLS/x509 errors must not retry")
	}
	if !isRetryableError(ctx, &net.OpError{Op: "read", Err: errors.New("reset")}) {
		t.Fatal("net.OpError should retry")
	}
}

// TestBackoffAndRetryAfter verifies exponential backoff, Retry-After parsing, and wait cancellation.
func TestBackoffAndRetryAfter(t *testing.T) {
	p := RetryPolicy{MaxAttempts: 5, MinDelay: 10 * time.Millisecond, MaxDelay: 25 * time.Millisecond}
	for a := 1; a <= 5; a++ {
		d := p.backoffDelay(a)
		if d < 0 || d > p.MaxDelay {
			t.Fatalf("attempt %d delay %v out of range", a, d)
		}
	}
	if (RetryPolicy{MaxAttempts: 2, MinDelay: 0}).backoffDelay(1) != 0 {
		t.Fatal("zero minDelay should return 0")
	}

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	if d, ok := parseRetryAfter("5", now); !ok || d != 5*time.Second {
		t.Fatalf("parseRetryAfter(5) = (%v, %v)", d, ok)
	}
	if _, ok := parseRetryAfter("-1", now); ok {
		t.Fatal("negative Retry-After should fail")
	}
	if _, ok := parseRetryAfter("", now); ok {
		t.Fatal("empty Retry-After should fail")
	}
	future := now.Add(10 * time.Second).Format(http.TimeFormat)
	if d, ok := parseRetryAfter(future, now); !ok || d != 10*time.Second {
		t.Fatalf("parseRetryAfter(http-date) = (%v, %v)", d, ok)
	}
	past := now.Add(-10 * time.Second).Format(http.TimeFormat)
	if d, ok := parseRetryAfter(past, now); !ok || d != 0 {
		t.Fatalf("parseRetryAfter(past) = (%v, %v)", d, ok)
	}
	if err := waitRetry(context.Background(), 0); err != nil {
		t.Fatalf("waitRetry(0): %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitRetry(ctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("waitRetry canceled = %v", err)
	}
}
