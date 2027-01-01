package hubspot

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"math"
	"net"
	"net/http"
	"testing"
	"time"
)

// TestRetryPolicyHelpers proves that DefaultRetryPolicy, NoRetry,
// isRetryableStatus, isRetryableError, backoffDelay, and parseRetryAfter behave
// according to the retry contract.
func TestRetryPolicyHelpers(t *testing.T) {
	t.Parallel()

	if err := DefaultRetryPolicy().validate(); err != nil {
		t.Fatalf("DefaultRetryPolicy().validate() = %v", err)
	}
	if err := NoRetry().validate(); err != nil {
		t.Fatalf("NoRetry().validate() = %v", err)
	}

	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		if !isRetryableRequest(requestOptions{method: method}) {
			t.Fatalf("isRetryableRequest(%s) = false, want true", method)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if isRetryableRequest(requestOptions{method: method}) {
			t.Fatalf("isRetryableRequest(%s) = true, want false", method)
		}
	}
	if !isRetryableRequest(requestOptions{method: http.MethodPost, readOnlyPost: true}) {
		t.Fatal("isRetryableRequest(readOnlyPost POST) = false, want true")
	}
	if isRetryableRequest(requestOptions{method: http.MethodGet, sideEffecting: true}) {
		t.Fatal("isRetryableRequest(sideEffecting GET) = true, want false")
	}

	retryable := []int{408, 429, 502, 503, 504}
	for _, code := range retryable {
		if !isRetryableStatus(code) {
			t.Fatalf("isRetryableStatus(%d) = false, want true", code)
		}
	}
	nonRetryable := []int{200, 400, 401, 403, 404, 409, 500}
	for _, code := range nonRetryable {
		if isRetryableStatus(code) {
			t.Fatalf("isRetryableStatus(%d) = true, want false", code)
		}
	}

	ctx := t.Context()
	if isRetryableError(ctx, nil) {
		t.Fatal("nil error must not be retryable")
	}
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if isRetryableError(canceledCtx, context.DeadlineExceeded) {
		t.Fatal("error with canceled caller context must not be retryable")
	}
	if isRetryableError(ctx, context.Canceled) {
		t.Fatal("context.Canceled must not be retryable")
	}
	if isRetryableError(ctx, x509.UnknownAuthorityError{}) {
		t.Fatal("x509.UnknownAuthorityError must not be retryable")
	}
	if isRetryableError(ctx, tls.RecordHeaderError{Msg: "bad record"}) {
		t.Fatal("tls.RecordHeaderError must not be retryable")
	}
	if isRetryableError(ctx, errRedirectBlocked) {
		t.Fatal("errRedirectBlocked must not be retryable")
	}
	if isRetryableError(ctx, ErrWriteResponseUnreadable) {
		t.Fatal("ErrWriteResponseUnreadable must not be retryable")
	}
	if !isRetryableError(ctx, context.DeadlineExceeded) {
		t.Fatal("per-attempt DeadlineExceeded should be retryable while caller ctx is active")
	}
	if !isRetryableError(ctx, &net.OpError{Op: "dial", Err: errors.New("connection refused")}) {
		t.Fatal("net.OpError should be retryable")
	}

	p := RetryPolicy{MaxAttempts: 4, MinDelay: 100 * time.Millisecond, MaxDelay: 500 * time.Millisecond}
	for attempt := 1; attempt <= 5; attempt++ {
		d := p.backoffDelay(attempt)
		if d < 0 || d > p.MaxDelay {
			t.Fatalf("backoffDelay(%d) = %v, want in [0, %v]", attempt, d, p.MaxDelay)
		}
	}
	clamped := RetryPolicy{MinDelay: 2 * time.Second, MaxDelay: time.Second}.backoffDelay(1)
	if clamped < 0 || clamped > time.Second {
		t.Fatalf("backoffDelay(MinDelay > MaxDelay) = %v, want in [0, 1s]", clamped)
	}
	if overflow := (RetryPolicy{MinDelay: time.Duration(1 << 62)}).backoffDelay(2); overflow != 0 {
		t.Fatalf("backoffDelay(overflow with zero MaxDelay) = %v, want 0", overflow)
	}

	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	if d, ok := parseRetryAfter("3", now); !ok || d != 3*time.Second {
		t.Fatalf("parseRetryAfter(\"3\") = (%v, %v), want (3s, true)", d, ok)
	}
	if d, ok := parseRetryAfter("99999999999", now); !ok || d != time.Duration(math.MaxInt64) {
		t.Fatalf("parseRetryAfter(overflow) = (%v, %v), want (MaxInt64, true)", d, ok)
	}
	futureDate := now.Add(15 * time.Second).Format(http.TimeFormat)
	if d, ok := parseRetryAfter(futureDate, now); !ok || d != 15*time.Second {
		t.Fatalf("parseRetryAfter(futureDate) = (%v, %v), want (15s, true)", d, ok)
	}
	pastDate := now.Add(-10 * time.Second).Format(http.TimeFormat)
	if d, ok := parseRetryAfter(pastDate, now); !ok || d != 0 {
		t.Fatalf("parseRetryAfter(pastDate) = (%v, %v), want (0, true)", d, ok)
	}
	if _, ok := parseRetryAfter("-5", now); ok {
		t.Fatal("parseRetryAfter(\"-5\") unexpectedly succeeded")
	}
	if _, ok := parseRetryAfter("not-a-date", now); ok {
		t.Fatal("parseRetryAfter(\"not-a-date\") unexpectedly succeeded")
	}
}

// FuzzParseRetryAfter proves that parseRetryAfter never panics and never
// returns a negative duration.
func FuzzParseRetryAfter(f *testing.F) {
	seeds := []string{
		"",
		"0",
		"120",
		"-1",
		"9999999999999999999",
		"Wed, 21 Oct 2026 07:28:00 GMT",
		"invalid",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	f.Fuzz(func(t *testing.T, raw string) {
		d, ok := parseRetryAfter(raw, now)
		if ok && d < 0 {
			t.Fatalf("parseRetryAfter(%q) returned negative duration %v", raw, d)
		}
	})
}
