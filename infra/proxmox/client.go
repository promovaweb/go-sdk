package proxmox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultHTTPTimeout  = 30 * time.Second
	defaultPollInterval = 500 * time.Millisecond
	maxErrorBodyBytes   = 64 << 10 // 64 KiB cap for diagnostic error payloads
	apiPrefix           = "/api2/json"
)

// Client is a thread-safe REST API client for Proxmox VE (`/api2/json`).
type Client struct {
	apiBaseURL   string
	tokenID      string
	tokenSecret  string
	authHeader   string
	httpClient   *http.Client
	pollInterval time.Duration
	logger       func(msg string)
}

// NewClient validates cfg and creates a ready-to-use Proxmox VE REST [Client].
func NewClient(cfg Config) (*Client, error) {
	rawBase := strings.TrimSpace(cfg.BaseURL)
	if rawBase == "" {
		return nil, fmt.Errorf("%w: BaseURL is required", ErrInvalidConfig)
	}
	parsed, err := url.Parse(rawBase)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return nil, fmt.Errorf("%w: BaseURL must be an absolute http(s) URL", ErrInvalidConfig)
	}
	if parsed.User != nil {
		return nil, fmt.Errorf("%w: BaseURL must not embed user credentials", ErrInvalidConfig)
	}

	tokenID := strings.TrimSpace(cfg.TokenID)
	if tokenID == "" || !strings.Contains(tokenID, "!") || !strings.Contains(tokenID, "@") {
		return nil, fmt.Errorf("%w: TokenID must have format <user>@<realm>!<tokenid>", ErrInvalidConfig)
	}
	if strings.ContainsAny(tokenID, " \t\r\n=") {
		return nil, fmt.Errorf("%w: TokenID contains invalid characters", ErrInvalidConfig)
	}

	tokenSecret := strings.TrimSpace(cfg.TokenSecret)
	if tokenSecret == "" {
		return nil, fmt.Errorf("%w: TokenSecret is required", ErrInvalidConfig)
	}
	if strings.ContainsAny(tokenSecret, " \t\r\n") {
		return nil, fmt.Errorf("%w: TokenSecret contains whitespace or control characters", ErrInvalidConfig)
	}

	cleanPath := strings.TrimRight(parsed.Path, "/")
	if !strings.HasSuffix(cleanPath, apiPrefix) {
		cleanPath += apiPrefix
	}
	parsed.Path = cleanPath
	parsed.RawQuery = ""
	parsed.Fragment = ""

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		var transport *http.Transport
		if baseTransport, ok := http.DefaultTransport.(*http.Transport); ok {
			transport = baseTransport.Clone()
		} else {
			transport = &http.Transport{}
		}
		if cfg.TLSConfig != nil {
			transport.TLSClientConfig = cfg.TLSConfig.Clone()
		}
		httpClient = &http.Client{
			Timeout:   defaultHTTPTimeout,
			Transport: transport,
		}
	}

	pollInterval := cfg.PollInterval
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}

	authHeader := "PVEAPIToken=" + tokenID + "=" + tokenSecret

	return &Client{
		apiBaseURL:   parsed.String(),
		tokenID:      tokenID,
		tokenSecret:  tokenSecret,
		authHeader:   authHeader,
		httpClient:   httpClient,
		pollInterval: pollInterval,
		logger:       cfg.Logger,
	}, nil
}

// String returns a safe diagnostic summary of Client without exposing TokenSecret.
func (c *Client) String() string {
	if c == nil {
		return "<nil>"
	}
	return fmt.Sprintf("proxmox.Client{BaseURL:%q, TokenID:%q, TokenSecret:\"[REDACTED]\"}", c.apiBaseURL, c.tokenID)
}

// Redact scrubs the client's TokenSecret (raw and URL-encoded forms) from s.
func (c *Client) Redact(s string) string {
	if c == nil || s == "" || c.tokenSecret == "" {
		return s
	}
	out := strings.ReplaceAll(s, c.tokenSecret, "[REDACTED]")
	if esc := url.QueryEscape(c.tokenSecret); esc != "" && esc != c.tokenSecret {
		out = strings.ReplaceAll(out, esc, "[REDACTED]")
	}
	if pathEsc := url.PathEscape(c.tokenSecret); pathEsc != "" && pathEsc != c.tokenSecret {
		out = strings.ReplaceAll(out, pathEsc, "[REDACTED]")
	}
	return out
}

func (c *Client) logf(format string, args ...any) {
	if c == nil || c.logger == nil {
		return
	}
	c.logger(c.Redact(fmt.Sprintf(format, args...)))
}

type redactedError struct {
	msg   string
	cause error
}

func (e *redactedError) Error() string { return e.msg }

func (e *redactedError) Unwrap() error { return e.cause }

