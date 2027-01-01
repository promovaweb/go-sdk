package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// TimeTrackingService provides operations for ClickUp TimeTracking endpoints.
type TimeTrackingService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// TimeTrackingCreateRequest represents a ClickUp API TimeTracking object.
type TimeTrackingCreateRequest struct {
	// Description is the description field.
	Description *string `json:"description,omitempty"`
	// Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
	Tags []TagsCreateSpaceTagRequestTag `json:"tags,omitempty"`
	// Start is the start field.
	Start int64 `json:"start,omitempty"`
	// Stop: The `duration` parameter can be used instead of the `stop` parameter.
	Stop *int64 `json:"stop,omitempty"`
	// End is the end field.
	End *int64 `json:"end,omitempty"`
	// Billable is the billable field.
	Billable *bool `json:"billable,omitempty"`
	// Duration: When there are values for both `start` and `end`, `duration` is ignored. The `stop` parameter can be used instead of ...
	Duration int64 `json:"duration,omitempty"`
	// Assignee: Workspace owners and admins can include any user id. Workspace members can only include their own user id. Unlimited ...
	Assignee *int64 `json:"assignee,omitempty"`
	// Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...
	Tid *string `json:"tid,omitempty"`
}

// TimeTrackingUpdateRequest represents a ClickUp API TimeTracking object.
type TimeTrackingUpdateRequest struct {
	// Description is the description field.
	Description *string `json:"description,omitempty"`
	// Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
	Tags []Tag `json:"tags,omitempty"`
	// TagAction: Tag actions are `replace`, `add`, and `remove`. You can perform one tag action per request.
	TagAction *string `json:"tag_action,omitempty"`
	// Start: When providing `start`, you must also provide `end`.
	Start *int64 `json:"start,omitempty"`
	// End: When providing `end`, you must also provide `start`.
	End *int64 `json:"end,omitempty"`
	// Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...
	Tid *string `json:"tid,omitempty"`
	// Billable is the billable field.
	Billable *bool `json:"billable,omitempty"`
	// Duration is the duration field.
	Duration *int64 `json:"duration,omitempty"`
}

// TimeTrackingAddTagsRequest represents a ClickUp API TimeTracking object.
type TimeTrackingAddTagsRequest struct {
	// TimeEntryIDs is the time_entry_ids field.
	TimeEntryIDs []string `json:"time_entry_ids,omitempty"`
	// Tags is the tags field.
	Tags []Tag `json:"tags,omitempty"`
}

// TimeTrackingRenameTagRequest represents a ClickUp API TimeTracking object.
type TimeTrackingRenameTagRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// NewName is the new_name field.
	NewName string `json:"new_name,omitempty"`
	// TagBg is the tag_bg field.
	TagBg string `json:"tag_bg,omitempty"`
	// TagFg is the tag_fg field.
	TagFg string `json:"tag_fg,omitempty"`
}

// TimeTrackingStartRequest represents a ClickUp API TimeTracking object.
type TimeTrackingStartRequest struct {
	// Description is the description field.
	Description *string `json:"description,omitempty"`
	// Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
	Tags []FoldersUpdateRequest `json:"tags,omitempty"`
	// Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...
	Tid *string `json:"tid,omitempty"`
	// Billable is the billable field.
	Billable *bool `json:"billable,omitempty"`
}

// TimeTrackingTrackLegacyTaskTimeRequest represents a ClickUp API TimeTracking object.
type TimeTrackingTrackLegacyTaskTimeRequest struct {
	// Start is the start field.
	Start int64 `json:"start,omitempty"`
	// End is the end field.
	End int64 `json:"end,omitempty"`
	// Time is the time field.
	Time int64 `json:"time,omitempty"`
}

// TimeTrackingTrackLegacyTaskTimeResponse represents a ClickUp API TimeTracking object.
type TimeTrackingTrackLegacyTaskTimeResponse struct {
	// ID is the id field.
	ID StringID `json:"id,omitempty"`
}

