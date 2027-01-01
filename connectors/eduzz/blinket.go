package eduzz

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// BlinketService provides access to Blinket event and attendance endpoints
// under /blinket/v1 and /blinket/v2.
type BlinketService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// BlinketGeolocation holds geographic coordinates for a [BlinketAddress].
type BlinketGeolocation struct {
	// Latitude is the geographic latitude.
	Latitude float64 `json:"latitude"`
	// Longitude is the geographic longitude.
	Longitude float64 `json:"longitude"`
}

// BlinketAddress describes the physical venue of a [BlinketEvent].
type BlinketAddress struct {
	// Place is the venue name.
	Place string `json:"place"`
	// Country is the country name.
	Country string `json:"country"`
	// State is the state code or name.
	State string `json:"state"`
	// City is the city name.
	City string `json:"city"`
	// District is the neighborhood/district.
	District string `json:"district"`
	// Street is the street name.
	Street string `json:"street"`
	// Complement is the address complement.
	Complement string `json:"complement"`
	// Number is the street number.
	Number string `json:"number"`
	// Zip is the postal code.
	Zip string `json:"zip"`
	// MapURL is the map link for the venue.
	MapURL string `json:"mapUrl"`
	// Geolocation holds latitude and longitude coordinates.
	Geolocation BlinketGeolocation `json:"geolocation"`
}

// BlinketTicketLot describes a pricing lot for a [BlinketTicket].
type BlinketTicketLot struct {
	// ID is the lot UUID.
	ID string `json:"id"`
	// TicketID is the parent ticket UUID.
	TicketID string `json:"ticketId"`
	// Name is the lot display name.
	Name string `json:"name"`
	// Quantity is the number of tickets in this lot.
	Quantity int `json:"quantity"`
	// Value is the exact monetary ticket price without float64.
	Value Decimal `json:"value"`
	// IsActive reports whether the lot is active.
	IsActive bool `json:"isActive"`
	// StartSaleAt is when lot sales begin.
	StartSaleAt string `json:"startSaleAt"`
	// EndSaleAt is when lot sales end.
	EndSaleAt string `json:"endSaleAt"`
	// CreatedAt is when the lot was created.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt is when the lot was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// EduzzProductID is the linked Eduzz product ID.
	EduzzProductID int64 `json:"eduzzProductId"`
}

// BlinketTicket describes a ticket category on a [BlinketEvent].
type BlinketTicket struct {
	// ID is the ticket UUID.
	ID string `json:"id"`
	// EventID is the parent event UUID.
	EventID string `json:"eventId"`
	// Name is the ticket category name.
	Name string `json:"name"`
	// IsPaid reports whether the ticket is paid.
	IsPaid bool `json:"isPaid"`
	// ShowOnPage reports whether the ticket is visible on the event page.
	ShowOnPage bool `json:"showOnPage"`
	// BuyLimit reports whether a purchase limit is enforced.
	BuyLimit bool `json:"buyLimit"`
	// BuyMinimum is the minimum purchase quantity.
	BuyMinimum int `json:"buyMinimum"`
	// IsUnlimited reports whether ticket stock is unlimited.
	IsUnlimited bool `json:"isUnlimited"`
	// IsActive reports whether the ticket is active.
	IsActive bool `json:"isActive"`
	// CreatedAt is when the ticket was created.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt is when the ticket was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// Lots lists the pricing lots for this ticket.
	Lots []BlinketTicketLot `json:"lots"`
}

