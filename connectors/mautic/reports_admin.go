package mautic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Report represents a Mautic report definition and optional fetched data.
type Report struct {
	// ID is the report identifier.
	ID FlexInt `json:"id"`
	// Name is the report name.
	Name string `json:"name"`
	// Description is the report description.
	Description string `json:"description"`
	// Source is the data source table key (e.g. "emails", "leads").
	Source string `json:"source"`
	// IsPublished indicates whether the report is published.
	IsPublished bool `json:"isPublished"`
	// Columns lists the report column keys.
	Columns []string `json:"columns"`
	// Filters holds the report filter rules.
	Filters ListMap[ReportFilter] `json:"filters"`
	// DateAdded is when the report was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the report was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic (including report data rows).
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *Report) UnmarshalJSON(data []byte) error {
	type alias Report
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// ReportInput holds fields for creating, updating, or replacing a [Report].
type ReportInput struct {
	// ID is used in batch edit payloads to identify the target report.
	ID *int `json:"id,omitempty"`
	// Name sets the report name.
	Name *string `json:"name,omitempty"`
	// Description sets the report description.
	Description *string `json:"description,omitempty"`
	// Source sets the data source key.
	Source *string `json:"source,omitempty"`
	// IsPublished sets whether the report is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Columns sets the report columns.
	Columns []string `json:"columns,omitempty"`
	// Filters sets the report filter rules.
	Filters []ReportFilter `json:"filters,omitempty"`
}

// ReportGetOptions configures date range and pagination parameters for
// [ReportsService.Get] (GET /api/reports/{id}).
type ReportGetOptions struct {
	// DateFrom is the start date filter (YYYY-MM-DD).
	DateFrom string
	// DateTo is the end date filter (YYYY-MM-DD).
	DateTo string
	// Page is the 1-based page number for report rows.
	Page int
	// Limit is the maximum number of rows per page.
	Limit int
}

// toQuery encodes o into URL query parameters.
func (o ReportGetOptions) toQuery() url.Values {
	q := url.Values{}
	if o.DateFrom != "" {
		q.Set("dateFrom", o.DateFrom)
	}
	if o.DateTo != "" {
		q.Set("dateTo", o.DateTo)
	}
	if o.Page > 0 {
		q.Set("page", strconv.Itoa(o.Page))
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	return q
}

// ReportsService provides access to Mautic report endpoints.
type ReportsService struct {
	// crud implements the 10 standard report routes.
	crud entityCRUD[Report, ReportInput]
}

// newReportsService constructs a [ReportsService] bound to c.
func newReportsService(c *Client) *ReportsService {
	return &ReportsService{
		crud: entityCRUD[Report, ReportInput]{
			client:      c,
			basePath:    []string{"api", "reports"},
			singularKey: "report",
			pluralKey:   "reports",
			codec:       reportCodec(),
		},
	}
}

// List returns a single page of reports matching opts.
func (s *ReportsService) List(ctx context.Context, opts ListOptions) (Page[Report], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all reports matching opts.
func (s *ReportsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Report, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single report by ID with optional date range and pagination.
func (s *ReportsService) Get(ctx context.Context, id int, opts ...ReportGetOptions) (Report, *Response, error) {
	var q url.Values
	if len(opts) > 0 {
		q = opts[0].toQuery()
	}
	return s.crud.get(ctx, id, q)
}

// Create creates a new report.
func (s *ReportsService) Create(ctx context.Context, in ReportInput) (Report, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple reports in one request.
func (s *ReportsService) BatchCreate(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of report id.
func (s *ReportsService) Replace(ctx context.Context, id int, in ReportInput) (Report, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to report id.
func (s *ReportsService) Update(ctx context.Context, id int, in ReportInput) (Report, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple reports.
func (s *ReportsService) BatchReplace(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple reports.
func (s *ReportsService) BatchUpdate(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes report id. Never retried automatically.
func (s *ReportsService) Delete(ctx context.Context, id int) (Report, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all reports listed in ids. Never retried automatically.
func (s *ReportsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Report], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// StatsTablesResponse holds available statistics tables returned by GET /api/stats.
type StatsTablesResponse struct {
	// AvailableTables lists the queryable statistics table names.
	AvailableTables []string `json:"availableTables"`
	// TableColumns maps table names to their available column definitions.
	TableColumns json.RawMessage `json:"tableColumns"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *StatsTablesResponse) UnmarshalJSON(data []byte) error {
	type alias StatsTablesResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// StatsQueryOptions configures queries to GET /api/stats/{table}.
type StatsQueryOptions struct {
	// Start is the row offset.
	Start int
	// Limit is the maximum number of rows.
	Limit int
	// Order is a serialized Mautic order expression.
	Order string
	// Where is a serialized Mautic where filter expression.
	Where string
}

// toQuery encodes o into URL query parameters.
func (o StatsQueryOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Start > 0 {
		q.Set("start", strconv.Itoa(o.Start))
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Order != "" {
		q.Set("order", o.Order)
	}
	if o.Where != "" {
		q.Set("where", o.Where)
	}
	return q
}

// StatsRowsResponse holds rows returned by GET /api/stats/{table}.
type StatsRowsResponse struct {
	// Total is the total number of matching rows.
	Total FlexInt `json:"total"`
	// Stats holds the raw JSON row objects.
	Stats []json.RawMessage `json:"stats"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *StatsRowsResponse) UnmarshalJSON(data []byte) error {
	type alias StatsRowsResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// StatsService provides read-only access to Mautic statistics tables.
type StatsService struct {
	// client is the owning HTTP client.
	client *Client
}

// ListTables lists all queryable statistics tables via GET /api/stats.
func (s *StatsService) ListTables(ctx context.Context) (StatsTablesResponse, *Response, error) {
	var out StatsTablesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "stats"},
	}, &out)
	return out, resp, err
}

// GetTable queries rows from statistics table via GET /api/stats/{table}.
func (s *StatsService) GetTable(ctx context.Context, table string, opts StatsQueryOptions) (StatsRowsResponse, *Response, error) {
	if strings.TrimSpace(table) == "" {
		return StatsRowsResponse{}, nil, errors.New("mautic: stats table name must not be empty")
	}
	var out StatsRowsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "stats", table},
		query:        opts.toQuery(),
	}, &out)
	return out, resp, err
}

// Role represents a Mautic access control role.
type Role struct {
	// ID is the role identifier.
	ID FlexInt `json:"id"`
	// Name is the role name.
	Name string `json:"name"`
	// Description is the role description.
	Description string `json:"description"`
	// IsAdmin indicates whether the role grants full administrator privileges.
	IsAdmin bool `json:"isAdmin"`
	// IsPublished indicates whether the role is published.
	IsPublished bool `json:"isPublished"`
	// RawPermissions holds the raw JSON permission map.
	RawPermissions json.RawMessage `json:"rawPermissions"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *Role) UnmarshalJSON(data []byte) error {
	type alias Role
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// RoleInput holds fields for creating, updating, or replacing a [Role].
type RoleInput struct {
	// ID is used in batch edit payloads to identify the target role.
	ID *int `json:"id,omitempty"`
	// Name sets the role name.
	Name *string `json:"name,omitempty"`
	// Description sets the role description.
	Description *string `json:"description,omitempty"`
	// IsAdmin sets administrator status.
	IsAdmin *bool `json:"isAdmin,omitempty"`
	// IsPublished sets whether the role is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// RawPermissions sets the permission map.
	RawPermissions json.RawMessage `json:"rawPermissions,omitempty"`
}

// RolesService provides access to Mautic role endpoints.
type RolesService struct {
	// crud implements the 10 standard role routes.
	crud entityCRUD[Role, RoleInput]
}

// newRolesService constructs a [RolesService] bound to c.
func newRolesService(c *Client) *RolesService {
	return &RolesService{
		crud: entityCRUD[Role, RoleInput]{
			client:      c,
			basePath:    []string{"api", "roles"},
			singularKey: "role",
			pluralKey:   "roles",
			codec:       roleCodec(),
		},
	}
}

// List returns a single page of roles matching opts.
func (s *RolesService) List(ctx context.Context, opts ListOptions) (Page[Role], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all roles matching opts.
func (s *RolesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Role, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single role by ID.
func (s *RolesService) Get(ctx context.Context, id int) (Role, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new role.
func (s *RolesService) Create(ctx context.Context, in RoleInput) (Role, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple roles in one request.
func (s *RolesService) BatchCreate(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of role id.
func (s *RolesService) Replace(ctx context.Context, id int, in RoleInput) (Role, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to role id.
func (s *RolesService) Update(ctx context.Context, id int, in RoleInput) (Role, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple roles.
func (s *RolesService) BatchReplace(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple roles.
func (s *RolesService) BatchUpdate(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes role id. Never retried automatically.
func (s *RolesService) Delete(ctx context.Context, id int) (Role, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all roles listed in ids. Never retried automatically.
func (s *RolesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Role], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// User represents a Mautic administrative user.
type User struct {
	// ID is the user identifier.
	ID FlexInt `json:"id"`
	// Username is the login username.
	Username string `json:"username"`
	// FirstName is the user's first name.
	FirstName string `json:"firstName"`
	// LastName is the user's last name.
	LastName string `json:"lastName"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Position is the user's job title.
	Position string `json:"position"`
	// Timezone is the user's IANA timezone.
	Timezone string `json:"timezone"`
	// Locale is the user's UI locale.
	Locale string `json:"locale"`
	// IsPublished indicates whether the user account is active.
	IsPublished bool `json:"isPublished"`
	// Role is the user's assigned access role.
	Role Role `json:"role"`
	// DateAdded is when the user was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the user was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (u *User) UnmarshalJSON(data []byte) error {
	type alias User
	return unmarshalWithExtra(data, (*alias)(u), &u.Extra)
}

// UserInput holds fields for creating, updating, or replacing a [User].
type UserInput struct {
	// ID is used in batch edit payloads to identify the target user.
	ID *int `json:"id,omitempty"`
	// Username sets the login username.
	Username *string `json:"username,omitempty"`
	// FirstName sets the first name.
	FirstName *string `json:"firstName,omitempty"`
	// LastName sets the last name.
	LastName *string `json:"lastName,omitempty"`
	// Email sets the email address.
	Email *string `json:"email,omitempty"`
	// Position sets the job title.
	Position *string `json:"position,omitempty"`
	// Timezone sets the IANA timezone.
	Timezone *string `json:"timezone,omitempty"`
	// Locale sets the UI locale.
	Locale *string `json:"locale,omitempty"`
	// IsPublished sets whether the user is active.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Role sets the role ID.
	Role *int `json:"role,omitempty"`
	// PlainPassword sets the password and confirmation pair using [Secret].
	PlainPassword *UserPasswordInput `json:"plainPassword,omitempty"`
}

// PermissionCheckInput holds permission keys to evaluate for a user.
type PermissionCheckInput struct {
	// Permissions is the list of Mautic permission strings (e.g. "lead:leads:viewown").
	Permissions []string `json:"permissions"`
}

// PermissionCheckResponse holds the boolean permission evaluation results.
type PermissionCheckResponse struct {
	// Permissions maps each requested permission string to true or false.
	Permissions map[string]bool `json:"permissions"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *PermissionCheckResponse) UnmarshalJSON(data []byte) error {
	type alias PermissionCheckResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// UsersService provides access to Mautic user endpoints.
type UsersService struct {
	// crud implements the 10 standard user routes.
	crud entityCRUD[User, UserInput]
	// client is the owning HTTP client for custom user routes.
	client *Client
}

// newUsersService constructs a [UsersService] bound to c.
func newUsersService(c *Client) *UsersService {
	return &UsersService{
		crud: entityCRUD[User, UserInput]{
			client:      c,
			basePath:    []string{"api", "users"},
			singularKey: "user",
			pluralKey:   "users",
			codec:       userCodec(),
		},
		client: c,
	}
}

// List returns a single page of users matching opts.
func (s *UsersService) List(ctx context.Context, opts ListOptions) (Page[User], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all users matching opts.
func (s *UsersService) All(ctx context.Context, opts ListOptions) iter.Seq2[User, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single user by ID.
func (s *UsersService) Get(ctx context.Context, id int) (User, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new user.
func (s *UsersService) Create(ctx context.Context, in UserInput) (User, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple users in one request.
func (s *UsersService) BatchCreate(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of user id.
func (s *UsersService) Replace(ctx context.Context, id int, in UserInput) (User, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to user id.
func (s *UsersService) Update(ctx context.Context, id int, in UserInput) (User, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple users.
func (s *UsersService) BatchReplace(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple users.
func (s *UsersService) BatchUpdate(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes user id. Never retried automatically.
func (s *UsersService) Delete(ctx context.Context, id int) (User, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all users listed in ids. Never retried automatically.
func (s *UsersService) BatchDelete(ctx context.Context, ids []int) (BatchResult[User], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// Self returns the currently authenticated user via GET /api/users/self.
// This endpoint is useful for verifying credentials and connectivity.
func (s *UsersService) Self(ctx context.Context) (User, *Response, error) {
	var out User
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "users", "self"},
	}, &out)
	return out, resp, err
}

// ListRoles lists roles available to assign to users via GET /api/users/list/roles.
func (s *UsersService) ListRoles(ctx context.Context) ([]Role, *Response, error) {
	var items ListMap[Role]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "users", "list", "roles"},
	}, &items)
	return []Role(items), resp, err
}

// PermissionCheck evaluates whether user id has the requested permissions.
func (s *UsersService) PermissionCheck(ctx context.Context, id int, in PermissionCheckInput) (PermissionCheckResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return PermissionCheckResponse{}, nil, err
	}
	if len(in.Permissions) == 0 {
		return PermissionCheckResponse{}, nil, errors.New("mautic: permissions list must not be empty")
	}
	var out PermissionCheckResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "users", idStr, "permissioncheck"},
		body:         in,
	}, &out)
	return out, resp, err
}

// File directory constants accepted by [FilesService].
const (
	// FileDirImages targets Mautic's media/images directory.
	FileDirImages = "images"
	// FileDirAssets targets Mautic's assets directory.
	FileDirAssets = "assets"
)

// FileEntry represents metadata returned after uploading a file to Mautic.
type FileEntry struct {
	// Name is the stored filename.
	Name string `json:"name"`
	// Link is the public URL for the uploaded file, when available.
	Link string `json:"link"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (f *FileEntry) UnmarshalJSON(data []byte) error {
	type alias FileEntry
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// FileListResponse holds file names returned by GET /api/files/{dir}.
type FileListResponse struct {
	// Files lists filenames in the requested directory.
	Files []string `json:"files"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *FileListResponse) UnmarshalJSON(data []byte) error {
	type alias FileListResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// FileUploadResponse holds the response from POST /api/files/{dir}/new.
type FileUploadResponse struct {
	// File is the uploaded file metadata.
	File FileEntry `json:"file"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *FileUploadResponse) UnmarshalJSON(data []byte) error {
	type alias FileUploadResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// FilesService provides listing, multipart upload, and deletion for Mautic
// file directories ([FileDirImages] and [FileDirAssets]).
type FilesService struct {
	// client is the owning HTTP client.
	client *Client
}

// validateFileDir checks that dir is either "images" or "assets".
func validateFileDir(dir string) error {
	if dir != FileDirImages && dir != FileDirAssets {
		return fmt.Errorf("mautic: invalid file directory %q (want images or assets)", dir)
	}
	return nil
}

// List lists filenames inside dir ("images" or "assets"), optionally filtered by subDir.
func (s *FilesService) List(ctx context.Context, dir, subDir string) (FileListResponse, *Response, error) {
	if err := validateFileDir(dir); err != nil {
		return FileListResponse{}, nil, err
	}
	q := url.Values{}
	if subDir != "" {
		q.Set("subDir", subDir)
	}
	var out FileListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "files", dir},
		query:        q,
	}, &out)
	return out, resp, err
}

// Upload streams a file into dir ("images" or "assets") via multipart/form-data.
func (s *FilesService) Upload(ctx context.Context, dir string, in UploadInput) (FileUploadResponse, *Response, error) {
	if err := validateFileDir(dir); err != nil {
		return FileUploadResponse{}, nil, err
	}
	var out FileUploadResponse
	resp, err := s.client.doMultipartUpload(ctx, []string{"api", "files", dir, "new"}, in, &out)
	return out, resp, err
}

// Delete permanently deletes file from dir. Never retried automatically.
func (s *FilesService) Delete(ctx context.Context, dir, file string) (SuccessResponse, *Response, error) {
	if err := validateFileDir(dir); err != nil {
		return SuccessResponse{}, nil, err
	}
	if strings.TrimSpace(file) == "" {
		return SuccessResponse{}, nil, errors.New("mautic: filename must not be empty")
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "files", dir, file, "delete"},
	}, &out)
	return out, resp, err
}

// Theme represents an installed Mautic theme entry.
type Theme struct {
	// Name is the theme display name.
	Name string `json:"name"`
	// Author is the theme author name.
	Author string `json:"author"`
	// AuthorURL is the theme author URL.
	AuthorURL string `json:"authorUrl"`
	// Features lists supported Mautic features (e.g. "email", "page", "form").
	Features []string `json:"features"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (t *Theme) UnmarshalJSON(data []byte) error {
	type alias Theme
	return unmarshalWithExtra(data, (*alias)(t), &t.Extra)
}

// ThemeListResponse holds installed themes returned by GET /api/themes.
type ThemeListResponse struct {
	// Themes maps theme directory keys to theme metadata.
	Themes map[string]Theme `json:"themes"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *ThemeListResponse) UnmarshalJSON(data []byte) error {
	type alias ThemeListResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// ThemesService provides listing, ZIP download, ZIP upload, and deletion of Mautic themes.
type ThemesService struct {
	// client is the owning HTTP client.
	client *Client
}

// List lists installed themes via GET /api/themes.
func (s *ThemesService) List(ctx context.Context) (ThemeListResponse, *Response, error) {
	var out ThemeListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "themes"},
	}, &out)
	return out, resp, err
}

// Download streams the ZIP archive for theme into dst using idle timeout and
// per-call size limiting.
func (s *ThemesService) Download(ctx context.Context, theme string, dst io.Writer, opts DownloadOptions) (int64, *Response, error) {
	if strings.TrimSpace(theme) == "" {
		return 0, nil, errors.New("mautic: theme name must not be empty")
	}
	return s.client.doStreamDownload(ctx, []string{"api", "themes", theme}, dst, opts)
}

// Upload installs a theme ZIP archive via POST /api/themes/new.
func (s *ThemesService) Upload(ctx context.Context, in UploadInput) (SuccessResponse, *Response, error) {
	var out SuccessResponse
	resp, err := s.client.doMultipartUpload(ctx, []string{"api", "themes", "new"}, in, &out)
	return out, resp, err
}

// Delete permanently deletes theme via DELETE /api/themes/{theme}/delete.
// Never retried automatically.
func (s *ThemesService) Delete(ctx context.Context, theme string) (SuccessResponse, *Response, error) {
	if strings.TrimSpace(theme) == "" {
		return SuccessResponse{}, nil, errors.New("mautic: theme name must not be empty")
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "themes", theme, "delete"},
	}, &out)
	return out, resp, err
}

