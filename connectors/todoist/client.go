package todoist

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the Todoist API v1
// (REST v1 and Sync v1).
type Client struct {
	// Tasks provides all 12 Todoist API v1 task operations.
	Tasks *TasksService
	// Projects provides all 16 Todoist API v1 project operations.
	Projects *ProjectsService
	// Sections provides all 9 Todoist API v1 section operations.
	Sections *SectionsService
	// Labels provides all 9 Todoist API v1 label operations.
	Labels *LabelsService
	// Comments provides all 7 Todoist API v1 comment operations.
	Comments *CommentsService
	// Folders provides all 5 Todoist API v1 workspace folder operations.
	Folders *FoldersService
	// Reminders provides all 5 Todoist API v1 time-based reminder operations.
	Reminders *RemindersService
	// LocationReminders provides all 5 Todoist API v1 location reminder operations.
	LocationReminders *LocationRemindersService
	// Uploads provides Todoist API v1 file upload and deletion operations.
	Uploads *UploadsService
	// User provides Todoist API v1 user profile, productivity stats, and
	// notification setting operations.
	User *UserService
	// Authorization provides Todoist API v1 REST token revocation and personal
	// token migration operations.
	Authorization *AuthorizationService
	// Activity provides Todoist API v1 activity log operations.
	Activity *ActivityService
	// Backups provides Todoist API v1 account backup listing and streaming
	// download operations.
	Backups *BackupsService
	// Filters provides Todoist API v1 REST filter deletion (creating, listing,
	// and updating filters are performed through Sync).
	Filters *FiltersService
	// IDs provides Todoist API v1 legacy ID mapping translation.
	IDs *IDsService
	// Emails provides Todoist API v1 forwarding email operations.
	Emails *EmailsService
	// Workspaces provides all 19 Todoist API v1 workspace operations.
	Workspaces *WorkspacesService
	// Templates provides all 17 Todoist API v1 template operations.
	Templates *TemplatesService
	// Billing provides all 7 Todoist API v1 payment and usage billing operations.
	Billing *BillingService
	// Sync provides POST /api/v1/sync incremental reads and batched command writes.
	Sync *SyncService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context for JSON calls.
	timeout time.Duration
	// idleTimeout is the inactivity timeout for streaming uploads and downloads.
	idleTimeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures on safe requests.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any non-streaming response body.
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
			return nil, errors.New("todoist: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	return newClientFromConfig(cfg)
}

// newClientFromConfig validates the effective base URL from cfg (defaulting to
// https://api.todoist.com when no explicit base URL was supplied) and
// constructs a [Client] with all services attached.
func newClientFromConfig(cfg config) (*Client, error) {
	if cfg.baseURL == nil {
		cfg.baseURL = &url.URL{Scheme: "https", Host: "api.todoist.com"}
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
		idleTimeout:      cfg.idleTimeout,
		userAgent:        cfg.userAgent,
		headers:          headers,
		retry:            cfg.retry,
		logger:           cfg.logger,
		maxResponseBytes: cfg.maxResponseBytes,
		now:              cfg.now,
	}
	c.Tasks = &TasksService{client: c}
	c.Projects = &ProjectsService{client: c}
	c.Sections = &SectionsService{client: c}
	c.Labels = &LabelsService{client: c}
	c.Comments = &CommentsService{client: c}
	c.Folders = &FoldersService{client: c}
	c.Reminders = &RemindersService{client: c}
	c.LocationReminders = &LocationRemindersService{client: c}
	c.Uploads = &UploadsService{client: c}
	c.User = &UserService{client: c}
	c.Authorization = &AuthorizationService{client: c}
	c.Activity = &ActivityService{client: c}
	c.Backups = &BackupsService{client: c}
	c.Filters = &FiltersService{client: c}
	c.IDs = &IDsService{client: c}
	c.Emails = &EmailsService{client: c}
	c.Workspaces = &WorkspacesService{client: c}
	c.Templates = &TemplatesService{client: c}
	c.Billing = &BillingService{client: c}
	c.Sync = &SyncService{client: c}
	return c, nil
}
