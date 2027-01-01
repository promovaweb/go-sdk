package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// FilesService provides operations for Brevo CRM files.
type FilesService struct {
	// client is the parent Brevo API client.
	client *Client
}

// FilesListOptions holds optional query parameters for [FilesService.List].
type FilesListOptions struct {
	// Entity sets the "entity" query parameter.
	Entity string
	// EntityIDs sets the "entityIds" query parameter.
	EntityIDs string
	// DateFrom sets the "dateFrom" query parameter.
	DateFrom *int64
	// DateTo sets the "dateTo" query parameter.
	DateTo *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *FilesListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Entity) != "" {
		q.Set("entity", o.Entity)
	}
	if strings.TrimSpace(o.EntityIDs) != "" {
		q.Set("entityIds", o.EntityIDs)
	}
	if o.DateFrom != nil {
		q.Set("dateFrom", strconv.FormatInt(*o.DateFrom, 10))
	}
	if o.DateTo != nil {
		q.Set("dateTo", strconv.FormatInt(*o.DateTo, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// List executes GET /crm/files: Get all files.
func (s *FilesService) List(ctx context.Context, opts *FilesListOptions) ([]FileData, *Response, error) {
	var zero []FileData
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "files"},
		query:        q,
	}
	var out []FileData
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Upload executes POST /crm/files: Upload a file.
func (s *FilesService) Upload(ctx context.Context, file UploadFile, companyID string, contactID int64, dealID string) (FileData, *Response, error) {
	var zero FileData
	fields := make(map[string]string)
	if companyID != "" {
		fields["companyId"] = companyID
	}
	if contactID > 0 {
		fields["contactId"] = strconv.FormatInt(contactID, 10)
	}
	if dealID != "" {
		fields["dealId"] = dealID
	}
	var out FileData
	resp, err := s.client.doMultipart(ctx, []string{"crm", "files"}, fields, file, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DownloadLink executes GET /crm/files/{id}: Download a file.
func (s *FilesService) DownloadLink(ctx context.Context, id string) (FilesDownloadLinkResult, *Response, error) {
	var zero FilesDownloadLinkResult
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "files", id},
	}
	var out FilesDownloadLinkResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Delete executes DELETE /crm/files/{id}: Delete a file.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *FilesService) Delete(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"crm", "files", id},
	}
	return s.client.do(ctx, ro, nil)
}

// Get executes GET /crm/files/{id}/data: Get file details.
func (s *FilesService) Get(ctx context.Context, id string) (FileData, *Response, error) {
	var zero FileData
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "files", id, "data"},
	}
	var out FileData
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
