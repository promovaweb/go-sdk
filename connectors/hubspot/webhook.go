package hubspot

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// HubSpot webhook signature header names and defaults.
const (
	// WebhookSignatureV3Header is the HTTP header carrying HubSpot's v3
	// HMAC-SHA256 base64 signature.
	WebhookSignatureV3Header = "X-HubSpot-Signature-v3"
	// WebhookTimestampHeader is the HTTP header carrying the Unix millisecond
	// request timestamp for HubSpot v3 signatures.
	WebhookTimestampHeader = "X-HubSpot-Request-Timestamp"
	// WebhookSignatureV2Header is the HTTP header carrying HubSpot's legacy v2
	// SHA-256 hex signature (used only when explicitly requested).
	WebhookSignatureV2Header = "X-HubSpot-Signature"
	// DefaultWebhookTolerance is HubSpot's documented 5-minute replay window for
	// v3 webhook timestamps.
	DefaultWebhookTolerance = 5 * time.Minute
)

// ErrInvalidSignature is returned when a HubSpot webhook signature header is
// missing, malformed, expired, or does not match the expected digest.
var ErrInvalidSignature = errors.New("hubspot: invalid webhook signature")

// WebhookEvent represents a single event element inside the JSON array
// delivered by HubSpot webhooks.
type WebhookEvent struct {
	// EventID is the unique numeric event identifier.
	EventID int64 `json:"eventId"`
	// SubscriptionID is the webhook subscription identifier.
	SubscriptionID int64 `json:"subscriptionId"`
	// PortalID is the HubSpot account (portal) identifier.
	PortalID int64 `json:"portalId"`
	// AppID is the HubSpot app identifier, if present.
	AppID int64 `json:"appId,omitzero"`
	// OccurredAt is the Unix millisecond timestamp when the event occurred.
	OccurredAt int64 `json:"occurredAt"`
	// SubscriptionType is the event type (for example, "contact.propertyChange").
	SubscriptionType string `json:"subscriptionType"`
	// AttemptNumber is the 0-based delivery attempt counter.
	AttemptNumber int `json:"attemptNumber"`
	// ObjectID is the CRM object identifier associated with the event.
	ObjectID int64 `json:"objectId,omitzero"`
	// PropertyName is the changed property name for propertyChange events.
	PropertyName string `json:"propertyName,omitzero"`
	// PropertyValue is the new property value for propertyChange events.
	PropertyValue string `json:"propertyValue,omitzero"`
	// ChangeSource identifies the source that triggered the change.
	ChangeSource string `json:"changeSource,omitzero"`
	// ChangeFlag carries additional change metadata, if present.
	ChangeFlag string `json:"changeFlag,omitzero"`
	// SourceID identifies the specific source record or user, if present.
	SourceID string `json:"sourceId,omitzero"`
	// Extra preserves any additional fields sent by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [WebhookEvent] while preserving unknown fields in
// [WebhookEvent.Extra].
func (e *WebhookEvent) UnmarshalJSON(data []byte) error {
	type alias WebhookEvent
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON encodes a [WebhookEvent] including any unknown fields in
// [WebhookEvent.Extra].
func (e WebhookEvent) MarshalJSON() ([]byte, error) {
	type alias WebhookEvent
	return marshalWithExtra(alias(e), e.Extra)
}

// webhookConfig holds optional settings for HubSpot webhook verification.
type webhookConfig struct {
	// tolerance is the maximum allowed clock skew or replay window.
	tolerance time.Duration
	// now supplies the current time for timestamp validation.
	now func() time.Time
	// requestURL overrides the public URL when the server sits behind a proxy.
	requestURL string
}

// WebhookOption configures [VerifyWebhookSignatureV3],
// [VerifyWebhookSignatureV2], and [ParseWebhookEvents].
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

// WithWebhookRequestURL overrides the full public request URI used in
// signature verification. Use this when your application runs behind a reverse
// proxy or load balancer where the incoming [*http.Request] URL differs from
// the public HTTPS URL configured in HubSpot.
func WithWebhookRequestURL(rawURL string) WebhookOption {
	return func(c *webhookConfig) {
		if strings.TrimSpace(rawURL) != "" {
			c.requestURL = strings.TrimSpace(rawURL)
		}
	}
}

// VerifyWebhookSignatureV3 validates HubSpot's X-HubSpot-Signature-v3 header
// in constant time using HMAC-SHA256 over
// method + normalizedURI + rawBody + timestamp, and rejects timestamps older
// than the replay tolerance (5 minutes by default).
//
// Pass [WithWebhookRequestURL] if requestURI differs from the public URL
// configured in HubSpot (for example, behind a reverse proxy).
func VerifyWebhookSignatureV3(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) error {
	if clientSecret.IsZero() {
		return fmt.Errorf("%w: empty client secret", ErrInvalidSignature)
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

	effectiveURI := strings.TrimSpace(requestURI)
	if cfg.requestURL != "" {
		effectiveURI = cfg.requestURL
	}
	if strings.TrimSpace(method) == "" || effectiveURI == "" {
		return fmt.Errorf("%w: method and request URI are required", ErrInvalidSignature)
	}

	rawSig := strings.TrimSpace(header.Get(WebhookSignatureV3Header))
	if rawSig == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookSignatureV3Header)
	}
	rawTS := strings.TrimSpace(header.Get(WebhookTimestampHeader))
	if rawTS == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookTimestampHeader)
	}

	tsMillis, err := strconv.ParseInt(rawTS, 10, 64)
	if err != nil || tsMillis < 0 {
		return fmt.Errorf("%w: invalid timestamp", ErrInvalidSignature)
	}
	ts := time.UnixMilli(tsMillis)
	if cfg.now().Sub(ts).Abs() > cfg.tolerance {
		return fmt.Errorf("%w: timestamp outside tolerance", ErrInvalidSignature)
	}

	decodedSig, err := base64.StdEncoding.DecodeString(rawSig)
	if err != nil || len(decodedSig) != sha256.Size {
		return fmt.Errorf("%w: malformed v3 signature", ErrInvalidSignature)
	}

	expected := computeHubSpotV3MAC(strings.ToUpper(strings.TrimSpace(method)), normalizeHubSpotWebhookURI(effectiveURI), payload, rawTS, clientSecret)
	if !hmac.Equal(decodedSig, expected) {
		return ErrInvalidSignature
	}
	return nil
}

