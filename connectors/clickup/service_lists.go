package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ListsService provides operations for ClickUp Lists endpoints.
type ListsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// ListsCreateRequest represents a ClickUp API Lists object.
type ListsCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Content is the content field.
	Content *string `json:"content,omitempty"`
	// MarkdownContent: Use `markdown_content` instead of `content` to format your List description.
	MarkdownContent *string `json:"markdown_content,omitempty"`
	// DueDate is the due_date field.
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// DueDateTime is the due_date_time field.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// Priority is the priority field.
	Priority *int64 `json:"priority,omitempty"`
	// Assignee: Include a `user_id` to assign this List.
	Assignee *int64 `json:"assignee,omitempty"`
	// Status: **Status** refers to the List color rather than the task Statuses available in the List.
	Status *string `json:"status,omitempty"`
}

// ListsUpdateRequest represents a ClickUp API Lists object.
type ListsUpdateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Content is the content field.
	Content *string `json:"content,omitempty"`
	// MarkdownContent: Use `markdown_content` instead of `content` to format your List description.
	MarkdownContent *string `json:"markdown_content,omitempty"`
	// DueDate is the due_date field.
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// DueDateTime is the due_date_time field.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// Priority is the priority field.
	Priority *int64 `json:"priority,omitempty"`
	// Assignee is the assignee field.
	Assignee *string `json:"assignee,omitempty"`
	// Status: **Status** refers to the List color rather than the task Statuses available in the List.
	Status *string `json:"status,omitempty"`
	// UnsetStatus: By default, this is `false.` To remove the List color use `unset_status: true`.
	UnsetStatus *bool `json:"unset_status,omitempty"`
}

// ListTemplateOptions configures template creation options for creating a List
// from a template.
type ListTemplateOptions struct {
	// ReturnImmediately returns before async template population completes.
	ReturnImmediately *bool `json:"return_immediately,omitempty"`
	// Content sets the List description.
	Content *string `json:"content,omitempty"`
	// TimeEstimate copies time estimates when true.
	TimeEstimate *bool `json:"time_estimate,omitempty"`
	// Automation copies automations when true.
	Automation *bool `json:"automation,omitempty"`
	// IncludeViews copies views when true.
	IncludeViews *bool `json:"include_views,omitempty"`
	// OldDueDate preserves original due dates when true.
	OldDueDate *bool `json:"old_due_date,omitempty"`
	// OldStartDate preserves original start dates when true.
	OldStartDate *bool `json:"old_start_date,omitempty"`
	// OldFollowers preserves watchers when true.
	OldFollowers *bool `json:"old_followers,omitempty"`
	// CommentAttachments copies comment attachments when true.
	CommentAttachments *bool `json:"comment_attachments,omitempty"`
	// RecurSettings copies recurrence settings when true.
	RecurSettings *bool `json:"recur_settings,omitempty"`
	// OldTags copies tags when true.
	OldTags *bool `json:"old_tags,omitempty"`
	// OldStatuses copies statuses when true.
	OldStatuses *bool `json:"old_statuses,omitempty"`
	// Subtasks copies subtasks when true.
	Subtasks *bool `json:"subtasks,omitempty"`
	// CustomType copies custom task types when true.
	CustomType *bool `json:"custom_type,omitempty"`
	// OldAssignees copies assignees when true.
	OldAssignees *bool `json:"old_assignees,omitempty"`
	// Attachments copies attachments when true.
	Attachments *bool `json:"attachments,omitempty"`
	// Comment copies comments when true.
	Comment *bool `json:"comment,omitempty"`
	// OldStatus copies task statuses when true.
	OldStatus *bool `json:"old_status,omitempty"`
	// ExternalDependencies copies external dependencies when true.
	ExternalDependencies *bool `json:"external_dependencies,omitempty"`
	// InternalDependencies copies internal dependencies when true.
	InternalDependencies *bool `json:"internal_dependencies,omitempty"`
	// Priority copies priorities when true.
	Priority *bool `json:"priority,omitempty"`
	// CustomFields copies custom fields when true.
	CustomFields *bool `json:"custom_fields,omitempty"`
	// OldChecklists copies checklists when true.
	OldChecklists *bool `json:"old_checklists,omitempty"`
	// Relationships copies relationships when true.
	Relationships *bool `json:"relationships,omitempty"`
	// OldSubtaskAssignees copies subtask assignees when true.
	OldSubtaskAssignees *bool `json:"old_subtask_assignees,omitempty"`
	// StartDate sets the new start date.
	StartDate *string `json:"start_date,omitempty"`
	// DueDate sets the new due date.
	DueDate *string `json:"due_date,omitempty"`
	// RemapStartDate remaps start dates relative to the new date when true.
	RemapStartDate *bool `json:"remap_start_date,omitempty"`
	// SkipWeekends skips weekends when remapping dates.
	SkipWeekends *bool `json:"skip_weekends,omitempty"`
	// Archived sets archive behavior (1=include, 2=exclude).
	Archived *int64 `json:"archived,omitempty"`
}

