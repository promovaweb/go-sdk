package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// TasksService provides operations for ClickUp Tasks endpoints.
type TasksService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// TasksCreateRequestCustomFieldValueOptions represents a ClickUp API Tasks object.
type TasksCreateRequestCustomFieldValueOptions struct {
	// Time is the time field.
	Time *bool `json:"time,omitempty"`
}

// TasksCreateRequestCustomField represents a ClickUp API Tasks object.
type TasksCreateRequestCustomField struct {
	// ID is the id field.
	ID *StringID `json:"id,omitempty"`
	// Value is the value field.
	Value any `json:"value,omitempty"`
	// ValueOptions is the value_options field.
	ValueOptions TasksCreateRequestCustomFieldValueOptions `json:"value_options,omitzero"`
}

// TasksCreateRequest represents a ClickUp API Tasks object.
type TasksCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Description is the description field.
	Description *string `json:"description,omitempty"`
	// Assignees is the assignees field.
	Assignees []int64 `json:"assignees,omitempty"`
	// Archived is the archived field.
	Archived *bool `json:"archived,omitempty"`
	// GroupAssignees: Assign multiple user groups to the task.
	GroupAssignees []string `json:"group_assignees,omitempty"`
	// Tags is the tags field.
	Tags []string `json:"tags,omitempty"`
	// Status is the status field.
	Status *string `json:"status,omitempty"`
	// Priority is the priority field.
	Priority *int64 `json:"priority,omitempty"`
	// DueDate is the due_date field.
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// DueDateTime is the due_date_time field.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// TimeEstimate is the time_estimate field.
	TimeEstimate *int64 `json:"time_estimate,omitempty"`
	// StartDate is the start_date field.
	StartDate *EpochMillis `json:"start_date,omitempty"`
	// StartDateTime is the start_date_time field.
	StartDateTime *bool `json:"start_date_time,omitempty"`
	// Points: Add Sprint Points to the task.
	Points *float64 `json:"points,omitempty"`
	// NotifyAll: If `notify_all` is true, the creator of the task will also be notified. Other assignees and watchers are always notif...
	NotifyAll *bool `json:"notify_all,omitempty"`
	// Parent: You can create a subtask by including an existing task ID.\ \ The `parent` task ID you include can be a subtask, but ...
	Parent *string `json:"parent,omitempty"`
	// MarkdownContent: Markdown formatted description for the task. If both `markdown_content` and `description` are provided, `markdown_con...
	MarkdownContent *string `json:"markdown_content,omitempty"`
	// LinksTo: Include a task ID to create a linked dependency with your new task.
	LinksTo *string `json:"links_to,omitempty"`
	// CheckRequiredCustomFields: When creating a task via API any required Custom Fields are ignored by default (`false`).\ \ You can enforce required...
	CheckRequiredCustomFields *bool `json:"check_required_custom_fields,omitempty"`
	// CustomFields: You can include one or more Custom Fields to set them when creating a new task.\ \ Custom Fields that use object and ...
	CustomFields []TasksCreateRequestCustomField `json:"custom_fields,omitempty"`
	// CustomItemID: The custom task type ID for this task. A value of `0` (default) creates a standard task type "Task".\ \ This determin...
	CustomItemID *float64 `json:"custom_item_id,omitempty"`
}

// TasksUpdateRequestAssignees represents a ClickUp API Tasks object.
type TasksUpdateRequestAssignees struct {
	// Add is the add field.
	Add []int64 `json:"add,omitempty"`
	// Rem is the rem field.
	Rem []int64 `json:"rem,omitempty"`
}

// TasksUpdateRequestGroupAssignees represents a ClickUp API Tasks object.
type TasksUpdateRequestGroupAssignees struct {
	// Add is the add field.
	Add []string `json:"add,omitempty"`
	// Rem is the rem field.
	Rem []string `json:"rem,omitempty"`
}

