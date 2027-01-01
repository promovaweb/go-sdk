package mautic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"net/http"
	"strings"
)

// CampaignEvent represents a Mautic campaign event node or event log entry.
type CampaignEvent struct {
	// ID is the event identifier.
	ID FlexInt `json:"id"`
	// Name is the event name.
	Name string `json:"name"`
	// Description is the event description.
	Description string `json:"description"`
	// Type is the Mautic event type key (for example, "email.send").
	Type string `json:"type"`
	// EventType is the event category ("action", "decision", or "condition").
	EventType string `json:"eventType"`
	// Order is the event execution order.
	Order FlexInt `json:"order"`
	// TriggerMode is the trigger timing mode ("immediate", "interval", "date").
	TriggerMode string `json:"triggerMode"`
	// TriggerDate is the scheduled trigger timestamp when TriggerMode is "date".
	TriggerDate Timestamp `json:"triggerDate"`
	// TriggerInterval is the numeric delay interval.
	TriggerInterval FlexInt `json:"triggerInterval"`
	// TriggerIntervalUnit is the delay unit ("i", "h", "d", "m", "y").
	TriggerIntervalUnit string `json:"triggerIntervalUnit"`
	// Properties holds raw event-type-specific configuration.
	Properties json.RawMessage `json:"properties"`
	// Channel is the associated channel name, if any.
	Channel string `json:"channel"`
	// ChannelID is the associated channel entity ID, if any.
	ChannelID FlexInt `json:"channelId"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (e *CampaignEvent) UnmarshalJSON(data []byte) error {
	type alias CampaignEvent
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [CampaignEvent.Extra]
// without overwriting known fields.
func (e CampaignEvent) MarshalJSON() ([]byte, error) {
	type alias CampaignEvent
	return marshalWithExtra(alias(e), e.Extra)
}

// CampaignEventInput holds fields for creating, updating, or replacing a [CampaignEvent].
type CampaignEventInput struct {
	// ID is used in batch edit payloads to identify the target event.
	ID *int `json:"id,omitempty"`
	// Name sets the event name.
	Name *string `json:"name,omitempty"`
	// Description sets the event description.
	Description *string `json:"description,omitempty"`
	// Type sets the Mautic event type key.
	Type *string `json:"type,omitempty"`
	// EventType sets the event category ("action", "decision", "condition").
	EventType *string `json:"eventType,omitempty"`
	// Order sets the event execution order.
	Order *int `json:"order,omitempty"`
	// TriggerMode sets the trigger timing mode.
	TriggerMode *string `json:"triggerMode,omitempty"`
	// TriggerDate sets the scheduled trigger timestamp string.
	TriggerDate *string `json:"triggerDate,omitempty"`
	// TriggerInterval sets the numeric delay interval.
	TriggerInterval *int `json:"triggerInterval,omitempty"`
	// TriggerIntervalUnit sets the delay unit.
	TriggerIntervalUnit *string `json:"triggerIntervalUnit,omitempty"`
	// Properties sets raw event-specific properties.
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields when round-tripping events.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].
func (e *CampaignEventInput) UnmarshalJSON(data []byte) error {
	type alias CampaignEventInput
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON implements [json.Marshaler], preserving [CampaignEventInput.Extra]
// without overwriting known fields.
func (e CampaignEventInput) MarshalJSON() ([]byte, error) {
	type alias CampaignEventInput
	return marshalWithExtra(alias(e), e.Extra)
}

// CampaignEventLogEditInput holds fields for editing or rescheduling a
// contact's campaign event log via PUT /api/campaigns/events/{eventId}/contact/{contactId}/edit.
type CampaignEventLogEditInput struct {
	// EventID is the campaign event ID (used in batch payloads).
	EventID *int `json:"eventId,omitempty"`
	// ContactID is the contact ID (used in batch payloads).
	ContactID *int `json:"contactId,omitempty"`
	// TriggerDate sets or reschedules the trigger timestamp.
	TriggerDate *string `json:"triggerDate,omitempty"`
	// DateTriggered records when the event was triggered.
	DateTriggered *string `json:"dateTriggered,omitempty"`
	// IsScheduled indicates whether the event log is scheduled.
	IsScheduled *bool `json:"isScheduled,omitempty"`
	// NonActionPathTaken indicates whether the negative branch was taken.
	NonActionPathTaken *bool `json:"nonActionPathTaken,omitempty"`
	// Metadata holds arbitrary log metadata.
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

// Campaign represents a Mautic marketing automation campaign.
type Campaign struct {
	// ID is the campaign identifier.
	ID FlexInt `json:"id"`
	// Name is the campaign name.
	Name string `json:"name"`
	// Description is the campaign description.
	Description string `json:"description"`
	// IsPublished indicates whether the campaign is published.
	IsPublished bool `json:"isPublished"`
	// PublishUp is the scheduled start timestamp.
	PublishUp Timestamp `json:"publishUp"`
	// PublishDown is the scheduled end timestamp.
	PublishDown Timestamp `json:"publishDown"`
	// AllowRestart indicates whether contacts can re-enter the campaign.
	AllowRestart bool `json:"allowRestart"`
	// Events is the list of events belonging to the campaign.
	Events ListMap[CampaignEvent] `json:"events"`
	// Forms holds source forms attached to the campaign.
	Forms ListMap[FormSummary] `json:"forms"`
	// Lists holds source segments attached to the campaign.
	Lists ListMap[SegmentSummary] `json:"lists"`
	// Category holds the campaign category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the campaign was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the campaign was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (c *Campaign) UnmarshalJSON(data []byte) error {
	type alias Campaign
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// CampaignInput holds fields for creating, updating, or replacing a [Campaign].
type CampaignInput struct {
	// ID is used in batch edit payloads to identify the target campaign.
	ID *int `json:"id,omitempty"`
	// Name sets the campaign name.
	Name *string `json:"name,omitempty"`
	// Description sets the campaign description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the campaign is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// PublishUp sets the scheduled start timestamp string.
	PublishUp *string `json:"publishUp,omitempty"`
	// PublishDown sets the scheduled end timestamp string.
	PublishDown *string `json:"publishDown,omitempty"`
	// AllowRestart sets whether contacts can restart the campaign.
	AllowRestart *bool `json:"allowRestart,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
	// Events sets the campaign event definitions.
	Events []CampaignEventInput `json:"events,omitempty"`
	// Forms sets the source form references.
	Forms []FormRefInput `json:"forms,omitempty"`
	// Lists sets the source segment references.
	Lists []SegmentRefInput `json:"lists,omitempty"`
}

