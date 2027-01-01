package supabase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Default client configuration values.
const (
	// defaultManagementBaseURL is the official Supabase Management API base URL.
	defaultManagementBaseURL = "https://api.supabase.com"
	// defaultTimeout is the default per-attempt request timeout.
	defaultTimeout = 30 * time.Second
	// defaultMaxResponseBytes is the default maximum response body size (10 MiB).
	defaultMaxResponseBytes int64 = 10 << 20
	// defaultUserAgentPrefix is prepended to [Version] for the default User-Agent.
	defaultUserAgentPrefix = "supabase-sdk-go/"
)

// clientConfig holds the mutable configuration assembled by option functions
// before constructing a [transport].
type clientConfig struct {
	// baseURL is the explicitly configured base URL.
	baseURL *url.URL
	// httpClient is the optional caller-provided HTTP client to clone.
	httpClient *http.Client
	// auth is the request authenticator (Management PAT/OAuth or Project API key).
	auth Authenticator
	// apiKey is the project API key (sb_secret_, sb_publishable_, or legacy key)
	// used only by [QueuesClient] and [FunctionsClient].
	apiKey Secret
	// userToken is an optional user JWT sent in Authorization: Bearer by
	// [QueuesClient] and [FunctionsClient].
	userToken Secret
	// timeout is the per-attempt timeout (or streaming idle timeout) applied via context.
	timeout time.Duration
	// userAgent is the User-Agent header sent on every request.
	userAgent string
	// headers are extra default headers sent on every request.
	headers http.Header
	// retry is the retry policy applied to transient failures.
	retry RetryPolicy
	// logger is the optional structured logger for debug request logs.
	logger *slog.Logger
	// maxResponseBytes caps the number of bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time (used by tests).
	now func() time.Time
}

// ManagementOption configures a [ManagementClient] created by
// [NewManagementClient] or [NewManagementClientFromEnv].
type ManagementOption interface {
	// applyManagement applies the option to cfg.
	applyManagement(cfg *clientConfig) error
}

// ProjectOption configures a [QueuesClient] or [FunctionsClient] created by
// [NewQueuesClient], [NewQueuesClientFromEnv], [NewFunctionsClient], or
// [NewFunctionsClientFromEnv].
type ProjectOption interface {
	// applyProject applies the option to cfg.
	applyProject(cfg *clientConfig) error
}

// CommonOption is an option valid for [ManagementClient], [QueuesClient], and
// [FunctionsClient]. It implements both [ManagementOption] and [ProjectOption].
type CommonOption struct {
	// fn mutates cfg when applied.
	fn func(*clientConfig) error
}

// applyManagement applies o to a ManagementClient configuration.
func (o CommonOption) applyManagement(cfg *clientConfig) error { return o.fn(cfg) }

// applyProject applies o to a QueuesClient or FunctionsClient configuration.
func (o CommonOption) applyProject(cfg *clientConfig) error { return o.fn(cfg) }

// managementOptionFunc adapts a function to [ManagementOption].
type managementOptionFunc func(*clientConfig) error

// applyManagement calls f(cfg).
func (f managementOptionFunc) applyManagement(cfg *clientConfig) error { return f(cfg) }

// projectOptionFunc adapts a function to [ProjectOption].
type projectOptionFunc func(*clientConfig) error

// applyProject calls f(cfg).
func (f projectOptionFunc) applyProject(cfg *clientConfig) error { return f(cfg) }

// WithAccessToken configures a [ManagementClient] to authenticate with a
// Supabase Personal Access Token (PAT, typically prefixed with sbp_) or an
// OAuth 2.0 access token sent in the Authorization: Bearer header.
//
// Project API keys (sb_secret_, sb_publishable_) are rejected to prevent
// credential mix-ups between the Management API and project Data APIs.
func WithAccessToken(token Secret) ManagementOption {
	return managementOptionFunc(func(c *clientConfig) error {
		raw := strings.TrimSpace(token.Reveal())
		if raw == "" {
			return errors.New("supabase: access token must not be empty")
		}
		if strings.HasPrefix(raw, "sb_secret_") || strings.HasPrefix(raw, "sb_publishable_") {
			return errors.New("supabase: project API key cannot be used as a management access token")
		}
		c.auth = BearerAuth(NewSecret(raw))
		return nil
	})
}

