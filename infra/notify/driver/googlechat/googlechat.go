package notifygooglechat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/notify"
)

const (
	defaultName    = "googlechat"
	defaultTimeout = 15 * time.Second
	maxErrorBody   = 512
)

var (
	// ErrMissingWebhookURL is returned when Config.WebhookURL is empty.
	ErrMissingWebhookURL = errors.New("notifygooglechat: webhook URL is required")

	// ErrInvalidWebhookURL is returned when Config.WebhookURL is not a valid HTTP/HTTPS URL.
	ErrInvalidWebhookURL = errors.New("notifygooglechat: invalid webhook URL")

	// ErrUnexpectedStatus is returned when Google Chat responds with a non-2xx HTTP status code.
	ErrUnexpectedStatus = errors.New("notifygooglechat: unexpected HTTP status")
)

var _ notify.Channel = (*Channel)(nil)

// Config configures a Google Chat webhook notification channel.
type Config struct {
	// WebhookURL is the Google Chat incoming webhook URL (including key and token query parameters).
	WebhookURL string

	// UseCards enables rich Cards v2 payloads with header, subtitle, and metadata widgets.
	// When false, notifications are sent as plain text messages.
	// Use DefaultConfig for the recommended default (UseCards: true).
	UseCards bool

	// ThreadKey optionally groups messages into a specific Google Chat thread.
	// Can be overridden per notification via Metadata["thread_key"].
	ThreadKey string

	// HTTPClient is an optional custom HTTP client. If nil, a client with Timeout is created.
	HTTPClient *http.Client

	// Timeout is the HTTP request timeout used when HTTPClient is nil. Defaults to 15s.
	Timeout time.Duration

	// Name is the channel identifier registered in notify.Router. Defaults to "googlechat".
	Name string
}

// DefaultConfig returns a Config initialized with the recommended defaults:
// UseCards enabled, 15s timeout, and channel name "googlechat".
func DefaultConfig(webhookURL string) Config {
	return Config{
		WebhookURL: webhookURL,
		UseCards:   true,
		Timeout:    defaultTimeout,
		Name:       defaultName,
	}
}

// Channel delivers notifications to Google Chat via Incoming Webhooks.
type Channel struct {
	name        string
	webhookURL  string
	redactedURL string
	useCards    bool
	threadKey   string
	client      *http.Client
}

// New validates cfg and creates a new Google Chat Channel.
func New(cfg Config) (*Channel, error) {
	rawURL := strings.TrimSpace(cfg.WebhookURL)
	if rawURL == "" {
		return nil, ErrMissingWebhookURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("%w: %s", ErrInvalidWebhookURL, redactURL(rawURL))
	}

	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		name = defaultName
	}

	client := cfg.HTTPClient
	if client == nil {
		timeout := cfg.Timeout
		if timeout <= 0 {
			timeout = defaultTimeout
		}
		client = &http.Client{Timeout: timeout}
	}

	return &Channel{
		name:        name,
		webhookURL:  rawURL,
		redactedURL: redactURL(rawURL),
		useCards:    cfg.UseCards,
		threadKey:   strings.TrimSpace(cfg.ThreadKey),
		client:      client,
	}, nil
}

// Name returns the unique channel identifier.
func (c *Channel) Name() string {
	return c.name
}

// Send delivers the notification to the configured Google Chat webhook.
func (c *Channel) Send(ctx context.Context, recipient notify.Recipient, n notify.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := n.Validate(); err != nil {
		return err
	}

	threadKey := c.resolveThreadKey(n)
	endpoint, err := c.buildEndpoint(threadKey)
	if err != nil {
		return fmt.Errorf("notifygooglechat: build endpoint %s: %w", c.redactedURL, sanitizeError(err, c.webhookURL))
	}

	payload := c.buildPayload(recipient, n, threadKey)
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("notifygooglechat: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("notifygooglechat: create request for %s: %w", c.redactedURL, sanitizeError(err, c.webhookURL))
	}
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("notifygooglechat: send request to %s: %w", c.redactedURL, sanitizeError(err, c.webhookURL))
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		snippetBytes, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		snippet := sanitizeString(strings.TrimSpace(string(snippetBytes)), c.webhookURL)
		if snippet != "" {
			return fmt.Errorf("%w: status %d from %s: %s", ErrUnexpectedStatus, resp.StatusCode, c.redactedURL, snippet)
		}
		return fmt.Errorf("%w: status %d from %s", ErrUnexpectedStatus, resp.StatusCode, c.redactedURL)
	}

	return nil
}

func (c *Channel) resolveThreadKey(n notify.Notification) string {
	if len(n.Metadata) > 0 {
		if key := strings.TrimSpace(n.Metadata["thread_key"]); key != "" {
			return key
		}
	}
	return c.threadKey
}

func (c *Channel) buildEndpoint(threadKey string) (string, error) {
	if threadKey == "" {
		return c.webhookURL, nil
	}
	parsed, err := url.Parse(c.webhookURL)
	if err != nil {
		return "", err
	}
	q := parsed.Query()
	q.Set("threadKey", threadKey)
	q.Set("messageReplyOption", "REPLY_MESSAGE_FALLBACK_TO_NEW_THREAD")
	parsed.RawQuery = q.Encode()
	return parsed.String(), nil
}