// TasksUpdateRequest represents a ClickUp API Tasks object.
type TasksUpdateRequest struct {
	// CustomItemID: The custom task type ID for this task. A value of `0` (default) sets the task type to type "Task".\ \ Changing the ta...
	CustomItemID *float64 `json:"custom_item_id,omitempty"`
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Description: To clear the task description, include `Description` with `" "`.
	Description *string `json:"description,omitempty"`
	// MarkdownContent: Markdown formatted description for the task. If both `markdown_content` and `description` are provided, `markdown_con...
	MarkdownContent *string `json:"markdown_content,omitempty"`
	// Status is the status field.
	Status *string `json:"status,omitempty"`
	// Priority is the priority field.
	Priority *int64 `json:"priority,omitempty"`
	// DueDate is the due_date field.
	DueDate Nullable[EpochMillis] `json:"due_date,omitzero"`
	// DueDateTime is the due_date_time field.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// Parent: You can move a subtask to another parent task by including `"parent"` with a valid `task id`.\ \ You cannot convert a...
	Parent *string `json:"parent,omitempty"`
	// TimeEstimate is the time_estimate field.
	TimeEstimate *int64 `json:"time_estimate,omitempty"`
	// StartDate is the start_date field.
	StartDate Nullable[EpochMillis] `json:"start_date,omitzero"`
	// StartDateTime is the start_date_time field.
	StartDateTime *bool `json:"start_date_time,omitempty"`
	// Points: Update the task's Sprint Points.
	Points *float64 `json:"points,omitempty"`
	// Assignees is the assignees field.
	Assignees TasksUpdateRequestAssignees `json:"assignees,omitzero"`
	// GroupAssignees is the group_assignees field.
	GroupAssignees TasksUpdateRequestGroupAssignees `json:"group_assignees,omitzero"`
	// Watchers is the watchers field.
	Watchers TasksUpdateRequestAssignees `json:"watchers,omitzero"`
	// Archived is the archived field.
	Archived *bool `json:"archived,omitempty"`
}

// TasksMergeRequest represents a ClickUp API Tasks object.
type TasksMergeRequest struct {
	// SourceTaskIDs: Array of task IDs to merge into the target task.
	SourceTaskIDs []string `json:"source_task_ids,omitempty"`
}

// TasksBulkTimeInStatusResponseField27075wz represents a ClickUp API Tasks object.
type TasksBulkTimeInStatusResponseField27075wz struct {
	// CurrentStatus is the current_status field.
	CurrentStatus TimeInStatusEntry `json:"current_status,omitzero"`
	// StatusHistory is the status_history field.
	StatusHistory []TimeInStatusEntry `json:"status_history,omitempty"`
}

// TasksBulkTimeInStatusResponse represents a ClickUp API Tasks object.
type TasksBulkTimeInStatusResponse struct {
	// Field27075wz is the 27075wz field.
	Field27075wz TasksBulkTimeInStatusResponseField27075wz `json:"27075wz,omitzero"`
	// Field20bbn28 is the 20bbn28 field.
	Field20bbn28 TasksBulkTimeInStatusResponseField27075wz `json:"20bbn28,omitzero"`
}

// TasksAddDependencyRequest represents a ClickUp API Tasks object.
type TasksAddDependencyRequest struct {
	// DependsOn is the depends_on field.
	DependsOn *string `json:"depends_on,omitempty"`
	// DependencyOf is the dependency_of field.
	DependencyOf *string `json:"dependency_of,omitempty"`
}

// TasksMoveRequestStatusMapping represents a ClickUp API Tasks object.
type TasksMoveRequestStatusMapping struct {
	// SourceStatus: The name of a status in the task's current List. Matching is case-insensitive.
	SourceStatus *string `json:"source_status,omitempty"`
	// DestinationStatus: The name of the respective status in the new List. Matching is case-insensitive.
	DestinationStatus *string `json:"destination_status,omitempty"`
}

// TasksMoveRequest represents a ClickUp API Tasks object.
type TasksMoveRequest struct {
	// MoveCustomFields: Whether to add the task's Custom Fields from the current List to the new List.
	MoveCustomFields *bool `json:"move_custom_fields,omitempty"`
	// CustomFieldsToMove: The IDs of the Custom Fields to move to the new List. Only used when `move_custom_fields` is `true`. Omit it, or send...
	CustomFieldsToMove []string `json:"custom_fields_to_move,omitempty"`
	// StatusMappings: Maps statuses from the task's current List to statuses in the new List, by status name. **Note:** This parameter is r...
	StatusMappings []TasksMoveRequestStatusMapping `json:"status_mappings,omitempty"`
}

