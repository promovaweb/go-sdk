package mautic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"strconv"
	"strings"
)

// Point adjustment operators accepted by Mautic contact point endpoints.
const (
	// PointOperatorPlus adds points to a contact or point group.
	PointOperatorPlus = "plus"
	// PointOperatorMinus subtracts points from a contact or point group.
	PointOperatorMinus = "minus"
	// PointOperatorSet sets a contact's point group score to an exact value.
	PointOperatorSet = "set"
	// PointOperatorDivide divides a contact's point group score.
	PointOperatorDivide = "divide"
	// PointOperatorTimes multiplies a contact's point group score.
	PointOperatorTimes = "times"
)

// DoNotContact represents a Do Not Contact entry attached to a [Contact].
type DoNotContact struct {
	// ID is the DNC entry identifier.
	ID FlexInt `json:"id"`
	// Reason is the Mautic DNC reason code (1 = unsubscribed, 2 = bounced, 3 = manual).
	Reason FlexInt `json:"reason"`
	// Comments holds optional explanatory comments.
	Comments string `json:"comments"`
	// Channel is the affected communication channel (e.g. "email", "sms").
	Channel string `json:"channel"`
	// ChannelID is the optional channel entity ID that triggered DNC.
	ChannelID FlexInt `json:"channelId"`
	// DateAdded is when the DNC record was created.
	DateAdded Timestamp `json:"dateAdded"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (d *DoNotContact) UnmarshalJSON(data []byte) error {
	type alias DoNotContact
	return unmarshalWithExtra(data, (*alias)(d), &d.Extra)
}

// DNCInput configures adding a contact to a Do Not Contact list.
type DNCInput struct {
	// Reason is the optional Mautic DNC reason code.
	Reason *int `json:"reason,omitempty"`
	// Comments is an optional comment explaining why DNC was added.
	Comments *string `json:"comments,omitempty"`
	// ChannelID is an optional channel entity ID associated with the DNC entry.
	ChannelID *int `json:"channelId,omitempty"`
}

// UTMTag represents a UTM tracking record attached to a [Contact].
type UTMTag struct {
	// ID is the UTM tag record identifier.
	ID FlexInt `json:"id"`
	// UTMCampaign is the utm_campaign value.
	UTMCampaign string `json:"utmCampaign"`
	// UTMContent is the utm_content value.
	UTMContent string `json:"utmContent"`
	// UTMMedium is the utm_medium value.
	UTMMedium string `json:"utmMedium"`
	// UTMSource is the utm_source value.
	UTMSource string `json:"utmSource"`
	// UTMTerm is the utm_term value.
	UTMTerm string `json:"utmTerm"`
	// URL is the landing page URL where the UTM tag was recorded.
	URL string `json:"url"`
	// Referer is the referring URL.
	Referer string `json:"referer"`
	// UserAgent is the visitor's User-Agent string.
	UserAgent string `json:"userAgent"`
	// RemoteHost is the visitor's remote host.
	RemoteHost string `json:"remoteHost"`
	// DateAdded is when the UTM tag was recorded.
	DateAdded Timestamp `json:"dateAdded"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (u *UTMTag) UnmarshalJSON(data []byte) error {
	type alias UTMTag
	return unmarshalWithExtra(data, (*alias)(u), &u.Extra)
}

// UTMTagInput holds fields for adding UTM tags to a contact.
type UTMTagInput struct {
	// UTMCampaign sets utm_campaign.
	UTMCampaign *string `json:"utm_campaign,omitempty"`
	// UTMContent sets utm_content.
	UTMContent *string `json:"utm_content,omitempty"`
	// UTMMedium sets utm_medium.
	UTMMedium *string `json:"utm_medium,omitempty"`
	// UTMSource sets utm_source.
	UTMSource *string `json:"utm_source,omitempty"`
	// UTMTerm sets utm_term.
	UTMTerm *string `json:"utm_term,omitempty"`
	// URL sets the landing URL.
	URL *string `json:"url,omitempty"`
	// Referer sets the referring URL.
	Referer *string `json:"referer,omitempty"`
	// UserAgent sets the visitor User-Agent.
	UserAgent *string `json:"useragent,omitempty"`
	// RemoteHost sets the visitor remote host.
	RemoteHost *string `json:"remotehost,omitempty"`
}

// PointsAdjustInput holds optional event metadata when adjusting contact points.
type PointsAdjustInput struct {
	// EventName is the label recorded in the contact's point history.
	EventName *string `json:"eventName,omitempty"`
	// ActionName is the action description recorded in the point history.
	ActionName *string `json:"actionName,omitempty"`
}

// ActivityEvent represents a single event in a contact's activity history.
type ActivityEvent struct {
	// Event is the event type identifier.
	Event string `json:"event"`
	// EventID is the unique event instance identifier.
	EventID string `json:"eventId"`
	// EventType is the human-readable event category.
	EventType string `json:"eventType"`
	// EventLabel is the display label for the event.
	EventLabel string `json:"eventLabel"`
	// Timestamp is when the activity occurred.
	Timestamp Timestamp `json:"timestamp"`
	// ContactID is the associated contact ID.
	ContactID FlexInt `json:"contactId"`
	// Details holds raw event-specific metadata.
	Details json.RawMessage `json:"details"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (a *ActivityEvent) UnmarshalJSON(data []byte) error {
	type alias ActivityEvent
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// ActivityResponse holds the response from contact activity endpoints.
type ActivityResponse struct {
	// Events is the list of activity events.
	Events ListMap[ActivityEvent] `json:"events"`
	// Total is the total number of matching events.
	Total FlexInt `json:"total"`
	// Types maps available event type keys to labels.
	Types json.RawMessage `json:"types"`
	// Filters echoes the applied query filters.
	Filters json.RawMessage `json:"filters"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (a *ActivityResponse) UnmarshalJSON(data []byte) error {
	type alias ActivityResponse
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// Contact represents a Mautic contact (lead) returned by the REST API v1.
type Contact struct {
	// ID is the contact identifier.
	ID FlexInt `json:"id"`
	// IsPublished indicates whether the contact is published.
	IsPublished bool `json:"isPublished"`
	// DateAdded is when the contact was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the contact was last updated.
	DateModified Timestamp `json:"dateModified"`
	// CreatedBy is the ID of the user who created the contact.
	CreatedBy FlexInt `json:"createdBy"`
	// CreatedByUser is the display name of the user who created the contact.
	CreatedByUser string `json:"createdByUser"`
	// ModifiedBy is the ID of the user who last modified the contact.
	ModifiedBy FlexInt `json:"modifiedBy"`
	// ModifiedByUser is the display name of the user who last modified the contact.
	ModifiedByUser string `json:"modifiedByUser"`
	// Points is the contact's total point score.
	Points FlexInt `json:"points"`
	// Color is the contact's badge color hex code.
	Color string `json:"color"`
	// Fields holds both grouped (Core/Social/Personal/Professional) and flat
	// (All) contact fields, including instance custom fields.
	Fields EntityFields `json:"fields"`
	// LastActive is the last recorded activity timestamp.
	LastActive Timestamp `json:"lastActive"`
	// Owner holds the owning user summary, if assigned.
	Owner *UserSummary `json:"owner"`
	// IPAddresses holds the list of tracked IP addresses for the contact.
	IPAddresses ListMap[IPAddress] `json:"ipAddresses"`
	// Tags is the list of tags attached to the contact.
	Tags ListMap[Tag] `json:"tags"`
	// UTMTags is the list of UTM tags recorded for the contact.
	UTMTags ListMap[UTMTag] `json:"utmtags"`
	// DoNotContact is the list of Do Not Contact entries for the contact.
	DoNotContact ListMap[DoNotContact] `json:"doNotContact"`
	// Stage holds the contact's lifecycle stage summary, if assigned.
	Stage *StageSummary `json:"stage"`
	// Extra preserves any undocumented top-level fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (c *Contact) UnmarshalJSON(data []byte) error {
	type alias Contact
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// ContactInput holds fields for creating, updating, or replacing a [Contact].
// Instance-specific custom fields can be supplied in CustomFields and are
// serialized at the root of the JSON payload as expected by Mautic.
type ContactInput struct {
	// ID is used in batch edit payloads to identify the target contact.
	ID *int `json:"id,omitempty"`
	// FirstName sets the contact's firstname field.
	FirstName *string `json:"firstname,omitempty"`
	// LastName sets the contact's lastname field.
	LastName *string `json:"lastname,omitempty"`
	// Email sets the contact's email field.
	Email *string `json:"email,omitempty"`
	// Phone sets the contact's phone field.
	Phone *string `json:"phone,omitempty"`
	// Mobile sets the contact's mobile field.
	Mobile *string `json:"mobile,omitempty"`
	// Company sets the contact's company name field.
	Company *string `json:"company,omitempty"`
	// Position sets the contact's job position field.
	Position *string `json:"position,omitempty"`
	// City sets the contact's city field.
	City *string `json:"city,omitempty"`
	// State sets the contact's state field.
	State *string `json:"state,omitempty"`
	// Country sets the contact's country field.
	Country *string `json:"country,omitempty"`
	// Zipcode sets the contact's postal code field.
	Zipcode *string `json:"zipcode,omitempty"`
	// Points sets the contact's initial or updated point total.
	Points *int `json:"points,omitempty"`
	// Owner sets the owning user ID.
	Owner *int `json:"owner,omitempty"`
	// Stage sets the lifecycle stage ID.
	Stage *int `json:"stage,omitempty"`
	// Tags adds or removes tags (prefix with "-" to remove a tag, e.g. "-old").
	Tags []string `json:"tags,omitempty"`
	// IPAddress associates an IP address string with the contact.
	IPAddress *string `json:"ipAddress,omitempty"`
	// LastActive sets the contact's lastActive timestamp string.
	LastActive *string `json:"lastActive,omitempty"`
	// OverwriteWithBlank controls whether empty values overwrite existing fields
	// when Mautic merges a contact by unique identifier.
	OverwriteWithBlank *bool `json:"overwriteWithBlank,omitempty"`
	// CustomFields holds arbitrary instance-defined custom fields flattened into
	// the root JSON object on marshal.
	CustomFields map[string]any `json:"-"`
}

// MarshalJSON implements [json.Marshaler], flattening CustomFields into the
// root JSON object alongside standard contact fields.
func (c ContactInput) MarshalJSON() ([]byte, error) {
	type alias ContactInput
	return marshalWithCustomFields(alias(c), c.CustomFields)
}

// ContactsService provides access to Mautic contact endpoints.
type ContactsService struct {
	// crud implements the 10 standard contact routes.
	crud entityCRUD[Contact, ContactInput]
	// client is the owning HTTP client for custom contact routes.
	client *Client
}

// newContactsService constructs a [ContactsService] bound to c.
func newContactsService(c *Client) *ContactsService {
	return &ContactsService{
		crud: entityCRUD[Contact, ContactInput]{
			client:      c,
			basePath:    []string{"api", "contacts"},
			singularKey: "contact",
			pluralKey:   "contacts",
			codec:       contactCodec(),
		},
		client: c,
	}
}

// List returns a single page of contacts matching opts.
func (s *ContactsService) List(ctx context.Context, opts ListOptions) (Page[Contact], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all contacts matching opts.
func (s *ContactsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Contact, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single contact by ID.
func (s *ContactsService) Get(ctx context.Context, id int) (Contact, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new contact (or merges by unique identifier per Mautic rules).
func (s *ContactsService) Create(ctx context.Context, in ContactInput) (Contact, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates up to api_batch_max_limit (default 200) contacts in one request.
func (s *ContactsService) BatchCreate(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of contact id.
//
// WARNING: Mautic PUT clears any fields omitted from the payload and creates a
// new contact if id does not exist. Use [ContactsService.Update] (PATCH) for
// partial edits. This operation is never retried automatically.
func (s *ContactsService) Replace(ctx context.Context, id int, in ContactInput) (Contact, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to contact id without clearing omitted fields.
func (s *ContactsService) Update(ctx context.Context, id int, in ContactInput) (Contact, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple contacts.
//
// WARNING: Mautic PUT clears omitted fields and creates records when IDs do
// not exist. Prefer [ContactsService.BatchUpdate] (PATCH) for partial edits.
func (s *ContactsService) BatchReplace(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple contacts.
func (s *ContactsService) BatchUpdate(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes contact id. This operation is never retried automatically.
func (s *ContactsService) Delete(ctx context.Context, id int) (Contact, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all contacts listed in ids.
//
// WARNING: Permanently deletes multiple contacts and is never retried automatically.
func (s *ContactsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Contact], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// AddDNC adds contact id to the Do Not Contact list for channel (e.g. "email", "sms").
func (s *ContactsService) AddDNC(ctx context.Context, id int, channel string, in *DNCInput) (Contact, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Contact{}, nil, err
	}
	if strings.TrimSpace(channel) == "" || strings.ContainsAny(channel, "/\\?#") || strings.Contains(channel, "..") {
		return Contact{}, nil, errors.New("mautic: channel must not be empty or contain path separators")
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "contacts", idStr, "dnc", channel, "add"},
		body:         in,
	}, &raw)
	if err != nil {
		return Contact{}, resp, err
	}
	return decodeSingleEntity[Contact](raw, "contact", resp, true)
}

// RemoveDNC removes contact id from the Do Not Contact list for channel.
func (s *ContactsService) RemoveDNC(ctx context.Context, id int, channel string) (Contact, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Contact{}, nil, err
	}
	if strings.TrimSpace(channel) == "" || strings.ContainsAny(channel, "/\\?#") || strings.Contains(channel, "..") {
		return Contact{}, nil, errors.New("mautic: channel must not be empty or contain path separators")
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "contacts", idStr, "dnc", channel, "remove"},
	}, &raw)
	if err != nil {
		return Contact{}, resp, err
	}
	return decodeSingleEntity[Contact](raw, "contact", resp, true)
}

// AddUTM attaches a UTM tag entry to contact id.
func (s *ContactsService) AddUTM(ctx context.Context, id int, in UTMTagInput) (Contact, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Contact{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "contacts", idStr, "utm", "add"},
		body:         in,
	}, &raw)
	if err != nil {
		return Contact{}, resp, err
	}
	return decodeSingleEntity[Contact](raw, "contact", resp, true)
}

// RemoveUTM permanently removes UTM tag utmID from contact id. This operation
// is never retried automatically.
func (s *ContactsService) RemoveUTM(ctx context.Context, id, utmID int) (Contact, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Contact{}, nil, err
	}
	utmStr, err := formatEntityID(utmID)
	if err != nil {
		return Contact{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "contacts", idStr, "utm", utmStr, "remove"},
	}, &raw)
	if err != nil {
		return Contact{}, resp, err
	}
	return decodeSingleEntity[Contact](raw, "contact", resp, true)
}

// AdjustPoints adjusts contact leadID's points using operator ("plus" or "minus")
// by delta. This operation is never retried automatically.
func (s *ContactsService) AdjustPoints(ctx context.Context, leadID int, operator string, delta int, in *PointsAdjustInput) (SuccessResponse, *Response, error) {
	idStr, err := formatEntityID(leadID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	if operator != PointOperatorPlus && operator != PointOperatorMinus {
		return SuccessResponse{}, nil, fmt.Errorf("mautic: invalid point operator %q (want plus or minus)", operator)
	}
	if delta < 0 {
		return SuccessResponse{}, nil, errors.New("mautic: point delta must be non-negative")
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "contacts", idStr, "points", operator, strconv.Itoa(delta)},
		body:         in,
	}, &out)
	return out, resp, err
}

// ListPointGroups lists all point group scores for contactID.
func (s *ContactsService) ListPointGroups(ctx context.Context, contactID int) (Page[PointGroupScore], *Response, error) {
	idStr, err := formatEntityID(contactID)
	if err != nil {
		return Page[PointGroupScore]{}, nil, err
	}
	var env pointGroupScoresPageEnvelope
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", idStr, "points", "groups"},
	}, &env)
	if err != nil {
		return Page[PointGroupScore]{}, resp, err
	}
	return Page[PointGroupScore]{Total: int(env.Total), Items: []PointGroupScore(env.GroupScores)}, resp, nil
}

// GetPointGroup retrieves a single point group score for contactID and groupID.
func (s *ContactsService) GetPointGroup(ctx context.Context, contactID, groupID int) (PointGroupScore, *Response, error) {
	cidStr, err := formatEntityID(contactID)
	if err != nil {
		return PointGroupScore{}, nil, err
	}
	gidStr, err := formatEntityID(groupID)
	if err != nil {
		return PointGroupScore{}, nil, err
	}
	var raw json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", cidStr, "points", "groups", gidStr},
	}, &raw)
	if err != nil {
		return PointGroupScore{}, resp, err
	}
	return decodeSingleWithCodec(raw, "groupScore", func(b []byte) (*PointGroupScore, error) {
		var env pointGroupScoreSingleEnvelope
		err := json.Unmarshal(b, &env)
		return env.GroupScore, err
	}, resp, false)
}

