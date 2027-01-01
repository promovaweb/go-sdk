package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ACLsService provides operations for ClickUp ACLs endpoints.
type ACLsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// ACLsGetResponseDataSettings represents a ClickUp API ACLs object.
type ACLsGetResponseDataSettings struct {
	// DisableNonAdminSharing: Whether only Workspace owners and admins can share this object and the objects under it.
	DisableNonAdminSharing bool `json:"disable_non_admin_sharing,omitempty"`
	// ManagingSharingGroupIDs: Group IDs whose members can manage sharing while disable_non_admin_sharing applies, additionally to Workspace owners ...
	ManagingSharingGroupIDs []string `json:"managing_sharing_group_ids,omitempty"`
}

// ACLsGetResponseDataLinks represents a ClickUp API ACLs object.
type ACLsGetResponseDataLinks struct {
	// Entries: The link to the paginated users and groups shared to the object.
	Entries string `json:"entries,omitempty"`
	// Effective: The link to the effective access of the object, the levels inherited from its parents included.
	Effective string `json:"effective,omitempty"`
}

// ACLsGetResponseData represents a ClickUp API ACLs object.
type ACLsGetResponseData struct {
	// ID: The ID of the object.
	ID StringID `json:"id,omitempty"`
	// ObjectType: The type of the object.
	ObjectType string `json:"object_type,omitempty"`
	// WorkspaceID: The Workspace ID the object belongs to.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Owner: The ID of the object owner.
	Owner string `json:"owner,omitempty"`
	// Creator: The ID of the object creator.
	Creator string `json:"creator,omitempty"`
	// Private: Whether the object is private.
	Private bool `json:"private,omitempty"`
	// ParentPrivate: Whether the parents of the object are private.
	ParentPrivate bool `json:"parent_private,omitempty"`
	// DefaultPermissionLevel: The default permission level set on the object: 1, 3, 4 or 5, or a custom permission level ID.
	DefaultPermissionLevel StringID `json:"default_permission_level,omitempty"`
	// Settings is the settings field.
	Settings ACLsGetResponseDataSettings `json:"settings,omitzero"`
	// Links is the links field.
	Links ACLsGetResponseDataLinks `json:"links,omitzero"`
}

// ACLsGetResponse represents a ClickUp API ACLs object.
type ACLsGetResponse struct {
	// Data is the data field.
	Data ACLsGetResponseData `json:"data,omitzero"`
}

// ACLsUpdateRequestEntrie represents a ClickUp API ACLs object.
type ACLsUpdateRequestEntrie struct {
	// Kind: Whether `id` is a user or a user group (Team).
	Kind string `json:"kind,omitempty"`
	// ID: The ID of the user or user group (Team) to give, change or remove access for.
	ID StringID `json:"id,omitempty"`
	// PermissionLevel: The permission level to give the user or user group (Team): `1` (View only), `3` (Comment), `4` (Edit), `5` (Full edi...
	PermissionLevel *int64 `json:"permission_level,omitempty"`
}

// ACLsUpdateRequest represents a ClickUp API ACLs object.
type ACLsUpdateRequest struct {
	// Private: Whether the object or location is private.
	Private *bool `json:"private,omitempty"`
	// Entries: The users and user groups (Teams) to give, change or remove access for.
	Entries []ACLsUpdateRequestEntrie `json:"entries,omitempty"`
}

// ACLsGetEffectiveResponseDataLinks represents a ClickUp API ACLs object.
type ACLsGetEffectiveResponseDataLinks struct {
	// Entries: The link to the paginated effective levels of the users with an entry on the object or its parents.
	Entries string `json:"entries,omitempty"`
}

// ACLsGetEffectiveResponseData represents a ClickUp API ACLs object.
type ACLsGetEffectiveResponseData struct {
	// ID: The ID of the object.
	ID StringID `json:"id,omitempty"`
	// ObjectType: The type of the object.
	ObjectType string `json:"object_type,omitempty"`
	// WorkspaceID: The Workspace ID the object belongs to.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// EffectivePrivate: Whether the object is private, itself or through its parents. A user without an effective entry cannot see a private ...
	EffectivePrivate bool `json:"effective_private,omitempty"`
	// EffectiveDefaultPermissionLevel: The level a Workspace member other than a guest gets on the object without an effective entry: 1, 3, 4 or 5, or a cus...
	EffectiveDefaultPermissionLevel StringID `json:"effective_default_permission_level,omitempty"`
	// Links is the links field.
	Links ACLsGetEffectiveResponseDataLinks `json:"links,omitzero"`
}

// ACLsGetEffectiveResponse represents a ClickUp API ACLs object.
type ACLsGetEffectiveResponse struct {
	// Data is the data field.
	Data ACLsGetEffectiveResponseData `json:"data,omitzero"`
}