// TasksMoveResponseData represents a ClickUp API Tasks object.
type TasksMoveResponseData struct {
	// TaskID: The ID of the task.
	TaskID StringID `json:"task_id,omitempty"`
	// NewListID: The ID of the newlist.
	NewListID StringID `json:"new_list_id,omitempty"`
}

// TasksMoveResponse represents a ClickUp API Tasks object.
type TasksMoveResponse struct {
	// Data is the data field.
	Data TasksMoveResponseData `json:"data,omitzero"`
}

// TasksListsResponseDataItem represents a ClickUp API Tasks object.
type TasksListsResponseDataItem struct {
	// ListID: The id of the list.
	ListID StringID `json:"list_id,omitempty"`
	// Type: The type of list for a task.
	Type string `json:"type,omitempty"`
}

// TasksListsResponse represents a ClickUp API Tasks object.
type TasksListsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []TasksListsResponseDataItem `json:"data,omitempty"`
}

// TasksTagsResponseDataItem represents a ClickUp API Tasks object.
type TasksTagsResponseDataItem struct {
	// ItemID is the item_id field.
	ItemID StringID `json:"item_id,omitempty"`
	// TagName is the tag_name field.
	TagName string `json:"tag_name,omitempty"`
	// TagFg is the tag_fg field.
	TagFg string `json:"tag_fg,omitempty"`
	// TagBg is the tag_bg field.
	TagBg string `json:"tag_bg,omitempty"`
	// Creator is the creator field.
	Creator float64 `json:"creator,omitempty"`
	// ProjectID is the project_id field.
	ProjectID float64 `json:"project_id,omitempty"`
}

// TasksTagsResponse represents a ClickUp API Tasks object.
type TasksTagsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []TasksTagsResponseDataItem `json:"data,omitempty"`
}

// TasksGroupWatchersResponseDataItem represents a ClickUp API Tasks object.
type TasksGroupWatchersResponseDataItem struct {
	// Handle: Handle for the Group.
	Handle string `json:"handle,omitempty"`
	// ID: ID of the Group.
	ID StringID `json:"id,omitempty"`
	// Name: Name of the Group.
	Name string `json:"name,omitempty"`
}

// TasksGroupWatchersResponse represents a ClickUp API Tasks object.
type TasksGroupWatchersResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []TasksGroupWatchersResponseDataItem `json:"data,omitempty"`
}

// TasksPointEstimatesResponseData represents a ClickUp API Tasks object.
type TasksPointEstimatesResponseData struct {
	// TotalPointEstimate: The total point estimate for the task.
	TotalPointEstimate float64 `json:"total_point_estimate,omitempty"`
	// AssigneeEstimates maps user assignee IDs (or "unassigned") to their point estimates.
	AssigneeEstimates map[string]float64 `json:"assignee_estimates,omitempty"`
	// GroupEstimates maps user group assignee IDs to their point estimates.
	GroupEstimates map[string]float64 `json:"group_estimates,omitempty"`
}

// TasksPointEstimatesResponse represents a ClickUp API Tasks object.
type TasksPointEstimatesResponse struct {
	// Data is the data field.
	Data TasksPointEstimatesResponseData `json:"data,omitzero"`
}

// TasksReplaceTimeEstimatesByUserRequestItem represents a ClickUp API Tasks object.
type TasksReplaceTimeEstimatesByUserRequestItem struct {
	// Assignee: The user ID of the assignee, or `unassigned` for time that is not assigned to anyone.
	Assignee StringID `json:"assignee,omitempty"`
	// Time: The time estimate in milliseconds. Must be a non-negative integer.
	Time int64 `json:"time,omitempty"`
}

