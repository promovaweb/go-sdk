# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/mautic`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 6 pacote(s), 195 tipo(s), 48 função(ões), 533 método(s), 19 constante(s), 13 variável(is)

## Pacote `mautic`

```go
import "github.com/promovaweb/go-sdk/connectors/mautic"
```

Package mautic provides a Go client for the Mautic REST API v1
(compatible with Mautic 5, 6, and 7).

# Client Construction

Mautic is self-hosted, so a base URL is always required via [WithBaseURL] or
the MAUTIC_BASE_URL environment variable. Subpaths (for example,
"https://example.com/mautic") are preserved, and a trailing "/api" segment
is normalized automatically. Plain HTTP is rejected unless the host is
loopback or [WithAllowInsecureHTTP] is explicitly enabled.

	client, err := mautic.NewClient(
		mautic.WithBaseURL("https://mautic.example.com"),
		mautic.WithAuth(mautic.BasicAuth("api-user", mautic.NewSecret(password))),
	)
	if err != nil {
		return err
	}

A [Client] is safe for concurrent use by multiple goroutines. Never mutate
options after constructing the client.

# Authentication

Use [BasicAuth], [BearerAuth], or [TokenAuth] with [ClientCredentials] or
[RefreshTokenSource]. Credentials are wrapped in [Secret] so they are never
leaked in errors, logs, JSON, or formatted output, and credentials are never
sent in URL query strings or forwarded across redirects.

# Errors and Side-Effect Safety

Non-2xx responses return [*APIError], which parses Mautic v1 plural errors,
OAuth 2.0 errors, and legacy singular or RFC 7807 payloads. Write requests
(POST, PUT, PATCH, DELETE) and [SMSesService.SendToContact] (which uses GET
with a side effect) never retry automatically, never follow redirects, and
return [*AcceptedWriteError] (matching [ErrAcceptedWriteResponse]) if a 2xx
response body cannot be read or decoded.

### Constantes

- `CookieBlockedTracking` = `"Blocked-Tracking"`: CookieBlockedTracking is a short-lived cookie set by Mautic redirects when
- `CookieContactID` = `"mtc_id"`: CookieContactID is the numeric Mautic contact ID cookie.
- `CookieDeviceID` = `"mautic_device_id"`: CookieDeviceID is the primary 23-character Mautic device tracking cookie.
- `CookieLegacySessionID` = `"mautic_session_id"`: CookieLegacySessionID is the legacy session cookie read by Mautic when
- `CookieRefererID` = `"mautic_referer_id"`: CookieRefererID stores the last recorded page hit ID for sequential hits.
- `DefaultMaxWebhookBytes` (`int64`) = `1 << 20`: DefaultMaxWebhookBytes is the default maximum webhook body size (1 MiB)
- `DefaultWebhookHeader` = `"Webhook-Signature"`: DefaultWebhookHeader is the HTTP header carrying the Mautic webhook
- `FieldObjectCompany` = `"company"`: FieldObjectCompany selects custom fields belonging to companies.
- `FieldObjectContact` = `"contact"`: FieldObjectContact selects custom fields belonging to contacts.
- `FileDirAssets` = `"assets"`: FileDirAssets targets Mautic's assets directory.
- `FileDirImages` = `"images"`: FileDirImages targets Mautic's media/images directory.
- `OrderAsc` = `"asc"`: OrderAsc sorts list results in ascending order.
- `OrderDesc` = `"desc"`: OrderDesc sorts list results in descending order.
- `PointOperatorDivide` = `"divide"`: PointOperatorDivide divides a contact's point group score.
- `PointOperatorMinus` = `"minus"`: PointOperatorMinus subtracts points from a contact or point group.
- `PointOperatorPlus` = `"plus"`: PointOperatorPlus adds points to a contact or point group.
- `PointOperatorSet` = `"set"`: PointOperatorSet sets a contact's point group score to an exact value.
- `PointOperatorTimes` = `"times"`: PointOperatorTimes multiplies a contact's point group score.
- `Version` = `"0.3.2"`: Version is the semantic version of the mautic Go SDK.

### Variáveis e Erros

- `ErrAcceptedWriteResponse`: ErrAcceptedWriteResponse matches [*AcceptedWriteError], returned when the
- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidSignature`: ErrInvalidSignature is returned by [VerifyWebhook], [ParseWebhook], and
- `ErrMissingBaseURL`: ErrMissingBaseURL is returned by [NewClient] and [NewClientFromEnv] when no
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrTrackingRedirectBlocked`: ErrTrackingRedirectBlocked is returned by [Tracker] methods when the Mautic
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.

### Funções

```go
func AuthorizationCodeURL(cfg AuthorizationCodeConfig, state string) (string, error)
```

- **Parâmetros:** `cfg AuthorizationCodeConfig`, `state string`
- **Retornos:** `string`, `error`

AuthorizationCodeURL builds the Mautic OAuth 2.0 authorization URL. A
non-empty CSRF state value is required.

```go
func EncodeTrackingData(fields map[string]string) (string, error)
```

- **Parâmetros:** `fields map[string]string`
- **Retornos:** `string`, `error`

EncodeTrackingData encodes flat string key/value pairs in Mautic's legacy "d"
parameter format verified in ClickthroughHelper::encodeArrayForUrl()
(PHP serialize() followed by standard Base64). Keys are sorted so output is
deterministic. When placing the result in a URL query string, standard query
escaping (such as url.Values.Encode) applies the outer URL encoding.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhook validates the Mautic base64-encoded HMAC-SHA256 signature in
Webhook-Signature using constant-time comparison and enforces the configured
payload byte limit.

Because Mautic does not include a signed timestamp header, VerifyWebhook
cannot reject replayed deliveries on its own; receivers should implement
replay protection at the application layer.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body, if
	// any.
	Code string
	// Message is the human-readable error message parsed from the response body,
	// if any.
	Message string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers,
	// if present.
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

APIError represents an HTTP error response returned by the Mautic API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code parsed from the response body, if
- `Message` (`string`): Message is the human-readable error message parsed from the response body,
- `Errors` (`[]ErrorItem`): Errors holds individual error items parsed from a multi-error response
- `RequestID` (`string`): RequestID is the server-assigned request identifier from response headers,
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

HasCode reports whether code matches [APIError.Code] or the [ErrorItem.Code]
of any entry in [APIError.Errors]. It returns false when e is nil or code is
empty.