// VerifyWebhookSignatureV2 validates HubSpot's legacy X-HubSpot-Signature (v2)
// header in constant time using SHA-256 hex over
// clientSecret + method + requestURI + rawBody. Prefer
// [VerifyWebhookSignatureV3] for replay protection; use v2 only when an
// endpoint explicitly sends v2 signatures.
func VerifyWebhookSignatureV2(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) error {
	if clientSecret.IsZero() {
		return fmt.Errorf("%w: empty client secret", ErrInvalidSignature)
	}
	if header == nil {
		return fmt.Errorf("%w: missing header", ErrInvalidSignature)
	}

	cfg := webhookConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	effectiveURI := strings.TrimSpace(requestURI)
	if cfg.requestURL != "" {
		effectiveURI = cfg.requestURL
	}
	if strings.TrimSpace(method) == "" || effectiveURI == "" {
		return fmt.Errorf("%w: method and request URI are required", ErrInvalidSignature)
	}

	rawSig := strings.TrimSpace(header.Get(WebhookSignatureV2Header))
	if rawSig == "" {
		return fmt.Errorf("%w: missing %s header", ErrInvalidSignature, WebhookSignatureV2Header)
	}
	decodedSig, err := hex.DecodeString(rawSig)
	if err != nil || len(decodedSig) != sha256.Size {
		return fmt.Errorf("%w: malformed v2 signature", ErrInvalidSignature)
	}

	sum := sha256.New()
	_, _ = sum.Write([]byte(clientSecret.Reveal()))
	_, _ = sum.Write([]byte(strings.ToUpper(strings.TrimSpace(method))))
	_, _ = sum.Write([]byte(effectiveURI))
	_, _ = sum.Write(payload)
	expected := sum.Sum(nil)

	if !hmac.Equal(decodedSig, expected) {
		return ErrInvalidSignature
	}
	return nil
}

// ParseWebhookEvents verifies the HubSpot v3 webhook signature with
// [VerifyWebhookSignatureV3] and decodes the JSON array of [WebhookEvent]
// items delivered in payload.
func ParseWebhookEvents(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) ([]WebhookEvent, error) {
	if err := VerifyWebhookSignatureV3(method, requestURI, payload, header, clientSecret, opts...); err != nil {
		return nil, err
	}
	var events []WebhookEvent
	if err := decodeJSON(bytes.NewReader(payload), &events); err != nil {
		return nil, fmt.Errorf("hubspot: decode webhook events: %w", err)
	}
	return events, nil
}

// computeHubSpotV3MAC computes HMAC-SHA256(clientSecret, method + uri + body + timestamp).
func computeHubSpotV3MAC(method, uri string, payload []byte, timestamp string, secret Secret) []byte {
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write([]byte(method))
	_, _ = mac.Write([]byte(uri))
	_, _ = mac.Write(payload)
	_, _ = mac.Write([]byte(timestamp))
	return mac.Sum(nil)
}

// normalizeHubSpotWebhookURI applies HubSpot's documented v3 URI decoding
// table for percent-encoded delimiters before computing the HMAC digest.
func normalizeHubSpotWebhookURI(rawURI string) string {
	replacer := strings.NewReplacer(
		"%3A", ":", "%3a", ":",
		"%2F", "/", "%2f", "/",
		"%3F", "?", "%3f", "?",
		"%40", "@",
		"%21", "!",
		"%24", "$",
		"%27", "'",
		"%28", "(",
		"%29", ")",
		"%2A", "*", "%2a", "*",
		"%2C", ",", "%2c", ",",
		"%3B", ";", "%3b", ";",
	)
	return replacer.Replace(rawURI)
}
