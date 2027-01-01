package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TasksService provides operations for Brevo CRM tasks and task types.
type TasksService struct {
	// client is the parent Brevo API client.
	client *Client
}

// TasksListOptions holds optional query parameters for [TasksService.List].
type TasksListOptions struct {
	// FilterType sets the "filter[type]" query parameter.
	FilterType string
	// FilterStatus sets the "filter[status]" query parameter.
	FilterStatus string
	// FilterDate sets the "filter[date]" query parameter.
	FilterDate string
	// FilterAssignTo sets the "filter[assignTo]" query parameter.
	FilterAssignTo string
	// FilterContacts sets the "filter[contacts]" query parameter.
	FilterContacts string
	// FilterDeals sets the "filter[deals]" query parameter.
	FilterDeals string
	// FilterCompanies sets the "filter[companies]" query parameter.
	FilterCompanies string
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
	// SortBy sets the "sortBy" query parameter.
	SortBy string
}

// toQuery encodes o into URL query values.
func (o *TasksListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.FilterType) != "" {
		q.Set("filter[type]", o.FilterType)
	}
	if strings.TrimSpace(o.FilterStatus) != "" {
		q.Set("filter[status]", o.FilterStatus)
	}
	if strings.TrimSpace(o.FilterDate) != "" {
		q.Set("filter[date]", o.FilterDate)
	}
	if strings.TrimSpace(o.FilterAssignTo) != "" {
		q.Set("filter[assignTo]", o.FilterAssignTo)
	}
	if strings.TrimSpace(o.FilterContacts) != "" {
		q.Set("filter[contacts]", o.FilterContacts)
	}
	if strings.TrimSpace(o.FilterDeals) != "" {
		q.Set("filter[deals]", o.FilterDeals)
	}
	if strings.TrimSpace(o.FilterCompanies) != "" {
		q.Set("filter[companies]", o.FilterCompanies)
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
	if strings.TrimSpace(o.SortBy) != "" {
		q.Set("sortBy", o.SortBy)
	}
	return q
}

// List executes GET /crm/tasks: Get all tasks.
func (s *TasksService) List(ctx context.Context, opts *TasksListOptions) (TasksListResult, *Response, error) {
	var zero TasksListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "tasks"},
		query:        q,
	}
	var out TasksListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /crm/tasks: Create a task.
func (s *TasksService) Create(ctx context.Context, req CreateTaskParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"crm", "tasks"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /crm/tasks/{id}: Get a task.
func (s *TasksService) Get(ctx context.Context, id string) (Task, *Response, error) {
	var zero Task
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "tasks", id},
	}
	var out Task
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PATCH /crm/tasks/{id}: Update a task.
func (s *TasksService) Update(ctx context.Context, id string, req UpdateTaskParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	if req.Reminder != nil && req.Reminder.Types == nil {
		return nil, errors.New("brevo: reminder.types must not be nil; pass an empty slice if intentional")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"crm", "tasks", id},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /crm/tasks/{id}: Delete a task.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TasksService) Delete(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"crm", "tasks", id},
	}
	return s.client.do(ctx, ro, nil)
}

// ListTypes executes GET /crm/tasktypes: Get all task types.
func (s *TasksService) ListTypes(ctx context.Context) ([]TasksListTypesResultItem, *Response, error) {
	var zero []TasksListTypesResultItem
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "tasktypes"},
	}
	var out []TasksListTypesResultItem
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
