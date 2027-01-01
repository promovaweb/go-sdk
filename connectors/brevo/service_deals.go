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

// DealsService provides operations for Brevo CRM deals, pipelines, and deal attributes.
type DealsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// DealsListOptions holds optional query parameters for [DealsService.List].
type DealsListOptions struct {
	// FiltersAttributesDealName sets the "filters[attributes.deal_name]" query parameter.
	FiltersAttributesDealName string
	// FiltersAttributesDealOwner sets the "filters[attributes.deal_owner]" query parameter.
	FiltersAttributesDealOwner string
	// FiltersAttributesDealStage sets the "filters[attributes.deal_stage]" query parameter.
	FiltersAttributesDealStage string
	// FiltersAttributesPipeline sets the "filters[attributes.pipeline]" query parameter.
	FiltersAttributesPipeline string
	// FiltersLinkedCompaniesIDs sets the "filters[linkedCompaniesIds]" query parameter.
	FiltersLinkedCompaniesIDs string
	// FiltersLinkedContactsIDs sets the "filters[linkedContactsIds]" query parameter.
	FiltersLinkedContactsIDs string
	// ModifiedSince sets the "modifiedSince" query parameter.
	ModifiedSince string
	// CreatedSince sets the "createdSince" query parameter.
	CreatedSince string
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// SortBy sets the "sortBy" query parameter.
	SortBy string
}

// toQuery encodes o into URL query values.
func (o *DealsListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.FiltersAttributesDealName) != "" {
		q.Set("filters[attributes.deal_name]", o.FiltersAttributesDealName)
	}
	if strings.TrimSpace(o.FiltersAttributesDealOwner) != "" {
		q.Set("filters[attributes.deal_owner]", o.FiltersAttributesDealOwner)
	}
	if strings.TrimSpace(o.FiltersAttributesDealStage) != "" {
		q.Set("filters[attributes.deal_stage]", o.FiltersAttributesDealStage)
	}
	if strings.TrimSpace(o.FiltersAttributesPipeline) != "" {
		q.Set("filters[attributes.pipeline]", o.FiltersAttributesPipeline)
	}
	if strings.TrimSpace(o.FiltersLinkedCompaniesIDs) != "" {
		q.Set("filters[linkedCompaniesIds]", o.FiltersLinkedCompaniesIDs)
	}
	if strings.TrimSpace(o.FiltersLinkedContactsIDs) != "" {
		q.Set("filters[linkedContactsIds]", o.FiltersLinkedContactsIDs)
	}
	if strings.TrimSpace(o.ModifiedSince) != "" {
		q.Set("modifiedSince", o.ModifiedSince)
	}
	if strings.TrimSpace(o.CreatedSince) != "" {
		q.Set("createdSince", o.CreatedSince)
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
	if strings.TrimSpace(o.SortBy) != "" {
		q.Set("sortBy", o.SortBy)
	}
	return q
}

// ListAttributes executes GET /crm/attributes/deals: Get deal attributes.
func (s *DealsService) ListAttributes(ctx context.Context) ([]CRMAttribute, *Response, error) {
	var zero []CRMAttribute
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "attributes", "deals"},
	}
	var out []CRMAttribute
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// List executes GET /crm/deals: Get all deals.
func (s *DealsService) List(ctx context.Context, opts *DealsListOptions) (DealsListResult, *Response, error) {
	var zero DealsListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "deals"},
		query:        q,
	}
	var out DealsListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /crm/deals: Create a deal.
func (s *DealsService) Create(ctx context.Context, req CreateDealParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"crm", "deals"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Import executes POST /crm/deals/import: Import deals(creation and updation)
func (s *DealsService) Import(ctx context.Context, file UploadFile, mapping map[string]any) (ProcessIDResult, *Response, error) {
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
	resp, err := s.client.doMultipart(ctx, []string{"crm", "deals", "import"}, fields, file, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// LinkUnlink executes PATCH /crm/deals/link-unlink/{id}: Link and Unlink a deal with contacts and companies.
func (s *DealsService) LinkUnlink(ctx context.Context, id string, req DealsLinkUnlinkParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"crm", "deals", "link-unlink", id},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Get executes GET /crm/deals/{id}: Get a deal.
func (s *DealsService) Get(ctx context.Context, id string) (Deal, *Response, error) {
	var zero Deal
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "deals", id},
	}
	var out Deal
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PATCH /crm/deals/{id}: Update a deal.
func (s *DealsService) Update(ctx context.Context, id string, req UpdateDealParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"crm", "deals", id},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /crm/deals/{id}: Delete a deal.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *DealsService) Delete(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"crm", "deals", id},
	}
	return s.client.do(ctx, ro, nil)
}

// GetPipeline executes GET /crm/pipeline/details: Get pipeline stages.
func (s *DealsService) GetPipeline(ctx context.Context) (Pipeline, *Response, error) {
	var zero Pipeline
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "pipeline", "details"},
	}
	var out Pipeline
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListPipelines executes GET /crm/pipeline/details/all: Get all pipelines.
func (s *DealsService) ListPipelines(ctx context.Context) ([]Pipeline, *Response, error) {
	var zero []Pipeline
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "pipeline", "details", "all"},
	}
	var out []Pipeline
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetPipelineByID executes GET /crm/pipeline/details/{pipelineID}: Get a pipeline.
func (s *DealsService) GetPipelineByID(ctx context.Context, pipelineID string) ([]Pipeline, *Response, error) {
	var zero []Pipeline
	if pipelineID == "" {
		return zero, nil, errors.New("brevo: pipelineID must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "pipeline", "details", pipelineID},
	}
	var out []Pipeline
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
