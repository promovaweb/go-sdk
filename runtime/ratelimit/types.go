package ratelimit

import (
	"errors"
	"fmt"
	"time"
)

// Algorithm identifies the rate limiting evaluation strategy.
type Algorithm string

const (
	// AlgorithmTokenBucket refills capacity continuously up to Burst (or Limit)
	// at a rate of Limit tokens per Window.
	AlgorithmTokenBucket Algorithm = "token_bucket"

	// AlgorithmSlidingWindow counts exact request timestamps within the trailing
	// Window duration, preventing boundary bursts.
	AlgorithmSlidingWindow Algorithm = "sliding_window"
)

var (
	// ErrInvalidKey indicates that a rate limit or idempotency key is empty.
	ErrInvalidKey = errors.New("ratelimit: empty key")

	// ErrInvalidPolicy indicates that a Policy has invalid Limit, Window, Burst, or Algorithm.
	ErrInvalidPolicy = errors.New("ratelimit: invalid policy")

	// ErrNilStore indicates that a required Store or IdempotencyStore is nil.
	ErrNilStore = errors.New("ratelimit: nil store")

	// ErrNilLimiter indicates that a required Limiter is nil.
	ErrNilLimiter = errors.New("ratelimit: nil limiter")

	// ErrMissingAPIKey indicates that the configured API key header is missing or blank.
	ErrMissingAPIKey = errors.New("ratelimit: missing api key")

	// ErrMissingActor indicates that no authenticated actor is present in the request context.
	ErrMissingActor = errors.New("ratelimit: missing authenticated actor")

	// ErrMissingIP indicates that no client IP address could be extracted from the request.
	ErrMissingIP = errors.New("ratelimit: missing client ip")
)

// Policy configures the quota and algorithm enforced for a subject key.
type Policy struct {
	// Limit is the maximum number of requests allowed per Window. Must be > 0.
	Limit int64 `json:"limit"`

	// Window is the evaluation time window (e.g. time.Minute). Must be > 0.
	Window time.Duration `json:"window"`

	// Burst is the maximum bucket capacity for AlgorithmTokenBucket.
	// When Burst <= 0, Limit is used as the bucket capacity.
	Burst int64 `json:"burst,omitempty"`

	// Algorithm selects Token Bucket (default when empty) or Sliding Window.
	Algorithm Algorithm `json:"algorithm,omitempty"`
}

// EffectiveAlgorithm returns the policy's algorithm, defaulting to AlgorithmTokenBucket.
func (p Policy) EffectiveAlgorithm() Algorithm {
	if p.Algorithm == "" {
		return AlgorithmTokenBucket
	}
	return p.Algorithm
}

// EffectiveBurst returns the maximum token capacity for Token Bucket evaluation.
func (p Policy) EffectiveBurst() int64 {
	if p.Burst > 0 {
		return p.Burst
	}
	return p.Limit
}

// Validate checks that Policy parameters are positive and use a known Algorithm.
func (p Policy) Validate() error {
	if p.Limit <= 0 {
		return fmt.Errorf("%w: limit must be > 0", ErrInvalidPolicy)
	}
	if p.Window <= 0 {
		return fmt.Errorf("%w: window must be > 0", ErrInvalidPolicy)
	}
	if p.Burst < 0 {
		return fmt.Errorf("%w: burst must be >= 0", ErrInvalidPolicy)
	}
	switch p.EffectiveAlgorithm() {
	case AlgorithmTokenBucket, AlgorithmSlidingWindow:
		return nil
	default:
		return fmt.Errorf("%w: unsupported algorithm %q", ErrInvalidPolicy, p.Algorithm)
	}
}

// Decision represents the outcome of evaluating a request against a Policy.
type Decision struct {
	// Allowed reports whether the request is permitted to proceed.
	Allowed bool `json:"allowed"`

	// Limit reports the quota ceiling applied to the request.
	Limit int64 `json:"limit"`

	// Remaining reports the number of requests remaining in the current window/bucket.
	Remaining int64 `json:"remaining"`

	// ResetAt is the UTC timestamp when the quota fully resets or next capacity becomes available.
	ResetAt time.Time `json:"reset_at"`

	// RetryAfter is the duration the caller should wait before retrying when Allowed is false.
	RetryAfter time.Duration `json:"retry_after"`
}
