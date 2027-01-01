package orkesio

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"strconv"
)

// ContactsService manages address-book contacts on the inbox.
type ContactsService struct {
	// client is the parent HTTP client.
	client *Client
}

// Contact represents a contact in the inbox address book.
type Contact struct {
	// ID is the contact identifier (JID).
	ID string `json:"id"`
	// Phone is the contact phone number, when available.
	Phone string `json:"phone,omitempty"`
	// Name is the saved address-book name.
	Name string `json:"name,omitempty"`
	// FirstName is the contact's first name from the address book.
	FirstName string `json:"first_name,omitempty"`
	// PushName is the contact's WhatsApp push name.
	PushName string `json:"push_name,omitempty"`
	// PicturePreviewURL is the temporary thumbnail URL of the contact photo, when known.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Contact] fields and preserves unknown JSON keys in Extra.
func (c *Contact) UnmarshalJSON(data []byte) error {
	type alias Contact
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [Contact] fields merged with unknown fields preserved in Extra.
func (c Contact) MarshalJSON() ([]byte, error) {
	type alias Contact
	return marshalWithExtra(alias(c), c.Extra)
}

// ContactListParams configures [ContactsService.List] and [ContactsService.All].
type ContactListParams struct {
	// ListOptions configures limit (up to 1000) and cursor pagination.
	ListOptions
	// Scope filters the contact scope when specified.
	Scope string
	// Total requests total count calculation when true.
	Total *bool
}

// ContactSaveParams configures [ContactsService.Save].
type ContactSaveParams struct {
	// ContactID is the phone number or JID of the contact.
	ContactID string `json:"contact_id"`
	// Name is the name to save in the address book.
	Name string `json:"name"`
}

// contactListResponse models the wire response of GET /contacts/list.
type contactListResponse struct {
	// Contacts holds the returned page of contacts.
	Contacts []Contact `json:"contacts"`
	// NextCursor is the opaque cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total is the total count when requested via total=true.
	Total *int `json:"total,omitempty"`
}

// List returns a cursor-paginated page of contacts (GET /contacts/list).
func (s *ContactsService) List(ctx context.Context, params ContactListParams) (Page[Contact], *Response, error) {
	q := params.toQuery()
	if params.Scope != "" {
		q.Set("scope", params.Scope)
	}
	if params.Total != nil {
		q.Set("total", strconv.FormatBool(*params.Total))
	}
	var raw contactListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"contacts", "list"},
		query:        q,
		auth:         authInbox,
	}, &raw)
	return Page[Contact]{Items: raw.Contacts, NextCursor: raw.NextCursor, Total: raw.Total}, resp, err
}

// All returns an iterator over all contacts matching params (GET /contacts/list).
func (s *ContactsService) All(ctx context.Context, params ContactListParams) iter.Seq2[Contact, error] {
	return paginate(ctx, params.ListOptions, func(ctx context.Context, lo ListOptions) (Page[Contact], error) {
		p := params
		p.ListOptions = lo
		page, _, err := s.List(ctx, p)
		return page, err
	})
}

// Save saves or updates a contact in the address book (PUT /contacts).
// This operation is never retried automatically.
func (s *ContactsService) Save(ctx context.Context, params ContactSaveParams) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"contacts"},
		body:         params,
		auth:         authInbox,
	}, nil)
}

// Delete removes a contact from the address book (DELETE /contacts/{contact_id}).
// Warning: deletes the contact and is never retried automatically.
func (s *ContactsService) Delete(ctx context.Context, contactID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"contacts", contactID},
		auth:         authInbox,
	}, nil)
}
