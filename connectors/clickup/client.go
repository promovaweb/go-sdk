package clickup

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the ClickUp Public
// APIs v2 and v3.
type Client struct {
	// Auth provides operations for ClickUp Auth endpoints.
	Auth *AuthService
	// Workspaces provides operations for ClickUp Workspaces (teams in API v2).
	Workspaces *WorkspacesService
	// Spaces provides operations for ClickUp Spaces endpoints.
	Spaces *SpacesService
	// Folders provides operations for ClickUp Folders endpoints.
	Folders *FoldersService
	// Lists provides operations for ClickUp Lists endpoints.
	Lists *ListsService
	// Tasks provides operations for ClickUp Tasks endpoints.
	Tasks *TasksService
	// Checklists provides operations for ClickUp Checklists endpoints.
	Checklists *ChecklistsService
	// Tags provides operations for ClickUp Tags endpoints.
	Tags *TagsService
	// CustomFields provides operations for ClickUp CustomFields endpoints.
	CustomFields *CustomFieldsService
	// Comments provides operations for ClickUp Comments endpoints.
	Comments *CommentsService
	// Attachments provides operations for ClickUp Attachments endpoints.
	Attachments *AttachmentsService
	// Views provides operations for ClickUp Views endpoints.
	Views *ViewsService
	// Goals provides operations for ClickUp Goals endpoints.
	Goals *GoalsService
	// Templates provides operations for ClickUp Templates endpoints.
	Templates *TemplatesService
	// TimeTracking provides operations for ClickUp TimeTracking endpoints.
	TimeTracking *TimeTrackingService
	// Users provides operations for ClickUp Users endpoints.
	Users *UsersService
	// Guests provides operations for ClickUp Guests endpoints.
	Guests *GuestsService
	// Groups provides operations for ClickUp Groups endpoints.
	Groups *GroupsService
	// Webhooks provides operations for ClickUp Webhooks endpoints.
	Webhooks *WebhooksService
	// Docs provides operations for ClickUp Docs endpoints.
	Docs *DocsService
	// Chat provides operations for ClickUp Chat endpoints.
	Chat *ChatService
	// PersonalPriorities provides operations for ClickUp PersonalPriorities endpoints.
	PersonalPriorities *PersonalPrioritiesService
	// ACLs provides operations for ClickUp ACLs endpoints.
	ACLs *ACLsService
	// PeopleFields provides operations for ClickUp PeopleFields endpoints.
	PeopleFields *PeopleFieldsService
	// AI provides operations for ClickUp AI endpoints.
	AI *AIService
	// AuditLogs provides operations for ClickUp AuditLogs endpoints.
	AuditLogs *AuditLogsService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// uploadIdleTimeout is the inactivity timeout for streaming file uploads.
	uploadIdleTimeout time.Duration
	// errorReadTimeout bounds reading error bodies and draining connections.
	errorReadTimeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures on GET and HEAD.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and rate limit calculations.
	now func() time.Time
}

// NewClient constructs a new [Client] configured with opts. It never mutates
// any [*http.Client] supplied via [WithHTTPClient] and never uses
// [http.DefaultClient].
func NewClient(opts ...Option) (*Client, error) {
	cfg := config{
		timeout:           defaultTimeout,
		uploadIdleTimeout: defaultUploadIdleTimeout,
		errorReadTimeout:  defaultErrorReadTimeout,
		userAgent:         defaultUserAgentPrefix + Version,
		retry:             DefaultRetryPolicy(),
		maxResponseBytes:  defaultMaxResponseBytes,
		now:               time.Now,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("clickup: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	return newClientFromConfig(cfg)
}

// newClientFromConfig validates the effective base URL from cfg and
// constructs a [Client] with all v2 and v3 services initialized.
func newClientFromConfig(cfg config) (*Client, error) {
	if cfg.baseURL == nil {
		cfg.baseURL = &url.URL{
			Scheme: "https",
			Host:   "api.clickup.com",
		}
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	c := &Client{
		baseURL:           cfg.baseURL,
		httpClient:        cloneHTTPClient(cfg.httpClient),
		auth:              cfg.auth,
		timeout:           cfg.timeout,
		uploadIdleTimeout: cfg.uploadIdleTimeout,
		errorReadTimeout:  cfg.errorReadTimeout,
		userAgent:         cfg.userAgent,
		headers:           headers,
		retry:             cfg.retry,
		logger:            cfg.logger,
		maxResponseBytes:  cfg.maxResponseBytes,
		now:               cfg.now,
	}
	c.Auth = &AuthService{client: c}
	c.Workspaces = &WorkspacesService{client: c}
	c.Spaces = &SpacesService{client: c}
	c.Folders = &FoldersService{client: c}
	c.Lists = &ListsService{client: c}
	c.Tasks = &TasksService{client: c}
	c.Checklists = &ChecklistsService{client: c}
	c.Tags = &TagsService{client: c}
	c.CustomFields = &CustomFieldsService{client: c}
	c.Comments = &CommentsService{client: c}
	c.Attachments = &AttachmentsService{client: c}
	c.Views = &ViewsService{client: c}
	c.Goals = &GoalsService{client: c}
	c.Templates = &TemplatesService{client: c}
	c.TimeTracking = &TimeTrackingService{client: c}
	c.Users = &UsersService{client: c}
	c.Guests = &GuestsService{client: c}
	c.Groups = &GroupsService{client: c}
	c.Webhooks = &WebhooksService{client: c}
	c.Docs = &DocsService{client: c}
	c.Chat = &ChatService{client: c}
	c.PersonalPriorities = &PersonalPrioritiesService{client: c}
	c.ACLs = &ACLsService{client: c}
	c.PeopleFields = &PeopleFieldsService{client: c}
	c.AI = &AIService{client: c}
	c.AuditLogs = &AuditLogsService{client: c}
	return c, nil
}