```go
func (e *APIError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches the sentinel error corresponding to
[APIError.StatusCode] (or the numeric body error code on HTTP 2xx embedded
error payloads).

#### `type AcceptedWriteError` (struct)

```go
type AcceptedWriteError struct {
	// StatusCode is the 2xx HTTP status code returned by the server.
	StatusCode int
	// RequestID is the server-assigned request identifier, if present.
	RequestID string
	// Err is the underlying read, size-limit, or decode error.
	Err error
}
```

AcceptedWriteError is returned when the server accepted a write request
(POST, PUT, PATCH, DELETE) or a side-effect GET (such as
[SMSesService.SendToContact]) with a 2xx status code, but the response body
was empty, truncated, exceeded the byte limit, or failed JSON decoding.
Callers should inspect the returned [*Response] and verify state on the
server before retrying.

**Campos:**

- `StatusCode` (`int`): StatusCode is the 2xx HTTP status code returned by the server.
- `RequestID` (`string`): RequestID is the server-assigned request identifier, if present.
- `Err` (`error`): Err is the underlying read, size-limit, or decode error.

**Métodos:**

```go
func (e *AcceptedWriteError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

```go
func (e *AcceptedWriteError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target is [ErrAcceptedWriteResponse].

```go
func (e *AcceptedWriteError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying read or decode error.

#### `type ActivityEvent` (struct)

```go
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
```

ActivityEvent represents a single event in a contact's activity history.

**Campos:**

- `Event` (`string`) — tag ``json:"event"``: Event is the event type identifier.
- `EventID` (`string`) — tag ``json:"eventId"``: EventID is the unique event instance identifier.
- `EventType` (`string`) — tag ``json:"eventType"``: EventType is the human-readable event category.
- `EventLabel` (`string`) — tag ``json:"eventLabel"``: EventLabel is the display label for the event.
- `Timestamp` (`Timestamp`) — tag ``json:"timestamp"``: Timestamp is when the activity occurred.
- `ContactID` (`FlexInt`) — tag ``json:"contactId"``: ContactID is the associated contact ID.
- `Details` (`json.RawMessage`) — tag ``json:"details"``: Details holds raw event-specific metadata.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (a *ActivityEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type ActivityResponse` (struct)

```go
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
```

ActivityResponse holds the response from contact activity endpoints.

**Campos:**

- `Events` (`ListMap[ActivityEvent]`) — tag ``json:"events"``: Events is the list of activity events.
- `Total` (`FlexInt`) — tag ``json:"total"``: Total is the total number of matching events.
- `Types` (`json.RawMessage`) — tag ``json:"types"``: Types maps available event type keys to labels.
- `Filters` (`json.RawMessage`) — tag ``json:"filters"``: Filters echoes the applied query filters.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (a *ActivityResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type Asset` (struct)

```go
type Asset struct {
	// ID is the asset identifier.
	ID FlexInt `json:"id"`
	// Title is the asset title.
	Title string `json:"title"`
	// Alias is the URL alias.
	Alias string `json:"alias"`
	// Description is the asset description.
	Description string `json:"description"`
	// StorageLocation is "local" or "remote".
	StorageLocation string `json:"storageLocation"`
	// Path is the local file path.
	Path string `json:"path"`
	// RemotePath is the remote file URL.
	RemotePath string `json:"remotePath"`
	// OriginalFileName is the uploaded filename.
	OriginalFileName string `json:"originalFileName"`
	// MIME is the asset MIME type.
	MIME string `json:"mime"`
	// Size is the file size in bytes.
	Size FlexInt `json:"size"`
	// DownloadCount is the total download count.
	DownloadCount FlexInt `json:"downloadCount"`
	// UniqueDownloadCount is the unique download count.
	UniqueDownloadCount FlexInt `json:"uniqueDownloadCount"`
	// DownloadURL is the public tracked download URL.
	DownloadURL string `json:"downloadUrl"`
	// IsPublished indicates whether the asset is published.
	IsPublished bool `json:"isPublished"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the asset was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the asset was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Asset represents a Mautic trackable downloadable asset.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the asset identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the asset title.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the URL alias.
- `Description` (`string`) — tag ``json:"description"``: Description is the asset description.
- `StorageLocation` (`string`) — tag ``json:"storageLocation"``: StorageLocation is "local" or "remote".
- `Path` (`string`) — tag ``json:"path"``: Path is the local file path.
- `RemotePath` (`string`) — tag ``json:"remotePath"``: RemotePath is the remote file URL.
- `OriginalFileName` (`string`) — tag ``json:"originalFileName"``: OriginalFileName is the uploaded filename.
- `MIME` (`string`) — tag ``json:"mime"``: MIME is the asset MIME type.
- `Size` (`FlexInt`) — tag ``json:"size"``: Size is the file size in bytes.
- `DownloadCount` (`FlexInt`) — tag ``json:"downloadCount"``: DownloadCount is the total download count.
- `UniqueDownloadCount` (`FlexInt`) — tag ``json:"uniqueDownloadCount"``: UniqueDownloadCount is the unique download count.
- `DownloadURL` (`string`) — tag ``json:"downloadUrl"``: DownloadURL is the public tracked download URL.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the asset is published.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the asset category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the asset was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the asset was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (a *Asset) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type AssetInput` (struct)

```go
type AssetInput struct {
	// ID is used in batch edit payloads to identify the target asset.
	ID *int `json:"id,omitempty"`
	// Title sets the asset title.
	Title *string `json:"title,omitempty"`
	// Alias sets the asset alias.
	Alias *string `json:"alias,omitempty"`
	// Description sets the asset description.
	Description *string `json:"description,omitempty"`
	// StorageLocation sets "local" or "remote".
	StorageLocation *string `json:"storageLocation,omitempty"`
	// File sets the filename previously uploaded to the assets directory.
	File *string `json:"file,omitempty"`
	// RemotePath sets the remote file URL.
	RemotePath *string `json:"remotePath,omitempty"`
	// IsPublished sets whether the asset is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

AssetInput holds fields for creating, updating, or replacing an [Asset].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target asset.
- `Title` (`*string`) — tag ``json:"title,omitempty"``: Title sets the asset title.
- `Alias` (`*string`) — tag ``json:"alias,omitempty"``: Alias sets the asset alias.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the asset description.
- `StorageLocation` (`*string`) — tag ``json:"storageLocation,omitempty"``: StorageLocation sets "local" or "remote".
- `File` (`*string`) — tag ``json:"file,omitempty"``: File sets the filename previously uploaded to the assets directory.
- `RemotePath` (`*string`) — tag ``json:"remotePath,omitempty"``: RemotePath sets the remote file URL.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the asset is published.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type AssetsService` (struct)

```go
type AssetsService struct {
	// crud implements the 10 standard asset routes.
	crud entityCRUD[Asset, AssetInput]
}
```

AssetsService provides access to Mautic asset endpoints.

**Métodos:**

```go
func (s *AssetsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Asset, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Asset, error]`

All returns an iterator over all assets matching opts.

```go
func (s *AssetsService) BatchCreate(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []AssetInput`
- **Retornos:** `BatchResult[Asset]`, `*Response`, `error`

BatchCreate creates multiple assets in one request.

```go
func (s *AssetsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Asset], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Asset]`, `*Response`, `error`

BatchDelete permanently deletes all assets listed in ids. Never retried automatically.

```go
func (s *AssetsService) BatchReplace(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []AssetInput`
- **Retornos:** `BatchResult[Asset]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple assets.

```go
func (s *AssetsService) BatchUpdate(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []AssetInput`
- **Retornos:** `BatchResult[Asset]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple assets.

```go
func (s *AssetsService) Create(ctx context.Context, in AssetInput) (Asset, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AssetInput`
- **Retornos:** `Asset`, `*Response`, `error`

Create creates a new asset.

```go
func (s *AssetsService) Delete(ctx context.Context, id int) (Asset, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Asset`, `*Response`, `error`

Delete permanently deletes asset id. Never retried automatically.

```go
func (s *AssetsService) Get(ctx context.Context, id int) (Asset, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Asset`, `*Response`, `error`

Get retrieves a single asset by ID.

```go
func (s *AssetsService) List(ctx context.Context, opts ListOptions) (Page[Asset], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Asset]`, `*Response`, `error`

List returns a single page of assets matching opts.

```go
func (s *AssetsService) Replace(ctx context.Context, id int, in AssetInput) (Asset, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in AssetInput`
- **Retornos:** `Asset`, `*Response`, `error`

Replace performs a full PUT replacement of asset id.

```go
func (s *AssetsService) Update(ctx context.Context, id int, in AssetInput) (Asset, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in AssetInput`
- **Retornos:** `Asset`, `*Response`, `error`

Update applies a partial PATCH update to asset id.

#### `type Authenticator` (interface)

```go
type Authenticator interface {
	// Authenticate mutates req to attach authentication material.
	Authenticate(ctx context.Context, req *http.Request) error
}
```

Authenticator applies authentication credentials to an outgoing HTTP request.
Implementations must be safe for concurrent use if shared by a [Client].
Credentials must always be attached via HTTP headers and never via URL query
parameters.

**Métodos da interface:**

- `Authenticate` (`func(ctx context.Context, req *http.Request) error`): Authenticate mutates req to attach authentication material.

**Construtores:**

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
on each request attempt and attaches it in the Authorization header. When
the API responds with HTTP 401 Unauthorized, [Client] discards any cached
access token held by source so the next request fetches a fresh token.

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

#### `type AuthorizationCodeConfig` (struct)

```go
type AuthorizationCodeConfig struct {
	// AuthorizeURL is the Mautic authorize endpoint URL (for example,
	// "https://mautic.example.com/oauth/v2/authorize").
	AuthorizeURL string
	// TokenURL is the Mautic token endpoint URL (for example,
	// "https://mautic.example.com/oauth/v2/token").
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// RedirectURI is the registered callback URL.
	RedirectURI string
	// Scopes is an optional list of scopes.
	Scopes []string
	// AuthInHeader sends client credentials in the Authorization header instead
	// of the form body when exchanging the code.
	AuthInHeader bool
	// AllowInsecureHTTP allows plain HTTP endpoint URLs on non-loopback hosts.
	AllowInsecureHTTP bool
	// HTTPClient is an optional HTTP client used for token exchange.
	HTTPClient *http.Client
	// Timeout bounds the token exchange HTTP request. Defaults to 30 seconds.
	Timeout time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// Now returns the current time. Defaults to [time.Now].
	Now func() time.Time
}
```

AuthorizationCodeConfig configures the OAuth 2.0 authorization code flow
helpers [AuthorizationCodeURL] and [ExchangeAuthorizationCode].

**Campos:**

- `AuthorizeURL` (`string`): AuthorizeURL is the Mautic authorize endpoint URL (for example,
- `TokenURL` (`string`): TokenURL is the Mautic token endpoint URL (for example,
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
- `RedirectURI` (`string`): RedirectURI is the registered callback URL.
- `Scopes` (`[]string`): Scopes is an optional list of scopes.
- `AuthInHeader` (`bool`): AuthInHeader sends client credentials in the Authorization header instead
- `AllowInsecureHTTP` (`bool`): AllowInsecureHTTP allows plain HTTP endpoint URLs on non-loopback hosts.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client used for token exchange.
- `Timeout` (`time.Duration`): Timeout bounds the token exchange HTTP request. Defaults to 30 seconds.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
- `Now` (`func() time.Time`): Now returns the current time. Defaults to [time.Now].

#### `type BatchItemError` (struct)

```go
type BatchItemError struct {
	// Index is the zero-based item index in the batch request.
	Index int
	// StatusCode is the HTTP status code reported for this item, if present.
	StatusCode int
	// Error is the parsed [*APIError] for this item.
	Error *APIError
}
```

BatchItemError describes a single failed item inside a Mautic batch response.

**Campos:**

- `Index` (`int`): Index is the zero-based item index in the batch request.
- `StatusCode` (`int`): StatusCode is the HTTP status code reported for this item, if present.
- `Error` (`*APIError`): Error is the parsed [*APIError] for this item.

#### `type BatchResult` (struct)

```go
type BatchResult[T any] struct {
	// Items contains the entities returned by the batch operation.
	Items []T
	// StatusCodes contains the per-item HTTP status codes returned by Mautic.
	StatusCodes []int
	// Errors contains any per-item failures reported in the batch payload.
	Errors []BatchItemError
}
```

BatchResult holds the full per-item outcome of a Mautic batch operation
(create, update, replace, or delete), preserving both succeeded items and
partial failures.

**Campos:**

- `Items` (`[]T`): Items contains the entities returned by the batch operation.
- `StatusCodes` (`[]int`): StatusCodes contains the per-item HTTP status codes returned by Mautic.
- `Errors` (`[]BatchItemError`): Errors contains any per-item failures reported in the batch payload.

**Métodos:**

```go
func (r BatchResult[T]) HasErrors() bool
```

- **Retornos:** `bool`

HasErrors reports whether any item in the batch failed.

#### `type Campaign` (struct)

```go
type Campaign struct {
	// ID is the campaign identifier.
	ID FlexInt `json:"id"`
	// Name is the campaign name.
	Name string `json:"name"`
	// Description is the campaign description.
	Description string `json:"description"`
	// IsPublished indicates whether the campaign is published.
	IsPublished bool `json:"isPublished"`
	// PublishUp is the scheduled start timestamp.
	PublishUp Timestamp `json:"publishUp"`
	// PublishDown is the scheduled end timestamp.
	PublishDown Timestamp `json:"publishDown"`
	// AllowRestart indicates whether contacts can re-enter the campaign.
	AllowRestart bool `json:"allowRestart"`
	// Events is the list of events belonging to the campaign.
	Events ListMap[CampaignEvent] `json:"events"`
	// Forms holds source forms attached to the campaign.
	Forms ListMap[FormSummary] `json:"forms"`
	// Lists holds source segments attached to the campaign.
	Lists ListMap[SegmentSummary] `json:"lists"`
	// Category holds the campaign category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the campaign was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the campaign was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Campaign represents a Mautic marketing automation campaign.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the campaign identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the campaign name.
- `Description` (`string`) — tag ``json:"description"``: Description is the campaign description.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the campaign is published.
- `PublishUp` (`Timestamp`) — tag ``json:"publishUp"``: PublishUp is the scheduled start timestamp.
- `PublishDown` (`Timestamp`) — tag ``json:"publishDown"``: PublishDown is the scheduled end timestamp.
- `AllowRestart` (`bool`) — tag ``json:"allowRestart"``: AllowRestart indicates whether contacts can re-enter the campaign.
- `Events` (`ListMap[CampaignEvent]`) — tag ``json:"events"``: Events is the list of events belonging to the campaign.
- `Forms` (`ListMap[FormSummary]`) — tag ``json:"forms"``: Forms holds source forms attached to the campaign.
- `Lists` (`ListMap[SegmentSummary]`) — tag ``json:"lists"``: Lists holds source segments attached to the campaign.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the campaign category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the campaign was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the campaign was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (c *Campaign) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type CampaignEvent` (struct)

```go
type CampaignEvent struct {
	// ID is the event identifier.
	ID FlexInt `json:"id"`
	// Name is the event name.
	Name string `json:"name"`
	// Description is the event description.
	Description string `json:"description"`
	// Type is the Mautic event type key (for example, "email.send").
	Type string `json:"type"`
	// EventType is the event category ("action", "decision", or "condition").
	EventType string `json:"eventType"`
	// Order is the event execution order.
	Order FlexInt `json:"order"`
	// TriggerMode is the trigger timing mode ("immediate", "interval", "date").
	TriggerMode string `json:"triggerMode"`
	// TriggerDate is the scheduled trigger timestamp when TriggerMode is "date".
	TriggerDate Timestamp `json:"triggerDate"`
	// TriggerInterval is the numeric delay interval.
	TriggerInterval FlexInt `json:"triggerInterval"`
	// TriggerIntervalUnit is the delay unit ("i", "h", "d", "m", "y").
	TriggerIntervalUnit string `json:"triggerIntervalUnit"`
	// Properties holds raw event-type-specific configuration.
	Properties json.RawMessage `json:"properties"`
	// Channel is the associated channel name, if any.
	Channel string `json:"channel"`
	// ChannelID is the associated channel entity ID, if any.
	ChannelID FlexInt `json:"channelId"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CampaignEvent represents a Mautic campaign event node or event log entry.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the event identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the event name.
- `Description` (`string`) — tag ``json:"description"``: Description is the event description.
- `Type` (`string`) — tag ``json:"type"``: Type is the Mautic event type key (for example, "email.send").
- `EventType` (`string`) — tag ``json:"eventType"``: EventType is the event category ("action", "decision", or "condition").
- `Order` (`FlexInt`) — tag ``json:"order"``: Order is the event execution order.
- `TriggerMode` (`string`) — tag ``json:"triggerMode"``: TriggerMode is the trigger timing mode ("immediate", "interval", "date").
- `TriggerDate` (`Timestamp`) — tag ``json:"triggerDate"``: TriggerDate is the scheduled trigger timestamp when TriggerMode is "date".
- `TriggerInterval` (`FlexInt`) — tag ``json:"triggerInterval"``: TriggerInterval is the numeric delay interval.
- `TriggerIntervalUnit` (`string`) — tag ``json:"triggerIntervalUnit"``: TriggerIntervalUnit is the delay unit ("i", "h", "d", "m", "y").
- `Properties` (`json.RawMessage`) — tag ``json:"properties"``: Properties holds raw event-type-specific configuration.
- `Channel` (`string`) — tag ``json:"channel"``: Channel is the associated channel name, if any.
- `ChannelID` (`FlexInt`) — tag ``json:"channelId"``: ChannelID is the associated channel entity ID, if any.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (e CampaignEvent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [CampaignEvent.Extra]
without overwriting known fields.

```go
func (e *CampaignEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type CampaignEventInput` (struct)

```go
type CampaignEventInput struct {
	// ID is used in batch edit payloads to identify the target event.
	ID *int `json:"id,omitempty"`
	// Name sets the event name.
	Name *string `json:"name,omitempty"`
	// Description sets the event description.
	Description *string `json:"description,omitempty"`
	// Type sets the Mautic event type key.
	Type *string `json:"type,omitempty"`
	// EventType sets the event category ("action", "decision", "condition").
	EventType *string `json:"eventType,omitempty"`
	// Order sets the event execution order.
	Order *int `json:"order,omitempty"`
	// TriggerMode sets the trigger timing mode.
	TriggerMode *string `json:"triggerMode,omitempty"`
	// TriggerDate sets the scheduled trigger timestamp string.
	TriggerDate *string `json:"triggerDate,omitempty"`
	// TriggerInterval sets the numeric delay interval.
	TriggerInterval *int `json:"triggerInterval,omitempty"`
	// TriggerIntervalUnit sets the delay unit.
	TriggerIntervalUnit *string `json:"triggerIntervalUnit,omitempty"`
	// Properties sets raw event-specific properties.
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields when round-tripping events.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CampaignEventInput holds fields for creating, updating, or replacing a [CampaignEvent].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target event.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the event name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the event description.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type sets the Mautic event type key.
- `EventType` (`*string`) — tag ``json:"eventType,omitempty"``: EventType sets the event category ("action", "decision", "condition").
- `Order` (`*int`) — tag ``json:"order,omitempty"``: Order sets the event execution order.
- `TriggerMode` (`*string`) — tag ``json:"triggerMode,omitempty"``: TriggerMode sets the trigger timing mode.
- `TriggerDate` (`*string`) — tag ``json:"triggerDate,omitempty"``: TriggerDate sets the scheduled trigger timestamp string.
- `TriggerInterval` (`*int`) — tag ``json:"triggerInterval,omitempty"``: TriggerInterval sets the numeric delay interval.
- `TriggerIntervalUnit` (`*string`) — tag ``json:"triggerIntervalUnit,omitempty"``: TriggerIntervalUnit sets the delay unit.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties sets raw event-specific properties.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields when round-tripping events.

**Métodos:**

```go
func (e CampaignEventInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [CampaignEventInput.Extra]
without overwriting known fields.

```go
func (e *CampaignEventInput) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type CampaignEventLogEditInput` (struct)

```go
type CampaignEventLogEditInput struct {
	// EventID is the campaign event ID (used in batch payloads).
	EventID *int `json:"eventId,omitempty"`
	// ContactID is the contact ID (used in batch payloads).
	ContactID *int `json:"contactId,omitempty"`
	// TriggerDate sets or reschedules the trigger timestamp.
	TriggerDate *string `json:"triggerDate,omitempty"`
	// DateTriggered records when the event was triggered.
	DateTriggered *string `json:"dateTriggered,omitempty"`
	// IsScheduled indicates whether the event log is scheduled.
	IsScheduled *bool `json:"isScheduled,omitempty"`
	// NonActionPathTaken indicates whether the negative branch was taken.
	NonActionPathTaken *bool `json:"nonActionPathTaken,omitempty"`
	// Metadata holds arbitrary log metadata.
	Metadata json.RawMessage `json:"metadata,omitempty"`
}
```

CampaignEventLogEditInput holds fields for editing or rescheduling a
contact's campaign event log via PUT /api/campaigns/events/{eventId}/contact/{contactId}/edit.

**Campos:**

- `EventID` (`*int`) — tag ``json:"eventId,omitempty"``: EventID is the campaign event ID (used in batch payloads).
- `ContactID` (`*int`) — tag ``json:"contactId,omitempty"``: ContactID is the contact ID (used in batch payloads).
- `TriggerDate` (`*string`) — tag ``json:"triggerDate,omitempty"``: TriggerDate sets or reschedules the trigger timestamp.
- `DateTriggered` (`*string`) — tag ``json:"dateTriggered,omitempty"``: DateTriggered records when the event was triggered.
- `IsScheduled` (`*bool`) — tag ``json:"isScheduled,omitempty"``: IsScheduled indicates whether the event log is scheduled.
- `NonActionPathTaken` (`*bool`) — tag ``json:"nonActionPathTaken,omitempty"``: NonActionPathTaken indicates whether the negative branch was taken.
- `Metadata` (`json.RawMessage`) — tag ``json:"metadata,omitempty"``: Metadata holds arbitrary log metadata.

#### `type CampaignEventsService` (struct)

```go
type CampaignEventsService struct {
	// crud implements the 10 standard campaign event routes.
	crud entityCRUD[CampaignEvent, CampaignEventInput]
	// client is the owning HTTP client for custom campaign event routes.
	client *Client
}
```

CampaignEventsService provides access to Mautic campaign event endpoints.

**Métodos:**

```go
func (s *CampaignEventsService) All(ctx context.Context, opts ListOptions) iter.Seq2[CampaignEvent, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[CampaignEvent, error]`

All returns an iterator over all campaign events matching opts.

```go
func (s *CampaignEventsService) BatchCreate(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CampaignEventInput`
- **Retornos:** `BatchResult[CampaignEvent]`, `*Response`, `error`

BatchCreate creates multiple campaign events in one request.

```go
func (s *CampaignEventsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[CampaignEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[CampaignEvent]`, `*Response`, `error`

BatchDelete permanently deletes all campaign events listed in ids. Never retried automatically.

```go
func (s *CampaignEventsService) BatchReplace(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CampaignEventInput`
- **Retornos:** `BatchResult[CampaignEvent]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple campaign events.

```go
func (s *CampaignEventsService) BatchUpdate(ctx context.Context, items []CampaignEventInput) (BatchResult[CampaignEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CampaignEventInput`
- **Retornos:** `BatchResult[CampaignEvent]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple campaign events.

```go
func (s *CampaignEventsService) Create(ctx context.Context, in CampaignEventInput) (CampaignEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CampaignEventInput`
- **Retornos:** `CampaignEvent`, `*Response`, `error`

Create creates a new campaign event.

```go
func (s *CampaignEventsService) Delete(ctx context.Context, id int) (CampaignEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `CampaignEvent`, `*Response`, `error`

Delete permanently deletes campaign event id. Never retried automatically.

```go
func (s *CampaignEventsService) EditContactLog(ctx context.Context, eventID, contactID int, in CampaignEventLogEditInput) (CampaignEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `eventID int`, `contactID int`, `in CampaignEventLogEditInput`
- **Retornos:** `CampaignEvent`, `*Response`, `error`

EditContactLog edits or reschedules a contact's campaign event log via PUT.

WARNING: Mautic PUT overwrites omitted fields. Never retried automatically.

```go
func (s *CampaignEventsService) Get(ctx context.Context, id int) (CampaignEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `CampaignEvent`, `*Response`, `error`

Get retrieves a single campaign event by ID.

```go
func (s *CampaignEventsService) List(ctx context.Context, opts ListOptions) (Page[CampaignEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[CampaignEvent]`, `*Response`, `error`

List returns a single page of campaign events matching opts.

```go
func (s *CampaignEventsService) ListByCampaignAndContact(ctx context.Context, campaignID, contactID int, opts ListOptions) (Page[CampaignEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `campaignID int`, `contactID int`, `opts ListOptions`
- **Retornos:** `Page[CampaignEvent]`, `*Response`, `error`

ListByCampaignAndContact lists campaign event logs for contactID within campaignID.

```go
func (s *CampaignEventsService) ListByContact(ctx context.Context, contactID int, opts ListOptions) (Page[CampaignEvent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `contactID int`, `opts ListOptions`
- **Retornos:** `Page[CampaignEvent]`, `*Response`, `error`

ListByContact lists campaign event logs for contactID across all campaigns.

```go
func (s *CampaignEventsService) Replace(ctx context.Context, id int, in CampaignEventInput) (CampaignEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in CampaignEventInput`
- **Retornos:** `CampaignEvent`, `*Response`, `error`

Replace performs a full PUT replacement of campaign event id.

WARNING: Mautic PUT clears omitted fields and creates a new record if id
does not exist. Prefer [CampaignEventsService.Update] (PATCH) for partial edits.

```go
func (s *CampaignEventsService) Update(ctx context.Context, id int, in CampaignEventInput) (CampaignEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in CampaignEventInput`
- **Retornos:** `CampaignEvent`, `*Response`, `error`

Update applies a partial PATCH update to campaign event id.

#### `type CampaignInput` (struct)

```go
type CampaignInput struct {
	// ID is used in batch edit payloads to identify the target campaign.
	ID *int `json:"id,omitempty"`
	// Name sets the campaign name.
	Name *string `json:"name,omitempty"`
	// Description sets the campaign description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the campaign is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// PublishUp sets the scheduled start timestamp string.
	PublishUp *string `json:"publishUp,omitempty"`
	// PublishDown sets the scheduled end timestamp string.
	PublishDown *string `json:"publishDown,omitempty"`
	// AllowRestart sets whether contacts can restart the campaign.
	AllowRestart *bool `json:"allowRestart,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
	// Events sets the campaign event definitions.
	Events []CampaignEventInput `json:"events,omitempty"`
	// Forms sets the source form references.
	Forms []FormRefInput `json:"forms,omitempty"`
	// Lists sets the source segment references.
	Lists []SegmentRefInput `json:"lists,omitempty"`
}
```

CampaignInput holds fields for creating, updating, or replacing a [Campaign].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target campaign.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the campaign name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the campaign description.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the campaign is published.
- `PublishUp` (`*string`) — tag ``json:"publishUp,omitempty"``: PublishUp sets the scheduled start timestamp string.
- `PublishDown` (`*string`) — tag ``json:"publishDown,omitempty"``: PublishDown sets the scheduled end timestamp string.
- `AllowRestart` (`*bool`) — tag ``json:"allowRestart,omitempty"``: AllowRestart sets whether contacts can restart the campaign.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.
- `Events` (`[]CampaignEventInput`) — tag ``json:"events,omitempty"``: Events sets the campaign event definitions.
- `Forms` (`[]FormRefInput`) — tag ``json:"forms,omitempty"``: Forms sets the source form references.
- `Lists` (`[]SegmentRefInput`) — tag ``json:"lists,omitempty"``: Lists sets the source segment references.

#### `type CampaignsService` (struct)

```go
type CampaignsService struct {
	// crud implements the 10 standard campaign routes.
	crud entityCRUD[Campaign, CampaignInput]
	// client is the owning HTTP client for custom campaign routes.
	client *Client
}
```

CampaignsService provides access to Mautic campaign endpoints.

**Métodos:**

```go
func (s *CampaignsService) AddContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `leadID int`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

AddContact manually adds contact leadID to campaign id.

WARNING: Adding a contact to a published campaign may immediately trigger
automated emails, SMS messages, or webhooks for that person. Never retried
automatically.

```go
func (s *CampaignsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Campaign, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Campaign, error]`

All returns an iterator over all campaigns matching opts.

```go
func (s *CampaignsService) BatchCreate(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CampaignInput`
- **Retornos:** `BatchResult[Campaign]`, `*Response`, `error`

BatchCreate creates multiple campaigns in one request.

```go
func (s *CampaignsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Campaign], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Campaign]`, `*Response`, `error`

BatchDelete permanently deletes all campaigns listed in ids. Never retried automatically.

```go
func (s *CampaignsService) BatchReplace(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CampaignInput`
- **Retornos:** `BatchResult[Campaign]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple campaigns.

WARNING: Mautic PUT clears omitted fields and creates records when IDs do
not exist. Prefer [CampaignsService.BatchUpdate] (PATCH) for partial edits.

```go
func (s *CampaignsService) BatchUpdate(ctx context.Context, items []CampaignInput) (BatchResult[Campaign], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CampaignInput`
- **Retornos:** `BatchResult[Campaign]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple campaigns.

```go
func (s *CampaignsService) Clone(ctx context.Context, campaignID int) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `campaignID int`
- **Retornos:** `Campaign`, `*Response`, `error`

Clone creates a duplicate of campaignID.

```go
func (s *CampaignsService) Contacts(ctx context.Context, id int, opts ListOptions) (Page[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `opts ListOptions`
- **Retornos:** `Page[Contact]`, `*Response`, `error`

Contacts lists contacts currently belonging to campaign id.

```go
func (s *CampaignsService) Create(ctx context.Context, in CampaignInput) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CampaignInput`
- **Retornos:** `Campaign`, `*Response`, `error`

Create creates a new campaign.

```go
func (s *CampaignsService) Delete(ctx context.Context, id int) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Campaign`, `*Response`, `error`

Delete permanently deletes campaign id. Never retried automatically.

```go
func (s *CampaignsService) Export(ctx context.Context, campaignID int, dst io.Writer, opts DownloadOptions) (int64, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `campaignID int`, `dst io.Writer`, `opts DownloadOptions`
- **Retornos:** `int64`, `*Response`, `error`

Export streams the exported campaign archive for campaignID into dst using
idle timeout and per-call size limiting.

```go
func (s *CampaignsService) Get(ctx context.Context, id int) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Campaign`, `*Response`, `error`

Get retrieves a single campaign by ID.

```go
func (s *CampaignsService) Import(ctx context.Context, in UploadInput) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadInput`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

Import uploads a campaign export archive to POST /api/campaigns/import.

```go
func (s *CampaignsService) List(ctx context.Context, opts ListOptions) (Page[Campaign], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Campaign]`, `*Response`, `error`

List returns a single page of campaigns matching opts.

```go
func (s *CampaignsService) RemoveContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `leadID int`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

RemoveContact removes contact leadID from campaign id.

```go
func (s *CampaignsService) Replace(ctx context.Context, id int, in CampaignInput) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in CampaignInput`
- **Retornos:** `Campaign`, `*Response`, `error`

Replace performs a full PUT replacement of campaign id.

WARNING: Mautic PUT clears omitted fields and creates a new campaign if id
does not exist. Prefer [CampaignsService.Update] (PATCH) for partial edits.

```go
func (s *CampaignsService) Update(ctx context.Context, id int, in CampaignInput) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in CampaignInput`
- **Retornos:** `Campaign`, `*Response`, `error`

Update applies a partial PATCH update to campaign id.

#### `type CategoriesService` (struct)

```go
type CategoriesService struct {
	// crud implements the 10 standard category routes.
	crud entityCRUD[Category, CategoryInput]
}
```

CategoriesService provides access to Mautic category endpoints.

**Métodos:**

```go
func (s *CategoriesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Category, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Category, error]`

All returns an iterator over all categories matching opts.

```go
func (s *CategoriesService) BatchCreate(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CategoryInput`
- **Retornos:** `BatchResult[Category]`, `*Response`, `error`

BatchCreate creates multiple categories in one request.

```go
func (s *CategoriesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Category], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Category]`, `*Response`, `error`

BatchDelete permanently deletes all categories listed in ids. Never retried automatically.

```go
func (s *CategoriesService) BatchReplace(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CategoryInput`
- **Retornos:** `BatchResult[Category]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple categories.

```go
func (s *CategoriesService) BatchUpdate(ctx context.Context, items []CategoryInput) (BatchResult[Category], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CategoryInput`
- **Retornos:** `BatchResult[Category]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple categories.

```go
func (s *CategoriesService) Create(ctx context.Context, in CategoryInput) (Category, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CategoryInput`
- **Retornos:** `Category`, `*Response`, `error`

Create creates a new category.

```go
func (s *CategoriesService) Delete(ctx context.Context, id int) (Category, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Category`, `*Response`, `error`

Delete permanently deletes category id. Never retried automatically.

```go
func (s *CategoriesService) Get(ctx context.Context, id int) (Category, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Category`, `*Response`, `error`

Get retrieves a single category by ID.

```go
func (s *CategoriesService) List(ctx context.Context, opts ListOptions) (Page[Category], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Category]`, `*Response`, `error`

List returns a single page of categories matching opts.

```go
func (s *CategoriesService) Replace(ctx context.Context, id int, in CategoryInput) (Category, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in CategoryInput`
- **Retornos:** `Category`, `*Response`, `error`

Replace performs a full PUT replacement of category id.

```go
func (s *CategoriesService) Update(ctx context.Context, id int, in CategoryInput) (Category, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in CategoryInput`
- **Retornos:** `Category`, `*Response`, `error`

Update applies a partial PATCH update to category id.

#### `type Category` (struct)

```go
type Category struct {
	// ID is the category identifier.
	ID FlexInt `json:"id"`
	// Title is the category title.
	Title string `json:"title"`
	// Alias is the category alias.
	Alias string `json:"alias"`
	// Description is the category description.
	Description string `json:"description"`
	// Color is the hex color code.
	Color string `json:"color"`
	// Bundle is the Mautic bundle name (e.g. "global", "email", "campaign").
	Bundle string `json:"bundle"`
	// IsPublished indicates whether the category is published.
	IsPublished bool `json:"isPublished"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Category represents a Mautic category.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the category identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the category title.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the category alias.
- `Description` (`string`) — tag ``json:"description"``: Description is the category description.
- `Color` (`string`) — tag ``json:"color"``: Color is the hex color code.
- `Bundle` (`string`) — tag ``json:"bundle"``: Bundle is the Mautic bundle name (e.g. "global", "email", "campaign").
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the category is published.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (c *Category) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type CategoryInput` (struct)

```go
type CategoryInput struct {
	// ID is used in batch edit payloads to identify the target category.
	ID *int `json:"id,omitempty"`
	// Title sets the category title.
	Title *string `json:"title,omitempty"`
	// Alias sets the category alias.
	Alias *string `json:"alias,omitempty"`
	// Description sets the category description.
	Description *string `json:"description,omitempty"`
	// Color sets the hex color code.
	Color *string `json:"color,omitempty"`
	// Bundle sets the Mautic bundle name.
	Bundle *string `json:"bundle,omitempty"`
	// IsPublished sets whether the category is published.
	IsPublished *bool `json:"isPublished,omitempty"`
}
```

CategoryInput holds fields for creating, updating, or replacing a [Category].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target category.
- `Title` (`*string`) — tag ``json:"title,omitempty"``: Title sets the category title.
- `Alias` (`*string`) — tag ``json:"alias,omitempty"``: Alias sets the category alias.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the category description.
- `Color` (`*string`) — tag ``json:"color,omitempty"``: Color sets the hex color code.
- `Bundle` (`*string`) — tag ``json:"bundle,omitempty"``: Bundle sets the Mautic bundle name.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the category is published.

#### `type CategorySummary` (struct)

```go
type CategorySummary struct {
	// ID is the category identifier.
	ID FlexInt `json:"id"`
	// Title is the category title.
	Title string `json:"title"`
	// Alias is the category alias.
	Alias string `json:"alias"`
	// Color is the hex color code.
	Color string `json:"color"`
	// Bundle is the Mautic bundle name.
	Bundle string `json:"bundle"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CategorySummary represents an embedded Mautic category reference on an entity.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the category identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the category title.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the category alias.
- `Color` (`string`) — tag ``json:"color"``: Color is the hex color code.
- `Bundle` (`string`) — tag ``json:"bundle"``: Bundle is the Mautic bundle name.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (c CategorySummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [CategorySummary.Extra].

```go
func (c *CategorySummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type Client` (struct)

```go
type Client struct {
	// Contacts provides operations on Mautic contacts, DNC, UTM tags, points, and activity.
	Contacts *ContactsService
	// Segments provides operations on Mautic segments (lists) and contact membership.
	Segments *SegmentsService
	// Campaigns provides operations on Mautic campaigns, membership, cloning, export, and import.
	Campaigns *CampaignsService
	// CampaignEvents provides operations on Mautic campaign events and contact event logs.
	CampaignEvents *CampaignEventsService
	// Emails provides operations on Mautic emails, transactional sends, broadcasts, and replies.
	Emails *EmailsService
	// Forms provides operations on Mautic forms, submissions, fields, and actions.
	Forms *FormsService
	// Companies provides operations on Mautic companies and contact associations.
	Companies *CompaniesService
	// Points provides operations on Mautic point actions and action types.
	Points *PointsService
	// PointTriggers provides operations on Mautic point triggers and trigger events.
	PointTriggers *PointTriggersService
	// PointGroups provides operations on Mautic multi-score point groups.
	PointGroups *PointGroupsService
	// PointInsights provides operations on Mautic point insights.
	PointInsights *PointInsightsService
	// Tags provides operations on Mautic tags.
	Tags *TagsService
	// Webhooks provides operations on Mautic webhook subscriptions and available triggers.
	Webhooks *WebhooksService
	// Fields provides operations on custom contact and company fields.
	Fields *FieldsService
	// Notes provides operations on contact notes.
	Notes *NotesService
	// Stages provides operations on lifecycle stages and contact membership.
	Stages *StagesService
	// Categories provides operations on Mautic categories.
	Categories *CategoriesService
	// Devices provides operations on tracked contact devices.
	Devices *DevicesService
	// Projects provides operations on Mautic 7+ projects.
	Projects *ProjectsService
	// Assets provides operations on downloadable trackable assets.
	Assets *AssetsService
	// Pages provides operations on landing pages.
	Pages *PagesService
	// DynamicContents provides operations on dynamic web content slots.
	DynamicContents *DynamicContentsService
	// SMSes provides operations on SMS messages and contact SMS delivery.
	SMSes *SMSesService
	// Reports provides operations on Mautic reports.
	Reports *ReportsService
	// Stats provides read-only queries against Mautic statistics tables.
	Stats *StatsService
	// Users provides operations on Mautic users, current user lookup, and permission checks.
	Users *UsersService
	// Roles provides operations on Mautic access roles.
	Roles *RolesService
	// Files provides listing, multipart upload, and deletion of Mautic files.
	Files *FilesService
	// Themes provides listing, ZIP download, ZIP upload, and deletion of Mautic themes.
	Themes *ThemesService
	// Dashboard provides dashboard widget types and widget data queries.
	Dashboard *DashboardService
	// Messages provides operations on marketing messages.
	Messages *MessagesService
	// Notifications provides operations on web/mobile notifications.
	Notifications *NotificationsService
	// Focus provides operations on Focus items and JS generation.
	Focus *FocusService
	// Tweets provides operations on social tweets.
	Tweets *TweetsService

	// baseURL is the validated Mautic root URL including any subpath prefix.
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
	// retry controls automatic retries for transient failures on safe reads.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
	// newRequest builds an *http.Request; defaults to http.NewRequestWithContext.
	newRequest func(ctx context.Context, method, url string, body io.Reader) (*http.Request, error)
}
```

Client is a safe-for-concurrent-use HTTP client for the Mautic REST API v1
(Mautic 5, 6, and 7).

**Campos:**

- `Contacts` (`*ContactsService`): Contacts provides operations on Mautic contacts, DNC, UTM tags, points, and activity.
- `Segments` (`*SegmentsService`): Segments provides operations on Mautic segments (lists) and contact membership.
- `Campaigns` (`*CampaignsService`): Campaigns provides operations on Mautic campaigns, membership, cloning, export, and import.
- `CampaignEvents` (`*CampaignEventsService`): CampaignEvents provides operations on Mautic campaign events and contact event logs.
- `Emails` (`*EmailsService`): Emails provides operations on Mautic emails, transactional sends, broadcasts, and replies.
- `Forms` (`*FormsService`): Forms provides operations on Mautic forms, submissions, fields, and actions.
- `Companies` (`*CompaniesService`): Companies provides operations on Mautic companies and contact associations.
- `Points` (`*PointsService`): Points provides operations on Mautic point actions and action types.
- `PointTriggers` (`*PointTriggersService`): PointTriggers provides operations on Mautic point triggers and trigger events.
- `PointGroups` (`*PointGroupsService`): PointGroups provides operations on Mautic multi-score point groups.
- `PointInsights` (`*PointInsightsService`): PointInsights provides operations on Mautic point insights.
- `Tags` (`*TagsService`): Tags provides operations on Mautic tags.
- `Webhooks` (`*WebhooksService`): Webhooks provides operations on Mautic webhook subscriptions and available triggers.
- `Fields` (`*FieldsService`): Fields provides operations on custom contact and company fields.
- `Notes` (`*NotesService`): Notes provides operations on contact notes.
- `Stages` (`*StagesService`): Stages provides operations on lifecycle stages and contact membership.
- `Categories` (`*CategoriesService`): Categories provides operations on Mautic categories.
- `Devices` (`*DevicesService`): Devices provides operations on tracked contact devices.
- `Projects` (`*ProjectsService`): Projects provides operations on Mautic 7+ projects.
- `Assets` (`*AssetsService`): Assets provides operations on downloadable trackable assets.
- `Pages` (`*PagesService`): Pages provides operations on landing pages.
- `DynamicContents` (`*DynamicContentsService`): DynamicContents provides operations on dynamic web content slots.
- `SMSes` (`*SMSesService`): SMSes provides operations on SMS messages and contact SMS delivery.
- `Reports` (`*ReportsService`): Reports provides operations on Mautic reports.
- `Stats` (`*StatsService`): Stats provides read-only queries against Mautic statistics tables.
- `Users` (`*UsersService`): Users provides operations on Mautic users, current user lookup, and permission checks.
- `Roles` (`*RolesService`): Roles provides operations on Mautic access roles.
- `Files` (`*FilesService`): Files provides listing, multipart upload, and deletion of Mautic files.
- `Themes` (`*ThemesService`): Themes provides listing, ZIP download, ZIP upload, and deletion of Mautic themes.
- `Dashboard` (`*DashboardService`): Dashboard provides dashboard widget types and widget data queries.
- `Messages` (`*MessagesService`): Messages provides operations on marketing messages.
- `Notifications` (`*NotificationsService`): Notifications provides operations on web/mobile notifications.
- `Focus` (`*FocusService`): Focus provides operations on Focus items and JS generation.
- `Tweets` (`*TweetsService`): Tweets provides operations on social tweets.

**Construtores:**

```go
func NewClient(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a new [Client] configured with opts. Because Mautic is
self-hosted, [WithBaseURL] is required; omitting it returns
[ErrMissingBaseURL]. NewClient never mutates any [*http.Client] supplied via
[WithHTTPClient] and never uses [http.DefaultClient].

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv constructs a [Client] configured from MAUTIC_BASE_URL,
MAUTIC_ALLOW_INSECURE_HTTP, MAUTIC_TIMEOUT, and authentication variables:
  - MAUTIC_ACCESS_TOKEN (Bearer token)
  - MAUTIC_CLIENT_ID + MAUTIC_CLIENT_SECRET (OAuth 2.0 client credentials)
  - MAUTIC_USERNAME + MAUTIC_PASSWORD (HTTP Basic Auth)

Explicit [Option] values passed in opts take precedence over environment
variables. It returns [ErrMissingBaseURL] if no base URL is configured and
[ErrMissingCredentials] if no authentication is configured.

#### `type ClientCredentialsConfig` (struct)

```go
type ClientCredentialsConfig struct {
	// TokenURL is the OAuth 2.0 token endpoint URL (for example,
	// "https://mautic.example.com/oauth/v2/token").
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Scopes is an optional list of OAuth 2.0 scopes to request.
	Scopes []string
	// AuthInHeader sends client_id and client_secret using HTTP Basic Auth
	// instead of the form body when true. Mautic accepts form body by default.
	AuthInHeader bool
	// AllowInsecureHTTP allows plain HTTP token URLs on non-loopback hosts.
	AllowInsecureHTTP bool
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
	// OnToken is called synchronously whenever a fresh token is fetched.
	OnToken TokenCallback
	// Now returns the current time. Defaults to [time.Now] when nil.
	Now func() time.Time
}
```

ClientCredentialsConfig configures an OAuth 2.0 client credentials
[TokenSource] created by [ClientCredentials].

**Campos:**

- `TokenURL` (`string`): TokenURL is the OAuth 2.0 token endpoint URL (for example,
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
- `Scopes` (`[]string`): Scopes is an optional list of OAuth 2.0 scopes to request.
- `AuthInHeader` (`bool`): AuthInHeader sends client_id and client_secret using HTTP Basic Auth
- `AllowInsecureHTTP` (`bool`): AllowInsecureHTTP allows plain HTTP token URLs on non-loopback hosts.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client used for token requests. It is
- `Timeout` (`time.Duration`): Timeout is the maximum duration for each token endpoint request. Defaults
- `ExpirySkew` (`time.Duration`): ExpirySkew is how early before expiry a cached token is refreshed.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB when
- `OnToken` (`TokenCallback`): OnToken is called synchronously whenever a fresh token is fetched.
- `Now` (`func() time.Time`): Now returns the current time. Defaults to [time.Now] when nil.

#### `type CompaniesService` (struct)

```go
type CompaniesService struct {
	// crud implements the 10 standard company routes.
	crud entityCRUD[Company, CompanyInput]
	// client is the owning HTTP client for custom company routes.
	client *Client
}
```

CompaniesService provides access to Mautic company endpoints.

**Métodos:**

```go
func (s *CompaniesService) AddContact(ctx context.Context, companyID, contactID int) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `companyID int`, `contactID int`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

AddContact associates contactID with companyID.

```go
func (s *CompaniesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Company, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Company, error]`

All returns an iterator over all companies matching opts.

```go
func (s *CompaniesService) BatchAddContacts(ctx context.Context, items []CompanyBatchAddContactsInput) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CompanyBatchAddContactsInput`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

BatchAddContacts associates multiple contacts with companies in one batch request.

```go
func (s *CompaniesService) BatchCreate(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CompanyInput`
- **Retornos:** `BatchResult[Company]`, `*Response`, `error`

BatchCreate creates multiple companies in one request.

```go
func (s *CompaniesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Company], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Company]`, `*Response`, `error`

BatchDelete permanently deletes all companies listed in ids. Never retried automatically.

```go
func (s *CompaniesService) BatchReplace(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CompanyInput`
- **Retornos:** `BatchResult[Company]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple companies.

WARNING: Mautic PUT clears omitted fields and creates records when IDs do
not exist. Prefer [CompaniesService.BatchUpdate] (PATCH) for partial edits.

```go
func (s *CompaniesService) BatchUpdate(ctx context.Context, items []CompanyInput) (BatchResult[Company], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []CompanyInput`
- **Retornos:** `BatchResult[Company]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple companies.

```go
func (s *CompaniesService) Create(ctx context.Context, in CompanyInput) (Company, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CompanyInput`
- **Retornos:** `Company`, `*Response`, `error`

Create creates a new company.

```go
func (s *CompaniesService) Delete(ctx context.Context, id int) (Company, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Company`, `*Response`, `error`

Delete permanently deletes company id. Never retried automatically.

```go
func (s *CompaniesService) Get(ctx context.Context, id int) (Company, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Company`, `*Response`, `error`

Get retrieves a single company by ID.

```go
func (s *CompaniesService) List(ctx context.Context, opts ListOptions) (Page[Company], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Company]`, `*Response`, `error`

List returns a single page of companies matching opts.

```go
func (s *CompaniesService) RemoveContact(ctx context.Context, companyID, contactID int) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `companyID int`, `contactID int`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

RemoveContact removes the association between contactID and companyID.

```go
func (s *CompaniesService) Replace(ctx context.Context, id int, in CompanyInput) (Company, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in CompanyInput`
- **Retornos:** `Company`, `*Response`, `error`

Replace performs a full PUT replacement of company id.

WARNING: Mautic PUT clears omitted fields and creates a new company if id
does not exist. Prefer [CompaniesService.Update] (PATCH) for partial edits.

```go
func (s *CompaniesService) Update(ctx context.Context, id int, in CompanyInput) (Company, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in CompanyInput`
- **Retornos:** `Company`, `*Response`, `error`

Update applies a partial PATCH update to company id.

#### `type Company` (struct)

```go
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
```

Company represents a Mautic company record.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the company identifier.
- `Score` (`FlexInt`) — tag ``json:"score"``: Score is the company score.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the company is published.
- `Fields` (`EntityFields`) — tag ``json:"fields"``: Fields holds grouped and flattened company fields, including custom fields.
- `Owner` (`*UserSummary`) — tag ``json:"owner"``: Owner holds the owning user summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the company was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the company was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (c *Company) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type CompanyBatchAddContactsInput` (struct)

```go
type CompanyBatchAddContactsInput struct {
	// CompanyID is the target company ID.
	CompanyID int `json:"companyId"`
	// ContactIDs is the list of contact IDs to associate with CompanyID.
	ContactIDs []int `json:"contactIds"`
}
```

CompanyBatchAddContactsInput associates multiple contacts with a company in a batch.

**Campos:**

- `CompanyID` (`int`) — tag ``json:"companyId"``: CompanyID is the target company ID.
- `ContactIDs` (`[]int`) — tag ``json:"contactIds"``: ContactIDs is the list of contact IDs to associate with CompanyID.

#### `type CompanyInput` (struct)

```go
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
```

CompanyInput holds fields for creating, updating, or replacing a [Company].
Instance-specific custom company fields can be supplied in CustomFields.

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target company.
- `CompanyName` (`*string`) — tag ``json:"companyname,omitempty"``: CompanyName sets the companyname field.
- `CompanyEmail` (`*string`) — tag ``json:"companyemail,omitempty"``: CompanyEmail sets the companyemail field.
- `CompanyWebsite` (`*string`) — tag ``json:"companywebsite,omitempty"``: CompanyWebsite sets the companywebsite field.
- `CompanyPhone` (`*string`) — tag ``json:"companyphone,omitempty"``: CompanyPhone sets the companyphone field.
- `CompanyCity` (`*string`) — tag ``json:"companycity,omitempty"``: CompanyCity sets the companycity field.
- `CompanyState` (`*string`) — tag ``json:"companystate,omitempty"``: CompanyState sets the companystate field.
- `CompanyCountry` (`*string`) — tag ``json:"companycountry,omitempty"``: CompanyCountry sets the companycountry field.
- `CompanyIndustry` (`*string`) — tag ``json:"companyindustry,omitempty"``: CompanyIndustry sets the companyindustry field.
- `Score` (`*int`) — tag ``json:"score,omitempty"``: Score sets the company score.
- `Owner` (`*int`) — tag ``json:"owner,omitempty"``: Owner sets the owning user ID.
- `OverwriteWithBlank` (`*bool`) — tag ``json:"overwriteWithBlank,omitempty"``: OverwriteWithBlank controls whether blank values overwrite existing fields.
- `CustomFields` (`map[string]any`) — tag ``json:"-"``: CustomFields holds arbitrary instance-defined custom fields flattened into

**Métodos:**

```go
func (c CompanyInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], flattening CustomFields into the
root JSON object alongside standard company fields.

#### `type Contact` (struct)

```go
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
```

Contact represents a Mautic contact (lead) returned by the REST API v1.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the contact identifier.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the contact is published.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the contact was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the contact was last updated.
- `CreatedBy` (`FlexInt`) — tag ``json:"createdBy"``: CreatedBy is the ID of the user who created the contact.
- `CreatedByUser` (`string`) — tag ``json:"createdByUser"``: CreatedByUser is the display name of the user who created the contact.
- `ModifiedBy` (`FlexInt`) — tag ``json:"modifiedBy"``: ModifiedBy is the ID of the user who last modified the contact.
- `ModifiedByUser` (`string`) — tag ``json:"modifiedByUser"``: ModifiedByUser is the display name of the user who last modified the contact.
- `Points` (`FlexInt`) — tag ``json:"points"``: Points is the contact's total point score.
- `Color` (`string`) — tag ``json:"color"``: Color is the contact's badge color hex code.
- `Fields` (`EntityFields`) — tag ``json:"fields"``: Fields holds both grouped (Core/Social/Personal/Professional) and flat
- `LastActive` (`Timestamp`) — tag ``json:"lastActive"``: LastActive is the last recorded activity timestamp.
- `Owner` (`*UserSummary`) — tag ``json:"owner"``: Owner holds the owning user summary, if assigned.
- `IPAddresses` (`ListMap[IPAddress]`) — tag ``json:"ipAddresses"``: IPAddresses holds the list of tracked IP addresses for the contact.
- `Tags` (`ListMap[Tag]`) — tag ``json:"tags"``: Tags is the list of tags attached to the contact.
- `UTMTags` (`ListMap[UTMTag]`) — tag ``json:"utmtags"``: UTMTags is the list of UTM tags recorded for the contact.
- `DoNotContact` (`ListMap[DoNotContact]`) — tag ``json:"doNotContact"``: DoNotContact is the list of Do Not Contact entries for the contact.
- `Stage` (`*StageSummary`) — tag ``json:"stage"``: Stage holds the contact's lifecycle stage summary, if assigned.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented top-level fields returned by Mautic.

**Métodos:**

```go
func (c *Contact) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type ContactFieldValue` (struct)

```go
type ContactFieldValue struct {
	// ID is the field identifier.
	ID FlexInt `json:"id"`
	// Label is the human-readable field label.
	Label string `json:"label"`
	// Alias is the machine-readable field alias (for example, "email").
	Alias string `json:"alias"`
	// Type is the field data type (for example, "text", "email", "select").
	Type string `json:"type"`
	// Group is the field group (for example, "core", "social").
	Group string `json:"group"`
	// Object is the owning object ("lead" or "company").
	Object string `json:"object"`
	// Value holds the raw JSON value of the field.
	Value json.RawMessage `json:"value"`
}
```

ContactFieldValue models a single field entry inside Mautic's grouped contact
or company fields (fields.core, fields.social, fields.personal,
fields.professional).

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the field identifier.
- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable field label.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the machine-readable field alias (for example, "email").
- `Type` (`string`) — tag ``json:"type"``: Type is the field data type (for example, "text", "email", "select").
- `Group` (`string`) — tag ``json:"group"``: Group is the field group (for example, "core", "social").
- `Object` (`string`) — tag ``json:"object"``: Object is the owning object ("lead" or "company").
- `Value` (`json.RawMessage`) — tag ``json:"value"``: Value holds the raw JSON value of the field.

#### `type ContactInput` (struct)

```go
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
```

ContactInput holds fields for creating, updating, or replacing a [Contact].
Instance-specific custom fields can be supplied in CustomFields and are
serialized at the root of the JSON payload as expected by Mautic.

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target contact.
- `FirstName` (`*string`) — tag ``json:"firstname,omitempty"``: FirstName sets the contact's firstname field.
- `LastName` (`*string`) — tag ``json:"lastname,omitempty"``: LastName sets the contact's lastname field.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email sets the contact's email field.
- `Phone` (`*string`) — tag ``json:"phone,omitempty"``: Phone sets the contact's phone field.
- `Mobile` (`*string`) — tag ``json:"mobile,omitempty"``: Mobile sets the contact's mobile field.
- `Company` (`*string`) — tag ``json:"company,omitempty"``: Company sets the contact's company name field.
- `Position` (`*string`) — tag ``json:"position,omitempty"``: Position sets the contact's job position field.
- `City` (`*string`) — tag ``json:"city,omitempty"``: City sets the contact's city field.
- `State` (`*string`) — tag ``json:"state,omitempty"``: State sets the contact's state field.
- `Country` (`*string`) — tag ``json:"country,omitempty"``: Country sets the contact's country field.
- `Zipcode` (`*string`) — tag ``json:"zipcode,omitempty"``: Zipcode sets the contact's postal code field.
- `Points` (`*int`) — tag ``json:"points,omitempty"``: Points sets the contact's initial or updated point total.
- `Owner` (`*int`) — tag ``json:"owner,omitempty"``: Owner sets the owning user ID.
- `Stage` (`*int`) — tag ``json:"stage,omitempty"``: Stage sets the lifecycle stage ID.
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``: Tags adds or removes tags (prefix with "-" to remove a tag, e.g. "-old").
- `IPAddress` (`*string`) — tag ``json:"ipAddress,omitempty"``: IPAddress associates an IP address string with the contact.
- `LastActive` (`*string`) — tag ``json:"lastActive,omitempty"``: LastActive sets the contact's lastActive timestamp string.
- `OverwriteWithBlank` (`*bool`) — tag ``json:"overwriteWithBlank,omitempty"``: OverwriteWithBlank controls whether empty values overwrite existing fields
- `CustomFields` (`map[string]any`) — tag ``json:"-"``: CustomFields holds arbitrary instance-defined custom fields flattened into

**Métodos:**

```go
func (c ContactInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], flattening CustomFields into the
root JSON object alongside standard contact fields.

#### `type ContactSummary` (struct)

```go
type ContactSummary struct {
	// ID is the contact identifier.
	ID FlexInt `json:"id"`
	// FirstName is the contact's first name.
	FirstName string `json:"firstName"`
	// LastName is the contact's last name.
	LastName string `json:"lastName"`
	// Email is the contact's email address.
	Email string `json:"email"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ContactSummary represents an embedded Mautic contact reference (for example,
on notes or form submissions).

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the contact identifier.
- `FirstName` (`string`) — tag ``json:"firstName"``: FirstName is the contact's first name.
- `LastName` (`string`) — tag ``json:"lastName"``: LastName is the contact's last name.
- `Email` (`string`) — tag ``json:"email"``: Email is the contact's email address.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (c ContactSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [ContactSummary.Extra].

```go
func (c *ContactSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type ContactsService` (struct)

```go
type ContactsService struct {
	// crud implements the 10 standard contact routes.
	crud entityCRUD[Contact, ContactInput]
	// client is the owning HTTP client for custom contact routes.
	client *Client
}
```

ContactsService provides access to Mautic contact endpoints.

**Métodos:**

```go
func (s *ContactsService) Activity(ctx context.Context, id int, opts ListOptions) (ActivityResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `opts ListOptions`
- **Retornos:** `ActivityResponse`, `*Response`, `error`

Activity retrieves the activity history for contact id.

```go
func (s *ContactsService) AddDNC(ctx context.Context, id int, channel string, in *DNCInput) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `channel string`, `in *DNCInput`
- **Retornos:** `Contact`, `*Response`, `error`

AddDNC adds contact id to the Do Not Contact list for channel (e.g. "email", "sms").

```go
func (s *ContactsService) AddUTM(ctx context.Context, id int, in UTMTagInput) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in UTMTagInput`
- **Retornos:** `Contact`, `*Response`, `error`

AddUTM attaches a UTM tag entry to contact id.

```go
func (s *ContactsService) AdjustPointGroup(ctx context.Context, contactID, groupID int, operator string, value int, in *PointsAdjustInput) (PointGroupScore, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `contactID int`, `groupID int`, `operator string`, `value int`, `in *PointsAdjustInput`
- **Retornos:** `PointGroupScore`, `*Response`, `error`

AdjustPointGroup adjusts a contact's score in groupID using operator
("plus", "minus", "set", "divide", or "times") and value.

```go
func (s *ContactsService) AdjustPoints(ctx context.Context, leadID int, operator string, delta int, in *PointsAdjustInput) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `leadID int`, `operator string`, `delta int`, `in *PointsAdjustInput`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

AdjustPoints adjusts contact leadID's points using operator ("plus" or "minus")
by delta. This operation is never retried automatically.

```go
func (s *ContactsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Contact, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Contact, error]`

All returns an iterator over all contacts matching opts.

```go
func (s *ContactsService) AllActivity(ctx context.Context, opts ListOptions) (ActivityResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `ActivityResponse`, `*Response`, `error`

AllActivity retrieves the activity history across all contacts.

```go
func (s *ContactsService) BatchCreate(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ContactInput`
- **Retornos:** `BatchResult[Contact]`, `*Response`, `error`

BatchCreate creates up to api_batch_max_limit (default 200) contacts in one request.

```go
func (s *ContactsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Contact]`, `*Response`, `error`

BatchDelete permanently deletes all contacts listed in ids.

WARNING: Permanently deletes multiple contacts and is never retried automatically.

```go
func (s *ContactsService) BatchReplace(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ContactInput`
- **Retornos:** `BatchResult[Contact]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple contacts.

WARNING: Mautic PUT clears omitted fields and creates records when IDs do
not exist. Prefer [ContactsService.BatchUpdate] (PATCH) for partial edits.

```go
func (s *ContactsService) BatchUpdate(ctx context.Context, items []ContactInput) (BatchResult[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ContactInput`
- **Retornos:** `BatchResult[Contact]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple contacts.

```go
func (s *ContactsService) Campaigns(ctx context.Context, id int) (Page[Campaign], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Page[Campaign]`, `*Response`, `error`

Campaigns lists campaigns to which contact id belongs.

```go
func (s *ContactsService) Companies(ctx context.Context, id int) (Page[Company], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Page[Company]`, `*Response`, `error`

Companies lists companies associated with contact id.

```go
func (s *ContactsService) Create(ctx context.Context, in ContactInput) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ContactInput`
- **Retornos:** `Contact`, `*Response`, `error`

Create creates a new contact (or merges by unique identifier per Mautic rules).

```go
func (s *ContactsService) Delete(ctx context.Context, id int) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Contact`, `*Response`, `error`

Delete permanently deletes contact id. This operation is never retried automatically.

```go
func (s *ContactsService) Devices(ctx context.Context, id int) (Page[Device], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Page[Device]`, `*Response`, `error`

Devices lists tracked devices belonging to contact id.

```go
func (s *ContactsService) Get(ctx context.Context, id int) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Contact`, `*Response`, `error`

Get retrieves a single contact by ID.

```go
func (s *ContactsService) GetPointGroup(ctx context.Context, contactID, groupID int) (PointGroupScore, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `contactID int`, `groupID int`
- **Retornos:** `PointGroupScore`, `*Response`, `error`

GetPointGroup retrieves a single point group score for contactID and groupID.

```go
func (s *ContactsService) List(ctx context.Context, opts ListOptions) (Page[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Contact]`, `*Response`, `error`

List returns a single page of contacts matching opts.

```go
func (s *ContactsService) ListFields(ctx context.Context) ([]Field, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Field`, `*Response`, `error`

ListFields lists available contact fields via the contacts shortcut route.

```go
func (s *ContactsService) ListOwners(ctx context.Context) ([]User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]User`, `*Response`, `error`

ListOwners lists Mautic users eligible to own contacts.

```go
func (s *ContactsService) ListPointGroups(ctx context.Context, contactID int) (Page[PointGroupScore], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `contactID int`
- **Retornos:** `Page[PointGroupScore]`, `*Response`, `error`

ListPointGroups lists all point group scores for contactID.

```go
func (s *ContactsService) ListSegments(ctx context.Context) ([]Segment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Segment`, `*Response`, `error`

ListSegments lists segments via the legacy /api/contacts/list/segments route.

```go
func (s *ContactsService) Notes(ctx context.Context, id int, opts ListOptions) (Page[Note], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `opts ListOptions`
- **Retornos:** `Page[Note]`, `*Response`, `error`

Notes lists notes attached to contact id.

```go
func (s *ContactsService) RemoveDNC(ctx context.Context, id int, channel string) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `channel string`
- **Retornos:** `Contact`, `*Response`, `error`

RemoveDNC removes contact id from the Do Not Contact list for channel.

```go
func (s *ContactsService) RemoveUTM(ctx context.Context, id, utmID int) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `utmID int`
- **Retornos:** `Contact`, `*Response`, `error`

RemoveUTM permanently removes UTM tag utmID from contact id. This operation
is never retried automatically.

```go
func (s *ContactsService) Replace(ctx context.Context, id int, in ContactInput) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in ContactInput`
- **Retornos:** `Contact`, `*Response`, `error`

Replace performs a full PUT replacement of contact id.

WARNING: Mautic PUT clears any fields omitted from the payload and creates a
new contact if id does not exist. Use [ContactsService.Update] (PATCH) for
partial edits. This operation is never retried automatically.

```go
func (s *ContactsService) Segments(ctx context.Context, id int) (Page[Segment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Page[Segment]`, `*Response`, `error`

Segments lists segments to which contact id belongs.

```go
func (s *ContactsService) Update(ctx context.Context, id int, in ContactInput) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in ContactInput`
- **Retornos:** `Contact`, `*Response`, `error`

Update applies a partial PATCH update to contact id without clearing omitted fields.

#### `type DNCInput` (struct)

```go
type DNCInput struct {
	// Reason is the optional Mautic DNC reason code.
	Reason *int `json:"reason,omitempty"`
	// Comments is an optional comment explaining why DNC was added.
	Comments *string `json:"comments,omitempty"`
	// ChannelID is an optional channel entity ID associated with the DNC entry.
	ChannelID *int `json:"channelId,omitempty"`
}
```

DNCInput configures adding a contact to a Do Not Contact list.

**Campos:**

- `Reason` (`*int`) — tag ``json:"reason,omitempty"``: Reason is the optional Mautic DNC reason code.
- `Comments` (`*string`) — tag ``json:"comments,omitempty"``: Comments is an optional comment explaining why DNC was added.
- `ChannelID` (`*int`) — tag ``json:"channelId,omitempty"``: ChannelID is an optional channel entity ID associated with the DNC entry.

#### `type DashboardService` (struct)

```go
type DashboardService struct {
	// client is the owning HTTP client.
	client *Client
}
```

DashboardService provides read-only access to Mautic dashboard widget endpoints.

**Métodos:**

```go
func (s *DashboardService) GetWidgetData(ctx context.Context, widgetType string, opts DashboardWidgetOptions) (DashboardWidgetDataResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `widgetType string`, `opts DashboardWidgetOptions`
- **Retornos:** `DashboardWidgetDataResponse`, `*Response`, `error`

GetWidgetData retrieves widget data for widgetType via GET /api/data/{type}.

```go
func (s *DashboardService) ListWidgets(ctx context.Context) (DashboardWidgetTypesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `DashboardWidgetTypesResponse`, `*Response`, `error`

ListWidgets lists available dashboard widget types via GET /api/data.

#### `type DashboardWidgetDataResponse` (struct)

```go
type DashboardWidgetDataResponse struct {
	// Cached reports whether the response came from Mautic's widget cache.
	Cached bool `json:"cached"`
	// ExecutionTime is the query execution time in seconds.
	ExecutionTime float64 `json:"execution_time"`
	// Success reports whether the widget query succeeded.
	Success bool `json:"success"`
	// Data holds the raw JSON widget payload.
	Data json.RawMessage `json:"data"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DashboardWidgetDataResponse holds widget chart/table data from GET /api/data/{type}.

**Campos:**

- `Cached` (`bool`) — tag ``json:"cached"``: Cached reports whether the response came from Mautic's widget cache.
- `ExecutionTime` (`float64`) — tag ``json:"execution_time"``: ExecutionTime is the query execution time in seconds.
- `Success` (`bool`) — tag ``json:"success"``: Success reports whether the widget query succeeded.
- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data holds the raw JSON widget payload.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *DashboardWidgetDataResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type DashboardWidgetOptions` (struct)

```go
type DashboardWidgetOptions struct {
	// Timezone is the IANA timezone (e.g. "America/Sao_Paulo").
	Timezone string
	// DateFrom is the start date (YYYY-MM-DD).
	DateFrom string
	// DateTo is the end date (YYYY-MM-DD).
	DateTo string
	// TimeUnit is the aggregation unit ("Y", "m", "W", "d", "H").
	TimeUnit string
}
```

DashboardWidgetOptions configures queries to GET /api/data/{type}.

**Campos:**

- `Timezone` (`string`): Timezone is the IANA timezone (e.g. "America/Sao_Paulo").
- `DateFrom` (`string`): DateFrom is the start date (YYYY-MM-DD).
- `DateTo` (`string`): DateTo is the end date (YYYY-MM-DD).
- `TimeUnit` (`string`): TimeUnit is the aggregation unit ("Y", "m", "W", "d", "H").

#### `type DashboardWidgetTypesResponse` (struct)

```go
type DashboardWidgetTypesResponse struct {
	// Types maps widget groups to widget type keys and labels.
	Types json.RawMessage `json:"types"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DashboardWidgetTypesResponse holds available dashboard widget types from GET /api/data.

**Campos:**

- `Types` (`json.RawMessage`) — tag ``json:"types"``: Types maps widget groups to widget type keys and labels.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *DashboardWidgetTypesResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type Device` (struct)

```go
type Device struct {
	// ID is the device identifier.
	ID FlexInt `json:"id"`
	// Device is the device category (desktop, smartphone, tablet, etc.).
	Device string `json:"device"`
	// DeviceOSName is the operating system name.
	DeviceOSName string `json:"deviceOsName"`
	// DeviceOSShortName is the abbreviated OS name.
	DeviceOSShortName string `json:"deviceOsShortName"`
	// DeviceOSVersion is the OS version string.
	DeviceOSVersion string `json:"deviceOsVersion"`
	// DeviceOSPlatform is the OS architecture/platform.
	DeviceOSPlatform string `json:"deviceOsPlatform"`
	// DeviceBrand is the hardware manufacturer.
	DeviceBrand string `json:"deviceBrand"`
	// DeviceModel is the hardware model name.
	DeviceModel string `json:"deviceModel"`
	// DateAdded is when the device was first tracked.
	DateAdded Timestamp `json:"dateAdded"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Device represents a tracked device belonging to a Mautic contact.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the device identifier.
- `Device` (`string`) — tag ``json:"device"``: Device is the device category (desktop, smartphone, tablet, etc.).
- `DeviceOSName` (`string`) — tag ``json:"deviceOsName"``: DeviceOSName is the operating system name.
- `DeviceOSShortName` (`string`) — tag ``json:"deviceOsShortName"``: DeviceOSShortName is the abbreviated OS name.
- `DeviceOSVersion` (`string`) — tag ``json:"deviceOsVersion"``: DeviceOSVersion is the OS version string.
- `DeviceOSPlatform` (`string`) — tag ``json:"deviceOsPlatform"``: DeviceOSPlatform is the OS architecture/platform.
- `DeviceBrand` (`string`) — tag ``json:"deviceBrand"``: DeviceBrand is the hardware manufacturer.
- `DeviceModel` (`string`) — tag ``json:"deviceModel"``: DeviceModel is the hardware model name.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the device was first tracked.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (d *Device) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type DeviceInput` (struct)

```go
type DeviceInput struct {
	// ID is used in batch edit payloads to identify the target device.
	ID *int `json:"id,omitempty"`
	// Lead sets the owning contact ID.
	Lead *int `json:"lead,omitempty"`
	// Device sets the device category.
	Device *string `json:"device,omitempty"`
	// DeviceOSName sets the OS name.
	DeviceOSName *string `json:"deviceOsName,omitempty"`
	// DeviceBrand sets the hardware brand.
	DeviceBrand *string `json:"deviceBrand,omitempty"`
	// DeviceModel sets the hardware model.
	DeviceModel *string `json:"deviceModel,omitempty"`
}
```

DeviceInput holds fields for creating, updating, or replacing a [Device].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target device.
- `Lead` (`*int`) — tag ``json:"lead,omitempty"``: Lead sets the owning contact ID.
- `Device` (`*string`) — tag ``json:"device,omitempty"``: Device sets the device category.
- `DeviceOSName` (`*string`) — tag ``json:"deviceOsName,omitempty"``: DeviceOSName sets the OS name.
- `DeviceBrand` (`*string`) — tag ``json:"deviceBrand,omitempty"``: DeviceBrand sets the hardware brand.
- `DeviceModel` (`*string`) — tag ``json:"deviceModel,omitempty"``: DeviceModel sets the hardware model.

#### `type DevicesService` (struct)

```go
type DevicesService struct {
	// crud implements the 10 standard device routes.
	crud entityCRUD[Device, DeviceInput]
}
```

DevicesService provides access to Mautic tracked device endpoints.

**Métodos:**

```go
func (s *DevicesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Device, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Device, error]`

All returns an iterator over all devices matching opts.

```go
func (s *DevicesService) BatchCreate(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []DeviceInput`
- **Retornos:** `BatchResult[Device]`, `*Response`, `error`

BatchCreate creates multiple devices in one request.

```go
func (s *DevicesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Device], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Device]`, `*Response`, `error`

BatchDelete permanently deletes all devices listed in ids. Never retried automatically.

```go
func (s *DevicesService) BatchReplace(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []DeviceInput`
- **Retornos:** `BatchResult[Device]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple devices.

```go
func (s *DevicesService) BatchUpdate(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []DeviceInput`
- **Retornos:** `BatchResult[Device]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple devices.

```go
func (s *DevicesService) Create(ctx context.Context, in DeviceInput) (Device, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DeviceInput`
- **Retornos:** `Device`, `*Response`, `error`

Create creates a new device.

```go
func (s *DevicesService) Delete(ctx context.Context, id int) (Device, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Device`, `*Response`, `error`

Delete permanently deletes device id. Never retried automatically.

```go
func (s *DevicesService) Get(ctx context.Context, id int) (Device, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Device`, `*Response`, `error`

Get retrieves a single device by ID.

```go
func (s *DevicesService) List(ctx context.Context, opts ListOptions) (Page[Device], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Device]`, `*Response`, `error`

List returns a single page of devices matching opts.

```go
func (s *DevicesService) Replace(ctx context.Context, id int, in DeviceInput) (Device, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in DeviceInput`
- **Retornos:** `Device`, `*Response`, `error`

Replace performs a full PUT replacement of device id.

```go
func (s *DevicesService) Update(ctx context.Context, id int, in DeviceInput) (Device, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in DeviceInput`
- **Retornos:** `Device`, `*Response`, `error`

Update applies a partial PATCH update to device id.

#### `type DoNotContact` (struct)

```go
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
```

DoNotContact represents a Do Not Contact entry attached to a [Contact].

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the DNC entry identifier.
- `Reason` (`FlexInt`) — tag ``json:"reason"``: Reason is the Mautic DNC reason code (1 = unsubscribed, 2 = bounced, 3 = manual).
- `Comments` (`string`) — tag ``json:"comments"``: Comments holds optional explanatory comments.
- `Channel` (`string`) — tag ``json:"channel"``: Channel is the affected communication channel (e.g. "email", "sms").
- `ChannelID` (`FlexInt`) — tag ``json:"channelId"``: ChannelID is the optional channel entity ID that triggered DNC.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the DNC record was created.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (d *DoNotContact) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type DownloadOptions` (struct)

```go
type DownloadOptions struct {
	// MaxBytes caps the maximum number of bytes written to dst before returning
	// [ErrResponseTooLarge]. Zero uses the client's [WithMaxResponseBytes].
	MaxBytes int64
	// IdleTimeout bounds the maximum pause without receiving a byte during the
	// download. Defaults to the client's [WithTimeout] duration when zero.
	IdleTimeout time.Duration
}
```

DownloadOptions configures streaming downloads such as
[CampaignsService.Export] and [ThemesService.Download].

**Campos:**

- `MaxBytes` (`int64`): MaxBytes caps the maximum number of bytes written to dst before returning
- `IdleTimeout` (`time.Duration`): IdleTimeout bounds the maximum pause without receiving a byte during the

#### `type DynamicContent` (struct)

```go
type DynamicContent struct {
	// ID is the dynamic content identifier.
	ID FlexInt `json:"id"`
	// Name is the dynamic content name.
	Name string `json:"name"`
	// Description is the description.
	Description string `json:"description"`
	// SlotName is the HTML slot identifier.
	SlotName string `json:"slotName"`
	// Content is the HTML content rendered in the slot.
	Content string `json:"content"`
	// IsCampaignBased indicates whether delivery is driven by a campaign.
	IsCampaignBased bool `json:"isCampaignBased"`
	// IsPublished indicates whether the item is published.
	IsPublished bool `json:"isPublished"`
	// Filters holds the dynamic content filter rules.
	Filters ListMap[FilterRule] `json:"filters"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the item was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the item was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DynamicContent represents a Mautic Dynamic Web Content (DWC) item.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the dynamic content identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the dynamic content name.
- `Description` (`string`) — tag ``json:"description"``: Description is the description.
- `SlotName` (`string`) — tag ``json:"slotName"``: SlotName is the HTML slot identifier.
- `Content` (`string`) — tag ``json:"content"``: Content is the HTML content rendered in the slot.
- `IsCampaignBased` (`bool`) — tag ``json:"isCampaignBased"``: IsCampaignBased indicates whether delivery is driven by a campaign.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the item is published.
- `Filters` (`ListMap[FilterRule]`) — tag ``json:"filters"``: Filters holds the dynamic content filter rules.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the asset category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the item was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the item was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (d *DynamicContent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type DynamicContentInput` (struct)

```go
type DynamicContentInput struct {
	// ID is used in batch edit payloads to identify the target item.
	ID *int `json:"id,omitempty"`
	// Name sets the item name.
	Name *string `json:"name,omitempty"`
	// Description sets the description.
	Description *string `json:"description,omitempty"`
	// SlotName sets the slot name.
	SlotName *string `json:"slotName,omitempty"`
	// Content sets the HTML content.
	Content *string `json:"content,omitempty"`
	// IsCampaignBased sets whether it is campaign-based.
	IsCampaignBased *bool `json:"isCampaignBased,omitempty"`
	// IsPublished sets whether it is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Filters sets the filter rules.
	Filters []FilterRule `json:"filters,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

DynamicContentInput holds fields for creating, updating, or replacing a [DynamicContent].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target item.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the item name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the description.
- `SlotName` (`*string`) — tag ``json:"slotName,omitempty"``: SlotName sets the slot name.
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content sets the HTML content.
- `IsCampaignBased` (`*bool`) — tag ``json:"isCampaignBased,omitempty"``: IsCampaignBased sets whether it is campaign-based.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether it is published.
- `Filters` (`[]FilterRule`) — tag ``json:"filters,omitempty"``: Filters sets the filter rules.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type DynamicContentRequest` (struct)

```go
type DynamicContentRequest struct {
	// PageURL is an optional HTTP/HTTPS page URL forwarded as page_url.
	PageURL string
	// Fields holds optional flat publicly updatable contact fields.
	Fields map[string]string
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}
```

DynamicContentRequest configures parameters for [Tracker.DynamicContent]
(GET /dwc/{objectAlias}).

**Campos:**

- `PageURL` (`string`): PageURL is an optional HTTP/HTTPS page URL forwarded as page_url.
- `Fields` (`map[string]string`): Fields holds optional flat publicly updatable contact fields.
- `Visitor` (`VisitorContext`): Visitor holds optional per-visitor IP, User-Agent, and privacy headers.

#### `type DynamicContentResult` (struct)

```go
type DynamicContentResult struct {
	// Found is true on HTTP 200 and false on HTTP 204 No Content.
	Found bool
	// Content is the HTML/text dynamic content returned for the slot.
	Content string
	// ContactID is the numeric Mautic contact ID, or 0 when untracked.
	ContactID int
	// SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
	SessionID Secret
	// DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].
	DeviceID Secret
}
```

DynamicContentResult is the typed response returned by GET /dwc/{objectAlias}.

**Campos:**

- `Found` (`bool`): Found is true on HTTP 200 and false on HTTP 204 No Content.
- `Content` (`string`): Content is the HTML/text dynamic content returned for the slot.
- `ContactID` (`int`): ContactID is the numeric Mautic contact ID, or 0 when untracked.
- `SessionID` (`Secret`): SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
- `DeviceID` (`Secret`): DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].

#### `type DynamicContentsService` (struct)

```go
type DynamicContentsService struct {
	// crud implements the 10 standard dynamic content routes.
	crud entityCRUD[DynamicContent, DynamicContentInput]
}
```

DynamicContentsService provides access to Mautic dynamic content endpoints.

**Métodos:**

```go
func (s *DynamicContentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[DynamicContent, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[DynamicContent, error]`

All returns an iterator over all dynamic content items matching opts.

```go
func (s *DynamicContentsService) BatchCreate(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []DynamicContentInput`
- **Retornos:** `BatchResult[DynamicContent]`, `*Response`, `error`

BatchCreate creates multiple dynamic content items in one request.

```go
func (s *DynamicContentsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[DynamicContent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[DynamicContent]`, `*Response`, `error`

BatchDelete permanently deletes all dynamic content items listed in ids. Never retried automatically.

```go
func (s *DynamicContentsService) BatchReplace(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []DynamicContentInput`
- **Retornos:** `BatchResult[DynamicContent]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple dynamic content items.

```go
func (s *DynamicContentsService) BatchUpdate(ctx context.Context, items []DynamicContentInput) (BatchResult[DynamicContent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []DynamicContentInput`
- **Retornos:** `BatchResult[DynamicContent]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple dynamic content items.

```go
func (s *DynamicContentsService) Create(ctx context.Context, in DynamicContentInput) (DynamicContent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DynamicContentInput`
- **Retornos:** `DynamicContent`, `*Response`, `error`

Create creates a new dynamic content item.

```go
func (s *DynamicContentsService) Delete(ctx context.Context, id int) (DynamicContent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `DynamicContent`, `*Response`, `error`

Delete permanently deletes dynamic content id. Never retried automatically.

```go
func (s *DynamicContentsService) Get(ctx context.Context, id int) (DynamicContent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `DynamicContent`, `*Response`, `error`

Get retrieves a single dynamic content item by ID.

```go
func (s *DynamicContentsService) List(ctx context.Context, opts ListOptions) (Page[DynamicContent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[DynamicContent]`, `*Response`, `error`

List returns a single page of dynamic content items matching opts.

```go
func (s *DynamicContentsService) Replace(ctx context.Context, id int, in DynamicContentInput) (DynamicContent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in DynamicContentInput`
- **Retornos:** `DynamicContent`, `*Response`, `error`

Replace performs a full PUT replacement of dynamic content id.

```go
func (s *DynamicContentsService) Update(ctx context.Context, id int, in DynamicContentInput) (DynamicContent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in DynamicContentInput`
- **Retornos:** `DynamicContent`, `*Response`, `error`

Update applies a partial PATCH update to dynamic content id.

#### `type Email` (struct)

```go
type Email struct {
	// ID is the email identifier.
	ID FlexInt `json:"id"`
	// Name is the internal email name.
	Name string `json:"name"`
	// Subject is the email subject line.
	Subject string `json:"subject"`
	// FromAddress is the sender email address.
	FromAddress string `json:"fromAddress"`
	// FromName is the sender display name.
	FromName string `json:"fromName"`
	// ReplyToAddress is the reply-to email address.
	ReplyToAddress string `json:"replyToAddress"`
	// CustomHTML is the HTML body of the email.
	CustomHTML string `json:"customHtml"`
	// PlainText is the plain-text body of the email.
	PlainText string `json:"plainText"`
	// EmailType is either "template" or "list" (segment broadcast).
	EmailType string `json:"emailType"`
	// Language is the locale code (e.g. "pt_BR", "en").
	Language string `json:"language"`
	// IsPublished indicates whether the email is published.
	IsPublished bool `json:"isPublished"`
	// PublishUp is the scheduled start timestamp.
	PublishUp Timestamp `json:"publishUp"`
	// PublishDown is the scheduled end timestamp.
	PublishDown Timestamp `json:"publishDown"`
	// ReadCount is the number of opens recorded.
	ReadCount FlexInt `json:"readCount"`
	// SentCount is the number of sends recorded.
	SentCount FlexInt `json:"sentCount"`
	// Lists holds target segments attached to the email.
	Lists ListMap[SegmentSummary] `json:"lists"`
	// Category holds the email category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the email was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the email was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Email represents a Mautic email template or segment broadcast email.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the email identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the internal email name.
- `Subject` (`string`) — tag ``json:"subject"``: Subject is the email subject line.
- `FromAddress` (`string`) — tag ``json:"fromAddress"``: FromAddress is the sender email address.
- `FromName` (`string`) — tag ``json:"fromName"``: FromName is the sender display name.
- `ReplyToAddress` (`string`) — tag ``json:"replyToAddress"``: ReplyToAddress is the reply-to email address.
- `CustomHTML` (`string`) — tag ``json:"customHtml"``: CustomHTML is the HTML body of the email.
- `PlainText` (`string`) — tag ``json:"plainText"``: PlainText is the plain-text body of the email.
- `EmailType` (`string`) — tag ``json:"emailType"``: EmailType is either "template" or "list" (segment broadcast).
- `Language` (`string`) — tag ``json:"language"``: Language is the locale code (e.g. "pt_BR", "en").
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the email is published.
- `PublishUp` (`Timestamp`) — tag ``json:"publishUp"``: PublishUp is the scheduled start timestamp.
- `PublishDown` (`Timestamp`) — tag ``json:"publishDown"``: PublishDown is the scheduled end timestamp.
- `ReadCount` (`FlexInt`) — tag ``json:"readCount"``: ReadCount is the number of opens recorded.
- `SentCount` (`FlexInt`) — tag ``json:"sentCount"``: SentCount is the number of sends recorded.
- `Lists` (`ListMap[SegmentSummary]`) — tag ``json:"lists"``: Lists holds target segments attached to the email.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the email category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the email was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the email was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (e *Email) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type EmailInput` (struct)

```go
type EmailInput struct {
	// ID is used in batch edit payloads to identify the target email.
	ID *int `json:"id,omitempty"`
	// Name sets the internal email name.
	Name *string `json:"name,omitempty"`
	// Subject sets the email subject line.
	Subject *string `json:"subject,omitempty"`
	// FromAddress sets the sender email address.
	FromAddress *string `json:"fromAddress,omitempty"`
	// FromName sets the sender display name.
	FromName *string `json:"fromName,omitempty"`
	// ReplyToAddress sets the reply-to email address.
	ReplyToAddress *string `json:"replyToAddress,omitempty"`
	// CustomHTML sets the HTML body.
	CustomHTML *string `json:"customHtml,omitempty"`
	// PlainText sets the plain-text body.
	PlainText *string `json:"plainText,omitempty"`
	// EmailType sets "template" or "list".
	EmailType *string `json:"emailType,omitempty"`
	// Language sets the locale code.
	Language *string `json:"language,omitempty"`
	// IsPublished sets whether the email is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// PublishUp sets the scheduled start timestamp string.
	PublishUp *string `json:"publishUp,omitempty"`
	// PublishDown sets the scheduled end timestamp string.
	PublishDown *string `json:"publishDown,omitempty"`
	// Lists sets target segment IDs for broadcast emails.
	Lists []int `json:"lists,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

EmailInput holds fields for creating, updating, or replacing an [Email].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target email.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the internal email name.
- `Subject` (`*string`) — tag ``json:"subject,omitempty"``: Subject sets the email subject line.
- `FromAddress` (`*string`) — tag ``json:"fromAddress,omitempty"``: FromAddress sets the sender email address.
- `FromName` (`*string`) — tag ``json:"fromName,omitempty"``: FromName sets the sender display name.
- `ReplyToAddress` (`*string`) — tag ``json:"replyToAddress,omitempty"``: ReplyToAddress sets the reply-to email address.
- `CustomHTML` (`*string`) — tag ``json:"customHtml,omitempty"``: CustomHTML sets the HTML body.
- `PlainText` (`*string`) — tag ``json:"plainText,omitempty"``: PlainText sets the plain-text body.
- `EmailType` (`*string`) — tag ``json:"emailType,omitempty"``: EmailType sets "template" or "list".
- `Language` (`*string`) — tag ``json:"language,omitempty"``: Language sets the locale code.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the email is published.
- `PublishUp` (`*string`) — tag ``json:"publishUp,omitempty"``: PublishUp sets the scheduled start timestamp string.
- `PublishDown` (`*string`) — tag ``json:"publishDown,omitempty"``: PublishDown sets the scheduled end timestamp string.
- `Lists` (`[]int`) — tag ``json:"lists,omitempty"``: Lists sets target segment IDs for broadcast emails.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type EmailSendBroadcastResponse` (struct)

```go
type EmailSendBroadcastResponse struct {
	// Success reports whether the broadcast send succeeded.
	Success bool `json:"success"`
	// SentCount is the number of emails queued or sent.
	SentCount FlexInt `json:"sentCount"`
	// FailedRecipients is the number of failed recipient deliveries.
	FailedRecipients FlexInt `json:"failedRecipients"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

EmailSendBroadcastResponse holds the result of sending a segment broadcast email.

**Campos:**

- `Success` (`bool`) — tag ``json:"success"``: Success reports whether the broadcast send succeeded.
- `SentCount` (`FlexInt`) — tag ``json:"sentCount"``: SentCount is the number of emails queued or sent.
- `FailedRecipients` (`FlexInt`) — tag ``json:"failedRecipients"``: FailedRecipients is the number of failed recipient deliveries.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *EmailSendBroadcastResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type EmailSendContactInput` (struct)

```go
type EmailSendContactInput struct {
	// Tokens maps placeholder token keys to replacement values.
	Tokens map[string]string `json:"tokens,omitempty"`
	// AssetAttachments lists asset IDs to attach to the sent email.
	AssetAttachments []int `json:"assetAttachments,omitempty"`
}
```

EmailSendContactInput holds optional tokens and asset attachments when
sending an email to a single contact.

**Campos:**

- `Tokens` (`map[string]string`) — tag ``json:"tokens,omitempty"``: Tokens maps placeholder token keys to replacement values.
- `AssetAttachments` (`[]int`) — tag ``json:"assetAttachments,omitempty"``: AssetAttachments lists asset IDs to attach to the sent email.

#### `type EmailsService` (struct)

```go
type EmailsService struct {
	// crud implements the 10 standard email routes.
	crud entityCRUD[Email, EmailInput]
	// client is the owning HTTP client for custom email routes.
	client *Client
}
```

EmailsService provides access to Mautic email endpoints.

**Métodos:**

```go
func (s *EmailsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Email, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Email, error]`

All returns an iterator over all emails matching opts.

```go
func (s *EmailsService) BatchCreate(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []EmailInput`
- **Retornos:** `BatchResult[Email]`, `*Response`, `error`

BatchCreate creates multiple emails in one request.

```go
func (s *EmailsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Email], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Email]`, `*Response`, `error`

BatchDelete permanently deletes all emails listed in ids. Never retried automatically.

```go
func (s *EmailsService) BatchReplace(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []EmailInput`
- **Retornos:** `BatchResult[Email]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple emails.

```go
func (s *EmailsService) BatchUpdate(ctx context.Context, items []EmailInput) (BatchResult[Email], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []EmailInput`
- **Retornos:** `BatchResult[Email]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple emails.

```go
func (s *EmailsService) Create(ctx context.Context, in EmailInput) (Email, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in EmailInput`
- **Retornos:** `Email`, `*Response`, `error`

Create creates a new email.

```go
func (s *EmailsService) Delete(ctx context.Context, id int) (Email, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Email`, `*Response`, `error`

Delete permanently deletes email id. Never retried automatically.

```go
func (s *EmailsService) Get(ctx context.Context, id int) (Email, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Email`, `*Response`, `error`

Get retrieves a single email by ID.

```go
func (s *EmailsService) List(ctx context.Context, opts ListOptions) (Page[Email], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Email]`, `*Response`, `error`

List returns a single page of emails matching opts.

```go
func (s *EmailsService) RecordReply(ctx context.Context, trackingHash string) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `trackingHash string`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

RecordReply records a reply event for an email identified by trackingHash.

```go
func (s *EmailsService) Replace(ctx context.Context, id int, in EmailInput) (Email, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in EmailInput`
- **Retornos:** `Email`, `*Response`, `error`

Replace performs a full PUT replacement of email id.

WARNING: Mautic PUT clears omitted fields and creates a new email if id does
not exist. Prefer [EmailsService.Update] (PATCH) for partial edits.

```go
func (s *EmailsService) SendBroadcast(ctx context.Context, id int) (EmailSendBroadcastResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `EmailSendBroadcastResponse`, `*Response`, `error`

SendBroadcast triggers a mass broadcast send of segment email id to all
contacts in its attached segments.

WARNING: Triggers a mass email broadcast to real people. Never retried
automatically and returns [*AcceptedWriteError] if the 2xx response cannot
be decoded.

```go
func (s *EmailsService) SendToContact(ctx context.Context, id, leadID int, in *EmailSendContactInput) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `leadID int`, `in *EmailSendContactInput`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

SendToContact sends template email id to contact leadID.

WARNING: Sends a real email to a person. Never retried automatically and
returns [*AcceptedWriteError] if the 2xx response cannot be decoded.

```go
func (s *EmailsService) Update(ctx context.Context, id int, in EmailInput) (Email, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in EmailInput`
- **Retornos:** `Email`, `*Response`, `error`

Update applies a partial PATCH update to email id.

#### `type EntityFields` (struct)

```go
type EntityFields struct {
	// Core holds fields in the "core" group.
	Core map[string]ContactFieldValue `json:"core"`
	// Social holds fields in the "social" group.
	Social map[string]ContactFieldValue `json:"social"`
	// Personal holds fields in the "personal" group.
	Personal map[string]ContactFieldValue `json:"personal"`
	// Professional holds fields in the "professional" group.
	Professional map[string]ContactFieldValue `json:"professional"`
	// All holds the flattened alias-to-value map including instance custom fields.
	All map[string]json.RawMessage `json:"all"`
	// Extra preserves any additional custom field groups.
	Extra map[string]json.RawMessage `json:"-"`
}
```

EntityFields models Mautic's dual-layout fields object returned on Contact
and Company responses (grouped in Core/Social/Personal/Professional and
flattened in All).

**Campos:**

- `Core` (`map[string]ContactFieldValue`) — tag ``json:"core"``: Core holds fields in the "core" group.
- `Social` (`map[string]ContactFieldValue`) — tag ``json:"social"``: Social holds fields in the "social" group.
- `Personal` (`map[string]ContactFieldValue`) — tag ``json:"personal"``: Personal holds fields in the "personal" group.
- `Professional` (`map[string]ContactFieldValue`) — tag ``json:"professional"``: Professional holds fields in the "professional" group.
- `All` (`map[string]json.RawMessage`) — tag ``json:"all"``: All holds the flattened alias-to-value map including instance custom fields.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional custom field groups.

**Métodos:**

```go
func (f EntityFields) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving any unknown groups in
[EntityFields.Extra] without overwriting known fields.

```go
func (f EntityFields) String(alias string) string
```

- **Parâmetros:** `alias string`
- **Retornos:** `string`

String returns the string value for alias if present and encoded as a JSON
string, or the empty string otherwise.

```go
func (f *EntityFields) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown groups and
accepting null or empty PHP arrays [].

```go
func (f EntityFields) Value(alias string) (json.RawMessage, bool)
```

- **Parâmetros:** `alias string`
- **Retornos:** `json.RawMessage`, `bool`

Value returns the raw JSON value for alias from [EntityFields.All], or falls
back to checking the Core group.

#### `type ErrorItem` (struct)

```go
type ErrorItem struct {
	// Code is the machine-readable error code or Mautic error type for this item.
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

- `Code` (`string`): Code is the machine-readable error code or Mautic error type for this item.
- `Description` (`string`): Description is the human-readable description for this item, if provided.
- `Field` (`string`): Field is the input field associated with this error, if provided.

#### `type Field` (struct)

```go
type Field struct {
	// ID is the field identifier.
	ID FlexInt `json:"id"`
	// Label is the display label.
	Label string `json:"label"`
	// Alias is the unique column alias.
	Alias string `json:"alias"`
	// Type is the field data type (text, email, select, boolean, etc.).
	Type string `json:"type"`
	// Group is the field group (core, social, personal, professional).
	Group string `json:"group"`
	// Object is "lead" (contact) or "company".
	Object string `json:"object"`
	// DefaultValue is the default field value string.
	DefaultValue string `json:"defaultValue"`
	// IsPublished indicates whether the field is published.
	IsPublished bool `json:"isPublished"`
	// IsRequired indicates whether the field is required.
	IsRequired bool `json:"isRequired"`
	// IsPubliclyUpdatable indicates whether tracking pixels can update the field.
	IsPubliclyUpdatable bool `json:"isPubliclyUpdatable"`
	// IsUniqueIdentifier indicates whether the field participates in deduplication.
	IsUniqueIdentifier bool `json:"isUniqueIdentifier"`
	// Order is the field display order.
	Order FlexInt `json:"order"`
	// Properties holds raw type-specific properties (such as select options).
	Properties json.RawMessage `json:"properties"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Field represents a Mautic custom contact or company field definition.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the field identifier.
- `Label` (`string`) — tag ``json:"label"``: Label is the display label.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the unique column alias.
- `Type` (`string`) — tag ``json:"type"``: Type is the field data type (text, email, select, boolean, etc.).
- `Group` (`string`) — tag ``json:"group"``: Group is the field group (core, social, personal, professional).
- `Object` (`string`) — tag ``json:"object"``: Object is "lead" (contact) or "company".
- `DefaultValue` (`string`) — tag ``json:"defaultValue"``: DefaultValue is the default field value string.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the field is published.
- `IsRequired` (`bool`) — tag ``json:"isRequired"``: IsRequired indicates whether the field is required.
- `IsPubliclyUpdatable` (`bool`) — tag ``json:"isPubliclyUpdatable"``: IsPubliclyUpdatable indicates whether tracking pixels can update the field.
- `IsUniqueIdentifier` (`bool`) — tag ``json:"isUniqueIdentifier"``: IsUniqueIdentifier indicates whether the field participates in deduplication.
- `Order` (`FlexInt`) — tag ``json:"order"``: Order is the field display order.
- `Properties` (`json.RawMessage`) — tag ``json:"properties"``: Properties holds raw type-specific properties (such as select options).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (f *Field) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type FieldInput` (struct)

```go
type FieldInput struct {
	// ID is used in batch edit payloads to identify the target field.
	ID *int `json:"id,omitempty"`
	// Label sets the field label.
	Label *string `json:"label,omitempty"`
	// Alias sets the field alias.
	Alias *string `json:"alias,omitempty"`
	// Type sets the field data type.
	Type *string `json:"type,omitempty"`
	// Group sets the field group.
	Group *string `json:"group,omitempty"`
	// Object sets the owning object ("lead" or "company").
	Object *string `json:"object,omitempty"`
	// DefaultValue sets the default value.
	DefaultValue *string `json:"defaultValue,omitempty"`
	// IsPublished sets whether the field is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// IsRequired sets whether the field is required.
	IsRequired *bool `json:"isRequired,omitempty"`
	// IsPubliclyUpdatable sets whether the field is publicly updatable.
	IsPubliclyUpdatable *bool `json:"isPubliclyUpdatable,omitempty"`
	// IsUniqueIdentifier sets whether the field is a unique identifier.
	IsUniqueIdentifier *bool `json:"isUniqueIdentifier,omitempty"`
	// Order sets the display order.
	Order *int `json:"order,omitempty"`
	// Properties sets raw type-specific properties.
	Properties json.RawMessage `json:"properties,omitempty"`
}
```

FieldInput holds fields for creating, updating, or replacing a [Field].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target field.
- `Label` (`*string`) — tag ``json:"label,omitempty"``: Label sets the field label.
- `Alias` (`*string`) — tag ``json:"alias,omitempty"``: Alias sets the field alias.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type sets the field data type.
- `Group` (`*string`) — tag ``json:"group,omitempty"``: Group sets the field group.
- `Object` (`*string`) — tag ``json:"object,omitempty"``: Object sets the owning object ("lead" or "company").
- `DefaultValue` (`*string`) — tag ``json:"defaultValue,omitempty"``: DefaultValue sets the default value.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the field is published.
- `IsRequired` (`*bool`) — tag ``json:"isRequired,omitempty"``: IsRequired sets whether the field is required.
- `IsPubliclyUpdatable` (`*bool`) — tag ``json:"isPubliclyUpdatable,omitempty"``: IsPubliclyUpdatable sets whether the field is publicly updatable.
- `IsUniqueIdentifier` (`*bool`) — tag ``json:"isUniqueIdentifier,omitempty"``: IsUniqueIdentifier sets whether the field is a unique identifier.
- `Order` (`*int`) — tag ``json:"order,omitempty"``: Order sets the display order.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties sets raw type-specific properties.

#### `type FieldsService` (struct)

```go
type FieldsService struct {
	// client is the owning HTTP client.
	client *Client
}
```

FieldsService provides access to Mautic custom field endpoints for
[FieldObjectContact] ("contact") and [FieldObjectCompany] ("company").

**Métodos:**

```go
func (s *FieldsService) All(ctx context.Context, object string, opts ListOptions) iter.Seq2[Field, error]
```

- **Parâmetros:** `ctx context.Context`, `object string`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Field, error]`

All returns an iterator over all custom fields for object.

```go
func (s *FieldsService) BatchCreate(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `items []FieldInput`
- **Retornos:** `BatchResult[Field]`, `*Response`, `error`

BatchCreate creates multiple custom fields on object in one request.

```go
func (s *FieldsService) BatchDelete(ctx context.Context, object string, ids []int) (BatchResult[Field], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `ids []int`
- **Retornos:** `BatchResult[Field]`, `*Response`, `error`

BatchDelete permanently deletes custom fields listed in ids on object. Never retried automatically.

```go
func (s *FieldsService) BatchReplace(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `items []FieldInput`
- **Retornos:** `BatchResult[Field]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple custom fields on object.

```go
func (s *FieldsService) BatchUpdate(ctx context.Context, object string, items []FieldInput) (BatchResult[Field], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `items []FieldInput`
- **Retornos:** `BatchResult[Field]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple custom fields on object.

```go
func (s *FieldsService) Create(ctx context.Context, object string, in FieldInput) (Field, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `in FieldInput`
- **Retornos:** `Field`, `*Response`, `error`

Create creates a new custom field on object.

```go
func (s *FieldsService) Delete(ctx context.Context, object string, id int) (Field, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `id int`
- **Retornos:** `Field`, `*Response`, `error`

Delete permanently deletes custom field id on object. Never retried automatically.

```go
func (s *FieldsService) Get(ctx context.Context, object string, id int) (Field, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `id int`
- **Retornos:** `Field`, `*Response`, `error`

Get retrieves a single custom field by object and ID.

```go
func (s *FieldsService) List(ctx context.Context, object string, opts ListOptions) (Page[Field], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `opts ListOptions`
- **Retornos:** `Page[Field]`, `*Response`, `error`

List returns a single page of custom fields for object ("contact" or "company").

```go
func (s *FieldsService) Replace(ctx context.Context, object string, id int, in FieldInput) (Field, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `id int`, `in FieldInput`
- **Retornos:** `Field`, `*Response`, `error`

Replace performs a full PUT replacement of custom field id on object.

WARNING: Mautic PUT clears omitted fields and creates a new record if id
does not exist. Prefer [FieldsService.Update] (PATCH) for partial edits.

```go
func (s *FieldsService) Update(ctx context.Context, object string, id int, in FieldInput) (Field, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `object string`, `id int`, `in FieldInput`
- **Retornos:** `Field`, `*Response`, `error`

Update applies a partial PATCH update to custom field id on object.

#### `type FileEntry` (struct)

```go
type FileEntry struct {
	// Name is the stored filename.
	Name string `json:"name"`
	// Link is the public URL for the uploaded file, when available.
	Link string `json:"link"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FileEntry represents metadata returned after uploading a file to Mautic.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the stored filename.
- `Link` (`string`) — tag ``json:"link"``: Link is the public URL for the uploaded file, when available.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (f *FileEntry) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type FileListResponse` (struct)

```go
type FileListResponse struct {
	// Files lists filenames in the requested directory.
	Files []string `json:"files"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FileListResponse holds file names returned by GET /api/files/{dir}.

**Campos:**

- `Files` (`[]string`) — tag ``json:"files"``: Files lists filenames in the requested directory.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *FileListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type FileUploadResponse` (struct)

```go
type FileUploadResponse struct {
	// File is the uploaded file metadata.
	File FileEntry `json:"file"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FileUploadResponse holds the response from POST /api/files/{dir}/new.

**Campos:**

- `File` (`FileEntry`) — tag ``json:"file"``: File is the uploaded file metadata.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *FileUploadResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type FilesService` (struct)

```go
type FilesService struct {
	// client is the owning HTTP client.
	client *Client
}
```

FilesService provides listing, multipart upload, and deletion for Mautic
file directories ([FileDirImages] and [FileDirAssets]).

**Métodos:**

```go
func (s *FilesService) Delete(ctx context.Context, dir, file string) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dir string`, `file string`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

Delete permanently deletes file from dir. Never retried automatically.

```go
func (s *FilesService) List(ctx context.Context, dir, subDir string) (FileListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dir string`, `subDir string`
- **Retornos:** `FileListResponse`, `*Response`, `error`

List lists filenames inside dir ("images" or "assets"), optionally filtered by subDir.

```go
func (s *FilesService) Upload(ctx context.Context, dir string, in UploadInput) (FileUploadResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dir string`, `in UploadInput`
- **Retornos:** `FileUploadResponse`, `*Response`, `error`

Upload streams a file into dir ("images" or "assets") via multipart/form-data.

#### `type FilterRule` (struct)

```go
type FilterRule struct {
	// Glue combines this rule with the previous one ("and" or "or").
	Glue string `json:"glue,omitempty"`
	// Field is the target contact or company field alias.
	Field string `json:"field,omitempty"`
	// Object is the target entity ("lead" or "company").
	Object string `json:"object,omitempty"`
	// Type is the field data type (e.g. "text", "email", "select", "boolean").
	Type string `json:"type,omitempty"`
	// Operator is the comparison operator (e.g. "=", "!=", "like", "in", "empty").
	Operator string `json:"operator,omitempty"`
	// Filter holds the comparison value, which varies by field type (string, number, list).
	Filter *FlexValue `json:"filter,omitempty"`
	// Display holds an optional human-readable label for the filter value.
	Display string `json:"display,omitempty"`
	// Properties holds filter-type-specific options whose schema varies per
	// Mautic filter type (see Mautic 7.3.0 LeadBundle Segment/Query/Filter).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FilterRule models a Mautic segment or dynamic content filter rule.
Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/LeadBundle/Entity/LeadList.php

**Campos:**

- `Glue` (`string`) — tag ``json:"glue,omitempty"``: Glue combines this rule with the previous one ("and" or "or").
- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the target contact or company field alias.
- `Object` (`string`) — tag ``json:"object,omitempty"``: Object is the target entity ("lead" or "company").
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the field data type (e.g. "text", "email", "select", "boolean").
- `Operator` (`string`) — tag ``json:"operator,omitempty"``: Operator is the comparison operator (e.g. "=", "!=", "like", "in", "empty").
- `Filter` (`*FlexValue`) — tag ``json:"filter,omitempty"``: Filter holds the comparison value, which varies by field type (string, number, list).
- `Display` (`string`) — tag ``json:"display,omitempty"``: Display holds an optional human-readable label for the filter value.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties holds filter-type-specific options whose schema varies per
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (f FilterRule) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [FilterRule.Extra]
without overwriting known fields.

```go
func (f *FilterRule) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type FlexInt` (named)

```go
type FlexInt int
```

FlexInt decodes a JSON integer, quoted numeric string (such as Mautic's
"total": "42"), or null into an int.

**Métodos:**

```go
func (f *FlexInt) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], accepting JSON numbers, quoted
integer strings, empty strings, and null.

#### `type FlexValue` (struct)

```go
type FlexValue struct {
	// Raw holds the preserved JSON bytes of the value, or nil when null/unset.
	Raw json.RawMessage
}
```

FlexValue represents a Mautic JSON value whose wire type varies depending on
field or filter configuration (string, number, boolean, string list, or null).

**Campos:**

- `Raw` (`json.RawMessage`): Raw holds the preserved JSON bytes of the value, or nil when null/unset.

**Construtores:**

```go
func FlexBool(b bool) *FlexValue
```

- **Parâmetros:** `b bool`
- **Retornos:** `*FlexValue`

FlexBool returns a [FlexValue] encoding b as a JSON boolean.

```go
func FlexNumber(n int64) *FlexValue
```

- **Parâmetros:** `n int64`
- **Retornos:** `*FlexValue`

FlexNumber returns a [FlexValue] encoding n as a JSON integer.

```go
func FlexString(s string) *FlexValue
```

- **Parâmetros:** `s string`
- **Retornos:** `*FlexValue`

FlexString returns a [FlexValue] encoding s as a JSON string.

```go
func FlexStrings(values []string) *FlexValue
```

- **Parâmetros:** `values []string`
- **Retornos:** `*FlexValue`

FlexStrings returns a [FlexValue] encoding values as a JSON string array.

**Métodos:**

```go
func (v FlexValue) Bool() (bool, bool)
```

- **Retornos:** `bool`, `bool`

Bool decodes v as a boolean if it holds a JSON boolean.

```go
func (v FlexValue) Int() (int64, bool)
```

- **Retornos:** `int64`, `bool`

Int decodes v as an int64 if it holds a JSON integer or numeric string.

```go
func (v FlexValue) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], emitting null when unset.

```go
func (v FlexValue) String() (string, bool)
```

- **Retornos:** `string`, `bool`

String decodes v as a string if it holds a JSON string.

```go
func (v FlexValue) Strings() ([]string, bool)
```

- **Retornos:** `[]string`, `bool`

Strings decodes v as a string slice if it holds a JSON array of strings.

```go
func (v *FlexValue) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], accepting any JSON value or null.

#### `type FocusItem` (struct)

```go
type FocusItem struct {
	// ID is the focus item identifier.
	ID FlexInt `json:"id"`
	// Name is the focus item name.
	Name string `json:"name"`
	// Description is the description.
	Description string `json:"description"`
	// Type is the focus action type ("form", "notice", "link").
	Type string `json:"type"`
	// Style is the visual style ("bar", "modal", "notification", "page").
	Style string `json:"style"`
	// Website is the target website URL.
	Website string `json:"website"`
	// IsPublished indicates whether the focus item is published.
	IsPublished bool `json:"isPublished"`
	// Properties holds raw JSON visual and behavior configuration.
	Properties json.RawMessage `json:"properties"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the focus item was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the focus item was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FocusItem represents a Mautic Focus widget (bar, modal, notification, or full page).

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the focus item identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the focus item name.
- `Description` (`string`) — tag ``json:"description"``: Description is the description.
- `Type` (`string`) — tag ``json:"type"``: Type is the focus action type ("form", "notice", "link").
- `Style` (`string`) — tag ``json:"style"``: Style is the visual style ("bar", "modal", "notification", "page").
- `Website` (`string`) — tag ``json:"website"``: Website is the target website URL.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the focus item is published.
- `Properties` (`json.RawMessage`) — tag ``json:"properties"``: Properties holds raw JSON visual and behavior configuration.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the asset category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the focus item was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the focus item was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (f *FocusItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type FocusItemInput` (struct)

```go
type FocusItemInput struct {
	// ID is used in batch edit payloads to identify the target focus item.
	ID *int `json:"id,omitempty"`
	// Name sets the focus item name.
	Name *string `json:"name,omitempty"`
	// Description sets the description.
	Description *string `json:"description,omitempty"`
	// Type sets the focus action type.
	Type *string `json:"type,omitempty"`
	// Style sets the visual style.
	Style *string `json:"style,omitempty"`
	// Website sets the target website URL.
	Website *string `json:"website,omitempty"`
	// IsPublished sets whether the item is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Properties sets raw JSON properties.
	Properties json.RawMessage `json:"properties,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

FocusItemInput holds fields for creating, updating, or replacing a [FocusItem].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target focus item.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the focus item name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the description.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type sets the focus action type.
- `Style` (`*string`) — tag ``json:"style,omitempty"``: Style sets the visual style.
- `Website` (`*string`) — tag ``json:"website,omitempty"``: Website sets the target website URL.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the item is published.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties sets raw JSON properties.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type FocusJSResponse` (struct)

```go
type FocusJSResponse struct {
	// JS is the generated JavaScript embed code.
	JS string `json:"js"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FocusJSResponse holds the generated embeddable JavaScript snippet for a [FocusItem].

**Campos:**

- `JS` (`string`) — tag ``json:"js"``: JS is the generated JavaScript embed code.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *FocusJSResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type FocusService` (struct)

```go
type FocusService struct {
	// crud implements the 10 standard focus routes.
	crud entityCRUD[FocusItem, FocusItemInput]
	// client is the owning HTTP client for custom focus routes.
	client *Client
}
```

FocusService provides access to Mautic Focus plugin endpoints.

**Métodos:**

```go
func (s *FocusService) All(ctx context.Context, opts ListOptions) iter.Seq2[FocusItem, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[FocusItem, error]`

All returns an iterator over all focus items matching opts.

```go
func (s *FocusService) BatchCreate(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []FocusItemInput`
- **Retornos:** `BatchResult[FocusItem]`, `*Response`, `error`

BatchCreate creates multiple focus items in one request.

```go
func (s *FocusService) BatchDelete(ctx context.Context, ids []int) (BatchResult[FocusItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[FocusItem]`, `*Response`, `error`

BatchDelete permanently deletes all focus items listed in ids. Never retried automatically.

```go
func (s *FocusService) BatchReplace(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []FocusItemInput`
- **Retornos:** `BatchResult[FocusItem]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple focus items.

```go
func (s *FocusService) BatchUpdate(ctx context.Context, items []FocusItemInput) (BatchResult[FocusItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []FocusItemInput`
- **Retornos:** `BatchResult[FocusItem]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple focus items.

```go
func (s *FocusService) Create(ctx context.Context, in FocusItemInput) (FocusItem, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FocusItemInput`
- **Retornos:** `FocusItem`, `*Response`, `error`

Create creates a new focus item.

```go
func (s *FocusService) Delete(ctx context.Context, id int) (FocusItem, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `FocusItem`, `*Response`, `error`

Delete permanently deletes focus item id. Never retried automatically.

```go
func (s *FocusService) GenerateJS(ctx context.Context, id int) (FocusJSResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `FocusJSResponse`, `*Response`, `error`

GenerateJS generates the embeddable JavaScript snippet for focus item id.

```go
func (s *FocusService) Get(ctx context.Context, id int) (FocusItem, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `FocusItem`, `*Response`, `error`

Get retrieves a single focus item by ID.

```go
func (s *FocusService) List(ctx context.Context, opts ListOptions) (Page[FocusItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[FocusItem]`, `*Response`, `error`

List returns a single page of focus items matching opts.

```go
func (s *FocusService) Replace(ctx context.Context, id int, in FocusItemInput) (FocusItem, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in FocusItemInput`
- **Retornos:** `FocusItem`, `*Response`, `error`

Replace performs a full PUT replacement of focus item id.

```go
func (s *FocusService) Update(ctx context.Context, id int, in FocusItemInput) (FocusItem, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in FocusItemInput`
- **Retornos:** `FocusItem`, `*Response`, `error`

Update applies a partial PATCH update to focus item id.

#### `type Form` (struct)

```go
type Form struct {
	// ID is the form identifier.
	ID FlexInt `json:"id"`
	// Name is the form name.
	Name string `json:"name"`
	// Alias is the form alias.
	Alias string `json:"alias"`
	// Description is the form description.
	Description string `json:"description"`
	// FormType is "standalone" or "campaign".
	FormType string `json:"formType"`
	// IsPublished indicates whether the form is published.
	IsPublished bool `json:"isPublished"`
	// InKioskMode indicates whether tracking cookies are disabled on submission.
	InKioskMode bool `json:"inKioskMode"`
	// RenderStyle indicates whether Mautic renders default CSS styles.
	RenderStyle bool `json:"renderStyle"`
	// PostAction is the post-submit behavior ("return", "redirect", "message").
	PostAction string `json:"postAction"`
	// PostActionProperty is the message text or redirect URL for PostAction.
	PostActionProperty string `json:"postActionProperty"`
	// Fields holds the form field definitions.
	Fields ListMap[FormField] `json:"fields"`
	// Actions holds the form submit action definitions.
	Actions ListMap[FormAction] `json:"actions"`
	// Category holds the form category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the form was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the form was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Form represents a Mautic form.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the form identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the form name.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the form alias.
- `Description` (`string`) — tag ``json:"description"``: Description is the form description.
- `FormType` (`string`) — tag ``json:"formType"``: FormType is "standalone" or "campaign".
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the form is published.
- `InKioskMode` (`bool`) — tag ``json:"inKioskMode"``: InKioskMode indicates whether tracking cookies are disabled on submission.
- `RenderStyle` (`bool`) — tag ``json:"renderStyle"``: RenderStyle indicates whether Mautic renders default CSS styles.
- `PostAction` (`string`) — tag ``json:"postAction"``: PostAction is the post-submit behavior ("return", "redirect", "message").
- `PostActionProperty` (`string`) — tag ``json:"postActionProperty"``: PostActionProperty is the message text or redirect URL for PostAction.
- `Fields` (`ListMap[FormField]`) — tag ``json:"fields"``: Fields holds the form field definitions.
- `Actions` (`ListMap[FormAction]`) — tag ``json:"actions"``: Actions holds the form submit action definitions.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the form category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the form was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the form was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (f *Form) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type FormAction` (struct)

```go
type FormAction struct {
	// ID is the action identifier.
	ID FlexInt `json:"id,omitempty"`
	// Name is the action display name.
	Name string `json:"name,omitempty"`
	// Description is the action description.
	Description string `json:"description,omitempty"`
	// Type is the Mautic form action type key (e.g. "email.send.lead").
	Type string `json:"type,omitempty"`
	// Order is the execution order.
	Order FlexInt `json:"order,omitempty"`
	// Properties holds action-type-specific configuration whose schema varies
	// per action plugin (see Mautic 7.3.0 FormBundle/Entity/Action.php).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FormAction models a submit action attached to a Mautic [Form].
Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/FormBundle/Entity/Action.php

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id,omitempty"``: ID is the action identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the action display name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the action description.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the Mautic form action type key (e.g. "email.send.lead").
- `Order` (`FlexInt`) — tag ``json:"order,omitempty"``: Order is the execution order.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties holds action-type-specific configuration whose schema varies
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (a FormAction) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [FormAction.Extra]
without overwriting known fields.

```go
func (a *FormAction) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type FormField` (struct)

```go
type FormField struct {
	// ID is the field identifier.
	ID FlexInt `json:"id,omitempty"`
	// Label is the visible field label.
	Label string `json:"label,omitempty"`
	// ShowLabel controls whether the label is rendered on the form.
	ShowLabel *bool `json:"showLabel,omitempty"`
	// Alias is the unique field alias within the form.
	Alias string `json:"alias,omitempty"`
	// Type is the form field type (text, email, select, checkboxgrp, button, etc.).
	Type string `json:"type,omitempty"`
	// DefaultValue is the default field value.
	DefaultValue string `json:"defaultValue,omitempty"`
	// IsRequired indicates whether submission requires a value.
	IsRequired *bool `json:"isRequired,omitempty"`
	// ValidationMessage is the custom validation error message.
	ValidationMessage string `json:"validationMessage,omitempty"`
	// HelpMessage is the optional helper text shown under the field.
	HelpMessage string `json:"helpMessage,omitempty"`
	// Order is the field display order.
	Order FlexInt `json:"order,omitempty"`
	// SaveResult controls whether submitted values are stored.
	SaveResult *bool `json:"saveResult,omitempty"`
	// IsAutoFill controls whether known contact values auto-fill the field.
	IsAutoFill *bool `json:"isAutoFill,omitempty"`
	// MappedObject is the target entity ("contact" or "company") for field mapping.
	MappedObject string `json:"mappedObject,omitempty"`
	// MappedField is the target contact or company field alias.
	MappedField string `json:"mappedField,omitempty"`
	// Properties holds field-type-specific options whose schema varies by field
	// type (see Mautic 7.3.0 FormBundle/Form/Type).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FormField models a field definition inside a Mautic [Form].
Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/FormBundle/Entity/Field.php

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id,omitempty"``: ID is the field identifier.
- `Label` (`string`) — tag ``json:"label,omitempty"``: Label is the visible field label.
- `ShowLabel` (`*bool`) — tag ``json:"showLabel,omitempty"``: ShowLabel controls whether the label is rendered on the form.
- `Alias` (`string`) — tag ``json:"alias,omitempty"``: Alias is the unique field alias within the form.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the form field type (text, email, select, checkboxgrp, button, etc.).
- `DefaultValue` (`string`) — tag ``json:"defaultValue,omitempty"``: DefaultValue is the default field value.
- `IsRequired` (`*bool`) — tag ``json:"isRequired,omitempty"``: IsRequired indicates whether submission requires a value.
- `ValidationMessage` (`string`) — tag ``json:"validationMessage,omitempty"``: ValidationMessage is the custom validation error message.
- `HelpMessage` (`string`) — tag ``json:"helpMessage,omitempty"``: HelpMessage is the optional helper text shown under the field.
- `Order` (`FlexInt`) — tag ``json:"order,omitempty"``: Order is the field display order.
- `SaveResult` (`*bool`) — tag ``json:"saveResult,omitempty"``: SaveResult controls whether submitted values are stored.
- `IsAutoFill` (`*bool`) — tag ``json:"isAutoFill,omitempty"``: IsAutoFill controls whether known contact values auto-fill the field.
- `MappedObject` (`string`) — tag ``json:"mappedObject,omitempty"``: MappedObject is the target entity ("contact" or "company") for field mapping.
- `MappedField` (`string`) — tag ``json:"mappedField,omitempty"``: MappedField is the target contact or company field alias.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties holds field-type-specific options whose schema varies by field
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (f FormField) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [FormField.Extra]
without overwriting known fields.

```go
func (f *FormField) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type FormInput` (struct)

```go
type FormInput struct {
	// ID is used in batch edit payloads to identify the target form.
	ID *int `json:"id,omitempty"`
	// Name sets the form name.
	Name *string `json:"name,omitempty"`
	// Alias sets the form alias.
	Alias *string `json:"alias,omitempty"`
	// Description sets the form description.
	Description *string `json:"description,omitempty"`
	// FormType sets "standalone" or "campaign".
	FormType *string `json:"formType,omitempty"`
	// IsPublished sets whether the form is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// InKioskMode sets whether kiosk mode is enabled.
	InKioskMode *bool `json:"inKioskMode,omitempty"`
	// RenderStyle sets whether default styles are rendered.
	RenderStyle *bool `json:"renderStyle,omitempty"`
	// PostAction sets the post-submit behavior.
	PostAction *string `json:"postAction,omitempty"`
	// PostActionProperty sets the post-submit message or redirect URL.
	PostActionProperty *string `json:"postActionProperty,omitempty"`
	// Fields sets the form field definitions.
	Fields []FormField `json:"fields,omitempty"`
	// Actions sets the form action definitions.
	Actions []FormAction `json:"actions,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

FormInput holds fields for creating, updating, or replacing a [Form].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target form.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the form name.
- `Alias` (`*string`) — tag ``json:"alias,omitempty"``: Alias sets the form alias.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the form description.
- `FormType` (`*string`) — tag ``json:"formType,omitempty"``: FormType sets "standalone" or "campaign".
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the form is published.
- `InKioskMode` (`*bool`) — tag ``json:"inKioskMode,omitempty"``: InKioskMode sets whether kiosk mode is enabled.
- `RenderStyle` (`*bool`) — tag ``json:"renderStyle,omitempty"``: RenderStyle sets whether default styles are rendered.
- `PostAction` (`*string`) — tag ``json:"postAction,omitempty"``: PostAction sets the post-submit behavior.
- `PostActionProperty` (`*string`) — tag ``json:"postActionProperty,omitempty"``: PostActionProperty sets the post-submit message or redirect URL.
- `Fields` (`[]FormField`) — tag ``json:"fields,omitempty"``: Fields sets the form field definitions.
- `Actions` (`[]FormAction`) — tag ``json:"actions,omitempty"``: Actions sets the form action definitions.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type FormRefInput` (struct)

```go
type FormRefInput struct {
	// ID is the form identifier.
	ID int `json:"id"`
}
```

FormRefInput references an existing form by ID in campaign payloads.

**Campos:**

- `ID` (`int`) — tag ``json:"id"``: ID is the form identifier.

#### `type FormSubmission` (struct)

```go
type FormSubmission struct {
	// ID is the submission identifier.
	ID FlexInt `json:"id"`
	// DateSubmitted is when the form was submitted.
	DateSubmitted Timestamp `json:"dateSubmitted"`
	// Referer is the referring page URL.
	Referer string `json:"referer"`
	// Form holds the submitted form summary.
	Form *FormSummary `json:"form"`
	// Lead holds the submitting contact summary.
	Lead *ContactSummary `json:"lead"`
	// IPAddress holds the submitter IP address record.
	IPAddress *IPAddress `json:"ipAddress"`
	// Results holds the submitted field values keyed by field alias.
	Results FormSubmissionResults `json:"results"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FormSubmission represents a recorded submission for a Mautic [Form].

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the submission identifier.
- `DateSubmitted` (`Timestamp`) — tag ``json:"dateSubmitted"``: DateSubmitted is when the form was submitted.
- `Referer` (`string`) — tag ``json:"referer"``: Referer is the referring page URL.
- `Form` (`*FormSummary`) — tag ``json:"form"``: Form holds the submitted form summary.
- `Lead` (`*ContactSummary`) — tag ``json:"lead"``: Lead holds the submitting contact summary.
- `IPAddress` (`*IPAddress`) — tag ``json:"ipAddress"``: IPAddress holds the submitter IP address record.
- `Results` (`FormSubmissionResults`) — tag ``json:"results"``: Results holds the submitted field values keyed by field alias.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (s *FormSubmission) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type FormSubmissionResults` (named)

```go
type FormSubmissionResults map[string]FlexValue
```

FormSubmissionResults maps submitted form field aliases to their [FlexValue]
values, tolerating null and empty PHP arrays ([]).

**Métodos:**

```go
func (r *FormSubmissionResults) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], accepting JSON objects, null, and [].

#### `type FormSummary` (struct)

```go
type FormSummary struct {
	// ID is the form identifier.
	ID FlexInt `json:"id"`
	// Name is the form name.
	Name string `json:"name"`
	// Alias is the form alias.
	Alias string `json:"alias"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FormSummary represents an embedded Mautic form reference on campaigns and
form submissions.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the form identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the form name.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the form alias.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (f FormSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [FormSummary.Extra].

```go
func (f *FormSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type FormsService` (struct)

```go
type FormsService struct {
	// crud implements the 10 standard form routes.
	crud entityCRUD[Form, FormInput]
	// client is the owning HTTP client for custom form routes.
	client *Client
}
```

FormsService provides access to Mautic form endpoints.

**Métodos:**

```go
func (s *FormsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Form, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Form, error]`

All returns an iterator over all forms matching opts.

```go
func (s *FormsService) BatchCreate(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []FormInput`
- **Retornos:** `BatchResult[Form]`, `*Response`, `error`

BatchCreate creates multiple forms in one request.

```go
func (s *FormsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Form], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Form]`, `*Response`, `error`

BatchDelete permanently deletes all forms listed in ids. Never retried automatically.

```go
func (s *FormsService) BatchReplace(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []FormInput`
- **Retornos:** `BatchResult[Form]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple forms.

```go
func (s *FormsService) BatchUpdate(ctx context.Context, items []FormInput) (BatchResult[Form], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []FormInput`
- **Retornos:** `BatchResult[Form]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple forms.

```go
func (s *FormsService) Create(ctx context.Context, in FormInput) (Form, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FormInput`
- **Retornos:** `Form`, `*Response`, `error`

Create creates a new form.

```go
func (s *FormsService) Delete(ctx context.Context, id int) (Form, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Form`, `*Response`, `error`

Delete permanently deletes form id. Never retried automatically.

```go
func (s *FormsService) DeleteActions(ctx context.Context, formID int, actionIDs []int) (Form, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `formID int`, `actionIDs []int`
- **Retornos:** `Form`, `*Response`, `error`

DeleteActions permanently removes the specified actionIDs from formID.
Never retried automatically.

```go
func (s *FormsService) DeleteFields(ctx context.Context, formID int, fieldIDs []int) (Form, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `formID int`, `fieldIDs []int`
- **Retornos:** `Form`, `*Response`, `error`

DeleteFields permanently removes the specified fieldIDs from formID.
Never retried automatically.

```go
func (s *FormsService) Get(ctx context.Context, id int) (Form, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Form`, `*Response`, `error`

Get retrieves a single form by ID.

```go
func (s *FormsService) GetSubmission(ctx context.Context, formID, submissionID int) (FormSubmission, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `formID int`, `submissionID int`
- **Retornos:** `FormSubmission`, `*Response`, `error`

GetSubmission retrieves a single submission by formID and submissionID.

```go
func (s *FormsService) List(ctx context.Context, opts ListOptions) (Page[Form], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Form]`, `*Response`, `error`

List returns a single page of forms matching opts.

```go
func (s *FormsService) ListSubmissions(ctx context.Context, formID int, opts ListOptions) (Page[FormSubmission], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `formID int`, `opts ListOptions`
- **Retornos:** `Page[FormSubmission]`, `*Response`, `error`

ListSubmissions lists submissions recorded for formID.

```go
func (s *FormsService) ListSubmissionsByContact(ctx context.Context, formID, contactID int, opts ListOptions) (Page[FormSubmission], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `formID int`, `contactID int`, `opts ListOptions`
- **Retornos:** `Page[FormSubmission]`, `*Response`, `error`

ListSubmissionsByContact lists submissions made by contactID for formID.

```go
func (s *FormsService) Replace(ctx context.Context, id int, in FormInput) (Form, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in FormInput`
- **Retornos:** `Form`, `*Response`, `error`

Replace performs a full PUT replacement of form id.

WARNING: Mautic PUT clears omitted fields and creates a new form if id does
not exist. Prefer [FormsService.Update] (PATCH) for partial edits.

```go
func (s *FormsService) Update(ctx context.Context, id int, in FormInput) (Form, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in FormInput`
- **Retornos:** `Form`, `*Response`, `error`

Update applies a partial PATCH update to form id.

#### `type IPAddress` (struct)

```go
type IPAddress struct {
	// ID is the IP address record identifier.
	ID FlexInt `json:"id"`
	// IPAddress is the IPv4 or IPv6 address string.
	IPAddress string `json:"ipAddress"`
	// IPDetails holds optional geolocation or ISP lookup data returned by Mautic.
	IPDetails json.RawMessage `json:"ipDetails"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

IPAddress represents a tracked IP address record returned on contacts and
form submissions.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the IP address record identifier.
- `IPAddress` (`string`) — tag ``json:"ipAddress"``: IPAddress is the IPv4 or IPv6 address string.
- `IPDetails` (`json.RawMessage`) — tag ``json:"ipDetails"``: IPDetails holds optional geolocation or ISP lookup data returned by Mautic.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (ip IPAddress) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [IPAddress.Extra].

```go
func (ip *IPAddress) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type IdentifyRequest` (struct)

```go
type IdentifyRequest struct {
	// PageURL is the HTTP/HTTPS page URL associated with the identification (required).
	PageURL string
	// PageTitle is an optional page title.
	PageTitle string
	// Email is a convenience shortcut for the "email" publicly updatable field.
	Email string
	// FirstName is a convenience shortcut for the "firstname" publicly updatable field.
	FirstName string
	// LastName is a convenience shortcut for the "lastname" publicly updatable field.
	LastName string
	// Tags is a list of tags to add or remove (prefix "-" removes).
	Tags []string
	// Fields holds additional flat publicly updatable contact fields.
	Fields map[string]string
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}
```

IdentifyRequest identifies or updates a tracked visitor using Mautic fields
configured as "publicly updatable" via POST /mtc/event.

**Campos:**

- `PageURL` (`string`): PageURL is the HTTP/HTTPS page URL associated with the identification (required).
- `PageTitle` (`string`): PageTitle is an optional page title.
- `Email` (`string`): Email is a convenience shortcut for the "email" publicly updatable field.
- `FirstName` (`string`): FirstName is a convenience shortcut for the "firstname" publicly updatable field.
- `LastName` (`string`): LastName is a convenience shortcut for the "lastname" publicly updatable field.
- `Tags` (`[]string`): Tags is a list of tags to add or remove (prefix "-" removes).
- `Fields` (`map[string]string`): Fields holds additional flat publicly updatable contact fields.
- `Visitor` (`VisitorContext`): Visitor holds optional per-visitor IP, User-Agent, and privacy headers.

#### `type LandingPage` (struct)

```go
type LandingPage struct {
	// ID is the page identifier.
	ID FlexInt `json:"id"`
	// Title is the page title.
	Title string `json:"title"`
	// Alias is the URL slug.
	Alias string `json:"alias"`
	// CustomHTML is the page HTML body.
	CustomHTML string `json:"customHtml"`
	// Template is the theme template name.
	Template string `json:"template"`
	// Language is the locale code.
	Language string `json:"language"`
	// IsPublished indicates whether the page is published.
	IsPublished bool `json:"isPublished"`
	// Hits is the total page view count.
	Hits FlexInt `json:"hits"`
	// UniqueHits is the unique visitor view count.
	UniqueHits FlexInt `json:"uniqueHits"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the page was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the page was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

LandingPage represents a Mautic landing page.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the page identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the page title.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the URL slug.
- `CustomHTML` (`string`) — tag ``json:"customHtml"``: CustomHTML is the page HTML body.
- `Template` (`string`) — tag ``json:"template"``: Template is the theme template name.
- `Language` (`string`) — tag ``json:"language"``: Language is the locale code.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the page is published.
- `Hits` (`FlexInt`) — tag ``json:"hits"``: Hits is the total page view count.
- `UniqueHits` (`FlexInt`) — tag ``json:"uniqueHits"``: UniqueHits is the unique visitor view count.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the asset category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the page was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the page was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (p *LandingPage) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type LandingPageInput` (struct)

```go
type LandingPageInput struct {
	// ID is used in batch edit payloads to identify the target page.
	ID *int `json:"id,omitempty"`
	// Title sets the page title.
	Title *string `json:"title,omitempty"`
	// Alias sets the URL slug.
	Alias *string `json:"alias,omitempty"`
	// CustomHTML sets the HTML content.
	CustomHTML *string `json:"customHtml,omitempty"`
	// Template sets the theme template name.
	Template *string `json:"template,omitempty"`
	// Language sets the locale code.
	Language *string `json:"language,omitempty"`
	// IsPublished sets whether the page is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

LandingPageInput holds fields for creating, updating, or replacing a [LandingPage].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target page.
- `Title` (`*string`) — tag ``json:"title,omitempty"``: Title sets the page title.
- `Alias` (`*string`) — tag ``json:"alias,omitempty"``: Alias sets the URL slug.
- `CustomHTML` (`*string`) — tag ``json:"customHtml,omitempty"``: CustomHTML sets the HTML content.
- `Template` (`*string`) — tag ``json:"template,omitempty"``: Template sets the theme template name.
- `Language` (`*string`) — tag ``json:"language,omitempty"``: Language sets the locale code.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the page is published.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type ListMap` (named)

```go
type ListMap[T any] []T
```

ListMap decodes Mautic v1 collection values that PHP serializes either as a
JSON object keyed by entity ID ({"12": {...}, "2": {...}}), a JSON array
([...]), an empty array ([]), or null. When decoding an object, keys are
sorted numerically if all keys parse as integers, or lexicographically
otherwise, guaranteeing deterministic iteration order.

**Métodos:**

```go
func (l *ListMap[T]) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler].

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// Search is a Mautic search expression (for example, "email:user@example.com").
	Search string
	// Start is the zero-based row offset for pagination.
	Start int
	// Limit is the maximum number of items requested per page. Zero uses the
	// Mautic server default.
	Limit int
	// OrderBy is the column name used to sort results (for example, "date_modified").
	OrderBy string
	// OrderByDir is the sort direction ([OrderAsc] or [OrderDesc]).
	OrderByDir string
	// PublishedOnly filters results to published entities when set.
	PublishedOnly *bool
	// Minimal requests compact entity representations when set.
	Minimal *bool
	// Extra carries optional additional query parameters for endpoint-specific filters.
	Extra url.Values
}
```

ListOptions configures offset pagination, search, sorting, and filtering for
Mautic REST API v1 list endpoints.

**Campos:**

- `Search` (`string`): Search is a Mautic search expression (for example, "email:user@example.com").
- `Start` (`int`): Start is the zero-based row offset for pagination.
- `Limit` (`int`): Limit is the maximum number of items requested per page. Zero uses the
- `OrderBy` (`string`): OrderBy is the column name used to sort results (for example, "date_modified").
- `OrderByDir` (`string`): OrderByDir is the sort direction ([OrderAsc] or [OrderDesc]).
- `PublishedOnly` (`*bool`): PublishedOnly filters results to published entities when set.
- `Minimal` (`*bool`): Minimal requests compact entity representations when set.
- `Extra` (`url.Values`): Extra carries optional additional query parameters for endpoint-specific filters.

#### `type MarketingMessage` (struct)

```go
type MarketingMessage struct {
	// ID is the marketing message identifier.
	ID FlexInt `json:"id"`
	// Name is the message name.
	Name string `json:"name"`
	// Description is the message description.
	Description string `json:"description"`
	// IsPublished indicates whether the message is published.
	IsPublished bool `json:"isPublished"`
	// Channels holds the channel bindings for this marketing message.
	Channels ListMap[MarketingMessageChannel] `json:"channels"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the message was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the message was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MarketingMessage represents a Mautic multi-channel marketing message.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the marketing message identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the message name.
- `Description` (`string`) — tag ``json:"description"``: Description is the message description.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the message is published.
- `Channels` (`ListMap[MarketingMessageChannel]`) — tag ``json:"channels"``: Channels holds the channel bindings for this marketing message.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the asset category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the message was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the message was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (m *MarketingMessage) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type MarketingMessageChannel` (struct)

```go
type MarketingMessageChannel struct {
	// ID is the channel binding identifier.
	ID FlexInt `json:"id,omitempty"`
	// Channel is the channel name (e.g. "email", "sms", "notification").
	Channel string `json:"channel,omitempty"`
	// ChannelID is the ID of the bound channel entity (e.g. email ID or SMS ID).
	ChannelID FlexInt `json:"channelId,omitempty"`
	// IsEnabled indicates whether this channel is active on the marketing message.
	IsEnabled *bool `json:"isEnabled,omitempty"`
	// Properties holds channel-specific configuration whose schema varies per
	// channel plugin (see Mautic 7.3.0 ChannelBundle/Entity/Channel.php).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MarketingMessageChannel models a channel binding on a Mautic [MarketingMessage].
Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/ChannelBundle/Entity/Channel.php

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id,omitempty"``: ID is the channel binding identifier.
- `Channel` (`string`) — tag ``json:"channel,omitempty"``: Channel is the channel name (e.g. "email", "sms", "notification").
- `ChannelID` (`FlexInt`) — tag ``json:"channelId,omitempty"``: ChannelID is the ID of the bound channel entity (e.g. email ID or SMS ID).
- `IsEnabled` (`*bool`) — tag ``json:"isEnabled,omitempty"``: IsEnabled indicates whether this channel is active on the marketing message.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties holds channel-specific configuration whose schema varies per
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (c MarketingMessageChannel) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving
[MarketingMessageChannel.Extra] without overwriting known fields.

```go
func (c *MarketingMessageChannel) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type MarketingMessageInput` (struct)

```go
type MarketingMessageInput struct {
	// ID is used in batch edit payloads to identify the target message.
	ID *int `json:"id,omitempty"`
	// Name sets the message name.
	Name *string `json:"name,omitempty"`
	// Description sets the description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the message is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Channels sets the channel bindings for this marketing message.
	Channels []MarketingMessageChannel `json:"channels,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

MarketingMessageInput holds fields for creating, updating, or replacing a [MarketingMessage].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target message.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the message name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the description.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the message is published.
- `Channels` (`[]MarketingMessageChannel`) — tag ``json:"channels,omitempty"``: Channels sets the channel bindings for this marketing message.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type MessagesService` (struct)

```go
type MessagesService struct {
	// crud implements the 10 standard marketing message routes.
	crud entityCRUD[MarketingMessage, MarketingMessageInput]
}
```

MessagesService provides access to Mautic marketing message endpoints.

**Métodos:**

```go
func (s *MessagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[MarketingMessage, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[MarketingMessage, error]`

All returns an iterator over all marketing messages matching opts.

```go
func (s *MessagesService) BatchCreate(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []MarketingMessageInput`
- **Retornos:** `BatchResult[MarketingMessage]`, `*Response`, `error`

BatchCreate creates multiple marketing messages in one request.

```go
func (s *MessagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[MarketingMessage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[MarketingMessage]`, `*Response`, `error`

BatchDelete permanently deletes all marketing messages listed in ids. Never retried automatically.

```go
func (s *MessagesService) BatchReplace(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []MarketingMessageInput`
- **Retornos:** `BatchResult[MarketingMessage]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple marketing messages.

```go
func (s *MessagesService) BatchUpdate(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []MarketingMessageInput`
- **Retornos:** `BatchResult[MarketingMessage]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple marketing messages.

```go
func (s *MessagesService) Create(ctx context.Context, in MarketingMessageInput) (MarketingMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MarketingMessageInput`
- **Retornos:** `MarketingMessage`, `*Response`, `error`

Create creates a new marketing message.

```go
func (s *MessagesService) Delete(ctx context.Context, id int) (MarketingMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `MarketingMessage`, `*Response`, `error`

Delete permanently deletes marketing message id. Never retried automatically.

```go
func (s *MessagesService) Get(ctx context.Context, id int) (MarketingMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `MarketingMessage`, `*Response`, `error`

Get retrieves a single marketing message by ID.

```go
func (s *MessagesService) List(ctx context.Context, opts ListOptions) (Page[MarketingMessage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[MarketingMessage]`, `*Response`, `error`

List returns a single page of marketing messages matching opts.

```go
func (s *MessagesService) Replace(ctx context.Context, id int, in MarketingMessageInput) (MarketingMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in MarketingMessageInput`
- **Retornos:** `MarketingMessage`, `*Response`, `error`

Replace performs a full PUT replacement of marketing message id.

```go
func (s *MessagesService) Update(ctx context.Context, id int, in MarketingMessageInput) (MarketingMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in MarketingMessageInput`
- **Retornos:** `MarketingMessage`, `*Response`, `error`

Update applies a partial PATCH update to marketing message id.

#### `type Note` (struct)

```go
type Note struct {
	// ID is the note identifier.
	ID FlexInt `json:"id"`
	// Lead holds the owning contact summary.
	Lead *ContactSummary `json:"lead"`
	// Type is the note type (general, email, call, meeting).
	Type string `json:"type"`
	// Text is the note body content.
	Text string `json:"text"`
	// DateTime is the note event timestamp.
	DateTime Timestamp `json:"dateTime"`
	// DateAdded is when the note was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the note was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Note represents a note attached to a Mautic contact.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the note identifier.
- `Lead` (`*ContactSummary`) — tag ``json:"lead"``: Lead holds the owning contact summary.
- `Type` (`string`) — tag ``json:"type"``: Type is the note type (general, email, call, meeting).
- `Text` (`string`) — tag ``json:"text"``: Text is the note body content.
- `DateTime` (`Timestamp`) — tag ``json:"dateTime"``: DateTime is the note event timestamp.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the note was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the note was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (n *Note) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type NoteInput` (struct)

```go
type NoteInput struct {
	// ID is used in batch edit payloads to identify the target note.
	ID *int `json:"id,omitempty"`
	// Lead sets the owning contact ID.
	Lead *int `json:"lead,omitempty"`
	// Type sets the note type.
	Type *string `json:"type,omitempty"`
	// Text sets the note body.
	Text *string `json:"text,omitempty"`
	// DateTime sets the note timestamp string.
	DateTime *string `json:"dateTime,omitempty"`
}
```

NoteInput holds fields for creating, updating, or replacing a [Note].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target note.
- `Lead` (`*int`) — tag ``json:"lead,omitempty"``: Lead sets the owning contact ID.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type sets the note type.
- `Text` (`*string`) — tag ``json:"text,omitempty"``: Text sets the note body.
- `DateTime` (`*string`) — tag ``json:"dateTime,omitempty"``: DateTime sets the note timestamp string.

#### `type NotesService` (struct)

```go
type NotesService struct {
	// crud implements the 10 standard note routes.
	crud entityCRUD[Note, NoteInput]
}
```

NotesService provides access to Mautic note endpoints.

**Métodos:**

```go
func (s *NotesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Note, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Note, error]`

All returns an iterator over all notes matching opts.

```go
func (s *NotesService) BatchCreate(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []NoteInput`
- **Retornos:** `BatchResult[Note]`, `*Response`, `error`

BatchCreate creates multiple notes in one request.

```go
func (s *NotesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Note], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Note]`, `*Response`, `error`

BatchDelete permanently deletes all notes listed in ids. Never retried automatically.

```go
func (s *NotesService) BatchReplace(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []NoteInput`
- **Retornos:** `BatchResult[Note]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple notes.

```go
func (s *NotesService) BatchUpdate(ctx context.Context, items []NoteInput) (BatchResult[Note], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []NoteInput`
- **Retornos:** `BatchResult[Note]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple notes.

```go
func (s *NotesService) Create(ctx context.Context, in NoteInput) (Note, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in NoteInput`
- **Retornos:** `Note`, `*Response`, `error`

Create creates a new note.

```go
func (s *NotesService) Delete(ctx context.Context, id int) (Note, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Note`, `*Response`, `error`

Delete permanently deletes note id. Never retried automatically.

```go
func (s *NotesService) Get(ctx context.Context, id int) (Note, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Note`, `*Response`, `error`

Get retrieves a single note by ID.

```go
func (s *NotesService) List(ctx context.Context, opts ListOptions) (Page[Note], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Note]`, `*Response`, `error`

List returns a single page of notes matching opts.

```go
func (s *NotesService) Replace(ctx context.Context, id int, in NoteInput) (Note, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in NoteInput`
- **Retornos:** `Note`, `*Response`, `error`

Replace performs a full PUT replacement of note id.

```go
func (s *NotesService) Update(ctx context.Context, id int, in NoteInput) (Note, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in NoteInput`
- **Retornos:** `Note`, `*Response`, `error`

Update applies a partial PATCH update to note id.

#### `type Notification` (struct)

```go
type Notification struct {
	// ID is the notification identifier.
	ID FlexInt `json:"id"`
	// Name is the internal name.
	Name string `json:"name"`
	// Heading is the notification headline.
	Heading string `json:"heading"`
	// Message is the notification body text.
	Message string `json:"message"`
	// URL is the click-through URL.
	URL string `json:"url"`
	// Button is the optional action button label.
	Button string `json:"button"`
	// NotificationType is "template" or "list".
	NotificationType string `json:"notificationType"`
	// IsPublished indicates whether the notification is published.
	IsPublished bool `json:"isPublished"`
	// SentCount is the number of notifications sent.
	SentCount FlexInt `json:"sentCount"`
	// ReadCount is the number of notifications read.
	ReadCount FlexInt `json:"readCount"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the notification was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the notification was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Notification represents a Mautic web or mobile push notification.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the notification identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the internal name.
- `Heading` (`string`) — tag ``json:"heading"``: Heading is the notification headline.
- `Message` (`string`) — tag ``json:"message"``: Message is the notification body text.
- `URL` (`string`) — tag ``json:"url"``: URL is the click-through URL.
- `Button` (`string`) — tag ``json:"button"``: Button is the optional action button label.
- `NotificationType` (`string`) — tag ``json:"notificationType"``: NotificationType is "template" or "list".
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the notification is published.
- `SentCount` (`FlexInt`) — tag ``json:"sentCount"``: SentCount is the number of notifications sent.
- `ReadCount` (`FlexInt`) — tag ``json:"readCount"``: ReadCount is the number of notifications read.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the asset category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the notification was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the notification was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (n *Notification) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type NotificationInput` (struct)

```go
type NotificationInput struct {
	// ID is used in batch edit payloads to identify the target notification.
	ID *int `json:"id,omitempty"`
	// Name sets the internal name.
	Name *string `json:"name,omitempty"`
	// Heading sets the headline.
	Heading *string `json:"heading,omitempty"`
	// Message sets the body text.
	Message *string `json:"message,omitempty"`
	// URL sets the click-through URL.
	URL *string `json:"url,omitempty"`
	// Button sets the action button label.
	Button *string `json:"button,omitempty"`
	// NotificationType sets "template" or "list".
	NotificationType *string `json:"notificationType,omitempty"`
	// IsPublished sets whether the notification is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

NotificationInput holds fields for creating, updating, or replacing a [Notification].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target notification.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the internal name.
- `Heading` (`*string`) — tag ``json:"heading,omitempty"``: Heading sets the headline.
- `Message` (`*string`) — tag ``json:"message,omitempty"``: Message sets the body text.
- `URL` (`*string`) — tag ``json:"url,omitempty"``: URL sets the click-through URL.
- `Button` (`*string`) — tag ``json:"button,omitempty"``: Button sets the action button label.
- `NotificationType` (`*string`) — tag ``json:"notificationType,omitempty"``: NotificationType sets "template" or "list".
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the notification is published.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type NotificationsService` (struct)

```go
type NotificationsService struct {
	// crud implements the 10 standard notification routes.
	crud entityCRUD[Notification, NotificationInput]
}
```

NotificationsService provides access to Mautic push notification endpoints.

**Métodos:**

```go
func (s *NotificationsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Notification, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Notification, error]`

All returns an iterator over all notifications matching opts.

```go
func (s *NotificationsService) BatchCreate(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []NotificationInput`
- **Retornos:** `BatchResult[Notification]`, `*Response`, `error`

BatchCreate creates multiple notifications in one request.

```go
func (s *NotificationsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Notification], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Notification]`, `*Response`, `error`

BatchDelete permanently deletes all notifications listed in ids. Never retried automatically.

```go
func (s *NotificationsService) BatchReplace(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []NotificationInput`
- **Retornos:** `BatchResult[Notification]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple notifications.

```go
func (s *NotificationsService) BatchUpdate(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []NotificationInput`
- **Retornos:** `BatchResult[Notification]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple notifications.

```go
func (s *NotificationsService) Create(ctx context.Context, in NotificationInput) (Notification, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in NotificationInput`
- **Retornos:** `Notification`, `*Response`, `error`

Create creates a new notification.

```go
func (s *NotificationsService) Delete(ctx context.Context, id int) (Notification, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Notification`, `*Response`, `error`

Delete permanently deletes notification id. Never retried automatically.

```go
func (s *NotificationsService) Get(ctx context.Context, id int) (Notification, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Notification`, `*Response`, `error`

Get retrieves a single notification by ID.

```go
func (s *NotificationsService) List(ctx context.Context, opts ListOptions) (Page[Notification], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Notification]`, `*Response`, `error`

List returns a single page of notifications matching opts.

```go
func (s *NotificationsService) Replace(ctx context.Context, id int, in NotificationInput) (Notification, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in NotificationInput`
- **Retornos:** `Notification`, `*Response`, `error`

Replace performs a full PUT replacement of notification id.

```go
func (s *NotificationsService) Update(ctx context.Context, id int, in NotificationInput) (Notification, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in NotificationInput`
- **Retornos:** `Notification`, `*Response`, `error`

Update applies a partial PATCH update to notification id.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client] created by [NewClient] or [NewClientFromEnv].

**Construtores:**

```go
func WithAllowInsecureHTTP() Option
```

- **Retornos:** `Option`

WithAllowInsecureHTTP allows plain HTTP base URLs on non-loopback hosts
(for example, private internal networks). By default only HTTPS and loopback
HTTP are permitted.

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

WithBaseURL sets the Mautic instance base URL (for example,
"https://mautic.example.com" or "https://example.com/mautic"). A trailing
slash or trailing "/api" segment is normalized automatically. Only HTTPS URLs
are accepted unless the host is loopback (localhost, 127.0.0.0/8, ::1) or
[WithAllowInsecureHTTP] is enabled. Userinfo, query strings, and fragments
are rejected.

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

WithRetry configures the [RetryPolicy] used for transient failures on safe,
idempotent read requests. Write operations and side-effect endpoints are
never retried automatically.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the per-attempt timeout covering request transmission and
response body reading. For streaming uploads and downloads, it also acts as
the default idle timeout when no per-call idle timeout is supplied.

```go
func WithUserAgent(ua string) Option
```

- **Parâmetros:** `ua string`
- **Retornos:** `Option`

WithUserAgent overrides the default User-Agent header ("mautic-sdk-go/<Version>").

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Total is the total number of matching items reported by Mautic.
	Total int
	// Items contains the resources returned in this page, in deterministic order.
	Items []T
}
```

Page holds a single offset-paginated page of items returned by a Mautic REST
API v1 list endpoint.

**Campos:**

- `Total` (`int`): Total is the total number of matching items reported by Mautic.
- `Items` (`[]T`): Items contains the resources returned in this page, in deterministic order.

#### `type PageViewEvent` (struct)

```go
type PageViewEvent struct {
	// PageURL is the full HTTP/HTTPS URL of the visited page (required).
	PageURL string
	// PageTitle is the page title (page_title).
	PageTitle string
	// PageLanguage is the visitor's BCP 47 language tag (page_language, e.g. "pt-BR").
	PageLanguage string
	// PreferredLocale is the Mautic locale (preferred_locale, e.g. "pt_BR").
	PreferredLocale string
	// PageReferrer is the referring host or URL (page_referrer).
	PageReferrer string
	// Counter is the sequential page view counter (counter).
	Counter *int
	// TimezoneOffset is the UTC offset in minutes (timezone_offset).
	TimezoneOffset *int
	// Timezone is the IANA timezone name (timezone, e.g. "America/Sao_Paulo").
	Timezone string
	// Resolution is the screen resolution (resolution, e.g. "1920x1080").
	Resolution string
	// Platform is the operating system name (platform, e.g. "Linux").
	Platform string
	// DoNotTrack is the explicit do_not_track boolean parameter.
	DoNotTrack *bool
	// Tags is a list of Mautic contact tags to add or remove (prefix "-" removes).
	Tags []string
	// Clickthrough is the Mautic clickthrough token (ct), if present.
	Clickthrough string
	// Fields holds flat key/value pairs for Mautic contact fields marked as
	// "publicly updatable" (for example, "email", "firstname", "lastname").
	Fields map[string]string
	// UseEncodedData encodes the payload in Mautic's legacy "d" parameter format
	// (PHP serialize + base64) when calling [Tracker.TrackPixel].
	UseEncodedData bool
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}
```

PageViewEvent describes a typed page view or event sent to POST /mtc/event
or GET /mtracking.gif.

**Campos:**

- `PageURL` (`string`): PageURL is the full HTTP/HTTPS URL of the visited page (required).
- `PageTitle` (`string`): PageTitle is the page title (page_title).
- `PageLanguage` (`string`): PageLanguage is the visitor's BCP 47 language tag (page_language, e.g. "pt-BR").
- `PreferredLocale` (`string`): PreferredLocale is the Mautic locale (preferred_locale, e.g. "pt_BR").
- `PageReferrer` (`string`): PageReferrer is the referring host or URL (page_referrer).
- `Counter` (`*int`): Counter is the sequential page view counter (counter).
- `TimezoneOffset` (`*int`): TimezoneOffset is the UTC offset in minutes (timezone_offset).
- `Timezone` (`string`): Timezone is the IANA timezone name (timezone, e.g. "America/Sao_Paulo").
- `Resolution` (`string`): Resolution is the screen resolution (resolution, e.g. "1920x1080").
- `Platform` (`string`): Platform is the operating system name (platform, e.g. "Linux").
- `DoNotTrack` (`*bool`): DoNotTrack is the explicit do_not_track boolean parameter.
- `Tags` (`[]string`): Tags is a list of Mautic contact tags to add or remove (prefix "-" removes).
- `Clickthrough` (`string`): Clickthrough is the Mautic clickthrough token (ct), if present.
- `Fields` (`map[string]string`): Fields holds flat key/value pairs for Mautic contact fields marked as
- `UseEncodedData` (`bool`): UseEncodedData encodes the payload in Mautic's legacy "d" parameter format
- `Visitor` (`VisitorContext`): Visitor holds optional per-visitor IP, User-Agent, and privacy headers.

#### `type PagesService` (struct)

```go
type PagesService struct {
	// crud implements the 10 standard page routes.
	crud entityCRUD[LandingPage, LandingPageInput]
}
```

PagesService provides access to Mautic landing page endpoints.

**Métodos:**

```go
func (s *PagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[LandingPage, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[LandingPage, error]`

All returns an iterator over all landing pages matching opts.

```go
func (s *PagesService) BatchCreate(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []LandingPageInput`
- **Retornos:** `BatchResult[LandingPage]`, `*Response`, `error`

BatchCreate creates multiple landing pages in one request.

```go
func (s *PagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[LandingPage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[LandingPage]`, `*Response`, `error`

BatchDelete permanently deletes all landing pages listed in ids. Never retried automatically.

```go
func (s *PagesService) BatchReplace(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []LandingPageInput`
- **Retornos:** `BatchResult[LandingPage]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple landing pages.

```go
func (s *PagesService) BatchUpdate(ctx context.Context, items []LandingPageInput) (BatchResult[LandingPage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []LandingPageInput`
- **Retornos:** `BatchResult[LandingPage]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple landing pages.

```go
func (s *PagesService) Create(ctx context.Context, in LandingPageInput) (LandingPage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LandingPageInput`
- **Retornos:** `LandingPage`, `*Response`, `error`

Create creates a new landing page.

```go
func (s *PagesService) Delete(ctx context.Context, id int) (LandingPage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `LandingPage`, `*Response`, `error`

Delete permanently deletes landing page id. Never retried automatically.

```go
func (s *PagesService) Get(ctx context.Context, id int) (LandingPage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `LandingPage`, `*Response`, `error`

Get retrieves a single landing page by ID.

```go
func (s *PagesService) List(ctx context.Context, opts ListOptions) (Page[LandingPage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[LandingPage]`, `*Response`, `error`

List returns a single page of landing pages matching opts.

```go
func (s *PagesService) Replace(ctx context.Context, id int, in LandingPageInput) (LandingPage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in LandingPageInput`
- **Retornos:** `LandingPage`, `*Response`, `error`

Replace performs a full PUT replacement of landing page id.

```go
func (s *PagesService) Update(ctx context.Context, id int, in LandingPageInput) (LandingPage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in LandingPageInput`
- **Retornos:** `LandingPage`, `*Response`, `error`

Update applies a partial PATCH update to landing page id.

#### `type PermissionCheckInput` (struct)

```go
type PermissionCheckInput struct {
	// Permissions is the list of Mautic permission strings (e.g. "lead:leads:viewown").
	Permissions []string `json:"permissions"`
}
```

PermissionCheckInput holds permission keys to evaluate for a user.

**Campos:**

- `Permissions` (`[]string`) — tag ``json:"permissions"``: Permissions is the list of Mautic permission strings (e.g. "lead:leads:viewown").

#### `type PermissionCheckResponse` (struct)

```go
type PermissionCheckResponse struct {
	// Permissions maps each requested permission string to true or false.
	Permissions map[string]bool `json:"permissions"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PermissionCheckResponse holds the boolean permission evaluation results.

**Campos:**

- `Permissions` (`map[string]bool`) — tag ``json:"permissions"``: Permissions maps each requested permission string to true or false.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *PermissionCheckResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type PointAction` (struct)

```go
type PointAction struct {
	// ID is the point action identifier.
	ID FlexInt `json:"id"`
	// Name is the point action name.
	Name string `json:"name"`
	// Description is the point action description.
	Description string `json:"description"`
	// Type is the Mautic action type key (e.g. "email.open").
	Type string `json:"type"`
	// Delta is the number of points added or subtracted.
	Delta FlexInt `json:"delta"`
	// IsPublished indicates whether the action is published.
	IsPublished bool `json:"isPublished"`
	// Repeatable indicates whether the action can award points multiple times.
	Repeatable bool `json:"repeatable"`
	// Properties holds raw type-specific properties.
	Properties json.RawMessage `json:"properties"`
	// Category holds the point action category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// Group holds the point group summary, if assigned.
	Group *PointGroupSummary `json:"group"`
	// DateAdded is when the action was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the action was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PointAction represents a Mautic point scoring action.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the point action identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the point action name.
- `Description` (`string`) — tag ``json:"description"``: Description is the point action description.
- `Type` (`string`) — tag ``json:"type"``: Type is the Mautic action type key (e.g. "email.open").
- `Delta` (`FlexInt`) — tag ``json:"delta"``: Delta is the number of points added or subtracted.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the action is published.
- `Repeatable` (`bool`) — tag ``json:"repeatable"``: Repeatable indicates whether the action can award points multiple times.
- `Properties` (`json.RawMessage`) — tag ``json:"properties"``: Properties holds raw type-specific properties.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the point action category summary, if assigned.
- `Group` (`*PointGroupSummary`) — tag ``json:"group"``: Group holds the point group summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the action was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the action was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (p *PointAction) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type PointActionInput` (struct)

```go
type PointActionInput struct {
	// ID is used in batch edit payloads to identify the target point action.
	ID *int `json:"id,omitempty"`
	// Name sets the point action name.
	Name *string `json:"name,omitempty"`
	// Description sets the point action description.
	Description *string `json:"description,omitempty"`
	// Type sets the Mautic action type key.
	Type *string `json:"type,omitempty"`
	// Delta sets the point delta.
	Delta *int `json:"delta,omitempty"`
	// IsPublished sets whether the action is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Repeatable sets whether the action is repeatable.
	Repeatable *bool `json:"repeatable,omitempty"`
	// Properties sets raw type-specific properties.
	Properties json.RawMessage `json:"properties,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
	// Group sets the point group ID.
	Group *int `json:"group,omitempty"`
}
```

PointActionInput holds fields for creating, updating, or replacing a [PointAction].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target point action.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the point action name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the point action description.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type sets the Mautic action type key.
- `Delta` (`*int`) — tag ``json:"delta,omitempty"``: Delta sets the point delta.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the action is published.
- `Repeatable` (`*bool`) — tag ``json:"repeatable,omitempty"``: Repeatable sets whether the action is repeatable.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties sets raw type-specific properties.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.
- `Group` (`*int`) — tag ``json:"group,omitempty"``: Group sets the point group ID.

#### `type PointGroup` (struct)

```go
type PointGroup struct {
	// ID is the point group identifier.
	ID FlexInt `json:"id"`
	// Name is the point group name.
	Name string `json:"name"`
	// Description is the point group description.
	Description string `json:"description"`
	// IsPublished indicates whether the point group is published.
	IsPublished bool `json:"isPublished"`
	// DateAdded is when the point group was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the point group was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PointGroup represents a Mautic multi-score point group.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the point group identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the point group name.
- `Description` (`string`) — tag ``json:"description"``: Description is the point group description.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the point group is published.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the point group was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the point group was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (g *PointGroup) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type PointGroupInput` (struct)

```go
type PointGroupInput struct {
	// ID is used in batch edit payloads to identify the target point group.
	ID *int `json:"id,omitempty"`
	// Name sets the point group name.
	Name *string `json:"name,omitempty"`
	// Description sets the point group description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the point group is published.
	IsPublished *bool `json:"isPublished,omitempty"`
}
```

PointGroupInput holds fields for creating, updating, or replacing a [PointGroup].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target point group.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the point group name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the point group description.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the point group is published.

#### `type PointGroupScore` (struct)

```go
type PointGroupScore struct {
	// Score is the numeric score value.
	Score FlexInt `json:"score"`
	// Group is the associated point group.
	Group PointGroup `json:"group"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PointGroupScore represents a contact's score in a specific [PointGroup].

**Campos:**

- `Score` (`FlexInt`) — tag ``json:"score"``: Score is the numeric score value.
- `Group` (`PointGroup`) — tag ``json:"group"``: Group is the associated point group.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (s *PointGroupScore) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type PointGroupSummary` (struct)

```go
type PointGroupSummary struct {
	// ID is the point group identifier.
	ID FlexInt `json:"id"`
	// Name is the point group name.
	Name string `json:"name"`
	// Description is the point group description.
	Description string `json:"description"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PointGroupSummary represents an embedded Mautic point group reference.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the point group identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the point group name.
- `Description` (`string`) — tag ``json:"description"``: Description is the point group description.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (g PointGroupSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [PointGroupSummary.Extra].

```go
func (g *PointGroupSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type PointGroupsService` (struct)

```go
type PointGroupsService struct {
	// crud implements the 10 standard point group routes.
	crud entityCRUD[PointGroup, PointGroupInput]
}
```

PointGroupsService provides access to Mautic point group endpoints.

**Métodos:**

```go
func (s *PointGroupsService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointGroup, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[PointGroup, error]`

All returns an iterator over all point groups matching opts.

```go
func (s *PointGroupsService) BatchCreate(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointGroupInput`
- **Retornos:** `BatchResult[PointGroup]`, `*Response`, `error`

BatchCreate creates multiple point groups in one request.

```go
func (s *PointGroupsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointGroup], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[PointGroup]`, `*Response`, `error`

BatchDelete permanently deletes all point groups listed in ids. Never retried automatically.

```go
func (s *PointGroupsService) BatchReplace(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointGroupInput`
- **Retornos:** `BatchResult[PointGroup]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple point groups.

```go
func (s *PointGroupsService) BatchUpdate(ctx context.Context, items []PointGroupInput) (BatchResult[PointGroup], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointGroupInput`
- **Retornos:** `BatchResult[PointGroup]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple point groups.

```go
func (s *PointGroupsService) Create(ctx context.Context, in PointGroupInput) (PointGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PointGroupInput`
- **Retornos:** `PointGroup`, `*Response`, `error`

Create creates a new point group.

```go
func (s *PointGroupsService) Delete(ctx context.Context, id int) (PointGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `PointGroup`, `*Response`, `error`

Delete permanently deletes point group id. Never retried automatically.

```go
func (s *PointGroupsService) Get(ctx context.Context, id int) (PointGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `PointGroup`, `*Response`, `error`

Get retrieves a single point group by ID.

```go
func (s *PointGroupsService) List(ctx context.Context, opts ListOptions) (Page[PointGroup], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[PointGroup]`, `*Response`, `error`

List returns a single page of point groups matching opts.

```go
func (s *PointGroupsService) Replace(ctx context.Context, id int, in PointGroupInput) (PointGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PointGroupInput`
- **Retornos:** `PointGroup`, `*Response`, `error`

Replace performs a full PUT replacement of point group id.

WARNING: Mautic PUT clears omitted fields and creates a new record if id
does not exist. Prefer [PointGroupsService.Update] (PATCH) for partial edits.

```go
func (s *PointGroupsService) Update(ctx context.Context, id int, in PointGroupInput) (PointGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PointGroupInput`
- **Retornos:** `PointGroup`, `*Response`, `error`

Update applies a partial PATCH update to point group id.

#### `type PointInsight` (struct)

```go
type PointInsight struct {
	// ID is the point insight identifier.
	ID FlexInt `json:"id"`
	// Name is the point insight name.
	Name string `json:"name"`
	// Description is the point insight description.
	Description string `json:"description"`
	// IsPublished indicates whether the point insight is published.
	IsPublished bool `json:"isPublished"`
	// DateAdded is when the insight was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the insight was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PointInsight represents a Mautic point insight resource.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the point insight identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the point insight name.
- `Description` (`string`) — tag ``json:"description"``: Description is the point insight description.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the point insight is published.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the insight was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the insight was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (p *PointInsight) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type PointInsightInput` (struct)

```go
type PointInsightInput struct {
	// ID is used in batch edit payloads to identify the target point insight.
	ID *int `json:"id,omitempty"`
	// Name sets the point insight name.
	Name *string `json:"name,omitempty"`
	// Description sets the point insight description.
	Description *string `json:"description,omitempty"`
	// IsPublished sets whether the point insight is published.
	IsPublished *bool `json:"isPublished,omitempty"`
}
```

PointInsightInput holds fields for creating, updating, or replacing a [PointInsight].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target point insight.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the point insight name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the point insight description.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the point insight is published.

#### `type PointInsightsService` (struct)

```go
type PointInsightsService struct {
	// crud implements the 10 standard point insight routes.
	crud entityCRUD[PointInsight, PointInsightInput]
}
```

PointInsightsService provides access to Mautic point insight endpoints.

**Métodos:**

```go
func (s *PointInsightsService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointInsight, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[PointInsight, error]`

All returns an iterator over all point insights matching opts.

```go
func (s *PointInsightsService) BatchCreate(ctx context.Context, items []PointInsightInput) (BatchResult[PointInsight], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointInsightInput`
- **Retornos:** `BatchResult[PointInsight]`, `*Response`, `error`

BatchCreate creates multiple point insights in one request.

```go
func (s *PointInsightsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointInsight], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[PointInsight]`, `*Response`, `error`

BatchDelete permanently deletes all point insights listed in ids. Never retried automatically.

```go
func (s *PointInsightsService) BatchReplace(ctx context.Context, items []PointInsightInput) (BatchResult[PointInsight], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointInsightInput`
- **Retornos:** `BatchResult[PointInsight]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple point insights.

```go
func (s *PointInsightsService) BatchUpdate(ctx context.Context, items []PointInsightInput) (BatchResult[PointInsight], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointInsightInput`
- **Retornos:** `BatchResult[PointInsight]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple point insights.

```go
func (s *PointInsightsService) Create(ctx context.Context, in PointInsightInput) (PointInsight, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PointInsightInput`
- **Retornos:** `PointInsight`, `*Response`, `error`

Create creates a new point insight.

```go
func (s *PointInsightsService) Delete(ctx context.Context, id int) (PointInsight, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `PointInsight`, `*Response`, `error`

Delete permanently deletes point insight id. Never retried automatically.

```go
func (s *PointInsightsService) Get(ctx context.Context, id int) (PointInsight, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `PointInsight`, `*Response`, `error`

Get retrieves a single point insight by ID.

```go
func (s *PointInsightsService) List(ctx context.Context, opts ListOptions) (Page[PointInsight], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[PointInsight]`, `*Response`, `error`

List returns a single page of point insights matching opts.

```go
func (s *PointInsightsService) Replace(ctx context.Context, id int, in PointInsightInput) (PointInsight, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PointInsightInput`
- **Retornos:** `PointInsight`, `*Response`, `error`

Replace performs a full PUT replacement of point insight id.

```go
func (s *PointInsightsService) Update(ctx context.Context, id int, in PointInsightInput) (PointInsight, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PointInsightInput`
- **Retornos:** `PointInsight`, `*Response`, `error`

Update applies a partial PATCH update to point insight id.

#### `type PointTrigger` (struct)

```go
type PointTrigger struct {
	// ID is the point trigger identifier.
	ID FlexInt `json:"id"`
	// Name is the trigger name.
	Name string `json:"name"`
	// Description is the trigger description.
	Description string `json:"description"`
	// Points is the minimum point threshold that fires the trigger.
	Points FlexInt `json:"points"`
	// Color is the contact badge color assigned when triggered.
	Color string `json:"color"`
	// TriggerExistingLeads indicates whether existing contacts matching the threshold are triggered.
	TriggerExistingLeads bool `json:"triggerExistingLeads"`
	// IsPublished indicates whether the trigger is published.
	IsPublished bool `json:"isPublished"`
	// Events holds the trigger event definitions.
	Events ListMap[PointTriggerEvent] `json:"events"`
	// Category holds the point trigger category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// Group holds the point group summary, if assigned.
	Group *PointGroupSummary `json:"group"`
	// DateAdded is when the trigger was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the trigger was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PointTrigger represents a Mautic point threshold trigger.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the point trigger identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the trigger name.
- `Description` (`string`) — tag ``json:"description"``: Description is the trigger description.
- `Points` (`FlexInt`) — tag ``json:"points"``: Points is the minimum point threshold that fires the trigger.
- `Color` (`string`) — tag ``json:"color"``: Color is the contact badge color assigned when triggered.
- `TriggerExistingLeads` (`bool`) — tag ``json:"triggerExistingLeads"``: TriggerExistingLeads indicates whether existing contacts matching the threshold are triggered.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the trigger is published.
- `Events` (`ListMap[PointTriggerEvent]`) — tag ``json:"events"``: Events holds the trigger event definitions.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the point trigger category summary, if assigned.
- `Group` (`*PointGroupSummary`) — tag ``json:"group"``: Group holds the point group summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the trigger was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the trigger was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (p *PointTrigger) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type PointTriggerEvent` (struct)

```go
type PointTriggerEvent struct {
	// ID is the trigger event identifier.
	ID FlexInt `json:"id,omitempty"`
	// Name is the trigger event name.
	Name string `json:"name,omitempty"`
	// Description is the trigger event description.
	Description string `json:"description,omitempty"`
	// Type is the Mautic trigger event type key (e.g. "email.send").
	Type string `json:"type,omitempty"`
	// Order is the execution order.
	Order FlexInt `json:"order,omitempty"`
	// Properties holds event-type-specific configuration whose schema varies per
	// trigger event type (see Mautic 7.3.0 PointBundle/Entity/TriggerEvent.php).
	Properties json.RawMessage `json:"properties,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PointTriggerEvent models an event attached to a Mautic [PointTrigger].
Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/PointBundle/Entity/TriggerEvent.php

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id,omitempty"``: ID is the trigger event identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the trigger event name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the trigger event description.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the Mautic trigger event type key (e.g. "email.send").
- `Order` (`FlexInt`) — tag ``json:"order,omitempty"``: Order is the execution order.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties holds event-type-specific configuration whose schema varies per
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (e PointTriggerEvent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [PointTriggerEvent.Extra]
without overwriting known fields.

```go
func (e *PointTriggerEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type PointTriggerInput` (struct)

```go
type PointTriggerInput struct {
	// ID is used in batch edit payloads to identify the target trigger.
	ID *int `json:"id,omitempty"`
	// Name sets the trigger name.
	Name *string `json:"name,omitempty"`
	// Description sets the trigger description.
	Description *string `json:"description,omitempty"`
	// Points sets the threshold score.
	Points *int `json:"points,omitempty"`
	// Color sets the badge color hex code.
	Color *string `json:"color,omitempty"`
	// TriggerExistingLeads sets whether existing leads should be triggered.
	TriggerExistingLeads *bool `json:"triggerExistingLeads,omitempty"`
	// IsPublished sets whether the trigger is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Events sets the trigger event definitions.
	Events []PointTriggerEvent `json:"events,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
	// Group sets the point group ID.
	Group *int `json:"group,omitempty"`
}
```

PointTriggerInput holds fields for creating, updating, or replacing a [PointTrigger].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target trigger.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the trigger name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the trigger description.
- `Points` (`*int`) — tag ``json:"points,omitempty"``: Points sets the threshold score.
- `Color` (`*string`) — tag ``json:"color,omitempty"``: Color sets the badge color hex code.
- `TriggerExistingLeads` (`*bool`) — tag ``json:"triggerExistingLeads,omitempty"``: TriggerExistingLeads sets whether existing leads should be triggered.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the trigger is published.
- `Events` (`[]PointTriggerEvent`) — tag ``json:"events,omitempty"``: Events sets the trigger event definitions.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.
- `Group` (`*int`) — tag ``json:"group,omitempty"``: Group sets the point group ID.

#### `type PointTriggersService` (struct)

```go
type PointTriggersService struct {
	// crud implements the 10 standard point trigger routes.
	crud entityCRUD[PointTrigger, PointTriggerInput]
	// client is the owning HTTP client for custom point trigger routes.
	client *Client
}
```

PointTriggersService provides access to Mautic point trigger endpoints.

**Métodos:**

```go
func (s *PointTriggersService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointTrigger, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[PointTrigger, error]`

All returns an iterator over all point triggers matching opts.

```go
func (s *PointTriggersService) BatchCreate(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointTriggerInput`
- **Retornos:** `BatchResult[PointTrigger]`, `*Response`, `error`

BatchCreate creates multiple point triggers in one request.

```go
func (s *PointTriggersService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointTrigger], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[PointTrigger]`, `*Response`, `error`

BatchDelete permanently deletes all point triggers listed in ids. Never retried automatically.

```go
func (s *PointTriggersService) BatchReplace(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointTriggerInput`
- **Retornos:** `BatchResult[PointTrigger]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple point triggers.

```go
func (s *PointTriggersService) BatchUpdate(ctx context.Context, items []PointTriggerInput) (BatchResult[PointTrigger], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointTriggerInput`
- **Retornos:** `BatchResult[PointTrigger]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple point triggers.

```go
func (s *PointTriggersService) Create(ctx context.Context, in PointTriggerInput) (PointTrigger, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PointTriggerInput`
- **Retornos:** `PointTrigger`, `*Response`, `error`

Create creates a new point trigger.

```go
func (s *PointTriggersService) Delete(ctx context.Context, id int) (PointTrigger, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `PointTrigger`, `*Response`, `error`

Delete permanently deletes point trigger id. Never retried automatically.

```go
func (s *PointTriggersService) DeleteEvents(ctx context.Context, triggerID int, eventIDs []int) (PointTrigger, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `triggerID int`, `eventIDs []int`
- **Retornos:** `PointTrigger`, `*Response`, `error`

DeleteEvents permanently deletes eventIDs from point trigger triggerID.
Never retried automatically.

```go
func (s *PointTriggersService) EventTypes(ctx context.Context) (TypesMapResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `TypesMapResponse`, `*Response`, `error`

EventTypes lists available point trigger event types.

```go
func (s *PointTriggersService) Get(ctx context.Context, id int) (PointTrigger, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `PointTrigger`, `*Response`, `error`

Get retrieves a single point trigger by ID.

```go
func (s *PointTriggersService) List(ctx context.Context, opts ListOptions) (Page[PointTrigger], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[PointTrigger]`, `*Response`, `error`

List returns a single page of point triggers matching opts.

```go
func (s *PointTriggersService) Replace(ctx context.Context, id int, in PointTriggerInput) (PointTrigger, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PointTriggerInput`
- **Retornos:** `PointTrigger`, `*Response`, `error`

Replace performs a full PUT replacement of point trigger id.

WARNING: Mautic PUT clears omitted fields and creates a new record if id
does not exist. Prefer [PointTriggersService.Update] (PATCH) for partial edits.

```go
func (s *PointTriggersService) Update(ctx context.Context, id int, in PointTriggerInput) (PointTrigger, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PointTriggerInput`
- **Retornos:** `PointTrigger`, `*Response`, `error`

Update applies a partial PATCH update to point trigger id.

#### `type PointsAdjustInput` (struct)

```go
type PointsAdjustInput struct {
	// EventName is the label recorded in the contact's point history.
	EventName *string `json:"eventName,omitempty"`
	// ActionName is the action description recorded in the point history.
	ActionName *string `json:"actionName,omitempty"`
}
```

PointsAdjustInput holds optional event metadata when adjusting contact points.

**Campos:**

- `EventName` (`*string`) — tag ``json:"eventName,omitempty"``: EventName is the label recorded in the contact's point history.
- `ActionName` (`*string`) — tag ``json:"actionName,omitempty"``: ActionName is the action description recorded in the point history.

#### `type PointsService` (struct)

```go
type PointsService struct {
	// crud implements the 10 standard point action routes.
	crud entityCRUD[PointAction, PointActionInput]
	// client is the owning HTTP client for custom point routes.
	client *Client
}
```

PointsService provides access to Mautic point action endpoints.

**Métodos:**

```go
func (s *PointsService) ActionTypes(ctx context.Context) (TypesMapResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `TypesMapResponse`, `*Response`, `error`

ActionTypes lists the available point action types in the Mautic instance.

```go
func (s *PointsService) All(ctx context.Context, opts ListOptions) iter.Seq2[PointAction, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[PointAction, error]`

All returns an iterator over all point actions matching opts.

```go
func (s *PointsService) BatchCreate(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointActionInput`
- **Retornos:** `BatchResult[PointAction]`, `*Response`, `error`

BatchCreate creates multiple point actions in one request.

```go
func (s *PointsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[PointAction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[PointAction]`, `*Response`, `error`

BatchDelete permanently deletes all point actions listed in ids. Never retried automatically.

```go
func (s *PointsService) BatchReplace(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointActionInput`
- **Retornos:** `BatchResult[PointAction]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple point actions.

```go
func (s *PointsService) BatchUpdate(ctx context.Context, items []PointActionInput) (BatchResult[PointAction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []PointActionInput`
- **Retornos:** `BatchResult[PointAction]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple point actions.

```go
func (s *PointsService) Create(ctx context.Context, in PointActionInput) (PointAction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PointActionInput`
- **Retornos:** `PointAction`, `*Response`, `error`

Create creates a new point action.

```go
func (s *PointsService) Delete(ctx context.Context, id int) (PointAction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `PointAction`, `*Response`, `error`

Delete permanently deletes point action id. Never retried automatically.

```go
func (s *PointsService) Get(ctx context.Context, id int) (PointAction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `PointAction`, `*Response`, `error`

Get retrieves a single point action by ID.

```go
func (s *PointsService) List(ctx context.Context, opts ListOptions) (Page[PointAction], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[PointAction]`, `*Response`, `error`

List returns a single page of point actions matching opts.

```go
func (s *PointsService) Replace(ctx context.Context, id int, in PointActionInput) (PointAction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PointActionInput`
- **Retornos:** `PointAction`, `*Response`, `error`

Replace performs a full PUT replacement of point action id.

WARNING: Mautic PUT clears omitted fields and creates a new record if id
does not exist. Prefer [PointsService.Update] (PATCH) for partial edits.

```go
func (s *PointsService) Update(ctx context.Context, id int, in PointActionInput) (PointAction, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PointActionInput`
- **Retornos:** `PointAction`, `*Response`, `error`

Update applies a partial PATCH update to point action id.

#### `type Project` (struct)

```go
type Project struct {
	// ID is the project identifier.
	ID FlexInt `json:"id"`
	// Name is the project name.
	Name string `json:"name"`
	// Description is the project description.
	Description string `json:"description"`
	// Properties holds raw project metadata.
	Properties json.RawMessage `json:"properties"`
	// DateAdded is when the project was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the project was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Project represents a Mautic 7+ project used to group related entities.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the project identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the project name.
- `Description` (`string`) — tag ``json:"description"``: Description is the project description.
- `Properties` (`json.RawMessage`) — tag ``json:"properties"``: Properties holds raw project metadata.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the project was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the project was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (p *Project) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type ProjectInput` (struct)

```go
type ProjectInput struct {
	// ID is used in batch edit payloads to identify the target project.
	ID *int `json:"id,omitempty"`
	// Name sets the project name.
	Name *string `json:"name,omitempty"`
	// Description sets the project description.
	Description *string `json:"description,omitempty"`
	// Properties sets raw project metadata.
	Properties json.RawMessage `json:"properties,omitempty"`
}
```

ProjectInput holds fields for creating, updating, or replacing a [Project].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target project.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the project name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the project description.
- `Properties` (`json.RawMessage`) — tag ``json:"properties,omitempty"``: Properties sets raw project metadata.

#### `type ProjectsService` (struct)

```go
type ProjectsService struct {
	// crud implements the 10 standard project routes.
	crud entityCRUD[Project, ProjectInput]
}
```

ProjectsService provides access to Mautic 7+ project endpoints.

**Métodos:**

```go
func (s *ProjectsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Project, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Project, error]`

All returns an iterator over all projects matching opts.

```go
func (s *ProjectsService) BatchCreate(ctx context.Context, items []ProjectInput) (BatchResult[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ProjectInput`
- **Retornos:** `BatchResult[Project]`, `*Response`, `error`

BatchCreate creates multiple projects in one request.

```go
func (s *ProjectsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Project]`, `*Response`, `error`

BatchDelete permanently deletes all projects listed in ids. Never retried automatically.

```go
func (s *ProjectsService) BatchReplace(ctx context.Context, items []ProjectInput) (BatchResult[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ProjectInput`
- **Retornos:** `BatchResult[Project]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple projects.

```go
func (s *ProjectsService) BatchUpdate(ctx context.Context, items []ProjectInput) (BatchResult[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ProjectInput`
- **Retornos:** `BatchResult[Project]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple projects.

```go
func (s *ProjectsService) Create(ctx context.Context, in ProjectInput) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ProjectInput`
- **Retornos:** `Project`, `*Response`, `error`

Create creates a new project.

```go
func (s *ProjectsService) Delete(ctx context.Context, id int) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Project`, `*Response`, `error`

Delete permanently deletes project id. Never retried automatically.

```go
func (s *ProjectsService) Get(ctx context.Context, id int) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Project`, `*Response`, `error`

Get retrieves a single project by ID.

```go
func (s *ProjectsService) List(ctx context.Context, opts ListOptions) (Page[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Project]`, `*Response`, `error`

List returns a single page of projects matching opts.

```go
func (s *ProjectsService) Replace(ctx context.Context, id int, in ProjectInput) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in ProjectInput`
- **Retornos:** `Project`, `*Response`, `error`

Replace performs a full PUT replacement of project id.

```go
func (s *ProjectsService) Update(ctx context.Context, id int, in ProjectInput) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in ProjectInput`
- **Retornos:** `Project`, `*Response`, `error`

Update applies a partial PATCH update to project id.

#### `type PublicFormResult` (struct)

```go
type PublicFormResult struct {
	// Success reports whether Mautic accepted the form submission (success=1).
	Success bool
	// FormName is the form alias echoed by Mautic, if present.
	FormName string
	// Redirect is the post-submit redirect URL configured on the form, if any.
	Redirect string
	// HideForm reports whether Mautic instructed the caller to hide the form.
	HideForm bool
	// SuccessMessage is the rendered post-submit message, if any.
	SuccessMessage string
	// ErrorMessage is the general submission error message, if any.
	ErrorMessage string
	// ValidationErrors maps field aliases to validation error messages.
	ValidationErrors map[string]string
	// Results holds the echoed submission values returned by Mautic.
	Results map[string]FlexValue
}
```

PublicFormResult is the typed JSON response returned by POST /form/submit?ajax=1.

**Campos:**

- `Success` (`bool`): Success reports whether Mautic accepted the form submission (success=1).
- `FormName` (`string`): FormName is the form alias echoed by Mautic, if present.
- `Redirect` (`string`): Redirect is the post-submit redirect URL configured on the form, if any.
- `HideForm` (`bool`): HideForm reports whether Mautic instructed the caller to hide the form.
- `SuccessMessage` (`string`): SuccessMessage is the rendered post-submit message, if any.
- `ErrorMessage` (`string`): ErrorMessage is the general submission error message, if any.
- `ValidationErrors` (`map[string]string`): ValidationErrors maps field aliases to validation error messages.
- `Results` (`map[string]FlexValue`): Results holds the echoed submission values returned by Mautic.

#### `type PublicFormSubmission` (struct)

```go
type PublicFormSubmission struct {
	// FormID is the numeric Mautic form ID (required, must be > 0).
	FormID int
	// FormName is the optional form alias (mauticform[formName]).
	FormName string
	// ReturnURL is an optional validated HTTP/HTTPS return URL (mauticform[return]).
	ReturnURL string
	// Fields holds flat scalar form field values sent as mauticform[<alias>].
	Fields map[string]string
	// MultiFields holds multi-value form fields (checkboxes/multi-select) sent as
	// mauticform[<alias>][].
	MultiFields map[string][]string
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}
```

PublicFormSubmission describes a public form submission sent to
POST /form/submit?ajax=1.

**Campos:**

- `FormID` (`int`): FormID is the numeric Mautic form ID (required, must be > 0).
- `FormName` (`string`): FormName is the optional form alias (mauticform[formName]).
- `ReturnURL` (`string`): ReturnURL is an optional validated HTTP/HTTPS return URL (mauticform[return]).
- `Fields` (`map[string]string`): Fields holds flat scalar form field values sent as mauticform[<alias>].
- `MultiFields` (`map[string][]string`): MultiFields holds multi-value form fields (checkboxes/multi-select) sent as
- `Visitor` (`VisitorContext`): Visitor holds optional per-visitor IP, User-Agent, and privacy headers.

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

#### `type RedirectRequest` (struct)

```go
type RedirectRequest struct {
	// Clickthrough is the optional Mautic clickthrough token (ct).
	Clickthrough string
	// Query holds optional flat query parameters forwarded to the redirect URL.
	Query map[string]string
	// Visitor holds optional per-visitor IP, User-Agent, and privacy headers.
	Visitor VisitorContext
}
```

RedirectRequest configures optional query parameters and visitor metadata
for [Tracker.ResolveRedirect] (GET /r/{redirectId}).

**Campos:**

- `Clickthrough` (`string`): Clickthrough is the optional Mautic clickthrough token (ct).
- `Query` (`map[string]string`): Query holds optional flat query parameters forwarded to the redirect URL.
- `Visitor` (`VisitorContext`): Visitor holds optional per-visitor IP, User-Agent, and privacy headers.

#### `type RedirectResult` (struct)

```go
type RedirectResult struct {
	// StatusCode is the HTTP 3xx status code returned by Mautic (typically 302).
	StatusCode int
	// Location is the sanitized target URL from the Location response header.
	Location string
	// TrackingBlocked reports whether Mautic set the Blocked-Tracking cookie.
	TrackingBlocked bool
}
```

RedirectResult describes the HTTP 3xx redirect returned by GET /r/{redirectId}
without automatically following the target URL.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP 3xx status code returned by Mautic (typically 302).
- `Location` (`string`): Location is the sanitized target URL from the Location response header.
- `TrackingBlocked` (`bool`): TrackingBlocked reports whether Mautic set the Blocked-Tracking cookie.

#### `type RefreshTokenConfig` (struct)

```go
type RefreshTokenConfig struct {
	// TokenURL is the OAuth 2.0 token endpoint URL.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// InitialToken is the starting token set. It must contain either a valid
	// AccessToken or a RefreshToken.
	InitialToken Token
	// RedirectURI is optional; included if configured on the Mautic client.
	RedirectURI string
	// AuthInHeader sends client credentials in HTTP Basic Auth instead of the
	// form body when true.
	AuthInHeader bool
	// AllowInsecureHTTP allows plain HTTP token URLs on non-loopback hosts.
	AllowInsecureHTTP bool
	// HTTPClient is an optional HTTP client used for token refresh requests.
	HTTPClient *http.Client
	// Timeout bounds each refresh HTTP request. Defaults to 30 seconds.
	Timeout time.Duration
	// ExpirySkew is how early before expiry a cached token is refreshed.
	// Defaults to 30 seconds.
	ExpirySkew time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// OnToken is called whenever a refresh succeeds, delivering the rotated
	// access and refresh tokens to the caller.
	OnToken TokenCallback
	// Now returns the current time. Defaults to [time.Now].
	Now func() time.Time
}
```

RefreshTokenConfig configures an OAuth 2.0 refresh token [TokenSource]
created by [RefreshTokenSource].

**Campos:**

- `TokenURL` (`string`): TokenURL is the OAuth 2.0 token endpoint URL.
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
- `InitialToken` (`Token`): InitialToken is the starting token set. It must contain either a valid
- `RedirectURI` (`string`): RedirectURI is optional; included if configured on the Mautic client.
- `AuthInHeader` (`bool`): AuthInHeader sends client credentials in HTTP Basic Auth instead of the
- `AllowInsecureHTTP` (`bool`): AllowInsecureHTTP allows plain HTTP token URLs on non-loopback hosts.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client used for token refresh requests.
- `Timeout` (`time.Duration`): Timeout bounds each refresh HTTP request. Defaults to 30 seconds.
- `ExpirySkew` (`time.Duration`): ExpirySkew is how early before expiry a cached token is refreshed.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
- `OnToken` (`TokenCallback`): OnToken is called whenever a refresh succeeds, delivering the rotated
- `Now` (`func() time.Time`): Now returns the current time. Defaults to [time.Now].

#### `type Report` (struct)

```go
type Report struct {
	// ID is the report identifier.
	ID FlexInt `json:"id"`
	// Name is the report name.
	Name string `json:"name"`
	// Description is the report description.
	Description string `json:"description"`
	// Source is the data source table key (e.g. "emails", "leads").
	Source string `json:"source"`
	// IsPublished indicates whether the report is published.
	IsPublished bool `json:"isPublished"`
	// Columns lists the report column keys.
	Columns []string `json:"columns"`
	// Filters holds the report filter rules.
	Filters ListMap[ReportFilter] `json:"filters"`
	// DateAdded is when the report was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the report was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic (including report data rows).
	Extra map[string]json.RawMessage `json:"-"`
}
```

Report represents a Mautic report definition and optional fetched data.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the report identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the report name.
- `Description` (`string`) — tag ``json:"description"``: Description is the report description.
- `Source` (`string`) — tag ``json:"source"``: Source is the data source table key (e.g. "emails", "leads").
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the report is published.
- `Columns` (`[]string`) — tag ``json:"columns"``: Columns lists the report column keys.
- `Filters` (`ListMap[ReportFilter]`) — tag ``json:"filters"``: Filters holds the report filter rules.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the report was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the report was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic (including report data rows).

**Métodos:**

```go
func (r *Report) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type ReportFilter` (struct)

```go
type ReportFilter struct {
	// Column is the database column key being filtered.
	Column string `json:"column,omitempty"`
	// Glue combines this filter with the previous one ("and" or "or").
	Glue string `json:"glue,omitempty"`
	// Condition is the comparison operator ("eq", "neq", "gt", "lt", "like", etc.).
	Condition string `json:"condition,omitempty"`
	// Value holds the comparison value (string, number, boolean, or list).
	Value *FlexValue `json:"value,omitempty"`
	// Dynamic indicates whether the filter value can be overridden at query time.
	Dynamic *bool `json:"dynamic,omitempty"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ReportFilter models a filter rule on a Mautic [Report].
Reference: https://github.com/mautic/mautic/blob/7.3.0/app/bundles/ReportBundle/Entity/Report.php

**Campos:**

- `Column` (`string`) — tag ``json:"column,omitempty"``: Column is the database column key being filtered.
- `Glue` (`string`) — tag ``json:"glue,omitempty"``: Glue combines this filter with the previous one ("and" or "or").
- `Condition` (`string`) — tag ``json:"condition,omitempty"``: Condition is the comparison operator ("eq", "neq", "gt", "lt", "like", etc.).
- `Value` (`*FlexValue`) — tag ``json:"value,omitempty"``: Value holds the comparison value (string, number, boolean, or list).
- `Dynamic` (`*bool`) — tag ``json:"dynamic,omitempty"``: Dynamic indicates whether the filter value can be overridden at query time.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (f ReportFilter) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [ReportFilter.Extra]
without overwriting known fields.

```go
func (f *ReportFilter) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type ReportGetOptions` (struct)

```go
type ReportGetOptions struct {
	// DateFrom is the start date filter (YYYY-MM-DD).
	DateFrom string
	// DateTo is the end date filter (YYYY-MM-DD).
	DateTo string
	// Page is the 1-based page number for report rows.
	Page int
	// Limit is the maximum number of rows per page.
	Limit int
}
```

ReportGetOptions configures date range and pagination parameters for
[ReportsService.Get] (GET /api/reports/{id}).

**Campos:**

- `DateFrom` (`string`): DateFrom is the start date filter (YYYY-MM-DD).
- `DateTo` (`string`): DateTo is the end date filter (YYYY-MM-DD).
- `Page` (`int`): Page is the 1-based page number for report rows.
- `Limit` (`int`): Limit is the maximum number of rows per page.

#### `type ReportInput` (struct)

```go
type ReportInput struct {
	// ID is used in batch edit payloads to identify the target report.
	ID *int `json:"id,omitempty"`
	// Name sets the report name.
	Name *string `json:"name,omitempty"`
	// Description sets the report description.
	Description *string `json:"description,omitempty"`
	// Source sets the data source key.
	Source *string `json:"source,omitempty"`
	// IsPublished sets whether the report is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Columns sets the report columns.
	Columns []string `json:"columns,omitempty"`
	// Filters sets the report filter rules.
	Filters []ReportFilter `json:"filters,omitempty"`
}
```

ReportInput holds fields for creating, updating, or replacing a [Report].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target report.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the report name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the report description.
- `Source` (`*string`) — tag ``json:"source,omitempty"``: Source sets the data source key.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the report is published.
- `Columns` (`[]string`) — tag ``json:"columns,omitempty"``: Columns sets the report columns.
- `Filters` (`[]ReportFilter`) — tag ``json:"filters,omitempty"``: Filters sets the report filter rules.

#### `type ReportsService` (struct)

```go
type ReportsService struct {
	// crud implements the 10 standard report routes.
	crud entityCRUD[Report, ReportInput]
}
```

ReportsService provides access to Mautic report endpoints.

**Métodos:**

```go
func (s *ReportsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Report, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Report, error]`

All returns an iterator over all reports matching opts.

```go
func (s *ReportsService) BatchCreate(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ReportInput`
- **Retornos:** `BatchResult[Report]`, `*Response`, `error`

BatchCreate creates multiple reports in one request.

```go
func (s *ReportsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Report], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Report]`, `*Response`, `error`

BatchDelete permanently deletes all reports listed in ids. Never retried automatically.

```go
func (s *ReportsService) BatchReplace(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ReportInput`
- **Retornos:** `BatchResult[Report]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple reports.

```go
func (s *ReportsService) BatchUpdate(ctx context.Context, items []ReportInput) (BatchResult[Report], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []ReportInput`
- **Retornos:** `BatchResult[Report]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple reports.

```go
func (s *ReportsService) Create(ctx context.Context, in ReportInput) (Report, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ReportInput`
- **Retornos:** `Report`, `*Response`, `error`

Create creates a new report.

```go
func (s *ReportsService) Delete(ctx context.Context, id int) (Report, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Report`, `*Response`, `error`

Delete permanently deletes report id. Never retried automatically.

```go
func (s *ReportsService) Get(ctx context.Context, id int, opts ...ReportGetOptions) (Report, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `opts ...ReportGetOptions`
- **Retornos:** `Report`, `*Response`, `error`

Get retrieves a single report by ID with optional date range and pagination.

```go
func (s *ReportsService) List(ctx context.Context, opts ListOptions) (Page[Report], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Report]`, `*Response`, `error`

List returns a single page of reports matching opts.

```go
func (s *ReportsService) Replace(ctx context.Context, id int, in ReportInput) (Report, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in ReportInput`
- **Retornos:** `Report`, `*Response`, `error`

Replace performs a full PUT replacement of report id.

```go
func (s *ReportsService) Update(ctx context.Context, id int, in ReportInput) (Report, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in ReportInput`
- **Retornos:** `Report`, `*Response`, `error`

Update applies a partial PATCH update to report id.

#### `type Response` (struct)

```go
type Response struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Header is a copy of the HTTP response headers.
	Header http.Header
	// RequestID is the request identifier returned by the server, if present.
	RequestID string
	// ServerVersion is the Mautic semantic version from the Mautic-Version
	// response header, if present (for example, "7.3.0").
	ServerVersion string
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
}
```

Response holds metadata returned by an HTTP call to the Mautic API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Header` (`http.Header`): Header is a copy of the HTTP response headers.
- `RequestID` (`string`): RequestID is the request identifier returned by the server, if present.
- `ServerVersion` (`string`): ServerVersion is the Mautic semantic version from the Mautic-Version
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

RetryPolicy configures automatic retries for transient failures on safe,
read-only requests. Write requests and side-effect endpoints are never
retried automatically.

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

#### `type Role` (struct)

```go
type Role struct {
	// ID is the role identifier.
	ID FlexInt `json:"id"`
	// Name is the role name.
	Name string `json:"name"`
	// Description is the role description.
	Description string `json:"description"`
	// IsAdmin indicates whether the role grants full administrator privileges.
	IsAdmin bool `json:"isAdmin"`
	// IsPublished indicates whether the role is published.
	IsPublished bool `json:"isPublished"`
	// RawPermissions holds the raw JSON permission map.
	RawPermissions json.RawMessage `json:"rawPermissions"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Role represents a Mautic access control role.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the role identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the role name.
- `Description` (`string`) — tag ``json:"description"``: Description is the role description.
- `IsAdmin` (`bool`) — tag ``json:"isAdmin"``: IsAdmin indicates whether the role grants full administrator privileges.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the role is published.
- `RawPermissions` (`json.RawMessage`) — tag ``json:"rawPermissions"``: RawPermissions holds the raw JSON permission map.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *Role) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type RoleInput` (struct)

```go
type RoleInput struct {
	// ID is used in batch edit payloads to identify the target role.
	ID *int `json:"id,omitempty"`
	// Name sets the role name.
	Name *string `json:"name,omitempty"`
	// Description sets the role description.
	Description *string `json:"description,omitempty"`
	// IsAdmin sets administrator status.
	IsAdmin *bool `json:"isAdmin,omitempty"`
	// IsPublished sets whether the role is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// RawPermissions sets the permission map.
	RawPermissions json.RawMessage `json:"rawPermissions,omitempty"`
}
```

RoleInput holds fields for creating, updating, or replacing a [Role].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target role.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the role name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the role description.
- `IsAdmin` (`*bool`) — tag ``json:"isAdmin,omitempty"``: IsAdmin sets administrator status.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the role is published.
- `RawPermissions` (`json.RawMessage`) — tag ``json:"rawPermissions,omitempty"``: RawPermissions sets the permission map.

#### `type RolesService` (struct)

```go
type RolesService struct {
	// crud implements the 10 standard role routes.
	crud entityCRUD[Role, RoleInput]
}
```

RolesService provides access to Mautic role endpoints.

**Métodos:**

```go
func (s *RolesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Role, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Role, error]`

All returns an iterator over all roles matching opts.

```go
func (s *RolesService) BatchCreate(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []RoleInput`
- **Retornos:** `BatchResult[Role]`, `*Response`, `error`

BatchCreate creates multiple roles in one request.

```go
func (s *RolesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Role], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Role]`, `*Response`, `error`

BatchDelete permanently deletes all roles listed in ids. Never retried automatically.

```go
func (s *RolesService) BatchReplace(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []RoleInput`
- **Retornos:** `BatchResult[Role]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple roles.

```go
func (s *RolesService) BatchUpdate(ctx context.Context, items []RoleInput) (BatchResult[Role], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []RoleInput`
- **Retornos:** `BatchResult[Role]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple roles.

```go
func (s *RolesService) Create(ctx context.Context, in RoleInput) (Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RoleInput`
- **Retornos:** `Role`, `*Response`, `error`

Create creates a new role.

```go
func (s *RolesService) Delete(ctx context.Context, id int) (Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Role`, `*Response`, `error`

Delete permanently deletes role id. Never retried automatically.

```go
func (s *RolesService) Get(ctx context.Context, id int) (Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Role`, `*Response`, `error`

Get retrieves a single role by ID.

```go
func (s *RolesService) List(ctx context.Context, opts ListOptions) (Page[Role], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Role]`, `*Response`, `error`

List returns a single page of roles matching opts.

```go
func (s *RolesService) Replace(ctx context.Context, id int, in RoleInput) (Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in RoleInput`
- **Retornos:** `Role`, `*Response`, `error`

Replace performs a full PUT replacement of role id.

```go
func (s *RolesService) Update(ctx context.Context, id int, in RoleInput) (Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in RoleInput`
- **Retornos:** `Role`, `*Response`, `error`

Update applies a partial PATCH update to role id.

#### `type SMS` (struct)

```go
type SMS struct {
	// ID is the SMS identifier.
	ID FlexInt `json:"id"`
	// Name is the internal SMS name.
	Name string `json:"name"`
	// Description is the SMS description.
	Description string `json:"description"`
	// Message is the SMS text body.
	Message string `json:"message"`
	// SMSType is "template" or "list".
	SMSType string `json:"smsType"`
	// Language is the locale code.
	Language string `json:"language"`
	// IsPublished indicates whether the SMS is published.
	IsPublished bool `json:"isPublished"`
	// SentCount is the number of SMS messages sent.
	SentCount FlexInt `json:"sentCount"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the SMS was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the SMS was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SMS represents a Mautic SMS message template.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the SMS identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the internal SMS name.
- `Description` (`string`) — tag ``json:"description"``: Description is the SMS description.
- `Message` (`string`) — tag ``json:"message"``: Message is the SMS text body.
- `SMSType` (`string`) — tag ``json:"smsType"``: SMSType is "template" or "list".
- `Language` (`string`) — tag ``json:"language"``: Language is the locale code.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the SMS is published.
- `SentCount` (`FlexInt`) — tag ``json:"sentCount"``: SentCount is the number of SMS messages sent.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the asset category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the SMS was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the SMS was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (s *SMS) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type SMSInput` (struct)

```go
type SMSInput struct {
	// ID is used in batch edit payloads to identify the target SMS.
	ID *int `json:"id,omitempty"`
	// Name sets the SMS name.
	Name *string `json:"name,omitempty"`
	// Description sets the SMS description.
	Description *string `json:"description,omitempty"`
	// Message sets the SMS text body.
	Message *string `json:"message,omitempty"`
	// SMSType sets "template" or "list".
	SMSType *string `json:"smsType,omitempty"`
	// Language sets the locale code.
	Language *string `json:"language,omitempty"`
	// IsPublished sets whether the SMS is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

SMSInput holds fields for creating, updating, or replacing an [SMS].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target SMS.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the SMS name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the SMS description.
- `Message` (`*string`) — tag ``json:"message,omitempty"``: Message sets the SMS text body.
- `SMSType` (`*string`) — tag ``json:"smsType,omitempty"``: SMSType sets "template" or "list".
- `Language` (`*string`) — tag ``json:"language,omitempty"``: Language sets the locale code.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the SMS is published.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type SMSSendResponse` (struct)

```go
type SMSSendResponse struct {
	// Success reports whether the SMS was dispatched.
	Success bool `json:"success"`
	// Status holds the provider status text.
	Status string `json:"status"`
	// Result holds raw provider delivery details.
	Result json.RawMessage `json:"result"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SMSSendResponse holds the response from sending an SMS to a contact.

**Campos:**

- `Success` (`bool`) — tag ``json:"success"``: Success reports whether the SMS was dispatched.
- `Status` (`string`) — tag ``json:"status"``: Status holds the provider status text.
- `Result` (`json.RawMessage`) — tag ``json:"result"``: Result holds raw provider delivery details.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *SMSSendResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type SMSesService` (struct)

```go
type SMSesService struct {
	// crud implements the 10 standard SMS routes.
	crud entityCRUD[SMS, SMSInput]
	// client is the owning HTTP client for custom SMS routes.
	client *Client
}
```

SMSesService provides access to Mautic SMS endpoints.

**Métodos:**

```go
func (s *SMSesService) All(ctx context.Context, opts ListOptions) iter.Seq2[SMS, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[SMS, error]`

All returns an iterator over all SMS messages matching opts.

```go
func (s *SMSesService) BatchCreate(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []SMSInput`
- **Retornos:** `BatchResult[SMS]`, `*Response`, `error`

BatchCreate creates multiple SMS messages in one request.

```go
func (s *SMSesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[SMS], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[SMS]`, `*Response`, `error`

BatchDelete permanently deletes all SMS messages listed in ids. Never retried automatically.

```go
func (s *SMSesService) BatchReplace(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []SMSInput`
- **Retornos:** `BatchResult[SMS]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple SMS messages.

```go
func (s *SMSesService) BatchUpdate(ctx context.Context, items []SMSInput) (BatchResult[SMS], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []SMSInput`
- **Retornos:** `BatchResult[SMS]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple SMS messages.

```go
func (s *SMSesService) Create(ctx context.Context, in SMSInput) (SMS, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SMSInput`
- **Retornos:** `SMS`, `*Response`, `error`

Create creates a new SMS message.

```go
func (s *SMSesService) Delete(ctx context.Context, id int) (SMS, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `SMS`, `*Response`, `error`

Delete permanently deletes SMS id. Never retried automatically.

```go
func (s *SMSesService) Get(ctx context.Context, id int) (SMS, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `SMS`, `*Response`, `error`

Get retrieves a single SMS message by ID.

```go
func (s *SMSesService) List(ctx context.Context, opts ListOptions) (Page[SMS], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[SMS]`, `*Response`, `error`

List returns a single page of SMS messages matching opts.

```go
func (s *SMSesService) Replace(ctx context.Context, id int, in SMSInput) (SMS, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in SMSInput`
- **Retornos:** `SMS`, `*Response`, `error`

Replace performs a full PUT replacement of SMS id.

```go
func (s *SMSesService) SendToContact(ctx context.Context, id, contactID int) (SMSSendResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `contactID int`
- **Retornos:** `SMSSendResponse`, `*Response`, `error`

SendToContact sends SMS id to contactID via GET /api/smses/{id}/contact/{contactId}/send.

WARNING: Despite using HTTP GET in Mautic's REST API v1, this endpoint sends
a real SMS message to a person. It NEVER retries automatically, NEVER follows
HTTP redirects, and returns [*AcceptedWriteError] (matching
[ErrAcceptedWriteResponse]) if a 2xx response cannot be read or decoded.

```go
func (s *SMSesService) Update(ctx context.Context, id int, in SMSInput) (SMS, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in SMSInput`
- **Retornos:** `SMS`, `*Response`, `error`

Update applies a partial PATCH update to SMS id.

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

UnmarshalJSON implements [json.Unmarshaler], decoding a JSON string into a
[Secret] and accepting null as the zero secret.

#### `type Segment` (struct)

```go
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
```

Segment represents a Mautic contact segment (list).

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the segment identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the internal segment name.
- `PublicName` (`string`) — tag ``json:"publicName"``: PublicName is the public-facing segment name.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the URL-friendly segment alias.
- `Description` (`string`) — tag ``json:"description"``: Description is the segment description.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the segment is published.
- `IsGlobal` (`bool`) — tag ``json:"isGlobal"``: IsGlobal indicates whether the segment is shared globally.
- `IsPreferenceCenter` (`bool`) — tag ``json:"isPreferenceCenter"``: IsPreferenceCenter indicates whether the segment appears in the preference center.
- `Filters` (`ListMap[FilterRule]`) — tag ``json:"filters"``: Filters holds the segment filter rules.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the segment category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the segment was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the segment was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (s *Segment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type SegmentAddContactsInput` (struct)

```go
type SegmentAddContactsInput struct {
	// IDs is the list of contact IDs to add to the segment.
	IDs []int `json:"ids"`
}
```

SegmentAddContactsInput holds contact IDs for adding multiple contacts to a segment.

**Campos:**

- `IDs` (`[]int`) — tag ``json:"ids"``: IDs is the list of contact IDs to add to the segment.

#### `type SegmentAddContactsResponse` (struct)

```go
type SegmentAddContactsResponse struct {
	// Success reports whether the batch add succeeded overall.
	Success bool `json:"success"`
	// Details holds per-contact status details returned by Mautic.
	Details json.RawMessage `json:"details"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SegmentAddContactsResponse holds the result of adding multiple contacts to a segment.

**Campos:**

- `Success` (`bool`) — tag ``json:"success"``: Success reports whether the batch add succeeded overall.
- `Details` (`json.RawMessage`) — tag ``json:"details"``: Details holds per-contact status details returned by Mautic.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *SegmentAddContactsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type SegmentInput` (struct)

```go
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
```

SegmentInput holds fields for creating, updating, or replacing a [Segment].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target segment.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the internal segment name.
- `PublicName` (`*string`) — tag ``json:"publicName,omitempty"``: PublicName sets the public-facing segment name.
- `Alias` (`*string`) — tag ``json:"alias,omitempty"``: Alias sets the segment alias.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the segment description.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the segment is published.
- `IsGlobal` (`*bool`) — tag ``json:"isGlobal,omitempty"``: IsGlobal sets whether the segment is global.
- `IsPreferenceCenter` (`*bool`) — tag ``json:"isPreferenceCenter,omitempty"``: IsPreferenceCenter sets whether the segment appears in the preference center.
- `Filters` (`[]FilterRule`) — tag ``json:"filters,omitempty"``: Filters sets the segment filter rules.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type SegmentRefInput` (struct)

```go
type SegmentRefInput struct {
	// ID is the segment identifier.
	ID int `json:"id"`
}
```

SegmentRefInput references an existing segment (list) by ID in campaign payloads.

**Campos:**

- `ID` (`int`) — tag ``json:"id"``: ID is the segment identifier.

#### `type SegmentSummary` (struct)

```go
type SegmentSummary struct {
	// ID is the segment identifier.
	ID FlexInt `json:"id"`
	// Name is the segment name.
	Name string `json:"name"`
	// Alias is the segment alias.
	Alias string `json:"alias"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SegmentSummary represents an embedded Mautic segment (list) reference on
campaigns and emails.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the segment identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the segment name.
- `Alias` (`string`) — tag ``json:"alias"``: Alias is the segment alias.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (s SegmentSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [SegmentSummary.Extra].

```go
func (s *SegmentSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type SegmentsService` (struct)

```go
type SegmentsService struct {
	// crud implements the 10 standard segment routes.
	crud entityCRUD[Segment, SegmentInput]
	// client is the owning HTTP client for custom segment routes.
	client *Client
}
```

SegmentsService provides access to Mautic segment endpoints.

**Métodos:**

```go
func (s *SegmentsService) AddContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `leadID int`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

AddContact adds contact leadID to segment id.

```go
func (s *SegmentsService) AddContacts(ctx context.Context, id int, in SegmentAddContactsInput) (SegmentAddContactsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in SegmentAddContactsInput`
- **Retornos:** `SegmentAddContactsResponse`, `*Response`, `error`

AddContacts adds multiple contacts to segment id in a single request.

```go
func (s *SegmentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Segment, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Segment, error]`

All returns an iterator over all segments matching opts.

```go
func (s *SegmentsService) BatchCreate(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []SegmentInput`
- **Retornos:** `BatchResult[Segment]`, `*Response`, `error`

BatchCreate creates multiple segments in one request.

```go
func (s *SegmentsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Segment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Segment]`, `*Response`, `error`

BatchDelete permanently deletes all segments listed in ids. Never retried automatically.

```go
func (s *SegmentsService) BatchReplace(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []SegmentInput`
- **Retornos:** `BatchResult[Segment]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple segments.

WARNING: Mautic PUT clears omitted fields and creates records when IDs do
not exist. Prefer [SegmentsService.BatchUpdate] (PATCH) for partial edits.

```go
func (s *SegmentsService) BatchUpdate(ctx context.Context, items []SegmentInput) (BatchResult[Segment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []SegmentInput`
- **Retornos:** `BatchResult[Segment]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple segments.

```go
func (s *SegmentsService) Create(ctx context.Context, in SegmentInput) (Segment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SegmentInput`
- **Retornos:** `Segment`, `*Response`, `error`

Create creates a new segment.

```go
func (s *SegmentsService) Delete(ctx context.Context, id int) (Segment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Segment`, `*Response`, `error`

Delete permanently deletes segment id. Never retried automatically.

```go
func (s *SegmentsService) Get(ctx context.Context, id int) (Segment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Segment`, `*Response`, `error`

Get retrieves a single segment by ID.

```go
func (s *SegmentsService) List(ctx context.Context, opts ListOptions) (Page[Segment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Segment]`, `*Response`, `error`

List returns a single page of segments matching opts.

```go
func (s *SegmentsService) RemoveContact(ctx context.Context, id, leadID int) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `leadID int`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

RemoveContact removes contact leadID from segment id.

```go
func (s *SegmentsService) Replace(ctx context.Context, id int, in SegmentInput) (Segment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in SegmentInput`
- **Retornos:** `Segment`, `*Response`, `error`

Replace performs a full PUT replacement of segment id.

WARNING: Mautic PUT clears omitted fields and creates a new segment if id
does not exist. Prefer [SegmentsService.Update] (PATCH) for partial edits.

```go
func (s *SegmentsService) Update(ctx context.Context, id int, in SegmentInput) (Segment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in SegmentInput`
- **Retornos:** `Segment`, `*Response`, `error`

Update applies a partial PATCH update to segment id.

#### `type Stage` (struct)

```go
type Stage struct {
	// ID is the stage identifier.
	ID FlexInt `json:"id"`
	// Name is the stage name.
	Name string `json:"name"`
	// Description is the stage description.
	Description string `json:"description"`
	// Weight is the numeric priority weight of the stage.
	Weight FlexInt `json:"weight"`
	// IsPublished indicates whether the stage is published.
	IsPublished bool `json:"isPublished"`
	// Category holds the stage category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the stage was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the stage was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Stage represents a Mautic lifecycle stage.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the stage identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the stage name.
- `Description` (`string`) — tag ``json:"description"``: Description is the stage description.
- `Weight` (`FlexInt`) — tag ``json:"weight"``: Weight is the numeric priority weight of the stage.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the stage is published.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the stage category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the stage was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the stage was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (s *Stage) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type StageInput` (struct)

```go
type StageInput struct {
	// ID is used in batch edit payloads to identify the target stage.
	ID *int `json:"id,omitempty"`
	// Name sets the stage name.
	Name *string `json:"name,omitempty"`
	// Description sets the stage description.
	Description *string `json:"description,omitempty"`
	// Weight sets the stage weight.
	Weight *int `json:"weight,omitempty"`
	// IsPublished sets whether the stage is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

StageInput holds fields for creating, updating, or replacing a [Stage].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target stage.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the stage name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the stage description.
- `Weight` (`*int`) — tag ``json:"weight,omitempty"``: Weight sets the stage weight.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the stage is published.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type StageSummary` (struct)

```go
type StageSummary struct {
	// ID is the stage identifier.
	ID FlexInt `json:"id"`
	// Name is the stage name.
	Name string `json:"name"`
	// Weight is the numeric priority weight.
	Weight FlexInt `json:"weight"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

StageSummary represents an embedded Mautic lifecycle stage reference.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the stage identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the stage name.
- `Weight` (`FlexInt`) — tag ``json:"weight"``: Weight is the numeric priority weight.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (s StageSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [StageSummary.Extra].

```go
func (s *StageSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type StagesService` (struct)

```go
type StagesService struct {
	// crud implements the 10 standard stage routes.
	crud entityCRUD[Stage, StageInput]
	// client is the owning HTTP client for custom stage routes.
	client *Client
}
```

StagesService provides access to Mautic lifecycle stage endpoints.

**Métodos:**

```go
func (s *StagesService) AddContact(ctx context.Context, id, contactID int) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `contactID int`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

AddContact moves contactID into stage id.

```go
func (s *StagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Stage, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Stage, error]`

All returns an iterator over all stages matching opts.

```go
func (s *StagesService) BatchCreate(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []StageInput`
- **Retornos:** `BatchResult[Stage]`, `*Response`, `error`

BatchCreate creates multiple stages in one request.

```go
func (s *StagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Stage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Stage]`, `*Response`, `error`

BatchDelete permanently deletes all stages listed in ids. Never retried automatically.

```go
func (s *StagesService) BatchReplace(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []StageInput`
- **Retornos:** `BatchResult[Stage]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple stages.

```go
func (s *StagesService) BatchUpdate(ctx context.Context, items []StageInput) (BatchResult[Stage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []StageInput`
- **Retornos:** `BatchResult[Stage]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple stages.

```go
func (s *StagesService) Create(ctx context.Context, in StageInput) (Stage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in StageInput`
- **Retornos:** `Stage`, `*Response`, `error`

Create creates a new stage.

```go
func (s *StagesService) Delete(ctx context.Context, id int) (Stage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Stage`, `*Response`, `error`

Delete permanently deletes stage id. Never retried automatically.

```go
func (s *StagesService) Get(ctx context.Context, id int) (Stage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Stage`, `*Response`, `error`

Get retrieves a single stage by ID.

```go
func (s *StagesService) List(ctx context.Context, opts ListOptions) (Page[Stage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Stage]`, `*Response`, `error`

List returns a single page of stages matching opts.

```go
func (s *StagesService) RemoveContact(ctx context.Context, id, contactID int) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `contactID int`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

RemoveContact removes contactID from stage id.

```go
func (s *StagesService) Replace(ctx context.Context, id int, in StageInput) (Stage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in StageInput`
- **Retornos:** `Stage`, `*Response`, `error`

Replace performs a full PUT replacement of stage id.

```go
func (s *StagesService) Update(ctx context.Context, id int, in StageInput) (Stage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in StageInput`
- **Retornos:** `Stage`, `*Response`, `error`

Update applies a partial PATCH update to stage id.

#### `type StatsQueryOptions` (struct)

```go
type StatsQueryOptions struct {
	// Start is the row offset.
	Start int
	// Limit is the maximum number of rows.
	Limit int
	// Order is a serialized Mautic order expression.
	Order string
	// Where is a serialized Mautic where filter expression.
	Where string
}
```

StatsQueryOptions configures queries to GET /api/stats/{table}.

**Campos:**

- `Start` (`int`): Start is the row offset.
- `Limit` (`int`): Limit is the maximum number of rows.
- `Order` (`string`): Order is a serialized Mautic order expression.
- `Where` (`string`): Where is a serialized Mautic where filter expression.

#### `type StatsRowsResponse` (struct)

```go
type StatsRowsResponse struct {
	// Total is the total number of matching rows.
	Total FlexInt `json:"total"`
	// Stats holds the raw JSON row objects.
	Stats []json.RawMessage `json:"stats"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

StatsRowsResponse holds rows returned by GET /api/stats/{table}.

**Campos:**

- `Total` (`FlexInt`) — tag ``json:"total"``: Total is the total number of matching rows.
- `Stats` (`[]json.RawMessage`) — tag ``json:"stats"``: Stats holds the raw JSON row objects.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *StatsRowsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type StatsService` (struct)

```go
type StatsService struct {
	// client is the owning HTTP client.
	client *Client
}
```

StatsService provides read-only access to Mautic statistics tables.

**Métodos:**

```go
func (s *StatsService) GetTable(ctx context.Context, table string, opts StatsQueryOptions) (StatsRowsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `table string`, `opts StatsQueryOptions`
- **Retornos:** `StatsRowsResponse`, `*Response`, `error`

GetTable queries rows from statistics table via GET /api/stats/{table}.

```go
func (s *StatsService) ListTables(ctx context.Context) (StatsTablesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `StatsTablesResponse`, `*Response`, `error`

ListTables lists all queryable statistics tables via GET /api/stats.

#### `type StatsTablesResponse` (struct)

```go
type StatsTablesResponse struct {
	// AvailableTables lists the queryable statistics table names.
	AvailableTables []string `json:"availableTables"`
	// TableColumns maps table names to their available column definitions.
	TableColumns json.RawMessage `json:"tableColumns"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

StatsTablesResponse holds available statistics tables returned by GET /api/stats.

**Campos:**

- `AvailableTables` (`[]string`) — tag ``json:"availableTables"``: AvailableTables lists the queryable statistics table names.
- `TableColumns` (`json.RawMessage`) — tag ``json:"tableColumns"``: TableColumns maps table names to their available column definitions.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *StatsTablesResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type SuccessResponse` (struct)

```go
type SuccessResponse struct {
	// Success reports whether the operation succeeded on the server.
	Success bool `json:"success"`
	// Extra preserves any undocumented fields returned by the server.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SuccessResponse models Mautic endpoints that return a boolean success flag.

**Campos:**

- `Success` (`bool`) — tag ``json:"success"``: Success reports whether the operation succeeded on the server.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by the server.

**Métodos:**

```go
func (r SuccessResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving any unknown fields in
[SuccessResponse.Extra] without overwriting known fields.

```go
func (r *SuccessResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and
accepting null.

#### `type Tag` (struct)

```go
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
```

Tag represents a Mautic contact tag.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the tag identifier.
- `Tag` (`string`) — tag ``json:"tag"``: Tag is the tag label string.
- `Description` (`string`) — tag ``json:"description"``: Description is the optional tag description.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (t *Tag) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type TagInput` (struct)

```go
type TagInput struct {
	// ID is used in batch edit payloads to identify the target tag.
	ID *int `json:"id,omitempty"`
	// Tag sets the tag string.
	Tag *string `json:"tag,omitempty"`
	// Description sets the tag description.
	Description *string `json:"description,omitempty"`
}
```

TagInput holds fields for creating, updating, or replacing a [Tag].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target tag.
- `Tag` (`*string`) — tag ``json:"tag,omitempty"``: Tag sets the tag string.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the tag description.

#### `type TagsService` (struct)

```go
type TagsService struct {
	// crud implements the 10 standard tag routes.
	crud entityCRUD[Tag, TagInput]
}
```

TagsService provides access to Mautic tag endpoints.

**Métodos:**

```go
func (s *TagsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Tag, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Tag, error]`

All returns an iterator over all tags matching opts.

```go
func (s *TagsService) BatchCreate(ctx context.Context, items []TagInput) (BatchResult[Tag], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []TagInput`
- **Retornos:** `BatchResult[Tag]`, `*Response`, `error`

BatchCreate creates multiple tags in one request.

```go
func (s *TagsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Tag], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Tag]`, `*Response`, `error`

BatchDelete permanently deletes all tags listed in ids. Never retried automatically.

```go
func (s *TagsService) BatchReplace(ctx context.Context, items []TagInput) (BatchResult[Tag], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []TagInput`
- **Retornos:** `BatchResult[Tag]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple tags.

WARNING: Mautic PUT clears omitted fields and creates records when IDs do
not exist. Prefer [TagsService.BatchUpdate] (PATCH) for partial edits.

```go
func (s *TagsService) BatchUpdate(ctx context.Context, items []TagInput) (BatchResult[Tag], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []TagInput`
- **Retornos:** `BatchResult[Tag]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple tags.

```go
func (s *TagsService) Create(ctx context.Context, in TagInput) (Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TagInput`
- **Retornos:** `Tag`, `*Response`, `error`

Create creates a new tag.

```go
func (s *TagsService) Delete(ctx context.Context, id int) (Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Tag`, `*Response`, `error`

Delete permanently deletes tag id. Never retried automatically.

```go
func (s *TagsService) Get(ctx context.Context, id int) (Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Tag`, `*Response`, `error`

Get retrieves a single tag by ID.

```go
func (s *TagsService) List(ctx context.Context, opts ListOptions) (Page[Tag], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Tag]`, `*Response`, `error`

List returns a single page of tags matching opts.

```go
func (s *TagsService) Replace(ctx context.Context, id int, in TagInput) (Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in TagInput`
- **Retornos:** `Tag`, `*Response`, `error`

Replace performs a full PUT replacement of tag id.

WARNING: Mautic PUT clears omitted fields and creates a new tag if id does
not exist. Prefer [TagsService.Update] (PATCH) for partial edits.

```go
func (s *TagsService) Update(ctx context.Context, id int, in TagInput) (Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in TagInput`
- **Retornos:** `Tag`, `*Response`, `error`

Update applies a partial PATCH update to tag id.

#### `type Theme` (struct)

```go
type Theme struct {
	// Name is the theme display name.
	Name string `json:"name"`
	// Author is the theme author name.
	Author string `json:"author"`
	// AuthorURL is the theme author URL.
	AuthorURL string `json:"authorUrl"`
	// Features lists supported Mautic features (e.g. "email", "page", "form").
	Features []string `json:"features"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Theme represents an installed Mautic theme entry.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the theme display name.
- `Author` (`string`) — tag ``json:"author"``: Author is the theme author name.
- `AuthorURL` (`string`) — tag ``json:"authorUrl"``: AuthorURL is the theme author URL.
- `Features` (`[]string`) — tag ``json:"features"``: Features lists supported Mautic features (e.g. "email", "page", "form").
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (t *Theme) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type ThemeListResponse` (struct)

```go
type ThemeListResponse struct {
	// Themes maps theme directory keys to theme metadata.
	Themes map[string]Theme `json:"themes"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ThemeListResponse holds installed themes returned by GET /api/themes.

**Campos:**

- `Themes` (`map[string]Theme`) — tag ``json:"themes"``: Themes maps theme directory keys to theme metadata.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *ThemeListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type ThemesService` (struct)

```go
type ThemesService struct {
	// client is the owning HTTP client.
	client *Client
}
```

ThemesService provides listing, ZIP download, ZIP upload, and deletion of Mautic themes.

**Métodos:**

```go
func (s *ThemesService) Delete(ctx context.Context, theme string) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `theme string`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

Delete permanently deletes theme via DELETE /api/themes/{theme}/delete.
Never retried automatically.

```go
func (s *ThemesService) Download(ctx context.Context, theme string, dst io.Writer, opts DownloadOptions) (int64, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `theme string`, `dst io.Writer`, `opts DownloadOptions`
- **Retornos:** `int64`, `*Response`, `error`

Download streams the ZIP archive for theme into dst using idle timeout and
per-call size limiting.

```go
func (s *ThemesService) List(ctx context.Context) (ThemeListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ThemeListResponse`, `*Response`, `error`

List lists installed themes via GET /api/themes.

```go
func (s *ThemesService) Upload(ctx context.Context, in UploadInput) (SuccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UploadInput`
- **Retornos:** `SuccessResponse`, `*Response`, `error`

Upload installs a theme ZIP archive via POST /api/themes/new.

#### `type Timestamp` (struct)

```go
type Timestamp struct {
	// Time is the parsed UTC or timezone-aware timestamp value.
	time.Time
}
```

Timestamp wraps [time.Time] and tolerates all Mautic date/time formats:
RFC 3339, "2006-01-02 15:04:05", "2006-01-02", empty strings, and null.

**Campos:**

- `Time` (`time.Time`): Time is the parsed UTC or timezone-aware timestamp value.

**Métodos:**

```go
func (t Timestamp) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], formatting zero timestamps as null
and non-zero timestamps as RFC 3339 strings.

```go
func (t *Timestamp) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], accepting Mautic timestamp
strings, empty strings, and null.

#### `type Token` (struct)

```go
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret
	// RefreshToken is the rotating refresh token returned by authorization_code
	// and refresh_token grants, wrapped in [Secret].
	RefreshToken Secret
	// TokenType is the token type reported by the server (usually "bearer").
	TokenType string
	// Scope is the optional OAuth 2.0 scope string reported by the server.
	Scope string
	// Expiry is the instant after which the token should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time
}
```

Token represents an OAuth 2.0 token set returned by Mautic.

**Campos:**

- `AccessToken` (`Secret`): AccessToken is the bearer token value wrapped in [Secret].
- `RefreshToken` (`Secret`): RefreshToken is the rotating refresh token returned by authorization_code
- `TokenType` (`string`): TokenType is the token type reported by the server (usually "bearer").
- `Scope` (`string`): Scope is the optional OAuth 2.0 scope string reported by the server.
- `Expiry` (`time.Time`): Expiry is the instant after which the token should no longer be used. A

**Construtores:**

```go
func ExchangeAuthorizationCode(ctx context.Context, cfg AuthorizationCodeConfig, code string) (Token, error)
```

- **Parâmetros:** `ctx context.Context`, `cfg AuthorizationCodeConfig`, `code string`
- **Retornos:** `Token`, `error`

ExchangeAuthorizationCode exchanges an OAuth 2.0 authorization code for an
access token and refresh token at [AuthorizationCodeConfig.TokenURL].

#### `type TokenCallback` (named)

```go
type TokenCallback func(Token)
```

TokenCallback is invoked whenever an OAuth 2.0 [TokenSource] obtains a new
or rotated [Token], allowing callers to persist updated tokens.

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
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error)
```

- **Parâmetros:** `cfg ClientCredentialsConfig`
- **Retornos:** `TokenSource`, `error`

ClientCredentials returns a concurrent-safe [TokenSource] that fetches and
caches OAuth 2.0 tokens using the client_credentials grant. Only one refresh
runs at a time; concurrent callers wait while respecting their own contexts,
and canceling one caller does not abort the refresh for others.

```go
func RefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error)
```

- **Parâmetros:** `cfg RefreshTokenConfig`
- **Retornos:** `TokenSource`, `error`

RefreshTokenSource returns a concurrent-safe [TokenSource] that caches
[RefreshTokenConfig.InitialToken] and refreshes it using the refresh_token
grant when expired, applying refresh token rotation automatically and
delivering each new token to [RefreshTokenConfig.OnToken].

#### `type TrackEventResult` (struct)

```go
type TrackEventResult struct {
	// Success reports whether Mautic returned success=1.
	Success bool
	// Tracked reports whether Mautic returned an active contact or device ID.
	Tracked bool
	// ContactID is the numeric Mautic contact ID, or 0 when untracked.
	ContactID int
	// SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
	SessionID Secret
	// DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].
	DeviceID Secret
	// Events holds the raw "events" JSON payload (object or empty array in PHP).
	Events json.RawMessage
}
```

TrackEventResult is the typed JSON response returned by POST /mtc/event.

**Campos:**

- `Success` (`bool`): Success reports whether Mautic returned success=1.
- `Tracked` (`bool`): Tracked reports whether Mautic returned an active contact or device ID.
- `ContactID` (`int`): ContactID is the numeric Mautic contact ID, or 0 when untracked.
- `SessionID` (`Secret`): SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
- `DeviceID` (`Secret`): DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].
- `Events` (`json.RawMessage`): Events holds the raw "events" JSON payload (object or empty array in PHP).

#### `type TrackedContact` (struct)

```go
type TrackedContact struct {
	// ContactID is the numeric Mautic contact ID, or 0 when untracked.
	ContactID int
	// SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
	SessionID Secret
	// DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].
	DeviceID Secret
}
```

TrackedContact is the typed JSON response returned by GET /mtc.

**Campos:**

- `ContactID` (`int`): ContactID is the numeric Mautic contact ID, or 0 when untracked.
- `SessionID` (`Secret`): SessionID is the "sid" value returned by Mautic, wrapped in [Secret].
- `DeviceID` (`Secret`): DeviceID is the "device_id" value returned by Mautic, wrapped in [Secret].

#### `type Tracker` (struct)

```go
type Tracker struct {
	// baseURL is the validated, normalized Mautic instance root URL.
	baseURL *url.URL
	// httpClient is the cloned HTTP client with Jar=nil and CheckRedirect blocked.
	httpClient *http.Client
	// timeout is the per-request timeout applied via context.
	timeout time.Duration
	// userAgent is the fallback User-Agent header.
	userAgent string
	// origin is the optional default Origin header.
	origin string
	// headers holds extra safe default headers.
	headers http.Header
	// maxResponseBytes caps response body reads.
	maxResponseBytes int64
	// logger is the optional privacy-safe debug logger.
	logger *slog.Logger
	// now returns the current time for cookie expiration checks.
	now func() time.Time
	// newRequest constructs HTTP requests (overridable in unit tests).
	newRequest func(ctx context.Context, method, url string, body io.Reader) (*http.Request, error)
}
```

Tracker sends server-side public tracking requests to a Mautic instance
(Mautic 5, 6, and 7) without any REST API credentials. A single [Tracker] is
safe for concurrent use by multiple goroutines; per-visitor cookies live in
caller-managed [*TrackingSession] values.

Because every tracking call can record a page hit or contact event on Mautic,
[Tracker] never retries automatically (not even on GET) and never follows
HTTP redirects automatically.

**Construtores:**

```go
func NewTracker(opts ...TrackerOption) (*Tracker, error)
```

- **Parâmetros:** `opts ...TrackerOption`
- **Retornos:** `*Tracker`, `error`

NewTracker constructs a new credential-free [Tracker] for Mautic's public
tracking endpoints. [WithTrackerBaseURL] is required.

**Métodos:**

```go
func (t *Tracker) DynamicContent(ctx context.Context, session *TrackingSession, slotAlias string, req DynamicContentRequest) (*DynamicContentResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `session *TrackingSession`, `slotAlias string`, `req DynamicContentRequest`
- **Retornos:** `*DynamicContentResult`, `*Response`, `error`

DynamicContent fetches a public Dynamic Web Content (DWC) slot from
GET /dwc/{objectAlias}. HTTP 204 No Content returns Found=false without error.

```go
func (t *Tracker) GetContact(ctx context.Context, session *TrackingSession, visitor VisitorContext) (*TrackedContact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `session *TrackingSession`, `visitor VisitorContext`
- **Retornos:** `*TrackedContact`, `*Response`, `error`

GetContact queries GET /mtc to retrieve the tracked contact and device IDs
for session. It never retries automatically because Mautic can create an
anonymous contact when no session cookie is present.

```go
func (t *Tracker) Identify(ctx context.Context, session *TrackingSession, req IdentifyRequest) (*TrackEventResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `session *TrackingSession`, `req IdentifyRequest`
- **Retornos:** `*TrackEventResult`, `*Response`, `error`

Identify identifies or updates a tracked visitor through POST /mtc/event
using Mautic contact fields marked as "publicly updatable".

```go
func (t *Tracker) ResolveRedirect(ctx context.Context, session *TrackingSession, redirectID string, req RedirectRequest) (*RedirectResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `session *TrackingSession`, `redirectID string`, `req RedirectRequest`
- **Retornos:** `*RedirectResult`, `*Response`, `error`

ResolveRedirect calls Mautic's tracked link endpoint at GET /r/{redirectId}
without following the HTTP 3xx redirect, returning the destination Location
and updating session cookies (including Blocked-Tracking when set).

```go
func (t *Tracker) SubmitForm(ctx context.Context, session *TrackingSession, req PublicFormSubmission) (*PublicFormResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `session *TrackingSession`, `req PublicFormSubmission`
- **Retornos:** `*PublicFormResult`, `*Response`, `error`

SubmitForm submits a public Mautic form to POST /form/submit?ajax=1 using
Mautic's mauticform[...] form encoding and returns the parsed JSON result.
It never retries automatically and never follows redirects.

```go
func (t *Tracker) TrackEmailOpen(ctx context.Context, idHash string, visitor VisitorContext) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `idHash string`, `visitor VisitorContext`
- **Retornos:** `*Response`, `error`

TrackEmailOpen triggers Mautic's email open tracking pixel at
GET /email/{idHash}.gif. It never retries automatically.

```go
func (t *Tracker) TrackPageView(ctx context.Context, session *TrackingSession, event PageViewEvent) (*TrackEventResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `session *TrackingSession`, `event PageViewEvent`
- **Retornos:** `*TrackEventResult`, `*Response`, `error`

TrackPageView records a page view or event via POST /mtc/event, updating
session (when non-nil) from both Set-Cookie headers and the JSON identity
payload. It never retries automatically and never follows redirects.

```go
func (t *Tracker) TrackPixel(ctx context.Context, session *TrackingSession, event PageViewEvent) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `session *TrackingSession`, `event PageViewEvent`
- **Retornos:** `*Response`, `error`

TrackPixel records a page hit via GET /mtracking.gif, returning the response
metadata and updating session cookies. When event.UseEncodedData is true, the
fields are sent encoded in the legacy "d" query parameter. It never retries
automatically.

#### `type TrackerOption` (named)

```go
type TrackerOption func(*trackerConfig) error
```

TrackerOption configures a [Tracker] created by [NewTracker].

**Construtores:**

```go
func WithTrackerAllowInsecureHTTP() TrackerOption
```

- **Retornos:** `TrackerOption`

WithTrackerAllowInsecureHTTP allows plain HTTP base URLs on non-loopback
hosts for [Tracker].

```go
func WithTrackerBaseURL(rawURL string) TrackerOption
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `TrackerOption`

WithTrackerBaseURL sets the Mautic instance base URL for [Tracker] (for
example, "https://mautic.example.com" or "https://example.com/mautic").
Trailing slashes and a trailing "/api" segment are normalized automatically.
Only HTTPS URLs are accepted unless the host is loopback or
[WithTrackerAllowInsecureHTTP] is set.

```go
func WithTrackerHTTPClient(hc *http.Client) TrackerOption
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `TrackerOption`

WithTrackerHTTPClient sets the [*http.Client] cloned by [NewTracker]. The
clone keeps Transport, clears Jar (so visitor sessions never mix), disables
automatic redirects, and applies timeouts per request via context.

```go
func WithTrackerHeader(name, value string) TrackerOption
```

- **Parâmetros:** `name string`, `value string`
- **Retornos:** `TrackerOption`

WithTrackerHeader adds a default header sent on every [Tracker] request. It
rejects invalid header names or values and forbids Authorization,
Proxy-Authorization, Cookie, Host, and Content-Length.

```go
func WithTrackerLogger(logger *slog.Logger) TrackerOption
```

- **Parâmetros:** `logger *slog.Logger`
- **Retornos:** `TrackerOption`

WithTrackerLogger configures an [*slog.Logger] that receives Debug-level
summaries containing only HTTP method, route path (without query string),
status code, and duration. Visitor IP, email, cookies, and form values are
never logged.

```go
func WithTrackerMaxResponseBytes(n int64) TrackerOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `TrackerOption`

WithTrackerMaxResponseBytes sets the maximum number of bytes read from any
[Tracker] response body before returning [ErrResponseTooLarge].

```go
func WithTrackerOrigin(origin string) TrackerOption
```

- **Parâmetros:** `origin string`
- **Retornos:** `TrackerOption`

WithTrackerOrigin sets the default Origin header sent on tracking requests
when [VisitorContext.Origin] is empty.

```go
func WithTrackerTimeout(d time.Duration) TrackerOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `TrackerOption`

WithTrackerTimeout sets the per-request timeout for [Tracker] calls.

```go
func WithTrackerUserAgent(ua string) TrackerOption
```

- **Parâmetros:** `ua string`
- **Retornos:** `TrackerOption`

WithTrackerUserAgent sets the default User-Agent header used when
[VisitorContext.UserAgent] is not provided.

#### `type TrackingCookie` (struct)

```go
type TrackingCookie struct {
	// Name is the HTTP cookie name (for example, "mautic_device_id").
	Name string
	// Value is the opaque cookie value protected by [Secret].
	Value Secret
}
```

TrackingCookie represents a single Mautic tracking cookie persisted by the
caller outside the SDK. Value is wrapped in [Secret] so cookie identifiers
are never printed in logs, errors, or JSON output.

**Campos:**

- `Name` (`string`): Name is the HTTP cookie name (for example, "mautic_device_id").
- `Value` (`Secret`): Value is the opaque cookie value protected by [Secret].

#### `type TrackingSession` (struct)

```go
type TrackingSession struct {
	// ContactID is the numeric Mautic contact identifier (from mtc_id or JSON).
	ContactID int
	// DeviceID is the Mautic device tracking identifier (mautic_device_id),
	// wrapped in [Secret] to avoid leaking visitor identifiers in logs.
	DeviceID Secret
	// RefererID is the last recorded page hit identifier (mautic_referer_id),
	// wrapped in [Secret].
	RefererID Secret
	// Blocked reports whether Mautic signaled Blocked-Tracking for this visitor.
	Blocked bool
	// ExtraCookies holds any additional Mautic cookies (for example,
	// mautic_session_id) with values wrapped in [Secret].
	ExtraCookies []TrackingCookie
}
```

TrackingSession holds the per-visitor Mautic tracking state (contact ID,
device ID, referer hit ID, and any additional tracking cookies returned by
Mautic). Because [Tracker] is stateless and safe for concurrent use across
visitors, callers persist and restore one [TrackingSession] per visitor using
[TrackingSession.ExportCookies] and [ImportTrackingSession] (or the HTTP
cookie helpers [TrackingSession.ExportHTTPCookies] and
[ImportTrackingSessionFromHTTP]).

**Campos:**

- `ContactID` (`int`): ContactID is the numeric Mautic contact identifier (from mtc_id or JSON).
- `DeviceID` (`Secret`): DeviceID is the Mautic device tracking identifier (mautic_device_id),
- `RefererID` (`Secret`): RefererID is the last recorded page hit identifier (mautic_referer_id),
- `Blocked` (`bool`): Blocked reports whether Mautic signaled Blocked-Tracking for this visitor.
- `ExtraCookies` (`[]TrackingCookie`): ExtraCookies holds any additional Mautic cookies (for example,

**Construtores:**

```go
func ImportTrackingSession(cookies []TrackingCookie) *TrackingSession
```

- **Parâmetros:** `cookies []TrackingCookie`
- **Retornos:** `*TrackingSession`

ImportTrackingSession restores a [TrackingSession] from previously exported
[TrackingCookie] entries. Cookies with empty names or values are ignored.

```go
func ImportTrackingSessionFromHTTP(cookies []*http.Cookie) *TrackingSession
```

- **Parâmetros:** `cookies []*http.Cookie`
- **Retornos:** `*TrackingSession`

ImportTrackingSessionFromHTTP builds a [TrackingSession] from incoming HTTP
request cookies (for example, r.Cookies()), importing only recognized Mautic
tracking cookies (mautic_device_id, mtc_id, mautic_referer_id,
mautic_session_id, and Blocked-Tracking) so unrelated application session or
authentication cookies are never forwarded to Mautic.

```go
func NewTrackingSession() *TrackingSession
```

- **Retornos:** `*TrackingSession`

NewTrackingSession returns an empty [TrackingSession] for a new visitor.

**Métodos:**

```go
func (s *TrackingSession) Clear()
```

Clear removes all tracking identifiers and cookies from s (for example, when
a visitor revokes consent).

```go
func (s *TrackingSession) Clone() *TrackingSession
```

- **Retornos:** `*TrackingSession`

Clone returns a deep copy of s. If s is nil, Clone returns nil.

```go
func (s *TrackingSession) ExportCookies() []TrackingCookie
```

- **Retornos:** `[]TrackingCookie`

ExportCookies returns a deterministic, sorted snapshot of all tracking
cookies currently held in s, with every value wrapped in [Secret].

```go
func (s *TrackingSession) ExportHTTPCookies() []*http.Cookie
```

- **Retornos:** `[]*http.Cookie`

ExportHTTPCookies returns [http.Cookie] values suitable for writing back to a
visitor's browser response. Cookies default to Secure=true, HttpOnly=true,
and SameSite=Lax; callers may adjust attributes before calling
http.SetCookie if cross-site delivery is required.

#### `type Tweet` (struct)

```go
type Tweet struct {
	// ID is the tweet identifier.
	ID FlexInt `json:"id"`
	// Name is the internal name.
	Name string `json:"name"`
	// Description is the description.
	Description string `json:"description"`
	// Text is the tweet text content.
	Text string `json:"text"`
	// IsPublished indicates whether the tweet is published.
	IsPublished bool `json:"isPublished"`
	// SentCount is the number of times sent.
	SentCount FlexInt `json:"sentCount"`
	// Category holds the asset category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the tweet was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the tweet was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Tweet represents a Mautic social tweet resource.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the tweet identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the internal name.
- `Description` (`string`) — tag ``json:"description"``: Description is the description.
- `Text` (`string`) — tag ``json:"text"``: Text is the tweet text content.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the tweet is published.
- `SentCount` (`FlexInt`) — tag ``json:"sentCount"``: SentCount is the number of times sent.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the asset category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the tweet was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the tweet was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (t *Tweet) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type TweetInput` (struct)

```go
type TweetInput struct {
	// ID is used in batch edit payloads to identify the target tweet.
	ID *int `json:"id,omitempty"`
	// Name sets the internal name.
	Name *string `json:"name,omitempty"`
	// Description sets the description.
	Description *string `json:"description,omitempty"`
	// Text sets the tweet text body.
	Text *string `json:"text,omitempty"`
	// IsPublished sets whether the tweet is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

TweetInput holds fields for creating, updating, or replacing a [Tweet].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target tweet.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the internal name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the description.
- `Text` (`*string`) — tag ``json:"text,omitempty"``: Text sets the tweet text body.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the tweet is published.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

#### `type TweetsService` (struct)

```go
type TweetsService struct {
	// crud implements the 10 standard tweet routes.
	crud entityCRUD[Tweet, TweetInput]
}
```

TweetsService provides access to Mautic social tweet endpoints.

**Métodos:**

```go
func (s *TweetsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Tweet, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Tweet, error]`

All returns an iterator over all tweets matching opts.

```go
func (s *TweetsService) BatchCreate(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []TweetInput`
- **Retornos:** `BatchResult[Tweet]`, `*Response`, `error`

BatchCreate creates multiple tweets in one request.

```go
func (s *TweetsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Tweet], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Tweet]`, `*Response`, `error`

BatchDelete permanently deletes all tweets listed in ids. Never retried automatically.

```go
func (s *TweetsService) BatchReplace(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []TweetInput`
- **Retornos:** `BatchResult[Tweet]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple tweets.

```go
func (s *TweetsService) BatchUpdate(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []TweetInput`
- **Retornos:** `BatchResult[Tweet]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple tweets.

```go
func (s *TweetsService) Create(ctx context.Context, in TweetInput) (Tweet, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in TweetInput`
- **Retornos:** `Tweet`, `*Response`, `error`

Create creates a new tweet.

```go
func (s *TweetsService) Delete(ctx context.Context, id int) (Tweet, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Tweet`, `*Response`, `error`

Delete permanently deletes tweet id. Never retried automatically.

```go
func (s *TweetsService) Get(ctx context.Context, id int) (Tweet, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Tweet`, `*Response`, `error`

Get retrieves a single tweet by ID.

```go
func (s *TweetsService) List(ctx context.Context, opts ListOptions) (Page[Tweet], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Tweet]`, `*Response`, `error`

List returns a single page of tweets matching opts.

```go
func (s *TweetsService) Replace(ctx context.Context, id int, in TweetInput) (Tweet, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in TweetInput`
- **Retornos:** `Tweet`, `*Response`, `error`

Replace performs a full PUT replacement of tweet id.

```go
func (s *TweetsService) Update(ctx context.Context, id int, in TweetInput) (Tweet, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in TweetInput`
- **Retornos:** `Tweet`, `*Response`, `error`

Update applies a partial PATCH update to tweet id.

#### `type TypesMapResponse` (struct)

```go
type TypesMapResponse struct {
	// Types holds the raw JSON map of available type keys and definitions.
	Types json.RawMessage `json:"types"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TypesMapResponse holds Mautic type catalog responses such as point action
types and point trigger event types.

**Campos:**

- `Types` (`json.RawMessage`) — tag ``json:"types"``: Types holds the raw JSON map of available type keys and definitions.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (t *TypesMapResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type UTMTag` (struct)

```go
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
```

UTMTag represents a UTM tracking record attached to a [Contact].

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the UTM tag record identifier.
- `UTMCampaign` (`string`) — tag ``json:"utmCampaign"``: UTMCampaign is the utm_campaign value.
- `UTMContent` (`string`) — tag ``json:"utmContent"``: UTMContent is the utm_content value.
- `UTMMedium` (`string`) — tag ``json:"utmMedium"``: UTMMedium is the utm_medium value.
- `UTMSource` (`string`) — tag ``json:"utmSource"``: UTMSource is the utm_source value.
- `UTMTerm` (`string`) — tag ``json:"utmTerm"``: UTMTerm is the utm_term value.
- `URL` (`string`) — tag ``json:"url"``: URL is the landing page URL where the UTM tag was recorded.
- `Referer` (`string`) — tag ``json:"referer"``: Referer is the referring URL.
- `UserAgent` (`string`) — tag ``json:"userAgent"``: UserAgent is the visitor's User-Agent string.
- `RemoteHost` (`string`) — tag ``json:"remoteHost"``: RemoteHost is the visitor's remote host.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the UTM tag was recorded.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (u *UTMTag) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type UTMTagInput` (struct)

```go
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
```

UTMTagInput holds fields for adding UTM tags to a contact.

**Campos:**

- `UTMCampaign` (`*string`) — tag ``json:"utm_campaign,omitempty"``: UTMCampaign sets utm_campaign.
- `UTMContent` (`*string`) — tag ``json:"utm_content,omitempty"``: UTMContent sets utm_content.
- `UTMMedium` (`*string`) — tag ``json:"utm_medium,omitempty"``: UTMMedium sets utm_medium.
- `UTMSource` (`*string`) — tag ``json:"utm_source,omitempty"``: UTMSource sets utm_source.
- `UTMTerm` (`*string`) — tag ``json:"utm_term,omitempty"``: UTMTerm sets utm_term.
- `URL` (`*string`) — tag ``json:"url,omitempty"``: URL sets the landing URL.
- `Referer` (`*string`) — tag ``json:"referer,omitempty"``: Referer sets the referring URL.
- `UserAgent` (`*string`) — tag ``json:"useragent,omitempty"``: UserAgent sets the visitor User-Agent.
- `RemoteHost` (`*string`) — tag ``json:"remotehost,omitempty"``: RemoteHost sets the visitor remote host.

#### `type UploadInput` (struct)

```go
type UploadInput struct {
	// Filename is the filename reported in Content-Disposition. Control
	// characters (bytes < 0x20 or 0x7f) are rejected.
	Filename string
	// ContentType is the optional MIME media type validated with
	// [mime.ParseMediaType]. Defaults to "application/octet-stream" when empty.
	ContentType string
	// Body provides the file bytes to stream. Must not be nil.
	Body io.Reader
	// Fields holds optional extra multipart form fields (such as "subDir").
	Fields map[string]string
	// IdleTimeout bounds the maximum pause without transferring a byte during
	// the upload. Defaults to the client's [WithTimeout] duration when zero.
	IdleTimeout time.Duration
}
```

UploadInput describes a file uploaded via multipart/form-data.

If Body also implements [io.Closer], the caller remains responsible for
closing it. If ctx is canceled while an upload is in progress, the upload
function returns promptly without waiting for a blocked Body.Read to
unblock; callers must not reuse Body after cancellation.

**Campos:**

- `Filename` (`string`): Filename is the filename reported in Content-Disposition. Control
- `ContentType` (`string`): ContentType is the optional MIME media type validated with
- `Body` (`io.Reader`): Body provides the file bytes to stream. Must not be nil.
- `Fields` (`map[string]string`): Fields holds optional extra multipart form fields (such as "subDir").
- `IdleTimeout` (`time.Duration`): IdleTimeout bounds the maximum pause without transferring a byte during

#### `type User` (struct)

```go
type User struct {
	// ID is the user identifier.
	ID FlexInt `json:"id"`
	// Username is the login username.
	Username string `json:"username"`
	// FirstName is the user's first name.
	FirstName string `json:"firstName"`
	// LastName is the user's last name.
	LastName string `json:"lastName"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Position is the user's job title.
	Position string `json:"position"`
	// Timezone is the user's IANA timezone.
	Timezone string `json:"timezone"`
	// Locale is the user's UI locale.
	Locale string `json:"locale"`
	// IsPublished indicates whether the user account is active.
	IsPublished bool `json:"isPublished"`
	// Role is the user's assigned access role.
	Role Role `json:"role"`
	// DateAdded is when the user was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the user was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

User represents a Mautic administrative user.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the user identifier.
- `Username` (`string`) — tag ``json:"username"``: Username is the login username.
- `FirstName` (`string`) — tag ``json:"firstName"``: FirstName is the user's first name.
- `LastName` (`string`) — tag ``json:"lastName"``: LastName is the user's last name.
- `Email` (`string`) — tag ``json:"email"``: Email is the user's email address.
- `Position` (`string`) — tag ``json:"position"``: Position is the user's job title.
- `Timezone` (`string`) — tag ``json:"timezone"``: Timezone is the user's IANA timezone.
- `Locale` (`string`) — tag ``json:"locale"``: Locale is the user's UI locale.
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the user account is active.
- `Role` (`Role`) — tag ``json:"role"``: Role is the user's assigned access role.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the user was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the user was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (u *User) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type UserInput` (struct)

```go
type UserInput struct {
	// ID is used in batch edit payloads to identify the target user.
	ID *int `json:"id,omitempty"`
	// Username sets the login username.
	Username *string `json:"username,omitempty"`
	// FirstName sets the first name.
	FirstName *string `json:"firstName,omitempty"`
	// LastName sets the last name.
	LastName *string `json:"lastName,omitempty"`
	// Email sets the email address.
	Email *string `json:"email,omitempty"`
	// Position sets the job title.
	Position *string `json:"position,omitempty"`
	// Timezone sets the IANA timezone.
	Timezone *string `json:"timezone,omitempty"`
	// Locale sets the UI locale.
	Locale *string `json:"locale,omitempty"`
	// IsPublished sets whether the user is active.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Role sets the role ID.
	Role *int `json:"role,omitempty"`
	// PlainPassword sets the password and confirmation pair using [Secret].
	PlainPassword *UserPasswordInput `json:"plainPassword,omitempty"`
}
```

UserInput holds fields for creating, updating, or replacing a [User].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target user.
- `Username` (`*string`) — tag ``json:"username,omitempty"``: Username sets the login username.
- `FirstName` (`*string`) — tag ``json:"firstName,omitempty"``: FirstName sets the first name.
- `LastName` (`*string`) — tag ``json:"lastName,omitempty"``: LastName sets the last name.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email sets the email address.
- `Position` (`*string`) — tag ``json:"position,omitempty"``: Position sets the job title.
- `Timezone` (`*string`) — tag ``json:"timezone,omitempty"``: Timezone sets the IANA timezone.
- `Locale` (`*string`) — tag ``json:"locale,omitempty"``: Locale sets the UI locale.
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the user is active.
- `Role` (`*int`) — tag ``json:"role,omitempty"``: Role sets the role ID.
- `PlainPassword` (`*UserPasswordInput`) — tag ``json:"plainPassword,omitempty"``: PlainPassword sets the password and confirmation pair using [Secret].

#### `type UserPasswordInput` (struct)

```go
type UserPasswordInput struct {
	// Password is the new password wrapped in [Secret].
	Password Secret `json:"password"`
	// Confirm is the password confirmation wrapped in [Secret].
	Confirm Secret `json:"confirm"`
}
```

UserPasswordInput holds a password and confirmation pair for creating or
updating a Mautic [User]. Values are wrapped in [Secret] so they never leak
in logs or formatted output, and are revealed only when marshaled for the
outgoing API request.

**Campos:**

- `Password` (`Secret`) — tag ``json:"password"``: Password is the new password wrapped in [Secret].
- `Confirm` (`Secret`) — tag ``json:"confirm"``: Confirm is the password confirmation wrapped in [Secret].

**Métodos:**

```go
func (p UserPasswordInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], encoding the revealed password pair
for Mautic's plainPassword payload.

#### `type UserSummary` (struct)

```go
type UserSummary struct {
	// ID is the user identifier.
	ID FlexInt `json:"id"`
	// Username is the login username.
	Username string `json:"username"`
	// FirstName is the user's first name.
	FirstName string `json:"firstName"`
	// LastName is the user's last name.
	LastName string `json:"lastName"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UserSummary represents an embedded Mautic user reference (such as a contact
or company owner).

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the user identifier.
- `Username` (`string`) — tag ``json:"username"``: Username is the login username.
- `FirstName` (`string`) — tag ``json:"firstName"``: FirstName is the user's first name.
- `LastName` (`string`) — tag ``json:"lastName"``: LastName is the user's last name.
- `Email` (`string`) — tag ``json:"email"``: Email is the user's email address.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (u UserSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], preserving [UserSummary.Extra].

```go
func (u *UserSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null or [].

#### `type UsersService` (struct)

```go
type UsersService struct {
	// crud implements the 10 standard user routes.
	crud entityCRUD[User, UserInput]
	// client is the owning HTTP client for custom user routes.
	client *Client
}
```

UsersService provides access to Mautic user endpoints.

**Métodos:**

```go
func (s *UsersService) All(ctx context.Context, opts ListOptions) iter.Seq2[User, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[User, error]`

All returns an iterator over all users matching opts.

```go
func (s *UsersService) BatchCreate(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []UserInput`
- **Retornos:** `BatchResult[User]`, `*Response`, `error`

BatchCreate creates multiple users in one request.

```go
func (s *UsersService) BatchDelete(ctx context.Context, ids []int) (BatchResult[User], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[User]`, `*Response`, `error`

BatchDelete permanently deletes all users listed in ids. Never retried automatically.

```go
func (s *UsersService) BatchReplace(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []UserInput`
- **Retornos:** `BatchResult[User]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple users.

```go
func (s *UsersService) BatchUpdate(ctx context.Context, items []UserInput) (BatchResult[User], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []UserInput`
- **Retornos:** `BatchResult[User]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple users.

```go
func (s *UsersService) Create(ctx context.Context, in UserInput) (User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in UserInput`
- **Retornos:** `User`, `*Response`, `error`

Create creates a new user.

```go
func (s *UsersService) Delete(ctx context.Context, id int) (User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `User`, `*Response`, `error`

Delete permanently deletes user id. Never retried automatically.

```go
func (s *UsersService) Get(ctx context.Context, id int) (User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `User`, `*Response`, `error`

Get retrieves a single user by ID.

```go
func (s *UsersService) List(ctx context.Context, opts ListOptions) (Page[User], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[User]`, `*Response`, `error`

List returns a single page of users matching opts.

```go
func (s *UsersService) ListRoles(ctx context.Context) ([]Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Role`, `*Response`, `error`

ListRoles lists roles available to assign to users via GET /api/users/list/roles.

```go
func (s *UsersService) PermissionCheck(ctx context.Context, id int, in PermissionCheckInput) (PermissionCheckResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in PermissionCheckInput`
- **Retornos:** `PermissionCheckResponse`, `*Response`, `error`

PermissionCheck evaluates whether user id has the requested permissions.

```go
func (s *UsersService) Replace(ctx context.Context, id int, in UserInput) (User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in UserInput`
- **Retornos:** `User`, `*Response`, `error`

Replace performs a full PUT replacement of user id.

```go
func (s *UsersService) Self(ctx context.Context) (User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `User`, `*Response`, `error`

Self returns the currently authenticated user via GET /api/users/self.
This endpoint is useful for verifying credentials and connectivity.

```go
func (s *UsersService) Update(ctx context.Context, id int, in UserInput) (User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in UserInput`
- **Retornos:** `User`, `*Response`, `error`

Update applies a partial PATCH update to user id.

#### `type VisitorContext` (struct)

```go
type VisitorContext struct {
	// IP is the visitor's IPv4 or IPv6 address, validated with netip.ParseAddr
	// and forwarded via X-Forwarded-For only when non-empty.
	IP string
	// UserAgent is the visitor's User-Agent string, forwarded only when non-empty.
	UserAgent string
	// Origin overrides the tracker's default Origin header when non-empty.
	Origin string
	// Referer is an optional HTTP Referer header (validated HTTP/HTTPS URL).
	Referer string
	// RespectDoNotTrack sends DNT: 1 when true (honored by Mautic 7+).
	RespectDoNotTrack bool
	// GlobalPrivacyControl sends Sec-GPC: 1 when true (honored by Mautic 7+).
	GlobalPrivacyControl bool
}
```

VisitorContext carries optional per-visitor HTTP metadata forwarded to Mautic
only when explicitly provided by the caller.

**Campos:**

- `IP` (`string`): IP is the visitor's IPv4 or IPv6 address, validated with netip.ParseAddr
- `UserAgent` (`string`): UserAgent is the visitor's User-Agent string, forwarded only when non-empty.
- `Origin` (`string`): Origin overrides the tracker's default Origin header when non-empty.
- `Referer` (`string`): Referer is an optional HTTP Referer header (validated HTTP/HTTPS URL).
- `RespectDoNotTrack` (`bool`): RespectDoNotTrack sends DNT: 1 when true (honored by Mautic 7+).
- `GlobalPrivacyControl` (`bool`): GlobalPrivacyControl sends Sec-GPC: 1 when true (honored by Mautic 7+).

#### `type Webhook` (struct)

```go
type Webhook struct {
	// ID is the webhook identifier.
	ID FlexInt `json:"id"`
	// Name is the webhook name.
	Name string `json:"name"`
	// Description is the webhook description.
	Description string `json:"description"`
	// WebhookURL is the destination URL receiving webhook POSTs.
	WebhookURL string `json:"webhookUrl"`
	// Secret is the HMAC-SHA256 signing secret configured for this webhook,
	// wrapped in [Secret] so it is never logged or accidentally serialized.
	Secret Secret `json:"secret"`
	// EventsOrderbyDir is the event ordering direction ("ASC" or "DESC").
	EventsOrderbyDir string `json:"eventsOrderbyDir"`
	// IsPublished indicates whether the webhook is active.
	IsPublished bool `json:"isPublished"`
	// Triggers lists the subscribed event trigger keys.
	Triggers []string `json:"triggers"`
	// Category holds the webhook category summary, if assigned.
	Category *CategorySummary `json:"category"`
	// DateAdded is when the webhook was created.
	DateAdded Timestamp `json:"dateAdded"`
	// DateModified is when the webhook was last updated.
	DateModified Timestamp `json:"dateModified"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Webhook represents a Mautic webhook subscription.

**Campos:**

- `ID` (`FlexInt`) — tag ``json:"id"``: ID is the webhook identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the webhook name.
- `Description` (`string`) — tag ``json:"description"``: Description is the webhook description.
- `WebhookURL` (`string`) — tag ``json:"webhookUrl"``: WebhookURL is the destination URL receiving webhook POSTs.
- `Secret` (`Secret`) — tag ``json:"secret"``: Secret is the HMAC-SHA256 signing secret configured for this webhook,
- `EventsOrderbyDir` (`string`) — tag ``json:"eventsOrderbyDir"``: EventsOrderbyDir is the event ordering direction ("ASC" or "DESC").
- `IsPublished` (`bool`) — tag ``json:"isPublished"``: IsPublished indicates whether the webhook is active.
- `Triggers` (`[]string`) — tag ``json:"triggers"``: Triggers lists the subscribed event trigger keys.
- `Category` (`*CategorySummary`) — tag ``json:"category"``: Category holds the webhook category summary, if assigned.
- `DateAdded` (`Timestamp`) — tag ``json:"dateAdded"``: DateAdded is when the webhook was created.
- `DateModified` (`Timestamp`) — tag ``json:"dateModified"``: DateModified is when the webhook was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (w *Webhook) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type WebhookEvent` (struct)

```go
type WebhookEvent struct {
	// Type is the Mautic event type key (for example, "mautic.lead_post_save_new").
	Type WebhookEventType
	// Payload is the raw JSON object for this event occurrence.
	Payload json.RawMessage
}
```

WebhookEvent represents a single event occurrence extracted from a Mautic
webhook delivery.

**Campos:**

- `Type` (`WebhookEventType`): Type is the Mautic event type key (for example, "mautic.lead_post_save_new").
- `Payload` (`json.RawMessage`): Payload is the raw JSON object for this event occurrence.

#### `type WebhookEventType` (named)

```go
type WebhookEventType string
```

WebhookEventType identifies a Mautic webhook event key in a delivered payload.

#### `type WebhookInput` (struct)

```go
type WebhookInput struct {
	// ID is used in batch edit payloads to identify the target webhook.
	ID *int `json:"id,omitempty"`
	// Name sets the webhook name.
	Name *string `json:"name,omitempty"`
	// Description sets the webhook description.
	Description *string `json:"description,omitempty"`
	// WebhookURL sets the destination URL.
	WebhookURL *string `json:"webhookUrl,omitempty"`
	// Secret sets the signing secret wrapped in [Secret]. Revealed only when
	// marshaling the outgoing API request.
	Secret *Secret `json:"secret,omitempty"`
	// EventsOrderbyDir sets the ordering direction ("ASC" or "DESC").
	EventsOrderbyDir *string `json:"eventsOrderbyDir,omitempty"`
	// IsPublished sets whether the webhook is published.
	IsPublished *bool `json:"isPublished,omitempty"`
	// Triggers sets the list of subscribed event trigger keys.
	Triggers []string `json:"triggers,omitempty"`
	// Category sets the category ID.
	Category *int `json:"category,omitempty"`
}
```

WebhookInput holds fields for creating, updating, or replacing a [Webhook].

**Campos:**

- `ID` (`*int`) — tag ``json:"id,omitempty"``: ID is used in batch edit payloads to identify the target webhook.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the webhook name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description sets the webhook description.
- `WebhookURL` (`*string`) — tag ``json:"webhookUrl,omitempty"``: WebhookURL sets the destination URL.
- `Secret` (`*Secret`) — tag ``json:"secret,omitempty"``: Secret sets the signing secret wrapped in [Secret]. Revealed only when
- `EventsOrderbyDir` (`*string`) — tag ``json:"eventsOrderbyDir,omitempty"``: EventsOrderbyDir sets the ordering direction ("ASC" or "DESC").
- `IsPublished` (`*bool`) — tag ``json:"isPublished,omitempty"``: IsPublished sets whether the webhook is published.
- `Triggers` (`[]string`) — tag ``json:"triggers,omitempty"``: Triggers sets the list of subscribed event trigger keys.
- `Category` (`*int`) — tag ``json:"category,omitempty"``: Category sets the category ID.

**Métodos:**

```go
func (w WebhookInput) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler], revealing [WebhookInput.Secret]
only when serializing the outgoing HTTP request body.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures [VerifyWebhook], [ParseWebhook], and [ReadWebhook].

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

WithWebhookMaxBytes overrides the maximum accepted webhook body size
(default [DefaultMaxWebhookBytes]). Non-positive values keep the default.

#### `type WebhookPayload` (struct)

```go
type WebhookPayload struct {
	// Timestamp is the top-level ISO 8601 timestamp included by Mautic, if present.
	Timestamp Timestamp
	// Events maps each Mautic event type key to its list of raw event payloads.
	Events map[WebhookEventType][]json.RawMessage
}
```

WebhookPayload models a verified Mautic webhook delivery, which may contain
multiple event types and multiple occurrences per event type (especially in
queued delivery mode).

Security note: Mautic signs only the raw HTTP body in Webhook-Signature and
does not sign a separate timestamp header. Replay protection (such as
deduplicating delivered event payloads or enforcing timestamp freshness) must
be implemented by the receiver.

**Campos:**

- `Timestamp` (`Timestamp`): Timestamp is the top-level ISO 8601 timestamp included by Mautic, if present.
- `Events` (`map[WebhookEventType][]json.RawMessage`): Events maps each Mautic event type key to its list of raw event payloads.

**Construtores:**

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookPayload, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookPayload`, `error`

ParseWebhook verifies the webhook signature with [VerifyWebhook] and decodes
payload into a multi-event [WebhookPayload].

```go
func ReadWebhook(r io.Reader, header http.Header, secret Secret, opts ...WebhookOption) (WebhookPayload, error)
```

- **Parâmetros:** `r io.Reader`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookPayload`, `error`

ReadWebhook reads the webhook body from r up to the configured byte limit,
verifies its signature, and decodes it into a [WebhookPayload].

**Métodos:**

```go
func (p WebhookPayload) AllEvents() []WebhookEvent
```

- **Retornos:** `[]WebhookEvent`

AllEvents flattens [WebhookPayload.Events] into a deterministic slice sorted
by event type name, preserving the original array order within each type.

#### `type WebhookTriggersResponse` (struct)

```go
type WebhookTriggersResponse struct {
	// Triggers holds the raw JSON map of trigger keys to metadata.
	Triggers json.RawMessage `json:"triggers"`
	// Extra preserves any undocumented fields returned by Mautic.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookTriggersResponse holds available webhook triggers returned by
GET /api/hooks/triggers.

**Campos:**

- `Triggers` (`json.RawMessage`) — tag ``json:"triggers"``: Triggers holds the raw JSON map of trigger keys to metadata.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any undocumented fields returned by Mautic.

**Métodos:**

```go
func (r *WebhookTriggersResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implements [json.Unmarshaler], preserving unknown fields and accepting null.

#### `type WebhooksService` (struct)

```go
type WebhooksService struct {
	// crud implements the 10 standard webhook routes.
	crud entityCRUD[Webhook, WebhookInput]
	// client is the owning HTTP client for custom webhook routes.
	client *Client
}
```

WebhooksService provides access to Mautic webhook management endpoints.

**Métodos:**

```go
func (s *WebhooksService) All(ctx context.Context, opts ListOptions) iter.Seq2[Webhook, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Webhook, error]`

All returns an iterator over all webhooks matching opts.

```go
func (s *WebhooksService) BatchCreate(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []WebhookInput`
- **Retornos:** `BatchResult[Webhook]`, `*Response`, `error`

BatchCreate creates multiple webhooks in one request.

```go
func (s *WebhooksService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Webhook], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ids []int`
- **Retornos:** `BatchResult[Webhook]`, `*Response`, `error`

BatchDelete permanently deletes all webhooks listed in ids. Never retried automatically.

```go
func (s *WebhooksService) BatchReplace(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []WebhookInput`
- **Retornos:** `BatchResult[Webhook]`, `*Response`, `error`

BatchReplace performs a full PUT replacement of multiple webhooks.

```go
func (s *WebhooksService) BatchUpdate(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `items []WebhookInput`
- **Retornos:** `BatchResult[Webhook]`, `*Response`, `error`

BatchUpdate applies partial PATCH updates to multiple webhooks.

```go
func (s *WebhooksService) Create(ctx context.Context, in WebhookInput) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WebhookInput`
- **Retornos:** `Webhook`, `*Response`, `error`

Create creates a new webhook subscription.

```go
func (s *WebhooksService) Delete(ctx context.Context, id int) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Webhook`, `*Response`, `error`

Delete permanently deletes webhook id. Never retried automatically.

```go
func (s *WebhooksService) Get(ctx context.Context, id int) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`
- **Retornos:** `Webhook`, `*Response`, `error`

Get retrieves a single webhook by ID.

```go
func (s *WebhooksService) List(ctx context.Context, opts ListOptions) (Page[Webhook], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Webhook]`, `*Response`, `error`

List returns a single page of webhooks matching opts.

```go
func (s *WebhooksService) Replace(ctx context.Context, id int, in WebhookInput) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in WebhookInput`
- **Retornos:** `Webhook`, `*Response`, `error`

Replace performs a full PUT replacement of webhook id.

WARNING: Mautic PUT clears omitted fields and creates a new record if id
does not exist. Prefer [WebhooksService.Update] (PATCH) for partial edits.

```go
func (s *WebhooksService) Triggers(ctx context.Context) (WebhookTriggersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `WebhookTriggersResponse`, `*Response`, `error`

Triggers lists all webhook event triggers available in the Mautic instance.

```go
func (s *WebhooksService) Update(ctx context.Context, id int, in WebhookInput) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id int`, `in WebhookInput`
- **Retornos:** `Webhook`, `*Response`, `error`

Update applies a partial PATCH update to webhook id.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/mautic/examples/basic"
```

Command basic demonstrates authenticating with Mautic via environment variables.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/mautic/examples/oauth2"
```

Command oauth2 demonstrates authenticating with Mautic using OAuth 2.0 client credentials.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/mautic/examples/tracking"
```

Command tracking demonstrates server-side Mautic tracking with explicit
consent checking and a clean no-tracking path when the visitor declines.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/mautic/examples/webhook"
```

Command webhook demonstrates verifying and decoding Mautic webhook deliveries.

## Pacote `mautictest`

```go
import "github.com/promovaweb/go-sdk/connectors/mautic/mautictest"
```

Package mautictest provides a strict in-memory fake Mautic REST API v1
server and webhook signing helpers for deterministic tests without network
access.

### Funções

```go
func SignWebhook(payload []byte, secret mautic.Secret) string
```

- **Parâmetros:** `payload []byte`, `secret mautic.Secret`
- **Retornos:** `string`

SignWebhook computes the Mautic base64-encoded HMAC-SHA256 signature for
payload and secret, matching the Webhook-Signature header sent by Mautic.

```go
func WebhookHeaders(payload []byte, secret mautic.Secret, originBaseURL string) http.Header
```

- **Parâmetros:** `payload []byte`, `secret mautic.Secret`, `originBaseURL string`
- **Retornos:** `http.Header`

WebhookHeaders builds HTTP headers carrying a valid Webhook-Signature for
payload and secret, along with Content-Type and X-Origin-Base-URL.

### Tipos

#### `type Server` (struct)

```go
type Server struct {
	// httpServer is the backing httptest.Server.
	httpServer *httptest.Server
	// mu guards mutable server configuration and request records.
	mu sync.Mutex
	// username is the expected Basic Auth username (default "mautic-user").
	username string
	// password is the expected Basic Auth password (default "mautic-pass").
	password string
	// bearerToken is the accepted Bearer token (default "test-access-token").
	bearerToken string
	// mauticVersion is emitted in the Mautic-Version response header.
	mauticVersion string
	// requests records every HTTP "METHOD /path" handled by the server.
	requests []string
	// failNext holds a one-shot status code to inject on the next API request.
	failNext int
}
```

Server is a strict in-memory fake Mautic REST API v1 server for unit tests.
It validates authentication, rejects credentials in query parameters, rejects
unknown paths and disallowed HTTP methods, and serves all 363 REST v1 routes.

**Construtores:**

```go
func NewServer() *Server
```

- **Retornos:** `*Server`

NewServer starts a new strict in-memory fake Mautic server. Callers must
call [Server.Close] when finished.

**Métodos:**

```go
func (s *Server) Client(opts ...mautic.Option) (*mautic.Client, error)
```

- **Parâmetros:** `opts ...mautic.Option`
- **Retornos:** `*mautic.Client`, `error`

Client constructs a [*mautic.Client] preconfigured to talk to s with valid
Basic Auth credentials and any additional opts.

```go
func (s *Server) Close()
```

Close shuts down the fake Mautic server.

```go
func (s *Server) FailNext(statusCode int)
```

- **Parâmetros:** `statusCode int`

FailNext causes the next API request to return statusCode as a Mautic v1
error payload.

```go
func (s *Server) Requests() []string
```

- **Retornos:** `[]string`

Requests returns a copy of the recorded "METHOD /path" entries received by s.

```go
func (s *Server) Tracker(opts ...mautic.TrackerOption) (*mautic.Tracker, error)
```

- **Parâmetros:** `opts ...mautic.TrackerOption`
- **Retornos:** `*mautic.Tracker`, `error`

Tracker constructs a credential-free [*mautic.Tracker] preconfigured to talk
to s with any additional opts.

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake Mautic server.

