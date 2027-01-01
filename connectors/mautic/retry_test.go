package mautic

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

// tempNetErr is a temporary timeout net.Error for retry tests.
type tempNetErr struct{}

// Error returns the error text.
func (tempNetErr) Error() string { return "net err" }

// Timeout reports true.
func (tempNetErr) Timeout() bool { return true }

// Temporary reports true.
func (tempNetErr) Temporary() bool { return true }

// TestRetryPolicyAndSafety verifies retry rules, backoff, Retry-After, and waitRetry.
func TestRetryPolicyAndSafety(t *testing.T) {
	if err := (RetryPolicy{MaxAttempts: 0}).validate(); err == nil {
		t.Fatal("expected error for MaxAttempts=0")
	}
	if err := NoRetry().validate(); err != nil {
		t.Fatalf("NoRetry validate: %v", err)
	}
	if err := (RetryPolicy{MaxAttempts: 2, MinDelay: -1}).validate(); err == nil {
		t.Fatal("expected error for negative MinDelay")
	}
	if err := (RetryPolicy{MaxAttempts: 2, MaxDelay: -1}).validate(); err == nil {
		t.Fatal("expected error for negative MaxDelay")
	}
	if err := (RetryPolicy{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second}).validate(); err == nil {
		t.Fatal("expected error when MinDelay > MaxDelay")
	}

	// Only safe GET/HEAD/OPTIONS without sideEffect are safe to retry.
	if !isSafeToRetry(http.MethodGet, false) || !isSafeToRetry(http.MethodHead, false) || !isSafeToRetry(http.MethodOptions, false) {
		t.Fatal("expected GET/HEAD/OPTIONS without sideEffect to be safe to retry")
	}
	if isSafeToRetry(http.MethodGet, true) {
		t.Fatal("side-effect GET must never retry")
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if isSafeToRetry(m, false) {
			t.Errorf("%s must never retry automatically", m)
		}
		if !isWriteOrSideEffect(m, false) {
			t.Errorf("%s must be treated as write/side-effect", m)
		}
	}
	if !isWriteOrSideEffect(http.MethodGet, true) || isWriteOrSideEffect(http.MethodGet, false) {
		t.Fatal("unexpected isWriteOrSideEffect for GET")
	}

	// Retryable statuses.
	for _, sc := range []int{408, 429, 502, 503, 504} {
		if !isRetryableStatus(sc) {
			t.Errorf("expected %d to be retryable", sc)
		}
	}
	if isRetryableStatus(400) || isRetryableStatus(404) {
		t.Fatal("400/404 must not be retryable")
	}

	// Retryable errors.
	ctx := context.Background()
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if isRetryableError(ctx, nil) || isRetryableError(canceled, tempNetErr{}) {
		t.Fatal("nil err or canceled ctx must not retry")
	}
	for _, nonRetry := range []error{
		context.Canceled,
		errRedirectBlocked,
		&authError{err: errors.New("bad auth")},
		x509.UnknownAuthorityError{},
		x509.HostnameError{},
		x509.CertificateInvalidError{},
		x509.SystemRootsError{},
		tls.RecordHeaderError{},
		tls.AlertError(0),
		errors.New("plain error"),
	} {
		if isRetryableError(ctx, nonRetry) {
			t.Errorf("%T must not be retryable", nonRetry)
		}
	}
	for _, retryErr := range []error{io.ErrUnexpectedEOF, context.DeadlineExceeded, tempNetErr{}} {
		if !isRetryableError(ctx, retryErr) {
			t.Errorf("%T must be retryable", retryErr)
		}
	}

	// Backoff bounds.
	if d := (RetryPolicy{MaxAttempts: 3, MinDelay: 0}).backoffDelay(1); d != 0 {
		t.Fatalf("zero MinDelay backoff = %v, want 0", d)
	}
	p := RetryPolicy{MaxAttempts: 5, MinDelay: 100 * time.Millisecond, MaxDelay: 250 * time.Millisecond}
	for attempt := 1; attempt <= 5; attempt++ {
		if d := p.backoffDelay(attempt); d < 0 || d > p.MaxDelay {
			t.Fatalf("backoff(%d) = %v out of [0, %v]", attempt, d, p.MaxDelay)
		}
	}
	if d := (RetryPolicy{MaxAttempts: 4, MinDelay: (1 << 62), MaxDelay: 0}).backoffDelay(3); d != 0 {
		t.Fatalf("overflow backoff with MaxDelay=0 = %v, want 0", d)
	}
	if d := (RetryPolicy{MaxAttempts: 2, MinDelay: 200 * time.Millisecond, MaxDelay: 100 * time.Millisecond}).backoffDelay(1); d > 100*time.Millisecond {
		t.Fatalf("capped backoff = %v", d)
	}

	// parseRetryAfter.
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	if _, ok := parseRetryAfter("", now); ok {
		t.Fatal("empty should not parse")
	}
	if _, ok := parseRetryAfter("-5", now); ok {
		t.Fatal("negative should not parse")
	}
	if d, ok := parseRetryAfter("12", now); !ok || d != 12*time.Second {
		t.Fatalf("delta seconds = (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter("999999999999999", now); !ok || d != time.Duration(1<<63-1) {
		t.Fatalf("huge delta seconds = (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(30*time.Second).Format(http.TimeFormat), now); !ok || d != 30*time.Second {
		t.Fatalf("future http-date = (%v, %v)", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(-30*time.Second).Format(http.TimeFormat), now); !ok || d != 0 {
		t.Fatalf("past http-date = (%v, %v)", d, ok)
	}
	if _, ok := parseRetryAfter("not-a-date", now); ok {
		t.Fatal("invalid date should not parse")
	}

	// waitRetry with synctest (deterministic, zero real wait).
	synctest.Test(t, func(t *testing.T) {
		if err := waitRetry(context.Background(), 0); err != nil {
			t.Fatalf("waitRetry(0): %v", err)
		}
		if err := waitRetry(context.Background(), 5*time.Second); err != nil {
			t.Fatalf("waitRetry(5s): %v", err)
		}
		wctx, wcancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(time.Second)
			wcancel()
		}()
		if err := waitRetry(wctx, 10*time.Second); !errors.Is(err, context.Canceled) {
			t.Fatalf("waitRetry canceled = %v, want context.Canceled", err)
		}
	})
}
