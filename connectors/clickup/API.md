# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/clickup`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 5 pacote(s), 443 tipo(s), 30 função(ões), 327 método(s), 8 constante(s), 13 variável(is)

## Pacote `clickup`

```go
import "github.com/promovaweb/go-sdk/connectors/clickup"
```

Package clickup is a Go client for the ClickUp Public APIs v2 and
v3, built exclusively with the Go standard library.

# Overview

Create a single [Client] for both API v2 and API v3 with [NewClient] and
functional [Option] values, or load defaults from the environment with
[NewClientFromEnv]:

	client, err := clickup.NewClient(
		clickup.WithPersonalToken(clickup.NewSecret(token)),
	)
	if err != nil {
		return err
	}
	workspaces, _, err := client.Workspaces.List(ctx)

# Authentication

ClickUp supports Personal API Tokens ([WithPersonalToken] / [PersonalTokenAuth],
sent as "Authorization: pk_..." without a Bearer prefix) and OAuth 2.0 access
tokens ([WithOAuthToken] / [OAuthTokenAuth], sent as "Authorization: Bearer ...").
Personal and OAuth tokens cannot be mixed. Use [AuthorizeURL] (requiring a CSRF
state parameter) and [AuthService.ExchangeOAuthCode] for the OAuth 2.0 code
exchange; ClickUp OAuth tokens do not expire and have no refresh token. All
credentials are wrapped in [Secret] so they are redacted in logs, formatting,
and JSON encoding.

# Errors and Retries

HTTP error responses from v2 (err/ECODE), v3 (status/message/trace_id), and
OIDC (error/error_description) are normalized into [*APIError], which matches
sentinel errors such as [ErrNotFound], [ErrRateLimited], and [ErrServer] via
[errors.Is], redacts any echoed credentials (>= 6 characters), and carries
parsed [RateLimit] metadata from X-RateLimit-* headers. Only GET and HEAD
requests are retried automatically; write operations (POST, PUT, PATCH,
DELETE) are never retried and never follow redirects. If a write receives a
2xx status with an unreadable or invalid response body, the client returns an
error matching [ErrWriteResponseUnreadable] alongside the [*Response].

# Concurrency

A [Client] and all of its service fields are safe for concurrent use by
multiple goroutines after construction.

### Constantes

- `DefaultBaseURL` = `"https://api.clickup.com"`: DefaultBaseURL is the production ClickUp API base URL for both v2 and v3.
- `DefaultMaxWebhookBytes` (`int64`) = `1 << 20`: DefaultMaxWebhookBytes is the default maximum webhook request body size
- `DefaultOAuthAuthorizeURL` = `"https://app.clickup.com/api"`: DefaultOAuthAuthorizeURL is the ClickUp OAuth 2.0 browser authorization URL.
- `DefaultWebhookHeader` = `"X-Signature"`: DefaultWebhookHeader is the HTTP header carrying ClickUp's HMAC-SHA256
- `MaxAttachmentBytes` (`int64`) = `1 << 30`: MaxAttachmentBytes is the ClickUp documented maximum attachment upload size
- `Version` = `"0.2.3"`: Version is the semantic version of the clickup module.

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrConflictingCredentials`: ErrConflictingCredentials is returned when both personal token and OAuth
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidSignature`: ErrInvalidSignature is returned by [VerifyWebhook], [ParseWebhook], and
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrTeamIDRequired`: ErrTeamIDRequired is returned when a request sets CustomTaskIDs to true
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable is returned when a write or side-effecting

### Funções

```go
func AuthorizeURL(clientID, redirectURI, state string) (string, error)
```

- **Parâmetros:** `clientID string`, `redirectURI string`, `state string`
- **Retornos:** `string`, `error`

AuthorizeURL builds the ClickUp OAuth 2.0 authorization URL for redirecting a
user's browser to grant Workspace access. clientID, redirectURI, and state
must all be non-empty; callers must verify state on callback to protect
against CSRF.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhook validates ClickUp's HMAC-SHA256 signature in the X-Signature
header (plain hexadecimal digest over the raw payload bytes) using
constant-time comparison.

Note: ClickUp does not include a signed timestamp in X-Signature. Callers
that need replay protection should deduplicate processed deliveries using
[WebhookEvent.WebhookID] and [WebhookEvent.HistoryItems] IDs.

### Tipos

#### `type ACLsGetEffectiveResponse` (struct)

```go
type ACLsGetEffectiveResponse struct {
	// Data is the data field.
	Data ACLsGetEffectiveResponseData `json:"data,omitzero"`
}
```

ACLsGetEffectiveResponse represents a ClickUp API ACLs object.

**Campos:**

- `Data` (`ACLsGetEffectiveResponseData`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type ACLsGetEffectiveResponseData` (struct)

```go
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
```

ACLsGetEffectiveResponseData represents a ClickUp API ACLs object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the object.
- `ObjectType` (`string`) — tag ``json:"object_type,omitempty"``: ObjectType: The type of the object.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID: The Workspace ID the object belongs to.
- `EffectivePrivate` (`bool`) — tag ``json:"effective_private,omitempty"``: EffectivePrivate: Whether the object is private, itself or through its parents. A user without an effective entry cannot see a private ...
- `EffectiveDefaultPermissionLevel` (`StringID`) — tag ``json:"effective_default_permission_level,omitempty"``: EffectiveDefaultPermissionLevel: The level a Workspace member other than a guest gets on the object without an effective entry: 1, 3, 4 or 5, or a cus...
- `Links` (`ACLsGetEffectiveResponseDataLinks`) — tag ``json:"links,omitzero"``: Links is the links field.

#### `type ACLsGetEffectiveResponseDataLinks` (struct)

```go
type ACLsGetEffectiveResponseDataLinks struct {
	// Entries: The link to the paginated effective levels of the users with an entry on the object or its parents.
	Entries string `json:"entries,omitempty"`
}
```

ACLsGetEffectiveResponseDataLinks represents a ClickUp API ACLs object.

**Campos:**

- `Entries` (`string`) — tag ``json:"entries,omitempty"``: Entries: The link to the paginated effective levels of the users with an entry on the object or its parents.

#### `type ACLsGetResponse` (struct)

```go
type ACLsGetResponse struct {
	// Data is the data field.
	Data ACLsGetResponseData `json:"data,omitzero"`
}
```

ACLsGetResponse represents a ClickUp API ACLs object.

**Campos:**

- `Data` (`ACLsGetResponseData`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type ACLsGetResponseData` (struct)

```go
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
```

ACLsGetResponseData represents a ClickUp API ACLs object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the object.
- `ObjectType` (`string`) — tag ``json:"object_type,omitempty"``: ObjectType: The type of the object.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID: The Workspace ID the object belongs to.
- `Owner` (`string`) — tag ``json:"owner,omitempty"``: Owner: The ID of the object owner.
- `Creator` (`string`) — tag ``json:"creator,omitempty"``: Creator: The ID of the object creator.
- `Private` (`bool`) — tag ``json:"private,omitempty"``: Private: Whether the object is private.
- `ParentPrivate` (`bool`) — tag ``json:"parent_private,omitempty"``: ParentPrivate: Whether the parents of the object are private.
- `DefaultPermissionLevel` (`StringID`) — tag ``json:"default_permission_level,omitempty"``: DefaultPermissionLevel: The default permission level set on the object: 1, 3, 4 or 5, or a custom permission level ID.
- `Settings` (`ACLsGetResponseDataSettings`) — tag ``json:"settings,omitzero"``: Settings is the settings field.
- `Links` (`ACLsGetResponseDataLinks`) — tag ``json:"links,omitzero"``: Links is the links field.

#### `type ACLsGetResponseDataLinks` (struct)

```go
type ACLsGetResponseDataLinks struct {
	// Entries: The link to the paginated users and groups shared to the object.
	Entries string `json:"entries,omitempty"`
	// Effective: The link to the effective access of the object, the levels inherited from its parents included.
	Effective string `json:"effective,omitempty"`
}
```

ACLsGetResponseDataLinks represents a ClickUp API ACLs object.

**Campos:**

- `Entries` (`string`) — tag ``json:"entries,omitempty"``: Entries: The link to the paginated users and groups shared to the object.
- `Effective` (`string`) — tag ``json:"effective,omitempty"``: Effective: The link to the effective access of the object, the levels inherited from its parents included.

#### `type ACLsGetResponseDataSettings` (struct)

```go
type ACLsGetResponseDataSettings struct {
	// DisableNonAdminSharing: Whether only Workspace owners and admins can share this object and the objects under it.
	DisableNonAdminSharing bool `json:"disable_non_admin_sharing,omitempty"`
	// ManagingSharingGroupIDs: Group IDs whose members can manage sharing while disable_non_admin_sharing applies, additionally to Workspace owners ...
	ManagingSharingGroupIDs []string `json:"managing_sharing_group_ids,omitempty"`
}
```

ACLsGetResponseDataSettings represents a ClickUp API ACLs object.

**Campos:**

- `DisableNonAdminSharing` (`bool`) — tag ``json:"disable_non_admin_sharing,omitempty"``: DisableNonAdminSharing: Whether only Workspace owners and admins can share this object and the objects under it.
- `ManagingSharingGroupIDs` (`[]string`) — tag ``json:"managing_sharing_group_ids,omitempty"``: ManagingSharingGroupIDs: Group IDs whose members can manage sharing while disable_non_admin_sharing applies, additionally to Workspace owners ...

#### `type ACLsListEffectiveEntriesOptions` (struct)

```go
type ACLsListEffectiveEntriesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

ACLsListEffectiveEntriesOptions holds optional query parameters for [ACLsService.ListEffectiveEntries].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type ACLsListEffectiveEntriesResponse` (struct)

```go
type ACLsListEffectiveEntriesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ACLsListEffectiveEntriesResponseDataItem `json:"data,omitempty"`
}
```

ACLsListEffectiveEntriesResponse represents a ClickUp API ACLs object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ACLsListEffectiveEntriesResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ACLsListEffectiveEntriesResponseDataItem` (struct)

```go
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
```

ACLsListEffectiveEntriesResponseDataItem represents a ClickUp API ACLs object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the user.
- `PermissionLevel` (`StringID`) — tag ``json:"permission_level,omitempty"``: PermissionLevel: The level the user has on the object: 1, 3, 4 or 5, or a custom permission level ID. A direct entry on the object dec...
- `FromGroupID` (`StringID`) — tag ``json:"from_group_id,omitempty"``: FromGroupID: The ID of the group whose entry decided the level; absent when the user's own entry decided it.
- `FromParentType` (`string`) — tag ``json:"from_parent_type,omitempty"``: FromParentType: The type of the parent whose entries or default permission level decided the level; absent when the object itself dec...
- `FromParentID` (`StringID`) — tag ``json:"from_parent_id,omitempty"``: FromParentID: The ID of the parent in from_parent_type, or __REDACTED_n__ when the caller cannot see that parent; absent when the o...
- `FromDefault` (`bool`) — tag ``json:"from_default,omitempty"``: FromDefault: Whether the level is a default permission level: the object's own, or that of the parent in from_parent_type and from...

#### `type ACLsListEntriesOptions` (struct)

```go
type ACLsListEntriesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

ACLsListEntriesOptions holds optional query parameters for [ACLsService.ListEntries].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type ACLsListEntriesResponse` (struct)

```go
type ACLsListEntriesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ACLsListEntriesResponseDataItem `json:"data,omitempty"`
}
```

ACLsListEntriesResponse represents a ClickUp API ACLs object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ACLsListEntriesResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ACLsListEntriesResponseDataItem` (struct)

```go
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
```

ACLsListEntriesResponseDataItem represents a ClickUp API ACLs object.

**Campos:**

- `Kind` (`string`) — tag ``json:"kind,omitempty"``: Kind: The kind of ACL entry (user, group).
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the user or group.
- `PermissionLevel` (`StringID`) — tag ``json:"permission_level,omitempty"``: PermissionLevel: The permission level shared with the user or group: 1, 3, 4 or 5, or a custom permission level ID.
- `Calculated` (`bool`) — tag ``json:"calculated,omitempty"``: Calculated: Whether this entry was calculated from the object (for example, the user owns it) rather than shared.

#### `type ACLsService` (struct)

```go
type ACLsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

ACLsService provides operations for ClickUp ACLs endpoints.

**Métodos:**

```go
func (s *ACLsService) Get(ctx context.Context, workspaceID string, entityType string, entityID string) (ACLsGetResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `entityType string`, `entityID string`
- **Retornos:** `ACLsGetResponse`, `*Response`, `error`

Get calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls (Retrieve privacy and access of an object or location).

```go
func (s *ACLsService) GetEffective(ctx context.Context, workspaceID string, entityType string, entityID string) (ACLsGetEffectiveResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `entityType string`, `entityID string`
- **Retornos:** `ACLsGetEffectiveResponse`, `*Response`, `error`

GetEffective calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective (Retrieve object effective access).

```go
func (s *ACLsService) ListEffectiveEntries(ctx context.Context, workspaceID string, entityType string, entityID string, opts *ACLsListEffectiveEntriesOptions) (ACLsListEffectiveEntriesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `entityType string`, `entityID string`, `opts *ACLsListEffectiveEntriesOptions`
- **Retornos:** `ACLsListEffectiveEntriesResponse`, `*Response`, `error`

ListEffectiveEntries calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective/entries (Retrieve object effective access entries).

```go
func (s *ACLsService) ListEntries(ctx context.Context, workspaceID string, entityType string, entityID string, opts *ACLsListEntriesOptions) (ACLsListEntriesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `entityType string`, `entityID string`, `opts *ACLsListEntriesOptions`
- **Retornos:** `ACLsListEntriesResponse`, `*Response`, `error`

ListEntries calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/entries (Retrieve users and groups with access to an object or location).

```go
func (s *ACLsService) Update(ctx context.Context, workspaceID string, entityType string, entityID string, req ACLsUpdateRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `entityType string`, `entityID string`, `req ACLsUpdateRequest`
- **Retornos:** `*Response`, `error`

Update calls PATCH /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls (Update privacy and access of an object or location).
Warning: modifies access permissions; never retried automatically.

#### `type ACLsUpdateRequest` (struct)

```go
type ACLsUpdateRequest struct {
	// Private: Whether the object or location is private.
	Private *bool `json:"private,omitempty"`
	// Entries: The users and user groups (Teams) to give, change or remove access for.
	Entries []ACLsUpdateRequestEntrie `json:"entries,omitempty"`
}
```

ACLsUpdateRequest represents a ClickUp API ACLs object.

**Campos:**

- `Private` (`*bool`) — tag ``json:"private,omitempty"``: Private: Whether the object or location is private.
- `Entries` (`[]ACLsUpdateRequestEntrie`) — tag ``json:"entries,omitempty"``: Entries: The users and user groups (Teams) to give, change or remove access for.

#### `type ACLsUpdateRequestEntrie` (struct)

```go
type ACLsUpdateRequestEntrie struct {
	// Kind: Whether `id` is a user or a user group (Team).
	Kind string `json:"kind,omitempty"`
	// ID: The ID of the user or user group (Team) to give, change or remove access for.
	ID StringID `json:"id,omitempty"`
	// PermissionLevel: The permission level to give the user or user group (Team): `1` (View only), `3` (Comment), `4` (Edit), `5` (Full edi...
	PermissionLevel *int64 `json:"permission_level,omitempty"`
}
```

ACLsUpdateRequestEntrie represents a ClickUp API ACLs object.

**Campos:**

- `Kind` (`string`) — tag ``json:"kind,omitempty"``: Kind: Whether `id` is a user or a user group (Team).
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the user or user group (Team) to give, change or remove access for.
- `PermissionLevel` (`*int64`) — tag ``json:"permission_level,omitempty"``: PermissionLevel: The permission level to give the user or user group (Team): `1` (View only), `3` (Comment), `4` (Edit), `5` (Full edi...

#### `type AICreateSkillRequest` (struct)

```go
type AICreateSkillRequest struct {
	// Name: The name of the Skill.
	Name string `json:"name,omitempty"`
	// Instructions: The instructions of the Skill, as Markdown.
	Instructions string `json:"instructions,omitempty"`
	// Summary: A short description of what the Skill does. Empty when omitted.
	Summary *string `json:"summary,omitempty"`
	// Category: The category of a top-level Skill: an option name of the Workspace Category dropdown, matched case-insensitively with...
	Category *string `json:"category,omitempty"`
	// Status: The status the Skill starts in. A draft is visible only to you, so a sub-skill of a shared Skill is usually created a...
	Status *string `json:"status,omitempty"`
	// ParentID: The ID of the Skill to create this one under, making it a direct sub-skill. Omit it for a top-level Skill.
	ParentID *StringID `json:"parent_id,omitempty"`
}
```

AICreateSkillRequest represents a ClickUp API AI object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: The name of the Skill.
- `Instructions` (`string`) — tag ``json:"instructions,omitempty"``: Instructions: The instructions of the Skill, as Markdown.
- `Summary` (`*string`) — tag ``json:"summary,omitempty"``: Summary: A short description of what the Skill does. Empty when omitted.
- `Category` (`*string`) — tag ``json:"category,omitempty"``: Category: The category of a top-level Skill: an option name of the Workspace Category dropdown, matched case-insensitively with...
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status: The status the Skill starts in. A draft is visible only to you, so a sub-skill of a shared Skill is usually created a...
- `ParentID` (`*StringID`) — tag ``json:"parent_id,omitempty"``: ParentID: The ID of the Skill to create this one under, making it a direct sub-skill. Omit it for a top-level Skill.

#### `type AICreateSkillResponse` (struct)

```go
type AICreateSkillResponse struct {
	// Data is the data field.
	Data AICreateSkillResponseData `json:"data,omitzero"`
}
```

AICreateSkillResponse represents a ClickUp API AI object.

**Campos:**

- `Data` (`AICreateSkillResponseData`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type AICreateSkillResponseData` (struct)

```go
type AICreateSkillResponseData struct {
	// ID: The ID of the Skill.
	ID StringID `json:"id,omitempty"`
	// Name: The name of the Skill.
	Name string `json:"name,omitempty"`
	// Summary: A short description of what the Skill does. Empty when none is set.
	Summary string `json:"summary,omitempty"`
	// Category: The category of a top-level Skill, as the option name of the Workspace Category dropdown without its leading emoji. O...
	Category string `json:"category,omitempty"`
	// Status: The status of the Skill.
	Status string `json:"status,omitempty"`
	// CreatorID: The ID of the user who created the Skill.
	CreatorID StringID `json:"creator_id,omitempty"`
	// SubSkillCount: The number of direct sub-skills you can read.
	SubSkillCount FlexInt `json:"sub_skill_count,omitempty"`
	// FileCount: The number of files attached to the Skill, including any you cannot download.
	FileCount FlexInt `json:"file_count,omitempty"`
	// VersionID: An opaque value that changes whenever the Skill, any sub-skill at any depth or any of their files changes. Compare it...
	VersionID StringID `json:"version_id,omitempty"`
	// DateCreated: When the Skill was created, in milliseconds since the Unix epoch.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated: When the Skill was last updated, in milliseconds since the Unix epoch.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// Instructions: The instructions of the Skill, as Markdown.
	Instructions string `json:"instructions,omitempty"`
	// ParentID: The ID of the direct parent Skill. Present on a sub-skill whose parent you can read, omitted on top-level Skills.
	ParentID StringID `json:"parent_id,omitempty"`
	// SubSkills: The direct sub-skills you can read, in creation order, at most 100. Read each one with Get Skill.
	SubSkills []AICreateSkillResponseDataSubSkill `json:"sub_skills,omitempty"`
	// Files: The files attached to this Skill that you can download, in upload order, at most 100. Can be fewer than file_count.
	Files []AICreateSkillResponseDataFile `json:"files,omitempty"`
}
```

AICreateSkillResponseData represents a ClickUp API AI object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the Skill.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: The name of the Skill.
- `Summary` (`string`) — tag ``json:"summary,omitempty"``: Summary: A short description of what the Skill does. Empty when none is set.
- `Category` (`string`) — tag ``json:"category,omitempty"``: Category: The category of a top-level Skill, as the option name of the Workspace Category dropdown without its leading emoji. O...
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status: The status of the Skill.
- `CreatorID` (`StringID`) — tag ``json:"creator_id,omitempty"``: CreatorID: The ID of the user who created the Skill.
- `SubSkillCount` (`FlexInt`) — tag ``json:"sub_skill_count,omitempty"``: SubSkillCount: The number of direct sub-skills you can read.
- `FileCount` (`FlexInt`) — tag ``json:"file_count,omitempty"``: FileCount: The number of files attached to the Skill, including any you cannot download.
- `VersionID` (`StringID`) — tag ``json:"version_id,omitempty"``: VersionID: An opaque value that changes whenever the Skill, any sub-skill at any depth or any of their files changes. Compare it...
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated: When the Skill was created, in milliseconds since the Unix epoch.
- `DateUpdated` (`EpochMillis`) — tag ``json:"date_updated,omitempty"``: DateUpdated: When the Skill was last updated, in milliseconds since the Unix epoch.
- `Instructions` (`string`) — tag ``json:"instructions,omitempty"``: Instructions: The instructions of the Skill, as Markdown.
- `ParentID` (`StringID`) — tag ``json:"parent_id,omitempty"``: ParentID: The ID of the direct parent Skill. Present on a sub-skill whose parent you can read, omitted on top-level Skills.
- `SubSkills` (`[]AICreateSkillResponseDataSubSkill`) — tag ``json:"sub_skills,omitempty"``: SubSkills: The direct sub-skills you can read, in creation order, at most 100. Read each one with Get Skill.
- `Files` (`[]AICreateSkillResponseDataFile`) — tag ``json:"files,omitempty"``: Files: The files attached to this Skill that you can download, in upload order, at most 100. Can be fewer than file_count.

#### `type AICreateSkillResponseDataFile` (struct)

```go
type AICreateSkillResponseDataFile struct {
	// ID: The ID of the file.
	ID StringID `json:"id,omitempty"`
	// Name: The file name.
	Name string `json:"name,omitempty"`
	// MimeType: The MIME type of the file.
	MimeType string `json:"mime_type,omitempty"`
	// Size: The size of the file in bytes.
	Size FlexInt `json:"size,omitempty"`
	// URL: The URL to download the file from.
	URL string `json:"url,omitempty"`
	// DateUpdated: When the file was last updated, in milliseconds since the Unix epoch.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
}
```

AICreateSkillResponseDataFile represents a ClickUp API AI object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the file.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: The file name.
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType: The MIME type of the file.
- `Size` (`FlexInt`) — tag ``json:"size,omitempty"``: Size: The size of the file in bytes.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL: The URL to download the file from.
- `DateUpdated` (`EpochMillis`) — tag ``json:"date_updated,omitempty"``: DateUpdated: When the file was last updated, in milliseconds since the Unix epoch.

#### `type AICreateSkillResponseDataSubSkill` (struct)

```go
type AICreateSkillResponseDataSubSkill struct {
	// ID: The ID of the sub-skill.
	ID StringID `json:"id,omitempty"`
	// Name: The name of the sub-skill.
	Name string `json:"name,omitempty"`
	// Summary: A short description of what the sub-skill does. Empty when none is set.
	Summary string `json:"summary,omitempty"`
	// Status: The status of the sub-skill.
	Status string `json:"status,omitempty"`
	// VersionID: An opaque value that changes whenever the sub-skill or anything under it changes.
	VersionID StringID `json:"version_id,omitempty"`
}
```

AICreateSkillResponseDataSubSkill represents a ClickUp API AI object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the sub-skill.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: The name of the sub-skill.
- `Summary` (`string`) — tag ``json:"summary,omitempty"``: Summary: A short description of what the sub-skill does. Empty when none is set.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status: The status of the sub-skill.
- `VersionID` (`StringID`) — tag ``json:"version_id,omitempty"``: VersionID: An opaque value that changes whenever the sub-skill or anything under it changes.

#### `type AIGetCreditUsageOptions` (struct)

```go
type AIGetCreditUsageOptions struct {
	// Month sets the month query parameter.
	Month string
}
```

AIGetCreditUsageOptions holds optional query parameters for [AIService.GetCreditUsage].

**Campos:**

- `Month` (`string`): Month sets the month query parameter.

#### `type AIGetCreditUsageResponse` (struct)

```go
type AIGetCreditUsageResponse struct {
	// Data is the data field.
	Data AIGetCreditUsageResponseData `json:"data,omitzero"`
}
```

AIGetCreditUsageResponse represents a ClickUp API AI object.

**Campos:**

- `Data` (`AIGetCreditUsageResponseData`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type AIGetCreditUsageResponseData` (struct)

```go
type AIGetCreditUsageResponseData struct {
	// Period is the period field.
	Period AIGetCreditUsageResponseDataPeriod `json:"period,omitzero"`
	// Scope is the scope field.
	Scope AIGetCreditUsageResponseDataScope `json:"scope,omitzero"`
	// Units is the units field.
	Units AIGetCreditUsageResponseDataUnits `json:"units,omitzero"`
	// Dimensions: The dimensions each row is broken down by.
	Dimensions []string `json:"dimensions,omitempty"`
	// Totals is the totals field.
	Totals AIGetCreditUsageResponseDataTotals `json:"totals,omitzero"`
	// Links is the links field.
	Links AIGetCreditUsageResponseDataLinks `json:"links,omitzero"`
}
```

AIGetCreditUsageResponseData represents a ClickUp API AI object.

**Campos:**

- `Period` (`AIGetCreditUsageResponseDataPeriod`) — tag ``json:"period,omitzero"``: Period is the period field.
- `Scope` (`AIGetCreditUsageResponseDataScope`) — tag ``json:"scope,omitzero"``: Scope is the scope field.
- `Units` (`AIGetCreditUsageResponseDataUnits`) — tag ``json:"units,omitzero"``: Units is the units field.
- `Dimensions` (`[]string`) — tag ``json:"dimensions,omitempty"``: Dimensions: The dimensions each row is broken down by.
- `Totals` (`AIGetCreditUsageResponseDataTotals`) — tag ``json:"totals,omitzero"``: Totals is the totals field.
- `Links` (`AIGetCreditUsageResponseDataLinks`) — tag ``json:"links,omitzero"``: Links is the links field.

#### `type AIGetCreditUsageResponseDataLinks` (struct)

```go
type AIGetCreditUsageResponseDataLinks struct {
	// Rows: The paginated route that serves the rows of this report: one per feature, user and AI agent with credits.
	Rows string `json:"rows,omitempty"`
}
```

AIGetCreditUsageResponseDataLinks represents a ClickUp API AI object.

**Campos:**

- `Rows` (`string`) — tag ``json:"rows,omitempty"``: Rows: The paginated route that serves the rows of this report: one per feature, user and AI agent with credits.

#### `type AIGetCreditUsageResponseDataPeriod` (struct)

```go
type AIGetCreditUsageResponseDataPeriod struct {
	// Month: The reported calendar month (UTC).
	Month string `json:"month,omitempty"`
	// Start: Start of the month, inclusive (ISO 8601, UTC).
	Start string `json:"start,omitempty"`
	// End: End of the month, exclusive (ISO 8601, UTC).
	End string `json:"end,omitempty"`
}
```

AIGetCreditUsageResponseDataPeriod represents a ClickUp API AI object.

**Campos:**

- `Month` (`string`) — tag ``json:"month,omitempty"``: Month: The reported calendar month (UTC).
- `Start` (`string`) — tag ``json:"start,omitempty"``: Start: Start of the month, inclusive (ISO 8601, UTC).
- `End` (`string`) — tag ``json:"end,omitempty"``: End: End of the month, exclusive (ISO 8601, UTC).

#### `type AIGetCreditUsageResponseDataScope` (struct)

```go
type AIGetCreditUsageResponseDataScope struct {
	// WorkspaceID: The Workspace the figures cover.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Features: The credit-consuming AI features the report counts: those the Workspace AI Analytics dashboard shows. A feature the d...
	Features []string `json:"features,omitempty"`
	// UnreportedFeatures: Features left out of the report because the Workspace counts them over a window other than the calendar month, so no ...
	UnreportedFeatures []string `json:"unreported_features,omitempty"`
}
```

AIGetCreditUsageResponseDataScope represents a ClickUp API AI object.

**Campos:**

- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID: The Workspace the figures cover.
- `Features` (`[]string`) — tag ``json:"features,omitempty"``: Features: The credit-consuming AI features the report counts: those the Workspace AI Analytics dashboard shows. A feature the d...
- `UnreportedFeatures` (`[]string`) — tag ``json:"unreported_features,omitempty"``: UnreportedFeatures: Features left out of the report because the Workspace counts them over a window other than the calendar month, so no ...

#### `type AIGetCreditUsageResponseDataTotals` (struct)

```go
type AIGetCreditUsageResponseDataTotals struct {
	// Credits: AI credits consumed across every row.
	Credits float64 `json:"credits,omitempty"`
	// AmountUsd: `credits` in US dollars.
	AmountUsd float64 `json:"amount_usd,omitempty"`
}
```

AIGetCreditUsageResponseDataTotals represents a ClickUp API AI object.

**Campos:**

- `Credits` (`float64`) — tag ``json:"credits,omitempty"``: Credits: AI credits consumed across every row.
- `AmountUsd` (`float64`) — tag ``json:"amount_usd,omitempty"``: AmountUsd: `credits` in US dollars.

#### `type AIGetCreditUsageResponseDataUnits` (struct)

```go
type AIGetCreditUsageResponseDataUnits struct {
	// Credits: Unit of every `credits` value.
	Credits string `json:"credits,omitempty"`
	// Amount: Currency of every `amount_usd` value.
	Amount string `json:"amount,omitempty"`
	// CreditsPerDollar: AI credits per US dollar used to derive `amount_usd`.
	CreditsPerDollar FlexInt `json:"credits_per_dollar,omitempty"`
}
```

AIGetCreditUsageResponseDataUnits represents a ClickUp API AI object.

**Campos:**

- `Credits` (`string`) — tag ``json:"credits,omitempty"``: Credits: Unit of every `credits` value.
- `Amount` (`string`) — tag ``json:"amount,omitempty"``: Amount: Currency of every `amount_usd` value.
- `CreditsPerDollar` (`FlexInt`) — tag ``json:"credits_per_dollar,omitempty"``: CreditsPerDollar: AI credits per US dollar used to derive `amount_usd`.

#### `type AIListCreditUsageRowsOptions` (struct)

```go
type AIListCreditUsageRowsOptions struct {
	// Month sets the month query parameter.
	Month string
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

AIListCreditUsageRowsOptions holds optional query parameters for [AIService.ListCreditUsageRows].

**Campos:**

- `Month` (`string`): Month sets the month query parameter.
- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type AIListCreditUsageRowsResponse` (struct)

```go
type AIListCreditUsageRowsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []AIListCreditUsageRowsResponseDataItem `json:"data,omitempty"`
}
```

AIListCreditUsageRowsResponse represents a ClickUp API AI object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]AIListCreditUsageRowsResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type AIListCreditUsageRowsResponseDataItem` (struct)

```go
type AIListCreditUsageRowsResponseDataItem struct {
	// Feature: The AI feature that consumed the credits. `scope.features` describes each value.
	Feature string `json:"feature,omitempty"`
	// UserID: The user the credits are attributed to. Absent when none was recorded. Join it to the Workspace members to report by ...
	UserID StringID `json:"user_id,omitempty"`
	// AgentID: The AI agent the credits are attributed to. Absent when none was recorded. AI agent IDs are negative numbers; -4 is C...
	AgentID StringID `json:"agent_id,omitempty"`
	// Credits: AI credits consumed: the counted usage times the credits the Workspace pays per unit of this feature, the rate the AI...
	Credits float64 `json:"credits,omitempty"`
	// AmountUsd: `credits` in US dollars.
	AmountUsd float64 `json:"amount_usd,omitempty"`
}
```

AIListCreditUsageRowsResponseDataItem represents a ClickUp API AI object.

**Campos:**

- `Feature` (`string`) — tag ``json:"feature,omitempty"``: Feature: The AI feature that consumed the credits. `scope.features` describes each value.
- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The user the credits are attributed to. Absent when none was recorded. Join it to the Workspace members to report by ...
- `AgentID` (`StringID`) — tag ``json:"agent_id,omitempty"``: AgentID: The AI agent the credits are attributed to. Absent when none was recorded. AI agent IDs are negative numbers; -4 is C...
- `Credits` (`float64`) — tag ``json:"credits,omitempty"``: Credits: AI credits consumed: the counted usage times the credits the Workspace pays per unit of this feature, the rate the AI...
- `AmountUsd` (`float64`) — tag ``json:"amount_usd,omitempty"``: AmountUsd: `credits` in US dollars.

#### `type AIListSkillsOptions` (struct)

```go
type AIListSkillsOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// Status sets the status query parameter.
	Status string
	// Category sets the category query parameter.
	Category string
	// CreatorID sets the creator_id query parameter.
	CreatorID string
	// Query sets the query query parameter.
	Query string
}
```

AIListSkillsOptions holds optional query parameters for [AIService.ListSkills].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.
- `Status` (`string`): Status sets the status query parameter.
- `Category` (`string`): Category sets the category query parameter.
- `CreatorID` (`string`): CreatorID sets the creator_id query parameter.
- `Query` (`string`): Query sets the query query parameter.

#### `type AIListSkillsResponse` (struct)

```go
type AIListSkillsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []AIListSkillsResponseDataItem `json:"data,omitempty"`
}
```

AIListSkillsResponse represents a ClickUp API AI object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]AIListSkillsResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type AIListSkillsResponseDataItem` (struct)

```go
type AIListSkillsResponseDataItem struct {
	// ID: The ID of the Skill.
	ID StringID `json:"id,omitempty"`
	// Name: The name of the Skill.
	Name string `json:"name,omitempty"`
	// Summary: A short description of what the Skill does. Empty when none is set.
	Summary string `json:"summary,omitempty"`
	// Category: The category of a top-level Skill, as the option name of the Workspace Category dropdown without its leading emoji. O...
	Category string `json:"category,omitempty"`
	// Status: The status of the Skill.
	Status string `json:"status,omitempty"`
	// CreatorID: The ID of the user who created the Skill.
	CreatorID StringID `json:"creator_id,omitempty"`
	// SubSkillCount: The number of direct sub-skills you can read.
	SubSkillCount FlexInt `json:"sub_skill_count,omitempty"`
	// FileCount: The number of files attached to the Skill, including any you cannot download.
	FileCount FlexInt `json:"file_count,omitempty"`
	// VersionID: An opaque value that changes whenever the Skill, any sub-skill at any depth or any of their files changes. Compare it...
	VersionID StringID `json:"version_id,omitempty"`
	// DateCreated: When the Skill was created, in milliseconds since the Unix epoch.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated: When the Skill was last updated, in milliseconds since the Unix epoch.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
}
```

AIListSkillsResponseDataItem represents a ClickUp API AI object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the Skill.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: The name of the Skill.
- `Summary` (`string`) — tag ``json:"summary,omitempty"``: Summary: A short description of what the Skill does. Empty when none is set.
- `Category` (`string`) — tag ``json:"category,omitempty"``: Category: The category of a top-level Skill, as the option name of the Workspace Category dropdown without its leading emoji. O...
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status: The status of the Skill.
- `CreatorID` (`StringID`) — tag ``json:"creator_id,omitempty"``: CreatorID: The ID of the user who created the Skill.
- `SubSkillCount` (`FlexInt`) — tag ``json:"sub_skill_count,omitempty"``: SubSkillCount: The number of direct sub-skills you can read.
- `FileCount` (`FlexInt`) — tag ``json:"file_count,omitempty"``: FileCount: The number of files attached to the Skill, including any you cannot download.
- `VersionID` (`StringID`) — tag ``json:"version_id,omitempty"``: VersionID: An opaque value that changes whenever the Skill, any sub-skill at any depth or any of their files changes. Compare it...
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated: When the Skill was created, in milliseconds since the Unix epoch.
- `DateUpdated` (`EpochMillis`) — tag ``json:"date_updated,omitempty"``: DateUpdated: When the Skill was last updated, in milliseconds since the Unix epoch.

#### `type AIService` (struct)

```go
type AIService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

AIService provides operations for ClickUp AI endpoints.

**Métodos:**

```go
func (s *AIService) CreateSkill(ctx context.Context, workspaceID string, req AICreateSkillRequest) (AICreateSkillResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req AICreateSkillRequest`
- **Retornos:** `AICreateSkillResponse`, `*Response`, `error`

CreateSkill calls POST /api/v3/workspaces/{workspace_id}/ai/skills (Create AI Skill).

```go
func (s *AIService) DeleteSkill(ctx context.Context, workspaceID string, skillID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `skillID string`
- **Retornos:** `*Response`, `error`

DeleteSkill calls DELETE /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id} (Delete AI Skill).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *AIService) GetCreditUsage(ctx context.Context, workspaceID string, opts *AIGetCreditUsageOptions) (AIGetCreditUsageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *AIGetCreditUsageOptions`
- **Retornos:** `AIGetCreditUsageResponse`, `*Response`, `error`

GetCreditUsage calls GET /api/v3/workspaces/{workspace_id}/ai_credit_usage (Retrieve AI credit usage).

```go
func (s *AIService) GetSkill(ctx context.Context, workspaceID string, skillID string) (AICreateSkillResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `skillID string`
- **Retornos:** `AICreateSkillResponse`, `*Response`, `error`

GetSkill calls GET /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id} (Retrieve an AI Skill).

```go
func (s *AIService) ListCreditUsageRows(ctx context.Context, workspaceID string, opts *AIListCreditUsageRowsOptions) (AIListCreditUsageRowsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *AIListCreditUsageRowsOptions`
- **Retornos:** `AIListCreditUsageRowsResponse`, `*Response`, `error`

ListCreditUsageRows calls GET /api/v3/workspaces/{workspace_id}/ai_credit_usage/rows (Retrieve AI credit usage rows).

```go
func (s *AIService) ListSkills(ctx context.Context, workspaceID string, opts *AIListSkillsOptions) (AIListSkillsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *AIListSkillsOptions`
- **Retornos:** `AIListSkillsResponse`, `*Response`, `error`

ListSkills calls GET /api/v3/workspaces/{workspace_id}/ai/skills (Retrieve AI Skills).

```go
func (s *AIService) UpdateSkill(ctx context.Context, workspaceID string, skillID string, req AIUpdateSkillRequest) (AICreateSkillResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `skillID string`, `req AIUpdateSkillRequest`
- **Retornos:** `AICreateSkillResponse`, `*Response`, `error`

UpdateSkill calls PATCH /api/v3/workspaces/{workspace_id}/ai/skills/{skill_id} (Update AI Skill).

#### `type AIUpdateSkillRequest` (struct)

```go
type AIUpdateSkillRequest struct {
	// Name: The new name of the Skill.
	Name *string `json:"name,omitempty"`
	// Instructions: The new instructions of the Skill, as Markdown. They replace the current instructions.
	Instructions *string `json:"instructions,omitempty"`
	// Summary: The new summary of the Skill. An empty string clears it.
	Summary *string `json:"summary,omitempty"`
	// Category: The new category of a top-level Skill: an option name of the Workspace Category dropdown, matched case-insensitively ...
	Category *string `json:"category,omitempty"`
	// Status: The new status of the Skill: draft is visible only to its creator and can be set by the creator alone, active is load...
	Status *string `json:"status,omitempty"`
}
```

AIUpdateSkillRequest represents a ClickUp API AI object.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name: The new name of the Skill.
- `Instructions` (`*string`) — tag ``json:"instructions,omitempty"``: Instructions: The new instructions of the Skill, as Markdown. They replace the current instructions.
- `Summary` (`*string`) — tag ``json:"summary,omitempty"``: Summary: The new summary of the Skill. An empty string clears it.
- `Category` (`*string`) — tag ``json:"category,omitempty"``: Category: The new category of a top-level Skill: an option name of the Workspace Category dropdown, matched case-insensitively ...
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status: The new status of the Skill: draft is visible only to its creator and can be set by the creator alone, active is load...

#### `type APIError` (struct)

```go
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body
	// (ECODE in v2, error in OIDC, or code in structured errors), if any.
	Code string
	// Message is the human-readable error message parsed from the response body
	// (err in v2, message in v3, or error_description in OIDC), if any.
	Message string
	// TraceID is the trace identifier returned by ClickUp API v3 errors, if any.
	TraceID string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers
	// (or TraceID when headers omit a request ID), if present.
	RequestID string
	// RetryAfter is the parsed Retry-After duration, when provided by the server.
	RetryAfter time.Duration
	// RateLimit holds quota metadata parsed from X-RateLimit-* response headers.
	RateLimit RateLimit
	// Header is a cloned copy of the response headers with Set-Cookie removed.
	Header http.Header
	// Body holds up to 64 KiB of the redacted raw response body for inspection.
	Body []byte
}
```

APIError represents an HTTP error response returned by the ClickUp v2, v3,
or OIDC API. Any credential or [Secret] value of at least 6 characters sent
in the failing call is replaced with "[REDACTED]" across all text fields and
Body.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code parsed from the response body
- `Message` (`string`): Message is the human-readable error message parsed from the response body
- `TraceID` (`string`): TraceID is the trace identifier returned by ClickUp API v3 errors, if any.
- `Errors` (`[]ErrorItem`): Errors holds individual error items parsed from a multi-error response
- `RequestID` (`string`): RequestID is the server-assigned request identifier from response headers
- `RetryAfter` (`time.Duration`): RetryAfter is the parsed Retry-After duration, when provided by the server.
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from X-RateLimit-* response headers.
- `Header` (`http.Header`): Header is a cloned copy of the response headers with Set-Cookie removed.
- `Body` (`[]byte`): Body holds up to 64 KiB of the redacted raw response body for inspection.

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface. It formats status, code, message or
item summaries, and request/trace ID with bounded length and without exposing
the raw response body or credentials.

```go
func (e *APIError) HasCode(code string) bool
```

- **Parâmetros:** `code string`
- **Retornos:** `bool`

HasCode reports whether code matches [APIError.Code] or the [ErrorItem.Code]
of any entry in [APIError.Errors]. It returns false when e is nil or code is
empty.

```go
func (e *APIError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches the sentinel error corresponding to
[APIError.StatusCode].

#### `type AppliedObject` (struct)

```go
type AppliedObject struct {
	// ObjectType is the entity type code (19 for custom task type).
	ObjectType FlexInt `json:"object_type,omitempty"`
	// ObjectID is the custom task type identifier matching task custom_item_id.
	ObjectID FlexInt `json:"object_id,omitempty"`
}
```

AppliedObject identifies a custom task type to which a [CustomField] is scoped.

**Campos:**

- `ObjectType` (`FlexInt`) — tag ``json:"object_type,omitempty"``: ObjectType is the entity type code (19 for custom task type).
- `ObjectID` (`FlexInt`) — tag ``json:"object_id,omitempty"``: ObjectID is the custom task type identifier matching task custom_item_id.

#### `type Attachment` (struct)

```go
type Attachment struct {
	// ID is the attachment identifier.
	ID StringID `json:"id,omitempty"`
	// Version is the attachment version string.
	Version StringID `json:"version,omitempty"`
	// Date is the upload timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// Title is the attachment display title or filename.
	Title string `json:"title,omitempty"`
	// Extension is the file extension without leading dot.
	Extension string `json:"extension,omitempty"`
	// ThumbnailSmall is the URL of the small thumbnail image.
	ThumbnailSmall string `json:"thumbnail_small,omitempty"`
	// ThumbnailMedium is the URL of the medium thumbnail image.
	ThumbnailMedium string `json:"thumbnail_medium,omitempty"`
	// ThumbnailLarge is the URL of the large thumbnail image.
	ThumbnailLarge string `json:"thumbnail_large,omitempty"`
	// URL is the primary attachment URL.
	URL string `json:"url,omitempty"`
	// URLWQuery is the signed attachment URL with query parameters.
	URLWQuery string `json:"url_w_query,omitempty"`
	// URLWHost is the attachment URL with host.
	URLWHost string `json:"url_w_host,omitempty"`
	// IsFolder reports whether the attachment represents a folder.
	IsFolder *bool `json:"is_folder,omitempty"`
	// Mimetype is the MIME media type of the attachment (API v2 spelling).
	Mimetype string `json:"mimetype,omitempty"`
	// MimeType is the MIME media type of the attachment (API v3 spelling).
	MimeType string `json:"mime_type,omitempty"`
	// UserID is the uploader user ID (API v3).
	UserID StringID `json:"user_id,omitempty"`
	// DateCreated is the creation timestamp in milliseconds (API v3).
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated is the last update timestamp in milliseconds (API v3).
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// Hidden reports whether the attachment is hidden.
	Hidden bool `json:"hidden,omitempty"`
	// ParentID is the parent entity identifier.
	ParentID StringID `json:"parent_id,omitempty"`
	// Size is the file size in bytes.
	Size FlexInt `json:"size,omitempty"`
	// TotalComments is the total number of comments on the attachment.
	TotalComments FlexInt `json:"total_comments,omitempty"`
	// ResolvedComments is the number of resolved comments on the attachment.
	ResolvedComments FlexInt `json:"resolved_comments,omitempty"`
	// User is the user who uploaded the attachment.
	User *User `json:"user,omitempty"`
	// Deleted reports whether the attachment was deleted.
	Deleted bool `json:"deleted,omitempty"`
	// Orientation is the image orientation, if applicable.
	Orientation string `json:"orientation,omitempty"`
	// Type is the numeric attachment type code.
	Type FlexInt `json:"type,omitempty"`
	// Source is the numeric attachment source code.
	Source FlexInt `json:"source,omitempty"`
	// EmailData holds email metadata when the attachment originated from email.
	EmailData *AttachmentEmailData `json:"email_data,omitempty"`
	// WorkspaceID is the Workspace identifier (populated by API v3).
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// ParentCommentType is the parent comment type code (populated by API v3).
	ParentCommentType FlexInt `json:"parent_comment_type,omitempty"`
	// ParentEntityType is the parent entity type (populated by API v3).
	ParentEntityType string `json:"parent_entity_type,omitempty"`
	// Signed reports whether the attachment URL is signed (populated by API v3).
	Signed *bool `json:"signed,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Attachment represents a file attachment on a ClickUp Task, Comment, Custom
Field, or Chat Channel (unified across v2 and v3).

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the attachment identifier.
- `Version` (`StringID`) — tag ``json:"version,omitempty"``: Version is the attachment version string.
- `Date` (`EpochMillis`) — tag ``json:"date,omitempty"``: Date is the upload timestamp in milliseconds.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the attachment display title or filename.
- `Extension` (`string`) — tag ``json:"extension,omitempty"``: Extension is the file extension without leading dot.
- `ThumbnailSmall` (`string`) — tag ``json:"thumbnail_small,omitempty"``: ThumbnailSmall is the URL of the small thumbnail image.
- `ThumbnailMedium` (`string`) — tag ``json:"thumbnail_medium,omitempty"``: ThumbnailMedium is the URL of the medium thumbnail image.
- `ThumbnailLarge` (`string`) — tag ``json:"thumbnail_large,omitempty"``: ThumbnailLarge is the URL of the large thumbnail image.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the primary attachment URL.
- `URLWQuery` (`string`) — tag ``json:"url_w_query,omitempty"``: URLWQuery is the signed attachment URL with query parameters.
- `URLWHost` (`string`) — tag ``json:"url_w_host,omitempty"``: URLWHost is the attachment URL with host.
- `IsFolder` (`*bool`) — tag ``json:"is_folder,omitempty"``: IsFolder reports whether the attachment represents a folder.
- `Mimetype` (`string`) — tag ``json:"mimetype,omitempty"``: Mimetype is the MIME media type of the attachment (API v2 spelling).
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType is the MIME media type of the attachment (API v3 spelling).
- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID is the uploader user ID (API v3).
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds (API v3).
- `DateUpdated` (`EpochMillis`) — tag ``json:"date_updated,omitempty"``: DateUpdated is the last update timestamp in milliseconds (API v3).
- `Hidden` (`bool`) — tag ``json:"hidden,omitempty"``: Hidden reports whether the attachment is hidden.
- `ParentID` (`StringID`) — tag ``json:"parent_id,omitempty"``: ParentID is the parent entity identifier.
- `Size` (`FlexInt`) — tag ``json:"size,omitempty"``: Size is the file size in bytes.
- `TotalComments` (`FlexInt`) — tag ``json:"total_comments,omitempty"``: TotalComments is the total number of comments on the attachment.
- `ResolvedComments` (`FlexInt`) — tag ``json:"resolved_comments,omitempty"``: ResolvedComments is the number of resolved comments on the attachment.
- `User` (`*User`) — tag ``json:"user,omitempty"``: User is the user who uploaded the attachment.
- `Deleted` (`bool`) — tag ``json:"deleted,omitempty"``: Deleted reports whether the attachment was deleted.
- `Orientation` (`string`) — tag ``json:"orientation,omitempty"``: Orientation is the image orientation, if applicable.
- `Type` (`FlexInt`) — tag ``json:"type,omitempty"``: Type is the numeric attachment type code.
- `Source` (`FlexInt`) — tag ``json:"source,omitempty"``: Source is the numeric attachment source code.
- `EmailData` (`*AttachmentEmailData`) — tag ``json:"email_data,omitempty"``: EmailData holds email metadata when the attachment originated from email.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the Workspace identifier (populated by API v3).
- `ParentCommentType` (`FlexInt`) — tag ``json:"parent_comment_type,omitempty"``: ParentCommentType is the parent comment type code (populated by API v3).
- `ParentEntityType` (`string`) — tag ``json:"parent_entity_type,omitempty"``: ParentEntityType is the parent entity type (populated by API v3).
- `Signed` (`*bool`) — tag ``json:"signed,omitempty"``: Signed reports whether the attachment URL is signed (populated by API v3).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Attachment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Attachment, re-emitting any preserved Extra fields.

```go
func (v *Attachment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Attachment, capturing unknown fields in Extra.

#### `type AttachmentEmailData` (struct)

```go
type AttachmentEmailData struct {
	// From is the email sender address.
	From string `json:"from,omitempty"`
	// To is the email recipient address.
	To string `json:"to,omitempty"`
	// Subject is the email subject line.
	Subject string `json:"subject,omitempty"`
}
```

AttachmentEmailData holds optional email metadata associated with an email
attachment on a task.

**Campos:**

- `From` (`string`) — tag ``json:"from,omitempty"``: From is the email sender address.
- `To` (`string`) — tag ``json:"to,omitempty"``: To is the email recipient address.
- `Subject` (`string`) — tag ``json:"subject,omitempty"``: Subject is the email subject line.

#### `type AttachmentsCreateInput` (struct)

```go
type AttachmentsCreateInput struct {
	// Filename is the attachment file name (must not contain control characters).
	Filename string
	// ContentType is the optional MIME media type (validated via mime.ParseMediaType).
	ContentType string
	// Reader streams the attachment content (up to 1 GiB).
	Reader io.Reader
	// ThumbnailFilename is the optional thumbnail file name.
	ThumbnailFilename string
	// ThumbnailContentType is the optional thumbnail MIME media type.
	ThumbnailContentType string
	// ThumbnailReader optionally streams a thumbnail image.
	ThumbnailReader io.Reader
	// DisplayFilename optionally overrides the stored filename form field.
	DisplayFilename string
}
```

AttachmentsCreateInput holds the streamed file and metadata for [AttachmentsService.Create].
Files up to 1 GiB are streamed with an inactivity timeout; if Reader
implements io.Closer, the caller owns closing it and must not reuse it
after canceling ctx.

**Campos:**

- `Filename` (`string`): Filename is the attachment file name (must not contain control characters).
- `ContentType` (`string`): ContentType is the optional MIME media type (validated via mime.ParseMediaType).
- `Reader` (`io.Reader`): Reader streams the attachment content (up to 1 GiB).
- `ThumbnailFilename` (`string`): ThumbnailFilename is the optional thumbnail file name.
- `ThumbnailContentType` (`string`): ThumbnailContentType is the optional thumbnail MIME media type.
- `ThumbnailReader` (`io.Reader`): ThumbnailReader optionally streams a thumbnail image.
- `DisplayFilename` (`string`): DisplayFilename optionally overrides the stored filename form field.

#### `type AttachmentsCreateTaskAttachmentInput` (struct)

```go
type AttachmentsCreateTaskAttachmentInput struct {
	// Filename is the attachment file name (must not contain control characters).
	Filename string
	// ContentType is the optional MIME media type (validated via mime.ParseMediaType).
	ContentType string
	// Reader streams the attachment content (up to 1 GiB).
	Reader io.Reader
}
```

AttachmentsCreateTaskAttachmentInput holds the streamed file and metadata for [AttachmentsService.CreateTaskAttachment].
Files up to 1 GiB are streamed with an inactivity timeout; if Reader
implements io.Closer, the caller owns closing it and must not reuse it
after canceling ctx.

**Campos:**

- `Filename` (`string`): Filename is the attachment file name (must not contain control characters).
- `ContentType` (`string`): ContentType is the optional MIME media type (validated via mime.ParseMediaType).
- `Reader` (`io.Reader`): Reader streams the attachment content (up to 1 GiB).

#### `type AttachmentsCreateTaskAttachmentOptions` (struct)

```go
type AttachmentsCreateTaskAttachmentOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

AttachmentsCreateTaskAttachmentOptions holds optional query parameters for [AttachmentsService.CreateTaskAttachment].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type AttachmentsListOptions` (struct)

```go
type AttachmentsListOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

AttachmentsListOptions holds optional query parameters for [AttachmentsService.List].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type AttachmentsListResponse` (struct)

```go
type AttachmentsListResponse struct {
	// NextCursor is the opaque cursor for the next page, or empty when done.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data lists the returned [Attachment] records.
	Data []Attachment `json:"data,omitempty"`
}
```

AttachmentsListResponse is the cursor-paginated envelope returned by
[AttachmentsService.List] (API v3).

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque cursor for the next page, or empty when done.
- `Data` (`[]Attachment`) — tag ``json:"data,omitempty"``: Data lists the returned [Attachment] records.

#### `type AttachmentsService` (struct)

```go
type AttachmentsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

AttachmentsService provides operations for ClickUp Attachments endpoints.

**Métodos:**

```go
func (s *AttachmentsService) All(ctx context.Context, workspaceID, entityType, entityID string, opts *AttachmentsListOptions) iter.Seq2[Attachment, error]
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `entityType string`, `entityID string`, `opts *AttachmentsListOptions`
- **Retornos:** `iter.Seq2[Attachment, error]`

All returns an [iter.Seq2] iterator over all v3 attachments on an entity,
following ClickUp API v3 next_cursor tokens.

```go
func (s *AttachmentsService) Create(ctx context.Context, workspaceID string, entityType string, entityID string, in AttachmentsCreateInput) (Attachment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `entityType string`, `entityID string`, `in AttachmentsCreateInput`
- **Retornos:** `Attachment`, `*Response`, `error`

Create calls POST /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments (Create an attachment on an entity).

```go
func (s *AttachmentsService) CreateTaskAttachment(ctx context.Context, taskID string, in AttachmentsCreateTaskAttachmentInput, opts *AttachmentsCreateTaskAttachmentOptions) (Attachment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `in AttachmentsCreateTaskAttachmentInput`, `opts *AttachmentsCreateTaskAttachmentOptions`
- **Retornos:** `Attachment`, `*Response`, `error`

CreateTaskAttachment calls POST /v2/task/{task_id}/attachment (Create Task Attachment).

```go
func (s *AttachmentsService) Delete(ctx context.Context, workspaceID string, attachmentID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `attachmentID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /api/v3/workspaces/{workspace_id}/attachments/{attachment_id} (Delete an attachment).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *AttachmentsService) List(ctx context.Context, workspaceID string, entityType string, entityID string, opts *AttachmentsListOptions) (AttachmentsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `entityType string`, `entityID string`, `opts *AttachmentsListOptions`
- **Retornos:** `AttachmentsListResponse`, `*Response`, `error`

List calls GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments (Retrieve the attachments of an entity).

#### `type AuditLogsQueryOptions` (struct)

```go
type AuditLogsQueryOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

AuditLogsQueryOptions holds optional query parameters for [AuditLogsService.Query].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type AuditLogsQueryRequest` (struct)

```go
type AuditLogsQueryRequest struct {
	// Filter: The criteria to filter logs by.
	Filter AuditLogsQueryRequestFilter `json:"filter,omitzero"`
	// Applicability: The type of logs to return. Most use cases use `auth-and-security`.
	Applicability *string `json:"applicability,omitempty"`
}
```

AuditLogsQueryRequest represents a ClickUp API AuditLogs object.

**Campos:**

- `Filter` (`AuditLogsQueryRequestFilter`) — tag ``json:"filter,omitzero"``: Filter: The criteria to filter logs by.
- `Applicability` (`*string`) — tag ``json:"applicability,omitempty"``: Applicability: The type of logs to return. Most use cases use `auth-and-security`.

#### `type AuditLogsQueryRequestFilter` (struct)

```go
type AuditLogsQueryRequestFilter struct {
	// UserID: The IDs of the users whose events to return.
	UserID []string `json:"userId,omitempty"`
	// EventType: The types of events to return.
	EventType []string `json:"eventType,omitempty"`
	// EventStatus: The statuses of events to return.
	EventStatus []string `json:"eventStatus,omitempty"`
	// StartTime: Only return events that started at or after this time, in Unix epoch milliseconds. A time older than the Workspace's ...
	StartTime *int64 `json:"startTime,omitempty"`
	// EndTime: Only return events that started at or before this time, in Unix epoch milliseconds.
	EndTime *int64 `json:"endTime,omitempty"`
}
```

AuditLogsQueryRequestFilter represents a ClickUp API AuditLogs object.

**Campos:**

- `UserID` (`[]string`) — tag ``json:"userId,omitempty"``: UserID: The IDs of the users whose events to return.
- `EventType` (`[]string`) — tag ``json:"eventType,omitempty"``: EventType: The types of events to return.
- `EventStatus` (`[]string`) — tag ``json:"eventStatus,omitempty"``: EventStatus: The statuses of events to return.
- `StartTime` (`*int64`) — tag ``json:"startTime,omitempty"``: StartTime: Only return events that started at or after this time, in Unix epoch milliseconds. A time older than the Workspace's ...
- `EndTime` (`*int64`) — tag ``json:"endTime,omitempty"``: EndTime: Only return events that started at or before this time, in Unix epoch milliseconds.

#### `type AuditLogsQueryResponse` (struct)

```go
type AuditLogsQueryResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []AuditLogsQueryResponseDataItem `json:"data,omitempty"`
}
```

AuditLogsQueryResponse represents a ClickUp API AuditLogs object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]AuditLogsQueryResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type AuditLogsQueryResponseDataItem` (struct)

```go
type AuditLogsQueryResponseDataItem struct {
	// AppName: Name of the ClickUp application or service that emitted the event.
	AppName string `json:"appName,omitempty"`
	// AuditEventID: Unique identifier of the audit log event.
	AuditEventID string `json:"auditEventId,omitempty"`
	// AutomationID: Identifier of the automation associated with the event, if any.
	AutomationID string `json:"automationId,omitempty"`
	// AutomationName: Name of the automation associated with the event, if any.
	AutomationName string `json:"automationName,omitempty"`
	// EndTime: Time the event ended.
	EndTime string `json:"endTime,omitempty"`
	// EndTimestamp: Time the event ended, in epoch milliseconds.
	EndTimestamp float64 `json:"endTimestamp,omitempty"`
	// EntityID: Identifier of the entity the event relates to, if any.
	EntityID string `json:"entityId,omitempty"`
	// EntityName: Name of the entity the event relates to, if any.
	EntityName string `json:"entityName,omitempty"`
	// ErrorMessage: Error message for failed events, if any.
	ErrorMessage string `json:"errorMessage,omitempty"`
	// EventData: Free-form event-specific payload per audit event type; see https://developer.clickup.com/reference/queryauditlog.
	EventData json.RawMessage `json:"eventData,omitempty"`
	// EventStatus: Status of the event.
	EventStatus string `json:"eventStatus,omitempty"`
	// EventType: Type of the event.
	EventType string `json:"eventType,omitempty"`
	// LogType: Internal audit log type discriminator.
	LogType float64 `json:"logType,omitempty"`
	// PartitionKey: Internal retention partition key.
	PartitionKey float64 `json:"partitionKey,omitempty"`
	// StartTime: Time the event started. Pagination is anchored to this value.
	StartTime string `json:"startTime,omitempty"`
	// StartTimestamp: Time the event started, in epoch milliseconds.
	StartTimestamp float64 `json:"startTimestamp,omitempty"`
	// TaskID: Identifier of the task the event relates to, if any.
	TaskID string `json:"taskId,omitempty"`
	// TaskName: Name of the task the event relates to, if any.
	TaskName string `json:"taskName,omitempty"`
	// Title: Title of the event, if any.
	Title string `json:"title,omitempty"`
	// TraceID: Identifier of the trace the event belongs to.
	TraceID string `json:"traceId,omitempty"`
	// TraceSummaryID: Identifier of the trace summary the event belongs to, if any.
	TraceSummaryID string `json:"traceSummaryId,omitempty"`
	// TriggerUserID: ID of the user that triggered the event, if different from the actor.
	TriggerUserID float64 `json:"triggerUserId,omitempty"`
	// UserID: ID of the user that performed the action.
	UserID float64 `json:"userId,omitempty"`
	// UserType: Internal type of the acting user.
	UserType float64 `json:"userType,omitempty"`
	// VisibilityLevel: Internal visibility level of the event.
	VisibilityLevel float64 `json:"visibilityLevel,omitempty"`
	// WorkspaceID: ID of the Workspace the event belongs to.
	WorkspaceID float64 `json:"workspaceId,omitempty"`
}
```

AuditLogsQueryResponseDataItem represents a ClickUp API AuditLogs object.

**Campos:**

- `AppName` (`string`) — tag ``json:"appName,omitempty"``: AppName: Name of the ClickUp application or service that emitted the event.
- `AuditEventID` (`string`) — tag ``json:"auditEventId,omitempty"``: AuditEventID: Unique identifier of the audit log event.
- `AutomationID` (`string`) — tag ``json:"automationId,omitempty"``: AutomationID: Identifier of the automation associated with the event, if any.
- `AutomationName` (`string`) — tag ``json:"automationName,omitempty"``: AutomationName: Name of the automation associated with the event, if any.
- `EndTime` (`string`) — tag ``json:"endTime,omitempty"``: EndTime: Time the event ended.
- `EndTimestamp` (`float64`) — tag ``json:"endTimestamp,omitempty"``: EndTimestamp: Time the event ended, in epoch milliseconds.
- `EntityID` (`string`) — tag ``json:"entityId,omitempty"``: EntityID: Identifier of the entity the event relates to, if any.
- `EntityName` (`string`) — tag ``json:"entityName,omitempty"``: EntityName: Name of the entity the event relates to, if any.
- `ErrorMessage` (`string`) — tag ``json:"errorMessage,omitempty"``: ErrorMessage: Error message for failed events, if any.
- `EventData` (`json.RawMessage`) — tag ``json:"eventData,omitempty"``: EventData: Free-form event-specific payload per audit event type; see https://developer.clickup.com/reference/queryauditlog.
- `EventStatus` (`string`) — tag ``json:"eventStatus,omitempty"``: EventStatus: Status of the event.
- `EventType` (`string`) — tag ``json:"eventType,omitempty"``: EventType: Type of the event.
- `LogType` (`float64`) — tag ``json:"logType,omitempty"``: LogType: Internal audit log type discriminator.
- `PartitionKey` (`float64`) — tag ``json:"partitionKey,omitempty"``: PartitionKey: Internal retention partition key.
- `StartTime` (`string`) — tag ``json:"startTime,omitempty"``: StartTime: Time the event started. Pagination is anchored to this value.
- `StartTimestamp` (`float64`) — tag ``json:"startTimestamp,omitempty"``: StartTimestamp: Time the event started, in epoch milliseconds.
- `TaskID` (`string`) — tag ``json:"taskId,omitempty"``: TaskID: Identifier of the task the event relates to, if any.
- `TaskName` (`string`) — tag ``json:"taskName,omitempty"``: TaskName: Name of the task the event relates to, if any.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title: Title of the event, if any.
- `TraceID` (`string`) — tag ``json:"traceId,omitempty"``: TraceID: Identifier of the trace the event belongs to.
- `TraceSummaryID` (`string`) — tag ``json:"traceSummaryId,omitempty"``: TraceSummaryID: Identifier of the trace summary the event belongs to, if any.
- `TriggerUserID` (`float64`) — tag ``json:"triggerUserId,omitempty"``: TriggerUserID: ID of the user that triggered the event, if different from the actor.
- `UserID` (`float64`) — tag ``json:"userId,omitempty"``: UserID: ID of the user that performed the action.
- `UserType` (`float64`) — tag ``json:"userType,omitempty"``: UserType: Internal type of the acting user.
- `VisibilityLevel` (`float64`) — tag ``json:"visibilityLevel,omitempty"``: VisibilityLevel: Internal visibility level of the event.
- `WorkspaceID` (`float64`) — tag ``json:"workspaceId,omitempty"``: WorkspaceID: ID of the Workspace the event belongs to.

#### `type AuditLogsService` (struct)

```go
type AuditLogsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

AuditLogsService provides operations for ClickUp AuditLogs endpoints.

**Métodos:**

```go
func (s *AuditLogsService) Query(ctx context.Context, workspaceID string, req AuditLogsQueryRequest, opts *AuditLogsQueryOptions) (AuditLogsQueryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req AuditLogsQueryRequest`, `opts *AuditLogsQueryOptions`
- **Retornos:** `AuditLogsQueryResponse`, `*Response`, `error`

Query calls POST /api/v3/workspaces/{workspace_id}/auditlogs (Query Workspace-level audit logs).
Plan requirement: requires ClickUp Enterprise plan.

#### `type AuthExchangeOAuthCodeRequest` (struct)

```go
type AuthExchangeOAuthCodeRequest struct {
	// ClientID: OAuth app client id
	ClientID StringID `json:"client_id,omitempty"`
	// ClientSecret: OAuth app client secret
	ClientSecret Secret `json:"client_secret,omitzero"`
	// Code: Code given in redirect url
	Code string `json:"code,omitempty"`
}
```

AuthExchangeOAuthCodeRequest represents a ClickUp API Auth object.

**Campos:**

- `ClientID` (`StringID`) — tag ``json:"client_id,omitempty"``: ClientID: OAuth app client id
- `ClientSecret` (`Secret`) — tag ``json:"client_secret,omitzero"``: ClientSecret: OAuth app client secret
- `Code` (`string`) — tag ``json:"code,omitempty"``: Code: Code given in redirect url

**Métodos:**

```go
func (r AuthExchangeOAuthCodeRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthExchangeOAuthCodeRequest for the ClickUp API wire format, serializing
Secret fields using their revealed credential values.

#### `type AuthExchangeOAuthCodeResponse` (struct)

```go
type AuthExchangeOAuthCodeResponse struct {
	// AccessToken is the access_token field.
	AccessToken Secret `json:"access_token,omitzero"`
}
```

AuthExchangeOAuthCodeResponse represents a ClickUp API Auth object.

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken is the access_token field.

#### `type AuthGetOIDCJWKSResponse` (struct)

```go
type AuthGetOIDCJWKSResponse struct {
	// Keys is the keys field.
	Keys []AuthGetOIDCJWKSResponseKey `json:"keys,omitempty"`
}
```

AuthGetOIDCJWKSResponse represents a ClickUp API Auth object.

**Campos:**

- `Keys` (`[]AuthGetOIDCJWKSResponseKey`) — tag ``json:"keys,omitempty"``: Keys is the keys field.

#### `type AuthGetOIDCJWKSResponseKey` (struct)

```go
type AuthGetOIDCJWKSResponseKey struct {
	// KTY is the kty field.
	KTY string `json:"kty,omitempty"`
	// KID: Key id, matched against the id_token header.
	KID string `json:"kid,omitempty"`
	// Alg is the alg field.
	Alg string `json:"alg,omitempty"`
	// Use is the use field.
	Use string `json:"use,omitempty"`
	// N: RSA modulus, base64url.
	N string `json:"n,omitempty"`
	// E: RSA public exponent, base64url.
	E string `json:"e,omitempty"`
}
```

AuthGetOIDCJWKSResponseKey represents a ClickUp API Auth object.

**Campos:**

- `KTY` (`string`) — tag ``json:"kty,omitempty"``: KTY is the kty field.
- `KID` (`string`) — tag ``json:"kid,omitempty"``: KID: Key id, matched against the id_token header.
- `Alg` (`string`) — tag ``json:"alg,omitempty"``: Alg is the alg field.
- `Use` (`string`) — tag ``json:"use,omitempty"``: Use is the use field.
- `N` (`string`) — tag ``json:"n,omitempty"``: N: RSA modulus, base64url.
- `E` (`string`) — tag ``json:"e,omitempty"``: E: RSA public exponent, base64url.

#### `type AuthGetOIDCUserInfoResponse` (struct)

```go
type AuthGetOIDCUserInfoResponse struct {
	// Sub: The ClickUp user id, as a string.
	Sub string `json:"sub,omitempty"`
	// Name: Display name. Requires the profile scope.
	Name string `json:"name,omitempty"`
	// GivenName: Given name. Requires the profile scope.
	GivenName string `json:"given_name,omitempty"`
	// FamilyName: Family name, empty when unknown. Requires the profile scope.
	FamilyName string `json:"family_name,omitempty"`
	// Picture: Avatar URL, absent when the user has none. Requires the profile scope.
	Picture string `json:"picture,omitempty"`
	// Email: Email address. Requires the email scope.
	Email string `json:"email,omitempty"`
	// EmailVerified: Whether the email address was verified. Requires the email scope.
	EmailVerified bool `json:"email_verified,omitempty"`
}
```

AuthGetOIDCUserInfoResponse represents a ClickUp API Auth object.

**Campos:**

- `Sub` (`string`) — tag ``json:"sub,omitempty"``: Sub: The ClickUp user id, as a string.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: Display name. Requires the profile scope.
- `GivenName` (`string`) — tag ``json:"given_name,omitempty"``: GivenName: Given name. Requires the profile scope.
- `FamilyName` (`string`) — tag ``json:"family_name,omitempty"``: FamilyName: Family name, empty when unknown. Requires the profile scope.
- `Picture` (`string`) — tag ``json:"picture,omitempty"``: Picture: Avatar URL, absent when the user has none. Requires the profile scope.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email: Email address. Requires the email scope.
- `EmailVerified` (`bool`) — tag ``json:"email_verified,omitempty"``: EmailVerified: Whether the email address was verified. Requires the email scope.

#### `type AuthService` (struct)

```go
type AuthService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

AuthService provides operations for ClickUp Auth endpoints.

**Métodos:**

```go
func (s *AuthService) ExchangeOAuthCode(ctx context.Context, req AuthExchangeOAuthCodeRequest) (AuthExchangeOAuthCodeResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req AuthExchangeOAuthCodeRequest`
- **Retornos:** `AuthExchangeOAuthCodeResponse`, `*Response`, `error`

ExchangeOAuthCode calls POST /v2/oauth/token (Get Access Token).

```go
func (s *AuthService) GetAuthorizedUser(ctx context.Context) (AuthorizedUserResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AuthorizedUserResponse`, `*Response`, `error`

GetAuthorizedUser calls GET /v2/user (Get Authorized User).

```go
func (s *AuthService) GetOIDCJWKS(ctx context.Context) (AuthGetOIDCJWKSResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AuthGetOIDCJWKSResponse`, `*Response`, `error`

GetOIDCJWKS calls GET /api/v3/utils/oidc/jwks (OpenID Connect JSON Web Key Set).

```go
func (s *AuthService) GetOIDCUserInfo(ctx context.Context) (AuthGetOIDCUserInfoResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AuthGetOIDCUserInfoResponse`, `*Response`, `error`

GetOIDCUserInfo calls GET /api/v3/users/userinfo (OpenID Connect userinfo).

```go
func (s *AuthService) PostOIDCUserInfo(ctx context.Context) (AuthGetOIDCUserInfoResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AuthGetOIDCUserInfoResponse`, `*Response`, `error`

PostOIDCUserInfo calls POST /api/v3/users/userinfo (OpenID Connect userinfo).

#### `type Authenticator` (interface)

```go
type Authenticator interface {
	// Authenticate mutates req to attach authentication material.
	Authenticate(ctx context.Context, req *http.Request) error
}
```

Authenticator applies authentication credentials to an outgoing HTTP request.
Implementations must be safe for concurrent use if shared by a [Client].

**Métodos da interface:**

- `Authenticate` (`func(ctx context.Context, req *http.Request) error`): Authenticate mutates req to attach authentication material.

**Construtores:**

```go
func OAuthTokenAuth(token Secret) Authenticator
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Authenticator`

OAuthTokenAuth returns an [Authenticator] that sends a ClickUp OAuth 2.0
access token in the Authorization header with the "Bearer " prefix. ClickUp
OAuth tokens do not expire and have no refresh token.

```go
func PersonalTokenAuth(token Secret) Authenticator
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Authenticator`

PersonalTokenAuth returns an [Authenticator] that sends a ClickUp Personal
API Token in the Authorization header without a "Bearer " prefix, as
documented by ClickUp. Personal tokens do not expire.

#### `type AuthenticatorFunc` (named)

```go
type AuthenticatorFunc func(ctx context.Context, req *http.Request) error
```

AuthenticatorFunc adapts a plain function to the [Authenticator] interface.

**Métodos:**

```go
func (f AuthenticatorFunc) Authenticate(ctx context.Context, req *http.Request) error
```

- **Parâmetros:** `ctx context.Context`, `req *http.Request`
- **Retornos:** `error`

Authenticate calls f(ctx, req).

#### `type AuthorizedUserResponse` (struct)

```go
type AuthorizedUserResponse struct {
	// User is the authenticated ClickUp user.
	User User `json:"user,omitzero"`
}
```

AuthorizedUserResponse is the envelope returned by [AuthService.GetAuthorizedUser].

**Campos:**

- `User` (`User`) — tag ``json:"user,omitzero"``: User is the authenticated ClickUp user.

#### `type ChatCreateChannelRequest` (struct)

```go
type ChatCreateChannelRequest struct {
	// Description: The description for the Chat being created.
	Description *string `json:"description,omitempty"`
	// Name: The name for the Chat being created.
	Name string `json:"name,omitempty"`
	// Topic: The topic of the Chat being created.
	Topic *string `json:"topic,omitempty"`
	// UserIDs: Optionally specify unique user IDs, up to 100.
	UserIDs []string `json:"user_ids,omitempty"`
	// Visibility: The visibility of the Chat being created. If not specified, the Chat is PUBLIC.
	Visibility *string `json:"visibility,omitempty"`
}
```

ChatCreateChannelRequest represents a ClickUp API Chat object.

**Campos:**

- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description: The description for the Chat being created.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: The name for the Chat being created.
- `Topic` (`*string`) — tag ``json:"topic,omitempty"``: Topic: The topic of the Chat being created.
- `UserIDs` (`[]string`) — tag ``json:"user_ids,omitempty"``: UserIDs: Optionally specify unique user IDs, up to 100.
- `Visibility` (`*string`) — tag ``json:"visibility,omitempty"``: Visibility: The visibility of the Chat being created. If not specified, the Chat is PUBLIC.

#### `type ChatCreateChannelResponse` (struct)

```go
type ChatCreateChannelResponse struct {
	// Data is the data field.
	Data ChatListChannelsResponseDataItem `json:"data,omitzero"`
}
```

ChatCreateChannelResponse represents a ClickUp API Chat object.

**Campos:**

- `Data` (`ChatListChannelsResponseDataItem`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type ChatCreateDirectMessageChannelRequest` (struct)

```go
type ChatCreateDirectMessageChannelRequest struct {
	// UserIDs: The unique user IDs of participants in the direct message Chat, up to 15. A Self DM is created when no user IDs are p...
	UserIDs []string `json:"user_ids,omitempty"`
}
```

ChatCreateDirectMessageChannelRequest represents a ClickUp API Chat object.

**Campos:**

- `UserIDs` (`[]string`) — tag ``json:"user_ids,omitempty"``: UserIDs: The unique user IDs of participants in the direct message Chat, up to 15. A Self DM is created when no user IDs are p...

#### `type ChatCreateLocationChannelRequest` (struct)

```go
type ChatCreateLocationChannelRequest struct {
	// Description: The description for the Chat being created.
	Description *string `json:"description,omitempty"`
	// Topic: The topic of the Chat being created.
	Topic *string `json:"topic,omitempty"`
	// UserIDs: Optionally specify unique user IDs, up to 100.
	UserIDs []string `json:"user_ids,omitempty"`
	// Visibility: The visibility of the Chat being created. If not specified, the Chat is PUBLIC.
	Visibility *string `json:"visibility,omitempty"`
	// Location: The location of the chat: Space, Folder, or list.
	Location DocsCreateRequestParent `json:"location,omitzero"`
}
```

ChatCreateLocationChannelRequest represents a ClickUp API Chat object.

**Campos:**

- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description: The description for the Chat being created.
- `Topic` (`*string`) — tag ``json:"topic,omitempty"``: Topic: The topic of the Chat being created.
- `UserIDs` (`[]string`) — tag ``json:"user_ids,omitempty"``: UserIDs: Optionally specify unique user IDs, up to 100.
- `Visibility` (`*string`) — tag ``json:"visibility,omitempty"``: Visibility: The visibility of the Chat being created. If not specified, the Chat is PUBLIC.
- `Location` (`DocsCreateRequestParent`) — tag ``json:"location,omitzero"``: Location: The location of the chat: Space, Folder, or list.

#### `type ChatCreateMessageRequest` (struct)

```go
type ChatCreateMessageRequest struct {
	// Assignee: The possible assignee of the message.
	Assignee *string `json:"assignee,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction *float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID *StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType *float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
	Content string `json:"content,omitempty"`
	// Reactions: The reactions to the message that exist at creation time.
	Reactions []ChatCreateMessageRequestReaction `json:"reactions,omitempty"`
	// Followers: The ids of the followers of the message.
	Followers []string `json:"followers,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageRequestPostData `json:"post_data,omitzero"`
}
```

ChatCreateMessageRequest represents a ClickUp API Chat object.

**Campos:**

- `Assignee` (`*string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `GroupAssignee` (`*string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `TriagedAction` (`*float64`) — tag ``json:"triaged_action,omitempty"``: TriagedAction: The triaged action applied to the message.
- `TriagedObjectID` (`*StringID`) — tag ``json:"triaged_object_id,omitempty"``: TriagedObjectID: The message triaged action object id.
- `TriagedObjectType` (`*float64`) — tag ``json:"triaged_object_type,omitempty"``: TriagedObjectType: The message triaged action object type.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
- `Reactions` (`[]ChatCreateMessageRequestReaction`) — tag ``json:"reactions,omitempty"``: Reactions: The reactions to the message that exist at creation time.
- `Followers` (`[]string`) — tag ``json:"followers,omitempty"``: Followers: The ids of the followers of the message.
- `ContentFormat` (`*string`) — tag ``json:"content_format,omitempty"``: ContentFormat: The format of content field values (Default: text/md).
- `PostData` (`ChatCreateMessageRequestPostData`) — tag ``json:"post_data,omitzero"``: PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...

#### `type ChatCreateMessageRequestPostData` (struct)

```go
type ChatCreateMessageRequestPostData struct {
	// Subtype: The subtype of the chat post.
	Subtype TimeTrackingTrackLegacyTaskTimeResponse `json:"subtype,omitzero"`
	// Title: The title of the chat post.
	Title *string `json:"title,omitempty"`
}
```

ChatCreateMessageRequestPostData represents a ClickUp API Chat object.

**Campos:**

- `Subtype` (`TimeTrackingTrackLegacyTaskTimeResponse`) — tag ``json:"subtype,omitzero"``: Subtype: The subtype of the chat post.
- `Title` (`*string`) — tag ``json:"title,omitempty"``: Title: The title of the chat post.

#### `type ChatCreateMessageRequestReaction` (struct)

```go
type ChatCreateMessageRequestReaction struct {
	// Date: The date & time the reaction was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// Reaction: The reaction to the message.
	Reaction string `json:"reaction,omitempty"`
	// UserID: The ID of the user who created the reaction.
	UserID StringID `json:"user_id,omitempty"`
}
```

ChatCreateMessageRequestReaction represents a ClickUp API Chat object.

**Campos:**

- `Date` (`float64`) — tag ``json:"date,omitempty"``: Date: The date & time the reaction was created (Unix epoch milliseconds timestamp).
- `Reaction` (`string`) — tag ``json:"reaction,omitempty"``: Reaction: The reaction to the message.
- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The ID of the user who created the reaction.

#### `type ChatCreateMessageResponse` (struct)

```go
type ChatCreateMessageResponse struct {
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageResponsePostData `json:"post_data,omitzero"`
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessagesResponseDataItemLinks `json:"links,omitzero"`
	// RepliesCount: The number of replies to the message.
	RepliesCount float64 `json:"replies_count,omitempty"`
}
```

ChatCreateMessageResponse represents a ClickUp API Chat object.

**Campos:**

- `PostData` (`ChatCreateMessageResponsePostData`) — tag ``json:"post_data,omitzero"``: PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
- `Assignee` (`string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `AssignedBy` (`string`) — tag ``json:"assigned_by,omitempty"``: AssignedBy: The user who assigned the message.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message.
- `Date` (`float64`) — tag ``json:"date,omitempty"``: Date: The date & time the message was created (Unix epoch milliseconds timestamp).
- `DateAssigned` (`float64`) — tag ``json:"date_assigned,omitempty"``: DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
- `DateResolved` (`float64`) — tag ``json:"date_resolved,omitempty"``: DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
- `DateUpdated` (`float64`) — tag ``json:"date_updated,omitempty"``: DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
- `GroupAssignee` (`string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the message.
- `ParentChannel` (`string`) — tag ``json:"parent_channel,omitempty"``: ParentChannel: The ID of the chat this message belongs to.
- `ParentMessage` (`string`) — tag ``json:"parent_message,omitempty"``: ParentMessage: The ID of the message this message is a reply to.
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``: Resolved: Whether the message is resolved.
- `ResolvedBy` (`string`) — tag ``json:"resolved_by,omitempty"``: ResolvedBy: The user who resolved the message.
- `TriagedAction` (`float64`) — tag ``json:"triaged_action,omitempty"``: TriagedAction: The triaged action applied to the message.
- `TriagedObjectID` (`StringID`) — tag ``json:"triaged_object_id,omitempty"``: TriagedObjectID: The message triaged action object id.
- `TriagedObjectType` (`float64`) — tag ``json:"triaged_object_type,omitempty"``: TriagedObjectType: The message triaged action object type.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The ID of the user who created the message.
- `Links` (`ChatListMessagesResponseDataItemLinks`) — tag ``json:"links,omitzero"``: Links: The links to elements of the message.
- `RepliesCount` (`float64`) — tag ``json:"replies_count,omitempty"``: RepliesCount: The number of replies to the message.

#### `type ChatCreateMessageResponsePostData` (struct)

```go
type ChatCreateMessageResponsePostData struct {
	// Subtype: The subtype of the chat post.
	Subtype TimeTrackingTrackLegacyTaskTimeResponse `json:"subtype,omitzero"`
	// Title: The title of the chat post.
	Title string `json:"title,omitempty"`
}
```

ChatCreateMessageResponsePostData represents a ClickUp API Chat object.

**Campos:**

- `Subtype` (`TimeTrackingTrackLegacyTaskTimeResponse`) — tag ``json:"subtype,omitzero"``: Subtype: The subtype of the chat post.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title: The title of the chat post.

#### `type ChatCreateReactionRequest` (struct)

```go
type ChatCreateReactionRequest struct {
	// Reaction: The name of the emoji to use for the reaction.
	Reaction string `json:"reaction,omitempty"`
}
```

ChatCreateReactionRequest represents a ClickUp API Chat object.

**Campos:**

- `Reaction` (`string`) — tag ``json:"reaction,omitempty"``: Reaction: The name of the emoji to use for the reaction.

#### `type ChatCreateReplyMessageRequest` (struct)

```go
type ChatCreateReplyMessageRequest struct {
	// Assignee: The possible assignee of the message.
	Assignee *string `json:"assignee,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction *float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID *StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType *float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
	Content string `json:"content,omitempty"`
	// Reactions: The reactions to the message that exist at creation time.
	Reactions []ChatCreateMessageRequestReaction `json:"reactions,omitempty"`
	// Followers: The ids of the followers of the message.
	Followers []string `json:"followers,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageRequestPostData `json:"post_data,omitzero"`
	// SendReplyToChannel: Whether the reply is also shown in the Channel, like "Also send to Channel" in the app. Defaults to `false`, which ke...
	SendReplyToChannel *bool `json:"send_reply_to_channel,omitempty"`
}
```

ChatCreateReplyMessageRequest represents a ClickUp API Chat object.

**Campos:**

- `Assignee` (`*string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `GroupAssignee` (`*string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `TriagedAction` (`*float64`) — tag ``json:"triaged_action,omitempty"``: TriagedAction: The triaged action applied to the message.
- `TriagedObjectID` (`*StringID`) — tag ``json:"triaged_object_id,omitempty"``: TriagedObjectID: The message triaged action object id.
- `TriagedObjectType` (`*float64`) — tag ``json:"triaged_object_type,omitempty"``: TriagedObjectType: The message triaged action object type.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
- `Reactions` (`[]ChatCreateMessageRequestReaction`) — tag ``json:"reactions,omitempty"``: Reactions: The reactions to the message that exist at creation time.
- `Followers` (`[]string`) — tag ``json:"followers,omitempty"``: Followers: The ids of the followers of the message.
- `ContentFormat` (`*string`) — tag ``json:"content_format,omitempty"``: ContentFormat: The format of content field values (Default: text/md).
- `PostData` (`ChatCreateMessageRequestPostData`) — tag ``json:"post_data,omitzero"``: PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
- `SendReplyToChannel` (`*bool`) — tag ``json:"send_reply_to_channel,omitempty"``: SendReplyToChannel: Whether the reply is also shown in the Channel, like "Also send to Channel" in the app. Defaults to `false`, which ke...

#### `type ChatCreateReplyMessageResponse` (struct)

```go
type ChatCreateReplyMessageResponse struct {
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageResponsePostData `json:"post_data,omitzero"`
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessageRepliesResponseDataItemLinks `json:"links,omitzero"`
}
```

ChatCreateReplyMessageResponse represents a ClickUp API Chat object.

**Campos:**

- `PostData` (`ChatCreateMessageResponsePostData`) — tag ``json:"post_data,omitzero"``: PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
- `Assignee` (`string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `AssignedBy` (`string`) — tag ``json:"assigned_by,omitempty"``: AssignedBy: The user who assigned the message.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message.
- `Date` (`float64`) — tag ``json:"date,omitempty"``: Date: The date & time the message was created (Unix epoch milliseconds timestamp).
- `DateAssigned` (`float64`) — tag ``json:"date_assigned,omitempty"``: DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
- `DateResolved` (`float64`) — tag ``json:"date_resolved,omitempty"``: DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
- `DateUpdated` (`float64`) — tag ``json:"date_updated,omitempty"``: DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
- `GroupAssignee` (`string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the message.
- `ParentChannel` (`string`) — tag ``json:"parent_channel,omitempty"``: ParentChannel: The ID of the chat this message belongs to.
- `ParentMessage` (`string`) — tag ``json:"parent_message,omitempty"``: ParentMessage: The ID of the message this message is a reply to.
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``: Resolved: Whether the message is resolved.
- `ResolvedBy` (`string`) — tag ``json:"resolved_by,omitempty"``: ResolvedBy: The user who resolved the message.
- `TriagedAction` (`float64`) — tag ``json:"triaged_action,omitempty"``: TriagedAction: The triaged action applied to the message.
- `TriagedObjectID` (`StringID`) — tag ``json:"triaged_object_id,omitempty"``: TriagedObjectID: The message triaged action object id.
- `TriagedObjectType` (`float64`) — tag ``json:"triaged_object_type,omitempty"``: TriagedObjectType: The message triaged action object type.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The ID of the user who created the message.
- `Links` (`ChatListMessageRepliesResponseDataItemLinks`) — tag ``json:"links,omitzero"``: Links: The links to elements of the message.

#### `type ChatCreateScheduledMessageRequest` (struct)

```go
type ChatCreateScheduledMessageRequest struct {
	// Assignee: The possible assignee of the message.
	Assignee *string `json:"assignee,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction *float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID *StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType *float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
	Content string `json:"content,omitempty"`
	// Followers: The ids of the followers of the message.
	Followers []string `json:"followers,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageRequestPostData `json:"post_data,omitzero"`
	// ScheduledAt: The date & time to send the message (Unix epoch milliseconds timestamp). It must be at least 1 minute and at most 30 ...
	ScheduledAt EpochMillis `json:"scheduled_at,omitempty"`
}
```

ChatCreateScheduledMessageRequest represents a ClickUp API Chat object.

**Campos:**

- `Assignee` (`*string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `GroupAssignee` (`*string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `TriagedAction` (`*float64`) — tag ``json:"triaged_action,omitempty"``: TriagedAction: The triaged action applied to the message.
- `TriagedObjectID` (`*StringID`) — tag ``json:"triaged_object_id,omitempty"``: TriagedObjectID: The message triaged action object id.
- `TriagedObjectType` (`*float64`) — tag ``json:"triaged_object_type,omitempty"``: TriagedObjectType: The message triaged action object type.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
- `Followers` (`[]string`) — tag ``json:"followers,omitempty"``: Followers: The ids of the followers of the message.
- `ContentFormat` (`*string`) — tag ``json:"content_format,omitempty"``: ContentFormat: The format of content field values (Default: text/md).
- `PostData` (`ChatCreateMessageRequestPostData`) — tag ``json:"post_data,omitzero"``: PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
- `ScheduledAt` (`EpochMillis`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt: The date & time to send the message (Unix epoch milliseconds timestamp). It must be at least 1 minute and at most 30 ...

#### `type ChatCreateScheduledMessageResponse` (struct)

```go
type ChatCreateScheduledMessageResponse struct {
	// Data is the data field.
	Data ChatListChannelScheduledMessagesResponseDataItem `json:"data,omitzero"`
}
```

ChatCreateScheduledMessageResponse represents a ClickUp API Chat object.

**Campos:**

- `Data` (`ChatListChannelScheduledMessagesResponseDataItem`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type ChatGetChannelOptions` (struct)

```go
type ChatGetChannelOptions struct {
	// DescriptionFormat sets the description_format query parameter.
	DescriptionFormat string
}
```

ChatGetChannelOptions holds optional query parameters for [ChatService.GetChannel].

**Campos:**

- `DescriptionFormat` (`string`): DescriptionFormat sets the description_format query parameter.

#### `type ChatGetMessageOptions` (struct)

```go
type ChatGetMessageOptions struct {
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}
```

ChatGetMessageOptions holds optional query parameters for [ChatService.GetMessage].

**Campos:**

- `ContentFormat` (`string`): ContentFormat sets the content_format query parameter.

#### `type ChatGetMessageResponse` (struct)

```go
type ChatGetMessageResponse struct {
	// Data is the data field.
	Data ChatListMessagesResponseDataItem `json:"data,omitzero"`
}
```

ChatGetMessageResponse represents a ClickUp API Chat object.

**Campos:**

- `Data` (`ChatListMessagesResponseDataItem`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type ChatGetScheduledMessageOptions` (struct)

```go
type ChatGetScheduledMessageOptions struct {
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}
```

ChatGetScheduledMessageOptions holds optional query parameters for [ChatService.GetScheduledMessage].

**Campos:**

- `ContentFormat` (`string`): ContentFormat sets the content_format query parameter.

#### `type ChatListChannelFollowersOptions` (struct)

```go
type ChatListChannelFollowersOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

ChatListChannelFollowersOptions holds optional query parameters for [ChatService.ListChannelFollowers].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type ChatListChannelFollowersResponse` (struct)

```go
type ChatListChannelFollowersResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListChannelFollowersResponseDataItem `json:"data,omitempty"`
}
```

ChatListChannelFollowersResponse represents a ClickUp API Chat object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ChatListChannelFollowersResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ChatListChannelFollowersResponseDataItem` (struct)

```go
type ChatListChannelFollowersResponseDataItem struct {
	// Email: Email of the user.
	Email string `json:"email,omitempty"`
	// ID: ID of the user.
	ID StringID `json:"id,omitempty"`
	// Initials: Initials of the user.
	Initials string `json:"initials,omitempty"`
	// Name: Name of the user.
	Name string `json:"name,omitempty"`
	// Username: Userame of the user.
	Username string `json:"username,omitempty"`
}
```

ChatListChannelFollowersResponseDataItem represents a ClickUp API Chat object.

**Campos:**

- `Email` (`string`) — tag ``json:"email,omitempty"``: Email: Email of the user.
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: ID of the user.
- `Initials` (`string`) — tag ``json:"initials,omitempty"``: Initials: Initials of the user.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: Name of the user.
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username: Userame of the user.

#### `type ChatListChannelMembersOptions` (struct)

```go
type ChatListChannelMembersOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

ChatListChannelMembersOptions holds optional query parameters for [ChatService.ListChannelMembers].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type ChatListChannelScheduledMessagesOptions` (struct)

```go
type ChatListChannelScheduledMessagesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}
```

ChatListChannelScheduledMessagesOptions holds optional query parameters for [ChatService.ListChannelScheduledMessages].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.
- `ContentFormat` (`string`): ContentFormat sets the content_format query parameter.

#### `type ChatListChannelScheduledMessagesResponse` (struct)

```go
type ChatListChannelScheduledMessagesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListChannelScheduledMessagesResponseDataItem `json:"data,omitempty"`
}
```

ChatListChannelScheduledMessagesResponse represents a ClickUp API Chat object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ChatListChannelScheduledMessagesResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ChatListChannelScheduledMessagesResponseDataItem` (struct)

```go
type ChatListChannelScheduledMessagesResponseDataItem struct {
	// ID: The ID of the scheduled message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the Channel the message will be sent to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// Content: The full content of the message that will be sent.
	Content string `json:"content,omitempty"`
	// Type: The type of message that will be sent.
	Type string `json:"type,omitempty"`
	// ScheduledAt: The date & time the message will be sent (Unix epoch milliseconds timestamp).
	ScheduledAt float64 `json:"scheduled_at,omitempty"`
	// Status: The delivery status of the scheduled message. `scheduled` messages are waiting to be sent. `failed` messages could no...
	Status string `json:"status,omitempty"`
}
```

ChatListChannelScheduledMessagesResponseDataItem represents a ClickUp API Chat object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the scheduled message.
- `ParentChannel` (`string`) — tag ``json:"parent_channel,omitempty"``: ParentChannel: The ID of the Channel the message will be sent to.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message that will be sent.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message that will be sent.
- `ScheduledAt` (`float64`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt: The date & time the message will be sent (Unix epoch milliseconds timestamp).
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status: The delivery status of the scheduled message. `scheduled` messages are waiting to be sent. `failed` messages could no...

#### `type ChatListChannelsOptions` (struct)

```go
type ChatListChannelsOptions struct {
	// DescriptionFormat sets the description_format query parameter.
	DescriptionFormat string
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// IsFollower sets the is_follower query parameter.
	IsFollower *bool
	// IncludeClosed sets the include_closed query parameter.
	IncludeClosed *bool
	// WithMessageSince sets the with_message_since query parameter.
	WithMessageSince *float64
	// ChannelTypes sets the channel_types query parameter values.
	ChannelTypes []string
}
```

ChatListChannelsOptions holds optional query parameters for [ChatService.ListChannels].

**Campos:**

- `DescriptionFormat` (`string`): DescriptionFormat sets the description_format query parameter.
- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.
- `IsFollower` (`*bool`): IsFollower sets the is_follower query parameter.
- `IncludeClosed` (`*bool`): IncludeClosed sets the include_closed query parameter.
- `WithMessageSince` (`*float64`): WithMessageSince sets the with_message_since query parameter.
- `ChannelTypes` (`[]string`): ChannelTypes sets the channel_types query parameter values.

#### `type ChatListChannelsResponse` (struct)

```go
type ChatListChannelsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListChannelsResponseDataItem `json:"data,omitempty"`
}
```

ChatListChannelsResponse represents a ClickUp API Chat object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ChatListChannelsResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ChatListChannelsResponseDataItem` (struct)

```go
type ChatListChannelsResponseDataItem struct {
	// ID is the id field.
	ID StringID `json:"id,omitempty"`
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Description: The full Description of the Channel.
	Description string `json:"description,omitempty"`
	// Topic is the topic field.
	Topic string `json:"topic,omitempty"`
	// Type: The type of the room.
	Type string `json:"type,omitempty"`
	// Visibility: The visibility of the room.
	Visibility string `json:"visibility,omitempty"`
	// Parent: Parent information.
	Parent ChatListChannelsResponseDataItemParent `json:"parent,omitzero"`
	// Creator: ID of the user who created this room.
	Creator string `json:"creator,omitempty"`
	// CreatedAt: Timestamp of when this room was created.
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt: Timestamp of the last update in this room - Deprecated in favor of latest_comment_at.
	UpdatedAt string `json:"updated_at,omitempty"`
	// WorkspaceID: Workspace ID of the chat room.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Archived is the archived field.
	Archived bool `json:"archived,omitempty"`
	// LatestCommentAt: Timestamp of the last comment in this room. Optional in the case of a new room with no comments yet.
	LatestCommentAt string `json:"latest_comment_at,omitempty"`
	// RoomUpdatedAt: Timestamp of the last room metadata update (e.g. follower changes). Clients should use MAX(latest_comment_at, room_up...
	RoomUpdatedAt string `json:"room_updated_at,omitempty"`
	// IsCanonicalChannel: Whether this is the canonical Channel for the parent location.
	IsCanonicalChannel bool `json:"is_canonical_channel,omitempty"`
	// IsHidden: Whether the user has hidden this Channel from their sidebar. Only Direct Messages and group Direct Messages can be hi...
	IsHidden bool `json:"is_hidden,omitempty"`
	// DefaultView: Data about the default view that the room should open in.
	DefaultView ChatListChannelsResponseDataItemDefaultView `json:"default_view,omitzero"`
	// ChannelType: Type of channel (chat, project, etc.) aka subcategory_type.
	ChannelType float64 `json:"channel_type,omitempty"`
	// Counts: Counts relevant to the user requesting the chat room.
	Counts ChatListChannelsResponseDataItemCounts `json:"counts,omitzero"`
	// ChatRoomCategory: The category of the chat room, e.g. a welcome channel, (in the future, maybe) a ClickBot channel, etc.
	ChatRoomCategory string `json:"chat_room_category,omitempty"`
	// CanvasID: The id of the canvas owned by the chat room, if any.
	CanvasID StringID `json:"canvas_id,omitempty"`
	// Links: The links to elements of the Channel.
	Links ChatListChannelsResponseDataItemLinks `json:"links,omitzero"`
}
```

ChatListChannelsResponseDataItem represents a ClickUp API Chat object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the id field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description: The full Description of the Channel.
- `Topic` (`string`) — tag ``json:"topic,omitempty"``: Topic is the topic field.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of the room.
- `Visibility` (`string`) — tag ``json:"visibility,omitempty"``: Visibility: The visibility of the room.
- `Parent` (`ChatListChannelsResponseDataItemParent`) — tag ``json:"parent,omitzero"``: Parent: Parent information.
- `Creator` (`string`) — tag ``json:"creator,omitempty"``: Creator: ID of the user who created this room.
- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt: Timestamp of when this room was created.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt: Timestamp of the last update in this room - Deprecated in favor of latest_comment_at.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID: Workspace ID of the chat room.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived is the archived field.
- `LatestCommentAt` (`string`) — tag ``json:"latest_comment_at,omitempty"``: LatestCommentAt: Timestamp of the last comment in this room. Optional in the case of a new room with no comments yet.
- `RoomUpdatedAt` (`string`) — tag ``json:"room_updated_at,omitempty"``: RoomUpdatedAt: Timestamp of the last room metadata update (e.g. follower changes). Clients should use MAX(latest_comment_at, room_up...
- `IsCanonicalChannel` (`bool`) — tag ``json:"is_canonical_channel,omitempty"``: IsCanonicalChannel: Whether this is the canonical Channel for the parent location.
- `IsHidden` (`bool`) — tag ``json:"is_hidden,omitempty"``: IsHidden: Whether the user has hidden this Channel from their sidebar. Only Direct Messages and group Direct Messages can be hi...
- `DefaultView` (`ChatListChannelsResponseDataItemDefaultView`) — tag ``json:"default_view,omitzero"``: DefaultView: Data about the default view that the room should open in.
- `ChannelType` (`float64`) — tag ``json:"channel_type,omitempty"``: ChannelType: Type of channel (chat, project, etc.) aka subcategory_type.
- `Counts` (`ChatListChannelsResponseDataItemCounts`) — tag ``json:"counts,omitzero"``: Counts: Counts relevant to the user requesting the chat room.
- `ChatRoomCategory` (`string`) — tag ``json:"chat_room_category,omitempty"``: ChatRoomCategory: The category of the chat room, e.g. a welcome channel, (in the future, maybe) a ClickBot channel, etc.
- `CanvasID` (`StringID`) — tag ``json:"canvas_id,omitempty"``: CanvasID: The id of the canvas owned by the chat room, if any.
- `Links` (`ChatListChannelsResponseDataItemLinks`) — tag ``json:"links,omitzero"``: Links: The links to elements of the Channel.

#### `type ChatListChannelsResponseDataItemCounts` (struct)

```go
type ChatListChannelsResponseDataItemCounts struct {
	// ParentID is the parent_id field.
	ParentID StringID `json:"parent_id,omitempty"`
	// ParentType is the parent_type field.
	ParentType string `json:"parent_type,omitempty"`
	// RootParentID is the root_parent_id field.
	RootParentID StringID `json:"root_parent_id,omitempty"`
	// RootParentType is the root_parent_type field.
	RootParentType string `json:"root_parent_type,omitempty"`
	// Date: When the user last read comments to this object, set in the past to mark comments as unread. Should be a timestamp in...
	Date float64 `json:"date,omitempty"`
	// VersionVector is the _version_vector field.
	VersionVector ChatListChannelsResponseDataItemCountsVersionVector `json:"_version_vector,omitzero"`
	// Version: The version of the object when the last read at object was last updated.
	Version float64 `json:"version,omitempty"`
	// HasUnread: Whether the user has unread comments on this object. (Optional).
	HasUnread bool `json:"has_unread,omitempty"`
	// NumUnread: How many unread comments there are on this object. (Optional).
	NumUnread float64 `json:"num_unread,omitempty"`
	// LatestCommentAt: The date of the latest comment on this object. (Optional).
	LatestCommentAt float64 `json:"latest_comment_at,omitempty"`
	// BadgeCount: The badge count for this object. (Optional).
	BadgeCount float64 `json:"badge_count,omitempty"`
	// ThreadCount: The number of unread threads on this object. (Optional).
	ThreadCount float64 `json:"thread_count,omitempty"`
	// MentionCount: The number of mentions on this object. (Optional).
	MentionCount float64 `json:"mention_count,omitempty"`
	// LastUpdatedAt: The date of the last update to this object. (Optional).
	LastUpdatedAt float64 `json:"last_updated_at,omitempty"`
}
```

ChatListChannelsResponseDataItemCounts represents a ClickUp API Chat object.

**Campos:**

- `ParentID` (`StringID`) — tag ``json:"parent_id,omitempty"``: ParentID is the parent_id field.
- `ParentType` (`string`) — tag ``json:"parent_type,omitempty"``: ParentType is the parent_type field.
- `RootParentID` (`StringID`) — tag ``json:"root_parent_id,omitempty"``: RootParentID is the root_parent_id field.
- `RootParentType` (`string`) — tag ``json:"root_parent_type,omitempty"``: RootParentType is the root_parent_type field.
- `Date` (`float64`) — tag ``json:"date,omitempty"``: Date: When the user last read comments to this object, set in the past to mark comments as unread. Should be a timestamp in...
- `VersionVector` (`ChatListChannelsResponseDataItemCountsVersionVector`) — tag ``json:"_version_vector,omitzero"``: VersionVector is the _version_vector field.
- `Version` (`float64`) — tag ``json:"version,omitempty"``: Version: The version of the object when the last read at object was last updated.
- `HasUnread` (`bool`) — tag ``json:"has_unread,omitempty"``: HasUnread: Whether the user has unread comments on this object. (Optional).
- `NumUnread` (`float64`) — tag ``json:"num_unread,omitempty"``: NumUnread: How many unread comments there are on this object. (Optional).
- `LatestCommentAt` (`float64`) — tag ``json:"latest_comment_at,omitempty"``: LatestCommentAt: The date of the latest comment on this object. (Optional).
- `BadgeCount` (`float64`) — tag ``json:"badge_count,omitempty"``: BadgeCount: The badge count for this object. (Optional).
- `ThreadCount` (`float64`) — tag ``json:"thread_count,omitempty"``: ThreadCount: The number of unread threads on this object. (Optional).
- `MentionCount` (`float64`) — tag ``json:"mention_count,omitempty"``: MentionCount: The number of mentions on this object. (Optional).
- `LastUpdatedAt` (`float64`) — tag ``json:"last_updated_at,omitempty"``: LastUpdatedAt: The date of the last update to this object. (Optional).

#### `type ChatListChannelsResponseDataItemCountsVersionVector` (struct)

```go
type ChatListChannelsResponseDataItemCountsVersionVector struct {
	// ObjectID is the object_id field.
	ObjectID StringID `json:"object_id,omitempty"`
	// ObjectType is the object_type field.
	ObjectType string `json:"object_type,omitempty"`
	// Vector is the vector field.
	Vector []ChatListChannelsResponseDataItemCountsVersionVectorVectorItem `json:"vector,omitempty"`
	// WorkspaceID is the workspace_id field.
	WorkspaceID float64 `json:"workspace_id,omitempty"`
}
```

ChatListChannelsResponseDataItemCountsVersionVector represents a ClickUp API Chat object.

**Campos:**

- `ObjectID` (`StringID`) — tag ``json:"object_id,omitempty"``: ObjectID is the object_id field.
- `ObjectType` (`string`) — tag ``json:"object_type,omitempty"``: ObjectType is the object_type field.
- `Vector` (`[]ChatListChannelsResponseDataItemCountsVersionVectorVectorItem`) — tag ``json:"vector,omitempty"``: Vector is the vector field.
- `WorkspaceID` (`float64`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the workspace_id field.

#### `type ChatListChannelsResponseDataItemCountsVersionVectorVectorItem` (struct)

```go
type ChatListChannelsResponseDataItemCountsVersionVectorVectorItem struct {
	// MasterID is the master_id field.
	MasterID float64 `json:"master_id,omitempty"`
	// Version is the version field.
	Version float64 `json:"version,omitempty"`
	// Deleted is the deleted field.
	Deleted bool `json:"deleted,omitempty"`
}
```

ChatListChannelsResponseDataItemCountsVersionVectorVectorItem represents a ClickUp API Chat object.

**Campos:**

- `MasterID` (`float64`) — tag ``json:"master_id,omitempty"``: MasterID is the master_id field.
- `Version` (`float64`) — tag ``json:"version,omitempty"``: Version is the version field.
- `Deleted` (`bool`) — tag ``json:"deleted,omitempty"``: Deleted is the deleted field.

#### `type ChatListChannelsResponseDataItemDefaultView` (struct)

```go
type ChatListChannelsResponseDataItemDefaultView struct {
	// Type is the type field.
	Type float64 `json:"type,omitempty"`
	// ViewID is the view_id field.
	ViewID StringID `json:"view_id,omitempty"`
	// Standard is the standard field.
	Standard bool `json:"standard,omitempty"`
	// IsCanonical: Whether this is the canonical Channel for the parent location.
	IsCanonical bool `json:"is_canonical,omitempty"`
}
```

ChatListChannelsResponseDataItemDefaultView represents a ClickUp API Chat object.

**Campos:**

- `Type` (`float64`) — tag ``json:"type,omitempty"``: Type is the type field.
- `ViewID` (`StringID`) — tag ``json:"view_id,omitempty"``: ViewID is the view_id field.
- `Standard` (`bool`) — tag ``json:"standard,omitempty"``: Standard is the standard field.
- `IsCanonical` (`bool`) — tag ``json:"is_canonical,omitempty"``: IsCanonical: Whether this is the canonical Channel for the parent location.

#### `type ChatListChannelsResponseDataItemLinks` (struct)

```go
type ChatListChannelsResponseDataItemLinks struct {
	// Members: The link to the members of the Channel.
	Members string `json:"members,omitempty"`
	// Followers: The link to the followers of the Channel.
	Followers string `json:"followers,omitempty"`
}
```

ChatListChannelsResponseDataItemLinks represents a ClickUp API Chat object.

**Campos:**

- `Members` (`string`) — tag ``json:"members,omitempty"``: Members: The link to the members of the Channel.
- `Followers` (`string`) — tag ``json:"followers,omitempty"``: Followers: The link to the followers of the Channel.

#### `type ChatListChannelsResponseDataItemParent` (struct)

```go
type ChatListChannelsResponseDataItemParent struct {
	// ID is the id field.
	ID StringID `json:"id,omitempty"`
	// Type is the type field.
	Type float64 `json:"type,omitempty"`
}
```

ChatListChannelsResponseDataItemParent represents a ClickUp API Chat object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the id field.
- `Type` (`float64`) — tag ``json:"type,omitempty"``: Type is the type field.

#### `type ChatListCommentSubtypesOptions` (struct)

```go
type ChatListCommentSubtypesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

ChatListCommentSubtypesOptions holds optional query parameters for [ChatService.ListCommentSubtypes].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type ChatListCommentSubtypesResponse` (struct)

```go
type ChatListCommentSubtypesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListMessagesResponseDataItemPostDataSubtype `json:"data,omitempty"`
}
```

ChatListCommentSubtypesResponse represents a ClickUp API Chat object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ChatListMessagesResponseDataItemPostDataSubtype`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ChatListMessageReactionsOptions` (struct)

```go
type ChatListMessageReactionsOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

ChatListMessageReactionsOptions holds optional query parameters for [ChatService.ListMessageReactions].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type ChatListMessageReactionsResponse` (struct)

```go
type ChatListMessageReactionsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatCreateMessageRequestReaction `json:"data,omitempty"`
}
```

ChatListMessageReactionsResponse represents a ClickUp API Chat object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ChatCreateMessageRequestReaction`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ChatListMessageRepliesOptions` (struct)

```go
type ChatListMessageRepliesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}
```

ChatListMessageRepliesOptions holds optional query parameters for [ChatService.ListMessageReplies].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.
- `ContentFormat` (`string`): ContentFormat sets the content_format query parameter.

#### `type ChatListMessageRepliesResponse` (struct)

```go
type ChatListMessageRepliesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListMessageRepliesResponseDataItem `json:"data,omitempty"`
}
```

ChatListMessageRepliesResponse represents a ClickUp API Chat object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ChatListMessageRepliesResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ChatListMessageRepliesResponseDataItem` (struct)

```go
type ChatListMessageRepliesResponseDataItem struct {
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// PostData: The data of the post message.
	PostData ChatListMessagesResponseDataItemPostData `json:"post_data,omitzero"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessageRepliesResponseDataItemLinks `json:"links,omitzero"`
}
```

ChatListMessageRepliesResponseDataItem represents a ClickUp API Chat object.

**Campos:**

- `Assignee` (`string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `AssignedBy` (`string`) — tag ``json:"assigned_by,omitempty"``: AssignedBy: The user who assigned the message.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message.
- `Date` (`float64`) — tag ``json:"date,omitempty"``: Date: The date & time the message was created (Unix epoch milliseconds timestamp).
- `DateAssigned` (`float64`) — tag ``json:"date_assigned,omitempty"``: DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
- `DateResolved` (`float64`) — tag ``json:"date_resolved,omitempty"``: DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
- `DateUpdated` (`float64`) — tag ``json:"date_updated,omitempty"``: DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
- `GroupAssignee` (`string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the message.
- `ParentChannel` (`string`) — tag ``json:"parent_channel,omitempty"``: ParentChannel: The ID of the chat this message belongs to.
- `ParentMessage` (`string`) — tag ``json:"parent_message,omitempty"``: ParentMessage: The ID of the message this message is a reply to.
- `PostData` (`ChatListMessagesResponseDataItemPostData`) — tag ``json:"post_data,omitzero"``: PostData: The data of the post message.
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``: Resolved: Whether the message is resolved.
- `ResolvedBy` (`string`) — tag ``json:"resolved_by,omitempty"``: ResolvedBy: The user who resolved the message.
- `TriagedAction` (`float64`) — tag ``json:"triaged_action,omitempty"``: TriagedAction: The triaged action applied to the message.
- `TriagedObjectID` (`StringID`) — tag ``json:"triaged_object_id,omitempty"``: TriagedObjectID: The message triaged action object id.
- `TriagedObjectType` (`float64`) — tag ``json:"triaged_object_type,omitempty"``: TriagedObjectType: The message triaged action object type.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The ID of the user who created the message.
- `Links` (`ChatListMessageRepliesResponseDataItemLinks`) — tag ``json:"links,omitzero"``: Links: The links to elements of the message.

#### `type ChatListMessageRepliesResponseDataItemLinks` (struct)

```go
type ChatListMessageRepliesResponseDataItemLinks struct {
	// Reactions: The link to the reactions of this message.
	Reactions string `json:"reactions,omitempty"`
	// TaggedUsers: The link to the tagged users of this message.
	TaggedUsers string `json:"tagged_users,omitempty"`
}
```

ChatListMessageRepliesResponseDataItemLinks represents a ClickUp API Chat object.

**Campos:**

- `Reactions` (`string`) — tag ``json:"reactions,omitempty"``: Reactions: The link to the reactions of this message.
- `TaggedUsers` (`string`) — tag ``json:"tagged_users,omitempty"``: TaggedUsers: The link to the tagged users of this message.

#### `type ChatListMessageTaggedUsersOptions` (struct)

```go
type ChatListMessageTaggedUsersOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

ChatListMessageTaggedUsersOptions holds optional query parameters for [ChatService.ListMessageTaggedUsers].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type ChatListMessagesOptions` (struct)

```go
type ChatListMessagesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}
```

ChatListMessagesOptions holds optional query parameters for [ChatService.ListMessages].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.
- `ContentFormat` (`string`): ContentFormat sets the content_format query parameter.

#### `type ChatListMessagesResponse` (struct)

```go
type ChatListMessagesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []ChatListMessagesResponseDataItem `json:"data,omitempty"`
}
```

ChatListMessagesResponse represents a ClickUp API Chat object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]ChatListMessagesResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type ChatListMessagesResponseDataItem` (struct)

```go
type ChatListMessagesResponseDataItem struct {
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// PostData: The data of the post message.
	PostData ChatListMessagesResponseDataItemPostData `json:"post_data,omitzero"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessagesResponseDataItemLinks `json:"links,omitzero"`
	// RepliesCount: The number of replies to the message.
	RepliesCount float64 `json:"replies_count,omitempty"`
}
```

ChatListMessagesResponseDataItem represents a ClickUp API Chat object.

**Campos:**

- `Assignee` (`string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `AssignedBy` (`string`) — tag ``json:"assigned_by,omitempty"``: AssignedBy: The user who assigned the message.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message.
- `Date` (`float64`) — tag ``json:"date,omitempty"``: Date: The date & time the message was created (Unix epoch milliseconds timestamp).
- `DateAssigned` (`float64`) — tag ``json:"date_assigned,omitempty"``: DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
- `DateResolved` (`float64`) — tag ``json:"date_resolved,omitempty"``: DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
- `DateUpdated` (`float64`) — tag ``json:"date_updated,omitempty"``: DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
- `GroupAssignee` (`string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the message.
- `ParentChannel` (`string`) — tag ``json:"parent_channel,omitempty"``: ParentChannel: The ID of the chat this message belongs to.
- `ParentMessage` (`string`) — tag ``json:"parent_message,omitempty"``: ParentMessage: The ID of the message this message is a reply to.
- `PostData` (`ChatListMessagesResponseDataItemPostData`) — tag ``json:"post_data,omitzero"``: PostData: The data of the post message.
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``: Resolved: Whether the message is resolved.
- `ResolvedBy` (`string`) — tag ``json:"resolved_by,omitempty"``: ResolvedBy: The user who resolved the message.
- `TriagedAction` (`float64`) — tag ``json:"triaged_action,omitempty"``: TriagedAction: The triaged action applied to the message.
- `TriagedObjectID` (`StringID`) — tag ``json:"triaged_object_id,omitempty"``: TriagedObjectID: The message triaged action object id.
- `TriagedObjectType` (`float64`) — tag ``json:"triaged_object_type,omitempty"``: TriagedObjectType: The message triaged action object type.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The ID of the user who created the message.
- `Links` (`ChatListMessagesResponseDataItemLinks`) — tag ``json:"links,omitzero"``: Links: The links to elements of the message.
- `RepliesCount` (`float64`) — tag ``json:"replies_count,omitempty"``: RepliesCount: The number of replies to the message.

#### `type ChatListMessagesResponseDataItemLinks` (struct)

```go
type ChatListMessagesResponseDataItemLinks struct {
	// Reactions: The link to the reactions of this message.
	Reactions string `json:"reactions,omitempty"`
	// Replies: The link to the replies of this message.
	Replies string `json:"replies,omitempty"`
	// TaggedUsers: The link to the tagged users of this message.
	TaggedUsers string `json:"tagged_users,omitempty"`
}
```

ChatListMessagesResponseDataItemLinks represents a ClickUp API Chat object.

**Campos:**

- `Reactions` (`string`) — tag ``json:"reactions,omitempty"``: Reactions: The link to the reactions of this message.
- `Replies` (`string`) — tag ``json:"replies,omitempty"``: Replies: The link to the replies of this message.
- `TaggedUsers` (`string`) — tag ``json:"tagged_users,omitempty"``: TaggedUsers: The link to the tagged users of this message.

#### `type ChatListMessagesResponseDataItemPostData` (struct)

```go
type ChatListMessagesResponseDataItemPostData struct {
	// Subtype: The subtype of the chat post.
	Subtype ChatListMessagesResponseDataItemPostDataSubtype `json:"subtype,omitzero"`
	// Title: The title of the chat post.
	Title string `json:"title,omitempty"`
}
```

ChatListMessagesResponseDataItemPostData represents a ClickUp API Chat object.

**Campos:**

- `Subtype` (`ChatListMessagesResponseDataItemPostDataSubtype`) — tag ``json:"subtype,omitzero"``: Subtype: The subtype of the chat post.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title: The title of the chat post.

#### `type ChatListMessagesResponseDataItemPostDataSubtype` (struct)

```go
type ChatListMessagesResponseDataItemPostDataSubtype struct {
	// ID: The subtype ID of the chat post.
	ID StringID `json:"id,omitempty"`
	// Name: The subtype name of the chat post.
	Name string `json:"name,omitempty"`
}
```

ChatListMessagesResponseDataItemPostDataSubtype represents a ClickUp API Chat object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The subtype ID of the chat post.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: The subtype name of the chat post.

#### `type ChatListScheduledMessagesOptions` (struct)

```go
type ChatListScheduledMessagesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}
```

ChatListScheduledMessagesOptions holds optional query parameters for [ChatService.ListScheduledMessages].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.
- `ContentFormat` (`string`): ContentFormat sets the content_format query parameter.

#### `type ChatService` (struct)

```go
type ChatService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

ChatService provides operations for ClickUp Chat endpoints.

**Métodos:**

```go
func (s *ChatService) AllChannels(ctx context.Context, workspaceID string, opts *ChatListChannelsOptions) iter.Seq2[ChatListChannelsResponseDataItem, error]
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *ChatListChannelsOptions`
- **Retornos:** `iter.Seq2[ChatListChannelsResponseDataItem, error]`

AllChannels returns an [iter.Seq2] iterator over all Chat channels in
workspaceID, following ClickUp API v3 next_cursor tokens.

```go
func (s *ChatService) AllMessages(ctx context.Context, workspaceID, channelID string, opts *ChatListMessagesOptions) iter.Seq2[ChatListMessagesResponseDataItem, error]
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `opts *ChatListMessagesOptions`
- **Retornos:** `iter.Seq2[ChatListMessagesResponseDataItem, error]`

AllMessages returns an [iter.Seq2] iterator over all Chat messages in
channelID, following ClickUp API v3 next_cursor tokens.

```go
func (s *ChatService) CreateChannel(ctx context.Context, workspaceID string, req ChatCreateChannelRequest) (ChatCreateChannelResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req ChatCreateChannelRequest`
- **Retornos:** `ChatCreateChannelResponse`, `*Response`, `error`

CreateChannel calls POST /api/v3/workspaces/{workspace_id}/chat/channels (Create a Channel).

```go
func (s *ChatService) CreateDirectMessageChannel(ctx context.Context, workspaceID string, req ChatCreateDirectMessageChannelRequest) (ChatCreateChannelResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req ChatCreateDirectMessageChannelRequest`
- **Retornos:** `ChatCreateChannelResponse`, `*Response`, `error`

CreateDirectMessageChannel calls POST /api/v3/workspaces/{workspace_id}/chat/channels/direct_message (Create a Direct Message).

```go
func (s *ChatService) CreateLocationChannel(ctx context.Context, workspaceID string, req ChatCreateLocationChannelRequest) (ChatCreateChannelResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req ChatCreateLocationChannelRequest`
- **Retornos:** `ChatCreateChannelResponse`, `*Response`, `error`

CreateLocationChannel calls POST /api/v3/workspaces/{workspace_id}/chat/channels/location (Create a Channel on a Space, Folder, or List).

```go
func (s *ChatService) CreateMessage(ctx context.Context, workspaceID string, channelID string, req ChatCreateMessageRequest) (ChatCreateMessageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `req ChatCreateMessageRequest`
- **Retornos:** `ChatCreateMessageResponse`, `*Response`, `error`

CreateMessage calls POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages (Send a message).
Warning: sends a message or notification to people; never retried automatically.

```go
func (s *ChatService) CreateReaction(ctx context.Context, workspaceID string, messageID string, req ChatCreateReactionRequest) (ChatCreateMessageRequestReaction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`, `req ChatCreateReactionRequest`
- **Retornos:** `ChatCreateMessageRequestReaction`, `*Response`, `error`

CreateReaction calls POST /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions (Create a message reaction).

```go
func (s *ChatService) CreateReplyMessage(ctx context.Context, workspaceID string, messageID string, req ChatCreateReplyMessageRequest) (ChatCreateReplyMessageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`, `req ChatCreateReplyMessageRequest`
- **Retornos:** `ChatCreateReplyMessageResponse`, `*Response`, `error`

CreateReplyMessage calls POST /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies (Create a reply message).
Warning: sends a message or notification to people; never retried automatically.

```go
func (s *ChatService) CreateScheduledMessage(ctx context.Context, workspaceID string, channelID string, req ChatCreateScheduledMessageRequest) (ChatCreateScheduledMessageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `req ChatCreateScheduledMessageRequest`
- **Retornos:** `ChatCreateScheduledMessageResponse`, `*Response`, `error`

CreateScheduledMessage calls POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages (Schedule a message).
Warning: sends a message or notification to people; never retried automatically.

```go
func (s *ChatService) DeleteChannel(ctx context.Context, workspaceID string, channelID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`
- **Retornos:** `*Response`, `error`

DeleteChannel calls DELETE /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id} (Delete a Channel).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ChatService) DeleteMessage(ctx context.Context, workspaceID string, messageID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`
- **Retornos:** `*Response`, `error`

DeleteMessage calls DELETE /api/v3/workspaces/{workspace_id}/chat/messages/{message_id} (Delete a message).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ChatService) DeleteReaction(ctx context.Context, workspaceID string, messageID string, reaction string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`, `reaction string`
- **Retornos:** `*Response`, `error`

DeleteReaction calls DELETE /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions/{reaction} (Delete a message reaction).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ChatService) DeleteScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `scheduledMessageID string`
- **Retornos:** `*Response`, `error`

DeleteScheduledMessage calls DELETE /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id} (Delete a scheduled message).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ChatService) FollowChannel(ctx context.Context, workspaceID string, channelID string, userID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `userID string`
- **Retornos:** `*Response`, `error`

FollowChannel calls POST /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id} (Follow a Channel).

```go
func (s *ChatService) GetChannel(ctx context.Context, workspaceID string, channelID string, opts *ChatGetChannelOptions) (ChatCreateChannelResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `opts *ChatGetChannelOptions`
- **Retornos:** `ChatCreateChannelResponse`, `*Response`, `error`

GetChannel calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id} (Retrieve a Channel).

```go
func (s *ChatService) GetMessage(ctx context.Context, workspaceID string, messageID string, opts *ChatGetMessageOptions) (ChatGetMessageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`, `opts *ChatGetMessageOptions`
- **Retornos:** `ChatGetMessageResponse`, `*Response`, `error`

GetMessage calls GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id} (Retrieve a message).

```go
func (s *ChatService) GetScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string, opts *ChatGetScheduledMessageOptions) (ChatCreateScheduledMessageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `scheduledMessageID string`, `opts *ChatGetScheduledMessageOptions`
- **Retornos:** `ChatCreateScheduledMessageResponse`, `*Response`, `error`

GetScheduledMessage calls GET /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id} (Retrieve a scheduled message).

```go
func (s *ChatService) ListChannelFollowers(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelFollowersOptions) (ChatListChannelFollowersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `opts *ChatListChannelFollowersOptions`
- **Retornos:** `ChatListChannelFollowersResponse`, `*Response`, `error`

ListChannelFollowers calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers (Retrieve Channel followers).

```go
func (s *ChatService) ListChannelMembers(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelMembersOptions) (ChatListChannelFollowersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `opts *ChatListChannelMembersOptions`
- **Retornos:** `ChatListChannelFollowersResponse`, `*Response`, `error`

ListChannelMembers calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/members (Retrieve Channel members).

```go
func (s *ChatService) ListChannelScheduledMessages(ctx context.Context, workspaceID string, channelID string, opts *ChatListChannelScheduledMessagesOptions) (ChatListChannelScheduledMessagesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `opts *ChatListChannelScheduledMessagesOptions`
- **Retornos:** `ChatListChannelScheduledMessagesResponse`, `*Response`, `error`

ListChannelScheduledMessages calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages (Retrieve Channel scheduled messages).

```go
func (s *ChatService) ListChannels(ctx context.Context, workspaceID string, opts *ChatListChannelsOptions) (ChatListChannelsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *ChatListChannelsOptions`
- **Retornos:** `ChatListChannelsResponse`, `*Response`, `error`

ListChannels calls GET /api/v3/workspaces/{workspace_id}/chat/channels (Retrieve Channels).

```go
func (s *ChatService) ListCommentSubtypes(ctx context.Context, workspaceID string, commentType string, opts *ChatListCommentSubtypesOptions) (ChatListCommentSubtypesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `commentType string`, `opts *ChatListCommentSubtypesOptions`
- **Retornos:** `ChatListCommentSubtypesResponse`, `*Response`, `error`

ListCommentSubtypes calls GET /api/v3/workspaces/{workspace_id}/comments/types/{comment_type}/subtypes (Retrieve post subtypes).

```go
func (s *ChatService) ListMessageReactions(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageReactionsOptions) (ChatListMessageReactionsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`, `opts *ChatListMessageReactionsOptions`
- **Retornos:** `ChatListMessageReactionsResponse`, `*Response`, `error`

ListMessageReactions calls GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions (Retrieve message reactions).

```go
func (s *ChatService) ListMessageReplies(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageRepliesOptions) (ChatListMessageRepliesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`, `opts *ChatListMessageRepliesOptions`
- **Retornos:** `ChatListMessageRepliesResponse`, `*Response`, `error`

ListMessageReplies calls GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies (Retrieve message replies).

```go
func (s *ChatService) ListMessageTaggedUsers(ctx context.Context, workspaceID string, messageID string, opts *ChatListMessageTaggedUsersOptions) (ChatListChannelFollowersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`, `opts *ChatListMessageTaggedUsersOptions`
- **Retornos:** `ChatListChannelFollowersResponse`, `*Response`, `error`

ListMessageTaggedUsers calls GET /api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/tagged_users (Retrieve message tagged users).

```go
func (s *ChatService) ListMessages(ctx context.Context, workspaceID string, channelID string, opts *ChatListMessagesOptions) (ChatListMessagesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `opts *ChatListMessagesOptions`
- **Retornos:** `ChatListMessagesResponse`, `*Response`, `error`

ListMessages calls GET /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages (Retrieve Channel messages).

```go
func (s *ChatService) ListScheduledMessages(ctx context.Context, workspaceID string, opts *ChatListScheduledMessagesOptions) (ChatListChannelScheduledMessagesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *ChatListScheduledMessagesOptions`
- **Retornos:** `ChatListChannelScheduledMessagesResponse`, `*Response`, `error`

ListScheduledMessages calls GET /api/v3/workspaces/{workspace_id}/chat/scheduled_messages (Retrieve scheduled messages).

```go
func (s *ChatService) UnfollowChannel(ctx context.Context, workspaceID string, channelID string, userID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `userID string`
- **Retornos:** `*Response`, `error`

UnfollowChannel calls DELETE /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id} (Unfollow a Channel).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ChatService) UpdateChannel(ctx context.Context, workspaceID string, channelID string, req ChatUpdateChannelRequest) (ChatCreateChannelResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `channelID string`, `req ChatUpdateChannelRequest`
- **Retornos:** `ChatCreateChannelResponse`, `*Response`, `error`

UpdateChannel calls PATCH /api/v3/workspaces/{workspace_id}/chat/channels/{channel_id} (Update a Channel).

```go
func (s *ChatService) UpdateMessage(ctx context.Context, workspaceID string, messageID string, req ChatUpdateMessageRequest) (ChatUpdateMessageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `messageID string`, `req ChatUpdateMessageRequest`
- **Retornos:** `ChatUpdateMessageResponse`, `*Response`, `error`

UpdateMessage calls PATCH /api/v3/workspaces/{workspace_id}/chat/messages/{message_id} (Update a message).

```go
func (s *ChatService) UpdateScheduledMessage(ctx context.Context, workspaceID string, scheduledMessageID string, req ChatUpdateScheduledMessageRequest) (ChatCreateScheduledMessageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `scheduledMessageID string`, `req ChatUpdateScheduledMessageRequest`
- **Retornos:** `ChatCreateScheduledMessageResponse`, `*Response`, `error`

UpdateScheduledMessage calls PATCH /api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id} (Update a scheduled message).

#### `type ChatUpdateChannelRequest` (struct)

```go
type ChatUpdateChannelRequest struct {
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// Description: The updated description of the Chat.
	Description *string `json:"description,omitempty"`
	// Location: The updated location of the chat: Space, Folder, or list.
	Location DocsCreateRequestParent `json:"location,omitzero"`
	// Name: The updated name of the Chat.
	Name *string `json:"name,omitempty"`
	// Topic: The updated topic of the Chat.
	Topic *string `json:"topic,omitempty"`
	// Visibility: The updated visibility of the Chat.
	Visibility *string `json:"visibility,omitempty"`
}
```

ChatUpdateChannelRequest represents a ClickUp API Chat object.

**Campos:**

- `ContentFormat` (`*string`) — tag ``json:"content_format,omitempty"``: ContentFormat: The format of content field values (Default: text/md).
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description: The updated description of the Chat.
- `Location` (`DocsCreateRequestParent`) — tag ``json:"location,omitzero"``: Location: The updated location of the chat: Space, Folder, or list.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name: The updated name of the Chat.
- `Topic` (`*string`) — tag ``json:"topic,omitempty"``: Topic: The updated topic of the Chat.
- `Visibility` (`*string`) — tag ``json:"visibility,omitempty"``: Visibility: The updated visibility of the Chat.

#### `type ChatUpdateMessageRequest` (struct)

```go
type ChatUpdateMessageRequest struct {
	// Assignee: The possible assignee of the message.
	Assignee *string `json:"assignee,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
	Content *string `json:"content,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// PostData: The data of the post message.
	PostData ChatCreateMessageRequestPostData `json:"post_data,omitzero"`
	// Resolved: Whether the message is resolved.
	Resolved *bool `json:"resolved,omitempty"`
}
```

ChatUpdateMessageRequest represents a ClickUp API Chat object.

**Campos:**

- `Assignee` (`*string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `GroupAssignee` (`*string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content: The full content of the message to be created. In `text/md`, `[title](#attachment#<attachment_id>)` adds a file and `...
- `ContentFormat` (`*string`) — tag ``json:"content_format,omitempty"``: ContentFormat: The format of content field values (Default: text/md).
- `PostData` (`ChatCreateMessageRequestPostData`) — tag ``json:"post_data,omitzero"``: PostData: The data of the post message.
- `Resolved` (`*bool`) — tag ``json:"resolved,omitempty"``: Resolved: Whether the message is resolved.

#### `type ChatUpdateMessageResponse` (struct)

```go
type ChatUpdateMessageResponse struct {
	// PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
	PostData ChatCreateMessageResponsePostData `json:"post_data,omitzero"`
	// Assignee: The possible assignee of the message.
	Assignee string `json:"assignee,omitempty"`
	// AssignedBy: The user who assigned the message.
	AssignedBy string `json:"assigned_by,omitempty"`
	// Content: The full content of the message.
	Content string `json:"content,omitempty"`
	// Date: The date & time the message was created (Unix epoch milliseconds timestamp).
	Date float64 `json:"date,omitempty"`
	// DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
	DateAssigned float64 `json:"date_assigned,omitempty"`
	// DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
	DateResolved float64 `json:"date_resolved,omitempty"`
	// DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
	DateUpdated float64 `json:"date_updated,omitempty"`
	// GroupAssignee: The possible group assignee of the message.
	GroupAssignee string `json:"group_assignee,omitempty"`
	// ID: The ID of the message.
	ID StringID `json:"id,omitempty"`
	// ParentChannel: The ID of the chat this message belongs to.
	ParentChannel string `json:"parent_channel,omitempty"`
	// ParentMessage: The ID of the message this message is a reply to.
	ParentMessage string `json:"parent_message,omitempty"`
	// Resolved: Whether the message is resolved.
	Resolved bool `json:"resolved,omitempty"`
	// ResolvedBy: The user who resolved the message.
	ResolvedBy string `json:"resolved_by,omitempty"`
	// TriagedAction: The triaged action applied to the message.
	TriagedAction float64 `json:"triaged_action,omitempty"`
	// TriagedObjectID: The message triaged action object id.
	TriagedObjectID StringID `json:"triaged_object_id,omitempty"`
	// TriagedObjectType: The message triaged action object type.
	TriagedObjectType float64 `json:"triaged_object_type,omitempty"`
	// Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
	Type string `json:"type,omitempty"`
	// UserID: The ID of the user who created the message.
	UserID StringID `json:"user_id,omitempty"`
	// RepliesCount: The number of replies to the message.
	RepliesCount float64 `json:"replies_count,omitempty"`
	// Links: The links to elements of the message.
	Links ChatListMessagesResponseDataItemLinks `json:"links,omitzero"`
}
```

ChatUpdateMessageResponse represents a ClickUp API Chat object.

**Campos:**

- `PostData` (`ChatCreateMessageResponsePostData`) — tag ``json:"post_data,omitzero"``: PostData: Additional data for post-type messages. Required only when `type` is `post`. If omitted, a default post subtype for t...
- `Assignee` (`string`) — tag ``json:"assignee,omitempty"``: Assignee: The possible assignee of the message.
- `AssignedBy` (`string`) — tag ``json:"assigned_by,omitempty"``: AssignedBy: The user who assigned the message.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content: The full content of the message.
- `Date` (`float64`) — tag ``json:"date,omitempty"``: Date: The date & time the message was created (Unix epoch milliseconds timestamp).
- `DateAssigned` (`float64`) — tag ``json:"date_assigned,omitempty"``: DateAssigned: The date & time the message was assigned (Unix epoch milliseconds timestamp).
- `DateResolved` (`float64`) — tag ``json:"date_resolved,omitempty"``: DateResolved: The date & time the message was resolved (Unix epoch milliseconds timestamp).
- `DateUpdated` (`float64`) — tag ``json:"date_updated,omitempty"``: DateUpdated: The date & time the message was updated (Unix epoch milliseconds timestamp).
- `GroupAssignee` (`string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee: The possible group assignee of the message.
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the message.
- `ParentChannel` (`string`) — tag ``json:"parent_channel,omitempty"``: ParentChannel: The ID of the chat this message belongs to.
- `ParentMessage` (`string`) — tag ``json:"parent_message,omitempty"``: ParentMessage: The ID of the message this message is a reply to.
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``: Resolved: Whether the message is resolved.
- `ResolvedBy` (`string`) — tag ``json:"resolved_by,omitempty"``: ResolvedBy: The user who resolved the message.
- `TriagedAction` (`float64`) — tag ``json:"triaged_action,omitempty"``: TriagedAction: The triaged action applied to the message.
- `TriagedObjectID` (`StringID`) — tag ``json:"triaged_object_id,omitempty"``: TriagedObjectID: The message triaged action object id.
- `TriagedObjectType` (`float64`) — tag ``json:"triaged_object_type,omitempty"``: TriagedObjectType: The message triaged action object type.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of message. Use `message` for a regular chat message, or `post` for a post. When using `post`, you may optio...
- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The ID of the user who created the message.
- `RepliesCount` (`float64`) — tag ``json:"replies_count,omitempty"``: RepliesCount: The number of replies to the message.
- `Links` (`ChatListMessagesResponseDataItemLinks`) — tag ``json:"links,omitzero"``: Links: The links to elements of the message.

#### `type ChatUpdateScheduledMessageRequest` (struct)

```go
type ChatUpdateScheduledMessageRequest struct {
	// Content: The new content of the message.
	Content *string `json:"content,omitempty"`
	// ContentFormat: The format of content field values (Default: text/md).
	ContentFormat *string `json:"content_format,omitempty"`
	// ScheduledAt: The new date & time to send the message (Unix epoch milliseconds timestamp). It must be at least 1 minute and at most...
	ScheduledAt *EpochMillis `json:"scheduled_at,omitempty"`
}
```

ChatUpdateScheduledMessageRequest represents a ClickUp API Chat object.

**Campos:**

- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content: The new content of the message.
- `ContentFormat` (`*string`) — tag ``json:"content_format,omitempty"``: ContentFormat: The format of content field values (Default: text/md).
- `ScheduledAt` (`*EpochMillis`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt: The new date & time to send the message (Unix epoch milliseconds timestamp). It must be at least 1 minute and at most...

#### `type Checklist` (struct)

```go
type Checklist struct {
	// ID is the checklist identifier.
	ID StringID `json:"id,omitempty"`
	// TaskID is the parent task identifier.
	TaskID StringID `json:"task_id,omitempty"`
	// Name is the checklist title.
	Name string `json:"name,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Orderindex is the checklist display order.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Creator is the numeric user ID of the checklist creator.
	Creator FlexInt `json:"creator,omitempty"`
	// Resolved is the count of resolved checklist items.
	Resolved FlexInt `json:"resolved,omitempty"`
	// Unresolved is the count of unresolved checklist items.
	Unresolved FlexInt `json:"unresolved,omitempty"`
	// Items lists the items inside this checklist.
	Items []ChecklistItem `json:"items,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Checklist represents a ClickUp checklist attached to a [Task].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the checklist identifier.
- `TaskID` (`StringID`) — tag ``json:"task_id,omitempty"``: TaskID is the parent task identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the checklist title.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the checklist display order.
- `Creator` (`FlexInt`) — tag ``json:"creator,omitempty"``: Creator is the numeric user ID of the checklist creator.
- `Resolved` (`FlexInt`) — tag ``json:"resolved,omitempty"``: Resolved is the count of resolved checklist items.
- `Unresolved` (`FlexInt`) — tag ``json:"unresolved,omitempty"``: Unresolved is the count of unresolved checklist items.
- `Items` (`[]ChecklistItem`) — tag ``json:"items,omitempty"``: Items lists the items inside this checklist.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Checklist) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Checklist, re-emitting any preserved Extra fields.

```go
func (v *Checklist) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Checklist, capturing unknown fields in Extra.

#### `type ChecklistItem` (struct)

```go
type ChecklistItem struct {
	// ID is the checklist item identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the checklist item text.
	Name string `json:"name,omitempty"`
	// Orderindex is the item display order.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Assignee is the user assigned to this checklist item, if any.
	Assignee *User `json:"assignee,omitempty"`
	// GroupAssignee is the user group assigned to this item, if any.
	GroupAssignee *UserGroup `json:"group_assignee,omitempty"`
	// Resolved reports whether the checklist item is checked off.
	Resolved bool `json:"resolved,omitempty"`
	// Parent is the parent checklist item ID for nested items, if any.
	Parent StringID `json:"parent,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Children lists nested sub-items under this checklist item.
	Children []ChecklistItem `json:"children,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ChecklistItem represents a single item inside a ClickUp [Checklist].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the checklist item identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the checklist item text.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the item display order.
- `Assignee` (`*User`) — tag ``json:"assignee,omitempty"``: Assignee is the user assigned to this checklist item, if any.
- `GroupAssignee` (`*UserGroup`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee is the user group assigned to this item, if any.
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``: Resolved reports whether the checklist item is checked off.
- `Parent` (`StringID`) — tag ``json:"parent,omitempty"``: Parent is the parent checklist item ID for nested items, if any.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `Children` (`[]ChecklistItem`) — tag ``json:"children,omitempty"``: Children lists nested sub-items under this checklist item.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v ChecklistItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ChecklistItem, re-emitting any preserved Extra fields.

```go
func (v *ChecklistItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ChecklistItem, capturing unknown fields in Extra.

#### `type ChecklistResponse` (struct)

```go
type ChecklistResponse struct {
	// Checklist is the created or updated checklist.
	Checklist Checklist `json:"checklist,omitzero"`
}
```

ChecklistResponse is the envelope returned by Checklist create/update
endpoints.

**Campos:**

- `Checklist` (`Checklist`) — tag ``json:"checklist,omitzero"``: Checklist is the created or updated checklist.

#### `type ChecklistsCreateItemRequest` (struct)

```go
type ChecklistsCreateItemRequest struct {
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Assignee is the assignee field.
	Assignee *int64 `json:"assignee,omitempty"`
}
```

ChecklistsCreateItemRequest represents a ClickUp API Checklists object.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Assignee` (`*int64`) — tag ``json:"assignee,omitempty"``: Assignee is the assignee field.

#### `type ChecklistsCreateOptions` (struct)

```go
type ChecklistsCreateOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

ChecklistsCreateOptions holds optional query parameters for [ChecklistsService.Create].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type ChecklistsService` (struct)

```go
type ChecklistsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

ChecklistsService provides operations for ClickUp Checklists endpoints.

**Métodos:**

```go
func (s *ChecklistsService) Create(ctx context.Context, taskID string, req FoldersUpdateRequest, opts *ChecklistsCreateOptions) (ChecklistResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `req FoldersUpdateRequest`, `opts *ChecklistsCreateOptions`
- **Retornos:** `ChecklistResponse`, `*Response`, `error`

Create calls POST /v2/task/{task_id}/checklist (Create Checklist).

```go
func (s *ChecklistsService) CreateItem(ctx context.Context, checklistID string, req ChecklistsCreateItemRequest) (ChecklistResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `checklistID string`, `req ChecklistsCreateItemRequest`
- **Retornos:** `ChecklistResponse`, `*Response`, `error`

CreateItem calls POST /v2/checklist/{checklist_id}/checklist_item (Create Checklist Item).

```go
func (s *ChecklistsService) Delete(ctx context.Context, checklistID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `checklistID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/checklist/{checklist_id} (Delete Checklist).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ChecklistsService) DeleteItem(ctx context.Context, checklistID string, checklistItemID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `checklistID string`, `checklistItemID string`
- **Retornos:** `*Response`, `error`

DeleteItem calls DELETE /v2/checklist/{checklist_id}/checklist_item/{checklist_item_id} (Delete Checklist Item).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ChecklistsService) Update(ctx context.Context, checklistID string, req ChecklistsUpdateRequest) (ChecklistResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `checklistID string`, `req ChecklistsUpdateRequest`
- **Retornos:** `ChecklistResponse`, `*Response`, `error`

Update calls PUT /v2/checklist/{checklist_id} (Edit Checklist).

```go
func (s *ChecklistsService) UpdateItem(ctx context.Context, checklistID string, checklistItemID string, req ChecklistsUpdateItemRequest) (ChecklistResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `checklistID string`, `checklistItemID string`, `req ChecklistsUpdateItemRequest`
- **Retornos:** `ChecklistResponse`, `*Response`, `error`

UpdateItem calls PUT /v2/checklist/{checklist_id}/checklist_item/{checklist_item_id} (Edit Checklist Item).

#### `type ChecklistsUpdateItemRequest` (struct)

```go
type ChecklistsUpdateItemRequest struct {
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Assignee is the assignee field.
	Assignee *string `json:"assignee,omitempty"`
	// Resolved is the resolved field.
	Resolved *bool `json:"resolved,omitempty"`
	// Parent: To nest a checklist item under another checklist item, include the other item's `checklist_item_id`.
	Parent *string `json:"parent,omitempty"`
}
```

ChecklistsUpdateItemRequest represents a ClickUp API Checklists object.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Assignee` (`*string`) — tag ``json:"assignee,omitempty"``: Assignee is the assignee field.
- `Resolved` (`*bool`) — tag ``json:"resolved,omitempty"``: Resolved is the resolved field.
- `Parent` (`*string`) — tag ``json:"parent,omitempty"``: Parent: To nest a checklist item under another checklist item, include the other item's `checklist_item_id`.

#### `type ChecklistsUpdateRequest` (struct)

```go
type ChecklistsUpdateRequest struct {
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Position: Position refers to the order of appearance of checklists on a task.\ \ To set a checklist to appear at the top of the...
	Position *int64 `json:"position,omitempty"`
}
```

ChecklistsUpdateRequest represents a ClickUp API Checklists object.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Position` (`*int64`) — tag ``json:"position,omitempty"``: Position: Position refers to the order of appearance of checklists on a task.\ \ To set a checklist to appear at the top of the...

#### `type Client` (struct)

```go
type Client struct {
	// Auth provides operations for ClickUp Auth endpoints.
	Auth *AuthService
	// Workspaces provides operations for ClickUp Workspaces (teams in API v2).
	Workspaces *WorkspacesService
	// Spaces provides operations for ClickUp Spaces endpoints.
	Spaces *SpacesService
	// Folders provides operations for ClickUp Folders endpoints.
	Folders *FoldersService
	// Lists provides operations for ClickUp Lists endpoints.
	Lists *ListsService
	// Tasks provides operations for ClickUp Tasks endpoints.
	Tasks *TasksService
	// Checklists provides operations for ClickUp Checklists endpoints.
	Checklists *ChecklistsService
	// Tags provides operations for ClickUp Tags endpoints.
	Tags *TagsService
	// CustomFields provides operations for ClickUp CustomFields endpoints.
	CustomFields *CustomFieldsService
	// Comments provides operations for ClickUp Comments endpoints.
	Comments *CommentsService
	// Attachments provides operations for ClickUp Attachments endpoints.
	Attachments *AttachmentsService
	// Views provides operations for ClickUp Views endpoints.
	Views *ViewsService
	// Goals provides operations for ClickUp Goals endpoints.
	Goals *GoalsService
	// Templates provides operations for ClickUp Templates endpoints.
	Templates *TemplatesService
	// TimeTracking provides operations for ClickUp TimeTracking endpoints.
	TimeTracking *TimeTrackingService
	// Users provides operations for ClickUp Users endpoints.
	Users *UsersService
	// Guests provides operations for ClickUp Guests endpoints.
	Guests *GuestsService
	// Groups provides operations for ClickUp Groups endpoints.
	Groups *GroupsService
	// Webhooks provides operations for ClickUp Webhooks endpoints.
	Webhooks *WebhooksService
	// Docs provides operations for ClickUp Docs endpoints.
	Docs *DocsService
	// Chat provides operations for ClickUp Chat endpoints.
	Chat *ChatService
	// PersonalPriorities provides operations for ClickUp PersonalPriorities endpoints.
	PersonalPriorities *PersonalPrioritiesService
	// ACLs provides operations for ClickUp ACLs endpoints.
	ACLs *ACLsService
	// PeopleFields provides operations for ClickUp PeopleFields endpoints.
	PeopleFields *PeopleFieldsService
	// AI provides operations for ClickUp AI endpoints.
	AI *AIService
	// AuditLogs provides operations for ClickUp AuditLogs endpoints.
	AuditLogs *AuditLogsService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// uploadIdleTimeout is the inactivity timeout for streaming file uploads.
	uploadIdleTimeout time.Duration
	// errorReadTimeout bounds reading error bodies and draining connections.
	errorReadTimeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures on GET and HEAD.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and rate limit calculations.
	now func() time.Time
}
```

Client is a safe-for-concurrent-use HTTP client for the ClickUp Public
APIs v2 and v3.

**Campos:**

- `Auth` (`*AuthService`): Auth provides operations for ClickUp Auth endpoints.
- `Workspaces` (`*WorkspacesService`): Workspaces provides operations for ClickUp Workspaces (teams in API v2).
- `Spaces` (`*SpacesService`): Spaces provides operations for ClickUp Spaces endpoints.
- `Folders` (`*FoldersService`): Folders provides operations for ClickUp Folders endpoints.
- `Lists` (`*ListsService`): Lists provides operations for ClickUp Lists endpoints.
- `Tasks` (`*TasksService`): Tasks provides operations for ClickUp Tasks endpoints.
- `Checklists` (`*ChecklistsService`): Checklists provides operations for ClickUp Checklists endpoints.
- `Tags` (`*TagsService`): Tags provides operations for ClickUp Tags endpoints.
- `CustomFields` (`*CustomFieldsService`): CustomFields provides operations for ClickUp CustomFields endpoints.
- `Comments` (`*CommentsService`): Comments provides operations for ClickUp Comments endpoints.
- `Attachments` (`*AttachmentsService`): Attachments provides operations for ClickUp Attachments endpoints.
- `Views` (`*ViewsService`): Views provides operations for ClickUp Views endpoints.
- `Goals` (`*GoalsService`): Goals provides operations for ClickUp Goals endpoints.
- `Templates` (`*TemplatesService`): Templates provides operations for ClickUp Templates endpoints.
- `TimeTracking` (`*TimeTrackingService`): TimeTracking provides operations for ClickUp TimeTracking endpoints.
- `Users` (`*UsersService`): Users provides operations for ClickUp Users endpoints.
- `Guests` (`*GuestsService`): Guests provides operations for ClickUp Guests endpoints.
- `Groups` (`*GroupsService`): Groups provides operations for ClickUp Groups endpoints.
- `Webhooks` (`*WebhooksService`): Webhooks provides operations for ClickUp Webhooks endpoints.
- `Docs` (`*DocsService`): Docs provides operations for ClickUp Docs endpoints.
- `Chat` (`*ChatService`): Chat provides operations for ClickUp Chat endpoints.
- `PersonalPriorities` (`*PersonalPrioritiesService`): PersonalPriorities provides operations for ClickUp PersonalPriorities endpoints.
- `ACLs` (`*ACLsService`): ACLs provides operations for ClickUp ACLs endpoints.
- `PeopleFields` (`*PeopleFieldsService`): PeopleFields provides operations for ClickUp PeopleFields endpoints.
- `AI` (`*AIService`): AI provides operations for ClickUp AI endpoints.
- `AuditLogs` (`*AuditLogsService`): AuditLogs provides operations for ClickUp AuditLogs endpoints.

**Construtores:**

```go
func NewClient(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a new [Client] configured with opts. It never mutates
any [*http.Client] supplied via [WithHTTPClient] and never uses
[http.DefaultClient].

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv constructs a [Client] configured from CLICKUP_PERSONAL_TOKEN,
CLICKUP_OAUTH_TOKEN, CLICKUP_BASE_URL, and CLICKUP_TIMEOUT. Setting both
CLICKUP_PERSONAL_TOKEN and CLICKUP_OAUTH_TOKEN returns
[ErrConflictingCredentials]. Explicit [Option] values passed in opts take
precedence over environment variables. It returns [ErrMissingCredentials] if
no authentication is configured by either the environment or opts.

#### `type Comment` (struct)

```go
type Comment struct {
	// ID is the comment identifier.
	ID StringID `json:"id,omitempty"`
	// Comment holds the rich-text blocks making up the comment body.
	Comment []CommentBlock `json:"comment,omitempty"`
	// CommentText is the plain-text representation of the comment.
	CommentText string `json:"comment_text,omitempty"`
	// User is the author of the comment.
	User User `json:"user,omitzero"`
	// Resolved reports whether an assigned comment has been resolved.
	Resolved bool `json:"resolved,omitempty"`
	// Assignee is the user assigned to the comment, if any.
	Assignee *User `json:"assignee,omitempty"`
	// AssignedBy is the user who assigned the comment, if any.
	AssignedBy *User `json:"assigned_by,omitempty"`
	// Reactions lists emoji reactions on the comment.
	Reactions []CommentReaction `json:"reactions,omitempty"`
	// Date is the creation timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// ReplyCount is the number of threaded replies on the comment.
	ReplyCount FlexInt `json:"reply_count,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Comment represents a ClickUp comment on a Task, List, Chat View, or reply
thread.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the comment identifier.
- `Comment` (`[]CommentBlock`) — tag ``json:"comment,omitempty"``: Comment holds the rich-text blocks making up the comment body.
- `CommentText` (`string`) — tag ``json:"comment_text,omitempty"``: CommentText is the plain-text representation of the comment.
- `User` (`User`) — tag ``json:"user,omitzero"``: User is the author of the comment.
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``: Resolved reports whether an assigned comment has been resolved.
- `Assignee` (`*User`) — tag ``json:"assignee,omitempty"``: Assignee is the user assigned to the comment, if any.
- `AssignedBy` (`*User`) — tag ``json:"assigned_by,omitempty"``: AssignedBy is the user who assigned the comment, if any.
- `Reactions` (`[]CommentReaction`) — tag ``json:"reactions,omitempty"``: Reactions lists emoji reactions on the comment.
- `Date` (`EpochMillis`) — tag ``json:"date,omitempty"``: Date is the creation timestamp in milliseconds.
- `ReplyCount` (`FlexInt`) — tag ``json:"reply_count,omitempty"``: ReplyCount is the number of threaded replies on the comment.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Comment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Comment, re-emitting any preserved Extra fields.

```go
func (v *Comment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Comment, capturing unknown fields in Extra.

#### `type CommentBlock` (struct)

```go
type CommentBlock struct {
	// Text is the text content of the block.
	Text string `json:"text,omitempty"`
	// Type is the block type (for example, "tag", "emoticon", "attachment", "frame").
	Type string `json:"type,omitempty"`
	// Attributes holds optional formatting attributes.
	Attributes *CommentBlockAttributes `json:"attributes,omitempty"`
	// User holds the mentioned user when Type is "tag".
	User *User `json:"user,omitempty"`
	// Attachment holds attachment metadata when Type is "attachment".
	Attachment *Attachment `json:"attachment,omitempty"`
	// Extra preserves undocumented block fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CommentBlock represents one rich-text segment inside a ClickUp [Comment].

**Campos:**

- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the text content of the block.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the block type (for example, "tag", "emoticon", "attachment", "frame").
- `Attributes` (`*CommentBlockAttributes`) — tag ``json:"attributes,omitempty"``: Attributes holds optional formatting attributes.
- `User` (`*User`) — tag ``json:"user,omitempty"``: User holds the mentioned user when Type is "tag".
- `Attachment` (`*Attachment`) — tag ``json:"attachment,omitempty"``: Attachment holds attachment metadata when Type is "attachment".
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented block fields across round-trips.

**Métodos:**

```go
func (v CommentBlock) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CommentBlock, re-emitting any preserved Extra fields.

```go
func (v *CommentBlock) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CommentBlock, capturing unknown fields in Extra.

#### `type CommentBlockAttributes` (struct)

```go
type CommentBlockAttributes struct {
	// Bold reports bold text formatting.
	Bold bool `json:"bold,omitempty"`
	// Italic reports italic text formatting.
	Italic bool `json:"italic,omitempty"`
	// Underline reports underline formatting.
	Underline bool `json:"underline,omitempty"`
	// Strike reports strikethrough formatting.
	Strike bool `json:"strike,omitempty"`
	// Code reports inline code formatting.
	Code bool `json:"code,omitempty"`
	// Link is the hyperlink target URL, if present.
	Link string `json:"link,omitempty"`
	// BlockID is the block identifier for structured blocks.
	BlockID string `json:"block-id,omitempty"`
}
```

CommentBlockAttributes holds formatting attributes for a rich-text
[CommentBlock].

**Campos:**

- `Bold` (`bool`) — tag ``json:"bold,omitempty"``: Bold reports bold text formatting.
- `Italic` (`bool`) — tag ``json:"italic,omitempty"``: Italic reports italic text formatting.
- `Underline` (`bool`) — tag ``json:"underline,omitempty"``: Underline reports underline formatting.
- `Strike` (`bool`) — tag ``json:"strike,omitempty"``: Strike reports strikethrough formatting.
- `Code` (`bool`) — tag ``json:"code,omitempty"``: Code reports inline code formatting.
- `Link` (`string`) — tag ``json:"link,omitempty"``: Link is the hyperlink target URL, if present.
- `BlockID` (`string`) — tag ``json:"block-id,omitempty"``: BlockID is the block identifier for structured blocks.

#### `type CommentCursor` (struct)

```go
type CommentCursor struct {
	// Start is the Unix epoch millisecond timestamp of the oldest comment from
	// the previous page.
	Start EpochMillis
	// StartID is the identifier of the oldest comment from the previous page.
	StartID StringID
}
```

CommentCursor holds the dual cursor required by ClickUp API v2 comment
endpoints (start timestamp in milliseconds plus start_id of the oldest
comment returned).

**Campos:**

- `Start` (`EpochMillis`): Start is the Unix epoch millisecond timestamp of the oldest comment from
- `StartID` (`StringID`): StartID is the identifier of the oldest comment from the previous page.

#### `type CommentReaction` (struct)

```go
type CommentReaction struct {
	// Reaction is the emoji name or shortcode.
	Reaction string `json:"reaction,omitempty"`
	// Date is the reaction timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// User is the user who added the reaction.
	User *User `json:"user,omitempty"`
}
```

CommentReaction represents an emoji reaction on a ClickUp [Comment].

**Campos:**

- `Reaction` (`string`) — tag ``json:"reaction,omitempty"``: Reaction is the emoji name or shortcode.
- `Date` (`EpochMillis`) — tag ``json:"date,omitempty"``: Date is the reaction timestamp in milliseconds.
- `User` (`*User`) — tag ``json:"user,omitempty"``: User is the user who added the reaction.

#### `type CommentVersion` (struct)

```go
type CommentVersion struct {
	// ObjectID is the versioned object identifier.
	ObjectID StringID `json:"object_id,omitempty"`
	// ObjectType is the versioned object type.
	ObjectType string `json:"object_type,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID FlexInt `json:"workspace_id,omitempty"`
	// Operation is the version operation code.
	Operation string `json:"operation,omitempty"`
	// Data holds version context data.
	Data *CommentVersionData `json:"data,omitempty"`
	// MasterID is the master version identifier.
	MasterID FlexInt `json:"master_id,omitempty"`
	// Version is the numeric version timestamp.
	Version FlexInt `json:"version,omitempty"`
	// Deleted reports whether the version is deleted.
	Deleted bool `json:"deleted,omitempty"`
	// Traceparent is the distributed trace header.
	Traceparent string `json:"traceparent,omitempty"`
	// DateCreated is the creation timestamp.
	DateCreated FlexInt `json:"date_created,omitempty"`
	// DateUpdated is the update timestamp.
	DateUpdated FlexInt `json:"date_updated,omitempty"`
	// EventPublishTime is the publish timestamp.
	EventPublishTime FlexInt `json:"event_publish_time,omitempty"`
}
```

CommentVersion holds version metadata optionally returned on comment creation.

**Campos:**

- `ObjectID` (`StringID`) — tag ``json:"object_id,omitempty"``: ObjectID is the versioned object identifier.
- `ObjectType` (`string`) — tag ``json:"object_type,omitempty"``: ObjectType is the versioned object type.
- `WorkspaceID` (`FlexInt`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the Workspace identifier.
- `Operation` (`string`) — tag ``json:"operation,omitempty"``: Operation is the version operation code.
- `Data` (`*CommentVersionData`) — tag ``json:"data,omitempty"``: Data holds version context data.
- `MasterID` (`FlexInt`) — tag ``json:"master_id,omitempty"``: MasterID is the master version identifier.
- `Version` (`FlexInt`) — tag ``json:"version,omitempty"``: Version is the numeric version timestamp.
- `Deleted` (`bool`) — tag ``json:"deleted,omitempty"``: Deleted reports whether the version is deleted.
- `Traceparent` (`string`) — tag ``json:"traceparent,omitempty"``: Traceparent is the distributed trace header.
- `DateCreated` (`FlexInt`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp.
- `DateUpdated` (`FlexInt`) — tag ``json:"date_updated,omitempty"``: DateUpdated is the update timestamp.
- `EventPublishTime` (`FlexInt`) — tag ``json:"event_publish_time,omitempty"``: EventPublishTime is the publish timestamp.

#### `type CommentVersionAuditContext` (struct)

```go
type CommentVersionAuditContext struct {
	// UserID is the numeric user ID.
	UserID FlexInt `json:"userid,omitempty"`
	// CurrentTime is the server timestamp.
	CurrentTime FlexInt `json:"current_time,omitempty"`
	// Route is the originating API route.
	Route string `json:"route,omitempty"`
}
```

CommentVersionAuditContext holds audit timestamps inside [CommentVersionContext].

**Campos:**

- `UserID` (`FlexInt`) — tag ``json:"userid,omitempty"``: UserID is the numeric user ID.
- `CurrentTime` (`FlexInt`) — tag ``json:"current_time,omitempty"``: CurrentTime is the server timestamp.
- `Route` (`string`) — tag ``json:"route,omitempty"``: Route is the originating API route.

#### `type CommentVersionChange` (struct)

```go
type CommentVersionChange struct {
	// Field is the modified field name.
	Field string `json:"field,omitempty"`
	// Before is the prior value as string.
	Before string `json:"before,omitempty"`
	// After is the new value as string.
	After string `json:"after,omitempty"`
}
```

CommentVersionChange describes one field change inside [CommentVersionData].

**Campos:**

- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the modified field name.
- `Before` (`string`) — tag ``json:"before,omitempty"``: Before is the prior value as string.
- `After` (`string`) — tag ``json:"after,omitempty"``: After is the new value as string.

#### `type CommentVersionContext` (struct)

```go
type CommentVersionContext struct {
	// RootParentType is the root parent hierarchy type code.
	RootParentType FlexInt `json:"root_parent_type,omitempty"`
	// IsChat reports whether the comment belongs to a chat view.
	IsChat bool `json:"is_chat,omitempty"`
	// AuditContext holds audit context metadata.
	AuditContext *CommentVersionAuditContext `json:"audit_context,omitempty"`
	// OriginatingService names the ClickUp service that created the comment.
	OriginatingService string `json:"originating_service,omitempty"`
}
```

CommentVersionContext holds context flags inside [CommentVersionData].

**Campos:**

- `RootParentType` (`FlexInt`) — tag ``json:"root_parent_type,omitempty"``: RootParentType is the root parent hierarchy type code.
- `IsChat` (`bool`) — tag ``json:"is_chat,omitempty"``: IsChat reports whether the comment belongs to a chat view.
- `AuditContext` (`*CommentVersionAuditContext`) — tag ``json:"audit_context,omitempty"``: AuditContext holds audit context metadata.
- `OriginatingService` (`string`) — tag ``json:"originating_service,omitempty"``: OriginatingService names the ClickUp service that created the comment.

#### `type CommentVersionData` (struct)

```go
type CommentVersionData struct {
	// Context holds comment context metadata.
	Context *CommentVersionContext `json:"context,omitempty"`
	// Relationships lists related entity IDs.
	Relationships []StringID `json:"relationships,omitempty"`
	// Changes lists field changes.
	Changes []CommentVersionChange `json:"changes,omitempty"`
}
```

CommentVersionData holds context metadata inside [CommentVersion].

**Campos:**

- `Context` (`*CommentVersionContext`) — tag ``json:"context,omitempty"``: Context holds comment context metadata.
- `Relationships` (`[]StringID`) — tag ``json:"relationships,omitempty"``: Relationships lists related entity IDs.
- `Changes` (`[]CommentVersionChange`) — tag ``json:"changes,omitempty"``: Changes lists field changes.

#### `type CommentsCreateChatViewCommentRequest` (struct)

```go
type CommentsCreateChatViewCommentRequest struct {
	// CommentText is the comment_text field.
	CommentText string `json:"comment_text,omitempty"`
	// NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the view a...
	NotifyAll bool `json:"notify_all,omitempty"`
}
```

CommentsCreateChatViewCommentRequest represents a ClickUp API Comments object.

**Campos:**

- `CommentText` (`string`) — tag ``json:"comment_text,omitempty"``: CommentText is the comment_text field.
- `NotifyAll` (`bool`) — tag ``json:"notify_all,omitempty"``: NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the view a...

#### `type CommentsCreateListCommentRequest` (struct)

```go
type CommentsCreateListCommentRequest struct {
	// CommentText is the comment_text field.
	CommentText string `json:"comment_text,omitempty"`
	// Assignee is the assignee field.
	Assignee int64 `json:"assignee,omitempty"`
	// NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the List a...
	NotifyAll bool `json:"notify_all,omitempty"`
}
```

CommentsCreateListCommentRequest represents a ClickUp API Comments object.

**Campos:**

- `CommentText` (`string`) — tag ``json:"comment_text,omitempty"``: CommentText is the comment_text field.
- `Assignee` (`int64`) — tag ``json:"assignee,omitempty"``: Assignee is the assignee field.
- `NotifyAll` (`bool`) — tag ``json:"notify_all,omitempty"``: NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the List a...

#### `type CommentsCreateTaskCommentOptions` (struct)

```go
type CommentsCreateTaskCommentOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

CommentsCreateTaskCommentOptions holds optional query parameters for [CommentsService.CreateTaskComment].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type CommentsCreateTaskCommentRequest` (struct)

```go
type CommentsCreateTaskCommentRequest struct {
	// CommentText: The plain-text content of the comment. Provide either `comment_text` or `comment_markdown`, not both.
	CommentText *string `json:"comment_text,omitempty"`
	// CommentMarkdown: The Markdown content of the comment, converted to rich text formatting (bold, italics, lists, links, code). Provide e...
	CommentMarkdown *string `json:"comment_markdown,omitempty"`
	// Assignee is the assignee field.
	Assignee *int64 `json:"assignee,omitempty"`
	// GroupAssignee is the group_assignee field.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the task a...
	NotifyAll bool `json:"notify_all,omitempty"`
}
```

CommentsCreateTaskCommentRequest represents a ClickUp API Comments object.

**Campos:**

- `CommentText` (`*string`) — tag ``json:"comment_text,omitempty"``: CommentText: The plain-text content of the comment. Provide either `comment_text` or `comment_markdown`, not both.
- `CommentMarkdown` (`*string`) — tag ``json:"comment_markdown,omitempty"``: CommentMarkdown: The Markdown content of the comment, converted to rich text formatting (bold, italics, lists, links, code). Provide e...
- `Assignee` (`*int64`) — tag ``json:"assignee,omitempty"``: Assignee is the assignee field.
- `GroupAssignee` (`*string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee is the group_assignee field.
- `NotifyAll` (`bool`) — tag ``json:"notify_all,omitempty"``: NotifyAll: If `notify_all` is true, the creator of the comment will also be notified. Other assignees and watchers on the task a...

#### `type CommentsListChatViewCommentsOptions` (struct)

```go
type CommentsListChatViewCommentsOptions struct {
	// Start sets the start query parameter.
	Start *int64
	// StartID sets the start_id query parameter.
	StartID string
}
```

CommentsListChatViewCommentsOptions holds optional query parameters for [CommentsService.ListChatViewComments].

**Campos:**

- `Start` (`*int64`): Start sets the start query parameter.
- `StartID` (`string`): StartID sets the start_id query parameter.

#### `type CommentsListListCommentsOptions` (struct)

```go
type CommentsListListCommentsOptions struct {
	// Start sets the start query parameter.
	Start *int64
	// StartID sets the start_id query parameter.
	StartID string
}
```

CommentsListListCommentsOptions holds optional query parameters for [CommentsService.ListListComments].

**Campos:**

- `Start` (`*int64`): Start sets the start query parameter.
- `StartID` (`string`): StartID sets the start_id query parameter.

#### `type CommentsListTaskCommentsOptions` (struct)

```go
type CommentsListTaskCommentsOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// Start sets the start query parameter.
	Start *int64
	// StartID sets the start_id query parameter.
	StartID string
}
```

CommentsListTaskCommentsOptions holds optional query parameters for [CommentsService.ListTaskComments].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
- `Start` (`*int64`): Start sets the start query parameter.
- `StartID` (`string`): StartID sets the start_id query parameter.

#### `type CommentsResponse` (struct)

```go
type CommentsResponse struct {
	// Comments lists comments or threaded replies.
	Comments []Comment `json:"comments,omitempty"`
}
```

CommentsResponse is the envelope returned by comment and reply listing
endpoints.

**Campos:**

- `Comments` (`[]Comment`) — tag ``json:"comments,omitempty"``: Comments lists comments or threaded replies.

#### `type CommentsService` (struct)

```go
type CommentsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

CommentsService provides operations for ClickUp Comments endpoints.

**Métodos:**

```go
func (s *CommentsService) AllChatViewComments(ctx context.Context, viewID string, opts *CommentsListChatViewCommentsOptions) iter.Seq2[Comment, error]
```

- **Parâmetros:** `ctx context.Context`, `viewID string`, `opts *CommentsListChatViewCommentsOptions`
- **Retornos:** `iter.Seq2[Comment, error]`

AllChatViewComments returns an [iter.Seq2] iterator over all comments on
viewID using ClickUp's dual (start, start_id) cursor pagination.

```go
func (s *CommentsService) AllTaskComments(ctx context.Context, taskID string, opts *CommentsListTaskCommentsOptions) iter.Seq2[Comment, error]
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `opts *CommentsListTaskCommentsOptions`
- **Retornos:** `iter.Seq2[Comment, error]`

AllTaskComments returns an [iter.Seq2] iterator over all comments on taskID
using ClickUp's dual (start, start_id) cursor pagination.

```go
func (s *CommentsService) CreateChatViewComment(ctx context.Context, viewID string, req CommentsCreateChatViewCommentRequest) (CreateCommentResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `viewID string`, `req CommentsCreateChatViewCommentRequest`
- **Retornos:** `CreateCommentResponse`, `*Response`, `error`

CreateChatViewComment calls POST /v2/view/{view_id}/comment (Create Chat View Comment).
Warning: sends a message or notification to people; never retried automatically.

```go
func (s *CommentsService) CreateListComment(ctx context.Context, listID string, req CommentsCreateListCommentRequest) (CreateCommentResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `req CommentsCreateListCommentRequest`
- **Retornos:** `CreateCommentResponse`, `*Response`, `error`

CreateListComment calls POST /v2/list/{list_id}/comment (Create List Comment).
Warning: sends a message or notification to people; never retried automatically.

```go
func (s *CommentsService) CreateReply(ctx context.Context, commentID string, req CreateCommentRequest) (CreateCommentResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `req CreateCommentRequest`
- **Retornos:** `CreateCommentResponse`, `*Response`, `error`

CreateReply calls POST /v2/comment/{comment_id}/reply (Create Threaded Comment).
Warning: sends a message or notification to people; never retried automatically.

```go
func (s *CommentsService) CreateTaskComment(ctx context.Context, taskID string, req CommentsCreateTaskCommentRequest, opts *CommentsCreateTaskCommentOptions) (CreateCommentResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `req CommentsCreateTaskCommentRequest`, `opts *CommentsCreateTaskCommentOptions`
- **Retornos:** `CreateCommentResponse`, `*Response`, `error`

CreateTaskComment calls POST /v2/task/{task_id}/comment (Create Task Comment).
Warning: sends a message or notification to people; never retried automatically.

```go
func (s *CommentsService) Delete(ctx context.Context, commentID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/comment/{comment_id} (Delete Comment).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *CommentsService) ListChatViewComments(ctx context.Context, viewID string, opts *CommentsListChatViewCommentsOptions) (CommentsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `viewID string`, `opts *CommentsListChatViewCommentsOptions`
- **Retornos:** `CommentsResponse`, `*Response`, `error`

ListChatViewComments calls GET /v2/view/{view_id}/comment (Get Chat View Comments).

```go
func (s *CommentsService) ListListComments(ctx context.Context, listID string, opts *CommentsListListCommentsOptions) (CommentsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `opts *CommentsListListCommentsOptions`
- **Retornos:** `CommentsResponse`, `*Response`, `error`

ListListComments calls GET /v2/list/{list_id}/comment (Get List Comments).

```go
func (s *CommentsService) ListReplies(ctx context.Context, commentID string) (CommentsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`
- **Retornos:** `CommentsResponse`, `*Response`, `error`

ListReplies calls GET /v2/comment/{comment_id}/reply (Get Threaded Comments).

```go
func (s *CommentsService) ListTaskComments(ctx context.Context, taskID string, opts *CommentsListTaskCommentsOptions) (CommentsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `opts *CommentsListTaskCommentsOptions`
- **Retornos:** `CommentsResponse`, `*Response`, `error`

ListTaskComments calls GET /v2/task/{task_id}/comment (Get Task Comments).

```go
func (s *CommentsService) Update(ctx context.Context, commentID string, req CommentsUpdateRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `req CommentsUpdateRequest`
- **Retornos:** `*Response`, `error`

Update calls PUT /v2/comment/{comment_id} (Update Comment).

#### `type CommentsUpdateRequest` (struct)

```go
type CommentsUpdateRequest struct {
	// CommentText is the comment_text field.
	CommentText string `json:"comment_text,omitempty"`
	// Assignee is the assignee field.
	Assignee int64 `json:"assignee,omitempty"`
	// GroupAssignee is the group_assignee field.
	GroupAssignee *int64 `json:"group_assignee,omitempty"`
	// Resolved is the resolved field.
	Resolved bool `json:"resolved,omitempty"`
}
```

CommentsUpdateRequest represents a ClickUp API Comments object.

**Campos:**

- `CommentText` (`string`) — tag ``json:"comment_text,omitempty"``: CommentText is the comment_text field.
- `Assignee` (`int64`) — tag ``json:"assignee,omitempty"``: Assignee is the assignee field.
- `GroupAssignee` (`*int64`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee is the group_assignee field.
- `Resolved` (`bool`) — tag ``json:"resolved,omitempty"``: Resolved is the resolved field.

#### `type CreateCommentRequest` (struct)

```go
type CreateCommentRequest struct {
	// CommentText is the plain-text content of the comment reply.
	CommentText *string `json:"comment_text,omitempty"`
	// CommentMarkdown is the Markdown content of the comment reply.
	CommentMarkdown *string `json:"comment_markdown,omitempty"`
	// Assignee is the optional user ID assigned to the comment.
	Assignee *int64 `json:"assignee,omitempty"`
	// GroupAssignee is the optional user group ID assigned to the comment.
	GroupAssignee *string `json:"group_assignee,omitempty"`
	// NotifyAll notifies all assignees and watchers when true.
	NotifyAll *bool `json:"notify_all,omitempty"`
}
```

CreateCommentRequest is the typed request payload for
[CommentsService.CreateReply].

**Campos:**

- `CommentText` (`*string`) — tag ``json:"comment_text,omitempty"``: CommentText is the plain-text content of the comment reply.
- `CommentMarkdown` (`*string`) — tag ``json:"comment_markdown,omitempty"``: CommentMarkdown is the Markdown content of the comment reply.
- `Assignee` (`*int64`) — tag ``json:"assignee,omitempty"``: Assignee is the optional user ID assigned to the comment.
- `GroupAssignee` (`*string`) — tag ``json:"group_assignee,omitempty"``: GroupAssignee is the optional user group ID assigned to the comment.
- `NotifyAll` (`*bool`) — tag ``json:"notify_all,omitempty"``: NotifyAll notifies all assignees and watchers when true.

#### `type CreateCommentResponse` (struct)

```go
type CreateCommentResponse struct {
	// ID is the created comment identifier.
	ID StringID `json:"id,omitempty"`
	// HistID is the history event identifier associated with the comment.
	HistID StringID `json:"hist_id,omitempty"`
	// Date is the creation timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// Version holds optional comment version metadata when returned by ClickUp.
	Version *CommentVersion `json:"version,omitempty"`
}
```

CreateCommentResponse is the envelope returned when creating a comment or
threaded reply.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the created comment identifier.
- `HistID` (`StringID`) — tag ``json:"hist_id,omitempty"``: HistID is the history event identifier associated with the comment.
- `Date` (`EpochMillis`) — tag ``json:"date,omitempty"``: Date is the creation timestamp in milliseconds.
- `Version` (`*CommentVersion`) — tag ``json:"version,omitempty"``: Version holds optional comment version metadata when returned by ClickUp.

#### `type CursorPage` (struct)

```go
type CursorPage[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"data"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"next_cursor,omitempty"`
}
```

CursorPage holds a single page of items returned by a ClickUp API v3
cursor-paginated list endpoint.

**Campos:**

- `Items` (`[]T`) — tag ``json:"data"``: Items contains the resources returned in this page.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque cursor to request the next page, or empty when no

#### `type CustomField` (struct)

```go
type CustomField struct {
	// ID is the Custom Field UUID.
	ID StringID `json:"id,omitempty"`
	// Name is the Custom Field display name.
	Name string `json:"name,omitempty"`
	// Type is the Custom Field type (for example, "drop_down", "text", "date", "currency").
	Type string `json:"type,omitempty"`
	// TypeConfig holds the field's type-specific configuration.
	TypeConfig TypeConfig `json:"type_config,omitzero"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// HideFromGuests reports whether the field is hidden from guests.
	HideFromGuests bool `json:"hide_from_guests,omitempty"`
	// Value holds the dynamic field value with typed accessors (Text, Number,
	// Bool, Time, Options, Users, Location).
	Value CustomFieldValue `json:"value,omitzero"`
	// ValueRichtext holds optional rich text representation of a text value.
	ValueRichtext string `json:"value_richtext,omitempty"`
	// ValueMarkdown holds optional Markdown representation of a text value.
	ValueMarkdown string `json:"value_markdown,omitempty"`
	// AppliedObjects lists custom task types where this field is applied.
	AppliedObjects []AppliedObject `json:"applied_objects,omitempty"`
	// Required reports whether the field is marked required on tasks.
	Required bool `json:"required,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomField represents a ClickUp Custom Field definition and optional value
on a [Task].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Custom Field UUID.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Custom Field display name.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the Custom Field type (for example, "drop_down", "text", "date", "currency").
- `TypeConfig` (`TypeConfig`) — tag ``json:"type_config,omitzero"``: TypeConfig holds the field's type-specific configuration.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `HideFromGuests` (`bool`) — tag ``json:"hide_from_guests,omitempty"``: HideFromGuests reports whether the field is hidden from guests.
- `Value` (`CustomFieldValue`) — tag ``json:"value,omitzero"``: Value holds the dynamic field value with typed accessors (Text, Number,
- `ValueRichtext` (`string`) — tag ``json:"value_richtext,omitempty"``: ValueRichtext holds optional rich text representation of a text value.
- `ValueMarkdown` (`string`) — tag ``json:"value_markdown,omitempty"``: ValueMarkdown holds optional Markdown representation of a text value.
- `AppliedObjects` (`[]AppliedObject`) — tag ``json:"applied_objects,omitempty"``: AppliedObjects lists custom task types where this field is applied.
- `Required` (`bool`) — tag ``json:"required,omitempty"``: Required reports whether the field is marked required on tasks.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v CustomField) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CustomField, re-emitting any preserved Extra fields.

```go
func (v *CustomField) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CustomField, capturing unknown fields in Extra.

#### `type CustomFieldFilter` (struct)

```go
type CustomFieldFilter struct {
	// FieldID is the UUID of the custom field to filter on.
	FieldID string `json:"field_id"`
	// Operator is the comparison operator (for example, "=", "!=", "<", ">",
	// "IS SET", "IS NOT SET", "ANY", "ALL").
	Operator string `json:"operator"`
	// Value is the optional comparison value for the operator.
	Value any `json:"value,omitempty"`
}
```

CustomFieldFilter represents a single custom field filter object serialized
as JSON in the custom_fields query parameter of ClickUp task queries.

**Campos:**

- `FieldID` (`string`) — tag ``json:"field_id"``: FieldID is the UUID of the custom field to filter on.
- `Operator` (`string`) — tag ``json:"operator"``: Operator is the comparison operator (for example, "=", "!=", "<", ">",
- `Value` (`any`) — tag ``json:"value,omitempty"``: Value is the optional comparison value for the operator.

#### `type CustomFieldLocation` (struct)

```go
type CustomFieldLocation struct {
	// Lat is the latitude coordinate.
	Lat float64 `json:"lat"`
	// Lng is the longitude coordinate.
	Lng float64 `json:"lng"`
}
```

CustomFieldLocation represents geographic coordinates for a ClickUp Location
Custom Field value.

**Campos:**

- `Lat` (`float64`) — tag ``json:"lat"``: Lat is the latitude coordinate.
- `Lng` (`float64`) — tag ``json:"lng"``: Lng is the longitude coordinate.

#### `type CustomFieldLocationValue` (struct)

```go
type CustomFieldLocationValue struct {
	// Location holds the latitude and longitude coordinates.
	Location CustomFieldLocation `json:"location"`
	// FormattedAddress is the human-readable street address.
	FormattedAddress string `json:"formatted_address"`
}
```

CustomFieldLocationValue represents the typed payload for reading or setting
a ClickUp Location Custom Field value.

**Campos:**

- `Location` (`CustomFieldLocation`) — tag ``json:"location"``: Location holds the latitude and longitude coordinates.
- `FormattedAddress` (`string`) — tag ``json:"formatted_address"``: FormattedAddress is the human-readable street address.

#### `type CustomFieldValue` (struct)

```go
type CustomFieldValue struct {
	// Raw preserves the original JSON value returned by ClickUp.
	// Free-form per custom field type; see https://developer.clickup.com/docs/customfields.
	Raw json.RawMessage
}
```

CustomFieldValue holds the dynamic JSON value of a ClickUp Custom Field,
whose wire shape depends on the field type (text, number, date, dropdown,
labels, users, location, checkbox, etc.). It preserves the raw JSON and
exposes typed accessor methods.

See https://developer.clickup.com/docs/customfields for field value shapes.

**Campos:**

- `Raw` (`json.RawMessage`): Raw preserves the original JSON value returned by ClickUp.

**Métodos:**

```go
func (v CustomFieldValue) Bool() (bool, bool)
```

- **Retornos:** `bool`, `bool`

Bool decodes a checkbox custom field value, accepting JSON booleans or
"true"/"false" strings.

```go
func (v CustomFieldValue) IsNull() bool
```

- **Retornos:** `bool`

IsNull reports whether v is unset or JSON null.

```go
func (v CustomFieldValue) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether v is unset or JSON null, allowing `json:",omitzero"`
to omit absent custom field values instead of emitting JSON null.

```go
func (v CustomFieldValue) Location() (CustomFieldLocationValue, bool)
```

- **Retornos:** `CustomFieldLocationValue`, `bool`

Location decodes a location custom field value into [CustomFieldLocationValue].

```go
func (v CustomFieldValue) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON writes the raw JSON value, or null when unset.

```go
func (v CustomFieldValue) Number() (float64, bool)
```

- **Retornos:** `float64`, `bool`

Number decodes a numeric custom field value (number, currency, percentage,
rating, automatic_progress), accepting both JSON numbers and numeric strings.

```go
func (v CustomFieldValue) Options() ([]string, bool)
```

- **Retornos:** `[]string`, `bool`

Options decodes dropdown or label custom field values into a slice of option
identifiers (UUIDs or orderindices as strings).

```go
func (v CustomFieldValue) Text() (string, bool)
```

- **Retornos:** `string`, `bool`

Text decodes a string custom field value (short_text, text, url, email,
phone, formula, etc.).

```go
func (v CustomFieldValue) Time() (time.Time, bool)
```

- **Retornos:** `time.Time`, `bool`

Time decodes a date custom field value (Unix epoch milliseconds as string or
number) into a UTC [time.Time].

```go
func (v *CustomFieldValue) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON stores a copy of data (including JSON null) in v.Raw.

```go
func (v CustomFieldValue) Users() ([]User, bool)
```

- **Retornos:** `[]User`, `bool`

Users decodes a people/users custom field value into a slice of [User].

#### `type CustomFieldsListForFolderOptions` (struct)

```go
type CustomFieldsListForFolderOptions struct {
	// IncludeAppliedObjects sets the include_applied_objects query parameter.
	IncludeAppliedObjects *bool
}
```

CustomFieldsListForFolderOptions holds optional query parameters for [CustomFieldsService.ListForFolder].

**Campos:**

- `IncludeAppliedObjects` (`*bool`): IncludeAppliedObjects sets the include_applied_objects query parameter.

#### `type CustomFieldsListForListOptions` (struct)

```go
type CustomFieldsListForListOptions struct {
	// IncludeAppliedObjects sets the include_applied_objects query parameter.
	IncludeAppliedObjects *bool
}
```

CustomFieldsListForListOptions holds optional query parameters for [CustomFieldsService.ListForList].

**Campos:**

- `IncludeAppliedObjects` (`*bool`): IncludeAppliedObjects sets the include_applied_objects query parameter.

#### `type CustomFieldsListForSpaceOptions` (struct)

```go
type CustomFieldsListForSpaceOptions struct {
	// IncludeAppliedObjects sets the include_applied_objects query parameter.
	IncludeAppliedObjects *bool
}
```

CustomFieldsListForSpaceOptions holds optional query parameters for [CustomFieldsService.ListForSpace].

**Campos:**

- `IncludeAppliedObjects` (`*bool`): IncludeAppliedObjects sets the include_applied_objects query parameter.

#### `type CustomFieldsListForWorkspaceOptions` (struct)

```go
type CustomFieldsListForWorkspaceOptions struct {
	// IncludeAppliedObjects sets the include_applied_objects query parameter.
	IncludeAppliedObjects *bool
}
```

CustomFieldsListForWorkspaceOptions holds optional query parameters for [CustomFieldsService.ListForWorkspace].

**Campos:**

- `IncludeAppliedObjects` (`*bool`): IncludeAppliedObjects sets the include_applied_objects query parameter.

#### `type CustomFieldsListResponse` (struct)

```go
type CustomFieldsListResponse struct {
	// Fields lists accessible Custom Fields.
	Fields []CustomField `json:"fields,omitempty"`
}
```

CustomFieldsListResponse is the envelope returned by Custom Field listing
endpoints at List, Folder, Space, and Workspace levels.

**Campos:**

- `Fields` (`[]CustomField`) — tag ``json:"fields,omitempty"``: Fields lists accessible Custom Fields.

#### `type CustomFieldsRemoveValueOptions` (struct)

```go
type CustomFieldsRemoveValueOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

CustomFieldsRemoveValueOptions holds optional query parameters for [CustomFieldsService.RemoveValue].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type CustomFieldsService` (struct)

```go
type CustomFieldsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

CustomFieldsService provides operations for ClickUp CustomFields endpoints.

**Métodos:**

```go
func (s *CustomFieldsService) ListForFolder(ctx context.Context, folderID string, opts *CustomFieldsListForFolderOptions) (CustomFieldsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `opts *CustomFieldsListForFolderOptions`
- **Retornos:** `CustomFieldsListResponse`, `*Response`, `error`

ListForFolder calls GET /v2/folder/{folder_id}/field (Get Folder Custom Fields).

```go
func (s *CustomFieldsService) ListForList(ctx context.Context, listID string, opts *CustomFieldsListForListOptions) (CustomFieldsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `opts *CustomFieldsListForListOptions`
- **Retornos:** `CustomFieldsListResponse`, `*Response`, `error`

ListForList calls GET /v2/list/{list_id}/field (Get List Custom Fields).

```go
func (s *CustomFieldsService) ListForSpace(ctx context.Context, spaceID string, opts *CustomFieldsListForSpaceOptions) (CustomFieldsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `opts *CustomFieldsListForSpaceOptions`
- **Retornos:** `CustomFieldsListResponse`, `*Response`, `error`

ListForSpace calls GET /v2/space/{space_id}/field (Get Space Custom Fields).

```go
func (s *CustomFieldsService) ListForWorkspace(ctx context.Context, workspaceID string, opts *CustomFieldsListForWorkspaceOptions) (CustomFieldsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *CustomFieldsListForWorkspaceOptions`
- **Retornos:** `CustomFieldsListResponse`, `*Response`, `error`

ListForWorkspace calls GET /v2/team/{team_id}/field (Get Workspace Custom Fields).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *CustomFieldsService) RemoveValue(ctx context.Context, taskID string, fieldID string, opts *CustomFieldsRemoveValueOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `fieldID string`, `opts *CustomFieldsRemoveValueOptions`
- **Retornos:** `*Response`, `error`

RemoveValue calls DELETE /v2/task/{task_id}/field/{field_id} (Remove Custom Field Value).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *CustomFieldsService) SetValue(ctx context.Context, taskID string, fieldID string, req CustomFieldsSetValueRequest, opts *CustomFieldsSetValueOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `fieldID string`, `req CustomFieldsSetValueRequest`, `opts *CustomFieldsSetValueOptions`
- **Retornos:** `*Response`, `error`

SetValue calls POST /v2/task/{task_id}/field/{field_id} (Set Custom Field Value).

#### `type CustomFieldsSetValueOptions` (struct)

```go
type CustomFieldsSetValueOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

CustomFieldsSetValueOptions holds optional query parameters for [CustomFieldsService.SetValue].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type CustomFieldsSetValueRequest` (struct)

```go
type CustomFieldsSetValueRequest struct {
	// Value is the value field.
	Value any `json:"value,omitempty"`
	// ValueOptions is the value_options field.
	ValueOptions CustomFieldsSetValueRequestValueOptions `json:"value_options,omitzero"`
}
```

CustomFieldsSetValueRequest represents a ClickUp API CustomFields object.

**Campos:**

- `Value` (`any`) — tag ``json:"value,omitempty"``: Value is the value field.
- `ValueOptions` (`CustomFieldsSetValueRequestValueOptions`) — tag ``json:"value_options,omitzero"``: ValueOptions is the value_options field.

#### `type CustomFieldsSetValueRequestValueOptions` (struct)

```go
type CustomFieldsSetValueRequestValueOptions struct {
	// Time is the time field.
	Time bool `json:"time,omitempty"`
}
```

CustomFieldsSetValueRequestValueOptions represents a ClickUp API CustomFields object.

**Campos:**

- `Time` (`bool`) — tag ``json:"time,omitempty"``: Time is the time field.

#### `type CustomRole` (struct)

```go
type CustomRole struct {
	// ID is the unique custom role identifier.
	ID StringID `json:"id,omitempty"`
	// TeamID is the Workspace identifier owning this role.
	TeamID StringID `json:"team_id,omitempty"`
	// Name is the human-readable role name.
	Name string `json:"name,omitempty"`
	// InheritedRole is the built-in ClickUp role code this role inherits from.
	InheritedRole FlexInt `json:"inherited_role,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Members lists user IDs assigned to this role.
	Members []FlexInt `json:"members,omitempty"`
	// Custom reports whether this is a custom role.
	Custom *bool `json:"custom,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomRole represents a custom Workspace role assigned to a ClickUp user.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the unique custom role identifier.
- `TeamID` (`StringID`) — tag ``json:"team_id,omitempty"``: TeamID is the Workspace identifier owning this role.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the human-readable role name.
- `InheritedRole` (`FlexInt`) — tag ``json:"inherited_role,omitempty"``: InheritedRole is the built-in ClickUp role code this role inherits from.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `Members` (`[]FlexInt`) — tag ``json:"members,omitempty"``: Members lists user IDs assigned to this role.
- `Custom` (`*bool`) — tag ``json:"custom,omitempty"``: Custom reports whether this is a custom role.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v CustomRole) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CustomRole, re-emitting any preserved Extra fields.

```go
func (v *CustomRole) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CustomRole, capturing unknown fields in Extra.

#### `type CustomRolesResponse` (struct)

```go
type CustomRolesResponse struct {
	// CustomRoles lists custom Workspace roles.
	CustomRoles []CustomRole `json:"custom_roles,omitempty"`
}
```

CustomRolesResponse is the envelope returned by
[WorkspacesService.CustomRoles].

**Campos:**

- `CustomRoles` (`[]CustomRole`) — tag ``json:"custom_roles,omitempty"``: CustomRoles lists custom Workspace roles.

#### `type CustomTaskIDOptions` (struct)

```go
type CustomTaskIDOptions struct {
	// CustomTaskIDs instructs ClickUp to interpret task_id as a custom task ID.
	CustomTaskIDs bool
	// TeamID is the Workspace ID (called team_id by the ClickUp v2 API) required
	// whenever CustomTaskIDs is true.
	TeamID string
}
```

CustomTaskIDOptions configures custom task ID resolution on ClickUp v2 task
endpoints. When CustomTaskIDs is true, TeamID (Workspace ID) is mandatory;
the SDK returns [ErrTeamIDRequired] before issuing any HTTP request if TeamID
is empty.

**Campos:**

- `CustomTaskIDs` (`bool`): CustomTaskIDs instructs ClickUp to interpret task_id as a custom task ID.
- `TeamID` (`string`): TeamID is the Workspace ID (called team_id by the ClickUp v2 API) required

#### `type Doc` (struct)

```go
type Doc struct {
	// ID is the Doc identifier.
	ID StringID `json:"id,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated is the last update timestamp in milliseconds.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// Name is the Doc title.
	Name string `json:"name,omitempty"`
	// Type is the Doc type code.
	Type FlexInt `json:"type,omitempty"`
	// Parent identifies the Doc's parent hierarchy location.
	Parent *DocParent `json:"parent,omitempty"`
	// Public reports whether the Doc is publicly shared.
	Public bool `json:"public,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Creator is the numeric user ID of the Doc creator.
	Creator FlexInt `json:"creator,omitempty"`
	// Avatar holds the Doc's icon/emoji avatar.
	Avatar *DocAvatar `json:"avatar,omitempty"`
	// Deleted reports whether the Doc is deleted.
	Deleted bool `json:"deleted,omitempty"`
	// DateDeleted is the deletion timestamp in milliseconds.
	DateDeleted EpochMillis `json:"date_deleted,omitempty"`
	// DeletedBy is the user ID that deleted the Doc.
	DeletedBy *FlexInt `json:"deleted_by,omitempty"`
	// Archived reports whether the Doc is archived.
	Archived bool `json:"archived,omitempty"`
	// ArchivedBy is the user ID that archived the Doc.
	ArchivedBy *FlexInt `json:"archived_by,omitempty"`
	// DateArchived is the archive timestamp in milliseconds.
	DateArchived EpochMillis `json:"date_archived,omitempty"`
	// PageDefaults holds default page presentation settings for the Doc.
	PageDefaults *PagePresentation `json:"page_defaults,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Doc represents a ClickUp v3 Doc.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Doc identifier.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `DateUpdated` (`EpochMillis`) — tag ``json:"date_updated,omitempty"``: DateUpdated is the last update timestamp in milliseconds.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Doc title.
- `Type` (`FlexInt`) — tag ``json:"type,omitempty"``: Type is the Doc type code.
- `Parent` (`*DocParent`) — tag ``json:"parent,omitempty"``: Parent identifies the Doc's parent hierarchy location.
- `Public` (`bool`) — tag ``json:"public,omitempty"``: Public reports whether the Doc is publicly shared.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the Workspace identifier.
- `Creator` (`FlexInt`) — tag ``json:"creator,omitempty"``: Creator is the numeric user ID of the Doc creator.
- `Avatar` (`*DocAvatar`) — tag ``json:"avatar,omitempty"``: Avatar holds the Doc's icon/emoji avatar.
- `Deleted` (`bool`) — tag ``json:"deleted,omitempty"``: Deleted reports whether the Doc is deleted.
- `DateDeleted` (`EpochMillis`) — tag ``json:"date_deleted,omitempty"``: DateDeleted is the deletion timestamp in milliseconds.
- `DeletedBy` (`*FlexInt`) — tag ``json:"deleted_by,omitempty"``: DeletedBy is the user ID that deleted the Doc.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the Doc is archived.
- `ArchivedBy` (`*FlexInt`) — tag ``json:"archived_by,omitempty"``: ArchivedBy is the user ID that archived the Doc.
- `DateArchived` (`EpochMillis`) — tag ``json:"date_archived,omitempty"``: DateArchived is the archive timestamp in milliseconds.
- `PageDefaults` (`*PagePresentation`) — tag ``json:"page_defaults,omitempty"``: PageDefaults holds default page presentation settings for the Doc.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Doc) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Doc, re-emitting any preserved Extra fields.

```go
func (v *Doc) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Doc, capturing unknown fields in Extra.

#### `type DocAvatar` (struct)

```go
type DocAvatar struct {
	// Color is the avatar hex color.
	Color string `json:"color,omitempty"`
	// Value is the icon or emoji value.
	Value string `json:"value,omitempty"`
	// Source is the avatar source type.
	Source string `json:"source,omitempty"`
}
```

DocAvatar represents the icon or emoji avatar of a ClickUp v3 [Doc] or [Page].

**Campos:**

- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the avatar hex color.
- `Value` (`string`) — tag ``json:"value,omitempty"``: Value is the icon or emoji value.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source is the avatar source type.

#### `type DocParent` (struct)

```go
type DocParent struct {
	// ID is the parent object identifier.
	ID StringID `json:"id,omitempty"`
	// Type is the parent object type code (4=Space, 5=Folder, 6=List, 7=Everything, 12=Workspace).
	Type FlexInt `json:"type,omitempty"`
}
```

DocParent identifies the parent location of a ClickUp v3 [Doc].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the parent object identifier.
- `Type` (`FlexInt`) — tag ``json:"type,omitempty"``: Type is the parent object type code (4=Space, 5=Folder, 6=List, 7=Everything, 12=Workspace).

#### `type DocsCreatePageRequest` (struct)

```go
type DocsCreatePageRequest struct {
	// ParentPageID: The ID of the parent page (none if this will be a root page in the Doc).
	ParentPageID *StringID `json:"parent_page_id,omitempty"`
	// Name: The name of the new page.
	Name *string `json:"name,omitempty"`
	// SubTitle: The subtitle shown under the new page name.
	SubTitle *string `json:"sub_title,omitempty"`
	// Content: The content of the new page.
	Content *string `json:"content,omitempty"`
	// ContentFormat: The format the page content is in: `text/md` for Markdown or `text/plain` for plain text.
	ContentFormat *string `json:"content_format,omitempty"`
}
```

DocsCreatePageRequest represents a ClickUp API Docs object.

**Campos:**

- `ParentPageID` (`*StringID`) — tag ``json:"parent_page_id,omitempty"``: ParentPageID: The ID of the parent page (none if this will be a root page in the Doc).
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name: The name of the new page.
- `SubTitle` (`*string`) — tag ``json:"sub_title,omitempty"``: SubTitle: The subtitle shown under the new page name.
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content: The content of the new page.
- `ContentFormat` (`*string`) — tag ``json:"content_format,omitempty"``: ContentFormat: The format the page content is in: `text/md` for Markdown or `text/plain` for plain text.

#### `type DocsCreateRequest` (struct)

```go
type DocsCreateRequest struct {
	// Name: The name of the new Doc.
	Name *string `json:"name,omitempty"`
	// Parent: The parent of the new Doc in the hierarchy. Defaults to the Workspace Everything view.
	Parent DocsCreateRequestParent `json:"parent,omitzero"`
	// CreatePage: Whether to create an empty first page along with the Doc. When false the Doc starts with no pages.
	CreatePage *bool `json:"create_page,omitempty"`
	// ShareWithTeam: Whether to grant every member of the Workspace access to the new Doc.
	ShareWithTeam *bool `json:"share_with_team,omitempty"`
	// Type: The kind of Doc to create: `STANDARD`, `WIKI` or `MEETING_NOTES`. The numeric code is also accepted.
	Type *string `json:"type,omitempty"`
	// SidebarView: Whether the Doc is pinned into the sidebar under its parent. Only valid for parents that render a sidebar entry.
	SidebarView *bool `json:"sidebar_view,omitempty"`
	// Visibility: The visibility of the new Doc: `PUBLIC`, `PRIVATE`, `PERSONAL` or `HIDDEN`. Defaults to `PUBLIC`.
	Visibility *string `json:"visibility,omitempty"`
}
```

DocsCreateRequest represents a ClickUp API Docs object.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name: The name of the new Doc.
- `Parent` (`DocsCreateRequestParent`) — tag ``json:"parent,omitzero"``: Parent: The parent of the new Doc in the hierarchy. Defaults to the Workspace Everything view.
- `CreatePage` (`*bool`) — tag ``json:"create_page,omitempty"``: CreatePage: Whether to create an empty first page along with the Doc. When false the Doc starts with no pages.
- `ShareWithTeam` (`*bool`) — tag ``json:"share_with_team,omitempty"``: ShareWithTeam: Whether to grant every member of the Workspace access to the new Doc.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type: The kind of Doc to create: `STANDARD`, `WIKI` or `MEETING_NOTES`. The numeric code is also accepted.
- `SidebarView` (`*bool`) — tag ``json:"sidebar_view,omitempty"``: SidebarView: Whether the Doc is pinned into the sidebar under its parent. Only valid for parents that render a sidebar entry.
- `Visibility` (`*string`) — tag ``json:"visibility,omitempty"``: Visibility: The visibility of the new Doc: `PUBLIC`, `PRIVATE`, `PERSONAL` or `HIDDEN`. Defaults to `PUBLIC`.

#### `type DocsCreateRequestParent` (struct)

```go
type DocsCreateRequestParent struct {
	// ID: The ID of the parent object. Its format follows the parent `type`.
	ID StringID `json:"id,omitempty"`
	// Type: The type of the parent object the `id` refers to: `TASK`, `SPACE`, `FOLDER`, `LIST`, `EVERYTHING` for the Workspace E...
	Type string `json:"type,omitempty"`
}
```

DocsCreateRequestParent represents a ClickUp API Docs object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: The ID of the parent object. Its format follows the parent `type`.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of the parent object the `id` refers to: `TASK`, `SPACE`, `FOLDER`, `LIST`, `EVERYTHING` for the Workspace E...

#### `type DocsGetPageOptions` (struct)

```go
type DocsGetPageOptions struct {
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}
```

DocsGetPageOptions holds optional query parameters for [DocsService.GetPage].

**Campos:**

- `ContentFormat` (`string`): ContentFormat sets the content_format query parameter.

#### `type DocsListPagesOptions` (struct)

```go
type DocsListPagesOptions struct {
	// MaxPageDepth sets the max_page_depth query parameter.
	MaxPageDepth *int64
	// ContentFormat sets the content_format query parameter.
	ContentFormat string
}
```

DocsListPagesOptions holds optional query parameters for [DocsService.ListPages].

**Campos:**

- `MaxPageDepth` (`*int64`): MaxPageDepth sets the max_page_depth query parameter.
- `ContentFormat` (`string`): ContentFormat sets the content_format query parameter.

#### `type DocsPageListingOptions` (struct)

```go
type DocsPageListingOptions struct {
	// MaxPageDepth sets the max_page_depth query parameter.
	MaxPageDepth *int64
	// TargetPageID sets the target_page_id query parameter.
	TargetPageID string
}
```

DocsPageListingOptions holds optional query parameters for [DocsService.PageListing].

**Campos:**

- `MaxPageDepth` (`*int64`): MaxPageDepth sets the max_page_depth query parameter.
- `TargetPageID` (`string`): TargetPageID sets the target_page_id query parameter.

#### `type DocsSearchOptions` (struct)

```go
type DocsSearchOptions struct {
	// ID sets the id query parameter.
	ID string
	// Creator sets the creator query parameter.
	Creator *float64
	// Deleted sets the deleted query parameter.
	Deleted *bool
	// Archived sets the archived query parameter.
	Archived *bool
	// ParentID sets the parent_id query parameter.
	ParentID string
	// ParentType sets the parent_type query parameter.
	ParentType string
	// PageID sets the page_id query parameter.
	PageID string
	// Limit sets the limit query parameter.
	Limit *float64
	// Cursor sets the cursor query parameter.
	Cursor string
	// NextCursor sets the next_cursor query parameter.
	NextCursor string
	// CreatedBefore sets the created_before query parameter.
	CreatedBefore *float64
	// CreatedAfter sets the created_after query parameter.
	CreatedAfter *float64
}
```

DocsSearchOptions holds optional query parameters for [DocsService.Search].

**Campos:**

- `ID` (`string`): ID sets the id query parameter.
- `Creator` (`*float64`): Creator sets the creator query parameter.
- `Deleted` (`*bool`): Deleted sets the deleted query parameter.
- `Archived` (`*bool`): Archived sets the archived query parameter.
- `ParentID` (`string`): ParentID sets the parent_id query parameter.
- `ParentType` (`string`): ParentType sets the parent_type query parameter.
- `PageID` (`string`): PageID sets the page_id query parameter.
- `Limit` (`*float64`): Limit sets the limit query parameter.
- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `NextCursor` (`string`): NextCursor sets the next_cursor query parameter.
- `CreatedBefore` (`*float64`): CreatedBefore sets the created_before query parameter.
- `CreatedAfter` (`*float64`): CreatedAfter sets the created_after query parameter.

#### `type DocsSearchResponse` (struct)

```go
type DocsSearchResponse struct {
	// Docs lists matching ClickUp v3 Docs.
	Docs []Doc `json:"docs,omitempty"`
	// NextCursor is the opaque cursor for the next page, or empty when done.
	NextCursor string `json:"next_cursor,omitempty"`
}
```

DocsSearchResponse is the cursor-paginated envelope returned by
[DocsService.Search].

**Campos:**

- `Docs` (`[]Doc`) — tag ``json:"docs,omitempty"``: Docs lists matching ClickUp v3 Docs.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque cursor for the next page, or empty when done.

#### `type DocsService` (struct)

```go
type DocsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

DocsService provides operations for ClickUp Docs endpoints.

**Métodos:**

```go
func (s *DocsService) All(ctx context.Context, workspaceID string, opts *DocsSearchOptions) iter.Seq2[Doc, error]
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *DocsSearchOptions`
- **Retornos:** `iter.Seq2[Doc, error]`

All returns an [iter.Seq2] iterator over all Docs matching opts in
workspaceID, following ClickUp API v3 next_cursor tokens.

```go
func (s *DocsService) Create(ctx context.Context, workspaceID string, req DocsCreateRequest) (Doc, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req DocsCreateRequest`
- **Retornos:** `Doc`, `*Response`, `error`

Create calls POST /api/v3/workspaces/{workspace_id}/docs (Create a Doc).

```go
func (s *DocsService) CreatePage(ctx context.Context, workspaceID string, docID string, req DocsCreatePageRequest) (Page, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `docID string`, `req DocsCreatePageRequest`
- **Retornos:** `Page`, `*Response`, `error`

CreatePage calls POST /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages (Create a page).

```go
func (s *DocsService) DeletePage(ctx context.Context, workspaceID string, docID string, pageID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `docID string`, `pageID string`
- **Retornos:** `*Response`, `error`

DeletePage calls DELETE /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id} (Delete a Page).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *DocsService) Get(ctx context.Context, workspaceID string, docID string) (Doc, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `docID string`
- **Retornos:** `Doc`, `*Response`, `error`

Get calls GET /api/v3/workspaces/{workspace_id}/docs/{doc_id} (Retrieve a Doc).

```go
func (s *DocsService) GetPage(ctx context.Context, workspaceID string, docID string, pageID string, opts *DocsGetPageOptions) (Page, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `docID string`, `pageID string`, `opts *DocsGetPageOptions`
- **Retornos:** `Page`, `*Response`, `error`

GetPage calls GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id} (Retrieve a page).

```go
func (s *DocsService) ListPages(ctx context.Context, workspaceID string, docID string, opts *DocsListPagesOptions) ([]Page, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `docID string`, `opts *DocsListPagesOptions`
- **Retornos:** `[]Page`, `*Response`, `error`

ListPages calls GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages (Retrieve the pages of a Doc).

```go
func (s *DocsService) PageListing(ctx context.Context, workspaceID string, docID string, opts *DocsPageListingOptions) ([]PageListingItem, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `docID string`, `opts *DocsPageListingOptions`
- **Retornos:** `[]PageListingItem`, `*Response`, `error`

PageListing calls GET /api/v3/workspaces/{workspace_id}/docs/{doc_id}/page_listing (Retrieve the page listing of a Doc).

```go
func (s *DocsService) Search(ctx context.Context, workspaceID string, opts *DocsSearchOptions) (DocsSearchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *DocsSearchOptions`
- **Retornos:** `DocsSearchResponse`, `*Response`, `error`

Search calls GET /api/v3/workspaces/{workspace_id}/docs (Retrieve Docs).

```go
func (s *DocsService) UpdatePage(ctx context.Context, workspaceID string, docID string, pageID string, req DocsUpdatePageRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `docID string`, `pageID string`, `req DocsUpdatePageRequest`
- **Retornos:** `*Response`, `error`

UpdatePage calls PUT /api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id} (Edit a page).

#### `type DocsUpdatePageRequest` (struct)

```go
type DocsUpdatePageRequest struct {
	// Name: The updated name of the page. A new name longer than 1024 characters is rejected; resending the current name is alway...
	Name *string `json:"name,omitempty"`
	// SubTitle: The updated subtitle shown under the page name. A new subtitle longer than 1024 characters is rejected; resending the...
	SubTitle *string `json:"sub_title,omitempty"`
	// Content: The updated content of the page.
	Content *string `json:"content,omitempty"`
	// Archived: Whether the Page is archived. Sending false un-archives it.
	Archived *bool `json:"archived,omitempty"`
	// ParentPageID: Move the page under this parent page within the same doc. Use null to move to the doc root.
	ParentPageID *StringID `json:"parent_page_id,omitempty"`
	// Position: Move the Page to this position among its siblings (0-based index).
	Position *float64 `json:"position,omitempty"`
	// ContentEditMode: The strategy for updating content on the page: `replace` overwrites it, `append` adds to the end and `prepend` adds t...
	ContentEditMode *string `json:"content_edit_mode,omitempty"`
	// ContentFormat: The format the page content is in: `text/md` for Markdown or `text/plain` for plain text.
	ContentFormat *string `json:"content_format,omitempty"`
}
```

DocsUpdatePageRequest represents a ClickUp API Docs object.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name: The updated name of the page. A new name longer than 1024 characters is rejected; resending the current name is alway...
- `SubTitle` (`*string`) — tag ``json:"sub_title,omitempty"``: SubTitle: The updated subtitle shown under the page name. A new subtitle longer than 1024 characters is rejected; resending the...
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content: The updated content of the page.
- `Archived` (`*bool`) — tag ``json:"archived,omitempty"``: Archived: Whether the Page is archived. Sending false un-archives it.
- `ParentPageID` (`*StringID`) — tag ``json:"parent_page_id,omitempty"``: ParentPageID: Move the page under this parent page within the same doc. Use null to move to the doc root.
- `Position` (`*float64`) — tag ``json:"position,omitempty"``: Position: Move the Page to this position among its siblings (0-based index).
- `ContentEditMode` (`*string`) — tag ``json:"content_edit_mode,omitempty"``: ContentEditMode: The strategy for updating content on the page: `replace` overwrites it, `append` adds to the end and `prepend` adds t...
- `ContentFormat` (`*string`) — tag ``json:"content_format,omitempty"``: ContentFormat: The format the page content is in: `text/md` for Markdown or `text/plain` for plain text.

#### `type EpochMillis` (named)

```go
type EpochMillis int64
```

EpochMillis represents a Unix timestamp in milliseconds (UTC). On JSON
unmarshaling it accepts a JSON number, a numeric JSON string (common in
ClickUp API v2 responses), an empty JSON string (decoded as 0), or JSON null
(leaving the receiver unchanged). On JSON marshaling it emits a JSON integer.

**Construtores:**

```go
func EpochMillisFromTime(t time.Time) EpochMillis
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `EpochMillis`

EpochMillisFromTime converts t to [EpochMillis]. A zero [time.Time] converts
to 0.

**Métodos:**

```go
func (e EpochMillis) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes e as a JSON integer in milliseconds.

```go
func (e EpochMillis) Time() time.Time
```

- **Retornos:** `time.Time`

Time returns the UTC [time.Time] represented by e, or the zero [time.Time]
when e is 0.

```go
func (e *EpochMillis) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON integer, numeric string, empty string, or null
into e.

#### `type ErrorItem` (struct)

```go
type ErrorItem struct {
	// Code is the machine-readable error code for this item, if provided.
	Code string
	// Description is the human-readable description for this item, if provided.
	Description string
	// Field is the input field associated with this error, if provided.
	Field string
}
```

ErrorItem represents a single error entry returned in a multi-error API
response payload.

**Campos:**

- `Code` (`string`): Code is the machine-readable error code for this item, if provided.
- `Description` (`string`): Description is the human-readable description for this item, if provided.
- `Field` (`string`): Field is the input field associated with this error, if provided.

#### `type FeatureToggle` (struct)

```go
type FeatureToggle struct {
	// Enabled reports whether this feature is enabled for the Space.
	Enabled bool `json:"enabled,omitempty"`
}
```

FeatureToggle represents a boolean feature toggle inside [SpaceFeatures].

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled,omitempty"``: Enabled reports whether this feature is enabled for the Space.

#### `type FlexInt` (named)

```go
type FlexInt int64
```

FlexInt represents an integer value that ClickUp APIs may serialize as either
a JSON number or a numeric JSON string (or null).

**Métodos:**

```go
func (v FlexInt) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes v as a JSON integer.

```go
func (v *FlexInt) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON integer, numeric string, empty string, or null
into v.

#### `type Folder` (struct)

```go
type Folder struct {
	// ID is the Folder identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Folder name.
	Name string `json:"name,omitempty"`
	// Orderindex is the Folder display order.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// OverrideStatuses reports whether the Folder overrides Space statuses.
	OverrideStatuses bool `json:"override_statuses,omitempty"`
	// Hidden reports whether the Folder is hidden.
	Hidden bool `json:"hidden,omitempty"`
	// Space references the parent Space.
	Space SpaceRef `json:"space,omitzero"`
	// TaskCount is the number of tasks in the Folder.
	TaskCount FlexInt `json:"task_count,omitempty"`
	// Archived reports whether the Folder is archived.
	Archived bool `json:"archived,omitempty"`
	// Statuses lists workflow statuses configured on the Folder.
	Statuses []Status `json:"statuses,omitempty"`
	// Lists lists Lists inside the Folder.
	Lists []List `json:"lists,omitempty"`
	// Folders lists nested child Folders when returned.
	Folders []Folder `json:"folders,omitempty"`
	// Content is the optional Folder description on shared hierarchy responses.
	Content string `json:"content,omitempty"`
	// DueDate is the optional Folder due date in milliseconds on shared hierarchy responses.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// PermissionLevel is the caller's permission level on the Folder.
	PermissionLevel string `json:"permission_level,omitempty"`
	// ParentFolder is the parent folder identifier when nested folders are used.
	ParentFolder StringID `json:"parent_folder,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Folder represents a ClickUp Folder inside a Space.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Folder identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Folder name.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the Folder display order.
- `OverrideStatuses` (`bool`) — tag ``json:"override_statuses,omitempty"``: OverrideStatuses reports whether the Folder overrides Space statuses.
- `Hidden` (`bool`) — tag ``json:"hidden,omitempty"``: Hidden reports whether the Folder is hidden.
- `Space` (`SpaceRef`) — tag ``json:"space,omitzero"``: Space references the parent Space.
- `TaskCount` (`FlexInt`) — tag ``json:"task_count,omitempty"``: TaskCount is the number of tasks in the Folder.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the Folder is archived.
- `Statuses` (`[]Status`) — tag ``json:"statuses,omitempty"``: Statuses lists workflow statuses configured on the Folder.
- `Lists` (`[]List`) — tag ``json:"lists,omitempty"``: Lists lists Lists inside the Folder.
- `Folders` (`[]Folder`) — tag ``json:"folders,omitempty"``: Folders lists nested child Folders when returned.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the optional Folder description on shared hierarchy responses.
- `DueDate` (`EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the optional Folder due date in milliseconds on shared hierarchy responses.
- `PermissionLevel` (`string`) — tag ``json:"permission_level,omitempty"``: PermissionLevel is the caller's permission level on the Folder.
- `ParentFolder` (`StringID`) — tag ``json:"parent_folder,omitempty"``: ParentFolder is the parent folder identifier when nested folders are used.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Folder) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Folder, re-emitting any preserved Extra fields.

```go
func (v *Folder) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Folder, capturing unknown fields in Extra.

#### `type FolderRef` (struct)

```go
type FolderRef struct {
	// ID is the Folder identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Folder name, when included.
	Name string `json:"name,omitempty"`
	// Hidden reports whether this is a hidden folderless container.
	Hidden bool `json:"hidden,omitempty"`
	// Access reports whether the caller has access to the Folder.
	Access *bool `json:"access,omitempty"`
}
```

FolderRef is a lightweight reference to a ClickUp Folder embedded in Lists
and Tasks.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Folder identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Folder name, when included.
- `Hidden` (`bool`) — tag ``json:"hidden,omitempty"``: Hidden reports whether this is a hidden folderless container.
- `Access` (`*bool`) — tag ``json:"access,omitempty"``: Access reports whether the caller has access to the Folder.

#### `type FolderResponse` (struct)

```go
type FolderResponse struct {
	// ID is the created Folder identifier.
	ID StringID `json:"id,omitempty"`
	// Folder is the created ClickUp Folder.
	Folder Folder `json:"folder,omitzero"`
}
```

FolderResponse is the envelope returned by [FoldersService.CreateFromTemplate].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the created Folder identifier.
- `Folder` (`Folder`) — tag ``json:"folder,omitzero"``: Folder is the created ClickUp Folder.

#### `type FoldersCreateFromTemplateRequest` (struct)

```go
type FoldersCreateFromTemplateRequest struct {
	// Name: Name of the new Folder
	Name string `json:"name,omitempty"`
	// ParentFolderID: ID of an existing Folder to create this Folder inside of as a subfolder. The parent Folder must belong to the same Sp...
	ParentFolderID *StringID `json:"parent_folder_id,omitempty"`
	// Options: Options for creating the Folder
	Options FoldersCreateFromTemplateRequestOptions `json:"options,omitzero"`
}
```

FoldersCreateFromTemplateRequest represents a ClickUp API Folders object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: Name of the new Folder
- `ParentFolderID` (`*StringID`) — tag ``json:"parent_folder_id,omitempty"``: ParentFolderID: ID of an existing Folder to create this Folder inside of as a subfolder. The parent Folder must belong to the same Sp...
- `Options` (`FoldersCreateFromTemplateRequestOptions`) — tag ``json:"options,omitzero"``: Options: Options for creating the Folder

#### `type FoldersCreateFromTemplateRequestOptions` (struct)

```go
type FoldersCreateFromTemplateRequestOptions struct {
	// ReturnImmediately: Flag if newly created Object ID should be returned without waiting for the asset itself and all its nested assets to ...
	ReturnImmediately *bool `json:"return_immediately,omitempty"`
	// Content: List description
	Content *string `json:"content,omitempty"`
	// TimeEstimate: Include time (hours, minutes and seconds)
	TimeEstimate *bool `json:"time_estimate,omitempty"`
	// Automation: Import automation options
	Automation *bool `json:"automation,omitempty"`
	// IncludeViews: Import views
	IncludeViews *bool `json:"include_views,omitempty"`
	// OldDueDate: Import tasks due dates
	OldDueDate *bool `json:"old_due_date,omitempty"`
	// OldStartDate: Import tasks start dates
	OldStartDate *bool `json:"old_start_date,omitempty"`
	// OldFollowers: Import tasks watchers
	OldFollowers *bool `json:"old_followers,omitempty"`
	// CommentAttachments: Import tasks comment attachments
	CommentAttachments *bool `json:"comment_attachments,omitempty"`
	// RecurSettings: Import tasks recurring settings
	RecurSettings *bool `json:"recur_settings,omitempty"`
	// OldTags: Import tasks tags
	OldTags *bool `json:"old_tags,omitempty"`
	// OldStatuses: Import tasks status settings
	OldStatuses *bool `json:"old_statuses,omitempty"`
	// Subtasks: Import tasks subtasks
	Subtasks *bool `json:"subtasks,omitempty"`
	// CustomType: Import tasks types
	CustomType *bool `json:"custom_type,omitempty"`
	// OldAssignees: Import tasks assignees
	OldAssignees *bool `json:"old_assignees,omitempty"`
	// Attachments: Import tasks attachments
	Attachments *bool `json:"attachments,omitempty"`
	// Comment: Import tasks comments
	Comment *bool `json:"comment,omitempty"`
	// OldStatus: Import tasks current statuses
	OldStatus *bool `json:"old_status,omitempty"`
	// ExternalDependencies: Import tasks external dependencies
	ExternalDependencies *bool `json:"external_dependencies,omitempty"`
	// InternalDependencies: Import tasks internal dependencies
	InternalDependencies *bool `json:"internal_dependencies,omitempty"`
	// Priority: Import tasks priority
	Priority *bool `json:"priority,omitempty"`
	// CustomFields: Import tasks Custom Fields
	CustomFields *bool `json:"custom_fields,omitempty"`
	// OldChecklists: Import tasks checklists
	OldChecklists *bool `json:"old_checklists,omitempty"`
	// Relationships: Import tasks relationships
	Relationships *bool `json:"relationships,omitempty"`
	// OldSubtaskAssignees: Import tasks subtasks and assignees combination
	OldSubtaskAssignees *bool `json:"old_subtask_assignees,omitempty"`
	// StartDate: Project start date for remapping dates
	StartDate *EpochMillis `json:"start_date,omitempty"`
	// DueDate: Project due date for remapping dates
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// RemapStartDate: Remap start dates
	RemapStartDate *bool `json:"remap_start_date,omitempty"`
	// SkipWeekends: Skip weekends when remapping dates
	SkipWeekends *bool `json:"skip_weekends,omitempty"`
	// Archived: Include archived tasks (1 or 2 or null)
	Archived *int64 `json:"archived,omitempty"`
}
```

FoldersCreateFromTemplateRequestOptions represents a ClickUp API Folders object.

**Campos:**

- `ReturnImmediately` (`*bool`) — tag ``json:"return_immediately,omitempty"``: ReturnImmediately: Flag if newly created Object ID should be returned without waiting for the asset itself and all its nested assets to ...
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content: List description
- `TimeEstimate` (`*bool`) — tag ``json:"time_estimate,omitempty"``: TimeEstimate: Include time (hours, minutes and seconds)
- `Automation` (`*bool`) — tag ``json:"automation,omitempty"``: Automation: Import automation options
- `IncludeViews` (`*bool`) — tag ``json:"include_views,omitempty"``: IncludeViews: Import views
- `OldDueDate` (`*bool`) — tag ``json:"old_due_date,omitempty"``: OldDueDate: Import tasks due dates
- `OldStartDate` (`*bool`) — tag ``json:"old_start_date,omitempty"``: OldStartDate: Import tasks start dates
- `OldFollowers` (`*bool`) — tag ``json:"old_followers,omitempty"``: OldFollowers: Import tasks watchers
- `CommentAttachments` (`*bool`) — tag ``json:"comment_attachments,omitempty"``: CommentAttachments: Import tasks comment attachments
- `RecurSettings` (`*bool`) — tag ``json:"recur_settings,omitempty"``: RecurSettings: Import tasks recurring settings
- `OldTags` (`*bool`) — tag ``json:"old_tags,omitempty"``: OldTags: Import tasks tags
- `OldStatuses` (`*bool`) — tag ``json:"old_statuses,omitempty"``: OldStatuses: Import tasks status settings
- `Subtasks` (`*bool`) — tag ``json:"subtasks,omitempty"``: Subtasks: Import tasks subtasks
- `CustomType` (`*bool`) — tag ``json:"custom_type,omitempty"``: CustomType: Import tasks types
- `OldAssignees` (`*bool`) — tag ``json:"old_assignees,omitempty"``: OldAssignees: Import tasks assignees
- `Attachments` (`*bool`) — tag ``json:"attachments,omitempty"``: Attachments: Import tasks attachments
- `Comment` (`*bool`) — tag ``json:"comment,omitempty"``: Comment: Import tasks comments
- `OldStatus` (`*bool`) — tag ``json:"old_status,omitempty"``: OldStatus: Import tasks current statuses
- `ExternalDependencies` (`*bool`) — tag ``json:"external_dependencies,omitempty"``: ExternalDependencies: Import tasks external dependencies
- `InternalDependencies` (`*bool`) — tag ``json:"internal_dependencies,omitempty"``: InternalDependencies: Import tasks internal dependencies
- `Priority` (`*bool`) — tag ``json:"priority,omitempty"``: Priority: Import tasks priority
- `CustomFields` (`*bool`) — tag ``json:"custom_fields,omitempty"``: CustomFields: Import tasks Custom Fields
- `OldChecklists` (`*bool`) — tag ``json:"old_checklists,omitempty"``: OldChecklists: Import tasks checklists
- `Relationships` (`*bool`) — tag ``json:"relationships,omitempty"``: Relationships: Import tasks relationships
- `OldSubtaskAssignees` (`*bool`) — tag ``json:"old_subtask_assignees,omitempty"``: OldSubtaskAssignees: Import tasks subtasks and assignees combination
- `StartDate` (`*EpochMillis`) — tag ``json:"start_date,omitempty"``: StartDate: Project start date for remapping dates
- `DueDate` (`*EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate: Project due date for remapping dates
- `RemapStartDate` (`*bool`) — tag ``json:"remap_start_date,omitempty"``: RemapStartDate: Remap start dates
- `SkipWeekends` (`*bool`) — tag ``json:"skip_weekends,omitempty"``: SkipWeekends: Skip weekends when remapping dates
- `Archived` (`*int64`) — tag ``json:"archived,omitempty"``: Archived: Include archived tasks (1 or 2 or null)

#### `type FoldersCreateRequest` (struct)

```go
type FoldersCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// ParentFolderID: ID of an existing Folder to create this Folder inside of as a subfolder. The parent Folder must belong to the same Sp...
	ParentFolderID *StringID `json:"parent_folder_id,omitempty"`
}
```

FoldersCreateRequest represents a ClickUp API Folders object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `ParentFolderID` (`*StringID`) — tag ``json:"parent_folder_id,omitempty"``: ParentFolderID: ID of an existing Folder to create this Folder inside of as a subfolder. The parent Folder must belong to the same Sp...

#### `type FoldersGetOptions` (struct)

```go
type FoldersGetOptions struct {
	// IncludeSubfolders sets the include_subfolders query parameter.
	IncludeSubfolders *bool
}
```

FoldersGetOptions holds optional query parameters for [FoldersService.Get].

**Campos:**

- `IncludeSubfolders` (`*bool`): IncludeSubfolders sets the include_subfolders query parameter.

#### `type FoldersListOptions` (struct)

```go
type FoldersListOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
}
```

FoldersListOptions holds optional query parameters for [FoldersService.List].

**Campos:**

- `Archived` (`*bool`): Archived sets the archived query parameter.

#### `type FoldersListResponse` (struct)

```go
type FoldersListResponse struct {
	// Folders lists Folders in the Space.
	Folders []Folder `json:"folders,omitempty"`
}
```

FoldersListResponse is the envelope returned by [FoldersService.List].

**Campos:**

- `Folders` (`[]Folder`) — tag ``json:"folders,omitempty"``: Folders lists Folders in the Space.

#### `type FoldersMoveRequest` (struct)

```go
type FoldersMoveRequest struct {
	// ParentFolderID: ID of the Folder to nest this Folder inside of, making it a subfolder. The destination Folder must be in the same Wor...
	ParentFolderID *StringID `json:"parent_folder_id,omitempty"`
	// SpaceID: ID of the Space to move this Folder to as a top-level Folder. Ignored when `parent_folder_id` is also provided, in wh...
	SpaceID *StringID `json:"space_id,omitempty"`
	// Position: Position of the Folder among its siblings in the destination. Defaults to the top of the destination when omitted.
	Position *int64 `json:"position,omitempty"`
	// CustomTypeMap maps source task type IDs in the Folder to destination task type IDs after the move.
	CustomTypeMap map[string]int64 `json:"custom_type_map,omitempty"`
}
```

FoldersMoveRequest represents a ClickUp API Folders object.

**Campos:**

- `ParentFolderID` (`*StringID`) — tag ``json:"parent_folder_id,omitempty"``: ParentFolderID: ID of the Folder to nest this Folder inside of, making it a subfolder. The destination Folder must be in the same Wor...
- `SpaceID` (`*StringID`) — tag ``json:"space_id,omitempty"``: SpaceID: ID of the Space to move this Folder to as a top-level Folder. Ignored when `parent_folder_id` is also provided, in wh...
- `Position` (`*int64`) — tag ``json:"position,omitempty"``: Position: Position of the Folder among its siblings in the destination. Defaults to the top of the destination when omitted.
- `CustomTypeMap` (`map[string]int64`) — tag ``json:"custom_type_map,omitempty"``: CustomTypeMap maps source task type IDs in the Folder to destination task type IDs after the move.

#### `type FoldersService` (struct)

```go
type FoldersService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

FoldersService provides operations for ClickUp Folders endpoints.

**Métodos:**

```go
func (s *FoldersService) Create(ctx context.Context, spaceID string, req FoldersCreateRequest) (Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `req FoldersCreateRequest`
- **Retornos:** `Folder`, `*Response`, `error`

Create calls POST /v2/space/{space_id}/folder (Create Folder).

```go
func (s *FoldersService) CreateFromTemplate(ctx context.Context, spaceID string, templateID string, req FoldersCreateFromTemplateRequest) (FolderResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `templateID string`, `req FoldersCreateFromTemplateRequest`
- **Retornos:** `FolderResponse`, `*Response`, `error`

CreateFromTemplate calls POST /v2/space/{space_id}/folder_template/{template_id} (Create Folder from template).

```go
func (s *FoldersService) Delete(ctx context.Context, folderID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/folder/{folder_id} (Delete Folder).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *FoldersService) Get(ctx context.Context, folderID string, opts *FoldersGetOptions) (Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `opts *FoldersGetOptions`
- **Retornos:** `Folder`, `*Response`, `error`

Get calls GET /v2/folder/{folder_id} (Get Folder).

```go
func (s *FoldersService) List(ctx context.Context, spaceID string, opts *FoldersListOptions) (FoldersListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `opts *FoldersListOptions`
- **Retornos:** `FoldersListResponse`, `*Response`, `error`

List calls GET /v2/space/{space_id}/folder (Get Folders).

```go
func (s *FoldersService) Move(ctx context.Context, folderID string, req FoldersMoveRequest) (Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `req FoldersMoveRequest`
- **Retornos:** `Folder`, `*Response`, `error`

Move calls PUT /v2/folder/{folder_id}/position (Move Folder).

```go
func (s *FoldersService) Update(ctx context.Context, folderID string, req FoldersUpdateRequest) (Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `req FoldersUpdateRequest`
- **Retornos:** `Folder`, `*Response`, `error`

Update calls PUT /v2/folder/{folder_id} (Update Folder).

#### `type FoldersUpdateRequest` (struct)

```go
type FoldersUpdateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
}
```

FoldersUpdateRequest represents a ClickUp API Folders object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.

#### `type Goal` (struct)

```go
type Goal struct {
	// ID is the Goal identifier.
	ID StringID `json:"id,omitempty"`
	// PrettyID is the short display ID (for example, "1").
	PrettyID StringID `json:"pretty_id,omitempty"`
	// Name is the Goal title.
	Name string `json:"name,omitempty"`
	// TeamID is the Workspace identifier.
	TeamID StringID `json:"team_id,omitempty"`
	// Creator is the numeric user ID of the creator.
	Creator FlexInt `json:"creator,omitempty"`
	// Owner is the primary owner user, if single-owner mode.
	Owner *User `json:"owner,omitempty"`
	// Color is the Goal hex color.
	Color string `json:"color,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// StartDate is the start timestamp in milliseconds.
	StartDate EpochMillis `json:"start_date,omitempty"`
	// DueDate is the due timestamp in milliseconds.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// Description is the Goal description.
	Description string `json:"description,omitempty"`
	// Private reports whether the Goal is private.
	Private bool `json:"private,omitempty"`
	// Archived reports whether the Goal is archived.
	Archived bool `json:"archived,omitempty"`
	// MultipleOwners reports whether multiple owners are enabled.
	MultipleOwners bool `json:"multiple_owners,omitempty"`
	// EditorToken is the collaborative editor token wrapped in [Secret].
	EditorToken Secret `json:"editor_token,omitzero"`
	// DateUpdated is the last update timestamp in milliseconds.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// LastUpdate is the last update summary text.
	LastUpdate string `json:"last_update,omitempty"`
	// FolderID is the Goal Folder identifier, if any.
	FolderID StringID `json:"folder_id,omitempty"`
	// FolderAccess reports whether the caller can access the parent Goal Folder.
	FolderAccess bool `json:"folder_access,omitempty"`
	// Pinned reports whether the Goal is pinned.
	Pinned bool `json:"pinned,omitempty"`
	// Owners lists Goal owners.
	Owners []User `json:"owners,omitempty"`
	// KeyResultCount is the number of Key Results under the Goal.
	KeyResultCount FlexInt `json:"key_result_count,omitempty"`
	// Members lists members with access to the Goal.
	Members []Member `json:"members,omitempty"`
	// GroupMembers lists user groups with access to the Goal.
	GroupMembers []UserGroup `json:"group_members,omitempty"`
	// PercentCompleted is the overall completion percentage.
	PercentCompleted float64 `json:"percent_completed,omitempty"`
	// KeyResults lists the Goal's Key Results when returned.
	KeyResults []KeyResult `json:"key_results,omitempty"`
	// PrettyURL is the human-readable ClickUp web URL for the Goal.
	PrettyURL string `json:"pretty_url,omitempty"`
	// History lists historical progress entries for the Goal.
	History []GoalHistoryEntry `json:"history,omitempty"`
	// IsCreator reports whether the authenticated user created the Goal.
	IsCreator *bool `json:"isCreator,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Goal represents a ClickUp Goal inside a Workspace.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Goal identifier.
- `PrettyID` (`StringID`) — tag ``json:"pretty_id,omitempty"``: PrettyID is the short display ID (for example, "1").
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Goal title.
- `TeamID` (`StringID`) — tag ``json:"team_id,omitempty"``: TeamID is the Workspace identifier.
- `Creator` (`FlexInt`) — tag ``json:"creator,omitempty"``: Creator is the numeric user ID of the creator.
- `Owner` (`*User`) — tag ``json:"owner,omitempty"``: Owner is the primary owner user, if single-owner mode.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the Goal hex color.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `StartDate` (`EpochMillis`) — tag ``json:"start_date,omitempty"``: StartDate is the start timestamp in milliseconds.
- `DueDate` (`EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the due timestamp in milliseconds.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the Goal description.
- `Private` (`bool`) — tag ``json:"private,omitempty"``: Private reports whether the Goal is private.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the Goal is archived.
- `MultipleOwners` (`bool`) — tag ``json:"multiple_owners,omitempty"``: MultipleOwners reports whether multiple owners are enabled.
- `EditorToken` (`Secret`) — tag ``json:"editor_token,omitzero"``: EditorToken is the collaborative editor token wrapped in [Secret].
- `DateUpdated` (`EpochMillis`) — tag ``json:"date_updated,omitempty"``: DateUpdated is the last update timestamp in milliseconds.
- `LastUpdate` (`string`) — tag ``json:"last_update,omitempty"``: LastUpdate is the last update summary text.
- `FolderID` (`StringID`) — tag ``json:"folder_id,omitempty"``: FolderID is the Goal Folder identifier, if any.
- `FolderAccess` (`bool`) — tag ``json:"folder_access,omitempty"``: FolderAccess reports whether the caller can access the parent Goal Folder.
- `Pinned` (`bool`) — tag ``json:"pinned,omitempty"``: Pinned reports whether the Goal is pinned.
- `Owners` (`[]User`) — tag ``json:"owners,omitempty"``: Owners lists Goal owners.
- `KeyResultCount` (`FlexInt`) — tag ``json:"key_result_count,omitempty"``: KeyResultCount is the number of Key Results under the Goal.
- `Members` (`[]Member`) — tag ``json:"members,omitempty"``: Members lists members with access to the Goal.
- `GroupMembers` (`[]UserGroup`) — tag ``json:"group_members,omitempty"``: GroupMembers lists user groups with access to the Goal.
- `PercentCompleted` (`float64`) — tag ``json:"percent_completed,omitempty"``: PercentCompleted is the overall completion percentage.
- `KeyResults` (`[]KeyResult`) — tag ``json:"key_results,omitempty"``: KeyResults lists the Goal's Key Results when returned.
- `PrettyURL` (`string`) — tag ``json:"pretty_url,omitempty"``: PrettyURL is the human-readable ClickUp web URL for the Goal.
- `History` (`[]GoalHistoryEntry`) — tag ``json:"history,omitempty"``: History lists historical progress entries for the Goal.
- `IsCreator` (`*bool`) — tag ``json:"isCreator,omitempty"``: IsCreator reports whether the authenticated user created the Goal.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Goal) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Goal, re-emitting any preserved Extra fields.

```go
func (v *Goal) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Goal, capturing unknown fields in Extra.

#### `type GoalFolder` (struct)

```go
type GoalFolder struct {
	// ID is the Goal Folder identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Goal Folder name.
	Name string `json:"name,omitempty"`
	// TeamID is the Workspace identifier.
	TeamID StringID `json:"team_id,omitempty"`
	// Private reports whether the Goal Folder is private.
	Private bool `json:"private,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Creator is the numeric user ID of the creator.
	Creator FlexInt `json:"creator,omitempty"`
	// GoalCount is the number of goals inside the folder.
	GoalCount FlexInt `json:"goal_count,omitempty"`
	// Members lists members with access to the folder.
	Members []Member `json:"members,omitempty"`
	// Goals lists goals inside the folder.
	Goals []Goal `json:"goals,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

GoalFolder represents a folder grouping ClickUp [Goal] items.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Goal Folder identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Goal Folder name.
- `TeamID` (`StringID`) — tag ``json:"team_id,omitempty"``: TeamID is the Workspace identifier.
- `Private` (`bool`) — tag ``json:"private,omitempty"``: Private reports whether the Goal Folder is private.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `Creator` (`FlexInt`) — tag ``json:"creator,omitempty"``: Creator is the numeric user ID of the creator.
- `GoalCount` (`FlexInt`) — tag ``json:"goal_count,omitempty"``: GoalCount is the number of goals inside the folder.
- `Members` (`[]Member`) — tag ``json:"members,omitempty"``: Members lists members with access to the folder.
- `Goals` (`[]Goal`) — tag ``json:"goals,omitempty"``: Goals lists goals inside the folder.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v GoalFolder) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes GoalFolder, re-emitting any preserved Extra fields.

```go
func (v *GoalFolder) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes GoalFolder, capturing unknown fields in Extra.

#### `type GoalHistoryEntry` (struct)

```go
type GoalHistoryEntry struct {
	// ID is the history entry identifier.
	ID StringID `json:"id,omitempty"`
	// Date is the history timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// PercentCompleted is the completion percentage at this point in time.
	PercentCompleted float64 `json:"percent_completed,omitempty"`
}
```

GoalHistoryEntry represents a historical progress record on a [Goal].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the history entry identifier.
- `Date` (`EpochMillis`) — tag ``json:"date,omitempty"``: Date is the history timestamp in milliseconds.
- `PercentCompleted` (`float64`) — tag ``json:"percent_completed,omitempty"``: PercentCompleted is the completion percentage at this point in time.

#### `type GoalResponse` (struct)

```go
type GoalResponse struct {
	// Goal is the ClickUp Goal.
	Goal Goal `json:"goal,omitzero"`
}
```

GoalResponse is the envelope returned by Goal get, create, and update
endpoints.

**Campos:**

- `Goal` (`Goal`) — tag ``json:"goal,omitzero"``: Goal is the ClickUp Goal.

#### `type GoalsCreateKeyResultRequest` (struct)

```go
type GoalsCreateKeyResultRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Owners is the owners field.
	Owners []int64 `json:"owners,omitempty"`
	// Type: Target (key result) types include: `number`, `currency`, `boolean`, `percentage`, or `automatic`.
	Type string `json:"type,omitempty"`
	// StepsStart is the steps_start field.
	StepsStart int64 `json:"steps_start,omitempty"`
	// StepsEnd is the steps_end field.
	StepsEnd int64 `json:"steps_end,omitempty"`
	// Unit is the unit field.
	Unit string `json:"unit,omitempty"`
	// TaskIDs: Enter an array of task IDs to link this target with one or more tasks.
	TaskIDs []string `json:"task_ids,omitempty"`
	// ListIDs: Enter an array of List IDs to link this target with one or more Lists.
	ListIDs []string `json:"list_ids,omitempty"`
}
```

GoalsCreateKeyResultRequest represents a ClickUp API Goals object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Owners` (`[]int64`) — tag ``json:"owners,omitempty"``: Owners is the owners field.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: Target (key result) types include: `number`, `currency`, `boolean`, `percentage`, or `automatic`.
- `StepsStart` (`int64`) — tag ``json:"steps_start,omitempty"``: StepsStart is the steps_start field.
- `StepsEnd` (`int64`) — tag ``json:"steps_end,omitempty"``: StepsEnd is the steps_end field.
- `Unit` (`string`) — tag ``json:"unit,omitempty"``: Unit is the unit field.
- `TaskIDs` (`[]string`) — tag ``json:"task_ids,omitempty"``: TaskIDs: Enter an array of task IDs to link this target with one or more tasks.
- `ListIDs` (`[]string`) — tag ``json:"list_ids,omitempty"``: ListIDs: Enter an array of List IDs to link this target with one or more Lists.

#### `type GoalsCreateRequest` (struct)

```go
type GoalsCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// DueDate is the due_date field.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// Description is the description field.
	Description string `json:"description,omitempty"`
	// MultipleOwners is the multiple_owners field.
	MultipleOwners bool `json:"multiple_owners,omitempty"`
	// Owners: Array of user IDs.
	Owners []int64 `json:"owners,omitempty"`
	// Color is the color field.
	Color string `json:"color,omitempty"`
}
```

GoalsCreateRequest represents a ClickUp API Goals object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `DueDate` (`EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the due_date field.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the description field.
- `MultipleOwners` (`bool`) — tag ``json:"multiple_owners,omitempty"``: MultipleOwners is the multiple_owners field.
- `Owners` (`[]int64`) — tag ``json:"owners,omitempty"``: Owners: Array of user IDs.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the color field.

#### `type GoalsListOptions` (struct)

```go
type GoalsListOptions struct {
	// IncludeCompleted sets the include_completed query parameter.
	IncludeCompleted *bool
}
```

GoalsListOptions holds optional query parameters for [GoalsService.List].

**Campos:**

- `IncludeCompleted` (`*bool`): IncludeCompleted sets the include_completed query parameter.

#### `type GoalsListResponse` (struct)

```go
type GoalsListResponse struct {
	// Goals lists Goals in the Workspace.
	Goals []Goal `json:"goals,omitempty"`
	// Folders lists Goal Folders in the Workspace.
	Folders []GoalFolder `json:"folders,omitempty"`
}
```

GoalsListResponse is the envelope returned by [GoalsService.List].

**Campos:**

- `Goals` (`[]Goal`) — tag ``json:"goals,omitempty"``: Goals lists Goals in the Workspace.
- `Folders` (`[]GoalFolder`) — tag ``json:"folders,omitempty"``: Folders lists Goal Folders in the Workspace.

#### `type GoalsService` (struct)

```go
type GoalsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

GoalsService provides operations for ClickUp Goals endpoints.

**Métodos:**

```go
func (s *GoalsService) Create(ctx context.Context, workspaceID string, req GoalsCreateRequest) (GoalResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req GoalsCreateRequest`
- **Retornos:** `GoalResponse`, `*Response`, `error`

Create calls POST /v2/team/{team_id}/goal (Create Goal).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *GoalsService) CreateKeyResult(ctx context.Context, goalID string, req GoalsCreateKeyResultRequest) (KeyResultResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `goalID string`, `req GoalsCreateKeyResultRequest`
- **Retornos:** `KeyResultResponse`, `*Response`, `error`

CreateKeyResult calls POST /v2/goal/{goal_id}/key_result (Create Key Result).

```go
func (s *GoalsService) Delete(ctx context.Context, goalID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `goalID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/goal/{goal_id} (Delete Goal).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *GoalsService) DeleteKeyResult(ctx context.Context, keyResultID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `keyResultID string`
- **Retornos:** `*Response`, `error`

DeleteKeyResult calls DELETE /v2/key_result/{key_result_id} (Delete Key Result).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *GoalsService) Get(ctx context.Context, goalID string) (GoalResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `goalID string`
- **Retornos:** `GoalResponse`, `*Response`, `error`

Get calls GET /v2/goal/{goal_id} (Get Goal).

```go
func (s *GoalsService) List(ctx context.Context, workspaceID string, opts *GoalsListOptions) (GoalsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *GoalsListOptions`
- **Retornos:** `GoalsListResponse`, `*Response`, `error`

List calls GET /v2/team/{team_id}/goal (Get Goals).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *GoalsService) Update(ctx context.Context, goalID string, req GoalsUpdateRequest) (GoalResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `goalID string`, `req GoalsUpdateRequest`
- **Retornos:** `GoalResponse`, `*Response`, `error`

Update calls PUT /v2/goal/{goal_id} (Update Goal).

```go
func (s *GoalsService) UpdateKeyResult(ctx context.Context, keyResultID string, req GoalsUpdateKeyResultRequest) (KeyResultResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `keyResultID string`, `req GoalsUpdateKeyResultRequest`
- **Retornos:** `KeyResultResponse`, `*Response`, `error`

UpdateKeyResult calls PUT /v2/key_result/{key_result_id} (Edit Key Result).

#### `type GoalsUpdateKeyResultRequest` (struct)

```go
type GoalsUpdateKeyResultRequest struct {
	// StepsCurrent is the steps_current field.
	StepsCurrent int64 `json:"steps_current,omitempty"`
	// Note is the note field.
	Note string `json:"note,omitempty"`
}
```

GoalsUpdateKeyResultRequest represents a ClickUp API Goals object.

**Campos:**

- `StepsCurrent` (`int64`) — tag ``json:"steps_current,omitempty"``: StepsCurrent is the steps_current field.
- `Note` (`string`) — tag ``json:"note,omitempty"``: Note is the note field.

#### `type GoalsUpdateRequest` (struct)

```go
type GoalsUpdateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// DueDate is the due_date field.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// Description is the description field.
	Description string `json:"description,omitempty"`
	// RemOwners: Array of user IDs.
	RemOwners []int64 `json:"rem_owners,omitempty"`
	// AddOwners: Array of user IDs.
	AddOwners []int64 `json:"add_owners,omitempty"`
	// Color is the color field.
	Color string `json:"color,omitempty"`
}
```

GoalsUpdateRequest represents a ClickUp API Goals object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `DueDate` (`EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the due_date field.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the description field.
- `RemOwners` (`[]int64`) — tag ``json:"rem_owners,omitempty"``: RemOwners: Array of user IDs.
- `AddOwners` (`[]int64`) — tag ``json:"add_owners,omitempty"``: AddOwners: Array of user IDs.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the color field.

#### `type GroupsCreateRequest` (struct)

```go
type GroupsCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Handle is the handle field.
	Handle *string `json:"handle,omitempty"`
	// Members is the members field.
	Members []int64 `json:"members,omitempty"`
}
```

GroupsCreateRequest represents a ClickUp API Groups object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Handle` (`*string`) — tag ``json:"handle,omitempty"``: Handle is the handle field.
- `Members` (`[]int64`) — tag ``json:"members,omitempty"``: Members is the members field.

#### `type GroupsListOptions` (struct)

```go
type GroupsListOptions struct {
	// TeamID sets the team_id query parameter.
	TeamID *float64
	// GroupIDs sets the group_ids query parameter values.
	GroupIDs []string
}
```

GroupsListOptions holds optional query parameters for [GroupsService.List].

**Campos:**

- `TeamID` (`*float64`): TeamID sets the team_id query parameter.
- `GroupIDs` (`[]string`): GroupIDs sets the group_ids query parameter values.

#### `type GroupsService` (struct)

```go
type GroupsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

GroupsService provides operations for ClickUp Groups endpoints.

**Métodos:**

```go
func (s *GroupsService) Create(ctx context.Context, workspaceID string, req GroupsCreateRequest) (UserGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req GroupsCreateRequest`
- **Retornos:** `UserGroup`, `*Response`, `error`

Create calls POST /v2/team/{team_id}/group (Create Group).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *GroupsService) Delete(ctx context.Context, groupID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `groupID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/group/{group_id} (Delete Group).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *GroupsService) List(ctx context.Context, opts *GroupsListOptions) (UserGroupsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *GroupsListOptions`
- **Retornos:** `UserGroupsListResponse`, `*Response`, `error`

List calls GET /v2/group (Get Groups).

```go
func (s *GroupsService) Update(ctx context.Context, groupID string, req GroupsUpdateRequest) (UserGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `groupID string`, `req GroupsUpdateRequest`
- **Retornos:** `UserGroup`, `*Response`, `error`

Update calls PUT /v2/group/{group_id} (Update Group).

#### `type GroupsUpdateRequest` (struct)

```go
type GroupsUpdateRequest struct {
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Handle is the handle field.
	Handle *string `json:"handle,omitempty"`
	// Members is the members field.
	Members TasksUpdateRequestAssignees `json:"members,omitzero"`
}
```

GroupsUpdateRequest represents a ClickUp API Groups object.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Handle` (`*string`) — tag ``json:"handle,omitempty"``: Handle is the handle field.
- `Members` (`TasksUpdateRequestAssignees`) — tag ``json:"members,omitzero"``: Members is the members field.

#### `type Guest` (struct)

```go
type Guest struct {
	// User is the guest's user profile.
	User User `json:"user,omitzero"`
	// InvitedBy is the user who invited this guest.
	InvitedBy *User `json:"invited_by,omitempty"`
	// CanSeeTimeSpent reports whether the guest can view tracked time.
	CanSeeTimeSpent *bool `json:"can_see_time_spent,omitempty"`
	// CanSeeTimeEstimated reports whether the guest can view time estimates.
	CanSeeTimeEstimated *bool `json:"can_see_time_estimated,omitempty"`
	// CanEditTags reports whether the guest can edit tags.
	CanEditTags *bool `json:"can_edit_tags,omitempty"`
	// CanCreateViews reports whether the guest can create views.
	CanCreateViews *bool `json:"can_create_views,omitempty"`
	// CanSeePointsEstimated reports whether the guest can view sprint points.
	CanSeePointsEstimated *bool `json:"can_see_points_estimated,omitempty"`
	// Shared holds tasks, lists, and folders shared with the guest.
	Shared *GuestShared `json:"shared,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Guest represents a ClickUp Guest in a Workspace.

**Campos:**

- `User` (`User`) — tag ``json:"user,omitzero"``: User is the guest's user profile.
- `InvitedBy` (`*User`) — tag ``json:"invited_by,omitempty"``: InvitedBy is the user who invited this guest.
- `CanSeeTimeSpent` (`*bool`) — tag ``json:"can_see_time_spent,omitempty"``: CanSeeTimeSpent reports whether the guest can view tracked time.
- `CanSeeTimeEstimated` (`*bool`) — tag ``json:"can_see_time_estimated,omitempty"``: CanSeeTimeEstimated reports whether the guest can view time estimates.
- `CanEditTags` (`*bool`) — tag ``json:"can_edit_tags,omitempty"``: CanEditTags reports whether the guest can edit tags.
- `CanCreateViews` (`*bool`) — tag ``json:"can_create_views,omitempty"``: CanCreateViews reports whether the guest can create views.
- `CanSeePointsEstimated` (`*bool`) — tag ``json:"can_see_points_estimated,omitempty"``: CanSeePointsEstimated reports whether the guest can view sprint points.
- `Shared` (`*GuestShared`) — tag ``json:"shared,omitempty"``: Shared holds tasks, lists, and folders shared with the guest.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Guest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Guest, re-emitting any preserved Extra fields.

```go
func (v *Guest) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Guest, capturing unknown fields in Extra.

#### `type GuestResponse` (struct)

```go
type GuestResponse struct {
	// Guest is the ClickUp Guest record.
	Guest Guest `json:"guest,omitzero"`
}
```

GuestResponse is the envelope returned by Guest read and mutation endpoints.

**Campos:**

- `Guest` (`Guest`) — tag ``json:"guest,omitzero"``: Guest is the ClickUp Guest record.

#### `type GuestShared` (struct)

```go
type GuestShared struct {
	// Tasks lists tasks shared with the guest.
	Tasks []Task `json:"tasks,omitempty"`
	// Lists lists Lists shared with the guest.
	Lists []List `json:"lists,omitempty"`
	// Folders lists Folders shared with the guest.
	Folders []Folder `json:"folders,omitempty"`
}
```

GuestShared lists tasks, lists, and folders shared with a ClickUp Guest.

**Campos:**

- `Tasks` (`[]Task`) — tag ``json:"tasks,omitempty"``: Tasks lists tasks shared with the guest.
- `Lists` (`[]List`) — tag ``json:"lists,omitempty"``: Lists lists Lists shared with the guest.
- `Folders` (`[]Folder`) — tag ``json:"folders,omitempty"``: Folders lists Folders shared with the guest.

#### `type GuestsAddToFolderOptions` (struct)

```go
type GuestsAddToFolderOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}
```

GuestsAddToFolderOptions holds optional query parameters for [GuestsService.AddToFolder].

**Campos:**

- `IncludeShared` (`*bool`): IncludeShared sets the include_shared query parameter.

#### `type GuestsAddToListOptions` (struct)

```go
type GuestsAddToListOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}
```

GuestsAddToListOptions holds optional query parameters for [GuestsService.AddToList].

**Campos:**

- `IncludeShared` (`*bool`): IncludeShared sets the include_shared query parameter.

#### `type GuestsAddToTaskOptions` (struct)

```go
type GuestsAddToTaskOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}
```

GuestsAddToTaskOptions holds optional query parameters for [GuestsService.AddToTask].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
- `IncludeShared` (`*bool`): IncludeShared sets the include_shared query parameter.

#### `type GuestsAddToTaskRequest` (struct)

```go
type GuestsAddToTaskRequest struct {
	// PermissionLevel: Can be `read` (view only), `comment`, `edit`, or `create` (full).
	PermissionLevel string `json:"permission_level,omitempty"`
}
```

GuestsAddToTaskRequest represents a ClickUp API Guests object.

**Campos:**

- `PermissionLevel` (`string`) — tag ``json:"permission_level,omitempty"``: PermissionLevel: Can be `read` (view only), `comment`, `edit`, or `create` (full).

#### `type GuestsInviteRequest` (struct)

```go
type GuestsInviteRequest struct {
	// Email is the email field.
	Email string `json:"email,omitempty"`
	// CanEditTags is the can_edit_tags field.
	CanEditTags *bool `json:"can_edit_tags,omitempty"`
	// CanSeeTimeSpent is the can_see_time_spent field.
	CanSeeTimeSpent *bool `json:"can_see_time_spent,omitempty"`
	// CanSeeTimeEstimated is the can_see_time_estimated field.
	CanSeeTimeEstimated *bool `json:"can_see_time_estimated,omitempty"`
	// CanCreateViews is the can_create_views field.
	CanCreateViews *bool `json:"can_create_views,omitempty"`
	// CanSeePointsEstimated is the can_see_points_estimated field.
	CanSeePointsEstimated *bool `json:"can_see_points_estimated,omitempty"`
	// CustomRoleID is the custom_role_id field.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}
```

GuestsInviteRequest represents a ClickUp API Guests object.

**Campos:**

- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the email field.
- `CanEditTags` (`*bool`) — tag ``json:"can_edit_tags,omitempty"``: CanEditTags is the can_edit_tags field.
- `CanSeeTimeSpent` (`*bool`) — tag ``json:"can_see_time_spent,omitempty"``: CanSeeTimeSpent is the can_see_time_spent field.
- `CanSeeTimeEstimated` (`*bool`) — tag ``json:"can_see_time_estimated,omitempty"``: CanSeeTimeEstimated is the can_see_time_estimated field.
- `CanCreateViews` (`*bool`) — tag ``json:"can_create_views,omitempty"``: CanCreateViews is the can_create_views field.
- `CanSeePointsEstimated` (`*bool`) — tag ``json:"can_see_points_estimated,omitempty"``: CanSeePointsEstimated is the can_see_points_estimated field.
- `CustomRoleID` (`*int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID is the custom_role_id field.

#### `type GuestsRemoveFromFolderOptions` (struct)

```go
type GuestsRemoveFromFolderOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}
```

GuestsRemoveFromFolderOptions holds optional query parameters for [GuestsService.RemoveFromFolder].

**Campos:**

- `IncludeShared` (`*bool`): IncludeShared sets the include_shared query parameter.

#### `type GuestsRemoveFromListOptions` (struct)

```go
type GuestsRemoveFromListOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}
```

GuestsRemoveFromListOptions holds optional query parameters for [GuestsService.RemoveFromList].

**Campos:**

- `IncludeShared` (`*bool`): IncludeShared sets the include_shared query parameter.

#### `type GuestsRemoveFromTaskOptions` (struct)

```go
type GuestsRemoveFromTaskOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}
```

GuestsRemoveFromTaskOptions holds optional query parameters for [GuestsService.RemoveFromTask].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
- `IncludeShared` (`*bool`): IncludeShared sets the include_shared query parameter.

#### `type GuestsService` (struct)

```go
type GuestsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

GuestsService provides operations for ClickUp Guests endpoints.

**Métodos:**

```go
func (s *GuestsService) AddToFolder(ctx context.Context, folderID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToFolderOptions) (GuestResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `guestID string`, `req GuestsAddToTaskRequest`, `opts *GuestsAddToFolderOptions`
- **Retornos:** `GuestResponse`, `*Response`, `error`

AddToFolder calls POST /v2/folder/{folder_id}/guest/{guest_id} (Add Guest To Folder).
Warning: modifies access permissions; never retried automatically.

```go
func (s *GuestsService) AddToList(ctx context.Context, listID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToListOptions) (GuestResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `guestID string`, `req GuestsAddToTaskRequest`, `opts *GuestsAddToListOptions`
- **Retornos:** `GuestResponse`, `*Response`, `error`

AddToList calls POST /v2/list/{list_id}/guest/{guest_id} (Add Guest To List).
Warning: modifies access permissions; never retried automatically.

```go
func (s *GuestsService) AddToTask(ctx context.Context, taskID string, guestID string, req GuestsAddToTaskRequest, opts *GuestsAddToTaskOptions) (GuestResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `guestID string`, `req GuestsAddToTaskRequest`, `opts *GuestsAddToTaskOptions`
- **Retornos:** `GuestResponse`, `*Response`, `error`

AddToTask calls POST /v2/task/{task_id}/guest/{guest_id} (Add Guest To Task).
Warning: modifies access permissions; never retried automatically.

```go
func (s *GuestsService) Get(ctx context.Context, workspaceID string, guestID string) (GuestResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `guestID string`
- **Retornos:** `GuestResponse`, `*Response`, `error`

Get calls GET /v2/team/{team_id}/guest/{guest_id} (Get Guest).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.

```go
func (s *GuestsService) Invite(ctx context.Context, workspaceID string, req GuestsInviteRequest) (WorkspaceResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req GuestsInviteRequest`
- **Retornos:** `WorkspaceResponse`, `*Response`, `error`

Invite calls POST /v2/team/{team_id}/guest (Invite Guest To Workspace).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.
Warning: sends an invitation to people; never retried automatically.

```go
func (s *GuestsService) Remove(ctx context.Context, workspaceID string, guestID string) (WorkspaceResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `guestID string`
- **Retornos:** `WorkspaceResponse`, `*Response`, `error`

Remove calls DELETE /v2/team/{team_id}/guest/{guest_id} (Remove Guest From Workspace).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *GuestsService) RemoveFromFolder(ctx context.Context, folderID string, guestID string, opts *GuestsRemoveFromFolderOptions) (GuestResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `guestID string`, `opts *GuestsRemoveFromFolderOptions`
- **Retornos:** `GuestResponse`, `*Response`, `error`

RemoveFromFolder calls DELETE /v2/folder/{folder_id}/guest/{guest_id} (Remove Guest From Folder).
Warning: destructive operation that deletes or merges data; never retried automatically.
Warning: modifies access permissions; never retried automatically.

```go
func (s *GuestsService) RemoveFromList(ctx context.Context, listID string, guestID string, opts *GuestsRemoveFromListOptions) (GuestResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `guestID string`, `opts *GuestsRemoveFromListOptions`
- **Retornos:** `GuestResponse`, `*Response`, `error`

RemoveFromList calls DELETE /v2/list/{list_id}/guest/{guest_id} (Remove Guest From List).
Warning: destructive operation that deletes or merges data; never retried automatically.
Warning: modifies access permissions; never retried automatically.

```go
func (s *GuestsService) RemoveFromTask(ctx context.Context, taskID string, guestID string, opts *GuestsRemoveFromTaskOptions) (GuestResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `guestID string`, `opts *GuestsRemoveFromTaskOptions`
- **Retornos:** `GuestResponse`, `*Response`, `error`

RemoveFromTask calls DELETE /v2/task/{task_id}/guest/{guest_id} (Remove Guest From Task).
Warning: destructive operation that deletes or merges data; never retried automatically.
Warning: modifies access permissions; never retried automatically.

```go
func (s *GuestsService) Update(ctx context.Context, workspaceID string, guestID string, req GuestsUpdateRequest) (GuestResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `guestID string`, `req GuestsUpdateRequest`
- **Retornos:** `GuestResponse`, `*Response`, `error`

Update calls PUT /v2/team/{team_id}/guest/{guest_id} (Edit Guest On Workspace).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.
Warning: modifies access permissions; never retried automatically.

#### `type GuestsUpdateRequest` (struct)

```go
type GuestsUpdateRequest struct {
	// CanSeePointsEstimated is the can_see_points_estimated field.
	CanSeePointsEstimated *bool `json:"can_see_points_estimated,omitempty"`
	// CanEditTags is the can_edit_tags field.
	CanEditTags *bool `json:"can_edit_tags,omitempty"`
	// CanSeeTimeSpent is the can_see_time_spent field.
	CanSeeTimeSpent *bool `json:"can_see_time_spent,omitempty"`
	// CanSeeTimeEstimated is the can_see_time_estimated field.
	CanSeeTimeEstimated *bool `json:"can_see_time_estimated,omitempty"`
	// CanCreateViews is the can_create_views field.
	CanCreateViews *bool `json:"can_create_views,omitempty"`
	// CustomRoleID is the custom_role_id field.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}
```

GuestsUpdateRequest represents a ClickUp API Guests object.

**Campos:**

- `CanSeePointsEstimated` (`*bool`) — tag ``json:"can_see_points_estimated,omitempty"``: CanSeePointsEstimated is the can_see_points_estimated field.
- `CanEditTags` (`*bool`) — tag ``json:"can_edit_tags,omitempty"``: CanEditTags is the can_edit_tags field.
- `CanSeeTimeSpent` (`*bool`) — tag ``json:"can_see_time_spent,omitempty"``: CanSeeTimeSpent is the can_see_time_spent field.
- `CanSeeTimeEstimated` (`*bool`) — tag ``json:"can_see_time_estimated,omitempty"``: CanSeeTimeEstimated is the can_see_time_estimated field.
- `CanCreateViews` (`*bool`) — tag ``json:"can_create_views,omitempty"``: CanCreateViews is the can_create_views field.
- `CustomRoleID` (`*int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID is the custom_role_id field.

#### `type KeyResult` (struct)

```go
type KeyResult struct {
	// ID is the Key Result identifier.
	ID StringID `json:"id,omitempty"`
	// GoalID is the parent Goal identifier.
	GoalID StringID `json:"goal_id,omitempty"`
	// Name is the Key Result name.
	Name string `json:"name,omitempty"`
	// Type is the Key Result type ("number", "currency", "boolean", "percentage", "automatic").
	Type string `json:"type,omitempty"`
	// Creator is the numeric user ID of the creator.
	Creator FlexInt `json:"creator,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// GoalPrettyID is the human-readable Goal ID.
	GoalPrettyID StringID `json:"goal_pretty_id,omitempty"`
	// PercentCompleted is the completion percentage (0..1 or 0..100 depending on endpoint).
	PercentCompleted float64 `json:"percent_completed,omitempty"`
	// Completed reports whether the Key Result is completed.
	Completed bool `json:"completed,omitempty"`
	// TaskIDs lists linked task identifiers.
	TaskIDs []StringID `json:"task_ids,omitempty"`
	// SubcategoryIDs lists linked List identifiers.
	SubcategoryIDs []StringID `json:"subcategory_ids,omitempty"`
	// Owners lists users owning the Key Result.
	Owners []User `json:"owners,omitempty"`
	// LastAction holds the most recent progress update note, if present.
	LastAction *KeyResultAction `json:"last_action,omitempty"`
	// StepsStart is the starting value for numeric targets.
	StepsStart *float64 `json:"steps_start,omitempty"`
	// StepsEnd is the target end value.
	StepsEnd *float64 `json:"steps_end,omitempty"`
	// StepsCurrent is the current progress value.
	StepsCurrent *float64 `json:"steps_current,omitempty"`
	// Unit is the display unit (for example, "km", "$").
	Unit string `json:"unit,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

KeyResult represents a ClickUp Goal Key Result (Target).

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Key Result identifier.
- `GoalID` (`StringID`) — tag ``json:"goal_id,omitempty"``: GoalID is the parent Goal identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Key Result name.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the Key Result type ("number", "currency", "boolean", "percentage", "automatic").
- `Creator` (`FlexInt`) — tag ``json:"creator,omitempty"``: Creator is the numeric user ID of the creator.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `GoalPrettyID` (`StringID`) — tag ``json:"goal_pretty_id,omitempty"``: GoalPrettyID is the human-readable Goal ID.
- `PercentCompleted` (`float64`) — tag ``json:"percent_completed,omitempty"``: PercentCompleted is the completion percentage (0..1 or 0..100 depending on endpoint).
- `Completed` (`bool`) — tag ``json:"completed,omitempty"``: Completed reports whether the Key Result is completed.
- `TaskIDs` (`[]StringID`) — tag ``json:"task_ids,omitempty"``: TaskIDs lists linked task identifiers.
- `SubcategoryIDs` (`[]StringID`) — tag ``json:"subcategory_ids,omitempty"``: SubcategoryIDs lists linked List identifiers.
- `Owners` (`[]User`) — tag ``json:"owners,omitempty"``: Owners lists users owning the Key Result.
- `LastAction` (`*KeyResultAction`) — tag ``json:"last_action,omitempty"``: LastAction holds the most recent progress update note, if present.
- `StepsStart` (`*float64`) — tag ``json:"steps_start,omitempty"``: StepsStart is the starting value for numeric targets.
- `StepsEnd` (`*float64`) — tag ``json:"steps_end,omitempty"``: StepsEnd is the target end value.
- `StepsCurrent` (`*float64`) — tag ``json:"steps_current,omitempty"``: StepsCurrent is the current progress value.
- `Unit` (`string`) — tag ``json:"unit,omitempty"``: Unit is the display unit (for example, "km", "$").
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v KeyResult) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes KeyResult, re-emitting any preserved Extra fields.

```go
func (v *KeyResult) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes KeyResult, capturing unknown fields in Extra.

#### `type KeyResultAction` (struct)

```go
type KeyResultAction struct {
	// ID is the action identifier.
	ID StringID `json:"id,omitempty"`
	// KeyResultID is the parent Key Result identifier.
	KeyResultID StringID `json:"key_result_id,omitempty"`
	// UserID is the user who recorded the update.
	UserID FlexInt `json:"userid,omitempty"`
	// DateModified is the update timestamp in milliseconds.
	DateModified EpochMillis `json:"date_modified,omitempty"`
	// StepsTaken is the step delta recorded.
	StepsTaken *float64 `json:"steps_taken,omitempty"`
	// Note is the update note text.
	Note string `json:"note,omitempty"`
	// StepsBefore is the value before the update.
	StepsBefore *float64 `json:"steps_before,omitempty"`
	// StepsBeforeFloat is the floating-point value before the update.
	StepsBeforeFloat *float64 `json:"steps_before_float,omitempty"`
	// StepsCurrent is the value after the update.
	StepsCurrent *float64 `json:"steps_current,omitempty"`
	// StepsCurrentFloat is the floating-point value after the update.
	StepsCurrentFloat *float64 `json:"steps_current_float,omitempty"`
	// StepsTakenFloat is the floating-point step delta recorded.
	StepsTakenFloat *float64 `json:"steps_taken_float,omitempty"`
}
```

KeyResultAction represents the latest progress update on a [KeyResult].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the action identifier.
- `KeyResultID` (`StringID`) — tag ``json:"key_result_id,omitempty"``: KeyResultID is the parent Key Result identifier.
- `UserID` (`FlexInt`) — tag ``json:"userid,omitempty"``: UserID is the user who recorded the update.
- `DateModified` (`EpochMillis`) — tag ``json:"date_modified,omitempty"``: DateModified is the update timestamp in milliseconds.
- `StepsTaken` (`*float64`) — tag ``json:"steps_taken,omitempty"``: StepsTaken is the step delta recorded.
- `Note` (`string`) — tag ``json:"note,omitempty"``: Note is the update note text.
- `StepsBefore` (`*float64`) — tag ``json:"steps_before,omitempty"``: StepsBefore is the value before the update.
- `StepsBeforeFloat` (`*float64`) — tag ``json:"steps_before_float,omitempty"``: StepsBeforeFloat is the floating-point value before the update.
- `StepsCurrent` (`*float64`) — tag ``json:"steps_current,omitempty"``: StepsCurrent is the value after the update.
- `StepsCurrentFloat` (`*float64`) — tag ``json:"steps_current_float,omitempty"``: StepsCurrentFloat is the floating-point value after the update.
- `StepsTakenFloat` (`*float64`) — tag ``json:"steps_taken_float,omitempty"``: StepsTakenFloat is the floating-point step delta recorded.

#### `type KeyResultResponse` (struct)

```go
type KeyResultResponse struct {
	// KeyResult is the ClickUp Key Result.
	KeyResult KeyResult `json:"key_result,omitzero"`
}
```

KeyResultResponse is the envelope returned by Key Result create and update
endpoints.

**Campos:**

- `KeyResult` (`KeyResult`) — tag ``json:"key_result,omitzero"``: KeyResult is the ClickUp Key Result.

#### `type LegacyTaskTimeEntry` (struct)

```go
type LegacyTaskTimeEntry struct {
	// User is the user who tracked the time.
	User User `json:"user,omitzero"`
	// Time is the total duration in milliseconds.
	Time FlexInt `json:"time,omitempty"`
	// Intervals lists individual tracked time intervals.
	Intervals []LegacyTimeInterval `json:"intervals,omitempty"`
}
```

LegacyTaskTimeEntry represents one user's tracked intervals returned by
[TimeTrackingService.ListLegacyTaskTime].

**Campos:**

- `User` (`User`) — tag ``json:"user,omitzero"``: User is the user who tracked the time.
- `Time` (`FlexInt`) — tag ``json:"time,omitempty"``: Time is the total duration in milliseconds.
- `Intervals` (`[]LegacyTimeInterval`) — tag ``json:"intervals,omitempty"``: Intervals lists individual tracked time intervals.

#### `type LegacyTaskTimeResponse` (struct)

```go
type LegacyTaskTimeResponse struct {
	// Data lists legacy tracked time entries grouped by user.
	Data []LegacyTaskTimeEntry `json:"data,omitempty"`
}
```

LegacyTaskTimeResponse is the envelope returned by
[TimeTrackingService.ListLegacyTaskTime].

**Campos:**

- `Data` (`[]LegacyTaskTimeEntry`) — tag ``json:"data,omitempty"``: Data lists legacy tracked time entries grouped by user.

#### `type LegacyTimeInterval` (struct)

```go
type LegacyTimeInterval struct {
	// ID is the interval identifier.
	ID StringID `json:"id,omitempty"`
	// Start is the start timestamp in milliseconds.
	Start EpochMillis `json:"start,omitempty"`
	// End is the end timestamp in milliseconds.
	End EpochMillis `json:"end,omitempty"`
	// Time is the duration in milliseconds.
	Time FlexInt `json:"time,omitempty"`
	// Source is the source client string.
	Source string `json:"source,omitempty"`
	// DateAdded is the creation timestamp in milliseconds.
	DateAdded EpochMillis `json:"date_added,omitempty"`
}
```

LegacyTimeInterval represents one interval in the legacy task time tracking
endpoint (GET /v2/task/{task_id}/time).

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the interval identifier.
- `Start` (`EpochMillis`) — tag ``json:"start,omitempty"``: Start is the start timestamp in milliseconds.
- `End` (`EpochMillis`) — tag ``json:"end,omitempty"``: End is the end timestamp in milliseconds.
- `Time` (`FlexInt`) — tag ``json:"time,omitempty"``: Time is the duration in milliseconds.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source is the source client string.
- `DateAdded` (`EpochMillis`) — tag ``json:"date_added,omitempty"``: DateAdded is the creation timestamp in milliseconds.

#### `type List` (struct)

```go
type List struct {
	// ID is the List identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the List name.
	Name string `json:"name,omitempty"`
	// Orderindex is the List display order.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Content is the List description.
	Content string `json:"content,omitempty"`
	// Status is the List's own status badge, if set.
	Status *Status `json:"status,omitempty"`
	// Priority is the List's priority badge, if set.
	Priority *Priority `json:"priority,omitempty"`
	// Assignee is the List's assignee, if set.
	Assignee *User `json:"assignee,omitempty"`
	// TaskCount is the number of tasks in the List.
	TaskCount FlexInt `json:"task_count,omitempty"`
	// DueDate is the List due date in Unix epoch milliseconds.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// DueDateTime reports whether DueDate includes a specific time of day.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// StartDate is the List start date in Unix epoch milliseconds.
	StartDate EpochMillis `json:"start_date,omitempty"`
	// StartDateTime reports whether StartDate includes a specific time of day.
	StartDateTime *bool `json:"start_date_time,omitempty"`
	// Folder references the parent Folder.
	Folder FolderRef `json:"folder,omitzero"`
	// Space references the parent Space.
	Space SpaceRef `json:"space,omitzero"`
	// InboundAddress is the email-to-list address, if enabled.
	InboundAddress string `json:"inbound_address,omitempty"`
	// Archived reports whether the List is archived.
	Archived bool `json:"archived,omitempty"`
	// Deleted reports whether the List is deleted.
	Deleted bool `json:"deleted,omitempty"`
	// OverrideStatuses reports whether the List overrides Folder/Space statuses.
	OverrideStatuses bool `json:"override_statuses,omitempty"`
	// Statuses lists workflow statuses configured on the List.
	Statuses []Status `json:"statuses,omitempty"`
	// PermissionLevel is the caller's permission level on the List.
	PermissionLevel string `json:"permission_level,omitempty"`
	// StatusGroup is the status group identifier on lists created from templates.
	StatusGroup StringID `json:"status_group,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

List represents a ClickUp List inside a Folder or directly under a Space.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the List identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the List name.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the List display order.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the List description.
- `Status` (`*Status`) — tag ``json:"status,omitempty"``: Status is the List's own status badge, if set.
- `Priority` (`*Priority`) — tag ``json:"priority,omitempty"``: Priority is the List's priority badge, if set.
- `Assignee` (`*User`) — tag ``json:"assignee,omitempty"``: Assignee is the List's assignee, if set.
- `TaskCount` (`FlexInt`) — tag ``json:"task_count,omitempty"``: TaskCount is the number of tasks in the List.
- `DueDate` (`EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the List due date in Unix epoch milliseconds.
- `DueDateTime` (`*bool`) — tag ``json:"due_date_time,omitempty"``: DueDateTime reports whether DueDate includes a specific time of day.
- `StartDate` (`EpochMillis`) — tag ``json:"start_date,omitempty"``: StartDate is the List start date in Unix epoch milliseconds.
- `StartDateTime` (`*bool`) — tag ``json:"start_date_time,omitempty"``: StartDateTime reports whether StartDate includes a specific time of day.
- `Folder` (`FolderRef`) — tag ``json:"folder,omitzero"``: Folder references the parent Folder.
- `Space` (`SpaceRef`) — tag ``json:"space,omitzero"``: Space references the parent Space.
- `InboundAddress` (`string`) — tag ``json:"inbound_address,omitempty"``: InboundAddress is the email-to-list address, if enabled.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the List is archived.
- `Deleted` (`bool`) — tag ``json:"deleted,omitempty"``: Deleted reports whether the List is deleted.
- `OverrideStatuses` (`bool`) — tag ``json:"override_statuses,omitempty"``: OverrideStatuses reports whether the List overrides Folder/Space statuses.
- `Statuses` (`[]Status`) — tag ``json:"statuses,omitempty"``: Statuses lists workflow statuses configured on the List.
- `PermissionLevel` (`string`) — tag ``json:"permission_level,omitempty"``: PermissionLevel is the caller's permission level on the List.
- `StatusGroup` (`StringID`) — tag ``json:"status_group,omitempty"``: StatusGroup is the status group identifier on lists created from templates.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v List) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes List, re-emitting any preserved Extra fields.

```go
func (v *List) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes List, capturing unknown fields in Extra.

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// Limit is the maximum number of items requested per page. Zero uses the
	// server default.
	Limit int
	// Cursor is the opaque pagination cursor from a previous response.
	Cursor string
}
```

ListOptions configures opaque cursor pagination for ClickUp API v3 endpoints.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of items requested per page. Zero uses the
- `Cursor` (`string`): Cursor is the opaque pagination cursor from a previous response.

#### `type ListRef` (struct)

```go
type ListRef struct {
	// ID is the List identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the List name, when included.
	Name string `json:"name,omitempty"`
	// Access reports whether the caller has access to the List.
	Access *bool `json:"access,omitempty"`
}
```

ListRef is a lightweight reference to a ClickUp List embedded in Tasks.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the List identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the List name, when included.
- `Access` (`*bool`) — tag ``json:"access,omitempty"``: Access reports whether the caller has access to the List.

#### `type ListResponse` (struct)

```go
type ListResponse struct {
	// ID is the created List identifier.
	ID StringID `json:"id,omitempty"`
	// List is the created ClickUp List.
	List List `json:"list,omitzero"`
}
```

ListResponse is the envelope returned by List template creation endpoints.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the created List identifier.
- `List` (`List`) — tag ``json:"list,omitzero"``: List is the created ClickUp List.

#### `type ListTemplateOptions` (struct)

```go
type ListTemplateOptions struct {
	// ReturnImmediately returns before async template population completes.
	ReturnImmediately *bool `json:"return_immediately,omitempty"`
	// Content sets the List description.
	Content *string `json:"content,omitempty"`
	// TimeEstimate copies time estimates when true.
	TimeEstimate *bool `json:"time_estimate,omitempty"`
	// Automation copies automations when true.
	Automation *bool `json:"automation,omitempty"`
	// IncludeViews copies views when true.
	IncludeViews *bool `json:"include_views,omitempty"`
	// OldDueDate preserves original due dates when true.
	OldDueDate *bool `json:"old_due_date,omitempty"`
	// OldStartDate preserves original start dates when true.
	OldStartDate *bool `json:"old_start_date,omitempty"`
	// OldFollowers preserves watchers when true.
	OldFollowers *bool `json:"old_followers,omitempty"`
	// CommentAttachments copies comment attachments when true.
	CommentAttachments *bool `json:"comment_attachments,omitempty"`
	// RecurSettings copies recurrence settings when true.
	RecurSettings *bool `json:"recur_settings,omitempty"`
	// OldTags copies tags when true.
	OldTags *bool `json:"old_tags,omitempty"`
	// OldStatuses copies statuses when true.
	OldStatuses *bool `json:"old_statuses,omitempty"`
	// Subtasks copies subtasks when true.
	Subtasks *bool `json:"subtasks,omitempty"`
	// CustomType copies custom task types when true.
	CustomType *bool `json:"custom_type,omitempty"`
	// OldAssignees copies assignees when true.
	OldAssignees *bool `json:"old_assignees,omitempty"`
	// Attachments copies attachments when true.
	Attachments *bool `json:"attachments,omitempty"`
	// Comment copies comments when true.
	Comment *bool `json:"comment,omitempty"`
	// OldStatus copies task statuses when true.
	OldStatus *bool `json:"old_status,omitempty"`
	// ExternalDependencies copies external dependencies when true.
	ExternalDependencies *bool `json:"external_dependencies,omitempty"`
	// InternalDependencies copies internal dependencies when true.
	InternalDependencies *bool `json:"internal_dependencies,omitempty"`
	// Priority copies priorities when true.
	Priority *bool `json:"priority,omitempty"`
	// CustomFields copies custom fields when true.
	CustomFields *bool `json:"custom_fields,omitempty"`
	// OldChecklists copies checklists when true.
	OldChecklists *bool `json:"old_checklists,omitempty"`
	// Relationships copies relationships when true.
	Relationships *bool `json:"relationships,omitempty"`
	// OldSubtaskAssignees copies subtask assignees when true.
	OldSubtaskAssignees *bool `json:"old_subtask_assignees,omitempty"`
	// StartDate sets the new start date.
	StartDate *string `json:"start_date,omitempty"`
	// DueDate sets the new due date.
	DueDate *string `json:"due_date,omitempty"`
	// RemapStartDate remaps start dates relative to the new date when true.
	RemapStartDate *bool `json:"remap_start_date,omitempty"`
	// SkipWeekends skips weekends when remapping dates.
	SkipWeekends *bool `json:"skip_weekends,omitempty"`
	// Archived sets archive behavior (1=include, 2=exclude).
	Archived *int64 `json:"archived,omitempty"`
}
```

ListTemplateOptions configures template creation options for creating a List
from a template.

**Campos:**

- `ReturnImmediately` (`*bool`) — tag ``json:"return_immediately,omitempty"``: ReturnImmediately returns before async template population completes.
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content sets the List description.
- `TimeEstimate` (`*bool`) — tag ``json:"time_estimate,omitempty"``: TimeEstimate copies time estimates when true.
- `Automation` (`*bool`) — tag ``json:"automation,omitempty"``: Automation copies automations when true.
- `IncludeViews` (`*bool`) — tag ``json:"include_views,omitempty"``: IncludeViews copies views when true.
- `OldDueDate` (`*bool`) — tag ``json:"old_due_date,omitempty"``: OldDueDate preserves original due dates when true.
- `OldStartDate` (`*bool`) — tag ``json:"old_start_date,omitempty"``: OldStartDate preserves original start dates when true.
- `OldFollowers` (`*bool`) — tag ``json:"old_followers,omitempty"``: OldFollowers preserves watchers when true.
- `CommentAttachments` (`*bool`) — tag ``json:"comment_attachments,omitempty"``: CommentAttachments copies comment attachments when true.
- `RecurSettings` (`*bool`) — tag ``json:"recur_settings,omitempty"``: RecurSettings copies recurrence settings when true.
- `OldTags` (`*bool`) — tag ``json:"old_tags,omitempty"``: OldTags copies tags when true.
- `OldStatuses` (`*bool`) — tag ``json:"old_statuses,omitempty"``: OldStatuses copies statuses when true.
- `Subtasks` (`*bool`) — tag ``json:"subtasks,omitempty"``: Subtasks copies subtasks when true.
- `CustomType` (`*bool`) — tag ``json:"custom_type,omitempty"``: CustomType copies custom task types when true.
- `OldAssignees` (`*bool`) — tag ``json:"old_assignees,omitempty"``: OldAssignees copies assignees when true.
- `Attachments` (`*bool`) — tag ``json:"attachments,omitempty"``: Attachments copies attachments when true.
- `Comment` (`*bool`) — tag ``json:"comment,omitempty"``: Comment copies comments when true.
- `OldStatus` (`*bool`) — tag ``json:"old_status,omitempty"``: OldStatus copies task statuses when true.
- `ExternalDependencies` (`*bool`) — tag ``json:"external_dependencies,omitempty"``: ExternalDependencies copies external dependencies when true.
- `InternalDependencies` (`*bool`) — tag ``json:"internal_dependencies,omitempty"``: InternalDependencies copies internal dependencies when true.
- `Priority` (`*bool`) — tag ``json:"priority,omitempty"``: Priority copies priorities when true.
- `CustomFields` (`*bool`) — tag ``json:"custom_fields,omitempty"``: CustomFields copies custom fields when true.
- `OldChecklists` (`*bool`) — tag ``json:"old_checklists,omitempty"``: OldChecklists copies checklists when true.
- `Relationships` (`*bool`) — tag ``json:"relationships,omitempty"``: Relationships copies relationships when true.
- `OldSubtaskAssignees` (`*bool`) — tag ``json:"old_subtask_assignees,omitempty"``: OldSubtaskAssignees copies subtask assignees when true.
- `StartDate` (`*string`) — tag ``json:"start_date,omitempty"``: StartDate sets the new start date.
- `DueDate` (`*string`) — tag ``json:"due_date,omitempty"``: DueDate sets the new due date.
- `RemapStartDate` (`*bool`) — tag ``json:"remap_start_date,omitempty"``: RemapStartDate remaps start dates relative to the new date when true.
- `SkipWeekends` (`*bool`) — tag ``json:"skip_weekends,omitempty"``: SkipWeekends skips weekends when remapping dates.
- `Archived` (`*int64`) — tag ``json:"archived,omitempty"``: Archived sets archive behavior (1=include, 2=exclude).

#### `type ListsCreateFromFolderTemplateRequest` (struct)

```go
type ListsCreateFromFolderTemplateRequest struct {
	// Name: Name of the new List
	Name string `json:"name,omitempty"`
	// Options configures which template fields are copied.
	Options *ListTemplateOptions `json:"options,omitempty"`
}
```

ListsCreateFromFolderTemplateRequest represents a ClickUp API Lists object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: Name of the new List
- `Options` (`*ListTemplateOptions`) — tag ``json:"options,omitempty"``: Options configures which template fields are copied.

#### `type ListsCreateFromSpaceTemplateRequest` (struct)

```go
type ListsCreateFromSpaceTemplateRequest struct {
	// Name: Name of the new List
	Name string `json:"name,omitempty"`
	// Options: Options for creating the List
	Options ListsCreateFromSpaceTemplateRequestOptions `json:"options,omitzero"`
}
```

ListsCreateFromSpaceTemplateRequest represents a ClickUp API Lists object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: Name of the new List
- `Options` (`ListsCreateFromSpaceTemplateRequestOptions`) — tag ``json:"options,omitzero"``: Options: Options for creating the List

#### `type ListsCreateFromSpaceTemplateRequestOptions` (struct)

```go
type ListsCreateFromSpaceTemplateRequestOptions struct {
	// ReturnImmediately: Flag if newly created Object ID should be returned without waiting for the asset itself and all its nested assets to ...
	ReturnImmediately *bool `json:"return_immediately,omitempty"`
	// Content: List description
	Content *string `json:"content,omitempty"`
	// TimeEstimate: Include time (hours, minutes and seconds)
	TimeEstimate *float64 `json:"time_estimate,omitempty"`
	// Automation: Import automation settings
	Automation *bool `json:"automation,omitempty"`
	// IncludeViews: Import views
	IncludeViews *bool `json:"include_views,omitempty"`
	// OldDueDate: Import tasks' due dates
	OldDueDate *bool `json:"old_due_date,omitempty"`
	// OldStartDate: Import tasks' start dates
	OldStartDate *bool `json:"old_start_date,omitempty"`
	// OldFollowers: Import tasks' watchers
	OldFollowers *bool `json:"old_followers,omitempty"`
	// CommentAttachments: Import tasks' comment attachments
	CommentAttachments *bool `json:"comment_attachments,omitempty"`
	// RecurSettings: Import tasks' recurring settings
	RecurSettings *bool `json:"recur_settings,omitempty"`
	// OldTags: Import tasks' tags
	OldTags *bool `json:"old_tags,omitempty"`
	// OldStatuses: Import tasks' status settings
	OldStatuses *bool `json:"old_statuses,omitempty"`
	// Subtasks: Import tasks' subtasks
	Subtasks *bool `json:"subtasks,omitempty"`
	// CustomType: Import tasks' task types
	CustomType *bool `json:"custom_type,omitempty"`
	// OldAssignees: Import tasks' assignees
	OldAssignees *bool `json:"old_assignees,omitempty"`
	// Attachments: Import tasks' attachments
	Attachments *bool `json:"attachments,omitempty"`
	// Comment: Import tasks' comments
	Comment *bool `json:"comment,omitempty"`
	// OldStatus: Import tasks' current statuses
	OldStatus *bool `json:"old_status,omitempty"`
	// ExternalDependencies: Import tasks' external dependencies
	ExternalDependencies *bool `json:"external_dependencies,omitempty"`
	// InternalDependencies: Import tasks' internal dependencies
	InternalDependencies *bool `json:"internal_dependencies,omitempty"`
	// Priority: Import tasks' priorities
	Priority *bool `json:"priority,omitempty"`
	// CustomFields: Import tasks' Custom Fields
	CustomFields *bool `json:"custom_fields,omitempty"`
	// OldChecklists: Import tasks' checklists
	OldChecklists *bool `json:"old_checklists,omitempty"`
	// Relationships: Import tasks' relationships
	Relationships *bool `json:"relationships,omitempty"`
	// OldSubtaskAssignees: Import tasks' subtask assignees
	OldSubtaskAssignees *bool `json:"old_subtask_assignees,omitempty"`
	// StartDate: Project start date for remapping dates
	StartDate *EpochMillis `json:"start_date,omitempty"`
	// DueDate: Project due date for remapping dates
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// RemapStartDate: Remap start dates
	RemapStartDate *bool `json:"remap_start_date,omitempty"`
	// SkipWeekends: Skip weekends when remapping dates
	SkipWeekends *bool `json:"skip_weekends,omitempty"`
	// Archived: Include archived tasks
	Archived *int64 `json:"archived,omitempty"`
}
```

ListsCreateFromSpaceTemplateRequestOptions represents a ClickUp API Lists object.

**Campos:**

- `ReturnImmediately` (`*bool`) — tag ``json:"return_immediately,omitempty"``: ReturnImmediately: Flag if newly created Object ID should be returned without waiting for the asset itself and all its nested assets to ...
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content: List description
- `TimeEstimate` (`*float64`) — tag ``json:"time_estimate,omitempty"``: TimeEstimate: Include time (hours, minutes and seconds)
- `Automation` (`*bool`) — tag ``json:"automation,omitempty"``: Automation: Import automation settings
- `IncludeViews` (`*bool`) — tag ``json:"include_views,omitempty"``: IncludeViews: Import views
- `OldDueDate` (`*bool`) — tag ``json:"old_due_date,omitempty"``: OldDueDate: Import tasks' due dates
- `OldStartDate` (`*bool`) — tag ``json:"old_start_date,omitempty"``: OldStartDate: Import tasks' start dates
- `OldFollowers` (`*bool`) — tag ``json:"old_followers,omitempty"``: OldFollowers: Import tasks' watchers
- `CommentAttachments` (`*bool`) — tag ``json:"comment_attachments,omitempty"``: CommentAttachments: Import tasks' comment attachments
- `RecurSettings` (`*bool`) — tag ``json:"recur_settings,omitempty"``: RecurSettings: Import tasks' recurring settings
- `OldTags` (`*bool`) — tag ``json:"old_tags,omitempty"``: OldTags: Import tasks' tags
- `OldStatuses` (`*bool`) — tag ``json:"old_statuses,omitempty"``: OldStatuses: Import tasks' status settings
- `Subtasks` (`*bool`) — tag ``json:"subtasks,omitempty"``: Subtasks: Import tasks' subtasks
- `CustomType` (`*bool`) — tag ``json:"custom_type,omitempty"``: CustomType: Import tasks' task types
- `OldAssignees` (`*bool`) — tag ``json:"old_assignees,omitempty"``: OldAssignees: Import tasks' assignees
- `Attachments` (`*bool`) — tag ``json:"attachments,omitempty"``: Attachments: Import tasks' attachments
- `Comment` (`*bool`) — tag ``json:"comment,omitempty"``: Comment: Import tasks' comments
- `OldStatus` (`*bool`) — tag ``json:"old_status,omitempty"``: OldStatus: Import tasks' current statuses
- `ExternalDependencies` (`*bool`) — tag ``json:"external_dependencies,omitempty"``: ExternalDependencies: Import tasks' external dependencies
- `InternalDependencies` (`*bool`) — tag ``json:"internal_dependencies,omitempty"``: InternalDependencies: Import tasks' internal dependencies
- `Priority` (`*bool`) — tag ``json:"priority,omitempty"``: Priority: Import tasks' priorities
- `CustomFields` (`*bool`) — tag ``json:"custom_fields,omitempty"``: CustomFields: Import tasks' Custom Fields
- `OldChecklists` (`*bool`) — tag ``json:"old_checklists,omitempty"``: OldChecklists: Import tasks' checklists
- `Relationships` (`*bool`) — tag ``json:"relationships,omitempty"``: Relationships: Import tasks' relationships
- `OldSubtaskAssignees` (`*bool`) — tag ``json:"old_subtask_assignees,omitempty"``: OldSubtaskAssignees: Import tasks' subtask assignees
- `StartDate` (`*EpochMillis`) — tag ``json:"start_date,omitempty"``: StartDate: Project start date for remapping dates
- `DueDate` (`*EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate: Project due date for remapping dates
- `RemapStartDate` (`*bool`) — tag ``json:"remap_start_date,omitempty"``: RemapStartDate: Remap start dates
- `SkipWeekends` (`*bool`) — tag ``json:"skip_weekends,omitempty"``: SkipWeekends: Skip weekends when remapping dates
- `Archived` (`*int64`) — tag ``json:"archived,omitempty"``: Archived: Include archived tasks

#### `type ListsCreateRequest` (struct)

```go
type ListsCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Content is the content field.
	Content *string `json:"content,omitempty"`
	// MarkdownContent: Use `markdown_content` instead of `content` to format your List description.
	MarkdownContent *string `json:"markdown_content,omitempty"`
	// DueDate is the due_date field.
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// DueDateTime is the due_date_time field.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// Priority is the priority field.
	Priority *int64 `json:"priority,omitempty"`
	// Assignee: Include a `user_id` to assign this List.
	Assignee *int64 `json:"assignee,omitempty"`
	// Status: **Status** refers to the List color rather than the task Statuses available in the List.
	Status *string `json:"status,omitempty"`
}
```

ListsCreateRequest represents a ClickUp API Lists object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content is the content field.
- `MarkdownContent` (`*string`) — tag ``json:"markdown_content,omitempty"``: MarkdownContent: Use `markdown_content` instead of `content` to format your List description.
- `DueDate` (`*EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the due_date field.
- `DueDateTime` (`*bool`) — tag ``json:"due_date_time,omitempty"``: DueDateTime is the due_date_time field.
- `Priority` (`*int64`) — tag ``json:"priority,omitempty"``: Priority is the priority field.
- `Assignee` (`*int64`) — tag ``json:"assignee,omitempty"``: Assignee: Include a `user_id` to assign this List.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status: **Status** refers to the List color rather than the task Statuses available in the List.

#### `type ListsListFolderlessOptions` (struct)

```go
type ListsListFolderlessOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
}
```

ListsListFolderlessOptions holds optional query parameters for [ListsService.ListFolderless].

**Campos:**

- `Archived` (`*bool`): Archived sets the archived query parameter.

#### `type ListsListOptions` (struct)

```go
type ListsListOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
}
```

ListsListOptions holds optional query parameters for [ListsService.List].

**Campos:**

- `Archived` (`*bool`): Archived sets the archived query parameter.

#### `type ListsListResponse` (struct)

```go
type ListsListResponse struct {
	// Lists lists ClickUp Lists.
	Lists []List `json:"lists,omitempty"`
}
```

ListsListResponse is the envelope returned by [ListsService.List] and
[ListsService.ListFolderless].

**Campos:**

- `Lists` (`[]List`) — tag ``json:"lists,omitempty"``: Lists lists ClickUp Lists.

#### `type ListsService` (struct)

```go
type ListsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

ListsService provides operations for ClickUp Lists endpoints.

**Métodos:**

```go
func (s *ListsService) AddTask(ctx context.Context, listID string, taskID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `taskID string`
- **Retornos:** `*Response`, `error`

AddTask calls POST /v2/list/{list_id}/task/{task_id} (Add Task To List).

```go
func (s *ListsService) Create(ctx context.Context, folderID string, req ListsCreateRequest) (List, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `req ListsCreateRequest`
- **Retornos:** `List`, `*Response`, `error`

Create calls POST /v2/folder/{folder_id}/list (Create List).

```go
func (s *ListsService) CreateFolderless(ctx context.Context, spaceID string, req ListsCreateRequest) (List, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `req ListsCreateRequest`
- **Retornos:** `List`, `*Response`, `error`

CreateFolderless calls POST /v2/space/{space_id}/list (Create Folderless List).

```go
func (s *ListsService) CreateFromFolderTemplate(ctx context.Context, folderID string, templateID string, req ListsCreateFromFolderTemplateRequest) (ListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `templateID string`, `req ListsCreateFromFolderTemplateRequest`
- **Retornos:** `ListResponse`, `*Response`, `error`

CreateFromFolderTemplate calls POST /v2/folder/{folder_id}/list_template/{template_id} (Create List From Template in Folder).

```go
func (s *ListsService) CreateFromSpaceTemplate(ctx context.Context, spaceID string, templateID string, req ListsCreateFromSpaceTemplateRequest) (ListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `templateID string`, `req ListsCreateFromSpaceTemplateRequest`
- **Retornos:** `ListResponse`, `*Response`, `error`

CreateFromSpaceTemplate calls POST /v2/space/{space_id}/list_template/{template_id} (Create List From Template in Space).

```go
func (s *ListsService) Delete(ctx context.Context, listID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/list/{list_id} (Delete List).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ListsService) Get(ctx context.Context, listID string) (List, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`
- **Retornos:** `List`, `*Response`, `error`

Get calls GET /v2/list/{list_id} (Get List).

```go
func (s *ListsService) List(ctx context.Context, folderID string, opts *ListsListOptions) (ListsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `opts *ListsListOptions`
- **Retornos:** `ListsListResponse`, `*Response`, `error`

List calls GET /v2/folder/{folder_id}/list (Get Lists).

```go
func (s *ListsService) ListFolderless(ctx context.Context, spaceID string, opts *ListsListFolderlessOptions) (ListsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `opts *ListsListFolderlessOptions`
- **Retornos:** `ListsListResponse`, `*Response`, `error`

ListFolderless calls GET /v2/space/{space_id}/list (Get Folderless Lists).

```go
func (s *ListsService) Members(ctx context.Context, listID string) (MembersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`
- **Retornos:** `MembersResponse`, `*Response`, `error`

Members calls GET /v2/list/{list_id}/member (Get List Members).

```go
func (s *ListsService) RemoveTask(ctx context.Context, listID string, taskID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `taskID string`
- **Retornos:** `*Response`, `error`

RemoveTask calls DELETE /v2/list/{list_id}/task/{task_id} (Remove Task From List).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ListsService) Update(ctx context.Context, listID string, req ListsUpdateRequest) (List, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `req ListsUpdateRequest`
- **Retornos:** `List`, `*Response`, `error`

Update calls PUT /v2/list/{list_id} (Update List).

#### `type ListsUpdateRequest` (struct)

```go
type ListsUpdateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Content is the content field.
	Content *string `json:"content,omitempty"`
	// MarkdownContent: Use `markdown_content` instead of `content` to format your List description.
	MarkdownContent *string `json:"markdown_content,omitempty"`
	// DueDate is the due_date field.
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// DueDateTime is the due_date_time field.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// Priority is the priority field.
	Priority *int64 `json:"priority,omitempty"`
	// Assignee is the assignee field.
	Assignee *string `json:"assignee,omitempty"`
	// Status: **Status** refers to the List color rather than the task Statuses available in the List.
	Status *string `json:"status,omitempty"`
	// UnsetStatus: By default, this is `false.` To remove the List color use `unset_status: true`.
	UnsetStatus *bool `json:"unset_status,omitempty"`
}
```

ListsUpdateRequest represents a ClickUp API Lists object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content is the content field.
- `MarkdownContent` (`*string`) — tag ``json:"markdown_content,omitempty"``: MarkdownContent: Use `markdown_content` instead of `content` to format your List description.
- `DueDate` (`*EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the due_date field.
- `DueDateTime` (`*bool`) — tag ``json:"due_date_time,omitempty"``: DueDateTime is the due_date_time field.
- `Priority` (`*int64`) — tag ``json:"priority,omitempty"``: Priority is the priority field.
- `Assignee` (`*string`) — tag ``json:"assignee,omitempty"``: Assignee is the assignee field.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status: **Status** refers to the List color rather than the task Statuses available in the List.
- `UnsetStatus` (`*bool`) — tag ``json:"unset_status,omitempty"``: UnsetStatus: By default, this is `false.` To remove the List color use `unset_status: true`.

#### `type Member` (struct)

```go
type Member struct {
	// User is the member's ClickUp user profile.
	User User `json:"user,omitzero"`
	// InvitedBy is the user who invited this member, when available.
	InvitedBy *User `json:"invited_by,omitempty"`
	// ID is populated on flat member list endpoints (such as GetTaskMembers and
	// GetListMembers) that return user fields directly on the item.
	ID StringID `json:"id,omitempty"`
	// Username is populated on flat member list endpoints.
	Username string `json:"username,omitempty"`
	// Email is populated on flat member list endpoints.
	Email string `json:"email,omitempty"`
	// Color is populated on flat member list endpoints.
	Color string `json:"color,omitempty"`
	// Initials is populated on flat member list endpoints.
	Initials string `json:"initials,omitempty"`
	// ProfilePicture is populated on flat member list endpoints.
	ProfilePicture string `json:"profilePicture,omitempty"`
	// ProfileInfo is optional profile metadata on flat member list endpoints.
	ProfileInfo *MemberProfileInfo `json:"profileInfo,omitempty"`
	// CanSeeTimeSpent reports whether the member/guest can view tracked time.
	CanSeeTimeSpent *bool `json:"can_see_time_spent,omitempty"`
	// CanSeeTimeEstimated reports whether the member/guest can view time estimates.
	CanSeeTimeEstimated *bool `json:"can_see_time_estimated,omitempty"`
	// CanEditTags reports whether the member/guest can edit tags.
	CanEditTags *bool `json:"can_edit_tags,omitempty"`
	// CanCreateViews reports whether the member/guest can create views.
	CanCreateViews *bool `json:"can_create_views,omitempty"`
	// CanSeePointsEstimated reports whether the member/guest can view sprint points.
	CanSeePointsEstimated *bool `json:"can_see_points_estimated,omitempty"`
	// IsCreator reports whether the member created the parent Goal.
	IsCreator *bool `json:"isCreator,omitempty"`
	// PermissionLevel is the member's permission level on the Goal or Folder.
	PermissionLevel string `json:"permission_level,omitempty"`
	// DateAdded is the timestamp when the member was added in milliseconds.
	DateAdded EpochMillis `json:"date_added,omitempty"`
	// AddedBy is the user ID that added this member.
	AddedBy FlexInt `json:"added_by,omitempty"`
	// Shared holds resources shared with this member when applicable.
	Shared *GuestShared `json:"shared,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Member represents a Workspace, Space, List, or Task member entry.

**Campos:**

- `User` (`User`) — tag ``json:"user,omitzero"``: User is the member's ClickUp user profile.
- `InvitedBy` (`*User`) — tag ``json:"invited_by,omitempty"``: InvitedBy is the user who invited this member, when available.
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is populated on flat member list endpoints (such as GetTaskMembers and
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is populated on flat member list endpoints.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is populated on flat member list endpoints.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is populated on flat member list endpoints.
- `Initials` (`string`) — tag ``json:"initials,omitempty"``: Initials is populated on flat member list endpoints.
- `ProfilePicture` (`string`) — tag ``json:"profilePicture,omitempty"``: ProfilePicture is populated on flat member list endpoints.
- `ProfileInfo` (`*MemberProfileInfo`) — tag ``json:"profileInfo,omitempty"``: ProfileInfo is optional profile metadata on flat member list endpoints.
- `CanSeeTimeSpent` (`*bool`) — tag ``json:"can_see_time_spent,omitempty"``: CanSeeTimeSpent reports whether the member/guest can view tracked time.
- `CanSeeTimeEstimated` (`*bool`) — tag ``json:"can_see_time_estimated,omitempty"``: CanSeeTimeEstimated reports whether the member/guest can view time estimates.
- `CanEditTags` (`*bool`) — tag ``json:"can_edit_tags,omitempty"``: CanEditTags reports whether the member/guest can edit tags.
- `CanCreateViews` (`*bool`) — tag ``json:"can_create_views,omitempty"``: CanCreateViews reports whether the member/guest can create views.
- `CanSeePointsEstimated` (`*bool`) — tag ``json:"can_see_points_estimated,omitempty"``: CanSeePointsEstimated reports whether the member/guest can view sprint points.
- `IsCreator` (`*bool`) — tag ``json:"isCreator,omitempty"``: IsCreator reports whether the member created the parent Goal.
- `PermissionLevel` (`string`) — tag ``json:"permission_level,omitempty"``: PermissionLevel is the member's permission level on the Goal or Folder.
- `DateAdded` (`EpochMillis`) — tag ``json:"date_added,omitempty"``: DateAdded is the timestamp when the member was added in milliseconds.
- `AddedBy` (`FlexInt`) — tag ``json:"added_by,omitempty"``: AddedBy is the user ID that added this member.
- `Shared` (`*GuestShared`) — tag ``json:"shared,omitempty"``: Shared holds resources shared with this member when applicable.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Member) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Member, re-emitting any preserved Extra fields.

```go
func (v *Member) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Member, capturing unknown fields in Extra.

#### `type MemberProfileInfo` (struct)

```go
type MemberProfileInfo struct {
	// DisplayProfile is the display profile string.
	DisplayProfile string `json:"display_profile,omitempty"`
	// VerifiedAmbassador reports whether the user is a verified ambassador.
	VerifiedAmbassador string `json:"verified_ambassador,omitempty"`
	// VerifiedConsultant reports whether the user is a verified consultant.
	VerifiedConsultant string `json:"verified_consultant,omitempty"`
	// TopTierUser reports top-tier user badge status.
	TopTierUser string `json:"top_tier_user,omitempty"`
	// ViewedVerifiedAmbassador reports ambassador badge view status.
	ViewedVerifiedAmbassador string `json:"viewed_verified_ambassador,omitempty"`
	// ViewedVerifiedConsultant reports consultant badge view status.
	ViewedVerifiedConsultant string `json:"viewed_verified_consultant,omitempty"`
	// ViewedTopTierUser reports top-tier badge view status.
	ViewedTopTierUser string `json:"viewed_top_tier_user,omitempty"`
}
```

MemberProfileInfo holds display profile preferences returned on task/list
member listings.

**Campos:**

- `DisplayProfile` (`string`) — tag ``json:"display_profile,omitempty"``: DisplayProfile is the display profile string.
- `VerifiedAmbassador` (`string`) — tag ``json:"verified_ambassador,omitempty"``: VerifiedAmbassador reports whether the user is a verified ambassador.
- `VerifiedConsultant` (`string`) — tag ``json:"verified_consultant,omitempty"``: VerifiedConsultant reports whether the user is a verified consultant.
- `TopTierUser` (`string`) — tag ``json:"top_tier_user,omitempty"``: TopTierUser reports top-tier user badge status.
- `ViewedVerifiedAmbassador` (`string`) — tag ``json:"viewed_verified_ambassador,omitempty"``: ViewedVerifiedAmbassador reports ambassador badge view status.
- `ViewedVerifiedConsultant` (`string`) — tag ``json:"viewed_verified_consultant,omitempty"``: ViewedVerifiedConsultant reports consultant badge view status.
- `ViewedTopTierUser` (`string`) — tag ``json:"viewed_top_tier_user,omitempty"``: ViewedTopTierUser reports top-tier badge view status.

#### `type MemberResponse` (struct)

```go
type MemberResponse struct {
	// Member is the Workspace member record.
	Member Member `json:"member,omitzero"`
}
```

MemberResponse is the envelope returned by [UsersService.Get] and
[UsersService.Update].

**Campos:**

- `Member` (`Member`) — tag ``json:"member,omitzero"``: Member is the Workspace member record.

#### `type MembersResponse` (struct)

```go
type MembersResponse struct {
	// Members lists members with access to the List or Task.
	Members []Member `json:"members,omitempty"`
}
```

MembersResponse is the envelope returned by [ListsService.Members] and
[TasksService.Members].

**Campos:**

- `Members` (`[]Member`) — tag ``json:"members,omitempty"``: Members lists members with access to the List or Task.

#### `type Nullable` (struct)

```go
type Nullable[T any] struct {
	// Value holds the inner value when Set is true and Null is false.
	Value T
	// Set reports whether this field was explicitly populated (either to a value
	// or to JSON null).
	Set bool
	// Null reports whether this field was explicitly set to JSON null.
	Null bool
}
```

Nullable models a three-state optional JSON field: omitted (zero value,
Set=false), explicit JSON null (Set=true, Null=true), or a concrete value
(Set=true, Null=false). Use struct tag `json:"field,omitzero"` so unset
values are omitted while explicit nulls are serialized as `"field": null`.

**Campos:**

- `Value` (`T`): Value holds the inner value when Set is true and Null is false.
- `Set` (`bool`): Set reports whether this field was explicitly populated (either to a value
- `Null` (`bool`): Null reports whether this field was explicitly set to JSON null.

**Construtores:**

```go
func Null[T any]() Nullable[T]
```

- **Retornos:** `Nullable[T]`

Null returns a [Nullable] explicitly set to JSON null.

```go
func Some[T any](v T) Nullable[T]
```

- **Parâmetros:** `v T`
- **Retornos:** `Nullable[T]`

Some returns a [Nullable] set to value v.

**Métodos:**

```go
func (n Nullable[T]) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether n is unset, enabling `json:",omitzero"` to omit unset
fields while preserving explicit nulls.

```go
func (n Nullable[T]) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes n as JSON null when unset or Null, or marshals Value.

```go
func (n *Nullable[T]) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes JSON null or a concrete value into n.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client] created by [NewClient] or [NewClientFromEnv].

**Construtores:**

```go
func WithAuth(auth Authenticator) Option
```

- **Parâmetros:** `auth Authenticator`
- **Retornos:** `Option`

WithAuth sets a custom [Authenticator] applied to every outgoing request
attempt.

```go
func WithBaseURL(rawURL string) Option
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `Option`

WithBaseURL overrides the API base URL. Only HTTPS URLs are accepted, except
for loopback addresses (localhost, 127.0.0.0/8, ::1), where HTTP is allowed.
Userinfo, query strings, and fragments are rejected.

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient sets the [*http.Client] used as the base for API requests.
[NewClient] copies the struct so the caller's [*http.Client] is never mutated.
The copy keeps Transport and Jar, but its Timeout and CheckRedirect are
replaced: use [WithTimeout] to change the time limit.

```go
func WithHeader(name, value string) Option
```

- **Parâmetros:** `name string`, `value string`
- **Retornos:** `Option`

WithHeader adds a default header sent on every outgoing request. It rejects
invalid header names or values as well as Authorization, Host, and
Content-Length.

```go
func WithLogger(logger *slog.Logger) Option
```

- **Parâmetros:** `logger *slog.Logger`
- **Retornos:** `Option`

WithLogger configures an [*slog.Logger] that receives Debug-level request
summaries without headers, bodies, or query strings.

```go
func WithMaxResponseBytes(n int64) Option
```

- **Parâmetros:** `n int64`
- **Retornos:** `Option`

WithMaxResponseBytes sets the maximum number of bytes read from an HTTP
response body before returning [ErrResponseTooLarge].

```go
func WithOAuthToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithOAuthToken configures authentication with a ClickUp OAuth 2.0 access
token ("Authorization: Bearer <token>"). It cannot be combined with
[WithPersonalToken].

```go
func WithPersonalToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithPersonalToken configures authentication with a ClickUp Personal API Token
("Authorization: pk_...", without a Bearer prefix). It cannot be combined
with [WithOAuthToken].

```go
func WithRetry(policy RetryPolicy) Option
```

- **Parâmetros:** `policy RetryPolicy`
- **Retornos:** `Option`

WithRetry configures the [RetryPolicy] used for transient failures on GET
and HEAD requests. Write operations are never retried automatically.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the per-attempt timeout covering request transmission and
response body reading for standard API calls. Streaming file uploads use
[WithUploadIdleTimeout] instead so large files are not cut off mid-transfer.

```go
func WithUploadIdleTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithUploadIdleTimeout sets the inactivity timeout for streaming attachment
uploads (up to 1 GB). The deadline resets on every byte transferred while
still honoring the caller's [context.Context].

```go
func WithUserAgent(ua string) Option
```

- **Parâmetros:** `ua string`
- **Retornos:** `Option`

WithUserAgent overrides the default User-Agent header ("clickup-sdk-go/<Version>").

#### `type OrderIndex` (named)

```go
type OrderIndex string
```

OrderIndex represents a ClickUp ordering value (such as task, status, list,
folder, or checklist orderindex) that ClickUp returns inconsistently as a
decimal string (e.g. "1.0000000"), an integer (0), a float, or null.

**Métodos:**

```go
func (o OrderIndex) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes o as a JSON string.

```go
func (o OrderIndex) String() string
```

- **Retornos:** `string`

String returns the raw orderindex representation.

```go
func (o *OrderIndex) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string, number, or null into o.

#### `type Page` (struct)

```go
type Page struct {
	// ID is the page identifier.
	ID StringID `json:"id,omitempty"`
	// DocID is the parent Doc identifier.
	DocID StringID `json:"doc_id,omitempty"`
	// ParentPageID is the parent page identifier, if nested.
	ParentPageID StringID `json:"parent_page_id,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Name is the page title.
	Name string `json:"name,omitempty"`
	// Pages lists nested child pages.
	Pages []Page `json:"pages,omitempty"`
	// SubTitle is the page subtitle.
	SubTitle string `json:"sub_title,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated is the last update timestamp in milliseconds.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// Content is the page body content (Markdown or HTML).
	Content string `json:"content,omitempty"`
	// Avatar holds the page icon/emoji avatar.
	Avatar *DocAvatar `json:"avatar,omitempty"`
	// CreatorID is the numeric user ID of the creator.
	CreatorID FlexInt `json:"creator_id,omitempty"`
	// Deleted reports whether the page is deleted.
	Deleted bool `json:"deleted,omitempty"`
	// DeletedBy is the user ID that deleted the page.
	DeletedBy *FlexInt `json:"deleted_by,omitempty"`
	// DateDeleted is the deletion timestamp in milliseconds.
	DateDeleted EpochMillis `json:"date_deleted,omitempty"`
	// DateEdited is the last edit timestamp in milliseconds.
	DateEdited EpochMillis `json:"date_edited,omitempty"`
	// EditedBy is the user ID that last edited the page.
	EditedBy *FlexInt `json:"edited_by,omitempty"`
	// Archived reports whether the page is archived.
	Archived bool `json:"archived,omitempty"`
	// ArchivedBy is the user ID that archived the page.
	ArchivedBy *FlexInt `json:"archived_by,omitempty"`
	// DateArchived is the archive timestamp in milliseconds.
	DateArchived EpochMillis `json:"date_archived,omitempty"`
	// Authors lists user IDs of page authors.
	Authors []FlexInt `json:"authors,omitempty"`
	// Contributors lists user IDs of page contributors.
	Contributors []FlexInt `json:"contributors,omitempty"`
	// Followers lists user IDs following the page.
	Followers []FlexInt `json:"followers,omitempty"`
	// GroupFollowers lists user group IDs following the page.
	GroupFollowers []StringID `json:"group_followers,omitempty"`
	// Cover holds the page cover banner configuration.
	Cover *PageCover `json:"cover,omitempty"`
	// Protected reports whether the page is protected from edits.
	Protected bool `json:"protected,omitempty"`
	// ProtectedBy is the user ID that protected the page.
	ProtectedBy *FlexInt `json:"protected_by,omitempty"`
	// ProtectedNote is an optional explanation for page protection.
	ProtectedNote string `json:"protected_note,omitempty"`
	// PresentationDetails holds page typography and layout settings.
	PresentationDetails *PagePresentation `json:"presentation_details,omitempty"`
	// OrderIndex is the page display order.
	OrderIndex OrderIndex `json:"order_index,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Page represents a full ClickUp v3 Doc Page.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the page identifier.
- `DocID` (`StringID`) — tag ``json:"doc_id,omitempty"``: DocID is the parent Doc identifier.
- `ParentPageID` (`StringID`) — tag ``json:"parent_page_id,omitempty"``: ParentPageID is the parent page identifier, if nested.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the Workspace identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the page title.
- `Pages` (`[]Page`) — tag ``json:"pages,omitempty"``: Pages lists nested child pages.
- `SubTitle` (`string`) — tag ``json:"sub_title,omitempty"``: SubTitle is the page subtitle.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `DateUpdated` (`EpochMillis`) — tag ``json:"date_updated,omitempty"``: DateUpdated is the last update timestamp in milliseconds.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the page body content (Markdown or HTML).
- `Avatar` (`*DocAvatar`) — tag ``json:"avatar,omitempty"``: Avatar holds the page icon/emoji avatar.
- `CreatorID` (`FlexInt`) — tag ``json:"creator_id,omitempty"``: CreatorID is the numeric user ID of the creator.
- `Deleted` (`bool`) — tag ``json:"deleted,omitempty"``: Deleted reports whether the page is deleted.
- `DeletedBy` (`*FlexInt`) — tag ``json:"deleted_by,omitempty"``: DeletedBy is the user ID that deleted the page.
- `DateDeleted` (`EpochMillis`) — tag ``json:"date_deleted,omitempty"``: DateDeleted is the deletion timestamp in milliseconds.
- `DateEdited` (`EpochMillis`) — tag ``json:"date_edited,omitempty"``: DateEdited is the last edit timestamp in milliseconds.
- `EditedBy` (`*FlexInt`) — tag ``json:"edited_by,omitempty"``: EditedBy is the user ID that last edited the page.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the page is archived.
- `ArchivedBy` (`*FlexInt`) — tag ``json:"archived_by,omitempty"``: ArchivedBy is the user ID that archived the page.
- `DateArchived` (`EpochMillis`) — tag ``json:"date_archived,omitempty"``: DateArchived is the archive timestamp in milliseconds.
- `Authors` (`[]FlexInt`) — tag ``json:"authors,omitempty"``: Authors lists user IDs of page authors.
- `Contributors` (`[]FlexInt`) — tag ``json:"contributors,omitempty"``: Contributors lists user IDs of page contributors.
- `Followers` (`[]FlexInt`) — tag ``json:"followers,omitempty"``: Followers lists user IDs following the page.
- `GroupFollowers` (`[]StringID`) — tag ``json:"group_followers,omitempty"``: GroupFollowers lists user group IDs following the page.
- `Cover` (`*PageCover`) — tag ``json:"cover,omitempty"``: Cover holds the page cover banner configuration.
- `Protected` (`bool`) — tag ``json:"protected,omitempty"``: Protected reports whether the page is protected from edits.
- `ProtectedBy` (`*FlexInt`) — tag ``json:"protected_by,omitempty"``: ProtectedBy is the user ID that protected the page.
- `ProtectedNote` (`string`) — tag ``json:"protected_note,omitempty"``: ProtectedNote is an optional explanation for page protection.
- `PresentationDetails` (`*PagePresentation`) — tag ``json:"presentation_details,omitempty"``: PresentationDetails holds page typography and layout settings.
- `OrderIndex` (`OrderIndex`) — tag ``json:"order_index,omitempty"``: OrderIndex is the page display order.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Page) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Page, re-emitting any preserved Extra fields.

```go
func (v *Page) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Page, capturing unknown fields in Extra.

#### `type PageCover` (struct)

```go
type PageCover struct {
	// Color is the solid cover color, if used.
	Color string `json:"color,omitempty"`
	// ImageURL is the cover image URL, if used.
	ImageURL string `json:"image_url,omitempty"`
	// Position is the cover focal position.
	Position *PageCoverPosition `json:"position,omitempty"`
}
```

PageCover represents the cover banner of a ClickUp v3 [Page].

**Campos:**

- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the solid cover color, if used.
- `ImageURL` (`string`) — tag ``json:"image_url,omitempty"``: ImageURL is the cover image URL, if used.
- `Position` (`*PageCoverPosition`) — tag ``json:"position,omitempty"``: Position is the cover focal position.

#### `type PageCoverPosition` (struct)

```go
type PageCoverPosition struct {
	// X is the horizontal focal coordinate.
	X *float64 `json:"x,omitempty"`
	// Y is the vertical focal coordinate.
	Y *float64 `json:"y,omitempty"`
}
```

PageCoverPosition specifies the focal point of a [PageCover] image.

**Campos:**

- `X` (`*float64`) — tag ``json:"x,omitempty"``: X is the horizontal focal coordinate.
- `Y` (`*float64`) — tag ``json:"y,omitempty"``: Y is the vertical focal coordinate.

#### `type PageListingItem` (struct)

```go
type PageListingItem struct {
	// ID is the page identifier.
	ID StringID `json:"id,omitempty"`
	// DocID is the parent Doc identifier.
	DocID StringID `json:"doc_id,omitempty"`
	// ParentPageID is the parent page identifier, if nested.
	ParentPageID StringID `json:"parent_page_id,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// Name is the page title.
	Name string `json:"name,omitempty"`
	// Pages lists nested child pages.
	Pages []PageListingItem `json:"pages,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PageListingItem represents a lightweight page node in a ClickUp v3 Doc page
listing tree.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the page identifier.
- `DocID` (`StringID`) — tag ``json:"doc_id,omitempty"``: DocID is the parent Doc identifier.
- `ParentPageID` (`StringID`) — tag ``json:"parent_page_id,omitempty"``: ParentPageID is the parent page identifier, if nested.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the Workspace identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the page title.
- `Pages` (`[]PageListingItem`) — tag ``json:"pages,omitempty"``: Pages lists nested child pages.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v PageListingItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes PageListingItem, re-emitting any preserved Extra fields.

```go
func (v *PageListingItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes PageListingItem, capturing unknown fields in Extra.

#### `type PagePresentation` (struct)

```go
type PagePresentation struct {
	// Font is the font family name.
	Font string `json:"font,omitempty"`
	// FontSize is the font size preset.
	FontSize string `json:"font_size,omitempty"`
	// LineHeight is the line height preset.
	LineHeight string `json:"line_height,omitempty"`
	// PageWidth is the page width preset.
	PageWidth string `json:"page_width,omitempty"`
	// ParagraphSpacing is the paragraph spacing preset.
	ParagraphSpacing string `json:"paragraph_spacing,omitempty"`
	// ShowAuthorHeader toggles the author header.
	ShowAuthorHeader *bool `json:"show_author_header,omitempty"`
	// ShowContributorHeader toggles the contributor header.
	ShowContributorHeader *bool `json:"show_contributor_header,omitempty"`
	// ShowCoverHeader toggles the cover banner.
	ShowCoverHeader *bool `json:"show_cover_header,omitempty"`
	// ShowDateHeader toggles the date header.
	ShowDateHeader *bool `json:"show_date_header,omitempty"`
	// ShowPageOutline toggles the page outline sidebar.
	ShowPageOutline *bool `json:"show_page_outline,omitempty"`
	// ShowSubPages toggles subpages display.
	ShowSubPages *bool `json:"show_sub_pages,omitempty"`
	// SubPageSize sets the subpage card size.
	SubPageSize string `json:"sub_page_size,omitempty"`
	// ShowSubTitleHeader toggles the subtitle header.
	ShowSubTitleHeader *bool `json:"show_sub_title_header,omitempty"`
	// ShowTitleIconHeader toggles the title icon header.
	ShowTitleIconHeader *bool `json:"show_title_icon_header,omitempty"`
	// ShowRelationships toggles task/doc relationships.
	ShowRelationships *bool `json:"show_relationships,omitempty"`
	// ShowRelationshipsCompact toggles compact relationships view.
	ShowRelationshipsCompact *bool `json:"show_relationships_compact,omitempty"`
	// ShowSubPagesAuthor toggles subpage author display.
	ShowSubPagesAuthor *bool `json:"show_sub_pages_author,omitempty"`
	// ShowSubPagesThumbnail toggles subpage thumbnail display.
	ShowSubPagesThumbnail *bool `json:"show_sub_pages_thumbnail,omitempty"`
	// ShowSubPagesCompact toggles compact subpages display.
	ShowSubPagesCompact *bool `json:"show_sub_pages_compact,omitempty"`
	// SubPagesStyle sets the subpages presentation style.
	SubPagesStyle string `json:"sub_pages_style,omitempty"`
	// Extra preserves undocumented presentation fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PagePresentation holds typography and layout presentation settings for a
ClickUp v3 [Page] or [Doc] page_defaults.

**Campos:**

- `Font` (`string`) — tag ``json:"font,omitempty"``: Font is the font family name.
- `FontSize` (`string`) — tag ``json:"font_size,omitempty"``: FontSize is the font size preset.
- `LineHeight` (`string`) — tag ``json:"line_height,omitempty"``: LineHeight is the line height preset.
- `PageWidth` (`string`) — tag ``json:"page_width,omitempty"``: PageWidth is the page width preset.
- `ParagraphSpacing` (`string`) — tag ``json:"paragraph_spacing,omitempty"``: ParagraphSpacing is the paragraph spacing preset.
- `ShowAuthorHeader` (`*bool`) — tag ``json:"show_author_header,omitempty"``: ShowAuthorHeader toggles the author header.
- `ShowContributorHeader` (`*bool`) — tag ``json:"show_contributor_header,omitempty"``: ShowContributorHeader toggles the contributor header.
- `ShowCoverHeader` (`*bool`) — tag ``json:"show_cover_header,omitempty"``: ShowCoverHeader toggles the cover banner.
- `ShowDateHeader` (`*bool`) — tag ``json:"show_date_header,omitempty"``: ShowDateHeader toggles the date header.
- `ShowPageOutline` (`*bool`) — tag ``json:"show_page_outline,omitempty"``: ShowPageOutline toggles the page outline sidebar.
- `ShowSubPages` (`*bool`) — tag ``json:"show_sub_pages,omitempty"``: ShowSubPages toggles subpages display.
- `SubPageSize` (`string`) — tag ``json:"sub_page_size,omitempty"``: SubPageSize sets the subpage card size.
- `ShowSubTitleHeader` (`*bool`) — tag ``json:"show_sub_title_header,omitempty"``: ShowSubTitleHeader toggles the subtitle header.
- `ShowTitleIconHeader` (`*bool`) — tag ``json:"show_title_icon_header,omitempty"``: ShowTitleIconHeader toggles the title icon header.
- `ShowRelationships` (`*bool`) — tag ``json:"show_relationships,omitempty"``: ShowRelationships toggles task/doc relationships.
- `ShowRelationshipsCompact` (`*bool`) — tag ``json:"show_relationships_compact,omitempty"``: ShowRelationshipsCompact toggles compact relationships view.
- `ShowSubPagesAuthor` (`*bool`) — tag ``json:"show_sub_pages_author,omitempty"``: ShowSubPagesAuthor toggles subpage author display.
- `ShowSubPagesThumbnail` (`*bool`) — tag ``json:"show_sub_pages_thumbnail,omitempty"``: ShowSubPagesThumbnail toggles subpage thumbnail display.
- `ShowSubPagesCompact` (`*bool`) — tag ``json:"show_sub_pages_compact,omitempty"``: ShowSubPagesCompact toggles compact subpages display.
- `SubPagesStyle` (`string`) — tag ``json:"sub_pages_style,omitempty"``: SubPagesStyle sets the subpages presentation style.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented presentation fields across round-trips.

**Métodos:**

```go
func (v PagePresentation) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes PagePresentation, re-emitting any preserved Extra fields.

```go
func (v *PagePresentation) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes PagePresentation, capturing unknown fields in Extra.

#### `type PeopleFieldsListOptions` (struct)

```go
type PeopleFieldsListOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

PeopleFieldsListOptions holds optional query parameters for [PeopleFieldsService.List].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type PeopleFieldsListResponse` (struct)

```go
type PeopleFieldsListResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []PeopleFieldsListResponseDataItem `json:"data,omitempty"`
}
```

PeopleFieldsListResponse represents a ClickUp API PeopleFields object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]PeopleFieldsListResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type PeopleFieldsListResponseDataItem` (struct)

```go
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
```

PeopleFieldsListResponseDataItem represents a ClickUp API PeopleFields object.

**Campos:**

- `FieldKey` (`string`) — tag ``json:"field_key,omitempty"``: FieldKey: Unique field key, used to read and write values.
- `DisplayName` (`string`) — tag ``json:"display_name,omitempty"``: DisplayName: Display name.
- `FieldType` (`string`) — tag ``json:"field_type,omitempty"``: FieldType: Field type.
- `IsSystemField` (`bool`) — tag ``json:"is_system_field,omitempty"``: IsSystemField: Whether this is a built-in field rather than a custom one.
- `IsPrivate` (`bool`) — tag ``json:"is_private,omitempty"``: IsPrivate: Whether the field is only visible to users explicitly granted access.
- `TypeConfig` (`TypeConfig`) — tag ``json:"type_config,omitzero"``: TypeConfig: Field type configuration, such as dropdown options. Empty when nothing is configured.
- `Creator` (`string`) — tag ``json:"creator,omitempty"``: Creator: User who created the Custom Field; absent for built-in fields.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated: Epoch milliseconds the Custom Field was created; absent for built-in fields.
- `CanEditDefinition` (`bool`) — tag ``json:"can_edit_definition,omitempty"``: CanEditDefinition: Whether the calling user may edit this definition; absent when access is unavailable.

#### `type PeopleFieldsListUserValuesOptions` (struct)

```go
type PeopleFieldsListUserValuesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
	// IncludeEmptyValues sets the include_empty_values query parameter.
	IncludeEmptyValues *bool
}
```

PeopleFieldsListUserValuesOptions holds optional query parameters for [PeopleFieldsService.ListUserValues].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.
- `IncludeEmptyValues` (`*bool`): IncludeEmptyValues sets the include_empty_values query parameter.

#### `type PeopleFieldsListUserValuesResponse` (struct)

```go
type PeopleFieldsListUserValuesResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []PeopleFieldsListUserValuesResponseDataItem `json:"data,omitempty"`
}
```

PeopleFieldsListUserValuesResponse represents a ClickUp API PeopleFields object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]PeopleFieldsListUserValuesResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type PeopleFieldsListUserValuesResponseDataItem` (struct)

```go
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
```

PeopleFieldsListUserValuesResponseDataItem represents a ClickUp API PeopleFields object.

**Campos:**

- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The user the value belongs to.
- `FieldKey` (`string`) — tag ``json:"field_key,omitempty"``: FieldKey: Field key.
- `DisplayName` (`string`) — tag ``json:"display_name,omitempty"``: DisplayName: Display name.
- `FieldType` (`string`) — tag ``json:"field_type,omitempty"``: FieldType: Field type.
- `Value` (`CustomFieldValue`) — tag ``json:"value,omitzero"``: Value: The value; absent when it has not been set for this user. The shape follows field_type: a string for text fields, a n...
- `CanEditValue` (`bool`) — tag ``json:"can_edit_value,omitempty"``: CanEditValue: Whether the calling user may write this value for this user right now.
- `Provenance` (`PeopleFieldsListUserValuesResponseDataItemProvenance`) — tag ``json:"provenance,omitzero"``: Provenance: Ownership of the value; absent means the default owner.

#### `type PeopleFieldsListUserValuesResponseDataItemProvenance` (struct)

```go
type PeopleFieldsListUserValuesResponseDataItemProvenance struct {
	// ManagedBy: Who owns the value; "scim" means the identity provider manages it and it is read-only.
	ManagedBy string `json:"managed_by,omitempty"`
	// LastSyncedAt: Epoch milliseconds of the last SCIM write; absent when SCIM never wrote.
	LastSyncedAt FlexInt `json:"last_synced_at,omitempty"`
}
```

PeopleFieldsListUserValuesResponseDataItemProvenance represents a ClickUp API PeopleFields object.

**Campos:**

- `ManagedBy` (`string`) — tag ``json:"managed_by,omitempty"``: ManagedBy: Who owns the value; "scim" means the identity provider manages it and it is read-only.
- `LastSyncedAt` (`FlexInt`) — tag ``json:"last_synced_at,omitempty"``: LastSyncedAt: Epoch milliseconds of the last SCIM write; absent when SCIM never wrote.

#### `type PeopleFieldsSearchUserValuesOptions` (struct)

```go
type PeopleFieldsSearchUserValuesOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

PeopleFieldsSearchUserValuesOptions holds optional query parameters for [PeopleFieldsService.SearchUserValues].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type PeopleFieldsSearchUserValuesRequest` (struct)

```go
type PeopleFieldsSearchUserValuesRequest struct {
	// UserIDs: Users to read values for, at most 50. Users the caller may not view are left out of the response.
	UserIDs []string `json:"user_ids,omitempty"`
	// FieldKeys: Only return these field keys, at most 100. Required, and non-empty, when include_empty_values is true.
	FieldKeys []string `json:"field_keys,omitempty"`
	// IncludeEmptyValues: Whether to return a row for every requested user and field key, without a value when unset. Keys the caller cannot se...
	IncludeEmptyValues *bool `json:"include_empty_values,omitempty"`
}
```

PeopleFieldsSearchUserValuesRequest represents a ClickUp API PeopleFields object.

**Campos:**

- `UserIDs` (`[]string`) — tag ``json:"user_ids,omitempty"``: UserIDs: Users to read values for, at most 50. Users the caller may not view are left out of the response.
- `FieldKeys` (`[]string`) — tag ``json:"field_keys,omitempty"``: FieldKeys: Only return these field keys, at most 100. Required, and non-empty, when include_empty_values is true.
- `IncludeEmptyValues` (`*bool`) — tag ``json:"include_empty_values,omitempty"``: IncludeEmptyValues: Whether to return a row for every requested user and field key, without a value when unset. Keys the caller cannot se...

#### `type PeopleFieldsService` (struct)

```go
type PeopleFieldsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

PeopleFieldsService provides operations for ClickUp PeopleFields endpoints.

**Métodos:**

```go
func (s *PeopleFieldsService) List(ctx context.Context, workspaceID string, opts *PeopleFieldsListOptions) (PeopleFieldsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *PeopleFieldsListOptions`
- **Retornos:** `PeopleFieldsListResponse`, `*Response`, `error`

List calls GET /api/v3/workspaces/{workspace_id}/people_fields (Retrieve people fields).

```go
func (s *PeopleFieldsService) ListUserValues(ctx context.Context, workspaceID string, userID string, opts *PeopleFieldsListUserValuesOptions) (PeopleFieldsListUserValuesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `opts *PeopleFieldsListUserValuesOptions`
- **Retornos:** `PeopleFieldsListUserValuesResponse`, `*Response`, `error`

ListUserValues calls GET /api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values (Retrieve people field values).

```go
func (s *PeopleFieldsService) SearchUserValues(ctx context.Context, workspaceID string, req PeopleFieldsSearchUserValuesRequest, opts *PeopleFieldsSearchUserValuesOptions) (PeopleFieldsListUserValuesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req PeopleFieldsSearchUserValuesRequest`, `opts *PeopleFieldsSearchUserValuesOptions`
- **Retornos:** `PeopleFieldsListUserValuesResponse`, `*Response`, `error`

SearchUserValues calls POST /api/v3/workspaces/{workspace_id}/users/people_field_values/search (Search people field values).

```go
func (s *PeopleFieldsService) SetUserValues(ctx context.Context, workspaceID string, userID string, req PeopleFieldsSetUserValuesRequest) (PeopleFieldsSetUserValuesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `req PeopleFieldsSetUserValuesRequest`
- **Retornos:** `PeopleFieldsSetUserValuesResponse`, `*Response`, `error`

SetUserValues calls PATCH /api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values (Set people field values).

#### `type PeopleFieldsSetUserValuesRequest` (struct)

```go
type PeopleFieldsSetUserValuesRequest struct {
	// Fields: Field values to set, at most 50.
	Fields []PeopleFieldsSetUserValuesRequestField `json:"fields,omitempty"`
}
```

PeopleFieldsSetUserValuesRequest represents a ClickUp API PeopleFields object.

**Campos:**

- `Fields` (`[]PeopleFieldsSetUserValuesRequestField`) — tag ``json:"fields,omitempty"``: Fields: Field values to set, at most 50.

#### `type PeopleFieldsSetUserValuesRequestField` (struct)

```go
type PeopleFieldsSetUserValuesRequestField struct {
	// FieldKey: Field key.
	FieldKey string `json:"field_key,omitempty"`
	// Value: The value to set; null clears it. The shape follows field_type: a string for text fields, a number for number fields,...
	Value CustomFieldValue `json:"value,omitzero"`
}
```

PeopleFieldsSetUserValuesRequestField represents a ClickUp API PeopleFields object.

**Campos:**

- `FieldKey` (`string`) — tag ``json:"field_key,omitempty"``: FieldKey: Field key.
- `Value` (`CustomFieldValue`) — tag ``json:"value,omitzero"``: Value: The value to set; null clears it. The shape follows field_type: a string for text fields, a number for number fields,...

#### `type PeopleFieldsSetUserValuesResponse` (struct)

```go
type PeopleFieldsSetUserValuesResponse struct {
	// Data is the data field.
	Data PeopleFieldsSetUserValuesResponseData `json:"data,omitzero"`
}
```

PeopleFieldsSetUserValuesResponse represents a ClickUp API PeopleFields object.

**Campos:**

- `Data` (`PeopleFieldsSetUserValuesResponseData`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type PeopleFieldsSetUserValuesResponseData` (struct)

```go
type PeopleFieldsSetUserValuesResponseData struct {
	// UserID: The user the values belong to.
	UserID StringID `json:"user_id,omitempty"`
	// FieldsUpdated: Field keys that were written.
	FieldsUpdated []string `json:"fields_updated,omitempty"`
	// FieldsFailed: Field keys that were not written, and why. The other fields in the request were still written.
	FieldsFailed []PeopleFieldsSetUserValuesResponseDataFieldsFailedItem `json:"fields_failed,omitempty"`
}
```

PeopleFieldsSetUserValuesResponseData represents a ClickUp API PeopleFields object.

**Campos:**

- `UserID` (`StringID`) — tag ``json:"user_id,omitempty"``: UserID: The user the values belong to.
- `FieldsUpdated` (`[]string`) — tag ``json:"fields_updated,omitempty"``: FieldsUpdated: Field keys that were written.
- `FieldsFailed` (`[]PeopleFieldsSetUserValuesResponseDataFieldsFailedItem`) — tag ``json:"fields_failed,omitempty"``: FieldsFailed: Field keys that were not written, and why. The other fields in the request were still written.

#### `type PeopleFieldsSetUserValuesResponseDataFieldsFailedItem` (struct)

```go
type PeopleFieldsSetUserValuesResponseDataFieldsFailedItem struct {
	// FieldKey: Field key that was not written.
	FieldKey string `json:"field_key,omitempty"`
	// Reason: Why the value was not written: managed_by_idp (the identity provider owns it), plan_required (custom people fields ne...
	Reason string `json:"reason,omitempty"`
	// Message: A fixed description of the reason.
	Message string `json:"message,omitempty"`
}
```

PeopleFieldsSetUserValuesResponseDataFieldsFailedItem represents a ClickUp API PeopleFields object.

**Campos:**

- `FieldKey` (`string`) — tag ``json:"field_key,omitempty"``: FieldKey: Field key that was not written.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason: Why the value was not written: managed_by_idp (the identity provider owns it), plan_required (custom people fields ne...
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message: A fixed description of the reason.

#### `type PersonalPrioritiesListOptions` (struct)

```go
type PersonalPrioritiesListOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

PersonalPrioritiesListOptions holds optional query parameters for [PersonalPrioritiesService.List].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type PersonalPrioritiesListResponse` (struct)

```go
type PersonalPrioritiesListResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []PersonalPrioritiesListResponseDataItem `json:"data,omitempty"`
}
```

PersonalPrioritiesListResponse represents a ClickUp API PersonalPriorities object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]PersonalPrioritiesListResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type PersonalPrioritiesListResponseDataItem` (struct)

```go
type PersonalPrioritiesListResponseDataItem struct {
	// TaskID: The ID of the task.
	TaskID StringID `json:"task_id,omitempty"`
	// Position: The position of the task in the Personal Priorities, starting at 0 for the top priority.
	Position FlexInt `json:"position,omitempty"`
	// Accessible: Whether the authenticated user can view the task. Tasks the user cannot view keep their position, but `added_at` and ...
	Accessible bool `json:"accessible,omitempty"`
	// AddedAt: When the task was added to the Personal Priorities, in milliseconds since epoch.
	AddedAt FlexInt `json:"added_at,omitempty"`
	// AddedBy: The ID of the user who added the task to the Personal Priorities.
	AddedBy string `json:"added_by,omitempty"`
	// Links: Links to related resources.
	Links PersonalPrioritiesListResponseDataItemLinks `json:"links,omitzero"`
}
```

PersonalPrioritiesListResponseDataItem represents a ClickUp API PersonalPriorities object.

**Campos:**

- `TaskID` (`StringID`) — tag ``json:"task_id,omitempty"``: TaskID: The ID of the task.
- `Position` (`FlexInt`) — tag ``json:"position,omitempty"``: Position: The position of the task in the Personal Priorities, starting at 0 for the top priority.
- `Accessible` (`bool`) — tag ``json:"accessible,omitempty"``: Accessible: Whether the authenticated user can view the task. Tasks the user cannot view keep their position, but `added_at` and ...
- `AddedAt` (`FlexInt`) — tag ``json:"added_at,omitempty"``: AddedAt: When the task was added to the Personal Priorities, in milliseconds since epoch.
- `AddedBy` (`string`) — tag ``json:"added_by,omitempty"``: AddedBy: The ID of the user who added the task to the Personal Priorities.
- `Links` (`PersonalPrioritiesListResponseDataItemLinks`) — tag ``json:"links,omitzero"``: Links: Links to related resources.

#### `type PersonalPrioritiesListResponseDataItemLinks` (struct)

```go
type PersonalPrioritiesListResponseDataItemLinks struct {
	// Task: A link to the task.
	Task string `json:"task,omitempty"`
}
```

PersonalPrioritiesListResponseDataItemLinks represents a ClickUp API PersonalPriorities object.

**Campos:**

- `Task` (`string`) — tag ``json:"task,omitempty"``: Task: A link to the task.

#### `type PersonalPrioritiesMoveRequest` (struct)

```go
type PersonalPrioritiesMoveRequest struct {
	// Position: The new position of the task, starting at 0 for the top. A position past the end moves the task to the bottom.
	Position int64 `json:"position,omitempty"`
}
```

PersonalPrioritiesMoveRequest represents a ClickUp API PersonalPriorities object.

**Campos:**

- `Position` (`int64`) — tag ``json:"position,omitempty"``: Position: The new position of the task, starting at 0 for the top. A position past the end moves the task to the bottom.

#### `type PersonalPrioritiesPutRequest` (struct)

```go
type PersonalPrioritiesPutRequest struct {
	// Position: Where to put the task, starting at 0 for the top. When the task is not in the Personal Priorities yet, omit it, or pa...
	Position *int64 `json:"position,omitempty"`
}
```

PersonalPrioritiesPutRequest represents a ClickUp API PersonalPriorities object.

**Campos:**

- `Position` (`*int64`) — tag ``json:"position,omitempty"``: Position: Where to put the task, starting at 0 for the top. When the task is not in the Personal Priorities yet, omit it, or pa...

#### `type PersonalPrioritiesService` (struct)

```go
type PersonalPrioritiesService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

PersonalPrioritiesService provides operations for ClickUp PersonalPriorities endpoints.

**Métodos:**

```go
func (s *PersonalPrioritiesService) List(ctx context.Context, workspaceID string, userID string, opts *PersonalPrioritiesListOptions) (PersonalPrioritiesListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `opts *PersonalPrioritiesListOptions`
- **Retornos:** `PersonalPrioritiesListResponse`, `*Response`, `error`

List calls GET /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities (Retrieve Personal Priorities).

```go
func (s *PersonalPrioritiesService) Move(ctx context.Context, workspaceID string, userID string, taskID string, req PersonalPrioritiesMoveRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `taskID string`, `req PersonalPrioritiesMoveRequest`
- **Retornos:** `*Response`, `error`

Move calls PATCH /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id} (Move task in Personal Priorities).

```go
func (s *PersonalPrioritiesService) Put(ctx context.Context, workspaceID string, userID string, taskID string, req PersonalPrioritiesPutRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `taskID string`, `req PersonalPrioritiesPutRequest`
- **Retornos:** `*Response`, `error`

Put calls PUT /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id} (Add task to Personal Priorities).

```go
func (s *PersonalPrioritiesService) Remove(ctx context.Context, workspaceID string, userID string, taskID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `taskID string`
- **Retornos:** `*Response`, `error`

Remove calls DELETE /api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id} (Remove task from Personal Priorities).
Warning: destructive operation that deletes or merges data; never retried automatically.

#### `type Priority` (struct)

```go
type Priority struct {
	// ID is the numeric or string priority identifier ("1"=urgent, "2"=high, "3"=normal, "4"=low).
	ID StringID `json:"id,omitempty"`
	// Priority is the priority name (for example, "urgent", "high", "normal", "low").
	Priority string `json:"priority,omitempty"`
	// Color is the hex color code of the priority flag.
	Color string `json:"color,omitempty"`
	// Orderindex is the ordering value of the priority.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Priority represents a ClickUp priority badge on Tasks and Lists. On
unmarshaling it accepts a JSON object, a plain priority string, or JSON null.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the numeric or string priority identifier ("1"=urgent, "2"=high, "3"=normal, "4"=low).
- `Priority` (`string`) — tag ``json:"priority,omitempty"``: Priority is the priority name (for example, "urgent", "high", "normal", "low").
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the hex color code of the priority flag.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the ordering value of the priority.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Priority) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Priority, re-emitting any preserved Extra fields.

```go
func (v *Priority) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Priority from a JSON object, a plain string, or null,
capturing unknown fields in Extra.

#### `type RateLimit` (struct)

```go
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window
	// (X-RateLimit-Limit).
	Limit int
	// Remaining is the number of requests left in the current window
	// (X-RateLimit-Remaining).
	Remaining int
	// ResetAt is the UTC instant when the current rate limit window resets
	// (parsed from the Unix epoch seconds in X-RateLimit-Reset).
	ResetAt time.Time
	// Reset is the non-negative duration remaining until ResetAt relative to the
	// time the response was received.
	Reset time.Duration
	// Present reports whether at least one valid X-RateLimit-* header was
	// included in the response.
	Present bool
}
```

RateLimit holds quota metadata parsed from ClickUp's X-RateLimit-Limit,
X-RateLimit-Remaining, and X-RateLimit-Reset HTTP response headers.
X-RateLimit-Reset is a Unix timestamp in seconds (not a relative interval).

**Campos:**

- `Limit` (`int`): Limit is the maximum number of requests permitted in the current window
- `Remaining` (`int`): Remaining is the number of requests left in the current window
- `ResetAt` (`time.Time`): ResetAt is the UTC instant when the current rate limit window resets
- `Reset` (`time.Duration`): Reset is the non-negative duration remaining until ResetAt relative to the
- `Present` (`bool`): Present reports whether at least one valid X-RateLimit-* header was

#### `type RequiredViews` (struct)

```go
type RequiredViews struct {
	// List is the built-in List view.
	List *View `json:"list,omitempty"`
	// Board is the built-in Board view.
	Board *View `json:"board,omitempty"`
	// Box is the built-in Box view.
	Box *View `json:"box,omitempty"`
	// Gantt is the built-in Gantt view.
	Gantt *View `json:"gantt,omitempty"`
}
```

RequiredViews holds built-in ClickUp view references returned alongside custom
views.

**Campos:**

- `List` (`*View`) — tag ``json:"list,omitempty"``: List is the built-in List view.
- `Board` (`*View`) — tag ``json:"board,omitempty"``: Board is the built-in Board view.
- `Box` (`*View`) — tag ``json:"box,omitempty"``: Box is the built-in Box view.
- `Gantt` (`*View`) — tag ``json:"gantt,omitempty"``: Gantt is the built-in Gantt view.

#### `type Response` (struct)

```go
type Response struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Header is a copy of the HTTP response headers.
	Header http.Header
	// RequestID is the request identifier returned by the server, if present.
	RequestID string
	// RateLimit holds quota metadata parsed from X-RateLimit-* response headers.
	RateLimit RateLimit
}
```

Response holds metadata returned by an HTTP call to the ClickUp API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Header` (`http.Header`): Header is a copy of the HTTP response headers.
- `RequestID` (`string`): RequestID is the request identifier returned by the server, if present.
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from X-RateLimit-* response headers.

#### `type RetryPolicy` (struct)

```go
type RetryPolicy struct {
	// MaxAttempts is the total number of attempts, including the initial request.
	// A value of 1 disables retries.
	MaxAttempts int
	// MinDelay is the base delay used for exponential backoff.
	MinDelay time.Duration
	// MaxDelay is the upper bound for backoff and Retry-After waits.
	MaxDelay time.Duration
}
```

RetryPolicy configures automatic retries for transient failures on GET and
HEAD requests. ClickUp has no Idempotency-Key header, so write operations
(POST, PUT, PATCH, DELETE) are never retried automatically.

**Campos:**

- `MaxAttempts` (`int`): MaxAttempts is the total number of attempts, including the initial request.
- `MinDelay` (`time.Duration`): MinDelay is the base delay used for exponential backoff.
- `MaxDelay` (`time.Duration`): MaxDelay is the upper bound for backoff and Retry-After waits.

**Construtores:**

```go
func DefaultRetryPolicy() RetryPolicy
```

- **Retornos:** `RetryPolicy`

DefaultRetryPolicy returns the default retry policy used by [NewClient]:
up to 3 total attempts with exponential backoff from 200ms to 5s.

```go
func NoRetry() RetryPolicy
```

- **Retornos:** `RetryPolicy`

NoRetry returns a [RetryPolicy] that performs only a single attempt with no
retries.

#### `type Secret` (struct)

```go
type Secret struct {
	// value points to the raw credential. fmt cannot call methods on values held
	// in unexported fields, so it prints them by reflection; behind a pointer it
	// prints an address instead of the credential.
	value *string
}
```

Secret wraps a sensitive credential string so that formatting, logging, and
text or JSON marshaling always emit a redacted placeholder instead of the
underlying value. The zero value is an empty secret. Two secrets with the same
content are not equal under ==; compare revealed values in constant time.

**Construtores:**

```go
func NewSecret(value string) Secret
```

- **Parâmetros:** `value string`
- **Retornos:** `Secret`

NewSecret returns a [Secret] containing value.

**Métodos:**

```go
func (s Secret) Format(state fmt.State, verb rune)
```

- **Parâmetros:** `state fmt.State`, `verb rune`

Format implements [fmt.Formatter] so every formatting verb, including %v,
%+v, %#v, %s, %q, and %x, emits a redacted value rather than the raw secret.

```go
func (s Secret) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] and always returns a redacted
representation.

```go
func (s Secret) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether the secret holds an empty value.

```go
func (s Secret) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue implements [slog.LogValuer] and always returns a redacted string
attribute.

```go
func (s Secret) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler] and always encodes the redacted
placeholder as a JSON string.

```go
func (s Secret) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implements [encoding.TextMarshaler] and always emits the redacted
placeholder.

```go
func (s Secret) Reveal() string
```

- **Retornos:** `string`

Reveal returns the raw underlying credential string. Callers must avoid
logging or persisting the returned value.

```go
func (s Secret) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] and always returns a redacted placeholder.

```go
func (s *Secret) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string or null into s. Following the Go
encoding/json convention, JSON null is a no-op that leaves s untouched. An
empty JSON string "" decodes to the zero secret; any non-string token
returns an error without exposing the raw input.

#### `type SharedHierarchyResponse` (struct)

```go
type SharedHierarchyResponse struct {
	// Shared holds tasks, lists, and folders shared with the authenticated user.
	Shared GuestShared `json:"shared,omitzero"`
}
```

SharedHierarchyResponse is the envelope returned by
[WorkspacesService.SharedHierarchy].

**Campos:**

- `Shared` (`GuestShared`) — tag ``json:"shared,omitzero"``: Shared holds tasks, lists, and folders shared with the authenticated user.

#### `type Space` (struct)

```go
type Space struct {
	// ID is the Space identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Space name.
	Name string `json:"name,omitempty"`
	// Private reports whether the Space is private.
	Private bool `json:"private,omitempty"`
	// Color is the Space hex color.
	Color string `json:"color,omitempty"`
	// Avatar is the URL of the Space avatar.
	Avatar string `json:"avatar,omitempty"`
	// AdminCanManage reports whether Workspace admins can manage this Space.
	AdminCanManage *bool `json:"admin_can_manage,omitempty"`
	// Archived reports whether the Space is archived.
	Archived bool `json:"archived,omitempty"`
	// MultipleAssignees reports whether tasks in this Space allow multiple assignees.
	MultipleAssignees bool `json:"multiple_assignees,omitempty"`
	// Statuses lists workflow statuses configured for the Space.
	Statuses []Status `json:"statuses,omitempty"`
	// Features holds the feature configuration for the Space.
	Features SpaceFeatures `json:"features,omitzero"`
	// Members lists members with access to a private Space.
	Members []Member `json:"members,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Space represents a ClickUp Space inside a Workspace.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Space identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Space name.
- `Private` (`bool`) — tag ``json:"private,omitempty"``: Private reports whether the Space is private.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the Space hex color.
- `Avatar` (`string`) — tag ``json:"avatar,omitempty"``: Avatar is the URL of the Space avatar.
- `AdminCanManage` (`*bool`) — tag ``json:"admin_can_manage,omitempty"``: AdminCanManage reports whether Workspace admins can manage this Space.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the Space is archived.
- `MultipleAssignees` (`bool`) — tag ``json:"multiple_assignees,omitempty"``: MultipleAssignees reports whether tasks in this Space allow multiple assignees.
- `Statuses` (`[]Status`) — tag ``json:"statuses,omitempty"``: Statuses lists workflow statuses configured for the Space.
- `Features` (`SpaceFeatures`) — tag ``json:"features,omitzero"``: Features holds the feature configuration for the Space.
- `Members` (`[]Member`) — tag ``json:"members,omitempty"``: Members lists members with access to a private Space.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Space) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Space, re-emitting any preserved Extra fields.

```go
func (v *Space) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Space, capturing unknown fields in Extra.

#### `type SpaceDueDatesFeature` (struct)

```go
type SpaceDueDatesFeature struct {
	// Enabled reports whether due dates are enabled.
	Enabled bool `json:"enabled,omitempty"`
	// StartDate reports whether start dates are enabled.
	StartDate bool `json:"start_date,omitempty"`
	// RemapDueDates reports whether due dates remap automatically.
	RemapDueDates bool `json:"remap_due_dates,omitempty"`
	// RemapClosedDueDate reports whether closed task due dates are remapped.
	RemapClosedDueDate bool `json:"remap_closed_due_date,omitempty"`
}
```

SpaceDueDatesFeature configures due date behavior on a Space.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled,omitempty"``: Enabled reports whether due dates are enabled.
- `StartDate` (`bool`) — tag ``json:"start_date,omitempty"``: StartDate reports whether start dates are enabled.
- `RemapDueDates` (`bool`) — tag ``json:"remap_due_dates,omitempty"``: RemapDueDates reports whether due dates remap automatically.
- `RemapClosedDueDate` (`bool`) — tag ``json:"remap_closed_due_date,omitempty"``: RemapClosedDueDate reports whether closed task due dates are remapped.

#### `type SpaceFeatures` (struct)

```go
type SpaceFeatures struct {
	// DueDates configures due dates and remapping.
	DueDates *SpaceDueDatesFeature `json:"due_dates,omitempty"`
	// Sprints configures sprint support.
	Sprints *FeatureToggle `json:"sprints,omitempty"`
	// TimeTracking configures time tracking.
	TimeTracking *FeatureToggle `json:"time_tracking,omitempty"`
	// Points configures sprint points.
	Points *FeatureToggle `json:"points,omitempty"`
	// CustomItems configures custom task types.
	CustomItems *FeatureToggle `json:"custom_items,omitempty"`
	// Priorities configures task priorities.
	Priorities *FeatureToggle `json:"priorities,omitempty"`
	// Tags configures task tags.
	Tags *FeatureToggle `json:"tags,omitempty"`
	// TimeEstimates configures time estimates.
	TimeEstimates *SpaceTimeEstimatesFeature `json:"time_estimates,omitempty"`
	// CheckUnresolved configures unresolved item warnings.
	CheckUnresolved *FeatureToggle `json:"check_unresolved,omitempty"`
	// Zoom configures Zoom integration.
	Zoom *FeatureToggle `json:"zoom,omitempty"`
	// Milestones configures milestones.
	Milestones *FeatureToggle `json:"milestones,omitempty"`
	// CustomFields configures custom fields.
	CustomFields *FeatureToggle `json:"custom_fields,omitempty"`
	// RemapDependencies configures dependency date remapping.
	RemapDependencies *FeatureToggle `json:"remap_dependencies,omitempty"`
	// DependencyWarning configures incomplete dependency warnings.
	DependencyWarning *FeatureToggle `json:"dependency_warning,omitempty"`
	// StatusPies configures status pie charts.
	StatusPies *FeatureToggle `json:"status_pies,omitempty"`
	// MultipleAssignees configures multiple assignees per task.
	MultipleAssignees *FeatureToggle `json:"multiple_assignees,omitempty"`
	// Emails configures email integration.
	Emails *FeatureToggle `json:"emails,omitempty"`
	// Checklists configures checklists.
	Checklists *FeatureToggle `json:"checklists,omitempty"`
	// Portfolios configures portfolios.
	Portfolios *FeatureToggle `json:"portfolios,omitempty"`
	// Extra preserves undocumented Space feature toggles across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SpaceFeatures holds feature flags enabled on a ClickUp Space.

**Campos:**

- `DueDates` (`*SpaceDueDatesFeature`) — tag ``json:"due_dates,omitempty"``: DueDates configures due dates and remapping.
- `Sprints` (`*FeatureToggle`) — tag ``json:"sprints,omitempty"``: Sprints configures sprint support.
- `TimeTracking` (`*FeatureToggle`) — tag ``json:"time_tracking,omitempty"``: TimeTracking configures time tracking.
- `Points` (`*FeatureToggle`) — tag ``json:"points,omitempty"``: Points configures sprint points.
- `CustomItems` (`*FeatureToggle`) — tag ``json:"custom_items,omitempty"``: CustomItems configures custom task types.
- `Priorities` (`*FeatureToggle`) — tag ``json:"priorities,omitempty"``: Priorities configures task priorities.
- `Tags` (`*FeatureToggle`) — tag ``json:"tags,omitempty"``: Tags configures task tags.
- `TimeEstimates` (`*SpaceTimeEstimatesFeature`) — tag ``json:"time_estimates,omitempty"``: TimeEstimates configures time estimates.
- `CheckUnresolved` (`*FeatureToggle`) — tag ``json:"check_unresolved,omitempty"``: CheckUnresolved configures unresolved item warnings.
- `Zoom` (`*FeatureToggle`) — tag ``json:"zoom,omitempty"``: Zoom configures Zoom integration.
- `Milestones` (`*FeatureToggle`) — tag ``json:"milestones,omitempty"``: Milestones configures milestones.
- `CustomFields` (`*FeatureToggle`) — tag ``json:"custom_fields,omitempty"``: CustomFields configures custom fields.
- `RemapDependencies` (`*FeatureToggle`) — tag ``json:"remap_dependencies,omitempty"``: RemapDependencies configures dependency date remapping.
- `DependencyWarning` (`*FeatureToggle`) — tag ``json:"dependency_warning,omitempty"``: DependencyWarning configures incomplete dependency warnings.
- `StatusPies` (`*FeatureToggle`) — tag ``json:"status_pies,omitempty"``: StatusPies configures status pie charts.
- `MultipleAssignees` (`*FeatureToggle`) — tag ``json:"multiple_assignees,omitempty"``: MultipleAssignees configures multiple assignees per task.
- `Emails` (`*FeatureToggle`) — tag ``json:"emails,omitempty"``: Emails configures email integration.
- `Checklists` (`*FeatureToggle`) — tag ``json:"checklists,omitempty"``: Checklists configures checklists.
- `Portfolios` (`*FeatureToggle`) — tag ``json:"portfolios,omitempty"``: Portfolios configures portfolios.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented Space feature toggles across round-trips.

**Métodos:**

```go
func (v SpaceFeatures) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SpaceFeatures, re-emitting any preserved Extra fields.

```go
func (v *SpaceFeatures) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SpaceFeatures, capturing unknown fields in Extra.

#### `type SpaceRef` (struct)

```go
type SpaceRef struct {
	// ID is the Space identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Space name, when included.
	Name string `json:"name,omitempty"`
	// Access reports whether the caller has access to the Space.
	Access *bool `json:"access,omitempty"`
}
```

SpaceRef is a lightweight reference to a ClickUp Space embedded in Folders,
Lists, and Tasks.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Space identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Space name, when included.
- `Access` (`*bool`) — tag ``json:"access,omitempty"``: Access reports whether the caller has access to the Space.

#### `type SpaceTimeEstimatesFeature` (struct)

```go
type SpaceTimeEstimatesFeature struct {
	// Enabled reports whether time estimates are enabled.
	Enabled bool `json:"enabled,omitempty"`
	// Rollup reports whether subtask time estimates roll up to parent tasks.
	Rollup bool `json:"rollup,omitempty"`
	// PerAssignee reports whether per-assignee time estimates are enabled.
	PerAssignee bool `json:"per_assignee,omitempty"`
}
```

SpaceTimeEstimatesFeature configures time estimates on a Space.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled,omitempty"``: Enabled reports whether time estimates are enabled.
- `Rollup` (`bool`) — tag ``json:"rollup,omitempty"``: Rollup reports whether subtask time estimates roll up to parent tasks.
- `PerAssignee` (`bool`) — tag ``json:"per_assignee,omitempty"``: PerAssignee reports whether per-assignee time estimates are enabled.

#### `type SpaceWriteRequest` (struct)

```go
type SpaceWriteRequest struct {
	// Name is the Space name.
	Name string `json:"name,omitempty"`
	// Color is the Space hex color (update).
	Color *string `json:"color,omitempty"`
	// Private reports whether the Space is private (update).
	Private *bool `json:"private,omitempty"`
	// AdminCanManage reports whether Workspace admins can manage this Space (update).
	AdminCanManage *bool `json:"admin_can_manage,omitempty"`
	// MultipleAssignees enables multiple assignees per task.
	MultipleAssignees *bool `json:"multiple_assignees,omitempty"`
	// Features configures Space feature toggles.
	Features *SpaceFeatures `json:"features,omitempty"`
}
```

SpaceWriteRequest is the request payload for [SpacesService.Create] and
[SpacesService.Update].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Space name.
- `Color` (`*string`) — tag ``json:"color,omitempty"``: Color is the Space hex color (update).
- `Private` (`*bool`) — tag ``json:"private,omitempty"``: Private reports whether the Space is private (update).
- `AdminCanManage` (`*bool`) — tag ``json:"admin_can_manage,omitempty"``: AdminCanManage reports whether Workspace admins can manage this Space (update).
- `MultipleAssignees` (`*bool`) — tag ``json:"multiple_assignees,omitempty"``: MultipleAssignees enables multiple assignees per task.
- `Features` (`*SpaceFeatures`) — tag ``json:"features,omitempty"``: Features configures Space feature toggles.

#### `type SpacesListOptions` (struct)

```go
type SpacesListOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
}
```

SpacesListOptions holds optional query parameters for [SpacesService.List].

**Campos:**

- `Archived` (`*bool`): Archived sets the archived query parameter.

#### `type SpacesListResponse` (struct)

```go
type SpacesListResponse struct {
	// Spaces lists Spaces in the Workspace.
	Spaces []Space `json:"spaces,omitempty"`
}
```

SpacesListResponse is the envelope returned by [SpacesService.List].

**Campos:**

- `Spaces` (`[]Space`) — tag ``json:"spaces,omitempty"``: Spaces lists Spaces in the Workspace.

#### `type SpacesService` (struct)

```go
type SpacesService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

SpacesService provides operations for ClickUp Spaces endpoints.

**Métodos:**

```go
func (s *SpacesService) Create(ctx context.Context, workspaceID string, req SpaceWriteRequest) (Space, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req SpaceWriteRequest`
- **Retornos:** `Space`, `*Response`, `error`

Create calls POST /v2/team/{team_id}/space (Create Space).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *SpacesService) Delete(ctx context.Context, spaceID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/space/{space_id} (Delete Space).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *SpacesService) Get(ctx context.Context, spaceID string) (Space, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`
- **Retornos:** `Space`, `*Response`, `error`

Get calls GET /v2/space/{space_id} (Get Space).

```go
func (s *SpacesService) List(ctx context.Context, workspaceID string, opts *SpacesListOptions) (SpacesListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *SpacesListOptions`
- **Retornos:** `SpacesListResponse`, `*Response`, `error`

List calls GET /v2/team/{team_id}/space (Get Spaces).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *SpacesService) Update(ctx context.Context, spaceID string, req SpaceWriteRequest) (Space, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `req SpaceWriteRequest`
- **Retornos:** `Space`, `*Response`, `error`

Update calls PUT /v2/space/{space_id} (Update Space).

#### `type Status` (struct)

```go
type Status struct {
	// ID is the unique status identifier.
	ID StringID `json:"id,omitempty"`
	// Status is the status label (for example, "to do", "in progress", "complete").
	Status string `json:"status,omitempty"`
	// Color is the hex color code of the status.
	Color string `json:"color,omitempty"`
	// Orderindex is the display order of the status (string or number in ClickUp).
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Type is the status category (for example, "open", "custom", "closed").
	Type string `json:"type,omitempty"`
	// HideLabel reports whether the status label is hidden on List badges.
	HideLabel *bool `json:"hide_label,omitempty"`
	// StatusGroup is the status group identifier on list template responses.
	StatusGroup StringID `json:"status_group,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Status represents a ClickUp workflow status on Spaces, Folders, Lists, and
Tasks. On unmarshaling it accepts a JSON object, a plain status string, or
JSON null.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the unique status identifier.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the status label (for example, "to do", "in progress", "complete").
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the hex color code of the status.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the display order of the status (string or number in ClickUp).
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the status category (for example, "open", "custom", "closed").
- `HideLabel` (`*bool`) — tag ``json:"hide_label,omitempty"``: HideLabel reports whether the status label is hidden on List badges.
- `StatusGroup` (`StringID`) — tag ``json:"status_group,omitempty"``: StatusGroup is the status group identifier on list template responses.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Status) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Status, re-emitting any preserved Extra fields.

```go
func (v *Status) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Status from a JSON object, a plain string, or null,
capturing unknown fields in Extra.

#### `type StringID` (named)

```go
type StringID string
```

StringID is a ClickUp resource identifier represented as a string in Go. On
JSON unmarshaling it accepts a JSON string, a JSON number (converted to its
canonical string form), or JSON null (leaving the receiver unchanged).

**Métodos:**

```go
func (id StringID) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes id as a JSON string.

```go
func (id StringID) String() string
```

- **Retornos:** `string`

String returns the identifier as a plain string.

```go
func (id *StringID) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string, number, or null into id.

#### `type Tag` (struct)

```go
type Tag struct {
	// Name is the tag label.
	Name string `json:"name,omitempty"`
	// TagFg is the foreground hex color.
	TagFg string `json:"tag_fg,omitempty"`
	// TagBg is the background hex color.
	TagBg string `json:"tag_bg,omitempty"`
	// Creator is the numeric user ID of the tag creator.
	Creator FlexInt `json:"creator,omitempty"`
	// ProjectID is the Space identifier that owns the tag, if present.
	ProjectID StringID `json:"project_id,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Tag represents a ClickUp tag on Spaces, Tasks, and Time Entries.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the tag label.
- `TagFg` (`string`) — tag ``json:"tag_fg,omitempty"``: TagFg is the foreground hex color.
- `TagBg` (`string`) — tag ``json:"tag_bg,omitempty"``: TagBg is the background hex color.
- `Creator` (`FlexInt`) — tag ``json:"creator,omitempty"``: Creator is the numeric user ID of the tag creator.
- `ProjectID` (`StringID`) — tag ``json:"project_id,omitempty"``: ProjectID is the Space identifier that owns the tag, if present.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Tag) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Tag, re-emitting any preserved Extra fields.

```go
func (v *Tag) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Tag, capturing unknown fields in Extra.

#### `type TagResponse` (struct)

```go
type TagResponse struct {
	// Tag is the updated Space tag.
	Tag Tag `json:"tag,omitzero"`
}
```

TagResponse is the envelope returned by [TagsService.UpdateSpaceTag].

**Campos:**

- `Tag` (`Tag`) — tag ``json:"tag,omitzero"``: Tag is the updated Space tag.

#### `type TagsAddToTaskOptions` (struct)

```go
type TagsAddToTaskOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TagsAddToTaskOptions holds optional query parameters for [TagsService.AddToTask].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TagsCreateSpaceTagRequest` (struct)

```go
type TagsCreateSpaceTagRequest struct {
	// Tag is the tag field.
	Tag TagsCreateSpaceTagRequestTag `json:"tag,omitzero"`
}
```

TagsCreateSpaceTagRequest represents a ClickUp API Tags object.

**Campos:**

- `Tag` (`TagsCreateSpaceTagRequestTag`) — tag ``json:"tag,omitzero"``: Tag is the tag field.

#### `type TagsCreateSpaceTagRequestTag` (struct)

```go
type TagsCreateSpaceTagRequestTag struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// TagFg is the tag_fg field.
	TagFg string `json:"tag_fg,omitempty"`
	// TagBg is the tag_bg field.
	TagBg string `json:"tag_bg,omitempty"`
}
```

TagsCreateSpaceTagRequestTag represents a ClickUp API Tags object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `TagFg` (`string`) — tag ``json:"tag_fg,omitempty"``: TagFg is the tag_fg field.
- `TagBg` (`string`) — tag ``json:"tag_bg,omitempty"``: TagBg is the tag_bg field.

#### `type TagsDeleteSpaceTagRequest` (struct)

```go
type TagsDeleteSpaceTagRequest struct {
	// Tag is the tag definition to delete.
	Tag Tag `json:"tag,omitzero"`
}
```

TagsDeleteSpaceTagRequest represents a ClickUp API Tags object.

**Campos:**

- `Tag` (`Tag`) — tag ``json:"tag,omitzero"``: Tag is the tag definition to delete.

#### `type TagsListResponse` (struct)

```go
type TagsListResponse struct {
	// Tags lists tags defined on the Space.
	Tags []Tag `json:"tags,omitempty"`
}
```

TagsListResponse is the envelope returned by [TagsService.ListSpaceTags].

**Campos:**

- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``: Tags lists tags defined on the Space.

#### `type TagsRemoveFromTaskOptions` (struct)

```go
type TagsRemoveFromTaskOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TagsRemoveFromTaskOptions holds optional query parameters for [TagsService.RemoveFromTask].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TagsService` (struct)

```go
type TagsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

TagsService provides operations for ClickUp Tags endpoints.

**Métodos:**

```go
func (s *TagsService) AddToTask(ctx context.Context, taskID string, tagName string, opts *TagsAddToTaskOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `tagName string`, `opts *TagsAddToTaskOptions`
- **Retornos:** `*Response`, `error`

AddToTask calls POST /v2/task/{task_id}/tag/{tag_name} (Add Tag To Task).

```go
func (s *TagsService) CreateSpaceTag(ctx context.Context, spaceID string, req TagsCreateSpaceTagRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `req TagsCreateSpaceTagRequest`
- **Retornos:** `*Response`, `error`

CreateSpaceTag calls POST /v2/space/{space_id}/tag (Create Space Tag).

```go
func (s *TagsService) DeleteSpaceTag(ctx context.Context, spaceID string, tagName string, req TagsDeleteSpaceTagRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `tagName string`, `req TagsDeleteSpaceTagRequest`
- **Retornos:** `*Response`, `error`

DeleteSpaceTag calls DELETE /v2/space/{space_id}/tag/{tag_name} (Delete Space Tag).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TagsService) ListSpaceTags(ctx context.Context, spaceID string) (TagsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`
- **Retornos:** `TagsListResponse`, `*Response`, `error`

ListSpaceTags calls GET /v2/space/{space_id}/tag (Get Space Tags).

```go
func (s *TagsService) RemoveFromTask(ctx context.Context, taskID string, tagName string, opts *TagsRemoveFromTaskOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `tagName string`, `opts *TagsRemoveFromTaskOptions`
- **Retornos:** `*Response`, `error`

RemoveFromTask calls DELETE /v2/task/{task_id}/tag/{tag_name} (Remove Tag From Task).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TagsService) UpdateSpaceTag(ctx context.Context, spaceID string, tagName string, req TagsUpdateSpaceTagRequest) (TagResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `tagName string`, `req TagsUpdateSpaceTagRequest`
- **Retornos:** `TagResponse`, `*Response`, `error`

UpdateSpaceTag calls PUT /v2/space/{space_id}/tag/{tag_name} (Edit Space Tag).

#### `type TagsUpdateSpaceTagRequest` (struct)

```go
type TagsUpdateSpaceTagRequest struct {
	// Tag is the tag field.
	Tag TagsUpdateSpaceTagRequestTag `json:"tag,omitzero"`
}
```

TagsUpdateSpaceTagRequest represents a ClickUp API Tags object.

**Campos:**

- `Tag` (`TagsUpdateSpaceTagRequestTag`) — tag ``json:"tag,omitzero"``: Tag is the tag field.

#### `type TagsUpdateSpaceTagRequestTag` (struct)

```go
type TagsUpdateSpaceTagRequestTag struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// FgColor is the fg_color field.
	FgColor string `json:"fg_color,omitempty"`
	// BgColor is the bg_color field.
	BgColor string `json:"bg_color,omitempty"`
}
```

TagsUpdateSpaceTagRequestTag represents a ClickUp API Tags object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `FgColor` (`string`) — tag ``json:"fg_color,omitempty"``: FgColor is the fg_color field.
- `BgColor` (`string`) — tag ``json:"bg_color,omitempty"``: BgColor is the bg_color field.

#### `type Task` (struct)

```go
type Task struct {
	// ID is the unique ClickUp task identifier.
	ID StringID `json:"id,omitempty"`
	// CustomID is the custom task identifier (for example, "PROJ-42"), if enabled.
	CustomID string `json:"custom_id,omitempty"`
	// CustomItemID is the Custom Task Type identifier (0 or null for standard tasks).
	CustomItemID *FlexInt `json:"custom_item_id,omitempty"`
	// Name is the task title.
	Name string `json:"name,omitempty"`
	// TextContent is the plain-text task description.
	TextContent string `json:"text_content,omitempty"`
	// Description is the task description (plain text or formatted).
	Description string `json:"description,omitempty"`
	// MarkdownDescription is the task description in Markdown, when requested.
	MarkdownDescription string `json:"markdown_description,omitempty"`
	// Status is the task's current workflow [Status].
	Status Status `json:"status,omitzero"`
	// Orderindex is the task's ordering position within its List.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// DateUpdated is the last update timestamp in milliseconds.
	DateUpdated EpochMillis `json:"date_updated,omitempty"`
	// DateClosed is the timestamp when the task was closed, if closed.
	DateClosed EpochMillis `json:"date_closed,omitempty"`
	// DateDone is the timestamp when the task was marked done, if applicable.
	DateDone EpochMillis `json:"date_done,omitempty"`
	// Archived reports whether the task is archived.
	Archived bool `json:"archived,omitempty"`
	// Creator is the [User] who created the task.
	Creator User `json:"creator,omitzero"`
	// Assignees lists the users assigned to the task.
	Assignees []User `json:"assignees,omitempty"`
	// GroupAssignees lists user groups assigned to the task.
	GroupAssignees []UserGroup `json:"group_assignees,omitempty"`
	// Watchers lists users watching the task.
	Watchers []User `json:"watchers,omitempty"`
	// Checklists lists checklists attached to the task.
	Checklists []Checklist `json:"checklists,omitempty"`
	// Tags lists tags applied to the task.
	Tags []Tag `json:"tags,omitempty"`
	// Parent is the parent task identifier if this task is a subtask.
	Parent StringID `json:"parent,omitempty"`
	// TopLevelParent is the root task identifier for nested subtasks.
	TopLevelParent StringID `json:"top_level_parent,omitempty"`
	// Priority is the task's [Priority], or nil when unset.
	Priority *Priority `json:"priority,omitempty"`
	// DueDate is the due date timestamp in milliseconds.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// DueDateTime reports whether DueDate includes a specific time of day.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// StartDate is the start date timestamp in milliseconds.
	StartDate EpochMillis `json:"start_date,omitempty"`
	// StartDateTime reports whether StartDate includes a specific time of day.
	StartDateTime *bool `json:"start_date_time,omitempty"`
	// Points is the sprint point estimate, if set.
	Points *float64 `json:"points,omitempty"`
	// TimeEstimate is the estimated duration in milliseconds.
	TimeEstimate FlexInt `json:"time_estimate,omitempty"`
	// TimeSpent is the tracked duration in milliseconds.
	TimeSpent FlexInt `json:"time_spent,omitempty"`
	// CustomFields lists custom fields and values on the task.
	CustomFields []CustomField `json:"custom_fields,omitempty"`
	// Dependencies lists task dependencies.
	Dependencies []TaskDependency `json:"dependencies,omitempty"`
	// LinkedTasks lists linked tasks.
	LinkedTasks []TaskLink `json:"linked_tasks,omitempty"`
	// Locations lists additional Lists (Tasks in Multiple Lists) containing this task.
	Locations []ListRef `json:"locations,omitempty"`
	// TeamID is the Workspace identifier owning this task.
	TeamID StringID `json:"team_id,omitempty"`
	// URL is the ClickUp web URL for the task.
	URL string `json:"url,omitempty"`
	// Sharing describes public sharing settings for the task.
	Sharing *TaskSharing `json:"sharing,omitempty"`
	// PermissionLevel is the caller's permission level on the task.
	PermissionLevel string `json:"permission_level,omitempty"`
	// List references the task's home List.
	List ListRef `json:"list,omitzero"`
	// Project references the task's parent Folder (legacy alias for Folder).
	Project FolderRef `json:"project,omitzero"`
	// Folder references the task's parent Folder.
	Folder FolderRef `json:"folder,omitzero"`
	// Space references the task's parent Space.
	Space SpaceRef `json:"space,omitzero"`
	// Subtasks lists nested subtasks when include_subtasks=true.
	Subtasks []Task `json:"subtasks,omitempty"`
	// Attachments lists file attachments on the task.
	Attachments []Attachment `json:"attachments,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Task represents a ClickUp Task returned by Get, Create, Update, List,
ListFiltered, View Tasks, Merge, and CreateFromTemplate.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the unique ClickUp task identifier.
- `CustomID` (`string`) — tag ``json:"custom_id,omitempty"``: CustomID is the custom task identifier (for example, "PROJ-42"), if enabled.
- `CustomItemID` (`*FlexInt`) — tag ``json:"custom_item_id,omitempty"``: CustomItemID is the Custom Task Type identifier (0 or null for standard tasks).
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the task title.
- `TextContent` (`string`) — tag ``json:"text_content,omitempty"``: TextContent is the plain-text task description.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the task description (plain text or formatted).
- `MarkdownDescription` (`string`) — tag ``json:"markdown_description,omitempty"``: MarkdownDescription is the task description in Markdown, when requested.
- `Status` (`Status`) — tag ``json:"status,omitzero"``: Status is the task's current workflow [Status].
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the task's ordering position within its List.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `DateUpdated` (`EpochMillis`) — tag ``json:"date_updated,omitempty"``: DateUpdated is the last update timestamp in milliseconds.
- `DateClosed` (`EpochMillis`) — tag ``json:"date_closed,omitempty"``: DateClosed is the timestamp when the task was closed, if closed.
- `DateDone` (`EpochMillis`) — tag ``json:"date_done,omitempty"``: DateDone is the timestamp when the task was marked done, if applicable.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the task is archived.
- `Creator` (`User`) — tag ``json:"creator,omitzero"``: Creator is the [User] who created the task.
- `Assignees` (`[]User`) — tag ``json:"assignees,omitempty"``: Assignees lists the users assigned to the task.
- `GroupAssignees` (`[]UserGroup`) — tag ``json:"group_assignees,omitempty"``: GroupAssignees lists user groups assigned to the task.
- `Watchers` (`[]User`) — tag ``json:"watchers,omitempty"``: Watchers lists users watching the task.
- `Checklists` (`[]Checklist`) — tag ``json:"checklists,omitempty"``: Checklists lists checklists attached to the task.
- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``: Tags lists tags applied to the task.
- `Parent` (`StringID`) — tag ``json:"parent,omitempty"``: Parent is the parent task identifier if this task is a subtask.
- `TopLevelParent` (`StringID`) — tag ``json:"top_level_parent,omitempty"``: TopLevelParent is the root task identifier for nested subtasks.
- `Priority` (`*Priority`) — tag ``json:"priority,omitempty"``: Priority is the task's [Priority], or nil when unset.
- `DueDate` (`EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the due date timestamp in milliseconds.
- `DueDateTime` (`*bool`) — tag ``json:"due_date_time,omitempty"``: DueDateTime reports whether DueDate includes a specific time of day.
- `StartDate` (`EpochMillis`) — tag ``json:"start_date,omitempty"``: StartDate is the start date timestamp in milliseconds.
- `StartDateTime` (`*bool`) — tag ``json:"start_date_time,omitempty"``: StartDateTime reports whether StartDate includes a specific time of day.
- `Points` (`*float64`) — tag ``json:"points,omitempty"``: Points is the sprint point estimate, if set.
- `TimeEstimate` (`FlexInt`) — tag ``json:"time_estimate,omitempty"``: TimeEstimate is the estimated duration in milliseconds.
- `TimeSpent` (`FlexInt`) — tag ``json:"time_spent,omitempty"``: TimeSpent is the tracked duration in milliseconds.
- `CustomFields` (`[]CustomField`) — tag ``json:"custom_fields,omitempty"``: CustomFields lists custom fields and values on the task.
- `Dependencies` (`[]TaskDependency`) — tag ``json:"dependencies,omitempty"``: Dependencies lists task dependencies.
- `LinkedTasks` (`[]TaskLink`) — tag ``json:"linked_tasks,omitempty"``: LinkedTasks lists linked tasks.
- `Locations` (`[]ListRef`) — tag ``json:"locations,omitempty"``: Locations lists additional Lists (Tasks in Multiple Lists) containing this task.
- `TeamID` (`StringID`) — tag ``json:"team_id,omitempty"``: TeamID is the Workspace identifier owning this task.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the ClickUp web URL for the task.
- `Sharing` (`*TaskSharing`) — tag ``json:"sharing,omitempty"``: Sharing describes public sharing settings for the task.
- `PermissionLevel` (`string`) — tag ``json:"permission_level,omitempty"``: PermissionLevel is the caller's permission level on the task.
- `List` (`ListRef`) — tag ``json:"list,omitzero"``: List references the task's home List.
- `Project` (`FolderRef`) — tag ``json:"project,omitzero"``: Project references the task's parent Folder (legacy alias for Folder).
- `Folder` (`FolderRef`) — tag ``json:"folder,omitzero"``: Folder references the task's parent Folder.
- `Space` (`SpaceRef`) — tag ``json:"space,omitzero"``: Space references the task's parent Space.
- `Subtasks` (`[]Task`) — tag ``json:"subtasks,omitempty"``: Subtasks lists nested subtasks when include_subtasks=true.
- `Attachments` (`[]Attachment`) — tag ``json:"attachments,omitempty"``: Attachments lists file attachments on the task.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Task) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Task, re-emitting any preserved Extra fields.

```go
func (v *Task) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Task, capturing unknown fields in Extra.

#### `type TaskDependency` (struct)

```go
type TaskDependency struct {
	// TaskID is the dependent task identifier.
	TaskID StringID `json:"task_id,omitempty"`
	// DependsOn is the prerequisite task identifier.
	DependsOn StringID `json:"depends_on,omitempty"`
	// Type is the dependency type code (0=waiting_on, 1=blocking).
	Type FlexInt `json:"type,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// UserID is the user who created the dependency.
	UserID StringID `json:"userid,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
	// ChainID is the optional dependency chain identifier.
	ChainID StringID `json:"chain_id,omitempty"`
}
```

TaskDependency represents a waiting-on or blocking dependency between tasks.

**Campos:**

- `TaskID` (`StringID`) — tag ``json:"task_id,omitempty"``: TaskID is the dependent task identifier.
- `DependsOn` (`StringID`) — tag ``json:"depends_on,omitempty"``: DependsOn is the prerequisite task identifier.
- `Type` (`FlexInt`) — tag ``json:"type,omitempty"``: Type is the dependency type code (0=waiting_on, 1=blocking).
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `UserID` (`StringID`) — tag ``json:"userid,omitempty"``: UserID is the user who created the dependency.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the Workspace identifier.
- `ChainID` (`StringID`) — tag ``json:"chain_id,omitempty"``: ChainID is the optional dependency chain identifier.

#### `type TaskLink` (struct)

```go
type TaskLink struct {
	// TaskID is the source task identifier.
	TaskID StringID `json:"task_id,omitempty"`
	// LinkID is the linked task identifier.
	LinkID StringID `json:"link_id,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// UserID is the user who created the link.
	UserID StringID `json:"userid,omitempty"`
	// WorkspaceID is the Workspace identifier.
	WorkspaceID StringID `json:"workspace_id,omitempty"`
}
```

TaskLink represents a bidirectional link between two ClickUp tasks.

**Campos:**

- `TaskID` (`StringID`) — tag ``json:"task_id,omitempty"``: TaskID is the source task identifier.
- `LinkID` (`StringID`) — tag ``json:"link_id,omitempty"``: LinkID is the linked task identifier.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `UserID` (`StringID`) — tag ``json:"userid,omitempty"``: UserID is the user who created the link.
- `WorkspaceID` (`StringID`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the Workspace identifier.

#### `type TaskResponse` (struct)

```go
type TaskResponse struct {
	// Task is the updated ClickUp task.
	Task Task `json:"task,omitzero"`
}
```

TaskResponse is the envelope returned by [TasksService.AddLink] and
[TasksService.DeleteLink].

**Campos:**

- `Task` (`Task`) — tag ``json:"task,omitzero"``: Task is the updated ClickUp task.

#### `type TaskSharing` (struct)

```go
type TaskSharing struct {
	// Public reports whether the task is publicly shared.
	Public bool `json:"public,omitempty"`
	// PublicShareExpiresOn is the expiration timestamp for public sharing.
	PublicShareExpiresOn EpochMillis `json:"public_share_expires_on,omitempty"`
	// PublicFields lists field names exposed on the public share page.
	PublicFields []string `json:"public_fields,omitempty"`
	// Token is the public share access token wrapped in [Secret].
	Token Secret `json:"token,omitzero"`
	// SEOOptimized reports whether search indexing is enabled for the public link.
	SEOOptimized bool `json:"seo_optimized,omitempty"`
}
```

TaskSharing describes public sharing settings for a ClickUp [Task].

**Campos:**

- `Public` (`bool`) — tag ``json:"public,omitempty"``: Public reports whether the task is publicly shared.
- `PublicShareExpiresOn` (`EpochMillis`) — tag ``json:"public_share_expires_on,omitempty"``: PublicShareExpiresOn is the expiration timestamp for public sharing.
- `PublicFields` (`[]string`) — tag ``json:"public_fields,omitempty"``: PublicFields lists field names exposed on the public share page.
- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token is the public share access token wrapped in [Secret].
- `SEOOptimized` (`bool`) — tag ``json:"seo_optimized,omitempty"``: SEOOptimized reports whether search indexing is enabled for the public link.

#### `type TaskTimeEstimatesData` (struct)

```go
type TaskTimeEstimatesData struct {
	// TotalTimeEstimate is the combined time estimate in milliseconds.
	TotalTimeEstimate FlexInt `json:"total_time_estimate,omitempty"`
	// AssigneeEstimates lists time estimates per assignee.
	AssigneeEstimates []TaskUserEstimate `json:"assignee_estimates,omitempty"`
	// GroupEstimates lists time estimates per user group.
	GroupEstimates []TaskUserEstimate `json:"group_estimates,omitempty"`
}
```

TaskTimeEstimatesData holds per-user and per-group time estimates for a task.

**Campos:**

- `TotalTimeEstimate` (`FlexInt`) — tag ``json:"total_time_estimate,omitempty"``: TotalTimeEstimate is the combined time estimate in milliseconds.
- `AssigneeEstimates` (`[]TaskUserEstimate`) — tag ``json:"assignee_estimates,omitempty"``: AssigneeEstimates lists time estimates per assignee.
- `GroupEstimates` (`[]TaskUserEstimate`) — tag ``json:"group_estimates,omitempty"``: GroupEstimates lists time estimates per user group.

#### `type TaskTimeEstimatesResponse` (struct)

```go
type TaskTimeEstimatesResponse struct {
	// Data holds the task time estimates breakdown.
	Data TaskTimeEstimatesData `json:"data,omitzero"`
}
```

TaskTimeEstimatesResponse is the envelope returned by
[TasksService.TimeEstimatesByUser].

**Campos:**

- `Data` (`TaskTimeEstimatesData`) — tag ``json:"data,omitzero"``: Data holds the task time estimates breakdown.

#### `type TaskTimeEstimatesUpdateData` (struct)

```go
type TaskTimeEstimatesUpdateData struct {
	// TotalTimeEstimate is the combined time estimate in milliseconds.
	TotalTimeEstimate FlexInt `json:"total_time_estimate,omitempty"`
	// AssigneeEstimates lists updated time estimates per assignee.
	AssigneeEstimates []TaskUserEstimate `json:"assignee_estimates,omitempty"`
	// UpdatedEstimates lists updated time estimates.
	UpdatedEstimates []TaskUserEstimate `json:"updated_estimates,omitempty"`
}
```

TaskTimeEstimatesUpdateData holds updated time estimates for a task.

**Campos:**

- `TotalTimeEstimate` (`FlexInt`) — tag ``json:"total_time_estimate,omitempty"``: TotalTimeEstimate is the combined time estimate in milliseconds.
- `AssigneeEstimates` (`[]TaskUserEstimate`) — tag ``json:"assignee_estimates,omitempty"``: AssigneeEstimates lists updated time estimates per assignee.
- `UpdatedEstimates` (`[]TaskUserEstimate`) — tag ``json:"updated_estimates,omitempty"``: UpdatedEstimates lists updated time estimates.

#### `type TaskTimeEstimatesUpdateResponse` (struct)

```go
type TaskTimeEstimatesUpdateResponse struct {
	// Data holds the updated task time estimates.
	Data TaskTimeEstimatesUpdateData `json:"data,omitzero"`
}
```

TaskTimeEstimatesUpdateResponse is the envelope returned by
[TasksService.ReplaceTimeEstimatesByUser] and
[TasksService.UpdateTimeEstimatesByUser].

**Campos:**

- `Data` (`TaskTimeEstimatesUpdateData`) — tag ``json:"data,omitzero"``: Data holds the updated task time estimates.

#### `type TaskTimeInStatus` (struct)

```go
type TaskTimeInStatus struct {
	// CurrentStatus holds time spent in the task's current status.
	CurrentStatus TimeInStatusEntry `json:"current_status,omitzero"`
	// StatusHistory lists time spent in each historical status.
	StatusHistory []TimeInStatusEntry `json:"status_history,omitempty"`
}
```

TaskTimeInStatus represents the time-in-status response for a single task.

**Campos:**

- `CurrentStatus` (`TimeInStatusEntry`) — tag ``json:"current_status,omitzero"``: CurrentStatus holds time spent in the task's current status.
- `StatusHistory` (`[]TimeInStatusEntry`) — tag ``json:"status_history,omitempty"``: StatusHistory lists time spent in each historical status.

#### `type TaskUserEstimate` (struct)

```go
type TaskUserEstimate struct {
	// Assignee is the user ID (string or number).
	Assignee StringID `json:"assignee,omitempty"`
	// GroupID is the user group ID for group estimates, if applicable.
	GroupID StringID `json:"group_id,omitempty"`
	// TimeEstimate is the estimated duration in milliseconds.
	TimeEstimate FlexInt `json:"time_estimate,omitempty"`
}
```

TaskUserEstimate represents one assignee's time estimate entry returned by
ClickUp v3 time_estimates_by_user endpoints.

**Campos:**

- `Assignee` (`StringID`) — tag ``json:"assignee,omitempty"``: Assignee is the user ID (string or number).
- `GroupID` (`StringID`) — tag ``json:"group_id,omitempty"``: GroupID is the user group ID for group estimates, if applicable.
- `TimeEstimate` (`FlexInt`) — tag ``json:"time_estimate,omitempty"``: TimeEstimate is the estimated duration in milliseconds.

#### `type TasksAddDependencyOptions` (struct)

```go
type TasksAddDependencyOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TasksAddDependencyOptions holds optional query parameters for [TasksService.AddDependency].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TasksAddDependencyRequest` (struct)

```go
type TasksAddDependencyRequest struct {
	// DependsOn is the depends_on field.
	DependsOn *string `json:"depends_on,omitempty"`
	// DependencyOf is the dependency_of field.
	DependencyOf *string `json:"dependency_of,omitempty"`
}
```

TasksAddDependencyRequest represents a ClickUp API Tasks object.

**Campos:**

- `DependsOn` (`*string`) — tag ``json:"depends_on,omitempty"``: DependsOn is the depends_on field.
- `DependencyOf` (`*string`) — tag ``json:"dependency_of,omitempty"``: DependencyOf is the dependency_of field.

#### `type TasksAddLinkOptions` (struct)

```go
type TasksAddLinkOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TasksAddLinkOptions holds optional query parameters for [TasksService.AddLink].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TasksBulkTimeInStatusOptions` (struct)

```go
type TasksBulkTimeInStatusOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// TaskIDs sets the task_ids query parameter.
	TaskIDs string
}
```

TasksBulkTimeInStatusOptions holds optional query parameters for [TasksService.BulkTimeInStatus].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
- `TaskIDs` (`string`): TaskIDs sets the task_ids query parameter.

#### `type TasksBulkTimeInStatusResponse` (struct)

```go
type TasksBulkTimeInStatusResponse struct {
	// Field27075wz is the 27075wz field.
	Field27075wz TasksBulkTimeInStatusResponseField27075wz `json:"27075wz,omitzero"`
	// Field20bbn28 is the 20bbn28 field.
	Field20bbn28 TasksBulkTimeInStatusResponseField27075wz `json:"20bbn28,omitzero"`
}
```

TasksBulkTimeInStatusResponse represents a ClickUp API Tasks object.

**Campos:**

- `Field27075wz` (`TasksBulkTimeInStatusResponseField27075wz`) — tag ``json:"27075wz,omitzero"``: Field27075wz is the 27075wz field.
- `Field20bbn28` (`TasksBulkTimeInStatusResponseField27075wz`) — tag ``json:"20bbn28,omitzero"``: Field20bbn28 is the 20bbn28 field.

#### `type TasksBulkTimeInStatusResponseField27075wz` (struct)

```go
type TasksBulkTimeInStatusResponseField27075wz struct {
	// CurrentStatus is the current_status field.
	CurrentStatus TimeInStatusEntry `json:"current_status,omitzero"`
	// StatusHistory is the status_history field.
	StatusHistory []TimeInStatusEntry `json:"status_history,omitempty"`
}
```

TasksBulkTimeInStatusResponseField27075wz represents a ClickUp API Tasks object.

**Campos:**

- `CurrentStatus` (`TimeInStatusEntry`) — tag ``json:"current_status,omitzero"``: CurrentStatus is the current_status field.
- `StatusHistory` (`[]TimeInStatusEntry`) — tag ``json:"status_history,omitempty"``: StatusHistory is the status_history field.

#### `type TasksCreateRequest` (struct)

```go
type TasksCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Description is the description field.
	Description *string `json:"description,omitempty"`
	// Assignees is the assignees field.
	Assignees []int64 `json:"assignees,omitempty"`
	// Archived is the archived field.
	Archived *bool `json:"archived,omitempty"`
	// GroupAssignees: Assign multiple user groups to the task.
	GroupAssignees []string `json:"group_assignees,omitempty"`
	// Tags is the tags field.
	Tags []string `json:"tags,omitempty"`
	// Status is the status field.
	Status *string `json:"status,omitempty"`
	// Priority is the priority field.
	Priority *int64 `json:"priority,omitempty"`
	// DueDate is the due_date field.
	DueDate *EpochMillis `json:"due_date,omitempty"`
	// DueDateTime is the due_date_time field.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// TimeEstimate is the time_estimate field.
	TimeEstimate *int64 `json:"time_estimate,omitempty"`
	// StartDate is the start_date field.
	StartDate *EpochMillis `json:"start_date,omitempty"`
	// StartDateTime is the start_date_time field.
	StartDateTime *bool `json:"start_date_time,omitempty"`
	// Points: Add Sprint Points to the task.
	Points *float64 `json:"points,omitempty"`
	// NotifyAll: If `notify_all` is true, the creator of the task will also be notified. Other assignees and watchers are always notif...
	NotifyAll *bool `json:"notify_all,omitempty"`
	// Parent: You can create a subtask by including an existing task ID.\ \ The `parent` task ID you include can be a subtask, but ...
	Parent *string `json:"parent,omitempty"`
	// MarkdownContent: Markdown formatted description for the task. If both `markdown_content` and `description` are provided, `markdown_con...
	MarkdownContent *string `json:"markdown_content,omitempty"`
	// LinksTo: Include a task ID to create a linked dependency with your new task.
	LinksTo *string `json:"links_to,omitempty"`
	// CheckRequiredCustomFields: When creating a task via API any required Custom Fields are ignored by default (`false`).\ \ You can enforce required...
	CheckRequiredCustomFields *bool `json:"check_required_custom_fields,omitempty"`
	// CustomFields: You can include one or more Custom Fields to set them when creating a new task.\ \ Custom Fields that use object and ...
	CustomFields []TasksCreateRequestCustomField `json:"custom_fields,omitempty"`
	// CustomItemID: The custom task type ID for this task. A value of `0` (default) creates a standard task type "Task".\ \ This determin...
	CustomItemID *float64 `json:"custom_item_id,omitempty"`
}
```

TasksCreateRequest represents a ClickUp API Tasks object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the description field.
- `Assignees` (`[]int64`) — tag ``json:"assignees,omitempty"``: Assignees is the assignees field.
- `Archived` (`*bool`) — tag ``json:"archived,omitempty"``: Archived is the archived field.
- `GroupAssignees` (`[]string`) — tag ``json:"group_assignees,omitempty"``: GroupAssignees: Assign multiple user groups to the task.
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``: Tags is the tags field.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status is the status field.
- `Priority` (`*int64`) — tag ``json:"priority,omitempty"``: Priority is the priority field.
- `DueDate` (`*EpochMillis`) — tag ``json:"due_date,omitempty"``: DueDate is the due_date field.
- `DueDateTime` (`*bool`) — tag ``json:"due_date_time,omitempty"``: DueDateTime is the due_date_time field.
- `TimeEstimate` (`*int64`) — tag ``json:"time_estimate,omitempty"``: TimeEstimate is the time_estimate field.
- `StartDate` (`*EpochMillis`) — tag ``json:"start_date,omitempty"``: StartDate is the start_date field.
- `StartDateTime` (`*bool`) — tag ``json:"start_date_time,omitempty"``: StartDateTime is the start_date_time field.
- `Points` (`*float64`) — tag ``json:"points,omitempty"``: Points: Add Sprint Points to the task.
- `NotifyAll` (`*bool`) — tag ``json:"notify_all,omitempty"``: NotifyAll: If `notify_all` is true, the creator of the task will also be notified. Other assignees and watchers are always notif...
- `Parent` (`*string`) — tag ``json:"parent,omitempty"``: Parent: You can create a subtask by including an existing task ID.\ \ The `parent` task ID you include can be a subtask, but ...
- `MarkdownContent` (`*string`) — tag ``json:"markdown_content,omitempty"``: MarkdownContent: Markdown formatted description for the task. If both `markdown_content` and `description` are provided, `markdown_con...
- `LinksTo` (`*string`) — tag ``json:"links_to,omitempty"``: LinksTo: Include a task ID to create a linked dependency with your new task.
- `CheckRequiredCustomFields` (`*bool`) — tag ``json:"check_required_custom_fields,omitempty"``: CheckRequiredCustomFields: When creating a task via API any required Custom Fields are ignored by default (`false`).\ \ You can enforce required...
- `CustomFields` (`[]TasksCreateRequestCustomField`) — tag ``json:"custom_fields,omitempty"``: CustomFields: You can include one or more Custom Fields to set them when creating a new task.\ \ Custom Fields that use object and ...
- `CustomItemID` (`*float64`) — tag ``json:"custom_item_id,omitempty"``: CustomItemID: The custom task type ID for this task. A value of `0` (default) creates a standard task type "Task".\ \ This determin...

#### `type TasksCreateRequestCustomField` (struct)

```go
type TasksCreateRequestCustomField struct {
	// ID is the id field.
	ID *StringID `json:"id,omitempty"`
	// Value is the value field.
	Value any `json:"value,omitempty"`
	// ValueOptions is the value_options field.
	ValueOptions TasksCreateRequestCustomFieldValueOptions `json:"value_options,omitzero"`
}
```

TasksCreateRequestCustomField represents a ClickUp API Tasks object.

**Campos:**

- `ID` (`*StringID`) — tag ``json:"id,omitempty"``: ID is the id field.
- `Value` (`any`) — tag ``json:"value,omitempty"``: Value is the value field.
- `ValueOptions` (`TasksCreateRequestCustomFieldValueOptions`) — tag ``json:"value_options,omitzero"``: ValueOptions is the value_options field.

#### `type TasksCreateRequestCustomFieldValueOptions` (struct)

```go
type TasksCreateRequestCustomFieldValueOptions struct {
	// Time is the time field.
	Time *bool `json:"time,omitempty"`
}
```

TasksCreateRequestCustomFieldValueOptions represents a ClickUp API Tasks object.

**Campos:**

- `Time` (`*bool`) — tag ``json:"time,omitempty"``: Time is the time field.

#### `type TasksDeleteDependencyOptions` (struct)

```go
type TasksDeleteDependencyOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// DependsOn sets the depends_on query parameter.
	DependsOn string
	// DependencyOf sets the dependency_of query parameter.
	DependencyOf string
}
```

TasksDeleteDependencyOptions holds optional query parameters for [TasksService.DeleteDependency].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
- `DependsOn` (`string`): DependsOn sets the depends_on query parameter.
- `DependencyOf` (`string`): DependencyOf sets the dependency_of query parameter.

#### `type TasksDeleteLinkOptions` (struct)

```go
type TasksDeleteLinkOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TasksDeleteLinkOptions holds optional query parameters for [TasksService.DeleteLink].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TasksDeleteOptions` (struct)

```go
type TasksDeleteOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TasksDeleteOptions holds optional query parameters for [TasksService.Delete].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TasksGetOptions` (struct)

```go
type TasksGetOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// IncludeSubtasks sets the include_subtasks query parameter.
	IncludeSubtasks *bool
	// IncludeMarkdownDescription sets the include_markdown_description query parameter.
	IncludeMarkdownDescription *bool
	// CustomFields filters tasks by custom field values, serialized as a JSON array.
	CustomFields []CustomFieldFilter
}
```

TasksGetOptions holds optional query parameters for [TasksService.Get].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
- `IncludeSubtasks` (`*bool`): IncludeSubtasks sets the include_subtasks query parameter.
- `IncludeMarkdownDescription` (`*bool`): IncludeMarkdownDescription sets the include_markdown_description query parameter.
- `CustomFields` (`[]CustomFieldFilter`): CustomFields filters tasks by custom field values, serialized as a JSON array.

#### `type TasksGroupWatchersOptions` (struct)

```go
type TasksGroupWatchersOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

TasksGroupWatchersOptions holds optional query parameters for [TasksService.GroupWatchers].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type TasksGroupWatchersResponse` (struct)

```go
type TasksGroupWatchersResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []TasksGroupWatchersResponseDataItem `json:"data,omitempty"`
}
```

TasksGroupWatchersResponse represents a ClickUp API Tasks object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]TasksGroupWatchersResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type TasksGroupWatchersResponseDataItem` (struct)

```go
type TasksGroupWatchersResponseDataItem struct {
	// Handle: Handle for the Group.
	Handle string `json:"handle,omitempty"`
	// ID: ID of the Group.
	ID StringID `json:"id,omitempty"`
	// Name: Name of the Group.
	Name string `json:"name,omitempty"`
}
```

TasksGroupWatchersResponseDataItem represents a ClickUp API Tasks object.

**Campos:**

- `Handle` (`string`) — tag ``json:"handle,omitempty"``: Handle: Handle for the Group.
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: ID of the Group.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: Name of the Group.

#### `type TasksListFilteredOptions` (struct)

```go
type TasksListFilteredOptions struct {
	// Page sets the page query parameter.
	Page *int64
	// OrderBy sets the order_by query parameter.
	OrderBy string
	// Reverse sets the reverse query parameter.
	Reverse *bool
	// Subtasks sets the subtasks query parameter.
	Subtasks *bool
	// SpaceIDs sets the space_ids[] query parameter values.
	SpaceIDs []string
	// ProjectIDs sets the project_ids[] query parameter values.
	ProjectIDs []string
	// ListIDs sets the list_ids[] query parameter values.
	ListIDs []string
	// Statuses sets the statuses[] query parameter values.
	Statuses []string
	// IncludeClosed sets the include_closed query parameter.
	IncludeClosed *bool
	// Assignees sets the assignees[] query parameter values.
	Assignees []string
	// Tags sets the tags[] query parameter values.
	Tags []string
	// DueDateGt sets the due_date_gt query parameter.
	DueDateGt *int64
	// DueDateLt sets the due_date_lt query parameter.
	DueDateLt *int64
	// DateCreatedGt sets the date_created_gt query parameter.
	DateCreatedGt *int64
	// DateCreatedLt sets the date_created_lt query parameter.
	DateCreatedLt *int64
	// DateUpdatedGt sets the date_updated_gt query parameter.
	DateUpdatedGt *int64
	// DateUpdatedLt sets the date_updated_lt query parameter.
	DateUpdatedLt *int64
	// DateDoneGt sets the date_done_gt query parameter.
	DateDoneGt *int64
	// DateDoneLt sets the date_done_lt query parameter.
	DateDoneLt *int64
	// CustomFields filters tasks by custom field values, serialized as a JSON array.
	CustomFields []CustomFieldFilter
	// Parent sets the parent query parameter.
	Parent string
	// IncludeMarkdownDescription sets the include_markdown_description query parameter.
	IncludeMarkdownDescription *bool
	// CustomItems sets the custom_items[] query parameter values.
	CustomItems []string
}
```

TasksListFilteredOptions holds optional query parameters for [TasksService.ListFiltered].

**Campos:**

- `Page` (`*int64`): Page sets the page query parameter.
- `OrderBy` (`string`): OrderBy sets the order_by query parameter.
- `Reverse` (`*bool`): Reverse sets the reverse query parameter.
- `Subtasks` (`*bool`): Subtasks sets the subtasks query parameter.
- `SpaceIDs` (`[]string`): SpaceIDs sets the space_ids[] query parameter values.
- `ProjectIDs` (`[]string`): ProjectIDs sets the project_ids[] query parameter values.
- `ListIDs` (`[]string`): ListIDs sets the list_ids[] query parameter values.
- `Statuses` (`[]string`): Statuses sets the statuses[] query parameter values.
- `IncludeClosed` (`*bool`): IncludeClosed sets the include_closed query parameter.
- `Assignees` (`[]string`): Assignees sets the assignees[] query parameter values.
- `Tags` (`[]string`): Tags sets the tags[] query parameter values.
- `DueDateGt` (`*int64`): DueDateGt sets the due_date_gt query parameter.
- `DueDateLt` (`*int64`): DueDateLt sets the due_date_lt query parameter.
- `DateCreatedGt` (`*int64`): DateCreatedGt sets the date_created_gt query parameter.
- `DateCreatedLt` (`*int64`): DateCreatedLt sets the date_created_lt query parameter.
- `DateUpdatedGt` (`*int64`): DateUpdatedGt sets the date_updated_gt query parameter.
- `DateUpdatedLt` (`*int64`): DateUpdatedLt sets the date_updated_lt query parameter.
- `DateDoneGt` (`*int64`): DateDoneGt sets the date_done_gt query parameter.
- `DateDoneLt` (`*int64`): DateDoneLt sets the date_done_lt query parameter.
- `CustomFields` (`[]CustomFieldFilter`): CustomFields filters tasks by custom field values, serialized as a JSON array.
- `Parent` (`string`): Parent sets the parent query parameter.
- `IncludeMarkdownDescription` (`*bool`): IncludeMarkdownDescription sets the include_markdown_description query parameter.
- `CustomItems` (`[]string`): CustomItems sets the custom_items[] query parameter values.

#### `type TasksListOptions` (struct)

```go
type TasksListOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
	// IncludeMarkdownDescription sets the include_markdown_description query parameter.
	IncludeMarkdownDescription *bool
	// Page sets the page query parameter.
	Page *int64
	// OrderBy sets the order_by query parameter.
	OrderBy string
	// Reverse sets the reverse query parameter.
	Reverse *bool
	// Subtasks sets the subtasks query parameter.
	Subtasks *bool
	// Statuses sets the statuses query parameter values.
	Statuses []string
	// IncludeClosed sets the include_closed query parameter.
	IncludeClosed *bool
	// IncludeTIML sets the include_timl query parameter.
	IncludeTIML *bool
	// Assignees sets the assignees query parameter values.
	Assignees []string
	// Watchers sets the watchers query parameter values.
	Watchers []string
	// Tags sets the tags query parameter values.
	Tags []string
	// DueDateGt sets the due_date_gt query parameter.
	DueDateGt *int64
	// DueDateLt sets the due_date_lt query parameter.
	DueDateLt *int64
	// DateCreatedGt sets the date_created_gt query parameter.
	DateCreatedGt *int64
	// DateCreatedLt sets the date_created_lt query parameter.
	DateCreatedLt *int64
	// DateUpdatedGt sets the date_updated_gt query parameter.
	DateUpdatedGt *int64
	// DateUpdatedLt sets the date_updated_lt query parameter.
	DateUpdatedLt *int64
	// DateDoneGt sets the date_done_gt query parameter.
	DateDoneGt *int64
	// DateDoneLt sets the date_done_lt query parameter.
	DateDoneLt *int64
	// CustomFields filters tasks by custom field values, serialized as a JSON array.
	CustomFields []CustomFieldFilter
	// CustomField sets the custom_field query parameter values.
	CustomField []string
	// CustomItems sets the custom_items query parameter values.
	CustomItems []string
}
```

TasksListOptions holds optional query parameters for [TasksService.List].

**Campos:**

- `Archived` (`*bool`): Archived sets the archived query parameter.
- `IncludeMarkdownDescription` (`*bool`): IncludeMarkdownDescription sets the include_markdown_description query parameter.
- `Page` (`*int64`): Page sets the page query parameter.
- `OrderBy` (`string`): OrderBy sets the order_by query parameter.
- `Reverse` (`*bool`): Reverse sets the reverse query parameter.
- `Subtasks` (`*bool`): Subtasks sets the subtasks query parameter.
- `Statuses` (`[]string`): Statuses sets the statuses query parameter values.
- `IncludeClosed` (`*bool`): IncludeClosed sets the include_closed query parameter.
- `IncludeTIML` (`*bool`): IncludeTIML sets the include_timl query parameter.
- `Assignees` (`[]string`): Assignees sets the assignees query parameter values.
- `Watchers` (`[]string`): Watchers sets the watchers query parameter values.
- `Tags` (`[]string`): Tags sets the tags query parameter values.
- `DueDateGt` (`*int64`): DueDateGt sets the due_date_gt query parameter.
- `DueDateLt` (`*int64`): DueDateLt sets the due_date_lt query parameter.
- `DateCreatedGt` (`*int64`): DateCreatedGt sets the date_created_gt query parameter.
- `DateCreatedLt` (`*int64`): DateCreatedLt sets the date_created_lt query parameter.
- `DateUpdatedGt` (`*int64`): DateUpdatedGt sets the date_updated_gt query parameter.
- `DateUpdatedLt` (`*int64`): DateUpdatedLt sets the date_updated_lt query parameter.
- `DateDoneGt` (`*int64`): DateDoneGt sets the date_done_gt query parameter.
- `DateDoneLt` (`*int64`): DateDoneLt sets the date_done_lt query parameter.
- `CustomFields` (`[]CustomFieldFilter`): CustomFields filters tasks by custom field values, serialized as a JSON array.
- `CustomField` (`[]string`): CustomField sets the custom_field query parameter values.
- `CustomItems` (`[]string`): CustomItems sets the custom_items query parameter values.

#### `type TasksListResponse` (struct)

```go
type TasksListResponse struct {
	// Tasks lists the returned ClickUp tasks.
	Tasks []Task `json:"tasks,omitempty"`
	// LastPage reports whether this is the final page of results.
	LastPage bool `json:"last_page,omitempty"`
}
```

TasksListResponse is the paginated envelope returned by [TasksService.List],
[TasksService.ListFiltered], and [ViewsService.Tasks].

**Campos:**

- `Tasks` (`[]Task`) — tag ``json:"tasks,omitempty"``: Tasks lists the returned ClickUp tasks.
- `LastPage` (`bool`) — tag ``json:"last_page,omitempty"``: LastPage reports whether this is the final page of results.

#### `type TasksListsOptions` (struct)

```go
type TasksListsOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

TasksListsOptions holds optional query parameters for [TasksService.Lists].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type TasksListsResponse` (struct)

```go
type TasksListsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []TasksListsResponseDataItem `json:"data,omitempty"`
}
```

TasksListsResponse represents a ClickUp API Tasks object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]TasksListsResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type TasksListsResponseDataItem` (struct)

```go
type TasksListsResponseDataItem struct {
	// ListID: The id of the list.
	ListID StringID `json:"list_id,omitempty"`
	// Type: The type of list for a task.
	Type string `json:"type,omitempty"`
}
```

TasksListsResponseDataItem represents a ClickUp API Tasks object.

**Campos:**

- `ListID` (`StringID`) — tag ``json:"list_id,omitempty"``: ListID: The id of the list.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type: The type of list for a task.

#### `type TasksMergeRequest` (struct)

```go
type TasksMergeRequest struct {
	// SourceTaskIDs: Array of task IDs to merge into the target task.
	SourceTaskIDs []string `json:"source_task_ids,omitempty"`
}
```

TasksMergeRequest represents a ClickUp API Tasks object.

**Campos:**

- `SourceTaskIDs` (`[]string`) — tag ``json:"source_task_ids,omitempty"``: SourceTaskIDs: Array of task IDs to merge into the target task.

#### `type TasksMoveRequest` (struct)

```go
type TasksMoveRequest struct {
	// MoveCustomFields: Whether to add the task's Custom Fields from the current List to the new List.
	MoveCustomFields *bool `json:"move_custom_fields,omitempty"`
	// CustomFieldsToMove: The IDs of the Custom Fields to move to the new List. Only used when `move_custom_fields` is `true`. Omit it, or send...
	CustomFieldsToMove []string `json:"custom_fields_to_move,omitempty"`
	// StatusMappings: Maps statuses from the task's current List to statuses in the new List, by status name. **Note:** This parameter is r...
	StatusMappings []TasksMoveRequestStatusMapping `json:"status_mappings,omitempty"`
}
```

TasksMoveRequest represents a ClickUp API Tasks object.

**Campos:**

- `MoveCustomFields` (`*bool`) — tag ``json:"move_custom_fields,omitempty"``: MoveCustomFields: Whether to add the task's Custom Fields from the current List to the new List.
- `CustomFieldsToMove` (`[]string`) — tag ``json:"custom_fields_to_move,omitempty"``: CustomFieldsToMove: The IDs of the Custom Fields to move to the new List. Only used when `move_custom_fields` is `true`. Omit it, or send...
- `StatusMappings` (`[]TasksMoveRequestStatusMapping`) — tag ``json:"status_mappings,omitempty"``: StatusMappings: Maps statuses from the task's current List to statuses in the new List, by status name. **Note:** This parameter is r...

#### `type TasksMoveRequestStatusMapping` (struct)

```go
type TasksMoveRequestStatusMapping struct {
	// SourceStatus: The name of a status in the task's current List. Matching is case-insensitive.
	SourceStatus *string `json:"source_status,omitempty"`
	// DestinationStatus: The name of the respective status in the new List. Matching is case-insensitive.
	DestinationStatus *string `json:"destination_status,omitempty"`
}
```

TasksMoveRequestStatusMapping represents a ClickUp API Tasks object.

**Campos:**

- `SourceStatus` (`*string`) — tag ``json:"source_status,omitempty"``: SourceStatus: The name of a status in the task's current List. Matching is case-insensitive.
- `DestinationStatus` (`*string`) — tag ``json:"destination_status,omitempty"``: DestinationStatus: The name of the respective status in the new List. Matching is case-insensitive.

#### `type TasksMoveResponse` (struct)

```go
type TasksMoveResponse struct {
	// Data is the data field.
	Data TasksMoveResponseData `json:"data,omitzero"`
}
```

TasksMoveResponse represents a ClickUp API Tasks object.

**Campos:**

- `Data` (`TasksMoveResponseData`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type TasksMoveResponseData` (struct)

```go
type TasksMoveResponseData struct {
	// TaskID: The ID of the task.
	TaskID StringID `json:"task_id,omitempty"`
	// NewListID: The ID of the newlist.
	NewListID StringID `json:"new_list_id,omitempty"`
}
```

TasksMoveResponseData represents a ClickUp API Tasks object.

**Campos:**

- `TaskID` (`StringID`) — tag ``json:"task_id,omitempty"``: TaskID: The ID of the task.
- `NewListID` (`StringID`) — tag ``json:"new_list_id,omitempty"``: NewListID: The ID of the newlist.

#### `type TasksPointEstimatesResponse` (struct)

```go
type TasksPointEstimatesResponse struct {
	// Data is the data field.
	Data TasksPointEstimatesResponseData `json:"data,omitzero"`
}
```

TasksPointEstimatesResponse represents a ClickUp API Tasks object.

**Campos:**

- `Data` (`TasksPointEstimatesResponseData`) — tag ``json:"data,omitzero"``: Data is the data field.

#### `type TasksPointEstimatesResponseData` (struct)

```go
type TasksPointEstimatesResponseData struct {
	// TotalPointEstimate: The total point estimate for the task.
	TotalPointEstimate float64 `json:"total_point_estimate,omitempty"`
	// AssigneeEstimates maps user assignee IDs (or "unassigned") to their point estimates.
	AssigneeEstimates map[string]float64 `json:"assignee_estimates,omitempty"`
	// GroupEstimates maps user group assignee IDs to their point estimates.
	GroupEstimates map[string]float64 `json:"group_estimates,omitempty"`
}
```

TasksPointEstimatesResponseData represents a ClickUp API Tasks object.

**Campos:**

- `TotalPointEstimate` (`float64`) — tag ``json:"total_point_estimate,omitempty"``: TotalPointEstimate: The total point estimate for the task.
- `AssigneeEstimates` (`map[string]float64`) — tag ``json:"assignee_estimates,omitempty"``: AssigneeEstimates maps user assignee IDs (or "unassigned") to their point estimates.
- `GroupEstimates` (`map[string]float64`) — tag ``json:"group_estimates,omitempty"``: GroupEstimates maps user group assignee IDs to their point estimates.

#### `type TasksReplaceTimeEstimatesByUserRequestItem` (struct)

```go
type TasksReplaceTimeEstimatesByUserRequestItem struct {
	// Assignee: The user ID of the assignee, or `unassigned` for time that is not assigned to anyone.
	Assignee StringID `json:"assignee,omitempty"`
	// Time: The time estimate in milliseconds. Must be a non-negative integer.
	Time int64 `json:"time,omitempty"`
}
```

TasksReplaceTimeEstimatesByUserRequestItem represents a ClickUp API Tasks object.

**Campos:**

- `Assignee` (`StringID`) — tag ``json:"assignee,omitempty"``: Assignee: The user ID of the assignee, or `unassigned` for time that is not assigned to anyone.
- `Time` (`int64`) — tag ``json:"time,omitempty"``: Time: The time estimate in milliseconds. Must be a non-negative integer.

#### `type TasksService` (struct)

```go
type TasksService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

TasksService provides operations for ClickUp Tasks endpoints.

**Métodos:**

```go
func (s *TasksService) AddDependency(ctx context.Context, taskID string, req TasksAddDependencyRequest, opts *TasksAddDependencyOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `req TasksAddDependencyRequest`, `opts *TasksAddDependencyOptions`
- **Retornos:** `*Response`, `error`

AddDependency calls POST /v2/task/{task_id}/dependency (Add Dependency).

```go
func (s *TasksService) AddLink(ctx context.Context, taskID string, linksTo string, opts *TasksAddLinkOptions) (TaskResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `linksTo string`, `opts *TasksAddLinkOptions`
- **Retornos:** `TaskResponse`, `*Response`, `error`

AddLink calls POST /v2/task/{task_id}/link/{links_to} (Add Task Link).

```go
func (s *TasksService) All(ctx context.Context, listID string, opts *TasksListOptions) iter.Seq2[Task, error]
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `opts *TasksListOptions`
- **Retornos:** `iter.Seq2[Task, error]`

All returns an [iter.Seq2] iterator over all tasks in listID, walking 0-based
pages until ClickUp reports last_page=true or an empty page.

```go
func (s *TasksService) AllFiltered(ctx context.Context, workspaceID string, opts *TasksListFilteredOptions) iter.Seq2[Task, error]
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *TasksListFilteredOptions`
- **Retornos:** `iter.Seq2[Task, error]`

AllFiltered returns an [iter.Seq2] iterator over all filtered tasks across
workspaceID, walking 0-based pages until an empty page is returned.

```go
func (s *TasksService) BulkTimeInStatus(ctx context.Context, opts *TasksBulkTimeInStatusOptions) (TasksBulkTimeInStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *TasksBulkTimeInStatusOptions`
- **Retornos:** `TasksBulkTimeInStatusResponse`, `*Response`, `error`

BulkTimeInStatus calls GET /v2/task/bulk_time_in_status/task_ids (Get Bulk Tasks' Time in Status).

```go
func (s *TasksService) Create(ctx context.Context, listID string, req TasksCreateRequest) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `req TasksCreateRequest`
- **Retornos:** `Task`, `*Response`, `error`

Create calls POST /v2/list/{list_id}/task (Create Task).

```go
func (s *TasksService) CreateFromTemplate(ctx context.Context, listID string, templateID string, req FoldersUpdateRequest) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `templateID string`, `req FoldersUpdateRequest`
- **Retornos:** `Task`, `*Response`, `error`

CreateFromTemplate calls POST /v2/list/{list_id}/taskTemplate/{template_id} (Create Task From Template).

```go
func (s *TasksService) Delete(ctx context.Context, taskID string, opts *TasksDeleteOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `opts *TasksDeleteOptions`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/task/{task_id} (Delete Task).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TasksService) DeleteDependency(ctx context.Context, taskID string, opts *TasksDeleteDependencyOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `opts *TasksDeleteDependencyOptions`
- **Retornos:** `*Response`, `error`

DeleteDependency calls DELETE /v2/task/{task_id}/dependency (Delete Dependency).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TasksService) DeleteLink(ctx context.Context, taskID string, linksTo string, opts *TasksDeleteLinkOptions) (TaskResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `linksTo string`, `opts *TasksDeleteLinkOptions`
- **Retornos:** `TaskResponse`, `*Response`, `error`

DeleteLink calls DELETE /v2/task/{task_id}/link/{links_to} (Delete Task Link).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TasksService) Get(ctx context.Context, taskID string, opts *TasksGetOptions) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `opts *TasksGetOptions`
- **Retornos:** `Task`, `*Response`, `error`

Get calls GET /v2/task/{task_id} (Get Task).

```go
func (s *TasksService) GroupWatchers(ctx context.Context, workspaceID string, taskID string, opts *TasksGroupWatchersOptions) (TasksGroupWatchersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `taskID string`, `opts *TasksGroupWatchersOptions`
- **Retornos:** `TasksGroupWatchersResponse`, `*Response`, `error`

GroupWatchers calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/group_watchers (Retrieve task group watchers).

```go
func (s *TasksService) List(ctx context.Context, listID string, opts *TasksListOptions) (TasksListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `opts *TasksListOptions`
- **Retornos:** `TasksListResponse`, `*Response`, `error`

List calls GET /v2/list/{list_id}/task (Get Tasks).

```go
func (s *TasksService) ListFiltered(ctx context.Context, workspaceID string, opts *TasksListFilteredOptions) (TasksListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *TasksListFilteredOptions`
- **Retornos:** `TasksListResponse`, `*Response`, `error`

ListFiltered calls GET /v2/team/{team_Id}/task (Get Filtered Team Tasks).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TasksService) Lists(ctx context.Context, workspaceID string, taskID string, opts *TasksListsOptions) (TasksListsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `taskID string`, `opts *TasksListsOptions`
- **Retornos:** `TasksListsResponse`, `*Response`, `error`

Lists calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/lists (Retrieve task lists).

```go
func (s *TasksService) Members(ctx context.Context, taskID string) (MembersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`
- **Retornos:** `MembersResponse`, `*Response`, `error`

Members calls GET /v2/task/{task_id}/member (Get Task Members).

```go
func (s *TasksService) Merge(ctx context.Context, taskID string, req TasksMergeRequest) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `req TasksMergeRequest`
- **Retornos:** `Task`, `*Response`, `error`

Merge calls POST /v2/task/{task_id}/merge (Merge Tasks).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TasksService) Move(ctx context.Context, workspaceID string, taskID string, listID string, req TasksMoveRequest) (TasksMoveResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `taskID string`, `listID string`, `req TasksMoveRequest`
- **Retornos:** `TasksMoveResponse`, `*Response`, `error`

Move calls PUT /api/v3/workspaces/{workspace_id}/tasks/{task_id}/home_list/{list_id} (Move a task to a new List).

```go
func (s *TasksService) PointEstimates(ctx context.Context, workspaceID string, taskID string) (TasksPointEstimatesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `taskID string`
- **Retornos:** `TasksPointEstimatesResponse`, `*Response`, `error`

PointEstimates calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/point_estimates (Retrieve task point estimates).

```go
func (s *TasksService) ReplaceTimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string, req []TasksReplaceTimeEstimatesByUserRequestItem) (TaskTimeEstimatesUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `taskID string`, `req []TasksReplaceTimeEstimatesByUserRequestItem`
- **Retornos:** `TaskTimeEstimatesUpdateResponse`, `*Response`, `error`

ReplaceTimeEstimatesByUser calls PUT /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user (Replace task time estimates by user).

```go
func (s *TasksService) Tags(ctx context.Context, workspaceID string, taskID string, opts *TasksTagsOptions) (TasksTagsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `taskID string`, `opts *TasksTagsOptions`
- **Retornos:** `TasksTagsResponse`, `*Response`, `error`

Tags calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags (Retrieve task tags).

```go
func (s *TasksService) TimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string) (TaskTimeEstimatesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `taskID string`
- **Retornos:** `TaskTimeEstimatesResponse`, `*Response`, `error`

TimeEstimatesByUser calls GET /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user (Retrieve task time estimates by user).

```go
func (s *TasksService) TimeInStatus(ctx context.Context, taskID string, opts *TasksTimeInStatusOptions) (TaskTimeInStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `opts *TasksTimeInStatusOptions`
- **Retornos:** `TaskTimeInStatus`, `*Response`, `error`

TimeInStatus calls GET /v2/task/{task_id}/time_in_status (Get Task's Time in Status).

```go
func (s *TasksService) Update(ctx context.Context, taskID string, req TasksUpdateRequest, opts *TasksUpdateOptions) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `req TasksUpdateRequest`, `opts *TasksUpdateOptions`
- **Retornos:** `Task`, `*Response`, `error`

Update calls PUT /v2/task/{task_id} (Update Task).

```go
func (s *TasksService) UpdateTimeEstimatesByUser(ctx context.Context, workspaceID string, taskID string, req []TasksReplaceTimeEstimatesByUserRequestItem) (TaskTimeEstimatesUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `taskID string`, `req []TasksReplaceTimeEstimatesByUserRequestItem`
- **Retornos:** `TaskTimeEstimatesUpdateResponse`, `*Response`, `error`

UpdateTimeEstimatesByUser calls PATCH /api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user (Update task time estimates by user).

#### `type TasksTagsOptions` (struct)

```go
type TasksTagsOptions struct {
	// Cursor sets the cursor query parameter.
	Cursor string
	// Limit sets the limit query parameter.
	Limit *int64
}
```

TasksTagsOptions holds optional query parameters for [TasksService.Tags].

**Campos:**

- `Cursor` (`string`): Cursor sets the cursor query parameter.
- `Limit` (`*int64`): Limit sets the limit query parameter.

#### `type TasksTagsResponse` (struct)

```go
type TasksTagsResponse struct {
	// NextCursor: The next cursor to use for pagination.
	NextCursor string `json:"next_cursor,omitempty"`
	// Data is the data field.
	Data []TasksTagsResponseDataItem `json:"data,omitempty"`
}
```

TasksTagsResponse represents a ClickUp API Tasks object.

**Campos:**

- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor: The next cursor to use for pagination.
- `Data` (`[]TasksTagsResponseDataItem`) — tag ``json:"data,omitempty"``: Data is the data field.

#### `type TasksTagsResponseDataItem` (struct)

```go
type TasksTagsResponseDataItem struct {
	// ItemID is the item_id field.
	ItemID StringID `json:"item_id,omitempty"`
	// TagName is the tag_name field.
	TagName string `json:"tag_name,omitempty"`
	// TagFg is the tag_fg field.
	TagFg string `json:"tag_fg,omitempty"`
	// TagBg is the tag_bg field.
	TagBg string `json:"tag_bg,omitempty"`
	// Creator is the creator field.
	Creator float64 `json:"creator,omitempty"`
	// ProjectID is the project_id field.
	ProjectID float64 `json:"project_id,omitempty"`
}
```

TasksTagsResponseDataItem represents a ClickUp API Tasks object.

**Campos:**

- `ItemID` (`StringID`) — tag ``json:"item_id,omitempty"``: ItemID is the item_id field.
- `TagName` (`string`) — tag ``json:"tag_name,omitempty"``: TagName is the tag_name field.
- `TagFg` (`string`) — tag ``json:"tag_fg,omitempty"``: TagFg is the tag_fg field.
- `TagBg` (`string`) — tag ``json:"tag_bg,omitempty"``: TagBg is the tag_bg field.
- `Creator` (`float64`) — tag ``json:"creator,omitempty"``: Creator is the creator field.
- `ProjectID` (`float64`) — tag ``json:"project_id,omitempty"``: ProjectID is the project_id field.

#### `type TasksTimeInStatusOptions` (struct)

```go
type TasksTimeInStatusOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TasksTimeInStatusOptions holds optional query parameters for [TasksService.TimeInStatus].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TasksUpdateOptions` (struct)

```go
type TasksUpdateOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TasksUpdateOptions holds optional query parameters for [TasksService.Update].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TasksUpdateRequest` (struct)

```go
type TasksUpdateRequest struct {
	// CustomItemID: The custom task type ID for this task. A value of `0` (default) sets the task type to type "Task".\ \ Changing the ta...
	CustomItemID *float64 `json:"custom_item_id,omitempty"`
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Description: To clear the task description, include `Description` with `" "`.
	Description *string `json:"description,omitempty"`
	// MarkdownContent: Markdown formatted description for the task. If both `markdown_content` and `description` are provided, `markdown_con...
	MarkdownContent *string `json:"markdown_content,omitempty"`
	// Status is the status field.
	Status *string `json:"status,omitempty"`
	// Priority is the priority field.
	Priority *int64 `json:"priority,omitempty"`
	// DueDate is the due_date field.
	DueDate Nullable[EpochMillis] `json:"due_date,omitzero"`
	// DueDateTime is the due_date_time field.
	DueDateTime *bool `json:"due_date_time,omitempty"`
	// Parent: You can move a subtask to another parent task by including `"parent"` with a valid `task id`.\ \ You cannot convert a...
	Parent *string `json:"parent,omitempty"`
	// TimeEstimate is the time_estimate field.
	TimeEstimate *int64 `json:"time_estimate,omitempty"`
	// StartDate is the start_date field.
	StartDate Nullable[EpochMillis] `json:"start_date,omitzero"`
	// StartDateTime is the start_date_time field.
	StartDateTime *bool `json:"start_date_time,omitempty"`
	// Points: Update the task's Sprint Points.
	Points *float64 `json:"points,omitempty"`
	// Assignees is the assignees field.
	Assignees TasksUpdateRequestAssignees `json:"assignees,omitzero"`
	// GroupAssignees is the group_assignees field.
	GroupAssignees TasksUpdateRequestGroupAssignees `json:"group_assignees,omitzero"`
	// Watchers is the watchers field.
	Watchers TasksUpdateRequestAssignees `json:"watchers,omitzero"`
	// Archived is the archived field.
	Archived *bool `json:"archived,omitempty"`
}
```

TasksUpdateRequest represents a ClickUp API Tasks object.

**Campos:**

- `CustomItemID` (`*float64`) — tag ``json:"custom_item_id,omitempty"``: CustomItemID: The custom task type ID for this task. A value of `0` (default) sets the task type to type "Task".\ \ Changing the ta...
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description: To clear the task description, include `Description` with `" "`.
- `MarkdownContent` (`*string`) — tag ``json:"markdown_content,omitempty"``: MarkdownContent: Markdown formatted description for the task. If both `markdown_content` and `description` are provided, `markdown_con...
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status is the status field.
- `Priority` (`*int64`) — tag ``json:"priority,omitempty"``: Priority is the priority field.
- `DueDate` (`Nullable[EpochMillis]`) — tag ``json:"due_date,omitzero"``: DueDate is the due_date field.
- `DueDateTime` (`*bool`) — tag ``json:"due_date_time,omitempty"``: DueDateTime is the due_date_time field.
- `Parent` (`*string`) — tag ``json:"parent,omitempty"``: Parent: You can move a subtask to another parent task by including `"parent"` with a valid `task id`.\ \ You cannot convert a...
- `TimeEstimate` (`*int64`) — tag ``json:"time_estimate,omitempty"``: TimeEstimate is the time_estimate field.
- `StartDate` (`Nullable[EpochMillis]`) — tag ``json:"start_date,omitzero"``: StartDate is the start_date field.
- `StartDateTime` (`*bool`) — tag ``json:"start_date_time,omitempty"``: StartDateTime is the start_date_time field.
- `Points` (`*float64`) — tag ``json:"points,omitempty"``: Points: Update the task's Sprint Points.
- `Assignees` (`TasksUpdateRequestAssignees`) — tag ``json:"assignees,omitzero"``: Assignees is the assignees field.
- `GroupAssignees` (`TasksUpdateRequestGroupAssignees`) — tag ``json:"group_assignees,omitzero"``: GroupAssignees is the group_assignees field.
- `Watchers` (`TasksUpdateRequestAssignees`) — tag ``json:"watchers,omitzero"``: Watchers is the watchers field.
- `Archived` (`*bool`) — tag ``json:"archived,omitempty"``: Archived is the archived field.

#### `type TasksUpdateRequestAssignees` (struct)

```go
type TasksUpdateRequestAssignees struct {
	// Add is the add field.
	Add []int64 `json:"add,omitempty"`
	// Rem is the rem field.
	Rem []int64 `json:"rem,omitempty"`
}
```

TasksUpdateRequestAssignees represents a ClickUp API Tasks object.

**Campos:**

- `Add` (`[]int64`) — tag ``json:"add,omitempty"``: Add is the add field.
- `Rem` (`[]int64`) — tag ``json:"rem,omitempty"``: Rem is the rem field.

#### `type TasksUpdateRequestGroupAssignees` (struct)

```go
type TasksUpdateRequestGroupAssignees struct {
	// Add is the add field.
	Add []string `json:"add,omitempty"`
	// Rem is the rem field.
	Rem []string `json:"rem,omitempty"`
}
```

TasksUpdateRequestGroupAssignees represents a ClickUp API Tasks object.

**Campos:**

- `Add` (`[]string`) — tag ``json:"add,omitempty"``: Add is the add field.
- `Rem` (`[]string`) — tag ``json:"rem,omitempty"``: Rem is the rem field.

#### `type TemplatesListListTemplatesResponse` (struct)

```go
type TemplatesListListTemplatesResponse struct {
	// Templates: Array of List templates available in the Workspace.
	Templates []TemplatesListListTemplatesResponseTemplate `json:"templates,omitempty"`
}
```

TemplatesListListTemplatesResponse represents a ClickUp API Templates object.

**Campos:**

- `Templates` (`[]TemplatesListListTemplatesResponseTemplate`) — tag ``json:"templates,omitempty"``: Templates: Array of List templates available in the Workspace.

#### `type TemplatesListListTemplatesResponseTemplate` (struct)

```go
type TemplatesListListTemplatesResponseTemplate struct {
	// Name: Name of the List template
	Name string `json:"name,omitempty"`
	// ID: Unique identifier of the List template. IDs are prefixed with `t-` (e.g., `t-15363293`). Use this ID as the `template...
	ID StringID `json:"id,omitempty"`
}
```

TemplatesListListTemplatesResponseTemplate represents a ClickUp API Templates object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: Name of the List template
- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: Unique identifier of the List template. IDs are prefixed with `t-` (e.g., `t-15363293`). Use this ID as the `template...

#### `type TemplatesListTaskTemplatesOptions` (struct)

```go
type TemplatesListTaskTemplatesOptions struct {
	// Page sets the page query parameter.
	Page *int64
}
```

TemplatesListTaskTemplatesOptions holds optional query parameters for [TemplatesService.ListTaskTemplates].

**Campos:**

- `Page` (`*int64`): Page sets the page query parameter.

#### `type TemplatesListTaskTemplatesResponse` (struct)

```go
type TemplatesListTaskTemplatesResponse struct {
	// Templates is the templates field.
	Templates []string `json:"templates,omitempty"`
}
```

TemplatesListTaskTemplatesResponse represents a ClickUp API Templates object.

**Campos:**

- `Templates` (`[]string`) — tag ``json:"templates,omitempty"``: Templates is the templates field.

#### `type TemplatesService` (struct)

```go
type TemplatesService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

TemplatesService provides operations for ClickUp Templates endpoints.

**Métodos:**

```go
func (s *TemplatesService) ListFolderTemplates(ctx context.Context, workspaceID string) (TemplatesListListTemplatesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `TemplatesListListTemplatesResponse`, `*Response`, `error`

ListFolderTemplates calls GET /v2/team/{team_id}/folder_template (Get Folder Templates).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TemplatesService) ListListTemplates(ctx context.Context, workspaceID string) (TemplatesListListTemplatesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `TemplatesListListTemplatesResponse`, `*Response`, `error`

ListListTemplates calls GET /v2/team/{team_id}/list_template (Get List Templates).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TemplatesService) ListTaskTemplates(ctx context.Context, workspaceID string, opts *TemplatesListTaskTemplatesOptions) (TemplatesListTaskTemplatesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *TemplatesListTaskTemplatesOptions`
- **Retornos:** `TemplatesListTaskTemplatesResponse`, `*Response`, `error`

ListTaskTemplates calls GET /v2/team/{team_id}/taskTemplate (Get Task Templates).
ClickUp v2 refers to Workspaces as teams in the URL path.

#### `type TimeEntriesResponse` (struct)

```go
type TimeEntriesResponse struct {
	// Data lists Time Entries matching the query.
	Data []TimeEntry `json:"data,omitempty"`
}
```

TimeEntriesResponse is the envelope returned by [TimeTrackingService.List].

**Campos:**

- `Data` (`[]TimeEntry`) — tag ``json:"data,omitempty"``: Data lists Time Entries matching the query.

#### `type TimeEntry` (struct)

```go
type TimeEntry struct {
	// ID is the time entry identifier.
	ID StringID `json:"id,omitempty"`
	// Task holds the associated task summary, if linked to a task.
	Task *TimeEntryTask `json:"task,omitempty"`
	// Wid is the Workspace identifier.
	Wid StringID `json:"wid,omitempty"`
	// User is the user who logged the time entry.
	User User `json:"user,omitzero"`
	// Billable reports whether the time entry is billable.
	Billable bool `json:"billable,omitempty"`
	// Start is the start timestamp in milliseconds.
	Start EpochMillis `json:"start,omitempty"`
	// End is the end timestamp in milliseconds.
	End EpochMillis `json:"end,omitempty"`
	// Duration is the duration in milliseconds (negative while a timer is running).
	Duration FlexInt `json:"duration,omitempty"`
	// Description is the time entry note.
	Description string `json:"description,omitempty"`
	// Tags lists tags applied to the time entry.
	Tags []Tag `json:"tags,omitempty"`
	// Source identifies the client that created the time entry (for example, "clickup").
	Source string `json:"source,omitempty"`
	// At is the last update timestamp in milliseconds.
	At EpochMillis `json:"at,omitempty"`
	// IsLocked reports whether the time entry is locked by a timesheet.
	IsLocked bool `json:"is_locked,omitempty"`
	// ApprovalID is the approval identifier, if any.
	ApprovalID StringID `json:"approval_id,omitempty"`
	// Approval holds approval metadata, if any.
	Approval *TimeEntryApproval `json:"approval,omitempty"`
	// TaskLocation identifies the task's hierarchy location.
	TaskLocation *TimeEntryTaskLocation `json:"task_location,omitempty"`
	// TaskTags lists tags on the associated task.
	TaskTags []Tag `json:"task_tags,omitempty"`
	// TaskURL is the web URL of the associated task.
	TaskURL string `json:"task_url,omitempty"`
	// Assignee is the assigned user ID on direct time entry create responses.
	Assignee FlexInt `json:"assignee,omitempty"`
	// TID is the task ID on direct time entry create responses.
	TID StringID `json:"tid,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TimeEntry represents a ClickUp Time Tracking entry.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the time entry identifier.
- `Task` (`*TimeEntryTask`) — tag ``json:"task,omitempty"``: Task holds the associated task summary, if linked to a task.
- `Wid` (`StringID`) — tag ``json:"wid,omitempty"``: Wid is the Workspace identifier.
- `User` (`User`) — tag ``json:"user,omitzero"``: User is the user who logged the time entry.
- `Billable` (`bool`) — tag ``json:"billable,omitempty"``: Billable reports whether the time entry is billable.
- `Start` (`EpochMillis`) — tag ``json:"start,omitempty"``: Start is the start timestamp in milliseconds.
- `End` (`EpochMillis`) — tag ``json:"end,omitempty"``: End is the end timestamp in milliseconds.
- `Duration` (`FlexInt`) — tag ``json:"duration,omitempty"``: Duration is the duration in milliseconds (negative while a timer is running).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the time entry note.
- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``: Tags lists tags applied to the time entry.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source identifies the client that created the time entry (for example, "clickup").
- `At` (`EpochMillis`) — tag ``json:"at,omitempty"``: At is the last update timestamp in milliseconds.
- `IsLocked` (`bool`) — tag ``json:"is_locked,omitempty"``: IsLocked reports whether the time entry is locked by a timesheet.
- `ApprovalID` (`StringID`) — tag ``json:"approval_id,omitempty"``: ApprovalID is the approval identifier, if any.
- `Approval` (`*TimeEntryApproval`) — tag ``json:"approval,omitempty"``: Approval holds approval metadata, if any.
- `TaskLocation` (`*TimeEntryTaskLocation`) — tag ``json:"task_location,omitempty"``: TaskLocation identifies the task's hierarchy location.
- `TaskTags` (`[]Tag`) — tag ``json:"task_tags,omitempty"``: TaskTags lists tags on the associated task.
- `TaskURL` (`string`) — tag ``json:"task_url,omitempty"``: TaskURL is the web URL of the associated task.
- `Assignee` (`FlexInt`) — tag ``json:"assignee,omitempty"``: Assignee is the assigned user ID on direct time entry create responses.
- `TID` (`StringID`) — tag ``json:"tid,omitempty"``: TID is the task ID on direct time entry create responses.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v TimeEntry) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TimeEntry, re-emitting any preserved Extra fields.

```go
func (v *TimeEntry) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TimeEntry, capturing unknown fields in Extra.

#### `type TimeEntryApproval` (struct)

```go
type TimeEntryApproval struct {
	// ID is the approval record identifier.
	ID StringID `json:"id,omitempty"`
	// Status is the approval status string.
	Status string `json:"status,omitempty"`
}
```

TimeEntryApproval holds approval metadata for a [TimeEntry] on plans with
timesheet approvals enabled.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the approval record identifier.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the approval status string.

#### `type TimeEntryHistoryItem` (struct)

```go
type TimeEntryHistoryItem struct {
	// ID is the history item identifier.
	ID StringID `json:"id,omitempty"`
	// Field is the name of the changed field.
	Field string `json:"field,omitempty"`
	// Before is the previous field value (free-form per changed field).
	// See https://developer.clickup.com/reference/gettimeentryhistory.
	Before json.RawMessage `json:"before,omitempty"`
	// After is the updated field value (free-form per changed field).
	// See https://developer.clickup.com/reference/gettimeentryhistory.
	After json.RawMessage `json:"after,omitempty"`
	// Date is the change timestamp in milliseconds.
	Date EpochMillis `json:"date,omitempty"`
	// UserID is the user who performed the change.
	UserID StringID `json:"userid,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TimeEntryHistoryItem represents one audit change record returned by
[TimeTrackingService.History].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the history item identifier.
- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the name of the changed field.
- `Before` (`json.RawMessage`) — tag ``json:"before,omitempty"``: Before is the previous field value (free-form per changed field).
- `After` (`json.RawMessage`) — tag ``json:"after,omitempty"``: After is the updated field value (free-form per changed field).
- `Date` (`EpochMillis`) — tag ``json:"date,omitempty"``: Date is the change timestamp in milliseconds.
- `UserID` (`StringID`) — tag ``json:"userid,omitempty"``: UserID is the user who performed the change.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v TimeEntryHistoryItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TimeEntryHistoryItem, re-emitting any preserved Extra fields.

```go
func (v *TimeEntryHistoryItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TimeEntryHistoryItem, capturing unknown fields in Extra.

#### `type TimeEntryHistoryResponse` (struct)

```go
type TimeEntryHistoryResponse struct {
	// Data lists change history records for the Time Entry.
	Data []TimeEntryHistoryItem `json:"data,omitempty"`
}
```

TimeEntryHistoryResponse is the envelope returned by
[TimeTrackingService.History].

**Campos:**

- `Data` (`[]TimeEntryHistoryItem`) — tag ``json:"data,omitempty"``: Data lists change history records for the Time Entry.

#### `type TimeEntryResponse` (struct)

```go
type TimeEntryResponse struct {
	// Data is the Time Entry record.
	Data TimeEntry `json:"data,omitzero"`
}
```

TimeEntryResponse is the envelope returned by single-entry Time Tracking
endpoints (Get, Create, Update, Delete, Running, Start, Stop).

**Campos:**

- `Data` (`TimeEntry`) — tag ``json:"data,omitzero"``: Data is the Time Entry record.

#### `type TimeEntryTagsResponse` (struct)

```go
type TimeEntryTagsResponse struct {
	// Data lists tags used on Time Entries in the Workspace.
	Data []Tag `json:"data,omitempty"`
}
```

TimeEntryTagsResponse is the envelope returned by
[TimeTrackingService.ListTags].

**Campos:**

- `Data` (`[]Tag`) — tag ``json:"data,omitempty"``: Data lists tags used on Time Entries in the Workspace.

#### `type TimeEntryTask` (struct)

```go
type TimeEntryTask struct {
	// ID is the task identifier.
	ID StringID `json:"id,omitempty"`
	// CustomID is the custom task identifier, if enabled.
	CustomID string `json:"custom_id,omitempty"`
	// Name is the task title.
	Name string `json:"name,omitempty"`
	// Status is the task's workflow status.
	Status Status `json:"status,omitzero"`
	// CustomType is the custom task type identifier, if any.
	CustomType StringID `json:"custom_type,omitempty"`
}
```

TimeEntryTask holds task summary metadata embedded in a [TimeEntry].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the task identifier.
- `CustomID` (`string`) — tag ``json:"custom_id,omitempty"``: CustomID is the custom task identifier, if enabled.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the task title.
- `Status` (`Status`) — tag ``json:"status,omitzero"``: Status is the task's workflow status.
- `CustomType` (`StringID`) — tag ``json:"custom_type,omitempty"``: CustomType is the custom task type identifier, if any.

#### `type TimeEntryTaskLocation` (struct)

```go
type TimeEntryTaskLocation struct {
	// ListID is the List identifier.
	ListID StringID `json:"list_id,omitempty"`
	// FolderID is the Folder identifier.
	FolderID StringID `json:"folder_id,omitempty"`
	// SpaceID is the Space identifier.
	SpaceID StringID `json:"space_id,omitempty"`
	// ListName is the List display name.
	ListName string `json:"list_name,omitempty"`
	// FolderName is the Folder display name.
	FolderName string `json:"folder_name,omitempty"`
	// SpaceName is the Space display name.
	SpaceName string `json:"space_name,omitempty"`
}
```

TimeEntryTaskLocation identifies the List, Folder, and Space of a
[TimeEntry]'s task.

**Campos:**

- `ListID` (`StringID`) — tag ``json:"list_id,omitempty"``: ListID is the List identifier.
- `FolderID` (`StringID`) — tag ``json:"folder_id,omitempty"``: FolderID is the Folder identifier.
- `SpaceID` (`StringID`) — tag ``json:"space_id,omitempty"``: SpaceID is the Space identifier.
- `ListName` (`string`) — tag ``json:"list_name,omitempty"``: ListName is the List display name.
- `FolderName` (`string`) — tag ``json:"folder_name,omitempty"``: FolderName is the Folder display name.
- `SpaceName` (`string`) — tag ``json:"space_name,omitempty"``: SpaceName is the Space display name.

#### `type TimeInStatusDuration` (struct)

```go
type TimeInStatusDuration struct {
	// ByMinute is the duration in minutes.
	ByMinute FlexInt `json:"by_minute,omitempty"`
	// Since is the timestamp when the status started in milliseconds.
	Since EpochMillis `json:"since,omitempty"`
}
```

TimeInStatusDuration holds time-in-status totals for a single status.

**Campos:**

- `ByMinute` (`FlexInt`) — tag ``json:"by_minute,omitempty"``: ByMinute is the duration in minutes.
- `Since` (`EpochMillis`) — tag ``json:"since,omitempty"``: Since is the timestamp when the status started in milliseconds.

#### `type TimeInStatusEntry` (struct)

```go
type TimeInStatusEntry struct {
	// Status is the status name.
	Status string `json:"status,omitempty"`
	// Type is the status category (for example, "open", "custom", "closed").
	Type string `json:"type,omitempty"`
	// Color is the status hex color.
	Color string `json:"color,omitempty"`
	// TotalTime holds the duration spent in this status.
	TotalTime TimeInStatusDuration `json:"total_time,omitzero"`
	// Orderindex is the status order index.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
}
```

TimeInStatusEntry represents a single status duration entry in a task's
time-in-status breakdown.

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the status name.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the status category (for example, "open", "custom", "closed").
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the status hex color.
- `TotalTime` (`TimeInStatusDuration`) — tag ``json:"total_time,omitzero"``: TotalTime holds the duration spent in this status.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the status order index.

#### `type TimeTrackingAddTagsRequest` (struct)

```go
type TimeTrackingAddTagsRequest struct {
	// TimeEntryIDs is the time_entry_ids field.
	TimeEntryIDs []string `json:"time_entry_ids,omitempty"`
	// Tags is the tags field.
	Tags []Tag `json:"tags,omitempty"`
}
```

TimeTrackingAddTagsRequest represents a ClickUp API TimeTracking object.

**Campos:**

- `TimeEntryIDs` (`[]string`) — tag ``json:"time_entry_ids,omitempty"``: TimeEntryIDs is the time_entry_ids field.
- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``: Tags is the tags field.

#### `type TimeTrackingCreateOptions` (struct)

```go
type TimeTrackingCreateOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TimeTrackingCreateOptions holds optional query parameters for [TimeTrackingService.Create].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TimeTrackingCreateRequest` (struct)

```go
type TimeTrackingCreateRequest struct {
	// Description is the description field.
	Description *string `json:"description,omitempty"`
	// Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
	Tags []TagsCreateSpaceTagRequestTag `json:"tags,omitempty"`
	// Start is the start field.
	Start int64 `json:"start,omitempty"`
	// Stop: The `duration` parameter can be used instead of the `stop` parameter.
	Stop *int64 `json:"stop,omitempty"`
	// End is the end field.
	End *int64 `json:"end,omitempty"`
	// Billable is the billable field.
	Billable *bool `json:"billable,omitempty"`
	// Duration: When there are values for both `start` and `end`, `duration` is ignored. The `stop` parameter can be used instead of ...
	Duration int64 `json:"duration,omitempty"`
	// Assignee: Workspace owners and admins can include any user id. Workspace members can only include their own user id. Unlimited ...
	Assignee *int64 `json:"assignee,omitempty"`
	// Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...
	Tid *string `json:"tid,omitempty"`
}
```

TimeTrackingCreateRequest represents a ClickUp API TimeTracking object.

**Campos:**

- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the description field.
- `Tags` (`[]TagsCreateSpaceTagRequestTag`) — tag ``json:"tags,omitempty"``: Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
- `Start` (`int64`) — tag ``json:"start,omitempty"``: Start is the start field.
- `Stop` (`*int64`) — tag ``json:"stop,omitempty"``: Stop: The `duration` parameter can be used instead of the `stop` parameter.
- `End` (`*int64`) — tag ``json:"end,omitempty"``: End is the end field.
- `Billable` (`*bool`) — tag ``json:"billable,omitempty"``: Billable is the billable field.
- `Duration` (`int64`) — tag ``json:"duration,omitempty"``: Duration: When there are values for both `start` and `end`, `duration` is ignored. The `stop` parameter can be used instead of ...
- `Assignee` (`*int64`) — tag ``json:"assignee,omitempty"``: Assignee: Workspace owners and admins can include any user id. Workspace members can only include their own user id. Unlimited ...
- `Tid` (`*string`) — tag ``json:"tid,omitempty"``: Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...

#### `type TimeTrackingDeleteLegacyTaskTimeOptions` (struct)

```go
type TimeTrackingDeleteLegacyTaskTimeOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TimeTrackingDeleteLegacyTaskTimeOptions holds optional query parameters for [TimeTrackingService.DeleteLegacyTaskTime].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TimeTrackingGetOptions` (struct)

```go
type TimeTrackingGetOptions struct {
	// IncludeTaskTags sets the include_task_tags query parameter.
	IncludeTaskTags *bool
	// IncludeLocationNames sets the include_location_names query parameter.
	IncludeLocationNames *bool
	// IncludeApprovalHistory sets the include_approval_history query parameter.
	IncludeApprovalHistory *bool
	// IncludeApprovalDetails sets the include_approval_details query parameter.
	IncludeApprovalDetails *bool
}
```

TimeTrackingGetOptions holds optional query parameters for [TimeTrackingService.Get].

**Campos:**

- `IncludeTaskTags` (`*bool`): IncludeTaskTags sets the include_task_tags query parameter.
- `IncludeLocationNames` (`*bool`): IncludeLocationNames sets the include_location_names query parameter.
- `IncludeApprovalHistory` (`*bool`): IncludeApprovalHistory sets the include_approval_history query parameter.
- `IncludeApprovalDetails` (`*bool`): IncludeApprovalDetails sets the include_approval_details query parameter.

#### `type TimeTrackingListLegacyTaskTimeOptions` (struct)

```go
type TimeTrackingListLegacyTaskTimeOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TimeTrackingListLegacyTaskTimeOptions holds optional query parameters for [TimeTrackingService.ListLegacyTaskTime].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TimeTrackingListOptions` (struct)

```go
type TimeTrackingListOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
	// StartDate sets the start_date query parameter.
	StartDate *float64
	// EndDate sets the end_date query parameter.
	EndDate *float64
	// Assignee sets the assignee query parameter.
	Assignee *float64
	// IncludeTaskTags sets the include_task_tags query parameter.
	IncludeTaskTags *bool
	// IncludeLocationNames sets the include_location_names query parameter.
	IncludeLocationNames *bool
	// IncludeApprovalHistory sets the include_approval_history query parameter.
	IncludeApprovalHistory *bool
	// IncludeApprovalDetails sets the include_approval_details query parameter.
	IncludeApprovalDetails *bool
	// SpaceID sets the space_id query parameter.
	SpaceID *float64
	// FolderID sets the folder_id query parameter.
	FolderID *float64
	// ListID sets the list_id query parameter.
	ListID *float64
	// TaskID sets the task_id query parameter.
	TaskID string
	// IsBillable sets the is_billable query parameter.
	IsBillable *bool
}
```

TimeTrackingListOptions holds optional query parameters for [TimeTrackingService.List].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
- `StartDate` (`*float64`): StartDate sets the start_date query parameter.
- `EndDate` (`*float64`): EndDate sets the end_date query parameter.
- `Assignee` (`*float64`): Assignee sets the assignee query parameter.
- `IncludeTaskTags` (`*bool`): IncludeTaskTags sets the include_task_tags query parameter.
- `IncludeLocationNames` (`*bool`): IncludeLocationNames sets the include_location_names query parameter.
- `IncludeApprovalHistory` (`*bool`): IncludeApprovalHistory sets the include_approval_history query parameter.
- `IncludeApprovalDetails` (`*bool`): IncludeApprovalDetails sets the include_approval_details query parameter.
- `SpaceID` (`*float64`): SpaceID sets the space_id query parameter.
- `FolderID` (`*float64`): FolderID sets the folder_id query parameter.
- `ListID` (`*float64`): ListID sets the list_id query parameter.
- `TaskID` (`string`): TaskID sets the task_id query parameter.
- `IsBillable` (`*bool`): IsBillable sets the is_billable query parameter.

#### `type TimeTrackingRenameTagRequest` (struct)

```go
type TimeTrackingRenameTagRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// NewName is the new_name field.
	NewName string `json:"new_name,omitempty"`
	// TagBg is the tag_bg field.
	TagBg string `json:"tag_bg,omitempty"`
	// TagFg is the tag_fg field.
	TagFg string `json:"tag_fg,omitempty"`
}
```

TimeTrackingRenameTagRequest represents a ClickUp API TimeTracking object.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the name field.
- `NewName` (`string`) — tag ``json:"new_name,omitempty"``: NewName is the new_name field.
- `TagBg` (`string`) — tag ``json:"tag_bg,omitempty"``: TagBg is the tag_bg field.
- `TagFg` (`string`) — tag ``json:"tag_fg,omitempty"``: TagFg is the tag_fg field.

#### `type TimeTrackingRunningOptions` (struct)

```go
type TimeTrackingRunningOptions struct {
	// Assignee sets the assignee query parameter.
	Assignee *float64
}
```

TimeTrackingRunningOptions holds optional query parameters for [TimeTrackingService.Running].

**Campos:**

- `Assignee` (`*float64`): Assignee sets the assignee query parameter.

#### `type TimeTrackingService` (struct)

```go
type TimeTrackingService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

TimeTrackingService provides operations for ClickUp TimeTracking endpoints.

**Métodos:**

```go
func (s *TimeTrackingService) AddTags(ctx context.Context, workspaceID string, req TimeTrackingAddTagsRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req TimeTrackingAddTagsRequest`
- **Retornos:** `*Response`, `error`

AddTags calls POST /v2/team/{team_id}/time_entries/tags (Add tags from time entries).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) Create(ctx context.Context, workspaceID string, req TimeTrackingCreateRequest, opts *TimeTrackingCreateOptions) (TimeEntry, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req TimeTrackingCreateRequest`, `opts *TimeTrackingCreateOptions`
- **Retornos:** `TimeEntry`, `*Response`, `error`

Create calls POST /v2/team/{team_Id}/time_entries (Create a time entry).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) Delete(ctx context.Context, workspaceID string, timerID string) (TimeEntryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `timerID string`
- **Retornos:** `TimeEntryResponse`, `*Response`, `error`

Delete calls DELETE /v2/team/{team_id}/time_entries/{timer_id} (Delete a time Entry).
ClickUp v2 refers to Workspaces as teams in the URL path.
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TimeTrackingService) DeleteLegacyTaskTime(ctx context.Context, taskID string, intervalID string, opts *TimeTrackingDeleteLegacyTaskTimeOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `intervalID string`, `opts *TimeTrackingDeleteLegacyTaskTimeOptions`
- **Retornos:** `*Response`, `error`

DeleteLegacyTaskTime calls DELETE /v2/task/{task_id}/time/{interval_id} (Delete time tracked).
Legacy endpoint: ClickUp recommends using the modern Time Tracking endpoints instead.
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TimeTrackingService) Get(ctx context.Context, workspaceID string, timerID string, opts *TimeTrackingGetOptions) (TimeEntryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `timerID string`, `opts *TimeTrackingGetOptions`
- **Retornos:** `TimeEntryResponse`, `*Response`, `error`

Get calls GET /v2/team/{team_id}/time_entries/{timer_id} (Get singular time entry).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) History(ctx context.Context, workspaceID string, timerID string) (TimeEntryHistoryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `timerID string`
- **Retornos:** `TimeEntryHistoryResponse`, `*Response`, `error`

History calls GET /v2/team/{team_id}/time_entries/{timer_id}/history (Get time entry history).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) List(ctx context.Context, workspaceID string, opts *TimeTrackingListOptions) (TimeEntriesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *TimeTrackingListOptions`
- **Retornos:** `TimeEntriesResponse`, `*Response`, `error`

List calls GET /v2/team/{team_Id}/time_entries (Get time entries within a date range).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) ListLegacyTaskTime(ctx context.Context, taskID string, opts *TimeTrackingListLegacyTaskTimeOptions) (LegacyTaskTimeResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `opts *TimeTrackingListLegacyTaskTimeOptions`
- **Retornos:** `LegacyTaskTimeResponse`, `*Response`, `error`

ListLegacyTaskTime calls GET /v2/task/{task_id}/time (Get tracked time).
Legacy endpoint: ClickUp recommends using the modern Time Tracking endpoints instead.

```go
func (s *TimeTrackingService) ListTags(ctx context.Context, workspaceID string) (TimeEntryTagsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `TimeEntryTagsResponse`, `*Response`, `error`

ListTags calls GET /v2/team/{team_id}/time_entries/tags (Get all tags from time entries).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) RemoveTags(ctx context.Context, workspaceID string, req TimeTrackingAddTagsRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req TimeTrackingAddTagsRequest`
- **Retornos:** `*Response`, `error`

RemoveTags calls DELETE /v2/team/{team_id}/time_entries/tags (Remove tags from time entries).
ClickUp v2 refers to Workspaces as teams in the URL path.
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *TimeTrackingService) RenameTag(ctx context.Context, workspaceID string, req TimeTrackingRenameTagRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req TimeTrackingRenameTagRequest`
- **Retornos:** `*Response`, `error`

RenameTag calls PUT /v2/team/{team_id}/time_entries/tags (Change tag names from time entries).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) Running(ctx context.Context, workspaceID string, opts *TimeTrackingRunningOptions) (TimeEntryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *TimeTrackingRunningOptions`
- **Retornos:** `TimeEntryResponse`, `*Response`, `error`

Running calls GET /v2/team/{team_id}/time_entries/current (Get running time entry).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) Start(ctx context.Context, workspaceID string, req TimeTrackingStartRequest, opts *TimeTrackingStartOptions) (TimeEntryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req TimeTrackingStartRequest`, `opts *TimeTrackingStartOptions`
- **Retornos:** `TimeEntryResponse`, `*Response`, `error`

Start calls POST /v2/team/{team_Id}/time_entries/start (Start a time Entry).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) Stop(ctx context.Context, workspaceID string) (TimeEntryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `TimeEntryResponse`, `*Response`, `error`

Stop calls POST /v2/team/{team_id}/time_entries/stop (Stop a time Entry).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) TrackLegacyTaskTime(ctx context.Context, taskID string, req TimeTrackingTrackLegacyTaskTimeRequest, opts *TimeTrackingTrackLegacyTaskTimeOptions) (TimeTrackingTrackLegacyTaskTimeResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `req TimeTrackingTrackLegacyTaskTimeRequest`, `opts *TimeTrackingTrackLegacyTaskTimeOptions`
- **Retornos:** `TimeTrackingTrackLegacyTaskTimeResponse`, `*Response`, `error`

TrackLegacyTaskTime calls POST /v2/task/{task_id}/time (Track time).
Legacy endpoint: ClickUp recommends using the modern Time Tracking endpoints instead.

```go
func (s *TimeTrackingService) Update(ctx context.Context, workspaceID string, timerID string, req TimeTrackingUpdateRequest, opts *TimeTrackingUpdateOptions) (TimeEntryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `timerID string`, `req TimeTrackingUpdateRequest`, `opts *TimeTrackingUpdateOptions`
- **Retornos:** `TimeEntryResponse`, `*Response`, `error`

Update calls PUT /v2/team/{team_id}/time_entries/{timer_id} (Update a time Entry).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *TimeTrackingService) UpdateLegacyTaskTime(ctx context.Context, taskID string, intervalID string, req TimeTrackingTrackLegacyTaskTimeRequest, opts *TimeTrackingUpdateLegacyTaskTimeOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `intervalID string`, `req TimeTrackingTrackLegacyTaskTimeRequest`, `opts *TimeTrackingUpdateLegacyTaskTimeOptions`
- **Retornos:** `*Response`, `error`

UpdateLegacyTaskTime calls PUT /v2/task/{task_id}/time/{interval_id} (Edit time tracked).
Legacy endpoint: ClickUp recommends using the modern Time Tracking endpoints instead.

#### `type TimeTrackingStartOptions` (struct)

```go
type TimeTrackingStartOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TimeTrackingStartOptions holds optional query parameters for [TimeTrackingService.Start].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TimeTrackingStartRequest` (struct)

```go
type TimeTrackingStartRequest struct {
	// Description is the description field.
	Description *string `json:"description,omitempty"`
	// Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
	Tags []FoldersUpdateRequest `json:"tags,omitempty"`
	// Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...
	Tid *string `json:"tid,omitempty"`
	// Billable is the billable field.
	Billable *bool `json:"billable,omitempty"`
}
```

TimeTrackingStartRequest represents a ClickUp API TimeTracking object.

**Campos:**

- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the description field.
- `Tags` (`[]FoldersUpdateRequest`) — tag ``json:"tags,omitempty"``: Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
- `Tid` (`*string`) — tag ``json:"tid,omitempty"``: Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...
- `Billable` (`*bool`) — tag ``json:"billable,omitempty"``: Billable is the billable field.

#### `type TimeTrackingTrackLegacyTaskTimeOptions` (struct)

```go
type TimeTrackingTrackLegacyTaskTimeOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TimeTrackingTrackLegacyTaskTimeOptions holds optional query parameters for [TimeTrackingService.TrackLegacyTaskTime].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TimeTrackingTrackLegacyTaskTimeRequest` (struct)

```go
type TimeTrackingTrackLegacyTaskTimeRequest struct {
	// Start is the start field.
	Start int64 `json:"start,omitempty"`
	// End is the end field.
	End int64 `json:"end,omitempty"`
	// Time is the time field.
	Time int64 `json:"time,omitempty"`
}
```

TimeTrackingTrackLegacyTaskTimeRequest represents a ClickUp API TimeTracking object.

**Campos:**

- `Start` (`int64`) — tag ``json:"start,omitempty"``: Start is the start field.
- `End` (`int64`) — tag ``json:"end,omitempty"``: End is the end field.
- `Time` (`int64`) — tag ``json:"time,omitempty"``: Time is the time field.

#### `type TimeTrackingTrackLegacyTaskTimeResponse` (struct)

```go
type TimeTrackingTrackLegacyTaskTimeResponse struct {
	// ID is the id field.
	ID StringID `json:"id,omitempty"`
}
```

TimeTrackingTrackLegacyTaskTimeResponse represents a ClickUp API TimeTracking object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the id field.

#### `type TimeTrackingUpdateLegacyTaskTimeOptions` (struct)

```go
type TimeTrackingUpdateLegacyTaskTimeOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TimeTrackingUpdateLegacyTaskTimeOptions holds optional query parameters for [TimeTrackingService.UpdateLegacyTaskTime].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TimeTrackingUpdateOptions` (struct)

```go
type TimeTrackingUpdateOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}
```

TimeTrackingUpdateOptions holds optional query parameters for [TimeTrackingService.Update].

**Campos:**

- `CustomTaskIDOptions` (`CustomTaskIDOptions`): CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).

#### `type TimeTrackingUpdateRequest` (struct)

```go
type TimeTrackingUpdateRequest struct {
	// Description is the description field.
	Description *string `json:"description,omitempty"`
	// Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
	Tags []Tag `json:"tags,omitempty"`
	// TagAction: Tag actions are `replace`, `add`, and `remove`. You can perform one tag action per request.
	TagAction *string `json:"tag_action,omitempty"`
	// Start: When providing `start`, you must also provide `end`.
	Start *int64 `json:"start,omitempty"`
	// End: When providing `end`, you must also provide `start`.
	End *int64 `json:"end,omitempty"`
	// Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...
	Tid *string `json:"tid,omitempty"`
	// Billable is the billable field.
	Billable *bool `json:"billable,omitempty"`
	// Duration is the duration field.
	Duration *int64 `json:"duration,omitempty"`
}
```

TimeTrackingUpdateRequest represents a ClickUp API TimeTracking object.

**Campos:**

- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is the description field.
- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``: Tags: Unlimited uses of time entry tags are available on the Business Plus and Enterprise Plan.
- `TagAction` (`*string`) — tag ``json:"tag_action,omitempty"``: TagAction: Tag actions are `replace`, `add`, and `remove`. You can perform one tag action per request.
- `Start` (`*int64`) — tag ``json:"start,omitempty"``: Start: When providing `start`, you must also provide `end`.
- `End` (`*int64`) — tag ``json:"end,omitempty"``: End: When providing `end`, you must also provide `start`.
- `Tid` (`*string`) — tag ``json:"tid,omitempty"``: Tid: You can provide a task ID to associate the time entry with a task. Unlimited uses of time entries that are not associ...
- `Billable` (`*bool`) — tag ``json:"billable,omitempty"``: Billable is the billable field.
- `Duration` (`*int64`) — tag ``json:"duration,omitempty"``: Duration is the duration field.

#### `type TypeConfig` (struct)

```go
type TypeConfig struct {
	// Default holds the optional default value, whose JSON type varies per field
	// type (string, integer, or null). See https://developer.clickup.com/docs/customfields.
	Default json.RawMessage `json:"default,omitempty"`
	// Placeholder is the input placeholder text.
	Placeholder string `json:"placeholder,omitempty"`
	// NewDropDown reports whether the dropdown uses the new format.
	NewDropDown *bool `json:"new_drop_down,omitempty"`
	// SingleUser reports whether a users field allows only one user.
	SingleUser *bool `json:"single_user,omitempty"`
	// IncludeGroups reports whether user groups can be selected.
	IncludeGroups *bool `json:"include_groups,omitempty"`
	// IncludeGuests reports whether guests can be selected.
	IncludeGuests *bool `json:"include_guests,omitempty"`
	// IncludeTeamMembers reports whether workspace members can be selected.
	IncludeTeamMembers *bool `json:"include_team_members,omitempty"`
	// IncludeFollowers reports whether followers are included.
	IncludeFollowers *bool `json:"include_followers,omitempty"`
	// Options lists selectable choices for dropdown and label fields.
	Options []TypeConfigOption `json:"options,omitempty"`
	// Precision is the decimal precision for number/currency fields.
	Precision *FlexInt `json:"precision,omitempty"`
	// CurrencyType is the ISO currency code (for example, "USD", "BRL").
	CurrencyType string `json:"currency_type,omitempty"`
	// Start is the minimum bound for progress fields.
	Start *FlexInt `json:"start,omitempty"`
	// End is the maximum bound for progress fields.
	End *FlexInt `json:"end,omitempty"`
	// Count is the maximum rating count (e.g. 5 stars).
	Count *FlexInt `json:"count,omitempty"`
	// CodePoint is the emoji code point for rating fields.
	CodePoint string `json:"code_point,omitempty"`
	// SubcategoryID is the linked list ID for list relationship fields.
	SubcategoryID StringID `json:"subcategory_id,omitempty"`
	// LinkedSubcategoryAccess reports access to the linked list.
	LinkedSubcategoryAccess *bool `json:"linked_subcategory_access,omitempty"`
	// Tracking configures automatic progress tracking sources.
	Tracking *TypeConfigTracking `json:"tracking,omitempty"`
	// CompleteOn is the status index that marks progress complete.
	CompleteOn *FlexInt `json:"complete_on,omitempty"`
	// Formula is the formula expression for formula custom fields.
	Formula string `json:"formula,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TypeConfig describes the type-specific configuration of a ClickUp
[CustomField].

**Campos:**

- `Default` (`json.RawMessage`) — tag ``json:"default,omitempty"``: Default holds the optional default value, whose JSON type varies per field
- `Placeholder` (`string`) — tag ``json:"placeholder,omitempty"``: Placeholder is the input placeholder text.
- `NewDropDown` (`*bool`) — tag ``json:"new_drop_down,omitempty"``: NewDropDown reports whether the dropdown uses the new format.
- `SingleUser` (`*bool`) — tag ``json:"single_user,omitempty"``: SingleUser reports whether a users field allows only one user.
- `IncludeGroups` (`*bool`) — tag ``json:"include_groups,omitempty"``: IncludeGroups reports whether user groups can be selected.
- `IncludeGuests` (`*bool`) — tag ``json:"include_guests,omitempty"``: IncludeGuests reports whether guests can be selected.
- `IncludeTeamMembers` (`*bool`) — tag ``json:"include_team_members,omitempty"``: IncludeTeamMembers reports whether workspace members can be selected.
- `IncludeFollowers` (`*bool`) — tag ``json:"include_followers,omitempty"``: IncludeFollowers reports whether followers are included.
- `Options` (`[]TypeConfigOption`) — tag ``json:"options,omitempty"``: Options lists selectable choices for dropdown and label fields.
- `Precision` (`*FlexInt`) — tag ``json:"precision,omitempty"``: Precision is the decimal precision for number/currency fields.
- `CurrencyType` (`string`) — tag ``json:"currency_type,omitempty"``: CurrencyType is the ISO currency code (for example, "USD", "BRL").
- `Start` (`*FlexInt`) — tag ``json:"start,omitempty"``: Start is the minimum bound for progress fields.
- `End` (`*FlexInt`) — tag ``json:"end,omitempty"``: End is the maximum bound for progress fields.
- `Count` (`*FlexInt`) — tag ``json:"count,omitempty"``: Count is the maximum rating count (e.g. 5 stars).
- `CodePoint` (`string`) — tag ``json:"code_point,omitempty"``: CodePoint is the emoji code point for rating fields.
- `SubcategoryID` (`StringID`) — tag ``json:"subcategory_id,omitempty"``: SubcategoryID is the linked list ID for list relationship fields.
- `LinkedSubcategoryAccess` (`*bool`) — tag ``json:"linked_subcategory_access,omitempty"``: LinkedSubcategoryAccess reports access to the linked list.
- `Tracking` (`*TypeConfigTracking`) — tag ``json:"tracking,omitempty"``: Tracking configures automatic progress tracking sources.
- `CompleteOn` (`*FlexInt`) — tag ``json:"complete_on,omitempty"``: CompleteOn is the status index that marks progress complete.
- `Formula` (`string`) — tag ``json:"formula,omitempty"``: Formula is the formula expression for formula custom fields.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v TypeConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TypeConfig, re-emitting any preserved Extra fields.

```go
func (v *TypeConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TypeConfig, capturing unknown fields in Extra.

#### `type TypeConfigOption` (struct)

```go
type TypeConfigOption struct {
	// ID is the option UUID.
	ID StringID `json:"id,omitempty"`
	// Name is the option display name (dropdown fields).
	Name string `json:"name,omitempty"`
	// Label is the option display label (labels fields).
	Label string `json:"label,omitempty"`
	// Color is the hex color code of the option.
	Color string `json:"color,omitempty"`
	// Orderindex is the option's zero-based order index.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Value is an optional option value.
	Value *FlexInt `json:"value,omitempty"`
	// Type is the optional option type discriminator.
	Type string `json:"type,omitempty"`
}
```

TypeConfigOption represents one selectable option inside a dropdown or label
Custom Field's [TypeConfig].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the option UUID.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the option display name (dropdown fields).
- `Label` (`string`) — tag ``json:"label,omitempty"``: Label is the option display label (labels fields).
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the hex color code of the option.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the option's zero-based order index.
- `Value` (`*FlexInt`) — tag ``json:"value,omitempty"``: Value is an optional option value.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the optional option type discriminator.

#### `type TypeConfigTracking` (struct)

```go
type TypeConfigTracking struct {
	// Subtasks reports whether subtasks contribute to progress.
	Subtasks bool `json:"subtasks,omitempty"`
	// Checklists reports whether checklists contribute to progress.
	Checklists bool `json:"checklists,omitempty"`
	// AssignedComments reports whether assigned comments contribute to progress.
	AssignedComments bool `json:"assigned_comments,omitempty"`
}
```

TypeConfigTracking configures progress tracking on automatic_progress Custom
Fields.

**Campos:**

- `Subtasks` (`bool`) — tag ``json:"subtasks,omitempty"``: Subtasks reports whether subtasks contribute to progress.
- `Checklists` (`bool`) — tag ``json:"checklists,omitempty"``: Checklists reports whether checklists contribute to progress.
- `AssignedComments` (`bool`) — tag ``json:"assigned_comments,omitempty"``: AssignedComments reports whether assigned comments contribute to progress.

#### `type User` (struct)

```go
type User struct {
	// ID is the ClickUp user identifier (numeric or string).
	ID StringID `json:"id,omitempty"`
	// Username is the user's display name.
	Username string `json:"username,omitempty"`
	// Email is the user's email address.
	Email string `json:"email,omitempty"`
	// Color is the user's avatar hex color.
	Color string `json:"color,omitempty"`
	// Initials is the user's short initials.
	Initials string `json:"initials,omitempty"`
	// ProfilePicture is the URL of the user's avatar image.
	ProfilePicture string `json:"profilePicture,omitempty"`
	// Role is the built-in ClickUp role code (1=owner, 2=admin, 3=member, 4=guest).
	Role FlexInt `json:"role,omitempty"`
	// RoleSubtype is an optional ClickUp role subtype code.
	RoleSubtype FlexInt `json:"role_subtype,omitempty"`
	// RoleKey is the textual role key (for example, "member", "admin").
	RoleKey string `json:"role_key,omitempty"`
	// CustomRole is the custom role assigned to the user on Enterprise plans.
	CustomRole *CustomRole `json:"custom_role,omitempty"`
	// LastActive is the timestamp of the user's last activity in milliseconds.
	LastActive EpochMillis `json:"last_active,omitempty"`
	// DateJoined is the timestamp when the user joined the Workspace.
	DateJoined EpochMillis `json:"date_joined,omitempty"`
	// DateInvited is the timestamp when the user was invited.
	DateInvited EpochMillis `json:"date_invited,omitempty"`
	// Timezone is the user's IANA timezone name.
	Timezone string `json:"timezone,omitempty"`
	// Timezeone mirrors ClickUp's v2 schema spelling ("timezeone") when returned.
	Timezeone string `json:"timezeone,omitempty"`
	// WeekStartDay is the first day of the week (0=Sunday, 1=Monday).
	WeekStartDay *FlexInt `json:"week_start_day,omitempty"`
	// GlobalFontSupport reports whether global font support is enabled.
	GlobalFontSupport *bool `json:"global_font_support,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

User represents a ClickUp user across Workspaces, Tasks, Comments, Goals,
Guests, and Time Entries.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the ClickUp user identifier (numeric or string).
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the user's display name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the user's email address.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the user's avatar hex color.
- `Initials` (`string`) — tag ``json:"initials,omitempty"``: Initials is the user's short initials.
- `ProfilePicture` (`string`) — tag ``json:"profilePicture,omitempty"``: ProfilePicture is the URL of the user's avatar image.
- `Role` (`FlexInt`) — tag ``json:"role,omitempty"``: Role is the built-in ClickUp role code (1=owner, 2=admin, 3=member, 4=guest).
- `RoleSubtype` (`FlexInt`) — tag ``json:"role_subtype,omitempty"``: RoleSubtype is an optional ClickUp role subtype code.
- `RoleKey` (`string`) — tag ``json:"role_key,omitempty"``: RoleKey is the textual role key (for example, "member", "admin").
- `CustomRole` (`*CustomRole`) — tag ``json:"custom_role,omitempty"``: CustomRole is the custom role assigned to the user on Enterprise plans.
- `LastActive` (`EpochMillis`) — tag ``json:"last_active,omitempty"``: LastActive is the timestamp of the user's last activity in milliseconds.
- `DateJoined` (`EpochMillis`) — tag ``json:"date_joined,omitempty"``: DateJoined is the timestamp when the user joined the Workspace.
- `DateInvited` (`EpochMillis`) — tag ``json:"date_invited,omitempty"``: DateInvited is the timestamp when the user was invited.
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the user's IANA timezone name.
- `Timezeone` (`string`) — tag ``json:"timezeone,omitempty"``: Timezeone mirrors ClickUp's v2 schema spelling ("timezeone") when returned.
- `WeekStartDay` (`*FlexInt`) — tag ``json:"week_start_day,omitempty"``: WeekStartDay is the first day of the week (0=Sunday, 1=Monday).
- `GlobalFontSupport` (`*bool`) — tag ``json:"global_font_support,omitempty"``: GlobalFontSupport reports whether global font support is enabled.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v User) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes User, re-emitting any preserved Extra fields.

```go
func (v *User) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes User, accepting a JSON object, plain string (stored in
Username), or null, and capturing unknown fields in Extra.

#### `type UserGroup` (struct)

```go
type UserGroup struct {
	// ID is the User Group identifier.
	ID StringID `json:"id,omitempty"`
	// TeamID is the Workspace identifier owning the User Group.
	TeamID StringID `json:"team_id,omitempty"`
	// UserID is the creator's user identifier.
	UserID StringID `json:"userid,omitempty"`
	// Name is the group display name.
	Name string `json:"name,omitempty"`
	// Handle is the group mention handle.
	Handle string `json:"handle,omitempty"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Initials is the group initials.
	Initials string `json:"initials,omitempty"`
	// Members lists users belonging to the group.
	Members []User `json:"members,omitempty"`
	// Avatar holds the group avatar metadata.
	Avatar *UserGroupAvatar `json:"avatar,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UserGroup represents a ClickUp User Group (called "team" or "group" in v2).

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the User Group identifier.
- `TeamID` (`StringID`) — tag ``json:"team_id,omitempty"``: TeamID is the Workspace identifier owning the User Group.
- `UserID` (`StringID`) — tag ``json:"userid,omitempty"``: UserID is the creator's user identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the group display name.
- `Handle` (`string`) — tag ``json:"handle,omitempty"``: Handle is the group mention handle.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `Initials` (`string`) — tag ``json:"initials,omitempty"``: Initials is the group initials.
- `Members` (`[]User`) — tag ``json:"members,omitempty"``: Members lists users belonging to the group.
- `Avatar` (`*UserGroupAvatar`) — tag ``json:"avatar,omitempty"``: Avatar holds the group avatar metadata.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v UserGroup) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes UserGroup, re-emitting any preserved Extra fields.

```go
func (v *UserGroup) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes UserGroup, capturing unknown fields in Extra.

#### `type UserGroupAvatar` (struct)

```go
type UserGroupAvatar struct {
	// AttachmentID is the avatar attachment identifier.
	AttachmentID StringID `json:"attachment_id,omitempty"`
	// Color is the avatar background color.
	Color string `json:"color,omitempty"`
	// Source is the avatar source type.
	Source string `json:"source,omitempty"`
	// Icon is the avatar icon name.
	Icon string `json:"icon,omitempty"`
}
```

UserGroupAvatar represents the avatar configuration of a ClickUp User Group.

**Campos:**

- `AttachmentID` (`StringID`) — tag ``json:"attachment_id,omitempty"``: AttachmentID is the avatar attachment identifier.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the avatar background color.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source is the avatar source type.
- `Icon` (`string`) — tag ``json:"icon,omitempty"``: Icon is the avatar icon name.

#### `type UserGroupsListResponse` (struct)

```go
type UserGroupsListResponse struct {
	// Groups lists User Groups in the Workspace.
	Groups []UserGroup `json:"groups,omitempty"`
}
```

UserGroupsListResponse is the envelope returned by [GroupsService.List].

**Campos:**

- `Groups` (`[]UserGroup`) — tag ``json:"groups,omitempty"``: Groups lists User Groups in the Workspace.

#### `type UsersGetOptions` (struct)

```go
type UsersGetOptions struct {
	// IncludeShared sets the include_shared query parameter.
	IncludeShared *bool
}
```

UsersGetOptions holds optional query parameters for [UsersService.Get].

**Campos:**

- `IncludeShared` (`*bool`): IncludeShared sets the include_shared query parameter.

#### `type UsersInviteRequest` (struct)

```go
type UsersInviteRequest struct {
	// Email is the email field.
	Email string `json:"email,omitempty"`
	// Admin is the admin field.
	Admin bool `json:"admin,omitempty"`
	// CustomRoleID is the custom_role_id field.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}
```

UsersInviteRequest represents a ClickUp API Users object.

**Campos:**

- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the email field.
- `Admin` (`bool`) — tag ``json:"admin,omitempty"``: Admin is the admin field.
- `CustomRoleID` (`*int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID is the custom_role_id field.

#### `type UsersService` (struct)

```go
type UsersService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

UsersService provides operations for ClickUp Users endpoints.

**Métodos:**

```go
func (s *UsersService) Get(ctx context.Context, workspaceID string, userID string, opts *UsersGetOptions) (MemberResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `opts *UsersGetOptions`
- **Retornos:** `MemberResponse`, `*Response`, `error`

Get calls GET /v2/team/{team_id}/user/{user_id} (Get User).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.

```go
func (s *UsersService) Invite(ctx context.Context, workspaceID string, req UsersInviteRequest) (WorkspaceResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req UsersInviteRequest`
- **Retornos:** `WorkspaceResponse`, `*Response`, `error`

Invite calls POST /v2/team/{team_id}/user (Invite User To Workspace).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.
Warning: sends an invitation to people; never retried automatically.

```go
func (s *UsersService) Remove(ctx context.Context, workspaceID string, userID string) (WorkspaceResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`
- **Retornos:** `WorkspaceResponse`, `*Response`, `error`

Remove calls DELETE /v2/team/{team_id}/user/{user_id} (Remove User From Workspace).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *UsersService) Update(ctx context.Context, workspaceID string, userID string, req UsersUpdateRequest) (MemberResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `req UsersUpdateRequest`
- **Retornos:** `MemberResponse`, `*Response`, `error`

Update calls PUT /v2/team/{team_id}/user/{user_id} (Edit User On Workspace).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.
Warning: modifies access permissions; never retried automatically.

#### `type UsersUpdateRequest` (struct)

```go
type UsersUpdateRequest struct {
	// Username is the username field.
	Username string `json:"username,omitempty"`
	// Admin is the admin field.
	Admin bool `json:"admin,omitempty"`
	// CustomRoleID is the custom_role_id field.
	CustomRoleID int64 `json:"custom_role_id,omitempty"`
}
```

UsersUpdateRequest represents a ClickUp API Users object.

**Campos:**

- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the username field.
- `Admin` (`bool`) — tag ``json:"admin,omitempty"``: Admin is the admin field.
- `CustomRoleID` (`int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID is the custom_role_id field.

#### `type View` (struct)

```go
type View struct {
	// ID is the View identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the View display name.
	Name string `json:"name,omitempty"`
	// Type is the View type (for example, "list", "board", "calendar", "gantt").
	Type string `json:"type,omitempty"`
	// Parent identifies the container owning this View.
	Parent ViewParent `json:"parent,omitzero"`
	// Grouping configures how tasks are grouped.
	Grouping ViewGrouping `json:"grouping,omitzero"`
	// Divide configures swimlanes.
	Divide ViewDivide `json:"divide,omitzero"`
	// Sorting configures task sorting rules.
	Sorting ViewSorting `json:"sorting,omitzero"`
	// Filters configures task filters.
	Filters ViewFilters `json:"filters,omitzero"`
	// Columns configures visible columns.
	Columns ViewColumns `json:"columns,omitzero"`
	// TeamSidebar configures the team sidebar.
	TeamSidebar ViewTeamSidebar `json:"team_sidebar,omitzero"`
	// Settings holds view display settings.
	Settings ViewSettings `json:"settings,omitzero"`
	// DateCreated is the creation timestamp in milliseconds.
	DateCreated EpochMillis `json:"date_created,omitempty"`
	// Creator is the numeric user ID of the View creator.
	Creator FlexInt `json:"creator,omitempty"`
	// Visibility is the View visibility setting.
	Visibility string `json:"visibility,omitempty"`
	// Protected reports whether the View is protected from edits.
	Protected bool `json:"protected,omitempty"`
	// ProtectedNote is an optional explanation for View protection.
	ProtectedNote string `json:"protected_note,omitempty"`
	// ProtectedBy is the user ID that protected the View.
	ProtectedBy StringID `json:"protected_by,omitempty"`
	// DateProtected is the timestamp when the View was protected.
	DateProtected EpochMillis `json:"date_protected,omitempty"`
	// Orderindex is the display order of the View.
	Orderindex OrderIndex `json:"orderindex,omitempty"`
	// Public reports whether the View is publicly shared.
	Public bool `json:"public,omitempty"`
	// PublicURL is the public share URL when Public is true.
	PublicURL string `json:"public_url,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

View represents a ClickUp View at Workspace, Space, Folder, or List level.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the View identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the View display name.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the View type (for example, "list", "board", "calendar", "gantt").
- `Parent` (`ViewParent`) — tag ``json:"parent,omitzero"``: Parent identifies the container owning this View.
- `Grouping` (`ViewGrouping`) — tag ``json:"grouping,omitzero"``: Grouping configures how tasks are grouped.
- `Divide` (`ViewDivide`) — tag ``json:"divide,omitzero"``: Divide configures swimlanes.
- `Sorting` (`ViewSorting`) — tag ``json:"sorting,omitzero"``: Sorting configures task sorting rules.
- `Filters` (`ViewFilters`) — tag ``json:"filters,omitzero"``: Filters configures task filters.
- `Columns` (`ViewColumns`) — tag ``json:"columns,omitzero"``: Columns configures visible columns.
- `TeamSidebar` (`ViewTeamSidebar`) — tag ``json:"team_sidebar,omitzero"``: TeamSidebar configures the team sidebar.
- `Settings` (`ViewSettings`) — tag ``json:"settings,omitzero"``: Settings holds view display settings.
- `DateCreated` (`EpochMillis`) — tag ``json:"date_created,omitempty"``: DateCreated is the creation timestamp in milliseconds.
- `Creator` (`FlexInt`) — tag ``json:"creator,omitempty"``: Creator is the numeric user ID of the View creator.
- `Visibility` (`string`) — tag ``json:"visibility,omitempty"``: Visibility is the View visibility setting.
- `Protected` (`bool`) — tag ``json:"protected,omitempty"``: Protected reports whether the View is protected from edits.
- `ProtectedNote` (`string`) — tag ``json:"protected_note,omitempty"``: ProtectedNote is an optional explanation for View protection.
- `ProtectedBy` (`StringID`) — tag ``json:"protected_by,omitempty"``: ProtectedBy is the user ID that protected the View.
- `DateProtected` (`EpochMillis`) — tag ``json:"date_protected,omitempty"``: DateProtected is the timestamp when the View was protected.
- `Orderindex` (`OrderIndex`) — tag ``json:"orderindex,omitempty"``: Orderindex is the display order of the View.
- `Public` (`bool`) — tag ``json:"public,omitempty"``: Public reports whether the View is publicly shared.
- `PublicURL` (`string`) — tag ``json:"public_url,omitempty"``: PublicURL is the public share URL when Public is true.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v View) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes View, re-emitting any preserved Extra fields.

```go
func (v *View) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes View, capturing unknown fields in Extra.

#### `type ViewColumnField` (struct)

```go
type ViewColumnField struct {
	// Field is the column field identifier.
	Field string `json:"field,omitempty"`
	// Idx is the column position index.
	Idx FlexInt `json:"idx,omitempty"`
	// Width is the column pixel width.
	Width FlexInt `json:"width,omitempty"`
	// Hidden reports whether the column is hidden.
	Hidden bool `json:"hidden,omitempty"`
	// Name is the custom column header name, if any.
	Name string `json:"name,omitempty"`
}
```

ViewColumnField describes one visible column in [ViewColumns].

**Campos:**

- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the column field identifier.
- `Idx` (`FlexInt`) — tag ``json:"idx,omitempty"``: Idx is the column position index.
- `Width` (`FlexInt`) — tag ``json:"width,omitempty"``: Width is the column pixel width.
- `Hidden` (`bool`) — tag ``json:"hidden,omitempty"``: Hidden reports whether the column is hidden.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the custom column header name, if any.

#### `type ViewColumns` (struct)

```go
type ViewColumns struct {
	// Fields lists configured columns.
	Fields []ViewColumnField `json:"fields,omitempty"`
}
```

ViewColumns configures columns displayed in a ClickUp [View].

**Campos:**

- `Fields` (`[]ViewColumnField`) — tag ``json:"fields,omitempty"``: Fields lists configured columns.

#### `type ViewDivide` (struct)

```go
type ViewDivide struct {
	// Field is the swimlane field name.
	Field string `json:"field,omitempty"`
	// Dir is the swimlane sort direction.
	Dir FlexInt `json:"dir,omitempty"`
	// Collapsed lists collapsed swimlane identifiers.
	Collapsed []string `json:"collapsed,omitempty"`
}
```

ViewDivide configures swimlanes/division in a ClickUp [View].

**Campos:**

- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the swimlane field name.
- `Dir` (`FlexInt`) — tag ``json:"dir,omitempty"``: Dir is the swimlane sort direction.
- `Collapsed` (`[]string`) — tag ``json:"collapsed,omitempty"``: Collapsed lists collapsed swimlane identifiers.

#### `type ViewFilterField` (struct)

```go
type ViewFilterField struct {
	// Field is the filtered field name.
	Field string `json:"field,omitempty"`
	// Op is the filter operator.
	Op string `json:"op,omitempty"`
	// Values holds the filter comparison values (free-form per field type).
	// See https://developer.clickup.com/reference/getview.
	Values []json.RawMessage `json:"values,omitempty"`
}
```

ViewFilterField represents one filter criterion inside [ViewFilters].

**Campos:**

- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the filtered field name.
- `Op` (`string`) — tag ``json:"op,omitempty"``: Op is the filter operator.
- `Values` (`[]json.RawMessage`) — tag ``json:"values,omitempty"``: Values holds the filter comparison values (free-form per field type).

#### `type ViewFilters` (struct)

```go
type ViewFilters struct {
	// Op is the boolean combinator ("AND" or "OR").
	Op string `json:"op,omitempty"`
	// Fields lists individual filter conditions.
	Fields []ViewFilterField `json:"fields,omitempty"`
	// Search is the full-text search query applied to the view.
	Search string `json:"search,omitempty"`
	// ShowClosed reports whether closed tasks are included.
	ShowClosed bool `json:"show_closed,omitempty"`
}
```

ViewFilters configures task filters on a ClickUp [View].

**Campos:**

- `Op` (`string`) — tag ``json:"op,omitempty"``: Op is the boolean combinator ("AND" or "OR").
- `Fields` (`[]ViewFilterField`) — tag ``json:"fields,omitempty"``: Fields lists individual filter conditions.
- `Search` (`string`) — tag ``json:"search,omitempty"``: Search is the full-text search query applied to the view.
- `ShowClosed` (`bool`) — tag ``json:"show_closed,omitempty"``: ShowClosed reports whether closed tasks are included.

#### `type ViewGrouping` (struct)

```go
type ViewGrouping struct {
	// Field is the grouping field ("none", "status", "priority", "assignee", "tag", "dueDate").
	Field string `json:"field,omitempty"`
	// Dir is the sort direction (1 ascending, -1 descending).
	Dir FlexInt `json:"dir,omitempty"`
	// Collapsed lists collapsed group identifiers.
	Collapsed []string `json:"collapsed,omitempty"`
	// Ignore reports whether grouping is ignored.
	Ignore bool `json:"ignore,omitempty"`
}
```

ViewGrouping configures how tasks are grouped in a ClickUp [View].

**Campos:**

- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the grouping field ("none", "status", "priority", "assignee", "tag", "dueDate").
- `Dir` (`FlexInt`) — tag ``json:"dir,omitempty"``: Dir is the sort direction (1 ascending, -1 descending).
- `Collapsed` (`[]string`) — tag ``json:"collapsed,omitempty"``: Collapsed lists collapsed group identifiers.
- `Ignore` (`bool`) — tag ``json:"ignore,omitempty"``: Ignore reports whether grouping is ignored.

#### `type ViewParent` (struct)

```go
type ViewParent struct {
	// ID is the Workspace, Space, Folder, or List identifier.
	ID StringID `json:"id,omitempty"`
	// Type is the hierarchy level code (7=Workspace, 4=Space, 5=Folder, 6=List).
	Type FlexInt `json:"type,omitempty"`
}
```

ViewParent identifies the hierarchy container owning a ClickUp [View].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Workspace, Space, Folder, or List identifier.
- `Type` (`FlexInt`) — tag ``json:"type,omitempty"``: Type is the hierarchy level code (7=Workspace, 4=Space, 5=Folder, 6=List).

#### `type ViewResponse` (struct)

```go
type ViewResponse struct {
	// View is the ClickUp View.
	View View `json:"view,omitzero"`
}
```

ViewResponse is the envelope returned by View get, create, and update
endpoints.

**Campos:**

- `View` (`View`) — tag ``json:"view,omitzero"``: View is the ClickUp View.

#### `type ViewSettings` (struct)

```go
type ViewSettings struct {
	// ShowTaskLocations reports whether task home locations are displayed.
	ShowTaskLocations bool `json:"show_task_locations,omitempty"`
	// ShowSubtasks controls subtask display mode (1=collapsed, 2=expanded, 3=separate).
	ShowSubtasks FlexInt `json:"show_subtasks,omitempty"`
	// ShowSubtaskParentNames reports whether parent names appear on subtasks.
	ShowSubtaskParentNames bool `json:"show_subtask_parent_names,omitempty"`
	// ShowClosedSubtasks reports whether closed subtasks are shown.
	ShowClosedSubtasks bool `json:"show_closed_subtasks,omitempty"`
	// ShowAssignees reports whether assignees are shown.
	ShowAssignees bool `json:"show_assignees,omitempty"`
	// ShowImages reports whether cover images are shown.
	ShowImages bool `json:"show_images,omitempty"`
	// CollapseEmptyColumns reports whether empty board columns are collapsed.
	CollapseEmptyColumns *bool `json:"collapse_empty_columns,omitempty"`
	// MeComments reports whether Me-mode comments are enabled.
	MeComments bool `json:"me_comments,omitempty"`
	// MeSubtasks reports whether Me-mode subtasks are enabled.
	MeSubtasks bool `json:"me_subtasks,omitempty"`
	// MeChecklists reports whether Me-mode checklists are enabled.
	MeChecklists bool `json:"me_checklists,omitempty"`
}
```

ViewSettings holds display settings for a ClickUp [View].

**Campos:**

- `ShowTaskLocations` (`bool`) — tag ``json:"show_task_locations,omitempty"``: ShowTaskLocations reports whether task home locations are displayed.
- `ShowSubtasks` (`FlexInt`) — tag ``json:"show_subtasks,omitempty"``: ShowSubtasks controls subtask display mode (1=collapsed, 2=expanded, 3=separate).
- `ShowSubtaskParentNames` (`bool`) — tag ``json:"show_subtask_parent_names,omitempty"``: ShowSubtaskParentNames reports whether parent names appear on subtasks.
- `ShowClosedSubtasks` (`bool`) — tag ``json:"show_closed_subtasks,omitempty"``: ShowClosedSubtasks reports whether closed subtasks are shown.
- `ShowAssignees` (`bool`) — tag ``json:"show_assignees,omitempty"``: ShowAssignees reports whether assignees are shown.
- `ShowImages` (`bool`) — tag ``json:"show_images,omitempty"``: ShowImages reports whether cover images are shown.
- `CollapseEmptyColumns` (`*bool`) — tag ``json:"collapse_empty_columns,omitempty"``: CollapseEmptyColumns reports whether empty board columns are collapsed.
- `MeComments` (`bool`) — tag ``json:"me_comments,omitempty"``: MeComments reports whether Me-mode comments are enabled.
- `MeSubtasks` (`bool`) — tag ``json:"me_subtasks,omitempty"``: MeSubtasks reports whether Me-mode subtasks are enabled.
- `MeChecklists` (`bool`) — tag ``json:"me_checklists,omitempty"``: MeChecklists reports whether Me-mode checklists are enabled.

#### `type ViewSortField` (struct)

```go
type ViewSortField struct {
	// Field is the field name to sort by.
	Field string `json:"field,omitempty"`
	// Dir is the sort direction (1 ascending, -1 descending).
	Dir FlexInt `json:"dir,omitempty"`
}
```

ViewSortField configures one sort rule in [ViewSorting].

**Campos:**

- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the field name to sort by.
- `Dir` (`FlexInt`) — tag ``json:"dir,omitempty"``: Dir is the sort direction (1 ascending, -1 descending).

#### `type ViewSorting` (struct)

```go
type ViewSorting struct {
	// Fields lists ordered sort rules.
	Fields []ViewSortField `json:"fields,omitempty"`
}
```

ViewSorting configures sorting rules in a ClickUp [View].

**Campos:**

- `Fields` (`[]ViewSortField`) — tag ``json:"fields,omitempty"``: Fields lists ordered sort rules.

#### `type ViewTeamSidebar` (struct)

```go
type ViewTeamSidebar struct {
	// Assignees lists assignee user IDs shown in the sidebar.
	Assignees []StringID `json:"assignees,omitempty"`
	// AssignedComments reports whether assigned comments are shown.
	AssignedComments bool `json:"assigned_comments,omitempty"`
	// UnassignedTasks reports whether unassigned tasks are shown.
	UnassignedTasks bool `json:"unassigned_tasks,omitempty"`
}
```

ViewTeamSidebar configures the assignees sidebar on a ClickUp [View].

**Campos:**

- `Assignees` (`[]StringID`) — tag ``json:"assignees,omitempty"``: Assignees lists assignee user IDs shown in the sidebar.
- `AssignedComments` (`bool`) — tag ``json:"assigned_comments,omitempty"``: AssignedComments reports whether assigned comments are shown.
- `UnassignedTasks` (`bool`) — tag ``json:"unassigned_tasks,omitempty"``: UnassignedTasks reports whether unassigned tasks are shown.

#### `type ViewWriteRequest` (struct)

```go
type ViewWriteRequest struct {
	// Name is the View name.
	Name string `json:"name,omitempty"`
	// Type is the View type (for example, "list", "board", "calendar", "gantt").
	Type string `json:"type,omitempty"`
	// Parent identifies the container owning the View (required on update).
	Parent *ViewParent `json:"parent,omitempty"`
	// Grouping configures task grouping.
	Grouping *ViewGrouping `json:"grouping,omitempty"`
	// Divide configures swimlanes.
	Divide *ViewDivide `json:"divide,omitempty"`
	// Sorting configures sort rules.
	Sorting *ViewSorting `json:"sorting,omitempty"`
	// Filters configures task filters.
	Filters *ViewFilters `json:"filters,omitempty"`
	// Columns configures visible columns.
	Columns *ViewColumns `json:"columns,omitempty"`
	// TeamSidebar configures the team sidebar.
	TeamSidebar *ViewTeamSidebar `json:"team_sidebar,omitempty"`
	// Settings holds view display settings.
	Settings *ViewSettings `json:"settings,omitempty"`
}
```

ViewWriteRequest is the request payload for creating or updating a ClickUp
[View].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the View name.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the View type (for example, "list", "board", "calendar", "gantt").
- `Parent` (`*ViewParent`) — tag ``json:"parent,omitempty"``: Parent identifies the container owning the View (required on update).
- `Grouping` (`*ViewGrouping`) — tag ``json:"grouping,omitempty"``: Grouping configures task grouping.
- `Divide` (`*ViewDivide`) — tag ``json:"divide,omitempty"``: Divide configures swimlanes.
- `Sorting` (`*ViewSorting`) — tag ``json:"sorting,omitempty"``: Sorting configures sort rules.
- `Filters` (`*ViewFilters`) — tag ``json:"filters,omitempty"``: Filters configures task filters.
- `Columns` (`*ViewColumns`) — tag ``json:"columns,omitempty"``: Columns configures visible columns.
- `TeamSidebar` (`*ViewTeamSidebar`) — tag ``json:"team_sidebar,omitempty"``: TeamSidebar configures the team sidebar.
- `Settings` (`*ViewSettings`) — tag ``json:"settings,omitempty"``: Settings holds view display settings.

#### `type ViewsListResponse` (struct)

```go
type ViewsListResponse struct {
	// Views lists custom views at the requested hierarchy level.
	Views []View `json:"views,omitempty"`
	// RequiredViews lists default required views (such as list, board, box, gantt)
	// when returned on List/Folder/Space view endpoints.
	RequiredViews *RequiredViews `json:"required_views,omitempty"`
}
```

ViewsListResponse is the envelope returned by View listing endpoints.

**Campos:**

- `Views` (`[]View`) — tag ``json:"views,omitempty"``: Views lists custom views at the requested hierarchy level.
- `RequiredViews` (`*RequiredViews`) — tag ``json:"required_views,omitempty"``: RequiredViews lists default required views (such as list, board, box, gantt)

#### `type ViewsService` (struct)

```go
type ViewsService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

ViewsService provides operations for ClickUp Views endpoints.

**Métodos:**

```go
func (s *ViewsService) AllTasks(ctx context.Context, viewID string, opts *ViewsTasksOptions) iter.Seq2[Task, error]
```

- **Parâmetros:** `ctx context.Context`, `viewID string`, `opts *ViewsTasksOptions`
- **Retornos:** `iter.Seq2[Task, error]`

AllTasks returns an [iter.Seq2] iterator over all tasks in viewID, walking
0-based pages until ClickUp reports last_page=true or an empty page.

```go
func (s *ViewsService) CreateFolderView(ctx context.Context, folderID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `req ViewWriteRequest`
- **Retornos:** `ViewResponse`, `*Response`, `error`

CreateFolderView calls POST /v2/folder/{folder_id}/view (Create Folder View).

```go
func (s *ViewsService) CreateListView(ctx context.Context, listID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`, `req ViewWriteRequest`
- **Retornos:** `ViewResponse`, `*Response`, `error`

CreateListView calls POST /v2/list/{list_id}/view (Create List View).

```go
func (s *ViewsService) CreateSpaceView(ctx context.Context, spaceID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`, `req ViewWriteRequest`
- **Retornos:** `ViewResponse`, `*Response`, `error`

CreateSpaceView calls POST /v2/space/{space_id}/view (Create Space View).

```go
func (s *ViewsService) CreateWorkspaceView(ctx context.Context, workspaceID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req ViewWriteRequest`
- **Retornos:** `ViewResponse`, `*Response`, `error`

CreateWorkspaceView calls POST /v2/team/{team_id}/view (Create Workspace (Everything level) View).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *ViewsService) Delete(ctx context.Context, viewID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `viewID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/view/{view_id} (Delete View).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *ViewsService) Get(ctx context.Context, viewID string) (ViewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `viewID string`
- **Retornos:** `ViewResponse`, `*Response`, `error`

Get calls GET /v2/view/{view_id} (Get View).

```go
func (s *ViewsService) ListFolderViews(ctx context.Context, folderID string) (ViewsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`
- **Retornos:** `ViewsListResponse`, `*Response`, `error`

ListFolderViews calls GET /v2/folder/{folder_id}/view (Get Folder Views).

```go
func (s *ViewsService) ListListViews(ctx context.Context, listID string) (ViewsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `listID string`
- **Retornos:** `ViewsListResponse`, `*Response`, `error`

ListListViews calls GET /v2/list/{list_id}/view (Get List Views).

```go
func (s *ViewsService) ListSpaceViews(ctx context.Context, spaceID string) (ViewsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `spaceID string`
- **Retornos:** `ViewsListResponse`, `*Response`, `error`

ListSpaceViews calls GET /v2/space/{space_id}/view (Get Space Views).

```go
func (s *ViewsService) ListWorkspaceViews(ctx context.Context, workspaceID string) (ViewsListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `ViewsListResponse`, `*Response`, `error`

ListWorkspaceViews calls GET /v2/team/{team_id}/view (Get Workspace (Everything level) Views).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *ViewsService) Tasks(ctx context.Context, viewID string, opts *ViewsTasksOptions) (TasksListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `viewID string`, `opts *ViewsTasksOptions`
- **Retornos:** `TasksListResponse`, `*Response`, `error`

Tasks calls GET /v2/view/{view_id}/task (Get View Tasks).

```go
func (s *ViewsService) Update(ctx context.Context, viewID string, req ViewWriteRequest) (ViewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `viewID string`, `req ViewWriteRequest`
- **Retornos:** `ViewResponse`, `*Response`, `error`

Update calls PUT /v2/view/{view_id} (Update View).

#### `type ViewsTasksOptions` (struct)

```go
type ViewsTasksOptions struct {
	// Page sets the page query parameter.
	Page *int64
}
```

ViewsTasksOptions holds optional query parameters for [ViewsService.Tasks].

**Campos:**

- `Page` (`*int64`): Page sets the page query parameter.

#### `type Webhook` (struct)

```go
type Webhook struct {
	// ID is the webhook identifier.
	ID StringID `json:"id,omitempty"`
	// UserID is the numeric ID of the user who created the webhook.
	UserID FlexInt `json:"userid,omitempty"`
	// TeamID is the Workspace identifier.
	TeamID StringID `json:"team_id,omitempty"`
	// Endpoint is the HTTPS URL receiving webhook POST deliveries.
	Endpoint string `json:"endpoint,omitempty"`
	// ClientID is the OAuth client identifier if created via OAuth.
	ClientID StringID `json:"client_id,omitempty"`
	// Events lists subscribed webhook event names (or "*").
	Events []string `json:"events,omitempty"`
	// TaskID restricts deliveries to a specific task, if set.
	TaskID StringID `json:"task_id,omitempty"`
	// ListID restricts deliveries to a specific list, if set.
	ListID StringID `json:"list_id,omitempty"`
	// FolderID restricts deliveries to a specific folder, if set.
	FolderID StringID `json:"folder_id,omitempty"`
	// SpaceID restricts deliveries to a specific space, if set.
	SpaceID StringID `json:"space_id,omitempty"`
	// Health reports the webhook delivery status and failure count.
	Health WebhookHealth `json:"health,omitzero"`
	// Secret is the HMAC-SHA256 signing secret wrapped in [Secret].
	Secret Secret `json:"secret,omitzero"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Webhook represents a ClickUp webhook subscription.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the webhook identifier.
- `UserID` (`FlexInt`) — tag ``json:"userid,omitempty"``: UserID is the numeric ID of the user who created the webhook.
- `TeamID` (`StringID`) — tag ``json:"team_id,omitempty"``: TeamID is the Workspace identifier.
- `Endpoint` (`string`) — tag ``json:"endpoint,omitempty"``: Endpoint is the HTTPS URL receiving webhook POST deliveries.
- `ClientID` (`StringID`) — tag ``json:"client_id,omitempty"``: ClientID is the OAuth client identifier if created via OAuth.
- `Events` (`[]string`) — tag ``json:"events,omitempty"``: Events lists subscribed webhook event names (or "*").
- `TaskID` (`StringID`) — tag ``json:"task_id,omitempty"``: TaskID restricts deliveries to a specific task, if set.
- `ListID` (`StringID`) — tag ``json:"list_id,omitempty"``: ListID restricts deliveries to a specific list, if set.
- `FolderID` (`StringID`) — tag ``json:"folder_id,omitempty"``: FolderID restricts deliveries to a specific folder, if set.
- `SpaceID` (`StringID`) — tag ``json:"space_id,omitempty"``: SpaceID restricts deliveries to a specific space, if set.
- `Health` (`WebhookHealth`) — tag ``json:"health,omitzero"``: Health reports the webhook delivery status and failure count.
- `Secret` (`Secret`) — tag ``json:"secret,omitzero"``: Secret is the HMAC-SHA256 signing secret wrapped in [Secret].
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Webhook) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Webhook, re-emitting any preserved Extra fields.

```go
func (v *Webhook) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Webhook, capturing unknown fields in Extra.

#### `type WebhookEvent` (struct)

```go
type WebhookEvent struct {
	// Event is the ClickUp webhook event name (for example, "taskUpdated").
	Event WebhookEventType `json:"event"`
	// WebhookID is the identifier of the webhook subscription that delivered
	// this event.
	WebhookID StringID `json:"webhook_id,omitempty"`
	// TaskID is the affected task identifier for task events, if present.
	TaskID StringID `json:"task_id,omitempty"`
	// ListID is the affected list identifier for list events, if present.
	ListID StringID `json:"list_id,omitempty"`
	// FolderID is the affected folder identifier for folder events, if present.
	FolderID StringID `json:"folder_id,omitempty"`
	// SpaceID is the affected space identifier for space events, if present.
	SpaceID StringID `json:"space_id,omitempty"`
	// GoalID is the affected goal identifier for goal events, if present.
	GoalID StringID `json:"goal_id,omitempty"`
	// KeyResultID is the affected key result identifier for key result events.
	KeyResultID StringID `json:"key_result_id,omitempty"`
	// HistoryItems lists the individual field changes included in the event.
	HistoryItems []WebhookHistoryItem `json:"history_items,omitempty"`
	// RawPayload preserves the exact verified JSON bytes delivered by ClickUp,
	// including fields from undocumented or future event types.
	RawPayload json.RawMessage `json:"-"`
}
```

WebhookEvent represents a verified webhook event delivered by ClickUp.
Unknown event types are preserved in Event, and the full original JSON body
is preserved in RawPayload.

**Campos:**

- `Event` (`WebhookEventType`) — tag ``json:"event"``: Event is the ClickUp webhook event name (for example, "taskUpdated").
- `WebhookID` (`StringID`) — tag ``json:"webhook_id,omitempty"``: WebhookID is the identifier of the webhook subscription that delivered
- `TaskID` (`StringID`) — tag ``json:"task_id,omitempty"``: TaskID is the affected task identifier for task events, if present.
- `ListID` (`StringID`) — tag ``json:"list_id,omitempty"``: ListID is the affected list identifier for list events, if present.
- `FolderID` (`StringID`) — tag ``json:"folder_id,omitempty"``: FolderID is the affected folder identifier for folder events, if present.
- `SpaceID` (`StringID`) — tag ``json:"space_id,omitempty"``: SpaceID is the affected space identifier for space events, if present.
- `GoalID` (`StringID`) — tag ``json:"goal_id,omitempty"``: GoalID is the affected goal identifier for goal events, if present.
- `KeyResultID` (`StringID`) — tag ``json:"key_result_id,omitempty"``: KeyResultID is the affected key result identifier for key result events.
- `HistoryItems` (`[]WebhookHistoryItem`) — tag ``json:"history_items,omitempty"``: HistoryItems lists the individual field changes included in the event.
- `RawPayload` (`json.RawMessage`) — tag ``json:"-"``: RawPayload preserves the exact verified JSON bytes delivered by ClickUp,

**Construtores:**

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhook verifies the webhook signature using [VerifyWebhook] and decodes
payload into a [WebhookEvent], preserving unknown event types and the raw
payload bytes.

```go
func ParseWebhookRequest(r *http.Request, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `r *http.Request`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhookRequest reads the bounded HTTP request body from r (up to
[DefaultMaxWebhookBytes] or [WithMaxWebhookBytes]), verifies X-Signature
against secret, and decodes the [WebhookEvent].

#### `type WebhookEventType` (named)

```go
type WebhookEventType string
```

WebhookEventType identifies a ClickUp webhook event type. Unknown event
types sent by ClickUp are preserved verbatim.

#### `type WebhookHealth` (struct)

```go
type WebhookHealth struct {
	// Status is the health state (for example, "active", "failing", "suspended").
	Status string `json:"status,omitempty"`
	// FailCount is the consecutive delivery failure count (suspended at 100).
	FailCount FlexInt `json:"fail_count,omitempty"`
}
```

WebhookHealth reports the delivery health status of a ClickUp [Webhook].

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the health state (for example, "active", "failing", "suspended").
- `FailCount` (`FlexInt`) — tag ``json:"fail_count,omitempty"``: FailCount is the consecutive delivery failure count (suspended at 100).

#### `type WebhookHistoryItem` (struct)

```go
type WebhookHistoryItem struct {
	// ID is the unique identifier of the history item.
	ID StringID `json:"id,omitempty"`
	// Type is the numeric history item type code.
	Type FlexInt `json:"type,omitempty"`
	// Date is the Unix epoch millisecond timestamp of the change.
	Date EpochMillis `json:"date,omitempty"`
	// Field is the name of the modified field.
	Field string `json:"field,omitempty"`
	// ParentID is the identifier of the parent object, if any.
	ParentID StringID `json:"parent_id,omitempty"`
	// Data holds additional event-specific metadata (free-form per webhook event
	// type; see https://developer.clickup.com/docs/webhooks).
	Data json.RawMessage `json:"data,omitempty"`
	// Source identifies the origin of the change, if provided.
	Source string `json:"source,omitempty"`
	// User is the user who triggered the change, if provided.
	User *User `json:"user,omitempty"`
	// Before holds the previous field value in raw JSON form (free-form per
	// modified field; see https://developer.clickup.com/docs/webhooks).
	Before json.RawMessage `json:"before,omitempty"`
	// After holds the new field value in raw JSON form (free-form per modified
	// field; see https://developer.clickup.com/docs/webhooks).
	After json.RawMessage `json:"after,omitempty"`
}
```

WebhookHistoryItem represents one change entry in a ClickUp webhook payload.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the unique identifier of the history item.
- `Type` (`FlexInt`) — tag ``json:"type,omitempty"``: Type is the numeric history item type code.
- `Date` (`EpochMillis`) — tag ``json:"date,omitempty"``: Date is the Unix epoch millisecond timestamp of the change.
- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the name of the modified field.
- `ParentID` (`StringID`) — tag ``json:"parent_id,omitempty"``: ParentID is the identifier of the parent object, if any.
- `Data` (`json.RawMessage`) — tag ``json:"data,omitempty"``: Data holds additional event-specific metadata (free-form per webhook event
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source identifies the origin of the change, if provided.
- `User` (`*User`) — tag ``json:"user,omitempty"``: User is the user who triggered the change, if provided.
- `Before` (`json.RawMessage`) — tag ``json:"before,omitempty"``: Before holds the previous field value in raw JSON form (free-form per
- `After` (`json.RawMessage`) — tag ``json:"after,omitempty"``: After holds the new field value in raw JSON form (free-form per modified

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures [VerifyWebhook], [ParseWebhook], and
[ParseWebhookRequest].

**Construtores:**

```go
func WithMaxWebhookBytes(n int64) WebhookOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `WebhookOption`

WithMaxWebhookBytes overrides the maximum webhook body size accepted during
verification and parsing (default [DefaultMaxWebhookBytes], 1 MiB). A
non-positive value keeps the default limit.

```go
func WithWebhookHeader(name string) WebhookOption
```

- **Parâmetros:** `name string`
- **Retornos:** `WebhookOption`

WithWebhookHeader overrides the HTTP header name inspected for the webhook
signature (default [DefaultWebhookHeader], "X-Signature").

#### `type WebhookResponse` (struct)

```go
type WebhookResponse struct {
	// ID is the created or updated webhook identifier.
	ID StringID `json:"id,omitempty"`
	// Webhook is the full webhook subscription (including Secret wrapped in [Secret]).
	Webhook Webhook `json:"webhook,omitzero"`
}
```

WebhookResponse is the envelope returned by [WebhooksService.Create] and
[WebhooksService.Update].

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the created or updated webhook identifier.
- `Webhook` (`Webhook`) — tag ``json:"webhook,omitzero"``: Webhook is the full webhook subscription (including Secret wrapped in [Secret]).

#### `type WebhooksCreateRequest` (struct)

```go
type WebhooksCreateRequest struct {
	// Endpoint is the endpoint field.
	Endpoint string `json:"endpoint,omitempty"`
	// Events: See [documentation](doc:webhooks#task-webhooks) for available event options. Use `*` to subscribe to all events.
	Events []string `json:"events,omitempty"`
	// SpaceID is the space_id field.
	SpaceID *int64 `json:"space_id,omitempty"`
	// FolderID is the folder_id field.
	FolderID *int64 `json:"folder_id,omitempty"`
	// ListID is the list_id field.
	ListID *int64 `json:"list_id,omitempty"`
	// TaskID is the task_id field.
	TaskID *StringID `json:"task_id,omitempty"`
}
```

WebhooksCreateRequest represents a ClickUp API Webhooks object.

**Campos:**

- `Endpoint` (`string`) — tag ``json:"endpoint,omitempty"``: Endpoint is the endpoint field.
- `Events` (`[]string`) — tag ``json:"events,omitempty"``: Events: See [documentation](doc:webhooks#task-webhooks) for available event options. Use `*` to subscribe to all events.
- `SpaceID` (`*int64`) — tag ``json:"space_id,omitempty"``: SpaceID is the space_id field.
- `FolderID` (`*int64`) — tag ``json:"folder_id,omitempty"``: FolderID is the folder_id field.
- `ListID` (`*int64`) — tag ``json:"list_id,omitempty"``: ListID is the list_id field.
- `TaskID` (`*StringID`) — tag ``json:"task_id,omitempty"``: TaskID is the task_id field.

#### `type WebhooksListResponse` (struct)

```go
type WebhooksListResponse struct {
	// Webhooks lists webhooks registered in the Workspace.
	Webhooks []Webhook `json:"webhooks,omitempty"`
}
```

WebhooksListResponse is the envelope returned by [WebhooksService.List].

**Campos:**

- `Webhooks` (`[]Webhook`) — tag ``json:"webhooks,omitempty"``: Webhooks lists webhooks registered in the Workspace.

#### `type WebhooksService` (struct)

```go
type WebhooksService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

WebhooksService provides operations for ClickUp Webhooks endpoints.

**Métodos:**

```go
func (s *WebhooksService) Create(ctx context.Context, workspaceID string, req WebhooksCreateRequest) (WebhookResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `req WebhooksCreateRequest`
- **Retornos:** `WebhookResponse`, `*Response`, `error`

Create calls POST /v2/team/{team_id}/webhook (Create Webhook).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *WebhooksService) Delete(ctx context.Context, webhookID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `webhookID string`
- **Retornos:** `*Response`, `error`

Delete calls DELETE /v2/webhook/{webhook_id} (Delete Webhook).
Warning: destructive operation that deletes or merges data; never retried automatically.

```go
func (s *WebhooksService) List(ctx context.Context, workspaceID string) (WebhooksListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `WebhooksListResponse`, `*Response`, `error`

List calls GET /v2/team/{team_id}/webhook (Get Webhooks).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *WebhooksService) Update(ctx context.Context, webhookID string, req WebhooksUpdateRequest) (WebhookResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `webhookID string`, `req WebhooksUpdateRequest`
- **Retornos:** `WebhookResponse`, `*Response`, `error`

Update calls PUT /v2/webhook/{webhook_id} (Update Webhook).

#### `type WebhooksUpdateRequest` (struct)

```go
type WebhooksUpdateRequest struct {
	// Endpoint is the endpoint field.
	Endpoint string `json:"endpoint,omitempty"`
	// Events is the events field.
	Events string `json:"events,omitempty"`
	// Status is the status field.
	Status string `json:"status,omitempty"`
}
```

WebhooksUpdateRequest represents a ClickUp API Webhooks object.

**Campos:**

- `Endpoint` (`string`) — tag ``json:"endpoint,omitempty"``: Endpoint is the endpoint field.
- `Events` (`string`) — tag ``json:"events,omitempty"``: Events is the events field.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the status field.

#### `type Workspace` (struct)

```go
type Workspace struct {
	// ID is the Workspace identifier.
	ID StringID `json:"id,omitempty"`
	// Name is the Workspace name.
	Name string `json:"name,omitempty"`
	// Color is the Workspace theme color.
	Color string `json:"color,omitempty"`
	// Avatar is the URL of the Workspace avatar image.
	Avatar string `json:"avatar,omitempty"`
	// Members lists members belonging to the Workspace.
	Members []Member `json:"members,omitempty"`
	// Roles lists custom roles available in the Workspace, when returned.
	Roles []CustomRole `json:"roles,omitempty"`
	// Extra preserves undocumented fields returned by ClickUp across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Workspace represents a ClickUp Workspace (called a "team" in ClickUp API v2).

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID is the Workspace identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the Workspace name.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the Workspace theme color.
- `Avatar` (`string`) — tag ``json:"avatar,omitempty"``: Avatar is the URL of the Workspace avatar image.
- `Members` (`[]Member`) — tag ``json:"members,omitempty"``: Members lists members belonging to the Workspace.
- `Roles` (`[]CustomRole`) — tag ``json:"roles,omitempty"``: Roles lists custom roles available in the Workspace, when returned.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves undocumented fields returned by ClickUp across round-trips.

**Métodos:**

```go
func (v Workspace) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Workspace, re-emitting any preserved Extra fields.

```go
func (v *Workspace) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Workspace, capturing unknown fields in Extra.

#### `type WorkspaceResponse` (struct)

```go
type WorkspaceResponse struct {
	// Team is the updated Workspace (called team in ClickUp API v2).
	Team Workspace `json:"team,omitzero"`
}
```

WorkspaceResponse is the envelope returned by workspace user/guest mutations.

**Campos:**

- `Team` (`Workspace`) — tag ``json:"team,omitzero"``: Team is the updated Workspace (called team in ClickUp API v2).

#### `type WorkspacesCustomRolesOptions` (struct)

```go
type WorkspacesCustomRolesOptions struct {
	// IncludeMembers sets the include_members query parameter.
	IncludeMembers *bool
}
```

WorkspacesCustomRolesOptions holds optional query parameters for [WorkspacesService.CustomRoles].

**Campos:**

- `IncludeMembers` (`*bool`): IncludeMembers sets the include_members query parameter.

#### `type WorkspacesCustomTaskTypesResponse` (struct)

```go
type WorkspacesCustomTaskTypesResponse struct {
	// CustomItems: Array of custom task types.
	CustomItems []WorkspacesCustomTaskTypesResponseCustomItem `json:"custom_items,omitempty"`
}
```

WorkspacesCustomTaskTypesResponse represents a ClickUp API Workspaces object.

**Campos:**

- `CustomItems` (`[]WorkspacesCustomTaskTypesResponseCustomItem`) — tag ``json:"custom_items,omitempty"``: CustomItems: Array of custom task types.

#### `type WorkspacesCustomTaskTypesResponseCustomItem` (struct)

```go
type WorkspacesCustomTaskTypesResponseCustomItem struct {
	// ID: Custom task type ID.
	ID StringID `json:"id,omitempty"`
	// Name: Custom task type name.
	Name string `json:"name,omitempty"`
	// NamePlural: Custom task type plural name.
	NamePlural string `json:"name_plural,omitempty"`
	// Description: Custom task type description.
	Description string `json:"description,omitempty"`
}
```

WorkspacesCustomTaskTypesResponseCustomItem represents a ClickUp API Workspaces object.

**Campos:**

- `ID` (`StringID`) — tag ``json:"id,omitempty"``: ID: Custom task type ID.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name: Custom task type name.
- `NamePlural` (`string`) — tag ``json:"name_plural,omitempty"``: NamePlural: Custom task type plural name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description: Custom task type description.

#### `type WorkspacesListResponse` (struct)

```go
type WorkspacesListResponse struct {
	// Teams lists authorized Workspaces (called teams in ClickUp API v2).
	Teams []Workspace `json:"teams,omitempty"`
}
```

WorkspacesListResponse is the envelope returned by [WorkspacesService.List].

**Campos:**

- `Teams` (`[]Workspace`) — tag ``json:"teams,omitempty"``: Teams lists authorized Workspaces (called teams in ClickUp API v2).

#### `type WorkspacesPlanResponse` (struct)

```go
type WorkspacesPlanResponse struct {
	// PlanName is the plan_name field.
	PlanName string `json:"plan_name,omitempty"`
	// PlanID is the plan_id field.
	PlanID StringID `json:"plan_id,omitempty"`
}
```

WorkspacesPlanResponse represents a ClickUp API Workspaces object.

**Campos:**

- `PlanName` (`string`) — tag ``json:"plan_name,omitempty"``: PlanName is the plan_name field.
- `PlanID` (`StringID`) — tag ``json:"plan_id,omitempty"``: PlanID is the plan_id field.

#### `type WorkspacesSeatsResponse` (struct)

```go
type WorkspacesSeatsResponse struct {
	// Members is the members field.
	Members WorkspacesSeatsResponseMembers `json:"members,omitzero"`
	// Guests is the guests field.
	Guests WorkspacesSeatsResponseGuests `json:"guests,omitzero"`
}
```

WorkspacesSeatsResponse represents a ClickUp API Workspaces object.

**Campos:**

- `Members` (`WorkspacesSeatsResponseMembers`) — tag ``json:"members,omitzero"``: Members is the members field.
- `Guests` (`WorkspacesSeatsResponseGuests`) — tag ``json:"guests,omitzero"``: Guests is the guests field.

#### `type WorkspacesSeatsResponseGuests` (struct)

```go
type WorkspacesSeatsResponseGuests struct {
	// FilledGuestSeats is the filled_guest_seats field.
	FilledGuestSeats FlexInt `json:"filled_guest_seats,omitempty"`
	// TotalGuestSeats is the total_guest_seats field.
	TotalGuestSeats StringID `json:"total_guest_seats,omitempty"`
	// EmptyGuestSeats is the empty_guest_seats field.
	EmptyGuestSeats StringID `json:"empty_guest_seats,omitempty"`
}
```

WorkspacesSeatsResponseGuests represents a ClickUp API Workspaces object.

**Campos:**

- `FilledGuestSeats` (`FlexInt`) — tag ``json:"filled_guest_seats,omitempty"``: FilledGuestSeats is the filled_guest_seats field.
- `TotalGuestSeats` (`StringID`) — tag ``json:"total_guest_seats,omitempty"``: TotalGuestSeats is the total_guest_seats field.
- `EmptyGuestSeats` (`StringID`) — tag ``json:"empty_guest_seats,omitempty"``: EmptyGuestSeats is the empty_guest_seats field.

#### `type WorkspacesSeatsResponseMembers` (struct)

```go
type WorkspacesSeatsResponseMembers struct {
	// FilledMembersSeats is the filled_members_seats field.
	FilledMembersSeats FlexInt `json:"filled_members_seats,omitempty"`
	// TotalMemberSeats is the total_member_seats field.
	TotalMemberSeats FlexInt `json:"total_member_seats,omitempty"`
	// EmptyMemberSeats is the empty_member_seats field.
	EmptyMemberSeats FlexInt `json:"empty_member_seats,omitempty"`
}
```

WorkspacesSeatsResponseMembers represents a ClickUp API Workspaces object.

**Campos:**

- `FilledMembersSeats` (`FlexInt`) — tag ``json:"filled_members_seats,omitempty"``: FilledMembersSeats is the filled_members_seats field.
- `TotalMemberSeats` (`FlexInt`) — tag ``json:"total_member_seats,omitempty"``: TotalMemberSeats is the total_member_seats field.
- `EmptyMemberSeats` (`FlexInt`) — tag ``json:"empty_member_seats,omitempty"``: EmptyMemberSeats is the empty_member_seats field.

#### `type WorkspacesService` (struct)

```go
type WorkspacesService struct {
	// client is the parent ClickUp API client.
	client *Client
}
```

WorkspacesService provides operations for ClickUp Workspaces (called teams in the ClickUp v2 API).

**Métodos:**

```go
func (s *WorkspacesService) CustomRoles(ctx context.Context, workspaceID string, opts *WorkspacesCustomRolesOptions) (CustomRolesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts *WorkspacesCustomRolesOptions`
- **Retornos:** `CustomRolesResponse`, `*Response`, `error`

CustomRoles calls GET /v2/team/{team_id}/customroles (Get Custom Roles).
ClickUp v2 refers to Workspaces as teams in the URL path.
Plan requirement: requires ClickUp Enterprise plan.

```go
func (s *WorkspacesService) CustomTaskTypes(ctx context.Context, workspaceID string) (WorkspacesCustomTaskTypesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `WorkspacesCustomTaskTypesResponse`, `*Response`, `error`

CustomTaskTypes calls GET /v2/team/{team_id}/custom_item (Get Custom Task Types).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *WorkspacesService) List(ctx context.Context) (WorkspacesListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `WorkspacesListResponse`, `*Response`, `error`

List calls GET /v2/team (Get Authorized Workspaces).

```go
func (s *WorkspacesService) Plan(ctx context.Context, workspaceID string) (WorkspacesPlanResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `WorkspacesPlanResponse`, `*Response`, `error`

Plan calls GET /v2/team/{team_id}/plan (Get Workspace Plan).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *WorkspacesService) Seats(ctx context.Context, workspaceID string) (WorkspacesSeatsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `WorkspacesSeatsResponse`, `*Response`, `error`

Seats calls GET /v2/team/{team_id}/seats (Get Workspace seats).
ClickUp v2 refers to Workspaces as teams in the URL path.

```go
func (s *WorkspacesService) SharedHierarchy(ctx context.Context, workspaceID string) (SharedHierarchyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `SharedHierarchyResponse`, `*Response`, `error`

SharedHierarchy calls GET /v2/team/{team_id}/shared (Shared Hierarchy).
ClickUp v2 refers to Workspaces as teams in the URL path.

## Pacote `clickuptest`

```go
import "github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
```

Package clickuptest provides an in-memory fake ClickUp API server and webhook
signing helpers for testing code that uses package [clickup] without network
access.

Create a [Server] with [NewServer] inside a test; it is closed automatically
via [testing.TB.Cleanup]. Obtain a configured [*clickup.Client] with
[Server.Client], inspect recorded HTTP calls with [Server.Requests], or
override individual routes with [Server.Handle].

### Constantes

- `DefaultOAuthToken` = `"oauth_test_default_token_123456"`: DefaultOAuthToken is the OAuth 2.0 Bearer token accepted by [NewServer] by
- `DefaultPersonalToken` = `"pk_test_default_token_123456"`: DefaultPersonalToken is the Personal API Token accepted by [NewServer] by

### Funções

```go
func SignWebhook(payload []byte, secret clickup.Secret) http.Header
```

- **Parâmetros:** `payload []byte`, `secret clickup.Secret`
- **Retornos:** `http.Header`

SignWebhook computes ClickUp's HMAC-SHA256 webhook signature header
(X-Signature as lowercase hexadecimal without any prefix) for payload using
secret. The returned [http.Header] can be passed directly to
[clickup.VerifyWebhook] or [clickup.ParseWebhook].

### Tipos

#### `type RecordedRequest` (struct)

```go
type RecordedRequest struct {
	// Method is the HTTP method (e.g. GET, POST).
	Method string
	// Path is the request URL path.
	Path string
	// RawQuery is the raw URL query string.
	RawQuery string
	// Header is a cloned copy of the incoming HTTP headers.
	Header http.Header
	// Body is a copy of the raw request body bytes.
	Body []byte
}
```

RecordedRequest captures an HTTP request received by [Server].

**Campos:**

- `Method` (`string`): Method is the HTTP method (e.g. GET, POST).
- `Path` (`string`): Path is the request URL path.
- `RawQuery` (`string`): RawQuery is the raw URL query string.
- `Header` (`http.Header`): Header is a cloned copy of the incoming HTTP headers.
- `Body` (`[]byte`): Body is a copy of the raw request body bytes.

#### `type Server` (struct)

```go
type Server struct {
	// PersonalToken is the expected Personal API Token (no Bearer prefix).
	PersonalToken string
	// OAuthToken is the expected OAuth 2.0 token (with Bearer prefix).
	OAuthToken string

	// srv is the underlying httptest.Server.
	srv *httptest.Server
	// mu guards overrides and requests.
	mu sync.Mutex
	// overrides maps "METHOD /exact/path" to custom test handlers.
	overrides map[string]http.HandlerFunc
	// requests records every HTTP request received by the server.
	requests []RecordedRequest
}
```

Server is a strict in-memory fake ClickUp API v2 and v3 server for tests.
It validates authentication headers, documented paths and HTTP methods, JSON
and multipart payloads, and rejects undocumented routes with 404/405.

**Campos:**

- `PersonalToken` (`string`): PersonalToken is the expected Personal API Token (no Bearer prefix).
- `OAuthToken` (`string`): OAuthToken is the expected OAuth 2.0 token (with Bearer prefix).

**Construtores:**

```go
func NewServer(tb testing.TB) *Server
```

- **Parâmetros:** `tb testing.TB`
- **Retornos:** `*Server`

NewServer starts a strict fake ClickUp API server registered for cleanup on
tb. It accepts [DefaultPersonalToken] (no Bearer) and [DefaultOAuthToken]
(with Bearer) by default.

**Métodos:**

```go
func (s *Server) Client(tb testing.TB, opts ...clickup.Option) *clickup.Client
```

- **Parâmetros:** `tb testing.TB`, `opts ...clickup.Option`
- **Retornos:** `*clickup.Client`

Client returns a [*clickup.Client] pointed at s, authenticated with
[Server.PersonalToken] and configured with [clickup.NoRetry] by default.
Additional opts override the defaults.

```go
func (s *Server) Handle(method, path string, h http.HandlerFunc)
```

- **Parâmetros:** `method string`, `path string`, `h http.HandlerFunc`

Handle registers a custom handler for exact method and path (for example,
"GET", "/api/v2/team"), overriding the default strict response.

```go
func (s *Server) Requests() []RecordedRequest
```

- **Retornos:** `[]RecordedRequest`

Requests returns a snapshot copy of all HTTP requests received by s.

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server (e.g. "http://127.0.0.1:xxxxx").

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/clickup/examples/basic"
```

Command basic demonstrates creating a ClickUp client from environment
variables and reading a Task with typed Name, Status, and List fields.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/clickup/examples/oauth2"
```

Command oauth2 demonstrates generating a ClickUp OAuth 2.0 authorization URL
with CSRF state and exchanging the authorization code for an access token.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/clickup/examples/webhook"
```

Command webhook demonstrates an HTTP handler verifying ClickUp X-Signature
webhook deliveries.