// TimeTrackingListOptions holds optional query parameters for [TimeTrackingService.List].
type TimeTrackingListOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// StartDate sets the start_date query parameter.
	StartDate *float64
	// EndDate sets the end_date query parameter.
	EndDate *float64
	// Assignee sets the assignee query parameter.
	Assignee *float64
	// IncludeTaskTags sets the include_task_tags query parameter.
	IncludeTaskTags *bool
	// IncludeLocationNames sets the include_location_names query parameter.
	IncludeLocationNames *bool
	// IncludeApprovalHistory sets the include_approval_history query parameter.
	IncludeApprovalHistory *bool
	// IncludeApprovalDetails sets the include_approval_details query parameter.
	IncludeApprovalDetails *bool
	// SpaceID sets the space_id query parameter.
	SpaceID *float64
	// FolderID sets the folder_id query parameter.
	FolderID *float64
	// ListID sets the list_id query parameter.
	ListID *float64
	// TaskID sets the task_id query parameter.
	TaskID string
	// IsBillable sets the is_billable query parameter.
	IsBillable *bool
}

// toQuery validates and encodes o into URL query values.
func (o *TimeTrackingListOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	if o.StartDate != nil {
		q.Set("start_date", strconv.FormatFloat(*o.StartDate, 'f', -1, 64))
	}
	if o.EndDate != nil {
		q.Set("end_date", strconv.FormatFloat(*o.EndDate, 'f', -1, 64))
	}
	if o.Assignee != nil {
		q.Set("assignee", strconv.FormatFloat(*o.Assignee, 'f', -1, 64))
	}
	if o.IncludeTaskTags != nil {
		q.Set("include_task_tags", strconv.FormatBool(*o.IncludeTaskTags))
	}
	if o.IncludeLocationNames != nil {
		q.Set("include_location_names", strconv.FormatBool(*o.IncludeLocationNames))
	}
	if o.IncludeApprovalHistory != nil {
		q.Set("include_approval_history", strconv.FormatBool(*o.IncludeApprovalHistory))
	}
	if o.IncludeApprovalDetails != nil {
		q.Set("include_approval_details", strconv.FormatBool(*o.IncludeApprovalDetails))
	}
	if o.SpaceID != nil {
		q.Set("space_id", strconv.FormatFloat(*o.SpaceID, 'f', -1, 64))
	}
	if o.FolderID != nil {
		q.Set("folder_id", strconv.FormatFloat(*o.FolderID, 'f', -1, 64))
	}
	if o.ListID != nil {
		q.Set("list_id", strconv.FormatFloat(*o.ListID, 'f', -1, 64))
	}
	if o.TaskID != "" {
		q.Set("task_id", o.TaskID)
	}
	if o.IsBillable != nil {
		q.Set("is_billable", strconv.FormatBool(*o.IsBillable))
	}
	return q, nil
}

// List calls GET /v2/team/{team_Id}/time_entries (Get time entries within a date range).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) List(ctx context.Context, workspaceID string, opts *TimeTrackingListOptions) (TimeEntriesResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TimeEntriesResponse
		return zero, nil, err
	}
	var out TimeEntriesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "time_entries"),
		query:        q,
	}, &out)
	return out, resp, err
}

// TimeTrackingCreateOptions holds optional query parameters for [TimeTrackingService.Create].
type TimeTrackingCreateOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TimeTrackingCreateOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// Create calls POST /v2/team/{team_Id}/time_entries (Create a time entry).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) Create(ctx context.Context, workspaceID string, req TimeTrackingCreateRequest, opts *TimeTrackingCreateOptions) (TimeEntry, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TimeEntry
		return zero, nil, err
	}
	var out TimeEntry
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "time_entries"),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// TimeTrackingGetOptions holds optional query parameters for [TimeTrackingService.Get].
type TimeTrackingGetOptions struct {
	// IncludeTaskTags sets the include_task_tags query parameter.
	IncludeTaskTags *bool
	// IncludeLocationNames sets the include_location_names query parameter.
	IncludeLocationNames *bool
	// IncludeApprovalHistory sets the include_approval_history query parameter.
	IncludeApprovalHistory *bool
	// IncludeApprovalDetails sets the include_approval_details query parameter.
	IncludeApprovalDetails *bool
}

