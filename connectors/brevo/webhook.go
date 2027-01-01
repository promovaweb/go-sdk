package brevo

import (
	"bytes"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Sentinel errors returned by [VerifyWebhook] and [ParseWebhook].
var (
	// ErrWebhookNoVerifier is returned when [VerifyWebhook] or [ParseWebhook]
	// is called without configuring at least one verification mechanism
	// ([WithWebhookBearerToken], [WithWebhookBasicAuth], or
	// [WithWebhookAllowedCIDRs]). Brevo does not sign webhooks with HMAC, so
	// callers must explicitly enable authentication or IP allowlisting.
	ErrWebhookNoVerifier = errors.New("brevo: webhook verification requires at least one verifier (bearer, basic, or allowed CIDRs)")
	// ErrWebhookUnauthorized is returned when a webhook request fails Bearer
	// token, Basic authentication, or source IP CIDR verification.
	ErrWebhookUnauthorized = errors.New("brevo: unauthorized webhook request")
)

// WebhookEventType identifies a known Brevo webhook event name. Unknown event
// names are preserved as-is so new Brevo events decode without error.
type WebhookEventType string

// Common Brevo transactional, marketing, SMS, and WhatsApp webhook events.
const (
	// WebhookEventRequest is fired when a transactional email is requested.
	WebhookEventRequest WebhookEventType = "request"
	// WebhookEventDelivered is fired when a message is delivered.
	WebhookEventDelivered WebhookEventType = "delivered"
	// WebhookEventHardBounce is fired on a permanent delivery failure.
	WebhookEventHardBounce WebhookEventType = "hard_bounce"
	// WebhookEventSoftBounce is fired on a temporary delivery failure.
	WebhookEventSoftBounce WebhookEventType = "soft_bounce"
	// WebhookEventBlocked is fired when an email is blocked.
	WebhookEventBlocked WebhookEventType = "blocked"
	// WebhookEventSpam is fired when a recipient marks a message as spam.
	WebhookEventSpam WebhookEventType = "spam"
	// WebhookEventInvalidEmail is fired for an invalid recipient address.
	WebhookEventInvalidEmail WebhookEventType = "invalid_email"
	// WebhookEventDeferred is fired when delivery is temporarily deferred.
	WebhookEventDeferred WebhookEventType = "deferred"
	// WebhookEventClick is fired when a recipient clicks a tracked link.
	WebhookEventClick WebhookEventType = "click"
	// WebhookEventOpened is fired when a recipient opens an email.
	WebhookEventOpened WebhookEventType = "opened"
	// WebhookEventUniqueOpened is fired on a recipient's first open.
	WebhookEventUniqueOpened WebhookEventType = "unique_opened"
	// WebhookEventUnsubscribed is fired when a recipient unsubscribes.
	WebhookEventUnsubscribed WebhookEventType = "unsubscribed"
	// WebhookEventProxyOpen is fired on a privacy-proxy email open.
	WebhookEventProxyOpen WebhookEventType = "proxy_open"
	// WebhookEventError is fired when sending fails with an error.
	WebhookEventError WebhookEventType = "error"
	// WebhookEventListAddition is fired when a contact is added to a list.
	WebhookEventListAddition WebhookEventType = "list_addition"
	// WebhookEventContactUpdated is fired when a contact is updated.
	WebhookEventContactUpdated WebhookEventType = "contact_updated"
	// WebhookEventContactDeleted is fired when a contact is deleted.
	WebhookEventContactDeleted WebhookEventType = "contact_deleted"
)

// WebhookEvent represents a decoded Brevo webhook payload. Known fields are
// populated on the struct, unrecognized JSON keys are preserved in [Extra],
// and the original JSON payload is kept in [Raw].
type WebhookEvent struct {
	// Event is the Brevo event type (for example, "delivered" or "click").
	Event WebhookEventType `json:"event,omitzero"`
	// Email is the recipient or contact email address, when present.
	Email string `json:"email,omitzero"`
	// ID is the numeric event or contact identifier, when present.
	ID int64 `json:"id,omitzero"`
	// Date is the formatted date string sent by Brevo, when present.
	Date string `json:"date,omitzero"`
	// Timestamp is the Unix epoch timestamp (ts_event) in seconds, when present.
	Timestamp int64 `json:"ts_event,omitzero"`
	// TS is the legacy Unix timestamp (ts) in seconds, when present.
	TS int64 `json:"ts,omitzero"`
	// MessageID is the SMTP message identifier (message-id), when present.
	MessageID string `json:"message-id,omitzero"`
	// Tag is a single email tag, when present.
	Tag string `json:"tag,omitzero"`
	// Tags holds multiple email tags, when present.
	Tags []string `json:"tags,omitzero"`
	// TemplateID is the Brevo template ID, when present.
	TemplateID int64 `json:"template_id,omitzero"`
	// Subject is the email subject line, when present.
	Subject string `json:"subject,omitzero"`
	// Link is the clicked URL for click events, when present.
	Link string `json:"link,omitzero"`
	// Reason is the bounce, block, or error reason, when present.
	Reason string `json:"reason,omitzero"`
	// SendingIP is the IP address used to send the message, when present.
	SendingIP string `json:"sending_ip,omitzero"`
	// SMS is the recipient phone number for SMS events, when present.
	SMS string `json:"sms,omitzero"`
	// CampaignID is the campaign ID for marketing events, when present.
	CampaignID int64 `json:"camp_id,omitzero"`
	// CampaignName is the campaign name for marketing events, when present.
	CampaignName string `json:"campaign name,omitzero"`
	// ListID holds list identifiers associated with the event, when present.
	ListID []int64 `json:"list_id,omitzero"`
	// Extra preserves any additional top-level JSON fields not modeled above.
	Extra map[string]json.RawMessage `json:"-"`
	// Raw holds a copy of the original JSON payload received by [ParseWebhook].
	Raw json.RawMessage `json:"-"`
}

// webhookEventAlias prevents recursive calls inside [WebhookEvent.UnmarshalJSON].
type webhookEventAlias WebhookEvent

// UnmarshalJSON decodes data into e while preserving unknown fields in [Extra]
// and accepting JSON null as a no-op.
func (e *WebhookEvent) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var alias webhookEventAlias
	if err := unmarshalWithExtra(data, &alias, &e.Extra); err != nil {
		return err
	}
	extra := e.Extra
	*e = WebhookEvent(alias)
	e.Extra = extra
	e.Raw = append(json.RawMessage(nil), bytes.TrimSpace(data)...)
	return nil
}

