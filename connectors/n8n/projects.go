package n8n

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ProjectsService provides operations on n8n projects, project members, and
// folders. Multiple team projects require a paid n8n Enterprise license.
type ProjectsService struct {
	// client is the owning SDK client.
	client *Client
}

// Project represents an n8n project (personal or team).
type Project struct {
	// ID is the unique project identifier.
	ID string `json:"id,omitempty"`
	// Name is the project display name.
	Name string `json:"name"`
	// Type is the project kind ("personal" or "team").
	Type string `json:"type,omitempty"`
	// Description is the optional project description.
	Description string `json:"description,omitempty"`
	// CreatorID is the identifier of the user who created the project.
	CreatorID string `json:"creatorId,omitempty"`
	// Icon holds optional icon metadata for the project.
	Icon *ProjectIconDetail `json:"icon,omitempty"`
	// CustomTelemetryTags holds custom key-value telemetry tags for the project.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
	// Role is the caller's role in the project, when returned on creation.
	Role string `json:"role,omitempty"`
	// Scopes lists the caller's permission scopes in the project, when returned.
	Scopes []string `json:"scopes,omitempty"`
	// CreatedAt is the timestamp when the project was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the project was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Project] while preserving unknown fields in Extra.
func (p *Project) UnmarshalJSON(data []byte) error {
	type alias Project
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes a [Project] including any unknown fields in Extra.
func (p Project) MarshalJSON() ([]byte, error) {
	type alias Project
	return marshalWithExtra(alias(p), p.Extra)
}

// ProjectIconDetail configures an icon or emoji with optional color on a
// [Project].
type ProjectIconDetail struct {
	// Type is the icon kind ("emoji" or "icon").
	Type string `json:"type"`
	// Value is the emoji character or icon name.
	Value string `json:"value"`
	// Color is an optional icon color.
	Color string `json:"color,omitempty"`
}

// ProjectUserRelation associates a user with a role inside a project.
type ProjectUserRelation struct {
	// UserID is the target user identifier.
	UserID string `json:"userId"`
	// Role is the project role slug to assign.
	Role string `json:"role"`
}

// ProjectAddUsersRequest holds parameters for [ProjectsService.AddUsers].
type ProjectAddUsersRequest struct {
	// Relations lists the user-role bindings to add to the project.
	Relations []ProjectUserRelation `json:"relations"`
}

// ProjectUserRoleRequest holds parameters for [ProjectsService.ChangeUserRole].
type ProjectUserRoleRequest struct {
	// Role is the new project role slug for the user.
	Role string `json:"role"`
}

// FolderParentRef references the parent folder of a [Folder].
type FolderParentRef struct {
	// ID is the parent folder identifier.
	ID string `json:"id"`
	// Name is the parent folder name.
	Name string `json:"name,omitempty"`
	// ParentFolderID is the grandparent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
}

// FolderHomeProject summarizes the project containing a [Folder].
type FolderHomeProject struct {
	// ID is the project identifier.
	ID string `json:"id"`
	// Name is the project display name.
	Name string `json:"name"`
	// Type is the project kind ("personal" or "team").
	Type string `json:"type"`
	// Icon holds optional project icon metadata.
	Icon *ProjectIconDetail `json:"icon,omitempty"`
}

// Folder represents a folder inside an n8n project.
type Folder struct {
	// ID is the unique folder identifier.
	ID string `json:"id"`
	// Name is the folder display name.
	Name string `json:"name"`
	// ParentFolderID is the parent folder identifier, if nested.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ParentFolder holds parent folder metadata when returned in list responses.
	ParentFolder *FolderParentRef `json:"parentFolder,omitempty"`
	// HomeProject holds owning project metadata when returned in list responses.
	HomeProject *FolderHomeProject `json:"homeProject,omitempty"`
	// Path lists the folder path segments from project root.
	Path []string `json:"path,omitempty"`
	// Tags holds tags associated with workflows in the folder.
	Tags []Tag `json:"tags,omitempty"`
	// SubFolderCount is the number of direct subfolders (list response).
	SubFolderCount int `json:"subFolderCount,omitempty"`
	// WorkflowCount is the number of workflows in the folder (list response).
	WorkflowCount int `json:"workflowCount,omitempty"`
	// TotalSubFolders is the total subfolder count (get response).
	TotalSubFolders int `json:"totalSubFolders,omitempty"`
	// TotalWorkflows is the total workflow count (get response).
	TotalWorkflows int `json:"totalWorkflows,omitempty"`
	// CreatedAt is the timestamp when the folder was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the folder was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [Folder] while preserving unknown fields in Extra.
func (f *Folder) UnmarshalJSON(data []byte) error {
	type alias Folder
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// MarshalJSON encodes a [Folder] including any unknown fields in Extra.
func (f Folder) MarshalJSON() ([]byte, error) {
	type alias Folder
	return marshalWithExtra(alias(f), f.Extra)
}

// FolderListOptions configures [ProjectsService.ListFolders].
type FolderListOptions struct {
	// Filter is an optional JSON-encoded filter expression.
	Filter string
	// Select is an optional field selection expression.
	Select string
	// SortBy specifies the sort order (for example, "name:asc").
	SortBy string
	// Skip is the pagination offset (number of items to skip).
	Skip int
	// Take is the maximum number of items to return.
	Take int
}

// toQuery converts FolderListOptions into URL query parameters.
func (o FolderListOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Filter != "" {
		q.Set("filter", o.Filter)
	}
	if o.Select != "" {
		q.Set("select", o.Select)
	}
	if o.SortBy != "" {
		q.Set("sortBy", o.SortBy)
	}
	if o.Skip > 0 {
		q.Set("skip", strconv.Itoa(o.Skip))
	}
	if o.Take > 0 {
		q.Set("take", strconv.Itoa(o.Take))
	}
	return q
}

// FolderList is returned by [ProjectsService.ListFolders].
type FolderList struct {
	// Data holds the matching folders.
	Data []Folder `json:"data"`
	// Count is the total count of matching folders.
	Count int `json:"count"`
}

// FolderUpsert holds parameters for [ProjectsService.CreateFolder] and
// [ProjectsService.UpdateFolder].
type FolderUpsert struct {
	// Name is the folder display name.
	Name string `json:"name,omitempty"`
	// ParentFolderID is the optional parent folder identifier.
	ParentFolderID string `json:"parentFolderId,omitempty"`
}

// List returns a single page of projects.
func (s *ProjectsService) List(ctx context.Context, opts ListOptions) (Page[Project], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[Project]{}, nil, err
	}
	var out Page[Project]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"projects"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// All returns an iterator over all projects.
func (s *ProjectsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Project, error] {
	return paginate(ctx, opts, func(ctx context.Context, lo ListOptions) (Page[Project], error) {
		page, _, err := s.List(ctx, lo)
		return page, err
	})
}

// projectCreatePayload holds only the writable fields accepted by POST /projects.
type projectCreatePayload struct {
	// ID is an optional client-specified project identifier.
	ID string `json:"id,omitempty"`
	// Name is the project display name.
	Name string `json:"name"`
	// Description is the optional project description.
	Description string `json:"description,omitempty"`
	// Icon holds optional icon metadata for the project.
	Icon *ProjectIconDetail `json:"icon,omitempty"`
	// CustomTelemetryTags holds custom key-value telemetry tags for the project.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
}

// projectUpdatePayload holds only the writable fields accepted by
// PUT /projects/{projectId}.
type projectUpdatePayload struct {
	// Name is the project display name.
	Name string `json:"name"`
}

// Create creates a new project. Requires a paid n8n Enterprise license for
// team projects. Read-only fields and Extra on in are omitted.
func (s *ProjectsService) Create(ctx context.Context, in Project, opts ...CallOption) (*Project, *Response, error) {
	payload := projectCreatePayload{
		ID:                  in.ID,
		Name:                in.Name,
		Description:         in.Description,
		Icon:                in.Icon,
		CustomTelemetryTags: in.CustomTelemetryTags,
	}
	var out Project
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"projects"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// Update updates a project's metadata. Read-only fields and Extra on in are
// omitted.
func (s *ProjectsService) Update(ctx context.Context, projectID string, in Project, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodPut, []string{"projects", projectID}, nil, projectUpdatePayload{Name: in.Name}, nil, opts...)
}

// Delete permanently deletes a project. This operation deletes data and is
// never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *ProjectsService) Delete(ctx context.Context, projectID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"projects", projectID}, nil, nil, nil, opts...)
}

// ListUsers returns a single page of users belonging to a project.
func (s *ProjectsService) ListUsers(ctx context.Context, projectID string, opts ListOptions) (Page[User], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[User]{}, nil, err
	}
	var out Page[User]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"projects", projectID, "users"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// AddUsers adds one or more users to a project.
func (s *ProjectsService) AddUsers(ctx context.Context, projectID string, in ProjectAddUsersRequest, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodPost, []string{"projects", projectID, "users"}, nil, in, nil, opts...)
}

// ChangeUserRole updates a user's role within a project.
func (s *ProjectsService) ChangeUserRole(ctx context.Context, projectID, userID string, in ProjectUserRoleRequest, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodPatch, []string{"projects", projectID, "users", userID}, nil, in, nil, opts...)
}

// RemoveUser removes a user from a project. This operation removes access and
// is never retried automatically unless [WithIdempotencyKey] is supplied.
func (s *ProjectsService) RemoveUser(ctx context.Context, projectID, userID string, opts ...CallOption) (*Response, error) {
	return s.client.doAPI(ctx, http.MethodDelete, []string{"projects", projectID, "users", userID}, nil, nil, nil, opts...)
}

// ListFolders returns folders inside a project matching opts.
func (s *ProjectsService) ListFolders(ctx context.Context, projectID string, opts FolderListOptions) (*FolderList, *Response, error) {
	var out FolderList
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"projects", projectID, "folders"}, opts.toQuery(), nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateFolder creates a folder inside a project.
func (s *ProjectsService) CreateFolder(ctx context.Context, projectID string, in FolderUpsert, opts ...CallOption) (*Folder, *Response, error) {
	var out Folder
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"projects", projectID, "folders"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetFolder retrieves a folder by ID.
func (s *ProjectsService) GetFolder(ctx context.Context, projectID, folderID string) (*Folder, *Response, error) {
	var out Folder
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"projects", projectID, "folders", folderID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateFolder updates a folder's name or parent folder.
func (s *ProjectsService) UpdateFolder(ctx context.Context, projectID, folderID string, in FolderUpsert, opts ...CallOption) (*Folder, *Response, error) {
	var out Folder
	resp, err := s.client.doAPI(ctx, http.MethodPatch, []string{"projects", projectID, "folders", folderID}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteFolder permanently deletes a folder, optionally transferring contents
// to transferToFolderID. This operation deletes data and is never retried
// automatically unless [WithIdempotencyKey] is supplied.
func (s *ProjectsService) DeleteFolder(ctx context.Context, projectID, folderID, transferToFolderID string, opts ...CallOption) (*Response, error) {
	var q url.Values
	if transferToFolderID != "" {
		q = url.Values{"transferToFolderId": {transferToFolderID}}
	}
	return s.client.doAPI(ctx, http.MethodDelete, []string{"projects", projectID, "folders", folderID}, q, nil, nil, opts...)
}
