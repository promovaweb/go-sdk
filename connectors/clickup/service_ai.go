package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// AIService provides operations for ClickUp AI endpoints.
type AIService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// AIListSkillsResponseDataItem represents a ClickUp API AI object.
type AIListSkillsResponseDataItem struct {
	// ID: The ID of the Skill.
	ID StringID `json:"id,omitempty"`
	// Name: The name of the Skill.
	Name string `json:"name,omitempty"`
	// Summary: A short description of what the Skill does. Empty when none is set.
	Summary string `json:"summary,omitempty"`
	// Category: The category of a top-level Skill, as the option name of the Workspace Category dropdown without its leading emoji. O...
	Category string `json:"category,omitempty"`
	// Status: The status of the Skill.
	Status string `json:"status,omitempty"`
	// CreatorID: The ID of the user who created the Skill.
	CreatorID StringID `json:"creator_id,omitempty"`
	// SubSkillCount: The number of direct sub-skills you can read.
	SubSkillCount FlexInt `json:"sub_skill_count,omitempty"`
	// FileCount: The number of files attached to the Skill, including any you cannot download.
	FileCount FlexInt `json:"file_count,omitempty"`
	// VersionID: An opaque value that changes whenever the Skill, any sub-skill at any depth or any of their files changes. Compare it...
	VersionID StringID `json:"version_id,omitempty"`
	// DateCreated: When the Skill was created, in milliseconds since the Unix epoch.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated: When the Skill was last updated, in milliseconds since the Unix epoch.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
}

// AIListSkillsResponse represents a ClickUp API AI object.
type AIListSkillsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []AIListSkillsResponseDataItem `json:"data,omitempty"`
}

// AICreateSkillRequest represents a ClickUp API AI object.
type AICreateSkillRequest struct {
	// Name: The name of the Skill.
	Name string `json:"name,omitempty"`
	// Instructions: The instructions of the Skill, as Markdown.
	Instructions string `json:"instructions,omitempty"`
	// Summary: A short description of what the Skill does. Empty when omitted.
	Summary *string `json:"summary,omitempty"`
	// Category: The category of a top-level Skill: an option name of the Workspace Category dropdown, matched case-insensitively with...
	Category *string `json:"category,omitempty"`
	// Status: The status the Skill starts in. A draft is visible only to you, so a sub-skill of a shared Skill is usually created a...
	Status *string `json:"status,omitempty"`
	// ParentID: The ID of the Skill to create this one under, making it a direct sub-skill. Omit it for a top-level Skill.
	ParentID *StringID `json:"parent_id,omitempty"`
}

// AICreateSkillResponseDataSubSkill represents a ClickUp API AI object.
type AICreateSkillResponseDataSubSkill struct {
	// ID: The ID of the sub-skill.
	ID StringID `json:"id,omitempty"`
	// Name: The name of the sub-skill.
	Name string `json:"name,omitempty"`
	// Summary: A short description of what the sub-skill does. Empty when none is set.
	Summary string `json:"summary,omitempty"`
	// Status: The status of the sub-skill.
	Status string `json:"status,omitempty"`
	// VersionID: An opaque value that changes whenever the sub-skill or anything under it changes.
	VersionID StringID `json:"version_id,omitempty"`
}

// AICreateSkillResponseDataFile represents a ClickUp API AI object.
type AICreateSkillResponseDataFile struct {
	// ID: The ID of the file.
	ID StringID `json:"id,omitempty"`
	// Name: The file name.
	Name string `json:"name,omitempty"`
	// MimeType: The MIME type of the file.
	MimeType string `json:"mime_type,omitempty"`
	// Size: The size of the file in bytes.
	Size FlexInt `json:"size,omitempty"`
	// URL: The URL to download the file from.
	URL string `json:"url,omitempty"`
	// DateUpdated: When the file was last updated, in milliseconds since the Unix epoch.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
}

// AICreateSkillResponseData represents a ClickUp API AI object.
type AICreateSkillResponseData struct {
	// ID: The ID of the Skill.
	ID StringID `json:"id,omitempty"`
	// Name: The name of the Skill.
	Name string `json:"name,omitempty"`
	// Summary: A short description of what the Skill does. Empty when none is set.
	Summary string `json:"summary,omitempty"`
	// Category: The category of a top-level Skill, as the option name of the Workspace Category dropdown without its leading emoji. O...
	Category string `json:"category,omitempty"`
	// Status: The status of the Skill.
	Status string `json:"status,omitempty"`
	// CreatorID: The ID of the user who created the Skill.
	CreatorID StringID `json:"creator_id,omitempty"`
	// SubSkillCount: The number of direct sub-skills you can read.
	SubSkillCount FlexInt `json:"sub_skill_count,omitempty"`
	// FileCount: The number of files attached to the Skill, including any you cannot download.
	FileCount FlexInt `json:"file_count,omitempty"`
	// VersionID: An opaque value that changes whenever the Skill, any sub-skill at any depth or any of their files changes. Compare it...
	VersionID StringID `json:"version_id,omitempty"`
	// DateCreated: When the Skill was created, in milliseconds since the Unix epoch.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated: When the Skill was last updated, in milliseconds since the Unix epoch.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// Instructions: The instructions of the Skill, as Markdown.
	Instructions string `json:"instructions,omitempty"`
	// ParentID: The ID of the direct parent Skill. Present on a sub-skill whose parent you can read, omitted on top-level Skills.
	ParentID StringID `json:"parent_id,omitempty"`
	// SubSkills: The direct sub-skills you can read, in creation order, at most 100. Read each one with Get Skill.
	SubSkills []AICreateSkillResponseDataSubSkill `json:"sub_skills,omitempty"`
	// Files: The files attached to this Skill that you can download, in upload order, at most 100. Can be fewer than file_count.
	Files []AICreateSkillResponseDataFile `json:"files,omitempty"`
}

