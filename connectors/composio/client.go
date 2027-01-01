package composio

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the Composio Platform
// API v3.1.
type Client struct {
	// Tools provides tool discovery, schema inspection, and execution operations.
	Tools *ToolsService
	// ConnectedAccounts manages end-user OAuth and API-key connections.
	ConnectedAccounts *ConnectedAccountsService
	// AuthConfigs manages toolkit authentication configurations.
	AuthConfigs *AuthConfigsService
	// Toolkits provides toolkit discovery, scopes, and custom toolkit management.
	Toolkits *ToolkitsService
	// Files manages presigned upload requests, streaming uploads, and file listings.
	Files *FilesService
	// Logs queries tool execution logs.
	Logs *LogsService
	// Triggers manages trigger types and active trigger instances.
	Triggers *TriggersService
	// WebhookSubscriptions manages Composio webhook subscriptions and signing secrets.
	WebhookSubscriptions *WebhookSubscriptionsService
	// WebhookEndpoints manages provider webhook endpoints.
	WebhookEndpoints *WebhookEndpointsService
	// ToolRouter manages session configs, tool router sessions, and file mounts.
	ToolRouter *ToolRouterService
	// MCP provides deprecated MCP server and instance management endpoints.
	MCP *MCPService
	// Projects manages organization projects, project API keys, and project usage.
	Projects *ProjectsService
	// Org manages organization listing and organization-wide usage analytics.
	Org *OrgService
	// Auth provides session info, keyring transfer keys, and API key revocation.
	Auth *AuthService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// apiKey is the project API key sent in x-api-key on ApiKeyAuth routes.
	apiKey Secret
	// orgAPIKey is the organization API key sent in x-org-api-key on OrgApiKeyAuth routes.
	orgAPIKey Secret
	// userAPIKey is the user API key sent in x-user-api-key on UserApiKeyAuth routes.
	userAPIKey Secret
	// auth is an optional custom fallback authenticator.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// idleTimeout is the inactivity timeout used for streaming uploads.
	idleTimeout time.Duration
	// userAgent is sent in the User-Agent header on every API request.
	userAgent string
	// headers holds extra static headers sent on every Composio API request.
	headers http.Header
	// retry controls automatic retries for transient read-only failures.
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
		idleTimeout:      defaultIdleTimeout,
		userAgent:        defaultUserAgentPrefix + Version,
		retry:            DefaultRetryPolicy(),
		maxResponseBytes: defaultMaxResponseBytes,
		now:              time.Now,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("composio: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	return newClientFromConfig(cfg)
}

// newClientFromConfig validates the effective base URL from cfg and constructs
// a [Client] with all services attached.
func newClientFromConfig(cfg config) (*Client, error) {
	if cfg.baseURL == nil {
		// defaultBaseURL is a compile-time constant HTTPS URL.
		u, _ := url.Parse(defaultBaseURL)
		cfg.baseURL = u
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	c := &Client{
		baseURL:          cfg.baseURL,
		httpClient:       cloneHTTPClient(cfg.httpClient),
		apiKey:           cfg.apiKey,
		orgAPIKey:        cfg.orgAPIKey,
		userAPIKey:       cfg.userAPIKey,
		auth:             cfg.auth,
		timeout:          cfg.timeout,
		idleTimeout:      cfg.idleTimeout,
		userAgent:        cfg.userAgent,
		headers:          headers,
		retry:            cfg.retry,
		logger:           cfg.logger,
		maxResponseBytes: cfg.maxResponseBytes,
		now:              cfg.now,
	}

	c.Tools = &ToolsService{client: c}
	c.ConnectedAccounts = &ConnectedAccountsService{client: c}
	c.AuthConfigs = &AuthConfigsService{client: c}
	c.Toolkits = &ToolkitsService{client: c}
	c.Files = &FilesService{client: c}
	c.Logs = &LogsService{client: c}
	c.Triggers = &TriggersService{client: c}
	c.WebhookSubscriptions = &WebhookSubscriptionsService{client: c}
	c.WebhookEndpoints = &WebhookEndpointsService{client: c}
	c.ToolRouter = &ToolRouterService{client: c}
	c.MCP = &MCPService{client: c}
	c.Projects = &ProjectsService{client: c}
	c.Org = &OrgService{client: c}
	c.Auth = &AuthService{client: c}
	return c, nil
}
