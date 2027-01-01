package orkesio

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the Orkesio API.
type Client struct {
	// Server provides server health and administrative control operations.
	Server *ServerService
	// Inboxes provides server-level inbox administration operations (admintoken).
	Inboxes *InboxesService
	// Inbox provides inbox lifecycle, connection, and inbox-group operations.
	Inbox *InboxService
	// Accesses provides scoped access token management operations (preview).
	Accesses *AccessesService
	// Account provides WhatsApp account privacy, devices, sync, and limit operations.
	Account *AccountService
	// Proxy provides inbox proxy configuration and region listing operations.
	Proxy *ProxyService
	// Profile provides WhatsApp profile update operations.
	Profile *ProfileService
	// Chatwoot provides native Chatwoot integration configuration operations.
	Chatwoot *ChatwootService
	// Messages provides message sending, listing, actions, media, and receipts.
	Messages *MessagesService
	// Queue provides send queue inspection, clearing, and delay configuration.
	Queue *QueueService
	// Events provides real-time SSE event streaming (GET /events).
	Events *EventsService
	// Webhooks provides inbox and global server webhook management operations.
	Webhooks *WebhooksService
	// Chats provides conversation listing, updates, presence, and history sync.
	Chats *ChatsService
	// Blocks provides contact blocking and unblocking operations.
	Blocks *BlocksService
	// Contacts provides address-book contact listing, saving, and removal.
	Contacts *ContactsService
	// Numbers provides WhatsApp number verification operations.
	Numbers *NumbersService
	// Leads provides Orkesio CRM leads, custom fields, and tags operations.
	Leads *LeadsService
	// Labels provides WhatsApp Business label management and synchronization.
	Labels *LabelsService
	// Groups provides WhatsApp group and community management operations.
	Groups *GroupsService
	// StatusPosts provides WhatsApp Status listing and publishing operations.
	StatusPosts *StatusPostsService
	// Calls provides WhatsApp voice/video call REST operations.
	Calls *CallsService
	// Replies provides Orkesio quick-reply management operations.
	Replies *RepliesService
	// Campaigns provides bulk messaging campaign management operations.
	Campaigns *CampaignsService
	// Newsletters provides WhatsApp Channels (newsletters) operations.
	Newsletters *NewslettersService
	// Business provides WhatsApp Business profile and catalog operations.
	Business *BusinessService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// token is the inbox main token or scoped access token.
	token Secret
	// inboxID is the target inbox identifier sent in the "inboxid" header.
	inboxID string
	// adminToken is the server administrator token sent only in "admintoken".
	adminToken Secret
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures on safe methods.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}

// NewClient constructs a new [Client] configured with opts. A base URL must be
// supplied via [WithBaseURL]; otherwise [ErrMissingBaseURL] is returned. It
// never mutates any [*http.Client] supplied via [WithHTTPClient] and never uses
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
			return nil, errors.New("orkesio: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	if cfg.baseURL == nil {
		return nil, ErrMissingBaseURL
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	c := &Client{
		baseURL:          cfg.baseURL,
		token:            cfg.token,
		inboxID:          cfg.inboxID,
		adminToken:       cfg.adminToken,
		httpClient:       cloneHTTPClient(cfg.httpClient),
		timeout:          cfg.timeout,
		userAgent:        cfg.userAgent,
		headers:          headers,
		retry:            cfg.retry,
		logger:           cfg.logger,
		maxResponseBytes: cfg.maxResponseBytes,
		now:              cfg.now,
	}
	c.initServices()
	return c, nil
}

// ForInbox returns a shallow copy of c targeting inboxID, sharing the
// underlying HTTP transport and credentials without mutating c.
func (c *Client) ForInbox(inboxID string) (*Client, error) {
	if !isValidHeaderValue(inboxID) || strings.TrimSpace(inboxID) == "" {
		return nil, errors.New("orkesio: invalid inbox ID")
	}
	clone := *c
	clone.inboxID = strings.TrimSpace(inboxID)
	if c.headers != nil {
		clone.headers = c.headers.Clone()
	}
	clone.initServices()
	return &clone, nil
}

// initServices binds all service handles on c.
func (c *Client) initServices() {
	c.Server = &ServerService{client: c}
	c.Inboxes = &InboxesService{client: c}
	c.Inbox = &InboxService{client: c}
	c.Accesses = &AccessesService{client: c}
	c.Account = &AccountService{client: c}
	c.Proxy = &ProxyService{client: c}
	c.Profile = &ProfileService{client: c}
	c.Chatwoot = &ChatwootService{client: c}
	c.Messages = &MessagesService{client: c}
	c.Queue = &QueueService{client: c}
	c.Events = &EventsService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.Chats = &ChatsService{client: c}
	c.Blocks = &BlocksService{client: c}
	c.Contacts = &ContactsService{client: c}
	c.Numbers = &NumbersService{client: c}
	c.Leads = &LeadsService{client: c}
	c.Labels = &LabelsService{client: c}
	c.Groups = &GroupsService{client: c}
	c.StatusPosts = &StatusPostsService{client: c}
	c.Calls = &CallsService{client: c}
	c.Replies = &RepliesService{client: c}
	c.Campaigns = &CampaignsService{client: c}
	c.Newsletters = &NewslettersService{client: c}
	c.Business = &BusinessService{client: c}
}
