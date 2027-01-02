// Package cloudflare provides a Cloudflare Workers KV implementation of
// workflow.StateStore and a REST client for Cloudflare Workflows instances,
// built exclusively on the Go standard library and github.com/promovaweb/go-sdk/workflow.
package cloudflare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the default Cloudflare REST API v4 base URL.
	DefaultBaseURL = "https://api.cloudflare.com/client/v4"
	// DefaultKeyPrefix is the default key prefix used by KVStateStore.
	DefaultKeyPrefix = "workflow"
	// DefaultHTTPTimeout is the default timeout for HTTP requests.
	DefaultHTTPTimeout = 30 * time.Second
)

var (
	// ErrMissingAccountID is returned when AccountID is empty.
	ErrMissingAccountID = errors.New("workflow/cloudflare: account ID is required")
	// ErrMissingNamespaceID is returned when NamespaceID is empty.
	ErrMissingNamespaceID = errors.New("workflow/cloudflare: namespace ID is required")
	// ErrMissingAPIToken is returned when APIToken is empty.
	ErrMissingAPIToken = errors.New("workflow/cloudflare: API token is required")
	// ErrInvalidID is returned when an execution report ID is empty or blank.
	ErrInvalidID = errors.New("workflow/cloudflare: execution ID is required")
	// ErrMissingWorkflowName is returned when workflowName is empty.
	ErrMissingWorkflowName = errors.New("workflow/cloudflare: workflow name is required")
	// ErrMissingInstanceID is returned when instanceID is empty.
	ErrMissingInstanceID = errors.New("workflow/cloudflare: instance ID is required")
	// ErrMissingEventType is returned when eventType is empty.
	ErrMissingEventType = errors.New("workflow/cloudflare: event type is required")
)

// APIError represents an error returned by the Cloudflare REST API.
// Any occurrence of APIToken is automatically redacted.
type APIError struct {
	StatusCode int
	Operation  string
	Code       int
	Message    string
	Body       string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Message != "" {
		if e.Code != 0 {
			return fmt.Sprintf("workflow/cloudflare: %s failed (status %d, code %d): %s", e.Operation, e.StatusCode, e.Code, e.Message)
		}
		return fmt.Sprintf("workflow/cloudflare: %s failed (status %d): %s", e.Operation, e.StatusCode, e.Message)
	}
	if e.Body != "" {
		return fmt.Sprintf("workflow/cloudflare: %s failed (status %d): %s", e.Operation, e.StatusCode, e.Body)
	}
	return fmt.Sprintf("workflow/cloudflare: %s failed (status %d)", e.Operation, e.StatusCode)
}

// Option customizes KVStateStore or WorkflowsClient behavior.
type Option func(*commonOptions)

type commonOptions struct {
	baseURL    string
	httpClient *http.Client
	keyPrefix  string
	hasPrefix  bool
}

// WithBaseURL overrides the Cloudflare API base URL (useful for tests or proxies).
func WithBaseURL(baseURL string) Option {
	return func(o *commonOptions) {
		o.baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	}
}

// WithHTTPClient sets a custom *http.Client for API calls.
func WithHTTPClient(client *http.Client) Option {
	return func(o *commonOptions) {
		if client != nil {
			o.httpClient = client
		}
	}
}

// WithKeyPrefix sets the KV key prefix used by KVStateStore.
func WithKeyPrefix(prefix string) Option {
	return func(o *commonOptions) {
		o.keyPrefix = strings.TrimSpace(prefix)
		o.hasPrefix = true
	}
}

type cfErrorItem struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type cfEnvelope struct {
	Success bool            `json:"success"`
	Errors  []cfErrorItem   `json:"errors"`
	Result  json.RawMessage `json:"result"`
}

func redactToken(s, token string) string {
	if token == "" || s == "" {
		return s
	}
	return strings.ReplaceAll(s, token, "[REDACTED]")
}

func redactError(err error, token string) error {
	if err == nil || token == "" {
		return err
	}
	msg := err.Error()
	redacted := redactToken(msg, token)
	if redacted == msg {
		return err
	}
	return errors.New(redacted)
}

func newAPIError(operation string, statusCode int, body []byte, token string) *APIError {
	rawBody := strings.TrimSpace(string(body))
	apiErr := &APIError{
		StatusCode: statusCode,
		Operation:  operation,
		Body:       redactToken(rawBody, token),
	}

	var env cfEnvelope
	if len(body) > 0 && json.Unmarshal(body, &env) == nil && len(env.Errors) > 0 {
		apiErr.Code = env.Errors[0].Code
		apiErr.Message = redactToken(env.Errors[0].Message, token)
	}
	return apiErr
}

func doRequest(
	ctx context.Context,
	client *http.Client,
	token string,
	method string,
	endpoint string,
	contentType string,
	body io.Reader,
) (int, []byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return 0, nil, redactError(err, token)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, redactError(err, token)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, redactError(err, token)
	}
	return resp.StatusCode, respBody, nil
}
