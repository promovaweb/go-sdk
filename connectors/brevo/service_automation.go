package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// AutomationService provides operations for Brevo marketing automation workflows and catalog.
type AutomationService struct {
	// client is the parent Brevo API client.
	client *Client
}

// AutomationGetCatalogOptions holds optional query parameters for [AutomationService.GetCatalog].
type AutomationGetCatalogOptions struct {
	// Category sets the "category" query parameter.
	Category string
}

// toQuery encodes o into URL query values.
func (o *AutomationGetCatalogOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Category) != "" {
		q.Set("category", o.Category)
	}
	return q
}

// AutomationListWorkflowsOptions holds optional query parameters for [AutomationService.ListWorkflows].
type AutomationListWorkflowsOptions struct {
	// Name sets the "name" query parameter.
	Name string
	// Status sets the "status" query parameter.
	Status string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// TriggerTypes sets the "triggerTypes" query parameter.
	TriggerTypes string
}

// toQuery encodes o into URL query values.
func (o *AutomationListWorkflowsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Name) != "" {
		q.Set("name", o.Name)
	}
	if strings.TrimSpace(o.Status) != "" {
		q.Set("status", o.Status)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.TriggerTypes) != "" {
		q.Set("triggerTypes", o.TriggerTypes)
	}
	return q
}

// AutomationValidateWorkflowOptions holds optional query parameters for [AutomationService.ValidateWorkflow].
type AutomationValidateWorkflowOptions struct {
	// WorkflowID sets the "workflow_id" query parameter.
	WorkflowID *int64
}

// toQuery encodes o into URL query values.
func (o *AutomationValidateWorkflowOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.WorkflowID != nil {
		q.Set("workflow_id", strconv.FormatInt(*o.WorkflowID, 10))
	}
	return q
}

// AutomationGetWorkflowOptions holds optional query parameters for [AutomationService.GetWorkflow].
type AutomationGetWorkflowOptions struct {
	// Format sets the "format" query parameter.
	Format string
}

// toQuery encodes o into URL query values.
func (o *AutomationGetWorkflowOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Format) != "" {
		q.Set("format", o.Format)
	}
	return q
}

// AutomationGetWorkflowMetricsOptions holds optional query parameters for [AutomationService.GetWorkflowMetrics].
type AutomationGetWorkflowMetricsOptions struct {
	// DateRange sets the "date_range" query parameter.
	DateRange string
	// FromDate sets the "from_date" query parameter.
	FromDate string
	// ToDate sets the "to_date" query parameter.
	ToDate string
	// Include sets the "include" query parameter.
	Include string
}

// toQuery encodes o into URL query values.
func (o *AutomationGetWorkflowMetricsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.DateRange) != "" {
		q.Set("date_range", o.DateRange)
	}
	if strings.TrimSpace(o.FromDate) != "" {
		q.Set("from_date", o.FromDate)
	}
	if strings.TrimSpace(o.ToDate) != "" {
		q.Set("to_date", o.ToDate)
	}
	if strings.TrimSpace(o.Include) != "" {
		q.Set("include", o.Include)
	}
	return q
}

// GetCatalog executes GET /automation/catalog: List automation trigger and step types.
func (s *AutomationService) GetCatalog(ctx context.Context, opts *AutomationGetCatalogOptions) (AutomationGetCatalogResult, *Response, error) {
	var zero AutomationGetCatalogResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"automation", "catalog"},
		query:        q,
	}
	var out AutomationGetCatalogResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetStepSchema executes GET /automation/catalog/{type}/schema: Get the fields of a trigger or step type.
