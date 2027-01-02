// Package ses implements a mail.Mailer driver backed by the AWS SES v2 API
// (POST /v2/email/outbound-emails) with AWS Signature Version 4 signing using
// only the Go standard library.
package ses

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
	outboundEmailsPath = "/v2/email/outbound-emails"
	defaultTimeout     = 30 * time.Second
	maxBodyBytes       = 1 << 20 // 1 MiB
	redactedToken      = "[REDACTED]"
)

var (
	// ErrMissingRegion is returned when Config.Region is empty.
	ErrMissingRegion = errors.New("ses: missing region")
	// ErrMissingAccessKeyID is returned when Config.AccessKeyID is empty.
	ErrMissingAccessKeyID = errors.New("ses: missing access key id")
	// ErrMissingSecretAccessKey is returned when Config.SecretAccessKey is empty.
	ErrMissingSecretAccessKey = errors.New("ses: missing secret access key")
	// ErrInvalidEndpoint is returned when Endpoint is malformed or missing scheme/host.
	ErrInvalidEndpoint = errors.New("ses: invalid endpoint")
)

// Config holds the configuration required to create an AWS SES v2 Mailer.
type Config struct {
	// Region is the AWS region (for example, "us-east-1" or "sa-east-1").
	Region string
	// AccessKeyID is the AWS access key ID used for SigV4 signing.
	AccessKeyID string
	// SecretAccessKey is the AWS secret access key used for SigV4 signing.
	SecretAccessKey string
	// SessionToken is an optional AWS STS session token sent via X-Amz-Security-Token.
	SessionToken string
	// Endpoint overrides the default SES v2 endpoint (https://email.<region>.amazonaws.com).
	Endpoint string
	// ConfigurationSetName is an optional SES configuration set name attached to every send.
	ConfigurationSetName string
	// DefaultFrom is an optional default sender address used when mail.Message.From is empty.
	DefaultFrom string
	// HTTPClient is an optional HTTP client. When nil, a default client with a
	// 30-second timeout is used.
	HTTPClient *http.Client
}

// Option customizes a Mailer during construction.
type Option func(*Mailer)

