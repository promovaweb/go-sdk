package chatwoot

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// ContactsService handles Application API contact endpoints
// (/api/v1/accounts/{account_id}/contacts).
type ContactsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// ContactInbox links a [Contact] to an inbox via a channel-specific source_id.
type ContactInbox struct {
	// SourceID is the channel-specific contact identifier (for example, phone or widget source_id).
	SourceID string `json:"source_id,omitempty"`
	// Inbox holds the inbox metadata associated with this link.
	Inbox *Inbox `json:"inbox,omitempty"`
}

// ContactAdditionalAttributes holds structured geolocation and profile
// attributes returned on a [Contact].
type ContactAdditionalAttributes struct {
	// City is the contact's city name.
	City string `json:"city,omitempty"`
	// Country is the contact's country name.
	Country string `json:"country,omitempty"`
	// CountryCode is the ISO country code when present.
	CountryCode string `json:"country_code,omitempty"`
	// CreatedAtIP is the IP address recorded when the contact was created.
	CreatedAtIP string `json:"created_at_ip,omitempty"`
}

// Contact represents a Chatwoot contact record.
type Contact struct {
	// ID is the numeric contact identifier.
	ID int64 `json:"id"`
	// Name is the contact's full name.
	Name string `json:"name,omitempty"`
	// Email is the contact's email address.
	Email string `json:"email,omitempty"`
	// PhoneNumber is the contact's E.164 phone number.
	PhoneNumber string `json:"phone_number,omitempty"`
	// Identifier is an optional external unique identifier for the contact.
	Identifier string `json:"identifier,omitempty"`
	// Thumbnail is the avatar image URL.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Blocked reports whether the contact is blocked.
	Blocked bool `json:"blocked,omitempty"`
	// AvailabilityStatus is the contact's online status.
	AvailabilityStatus string `json:"availability_status,omitempty"`
	// Type is the contact resource type returned in message-list metadata (for example, "contact").
	Type string `json:"type,omitempty"`
	// AdditionalAttributes holds structured channel and geolocation metadata.
	AdditionalAttributes *ContactAdditionalAttributes `json:"additional_attributes,omitempty"`
	// CustomAttributes holds user-defined custom attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// ContactInboxes lists inbox associations for this contact.
	ContactInboxes []ContactInbox `json:"contact_inboxes,omitempty"`
	// CreatedAt is when the contact was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// LastActivityAt is when the contact was last active.
	LastActivityAt Timestamp `json:"last_activity_at,omitzero"`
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

// ContactListOptions configures [ContactsService.List] and [ContactsService.All].
type ContactListOptions struct {
	// Page is the 1-based page number.
	Page int
	// Sort orders results (for example, "name", "-last_activity_at").
	Sort string
}

// ContactCreate holds input fields for [ContactsService.Create].
type ContactCreate struct {
	// InboxID associates the new contact with an inbox (required by Chatwoot).
	InboxID int64 `json:"inbox_id"`
	// Name is the contact's display name.
	Name *string `json:"name,omitempty"`
	// Email is the contact's email address.
	Email *string `json:"email,omitempty"`
	// PhoneNumber is the contact's E.164 phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// Identifier is an optional external unique identifier.
	Identifier *string `json:"identifier,omitempty"`
	// Avatar sets an avatar payload or URL.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL sets an avatar image from a remote URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// Blocked marks the contact as blocked when true.
	Blocked *bool `json:"blocked,omitempty"`
	// AdditionalAttributes stores extra channel metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes stores custom attribute values.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// ContactUpdate holds partial update fields for [ContactsService.Update].
type ContactUpdate struct {
	// Name updates the contact's display name.
	Name *string `json:"name,omitempty"`
	// Email updates the contact's email address.
	Email *string `json:"email,omitempty"`
	// PhoneNumber updates the contact's E.164 phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// Identifier updates the external unique identifier.
	Identifier *string `json:"identifier,omitempty"`
	// Avatar updates the contact's avatar payload or URL.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL updates the contact's avatar image URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// Blocked updates the contact's blocked flag.
	Blocked *bool `json:"blocked,omitempty"`
	// AdditionalAttributes updates extra channel metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes updates custom attribute values.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// ContactSearchOptions configures [ContactsService.Search].
type ContactSearchOptions struct {
	// Query is the search text matched against name, email, phone, and identifier.
	Query string
	// Page is the 1-based page number.
	Page int
	// Sort orders search results.
	Sort string
	// IncludeContactInboxes requests inbox details when true.
	IncludeContactInboxes bool
}

// FilterCondition describes a single filter predicate used by Chatwoot filter
// endpoints for contacts and conversations.
type FilterCondition struct {
	// AttributeKey is the attribute being filtered (for example, "email" or "status").
	AttributeKey string `json:"attribute_key"`
	// AttributeModel optionally identifies the attribute model (for example, "standard" or "custom").
	AttributeModel *string `json:"attribute_model,omitempty"`
	// CustomAttributeType optionally identifies the custom attribute value type.
	CustomAttributeType *string `json:"custom_attribute_type,omitempty"`
	// FilterOperator is the comparison operator (for example, "equal_to", "contains").
	FilterOperator string `json:"filter_operator"`
	// Values holds the comparison values.
	Values []any `json:"values"`
	// QueryOperator combines this condition with the next ("AND" or "OR").
	QueryOperator string `json:"query_operator,omitempty"`
	// Timezone is an optional IANA timezone for date filters (defaults to UTC).
	Timezone string `json:"timezone,omitempty"`
}

// FilterRequest wraps filter predicates for POST .../filter endpoints.
type FilterRequest struct {
	// Payload is the ordered list of filter conditions.
	Payload []FilterCondition `json:"payload"`
}

// ContactCreateInboxRequest links a contact to an inbox.
type ContactCreateInboxRequest struct {
	// InboxID is the target inbox identifier.
	InboxID int64 `json:"inbox_id"`
	// SourceID is an optional channel-specific source identifier.
	SourceID string `json:"source_id,omitempty"`
}

// ContactMergeRequest merges MergeContactID into BaseContactID.
type ContactMergeRequest struct {
	// BaseContactID is the surviving contact that receives merged data.
	BaseContactID int64 `json:"base_contact_id"`
	// MergeContactID is the duplicate contact that is merged and removed.
	MergeContactID int64 `json:"mergee_contact_id"`
}

// ContactExportRequest configures an asynchronous contact CSV export.
type ContactExportRequest struct {
	// ColumnNames limits the exported CSV columns when non-empty.
	ColumnNames []string `json:"column_names,omitempty"`
	// Label filters exported contacts by label when non-empty.
	Label string `json:"label,omitempty"`
	// Payload applies advanced filter conditions when non-empty.
	Payload []FilterCondition `json:"payload,omitempty"`
	// DataType optionally specifies the export data type (for example, "contacts").
	DataType string `json:"data_type,omitempty"`
	// ScopeName optionally names the export scope.
	ScopeName string `json:"scope_name,omitempty"`
}

// contactsMeta holds pagination metadata returned by contact list/search/filter endpoints.
type contactsMeta struct {
	// Count is the total number of matching contacts.
	Count int `json:"count"`
	// CurrentPage is the current page number (string or integer in Chatwoot).
	CurrentPage json.RawMessage `json:"current_page"`
}

// contactsListResponse is the JSON envelope for contact list/search/filter responses.
type contactsListResponse struct {
	// Meta contains pagination metadata.
	Meta contactsMeta `json:"meta"`
	// Payload contains the contacts on the current page.
	Payload []Contact `json:"payload"`
}

// contactDetailResponse unwraps single-contact responses where Chatwoot wraps
// the contact under "payload" or "payload.contact".
type contactDetailResponse struct {
	// Payload holds either a Contact object directly or {"contact": Contact}.
	Payload json.RawMessage `json:"payload"`
}

// decodeContactDetail decodes a single [Contact] from Chatwoot's response shapes.
func decodeContactDetail(raw json.RawMessage) (Contact, error) {
	if len(raw) == 0 {
		return Contact{}, nil
	}
	var wrapper struct {
		// Contact holds the nested contact when returned by POST /contacts.
		Contact *Contact `json:"contact"`
	}
	if err := json.Unmarshal(raw, &wrapper); err == nil && wrapper.Contact != nil {
		return *wrapper.Contact, nil
	}
	var c Contact
	if err := json.Unmarshal(raw, &c); err != nil {
		return Contact{}, err
	}
	return c, nil
}

// List returns a page of contacts in accountID (GET /api/v1/accounts/{account_id}/contacts).
func (s *ContactsService) List(ctx context.Context, accountID int64, opts ContactListOptions) (Page[Contact], *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Page[Contact]{}, nil, err
	}
	q := url.Values{}
	applyPage(q, opts.Page)
	if opts.Sort != "" {
		q.Set("sort", opts.Sort)
	}
	var env contactsListResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts"},
		query:        q,
	}, &env)
	if err != nil {
		return Page[Contact]{}, resp, err
	}
	return buildContactPage(opts.Page, env), resp, nil
}