func (s *AutomationService) GetStepSchema(ctx context.Context, kind string) (AutomationGetStepSchemaResult, *Response, error) {
	var zero AutomationGetStepSchemaResult
	if kind == "" {
		return zero, nil, errors.New("brevo: type must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"automation", "catalog", kind, "schema"},
	}
	var out AutomationGetStepSchemaResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListWorkflows executes GET /automation/workflows: List automation workflows.
func (s *AutomationService) ListWorkflows(ctx context.Context, opts *AutomationListWorkflowsOptions) (AutomationListWorkflowsResult, *Response, error) {
	var zero AutomationListWorkflowsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"automation", "workflows"},
		query:        q,
	}
	var out AutomationListWorkflowsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateWorkflow executes POST /automation/workflows: Create an automation workflow.
func (s *AutomationService) CreateWorkflow(ctx context.Context, req AutomationCreateWorkflowParams) (AutomationCreateWorkflowResult, *Response, error) {
	var zero AutomationCreateWorkflowResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"automation", "workflows"},
		body:         req,
	}
	var out AutomationCreateWorkflowResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ValidateWorkflow executes POST /automation/workflows/validate: Validate an automation workflow.
func (s *AutomationService) ValidateWorkflow(ctx context.Context, req ValidateWorkflowParams, opts *AutomationValidateWorkflowOptions) (AutomationValidateWorkflowResult, *Response, error) {
	var zero AutomationValidateWorkflowResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"automation", "workflows", "validate"},
		query:        q,
		body:         req,
	}
	var out AutomationValidateWorkflowResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetWorkflow executes GET /automation/workflows/{workflowId}: Get an automation workflow.
func (s *AutomationService) GetWorkflow(ctx context.Context, workflowID int64, opts *AutomationGetWorkflowOptions) (AutomationGetWorkflowResult, *Response, error) {
	var zero AutomationGetWorkflowResult
	if workflowID <= 0 {
		return zero, nil, errors.New("brevo: workflowId must be positive")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"automation", "workflows", strconv.FormatInt(workflowID, 10)},
		query:        q,
	}
	var out AutomationGetWorkflowResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateWorkflow executes PUT /automation/workflows/{workflowId}: Update an automation workflow.
func (s *AutomationService) UpdateWorkflow(ctx context.Context, workflowID int64, req UpdateWorkflowParams) (AutomationUpdateWorkflowResult, *Response, error) {
	var zero AutomationUpdateWorkflowResult
	if workflowID <= 0 {
		return zero, nil, errors.New("brevo: workflowId must be positive")
	}
	if req.Triggers == nil {
		return zero, nil, errors.New("brevo: triggers must not be nil; pass an empty slice if intentional")
	}
	if req.Steps == nil {
		return zero, nil, errors.New("brevo: steps must not be nil; pass an empty slice if intentional")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"automation", "workflows", strconv.FormatInt(workflowID, 10)},
		body:         req,
	}
	var out AutomationUpdateWorkflowResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetWorkflowMetrics executes GET /automation/workflows/{workflowId}/metrics: Get the metrics of an automation workflow.
func (s *AutomationService) GetWorkflowMetrics(ctx context.Context, workflowID int64, opts *AutomationGetWorkflowMetricsOptions) (AutomationWorkflowMetrics, *Response, error) {
	var zero AutomationWorkflowMetrics
	if workflowID <= 0 {
		return zero, nil, errors.New("brevo: workflowId must be positive")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"automation", "workflows", strconv.FormatInt(workflowID, 10), "metrics"},
		query:        q,
	}
	var out AutomationWorkflowMetrics
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateWorkflowStatus executes PUT /automation/workflows/{workflowId}/status: Update the status of an automation workflow.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *AutomationService) UpdateWorkflowStatus(ctx context.Context, workflowID int64, req UpdateWorkflowStatusParams) (AutomationUpdateWorkflowStatusResult, *Response, error) {
	var zero AutomationUpdateWorkflowStatusResult
	if workflowID <= 0 {
		return zero, nil, errors.New("brevo: workflowId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"automation", "workflows", strconv.FormatInt(workflowID, 10), "status"},
		body:         req,
	}
	var out AutomationUpdateWorkflowStatusResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