// TasksListOptions holds optional query parameters for [TasksService.List].
type TasksListOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
	// IncludeMarkdownDescription sets the include_markdown_description query parameter.
	IncludeMarkdownDescription *bool
	// Page sets the page query parameter.
	Page *int64
	// OrderBy sets the order_by query parameter.
	OrderBy string
	// Reverse sets the reverse query parameter.
	Reverse *bool
	// Subtasks sets the subtasks query parameter.
	Subtasks *bool
	// Statuses sets the statuses query parameter values.
	Statuses []string
	// IncludeClosed sets the include_closed query parameter.
	IncludeClosed *bool
	// IncludeTIML sets the include_timl query parameter.
	IncludeTIML *bool
	// Assignees sets the assignees query parameter values.
	Assignees []string
	// Watchers sets the watchers query parameter values.
	Watchers []string
	// Tags sets the tags query parameter values.
	Tags []string
	// DueDateGt sets the due_date_gt query parameter.
	DueDateGt *int64
	// DueDateLt sets the due_date_lt query parameter.
	DueDateLt *int64
	// DateCreatedGt sets the date_created_gt query parameter.
	DateCreatedGt *int64
	// DateCreatedLt sets the date_created_lt query parameter.
	DateCreatedLt *int64
	// DateUpdatedGt sets the date_updated_gt query parameter.
	DateUpdatedGt *int64
	// DateUpdatedLt sets the date_updated_lt query parameter.
	DateUpdatedLt *int64
	// DateDoneGt sets the date_done_gt query parameter.
	DateDoneGt *int64
	// DateDoneLt sets the date_done_lt query parameter.
	DateDoneLt *int64
	// CustomFields filters tasks by custom field values, serialized as a JSON array.
	CustomFields []CustomFieldFilter
	// CustomField sets the custom_field query parameter values.
	CustomField []string
	// CustomItems sets the custom_items query parameter values.
	CustomItems []string
}

// toQuery validates and encodes o into URL query values.
func (o *TasksListOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if o.Archived != nil {
		q.Set("archived", strconv.FormatBool(*o.Archived))
	}
	if o.IncludeMarkdownDescription != nil {
		q.Set("include_markdown_description", strconv.FormatBool(*o.IncludeMarkdownDescription))
	}
	if o.Page != nil {
		q.Set("page", strconv.FormatInt(*o.Page, 10))
	}
	if o.OrderBy != "" {
		q.Set("order_by", o.OrderBy)
	}
	if o.Reverse != nil {
		q.Set("reverse", strconv.FormatBool(*o.Reverse))
	}
	if o.Subtasks != nil {
		q.Set("subtasks", strconv.FormatBool(*o.Subtasks))
	}
	for _, v := range o.Statuses {
		q.Add("statuses", v)
	}
	if o.IncludeClosed != nil {
		q.Set("include_closed", strconv.FormatBool(*o.IncludeClosed))
	}
	if o.IncludeTIML != nil {
		q.Set("include_timl", strconv.FormatBool(*o.IncludeTIML))
	}
	for _, v := range o.Assignees {
		q.Add("assignees", v)
	}
	for _, v := range o.Watchers {
		q.Add("watchers", v)
	}
	for _, v := range o.Tags {
		q.Add("tags", v)
	}
	if o.DueDateGt != nil {
		q.Set("due_date_gt", strconv.FormatInt(*o.DueDateGt, 10))
	}
	if o.DueDateLt != nil {
		q.Set("due_date_lt", strconv.FormatInt(*o.DueDateLt, 10))
	}
	if o.DateCreatedGt != nil {
		q.Set("date_created_gt", strconv.FormatInt(*o.DateCreatedGt, 10))
	}
	if o.DateCreatedLt != nil {
		q.Set("date_created_lt", strconv.FormatInt(*o.DateCreatedLt, 10))
	}
	if o.DateUpdatedGt != nil {
		q.Set("date_updated_gt", strconv.FormatInt(*o.DateUpdatedGt, 10))
	}
	if o.DateUpdatedLt != nil {
		q.Set("date_updated_lt", strconv.FormatInt(*o.DateUpdatedLt, 10))
	}
	if o.DateDoneGt != nil {
		q.Set("date_done_gt", strconv.FormatInt(*o.DateDoneGt, 10))
	}
	if o.DateDoneLt != nil {
		q.Set("date_done_lt", strconv.FormatInt(*o.DateDoneLt, 10))
	}
	if len(o.CustomFields) > 0 {
		encoded, err := encodeCustomFieldFilters(o.CustomFields)
		if err != nil {
			return nil, err
		}
		q.Set("custom_fields", encoded)
	}
	for _, v := range o.CustomField {
		q.Add("custom_field", v)
	}
	for _, v := range o.CustomItems {
		q.Add("custom_items", v)
	}
	return q, nil
}

