package orkesio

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
	defaultUserAgentPrefix = "orkesio-go/"
)

// config holds the mutable configuration assembled by [Option] functions before
// constructing a [Client].
type config struct {
	// baseURL is the required Orkesio server URL (e.g. https://<subdomain>.orkesio.dev).
	baseURL *url.URL
	// token is the inbox main token or scoped access token sent in the "token" header.
	token Secret
	// inboxID is the target inbox identifier sent in the "inboxid" header.
	inboxID string
	// adminToken is the server administrator token sent only in the "admintoken" header.
	adminToken Secret
	// httpClient is the optional caller-provided HTTP client to clone.
	httpClient *http.Client
	// timeout is the per-attempt timeout applied via context.
	timeout time.Duration
	// userAgent is the User-Agent header sent on every request.
	userAgent string
	// headers are extra default headers sent on every request.
	headers http.Header
	// retry is the retry policy applied to transient failures on safe methods.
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

// WithBaseURL sets the required Orkesio server URL (for example,
// "https://example.orkesio.dev"). Only HTTPS URLs are accepted, except for
// loopback addresses (localhost, 127.0.0.0/8, ::1), where HTTP is allowed for
// local tests. Userinfo, query strings, and fragments are rejected.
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

// WithToken sets the inbox token (main token or scoped access token) sent in
// the "token" header on inbox and token-scoped endpoints.
func WithToken(token Secret) Option {
	return func(c *config) error {
		if token.IsZero() {
			return errors.New("orkesio: token must not be empty")
		}
		c.token = token
		return nil
	}
}

// WithInboxID sets the target inbox identifier sent in the "inboxid" header on
// inbox-scoped endpoints.
func WithInboxID(id string) Option {
	return func(c *config) error {
		if !isValidHeaderValue(id) || strings.TrimSpace(id) == "" {
			return errors.New("orkesio: invalid inbox ID")
		}
		c.inboxID = strings.TrimSpace(id)
		return nil
	}
}

// WithAdminToken sets the server administrator token sent exclusively in the
// "admintoken" header on administrative endpoints.
func WithAdminToken(token Secret) Option {
	return func(c *config) error {
		if token.IsZero() {
			return errors.New("orkesio: admin token must not be empty")
		}
		c.adminToken = token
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
			return errors.New("orkesio: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}
}

// WithTimeout sets the per-attempt timeout covering request transmission and
// response body reading.
func WithTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return errors.New("orkesio: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithUserAgent overrides the default User-Agent header ("orkesio-go/<Version>").
func WithUserAgent(ua string) Option {
	return func(c *config) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("orkesio: invalid user agent")
		}
		c.userAgent = ua
		return nil
	}
}

// WithHeader adds a default header sent on every outgoing request. It rejects
// invalid header names or values as well as Authentication and transport
// headers (Authorization, token, inboxid, admintoken, Host, Content-Length).
func WithHeader(name, value string) Option {
	return func(c *config) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("orkesio: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("orkesio: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "authorization", "token", "inboxid", "admintoken", "host", "content-length":
			return fmt.Errorf("orkesio: header %q cannot be set with WithHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}
}

// WithRetry configures the [RetryPolicy] used for transient failures on safe
// read-only requests. Write methods (POST, PUT, PATCH, DELETE) never retry
// automatically.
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
			return errors.New("orkesio: logger must not be nil")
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
			return errors.New("orkesio: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}
}

// parseAndValidateBaseURL parses rawURL and enforces the Orkesio base URL rules:
// HTTPS required (HTTP permitted only on loopback), non-empty host, and no
// userinfo, query string, or fragment.
func parseAndValidateBaseURL(rawURL string) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("orkesio: base url must not be empty")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		// The parse error quotes the URL, which may contain credentials.
		return nil, errors.New("orkesio: base url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("orkesio: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("orkesio: base url must include a host")
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return nil, errors.New("orkesio: insecure http base url is only allowed for loopback hosts")
	}
	if u.User != nil {
		return nil, errors.New("orkesio: base url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(rawURL, "?") {
		return nil, errors.New("orkesio: base url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("orkesio: base url must not contain a fragment")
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