// WithAuth configures a [ManagementClient] with a custom [Authenticator]
// (for example, [TokenAuth] wrapping an OAuth 2.0 [TokenSource]).
func WithAuth(auth Authenticator) ManagementOption {
	return managementOptionFunc(func(c *clientConfig) error {
		if auth == nil {
			return errors.New("supabase: authenticator must not be nil")
		}
		c.auth = auth
		return nil
	})
}

// WithProjectURL sets the Supabase project base URL for [QueuesClient] or
// [FunctionsClient] (for example, "https://<ref>.supabase.co", a self-hosted
// HTTPS URL, or "http://127.0.0.1:54321" for local development).
func WithProjectURL(rawURL string) ProjectOption {
	return projectOptionFunc(func(c *clientConfig) error {
		u, err := parseAndValidateBaseURL(rawURL)
		if err != nil {
			return err
		}
		c.baseURL = u
		return nil
	})
}

// WithAPIKey configures a [QueuesClient] or [FunctionsClient] with a Supabase
// project API key (sb_secret_..., sb_publishable_..., or a legacy project key).
// The key is sent exclusively in the "apikey" header and never in
// "Authorization", matching the modern Supabase API key contract.
//
// Account Personal Access Tokens (sbp_...) are rejected to prevent leaking
// Management API credentials to project endpoints.
func WithAPIKey(key Secret) ProjectOption {
	return projectOptionFunc(func(c *clientConfig) error {
		raw := strings.TrimSpace(key.Reveal())
		if raw == "" {
			return errors.New("supabase: api key must not be empty")
		}
		if strings.HasPrefix(raw, "sbp_") {
			return errors.New("supabase: management personal access token cannot be used as a project API key")
		}
		c.apiKey = NewSecret(raw)
		return nil
	})
}

// WithUserToken configures a [QueuesClient] or [FunctionsClient] with a
// Supabase Auth user JWT sent in the "Authorization: Bearer" header for
// Row Level Security (RLS) evaluation. New-format project keys (sb_secret_ and
// sb_publishable_) and Management PATs (sbp_) are rejected here; pass project
// keys via [WithAPIKey].
func WithUserToken(jwt Secret) ProjectOption {
	return projectOptionFunc(func(c *clientConfig) error {
		raw := strings.TrimSpace(jwt.Reveal())
		if raw == "" {
			return errors.New("supabase: user token must not be empty")
		}
		if strings.HasPrefix(raw, "sb_secret_") || strings.HasPrefix(raw, "sb_publishable_") || strings.HasPrefix(raw, "sbp_") {
			return errors.New("supabase: user token must be a user JWT, not an API key or management token")
		}
		c.userToken = NewSecret(raw)
		return nil
	})
}

// projectAuth attaches the project API key in the "apikey" header and, when
// configured, the user JWT in "Authorization: Bearer".
type projectAuth struct {
	// apiKey is sent only in the apikey header.
	apiKey Secret
	// userToken, when non-zero, is sent in Authorization: Bearer.
	userToken Secret
}

// Authenticate attaches apikey and optional Authorization headers to req.
func (a projectAuth) Authenticate(_ context.Context, req *http.Request) error {
	if a.apiKey.IsZero() {
		return errors.New("supabase: project api key is empty")
	}
	req.Header.Set("apikey", a.apiKey.Reveal())
	if !a.userToken.IsZero() {
		req.Header.Set("Authorization", "Bearer "+a.userToken.Reveal())
	}
	return nil
}

// WithBaseURL overrides the API base URL. Only HTTPS URLs are accepted, except
// for loopback addresses (localhost, 127.0.0.0/8, ::1), where HTTP is allowed.
// Userinfo, query strings, and fragments are rejected.
func WithBaseURL(rawURL string) CommonOption {
	return CommonOption{fn: func(c *clientConfig) error {
		u, err := parseAndValidateBaseURL(rawURL)
		if err != nil {
			return err
		}
		c.baseURL = u
		return nil
	}}
}

