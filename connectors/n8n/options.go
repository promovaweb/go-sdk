package n8n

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
	// defaultTimeout is the default per-attempt request timeout.
	defaultTimeout = 30 * time.Second
	// defaultMaxResponseBytes is the default maximum response body size (10 MiB).
	defaultMaxResponseBytes int64 = 10 << 20
	// defaultUserAgentPrefix is prepended to [Version] for the default User-Agent.
	defaultUserAgentPrefix = "n8n-sdk-go/"
	// defaultWebhookPath is the default n8n production webhook URL prefix.
	defaultWebhookPath = "webhook"
	// defaultWebhookTestPath is the default n8n test webhook URL prefix.
	defaultWebhookTestPath = "webhook-test"
	// defaultWebhookWaitingPath is the default n8n waiting webhook URL prefix.
	defaultWebhookWaitingPath = "webhook-waiting"
)

// config holds the mutable configuration assembled by [Option] functions before
// constructing a [Client].
type config struct {
	// rawBaseURL is the unparsed instance URL supplied via [WithBaseURL].
	rawBaseURL string
	// rawWebhookBaseURL is the optional separate webhook base URL.
	rawWebhookBaseURL string
	// allowInsecureHTTP permits plain http:// URLs for non-loopback hosts.
	allowInsecureHTTP bool
	// webhookPath is the path prefix for production webhooks.
	webhookPath string
	// webhookTestPath is the path prefix for test webhooks.
	webhookTestPath string
	// webhookWaitingPath is the path prefix for waiting webhooks.
	webhookWaitingPath string
	// httpClient is the optional caller-provided HTTP client to clone.
	httpClient *http.Client
	// auth is the optional Public API request authenticator.
	auth Authenticator
	// timeout is the per-attempt timeout applied via context.
	timeout time.Duration
	// userAgent is the User-Agent header sent on every request.
	userAgent string
	// headers are extra default headers sent on every Public API request.
	headers http.Header
	// retry is the retry policy applied to transient Public API failures.
	retry RetryPolicy
	// logger is the optional structured logger for debug request logs.
	logger *slog.Logger
	// maxResponseBytes caps the number of bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time (used by tests).
	now func() time.Time
}

// Option configures a [Client] created by [NewClient] or [NewClientFromEnv].
type Option func(*config) error

// WithBaseURL sets the base URL of the n8n instance (for example,
// "https://n8n.example.com" or "https://ops.example.com/n8n"). Any custom
// subpath is preserved, and a trailing "/api/v1" suffix is stripped
// automatically so Public API calls target "<instance>/api/v1/..." while
// webhooks target "<instance>/webhook/...".
//
// Only HTTPS URLs are accepted by default, except for loopback addresses
// (localhost, 127.0.0.0/8, ::1). Pass [WithAllowInsecureHTTP] for internal
// network instances reachable only over plain HTTP. Userinfo, query strings,
// and fragments are rejected.
func WithBaseURL(rawURL string) Option {
	return func(c *config) error {
		if strings.TrimSpace(rawURL) == "" {
			return errors.New("n8n: base url must not be empty")
		}
		c.rawBaseURL = strings.TrimSpace(rawURL)
		return nil
	}
}

// WithWebhookBaseURL sets a separate base URL for webhook calls (for example,
// when an n8n deployment exposes WEBHOOK_URL on a dedicated host). It obeys
// the same HTTPS, loopback, and [WithAllowInsecureHTTP] rules as [WithBaseURL].
func WithWebhookBaseURL(rawURL string) Option {
	return func(c *config) error {
		if strings.TrimSpace(rawURL) == "" {
			return errors.New("n8n: webhook base url must not be empty")
		}
		c.rawWebhookBaseURL = strings.TrimSpace(rawURL)
		return nil
	}
}

// WithAllowInsecureHTTP permits plain http:// URLs for non-loopback hosts in
// [WithBaseURL] and [WithWebhookBaseURL]. Use this only for self-hosted n8n
// instances reachable over a private or internal network.
func WithAllowInsecureHTTP() Option {
	return func(c *config) error {
		c.allowInsecureHTTP = true
		return nil
	}
}

// WithWebhookPath overrides the path prefix for production webhooks (matching
// N8N_ENDPOINT_WEBHOOK, default "webhook").
func WithWebhookPath(path string) Option {
	return func(c *config) error {
		cleaned, err := normalizePrefixPath(path, "webhook path")
		if err != nil {
			return err
		}
		c.webhookPath = cleaned
		return nil
	}
}

// WithWebhookTestPath overrides the path prefix for test webhooks (matching
// N8N_ENDPOINT_WEBHOOK_TEST, default "webhook-test").
func WithWebhookTestPath(path string) Option {
	return func(c *config) error {
		cleaned, err := normalizePrefixPath(path, "webhook test path")
		if err != nil {
			return err
		}
		c.webhookTestPath = cleaned
		return nil
	}
}

