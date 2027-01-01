package hotmart

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// TicketsService provides operations on Hotmart events and event tickets.
type TicketsService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// EventLot represents a ticket lot configured for an event.
type EventLot struct {
	// ID is the lot identifier.
	ID string `json:"id"`
	// Name is the lot name.
	Name string `json:"name"`
}

// EventTicketType represents a ticket category configured for an event.
type EventTicketType struct {
	// ID is the ticket type identifier.
	ID string `json:"id"`
	// Name is the ticket type name.
	Name string `json:"name"`
}

// EventInfo holds metadata for a Hotmart event.
type EventInfo struct {
	// ID is the numeric event ID.
	ID int64 `json:"id"`
	// Name is the event name.
	Name string `json:"name"`
	// StartDate is when the event starts (Unix ms).
	StartDate EpochMillis `json:"start_date"`
	// EndDate is when the event ends (Unix ms).
	EndDate EpochMillis `json:"end_date"`
	// Location is the event venue or address.
	Location string `json:"location"`
	// Lots lists the ticket lots for the event.
	Lots []EventLot `json:"lots"`
	// TicketTypes lists the ticket types for the event.
	TicketTypes []EventTicketType `json:"ticket_types"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [EventInfo] fields and preserves unknown JSON keys in Extra.
func (e *EventInfo) UnmarshalJSON(data []byte) error {
	type alias EventInfo
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON encodes known [EventInfo] fields merged with unknown fields preserved in Extra.
func (e EventInfo) MarshalJSON() ([]byte, error) {
	type alias EventInfo
	return marshalWithExtra(alias(e), e.Extra)
}

// EventInfo retrieves metadata for eventID via
// GET /events/api/v1/{event_id}/info.
func (s *TicketsService) EventInfo(ctx context.Context, eventID int64) (EventInfo, *Response, error) {
	if eventID <= 0 {
		return EventInfo{}, nil, errors.New("hotmart: event_id must be positive")
	}
	var out EventInfo
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"events", "api", "v1", strconv.FormatInt(eventID, 10), "info"},
	}, &out)
	if err != nil {
		return EventInfo{}, resp, err
	}
	return out, resp, nil
}

// EventParticipant represents a ticket holder for a Hotmart event.
type EventParticipant struct {
	// ETicket is the e-ticket code.
	ETicket string `json:"eticket"`
	// Status is the ticket status.
	Status string `json:"status"`
	// CheckinDate is when the participant checked in (Unix ms).
	CheckinDate EpochMillis `json:"checkin_date"`
	// ParticipantName is the attendee's name.
	ParticipantName string `json:"participant_name"`
	// ParticipantEmail is the attendee's email address.
	ParticipantEmail string `json:"participant_email"`
	// BuyerName is the ticket buyer's name.
	BuyerName string `json:"buyer_name"`
	// BuyerEmail is the ticket buyer's email address.
	BuyerEmail string `json:"buyer_email"`
	// TicketType is the ticket category name.
	TicketType string `json:"ticket_type"`
	// Lot is the ticket lot name.
	Lot string `json:"lot"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [EventParticipant] fields and preserves unknown JSON keys in Extra.
func (e *EventParticipant) UnmarshalJSON(data []byte) error {
	type alias EventParticipant
	return unmarshalWithExtra(data, (*alias)(e), &e.Extra)
}

// MarshalJSON encodes known [EventParticipant] fields merged with unknown fields preserved in Extra.
func (e EventParticipant) MarshalJSON() ([]byte, error) {
	type alias EventParticipant
	return marshalWithExtra(alias(e), e.Extra)
}

// EventParticipantsOptions configures filters for
// [TicketsService.Participants] and [TicketsService.AllParticipants].
type EventParticipantsOptions struct {
	// ListOptions configures max_results, page_token, and select.
	ListOptions
	// BuyerEmail filters by buyer email.
	BuyerEmail string
	// ParticipantEmail filters by participant email.
	ParticipantEmail string
	// TicketStatus filters by ticket status.
	TicketStatus string
	// TicketType filters by ticket type.
	TicketType string
	// LotID filters by lot ID.
	LotID string
	// ETicket filters by e-ticket code.
	ETicket string
}

// toQuery converts opts into URL query parameters.
func (o EventParticipantsOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	setOptionalString(q, "buyer_email", o.BuyerEmail)
	setOptionalString(q, "participant_email", o.ParticipantEmail)
	setOptionalString(q, "ticket_status", o.TicketStatus)
	setOptionalString(q, "ticket_type", o.TicketType)
	setOptionalString(q, "lot_id", o.LotID)
	setOptionalString(q, "eticket", o.ETicket)
	return q
}

// Participants retrieves a page of event participants via
// GET /events/api/v1/{event_id}/participants.
func (s *TicketsService) Participants(ctx context.Context, eventID int64, opts EventParticipantsOptions) (Page[EventParticipant], *Response, error) {
	if eventID <= 0 {
		return Page[EventParticipant]{}, nil, errors.New("hotmart: event_id must be positive")
	}
	var page Page[EventParticipant]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"events", "api", "v1", strconv.FormatInt(eventID, 10), "participants"},
		query:        opts.toQuery(),
	}, &page)
	if err != nil {
		return Page[EventParticipant]{}, resp, err
	}
	return page, resp, nil
}

// AllParticipants iterates over all pages of participants for eventID.
func (s *TicketsService) AllParticipants(ctx context.Context, eventID int64, opts EventParticipantsOptions) iter.Seq2[EventParticipant, error] {
	return paginate(ctx, opts.PageToken, func(ctx context.Context, token string) (Page[EventParticipant], error) {
		cur := opts
		cur.PageToken = token
		page, _, err := s.Participants(ctx, eventID, cur)
		return page, err
	})
}