// All returns an iterator over all contacts in accountID across pages.
func (s *ContactsService) All(ctx context.Context, accountID int64, opts ContactListOptions) iter.Seq2[Contact, error] {
	return paginatePages(ctx, opts.Page, func(ctx context.Context, pageNum int) (Page[Contact], error) {
		cur := opts
		cur.Page = pageNum
		p, _, err := s.List(ctx, accountID, cur)
		return p, err
	})
}

// Create creates a new contact in accountID (POST /api/v1/accounts/{account_id}/contacts).
// This write operation is never retried automatically on failure.
func (s *ContactsService) Create(ctx context.Context, accountID int64, in ContactCreate) (Contact, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Contact{}, nil, err
	}
	var env contactDetailResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts"},
		body:         in,
	}, &env)
	if err != nil {
		return Contact{}, resp, err
	}
	contact, err := decodeContactDetail(env.Payload)
	if err != nil {
		return Contact{}, resp, err
	}
	return contact, resp, nil
}

// Get retrieves a single contact by contactID (GET /api/v1/accounts/{account_id}/contacts/{id}).
func (s *ContactsService) Get(ctx context.Context, accountID, contactID int64) (Contact, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Contact{}, nil, err
	}
	idSeg, err := formatID("contact_id", contactID)
	if err != nil {
		return Contact{}, nil, err
	}
	var env contactDetailResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", idSeg},
	}, &env)
	if err != nil {
		return Contact{}, resp, err
	}
	contact, err := decodeContactDetail(env.Payload)
	if err != nil {
		return Contact{}, resp, err
	}
	return contact, resp, nil
}

