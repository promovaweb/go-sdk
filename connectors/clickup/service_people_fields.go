package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// PeopleFieldsService provides operations for ClickUp PeopleFields endpoints.
type PeopleFieldsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// PeopleFieldsListResponseDataItem represents a ClickUp API PeopleFields object.
type PeopleFieldsListResponseDataItem struct {
	// FieldKey: Unique field key, used to read and write values.
	FieldKey string `json:"field_key,omitempty"`
	// DisplayName: Display name.
	DisplayName string `json:"display_name,omitempty"`
	// FieldType: Field type.
	FieldType string `json:"field_type,omitempty"`
	// IsSystemField: Whether this is a built-in field rather than a custom one.
	IsSystemField bool `json:"is_system_field,omitempty"`
	// IsPrivate: Whether the field is only visible to users explicitly granted access.
	IsPrivate bool `json:"is_private,omitempty"`
	// TypeConfig: Field type configuration, such as dropdown options. Empty when nothing is configured.
	TypeConfig TypeConfig `json:"type_config,omitzero"`
	// Creator: User who created the Custom Field; absent for built-in fields.
	Creator string `json:"creator,omitempty"`
	// DateCreated: Epoch milliseconds the Custom Field was created; absent for built-in fields.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// CanEditDefinition: Whether the calling user may edit this definition; absent when access is unavailable.
	CanEditDefinition bool `json:"can_edit_definition,omitempty"`
}

// PeopleFieldsListResponse represents a ClickUp API PeopleFields object.
type PeopleFieldsListResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []PeopleFieldsListResponseDataItem `json:"data,omitempty"`
}

// PeopleFieldsListUserValuesResponseDataItemProvenance represents a ClickUp API PeopleFields object.
type PeopleFieldsListUserValuesResponseDataItemProvenance struct {
	// ManagedBy: Who owns the value; "scim" means the identity provider manages it and it is read-only.
	ManagedBy string `json:"managed_by,omitempty"`
	// LastSyncedAt: Epoch milliseconds of the last SCIM write; absent when SCIM never wrote.
	LastSyncedAt FlexInt `json:"last_synced_at,omitempty"`
}

// PeopleFieldsListUserValuesResponseDataItem represents a ClickUp API PeopleFields object.
type PeopleFieldsListUserValuesResponseDataItem struct {
	// UserID: The user the value belongs to.
	UserID StringID `json:"user_id,omitempty"`
	// FieldKey: Field key.
	FieldKey string `json:"field_key,omitempty"`
	// DisplayName: Display name.
	DisplayName string `json:"display_name,omitempty"`
	// FieldType: Field type.
	FieldType string `json:"field_type,omitempty"`
	// Value: The value; absent when it has not been set for this user. The shape follows field_type: a string for text fields, a n...
	Value CustomFieldValue `json:"value,omitzero"`
	// CanEditValue: Whether the calling user may write this value for this user right now.
	CanEditValue bool `json:"can_edit_value,omitempty"`
	// Provenance: Ownership of the value; absent means the default owner.
	Provenance PeopleFieldsListUserValuesResponseDataItemProvenance `json:"provenance,omitzero"`
}

// PeopleFieldsListUserValuesResponse represents a ClickUp API PeopleFields object.
type PeopleFieldsListUserValuesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []PeopleFieldsListUserValuesResponseDataItem `json:"data,omitempty"`
}

// PeopleFieldsSetUserValuesRequestField represents a ClickUp API PeopleFields object.
type PeopleFieldsSetUserValuesRequestField struct {
	// FieldKey: Field key.
	FieldKey string `json:"field_key,omitempty"`
	// Value: The value to set; null clears it. The shape follows field_type: a string for text fields, a number for number fields,...
	Value CustomFieldValue `json:"value,omitzero"`
}

// PeopleFieldsSetUserValuesRequest represents a ClickUp API PeopleFields object.
type PeopleFieldsSetUserValuesRequest struct {
	// Fields: Field values to set, at most 50.
	Fields []PeopleFieldsSetUserValuesRequestField `json:"fields,omitempty"`
}

// PeopleFieldsSetUserValuesResponseDataFieldsFailedItem represents a ClickUp API PeopleFields object.
type PeopleFieldsSetUserValuesResponseDataFieldsFailedItem struct {
	// FieldKey: Field key that was not written.
	FieldKey string `json:"field_key,omitempty"`
	// Reason: Why the value was not written: managed_by_idp (the identity provider owns it), plan_required (custom people fields ne...
	Reason string `json:"reason,omitempty"`
	// Message: A fixed description of the reason.
	Message string `json:"message,omitempty"`
}

