package webhooks

import "errors"

var (
	// ErrInvalidSignature indicates that the webhook signature did not match
	// any configured secret.
	ErrInvalidSignature = errors.New("webhooks: invalid signature")

	// ErrTimestampExpired indicates that the webhook timestamp is outside the
	// allowed replay-protection tolerance window.
	ErrTimestampExpired = errors.New("webhooks: timestamp expired")

	// ErrMissingHeaders indicates that one or more required webhook headers
	// are missing or malformed.
	ErrMissingHeaders = errors.New("webhooks: missing or invalid headers")

	// ErrBodyTooLarge indicates that the incoming webhook payload exceeded
	// the configured MaxBodyBytes limit.
	ErrBodyTooLarge = errors.New("webhooks: request body too large")

	// ErrEmptySecret indicates that no non-empty signing secret was provided.
	ErrEmptySecret = errors.New("webhooks: empty signing secret")

	// ErrInvalidTarget indicates that the outbound delivery target is invalid.
	ErrInvalidTarget = errors.New("webhooks: invalid delivery target")

	// ErrDeliveryFailed indicates that outbound webhook delivery failed.
	ErrDeliveryFailed = errors.New("webhooks: delivery failed")
)