// Update modifies a contact (PUT /api/v1/accounts/{account_id}/contacts/{id}).
// Chatwoot may return either 200 with the updated contact or 204 with an empty
// body; both are accepted. This write operation is never retried automatically.
func (s *ContactsService) Update(ctx context.Context, accountID, contactID int64, in ContactUpdate) (Contact, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Contact{}, nil, err
	}
	idSeg, err := formatID("contact_id", contactID)
	if err != nil {
		return Contact{}, nil, err
	}
	var env contactDetailResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPut,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "contacts", idSeg},
		body:           in,
		allowEmptyBody: true,
	}, &env)
	if err != nil {
		return Contact{}, resp, err
	}
	contact, err := decodeContactDetail(env.Payload)
	if err != nil {
		return Contact{}, resp, err
	}
	return contact, resp, nil
}

// Delete permanently removes a contact (DELETE /api/v1/accounts/{account_id}/contacts/{id}).
// WARNING: This destructive operation permanently deletes data and is never
// retried automatically on failure.
func (s *ContactsService) Delete(ctx context.Context, accountID, contactID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("contact_id", contactID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", idSeg},
	}, nil)
}

// Search searches contacts by query string (GET /api/v1/accounts/{account_id}/contacts/search).
func (s *ContactsService) Search(ctx context.Context, accountID int64, opts ContactSearchOptions) (Page[Contact], *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Page[Contact]{}, nil, err
	}
	if err = requireNonEmpty("query", opts.Query); err != nil {
		return Page[Contact]{}, nil, err
	}
	q := url.Values{}
	q.Set("q", opts.Query)
	applyPage(q, opts.Page)
	if opts.Sort != "" {
		q.Set("sort", opts.Sort)
	}
	if opts.IncludeContactInboxes {
		q.Set("include_contact_inboxes", "true")
	}
	var env contactsListResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", "search"},
		query:        q,
	}, &env)
	if err != nil {
		return Page[Contact]{}, resp, err
	}
	return buildContactPage(opts.Page, env), resp, nil
}

// Filter queries contacts using structured filter conditions
// (POST /api/v1/accounts/{account_id}/contacts/filter).
func (s *ContactsService) Filter(ctx context.Context, accountID int64, req FilterRequest, opts PageOptions) (Page[Contact], *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Page[Contact]{}, nil, err
	}
	q := url.Values{}
	applyPage(q, opts.Page)
	var env contactsListResponse
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", "filter"},
		query:        q,
		body:         req,
	}, &env)
	if err != nil {
		return Page[Contact]{}, resp, err
	}
	return buildContactPage(opts.Page, env), resp, nil
}

// FilterAll returns an iterator over all contacts matching req across pages.
func (s *ContactsService) FilterAll(ctx context.Context, accountID int64, req FilterRequest, opts PageOptions) iter.Seq2[Contact, error] {
	return paginatePages(ctx, opts.Page, func(ctx context.Context, pageNum int) (Page[Contact], error) {
		p, _, err := s.Filter(ctx, accountID, req, PageOptions{Page: pageNum})
		return p, err
	})
}

