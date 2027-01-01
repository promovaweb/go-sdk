package todoist

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// FoldersService provides access to all 5 Todoist API v1 workspace folder
// endpoints.
type FoldersService struct {
	// client is the parent Todoist API client.
	client *Client
}

// Folder represents a workspace project folder (FolderOrderKeyRestView /
// FolderSyncView).
type Folder struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the folder identifier.
	ID string `json:"id"`
	// Name is the folder name.
	Name string `json:"name"`
	// WorkspaceID is the parent workspace ID.
	WorkspaceID string `json:"workspace_id"`
	// ChildOrder is the sibling order returned by Sync and join views.
	ChildOrder int `json:"child_order,omitempty"`
	// DefaultOrder is the default order returned by Sync and join views.
	DefaultOrder int `json:"default_order,omitempty"`
	// DefaultOrderKey is the fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
	// IsDeleted reports whether the folder is deleted.
	IsDeleted bool `json:"is_deleted"`
}

// UnmarshalJSON decodes a [Folder] while preserving unknown JSON fields.
func (f *Folder) UnmarshalJSON(data []byte) error {
	type alias Folder
	return unmarshalWithUnknown(data, (*alias)(f), &f.ExtraFields)
}

// MarshalJSON encodes f while preserving any unknown JSON fields.
func (f Folder) MarshalJSON() ([]byte, error) {
	type alias Folder
	return marshalWithUnknown(alias(f), f.ExtraFields)
}

// FolderListOptions configures [FoldersService.List] and [FoldersService.All].
type FolderListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// WorkspaceID is the workspace ID whose folders are listed (required).
	WorkspaceID int64
}

// FolderCreate is the request body for [FoldersService.Create].
type FolderCreate struct {
	// Name is the folder name (required).
	Name string `json:"name"`
	// WorkspaceID is the target workspace ID (required).
	WorkspaceID int64 `json:"workspace_id"`
	// DefaultOrderKey is an optional fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
}

// FolderUpdate is the request body for [FoldersService.Update].
type FolderUpdate struct {
	// Name updates the folder name.
	Name Optional[string] `json:"name,omitzero"`
	// DefaultOrderKey updates the fractional indexing sort key.
	DefaultOrderKey Optional[string] `json:"default_order_key,omitzero"`
}

// List returns a single page of folders in a workspace (GET /api/v1/folders).
func (s *FoldersService) List(ctx context.Context, opts FolderListOptions) (Page[Folder], *Response, error) {
	if opts.WorkspaceID <= 0 {
		return Page[Folder]{}, nil, errors.New("todoist: workspace_id must be positive")
	}
	q := url.Values{"workspace_id": []string{strconv.FormatInt(opts.WorkspaceID, 10)}}
	opts.applyQuery(q)
	var page Page[Folder]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "folders"},
		query:        q,
	}, &page)
	return page, resp, err
}

// All iterates over every folder in a workspace across all pages.
func (s *FoldersService) All(ctx context.Context, opts FolderListOptions) iter.Seq2[Folder, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Folder], error) {
		cur := opts
		cur.ListOptions = lo
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new workspace folder (POST /api/v1/folders). Never retries
// automatically.
func (s *FoldersService) Create(ctx context.Context, params FolderCreate) (Folder, *Response, error) {
	if strings.TrimSpace(params.Name) == "" {
		return Folder{}, nil, errors.New("todoist: folder name is required")
	}
	if params.WorkspaceID <= 0 {
		return Folder{}, nil, errors.New("todoist: workspace_id must be positive")
	}
	var out Folder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "folders"},
		body:         params,
	}, &out)
	return out, resp, err
}

// Get retrieves a workspace folder by ID (GET /api/v1/folders/{folder_id}).
func (s *FoldersService) Get(ctx context.Context, folderID string) (Folder, *Response, error) {
	if err := validatePathSegment(folderID); err != nil {
		return Folder{}, nil, err
	}
	var out Folder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "folders", folderID},
	}, &out)
	return out, resp, err
}

// Update modifies a workspace folder (POST /api/v1/folders/{folder_id}). Never
// retries automatically.
func (s *FoldersService) Update(ctx context.Context, folderID string, params FolderUpdate) (Folder, *Response, error) {
	if err := validatePathSegment(folderID); err != nil {
		return Folder{}, nil, err
	}
	var out Folder
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "folders", folderID},
		body:         params,
	}, &out)
	return out, resp, err
}

// Delete permanently deletes a workspace folder
// (DELETE /api/v1/folders/{folder_id}).
//
// Destructive operation: permanently deletes data and never retries
// automatically after failure.
func (s *FoldersService) Delete(ctx context.Context, folderID string) (*Response, error) {
	if err := validatePathSegment(folderID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "folders", folderID},
	}, nil)
}
