package todoist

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

// TestRetryPolicyAndHelpers verifies retry validation, write non-retryability,
// error classification, backoff, Retry-After parsing, and waitRetry.
func TestRetryPolicyAndHelpers(t *testing.T) {
	t.Parallel()

	if err := DefaultRetryPolicy().validate(); err != nil {
		t.Fatal(err)
	}
	if err := NoRetry().validate(); err != nil {
		t.Fatal(err)
	}
	badPolicies := []RetryPolicy{
		{MaxAttempts: 0},
		{MaxAttempts: 2, MinDelay: -1},
		{MaxAttempts: 2, MaxDelay: -1},
		{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second},
	}
	for i, p := range badPolicies {
		if err := p.validate(); err == nil {
			t.Errorf("policy %d: expected validation error", i)
		}
	}

	// Only GET/HEAD/OPTIONS or explicitly retryable Sync retry; writes NEVER retry.
	if !isRetryableRequest(requestOptions{method: http.MethodGet}) {
		t.Fatal("GET should be retryable")
	}
	if !isRetryableRequest(requestOptions{method: http.MethodPost, retryable: true}) {
		t.Fatal("Sync batch with retryable=true should be retryable")
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if isRetryableRequest(requestOptions{method: m}) {
			t.Fatalf("%s must not be retryable", m)
		}
	}
	if isRetryableRequest(requestOptions{method: http.MethodGet, sideEffecting: true}) {
		t.Fatal("sideEffecting GET must not be retryable")
	}

	// Retryable statuses.
	if !isRetryableStatus(http.StatusTooManyRequests) || isRetryableStatus(http.StatusBadRequest) {
		t.Fatal("unexpected isRetryableStatus behavior")
	}

	// isRetryableError classification.
	ctx := context.Background()
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if isRetryableError(ctx, nil) || isRetryableError(canceledCtx, io.ErrUnexpectedEOF) {
		t.Fatal("nil err or canceled ctx must not retry")
	}
	for _, nonRetry := range []error{
		context.Canceled,
		errRedirectBlocked,
		ErrWriteResponseUnreadable,
		&authError{err: errors.New("bad")},
		x509.UnknownAuthorityError{},
		x509.HostnameError{},
		x509.CertificateInvalidError{},
		x509.SystemRootsError{},
		tls.RecordHeaderError{},
		tls.AlertError(0),
		errors.New("plain"),
	} {
		if isRetryableError(ctx, nonRetry) {
			t.Errorf("expected %T not retryable", nonRetry)
		}
	}
	if !isRetryableError(ctx, io.ErrUnexpectedEOF) || !isRetryableError(ctx, context.DeadlineExceeded) || !isRetryableError(ctx, &net.DNSError{IsTimeout: true}) {
		t.Fatal("expected transient network/EOF/deadline errors to be retryable")
	}

	// backoffDelay edge cases.
	if (RetryPolicy{MinDelay: 0}).backoffDelay(1) != 0 {
		t.Fatal("expected 0 delay")
	}
	p := RetryPolicy{MaxAttempts: 5, MinDelay: 10 * time.Millisecond, MaxDelay: 25 * time.Millisecond}
	for att := 1; att <= 4; att++ {
		if d := p.backoffDelay(att); d < 0 || d > 25*time.Millisecond {
			t.Fatalf("attempt %d delay = %v", att, d)
		}
	}
	pHuge := RetryPolicy{MaxAttempts: 5, MinDelay: time.Duration(1 << 60), MaxDelay: 0}
	_ = pHuge.backoffDelay(3)

	// parseRetryAfter.
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	if _, ok := parseRetryAfter("", now); ok {
		t.Fatal("empty Retry-After")
	}
	if _, ok := parseRetryAfter("-5", now); ok {
		t.Fatal("negative Retry-After")
	}
	if d, ok := parseRetryAfter("3", now); !ok || d != 3*time.Second {
		t.Fatalf("Retry-After 3 = (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter("999999999999999", now); !ok || d != time.Duration(1<<63-1) {
		t.Fatalf("overflow Retry-After = (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(5*time.Second).Format(http.TimeFormat), now); !ok || d != 5*time.Second {
		t.Fatalf("HTTP-date Retry-After = (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(-5*time.Second).Format(http.TimeFormat), now); !ok || d != 0 {
		t.Fatalf("past HTTP-date Retry-After = (%v, %v)", d, ok)
	}
	if _, ok := parseRetryAfter("not-a-date", now); ok {
		t.Fatal("invalid Retry-After")
	}

	// waitRetry.
	if err := waitRetry(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if err := waitRetry(ctx, time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	if err := waitRetry(canceledCtx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled waitRetry = %v", err)
	}
}
