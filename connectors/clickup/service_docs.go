package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// DocsService provides operations for ClickUp Docs endpoints.
type DocsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// DocsCreateRequestParent represents a ClickUp API Docs object.
type DocsCreateRequestParent struct {
	// ID: The ID of the parent object. Its format follows the parent `type`.
	ID StringID `json:"id,omitempty"`
	// Type: The type of the parent object the `id` refers to: `TASK`, `SPACE`, `FOLDER`, `LIST`, `EVERYTHING` for the Workspace E...
	Type string `json:"type,omitempty"`
}

// DocsCreateRequest represents a ClickUp API Docs object.
type DocsCreateRequest struct {
	// Name: The name of the new Doc.
	Name *string `json:"name,omitempty"`
	// Parent: The parent of the new Doc in the hierarchy. Defaults to the Workspace Everything view.
	Parent DocsCreateRequestParent `json:"parent,omitzero"`
	// CreatePage: Whether to create an empty first page along with the Doc. When false the Doc starts with no pages.
	CreatePage *bool `json:"create_page,omitempty"`
	// ShareWithTeam: Whether to grant every member of the Workspace access to the new Doc.
	ShareWithTeam *bool `json:"share_with_team,omitempty"`
	// Type: The kind of Doc to create: `STANDARD`, `WIKI` or `MEETING_NOTES`. The numeric code is also accepted.
	Type *string `json:"type,omitempty"`
	// SidebarView: Whether the Doc is pinned into the sidebar under its parent. Only valid for parents that render a sidebar entry.
	SidebarView *bool `json:"sidebar_view,omitempty"`
	// Visibility: The visibility of the new Doc: `PUBLIC`, `PRIVATE`, `PERSONAL` or `HIDDEN`. Defaults to `PUBLIC`.
	Visibility *string `json:"visibility,omitempty"`
}

// DocsCreatePageRequest represents a ClickUp API Docs object.
type DocsCreatePageRequest struct {
	// ParentPageID: The ID of the parent page (none if this will be a root page in the Doc).
	ParentPageID *StringID `json:"parent_page_id,omitempty"`
	// Name: The name of the new page.
	Name *string `json:"name,omitempty"`
	// SubTitle: The subtitle shown under the new page name.
	SubTitle *string `json:"sub_title,omitempty"`
	// Content: The content of the new page.
	Content *string `json:"content,omitempty"`
	// ContentFormat: The format the page content is in: `text/md` for Markdown or `text/plain` for plain text.
	ContentFormat *string `json:"content_format,omitempty"`
}

// DocsUpdatePageRequest represents a ClickUp API Docs object.
type DocsUpdatePageRequest struct {
	// Name: The updated name of the page. A new name longer than 1024 characters is rejected; resending the current name is alway...
	Name *string `json:"name,omitempty"`
	// SubTitle: The updated subtitle shown under the page name. A new subtitle longer than 1024 characters is rejected; resending the...
	SubTitle *string `json:"sub_title,omitempty"`
	// Content: The updated content of the page.
	Content *string `json:"content,omitempty"`
	// Archived: Whether the Page is archived. Sending false un-archives it.
	Archived *bool `json:"archived,omitempty"`
	// ParentPageID: Move the page under this parent page within the same doc. Use null to move to the doc root.
	ParentPageID *StringID `json:"parent_page_id,omitempty"`
	// Position: Move the Page to this position among its siblings (0-based index).
	Position *float64 `json:"position,omitempty"`
	// ContentEditMode: The strategy for updating content on the page: `replace` overwrites it, `append` adds to the end and `prepend` adds t...
	ContentEditMode *string `json:"content_edit_mode,omitempty"`
	// ContentFormat: The format the page content is in: `text/md` for Markdown or `text/plain` for plain text.
	ContentFormat *string `json:"content_format,omitempty"`
}

// DocsSearchOptions holds optional query parameters for [DocsService.Search].
type DocsSearchOptions struct {
	// ID sets the id query parameter.
	ID string
	// Creator sets the creator query parameter.
	Creator *float64
	// Deleted sets the deleted query parameter.
	Deleted *bool
	// Archived sets the archived query parameter.
	Archived *bool
	// ParentID sets the parent_id query parameter.
	ParentID string
	// ParentType sets the parent_type query parameter.
	ParentType string
	// PageID sets the page_id query parameter.
	PageID string
	// Limit sets the limit query parameter.
	Limit *float64
	// Cursor sets the cursor query parameter.
	Cursor string
	// NextCursor sets the next_cursor query parameter.
	NextCursor string
	// CreatedBefore sets the created_before query parameter.
	CreatedBefore *float64
	// CreatedAfter sets the created_after query parameter.
	CreatedAfter *float64
}