// List calls GET /v2/list/{list_id}/task (Get Tasks).
func (s *TasksService) List(ctx context.Context, listID string, opts *TasksListOptions) (TasksListResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TasksListResponse
		return zero, nil, err
	}
	var out TasksListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("list", listID, "task"),
		query:        q,
	}, &out)
	return out, resp, err
}

// Create calls POST /v2/list/{list_id}/task (Create Task).
func (s *TasksService) Create(ctx context.Context, listID string, req TasksCreateRequest) (Task, *Response, error) {
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("list", listID, "task"),
		body:         req,
	}, &out)
	return out, resp, err
}

// TasksGetOptions holds optional query parameters for [TasksService.Get].
type TasksGetOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// IncludeSubtasks sets the include_subtasks query parameter.
	IncludeSubtasks *bool
	// IncludeMarkdownDescription sets the include_markdown_description query parameter.
	IncludeMarkdownDescription *bool
	// CustomFields filters tasks by custom field values, serialized as a JSON array.
	CustomFields []CustomFieldFilter
}

// toQuery validates and encodes o into URL query values.
func (o *TasksGetOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	if o.IncludeSubtasks != nil {
		q.Set("include_subtasks", strconv.FormatBool(*o.IncludeSubtasks))
	}
	if o.IncludeMarkdownDescription != nil {
		q.Set("include_markdown_description", strconv.FormatBool(*o.IncludeMarkdownDescription))
	}
	if len(o.CustomFields) > 0 {
		encoded, err := encodeCustomFieldFilters(o.CustomFields)
		if err != nil {
			return nil, err
		}
		q.Set("custom_fields", encoded)
	}
	return q, nil
}

// Get calls GET /v2/task/{task_id} (Get Task).
func (s *TasksService) Get(ctx context.Context, taskID string, opts *TasksGetOptions) (Task, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero Task
		return zero, nil, err
	}
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("task", taskID),
		query:        q,
	}, &out)
	return out, resp, err
}

// TasksUpdateOptions holds optional query parameters for [TasksService.Update].
type TasksUpdateOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TasksUpdateOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// Update calls PUT /v2/task/{task_id} (Update Task).
func (s *TasksService) Update(ctx context.Context, taskID string, req TasksUpdateRequest, opts *TasksUpdateOptions) (Task, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero Task
		return zero, nil, err
	}
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("task", taskID),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// TasksDeleteOptions holds optional query parameters for [TasksService.Delete].
type TasksDeleteOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TasksDeleteOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// Delete calls DELETE /v2/task/{task_id} (Delete Task).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TasksService) Delete(ctx context.Context, taskID string, opts *TasksDeleteOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("task", taskID),
		query:        q,
	}, nil)
}

// TasksListFilteredOptions holds optional query parameters for [TasksService.ListFiltered].
type TasksListFilteredOptions struct {
	// Page sets the page query parameter.
	Page *int64
	// OrderBy sets the order_by query parameter.
	OrderBy string
	// Reverse sets the reverse query parameter.
	Reverse *bool
	// Subtasks sets the subtasks query parameter.
	Subtasks *bool
	// SpaceIDs sets the space_ids[] query parameter values.
	SpaceIDs []string
	// ProjectIDs sets the project_ids[] query parameter values.
	ProjectIDs []string
	// ListIDs sets the list_ids[] query parameter values.
	ListIDs []string
	// Statuses sets the statuses[] query parameter values.
	Statuses []string
	// IncludeClosed sets the include_closed query parameter.
	IncludeClosed *bool
	// Assignees sets the assignees[] query parameter values.
	Assignees []string
	// Tags sets the tags[] query parameter values.
	Tags []string
	// DueDateGt sets the due_date_gt query parameter.
	DueDateGt *int64
	// DueDateLt sets the due_date_lt query parameter.
	DueDateLt *int64
	// DateCreatedGt sets the date_created_gt query parameter.
	DateCreatedGt *int64
	// DateCreatedLt sets the date_created_lt query parameter.
	DateCreatedLt *int64
	// DateUpdatedGt sets the date_updated_gt query parameter.
	DateUpdatedGt *int64
	// DateUpdatedLt sets the date_updated_lt query parameter.
	DateUpdatedLt *int64
	// DateDoneGt sets the date_done_gt query parameter.
	DateDoneGt *int64
	// DateDoneLt sets the date_done_lt query parameter.
	DateDoneLt *int64
	// CustomFields filters tasks by custom field values, serialized as a JSON array.
	CustomFields []CustomFieldFilter
	// Parent sets the parent query parameter.
	Parent string
	// IncludeMarkdownDescription sets the include_markdown_description query parameter.
	IncludeMarkdownDescription *bool
	// CustomItems sets the custom_items[] query parameter values.
	CustomItems []string
}

