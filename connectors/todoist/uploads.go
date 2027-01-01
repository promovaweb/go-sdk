package todoist

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// UploadsService provides access to Todoist API v1 file upload endpoints
// (POST /api/v1/uploads and DELETE /api/v1/uploads).
type UploadsService struct {
	// client is the parent Todoist API client.
	client *Client
}

// UploadParams configures a multipart file upload via [UploadsService.Upload].
type UploadParams struct {
	// File is the file stream and metadata to upload (required).
	File FileUpload
	// FileName overrides the optional multipart file_name form field.
	FileName string
	// ProjectID optionally scopes the upload to a project.
	ProjectID string
}

// UploadResult is the metadata returned by [UploadsService.Upload] and
// [UploadsService.UploadRaw].
type UploadResult struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// FileName is the stored file name.
	FileName string `json:"file_name"`
	// FileSize is the file size in bytes.
	FileSize int64 `json:"file_size"`
	// FileType is the MIME type of the uploaded file.
	FileType string `json:"file_type"`
	// FileURL is the URL of the uploaded file.
	FileURL string `json:"file_url"`
	// ResourceType is the Todoist attachment resource type (for example, "file"
	// or "image").
	ResourceType string `json:"resource_type"`
	// UploadState is "pending" or "completed".
	UploadState string `json:"upload_state,omitempty"`
	// Image is the preview image URL for image uploads, if available.
	Image string `json:"image,omitempty"`
	// ImageWidth is the image width in pixels, if applicable.
	ImageWidth *int `json:"image_width,omitempty"`
	// ImageHeight is the image height in pixels, if applicable.
	ImageHeight *int `json:"image_height,omitempty"`
}

// UnmarshalJSON decodes an [UploadResult] while preserving unknown JSON fields.
func (u *UploadResult) UnmarshalJSON(data []byte) error {
	type alias UploadResult
	return unmarshalWithUnknown(data, (*alias)(u), &u.ExtraFields)
}

// MarshalJSON encodes u while preserving any unknown JSON fields.
func (u UploadResult) MarshalJSON() ([]byte, error) {
	type alias UploadResult
	return marshalWithUnknown(alias(u), u.ExtraFields)
}

// Upload streams a file to Todoist using multipart/form-data
// (POST /api/v1/uploads). Transfers are bounded by [WithIdleTimeout] rather
// than a fixed total timeout. Never retries automatically.
func (s *UploadsService) Upload(ctx context.Context, params UploadParams) (UploadResult, *Response, error) {
	fields := make(map[string]string)
	var order []string
	if params.FileName != "" {
		fields["file_name"] = params.FileName
		order = append(order, "file_name")
	}
	if params.ProjectID != "" {
		fields["project_id"] = params.ProjectID
		order = append(order, "project_id")
	}
	var out UploadResult
	resp, err := s.client.doMultipartUpload(ctx, multipartUploadOptions{
		pathSegments: []string{"api", "v1", "uploads"},
		fileField:    "file",
		file:         params.File,
		fields:       fields,
		fieldOrder:   order,
	}, &out)
	return out, resp, err
}

// UploadRaw streams a file directly as the raw HTTP POST body with
// Content-Type and X-File-Name headers (POST /api/v1/uploads). Transfers are
// bounded by [WithIdleTimeout]. Never retries automatically.
func (s *UploadsService) UploadRaw(ctx context.Context, file FileUpload) (UploadResult, *Response, error) {
	var out UploadResult
	resp, err := s.client.doRawUpload(ctx, []string{"api", "v1", "uploads"}, file, &out)
	return out, resp, err
}

// Delete permanently deletes a previously uploaded file by its file_url
// (DELETE /api/v1/uploads).
//
// Destructive operation: permanently deletes the uploaded file and never
// retries automatically after failure.
func (s *UploadsService) Delete(ctx context.Context, fileURL string) (string, *Response, error) {
	if strings.TrimSpace(fileURL) == "" {
		return "", nil, errors.New("todoist: file_url is required")
	}
	var status string
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "uploads"},
		query:        url.Values{"file_url": []string{fileURL}},
	}, &status)
	return status, resp, err
}
