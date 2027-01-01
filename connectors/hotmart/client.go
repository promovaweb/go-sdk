package hotmart

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the Hotmart Developers
// API.
type Client struct {
	// Sales provides operations on Hotmart sales, refunds, and billets.
	Sales *SalesService
	// Subscriptions provides operations on Hotmart subscriptions and plans.
	Subscriptions *SubscriptionsService
	// Negotiate provides installment negotiation operations.
	Negotiate *NegotiateService
	// PaymentLinks provides payment link and token charge operations.
	PaymentLinks *PaymentLinksService
	// Products provides operations on Hotmart products, offers, and plans.
	Products *ProductsService
	// Coupons provides operations on Hotmart discount coupons.
	Coupons *CouponsService
	// Club provides operations on Hotmart Club modules, pages, and students.
	Club *ClubService
	// Tickets provides operations on Hotmart event info and participants.
	Tickets *TicketsService
	// User provides operations on the authenticated user profile.
	User *UserService
	// Accounts provides GraphQL account queries.
	Accounts *AccountsService
	// PhysicalProducts provides partner operations on physical products and
	// shipments.
	PhysicalProducts *PhysicalProductsService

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
	// retry controls automatic retries for transient failures on read-only calls.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// defaultSelect is an optional default "select" query value.
	defaultSelect string
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}

// NewClient constructs a new [Client] configured with opts. It never mutates
// any [*http.Client] supplied via [WithHTTPClient] and never uses
// [http.DefaultClient].
func NewClient(opts ...Option) (*Client, error) {
	cfg := config{
		env:              Production,
		timeout:          defaultTimeout,
		userAgent:        defaultUserAgentPrefix + Version,
		retry:            DefaultRetryPolicy(),
		maxResponseBytes: defaultMaxResponseBytes,
		now:              time.Now,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("hotmart: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	return newClientFromConfig(cfg)
}

// newClientFromConfig validates the effective base URL from cfg (using
// cfg.env.BaseURL() when no explicit base URL was supplied) and constructs a
// [Client].
func newClientFromConfig(cfg config) (*Client, error) {
	if cfg.baseURL == nil {
		u, err := parseAndValidateBaseURL(cfg.env.BaseURL())
		if err != nil {
			return nil, err
		}
		cfg.baseURL = u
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
		defaultSelect:    cfg.defaultSelect,
		now:              cfg.now,
	}
	c.Sales = &SalesService{client: c}
	c.Subscriptions = &SubscriptionsService{client: c}
	c.Negotiate = &NegotiateService{client: c}
	c.PaymentLinks = &PaymentLinksService{client: c}
	c.Products = &ProductsService{client: c}
	c.Coupons = &CouponsService{client: c}
	c.Club = &ClubService{client: c}
	c.Tickets = &TicketsService{client: c}
	c.User = &UserService{client: c}
	c.Accounts = &AccountsService{client: c}
	c.PhysicalProducts = &PhysicalProductsService{client: c}
	return c, nil
}