// toQuery validates and encodes o into URL query values.
func (o *TasksListFilteredOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if o.Page != nil {
		q.Set("page", strconv.FormatInt(*o.Page, 10))
	}
	if o.OrderBy != "" {
		q.Set("order_by", o.OrderBy)
	}
	if o.Reverse != nil {
		q.Set("reverse", strconv.FormatBool(*o.Reverse))
	}
	if o.Subtasks != nil {
		q.Set("subtasks", strconv.FormatBool(*o.Subtasks))
	}
	for _, v := range o.SpaceIDs {
		q.Add("space_ids[]", v)
	}
	for _, v := range o.ProjectIDs {
		q.Add("project_ids[]", v)
	}
	for _, v := range o.ListIDs {
		q.Add("list_ids[]", v)
	}
	for _, v := range o.Statuses {
		q.Add("statuses[]", v)
	}
	if o.IncludeClosed != nil {
		q.Set("include_closed", strconv.FormatBool(*o.IncludeClosed))
	}
	for _, v := range o.Assignees {
		q.Add("assignees[]", v)
	}
	for _, v := range o.Tags {
		q.Add("tags[]", v)
	}
	if o.DueDateGt != nil {
		q.Set("due_date_gt", strconv.FormatInt(*o.DueDateGt, 10))
	}
	if o.DueDateLt != nil {
		q.Set("due_date_lt", strconv.FormatInt(*o.DueDateLt, 10))
	}
	if o.DateCreatedGt != nil {
		q.Set("date_created_gt", strconv.FormatInt(*o.DateCreatedGt, 10))
	}
	if o.DateCreatedLt != nil {
		q.Set("date_created_lt", strconv.FormatInt(*o.DateCreatedLt, 10))
	}
	if o.DateUpdatedGt != nil {
		q.Set("date_updated_gt", strconv.FormatInt(*o.DateUpdatedGt, 10))
	}
	if o.DateUpdatedLt != nil {
		q.Set("date_updated_lt", strconv.FormatInt(*o.DateUpdatedLt, 10))
	}
	if o.DateDoneGt != nil {
		q.Set("date_done_gt", strconv.FormatInt(*o.DateDoneGt, 10))
	}
	if o.DateDoneLt != nil {
		q.Set("date_done_lt", strconv.FormatInt(*o.DateDoneLt, 10))
	}
	if len(o.CustomFields) > 0 {
		encoded, err := encodeCustomFieldFilters(o.CustomFields)
		if err != nil {
			return nil, err
		}
		q.Set("custom_fields", encoded)
	}
	if o.Parent != "" {
		q.Set("parent", o.Parent)
	}
	if o.IncludeMarkdownDescription != nil {
		q.Set("include_markdown_description", strconv.FormatBool(*o.IncludeMarkdownDescription))
	}
	for _, v := range o.CustomItems {
		q.Add("custom_items[]", v)
	}
	return q, nil
}

// ListFiltered calls GET /v2/team/{team_Id}/task (Get Filtered Team Tasks).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TasksService) ListFiltered(ctx context.Context, workspaceID string, opts *TasksListFilteredOptions) (TasksListResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TasksListResponse
		return zero, nil, err
	}
	var out TasksListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "task"),
		query:        q,
	}, &out)
	return out, resp, err
}

// Merge calls POST /v2/task/{task_id}/merge (Merge Tasks).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TasksService) Merge(ctx context.Context, taskID string, req TasksMergeRequest) (Task, *Response, error) {
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "merge"),
		body:         req,
	}, &out)
	return out, resp, err
}