// AICreateSkillResponse represents a ClickUp API AI object.
type AICreateSkillResponse struct {
	// Data is the data field.
	Data AICreateSkillResponseData `json:"data,omitzero"`
}

// AIUpdateSkillRequest represents a ClickUp API AI object.
type AIUpdateSkillRequest struct {
	// Name: The new name of the Skill.
	Name *string `json:"name,omitempty"`
	// Instructions: The new instructions of the Skill, as Markdown. They replace the current instructions.
	Instructions *string `json:"instructions,omitempty"`
	// Summary: The new summary of the Skill. An empty string clears it.
	Summary *string `json:"summary,omitempty"`
	// Category: The new category of a top-level Skill: an option name of the Workspace Category dropdown, matched case-insensitively ...
	Category *string `json:"category,omitempty"`
	// Status: The new status of the Skill: draft is visible only to its creator and can be set by the creator alone, active is load...
	Status *string `json:"status,omitempty"`
}

// AIGetCreditUsageResponseDataPeriod represents a ClickUp API AI object.
type AIGetCreditUsageResponseDataPeriod struct {
	// Month: The reported calendar month (UTC).
	Month string `json:"month,omitempty"`
	// Start: Start of the month, inclusive (ISO 8601, UTC).
	Start string `json:"start,omitempty"`
	// End: End of the month, exclusive (ISO 8601, UTC).
	End string `json:"end,omitempty"`
}

// AIGetCreditUsageResponseDataScope represents a ClickUp API AI object.
type AIGetCreditUsageResponseDataScope struct {
	// WorkspaceID: The Workspace the figures cover.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Features: The credit-consuming AI features the report counts: those the Workspace AI Analytics dashboard shows. A feature the d...
	Features []string `json:"features,omitempty"`
	// UnreportedFeatures: Features left out of the report because the Workspace counts them over a window other than the calendar month, so no ...
	UnreportedFeatures []string `json:"unreported_features,omitempty"`
}

// AIGetCreditUsageResponseDataUnits represents a ClickUp API AI object.
type AIGetCreditUsageResponseDataUnits struct {
	// Credits: Unit of every `credits` value.
	Credits string `json:"credits,omitempty"`
	// Amount: Currency of every `amount_usd` value.
	Amount string `json:"amount,omitempty"`
	// CreditsPerDollar: AI credits per US dollar used to derive `amount_usd`.
	CreditsPerDollar FlexInt `json:"credits_per_dollar,omitempty"`
}

// AIGetCreditUsageResponseDataTotals represents a ClickUp API AI object.
type AIGetCreditUsageResponseDataTotals struct {
	// Credits: AI credits consumed across every row.
	Credits float64 `json:"credits,omitempty"`
	// AmountUsd: `credits` in US dollars.
	AmountUsd float64 `json:"amount_usd,omitempty"`
}

// AIGetCreditUsageResponseDataLinks represents a ClickUp API AI object.
type AIGetCreditUsageResponseDataLinks struct {
	// Rows: The paginated route that serves the rows of this report: one per feature, user and AI agent with credits.
	Rows string `json:"rows,omitempty"`
}

// AIGetCreditUsageResponseData represents a ClickUp API AI object.
type AIGetCreditUsageResponseData struct {
	// Period is the period field.
	Period AIGetCreditUsageResponseDataPeriod `json:"period,omitzero"`
	// Scope is the scope field.
	Scope AIGetCreditUsageResponseDataScope `json:"scope,omitzero"`
	// Units is the units field.
	Units AIGetCreditUsageResponseDataUnits `json:"units,omitzero"`
	// Dimensions: The dimensions each row is broken down by.
	Dimensions []string `json:"dimensions,omitempty"`
	// Totals is the totals field.
	Totals AIGetCreditUsageResponseDataTotals `json:"totals,omitzero"`
	// Links is the links field.
	Links AIGetCreditUsageResponseDataLinks `json:"links,omitzero"`
}

// AIGetCreditUsageResponse represents a ClickUp API AI object.
type AIGetCreditUsageResponse struct {
	// Data is the data field.
	Data AIGetCreditUsageResponseData `json:"data,omitzero"`
}