// toQuery encodes o into URL query values.
func (o *TimeTrackingGetOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeTaskTags != nil {
		q.Set("include_task_tags", strconv.FormatBool(*o.IncludeTaskTags))
	}
	if o.IncludeLocationNames != nil {
		q.Set("include_location_names", strconv.FormatBool(*o.IncludeLocationNames))
	}
	if o.IncludeApprovalHistory != nil {
		q.Set("include_approval_history", strconv.FormatBool(*o.IncludeApprovalHistory))
	}
	if o.IncludeApprovalDetails != nil {
		q.Set("include_approval_details", strconv.FormatBool(*o.IncludeApprovalDetails))
	}
	return q
}

// Get calls GET /v2/team/{team_id}/time_entries/{timer_id} (Get singular time entry).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) Get(ctx context.Context, workspaceID string, timerID string, opts *TimeTrackingGetOptions) (TimeEntryResponse, *Response, error) {
	q := opts.toQuery()
	var out TimeEntryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "time_entries", timerID),
		query:        q,
	}, &out)
	return out, resp, err
}

// TimeTrackingUpdateOptions holds optional query parameters for [TimeTrackingService.Update].
type TimeTrackingUpdateOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TimeTrackingUpdateOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// Update calls PUT /v2/team/{team_id}/time_entries/{timer_id} (Update a time Entry).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) Update(ctx context.Context, workspaceID string, timerID string, req TimeTrackingUpdateRequest, opts *TimeTrackingUpdateOptions) (TimeEntryResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TimeEntryResponse
		return zero, nil, err
	}
	var out TimeEntryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("team", workspaceID, "time_entries", timerID),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/team/{team_id}/time_entries/{timer_id} (Delete a time Entry).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TimeTrackingService) Delete(ctx context.Context, workspaceID string, timerID string) (TimeEntryResponse, *Response, error) {
	var out TimeEntryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("team", workspaceID, "time_entries", timerID),
	}, &out)
	return out, resp, err
}

// History calls GET /v2/team/{team_id}/time_entries/{timer_id}/history (Get time entry history).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) History(ctx context.Context, workspaceID string, timerID string) (TimeEntryHistoryResponse, *Response, error) {
	var out TimeEntryHistoryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "time_entries", timerID, "history"),
	}, &out)
	return out, resp, err
}

// TimeTrackingRunningOptions holds optional query parameters for [TimeTrackingService.Running].
type TimeTrackingRunningOptions struct {
	// Assignee sets the assignee query parameter.
	Assignee *float64
}

// toQuery encodes o into URL query values.
func (o *TimeTrackingRunningOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Assignee != nil {
		q.Set("assignee", strconv.FormatFloat(*o.Assignee, 'f', -1, 64))
	}
	return q
}

// Running calls GET /v2/team/{team_id}/time_entries/current (Get running time entry).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) Running(ctx context.Context, workspaceID string, opts *TimeTrackingRunningOptions) (TimeEntryResponse, *Response, error) {
	q := opts.toQuery()
	var out TimeEntryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "time_entries", "current"),
		query:        q,
	}, &out)
	return out, resp, err
}

// ListTags calls GET /v2/team/{team_id}/time_entries/tags (Get all tags from time entries).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) ListTags(ctx context.Context, workspaceID string) (TimeEntryTagsResponse, *Response, error) {
	var out TimeEntryTagsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "time_entries", "tags"),
	}, &out)
	return out, resp, err
}

// AddTags calls POST /v2/team/{team_id}/time_entries/tags (Add tags from time entries).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) AddTags(ctx context.Context, workspaceID string, req TimeTrackingAddTagsRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "time_entries", "tags"),
		body:         req,
	}, nil)
}

// RenameTag calls PUT /v2/team/{team_id}/time_entries/tags (Change tag names from time entries).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) RenameTag(ctx context.Context, workspaceID string, req TimeTrackingRenameTagRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("team", workspaceID, "time_entries", "tags"),
		body:         req,
	}, nil)
}

// RemoveTags calls DELETE /v2/team/{team_id}/time_entries/tags (Remove tags from time entries).
// ClickUp v2 refers to Workspaces as teams in the URL path.
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TimeTrackingService) RemoveTags(ctx context.Context, workspaceID string, req TimeTrackingAddTagsRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("team", workspaceID, "time_entries", "tags"),
		body:         req,
	}, nil)
}