// TasksTimeInStatusOptions holds optional query parameters for [TasksService.TimeInStatus].
type TasksTimeInStatusOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TasksTimeInStatusOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// TimeInStatus calls GET /v2/task/{task_id}/time_in_status (Get Task's Time in Status).
func (s *TasksService) TimeInStatus(ctx context.Context, taskID string, opts *TasksTimeInStatusOptions) (TaskTimeInStatus, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TaskTimeInStatus
		return zero, nil, err
	}
	var out TaskTimeInStatus
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("task", taskID, "time_in_status"),
		query:        q,
	}, &out)
	return out, resp, err
}

// TasksBulkTimeInStatusOptions holds optional query parameters for [TasksService.BulkTimeInStatus].
type TasksBulkTimeInStatusOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// TaskIDs sets the task_ids query parameter.
	TaskIDs string
}

// toQuery validates and encodes o into URL query values.
func (o *TasksBulkTimeInStatusOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	if o.TaskIDs != "" {
		q.Set("task_ids", o.TaskIDs)
	}
	return q, nil
}

// BulkTimeInStatus calls GET /v2/task/bulk_time_in_status/task_ids (Get Bulk Tasks' Time in Status).
func (s *TasksService) BulkTimeInStatus(ctx context.Context, opts *TasksBulkTimeInStatusOptions) (TasksBulkTimeInStatusResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TasksBulkTimeInStatusResponse
		return zero, nil, err
	}
	var out TasksBulkTimeInStatusResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("task", "bulk_time_in_status", "task_ids"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateFromTemplate calls POST /v2/list/{list_id}/taskTemplate/{template_id} (Create Task From Template).
func (s *TasksService) CreateFromTemplate(ctx context.Context, listID string, templateID string, req FoldersUpdateRequest) (Task, *Response, error) {
	var out Task
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("list", listID, "taskTemplate", templateID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Members calls GET /v2/task/{task_id}/member (Get Task Members).
func (s *TasksService) Members(ctx context.Context, taskID string) (MembersResponse, *Response, error) {
	var out MembersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("task", taskID, "member"),
	}, &out)
	return out, resp, err
}

// TasksAddDependencyOptions holds optional query parameters for [TasksService.AddDependency].
type TasksAddDependencyOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TasksAddDependencyOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// AddDependency calls POST /v2/task/{task_id}/dependency (Add Dependency).
func (s *TasksService) AddDependency(ctx context.Context, taskID string, req TasksAddDependencyRequest, opts *TasksAddDependencyOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "dependency"),
		query:        q,
		body:         req,
	}, nil)
}

// TasksDeleteDependencyOptions holds optional query parameters for [TasksService.DeleteDependency].
type TasksDeleteDependencyOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// DependsOn sets the depends_on query parameter.
	DependsOn string
	// DependencyOf sets the dependency_of query parameter.
	DependencyOf string
}

// toQuery validates and encodes o into URL query values.
func (o *TasksDeleteDependencyOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	if o.DependsOn != "" {
		q.Set("depends_on", o.DependsOn)
	}
	if o.DependencyOf != "" {
		q.Set("dependency_of", o.DependencyOf)
	}
	return q, nil
}

// DeleteDependency calls DELETE /v2/task/{task_id}/dependency (Delete Dependency).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TasksService) DeleteDependency(ctx context.Context, taskID string, opts *TasksDeleteDependencyOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("task", taskID, "dependency"),
		query:        q,
	}, nil)
}

// TasksAddLinkOptions holds optional query parameters for [TasksService.AddLink].
type TasksAddLinkOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TasksAddLinkOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// AddLink calls POST /v2/task/{task_id}/link/{links_to} (Add Task Link).
func (s *TasksService) AddLink(ctx context.Context, taskID string, linksTo string, opts *TasksAddLinkOptions) (TaskResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TaskResponse
		return zero, nil, err
	}
	var out TaskResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "link", linksTo),
		query:        q,
	}, &out)
	return out, resp, err
}