// ListsCreateFromFolderTemplateRequest represents a ClickUp API Lists object.
type ListsCreateFromFolderTemplateRequest struct {
	// Name: Name of the new List
	Name string `json:"name,omitempty"`
	// Options configures which template fields are copied.
	Options *ListTemplateOptions `json:"options,omitempty"`
}

// ListsCreateFromSpaceTemplateRequestOptions represents a ClickUp API Lists object.
type ListsCreateFromSpaceTemplateRequestOptions struct {
	// ReturnImmediately: Flag if newly created Object ID should be returned without waiting for the asset itself and all its nested assets to ...
	ReturnImmediately *bool `json:"return_immediately,omitempty"`
	// Content: List description
	Content *string `json:"content,omitempty"`
	// TimeEstimate: Include time (hours, minutes and seconds)
	TimeEstimate *float64 `json:"time_estimate,omitempty"`
	// Automation: Import automation settings
	Automation *bool `json:"automation,omitempty"`
	// IncludeViews: Import views
	IncludeViews *bool `json:"include_views,omitempty"`
	// OldDueDate: Import tasks' due dates
	OldDueDate *bool `json:"old_due_date,omitempty"`
	// OldStartDate: Import tasks' start dates
	OldStartDate *bool `json:"old_start_date,omitempty"`
	// OldFollowers: Import tasks' watchers
	OldFollowers *bool `json:"old_followers,omitempty"`
	// CommentAttachments: Import tasks' comment attachments
	CommentAttachments *bool `json:"comment_attachments,omitempty"`
	// RecurSettings: Import tasks' recurring settings
	RecurSettings *bool `json:"recur_settings,omitempty"`
	// OldTags: Import tasks' tags
	OldTags *bool `json:"old_tags,omitempty"`
	// OldStatuses: Import tasks' status settings
	OldStatuses *bool `json:"old_statuses,omitempty"`
	// Subtasks: Import tasks' subtasks
	Subtasks *bool `json:"subtasks,omitempty"`
	// CustomType: Import tasks' task types
	CustomType *bool `json:"custom_type,omitempty"`
	// OldAssignees: Import tasks' assignees
	OldAssignees *bool `json:"old_assignees,omitempty"`
	// Attachments: Import tasks' attachments
	Attachments *bool `json:"attachments,omitempty"`
	// Comment: Import tasks' comments
	Comment *bool `json:"comment,omitempty"`
	// OldStatus: Import tasks' current statuses
	OldStatus *bool `json:"old_status,omitempty"`
	// ExternalDependencies: Import tasks' external dependencies
	ExternalDependencies *bool `json:"external_dependencies,omitempty"`
	// InternalDependencies: Import tasks' internal dependencies
	InternalDependencies *bool `json:"internal_dependencies,omitempty"`
	// Priority: Import tasks' priorities
	Priority *bool `json:"priority,omitempty"`
	// CustomFields: Import tasks' Custom Fields
	CustomFields *bool `json:"custom_fields,omitempty"`
	// OldChecklists: Import tasks' checklists
	OldChecklists *bool `json:"old_checklists,omitempty"`
	// Relationships: Import tasks' relationships
	Relationships *bool `json:"relationships,omitempty"`
	// OldSubtaskAssignees: Import tasks' subtask assignees
	OldSubtaskAssignees *bool `json:"old_subtask_assignees,omitempty"`
	// StartDate: Project start date for remapping dates
	StartDate *EpochMillis `json:"start_date,omitempty"`
	// DueDate: Project due date for remapping dates
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// RemapStartDate: Remap start dates
	RemapStartDate *bool `json:"remap_start_date,omitempty"`
	// SkipWeekends: Skip weekends when remapping dates
	SkipWeekends *bool `json:"skip_weekends,omitempty"`
	// Archived: Include archived tasks
	Archived *int64 `json:"archived,omitempty"`
}

