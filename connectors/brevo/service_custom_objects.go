package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// CustomObjectsService provides operations for Brevo custom CRM object records.
type CustomObjectsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// CustomObjectListRecordsOptions holds optional query parameters for [CustomObjectsService.ListRecords].
type CustomObjectListRecordsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// PageNum sets the "page_num" query parameter.
	PageNum *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// Association sets the "association" query parameter.
	Association string
}

// toQuery encodes o into URL query values.
func (o *CustomObjectListRecordsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.PageNum != nil {
		q.Set("page_num", strconv.FormatInt(*o.PageNum, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if strings.TrimSpace(o.Association) != "" {
		q.Set("association", o.Association)
	}
	return q
}

// CustomObjectListAssociatedRecordsOptions holds optional query parameters for [CustomObjectsService.ListAssociatedRecords].
type CustomObjectListAssociatedRecordsOptions struct {
	// ID sets the "id" query parameter.
	ID *int64
	// ExtID sets the "ext_id" query parameter.
	ExtID string
	// Email sets the "email" query parameter.
	Email string
	// SMS sets the "sms" query parameter.
	SMS string
	// IdentifierType sets the "identifier_type" query parameter.
	IdentifierType string
	// Identifier sets the "identifier" query parameter.
	Identifier []string
	// Type sets the "type" query parameter.
	Type []string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
}

// toQuery encodes o into URL query values.
func (o *CustomObjectListAssociatedRecordsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.ID != nil {
		q.Set("id", strconv.FormatInt(*o.ID, 10))
	}
	if strings.TrimSpace(o.ExtID) != "" {
		q.Set("ext_id", o.ExtID)
	}
	if strings.TrimSpace(o.Email) != "" {
		q.Set("email", o.Email)
	}
	if strings.TrimSpace(o.SMS) != "" {
		q.Set("sms", o.SMS)
	}
	if strings.TrimSpace(o.IdentifierType) != "" {
		q.Set("identifier_type", o.IdentifierType)
	}
	for _, v := range o.Identifier {
		q.Add("identifier", v)
	}
	for _, v := range o.Type {
		q.Add("type", v)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	return q
}

// UpsertBatch executes POST /objects/{object_type}/batch/upsert: Create/Update object records in bulk.
func (s *CustomObjectsService) UpsertBatch(ctx context.Context, objectType string, req CustomObjectUpsertBatchParams) (CustomObjectUpsertBatchResult, *Response, error) {
	var zero CustomObjectUpsertBatchResult
	if objectType == "" {
		return zero, nil, errors.New("brevo: object_type must not be empty")
	}
	if len(req.Records) == 0 {
		return zero, nil, errors.New("brevo: batch records must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"objects", objectType, "batch", "upsert"},
		body:         req,
	}
	var out CustomObjectUpsertBatchResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListRecords executes GET /objects/{object_type}/records: Get the list of object records and total records count for an object.
func (s *CustomObjectsService) ListRecords(ctx context.Context, objectType string, opts *CustomObjectListRecordsOptions) (CustomObjectListRecordsResult, *Response, error) {
	var zero CustomObjectListRecordsResult
	if objectType == "" {
		return zero, nil, errors.New("brevo: object_type must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"objects", objectType, "records"},
		query:        q,
	}
	var out CustomObjectListRecordsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteBatch executes POST /objects/{object_type}/batch/delete: Delete multiple object records (up to 1000) asynchronously.
func (s *CustomObjectsService) DeleteBatch(ctx context.Context, objectType string, req CustomObjectDeleteBatchParams) (CustomObjectUpsertBatchResult, *Response, error) {
	var zero CustomObjectUpsertBatchResult
	if objectType == "" {
		return zero, nil, errors.New("brevo: object_type must not be empty")
	}
	if req.Identifiers == nil || (len(req.Identifiers.IDs) == 0 && len(req.Identifiers.ExtIDs) == 0) {
		return zero, nil, errors.New("brevo: batch delete identifiers must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"objects", objectType, "batch", "delete"},
		body:         req,
	}
	var out CustomObjectUpsertBatchResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListAssociatedRecords executes GET /objects/{object_type}/associated-records: Get the records associated with an object record.
func (s *CustomObjectsService) ListAssociatedRecords(ctx context.Context, objectType string, opts *CustomObjectListAssociatedRecordsOptions) (CustomObjectListAssociatedRecordsResult, *Response, error) {
	var zero CustomObjectListAssociatedRecordsResult
	if objectType == "" {
		return zero, nil, errors.New("brevo: object_type must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"objects", objectType, "associated-records"},
		query:        q,
	}
	var out CustomObjectListAssociatedRecordsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
