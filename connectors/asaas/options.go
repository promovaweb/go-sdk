package asaas

import (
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
	// defaultBaseURL is the default Asaas production API base URL.
	defaultBaseURL = "https://api.asaas.com/v3"
	// defaultTimeout is the default per-attempt request timeout.
	defaultTimeout = 30 * time.Second
	// defaultMaxResponseBytes is the default maximum response body size (10 MiB).
	defaultMaxResponseBytes int64 = 10 << 20
	// defaultUserAgentPrefix is prepended to [Version] for the default User-Agent.
	defaultUserAgentPrefix = "asaas-go/"
	// DefaultMaxConcurrentGETs is the documented Asaas limit of simultaneous
	// in-flight GET requests per account. Pass it to [WithMaxConcurrentGETs] to
	// enforce the ceiling on the client side.
	DefaultMaxConcurrentGETs = 50
)

// config holds the mutable configuration assembled by [Option] functions before
// constructing a [Client].
type config struct {
	// env is the selected API environment when baseURL is not explicitly set.
	env Environment
	// baseURL is the explicitly configured base URL, overriding env when non-nil.
	baseURL *url.URL
	// httpClient is the optional caller-provided HTTP client to clone.
	httpClient *http.Client
	// auth is the optional request authenticator.
	auth Authenticator
	// timeout is the per-attempt timeout applied via context.
	timeout time.Duration
	// userAgent is the User-Agent header sent on every request.
	userAgent string
	// headers are extra default headers sent on every request.
	headers http.Header
	// retry is the retry policy applied to transient failures on safe reads.
	retry RetryPolicy
	// logger is the optional structured logger for debug request logs.
	logger *slog.Logger
	// maxResponseBytes caps the number of bytes read from any response body.
	maxResponseBytes int64
	// maxConcurrentGETs limits simultaneous in-flight GET requests when > 0.
	maxConcurrentGETs int
	// now supplies the current time (used by tests).
	now func() time.Time
}

// Option configures a [Client] created by [NewClient] or [NewClientFromEnv].
type Option func(*config) error

// WithBaseURL overrides the API base URL. Only HTTPS URLs are accepted, except
// for loopback addresses (localhost, 127.0.0.0/8, ::1), where HTTP is allowed.
// Userinfo, query strings, and fragments are rejected.
func WithBaseURL(rawURL string) Option {
	return func(c *config) error {
		u, err := parseAndValidateBaseURL(rawURL)
		if err != nil {
			return err
		}
		c.baseURL = u
		return nil
	}
}

// WithHTTPClient sets the [*http.Client] used as the base for API requests.
// [NewClient] copies the struct so the caller's [*http.Client] is never mutated.
// The copy keeps Transport and Jar, but its Timeout and CheckRedirect are
// replaced: use [WithTimeout] to change the time limit.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *config) error {
		if hc == nil {
			return errors.New("asaas: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}
}

// WithAuth sets the [Authenticator] applied to every outgoing request attempt.
func WithAuth(auth Authenticator) Option {
	return func(c *config) error {
		if auth == nil {
			return errors.New("asaas: authenticator must not be nil")
		}
		c.auth = auth
		return nil
	}
}

// WithTimeout sets the per-attempt timeout covering request transmission and
// response body reading.
func WithTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return errors.New("asaas: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithUserAgent overrides the default User-Agent header ("asaas-go/<Version>").
// The Asaas API requires a User-Agent header on all accounts created since
// 2024-06-13.
func WithUserAgent(ua string) Option {
	return func(c *config) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("asaas: invalid user agent")
		}
		c.userAgent = ua
		return nil
	}
}

// WithApplicationName sets the User-Agent header to
// "<name> asaas-go/<Version>", identifying the caller's application as required
// by Asaas while preserving the SDK identifier.
func WithApplicationName(name string) Option {
	return func(c *config) error {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" || !isValidHeaderValue(trimmed) {
			return errors.New("asaas: invalid application name")
		}
		c.userAgent = trimmed + " " + defaultUserAgentPrefix + Version
		return nil
	}
}

// WithHeader adds a default header sent on every outgoing request. It rejects
// invalid header names or values as well as access_token, Authorization, Host,
// and Content-Length.
func WithHeader(name, value string) Option {
	return func(c *config) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("asaas: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("asaas: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "access_token", "authorization", "host", "content-length":
			return fmt.Errorf("asaas: header %q cannot be set with WithHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}
}

// WithRetry configures the [RetryPolicy] used for transient failures on safe
// read-only requests (GET, HEAD, OPTIONS). Non-idempotent requests (POST, PUT,
// PATCH, DELETE) are never retried automatically.
func WithRetry(policy RetryPolicy) Option {
	return func(c *config) error {
		if err := policy.validate(); err != nil {
			return err
		}
		c.retry = policy
		return nil
	}
}

// WithLogger configures an [*slog.Logger] that receives Debug-level request
// summaries without headers, bodies, or query strings.
func WithLogger(logger *slog.Logger) Option {
	return func(c *config) error {
		if logger == nil {
			return errors.New("asaas: logger must not be nil")
		}
		c.logger = logger
		return nil
	}
}

// WithMaxResponseBytes sets the maximum number of bytes read from an HTTP
// response body before returning [ErrResponseTooLarge].
func WithMaxResponseBytes(n int64) Option {
	return func(c *config) error {
		if n <= 0 {
			return errors.New("asaas: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}
}

// WithMaxConcurrentGETs limits how many GET requests this [Client] may keep in
// flight simultaneously. Asaas enforces a ceiling of 50 concurrent GET requests
// per account ([DefaultMaxConcurrentGETs]). Pass a positive limit to enable
// client-side throttling; when not set, no client-side concurrency cap is
// applied.
func WithMaxConcurrentGETs(limit int) Option {
	return func(c *config) error {
		if limit <= 0 {
			return errors.New("asaas: max concurrent GETs must be positive")
		}
		c.maxConcurrentGETs = limit
		return nil
	}
}

// parseAndValidateBaseURL parses rawURL and enforces the Asaas base URL rules:
// HTTPS required (HTTP permitted only on loopback), non-empty host, and no
// userinfo, query string, or fragment.
func parseAndValidateBaseURL(rawURL string) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("asaas: base url must not be empty")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		// The parse error quotes the URL, which may contain credentials.
		return nil, errors.New("asaas: base url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("asaas: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("asaas: base url must include a host")
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return nil, errors.New("asaas: insecure http base url is only allowed for loopback hosts")
	}
	if u.User != nil {
		return nil, errors.New("asaas: base url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(rawURL, "?") {
		return nil, errors.New("asaas: base url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("asaas: base url must not contain a fragment")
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
		c := name[i]
		if !isTokenChar(c) {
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