// WithWebhookWaitingPath overrides the path prefix for waiting webhooks
// (matching N8N_ENDPOINT_WEBHOOK_WAIT, default "webhook-waiting").
func WithWebhookWaitingPath(path string) Option {
	return func(c *config) error {
		cleaned, err := normalizePrefixPath(path, "webhook waiting path")
		if err != nil {
			return err
		}
		c.webhookWaitingPath = cleaned
		return nil
	}
}

// WithAPIKey configures Public API authentication using the X-N8N-API-KEY
// header. This key is sent only to Public API endpoints and never to webhooks.
func WithAPIKey(key Secret) Option {
	return func(c *config) error {
		if key.IsZero() {
			return errors.New("n8n: api key must not be empty")
		}
		c.auth = APIKeyAuth(key)
		return nil
	}
}

// WithBearerToken configures Public API authentication using an Authorization
// Bearer JWT token. This token is sent only to Public API endpoints and never
// to webhooks.
func WithBearerToken(token Secret) Option {
	return func(c *config) error {
		if token.IsZero() {
			return errors.New("n8n: bearer token must not be empty")
		}
		c.auth = BearerAuth(token)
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
			return errors.New("n8n: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}
}

// WithAuth sets the [Authenticator] applied to every outgoing Public API
// request attempt. It is never applied to webhook calls.
func WithAuth(auth Authenticator) Option {
	return func(c *config) error {
		if auth == nil {
			return errors.New("n8n: authenticator must not be nil")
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
			return errors.New("n8n: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithUserAgent overrides the default User-Agent header ("n8n-sdk-go/<Version>").
func WithUserAgent(ua string) Option {
	return func(c *config) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("n8n: invalid user agent")
		}
		c.userAgent = ua
		return nil
	}
}

// WithHeader adds a default header sent on every outgoing Public API request.
// It rejects invalid header names or values as well as Authorization,
// X-N8N-API-KEY, Host, and Content-Length.
func WithHeader(name, value string) Option {
	return func(c *config) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("n8n: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("n8n: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "authorization", "host", "content-length", "x-n8n-api-key":
			return fmt.Errorf("n8n: header %q cannot be set with WithHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}
}

// WithRetry configures the [RetryPolicy] used for transient Public API failures.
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
			return errors.New("n8n: logger must not be nil")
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
			return errors.New("n8n: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}
}

// parseAndValidateBaseURL parses rawURL and enforces the n8n URL rules:
// HTTPS required (HTTP permitted on loopback or when allowInsecureHTTP is true),
// non-empty host, and no userinfo, query string, or fragment.
func parseAndValidateBaseURL(rawURL string, allowInsecureHTTP bool) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("n8n: base url must not be empty")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		// The parse error quotes the URL, which may contain credentials.
		return nil, errors.New("n8n: base url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("n8n: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("n8n: base url must include a host")
	}
	if scheme == "http" && !allowInsecureHTTP && !isLoopbackHost(host) {
		return nil, errors.New("n8n: insecure http base url requires loopback host or WithAllowInsecureHTTP")
	}
	if u.User != nil {
		return nil, errors.New("n8n: base url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(rawURL, "?") {
		return nil, errors.New("n8n: base url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("n8n: base url must not contain a fragment")
	}
	u.Scheme = scheme
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = strings.TrimRight(u.RawPath, "/")
	return u, nil
}

// stripAPIV1Suffix removes a trailing "/api/v1" segment from u if the caller
// passed the Public API root instead of the instance root, preserving any
// preceding reverse-proxy subpath (such as "/n8n").
func stripAPIV1Suffix(u *url.URL) *url.URL {
	out := *u
	p := strings.TrimRight(out.Path, "/")
	if strings.HasSuffix(strings.ToLower(p), "/api/v1") {
		out.Path = p[:len(p)-len("/api/v1")]
		out.RawPath = ""
	}
	return &out
}

// appendPathPrefix returns a copy of base with extra path segments appended.
func appendPathPrefix(base *url.URL, suffix string) *url.URL {
	out := *base
	p := strings.TrimRight(out.Path, "/")
	out.Path = p + suffix
	out.RawPath = ""
	return &out
}

// normalizePrefixPath validates and trims a webhook path prefix such as
// "webhook" or "custom/webhook".
func normalizePrefixPath(raw, label string) (string, error) {
	trimmed := strings.Trim(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return "", fmt.Errorf("n8n: %s must not be empty", label)
	}
	if strings.ContainsAny(trimmed, "?#\\") {
		return "", fmt.Errorf("n8n: %s contains invalid characters", label)
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if err := validatePathSegment(seg); err != nil {
			return "", fmt.Errorf("n8n: %s contains invalid segment %q", label, seg)
		}
	}
	return trimmed, nil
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
