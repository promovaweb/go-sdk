package webhooks

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	defaultMaxAttempts    = 3
	defaultInitialBackoff = 200 * time.Millisecond
	defaultMaxBackoff     = 5 * time.Second
	defaultHTTPTimeout    = 10 * time.Second
	defaultUserAgent      = "go-sdk-webhooks/1.0"
	maxResponseReadBytes  = 64 << 10 // 64 KiB
)

// Target describes the destination endpoint and signing secret for outbound
// webhook delivery.
type Target struct {
	// URL is the destination HTTP(S) endpoint.
	URL string

	// Secret is the HMAC-SHA256 signing secret shared with the receiver.
	Secret string

	// Headers contains optional extra HTTP headers to include in each request.
	Headers http.Header
}

// DeliveryResult summarizes the outcome of an outbound webhook delivery.
type DeliveryResult struct {
	// StatusCode is the last HTTP status code received (0 if a transport error occurred).
	StatusCode int

	// Attempts is the total number of delivery attempts made.
	Attempts int

	// Duration is the total elapsed time across all attempts and backoffs.
	Duration time.Duration

	// ResponseBody contains up to 64 KiB of the last HTTP response body.
	ResponseBody []byte
}

// DispatcherOption configures a Dispatcher.
type DispatcherOption func(*Dispatcher)

// WithHTTPClient sets a custom *http.Client for outbound requests.
func WithHTTPClient(client *http.Client) DispatcherOption {
	return func(d *Dispatcher) {
		if client != nil {
			d.client = client
		}
	}
}

// WithMaxAttempts sets the maximum number of delivery attempts (minimum 1).
func WithMaxAttempts(n int) DispatcherOption {
	return func(d *Dispatcher) {
		if n >= 1 {
			d.maxAttempts = n
		}
	}
}

// WithInitialBackoff sets the initial delay before the first retry.
func WithInitialBackoff(delay time.Duration) DispatcherOption {
	return func(d *Dispatcher) {
		if delay >= 0 {
			d.initialBackoff = delay
		}
	}
}

// WithMaxBackoff sets the upper bound for exponential backoff delays.
func WithMaxBackoff(delay time.Duration) DispatcherOption {
	return func(d *Dispatcher) {
		if delay >= 0 {
			d.maxBackoff = delay
		}
	}
}

// WithTimeout sets the timeout on the default HTTP client.
func WithTimeout(timeout time.Duration) DispatcherOption {
	return func(d *Dispatcher) {
		if timeout > 0 {
			d.timeout = timeout
		}
	}
}

// WithUserAgent sets the User-Agent header sent on outbound webhook requests.
func WithUserAgent(ua string) DispatcherOption {
	return func(d *Dispatcher) {
		if ua != "" {
			d.userAgent = ua
		}
	}
}

// Dispatcher sends signed outbound webhooks with exponential backoff retries.
type Dispatcher struct {
	client         *http.Client
	maxAttempts    int
	initialBackoff time.Duration
	maxBackoff     time.Duration
	timeout        time.Duration
	userAgent      string
}

// NewDispatcher creates a new Dispatcher configured with opts.
func NewDispatcher(opts ...DispatcherOption) *Dispatcher {
	d := &Dispatcher{
		maxAttempts:    defaultMaxAttempts,
		initialBackoff: defaultInitialBackoff,
		maxBackoff:     defaultMaxBackoff,
		timeout:        defaultHTTPTimeout,
		userAgent:      defaultUserAgent,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(d)
		}
	}
	if d.client == nil {
		d.client = &http.Client{Timeout: d.timeout}
	}
	return d
}

// Send signs and delivers event to target. It retries on network errors,
// HTTP 429, and HTTP 5xx responses using exponential backoff, and stops
// immediately on 2xx success or non-retryable 4xx errors.
func (d *Dispatcher) Send(ctx context.Context, target Target, event Event) (DeliveryResult, error) {
	if target.URL == "" {
		return DeliveryResult{}, ErrInvalidTarget
	}
	if target.Secret == "" {
		return DeliveryResult{}, ErrEmptySecret
	}
	if ctx == nil {
		ctx = context.Background()
	}

	ts := event.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	sig := Sign(target.Secret, event.ID, ts, event.Payload)
	tsStr := strconv.FormatInt(ts.Unix(), 10)

	start := time.Now()
	var result DeliveryResult
	var lastErr error

	for attempt := 1; attempt <= d.maxAttempts; attempt++ {
		result.Attempts = attempt

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.URL, bytes.NewReader(event.Payload))
		if err != nil {
			result.Duration = time.Since(start)
			return result, fmt.Errorf("%w: %w", ErrInvalidTarget, err)
		}

		for k, vals := range target.Headers {
			for _, v := range vals {
				req.Header.Add(k, v)
			}
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", d.userAgent)
		req.Header.Set(HeaderID, event.ID)
		req.Header.Set(HeaderTimestamp, tsStr)
		req.Header.Set(HeaderSignature, sig)
		if event.Type != "" {
			req.Header.Set(HeaderEventType, event.Type)
		}

		resp, err := d.client.Do(req)
		if err != nil {
			result.StatusCode = 0
			result.ResponseBody = nil
			lastErr = err
		} else {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseReadBytes))
			_ = resp.Body.Close()

			result.StatusCode = resp.StatusCode
			result.ResponseBody = body

			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				result.Duration = time.Since(start)
				return result, nil
			}

			lastErr = fmt.Errorf("unexpected status %d", resp.StatusCode)
			if !isRetryableStatus(resp.StatusCode) {
				result.Duration = time.Since(start)
				return result, fmt.Errorf("%w: %w", ErrDeliveryFailed, lastErr)
			}
		}

		if attempt < d.maxAttempts {
			delay := d.backoffForAttempt(attempt)
			if err := sleepContext(ctx, delay); err != nil {
				result.Duration = time.Since(start)
				return result, fmt.Errorf("%w: %w", ErrDeliveryFailed, err)
			}
		}
	}

	result.Duration = time.Since(start)
	return result, fmt.Errorf("%w: %w", ErrDeliveryFailed, lastErr)
}

func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests || code >= 500
}

func (d *Dispatcher) backoffForAttempt(attempt int) time.Duration {
	delay := d.initialBackoff << (attempt - 1)
	if d.maxBackoff > 0 && delay > d.maxBackoff {
		return d.maxBackoff
	}
	return delay
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