// WithHTTPClient sets the [*http.Client] used as the base for API requests.
// The client copies the struct so the caller's [*http.Client] is never mutated.
// The copy keeps Transport and Jar, but its Timeout and CheckRedirect are
// replaced: use [WithTimeout] to change the time limit.
func WithHTTPClient(hc *http.Client) CommonOption {
	return CommonOption{fn: func(c *clientConfig) error {
		if hc == nil {
			return errors.New("supabase: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}}
}

// WithTimeout sets the per-attempt timeout covering request transmission and
// response body reading (or inactivity timeout for streaming operations).
func WithTimeout(d time.Duration) CommonOption {
	return CommonOption{fn: func(c *clientConfig) error {
		if d <= 0 {
			return errors.New("supabase: timeout must be positive")
		}
		c.timeout = d
		return nil
	}}
}

// WithUserAgent overrides the default User-Agent header ("supabase-sdk-go/<Version>").
func WithUserAgent(ua string) CommonOption {
	return CommonOption{fn: func(c *clientConfig) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("supabase: invalid user agent")
		}
		c.userAgent = ua
		return nil
	}}
}

// WithHeader adds a default header sent on every outgoing request. It rejects
// invalid header names or values as well as Authorization, apikey, Host, and
// Content-Length.
func WithHeader(name, value string) CommonOption {
	return CommonOption{fn: func(c *clientConfig) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("supabase: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("supabase: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "authorization", "apikey", "host", "content-length":
			return fmt.Errorf("supabase: header %q cannot be set with WithHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}}
}

// WithRetry configures the [RetryPolicy] used for transient failures on
// idempotent read requests.
func WithRetry(policy RetryPolicy) CommonOption {
	return CommonOption{fn: func(c *clientConfig) error {
		if err := policy.validate(); err != nil {
			return err
		}
		c.retry = policy
		return nil
	}}
}

// WithLogger configures an [*slog.Logger] that receives Debug-level request
// summaries without headers, bodies, SQL statements, or query strings.
func WithLogger(logger *slog.Logger) CommonOption {
	return CommonOption{fn: func(c *clientConfig) error {
		if logger == nil {
			return errors.New("supabase: logger must not be nil")
		}
		c.logger = logger
		return nil
	}}
}

// WithMaxResponseBytes sets the maximum number of bytes read from an HTTP
// response body before returning [ErrResponseTooLarge].
func WithMaxResponseBytes(n int64) CommonOption {
	return CommonOption{fn: func(c *clientConfig) error {
		if n <= 0 {
			return errors.New("supabase: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}}
}

// parseAndValidateBaseURL parses rawURL and enforces the Supabase base URL rules:
// HTTPS required (HTTP permitted only on loopback), non-empty host, and no
// userinfo, query string, or fragment.
func parseAndValidateBaseURL(rawURL string) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("supabase: base url must not be empty")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		// The parse error quotes the URL, which may contain credentials.
		return nil, errors.New("supabase: base url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("supabase: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("supabase: base url must include a host")
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return nil, errors.New("supabase: insecure http base url is only allowed for loopback hosts")
	}
	if u.User != nil {
		return nil, errors.New("supabase: base url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(rawURL, "?") {
		return nil, errors.New("supabase: base url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("supabase: base url must not contain a fragment")
	}
	u.Scheme = scheme
	return u, nil
}

// isLoopbackHost reports whether host is localhost or a loopback IP address
// (127.0.0.0/8 or ::1).
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// isValidHeaderName reports whether name is a non-empty RFC 7230 HTTP token.
func isValidHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		if !isTokenChar(name[i]) {
			return false
		}
	}
	return true
}

// isTokenChar reports whether c is a valid RFC 7230 tchar byte.
func isTokenChar(c byte) bool {
	if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
		return true
	}
	switch c {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	default:
		return false
	}
}

// isValidHeaderValue reports whether value contains only printable ASCII
// characters or horizontal tabs, rejecting CR, LF, and control bytes.
func isValidHeaderValue(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c == '\t' {
			continue
		}
		if c < 0x20 || c == 0x7f {
			return false
		}
	}
	return true
}
