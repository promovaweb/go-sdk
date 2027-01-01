package mautic

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
)

// Segment represents a Mautic contact segment (list).
type Segment struct {
	// ID is the segment identifier.
	ID FlexInt `json:"id"`
	// Name is the internal segment name.
	Name string `json:"name"`
	// PublicName is the public-facing segment name.
	PublicName string `json:"publicName"`
	// Alias is the URL-friendly segment alias.
	Alias string `json:"alias"`
	// Description is the segment description.
	Description string `json:"description"`
	// IsPublished indicates whether the segment is published.
	IsPublished bool `json:"isPublished"`
	// IsGlobal indicates whether the segment is shared globally.
	IsGlobal bool `json:"isGlobal"`
	// IsPreferenceCenter indicates whether the segment appears in the preference center.
	IsPreferenceCenter bool `json:"isPreferenceCenter"`
	// Filters holds the segment filter rules.
	Filters ListMap[FilterRule] `json:"filters"`
	// Category holds the segment category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the segment was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the segment was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (s *Segment) UnmarshalJSON(data []byte) error {
	type alias Segment
	return unmarshalWithExtra(data, (*alias)(s), &s.Extra)
}

// SegmentInput holds fields for creating, updating, or replacing a [Segment].
type SegmentInput struct {
	// ID is used in batch edit payloads to identify the target segment.
	ID *int `json:"id,omitempty"`
	// Name sets the internal segment name.
	Name *string `json:"name,omitempty"`
	// PublicName sets the public-facing segment name.
	PublicName *string `json:"publicName,omitempty"`
	// Alias sets the segment alias.
	Alias *string `json:"alias,omitempty"`
	// Description sets the segment description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the segment is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// IsGlobal sets whether the segment is global.
	IsGlobal *bool `json:"isGlobal,omitempty"`
	// IsPreferenceCenter sets whether the segment appears in the preference center.
	IsPreferenceCenter *bool `json:"isPreferenceCenter,omitempty"`
	// Filters sets the segment filter rules.
	Filters []FilterRule `json:"filters,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}

// SegmentAddContactsInput holds contact IDs for adding multiple contacts to a segment.
type SegmentAddContactsInput struct {
	// IDs is the list of contact IDs to add to the segment.
	IDs []int `json:"ids"`
}

// SegmentAddContactsResponse holds the result of adding multiple contacts to a segment.
type SegmentAddContactsResponse struct {
	// Success reports whether the batch add succeeded overall.
	Success bool `json:"success"`
	// Details holds per-contact status details returned by Mautic.
	Details json.RawMessage `json:"details"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (r *SegmentAddContactsResponse) UnmarshalJSON(data []byte) error {
	type alias SegmentAddContactsResponse
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// SegmentsService provides access to Mautic segment endpoints.
type SegmentsService struct {
	// crud implements the 10 standard segment routes.
	crud entityCRUD[Segment, SegmentInput]
	// client is the owning HTTP client for custom segment routes.
	client *Client
}

// newSegmentsService constructs a [SegmentsService] bound to c.
func newSegmentsService(c *Client) *SegmentsService {
	return &SegmentsService{
		crud: entityCRUD[Segment, SegmentInput]{
			client:      c,
			basePath:    []string{"api", "segments"},
			singularKey: "list",
			pluralKey:   "lists",
			codec:       segmentCodec(),
		},
		client: c,
	}
}

// List returns a single page of segments matching opts.
func (s *SegmentsService) List(ctx context.Context, opts ListOptions) (Page[Segment], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all segments matching opts.
func (s *SegmentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Segment, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single segment by ID.
func (s *SegmentsService) Get(ctx context.Context, id int) (Segment, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new segment.
func (s *SegmentsService) Create(ctx context.Context, in SegmentInput) (Segment, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple segments in one request.
func (s *SegmentsService) BatchCreate(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of segment id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new segment if id
// does not exist. Prefer [SegmentsService.Update] (PATCH) for partial edits.
func (s *SegmentsService) Replace(ctx context.Context, id int, in SegmentInput) (Segment, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to segment id.
func (s *SegmentsService) Update(ctx context.Context, id int, in SegmentInput) (Segment, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple segments.
//
// WARNING: Mautic PUT clears omitted fields and creates records when IDs do
// not exist. Prefer [SegmentsService.BatchUpdate] (PATCH) for partial edits.
func (s *SegmentsService) BatchReplace(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple segments.
func (s *SegmentsService) BatchUpdate(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes segment id. Never retried automatically.
func (s *SegmentsService) Delete(ctx context.Context, id int) (Segment, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all segments listed in ids. Never retried automatically.
func (s *SegmentsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Segment], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// AddContact adds contact leadID to segment id.
func (s *SegmentsService) AddContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	leadStr, err := formatEntityID(leadID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "segments", idStr, "contact", leadStr, "add"},
	}, &out)
	return out, resp, err
}

// AddContacts adds multiple contacts to segment id in a single request.
func (s *SegmentsService) AddContacts(ctx context.Context, id int, in SegmentAddContactsInput) (SegmentAddContactsResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SegmentAddContactsResponse{}, nil, err
	}
	if len(in.IDs) == 0 {
		return SegmentAddContactsResponse{}, nil, errors.New("mautic: contact ids must not be empty")
	}
	var out SegmentAddContactsResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "segments", idStr, "contacts", "add"},
		body:         in,
	}, &out)
	return out, resp, err
}

// RemoveContact removes contact leadID from segment id.
func (s *SegmentsService) RemoveContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error) {
	idStr, err := formatEntityID(id)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	leadStr, err := formatEntityID(leadID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "segments", idStr, "contact", leadStr, "remove"},
	}, &out)
	return out, resp, err
}

// Company represents a Mautic company record.
type Company struct {
	// ID is the company identifier.
	ID FlexInt `json:"id"`
	// Score is the company score.
	Score FlexInt `json:"score"`
	// IsPublished indicates whether the company is published.
	IsPublished bool `json:"isPublished"`
	// Fields holds grouped and flattened company fields, including custom fields.
	Fields EntityFields `json:"fields"`
	// Owner holds the owning user summary, if assigned.
	Owner *UserSummary `json:"owner"`
	// DateAdded is when the company was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the company was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (c *Company) UnmarshalJSON(data []byte) error {
	type alias Company
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// CompanyInput holds fields for creating, updating, or replacing a [Company].
// Instance-specific custom company fields can be supplied in CustomFields.
type CompanyInput struct {
	// ID is used in batch edit payloads to identify the target company.
	ID *int `json:"id,omitempty"`
	// CompanyName sets the companyname field.
	CompanyName *string `json:"companyname,omitempty"`
	// CompanyEmail sets the companyemail field.
	CompanyEmail *string `json:"companyemail,omitempty"`
	// CompanyWebsite sets the companywebsite field.
	CompanyWebsite *string `json:"companywebsite,omitempty"`
	// CompanyPhone sets the companyphone field.
	CompanyPhone *string `json:"companyphone,omitempty"`
	// CompanyCity sets the companycity field.
	CompanyCity *string `json:"companycity,omitempty"`
	// CompanyState sets the companystate field.
	CompanyState *string `json:"companystate,omitempty"`
	// CompanyCountry sets the companycountry field.
	CompanyCountry *string `json:"companycountry,omitempty"`
	// CompanyIndustry sets the companyindustry field.
	CompanyIndustry *string `json:"companyindustry,omitempty"`
	// Score sets the company score.
	Score *int `json:"score,omitempty"`
	// Owner sets the owning user ID.
	Owner *int `json:"owner,omitempty"`
	// OverwriteWithBlank controls whether blank values overwrite existing fields.
	OverwriteWithBlank *bool `json:"overwriteWithBlank,omitempty"`
	// CustomFields holds arbitrary instance-defined custom fields flattened into
	// the root JSON object on marshal.
	CustomFields map[string]any `json:"-"`
}

// MarshalJSON implements [json.Marshaler], flattening CustomFields into the
// root JSON object alongside standard company fields.
func (c CompanyInput) MarshalJSON() ([]byte, error) {
	type alias CompanyInput
	return marshalWithCustomFields(alias(c), c.CustomFields)
}

// CompanyBatchAddContactsInput associates multiple contacts with a company in a batch.
type CompanyBatchAddContactsInput struct {
	// CompanyID is the target company ID.
	CompanyID int `json:"companyId"`
	// ContactIDs is the list of contact IDs to associate with CompanyID.
	ContactIDs []int `json:"contactIds"`
}

// CompaniesService provides access to Mautic company endpoints.
type CompaniesService struct {
	// crud implements the 10 standard company routes.
	crud entityCRUD[Company, CompanyInput]
	// client is the owning HTTP client for custom company routes.
	client *Client
}

// newCompaniesService constructs a [CompaniesService] bound to c.
func newCompaniesService(c *Client) *CompaniesService {
	return &CompaniesService{
		crud: entityCRUD[Company, CompanyInput]{
			client:      c,
			basePath:    []string{"api", "companies"},
			singularKey: "company",
			pluralKey:   "companies",
			codec:       companyCodec(),
		},
		client: c,
	}
}

// List returns a single page of companies matching opts.
func (s *CompaniesService) List(ctx context.Context, opts ListOptions) (Page[Company], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all companies matching opts.
func (s *CompaniesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Company, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single company by ID.
func (s *CompaniesService) Get(ctx context.Context, id int) (Company, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new company.
func (s *CompaniesService) Create(ctx context.Context, in CompanyInput) (Company, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple companies in one request.
func (s *CompaniesService) BatchCreate(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of company id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new company if id
// does not exist. Prefer [CompaniesService.Update] (PATCH) for partial edits.
func (s *CompaniesService) Replace(ctx context.Context, id int, in CompanyInput) (Company, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to company id.
func (s *CompaniesService) Update(ctx context.Context, id int, in CompanyInput) (Company, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple companies.
//
// WARNING: Mautic PUT clears omitted fields and creates records when IDs do
// not exist. Prefer [CompaniesService.BatchUpdate] (PATCH) for partial edits.
func (s *CompaniesService) BatchReplace(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple companies.
func (s *CompaniesService) BatchUpdate(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes company id. Never retried automatically.
func (s *CompaniesService) Delete(ctx context.Context, id int) (Company, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all companies listed in ids. Never retried automatically.
func (s *CompaniesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Company], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}

// AddContact associates contactID with companyID.
func (s *CompaniesService) AddContact(ctx context.Context, companyID, contactID int) (SuccessResponse, *Response, error) {
	cidStr, err := formatEntityID(companyID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	lidStr, err := formatEntityID(contactID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "companies", cidStr, "contact", lidStr, "add"},
	}, &out)
	return out, resp, err
}

// BatchAddContacts associates multiple contacts with companies in one batch request.
func (s *CompaniesService) BatchAddContacts(ctx context.Context, items []CompanyBatchAddContactsInput) (SuccessResponse, *Response, error) {
	if len(items) == 0 {
		return SuccessResponse{}, nil, errors.New("mautic: company batch items must not be empty")
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "companies", "batch", "addcontacts"},
		body:         items,
	}, &out)
	return out, resp, err
}

// RemoveContact removes the association between contactID and companyID.
func (s *CompaniesService) RemoveContact(ctx context.Context, companyID, contactID int) (SuccessResponse, *Response, error) {
	cidStr, err := formatEntityID(companyID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	lidStr, err := formatEntityID(contactID)
	if err != nil {
		return SuccessResponse{}, nil, err
	}
	var out SuccessResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "companies", cidStr, "contact", lidStr, "remove"},
	}, &out)
	return out, resp, err
}

// Tag represents a Mautic contact tag.
type Tag struct {
	// ID is the tag identifier.
	ID FlexInt `json:"id"`
	// Tag is the tag label string.
	Tag string `json:"tag"`
	// Description is the optional tag description.
	Description string `json:"description"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.
func (t *Tag) UnmarshalJSON(data []byte) error {
	type alias Tag
	return unmarshalWithExtra(data, (*alias)(t), &t.Extra)
}

// TagInput holds fields for creating, updating, or replacing a [Tag].
type TagInput struct {
	// ID is used in batch edit payloads to identify the target tag.
	ID *int `json:"id,omitempty"`
	// Tag sets the tag string.
	Tag *string `json:"tag,omitempty"`
	// Description sets the tag description.
	Description *string `json:"description,omitempty"`
}

// TagsService provides access to Mautic tag endpoints.
type TagsService struct {
	// crud implements the 10 standard tag routes.
	crud entityCRUD[Tag, TagInput]
}

// newTagsService constructs a [TagsService] bound to c.
func newTagsService(c *Client) *TagsService {
	return &TagsService{
		crud: entityCRUD[Tag, TagInput]{
			client:      c,
			basePath:    []string{"api", "tags"},
			singularKey: "tag",
			pluralKey:   "tags",
			codec:       tagCodec(),
		},
	}
}

// List returns a single page of tags matching opts.
func (s *TagsService) List(ctx context.Context, opts ListOptions) (Page[Tag], *Response, error) {
	return s.crud.list(ctx, opts)
}

// All returns an iterator over all tags matching opts.
func (s *TagsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Tag, error] {
	return s.crud.all(ctx, opts)
}

// Get retrieves a single tag by ID.
func (s *TagsService) Get(ctx context.Context, id int) (Tag, *Response, error) {
	return s.crud.get(ctx, id, nil)
}

// Create creates a new tag.
func (s *TagsService) Create(ctx context.Context, in TagInput) (Tag, *Response, error) {
	return s.crud.create(ctx, in)
}

// BatchCreate creates multiple tags in one request.
func (s *TagsService) BatchCreate(ctx context.Context, items []TagInput) (BatchResult[Tag], *Response, error) {
	return s.crud.batchCreate(ctx, items)
}

// Replace performs a full PUT replacement of tag id.
//
// WARNING: Mautic PUT clears omitted fields and creates a new tag if id does
// not exist. Prefer [TagsService.Update] (PATCH) for partial edits.
func (s *TagsService) Replace(ctx context.Context, id int, in TagInput) (Tag, *Response, error) {
	return s.crud.replace(ctx, id, in)
}

// Update applies a partial PATCH update to tag id.
func (s *TagsService) Update(ctx context.Context, id int, in TagInput) (Tag, *Response, error) {
	return s.crud.update(ctx, id, in)
}

// BatchReplace performs a full PUT replacement of multiple tags.
//
// WARNING: Mautic PUT clears omitted fields and creates records when IDs do
// not exist. Prefer [TagsService.BatchUpdate] (PATCH) for partial edits.
func (s *TagsService) BatchReplace(ctx context.Context, items []TagInput) (BatchResult[Tag], *Response, error) {
	return s.crud.batchReplace(ctx, items)
}

// BatchUpdate applies partial PATCH updates to multiple tags.
func (s *TagsService) BatchUpdate(ctx context.Context, items []TagInput) (BatchResult[Tag], *Response, error) {
	return s.crud.batchUpdate(ctx, items)
}

// Delete permanently deletes tag id. Never retried automatically.
func (s *TagsService) Delete(ctx context.Context, id int) (Tag, *Response, error) {
	return s.crud.delete(ctx, id)
}

// BatchDelete permanently deletes all tags listed in ids. Never retried automatically.
func (s *TagsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Tag], *Response, error) {
	return s.crud.batchDelete(ctx, ids)
}
