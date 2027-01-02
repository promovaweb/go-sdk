package notifydiscord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/notify"
)

const (
	defaultChannelName = "discord"
	defaultTimeout     = 15 * time.Second

	colorInfo    = 0x3498DB // Blue
	colorSuccess = 0x2ECC71 // Green
	colorWarning = 0xF1C40F // Yellow
	colorError   = 0xE74C3C // Red

	redactedToken = "[REDACTED]"
)

var (
	// ErrMissingWebhookURL is returned when Config.WebhookURL is empty.
	ErrMissingWebhookURL = errors.New("notifydiscord: webhook URL is required")

	// ErrInvalidWebhookURL is returned when Config.WebhookURL is not a valid HTTP/HTTPS URL.
	ErrInvalidWebhookURL = errors.New("notifydiscord: invalid webhook URL")

	// ErrHTTPStatus is returned when Discord responds with a non-2xx HTTP status code.
	ErrHTTPStatus = errors.New("notifydiscord: unexpected HTTP status")
)

// Config configures a Discord webhook notification channel.
type Config struct {
	// WebhookURL is the Discord webhook endpoint URL (required).
	WebhookURL string

	// Username overrides the default username of the webhook (optional).
	Username string

	// AvatarURL overrides the default avatar of the webhook (optional).
	AvatarURL string

	// HTTPClient is an optional custom HTTP client. When nil, a default client
	// with Timeout (default 15s) is created.
	HTTPClient *http.Client

	// Timeout sets the HTTP client timeout when HTTPClient is nil.
	// Defaults to 15s.
	Timeout time.Duration

	// Name is the channel identifier registered in notify.Router.
	// Defaults to "discord".
	Name string
}

// Channel implements notify.Channel by sending rich embeds to a Discord Webhook.
type Channel struct {
	name        string
	webhookURL  string
	redactedURL string
	username    string
	avatarURL   string
	client      *http.Client
}

var _ notify.Channel = (*Channel)(nil)

type webhookPayload struct {
	Username  string  `json:"username,omitempty"`
	AvatarURL string  `json:"avatar_url,omitempty"`
	Embeds    []embed `json:"embeds"`
}

type embed struct {
	Title       string       `json:"title,omitempty"`
	Description string       `json:"description,omitempty"`
	Color       int          `json:"color"`
	Fields      []embedField `json:"fields,omitempty"`
	Timestamp   string       `json:"timestamp,omitempty"`
}

type embedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// New creates a new Discord webhook Channel from the provided Config.
func New(cfg Config) (*Channel, error) {
	rawURL := strings.TrimSpace(cfg.WebhookURL)
	if rawURL == "" {
		return nil, ErrMissingWebhookURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("%w: %s", ErrInvalidWebhookURL, redactWebhookURL(rawURL))
	}

	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		name = defaultChannelName
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}

	return &Channel{
		name:        name,
		webhookURL:  rawURL,
		redactedURL: redactWebhookURL(rawURL),
		username:    strings.TrimSpace(cfg.Username),
		avatarURL:   strings.TrimSpace(cfg.AvatarURL),
		client:      client,
	}, nil
}

// Name returns the channel identifier.
func (c *Channel) Name() string {
	return c.name
}

// Send formats the notification as a Discord rich embed and posts it to the configured webhook.
func (c *Channel) Send(ctx context.Context, _ notify.Recipient, n notify.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := n.Validate(); err != nil {
		return err
	}

	ts := n.CreatedAt
	if ts.IsZero() {
		ts = time.Now().UTC()
	} else {
		ts = ts.UTC()
	}

	e := embed{
		Title:       n.Subject,
		Description: n.Body,
		Color:       severityColor(resolveSeverity(n)),
		Fields:      metadataFields(n.Metadata),
		Timestamp:   ts.Format(time.RFC3339),
	}

	payload := webhookPayload{
		Username:  c.username,
		AvatarURL: c.avatarURL,
		Embeds:    []embed{e},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("notifydiscord: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("notifydiscord: create request for %s: %w", c.redactedURL, sanitizeError(err, c.webhookURL, c.redactedURL))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("notifydiscord: send webhook to %s: %w", c.redactedURL, sanitizeError(err, c.webhookURL, c.redactedURL))
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: webhook %s returned HTTP %d", ErrHTTPStatus, c.redactedURL, resp.StatusCode)
	}

	return nil
}

func resolveSeverity(n notify.Notification) notify.Severity {
	if n.Severity != "" {
		return n.Severity
	}
	if n.Level != "" {
		return notify.Severity(n.Level)
	}
	return notify.SeverityInfo
}

func severityColor(s notify.Severity) int {
	switch s {
	case notify.SeveritySuccess:
		return colorSuccess
	case notify.SeverityWarning:
		return colorWarning
	case notify.SeverityError:
		return colorError
	case notify.SeverityInfo:
		return colorInfo
	default:
		return colorInfo
	}
}

func metadataFields(meta map[string]string) []embedField {
	if len(meta) == 0 {
		return nil
	}
	keys := slices.Sorted(maps.Keys(meta))
	fields := make([]embedField, 0, len(keys))
	for _, k := range keys {
		name := strings.TrimSpace(k)
		if name == "" {
			continue
		}
		val := meta[k]
		if strings.TrimSpace(val) == "" {
			val = "-"
		}
		fields = append(fields, embedField{
			Name:   name,
			Value:  val,
			Inline: true,
		})
	}
	return fields
}

// redactWebhookURL masks sensitive webhook path segments (especially the Discord webhook token)
// and query parameters so secrets are never leaked in error messages or logs.
func redactWebhookURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return redactedToken
	}

	segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	for i := 0; i < len(segments); i++ {
		if segments[i] == "webhooks" && i+2 < len(segments) {
			segments[i+2] = redactedToken
		}
	}

	redactedPath := ""
	if len(segments) > 0 && segments[0] != "" {
		// If it didn't match /webhooks/<id>/<token>, redact the last segment if there are multiple segments
		// so custom webhook tokens in paths are also protected.
		matchedWebhook := false
		for _, seg := range segments {
			if seg == redactedToken {
				matchedWebhook = true
				break
			}
		}
		if !matchedWebhook && len(segments) >= 2 {
			segments[len(segments)-1] = redactedToken
		}
		redactedPath = "/" + strings.Join(segments, "/")
	}

	return fmt.Sprintf("%s://%s%s", parsed.Scheme, parsed.Host, redactedPath)
}

func sanitizeError(err error, rawURL, redacted string) error {
	if err == nil {
		return nil
	}

	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		sanitized := *urlErr
		sanitized.URL = redacted
		return &sanitized
	}

	msg := err.Error()
	if rawURL != "" && strings.Contains(msg, rawURL) {
		return errors.New(strings.ReplaceAll(msg, rawURL, redacted))
	}
	return err
}
