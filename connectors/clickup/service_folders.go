package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// FoldersService provides operations for ClickUp Folders endpoints.
type FoldersService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// FoldersCreateRequest represents a ClickUp API Folders object.
type FoldersCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// ParentFolderID: ID of an existing Folder to create this Folder inside of as a subfolder. The parent Folder must belong to the same Sp...
	ParentFolderID *StringID `json:"parent_folder_id,omitempty"`
}

// FoldersUpdateRequest represents a ClickUp API Folders object.
type FoldersUpdateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
}

// FoldersMoveRequest represents a ClickUp API Folders object.
type FoldersMoveRequest struct {
	// ParentFolderID: ID of the Folder to nest this Folder inside of, making it a subfolder. The destination Folder must be in the same Wor...
	ParentFolderID *StringID `json:"parent_folder_id,omitempty"`
	// SpaceID: ID of the Space to move this Folder to as a top-level Folder. Ignored when `parent_folder_id` is also provided, in wh...
	SpaceID *StringID `json:"space_id,omitempty"`
	// Position: Position of the Folder among its siblings in the destination. Defaults to the top of the destination when omitted.
	Position *int64 `json:"position,omitempty"`
	// CustomTypeMap maps source task type IDs in the Folder to destination task type IDs after the move.
	CustomTypeMap map[string]int64 `json:"custom_type_map,omitempty"`
}

// FoldersCreateFromTemplateRequestOptions represents a ClickUp API Folders object.
type FoldersCreateFromTemplateRequestOptions struct {
	// ReturnImmediately: Flag if newly created Object ID should be returned without waiting for the asset itself and all its nested assets to ...
	ReturnImmediately *bool `json:"return_immediately,omitempty"`
	// Content: List description
	Content *string `json:"content,omitempty"`
	// TimeEstimate: Include time (hours, minutes and seconds)
	TimeEstimate *bool `json:"time_estimate,omitempty"`
	// Automation: Import automation options
	Automation *bool `json:"automation,omitempty"`
	// IncludeViews: Import views
	IncludeViews *bool `json:"include_views,omitempty"`
	// OldDueDate: Import tasks due dates
	OldDueDate *bool `json:"old_due_date,omitempty"`
	// OldStartDate: Import tasks start dates
	OldStartDate *bool `json:"old_start_date,omitempty"`
	// OldFollowers: Import tasks watchers
	OldFollowers *bool `json:"old_followers,omitempty"`
	// CommentAttachments: Import tasks comment attachments
	CommentAttachments *bool `json:"comment_attachments,omitempty"`
	// RecurSettings: Import tasks recurring settings
	RecurSettings *bool `json:"recur_settings,omitempty"`
	// OldTags: Import tasks tags
	OldTags *bool `json:"old_tags,omitempty"`
	// OldStatuses: Import tasks status settings
	OldStatuses *bool `json:"old_statuses,omitempty"`
	// Subtasks: Import tasks subtasks
	Subtasks *bool `json:"subtasks,omitempty"`
	// CustomType: Import tasks types
	CustomType *bool `json:"custom_type,omitempty"`
	// OldAssignees: Import tasks assignees
	OldAssignees *bool `json:"old_assignees,omitempty"`
	// Attachments: Import tasks attachments
	Attachments *bool `json:"attachments,omitempty"`
	// Comment: Import tasks comments
	Comment *bool `json:"comment,omitempty"`
	// OldStatus: Import tasks current statuses
	OldStatus *bool `json:"old_status,omitempty"`
	// ExternalDependencies: Import tasks external dependencies
	ExternalDependencies *bool `json:"external_dependencies,omitempty"`
	// InternalDependencies: Import tasks internal dependencies
	InternalDependencies *bool `json:"internal_dependencies,omitempty"`
	// Priority: Import tasks priority
	Priority *bool `json:"priority,omitempty"`
	// CustomFields: Import tasks Custom Fields
	CustomFields *bool `json:"custom_fields,omitempty"`
	// OldChecklists: Import tasks checklists
	OldChecklists *bool `json:"old_checklists,omitempty"`
	// Relationships: Import tasks relationships
	Relationships *bool `json:"relationships,omitempty"`
	// OldSubtaskAssignees: Import tasks subtasks and assignees combination
	OldSubtaskAssignees *bool `json:"old_subtask_assignees,omitempty"`
	// StartDate: Project start date for remapping dates
	StartDate *EpochMillis `json:"start_date,omitempty"`
	// DueDate: Project due date for remapping dates
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// RemapStartDate: Remap start dates
	RemapStartDate *bool `json:"remap_start_date,omitempty"`
	// SkipWeekends: Skip weekends when remapping dates
	SkipWeekends *bool `json:"skip_weekends,omitempty"`
	// Archived: Include archived tasks (1 or 2 or null)
	Archived *int64 `json:"archived,omitempty"`
}

