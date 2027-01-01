package mautic

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// Client is a safe-for-concurrent-use HTTP client for the Mautic REST API v1
// (Mautic 5, 6, and 7).
type Client struct {
	// Contacts provides operations on Mautic contacts, DNC, UTM tags, points, and activity.
	Contacts *ContactsService
	// Segments provides operations on Mautic segments (lists) and contact membership.
	Segments *SegmentsService
	// Campaigns provides operations on Mautic campaigns, membership, cloning, export, and import.
	Campaigns *CampaignsService
	// CampaignEvents provides operations on Mautic campaign events and contact event logs.
	CampaignEvents *CampaignEventsService
	// Emails provides operations on Mautic emails, transactional sends, broadcasts, and replies.
	Emails *EmailsService
	// Forms provides operations on Mautic forms, submissions, fields, and actions.
	Forms *FormsService
	// Companies provides operations on Mautic companies and contact associations.
	Companies *CompaniesService
	// Points provides operations on Mautic point actions and action types.
	Points *PointsService
	// PointTriggers provides operations on Mautic point triggers and trigger events.
	PointTriggers *PointTriggersService
	// PointGroups provides operations on Mautic multi-score point groups.
	PointGroups *PointGroupsService
	// PointInsights provides operations on Mautic point insights.
	PointInsights *PointInsightsService
	// Tags provides operations on Mautic tags.
	Tags *TagsService
	// Webhooks provides operations on Mautic webhook subscriptions and available triggers.
	Webhooks *WebhooksService
	// Fields provides operations on custom contact and company fields.
	Fields *FieldsService
	// Notes provides operations on contact notes.
	Notes *NotesService
	// Stages provides operations on lifecycle stages and contact membership.
	Stages *StagesService
	// Categories provides operations on Mautic categories.
	Categories *CategoriesService
	// Devices provides operations on tracked contact devices.
	Devices *DevicesService
	// Projects provides operations on Mautic 7+ projects.
	Projects *ProjectsService
	// Assets provides operations on downloadable trackable assets.
	Assets *AssetsService
	// Pages provides operations on landing pages.
	Pages *PagesService
	// DynamicContents provides operations on dynamic web content slots.
	DynamicContents *DynamicContentsService
	// SMSes provides operations on SMS messages and contact SMS delivery.
	SMSes *SMSesService
	// Reports provides operations on Mautic reports.
	Reports *ReportsService
	// Stats provides read-only queries against Mautic statistics tables.
	Stats *StatsService
	// Users provides operations on Mautic users, current user lookup, and permission checks.
	Users *UsersService
	// Roles provides operations on Mautic access roles.
	Roles *RolesService
	// Files provides listing, multipart upload, and deletion of Mautic files.
	Files *FilesService
	// Themes provides listing, ZIP download, ZIP upload, and deletion of Mautic themes.
	Themes *ThemesService
	// Dashboard provides dashboard widget types and widget data queries.
	Dashboard *DashboardService
	// Messages provides operations on marketing messages.
	Messages *MessagesService
	// Notifications provides operations on web/mobile notifications.
	Notifications *NotificationsService
	// Focus provides operations on Focus items and JS generation.
	Focus *FocusService
	// Tweets provides operations on social tweets.
	Tweets *TweetsService

	// baseURL is the validated Mautic root URL including any subpath prefix.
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
	// retry controls automatic retries for transient failures on safe reads.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
	// newRequest builds an *http.Request; defaults to http.NewRequestWithContext.
	newRequest func(ctx context.Context, method, url string, body io.Reader) (*http.Request, error)
}

// NewClient constructs a new [Client] configured with opts. Because Mautic is
// self-hosted, [WithBaseURL] is required; omitting it returns
// [ErrMissingBaseURL]. NewClient never mutates any [*http.Client] supplied via
// [WithHTTPClient] and never uses [http.DefaultClient].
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
			return nil, errors.New("mautic: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	if !cfg.hasBaseURL {
		return nil, ErrMissingBaseURL
	}
	baseURL, err := parseAndValidateBaseURL(cfg.rawBaseURL, cfg.allowInsecureHTTP)
	if err != nil {
		return nil, err
	}

	var headers http.Header
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}

	c := &Client{
		baseURL:          baseURL,
		httpClient:       cloneHTTPClient(cfg.httpClient),
		auth:             cfg.auth,
		timeout:          cfg.timeout,
		userAgent:        cfg.userAgent,
		headers:          headers,
		retry:            cfg.retry,
		logger:           cfg.logger,
		maxResponseBytes: cfg.maxResponseBytes,
		now:              cfg.now,
		newRequest:       http.NewRequestWithContext,
	}

	c.Contacts = newContactsService(c)
	c.Segments = newSegmentsService(c)
	c.Campaigns = newCampaignsService(c)
	c.CampaignEvents = newCampaignEventsService(c)
	c.Emails = newEmailsService(c)
	c.Forms = newFormsService(c)
	c.Companies = newCompaniesService(c)
	c.Points = newPointsService(c)
	c.PointTriggers = newPointTriggersService(c)
	c.PointGroups = newPointGroupsService(c)
	c.PointInsights = newPointInsightsService(c)
	c.Tags = newTagsService(c)
	c.Webhooks = newWebhooksService(c)
	c.Fields = newFieldsService(c)
	c.Notes = newNotesService(c)
	c.Stages = newStagesService(c)
	c.Categories = newCategoriesService(c)
	c.Devices = newDevicesService(c)
	c.Projects = newProjectsService(c)
	c.Assets = newAssetsService(c)
	c.Pages = newPagesService(c)
	c.DynamicContents = newDynamicContentsService(c)
	c.SMSes = newSMSesService(c)
	c.Reports = newReportsService(c)
	c.Stats = &StatsService{client: c}
	c.Users = newUsersService(c)
	c.Roles = newRolesService(c)
	c.Files = &FilesService{client: c}
	c.Themes = &ThemesService{client: c}
	c.Dashboard = &DashboardService{client: c}
	c.Messages = newMessagesService(c)
	c.Notifications = newNotificationsService(c)
	c.Focus = newFocusService(c)
	c.Tweets = newTweetsService(c)
	return c, nil
}