// ACLsListEffectiveEntriesResponseDataItem represents a ClickUp API ACLs object.
type ACLsListEffectiveEntriesResponseDataItem struct {
	// ID: The ID of the user.
	ID StringID `json:"id,omitempty"`
	// PermissionLevel: The level the user has on the object: 1, 3, 4 or 5, or a custom permission level ID. A direct entry on the object dec...
	PermissionLevel StringID `json:"permission_level,omitempty"`
	// FromGroupID: The ID of the group whose entry decided the level; absent when the user's own entry decided it.
	FromGroupID StringID `json:"from_group_id,omitempty"`
	// FromParentType: The type of the parent whose entries or default permission level decided the level; absent when the object itself dec...
	FromParentType string `json:"from_parent_type,omitempty"`
	// FromParentID: The ID of the parent in from_parent_type, or __REDACTED_n__ when the caller cannot see that parent; absent when the o...
	FromParentID StringID `json:"from_parent_id,omitempty"`
	// FromDefault: Whether the level is a default permission level: the object's own, or that of the parent in from_parent_type and from...
	FromDefault bool `json:"from_default,omitempty"`
}

// ACLsListEffectiveEntriesResponse represents a ClickUp API ACLs object.
type ACLsListEffectiveEntriesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ACLsListEffectiveEntriesResponseDataItem `json:"data,omitempty"`
}

// ACLsListEntriesResponseDataItem represents a ClickUp API ACLs object.
type ACLsListEntriesResponseDataItem struct {
	// Kind: The kind of ACL entry (user, group).
	Kind string `json:"kind,omitempty"`
	// ID: The ID of the user or group.
	ID StringID `json:"id,omitempty"`
	// PermissionLevel: The permission level shared with the user or group: 1, 3, 4 or 5, or a custom permission level ID.
	PermissionLevel StringID `json:"permission_level,omitempty"`
	// Calculated: Whether this entry was calculated from the object (for example, the user owns it) rather than shared.
	Calculated bool `json:"calculated,omitempty"`
}

// ACLsListEntriesResponse represents a ClickUp API ACLs object.
type ACLsListEntriesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ACLsListEntriesResponseDataItem `json:"data,omitempty"`
}

// Get calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls (Retrieve privacy and access of an object or location).
func (s *ACLsService) Get(ctx context.Context, workspaceID string, entityType string, entityID string) (ACLsGetResponse, *Response, error) {
	var out ACLsGetResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, entityType, entityID, "acls"),
	}, &out)
	return out, resp, err
}

// Update calls PATCH /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls (Update privacy and access of an object or location).
// Warning: modifies access permissions; never retried automatically.
func (s *ACLsService) Update(ctx context.Context, workspaceID string, entityType string, entityID string, req ACLsUpdateRequest) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: v3Path("workspaces", workspaceID, entityType, entityID, "acls"),
		body:         req,
	}, nil)
}

// GetEffective calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective (Retrieve object effective access).
func (s *ACLsService) GetEffective(ctx context.Context, workspaceID string, entityType string, entityID string) (ACLsGetEffectiveResponse, *Response, error) {
	var out ACLsGetEffectiveResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, entityType, entityID, "acls", "effective"),
	}, &out)
	return out, resp, err
}

// ACLsListEffectiveEntriesOptions holds optional query parameters for [ACLsService.ListEffectiveEntries].
type ACLsListEffectiveEntriesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *ACLsListEffectiveEntriesOptions) toQuery() url.Values {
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

// ListEffectiveEntries calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective/entries (Retrieve object effective access entries).
func (s *ACLsService) ListEffectiveEntries(ctx context.Context, workspaceID string, entityType string, entityID string, opts *ACLsListEffectiveEntriesOptions) (ACLsListEffectiveEntriesResponse, *Response, error) {
	q := opts.toQuery()
	var out ACLsListEffectiveEntriesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, entityType, entityID, "acls", "effective", "entries"),
		query:        q,
	}, &out)
	return out, resp, err
}

// ACLsListEntriesOptions holds optional query parameters for [ACLsService.ListEntries].
type ACLsListEntriesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}

// toQuery encodes o into URL query values.
func (o *ACLsListEntriesOptions) toQuery() url.Values {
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

// ListEntries calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/entries (Retrieve users and groups with access to an object or location).
func (s *ACLsService) ListEntries(ctx context.Context, workspaceID string, entityType string, entityID string, opts *ACLsListEntriesOptions) (ACLsListEntriesResponse, *Response, error) {
	q := opts.toQuery()
	var out ACLsListEntriesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v3Path("workspaces", workspaceID, entityType, entityID, "acls", "entries"),
		query:        q,
	}, &out)
	return out, resp, err
}