// TasksDeleteLinkOptions holds optional query parameters for [TasksService.DeleteLink].
type TasksDeleteLinkOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TasksDeleteLinkOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// DeleteLink calls DELETE /v2/task/{task_id}/link/{links_to} (Delete Task Link).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TasksService) DeleteLink(ctx context.Context, taskID string, linksTo string, opts *TasksDeleteLinkOptions) (TaskResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero TaskResponse
		return zero, nil, err
	}
	var out TaskResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("task", taskID, "link", linksTo),
		query:        q,
	}, &out)
	return out, resp, err
}

// Move calls PUT /api/v3/workspaces/{workspace_id}/tasks/{task_id}/home_list/{list_id} (Move a task to a new List).
func (s *TasksService) Move(ctx context.Context, workspaceID string, taskID string, listID string, req TasksMoveRequest) (TasksMoveResponse, *Response, error) {
	var out TasksMoveResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v3Path("workspaces", workspaceID, "tasks", taskID, "home_list", listID),
		body:         req,
	}, &out)
	return out, resp, err
}

// TasksListsOptions holds optional query parameters for [TasksService.Lists].
type TasksListsOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *TasksListsOptions) toQuery() url.Values {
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
	return q
}

// Lists calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/lists (Retrieve task lists).
func (s *TasksService) Lists(ctx context.Context, workspaceID string, taskID string, opts *TasksListsOptions) (TasksListsResponse, *Response, error) {
	q := opts.toQuery()
	var out TasksListsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "tasks", taskID, "lists"),
		query:        q,
	}, &out)
	return out, resp, err
}

// TasksTagsOptions holds optional query parameters for [TasksService.Tags].
type TasksTagsOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *TasksTagsOptions) toQuery() url.Values {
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
	return q
}

// Tags calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags (Retrieve task tags).
func (s *TasksService) Tags(ctx context.Context, workspaceID string, taskID string, opts *TasksTagsOptions) (TasksTagsResponse, *Response, error) {
	q := opts.toQuery()
	var out TasksTagsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "tasks", taskID, "tags"),
		query:        q,
	}, &out)
	return out, resp, err
}

// TasksGroupWatchersOptions holds optional query parameters for [TasksService.GroupWatchers].
type TasksGroupWatchersOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *TasksGroupWatchersOptions) toQuery() url.Values {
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
	return q
}

// GroupWatchers calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/group_watchers (Retrieve task group watchers).
func (s *TasksService) GroupWatchers(ctx context.Context, workspaceID string, taskID string, opts *TasksGroupWatchersOptions) (TasksGroupWatchersResponse, *Response, error) {
	q := opts.toQuery()
	var out TasksGroupWatchersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "tasks", taskID, "group_watchers"),
		query:        q,
	}, &out)
	return out, resp, err
}

// PointEstimates calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/point_estimates (Retrieve task point estimates).
func (s *TasksService) PointEstimates(ctx context.Context, workspaceID string, taskID string) (TasksPointEstimatesResponse, *Response, error) {
	var out TasksPointEstimatesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "tasks", taskID, "point_estimates"),
	}, &out)
	return out, resp, err
}

// TimeEstimatesByUser calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user (Retrieve task time estimates by user).
func (s *TasksService) TimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string) (TaskTimeEstimatesResponse, *Response, error) {
	var out TaskTimeEstimatesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "tasks", taskID, "time_estimates_by_user"),
	}, &out)
	return out, resp, err
}

// ReplaceTimeEstimatesByUser calls PUT /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user (Replace task time estimates by user).
func (s *TasksService) ReplaceTimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string, req []TasksReplaceTimeEstimatesByUserRequestItem) (TaskTimeEstimatesUpdateResponse, *Response, error) {
	var out TaskTimeEstimatesUpdateResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v3Path("workspaces", workspaceID, "tasks", taskID, "time_estimates_by_user"),
		body:         req,
	}, &out)
	return out, resp, err
}

// UpdateTimeEstimatesByUser calls PATCH /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user (Update task time estimates by user).
func (s *TasksService) UpdateTimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string, req []TasksReplaceTimeEstimatesByUserRequestItem) (TaskTimeEstimatesUpdateResponse, *Response, error) {
	var out TaskTimeEstimatesUpdateResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: v3Path("workspaces", workspaceID, "tasks", taskID, "time_estimates_by_user"),
		body:         req,
	}, &out)
	return out, resp, err
}