// ListsCreateFromSpaceTemplateRequest represents a ClickUp API Lists object.
type ListsCreateFromSpaceTemplateRequest struct {
	// Name: Name of the new List
	Name string `json:"name,omitempty"`
	// Options: Options for creating the List
	Options ListsCreateFromSpaceTemplateRequestOptions `json:"options,omitzero"`
}

// ListsListOptions holds optional query parameters for [ListsService.List].
type ListsListOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
}

// toQuery encodes o into URL query values.
func (o *ListsListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Archived != nil {
		q.Set("archived", strconv.FormatBool(*o.Archived))
	}
	return q
}

// List calls GET /v2/folder/{folder_id}/list (Get Lists).
func (s *ListsService) List(ctx context.Context, folderID string, opts *ListsListOptions) (ListsListResponse, *Response, error) {
	q := opts.toQuery()
	var out ListsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("folder", folderID, "list"),
		query:        q,
	}, &out)
	return out, resp, err
}

// Create calls POST /v2/folder/{folder_id}/list (Create List).
func (s *ListsService) Create(ctx context.Context, folderID string, req ListsCreateRequest) (List, *Response, error) {
	var out List
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("folder", folderID, "list"),
		body:         req,
	}, &out)
	return out, resp, err
}

// ListsListFolderlessOptions holds optional query parameters for [ListsService.ListFolderless].
type ListsListFolderlessOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
}

// toQuery encodes o into URL query values.
func (o *ListsListFolderlessOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Archived != nil {
		q.Set("archived", strconv.FormatBool(*o.Archived))
	}
	return q
}

// ListFolderless calls GET /v2/space/{space_id}/list (Get Folderless Lists).
func (s *ListsService) ListFolderless(ctx context.Context, spaceID string, opts *ListsListFolderlessOptions) (ListsListResponse, *Response, error) {
	q := opts.toQuery()
	var out ListsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("space", spaceID, "list"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreateFolderless calls POST /v2/space/{space_id}/list (Create Folderless List).
func (s *ListsService) CreateFolderless(ctx context.Context, spaceID string, req ListsCreateRequest) (List, *Response, error) {
	var out List
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("space", spaceID, "list"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Get calls GET /v2/list/{list_id} (Get List).
func (s *ListsService) Get(ctx context.Context, listID string) (List, *Response, error) {
	var out List
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("list", listID),
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/list/{list_id} (Update List).
func (s *ListsService) Update(ctx context.Context, listID string, req ListsUpdateRequest) (List, *Response, error) {
	var out List
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("list", listID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/list/{list_id} (Delete List).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ListsService) Delete(ctx context.Context, listID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("list", listID),
	}, nil)
}

// AddTask calls POST /v2/list/{list_id}/task/{task_id} (Add Task To List).
func (s *ListsService) AddTask(ctx context.Context, listID string, taskID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("list", listID, "task", taskID),
	}, nil)
}

// RemoveTask calls DELETE /v2/list/{list_id}/task/{task_id} (Remove Task From List).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ListsService) RemoveTask(ctx context.Context, listID string, taskID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("list", listID, "task", taskID),
	}, nil)
}

// CreateFromFolderTemplate calls POST /v2/folder/{folder_id}/list_template/{template_id} (Create List From Template in Folder).
func (s *ListsService) CreateFromFolderTemplate(ctx context.Context, folderID string, templateID string, req ListsCreateFromFolderTemplateRequest) (ListResponse, *Response, error) {
	var out ListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("folder", folderID, "list_template", templateID),
		body:         req,
	}, &out)
	return out, resp, err
}

// CreateFromSpaceTemplate calls POST /v2/space/{space_id}/list_template/{template_id} (Create List From Template in Space).
func (s *ListsService) CreateFromSpaceTemplate(ctx context.Context, spaceID string, templateID string, req ListsCreateFromSpaceTemplateRequest) (ListResponse, *Response, error) {
	var out ListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("space", spaceID, "list_template", templateID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Members calls GET /v2/list/{list_id}/member (Get List Members).
func (s *ListsService) Members(ctx context.Context, listID string) (MembersResponse, *Response, error) {
	var out MembersResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("list", listID, "member"),
	}, &out)
	return out, resp, err
}