// AIListCreditUsageRowsResponseDataItem represents a ClickUp API AI object.
type AIListCreditUsageRowsResponseDataItem struct {
	// Feature: The AI feature that consumed the credits. `scope.features` describes each value.
	Feature string `json:"feature,omitempty"`
	// UserID: The user the credits are attributed to. Absent when none was recorded. Join it to the Workspace members to report by ...
	UserID StringID `json:"user_id,omitempty"`
	// AgentID: The AI agent the credits are attributed to. Absent when none was recorded. AI agent IDs are negative numbers; -4 is C...
	AgentID StringID `json:"agent_id,omitempty"`
	// Credits: AI credits consumed: the counted usage times the credits the Workspace pays per unit of this feature, the rate the AI...
	Credits float64 `json:"credits,omitempty"`
	// AmountUsd: `credits` in US dollars.
	AmountUsd float64 `json:"amount_usd,omitempty"`
}

// AIListCreditUsageRowsResponse represents a ClickUp API AI object.
type AIListCreditUsageRowsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []AIListCreditUsageRowsResponseDataItem `json:"data,omitempty"`
}

// AIListSkillsOptions holds optional query parameters for [AIService.ListSkills].
type AIListSkillsOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// Status sets the status query parameter.
	Status string
	// Category sets the category query parameter.
	Category string
	// CreatorID sets the creator_id query parameter.
	CreatorID string
	// Query sets the query query parameter.
	Query string
}

// toQuery encodes o into URL query values.
func (o *AIListSkillsOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Status != "" {
		q.Set("status", o.Status)
	}
	if o.Category != "" {
		q.Set("category", o.Category)
	}
	if o.CreatorID != "" {
		q.Set("creator_id", o.CreatorID)
	}
	if o.Query != "" {
		q.Set("query", o.Query)
	}
	return q
}

// ListSkills calls GET /api/v3/workspaces/{workspace_id}/ai/skills (Retrieve AI Skills).
func (s *AIService) ListSkills(ctx context.Context, workspaceID string, opts *AIListSkillsOptions) (AIListSkillsResponse, *Response, error) {
	q := opts.toQuery()
	var out AIListSkillsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "ai", "skills"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateSkill calls POST /api/v3/workspaces/{workspace_id}/ai/skills (Create AI Skill).
func (s *AIService) CreateSkill(ctx context.Context, workspaceID string, req AICreateSkillRequest) (AICreateSkillResponse, *Response, error) {
	var out AICreateSkillResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "ai", "skills"),
		body:         req,
	}, &out)
	return out, resp, err
}

// GetSkill calls GET /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id} (Retrieve an AI Skill).
func (s *AIService) GetSkill(ctx context.Context, workspaceID string, skillID string) (AICreateSkillResponse, *Response, error) {
	var out AICreateSkillResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "ai", "skills", skillID),
	}, &out)
	return out, resp, err
}

// UpdateSkill calls PATCH /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id} (Update AI Skill).
func (s *AIService) UpdateSkill(ctx context.Context, workspaceID string, skillID string, req AIUpdateSkillRequest) (AICreateSkillResponse, *Response, error) {
	var out AICreateSkillResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: v3Path("workspaces", workspaceID, "ai", "skills", skillID),
		body:         req,
	}, &out)
	return out, resp, err
}

// DeleteSkill calls DELETE /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id} (Delete AI Skill).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *AIService) DeleteSkill(ctx context.Context, workspaceID string, skillID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "ai", "skills", skillID),
	}, nil)
}

// AIGetCreditUsageOptions holds optional query parameters for [AIService.GetCreditUsage].
type AIGetCreditUsageOptions struct {
	// Month sets the month query parameter.
	Month string
}

// toQuery encodes o into URL query values.
func (o *AIGetCreditUsageOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Month != "" {
		q.Set("month", o.Month)
	}
	return q
}

// GetCreditUsage calls GET /api/v3/workspaces/{workspace_id}/ai_credit_usage (Retrieve AI credit usage).
func (s *AIService) GetCreditUsage(ctx context.Context, workspaceID string, opts *AIGetCreditUsageOptions) (AIGetCreditUsageResponse, *Response, error) {
	q := opts.toQuery()
	var out AIGetCreditUsageResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "ai_credit_usage"),
		query:        q,
	}, &out)
	return out, resp, err
}

// AIListCreditUsageRowsOptions holds optional query parameters for [AIService.ListCreditUsageRows].
type AIListCreditUsageRowsOptions struct {
	// Month sets the month query parameter.
	Month string
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *AIListCreditUsageRowsOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Month != "" {
		q.Set("month", o.Month)
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// ListCreditUsageRows calls GET /api/v3/workspaces/{workspace_id}/ai_credit_usage/rows (Retrieve AI credit usage rows).
func (s *AIService) ListCreditUsageRows(ctx context.Context, workspaceID string, opts *AIListCreditUsageRowsOptions) (AIListCreditUsageRowsResponse, *Response, error) {
	q := opts.toQuery()
	var out AIListCreditUsageRowsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "ai_credit_usage", "rows"),
		query:        q,
	}, &out)
	return out, resp, err
}
