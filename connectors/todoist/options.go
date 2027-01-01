package todoist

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
	// defaultTimeout is the default per-attempt request timeout for JSON API
	// calls.
	defaultTimeout = 30 * time.Second
	// defaultIdleTimeout is the default per-read/per-write inactivity timeout
	// for streaming uploads and downloads.
	defaultIdleTimeout = 60 * time.Second
	// defaultMaxResponseBytes is the default maximum response body size (10 MiB).
	defaultMaxResponseBytes int64 = 10 << 20
	// defaultUserAgentPrefix is prepended to [Version] for the default User-Agent.
	defaultUserAgentPrefix = "todoist-sdk-go/"
)

// config holds the mutable configuration assembled by [Option] functions before
// constructing a [Client].
type config struct {
	// baseURL is the explicitly configured base URL, defaulting to
	// defaultBaseURL when nil.
	baseURL *url.URL
	// httpClient is the optional caller-provided HTTP client to clone.
	httpClient *http.Client
	// auth is the optional request authenticator.
	auth Authenticator
	// timeout is the per-attempt timeout applied via context for non-streaming
	// requests.
	timeout time.Duration
	// idleTimeout is the inactivity timeout reset on every byte transferred
	// during streaming uploads and downloads.
	idleTimeout time.Duration
	// userAgent is the User-Agent header sent on every request.
	userAgent string
	// headers are extra default headers sent on every request.
	headers http.Header
	// retry is the retry policy applied to transient failures on safe requests.
	retry RetryPolicy
	// logger is the optional structured logger for debug request logs.
	logger *slog.Logger
	// maxResponseBytes caps the number of bytes read from any non-streaming
	// response body.
	maxResponseBytes int64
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
// replaced: use [WithTimeout] and [WithIdleTimeout] to change time limits.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *config) error {
		if hc == nil {
			return errors.New("todoist: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}
}

// WithToken configures Bearer authentication using a Todoist Personal API
// Token or static OAuth 2.0 access token wrapped in [Secret].
func WithToken(token Secret) Option {
	return func(c *config) error {
		if token.IsZero() {
			return errors.New("todoist: token must not be empty")
		}
		c.auth = BearerAuth(token)
		return nil
	}
}

// WithOAuth2 configures Bearer authentication backed by a [TokenSource] such
// as [RefreshTokenSource].
func WithOAuth2(source TokenSource) Option {
	return func(c *config) error {
		if source == nil {
			return errors.New("todoist: token source must not be nil")
		}
		c.auth = TokenAuth(source)
		return nil
	}
}

// WithAuth sets the [Authenticator] applied to every outgoing request attempt.
func WithAuth(auth Authenticator) Option {
	return func(c *config) error {
		if auth == nil {
			return errors.New("todoist: authenticator must not be nil")
		}
		c.auth = auth
		return nil
	}
}

// WithTimeout sets the per-attempt timeout covering request transmission and
// response body reading for standard JSON API calls.
func WithTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return errors.New("todoist: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithIdleTimeout sets the inactivity timeout used for streaming file uploads
// and downloads. The timer resets whenever bytes are read or written, so large
// transfers are not cut short by a fixed total timeout.
func WithIdleTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return errors.New("todoist: idle timeout must be positive")
		}
		c.idleTimeout = d
		return nil
	}
}

// WithUserAgent overrides the default User-Agent header ("todoist-sdk-go/<Version>").
func WithUserAgent(ua string) Option {
	return func(c *config) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("todoist: invalid user agent")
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
			return fmt.Errorf("todoist: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("todoist: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "authorization", "host", "content-length":
			return fmt.Errorf("todoist: header %q cannot be set with WithHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}
}

// WithRetry configures the [RetryPolicy] used for transient failures on safe
// read-only requests and UUID-backed Sync batches.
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
			return errors.New("todoist: logger must not be nil")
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
			return errors.New("todoist: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}
}

// parseAndValidateBaseURL parses rawURL and enforces the Todoist base URL rules:
// HTTPS required (HTTP permitted only on loopback), non-empty host, and no
// userinfo, query string, or fragment.
func parseAndValidateBaseURL(rawURL string) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("todoist: base url must not be empty")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		// The parse error quotes the URL, which may contain credentials.
		return nil, errors.New("todoist: base url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("todoist: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("todoist: base url must include a host")
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return nil, errors.New("todoist: insecure http base url is only allowed for loopback hosts")
	}
	if u.User != nil {
		return nil, errors.New("todoist: base url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(rawURL, "?") {
		return nil, errors.New("todoist: base url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("todoist: base url must not contain a fragment")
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
