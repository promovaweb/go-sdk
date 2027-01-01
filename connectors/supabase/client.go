package supabase

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// transport is the shared, concurrency-safe HTTP engine used by
// [ManagementClient], [QueuesClient], and [FunctionsClient]. Each client owns
// its own isolated transport instance so credentials and base URLs are never
// shared across API surfaces.
type transport struct {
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

// defaultClientConfig returns a [clientConfig] populated with safe defaults.
func defaultClientConfig() clientConfig {
	return clientConfig{
		timeout:          defaultTimeout,
		userAgent:        defaultUserAgentPrefix + Version,
		retry:            DefaultRetryPolicy(),
		maxResponseBytes: defaultMaxResponseBytes,
		now:              time.Now,
	}
}

// newTransport builds a [transport] from cfg.
func newTransport(cfg clientConfig) *transport {
	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}
	return &transport{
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
}

// ManagementClient is a safe-for-concurrent-use client for the Supabase
// Management API (https://api.supabase.com/v1). It authenticates exclusively
// with account-level credentials (Personal Access Token or OAuth 2.0 Bearer
// token) and never accepts project API keys.
//
// The Management API is available only on Supabase Cloud; self-hosted
// deployments do not expose api.supabase.com/v1.
type ManagementClient struct {
	// Profile provides user profile operations.
	Profile *ProfileService
	// Organizations provides organization management operations.
	Organizations *OrganizationsService
	// Projects provides project lifecycle, network, disk, and upgrade operations.
	Projects *ProjectsService
	// Database provides SQL queries, migrations, backups, Postgres/pooler config,
	// JIT access, read replicas, SSL enforcement, and snippets operations.
	Database *DatabaseService
	// Secrets provides project secrets, API keys, and pgsodium operations.
	Secrets *SecretsService
	// Functions provides Edge Functions management and deployment operations.
	Functions *EdgeFunctionsService
	// Branches provides preview branching and branch action operations.
	Branches *BranchesService
	// Auth provides Auth service configuration, signing keys, SSO, and TPA operations.
	Auth *AuthConfigService
	// Analytics provides logs, usage counts, and metrics operations.
	Analytics *AnalyticsService
	// Domains provides custom hostname and vanity subdomain operations.
	Domains *DomainsService
	// OAuth provides OAuth 2.0 authorization, token exchange, and revocation operations.
	OAuth *OAuthService
	// PostgREST provides PostgREST service configuration operations.
	PostgREST *PostgRESTService
	// Storage provides Storage bucket listing and configuration operations.
	Storage *StorageConfigService
	// Realtime provides Realtime configuration and shutdown operations.
	Realtime *RealtimeConfigService
	// Billing provides project billing add-on operations.
	Billing *BillingService
	// Advisors provides performance and security advisor lints.
	Advisors *AdvisorsService

	// tr is the isolated HTTP transport for the Management API.
	tr *transport
}

// NewManagementClient constructs a new [ManagementClient] configured with opts.
// The default base URL is https://api.supabase.com. It never mutates any
// [*http.Client] supplied via [WithHTTPClient] and never uses
// [http.DefaultClient].
func NewManagementClient(opts ...ManagementOption) (*ManagementClient, error) {
	cfg := defaultClientConfig()
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("supabase: option must not be nil")
		}
		if err := opt.applyManagement(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.baseURL == nil {
		u, _ := url.Parse(defaultManagementBaseURL)
		cfg.baseURL = u
	}

	tr := newTransport(cfg)
	c := &ManagementClient{tr: tr}
	c.Profile = &ProfileService{tr: tr}
	c.Organizations = &OrganizationsService{tr: tr}
	c.Projects = &ProjectsService{tr: tr}
	c.Database = &DatabaseService{tr: tr}
	c.Secrets = &SecretsService{tr: tr}
	c.Functions = &EdgeFunctionsService{tr: tr}
	c.Branches = &BranchesService{tr: tr}
	c.Auth = &AuthConfigService{tr: tr}
	c.Analytics = &AnalyticsService{tr: tr}
	c.Domains = &DomainsService{tr: tr}
	c.OAuth = &OAuthService{tr: tr}
	c.PostgREST = &PostgRESTService{tr: tr}
	c.Storage = &StorageConfigService{tr: tr}
	c.Realtime = &RealtimeConfigService{tr: tr}
	c.Billing = &BillingService{tr: tr}
	c.Advisors = &AdvisorsService{tr: tr}
	return c, nil
}

// QueuesClient is a safe-for-concurrent-use client for Supabase Queues exposed
// via PostgREST in the pgmq_public schema (/rest/v1/rpc/*). It works against
// both Supabase Cloud project URLs (https://<ref>.supabase.co) and self-hosted
// instances.
//
// QueuesClient authenticates exclusively with a project API key sent in the
// "apikey" header (and an optional user JWT in "Authorization: Bearer"). It
// never accepts Management API Personal Access Tokens.
type QueuesClient struct {
	// tr is the isolated HTTP transport for project queue RPC calls.
	tr *transport
}

// NewQueuesClient constructs a new [QueuesClient]. Both a project base URL
// ([WithProjectURL] or [WithBaseURL]) and a project API key ([WithAPIKey]) are
// required.
func NewQueuesClient(opts ...ProjectOption) (*QueuesClient, error) {
	tr, err := newProjectTransport(opts...)
	if err != nil {
		return nil, err
	}
	return &QueuesClient{tr: tr}, nil
}

// FunctionsClient is a safe-for-concurrent-use client for invoking Supabase
// Edge Functions at /functions/v1/{slug}. It works against both Supabase Cloud
// project URLs (https://<ref>.supabase.co) and self-hosted instances.
//
// FunctionsClient authenticates exclusively with a project API key sent in the
// "apikey" header (and an optional user JWT in "Authorization: Bearer"). It
// never accepts Management API Personal Access Tokens.
type FunctionsClient struct {
	// tr is the isolated HTTP transport for Edge Function invocations.
	tr *transport
}

// NewFunctionsClient constructs a new [FunctionsClient]. Both a project base
// URL ([WithProjectURL] or [WithBaseURL]) and a project API key ([WithAPIKey])
// are required.
func NewFunctionsClient(opts ...ProjectOption) (*FunctionsClient, error) {
	tr, err := newProjectTransport(opts...)
	if err != nil {
		return nil, err
	}
	return &FunctionsClient{tr: tr}, nil
}

// newProjectTransport validates project options and builds an isolated
// [transport] for [QueuesClient] or [FunctionsClient].
func newProjectTransport(opts ...ProjectOption) (*transport, error) {
	cfg := defaultClientConfig()
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("supabase: option must not be nil")
		}
		if err := opt.applyProject(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.baseURL == nil {
		return nil, errors.New("supabase: project url is required (use WithProjectURL or WithBaseURL)")
	}
	if cfg.apiKey.IsZero() {
		return nil, ErrMissingCredentials
	}
	cfg.auth = projectAuth{
		apiKey:    cfg.apiKey,
		userToken: cfg.userToken,
	}
	return newTransport(cfg), nil
}