// BlinketEvent is the central Blinket event type returned by ListEvents and GetEvent.
type BlinketEvent struct {
	// ID is the event UUID.
	ID string `json:"id"`
	// UserID is the organizer user UUID.
	UserID string `json:"userId"`
	// Type is the event format ("presential", "online", "live").
	Type string `json:"type"`
	// Title is the event title.
	Title string `json:"title"`
	// Description is the event description.
	Description string `json:"description"`
	// SaleURL is the public ticket sales URL.
	SaleURL string `json:"saleUrl"`
	// StreamURL is the live stream URL, if applicable.
	StreamURL string `json:"streamUrl"`
	// ReserveTime is the checkout reservation duration.
	ReserveTime int `json:"reserveTime"`
	// TransmissionLinks lists streaming links.
	TransmissionLinks []string `json:"transmissionLinks"`
	// IsLive reports whether the event is currently live.
	IsLive bool `json:"isLive"`
	// Files lists attached file URLs.
	Files []string `json:"files"`
	// ActivePrecheckout reports whether pre-checkout is enabled.
	ActivePrecheckout bool `json:"activePrecheckout"`
	// ImageURL is the event cover image URL.
	ImageURL string `json:"imageUrl"`
	// StartAt is when the event starts.
	StartAt string `json:"startAt"`
	// EndAt is when the event ends.
	EndAt string `json:"endAt"`
	// CreatedAt is when the event was created.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt is when the event was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// Tickets lists ticket categories (returned by GetEvent).
	Tickets []BlinketTicket `json:"tickets,omitempty"`
	// Address describes the event venue.
	Address BlinketAddress `json:"address"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListBlinketEventsOptions filters GET /blinket/v1/events.
type ListBlinketEventsOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// Order sets sort direction ("asc" or "desc").
	Order string
	// Type filters by event format ("online", "presential", "live").
	Type string
	// Search filters by search text.
	Search string
	// StartDate filters from this UTC timestamp (formatted with Z suffix).
	StartDate time.Time
	// EndDate filters until this UTC timestamp (formatted with Z suffix).
	EndDate time.Time
}

// toQuery encodes opts into URL query parameters.
func (o ListBlinketEventsOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.Order != "" {
		q.Set("order", o.Order)
	}
	if o.Type != "" {
		q.Set("type", o.Type)
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	if !o.StartDate.IsZero() {
		q.Set("startDate", FormatUTC(o.StartDate))
	}
	if !o.EndDate.IsZero() {
		q.Set("endDate", FormatUTC(o.EndDate))
	}
	return q
}

// ListEvents lists Blinket events (GET /blinket/v1/events).
func (s *BlinketService) ListEvents(ctx context.Context, opts ListBlinketEventsOptions) (Page[BlinketEvent], *Response, error) {
	var out Page[BlinketEvent]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"blinket", "v1", "events"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[BlinketEvent]{}, resp, err
	}
	return out, resp, nil
}

// EventsIter returns an iterator over all Blinket events matching opts.
func (s *BlinketService) EventsIter(ctx context.Context, opts ListBlinketEventsOptions) iter.Seq2[BlinketEvent, error] {
	return paginate(ctx, opts.PageOptions, func(ctx context.Context, po PageOptions) (Page[BlinketEvent], error) {
		cur := opts
		cur.PageOptions = po
		page, _, err := s.ListEvents(ctx, cur)
		return page, err
	})
}

// GetEvent returns details for a single Blinket event (GET /blinket/v1/events/{id}).
func (s *BlinketService) GetEvent(ctx context.Context, id string) (BlinketEvent, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return BlinketEvent{}, nil, err
	}
	var out BlinketEvent
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"blinket", "v1", "events", id},
	}, &out)
	if err != nil {
		return BlinketEvent{}, resp, err
	}
	return out, resp, nil
}

// BlinketAttendanceTag represents a tag applied to event participants.
type BlinketAttendanceTag struct {
	// ID is the tag identifier.
	ID string `json:"id"`
	// Title is the tag label.
	Title string `json:"title"`
	// Color is the tag color code.
	Color string `json:"color"`
	// CreatedAt is when the tag was created.
	CreatedAt string `json:"createdAt"`
	// ModifiedAt is when the tag was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// BlinketAttendanceTagInput is the request payload for creating or updating an
// attendance tag.
type BlinketAttendanceTagInput struct {
	// Title is the tag label.
	Title string `json:"title"`
	// Color is the tag color code.
	Color string `json:"color"`
}

// ListAttendanceTags lists attendance tags (GET /blinket/v1/attendance-tags).
func (s *BlinketService) ListAttendanceTags(ctx context.Context, opts PageOptions) (Page[BlinketAttendanceTag], *Response, error) {
	q := url.Values{}
	opts.applyToQuery(q)
	var out Page[BlinketAttendanceTag]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"blinket", "v1", "attendance-tags"},
		query:        q,
	}, &out)
	if err != nil {
		return Page[BlinketAttendanceTag]{}, resp, err
	}
	return out, resp, nil
}

// CreateAttendanceTag creates a new attendance tag
// (POST /blinket/v1/attendance-tags).
//
// This operation creates a remote resource and is never retried automatically.
func (s *BlinketService) CreateAttendanceTag(ctx context.Context, in BlinketAttendanceTagInput) (BlinketAttendanceTag, *Response, error) {
	var out BlinketAttendanceTag
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"blinket", "v1", "attendance-tags"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return BlinketAttendanceTag{}, resp, err
	}
	return out, resp, nil
}

// UpdateAttendanceTag updates an existing attendance tag
// (PUT /blinket/v1/attendance-tags/{id}).
//
// This operation mutates remote state and is never retried automatically.
func (s *BlinketService) UpdateAttendanceTag(ctx context.Context, id string, in BlinketAttendanceTagInput) (BlinketAttendanceTag, *Response, error) {
	if err := validatePathSegment(id); err != nil {
		return BlinketAttendanceTag{}, nil, err
	}
	var out BlinketAttendanceTag
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"blinket", "v1", "attendance-tags", id},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return BlinketAttendanceTag{}, resp, err
	}
	return out, resp, nil
}

// DeleteAttendanceTag permanently deletes an attendance tag and detaches it
// from participants (DELETE /blinket/v1/attendance-tags/{id}).
//
// This operation permanently deletes data and is never retried automatically.
func (s *BlinketService) DeleteAttendanceTag(ctx context.Context, id string) (*Response, error) {
	if err := validatePathSegment(id); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"blinket", "v1", "attendance-tags", id},
		sideEffecting: true,
	}, nil)
}

// ListAttendanceTagMembers returns participant IDs linked to a tag
// (GET /blinket/v1/attendance-tags/{id}/attendance-list).
func (s *BlinketService) ListAttendanceTagMembers(ctx context.Context, tagID string) (ItemsEnvelope[string], *Response, error) {
	if err := validatePathSegment(tagID); err != nil {
		return ItemsEnvelope[string]{}, nil, err
	}
	var out ItemsEnvelope[string]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"blinket", "v1", "attendance-tags", tagID, "attendance-list"},
	}, &out)
	if err != nil {
		return ItemsEnvelope[string]{}, resp, err
	}
	return out, resp, nil
}

// RemoveAttendanceTagMembers detaches a tag from participants
// (DELETE /blinket/v1/attendance-tags/{id}/attendance-list).
//
// This operation deletes tag associations and is never retried automatically.
func (s *BlinketService) RemoveAttendanceTagMembers(ctx context.Context, tagID string) (*Response, error) {
	if err := validatePathSegment(tagID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodDelete,
		pathSegments:  []string{"blinket", "v1", "attendance-tags", tagID, "attendance-list"},
		sideEffecting: true,
	}, nil)
}

// AssignAttendanceTagInput is the request payload for
// POST /blinket/v2/attendance-tags/{id}/attendance-list.
type AssignAttendanceTagInput struct {
	// AttendanceIDs lists participant IDs to tag.
	AttendanceIDs []string `json:"attendanceIds"`
	// AttendanceEmails lists participant emails to tag.
	AttendanceEmails []string `json:"attendanceEmails"`
}

// AssignAttendanceTag assigns an attendance tag to one or more participants
// (POST /blinket/v2/attendance-tags/{id}/attendance-list).
//
// This operation mutates participant tags and is never retried automatically.
func (s *BlinketService) AssignAttendanceTag(ctx context.Context, tagID string, in AssignAttendanceTagInput) (*Response, error) {
	if err := validatePathSegment(tagID); err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"blinket", "v2", "attendance-tags", tagID, "attendance-list"},
		body:          in,
		sideEffecting: true,
	}, nil)
}

// BlinketAttendance is the central Blinket participant type returned by
// ListAttendancesByEvent, AddAttendanceManually, and UpdateAttendanceByInviteKey.
type BlinketAttendance struct {
	// ID is the attendance UUID.
	ID string `json:"id"`
	// InviteKey is the public ticket invite key.
	InviteKey string `json:"inviteKey"`
	// Name is the participant's full name.
	Name string `json:"name"`
	// Email is the participant's email address.
	Email string `json:"email"`
	// Document is the participant's tax or passport document.
	Document string `json:"document"`
	// DocumentType is the document type ("cpf" or "passport").
	DocumentType string `json:"documentType"`
	// Phone is the participant phone (returned by list and update endpoints).
	Phone string `json:"phone,omitempty"`
	// PhoneNumber is the participant phone (returned by AddAttendanceManually).
	PhoneNumber string `json:"phoneNumber,omitempty"`
	// Status is the ticket status ("confirmed", "locked", "presence_confirmed", "paid", "refunded").
	Status string `json:"status"`
	// TicketID is the ticket UUID.
	TicketID string `json:"ticketId,omitempty"`
	// TicketName is the ticket category name.
	TicketName string `json:"ticketName,omitempty"`
	// CheckinDate is when the participant checked in.
	CheckinDate string `json:"checkinDate,omitempty"`
	// ManuallyCreated reports whether the attendance was added manually.
	ManuallyCreated bool `json:"manuallyCreated"`
	// FromSqueeze reports whether the attendance originated from a squeeze page.
	FromSqueeze bool `json:"fromSqueeze,omitempty"`
	// EduzzID is the participant Eduzz user ID.
	EduzzID string `json:"eduzzId"`
	// FirstEduzzID is the original purchaser Eduzz user ID.
	FirstEduzzID string `json:"firstEduzzId,omitempty"`
	// InvoiceID is the linked invoice identifier.
	InvoiceID string `json:"invoiceId"`
	// EventID is the parent event UUID.
	EventID string `json:"eventId,omitempty"`
	// CreatedAt is when the attendance was created.
	CreatedAt string `json:"createdAt,omitempty"`
	// ModifiedAt is when the attendance was last modified.
	ModifiedAt string `json:"modifiedAt"`
	// InvoiceCustomerName is the invoice buyer name.
	InvoiceCustomerName string `json:"invoiceCustomerName,omitempty"`
	// InvoiceCustomerEmail is the invoice buyer email.
	InvoiceCustomerEmail string `json:"invoiceCustomerEmail,omitempty"`
	// InvoiceCustomerEduzzID is the invoice buyer Eduzz ID.
	InvoiceCustomerEduzzID string `json:"invoiceCustomerEduzzId,omitempty"`
	// InvoiceCustomerDocument is the invoice buyer document.
	InvoiceCustomerDocument string `json:"invoiceCustomerDocument,omitempty"`
	// InvoiceCreatedAt is when the invoice was created.
	InvoiceCreatedAt string `json:"invoiceCreatedAt,omitempty"`
	// InvoicePaidAt is when the invoice was paid.
	InvoicePaidAt string `json:"invoicePaidAt,omitempty"`
	// InvoiceAmount is the exact invoice monetary value without float64.
	InvoiceAmount Decimal `json:"invoiceAmount,omitzero"`
	// CustomFields holds free-form custom registration fields declared as an
	// open JSON object in the OpenAPI specification.
	CustomFields json.RawMessage `json:"customFields,omitempty"`
	// StatusDescription is the human-readable ticket status description.
	StatusDescription string `json:"statusDescription,omitempty"`
	// Tags lists tag IDs attached to the participant.
	Tags []string `json:"tags,omitempty"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// ListBlinketAttendancesOptions filters GET /blinket/v1/attendance-list/by-event/{id}.
type ListBlinketAttendancesOptions struct {
	// PageOptions controls page and itemsPerPage pagination.
	PageOptions
	// ID filters by attendance ID query parameter.
	ID string
	// Search filters by participant name, email, or document.
	Search string
	// Order sets sort direction ("asc" or "desc").
	Order string
	// Tickets filters by ticket IDs.
	Tickets string
	// Tags filters by tag IDs.
	Tags string
	// AttendanceSituation filters by check-in situation.
	AttendanceSituation string
	// Status filters by attendance status.
	Status string
	// ModifiedAtGte filters records modified at or after this UTC timestamp.
	ModifiedAtGte time.Time
	// ModifiedAtLte filters records modified at or before this UTC timestamp.
	ModifiedAtLte time.Time
}

// toQuery encodes opts into URL query parameters.
func (o ListBlinketAttendancesOptions) toQuery() url.Values {
	q := url.Values{}
	o.applyToQuery(q)
	if o.ID != "" {
		q.Set("id", o.ID)
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	if o.Order != "" {
		q.Set("order", o.Order)
	}
	if o.Tickets != "" {
		q.Set("tickets", o.Tickets)
	}
	if o.Tags != "" {
		q.Set("tags", o.Tags)
	}
	if o.AttendanceSituation != "" {
		q.Set("attendanceSituation", o.AttendanceSituation)
	}
	if o.Status != "" {
		q.Set("status", o.Status)
	}
	if !o.ModifiedAtGte.IsZero() {
		q.Set("modifiedAtGte", FormatUTC(o.ModifiedAtGte))
	}
	if !o.ModifiedAtLte.IsZero() {
		q.Set("modifiedAtLte", FormatUTC(o.ModifiedAtLte))
	}
	return q
}

// ListAttendancesByEvent lists participants of an event
// (GET /blinket/v1/attendance-list/by-event/{id}).
func (s *BlinketService) ListAttendancesByEvent(ctx context.Context, eventID string, opts ListBlinketAttendancesOptions) (Page[BlinketAttendance], *Response, error) {
	if err := validatePathSegment(eventID); err != nil {
		return Page[BlinketAttendance]{}, nil, err
	}
	var out Page[BlinketAttendance]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"blinket", "v1", "attendance-list", "by-event", eventID},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return Page[BlinketAttendance]{}, resp, err
	}
	return out, resp, nil
}

