package brevo

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// CompaniesService provides operations for Brevo CRM companies and company attributes.
type CompaniesService struct {
	// client is the parent Brevo API client.
	client *Client
}

// CompaniesListOptions holds optional query parameters for [CompaniesService.List].
type CompaniesListOptions struct {
	// FiltersAttributesName sets the "filters[attributes.name]" query parameter.
	FiltersAttributesName string
	// LinkedContactsIDs sets the "linkedContactsIds" query parameter.
	LinkedContactsIDs *int64
	// LinkedDealsIDs sets the "linkedDealsIds" query parameter.
	LinkedDealsIDs string
	// ModifiedSince sets the "modifiedSince" query parameter.
	ModifiedSince string
	// CreatedSince sets the "createdSince" query parameter.
	CreatedSince string
	// Page sets the "page" query parameter.
	Page *int64
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// SortBy sets the "sortBy" query parameter.
	SortBy string
}

// toQuery encodes o into URL query values.
func (o *CompaniesListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.FiltersAttributesName) != "" {
		q.Set("filters[attributes.name]", o.FiltersAttributesName)
	}
	if o.LinkedContactsIDs != nil {
		q.Set("linkedContactsIds", strconv.FormatInt(*o.LinkedContactsIDs, 10))
	}
	if strings.TrimSpace(o.LinkedDealsIDs) != "" {
		q.Set("linkedDealsIds", o.LinkedDealsIDs)
	}
	if strings.TrimSpace(o.ModifiedSince) != "" {
		q.Set("modifiedSince", o.ModifiedSince)
	}
	if strings.TrimSpace(o.CreatedSince) != "" {
		q.Set("createdSince", o.CreatedSince)
	}
	if o.Page != nil {
		q.Set("page", strconv.FormatInt(*o.Page, 10))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if strings.TrimSpace(o.SortBy) != "" {
		q.Set("sortBy", o.SortBy)
	}
	return q
}

// List executes GET /companies: Get all Companies.
func (s *CompaniesService) List(ctx context.Context, opts *CompaniesListOptions) (CompaniesListResult, *Response, error) {
	var zero CompaniesListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"companies"},
		query:        q,
	}
	var out CompaniesListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /companies: Create a company.
func (s *CompaniesService) Create(ctx context.Context, req CreateCompanyParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"companies"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Import executes POST /companies/import: Import companies(creation and updation)
func (s *CompaniesService) Import(ctx context.Context, file UploadFile, mapping map[string]any) (ProcessIDResult, *Response, error) {
	var zero ProcessIDResult
	fields := make(map[string]string)
	if len(mapping) > 0 {
		b, err := json.Marshal(mapping)
		if err != nil {
			return zero, nil, err
		}
		fields["mapping"] = string(b)
	}
	var out ProcessIDResult
	resp, err := s.client.doMultipart(ctx, []string{"companies", "import"}, fields, file, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// LinkUnlink executes PATCH /companies/link-unlink/{id}: Link and Unlink company with contact and deal.
func (s *CompaniesService) LinkUnlink(ctx context.Context, id string, req CompaniesLinkUnlinkParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"companies", "link-unlink", id},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Get executes GET /companies/{id}: Get a company.
func (s *CompaniesService) Get(ctx context.Context, id string) (Company, *Response, error) {
	var zero Company
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"companies", id},
	}
	var out Company
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PATCH /companies/{id}: Update a company.
func (s *CompaniesService) Update(ctx context.Context, id string, req UpdateCompanyParams) (Company, *Response, error) {
	var zero Company
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"companies", id},
		body:         req,
	}
	var out Company
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Delete executes DELETE /companies/{id}: Delete a company.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *CompaniesService) Delete(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"companies", id},
	}
	return s.client.do(ctx, ro, nil)
}

// CreateAttribute executes POST /crm/attributes: Create a company/deal attribute.
func (s *CompaniesService) CreateAttribute(ctx context.Context, req CompaniesCreateAttributeParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"crm", "attributes"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateAttribute executes PATCH /crm/attributes/{id}: Update an attribute.
func (s *CompaniesService) UpdateAttribute(ctx context.Context, id string, req CompaniesUpdateAttributeParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"crm", "attributes", id},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteAttribute executes DELETE /crm/attributes/{id}: Delete an attribute.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *CompaniesService) DeleteAttribute(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"crm", "attributes", id},
	}
	return s.client.do(ctx, ro, nil)
}

// ListAttributes executes GET /crm/attributes/companies: Get company attributes.
func (s *CompaniesService) ListAttributes(ctx context.Context) ([]CRMAttribute, *Response, error) {
	var zero []CRMAttribute
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "attributes", "companies"},
	}
	var out []CRMAttribute
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
