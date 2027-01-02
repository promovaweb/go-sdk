// Package cloudflare implements cache.Store backed by the Cloudflare Workers KV REST API
// using only the Go standard library and github.com/promovaweb/go-sdk/cache.
package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
)

const (
	// DefaultBaseURL is the default Cloudflare API v4 base URL.
	DefaultBaseURL = "https://api.cloudflare.com/client/v4"

	// MinExpirationTTLSeconds is the minimum expiration_ttl accepted by Cloudflare Workers KV.
	// Positive TTLs shorter than 60 seconds are rounded up to 60 seconds.
	MinExpirationTTLSeconds = 60

	defaultHTTPTimeout = 30 * time.Second
	maxBulkDeleteKeys  = 10000
	redactedToken      = "[REDACTED]"
)

var (
	// ErrMissingAccountID is returned when Config.AccountID is empty.
	ErrMissingAccountID = errors.New("cloudflare kv: account id is required")

	// ErrMissingNamespaceID is returned when Config.NamespaceID is empty.
	ErrMissingNamespaceID = errors.New("cloudflare kv: namespace id is required")

	// ErrMissingAPIToken is returned when Config.APIToken is empty.
	ErrMissingAPIToken = errors.New("cloudflare kv: api token is required")
)

var _ cache.Store = (*Store)(nil)

// Config holds the connection settings for Cloudflare Workers KV.
type Config struct {
	AccountID   string
	NamespaceID string
	APIToken    string
	BaseURL     string
	KeyPrefix   string
	HTTPClient  *http.Client
}

// Option customizes a Store during construction.
type Option func(*Config)

// WithHTTPClient sets a custom *http.Client for API requests.
func WithHTTPClient(client *http.Client) Option {
	return func(cfg *Config) {
		if client != nil {
			cfg.HTTPClient = client
		}
	}
}

// WithBaseURL overrides the Cloudflare API base URL.
func WithBaseURL(baseURL string) Option {
	return func(cfg *Config) {
		cfg.BaseURL = baseURL
	}
}

// WithKeyPrefix sets an optional prefix prepended to all keys.
func WithKeyPrefix(prefix string) Option {
	return func(cfg *Config) {
		cfg.KeyPrefix = prefix
	}
}