// AddBlinketAttendanceInput is the request payload for
// POST /blinket/v1/attendance-list/add-manually.
type AddBlinketAttendanceInput struct {
	// EventID is the target event UUID.
	EventID string `json:"eventId"`
	// TicketID is the target ticket UUID.
	TicketID string `json:"ticketId"`
	// Name is the participant's full name.
	Name string `json:"name"`
	// Document is the participant's CPF or passport.
	Document string `json:"document"`
	// DocumentType is "cpf" or "passport".
	DocumentType string `json:"documentType"`
	// Email is the participant's email address.
	Email string `json:"email"`
	// Phone is the participant's phone number.
	Phone string `json:"phone"`
	// UseStock reports whether adding this participant consumes ticket stock.
	UseStock bool `json:"useStock"`
}

// AddAttendanceManually adds a participant manually to an event
// (POST /blinket/v1/attendance-list/add-manually).
//
// This operation sends a ticket invitation email to a person and is never
// retried automatically.
func (s *BlinketService) AddAttendanceManually(ctx context.Context, in AddBlinketAttendanceInput) (BlinketAttendance, *Response, error) {
	var out BlinketAttendance
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"blinket", "v1", "attendance-list", "add-manually"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return BlinketAttendance{}, resp, err
	}
	return out, resp, nil
}

