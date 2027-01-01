package clickup

import (
	"context"
	"net/http"
	"net/url"
)

// TagsService provides operations for ClickUp Tags endpoints.
type TagsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// TagsCreateSpaceTagRequestTag represents a ClickUp API Tags object.
type TagsCreateSpaceTagRequestTag struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// TagFg is the tag_fg field.
	TagFg string `json:"tag_fg,omitempty"`
	// TagBg is the tag_bg field.
	TagBg string `json:"tag_bg,omitempty"`
}

// TagsCreateSpaceTagRequest represents a ClickUp API Tags object.
type TagsCreateSpaceTagRequest struct {
	// Tag is the tag field.
	Tag TagsCreateSpaceTagRequestTag `json:"tag,omitzero"`
}

// TagsUpdateSpaceTagRequestTag represents a ClickUp API Tags object.
type TagsUpdateSpaceTagRequestTag struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// FgColor is the fg_color field.
	FgColor string `json:"fg_color,omitempty"`
	// BgColor is the bg_color field.
	BgColor string `json:"bg_color,omitempty"`
}

// TagsUpdateSpaceTagRequest represents a ClickUp API Tags object.
type TagsUpdateSpaceTagRequest struct {
	// Tag is the tag field.
	Tag TagsUpdateSpaceTagRequestTag `json:"tag,omitzero"`
}

// TagsDeleteSpaceTagRequest represents a ClickUp API Tags object.
type TagsDeleteSpaceTagRequest struct {
	// Tag is the tag definition to delete.
	Tag Tag `json:"tag,omitzero"`
}

// ListSpaceTags calls GET /v2/space/{space_id}/tag (Get Space Tags).
func (s *TagsService) ListSpaceTags(ctx context.Context, spaceID string) (TagsListResponse, *Response, error) {
	var out TagsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("space", spaceID, "tag"),
	}, &out)
	return out, resp, err
}

// CreateSpaceTag calls POST /v2/space/{space_id}/tag (Create Space Tag).
func (s *TagsService) CreateSpaceTag(ctx context.Context, spaceID string, req TagsCreateSpaceTagRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("space", spaceID, "tag"),
		body:         req,
	}, nil)
}

// UpdateSpaceTag calls PUT /v2/space/{space_id}/tag/{tag_name} (Edit Space Tag).
func (s *TagsService) UpdateSpaceTag(ctx context.Context, spaceID string, tagName string, req TagsUpdateSpaceTagRequest) (TagResponse, *Response, error) {
	var out TagResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("space", spaceID, "tag", tagName),
		body:         req,
	}, &out)
	return out, resp, err
}

// DeleteSpaceTag calls DELETE /v2/space/{space_id}/tag/{tag_name} (Delete Space Tag).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TagsService) DeleteSpaceTag(ctx context.Context, spaceID string, tagName string, req TagsDeleteSpaceTagRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("space", spaceID, "tag", tagName),
		body:         req,
	}, nil)
}

// TagsAddToTaskOptions holds optional query parameters for [TagsService.AddToTask].
type TagsAddToTaskOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TagsAddToTaskOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// AddToTask calls POST /v2/task/{task_id}/tag/{tag_name} (Add Tag To Task).
func (s *TagsService) AddToTask(ctx context.Context, taskID string, tagName string, opts *TagsAddToTaskOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "tag", tagName),
		query:        q,
	}, nil)
}

// TagsRemoveFromTaskOptions holds optional query parameters for [TagsService.RemoveFromTask].
type TagsRemoveFromTaskOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *TagsRemoveFromTaskOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// RemoveFromTask calls DELETE /v2/task/{task_id}/tag/{tag_name} (Remove Tag From Task).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *TagsService) RemoveFromTask(ctx context.Context, taskID string, tagName string, opts *TagsRemoveFromTaskOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("task", taskID, "tag", tagName),
		query:        q,
	}, nil)
}