// PeopleFieldsSetUserValuesResponseData represents a ClickUp API PeopleFields object.
type PeopleFieldsSetUserValuesResponseData struct {
	// UserID: The user the values belong to.
	UserID StringID `json:"user_id,omitempty"`
	// FieldsUpdated: Field keys that were written.
	FieldsUpdated []string `json:"fields_updated,omitempty"`
	// FieldsFailed: Field keys that were not written, and why. The other fields in the request were still written.
	FieldsFailed []PeopleFieldsSetUserValuesResponseDataFieldsFailedItem `json:"fields_failed,omitempty"`
}

// PeopleFieldsSetUserValuesResponse represents a ClickUp API PeopleFields object.
type PeopleFieldsSetUserValuesResponse struct {
	// Data is the data field.
	Data PeopleFieldsSetUserValuesResponseData `json:"data,omitzero"`
}

// PeopleFieldsSearchUserValuesRequest represents a ClickUp API PeopleFields object.
type PeopleFieldsSearchUserValuesRequest struct {
	// UserIDs: Users to read values for, at most 50. Users the caller may not view are left out of the response.
	UserIDs []string `json:"user_ids,omitempty"`
	// FieldKeys: Only return these field keys, at most 100. Required, and non-empty, when include_empty_values is true.
	FieldKeys []string `json:"field_keys,omitempty"`
	// IncludeEmptyValues: Whether to return a row for every requested user and field key, without a value when unset. Keys the caller cannot se...
	IncludeEmptyValues *bool `json:"include_empty_values,omitempty"`
}

// PeopleFieldsListOptions holds optional query parameters for [PeopleFieldsService.List].
type PeopleFieldsListOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *PeopleFieldsListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// List calls GET /api/v3/workspaces/{workspace_id}/people_fields (Retrieve people fields).
func (s *PeopleFieldsService) List(ctx context.Context, workspaceID string, opts *PeopleFieldsListOptions) (PeopleFieldsListResponse, *Response, error) {
	q := opts.toQuery()
	var out PeopleFieldsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "people_fields"),
		query:        q,
	}, &out)
	return out, resp, err
}

// PeopleFieldsListUserValuesOptions holds optional query parameters for [PeopleFieldsService.ListUserValues].
type PeopleFieldsListUserValuesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// IncludeEmptyValues sets the include_empty_values query parameter.
	IncludeEmptyValues *bool
}

// toQuery encodes o into URL query values.
func (o *PeopleFieldsListUserValuesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.IncludeEmptyValues != nil {
		q.Set("include_empty_values", strconv.FormatBool(*o.IncludeEmptyValues))
	}
	return q
}

// ListUserValues calls GET /api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values (Retrieve people field values).
func (s *PeopleFieldsService) ListUserValues(ctx context.Context, workspaceID string, userID string, opts *PeopleFieldsListUserValuesOptions) (PeopleFieldsListUserValuesResponse, *Response, error) {
	q := opts.toQuery()
	var out PeopleFieldsListUserValuesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, "users", userID, "people_field_values"),
		query:        q,
	}, &out)
	return out, resp, err
}

// SetUserValues calls PATCH /api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values (Set people field values).
func (s *PeopleFieldsService) SetUserValues(ctx context.Context, workspaceID string, userID string, req PeopleFieldsSetUserValuesRequest) (PeopleFieldsSetUserValuesResponse, *Response, error) {
	var out PeopleFieldsSetUserValuesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: v3Path("workspaces", workspaceID, "users", userID, "people_field_values"),
		body:         req,
	}, &out)
	return out, resp, err
}

// PeopleFieldsSearchUserValuesOptions holds optional query parameters for [PeopleFieldsService.SearchUserValues].
type PeopleFieldsSearchUserValuesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *PeopleFieldsSearchUserValuesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Cursor != "" {
		q.Set("cursor", o.Cursor)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	return q
}

// SearchUserValues calls POST /api/v3/workspaces/{workspace_id}/users/people_field_values/search (Search people field values).
func (s *PeopleFieldsService) SearchUserValues(ctx context.Context, workspaceID string, req PeopleFieldsSearchUserValuesRequest, opts *PeopleFieldsSearchUserValuesOptions) (PeopleFieldsListUserValuesResponse, *Response, error) {
	q := opts.toQuery()
	var out PeopleFieldsListUserValuesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v3Path("workspaces", workspaceID, "users", "people_field_values", "search"),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}
