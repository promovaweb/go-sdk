# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/hubspot`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 5 pacote(s), 117 tipo(s), 42 função(ões), 153 método(s), 6 constante(s), 14 variável(is)

## Pacote `hubspot`

```go
import "github.com/promovaweb/go-sdk/connectors/hubspot"
```

Package hubspot is a Go SDK for the HubSpot Public REST API.

It covers the essential CRM APIs (Objects, Associations v4, Pipelines,
Owners, Properties), Files v3, OAuth v1, and Webhooks v3 using only the Go
standard library.

# Overview

Create a [Client] with [NewClient] and functional [Option] values, or load
defaults from the environment with [NewClientFromEnv]:

	client, err := hubspot.NewClient(
		hubspot.WithAccessToken(hubspot.NewSecret(accessToken)),
	)
	if err != nil {
		return err
	}
	contact, _, err := client.Contacts.Get(ctx, "501", hubspot.ObjectGetParams{
		Properties: []string{"email", "firstname", "lastname"},
	})

# Authentication

Authentication is configured through [WithAccessToken] (for Private App
tokens and Project App service keys) or [WithAuth] with [TokenAuth] and
[NewRefreshTokenSource] (for OAuth 2.0 refresh-token apps). All credentials
are wrapped in [Secret] so they are redacted in logs, formatting, and JSON
encoding.

# Errors and Retries

HTTP error responses are returned as [*APIError], which matches sentinel
errors such as [ErrNotFound], [ErrRateLimited], and [ErrServer] via
[errors.Is] and exposes HubSpot's Category, SubCategory, CorrelationID, and
field-level Errors. Batch operations that return HTTP 207 Multi-Status return
the decoded [BatchResult] alongside a [*PartialBatchError] matching
[ErrPartialSuccess].

Because HubSpot does not provide an Idempotency-Key header, write methods
(POST, PUT, PATCH, DELETE) never retry automatically and never follow HTTP
redirects. Read-only POST operations (Search and BatchRead) are explicitly
marked retryable on transient failures while still forbidding redirects.

# Concurrency

A [Client], its service fields, and the [TokenSource] returned by
[NewRefreshTokenSource] are safe for concurrent use by multiple goroutines
after construction.

### Constantes

- `DefaultWebhookTolerance` = `5 * time.Minute`: DefaultWebhookTolerance is HubSpot's documented 5-minute replay window for
- `MaxSearchResults` = `10000`: MaxSearchResults is the hard maximum number of results HubSpot's CRM Search
- `Version` = `"0.2.2"`: Version is the semantic version of the hubspot module.
- `WebhookSignatureV2Header` = `"X-HubSpot-Signature"`: WebhookSignatureV2Header is the HTTP header carrying HubSpot's legacy v2
- `WebhookSignatureV3Header` = `"X-HubSpot-Signature-v3"`: WebhookSignatureV3Header is the HTTP header carrying HubSpot's v3
- `WebhookTimestampHeader` = `"X-HubSpot-Request-Timestamp"`: WebhookTimestampHeader is the HTTP header carrying the Unix millisecond

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidSignature`: ErrInvalidSignature is returned when a HubSpot webhook signature header is
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrPartialSuccess`: ErrPartialSuccess matches [*PartialBatchError] when a batch operation
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrRedactedToken`: ErrRedactedToken is returned when a [TokenStore] returns a token whose
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrSearchLimitReached`: ErrSearchLimitReached is returned by search iterators when the HubSpot CRM
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable is returned when a write or side-effecting

### Funções

```go
func VerifyWebhookSignatureV2(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) error
```

- **Parâmetros:** `method string`, `requestURI string`, `payload []byte`, `header http.Header`, `clientSecret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhookSignatureV2 validates HubSpot's legacy X-HubSpot-Signature (v2)
header in constant time using SHA-256 hex over
clientSecret + method + requestURI + rawBody. Prefer
[VerifyWebhookSignatureV3] for replay protection; use v2 only when an
endpoint explicitly sends v2 signatures.

```go
func VerifyWebhookSignatureV3(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) error
```

- **Parâmetros:** `method string`, `requestURI string`, `payload []byte`, `header http.Header`, `clientSecret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhookSignatureV3 validates HubSpot's X-HubSpot-Signature-v3 header
in constant time using HMAC-SHA256 over
method + normalizedURI + rawBody + timestamp, and rejects timestamps older
than the replay tolerance (5 minutes by default).