// WithEndpoint overrides the SES v2 endpoint URL.
func WithEndpoint(endpoint string) Option {
	return func(m *Mailer) {
		m.endpoint = endpoint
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

// WithConfigurationSetName sets the SES configuration set name for all sends.
func WithConfigurationSetName(name string) Option {
	return func(m *Mailer) {
		m.configurationSetName = strings.TrimSpace(name)
	}
}

// WithDefaultFrom sets a fallback From address used when mail.Message.From is empty.
func WithDefaultFrom(from string) Option {
	return func(m *Mailer) {
		m.defaultFrom = strings.TrimSpace(from)
	}
}

// WithClock overrides the clock function used for SigV4 timestamps and mail.Result.AcceptedAt.
func WithClock(now func() time.Time) Option {
	return func(m *Mailer) {
		if now != nil {
			m.now = now
		}
	}
}

// APIError represents a non-2xx response returned by the AWS SES v2 API.
// Any occurrence of AccessKeyID, SecretAccessKey, or SessionToken is automatically redacted.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	RequestID  string
	Body       string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	switch {
	case e.Code != "" && e.Message != "":
		return fmt.Sprintf("ses: api error (status %d, %s): %s", e.StatusCode, e.Code, e.Message)
	case e.Message != "":
		return fmt.Sprintf("ses: api error (status %d): %s", e.StatusCode, e.Message)
	case e.Body != "":
		return fmt.Sprintf("ses: api error (status %d): %s", e.StatusCode, e.Body)
	default:
		return fmt.Sprintf("ses: api error (status %d)", e.StatusCode)
	}
}

// Mailer sends transactional emails through the AWS SES v2 API.
// Mailer is safe for concurrent use by multiple goroutines.
type Mailer struct {
	region               string
	accessKeyID          string
	secretAccessKey      string
	sessionToken         string
	endpoint             string
	configurationSetName string
	defaultFrom          string
	httpClient           *http.Client
	now                  func() time.Time
}

var _ mail.Mailer = (*Mailer)(nil)

// New creates a new AWS SES v2 Mailer from cfg and optional functional options.
func New(cfg Config, opts ...Option) (*Mailer, error) {
	region := strings.TrimSpace(cfg.Region)
	if region == "" {
		return nil, ErrMissingRegion
	}

	accessKeyID := strings.TrimSpace(cfg.AccessKeyID)
	if accessKeyID == "" {
		return nil, ErrMissingAccessKeyID
	}

	secretAccessKey := strings.TrimSpace(cfg.SecretAccessKey)
	if secretAccessKey == "" {
		return nil, ErrMissingSecretAccessKey
	}

	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://email.%s.amazonaws.com", region)
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	m := &Mailer{
		region:               region,
		accessKeyID:          accessKeyID,
		secretAccessKey:      secretAccessKey,
		sessionToken:         strings.TrimSpace(cfg.SessionToken),
		endpoint:             endpoint,
		configurationSetName: strings.TrimSpace(cfg.ConfigurationSetName),
		defaultFrom:          strings.TrimSpace(cfg.DefaultFrom),
		httpClient:           httpClient,
		now:                  time.Now,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}

	normalized, err := normalizeEndpoint(m.endpoint)
	if err != nil {
		return nil, err
	}
	m.endpoint = normalized

	return m, nil
}

type sendEmailRequest struct {
	FromEmailAddress     string          `json:"FromEmailAddress,omitempty"`
	Destination          *sesDestination `json:"Destination,omitempty"`
	ReplyToAddresses     []string        `json:"ReplyToAddresses,omitempty"`
	Content              sesContent      `json:"Content"`
	ConfigurationSetName string          `json:"ConfigurationSetName,omitempty"`
}

type sesDestination struct {
	ToAddresses  []string `json:"ToAddresses,omitempty"`
	CcAddresses  []string `json:"CcAddresses,omitempty"`
	BccAddresses []string `json:"BccAddresses,omitempty"`
}

type sesContent struct {
	Simple *sesSimpleMessage `json:"Simple,omitempty"`
	Raw    *sesRawMessage    `json:"Raw,omitempty"`
}

type sesSimpleMessage struct {
	Subject sesContentPart `json:"Subject"`
	Body    sesBody        `json:"Body"`
}

type sesBody struct {
	Text *sesContentPart `json:"Text,omitempty"`
	Html *sesContentPart `json:"Html,omitempty"`
}

type sesContentPart struct {
	Data    string `json:"Data"`
	Charset string `json:"Charset,omitempty"`
}

type sesRawMessage struct {
	Data string `json:"Data"`
}

type sendEmailResponse struct {
	MessageID string `json:"MessageId"`
}

type apiErrorPayload struct {
	Code      string `json:"Code"`
	Type      string `json:"__type"`
	Message   string `json:"message"`
	MessageUC string `json:"Message"`
}

// Send validates msg and dispatches it via POST /v2/email/outbound-emails on
// AWS SES v2. Messages with attachments or custom headers are encoded with
// mail.BuildMIME and sent via Content.Raw; otherwise Content.Simple is used.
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

	payload := sendEmailRequest{
		FromEmailAddress: msg.From,
		Destination: &sesDestination{
			ToAddresses:  msg.To,
			CcAddresses:  msg.CC,
			BccAddresses: msg.BCC,
		},
		ConfigurationSetName: m.configurationSetName,
	}
	if msg.ReplyTo != "" {
		payload.ReplyToAddresses = []string{msg.ReplyTo}
	}

	if len(msg.Attachments) > 0 || len(msg.Headers) > 0 {
		rawMIME, err := mail.BuildMIME(msg)
		if err != nil {
			return mail.Result{}, err
		}
		payload.Content = sesContent{
			Raw: &sesRawMessage{
				Data: base64.StdEncoding.EncodeToString(rawMIME),
			},
		}
	} else {
		body := sesBody{}
		if msg.Text != "" {
			body.Text = &sesContentPart{Data: msg.Text, Charset: "UTF-8"}
		}
		if msg.HTML != "" {
			body.Html = &sesContentPart{Data: msg.HTML, Charset: "UTF-8"}
		}
		payload.Content = sesContent{
			Simple: &sesSimpleMessage{
				Subject: sesContentPart{Data: msg.Subject, Charset: "UTF-8"},
				Body:    body,
			},
		}
	}

	rawReq, err := json.Marshal(payload)
	if err != nil {
		return mail.Result{}, fmt.Errorf("ses: marshal request: %w", err)
	}

	endpoint := m.endpoint + outboundEmailsPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawReq))
	if err != nil {
		return mail.Result{}, fmt.Errorf("ses: create request: %s", redactSecrets(err.Error(), m.secrets()...))
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	now := m.now().UTC()
	payloadHash := sha256Hex(rawReq)
	signRequest(req, payloadHash, now, m.region, m.accessKeyID, m.secretAccessKey, m.sessionToken)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return mail.Result{}, fmt.Errorf("ses: send request: %s", redactSecrets(err.Error(), m.secrets()...))
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return mail.Result{}, fmt.Errorf("ses: read response: %s", redactSecrets(err.Error(), m.secrets()...))
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return mail.Result{}, parseAPIError(resp.StatusCode, resp.Header, rawResp, m.secrets()...)
	}

	var parsed sendEmailResponse
	if err := json.Unmarshal(rawResp, &parsed); err != nil {
		return mail.Result{}, fmt.Errorf("ses: decode response: %s", redactSecrets(err.Error(), m.secrets()...))
	}

	return mail.Result{
		MessageID:  parsed.MessageID,
		AcceptedAt: now,
	}, nil
}

func (m *Mailer) secrets() []string {
	return []string{m.accessKeyID, m.secretAccessKey, m.sessionToken}
}

func parseAPIError(statusCode int, headers http.Header, body []byte, secrets ...string) *APIError {
	redactedBody := redactSecrets(strings.TrimSpace(string(body)), secrets...)
	code := strings.TrimSpace(headers.Get("X-Amzn-Errortype"))
	if idx := strings.IndexByte(code, ':'); idx >= 0 {
		code = code[:idx]
	}
	requestID := strings.TrimSpace(headers.Get("X-Amzn-Requestid"))

	var payload apiErrorPayload
	if err := json.Unmarshal(body, &payload); err == nil {
		if code == "" {
			if payload.Code != "" {
				code = payload.Code
			} else if payload.Type != "" {
				code = payload.Type
			}
		}
		msg := payload.Message
		if msg == "" {
			msg = payload.MessageUC
		}
		if code != "" || msg != "" {
			return &APIError{
				StatusCode: statusCode,
				Code:       redactSecrets(code, secrets...),
				Message:    redactSecrets(msg, secrets...),
				RequestID:  redactSecrets(requestID, secrets...),
				Body:       redactedBody,
			}
		}
	}

	return &APIError{
		StatusCode: statusCode,
		Code:       redactSecrets(code, secrets...),
		RequestID:  redactSecrets(requestID, secrets...),
		Body:       redactedBody,
	}
}

func normalizeEndpoint(raw string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return "", ErrInvalidEndpoint
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", ErrInvalidEndpoint
	}
	return trimmed, nil
}

func redactSecrets(s string, secrets ...string) string {
	if s == "" {
		return s
	}
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		s = strings.ReplaceAll(s, secret, redactedToken)
	}
	return s
}
