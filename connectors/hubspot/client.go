package hubspot

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the HubSpot API.
type Client struct {
	// Objects provides generic operations on any HubSpot CRM object type.
	Objects *ObjectsService
	// Contacts provides operations on HubSpot CRM contacts.
	Contacts *ObjectTypeService
	// Companies provides operations on HubSpot CRM companies.
	Companies *ObjectTypeService
	// Deals provides operations on HubSpot CRM deals.
	Deals *ObjectTypeService
	// Tickets provides operations on HubSpot CRM tickets.
	Tickets *ObjectTypeService
	// Notes provides operations on HubSpot CRM notes.
	Notes *ObjectTypeService
	// Associations provides CRM Associations v4 operations.
	Associations *AssociationsService
	// Pipelines provides CRM Pipelines and Stages v3 operations.
	Pipelines *PipelinesService
	// Owners provides CRM Owners v3 read operations.
	Owners *OwnersService
	// Properties provides CRM Properties v3 operations.
	Properties *PropertiesService
	// Files provides Files v3 upload, search, metadata, and signed URL operations.
	Files *FilesService
	// OAuth provides OAuth v1 token exchange, refresh, inspection, and revocation.
	OAuth *OAuthService
	// Webhooks provides Webhooks v3 settings and subscription management.
	Webhooks *WebhooksService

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
	// versions configures the API version segment per domain.
	versions APIVersions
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
		versions:         DefaultAPIVersions(),
		now:              time.Now,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("hubspot: option must not be nil")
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
		versions:         cfg.versions,
		now:              cfg.now,
	}
	c.Objects = &ObjectsService{client: c}
	c.Contacts = &ObjectTypeService{objects: c.Objects, objectType: "contacts"}
	c.Companies = &ObjectTypeService{objects: c.Objects, objectType: "companies"}
	c.Deals = &ObjectTypeService{objects: c.Objects, objectType: "deals"}
	c.Tickets = &ObjectTypeService{objects: c.Objects, objectType: "tickets"}
	c.Notes = &ObjectTypeService{objects: c.Objects, objectType: "notes"}
	c.Associations = &AssociationsService{client: c}
	c.Pipelines = &PipelinesService{client: c}
	c.Owners = &OwnersService{client: c}
	c.Properties = &PropertiesService{client: c}
	c.Files = &FilesService{client: c}
	c.OAuth = &OAuthService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	return c, nil
}