// FoldersCreateFromTemplateRequest represents a ClickUp API Folders object.
type FoldersCreateFromTemplateRequest struct {
	// Name: Name of the new Folder
	Name string `json:"name,omitempty"`
	// ParentFolderID: ID of an existing Folder to create this Folder inside of as a subfolder. The parent Folder must belong to the same Sp...
	ParentFolderID *StringID `json:"parent_folder_id,omitempty"`
	// Options: Options for creating the Folder
	Options FoldersCreateFromTemplateRequestOptions `json:"options,omitzero"`
}

// FoldersListOptions holds optional query parameters for [FoldersService.List].
type FoldersListOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
}

// toQuery encodes o into URL query values.
func (o *FoldersListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Archived != nil {
		q.Set("archived", strconv.FormatBool(*o.Archived))
	}
	return q
}

// List calls GET /v2/space/{space_id}/folder (Get Folders).
func (s *FoldersService) List(ctx context.Context, spaceID string, opts *FoldersListOptions) (FoldersListResponse, *Response, error) {
	q := opts.toQuery()
	var out FoldersListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("space", spaceID, "folder"),
		query:        q,
	}, &out)
	return out, resp, err
}

// Create calls POST /v2/space/{space_id}/folder (Create Folder).
func (s *FoldersService) Create(ctx context.Context, spaceID string, req FoldersCreateRequest) (Folder, *Response, error) {
	var out Folder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("space", spaceID, "folder"),
		body:         req,
	}, &out)
	return out, resp, err
}

// FoldersGetOptions holds optional query parameters for [FoldersService.Get].
type FoldersGetOptions struct {
	// IncludeSubfolders sets the include_subfolders query parameter.
	IncludeSubfolders *bool
}

// toQuery encodes o into URL query values.
func (o *FoldersGetOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeSubfolders != nil {
		q.Set("include_subfolders", strconv.FormatBool(*o.IncludeSubfolders))
	}
	return q
}

// Get calls GET /v2/folder/{folder_id} (Get Folder).
func (s *FoldersService) Get(ctx context.Context, folderID string, opts *FoldersGetOptions) (Folder, *Response, error) {
	q := opts.toQuery()
	var out Folder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("folder", folderID),
		query:        q,
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/folder/{folder_id} (Update Folder).
func (s *FoldersService) Update(ctx context.Context, folderID string, req FoldersUpdateRequest) (Folder, *Response, error) {
	var out Folder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("folder", folderID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/folder/{folder_id} (Delete Folder).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *FoldersService) Delete(ctx context.Context, folderID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("folder", folderID),
	}, nil)
}

// Move calls PUT /v2/folder/{folder_id}/position (Move Folder).
func (s *FoldersService) Move(ctx context.Context, folderID string, req FoldersMoveRequest) (Folder, *Response, error) {
	var out Folder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("folder", folderID, "position"),
		body:         req,
	}, &out)
	return out, resp, err
}

// CreateFromTemplate calls POST /v2/space/{space_id}/folder_template/{template_id} (Create Folder from template).
func (s *FoldersService) CreateFromTemplate(ctx context.Context, spaceID string, templateID string, req FoldersCreateFromTemplateRequest) (FolderResponse, *Response, error) {
	var out FolderResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("space", spaceID, "folder_template", templateID),
		body:         req,
	}, &out)
	return out, resp, err
}