// UpdateBlinketAttendanceInput is the request payload for
// PUT /blinket/v1/attendance-list/update-by-invitekey/{id}.
type UpdateBlinketAttendanceInput struct {
	// Name is the new ticket holder name.
	Name string `json:"name"`
	// Document is the new ticket holder document.
	Document string `json:"document"`
	// DocumentType is "cpf" or "passport".
	DocumentType string `json:"documentType"`
	// Email is the new ticket holder email.
	Email string `json:"email"`
	// Phone is the optional new ticket holder phone.
	Phone string `json:"phone,omitempty"`
}

// UpdateAttendanceByInviteKey transfers or updates ticket holder details
// (PUT /blinket/v1/attendance-list/update-by-invitekey/{id}).
//
// This operation mutates ticket ownership and is never retried automatically.
func (s *BlinketService) UpdateAttendanceByInviteKey(ctx context.Context, inviteKey string, in UpdateBlinketAttendanceInput) (BlinketAttendance, *Response, error) {
	if err := validatePathSegment(inviteKey); err != nil {
		return BlinketAttendance{}, nil, err
	}
	var out BlinketAttendance
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"blinket", "v1", "attendance-list", "update-by-invitekey", inviteKey},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return BlinketAttendance{}, resp, err
	}
	return out, resp, nil
}

