package hotmart

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RetryPolicy configures automatic retries for transient failures on read-only
// requests (GET, HEAD, OPTIONS). Write operations (POST, PUT, PATCH, DELETE)
// never retry automatically.
type RetryPolicy struct {
	// MaxAttempts is the total number of attempts, including the initial request.
	// A value of 1 disables retries.
	MaxAttempts int
	// MinDelay is the base delay used for exponential backoff.
	MinDelay time.Duration
	// MaxDelay is the upper bound for backoff and Retry-After waits.
	MaxDelay time.Duration
}

// DefaultRetryPolicy returns the default retry policy used by [NewClient]:
// up to 3 total attempts with exponential backoff from 200ms to 5s.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 3,
		MinDelay:    200 * time.Millisecond,
		MaxDelay:    5 * time.Second,
	}
}

// NoRetry returns a [RetryPolicy] that performs only a single attempt with no
// retries.
func NoRetry() RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 1,
	}
}

// validate checks that the retry policy fields are internally consistent.
func (p RetryPolicy) validate() error {
	if p.MaxAttempts < 1 {
		return errors.New("hotmart: retry max attempts must be at least 1")
	}
	if p.MaxAttempts == 1 {
		return nil
	}
	if p.MinDelay < 0 {
		return errors.New("hotmart: retry min delay must be non-negative")
	}
	if p.MaxDelay < 0 {
		return errors.New("hotmart: retry max delay must be non-negative")
	}
	if p.MaxDelay > 0 && p.MinDelay > p.MaxDelay {
		return errors.New("hotmart: retry min delay cannot exceed max delay")
	}
	return nil
}

// isIdempotentRequest reports whether method is a read-only HTTP method safe
// to retry automatically. Because Hotmart does not support idempotency keys
// and PUT/DELETE/POST/PATCH endpoints can move money, delete data, or notify
// buyers, write methods never retry automatically.
func isIdempotentRequest(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// isWriteMethod reports whether method mutates server state (POST, PUT, PATCH,
// DELETE).
func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

// isRetryableStatus reports whether an HTTP status code represents a transient
// failure eligible for retry. For GET queries that return 502 Bad Gateway due
// to Hotmart's 30-second query timeout, narrowing the date window is
// recommended; GET still follows the configured retry policy.
func isRetryableStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusRequestTimeout,
		http.StatusTooManyRequests,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

// isRetryableError reports whether an error from executing a request is
// transient and eligible for retry, given the caller context.
func isRetryableError(callerCtx context.Context, err error) bool {
	if err == nil || callerCtx.Err() != nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, errRedirectBlocked) {
		return false
	}
	// Token sources own their retries; repeating here would multiply attempts.
	var authErr *authError
	if errors.As(err, &authErr) {
		return false
	}
	// The connection dropped while the body was being read.
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	// Never retry TLS or certificate verification failures.
	var unknownAuth x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	var certInvalid x509.CertificateInvalidError
	var sysRoots x509.SystemRootsError
	var recordErr tls.RecordHeaderError
	var alertErr tls.AlertError
	if errors.As(err, &unknownAuth) ||
		errors.As(err, &hostErr) ||
		errors.As(err, &certInvalid) ||
		errors.As(err, &sysRoots) ||
		errors.As(err, &recordErr) ||
		errors.As(err, &alertErr) {
		return false
	}
	// Per-attempt deadline exceeded is transient when the caller context is still
	// active.
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr)
}

// backoffDelay computes a full-jitter exponential backoff delay for the given
// 1-based attempt number.
func (p RetryPolicy) backoffDelay(attempt int) time.Duration {
	if p.MinDelay <= 0 {
		return 0
	}
	delay := p.MinDelay
	for i := 1; i < attempt; i++ {
		if p.MaxDelay > 0 && delay >= p.MaxDelay/2 {
			delay = p.MaxDelay
			break
		}
		if delay > (1<<62)/2 {
			delay = p.MaxDelay
			break
		}
		delay *= 2
	}
	if p.MaxDelay > 0 && delay > p.MaxDelay {
		delay = p.MaxDelay
	}
	if delay <= 0 {
		return 0
	}
	// Full jitter distributes retries uniformly in [0, delay].
	return time.Duration(rand.Int64N(int64(delay) + 1)) //nolint:gosec // retry backoff jitter does not require cryptographic randomness
}

// parseRetryAfter parses an HTTP Retry-After header value, supporting both
// non-negative delta-seconds and HTTP-date formats relative to now.
func parseRetryAfter(value string, now time.Time) (time.Duration, bool) {
	v := strings.TrimSpace(value)
	if v == "" {
		return 0, false
	}
	if secs, err := strconv.ParseInt(v, 10, 64); err == nil {
		if secs < 0 {
			return 0, false
		}
		if secs > (1<<63-1)/int64(time.Second) {
			return time.Duration(1<<63 - 1), true
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		d := t.Sub(now)
		if d < 0 {
			return 0, true
		}
		return d, true
	}
	return 0, false
}

// waitRetry sleeps for delay or until ctx is canceled. It returns ctx.Err() if
// the context expires first.
func waitRetry(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