// toQuery encodes o into URL query values.
func (o *DocsSearchOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ID != "" {
		q.Set("id", o.ID)
	}
	if o.Creator != nil {
		q.Set("creator", strconv.FormatFloat(*o.Creator, 'f', -1, 64))
	}
	if o.Deleted != nil {
		q.Set("deleted", strconv.FormatBool(*o.Deleted))
	}
	if o.Archived != nil {
		q.Set("archived", strconv.FormatBool(*o.Archived))
	}
	if o.ParentID != "" {
		q.Set("parent_id", o.ParentID)
	}
	if o.ParentType != "" {
		q.Set("parent_type", o.ParentType)
	}
	if o.PageID != "" {
		q.Set("page_id", o.PageID)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatFloat(*o.Limit, 'f', -1, 64))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.NextCursor != "" {
		q.Set("next_cursor", o.NextCursor)
	}
	if o.CreatedBefore != nil {
		q.Set("created_before", strconv.FormatFloat(*o.CreatedBefore, 'f', -1, 64))
	}
	if o.CreatedAfter != nil {
		q.Set("created_after", strconv.FormatFloat(*o.CreatedAfter, 'f', -1, 64))
	}
	return q
}

// Search calls GET /api/v3/workspaces/{workspace_id}/docs (Retrieve Docs).
func (s *DocsService) Search(ctx context.Context, workspaceID string, opts *DocsSearchOptions) (DocsSearchResponse, *Response, error) {
	q := opts.toQuery()
	var out DocsSearchResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "docs"),
		query:        q,
	}, &out)
	return out, resp, err
}

// Create calls POST /api/v3/workspaces/{workspace_id}/docs (Create a Doc).
func (s *DocsService) Create(ctx context.Context, workspaceID string, req DocsCreateRequest) (Doc, *Response, error) {
	var out Doc
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "docs"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Get calls GET /api/v3/workspaces/{workspace_id}/docs/{doc_id} (Retrieve a Doc).
func (s *DocsService) Get(ctx context.Context, workspaceID string, docID string) (Doc, *Response, error) {
	var out Doc
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "docs", docID),
	}, &out)
	return out, resp, err
}

// DocsPageListingOptions holds optional query parameters for [DocsService.PageListing].
type DocsPageListingOptions struct {
	// MaxPageDepth sets the max_page_depth query parameter.
	MaxPageDepth *int64
	// TargetPageID sets the target_page_id query parameter.
	TargetPageID string
}

// toQuery encodes o into URL query values.
func (o *DocsPageListingOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.MaxPageDepth != nil {
		q.Set("max_page_depth", strconv.FormatInt(*o.MaxPageDepth, 10))
	}
	if o.TargetPageID != "" {
		q.Set("target_page_id", o.TargetPageID)
	}
	return q
}

// PageListing calls GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/page_listing (Retrieve the page listing of a Doc).
func (s *DocsService) PageListing(ctx context.Context, workspaceID string, docID string, opts *DocsPageListingOptions) ([]PageListingItem, *Response, error) {
	q := opts.toQuery()
	var out []PageListingItem
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "docs", docID, "page_listing"),
		query:        q,
	}, &out)
	return out, resp, err
}

// DocsListPagesOptions holds optional query parameters for [DocsService.ListPages].
type DocsListPagesOptions struct {
	// MaxPageDepth sets the max_page_depth query parameter.
	MaxPageDepth *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}

// toQuery encodes o into URL query values.
func (o *DocsListPagesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.MaxPageDepth != nil {
		q.Set("max_page_depth", strconv.FormatInt(*o.MaxPageDepth, 10))
	}
	if o.ContentFormat != "" {
		q.Set("content_format", o.ContentFormat)
	}
	return q
}

// ListPages calls GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages (Retrieve the pages of a Doc).
func (s *DocsService) ListPages(ctx context.Context, workspaceID string, docID string, opts *DocsListPagesOptions) ([]Page, *Response, error) {
	q := opts.toQuery()
	var out []Page
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "docs", docID, "pages"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CreatePage calls POST /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages (Create a page).
func (s *DocsService) CreatePage(ctx context.Context, workspaceID string, docID string, req DocsCreatePageRequest) (Page, *Response, error) {
	var out Page
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "docs", docID, "pages"),
		body:         req,
	}, &out)
	return out, resp, err
}

// DocsGetPageOptions holds optional query parameters for [DocsService.GetPage].
type DocsGetPageOptions struct {
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}

// toQuery encodes o into URL query values.
func (o *DocsGetPageOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ContentFormat != "" {
		q.Set("content_format", o.ContentFormat)
	}
	return q
}

// GetPage calls GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id} (Retrieve a page).
func (s *DocsService) GetPage(ctx context.Context, workspaceID string, docID string, pageID string, opts *DocsGetPageOptions) (Page, *Response, error) {
	q := opts.toQuery()
	var out Page
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "docs", docID, "pages", pageID),
		query:        q,
	}, &out)
	return out, resp, err
}

// UpdatePage calls PUT /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id} (Edit a page).
func (s *DocsService) UpdatePage(ctx context.Context, workspaceID string, docID string, pageID string, req DocsUpdatePageRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v3Path("workspaces", workspaceID, "docs", docID, "pages", pageID),
		body:         req,
	}, nil)
}

// DeletePage calls DELETE /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id} (Delete a Page).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *DocsService) DeletePage(ctx context.Context, workspaceID string, docID string, pageID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "docs", docID, "pages", pageID),
	}, nil)
}