// BlinketCheckInItem identifies one attendance entry to check in or out.
type BlinketCheckInItem struct {
	// InviteKey is the participant's invite key.
	InviteKey string `json:"inviteKey"`
}

// BlinketCheckInInput is the request payload for
// PUT /blinket/v1/attendance-list/check-in.
type BlinketCheckInInput struct {
	// Checkin sets check-in state (true to check in, false to undo).
	Checkin *bool `json:"checkin,omitempty"`
	// Day is the optional event day identifier.
	Day string `json:"day,omitempty"`
	// Attendances lists the invite keys to update.
	Attendances []BlinketCheckInItem `json:"attendances"`
}

// CheckIn updates check-in status for one or more participants
// (PUT /blinket/v1/attendance-list/check-in).
//
// This operation mutates attendance check-in state and is never retried automatically.
func (s *BlinketService) CheckIn(ctx context.Context, in BlinketCheckInInput) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPut,
		pathSegments:  []string{"blinket", "v1", "attendance-list", "check-in"},
		body:          in,
		sideEffecting: true,
	}, nil)
}

// ResendTicketEmailInput is the request payload for
// POST /blinket/v1/attendance-list/resend-ticket-email.
type ResendTicketEmailInput struct {
	// UserEmail is the participant's email address.
	UserEmail string `json:"userEmail"`
	// EventID is the event UUID.
	EventID string `json:"eventId"`
}

// ResendTicketEmail resends the event ticket email to a participant
// (POST /blinket/v1/attendance-list/resend-ticket-email).
//
// This operation sends an email to a person and is never retried automatically.
func (s *BlinketService) ResendTicketEmail(ctx context.Context, in ResendTicketEmailInput) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"blinket", "v1", "attendance-list", "resend-ticket-email"},
		body:          in,
		sideEffecting: true,
	}, nil)
}
