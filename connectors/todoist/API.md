# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/todoist`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 5 pacote(s), 258 tipo(s), 53 função(ões), 383 método(s), 11 constante(s), 14 variável(is)

## Pacote `todoist`

```go
import "github.com/promovaweb/go-sdk/connectors/todoist"
```

Package todoist is a Go SDK for the Todoist API v1.

It implements the unified Todoist API v1 (REST API, the /api/v1/sync batch
and incremental sync endpoint, OAuth 2.0 with PKCE and rotating refresh
tokens, and webhook signature verification) using only the Go standard
library.

# Overview

Create a [Client] with [NewClient] and functional [Option] values, or load
defaults from environment variables with [NewClientFromEnv]:

	client, err := todoist.NewClient(
		todoist.WithToken(todoist.NewSecret(token)),
	)
	if err != nil {
		return err
	}
	page, _, err := client.Tasks.List(ctx, todoist.TaskListOptions{})

# Authentication

Todoist API v1 accepts Personal API Tokens and OAuth 2.0 access tokens in
the Authorization header as Bearer tokens. Configure authentication with
[WithToken], [WithAuth], or [WithOAuth2] backed by [RefreshTokenSource].
All credentials are wrapped in [Secret] so they are redacted in logs,
formatting, JSON encoding, and echoed API error payloads.

# Retries and Safety

Only read-only requests (GET, HEAD, OPTIONS) and Sync batches whose commands
all carry a stable client-generated UUID retry automatically on transient
errors (408, 429, 502, 503, 504, and transient network failures). All REST
writes (POST, PUT, PATCH, DELETE) never retry automatically and never follow
HTTP redirects. If a write receives a 2xx response whose body cannot be read
or decoded, the client returns an error matching [ErrWriteResponseUnreadable]
together with the [*Response] metadata so callers do not blindly repeat the
write.

# Errors

HTTP error responses are returned as [*APIError], which matches sentinel
errors such as [ErrBadRequest], [ErrUnauthorized], [ErrForbidden],
[ErrNotFound], [ErrConflict], [ErrUnprocessableEntity], [ErrRateLimited],
and [ErrServer] via [errors.Is]. Any echoed request credential of at least
six bytes is replaced with "[REDACTED]" across all error fields and bodies.

# Concurrency

A [Client], its service fields, and the [TokenSource] returned by
[RefreshTokenSource] are safe for concurrent use by multiple goroutines
after construction.

### Constantes

- `DefaultMaxWebhookBytes` (`int64`) = `1 << 20`: DefaultMaxWebhookBytes is the default maximum webhook request body size
- `DefaultWebhookHeader` = `"X-Todoist-Hmac-SHA256"`: DefaultWebhookHeader is the HTTP header carrying the base64-encoded
- `MaxSyncCommands` = `100`: MaxSyncCommands is the maximum number of commands accepted in a single
- `OAuthScopeBackupsRead` = `"backups:read"`: OAuthScopeBackupsRead allows listing account backups without interactive
- `OAuthScopeDataDelete` = `"data:delete"`: OAuthScopeDataDelete grants permission to delete tasks, labels, and
- `OAuthScopeDataRead` = `"data:read"`: OAuthScopeDataRead grants read-only access to tasks, projects, labels,
- `OAuthScopeDataReadWrite` = `"data:read_write"`: OAuthScopeDataReadWrite grants read and write access (includes task:add
- `OAuthScopeProjectDelete` = `"project:delete"`: OAuthScopeProjectDelete grants permission to delete projects.
- `OAuthScopeTaskAdd` = `"task:add"`: OAuthScopeTaskAdd allows creating tasks only (no read or edit access).
- `Version` = `"0.2.1"`: Version is the semantic version of the todoist module.
- `WebhookDeliveryIDHeader` = `"X-Todoist-Delivery-ID"`: WebhookDeliveryIDHeader is the HTTP header carrying a stable delivery

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidSignature`: ErrInvalidSignature is returned by [VerifyWebhook], [ParseWebhook], and
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrSyncPartialFailure`: ErrSyncPartialFailure is matched via [errors.Is] when POST /api/v1/sync
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrUnprocessableEntity`: ErrUnprocessableEntity matches HTTP 422 Unprocessable Entity responses.
- `ErrWebhookPayloadTooLarge`: ErrWebhookPayloadTooLarge is returned by [ReadAndParseWebhook] when the
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable is returned when a write or side-effecting

### Funções

```go
func AuthorizeURL(params AuthorizeParams) (string, error)
```

- **Parâmetros:** `params AuthorizeParams`
- **Retornos:** `string`, `error`

AuthorizeURL builds a validated Todoist OAuth 2.0 authorization URL with
state, optional PKCE S256 challenge, and the scope separator required by
params.AppType.

```go
func NewUUID() (string, error)
```

- **Retornos:** `string`, `error`

NewUUID generates a random RFC 4122 version 4 UUID string suitable for
Todoist Sync command uuids and temp_ids.

```go
func VerifyWebhook(payload []byte, header http.Header, clientSecret Secret, opts ...WebhookOption) error
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `clientSecret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhook validates the Todoist webhook signature in header
(X-Todoist-Hmac-SHA256 = base64(HMAC-SHA256(payload, clientSecret))) using
constant-time comparison. It returns [ErrInvalidSignature] on any failure.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body
	// (such as Todoist's numeric error_code or OAuth error code), if any.
	Code string
	// ErrorTag is the symbolic Todoist error tag (for example, "NOT_FOUND"), if
	// provided by the API.
	ErrorTag string
	// Message is the human-readable error message parsed from the response body,
	// if any.
	Message string
	// EventID is the Todoist error_extra.event_id correlation hash, if provided.
	EventID string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers,
	// if present.
	RequestID string
	// RetryAfter is the parsed wait duration from Retry-After header or
	// Todoist's error_extra.retry_after field, when provided by the server.
	RetryAfter time.Duration
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
	// Header is a cloned copy of the response headers with Set-Cookie removed.
	Header http.Header
	// Body holds up to 64 KiB of the redacted raw response body for inspection.
	Body []byte
}
```

APIError represents an HTTP error response returned by the Todoist API or
OAuth 2.0 token endpoint. Any active request credential of at least six bytes
echoed by the server is replaced with "[REDACTED]" across all text fields and
Body.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code parsed from the response body
- `ErrorTag` (`string`): ErrorTag is the symbolic Todoist error tag (for example, "NOT_FOUND"), if
- `Message` (`string`): Message is the human-readable error message parsed from the response body,
- `EventID` (`string`): EventID is the Todoist error_extra.event_id correlation hash, if provided.
- `Errors` (`[]ErrorItem`): Errors holds individual error items parsed from a multi-error response
- `RequestID` (`string`): RequestID is the server-assigned request identifier from response headers,
- `RetryAfter` (`time.Duration`): RetryAfter is the parsed wait duration from Retry-After header or
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from RateLimit-* response headers.
- `Header` (`http.Header`): Header is a cloned copy of the response headers with Set-Cookie removed.
- `Body` (`[]byte`): Body holds up to 64 KiB of the redacted raw response body for inspection.

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface. It formats status, tag/code, message
or item summaries, and request ID with bounded length and without exposing
raw credentials.

```go
func (e *APIError) HasCode(code string) bool
```

- **Parâmetros:** `code string`
- **Retornos:** `bool`

HasCode reports whether code matches [APIError.Code], [APIError.ErrorTag],
or the [ErrorItem.Code] of any entry in [APIError.Errors]. It returns false
when e is nil or code is empty.

```go
func (e *APIError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches the sentinel error corresponding to
[APIError.StatusCode].

#### `type ActionView` (struct)

```go
type ActionView struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Name is the permission action identifier.
	Name string `json:"name"`
}
```

ActionView describes a single permission action name.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Name` (`string`) — tag ``json:"name"``: Name is the permission action identifier.

**Métodos:**

```go
func (a ActionView) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a while preserving any unknown JSON fields.

```go
func (a *ActionView) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [ActionView] while preserving unknown fields.

#### `type ActivityEvent` (struct)

```go
type ActivityEvent struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the numeric event identifier, if present.
	ID *int64 `json:"id,omitempty"`
	// ObjectType is "project", "item", "note", or "section".
	ObjectType string `json:"object_type"`
	// ObjectID is the affected object's ID.
	ObjectID string `json:"object_id"`
	// EventType is the action name (for example, "added", "completed").
	EventType string `json:"event_type"`
	// EventDate is the RFC 3339 event timestamp.
	EventDate string `json:"event_date"`
	// ParentProjectID is the parent project ID, if applicable.
	ParentProjectID string `json:"parent_project_id,omitempty"`
	// ParentItemID is the parent task ID, if applicable.
	ParentItemID string `json:"parent_item_id,omitempty"`
	// InitiatorID is the user ID that triggered the event, if any.
	InitiatorID string `json:"initiator_id,omitempty"`
	// ExtraDataID is the extra data record ID, if any.
	ExtraDataID *int64 `json:"extra_data_id,omitempty"`
	// ExtraData holds event-specific extra JSON fields.
	ExtraData json.RawMessage `json:"extra_data,omitempty"`
}
```

ActivityEvent represents a single entry from the Todoist activity log
(ActivityEvents).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`*int64`) — tag ``json:"id,omitempty"``: ID is the numeric event identifier, if present.
- `ObjectType` (`string`) — tag ``json:"object_type"``: ObjectType is "project", "item", "note", or "section".
- `ObjectID` (`string`) — tag ``json:"object_id"``: ObjectID is the affected object's ID.
- `EventType` (`string`) — tag ``json:"event_type"``: EventType is the action name (for example, "added", "completed").
- `EventDate` (`string`) — tag ``json:"event_date"``: EventDate is the RFC 3339 event timestamp.
- `ParentProjectID` (`string`) — tag ``json:"parent_project_id,omitempty"``: ParentProjectID is the parent project ID, if applicable.
- `ParentItemID` (`string`) — tag ``json:"parent_item_id,omitempty"``: ParentItemID is the parent task ID, if applicable.
- `InitiatorID` (`string`) — tag ``json:"initiator_id,omitempty"``: InitiatorID is the user ID that triggered the event, if any.
- `ExtraDataID` (`*int64`) — tag ``json:"extra_data_id,omitempty"``: ExtraDataID is the extra data record ID, if any.
- `ExtraData` (`json.RawMessage`) — tag ``json:"extra_data,omitempty"``: ExtraData holds event-specific extra JSON fields.

**Métodos:**

```go
func (a ActivityEvent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a while preserving any unknown JSON fields.

```go
func (a *ActivityEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [ActivityEvent] while preserving unknown fields.

#### `type ActivityListOptions` (struct)

```go
type ActivityListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// ObjectType filters by object type ("project", "item", "note", "section",
	// or negated forms "!project", etc.).
	ObjectType string
	// ObjectID filters by affected object ID.
	ObjectID string
	// ParentProjectID filters by parent project ID.
	ParentProjectID string
	// ParentItemID filters by parent task ID.
	ParentItemID string
	// IncludeParentObject includes parent object events when true.
	IncludeParentObject *bool
	// IncludeChildObjects includes child object events when true.
	IncludeChildObjects *bool
	// InitiatorID filters by initiating user ID.
	InitiatorID string
	// InitiatorIDNull filters events with null initiator_id when true.
	InitiatorIDNull *bool
	// EventType filters by event type name.
	EventType string
	// EnsureLastState ensures last state metadata is included when true.
	EnsureLastState *bool
	// ObjectEventTypes filters by combined object:event types.
	ObjectEventTypes string
	// WorkspaceID filters by workspace ID (or "null" for personal events).
	WorkspaceID string
	// AnnotateNotes annotates note events when true.
	AnnotateNotes *bool
	// AnnotateParents annotates parent objects when true.
	AnnotateParents *bool
	// DateFrom is the inclusive start date/time filter.
	DateFrom string
	// DateTo is the inclusive end date/time filter.
	DateTo string
}
```

ActivityListOptions configures [ActivityService.List] and
[ActivityService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `ObjectType` (`string`): ObjectType filters by object type ("project", "item", "note", "section",
- `ObjectID` (`string`): ObjectID filters by affected object ID.
- `ParentProjectID` (`string`): ParentProjectID filters by parent project ID.
- `ParentItemID` (`string`): ParentItemID filters by parent task ID.
- `IncludeParentObject` (`*bool`): IncludeParentObject includes parent object events when true.
- `IncludeChildObjects` (`*bool`): IncludeChildObjects includes child object events when true.
- `InitiatorID` (`string`): InitiatorID filters by initiating user ID.
- `InitiatorIDNull` (`*bool`): InitiatorIDNull filters events with null initiator_id when true.
- `EventType` (`string`): EventType filters by event type name.
- `EnsureLastState` (`*bool`): EnsureLastState ensures last state metadata is included when true.
- `ObjectEventTypes` (`string`): ObjectEventTypes filters by combined object:event types.
- `WorkspaceID` (`string`): WorkspaceID filters by workspace ID (or "null" for personal events).
- `AnnotateNotes` (`*bool`): AnnotateNotes annotates note events when true.
- `AnnotateParents` (`*bool`): AnnotateParents annotates parent objects when true.
- `DateFrom` (`string`): DateFrom is the inclusive start date/time filter.
- `DateTo` (`string`): DateTo is the inclusive end date/time filter.

#### `type ActivityService` (struct)

```go
type ActivityService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

ActivityService provides access to Todoist API v1 activity logs
(GET /api/v1/activities).

**Métodos:**

```go
func (s *ActivityService) All(ctx context.Context, opts ActivityListOptions) iter.Seq2[ActivityEvent, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ActivityListOptions`
- **Retornos:** `iter.Seq2[ActivityEvent, error]`

All iterates over every activity event matching opts across all pages.

```go
func (s *ActivityService) List(ctx context.Context, opts ActivityListOptions) (Page[ActivityEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ActivityListOptions`
- **Retornos:** `Page[ActivityEvent]`, `*Response`, `error`

List returns a single page of activity log events (GET /api/v1/activities).

#### `type ActorType` (named)

```go
type ActorType string
```

ActorType identifies the kind of actor in a task or comment attribution entry.

#### `type AttributionCard` (struct)

```go
type AttributionCard struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the unique identifier of the actor or principal.
	ID string `json:"id"`
	// Type is the kind of actor ("user", "agent", or "integration").
	Type ActorType `json:"type"`
	// Name is the display name of the actor or principal, if available.
	Name string `json:"name,omitempty"`
	// AvatarURL is the avatar URL of the actor or principal, if available.
	AvatarURL string `json:"avatar_url,omitempty"`
}
```

AttributionCard identifies an actor or principal in an [AttributionEntry].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier of the actor or principal.
- `Type` (`ActorType`) — tag ``json:"type"``: Type is the kind of actor ("user", "agent", or "integration").
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the display name of the actor or principal, if available.
- `AvatarURL` (`string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL is the avatar URL of the actor or principal, if available.

**Métodos:**

```go
func (a AttributionCard) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a while preserving any unknown JSON fields.

```go
func (a *AttributionCard) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [AttributionCard] while preserving unknown fields.

#### `type AttributionEntry` (struct)

```go
type AttributionEntry struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Actor is the entity that performed the action.
	Actor AttributionCard `json:"actor"`
	// Principal is the user or account on whose behalf the action occurred.
	Principal AttributionCard `json:"principal"`
}
```

AttributionEntry pairs an actor with the principal on whose behalf the
action was performed.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Actor` (`AttributionCard`) — tag ``json:"actor"``: Actor is the entity that performed the action.
- `Principal` (`AttributionCard`) — tag ``json:"principal"``: Principal is the user or account on whose behalf the action occurred.

**Métodos:**

```go
func (a AttributionEntry) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a while preserving any unknown JSON fields.

```go
func (a *AttributionEntry) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [AttributionEntry] while preserving unknown fields.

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
func BearerAuth(token Secret) Authenticator
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Authenticator`

BearerAuth returns an [Authenticator] that sets the Authorization header to
"Bearer <token>".

```go
func TokenAuth(source TokenSource) Authenticator
```

- **Parâmetros:** `source TokenSource`
- **Retornos:** `Authenticator`

TokenAuth returns an [Authenticator] that fetches a bearer token from source
on each request attempt.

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

#### `type AuthorizationService` (struct)

```go
type AuthorizationService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

AuthorizationService provides access to all 3 Todoist API v1 REST token
management endpoints (POST /api/v1/revoke, DELETE /api/v1/access_tokens, and
POST /api/v1/access_tokens/migrate_personal_token).

**Métodos:**

```go
func (s *AuthorizationService) MigratePersonalToken(ctx context.Context, params MigratePersonalTokenRequest) (MigratePersonalTokenResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params MigratePersonalTokenRequest`
- **Retornos:** `MigratePersonalTokenResponse`, `*Response`, `error`

MigratePersonalToken exchanges a user's Personal API Token for an OAuth 2.0
access token (POST /api/v1/access_tokens/migrate_personal_token). Never
retries automatically.

```go
func (s *AuthorizationService) Revoke(ctx context.Context, params RevokeTokenRequest) (json.RawMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params RevokeTokenRequest`
- **Retornos:** `json.RawMessage`, `*Response`, `error`

Revoke revokes an OAuth 2.0 access or refresh token per RFC 7009
(POST /api/v1/revoke).

Destructive operation: revokes credentials and never retries automatically
after failure.

```go
func (s *AuthorizationService) RevokeAccessToken(ctx context.Context, params RevokeAccessTokenParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params RevokeAccessTokenParams`
- **Retornos:** `*Response`, `error`

RevokeAccessToken revokes an OAuth 2.0 access token using client credentials
(DELETE /api/v1/access_tokens).

Destructive operation: revokes credentials and never retries automatically
after failure.

#### `type AuthorizeParams` (struct)

```go
type AuthorizeParams struct {
	// AuthorizeURL overrides the authorization endpoint URL. Defaults to
	// "https://app.todoist.com/oauth/authorize" when empty.
	AuthorizeURL string
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string
	// Scopes is the non-empty list of requested Todoist scopes (required).
	Scopes []string
	// State is the opaque CSRF protection token (required).
	State string
	// RedirectURI is the optional OAuth redirect URI.
	RedirectURI string
	// AppType selects comma-separated ([OAuthAppConsole], default) or
	// space-separated ([OAuthAppDynamic]) scopes.
	AppType OAuthAppType
	// CodeChallenge is the optional PKCE S256 challenge.
	CodeChallenge string
	// AccessLevel optionally requests "full" or "read_only" access.
	AccessLevel OAuthAccessLevel
}
```

AuthorizeParams configures a Todoist OAuth 2.0 browser authorization URL
built by [AuthorizeURL].

**Campos:**

- `AuthorizeURL` (`string`): AuthorizeURL overrides the authorization endpoint URL. Defaults to
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier (required).
- `Scopes` (`[]string`): Scopes is the non-empty list of requested Todoist scopes (required).
- `State` (`string`): State is the opaque CSRF protection token (required).
- `RedirectURI` (`string`): RedirectURI is the optional OAuth redirect URI.
- `AppType` (`OAuthAppType`): AppType selects comma-separated ([OAuthAppConsole], default) or
- `CodeChallenge` (`string`): CodeChallenge is the optional PKCE S256 challenge.
- `AccessLevel` (`OAuthAccessLevel`): AccessLevel optionally requests "full" or "read_only" access.

#### `type Backup` (struct)

```go
type Backup struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Version is the backup timestamp version string.
	Version string `json:"version"`
	// URL is the backup file download URL.
	URL string `json:"url"`
}
```

Backup represents a downloadable Todoist account backup entry.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Version` (`string`) — tag ``json:"version"``: Version is the backup timestamp version string.
- `URL` (`string`) — tag ``json:"url"``: URL is the backup file download URL.

**Métodos:**

```go
func (b Backup) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes b while preserving any unknown JSON fields.

```go
func (b *Backup) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Backup] while preserving unknown JSON fields.

#### `type BackupListOptions` (struct)

```go
type BackupListOptions struct {
	// MFAToken is an optional MFA verification token wrapped in [Secret].
	MFAToken Secret
}
```

BackupListOptions configures [BackupsService.List].

**Campos:**

- `MFAToken` (`Secret`): MFAToken is an optional MFA verification token wrapped in [Secret].

#### `type BackupsService` (struct)

```go
type BackupsService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

BackupsService provides access to Todoist API v1 backup endpoints
(GET /api/v1/backups and GET /api/v1/backups/download).

**Métodos:**

```go
func (s *BackupsService) Download(ctx context.Context, file string, opts ...DownloadOptions) (*DownloadStream, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `file string`, `opts ...DownloadOptions`
- **Retornos:** `*DownloadStream`, `*Response`, `error`

Download streams a backup archive file (GET /api/v1/backups/download).
The returned [*DownloadStream] is bounded by [WithIdleTimeout] and optional
[DownloadOptions.MaxBytes]; callers must close it when finished.

```go
func (s *BackupsService) List(ctx context.Context, opts BackupListOptions) ([]Backup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts BackupListOptions`
- **Retornos:** `[]Backup`, `*Response`, `error`

List returns available account backups (GET /api/v1/backups).

#### `type BillingPortalURLResponse` (struct)

```go
type BillingPortalURLResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// BillingPortalURL is the Stripe billing portal redirect URL.
	BillingPortalURL string `json:"billing_portal_url"`
}
```

BillingPortalURLResponse is returned by
[BillingService.CancelPlanWithRedirectToStripe].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `BillingPortalURL` (`string`) — tag ``json:"billing_portal_url"``: BillingPortalURL is the Stripe billing portal redirect URL.

**Métodos:**

```go
func (r BillingPortalURLResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *BillingPortalURLResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [BillingPortalURLResponse] while preserving unknown fields.

#### `type BillingService` (struct)

```go
type BillingService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

BillingService provides access to all 7 Todoist API v1 payment and usage
billing endpoints.

**Métodos:**

```go
func (s *BillingService) CancelPlanWithRedirectToStripe(ctx context.Context, params CancelPlanRequest) (BillingPortalURLResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CancelPlanRequest`
- **Retornos:** `BillingPortalURLResponse`, `*Response`, `error`

CancelPlanWithRedirectToStripe initiates plan cancellation and returns a
Stripe billing portal URL
(POST /api/v1/payments/cancel_plan_with_redirect_to_stripe).

Billing operation: modifies an active paid subscription and never retries
automatically after failure.

```go
func (s *BillingService) GetSubscriptionInfo(ctx context.Context) (SubscriptionInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `SubscriptionInfo`, `*Response`, `error`

GetSubscriptionInfo retrieves the authenticated user's subscription details
(POST /api/v1/payments/get_subscription_info). Never retries automatically.

```go
func (s *BillingService) ReactivatePlan(ctx context.Context) (SubscriptionInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `SubscriptionInfo`, `*Response`, `error`

ReactivatePlan reactivates a canceled subscription plan
(POST /api/v1/payments/reactivate_plan).

Billing operation: resumes recurring charges and never retries automatically
after failure.

```go
func (s *BillingService) TopUp(ctx context.Context, params TopUpRequest) (TopUpResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params TopUpRequest`
- **Retornos:** `TopUpResponse`, `*Response`, `error`

TopUp starts a credit top-up checkout session
(POST /api/v1/usage_billing/top_up).

Billing operation: initiates a monetary charge and never retries
automatically after failure.

```go
func (s *BillingService) UsageHistory(ctx context.Context, opts UsageBillingHistoryOptions) (UsageBillingHistoryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts UsageBillingHistoryOptions`
- **Retornos:** `UsageBillingHistoryResponse`, `*Response`, `error`

UsageHistory returns a page of metered usage billing history
(GET /api/v1/usage_billing/history).

```go
func (s *BillingService) UsageState(ctx context.Context, opts UsageBillingStateOptions) (CreditStateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts UsageBillingStateOptions`
- **Retornos:** `CreditStateResponse`, `*Response`, `error`

UsageState returns the current metered credit balance and limits
(GET /api/v1/usage_billing/state).

```go
func (s *BillingService) UsageSummary(ctx context.Context, opts UsageSummaryOptions) (UsageSummaryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts UsageSummaryOptions`
- **Retornos:** `UsageSummaryResponse`, `*Response`, `error`

UsageSummary returns aggregated usage billing totals and optional group
breakdowns (GET /api/v1/usage_billing/usage_summary).

#### `type CalendarSettings` (struct)

```go
type CalendarSettings struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Color is the calendar color mode ("PRIORITY", "LABEL", or "PROJECT").
	Color string `json:"color,omitempty"`
	// Layout is the calendar layout ("WEEK" or "MONTH").
	Layout string `json:"layout,omitempty"`
	// VisibleDayCount is the number of visible days (1, 3, or 7).
	VisibleDayCount *int `json:"visible_day_count,omitempty"`
}
```

CalendarSettings describes default calendar view settings for an imported
project.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the calendar color mode ("PRIORITY", "LABEL", or "PROJECT").
- `Layout` (`string`) — tag ``json:"layout,omitempty"``: Layout is the calendar layout ("WEEK" or "MONTH").
- `VisibleDayCount` (`*int`) — tag ``json:"visible_day_count,omitempty"``: VisibleDayCount is the number of visible days (1, 3, or 7).

**Métodos:**

```go
func (c CalendarSettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *CalendarSettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [CalendarSettings] while preserving unknown fields.

#### `type CancelPlanRequest` (struct)

```go
type CancelPlanRequest struct {
	// ReasonFlag is an optional cancellation reason identifier.
	ReasonFlag string `json:"reason_flag,omitempty"`
	// ReasonText is an optional short cancellation reason.
	ReasonText string `json:"reason_text,omitempty"`
	// ReasonDescription is an optional detailed cancellation explanation.
	ReasonDescription string `json:"reason_description,omitempty"`
	// ReturnURL is the URL to redirect back to from Stripe.
	ReturnURL string `json:"return_url,omitempty"`
}
```

CancelPlanRequest is the request body for
[BillingService.CancelPlanWithRedirectToStripe].

**Campos:**

- `ReasonFlag` (`string`) — tag ``json:"reason_flag,omitempty"``: ReasonFlag is an optional cancellation reason identifier.
- `ReasonText` (`string`) — tag ``json:"reason_text,omitempty"``: ReasonText is an optional short cancellation reason.
- `ReasonDescription` (`string`) — tag ``json:"reason_description,omitempty"``: ReasonDescription is an optional detailed cancellation explanation.
- `ReturnURL` (`string`) — tag ``json:"return_url,omitempty"``: ReturnURL is the URL to redirect back to from Stripe.

#### `type CaptureUsage` (struct)

```go
type CaptureUsage struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// CurrentCount is the number of capture sessions used in the period.
	CurrentCount int `json:"current_count"`
	// Limit is the total capture session limit.
	Limit int `json:"limit"`
	// Remaining is the remaining capture sessions available.
	Remaining int `json:"remaining"`
	// ResetDate is the RFC 3339 date when usage resets.
	ResetDate string `json:"reset_date"`
}
```

CaptureUsage reports capture session quota usage for the current user.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `CurrentCount` (`int`) — tag ``json:"current_count"``: CurrentCount is the number of capture sessions used in the period.
- `Limit` (`int`) — tag ``json:"limit"``: Limit is the total capture session limit.
- `Remaining` (`int`) — tag ``json:"remaining"``: Remaining is the remaining capture sessions available.
- `ResetDate` (`string`) — tag ``json:"reset_date"``: ResetDate is the RFC 3339 date when usage resets.

**Métodos:**

```go
func (c CaptureUsage) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *CaptureUsage) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [CaptureUsage] while preserving unknown JSON fields.

#### `type Client` (struct)

```go
type Client struct {
	// Tasks provides all 12 Todoist API v1 task operations.
	Tasks *TasksService
	// Projects provides all 16 Todoist API v1 project operations.
	Projects *ProjectsService
	// Sections provides all 9 Todoist API v1 section operations.
	Sections *SectionsService
	// Labels provides all 9 Todoist API v1 label operations.
	Labels *LabelsService
	// Comments provides all 7 Todoist API v1 comment operations.
	Comments *CommentsService
	// Folders provides all 5 Todoist API v1 workspace folder operations.
	Folders *FoldersService
	// Reminders provides all 5 Todoist API v1 time-based reminder operations.
	Reminders *RemindersService
	// LocationReminders provides all 5 Todoist API v1 location reminder operations.
	LocationReminders *LocationRemindersService
	// Uploads provides Todoist API v1 file upload and deletion operations.
	Uploads *UploadsService
	// User provides Todoist API v1 user profile, productivity stats, and
	// notification setting operations.
	User *UserService
	// Authorization provides Todoist API v1 REST token revocation and personal
	// token migration operations.
	Authorization *AuthorizationService
	// Activity provides Todoist API v1 activity log operations.
	Activity *ActivityService
	// Backups provides Todoist API v1 account backup listing and streaming
	// download operations.
	Backups *BackupsService
	// Filters provides Todoist API v1 REST filter deletion (creating, listing,
	// and updating filters are performed through Sync).
	Filters *FiltersService
	// IDs provides Todoist API v1 legacy ID mapping translation.
	IDs *IDsService
	// Emails provides Todoist API v1 forwarding email operations.
	Emails *EmailsService
	// Workspaces provides all 19 Todoist API v1 workspace operations.
	Workspaces *WorkspacesService
	// Templates provides all 17 Todoist API v1 template operations.
	Templates *TemplatesService
	// Billing provides all 7 Todoist API v1 payment and usage billing operations.
	Billing *BillingService
	// Sync provides POST /api/v1/sync incremental reads and batched command writes.
	Sync *SyncService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context for JSON calls.
	timeout time.Duration
	// idleTimeout is the inactivity timeout for streaming uploads and downloads.
	idleTimeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures on safe requests.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any non-streaming response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}
```

Client is a safe-for-concurrent-use HTTP client for the Todoist API v1
(REST v1 and Sync v1).

**Campos:**

- `Tasks` (`*TasksService`): Tasks provides all 12 Todoist API v1 task operations.
- `Projects` (`*ProjectsService`): Projects provides all 16 Todoist API v1 project operations.
- `Sections` (`*SectionsService`): Sections provides all 9 Todoist API v1 section operations.
- `Labels` (`*LabelsService`): Labels provides all 9 Todoist API v1 label operations.
- `Comments` (`*CommentsService`): Comments provides all 7 Todoist API v1 comment operations.
- `Folders` (`*FoldersService`): Folders provides all 5 Todoist API v1 workspace folder operations.
- `Reminders` (`*RemindersService`): Reminders provides all 5 Todoist API v1 time-based reminder operations.
- `LocationReminders` (`*LocationRemindersService`): LocationReminders provides all 5 Todoist API v1 location reminder operations.
- `Uploads` (`*UploadsService`): Uploads provides Todoist API v1 file upload and deletion operations.
- `User` (`*UserService`): User provides Todoist API v1 user profile, productivity stats, and
- `Authorization` (`*AuthorizationService`): Authorization provides Todoist API v1 REST token revocation and personal
- `Activity` (`*ActivityService`): Activity provides Todoist API v1 activity log operations.
- `Backups` (`*BackupsService`): Backups provides Todoist API v1 account backup listing and streaming
- `Filters` (`*FiltersService`): Filters provides Todoist API v1 REST filter deletion (creating, listing,
- `IDs` (`*IDsService`): IDs provides Todoist API v1 legacy ID mapping translation.
- `Emails` (`*EmailsService`): Emails provides Todoist API v1 forwarding email operations.
- `Workspaces` (`*WorkspacesService`): Workspaces provides all 19 Todoist API v1 workspace operations.
- `Templates` (`*TemplatesService`): Templates provides all 17 Todoist API v1 template operations.
- `Billing` (`*BillingService`): Billing provides all 7 Todoist API v1 payment and usage billing operations.
- `Sync` (`*SyncService`): Sync provides POST /api/v1/sync incremental reads and batched command writes.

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

NewClientFromEnv constructs a [Client] configured from TODOIST_API_TOKEN,
TODOIST_BASE_URL, and TODOIST_TIMEOUT. Explicit [Option] values passed in
opts take precedence over environment variables. It returns
[ErrMissingCredentials] if no authentication is configured by either the
environment or opts.

#### `type Collaborator` (struct)

```go
type Collaborator struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the collaborator's user ID.
	ID string `json:"id"`
	// Name is the collaborator's display name.
	Name string `json:"name"`
	// Email is the collaborator's email address.
	Email string `json:"email"`
}
```

Collaborator represents a user collaborating on a shared project.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the collaborator's user ID.
- `Name` (`string`) — tag ``json:"name"``: Name is the collaborator's display name.
- `Email` (`string`) — tag ``json:"email"``: Email is the collaborator's email address.

**Métodos:**

```go
func (c Collaborator) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *Collaborator) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Collaborator] while preserving unknown fields.

#### `type CollaboratorListOptions` (struct)

```go
type CollaboratorListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// PublicKey is an optional public project sharing key.
	PublicKey string
}
```

CollaboratorListOptions configures [ProjectsService.ListCollaborators].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `PublicKey` (`string`): PublicKey is an optional public project sharing key.

#### `type CollaboratorState` (struct)

```go
type CollaboratorState struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the shared project ID.
	ProjectID string `json:"project_id,omitempty"`
	// UserID is the collaborator's user ID.
	UserID string `json:"user_id,omitempty"`
	// State is the membership state (for example, "active" or "invited").
	State string `json:"state,omitempty"`
	// IsDeleted reports whether the collaborator relationship is deleted.
	IsDeleted bool `json:"is_deleted,omitempty"`
}
```

CollaboratorState describes a collaborator's invitation or membership state
on a shared project returned by [ProjectsService.Join].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ProjectID` (`string`) — tag ``json:"project_id,omitempty"``: ProjectID is the shared project ID.
- `UserID` (`string`) — tag ``json:"user_id,omitempty"``: UserID is the collaborator's user ID.
- `State` (`string`) — tag ``json:"state,omitempty"``: State is the membership state (for example, "active" or "invited").
- `IsDeleted` (`bool`) — tag ``json:"is_deleted,omitempty"``: IsDeleted reports whether the collaborator relationship is deleted.

**Métodos:**

```go
func (c CollaboratorState) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *CollaboratorState) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [CollaboratorState] while preserving unknown fields.

#### `type Comment` (struct)

```go
type Comment struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 comment identifier.
	ID string `json:"id"`
	// ItemID is the associated task ID for task comments, if present.
	ItemID string `json:"item_id,omitempty"`
	// ProjectID is the associated project ID for project comments, if present.
	ProjectID string `json:"project_id,omitempty"`
	// Content is the Markdown comment text.
	Content string `json:"content,omitempty"`
	// PostedAt is the RFC 3339 creation timestamp.
	PostedAt string `json:"posted_at,omitempty"`
	// PostedUID is the user ID that posted the comment.
	PostedUID string `json:"posted_uid,omitempty"`
	// IsDeleted reports whether the comment has been deleted.
	IsDeleted bool `json:"is_deleted"`
	// FileAttachment holds attachment metadata when a file or link is attached.
	FileAttachment *CommentAttachment `json:"file_attachment,omitempty"`
	// Reactions maps emoji keys to slices of user IDs that reacted.
	Reactions map[string][]string `json:"reactions,omitempty"`
	// UIDsToNotify lists user IDs notified when the comment was posted.
	UIDsToNotify []string `json:"uids_to_notify,omitempty"`
	// Attribution maps event types to actor/principal attribution entries.
	Attribution map[string]AttributionEntry `json:"attribution,omitempty"`
}
```

Comment represents a task or project comment (NoteSyncView / ItemNoteSyncView
/ ProjectNoteSyncView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the opaque base32 comment identifier.
- `ItemID` (`string`) — tag ``json:"item_id,omitempty"``: ItemID is the associated task ID for task comments, if present.
- `ProjectID` (`string`) — tag ``json:"project_id,omitempty"``: ProjectID is the associated project ID for project comments, if present.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the Markdown comment text.
- `PostedAt` (`string`) — tag ``json:"posted_at,omitempty"``: PostedAt is the RFC 3339 creation timestamp.
- `PostedUID` (`string`) — tag ``json:"posted_uid,omitempty"``: PostedUID is the user ID that posted the comment.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the comment has been deleted.
- `FileAttachment` (`*CommentAttachment`) — tag ``json:"file_attachment,omitempty"``: FileAttachment holds attachment metadata when a file or link is attached.
- `Reactions` (`map[string][]string`) — tag ``json:"reactions,omitempty"``: Reactions maps emoji keys to slices of user IDs that reacted.
- `UIDsToNotify` (`[]string`) — tag ``json:"uids_to_notify,omitempty"``: UIDsToNotify lists user IDs notified when the comment was posted.
- `Attribution` (`map[string]AttributionEntry`) — tag ``json:"attribution,omitempty"``: Attribution maps event types to actor/principal attribution entries.

**Métodos:**

```go
func (c Comment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *Comment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Comment] while preserving unknown JSON fields.

#### `type CommentAttachment` (struct)

```go
type CommentAttachment struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// FileName is the attached file name.
	FileName string `json:"file_name,omitempty"`
	// FileSize is the file size in bytes.
	FileSize *int64 `json:"file_size,omitempty"`
	// FileType is the MIME type of the attached file.
	FileType string `json:"file_type,omitempty"`
	// FileURL is the URL of the uploaded file.
	FileURL string `json:"file_url,omitempty"`
	// ResourceType is the attachment type (for example, "file", "image", or "website").
	ResourceType string `json:"resource_type,omitempty"`
	// UploadState is "pending" or "completed", when present.
	UploadState string `json:"upload_state,omitempty"`
	// Image is the preview image URL, if applicable.
	Image string `json:"image,omitempty"`
	// ImageWidth is the preview image width in pixels, if applicable.
	ImageWidth *int `json:"image_width,omitempty"`
	// ImageHeight is the preview image height in pixels, if applicable.
	ImageHeight *int `json:"image_height,omitempty"`
	// Title is the link title for website attachments, if applicable.
	Title string `json:"title,omitempty"`
	// URL is the target URL for website attachments, if applicable.
	URL string `json:"url,omitempty"`
	// SiteName is the site name for website attachments, if applicable.
	SiteName string `json:"site_name,omitempty"`
}
```

CommentAttachment describes a file or link attachment on a [Comment] or
[CommentCreate] payload. Additional provider-specific metadata is preserved
in [ExtraFields.Extra].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `FileName` (`string`) — tag ``json:"file_name,omitempty"``: FileName is the attached file name.
- `FileSize` (`*int64`) — tag ``json:"file_size,omitempty"``: FileSize is the file size in bytes.
- `FileType` (`string`) — tag ``json:"file_type,omitempty"``: FileType is the MIME type of the attached file.
- `FileURL` (`string`) — tag ``json:"file_url,omitempty"``: FileURL is the URL of the uploaded file.
- `ResourceType` (`string`) — tag ``json:"resource_type,omitempty"``: ResourceType is the attachment type (for example, "file", "image", or "website").
- `UploadState` (`string`) — tag ``json:"upload_state,omitempty"``: UploadState is "pending" or "completed", when present.
- `Image` (`string`) — tag ``json:"image,omitempty"``: Image is the preview image URL, if applicable.
- `ImageWidth` (`*int`) — tag ``json:"image_width,omitempty"``: ImageWidth is the preview image width in pixels, if applicable.
- `ImageHeight` (`*int`) — tag ``json:"image_height,omitempty"``: ImageHeight is the preview image height in pixels, if applicable.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the link title for website attachments, if applicable.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the target URL for website attachments, if applicable.
- `SiteName` (`string`) — tag ``json:"site_name,omitempty"``: SiteName is the site name for website attachments, if applicable.

**Métodos:**

```go
func (a CommentAttachment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a while preserving any unknown JSON fields.

```go
func (a *CommentAttachment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [CommentAttachment] while preserving unknown fields.

#### `type CommentCreate` (struct)

```go
type CommentCreate struct {
	// Content is the comment text (required).
	Content string `json:"content"`
	// TaskID attaches the comment to a task.
	TaskID string `json:"task_id,omitempty"`
	// ProjectID attaches the comment to a project.
	ProjectID string `json:"project_id,omitempty"`
	// Attachment is an optional uploaded file or link attachment.
	Attachment *CommentAttachment `json:"attachment,omitempty"`
	// UIDsToNotify lists collaborator user IDs to notify about this comment.
	UIDsToNotify []int64 `json:"uids_to_notify,omitempty"`
}
```

CommentCreate is the request body for [CommentsService.Create].

**Campos:**

- `Content` (`string`) — tag ``json:"content"``: Content is the comment text (required).
- `TaskID` (`string`) — tag ``json:"task_id,omitempty"``: TaskID attaches the comment to a task.
- `ProjectID` (`string`) — tag ``json:"project_id,omitempty"``: ProjectID attaches the comment to a project.
- `Attachment` (`*CommentAttachment`) — tag ``json:"attachment,omitempty"``: Attachment is an optional uploaded file or link attachment.
- `UIDsToNotify` (`[]int64`) — tag ``json:"uids_to_notify,omitempty"``: UIDsToNotify lists collaborator user IDs to notify about this comment.

#### `type CommentListOptions` (struct)

```go
type CommentListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// ProjectID lists comments on a project.
	ProjectID string
	// TaskID lists comments on a task.
	TaskID string
	// PublicKey is an optional public sharing key.
	PublicKey string
}
```

CommentListOptions configures [CommentsService.List] and
[CommentsService.All]. Set either ProjectID or TaskID.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `ProjectID` (`string`): ProjectID lists comments on a project.
- `TaskID` (`string`): TaskID lists comments on a task.
- `PublicKey` (`string`): PublicKey is an optional public sharing key.

#### `type CommentReaction` (struct)

```go
type CommentReaction struct {
	// Reaction is the emoji reaction string (required).
	Reaction string `json:"reaction"`
}
```

CommentReaction is the request body for [CommentsService.AddReaction] and
[CommentsService.RemoveReaction].

**Campos:**

- `Reaction` (`string`) — tag ``json:"reaction"``: Reaction is the emoji reaction string (required).

#### `type CommentUpdate` (struct)

```go
type CommentUpdate struct {
	// Content is the updated comment text.
	Content Optional[string] `json:"content,omitzero"`
}
```

CommentUpdate is the request body for [CommentsService.Update].

**Campos:**

- `Content` (`Optional[string]`) — tag ``json:"content,omitzero"``: Content is the updated comment text.

#### `type CommentsService` (struct)

```go
type CommentsService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

CommentsService provides access to all 7 Todoist API v1 comment endpoints.

**Métodos:**

```go
func (s *CommentsService) AddReaction(ctx context.Context, commentID string, params CommentReaction) (Comment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `params CommentReaction`
- **Retornos:** `Comment`, `*Response`, `error`

AddReaction adds an emoji reaction to a comment
(POST /api/v1/comments/{comment_id}/reactions). Never retries automatically.

```go
func (s *CommentsService) All(ctx context.Context, opts CommentListOptions) iter.Seq2[Comment, error]
```

- **Parâmetros:** `ctx context.Context`, `opts CommentListOptions`
- **Retornos:** `iter.Seq2[Comment, error]`

All iterates over every comment matching opts across all pages.

```go
func (s *CommentsService) Create(ctx context.Context, params CommentCreate) (Comment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CommentCreate`
- **Retornos:** `Comment`, `*Response`, `error`

Create posts a new comment on a task or project (POST /api/v1/comments).

Notification warning: creating a comment may notify collaborators on shared
projects. This write operation never retries automatically after failure.

```go
func (s *CommentsService) Delete(ctx context.Context, commentID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a comment (DELETE /api/v1/comments/{comment_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *CommentsService) Get(ctx context.Context, commentID string) (Comment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`
- **Retornos:** `Comment`, `*Response`, `error`

Get retrieves a comment by ID (GET /api/v1/comments/{comment_id}).

```go
func (s *CommentsService) List(ctx context.Context, opts CommentListOptions) (Page[Comment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts CommentListOptions`
- **Retornos:** `Page[Comment]`, `*Response`, `error`

List returns a single page of comments for a task or project
(GET /api/v1/comments).

```go
func (s *CommentsService) RemoveReaction(ctx context.Context, commentID string, params CommentReaction) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `params CommentReaction`
- **Retornos:** `*Response`, `error`

RemoveReaction removes an emoji reaction from a comment
(POST /api/v1/comments/{comment_id}/reactions/remove). Never retries
automatically.

```go
func (s *CommentsService) Update(ctx context.Context, commentID string, params CommentUpdate) (*Comment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `commentID string`, `params CommentUpdate`
- **Retornos:** `*Comment`, `*Response`, `error`

Update modifies a comment (POST /api/v1/comments/{comment_id}). Todoist may
return null if no update was needed; in that case the returned pointer is
nil. Never retries automatically.

#### `type ContentCalendarSettings` (struct)

```go
type ContentCalendarSettings struct {
	// Color is "PRIORITY", "LABEL", or "PROJECT".
	Color string `json:"color,omitempty"`
	// Layout is "WEEK" or "MONTH".
	Layout string `json:"layout,omitempty"`
	// VisibleDayCount is 1, 3, or 7.
	VisibleDayCount *int `json:"visible_day_count,omitempty"`
}
```

ContentCalendarSettings configures calendar settings inside [TemplateContent].

**Campos:**

- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is "PRIORITY", "LABEL", or "PROJECT".
- `Layout` (`string`) — tag ``json:"layout,omitempty"``: Layout is "WEEK" or "MONTH".
- `VisibleDayCount` (`*int`) — tag ``json:"visible_day_count,omitempty"``: VisibleDayCount is 1, 3, or 7.

#### `type ContentDeadline` (struct)

```go
type ContentDeadline struct {
	// Date is the deadline date ("YYYY-MM-DD") for structured deadlines.
	Date string `json:"date,omitempty"`
	// String is the natural language deadline for raw deadlines.
	String string `json:"string,omitempty"`
	// Lang is the two-letter language code.
	Lang string `json:"lang,omitempty"`
}
```

ContentDeadline describes a deadline inside [ContentItem] (covers both
ContentDeadlineObject and ContentRawDeadline).

**Campos:**

- `Date` (`string`) — tag ``json:"date,omitempty"``: Date is the deadline date ("YYYY-MM-DD") for structured deadlines.
- `String` (`string`) — tag ``json:"string,omitempty"``: String is the natural language deadline for raw deadlines.
- `Lang` (`string`) — tag ``json:"lang,omitempty"``: Lang is the two-letter language code.

#### `type ContentDue` (struct)

```go
type ContentDue struct {
	// Date is the due date or date-time string for structured due dates.
	Date string `json:"date,omitempty"`
	// String is the natural language due string.
	String string `json:"string,omitempty"`
	// Lang is the two-letter language code.
	Lang string `json:"lang,omitempty"`
	// Time is the optional time string for raw due dates.
	Time string `json:"time,omitempty"`
	// Timezone is the IANA timezone name.
	Timezone string `json:"timezone,omitempty"`
	// DateType is "floating_date", "floating_datetime", or "fixed_datetime".
	DateType string `json:"date_type,omitempty"`
	// IsRecurring reports whether the due date recurs.
	IsRecurring bool `json:"is_recurring,omitempty"`
}
```

ContentDue describes a due date inside [ContentItem] (covers both
ContentDueObject and ContentRawDue).

**Campos:**

- `Date` (`string`) — tag ``json:"date,omitempty"``: Date is the due date or date-time string for structured due dates.
- `String` (`string`) — tag ``json:"string,omitempty"``: String is the natural language due string.
- `Lang` (`string`) — tag ``json:"lang,omitempty"``: Lang is the two-letter language code.
- `Time` (`string`) — tag ``json:"time,omitempty"``: Time is the optional time string for raw due dates.
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the IANA timezone name.
- `DateType` (`string`) — tag ``json:"date_type,omitempty"``: DateType is "floating_date", "floating_datetime", or "fixed_datetime".
- `IsRecurring` (`bool`) — tag ``json:"is_recurring,omitempty"``: IsRecurring reports whether the due date recurs.

#### `type ContentFileAttachment` (struct)

```go
type ContentFileAttachment struct {
	// FileName is the attached file name.
	FileName string `json:"file_name"`
	// FileSize is the file size in bytes.
	FileSize *int64 `json:"file_size,omitempty"`
	// FileType is the MIME type.
	FileType string `json:"file_type,omitempty"`
	// FileURL is the attachment URL.
	FileURL string `json:"file_url,omitempty"`
	// Image is the preview image URL.
	Image string `json:"image,omitempty"`
	// UploadState is the upload status string.
	UploadState string `json:"upload_state,omitempty"`
}
```

ContentFileAttachment describes a file attachment inside template notes.

**Campos:**

- `FileName` (`string`) — tag ``json:"file_name"``: FileName is the attached file name.
- `FileSize` (`*int64`) — tag ``json:"file_size,omitempty"``: FileSize is the file size in bytes.
- `FileType` (`string`) — tag ``json:"file_type,omitempty"``: FileType is the MIME type.
- `FileURL` (`string`) — tag ``json:"file_url,omitempty"``: FileURL is the attachment URL.
- `Image` (`string`) — tag ``json:"image,omitempty"``: Image is the preview image URL.
- `UploadState` (`string`) — tag ``json:"upload_state,omitempty"``: UploadState is the upload status string.

#### `type ContentItem` (struct)

```go
type ContentItem struct {
	// ID is the local template task identifier.
	ID string `json:"id"`
	// Content is the task title.
	Content string `json:"content,omitempty"`
	// Description is the task description.
	Description string `json:"description,omitempty"`
	// Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority Priority `json:"priority,omitempty"`
	// Labels lists label names attached to the task.
	Labels []string `json:"labels,omitempty"`
	// ParentID references a parent [ContentItem.ID].
	ParentID string `json:"parent_id,omitempty"`
	// SectionID references a [ContentSection.ID].
	SectionID string `json:"section_id,omitempty"`
	// AssignedByUID is the assigning user ID.
	AssignedByUID string `json:"assigned_by_uid,omitempty"`
	// ResponsibleUID is the assigned collaborator user ID.
	ResponsibleUID string `json:"responsible_uid,omitempty"`
	// Due holds the due date specification.
	Due *ContentDue `json:"due,omitempty"`
	// Deadline holds the deadline specification.
	Deadline *ContentDeadline `json:"deadline,omitempty"`
	// Duration holds the estimated task duration.
	Duration *Duration `json:"duration,omitempty"`
}
```

ContentItem describes a task inside [TemplateContent].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the local template task identifier.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the task title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the task description.
- `Priority` (`Priority`) — tag ``json:"priority,omitempty"``: Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
- `Labels` (`[]string`) — tag ``json:"labels,omitempty"``: Labels lists label names attached to the task.
- `ParentID` (`string`) — tag ``json:"parent_id,omitempty"``: ParentID references a parent [ContentItem.ID].
- `SectionID` (`string`) — tag ``json:"section_id,omitempty"``: SectionID references a [ContentSection.ID].
- `AssignedByUID` (`string`) — tag ``json:"assigned_by_uid,omitempty"``: AssignedByUID is the assigning user ID.
- `ResponsibleUID` (`string`) — tag ``json:"responsible_uid,omitempty"``: ResponsibleUID is the assigned collaborator user ID.
- `Due` (`*ContentDue`) — tag ``json:"due,omitempty"``: Due holds the due date specification.
- `Deadline` (`*ContentDeadline`) — tag ``json:"deadline,omitempty"``: Deadline holds the deadline specification.
- `Duration` (`*Duration`) — tag ``json:"duration,omitempty"``: Duration holds the estimated task duration.

#### `type ContentNote` (struct)

```go
type ContentNote struct {
	// ItemID references a [ContentItem.ID].
	ItemID string `json:"item_id"`
	// Content is the comment text.
	Content string `json:"content,omitempty"`
	// FileAttachment holds optional attachment metadata.
	FileAttachment *ContentFileAttachment `json:"file_attachment,omitempty"`
	// PostedAt is the creation timestamp.
	PostedAt string `json:"posted_at,omitempty"`
	// PostedUID is the author user ID.
	PostedUID string `json:"posted_uid,omitempty"`
}
```

ContentNote describes a task comment inside [TemplateContent].

**Campos:**

- `ItemID` (`string`) — tag ``json:"item_id"``: ItemID references a [ContentItem.ID].
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the comment text.
- `FileAttachment` (`*ContentFileAttachment`) — tag ``json:"file_attachment,omitempty"``: FileAttachment holds optional attachment metadata.
- `PostedAt` (`string`) — tag ``json:"posted_at,omitempty"``: PostedAt is the creation timestamp.
- `PostedUID` (`string`) — tag ``json:"posted_uid,omitempty"``: PostedUID is the author user ID.

#### `type ContentProject` (struct)

```go
type ContentProject struct {
	// Description is the project description.
	Description string `json:"description,omitempty"`
	// Icon is the optional project icon name.
	Icon string `json:"icon,omitempty"`
	// ViewStyle is "list", "board", "calendar", or "table".
	ViewStyle ProjectViewStyle `json:"view_style,omitempty"`
}
```

ContentProject describes project metadata inside [TemplateContent].

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the project description.
- `Icon` (`string`) — tag ``json:"icon,omitempty"``: Icon is the optional project icon name.
- `ViewStyle` (`ProjectViewStyle`) — tag ``json:"view_style,omitempty"``: ViewStyle is "list", "board", "calendar", or "table".

#### `type ContentProjectNote` (struct)

```go
type ContentProjectNote struct {
	// Content is the comment text.
	Content string `json:"content,omitempty"`
	// FileAttachment holds optional attachment metadata.
	FileAttachment *ContentFileAttachment `json:"file_attachment,omitempty"`
	// PostedAt is the creation timestamp.
	PostedAt string `json:"posted_at,omitempty"`
	// PostedUID is the author user ID.
	PostedUID string `json:"posted_uid,omitempty"`
}
```

ContentProjectNote describes a project-level comment inside [TemplateContent].

**Campos:**

- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the comment text.
- `FileAttachment` (`*ContentFileAttachment`) — tag ``json:"file_attachment,omitempty"``: FileAttachment holds optional attachment metadata.
- `PostedAt` (`string`) — tag ``json:"posted_at,omitempty"``: PostedAt is the creation timestamp.
- `PostedUID` (`string`) — tag ``json:"posted_uid,omitempty"``: PostedUID is the author user ID.

#### `type ContentProjectViewOptionsDefaults` (struct)

```go
type ContentProjectViewOptionsDefaults struct {
	// CalendarSettings holds the default calendar settings.
	CalendarSettings ContentCalendarSettings `json:"calendar_settings"`
}
```

ContentProjectViewOptionsDefaults holds default calendar settings for a
template project.

**Campos:**

- `CalendarSettings` (`ContentCalendarSettings`) — tag ``json:"calendar_settings"``: CalendarSettings holds the default calendar settings.

#### `type ContentSection` (struct)

```go
type ContentSection struct {
	// ID is the local template section identifier.
	ID string `json:"id"`
	// Name is the section name.
	Name string `json:"name"`
	// Description is the optional section description.
	Description string `json:"description,omitempty"`
}
```

ContentSection describes a section inside [TemplateContent].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the local template section identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the section name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional section description.

#### `type ContentfulLink` (struct)

```go
type ContentfulLink struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Title is the link text.
	Title string `json:"title"`
	// URL is the link target URL.
	URL string `json:"url"`
}
```

ContentfulLink describes a related resource link on a template.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Title` (`string`) — tag ``json:"title"``: Title is the link text.
- `URL` (`string`) — tag ``json:"url"``: URL is the link target URL.

**Métodos:**

```go
func (l ContentfulLink) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes l while preserving any unknown JSON fields.

```go
func (l *ContentfulLink) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ContentfulLink] while preserving unknown fields.

#### `type ContentfulSEO` (struct)

```go
type ContentfulSEO struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Title is the SEO page title.
	Title string `json:"title"`
	// Description is the optional SEO description.
	Description string `json:"description,omitempty"`
}
```

ContentfulSEO holds SEO title and description metadata for a template or
category.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Title` (`string`) — tag ``json:"title"``: Title is the SEO page title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional SEO description.

**Métodos:**

```go
func (s ContentfulSEO) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes s while preserving any unknown JSON fields.

```go
func (s *ContentfulSEO) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [ContentfulSEO] while preserving unknown JSON fields.

#### `type CreditStateResponse` (struct)

```go
type CreditStateResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Currency is the account's ISO currency code.
	Currency string `json:"currency"`
	// AvailableAmount is the available balance in microdollars, or nil.
	AvailableAmount *int64 `json:"available_amount,omitempty"`
	// AvailableUnits is the available usage units, or nil.
	AvailableUnits *int64 `json:"available_units,omitempty"`
	// SettledAmount is the settled balance in microdollars, or nil.
	SettledAmount *int64 `json:"settled_amount,omitempty"`
	// SettledUnits is the settled usage units, or nil.
	SettledUnits *int64 `json:"settled_units,omitempty"`
	// Depleted reports whether available balance is exhausted.
	Depleted bool `json:"depleted"`
	// LowBalance reports whether available balance is at or below threshold.
	LowBalance bool `json:"low_balance"`
	// IsSettledLowBalance reports whether settled balance is at or below threshold.
	IsSettledLowBalance bool `json:"is_settled_low_balance"`
	// MinTopUpAmount is the smallest allowed top-up in minor currency units.
	MinTopUpAmount int64 `json:"min_top_up_amount"`
	// TopUpPresets lists suggested top-up amounts in minor currency units.
	TopUpPresets []int64 `json:"top_up_presets"`
	// UsageAllowed reports whether metered usage is currently permitted.
	UsageAllowed bool `json:"usage_allowed"`
	// UsageBlockReason explains why usage is blocked, when UsageAllowed is false.
	UsageBlockReason string `json:"usage_block_reason,omitempty"`
}
```

CreditStateResponse is returned by [BillingService.UsageState]. Monetary
amounts are integer microdollars or minor currency units (no float64).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Currency` (`string`) — tag ``json:"currency"``: Currency is the account's ISO currency code.
- `AvailableAmount` (`*int64`) — tag ``json:"available_amount,omitempty"``: AvailableAmount is the available balance in microdollars, or nil.
- `AvailableUnits` (`*int64`) — tag ``json:"available_units,omitempty"``: AvailableUnits is the available usage units, or nil.
- `SettledAmount` (`*int64`) — tag ``json:"settled_amount,omitempty"``: SettledAmount is the settled balance in microdollars, or nil.
- `SettledUnits` (`*int64`) — tag ``json:"settled_units,omitempty"``: SettledUnits is the settled usage units, or nil.
- `Depleted` (`bool`) — tag ``json:"depleted"``: Depleted reports whether available balance is exhausted.
- `LowBalance` (`bool`) — tag ``json:"low_balance"``: LowBalance reports whether available balance is at or below threshold.
- `IsSettledLowBalance` (`bool`) — tag ``json:"is_settled_low_balance"``: IsSettledLowBalance reports whether settled balance is at or below threshold.
- `MinTopUpAmount` (`int64`) — tag ``json:"min_top_up_amount"``: MinTopUpAmount is the smallest allowed top-up in minor currency units.
- `TopUpPresets` (`[]int64`) — tag ``json:"top_up_presets"``: TopUpPresets lists suggested top-up amounts in minor currency units.
- `UsageAllowed` (`bool`) — tag ``json:"usage_allowed"``: UsageAllowed reports whether metered usage is currently permitted.
- `UsageBlockReason` (`string`) — tag ``json:"usage_block_reason,omitempty"``: UsageBlockReason explains why usage is blocked, when UsageAllowed is false.

**Métodos:**

```go
func (r CreditStateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *CreditStateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [CreditStateResponse] while preserving unknown fields.

#### `type DailyCompletionItem` (struct)

```go
type DailyCompletionItem struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Date is the date in "YYYY-MM-DD" format.
	Date string `json:"date"`
	// Items breaks down completed tasks by project.
	Items []ProjectCompletedItem `json:"items"`
	// TotalCompleted is the total tasks completed on Date.
	TotalCompleted int `json:"total_completed"`
}
```

DailyCompletionItem summarizes completed tasks on a single day.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Date` (`string`) — tag ``json:"date"``: Date is the date in "YYYY-MM-DD" format.
- `Items` (`[]ProjectCompletedItem`) — tag ``json:"items"``: Items breaks down completed tasks by project.
- `TotalCompleted` (`int`) — tag ``json:"total_completed"``: TotalCompleted is the total tasks completed on Date.

**Métodos:**

```go
func (d DailyCompletionItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d while preserving any unknown JSON fields.

```go
func (d *DailyCompletionItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [DailyCompletionItem] while preserving unknown fields.

#### `type Deadline` (struct)

```go
type Deadline struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Date is the deadline date in "YYYY-MM-DD" format.
	Date string `json:"date"`
	// Lang is the two-letter language code associated with the deadline.
	Lang string `json:"lang,omitempty"`
}
```

Deadline represents a fixed target date ("YYYY-MM-DD") separate from [Due].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Date` (`string`) — tag ``json:"date"``: Date is the deadline date in "YYYY-MM-DD" format.
- `Lang` (`string`) — tag ``json:"lang,omitempty"``: Lang is the two-letter language code associated with the deadline.

**Métodos:**

```go
func (d Deadline) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d while preserving any unknown JSON fields.

```go
func (d *Deadline) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Deadline] while preserving unknown JSON fields.

#### `type Decimal` (named)

```go
type Decimal string
```

Decimal holds an exact decimal numeric value as text without using float64,
suitable for monetary amounts such as plan prices.

**Métodos:**

```go
func (d Decimal) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d as a JSON number when it is a valid number literal, or
as a JSON string otherwise.

```go
func (d *Decimal) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON number, JSON string, or null into d.

#### `type DefaultCollaborators` (struct)

```go
type DefaultCollaborators struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// PredefinedGroupIDs lists default collaborator group IDs.
	PredefinedGroupIDs []string `json:"predefined_group_ids,omitempty"`
	// UserIDs lists default collaborator user IDs.
	UserIDs []int64 `json:"user_ids,omitempty"`
}
```

DefaultCollaborators lists default collaborator user and group IDs for a
workspace.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `PredefinedGroupIDs` (`[]string`) — tag ``json:"predefined_group_ids,omitempty"``: PredefinedGroupIDs lists default collaborator group IDs.
- `UserIDs` (`[]int64`) — tag ``json:"user_ids,omitempty"``: UserIDs lists default collaborator user IDs.

**Métodos:**

```go
func (d DefaultCollaborators) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d while preserving any unknown JSON fields.

```go
func (d *DefaultCollaborators) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [DefaultCollaborators] while preserving unknown fields.

#### `type DiscardedField` (struct)

```go
type DiscardedField struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Field is the name of the discarded field ("deadline" or "duration").
	Field string `json:"field"`
	// Reason explains why the field was discarded ("personal_plan_limit" or
	// "workspace_plan_limit").
	Reason string `json:"reason"`
}
```

DiscardedField describes a field omitted during template or CSV import due
to plan limitations.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Field` (`string`) — tag ``json:"field"``: Field is the name of the discarded field ("deadline" or "duration").
- `Reason` (`string`) — tag ``json:"reason"``: Reason explains why the field was discarded ("personal_plan_limit" or

**Métodos:**

```go
func (d DiscardedField) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d while preserving any unknown JSON fields.

```go
func (d *DiscardedField) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [DiscardedField] while preserving unknown fields.

#### `type DownloadOptions` (struct)

```go
type DownloadOptions struct {
	// MaxBytes caps the number of bytes accepted from the download stream. Zero
	// allows an unbounded stream bounded only by idle timeout and context
	// cancellation.
	MaxBytes int64
}
```

DownloadOptions configures per-call limits for streaming file downloads.

**Campos:**

- `MaxBytes` (`int64`): MaxBytes caps the number of bytes accepted from the download stream. Zero

#### `type DownloadStream` (struct)

```go
type DownloadStream struct {
	// body is the underlying HTTP response body.
	body io.ReadCloser
	// timer cancels the stream context when no bytes are read within
	// idleTimeout.
	timer *idleTimer
	// maxBytes caps total bytes read when positive.
	maxBytes int64
	// readBytes tracks total bytes returned to the caller so far.
	readBytes int64
	// closed guards idempotent Close.
	closed bool
}
```

DownloadStream wraps a streaming HTTP download response body with idle
timeout protection and optional per-call byte limit enforcement. Callers
must call Close when done reading.

**Métodos:**

```go
func (d *DownloadStream) Close() error
```

- **Retornos:** `error`

Close releases the underlying HTTP response body and stops the inactivity
timer.

```go
func (d *DownloadStream) Read(p []byte) (int, error)
```

- **Parâmetros:** `p []byte`
- **Retornos:** `int`, `error`

Read reads from the download stream, resetting the inactivity timer on every
non-zero read and enforcing [DownloadOptions.MaxBytes] when configured.

#### `type Due` (struct)

```go
type Due struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Date is the due date or date-time string in one of Todoist's three formats.
	Date string `json:"date"`
	// Timezone is the IANA timezone name for fixed-timezone due dates, or empty
	// for full-day and floating due dates.
	Timezone string `json:"timezone,omitempty"`
	// String is the human-readable due date representation (for example,
	// "every day at 9am").
	String string `json:"string,omitempty"`
	// Lang is the two-letter language code used to parse String.
	Lang string `json:"lang,omitempty"`
	// IsRecurring reports whether the task recurs on completion.
	IsRecurring bool `json:"is_recurring"`
}
```

Due represents a task due date in any of the three Todoist formats:
full-day ("YYYY-MM-DD"), floating date-time ("YYYY-MM-DDTHH:MM:SS"), or
fixed-timezone date-time ("YYYY-MM-DDTHH:MM:SSZ" with Timezone set).
The SDK preserves the exact string and timezone returned or supplied without
silently converting between formats.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Date` (`string`) — tag ``json:"date"``: Date is the due date or date-time string in one of Todoist's three formats.
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the IANA timezone name for fixed-timezone due dates, or empty
- `String` (`string`) — tag ``json:"string,omitempty"``: String is the human-readable due date representation (for example,
- `Lang` (`string`) — tag ``json:"lang,omitempty"``: Lang is the two-letter language code used to parse String.
- `IsRecurring` (`bool`) — tag ``json:"is_recurring"``: IsRecurring reports whether the task recurs on completion.

**Métodos:**

```go
func (d Due) Format() DueDateFormat
```

- **Retornos:** `DueDateFormat`

Format returns the [DueDateFormat] of d.Date without altering its value.

```go
func (d Due) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d while preserving any unknown JSON fields.

```go
func (d *Due) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Due] while preserving unknown JSON fields.

#### `type DueDateFormat` (named)

```go
type DueDateFormat string
```

DueDateFormat classifies which of the three Todoist due date formats a [Due]
value represents without converting between them.

#### `type Duration` (struct)

```go
type Duration struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Amount is the positive duration magnitude.
	Amount int `json:"amount"`
	// Unit is the duration unit ("minute" or "day").
	Unit DurationUnit `json:"unit"`
}
```

Duration represents the estimated duration of a task.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Amount` (`int`) — tag ``json:"amount"``: Amount is the positive duration magnitude.
- `Unit` (`DurationUnit`) — tag ``json:"unit"``: Unit is the duration unit ("minute" or "day").

**Métodos:**

```go
func (d Duration) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d while preserving any unknown JSON fields.

```go
func (d *Duration) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Duration] while preserving unknown JSON fields.

#### `type DurationUnit` (named)

```go
type DurationUnit string
```

DurationUnit represents the unit of a task [Duration].

#### `type EffectScope` (struct)

```go
type EffectScope struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Mode is the effect scope mode (typically "all").
	Mode string `json:"mode,omitempty"`
}
```

EffectScope describes the scope of a user status effect.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Mode` (`string`) — tag ``json:"mode,omitempty"``: Mode is the effect scope mode (typically "all").

**Métodos:**

```go
func (e EffectScope) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes e while preserving any unknown JSON fields.

```go
func (e *EffectScope) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [EffectScope] while preserving unknown fields.

#### `type EmailObjectType` (named)

```go
type EmailObjectType string
```

EmailObjectType identifies the target resource for email forwarding.

#### `type EmailRequest` (struct)

```go
type EmailRequest struct {
	// ObjType is "project", "project_comments", or "task" (required).
	ObjType EmailObjectType `json:"obj_type"`
	// ObjID is the target project or task ID (required).
	ObjID string `json:"obj_id"`
}
```

EmailRequest is the request body for [EmailsService.GetOrCreate].

**Campos:**

- `ObjType` (`EmailObjectType`) — tag ``json:"obj_type"``: ObjType is "project", "project_comments", or "task" (required).
- `ObjID` (`string`) — tag ``json:"obj_id"``: ObjID is the target project or task ID (required).

#### `type EmailResponse` (struct)

```go
type EmailResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Email is the forwarding email address.
	Email string `json:"email"`
}
```

EmailResponse is returned by [EmailsService.GetOrCreate].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Email` (`string`) — tag ``json:"email"``: Email is the forwarding email address.

**Métodos:**

```go
func (e EmailResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes e while preserving any unknown JSON fields.

```go
func (e *EmailResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [EmailResponse] while preserving unknown fields.

#### `type EmailsService` (struct)

```go
type EmailsService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

EmailsService provides access to Todoist API v1 forwarding email endpoints
(PUT /api/v1/emails and DELETE /api/v1/emails).

**Métodos:**

```go
func (s *EmailsService) Disable(ctx context.Context, objType EmailObjectType, objID string) (StatusOKResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objType EmailObjectType`, `objID string`
- **Retornos:** `StatusOKResponse`, `*Response`, `error`

Disable disables email forwarding for a project or task (DELETE /api/v1/emails).

Destructive operation: disables the forwarding address and never retries
automatically after failure.

```go
func (s *EmailsService) GetOrCreate(ctx context.Context, params EmailRequest) (EmailResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params EmailRequest`
- **Retornos:** `EmailResponse`, `*Response`, `error`

GetOrCreate retrieves or creates a forwarding email address for a project or
task (PUT /api/v1/emails). Never retries automatically.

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

#### `type ExchangeCodeParams` (struct)

```go
type ExchangeCodeParams struct {
	// TokenURL overrides the OAuth 2.0 token endpoint URL. Defaults to
	// "https://api.todoist.com/oauth/access_token" when empty.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret]. Required
	// unless AuthMethod is [OAuthClientAuthNone].
	ClientSecret Secret
	// AuthMethod selects how client credentials are sent. Defaults to
	// [OAuthClientAuthPost].
	AuthMethod OAuthClientAuthMethod
	// Code is the authorization code returned by Todoist (required).
	Code Secret
	// RedirectURI is the redirect URI used in the authorization request, if any.
	RedirectURI string
	// CodeVerifier is the PKCE verifier paired with the authorization challenge,
	// if PKCE was used.
	CodeVerifier Secret
	// HTTPClient is an optional HTTP client copied before use.
	HTTPClient *http.Client
	// Timeout caps the token exchange request. Defaults to 30 seconds.
	Timeout time.Duration
	// MaxResponseBytes caps the response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// Now supplies the current time for expiry calculation. Defaults to
	// [time.Now].
	Now func() time.Time
}
```

ExchangeCodeParams configures an OAuth 2.0 authorization_code exchange via
[ExchangeCode].

**Campos:**

- `TokenURL` (`string`): TokenURL overrides the OAuth 2.0 token endpoint URL. Defaults to
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier (required).
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret]. Required
- `AuthMethod` (`OAuthClientAuthMethod`): AuthMethod selects how client credentials are sent. Defaults to
- `Code` (`Secret`): Code is the authorization code returned by Todoist (required).
- `RedirectURI` (`string`): RedirectURI is the redirect URI used in the authorization request, if any.
- `CodeVerifier` (`Secret`): CodeVerifier is the PKCE verifier paired with the authorization challenge,
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client copied before use.
- `Timeout` (`time.Duration`): Timeout caps the token exchange request. Defaults to 30 seconds.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the response body size. Defaults to 1 MiB.
- `Now` (`func() time.Time`): Now supplies the current time for expiry calculation. Defaults to

#### `type ExposedCollaborator` (struct)

```go
type ExposedCollaborator struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the collaborator's user ID.
	ID string `json:"id"`
	// Email is the collaborator's email address.
	Email string `json:"email"`
	// FullName is the collaborator's display name.
	FullName string `json:"full_name"`
	// ImageID is the collaborator's avatar image ID, if any.
	ImageID string `json:"image_id,omitempty"`
	// Timezone is the collaborator's IANA timezone name.
	Timezone string `json:"timezone"`
	// IsAgent reports whether the collaborator is an agent account.
	IsAgent bool `json:"is_agent,omitempty"`
	// IsDeleted reports whether the collaborator account is deleted.
	IsDeleted bool `json:"is_deleted,omitempty"`
	// Status holds the collaborator's current status, if set.
	Status *UserStatus `json:"status,omitempty"`
}
```

ExposedCollaborator represents a detailed collaborator returned by
[ProjectsService.Join].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the collaborator's user ID.
- `Email` (`string`) — tag ``json:"email"``: Email is the collaborator's email address.
- `FullName` (`string`) — tag ``json:"full_name"``: FullName is the collaborator's display name.
- `ImageID` (`string`) — tag ``json:"image_id,omitempty"``: ImageID is the collaborator's avatar image ID, if any.
- `Timezone` (`string`) — tag ``json:"timezone"``: Timezone is the collaborator's IANA timezone name.
- `IsAgent` (`bool`) — tag ``json:"is_agent,omitempty"``: IsAgent reports whether the collaborator is an agent account.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted,omitempty"``: IsDeleted reports whether the collaborator account is deleted.
- `Status` (`*UserStatus`) — tag ``json:"status,omitempty"``: Status holds the collaborator's current status, if set.

**Métodos:**

```go
func (c ExposedCollaborator) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *ExposedCollaborator) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [ExposedCollaborator] while preserving unknown fields.

#### `type ExtraFields` (struct)

```go
type ExtraFields struct {
	// Extra holds unrecognized JSON object keys preserved on read and written
	// back when marshaling to JSON.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ExtraFields stores unrecognized JSON object keys decoded from an API
response in [ExtraFields.Extra] so that reading an object and marshaling it
back preserves unknown fields without data loss.

**Campos:**

- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra holds unrecognized JSON object keys preserved on read and written

#### `type FileURLResponse` (struct)

```go
type FileURLResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// FileName is the exported template file name.
	FileName string `json:"file_name"`
	// FileURL is the downloadable URL of the exported template.
	FileURL string `json:"file_url"`
}
```

FileURLResponse is returned by [TemplatesService.ExportURL].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `FileName` (`string`) — tag ``json:"file_name"``: FileName is the exported template file name.
- `FileURL` (`string`) — tag ``json:"file_url"``: FileURL is the downloadable URL of the exported template.

**Métodos:**

```go
func (r FileURLResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *FileURLResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [FileURLResponse] while preserving unknown fields.

#### `type FileUpload` (struct)

```go
type FileUpload struct {
	// FileName is the file name sent to Todoist (must not be empty or contain
	// control characters).
	FileName string
	// ContentType is the optional MIME media type (for example, "image/png" or
	// "text/csv"). Defaults to "application/octet-stream" when empty.
	ContentType string
	// Reader supplies the file bytes in a stream. Must not be nil.
	Reader io.Reader
}
```

FileUpload describes a file to be streamed to a Todoist upload or import
endpoint.

Reader ownership: the caller remains responsible for closing Reader if it
implements [io.Closer]. If the request context is canceled while a streaming
upload is blocked in Reader.Read, the SDK returns promptly without waiting
for Reader.Read to unblock; callers must not reuse Reader after cancellation.

**Campos:**

- `FileName` (`string`): FileName is the file name sent to Todoist (must not be empty or contain
- `ContentType` (`string`): ContentType is the optional MIME media type (for example, "image/png" or
- `Reader` (`io.Reader`): Reader supplies the file bytes in a stream. Must not be nil.

#### `type Filter` (struct)

```go
type Filter struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the filter identifier.
	ID string `json:"id"`
	// Name is the filter name.
	Name string `json:"name"`
	// Query is the Todoist filter query expression.
	Query string `json:"query"`
	// Color is the filter color identifier.
	Color string `json:"color"`
	// Description is the filter description.
	Description string `json:"description"`
	// ItemOrder is the filter order index.
	ItemOrder int `json:"item_order"`
	// OrderKey is the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// IsFavorite reports whether the filter is marked as a favorite.
	IsFavorite bool `json:"is_favorite"`
	// IsFrozen reports whether the filter is frozen due to plan limits.
	IsFrozen bool `json:"is_frozen"`
	// IsDeleted reports whether the filter has been deleted.
	IsDeleted bool `json:"is_deleted"`
}
```

Filter represents a Todoist filter returned by Sync or template responses
(FilterSyncView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the filter identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the filter name.
- `Query` (`string`) — tag ``json:"query"``: Query is the Todoist filter query expression.
- `Color` (`string`) — tag ``json:"color"``: Color is the filter color identifier.
- `Description` (`string`) — tag ``json:"description"``: Description is the filter description.
- `ItemOrder` (`int`) — tag ``json:"item_order"``: ItemOrder is the filter order index.
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey is the fractional indexing sort key.
- `IsFavorite` (`bool`) — tag ``json:"is_favorite"``: IsFavorite reports whether the filter is marked as a favorite.
- `IsFrozen` (`bool`) — tag ``json:"is_frozen"``: IsFrozen reports whether the filter is frozen due to plan limits.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the filter has been deleted.

**Métodos:**

```go
func (f Filter) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes f while preserving any unknown JSON fields.

```go
func (f *Filter) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Filter] while preserving unknown JSON fields.

#### `type FiltersService` (struct)

```go
type FiltersService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

FiltersService provides access to Todoist API v1 REST filter endpoints
(DELETE /api/v1/filters/{filter_id}). Creating, listing, and updating
filters are performed through [SyncService].

**Métodos:**

```go
func (s *FiltersService) Delete(ctx context.Context, filterID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `filterID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a filter (DELETE /api/v1/filters/{filter_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

#### `type FlexString` (named)

```go
type FlexString string
```

FlexString accepts either a JSON string, a JSON integer, or JSON null and
stores its canonical string representation. It is used for Todoist API
fields whose OpenAPI schema allows string or integer values (for example,
color identifiers or legacy numeric IDs).

**Métodos:**

```go
func (f FlexString) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes f as a JSON string.

```go
func (f *FlexString) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string, integer, or null into f.

#### `type Folder` (struct)

```go
type Folder struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the folder identifier.
	ID string `json:"id"`
	// Name is the folder name.
	Name string `json:"name"`
	// WorkspaceID is the parent workspace ID.
	WorkspaceID string `json:"workspace_id"`
	// ChildOrder is the sibling order returned by Sync and join views.
	ChildOrder int `json:"child_order,omitempty"`
	// DefaultOrder is the default order returned by Sync and join views.
	DefaultOrder int `json:"default_order,omitempty"`
	// DefaultOrderKey is the fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
	// IsDeleted reports whether the folder is deleted.
	IsDeleted bool `json:"is_deleted"`
}
```

Folder represents a workspace project folder (FolderOrderKeyRestView /
FolderSyncView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the folder identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the folder name.
- `WorkspaceID` (`string`) — tag ``json:"workspace_id"``: WorkspaceID is the parent workspace ID.
- `ChildOrder` (`int`) — tag ``json:"child_order,omitempty"``: ChildOrder is the sibling order returned by Sync and join views.
- `DefaultOrder` (`int`) — tag ``json:"default_order,omitempty"``: DefaultOrder is the default order returned by Sync and join views.
- `DefaultOrderKey` (`string`) — tag ``json:"default_order_key,omitempty"``: DefaultOrderKey is the fractional indexing sort key.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the folder is deleted.

**Métodos:**

```go
func (f Folder) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes f while preserving any unknown JSON fields.

```go
func (f *Folder) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Folder] while preserving unknown JSON fields.

#### `type FolderCreate` (struct)

```go
type FolderCreate struct {
	// Name is the folder name (required).
	Name string `json:"name"`
	// WorkspaceID is the target workspace ID (required).
	WorkspaceID int64 `json:"workspace_id"`
	// DefaultOrderKey is an optional fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
}
```

FolderCreate is the request body for [FoldersService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the folder name (required).
- `WorkspaceID` (`int64`) — tag ``json:"workspace_id"``: WorkspaceID is the target workspace ID (required).
- `DefaultOrderKey` (`string`) — tag ``json:"default_order_key,omitempty"``: DefaultOrderKey is an optional fractional indexing sort key.

#### `type FolderListOptions` (struct)

```go
type FolderListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// WorkspaceID is the workspace ID whose folders are listed (required).
	WorkspaceID int64
}
```

FolderListOptions configures [FoldersService.List] and [FoldersService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `WorkspaceID` (`int64`): WorkspaceID is the workspace ID whose folders are listed (required).

#### `type FolderUpdate` (struct)

```go
type FolderUpdate struct {
	// Name updates the folder name.
	Name Optional[string] `json:"name,omitzero"`
	// DefaultOrderKey updates the fractional indexing sort key.
	DefaultOrderKey Optional[string] `json:"default_order_key,omitzero"`
}
```

FolderUpdate is the request body for [FoldersService.Update].

**Campos:**

- `Name` (`Optional[string]`) — tag ``json:"name,omitzero"``: Name updates the folder name.
- `DefaultOrderKey` (`Optional[string]`) — tag ``json:"default_order_key,omitzero"``: DefaultOrderKey updates the fractional indexing sort key.

#### `type FoldersService` (struct)

```go
type FoldersService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

FoldersService provides access to all 5 Todoist API v1 workspace folder
endpoints.

**Métodos:**

```go
func (s *FoldersService) All(ctx context.Context, opts FolderListOptions) iter.Seq2[Folder, error]
```

- **Parâmetros:** `ctx context.Context`, `opts FolderListOptions`
- **Retornos:** `iter.Seq2[Folder, error]`

All iterates over every folder in a workspace across all pages.

```go
func (s *FoldersService) Create(ctx context.Context, params FolderCreate) (Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params FolderCreate`
- **Retornos:** `Folder`, `*Response`, `error`

Create creates a new workspace folder (POST /api/v1/folders). Never retries
automatically.

```go
func (s *FoldersService) Delete(ctx context.Context, folderID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a workspace folder
(DELETE /api/v1/folders/{folder_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *FoldersService) Get(ctx context.Context, folderID string) (Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`
- **Retornos:** `Folder`, `*Response`, `error`

Get retrieves a workspace folder by ID (GET /api/v1/folders/{folder_id}).

```go
func (s *FoldersService) List(ctx context.Context, opts FolderListOptions) (Page[Folder], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts FolderListOptions`
- **Retornos:** `Page[Folder]`, `*Response`, `error`

List returns a single page of folders in a workspace (GET /api/v1/folders).

```go
func (s *FoldersService) Update(ctx context.Context, folderID string, params FolderUpdate) (Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `folderID string`, `params FolderUpdate`
- **Retornos:** `Folder`, `*Response`, `error`

Update modifies a workspace folder (POST /api/v1/folders/{folder_id}). Never
retries automatically.

#### `type FormattedPrice` (struct)

```go
type FormattedPrice struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency"`
	// TaxBehavior describes tax inclusion ("exclusive", "inclusive", etc.).
	TaxBehavior string `json:"tax_behavior"`
	// UnitAmount is the price in the currency's smallest integer unit (cents).
	UnitAmount int64 `json:"unit_amount"`
}
```

FormattedPrice represents a single currency price in a [FormattedPriceListing].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Currency` (`string`) — tag ``json:"currency"``: Currency is the ISO 4217 currency code.
- `TaxBehavior` (`string`) — tag ``json:"tax_behavior"``: TaxBehavior describes tax inclusion ("exclusive", "inclusive", etc.).
- `UnitAmount` (`int64`) — tag ``json:"unit_amount"``: UnitAmount is the price in the currency's smallest integer unit (cents).

**Métodos:**

```go
func (p FormattedPrice) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *FormattedPrice) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [FormattedPrice] while preserving unknown fields.

#### `type FormattedPriceListing` (struct)

```go
type FormattedPriceListing struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// BillingCycle is "monthly" or "yearly".
	BillingCycle string `json:"billing_cycle"`
	// Prices lists currency prices for this billing cycle.
	Prices []FormattedPrice `json:"prices"`
}
```

FormattedPriceListing groups available prices by billing cycle.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `BillingCycle` (`string`) — tag ``json:"billing_cycle"``: BillingCycle is "monthly" or "yearly".
- `Prices` (`[]FormattedPrice`) — tag ``json:"prices"``: Prices lists currency prices for this billing cycle.

**Métodos:**

```go
func (p FormattedPriceListing) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *FormattedPriceListing) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [FormattedPriceListing] while preserving unknown fields.

#### `type GenerateDescriptionResponse` (struct)

```go
type GenerateDescriptionResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Description is the generated template description.
	Description string `json:"description"`
}
```

GenerateDescriptionResponse is returned by
[TemplatesService.GenerateDescription].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Description` (`string`) — tag ``json:"description"``: Description is the generated template description.

**Métodos:**

```go
func (r GenerateDescriptionResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *GenerateDescriptionResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [GenerateDescriptionResponse] while preserving unknown fields.

#### `type GettingStartedGuideProject` (struct)

```go
type GettingStartedGuideProject struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the onboarding project ID.
	ProjectID string `json:"project_id"`
	// OnboardingUseCase is the onboarding use case name.
	OnboardingUseCase string `json:"onboarding_use_case"`
	// Completed reports whether the guide project is completed.
	Completed bool `json:"completed"`
	// Closed reports whether the guide project was closed.
	Closed bool `json:"closed,omitempty"`
}
```

GettingStartedGuideProject describes an onboarding guide project on the user
profile.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the onboarding project ID.
- `OnboardingUseCase` (`string`) — tag ``json:"onboarding_use_case"``: OnboardingUseCase is the onboarding use case name.
- `Completed` (`bool`) — tag ``json:"completed"``: Completed reports whether the guide project is completed.
- `Closed` (`bool`) — tag ``json:"closed,omitempty"``: Closed reports whether the guide project was closed.

**Métodos:**

```go
func (g GettingStartedGuideProject) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes g while preserving any unknown JSON fields.

```go
func (g *GettingStartedGuideProject) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [GettingStartedGuideProject] while preserving unknown fields.

#### `type GoalsSettings` (struct)

```go
type GoalsSettings struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// User is the user identifier string.
	User string `json:"user"`
	// UserID is the user ID.
	UserID string `json:"user_id"`
	// DailyGoal is the daily task goal.
	DailyGoal int `json:"daily_goal"`
	// WeeklyGoal is the weekly task goal.
	WeeklyGoal int `json:"weekly_goal"`
	// IgnoreDays lists weekday numbers ignored for streaks.
	IgnoreDays []int `json:"ignore_days"`
	// KarmaDisabled is 1 when karma tracking is disabled.
	KarmaDisabled int `json:"karma_disabled"`
	// VacationMode is 1 when vacation mode is active.
	VacationMode int `json:"vacation_mode"`
	// CurrentDailyStreak is the active daily streak.
	CurrentDailyStreak StreakInfo `json:"current_daily_streak"`
	// CurrentWeeklyStreak is the active weekly streak.
	CurrentWeeklyStreak StreakInfo `json:"current_weekly_streak"`
	// LastDailyStreak is the previous daily streak.
	LastDailyStreak StreakInfo `json:"last_daily_streak"`
	// LastWeeklyStreak is the previous weekly streak.
	LastWeeklyStreak StreakInfo `json:"last_weekly_streak"`
	// MaxDailyStreak is the longest daily streak achieved.
	MaxDailyStreak StreakInfo `json:"max_daily_streak"`
	// MaxWeeklyStreak is the longest weekly streak achieved.
	MaxWeeklyStreak StreakInfo `json:"max_weekly_streak"`
}
```

GoalsSettings holds the user's karma goals and streak statistics.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `User` (`string`) — tag ``json:"user"``: User is the user identifier string.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the user ID.
- `DailyGoal` (`int`) — tag ``json:"daily_goal"``: DailyGoal is the daily task goal.
- `WeeklyGoal` (`int`) — tag ``json:"weekly_goal"``: WeeklyGoal is the weekly task goal.
- `IgnoreDays` (`[]int`) — tag ``json:"ignore_days"``: IgnoreDays lists weekday numbers ignored for streaks.
- `KarmaDisabled` (`int`) — tag ``json:"karma_disabled"``: KarmaDisabled is 1 when karma tracking is disabled.
- `VacationMode` (`int`) — tag ``json:"vacation_mode"``: VacationMode is 1 when vacation mode is active.
- `CurrentDailyStreak` (`StreakInfo`) — tag ``json:"current_daily_streak"``: CurrentDailyStreak is the active daily streak.
- `CurrentWeeklyStreak` (`StreakInfo`) — tag ``json:"current_weekly_streak"``: CurrentWeeklyStreak is the active weekly streak.
- `LastDailyStreak` (`StreakInfo`) — tag ``json:"last_daily_streak"``: LastDailyStreak is the previous daily streak.
- `LastWeeklyStreak` (`StreakInfo`) — tag ``json:"last_weekly_streak"``: LastWeeklyStreak is the previous weekly streak.
- `MaxDailyStreak` (`StreakInfo`) — tag ``json:"max_daily_streak"``: MaxDailyStreak is the longest daily streak achieved.
- `MaxWeeklyStreak` (`StreakInfo`) — tag ``json:"max_weekly_streak"``: MaxWeeklyStreak is the longest weekly streak achieved.

**Métodos:**

```go
func (g GoalsSettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes g while preserving any unknown JSON fields.

```go
func (g *GoalsSettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [GoalsSettings] while preserving unknown fields.

#### `type GraphPoint` (struct)

```go
type GraphPoint struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Date is the date string.
	Date string `json:"date"`
	// KarmaAvg is the average karma value on Date.
	KarmaAvg int `json:"karma_avg"`
}
```

GraphPoint is a single karma history data point.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Date` (`string`) — tag ``json:"date"``: Date is the date string.
- `KarmaAvg` (`int`) — tag ``json:"karma_avg"``: KarmaAvg is the average karma value on Date.

**Métodos:**

```go
func (g GraphPoint) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes g while preserving any unknown JSON fields.

```go
func (g *GraphPoint) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [GraphPoint] while preserving unknown fields.

#### `type IDMapping` (struct)

```go
type IDMapping struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// OldID is the legacy numeric ID string, if found.
	OldID string `json:"old_id,omitempty"`
	// NewID is the opaque API v1 base32 ID string, if found.
	NewID string `json:"new_id,omitempty"`
}
```

IDMapping pairs a legacy numeric ID with its opaque API v1 ID.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `OldID` (`string`) — tag ``json:"old_id,omitempty"``: OldID is the legacy numeric ID string, if found.
- `NewID` (`string`) — tag ``json:"new_id,omitempty"``: NewID is the opaque API v1 base32 ID string, if found.

**Métodos:**

```go
func (m IDMapping) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes m while preserving any unknown JSON fields.

```go
func (m *IDMapping) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [IDMapping] while preserving unknown JSON fields.

#### `type IDMappingObject` (named)

```go
type IDMappingObject string
```

IDMappingObject identifies the resource type for [IDsService.Mappings].

#### `type IDsService` (struct)

```go
type IDsService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

IDsService provides access to Todoist API v1 legacy ID mapping translation
(GET /api/v1/id_mappings/{obj_name}/{obj_ids}).

**Métodos:**

```go
func (s *IDsService) Mappings(ctx context.Context, objName IDMappingObject, objIDs []string) ([]IDMapping, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objName IDMappingObject`, `objIDs []string`
- **Retornos:** `[]IDMapping`, `*Response`, `error`

Mappings translates up to 100 legacy numeric IDs to opaque API v1 IDs
(GET /api/v1/id_mappings/{obj_name}/{obj_ids}).

#### `type ImportedProjectViewOptionsDefault` (struct)

```go
type ImportedProjectViewOptionsDefault struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the imported project ID.
	ProjectID string `json:"project_id"`
	// ViewMode is the default view mode ("LIST", "BOARD", "CALENDAR", "TABLE").
	ViewMode string `json:"view_mode"`
	// CalendarSettings holds optional calendar view settings.
	CalendarSettings *CalendarSettings `json:"calendar_settings,omitempty"`
}
```

ImportedProjectViewOptionsDefault describes default view options applied to
an imported project.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the imported project ID.
- `ViewMode` (`string`) — tag ``json:"view_mode"``: ViewMode is the default view mode ("LIST", "BOARD", "CALENDAR", "TABLE").
- `CalendarSettings` (`*CalendarSettings`) — tag ``json:"calendar_settings,omitempty"``: CalendarSettings holds optional calendar view settings.

**Métodos:**

```go
func (v ImportedProjectViewOptionsDefault) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes v while preserving any unknown JSON fields.

```go
func (v *ImportedProjectViewOptionsDefault) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [ImportedProjectViewOptionsDefault] while preserving unknown fields.

#### `type KarmaUpdateReasonEntry` (struct)

```go
type KarmaUpdateReasonEntry struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// NewKarma is the resulting karma score.
	NewKarma Decimal `json:"new_karma"`
	// PositiveKarma is the karma gained.
	PositiveKarma Decimal `json:"positive_karma"`
	// NegativeKarma is the karma lost.
	NegativeKarma Decimal `json:"negative_karma"`
	// PositiveKarmaReasons lists numeric positive karma reason codes.
	PositiveKarmaReasons []int `json:"positive_karma_reasons"`
	// NegativeKarmaReasons lists numeric negative karma reason codes.
	NegativeKarmaReasons []int `json:"negative_karma_reasons"`
	// Time is the timestamp of the karma update, if present.
	Time string `json:"time,omitempty"`
}
```

KarmaUpdateReasonEntry describes a karma change event and its reasons.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `NewKarma` (`Decimal`) — tag ``json:"new_karma"``: NewKarma is the resulting karma score.
- `PositiveKarma` (`Decimal`) — tag ``json:"positive_karma"``: PositiveKarma is the karma gained.
- `NegativeKarma` (`Decimal`) — tag ``json:"negative_karma"``: NegativeKarma is the karma lost.
- `PositiveKarmaReasons` (`[]int`) — tag ``json:"positive_karma_reasons"``: PositiveKarmaReasons lists numeric positive karma reason codes.
- `NegativeKarmaReasons` (`[]int`) — tag ``json:"negative_karma_reasons"``: NegativeKarmaReasons lists numeric negative karma reason codes.
- `Time` (`string`) — tag ``json:"time,omitempty"``: Time is the timestamp of the karma update, if present.

**Métodos:**

```go
func (k KarmaUpdateReasonEntry) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes k while preserving any unknown JSON fields.

```go
func (k *KarmaUpdateReasonEntry) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [KarmaUpdateReasonEntry] while preserving unknown fields.

#### `type Label` (struct)

```go
type Label struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the label identifier.
	ID string `json:"id"`
	// Name is the label name.
	Name string `json:"name"`
	// Color is the label color identifier.
	Color string `json:"color"`
	// OrderKey is the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// ItemOrder is the integer label order returned by Sync and template views.
	ItemOrder int `json:"item_order,omitempty"`
	// IsFavorite reports whether the label is marked as a favorite.
	IsFavorite bool `json:"is_favorite"`
	// IsDeleted reports whether the label has been deleted (Sync/template views).
	IsDeleted bool `json:"is_deleted,omitempty"`
}
```

Label represents a personal Todoist label returned by API v1 endpoints.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the label identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the label name.
- `Color` (`string`) — tag ``json:"color"``: Color is the label color identifier.
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey is the fractional indexing sort key.
- `ItemOrder` (`int`) — tag ``json:"item_order,omitempty"``: ItemOrder is the integer label order returned by Sync and template views.
- `IsFavorite` (`bool`) — tag ``json:"is_favorite"``: IsFavorite reports whether the label is marked as a favorite.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted,omitempty"``: IsDeleted reports whether the label has been deleted (Sync/template views).

**Métodos:**

```go
func (l Label) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes l while preserving any unknown JSON fields.

```go
func (l *Label) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Label] while preserving unknown JSON fields.

#### `type LabelCreate` (struct)

```go
type LabelCreate struct {
	// Name is the label name (required).
	Name string `json:"name"`
	// Color is the optional color name or numeric color ID.
	Color FlexString `json:"color,omitempty"`
	// OrderKey is the optional fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// IsFavorite marks the label as a favorite when true.
	IsFavorite *bool `json:"is_favorite,omitempty"`
}
```

LabelCreate is the request body for [LabelsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the label name (required).
- `Color` (`FlexString`) — tag ``json:"color,omitempty"``: Color is the optional color name or numeric color ID.
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey is the optional fractional indexing sort key.
- `IsFavorite` (`*bool`) — tag ``json:"is_favorite,omitempty"``: IsFavorite marks the label as a favorite when true.

#### `type LabelSearchOptions` (struct)

```go
type LabelSearchOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Query is the search query string (required).
	Query string
}
```

LabelSearchOptions configures [LabelsService.Search].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `Query` (`string`): Query is the search query string (required).

#### `type LabelUpdate` (struct)

```go
type LabelUpdate struct {
	// Name updates the label name.
	Name Optional[string] `json:"name,omitzero"`
	// Color updates the label color.
	Color Optional[FlexString] `json:"color,omitzero"`
	// OrderKey updates the fractional indexing sort key.
	OrderKey Optional[string] `json:"order_key,omitzero"`
	// IsFavorite updates whether the label is a favorite.
	IsFavorite Optional[bool] `json:"is_favorite,omitzero"`
}
```

LabelUpdate is the request body for [LabelsService.Update].

**Campos:**

- `Name` (`Optional[string]`) — tag ``json:"name,omitzero"``: Name updates the label name.
- `Color` (`Optional[FlexString]`) — tag ``json:"color,omitzero"``: Color updates the label color.
- `OrderKey` (`Optional[string]`) — tag ``json:"order_key,omitzero"``: OrderKey updates the fractional indexing sort key.
- `IsFavorite` (`Optional[bool]`) — tag ``json:"is_favorite,omitzero"``: IsFavorite updates whether the label is a favorite.

#### `type LabelsService` (struct)

```go
type LabelsService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

LabelsService provides access to all 9 Todoist API v1 label endpoints.

**Métodos:**

```go
func (s *LabelsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Label, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Label, error]`

All iterates over every personal label across all pages.

```go
func (s *LabelsService) Create(ctx context.Context, params LabelCreate) (Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LabelCreate`
- **Retornos:** `Label`, `*Response`, `error`

Create creates a new personal label (POST /api/v1/labels). Never retries
automatically.

```go
func (s *LabelsService) Delete(ctx context.Context, labelID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `labelID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a personal label
(DELETE /api/v1/labels/{label_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *LabelsService) Get(ctx context.Context, labelID string) (Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `labelID string`
- **Retornos:** `Label`, `*Response`, `error`

Get retrieves a personal label by ID (GET /api/v1/labels/{label_id}).

```go
func (s *LabelsService) List(ctx context.Context, opts ListOptions) (Page[Label], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Label]`, `*Response`, `error`

List returns a single page of personal labels (GET /api/v1/labels).

```go
func (s *LabelsService) ListShared(ctx context.Context, opts SharedLabelListOptions) (Page[string], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SharedLabelListOptions`
- **Retornos:** `Page[string]`, `*Response`, `error`

ListShared returns a page of shared label names (GET /api/v1/labels/shared).

```go
func (s *LabelsService) RemoveShared(ctx context.Context, params SharedLabelRemove) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params SharedLabelRemove`
- **Retornos:** `*Response`, `error`

RemoveShared removes a shared label from all active tasks
(POST /api/v1/labels/shared/remove).

Destructive operation: removes the label across tasks and never retries
automatically after failure.

```go
func (s *LabelsService) RenameShared(ctx context.Context, params SharedLabelRename) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params SharedLabelRename`
- **Retornos:** `*Response`, `error`

RenameShared renames all occurrences of a shared label
(POST /api/v1/labels/shared/rename). Never retries automatically.

```go
func (s *LabelsService) Search(ctx context.Context, opts LabelSearchOptions) (Page[Label], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts LabelSearchOptions`
- **Retornos:** `Page[Label]`, `*Response`, `error`

Search searches personal labels by name (GET /api/v1/labels/search).

```go
func (s *LabelsService) Update(ctx context.Context, labelID string, params LabelUpdate) (Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `labelID string`, `params LabelUpdate`
- **Retornos:** `Label`, `*Response`, `error`

Update modifies a personal label (POST /api/v1/labels/{label_id}). Never
retries automatically.

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// Limit is the maximum number of items requested per page (1..200). Zero
	// uses the server default (50).
	Limit int
	// Cursor is the opaque pagination cursor from a previous [Page.NextCursor].
	Cursor string
}
```

ListOptions configures cursor pagination for Todoist API v1 list endpoints.
The API defaults to 50 items per page and accepts up to 200.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of items requested per page (1..200). Zero
- `Cursor` (`string`): Cursor is the opaque pagination cursor from a previous [Page.NextCursor].

#### `type LocationReminder` (struct)

```go
type LocationReminder struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 reminder identifier.
	ID string `json:"id"`
	// ItemID is the task ID associated with the reminder.
	ItemID string `json:"item_id"`
	// ProjectID is the project ID containing the task.
	ProjectID string `json:"project_id"`
	// NotifyUID is the user ID that receives the reminder.
	NotifyUID string `json:"notify_uid"`
	// Type is always "location".
	Type string `json:"type"`
	// Name is the human-readable location name.
	Name string `json:"name"`
	// LocLat is the latitude string.
	LocLat string `json:"loc_lat"`
	// LocLong is the longitude string.
	LocLong string `json:"loc_long"`
	// LocTrigger is "on_enter" or "on_leave".
	LocTrigger LocationTrigger `json:"loc_trigger"`
	// Radius is the geofence radius in meters.
	Radius int `json:"radius"`
	// IsDeleted reports whether the reminder has been deleted.
	IsDeleted bool `json:"is_deleted"`
}
```

LocationReminder represents a geofenced Todoist location reminder
(NotificationLocationSyncView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the opaque base32 reminder identifier.
- `ItemID` (`string`) — tag ``json:"item_id"``: ItemID is the task ID associated with the reminder.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the project ID containing the task.
- `NotifyUID` (`string`) — tag ``json:"notify_uid"``: NotifyUID is the user ID that receives the reminder.
- `Type` (`string`) — tag ``json:"type"``: Type is always "location".
- `Name` (`string`) — tag ``json:"name"``: Name is the human-readable location name.
- `LocLat` (`string`) — tag ``json:"loc_lat"``: LocLat is the latitude string.
- `LocLong` (`string`) — tag ``json:"loc_long"``: LocLong is the longitude string.
- `LocTrigger` (`LocationTrigger`) — tag ``json:"loc_trigger"``: LocTrigger is "on_enter" or "on_leave".
- `Radius` (`int`) — tag ``json:"radius"``: Radius is the geofence radius in meters.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the reminder has been deleted.

**Métodos:**

```go
func (r LocationReminder) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *LocationReminder) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [LocationReminder] while preserving unknown fields.

#### `type LocationReminderCreate` (struct)

```go
type LocationReminderCreate struct {
	// TaskID is the target task ID (required).
	TaskID string `json:"task_id"`
	// Name is the location name (required).
	Name string `json:"name"`
	// LocLat is the latitude string (required).
	LocLat string `json:"loc_lat"`
	// LocLong is the longitude string (required).
	LocLong string `json:"loc_long"`
	// LocTrigger is "on_enter" or "on_leave" (required).
	LocTrigger LocationTrigger `json:"loc_trigger"`
	// Radius is the optional geofence radius in meters.
	Radius *int `json:"radius,omitempty"`
	// NotifyUID overrides the user ID to notify.
	NotifyUID string `json:"notify_uid,omitempty"`
}
```

LocationReminderCreate is the request body for
[LocationRemindersService.Create].

**Campos:**

- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID is the target task ID (required).
- `Name` (`string`) — tag ``json:"name"``: Name is the location name (required).
- `LocLat` (`string`) — tag ``json:"loc_lat"``: LocLat is the latitude string (required).
- `LocLong` (`string`) — tag ``json:"loc_long"``: LocLong is the longitude string (required).
- `LocTrigger` (`LocationTrigger`) — tag ``json:"loc_trigger"``: LocTrigger is "on_enter" or "on_leave" (required).
- `Radius` (`*int`) — tag ``json:"radius,omitempty"``: Radius is the optional geofence radius in meters.
- `NotifyUID` (`string`) — tag ``json:"notify_uid,omitempty"``: NotifyUID overrides the user ID to notify.

#### `type LocationReminderUpdate` (struct)

```go
type LocationReminderUpdate struct {
	// Name updates the location name.
	Name Optional[string] `json:"name,omitzero"`
	// LocLat updates the latitude string.
	LocLat Optional[string] `json:"loc_lat,omitzero"`
	// LocLong updates the longitude string.
	LocLong Optional[string] `json:"loc_long,omitzero"`
	// LocTrigger updates the trigger ("on_enter" or "on_leave").
	LocTrigger Optional[LocationTrigger] `json:"loc_trigger,omitzero"`
	// Radius updates the geofence radius in meters.
	Radius Optional[int] `json:"radius,omitzero"`
	// NotifyUID updates the notified user ID.
	NotifyUID Optional[string] `json:"notify_uid,omitzero"`
}
```

LocationReminderUpdate is the request body for
[LocationRemindersService.Update].

**Campos:**

- `Name` (`Optional[string]`) — tag ``json:"name,omitzero"``: Name updates the location name.
- `LocLat` (`Optional[string]`) — tag ``json:"loc_lat,omitzero"``: LocLat updates the latitude string.
- `LocLong` (`Optional[string]`) — tag ``json:"loc_long,omitzero"``: LocLong updates the longitude string.
- `LocTrigger` (`Optional[LocationTrigger]`) — tag ``json:"loc_trigger,omitzero"``: LocTrigger updates the trigger ("on_enter" or "on_leave").
- `Radius` (`Optional[int]`) — tag ``json:"radius,omitzero"``: Radius updates the geofence radius in meters.
- `NotifyUID` (`Optional[string]`) — tag ``json:"notify_uid,omitzero"``: NotifyUID updates the notified user ID.

#### `type LocationRemindersService` (struct)

```go
type LocationRemindersService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

LocationRemindersService provides access to all 5 Todoist API v1
location-based reminder endpoints.

**Métodos:**

```go
func (s *LocationRemindersService) All(ctx context.Context, opts ReminderListOptions) iter.Seq2[LocationReminder, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ReminderListOptions`
- **Retornos:** `iter.Seq2[LocationReminder, error]`

All iterates over every location reminder across all pages.

```go
func (s *LocationRemindersService) Create(ctx context.Context, params LocationReminderCreate) (LocationReminder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LocationReminderCreate`
- **Retornos:** `LocationReminder`, `*Response`, `error`

Create creates a location reminder (POST /api/v1/location_reminders). Never
retries automatically.

```go
func (s *LocationRemindersService) Delete(ctx context.Context, reminderID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `reminderID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a location reminder
(DELETE /api/v1/location_reminders/{reminder_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *LocationRemindersService) Get(ctx context.Context, reminderID string) (LocationReminder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `reminderID string`
- **Retornos:** `LocationReminder`, `*Response`, `error`

Get retrieves a location reminder by ID
(GET /api/v1/location_reminders/{reminder_id}).

```go
func (s *LocationRemindersService) List(ctx context.Context, opts ReminderListOptions) (Page[LocationReminder], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ReminderListOptions`
- **Retornos:** `Page[LocationReminder]`, `*Response`, `error`

List returns a single page of location reminders
(GET /api/v1/location_reminders).

```go
func (s *LocationRemindersService) Update(ctx context.Context, reminderID string, params LocationReminderUpdate) (LocationReminder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `reminderID string`, `params LocationReminderUpdate`
- **Retornos:** `LocationReminder`, `*Response`, `error`

Update modifies a location reminder
(POST /api/v1/location_reminders/{reminder_id}). Never retries automatically.

#### `type LocationTrigger` (named)

```go
type LocationTrigger string
```

LocationTrigger specifies whether a location reminder fires on entering or
leaving a geofence.

#### `type MigratePersonalTokenRequest` (struct)

```go
type MigratePersonalTokenRequest struct {
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string `json:"client_id"`
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret] (required).
	ClientSecret Secret `json:"client_secret"`
	// PersonalToken is the user's Personal API Token wrapped in [Secret] (required).
	PersonalToken Secret `json:"personal_token"`
	// Scope is the requested OAuth 2.0 scope string (required).
	Scope string `json:"scope"`
}
```

MigratePersonalTokenRequest is the request body for
[AuthorizationService.MigratePersonalToken]
(POST /api/v1/access_tokens/migrate_personal_token).

**Campos:**

- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID is the OAuth 2.0 client identifier (required).
- `ClientSecret` (`Secret`) — tag ``json:"client_secret"``: ClientSecret is the OAuth 2.0 client secret wrapped in [Secret] (required).
- `PersonalToken` (`Secret`) — tag ``json:"personal_token"``: PersonalToken is the user's Personal API Token wrapped in [Secret] (required).
- `Scope` (`string`) — tag ``json:"scope"``: Scope is the requested OAuth 2.0 scope string (required).

#### `type MigratePersonalTokenResponse` (struct)

```go
type MigratePersonalTokenResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// AccessToken is the newly issued OAuth 2.0 access token wrapped in [Secret].
	AccessToken Secret `json:"access_token"`
	// TokenType is "Bearer".
	TokenType string `json:"token_type"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
}
```

MigratePersonalTokenResponse is returned by
[AuthorizationService.MigratePersonalToken]. AccessToken is wrapped in [Secret].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `AccessToken` (`Secret`) — tag ``json:"access_token"``: AccessToken is the newly issued OAuth 2.0 access token wrapped in [Secret].
- `TokenType` (`string`) — tag ``json:"token_type"``: TokenType is "Bearer".
- `ExpiresIn` (`int64`) — tag ``json:"expires_in"``: ExpiresIn is the token lifetime in seconds.

**Métodos:**

```go
func (r MigratePersonalTokenResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *MigratePersonalTokenResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [MigratePersonalTokenResponse] while preserving unknown fields.

#### `type NotificationSettingUpdate` (struct)

```go
type NotificationSettingUpdate struct {
	// NotificationType is the notification event type (required).
	NotificationType string `json:"notification_type"`
	// Service is the notification channel ("email" or "push", required).
	Service ReminderServiceChannel `json:"service"`
	// DontNotify disables notifications for this event and channel when true.
	DontNotify bool `json:"dont_notify"`
}
```

NotificationSettingUpdate is the request body for
[UserService.UpdateNotificationSetting] (PUT /api/v1/notification_setting).

**Campos:**

- `NotificationType` (`string`) — tag ``json:"notification_type"``: NotificationType is the notification event type (required).
- `Service` (`ReminderServiceChannel`) — tag ``json:"service"``: Service is the notification channel ("email" or "push", required).
- `DontNotify` (`bool`) — tag ``json:"dont_notify"``: DontNotify disables notifications for this event and channel when true.

#### `type OAuthAccessLevel` (named)

```go
type OAuthAccessLevel string
```

OAuthAccessLevel controls the optional Todoist access_level parameter on the
authorization URL.

#### `type OAuthAppType` (named)

```go
type OAuthAppType string
```

OAuthAppType identifies how the OAuth 2.0 application was registered with
Todoist, which determines the scope separator used in authorization URLs.

#### `type OAuthClientAuthMethod` (named)

```go
type OAuthClientAuthMethod string
```

OAuthClientAuthMethod controls how client credentials are presented to
POST /oauth/access_token.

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

WithAuth sets the [Authenticator] applied to every outgoing request attempt.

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
replaced: use [WithTimeout] and [WithIdleTimeout] to change time limits.

```go
func WithHeader(name, value string) Option
```

- **Parâmetros:** `name string`, `value string`
- **Retornos:** `Option`

WithHeader adds a default header sent on every outgoing request. It rejects
invalid header names or values as well as Authorization, Host, and
Content-Length.

```go
func WithIdleTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithIdleTimeout sets the inactivity timeout used for streaming file uploads
and downloads. The timer resets whenever bytes are read or written, so large
transfers are not cut short by a fixed total timeout.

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
func WithOAuth2(source TokenSource) Option
```

- **Parâmetros:** `source TokenSource`
- **Retornos:** `Option`

WithOAuth2 configures Bearer authentication backed by a [TokenSource] such
as [RefreshTokenSource].

```go
func WithRetry(policy RetryPolicy) Option
```

- **Parâmetros:** `policy RetryPolicy`
- **Retornos:** `Option`

WithRetry configures the [RetryPolicy] used for transient failures on safe
read-only requests and UUID-backed Sync batches.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the per-attempt timeout covering request transmission and
response body reading for standard JSON API calls.

```go
func WithToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithToken configures Bearer authentication using a Todoist Personal API
Token or static OAuth 2.0 access token wrapped in [Secret].

```go
func WithUserAgent(ua string) Option
```

- **Parâmetros:** `ua string`
- **Retornos:** `Option`

WithUserAgent overrides the default User-Agent header ("todoist-sdk-go/<Version>").

#### `type Optional` (struct)

```go
type Optional[T any] struct {
	// set reports whether the field was explicitly configured (either to a value
	// or to null).
	set bool
	// null reports whether the field was explicitly set to JSON null.
	null bool
	// value holds the underlying value when set is true and null is false.
	value T
}
```

Optional represents a three-state JSON field that distinguishes between an
omitted field, an explicit JSON null (used to clear a field on update), and
a present value of type T.

**Construtores:**

```go
func Null[T any]() Optional[T]
```

- **Retornos:** `Optional[T]`

Null returns an [Optional] explicitly set to JSON null, which instructs the
Todoist API to clear the field when supported.

```go
func Some[T any](v T) Optional[T]
```

- **Parâmetros:** `v T`
- **Retornos:** `Optional[T]`

Some returns an [Optional] set to v.

**Métodos:**

```go
func (o Optional[T]) IsNull() bool
```

- **Retornos:** `bool`

IsNull reports whether o was explicitly set to JSON null.

```go
func (o Optional[T]) IsSet() bool
```

- **Retornos:** `bool`

IsSet reports whether o was explicitly assigned a value or null.

```go
func (o Optional[T]) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether o is unset so encoding/json omits it when tagged with
omitzero.

```go
func (o Optional[T]) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes o as JSON null when unset or explicitly null, or encodes
the underlying value otherwise. Pair with the omitzero struct tag to omit
unset fields from request payloads.

```go
func (o *Optional[T]) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON value or explicit null into o.

```go
func (o Optional[T]) Value() (T, bool)
```

- **Retornos:** `T`, `bool`

Value returns the stored value and true when o holds a non-null value, or
the zero value of T and false otherwise.

#### `type PKCE` (struct)

```go
type PKCE struct {
	// Verifier is the secret high-entropy PKCE code_verifier wrapped in
	// [Secret].
	Verifier Secret
	// Challenge is the base64url-encoded SHA-256 code_challenge.
	Challenge string
	// Method is the code_challenge_method ("S256").
	Method string
}
```

PKCE holds a Proof Key for Code Exchange (RFC 7636) verifier and its S256
challenge pair.

**Campos:**

- `Verifier` (`Secret`): Verifier is the secret high-entropy PKCE code_verifier wrapped in
- `Challenge` (`string`): Challenge is the base64url-encoded SHA-256 code_challenge.
- `Method` (`string`): Method is the code_challenge_method ("S256").

**Construtores:**

```go
func GeneratePKCE() (PKCE, error)
```

- **Retornos:** `PKCE`, `error`

GeneratePKCE generates a new RFC 7636 PKCE verifier and S256 challenge using
cryptographically secure randomness.

#### `type Page` (struct)

```go
type Page[T any] struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Results contains the resources returned in this page.
	Results []T `json:"results"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"next_cursor,omitempty"`
}
```

Page holds a single page of results returned by a cursor-paginated Todoist
API v1 list endpoint.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Results` (`[]T`) — tag ``json:"results"``: Results contains the resources returned in this page.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque cursor to request the next page, or empty when no

**Métodos:**

```go
func (p Page[T]) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *Page[T]) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Page] while preserving unknown JSON fields.

#### `type PlanPrice` (struct)

```go
type PlanPrice struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Amount is the formatted plan price amount string.
	Amount string `json:"amount"`
	// RawAmount is the exact numeric price in the currency's smallest unit.
	RawAmount Decimal `json:"raw_amount"`
	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency"`
	// BillingCycle is "monthly" or "yearly", when known.
	BillingCycle string `json:"billing_cycle,omitempty"`
	// TaxBehavior is "exclusive", "inclusive", or "unspecified".
	TaxBehavior string `json:"tax_behavior"`
}
```

PlanPrice represents a subscription plan price without using float64.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Amount` (`string`) — tag ``json:"amount"``: Amount is the formatted plan price amount string.
- `RawAmount` (`Decimal`) — tag ``json:"raw_amount"``: RawAmount is the exact numeric price in the currency's smallest unit.
- `Currency` (`string`) — tag ``json:"currency"``: Currency is the ISO 4217 currency code.
- `BillingCycle` (`string`) — tag ``json:"billing_cycle,omitempty"``: BillingCycle is "monthly" or "yearly", when known.
- `TaxBehavior` (`string`) — tag ``json:"tax_behavior"``: TaxBehavior is "exclusive", "inclusive", or "unspecified".

**Métodos:**

```go
func (p PlanPrice) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *PlanPrice) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [PlanPrice] while preserving unknown JSON fields.

#### `type Priority` (named)

```go
type Priority int
```

Priority represents a Todoist task priority level.

Warning: Todoist API priority values are inverted relative to the Todoist
user interface. [Priority1] (urgent, red flag in the app) is 4 in the API,
while [Priority4] (normal/default in the app) is 1 in the API. Always use
these named constants instead of raw integers.

#### `type ProductivityStatsResponse` (struct)

```go
type ProductivityStatsResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// CompletedCount is the total number of completed tasks.
	CompletedCount int `json:"completed_count"`
	// DaysItems holds daily completion breakdowns.
	DaysItems []DailyCompletionItem `json:"days_items"`
	// WeekItems holds weekly completion breakdowns.
	WeekItems []WeeklyCompletionItem `json:"week_items"`
	// Goals holds the user's goal settings and streaks.
	Goals GoalsSettings `json:"goals"`
	// Karma is the current karma score.
	Karma Decimal `json:"karma"`
	// KarmaLastUpdate is the most recent karma delta.
	KarmaLastUpdate Decimal `json:"karma_last_update"`
	// KarmaTrend is the karma direction ("up", "down", or "-").
	KarmaTrend string `json:"karma_trend"`
	// KarmaGraphData holds historical karma graph points.
	KarmaGraphData []GraphPoint `json:"karma_graph_data"`
	// KarmaUpdateReasons lists recent karma update reasons.
	KarmaUpdateReasons []KarmaUpdateReasonEntry `json:"karma_update_reasons"`
	// ProjectColors maps project IDs to their color names.
	ProjectColors map[string]string `json:"project_colors"`
}
```

ProductivityStatsResponse is returned by [UserService.ProductivityStats]
(GET /api/v1/tasks/completed/stats).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `CompletedCount` (`int`) — tag ``json:"completed_count"``: CompletedCount is the total number of completed tasks.
- `DaysItems` (`[]DailyCompletionItem`) — tag ``json:"days_items"``: DaysItems holds daily completion breakdowns.
- `WeekItems` (`[]WeeklyCompletionItem`) — tag ``json:"week_items"``: WeekItems holds weekly completion breakdowns.
- `Goals` (`GoalsSettings`) — tag ``json:"goals"``: Goals holds the user's goal settings and streaks.
- `Karma` (`Decimal`) — tag ``json:"karma"``: Karma is the current karma score.
- `KarmaLastUpdate` (`Decimal`) — tag ``json:"karma_last_update"``: KarmaLastUpdate is the most recent karma delta.
- `KarmaTrend` (`string`) — tag ``json:"karma_trend"``: KarmaTrend is the karma direction ("up", "down", or "-").
- `KarmaGraphData` (`[]GraphPoint`) — tag ``json:"karma_graph_data"``: KarmaGraphData holds historical karma graph points.
- `KarmaUpdateReasons` (`[]KarmaUpdateReasonEntry`) — tag ``json:"karma_update_reasons"``: KarmaUpdateReasons lists recent karma update reasons.
- `ProjectColors` (`map[string]string`) — tag ``json:"project_colors"``: ProjectColors maps project IDs to their color names.

**Métodos:**

```go
func (p ProductivityStatsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *ProductivityStatsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProductivityStatsResponse] while preserving unknown fields.

#### `type Project` (struct)

```go
type Project struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 project identifier.
	ID string `json:"id"`
	// Name is the project name.
	Name string `json:"name"`
	// Description is the project description.
	Description string `json:"description"`
	// Color is the project color identifier.
	Color string `json:"color"`
	// Icon is the optional project icon name.
	Icon string `json:"icon,omitempty"`
	// ViewStyle is the project layout style ("list", "board", "calendar", "table").
	ViewStyle string `json:"view_style"`
	// ParentID is the parent project ID for personal subprojects.
	ParentID string `json:"parent_id,omitempty"`
	// WorkspaceID is the workspace ID for workspace projects.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// FolderID is the folder ID for workspace projects.
	FolderID string `json:"folder_id,omitempty"`
	// ChildOrder is the sibling order returned by Sync and import views.
	ChildOrder int `json:"child_order,omitempty"`
	// DefaultOrder is the default order returned by Sync and import views.
	DefaultOrder int `json:"default_order,omitempty"`
	// OrderKey is the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// DefaultOrderKey is the default fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
	// PublicKey is the public sharing key of the project.
	PublicKey string `json:"public_key"`
	// Role is the current user's role in the project, if shared.
	Role string `json:"role,omitempty"`
	// CollaboratorRoleDefault is the default role granted to workspace collaborators.
	CollaboratorRoleDefault string `json:"collaborator_role_default,omitempty"`
	// Status is the workspace project status.
	Status ProjectStatus `json:"status,omitempty"`
	// Access holds the project's visibility and access configuration.
	Access *ProjectAccess `json:"access,omitempty"`
	// CanAssignTasks reports whether tasks can be assigned in this project.
	CanAssignTasks bool `json:"can_assign_tasks"`
	// CanComment reports whether comments are allowed in this project.
	CanComment bool `json:"can_comment"`
	// InboxProject reports whether this is the user's Inbox project.
	InboxProject bool `json:"inbox_project,omitempty"`
	// IsArchived reports whether the project is archived.
	IsArchived bool `json:"is_archived"`
	// IsCollapsed reports whether subprojects are collapsed.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the project is deleted.
	IsDeleted bool `json:"is_deleted"`
	// IsFavorite reports whether the project is marked as a favorite.
	IsFavorite bool `json:"is_favorite"`
	// IsFrozen reports whether the project is frozen due to plan limits.
	IsFrozen bool `json:"is_frozen"`
	// IsShared reports whether the project is shared with other users.
	IsShared bool `json:"is_shared"`
	// IsInviteOnly reports whether a workspace project requires an explicit invite.
	IsInviteOnly *bool `json:"is_invite_only,omitempty"`
	// IsLinkSharingEnabled reports whether link sharing is enabled.
	IsLinkSharingEnabled bool `json:"is_link_sharing_enabled,omitempty"`
	// IsPendingDefaultCollaboratorInvites reports whether default collaborator invites are pending.
	IsPendingDefaultCollaboratorInvites bool `json:"is_pending_default_collaborator_invites,omitempty"`
	// IsProjectInsightsEnabled reports whether project insights are enabled.
	IsProjectInsightsEnabled bool `json:"is_project_insights_enabled,omitempty"`
	// CreatorUID is the user ID that created the project.
	CreatorUID string `json:"creator_uid,omitempty"`
	// CreatedAt is the RFC 3339 creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt is the RFC 3339 last update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
}
```

Project represents a personal or workspace Todoist project returned by REST
and Sync API v1 endpoints.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the opaque base32 project identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the project name.
- `Description` (`string`) — tag ``json:"description"``: Description is the project description.
- `Color` (`string`) — tag ``json:"color"``: Color is the project color identifier.
- `Icon` (`string`) — tag ``json:"icon,omitempty"``: Icon is the optional project icon name.
- `ViewStyle` (`string`) — tag ``json:"view_style"``: ViewStyle is the project layout style ("list", "board", "calendar", "table").
- `ParentID` (`string`) — tag ``json:"parent_id,omitempty"``: ParentID is the parent project ID for personal subprojects.
- `WorkspaceID` (`string`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the workspace ID for workspace projects.
- `FolderID` (`string`) — tag ``json:"folder_id,omitempty"``: FolderID is the folder ID for workspace projects.
- `ChildOrder` (`int`) — tag ``json:"child_order,omitempty"``: ChildOrder is the sibling order returned by Sync and import views.
- `DefaultOrder` (`int`) — tag ``json:"default_order,omitempty"``: DefaultOrder is the default order returned by Sync and import views.
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey is the fractional indexing sort key.
- `DefaultOrderKey` (`string`) — tag ``json:"default_order_key,omitempty"``: DefaultOrderKey is the default fractional indexing sort key.
- `PublicKey` (`string`) — tag ``json:"public_key"``: PublicKey is the public sharing key of the project.
- `Role` (`string`) — tag ``json:"role,omitempty"``: Role is the current user's role in the project, if shared.
- `CollaboratorRoleDefault` (`string`) — tag ``json:"collaborator_role_default,omitempty"``: CollaboratorRoleDefault is the default role granted to workspace collaborators.
- `Status` (`ProjectStatus`) — tag ``json:"status,omitempty"``: Status is the workspace project status.
- `Access` (`*ProjectAccess`) — tag ``json:"access,omitempty"``: Access holds the project's visibility and access configuration.
- `CanAssignTasks` (`bool`) — tag ``json:"can_assign_tasks"``: CanAssignTasks reports whether tasks can be assigned in this project.
- `CanComment` (`bool`) — tag ``json:"can_comment"``: CanComment reports whether comments are allowed in this project.
- `InboxProject` (`bool`) — tag ``json:"inbox_project,omitempty"``: InboxProject reports whether this is the user's Inbox project.
- `IsArchived` (`bool`) — tag ``json:"is_archived"``: IsArchived reports whether the project is archived.
- `IsCollapsed` (`bool`) — tag ``json:"is_collapsed"``: IsCollapsed reports whether subprojects are collapsed.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the project is deleted.
- `IsFavorite` (`bool`) — tag ``json:"is_favorite"``: IsFavorite reports whether the project is marked as a favorite.
- `IsFrozen` (`bool`) — tag ``json:"is_frozen"``: IsFrozen reports whether the project is frozen due to plan limits.
- `IsShared` (`bool`) — tag ``json:"is_shared"``: IsShared reports whether the project is shared with other users.
- `IsInviteOnly` (`*bool`) — tag ``json:"is_invite_only,omitempty"``: IsInviteOnly reports whether a workspace project requires an explicit invite.
- `IsLinkSharingEnabled` (`bool`) — tag ``json:"is_link_sharing_enabled,omitempty"``: IsLinkSharingEnabled reports whether link sharing is enabled.
- `IsPendingDefaultCollaboratorInvites` (`bool`) — tag ``json:"is_pending_default_collaborator_invites,omitempty"``: IsPendingDefaultCollaboratorInvites reports whether default collaborator invites are pending.
- `IsProjectInsightsEnabled` (`bool`) — tag ``json:"is_project_insights_enabled,omitempty"``: IsProjectInsightsEnabled reports whether project insights are enabled.
- `CreatorUID` (`string`) — tag ``json:"creator_uid,omitempty"``: CreatorUID is the user ID that created the project.
- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt is the RFC 3339 creation timestamp.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt is the RFC 3339 last update timestamp.

**Métodos:**

```go
func (p Project) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *Project) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Project] while preserving unknown JSON fields.

#### `type ProjectAccess` (struct)

```go
type ProjectAccess struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Visibility is the project visibility ("restricted", "team", or "public").
	Visibility ProjectVisibility `json:"visibility"`
	// Configuration holds visibility-specific flags.
	Configuration ProjectAccessConfiguration `json:"configuration"`
}
```

ProjectAccess describes a project's visibility and configuration.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Visibility` (`ProjectVisibility`) — tag ``json:"visibility"``: Visibility is the project visibility ("restricted", "team", or "public").
- `Configuration` (`ProjectAccessConfiguration`) — tag ``json:"configuration"``: Configuration holds visibility-specific flags.

**Métodos:**

```go
func (a ProjectAccess) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a while preserving any unknown JSON fields.

```go
func (a *ProjectAccess) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProjectAccess] while preserving unknown fields.

#### `type ProjectAccessConfiguration` (struct)

```go
type ProjectAccessConfiguration struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// DisableDuplication prevents public viewers from duplicating the project.
	DisableDuplication bool `json:"disable_duplication,omitempty"`
	// HideCollaboratorDetails hides collaborator identities from public viewers.
	HideCollaboratorDetails bool `json:"hide_collaborator_details,omitempty"`
}
```

ProjectAccessConfiguration holds visibility-specific access settings.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `DisableDuplication` (`bool`) — tag ``json:"disable_duplication,omitempty"``: DisableDuplication prevents public viewers from duplicating the project.
- `HideCollaboratorDetails` (`bool`) — tag ``json:"hide_collaborator_details,omitempty"``: HideCollaboratorDetails hides collaborator identities from public viewers.

**Métodos:**

```go
func (c ProjectAccessConfiguration) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *ProjectAccessConfiguration) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProjectAccessConfiguration] while preserving unknown fields.

#### `type ProjectCompletedItem` (struct)

```go
type ProjectCompletedItem struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the project ID.
	ID string `json:"id"`
	// Completed is the number of tasks completed in this project.
	Completed int `json:"completed"`
}
```

ProjectCompletedItem counts completed tasks for one project in a day or week.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the project ID.
- `Completed` (`int`) — tag ``json:"completed"``: Completed is the number of tasks completed in this project.

**Métodos:**

```go
func (p ProjectCompletedItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *ProjectCompletedItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProjectCompletedItem] while preserving unknown fields.

#### `type ProjectCreate` (struct)

```go
type ProjectCreate struct {
	// Name is the project name (required).
	Name string `json:"name"`
	// Description is an optional project description.
	Description string `json:"description,omitempty"`
	// ParentID nests this project under a parent project.
	ParentID string `json:"parent_id,omitempty"`
	// WorkspaceID creates the project inside a workspace.
	WorkspaceID *int64 `json:"workspace_id,omitempty"`
	// Color is the color name or numeric color ID.
	Color FlexString `json:"color,omitempty"`
	// Icon is an optional project icon name.
	Icon string `json:"icon,omitempty"`
	// IsFavorite marks the project as a favorite when true.
	IsFavorite *bool `json:"is_favorite,omitempty"`
	// ViewStyle sets the initial layout style ("list", "board", "calendar", "table").
	ViewStyle ProjectViewStyle `json:"view_style,omitempty"`
	// OrderKey sets the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// DefaultOrderKey sets the default fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
}
```

ProjectCreate is the request body for [ProjectsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the project name (required).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional project description.
- `ParentID` (`string`) — tag ``json:"parent_id,omitempty"``: ParentID nests this project under a parent project.
- `WorkspaceID` (`*int64`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID creates the project inside a workspace.
- `Color` (`FlexString`) — tag ``json:"color,omitempty"``: Color is the color name or numeric color ID.
- `Icon` (`string`) — tag ``json:"icon,omitempty"``: Icon is an optional project icon name.
- `IsFavorite` (`*bool`) — tag ``json:"is_favorite,omitempty"``: IsFavorite marks the project as a favorite when true.
- `ViewStyle` (`ProjectViewStyle`) — tag ``json:"view_style,omitempty"``: ViewStyle sets the initial layout style ("list", "board", "calendar", "table").
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey sets the fractional indexing sort key.
- `DefaultOrderKey` (`string`) — tag ``json:"default_order_key,omitempty"``: DefaultOrderKey sets the default fractional indexing sort key.

#### `type ProjectFromTemplateRequest` (struct)

```go
type ProjectFromTemplateRequest struct {
	// TemplateID is the source template ID (required).
	TemplateID string `json:"template_id"`
	// Name is the optional name for the created project.
	Name string `json:"name,omitempty"`
	// Locale is the optional locale code (for example, "en").
	Locale string `json:"locale,omitempty"`
	// WorkspaceID optionally creates the project inside a workspace.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// FolderID optionally places the project inside a workspace folder.
	FolderID string `json:"folder_id,omitempty"`
}
```

ProjectFromTemplateRequest is the request body for
[ProjectsService.CreateFromTemplate] (POST /api/v1/projects/from_template).

**Campos:**

- `TemplateID` (`string`) — tag ``json:"template_id"``: TemplateID is the source template ID (required).
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the optional name for the created project.
- `Locale` (`string`) — tag ``json:"locale,omitempty"``: Locale is the optional locale code (for example, "en").
- `WorkspaceID` (`string`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID optionally creates the project inside a workspace.
- `FolderID` (`string`) — tag ``json:"folder_id,omitempty"``: FolderID optionally places the project inside a workspace folder.

#### `type ProjectImportCSVParams` (struct)

```go
type ProjectImportCSVParams struct {
	// Name is the name for the new project (required).
	Name string
	// WorkspaceID optionally creates the project inside a workspace.
	WorkspaceID string
	// File is the CSV file stream to upload as multipart/form-data.
	File FileUpload
}
```

ProjectImportCSVParams configures [ProjectsService.ImportCSV]
(POST /api/v1/projects/import).

**Campos:**

- `Name` (`string`): Name is the name for the new project (required).
- `WorkspaceID` (`string`): WorkspaceID optionally creates the project inside a workspace.
- `File` (`FileUpload`): File is the CSV file stream to upload as multipart/form-data.

#### `type ProjectImportCreateResult` (struct)

```go
type ProjectImportCreateResult struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the newly created project ID.
	ProjectID string `json:"project_id"`
	// Status is the import status string ("ok").
	Status string `json:"status"`
}
```

ProjectImportCreateResult is returned by [ProjectsService.CreateFromTemplate].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the newly created project ID.
- `Status` (`string`) — tag ``json:"status"``: Status is the import status string ("ok").

**Métodos:**

```go
func (r ProjectImportCreateResult) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *ProjectImportCreateResult) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProjectImportCreateResult] while preserving unknown fields.

#### `type ProjectImportResult` (struct)

```go
type ProjectImportResult struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the newly created project ID (set when creating a new project).
	ProjectID string `json:"project_id,omitempty"`
	// Status is the import status string ("ok").
	Status string `json:"status"`
	// TemplateType is the template type ("project").
	TemplateType string `json:"template_type"`
	// Projects lists created or updated projects.
	Projects []Project `json:"projects"`
	// Sections lists imported sections.
	Sections []Section `json:"sections"`
	// Tasks lists imported tasks.
	Tasks []Task `json:"tasks"`
	// Comments lists imported task comments.
	Comments []Comment `json:"comments"`
	// ProjectNotes lists imported project-level comments.
	ProjectNotes []Comment `json:"project_notes"`
	// Reminders lists imported reminders.
	Reminders []Reminder `json:"reminders"`
	// DiscardedFields lists fields skipped due to plan limits.
	DiscardedFields []DiscardedField `json:"discarded_fields"`
	// ProjectViewOptionsDefaults lists default view options for imported projects.
	ProjectViewOptionsDefaults []ImportedProjectViewOptionsDefault `json:"project_view_options_defaults"`
}
```

ProjectImportResult holds the objects created by importing a CSV or template
into a new or existing project.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ProjectID` (`string`) — tag ``json:"project_id,omitempty"``: ProjectID is the newly created project ID (set when creating a new project).
- `Status` (`string`) — tag ``json:"status"``: Status is the import status string ("ok").
- `TemplateType` (`string`) — tag ``json:"template_type"``: TemplateType is the template type ("project").
- `Projects` (`[]Project`) — tag ``json:"projects"``: Projects lists created or updated projects.
- `Sections` (`[]Section`) — tag ``json:"sections"``: Sections lists imported sections.
- `Tasks` (`[]Task`) — tag ``json:"tasks"``: Tasks lists imported tasks.
- `Comments` (`[]Comment`) — tag ``json:"comments"``: Comments lists imported task comments.
- `ProjectNotes` (`[]Comment`) — tag ``json:"project_notes"``: ProjectNotes lists imported project-level comments.
- `Reminders` (`[]Reminder`) — tag ``json:"reminders"``: Reminders lists imported reminders.
- `DiscardedFields` (`[]DiscardedField`) — tag ``json:"discarded_fields"``: DiscardedFields lists fields skipped due to plan limits.
- `ProjectViewOptionsDefaults` (`[]ImportedProjectViewOptionsDefault`) — tag ``json:"project_view_options_defaults"``: ProjectViewOptionsDefaults lists default view options for imported projects.

**Métodos:**

```go
func (r ProjectImportResult) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *ProjectImportResult) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProjectImportResult] while preserving unknown fields.

#### `type ProjectImportTemplateRequest` (struct)

```go
type ProjectImportTemplateRequest struct {
	// TemplateID is the template ID to import (required).
	TemplateID string `json:"template_id"`
	// Locale is the optional locale code.
	Locale string `json:"locale,omitempty"`
}
```

ProjectImportTemplateRequest is the request body for
[ProjectsService.ImportTemplate] (POST /api/v1/projects/{project_id}/import_template).

**Campos:**

- `TemplateID` (`string`) — tag ``json:"template_id"``: TemplateID is the template ID to import (required).
- `Locale` (`string`) — tag ``json:"locale,omitempty"``: Locale is the optional locale code.

#### `type ProjectJoinResponse` (struct)

```go
type ProjectJoinResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Project is the joined project, if present.
	Project *Project `json:"project,omitempty"`
	// Folder is the project's workspace folder, if any.
	Folder *Folder `json:"folder,omitempty"`
	// Sections lists the project's sections.
	Sections []Section `json:"sections"`
	// Tasks lists the project's tasks.
	Tasks []Task `json:"tasks"`
	// Comments lists the project-level comments.
	Comments []Comment `json:"comments"`
	// Subprojects lists any child subprojects.
	Subprojects []Project `json:"subprojects"`
	// Collaborators lists collaborators on the project.
	Collaborators []ExposedCollaborator `json:"collaborators"`
	// CollaboratorStates lists collaborator membership states on the project.
	CollaboratorStates []CollaboratorState `json:"collaborator_states"`
}
```

ProjectJoinResponse is returned by [ProjectsService.Join].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Project` (`*Project`) — tag ``json:"project,omitempty"``: Project is the joined project, if present.
- `Folder` (`*Folder`) — tag ``json:"folder,omitempty"``: Folder is the project's workspace folder, if any.
- `Sections` (`[]Section`) — tag ``json:"sections"``: Sections lists the project's sections.
- `Tasks` (`[]Task`) — tag ``json:"tasks"``: Tasks lists the project's tasks.
- `Comments` (`[]Comment`) — tag ``json:"comments"``: Comments lists the project-level comments.
- `Subprojects` (`[]Project`) — tag ``json:"subprojects"``: Subprojects lists any child subprojects.
- `Collaborators` (`[]ExposedCollaborator`) — tag ``json:"collaborators"``: Collaborators lists collaborators on the project.
- `CollaboratorStates` (`[]CollaboratorState`) — tag ``json:"collaborator_states"``: CollaboratorStates lists collaborator membership states on the project.

**Métodos:**

```go
func (r ProjectJoinResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *ProjectJoinResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [ProjectJoinResponse] while preserving unknown fields.

#### `type ProjectListOptions` (struct)

```go
type ProjectListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// FolderID optionally filters workspace projects by folder ID.
	FolderID *int64
	// WorkspaceID optionally filters projects by workspace ID.
	WorkspaceID *int64
}
```

ProjectListOptions configures [ProjectsService.List] and
[ProjectsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `FolderID` (`*int64`): FolderID optionally filters workspace projects by folder ID.
- `WorkspaceID` (`*int64`): WorkspaceID optionally filters projects by workspace ID.

#### `type ProjectPermissions` (struct)

```go
type ProjectPermissions struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectCollaboratorActions maps project collaborator roles to actions.
	ProjectCollaboratorActions []RoleView `json:"project_collaborator_actions"`
	// WorkspaceCollaboratorActions maps workspace collaborator roles to actions.
	WorkspaceCollaboratorActions []RoleView `json:"workspace_collaborator_actions"`
}
```

ProjectPermissions is the response returned by [ProjectsService.Permissions].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ProjectCollaboratorActions` (`[]RoleView`) — tag ``json:"project_collaborator_actions"``: ProjectCollaboratorActions maps project collaborator roles to actions.
- `WorkspaceCollaboratorActions` (`[]RoleView`) — tag ``json:"workspace_collaborator_actions"``: WorkspaceCollaboratorActions maps workspace collaborator roles to actions.

**Métodos:**

```go
func (p ProjectPermissions) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *ProjectPermissions) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [ProjectPermissions] while preserving unknown fields.

#### `type ProjectSearchOptions` (struct)

```go
type ProjectSearchOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Query is the search query string (required).
	Query string
}
```

ProjectSearchOptions configures [ProjectsService.Search].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `Query` (`string`): Query is the search query string (required).

#### `type ProjectStatus` (named)

```go
type ProjectStatus string
```

ProjectStatus represents the lifecycle status of a workspace project.

#### `type ProjectUpdate` (struct)

```go
type ProjectUpdate struct {
	// Name updates the project name.
	Name Optional[string] `json:"name,omitzero"`
	// Description updates or clears the project description.
	Description Optional[string] `json:"description,omitzero"`
	// Color updates the project color.
	Color Optional[FlexString] `json:"color,omitzero"`
	// Icon updates or clears the project icon.
	Icon Optional[string] `json:"icon,omitzero"`
	// FolderID moves a workspace project to a folder or clears it with [Null].
	FolderID Optional[int64] `json:"folder_id,omitzero"`
	// IsCollapsed updates whether subprojects are collapsed.
	IsCollapsed Optional[bool] `json:"is_collapsed,omitzero"`
	// IsFavorite updates whether the project is a favorite.
	IsFavorite Optional[bool] `json:"is_favorite,omitzero"`
	// ViewStyle updates the project layout style.
	ViewStyle Optional[ProjectViewStyle] `json:"view_style,omitzero"`
	// OrderKey updates the fractional indexing sort key.
	OrderKey Optional[string] `json:"order_key,omitzero"`
	// DefaultOrderKey updates the default fractional indexing sort key.
	DefaultOrderKey Optional[string] `json:"default_order_key,omitzero"`
}
```

ProjectUpdate is the request body for [ProjectsService.Update]
(POST /api/v1/projects/{project_id}).

**Campos:**

- `Name` (`Optional[string]`) — tag ``json:"name,omitzero"``: Name updates the project name.
- `Description` (`Optional[string]`) — tag ``json:"description,omitzero"``: Description updates or clears the project description.
- `Color` (`Optional[FlexString]`) — tag ``json:"color,omitzero"``: Color updates the project color.
- `Icon` (`Optional[string]`) — tag ``json:"icon,omitzero"``: Icon updates or clears the project icon.
- `FolderID` (`Optional[int64]`) — tag ``json:"folder_id,omitzero"``: FolderID moves a workspace project to a folder or clears it with [Null].
- `IsCollapsed` (`Optional[bool]`) — tag ``json:"is_collapsed,omitzero"``: IsCollapsed updates whether subprojects are collapsed.
- `IsFavorite` (`Optional[bool]`) — tag ``json:"is_favorite,omitzero"``: IsFavorite updates whether the project is a favorite.
- `ViewStyle` (`Optional[ProjectViewStyle]`) — tag ``json:"view_style,omitzero"``: ViewStyle updates the project layout style.
- `OrderKey` (`Optional[string]`) — tag ``json:"order_key,omitzero"``: OrderKey updates the fractional indexing sort key.
- `DefaultOrderKey` (`Optional[string]`) — tag ``json:"default_order_key,omitzero"``: DefaultOrderKey updates the default fractional indexing sort key.

#### `type ProjectViewStyle` (named)

```go
type ProjectViewStyle string
```

ProjectViewStyle identifies how a project is displayed in Todoist.

#### `type ProjectVisibility` (named)

```go
type ProjectVisibility string
```

ProjectVisibility identifies the visibility level of a project.

#### `type ProjectsService` (struct)

```go
type ProjectsService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

ProjectsService provides access to all 16 Todoist API v1 project endpoints.

**Métodos:**

```go
func (s *ProjectsService) All(ctx context.Context, opts ProjectListOptions) iter.Seq2[Project, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ProjectListOptions`
- **Retornos:** `iter.Seq2[Project, error]`

All iterates over every active project matching opts across all pages.

```go
func (s *ProjectsService) Archive(ctx context.Context, projectID string) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `Project`, `*Response`, `error`

Archive archives a project (POST /api/v1/projects/{project_id}/archive).
Never retries automatically.

```go
func (s *ProjectsService) Create(ctx context.Context, params ProjectCreate) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ProjectCreate`
- **Retornos:** `Project`, `*Response`, `error`

Create creates a new project (POST /api/v1/projects). Never retries
automatically.

```go
func (s *ProjectsService) CreateFromTemplate(ctx context.Context, params ProjectFromTemplateRequest) (ProjectImportCreateResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ProjectFromTemplateRequest`
- **Retornos:** `ProjectImportCreateResult`, `*Response`, `error`

CreateFromTemplate creates a new project from an existing template
(POST /api/v1/projects/from_template). Never retries automatically.

```go
func (s *ProjectsService) Delete(ctx context.Context, projectID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a project and all of its tasks and sections
(DELETE /api/v1/projects/{project_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *ProjectsService) Get(ctx context.Context, projectID string) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `Project`, `*Response`, `error`

Get retrieves a project by ID (GET /api/v1/projects/{project_id}).

```go
func (s *ProjectsService) ImportCSV(ctx context.Context, params ProjectImportCSVParams) (ProjectImportResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ProjectImportCSVParams`
- **Retornos:** `ProjectImportResult`, `*Response`, `error`

ImportCSV creates a new project by streaming a CSV file via
multipart/form-data (POST /api/v1/projects/import). Never retries
automatically.

```go
func (s *ProjectsService) ImportCSVIntoProject(ctx context.Context, projectID string, file FileUpload) (ProjectImportResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `file FileUpload`
- **Retornos:** `ProjectImportResult`, `*Response`, `error`

ImportCSVIntoProject imports a CSV file into an existing project via
multipart/form-data (POST /api/v1/projects/{project_id}/import). Never
retries automatically.

```go
func (s *ProjectsService) ImportTemplate(ctx context.Context, projectID string, params ProjectImportTemplateRequest) (ProjectImportResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `params ProjectImportTemplateRequest`
- **Retornos:** `ProjectImportResult`, `*Response`, `error`

ImportTemplate imports a template into an existing project
(POST /api/v1/projects/{project_id}/import_template). Never retries
automatically.

```go
func (s *ProjectsService) Join(ctx context.Context, projectID string) (ProjectJoinResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `ProjectJoinResponse`, `*Response`, `error`

Join joins a workspace project (POST /api/v1/projects/{project_id}/join).
Never retries automatically.

```go
func (s *ProjectsService) List(ctx context.Context, opts ProjectListOptions) (Page[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ProjectListOptions`
- **Retornos:** `Page[Project]`, `*Response`, `error`

List returns a single page of active projects (GET /api/v1/projects).

```go
func (s *ProjectsService) ListArchived(ctx context.Context, opts ListOptions) (Page[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Project]`, `*Response`, `error`

ListArchived returns a page of archived projects
(GET /api/v1/projects/archived).

```go
func (s *ProjectsService) ListCollaborators(ctx context.Context, projectID string, opts CollaboratorListOptions) (Page[Collaborator], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `opts CollaboratorListOptions`
- **Retornos:** `Page[Collaborator]`, `*Response`, `error`

ListCollaborators returns a page of collaborators for a shared project
(GET /api/v1/projects/{project_id}/collaborators).

```go
func (s *ProjectsService) Permissions(ctx context.Context) (ProjectPermissions, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ProjectPermissions`, `*Response`, `error`

Permissions returns the role-to-action permission mappings for projects and
workspaces (GET /api/v1/projects/permissions).

```go
func (s *ProjectsService) Search(ctx context.Context, opts ProjectSearchOptions) (Page[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ProjectSearchOptions`
- **Retornos:** `Page[Project]`, `*Response`, `error`

Search searches projects by name (GET /api/v1/projects/search).

```go
func (s *ProjectsService) Unarchive(ctx context.Context, projectID string) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `Project`, `*Response`, `error`

Unarchive restores an archived project
(POST /api/v1/projects/{project_id}/unarchive). Never retries automatically.

```go
func (s *ProjectsService) Update(ctx context.Context, projectID string, params ProjectUpdate) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `params ProjectUpdate`
- **Retornos:** `Project`, `*Response`, `error`

Update modifies a project (POST /api/v1/projects/{project_id}). Never
retries automatically.

#### `type PropertyAttributes` (struct)

```go
type PropertyAttributes struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// IsHidden hides the column when true.
	IsHidden *bool `json:"is_hidden,omitempty"`
	// Width is the column width in pixels.
	Width *int `json:"width,omitempty"`
}
```

PropertyAttributes describes visibility and width of a table view column.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `IsHidden` (`*bool`) — tag ``json:"is_hidden,omitempty"``: IsHidden hides the column when true.
- `Width` (`*int`) — tag ``json:"width,omitempty"``: Width is the column width in pixels.

**Métodos:**

```go
func (p PropertyAttributes) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *PropertyAttributes) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [PropertyAttributes] while preserving unknown fields.

#### `type PropertySettings` (struct)

```go
type PropertySettings struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Order lists column names in display order.
	Order []string `json:"order,omitempty"`
	// Properties maps column names to their attributes.
	Properties map[string]PropertyAttributes `json:"properties,omitempty"`
}
```

PropertySettings configures column order and attributes for table views.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Order` (`[]string`) — tag ``json:"order,omitempty"``: Order lists column names in display order.
- `Properties` (`map[string]PropertyAttributes`) — tag ``json:"properties,omitempty"``: Properties maps column names to their attributes.

**Métodos:**

```go
func (p PropertySettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *PropertySettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [PropertySettings] while preserving unknown fields.

#### `type PublicWorkspaceProperties` (struct)

```go
type PublicWorkspaceProperties struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// AcquisitionLoopLastShow is the last timestamp the acquisition loop showed.
	AcquisitionLoopLastShow string `json:"acquisition_loop_last_show,omitempty"`
	// AcquisitionSource is the acquisition source label.
	AcquisitionSource string `json:"acquisition_source,omitempty"`
	// BetaEnabled enables beta features when true.
	BetaEnabled *bool `json:"beta_enabled,omitempty"`
	// Country is the workspace country code.
	Country string `json:"country,omitempty"`
	// CreatedPlatform is "web", "ios", or "android".
	CreatedPlatform string `json:"created_platform,omitempty"`
	// CreatedProduct is "todoist", "comms", or "automations".
	CreatedProduct string `json:"created_product,omitempty"`
	// CreatorRole is the creator's role category.
	CreatorRole string `json:"creator_role,omitempty"`
	// DefaultAccessLevel is "restricted" or "team".
	DefaultAccessLevel string `json:"default_access_level,omitempty"`
	// Department is the workspace department category.
	Department string `json:"department,omitempty"`
	// DesktopWorkspaceModal identifies the desktop modal state.
	DesktopWorkspaceModal string `json:"desktop_workspace_modal,omitempty"`
	// Hdyhau records how the creator heard about Todoist.
	Hdyhau string `json:"hdyhau,omitempty"`
	// Industry is the workspace industry category.
	Industry string `json:"industry,omitempty"`
	// IntendedTeamSize is the intended team size bracket.
	IntendedTeamSize string `json:"intended_team_size,omitempty"`
	// OnboardingFilterID is the onboarding filter ID.
	OnboardingFilterID *int64 `json:"onboarding_filter_id,omitempty"`
	// OrganizationSize is the organization size bracket.
	OrganizationSize string `json:"organization_size,omitempty"`
	// Region is the workspace region string.
	Region string `json:"region,omitempty"`
	// TeamAcquisitionCohort is the team acquisition cohort label.
	TeamAcquisitionCohort string `json:"team_acquisition_cohort,omitempty"`
	// TypeOfWork is "projects", "processes", or "both".
	TypeOfWork string `json:"type_of_work,omitempty"`
}
```

PublicWorkspaceProperties holds public workspace metadata.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `AcquisitionLoopLastShow` (`string`) — tag ``json:"acquisition_loop_last_show,omitempty"``: AcquisitionLoopLastShow is the last timestamp the acquisition loop showed.
- `AcquisitionSource` (`string`) — tag ``json:"acquisition_source,omitempty"``: AcquisitionSource is the acquisition source label.
- `BetaEnabled` (`*bool`) — tag ``json:"beta_enabled,omitempty"``: BetaEnabled enables beta features when true.
- `Country` (`string`) — tag ``json:"country,omitempty"``: Country is the workspace country code.
- `CreatedPlatform` (`string`) — tag ``json:"created_platform,omitempty"``: CreatedPlatform is "web", "ios", or "android".
- `CreatedProduct` (`string`) — tag ``json:"created_product,omitempty"``: CreatedProduct is "todoist", "comms", or "automations".
- `CreatorRole` (`string`) — tag ``json:"creator_role,omitempty"``: CreatorRole is the creator's role category.
- `DefaultAccessLevel` (`string`) — tag ``json:"default_access_level,omitempty"``: DefaultAccessLevel is "restricted" or "team".
- `Department` (`string`) — tag ``json:"department,omitempty"``: Department is the workspace department category.
- `DesktopWorkspaceModal` (`string`) — tag ``json:"desktop_workspace_modal,omitempty"``: DesktopWorkspaceModal identifies the desktop modal state.
- `Hdyhau` (`string`) — tag ``json:"hdyhau,omitempty"``: Hdyhau records how the creator heard about Todoist.
- `Industry` (`string`) — tag ``json:"industry,omitempty"``: Industry is the workspace industry category.
- `IntendedTeamSize` (`string`) — tag ``json:"intended_team_size,omitempty"``: IntendedTeamSize is the intended team size bracket.
- `OnboardingFilterID` (`*int64`) — tag ``json:"onboarding_filter_id,omitempty"``: OnboardingFilterID is the onboarding filter ID.
- `OrganizationSize` (`string`) — tag ``json:"organization_size,omitempty"``: OrganizationSize is the organization size bracket.
- `Region` (`string`) — tag ``json:"region,omitempty"``: Region is the workspace region string.
- `TeamAcquisitionCohort` (`string`) — tag ``json:"team_acquisition_cohort,omitempty"``: TeamAcquisitionCohort is the team acquisition cohort label.
- `TypeOfWork` (`string`) — tag ``json:"type_of_work,omitempty"``: TypeOfWork is "projects", "processes", or "both".

**Métodos:**

```go
func (p PublicWorkspaceProperties) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *PublicWorkspaceProperties) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [PublicWorkspaceProperties] while preserving unknown fields.

#### `type QuickAddResponse` (struct)

```go
type QuickAddResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 task identifier.
	ID string `json:"id"`
	// UserID is the identifier of the user who owns the task.
	UserID string `json:"user_id"`
	// ProjectID is the identifier of the project containing the task.
	ProjectID string `json:"project_id"`
	// SectionID is the identifier of the section containing the task, if any.
	SectionID string `json:"section_id,omitempty"`
	// ParentID is the identifier of the parent task, if any.
	ParentID string `json:"parent_id,omitempty"`
	// Content is the parsed task title.
	Content string `json:"content"`
	// Description is the task description.
	Description string `json:"description"`
	// Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority Priority `json:"priority"`
	// Labels lists the parsed label names.
	Labels []string `json:"labels"`
	// Due holds the parsed due date, if any.
	Due *Due `json:"due,omitempty"`
	// Deadline holds the parsed deadline date, if any.
	Deadline *Deadline `json:"deadline,omitempty"`
	// Duration holds the parsed task duration, if any.
	Duration *Duration `json:"duration,omitempty"`
	// Checked reports whether the task is completed.
	Checked bool `json:"checked"`
	// ChildOrder is the sibling order.
	ChildOrder int `json:"child_order"`
	// DayOrder is the Today view order.
	DayOrder int `json:"day_order"`
	// OrderKey is the fractional indexing sort key, if present.
	OrderKey string `json:"order_key,omitempty"`
	// IsCollapsed reports whether subtasks are collapsed.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the task is deleted.
	IsDeleted bool `json:"is_deleted"`
	// NoteCount is the number of comments on the task.
	NoteCount int `json:"note_count"`
	// CompletedCount is the number of times a recurring task was completed.
	CompletedCount int `json:"completed_count"`
	// PostponedCount is the number of times the task was postponed.
	PostponedCount int `json:"postponed_count"`
	// AddedAt is the RFC 3339 creation timestamp.
	AddedAt string `json:"added_at,omitempty"`
	// UpdatedAt is the RFC 3339 last update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// CompletedAt is the RFC 3339 completion timestamp, if completed.
	CompletedAt string `json:"completed_at,omitempty"`
	// AddedByUID is the user ID that created the task.
	AddedByUID string `json:"added_by_uid,omitempty"`
	// AssignedByUID is the user ID that assigned the task.
	AssignedByUID string `json:"assigned_by_uid,omitempty"`
	// ResponsibleUID is the user ID assigned to complete the task.
	ResponsibleUID string `json:"responsible_uid,omitempty"`
	// CompletedByUID is the user ID that completed the task.
	CompletedByUID string `json:"completed_by_uid,omitempty"`
	// Attribution maps event types to attribution entries.
	Attribution map[string]AttributionEntry `json:"attribution,omitempty"`
	// Note holds the comment created alongside the task, when Note was provided.
	Note *Comment `json:"note,omitempty"`
	// Reminder holds the reminder created alongside the task, if any.
	Reminder *Reminder `json:"reminder,omitempty"`
	// Meta holds optional parser metadata returned when Meta=true.
	Meta json.RawMessage `json:"meta,omitempty"`
}
```

QuickAddResponse is the response returned by [TasksService.QuickAdd].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the opaque base32 task identifier.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the identifier of the user who owns the task.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the identifier of the project containing the task.
- `SectionID` (`string`) — tag ``json:"section_id,omitempty"``: SectionID is the identifier of the section containing the task, if any.
- `ParentID` (`string`) — tag ``json:"parent_id,omitempty"``: ParentID is the identifier of the parent task, if any.
- `Content` (`string`) — tag ``json:"content"``: Content is the parsed task title.
- `Description` (`string`) — tag ``json:"description"``: Description is the task description.
- `Priority` (`Priority`) — tag ``json:"priority"``: Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
- `Labels` (`[]string`) — tag ``json:"labels"``: Labels lists the parsed label names.
- `Due` (`*Due`) — tag ``json:"due,omitempty"``: Due holds the parsed due date, if any.
- `Deadline` (`*Deadline`) — tag ``json:"deadline,omitempty"``: Deadline holds the parsed deadline date, if any.
- `Duration` (`*Duration`) — tag ``json:"duration,omitempty"``: Duration holds the parsed task duration, if any.
- `Checked` (`bool`) — tag ``json:"checked"``: Checked reports whether the task is completed.
- `ChildOrder` (`int`) — tag ``json:"child_order"``: ChildOrder is the sibling order.
- `DayOrder` (`int`) — tag ``json:"day_order"``: DayOrder is the Today view order.
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey is the fractional indexing sort key, if present.
- `IsCollapsed` (`bool`) — tag ``json:"is_collapsed"``: IsCollapsed reports whether subtasks are collapsed.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the task is deleted.
- `NoteCount` (`int`) — tag ``json:"note_count"``: NoteCount is the number of comments on the task.
- `CompletedCount` (`int`) — tag ``json:"completed_count"``: CompletedCount is the number of times a recurring task was completed.
- `PostponedCount` (`int`) — tag ``json:"postponed_count"``: PostponedCount is the number of times the task was postponed.
- `AddedAt` (`string`) — tag ``json:"added_at,omitempty"``: AddedAt is the RFC 3339 creation timestamp.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt is the RFC 3339 last update timestamp.
- `CompletedAt` (`string`) — tag ``json:"completed_at,omitempty"``: CompletedAt is the RFC 3339 completion timestamp, if completed.
- `AddedByUID` (`string`) — tag ``json:"added_by_uid,omitempty"``: AddedByUID is the user ID that created the task.
- `AssignedByUID` (`string`) — tag ``json:"assigned_by_uid,omitempty"``: AssignedByUID is the user ID that assigned the task.
- `ResponsibleUID` (`string`) — tag ``json:"responsible_uid,omitempty"``: ResponsibleUID is the user ID assigned to complete the task.
- `CompletedByUID` (`string`) — tag ``json:"completed_by_uid,omitempty"``: CompletedByUID is the user ID that completed the task.
- `Attribution` (`map[string]AttributionEntry`) — tag ``json:"attribution,omitempty"``: Attribution maps event types to attribution entries.
- `Note` (`*Comment`) — tag ``json:"note,omitempty"``: Note holds the comment created alongside the task, when Note was provided.
- `Reminder` (`*Reminder`) — tag ``json:"reminder,omitempty"``: Reminder holds the reminder created alongside the task, if any.
- `Meta` (`json.RawMessage`) — tag ``json:"meta,omitempty"``: Meta holds optional parser metadata returned when Meta=true.

**Métodos:**

```go
func (q QuickAddResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes q while preserving any unknown JSON fields.

```go
func (q *QuickAddResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [QuickAddResponse] while preserving unknown fields.

#### `type RateLimit` (struct)

```go
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window
	// (RateLimit-Limit).
	Limit int
	// Remaining is the number of requests left in the current window
	// (RateLimit-Remaining).
	Remaining int
	// Reset is the duration until the current rate limit window resets
	// (RateLimit-Reset, in seconds).
	Reset time.Duration
	// Present reports whether at least one valid RateLimit-* header was
	// included in the response.
	Present bool
}
```

RateLimit holds quota metadata parsed from RateLimit-Limit,
RateLimit-Remaining, and RateLimit-Reset HTTP response headers.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of requests permitted in the current window
- `Remaining` (`int`): Remaining is the number of requests left in the current window
- `Reset` (`time.Duration`): Reset is the duration until the current rate limit window resets
- `Present` (`bool`): Present reports whether at least one valid RateLimit-* header was

#### `type RefreshTokenConfig` (struct)

```go
type RefreshTokenConfig struct {
	// TokenURL overrides the OAuth 2.0 token endpoint URL. Defaults to
	// "https://api.todoist.com/oauth/access_token" when empty.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret]. Required
	// unless AuthMethod is [OAuthClientAuthNone].
	ClientSecret Secret
	// AuthMethod selects how client credentials are sent. Defaults to
	// [OAuthClientAuthPost].
	AuthMethod OAuthClientAuthMethod
	// InitialToken is the starting OAuth 2.0 token (containing at least an
	// AccessToken or a RefreshToken).
	InitialToken Token
	// OnTokenRefresh is called with the newly rotated [Token] after every
	// successful refresh so the caller can persist the new refresh token.
	OnTokenRefresh func(Token)
	// HTTPClient is an optional HTTP client copied before use.
	HTTPClient *http.Client
	// Timeout is the maximum duration for each refresh request. Defaults to 30s.
	Timeout time.Duration
	// ExpirySkew is how early before expiry a cached token is proactively
	// refreshed. Defaults to 30s.
	ExpirySkew time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// Now returns the current time. Defaults to [time.Now].
	Now func() time.Time
}
```

RefreshTokenConfig configures a concurrent-safe rotating OAuth 2.0
[TokenSource] created by [RefreshTokenSource].

**Campos:**

- `TokenURL` (`string`): TokenURL overrides the OAuth 2.0 token endpoint URL. Defaults to
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier (required).
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret]. Required
- `AuthMethod` (`OAuthClientAuthMethod`): AuthMethod selects how client credentials are sent. Defaults to
- `InitialToken` (`Token`): InitialToken is the starting OAuth 2.0 token (containing at least an
- `OnTokenRefresh` (`func(Token)`): OnTokenRefresh is called with the newly rotated [Token] after every
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client copied before use.
- `Timeout` (`time.Duration`): Timeout is the maximum duration for each refresh request. Defaults to 30s.
- `ExpirySkew` (`time.Duration`): ExpirySkew is how early before expiry a cached token is proactively
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
- `Now` (`func() time.Time`): Now returns the current time. Defaults to [time.Now].

#### `type Reminder` (struct)

```go
type Reminder struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 reminder identifier.
	ID string `json:"id"`
	// ItemID is the task ID associated with the reminder.
	ItemID string `json:"item_id"`
	// NotifyUID is the user ID that receives the reminder.
	NotifyUID string `json:"notify_uid"`
	// Type is "absolute" or "relative".
	Type ReminderType `json:"type"`
	// Due holds the absolute due date/time for absolute reminders.
	Due *Due `json:"due,omitempty"`
	// MinuteOffset is the minutes before due time for relative reminders.
	MinuteOffset *int `json:"minute_offset,omitempty"`
	// IsUrgent reports whether this is an urgent reminder.
	IsUrgent bool `json:"is_urgent"`
	// IsDeleted reports whether the reminder has been deleted.
	IsDeleted bool `json:"is_deleted"`
}
```

Reminder represents a time-based Todoist reminder (NotificationSyncView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the opaque base32 reminder identifier.
- `ItemID` (`string`) — tag ``json:"item_id"``: ItemID is the task ID associated with the reminder.
- `NotifyUID` (`string`) — tag ``json:"notify_uid"``: NotifyUID is the user ID that receives the reminder.
- `Type` (`ReminderType`) — tag ``json:"type"``: Type is "absolute" or "relative".
- `Due` (`*Due`) — tag ``json:"due,omitempty"``: Due holds the absolute due date/time for absolute reminders.
- `MinuteOffset` (`*int`) — tag ``json:"minute_offset,omitempty"``: MinuteOffset is the minutes before due time for relative reminders.
- `IsUrgent` (`bool`) — tag ``json:"is_urgent"``: IsUrgent reports whether this is an urgent reminder.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the reminder has been deleted.

**Métodos:**

```go
func (r Reminder) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *Reminder) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Reminder] while preserving unknown JSON fields.

#### `type ReminderCreate` (struct)

```go
type ReminderCreate struct {
	// TaskID is the target task ID (required).
	TaskID string `json:"task_id"`
	// ReminderType is "absolute" or "relative".
	ReminderType ReminderType `json:"reminder_type,omitempty"`
	// Due sets the due date/time for absolute reminders.
	Due *ReminderDueInput `json:"due,omitempty"`
	// MinuteOffset sets the minutes before due time for relative reminders.
	MinuteOffset *int `json:"minute_offset,omitempty"`
	// NotifyUID overrides the user ID to notify.
	NotifyUID string `json:"notify_uid,omitempty"`
	// Service selects "email" or "push".
	Service ReminderServiceChannel `json:"service,omitempty"`
	// IsUrgent marks the reminder as urgent when true.
	IsUrgent *bool `json:"is_urgent,omitempty"`
}
```

ReminderCreate is the request body for [RemindersService.Create].

**Campos:**

- `TaskID` (`string`) — tag ``json:"task_id"``: TaskID is the target task ID (required).
- `ReminderType` (`ReminderType`) — tag ``json:"reminder_type,omitempty"``: ReminderType is "absolute" or "relative".
- `Due` (`*ReminderDueInput`) — tag ``json:"due,omitempty"``: Due sets the due date/time for absolute reminders.
- `MinuteOffset` (`*int`) — tag ``json:"minute_offset,omitempty"``: MinuteOffset sets the minutes before due time for relative reminders.
- `NotifyUID` (`string`) — tag ``json:"notify_uid,omitempty"``: NotifyUID overrides the user ID to notify.
- `Service` (`ReminderServiceChannel`) — tag ``json:"service,omitempty"``: Service selects "email" or "push".
- `IsUrgent` (`*bool`) — tag ``json:"is_urgent,omitempty"``: IsUrgent marks the reminder as urgent when true.

#### `type ReminderDueInput` (struct)

```go
type ReminderDueInput struct {
	// Date is the due date or date-time string.
	Date string `json:"date,omitempty"`
	// Timezone is the IANA timezone name for fixed-timezone reminders.
	Timezone string `json:"timezone,omitempty"`
	// String is the natural language due string.
	String string `json:"string,omitempty"`
	// Lang is the two-letter language code for String.
	Lang string `json:"lang,omitempty"`
	// IsRecurring indicates whether the reminder recurs.
	IsRecurring *bool `json:"is_recurring,omitempty"`
}
```

ReminderDueInput describes the due date object accepted when creating or
updating an absolute reminder (ReminderDueAttribute).

**Campos:**

- `Date` (`string`) — tag ``json:"date,omitempty"``: Date is the due date or date-time string.
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the IANA timezone name for fixed-timezone reminders.
- `String` (`string`) — tag ``json:"string,omitempty"``: String is the natural language due string.
- `Lang` (`string`) — tag ``json:"lang,omitempty"``: Lang is the two-letter language code for String.
- `IsRecurring` (`*bool`) — tag ``json:"is_recurring,omitempty"``: IsRecurring indicates whether the reminder recurs.

#### `type ReminderListOptions` (struct)

```go
type ReminderListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// TaskID optionally filters reminders for a specific task.
	TaskID string
}
```

ReminderListOptions configures [RemindersService.List] and
[LocationRemindersService.List].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `TaskID` (`string`): TaskID optionally filters reminders for a specific task.

#### `type ReminderServiceChannel` (named)

```go
type ReminderServiceChannel string
```

ReminderServiceChannel identifies the delivery channel for a reminder.

#### `type ReminderType` (named)

```go
type ReminderType string
```

ReminderType classifies a time-based reminder.

#### `type ReminderUpdate` (struct)

```go
type ReminderUpdate struct {
	// Due updates or clears the due date/time.
	Due Optional[ReminderDueInput] `json:"due,omitzero"`
	// MinuteOffset updates or clears the minute offset.
	MinuteOffset Optional[int] `json:"minute_offset,omitzero"`
	// NotifyUID updates or clears the notified user ID.
	NotifyUID Optional[string] `json:"notify_uid,omitzero"`
	// Service updates the delivery channel ("email" or "push").
	Service ReminderServiceChannel `json:"service,omitempty"`
	// IsUrgent updates whether the reminder is urgent.
	IsUrgent *bool `json:"is_urgent,omitempty"`
}
```

ReminderUpdate is the request body for [RemindersService.Update].

**Campos:**

- `Due` (`Optional[ReminderDueInput]`) — tag ``json:"due,omitzero"``: Due updates or clears the due date/time.
- `MinuteOffset` (`Optional[int]`) — tag ``json:"minute_offset,omitzero"``: MinuteOffset updates or clears the minute offset.
- `NotifyUID` (`Optional[string]`) — tag ``json:"notify_uid,omitzero"``: NotifyUID updates or clears the notified user ID.
- `Service` (`ReminderServiceChannel`) — tag ``json:"service,omitempty"``: Service updates the delivery channel ("email" or "push").
- `IsUrgent` (`*bool`) — tag ``json:"is_urgent,omitempty"``: IsUrgent updates whether the reminder is urgent.

#### `type RemindersService` (struct)

```go
type RemindersService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

RemindersService provides access to all 5 Todoist API v1 time-based reminder
endpoints.

**Métodos:**

```go
func (s *RemindersService) All(ctx context.Context, opts ReminderListOptions) iter.Seq2[Reminder, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ReminderListOptions`
- **Retornos:** `iter.Seq2[Reminder, error]`

All iterates over every time-based reminder across all pages.

```go
func (s *RemindersService) Create(ctx context.Context, params ReminderCreate) (Reminder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ReminderCreate`
- **Retornos:** `Reminder`, `*Response`, `error`

Create creates a time-based reminder (POST /api/v1/reminders). Never retries
automatically.

```go
func (s *RemindersService) Delete(ctx context.Context, reminderID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `reminderID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a time-based reminder
(DELETE /api/v1/reminders/{reminder_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *RemindersService) Get(ctx context.Context, reminderID string) (Reminder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `reminderID string`
- **Retornos:** `Reminder`, `*Response`, `error`

Get retrieves a time-based reminder by ID (GET /api/v1/reminders/{reminder_id}).

```go
func (s *RemindersService) List(ctx context.Context, opts ReminderListOptions) (Page[Reminder], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ReminderListOptions`
- **Retornos:** `Page[Reminder]`, `*Response`, `error`

List returns a single page of time-based reminders (GET /api/v1/reminders).

```go
func (s *RemindersService) Update(ctx context.Context, reminderID string, params ReminderUpdate) (Reminder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `reminderID string`, `params ReminderUpdate`
- **Retornos:** `Reminder`, `*Response`, `error`

Update modifies a time-based reminder (POST /api/v1/reminders/{reminder_id}).
Never retries automatically.

#### `type Response` (struct)

```go
type Response struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Header is a copy of the HTTP response headers.
	Header http.Header
	// RequestID is the request identifier returned by the server, if present.
	RequestID string
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
}
```

Response holds metadata returned by an HTTP call to the Todoist API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Header` (`http.Header`): Header is a copy of the HTTP response headers.
- `RequestID` (`string`): RequestID is the request identifier returned by the server, if present.
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from RateLimit-* response headers.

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

RetryPolicy configures automatic retries for transient failures on safe
read-only requests and UUID-backed Sync batches.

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

#### `type RevokeAccessTokenParams` (struct)

```go
type RevokeAccessTokenParams struct {
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret] (required).
	ClientSecret Secret
	// AccessToken is the OAuth 2.0 access token to revoke wrapped in [Secret] (required).
	AccessToken Secret
}
```

RevokeAccessTokenParams configures [AuthorizationService.RevokeAccessToken]
(DELETE /api/v1/access_tokens).

**Campos:**

- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier (required).
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret] (required).
- `AccessToken` (`Secret`): AccessToken is the OAuth 2.0 access token to revoke wrapped in [Secret] (required).

#### `type RevokeTokenRequest` (struct)

```go
type RevokeTokenRequest struct {
	// Token is the access or refresh token to revoke, wrapped in [Secret] (required).
	Token Secret `json:"token"`
	// TokenTypeHint optionally hints "access_token" or "refresh_token".
	TokenTypeHint string `json:"token_type_hint,omitempty"`
}
```

RevokeTokenRequest is the request body for [AuthorizationService.Revoke]
(POST /api/v1/revoke, RFC 7009).

**Campos:**

- `Token` (`Secret`) — tag ``json:"token"``: Token is the access or refresh token to revoke, wrapped in [Secret] (required).
- `TokenTypeHint` (`string`) — tag ``json:"token_type_hint,omitempty"``: TokenTypeHint optionally hints "access_token" or "refresh_token".

#### `type RoleView` (struct)

```go
type RoleView struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Name is the role name (e.g., "ADMIN", "READ_WRITE", "MEMBER").
	Name string `json:"name"`
	// Actions lists the actions permitted for this role.
	Actions []ActionView `json:"actions"`
}
```

RoleView maps a collaborator or workspace role to its permitted actions.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Name` (`string`) — tag ``json:"name"``: Name is the role name (e.g., "ADMIN", "READ_WRITE", "MEMBER").
- `Actions` (`[]ActionView`) — tag ``json:"actions"``: Actions lists the actions permitted for this role.

**Métodos:**

```go
func (r RoleView) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *RoleView) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [RoleView] while preserving unknown fields.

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

#### `type Section` (struct)

```go
type Section struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 section identifier.
	ID string `json:"id"`
	// UserID is the identifier of the section owner.
	UserID string `json:"user_id"`
	// ProjectID is the identifier of the parent project.
	ProjectID string `json:"project_id"`
	// Name is the section title.
	Name string `json:"name"`
	// Description is the optional section description.
	Description string `json:"description,omitempty"`
	// SectionOrder is the integer section position returned by Sync/import views.
	SectionOrder int `json:"section_order,omitempty"`
	// OrderKey is the fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
	// IsArchived reports whether the section is archived.
	IsArchived bool `json:"is_archived"`
	// IsCollapsed reports whether the section is collapsed in the UI.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the section is deleted.
	IsDeleted bool `json:"is_deleted"`
	// AddedAt is the RFC 3339 creation timestamp.
	AddedAt string `json:"added_at"`
	// UpdatedAt is the RFC 3339 last update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// ArchivedAt is the RFC 3339 archive timestamp, if archived.
	ArchivedAt string `json:"archived_at,omitempty"`
}
```

Section represents a project section returned by Todoist API v1 endpoints.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the opaque base32 section identifier.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the identifier of the section owner.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the identifier of the parent project.
- `Name` (`string`) — tag ``json:"name"``: Name is the section title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional section description.
- `SectionOrder` (`int`) — tag ``json:"section_order,omitempty"``: SectionOrder is the integer section position returned by Sync/import views.
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey is the fractional indexing sort key.
- `IsArchived` (`bool`) — tag ``json:"is_archived"``: IsArchived reports whether the section is archived.
- `IsCollapsed` (`bool`) — tag ``json:"is_collapsed"``: IsCollapsed reports whether the section is collapsed in the UI.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the section is deleted.
- `AddedAt` (`string`) — tag ``json:"added_at"``: AddedAt is the RFC 3339 creation timestamp.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt is the RFC 3339 last update timestamp.
- `ArchivedAt` (`string`) — tag ``json:"archived_at,omitempty"``: ArchivedAt is the RFC 3339 archive timestamp, if archived.

**Métodos:**

```go
func (s Section) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes s while preserving any unknown JSON fields.

```go
func (s *Section) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Section] while preserving unknown JSON fields.

#### `type SectionArchivedOptions` (struct)

```go
type SectionArchivedOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// ProjectID is the project ID whose archived sections are listed (required).
	ProjectID string
	// LastSeenID is an optional pagination marker from a previous call.
	LastSeenID string
}
```

SectionArchivedOptions configures [SectionsService.ListArchived].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `ProjectID` (`string`): ProjectID is the project ID whose archived sections are listed (required).
- `LastSeenID` (`string`): LastSeenID is an optional pagination marker from a previous call.

#### `type SectionArchivedResponse` (struct)

```go
type SectionArchivedResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Sections contains the archived sections in this page.
	Sections []Section `json:"sections"`
	// CompletedInfo reports completed task counts per archived section.
	CompletedInfo []SectionCompletedInfo `json:"completed_info,omitempty"`
	// HasMore reports whether more archived sections exist.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total is the total number of archived sections.
	Total int `json:"total"`
}
```

SectionArchivedResponse is returned by [SectionsService.ListArchived].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Sections` (`[]Section`) — tag ``json:"sections"``: Sections contains the archived sections in this page.
- `CompletedInfo` (`[]SectionCompletedInfo`) — tag ``json:"completed_info,omitempty"``: CompletedInfo reports completed task counts per archived section.
- `HasMore` (`bool`) — tag ``json:"has_more"``: HasMore reports whether more archived sections exist.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque pagination cursor for the next page.
- `Total` (`int`) — tag ``json:"total"``: Total is the total number of archived sections.

**Métodos:**

```go
func (r SectionArchivedResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *SectionArchivedResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [SectionArchivedResponse] while preserving unknown fields.

#### `type SectionCompletedInfo` (struct)

```go
type SectionCompletedInfo struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// SectionID is the archived section ID.
	SectionID string `json:"section_id"`
	// CompletedItems is the number of completed tasks in the section.
	CompletedItems int `json:"completed_items"`
}
```

SectionCompletedInfo reports completed task counts for an archived section.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `SectionID` (`string`) — tag ``json:"section_id"``: SectionID is the archived section ID.
- `CompletedItems` (`int`) — tag ``json:"completed_items"``: CompletedItems is the number of completed tasks in the section.

**Métodos:**

```go
func (c SectionCompletedInfo) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *SectionCompletedInfo) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [SectionCompletedInfo] while preserving unknown fields.

#### `type SectionCreate` (struct)

```go
type SectionCreate struct {
	// Name is the section name (required).
	Name string `json:"name"`
	// ProjectID is the parent project ID (required).
	ProjectID string `json:"project_id"`
	// Description is an optional section description.
	Description string `json:"description,omitempty"`
	// OrderKey is an optional fractional indexing sort key.
	OrderKey string `json:"order_key,omitempty"`
}
```

SectionCreate is the request body for [SectionsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the section name (required).
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the parent project ID (required).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional section description.
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey is an optional fractional indexing sort key.

#### `type SectionGetOptions` (struct)

```go
type SectionGetOptions struct {
	// PublicKey is an optional public project sharing key.
	PublicKey string
}
```

SectionGetOptions configures optional query parameters for
[SectionsService.Get].

**Campos:**

- `PublicKey` (`string`): PublicKey is an optional public project sharing key.

#### `type SectionListOptions` (struct)

```go
type SectionListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// ProjectID optionally filters sections by project ID.
	ProjectID string
	// WorkspaceID optionally filters sections by workspace ID.
	WorkspaceID *int64
	// PublicKey is an optional public project sharing key.
	PublicKey string
}
```

SectionListOptions configures [SectionsService.List] and
[SectionsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `ProjectID` (`string`): ProjectID optionally filters sections by project ID.
- `WorkspaceID` (`*int64`): WorkspaceID optionally filters sections by workspace ID.
- `PublicKey` (`string`): PublicKey is an optional public project sharing key.

#### `type SectionSearchOptions` (struct)

```go
type SectionSearchOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Query is the search text (required).
	Query string
	// ProjectID optionally restricts search to a project.
	ProjectID string
	// WorkspaceID optionally restricts search to a workspace.
	WorkspaceID *int64
}
```

SectionSearchOptions configures [SectionsService.Search].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `Query` (`string`): Query is the search text (required).
- `ProjectID` (`string`): ProjectID optionally restricts search to a project.
- `WorkspaceID` (`*int64`): WorkspaceID optionally restricts search to a workspace.

#### `type SectionUpdate` (struct)

```go
type SectionUpdate struct {
	// Name updates the section name.
	Name Optional[string] `json:"name,omitzero"`
	// Description updates or clears the section description.
	Description Optional[string] `json:"description,omitzero"`
	// IsCollapsed updates whether the section is collapsed.
	IsCollapsed Optional[bool] `json:"is_collapsed,omitzero"`
	// OrderKey updates the fractional indexing sort key.
	OrderKey Optional[string] `json:"order_key,omitzero"`
}
```

SectionUpdate is the request body for [SectionsService.Update].

**Campos:**

- `Name` (`Optional[string]`) — tag ``json:"name,omitzero"``: Name updates the section name.
- `Description` (`Optional[string]`) — tag ``json:"description,omitzero"``: Description updates or clears the section description.
- `IsCollapsed` (`Optional[bool]`) — tag ``json:"is_collapsed,omitzero"``: IsCollapsed updates whether the section is collapsed.
- `OrderKey` (`Optional[string]`) — tag ``json:"order_key,omitzero"``: OrderKey updates the fractional indexing sort key.

#### `type SectionsService` (struct)

```go
type SectionsService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

SectionsService provides access to all 9 Todoist API v1 section endpoints.

**Métodos:**

```go
func (s *SectionsService) All(ctx context.Context, opts SectionListOptions) iter.Seq2[Section, error]
```

- **Parâmetros:** `ctx context.Context`, `opts SectionListOptions`
- **Retornos:** `iter.Seq2[Section, error]`

All iterates over every active section matching opts across all pages.

```go
func (s *SectionsService) Archive(ctx context.Context, sectionID string) (Section, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sectionID string`
- **Retornos:** `Section`, `*Response`, `error`

Archive archives a section (POST /api/v1/sections/{section_id}/archive).
Never retries automatically.

```go
func (s *SectionsService) Create(ctx context.Context, params SectionCreate) (Section, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params SectionCreate`
- **Retornos:** `Section`, `*Response`, `error`

Create creates a new section (POST /api/v1/sections). Never retries
automatically.

```go
func (s *SectionsService) Delete(ctx context.Context, sectionID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sectionID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a section and its tasks
(DELETE /api/v1/sections/{section_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *SectionsService) Get(ctx context.Context, sectionID string, opts ...SectionGetOptions) (Section, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sectionID string`, `opts ...SectionGetOptions`
- **Retornos:** `Section`, `*Response`, `error`

Get retrieves a section by ID (GET /api/v1/sections/{section_id}).

```go
func (s *SectionsService) List(ctx context.Context, opts SectionListOptions) (Page[Section], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SectionListOptions`
- **Retornos:** `Page[Section]`, `*Response`, `error`

List returns a single page of active sections (GET /api/v1/sections).

```go
func (s *SectionsService) ListArchived(ctx context.Context, opts SectionArchivedOptions) (SectionArchivedResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SectionArchivedOptions`
- **Retornos:** `SectionArchivedResponse`, `*Response`, `error`

ListArchived returns archived sections for a project
(GET /api/v1/sections/archived).

```go
func (s *SectionsService) Search(ctx context.Context, opts SectionSearchOptions) (Page[Section], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SectionSearchOptions`
- **Retornos:** `Page[Section]`, `*Response`, `error`

Search searches sections by name (GET /api/v1/sections/search).

```go
func (s *SectionsService) Unarchive(ctx context.Context, sectionID string) (Section, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sectionID string`
- **Retornos:** `Section`, `*Response`, `error`

Unarchive restores an archived section
(POST /api/v1/sections/{section_id}/unarchive). Never retries automatically.

```go
func (s *SectionsService) Update(ctx context.Context, sectionID string, params SectionUpdate) (Section, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sectionID string`, `params SectionUpdate`
- **Retornos:** `Section`, `*Response`, `error`

Update modifies a section (POST /api/v1/sections/{section_id}). Never
retries automatically.

#### `type SharedLabelListOptions` (struct)

```go
type SharedLabelListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// OmitPersonal excludes personal labels from the shared label list when true.
	OmitPersonal *bool
}
```

SharedLabelListOptions configures [LabelsService.ListShared].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `OmitPersonal` (`*bool`): OmitPersonal excludes personal labels from the shared label list when true.

#### `type SharedLabelRemove` (struct)

```go
type SharedLabelRemove struct {
	// Name is the shared label name to remove from all active tasks (required).
	Name string `json:"name"`
}
```

SharedLabelRemove is the request body for [LabelsService.RemoveShared].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the shared label name to remove from all active tasks (required).

#### `type SharedLabelRename` (struct)

```go
type SharedLabelRename struct {
	// Name is the current shared label name (required).
	Name string `json:"name"`
	// NewName is the replacement shared label name (required).
	NewName string `json:"new_name"`
}
```

SharedLabelRename is the request body for [LabelsService.RenameShared].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the current shared label name (required).
- `NewName` (`string`) — tag ``json:"new_name"``: NewName is the replacement shared label name (required).

#### `type StatusOKResponse` (struct)

```go
type StatusOKResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Status is "ok".
	Status string `json:"status"`
}
```

StatusOKResponse is returned by endpoints responding with {"status": "ok"}.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Status` (`string`) — tag ``json:"status"``: Status is "ok".

**Métodos:**

```go
func (s StatusOKResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes s while preserving any unknown JSON fields.

```go
func (s *StatusOKResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [StatusOKResponse] while preserving unknown fields.

#### `type StreakInfo` (struct)

```go
type StreakInfo struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Count is the length of the streak.
	Count int `json:"count"`
	// Start is the streak start date.
	Start string `json:"start,omitempty"`
	// End is the streak end date.
	End string `json:"end,omitempty"`
}
```

StreakInfo describes a daily or weekly goal streak.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Count` (`int`) — tag ``json:"count"``: Count is the length of the streak.
- `Start` (`string`) — tag ``json:"start,omitempty"``: Start is the streak start date.
- `End` (`string`) — tag ``json:"end,omitempty"``: End is the streak end date.

**Métodos:**

```go
func (s StreakInfo) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes s while preserving any unknown JSON fields.

```go
func (s *StreakInfo) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [StreakInfo] while preserving unknown fields.

#### `type SubscriptionInfo` (struct)

```go
type SubscriptionInfo struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Plan is "free", "pro", "pro_gifted", or "pro_legacy".
	Plan string `json:"plan"`
	// Status is "none", "autorenew", "canceled", "expired", "trial", or "trial_canceled".
	Status string `json:"status"`
	// ActivationMethod is "stripe", "appstore", "playstore", "teams", or "manual".
	ActivationMethod string `json:"activation_method"`
	// ExpirationDate is the subscription expiration timestamp, if any.
	ExpirationDate string `json:"expiration_date,omitempty"`
	// HasBillingPortal reports whether a billing portal URL is available.
	HasBillingPortal bool `json:"has_billing_portal"`
	// BillingPortalURL is the billing portal URL, if available.
	BillingPortalURL string `json:"billing_portal_url,omitempty"`
	// HasBillingPortalSwitchToAnnual reports whether an annual switch URL exists.
	HasBillingPortalSwitchToAnnual bool `json:"has_billing_portal_switch_to_annual"`
	// BillingPortalSwitchToAnnualURL is the URL to switch to annual billing.
	BillingPortalSwitchToAnnualURL string `json:"billing_portal_switch_to_annual_url,omitempty"`
	// HasSwitchLegacyToCurrent reports whether legacy-to-current switch is available.
	HasSwitchLegacyToCurrent bool `json:"has_switch_legacy_to_current"`
	// InvoiceCreditBalance maps ISO 4217 currency codes to credit balances in
	// smallest integer currency units (cents).
	InvoiceCreditBalance map[string]int64 `json:"invoice_credit_balance,omitempty"`
	// PlanPrice holds the active plan price, when known.
	PlanPrice *PlanPrice `json:"plan_price,omitempty"`
}
```

SubscriptionInfo describes the user's current Todoist subscription status.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Plan` (`string`) — tag ``json:"plan"``: Plan is "free", "pro", "pro_gifted", or "pro_legacy".
- `Status` (`string`) — tag ``json:"status"``: Status is "none", "autorenew", "canceled", "expired", "trial", or "trial_canceled".
- `ActivationMethod` (`string`) — tag ``json:"activation_method"``: ActivationMethod is "stripe", "appstore", "playstore", "teams", or "manual".
- `ExpirationDate` (`string`) — tag ``json:"expiration_date,omitempty"``: ExpirationDate is the subscription expiration timestamp, if any.
- `HasBillingPortal` (`bool`) — tag ``json:"has_billing_portal"``: HasBillingPortal reports whether a billing portal URL is available.
- `BillingPortalURL` (`string`) — tag ``json:"billing_portal_url,omitempty"``: BillingPortalURL is the billing portal URL, if available.
- `HasBillingPortalSwitchToAnnual` (`bool`) — tag ``json:"has_billing_portal_switch_to_annual"``: HasBillingPortalSwitchToAnnual reports whether an annual switch URL exists.
- `BillingPortalSwitchToAnnualURL` (`string`) — tag ``json:"billing_portal_switch_to_annual_url,omitempty"``: BillingPortalSwitchToAnnualURL is the URL to switch to annual billing.
- `HasSwitchLegacyToCurrent` (`bool`) — tag ``json:"has_switch_legacy_to_current"``: HasSwitchLegacyToCurrent reports whether legacy-to-current switch is available.
- `InvoiceCreditBalance` (`map[string]int64`) — tag ``json:"invoice_credit_balance,omitempty"``: InvoiceCreditBalance maps ISO 4217 currency codes to credit balances in
- `PlanPrice` (`*PlanPrice`) — tag ``json:"plan_price,omitempty"``: PlanPrice holds the active plan price, when known.

**Métodos:**

```go
func (s SubscriptionInfo) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes s while preserving any unknown JSON fields.

```go
func (s *SubscriptionInfo) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [SubscriptionInfo] while preserving unknown fields.

#### `type SyncCommand` (struct)

```go
type SyncCommand struct {
	// Type is the Sync command name (for example, "item_add", "project_add",
	// "filter_add", "item_delete").
	Type string `json:"type"`
	// UUID is the client-generated idempotency UUID. If left empty when calling
	// [SyncService.Do], the SDK generates one once before sending and reuses it
	// on retries.
	UUID string `json:"uuid"`
	// TempID is an optional client-generated temporary ID for creation commands
	// that subsequent commands in the same batch may reference. Resolved real
	// IDs are returned in [SyncResponse.TempIDMapping].
	TempID string `json:"temp_id,omitempty"`
	// Args holds the command-specific parameter object.
	Args map[string]any `json:"args"`
}
```

SyncCommand represents a single command executed inside a POST /api/v1/sync
batch. Each command carries a stable UUID generated once and reused across
network retries so Todoist's 14-day idempotency window prevents duplicate
execution.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the Sync command name (for example, "item_add", "project_add",
- `UUID` (`string`) — tag ``json:"uuid"``: UUID is the client-generated idempotency UUID. If left empty when calling
- `TempID` (`string`) — tag ``json:"temp_id,omitempty"``: TempID is an optional client-generated temporary ID for creation commands
- `Args` (`map[string]any`) — tag ``json:"args"``: Args holds the command-specific parameter object.

**Construtores:**

```go
func NewSyncCommand(cmdType string, args map[string]any) (SyncCommand, error)
```

- **Parâmetros:** `cmdType string`, `args map[string]any`
- **Retornos:** `SyncCommand`, `error`

NewSyncCommand constructs a [SyncCommand] with a fresh UUID v4.

```go
func NewSyncCreateCommand(cmdType string, args map[string]any) (SyncCommand, error)
```

- **Parâmetros:** `cmdType string`, `args map[string]any`
- **Retornos:** `SyncCommand`, `error`

NewSyncCreateCommand constructs a creation [SyncCommand] with fresh UUID v4
values for both UUID and TempID.

```go
func SyncFilterAdd(name, query string, extra map[string]any) (SyncCommand, error)
```

- **Parâmetros:** `name string`, `query string`, `extra map[string]any`
- **Retornos:** `SyncCommand`, `error`

SyncFilterAdd builds a "filter_add" creation command with fresh UUID and
TempID (filters cannot be created via REST v1).

```go
func SyncFilterDelete(id string) (SyncCommand, error)
```

- **Parâmetros:** `id string`
- **Retornos:** `SyncCommand`, `error`

SyncFilterDelete builds a "filter_delete" command with a fresh UUID.

Destructive command: permanently deletes the filter when executed via Sync.

```go
func SyncFilterUpdate(id string, updates map[string]any) (SyncCommand, error)
```

- **Parâmetros:** `id string`, `updates map[string]any`
- **Retornos:** `SyncCommand`, `error`

SyncFilterUpdate builds a "filter_update" command with a fresh UUID.

```go
func SyncItemAdd(args map[string]any) (SyncCommand, error)
```

- **Parâmetros:** `args map[string]any`
- **Retornos:** `SyncCommand`, `error`

SyncItemAdd builds an "item_add" creation command with fresh UUID and TempID.

```go
func SyncItemComplete(id string) (SyncCommand, error)
```

- **Parâmetros:** `id string`
- **Retornos:** `SyncCommand`, `error`

SyncItemComplete builds an "item_complete" command with a fresh UUID.

```go
func SyncItemDelete(id string) (SyncCommand, error)
```

- **Parâmetros:** `id string`
- **Retornos:** `SyncCommand`, `error`

SyncItemDelete builds an "item_delete" command with a fresh UUID.

Destructive command: permanently deletes the task when executed via Sync.

```go
func SyncItemUpdate(args map[string]any) (SyncCommand, error)
```

- **Parâmetros:** `args map[string]any`
- **Retornos:** `SyncCommand`, `error`

SyncItemUpdate builds an "item_update" command with a fresh UUID.

```go
func SyncProjectAdd(args map[string]any) (SyncCommand, error)
```

- **Parâmetros:** `args map[string]any`
- **Retornos:** `SyncCommand`, `error`

SyncProjectAdd builds a "project_add" creation command with fresh UUID and
TempID.

```go
func SyncProjectDelete(id string) (SyncCommand, error)
```

- **Parâmetros:** `id string`
- **Retornos:** `SyncCommand`, `error`

SyncProjectDelete builds a "project_delete" command with a fresh UUID.

Destructive command: permanently deletes the project and its tasks when
executed via Sync.

```go
func SyncShareProject(projectID, email string) (SyncCommand, error)
```

- **Parâmetros:** `projectID string`, `email string`
- **Retornos:** `SyncCommand`, `error`

SyncShareProject builds a "share_project" command with a fresh UUID.

External side effect: sends a project sharing invitation email to another
person when executed via Sync.

#### `type SyncCommandError` (struct)

```go
type SyncCommandError struct {
	// UUID is the command UUID that failed.
	UUID string `json:"-"`
	// ErrorMessage is the human-readable error string.
	ErrorMessage string `json:"error"`
	// ErrorCode is the numeric Todoist error code.
	ErrorCode int `json:"error_code"`
	// ErrorTag is the symbolic Todoist error tag.
	ErrorTag string `json:"error_tag"`
	// HTTPCode is the logical HTTP status code for this command.
	HTTPCode int `json:"http_code"`
	// ErrorExtra holds optional structured metadata.
	ErrorExtra json.RawMessage `json:"error_extra,omitempty"`
}
```

SyncCommandError describes a per-command failure reported inside
[SyncResponse.SyncStatus] when a Sync batch returns HTTP 200 OK.

**Campos:**

- `UUID` (`string`) — tag ``json:"-"``: UUID is the command UUID that failed.
- `ErrorMessage` (`string`) — tag ``json:"error"``: ErrorMessage is the human-readable error string.
- `ErrorCode` (`int`) — tag ``json:"error_code"``: ErrorCode is the numeric Todoist error code.
- `ErrorTag` (`string`) — tag ``json:"error_tag"``: ErrorTag is the symbolic Todoist error tag.
- `HTTPCode` (`int`) — tag ``json:"http_code"``: HTTPCode is the logical HTTP status code for this command.
- `ErrorExtra` (`json.RawMessage`) — tag ``json:"error_extra,omitempty"``: ErrorExtra holds optional structured metadata.

#### `type SyncError` (struct)

```go
type SyncError struct {
	// Failed lists the failed commands sorted by UUID.
	Failed []SyncCommandError
}
```

SyncError is returned by [SyncService.Do] whenever one or more commands in
sync_status did not succeed with "ok". It matches [ErrSyncPartialFailure]
via [errors.Is].

**Campos:**

- `Failed` (`[]SyncCommandError`): Failed lists the failed commands sorted by UUID.

**Métodos:**

```go
func (e *SyncError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

```go
func (e *SyncError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target is [ErrSyncPartialFailure].

#### `type SyncRequest` (struct)

```go
type SyncRequest struct {
	// SyncToken is "*" for a full sync, a previous [SyncResponse.SyncToken] for
	// an incremental sync, or empty for write-only command batches.
	SyncToken string
	// ResourceTypes lists resource types to read (for example, ["all"] or
	// ["projects", "items", "sections", "labels", "filters"]).
	ResourceTypes []string
	// Commands holds up to 100 commands to execute in order. Each command
	// receives a stable UUID before sending so retries remain idempotent.
	Commands []SyncCommand
}
```

SyncRequest configures a POST /api/v1/sync call for full or incremental
resource reads and/or batched command writes (at most 100 commands).

**Campos:**

- `SyncToken` (`string`): SyncToken is "*" for a full sync, a previous [SyncResponse.SyncToken] for
- `ResourceTypes` (`[]string`): ResourceTypes lists resource types to read (for example, ["all"] or
- `Commands` (`[]SyncCommand`): Commands holds up to 100 commands to execute in order. Each command

#### `type SyncResponse` (struct)

```go
type SyncResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip
	// (including resource types not modeled as dedicated fields, such as
	// live_notifications, user_settings, or view_options).
	ExtraFields
	// SyncToken is the new incremental sync cursor to save for the next sync.
	SyncToken string `json:"sync_token"`
	// FullSync reports whether the response represents a full state snapshot.
	FullSync bool `json:"full_sync"`
	// TempIDMapping maps client-generated command temp_ids to server-assigned IDs.
	TempIDMapping map[string]string `json:"temp_id_mapping,omitempty"`
	// SyncStatus maps each command UUID to either `"ok"` or an error JSON object.
	SyncStatus map[string]json.RawMessage `json:"sync_status,omitempty"`
	// Projects holds synced projects when requested.
	Projects []Project `json:"projects,omitempty"`
	// Items holds synced tasks when requested.
	Items []Task `json:"items,omitempty"`
	// Sections holds synced sections when requested.
	Sections []Section `json:"sections,omitempty"`
	// Labels holds synced labels when requested.
	Labels []Label `json:"labels,omitempty"`
	// Filters holds synced filters when requested.
	Filters []Filter `json:"filters,omitempty"`
	// Notes holds synced task comments when requested.
	Notes []Comment `json:"notes,omitempty"`
	// ProjectNotes holds synced project comments when requested.
	ProjectNotes []Comment `json:"project_notes,omitempty"`
	// Reminders holds synced time-based reminders when requested.
	Reminders []Reminder `json:"reminders,omitempty"`
	// Folders holds synced workspace folders when requested.
	Folders []Folder `json:"folders,omitempty"`
	// Workspaces holds synced workspaces when requested.
	Workspaces []Workspace `json:"workspaces,omitempty"`
	// User holds the synced user profile when requested.
	User *User `json:"user,omitempty"`
}
```

SyncResponse is returned by [SyncService.Do] (POST /api/v1/sync).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip
- `SyncToken` (`string`) — tag ``json:"sync_token"``: SyncToken is the new incremental sync cursor to save for the next sync.
- `FullSync` (`bool`) — tag ``json:"full_sync"``: FullSync reports whether the response represents a full state snapshot.
- `TempIDMapping` (`map[string]string`) — tag ``json:"temp_id_mapping,omitempty"``: TempIDMapping maps client-generated command temp_ids to server-assigned IDs.
- `SyncStatus` (`map[string]json.RawMessage`) — tag ``json:"sync_status,omitempty"``: SyncStatus maps each command UUID to either `"ok"` or an error JSON object.
- `Projects` (`[]Project`) — tag ``json:"projects,omitempty"``: Projects holds synced projects when requested.
- `Items` (`[]Task`) — tag ``json:"items,omitempty"``: Items holds synced tasks when requested.
- `Sections` (`[]Section`) — tag ``json:"sections,omitempty"``: Sections holds synced sections when requested.
- `Labels` (`[]Label`) — tag ``json:"labels,omitempty"``: Labels holds synced labels when requested.
- `Filters` (`[]Filter`) — tag ``json:"filters,omitempty"``: Filters holds synced filters when requested.
- `Notes` (`[]Comment`) — tag ``json:"notes,omitempty"``: Notes holds synced task comments when requested.
- `ProjectNotes` (`[]Comment`) — tag ``json:"project_notes,omitempty"``: ProjectNotes holds synced project comments when requested.
- `Reminders` (`[]Reminder`) — tag ``json:"reminders,omitempty"``: Reminders holds synced time-based reminders when requested.
- `Folders` (`[]Folder`) — tag ``json:"folders,omitempty"``: Folders holds synced workspace folders when requested.
- `Workspaces` (`[]Workspace`) — tag ``json:"workspaces,omitempty"``: Workspaces holds synced workspaces when requested.
- `User` (`*User`) — tag ``json:"user,omitempty"``: User holds the synced user profile when requested.

**Métodos:**

```go
func (r SyncResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r SyncResponse) ResolveTempID(tempID string) (string, bool)
```

- **Parâmetros:** `tempID string`
- **Retornos:** `string`, `bool`

ResolveTempID returns the server-assigned ID mapped from tempID and true, or
empty string and false if tempID is not in TempIDMapping.

```go
func (r *SyncResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [SyncResponse] while preserving unknown JSON fields.

#### `type SyncService` (struct)

```go
type SyncService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

SyncService provides access to POST /api/v1/sync (documented separately from
openapi.json at https://developer.todoist.com/api/v1/sync/overview.md).

**Métodos:**

```go
func (s *SyncService) Do(ctx context.Context, req SyncRequest) (SyncResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `req SyncRequest`
- **Retornos:** `SyncResponse`, `*Response`, `error`

Do executes a POST /api/v1/sync request.

Validation and retries:
  - Rejects batches with more than [MaxSyncCommands] (100) commands before
    making any HTTP call.
  - Generates a stable UUID v4 for any command whose UUID is empty and reuses
    that exact UUID across network retries, making the batch idempotent under
    Todoist's 14-day UUID deduplication window.
  - Inspects every entry in sync_status: if any command did not return "ok",
    Do returns both the populated [SyncResponse] and a [*SyncError] matching
    [ErrSyncPartialFailure] so partial success never looks like full success.

#### `type Task` (struct)

```go
type Task struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the opaque base32 task identifier.
	ID string `json:"id"`
	// UserID is the identifier of the user who owns the task.
	UserID string `json:"user_id"`
	// ProjectID is the identifier of the project containing the task.
	ProjectID string `json:"project_id"`
	// SectionID is the identifier of the section containing the task, if any.
	SectionID string `json:"section_id,omitempty"`
	// ParentID is the identifier of the parent task, if this is a subtask.
	ParentID string `json:"parent_id,omitempty"`
	// Content is the task title (supports Markdown links).
	Content string `json:"content"`
	// Description is the extended task description.
	Description string `json:"description"`
	// Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority Priority `json:"priority"`
	// Labels lists the label names attached to the task.
	Labels []string `json:"labels"`
	// Due holds the due date in one of Todoist's three formats, if set.
	Due *Due `json:"due,omitempty"`
	// Deadline holds the fixed target deadline date, if set.
	Deadline *Deadline `json:"deadline,omitempty"`
	// Duration holds the estimated task duration, if set.
	Duration *Duration `json:"duration,omitempty"`
	// Checked reports whether the task is completed.
	Checked bool `json:"checked"`
	// ChildOrder is the position among sibling tasks.
	ChildOrder int `json:"child_order"`
	// DayOrder is the position in the Today view.
	DayOrder int `json:"day_order"`
	// OrderKey is the fractional indexing sort key, if present.
	OrderKey string `json:"order_key,omitempty"`
	// IsCollapsed reports whether subtasks are collapsed in the UI.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the task has been deleted.
	IsDeleted bool `json:"is_deleted"`
	// NoteCount is the number of comments on the task.
	NoteCount int `json:"note_count"`
	// CompletedCount is the number of times a recurring task was completed.
	CompletedCount int `json:"completed_count"`
	// PostponedCount is the number of times the task was postponed.
	PostponedCount int `json:"postponed_count"`
	// AddedAt is the RFC 3339 creation timestamp.
	AddedAt string `json:"added_at,omitempty"`
	// UpdatedAt is the RFC 3339 last update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// CompletedAt is the RFC 3339 completion timestamp, if completed.
	CompletedAt string `json:"completed_at,omitempty"`
	// AddedByUID is the user ID that created the task.
	AddedByUID string `json:"added_by_uid,omitempty"`
	// AssignedByUID is the user ID that assigned the task.
	AssignedByUID string `json:"assigned_by_uid,omitempty"`
	// ResponsibleUID is the user ID assigned to complete the task.
	ResponsibleUID string `json:"responsible_uid,omitempty"`
	// CompletedByUID is the user ID that completed the task.
	CompletedByUID string `json:"completed_by_uid,omitempty"`
	// Attribution maps event types to actor/principal attribution entries.
	Attribution map[string]AttributionEntry `json:"attribution,omitempty"`
}
```

Task represents a Todoist task returned by API v1 endpoints (ItemSyncView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the opaque base32 task identifier.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the identifier of the user who owns the task.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the identifier of the project containing the task.
- `SectionID` (`string`) — tag ``json:"section_id,omitempty"``: SectionID is the identifier of the section containing the task, if any.
- `ParentID` (`string`) — tag ``json:"parent_id,omitempty"``: ParentID is the identifier of the parent task, if this is a subtask.
- `Content` (`string`) — tag ``json:"content"``: Content is the task title (supports Markdown links).
- `Description` (`string`) — tag ``json:"description"``: Description is the extended task description.
- `Priority` (`Priority`) — tag ``json:"priority"``: Priority is the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
- `Labels` (`[]string`) — tag ``json:"labels"``: Labels lists the label names attached to the task.
- `Due` (`*Due`) — tag ``json:"due,omitempty"``: Due holds the due date in one of Todoist's three formats, if set.
- `Deadline` (`*Deadline`) — tag ``json:"deadline,omitempty"``: Deadline holds the fixed target deadline date, if set.
- `Duration` (`*Duration`) — tag ``json:"duration,omitempty"``: Duration holds the estimated task duration, if set.
- `Checked` (`bool`) — tag ``json:"checked"``: Checked reports whether the task is completed.
- `ChildOrder` (`int`) — tag ``json:"child_order"``: ChildOrder is the position among sibling tasks.
- `DayOrder` (`int`) — tag ``json:"day_order"``: DayOrder is the position in the Today view.
- `OrderKey` (`string`) — tag ``json:"order_key,omitempty"``: OrderKey is the fractional indexing sort key, if present.
- `IsCollapsed` (`bool`) — tag ``json:"is_collapsed"``: IsCollapsed reports whether subtasks are collapsed in the UI.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the task has been deleted.
- `NoteCount` (`int`) — tag ``json:"note_count"``: NoteCount is the number of comments on the task.
- `CompletedCount` (`int`) — tag ``json:"completed_count"``: CompletedCount is the number of times a recurring task was completed.
- `PostponedCount` (`int`) — tag ``json:"postponed_count"``: PostponedCount is the number of times the task was postponed.
- `AddedAt` (`string`) — tag ``json:"added_at,omitempty"``: AddedAt is the RFC 3339 creation timestamp.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt is the RFC 3339 last update timestamp.
- `CompletedAt` (`string`) — tag ``json:"completed_at,omitempty"``: CompletedAt is the RFC 3339 completion timestamp, if completed.
- `AddedByUID` (`string`) — tag ``json:"added_by_uid,omitempty"``: AddedByUID is the user ID that created the task.
- `AssignedByUID` (`string`) — tag ``json:"assigned_by_uid,omitempty"``: AssignedByUID is the user ID that assigned the task.
- `ResponsibleUID` (`string`) — tag ``json:"responsible_uid,omitempty"``: ResponsibleUID is the user ID assigned to complete the task.
- `CompletedByUID` (`string`) — tag ``json:"completed_by_uid,omitempty"``: CompletedByUID is the user ID that completed the task.
- `Attribution` (`map[string]AttributionEntry`) — tag ``json:"attribution,omitempty"``: Attribution maps event types to actor/principal attribution entries.

**Métodos:**

```go
func (t Task) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes t while preserving any unknown JSON fields.

```go
func (t *Task) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Task] while preserving unknown JSON fields.

#### `type TaskCompletedOptions` (struct)

```go
type TaskCompletedOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Since is the inclusive start timestamp in RFC 3339 format (required).
	Since string
	// Until is the inclusive end timestamp in RFC 3339 format (required).
	Until string
	// WorkspaceID optionally restricts results to a workspace.
	WorkspaceID *int64
	// ProjectID optionally restricts results to a project.
	ProjectID string
	// SectionID optionally restricts results to a section.
	SectionID string
	// ParentID optionally restricts results to subtasks of a parent task.
	ParentID string
	// FilterQuery is an optional Todoist filter query.
	FilterQuery string
	// FilterLang is the optional language code for FilterQuery.
	FilterLang string
	// PublicKey is an optional public sharing key (supported by completion date endpoint).
	PublicKey string
}
```

TaskCompletedOptions configures [TasksService.ListCompletedByCompletionDate]
and [TasksService.ListCompletedByDueDate].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `Since` (`string`): Since is the inclusive start timestamp in RFC 3339 format (required).
- `Until` (`string`): Until is the inclusive end timestamp in RFC 3339 format (required).
- `WorkspaceID` (`*int64`): WorkspaceID optionally restricts results to a workspace.
- `ProjectID` (`string`): ProjectID optionally restricts results to a project.
- `SectionID` (`string`): SectionID optionally restricts results to a section.
- `ParentID` (`string`): ParentID optionally restricts results to subtasks of a parent task.
- `FilterQuery` (`string`): FilterQuery is an optional Todoist filter query.
- `FilterLang` (`string`): FilterLang is the optional language code for FilterQuery.
- `PublicKey` (`string`): PublicKey is an optional public sharing key (supported by completion date endpoint).

#### `type TaskCreate` (struct)

```go
type TaskCreate struct {
	// Content is the task title (required).
	Content string `json:"content"`
	// Description is the optional task description.
	Description string `json:"description,omitempty"`
	// ProjectID places the task in a specific project (defaults to Inbox).
	ProjectID string `json:"project_id,omitempty"`
	// SectionID places the task in a specific section.
	SectionID string `json:"section_id,omitempty"`
	// ParentID makes this task a subtask of another task.
	ParentID string `json:"parent_id,omitempty"`
	// Order sets the non-zero task order.
	Order *int `json:"order,omitempty"`
	// Labels lists label names to attach.
	Labels []string `json:"labels,omitempty"`
	// Priority sets the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority *Priority `json:"priority,omitempty"`
	// AssigneeID assigns the task to a collaborator user ID.
	AssigneeID *int64 `json:"assignee_id,omitempty"`
	// DueString is a natural language due date (for example, "tomorrow at 12:00").
	DueString string `json:"due_string,omitempty"`
	// DueDate is a full-day due date in "YYYY-MM-DD" format.
	DueDate string `json:"due_date,omitempty"`
	// DueDatetime is a date-time due date in RFC 3339 or floating format.
	DueDatetime string `json:"due_datetime,omitempty"`
	// DueLang is the two-letter language code for parsing DueString.
	DueLang string `json:"due_lang,omitempty"`
	// DeadlineDate is the fixed deadline date in "YYYY-MM-DD" format.
	DeadlineDate string `json:"deadline_date,omitempty"`
	// Duration is the positive task duration amount.
	Duration *int `json:"duration,omitempty"`
	// DurationUnit is the unit for Duration ("minute" or "day").
	DurationUnit DurationUnit `json:"duration_unit,omitempty"`
}
```

TaskCreate is the request body for [TasksService.Create] (POST /api/v1/tasks).

**Campos:**

- `Content` (`string`) — tag ``json:"content"``: Content is the task title (required).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional task description.
- `ProjectID` (`string`) — tag ``json:"project_id,omitempty"``: ProjectID places the task in a specific project (defaults to Inbox).
- `SectionID` (`string`) — tag ``json:"section_id,omitempty"``: SectionID places the task in a specific section.
- `ParentID` (`string`) — tag ``json:"parent_id,omitempty"``: ParentID makes this task a subtask of another task.
- `Order` (`*int`) — tag ``json:"order,omitempty"``: Order sets the non-zero task order.
- `Labels` (`[]string`) — tag ``json:"labels,omitempty"``: Labels lists label names to attach.
- `Priority` (`*Priority`) — tag ``json:"priority,omitempty"``: Priority sets the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
- `AssigneeID` (`*int64`) — tag ``json:"assignee_id,omitempty"``: AssigneeID assigns the task to a collaborator user ID.
- `DueString` (`string`) — tag ``json:"due_string,omitempty"``: DueString is a natural language due date (for example, "tomorrow at 12:00").
- `DueDate` (`string`) — tag ``json:"due_date,omitempty"``: DueDate is a full-day due date in "YYYY-MM-DD" format.
- `DueDatetime` (`string`) — tag ``json:"due_datetime,omitempty"``: DueDatetime is a date-time due date in RFC 3339 or floating format.
- `DueLang` (`string`) — tag ``json:"due_lang,omitempty"``: DueLang is the two-letter language code for parsing DueString.
- `DeadlineDate` (`string`) — tag ``json:"deadline_date,omitempty"``: DeadlineDate is the fixed deadline date in "YYYY-MM-DD" format.
- `Duration` (`*int`) — tag ``json:"duration,omitempty"``: Duration is the positive task duration amount.
- `DurationUnit` (`DurationUnit`) — tag ``json:"duration_unit,omitempty"``: DurationUnit is the unit for Duration ("minute" or "day").

#### `type TaskFilterOptions` (struct)

```go
type TaskFilterOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Query is the Todoist filter query expression (required, e.g. "today | overdue").
	Query string
	// Lang is the optional two-letter language code for filter evaluation.
	Lang string
	// ProjectID optionally restricts results to a project.
	ProjectID string
	// SectionID optionally restricts results to a section.
	SectionID string
	// ParentID optionally restricts results to subtasks of a parent task.
	ParentID string
}
```

TaskFilterOptions configures [TasksService.Filter] and
[TasksService.FilterAll] (GET /api/v1/tasks/filter).

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `Query` (`string`): Query is the Todoist filter query expression (required, e.g. "today | overdue").
- `Lang` (`string`): Lang is the optional two-letter language code for filter evaluation.
- `ProjectID` (`string`): ProjectID optionally restricts results to a project.
- `SectionID` (`string`): SectionID optionally restricts results to a section.
- `ParentID` (`string`): ParentID optionally restricts results to subtasks of a parent task.

#### `type TaskGetOptions` (struct)

```go
type TaskGetOptions struct {
	// PublicKey is an optional public sharing key for public project tasks.
	PublicKey string
}
```

TaskGetOptions configures optional query parameters for [TasksService.Get].

**Campos:**

- `PublicKey` (`string`): PublicKey is an optional public sharing key for public project tasks.

#### `type TaskListOptions` (struct)

```go
type TaskListOptions struct {
	// ListOptions controls cursor pagination (limit up to 200 and cursor).
	ListOptions
	// ProjectID filters tasks by project ID.
	ProjectID string
	// SectionID filters tasks by section ID.
	SectionID string
	// ParentID filters subtasks by parent task ID.
	ParentID string
	// Label filters tasks by label name.
	Label string
	// IDs filters tasks to a specific list of task IDs (comma-joined in query).
	IDs []string
}
```

TaskListOptions configures filtering and pagination for [TasksService.List]
and [TasksService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination (limit up to 200 and cursor).
- `ProjectID` (`string`): ProjectID filters tasks by project ID.
- `SectionID` (`string`): SectionID filters tasks by section ID.
- `ParentID` (`string`): ParentID filters subtasks by parent task ID.
- `Label` (`string`): Label filters tasks by label name.
- `IDs` (`[]string`): IDs filters tasks to a specific list of task IDs (comma-joined in query).

#### `type TaskMove` (struct)

```go
type TaskMove struct {
	// ProjectID moves the task to the root of this project.
	ProjectID string `json:"project_id,omitempty"`
	// SectionID moves the task into this section.
	SectionID string `json:"section_id,omitempty"`
	// ParentID makes the task a subtask of this parent task.
	ParentID string `json:"parent_id,omitempty"`
}
```

TaskMove is the request body for [TasksService.Move]
(POST /api/v1/tasks/{task_id}/move). Set exactly one destination field.

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id,omitempty"``: ProjectID moves the task to the root of this project.
- `SectionID` (`string`) — tag ``json:"section_id,omitempty"``: SectionID moves the task into this section.
- `ParentID` (`string`) — tag ``json:"parent_id,omitempty"``: ParentID makes the task a subtask of this parent task.

#### `type TaskQuickAdd` (struct)

```go
type TaskQuickAdd struct {
	// Text is the natural language task input (required).
	Text string `json:"text"`
	// Note is an optional comment attached to the created task.
	Note string `json:"note,omitempty"`
	// Reminder is an optional natural language reminder string.
	Reminder string `json:"reminder,omitempty"`
	// AutoReminder automatically adds the user's default reminder when true.
	AutoReminder *bool `json:"auto_reminder,omitempty"`
	// Meta includes parser metadata in the response when true.
	Meta *bool `json:"meta,omitempty"`
}
```

TaskQuickAdd is the request body for [TasksService.QuickAdd]
(POST /api/v1/tasks/quick).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text is the natural language task input (required).
- `Note` (`string`) — tag ``json:"note,omitempty"``: Note is an optional comment attached to the created task.
- `Reminder` (`string`) — tag ``json:"reminder,omitempty"``: Reminder is an optional natural language reminder string.
- `AutoReminder` (`*bool`) — tag ``json:"auto_reminder,omitempty"``: AutoReminder automatically adds the user's default reminder when true.
- `Meta` (`*bool`) — tag ``json:"meta,omitempty"``: Meta includes parser metadata in the response when true.

#### `type TaskUpdate` (struct)

```go
type TaskUpdate struct {
	// Content updates the task title.
	Content Optional[string] `json:"content,omitzero"`
	// Description updates or clears the task description.
	Description Optional[string] `json:"description,omitzero"`
	// Labels replaces the task's labels when non-nil.
	Labels []string `json:"labels,omitempty"`
	// Priority updates the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
	Priority Optional[Priority] `json:"priority,omitzero"`
	// AssigneeID updates or clears (with [Null]) the assigned collaborator ID.
	AssigneeID Optional[int64] `json:"assignee_id,omitzero"`
	// DueString sets a natural language due date or clears it with "no date".
	DueString Optional[string] `json:"due_string,omitzero"`
	// DueDate sets or clears (with [Null]) a full-day due date ("YYYY-MM-DD").
	DueDate Optional[string] `json:"due_date,omitzero"`
	// DueDatetime sets or clears (with [Null]) a date-time due date.
	DueDatetime Optional[string] `json:"due_datetime,omitzero"`
	// DueLang sets the two-letter language code for parsing DueString.
	DueLang Optional[string] `json:"due_lang,omitzero"`
	// DeadlineDate sets or clears (with [Null]) the deadline date ("YYYY-MM-DD").
	DeadlineDate Optional[string] `json:"deadline_date,omitzero"`
	// Duration sets or clears (with [Null]) the task duration amount.
	Duration Optional[int] `json:"duration,omitzero"`
	// DurationUnit sets or clears (with [Null]) the duration unit ("minute" or "day").
	DurationUnit Optional[DurationUnit] `json:"duration_unit,omitzero"`
	// ChildOrder updates the sibling order.
	ChildOrder *int `json:"child_order,omitempty"`
	// DayOrder updates the Today view order.
	DayOrder *int `json:"day_order,omitempty"`
	// IsCollapsed updates whether subtasks are collapsed.
	IsCollapsed Optional[bool] `json:"is_collapsed,omitzero"`
}
```

TaskUpdate is the request body for [TasksService.Update]
(POST /api/v1/tasks/{task_id}). Optional fields use [Optional] so callers
can distinguish omitted, explicit null (to clear a field), and a new value.

**Campos:**

- `Content` (`Optional[string]`) — tag ``json:"content,omitzero"``: Content updates the task title.
- `Description` (`Optional[string]`) — tag ``json:"description,omitzero"``: Description updates or clears the task description.
- `Labels` (`[]string`) — tag ``json:"labels,omitempty"``: Labels replaces the task's labels when non-nil.
- `Priority` (`Optional[Priority]`) — tag ``json:"priority,omitzero"``: Priority updates the inverted Todoist priority ([Priority1] = 4 .. [Priority4] = 1).
- `AssigneeID` (`Optional[int64]`) — tag ``json:"assignee_id,omitzero"``: AssigneeID updates or clears (with [Null]) the assigned collaborator ID.
- `DueString` (`Optional[string]`) — tag ``json:"due_string,omitzero"``: DueString sets a natural language due date or clears it with "no date".
- `DueDate` (`Optional[string]`) — tag ``json:"due_date,omitzero"``: DueDate sets or clears (with [Null]) a full-day due date ("YYYY-MM-DD").
- `DueDatetime` (`Optional[string]`) — tag ``json:"due_datetime,omitzero"``: DueDatetime sets or clears (with [Null]) a date-time due date.
- `DueLang` (`Optional[string]`) — tag ``json:"due_lang,omitzero"``: DueLang sets the two-letter language code for parsing DueString.
- `DeadlineDate` (`Optional[string]`) — tag ``json:"deadline_date,omitzero"``: DeadlineDate sets or clears (with [Null]) the deadline date ("YYYY-MM-DD").
- `Duration` (`Optional[int]`) — tag ``json:"duration,omitzero"``: Duration sets or clears (with [Null]) the task duration amount.
- `DurationUnit` (`Optional[DurationUnit]`) — tag ``json:"duration_unit,omitzero"``: DurationUnit sets or clears (with [Null]) the duration unit ("minute" or "day").
- `ChildOrder` (`*int`) — tag ``json:"child_order,omitempty"``: ChildOrder updates the sibling order.
- `DayOrder` (`*int`) — tag ``json:"day_order,omitempty"``: DayOrder updates the Today view order.
- `IsCollapsed` (`Optional[bool]`) — tag ``json:"is_collapsed,omitzero"``: IsCollapsed updates whether subtasks are collapsed.

#### `type TasksCompletedResponse` (struct)

```go
type TasksCompletedResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Items contains the completed tasks in this page.
	Items []Task `json:"items"`
	// NextCursor is the opaque pagination cursor for the next page, if any.
	NextCursor string `json:"next_cursor,omitempty"`
}
```

TasksCompletedResponse holds a page of completed tasks returned by
[TasksService.ListCompletedByCompletionDate] and
[TasksService.ListCompletedByDueDate].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Items` (`[]Task`) — tag ``json:"items"``: Items contains the completed tasks in this page.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque pagination cursor for the next page, if any.

**Métodos:**

```go
func (r TasksCompletedResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *TasksCompletedResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [TasksCompletedResponse] while preserving unknown fields.

#### `type TasksService` (struct)

```go
type TasksService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

TasksService provides access to all 12 Todoist API v1 task endpoints.

**Métodos:**

```go
func (s *TasksService) All(ctx context.Context, opts TaskListOptions) iter.Seq2[Task, error]
```

- **Parâmetros:** `ctx context.Context`, `opts TaskListOptions`
- **Retornos:** `iter.Seq2[Task, error]`

All iterates over every active task matching opts across all pages.

```go
func (s *TasksService) Close(ctx context.Context, taskID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`
- **Retornos:** `*Response`, `error`

Close completes a task or advances a recurring task to its next occurrence
(POST /api/v1/tasks/{task_id}/close). Never retries automatically.

```go
func (s *TasksService) Create(ctx context.Context, params TaskCreate) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params TaskCreate`
- **Retornos:** `Task`, `*Response`, `error`

Create creates a new task (POST /api/v1/tasks). This write operation never
retries automatically on failure.

```go
func (s *TasksService) Delete(ctx context.Context, taskID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a task and its subtasks
(DELETE /api/v1/tasks/{task_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *TasksService) Filter(ctx context.Context, opts TaskFilterOptions) (Page[Task], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TaskFilterOptions`
- **Retornos:** `Page[Task]`, `*Response`, `error`

Filter searches active tasks using Todoist's filter query syntax
(GET /api/v1/tasks/filter).

```go
func (s *TasksService) FilterAll(ctx context.Context, opts TaskFilterOptions) iter.Seq2[Task, error]
```

- **Parâmetros:** `ctx context.Context`, `opts TaskFilterOptions`
- **Retornos:** `iter.Seq2[Task, error]`

FilterAll iterates over every task matching opts across all pages.

```go
func (s *TasksService) Get(ctx context.Context, taskID string, opts ...TaskGetOptions) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `opts ...TaskGetOptions`
- **Retornos:** `Task`, `*Response`, `error`

Get retrieves a single task by ID (GET /api/v1/tasks/{task_id}).

```go
func (s *TasksService) List(ctx context.Context, opts TaskListOptions) (Page[Task], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TaskListOptions`
- **Retornos:** `Page[Task]`, `*Response`, `error`

List returns a single page of active tasks matching opts (GET /api/v1/tasks).

```go
func (s *TasksService) ListCompletedByCompletionDate(ctx context.Context, opts TaskCompletedOptions) (TasksCompletedResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TaskCompletedOptions`
- **Retornos:** `TasksCompletedResponse`, `*Response`, `error`

ListCompletedByCompletionDate returns completed tasks within the completion
date range [Since, Until] (GET /api/v1/tasks/completed/by_completion_date).

```go
func (s *TasksService) ListCompletedByDueDate(ctx context.Context, opts TaskCompletedOptions) (TasksCompletedResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TaskCompletedOptions`
- **Retornos:** `TasksCompletedResponse`, `*Response`, `error`

ListCompletedByDueDate returns completed tasks within the due date range
[Since, Until] (GET /api/v1/tasks/completed/by_due_date).

```go
func (s *TasksService) Move(ctx context.Context, taskID string, params TaskMove) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `params TaskMove`
- **Retornos:** `Task`, `*Response`, `error`

Move moves a task to another project, section, or parent task
(POST /api/v1/tasks/{task_id}/move). Never retries automatically.

```go
func (s *TasksService) QuickAdd(ctx context.Context, params TaskQuickAdd) (QuickAddResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params TaskQuickAdd`
- **Retornos:** `QuickAddResponse`, `*Response`, `error`

QuickAdd creates a task using Todoist's natural language parser
(POST /api/v1/tasks/quick). Never retries automatically.

```go
func (s *TasksService) Reopen(ctx context.Context, taskID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`
- **Retornos:** `*Response`, `error`

Reopen reopens a completed task (POST /api/v1/tasks/{task_id}/reopen).
Never retries automatically.

```go
func (s *TasksService) Update(ctx context.Context, taskID string, params TaskUpdate) (Task, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `taskID string`, `params TaskUpdate`
- **Retornos:** `Task`, `*Response`, `error`

Update modifies an existing task (POST /api/v1/tasks/{task_id}). Todoist API
v1 uses POST for updates; this write operation never retries automatically.

#### `type Template` (struct)

```go
type Template struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the template identifier.
	ID string `json:"id"`
	// Name is the template name.
	Name string `json:"name"`
	// ShortDescription is the summary description.
	ShortDescription string `json:"short_description"`
	// LongDescription is the full template description.
	LongDescription string `json:"long_description"`
	// Instructions holds optional usage instructions.
	Instructions string `json:"instructions,omitempty"`
	// TemplateType is "project" or "setup".
	TemplateType string `json:"template_type"`
	// TemplateSource is "todoist" or "user".
	TemplateSource string `json:"template_source"`
	// TemplateColor is the color identifier, if set.
	TemplateColor string `json:"template_color,omitempty"`
	// BackgroundColor is the light-mode background color.
	BackgroundColor string `json:"background_color,omitempty"`
	// BackgroundColorDark is the dark-mode background color.
	BackgroundColorDark string `json:"background_color_dark,omitempty"`
	// CoverImage is the cover image URL.
	CoverImage string `json:"cover_image,omitempty"`
	// PreviewImage is the preview image URL.
	PreviewImage string `json:"preview_image,omitempty"`
	// ThumbnailImage is the light-mode thumbnail image URL.
	ThumbnailImage string `json:"thumbnail_image,omitempty"`
	// ThumbnailImageDark is the dark-mode thumbnail image URL.
	ThumbnailImageDark string `json:"thumbnail_image_dark,omitempty"`
	// VideoURL is the optional walkthrough video URL.
	VideoURL string `json:"video_url,omitempty"`
	// VideoPreviewImageURL is the video preview image URL.
	VideoPreviewImageURL string `json:"video_preview_image_url,omitempty"`
	// VideoThumbnailImage is the video thumbnail image URL.
	VideoThumbnailImage string `json:"video_thumbnail_image,omitempty"`
	// ImportURL is the template import URL, if any.
	ImportURL string `json:"import_url,omitempty"`
	// CategoryIDs lists category identifiers for this template.
	CategoryIDs []string `json:"category_ids"`
	// MoreResources lists related resource links.
	MoreResources []ContentfulLink `json:"more_resources"`
	// Creator identifies the template author.
	Creator TemplatePerson `json:"creator"`
	// LastEditedBy identifies the last editor, if any.
	LastEditedBy *TemplatePerson `json:"last_edited_by,omitempty"`
	// LastEditedAt is the RFC 3339 last edit timestamp.
	LastEditedAt string `json:"last_edited_at,omitempty"`
	// SEO holds optional SEO metadata.
	SEO *ContentfulSEO `json:"seo,omitempty"`
	// ViewType is the default project view style ("list", "board", "calendar", "table").
	ViewType ProjectViewStyle `json:"view_type,omitempty"`
	// WorkspaceID is the owning workspace ID, if any.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// CanEdit reports whether the authenticated user can edit this template.
	CanEdit bool `json:"can_edit,omitempty"`
	// SharedWithWorkspaceMembers reports whether workspace members can access it.
	SharedWithWorkspaceMembers bool `json:"shared_with_workspace_members,omitempty"`
	// FilterCount is the number of filters in a setup template.
	FilterCount *int `json:"filter_count,omitempty"`
	// LabelCount is the number of labels in a setup template.
	LabelCount *int `json:"label_count,omitempty"`
	// ProjectCount is the number of projects in a setup template.
	ProjectCount *int `json:"project_count,omitempty"`
	// Status is "ok" when returned by [TemplatesService.UpdateUserTemplate].
	Status string `json:"status,omitempty"`
}
```

Template represents a public or user-owned Todoist template
(PublicTemplate / CreateUserTemplateResponse / UpdateUserTemplateResponse).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the template identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the template name.
- `ShortDescription` (`string`) — tag ``json:"short_description"``: ShortDescription is the summary description.
- `LongDescription` (`string`) — tag ``json:"long_description"``: LongDescription is the full template description.
- `Instructions` (`string`) — tag ``json:"instructions,omitempty"``: Instructions holds optional usage instructions.
- `TemplateType` (`string`) — tag ``json:"template_type"``: TemplateType is "project" or "setup".
- `TemplateSource` (`string`) — tag ``json:"template_source"``: TemplateSource is "todoist" or "user".
- `TemplateColor` (`string`) — tag ``json:"template_color,omitempty"``: TemplateColor is the color identifier, if set.
- `BackgroundColor` (`string`) — tag ``json:"background_color,omitempty"``: BackgroundColor is the light-mode background color.
- `BackgroundColorDark` (`string`) — tag ``json:"background_color_dark,omitempty"``: BackgroundColorDark is the dark-mode background color.
- `CoverImage` (`string`) — tag ``json:"cover_image,omitempty"``: CoverImage is the cover image URL.
- `PreviewImage` (`string`) — tag ``json:"preview_image,omitempty"``: PreviewImage is the preview image URL.
- `ThumbnailImage` (`string`) — tag ``json:"thumbnail_image,omitempty"``: ThumbnailImage is the light-mode thumbnail image URL.
- `ThumbnailImageDark` (`string`) — tag ``json:"thumbnail_image_dark,omitempty"``: ThumbnailImageDark is the dark-mode thumbnail image URL.
- `VideoURL` (`string`) — tag ``json:"video_url,omitempty"``: VideoURL is the optional walkthrough video URL.
- `VideoPreviewImageURL` (`string`) — tag ``json:"video_preview_image_url,omitempty"``: VideoPreviewImageURL is the video preview image URL.
- `VideoThumbnailImage` (`string`) — tag ``json:"video_thumbnail_image,omitempty"``: VideoThumbnailImage is the video thumbnail image URL.
- `ImportURL` (`string`) — tag ``json:"import_url,omitempty"``: ImportURL is the template import URL, if any.
- `CategoryIDs` (`[]string`) — tag ``json:"category_ids"``: CategoryIDs lists category identifiers for this template.
- `MoreResources` (`[]ContentfulLink`) — tag ``json:"more_resources"``: MoreResources lists related resource links.
- `Creator` (`TemplatePerson`) — tag ``json:"creator"``: Creator identifies the template author.
- `LastEditedBy` (`*TemplatePerson`) — tag ``json:"last_edited_by,omitempty"``: LastEditedBy identifies the last editor, if any.
- `LastEditedAt` (`string`) — tag ``json:"last_edited_at,omitempty"``: LastEditedAt is the RFC 3339 last edit timestamp.
- `SEO` (`*ContentfulSEO`) — tag ``json:"seo,omitempty"``: SEO holds optional SEO metadata.
- `ViewType` (`ProjectViewStyle`) — tag ``json:"view_type,omitempty"``: ViewType is the default project view style ("list", "board", "calendar", "table").
- `WorkspaceID` (`string`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the owning workspace ID, if any.
- `CanEdit` (`bool`) — tag ``json:"can_edit,omitempty"``: CanEdit reports whether the authenticated user can edit this template.
- `SharedWithWorkspaceMembers` (`bool`) — tag ``json:"shared_with_workspace_members,omitempty"``: SharedWithWorkspaceMembers reports whether workspace members can access it.
- `FilterCount` (`*int`) — tag ``json:"filter_count,omitempty"``: FilterCount is the number of filters in a setup template.
- `LabelCount` (`*int`) — tag ``json:"label_count,omitempty"``: LabelCount is the number of labels in a setup template.
- `ProjectCount` (`*int`) — tag ``json:"project_count,omitempty"``: ProjectCount is the number of projects in a setup template.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is "ok" when returned by [TemplatesService.UpdateUserTemplate].

**Métodos:**

```go
func (t Template) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes t while preserving any unknown JSON fields.

```go
func (t *Template) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Template] while preserving unknown JSON fields.

#### `type TemplateCategoriesOptions` (struct)

```go
type TemplateCategoriesOptions struct {
	// TemplateType filters by "setup", "project", or "all".
	TemplateType string
	// Locale sets the language locale.
	Locale string
}
```

TemplateCategoriesOptions configures [TemplatesService.Categories].

**Campos:**

- `TemplateType` (`string`): TemplateType filters by "setup", "project", or "all".
- `Locale` (`string`): Locale sets the language locale.

#### `type TemplateCategoriesResponse` (struct)

```go
type TemplateCategoriesResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Categories lists available template categories.
	Categories []TemplateCategory `json:"categories"`
}
```

TemplateCategoriesResponse is returned by [TemplatesService.Categories].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Categories` (`[]TemplateCategory`) — tag ``json:"categories"``: Categories lists available template categories.

**Métodos:**

```go
func (r TemplateCategoriesResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *TemplateCategoriesResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [TemplateCategoriesResponse] while preserving unknown fields.

#### `type TemplateCategory` (struct)

```go
type TemplateCategory struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the category identifier.
	ID string `json:"id"`
	// Name is the category name.
	Name string `json:"name"`
	// Description is the optional category description.
	Description string `json:"description,omitempty"`
	// SEO holds SEO metadata for the category.
	SEO ContentfulSEO `json:"seo"`
}
```

TemplateCategory represents a template gallery category (ContentfulCategory).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the category identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the category name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional category description.
- `SEO` (`ContentfulSEO`) — tag ``json:"seo"``: SEO holds SEO metadata for the category.

**Métodos:**

```go
func (c TemplateCategory) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c while preserving any unknown JSON fields.

```go
func (c *TemplateCategory) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [TemplateCategory] while preserving unknown fields.

#### `type TemplateContent` (struct)

```go
type TemplateContent struct {
	// Projects holds project settings.
	Projects []ContentProject `json:"projects,omitempty"`
	// Sections holds template sections.
	Sections []ContentSection `json:"sections,omitempty"`
	// Items holds template tasks.
	Items []ContentItem `json:"items,omitempty"`
	// Notes holds task comments.
	Notes []ContentNote `json:"notes,omitempty"`
	// ProjectNotes holds project-level comments.
	ProjectNotes []ContentProjectNote `json:"project_notes,omitempty"`
	// ProjectViewOptionsDefaults holds default calendar view options.
	ProjectViewOptionsDefaults []ContentProjectViewOptionsDefaults `json:"project_view_options_defaults,omitempty"`
}
```

TemplateContent holds the structured content of a user-defined template.

**Campos:**

- `Projects` (`[]ContentProject`) — tag ``json:"projects,omitempty"``: Projects holds project settings.
- `Sections` (`[]ContentSection`) — tag ``json:"sections,omitempty"``: Sections holds template sections.
- `Items` (`[]ContentItem`) — tag ``json:"items,omitempty"``: Items holds template tasks.
- `Notes` (`[]ContentNote`) — tag ``json:"notes,omitempty"``: Notes holds task comments.
- `ProjectNotes` (`[]ContentProjectNote`) — tag ``json:"project_notes,omitempty"``: ProjectNotes holds project-level comments.
- `ProjectViewOptionsDefaults` (`[]ContentProjectViewOptionsDefaults`) — tag ``json:"project_view_options_defaults,omitempty"``: ProjectViewOptionsDefaults holds default calendar view options.

#### `type TemplateFileOptions` (struct)

```go
type TemplateFileOptions struct {
	// ProjectID is the project ID to export (required).
	ProjectID string
	// UseRelativeDates exports relative due dates when true.
	UseRelativeDates *bool
	// DownloadOptions controls streaming limits for [TemplatesService.ExportFile].
	DownloadOptions
}
```

TemplateFileOptions configures [TemplatesService.ExportFile] and
[TemplatesService.ExportURL].

**Campos:**

- `ProjectID` (`string`): ProjectID is the project ID to export (required).
- `UseRelativeDates` (`*bool`): UseRelativeDates exports relative due dates when true.
- `DownloadOptions` (`DownloadOptions`): DownloadOptions controls streaming limits for [TemplatesService.ExportFile].

#### `type TemplateGenerateDescriptionRequest` (struct)

```go
type TemplateGenerateDescriptionRequest struct {
	// ProjectID is the source project ID, if generating from a project.
	ProjectID string `json:"project_id,omitempty"`
	// TemplateID is the source template ID, if generating from a template.
	TemplateID string `json:"template_id,omitempty"`
	// Locale is the target language locale.
	Locale string `json:"locale,omitempty"`
}
```

TemplateGenerateDescriptionRequest is the request body for
[TemplatesService.GenerateDescription].

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id,omitempty"``: ProjectID is the source project ID, if generating from a project.
- `TemplateID` (`string`) — tag ``json:"template_id,omitempty"``: TemplateID is the source template ID, if generating from a template.
- `Locale` (`string`) — tag ``json:"locale,omitempty"``: Locale is the target language locale.

#### `type TemplateGetOptions` (struct)

```go
type TemplateGetOptions struct {
	// Locale sets the language locale.
	Locale string
}
```

TemplateGetOptions configures [TemplatesService.Get].

**Campos:**

- `Locale` (`string`): Locale sets the language locale.

#### `type TemplateImportIntoProjectFileParams` (struct)

```go
type TemplateImportIntoProjectFileParams struct {
	// ProjectID is the target project ID (required).
	ProjectID string
	// File is the template CSV file stream (required).
	File FileUpload
}
```

TemplateImportIntoProjectFileParams configures
[TemplatesService.ImportIntoProjectFromFile].

**Campos:**

- `ProjectID` (`string`): ProjectID is the target project ID (required).
- `File` (`FileUpload`): File is the template CSV file stream (required).

#### `type TemplateImportIntoProjectRequest` (struct)

```go
type TemplateImportIntoProjectRequest struct {
	// ProjectID is the target project ID (required).
	ProjectID string `json:"project_id"`
	// TemplateID is the source template ID (required).
	TemplateID string `json:"template_id"`
	// Locale is the optional language locale.
	Locale string `json:"locale,omitempty"`
}
```

TemplateImportIntoProjectRequest is the request body for
[TemplatesService.ImportIntoProjectFromTemplateID].

**Campos:**

- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the target project ID (required).
- `TemplateID` (`string`) — tag ``json:"template_id"``: TemplateID is the source template ID (required).
- `Locale` (`string`) — tag ``json:"locale,omitempty"``: Locale is the optional language locale.

#### `type TemplateListOptions` (struct)

```go
type TemplateListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// TemplateType filters by "setup", "project", or "all".
	TemplateType string
	// TemplateSource filters by "todoist", "user", "workspace", or "all".
	TemplateSource string
	// Locale sets the language locale.
	Locale string
	// Query filters templates by search text.
	Query string
	// CategoryID filters templates by category ID.
	CategoryID string
	// IDs filters templates by comma-separated IDs.
	IDs []string
}
```

TemplateListOptions configures [TemplatesService.List].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `TemplateType` (`string`): TemplateType filters by "setup", "project", or "all".
- `TemplateSource` (`string`): TemplateSource filters by "todoist", "user", "workspace", or "all".
- `Locale` (`string`): Locale sets the language locale.
- `Query` (`string`): Query filters templates by search text.
- `CategoryID` (`string`): CategoryID filters templates by category ID.
- `IDs` (`[]string`): IDs filters templates by comma-separated IDs.

#### `type TemplatePerson` (struct)

```go
type TemplatePerson struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// UserID is the Todoist user ID, if applicable.
	UserID string `json:"user_id,omitempty"`
	// Name is the person's display name.
	Name string `json:"name"`
	// Position is the person's title or role.
	Position string `json:"position"`
	// Avatar is the avatar image URL.
	Avatar string `json:"avatar"`
}
```

TemplatePerson identifies a template creator or editor (Person).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `UserID` (`string`) — tag ``json:"user_id,omitempty"``: UserID is the Todoist user ID, if applicable.
- `Name` (`string`) — tag ``json:"name"``: Name is the person's display name.
- `Position` (`string`) — tag ``json:"position"``: Position is the person's title or role.
- `Avatar` (`string`) — tag ``json:"avatar"``: Avatar is the avatar image URL.

**Métodos:**

```go
func (p TemplatePerson) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *TemplatePerson) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [TemplatePerson] while preserving unknown fields.

#### `type TemplatePreviewOptions` (struct)

```go
type TemplatePreviewOptions struct {
	// Locale sets the language locale.
	Locale string
	// ForWorkspace previews the template in workspace context when true.
	ForWorkspace *bool
	// ResolveDates resolves relative due dates when true.
	ResolveDates *bool
}
```

TemplatePreviewOptions configures [TemplatesService.PreviewByID].

**Campos:**

- `Locale` (`string`): Locale sets the language locale.
- `ForWorkspace` (`*bool`): ForWorkspace previews the template in workspace context when true.
- `ResolveDates` (`*bool`): ResolveDates resolves relative due dates when true.

#### `type TemplatePreviewResponse` (struct)

```go
type TemplatePreviewResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// TemplateType is "project" or "setup".
	TemplateType string `json:"template_type"`
	// WorkspaceID is the target workspace ID, if applicable.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// UploadedFileName is the stored file reference returned by PreviewUserTemplate.
	UploadedFileName string `json:"uploaded_file_name,omitempty"`
	// Projects lists previewed projects.
	Projects []Project `json:"projects"`
	// Folders lists previewed workspace folders (setup templates).
	Folders []Folder `json:"folders,omitempty"`
	// Sections lists previewed sections.
	Sections []Section `json:"sections"`
	// Items lists previewed tasks.
	Items []Task `json:"items"`
	// Notes lists previewed task comments.
	Notes []Comment `json:"notes"`
	// ProjectNotes lists previewed project comments.
	ProjectNotes []Comment `json:"project_notes"`
	// Reminders lists previewed reminders.
	Reminders []Reminder `json:"reminders"`
	// Labels lists previewed labels (setup templates).
	Labels []Label `json:"labels,omitempty"`
	// Filters lists previewed filters (setup templates).
	Filters []Filter `json:"filters,omitempty"`
	// ViewOptions lists previewed view options (setup templates).
	ViewOptions []UserViewOptions `json:"view_options,omitempty"`
	// ProjectViewOptionsDefaults lists default calendar settings for project templates.
	ProjectViewOptionsDefaults []TemplateProjectViewOptionsDefaultsSnapshot `json:"project_view_options_defaults,omitempty"`
}
```

TemplatePreviewResponse holds previewed objects returned by template preview
endpoints (covering ProjectTemplatePreviewResponse,
SetupTemplatePreviewResponse, and PreviewFromFileResponse).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `TemplateType` (`string`) — tag ``json:"template_type"``: TemplateType is "project" or "setup".
- `WorkspaceID` (`string`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the target workspace ID, if applicable.
- `UploadedFileName` (`string`) — tag ``json:"uploaded_file_name,omitempty"``: UploadedFileName is the stored file reference returned by PreviewUserTemplate.
- `Projects` (`[]Project`) — tag ``json:"projects"``: Projects lists previewed projects.
- `Folders` (`[]Folder`) — tag ``json:"folders,omitempty"``: Folders lists previewed workspace folders (setup templates).
- `Sections` (`[]Section`) — tag ``json:"sections"``: Sections lists previewed sections.
- `Items` (`[]Task`) — tag ``json:"items"``: Items lists previewed tasks.
- `Notes` (`[]Comment`) — tag ``json:"notes"``: Notes lists previewed task comments.
- `ProjectNotes` (`[]Comment`) — tag ``json:"project_notes"``: ProjectNotes lists previewed project comments.
- `Reminders` (`[]Reminder`) — tag ``json:"reminders"``: Reminders lists previewed reminders.
- `Labels` (`[]Label`) — tag ``json:"labels,omitempty"``: Labels lists previewed labels (setup templates).
- `Filters` (`[]Filter`) — tag ``json:"filters,omitempty"``: Filters lists previewed filters (setup templates).
- `ViewOptions` (`[]UserViewOptions`) — tag ``json:"view_options,omitempty"``: ViewOptions lists previewed view options (setup templates).
- `ProjectViewOptionsDefaults` (`[]TemplateProjectViewOptionsDefaultsSnapshot`) — tag ``json:"project_view_options_defaults,omitempty"``: ProjectViewOptionsDefaults lists default calendar settings for project templates.

**Métodos:**

```go
func (r TemplatePreviewResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *TemplatePreviewResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [TemplatePreviewResponse] while preserving unknown fields.

#### `type TemplateProjectRef` (struct)

```go
type TemplateProjectRef struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the created project ID.
	ProjectID string `json:"project_id"`
}
```

TemplateProjectRef identifies a project created by [TemplatesService.Use]
(ProjectResponse).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the created project ID.

**Métodos:**

```go
func (p TemplateProjectRef) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *TemplateProjectRef) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [TemplateProjectRef] while preserving unknown fields.

#### `type TemplateProjectViewOptionsDefaultsSnapshot` (struct)

```go
type TemplateProjectViewOptionsDefaultsSnapshot struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// CalendarSettings holds the template's default calendar settings.
	CalendarSettings CalendarSettings `json:"calendar_settings"`
}
```

TemplateProjectViewOptionsDefaultsSnapshot wraps default calendar settings in
template preview responses.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `CalendarSettings` (`CalendarSettings`) — tag ``json:"calendar_settings"``: CalendarSettings holds the template's default calendar settings.

**Métodos:**

```go
func (s TemplateProjectViewOptionsDefaultsSnapshot) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes s while preserving any unknown JSON fields.

```go
func (s *TemplateProjectViewOptionsDefaultsSnapshot) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [TemplateProjectViewOptionsDefaultsSnapshot] while preserving unknown fields.

#### `type TemplateUseRequest` (struct)

```go
type TemplateUseRequest struct {
	// Locale is the optional language locale.
	Locale string `json:"locale,omitempty"`
	// WorkspaceID optionally creates the project inside a workspace.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// FolderID optionally places the project inside a workspace folder.
	FolderID string `json:"folder_id,omitempty"`
}
```

TemplateUseRequest is the request body for [TemplatesService.Use].

**Campos:**

- `Locale` (`string`) — tag ``json:"locale,omitempty"``: Locale is the optional language locale.
- `WorkspaceID` (`string`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID optionally creates the project inside a workspace.
- `FolderID` (`string`) — tag ``json:"folder_id,omitempty"``: FolderID optionally places the project inside a workspace folder.

#### `type TemplateUseResponse` (struct)

```go
type TemplateUseResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Status is "ok".
	Status string `json:"status"`
	// TemplateType is "project" or "setup".
	TemplateType string `json:"template_type"`
	// ProjectIDs lists references to created projects.
	ProjectIDs []TemplateProjectRef `json:"project_ids"`
	// LabelIDs lists IDs of created labels.
	LabelIDs []string `json:"label_ids"`
	// FilterIDs lists IDs of created filters.
	FilterIDs []string `json:"filter_ids"`
	// Projects lists created projects.
	Projects []Project `json:"projects"`
	// Sections lists created sections.
	Sections []Section `json:"sections"`
	// Items lists created tasks.
	Items []Task `json:"items"`
	// Notes lists created task comments.
	Notes []Comment `json:"notes"`
	// ProjectNotes lists created project comments.
	ProjectNotes []Comment `json:"project_notes"`
	// Reminders lists created reminders.
	Reminders []Reminder `json:"reminders"`
	// Labels lists created labels.
	Labels []Label `json:"labels"`
	// Filters lists created filters.
	Filters []Filter `json:"filters"`
	// ViewOptions lists created view options.
	ViewOptions []UserViewOptions `json:"view_options"`
}
```

TemplateUseResponse is returned by [TemplatesService.Use]
(CreateFromTemplateIdResponse).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Status` (`string`) — tag ``json:"status"``: Status is "ok".
- `TemplateType` (`string`) — tag ``json:"template_type"``: TemplateType is "project" or "setup".
- `ProjectIDs` (`[]TemplateProjectRef`) — tag ``json:"project_ids"``: ProjectIDs lists references to created projects.
- `LabelIDs` (`[]string`) — tag ``json:"label_ids"``: LabelIDs lists IDs of created labels.
- `FilterIDs` (`[]string`) — tag ``json:"filter_ids"``: FilterIDs lists IDs of created filters.
- `Projects` (`[]Project`) — tag ``json:"projects"``: Projects lists created projects.
- `Sections` (`[]Section`) — tag ``json:"sections"``: Sections lists created sections.
- `Items` (`[]Task`) — tag ``json:"items"``: Items lists created tasks.
- `Notes` (`[]Comment`) — tag ``json:"notes"``: Notes lists created task comments.
- `ProjectNotes` (`[]Comment`) — tag ``json:"project_notes"``: ProjectNotes lists created project comments.
- `Reminders` (`[]Reminder`) — tag ``json:"reminders"``: Reminders lists created reminders.
- `Labels` (`[]Label`) — tag ``json:"labels"``: Labels lists created labels.
- `Filters` (`[]Filter`) — tag ``json:"filters"``: Filters lists created filters.
- `ViewOptions` (`[]UserViewOptions`) — tag ``json:"view_options"``: ViewOptions lists created view options.

**Métodos:**

```go
func (r TemplateUseResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *TemplateUseResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [TemplateUseResponse] while preserving unknown fields.

#### `type TemplatesService` (struct)

```go
type TemplatesService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

TemplatesService provides access to all 17 Todoist API v1 template
endpoints.

**Métodos:**

```go
func (s *TemplatesService) Categories(ctx context.Context, opts TemplateCategoriesOptions) (TemplateCategoriesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TemplateCategoriesOptions`
- **Retornos:** `TemplateCategoriesResponse`, `*Response`, `error`

Categories returns available template gallery categories
(GET /api/v1/templates/categories).

```go
func (s *TemplatesService) CreateProjectFromFile(ctx context.Context, params ProjectImportCSVParams) (ProjectImportResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ProjectImportCSVParams`
- **Retornos:** `ProjectImportResult`, `*Response`, `error`

CreateProjectFromFile creates a new project from a template CSV file via
multipart/form-data (POST /api/v1/templates/create_project_from_file). Never
retries automatically.

```go
func (s *TemplatesService) CreateUserTemplate(ctx context.Context, params UserTemplateCreate) (Template, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params UserTemplateCreate`
- **Retornos:** `Template`, `*Response`, `error`

CreateUserTemplate creates a user template from an existing project
(POST /api/v1/templates/user). Never retries automatically.

```go
func (s *TemplatesService) DeleteUserTemplate(ctx context.Context, templateID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`
- **Retornos:** `*Response`, `error`

DeleteUserTemplate permanently deletes a user-owned template
(DELETE /api/v1/templates/user/{template_id}).

Destructive operation: permanently deletes data and never retries
automatically after failure.

```go
func (s *TemplatesService) ExportFile(ctx context.Context, opts TemplateFileOptions) (*DownloadStream, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TemplateFileOptions`
- **Retornos:** `*DownloadStream`, `*Response`, `error`

ExportFile streams a project's exported CSV template file
(GET /api/v1/templates/file). Callers must close the returned
[*DownloadStream].

```go
func (s *TemplatesService) ExportURL(ctx context.Context, opts TemplateFileOptions) (FileURLResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TemplateFileOptions`
- **Retornos:** `FileURLResponse`, `*Response`, `error`

ExportURL returns a downloadable URL for a project's exported template
(GET /api/v1/templates/url).

```go
func (s *TemplatesService) GenerateDescription(ctx context.Context, params TemplateGenerateDescriptionRequest) (GenerateDescriptionResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params TemplateGenerateDescriptionRequest`
- **Retornos:** `GenerateDescriptionResponse`, `*Response`, `error`

GenerateDescription generates a description for a project or template
(POST /api/v1/templates/generate_description). Never retries automatically.

```go
func (s *TemplatesService) Get(ctx context.Context, templateID string, opts ...TemplateGetOptions) (Template, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`, `opts ...TemplateGetOptions`
- **Retornos:** `Template`, `*Response`, `error`

Get retrieves a public or user template by ID
(GET /api/v1/templates/{template_id}).

```go
func (s *TemplatesService) ImportIntoProjectFromFile(ctx context.Context, params TemplateImportIntoProjectFileParams) (ProjectImportResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params TemplateImportIntoProjectFileParams`
- **Retornos:** `ProjectImportResult`, `*Response`, `error`

ImportIntoProjectFromFile imports a template CSV file into an existing
project via multipart/form-data
(POST /api/v1/templates/import_into_project_from_file). Never retries
automatically.

```go
func (s *TemplatesService) ImportIntoProjectFromTemplateID(ctx context.Context, params TemplateImportIntoProjectRequest) (ProjectImportResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params TemplateImportIntoProjectRequest`
- **Retornos:** `ProjectImportResult`, `*Response`, `error`

ImportIntoProjectFromTemplateID imports a template by ID into an existing
project (POST /api/v1/templates/import_into_project_from_template_id). Never
retries automatically.

```go
func (s *TemplatesService) ImportUserTemplate(ctx context.Context, params UserTemplateImportRequest) (Template, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params UserTemplateImportRequest`
- **Retornos:** `Template`, `*Response`, `error`

ImportUserTemplate imports a user template from JSON content
(POST /api/v1/templates/user/import). Never retries automatically.

```go
func (s *TemplatesService) ImportUserTemplateFile(ctx context.Context, params UserTemplateImportFileParams) (Template, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params UserTemplateImportFileParams`
- **Retornos:** `Template`, `*Response`, `error`

ImportUserTemplateFile imports a user template from a CSV file via
multipart/form-data (POST /api/v1/templates/user/import). Never retries
automatically.

```go
func (s *TemplatesService) List(ctx context.Context, opts TemplateListOptions) (Page[Template], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts TemplateListOptions`
- **Retornos:** `Page[Template]`, `*Response`, `error`

List returns a page of templates (GET /api/v1/templates).

```go
func (s *TemplatesService) PreviewByID(ctx context.Context, templateID string, opts TemplatePreviewOptions) (TemplatePreviewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`, `opts TemplatePreviewOptions`
- **Retornos:** `TemplatePreviewResponse`, `*Response`, `error`

PreviewByID previews a template by ID
(GET /api/v1/templates/{template_id}/preview).

```go
func (s *TemplatesService) PreviewProject(ctx context.Context, projectID string, resolveDates *bool) (TemplatePreviewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `resolveDates *bool`
- **Retornos:** `TemplatePreviewResponse`, `*Response`, `error`

PreviewProject previews a project exported as a template
(GET /api/v1/templates/preview).

```go
func (s *TemplatesService) PreviewUserTemplateFile(ctx context.Context, file FileUpload, resolveDates *bool) (TemplatePreviewResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `file FileUpload`, `resolveDates *bool`
- **Retornos:** `TemplatePreviewResponse`, `*Response`, `error`

PreviewUserTemplateFile previews a CSV template file via multipart/form-data
(POST /api/v1/templates/user/preview). Never retries automatically.

```go
func (s *TemplatesService) UpdateUserTemplate(ctx context.Context, templateID string, params UserTemplateUpdate) (Template, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`, `params UserTemplateUpdate`
- **Retornos:** `Template`, `*Response`, `error`

UpdateUserTemplate updates a user-owned template
(PUT /api/v1/templates/user/{template_id}). Never retries automatically.

```go
func (s *TemplatesService) Use(ctx context.Context, templateID string, params TemplateUseRequest) (TemplateUseResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `templateID string`, `params TemplateUseRequest`
- **Retornos:** `TemplateUseResponse`, `*Response`, `error`

Use creates projects and resources from a template ID
(POST /api/v1/templates/{template_id}/use). Never retries automatically.

#### `type TimezoneInfo` (struct)

```go
type TimezoneInfo struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Timezone is the IANA timezone name.
	Timezone string `json:"timezone"`
	// GMTString is the formatted UTC offset string (for example, "-03:00").
	GMTString string `json:"gmt_string"`
	// Hours is the UTC offset hours component.
	Hours int `json:"hours"`
	// Minutes is the UTC offset minutes component.
	Minutes int `json:"minutes"`
	// IsDST is 1 when daylight saving time is active, or 0 otherwise.
	IsDST int `json:"is_dst"`
}
```

TimezoneInfo describes the user's configured timezone metadata.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Timezone` (`string`) — tag ``json:"timezone"``: Timezone is the IANA timezone name.
- `GMTString` (`string`) — tag ``json:"gmt_string"``: GMTString is the formatted UTC offset string (for example, "-03:00").
- `Hours` (`int`) — tag ``json:"hours"``: Hours is the UTC offset hours component.
- `Minutes` (`int`) — tag ``json:"minutes"``: Minutes is the UTC offset minutes component.
- `IsDST` (`int`) — tag ``json:"is_dst"``: IsDST is 1 when daylight saving time is active, or 0 otherwise.

**Métodos:**

```go
func (t TimezoneInfo) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes t while preserving any unknown JSON fields.

```go
func (t *TimezoneInfo) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [TimezoneInfo] while preserving unknown JSON fields.

#### `type Token` (struct)

```go
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret
	// RefreshToken is the rotating refresh token wrapped in [Secret], when
	// issued by Todoist.
	RefreshToken Secret
	// TokenType is the token type returned by the server (typically "Bearer").
	TokenType string
	// Scope is the effective scope granted by the user (which may be narrower
	// than requested if the user restricted consent to read_only).
	Scope string
	// Expiry is the instant after which the access token should be refreshed. A
	// zero value indicates no known expiration (legacy non-expiring token).
	Expiry time.Time
}
```

Token represents an OAuth 2.0 access token, optional rotating refresh token,
granted scope, and expiration timestamp.

**Campos:**

- `AccessToken` (`Secret`): AccessToken is the bearer token value wrapped in [Secret].
- `RefreshToken` (`Secret`): RefreshToken is the rotating refresh token wrapped in [Secret], when
- `TokenType` (`string`): TokenType is the token type returned by the server (typically "Bearer").
- `Scope` (`string`): Scope is the effective scope granted by the user (which may be narrower
- `Expiry` (`time.Time`): Expiry is the instant after which the access token should be refreshed. A

**Construtores:**

```go
func ExchangeCode(ctx context.Context, params ExchangeCodeParams) (Token, error)
```

- **Parâmetros:** `ctx context.Context`, `params ExchangeCodeParams`
- **Retornos:** `Token`, `error`

ExchangeCode exchanges an OAuth 2.0 authorization code for an access token
(and rotating refresh token, when enabled on the app) at
POST /oauth/access_token.

#### `type TokenInvalidator` (interface)

```go
type TokenInvalidator interface {
	// Invalidate discards the cached access token when it matches failedToken.
	Invalidate(failedToken string)
}
```

TokenInvalidator is an optional interface that a [TokenSource] may implement
to discard a cached access token after the server rejects it with HTTP 401.

**Métodos da interface:**

- `Invalidate` (`func(failedToken string)`): Invalidate discards the cached access token when it matches failedToken.

#### `type TokenSource` (interface)

```go
type TokenSource interface {
	// Token returns a valid [Token], refreshing it if necessary.
	Token(ctx context.Context) (Token, error)
}
```

TokenSource supplies OAuth 2.0 access tokens. Implementations shared with a
[Client] must be safe for concurrent use.

**Métodos da interface:**

- `Token` (`func(ctx context.Context) (Token, error)`): Token returns a valid [Token], refreshing it if necessary.

**Construtores:**

```go
func RefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error)
```

- **Parâmetros:** `cfg RefreshTokenConfig`
- **Retornos:** `TokenSource`, `error`

RefreshTokenSource returns a concurrent-safe [TokenSource] (also
implementing [TokenInvalidator]) that caches the active Todoist OAuth 2.0
access token and performs single-flight rotating refresh_token exchanges
whenever the token expires or is invalidated after HTTP 401.

#### `type TopUpRequest` (struct)

```go
type TopUpRequest struct {
	// Amount is the top-up amount in the currency's smallest integer unit
	// (for example, 1000 for $10.00, required).
	Amount int64 `json:"amount"`
	// Currency is the ISO 4217 currency code (for example, "usd", required).
	Currency string `json:"currency"`
	// ReturnURL is the redirect URL after Stripe checkout completes (required).
	ReturnURL string `json:"return_url"`
	// WorkspaceID optionally targets a workspace balance.
	WorkspaceID *int64 `json:"workspace_id,omitempty"`
}
```

TopUpRequest is the request body for [BillingService.TopUp].

**Campos:**

- `Amount` (`int64`) — tag ``json:"amount"``: Amount is the top-up amount in the currency's smallest integer unit
- `Currency` (`string`) — tag ``json:"currency"``: Currency is the ISO 4217 currency code (for example, "usd", required).
- `ReturnURL` (`string`) — tag ``json:"return_url"``: ReturnURL is the redirect URL after Stripe checkout completes (required).
- `WorkspaceID` (`*int64`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID optionally targets a workspace balance.

#### `type TopUpResponse` (struct)

```go
type TopUpResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// CheckoutURL is the Stripe Checkout URL.
	CheckoutURL string `json:"checkout_url"`
	// SessionID is the Stripe Checkout session ID.
	SessionID string `json:"session_id"`
}
```

TopUpResponse is returned by [BillingService.TopUp].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `CheckoutURL` (`string`) — tag ``json:"checkout_url"``: CheckoutURL is the Stripe Checkout URL.
- `SessionID` (`string`) — tag ``json:"session_id"``: SessionID is the Stripe Checkout session ID.

**Métodos:**

```go
func (r TopUpResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *TopUpResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [TopUpResponse] while preserving unknown fields.

#### `type TrialGrant` (struct)

```go
type TrialGrant struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// BonusDays is the number of bonus trial days.
	BonusDays int `json:"bonus_days"`
	// TrialDays is the base number of trial days.
	TrialDays int `json:"trial_days"`
	// Source is the trial grant source (for example, "twist_migration").
	Source string `json:"source"`
}
```

TrialGrant describes a workspace trial grant bonus.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `BonusDays` (`int`) — tag ``json:"bonus_days"``: BonusDays is the number of bonus trial days.
- `TrialDays` (`int`) — tag ``json:"trial_days"``: TrialDays is the base number of trial days.
- `Source` (`string`) — tag ``json:"source"``: Source is the trial grant source (for example, "twist_migration").

**Métodos:**

```go
func (t TrialGrant) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes t while preserving any unknown JSON fields.

```go
func (t *TrialGrant) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [TrialGrant] while preserving unknown JSON fields.

#### `type UploadParams` (struct)

```go
type UploadParams struct {
	// File is the file stream and metadata to upload (required).
	File FileUpload
	// FileName overrides the optional multipart file_name form field.
	FileName string
	// ProjectID optionally scopes the upload to a project.
	ProjectID string
}
```

UploadParams configures a multipart file upload via [UploadsService.Upload].

**Campos:**

- `File` (`FileUpload`): File is the file stream and metadata to upload (required).
- `FileName` (`string`): FileName overrides the optional multipart file_name form field.
- `ProjectID` (`string`): ProjectID optionally scopes the upload to a project.

#### `type UploadResult` (struct)

```go
type UploadResult struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// FileName is the stored file name.
	FileName string `json:"file_name"`
	// FileSize is the file size in bytes.
	FileSize int64 `json:"file_size"`
	// FileType is the MIME type of the uploaded file.
	FileType string `json:"file_type"`
	// FileURL is the URL of the uploaded file.
	FileURL string `json:"file_url"`
	// ResourceType is the Todoist attachment resource type (for example, "file"
	// or "image").
	ResourceType string `json:"resource_type"`
	// UploadState is "pending" or "completed".
	UploadState string `json:"upload_state,omitempty"`
	// Image is the preview image URL for image uploads, if available.
	Image string `json:"image,omitempty"`
	// ImageWidth is the image width in pixels, if applicable.
	ImageWidth *int `json:"image_width,omitempty"`
	// ImageHeight is the image height in pixels, if applicable.
	ImageHeight *int `json:"image_height,omitempty"`
}
```

UploadResult is the metadata returned by [UploadsService.Upload] and
[UploadsService.UploadRaw].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `FileName` (`string`) — tag ``json:"file_name"``: FileName is the stored file name.
- `FileSize` (`int64`) — tag ``json:"file_size"``: FileSize is the file size in bytes.
- `FileType` (`string`) — tag ``json:"file_type"``: FileType is the MIME type of the uploaded file.
- `FileURL` (`string`) — tag ``json:"file_url"``: FileURL is the URL of the uploaded file.
- `ResourceType` (`string`) — tag ``json:"resource_type"``: ResourceType is the Todoist attachment resource type (for example, "file"
- `UploadState` (`string`) — tag ``json:"upload_state,omitempty"``: UploadState is "pending" or "completed".
- `Image` (`string`) — tag ``json:"image,omitempty"``: Image is the preview image URL for image uploads, if available.
- `ImageWidth` (`*int`) — tag ``json:"image_width,omitempty"``: ImageWidth is the image width in pixels, if applicable.
- `ImageHeight` (`*int`) — tag ``json:"image_height,omitempty"``: ImageHeight is the image height in pixels, if applicable.

**Métodos:**

```go
func (u UploadResult) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes u while preserving any unknown JSON fields.

```go
func (u *UploadResult) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [UploadResult] while preserving unknown JSON fields.

#### `type UploadsService` (struct)

```go
type UploadsService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

UploadsService provides access to Todoist API v1 file upload endpoints
(POST /api/v1/uploads and DELETE /api/v1/uploads).

**Métodos:**

```go
func (s *UploadsService) Delete(ctx context.Context, fileURL string) (string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fileURL string`
- **Retornos:** `string`, `*Response`, `error`

Delete permanently deletes a previously uploaded file by its file_url
(DELETE /api/v1/uploads).

Destructive operation: permanently deletes the uploaded file and never
retries automatically after failure.

```go
func (s *UploadsService) Upload(ctx context.Context, params UploadParams) (UploadResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params UploadParams`
- **Retornos:** `UploadResult`, `*Response`, `error`

Upload streams a file to Todoist using multipart/form-data
(POST /api/v1/uploads). Transfers are bounded by [WithIdleTimeout] rather
than a fixed total timeout. Never retries automatically.

```go
func (s *UploadsService) UploadRaw(ctx context.Context, file FileUpload) (UploadResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `file FileUpload`
- **Retornos:** `UploadResult`, `*Response`, `error`

UploadRaw streams a file directly as the raw HTTP POST body with
Content-Type and X-File-Name headers (POST /api/v1/uploads). Transfers are
bounded by [WithIdleTimeout]. Never retries automatically.

#### `type UrgentReminderDevice` (struct)

```go
type UrgentReminderDevice struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// DeviceID is the device identifier.
	DeviceID string `json:"device_id"`
	// DeviceName is the human-readable device name, if set.
	DeviceName string `json:"device_name,omitempty"`
	// DevicePlatform is "ios" or "android".
	DevicePlatform string `json:"device_platform"`
	// DeviceToken is the push notification token wrapped in [Secret].
	DeviceToken Secret `json:"device_token"`
}
```

UrgentReminderDevice describes a mobile device registered for urgent
reminders. DeviceToken is wrapped in [Secret].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `DeviceID` (`string`) — tag ``json:"device_id"``: DeviceID is the device identifier.
- `DeviceName` (`string`) — tag ``json:"device_name,omitempty"``: DeviceName is the human-readable device name, if set.
- `DevicePlatform` (`string`) — tag ``json:"device_platform"``: DevicePlatform is "ios" or "android".
- `DeviceToken` (`Secret`) — tag ``json:"device_token"``: DeviceToken is the push notification token wrapped in [Secret].

**Métodos:**

```go
func (u UrgentReminderDevice) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes u while preserving any unknown JSON fields.

```go
func (u *UrgentReminderDevice) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [UrgentReminderDevice] while preserving unknown fields.

#### `type UsageBillingHistoryOptions` (struct)

```go
type UsageBillingHistoryOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// Product is the product identifier.
	Product string
	// Types filters history entry types.
	Types string
	// WorkspaceID optionally scopes history to a workspace.
	WorkspaceID *int64
}
```

UsageBillingHistoryOptions configures [BillingService.UsageHistory].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `Product` (`string`): Product is the product identifier.
- `Types` (`string`): Types filters history entry types.
- `WorkspaceID` (`*int64`): WorkspaceID optionally scopes history to a workspace.

#### `type UsageBillingHistoryResponse` (struct)

```go
type UsageBillingHistoryResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Currency is the ISO 4217 currency code for all amounts in this page.
	Currency string `json:"currency"`
	// Entries holds the billing history entries.
	Entries []UsageHistoryEntry `json:"entries"`
	// HasMore reports whether more entries are available.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}
```

UsageBillingHistoryResponse is returned by [BillingService.UsageHistory].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Currency` (`string`) — tag ``json:"currency"``: Currency is the ISO 4217 currency code for all amounts in this page.
- `Entries` (`[]UsageHistoryEntry`) — tag ``json:"entries"``: Entries holds the billing history entries.
- `HasMore` (`bool`) — tag ``json:"has_more"``: HasMore reports whether more entries are available.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque pagination cursor for the next page.

**Métodos:**

```go
func (r UsageBillingHistoryResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *UsageBillingHistoryResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [UsageBillingHistoryResponse] while preserving unknown fields.

#### `type UsageBillingStateOptions` (struct)

```go
type UsageBillingStateOptions struct {
	// Product is the product identifier.
	Product string
	// WorkspaceID optionally scopes state to a workspace.
	WorkspaceID *int64
}
```

UsageBillingStateOptions configures [BillingService.UsageState].

**Campos:**

- `Product` (`string`): Product is the product identifier.
- `WorkspaceID` (`*int64`): WorkspaceID optionally scopes state to a workspace.

#### `type UsageGroupSummary` (struct)

```go
type UsageGroupSummary struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// AutomationID is the automation ID when grouped by automation.
	AutomationID string `json:"automation_id,omitempty"`
	// UserID is the user ID when grouped by user.
	UserID string `json:"user_id,omitempty"`
	// Description is a human-readable group label.
	Description string `json:"description,omitempty"`
	// ChargedAmount is the charged amount in integer microdollars.
	ChargedAmount int64 `json:"charged_amount"`
	// ChargedUnits is the charged usage units.
	ChargedUnits int64 `json:"charged_units"`
	// UsageCount is the number of usage runs in this group.
	UsageCount int64 `json:"usage_count"`
}
```

UsageGroupSummary represents one grouped row in [UsageSummaryResponse].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `AutomationID` (`string`) — tag ``json:"automation_id,omitempty"``: AutomationID is the automation ID when grouped by automation.
- `UserID` (`string`) — tag ``json:"user_id,omitempty"``: UserID is the user ID when grouped by user.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is a human-readable group label.
- `ChargedAmount` (`int64`) — tag ``json:"charged_amount"``: ChargedAmount is the charged amount in integer microdollars.
- `ChargedUnits` (`int64`) — tag ``json:"charged_units"``: ChargedUnits is the charged usage units.
- `UsageCount` (`int64`) — tag ``json:"usage_count"``: UsageCount is the number of usage runs in this group.

**Métodos:**

```go
func (g UsageGroupSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes g while preserving any unknown JSON fields.

```go
func (g *UsageGroupSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [UsageGroupSummary] while preserving unknown fields.

#### `type UsageHistoryEntry` (struct)

```go
type UsageHistoryEntry struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the entry identifier.
	ID int64 `json:"id"`
	// Type is the entry type (for example, "top_up", "usage", "adjustment").
	Type string `json:"type"`
	// Category is the usage category, if present.
	Category string `json:"category,omitempty"`
	// Description is a human-readable summary.
	Description string `json:"description,omitempty"`
	// Status is the settlement status.
	Status string `json:"status,omitempty"`
	// CreatedAt is the RFC 3339 creation timestamp.
	CreatedAt string `json:"created_at"`
	// InitiatingUserID is the user ID that triggered the entry, if any.
	InitiatingUserID string `json:"initiating_user_id,omitempty"`
	// ChargedAmount is the debited amount in integer microdollars, or nil.
	ChargedAmount *int64 `json:"charged_amount,omitempty"`
	// ChargedUnits is the debited usage units, or nil.
	ChargedUnits *int64 `json:"charged_units,omitempty"`
	// CreditedAmount is the credited amount in integer microdollars, or nil.
	CreditedAmount *int64 `json:"credited_amount,omitempty"`
	// CreditedUnits is the credited usage units, or nil.
	CreditedUnits *int64 `json:"credited_units,omitempty"`
	// Refs holds free-form reference metadata for the entry.
	Refs json.RawMessage `json:"refs,omitempty"`
}
```

UsageHistoryEntry represents a single credit or debit entry in usage billing
history (_HistoryEntry). Monetary amounts are integer microdollars.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`int64`) — tag ``json:"id"``: ID is the entry identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is the entry type (for example, "top_up", "usage", "adjustment").
- `Category` (`string`) — tag ``json:"category,omitempty"``: Category is the usage category, if present.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is a human-readable summary.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the settlement status.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt is the RFC 3339 creation timestamp.
- `InitiatingUserID` (`string`) — tag ``json:"initiating_user_id,omitempty"``: InitiatingUserID is the user ID that triggered the entry, if any.
- `ChargedAmount` (`*int64`) — tag ``json:"charged_amount,omitempty"``: ChargedAmount is the debited amount in integer microdollars, or nil.
- `ChargedUnits` (`*int64`) — tag ``json:"charged_units,omitempty"``: ChargedUnits is the debited usage units, or nil.
- `CreditedAmount` (`*int64`) — tag ``json:"credited_amount,omitempty"``: CreditedAmount is the credited amount in integer microdollars, or nil.
- `CreditedUnits` (`*int64`) — tag ``json:"credited_units,omitempty"``: CreditedUnits is the credited usage units, or nil.
- `Refs` (`json.RawMessage`) — tag ``json:"refs,omitempty"``: Refs holds free-form reference metadata for the entry.

**Métodos:**

```go
func (e UsageHistoryEntry) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes e while preserving any unknown JSON fields.

```go
func (e *UsageHistoryEntry) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [UsageHistoryEntry] while preserving unknown fields.

#### `type UsageSummaryOptions` (struct)

```go
type UsageSummaryOptions struct {
	// Product is the product identifier.
	Product string
	// Category optionally filters by usage category.
	Category string
	// Since is the optional inclusive start timestamp.
	Since string
	// Until is the optional inclusive end timestamp.
	Until string
	// GroupBy groups summary rows by "automation" or "user".
	GroupBy string
	// WorkspaceID optionally scopes summary to a workspace.
	WorkspaceID *int64
}
```

UsageSummaryOptions configures [BillingService.UsageSummary].

**Campos:**

- `Product` (`string`): Product is the product identifier.
- `Category` (`string`): Category optionally filters by usage category.
- `Since` (`string`): Since is the optional inclusive start timestamp.
- `Until` (`string`): Until is the optional inclusive end timestamp.
- `GroupBy` (`string`): GroupBy groups summary rows by "automation" or "user".
- `WorkspaceID` (`*int64`): WorkspaceID optionally scopes summary to a workspace.

#### `type UsageSummaryResponse` (struct)

```go
type UsageSummaryResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency"`
	// ChargedAmount is the total charged amount in integer microdollars.
	ChargedAmount int64 `json:"charged_amount"`
	// ChargedUnits is the total charged usage units.
	ChargedUnits int64 `json:"charged_units"`
	// UsageCount is the total number of usage runs.
	UsageCount int64 `json:"usage_count"`
	// Groups holds per-automation or per-user breakdowns when GroupBy is set.
	Groups []UsageGroupSummary `json:"groups,omitempty"`
}
```

UsageSummaryResponse is returned by [BillingService.UsageSummary].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Currency` (`string`) — tag ``json:"currency"``: Currency is the ISO 4217 currency code.
- `ChargedAmount` (`int64`) — tag ``json:"charged_amount"``: ChargedAmount is the total charged amount in integer microdollars.
- `ChargedUnits` (`int64`) — tag ``json:"charged_units"``: ChargedUnits is the total charged usage units.
- `UsageCount` (`int64`) — tag ``json:"usage_count"``: UsageCount is the total number of usage runs.
- `Groups` (`[]UsageGroupSummary`) — tag ``json:"groups,omitempty"``: Groups holds per-automation or per-user breakdowns when GroupBy is set.

**Métodos:**

```go
func (r UsageSummaryResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *UsageSummaryResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [UsageSummaryResponse] while preserving unknown fields.

#### `type User` (struct)

```go
type User struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the user ID.
	ID string `json:"id"`
	// Email is the user's email address.
	Email string `json:"email"`
	// FullName is the user's display name.
	FullName string `json:"full_name"`
	// Token is the user's personal API token wrapped in [Secret], when returned.
	Token Secret `json:"token,omitempty"`
	// ActivatedUser reports whether the account is activated.
	ActivatedUser bool `json:"activated_user"`
	// AutoReminder is the default automatic reminder offset in minutes.
	AutoReminder int `json:"auto_reminder"`
	// AvatarSmall is the small avatar URL.
	AvatarSmall string `json:"avatar_small,omitempty"`
	// AvatarMedium is the medium avatar URL.
	AvatarMedium string `json:"avatar_medium,omitempty"`
	// AvatarBig is the big avatar URL.
	AvatarBig string `json:"avatar_big,omitempty"`
	// AvatarS640 is the 640px avatar URL.
	AvatarS640 string `json:"avatar_s640,omitempty"`
	// ImageID is the avatar image identifier, if set.
	ImageID string `json:"image_id,omitempty"`
	// BusinessAccountID is the legacy business account ID, if any.
	BusinessAccountID string `json:"business_account_id,omitempty"`
	// InboxProjectID is the user's Inbox project ID.
	InboxProjectID string `json:"inbox_project_id,omitempty"`
	// CaptureSessionsUsage reports capture session quota usage.
	CaptureSessionsUsage CaptureUsage `json:"capture_sessions_usage"`
	// CompletedCount is the total completed tasks count.
	CompletedCount int `json:"completed_count,omitempty"`
	// CompletedToday is the number of tasks completed today.
	CompletedToday int `json:"completed_today,omitempty"`
	// DailyGoal is the daily completed tasks goal.
	DailyGoal int `json:"daily_goal"`
	// WeeklyGoal is the weekly completed tasks goal.
	WeeklyGoal int `json:"weekly_goal"`
	// DateFormat is 0 (DD-MM-YYYY) or 1 (MM-DD-YYYY).
	DateFormat int `json:"date_format"`
	// TimeFormat is 0 (24h) or 1 (12h), if set.
	TimeFormat *int `json:"time_format,omitempty"`
	// DaysOff lists weekday numbers (1..7) ignored for karma streaks.
	DaysOff []int `json:"days_off"`
	// DeletedAt is the deletion timestamp, if deleted.
	DeletedAt string `json:"deleted_at,omitempty"`
	// FeatureIdentifier is the feature bucketing identifier.
	FeatureIdentifier string `json:"feature_identifier"`
	// Features holds feature flags enabled for the user.
	Features json.RawMessage `json:"features"`
	// FreeTrialExpiresAt is the free trial expiration timestamp, if any.
	FreeTrialExpiresAt string `json:"free_trial_expires_at,omitempty"`
	// GettingStartedGuideProjects lists onboarding guide projects.
	GettingStartedGuideProjects []GettingStartedGuideProject `json:"getting_started_guide_projects,omitempty"`
	// HasAcceptedSupportAssistantTerms reports support assistant terms acceptance.
	HasAcceptedSupportAssistantTerms *bool `json:"has_accepted_support_assistant_terms,omitempty"`
	// HasMagicNumber reports whether a magic number is configured.
	HasMagicNumber bool `json:"has_magic_number"`
	// HasPassword reports whether the account has a password set.
	HasPassword bool `json:"has_password"`
	// HasStartedATrial reports whether the user has started a trial.
	HasStartedATrial bool `json:"has_started_a_trial"`
	// IsCelebrationsEnabled reports whether completion celebrations are enabled.
	IsCelebrationsEnabled bool `json:"is_celebrations_enabled"`
	// IsDeleted reports whether the user account is deleted.
	IsDeleted bool `json:"is_deleted,omitempty"`
	// IsOnboarded reports whether personal onboarding is finished.
	IsOnboarded *bool `json:"is_onboarded,omitempty"`
	// IsPremium reports whether the user has a paid subscription.
	IsPremium bool `json:"is_premium"`
	// IsTeamOnboarded reports whether team onboarding is finished.
	IsTeamOnboarded *bool `json:"is_team_onboarded,omitempty"`
	// JoinableWorkspace holds optional joinable workspace metadata.
	JoinableWorkspace json.RawMessage `json:"joinable_workspace,omitempty"`
	// JoinedAt is the RFC 3339 registration timestamp.
	JoinedAt string `json:"joined_at,omitempty"`
	// Karma is the user's karma score.
	Karma Decimal `json:"karma"`
	// KarmaTrend is "up", "down", or "-".
	KarmaTrend string `json:"karma_trend,omitempty"`
	// Lang is the user's UI language code (for example, "pt_BR" or "en").
	Lang string `json:"lang"`
	// MFAEnabled reports whether multi-factor authentication is enabled.
	MFAEnabled bool `json:"mfa_enabled"`
	// NextWeek is the weekday number (1..7) interpreted as "next week".
	NextWeek int `json:"next_week"`
	// OnboardedDatedTasksCreated tracks onboarding milestone completion.
	OnboardedDatedTasksCreated *bool `json:"onboarded_dated_tasks_created,omitempty"`
	// OnboardedDesktopAccessed tracks desktop onboarding access.
	OnboardedDesktopAccessed *bool `json:"onboarded_desktop_accessed,omitempty"`
	// OnboardedDesktopSkipped tracks desktop onboarding skip.
	OnboardedDesktopSkipped *bool `json:"onboarded_desktop_skipped,omitempty"`
	// OnboardedMobileAccessed tracks mobile onboarding access.
	OnboardedMobileAccessed *bool `json:"onboarded_mobile_accessed,omitempty"`
	// OnboardedTasksCompleted tracks onboarding task completion.
	OnboardedTasksCompleted *bool `json:"onboarded_tasks_completed,omitempty"`
	// OnboardingCompleted reports whether onboarding is complete.
	OnboardingCompleted bool `json:"onboarding_completed"`
	// OnboardingInitiated reports whether onboarding was initiated.
	OnboardingInitiated bool `json:"onboarding_initiated"`
	// OnboardingLevel is "beginner", "intermediate", or "pro".
	OnboardingLevel string `json:"onboarding_level,omitempty"`
	// OnboardingPersona is the selected onboarding persona.
	OnboardingPersona string `json:"onboarding_persona,omitempty"`
	// OnboardingRole is the selected onboarding role.
	OnboardingRole string `json:"onboarding_role,omitempty"`
	// OnboardingStarted reports whether onboarding started.
	OnboardingStarted bool `json:"onboarding_started"`
	// OnboardingTeamMode reports whether team onboarding mode was enabled.
	OnboardingTeamMode *bool `json:"onboarding_team_mode,omitempty"`
	// OnboardingUseCases lists selected onboarding use cases.
	OnboardingUseCases []string `json:"onboarding_use_cases,omitempty"`
	// PremiumStatus describes the user's subscription tier.
	PremiumStatus string `json:"premium_status,omitempty"`
	// PremiumUntil is the subscription expiration timestamp, if set.
	PremiumUntil string `json:"premium_until,omitempty"`
	// ShareLimit is the maximum number of project collaborators.
	ShareLimit int `json:"share_limit"`
	// SortOrder is the default project sort order (0 or 1).
	SortOrder int `json:"sort_order"`
	// StartDay is the first day of the week (1..7).
	StartDay int `json:"start_day"`
	// StartPage is the default start page identifier.
	StartPage string `json:"start_page"`
	// Status holds the user's current status, if set.
	Status *UserStatus `json:"status,omitempty"`
	// TeamOnboardedProjectCreated tracks team onboarding project creation.
	TeamOnboardedProjectCreated *bool `json:"team_onboarded_project_created,omitempty"`
	// TeamOnboardedTeammateInvited tracks team onboarding teammate invite.
	TeamOnboardedTeammateInvited *bool `json:"team_onboarded_teammate_invited,omitempty"`
	// TeamOnboardedTemplateCreated tracks team onboarding template creation.
	TeamOnboardedTemplateCreated *bool `json:"team_onboarded_template_created,omitempty"`
	// TeamOnboardedToolkitAccessed tracks team onboarding toolkit access.
	TeamOnboardedToolkitAccessed *bool `json:"team_onboarded_toolkit_accessed,omitempty"`
	// TeamOnboardedVariant is the team onboarding experiment variant.
	TeamOnboardedVariant string `json:"team_onboarded_variant,omitempty"`
	// TeamOnboardedWorkspaceID is the workspace ID from team onboarding.
	TeamOnboardedWorkspaceID string `json:"team_onboarded_workspace_id,omitempty"`
	// ThemeAppearance is "light", "dark", or "system".
	ThemeAppearance string `json:"theme_appearance"`
	// ThemeID is the selected UI theme identifier.
	ThemeID string `json:"theme_id"`
	// TZInfo holds the user's timezone details.
	TZInfo TimezoneInfo `json:"tz_info"`
	// UrgentReminderDevice holds the device registered for urgent reminders.
	UrgentReminderDevice *UrgentReminderDevice `json:"urgent_reminder_device,omitempty"`
	// VerificationStatus is "unverified", "verified", "blocked", or "legacy".
	VerificationStatus string `json:"verification_status"`
	// WebsocketURL is the internal Todoist realtime URL string.
	WebsocketURL string `json:"websocket_url"`
	// WeekendStartDay is the weekday number (1..7) starting the weekend.
	WeekendStartDay int `json:"weekend_start_day"`
}
```

User represents the authenticated Todoist user profile (UserSyncView).
The personal API token field is wrapped in [Secret].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the user ID.
- `Email` (`string`) — tag ``json:"email"``: Email is the user's email address.
- `FullName` (`string`) — tag ``json:"full_name"``: FullName is the user's display name.
- `Token` (`Secret`) — tag ``json:"token,omitempty"``: Token is the user's personal API token wrapped in [Secret], when returned.
- `ActivatedUser` (`bool`) — tag ``json:"activated_user"``: ActivatedUser reports whether the account is activated.
- `AutoReminder` (`int`) — tag ``json:"auto_reminder"``: AutoReminder is the default automatic reminder offset in minutes.
- `AvatarSmall` (`string`) — tag ``json:"avatar_small,omitempty"``: AvatarSmall is the small avatar URL.
- `AvatarMedium` (`string`) — tag ``json:"avatar_medium,omitempty"``: AvatarMedium is the medium avatar URL.
- `AvatarBig` (`string`) — tag ``json:"avatar_big,omitempty"``: AvatarBig is the big avatar URL.
- `AvatarS640` (`string`) — tag ``json:"avatar_s640,omitempty"``: AvatarS640 is the 640px avatar URL.
- `ImageID` (`string`) — tag ``json:"image_id,omitempty"``: ImageID is the avatar image identifier, if set.
- `BusinessAccountID` (`string`) — tag ``json:"business_account_id,omitempty"``: BusinessAccountID is the legacy business account ID, if any.
- `InboxProjectID` (`string`) — tag ``json:"inbox_project_id,omitempty"``: InboxProjectID is the user's Inbox project ID.
- `CaptureSessionsUsage` (`CaptureUsage`) — tag ``json:"capture_sessions_usage"``: CaptureSessionsUsage reports capture session quota usage.
- `CompletedCount` (`int`) — tag ``json:"completed_count,omitempty"``: CompletedCount is the total completed tasks count.
- `CompletedToday` (`int`) — tag ``json:"completed_today,omitempty"``: CompletedToday is the number of tasks completed today.
- `DailyGoal` (`int`) — tag ``json:"daily_goal"``: DailyGoal is the daily completed tasks goal.
- `WeeklyGoal` (`int`) — tag ``json:"weekly_goal"``: WeeklyGoal is the weekly completed tasks goal.
- `DateFormat` (`int`) — tag ``json:"date_format"``: DateFormat is 0 (DD-MM-YYYY) or 1 (MM-DD-YYYY).
- `TimeFormat` (`*int`) — tag ``json:"time_format,omitempty"``: TimeFormat is 0 (24h) or 1 (12h), if set.
- `DaysOff` (`[]int`) — tag ``json:"days_off"``: DaysOff lists weekday numbers (1..7) ignored for karma streaks.
- `DeletedAt` (`string`) — tag ``json:"deleted_at,omitempty"``: DeletedAt is the deletion timestamp, if deleted.
- `FeatureIdentifier` (`string`) — tag ``json:"feature_identifier"``: FeatureIdentifier is the feature bucketing identifier.
- `Features` (`json.RawMessage`) — tag ``json:"features"``: Features holds feature flags enabled for the user.
- `FreeTrialExpiresAt` (`string`) — tag ``json:"free_trial_expires_at,omitempty"``: FreeTrialExpiresAt is the free trial expiration timestamp, if any.
- `GettingStartedGuideProjects` (`[]GettingStartedGuideProject`) — tag ``json:"getting_started_guide_projects,omitempty"``: GettingStartedGuideProjects lists onboarding guide projects.
- `HasAcceptedSupportAssistantTerms` (`*bool`) — tag ``json:"has_accepted_support_assistant_terms,omitempty"``: HasAcceptedSupportAssistantTerms reports support assistant terms acceptance.
- `HasMagicNumber` (`bool`) — tag ``json:"has_magic_number"``: HasMagicNumber reports whether a magic number is configured.
- `HasPassword` (`bool`) — tag ``json:"has_password"``: HasPassword reports whether the account has a password set.
- `HasStartedATrial` (`bool`) — tag ``json:"has_started_a_trial"``: HasStartedATrial reports whether the user has started a trial.
- `IsCelebrationsEnabled` (`bool`) — tag ``json:"is_celebrations_enabled"``: IsCelebrationsEnabled reports whether completion celebrations are enabled.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted,omitempty"``: IsDeleted reports whether the user account is deleted.
- `IsOnboarded` (`*bool`) — tag ``json:"is_onboarded,omitempty"``: IsOnboarded reports whether personal onboarding is finished.
- `IsPremium` (`bool`) — tag ``json:"is_premium"``: IsPremium reports whether the user has a paid subscription.
- `IsTeamOnboarded` (`*bool`) — tag ``json:"is_team_onboarded,omitempty"``: IsTeamOnboarded reports whether team onboarding is finished.
- `JoinableWorkspace` (`json.RawMessage`) — tag ``json:"joinable_workspace,omitempty"``: JoinableWorkspace holds optional joinable workspace metadata.
- `JoinedAt` (`string`) — tag ``json:"joined_at,omitempty"``: JoinedAt is the RFC 3339 registration timestamp.
- `Karma` (`Decimal`) — tag ``json:"karma"``: Karma is the user's karma score.
- `KarmaTrend` (`string`) — tag ``json:"karma_trend,omitempty"``: KarmaTrend is "up", "down", or "-".
- `Lang` (`string`) — tag ``json:"lang"``: Lang is the user's UI language code (for example, "pt_BR" or "en").
- `MFAEnabled` (`bool`) — tag ``json:"mfa_enabled"``: MFAEnabled reports whether multi-factor authentication is enabled.
- `NextWeek` (`int`) — tag ``json:"next_week"``: NextWeek is the weekday number (1..7) interpreted as "next week".
- `OnboardedDatedTasksCreated` (`*bool`) — tag ``json:"onboarded_dated_tasks_created,omitempty"``: OnboardedDatedTasksCreated tracks onboarding milestone completion.
- `OnboardedDesktopAccessed` (`*bool`) — tag ``json:"onboarded_desktop_accessed,omitempty"``: OnboardedDesktopAccessed tracks desktop onboarding access.
- `OnboardedDesktopSkipped` (`*bool`) — tag ``json:"onboarded_desktop_skipped,omitempty"``: OnboardedDesktopSkipped tracks desktop onboarding skip.
- `OnboardedMobileAccessed` (`*bool`) — tag ``json:"onboarded_mobile_accessed,omitempty"``: OnboardedMobileAccessed tracks mobile onboarding access.
- `OnboardedTasksCompleted` (`*bool`) — tag ``json:"onboarded_tasks_completed,omitempty"``: OnboardedTasksCompleted tracks onboarding task completion.
- `OnboardingCompleted` (`bool`) — tag ``json:"onboarding_completed"``: OnboardingCompleted reports whether onboarding is complete.
- `OnboardingInitiated` (`bool`) — tag ``json:"onboarding_initiated"``: OnboardingInitiated reports whether onboarding was initiated.
- `OnboardingLevel` (`string`) — tag ``json:"onboarding_level,omitempty"``: OnboardingLevel is "beginner", "intermediate", or "pro".
- `OnboardingPersona` (`string`) — tag ``json:"onboarding_persona,omitempty"``: OnboardingPersona is the selected onboarding persona.
- `OnboardingRole` (`string`) — tag ``json:"onboarding_role,omitempty"``: OnboardingRole is the selected onboarding role.
- `OnboardingStarted` (`bool`) — tag ``json:"onboarding_started"``: OnboardingStarted reports whether onboarding started.
- `OnboardingTeamMode` (`*bool`) — tag ``json:"onboarding_team_mode,omitempty"``: OnboardingTeamMode reports whether team onboarding mode was enabled.
- `OnboardingUseCases` (`[]string`) — tag ``json:"onboarding_use_cases,omitempty"``: OnboardingUseCases lists selected onboarding use cases.
- `PremiumStatus` (`string`) — tag ``json:"premium_status,omitempty"``: PremiumStatus describes the user's subscription tier.
- `PremiumUntil` (`string`) — tag ``json:"premium_until,omitempty"``: PremiumUntil is the subscription expiration timestamp, if set.
- `ShareLimit` (`int`) — tag ``json:"share_limit"``: ShareLimit is the maximum number of project collaborators.
- `SortOrder` (`int`) — tag ``json:"sort_order"``: SortOrder is the default project sort order (0 or 1).
- `StartDay` (`int`) — tag ``json:"start_day"``: StartDay is the first day of the week (1..7).
- `StartPage` (`string`) — tag ``json:"start_page"``: StartPage is the default start page identifier.
- `Status` (`*UserStatus`) — tag ``json:"status,omitempty"``: Status holds the user's current status, if set.
- `TeamOnboardedProjectCreated` (`*bool`) — tag ``json:"team_onboarded_project_created,omitempty"``: TeamOnboardedProjectCreated tracks team onboarding project creation.
- `TeamOnboardedTeammateInvited` (`*bool`) — tag ``json:"team_onboarded_teammate_invited,omitempty"``: TeamOnboardedTeammateInvited tracks team onboarding teammate invite.
- `TeamOnboardedTemplateCreated` (`*bool`) — tag ``json:"team_onboarded_template_created,omitempty"``: TeamOnboardedTemplateCreated tracks team onboarding template creation.
- `TeamOnboardedToolkitAccessed` (`*bool`) — tag ``json:"team_onboarded_toolkit_accessed,omitempty"``: TeamOnboardedToolkitAccessed tracks team onboarding toolkit access.
- `TeamOnboardedVariant` (`string`) — tag ``json:"team_onboarded_variant,omitempty"``: TeamOnboardedVariant is the team onboarding experiment variant.
- `TeamOnboardedWorkspaceID` (`string`) — tag ``json:"team_onboarded_workspace_id,omitempty"``: TeamOnboardedWorkspaceID is the workspace ID from team onboarding.
- `ThemeAppearance` (`string`) — tag ``json:"theme_appearance"``: ThemeAppearance is "light", "dark", or "system".
- `ThemeID` (`string`) — tag ``json:"theme_id"``: ThemeID is the selected UI theme identifier.
- `TZInfo` (`TimezoneInfo`) — tag ``json:"tz_info"``: TZInfo holds the user's timezone details.
- `UrgentReminderDevice` (`*UrgentReminderDevice`) — tag ``json:"urgent_reminder_device,omitempty"``: UrgentReminderDevice holds the device registered for urgent reminders.
- `VerificationStatus` (`string`) — tag ``json:"verification_status"``: VerificationStatus is "unverified", "verified", "blocked", or "legacy".
- `WebsocketURL` (`string`) — tag ``json:"websocket_url"``: WebsocketURL is the internal Todoist realtime URL string.
- `WeekendStartDay` (`int`) — tag ``json:"weekend_start_day"``: WeekendStartDay is the weekday number (1..7) starting the weekend.

**Métodos:**

```go
func (u User) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes u while preserving any unknown JSON fields.

```go
func (u *User) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [User] while preserving unknown JSON fields.

#### `type UserService` (struct)

```go
type UserService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

UserService provides access to all 3 Todoist API v1 user and productivity
endpoints.

**Métodos:**

```go
func (s *UserService) Get(ctx context.Context) (User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `User`, `*Response`, `error`

Get retrieves the authenticated user's profile (GET /api/v1/user).

```go
func (s *UserService) ProductivityStats(ctx context.Context) (ProductivityStatsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ProductivityStatsResponse`, `*Response`, `error`

ProductivityStats returns the user's completed task statistics and karma
details (GET /api/v1/tasks/completed/stats).

```go
func (s *UserService) UpdateNotificationSetting(ctx context.Context, params NotificationSettingUpdate) (map[string]map[string]bool, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NotificationSettingUpdate`
- **Retornos:** `map[string]map[string]bool`, `*Response`, `error`

UpdateNotificationSetting updates a notification channel preference
(PUT /api/v1/notification_setting). Never retries automatically.

#### `type UserStatus` (struct)

```go
type UserStatus struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ActiveUntil is the RFC 3339 expiration timestamp of the status.
	ActiveUntil string `json:"active_until,omitempty"`
	// Emoji is the status emoji.
	Emoji string `json:"emoji,omitempty"`
	// Message is the status text.
	Message string `json:"message,omitempty"`
	// Effects holds active pause effects.
	Effects UserStatusEffects `json:"effects"`
}
```

UserStatus represents a collaborator's current status message and effects.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ActiveUntil` (`string`) — tag ``json:"active_until,omitempty"``: ActiveUntil is the RFC 3339 expiration timestamp of the status.
- `Emoji` (`string`) — tag ``json:"emoji,omitempty"``: Emoji is the status emoji.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is the status text.
- `Effects` (`UserStatusEffects`) — tag ``json:"effects"``: Effects holds active pause effects.

**Métodos:**

```go
func (s UserStatus) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes s while preserving any unknown JSON fields.

```go
func (s *UserStatus) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [UserStatus] while preserving unknown fields.

#### `type UserStatusEffect` (struct)

```go
type UserStatusEffect struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Scope defines what is affected by this status effect.
	Scope EffectScope `json:"scope"`
}
```

UserStatusEffect represents a single pause effect inside [UserStatusEffects].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Scope` (`EffectScope`) — tag ``json:"scope"``: Scope defines what is affected by this status effect.

**Métodos:**

```go
func (e UserStatusEffect) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes e while preserving any unknown JSON fields.

```go
func (e *UserStatusEffect) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [UserStatusEffect] while preserving unknown fields.

#### `type UserStatusEffects` (struct)

```go
type UserStatusEffects struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// PauseActivity pauses activity tracking when set.
	PauseActivity *UserStatusEffect `json:"pause_activity,omitempty"`
	// PauseNotifications pauses notifications when set.
	PauseNotifications *UserStatusEffect `json:"pause_notifications,omitempty"`
}
```

UserStatusEffects describes active side effects of a user's status.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `PauseActivity` (`*UserStatusEffect`) — tag ``json:"pause_activity,omitempty"``: PauseActivity pauses activity tracking when set.
- `PauseNotifications` (`*UserStatusEffect`) — tag ``json:"pause_notifications,omitempty"``: PauseNotifications pauses notifications when set.

**Métodos:**

```go
func (e UserStatusEffects) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes e while preserving any unknown JSON fields.

```go
func (e *UserStatusEffects) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [UserStatusEffects] while preserving unknown fields.

#### `type UserTemplateCreate` (struct)

```go
type UserTemplateCreate struct {
	// Name is the template name (required).
	Name string `json:"name"`
	// Description is the template description (required).
	Description string `json:"description"`
	// Color is the template color name or numeric ID (required).
	Color FlexString `json:"color"`
	// ProjectID is the source project ID (required).
	ProjectID string `json:"project_id"`
	// TemplateType is "project" (defaults to "project" when empty).
	TemplateType string `json:"template_type"`
	// ForWorkspace shares the template with the workspace when true.
	ForWorkspace *bool `json:"for_workspace,omitempty"`
	// Content holds optional explicit template content.
	Content *TemplateContent `json:"content,omitempty"`
}
```

UserTemplateCreate is the request body for
[TemplatesService.CreateUserTemplate].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the template name (required).
- `Description` (`string`) — tag ``json:"description"``: Description is the template description (required).
- `Color` (`FlexString`) — tag ``json:"color"``: Color is the template color name or numeric ID (required).
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the source project ID (required).
- `TemplateType` (`string`) — tag ``json:"template_type"``: TemplateType is "project" (defaults to "project" when empty).
- `ForWorkspace` (`*bool`) — tag ``json:"for_workspace,omitempty"``: ForWorkspace shares the template with the workspace when true.
- `Content` (`*TemplateContent`) — tag ``json:"content,omitempty"``: Content holds optional explicit template content.

#### `type UserTemplateImportFileParams` (struct)

```go
type UserTemplateImportFileParams struct {
	// Name is the template name (required).
	Name string
	// Description is the template description (required).
	Description string
	// Color is the template color name or numeric ID (required).
	Color FlexString
	// TemplateType is "project" (defaults to "project" when empty).
	TemplateType string
	// UploadedFileName is an optional uploaded file reference.
	UploadedFileName string
	// File is the CSV template file stream (required).
	File FileUpload
}
```

UserTemplateImportFileParams configures
[TemplatesService.ImportUserTemplateFile] (multipart/form-data).

**Campos:**

- `Name` (`string`): Name is the template name (required).
- `Description` (`string`): Description is the template description (required).
- `Color` (`FlexString`): Color is the template color name or numeric ID (required).
- `TemplateType` (`string`): TemplateType is "project" (defaults to "project" when empty).
- `UploadedFileName` (`string`): UploadedFileName is an optional uploaded file reference.
- `File` (`FileUpload`): File is the CSV template file stream (required).

#### `type UserTemplateImportRequest` (struct)

```go
type UserTemplateImportRequest struct {
	// Name is the template name (required).
	Name string `json:"name"`
	// Description is the template description.
	Description string `json:"description,omitempty"`
	// Color is the template color name or numeric ID.
	Color FlexString `json:"color,omitempty"`
	// TemplateType is "project" (defaults to "project" when empty).
	TemplateType string `json:"template_type,omitempty"`
	// UploadedFileName references a previously uploaded template file name.
	UploadedFileName string `json:"uploaded_file_name,omitempty"`
	// Content holds optional explicit template content.
	Content *TemplateContent `json:"content,omitempty"`
}
```

UserTemplateImportRequest is the JSON request body for
[TemplatesService.ImportUserTemplate].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the template name (required).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the template description.
- `Color` (`FlexString`) — tag ``json:"color,omitempty"``: Color is the template color name or numeric ID.
- `TemplateType` (`string`) — tag ``json:"template_type,omitempty"``: TemplateType is "project" (defaults to "project" when empty).
- `UploadedFileName` (`string`) — tag ``json:"uploaded_file_name,omitempty"``: UploadedFileName references a previously uploaded template file name.
- `Content` (`*TemplateContent`) — tag ``json:"content,omitempty"``: Content holds optional explicit template content.

#### `type UserTemplateUpdate` (struct)

```go
type UserTemplateUpdate struct {
	// Name updates the template name.
	Name Optional[string] `json:"name,omitzero"`
	// Description updates the template description.
	Description Optional[string] `json:"description,omitzero"`
	// Color updates the template color.
	Color Optional[FlexString] `json:"color,omitzero"`
	// ProjectID updates the source project ID.
	ProjectID Optional[string] `json:"project_id,omitzero"`
	// WorkspaceID updates the workspace ID.
	WorkspaceID Optional[string] `json:"workspace_id,omitzero"`
	// SharedWithWorkspaceMembers updates workspace sharing.
	SharedWithWorkspaceMembers Optional[bool] `json:"shared_with_workspace_members,omitzero"`
	// Content updates the structured template content.
	Content Optional[TemplateContent] `json:"content,omitzero"`
}
```

UserTemplateUpdate is the request body for
[TemplatesService.UpdateUserTemplate].

**Campos:**

- `Name` (`Optional[string]`) — tag ``json:"name,omitzero"``: Name updates the template name.
- `Description` (`Optional[string]`) — tag ``json:"description,omitzero"``: Description updates the template description.
- `Color` (`Optional[FlexString]`) — tag ``json:"color,omitzero"``: Color updates the template color.
- `ProjectID` (`Optional[string]`) — tag ``json:"project_id,omitzero"``: ProjectID updates the source project ID.
- `WorkspaceID` (`Optional[string]`) — tag ``json:"workspace_id,omitzero"``: WorkspaceID updates the workspace ID.
- `SharedWithWorkspaceMembers` (`Optional[bool]`) — tag ``json:"shared_with_workspace_members,omitzero"``: SharedWithWorkspaceMembers updates workspace sharing.
- `Content` (`Optional[TemplateContent]`) — tag ``json:"content,omitzero"``: Content updates the structured template content.

#### `type UserViewOptions` (struct)

```go
type UserViewOptions struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the view options identifier.
	ID string `json:"id"`
	// ObjectID is the associated project, label, or filter ID, if any.
	ObjectID string `json:"object_id,omitempty"`
	// ViewType is the view target ("PROJECT", "TODAY", "UPCOMING", etc.).
	ViewType string `json:"view_type"`
	// ViewMode is "LIST", "BOARD", "CALENDAR", or "TABLE".
	ViewMode string `json:"view_mode"`
	// FilteredBy is the active filter expression, if any.
	FilteredBy string `json:"filtered_by,omitempty"`
	// GroupedBy is the active grouping key, if any.
	GroupedBy string `json:"grouped_by,omitempty"`
	// SortedBy is the active sort key, if any.
	SortedBy string `json:"sorted_by,omitempty"`
	// SortOrder is "ASC" or "DESC".
	SortOrder string `json:"sort_order"`
	// ShowCompletedTasks reports whether completed tasks are displayed.
	ShowCompletedTasks bool `json:"show_completed_tasks"`
	// IsDeleted is false for active view options.
	IsDeleted bool `json:"is_deleted,omitempty"`
	// CalendarSettings holds optional calendar settings.
	CalendarSettings *CalendarSettings `json:"calendar_settings,omitempty"`
	// PropertySettings holds optional table column settings.
	PropertySettings *PropertySettings `json:"property_settings,omitempty"`
}
```

UserViewOptions represents saved view preferences in setup templates and
Sync responses (UserViewOptionsSyncView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the view options identifier.
- `ObjectID` (`string`) — tag ``json:"object_id,omitempty"``: ObjectID is the associated project, label, or filter ID, if any.
- `ViewType` (`string`) — tag ``json:"view_type"``: ViewType is the view target ("PROJECT", "TODAY", "UPCOMING", etc.).
- `ViewMode` (`string`) — tag ``json:"view_mode"``: ViewMode is "LIST", "BOARD", "CALENDAR", or "TABLE".
- `FilteredBy` (`string`) — tag ``json:"filtered_by,omitempty"``: FilteredBy is the active filter expression, if any.
- `GroupedBy` (`string`) — tag ``json:"grouped_by,omitempty"``: GroupedBy is the active grouping key, if any.
- `SortedBy` (`string`) — tag ``json:"sorted_by,omitempty"``: SortedBy is the active sort key, if any.
- `SortOrder` (`string`) — tag ``json:"sort_order"``: SortOrder is "ASC" or "DESC".
- `ShowCompletedTasks` (`bool`) — tag ``json:"show_completed_tasks"``: ShowCompletedTasks reports whether completed tasks are displayed.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted,omitempty"``: IsDeleted is false for active view options.
- `CalendarSettings` (`*CalendarSettings`) — tag ``json:"calendar_settings,omitempty"``: CalendarSettings holds optional calendar settings.
- `PropertySettings` (`*PropertySettings`) — tag ``json:"property_settings,omitempty"``: PropertySettings holds optional table column settings.

**Métodos:**

```go
func (v UserViewOptions) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes v while preserving any unknown JSON fields.

```go
func (v *UserViewOptions) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [UserViewOptions] while preserving unknown fields.

#### `type WebhookEvent` (struct)

```go
type WebhookEvent struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// DeliveryID is the value of the X-Todoist-Delivery-ID header, preserved
	// across retries so receivers can deduplicate deliveries.
	DeliveryID string `json:"-"`
	// EventName identifies which of the 25 Todoist webhook events occurred.
	EventName WebhookEventName `json:"event_name"`
	// UserID is the identifier of the Todoist user whose account triggered the
	// event.
	UserID string `json:"user_id"`
	// Version is the webhook payload schema version string.
	Version string `json:"version,omitempty"`
	// TriggeredAt is the RFC 3339 timestamp when the event was triggered.
	TriggeredAt string `json:"triggered_at,omitempty"`
	// Initiator describes the user who initiated the action, when present.
	Initiator *WebhookInitiator `json:"initiator,omitempty"`
	// EventData holds the raw JSON object of the affected resource (task,
	// comment, project, section, label, filter, or reminder).
	EventData json.RawMessage `json:"event_data"`
	// EventDataExtra holds optional extra event metadata (for example, old_item
	// or update_intent on item:updated).
	EventDataExtra json.RawMessage `json:"event_data_extra,omitempty"`
}
```

WebhookEvent represents a verified webhook delivery from Todoist.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `DeliveryID` (`string`) — tag ``json:"-"``: DeliveryID is the value of the X-Todoist-Delivery-ID header, preserved
- `EventName` (`WebhookEventName`) — tag ``json:"event_name"``: EventName identifies which of the 25 Todoist webhook events occurred.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the identifier of the Todoist user whose account triggered the
- `Version` (`string`) — tag ``json:"version,omitempty"``: Version is the webhook payload schema version string.
- `TriggeredAt` (`string`) — tag ``json:"triggered_at,omitempty"``: TriggeredAt is the RFC 3339 timestamp when the event was triggered.
- `Initiator` (`*WebhookInitiator`) — tag ``json:"initiator,omitempty"``: Initiator describes the user who initiated the action, when present.
- `EventData` (`json.RawMessage`) — tag ``json:"event_data"``: EventData holds the raw JSON object of the affected resource (task,
- `EventDataExtra` (`json.RawMessage`) — tag ``json:"event_data_extra,omitempty"``: EventDataExtra holds optional extra event metadata (for example, old_item

**Construtores:**

```go
func ParseWebhook(payload []byte, header http.Header, clientSecret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `clientSecret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhook verifies payload using [VerifyWebhook], decodes the JSON
payload into a [WebhookEvent], and populates DeliveryID from
X-Todoist-Delivery-ID.

```go
func ReadAndParseWebhook(r io.Reader, header http.Header, clientSecret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `r io.Reader`, `header http.Header`, `clientSecret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ReadAndParseWebhook reads up to the configured byte limit (default 1 MiB)
from r, verifies the Todoist HMAC-SHA256 signature, and returns the decoded
[WebhookEvent] with DeliveryID populated. It returns
[ErrWebhookPayloadTooLarge] if r exceeds the limit.

Remember to respond with HTTP 200 OK in your HTTP handler so Todoist marks
the delivery as successful.

**Métodos:**

```go
func (w WebhookEvent) DecodeEventData(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

DecodeEventData decodes w.EventData into dst.

```go
func (w WebhookEvent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes w while preserving any unknown JSON fields.

```go
func (w *WebhookEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookEvent] while preserving unknown JSON fields.

#### `type WebhookEventName` (named)

```go
type WebhookEventName string
```

WebhookEventName identifies one of the 25 official Todoist webhook event
types. Note that webhook event names use Todoist's Sync terminology
("item:*", "note:*") rather than REST terminology ("task", "comment").

#### `type WebhookInitiator` (struct)

```go
type WebhookInitiator struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Email is the initiator's email address.
	Email string `json:"email,omitempty"`
	// FullName is the initiator's display name.
	FullName string `json:"full_name,omitempty"`
	// ID is the initiator's user ID.
	ID string `json:"id,omitempty"`
	// ImageID is the initiator's avatar image identifier, if set.
	ImageID string `json:"image_id,omitempty"`
	// IsPremium reports whether the initiator has a paid plan.
	IsPremium bool `json:"is_premium,omitempty"`
}
```

WebhookInitiator describes the user who triggered a webhook event.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the initiator's email address.
- `FullName` (`string`) — tag ``json:"full_name,omitempty"``: FullName is the initiator's display name.
- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the initiator's user ID.
- `ImageID` (`string`) — tag ``json:"image_id,omitempty"``: ImageID is the initiator's avatar image identifier, if set.
- `IsPremium` (`bool`) — tag ``json:"is_premium,omitempty"``: IsPremium reports whether the initiator has a paid plan.

**Métodos:**

```go
func (w WebhookInitiator) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes w while preserving any unknown JSON fields.

```go
func (w *WebhookInitiator) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookInitiator] while preserving unknown fields.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures [VerifyWebhook], [ParseWebhook], and
[ReadAndParseWebhook].

**Construtores:**

```go
func WithWebhookHeader(name string) WebhookOption
```

- **Parâmetros:** `name string`
- **Retornos:** `WebhookOption`

WithWebhookHeader overrides the HTTP header name inspected for the webhook
signature (default [DefaultWebhookHeader]).

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `WebhookOption`

WithWebhookMaxBytes overrides the maximum webhook body size read by
[ReadAndParseWebhook] (default [DefaultMaxWebhookBytes]). Non-positive values
keep the default.

#### `type WeeklyCompletionItem` (struct)

```go
type WeeklyCompletionItem struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// From is the week start date.
	From string `json:"from"`
	// To is the week end date.
	To string `json:"to"`
	// Items breaks down completed tasks by project.
	Items []ProjectCompletedItem `json:"items"`
	// TotalCompleted is the total tasks completed in the week.
	TotalCompleted int `json:"total_completed"`
}
```

WeeklyCompletionItem summarizes completed tasks across a week range.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `From` (`string`) — tag ``json:"from"``: From is the week start date.
- `To` (`string`) — tag ``json:"to"``: To is the week end date.
- `Items` (`[]ProjectCompletedItem`) — tag ``json:"items"``: Items breaks down completed tasks by project.
- `TotalCompleted` (`int`) — tag ``json:"total_completed"``: TotalCompleted is the total tasks completed in the week.

**Métodos:**

```go
func (w WeeklyCompletionItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes w while preserving any unknown JSON fields.

```go
func (w *WeeklyCompletionItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WeeklyCompletionItem] while preserving unknown fields.

#### `type Workspace` (struct)

```go
type Workspace struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the workspace ID.
	ID string `json:"id"`
	// Name is the workspace name.
	Name string `json:"name"`
	// Description is the workspace description.
	Description string `json:"description"`
	// Plan is "STARTER" or "BUSINESS".
	Plan string `json:"plan"`
	// Role is the current user's role in the workspace, if any.
	Role WorkspaceRole `json:"role,omitempty"`
	// CreatorID is the user ID that created the workspace.
	CreatorID string `json:"creator_id"`
	// CreatedAt is the RFC 3339 creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// InviteCode is the workspace invite code, if enabled.
	InviteCode string `json:"invite_code,omitempty"`
	// DomainName is the associated email domain name, if configured.
	DomainName string `json:"domain_name,omitempty"`
	// DomainDiscovery reports whether domain-based discovery is enabled.
	DomainDiscovery bool `json:"domain_discovery"`
	// RestrictEmailDomains restricts invites to the configured domain when true.
	RestrictEmailDomains bool `json:"restrict_email_domains"`
	// IsGuestAllowed reports whether guests may join the workspace.
	IsGuestAllowed bool `json:"is_guest_allowed"`
	// IsLinkSharingEnabled reports whether public link sharing is enabled.
	IsLinkSharingEnabled *bool `json:"is_link_sharing_enabled,omitempty"`
	// IsTrialPending reports whether a trial is pending.
	IsTrialPending bool `json:"is_trial_pending"`
	// IsCollapsed reports whether the workspace is collapsed in the sidebar.
	IsCollapsed bool `json:"is_collapsed"`
	// IsDeleted reports whether the workspace has been deleted.
	IsDeleted bool `json:"is_deleted"`
	// AdminSortingApplied reports whether admin project sorting is active.
	AdminSortingApplied bool `json:"admin_sorting_applied"`
	// UserSortingApplied reports whether user project sorting is active.
	UserSortingApplied bool `json:"user_sorting_applied"`
	// ProjectSortPreference is "MANUAL", "A_TO_Z", or "Z_TO_A".
	ProjectSortPreference string `json:"project_sort_preference"`
	// CurrentActiveProjects is the count of active workspace projects.
	CurrentActiveProjects *int `json:"current_active_projects,omitempty"`
	// CurrentMemberCount is the count of active workspace members.
	CurrentMemberCount *int `json:"current_member_count,omitempty"`
	// CurrentTemplateCount is the count of workspace templates.
	CurrentTemplateCount *int `json:"current_template_count,omitempty"`
	// DefaultCollaborators lists default collaborators for new projects.
	DefaultCollaborators DefaultCollaborators `json:"default_collaborators"`
	// Limits holds current and upcoming plan limits.
	Limits WorkspaceLimits `json:"limits"`
	// LogoSmall is the small workspace logo URL.
	LogoSmall string `json:"logo_small,omitempty"`
	// LogoMedium is the medium workspace logo URL.
	LogoMedium string `json:"logo_medium,omitempty"`
	// LogoBig is the big workspace logo URL.
	LogoBig string `json:"logo_big,omitempty"`
	// LogoS640 is the 640px workspace logo URL.
	LogoS640 string `json:"logo_s640,omitempty"`
	// MemberCountByType breaks down member counts by role.
	MemberCountByType map[string]int `json:"member_count_by_type,omitempty"`
	// PendingInvitations lists pending invitation email addresses.
	PendingInvitations []string `json:"pending_invitations"`
	// PendingInvitesByType breaks down pending invitations by role.
	PendingInvitesByType map[string]int `json:"pending_invites_by_type,omitempty"`
	// Properties holds workspace properties with unknown keys preserved in Extra.
	Properties *PublicWorkspaceProperties `json:"properties,omitempty"`
}
```

Workspace represents a Todoist team workspace (WorkspaceSyncView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id"``: ID is the workspace ID.
- `Name` (`string`) — tag ``json:"name"``: Name is the workspace name.
- `Description` (`string`) — tag ``json:"description"``: Description is the workspace description.
- `Plan` (`string`) — tag ``json:"plan"``: Plan is "STARTER" or "BUSINESS".
- `Role` (`WorkspaceRole`) — tag ``json:"role,omitempty"``: Role is the current user's role in the workspace, if any.
- `CreatorID` (`string`) — tag ``json:"creator_id"``: CreatorID is the user ID that created the workspace.
- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt is the RFC 3339 creation timestamp.
- `InviteCode` (`string`) — tag ``json:"invite_code,omitempty"``: InviteCode is the workspace invite code, if enabled.
- `DomainName` (`string`) — tag ``json:"domain_name,omitempty"``: DomainName is the associated email domain name, if configured.
- `DomainDiscovery` (`bool`) — tag ``json:"domain_discovery"``: DomainDiscovery reports whether domain-based discovery is enabled.
- `RestrictEmailDomains` (`bool`) — tag ``json:"restrict_email_domains"``: RestrictEmailDomains restricts invites to the configured domain when true.
- `IsGuestAllowed` (`bool`) — tag ``json:"is_guest_allowed"``: IsGuestAllowed reports whether guests may join the workspace.
- `IsLinkSharingEnabled` (`*bool`) — tag ``json:"is_link_sharing_enabled,omitempty"``: IsLinkSharingEnabled reports whether public link sharing is enabled.
- `IsTrialPending` (`bool`) — tag ``json:"is_trial_pending"``: IsTrialPending reports whether a trial is pending.
- `IsCollapsed` (`bool`) — tag ``json:"is_collapsed"``: IsCollapsed reports whether the workspace is collapsed in the sidebar.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted"``: IsDeleted reports whether the workspace has been deleted.
- `AdminSortingApplied` (`bool`) — tag ``json:"admin_sorting_applied"``: AdminSortingApplied reports whether admin project sorting is active.
- `UserSortingApplied` (`bool`) — tag ``json:"user_sorting_applied"``: UserSortingApplied reports whether user project sorting is active.
- `ProjectSortPreference` (`string`) — tag ``json:"project_sort_preference"``: ProjectSortPreference is "MANUAL", "A_TO_Z", or "Z_TO_A".
- `CurrentActiveProjects` (`*int`) — tag ``json:"current_active_projects,omitempty"``: CurrentActiveProjects is the count of active workspace projects.
- `CurrentMemberCount` (`*int`) — tag ``json:"current_member_count,omitempty"``: CurrentMemberCount is the count of active workspace members.
- `CurrentTemplateCount` (`*int`) — tag ``json:"current_template_count,omitempty"``: CurrentTemplateCount is the count of workspace templates.
- `DefaultCollaborators` (`DefaultCollaborators`) — tag ``json:"default_collaborators"``: DefaultCollaborators lists default collaborators for new projects.
- `Limits` (`WorkspaceLimits`) — tag ``json:"limits"``: Limits holds current and upcoming plan limits.
- `LogoSmall` (`string`) — tag ``json:"logo_small,omitempty"``: LogoSmall is the small workspace logo URL.
- `LogoMedium` (`string`) — tag ``json:"logo_medium,omitempty"``: LogoMedium is the medium workspace logo URL.
- `LogoBig` (`string`) — tag ``json:"logo_big,omitempty"``: LogoBig is the big workspace logo URL.
- `LogoS640` (`string`) — tag ``json:"logo_s640,omitempty"``: LogoS640 is the 640px workspace logo URL.
- `MemberCountByType` (`map[string]int`) — tag ``json:"member_count_by_type,omitempty"``: MemberCountByType breaks down member counts by role.
- `PendingInvitations` (`[]string`) — tag ``json:"pending_invitations"``: PendingInvitations lists pending invitation email addresses.
- `PendingInvitesByType` (`map[string]int`) — tag ``json:"pending_invites_by_type,omitempty"``: PendingInvitesByType breaks down pending invitations by role.
- `Properties` (`*PublicWorkspaceProperties`) — tag ``json:"properties,omitempty"``: Properties holds workspace properties with unknown keys preserved in Extra.

**Métodos:**

```go
func (w Workspace) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes w while preserving any unknown JSON fields.

```go
func (w *Workspace) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Workspace] while preserving unknown JSON fields.

#### `type WorkspaceCreate` (struct)

```go
type WorkspaceCreate struct {
	// Name is the workspace name (required).
	Name string `json:"name"`
	// Description is an optional workspace description.
	Description string `json:"description,omitempty"`
	// DomainName is an optional company domain name.
	DomainName string `json:"domain_name,omitempty"`
	// DomainDiscovery enables domain discovery when true.
	DomainDiscovery *bool `json:"domain_discovery,omitempty"`
	// RestrictEmailDomains restricts membership to DomainName when true.
	RestrictEmailDomains *bool `json:"restrict_email_domains,omitempty"`
	// IsGuestAllowed allows guest users when true.
	IsGuestAllowed *bool `json:"is_guest_allowed,omitempty"`
	// IsLinkSharingEnabled enables link sharing when true.
	IsLinkSharingEnabled *bool `json:"is_link_sharing_enabled,omitempty"`
	// IsTrialPending marks a pending trial when true.
	IsTrialPending *bool `json:"is_trial_pending,omitempty"`
	// CreationProperties holds optional creation-time metadata.
	CreationProperties *WorkspaceCreationProperties `json:"creation_properties,omitempty"`
	// Properties holds optional public workspace properties.
	Properties *PublicWorkspaceProperties `json:"properties,omitempty"`
}
```

WorkspaceCreate is the request body for [WorkspacesService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the workspace name (required).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional workspace description.
- `DomainName` (`string`) — tag ``json:"domain_name,omitempty"``: DomainName is an optional company domain name.
- `DomainDiscovery` (`*bool`) — tag ``json:"domain_discovery,omitempty"``: DomainDiscovery enables domain discovery when true.
- `RestrictEmailDomains` (`*bool`) — tag ``json:"restrict_email_domains,omitempty"``: RestrictEmailDomains restricts membership to DomainName when true.
- `IsGuestAllowed` (`*bool`) — tag ``json:"is_guest_allowed,omitempty"``: IsGuestAllowed allows guest users when true.
- `IsLinkSharingEnabled` (`*bool`) — tag ``json:"is_link_sharing_enabled,omitempty"``: IsLinkSharingEnabled enables link sharing when true.
- `IsTrialPending` (`*bool`) — tag ``json:"is_trial_pending,omitempty"``: IsTrialPending marks a pending trial when true.
- `CreationProperties` (`*WorkspaceCreationProperties`) — tag ``json:"creation_properties,omitempty"``: CreationProperties holds optional creation-time metadata.
- `Properties` (`*PublicWorkspaceProperties`) — tag ``json:"properties,omitempty"``: Properties holds optional public workspace properties.

#### `type WorkspaceCreationProperties` (struct)

```go
type WorkspaceCreationProperties struct {
	// TeamOnboardedVariant is the optional onboarding experiment variant.
	TeamOnboardedVariant string `json:"team_onboarded_variant,omitempty"`
}
```

WorkspaceCreationProperties holds optional metadata passed when creating a
workspace.

**Campos:**

- `TeamOnboardedVariant` (`string`) — tag ``json:"team_onboarded_variant,omitempty"``: TeamOnboardedVariant is the optional onboarding experiment variant.

#### `type WorkspaceInvitation` (struct)

```go
type WorkspaceInvitation struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ID is the invitation ID.
	ID string `json:"id,omitempty"`
	// WorkspaceID is the target workspace ID.
	WorkspaceID string `json:"workspace_id"`
	// InviterID is the user ID that sent the invitation.
	InviterID string `json:"inviter_id"`
	// UserEmail is the invited email address.
	UserEmail string `json:"user_email"`
	// Role is the invited workspace role.
	Role WorkspaceRole `json:"role"`
	// App is the product app ("todoist", "comms", "automations").
	App string `json:"app,omitempty"`
}
```

WorkspaceInvitation represents a pending or resolved workspace invitation.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the invitation ID.
- `WorkspaceID` (`string`) — tag ``json:"workspace_id"``: WorkspaceID is the target workspace ID.
- `InviterID` (`string`) — tag ``json:"inviter_id"``: InviterID is the user ID that sent the invitation.
- `UserEmail` (`string`) — tag ``json:"user_email"``: UserEmail is the invited email address.
- `Role` (`WorkspaceRole`) — tag ``json:"role"``: Role is the invited workspace role.
- `App` (`string`) — tag ``json:"app,omitempty"``: App is the product app ("todoist", "comms", "automations").

**Métodos:**

```go
func (w WorkspaceInvitation) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes w while preserving any unknown JSON fields.

```go
func (w *WorkspaceInvitation) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WorkspaceInvitation] while preserving unknown fields.

#### `type WorkspaceInvitationDeleteRequest` (struct)

```go
type WorkspaceInvitationDeleteRequest struct {
	// WorkspaceID is the workspace ID (required).
	WorkspaceID int64 `json:"workspace_id"`
	// UserEmail is the invited email address to revoke (required).
	UserEmail string `json:"user_email"`
}
```

WorkspaceInvitationDeleteRequest is the request body for
[WorkspacesService.DeleteInvitation].

**Campos:**

- `WorkspaceID` (`int64`) — tag ``json:"workspace_id"``: WorkspaceID is the workspace ID (required).
- `UserEmail` (`string`) — tag ``json:"user_email"``: UserEmail is the invited email address to revoke (required).

#### `type WorkspaceInviteUsersRequest` (struct)

```go
type WorkspaceInviteUsersRequest struct {
	// EmailList lists the email addresses to invite (required).
	EmailList []string `json:"email_list"`
	// Role sets the invited role ("ADMIN", "MEMBER", or "GUEST").
	Role WorkspaceRole `json:"role,omitempty"`
	// App selects the product app ("todoist", "comms", or "automations").
	App string `json:"app,omitempty"`
}
```

WorkspaceInviteUsersRequest is the request body for
[WorkspacesService.InviteUsers].

**Campos:**

- `EmailList` (`[]string`) — tag ``json:"email_list"``: EmailList lists the email addresses to invite (required).
- `Role` (`WorkspaceRole`) — tag ``json:"role,omitempty"``: Role sets the invited role ("ADMIN", "MEMBER", or "GUEST").
- `App` (`string`) — tag ``json:"app,omitempty"``: App selects the product app ("todoist", "comms", or "automations").

**Métodos:**

```go
func (r WorkspaceInviteUsersRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes WorkspaceInviteUsersRequest ensuring required EmailList
never serializes as JSON null without mutating the caller's value.

#### `type WorkspaceInviteUsersResponse` (struct)

```go
type WorkspaceInviteUsersResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// InvitedEmails lists the email addresses that were sent invitations.
	InvitedEmails []string `json:"invited_emails"`
}
```

WorkspaceInviteUsersResponse is returned by [WorkspacesService.InviteUsers].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `InvitedEmails` (`[]string`) — tag ``json:"invited_emails"``: InvitedEmails lists the email addresses that were sent invitations.

**Métodos:**

```go
func (r WorkspaceInviteUsersResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *WorkspaceInviteUsersResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WorkspaceInviteUsersResponse] while preserving unknown fields.

#### `type WorkspaceJoinRequest` (struct)

```go
type WorkspaceJoinRequest struct {
	// InviteCode is the workspace invite code, if joining by code.
	InviteCode string `json:"invite_code,omitempty"`
	// WorkspaceID is the workspace ID, if joining by workspace ID.
	WorkspaceID *int64 `json:"workspace_id,omitempty"`
}
```

WorkspaceJoinRequest is the request body for [WorkspacesService.Join].

**Campos:**

- `InviteCode` (`string`) — tag ``json:"invite_code,omitempty"``: InviteCode is the workspace invite code, if joining by code.
- `WorkspaceID` (`*int64`) — tag ``json:"workspace_id,omitempty"``: WorkspaceID is the workspace ID, if joining by workspace ID.

#### `type WorkspaceLimits` (struct)

```go
type WorkspaceLimits struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// Current holds the active plan limits.
	Current WorkspacePlanLimitSettings `json:"current"`
	// Next holds the scheduled next-tier limits, if any.
	Next *WorkspacePlanLimitSettings `json:"next,omitempty"`
}
```

WorkspaceLimits holds current and upcoming workspace plan limits.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `Current` (`WorkspacePlanLimitSettings`) — tag ``json:"current"``: Current holds the active plan limits.
- `Next` (`*WorkspacePlanLimitSettings`) — tag ``json:"next,omitempty"``: Next holds the scheduled next-tier limits, if any.

**Métodos:**

```go
func (w WorkspaceLimits) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes w while preserving any unknown JSON fields.

```go
func (w *WorkspaceLimits) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [WorkspaceLimits] while preserving unknown fields.

#### `type WorkspaceLogoParams` (struct)

```go
type WorkspaceLogoParams struct {
	// WorkspaceID is the target workspace ID (required).
	WorkspaceID int64
	// File is the image file stream to upload (required).
	File FileUpload
	// Delete removes the workspace logo when true.
	Delete *bool
}
```

WorkspaceLogoParams configures [WorkspacesService.UpdateLogo].

**Campos:**

- `WorkspaceID` (`int64`): WorkspaceID is the target workspace ID (required).
- `File` (`FileUpload`): File is the image file stream to upload (required).
- `Delete` (`*bool`): Delete removes the workspace logo when true.

#### `type WorkspaceMember` (struct)

```go
type WorkspaceMember struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// UserID is the member's user ID.
	UserID string `json:"user_id"`
	// WorkspaceID is the workspace ID.
	WorkspaceID string `json:"workspace_id"`
	// FullName is the member's display name.
	FullName string `json:"full_name"`
	// UserEmail is the member's email address.
	UserEmail string `json:"user_email"`
	// ImageID is the member's avatar image ID, if set.
	ImageID string `json:"image_id,omitempty"`
	// Role is the member's workspace role.
	Role WorkspaceRole `json:"role"`
	// Timezone is the member's IANA timezone name.
	Timezone string `json:"timezone"`
	// IsAgent reports whether the member is an agent account.
	IsAgent bool `json:"is_agent,omitempty"`
	// IsDeleted reports whether the member account is deleted.
	IsDeleted bool `json:"is_deleted,omitempty"`
}
```

WorkspaceMember represents a member returned by [WorkspacesService.ListUsers]
(MemberView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the member's user ID.
- `WorkspaceID` (`string`) — tag ``json:"workspace_id"``: WorkspaceID is the workspace ID.
- `FullName` (`string`) — tag ``json:"full_name"``: FullName is the member's display name.
- `UserEmail` (`string`) — tag ``json:"user_email"``: UserEmail is the member's email address.
- `ImageID` (`string`) — tag ``json:"image_id,omitempty"``: ImageID is the member's avatar image ID, if set.
- `Role` (`WorkspaceRole`) — tag ``json:"role"``: Role is the member's workspace role.
- `Timezone` (`string`) — tag ``json:"timezone"``: Timezone is the member's IANA timezone name.
- `IsAgent` (`bool`) — tag ``json:"is_agent,omitempty"``: IsAgent reports whether the member is an agent account.
- `IsDeleted` (`bool`) — tag ``json:"is_deleted,omitempty"``: IsDeleted reports whether the member account is deleted.

**Métodos:**

```go
func (m WorkspaceMember) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes m while preserving any unknown JSON fields.

```go
func (m *WorkspaceMember) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WorkspaceMember] while preserving unknown fields.

#### `type WorkspacePlanDetails` (struct)

```go
type WorkspacePlanDetails struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// WorkspaceID is the numeric workspace ID.
	WorkspaceID int64 `json:"workspace_id"`
	// CurrentPlan is "Business" or "Starter".
	CurrentPlan string `json:"current_plan"`
	// CurrentPlanStatus is "Active", "Downgraded", "Cancelled", or "NeverSubscribed".
	CurrentPlanStatus string `json:"current_plan_status"`
	// CurrentActiveProjects is the current count of active projects.
	CurrentActiveProjects int `json:"current_active_projects"`
	// MaximumActiveProjects is the active project limit.
	MaximumActiveProjects int `json:"maximum_active_projects"`
	// CurrentMemberCount is the current workspace member count.
	CurrentMemberCount int `json:"current_member_count"`
	// CancelAtPeriodEnd reports whether the subscription cancels at period end.
	CancelAtPeriodEnd bool `json:"cancel_at_period_end"`
	// DowngradeAt is the scheduled downgrade timestamp, if any.
	DowngradeAt string `json:"downgrade_at,omitempty"`
	// HasBillingPortal reports whether a billing portal link is available.
	HasBillingPortal bool `json:"has_billing_portal"`
	// HasBillingPortalSwitchToAnnual reports whether annual switch is available.
	HasBillingPortalSwitchToAnnual bool `json:"has_billing_portal_switch_to_annual"`
	// HasTrialed reports whether the workspace has previously used a trial.
	HasTrialed bool `json:"has_trialed"`
	// IsTrialing reports whether the workspace is currently in a trial.
	IsTrialing bool `json:"is_trialing"`
	// TrialEndsAt is the trial end timestamp, if trialing.
	TrialEndsAt string `json:"trial_ends_at,omitempty"`
	// TrialGrant holds trial grant metadata, if any.
	TrialGrant *TrialGrant `json:"trial_grant,omitempty"`
	// PlanPrice holds the active plan price, when known.
	PlanPrice *PlanPrice `json:"plan_price,omitempty"`
	// PriceList lists available plan prices for the workspace country.
	PriceList []FormattedPriceListing `json:"price_list"`
}
```

WorkspacePlanDetails is returned by [WorkspacesService.PlanDetails].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `WorkspaceID` (`int64`) — tag ``json:"workspace_id"``: WorkspaceID is the numeric workspace ID.
- `CurrentPlan` (`string`) — tag ``json:"current_plan"``: CurrentPlan is "Business" or "Starter".
- `CurrentPlanStatus` (`string`) — tag ``json:"current_plan_status"``: CurrentPlanStatus is "Active", "Downgraded", "Cancelled", or "NeverSubscribed".
- `CurrentActiveProjects` (`int`) — tag ``json:"current_active_projects"``: CurrentActiveProjects is the current count of active projects.
- `MaximumActiveProjects` (`int`) — tag ``json:"maximum_active_projects"``: MaximumActiveProjects is the active project limit.
- `CurrentMemberCount` (`int`) — tag ``json:"current_member_count"``: CurrentMemberCount is the current workspace member count.
- `CancelAtPeriodEnd` (`bool`) — tag ``json:"cancel_at_period_end"``: CancelAtPeriodEnd reports whether the subscription cancels at period end.
- `DowngradeAt` (`string`) — tag ``json:"downgrade_at,omitempty"``: DowngradeAt is the scheduled downgrade timestamp, if any.
- `HasBillingPortal` (`bool`) — tag ``json:"has_billing_portal"``: HasBillingPortal reports whether a billing portal link is available.
- `HasBillingPortalSwitchToAnnual` (`bool`) — tag ``json:"has_billing_portal_switch_to_annual"``: HasBillingPortalSwitchToAnnual reports whether annual switch is available.
- `HasTrialed` (`bool`) — tag ``json:"has_trialed"``: HasTrialed reports whether the workspace has previously used a trial.
- `IsTrialing` (`bool`) — tag ``json:"is_trialing"``: IsTrialing reports whether the workspace is currently in a trial.
- `TrialEndsAt` (`string`) — tag ``json:"trial_ends_at,omitempty"``: TrialEndsAt is the trial end timestamp, if trialing.
- `TrialGrant` (`*TrialGrant`) — tag ``json:"trial_grant,omitempty"``: TrialGrant holds trial grant metadata, if any.
- `PlanPrice` (`*PlanPrice`) — tag ``json:"plan_price,omitempty"``: PlanPrice holds the active plan price, when known.
- `PriceList` (`[]FormattedPriceListing`) — tag ``json:"price_list"``: PriceList lists available plan prices for the workspace country.

**Métodos:**

```go
func (d WorkspacePlanDetails) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d while preserving any unknown JSON fields.

```go
func (d *WorkspacePlanDetails) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [WorkspacePlanDetails] while preserving unknown fields.

#### `type WorkspacePlanLimitSettings` (struct)

```go
type WorkspacePlanLimitSettings struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// PlanName is the workspace plan name.
	PlanName string `json:"plan_name"`
	// AdminTools reports whether admin tools are enabled.
	AdminTools bool `json:"admin_tools,omitempty"`
	// AdvancedPermissions reports whether advanced permissions are enabled.
	AdvancedPermissions bool `json:"advanced_permissions"`
	// AutomaticBackups reports whether automatic backups are enabled.
	AutomaticBackups bool `json:"automatic_backups"`
	// CalendarLayout reports whether calendar layout is enabled.
	CalendarLayout bool `json:"calendar_layout,omitempty"`
	// Durations reports whether task durations are enabled.
	Durations bool `json:"durations"`
	// EmailAIForwarding reports whether AI email forwarding is enabled.
	EmailAIForwarding bool `json:"email_ai_forwarding,omitempty"`
	// EmailForwarding reports whether email forwarding is enabled.
	EmailForwarding bool `json:"email_forwarding,omitempty"`
	// MaxCollaborators is the maximum collaborators per project.
	MaxCollaborators int `json:"max_collaborators"`
	// MaxFilters is the maximum filters allowed.
	MaxFilters int `json:"max_filters,omitempty"`
	// MaxFoldersPerWorkspace is the maximum folders in the workspace.
	MaxFoldersPerWorkspace int `json:"max_folders_per_workspace"`
	// MaxGuestsPerWorkspace is the maximum guests in the workspace.
	MaxGuestsPerWorkspace int `json:"max_guests_per_workspace"`
	// MaxLiveNotifications is the maximum live notifications retained.
	MaxLiveNotifications int `json:"max_live_notifications,omitempty"`
	// MaxMonthlyCapture is the monthly capture quota.
	MaxMonthlyCapture int `json:"max_monthly_capture,omitempty"`
	// MaxMonthlyRamble is the monthly ramble quota.
	MaxMonthlyRamble int `json:"max_monthly_ramble,omitempty"`
	// MaxProjects is the maximum projects allowed.
	MaxProjects int `json:"max_projects"`
	// MaxWorkspaceTemplates is the maximum workspace templates allowed.
	MaxWorkspaceTemplates int `json:"max_workspace_templates,omitempty"`
	// MaxWorkspaceUsers is the maximum workspace members allowed.
	MaxWorkspaceUsers int `json:"max_workspace_users,omitempty"`
	// MaxWorkspaces is the maximum workspaces allowed.
	MaxWorkspaces int `json:"max_workspaces,omitempty"`
	// ProjectIcons reports whether custom project icons are enabled.
	ProjectIcons bool `json:"project_icons,omitempty"`
	// ProjectInsights reports whether project insights are enabled.
	ProjectInsights bool `json:"project_insights,omitempty"`
	// Reminders reports whether reminders are enabled.
	Reminders bool `json:"reminders"`
	// RemindersAtDue reports whether reminders at due time are enabled.
	RemindersAtDue bool `json:"reminders_at_due"`
	// SecurityControls reports whether workspace security controls are enabled.
	SecurityControls bool `json:"security_controls,omitempty"`
	// TableLayout reports whether table layout is enabled.
	TableLayout bool `json:"table_layout,omitempty"`
	// UploadLimitMB is the maximum upload file size in megabytes.
	UploadLimitMB int `json:"upload_limit_mb"`
}
```

WorkspacePlanLimitSettings describes feature flags and quotas for a
workspace plan tier.

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `PlanName` (`string`) — tag ``json:"plan_name"``: PlanName is the workspace plan name.
- `AdminTools` (`bool`) — tag ``json:"admin_tools,omitempty"``: AdminTools reports whether admin tools are enabled.
- `AdvancedPermissions` (`bool`) — tag ``json:"advanced_permissions"``: AdvancedPermissions reports whether advanced permissions are enabled.
- `AutomaticBackups` (`bool`) — tag ``json:"automatic_backups"``: AutomaticBackups reports whether automatic backups are enabled.
- `CalendarLayout` (`bool`) — tag ``json:"calendar_layout,omitempty"``: CalendarLayout reports whether calendar layout is enabled.
- `Durations` (`bool`) — tag ``json:"durations"``: Durations reports whether task durations are enabled.
- `EmailAIForwarding` (`bool`) — tag ``json:"email_ai_forwarding,omitempty"``: EmailAIForwarding reports whether AI email forwarding is enabled.
- `EmailForwarding` (`bool`) — tag ``json:"email_forwarding,omitempty"``: EmailForwarding reports whether email forwarding is enabled.
- `MaxCollaborators` (`int`) — tag ``json:"max_collaborators"``: MaxCollaborators is the maximum collaborators per project.
- `MaxFilters` (`int`) — tag ``json:"max_filters,omitempty"``: MaxFilters is the maximum filters allowed.
- `MaxFoldersPerWorkspace` (`int`) — tag ``json:"max_folders_per_workspace"``: MaxFoldersPerWorkspace is the maximum folders in the workspace.
- `MaxGuestsPerWorkspace` (`int`) — tag ``json:"max_guests_per_workspace"``: MaxGuestsPerWorkspace is the maximum guests in the workspace.
- `MaxLiveNotifications` (`int`) — tag ``json:"max_live_notifications,omitempty"``: MaxLiveNotifications is the maximum live notifications retained.
- `MaxMonthlyCapture` (`int`) — tag ``json:"max_monthly_capture,omitempty"``: MaxMonthlyCapture is the monthly capture quota.
- `MaxMonthlyRamble` (`int`) — tag ``json:"max_monthly_ramble,omitempty"``: MaxMonthlyRamble is the monthly ramble quota.
- `MaxProjects` (`int`) — tag ``json:"max_projects"``: MaxProjects is the maximum projects allowed.
- `MaxWorkspaceTemplates` (`int`) — tag ``json:"max_workspace_templates,omitempty"``: MaxWorkspaceTemplates is the maximum workspace templates allowed.
- `MaxWorkspaceUsers` (`int`) — tag ``json:"max_workspace_users,omitempty"``: MaxWorkspaceUsers is the maximum workspace members allowed.
- `MaxWorkspaces` (`int`) — tag ``json:"max_workspaces,omitempty"``: MaxWorkspaces is the maximum workspaces allowed.
- `ProjectIcons` (`bool`) — tag ``json:"project_icons,omitempty"``: ProjectIcons reports whether custom project icons are enabled.
- `ProjectInsights` (`bool`) — tag ``json:"project_insights,omitempty"``: ProjectInsights reports whether project insights are enabled.
- `Reminders` (`bool`) — tag ``json:"reminders"``: Reminders reports whether reminders are enabled.
- `RemindersAtDue` (`bool`) — tag ``json:"reminders_at_due"``: RemindersAtDue reports whether reminders at due time are enabled.
- `SecurityControls` (`bool`) — tag ``json:"security_controls,omitempty"``: SecurityControls reports whether workspace security controls are enabled.
- `TableLayout` (`bool`) — tag ``json:"table_layout,omitempty"``: TableLayout reports whether table layout is enabled.
- `UploadLimitMB` (`int`) — tag ``json:"upload_limit_mb"``: UploadLimitMB is the maximum upload file size in megabytes.

**Métodos:**

```go
func (w WorkspacePlanLimitSettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes w while preserving any unknown JSON fields.

```go
func (w *WorkspacePlanLimitSettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [WorkspacePlanLimitSettings] while preserving unknown fields.

#### `type WorkspaceProjectListItem` (struct)

```go
type WorkspaceProjectListItem struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// ProjectID is the project ID.
	ProjectID string `json:"project_id"`
	// WorkspaceID is the numeric workspace ID.
	WorkspaceID int64 `json:"workspace_id"`
	// Name is the project name.
	Name string `json:"name,omitempty"`
	// Description is the project description.
	Description string `json:"description,omitempty"`
	// Color is the numeric color ID, if set.
	Color *int `json:"color,omitempty"`
	// Icon is the project icon name, if set.
	Icon string `json:"icon,omitempty"`
	// FolderID is the folder ID, if set.
	FolderID *int64 `json:"folder_id,omitempty"`
	// DefaultOrderKey is the fractional indexing sort key.
	DefaultOrderKey string `json:"default_order_key,omitempty"`
	// Role is the user's collaborator role on the project, if any.
	Role string `json:"_role,omitempty"`
	// Access holds the project visibility and configuration.
	Access *ProjectAccess `json:"access,omitempty"`
	// PublicAccess reports whether the project has public access.
	PublicAccess bool `json:"public_access"`
	// InitiatedByUID is the user ID that created the project.
	InitiatedByUID int64 `json:"initiated_by_uid"`
	// IsArchived reports whether the project is archived.
	IsArchived bool `json:"is_archived,omitempty"`
	// ArchivedDate is the formatted archive date, if archived.
	ArchivedDate string `json:"archived_date,omitempty"`
	// ArchivedTimestamp is the Unix timestamp when archived.
	ArchivedTimestamp int64 `json:"archived_timestamp,omitempty"`
	// IsFrozen reports whether the project is frozen.
	IsFrozen bool `json:"is_frozen,omitempty"`
	// IsInviteOnly reports whether the project is invite-only.
	IsInviteOnly *bool `json:"is_invite_only,omitempty"`
	// IsProjectInsightsEnabled reports whether project insights are enabled.
	IsProjectInsightsEnabled bool `json:"is_project_insights_enabled,omitempty"`
	// Status is the workspace project status.
	Status ProjectStatus `json:"status,omitempty"`
	// ViewStyle is "LIST", "BOARD", "CALENDAR", or "TABLE".
	ViewStyle string `json:"view_style,omitempty"`
}
```

WorkspaceProjectListItem represents a project summary returned by
[WorkspacesService.ListActiveProjects] and
[WorkspacesService.ListArchivedProjects] (WorkspaceProjectListOrderKeyView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID is the project ID.
- `WorkspaceID` (`int64`) — tag ``json:"workspace_id"``: WorkspaceID is the numeric workspace ID.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the project name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the project description.
- `Color` (`*int`) — tag ``json:"color,omitempty"``: Color is the numeric color ID, if set.
- `Icon` (`string`) — tag ``json:"icon,omitempty"``: Icon is the project icon name, if set.
- `FolderID` (`*int64`) — tag ``json:"folder_id,omitempty"``: FolderID is the folder ID, if set.
- `DefaultOrderKey` (`string`) — tag ``json:"default_order_key,omitempty"``: DefaultOrderKey is the fractional indexing sort key.
- `Role` (`string`) — tag ``json:"_role,omitempty"``: Role is the user's collaborator role on the project, if any.
- `Access` (`*ProjectAccess`) — tag ``json:"access,omitempty"``: Access holds the project visibility and configuration.
- `PublicAccess` (`bool`) — tag ``json:"public_access"``: PublicAccess reports whether the project has public access.
- `InitiatedByUID` (`int64`) — tag ``json:"initiated_by_uid"``: InitiatedByUID is the user ID that created the project.
- `IsArchived` (`bool`) — tag ``json:"is_archived,omitempty"``: IsArchived reports whether the project is archived.
- `ArchivedDate` (`string`) — tag ``json:"archived_date,omitempty"``: ArchivedDate is the formatted archive date, if archived.
- `ArchivedTimestamp` (`int64`) — tag ``json:"archived_timestamp,omitempty"``: ArchivedTimestamp is the Unix timestamp when archived.
- `IsFrozen` (`bool`) — tag ``json:"is_frozen,omitempty"``: IsFrozen reports whether the project is frozen.
- `IsInviteOnly` (`*bool`) — tag ``json:"is_invite_only,omitempty"``: IsInviteOnly reports whether the project is invite-only.
- `IsProjectInsightsEnabled` (`bool`) — tag ``json:"is_project_insights_enabled,omitempty"``: IsProjectInsightsEnabled reports whether project insights are enabled.
- `Status` (`ProjectStatus`) — tag ``json:"status,omitempty"``: Status is the workspace project status.
- `ViewStyle` (`string`) — tag ``json:"view_style,omitempty"``: ViewStyle is "LIST", "BOARD", "CALENDAR", or "TABLE".

**Métodos:**

```go
func (p WorkspaceProjectListItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p while preserving any unknown JSON fields.

```go
func (p *WorkspaceProjectListItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WorkspaceProjectListItem] while preserving unknown fields.

#### `type WorkspaceProjectsResponse` (struct)

```go
type WorkspaceProjectsResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// WorkspaceProjects contains the projects in this page.
	WorkspaceProjects []WorkspaceProjectListItem `json:"workspace_projects"`
	// HasMore reports whether more projects are available.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}
```

WorkspaceProjectsResponse is returned by
[WorkspacesService.ListActiveProjects] and
[WorkspacesService.ListArchivedProjects].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `WorkspaceProjects` (`[]WorkspaceProjectListItem`) — tag ``json:"workspace_projects"``: WorkspaceProjects contains the projects in this page.
- `HasMore` (`bool`) — tag ``json:"has_more"``: HasMore reports whether more projects are available.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque pagination cursor for the next page.

**Métodos:**

```go
func (r WorkspaceProjectsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *WorkspaceProjectsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WorkspaceProjectsResponse] while preserving unknown fields.

#### `type WorkspaceRole` (named)

```go
type WorkspaceRole string
```

WorkspaceRole identifies a user's role inside a workspace.

#### `type WorkspaceUpdate` (struct)

```go
type WorkspaceUpdate struct {
	// Name updates the workspace name.
	Name Optional[string] `json:"name,omitzero"`
	// Description updates or clears the workspace description.
	Description Optional[string] `json:"description,omitzero"`
	// DomainName updates or clears the domain name.
	DomainName Optional[string] `json:"domain_name,omitzero"`
	// DomainDiscovery updates domain discovery.
	DomainDiscovery Optional[bool] `json:"domain_discovery,omitzero"`
	// InviteCode updates or clears the invite code.
	InviteCode Optional[string] `json:"invite_code,omitzero"`
	// IsCollapsed updates sidebar collapsed state.
	IsCollapsed Optional[bool] `json:"is_collapsed,omitzero"`
	// IsGuestAllowed updates guest access.
	IsGuestAllowed Optional[bool] `json:"is_guest_allowed,omitzero"`
	// IsLinkSharingEnabled updates public link sharing.
	IsLinkSharingEnabled Optional[bool] `json:"is_link_sharing_enabled,omitzero"`
	// IsTrialPending updates trial pending state.
	IsTrialPending Optional[bool] `json:"is_trial_pending,omitzero"`
	// RestrictEmailDomains updates email domain restriction.
	RestrictEmailDomains Optional[bool] `json:"restrict_email_domains,omitzero"`
	// Properties updates public workspace properties.
	Properties Optional[PublicWorkspaceProperties] `json:"properties,omitzero"`
}
```

WorkspaceUpdate is the request body for [WorkspacesService.Update].

**Campos:**

- `Name` (`Optional[string]`) — tag ``json:"name,omitzero"``: Name updates the workspace name.
- `Description` (`Optional[string]`) — tag ``json:"description,omitzero"``: Description updates or clears the workspace description.
- `DomainName` (`Optional[string]`) — tag ``json:"domain_name,omitzero"``: DomainName updates or clears the domain name.
- `DomainDiscovery` (`Optional[bool]`) — tag ``json:"domain_discovery,omitzero"``: DomainDiscovery updates domain discovery.
- `InviteCode` (`Optional[string]`) — tag ``json:"invite_code,omitzero"``: InviteCode updates or clears the invite code.
- `IsCollapsed` (`Optional[bool]`) — tag ``json:"is_collapsed,omitzero"``: IsCollapsed updates sidebar collapsed state.
- `IsGuestAllowed` (`Optional[bool]`) — tag ``json:"is_guest_allowed,omitzero"``: IsGuestAllowed updates guest access.
- `IsLinkSharingEnabled` (`Optional[bool]`) — tag ``json:"is_link_sharing_enabled,omitzero"``: IsLinkSharingEnabled updates public link sharing.
- `IsTrialPending` (`Optional[bool]`) — tag ``json:"is_trial_pending,omitzero"``: IsTrialPending updates trial pending state.
- `RestrictEmailDomains` (`Optional[bool]`) — tag ``json:"restrict_email_domains,omitzero"``: RestrictEmailDomains updates email domain restriction.
- `Properties` (`Optional[PublicWorkspaceProperties]`) — tag ``json:"properties,omitzero"``: Properties updates public workspace properties.

#### `type WorkspaceUser` (struct)

```go
type WorkspaceUser struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// UserID is the user ID.
	UserID string `json:"user_id"`
	// WorkspaceID is the workspace ID.
	WorkspaceID string `json:"workspace_id"`
	// Role is the user's workspace role.
	Role WorkspaceRole `json:"role,omitempty"`
	// CustomSortingApplied reports whether custom project sorting is enabled.
	CustomSortingApplied bool `json:"custom_sorting_applied,omitempty"`
	// ProjectSortPreference is "MANUAL", "A_TO_Z", or "Z_TO_A".
	ProjectSortPreference string `json:"project_sort_preference,omitempty"`
}
```

WorkspaceUser represents a user's membership settings in a workspace
(WorkspaceUserView).

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID is the user ID.
- `WorkspaceID` (`string`) — tag ``json:"workspace_id"``: WorkspaceID is the workspace ID.
- `Role` (`WorkspaceRole`) — tag ``json:"role,omitempty"``: Role is the user's workspace role.
- `CustomSortingApplied` (`bool`) — tag ``json:"custom_sorting_applied,omitempty"``: CustomSortingApplied reports whether custom project sorting is enabled.
- `ProjectSortPreference` (`string`) — tag ``json:"project_sort_preference,omitempty"``: ProjectSortPreference is "MANUAL", "A_TO_Z", or "Z_TO_A".

**Métodos:**

```go
func (u WorkspaceUser) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes u while preserving any unknown JSON fields.

```go
func (u *WorkspaceUser) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WorkspaceUser] while preserving unknown fields.

#### `type WorkspaceUserUpdateRequest` (struct)

```go
type WorkspaceUserUpdateRequest struct {
	// Role is the new workspace role for the user (required).
	Role WorkspaceRole `json:"role"`
}
```

WorkspaceUserUpdateRequest is the request body for
[WorkspacesService.UpdateUser].

**Campos:**

- `Role` (`WorkspaceRole`) — tag ``json:"role"``: Role is the new workspace role for the user (required).

#### `type WorkspaceUsersListOptions` (struct)

```go
type WorkspaceUsersListOptions struct {
	// ListOptions controls cursor pagination.
	ListOptions
	// WorkspaceID optionally filters users to a single workspace.
	WorkspaceID *int64
	// Sort orders users by "id" or "name".
	Sort string
}
```

WorkspaceUsersListOptions configures [WorkspacesService.ListUsers].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions controls cursor pagination.
- `WorkspaceID` (`*int64`): WorkspaceID optionally filters users to a single workspace.
- `Sort` (`string`): Sort orders users by "id" or "name".

#### `type WorkspaceUsersResponse` (struct)

```go
type WorkspaceUsersResponse struct {
	// ExtraFields preserves unrecognized JSON properties on round-trip.
	ExtraFields
	// WorkspaceUsers contains the members in this page.
	WorkspaceUsers []WorkspaceMember `json:"workspace_users"`
	// HasMore reports whether additional pages exist.
	HasMore bool `json:"has_more"`
	// NextCursor is the opaque pagination cursor for the next page.
	NextCursor string `json:"next_cursor,omitempty"`
}
```

WorkspaceUsersResponse is returned by [WorkspacesService.ListUsers].

**Campos:**

- `ExtraFields` (`ExtraFields`): ExtraFields preserves unrecognized JSON properties on round-trip.
- `WorkspaceUsers` (`[]WorkspaceMember`) — tag ``json:"workspace_users"``: WorkspaceUsers contains the members in this page.
- `HasMore` (`bool`) — tag ``json:"has_more"``: HasMore reports whether additional pages exist.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque pagination cursor for the next page.

**Métodos:**

```go
func (r WorkspaceUsersResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes r while preserving any unknown JSON fields.

```go
func (r *WorkspaceUsersResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WorkspaceUsersResponse] while preserving unknown fields.

#### `type WorkspacesService` (struct)

```go
type WorkspacesService struct {
	// client is the parent Todoist API client.
	client *Client
}
```

WorkspacesService provides access to all 19 Todoist API v1 workspace
endpoints.

**Métodos:**

```go
func (s *WorkspacesService) AcceptInvitation(ctx context.Context, inviteCode string) (WorkspaceInvitation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inviteCode string`
- **Retornos:** `WorkspaceInvitation`, `*Response`, `error`

AcceptInvitation accepts a workspace invitation by invite code
(PUT /api/v1/workspaces/invitations/{invite_code}/accept). Never retries
automatically.

```go
func (s *WorkspacesService) Create(ctx context.Context, params WorkspaceCreate) (Workspace, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params WorkspaceCreate`
- **Retornos:** `Workspace`, `*Response`, `error`

Create creates a new workspace (POST /api/v1/workspaces). Never retries
automatically.

```go
func (s *WorkspacesService) Delete(ctx context.Context, workspaceID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a workspace and all of its projects and data
(DELETE /api/v1/workspaces/{workspace_id}).

Destructive operation: permanently deletes workspace data and never retries
automatically after failure.

```go
func (s *WorkspacesService) DeleteInvitation(ctx context.Context, params WorkspaceInvitationDeleteRequest) (WorkspaceInvitation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params WorkspaceInvitationDeleteRequest`
- **Retornos:** `WorkspaceInvitation`, `*Response`, `error`

DeleteInvitation cancels a pending workspace invitation
(POST /api/v1/workspaces/invitations/delete).

Destructive operation: revokes the pending invitation and never retries
automatically after failure.

```go
func (s *WorkspacesService) Get(ctx context.Context, workspaceID string) (Workspace, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`
- **Retornos:** `Workspace`, `*Response`, `error`

Get retrieves a workspace by ID (GET /api/v1/workspaces/{workspace_id}).

```go
func (s *WorkspacesService) InviteUsers(ctx context.Context, workspaceID string, params WorkspaceInviteUsersRequest) (WorkspaceInviteUsersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `params WorkspaceInviteUsersRequest`
- **Retornos:** `WorkspaceInviteUsersResponse`, `*Response`, `error`

InviteUsers sends email invitations to join a workspace
(POST /api/v1/workspaces/{workspace_id}/users/invite).

External side effect: sends invitation emails to people and never retries
automatically after failure.

```go
func (s *WorkspacesService) Join(ctx context.Context, params WorkspaceJoinRequest) (WorkspaceUser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params WorkspaceJoinRequest`
- **Retornos:** `WorkspaceUser`, `*Response`, `error`

Join joins a workspace via invite code or workspace ID
(POST /api/v1/workspaces/join). Never retries automatically.

```go
func (s *WorkspacesService) List(ctx context.Context) ([]Workspace, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Workspace`, `*Response`, `error`

List returns all workspaces the authenticated user belongs to
(GET /api/v1/workspaces).

```go
func (s *WorkspacesService) ListActiveProjects(ctx context.Context, workspaceID string, opts ListOptions) (WorkspaceProjectsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts ListOptions`
- **Retornos:** `WorkspaceProjectsResponse`, `*Response`, `error`

ListActiveProjects returns a page of active projects in a workspace
(GET /api/v1/workspaces/{workspace_id}/projects/active).

```go
func (s *WorkspacesService) ListAllInvitations(ctx context.Context, workspaceID int64) ([]WorkspaceInvitation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID int64`
- **Retornos:** `[]WorkspaceInvitation`, `*Response`, `error`

ListAllInvitations returns detailed invitation objects for a workspace
(GET /api/v1/workspaces/invitations/all).

```go
func (s *WorkspacesService) ListArchivedProjects(ctx context.Context, workspaceID string, opts ListOptions) (WorkspaceProjectsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `opts ListOptions`
- **Retornos:** `WorkspaceProjectsResponse`, `*Response`, `error`

ListArchivedProjects returns a page of archived projects in a workspace
(GET /api/v1/workspaces/{workspace_id}/projects/archived).

```go
func (s *WorkspacesService) ListInvitations(ctx context.Context, workspaceID int64) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID int64`
- **Retornos:** `[]string`, `*Response`, `error`

ListInvitations returns pending invitation email addresses for a workspace
(GET /api/v1/workspaces/invitations).

```go
func (s *WorkspacesService) ListUsers(ctx context.Context, opts WorkspaceUsersListOptions) (WorkspaceUsersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts WorkspaceUsersListOptions`
- **Retornos:** `WorkspaceUsersResponse`, `*Response`, `error`

ListUsers returns a page of workspace members (GET /api/v1/workspaces/users).

```go
func (s *WorkspacesService) PlanDetails(ctx context.Context, workspaceID int64) (WorkspacePlanDetails, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID int64`
- **Retornos:** `WorkspacePlanDetails`, `*Response`, `error`

PlanDetails returns subscription and pricing details for a workspace
(GET /api/v1/workspaces/plan_details).

```go
func (s *WorkspacesService) RejectInvitation(ctx context.Context, inviteCode string) (WorkspaceInvitation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inviteCode string`
- **Retornos:** `WorkspaceInvitation`, `*Response`, `error`

RejectInvitation rejects a workspace invitation by invite code
(PUT /api/v1/workspaces/invitations/{invite_code}/reject). Never retries
automatically.

```go
func (s *WorkspacesService) RemoveUser(ctx context.Context, workspaceID, userID string) (StatusOKResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`
- **Retornos:** `StatusOKResponse`, `*Response`, `error`

RemoveUser removes a member from a workspace
(DELETE /api/v1/workspaces/{workspace_id}/users/{user_id}).

Destructive operation: revokes workspace membership and never retries
automatically after failure.

```go
func (s *WorkspacesService) Update(ctx context.Context, workspaceID string, params WorkspaceUpdate) (Workspace, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `params WorkspaceUpdate`
- **Retornos:** `Workspace`, `*Response`, `error`

Update modifies a workspace (POST /api/v1/workspaces/{workspace_id}). Never
retries automatically.

```go
func (s *WorkspacesService) UpdateLogo(ctx context.Context, params WorkspaceLogoParams) (*Workspace, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params WorkspaceLogoParams`
- **Retornos:** `*Workspace`, `*Response`, `error`

UpdateLogo uploads or deletes a workspace logo via multipart/form-data
(POST /api/v1/workspaces/logo). Todoist may return null when deleting the
logo. Never retries automatically.

```go
func (s *WorkspacesService) UpdateUser(ctx context.Context, workspaceID, userID string, params WorkspaceUserUpdateRequest) (WorkspaceUser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workspaceID string`, `userID string`, `params WorkspaceUserUpdateRequest`
- **Retornos:** `WorkspaceUser`, `*Response`, `error`

UpdateUser updates a workspace member's role
(POST /api/v1/workspaces/{workspace_id}/users/{user_id}). Never retries
automatically.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/todoist/examples/basic"
```

Command basic demonstrates creating, listing, updating, completing, and
deleting a Todoist task with the todoist package.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/todoist/examples/oauth2"
```

Command oauth2 demonstrates configuring a Todoist client with rotating OAuth
2.0 refresh tokens.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/todoist/examples/webhook"
```

Command webhook demonstrates verifying and handling Todoist webhook
deliveries using X-Todoist-Hmac-SHA256 and X-Todoist-Delivery-ID.

## Pacote `todoisttest`

```go
import "github.com/promovaweb/go-sdk/connectors/todoist/todoisttest"
```

Package todoisttest provides an in-memory fake Todoist API server and webhook
signing helpers for testing code that uses package [todoist] without network
access.

Create a [Server] with [NewServer] inside a test; it is closed automatically
via [testing.TB.Cleanup]. Obtain a configured [*todoist.Client] with
[Server.Client], inspect recorded HTTP calls with [Server.Requests], or
override individual routes with [Server.Handle].

### Funções

```go
func SignWebhook(payload []byte, clientSecret todoist.Secret, deliveryID string) http.Header
```

- **Parâmetros:** `payload []byte`, `clientSecret todoist.Secret`, `deliveryID string`
- **Retornos:** `http.Header`

SignWebhook computes a Todoist webhook signature header
(X-Todoist-Hmac-SHA256 = base64(HMAC-SHA256(payload, clientSecret))) and
attaches X-Todoist-Delivery-ID and User-Agent: Todoist-Webhooks.

```go
func WriteErrors(w http.ResponseWriter, status int, items ...todoist.ErrorItem)
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `items ...todoist.ErrorItem`

WriteErrors writes a JSON multi-error response with HTTP status and items
compatible with [*todoist.APIError.Errors].

```go
func WriteRateLimitHeaders(w http.ResponseWriter, limit, remaining int, reset time.Duration)
```

- **Parâmetros:** `w http.ResponseWriter`, `limit int`, `remaining int`, `reset time.Duration`

WriteRateLimitHeaders writes RateLimit-Limit, RateLimit-Remaining, and
RateLimit-Reset (in whole seconds) headers to w.

```go
func WriteTodoistError(w http.ResponseWriter, status, code int, tag, message string, retryAfterSeconds int)
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `code int`, `tag string`, `message string`, `retryAfterSeconds int`

WriteTodoistError writes a Todoist API v1 JSON error envelope to w. When
retryAfterSeconds > 0, it includes error_extra.retry_after.

### Tipos

#### `type Option` (named)

```go
type Option func(*serverConfig)
```

Option configures a fake [Server] created by [NewServer].

**Construtores:**

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used by [Server] for record timestamps.

```go
func WithProjects(projects ...todoist.Project) Option
```

- **Parâmetros:** `projects ...todoist.Project`
- **Retornos:** `Option`

WithProjects seeds the fake [Server] with initial [todoist.Project] records.

```go
func WithRateLimit(limit, remaining int, reset time.Duration) Option
```

- **Parâmetros:** `limit int`, `remaining int`, `reset time.Duration`
- **Retornos:** `Option`

WithRateLimit configures [Server] to attach RateLimit-Limit,
RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.

```go
func WithTasks(tasks ...todoist.Task) Option
```

- **Parâmetros:** `tasks ...todoist.Task`
- **Retornos:** `Option`

WithTasks seeds the fake [Server] with initial [todoist.Task] records.

```go
func WithToken(token todoist.Secret) Option
```

- **Parâmetros:** `token todoist.Secret`
- **Retornos:** `Option`

WithToken configures [Server] to require "Authorization: Bearer <token>" on
built-in API routes and configures [Server.Client] with the same token.

#### `type RecordedRequest` (struct)

```go
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the request URL path without query parameters.
	Path string
	// Query is a cloned copy of the request URL query parameters.
	Query url.Values
	// Header is a cloned copy of the request HTTP headers.
	Header http.Header
	// Body is a copied slice of the raw request body bytes.
	Body []byte
}
```

RecordedRequest is an immutable snapshot of an HTTP request received by
[Server].

**Campos:**

- `Method` (`string`): Method is the HTTP request method.
- `Path` (`string`): Path is the request URL path without query parameters.
- `Query` (`url.Values`): Query is a cloned copy of the request URL query parameters.
- `Header` (`http.Header`): Header is a cloned copy of the request HTTP headers.
- `Body` (`[]byte`): Body is a copied slice of the raw request body bytes.

#### `type Server` (struct)

```go
type Server struct {
	// tb is the test helper passed to [NewServer].
	tb testing.TB
	// srv is the underlying local HTTP test server.
	srv *httptest.Server
	// token is the optional Bearer token required on built-in API routes.
	token todoist.Secret
	// now supplies timestamps for in-memory mutations.
	now func() time.Time
	// rateLimit, when Present, is written as RateLimit-* headers.
	rateLimit todoist.RateLimit
	// reqSeq generates unique X-Request-Id values for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, requests, tasks, projects, syncUUIDs, and counters.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// tasks maps task ID to the stored [todoist.Task].
	tasks map[string]todoist.Task
	// projects maps project ID to the stored [todoist.Project].
	projects map[string]todoist.Project
	// nextID is the monotonic counter used to assign generated IDs.
	nextID int
}
```

Server is a strict in-memory fake Todoist API v1 server backed by
[httptest.Server]. It enforces Todoist API v1 protocol rules (strictly
lowercase paths, rejecting tmp- optimistic IDs in REST routes, enforcing
pagination limit <= 200, and Todoist JSON error envelopes) and is safe for
concurrent use.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...Option) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...Option`
- **Retornos:** `*Server`

NewServer starts a local fake Todoist API v1 [Server] and registers
[Server.Close] with t.Cleanup.

**Métodos:**

```go
func (s *Server) AddProject(project todoist.Project)
```

- **Parâmetros:** `project todoist.Project`

AddProject inserts or replaces project in the in-memory project store.

```go
func (s *Server) AddTask(task todoist.Task)
```

- **Parâmetros:** `task todoist.Task`

AddTask inserts or replaces task in the in-memory task store.

```go
func (s *Server) Client(opts ...todoist.Option) *todoist.Client
```

- **Parâmetros:** `opts ...todoist.Option`
- **Retornos:** `*todoist.Client`

Client constructs a [*todoist.Client] pointed at this [Server] with retries
disabled by default. Additional opts are applied after the server defaults
and may override them.

```go
func (s *Server) Close()
```

Close shuts down the underlying [httptest.Server].

```go
func (s *Server) Handle(pattern string, handler http.Handler)
```

- **Parâmetros:** `pattern string`, `handler http.Handler`

Handle registers handler for pattern using [http.ServeMux] pattern syntax.
Registered handlers take precedence over the built-in fake API routes.

```go
func (s *Server) HandleFunc(pattern string, fn http.HandlerFunc)
```

- **Parâmetros:** `pattern string`, `fn http.HandlerFunc`

HandleFunc registers fn for pattern using [http.ServeMux] pattern syntax.

```go
func (s *Server) Project(id string) (todoist.Project, bool)
```

- **Parâmetros:** `id string`
- **Retornos:** `todoist.Project`, `bool`

Project looks up a project by id in the in-memory store.

```go
func (s *Server) Requests() []RecordedRequest
```

- **Retornos:** `[]RecordedRequest`

Requests returns deep copies of all HTTP requests received by [Server] in
arrival order.

```go
func (s *Server) ResetRequests()
```

ResetRequests clears all recorded requests from [Server].

```go
func (s *Server) Task(id string) (todoist.Task, bool)
```

- **Parâmetros:** `id string`
- **Retornos:** `todoist.Task`, `bool`

Task looks up a task by id in the in-memory store.

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server (for example,
"http://127.0.0.1:12345").

