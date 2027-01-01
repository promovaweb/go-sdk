package hubspot

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// Owner represents a HubSpot CRM owner (user or queue) that can be assigned to
// CRM records.
type Owner struct {
	// ID is the HubSpot owner identifier.
	ID string `json:"id"`
	// Email is the owner's email address, if available.
	Email string `json:"email,omitzero"`
	// Type is the owner type ("PERSON" or "QUEUE").
	Type string `json:"type"`
	// FirstName is the owner's first name.
	FirstName string `json:"firstName,omitzero"`
	// LastName is the owner's last name.
	LastName string `json:"lastName,omitzero"`
	// UserID is the HubSpot user ID for active users.
	UserID int64 `json:"userId,omitzero"`
	// UserIDIncludingInactive is the HubSpot user ID including deactivated users.
	UserIDIncludingInactive int64 `json:"userIdIncludingInactive,omitzero"`
	// CreatedAt is when the owner record was created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the owner record was last updated.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the owner is archived.
	Archived bool `json:"archived"`
	// Teams lists the HubSpot teams this owner belongs to.
	Teams []OwnerTeam `json:"teams,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes an [Owner] while preserving unknown fields in
// [Owner.Extra].
func (o *Owner) UnmarshalJSON(data []byte) error {
	type alias Owner
	return unmarshalWithExtra(data, (*alias)(o), &o.Extra)
}

// MarshalJSON encodes an [Owner] including any unknown fields in [Owner.Extra].
func (o Owner) MarshalJSON() ([]byte, error) {
	type alias Owner
	return marshalWithExtra(alias(o), o.Extra)
}

// OwnerTeam describes a HubSpot team membership for an [Owner].
type OwnerTeam struct {
	// ID is the team identifier.
	ID string `json:"id"`
	// Name is the team display name.
	Name string `json:"name"`
	// Primary reports whether this is the owner's primary team.
	Primary bool `json:"primary"`
}

// OwnerListParams configures query parameters for listing CRM owners.
type OwnerListParams struct {
	// Email filters owners by exact email address.
	Email string
	// After is the pagination cursor from [Page.NextCursor].
	After string
	// Limit is the maximum number of owners returned per page (up to 500).
	Limit int
	// Archived returns only archived owners when true.
	Archived bool
}

// toQuery encodes p into URL query parameters.
func (p OwnerListParams) toQuery() url.Values {
	q := ListOptions{Limit: p.Limit, After: p.After}.toQuery()
	if p.Email != "" {
		q.Set("email", p.Email)
	}
	if p.Archived {
		q.Set("archived", "true")
	}
	return q
}

// OwnerGetParams configures query parameters for retrieving a single CRM owner.
type OwnerGetParams struct {
	// IDProperty selects which identifier is passed as id ("id" or "userId").
	IDProperty string
	// Archived returns the owner even if archived when true.
	Archived bool
}

// toQuery encodes p into URL query parameters.
func (p OwnerGetParams) toQuery() url.Values {
	q := url.Values{}
	if p.IDProperty != "" {
		q.Set("idProperty", p.IDProperty)
	}
	if p.Archived {
		q.Set("archived", "true")
	}
	return q
}

// OwnersService provides read operations on HubSpot CRM owners.
type OwnersService struct {
	// client is the parent HubSpot API client.
	client *Client
}

// List returns a single cursor-paginated page of CRM owners.
func (s *OwnersService) List(ctx context.Context, params OwnerListParams) (Page[Owner], *Response, error) {
	var custVals []string
	if params.Email != "" {
		custVals = append(custVals, params.Email)
	}
	var out Page[Owner]
	resp, err := s.client.do(ctx, requestOptions{
		method:         http.MethodGet,
		pathSegments:   crmPath(s.client.versions.Owners, "owners"),
		query:          params.toQuery(),
		customerValues: custVals,
	}, &out)
	if err != nil {
		return Page[Owner]{}, resp, err
	}
	return out, resp, nil
}

// All returns an [iter.Seq2] iterator over all CRM owners matching params.
func (s *OwnersService) All(ctx context.Context, params OwnerListParams) iter.Seq2[Owner, error] {
	base := params
	return paginate(ctx, ListOptions{Limit: params.Limit, After: params.After}, func(ctx context.Context, opts ListOptions) (Page[Owner], error) {
		p := base
		p.Limit = opts.Limit
		p.After = opts.After
		page, _, err := s.List(ctx, p)
		return page, err
	})
}

// Get retrieves a single CRM owner by owner ID (or user ID when
// [OwnerGetParams.IDProperty] is "userId").
func (s *OwnersService) Get(ctx context.Context, id string, params OwnerGetParams) (Owner, *Response, error) {
	var out Owner
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: crmPath(s.client.versions.Owners, "owners", id),
		query:        params.toQuery(),
	}, &out)
	if err != nil {
		return Owner{}, resp, err
	}
	return out, resp, nil
}