type chatPayload struct {
	Text    string        `json:"text,omitempty"`
	CardsV2 []cardV2Entry `json:"cardsV2,omitempty"`
	Thread  *chatThread   `json:"thread,omitempty"`
}

type chatThread struct {
	ThreadKey string `json:"threadKey"`
}

type cardV2Entry struct {
	CardID string `json:"cardId"`
	Card   cardV2 `json:"card"`
}

type cardV2 struct {
	Header   *cardHeader   `json:"header,omitempty"`
	Sections []cardSection `json:"sections,omitempty"`
}

type cardHeader struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
}

type cardSection struct {
	Widgets []cardWidget `json:"widgets"`
}

type cardWidget struct {
	TextParagraph *textParagraph `json:"textParagraph,omitempty"`
	DecoratedText *decoratedText `json:"decoratedText,omitempty"`
}

type textParagraph struct {
	Text string `json:"text"`
}

type decoratedText struct {
	TopLabel string `json:"topLabel,omitempty"`
	Text     string `json:"text"`
}

func (c *Channel) buildPayload(recipient notify.Recipient, n notify.Notification, threadKey string) chatPayload {
	var payload chatPayload
	if threadKey != "" {
		payload.Thread = &chatThread{ThreadKey: threadKey}
	}

	if !c.useCards {
		payload.Text = formatPlainText(recipient, n)
		return payload
	}

	cardID := strings.TrimSpace(n.ID)
	if cardID == "" {
		cardID = "notify-card"
	}

	title := strings.TrimSpace(n.Subject)
	if title == "" {
		title = "Notification"
	}

	subtitle := buildSubtitle(recipient, n)

	var widgets []cardWidget
	if body := strings.TrimSpace(n.Body); body != "" {
		widgets = append(widgets, cardWidget{
			TextParagraph: &textParagraph{Text: body},
		})
	}

	if len(n.Metadata) > 0 {
		keys := make([]string, 0, len(n.Metadata))
		for k := range n.Metadata {
			if k == "thread_key" {
				continue
			}
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			widgets = append(widgets, cardWidget{
				DecoratedText: &decoratedText{
					TopLabel: k,
					Text:     n.Metadata[k],
				},
			})
		}
	}

	card := cardV2{
		Header: &cardHeader{
			Title:    title,
			Subtitle: subtitle,
		},
	}
	if len(widgets) > 0 {
		card.Sections = []cardSection{{Widgets: widgets}}
	}

	payload.CardsV2 = []cardV2Entry{{
		CardID: cardID,
		Card:   card,
	}}
	return payload
}

func buildSubtitle(recipient notify.Recipient, n notify.Notification) string {
	var parts []string
	if sev := resolveSeverity(n); sev != "" {
		parts = append(parts, strings.ToUpper(string(sev)))
	}
	if cat := strings.TrimSpace(n.Category); cat != "" {
		parts = append(parts, cat)
	}
	if name := strings.TrimSpace(recipient.Name); name != "" {
		parts = append(parts, name)
	}
	return strings.Join(parts, " • ")
}

func resolveSeverity(n notify.Notification) notify.Severity {
	if n.Severity != "" {
		return n.Severity
	}
	if n.Level != "" {
		return notify.Severity(n.Level)
	}
	return ""
}

func formatPlainText(recipient notify.Recipient, n notify.Notification) string {
	var b strings.Builder

	sev := resolveSeverity(n)
	subject := strings.TrimSpace(n.Subject)
	body := strings.TrimSpace(n.Body)

	if sev != "" && subject != "" {
		fmt.Fprintf(&b, "[%s] *%s*", strings.ToUpper(string(sev)), subject)
	} else if subject != "" {
		fmt.Fprintf(&b, "*%s*", subject)
	} else if sev != "" {
		fmt.Fprintf(&b, "[%s]", strings.ToUpper(string(sev)))
	}

	if body != "" {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(body)
	}

	if name := strings.TrimSpace(recipient.Name); name != "" {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "Destinatário: %s", name)
	}

	return b.String()
}

// redactURL masks sensitive query parameters (such as key and token) from a webhook URL.
func redactURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return "[REDACTED_URL]"
	}
	if parsed.RawQuery != "" {
		q := parsed.Query()
		for k := range q {
			lower := strings.ToLower(k)
			if lower == "key" || lower == "token" || lower == "secret" || lower == "auth" || lower == "access_token" {
				q.Set(k, "REDACTED")
			}
		}
		parsed.RawQuery = q.Encode()
	}
	parsed.User = nil
	return parsed.String()
}

func sanitizeError(err error, webhookURL string) error {
	if err == nil {
		return nil
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		clone := *urlErr
		clone.URL = redactURL(urlErr.URL)
		if clone.Err != nil {
			clone.Err = errors.New(sanitizeString(clone.Err.Error(), webhookURL))
		}
		return &clone
	}
	return errors.New(sanitizeString(err.Error(), webhookURL))
}

func sanitizeString(s, webhookURL string) string {
	if s == "" {
		return s
	}
	redacted := redactURL(webhookURL)
	if webhookURL != "" {
		s = strings.ReplaceAll(s, webhookURL, redacted)
	}
	if parsed, err := url.Parse(webhookURL); err == nil {
		q := parsed.Query()
		for _, secretKey := range []string{"key", "token", "secret", "auth", "access_token"} {
			if val := q.Get(secretKey); val != "" {
				s = strings.ReplaceAll(s, val, "REDACTED")
			}
		}
	}
	return s
}