// TimeTrackingStartOptions holds optional query parameters for [TimeTrackingService.Start].
type TimeTrackingStartOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TimeTrackingStartOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// Start calls POST /v2/team/{team_Id}/time_entries/start (Start a time Entry).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) Start(ctx context.Context, workspaceID string, req TimeTrackingStartRequest, opts *TimeTrackingStartOptions) (TimeEntryResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TimeEntryResponse
		return zero, nil, err
	}
	var out TimeEntryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "time_entries", "start"),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// Stop calls POST /v2/team/{team_id}/time_entries/stop (Stop a time Entry).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TimeTrackingService) Stop(ctx context.Context, workspaceID string) (TimeEntryResponse, *Response, error) {
	var out TimeEntryResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "time_entries", "stop"),
	}, &out)
	return out, resp, err
}

// TimeTrackingListLegacyTaskTimeOptions holds optional query parameters for [TimeTrackingService.ListLegacyTaskTime].
type TimeTrackingListLegacyTaskTimeOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TimeTrackingListLegacyTaskTimeOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// ListLegacyTaskTime calls GET /v2/task/{task_id}/time (Get tracked time).
// Legacy endpoint: ClickUp recommends using the modern Time Tracking endpoints instead.
func (s *TimeTrackingService) ListLegacyTaskTime(ctx context.Context, taskID string, opts *TimeTrackingListLegacyTaskTimeOptions) (LegacyTaskTimeResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero LegacyTaskTimeResponse
		return zero, nil, err
	}
	var out LegacyTaskTimeResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("task", taskID, "time"),
		query:        q,
	}, &out)
	return out, resp, err
}

// TimeTrackingTrackLegacyTaskTimeOptions holds optional query parameters for [TimeTrackingService.TrackLegacyTaskTime].
type TimeTrackingTrackLegacyTaskTimeOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TimeTrackingTrackLegacyTaskTimeOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// TrackLegacyTaskTime calls POST /v2/task/{task_id}/time (Track time).
// Legacy endpoint: ClickUp recommends using the modern Time Tracking endpoints instead.
func (s *TimeTrackingService) TrackLegacyTaskTime(ctx context.Context, taskID string, req TimeTrackingTrackLegacyTaskTimeRequest, opts *TimeTrackingTrackLegacyTaskTimeOptions) (TimeTrackingTrackLegacyTaskTimeResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TimeTrackingTrackLegacyTaskTimeResponse
		return zero, nil, err
	}
	var out TimeTrackingTrackLegacyTaskTimeResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "time"),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// TimeTrackingUpdateLegacyTaskTimeOptions holds optional query parameters for [TimeTrackingService.UpdateLegacyTaskTime].
type TimeTrackingUpdateLegacyTaskTimeOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TimeTrackingUpdateLegacyTaskTimeOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// UpdateLegacyTaskTime calls PUT /v2/task/{task_id}/time/{interval_id} (Edit time tracked).
// Legacy endpoint: ClickUp recommends using the modern Time Tracking endpoints instead.
func (s *TimeTrackingService) UpdateLegacyTaskTime(ctx context.Context, taskID string, intervalID string, req TimeTrackingTrackLegacyTaskTimeRequest, opts *TimeTrackingUpdateLegacyTaskTimeOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("task", taskID, "time", intervalID),
		query:        q,
		body:         req,
	}, nil)
}

// TimeTrackingDeleteLegacyTaskTimeOptions holds optional query parameters for [TimeTrackingService.DeleteLegacyTaskTime].
type TimeTrackingDeleteLegacyTaskTimeOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TimeTrackingDeleteLegacyTaskTimeOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// DeleteLegacyTaskTime calls DELETE /v2/task/{task_id}/time/{interval_id} (Delete time tracked).
// Legacy endpoint: ClickUp recommends using the modern Time Tracking endpoints instead.
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TimeTrackingService) DeleteLegacyTaskTime(ctx context.Context, taskID string, intervalID string, opts *TimeTrackingDeleteLegacyTaskTimeOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("task", taskID, "time", intervalID),
		query:        q,
	}, nil)
}
