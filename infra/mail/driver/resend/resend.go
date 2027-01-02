// Package resend implements a mail.Mailer driver backed by the Resend Emails
// REST API (POST /emails) using only the Go standard library.
package resend

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/mail"
)

const (
	// DefaultBaseURL is the default Resend API base URL.
	DefaultBaseURL = "https://api.resend.com"

	defaultTimeout = 30 * time.Second
	maxBodyBytes   = 1 << 20 // 1 MiB
	redactedToken  = "[REDACTED]"
)

var (
	// ErrMissingAPIKey is returned when Config.APIKey is empty.
	ErrMissingAPIKey = errors.New("resend: missing api key")
	// ErrInvalidBaseURL is returned when BaseURL is malformed or missing scheme/host.
	ErrInvalidBaseURL = errors.New("resend: invalid base url")
)

// Config holds the configuration required to create a Resend Mailer.
type Config struct {
	// APIKey is the Resend API key used in the Authorization Bearer header.
	APIKey string
	// BaseURL overrides the default Resend API base URL (https://api.resend.com).
	BaseURL string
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

// WithHTTPClient overrides the HTTP client used to perform requests.
func WithHTTPClient(client *http.Client) Option {
	return func(m *Mailer) {
		if client != nil {
			m.httpClient = client
		}
	}
}

// WithIdempotencyKey sets a default Idempotency-Key header sent on POST /emails
// requests when no per-message or context key is provided.
func WithIdempotencyKey(key string) Option {
	return func(m *Mailer) {
		m.idempotencyKey = strings.TrimSpace(key)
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

type idempotencyKeyCtxKey struct{}

// ContextWithIdempotencyKey attaches an Idempotency-Key value to ctx for a
// single Send call.
func ContextWithIdempotencyKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, idempotencyKeyCtxKey{}, strings.TrimSpace(key))
}

// APIError represents a non-2xx response returned by the Resend API.
// Any occurrence of the configured API key is automatically redacted.
type APIError struct {
	StatusCode int
	Name       string
	Message    string
	Body       string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	switch {
	case e.Name != "" && e.Message != "":
		return fmt.Sprintf("resend: api error (status %d, %s): %s", e.StatusCode, e.Name, e.Message)
	case e.Message != "":
		return fmt.Sprintf("resend: api error (status %d): %s", e.StatusCode, e.Message)
	case e.Body != "":
		return fmt.Sprintf("resend: api error (status %d): %s", e.StatusCode, e.Body)
	default:
		return fmt.Sprintf("resend: api error (status %d)", e.StatusCode)
	}
}

// Mailer sends transactional emails through the Resend Emails REST API.
// Mailer is safe for concurrent use by multiple goroutines.
type Mailer struct {
	apiKey         string
	baseURL        string
	httpClient     *http.Client
	idempotencyKey string
	now            func() time.Time
}

var _ mail.Mailer = (*Mailer)(nil)

// New creates a new Resend Mailer from cfg and optional functional options.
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
		apiKey:     apiKey,
		baseURL:    baseURL,
		httpClient: httpClient,
		now:        time.Now,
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

	return m, nil
}

type sendEmailRequest struct {
	From        string              `json:"from"`
	To          []string            `json:"to,omitempty"`
	CC          []string            `json:"cc,omitempty"`
	BCC         []string            `json:"bcc,omitempty"`
	ReplyTo     string              `json:"reply_to,omitempty"`
	Subject     string              `json:"subject"`
	Text        string              `json:"text,omitempty"`
	HTML        string              `json:"html,omitempty"`
	Headers     map[string]string   `json:"headers,omitempty"`
	Attachments []attachmentPayload `json:"attachments,omitempty"`
}

type attachmentPayload struct {
	Filename    string `json:"filename"`
	Content     string `json:"content"`
	ContentType string `json:"content_type,omitempty"`
}

type sendEmailResponse struct {
	ID string `json:"id"`
}

type apiErrorPayload struct {
	StatusCode int    `json:"statusCode"`
	Name       string `json:"name"`
	Message    string `json:"message"`
}

// Send validates msg and dispatches it via POST /emails on the Resend API.
func (m *Mailer) Send(ctx context.Context, msg mail.Message) (mail.Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if err := msg.Validate(); err != nil {
		return mail.Result{}, err
	}

	headers, idempotencyKey := splitHeaders(msg.Headers)
	if idempotencyKey == "" {
		if v, ok := ctx.Value(idempotencyKeyCtxKey{}).(string); ok && v != "" {
			idempotencyKey = v
		}
	}
	if idempotencyKey == "" {
		idempotencyKey = m.idempotencyKey
	}

	payload := sendEmailRequest{
		From:    msg.From,
		To:      msg.To,
		CC:      msg.CC,
		BCC:     msg.BCC,
		ReplyTo: msg.ReplyTo,
		Subject: msg.Subject,
		Text:    msg.Text,
		HTML:    msg.HTML,
		Headers: headers,
	}

	if len(msg.Attachments) > 0 {
		payload.Attachments = make([]attachmentPayload, len(msg.Attachments))
		for i, att := range msg.Attachments {
			payload.Attachments[i] = attachmentPayload{
				Filename:    att.Filename,
				Content:     base64.StdEncoding.EncodeToString(att.Content),
				ContentType: att.ContentType,
			}
		}
	}

	rawReq, err := json.Marshal(payload)
	if err != nil {
		return mail.Result{}, fmt.Errorf("resend: marshal request: %w", err)
	}

	endpoint := m.baseURL + "/emails"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawReq))
	if err != nil {
		return mail.Result{}, fmt.Errorf("resend: create request: %s", redact(err.Error(), m.apiKey))
	}

	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return mail.Result{}, fmt.Errorf("resend: send request: %s", redact(err.Error(), m.apiKey))
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return mail.Result{}, fmt.Errorf("resend: read response: %s", redact(err.Error(), m.apiKey))
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return mail.Result{}, parseAPIError(resp.StatusCode, rawResp, m.apiKey)
	}

	var parsed sendEmailResponse
	if err := json.Unmarshal(rawResp, &parsed); err != nil {
		return mail.Result{}, fmt.Errorf("resend: decode response: %s", redact(err.Error(), m.apiKey))
	}

	return mail.Result{
		MessageID:  parsed.ID,
		AcceptedAt: m.now().UTC(),
	}, nil
}

func splitHeaders(in map[string]string) (map[string]string, string) {
	if len(in) == 0 {
		return nil, ""
	}
	var idempotencyKey string
	var out map[string]string
	for k, v := range in {
		if strings.EqualFold(strings.TrimSpace(k), "Idempotency-Key") {
			idempotencyKey = strings.TrimSpace(v)
			continue
		}
		if out == nil {
			out = make(map[string]string, len(in))
		}
		out[k] = v
	}
	return out, idempotencyKey
}

func parseAPIError(statusCode int, body []byte, apiKey string) *APIError {
	redactedBody := redact(strings.TrimSpace(string(body)), apiKey)

	var payload apiErrorPayload
	if err := json.Unmarshal(body, &payload); err == nil && (payload.Name != "" || payload.Message != "") {
		return &APIError{
			StatusCode: statusCode,
			Name:       redact(payload.Name, apiKey),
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
