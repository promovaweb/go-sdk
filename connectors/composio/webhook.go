package composio

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Standard Webhooks header names used by Composio webhook deliveries.
const (
	// WebhookHeaderID is the Standard Webhooks header carrying the unique message ID.
	WebhookHeaderID = "webhook-id"
	// WebhookHeaderTimestamp is the Standard Webhooks header carrying the Unix
	// timestamp in seconds.
	WebhookHeaderTimestamp = "webhook-timestamp"
	// WebhookHeaderSignature is the Standard Webhooks header carrying one or more
	// space-separated versioned HMAC-SHA256 signatures (for example "v1,<base64>").
	WebhookHeaderSignature = "webhook-signature"
)

// DefaultWebhookTolerance is the default maximum age or future skew allowed for
// webhook timestamps.
const DefaultWebhookTolerance = 5 * time.Minute

// ErrInvalidSignature is returned by [VerifyWebhook] and [ParseWebhook] when
// any Standard Webhooks header is missing, malformed, expired, or does not
// match the computed HMAC-SHA256 signature.
var ErrInvalidSignature = errors.New("composio: invalid webhook signature")

// WebhookEvent represents a verified Composio webhook payload delivered using
// the Standard Webhooks specification.
type WebhookEvent struct {
	// ID is the unique event or message identifier.
	ID string `json:"id,omitzero"`
	// Type is the event type name (for example, "composio.trigger.message").
	Type string `json:"type,omitzero"`
	// Timestamp is the event creation timestamp, when included in the payload.
	Timestamp time.Time `json:"timestamp,omitzero"`
	// Data holds the raw JSON payload associated with the event.
	Data json.RawMessage `json:"data,omitzero"`
	// Extra preserves any additional top-level fields delivered by Composio.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [WebhookEvent], preserving unknown fields in Extra
// and treating JSON null as a no-op.
func (e *WebhookEvent) UnmarshalJSON(data []byte) error {
	type alias WebhookEvent
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON encodes a [WebhookEvent], merging preserved Extra fields.
func (e WebhookEvent) MarshalJSON() ([]byte, error) {
	type alias WebhookEvent
	return marshalWithExtra(alias(e), e.Extra)
}

// webhookConfig holds optional settings for [VerifyWebhook] and [ParseWebhook].
type webhookConfig struct {
	// tolerance is the maximum allowed clock skew or replay window.
	tolerance time.Duration
	// now supplies the current time for timestamp validation.
	now func() time.Time
}

// WebhookOption configures [VerifyWebhook] and [ParseWebhook].
type WebhookOption func(*webhookConfig)

// WithWebhookTolerance overrides the default 5-minute replay tolerance. A
// non-positive duration keeps [DefaultWebhookTolerance], so an unset
// configuration value never disables replay protection.
func WithWebhookTolerance(d time.Duration) WebhookOption {
	return func(c *webhookConfig) {
		if d > 0 {
			c.tolerance = d
		}
	}
}

// WithWebhookClock injects a clock function used to validate webhook
// timestamps.
func WithWebhookClock(now func() time.Time) WebhookOption {
	return func(c *webhookConfig) {
		if now != nil {
			c.now = now
		}
	}
}

// VerifyWebhook validates a Composio webhook delivery according to the Standard
// Webhooks specification (HMAC-SHA256 over "<webhook-id>.<webhook-timestamp>.<payload>").
//
// The signing secret may carry the Standard Webhooks "whsec_" prefix (whose
// suffix is standard base64-encoded key material) or be raw secret bytes.
// Multiple space-separated "v1,<base64>" signatures in webhook-signature are
// supported for seamless key rotation. Comparison is performed in constant
// time and timestamp replay tolerance is enforced.
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error {
	if secret.IsZero() {
		return fmt.Errorf("%w: empty secret", ErrInvalidSignature)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidSignature)
	}

	cfg := webhookConfig{
		tolerance: DefaultWebhookTolerance,
		now:       time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	msgID := strings.TrimSpace(header.Get(WebhookHeaderID))
	if msgID == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookHeaderID)
	}
	tsRaw := strings.TrimSpace(header.Get(WebhookHeaderTimestamp))
	if tsRaw == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookHeaderTimestamp)
	}
	sec, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil || sec < 0 {
		return fmt.Errorf("%w: invalid %s header", ErrInvalidSignature, WebhookHeaderTimestamp)
	}
	ts := time.Unix(sec, 0)
	if cfg.now().Sub(ts).Abs() > cfg.tolerance {
		return fmt.Errorf("%w: timestamp outside tolerance", ErrInvalidSignature)
	}

	sigHeader := strings.TrimSpace(header.Get(WebhookHeaderSignature))
	if sigHeader == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookHeaderSignature)
	}

	keyBytes, err := decodeWebhookSecret(secret)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSignature, err)
	}

	sigs, err := parseStandardWebhookSignatures(sigHeader)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSignature, err)
	}

	expected := computeStandardWebhookMAC(msgID, tsRaw, payload, keyBytes)
	for _, candidate := range sigs {
		if hmac.Equal(candidate, expected) {
			return nil
		}
	}
	return ErrInvalidSignature
}

// ParseWebhook verifies the Standard Webhooks signature using [VerifyWebhook]
// and decodes payload into a [WebhookEvent]. If the JSON payload omits id,
// WebhookEvent.ID is populated from the webhook-id header.
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error) {
	if err := VerifyWebhook(payload, header, secret, opts...); err != nil {
		return WebhookEvent{}, err
	}
	var ev WebhookEvent
	if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("composio: decode webhook event: %w", err)
	}
	if ev.ID == "" {
		ev.ID = strings.TrimSpace(header.Get(WebhookHeaderID))
	}
	return ev, nil
}

// decodeWebhookSecret extracts the raw HMAC key bytes from secret. When secret
// starts with "whsec_", the remainder is base64-decoded per Standard Webhooks.
func decodeWebhookSecret(secret Secret) ([]byte, error) {
	raw := secret.Reveal()
	if b64, ok := strings.CutPrefix(raw, "whsec_"); ok {
		key, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(key) == 0 {
			return nil, errors.New("invalid whsec_ base64 secret")
		}
		return key, nil
	}
	return []byte(raw), nil
}

// computeStandardWebhookMAC computes the raw HMAC-SHA256 digest of
// "<msgID>.<timestamp>.<payload>".
func computeStandardWebhookMAC(msgID, timestamp string, payload, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(msgID))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}

// parseStandardWebhookSignatures parses a Standard Webhooks signature header
// containing one or more space-separated "<version>,<base64>" entries and
// returns all decoded v1 signatures.
func parseStandardWebhookSignatures(raw string) ([][]byte, error) {
	var sigs [][]byte
	for token := range strings.FieldsSeq(raw) {
		ver, b64, ok := strings.Cut(token, ",")
		if !ok || ver == "" || b64 == "" {
			return nil, errors.New("malformed signature entry")
		}
		if ver != "v1" {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(decoded) != sha256.Size {
			return nil, errors.New("invalid v1 signature")
		}
		sigs = append(sigs, decoded)
	}
	if len(sigs) == 0 {
		return nil, errors.New("missing v1 signature")
	}
	return sigs, nil
}