// MarshalJSON encodes e together with any unknown fields preserved in [Extra].
func (e WebhookEvent) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(webhookEventAlias(e), e.Extra)
}

// webhookConfig holds verification settings for [VerifyWebhook] and
// [ParseWebhook].
type webhookConfig struct {
	// bearerToken is the expected Bearer token when Bearer verification is enabled.
	bearerToken Secret
	// hasBearer reports whether Bearer token verification was configured.
	hasBearer bool
	// basicUser is the expected HTTP Basic username.
	basicUser string
	// basicPass is the expected HTTP Basic password.
	basicPass Secret
	// hasBasic reports whether HTTP Basic verification was configured.
	hasBasic bool
	// allowedCIDRs lists caller-supplied IP prefixes permitted to deliver webhooks.
	allowedCIDRs []netip.Prefix
	// remoteAddr is the peer IP or host:port checked against allowedCIDRs.
	remoteAddr string
}

// WebhookOption configures [VerifyWebhook] and [ParseWebhook].
type WebhookOption func(*webhookConfig)

// WithWebhookBearerToken requires an "Authorization: Bearer <token>" header
// matching token in constant time.
func WithWebhookBearerToken(token Secret) WebhookOption {
	return func(c *webhookConfig) {
		c.hasBearer = true
		c.bearerToken = token
	}
}

// WithWebhookBasicAuth requires an "Authorization: Basic <base64>" header
// matching username and password in constant time.
func WithWebhookBasicAuth(username string, password Secret) WebhookOption {
	return func(c *webhookConfig) {
		c.hasBasic = true
		c.basicUser = username
		c.basicPass = password
	}
}

// WithWebhookAllowedCIDRs restricts accepted webhook requests to source IP
// addresses contained in at least one caller-supplied CIDR prefix. Pair with
// [WithWebhookRemoteAddr] (typically [http.Request.RemoteAddr]).
//
// Security note: behind a reverse proxy or load balancer, RemoteAddr is the
// proxy IP; only extract client IPs from X-Forwarded-For or Forwarded headers
// when your proxy overwrites or strips untrusted client-supplied headers.
func WithWebhookAllowedCIDRs(prefixes ...netip.Prefix) WebhookOption {
	return func(c *webhookConfig) {
		for _, p := range prefixes {
			if p.IsValid() {
				c.allowedCIDRs = append(c.allowedCIDRs, p)
			}
		}
	}
}

// WithWebhookRemoteAddr supplies the peer IP address (or "host:port" string
// such as [http.Request.RemoteAddr]) checked against [WithWebhookAllowedCIDRs].
func WithWebhookRemoteAddr(addr string) WebhookOption {
	return func(c *webhookConfig) {
		c.remoteAddr = strings.TrimSpace(addr)
	}
}

