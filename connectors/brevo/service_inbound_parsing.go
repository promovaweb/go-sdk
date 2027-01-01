package brevo

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// InboundParsingService provides operations for Brevo inbound parsed emails and attachments.
type InboundParsingService struct {
	// client is the parent Brevo API client.
	client *Client
}

// InboundListEventsOptions holds optional query parameters for [InboundParsingService.ListEvents].
type InboundListEventsOptions struct {
	// Sender sets the "sender" query parameter.
	Sender string
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *InboundListEventsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Sender) != "" {
		q.Set("sender", o.Sender)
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
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// ListEvents executes GET /inbound/events: Get the list of all the events for the received emails.
func (s *InboundParsingService) ListEvents(ctx context.Context, opts *InboundListEventsOptions) (InboundListEventsResult, *Response, error) {
	var zero InboundListEventsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbound", "events"},
		query:        q,
	}
	var out InboundListEventsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetEvent executes GET /inbound/events/{uuid}: Fetch all events history for one particular received email.
func (s *InboundParsingService) GetEvent(ctx context.Context, uuid string) (InboundGetEventResult, *Response, error) {
	var zero InboundGetEventResult
	if uuid == "" {
		return zero, nil, errors.New("brevo: uuid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"inbound", "events", uuid},
	}
	var out InboundGetEventResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DownloadAttachment executes GET /inbound/attachments/{downloadToken}: Retrieve inbound attachment with download token.
func (s *InboundParsingService) DownloadAttachment(ctx context.Context, downloadToken string, dst io.Writer, opts *DownloadOptions) (*Response, error) {
	if downloadToken == "" {
		return nil, errors.New("brevo: downloadToken must not be empty")
	}
	return s.client.doDownload(ctx, []string{"inbound", "attachments", downloadToken}, opts, dst)
}