// DashboardWidgetTypesResponse holds available dashboard widget types from GET /api/data.
type DashboardWidgetTypesResponse struct {
	// Types maps widget groups to widget type keys and labels.
	Types json.RawMessage `json:"types"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *DashboardWidgetTypesResponse) UnmarshalJSON(data []byte) error {
	type alias DashboardWidgetTypesResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// DashboardWidgetOptions configures queries to GET /api/data/{type}.
type DashboardWidgetOptions struct {
	// Timezone is the IANA timezone (e.g. "America/Sao_Paulo").
	Timezone string
	// DateFrom is the start date (YYYY-MM-DD).
	DateFrom string
	// DateTo is the end date (YYYY-MM-DD).
	DateTo string
	// TimeUnit is the aggregation unit ("Y", "m", "W", "d", "H").
	TimeUnit string
}

// toQuery encodes o into URL query parameters.
func (o DashboardWidgetOptions) toQuery() url.Values {
	q := url.Values{}
	if o.Timezone != "" {
		q.Set("timezone", o.Timezone)
	}
	if o.DateFrom != "" {
		q.Set("dateFrom", o.DateFrom)
	}
	if o.DateTo != "" {
		q.Set("dateTo", o.DateTo)
	}
	if o.TimeUnit != "" {
		q.Set("timeUnit", o.TimeUnit)
	}
	return q
}

// DashboardWidgetDataResponse holds widget chart/table data from GET /api/data/{type}.
type DashboardWidgetDataResponse struct {
	// Cached reports whether the response came from Mautic's widget cache.
	Cached bool `json:"cached"`
	// ExecutionTime is the query execution time in seconds.
	ExecutionTime float64 `json:"execution_time"`
	// Success reports whether the widget query succeeded.
	Success bool `json:"success"`
	// Data holds the raw JSON widget payload.
	Data json.RawMessage `json:"data"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *DashboardWidgetDataResponse) UnmarshalJSON(data []byte) error {
	type alias DashboardWidgetDataResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// DashboardService provides read-only access to Mautic dashboard widget endpoints.
type DashboardService struct {
	// client is the owning HTTP client.
	client *Client
}

// ListWidgets lists available dashboard widget types via GET /api/data.
func (s *DashboardService) ListWidgets(ctx context.Context) (DashboardWidgetTypesResponse, *Response, error) {
	var out DashboardWidgetTypesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "data"},
	}, &out)
	return out, resp, err
}

// GetWidgetData retrieves widget data for widgetType via GET /api/data/{type}.
func (s *DashboardService) GetWidgetData(ctx context.Context, widgetType string, opts DashboardWidgetOptions) (DashboardWidgetDataResponse, *Response, error) {
	if strings.TrimSpace(widgetType) == "" {
		return DashboardWidgetDataResponse{}, nil, errors.New("mautic: widget type must not be empty")
	}
	var out DashboardWidgetDataResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "data", widgetType},
		query:        opts.toQuery(),
	}, &out)
	return out, resp, err
}