func (c *Client) sanitizeTransportError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	raw := err.Error()
	safe := c.Redact(raw)
	if safe == raw {
		return err
	}
	// Do not wrap the unredacted err if its Error() contained the secret; preserve only timeout/net semantics via message.
	return &redactedError{msg: safe}
}

// validateSegment ensures a dynamic URL path segment (node, storage, snapname) is non-empty and free of path traversal.
func validateSegment(kind, val string) error {
	if val == "" {
		return fmt.Errorf("%w: %s must not be empty", ErrInvalidIdentifier, kind)
	}
	if val == "." || val == ".." || strings.Contains(val, "..") {
		return fmt.Errorf("%w: %s %q contains path traversal", ErrInvalidIdentifier, kind, val)
	}
	for i := 0; i < len(val); i++ {
		ch := val[i]
		isAlphaNum := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
		isAllowedPunct := ch == '-' || ch == '_' || ch == '.'
		if !isAlphaNum && !isAllowedPunct {
			return fmt.Errorf("%w: %s %q contains disallowed character %q", ErrInvalidIdentifier, kind, val, ch)
		}
	}
	return nil
}

// validateUPID ensures a Proxmox UPID is non-empty and cannot escape its URL path segment before escaping.
func validateUPID(upid string) error {
	if strings.TrimSpace(upid) == "" {
		return fmt.Errorf("%w: upid must not be empty", ErrInvalidUPID)
	}
	if upid == "." || upid == ".." || strings.Contains(upid, "/") || strings.Contains(upid, "\\") || strings.Contains(upid, "..") {
		return fmt.Errorf("%w: upid contains unsafe path characters", ErrInvalidUPID)
	}
	for i := 0; i < len(upid); i++ {
		if upid[i] < 0x20 || upid[i] == 0x7f {
			return fmt.Errorf("%w: upid contains control characters", ErrInvalidUPID)
		}
	}
	return nil
}

func validateVMID(vmid int) error {
	if vmid < 1 {
		return fmt.Errorf("%w: vmid must be >= 1, got %d", ErrInvalidVMID, vmid)
	}
	return nil
}

type apiEnvelope struct {
	Data    json.RawMessage   `json:"data"`
	Message string            `json:"message,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
}

func (c *Client) doJSON(ctx context.Context, method, relPath string, query url.Values, form url.Values, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if !strings.HasPrefix(relPath, "/") {
		relPath = "/" + relPath
	}

	fullURL := c.apiBaseURL + relPath
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var bodyReader io.Reader
	if len(form) > 0 {
		bodyReader = strings.NewReader(form.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return c.sanitizeTransportError(err)
	}

	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Accept", "application/json")
	if len(form) > 0 {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	c.logf("proxmox request: %s %s", method, relPath)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		safeErr := c.sanitizeTransportError(err)
		c.logf("proxmox transport error: %s %s: %v", method, relPath, safeErr)
		return safeErr
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := c.parseAPIError(method, relPath, resp)
		c.logf("proxmox api error: %v", apiErr)
		return apiErr
	}

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.sanitizeTransportError(err)
	}

	c.logf("proxmox response: %s %s -> %d", method, relPath, resp.StatusCode)

	if out == nil || len(strings.TrimSpace(string(rawBody))) == 0 {
		return nil
	}

	var env apiEnvelope
	if err := json.Unmarshal(rawBody, &env); err != nil {
		return fmt.Errorf("proxmox: decode %s %s envelope: %s", method, relPath, c.Redact(err.Error()))
	}

	if len(env.Data) == 0 || string(env.Data) == "null" {
		return nil
	}

	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("proxmox: decode %s %s data: %s", method, relPath, c.Redact(err.Error()))
	}
	return nil
}

func (c *Client) parseAPIError(method, relPath string, resp *http.Response) *APIError {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	trimmed := strings.TrimSpace(string(raw))

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		Status:     c.Redact(strings.TrimSpace(resp.Status)),
		Method:     method,
		Path:       c.Redact(relPath),
	}

	if trimmed != "" {
		var env struct {
			Message string            `json:"message"`
			Errors  map[string]string `json:"errors"`
			Data    any               `json:"data"`
		}
		if json.Unmarshal(raw, &env) == nil && (env.Message != "" || len(env.Errors) > 0) {
			apiErr.Message = c.Redact(strings.TrimSpace(env.Message))
			if len(env.Errors) > 0 {
				apiErr.Errors = make(map[string]string, len(env.Errors))
				for k, v := range env.Errors {
					apiErr.Errors[c.Redact(k)] = c.Redact(v)
				}
			}
		}
		apiErr.Body = c.Redact(trimmed)
	}
	if apiErr.Message == "" && apiErr.Body == "" {
		apiErr.Message = c.Redact(http.StatusText(resp.StatusCode))
	}
	return apiErr
}
