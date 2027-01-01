package mautic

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
	defaultUserAgentPrefix = "mautic-sdk-go/"
)

// ErrMissingBaseURL is returned by [NewClient] and [NewClientFromEnv] when no
// Mautic instance base URL is provided via [WithBaseURL] or MAUTIC_BASE_URL.
var ErrMissingBaseURL = errors.New("mautic: base url is required")

// config holds the mutable configuration assembled by [Option] functions before
// constructing a [Client].
type config struct {
	// rawBaseURL stores the raw base URL string passed via WithBaseURL so
	// allowInsecureHTTP can be evaluated regardless of option order.
	rawBaseURL string
	// hasBaseURL reports whether WithBaseURL was called.
	hasBaseURL bool
	// allowInsecureHTTP permits http:// URLs on non-loopback hosts.
	allowInsecureHTTP bool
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

// WithBaseURL sets the Mautic instance base URL (for example,
// "https://mautic.example.com" or "https://example.com/mautic"). A trailing
// slash or trailing "/api" segment is normalized automatically. Only HTTPS URLs
// are accepted unless the host is loopback (localhost, 127.0.0.0/8, ::1) or
// [WithAllowInsecureHTTP] is enabled. Userinfo, query strings, and fragments
// are rejected.
func WithBaseURL(rawURL string) Option {
	return func(c *config) error {
		c.rawBaseURL = rawURL
		c.hasBaseURL = true
		return nil
	}
}

// WithAllowInsecureHTTP allows plain HTTP base URLs on non-loopback hosts
// (for example, private internal networks). By default only HTTPS and loopback
// HTTP are permitted.
func WithAllowInsecureHTTP() Option {
	return func(c *config) error {
		c.allowInsecureHTTP = true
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
			return errors.New("mautic: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}
}

// WithAuth sets the [Authenticator] applied to every outgoing request attempt.
func WithAuth(auth Authenticator) Option {
	return func(c *config) error {
		if auth == nil {
			return errors.New("mautic: authenticator must not be nil")
		}
		c.auth = auth
		return nil
	}
}

// WithTimeout sets the per-attempt timeout covering request transmission and
// response body reading. For streaming uploads and downloads, it also acts as
// the default idle timeout when no per-call idle timeout is supplied.
func WithTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return errors.New("mautic: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithUserAgent overrides the default User-Agent header ("mautic-sdk-go/<Version>").
func WithUserAgent(ua string) Option {
	return func(c *config) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("mautic: invalid user agent")
		}
		c.userAgent = ua
		return nil
	}
}

// WithHeader adds a default header sent on every outgoing request. It rejects
// invalid header names or values as well as Authorization, Host, and
// Content-Length.
func WithHeader(name, value string) Option {
	return func(c *config) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("mautic: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("mautic: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "authorization", "host", "content-length":
			return fmt.Errorf("mautic: header %q cannot be set with WithHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}
}

// WithRetry configures the [RetryPolicy] used for transient failures on safe,
// idempotent read requests. Write operations and side-effect endpoints are
// never retried automatically.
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
			return errors.New("mautic: logger must not be nil")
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
			return errors.New("mautic: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}
}

// parseAndValidateBaseURL parses rawURL and enforces the Mautic base URL rules:
// HTTPS required (HTTP permitted on loopback or when allowInsecure is true),
// non-empty host, no userinfo, query string, or fragment, and normalizes
// trailing slashes and a trailing "/api" segment.
func parseAndValidateBaseURL(rawURL string, allowInsecure bool) (*url.URL, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil, errors.New("mautic: base url must not be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		// The parse error quotes the URL, which may contain credentials.
		return nil, errors.New("mautic: base url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("mautic: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("mautic: base url must include a host")
	}
	if scheme == "http" && !allowInsecure && !isLoopbackHost(host) {
		return nil, errors.New("mautic: insecure http base url is only allowed for loopback hosts unless WithAllowInsecureHTTP is set")
	}
	if u.User != nil {
		return nil, errors.New("mautic: base url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(trimmed, "?") {
		return nil, errors.New("mautic: base url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(trimmed, "#") {
		return nil, errors.New("mautic: base url must not contain a fragment")
	}
	u.Scheme = scheme

	p := strings.TrimRight(u.Path, "/")
	if strings.EqualFold(p, "/api") {
		p = ""
	} else if len(p) > 4 && strings.EqualFold(p[len(p)-4:], "/api") {
		p = p[:len(p)-4]
	}
	u.Path = p
	u.RawPath = ""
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
