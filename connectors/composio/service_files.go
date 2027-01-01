package composio

import (
	"context"
	"io"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// FilesService exposes Composio Platform API v3.1 endpoints for Files.
type FilesService struct {
	// client is the parent HTTP client.
	client *Client
}

// FileListOptions holds URL query filters for [FilesService.List].
type FileListOptions struct {
	// ToolkitSlug sets the "toolkit_slug" query parameter.
	ToolkitSlug string
	// ToolSlug sets the "tool_slug" query parameter.
	ToolSlug string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}

// toQuery encodes o into URL query values.
func (o *FileListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.ToolkitSlug != "" {
		q.Set("toolkit_slug", o.ToolkitSlug)
	}
	if o.ToolSlug != "" {
		q.Set("tool_slug", o.ToolSlug)
	}
	if o.Limit != 0 {
		q.Set("limit", strconv.FormatFloat(o.Limit, 'f', -1, 64))
	}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	return q
}

// List calls GET /api/v3.1/files/list.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *FilesService) List(ctx context.Context, opts *FileListOptions) (Page[FileEntry], *Response, error) {
	var out Page[FileEntry]
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v3.1", "files", "list"},
		auth:         authAPIKey,
		query:        opts.toQuery(),
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// All iterates over all items from [FilesService.List] across cursor pages.
//
// Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.
func (s *FilesService) All(ctx context.Context, opts *FileListOptions) iter.Seq2[FileEntry, error] {
	var base FileListOptions
	if opts != nil {
		base = *opts
	}
	lo := ListOptions{Cursor: base.Cursor, Limit: int(base.Limit)}
	return paginate(ctx, lo, func(ctx context.Context, cur ListOptions) (Page[FileEntry], error) {
		pageOpts := base
		pageOpts.Cursor = cur.Cursor
		pageOpts.Limit = float64(cur.Limit)
		page, _, err := s.List(ctx, &pageOpts)
		return page, err
	})
}

// RequestUpload calls POST /api/v3.1/files/upload/request.
//
// This operation mutates server state or executes external actions and is
// never retried automatically. If it returns [ErrWriteResponseUnreadable],
// verify the resulting state before retrying.
func (s *FilesService) RequestUpload(ctx context.Context, in FileUploadRequest) (FileUploadResponse, *Response, error) {
	var out FileUploadResponse
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v3.1", "files", "upload", "request"},
		auth:         authAPIKey,
		body:         in,
	}
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return out, resp, err
	}
	return out, resp, nil
}

// PutPresigned streams body via HTTP PUT to a presigned upload URL without
// sending any Composio API key or exposing the presigned URL in errors or logs.
func (s *FilesService) PutPresigned(ctx context.Context, presignedURL string, body io.Reader, opts *PutPresignedOptions) (*Response, error) {
	return s.client.PutPresigned(ctx, presignedURL, body, opts)
}