Pass [WithWebhookRequestURL] if requestURI differs from the public URL
configured in HubSpot (for example, behind a reverse proxy).

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code (or HubSpot category) parsed from
	// the response body, if any.
	Code string
	// Category is the HubSpot error category (for example, "VALIDATION_ERROR"),
	// if present.
	Category string
	// SubCategory is the HubSpot error sub-category, if present.
	SubCategory string
	// CorrelationID is the HubSpot correlationId returned in the error body or
	// response headers, if present.
	CorrelationID string
	// Message is the human-readable error message parsed from the response body,
	// if any.
	Message string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers
	// or body correlationId, if present.
	RequestID string
	// RetryAfter is the parsed Retry-After duration, when provided by the server.
	RetryAfter time.Duration
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
	// Header is a cloned copy of the response headers with Set-Cookie removed.
	Header http.Header
	// Body holds up to 64 KiB of the raw response body for inspection.
	Body []byte
}
```

APIError represents an HTTP error response returned by the HubSpot API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code (or HubSpot category) parsed from
- `Category` (`string`): Category is the HubSpot error category (for example, "VALIDATION_ERROR"),
- `SubCategory` (`string`): SubCategory is the HubSpot error sub-category, if present.
- `CorrelationID` (`string`): CorrelationID is the HubSpot correlationId returned in the error body or
- `Message` (`string`): Message is the human-readable error message parsed from the response body,
- `Errors` (`[]ErrorItem`): Errors holds individual error items parsed from a multi-error response
- `RequestID` (`string`): RequestID is the server-assigned request identifier from response headers
- `RetryAfter` (`time.Duration`): RetryAfter is the parsed Retry-After duration, when provided by the server.
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from RateLimit-* response headers.
- `Header` (`http.Header`): Header is a cloned copy of the response headers with Set-Cookie removed.
- `Body` (`[]byte`): Body holds up to 64 KiB of the raw response body for inspection.

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface. It formats status, code, message or
item summaries, and request ID with bounded length and without exposing the
raw response body or credentials.

```go
func (e *APIError) HasCode(code string) bool
```

- **Parâmetros:** `code string`
- **Retornos:** `bool`

HasCode reports whether code matches [APIError.Code], [APIError.Category],
or the [ErrorItem.Code] of any entry in [APIError.Errors]. It returns false
when e is nil or code is empty.

```go
func (e *APIError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches the sentinel error corresponding to
[APIError.StatusCode].

#### `type APIVersions` (struct)

```go
type APIVersions struct {
	// Objects selects the version for CRM Objects endpoints (default "v3").
	Objects string
	// Associations selects the version for CRM Associations endpoints (default "v4").
	Associations string
	// Pipelines selects the version for CRM Pipelines endpoints (default "v3").
	Pipelines string
	// Owners selects the version for CRM Owners endpoints (default "v3").
	Owners string
	// Properties selects the version for CRM Properties endpoints (default "v3").
	Properties string
	// Files selects the version for Files endpoints (default "v3").
	Files string
	// OAuth selects the version for OAuth endpoints (default "v1").
	OAuth string
	// Webhooks selects the version for Webhooks endpoints (default "v3").
	Webhooks string
}
```

APIVersions configures the API version token placed in request paths for each
HubSpot domain. Empty fields use the stable defaults chosen for v0.1.0
(v3 for CRM objects, pipelines, owners, properties, files, and webhooks;
v4 for CRM associations; v1 for OAuth).

HubSpot is migrating numeric versions ("v3", "v4") to date-based versions
such as "2026-03", where the version segment moves after the resource name
(for example, "/crm/v3/objects/contacts" vs "/crm/objects/2026-03/contacts").
Path assembly is centralized so callers can opt into a date-based version via
[WithAPIVersions] without changing any Go method signature.

**Campos:**

- `Objects` (`string`): Objects selects the version for CRM Objects endpoints (default "v3").
- `Associations` (`string`): Associations selects the version for CRM Associations endpoints (default "v4").
- `Pipelines` (`string`): Pipelines selects the version for CRM Pipelines endpoints (default "v3").
- `Owners` (`string`): Owners selects the version for CRM Owners endpoints (default "v3").
- `Properties` (`string`): Properties selects the version for CRM Properties endpoints (default "v3").
- `Files` (`string`): Files selects the version for Files endpoints (default "v3").
- `OAuth` (`string`): OAuth selects the version for OAuth endpoints (default "v1").
- `Webhooks` (`string`): Webhooks selects the version for Webhooks endpoints (default "v3").

**Construtores:**

```go
func DefaultAPIVersions() APIVersions
```

- **Retornos:** `APIVersions`

DefaultAPIVersions returns the stable HubSpot API versions used by default.

#### `type AccessTokenInfo` (struct)

```go
type AccessTokenInfo struct {
	// Token is the inspected access token wrapped in [Secret].
	Token Secret `json:"token"`
	// TokenType is the token type (typically "access").
	TokenType string `json:"token_type"`
	// User is the authorizing user's email address, if present.
	User string `json:"user,omitzero"`
	// UserID is the authorizing HubSpot user ID.
	UserID int64 `json:"user_id"`
	// HubDomain is the HubSpot account domain.
	HubDomain string `json:"hub_domain,omitzero"`
	// HubID is the HubSpot portal ID.
	HubID int64 `json:"hub_id"`
	// AppID is the HubSpot OAuth app ID.
	AppID int64 `json:"app_id"`
	// ExpiresIn is the remaining lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
	// Scopes lists the granted OAuth scopes.
	Scopes []string `json:"scopes"`
	// IsPrivateDistribution reports whether the app is privately distributed.
	IsPrivateDistribution bool `json:"is_private_distribution,omitzero"`
	// SignedAccessToken holds optional signed token metadata.
	SignedAccessToken *SignedAccessToken `json:"signed_access_token,omitzero"`
}
```

AccessTokenInfo represents the metadata returned by GET
/oauth/v1/access-tokens/{token}.

**Campos:**

- `Token` (`Secret`) — tag ``json:"token"``: Token is the inspected access token wrapped in [Secret].
- `TokenType` (`string`) — tag ``json:"token_type"``: TokenType is the token type (typically "access").
- `User` (`string`) — tag ``json:"user,omitzero"``: User is the authorizing user's email address, if present.
- `UserID` (`int64`) — tag ``json:"user_id"``: UserID is the authorizing HubSpot user ID.
- `HubDomain` (`string`) — tag ``json:"hub_domain,omitzero"``: HubDomain is the HubSpot account domain.
- `HubID` (`int64`) — tag ``json:"hub_id"``: HubID is the HubSpot portal ID.
- `AppID` (`int64`) — tag ``json:"app_id"``: AppID is the HubSpot OAuth app ID.
- `ExpiresIn` (`int64`) — tag ``json:"expires_in"``: ExpiresIn is the remaining lifetime in seconds.
- `Scopes` (`[]string`) — tag ``json:"scopes"``: Scopes lists the granted OAuth scopes.
- `IsPrivateDistribution` (`bool`) — tag ``json:"is_private_distribution,omitzero"``: IsPrivateDistribution reports whether the app is privately distributed.
- `SignedAccessToken` (`*SignedAccessToken`) — tag ``json:"signed_access_token,omitzero"``: SignedAccessToken holds optional signed token metadata.

#### `type AssociationLabelsResult` (struct)

```go
type AssociationLabelsResult struct {
	// Results contains the defined association labels.
	Results []AssociationType `json:"results"`
}
```

AssociationLabelsResult holds the list of association label definitions
between two CRM object types.

**Campos:**

- `Results` (`[]AssociationType`) — tag ``json:"results"``: Results contains the defined association labels.

#### `type AssociationRecord` (struct)

```go
type AssociationRecord struct {
	// FromObjectTypeID is the source object type ID.
	FromObjectTypeID string `json:"fromObjectTypeId"`
	// FromObjectID is the source object ID.
	FromObjectID string `json:"fromObjectId"`
	// ToObjectTypeID is the target object type ID.
	ToObjectTypeID string `json:"toObjectTypeId"`
	// ToObjectID is the target object ID.
	ToObjectID string `json:"toObjectId"`
	// Labels lists the association labels applied between the records.
	Labels []string `json:"labels"`
}
```

AssociationRecord represents a created association pair with its applied
labels.

**Campos:**

- `FromObjectTypeID` (`string`) — tag ``json:"fromObjectTypeId"``: FromObjectTypeID is the source object type ID.
- `FromObjectID` (`string`) — tag ``json:"fromObjectId"``: FromObjectID is the source object ID.
- `ToObjectTypeID` (`string`) — tag ``json:"toObjectTypeId"``: ToObjectTypeID is the target object type ID.
- `ToObjectID` (`string`) — tag ``json:"toObjectId"``: ToObjectID is the target object ID.
- `Labels` (`[]string`) — tag ``json:"labels"``: Labels lists the association labels applied between the records.

#### `type AssociationSpec` (struct)

```go
type AssociationSpec struct {
	// AssociationCategory is the category ("HUBSPOT_DEFINED", "USER_DEFINED", or
	// "INTEGRATOR_DEFINED").
	AssociationCategory string `json:"associationCategory"`
	// AssociationTypeID is the numeric association type identifier.
	AssociationTypeID int64 `json:"associationTypeId"`
}
```

AssociationSpec identifies a HubSpot association category and numeric type
ID when creating associations.

**Campos:**

- `AssociationCategory` (`string`) — tag ``json:"associationCategory"``: AssociationCategory is the category ("HUBSPOT_DEFINED", "USER_DEFINED", or
- `AssociationTypeID` (`int64`) — tag ``json:"associationTypeId"``: AssociationTypeID is the numeric association type identifier.

#### `type AssociationTarget` (struct)

```go
type AssociationTarget struct {
	// ToObjectID is the numeric string ID of the associated target object.
	ToObjectID string `json:"toObjectId"`
	// AssociationTypes lists all association types linking the two records.
	AssociationTypes []AssociationType `json:"associationTypes"`
}
```

AssociationTarget represents an associated target object and its association
types returned when listing associations.

**Campos:**

- `ToObjectID` (`string`) — tag ``json:"toObjectId"``: ToObjectID is the numeric string ID of the associated target object.
- `AssociationTypes` (`[]AssociationType`) — tag ``json:"associationTypes"``: AssociationTypes lists all association types linking the two records.

#### `type AssociationType` (struct)

```go
type AssociationType struct {
	// Category is the association category ("HUBSPOT_DEFINED", "USER_DEFINED",
	// or "INTEGRATOR_DEFINED").
	Category string `json:"category"`
	// TypeID is the numeric association type identifier.
	TypeID int64 `json:"typeId"`
	// Label is the optional human-readable label (empty for unlabeled defaults).
	Label *string `json:"label,omitzero"`
	// FromObjectTypeID is the optional source object type ID returned by some
	// schema endpoints.
	FromObjectTypeID string `json:"fromObjectTypeId,omitzero"`
	// ToObjectTypeID is the optional target object type ID returned by some
	// schema endpoints.
	ToObjectTypeID string `json:"toObjectTypeId,omitzero"`
}
```

AssociationType describes a single association label/type returned by the
CRM Associations v4 API.

**Campos:**

- `Category` (`string`) — tag ``json:"category"``: Category is the association category ("HUBSPOT_DEFINED", "USER_DEFINED",
- `TypeID` (`int64`) — tag ``json:"typeId"``: TypeID is the numeric association type identifier.
- `Label` (`*string`) — tag ``json:"label,omitzero"``: Label is the optional human-readable label (empty for unlabeled defaults).
- `FromObjectTypeID` (`string`) — tag ``json:"fromObjectTypeId,omitzero"``: FromObjectTypeID is the optional source object type ID returned by some
- `ToObjectTypeID` (`string`) — tag ``json:"toObjectTypeId,omitzero"``: ToObjectTypeID is the optional target object type ID returned by some

#### `type AssociationsService` (struct)

```go
type AssociationsService struct {
	// client is the parent HubSpot API client.
	client *Client
}
```

AssociationsService provides CRM Associations v4 operations.

**Métodos:**

```go
func (s *AssociationsService) All(ctx context.Context, objectType, id, toObjectType string, opts ListOptions) iter.Seq2[AssociationTarget, error]
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `id string`, `toObjectType string`, `opts ListOptions`
- **Retornos:** `iter.Seq2[AssociationTarget, error]`

All returns an [iter.Seq2] iterator over all associations from
(objectType, id) to toObjectType.

```go
func (s *AssociationsService) BatchArchive(ctx context.Context, fromType, toType string, params BatchArchiveAssociationsParams) (BatchResult[json.RawMessage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fromType string`, `toType string`, `params BatchArchiveAssociationsParams`
- **Retornos:** `BatchResult[json.RawMessage]`, `*Response`, `error`

BatchArchive removes associations in bulk. Destructive operation:
BatchArchive never retries automatically. On HTTP 204 No Content it returns
an empty [BatchResult] with nil error; on HTTP 207 Multi-Status it returns
the partial batch errors alongside [*PartialBatchError].

```go
func (s *AssociationsService) BatchCreate(ctx context.Context, fromType, toType string, params BatchCreateAssociationsParams) (BatchResult[AssociationRecord], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fromType string`, `toType string`, `params BatchCreateAssociationsParams`
- **Retornos:** `BatchResult[AssociationRecord]`, `*Response`, `error`

BatchCreate creates associations in bulk. On HTTP 207 Multi-Status, it
returns the decoded [BatchResult] alongside [*PartialBatchError].
BatchCreate never retries automatically.

```go
func (s *AssociationsService) BatchRead(ctx context.Context, fromType, toType string, params BatchReadAssociationsParams) (BatchResult[BatchReadAssociationResult], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fromType string`, `toType string`, `params BatchReadAssociationsParams`
- **Retornos:** `BatchResult[BatchReadAssociationResult]`, `*Response`, `error`

BatchRead reads associations for multiple source objects in one batch call.
Although HubSpot uses HTTP POST, BatchRead is read-only and eligible for
automatic retries on transient failures while forbidding redirects.

```go
func (s *AssociationsService) Create(ctx context.Context, fromType, fromID, toType, toID string, types []AssociationSpec) (AssociationRecord, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fromType string`, `fromID string`, `toType string`, `toID string`, `types []AssociationSpec`
- **Retornos:** `AssociationRecord`, `*Response`, `error`

Create creates one or more typed/labeled associations between two CRM
objects. Create never retries automatically.

```go
func (s *AssociationsService) CreateDefault(ctx context.Context, fromType, fromID, toType, toID string) (BatchResult[DefaultAssociationItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fromType string`, `fromID string`, `toType string`, `toID string`
- **Retornos:** `BatchResult[DefaultAssociationItem]`, `*Response`, `error`

CreateDefault creates the default unlabeled association between two CRM
objects. CreateDefault never retries automatically.

```go
func (s *AssociationsService) Delete(ctx context.Context, fromType, fromID, toType, toID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fromType string`, `fromID string`, `toType string`, `toID string`
- **Retornos:** `*Response`, `error`

Delete removes all associations between two CRM objects. Destructive
operation: Delete never retries automatically.

```go
func (s *AssociationsService) List(ctx context.Context, objectType, id, toObjectType string, opts ListOptions) (Page[AssociationTarget], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `id string`, `toObjectType string`, `opts ListOptions`
- **Retornos:** `Page[AssociationTarget]`, `*Response`, `error`

List returns a single cursor-paginated page of associations from
(objectType, id) to toObjectType.

```go
func (s *AssociationsService) ListLabels(ctx context.Context, fromType, toType string) ([]AssociationType, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fromType string`, `toType string`
- **Retornos:** `[]AssociationType`, `*Response`, `error`

ListLabels returns all association label definitions between fromType and
toType.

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
func APIKeyHeader(name string, key Secret) Authenticator
```

- **Parâmetros:** `name string`, `key Secret`
- **Retornos:** `Authenticator`

APIKeyHeader returns an [Authenticator] that sends key in the named HTTP
request header.

```go
func APIKeyQuery(name string, key Secret) Authenticator
```

- **Parâmetros:** `name string`, `key Secret`
- **Retornos:** `Authenticator`

APIKeyQuery returns an [Authenticator] that attaches key as the named query
parameter on the request URL.

```go
func BasicAuth(user string, pass Secret) Authenticator
```

- **Parâmetros:** `user string`, `pass Secret`
- **Retornos:** `Authenticator`

BasicAuth returns an [Authenticator] that sets HTTP Basic authentication
credentials on the request.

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
on each request attempt. When the server responds with HTTP 401 and source
caches tokens (such as [ClientCredentials]), the cached token is discarded;
idempotent requests retry once with a freshly fetched token while write
operations never retry automatically.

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

#### `type BatchArchiveAssociationInput` (struct)

```go
type BatchArchiveAssociationInput struct {
	// From identifies the source object.
	From ObjectIDRef `json:"from"`
	// To lists the target objects to disassociate from From.
	To []ObjectIDRef `json:"to"`
}
```

BatchArchiveAssociationInput specifies a source object and the target object
IDs whose associations should be archived.

**Campos:**

- `From` (`ObjectIDRef`) — tag ``json:"from"``: From identifies the source object.
- `To` (`[]ObjectIDRef`) — tag ``json:"to"``: To lists the target objects to disassociate from From.

**Métodos:**

```go
func (in BatchArchiveAssociationInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchArchiveAssociationInput] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type BatchArchiveAssociationsParams` (struct)

```go
type BatchArchiveAssociationsParams struct {
	// Inputs is the list of source-to-targets pairs to archive.
	Inputs []BatchArchiveAssociationInput `json:"inputs"`
}
```

BatchArchiveAssociationsParams carries the inputs for archiving associations
in bulk.

**Campos:**

- `Inputs` (`[]BatchArchiveAssociationInput`) — tag ``json:"inputs"``: Inputs is the list of source-to-targets pairs to archive.

**Métodos:**

```go
func (p BatchArchiveAssociationsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchArchiveAssociationsParams] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type BatchArchiveObjectsParams` (struct)

```go
type BatchArchiveObjectsParams struct {
	// Inputs lists the object IDs to archive.
	Inputs []ObjectIDRef `json:"inputs"`
}
```

BatchArchiveObjectsParams carries the IDs of CRM objects to archive in a
single batch call.

**Campos:**

- `Inputs` (`[]ObjectIDRef`) — tag ``json:"inputs"``: Inputs lists the object IDs to archive.

**Métodos:**

```go
func (p BatchArchiveObjectsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchArchiveObjectsParams] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type BatchCreateAssociationInput` (struct)

```go
type BatchCreateAssociationInput struct {
	// From identifies the source object.
	From ObjectIDRef `json:"from"`
	// To identifies the target object.
	To ObjectIDRef `json:"to"`
	// Types lists the association types to apply.
	Types []AssociationSpec `json:"types"`
}
```

BatchCreateAssociationInput specifies one labeled association to create in a
batch call.

**Campos:**

- `From` (`ObjectIDRef`) — tag ``json:"from"``: From identifies the source object.
- `To` (`ObjectIDRef`) — tag ``json:"to"``: To identifies the target object.
- `Types` (`[]AssociationSpec`) — tag ``json:"types"``: Types lists the association types to apply.

**Métodos:**

```go
func (in BatchCreateAssociationInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchCreateAssociationInput] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type BatchCreateAssociationsParams` (struct)

```go
type BatchCreateAssociationsParams struct {
	// Inputs is the list of associations to create.
	Inputs []BatchCreateAssociationInput `json:"inputs"`
}
```

BatchCreateAssociationsParams carries the inputs for creating multiple
associations in one batch call.

**Campos:**

- `Inputs` (`[]BatchCreateAssociationInput`) — tag ``json:"inputs"``: Inputs is the list of associations to create.

**Métodos:**

```go
func (p BatchCreateAssociationsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchCreateAssociationsParams] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type BatchCreateObjectInput` (struct)

```go
type BatchCreateObjectInput struct {
	// Properties holds the initial property values for the record.
	Properties Properties `json:"properties"`
	// Associations optionally links the record to existing objects.
	Associations []CreateAssociationInput `json:"associations"`
	// ObjectWriteTraceID is an optional caller-assigned correlation ID echoed in
	// batch responses.
	ObjectWriteTraceID string `json:"objectWriteTraceId,omitzero"`
}
```

BatchCreateObjectInput defines a single record inside a batch create call.

**Campos:**

- `Properties` (`Properties`) — tag ``json:"properties"``: Properties holds the initial property values for the record.
- `Associations` (`[]CreateAssociationInput`) — tag ``json:"associations"``: Associations optionally links the record to existing objects.
- `ObjectWriteTraceID` (`string`) — tag ``json:"objectWriteTraceId,omitzero"``: ObjectWriteTraceID is an optional caller-assigned correlation ID echoed in

**Métodos:**

```go
func (in BatchCreateObjectInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchCreateObjectInput] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type BatchCreateObjectsParams` (struct)

```go
type BatchCreateObjectsParams struct {
	// Inputs is the list of objects to create.
	Inputs []BatchCreateObjectInput `json:"inputs"`
}
```

BatchCreateObjectsParams carries the inputs for creating up to 100 CRM
objects in a single batch call.

**Campos:**

- `Inputs` (`[]BatchCreateObjectInput`) — tag ``json:"inputs"``: Inputs is the list of objects to create.

**Métodos:**

```go
func (p BatchCreateObjectsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchCreateObjectsParams] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type BatchError` (struct)

```go
type BatchError struct {
	// ID is the optional identifier associated with this error.
	ID string `json:"id,omitzero"`
	// Status is the error status string (typically "error").
	Status string `json:"status,omitzero"`
	// Category is the HubSpot error category.
	Category string `json:"category,omitzero"`
	// SubCategory holds the optional HubSpot sub-category payload.
	SubCategory json.RawMessage `json:"subCategory,omitzero"`
	// Message is the human-readable error message.
	Message string `json:"message,omitzero"`
	// Context holds additional key-value lists describing the failed inputs.
	Context map[string][]string `json:"context,omitzero"`
	// Links holds documentation links returned by HubSpot.
	Links map[string]string `json:"links,omitzero"`
	// Errors holds nested field-level error details.
	Errors []ErrorItem `json:"errors,omitzero"`
}
```

BatchError represents a single failure entry returned inside a HubSpot HTTP
207 Multi-Status batch response.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID is the optional identifier associated with this error.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status is the error status string (typically "error").
- `Category` (`string`) — tag ``json:"category,omitzero"``: Category is the HubSpot error category.
- `SubCategory` (`json.RawMessage`) — tag ``json:"subCategory,omitzero"``: SubCategory holds the optional HubSpot sub-category payload.
- `Message` (`string`) — tag ``json:"message,omitzero"``: Message is the human-readable error message.
- `Context` (`map[string][]string`) — tag ``json:"context,omitzero"``: Context holds additional key-value lists describing the failed inputs.
- `Links` (`map[string]string`) — tag ``json:"links,omitzero"``: Links holds documentation links returned by HubSpot.
- `Errors` (`[]ErrorItem`) — tag ``json:"errors,omitzero"``: Errors holds nested field-level error details.

#### `type BatchReadAssociationInput` (struct)

```go
type BatchReadAssociationInput struct {
	// ID is the source CRM object ID.
	ID string `json:"id"`
	// After is an optional pagination cursor for objects with many associations.
	After string `json:"after,omitzero"`
}
```

BatchReadAssociationInput specifies one source object (and optional cursor)
for a batch association read call.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the source CRM object ID.
- `After` (`string`) — tag ``json:"after,omitzero"``: After is an optional pagination cursor for objects with many associations.

#### `type BatchReadAssociationResult` (struct)

```go
type BatchReadAssociationResult struct {
	// From identifies the source CRM object.
	From ObjectIDRef `json:"from"`
	// To lists the associated target objects and their types.
	To []AssociationTarget `json:"to"`
	// Paging holds cursor links when the source object has additional
	// associations beyond one page.
	Paging *Paging `json:"paging,omitzero"`
}
```

BatchReadAssociationResult holds the associations returned for one source
object inside a batch read response.

**Campos:**

- `From` (`ObjectIDRef`) — tag ``json:"from"``: From identifies the source CRM object.
- `To` (`[]AssociationTarget`) — tag ``json:"to"``: To lists the associated target objects and their types.
- `Paging` (`*Paging`) — tag ``json:"paging,omitzero"``: Paging holds cursor links when the source object has additional

#### `type BatchReadAssociationsParams` (struct)

```go
type BatchReadAssociationsParams struct {
	// Inputs lists the source objects to query.
	Inputs []BatchReadAssociationInput `json:"inputs"`
}
```

BatchReadAssociationsParams carries the inputs for reading associations for
multiple source objects in one batch call.

**Campos:**

- `Inputs` (`[]BatchReadAssociationInput`) — tag ``json:"inputs"``: Inputs lists the source objects to query.

**Métodos:**

```go
func (p BatchReadAssociationsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchReadAssociationsParams] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type BatchReadObjectsParams` (struct)

```go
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
```

BatchReadObjectsParams carries the inputs and projection options for reading
multiple CRM objects by ID or unique property.

**Campos:**

- `Inputs` (`[]ObjectIDRef`) — tag ``json:"inputs"``: Inputs lists the object IDs (or unique property values) to retrieve.
- `Properties` (`[]string`) — tag ``json:"properties"``: Properties lists the property names to return.
- `PropertiesWithHistory` (`[]string`) — tag ``json:"propertiesWithHistory"``: PropertiesWithHistory lists property names whose history should be
- `IDProperty` (`string`) — tag ``json:"idProperty,omitzero"``: IDProperty optionally names a unique property used in Inputs instead of
- `Archived` (`bool`) — tag ``json:"-"``: Archived includes archived objects when true (sent as query parameter).

**Métodos:**

```go
func (p BatchReadObjectsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchReadObjectsParams] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type BatchResult` (struct)

```go
type BatchResult[T any] struct {
	// Status is the batch execution status ("COMPLETE", "PENDING", etc.).
	Status string `json:"status"`
	// Results holds the successfully processed items returned by HubSpot.
	Results []T `json:"results"`
	// NumErrors is the number of failed items reported on HTTP 207 responses.
	NumErrors int `json:"numErrors,omitzero"`
	// Errors holds per-item failure details returned on HTTP 207 responses.
	Errors []BatchError `json:"errors,omitzero"`
	// RequestedAt is the timestamp when the batch was requested, if present.
	RequestedAt time.Time `json:"requestedAt,omitzero"`
	// StartedAt is the timestamp when HubSpot started executing the batch.
	StartedAt time.Time `json:"startedAt,omitzero"`
	// CompletedAt is the timestamp when HubSpot finished executing the batch.
	CompletedAt time.Time `json:"completedAt,omitzero"`
	// Links holds optional related URLs returned by HubSpot.
	Links map[string]string `json:"links,omitzero"`
}
```

BatchResult holds the decoded envelope returned by HubSpot batch operations
(HTTP 200, 201, or 207 Multi-Status). Results contains only the items the
server actually returned; the SDK never synthesizes entries for omitted
inputs.

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the batch execution status ("COMPLETE", "PENDING", etc.).
- `Results` (`[]T`) — tag ``json:"results"``: Results holds the successfully processed items returned by HubSpot.
- `NumErrors` (`int`) — tag ``json:"numErrors,omitzero"``: NumErrors is the number of failed items reported on HTTP 207 responses.
- `Errors` (`[]BatchError`) — tag ``json:"errors,omitzero"``: Errors holds per-item failure details returned on HTTP 207 responses.
- `RequestedAt` (`time.Time`) — tag ``json:"requestedAt,omitzero"``: RequestedAt is the timestamp when the batch was requested, if present.
- `StartedAt` (`time.Time`) — tag ``json:"startedAt,omitzero"``: StartedAt is the timestamp when HubSpot started executing the batch.
- `CompletedAt` (`time.Time`) — tag ``json:"completedAt,omitzero"``: CompletedAt is the timestamp when HubSpot finished executing the batch.
- `Links` (`map[string]string`) — tag ``json:"links,omitzero"``: Links holds optional related URLs returned by HubSpot.

#### `type BatchUpdateObjectInput` (struct)

```go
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
```

BatchUpdateObjectInput defines a single record update inside a batch update
or batch upsert call.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the record ID or unique property value when IDProperty is set.
- `IDProperty` (`string`) — tag ``json:"idProperty,omitzero"``: IDProperty optionally names the unique property matched by ID.
- `ObjectWriteTraceID` (`string`) — tag ``json:"objectWriteTraceId,omitzero"``: ObjectWriteTraceID is an optional caller-assigned correlation ID.
- `Properties` (`Properties`) — tag ``json:"properties"``: Properties holds the property values to write.

#### `type BatchUpdateObjectsParams` (struct)

```go
type BatchUpdateObjectsParams struct {
	// Inputs is the list of object updates.
	Inputs []BatchUpdateObjectInput `json:"inputs"`
}
```

BatchUpdateObjectsParams carries the inputs for updating up to 100 CRM
objects in a single batch call.

**Campos:**

- `Inputs` (`[]BatchUpdateObjectInput`) — tag ``json:"inputs"``: Inputs is the list of object updates.

**Métodos:**

```go
func (p BatchUpdateObjectsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchUpdateObjectsParams] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type BatchUpsertObjectsParams` (struct)

```go
type BatchUpsertObjectsParams struct {
	// Inputs is the list of object upserts.
	Inputs []BatchUpdateObjectInput `json:"inputs"`
}
```

BatchUpsertObjectsParams carries the inputs for creating or updating up to
100 CRM objects by a unique property in a single batch call.

**Campos:**

- `Inputs` (`[]BatchUpdateObjectInput`) — tag ``json:"inputs"``: Inputs is the list of object upserts.

**Métodos:**

```go
func (p BatchUpsertObjectsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [BatchUpsertObjectsParams] ensuring required array
fields marshal as [] instead of null without mutating the caller's value.

#### `type Client` (struct)

```go
type Client struct {
	// Objects provides generic operations on any HubSpot CRM object type.
	Objects *ObjectsService
	// Contacts provides operations on HubSpot CRM contacts.
	Contacts *ObjectTypeService
	// Companies provides operations on HubSpot CRM companies.
	Companies *ObjectTypeService
	// Deals provides operations on HubSpot CRM deals.
	Deals *ObjectTypeService
	// Tickets provides operations on HubSpot CRM tickets.
	Tickets *ObjectTypeService
	// Notes provides operations on HubSpot CRM notes.
	Notes *ObjectTypeService
	// Associations provides CRM Associations v4 operations.
	Associations *AssociationsService
	// Pipelines provides CRM Pipelines and Stages v3 operations.
	Pipelines *PipelinesService
	// Owners provides CRM Owners v3 read operations.
	Owners *OwnersService
	// Properties provides CRM Properties v3 operations.
	Properties *PropertiesService
	// Files provides Files v3 upload, search, metadata, and signed URL operations.
	Files *FilesService
	// OAuth provides OAuth v1 token exchange, refresh, inspection, and revocation.
	OAuth *OAuthService
	// Webhooks provides Webhooks v3 settings and subscription management.
	Webhooks *WebhooksService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies authentication to each outgoing request attempt.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// versions configures the API version segment per domain.
	versions APIVersions
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}
```

Client is a safe-for-concurrent-use HTTP client for the HubSpot API.

**Campos:**

- `Objects` (`*ObjectsService`): Objects provides generic operations on any HubSpot CRM object type.
- `Contacts` (`*ObjectTypeService`): Contacts provides operations on HubSpot CRM contacts.
- `Companies` (`*ObjectTypeService`): Companies provides operations on HubSpot CRM companies.
- `Deals` (`*ObjectTypeService`): Deals provides operations on HubSpot CRM deals.
- `Tickets` (`*ObjectTypeService`): Tickets provides operations on HubSpot CRM tickets.
- `Notes` (`*ObjectTypeService`): Notes provides operations on HubSpot CRM notes.
- `Associations` (`*AssociationsService`): Associations provides CRM Associations v4 operations.
- `Pipelines` (`*PipelinesService`): Pipelines provides CRM Pipelines and Stages v3 operations.
- `Owners` (`*OwnersService`): Owners provides CRM Owners v3 read operations.
- `Properties` (`*PropertiesService`): Properties provides CRM Properties v3 operations.
- `Files` (`*FilesService`): Files provides Files v3 upload, search, metadata, and signed URL operations.
- `OAuth` (`*OAuthService`): OAuth provides OAuth v1 token exchange, refresh, inspection, and revocation.
- `Webhooks` (`*WebhooksService`): Webhooks provides Webhooks v3 settings and subscription management.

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

NewClientFromEnv constructs a [Client] configured from HUBSPOT_ACCESS_TOKEN,
HUBSPOT_ENVIRONMENT, HUBSPOT_BASE_URL, and HUBSPOT_TIMEOUT. Explicit [Option]
values passed in opts take precedence over environment variables, and
[WithBaseURL] (or HUBSPOT_BASE_URL) always takes precedence over
[WithEnvironment] (or HUBSPOT_ENVIRONMENT). It returns
[ErrMissingCredentials] if no authentication is configured by either the
environment or opts.

#### `type CreateAssociationInput` (struct)

```go
type CreateAssociationInput struct {
	// To identifies the target CRM object.
	To ObjectIDRef `json:"to"`
	// Types lists the association types to apply.
	Types []AssociationSpec `json:"types"`
}
```

CreateAssociationInput defines an association created atomically alongside a
new CRM object.

**Campos:**

- `To` (`ObjectIDRef`) — tag ``json:"to"``: To identifies the target CRM object.
- `Types` (`[]AssociationSpec`) — tag ``json:"types"``: Types lists the association types to apply.

**Métodos:**

```go
func (c CreateAssociationInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [CreateAssociationInput] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type CreateObjectParams` (struct)

```go
type CreateObjectParams struct {
	// Properties holds the initial property values for the new object.
	Properties Properties `json:"properties"`
	// Associations optionally links the new object to existing records on
	// creation.
	Associations []CreateAssociationInput `json:"associations"`
}
```

CreateObjectParams carries the payload for creating a CRM object.

**Campos:**

- `Properties` (`Properties`) — tag ``json:"properties"``: Properties holds the initial property values for the new object.
- `Associations` (`[]CreateAssociationInput`) — tag ``json:"associations"``: Associations optionally links the new object to existing records on

**Métodos:**

```go
func (p CreateObjectParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [CreateObjectParams] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type CreatePipelineParams` (struct)

```go
type CreatePipelineParams struct {
	// Label is the human-readable pipeline name.
	Label string `json:"label"`
	// DisplayOrder controls the pipeline's UI ordering.
	DisplayOrder int `json:"displayOrder"`
	// Stages defines the initial stages in the pipeline.
	Stages []CreateStageParams `json:"stages"`
	// PipelineID optionally specifies a custom pipeline ID.
	PipelineID string `json:"pipelineId,omitzero"`
}
```

CreatePipelineParams carries the payload for creating a CRM pipeline.

**Campos:**

- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable pipeline name.
- `DisplayOrder` (`int`) — tag ``json:"displayOrder"``: DisplayOrder controls the pipeline's UI ordering.
- `Stages` (`[]CreateStageParams`) — tag ``json:"stages"``: Stages defines the initial stages in the pipeline.
- `PipelineID` (`string`) — tag ``json:"pipelineId,omitzero"``: PipelineID optionally specifies a custom pipeline ID.

**Métodos:**

```go
func (p CreatePipelineParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [CreatePipelineParams] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type CreatePropertyParams` (struct)

```go
type CreatePropertyParams struct {
	// Name is the internal property name (lowercase letters, digits, underscores).
	Name string `json:"name"`
	// Label is the human-readable label.
	Label string `json:"label"`
	// Type is the property data type (immutable after creation).
	Type string `json:"type"`
	// FieldType is the UI input widget type.
	FieldType string `json:"fieldType"`
	// GroupName is the target property group internal name.
	GroupName string `json:"groupName"`
	// Description optionally explains the property.
	Description string `json:"description,omitzero"`
	// DisplayOrder optionally sets the UI display order.
	DisplayOrder *int `json:"displayOrder,omitzero"`
	// Options lists allowed choices for enumeration properties.
	Options []PropertyOption `json:"options,omitzero"`
	// HasUniqueValue enforces unique values across records when true.
	HasUniqueValue *bool `json:"hasUniqueValue,omitzero"`
	// Hidden hides the property in the UI when true.
	Hidden *bool `json:"hidden,omitzero"`
	// FormField allows the property on forms when true.
	FormField *bool `json:"formField,omitzero"`
	// ExternalOptions marks options as externally managed when true.
	ExternalOptions *bool `json:"externalOptions,omitzero"`
	// CalculationFormula sets the formula for calculated properties.
	CalculationFormula string `json:"calculationFormula,omitzero"`
	// CurrencyPropertyName links a currency code property.
	CurrencyPropertyName string `json:"currencyPropertyName,omitzero"`
	// DataSensitivity sets the HubSpot data sensitivity classification.
	DataSensitivity string `json:"dataSensitivity,omitzero"`
	// NumberDisplayHint controls numeric display formatting.
	NumberDisplayHint string `json:"numberDisplayHint,omitzero"`
	// TextDisplayHint controls text display formatting.
	TextDisplayHint string `json:"textDisplayHint,omitzero"`
	// ReferencedObjectType identifies the referenced CRM object type.
	ReferencedObjectType string `json:"referencedObjectType,omitzero"`
	// ShowCurrencySymbol displays a currency symbol when true.
	ShowCurrencySymbol *bool `json:"showCurrencySymbol,omitzero"`
}
```

CreatePropertyParams carries the payload for creating a new CRM property.
Note that HubSpot treats a property's Type as immutable after creation.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the internal property name (lowercase letters, digits, underscores).
- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable label.
- `Type` (`string`) — tag ``json:"type"``: Type is the property data type (immutable after creation).
- `FieldType` (`string`) — tag ``json:"fieldType"``: FieldType is the UI input widget type.
- `GroupName` (`string`) — tag ``json:"groupName"``: GroupName is the target property group internal name.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description optionally explains the property.
- `DisplayOrder` (`*int`) — tag ``json:"displayOrder,omitzero"``: DisplayOrder optionally sets the UI display order.
- `Options` (`[]PropertyOption`) — tag ``json:"options,omitzero"``: Options lists allowed choices for enumeration properties.
- `HasUniqueValue` (`*bool`) — tag ``json:"hasUniqueValue,omitzero"``: HasUniqueValue enforces unique values across records when true.
- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden hides the property in the UI when true.
- `FormField` (`*bool`) — tag ``json:"formField,omitzero"``: FormField allows the property on forms when true.
- `ExternalOptions` (`*bool`) — tag ``json:"externalOptions,omitzero"``: ExternalOptions marks options as externally managed when true.
- `CalculationFormula` (`string`) — tag ``json:"calculationFormula,omitzero"``: CalculationFormula sets the formula for calculated properties.
- `CurrencyPropertyName` (`string`) — tag ``json:"currencyPropertyName,omitzero"``: CurrencyPropertyName links a currency code property.
- `DataSensitivity` (`string`) — tag ``json:"dataSensitivity,omitzero"``: DataSensitivity sets the HubSpot data sensitivity classification.
- `NumberDisplayHint` (`string`) — tag ``json:"numberDisplayHint,omitzero"``: NumberDisplayHint controls numeric display formatting.
- `TextDisplayHint` (`string`) — tag ``json:"textDisplayHint,omitzero"``: TextDisplayHint controls text display formatting.
- `ReferencedObjectType` (`string`) — tag ``json:"referencedObjectType,omitzero"``: ReferencedObjectType identifies the referenced CRM object type.
- `ShowCurrencySymbol` (`*bool`) — tag ``json:"showCurrencySymbol,omitzero"``: ShowCurrencySymbol displays a currency symbol when true.

#### `type CreateStageParams` (struct)

```go
type CreateStageParams struct {
	// Label is the human-readable stage name.
	Label string `json:"label"`
	// DisplayOrder controls the stage's position in the pipeline.
	DisplayOrder int `json:"displayOrder"`
	// Metadata holds optional stage metadata (for example, probability).
	Metadata map[string]string `json:"metadata,omitzero"`
	// StageID optionally specifies a custom stage ID.
	StageID string `json:"stageId,omitzero"`
}
```

CreateStageParams carries the payload for creating a pipeline stage.

**Campos:**

- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable stage name.
- `DisplayOrder` (`int`) — tag ``json:"displayOrder"``: DisplayOrder controls the stage's position in the pipeline.
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitzero"``: Metadata holds optional stage metadata (for example, probability).
- `StageID` (`string`) — tag ``json:"stageId,omitzero"``: StageID optionally specifies a custom stage ID.

#### `type CreateWebhookSubscriptionParams` (struct)

```go
type CreateWebhookSubscriptionParams struct {
	// EventType is the HubSpot event type to subscribe to.
	EventType string `json:"eventType"`
	// EventTypeName is the optional custom event type name.
	EventTypeName string `json:"eventTypeName,omitzero"`
	// ObjectTypeID optionally specifies the CRM object type ID.
	ObjectTypeID string `json:"objectTypeId,omitzero"`
	// PropertyName optionally specifies the watched property for propertyChange
	// subscriptions.
	PropertyName string `json:"propertyName,omitzero"`
	// Active enables or pauses the subscription immediately on creation.
	Active *bool `json:"active,omitzero"`
}
```

CreateWebhookSubscriptionParams carries the payload for creating a webhook
subscription on a HubSpot app.

**Campos:**

- `EventType` (`string`) — tag ``json:"eventType"``: EventType is the HubSpot event type to subscribe to.
- `EventTypeName` (`string`) — tag ``json:"eventTypeName,omitzero"``: EventTypeName is the optional custom event type name.
- `ObjectTypeID` (`string`) — tag ``json:"objectTypeId,omitzero"``: ObjectTypeID optionally specifies the CRM object type ID.
- `PropertyName` (`string`) — tag ``json:"propertyName,omitzero"``: PropertyName optionally specifies the watched property for propertyChange
- `Active` (`*bool`) — tag ``json:"active,omitzero"``: Active enables or pauses the subscription immediately on creation.

#### `type Decimal` (struct)

```go
type Decimal struct {
	// raw holds the validated canonical decimal text.
	raw string
}
```

Decimal represents an exact base-10 numeric value without floating-point
rounding error. Use it for HubSpot currency amounts and numeric properties
instead of float64.

**Construtores:**

```go
func ParseDecimal(s string) (Decimal, error)
```

- **Parâmetros:** `s string`
- **Retornos:** `Decimal`, `error`

ParseDecimal validates and parses s as a base-10 decimal number (optional
leading '+' or '-', digits, optional fractional part). It rejects NaN, Inf,
scientific notation, and whitespace-only strings.

**Métodos:**

```go
func (d Decimal) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether d has not been set.

```go
func (d Decimal) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d as a JSON string, or null when unset.

```go
func (d Decimal) Rat() *big.Rat
```

- **Retornos:** `*big.Rat`

Rat returns d as an exact [*big.Rat]. It returns nil when d is zero/unset.

```go
func (d Decimal) String() string
```

- **Retornos:** `string`

String returns the raw decimal string representation.

```go
func (d *Decimal) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string, JSON number, or null into d.

#### `type DefaultAssociationItem` (struct)

```go
type DefaultAssociationItem struct {
	// From identifies the source object.
	From ObjectIDRef `json:"from"`
	// To identifies the target object.
	To ObjectIDRef `json:"to"`
	// AssociationSpec identifies the default association category and type ID.
	AssociationSpec AssociationSpec `json:"associationSpec"`
}
```

DefaultAssociationItem represents one association created by the default
association endpoint.

**Campos:**

- `From` (`ObjectIDRef`) — tag ``json:"from"``: From identifies the source object.
- `To` (`ObjectIDRef`) — tag ``json:"to"``: To identifies the target object.
- `AssociationSpec` (`AssociationSpec`) — tag ``json:"associationSpec"``: AssociationSpec identifies the default association category and type ID.

#### `type DeletePipelineParams` (struct)

```go
type DeletePipelineParams struct {
	// ValidateReferencesBeforeDelete checks references before deleting.
	ValidateReferencesBeforeDelete bool
	// ValidateDealStageUsagesBeforeDelete checks deal stage usages before
	// deleting.
	ValidateDealStageUsagesBeforeDelete bool
}
```

DeletePipelineParams configures optional validation flags when deleting a
CRM pipeline.

**Campos:**

- `ValidateReferencesBeforeDelete` (`bool`): ValidateReferencesBeforeDelete checks references before deleting.
- `ValidateDealStageUsagesBeforeDelete` (`bool`): ValidateDealStageUsagesBeforeDelete checks deal stage usages before

#### `type DeleteStageParams` (struct)

```go
type DeleteStageParams struct {
	// ValidateReferencesBeforeDelete checks references before deleting.
	ValidateReferencesBeforeDelete bool
}
```

DeleteStageParams configures optional validation flags when deleting a
pipeline stage.

**Campos:**

- `ValidateReferencesBeforeDelete` (`bool`): ValidateReferencesBeforeDelete checks references before deleting.

#### `type Environment` (named)

```go
type Environment string
```

Environment identifies a target HubSpot API deployment environment.

**Construtores:**

```go
func ParseEnvironment(raw string) (Environment, error)
```

- **Parâmetros:** `raw string`
- **Retornos:** `Environment`, `error`

ParseEnvironment normalizes and validates raw as an [Environment]. It
accepts "production" and "sandbox" (case-insensitive, surrounding whitespace
ignored) and returns a configuration error listing accepted values otherwise.

**Métodos:**

```go
func (e Environment) BaseURL() string
```

- **Retornos:** `string`

BaseURL returns the base URL associated with e, or the empty string when e
is not a recognized [Environment].

#### `type ErrorItem` (struct)

```go
type ErrorItem struct {
	// Code is the machine-readable error code for this item, if provided.
	Code string `json:"code,omitzero"`
	// Description is the human-readable description for this item, if provided.
	Description string `json:"message,omitzero"`
	// Field is the input field ("in") associated with this error, if provided.
	Field string `json:"in,omitzero"`
	// SubCategory is the HubSpot error sub-category for this item, if provided.
	SubCategory string `json:"subCategory,omitzero"`
	// Context holds additional key-value context returned by HubSpot.
	Context map[string][]string `json:"context,omitzero"`
}
```

ErrorItem represents a single error entry returned in a HubSpot error
response payload.

**Campos:**

- `Code` (`string`) — tag ``json:"code,omitzero"``: Code is the machine-readable error code for this item, if provided.
- `Description` (`string`) — tag ``json:"message,omitzero"``: Description is the human-readable description for this item, if provided.
- `Field` (`string`) — tag ``json:"in,omitzero"``: Field is the input field ("in") associated with this error, if provided.
- `SubCategory` (`string`) — tag ``json:"subCategory,omitzero"``: SubCategory is the HubSpot error sub-category for this item, if provided.
- `Context` (`map[string][]string`) — tag ``json:"context,omitzero"``: Context holds additional key-value context returned by HubSpot.

#### `type ExchangeTokenParams` (struct)

```go
type ExchangeTokenParams struct {
	// ClientID is the HubSpot OAuth app client identifier.
	ClientID string
	// ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
	ClientSecret Secret
	// RedirectURI is the redirect URI registered on the HubSpot app.
	RedirectURI string
	// Code is the single-use authorization code returned by HubSpot.
	Code Secret
	// CodeVerifier is the optional PKCE code verifier.
	CodeVerifier Secret
	// Scope optionally restricts requested scopes.
	Scope string
}
```

ExchangeTokenParams carries the parameters for exchanging an OAuth 2.0
authorization code for access and refresh tokens via POST /oauth/v1/token.

**Campos:**

- `ClientID` (`string`): ClientID is the HubSpot OAuth app client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
- `RedirectURI` (`string`): RedirectURI is the redirect URI registered on the HubSpot app.
- `Code` (`Secret`): Code is the single-use authorization code returned by HubSpot.
- `CodeVerifier` (`Secret`): CodeVerifier is the optional PKCE code verifier.
- `Scope` (`string`): Scope optionally restricts requested scopes.

#### `type File` (struct)

```go
type File struct {
	// ID is the numeric string identifier assigned by HubSpot.
	ID string `json:"id"`
	// Name is the file name without extension.
	Name string `json:"name,omitzero"`
	// Path is the full path of the file in HubSpot's file manager.
	Path string `json:"path,omitzero"`
	// Size is the file size in bytes.
	Size int64 `json:"size,omitzero"`
	// Type is the HubSpot file category (for example, "IMG", "DOCUMENT").
	Type string `json:"type,omitzero"`
	// Extension is the file extension (for example, "pdf", "png").
	Extension string `json:"extension,omitzero"`
	// DefaultHostingURL is the default CDN hosting URL.
	DefaultHostingURL string `json:"defaultHostingUrl,omitzero"`
	// URL is the primary file URL.
	URL string `json:"url,omitzero"`
	// IsUsableInContent reports whether the file can be embedded in CMS/email.
	IsUsableInContent bool `json:"isUsableInContent,omitzero"`
	// AllowsAnonymousAccess reports whether the file is accessible without auth.
	AllowsAnonymousAccess bool `json:"allowsAnonymousAccess,omitzero"`
	// Access is the HubSpot access level ("PUBLIC_INDEXABLE",
	// "PUBLIC_NOT_INDEXABLE", "HIDDEN_INDEXABLE", "HIDDEN_NOT_INDEXABLE",
	// "HIDDEN_PRIVATE", "PRIVATE").
	Access string `json:"access"`
	// ParentFolderID is the ID of the containing folder, if any.
	ParentFolderID string `json:"parentFolderId,omitzero"`
	// Encoding is the detected text encoding, if applicable.
	Encoding string `json:"encoding,omitzero"`
	// FileMD5 is the MD5 digest reported by HubSpot, if available.
	FileMD5 string `json:"fileMd5,omitzero"`
	// SourceGroup identifies the origin group of the file.
	SourceGroup string `json:"sourceGroup,omitzero"`
	// Width is the image width in pixels, if applicable.
	Width int `json:"width,omitzero"`
	// Height is the image height in pixels, if applicable.
	Height int `json:"height,omitzero"`
	// ExpiresAt is the Unix millisecond expiration timestamp, if set.
	ExpiresAt int64 `json:"expiresAt,omitzero"`
	// CreatedAt is when the file was uploaded.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the file was last updated.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the file is archived.
	Archived bool `json:"archived"`
	// ArchivedAt is when the file was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}
```

File represents a file stored in HubSpot's File Manager (Files v3 API).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the numeric string identifier assigned by HubSpot.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name is the file name without extension.
- `Path` (`string`) — tag ``json:"path,omitzero"``: Path is the full path of the file in HubSpot's file manager.
- `Size` (`int64`) — tag ``json:"size,omitzero"``: Size is the file size in bytes.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type is the HubSpot file category (for example, "IMG", "DOCUMENT").
- `Extension` (`string`) — tag ``json:"extension,omitzero"``: Extension is the file extension (for example, "pdf", "png").
- `DefaultHostingURL` (`string`) — tag ``json:"defaultHostingUrl,omitzero"``: DefaultHostingURL is the default CDN hosting URL.
- `URL` (`string`) — tag ``json:"url,omitzero"``: URL is the primary file URL.
- `IsUsableInContent` (`bool`) — tag ``json:"isUsableInContent,omitzero"``: IsUsableInContent reports whether the file can be embedded in CMS/email.
- `AllowsAnonymousAccess` (`bool`) — tag ``json:"allowsAnonymousAccess,omitzero"``: AllowsAnonymousAccess reports whether the file is accessible without auth.
- `Access` (`string`) — tag ``json:"access"``: Access is the HubSpot access level ("PUBLIC_INDEXABLE",
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitzero"``: ParentFolderID is the ID of the containing folder, if any.
- `Encoding` (`string`) — tag ``json:"encoding,omitzero"``: Encoding is the detected text encoding, if applicable.
- `FileMD5` (`string`) — tag ``json:"fileMd5,omitzero"``: FileMD5 is the MD5 digest reported by HubSpot, if available.
- `SourceGroup` (`string`) — tag ``json:"sourceGroup,omitzero"``: SourceGroup identifies the origin group of the file.
- `Width` (`int`) — tag ``json:"width,omitzero"``: Width is the image width in pixels, if applicable.
- `Height` (`int`) — tag ``json:"height,omitzero"``: Height is the image height in pixels, if applicable.
- `ExpiresAt` (`int64`) — tag ``json:"expiresAt,omitzero"``: ExpiresAt is the Unix millisecond expiration timestamp, if set.
- `CreatedAt` (`time.Time`) — tag ``json:"createdAt,omitzero"``: CreatedAt is when the file was uploaded.
- `UpdatedAt` (`time.Time`) — tag ``json:"updatedAt,omitzero"``: UpdatedAt is when the file was last updated.
- `Archived` (`bool`) — tag ``json:"archived"``: Archived reports whether the file is archived.
- `ArchivedAt` (`*time.Time`) — tag ``json:"archivedAt,omitzero"``: ArchivedAt is when the file was archived, if applicable.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level JSON fields returned by HubSpot.

**Métodos:**

```go
func (f File) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [File] including any unknown fields in [File.Extra].

```go
func (f *File) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [File] while preserving unknown fields in
[File.Extra].

#### `type FileGetParams` (struct)

```go
type FileGetParams struct {
	// Properties lists file properties to include.
	Properties []string
}
```

FileGetParams configures query parameters for GET /files/v3/files/{fileId}.

**Campos:**

- `Properties` (`[]string`): Properties lists file properties to include.

#### `type FileSearchParams` (struct)

```go
type FileSearchParams struct {
	// Properties lists file properties to include in results.
	Properties []string
	// After is the forward pagination cursor.
	After string
	// Before is the backward pagination cursor.
	Before string
	// Limit is the maximum number of files per page (up to 100).
	Limit int
	// Sort specifies the sort order (for example, "-createdAt").
	Sort []string
	// IDs filters by specific file IDs.
	IDs []string
	// IDGte filters files with ID >= value.
	IDGte string
	// IDLte filters files with ID <= value.
	IDLte string
	// CreatedAt filters by exact creation timestamp.
	CreatedAt string
	// CreatedAtLte filters files created at or before this timestamp.
	CreatedAtLte string
	// CreatedAtGte filters files created at or after this timestamp.
	CreatedAtGte string
	// UpdatedAt filters by exact update timestamp.
	UpdatedAt string
	// UpdatedAtLte filters files updated at or before this timestamp.
	UpdatedAtLte string
	// UpdatedAtGte filters files updated at or after this timestamp.
	UpdatedAtGte string
	// Name filters by file name.
	Name string
	// Path filters by exact file path.
	Path string
	// ParentFolderIDs filters by containing folder IDs.
	ParentFolderIDs []string
	// Size filters by exact file size in bytes.
	Size *int64
	// SizeGte filters files with size >= value.
	SizeGte *int64
	// SizeLte filters files with size <= value.
	SizeLte *int64
	// Height filters images by exact height.
	Height *int
	// HeightGte filters images with height >= value.
	HeightGte *int
	// HeightLte filters images with height <= value.
	HeightLte *int
	// Width filters images by exact width.
	Width *int
	// WidthGte filters images with width >= value.
	WidthGte *int
	// WidthLte filters images with width <= value.
	WidthLte *int
	// Encoding filters by file encoding.
	Encoding string
	// Type filters by HubSpot file type.
	Type string
	// Extension filters by file extension.
	Extension string
	// URL filters by file URL.
	URL string
	// IsUsableInContent filters by content usability.
	IsUsableInContent *bool
	// AllowsAnonymousAccess filters by anonymous access flag.
	AllowsAnonymousAccess *bool
	// FileMD5 filters by MD5 checksum.
	FileMD5 string
	// ExpiresAt filters by exact expiration timestamp.
	ExpiresAt string
	// ExpiresAtGte filters files expiring at or after this timestamp.
	ExpiresAtGte string
	// ExpiresAtLte filters files expiring at or before this timestamp.
	ExpiresAtLte string
}
```

FileSearchParams configures query parameters for GET /files/v3/files/search.

**Campos:**

- `Properties` (`[]string`): Properties lists file properties to include in results.
- `After` (`string`): After is the forward pagination cursor.
- `Before` (`string`): Before is the backward pagination cursor.
- `Limit` (`int`): Limit is the maximum number of files per page (up to 100).
- `Sort` (`[]string`): Sort specifies the sort order (for example, "-createdAt").
- `IDs` (`[]string`): IDs filters by specific file IDs.
- `IDGte` (`string`): IDGte filters files with ID >= value.
- `IDLte` (`string`): IDLte filters files with ID <= value.
- `CreatedAt` (`string`): CreatedAt filters by exact creation timestamp.
- `CreatedAtLte` (`string`): CreatedAtLte filters files created at or before this timestamp.
- `CreatedAtGte` (`string`): CreatedAtGte filters files created at or after this timestamp.
- `UpdatedAt` (`string`): UpdatedAt filters by exact update timestamp.
- `UpdatedAtLte` (`string`): UpdatedAtLte filters files updated at or before this timestamp.
- `UpdatedAtGte` (`string`): UpdatedAtGte filters files updated at or after this timestamp.
- `Name` (`string`): Name filters by file name.
- `Path` (`string`): Path filters by exact file path.
- `ParentFolderIDs` (`[]string`): ParentFolderIDs filters by containing folder IDs.
- `Size` (`*int64`): Size filters by exact file size in bytes.
- `SizeGte` (`*int64`): SizeGte filters files with size >= value.
- `SizeLte` (`*int64`): SizeLte filters files with size <= value.
- `Height` (`*int`): Height filters images by exact height.
- `HeightGte` (`*int`): HeightGte filters images with height >= value.
- `HeightLte` (`*int`): HeightLte filters images with height <= value.
- `Width` (`*int`): Width filters images by exact width.
- `WidthGte` (`*int`): WidthGte filters images with width >= value.
- `WidthLte` (`*int`): WidthLte filters images with width <= value.
- `Encoding` (`string`): Encoding filters by file encoding.
- `Type` (`string`): Type filters by HubSpot file type.
- `Extension` (`string`): Extension filters by file extension.
- `URL` (`string`): URL filters by file URL.
- `IsUsableInContent` (`*bool`): IsUsableInContent filters by content usability.
- `AllowsAnonymousAccess` (`*bool`): AllowsAnonymousAccess filters by anonymous access flag.
- `FileMD5` (`string`): FileMD5 filters by MD5 checksum.
- `ExpiresAt` (`string`): ExpiresAt filters by exact expiration timestamp.
- `ExpiresAtGte` (`string`): ExpiresAtGte filters files expiring at or after this timestamp.
- `ExpiresAtLte` (`string`): ExpiresAtLte filters files expiring at or before this timestamp.

#### `type FileUploadOptions` (struct)

```go
type FileUploadOptions struct {
	// Access sets the file visibility ("PRIVATE", "PUBLIC_INDEXABLE",
	// "PUBLIC_NOT_INDEXABLE", "HIDDEN_PRIVATE", etc.).
	Access string `json:"access"`
	// TTL sets an optional time-to-live string (for example, "P3M").
	TTL string `json:"ttl,omitzero"`
	// Overwrite replaces an existing file with the same name when true.
	Overwrite bool `json:"overwrite,omitzero"`
	// DuplicateValidationStrategy controls duplicate detection ("NONE",
	// "REJECT", "RETURN_EXISTING").
	DuplicateValidationStrategy string `json:"duplicateValidationStrategy,omitzero"`
	// DuplicateValidationScope sets the scope for duplicate detection
	// ("EXACT_FOLDER" or "ENTIRE_PORTAL").
	DuplicateValidationScope string `json:"duplicateValidationScope,omitzero"`
}
```

FileUploadOptions configures HubSpot's JSON-encoded "options" form field
during a multipart file upload.

**Campos:**

- `Access` (`string`) — tag ``json:"access"``: Access sets the file visibility ("PRIVATE", "PUBLIC_INDEXABLE",
- `TTL` (`string`) — tag ``json:"ttl,omitzero"``: TTL sets an optional time-to-live string (for example, "P3M").
- `Overwrite` (`bool`) — tag ``json:"overwrite,omitzero"``: Overwrite replaces an existing file with the same name when true.
- `DuplicateValidationStrategy` (`string`) — tag ``json:"duplicateValidationStrategy,omitzero"``: DuplicateValidationStrategy controls duplicate detection ("NONE",
- `DuplicateValidationScope` (`string`) — tag ``json:"duplicateValidationScope,omitzero"``: DuplicateValidationScope sets the scope for duplicate detection

#### `type FilesService` (struct)

```go
type FilesService struct {
	// client is the parent HubSpot API client.
	client *Client
}
```

FilesService provides HubSpot Files v3 operations.

**Métodos:**

```go
func (s *FilesService) Delete(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

Delete deletes a file from HubSpot's File Manager. Destructive operation:
Delete never retries automatically.

```go
func (s *FilesService) Get(ctx context.Context, id string, params FileGetParams) (File, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params FileGetParams`
- **Retornos:** `File`, `*Response`, `error`

Get retrieves metadata for a single file by ID.

```go
func (s *FilesService) GetSignedURL(ctx context.Context, id string, params SignedURLParams) (SignedURL, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params SignedURLParams`
- **Retornos:** `SignedURL`, `*Response`, `error`

GetSignedURL generates a temporary signed download URL for a private file.
The returned [SignedURL.URL] is wrapped in [Secret] so it never appears in
logs, errors, or formatted output.

```go
func (s *FilesService) Search(ctx context.Context, params FileSearchParams) (Page[File], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params FileSearchParams`
- **Retornos:** `Page[File]`, `*Response`, `error`

Search searches files in HubSpot's File Manager and returns a single page.

```go
func (s *FilesService) SearchAll(ctx context.Context, params FileSearchParams) iter.Seq2[File, error]
```

- **Parâmetros:** `ctx context.Context`, `params FileSearchParams`
- **Retornos:** `iter.Seq2[File, error]`

SearchAll returns an [iter.Seq2] iterator over all files matching params.

```go
func (s *FilesService) Update(ctx context.Context, id string, params UpdateFileParams) (File, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params UpdateFileParams`
- **Retornos:** `File`, `*Response`, `error`

Update updates mutable metadata for a file. Update never retries
automatically.

```go
func (s *FilesService) Upload(ctx context.Context, params UploadFileParams) (File, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params UploadFileParams`
- **Retornos:** `File`, `*Response`, `error`

Upload streams a file to HubSpot via multipart/form-data without buffering
the file in memory. FolderID and FolderPath are mutually exclusive. Upload
uses an activity-renewed idle timeout so large files are not aborted by the
standard request timeout, and returns promptly if ctx is canceled even when
params.Reader is blocked. Upload never retries automatically.

#### `type GDPRDeleteParams` (struct)

```go
type GDPRDeleteParams struct {
	// ObjectID is the record identifier (or unique property value when
	// IDProperty is set).
	ObjectID string `json:"objectId"`
	// IDProperty optionally identifies the record by a unique property such as
	// "email".
	IDProperty string `json:"idProperty,omitzero"`
}
```

GDPRDeleteParams identifies a CRM record for permanent, irreversible GDPR
deletion.

**Campos:**

- `ObjectID` (`string`) — tag ``json:"objectId"``: ObjectID is the record identifier (or unique property value when
- `IDProperty` (`string`) — tag ``json:"idProperty,omitzero"``: IDProperty optionally identifies the record by a unique property such as

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// Limit is the maximum number of items requested per page (up to 100 on
	// most HubSpot endpoints). Zero uses the server default.
	Limit int
	// After is the opaque pagination cursor from a previous [Page.NextCursor].
	After string
}
```

ListOptions configures cursor pagination for list endpoints.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of items requested per page (up to 100 on
- `After` (`string`): After is the opaque pagination cursor from a previous [Page.NextCursor].

#### `type MemoryTokenStore` (struct)

```go
type MemoryTokenStore struct {
	// mu guards tok.
	mu sync.RWMutex
	// tok is the stored token.
	tok Token
}
```

MemoryTokenStore is a concurrency-safe in-memory [TokenStore] useful for
single-process services and tests.

**Construtores:**

```go
func NewMemoryTokenStore(initial Token) *MemoryTokenStore
```

- **Parâmetros:** `initial Token`
- **Retornos:** `*MemoryTokenStore`

NewMemoryTokenStore returns a [MemoryTokenStore] seeded with initial.

**Métodos:**

```go
func (s *MemoryTokenStore) Load(ctx context.Context) (Token, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Token`, `error`

Load returns the currently stored [Token].

```go
func (s *MemoryTokenStore) Save(ctx context.Context, tok Token) error
```

- **Parâmetros:** `ctx context.Context`, `tok Token`
- **Retornos:** `error`

Save stores tok in memory.

#### `type MergeObjectsParams` (struct)

```go
type MergeObjectsParams struct {
	// PrimaryObjectID is the surviving object ID.
	PrimaryObjectID string `json:"primaryObjectId"`
	// ObjectIDToMerge is the secondary object ID that will be merged into
	// PrimaryObjectID.
	ObjectIDToMerge string `json:"objectIdToMerge"`
}
```

MergeObjectsParams specifies the primary and secondary object IDs for a CRM
record merge.

**Campos:**

- `PrimaryObjectID` (`string`) — tag ``json:"primaryObjectId"``: PrimaryObjectID is the surviving object ID.
- `ObjectIDToMerge` (`string`) — tag ``json:"objectIdToMerge"``: ObjectIDToMerge is the secondary object ID that will be merged into

#### `type OAuthService` (struct)

```go
type OAuthService struct {
	// client is the parent HubSpot API client.
	client *Client
}
```

OAuthService provides HubSpot OAuth v1 token exchange, refresh, inspection,
and revocation operations.

**Métodos:**

```go
func (s *OAuthService) DeleteRefreshToken(ctx context.Context, token Secret) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `token Secret`
- **Retornos:** `*Response`, `error`

DeleteRefreshToken revokes an OAuth refresh token via DELETE
/oauth/v1/refresh-tokens/{token}. Destructive operation: DeleteRefreshToken
never retries automatically and redacts the token from logs and errors.

```go
func (s *OAuthService) ExchangeToken(ctx context.Context, params ExchangeTokenParams) (OAuthTokenResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ExchangeTokenParams`
- **Retornos:** `OAuthTokenResult`, `*Response`, `error`

ExchangeToken exchanges an OAuth 2.0 authorization code for access and
refresh tokens. ExchangeToken never retries automatically and scrubs
credentials from any error response.

```go
func (s *OAuthService) GetAccessTokenInfo(ctx context.Context, token Secret) (AccessTokenInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `token Secret`
- **Retornos:** `AccessTokenInfo`, `*Response`, `error`

GetAccessTokenInfo retrieves metadata for an OAuth access token via GET
/oauth/v1/access-tokens/{token}. The token is redacted from debug logs and
error messages even though HubSpot passes it in the URL path.

```go
func (s *OAuthService) GetRefreshTokenInfo(ctx context.Context, token Secret) (RefreshTokenInfo, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `token Secret`
- **Retornos:** `RefreshTokenInfo`, `*Response`, `error`

GetRefreshTokenInfo retrieves metadata for an OAuth refresh token via GET
/oauth/v1/refresh-tokens/{token}. The token is redacted from debug logs and
error messages even though HubSpot passes it in the URL path.

```go
func (s *OAuthService) RefreshToken(ctx context.Context, params RefreshTokenParams) (OAuthTokenResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params RefreshTokenParams`
- **Retornos:** `OAuthTokenResult`, `*Response`, `error`

RefreshToken requests a new access token using a refresh token. RefreshToken
never retries automatically and scrubs credentials from any error response.

#### `type OAuthTokenResult` (struct)

```go
type OAuthTokenResult struct {
	// AccessToken is the issued OAuth 2.0 access token wrapped in [Secret].
	AccessToken Secret `json:"access_token"`
	// RefreshToken is the refresh token wrapped in [Secret].
	RefreshToken Secret `json:"refresh_token"`
	// IDToken is the optional OpenID Connect ID token wrapped in [Secret].
	IDToken Secret `json:"id_token,omitzero"`
	// TokenType is the token type (typically "bearer").
	TokenType string `json:"token_type"`
	// TokenUse describes the token usage classification.
	TokenUse string `json:"token_use,omitzero"`
	// ExpiresIn is the access token lifetime in seconds (typically 1800).
	ExpiresIn int64 `json:"expires_in"`
	// HubID is the HubSpot portal ID, if included.
	HubID int64 `json:"hub_id,omitzero"`
	// UserID is the authorizing HubSpot user ID, if included.
	UserID int64 `json:"user_id,omitzero"`
	// Scopes lists the granted OAuth scopes, if included.
	Scopes []string `json:"scopes,omitzero"`
}
```

OAuthTokenResult represents the token payload returned by POST
/oauth/v1/token. Sensitive token values are wrapped in [Secret].

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token"``: AccessToken is the issued OAuth 2.0 access token wrapped in [Secret].
- `RefreshToken` (`Secret`) — tag ``json:"refresh_token"``: RefreshToken is the refresh token wrapped in [Secret].
- `IDToken` (`Secret`) — tag ``json:"id_token,omitzero"``: IDToken is the optional OpenID Connect ID token wrapped in [Secret].
- `TokenType` (`string`) — tag ``json:"token_type"``: TokenType is the token type (typically "bearer").
- `TokenUse` (`string`) — tag ``json:"token_use,omitzero"``: TokenUse describes the token usage classification.
- `ExpiresIn` (`int64`) — tag ``json:"expires_in"``: ExpiresIn is the access token lifetime in seconds (typically 1800).
- `HubID` (`int64`) — tag ``json:"hub_id,omitzero"``: HubID is the HubSpot portal ID, if included.
- `UserID` (`int64`) — tag ``json:"user_id,omitzero"``: UserID is the authorizing HubSpot user ID, if included.
- `Scopes` (`[]string`) — tag ``json:"scopes,omitzero"``: Scopes lists the granted OAuth scopes, if included.

#### `type Object` (struct)

```go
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
```

Object represents a HubSpot CRM record (contact, company, deal, ticket,
note, or custom object) returned by the CRM Objects API.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the numeric string identifier assigned by HubSpot.
- `Properties` (`Properties`) — tag ``json:"properties"``: Properties holds the record's CRM property values.
- `PropertiesWithHistory` (`map[string][]PropertyHistoryEntry`) — tag ``json:"propertiesWithHistory,omitzero"``: PropertiesWithHistory holds historical property values when requested.
- `Associations` (`map[string]ObjectAssociationCollection`) — tag ``json:"associations,omitzero"``: Associations holds associated object collections when requested via query.
- `CreatedAt` (`time.Time`) — tag ``json:"createdAt,omitzero"``: CreatedAt is the timestamp when the record was created.
- `UpdatedAt` (`time.Time`) — tag ``json:"updatedAt,omitzero"``: UpdatedAt is the timestamp when the record was last updated.
- `Archived` (`bool`) — tag ``json:"archived"``: Archived reports whether the record is archived in the recycle bin.
- `ArchivedAt` (`*time.Time`) — tag ``json:"archivedAt,omitzero"``: ArchivedAt is the timestamp when the record was archived, if applicable.
- `New` (`bool`) — tag ``json:"new,omitzero"``: New reports whether a batch upsert created this record rather than
- `ObjectWriteTraceID` (`string`) — tag ``json:"objectWriteTraceId,omitzero"``: ObjectWriteTraceID echoes the caller-supplied write trace ID in batch
- `URL` (`string`) — tag ``json:"url,omitzero"``: URL is the optional HubSpot web URL for this record.
- `Warnings` (`[]ObjectWarning`) — tag ``json:"warnings,omitzero"``: Warnings holds non-fatal warnings returned alongside the record.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level JSON fields returned by HubSpot.

**Métodos:**

```go
func (o Object) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes an [Object] including any unknown fields in
[Object.Extra].

```go
func (o *Object) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [Object] while preserving unknown fields in
[Object.Extra].

#### `type ObjectAssociationCollection` (struct)

```go
type ObjectAssociationCollection struct {
	// Results lists the associated object references.
	Results []ObjectAssociationItem `json:"results"`
	// Paging holds cursor links for further associated records, if any.
	Paging *Paging `json:"paging,omitzero"`
}
```

ObjectAssociationCollection holds a page of associated objects embedded in a
CRM object GET or List response.

**Campos:**

- `Results` (`[]ObjectAssociationItem`) — tag ``json:"results"``: Results lists the associated object references.
- `Paging` (`*Paging`) — tag ``json:"paging,omitzero"``: Paging holds cursor links for further associated records, if any.

#### `type ObjectAssociationItem` (struct)

```go
type ObjectAssociationItem struct {
	// ID is the associated object's identifier.
	ID string `json:"id"`
	// Type is the association type label (for example, "contact_to_company").
	Type string `json:"type"`
}
```

ObjectAssociationItem represents one associated object reference embedded in
a CRM object response.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the associated object's identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is the association type label (for example, "contact_to_company").

#### `type ObjectGetParams` (struct)

```go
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
```

ObjectGetParams configures query parameters for retrieving a single CRM
object.

**Campos:**

- `Properties` (`[]string`): Properties lists the property names to include.
- `PropertiesWithHistory` (`[]string`): PropertiesWithHistory lists property names whose full history should be
- `Associations` (`[]string`): Associations lists associated object types to include.
- `Archived` (`bool`): Archived returns the record even if it is archived when true.
- `IDProperty` (`string`): IDProperty specifies a unique property name (for example, "email") to use

#### `type ObjectIDRef` (struct)

```go
type ObjectIDRef struct {
	// ID is the CRM object identifier.
	ID string `json:"id"`
}
```

ObjectIDRef identifies a CRM object by its ID in request payloads.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the CRM object identifier.

#### `type ObjectListParams` (struct)

```go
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
```

ObjectListParams configures query parameters for listing CRM objects.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of records returned per page (up to 100).
- `After` (`string`): After is the cursor returned in [Page.NextCursor].
- `Properties` (`[]string`): Properties lists the property names to include in each record.
- `PropertiesWithHistory` (`[]string`): PropertiesWithHistory lists property names whose full history should be
- `Associations` (`[]string`): Associations lists associated object types to include on each record.
- `Archived` (`bool`): Archived includes only archived records when true.

#### `type ObjectTypeService` (struct)

```go
type ObjectTypeService struct {
	// objects is the underlying generic [ObjectsService].
	objects *ObjectsService
	// objectType is the fixed HubSpot CRM object type path segment.
	objectType string
}
```

ObjectTypeService is a convenience shortcut bound to a single standard CRM
object type (contacts, companies, deals, tickets, or notes).

**Métodos:**

```go
func (s *ObjectTypeService) All(ctx context.Context, params ObjectListParams) iter.Seq2[Object, error]
```

- **Parâmetros:** `ctx context.Context`, `params ObjectListParams`
- **Retornos:** `iter.Seq2[Object, error]`

All returns an [iter.Seq2] iterator over all records matching params.

```go
func (s *ObjectTypeService) Archive(ctx context.Context, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `*Response`, `error`

Archive moves a record to the recycle bin. Destructive operation: Archive
never retries automatically.

```go
func (s *ObjectTypeService) BatchArchive(ctx context.Context, params BatchArchiveObjectsParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params BatchArchiveObjectsParams`
- **Retornos:** `*Response`, `error`

BatchArchive archives up to 100 records in one call. Destructive operation:
BatchArchive never retries automatically.

```go
func (s *ObjectTypeService) BatchCreate(ctx context.Context, params BatchCreateObjectsParams) (BatchResult[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params BatchCreateObjectsParams`
- **Retornos:** `BatchResult[Object]`, `*Response`, `error`

BatchCreate creates up to 100 records in one call. BatchCreate never retries
automatically.

```go
func (s *ObjectTypeService) BatchRead(ctx context.Context, params BatchReadObjectsParams) (BatchResult[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params BatchReadObjectsParams`
- **Retornos:** `BatchResult[Object]`, `*Response`, `error`

BatchRead retrieves up to 100 records by ID or unique property.

```go
func (s *ObjectTypeService) BatchUpdate(ctx context.Context, params BatchUpdateObjectsParams) (BatchResult[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params BatchUpdateObjectsParams`
- **Retornos:** `BatchResult[Object]`, `*Response`, `error`

BatchUpdate updates up to 100 records in one call. BatchUpdate never retries
automatically.

```go
func (s *ObjectTypeService) BatchUpsert(ctx context.Context, params BatchUpsertObjectsParams) (BatchResult[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params BatchUpsertObjectsParams`
- **Retornos:** `BatchResult[Object]`, `*Response`, `error`

BatchUpsert creates or updates up to 100 records in one call. BatchUpsert
never retries automatically.

```go
func (s *ObjectTypeService) Create(ctx context.Context, params CreateObjectParams) (Object, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreateObjectParams`
- **Retornos:** `Object`, `*Response`, `error`

Create creates a new record. Create never retries automatically.

```go
func (s *ObjectTypeService) GDPRDelete(ctx context.Context, params GDPRDeleteParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params GDPRDeleteParams`
- **Retornos:** `*Response`, `error`

GDPRDelete permanently deletes a record in compliance with GDPR. Destructive
operation: GDPRDelete cannot be undone and never retries automatically.

```go
func (s *ObjectTypeService) Get(ctx context.Context, id string, params ObjectGetParams) (Object, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params ObjectGetParams`
- **Retornos:** `Object`, `*Response`, `error`

Get retrieves a single record by ID or unique property.

```go
func (s *ObjectTypeService) List(ctx context.Context, params ObjectListParams) (Page[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ObjectListParams`
- **Retornos:** `Page[Object]`, `*Response`, `error`

List returns a single cursor-paginated page of records.

```go
func (s *ObjectTypeService) Merge(ctx context.Context, params MergeObjectsParams) (Object, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params MergeObjectsParams`
- **Retornos:** `Object`, `*Response`, `error`

Merge merges two records into a single surviving record. Destructive
operation: Merge cannot be undone and never retries automatically.

```go
func (s *ObjectTypeService) Search(ctx context.Context, params SearchObjectsParams) (SearchObjectsResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params SearchObjectsParams`
- **Retornos:** `SearchObjectsResult`, `*Response`, `error`

Search executes a CRM Search query for this object type.

```go
func (s *ObjectTypeService) SearchAll(ctx context.Context, params SearchObjectsParams) iter.Seq2[Object, error]
```

- **Parâmetros:** `ctx context.Context`, `params SearchObjectsParams`
- **Retornos:** `iter.Seq2[Object, error]`

SearchAll iterates over all matching records up to the 10,000-result cap,
returning [ErrSearchLimitReached] if more matches exist beyond the cap.

```go
func (s *ObjectTypeService) Update(ctx context.Context, id string, params UpdateObjectParams) (Object, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params UpdateObjectParams`
- **Retornos:** `Object`, `*Response`, `error`

Update updates properties on an existing record. Update never retries
automatically.

#### `type ObjectWarning` (struct)

```go
type ObjectWarning struct {
	// Category identifies the warning category.
	Category string `json:"category"`
	// Message describes the warning condition.
	Message string `json:"message"`
	// Context provides additional key-value details for the warning.
	Context map[string][]string `json:"context,omitzero"`
}
```

ObjectWarning represents a non-fatal warning attached to a CRM object
response.

**Campos:**

- `Category` (`string`) — tag ``json:"category"``: Category identifies the warning category.
- `Message` (`string`) — tag ``json:"message"``: Message describes the warning condition.
- `Context` (`map[string][]string`) — tag ``json:"context,omitzero"``: Context provides additional key-value details for the warning.

#### `type ObjectsService` (struct)

```go
type ObjectsService struct {
	// client is the parent HubSpot API client.
	client *Client
}
```

ObjectsService provides generic operations on any HubSpot CRM object type
(standard or custom).

**Métodos:**

```go
func (s *ObjectsService) All(ctx context.Context, objectType string, params ObjectListParams) iter.Seq2[Object, error]
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params ObjectListParams`
- **Retornos:** `iter.Seq2[Object, error]`

All returns an [iter.Seq2] iterator over all CRM objects matching params.

```go
func (s *ObjectsService) Archive(ctx context.Context, objectType, id string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `id string`
- **Retornos:** `*Response`, `error`

Archive moves a CRM object to the HubSpot recycle bin (soft delete).
Destructive operation: Archive never retries automatically.

```go
func (s *ObjectsService) BatchArchive(ctx context.Context, objectType string, params BatchArchiveObjectsParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params BatchArchiveObjectsParams`
- **Retornos:** `*Response`, `error`

BatchArchive archives up to 100 CRM objects in one call. Destructive
operation: BatchArchive never retries automatically.

```go
func (s *ObjectsService) BatchCreate(ctx context.Context, objectType string, params BatchCreateObjectsParams) (BatchResult[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params BatchCreateObjectsParams`
- **Retornos:** `BatchResult[Object]`, `*Response`, `error`

BatchCreate creates up to 100 CRM objects in one call. On HTTP 207
Multi-Status, it returns the decoded [BatchResult] alongside a
[*PartialBatchError] matching [ErrPartialSuccess]. BatchCreate never retries
automatically.

```go
func (s *ObjectsService) BatchRead(ctx context.Context, objectType string, params BatchReadObjectsParams) (BatchResult[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params BatchReadObjectsParams`
- **Retornos:** `BatchResult[Object]`, `*Response`, `error`

BatchRead retrieves up to 100 CRM objects by ID or unique property. Although
HubSpot uses HTTP POST for this endpoint, it is a read-only operation and is
explicitly marked eligible for automatic retries on transient failures while
still forbidding HTTP redirects. On HTTP 207 Multi-Status, it returns the
decoded [BatchResult] alongside [*PartialBatchError].

```go
func (s *ObjectsService) BatchUpdate(ctx context.Context, objectType string, params BatchUpdateObjectsParams) (BatchResult[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params BatchUpdateObjectsParams`
- **Retornos:** `BatchResult[Object]`, `*Response`, `error`

BatchUpdate updates up to 100 CRM objects in one call. On HTTP 207
Multi-Status, it returns the decoded [BatchResult] alongside
[*PartialBatchError]. BatchUpdate never retries automatically.

```go
func (s *ObjectsService) BatchUpsert(ctx context.Context, objectType string, params BatchUpsertObjectsParams) (BatchResult[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params BatchUpsertObjectsParams`
- **Retornos:** `BatchResult[Object]`, `*Response`, `error`

BatchUpsert creates or updates up to 100 CRM objects by a unique property in
one call. On HTTP 207 Multi-Status, it returns the decoded [BatchResult]
alongside [*PartialBatchError]. BatchUpsert never retries automatically.

```go
func (s *ObjectsService) Create(ctx context.Context, objectType string, params CreateObjectParams) (Object, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params CreateObjectParams`
- **Retornos:** `Object`, `*Response`, `error`

Create creates a new CRM object of objectType. Because HubSpot does not
support an Idempotency-Key header, Create never retries automatically.

```go
func (s *ObjectsService) GDPRDelete(ctx context.Context, objectType string, params GDPRDeleteParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params GDPRDeleteParams`
- **Retornos:** `*Response`, `error`

GDPRDelete permanently and irreversibly deletes a CRM record and its
associated content in compliance with GDPR. Destructive operation:
GDPRDelete cannot be undone and never retries automatically.

```go
func (s *ObjectsService) Get(ctx context.Context, objectType, id string, params ObjectGetParams) (Object, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `id string`, `params ObjectGetParams`
- **Retornos:** `Object`, `*Response`, `error`

Get retrieves a single CRM object by ID (or by a unique property when
[ObjectGetParams.IDProperty] is set). When IDProperty is set, id is redacted
from debug logs and echoed error responses.

```go
func (s *ObjectsService) List(ctx context.Context, objectType string, params ObjectListParams) (Page[Object], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params ObjectListParams`
- **Retornos:** `Page[Object]`, `*Response`, `error`

List returns a single cursor-paginated page of CRM objects of objectType.

```go
func (s *ObjectsService) Merge(ctx context.Context, objectType string, params MergeObjectsParams) (Object, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params MergeObjectsParams`
- **Retornos:** `Object`, `*Response`, `error`

Merge merges two CRM records into a single surviving record. Destructive
operation: merging records cannot be undone and Merge never retries
automatically.

```go
func (s *ObjectsService) Search(ctx context.Context, objectType string, params SearchObjectsParams) (SearchObjectsResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params SearchObjectsParams`
- **Retornos:** `SearchObjectsResult`, `*Response`, `error`

Search executes a HubSpot CRM Search query and returns a single page.
Although HubSpot uses HTTP POST for this endpoint, Search is read-only and
is explicitly marked eligible for automatic retries on transient failures
while still forbidding HTTP redirects.

```go
func (s *ObjectsService) SearchAll(ctx context.Context, objectType string, params SearchObjectsParams) iter.Seq2[Object, error]
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params SearchObjectsParams`
- **Retornos:** `iter.Seq2[Object, error]`

SearchAll returns an [iter.Seq2] iterator over all CRM objects matching
params. Because the HubSpot CRM Search API enforces a hard cap of 10,000
results per query, SearchAll yields [ErrSearchLimitReached] if the server
indicates additional pages beyond [MaxSearchResults] instead of stopping
silently.

```go
func (s *ObjectsService) Update(ctx context.Context, objectType, id string, params UpdateObjectParams) (Object, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `id string`, `params UpdateObjectParams`
- **Retornos:** `Object`, `*Response`, `error`

Update updates properties on an existing CRM object. Update never retries
automatically. When [UpdateObjectParams.IDProperty] is set, id is redacted
from debug logs and echoed error responses.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client] created by [NewClient] or [NewClientFromEnv].

**Construtores:**

```go
func WithAPIVersions(versions APIVersions) Option
```

- **Parâmetros:** `versions APIVersions`
- **Retornos:** `Option`

WithAPIVersions overrides the API version tokens used when assembling
request paths. Empty fields retain the defaults from [DefaultAPIVersions].

```go
func WithAccessToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithAccessToken configures Bearer token authentication using a HubSpot
Private App access token, Project App service key, or OAuth 2.0 access token.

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
func WithEnvironment(env Environment) Option
```

- **Parâmetros:** `env Environment`
- **Retornos:** `Option`

WithEnvironment selects the target HubSpot API [Environment] ([Production] or
[Sandbox]). [Production] is the default. An explicit [WithBaseURL] always
takes precedence over [WithEnvironment], regardless of option order.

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
func WithRetry(policy RetryPolicy) Option
```

- **Parâmetros:** `policy RetryPolicy`
- **Retornos:** `Option`

WithRetry configures the [RetryPolicy] used for transient failures.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the per-attempt timeout covering request transmission and
response body reading.

```go
func WithUserAgent(ua string) Option
```

- **Parâmetros:** `ua string`
- **Retornos:** `Option`

WithUserAgent overrides the default User-Agent header ("hubspot-sdk-go/<Version>").

#### `type Owner` (struct)

```go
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
```

Owner represents a HubSpot CRM owner (user or queue) that can be assigned to
CRM records.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the HubSpot owner identifier.
- `Email` (`string`) — tag ``json:"email,omitzero"``: Email is the owner's email address, if available.
- `Type` (`string`) — tag ``json:"type"``: Type is the owner type ("PERSON" or "QUEUE").
- `FirstName` (`string`) — tag ``json:"firstName,omitzero"``: FirstName is the owner's first name.
- `LastName` (`string`) — tag ``json:"lastName,omitzero"``: LastName is the owner's last name.
- `UserID` (`int64`) — tag ``json:"userId,omitzero"``: UserID is the HubSpot user ID for active users.
- `UserIDIncludingInactive` (`int64`) — tag ``json:"userIdIncludingInactive,omitzero"``: UserIDIncludingInactive is the HubSpot user ID including deactivated users.
- `CreatedAt` (`time.Time`) — tag ``json:"createdAt,omitzero"``: CreatedAt is when the owner record was created.
- `UpdatedAt` (`time.Time`) — tag ``json:"updatedAt,omitzero"``: UpdatedAt is when the owner record was last updated.
- `Archived` (`bool`) — tag ``json:"archived"``: Archived reports whether the owner is archived.
- `Teams` (`[]OwnerTeam`) — tag ``json:"teams,omitzero"``: Teams lists the HubSpot teams this owner belongs to.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level JSON fields returned by HubSpot.

**Métodos:**

```go
func (o Owner) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes an [Owner] including any unknown fields in [Owner.Extra].

```go
func (o *Owner) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [Owner] while preserving unknown fields in
[Owner.Extra].

#### `type OwnerGetParams` (struct)

```go
type OwnerGetParams struct {
	// IDProperty selects which identifier is passed as id ("id" or "userId").
	IDProperty string
	// Archived returns the owner even if archived when true.
	Archived bool
}
```

OwnerGetParams configures query parameters for retrieving a single CRM owner.

**Campos:**

- `IDProperty` (`string`): IDProperty selects which identifier is passed as id ("id" or "userId").
- `Archived` (`bool`): Archived returns the owner even if archived when true.

#### `type OwnerListParams` (struct)

```go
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
```

OwnerListParams configures query parameters for listing CRM owners.

**Campos:**

- `Email` (`string`): Email filters owners by exact email address.
- `After` (`string`): After is the pagination cursor from [Page.NextCursor].
- `Limit` (`int`): Limit is the maximum number of owners returned per page (up to 500).
- `Archived` (`bool`): Archived returns only archived owners when true.

#### `type OwnerTeam` (struct)

```go
type OwnerTeam struct {
	// ID is the team identifier.
	ID string `json:"id"`
	// Name is the team display name.
	Name string `json:"name"`
	// Primary reports whether this is the owner's primary team.
	Primary bool `json:"primary"`
}
```

OwnerTeam describes a HubSpot team membership for an [Owner].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the team identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the team display name.
- `Primary` (`bool`) — tag ``json:"primary"``: Primary reports whether this is the owner's primary team.

#### `type OwnersService` (struct)

```go
type OwnersService struct {
	// client is the parent HubSpot API client.
	client *Client
}
```

OwnersService provides read operations on HubSpot CRM owners.

**Métodos:**

```go
func (s *OwnersService) All(ctx context.Context, params OwnerListParams) iter.Seq2[Owner, error]
```

- **Parâmetros:** `ctx context.Context`, `params OwnerListParams`
- **Retornos:** `iter.Seq2[Owner, error]`

All returns an [iter.Seq2] iterator over all CRM owners matching params.

```go
func (s *OwnersService) Get(ctx context.Context, id string, params OwnerGetParams) (Owner, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params OwnerGetParams`
- **Retornos:** `Owner`, `*Response`, `error`

Get retrieves a single CRM owner by owner ID (or user ID when
[OwnerGetParams.IDProperty] is "userId").

```go
func (s *OwnersService) List(ctx context.Context, params OwnerListParams) (Page[Owner], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params OwnerListParams`
- **Retornos:** `Page[Owner]`, `*Response`, `error`

List returns a single cursor-paginated page of CRM owners.

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Results contains the resources returned in this page.
	Results []T `json:"results"`
	// Paging holds cursor links for subsequent or previous pages.
	Paging *Paging `json:"paging,omitzero"`
}
```

Page holds a single page of items returned by a HubSpot cursor-paginated
list endpoint.

**Campos:**

- `Results` (`[]T`) — tag ``json:"results"``: Results contains the resources returned in this page.
- `Paging` (`*Paging`) — tag ``json:"paging,omitzero"``: Paging holds cursor links for subsequent or previous pages.

**Métodos:**

```go
func (p Page[T]) NextCursor() string
```

- **Retornos:** `string`

NextCursor returns the next-page "after" cursor, or empty when no further
pages exist.

#### `type Paging` (struct)

```go
type Paging struct {
	// Next holds the cursor and link for the next page, if any.
	Next *PagingLink `json:"next,omitzero"`
	// Prev holds the cursor and link for the previous page, if any.
	Prev *PrevPagingLink `json:"prev,omitzero"`
}
```

Paging holds cursor pagination links returned by HubSpot list and search
endpoints.

**Campos:**

- `Next` (`*PagingLink`) — tag ``json:"next,omitzero"``: Next holds the cursor and link for the next page, if any.
- `Prev` (`*PrevPagingLink`) — tag ``json:"prev,omitzero"``: Prev holds the cursor and link for the previous page, if any.

#### `type PagingLink` (struct)

```go
type PagingLink struct {
	// After is the opaque cursor passed as the "after" parameter to fetch the
	// next page.
	After string `json:"after"`
	// Link is the optional URL for the next page.
	Link string `json:"link,omitzero"`
}
```

PagingLink represents the next-page cursor returned by HubSpot.

**Campos:**

- `After` (`string`) — tag ``json:"after"``: After is the opaque cursor passed as the "after" parameter to fetch the
- `Link` (`string`) — tag ``json:"link,omitzero"``: Link is the optional URL for the next page.

#### `type PartialBatchError` (struct)

```go
type PartialBatchError struct {
	// StatusCode is the HTTP status code (207).
	StatusCode int
	// Status is the batch status field returned by HubSpot.
	Status string
	// NumErrors is the error count reported by HubSpot.
	NumErrors int
	// Errors holds the individual batch errors returned by HubSpot.
	Errors []BatchError
	// RequestID is the server request or correlation ID, if present.
	RequestID string
}
```

PartialBatchError is returned alongside a populated [BatchResult] when a
HubSpot batch endpoint responds with HTTP 207 Multi-Status. Callers can test
for it with [errors.Is](err, [ErrPartialSuccess]) and inspect both the
returned results and [PartialBatchError.Errors].

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code (207).
- `Status` (`string`): Status is the batch status field returned by HubSpot.
- `NumErrors` (`int`): NumErrors is the error count reported by HubSpot.
- `Errors` (`[]BatchError`): Errors holds the individual batch errors returned by HubSpot.
- `RequestID` (`string`): RequestID is the server request or correlation ID, if present.

**Métodos:**

```go
func (e *PartialBatchError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

```go
func (e *PartialBatchError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target is [ErrPartialSuccess].

#### `type Pipeline` (struct)

```go
type Pipeline struct {
	// ID is the pipeline identifier.
	ID string `json:"id"`
	// Label is the human-readable pipeline name.
	Label string `json:"label"`
	// DisplayOrder controls the pipeline's position in the HubSpot UI.
	DisplayOrder int `json:"displayOrder"`
	// Stages holds the ordered stages belonging to this pipeline.
	Stages []PipelineStage `json:"stages"`
	// CreatedAt is when the pipeline was created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the pipeline was last updated.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the pipeline is archived.
	Archived bool `json:"archived"`
	// ArchivedAt is when the pipeline was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Pipeline represents a HubSpot CRM pipeline (for deals, tickets, or custom
objects).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the pipeline identifier.
- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable pipeline name.
- `DisplayOrder` (`int`) — tag ``json:"displayOrder"``: DisplayOrder controls the pipeline's position in the HubSpot UI.
- `Stages` (`[]PipelineStage`) — tag ``json:"stages"``: Stages holds the ordered stages belonging to this pipeline.
- `CreatedAt` (`time.Time`) — tag ``json:"createdAt,omitzero"``: CreatedAt is when the pipeline was created.
- `UpdatedAt` (`time.Time`) — tag ``json:"updatedAt,omitzero"``: UpdatedAt is when the pipeline was last updated.
- `Archived` (`bool`) — tag ``json:"archived"``: Archived reports whether the pipeline is archived.
- `ArchivedAt` (`*time.Time`) — tag ``json:"archivedAt,omitzero"``: ArchivedAt is when the pipeline was archived, if applicable.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level JSON fields returned by HubSpot.

**Métodos:**

```go
func (p Pipeline) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Pipeline] including any unknown fields in
[Pipeline.Extra].

```go
func (p *Pipeline) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Pipeline] while preserving unknown fields in
[Pipeline.Extra].

#### `type PipelineStage` (struct)

```go
type PipelineStage struct {
	// ID is the stage identifier.
	ID string `json:"id"`
	// Label is the human-readable stage name.
	Label string `json:"label"`
	// DisplayOrder controls the stage's position in the pipeline.
	DisplayOrder int `json:"displayOrder"`
	// Metadata holds stage-specific attributes (such as probability or
	// isClosed).
	Metadata map[string]string `json:"metadata,omitzero"`
	// WritePermissions describes who can move records into this stage.
	WritePermissions string `json:"writePermissions,omitzero"`
	// CreatedAt is when the stage was created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the stage was last updated.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the stage is archived.
	Archived bool `json:"archived"`
	// ArchivedAt is when the stage was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PipelineStage represents a single stage within a HubSpot CRM [Pipeline].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the stage identifier.
- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable stage name.
- `DisplayOrder` (`int`) — tag ``json:"displayOrder"``: DisplayOrder controls the stage's position in the pipeline.
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitzero"``: Metadata holds stage-specific attributes (such as probability or
- `WritePermissions` (`string`) — tag ``json:"writePermissions,omitzero"``: WritePermissions describes who can move records into this stage.
- `CreatedAt` (`time.Time`) — tag ``json:"createdAt,omitzero"``: CreatedAt is when the stage was created.
- `UpdatedAt` (`time.Time`) — tag ``json:"updatedAt,omitzero"``: UpdatedAt is when the stage was last updated.
- `Archived` (`bool`) — tag ``json:"archived"``: Archived reports whether the stage is archived.
- `ArchivedAt` (`*time.Time`) — tag ``json:"archivedAt,omitzero"``: ArchivedAt is when the stage was archived, if applicable.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level JSON fields returned by HubSpot.

**Métodos:**

```go
func (s PipelineStage) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [PipelineStage] including any unknown fields in
[PipelineStage.Extra].

```go
func (s *PipelineStage) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [PipelineStage] while preserving unknown fields in
[PipelineStage.Extra].

#### `type PipelinesService` (struct)

```go
type PipelinesService struct {
	// client is the parent HubSpot API client.
	client *Client
}
```

PipelinesService provides CRM Pipelines and Stages v3 operations.

**Métodos:**

```go
func (s *PipelinesService) Create(ctx context.Context, objectType string, params CreatePipelineParams) (Pipeline, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params CreatePipelineParams`
- **Retornos:** `Pipeline`, `*Response`, `error`

Create creates a new pipeline for objectType. Create never retries
automatically.

```go
func (s *PipelinesService) CreateStage(ctx context.Context, objectType, pipelineID string, params CreateStageParams) (PipelineStage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `pipelineID string`, `params CreateStageParams`
- **Retornos:** `PipelineStage`, `*Response`, `error`

CreateStage appends a new stage to a pipeline. CreateStage never retries
automatically.

```go
func (s *PipelinesService) Delete(ctx context.Context, objectType, pipelineID string, params DeletePipelineParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `pipelineID string`, `params DeletePipelineParams`
- **Retornos:** `*Response`, `error`

Delete deletes a pipeline. Destructive operation: Delete never retries
automatically.

```go
func (s *PipelinesService) DeleteStage(ctx context.Context, objectType, pipelineID, stageID string, params DeleteStageParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `pipelineID string`, `stageID string`, `params DeleteStageParams`
- **Retornos:** `*Response`, `error`

DeleteStage deletes a stage from a pipeline. Destructive operation:
DeleteStage never retries automatically.

```go
func (s *PipelinesService) Get(ctx context.Context, objectType, pipelineID string) (Pipeline, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `pipelineID string`
- **Retornos:** `Pipeline`, `*Response`, `error`

Get retrieves a single pipeline by ID.

```go
func (s *PipelinesService) List(ctx context.Context, objectType string) ([]Pipeline, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`
- **Retornos:** `[]Pipeline`, `*Response`, `error`

List returns all pipelines for objectType (for example, "deals" or
"tickets").

```go
func (s *PipelinesService) ListStages(ctx context.Context, objectType, pipelineID string) ([]PipelineStage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `pipelineID string`
- **Retornos:** `[]PipelineStage`, `*Response`, `error`

ListStages returns all stages of a pipeline.

```go
func (s *PipelinesService) Update(ctx context.Context, objectType, pipelineID string, params UpdatePipelineParams) (Pipeline, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `pipelineID string`, `params UpdatePipelineParams`
- **Retornos:** `Pipeline`, `*Response`, `error`

Update partially updates a pipeline. Update never retries automatically.

```go
func (s *PipelinesService) UpdateStage(ctx context.Context, objectType, pipelineID, stageID string, params UpdateStageParams) (PipelineStage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `pipelineID string`, `stageID string`, `params UpdateStageParams`
- **Retornos:** `PipelineStage`, `*Response`, `error`

UpdateStage partially updates a pipeline stage. UpdateStage never retries
automatically.

#### `type PrevPagingLink` (struct)

```go
type PrevPagingLink struct {
	// Before is the opaque cursor for the previous page.
	Before string `json:"before"`
	// Link is the optional URL for the previous page.
	Link string `json:"link,omitzero"`
}
```

PrevPagingLink represents the previous-page cursor returned by HubSpot.

**Campos:**

- `Before` (`string`) — tag ``json:"before"``: Before is the opaque cursor for the previous page.
- `Link` (`string`) — tag ``json:"link,omitzero"``: Link is the optional URL for the previous page.

#### `type Properties` (named)

```go
type Properties map[string]*string
```

Properties holds HubSpot CRM object properties as returned and accepted by
the API. HubSpot encodes every property value as a JSON string (or null);
typed helper methods parse strings, exact decimals, integers, booleans, and
timestamps without discarding the original raw text.

**Construtores:**

```go
func NewProperties(values map[string]string) Properties
```

- **Parâmetros:** `values map[string]string`
- **Retornos:** `Properties`

NewProperties constructs a [Properties] map from plain string key-value
pairs.

**Métodos:**

```go
func (p Properties) Bool(key string) (bool, bool, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `bool`, `bool`, `error`

Bool parses the property at key as a boolean ("true"/"false", case-
insensitive). Missing, null, or empty values return (false, false, nil).

```go
func (p Properties) Decimal(key string) (Decimal, bool, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `Decimal`, `bool`, `error`

Decimal parses the property at key as an exact [Decimal] without float64.
Missing, null, or empty values return (Decimal{}, false, nil).

```go
func (p Properties) Int64(key string) (int64, bool, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `int64`, `bool`, `error`

Int64 parses the property at key as a base-10 64-bit integer. Missing, null,
or empty values return (0, false, nil).

```go
func (p Properties) Raw(key string) (string, bool)
```

- **Parâmetros:** `key string`
- **Retornos:** `string`, `bool`

Raw returns the raw string value for key and reports whether the key is
present with a non-nil value. An empty string returns ("", true).

```go
func (p Properties) Set(key, value string)
```

- **Parâmetros:** `key string`, `value string`

Set assigns a string value for key.

```go
func (p Properties) SetBool(key string, v bool)
```

- **Parâmetros:** `key string`, `v bool`

SetBool assigns "true" or "false" for key.

```go
func (p Properties) SetDecimal(key string, d Decimal)
```

- **Parâmetros:** `key string`, `d Decimal`

SetDecimal assigns the canonical decimal text of d for key.

```go
func (p Properties) SetNull(key string)
```

- **Parâmetros:** `key string`

SetNull sets key to JSON null, which clears the property on HubSpot updates.

```go
func (p Properties) SetTime(key string, t time.Time)
```

- **Parâmetros:** `key string`, `t time.Time`

SetTime assigns t formatted as RFC 3339 UTC for key.

```go
func (p Properties) String(key string) (string, bool)
```

- **Parâmetros:** `key string`
- **Retornos:** `string`, `bool`

String returns the string value for key and reports whether it is present
and non-empty.

```go
func (p Properties) Time(key string) (time.Time, bool, error)
```

- **Parâmetros:** `key string`
- **Retornos:** `time.Time`, `bool`, `error`

Time parses the property at key as a timestamp. It accepts RFC 3339 /
RFC 3339 Nano strings, YYYY-MM-DD date strings, and Unix millisecond integer
strings (HubSpot's standard encoding for datetime properties). Missing, null,
or empty values return (time.Time{}, false, nil).

#### `type PropertiesService` (struct)

```go
type PropertiesService struct {
	// client is the parent HubSpot API client.
	client *Client
}
```

PropertiesService provides CRM Properties v3 operations.

**Métodos:**

```go
func (s *PropertiesService) Create(ctx context.Context, objectType string, params CreatePropertyParams) (Property, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params CreatePropertyParams`
- **Retornos:** `Property`, `*Response`, `error`

Create creates a new CRM property on objectType. Create never retries
automatically.

```go
func (s *PropertiesService) Delete(ctx context.Context, objectType, propertyName string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `propertyName string`
- **Retornos:** `*Response`, `error`

Delete archives (deletes) a CRM property definition. Destructive operation:
Delete never retries automatically.

```go
func (s *PropertiesService) Get(ctx context.Context, objectType, propertyName string, params PropertyGetParams) (Property, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `propertyName string`, `params PropertyGetParams`
- **Retornos:** `Property`, `*Response`, `error`

Get retrieves a single CRM property definition by internal name.

```go
func (s *PropertiesService) List(ctx context.Context, objectType string, params PropertyListParams) ([]Property, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `params PropertyListParams`
- **Retornos:** `[]Property`, `*Response`, `error`

List returns all property definitions for objectType.

```go
func (s *PropertiesService) Update(ctx context.Context, objectType, propertyName string, params UpdatePropertyParams) (Property, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `objectType string`, `propertyName string`, `params UpdatePropertyParams`
- **Retornos:** `Property`, `*Response`, `error`

Update updates mutable fields on an existing CRM property. Update never
retries automatically.

#### `type Property` (struct)

```go
type Property struct {
	// Name is the internal property name used in API payloads.
	Name string `json:"name"`
	// Label is the human-readable property label shown in HubSpot.
	Label string `json:"label"`
	// Type is the data type ("string", "number", "date", "datetime",
	// "enumeration", "bool", "object_coordinates", "json").
	Type string `json:"type"`
	// FieldType controls how the property is rendered in HubSpot forms/UI.
	FieldType string `json:"fieldType"`
	// Description explains the purpose of the property.
	Description string `json:"description"`
	// GroupName is the property group internal name.
	GroupName string `json:"groupName"`
	// Options holds selectable values for enumeration properties.
	Options []PropertyOption `json:"options"`
	// DisplayOrder controls the property's position in its group.
	DisplayOrder int `json:"displayOrder,omitzero"`
	// Calculated reports whether HubSpot calculates this property automatically.
	Calculated bool `json:"calculated,omitzero"`
	// CalculationFormula holds the formula for calculated properties.
	CalculationFormula string `json:"calculationFormula,omitzero"`
	// ExternalOptions reports whether options are populated externally.
	ExternalOptions bool `json:"externalOptions,omitzero"`
	// HasUniqueValue reports whether values must be unique across records.
	HasUniqueValue bool `json:"hasUniqueValue,omitzero"`
	// Hidden reports whether the property is hidden in the HubSpot UI.
	Hidden bool `json:"hidden,omitzero"`
	// HubSpotDefined reports whether this is a built-in HubSpot property.
	HubSpotDefined bool `json:"hubspotDefined,omitzero"`
	// FormField reports whether the property can be used in forms.
	FormField bool `json:"formField,omitzero"`
	// ShowCurrencySymbol reports whether currency formatting is enabled.
	ShowCurrencySymbol bool `json:"showCurrencySymbol,omitzero"`
	// CurrencyPropertyName names the currency property paired with this field.
	CurrencyPropertyName string `json:"currencyPropertyName,omitzero"`
	// DataSensitivity indicates the HubSpot data sensitivity level.
	DataSensitivity string `json:"dataSensitivity,omitzero"`
	// SensitiveDataCategories lists sensitive data categories for this property.
	SensitiveDataCategories []string `json:"sensitiveDataCategories,omitzero"`
	// DateDisplayHint controls date display formatting.
	DateDisplayHint string `json:"dateDisplayHint,omitzero"`
	// NumberDisplayHint controls numeric display formatting.
	NumberDisplayHint string `json:"numberDisplayHint,omitzero"`
	// TextDisplayHint controls text display formatting.
	TextDisplayHint string `json:"textDisplayHint,omitzero"`
	// ReferencedObjectType identifies the target object type for reference
	// properties.
	ReferencedObjectType string `json:"referencedObjectType,omitzero"`
	// ModificationMetadata describes which parts of the property are read-only
	// or archivable.
	ModificationMetadata *PropertyModificationMetadata `json:"modificationMetadata,omitzero"`
	// CreatedUserID is the HubSpot user ID that created the property.
	CreatedUserID string `json:"createdUserId,omitzero"`
	// UpdatedUserID is the HubSpot user ID that last updated the property.
	UpdatedUserID string `json:"updatedUserId,omitzero"`
	// CreatedAt is when the property was created.
	CreatedAt *time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the property was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the property is archived.
	Archived bool `json:"archived,omitzero"`
	// ArchivedAt is when the property was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Property represents a HubSpot CRM property schema definition for an object
type.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the internal property name used in API payloads.
- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable property label shown in HubSpot.
- `Type` (`string`) — tag ``json:"type"``: Type is the data type ("string", "number", "date", "datetime",
- `FieldType` (`string`) — tag ``json:"fieldType"``: FieldType controls how the property is rendered in HubSpot forms/UI.
- `Description` (`string`) — tag ``json:"description"``: Description explains the purpose of the property.
- `GroupName` (`string`) — tag ``json:"groupName"``: GroupName is the property group internal name.
- `Options` (`[]PropertyOption`) — tag ``json:"options"``: Options holds selectable values for enumeration properties.
- `DisplayOrder` (`int`) — tag ``json:"displayOrder,omitzero"``: DisplayOrder controls the property's position in its group.
- `Calculated` (`bool`) — tag ``json:"calculated,omitzero"``: Calculated reports whether HubSpot calculates this property automatically.
- `CalculationFormula` (`string`) — tag ``json:"calculationFormula,omitzero"``: CalculationFormula holds the formula for calculated properties.
- `ExternalOptions` (`bool`) — tag ``json:"externalOptions,omitzero"``: ExternalOptions reports whether options are populated externally.
- `HasUniqueValue` (`bool`) — tag ``json:"hasUniqueValue,omitzero"``: HasUniqueValue reports whether values must be unique across records.
- `Hidden` (`bool`) — tag ``json:"hidden,omitzero"``: Hidden reports whether the property is hidden in the HubSpot UI.
- `HubSpotDefined` (`bool`) — tag ``json:"hubspotDefined,omitzero"``: HubSpotDefined reports whether this is a built-in HubSpot property.
- `FormField` (`bool`) — tag ``json:"formField,omitzero"``: FormField reports whether the property can be used in forms.
- `ShowCurrencySymbol` (`bool`) — tag ``json:"showCurrencySymbol,omitzero"``: ShowCurrencySymbol reports whether currency formatting is enabled.
- `CurrencyPropertyName` (`string`) — tag ``json:"currencyPropertyName,omitzero"``: CurrencyPropertyName names the currency property paired with this field.
- `DataSensitivity` (`string`) — tag ``json:"dataSensitivity,omitzero"``: DataSensitivity indicates the HubSpot data sensitivity level.
- `SensitiveDataCategories` (`[]string`) — tag ``json:"sensitiveDataCategories,omitzero"``: SensitiveDataCategories lists sensitive data categories for this property.
- `DateDisplayHint` (`string`) — tag ``json:"dateDisplayHint,omitzero"``: DateDisplayHint controls date display formatting.
- `NumberDisplayHint` (`string`) — tag ``json:"numberDisplayHint,omitzero"``: NumberDisplayHint controls numeric display formatting.
- `TextDisplayHint` (`string`) — tag ``json:"textDisplayHint,omitzero"``: TextDisplayHint controls text display formatting.
- `ReferencedObjectType` (`string`) — tag ``json:"referencedObjectType,omitzero"``: ReferencedObjectType identifies the target object type for reference
- `ModificationMetadata` (`*PropertyModificationMetadata`) — tag ``json:"modificationMetadata,omitzero"``: ModificationMetadata describes which parts of the property are read-only
- `CreatedUserID` (`string`) — tag ``json:"createdUserId,omitzero"``: CreatedUserID is the HubSpot user ID that created the property.
- `UpdatedUserID` (`string`) — tag ``json:"updatedUserId,omitzero"``: UpdatedUserID is the HubSpot user ID that last updated the property.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitzero"``: CreatedAt is when the property was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitzero"``: UpdatedAt is when the property was last updated.
- `Archived` (`bool`) — tag ``json:"archived,omitzero"``: Archived reports whether the property is archived.
- `ArchivedAt` (`*time.Time`) — tag ``json:"archivedAt,omitzero"``: ArchivedAt is when the property was archived, if applicable.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level JSON fields returned by HubSpot.

**Métodos:**

```go
func (p Property) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Property] including any unknown fields in
[Property.Extra].

```go
func (p *Property) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Property] while preserving unknown fields in
[Property.Extra].

#### `type PropertyGetParams` (struct)

```go
type PropertyGetParams struct {
	// Archived returns the property even if archived when true.
	Archived bool
	// Properties optionally filters the returned property metadata fields.
	Properties string
	// DataSensitivity optionally filters by data sensitivity level.
	DataSensitivity string
	// Locale optionally selects the locale for translated labels.
	Locale string
}
```

PropertyGetParams configures query parameters for retrieving a single CRM
property definition.

**Campos:**

- `Archived` (`bool`): Archived returns the property even if archived when true.
- `Properties` (`string`): Properties optionally filters the returned property metadata fields.
- `DataSensitivity` (`string`): DataSensitivity optionally filters by data sensitivity level.
- `Locale` (`string`): Locale optionally selects the locale for translated labels.

#### `type PropertyHistoryEntry` (struct)

```go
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
```

PropertyHistoryEntry represents a single historical value of a CRM property.

**Campos:**

- `Value` (`string`) — tag ``json:"value"``: Value is the property value at this point in history.
- `Timestamp` (`time.Time`) — tag ``json:"timestamp,omitzero"``: Timestamp is when the property took this value.
- `SourceType` (`string`) — tag ``json:"sourceType,omitzero"``: SourceType identifies how the change originated (for example, "CRM_UI").
- `SourceID` (`string`) — tag ``json:"sourceId,omitzero"``: SourceID identifies the actor or integration that made the change.
- `SourceLabel` (`string`) — tag ``json:"sourceLabel,omitzero"``: SourceLabel is a human-readable label for the source.
- `UpdatedByUserID` (`int64`) — tag ``json:"updatedByUserId,omitzero"``: UpdatedByUserID is the HubSpot user ID responsible for the change.

#### `type PropertyListParams` (struct)

```go
type PropertyListParams struct {
	// Archived returns only archived properties when true.
	Archived bool
	// Properties optionally filters the returned property metadata fields.
	Properties string
	// DataSensitivity optionally filters by data sensitivity level.
	DataSensitivity string
	// Locale optionally selects the locale for translated labels.
	Locale string
}
```

PropertyListParams configures query parameters for listing CRM properties.

**Campos:**

- `Archived` (`bool`): Archived returns only archived properties when true.
- `Properties` (`string`): Properties optionally filters the returned property metadata fields.
- `DataSensitivity` (`string`): DataSensitivity optionally filters by data sensitivity level.
- `Locale` (`string`): Locale optionally selects the locale for translated labels.

#### `type PropertyModificationMetadata` (struct)

```go
type PropertyModificationMetadata struct {
	// Archivable reports whether the property can be archived.
	Archivable bool `json:"archivable"`
	// ReadOnlyDefinition reports whether the property definition is read-only.
	ReadOnlyDefinition bool `json:"readOnlyDefinition"`
	// ReadOnlyOptions reports whether enumeration options are read-only.
	ReadOnlyOptions bool `json:"readOnlyOptions,omitzero"`
	// ReadOnlyValue reports whether record values for this property are
	// read-only.
	ReadOnlyValue bool `json:"readOnlyValue"`
}
```

PropertyModificationMetadata describes mutability constraints on a
[Property].

**Campos:**

- `Archivable` (`bool`) — tag ``json:"archivable"``: Archivable reports whether the property can be archived.
- `ReadOnlyDefinition` (`bool`) — tag ``json:"readOnlyDefinition"``: ReadOnlyDefinition reports whether the property definition is read-only.
- `ReadOnlyOptions` (`bool`) — tag ``json:"readOnlyOptions,omitzero"``: ReadOnlyOptions reports whether enumeration options are read-only.
- `ReadOnlyValue` (`bool`) — tag ``json:"readOnlyValue"``: ReadOnlyValue reports whether record values for this property are

#### `type PropertyOption` (struct)

```go
type PropertyOption struct {
	// Label is the display label shown in HubSpot.
	Label string `json:"label"`
	// Value is the internal option value stored on CRM records.
	Value string `json:"value"`
	// Description optionally describes this option.
	Description string `json:"description,omitzero"`
	// DisplayOrder controls the option's position in dropdowns.
	DisplayOrder int `json:"displayOrder,omitzero"`
	// Hidden hides this option from new selections when true.
	Hidden bool `json:"hidden"`
}
```

PropertyOption represents one selectable choice on an enumeration [Property].

**Campos:**

- `Label` (`string`) — tag ``json:"label"``: Label is the display label shown in HubSpot.
- `Value` (`string`) — tag ``json:"value"``: Value is the internal option value stored on CRM records.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description optionally describes this option.
- `DisplayOrder` (`int`) — tag ``json:"displayOrder,omitzero"``: DisplayOrder controls the option's position in dropdowns.
- `Hidden` (`bool`) — tag ``json:"hidden"``: Hidden hides this option from new selections when true.

#### `type RateLimit` (struct)

```go
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window.
	Limit int
	// Remaining is the number of requests left in the current window.
	Remaining int
	// Reset is the duration until the current rate limit window resets.
	Reset time.Duration
	// Present reports whether at least one valid rate limit header was included
	// in the response.
	Present bool
}
```

RateLimit holds quota metadata parsed from RateLimit-*, X-RateLimit-*, and
X-HubSpot-RateLimit-* HTTP response headers.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of requests permitted in the current window.
- `Remaining` (`int`): Remaining is the number of requests left in the current window.
- `Reset` (`time.Duration`): Reset is the duration until the current rate limit window resets.
- `Present` (`bool`): Present reports whether at least one valid rate limit header was included

#### `type RefreshTokenConfig` (struct)

```go
type RefreshTokenConfig struct {
	// TokenURL is the HubSpot OAuth 2.0 token endpoint URL. Defaults to
	// https://api.hubapi.com/oauth/v1/token when empty.
	TokenURL string
	// ClientID is the HubSpot OAuth app client identifier.
	ClientID string
	// ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
	ClientSecret Secret
	// RefreshToken is the initial OAuth refresh token wrapped in [Secret].
	// Optional when Store already holds a refresh token.
	RefreshToken Secret
	// InitialToken optionally seeds the cache with an existing access token.
	InitialToken Token
	// Store optionally persists refreshed tokens across processes or restarts.
	Store TokenStore
	// HTTPClient is an optional HTTP client used for token requests. It is
	// copied before use and never mutated.
	HTTPClient *http.Client
	// Timeout is the maximum duration for each token endpoint request. Defaults
	// to 30 seconds when zero.
	Timeout time.Duration
	// ExpirySkew is how early before expiry a cached token is refreshed.
	// Defaults to 30 seconds when zero.
	ExpirySkew time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB when
	// zero.
	MaxResponseBytes int64
	// Now returns the current time. Defaults to [time.Now] when nil.
	Now func() time.Time
}
```

RefreshTokenConfig configures an OAuth 2.0 refresh-token [TokenSource]
created by [NewRefreshTokenSource].

**Campos:**

- `TokenURL` (`string`): TokenURL is the HubSpot OAuth 2.0 token endpoint URL. Defaults to
- `ClientID` (`string`): ClientID is the HubSpot OAuth app client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
- `RefreshToken` (`Secret`): RefreshToken is the initial OAuth refresh token wrapped in [Secret].
- `InitialToken` (`Token`): InitialToken optionally seeds the cache with an existing access token.
- `Store` (`TokenStore`): Store optionally persists refreshed tokens across processes or restarts.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client used for token requests. It is
- `Timeout` (`time.Duration`): Timeout is the maximum duration for each token endpoint request. Defaults
- `ExpirySkew` (`time.Duration`): ExpirySkew is how early before expiry a cached token is refreshed.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB when
- `Now` (`func() time.Time`): Now returns the current time. Defaults to [time.Now] when nil.

#### `type RefreshTokenInfo` (struct)

```go
type RefreshTokenInfo struct {
	// Token is the inspected refresh token wrapped in [Secret].
	Token Secret `json:"token"`
	// TokenType is the token type (typically "refresh").
	TokenType string `json:"token_type"`
	// ClientID is the OAuth app client ID.
	ClientID string `json:"client_id"`
	// User is the authorizing user's email address, if present.
	User string `json:"user,omitzero"`
	// UserID is the authorizing HubSpot user ID.
	UserID int64 `json:"user_id"`
	// HubDomain is the HubSpot account domain.
	HubDomain string `json:"hub_domain,omitzero"`
	// HubID is the HubSpot portal ID.
	HubID int64 `json:"hub_id"`
	// Scopes lists the granted OAuth scopes.
	Scopes []string `json:"scopes"`
}
```

RefreshTokenInfo represents the metadata returned by GET
/oauth/v1/refresh-tokens/{token}.

**Campos:**

- `Token` (`Secret`) — tag ``json:"token"``: Token is the inspected refresh token wrapped in [Secret].
- `TokenType` (`string`) — tag ``json:"token_type"``: TokenType is the token type (typically "refresh").
- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID is the OAuth app client ID.
- `User` (`string`) — tag ``json:"user,omitzero"``: User is the authorizing user's email address, if present.
- `UserID` (`int64`) — tag ``json:"user_id"``: UserID is the authorizing HubSpot user ID.
- `HubDomain` (`string`) — tag ``json:"hub_domain,omitzero"``: HubDomain is the HubSpot account domain.
- `HubID` (`int64`) — tag ``json:"hub_id"``: HubID is the HubSpot portal ID.
- `Scopes` (`[]string`) — tag ``json:"scopes"``: Scopes lists the granted OAuth scopes.

#### `type RefreshTokenParams` (struct)

```go
type RefreshTokenParams struct {
	// ClientID is the HubSpot OAuth app client identifier.
	ClientID string
	// ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
	ClientSecret Secret
	// RefreshToken is the refresh token wrapped in [Secret].
	RefreshToken Secret
	// Scope optionally restricts requested scopes.
	Scope string
}
```

RefreshTokenParams carries the parameters for refreshing an OAuth 2.0 access
token via POST /oauth/v1/token.

**Campos:**

- `ClientID` (`string`): ClientID is the HubSpot OAuth app client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
- `RefreshToken` (`Secret`): RefreshToken is the refresh token wrapped in [Secret].
- `Scope` (`string`): Scope optionally restricts requested scopes.

#### `type Response` (struct)

```go
type Response struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Header is a copy of the HTTP response headers.
	Header http.Header
	// RequestID is the request or correlation identifier returned by the server,
	// if present.
	RequestID string
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
}
```

Response holds metadata returned by an HTTP call to the HubSpot API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Header` (`http.Header`): Header is a copy of the HTTP response headers.
- `RequestID` (`string`): RequestID is the request or correlation identifier returned by the server,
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

RetryPolicy configures automatic retries for transient failures.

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

#### `type SearchFilter` (struct)

```go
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
```

SearchFilter defines a single property condition inside a [SearchFilterGroup].

**Campos:**

- `PropertyName` (`string`) — tag ``json:"propertyName"``: PropertyName is the CRM property to filter on.
- `Operator` (`string`) — tag ``json:"operator"``: Operator is the HubSpot comparison operator (for example, "EQ", "NEQ",
- `Value` (`string`) — tag ``json:"value,omitzero"``: Value is the comparison value for single-value operators.
- `HighValue` (`string`) — tag ``json:"highValue,omitzero"``: HighValue is the upper bound for the BETWEEN operator.
- `Values` (`[]string`) — tag ``json:"values,omitzero"``: Values is the list of values for IN and NOT_IN operators.

#### `type SearchFilterGroup` (struct)

```go
type SearchFilterGroup struct {
	// Filters holds the AND-combined filters in this group.
	Filters []SearchFilter `json:"filters"`
}
```

SearchFilterGroup combines [SearchFilter] conditions with logical AND.
Multiple groups in [SearchObjectsParams.FilterGroups] are combined with
logical OR.

**Campos:**

- `Filters` (`[]SearchFilter`) — tag ``json:"filters"``: Filters holds the AND-combined filters in this group.

**Métodos:**

```go
func (g SearchFilterGroup) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [SearchFilterGroup] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type SearchObjectsParams` (struct)

```go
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
```

SearchObjectsParams configures a HubSpot CRM Search request.

**Campos:**

- `FilterGroups` (`[]SearchFilterGroup`) — tag ``json:"filterGroups"``: FilterGroups holds OR-combined filter groups.
- `Sorts` (`[]string`) — tag ``json:"sorts"``: Sorts lists property sort expressions (for example, "createdate" or
- `Query` (`string`) — tag ``json:"query,omitzero"``: Query is an optional full-text search query string.
- `Properties` (`[]string`) — tag ``json:"properties"``: Properties lists the property names to return on each matching object.
- `Limit` (`int`) — tag ``json:"limit,omitzero"``: Limit is the maximum number of results per page (up to 100).
- `After` (`string`) — tag ``json:"after,omitzero"``: After is the paging cursor from a previous [SearchObjectsResult].

**Métodos:**

```go
func (p SearchObjectsParams) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [SearchObjectsParams] ensuring required array fields
marshal as [] instead of null without mutating the caller's value.

#### `type SearchObjectsResult` (struct)

```go
type SearchObjectsResult struct {
	// Total is the total number of matching CRM objects reported by HubSpot.
	Total int64 `json:"total"`
	// Results contains the matching objects on this page.
	Results []Object `json:"results"`
	// Paging holds cursor links for the next or previous page.
	Paging *Paging `json:"paging,omitzero"`
}
```

SearchObjectsResult holds a single page returned by the HubSpot CRM Search
API along with the total match count.

**Campos:**

- `Total` (`int64`) — tag ``json:"total"``: Total is the total number of matching CRM objects reported by HubSpot.
- `Results` (`[]Object`) — tag ``json:"results"``: Results contains the matching objects on this page.
- `Paging` (`*Paging`) — tag ``json:"paging,omitzero"``: Paging holds cursor links for the next or previous page.

**Métodos:**

```go
func (r SearchObjectsResult) NextCursor() string
```

- **Retornos:** `string`

NextCursor returns the next-page "after" cursor, or empty when no further
pages exist.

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
underlying value. The zero value is an empty secret; struct fields holding
optional secrets should use json:"...,omitzero" so zero values are omitted
instead of marshaled as "[REDACTED]". Two secrets with the same content are
not equal under ==; compare revealed values in constant time.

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

#### `type SignedAccessToken` (struct)

```go
type SignedAccessToken struct {
	// AppID is the HubSpot app ID.
	AppID int64 `json:"appId"`
	// AppInstallID is the unique app installation identifier.
	AppInstallID string `json:"appInstallId"`
	// Audience is the token audience.
	Audience string `json:"audience"`
	// ExpiresAt is the Unix millisecond expiration timestamp.
	ExpiresAt int64 `json:"expiresAt"`
	// HubID is the HubSpot portal ID.
	HubID int64 `json:"hubId"`
	// Hublet identifies the HubSpot regional hublet.
	Hublet string `json:"hublet"`
	// InstallingUserID is the user ID that installed the app.
	InstallingUserID int64 `json:"installingUserId"`
	// IsPrivateDistribution reports whether the app is privately distributed.
	IsPrivateDistribution bool `json:"isPrivateDistribution"`
	// IsServiceAccount reports whether the token belongs to a service account.
	IsServiceAccount bool `json:"isServiceAccount"`
	// IsUserLevel reports whether the token is user-level.
	IsUserLevel bool `json:"isUserLevel"`
	// NewSignature is the rotated token signature wrapped in [Secret].
	NewSignature Secret `json:"newSignature"`
	// Signature is the token signature wrapped in [Secret].
	Signature Secret `json:"signature"`
	// Scopes is the comma-separated scope string.
	Scopes string `json:"scopes"`
	// ScopeToScopeGroupPks maps scope group primary keys.
	ScopeToScopeGroupPks string `json:"scopeToScopeGroupPks"`
	// TrialScopes lists trial scopes.
	TrialScopes string `json:"trialScopes"`
	// TrialScopeToScopeGroupPks maps trial scope group primary keys.
	TrialScopeToScopeGroupPks string `json:"trialScopeToScopeGroupPks"`
	// UserID is the HubSpot user ID.
	UserID int64 `json:"userId"`
}
```

SignedAccessToken represents the signed access token metadata embedded in
[AccessTokenInfo].

**Campos:**

- `AppID` (`int64`) — tag ``json:"appId"``: AppID is the HubSpot app ID.
- `AppInstallID` (`string`) — tag ``json:"appInstallId"``: AppInstallID is the unique app installation identifier.
- `Audience` (`string`) — tag ``json:"audience"``: Audience is the token audience.
- `ExpiresAt` (`int64`) — tag ``json:"expiresAt"``: ExpiresAt is the Unix millisecond expiration timestamp.
- `HubID` (`int64`) — tag ``json:"hubId"``: HubID is the HubSpot portal ID.
- `Hublet` (`string`) — tag ``json:"hublet"``: Hublet identifies the HubSpot regional hublet.
- `InstallingUserID` (`int64`) — tag ``json:"installingUserId"``: InstallingUserID is the user ID that installed the app.
- `IsPrivateDistribution` (`bool`) — tag ``json:"isPrivateDistribution"``: IsPrivateDistribution reports whether the app is privately distributed.
- `IsServiceAccount` (`bool`) — tag ``json:"isServiceAccount"``: IsServiceAccount reports whether the token belongs to a service account.
- `IsUserLevel` (`bool`) — tag ``json:"isUserLevel"``: IsUserLevel reports whether the token is user-level.
- `NewSignature` (`Secret`) — tag ``json:"newSignature"``: NewSignature is the rotated token signature wrapped in [Secret].
- `Signature` (`Secret`) — tag ``json:"signature"``: Signature is the token signature wrapped in [Secret].
- `Scopes` (`string`) — tag ``json:"scopes"``: Scopes is the comma-separated scope string.
- `ScopeToScopeGroupPks` (`string`) — tag ``json:"scopeToScopeGroupPks"``: ScopeToScopeGroupPks maps scope group primary keys.
- `TrialScopes` (`string`) — tag ``json:"trialScopes"``: TrialScopes lists trial scopes.
- `TrialScopeToScopeGroupPks` (`string`) — tag ``json:"trialScopeToScopeGroupPks"``: TrialScopeToScopeGroupPks maps trial scope group primary keys.
- `UserID` (`int64`) — tag ``json:"userId"``: UserID is the HubSpot user ID.

#### `type SignedURL` (struct)

```go
type SignedURL struct {
	// URL is the temporary pre-signed download URL wrapped in [Secret].
	URL Secret `json:"url"`
	// ExpiresAt is when the signed URL expires.
	ExpiresAt time.Time `json:"expiresAt,omitzero"`
	// Name is the file name.
	Name string `json:"name"`
	// Extension is the file extension.
	Extension string `json:"extension"`
	// Type is the HubSpot file type.
	Type string `json:"type"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
	// Height is the image height in pixels, if applicable.
	Height int `json:"height,omitzero"`
	// Width is the image width in pixels, if applicable.
	Width int `json:"width,omitzero"`
}
```

SignedURL represents a temporary pre-signed download URL returned by HubSpot
Files v3. The signed URL itself is wrapped in [Secret] so it never leaks in
logs, errors, or formatted output.

**Campos:**

- `URL` (`Secret`) — tag ``json:"url"``: URL is the temporary pre-signed download URL wrapped in [Secret].
- `ExpiresAt` (`time.Time`) — tag ``json:"expiresAt,omitzero"``: ExpiresAt is when the signed URL expires.
- `Name` (`string`) — tag ``json:"name"``: Name is the file name.
- `Extension` (`string`) — tag ``json:"extension"``: Extension is the file extension.
- `Type` (`string`) — tag ``json:"type"``: Type is the HubSpot file type.
- `Size` (`int64`) — tag ``json:"size"``: Size is the file size in bytes.
- `Height` (`int`) — tag ``json:"height,omitzero"``: Height is the image height in pixels, if applicable.
- `Width` (`int`) — tag ``json:"width,omitzero"``: Width is the image width in pixels, if applicable.

#### `type SignedURLParams` (struct)

```go
type SignedURLParams struct {
	// Size optionally selects an image resize preset ("thumb", "medium",
	// "high", "preview").
	Size string
	// ExpirationSeconds sets how long the signed URL remains valid in seconds.
	ExpirationSeconds int64
	// Upscale allows image upscaling when true.
	Upscale *bool
}
```

SignedURLParams configures query parameters for generating a temporary
signed download URL for a private HubSpot file.

**Campos:**

- `Size` (`string`): Size optionally selects an image resize preset ("thumb", "medium",
- `ExpirationSeconds` (`int64`): ExpirationSeconds sets how long the signed URL remains valid in seconds.
- `Upscale` (`*bool`): Upscale allows image upscaling when true.

#### `type Token` (struct)

```go
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret `json:"access_token,omitzero"`
	// RefreshToken is the refresh token value wrapped in [Secret].
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// TokenType is the token type returned by HubSpot (typically "bearer").
	TokenType string `json:"token_type,omitzero"`
	// Expiry is the instant after which AccessToken should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time `json:"expiry,omitzero"`
}
```

Token represents a HubSpot OAuth 2.0 access token, optional refresh token,
and expiration timestamp.

Because [Secret] marshals to "[REDACTED]" in JSON, custom [TokenStore]
implementations must serialize tok.AccessToken.Reveal() and
tok.RefreshToken.Reveal() into an encrypted backing store and reconstruct
them with [NewSecret] on load.

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken is the bearer token value wrapped in [Secret].
- `RefreshToken` (`Secret`) — tag ``json:"refresh_token,omitzero"``: RefreshToken is the refresh token value wrapped in [Secret].
- `TokenType` (`string`) — tag ``json:"token_type,omitzero"``: TokenType is the token type returned by HubSpot (typically "bearer").
- `Expiry` (`time.Time`) — tag ``json:"expiry,omitzero"``: Expiry is the instant after which AccessToken should no longer be used. A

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
func NewRefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error)
```

- **Parâmetros:** `cfg RefreshTokenConfig`
- **Retornos:** `TokenSource`, `error`

NewRefreshTokenSource returns a concurrent-safe [TokenSource] that refreshes
HubSpot OAuth 2.0 access tokens using grant_type=refresh_token. Only one
refresh runs at a time; concurrent callers wait while respecting their own
contexts, and canceling one caller does not abort the refresh for others.

#### `type TokenStore` (interface)

```go
type TokenStore interface {
	// Load retrieves the currently stored [Token]. Returning a zero [Token]
	// with a nil error signals that no token has been stored yet.
	Load(ctx context.Context) (Token, error)
	// Save persists tok after a successful refresh.
	Save(ctx context.Context, tok Token) error
}
```

TokenStore persists and loads OAuth 2.0 [Token] values across refreshes or
processes. Implementations must never serialize [Token] directly with
json.Marshal because [Secret] marshals to "[REDACTED]"; instead, extract raw
strings with [Secret.Reveal], store them encrypted, and rebuild them with
[NewSecret].

**Métodos da interface:**

- `Load` (`func(ctx context.Context) (Token, error)`): Load retrieves the currently stored [Token]. Returning a zero [Token]
- `Save` (`func(ctx context.Context, tok Token) error`): Save persists tok after a successful refresh.

#### `type UpdateFileParams` (struct)

```go
type UpdateFileParams struct {
	// Name optionally renames the file.
	Name *string `json:"name,omitzero"`
	// ParentFolderID optionally moves the file to another folder by ID.
	ParentFolderID *string `json:"parentFolderId,omitzero"`
	// ParentFolderPath optionally moves the file to another folder by path.
	ParentFolderPath *string `json:"parentFolderPath,omitzero"`
	// Access optionally changes the file's access level.
	Access *string `json:"access,omitzero"`
	// IsUsableInContent optionally toggles CMS/email usability.
	IsUsableInContent *bool `json:"isUsableInContent,omitzero"`
	// ExpiresAt optionally sets a new ISO-8601 expiration timestamp.
	ExpiresAt *string `json:"expiresAt,omitzero"`
	// ClearExpires clears any existing expiration timestamp when true.
	ClearExpires *bool `json:"clearExpires,omitzero"`
}
```

UpdateFileParams carries the mutable metadata fields for PATCH
/files/v3/files/{fileId}.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitzero"``: Name optionally renames the file.
- `ParentFolderID` (`*string`) — tag ``json:"parentFolderId,omitzero"``: ParentFolderID optionally moves the file to another folder by ID.
- `ParentFolderPath` (`*string`) — tag ``json:"parentFolderPath,omitzero"``: ParentFolderPath optionally moves the file to another folder by path.
- `Access` (`*string`) — tag ``json:"access,omitzero"``: Access optionally changes the file's access level.
- `IsUsableInContent` (`*bool`) — tag ``json:"isUsableInContent,omitzero"``: IsUsableInContent optionally toggles CMS/email usability.
- `ExpiresAt` (`*string`) — tag ``json:"expiresAt,omitzero"``: ExpiresAt optionally sets a new ISO-8601 expiration timestamp.
- `ClearExpires` (`*bool`) — tag ``json:"clearExpires,omitzero"``: ClearExpires clears any existing expiration timestamp when true.

#### `type UpdateObjectParams` (struct)

```go
type UpdateObjectParams struct {
	// Properties holds the property values to update.
	Properties Properties `json:"properties"`
	// IDProperty optionally identifies the record by a unique property (such as
	// "email") passed as the idProperty query parameter instead of the numeric
	// object ID.
	IDProperty string `json:"-"`
}
```

UpdateObjectParams carries the payload and optional lookup property for
updating a CRM object.

**Campos:**

- `Properties` (`Properties`) — tag ``json:"properties"``: Properties holds the property values to update.
- `IDProperty` (`string`) — tag ``json:"-"``: IDProperty optionally identifies the record by a unique property (such as

#### `type UpdatePipelineParams` (struct)

```go
type UpdatePipelineParams struct {
	// Label optionally renames the pipeline.
	Label *string `json:"label,omitzero"`
	// DisplayOrder optionally changes the pipeline's UI ordering.
	DisplayOrder *int `json:"displayOrder,omitzero"`
	// Archived optionally archives or unarchives the pipeline.
	Archived *bool `json:"archived,omitzero"`
	// ValidateReferencesBeforeDelete instructs HubSpot to check references
	// before applying destructive updates (query parameter).
	ValidateReferencesBeforeDelete bool `json:"-"`
	// ValidateDealStageUsagesBeforeDelete instructs HubSpot to check deal stage
	// usages before deleting stages (query parameter).
	ValidateDealStageUsagesBeforeDelete bool `json:"-"`
}
```

UpdatePipelineParams carries the fields and validation flags for updating a
CRM pipeline.

**Campos:**

- `Label` (`*string`) — tag ``json:"label,omitzero"``: Label optionally renames the pipeline.
- `DisplayOrder` (`*int`) — tag ``json:"displayOrder,omitzero"``: DisplayOrder optionally changes the pipeline's UI ordering.
- `Archived` (`*bool`) — tag ``json:"archived,omitzero"``: Archived optionally archives or unarchives the pipeline.
- `ValidateReferencesBeforeDelete` (`bool`) — tag ``json:"-"``: ValidateReferencesBeforeDelete instructs HubSpot to check references
- `ValidateDealStageUsagesBeforeDelete` (`bool`) — tag ``json:"-"``: ValidateDealStageUsagesBeforeDelete instructs HubSpot to check deal stage

#### `type UpdatePropertyParams` (struct)

```go
type UpdatePropertyParams struct {
	// Label optionally updates the human-readable label.
	Label *string `json:"label,omitzero"`
	// Type optionally specifies the property type.
	Type *string `json:"type,omitzero"`
	// FieldType optionally updates the UI input widget type.
	FieldType *string `json:"fieldType,omitzero"`
	// GroupName optionally moves the property to another group.
	GroupName *string `json:"groupName,omitzero"`
	// Description optionally updates the property description.
	Description *string `json:"description,omitzero"`
	// DisplayOrder optionally changes the UI display order.
	DisplayOrder *int `json:"displayOrder,omitzero"`
	// Options optionally replaces the enumeration choices.
	Options []PropertyOption `json:"options,omitzero"`
	// Hidden optionally toggles UI visibility.
	Hidden *bool `json:"hidden,omitzero"`
	// FormField optionally toggles form availability.
	FormField *bool `json:"formField,omitzero"`
	// CalculationFormula optionally updates the calculation formula.
	CalculationFormula *string `json:"calculationFormula,omitzero"`
	// CurrencyPropertyName optionally updates the paired currency property.
	CurrencyPropertyName *string `json:"currencyPropertyName,omitzero"`
	// NumberDisplayHint optionally updates numeric display formatting.
	NumberDisplayHint *string `json:"numberDisplayHint,omitzero"`
	// TextDisplayHint optionally updates text display formatting.
	TextDisplayHint *string `json:"textDisplayHint,omitzero"`
	// ShowCurrencySymbol optionally toggles currency symbol display.
	ShowCurrencySymbol *bool `json:"showCurrencySymbol,omitzero"`
}
```

UpdatePropertyParams carries the mutable fields for updating an existing CRM
property.

**Campos:**

- `Label` (`*string`) — tag ``json:"label,omitzero"``: Label optionally updates the human-readable label.
- `Type` (`*string`) — tag ``json:"type,omitzero"``: Type optionally specifies the property type.
- `FieldType` (`*string`) — tag ``json:"fieldType,omitzero"``: FieldType optionally updates the UI input widget type.
- `GroupName` (`*string`) — tag ``json:"groupName,omitzero"``: GroupName optionally moves the property to another group.
- `Description` (`*string`) — tag ``json:"description,omitzero"``: Description optionally updates the property description.
- `DisplayOrder` (`*int`) — tag ``json:"displayOrder,omitzero"``: DisplayOrder optionally changes the UI display order.
- `Options` (`[]PropertyOption`) — tag ``json:"options,omitzero"``: Options optionally replaces the enumeration choices.
- `Hidden` (`*bool`) — tag ``json:"hidden,omitzero"``: Hidden optionally toggles UI visibility.
- `FormField` (`*bool`) — tag ``json:"formField,omitzero"``: FormField optionally toggles form availability.
- `CalculationFormula` (`*string`) — tag ``json:"calculationFormula,omitzero"``: CalculationFormula optionally updates the calculation formula.
- `CurrencyPropertyName` (`*string`) — tag ``json:"currencyPropertyName,omitzero"``: CurrencyPropertyName optionally updates the paired currency property.
- `NumberDisplayHint` (`*string`) — tag ``json:"numberDisplayHint,omitzero"``: NumberDisplayHint optionally updates numeric display formatting.
- `TextDisplayHint` (`*string`) — tag ``json:"textDisplayHint,omitzero"``: TextDisplayHint optionally updates text display formatting.
- `ShowCurrencySymbol` (`*bool`) — tag ``json:"showCurrencySymbol,omitzero"``: ShowCurrencySymbol optionally toggles currency symbol display.

#### `type UpdateStageParams` (struct)

```go
type UpdateStageParams struct {
	// Label optionally renames the stage.
	Label *string `json:"label,omitzero"`
	// DisplayOrder optionally changes the stage's position.
	DisplayOrder *int `json:"displayOrder,omitzero"`
	// Archived optionally archives or unarchives the stage.
	Archived *bool `json:"archived,omitzero"`
	// Metadata optionally updates the stage metadata map.
	Metadata map[string]string `json:"metadata,omitzero"`
}
```

UpdateStageParams carries the fields for updating a pipeline stage.

**Campos:**

- `Label` (`*string`) — tag ``json:"label,omitzero"``: Label optionally renames the stage.
- `DisplayOrder` (`*int`) — tag ``json:"displayOrder,omitzero"``: DisplayOrder optionally changes the stage's position.
- `Archived` (`*bool`) — tag ``json:"archived,omitzero"``: Archived optionally archives or unarchives the stage.
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitzero"``: Metadata optionally updates the stage metadata map.

#### `type UpdateWebhookSettingsParams` (struct)

```go
type UpdateWebhookSettingsParams struct {
	// TargetURL is the public HTTPS endpoint that receives webhook events.
	TargetURL string `json:"targetUrl"`
	// Throttling configures the maximum concurrent requests.
	Throttling WebhookThrottling `json:"throttling"`
}
```

UpdateWebhookSettingsParams carries the payload for configuring a HubSpot
app's webhook target URL and throttling limits.

**Campos:**

- `TargetURL` (`string`) — tag ``json:"targetUrl"``: TargetURL is the public HTTPS endpoint that receives webhook events.
- `Throttling` (`WebhookThrottling`) — tag ``json:"throttling"``: Throttling configures the maximum concurrent requests.

#### `type UpdateWebhookSubscriptionParams` (struct)

```go
type UpdateWebhookSubscriptionParams struct {
	// Active enables or pauses the subscription.
	Active *bool `json:"active,omitzero"`
	// Enabled is HubSpot's alias for toggling subscription state.
	Enabled *bool `json:"enabled,omitzero"`
}
```

UpdateWebhookSubscriptionParams carries the fields for enabling or pausing a
webhook subscription.

**Campos:**

- `Active` (`*bool`) — tag ``json:"active,omitzero"``: Active enables or pauses the subscription.
- `Enabled` (`*bool`) — tag ``json:"enabled,omitzero"``: Enabled is HubSpot's alias for toggling subscription state.

#### `type UploadFileParams` (struct)

```go
type UploadFileParams struct {
	// Reader streams the raw file contents without buffering the entire file in
	// memory. Required.
	Reader io.Reader
	// FileName is the file name sent in the multipart form and HubSpot's
	// fileName field. Must not be empty or contain ASCII control characters.
	FileName string
	// ContentType is the optional MIME media type for the file part (validated
	// with mime.ParseMediaType). Defaults to "application/octet-stream".
	ContentType string
	// FolderID places the uploaded file in the specified folder ID. Mutually
	// exclusive with FolderPath.
	FolderID string
	// FolderPath places the uploaded file at the specified folder path. Mutually
	// exclusive with FolderID.
	FolderPath string
	// CharsetHunch optionally hints the character encoding for text files.
	CharsetHunch string
	// Options holds HubSpot's file visibility and duplicate handling settings.
	Options FileUploadOptions
	// IdleTimeout overrides the per-chunk inactivity timeout while streaming
	// the upload body. Defaults to the client's configured timeout.
	IdleTimeout time.Duration
}
```

UploadFileParams configures a streaming multipart upload to POST
/files/v3/files. FolderID and FolderPath are mutually exclusive; providing
both returns a validation error before any request is sent.

The SDK does not close Reader. If ctx is canceled while Reader is blocked,
Upload returns promptly; callers must not reuse Reader after cancellation.

**Campos:**

- `Reader` (`io.Reader`): Reader streams the raw file contents without buffering the entire file in
- `FileName` (`string`): FileName is the file name sent in the multipart form and HubSpot's
- `ContentType` (`string`): ContentType is the optional MIME media type for the file part (validated
- `FolderID` (`string`): FolderID places the uploaded file in the specified folder ID. Mutually
- `FolderPath` (`string`): FolderPath places the uploaded file at the specified folder path. Mutually
- `CharsetHunch` (`string`): CharsetHunch optionally hints the character encoding for text files.
- `Options` (`FileUploadOptions`): Options holds HubSpot's file visibility and duplicate handling settings.
- `IdleTimeout` (`time.Duration`): IdleTimeout overrides the per-chunk inactivity timeout while streaming

#### `type WebhookEvent` (struct)

```go
type WebhookEvent struct {
	// EventID is the unique numeric event identifier.
	EventID int64 `json:"eventId"`
	// SubscriptionID is the webhook subscription identifier.
	SubscriptionID int64 `json:"subscriptionId"`
	// PortalID is the HubSpot account (portal) identifier.
	PortalID int64 `json:"portalId"`
	// AppID is the HubSpot app identifier, if present.
	AppID int64 `json:"appId,omitzero"`
	// OccurredAt is the Unix millisecond timestamp when the event occurred.
	OccurredAt int64 `json:"occurredAt"`
	// SubscriptionType is the event type (for example, "contact.propertyChange").
	SubscriptionType string `json:"subscriptionType"`
	// AttemptNumber is the 0-based delivery attempt counter.
	AttemptNumber int `json:"attemptNumber"`
	// ObjectID is the CRM object identifier associated with the event.
	ObjectID int64 `json:"objectId,omitzero"`
	// PropertyName is the changed property name for propertyChange events.
	PropertyName string `json:"propertyName,omitzero"`
	// PropertyValue is the new property value for propertyChange events.
	PropertyValue string `json:"propertyValue,omitzero"`
	// ChangeSource identifies the source that triggered the change.
	ChangeSource string `json:"changeSource,omitzero"`
	// ChangeFlag carries additional change metadata, if present.
	ChangeFlag string `json:"changeFlag,omitzero"`
	// SourceID identifies the specific source record or user, if present.
	SourceID string `json:"sourceId,omitzero"`
	// Extra preserves any additional fields sent by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookEvent represents a single event element inside the JSON array
delivered by HubSpot webhooks.

**Campos:**

- `EventID` (`int64`) — tag ``json:"eventId"``: EventID is the unique numeric event identifier.
- `SubscriptionID` (`int64`) — tag ``json:"subscriptionId"``: SubscriptionID is the webhook subscription identifier.
- `PortalID` (`int64`) — tag ``json:"portalId"``: PortalID is the HubSpot account (portal) identifier.
- `AppID` (`int64`) — tag ``json:"appId,omitzero"``: AppID is the HubSpot app identifier, if present.
- `OccurredAt` (`int64`) — tag ``json:"occurredAt"``: OccurredAt is the Unix millisecond timestamp when the event occurred.
- `SubscriptionType` (`string`) — tag ``json:"subscriptionType"``: SubscriptionType is the event type (for example, "contact.propertyChange").
- `AttemptNumber` (`int`) — tag ``json:"attemptNumber"``: AttemptNumber is the 0-based delivery attempt counter.
- `ObjectID` (`int64`) — tag ``json:"objectId,omitzero"``: ObjectID is the CRM object identifier associated with the event.
- `PropertyName` (`string`) — tag ``json:"propertyName,omitzero"``: PropertyName is the changed property name for propertyChange events.
- `PropertyValue` (`string`) — tag ``json:"propertyValue,omitzero"``: PropertyValue is the new property value for propertyChange events.
- `ChangeSource` (`string`) — tag ``json:"changeSource,omitzero"``: ChangeSource identifies the source that triggered the change.
- `ChangeFlag` (`string`) — tag ``json:"changeFlag,omitzero"``: ChangeFlag carries additional change metadata, if present.
- `SourceID` (`string`) — tag ``json:"sourceId,omitzero"``: SourceID identifies the specific source record or user, if present.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional fields sent by HubSpot.

**Construtores:**

```go
func ParseWebhookEvents(
	method string,
	requestURI string,
	payload []byte,
	header http.Header,
	clientSecret Secret,
	opts ...WebhookOption,
) ([]WebhookEvent, error)
```

- **Parâmetros:** `method string`, `requestURI string`, `payload []byte`, `header http.Header`, `clientSecret Secret`, `opts ...WebhookOption`
- **Retornos:** `[]WebhookEvent`, `error`

ParseWebhookEvents verifies the HubSpot v3 webhook signature with
[VerifyWebhookSignatureV3] and decodes the JSON array of [WebhookEvent]
items delivered in payload.

**Métodos:**

```go
func (e WebhookEvent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [WebhookEvent] including any unknown fields in
[WebhookEvent.Extra].

```go
func (e *WebhookEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookEvent] while preserving unknown fields in
[WebhookEvent.Extra].

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures [VerifyWebhookSignatureV3],
[VerifyWebhookSignatureV2], and [ParseWebhookEvents].

**Construtores:**

```go
func WithWebhookClock(now func() time.Time) WebhookOption
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `WebhookOption`

WithWebhookClock injects a clock function used to validate webhook
timestamps.

```go
func WithWebhookRequestURL(rawURL string) WebhookOption
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `WebhookOption`

WithWebhookRequestURL overrides the full public request URI used in
signature verification. Use this when your application runs behind a reverse
proxy or load balancer where the incoming [*http.Request] URL differs from
the public HTTPS URL configured in HubSpot.

```go
func WithWebhookTolerance(d time.Duration) WebhookOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `WebhookOption`

WithWebhookTolerance overrides the default 5-minute replay tolerance. A
non-positive duration keeps [DefaultWebhookTolerance], so an unset
configuration value never disables replay protection.

#### `type WebhookSettings` (struct)

```go
type WebhookSettings struct {
	// TargetURL is the HTTPS endpoint that receives HubSpot webhook deliveries.
	TargetURL string `json:"targetUrl"`
	// Throttling holds concurrency limits for webhook deliveries.
	Throttling WebhookThrottling `json:"throttling"`
	// CreatedAt is when the webhook settings were created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the webhook settings were last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookSettings represents the global webhook delivery settings for a
HubSpot app.

**Campos:**

- `TargetURL` (`string`) — tag ``json:"targetUrl"``: TargetURL is the HTTPS endpoint that receives HubSpot webhook deliveries.
- `Throttling` (`WebhookThrottling`) — tag ``json:"throttling"``: Throttling holds concurrency limits for webhook deliveries.
- `CreatedAt` (`time.Time`) — tag ``json:"createdAt,omitzero"``: CreatedAt is when the webhook settings were created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitzero"``: UpdatedAt is when the webhook settings were last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level JSON fields returned by HubSpot.

**Métodos:**

```go
func (w WebhookSettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WebhookSettings] including any unknown fields in
[WebhookSettings.Extra].

```go
func (w *WebhookSettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [WebhookSettings] while preserving unknown fields in
[WebhookSettings.Extra].

#### `type WebhookSubscription` (struct)

```go
type WebhookSubscription struct {
	// ID is the numeric string subscription identifier.
	ID string `json:"id"`
	// EventType is the subscribed HubSpot event type (for example,
	// "contact.propertyChange").
	EventType string `json:"eventType"`
	// EventTypeName is the optional custom event type name.
	EventTypeName string `json:"eventTypeName,omitzero"`
	// ObjectTypeID identifies the CRM object type for custom object events.
	ObjectTypeID string `json:"objectTypeId,omitzero"`
	// PropertyName is the watched property name for propertyChange events.
	PropertyName string `json:"propertyName,omitzero"`
	// Active reports whether the subscription is currently enabled.
	Active bool `json:"active"`
	// CreatedAt is when the subscription was created.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the subscription was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookSubscription represents an individual event subscription configured
on a HubSpot app.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the numeric string subscription identifier.
- `EventType` (`string`) — tag ``json:"eventType"``: EventType is the subscribed HubSpot event type (for example,
- `EventTypeName` (`string`) — tag ``json:"eventTypeName,omitzero"``: EventTypeName is the optional custom event type name.
- `ObjectTypeID` (`string`) — tag ``json:"objectTypeId,omitzero"``: ObjectTypeID identifies the CRM object type for custom object events.
- `PropertyName` (`string`) — tag ``json:"propertyName,omitzero"``: PropertyName is the watched property name for propertyChange events.
- `Active` (`bool`) — tag ``json:"active"``: Active reports whether the subscription is currently enabled.
- `CreatedAt` (`time.Time`) — tag ``json:"createdAt,omitzero"``: CreatedAt is when the subscription was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitzero"``: UpdatedAt is when the subscription was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level JSON fields returned by HubSpot.

**Métodos:**

```go
func (w WebhookSubscription) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [WebhookSubscription] including any unknown fields in
[WebhookSubscription.Extra].

```go
func (w *WebhookSubscription) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookSubscription] while preserving unknown
fields in [WebhookSubscription.Extra].

#### `type WebhookThrottling` (struct)

```go
type WebhookThrottling struct {
	// MaxConcurrentRequests caps concurrent webhook HTTP requests sent by
	// HubSpot to the target URL.
	MaxConcurrentRequests int `json:"maxConcurrentRequests"`
}
```

WebhookThrottling configures the maximum concurrent webhook deliveries for a
HubSpot app.

**Campos:**

- `MaxConcurrentRequests` (`int`) — tag ``json:"maxConcurrentRequests"``: MaxConcurrentRequests caps concurrent webhook HTTP requests sent by

#### `type WebhooksService` (struct)

```go
type WebhooksService struct {
	// client is the parent HubSpot API client.
	client *Client
}
```

WebhooksService provides HubSpot Webhooks v3 settings and subscription
management operations.

**Métodos:**

```go
func (s *WebhooksService) CreateSubscription(ctx context.Context, appID string, params CreateWebhookSubscriptionParams) (WebhookSubscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `appID string`, `params CreateWebhookSubscriptionParams`
- **Retornos:** `WebhookSubscription`, `*Response`, `error`

CreateSubscription creates a new webhook subscription on appID.
CreateSubscription never retries automatically.

```go
func (s *WebhooksService) DeleteSubscription(ctx context.Context, appID, subscriptionID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `appID string`, `subscriptionID string`
- **Retornos:** `*Response`, `error`

DeleteSubscription permanently deletes a webhook subscription on appID.
Destructive operation: DeleteSubscription never retries automatically.

```go
func (s *WebhooksService) GetSettings(ctx context.Context, appID string) (WebhookSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `appID string`
- **Retornos:** `WebhookSettings`, `*Response`, `error`

GetSettings retrieves the webhook target URL and throttling settings for
appID.

```go
func (s *WebhooksService) ListSubscriptions(ctx context.Context, appID string) ([]WebhookSubscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `appID string`
- **Retornos:** `[]WebhookSubscription`, `*Response`, `error`

ListSubscriptions returns all webhook subscriptions configured on appID.

```go
func (s *WebhooksService) UpdateSettings(ctx context.Context, appID string, params UpdateWebhookSettingsParams) (WebhookSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `appID string`, `params UpdateWebhookSettingsParams`
- **Retornos:** `WebhookSettings`, `*Response`, `error`

UpdateSettings updates the webhook target URL and throttling settings for
appID. UpdateSettings never retries automatically.

```go
func (s *WebhooksService) UpdateSubscription(ctx context.Context, appID, subscriptionID string, params UpdateWebhookSubscriptionParams) (WebhookSubscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `appID string`, `subscriptionID string`, `params UpdateWebhookSubscriptionParams`
- **Retornos:** `WebhookSubscription`, `*Response`, `error`

UpdateSubscription enables or pauses a webhook subscription on appID.
UpdateSubscription never retries automatically.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/hubspot/examples/basic"
```

Command basic demonstrates creating, reading, updating, and archiving a
HubSpot contact using the hubspot-sdk-go client.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/hubspot/examples/oauth2"
```

Command oauth2 demonstrates configuring hubspot-sdk-go with an OAuth 2.0
refresh-token TokenSource.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/hubspot/examples/webhook"
```

Command webhook demonstrates an HTTP handler that verifies HubSpot
X-HubSpot-Signature-v3 webhooks and parses the event batch.

## Pacote `hubspottest`

```go
import "github.com/promovaweb/go-sdk/connectors/hubspot/hubspottest"
```

Package hubspottest provides a local, in-memory fake HubSpot API server and
webhook signature helpers for testing applications that use
github.com/promovaweb/go-sdk/connectors/hubspot without calling the live HubSpot API.

### Funções

```go
func SignWebhookV2(method, requestURI string, payload []byte, secret hubspot.Secret) http.Header
```

- **Parâmetros:** `method string`, `requestURI string`, `payload []byte`, `secret hubspot.Secret`
- **Retornos:** `http.Header`

SignWebhookV2 computes HubSpot's legacy X-HubSpot-Signature (v2) header for
method, requestURI, payload, and secret.

```go
func SignWebhookV3(method, requestURI string, payload []byte, secret hubspot.Secret, ts time.Time) http.Header
```

- **Parâmetros:** `method string`, `requestURI string`, `payload []byte`, `secret hubspot.Secret`, `ts time.Time`
- **Retornos:** `http.Header`

SignWebhookV3 computes HubSpot's X-HubSpot-Signature-v3 and
X-HubSpot-Request-Timestamp headers for method, requestURI, payload, secret,
and timestamp ts. If ts is zero, [time.Now] is used.

```go
func WriteHubSpotError(w http.ResponseWriter, status int, category, message string, items ...hubspot.ErrorItem)
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `category string`, `message string`, `items ...hubspot.ErrorItem`

WriteHubSpotError writes a HubSpot-formatted JSON error response.

```go
func WriteRateLimitHeaders(w http.ResponseWriter, limit, remaining int, reset time.Duration)
```

- **Parâmetros:** `w http.ResponseWriter`, `limit int`, `remaining int`, `reset time.Duration`

WriteRateLimitHeaders writes RateLimit-Limit, RateLimit-Remaining, and
RateLimit-Reset (in whole seconds) headers to w.

### Tipos

#### `type Option` (named)

```go
type Option func(*serverConfig)
```

Option configures a fake [Server] created by [NewServer].

**Construtores:**

```go
func WithAccessToken(token hubspot.Secret) Option
```

- **Parâmetros:** `token hubspot.Secret`
- **Retornos:** `Option`

WithAccessToken configures [Server] to require "Authorization: Bearer <tok>"
on built-in API routes and configures [Server.Client] with the same token.

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used by [Server] for record timestamps.

```go
func WithRateLimit(limit, remaining int, reset time.Duration) Option
```

- **Parâmetros:** `limit int`, `remaining int`, `reset time.Duration`
- **Retornos:** `Option`

WithRateLimit configures [Server] to attach RateLimit-Limit,
RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.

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
	// accessToken is the optional Bearer token required on built-in API routes.
	accessToken hubspot.Secret
	// now supplies timestamps for in-memory mutations.
	now func() time.Time
	// rateLimit, when Present, is written as RateLimit-* headers on built-in responses.
	rateLimit hubspot.RateLimit
	// reqSeq generates unique correlation IDs for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, requests, objects, and nextID.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// objects maps objectType -> objectID -> Object.
	objects map[string]map[string]hubspot.Object
	// nextID is the monotonic counter used to assign generated IDs.
	nextID int
}
```

Server is an in-memory strict fake HubSpot API server backed by
[httptest.Server]. It validates paths, HTTP methods, Content-Type headers,
and HubSpot-specific constraints (such as rejecting folderId + folderPath
together and enforcing the 100-item page limit). All methods are safe for
concurrent use.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...Option) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...Option`
- **Retornos:** `*Server`

NewServer starts a local fake HubSpot API [Server] and registers
[Server.Close] with t.Cleanup.

**Métodos:**

```go
func (s *Server) AddObject(objectType string, obj hubspot.Object)
```

- **Parâmetros:** `objectType string`, `obj hubspot.Object`

AddObject inserts or replaces obj under objectType in the in-memory store.

```go
func (s *Server) Client(opts ...hubspot.Option) *hubspot.Client
```

- **Parâmetros:** `opts ...hubspot.Option`
- **Retornos:** `*hubspot.Client`

Client constructs a [*hubspot.Client] pointed at this [Server] with retries
disabled by default. Additional opts are applied after the server defaults
and may override them.

```go
func (s *Server) Close()
```

Close shuts down the underlying [httptest.Server]. It is safe to call
multiple times.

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
Registered handlers take precedence over the built-in fake API routes.

```go
func (s *Server) Object(objectType, id string) (hubspot.Object, bool)
```

- **Parâmetros:** `objectType string`, `id string`
- **Retornos:** `hubspot.Object`, `bool`

Object looks up an object by objectType and id in the in-memory store.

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
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server (for example,
"http://127.0.0.1:12345").