// Conversations lists conversations belonging to contactID
// (GET /api/v1/accounts/{account_id}/contacts/{id}/conversations).
func (s *ContactsService) Conversations(ctx context.Context, accountID, contactID int64) ([]Conversation, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	idSeg, err := formatID("contact_id", contactID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the contact's conversations.
		Payload []Conversation `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", idSeg, "conversations"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// ContactableInboxes returns inboxes where contactID can be reached
// (GET /api/v1/accounts/{account_id}/contacts/{id}/contactable_inboxes).
func (s *ContactsService) ContactableInboxes(ctx context.Context, accountID, contactID int64) ([]ContactInbox, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	idSeg, err := formatID("contact_id", contactID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds contactable inbox entries.
		Payload []ContactInbox `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", idSeg, "contactable_inboxes"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// CreateInbox associates contactID with an inbox
// (POST /api/v1/accounts/{account_id}/contacts/{id}/contact_inboxes).
// This write operation is never retried automatically on failure.
func (s *ContactsService) CreateInbox(ctx context.Context, accountID, contactID int64, in ContactCreateInboxRequest) (ContactInbox, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return ContactInbox{}, nil, err
	}
	idSeg, err := formatID("contact_id", contactID)
	if err != nil {
		return ContactInbox{}, nil, err
	}
	var out ContactInbox
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", idSeg, "contact_inboxes"},
		body:         in,
	}, &out)
	if err != nil {
		return ContactInbox{}, resp, err
	}
	return out, resp, nil
}

// Merge merges MergeContactID into BaseContactID
// (POST /api/v1/accounts/{account_id}/actions/contact_merge).
// WARNING: This destructive operation removes the merged duplicate contact and
// is never retried automatically on failure.
func (s *ContactsService) Merge(ctx context.Context, accountID int64, in ContactMergeRequest) (Contact, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Contact{}, nil, err
	}
	var out Contact
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "actions", "contact_merge"},
		body:         in,
	}, &out)
	if err != nil {
		return Contact{}, resp, err
	}
	return out, resp, nil
}

// ListLabels returns the label names assigned to contactID
// (GET /api/v1/accounts/{account_id}/contacts/{id}/labels).
func (s *ContactsService) ListLabels(ctx context.Context, accountID, contactID int64) ([]string, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	idSeg, err := formatID("contact_id", contactID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the label titles.
		Payload []string `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", idSeg, "labels"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// SetLabels overwrites the labels assigned to contactID
// (POST /api/v1/accounts/{account_id}/contacts/{id}/labels).
// This write operation is never retried automatically on failure.
func (s *ContactsService) SetLabels(ctx context.Context, accountID, contactID int64, labels []string) ([]string, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	idSeg, err := formatID("contact_id", contactID)
	if err != nil {
		return nil, nil, err
	}
	if labels == nil {
		labels = []string{}
	}
	var env struct {
		// Payload holds the resulting label titles.
		Payload []string `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "contacts", idSeg, "labels"},
		body:         map[string][]string{"labels": labels},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// Export queues a contact export job
// (POST /api/v1/accounts/{account_id}/contacts/export).
// This write operation is never retried automatically on failure.
func (s *ContactsService) Export(ctx context.Context, accountID int64, in ContactExportRequest) (DataExport, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return DataExport{}, nil, err
	}
	var out DataExport
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "contacts", "export"},
		body:           in,
		allowEmptyBody: true,
	}, &out)
	if err != nil {
		return DataExport{}, resp, err
	}
	return out, resp, nil
}

// RerunExport queues a rerun of a previous contact export
// (POST /api/v1/accounts/{account_id}/data_exports/{id}/rerun).
// This write operation is never retried automatically on failure.
func (s *ContactsService) RerunExport(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return DataExport{}, nil, err
	}
	idSeg, err := formatID("export_id", exportID)
	if err != nil {
		return DataExport{}, nil, err
	}
	var out DataExport
	resp, err := s.transport.do(ctx, requestOptions{
		method:         http.MethodPost,
		pathSegments:   []string{"api", "v1", "accounts", accSeg, "data_exports", idSeg, "rerun"},
		allowEmptyBody: true,
	}, &out)
	if err != nil {
		return DataExport{}, resp, err
	}
	return out, resp, nil
}

// buildContactPage converts a Chatwoot contacts list envelope into a [Page].
func buildContactPage(requestedPage int, env contactsListResponse) Page[Contact] {
	page := requestedPage
	if page < 1 {
		page = 1
	}
	if cur := parsePageNumber(env.Meta.CurrentPage); cur > 0 {
		page = cur
	}
	const defaultPageSize = 15
	hasMore := len(env.Payload) > 0 && env.Meta.Count > page*defaultPageSize
	return Page[Contact]{
		Items:      env.Payload,
		Page:       page,
		TotalCount: env.Meta.Count,
		HasMore:    hasMore,
	}
}

// parsePageNumber parses a JSON number or numeric string representing a page.
func parsePageNumber(raw json.RawMessage) int {
	if len(raw) == 0 {
		return 0
	}
	var n int
	if json.Unmarshal(raw, &n) == nil && n > 0 {
		return n
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		if parsed, err := strconv.Atoi(s); err == nil && parsed > 0 {
			return parsed
		}
	}
	return 0
}
