// Package mailersend implements a mail.Mailer driver backed by the MailerSend
// Email REST API (POST /v1/email) using only the Go standard library.
package mailersend

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	netmail "net/mail"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/mail"
)

const (
	// DefaultBaseURL is the default MailerSend API base URL.
	DefaultBaseURL = "https://api.mailersend.com"

	// TagsHeader is the optional message header used to pass comma-separated
	// MailerSend tags (e.g. "welcome,onboarding"). It is extracted into the
	// JSON "tags" field and omitted from custom email headers.
	TagsHeader = "X-MailerSend-Tags"

	defaultTimeout = 30 * time.Second
	maxBodyBytes   = 1 << 20 // 1 MiB
	redactedToken  = "[REDACTED]"
)

var (
	// ErrMissingAPIKey is returned when Config.APIKey is empty.
	ErrMissingAPIKey = errors.New("mailersend: missing api key")
	// ErrInvalidBaseURL is returned when BaseURL is malformed or missing scheme/host.
	ErrInvalidBaseURL = errors.New("mailersend: invalid base url")
	// ErrInvalidDefaultFrom is returned when Config.DefaultFrom is not a valid RFC 5322 address.
	ErrInvalidDefaultFrom = errors.New("mailersend: invalid default from address")
)

// Config holds the configuration required to create a MailerSend Mailer.
type Config struct {
	// APIKey is the MailerSend API token used in the Authorization Bearer header.
	APIKey string
	// BaseURL overrides the default MailerSend API base URL (https://api.mailersend.com).
	BaseURL string
	// DefaultFrom is an optional fallback sender address applied when Message.From is empty.
	DefaultFrom string
	// HTTPClient is an optional HTTP client. When nil, a default client with a
	// 30-second timeout is used.
	HTTPClient *http.Client
}

// Option customizes a Mailer during construction.
type Option func(*Mailer)

// WithBaseURL overrides the API base URL.
func WithBaseURL(baseURL string) Option {
	return func(m *Mailer) {
		m.baseURL = baseURL
	}
}

// WithDefaultFrom sets the fallback sender address used when Message.From is empty.
func WithDefaultFrom(from string) Option {
	return func(m *Mailer) {
		m.defaultFrom = strings.TrimSpace(from)
	}
}

// WithHTTPClient overrides the HTTP client used to perform requests.
func WithHTTPClient(client *http.Client) Option {
	return func(m *Mailer) {
		if client != nil {
			m.httpClient = client
		}
	}
}

// WithClock overrides the clock function used to populate mail.Result.AcceptedAt.
func WithClock(now func() time.Time) Option {
	return func(m *Mailer) {
		if now != nil {
			m.now = now
		}
	}
}

// APIError represents a non-2xx response returned by the MailerSend API.
// Any occurrence of the configured API key is automatically redacted.
type APIError struct {
	StatusCode int
	Message    string
	Body       string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	switch {
	case e.Message != "":
		return fmt.Sprintf("mailersend: api error (status %d): %s", e.StatusCode, e.Message)
	case e.Body != "":
		return fmt.Sprintf("mailersend: api error (status %d): %s", e.StatusCode, e.Body)
	default:
		return fmt.Sprintf("mailersend: api error (status %d)", e.StatusCode)
	}
}

// Mailer sends transactional emails through the MailerSend REST API.
// Mailer is safe for concurrent use by multiple goroutines.
type Mailer struct {
	apiKey      string
	baseURL     string
	defaultFrom string
	httpClient  *http.Client
	now         func() time.Time
}

var _ mail.Mailer = (*Mailer)(nil)

// New creates a new MailerSend Mailer from cfg and optional functional options.
func New(cfg Config, opts ...Option) (*Mailer, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	m := &Mailer{
		apiKey:      apiKey,
		baseURL:     baseURL,
		defaultFrom: strings.TrimSpace(cfg.DefaultFrom),
		httpClient:  httpClient,
		now:         time.Now,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}

	normalized, err := normalizeBaseURL(m.baseURL)
	if err != nil {
		return nil, err
	}
	m.baseURL = normalized

	if m.defaultFrom != "" {
		if strings.ContainsAny(m.defaultFrom, "\r\n") {
			return nil, ErrInvalidDefaultFrom
		}
		if _, err := netmail.ParseAddress(m.defaultFrom); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidDefaultFrom, err)
		}
	}

	return m, nil
}

type addressPayload struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type attachmentPayload struct {
	Filename    string `json:"filename"`
	Content     string `json:"content"`
	Disposition string `json:"disposition,omitempty"`
}

type headerPayload struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type sendEmailRequest struct {
	From        addressPayload      `json:"from"`
	To          []addressPayload    `json:"to,omitempty"`
	CC          []addressPayload    `json:"cc,omitempty"`
	BCC         []addressPayload    `json:"bcc,omitempty"`
	ReplyTo     *addressPayload     `json:"reply_to,omitempty"`
	Subject     string              `json:"subject"`
	Text        string              `json:"text,omitempty"`
	HTML        string              `json:"html,omitempty"`
	Attachments []attachmentPayload `json:"attachments,omitempty"`
	Tags        []string            `json:"tags,omitempty"`
	Headers     []headerPayload     `json:"headers,omitempty"`
}