// AdjustPointGroup adjusts a contact's score in groupID using operator
// ("plus", "minus", "set", "divide", or "times") and value.
func (s *ContactsService) AdjustPointGroup(ctx context.Context, contactID, groupID int, operator string, value int, in *PointsAdjustInput) (PointGroupScore, *Response, error) {
	cidStr, err := formatEntityID(contactID)
	if err != nil {
		return PointGroupScore{}, nil, err
	}
	gidStr, err := formatEntityID(groupID)
	if err != nil {
		return PointGroupScore{}, nil, err
	}
	switch operator {
	case PointOperatorPlus, PointOperatorMinus, PointOperatorSet, PointOperatorDivide, PointOperatorTimes:
	default:
		return PointGroupScore{}, nil, fmt.Errorf("mautic: invalid point group operator %q", operator)
	}
	var raw json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "contacts", cidStr, "points", "groups", gidStr, operator, strconv.Itoa(value)},
		body:         in,
	}, &raw)
	if err != nil {
		return PointGroupScore{}, resp, err
	}
	return decodeSingleWithCodec(raw, "groupScore", func(b []byte) (*PointGroupScore, error) {
		var env pointGroupScoreSingleEnvelope
		err := json.Unmarshal(b, &env)
		return env.GroupScore, err
	}, resp, true)
}

