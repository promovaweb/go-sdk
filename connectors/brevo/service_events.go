package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// EventsService provides operations for Brevo custom event tracking.
type EventsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// EventsListOptions holds optional query parameters for [EventsService.List].
type EventsListOptions struct {
	// ContactID sets the "contact_id" query parameter.
	ContactID []string
	// EventName sets the "event_name" query parameter.
	EventName []string
	// ObjectType sets the "object_type" query parameter.
	ObjectType []string
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
}

// toQuery encodes o into URL query values.
func (o *EventsListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	for _, v := range o.ContactID {
		q.Add("contact_id", v)
	}
	for _, v := range o.EventName {
		q.Add("event_name", v)
	}
	for _, v := range o.ObjectType {
		q.Add("object_type", v)
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	return q
}

// List executes GET /events: Get events.
func (s *EventsService) List(ctx context.Context, opts *EventsListOptions) (EventList, *Response, error) {
	var zero EventList
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"events"},
		query:        q,
	}
	var out EventList
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Track executes POST /events: Create an event.
func (s *EventsService) Track(ctx context.Context, req TrackEventParams) (*Response, error) {
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"events"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// TrackBatch executes POST /events/batch: Create events in batch.
func (s *EventsService) TrackBatch(ctx context.Context, req TrackEventsBatchParams) (EventsTrackBatchResult, *Response, error) {
	var zero EventsTrackBatchResult
	if len(req.Events) == 0 {
		return zero, nil, errors.New("brevo: batch events must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"events", "batch"},
		body:         req,
	}
	var out EventsTrackBatchResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
