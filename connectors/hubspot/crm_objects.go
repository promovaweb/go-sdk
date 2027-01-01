package hubspot

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Object represents a HubSpot CRM record (contact, company, deal, ticket,
// note, or custom object) returned by the CRM Objects API.
type Object struct {
	// ID is the numeric string identifier assigned by HubSpot.
	ID string `json:"id"`
	// Properties holds the record's CRM property values.
	Properties Properties `json:"properties"`
	// PropertiesWithHistory holds historical property values when requested.
	PropertiesWithHistory map[string][]PropertyHistoryEntry `json:"propertiesWithHistory,omitzero"`
	// Associations holds associated object collections when requested via query.
	Associations map[string]ObjectAssociationCollection `json:"associations,omitzero"`
	// CreatedAt is the timestamp when the record was created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is the timestamp when the record was last updated.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the record is archived in the recycle bin.
	Archived bool `json:"archived"`
	// ArchivedAt is the timestamp when the record was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// New reports whether a batch upsert created this record rather than
	// updating an existing one.
	New bool `json:"new,omitzero"`
	// ObjectWriteTraceID echoes the caller-supplied write trace ID in batch
	// operations, if provided.
	ObjectWriteTraceID string `json:"objectWriteTraceId,omitzero"`
	// URL is the optional HubSpot web URL for this record.
	URL string `json:"url,omitzero"`
	// Warnings holds non-fatal warnings returned alongside the record.
	Warnings []ObjectWarning `json:"warnings,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes an [Object] while preserving unknown fields in
// [Object.Extra].
func (o *Object) UnmarshalJSON(data []byte) error {
	type alias Object
	return unmarshalWithExtra(data, (*alias)(o), &o.Extra)
}

// MarshalJSON encodes an [Object] including any unknown fields in
// [Object.Extra].
func (o Object) MarshalJSON() ([]byte, error) {
	type alias Object
	return marshalWithExtra(alias(o), o.Extra)
}

// PropertyHistoryEntry represents a single historical value of a CRM property.
type PropertyHistoryEntry struct {
	// Value is the property value at this point in history.
	Value string `json:"value"`
	// Timestamp is when the property took this value.
	Timestamp time.Time `json:"timestamp,omitzero"`
	// SourceType identifies how the change originated (for example, "CRM_UI").
	SourceType string `json:"sourceType,omitzero"`
	// SourceID identifies the actor or integration that made the change.
	SourceID string `json:"sourceId,omitzero"`
	// SourceLabel is a human-readable label for the source.
	SourceLabel string `json:"sourceLabel,omitzero"`
	// UpdatedByUserID is the HubSpot user ID responsible for the change.
	UpdatedByUserID int64 `json:"updatedByUserId,omitzero"`
}

// ObjectWarning represents a non-fatal warning attached to a CRM object
// response.
type ObjectWarning struct {
	// Category identifies the warning category.
	Category string `json:"category"`
	// Message describes the warning condition.
	Message string `json:"message"`
	// Context provides additional key-value details for the warning.
	Context map[string][]string `json:"context,omitzero"`
}

// ObjectAssociationCollection holds a page of associated objects embedded in a
// CRM object GET or List response.
type ObjectAssociationCollection struct {
	// Results lists the associated object references.
	Results []ObjectAssociationItem `json:"results"`
	// Paging holds cursor links for further associated records, if any.
	Paging *Paging `json:"paging,omitzero"`
}

// ObjectAssociationItem represents one associated object reference embedded in
// a CRM object response.
type ObjectAssociationItem struct {
	// ID is the associated object's identifier.
	ID string `json:"id"`
	// Type is the association type label (for example, "contact_to_company").
	Type string `json:"type"`
}

// ObjectIDRef identifies a CRM object by its ID in request payloads.
type ObjectIDRef struct {
	// ID is the CRM object identifier.
	ID string `json:"id"`
}

// AssociationSpec identifies a HubSpot association category and numeric type
// ID when creating associations.
type AssociationSpec struct {
	// AssociationCategory is the category ("HUBSPOT_DEFINED", "USER_DEFINED", or
	// "INTEGRATOR_DEFINED").
	AssociationCategory string `json:"associationCategory"`
	// AssociationTypeID is the numeric association type identifier.
	AssociationTypeID int64 `json:"associationTypeId"`
}

// CreateAssociationInput defines an association created atomically alongside a
// new CRM object.
type CreateAssociationInput struct {
	// To identifies the target CRM object.
	To ObjectIDRef `json:"to"`
	// Types lists the association types to apply.
	Types []AssociationSpec `json:"types"`
}

// MarshalJSON encodes [CreateAssociationInput] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (c CreateAssociationInput) MarshalJSON() ([]byte, error) {
	type alias CreateAssociationInput
	c.Types = nonNilSlice(c.Types)
	return json.Marshal(alias(c))
}

// ObjectListParams configures query parameters for listing CRM objects.
type ObjectListParams struct {
	// Limit is the maximum number of records returned per page (up to 100).
	Limit int
	// After is the cursor returned in [Page.NextCursor].
	After string
	// Properties lists the property names to include in each record.
	Properties []string
	// PropertiesWithHistory lists property names whose full history should be
	// included in each record.
	PropertiesWithHistory []string
	// Associations lists associated object types to include on each record.
	Associations []string
	// Archived includes only archived records when true.
	Archived bool
}

// toQuery encodes p into URL query parameters.
func (p ObjectListParams) toQuery() url.Values {
	q := ListOptions{Limit: p.Limit, After: p.After}.toQuery()
	if len(p.Properties) > 0 {
		q.Set("properties", strings.Join(p.Properties, ","))
	}
	if len(p.PropertiesWithHistory) > 0 {
		q.Set("propertiesWithHistory", strings.Join(p.PropertiesWithHistory, ","))
	}
	if len(p.Associations) > 0 {
		q.Set("associations", strings.Join(p.Associations, ","))
	}
	if p.Archived {
		q.Set("archived", "true")
	}
	return q
}

// ObjectGetParams configures query parameters for retrieving a single CRM
// object.
type ObjectGetParams struct {
	// Properties lists the property names to include.
	Properties []string
	// PropertiesWithHistory lists property names whose full history should be
	// included.
	PropertiesWithHistory []string
	// Associations lists associated object types to include.
	Associations []string
	// Archived returns the record even if it is archived when true.
	Archived bool
	// IDProperty specifies a unique property name (for example, "email") to use
	// instead of the numeric HubSpot object ID.
	IDProperty string
}

// toQuery encodes p into URL query parameters.
func (p ObjectGetParams) toQuery() url.Values {
	q := url.Values{}
	if len(p.Properties) > 0 {
		q.Set("properties", strings.Join(p.Properties, ","))
	}
	if len(p.PropertiesWithHistory) > 0 {
		q.Set("propertiesWithHistory", strings.Join(p.PropertiesWithHistory, ","))
	}
	if len(p.Associations) > 0 {
		q.Set("associations", strings.Join(p.Associations, ","))
	}
	if p.Archived {
		q.Set("archived", "true")
	}
	if p.IDProperty != "" {
		q.Set("idProperty", p.IDProperty)
	}
	return q
}

// CreateObjectParams carries the payload for creating a CRM object.
type CreateObjectParams struct {
	// Properties holds the initial property values for the new object.
	Properties Properties `json:"properties"`
	// Associations optionally links the new object to existing records on
	// creation.
	Associations []CreateAssociationInput `json:"associations"`
}

// MarshalJSON encodes [CreateObjectParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p CreateObjectParams) MarshalJSON() ([]byte, error) {
	type alias CreateObjectParams
	p.Associations = nonNilSlice(p.Associations)
	return json.Marshal(alias(p))
}

// UpdateObjectParams carries the payload and optional lookup property for
// updating a CRM object.
type UpdateObjectParams struct {
	// Properties holds the property values to update.
	Properties Properties `json:"properties"`
	// IDProperty optionally identifies the record by a unique property (such as
	// "email") passed as the idProperty query parameter instead of the numeric
	// object ID.
	IDProperty string `json:"-"`
}

// BatchCreateObjectInput defines a single record inside a batch create call.
type BatchCreateObjectInput struct {
	// Properties holds the initial property values for the record.
	Properties Properties `json:"properties"`
	// Associations optionally links the record to existing objects.
	Associations []CreateAssociationInput `json:"associations"`
	// ObjectWriteTraceID is an optional caller-assigned correlation ID echoed in
	// batch responses.
	ObjectWriteTraceID string `json:"objectWriteTraceId,omitzero"`
}

// MarshalJSON encodes [BatchCreateObjectInput] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (in BatchCreateObjectInput) MarshalJSON() ([]byte, error) {
	type alias BatchCreateObjectInput
	in.Associations = nonNilSlice(in.Associations)
	return json.Marshal(alias(in))
}

// BatchCreateObjectsParams carries the inputs for creating up to 100 CRM
// objects in a single batch call.
type BatchCreateObjectsParams struct {
	// Inputs is the list of objects to create.
	Inputs []BatchCreateObjectInput `json:"inputs"`
}

// MarshalJSON encodes [BatchCreateObjectsParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p BatchCreateObjectsParams) MarshalJSON() ([]byte, error) {
	type alias BatchCreateObjectsParams
	p.Inputs = nonNilSlice(p.Inputs)
	return json.Marshal(alias(p))
}

// BatchReadObjectsParams carries the inputs and projection options for reading
// multiple CRM objects by ID or unique property.
type BatchReadObjectsParams struct {
	// Inputs lists the object IDs (or unique property values) to retrieve.
	Inputs []ObjectIDRef `json:"inputs"`
	// Properties lists the property names to return.
	Properties []string `json:"properties"`
	// PropertiesWithHistory lists property names whose history should be
	// returned.
	PropertiesWithHistory []string `json:"propertiesWithHistory"`
	// IDProperty optionally names a unique property used in Inputs instead of
	// numeric object IDs.
	IDProperty string `json:"idProperty,omitzero"`
	// Archived includes archived objects when true (sent as query parameter).
	Archived bool `json:"-"`
}

// MarshalJSON encodes [BatchReadObjectsParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p BatchReadObjectsParams) MarshalJSON() ([]byte, error) {
	type alias BatchReadObjectsParams
	p.Inputs = nonNilSlice(p.Inputs)
	p.Properties = nonNilSlice(p.Properties)
	p.PropertiesWithHistory = nonNilSlice(p.PropertiesWithHistory)
	return json.Marshal(alias(p))
}

// BatchUpdateObjectInput defines a single record update inside a batch update
// or batch upsert call.
type BatchUpdateObjectInput struct {
	// ID is the record ID or unique property value when IDProperty is set.
	ID string `json:"id"`
	// IDProperty optionally names the unique property matched by ID.
	IDProperty string `json:"idProperty,omitzero"`
	// ObjectWriteTraceID is an optional caller-assigned correlation ID.
	ObjectWriteTraceID string `json:"objectWriteTraceId,omitzero"`
	// Properties holds the property values to write.
	Properties Properties `json:"properties"`
}

// BatchUpdateObjectsParams carries the inputs for updating up to 100 CRM
// objects in a single batch call.
type BatchUpdateObjectsParams struct {
	// Inputs is the list of object updates.
	Inputs []BatchUpdateObjectInput `json:"inputs"`
}

// MarshalJSON encodes [BatchUpdateObjectsParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p BatchUpdateObjectsParams) MarshalJSON() ([]byte, error) {
	type alias BatchUpdateObjectsParams
	p.Inputs = nonNilSlice(p.Inputs)
	return json.Marshal(alias(p))
}

// BatchUpsertObjectsParams carries the inputs for creating or updating up to
// 100 CRM objects by a unique property in a single batch call.
type BatchUpsertObjectsParams struct {
	// Inputs is the list of object upserts.
	Inputs []BatchUpdateObjectInput `json:"inputs"`
}

// MarshalJSON encodes [BatchUpsertObjectsParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p BatchUpsertObjectsParams) MarshalJSON() ([]byte, error) {
	type alias BatchUpsertObjectsParams
	p.Inputs = nonNilSlice(p.Inputs)
	return json.Marshal(alias(p))
}

// BatchArchiveObjectsParams carries the IDs of CRM objects to archive in a
// single batch call.
type BatchArchiveObjectsParams struct {
	// Inputs lists the object IDs to archive.
	Inputs []ObjectIDRef `json:"inputs"`
}

// MarshalJSON encodes [BatchArchiveObjectsParams] ensuring required array
// fields marshal as [] instead of null without mutating the caller's value.
func (p BatchArchiveObjectsParams) MarshalJSON() ([]byte, error) {
	type alias BatchArchiveObjectsParams
	p.Inputs = nonNilSlice(p.Inputs)
	return json.Marshal(alias(p))
}

// SearchFilter defines a single property condition inside a [SearchFilterGroup].
type SearchFilter struct {
	// PropertyName is the CRM property to filter on.
	PropertyName string `json:"propertyName"`
	// Operator is the HubSpot comparison operator (for example, "EQ", "NEQ",
	// "GT", "GTE", "LT", "LTE", "BETWEEN", "IN", "NOT_IN", "HAS_PROPERTY",
	// "NOT_HAS_PROPERTY", "CONTAINS_TOKEN", "NOT_CONTAINS_TOKEN").
	Operator string `json:"operator"`
	// Value is the comparison value for single-value operators.
	Value string `json:"value,omitzero"`
	// HighValue is the upper bound for the BETWEEN operator.
	HighValue string `json:"highValue,omitzero"`
	// Values is the list of values for IN and NOT_IN operators.
	Values []string `json:"values,omitzero"`
}

// SearchFilterGroup combines [SearchFilter] conditions with logical AND.
// Multiple groups in [SearchObjectsParams.FilterGroups] are combined with
// logical OR.
type SearchFilterGroup struct {
	// Filters holds the AND-combined filters in this group.
	Filters []SearchFilter `json:"filters"`
}

// MarshalJSON encodes [SearchFilterGroup] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (g SearchFilterGroup) MarshalJSON() ([]byte, error) {
	type alias SearchFilterGroup
	g.Filters = nonNilSlice(g.Filters)
	return json.Marshal(alias(g))
}

// SearchObjectsParams configures a HubSpot CRM Search request.
type SearchObjectsParams struct {
	// FilterGroups holds OR-combined filter groups.
	FilterGroups []SearchFilterGroup `json:"filterGroups"`
	// Sorts lists property sort expressions (for example, "createdate" or
	// "-amount").
	Sorts []string `json:"sorts"`
	// Query is an optional full-text search query string.
	Query string `json:"query,omitzero"`
	// Properties lists the property names to return on each matching object.
	Properties []string `json:"properties"`
	// Limit is the maximum number of results per page (up to 100).
	Limit int `json:"limit,omitzero"`
	// After is the paging cursor from a previous [SearchObjectsResult].
	After string `json:"after,omitzero"`
}

// MarshalJSON encodes [SearchObjectsParams] ensuring required array fields
// marshal as [] instead of null without mutating the caller's value.
func (p SearchObjectsParams) MarshalJSON() ([]byte, error) {
	type alias SearchObjectsParams
	p.FilterGroups = nonNilSlice(p.FilterGroups)
	p.Sorts = nonNilSlice(p.Sorts)
	p.Properties = nonNilSlice(p.Properties)
	return json.Marshal(alias(p))
}

// SearchObjectsResult holds a single page returned by the HubSpot CRM Search
// API along with the total match count.
type SearchObjectsResult struct {
	// Total is the total number of matching CRM objects reported by HubSpot.
	Total int64 `json:"total"`
	// Results contains the matching objects on this page.
	Results []Object `json:"results"`
	// Paging holds cursor links for the next or previous page.
	Paging *Paging `json:"paging,omitzero"`
}

// NextCursor returns the next-page "after" cursor, or empty when no further
// pages exist.
func (r SearchObjectsResult) NextCursor() string {
	if r.Paging == nil || r.Paging.Next == nil {
		return ""
	}
	return r.Paging.Next.After
}

// MergeObjectsParams specifies the primary and secondary object IDs for a CRM
// record merge.
type MergeObjectsParams struct {
	// PrimaryObjectID is the surviving object ID.
	PrimaryObjectID string `json:"primaryObjectId"`
	// ObjectIDToMerge is the secondary object ID that will be merged into
	// PrimaryObjectID.
	ObjectIDToMerge string `json:"objectIdToMerge"`
}

// GDPRDeleteParams identifies a CRM record for permanent, irreversible GDPR
// deletion.
type GDPRDeleteParams struct {
	// ObjectID is the record identifier (or unique property value when
	// IDProperty is set).
	ObjectID string `json:"objectId"`
	// IDProperty optionally identifies the record by a unique property such as
	// "email".
	IDProperty string `json:"idProperty,omitzero"`
}

// ObjectsService provides generic operations on any HubSpot CRM object type
// (standard or custom).
type ObjectsService struct {
	// client is the parent HubSpot API client.
	client *Client
}

// List returns a single cursor-paginated page of CRM objects of objectType.
func (s *ObjectsService) List(ctx context.Context, objectType string, params ObjectListParams) (Page[Object], *Response, error) {
	var out Page[Object]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType),
		query:        params.toQuery(),
	}, &out)
	if err != nil {
		return Page[Object]{}, resp, err
	}
	return out, resp, nil
}

// All returns an [iter.Seq2] iterator over all CRM objects matching params.
func (s *ObjectsService) All(ctx context.Context, objectType string, params ObjectListParams) iter.Seq2[Object, error] {
	base := params
	return paginate(ctx, ListOptions{Limit: params.Limit, After: params.After}, func(ctx context.Context, opts ListOptions) (Page[Object], error) {
		p := base
		p.Limit = opts.Limit
		p.After = opts.After
		page, _, err := s.List(ctx, objectType, p)
		return page, err
	})
}

// Create creates a new CRM object of objectType. Because HubSpot does not
// support an Idempotency-Key header, Create never retries automatically.
func (s *ObjectsService) Create(ctx context.Context, objectType string, params CreateObjectParams) (Object, *Response, error) {
	var out Object
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType),
		body:         params,
	}, &out)
	if err != nil {
		return Object{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves a single CRM object by ID (or by a unique property when
// [ObjectGetParams.IDProperty] is set). When IDProperty is set, id is redacted
// from debug logs and echoed error responses.
func (s *ObjectsService) Get(ctx context.Context, objectType, id string, params ObjectGetParams) (Object, *Response, error) {
	var custVals []string
	var logPath string
	if params.IDProperty != "" {
		custVals = []string{id}
		logPath = "/" + strings.Join(crmPath(s.client.versions.Objects, "objects", objectType, redactedValue), "/")
	}
	var out Object
	resp, err := s.client.do(ctx, requestOptions{
		method:         http.MethodGet,
		pathSegments:   crmPath(s.client.versions.Objects, "objects", objectType, id),
		query:          params.toQuery(),
		logPath:        logPath,
		customerValues: custVals,
	}, &out)
	if err != nil {
		return Object{}, resp, err
	}
	return out, resp, nil
}

// Update updates properties on an existing CRM object. Update never retries
// automatically. When [UpdateObjectParams.IDProperty] is set, id is redacted
// from debug logs and echoed error responses.
func (s *ObjectsService) Update(ctx context.Context, objectType, id string, params UpdateObjectParams) (Object, *Response, error) {
	var q url.Values
	var custVals []string
	var logPath string
	if params.IDProperty != "" {
		q = url.Values{"idProperty": {params.IDProperty}}
		custVals = []string{id}
		logPath = "/" + strings.Join(crmPath(s.client.versions.Objects, "objects", objectType, redactedValue), "/")
	}
	var out Object
	resp, err := s.client.do(ctx, requestOptions{
		method:         http.MethodPatch,
		pathSegments:   crmPath(s.client.versions.Objects, "objects", objectType, id),
		query:          q,
		body:           params,
		logPath:        logPath,
		customerValues: custVals,
	}, &out)
	if err != nil {
		return Object{}, resp, err
	}
	return out, resp, nil
}

// Archive moves a CRM object to the HubSpot recycle bin (soft delete).
// Destructive operation: Archive never retries automatically.
func (s *ObjectsService) Archive(ctx context.Context, objectType, id string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, id),
	}, nil)
}

// BatchCreate creates up to 100 CRM objects in one call. On HTTP 207
// Multi-Status, it returns the decoded [BatchResult] alongside a
// [*PartialBatchError] matching [ErrPartialSuccess]. BatchCreate never retries
// automatically.
func (s *ObjectsService) BatchCreate(ctx context.Context, objectType string, params BatchCreateObjectsParams) (BatchResult[Object], *Response, error) {
	if len(params.Inputs) == 0 {
		return BatchResult[Object]{}, nil, errors.New("hubspot: batch inputs must not be empty")
	}
	return doBatch[Object](s.client, ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, "batch", "create"),
		body:         params,
	})
}

// BatchRead retrieves up to 100 CRM objects by ID or unique property. Although
// HubSpot uses HTTP POST for this endpoint, it is a read-only operation and is
// explicitly marked eligible for automatic retries on transient failures while
// still forbidding HTTP redirects. On HTTP 207 Multi-Status, it returns the
// decoded [BatchResult] alongside [*PartialBatchError].
func (s *ObjectsService) BatchRead(ctx context.Context, objectType string, params BatchReadObjectsParams) (BatchResult[Object], *Response, error) {
	if len(params.Inputs) == 0 {
		return BatchResult[Object]{}, nil, errors.New("hubspot: batch inputs must not be empty")
	}
	var q url.Values
	if params.Archived {
		q = url.Values{"archived": {"true"}}
	}
	return doBatch[Object](s.client, ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, "batch", "read"),
		query:        q,
		body:         params,
		readOnlyPost: true,
	})
}

// BatchUpdate updates up to 100 CRM objects in one call. On HTTP 207
// Multi-Status, it returns the decoded [BatchResult] alongside
// [*PartialBatchError]. BatchUpdate never retries automatically.
func (s *ObjectsService) BatchUpdate(ctx context.Context, objectType string, params BatchUpdateObjectsParams) (BatchResult[Object], *Response, error) {
	if len(params.Inputs) == 0 {
		return BatchResult[Object]{}, nil, errors.New("hubspot: batch inputs must not be empty")
	}
	return doBatch[Object](s.client, ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, "batch", "update"),
		body:         params,
	})
}

// BatchUpsert creates or updates up to 100 CRM objects by a unique property in
// one call. On HTTP 207 Multi-Status, it returns the decoded [BatchResult]
// alongside [*PartialBatchError]. BatchUpsert never retries automatically.
func (s *ObjectsService) BatchUpsert(ctx context.Context, objectType string, params BatchUpsertObjectsParams) (BatchResult[Object], *Response, error) {
	if len(params.Inputs) == 0 {
		return BatchResult[Object]{}, nil, errors.New("hubspot: batch inputs must not be empty")
	}
	return doBatch[Object](s.client, ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, "batch", "upsert"),
		body:         params,
	})
}

// BatchArchive archives up to 100 CRM objects in one call. Destructive
// operation: BatchArchive never retries automatically.
func (s *ObjectsService) BatchArchive(ctx context.Context, objectType string, params BatchArchiveObjectsParams) (*Response, error) {
	if len(params.Inputs) == 0 {
		return nil, errors.New("hubspot: batch inputs must not be empty")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, "batch", "archive"),
		body:         params,
	}, nil)
}

// Search executes a HubSpot CRM Search query and returns a single page.
// Although HubSpot uses HTTP POST for this endpoint, Search is read-only and
// is explicitly marked eligible for automatic retries on transient failures
// while still forbidding HTTP redirects.
func (s *ObjectsService) Search(ctx context.Context, objectType string, params SearchObjectsParams) (SearchObjectsResult, *Response, error) {
	var out SearchObjectsResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, "search"),
		body:         params,
		readOnlyPost: true,
	}, &out)
	if err != nil {
		return SearchObjectsResult{}, resp, err
	}
	return out, resp, nil
}

// SearchAll returns an [iter.Seq2] iterator over all CRM objects matching
// params. Because the HubSpot CRM Search API enforces a hard cap of 10,000
// results per query, SearchAll yields [ErrSearchLimitReached] if the server
// indicates additional pages beyond [MaxSearchResults] instead of stopping
// silently.
func (s *ObjectsService) SearchAll(ctx context.Context, objectType string, params SearchObjectsParams) iter.Seq2[Object, error] {
	return s.searchAllWithLimit(ctx, objectType, params, MaxSearchResults)
}

// searchAllWithLimit implements [ObjectsService.SearchAll] with a configurable
// result cap so tests can verify the cap without allocating 10,000 items.
func (s *ObjectsService) searchAllWithLimit(ctx context.Context, objectType string, params SearchObjectsParams, limit int) iter.Seq2[Object, error] {
	return func(yield func(Object, error) bool) {
		var zero Object
		seen := make(map[string]struct{})
		if params.After != "" {
			seen[params.After] = struct{}{}
		}
		cur := params
		yielded := 0
		for {
			page, _, err := s.Search(ctx, objectType, cur)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range page.Results {
				yielded++
				if !yield(item, nil) {
					return
				}
			}
			next := page.NextCursor()
			if next == "" {
				if page.Total > int64(limit) && yielded >= limit {
					yield(zero, ErrSearchLimitReached)
				}
				return
			}
			if n, err := strconv.Atoi(next); err == nil && n >= limit {
				yield(zero, ErrSearchLimitReached)
				return
			}
			if yielded >= limit {
				yield(zero, ErrSearchLimitReached)
				return
			}
			if _, repeated := seen[next]; repeated {
				yield(zero, errors.New("hubspot: pagination cursor repeated"))
				return
			}
			seen[next] = struct{}{}
			cur.After = next
		}
	}
}

// Merge merges two CRM records into a single surviving record. Destructive
// operation: merging records cannot be undone and Merge never retries
// automatically.
func (s *ObjectsService) Merge(ctx context.Context, objectType string, params MergeObjectsParams) (Object, *Response, error) {
	if strings.TrimSpace(params.PrimaryObjectID) == "" || strings.TrimSpace(params.ObjectIDToMerge) == "" {
		return Object{}, nil, errors.New("hubspot: primaryObjectId and objectIdToMerge are required")
	}
	var out Object
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, "merge"),
		body:         params,
	}, &out)
	if err != nil {
		return Object{}, resp, err
	}
	return out, resp, nil
}

// GDPRDelete permanently and irreversibly deletes a CRM record and its
// associated content in compliance with GDPR. Destructive operation:
// GDPRDelete cannot be undone and never retries automatically.
func (s *ObjectsService) GDPRDelete(ctx context.Context, objectType string, params GDPRDeleteParams) (*Response, error) {
	if strings.TrimSpace(params.ObjectID) == "" {
		return nil, errors.New("hubspot: objectId is required")
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: crmPath(s.client.versions.Objects, "objects", objectType, "gdpr-delete"),
		body:         params,
	}, nil)
}

// ObjectTypeService is a convenience shortcut bound to a single standard CRM
// object type (contacts, companies, deals, tickets, or notes).
type ObjectTypeService struct {
	// objects is the underlying generic [ObjectsService].
	objects *ObjectsService
	// objectType is the fixed HubSpot CRM object type path segment.
	objectType string
}

// List returns a single cursor-paginated page of records.
func (s *ObjectTypeService) List(ctx context.Context, params ObjectListParams) (Page[Object], *Response, error) {
	return s.objects.List(ctx, s.objectType, params)
}

// All returns an [iter.Seq2] iterator over all records matching params.
func (s *ObjectTypeService) All(ctx context.Context, params ObjectListParams) iter.Seq2[Object, error] {
	return s.objects.All(ctx, s.objectType, params)
}

// Create creates a new record. Create never retries automatically.
func (s *ObjectTypeService) Create(ctx context.Context, params CreateObjectParams) (Object, *Response, error) {
	return s.objects.Create(ctx, s.objectType, params)
}

// Get retrieves a single record by ID or unique property.
func (s *ObjectTypeService) Get(ctx context.Context, id string, params ObjectGetParams) (Object, *Response, error) {
	return s.objects.Get(ctx, s.objectType, id, params)
}

// Update updates properties on an existing record. Update never retries
// automatically.
func (s *ObjectTypeService) Update(ctx context.Context, id string, params UpdateObjectParams) (Object, *Response, error) {
	return s.objects.Update(ctx, s.objectType, id, params)
}

// Archive moves a record to the recycle bin. Destructive operation: Archive
// never retries automatically.
func (s *ObjectTypeService) Archive(ctx context.Context, id string) (*Response, error) {
	return s.objects.Archive(ctx, s.objectType, id)
}

// BatchCreate creates up to 100 records in one call. BatchCreate never retries
// automatically.
func (s *ObjectTypeService) BatchCreate(ctx context.Context, params BatchCreateObjectsParams) (BatchResult[Object], *Response, error) {
	return s.objects.BatchCreate(ctx, s.objectType, params)
}

// BatchRead retrieves up to 100 records by ID or unique property.
func (s *ObjectTypeService) BatchRead(ctx context.Context, params BatchReadObjectsParams) (BatchResult[Object], *Response, error) {
	return s.objects.BatchRead(ctx, s.objectType, params)
}

// BatchUpdate updates up to 100 records in one call. BatchUpdate never retries
// automatically.
func (s *ObjectTypeService) BatchUpdate(ctx context.Context, params BatchUpdateObjectsParams) (BatchResult[Object], *Response, error) {
	return s.objects.BatchUpdate(ctx, s.objectType, params)
}

// BatchUpsert creates or updates up to 100 records in one call. BatchUpsert
// never retries automatically.
func (s *ObjectTypeService) BatchUpsert(ctx context.Context, params BatchUpsertObjectsParams) (BatchResult[Object], *Response, error) {
	return s.objects.BatchUpsert(ctx, s.objectType, params)
}

// BatchArchive archives up to 100 records in one call. Destructive operation:
// BatchArchive never retries automatically.
func (s *ObjectTypeService) BatchArchive(ctx context.Context, params BatchArchiveObjectsParams) (*Response, error) {
	return s.objects.BatchArchive(ctx, s.objectType, params)
}

// Search executes a CRM Search query for this object type.
func (s *ObjectTypeService) Search(ctx context.Context, params SearchObjectsParams) (SearchObjectsResult, *Response, error) {
	return s.objects.Search(ctx, s.objectType, params)
}

// SearchAll iterates over all matching records up to the 10,000-result cap,
// returning [ErrSearchLimitReached] if more matches exist beyond the cap.
func (s *ObjectTypeService) SearchAll(ctx context.Context, params SearchObjectsParams) iter.Seq2[Object, error] {
	return s.objects.SearchAll(ctx, s.objectType, params)
}

// Merge merges two records into a single surviving record. Destructive
// operation: Merge cannot be undone and never retries automatically.
func (s *ObjectTypeService) Merge(ctx context.Context, params MergeObjectsParams) (Object, *Response, error) {
	return s.objects.Merge(ctx, s.objectType, params)
}

// GDPRDelete permanently deletes a record in compliance with GDPR. Destructive
// operation: GDPRDelete cannot be undone and never retries automatically.
func (s *ObjectTypeService) GDPRDelete(ctx context.Context, params GDPRDeleteParams) (*Response, error) {
	return s.objects.GDPRDelete(ctx, s.objectType, params)
}