// Activity retrieves the activity history for contact id.
func (s *ContactsService) Activity(ctx context.Context, id int, opts ListOptions) (ActivityResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return ActivityResponse{}, nil, err
	}
	var out ActivityResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", idStr, "activity"},
		query:        opts.toQuery(),
	}, &out)
	return out, resp, err
}

// AllActivity retrieves the activity history across all contacts.
func (s *ContactsService) AllActivity(ctx context.Context, opts ListOptions) (ActivityResponse, *Response, error) {
	var out ActivityResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", "activity"},
		query:        opts.toQuery(),
	}, &out)
	return out, resp, err
}

// Notes lists notes attached to contact id.
func (s *ContactsService) Notes(ctx context.Context, id int, opts ListOptions) (Page[Note], *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Page[Note]{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", idStr, "notes"},
		query:        opts.toQuery(),
	}, &raw)
	if err != nil {
		return Page[Note]{}, resp, err
	}
	return decodeEntityPage[Note](raw, "notes", resp)
}

// Segments lists segments to which contact id belongs.
func (s *ContactsService) Segments(ctx context.Context, id int) (Page[Segment], *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Page[Segment]{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", idStr, "segments"},
	}, &raw)
	if err != nil {
		return Page[Segment]{}, resp, err
	}
	return decodeEntityPage[Segment](raw, "lists", resp)
}

