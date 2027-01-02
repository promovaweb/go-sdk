package notify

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
	"strings"
	"sync"
	"time"
)

// FuncChannel is a lightweight Channel adapter backed by a function.
type FuncChannel struct {
	name string
	fn   func(ctx context.Context, recipient Recipient, n Notification) error
}

// NewFuncChannel creates a FuncChannel with the given name and send function.
func NewFuncChannel(name string, fn func(ctx context.Context, recipient Recipient, n Notification) error) *FuncChannel {
	return &FuncChannel{
		name: strings.TrimSpace(name),
		fn:   fn,
	}
}

// Name returns the channel name.
func (c *FuncChannel) Name() string {
	return c.name
}

// Send invokes the underlying send function.
func (c *FuncChannel) Send(ctx context.Context, recipient Recipient, n Notification) error {
	if c.fn == nil {
		return fmt.Errorf("%w: nil send function for %q", ErrInvalidChannel, c.name)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.fn(ctx, recipient, n)
}

// Delivery records a notification delivered to a MemoryChannel.
type Delivery struct {
	Recipient    Recipient
	Notification Notification
	SentAt       time.Time
}

// MemoryChannel is a thread-safe in-memory Channel implementation intended for tests and local development.
type MemoryChannel struct {
	mu         sync.RWMutex
	name       string
	deliveries []Delivery
	err        error
}

// NewMemoryChannel creates a new MemoryChannel with the given name.
// If name is empty, it defaults to "memory".
func NewMemoryChannel(name string) *MemoryChannel {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "memory"
	}
	return &MemoryChannel{name: name}
}

// Name returns the channel name.
func (c *MemoryChannel) Name() string {
	return c.name
}

// Send stores a defensive copy of the recipient and notification in memory,
// or returns the configured error if SetError was called.
func (c *MemoryChannel) Send(ctx context.Context, recipient Recipient, n Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.err != nil {
		return c.err
	}

	c.deliveries = append(c.deliveries, Delivery{
		Recipient:    recipient.Clone(),
		Notification: n.Clone(),
		SentAt:       time.Now().UTC(),
	})
	return nil
}

// Deliveries returns a defensive copy of all recorded deliveries.
func (c *MemoryChannel) Deliveries() []Delivery {
	c.mu.RLock()
	defer c.mu.RUnlock()

	out := make([]Delivery, len(c.deliveries))
	for i, d := range c.deliveries {
		out[i] = Delivery{
			Recipient:    d.Recipient.Clone(),
			Notification: d.Notification.Clone(),
			SentAt:       d.SentAt,
		}
	}
	return out
}

// Reset clears all recorded deliveries.
func (c *MemoryChannel) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deliveries = nil
}

// SetError configures an error to be returned by subsequent Send calls.
// Pass nil to resume normal delivery.
func (c *MemoryChannel) SetError(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.err = err
}

// WebhookPayload is the JSON structure sent by WebhookChannel.
type WebhookPayload struct {
	Channel      string       `json:"channel"`
	Recipient    Recipient    `json:"recipient"`
	Notification Notification `json:"notification"`
}

// WebhookOption configures a WebhookChannel.
type WebhookOption func(*WebhookChannel)

// WithHTTPClient sets a custom http.Client for the WebhookChannel.
func WithHTTPClient(client *http.Client) WebhookOption {
	return func(c *WebhookChannel) {
		if client != nil {
			c.client = client
		}
	}
}

// WithHeader adds a single HTTP header to every webhook request.
func WithHeader(key, value string) WebhookOption {
	return func(c *WebhookChannel) {
		if c.headers == nil {
			c.headers = make(map[string]string)
		}
		c.headers[key] = value
	}
}

// WithHeaders merges a map of HTTP headers into every webhook request.
func WithHeaders(headers map[string]string) WebhookOption {
	return func(c *WebhookChannel) {
		if len(headers) == 0 {
			return
		}
		if c.headers == nil {
			c.headers = make(map[string]string, len(headers))
		}
		maps.Copy(c.headers, headers)
	}
}

// WebhookChannel delivers notifications as JSON HTTP POST requests to a configured endpoint.
type WebhookChannel struct {
	name     string
	endpoint string
	client   *http.Client
	headers  map[string]string
}

// NewWebhookChannel creates a new WebhookChannel targeting the given HTTP/HTTPS endpoint.
func NewWebhookChannel(name, endpoint string, opts ...WebhookOption) (*WebhookChannel, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: webhook channel name is required", ErrInvalidChannel)
	}
	endpoint = strings.TrimSpace(endpoint)
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("%w: invalid webhook endpoint %q", ErrInvalidChannel, endpoint)
	}

	ch := &WebhookChannel{
		name:     name,
		endpoint: endpoint,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(ch)
		}
	}
	return ch, nil
}

// Name returns the channel name.
func (c *WebhookChannel) Name() string {
	return c.name
}

// Send marshals the recipient and notification as JSON and sends an HTTP POST to the configured endpoint.
func (c *WebhookChannel) Send(ctx context.Context, recipient Recipient, n Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	payload := WebhookPayload{
		Channel:      c.name,
		Recipient:    recipient,
		Notification: n,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("notify: marshal webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("notify: create webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("notify: send webhook request: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return errors.Join(fmt.Errorf("notify: webhook %q returned HTTP %d", c.name, resp.StatusCode))
	}
	return nil
}
