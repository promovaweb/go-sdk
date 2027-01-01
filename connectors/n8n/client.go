package n8n

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the n8n Public API
// (/api/v1) and n8n Webhooks (/webhook, /webhook-test, /webhook-waiting).
type Client struct {
	// Workflows provides operations on workflows, publication, versions, tags,
	// dependencies, and evaluation test runs.
	Workflows *WorkflowsService
	// Executions provides operations on workflow executions and execution tags.
	Executions *ExecutionsService
	// Credentials provides operations on credentials, schemas, connectivity
	// tests, transfers, and dependencies.
	Credentials *CredentialsService
	// DataTables provides operations on data tables, columns, and rows.
	DataTables *DataTablesService
	// Users provides operations on users and instance roles.
	Users *UsersService
	// Projects provides operations on projects, project members, and folders.
	Projects *ProjectsService
	// Tags provides operations on workflow and execution tags.
	Tags *TagsService
	// Variables provides operations on instance and project variables (Enterprise).
	Variables *VariablesService
	// Audit provides security audit report generation.
	Audit *AuditService
	// SourceControl provides Git source control status, pull, and push (Enterprise).
	SourceControl *SourceControlService
	// CommunityPackages provides operations on installed community node packages.
	CommunityPackages *CommunityPackagesService
	// Packages provides n8n package export and import operations.
	Packages *PackagesService
	// Insights provides instance insights summary and capability discovery.
	Insights *InsightsService
	// Agents provides operations on n8n Agents, versions, and executions (v3+).
	Agents *AgentsService
	// Skills provides operations on n8n Skills (v3+).
	Skills *SkillsService
	// AIPreferences provides operations on AI preferences.
	AIPreferences *AIPreferencesService
	// ExecutionLimits provides operations on execution limits and policies (v3+, Enterprise).
	ExecutionLimits *ExecutionLimitsService
	// Promotions provides operations on environment promotions, providers, and reviews (Enterprise).
	Promotions *PromotionsService
	// Policies provides operations on node type and credential type governance policies (Enterprise).
	Policies *PoliciesService
	// Settings provides operations on rate limits, security policy, LDAP, OTel,
	// SSO (OIDC/SAML), and log streaming (mostly Enterprise).
	Settings *SettingsService
	// Roles provides operations on custom roles and role mapping rules (Enterprise).
	Roles *RolesService
	// Webhooks provides outbound calls to production (/webhook/...), test
	// (/webhook-test/...), and waiting (/webhook-waiting/...) webhooks.
	// Webhook requests never send the Public API key.
	Webhooks *WebhooksService

	// instanceBaseURL is the validated instance root URL (preserving any subpath,
	// without /api/v1).
	instanceBaseURL *url.URL
	// baseURL is the Public API base URL (<instanceBaseURL>/api/v1).
	baseURL *url.URL
	// webhookBaseURL is the validated base URL used for webhook calls.
	webhookBaseURL *url.URL
	// webhookPath is the path prefix for production webhooks (default "webhook").
	webhookPath string
	// webhookTestPath is the path prefix for test webhooks (default "webhook-test").
	webhookTestPath string
	// webhookWaitingPath is the path prefix for waiting webhooks (default "webhook-waiting").
	webhookWaitingPath string
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies Public API authentication to each outgoing Public API request.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every Public API request.
	headers http.Header
	// retry controls automatic retries for transient Public API failures.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}

// NewClient constructs a new [Client] configured with opts. Callers must supply
// the instance URL via [WithBaseURL]; [NewClient] returns [ErrMissingBaseURL]
// when none is provided. It never mutates any [*http.Client] supplied via
// [WithHTTPClient] and never uses [http.DefaultClient].
func NewClient(opts ...Option) (*Client, error) {
	cfg := config{
		webhookPath:        defaultWebhookPath,
		webhookTestPath:    defaultWebhookTestPath,
		webhookWaitingPath: defaultWebhookWaitingPath,
		timeout:            defaultTimeout,
		userAgent:          defaultUserAgentPrefix + Version,
		retry:              DefaultRetryPolicy(),
		maxResponseBytes:   defaultMaxResponseBytes,
		now:                time.Now,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("n8n: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	return newClientFromConfig(cfg)
}

// newClientFromConfig validates the effective instance and webhook base URLs
// from cfg and constructs a [Client].
func newClientFromConfig(cfg config) (*Client, error) {
	if cfg.rawBaseURL == "" {
		return nil, ErrMissingBaseURL
	}
	parsedBase, err := parseAndValidateBaseURL(cfg.rawBaseURL, cfg.allowInsecureHTTP)
	if err != nil {
		return nil, err
	}
	instanceBase := stripAPIV1Suffix(parsedBase)
	apiBase := appendPathPrefix(instanceBase, "/api/v1")

	webhookBase := instanceBase
	if cfg.rawWebhookBaseURL != "" {
		parsedWebhook, err := parseAndValidateBaseURL(cfg.rawWebhookBaseURL, cfg.allowInsecureHTTP)
		if err != nil {
			return nil, err
		}
		webhookBase = parsedWebhook
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	c := &Client{
		instanceBaseURL:    instanceBase,
		baseURL:            apiBase,
		webhookBaseURL:     webhookBase,
		webhookPath:        cfg.webhookPath,
		webhookTestPath:    cfg.webhookTestPath,
		webhookWaitingPath: cfg.webhookWaitingPath,
		httpClient:         cloneHTTPClient(cfg.httpClient),
		auth:               cfg.auth,
		timeout:            cfg.timeout,
		userAgent:          cfg.userAgent,
		headers:            headers,
		retry:              cfg.retry,
		logger:             cfg.logger,
		maxResponseBytes:   cfg.maxResponseBytes,
		now:                cfg.now,
	}

	c.Workflows = &WorkflowsService{client: c}
	c.Executions = &ExecutionsService{client: c}
	c.Credentials = &CredentialsService{client: c}
	c.DataTables = &DataTablesService{client: c}
	c.Users = &UsersService{client: c}
	c.Projects = &ProjectsService{client: c}
	c.Tags = &TagsService{client: c}
	c.Variables = &VariablesService{client: c}
	c.Audit = &AuditService{client: c}
	c.SourceControl = &SourceControlService{client: c}
	c.CommunityPackages = &CommunityPackagesService{client: c}
	c.Packages = &PackagesService{client: c}
	c.Insights = &InsightsService{client: c}
	c.Agents = &AgentsService{client: c}
	c.Skills = &SkillsService{client: c}
	c.AIPreferences = &AIPreferencesService{client: c}
	c.ExecutionLimits = &ExecutionLimitsService{client: c}
	c.Promotions = &PromotionsService{client: c}
	c.Policies = &PoliciesService{client: c}
	c.Settings = &SettingsService{client: c}
	c.Roles = &RolesService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	return c, nil
}