// Campaigns lists campaigns to which contact id belongs.
func (s *ContactsService) Campaigns(ctx context.Context, id int) (Page[Campaign], *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Page[Campaign]{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", idStr, "campaigns"},
	}, &raw)
	if err != nil {
		return Page[Campaign]{}, resp, err
	}
	return decodeEntityPage[Campaign](raw, "campaigns", resp)
}

// Companies lists companies associated with contact id.
func (s *ContactsService) Companies(ctx context.Context, id int) (Page[Company], *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Page[Company]{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", idStr, "companies"},
	}, &raw)
	if err != nil {
		return Page[Company]{}, resp, err
	}
	return decodeEntityPage[Company](raw, "companies", resp)
}

// Devices lists tracked devices belonging to contact id.
func (s *ContactsService) Devices(ctx context.Context, id int) (Page[Device], *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return Page[Device]{}, nil, err
	}
	var raw map[string]json.RawMessage
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", idStr, "devices"},
	}, &raw)
	if err != nil {
		return Page[Device]{}, resp, err
	}
	return decodeEntityPage[Device](raw, "devices", resp)
}

// ListOwners lists Mautic users eligible to own contacts.
func (s *ContactsService) ListOwners(ctx context.Context) ([]User, *Response, error) {
	var items ListMap[User]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", "list", "owners"},
	}, &items)
	return []User(items), resp, err
}

// ListFields lists available contact fields via the contacts shortcut route.
func (s *ContactsService) ListFields(ctx context.Context) ([]Field, *Response, error) {
	var items ListMap[Field]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", "list", "fields"},
	}, &items)
	return []Field(items), resp, err
}

// ListSegments lists segments via the legacy /api/contacts/list/segments route.
func (s *ContactsService) ListSegments(ctx context.Context) ([]Segment, *Response, error) {
	var items ListMap[Segment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "contacts", "list", "segments"},
	}, &items)
	return []Segment(items), resp, err
}