type apiErrorPayload struct {
	Message string `json:"message"`
}

// Send validates msg and dispatches it via POST /v1/email on the MailerSend API.
func (m *Mailer) Send(ctx context.Context, msg mail.Message) (mail.Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if strings.TrimSpace(msg.From) == "" && m.defaultFrom != "" {
		msg.From = m.defaultFrom
	}

	if err := msg.Validate(); err != nil {
		return mail.Result{}, err
	}

	fromAddr, err := toAddressPayload(msg.From)
	if err != nil {
		return mail.Result{}, err
	}

	toAddrs, err := toAddressPayloads(msg.To)
	if err != nil {
		return mail.Result{}, err
	}
	ccAddrs, err := toAddressPayloads(msg.CC)
	if err != nil {
		return mail.Result{}, err
	}
	bccAddrs, err := toAddressPayloads(msg.BCC)
	if err != nil {
		return mail.Result{}, err
	}

	var replyTo *addressPayload
	if strings.TrimSpace(msg.ReplyTo) != "" {
		parsed, err := toAddressPayload(msg.ReplyTo)
		if err != nil {
			return mail.Result{}, err
		}
		replyTo = &parsed
	}

	headers, tags := splitHeadersAndTags(msg.Headers)

	payload := sendEmailRequest{
		From:    fromAddr,
		To:      toAddrs,
		CC:      ccAddrs,
		BCC:     bccAddrs,
		ReplyTo: replyTo,
		Subject: msg.Subject,
		Text:    msg.Text,
		HTML:    msg.HTML,
		Tags:    tags,
		Headers: headers,
	}

	if len(msg.Attachments) > 0 {
		payload.Attachments = make([]attachmentPayload, len(msg.Attachments))
		for i, att := range msg.Attachments {
			payload.Attachments[i] = attachmentPayload{
				Filename:    att.Filename,
				Content:     base64.StdEncoding.EncodeToString(att.Content),
				Disposition: "attachment",
			}
		}
	}

	rawReq, err := json.Marshal(payload)
	if err != nil {
		return mail.Result{}, fmt.Errorf("mailersend: marshal request: %w", err)
	}

	endpoint := m.baseURL + "/v1/email"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawReq))
	if err != nil {
		return mail.Result{}, fmt.Errorf("mailersend: create request: %s", redact(err.Error(), m.apiKey))
	}

	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return mail.Result{}, fmt.Errorf("mailersend: send request: %s", redact(err.Error(), m.apiKey))
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return mail.Result{}, fmt.Errorf("mailersend: read response: %s", redact(err.Error(), m.apiKey))
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return mail.Result{}, parseAPIError(resp.StatusCode, rawResp, m.apiKey)
	}

	return mail.Result{
		MessageID:  strings.TrimSpace(resp.Header.Get("X-Message-Id")),
		AcceptedAt: m.now().UTC(),
	}, nil
}

func toAddressPayload(raw string) (addressPayload, error) {
	parsed, err := netmail.ParseAddress(raw)
	if err != nil {
		return addressPayload{}, fmt.Errorf("%w: %q: %v", mail.ErrInvalidAddress, raw, err)
	}
	return addressPayload{
		Email: parsed.Address,
		Name:  parsed.Name,
	}, nil
}

func toAddressPayloads(list []string) ([]addressPayload, error) {
	if len(list) == 0 {
		return nil, nil
	}
	out := make([]addressPayload, 0, len(list))
	for _, raw := range list {
		addr, err := toAddressPayload(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, addr)
	}
	return out, nil
}

func splitHeadersAndTags(in map[string]string) ([]headerPayload, []string) {
	if len(in) == 0 {
		return nil, nil
	}

	keys := make([]string, 0, len(in))
	for k := range in {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var (
		headers []headerPayload
		tags    []string
	)
	for _, k := range keys {
		v := in[k]
		if strings.EqualFold(strings.TrimSpace(k), TagsHeader) {
			for part := range strings.SplitSeq(v, ",") {
				if trimmed := strings.TrimSpace(part); trimmed != "" {
					tags = append(tags, trimmed)
				}
			}
			continue
		}
		headers = append(headers, headerPayload{
			Name:  k,
			Value: v,
		})
	}
	return headers, tags
}

func parseAPIError(statusCode int, body []byte, apiKey string) *APIError {
	redactedBody := redact(strings.TrimSpace(string(body)), apiKey)

	var payload apiErrorPayload
	if err := json.Unmarshal(body, &payload); err == nil && payload.Message != "" {
		return &APIError{
			StatusCode: statusCode,
			Message:    redact(payload.Message, apiKey),
			Body:       redactedBody,
		}
	}

	return &APIError{
		StatusCode: statusCode,
		Body:       redactedBody,
	}
}

func normalizeBaseURL(raw string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return "", ErrInvalidBaseURL
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", ErrInvalidBaseURL
	}
	return trimmed, nil
}

func redact(s, secret string) string {
	if secret == "" || s == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, redactedToken)
}
