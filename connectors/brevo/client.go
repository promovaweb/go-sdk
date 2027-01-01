package brevo

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the Brevo API v3.
type Client struct {
	// Account provides operations for Brevo account information and organization activity logs.
	Account *AccountService
	// Automation provides operations for Brevo marketing automation workflows and catalog.
	Automation *AutomationService
	// Balance provides operations for Brevo loyalty balance definitions, limits, and transactions.
	Balance *BalanceService
	// Branding provides operations for Brevo brand assets and social icons.
	Branding *BrandingService
	// Companies provides operations for Brevo CRM companies and company attributes.
	Companies *CompaniesService
	// ConsentGroups provides operations for Brevo consent groups.
	ConsentGroups *ConsentGroupsService
	// Contacts provides operations for Brevo contacts, lists, folders, segments, and contact attributes.
	Contacts *ContactsService
	// Conversations provides operations for Brevo live chat conversations and messages.
	Conversations *ConversationsService
	// Coupons provides operations for Brevo coupon collections and coupon codes.
	Coupons *CouponsService
	// CustomObjects provides operations for Brevo custom CRM object records.
	CustomObjects *CustomObjectsService
	// Deals provides operations for Brevo CRM deals, pipelines, and deal attributes.
	Deals *DealsService
	// Domains provides operations for Brevo sending domains and DNS authentication.
	Domains *DomainsService
	// Ecommerce provides operations for Brevo ecommerce orders, products, categories, and attribution.
	Ecommerce *EcommerceService
	// EmailCampaigns provides operations for Brevo email marketing campaigns.
	EmailCampaigns *EmailCampaignsService
	// EmailEditor provides operations for Brevo email editor templates and previews.
	EmailEditor *EmailEditorService
	// Events provides operations for Brevo custom event tracking.
	Events *EventsService
	// ExternalFeeds provides operations for Brevo external data feeds.
	ExternalFeeds *ExternalFeedsService
	// Files provides operations for Brevo CRM files.
	Files *FilesService
	// InboundParsing provides operations for Brevo inbound parsed emails and attachments.
	InboundParsing *InboundParsingService
	// MasterAccount provides operations for Brevo Master Account sub-accounts, groups, SSO tokens, and permissions.
	MasterAccount *MasterAccountService
	// Notes provides operations for Brevo CRM notes.
	Notes *NotesService
	// Payments provides operations for Brevo payment requests.
	Payments *PaymentsService
	// Processes provides operations for Brevo asynchronous background processes.
	Processes *ProcessesService
	// Program provides operations for Brevo loyalty programs and subscriptions.
	Program *ProgramService
	// Reward provides operations for Brevo loyalty rewards, offers, and vouchers.
	Reward *RewardService
	// Senders provides operations for Brevo verified email senders and dedicated IPs.
	Senders *SendersService
	// SMSCampaigns provides operations for Brevo SMS marketing campaigns.
	SMSCampaigns *SMSCampaignsService
	// SMSTemplates provides operations for Brevo transactional SMS templates.
	SMSTemplates *SMSTemplatesService
	// Tasks provides operations for Brevo CRM tasks and task types.
	Tasks *TasksService
	// Tier provides operations for Brevo loyalty tier groups and tiers.
	Tier *TierService
	// TransactionalEmails provides operations for Brevo transactional emails, templates, statistics, and blocked contacts.
	TransactionalEmails *TransactionalEmailsService
	// TransactionalSMS provides operations for Brevo transactional SMS sends and statistics.
	TransactionalSMS *TransactionalSMSService
	// TransactionalWhatsApp provides operations for Brevo transactional WhatsApp messages and events.
	TransactionalWhatsApp *TransactionalWhatsAppService
	// Users provides operations for Brevo organization users and invitations.
	Users *UsersService
	// Wallet provides operations for Brevo loyalty wallet passes.
	Wallet *WalletService
	// Webhooks provides operations for Brevo webhook registrations and event exports.
	Webhooks *WebhooksService
	// WhatsAppCampaigns provides operations for Brevo WhatsApp campaigns and templates.
	WhatsAppCampaigns *WhatsAppCampaignsService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// partnerKey is the optional Master Account partner-key header value, sent
	// exclusively on /corporate/* endpoints.
	partnerKey Secret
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
			return nil, errors.New("brevo: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	return newClientFromConfig(cfg)
}

// newClientFromConfig validates the effective base URL from cfg and constructs
// a [Client] with all API v3 services attached.
func newClientFromConfig(cfg config) (*Client, error) {
	if cfg.baseURL == nil {
		cfg.baseURL = &url.URL{Scheme: "https", Host: "api.brevo.com", Path: "/v3"}
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	c := &Client{
		baseURL:          cfg.baseURL,
		httpClient:       cloneHTTPClient(cfg.httpClient),
		auth:             cfg.auth,
		partnerKey:       cfg.partnerKey,
		timeout:          cfg.timeout,
		userAgent:        cfg.userAgent,
		headers:          headers,
		retry:            cfg.retry,
		logger:           cfg.logger,
		maxResponseBytes: cfg.maxResponseBytes,
		now:              cfg.now,
	}
	c.Account = &AccountService{client: c}
	c.Automation = &AutomationService{client: c}
	c.Balance = &BalanceService{client: c}
	c.Branding = &BrandingService{client: c}
	c.Companies = &CompaniesService{client: c}
	c.ConsentGroups = &ConsentGroupsService{client: c}
	c.Contacts = &ContactsService{client: c}
	c.Conversations = &ConversationsService{client: c}
	c.Coupons = &CouponsService{client: c}
	c.CustomObjects = &CustomObjectsService{client: c}
	c.Deals = &DealsService{client: c}
	c.Domains = &DomainsService{client: c}
	c.Ecommerce = &EcommerceService{client: c}
	c.EmailCampaigns = &EmailCampaignsService{client: c}
	c.EmailEditor = &EmailEditorService{client: c}
	c.Events = &EventsService{client: c}
	c.ExternalFeeds = &ExternalFeedsService{client: c}
	c.Files = &FilesService{client: c}
	c.InboundParsing = &InboundParsingService{client: c}
	c.MasterAccount = &MasterAccountService{client: c}
	c.Notes = &NotesService{client: c}
	c.Payments = &PaymentsService{client: c}
	c.Processes = &ProcessesService{client: c}
	c.Program = &ProgramService{client: c}
	c.Reward = &RewardService{client: c}
	c.Senders = &SendersService{client: c}
	c.SMSCampaigns = &SMSCampaignsService{client: c}
	c.SMSTemplates = &SMSTemplatesService{client: c}
	c.Tasks = &TasksService{client: c}
	c.Tier = &TierService{client: c}
	c.TransactionalEmails = &TransactionalEmailsService{client: c}
	c.TransactionalSMS = &TransactionalSMSService{client: c}
	c.TransactionalWhatsApp = &TransactionalWhatsAppService{client: c}
	c.Users = &UsersService{client: c}
	c.Wallet = &WalletService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.WhatsAppCampaigns = &WhatsAppCampaignsService{client: c}
	return c, nil
}
