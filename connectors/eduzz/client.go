package eduzz

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the Eduzz Public API.
type Client struct {
	// Accounts provides authenticated account operations (/accounts/v1).
	Accounts *AccountsService
	// MyEduzz provides sales, subscriptions, products, customers, affiliates,
	// and financial operations (/myeduzz/v1 and /myeduzz/v2).
	MyEduzz *MyEduzzService
	// Webhooks provides webhook subscription, origin, and secret management
	// (/webhook/v1).
	Webhooks *WebhooksService
	// Sun provides Checkout Sun cart operations (/sun/v1).
	Sun *SunService
	// Nutror provides Nutror member-area operations (/nutror/v1).
	Nutror *NutrorService
	// Alpaclass provides Alpaclass school and student operations (/alpaclass/v1).
	Alpaclass *AlpaclassService
	// Blinket provides Blinket event and attendance operations (/blinket/v1 and /blinket/v2).
	Blinket *BlinketService
	// HeyCamp provides HeyCamp community operations (/heycamp/v1).
	HeyCamp *HeyCampService
	// SafeVideo provides SafeVideo media operations (/safevideo/v1).
	SafeVideo *SafeVideoService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}

// NewClient constructs a new [Client] configured with opts. It never mutates
// any [*http.Client] supplied via [WithHTTPClient] and never uses
// [http.DefaultClient].
func NewClient(opts ...Option) (*Client, error) {
	cfg := config{
		timeout:          defaultTimeout,
		userAgent:        defaultUserAgentPrefix + Version,
		retry:            DefaultRetryPolicy(),
		maxResponseBytes: defaultMaxResponseBytes,
		now:              time.Now,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("eduzz: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	return newClientFromConfig(cfg)
}

// newClientFromConfig validates the effective base URL from cfg (using
// defaultBaseURL when no explicit base URL was supplied) and constructs a
// [Client].
func newClientFromConfig(cfg config) (*Client, error) {
	if cfg.baseURL == nil {
		cfg.baseURL = &url.URL{Scheme: "https", Host: "api.eduzz.com"}
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	c := &Client{
		baseURL:          cfg.baseURL,
		httpClient:       cloneHTTPClient(cfg.httpClient),
		auth:             cfg.auth,
		timeout:          cfg.timeout,
		userAgent:        cfg.userAgent,
		headers:          headers,
		retry:            cfg.retry,
		logger:           cfg.logger,
		maxResponseBytes: cfg.maxResponseBytes,
		now:              cfg.now,
	}
	c.Accounts = &AccountsService{client: c}
	c.MyEduzz = &MyEduzzService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.Sun = &SunService{client: c}
	c.Nutror = &NutrorService{client: c}
	c.Alpaclass = &AlpaclassService{client: c}
	c.Blinket = &BlinketService{client: c}
	c.HeyCamp = &HeyCampService{client: c}
	c.SafeVideo = &SafeVideoService{client: c}
	return c, nil
}
