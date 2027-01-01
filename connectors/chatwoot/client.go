package chatwoot

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// transport is the shared internal HTTP engine used by [Client],
// [PlatformClient], and [PublicClient]. Keeping it unexported prevents
// credentials from crossing between API surfaces.
type transport struct {
	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt, or nil for
	// unauthenticated Client API calls.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for safe read-only requests.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}

// buildTransport validates opts and constructs an internal [transport].
// requireAuth enforces that authenticated clients always have credentials;
// forbidAuth enforces that [PublicClient] never carries credential headers.
func buildTransport(opts []Option, requireAuth, forbidAuth bool) (*transport, error) {
	cfg := config{
		timeout:          defaultTimeout,
		userAgent:        defaultUserAgentPrefix + Version,
		retry:            DefaultRetryPolicy(),
		maxResponseBytes: defaultMaxResponseBytes,
		now:              time.Now,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("chatwoot: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	if !cfg.hasBaseURL {
		return nil, ErrMissingBaseURL
	}
	base, err := parseAndValidateBaseURL(cfg.rawBaseURL, cfg.allowInsecureHTTP)
	if err != nil {
		return nil, err
	}

	if forbidAuth && cfg.auth != nil {
		return nil, ErrAuthNotAllowed
	}
	if requireAuth && cfg.auth == nil {
		return nil, ErrMissingCredentials
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	return &transport{
		baseURL:          base,
		httpClient:       cloneHTTPClient(cfg.httpClient),
		auth:             cfg.auth,
		timeout:          cfg.timeout,
		userAgent:        cfg.userAgent,
		headers:          headers,
		retry:            cfg.retry,
		logger:           cfg.logger,
		maxResponseBytes: cfg.maxResponseBytes,
		now:              cfg.now,
	}, nil
}

// Client is a safe-for-concurrent-use HTTP client for the Chatwoot Application
// API (/api/v1 and /api/v2), authenticated with a User API token or an Agent
// Bot token.
type Client struct {
	// Profile provides operations on the authenticated user's profile.
	Profile *ProfileService
	// Account provides operations on account details and settings.
	Account *AccountService
	// Contacts provides operations on contacts, labels, and contact exports.
	Contacts *ContactsService
	// Conversations provides operations on conversations, assignments, labels, and attributes.
	Conversations *ConversationsService
	// Messages provides operations on conversation messages and attachments.
	Messages *MessagesService
	// Inboxes provides operations on inboxes, members, bots, and WhatsApp templates.
	Inboxes *InboxesService
	// Agents provides operations on account agents.
	Agents *AgentsService
	// Teams provides operations on teams and team members.
	Teams *TeamsService
	// Labels provides operations on account labels.
	Labels *LabelsService
	// Webhooks provides operations on account webhook subscriptions.
	Webhooks *WebhooksService
	// AgentBots provides operations on account-scoped agent bots.
	AgentBots *AccountAgentBotsService
	// CannedResponses provides operations on canned responses.
	CannedResponses *CannedResponsesService
	// CustomAttributes provides operations on custom attribute definitions.
	CustomAttributes *CustomAttributesService
	// CustomFilters provides operations on saved custom filters.
	CustomFilters *CustomFiltersService
	// AutomationRules provides operations on account automation rules.
	AutomationRules *AutomationRulesService
	// Campaigns provides operations on account campaigns.
	Campaigns *CampaignsService
	// Integrations provides operations on integration apps and hooks.
	Integrations *IntegrationsService
	// Reports provides operations on v1 reporting events and v2 analytics reports.
	Reports *ReportsService
	// DataExports provides operations on contact and conversation data exports.
	DataExports *DataExportsService
	// HelpCenter provides operations on Help Center portals, categories, and articles.
	HelpCenter *HelpCenterService
	// AuditLogs provides read operations on account audit logs.
	AuditLogs *AuditLogsService

	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// NewClient constructs a new Application API [*Client]. Both [WithBaseURL] and
// an authentication option ([WithBearerToken], [WithAPIKey], or [WithAuth])
// are required. It never mutates any caller-supplied [*http.Client].
func NewClient(opts ...Option) (*Client, error) {
	tr, err := buildTransport(opts, true, false)
	if err != nil {
		return nil, err
	}
	c := &Client{transport: tr}
	c.Profile = &ProfileService{transport: tr}
	c.Account = &AccountService{transport: tr}
	c.Contacts = &ContactsService{transport: tr}
	c.Conversations = &ConversationsService{transport: tr}
	c.Messages = &MessagesService{transport: tr}
	c.Inboxes = &InboxesService{transport: tr}
	c.Agents = &AgentsService{transport: tr}
	c.Teams = &TeamsService{transport: tr}
	c.Labels = &LabelsService{transport: tr}
	c.Webhooks = &WebhooksService{transport: tr}
	c.AgentBots = &AccountAgentBotsService{transport: tr}
	c.CannedResponses = &CannedResponsesService{transport: tr}
	c.CustomAttributes = &CustomAttributesService{transport: tr}
	c.CustomFilters = &CustomFiltersService{transport: tr}
	c.AutomationRules = &AutomationRulesService{transport: tr}
	c.Campaigns = &CampaignsService{transport: tr}
	c.Integrations = &IntegrationsService{transport: tr}
	c.Reports = &ReportsService{transport: tr}
	c.DataExports = &DataExportsService{transport: tr}
	c.HelpCenter = &HelpCenterService{transport: tr}
	c.AuditLogs = &AuditLogsService{transport: tr}
	return c, nil
}

// PlatformClient is a safe-for-concurrent-use HTTP client for the Chatwoot
// Platform API (/platform/api/v1), authenticated exclusively with a Super Admin
// Platform App token.
type PlatformClient struct {
	// Accounts provides Platform API account management operations.
	Accounts *PlatformAccountsService
	// AccountUsers provides Platform API account-user association operations.
	AccountUsers *PlatformAccountUsersService
	// Users provides Platform API user management, SSO link, and token operations.
	Users *PlatformUsersService
	// AgentBots provides Platform API global agent bot operations.
	AgentBots *PlatformAgentBotsService

	// transport executes authenticated Platform API HTTP requests.
	transport *transport
}

// NewPlatformClient constructs a new Platform API [*PlatformClient]. Both
// [WithBaseURL] and an authentication option ([WithBearerToken], [WithAPIKey],
// or [WithAuth]) are required.
func NewPlatformClient(opts ...Option) (*PlatformClient, error) {
	tr, err := buildTransport(opts, true, false)
	if err != nil {
		return nil, err
	}
	return &PlatformClient{
		Accounts:     &PlatformAccountsService{transport: tr},
		AccountUsers: &PlatformAccountUsersService{transport: tr},
		Users:        &PlatformUsersService{transport: tr},
		AgentBots:    &PlatformAgentBotsService{transport: tr},
		transport:    tr,
	}, nil
}

// PublicClient is a safe-for-concurrent-use HTTP client for the Chatwoot Client
// API (/public/api/v1), which authenticates via inbox_identifier and
// contact_identifier path parameters and never sends API token headers.
type PublicClient struct {
	// Inboxes provides Client API inbox metadata operations.
	Inboxes *PublicInboxesService
	// Contacts provides Client API contact operations.
	Contacts *PublicContactsService
	// Conversations provides Client API conversation operations.
	Conversations *PublicConversationsService
	// Messages provides Client API message operations.
	Messages *PublicMessagesService

	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}

// NewPublicClient constructs a new Client API [*PublicClient]. [WithBaseURL] is
// required and any authentication option is rejected with [ErrAuthNotAllowed].
func NewPublicClient(opts ...Option) (*PublicClient, error) {
	tr, err := buildTransport(opts, false, true)
	if err != nil {
		return nil, err
	}
	return &PublicClient{
		Inboxes:       &PublicInboxesService{transport: tr},
		Contacts:      &PublicContactsService{transport: tr},
		Conversations: &PublicConversationsService{transport: tr},
		Messages:      &PublicMessagesService{transport: tr},
		transport:     tr,
	}, nil
}
