package brevo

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
	// defaultBaseURL is the default Brevo API v3 base URL.
	defaultBaseURL = "https://api.brevo.com/v3"
	// defaultTimeout is the default per-attempt request timeout.
	defaultTimeout = 30 * time.Second
	// defaultMaxResponseBytes is the default maximum response body size (10 MiB).
	defaultMaxResponseBytes int64 = 10 << 20
	// defaultUserAgentPrefix is prepended to [Version] for the default User-Agent.
	defaultUserAgentPrefix = "brevo-go/"
)

// config holds the mutable configuration assembled by [Option] functions before
// constructing a [Client].
type config struct {
	// baseURL is the explicitly configured base URL.
	baseURL *url.URL
	// httpClient is the optional caller-provided HTTP client to clone.
	httpClient *http.Client
	// auth is the optional request authenticator.
	auth Authenticator
	// partnerKey is the optional Brevo Master Account partner-key header value,
	// sent exclusively on /corporate/* endpoints.
	partnerKey Secret
	// timeout is the per-attempt timeout applied via context.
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

// Option configures a [Client] created by [NewClient] or [NewClientFromEnv].
type Option func(*config) error

// WithAPIKey configures the Brevo API v3 key sent in the "api-key" HTTP
// request header. The key is never sent to third-party origins on redirect.
func WithAPIKey(key Secret) Option {
	return func(c *config) error {
		if key.IsZero() {
			return errors.New("brevo: api key is empty")
		}
		c.auth = APIKeyHeader("api-key", key)
		return nil
	}
}

// WithPartnerKey configures the Brevo Master Account partner key sent in the
// "partner-key" HTTP request header exclusively on /corporate/* endpoints.
func WithPartnerKey(key Secret) Option {
	return func(c *config) error {
		if key.IsZero() {
			return errors.New("brevo: partner key is empty")
		}
		c.partnerKey = key
		return nil
	}
}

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
			return errors.New("brevo: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}
}

// WithAuth sets the [Authenticator] applied to every outgoing request attempt.
func WithAuth(auth Authenticator) Option {
	return func(c *config) error {
		if auth == nil {
			return errors.New("brevo: authenticator must not be nil")
		}
		c.auth = auth
		return nil
	}
}

// WithTimeout sets the per-attempt timeout covering request transmission and
// response body reading. For streaming file uploads and downloads, this
// duration acts as an idle timeout that resets on each chunk transferred.
func WithTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return errors.New("brevo: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithUserAgent overrides the default User-Agent header ("brevo-go/<Version>").
func WithUserAgent(ua string) Option {
	return func(c *config) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("brevo: invalid user agent")
		}
		c.userAgent = ua
		return nil
	}
}

// WithHeader adds a default header sent on every outgoing request. It rejects
// invalid header names or values as well as Authorization, api-key,
// partner-key, Host, and Content-Length.
func WithHeader(name, value string) Option {
	return func(c *config) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("brevo: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("brevo: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "authorization", "api-key", "partner-key", "host", "content-length":
			return fmt.Errorf("brevo: header %q cannot be set with WithHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}
}

// WithRetry configures the [RetryPolicy] used for transient failures on
// idempotent read-only requests and explicitly idempotent transactional email
// sends.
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
			return errors.New("brevo: logger must not be nil")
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
			return errors.New("brevo: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}
}

// parseAndValidateBaseURL parses rawURL and enforces the Brevo base URL rules:
// HTTPS required (HTTP permitted only on loopback), non-empty host, and no
// userinfo, query string, or fragment.
func parseAndValidateBaseURL(rawURL string) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("brevo: base url must not be empty")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		// The parse error quotes the URL, which may contain credentials.
		return nil, errors.New("brevo: base url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("brevo: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("brevo: base url must include a host")
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return nil, errors.New("brevo: insecure http base url is only allowed for loopback hosts")
	}
	if u.User != nil {
		return nil, errors.New("brevo: base url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(rawURL, "?") {
		return nil, errors.New("brevo: base url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("brevo: base url must not contain a fragment")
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
