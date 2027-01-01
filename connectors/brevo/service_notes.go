package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// NotesService provides operations for Brevo CRM notes.
type NotesService struct {
	// client is the parent Brevo API client.
	client *Client
}

// NotesListOptions holds optional query parameters for [NotesService.List].
type NotesListOptions struct {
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
func (o *NotesListOptions) toQuery() url.Values {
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

// List executes GET /crm/notes: Get all notes.
func (s *NotesService) List(ctx context.Context, opts *NotesListOptions) ([]Note, *Response, error) {
	var zero []Note
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "notes"},
		query:        q,
	}
	var out []Note
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /crm/notes: Create a note.
func (s *NotesService) Create(ctx context.Context, req NoteDataParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"crm", "notes"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /crm/notes/{id}: Get a note.
func (s *NotesService) Get(ctx context.Context, id string) (Note, *Response, error) {
	var zero Note
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"crm", "notes", id},
	}
	var out Note
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PATCH /crm/notes/{id}: Update a note.
func (s *NotesService) Update(ctx context.Context, id string, req NoteDataParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"crm", "notes", id},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /crm/notes/{id}: Delete a note.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *NotesService) Delete(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"crm", "notes", id},
	}
	return s.client.do(ctx, ro, nil)
}