// CampaignsService provides access to Mautic campaign endpoints.
type CampaignsService struct {
	// crud implements the 10 standard campaign routes.
	crud entityCRUD[Campaign, CampaignInput]
	// client is the owning HTTP client for custom campaign routes.
	client *Client
}

// newCampaignsService constructs a [CampaignsService] bound to c.
func newCampaignsService(c *Client) *CampaignsService {
	return &CampaignsService{
		crud: entityCRUD[Campaign, CampaignInput]{
			client:      c,
			basePath:    []string{"api", "campaigns"},
			singularKey: "campaign",
			pluralKey:   "campaigns",
			codec:       campaignCodec(),
		},
		client: c,
	}
}

// List returns a single page of campaigns matching opts.
func (s *CampaignsService) List(ctx context.Context, opts ListOptions) (Page[Campaign], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all campaigns matching opts.
func (s *CampaignsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Campaign, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single campaign by ID.
func (s *CampaignsService) Get(ctx context.Context, id int) (Campaign, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new campaign.
func (s *CampaignsService) Create(ctx context.Context, in CampaignInput) (Campaign, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple campaigns in one request.
func (s *CampaignsService) BatchCreate(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of campaign id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new campaign if id
// does not exist. Prefer [CampaignsService.Update] (PATCH) for partial edits.
func (s *CampaignsService) Replace(ctx context.Context, id int, in CampaignInput) (Campaign, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to campaign id.
func (s *CampaignsService) Update(ctx context.Context, id int, in CampaignInput) (Campaign, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple campaigns.
//
// WARNING: Mautic PUT clears omitted fields and creates records when IDs do
// not exist. Prefer [CampaignsService.BatchUpdate] (PATCH) for partial edits.
func (s *CampaignsService) BatchReplace(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple campaigns.
func (s *CampaignsService) BatchUpdate(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes campaign id. Never retried automatically.
func (s *CampaignsService) Delete(ctx context.Context, id int) (Campaign, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all campaigns listed in ids. Never retried automatically.
func (s *CampaignsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Campaign], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// Contacts lists contacts currently belonging to campaign id.
func (s *CampaignsService) Contacts(ctx context.Context, id int, opts ListOptions) (Page[Contact], *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Page[Contact]{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "campaigns", idStr, "contacts"},
		query:        opts.toQuery(),
	}, &raw)
	if err != nil {
		return Page[Contact]{}, resp, err
	}
	return decodeEntityPage[Contact](raw, "contacts", resp)
}

// AddContact manually adds contact leadID to campaign id.
//
// WARNING: Adding a contact to a published campaign may immediately trigger
// automated emails, SMS messages, or webhooks for that person. Never retried
// automatically.
func (s *CampaignsService) AddContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	leadStr, err := formatEntityID(leadID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "campaigns", idStr, "contact", leadStr, "add"},
	}, &out)
	return out, resp, err
}

// RemoveContact removes contact leadID from campaign id.
func (s *CampaignsService) RemoveContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	leadStr, err := formatEntityID(leadID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "campaigns", idStr, "contact", leadStr, "remove"},
	}, &out)
	return out, resp, err
}

// Clone creates a duplicate of campaignID.
func (s *CampaignsService) Clone(ctx context.Context, campaignID int) (Campaign, *Response, error) {
	idStr, err := formatEntityID(campaignID)
	if err != nil {
		return Campaign{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "campaigns", "clone", idStr},
	}, &raw)
	if err != nil {
		return Campaign{}, resp, err
	}
	return decodeSingleEntity[Campaign](raw, "campaign", resp, true)
}

// Export streams the exported campaign archive for campaignID into dst using
// idle timeout and per-call size limiting.
func (s *CampaignsService) Export(ctx context.Context, campaignID int, dst io.Writer, opts DownloadOptions) (int64, *Response, error) {
	idStr, err := formatEntityID(campaignID)
	if err != nil {
		return 0, nil, err
	}
	return s.client.doStreamDownload(ctx, []string{"api", "campaigns", "export", idStr}, dst, opts)
}

// Import uploads a campaign export archive to POST /api/campaigns/import.
func (s *CampaignsService) Import(ctx context.Context, in UploadInput) (SuccessResponse, *Response, error) {
	var out SuccessResponse
	resp, err := s.client.doMultipartUpload(ctx, []string{"api", "campaigns", "import"}, in, &out)
	return out, resp, err
}

// CampaignEventsService provides access to Mautic campaign event endpoints.
type CampaignEventsService struct {
	// crud implements the 10 standard campaign event routes.
	crud entityCRUD[CampaignEvent, CampaignEventInput]
	// client is the owning HTTP client for custom campaign event routes.
	client *Client
}

// newCampaignEventsService constructs a [CampaignEventsService] bound to c.
func newCampaignEventsService(c *Client) *CampaignEventsService {
	return &CampaignEventsService{
		crud: entityCRUD[CampaignEvent, CampaignEventInput]{
			client:      c,
			basePath:    []string{"api", "campaigns", "events"},
			singularKey: "event",
			pluralKey:   "events",
			codec:       campaignEventCodec(),
		},
		client: c,
	}
}

// List returns a single page of campaign events matching opts.
func (s *CampaignEventsService) List(ctx context.Context, opts ListOptions) (Page[CampaignEvent], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all campaign events matching opts.
func (s *CampaignEventsService) All(ctx context.Context, opts ListOptions) iter.Seq2[CampaignEvent, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single campaign event by ID.
func (s *CampaignEventsService) Get(ctx context.Context, id int) (CampaignEvent, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new campaign event.
func (s *CampaignEventsService) Create(ctx context.Context, in CampaignEventInput) (CampaignEvent, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple campaign events in one request.
func (s *CampaignEventsService) BatchCreate(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of campaign event id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new record if id
// does not exist. Prefer [CampaignEventsService.Update] (PATCH) for partial edits.
func (s *CampaignEventsService) Replace(ctx context.Context, id int, in CampaignEventInput) (CampaignEvent, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to campaign event id.
func (s *CampaignEventsService) Update(ctx context.Context, id int, in CampaignEventInput) (CampaignEvent, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple campaign events.
func (s *CampaignEventsService) BatchReplace(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple campaign events.
func (s *CampaignEventsService) BatchUpdate(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes campaign event id. Never retried automatically.
func (s *CampaignEventsService) Delete(ctx context.Context, id int) (CampaignEvent, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all campaign events listed in ids. Never retried automatically.
func (s *CampaignEventsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[CampaignEvent], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// ListByContact lists campaign event logs for contactID across all campaigns.
func (s *CampaignEventsService) ListByContact(ctx context.Context, contactID int, opts ListOptions) (Page[CampaignEvent], *Response, error) {
	cidStr, err := formatEntityID(contactID)
	if err != nil {
		return Page[CampaignEvent]{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "campaigns", "events", "contact", cidStr},
		query:        opts.toQuery(),
	}, &raw)
	if err != nil {
		return Page[CampaignEvent]{}, resp, err
	}
	return decodeEntityPage[CampaignEvent](raw, "events", resp)
}

// ListByCampaignAndContact lists campaign event logs for contactID within campaignID.
func (s *CampaignEventsService) ListByCampaignAndContact(ctx context.Context, campaignID, contactID int, opts ListOptions) (Page[CampaignEvent], *Response, error) {
	campStr, err := formatEntityID(campaignID)
	if err != nil {
		return Page[CampaignEvent]{}, nil, err
	}
	cidStr, err := formatEntityID(contactID)
	if err != nil {
		return Page[CampaignEvent]{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "campaigns", campStr, "events", "contact", cidStr},
		query:        opts.toQuery(),
	}, &raw)
	if err != nil {
		return Page[CampaignEvent]{}, resp, err
	}
	return decodeEntityPage[CampaignEvent](raw, "events", resp)
}

// EditContactLog edits or reschedules a contact's campaign event log via PUT.
//
// WARNING: Mautic PUT overwrites omitted fields. Never retried automatically.
func (s *CampaignEventsService) EditContactLog(ctx context.Context, eventID, contactID int, in CampaignEventLogEditInput) (CampaignEvent, *Response, error) {
	evStr, err := formatEntityID(eventID)
	if err != nil {
		return CampaignEvent{}, nil, err
	}
	cidStr, err := formatEntityID(contactID)
	if err != nil {
		return CampaignEvent{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"api", "campaigns", "events", evStr, "contact", cidStr, "edit"},
		body:         in,
	}, &raw)
	if err != nil {
		return CampaignEvent{}, resp, err
	}
	return decodeSingleEntity[CampaignEvent](raw, "event", resp, true)
}

// Email represents a Mautic email template or segment broadcast email.
type Email struct {
	// ID is the email identifier.
	ID FlexInt `json:"id"`
	// Name is the internal email name.
	Name string `json:"name"`
	// Subject is the email subject line.
	Subject string `json:"subject"`
	// FromAddress is the sender email address.
	FromAddress string `json:"fromAddress"`
	// FromName is the sender display name.
	FromName string `json:"fromName"`
	// ReplyToAddress is the reply-to email address.
	ReplyToAddress string `json:"replyToAddress"`
	// CustomHTML is the HTML body of the email.
	CustomHTML string `json:"customHtml"`
	// PlainText is the plain-text body of the email.
	PlainText string `json:"plainText"`
	// EmailType is either "template" or "list" (segment broadcast).
	EmailType string `json:"emailType"`
	// Language is the locale code (e.g. "pt_BR", "en").
	Language string `json:"language"`
	// IsPublished indicates whether the email is published.
	IsPublished bool `json:"isPublished"`
	// PublishUp is the scheduled start timestamp.
	PublishUp Timestamp `json:"publishUp"`
	// PublishDown is the scheduled end timestamp.
	PublishDown Timestamp `json:"publishDown"`
	// ReadCount is the number of opens recorded.
	ReadCount FlexInt `json:"readCount"`
	// SentCount is the number of sends recorded.
	SentCount FlexInt `json:"sentCount"`
	// Lists holds target segments attached to the email.
	Lists ListMap[SegmentSummary] `json:"lists"`
	// Category holds the email category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the email was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the email was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (e *Email) UnmarshalJSON(data []byte) error {
	type alias Email
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// EmailInput holds fields for creating, updating, or replacing an [Email].
type EmailInput struct {
	// ID is used in batch edit payloads to identify the target email.
	ID *int `json:"id,omitempty"`
	// Name sets the internal email name.
	Name *string `json:"name,omitempty"`
	// Subject sets the email subject line.
	Subject *string `json:"subject,omitempty"`
	// FromAddress sets the sender email address.
	FromAddress *string `json:"fromAddress,omitempty"`
	// FromName sets the sender display name.
	FromName *string `json:"fromName,omitempty"`
	// ReplyToAddress sets the reply-to email address.
	ReplyToAddress *string `json:"replyToAddress,omitempty"`
	// CustomHTML sets the HTML body.
	CustomHTML *string `json:"customHtml,omitempty"`
	// PlainText sets the plain-text body.
	PlainText *string `json:"plainText,omitempty"`
	// EmailType sets "template" or "list".
	EmailType *string `json:"emailType,omitempty"`
	// Language sets the locale code.
	Language *string `json:"language,omitempty"`
	// IsPublished sets whether the email is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// PublishUp sets the scheduled start timestamp string.
	PublishUp *string `json:"publishUp,omitempty"`
	// PublishDown sets the scheduled end timestamp string.
	PublishDown *string `json:"publishDown,omitempty"`
	// Lists sets target segment IDs for broadcast emails.
	Lists []int `json:"lists,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// EmailSendContactInput holds optional tokens and asset attachments when
// sending an email to a single contact.
type EmailSendContactInput struct {
	// Tokens maps placeholder token keys to replacement values.
	Tokens map[string]string `json:"tokens,omitempty"`
	// AssetAttachments lists asset IDs to attach to the sent email.
	AssetAttachments []int `json:"assetAttachments,omitempty"`
}

// EmailSendBroadcastResponse holds the result of sending a segment broadcast email.
type EmailSendBroadcastResponse struct {
	// Success reports whether the broadcast send succeeded.
	Success bool `json:"success"`
	// SentCount is the number of emails queued or sent.
	SentCount FlexInt `json:"sentCount"`
	// FailedRecipients is the number of failed recipient deliveries.
	FailedRecipients FlexInt `json:"failedRecipients"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *EmailSendBroadcastResponse) UnmarshalJSON(data []byte) error {
	type alias EmailSendBroadcastResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// EmailsService provides access to Mautic email endpoints.
type EmailsService struct {
	// crud implements the 10 standard email routes.
	crud entityCRUD[Email, EmailInput]
	// client is the owning HTTP client for custom email routes.
	client *Client
}

// newEmailsService constructs an [EmailsService] bound to c.
func newEmailsService(c *Client) *EmailsService {
	return &EmailsService{
		crud: entityCRUD[Email, EmailInput]{
			client:      c,
			basePath:    []string{"api", "emails"},
			singularKey: "email",
			pluralKey:   "emails",
			codec:       emailCodec(),
		},
		client: c,
	}
}

// List returns a single page of emails matching opts.
func (s *EmailsService) List(ctx context.Context, opts ListOptions) (Page[Email], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all emails matching opts.
func (s *EmailsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Email, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single email by ID.
func (s *EmailsService) Get(ctx context.Context, id int) (Email, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new email.
func (s *EmailsService) Create(ctx context.Context, in EmailInput) (Email, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple emails in one request.
func (s *EmailsService) BatchCreate(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of email id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new email if id does
// not exist. Prefer [EmailsService.Update] (PATCH) for partial edits.
func (s *EmailsService) Replace(ctx context.Context, id int, in EmailInput) (Email, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to email id.
func (s *EmailsService) Update(ctx context.Context, id int, in EmailInput) (Email, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple emails.
func (s *EmailsService) BatchReplace(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple emails.
func (s *EmailsService) BatchUpdate(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes email id. Never retried automatically.
func (s *EmailsService) Delete(ctx context.Context, id int) (Email, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all emails listed in ids. Never retried automatically.
func (s *EmailsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Email], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// SendToContact sends template email id to contact leadID.
//
// WARNING: Sends a real email to a person. Never retried automatically and
// returns [*AcceptedWriteError] if the 2xx response cannot be decoded.
func (s *EmailsService) SendToContact(ctx context.Context, id, leadID int, in *EmailSendContactInput) (SuccessResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	leadStr, err := formatEntityID(leadID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "emails", idStr, "contact", leadStr, "send"},
		body:         in,
	}, &out)
	return out, resp, err
}

// SendBroadcast triggers a mass broadcast send of segment email id to all
// contacts in its attached segments.
//
// WARNING: Triggers a mass email broadcast to real people. Never retried
// automatically and returns [*AcceptedWriteError] if the 2xx response cannot
// be decoded.
func (s *EmailsService) SendBroadcast(ctx context.Context, id int) (EmailSendBroadcastResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return EmailSendBroadcastResponse{}, nil, err
	}
	var out EmailSendBroadcastResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "emails", idStr, "send"},
	}, &out)
	return out, resp, err
}

// RecordReply records a reply event for an email identified by trackingHash.
func (s *EmailsService) RecordReply(ctx context.Context, trackingHash string) (SuccessResponse, *Response, error) {
	if strings.TrimSpace(trackingHash) == "" {
		return SuccessResponse{}, nil, errors.New("mautic: tracking hash must not be empty")
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "emails", "reply", trackingHash},
	}, &out)
	return out, resp, err
}