// VerifyWebhook authenticates an incoming Brevo webhook request using every
// verifier configured in opts. Because Brevo does not sign webhooks with HMAC,
// at least one verifier ([WithWebhookBearerToken], [WithWebhookBasicAuth], or
// [WithWebhookAllowedCIDRs]) must be configured; otherwise [ErrWebhookNoVerifier]
// is returned. When multiple verifiers are configured, all of them must pass.
func VerifyWebhook(header http.Header, opts ...WebhookOption) error {
	var cfg webhookConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if !cfg.hasBearer && !cfg.hasBasic && len(cfg.allowedCIDRs) == 0 {
		return ErrWebhookNoVerifier
	}

	if cfg.hasBearer {
		if err := verifyWebhookBearer(header, cfg.bearerToken); err != nil {
			return err
		}
	}

	if cfg.hasBasic {
		if err := verifyWebhookBasic(header, cfg.basicUser, cfg.basicPass); err != nil {
			return err
		}
	}

	if len(cfg.allowedCIDRs) > 0 {
		if err := verifyWebhookCIDR(cfg.remoteAddr, cfg.allowedCIDRs); err != nil {
			return err
		}
	}

	return nil
}

// ParseWebhook verifies an incoming Brevo webhook request using [VerifyWebhook]
// and decodes payload into a typed [WebhookEvent]. Unknown event types and
// fields are preserved in [WebhookEvent.Extra] and [WebhookEvent.Raw].
func ParseWebhook(payload []byte, header http.Header, opts ...WebhookOption) (WebhookEvent, error) {
	if err := VerifyWebhook(header, opts...); err != nil {
		return WebhookEvent{}, err
	}
	var ev WebhookEvent
	if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
		return WebhookEvent{}, fmt.Errorf("brevo: decode webhook event: %w", err)
	}
	return ev, nil
}

// verifyWebhookBearer checks the Authorization Bearer token in constant time.
func verifyWebhookBearer(header http.Header, expected Secret) error {
	if expected.IsZero() {
		return fmt.Errorf("%w: empty bearer token", ErrWebhookUnauthorized)
	}
	if header == nil {
		return fmt.Errorf("%w: missing authorization header", ErrWebhookUnauthorized)
	}
	auth := strings.TrimSpace(header.Get("Authorization"))
	if len(auth) <= len("Bearer ") || !strings.EqualFold(auth[:len("Bearer ")], "Bearer ") {
		return fmt.Errorf("%w: missing bearer authorization", ErrWebhookUnauthorized)
	}
	got := strings.TrimSpace(auth[len("Bearer "):])
	if subtle.ConstantTimeCompare([]byte(got), []byte(expected.Reveal())) != 1 {
		return ErrWebhookUnauthorized
	}
	return nil
}

// verifyWebhookBasic checks HTTP Basic credentials in constant time.
func verifyWebhookBasic(header http.Header, expectedUser string, expectedPass Secret) error {
	if expectedUser == "" && expectedPass.IsZero() {
		return fmt.Errorf("%w: empty basic credentials", ErrWebhookUnauthorized)
	}
	if header == nil {
		return fmt.Errorf("%w: missing authorization header", ErrWebhookUnauthorized)
	}
	auth := strings.TrimSpace(header.Get("Authorization"))
	if len(auth) <= len("Basic ") || !strings.EqualFold(auth[:len("Basic ")], "Basic ") {
		return fmt.Errorf("%w: missing basic authorization", ErrWebhookUnauthorized)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(auth[len("Basic "):]))
	if err != nil {
		return fmt.Errorf("%w: malformed basic authorization", ErrWebhookUnauthorized)
	}
	user, pass, ok := strings.Cut(string(decoded), ":")
	if !ok {
		return fmt.Errorf("%w: malformed basic credentials", ErrWebhookUnauthorized)
	}
	userOK := subtle.ConstantTimeCompare([]byte(user), []byte(expectedUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(expectedPass.Reveal())) == 1
	if !userOK || !passOK {
		return ErrWebhookUnauthorized
	}
	return nil
}

// verifyWebhookCIDR checks that remoteAddr parses to an IP contained in at
// least one prefix of allowed.
func verifyWebhookCIDR(remoteAddr string, allowed []netip.Prefix) error {
	if remoteAddr == "" {
		return fmt.Errorf("%w: missing remote address", ErrWebhookUnauthorized)
	}
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("%w: invalid remote address", ErrWebhookUnauthorized)
	}
	addr = addr.Unmap()
	for _, prefix := range allowed {
		if prefix.Contains(addr) {
			return nil
		}
	}
	return fmt.Errorf("%w: remote IP not in allowed CIDRs", ErrWebhookUnauthorized)
}