// APIError represents an error returned by the Cloudflare Workers KV REST API.
// Any occurrence of the configured API token is automatically redacted.
type APIError struct {
	StatusCode int
	Method     string
	Endpoint   string
	Message    string
	Codes      []int
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message != "" {
		return fmt.Sprintf("cloudflare kv: %s %s failed (status %d): %s", e.Method, e.Endpoint, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("cloudflare kv: %s %s failed (status %d)", e.Method, e.Endpoint, e.StatusCode)
}

// Store implements cache.Store over the Cloudflare Workers KV REST API.
type Store struct {
	accountID   string
	namespaceID string
	apiToken    string
	baseURL     string
	keyPrefix   string
	httpClient  *http.Client
}

// New creates a new Cloudflare Workers KV cache store.
func New(cfg Config, opts ...Option) (*Store, error) {
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	accountID := strings.TrimSpace(cfg.AccountID)
	if accountID == "" {
		return nil, ErrMissingAccountID
	}

	namespaceID := strings.TrimSpace(cfg.NamespaceID)
	if namespaceID == "" {
		return nil, ErrMissingNamespaceID
	}

	apiToken := strings.TrimSpace(cfg.APIToken)
	if apiToken == "" {
		return nil, ErrMissingAPIToken
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}

	return &Store{
		accountID:   accountID,
		namespaceID: namespaceID,
		apiToken:    apiToken,
		baseURL:     baseURL,
		keyPrefix:   cfg.KeyPrefix,
		httpClient:  httpClient,
	}, nil
}

// Get retrieves the value stored under key.
// It returns cache.ErrNotFound when the key does not exist.
func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	fullKey, err := s.resolveKey(key)
	if err != nil {
		return nil, err
	}
	ctx, err = normalizeContext(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := s.valueEndpoint(fullKey)
	req, err := s.newRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, s.redactError(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, s.redactError(err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, cache.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, s.parseAPIError(http.MethodGet, endpoint, resp.StatusCode, body)
	}

	return body, nil
}

// Set stores value under key with an optional TTL.
// When ttl > 0, expiration_ttl is sent in seconds (rounded up, minimum 60s per Cloudflare KV limits).
func (s *Store) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	fullKey, err := s.resolveKey(key)
	if err != nil {
		return err
	}
	ctx, err = normalizeContext(ctx)
	if err != nil {
		return err
	}

	endpoint := s.valueEndpoint(fullKey)
	if ttl > 0 {
		secs := int(math.Ceil(ttl.Seconds()))
		if secs < MinExpirationTTLSeconds {
			secs = MinExpirationTTLSeconds
		}
		endpoint += "?expiration_ttl=" + strconv.Itoa(secs)
	}

	req, err := s.newRequest(ctx, http.MethodPut, endpoint, bytes.NewReader(value))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return s.redactError(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return s.redactError(err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return s.parseAPIError(http.MethodPut, endpoint, resp.StatusCode, body)
	}
	return s.checkEnvelopeSuccess(http.MethodPut, endpoint, resp.StatusCode, body)
}

// Delete removes key from the KV namespace. Deleting a missing key (404) is treated as a no-op.
func (s *Store) Delete(ctx context.Context, key string) error {
	fullKey, err := s.resolveKey(key)
	if err != nil {
		return err
	}
	ctx, err = normalizeContext(ctx)
	if err != nil {
		return err
	}

	endpoint := s.valueEndpoint(fullKey)
	req, err := s.newRequest(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return s.redactError(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return s.redactError(err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return s.parseAPIError(http.MethodDelete, endpoint, resp.StatusCode, body)
	}
	return s.checkEnvelopeSuccess(http.MethodDelete, endpoint, resp.StatusCode, body)
}

// Has reports whether key exists in the KV namespace.
func (s *Store) Has(ctx context.Context, key string) (bool, error) {
	_, err := s.Get(ctx, key)
	if errors.Is(err, cache.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

type listKeysResponse struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Result []struct {
		Name string `json:"name"`
	} `json:"result"`
	ResultInfo struct {
		Cursor string `json:"cursor"`
	} `json:"result_info"`
}

// Clear lists all keys (scoped by KeyPrefix when configured) and deletes them in bulk.
func (s *Store) Clear(ctx context.Context) error {
	ctx, err := normalizeContext(ctx)
	if err != nil {
		return err
	}

	var keys []string
	cursor := ""
	for {
		endpoint := s.keysEndpoint(cursor)
		req, err := s.newRequest(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}

		resp, err := s.httpClient.Do(req)
		if err != nil {
			return s.redactError(err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return s.redactError(readErr)
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return s.parseAPIError(http.MethodGet, endpoint, resp.StatusCode, body)
		}

		var listResp listKeysResponse
		if err := json.Unmarshal(body, &listResp); err != nil {
			return fmt.Errorf("cloudflare kv: failed to decode keys response: %w", s.redactError(err))
		}
		if !listResp.Success {
			return s.parseAPIError(http.MethodGet, endpoint, resp.StatusCode, body)
		}

		for _, item := range listResp.Result {
			keys = append(keys, item.Name)
		}

		if listResp.ResultInfo.Cursor == "" {
			break
		}
		cursor = listResp.ResultInfo.Cursor
	}

	if len(keys) == 0 {
		return nil
	}

	bulkEndpoint := s.bulkDeleteEndpoint()
	for start := 0; start < len(keys); start += maxBulkDeleteKeys {
		end := start + maxBulkDeleteKeys
		if end > len(keys) {
			end = len(keys)
		}

		payload, err := json.Marshal(keys[start:end])
		if err != nil {
			return fmt.Errorf("cloudflare kv: failed to encode bulk delete payload: %w", err)
		}

		req, err := s.newRequest(ctx, http.MethodPost, bulkEndpoint, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := s.httpClient.Do(req)
		if err != nil {
			return s.redactError(err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return s.redactError(readErr)
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return s.parseAPIError(http.MethodPost, bulkEndpoint, resp.StatusCode, body)
		}
		if err := s.checkEnvelopeSuccess(http.MethodPost, bulkEndpoint, resp.StatusCode, body); err != nil {
			return err
		}
	}

	return nil
}

func (s *Store) resolveKey(key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", cache.ErrInvalidKey
	}
	return s.keyPrefix + key, nil
}

func normalizeContext(ctx context.Context) (context.Context, error) {
	if ctx == nil {
		return context.Background(), nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return ctx, nil
}

func (s *Store) namespaceBasePath() string {
	return fmt.Sprintf(
		"%s/accounts/%s/storage/kv/namespaces/%s",
		s.baseURL,
		url.PathEscape(s.accountID),
		url.PathEscape(s.namespaceID),
	)
}

func (s *Store) valueEndpoint(fullKey string) string {
	return s.namespaceBasePath() + "/values/" + url.PathEscape(fullKey)
}

func (s *Store) keysEndpoint(cursor string) string {
	endpoint := s.namespaceBasePath() + "/keys"
	q := url.Values{}
	if s.keyPrefix != "" {
		q.Set("prefix", s.keyPrefix)
	}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	if encoded := q.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	return endpoint
}

func (s *Store) bulkDeleteEndpoint() string {
	return s.namespaceBasePath() + "/bulk/delete"
}

func (s *Store) newRequest(ctx context.Context, method, endpoint string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, s.redactError(err)
	}
	req.Header.Set("Authorization", "Bearer "+s.apiToken)
	return req, nil
}

type cfEnvelope struct {
	Success *bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
}

func (s *Store) checkEnvelopeSuccess(method, endpoint string, statusCode int, body []byte) error {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil
	}
	var env cfEnvelope
	if err := json.Unmarshal(trimmed, &env); err != nil {
		return nil
	}
	if env.Success != nil && !*env.Success {
		return s.parseAPIError(method, endpoint, statusCode, body)
	}
	return nil
}

func (s *Store) parseAPIError(method, endpoint string, statusCode int, body []byte) *APIError {
	apiErr := &APIError{
		StatusCode: statusCode,
		Method:     method,
		Endpoint:   s.redact(endpoint),
	}

	var env cfEnvelope
	if err := json.Unmarshal(bytes.TrimSpace(body), &env); err == nil && len(env.Errors) > 0 {
		msgs := make([]string, 0, len(env.Errors))
		codes := make([]int, 0, len(env.Errors))
		for _, e := range env.Errors {
			codes = append(codes, e.Code)
			if e.Message != "" {
				msgs = append(msgs, fmt.Sprintf("[%d] %s", e.Code, e.Message))
			}
		}
		apiErr.Codes = codes
		apiErr.Message = s.redact(strings.Join(msgs, "; "))
		return apiErr
	}

	msg := strings.TrimSpace(string(body))
	if msg != "" {
		apiErr.Message = s.redact(msg)
	}
	return apiErr
}

func (s *Store) redact(input string) string {
	if s.apiToken == "" || input == "" {
		return input
	}
	return strings.ReplaceAll(input, s.apiToken, redactedToken)
}

func (s *Store) redactError(err error) error {
	if err == nil {
		return nil
	}
	redacted := s.redact(err.Error())
	if redacted == err.Error() {
		return err
	}
	return errors.New(redacted)
}
