package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// CampaignsService handles Application API campaign endpoints
// (/api/v1/accounts/{account_id}/campaigns).
type CampaignsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// CampaignAudienceItem identifies a recipient audience label or segment on a
// [Campaign].
type CampaignAudienceItem struct {
	// ID is the label or segment identifier.
	ID int64 `json:"id"`
	// Type is the audience resource type (for example, "Label").
	Type string `json:"type"`
}

// CampaignTriggerRules configures trigger conditions for ongoing website
// campaigns.
type CampaignTriggerRules struct {
	// URL is the website page URL that triggers the campaign.
	URL string `json:"url,omitempty"`
	// TimeOnPage is the delay in seconds before triggering the campaign.
	TimeOnPage int `json:"time_on_page,omitempty"`
}

// Campaign represents an outgoing or ongoing Chatwoot messaging campaign.
type Campaign struct {
	// ID is the campaign identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Title is the campaign title.
	Title string `json:"title"`
	// Description explains the campaign goal.
	Description string `json:"description,omitempty"`
	// Message is the message content delivered to matching contacts.
	Message string `json:"message"`
	// Enabled reports whether the campaign is active.
	Enabled bool `json:"enabled"`
	// CampaignType is "ongoing" or "one_off".
	CampaignType string `json:"campaign_type,omitempty"`
	// CampaignStatus is "active" or "completed".
	CampaignStatus string `json:"campaign_status,omitempty"`
	// Inbox holds the linked inbox metadata for the campaign.
	Inbox *Inbox `json:"inbox,omitempty"`
	// Audience holds recipient audience filter entries.
	Audience []CampaignAudienceItem `json:"audience,omitempty"`
	// TriggerRules holds trigger rules for ongoing website campaigns.
	TriggerRules *CampaignTriggerRules `json:"trigger_rules,omitempty"`
	// Sender holds the sender agent metadata when present.
	Sender *Agent `json:"sender,omitempty"`
	// TemplateParams holds template parameters for WhatsApp campaigns.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
	// ScheduledAt is when a one-off campaign is scheduled to run.
	ScheduledAt Timestamp `json:"scheduled_at,omitzero"`
	// StartedAt is when the campaign started running.
	StartedAt Timestamp `json:"started_at,omitzero"`
	// CompletedAt is when a one-off campaign finished.
	CompletedAt Timestamp `json:"completed_at,omitzero"`
	// TriggerOnlyDuringBusinessHours restricts ongoing campaign triggers to business hours.
	TriggerOnlyDuringBusinessHours bool `json:"trigger_only_during_business_hours,omitempty"`
	// CreatedAt is when the campaign was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the campaign was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Campaign] fields and preserves unknown JSON keys in Extra.
func (c *Campaign) UnmarshalJSON(data []byte) error {
	type alias Campaign
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [Campaign] fields merged with unknown fields preserved in Extra.
func (c Campaign) MarshalJSON() ([]byte, error) {
	type alias Campaign
	return marshalWithExtra(alias(c), c.Extra)
}

// campaignCreateEnvelope wraps [CampaignCreate] under the top-level "campaign"
// key required by POST /campaigns.
type campaignCreateEnvelope struct {
	// Campaign holds the campaign creation fields object.
	Campaign CampaignCreate `json:"campaign"`
}

// campaignUpdateEnvelope wraps [CampaignUpdate] under the top-level "campaign"
// key required by PATCH /campaigns/{id}.
type campaignUpdateEnvelope struct {
	// Campaign holds the campaign update fields object.
	Campaign CampaignUpdate `json:"campaign"`
}

// CampaignCreate holds input fields for [CampaignsService.Create].
type CampaignCreate struct {
	// Title is the campaign title.
	Title string `json:"title"`
	// Description is an optional campaign description.
	Description *string `json:"description,omitempty"`
	// Message is the message body delivered to recipients.
	Message string `json:"message"`
	// InboxID is the inbox used to deliver the campaign.
	InboxID int64 `json:"inbox_id"`
	// SenderID is the optional agent sender identifier.
	SenderID *int64 `json:"sender_id,omitempty"`
	// Enabled activates the campaign when true.
	Enabled *bool `json:"enabled,omitempty"`
	// ScheduledAt sets the Unix timestamp for one-off campaigns.
	ScheduledAt *int64 `json:"scheduled_at,omitempty"`
	// Audience defines recipient labels/segments.
	Audience []CampaignAudienceItem `json:"audience,omitempty"`
	// TriggerRules defines ongoing campaign trigger conditions.
	TriggerRules *CampaignTriggerRules `json:"trigger_rules,omitempty"`
	// TemplateParams holds WhatsApp Cloud template parameters for WhatsApp campaigns.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
	// TriggerOnlyDuringBusinessHours restricts triggers to business hours when true.
	TriggerOnlyDuringBusinessHours *bool `json:"trigger_only_during_business_hours,omitempty"`
}

// CampaignUpdate holds partial update fields for [CampaignsService.Update].
type CampaignUpdate struct {
	// Title updates the campaign title.
	Title *string `json:"title,omitempty"`
	// Description updates the campaign description.
	Description *string `json:"description,omitempty"`
	// Message updates the campaign message body.
	Message *string `json:"message,omitempty"`
	// InboxID updates the target inbox identifier.
	InboxID *int64 `json:"inbox_id,omitempty"`
	// SenderID updates the sender agent identifier.
	SenderID *int64 `json:"sender_id,omitempty"`
	// Enabled toggles campaign activation.
	Enabled *bool `json:"enabled,omitempty"`
	// ScheduledAt updates the scheduled Unix timestamp.
	ScheduledAt *int64 `json:"scheduled_at,omitempty"`
	// Audience updates the recipient audience.
	Audience []CampaignAudienceItem `json:"audience,omitempty"`
	// TriggerRules updates trigger conditions.
	TriggerRules *CampaignTriggerRules `json:"trigger_rules,omitempty"`
	// TemplateParams updates WhatsApp Cloud template parameters.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
	// TriggerOnlyDuringBusinessHours updates business-hours restriction.
	TriggerOnlyDuringBusinessHours *bool `json:"trigger_only_during_business_hours,omitempty"`
}

// List lists all campaigns in accountID (GET /api/v1/accounts/{account_id}/campaigns).
func (s *CampaignsService) List(ctx context.Context, accountID int64) ([]Campaign, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out []Campaign
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "campaigns"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create creates a new campaign in accountID
// (POST /api/v1/accounts/{account_id}/campaigns).
// WARNING: Active campaigns send messages to external contacts. This operation
// is never retried automatically on failure.
func (s *CampaignsService) Create(ctx context.Context, accountID int64, in CampaignCreate) (Campaign, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Campaign{}, nil, err
	}
	var out Campaign
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "campaigns"},
		body:         campaignCreateEnvelope{Campaign: in},
	}, &out)
	if err != nil {
		return Campaign{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves campaignID (GET /api/v1/accounts/{account_id}/campaigns/{id}).
func (s *CampaignsService) Get(ctx context.Context, accountID, campaignID int64) (Campaign, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Campaign{}, nil, err
	}
	idSeg, err := formatID("campaign_id", campaignID)
	if err != nil {
		return Campaign{}, nil, err
	}
	var out Campaign
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "campaigns", idSeg},
	}, &out)
	if err != nil {
		return Campaign{}, resp, err
	}
	return out, resp, nil
}

// Update modifies campaignID (PATCH /api/v1/accounts/{account_id}/campaigns/{id}).
// WARNING: Enabling or editing a campaign can dispatch messages to external
// contacts. This operation is never retried automatically on failure.
func (s *CampaignsService) Update(ctx context.Context, accountID, campaignID int64, in CampaignUpdate) (Campaign, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Campaign{}, nil, err
	}
	idSeg, err := formatID("campaign_id", campaignID)
	if err != nil {
		return Campaign{}, nil, err
	}
	var out Campaign
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "campaigns", idSeg},
		body:         campaignUpdateEnvelope{Campaign: in},
	}, &out)
	if err != nil {
		return Campaign{}, resp, err
	}
	return out, resp, nil
}

// Delete removes campaignID (DELETE /api/v1/accounts/{account_id}/campaigns/{id}).
// WARNING: This destructive operation deletes the campaign and is never
// retried automatically on failure.
func (s *CampaignsService) Delete(ctx context.Context, accountID, campaignID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("campaign_id", campaignID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "campaigns", idSeg},
	}, nil)
}
