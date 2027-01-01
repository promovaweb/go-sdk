package clickup

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// AttachmentsService provides operations for ClickUp Attachments endpoints.
type AttachmentsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// AttachmentsCreateTaskAttachmentOptions holds optional query parameters for [AttachmentsService.CreateTaskAttachment].
type AttachmentsCreateTaskAttachmentOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *AttachmentsCreateTaskAttachmentOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// AttachmentsCreateTaskAttachmentInput holds the streamed file and metadata for [AttachmentsService.CreateTaskAttachment].
// Files up to 1 GiB are streamed with an inactivity timeout; if Reader
// implements io.Closer, the caller owns closing it and must not reuse it
// after canceling ctx.
type AttachmentsCreateTaskAttachmentInput struct {
	// Filename is the attachment file name (must not contain control characters).
	Filename string
	// ContentType is the optional MIME media type (validated via mime.ParseMediaType).
	ContentType string
	// Reader streams the attachment content (up to 1 GiB).
	Reader io.Reader
}

// CreateTaskAttachment calls POST /v2/task/{task_id}/attachment (Create Task Attachment).
func (s *AttachmentsService) CreateTaskAttachment(ctx context.Context, taskID string, in AttachmentsCreateTaskAttachmentInput, opts *AttachmentsCreateTaskAttachmentOptions) (Attachment, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero Attachment
		return zero, nil, err
	}
	files := []multipartFilePart{{
		fieldName:   "attachment",
		filename:    in.Filename,
		contentType: in.ContentType,
		reader:      in.Reader,
	}}
	var out Attachment
	resp, err := s.client.doMultipart(ctx, multipartOptions{
		pathSegments: v2Path("task", taskID, "attachment"),
		query:        q,
		files:        files,
	}, &out)
	return out, resp, err
}

// AttachmentsListOptions holds optional query parameters for [AttachmentsService.List].
type AttachmentsListOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *AttachmentsListOptions) toQuery() url.Values {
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

// List calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments (Retrieve the attachments of an entity).
func (s *AttachmentsService) List(ctx context.Context, workspaceID string, entityType string, entityID string, opts *AttachmentsListOptions) (AttachmentsListResponse, *Response, error) {
	q := opts.toQuery()
	var out AttachmentsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, entityType, entityID, "attachments"),
		query:        q,
	}, &out)
	return out, resp, err
}

// AttachmentsCreateInput holds the streamed file and metadata for [AttachmentsService.Create].
// Files up to 1 GiB are streamed with an inactivity timeout; if Reader
// implements io.Closer, the caller owns closing it and must not reuse it
// after canceling ctx.
type AttachmentsCreateInput struct {
	// Filename is the attachment file name (must not contain control characters).
	Filename string
	// ContentType is the optional MIME media type (validated via mime.ParseMediaType).
	ContentType string
	// Reader streams the attachment content (up to 1 GiB).
	Reader io.Reader
	// ThumbnailFilename is the optional thumbnail file name.
	ThumbnailFilename string
	// ThumbnailContentType is the optional thumbnail MIME media type.
	ThumbnailContentType string
	// ThumbnailReader optionally streams a thumbnail image.
	ThumbnailReader io.Reader
	// DisplayFilename optionally overrides the stored filename form field.
	DisplayFilename string
}

// Create calls POST /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments (Create an attachment on an entity).
func (s *AttachmentsService) Create(ctx context.Context, workspaceID string, entityType string, entityID string, in AttachmentsCreateInput) (Attachment, *Response, error) {
	files := []multipartFilePart{{
		fieldName:   "attachment",
		filename:    in.Filename,
		contentType: in.ContentType,
		reader:      in.Reader,
	}}
	if in.ThumbnailReader != nil {
		files = append(files, multipartFilePart{
			fieldName:   "thumbnail",
			filename:    in.ThumbnailFilename,
			contentType: in.ThumbnailContentType,
			reader:      in.ThumbnailReader,
		})
	}
	var fields map[string]string
	if strings.TrimSpace(in.DisplayFilename) != "" {
		fields = map[string]string{"filename": in.DisplayFilename}
	}
	var out Attachment
	resp, err := s.client.doMultipart(ctx, multipartOptions{
		pathSegments: v3Path("workspaces", workspaceID, entityType, entityID, "attachments"),
		fields:       fields,
		files:        files,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /api/v3/workspaces/{workspace_id}/attachments/{attachment_id} (Delete an attachment).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *AttachmentsService) Delete(ctx context.Context, workspaceID string, attachmentID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v3Path("workspaces", workspaceID, "attachments", attachmentID),
	}, nil)
}
