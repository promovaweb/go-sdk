package chatwoot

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

// CloudBaseURL is the base URL of Chatwoot Cloud. Self-hosted users should pass
// their own instance URL via [WithBaseURL] or CHATWOOT_BASE_URL.
const CloudBaseURL = "https://app.chatwoot.com"

// Default client configuration values.
const (
	// defaultTimeout is the default per-attempt request timeout.
	defaultTimeout = 30 * time.Second
	// defaultMaxResponseBytes is the default maximum response body size (10 MiB).
	defaultMaxResponseBytes int64 = 10 << 20
	// defaultUserAgentPrefix is prepended to [Version] for the default User-Agent.
	defaultUserAgentPrefix = "chatwoot-go/"
)

// Configuration sentinel errors returned by client constructors.
var (
	// ErrMissingBaseURL is returned when no base URL is configured via
	// [WithBaseURL] or CHATWOOT_BASE_URL.
	ErrMissingBaseURL = errors.New("chatwoot: base url is required")
	// ErrMissingCredentials is returned when an authenticated client constructor
	// receives no credentials via options or environment variables.
	ErrMissingCredentials = errors.New("chatwoot: missing credentials")
	// ErrAuthNotAllowed is returned when authentication options are supplied to
	// [NewPublicClient] or [NewPublicClientFromEnv].
	ErrAuthNotAllowed = errors.New("chatwoot: public client does not accept authentication credentials")
)

// config holds the mutable configuration assembled by [Option] functions before
// constructing a client.
type config struct {
	// rawBaseURL stores the caller-supplied base URL string to validate after all
	// options (including allowInsecureHTTP) have been applied.
	rawBaseURL string
	// hasBaseURL reports whether WithBaseURL was called.
	hasBaseURL bool
	// allowInsecureHTTP allows http:// URLs for non-loopback hosts.
	allowInsecureHTTP bool
	// httpClient is the optional caller-provided HTTP client to clone.
	httpClient *http.Client
	// auth is the request authenticator.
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

// Option configures a [Client], [PlatformClient], or [PublicClient].
type Option func(*config) error

// WithBaseURL sets the Chatwoot instance base URL (for example,
// "https://chat.example.com" or [CloudBaseURL]). HTTPS is required unless the
// host is a loopback address or [WithAllowInsecureHTTP] is explicitly enabled.
// Userinfo, query strings, and fragments are rejected.
func WithBaseURL(rawURL string) Option {
	return func(c *config) error {
		if strings.TrimSpace(rawURL) == "" {
			return errors.New("chatwoot: base url must not be empty")
		}
		c.rawBaseURL = rawURL
		c.hasBaseURL = true
		return nil
	}
}

// WithAllowInsecureHTTP allows plain HTTP base URLs for non-loopback hosts
// (for example, internal Docker or private network Chatwoot instances). Loopback
// hosts (localhost, 127.0.0.0/8, ::1) always allow HTTP without this option.
func WithAllowInsecureHTTP() Option {
	return func(c *config) error {
		c.allowInsecureHTTP = true
		return nil
	}
}

// WithHTTPClient sets the [*http.Client] used as the base for API requests.
// Constructors copy the struct so the caller's [*http.Client] is never mutated.
// The copy keeps Transport and Jar, but its Timeout and CheckRedirect are
// replaced: use [WithTimeout] to change the time limit.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *config) error {
		if hc == nil {
			return errors.New("chatwoot: http client must not be nil")
		}
		c.httpClient = hc
		return nil
	}
}

// WithAuth sets the [Authenticator] applied to every outgoing request attempt.
func WithAuth(auth Authenticator) Option {
	return func(c *config) error {
		if auth == nil {
			return errors.New("chatwoot: authenticator must not be nil")
		}
		c.auth = auth
		return nil
	}
}

// WithBearerToken configures authentication using "Authorization: Bearer <token>".
// Supported by Chatwoot v4.19.0 and later.
func WithBearerToken(token Secret) Option {
	return func(c *config) error {
		if token.IsZero() {
			return errors.New("chatwoot: bearer token must not be empty")
		}
		c.auth = BearerAuth(token)
		return nil
	}
}

// WithAPIKey configures authentication using the legacy "api_access_token"
// header for self-hosted Chatwoot versions prior to v4.19.0.
func WithAPIKey(token Secret) Option {
	return func(c *config) error {
		if token.IsZero() {
			return errors.New("chatwoot: api key must not be empty")
		}
		c.auth = APIKeyAuth(token)
		return nil
	}
}

// WithTimeout sets the per-attempt timeout covering request transmission and
// response body reading.
func WithTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return errors.New("chatwoot: timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithUserAgent overrides the default User-Agent header ("chatwoot-go/<Version>").
func WithUserAgent(ua string) Option {
	return func(c *config) error {
		if strings.TrimSpace(ua) == "" || !isValidHeaderValue(ua) {
			return errors.New("chatwoot: invalid user agent")
		}
		c.userAgent = ua
		return nil
	}
}

// WithHeader adds a default header sent on every outgoing request. It rejects
// invalid header names or values as well as Authorization, api_access_token,
// Host, and Content-Length.
func WithHeader(name, value string) Option {
	return func(c *config) error {
		if !isValidHeaderName(name) {
			return fmt.Errorf("chatwoot: invalid header name %q", name)
		}
		if !isValidHeaderValue(value) {
			return fmt.Errorf("chatwoot: invalid header value for %q", name)
		}
		switch strings.ToLower(name) {
		case "authorization", "api_access_token", "host", "content-length":
			return fmt.Errorf("chatwoot: header %q cannot be set with WithHeader", name)
		}
		if c.headers == nil {
			c.headers = make(http.Header)
		}
		c.headers.Set(name, value)
		return nil
	}
}

// WithRetry configures the [RetryPolicy] used for transient failures on safe
// read-only requests.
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
			return errors.New("chatwoot: logger must not be nil")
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
			return errors.New("chatwoot: max response bytes must be positive")
		}
		c.maxResponseBytes = n
		return nil
	}
}

// parseAndValidateBaseURL parses rawURL and enforces the Chatwoot base URL rules:
// HTTPS required unless loopback or allowInsecureHTTP is true, non-empty host,
// and no userinfo, query string, or fragment.
func parseAndValidateBaseURL(rawURL string, allowInsecureHTTP bool) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("chatwoot: base url must not be empty")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		// The parse error quotes the URL, which may contain credentials.
		return nil, errors.New("chatwoot: base url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("chatwoot: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("chatwoot: base url must include a host")
	}
	if scheme == "http" && !allowInsecureHTTP && !isLoopbackHost(host) {
		return nil, errors.New("chatwoot: insecure http base url is only allowed for loopback hosts or with WithAllowInsecureHTTP")
	}
	if u.User != nil {
		return nil, errors.New("chatwoot: base url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(rawURL, "?") {
		return nil, errors.New("chatwoot: base url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("chatwoot: base url must not contain a fragment")
	}
	u.Scheme = scheme
	u.Path = strings.TrimRight(u.Path, "/")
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
