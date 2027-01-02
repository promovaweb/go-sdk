# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/orkesio`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 4 pacote(s), 306 tipo(s), 31 função(ões), 264 método(s), 9 constante(s), 23 variável(is)

## Pacote `orkesio`

```go
import "github.com/promovaweb/go-sdk/connectors/orkesio"
```

Package orkesio is a Go SDK for the Orkesio API
(https://orkesio.com/docs/), built exclusively with the Go standard library
(zero external dependencies).

# Authentication

Every client requires the account's Server URL via [WithBaseURL] (or
ORKESIO_BASE_URL in [NewClientFromEnv]). Inbox endpoints authenticate using
the "token" and "inboxid" HTTP headers ([WithToken], [WithInboxID]), while
server-level administrative endpoints authenticate exclusively with
"admintoken" ([WithAdminToken]). Authorization: Bearer and URL query tokens
are never used.

# Safety and Concurrency

A [Client] is safe for concurrent use by multiple goroutines. Write methods
(POST, PUT, PATCH, DELETE) never retry automatically and never follow
redirects, preventing accidental duplicate messages to real recipients.

### Constantes

- `DefaultSSEIdleTimeout` = `90 * time.Second`: DefaultSSEIdleTimeout is the default inactivity timeout for GET /events.
- `DefaultWebhookTolerance` = `5 * time.Minute`: DefaultWebhookTolerance is the default maximum age or future skew allowed for
- `Version` = `"0.3.3"`: Version is the semantic version of the orkesio-sdk-go module.
- `WebhookIDHeader` = `"Webhook-Id"`: WebhookIDHeader carries the unique event ID (same across retries).
- `WebhookSignatureHeader` = `"Webhook-Signature"`: WebhookSignatureHeader carries one or more space-separated "v1,<base64>"
- `WebhookTimestampHeader` = `"Webhook-Timestamp"`: WebhookTimestampHeader carries the Unix timestamp in seconds when the

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrDisconnected`: ErrDisconnected matches HTTP 503 Service Unavailable responses with code
- `ErrEventTooLarge`: ErrEventTooLarge is yielded when a single SSE event exceeds
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidEvent`: ErrInvalidEvent matches [*EventDecodeError] when a complete SSE event
- `ErrInvalidSignature`: ErrInvalidSignature is returned by [VerifyWebhook] and [ParseWebhook] when
- `ErrMissingAdminToken`: ErrMissingAdminToken is returned when an administrative endpoint is called
- `ErrMissingBaseURL`: ErrMissingBaseURL is returned by [NewClient] when no base URL is configured.
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither a token
- `ErrMissingInboxID`: ErrMissingInboxID is returned when an inbox-scoped endpoint is called
- `ErrMissingToken`: ErrMissingToken is returned when an inbox or token-scoped endpoint is called
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrNotImplemented`: ErrNotImplemented matches HTTP 501 Not Implemented responses (for example,
- `ErrOneChangePerRequest`: ErrOneChangePerRequest is returned locally when an endpoint restricted by
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrStreamClosed`: ErrStreamClosed is yielded when the server closes the SSE stream and
- `ErrStreamIdleTimeout`: ErrStreamIdleTimeout is yielded when no bytes (not even ": ping") arrive
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrUnexpectedContentType`: ErrUnexpectedContentType is yielded when GET /events returns a 2xx
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable matches [*WriteResponseError] when a write

### Funções

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhook validates an Orkesio Standard Webhooks delivery using
constant-time HMAC-SHA256 verification over
"<Webhook-Id>.<Webhook-Timestamp>.<payload>" with the base64-decoded secret
key (stripping any "whsec_" prefix) and enforces timestamp replay tolerance.
Multiple space-separated "v1,<base64>" signatures in Webhook-Signature are
accepted for key rotation. It returns [ErrInvalidSignature] on any failure.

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
	// Field is the input field reported by the Orkesio API for validation errors,
	// if present (for example, "inboxid" or "choices[1].title").
	Field string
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

APIError represents an HTTP error response returned by the Orkesio API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code parsed from the response body, if
- `Message` (`string`): Message is the human-readable error message parsed from the response body,
- `Field` (`string`): Field is the input field reported by the Orkesio API for validation errors,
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
[APIError.StatusCode].

#### `type AccessCreateParams` (struct)

```go
type AccessCreateParams struct {
	// Name is the human-readable label for the new access.
	Name string `json:"name"`
	// Level is the permission level granted to the new access.
	Level AccessLevel `json:"level"`
}
```

AccessCreateParams configures [AccessesService.Create] (preview).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the human-readable label for the new access.
- `Level` (`AccessLevel`) — tag ``json:"level"``: Level is the permission level granted to the new access.

#### `type AccessInbox` (struct)

```go
type AccessInbox struct {
	// ID is the inbox identifier.
	ID string `json:"id,omitempty"`
	// InboxID is the inbox identifier used in the "inboxid" header.
	InboxID string `json:"inbox_id,omitempty"`
	// Account is the connected WhatsApp number or channel account identifier.
	Account string `json:"account,omitempty"`
	// Name is the inbox display name.
	Name string `json:"name,omitempty"`
	// Phone is the connected phone number, when available.
	Phone string `json:"phone,omitempty"`
	// Channel is the channel name (for example, "whatsapp_web").
	Channel string `json:"channel,omitempty"`
}
```

AccessInbox describes an inbox accessible by the current token (preview).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the inbox identifier.
- `InboxID` (`string`) — tag ``json:"inbox_id,omitempty"``: InboxID is the inbox identifier used in the "inboxid" header.
- `Account` (`string`) — tag ``json:"account,omitempty"``: Account is the connected WhatsApp number or channel account identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the inbox display name.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the connected phone number, when available.
- `Channel` (`string`) — tag ``json:"channel,omitempty"``: Channel is the channel name (for example, "whatsapp_web").

#### `type AccessLevel` (named)

```go
type AccessLevel string
```

AccessLevel is the hierarchical permission level of an [InboxAccess].

#### `type AccessMe` (struct)

```go
type AccessMe struct {
	// ID is the access identifier (empty for the main token).
	ID string `json:"id,omitempty"`
	// Name is the access name.
	Name string `json:"name,omitempty"`
	// Level is the effective permission level.
	Level AccessLevel `json:"level,omitempty"`
	// InboxID is the originating inbox identifier.
	InboxID string `json:"inbox_id,omitempty"`
	// Inboxes lists all inboxes the token can operate on.
	Inboxes []AccessInbox `json:"inboxes,omitempty"`
	// Principal reports whether this is the inbox main token.
	Principal bool `json:"principal,omitempty"`
}
```

AccessMe represents the response of GET /access/me (preview).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the access identifier (empty for the main token).
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the access name.
- `Level` (`AccessLevel`) — tag ``json:"level,omitempty"``: Level is the effective permission level.
- `InboxID` (`string`) — tag ``json:"inbox_id,omitempty"``: InboxID is the originating inbox identifier.
- `Inboxes` (`[]AccessInbox`) — tag ``json:"inboxes,omitempty"``: Inboxes lists all inboxes the token can operate on.
- `Principal` (`bool`) — tag ``json:"principal,omitempty"``: Principal reports whether this is the inbox main token.

#### `type AccessUpdateParams` (struct)

```go
type AccessUpdateParams struct {
	// Name updates the access label when non-nil.
	Name *string `json:"name,omitempty"`
	// Level updates the permission level when non-nil.
	Level *AccessLevel `json:"level,omitempty"`
}
```

AccessUpdateParams configures [AccessesService.Update] (preview).

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the access label when non-nil.
- `Level` (`*AccessLevel`) — tag ``json:"level,omitempty"``: Level updates the permission level when non-nil.

#### `type AccessesService` (struct)

```go
type AccessesService struct {
	// client is the parent HTTP client.
	client *Client
}
```

AccessesService manages scoped access tokens for an inbox or inbox group.

Preview: all endpoints in this service are marked as preview (unstable) in
Orkesio API 3.1.8 and their contract may change. None of these routes
require the "inboxid" header; only the "token" header is sent.

**Métodos:**

```go
func (s *AccessesService) Create(ctx context.Context, params AccessCreateParams) (InboxAccess, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params AccessCreateParams`
- **Retornos:** `InboxAccess`, `*Response`, `error`

Create creates a new scoped access token (POST /inbox/access).

Preview: unstable in Orkesio API 3.1.8. Requires token only. This operation
is never retried automatically.

```go
func (s *AccessesService) Delete(ctx context.Context, accessID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accessID string`
- **Retornos:** `*Response`, `error`

Delete revokes and deletes a scoped access (DELETE /inbox/access/{access_id}).

Preview: unstable in Orkesio API 3.1.8. Warning: revokes access permanently
and is never retried automatically.

```go
func (s *AccessesService) List(ctx context.Context) ([]InboxAccess, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]InboxAccess`, `*Response`, `error`

List returns all scoped accesses visible to the token (GET /inbox/access).

Preview: unstable in Orkesio API 3.1.8. Requires token only.

```go
func (s *AccessesService) Me(ctx context.Context) (AccessMe, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AccessMe`, `*Response`, `error`

Me returns the identity, permission level, and accessible inboxes for the
current token (GET /access/me).

Preview: unstable in Orkesio API 3.1.8. Requires token only.

```go
func (s *AccessesService) RotateToken(ctx context.Context, accessID string) (InboxAccess, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accessID string`
- **Retornos:** `InboxAccess`, `*Response`, `error`

RotateToken rotates the secret token of a scoped access
(POST /inbox/access/{access_id}/token/rotate). The previous access token is
invalidated immediately.

Preview: unstable in Orkesio API 3.1.8. Requires token only. This operation
is never retried automatically.

```go
func (s *AccessesService) Update(ctx context.Context, accessID string, params AccessUpdateParams) (InboxAccess, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accessID string`, `params AccessUpdateParams`
- **Retornos:** `InboxAccess`, `*Response`, `error`

Update modifies an existing scoped access (PATCH /inbox/access/{access_id}).
Note: this is one of the three Orkesio PATCH/POST routes that place the ID in
the URL path rather than the body.

Preview: unstable in Orkesio API 3.1.8. Requires token only. This operation
is never retried automatically.

#### `type AccountService` (struct)

```go
type AccountService struct {
	// client is the parent HTTP client.
	client *Client
}
```

AccountService provides WhatsApp account privacy, linked devices, history
sync status, and new-conversation limit operations.

**Métodos:**

```go
func (s *AccountService) GetPrivacy(ctx context.Context) (InboxPrivacy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `InboxPrivacy`, `*Response`, `error`

GetPrivacy returns the WhatsApp account privacy settings (GET /inbox/privacy).

```go
func (s *AccountService) HistorySyncStatus(ctx context.Context) (HistorySyncStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `HistorySyncStatus`, `*Response`, `error`

HistorySyncStatus returns the initial history synchronization status
(GET /inbox/history-sync).

```go
func (s *AccountService) ListDevices(ctx context.Context) (InboxDevices, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `InboxDevices`, `*Response`, `error`

ListDevices lists all devices linked to the WhatsApp account
(GET /inbox/devices).

```go
func (s *AccountService) MessageLimits(ctx context.Context) (WhatsAppMessageLimits, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `WhatsAppMessageLimits`, `*Response`, `error`

MessageLimits returns the WhatsApp new-conversation limits for the inbox
(GET /inbox/limits).

```go
func (s *AccountService) UpdatePrivacy(ctx context.Context, params InboxPrivacyUpdateParams) (InboxPrivacy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params InboxPrivacyUpdateParams`
- **Retornos:** `InboxPrivacy`, `*Response`, `error`

UpdatePrivacy updates WhatsApp account privacy settings (PATCH /inbox/privacy).
This operation is never retried automatically.

#### `type AdminRestartResult` (struct)

```go
type AdminRestartResult struct {
	// Success reports whether the restart was scheduled.
	Success bool `json:"success,omitempty"`
	// Message is a human-readable confirmation.
	Message string `json:"message,omitempty"`
	// Reason echoes the optional restart reason.
	Reason string `json:"reason,omitempty"`
	// DelayMS is the delay in milliseconds before restart.
	DelayMS int `json:"delay_ms,omitempty"`
	// Timestamp is the server timestamp string.
	Timestamp string `json:"timestamp,omitempty"`
}
```

AdminRestartResult represents the response of POST /admin/restart.

**Campos:**

- `Success` (`bool`) — tag ``json:"success,omitempty"``: Success reports whether the restart was scheduled.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is a human-readable confirmation.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason echoes the optional restart reason.
- `DelayMS` (`int`) — tag ``json:"delay_ms,omitempty"``: DelayMS is the delay in milliseconds before restart.
- `Timestamp` (`string`) — tag ``json:"timestamp,omitempty"``: Timestamp is the server timestamp string.

#### `type AdminTokenRotation` (struct)

```go
type AdminTokenRotation struct {
	// Success reports whether the admin token was rotated.
	Success bool `json:"success,omitempty"`
	// Message is a human-readable confirmation.
	Message string `json:"message,omitempty"`
	// AdminToken holds the newly issued administrator token.
	AdminToken Secret `json:"admin_token,omitzero"`
	// LicenseSyncTriggered reports whether license sync was triggered.
	LicenseSyncTriggered bool `json:"license_sync_triggered,omitempty"`
	// LicenseSynced reports whether license sync completed.
	LicenseSynced bool `json:"license_synced,omitempty"`
	// Timestamp is the server timestamp string.
	Timestamp string `json:"timestamp,omitempty"`
}
```

AdminTokenRotation represents the response of POST /admin/token/rotate.

**Campos:**

- `Success` (`bool`) — tag ``json:"success,omitempty"``: Success reports whether the admin token was rotated.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is a human-readable confirmation.
- `AdminToken` (`Secret`) — tag ``json:"admin_token,omitzero"``: AdminToken holds the newly issued administrator token.
- `LicenseSyncTriggered` (`bool`) — tag ``json:"license_sync_triggered,omitempty"``: LicenseSyncTriggered reports whether license sync was triggered.
- `LicenseSynced` (`bool`) — tag ``json:"license_synced,omitempty"``: LicenseSynced reports whether license sync completed.
- `Timestamp` (`string`) — tag ``json:"timestamp,omitempty"``: Timestamp is the server timestamp string.

#### `type AssignedUser` (struct)

```go
type AssignedUser struct {
	// ID is the assigned user identifier.
	ID string `json:"id,omitempty"`
	// Name is the assigned user display name.
	Name string `json:"name,omitempty"`
}
```

AssignedUser describes the agent assigned to a [Chat].

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the assigned user identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the assigned user display name.

#### `type Author` (struct)

```go
type Author struct {
	// ID is the channel sender identifier (JID).
	ID string `json:"id,omitempty"`
	// Phone is the sender phone number, when available.
	Phone string `json:"phone,omitempty"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Name is the sender display name.
	Name string `json:"name,omitempty"`
	// Username is the sender @username, when available.
	Username string `json:"username,omitempty"`
	// PictureURL is the sender profile picture URL, when available.
	PictureURL string `json:"picture_url,omitempty"`
}
```

Author identifies the sender of a [Message].

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the channel sender identifier (JID).
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the sender phone number, when available.
- `LID` (`string`) — tag ``json:"lid,omitempty"``: LID is the WhatsApp linked identifier, when available.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the sender display name.
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the sender @username, when available.
- `PictureURL` (`string`) — tag ``json:"picture_url,omitempty"``: PictureURL is the sender profile picture URL, when available.

#### `type BlockContactParams` (struct)

```go
type BlockContactParams struct {
	// ContactID is the phone number or JID of the contact to block.
	ContactID string `json:"contact_id"`
}
```

BlockContactParams configures [BlocksService.Block].

**Campos:**

- `ContactID` (`string`) — tag ``json:"contact_id"``: ContactID is the phone number or JID of the contact to block.

#### `type BlocksService` (struct)

```go
type BlocksService struct {
	// client is the parent HTTP client.
	client *Client
}
```

BlocksService manages blocked contacts on the WhatsApp account.

**Métodos:**

```go
func (s *BlocksService) Block(ctx context.Context, params BlockContactParams) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params BlockContactParams`
- **Retornos:** `[]string`, `*Response`, `error`

Block blocks a contact (PUT /blocks). This operation is never retried
automatically.

```go
func (s *BlocksService) List(ctx context.Context) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]string`, `*Response`, `error`

List returns all blocked contacts (GET /blocks).

```go
func (s *BlocksService) Unblock(ctx context.Context, contactID string) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `contactID string`
- **Retornos:** `[]string`, `*Response`, `error`

Unblock unblocks a contact (DELETE /blocks/{contact_id}). This operation is
never retried automatically.

#### `type BusinessAddress` (struct)

```go
type BusinessAddress struct {
	// Street1 is the primary street address line.
	Street1 string `json:"street1,omitempty"`
	// Street2 is the secondary street address line.
	Street2 string `json:"street2,omitempty"`
	// City is the city name.
	City string `json:"city,omitempty"`
	// Region is the state or province.
	Region string `json:"region,omitempty"`
	// PostalCode is the postal/ZIP code.
	PostalCode string `json:"postal_code,omitempty"`
	// CountryCode is the ISO country code.
	CountryCode string `json:"country_code,omitempty"`
}
```

BusinessAddress holds an importer physical address on [BusinessComplianceInfo].

**Campos:**

- `Street1` (`string`) — tag ``json:"street1,omitempty"``: Street1 is the primary street address line.
- `Street2` (`string`) — tag ``json:"street2,omitempty"``: Street2 is the secondary street address line.
- `City` (`string`) — tag ``json:"city,omitempty"``: City is the city name.
- `Region` (`string`) — tag ``json:"region,omitempty"``: Region is the state or province.
- `PostalCode` (`string`) — tag ``json:"postal_code,omitempty"``: PostalCode is the postal/ZIP code.
- `CountryCode` (`string`) — tag ``json:"country_code,omitempty"``: CountryCode is the ISO country code.

#### `type BusinessCategory` (struct)

```go
type BusinessCategory struct {
	// ID is the category identifier.
	ID string `json:"id,omitempty"`
	// Name is the category display name.
	Name string `json:"name,omitempty"`
}
```

BusinessCategory represents a WhatsApp Business category.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the category identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the category display name.

#### `type BusinessComplianceInfo` (struct)

```go
type BusinessComplianceInfo struct {
	// CountryCodeOrigin is the ISO country code of origin.
	CountryCodeOrigin string `json:"country_code_origin,omitempty"`
	// ImporterName is the registered importer name.
	ImporterName string `json:"importer_name,omitempty"`
	// ImporterAddress is the physical address of the importer.
	ImporterAddress *BusinessAddress `json:"importer_address,omitempty"`
}
```

BusinessComplianceInfo holds regulatory compliance metadata for a
[CatalogProduct].

**Campos:**

- `CountryCodeOrigin` (`string`) — tag ``json:"country_code_origin,omitempty"``: CountryCodeOrigin is the ISO country code of origin.
- `ImporterName` (`string`) — tag ``json:"importer_name,omitempty"``: ImporterName is the registered importer name.
- `ImporterAddress` (`*BusinessAddress`) — tag ``json:"importer_address,omitempty"``: ImporterAddress is the physical address of the importer.

#### `type BusinessHours` (struct)

```go
type BusinessHours struct {
	// Timezone is the IANA timezone identifier for the schedule.
	Timezone string `json:"timezone,omitempty"`
	// Days lists the per-day opening hours entries.
	Days []BusinessHoursDay `json:"days,omitempty"`
}
```

BusinessHours describes the opening hours schedule of a [BusinessProfile].

**Campos:**

- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the IANA timezone identifier for the schedule.
- `Days` (`[]BusinessHoursDay`) — tag ``json:"days,omitempty"``: Days lists the per-day opening hours entries.

#### `type BusinessHoursDay` (struct)

```go
type BusinessHoursDay struct {
	// Day is the abbreviated English weekday ("mon" through "sun").
	Day string `json:"day,omitempty"`
	// Mode is "specific_hours", "open_24h", "appointment_only", or a raw WhatsApp mode.
	Mode string `json:"mode,omitempty"`
	// OpenTime is the opening time in HH:MM format when Mode is "specific_hours".
	OpenTime string `json:"open_time,omitempty"`
	// CloseTime is the closing time in HH:MM format when Mode is "specific_hours".
	CloseTime string `json:"close_time,omitempty"`
}
```

BusinessHoursDay describes opening hours for one day of the week.

**Campos:**

- `Day` (`string`) — tag ``json:"day,omitempty"``: Day is the abbreviated English weekday ("mon" through "sun").
- `Mode` (`string`) — tag ``json:"mode,omitempty"``: Mode is "specific_hours", "open_24h", "appointment_only", or a raw WhatsApp mode.
- `OpenTime` (`string`) — tag ``json:"open_time,omitempty"``: OpenTime is the opening time in HH:MM format when Mode is "specific_hours".
- `CloseTime` (`string`) — tag ``json:"close_time,omitempty"``: CloseTime is the closing time in HH:MM format when Mode is "specific_hours".

#### `type BusinessProfile` (struct)

```go
type BusinessProfile struct {
	// ID is the business profile identifier.
	ID string `json:"id,omitempty"`
	// Description is the business description.
	Description string `json:"description,omitempty"`
	// Address is the physical business address.
	Address string `json:"address,omitempty"`
	// Email is the business contact email.
	Email string `json:"email,omitempty"`
	// Websites lists business website URLs.
	Websites []string `json:"websites,omitempty"`
	// Categories holds the assigned WhatsApp Business categories.
	Categories []BusinessCategory `json:"categories,omitempty"`
	// BusinessHours holds business opening hours metadata.
	BusinessHours *BusinessHours `json:"business_hours,omitempty"`
	// Options holds extra key-value business profile options.
	Options map[string]string `json:"options,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BusinessProfile represents a WhatsApp Business profile.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the business profile identifier.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the business description.
- `Address` (`string`) — tag ``json:"address,omitempty"``: Address is the physical business address.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the business contact email.
- `Websites` (`[]string`) — tag ``json:"websites,omitempty"``: Websites lists business website URLs.
- `Categories` (`[]BusinessCategory`) — tag ``json:"categories,omitempty"``: Categories holds the assigned WhatsApp Business categories.
- `BusinessHours` (`*BusinessHours`) — tag ``json:"business_hours,omitempty"``: BusinessHours holds business opening hours metadata.
- `Options` (`map[string]string`) — tag ``json:"options,omitempty"``: Options holds extra key-value business profile options.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (b BusinessProfile) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [BusinessProfile] fields merged with unknown fields preserved in Extra.

```go
func (b *BusinessProfile) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [BusinessProfile] fields and preserves unknown JSON keys in Extra.

#### `type BusinessProfileUpdateParams` (struct)

```go
type BusinessProfileUpdateParams struct {
	// Description updates the business description when non-nil.
	Description *string `json:"description,omitempty"`
	// Address updates the business address when non-nil.
	Address *string `json:"address,omitempty"`
	// Email updates the business email when non-nil.
	Email *string `json:"email,omitempty"`
}
```

BusinessProfileUpdateParams configures [BusinessService.UpdateProfile]
(PATCH /business-profiles/me).

Orkesio enforces one_change_per_request on PATCH /business-profiles/me:
exactly ONE field (Description, Address, or Email) may be set per call.
Setting zero or multiple fields fails locally with [ErrOneChangePerRequest].

**Campos:**

- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the business description when non-nil.
- `Address` (`*string`) — tag ``json:"address,omitempty"``: Address updates the business address when non-nil.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email updates the business email when non-nil.

#### `type BusinessService` (struct)

```go
type BusinessService struct {
	// client is the parent HTTP client.
	client *Client
}
```

BusinessService manages WhatsApp Business profiles, categories, catalog
products (with prices in [Millies]), and catalog collections.

**Métodos:**

```go
func (s *BusinessService) AllCollections(ctx context.Context, opts ListOptions) iter.Seq2[CatalogCollection, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[CatalogCollection, error]`

AllCollections returns an iterator over all catalog collections.

```go
func (s *BusinessService) AllProducts(ctx context.Context, params CatalogProductsListParams) iter.Seq2[CatalogProduct, error]
```

- **Parâmetros:** `ctx context.Context`, `params CatalogProductsListParams`
- **Retornos:** `iter.Seq2[CatalogProduct, error]`

AllProducts returns an iterator over all catalog products matching params.

```go
func (s *BusinessService) CreateCollection(ctx context.Context, params CatalogCollectionCreateParams) (CatalogCollection, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CatalogCollectionCreateParams`
- **Retornos:** `CatalogCollection`, `*Response`, `error`

CreateCollection creates a new catalog collection (POST /catalog/collections).
This operation is never retried automatically.

```go
func (s *BusinessService) CreateProduct(ctx context.Context, params CatalogProductCreateParams) (CatalogProduct, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CatalogProductCreateParams`
- **Retornos:** `CatalogProduct`, `*Response`, `error`

CreateProduct creates a new catalog product (POST /catalog/products).
This operation is never retried automatically.

```go
func (s *BusinessService) DeleteCollection(ctx context.Context, collectionID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `collectionID string`
- **Retornos:** `*Response`, `error`

DeleteCollection permanently deletes a catalog collection
(DELETE /catalog/collections/{collection_id}). Warning: deletes the
collection and is never retried automatically.

```go
func (s *BusinessService) DeleteProduct(ctx context.Context, productID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `productID string`
- **Retornos:** `*Response`, `error`

DeleteProduct permanently deletes a catalog product
(DELETE /catalog/products/{product_id}). Warning: deletes the product from
the WhatsApp catalog and is never retried automatically.

```go
func (s *BusinessService) GetProduct(ctx context.Context, productID, chatID string) (CatalogProduct, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `productID string`, `chatID string`
- **Retornos:** `CatalogProduct`, `*Response`, `error`

GetProduct returns a single catalog product (GET /catalog/products/{product_id}).

```go
func (s *BusinessService) GetProfile(ctx context.Context, chatID string) (BusinessProfile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `chatID string`
- **Retornos:** `BusinessProfile`, `*Response`, `error`

GetProfile returns the WhatsApp Business profile for chatID
(GET /business-profiles/{chat_id}).

```go
func (s *BusinessService) ListCategories(ctx context.Context) ([]BusinessCategory, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]BusinessCategory`, `*Response`, `error`

ListCategories returns all WhatsApp Business categories
(GET /business-categories).

```go
func (s *BusinessService) ListCollections(ctx context.Context, opts ListOptions) (Page[CatalogCollection], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[CatalogCollection]`, `*Response`, `error`

ListCollections returns a cursor-paginated page of catalog collections
(GET /catalog/collections).

```go
func (s *BusinessService) ListProducts(ctx context.Context, params CatalogProductsListParams) (Page[CatalogProduct], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CatalogProductsListParams`
- **Retornos:** `Page[CatalogProduct]`, `*Response`, `error`

ListProducts returns a cursor-paginated page of catalog products
(GET /catalog/products).

```go
func (s *BusinessService) UpdateCollection(ctx context.Context, params CatalogCollectionUpdateParams) (CatalogCollection, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CatalogCollectionUpdateParams`
- **Retornos:** `CatalogCollection`, `*Response`, `error`

UpdateCollection updates a catalog collection (PATCH /catalog/collections).
The collection_id is sent in the JSON body. This operation is never retried
automatically.

```go
func (s *BusinessService) UpdateProduct(ctx context.Context, params CatalogProductUpdateParams) (CatalogProduct, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CatalogProductUpdateParams`
- **Retornos:** `CatalogProduct`, `*Response`, `error`

UpdateProduct updates a catalog product (PATCH /catalog/products). The
product_id is sent in the JSON body. This operation is never retried
automatically.

```go
func (s *BusinessService) UpdateProfile(ctx context.Context, params BusinessProfileUpdateParams) (BusinessProfile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params BusinessProfileUpdateParams`
- **Retornos:** `BusinessProfile`, `*Response`, `error`

UpdateProfile updates a single field of the inbox's WhatsApp Business profile
(PATCH /business-profiles/me). Setting zero or more than one field fails
locally with [ErrOneChangePerRequest] before any HTTP call. This operation is
never retried automatically.

#### `type Call` (struct)

```go
type Call struct {
	// ID is the call identifier.
	ID string `json:"id"`
	// Chat is the conversation associated with the call.
	Chat *Chat `json:"chat,omitempty"`
	// Author identifies the caller/participant when known.
	Author *Participant `json:"author,omitempty"`
	// Direction is "in" or "out".
	Direction string `json:"direction,omitempty"`
	// SentByAPI reports whether the call was initiated through the API.
	SentByAPI bool `json:"sent_by_api,omitempty"`
	// Video reports whether the call is a video call.
	Video bool `json:"video,omitempty"`
	// Status is the call state ("offered", "accepted", "rejected", "ended", or "missed").
	Status string `json:"status,omitempty"`
	// DurationSeconds is the call duration in seconds, when completed.
	DurationSeconds int `json:"duration_seconds,omitempty"`
	// At is the UTC timestamp of the call event.
	At string `json:"at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Call represents a WhatsApp voice or video call record in Orkesio.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the call identifier.
- `Chat` (`*Chat`) — tag ``json:"chat,omitempty"``: Chat is the conversation associated with the call.
- `Author` (`*Participant`) — tag ``json:"author,omitempty"``: Author identifies the caller/participant when known.
- `Direction` (`string`) — tag ``json:"direction,omitempty"``: Direction is "in" or "out".
- `SentByAPI` (`bool`) — tag ``json:"sent_by_api,omitempty"``: SentByAPI reports whether the call was initiated through the API.
- `Video` (`bool`) — tag ``json:"video,omitempty"``: Video reports whether the call is a video call.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the call state ("offered", "accepted", "rejected", "ended", or "missed").
- `DurationSeconds` (`int`) — tag ``json:"duration_seconds,omitempty"``: DurationSeconds is the call duration in seconds, when completed.
- `At` (`string`) — tag ``json:"at,omitempty"``: At is the UTC timestamp of the call event.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c Call) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Call] fields merged with unknown fields preserved in Extra.

```go
func (c *Call) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Call] fields and preserves unknown JSON keys in Extra.

#### `type CallAgent` (struct)

```go
type CallAgent struct {
	// ID is the agent identifier.
	ID string `json:"id,omitempty"`
	// Name is the agent display name.
	Name string `json:"name,omitempty"`
	// Principal reports whether this connection uses the main inbox token.
	Principal bool `json:"principal,omitempty"`
	// InboxID is the inbox identifier the agent is connected to.
	InboxID string `json:"inbox_id,omitempty"`
	// Connections is the number of active browser connections for this agent.
	Connections int `json:"connections,omitempty"`
	// Servers is the number of server relays attached to this agent.
	Servers int `json:"servers,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CallAgent represents a browser agent connected to the call engine (preview).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the agent identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the agent display name.
- `Principal` (`bool`) — tag ``json:"principal,omitempty"``: Principal reports whether this connection uses the main inbox token.
- `InboxID` (`string`) — tag ``json:"inbox_id,omitempty"``: InboxID is the inbox identifier the agent is connected to.
- `Connections` (`int`) — tag ``json:"connections,omitempty"``: Connections is the number of active browser connections for this agent.
- `Servers` (`int`) — tag ``json:"servers,omitempty"``: Servers is the number of server relays attached to this agent.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c CallAgent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [CallAgent] fields merged with unknown fields preserved in Extra.

```go
func (c *CallAgent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [CallAgent] fields and preserves unknown JSON keys in Extra.

#### `type CallAudioStatus` (struct)

```go
type CallAudioStatus struct {
	// Queued reports whether the audio payload was queued for playback.
	Queued bool `json:"queued,omitempty"`
}
```

CallAudioStatus describes whether optional call audio playback was queued.

**Campos:**

- `Queued` (`bool`) — tag ``json:"queued,omitempty"``: Queued reports whether the audio payload was queued for playback.

#### `type CallEventData` (struct)

```go
type CallEventData struct {
	// ID is the call identifier.
	ID string `json:"id"`
	// Chat is the associated chat reference.
	Chat *Chat `json:"chat,omitempty"`
	// Author identifies the caller.
	Author *Author `json:"author,omitempty"`
	// Direction is "in" or "out".
	Direction string `json:"direction,omitempty"`
	// Status is the call status.
	Status string `json:"status,omitempty"`
	// Video reports whether it is a video call, when known.
	Video *bool `json:"video,omitempty"`
	// DurationSeconds is the call duration in seconds when ended.
	DurationSeconds *int `json:"duration_seconds,omitempty"`
	// At is the UTC timestamp of the call event.
	At *time.Time `json:"at,omitempty"`
}
```

CallEventData is the payload for [EventCallUpdated] and [EventCallLog].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the call identifier.
- `Chat` (`*Chat`) — tag ``json:"chat,omitempty"``: Chat is the associated chat reference.
- `Author` (`*Author`) — tag ``json:"author,omitempty"``: Author identifies the caller.
- `Direction` (`string`) — tag ``json:"direction,omitempty"``: Direction is "in" or "out".
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the call status.
- `Video` (`*bool`) — tag ``json:"video,omitempty"``: Video reports whether it is a video call, when known.
- `DurationSeconds` (`*int`) — tag ``json:"duration_seconds,omitempty"``: DurationSeconds is the call duration in seconds when ended.
- `At` (`*time.Time`) — tag ``json:"at,omitempty"``: At is the UTC timestamp of the call event.

#### `type CallMakeParams` (struct)

```go
type CallMakeParams struct {
	// To is the recipient phone number or JID.
	To string `json:"to"`
	// MaxSeconds optionally limits ring/call duration in seconds.
	MaxSeconds *int `json:"max_seconds,omitempty"`
	// URL supplies an optional audio URL to play.
	URL string `json:"url,omitempty"`
	// Base64 supplies an optional base64 audio payload to play.
	Base64 string `json:"base64,omitempty"`
}
```

CallMakeParams configures [CallsService.Make].

**Campos:**

- `To` (`string`) — tag ``json:"to"``: To is the recipient phone number or JID.
- `MaxSeconds` (`*int`) — tag ``json:"max_seconds,omitempty"``: MaxSeconds optionally limits ring/call duration in seconds.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL supplies an optional audio URL to play.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 supplies an optional base64 audio payload to play.

#### `type CallMakeResult` (struct)

```go
type CallMakeResult struct {
	// Call holds the initiated call record.
	Call *Call `json:"call,omitempty"`
	// Audio holds optional audio playback queue metadata.
	Audio *CallAudioStatus `json:"audio,omitempty"`
}
```

CallMakeResult represents the response of POST /calls.

**Campos:**

- `Call` (`*Call`) — tag ``json:"call,omitempty"``: Call holds the initiated call record.
- `Audio` (`*CallAudioStatus`) — tag ``json:"audio,omitempty"``: Audio holds optional audio playback queue metadata.

#### `type CallRejectParams` (struct)

```go
type CallRejectParams struct {
	// CallID identifies the incoming call to reject.
	CallID string `json:"call_id"`
	// ChatID identifies the caller chat.
	ChatID string `json:"chat_id,omitempty"`
}
```

CallRejectParams configures [CallsService.Reject].

**Campos:**

- `CallID` (`string`) — tag ``json:"call_id"``: CallID identifies the incoming call to reject.
- `ChatID` (`string`) — tag ``json:"chat_id,omitempty"``: ChatID identifies the caller chat.

#### `type CallToken` (struct)

```go
type CallToken struct {
	// Token is the ephemeral token for the browser call WebSocket.
	Token Secret `json:"token,omitzero"`
	// ExpiresAt is when the token expires.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// URL is the ready-to-connect WebSocket URL.
	URL string `json:"url,omitempty"`
}
```

CallToken represents the response of POST /calls/token (preview).

**Campos:**

- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token is the ephemeral token for the browser call WebSocket.
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``: ExpiresAt is when the token expires.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the ready-to-connect WebSocket URL.

#### `type CallTokenParams` (struct)

```go
type CallTokenParams struct {
	// TTLSeconds sets the lifetime of the ephemeral call token in seconds.
	TTLSeconds *int `json:"ttl_seconds,omitempty"`
}
```

CallTokenParams configures [CallsService.CreateToken] (preview).

**Campos:**

- `TTLSeconds` (`*int`) — tag ``json:"ttl_seconds,omitempty"``: TTLSeconds sets the lifetime of the ephemeral call token in seconds.

#### `type CallsService` (struct)

```go
type CallsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

CallsService provides REST operations for WhatsApp voice/video calls.
Note: the WebSocket call engine (GET /calls/agent, preview) is intentionally
excluded from this zero-dependency SDK.

**Métodos:**

```go
func (s *CallsService) CreateToken(ctx context.Context, params CallTokenParams) (CallToken, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CallTokenParams`
- **Retornos:** `CallToken`, `*Response`, `error`

CreateToken creates an ephemeral call engine token (POST /calls/token).

Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
and its contract may change. This operation is never retried automatically.

```go
func (s *CallsService) ListAgents(ctx context.Context) ([]CallAgent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]CallAgent`, `*Response`, `error`

ListAgents returns the agents currently connected to the call engine
(GET /calls/agents).

Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
and its contract may change.

```go
func (s *CallsService) Make(ctx context.Context, params CallMakeParams) (CallMakeResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CallMakeParams`
- **Retornos:** `CallMakeResult`, `*Response`, `error`

Make initiates a WhatsApp call to a contact (POST /calls).

Warning: rings a real person's phone on WhatsApp and is never retried
automatically after a failure.

```go
func (s *CallsService) Reject(ctx context.Context, params CallRejectParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CallRejectParams`
- **Retornos:** `*Response`, `error`

Reject rejects an incoming WhatsApp call (POST /calls/reject).
This operation is never retried automatically.

#### `type Campaign` (struct)

```go
type Campaign struct {
	// ID is the campaign identifier.
	ID string `json:"id"`
	// Name is the campaign display name.
	Name string `json:"name,omitempty"`
	// Status is the current campaign state (for example, "scheduled", "running", "paused", "completed").
	Status string `json:"status,omitempty"`
	// ScheduledAt is the scheduled UTC start time.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// DelayMinSeconds is the minimum delay between messages in seconds.
	DelayMinSeconds int `json:"delay_min_seconds,omitempty"`
	// DelayMaxSeconds is the maximum delay between messages in seconds.
	DelayMaxSeconds int `json:"delay_max_seconds,omitempty"`
	// Total is the total number of campaign messages.
	Total int `json:"total,omitempty"`
	// Sent is the number of sent messages.
	Sent int `json:"sent,omitempty"`
	// Delivered is the number of delivered messages.
	Delivered int `json:"delivered,omitempty"`
	// Read is the number of read messages.
	Read int `json:"read,omitempty"`
	// Played is the number of played audio messages.
	Played int `json:"played,omitempty"`
	// Failed is the number of failed messages.
	Failed int `json:"failed,omitempty"`
	// CreatedAt is the campaign creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the campaign last-update timestamp.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Campaign represents an Orkesio bulk messaging campaign.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the campaign identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the campaign display name.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the current campaign state (for example, "scheduled", "running", "paused", "completed").
- `ScheduledAt` (`*time.Time`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt is the scheduled UTC start time.
- `DelayMinSeconds` (`int`) — tag ``json:"delay_min_seconds,omitempty"``: DelayMinSeconds is the minimum delay between messages in seconds.
- `DelayMaxSeconds` (`int`) — tag ``json:"delay_max_seconds,omitempty"``: DelayMaxSeconds is the maximum delay between messages in seconds.
- `Total` (`int`) — tag ``json:"total,omitempty"``: Total is the total number of campaign messages.
- `Sent` (`int`) — tag ``json:"sent,omitempty"``: Sent is the number of sent messages.
- `Delivered` (`int`) — tag ``json:"delivered,omitempty"``: Delivered is the number of delivered messages.
- `Read` (`int`) — tag ``json:"read,omitempty"``: Read is the number of read messages.
- `Played` (`int`) — tag ``json:"played,omitempty"``: Played is the number of played audio messages.
- `Failed` (`int`) — tag ``json:"failed,omitempty"``: Failed is the number of failed messages.
- `CreatedAt` (`*time.Time`) — tag ``json:"created_at,omitempty"``: CreatedAt is the campaign creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updated_at,omitempty"``: UpdatedAt is the campaign last-update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c Campaign) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Campaign] fields merged with unknown fields preserved in Extra.

```go
func (c *Campaign) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Campaign] fields and preserves unknown JSON keys in Extra.

#### `type CampaignCreateParams` (struct)

```go
type CampaignCreateParams struct {
	// Name is the campaign name.
	Name string `json:"name,omitempty"`
	// ScheduledAt sets when the campaign should start (UTC RFC 3339).
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// DelayMinSeconds sets the minimum delay between messages in seconds.
	DelayMinSeconds *int `json:"delay_min_seconds,omitempty"`
	// DelayMaxSeconds sets the maximum delay between messages in seconds.
	DelayMaxSeconds *int `json:"delay_max_seconds,omitempty"`
	// Recipients lists target recipients for single-template campaigns.
	Recipients []string `json:"recipients,omitempty"`
	// Message holds the shared message template for simple campaigns.
	Message *CampaignMessage `json:"message,omitempty"`
	// StatusPost publishes the shared message as a WhatsApp Status post when true.
	StatusPost *bool `json:"status_post,omitempty"`
	// Messages holds per-recipient message entries for advanced campaigns.
	Messages []CampaignRecipientMessage `json:"messages,omitempty"`
}
```

CampaignCreateParams configures [CampaignsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the campaign name.
- `ScheduledAt` (`*time.Time`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt sets when the campaign should start (UTC RFC 3339).
- `DelayMinSeconds` (`*int`) — tag ``json:"delay_min_seconds,omitempty"``: DelayMinSeconds sets the minimum delay between messages in seconds.
- `DelayMaxSeconds` (`*int`) — tag ``json:"delay_max_seconds,omitempty"``: DelayMaxSeconds sets the maximum delay between messages in seconds.
- `Recipients` (`[]string`) — tag ``json:"recipients,omitempty"``: Recipients lists target recipients for single-template campaigns.
- `Message` (`*CampaignMessage`) — tag ``json:"message,omitempty"``: Message holds the shared message template for simple campaigns.
- `StatusPost` (`*bool`) — tag ``json:"status_post,omitempty"``: StatusPost publishes the shared message as a WhatsApp Status post when true.
- `Messages` (`[]CampaignRecipientMessage`) — tag ``json:"messages,omitempty"``: Messages holds per-recipient message entries for advanced campaigns.

#### `type CampaignDeleteManyParams` (struct)

```go
type CampaignDeleteManyParams struct {
	// Status filters which campaign status to delete.
	Status string
	// OlderThanHours deletes campaigns older than this many hours when non-nil.
	OlderThanHours *int
	// All deletes all matching campaigns when true.
	All *bool
}
```

CampaignDeleteManyParams configures [CampaignsService.DeleteMany].

**Campos:**

- `Status` (`string`): Status filters which campaign status to delete.
- `OlderThanHours` (`*int`): OlderThanHours deletes campaigns older than this many hours when non-nil.
- `All` (`*bool`): All deletes all matching campaigns when true.

#### `type CampaignDeleteManyResult` (struct)

```go
type CampaignDeleteManyResult struct {
	// DeletedMessages is the count of deleted campaign messages.
	DeletedMessages int `json:"deleted_messages,omitempty"`
	// DeletedCampaigns is the count of deleted campaigns.
	DeletedCampaigns int `json:"deleted_campaigns,omitempty"`
}
```

CampaignDeleteManyResult represents the response of DELETE /campaigns.

**Campos:**

- `DeletedMessages` (`int`) — tag ``json:"deleted_messages,omitempty"``: DeletedMessages is the count of deleted campaign messages.
- `DeletedCampaigns` (`int`) — tag ``json:"deleted_campaigns,omitempty"``: DeletedCampaigns is the count of deleted campaigns.

#### `type CampaignListParams` (struct)

```go
type CampaignListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Status filters campaigns by status.
	Status string
}
```

CampaignListParams configures [CampaignsService.List] and [CampaignsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Status` (`string`): Status filters campaigns by status.

#### `type CampaignMessage` (struct)

```go
type CampaignMessage struct {
	// Type is the message content type (for example, "text", "image", "buttons", "payment").
	Type string `json:"type"`
	// Mentions lists phone numbers or JIDs to mention in a group.
	Mentions []string `json:"mentions,omitempty"`
	// MentionAll mentions all group participants when true.
	MentionAll *bool `json:"mention_all,omitempty"`
	// Forwarded marks the message as forwarded when true.
	Forwarded *bool `json:"forwarded,omitempty"`
	// Text is the message text, caption, poll question, or event name.
	Text string `json:"text,omitempty"`
	// BackgroundColor sets the ARGB integer background color for text status posts.
	BackgroundColor *int `json:"background_color,omitempty"`
	// Font sets the font style index for text status posts.
	Font *int `json:"font,omitempty"`
	// LinkPreview toggles automatic link previews on text messages.
	LinkPreview *bool `json:"link_preview,omitempty"`
	// LinkPreviewTitle sets a custom link preview title.
	LinkPreviewTitle string `json:"link_preview_title,omitempty"`
	// LinkPreviewDescription sets a custom link preview description.
	LinkPreviewDescription string `json:"link_preview_description,omitempty"`
	// LinkPreviewImageURL sets a custom link preview image URL.
	LinkPreviewImageURL string `json:"link_preview_image_url,omitempty"`
	// LinkPreviewLarge requests a large link preview card when true.
	LinkPreviewLarge *bool `json:"link_preview_large,omitempty"`
	// URL is a public media URL.
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded media payload.
	Base64 string `json:"base64,omitempty"`
	// MimeType specifies the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Filename specifies the filename for document messages.
	Filename string `json:"filename,omitempty"`
	// Thumbnail supplies a custom base64 thumbnail for media.
	Thumbnail string `json:"thumbnail,omitempty"`
	// ViewOnce sends image, video, or voice as view-once.
	ViewOnce *bool `json:"view_once,omitempty"`
	// HD sends image or video in high definition when true.
	HD *bool `json:"hd,omitempty"`
	// Animated sends video as an animated GIF when true.
	Animated *bool `json:"animated,omitempty"`
	// AudioURL supplies audio for stickers with sound.
	AudioURL string `json:"audio_url,omitempty"`
	// Latitude sets location latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude sets location longitude.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name sets the location name.
	Name string `json:"name,omitempty"`
	// Address sets the location street address.
	Address string `json:"address,omitempty"`
	// Contacts holds contact card entries for "contacts" messages.
	Contacts []SendContactCard `json:"contacts,omitempty"`
	// Choices holds poll, button, or list choices.
	Choices []MessageChoice `json:"choices,omitempty"`
	// SelectableCount sets maximum selectable choices in a poll.
	SelectableCount *int `json:"selectable_count,omitempty"`
	// Footer sets the footer text for interactive messages.
	Footer string `json:"footer,omitempty"`
	// ButtonText sets the button label for list messages.
	ButtonText string `json:"button_text,omitempty"`
	// Legacy sends buttons/lists using legacy format when true.
	Legacy *bool `json:"legacy,omitempty"`
	// Cards holds carousel cards for "carousel" messages.
	Cards []SendCarouselCard `json:"cards,omitempty"`
	// Description sets an event description.
	Description string `json:"description,omitempty"`
	// StartAt sets an event start time (RFC 3339 UTC).
	StartAt string `json:"start_at,omitempty"`
	// EndAt sets an event end time (RFC 3339 UTC).
	EndAt string `json:"end_at,omitempty"`
	// JoinLink sets an event meeting link.
	JoinLink string `json:"join_link,omitempty"`
	// ExtraGuestsAllowed allows guests to invite others on event messages.
	ExtraGuestsAllowed *bool `json:"extra_guests_allowed,omitempty"`
	// ReminderMinutes sets event reminder lead time in minutes.
	ReminderMinutes *int `json:"reminder_minutes,omitempty"`
	// Canceled marks an event as canceled when true.
	Canceled *bool `json:"canceled,omitempty"`
	// LocationName sets an event venue name.
	LocationName string `json:"location_name,omitempty"`
	// LocationAddress sets an event venue address.
	LocationAddress string `json:"location_address,omitempty"`
	// SendPayment holds flat billing fields when Type is "payment".
	*SendPayment
	// Items holds payment items when Type is "payment".
	Items []SendItem `json:"items,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CampaignMessage holds the typed message or text-status payload for a
[CampaignCreateParams] or [CampaignRecipientMessage].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the message content type (for example, "text", "image", "buttons", "payment").
- `Mentions` (`[]string`) — tag ``json:"mentions,omitempty"``: Mentions lists phone numbers or JIDs to mention in a group.
- `MentionAll` (`*bool`) — tag ``json:"mention_all,omitempty"``: MentionAll mentions all group participants when true.
- `Forwarded` (`*bool`) — tag ``json:"forwarded,omitempty"``: Forwarded marks the message as forwarded when true.
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the message text, caption, poll question, or event name.
- `BackgroundColor` (`*int`) — tag ``json:"background_color,omitempty"``: BackgroundColor sets the ARGB integer background color for text status posts.
- `Font` (`*int`) — tag ``json:"font,omitempty"``: Font sets the font style index for text status posts.
- `LinkPreview` (`*bool`) — tag ``json:"link_preview,omitempty"``: LinkPreview toggles automatic link previews on text messages.
- `LinkPreviewTitle` (`string`) — tag ``json:"link_preview_title,omitempty"``: LinkPreviewTitle sets a custom link preview title.
- `LinkPreviewDescription` (`string`) — tag ``json:"link_preview_description,omitempty"``: LinkPreviewDescription sets a custom link preview description.
- `LinkPreviewImageURL` (`string`) — tag ``json:"link_preview_image_url,omitempty"``: LinkPreviewImageURL sets a custom link preview image URL.
- `LinkPreviewLarge` (`*bool`) — tag ``json:"link_preview_large,omitempty"``: LinkPreviewLarge requests a large link preview card when true.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is a public media URL.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is a base64-encoded media payload.
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType specifies the media MIME type.
- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename specifies the filename for document messages.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail supplies a custom base64 thumbnail for media.
- `ViewOnce` (`*bool`) — tag ``json:"view_once,omitempty"``: ViewOnce sends image, video, or voice as view-once.
- `HD` (`*bool`) — tag ``json:"hd,omitempty"``: HD sends image or video in high definition when true.
- `Animated` (`*bool`) — tag ``json:"animated,omitempty"``: Animated sends video as an animated GIF when true.
- `AudioURL` (`string`) — tag ``json:"audio_url,omitempty"``: AudioURL supplies audio for stickers with sound.
- `Latitude` (`*float64`) — tag ``json:"latitude,omitempty"``: Latitude sets location latitude.
- `Longitude` (`*float64`) — tag ``json:"longitude,omitempty"``: Longitude sets location longitude.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name sets the location name.
- `Address` (`string`) — tag ``json:"address,omitempty"``: Address sets the location street address.
- `Contacts` (`[]SendContactCard`) — tag ``json:"contacts,omitempty"``: Contacts holds contact card entries for "contacts" messages.
- `Choices` (`[]MessageChoice`) — tag ``json:"choices,omitempty"``: Choices holds poll, button, or list choices.
- `SelectableCount` (`*int`) — tag ``json:"selectable_count,omitempty"``: SelectableCount sets maximum selectable choices in a poll.
- `Footer` (`string`) — tag ``json:"footer,omitempty"``: Footer sets the footer text for interactive messages.
- `ButtonText` (`string`) — tag ``json:"button_text,omitempty"``: ButtonText sets the button label for list messages.
- `Legacy` (`*bool`) — tag ``json:"legacy,omitempty"``: Legacy sends buttons/lists using legacy format when true.
- `Cards` (`[]SendCarouselCard`) — tag ``json:"cards,omitempty"``: Cards holds carousel cards for "carousel" messages.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description sets an event description.
- `StartAt` (`string`) — tag ``json:"start_at,omitempty"``: StartAt sets an event start time (RFC 3339 UTC).
- `EndAt` (`string`) — tag ``json:"end_at,omitempty"``: EndAt sets an event end time (RFC 3339 UTC).
- `JoinLink` (`string`) — tag ``json:"join_link,omitempty"``: JoinLink sets an event meeting link.
- `ExtraGuestsAllowed` (`*bool`) — tag ``json:"extra_guests_allowed,omitempty"``: ExtraGuestsAllowed allows guests to invite others on event messages.
- `ReminderMinutes` (`*int`) — tag ``json:"reminder_minutes,omitempty"``: ReminderMinutes sets event reminder lead time in minutes.
- `Canceled` (`*bool`) — tag ``json:"canceled,omitempty"``: Canceled marks an event as canceled when true.
- `LocationName` (`string`) — tag ``json:"location_name,omitempty"``: LocationName sets an event venue name.
- `LocationAddress` (`string`) — tag ``json:"location_address,omitempty"``: LocationAddress sets an event venue address.
- `SendPayment` (`*SendPayment`): SendPayment holds flat billing fields when Type is "payment".
- `Items` (`[]SendItem`) — tag ``json:"items,omitempty"``: Items holds payment items when Type is "payment".
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c CampaignMessage) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [CampaignMessage] fields merged with unknown fields preserved in Extra.

```go
func (c *CampaignMessage) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [CampaignMessage] fields and preserves unknown JSON keys in Extra.

#### `type CampaignMessagesParams` (struct)

```go
type CampaignMessagesParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Status filters campaign messages by status.
	Status string
	// To filters campaign messages by recipient.
	To string
}
```

CampaignMessagesParams configures [CampaignsService.ListMessages] and
[CampaignsService.AllMessages].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Status` (`string`): Status filters campaign messages by status.
- `To` (`string`): To filters campaign messages by recipient.

#### `type CampaignRecipientMessage` (struct)

```go
type CampaignRecipientMessage struct {
	// To is the recipient phone number or chat identifier.
	To string `json:"to"`
	// Message is the message payload for this recipient.
	Message *CampaignMessage `json:"message"`
	// StatusPost publishes this entry as a WhatsApp Status post when true.
	StatusPost *bool `json:"status_post,omitempty"`
}
```

CampaignRecipientMessage represents one per-recipient entry in
[CampaignCreateParams.Messages].

**Campos:**

- `To` (`string`) — tag ``json:"to"``: To is the recipient phone number or chat identifier.
- `Message` (`*CampaignMessage`) — tag ``json:"message"``: Message is the message payload for this recipient.
- `StatusPost` (`*bool`) — tag ``json:"status_post,omitempty"``: StatusPost publishes this entry as a WhatsApp Status post when true.

#### `type CampaignStats` (struct)

```go
type CampaignStats struct {
	// Status is the campaign processor state.
	Status string `json:"status,omitempty"`
	// CurrentCampaignID is the currently executing campaign ID, if any.
	CurrentCampaignID string `json:"current_campaign_id,omitempty"`
	// DelayMinSeconds is the current minimum delay in seconds.
	DelayMinSeconds int `json:"delay_min_seconds,omitempty"`
	// DelayMaxSeconds is the current maximum delay in seconds.
	DelayMaxSeconds int `json:"delay_max_seconds,omitempty"`
	// MessagesProcessed is the total processed message count.
	MessagesProcessed int `json:"messages_processed,omitempty"`
	// AvgProcessingMS is the average processing time in milliseconds.
	AvgProcessingMS int `json:"avg_processing_ms,omitempty"`
	// MessagesPerMinute is the current throughput rate.
	MessagesPerMinute float64 `json:"messages_per_minute,omitempty"`
	// NextSendAt is the UTC timestamp of the next scheduled send.
	NextSendAt *time.Time `json:"next_send_at,omitempty"`
}
```

CampaignStats represents the response of GET /campaigns/stats.

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the campaign processor state.
- `CurrentCampaignID` (`string`) — tag ``json:"current_campaign_id,omitempty"``: CurrentCampaignID is the currently executing campaign ID, if any.
- `DelayMinSeconds` (`int`) — tag ``json:"delay_min_seconds,omitempty"``: DelayMinSeconds is the current minimum delay in seconds.
- `DelayMaxSeconds` (`int`) — tag ``json:"delay_max_seconds,omitempty"``: DelayMaxSeconds is the current maximum delay in seconds.
- `MessagesProcessed` (`int`) — tag ``json:"messages_processed,omitempty"``: MessagesProcessed is the total processed message count.
- `AvgProcessingMS` (`int`) — tag ``json:"avg_processing_ms,omitempty"``: AvgProcessingMS is the average processing time in milliseconds.
- `MessagesPerMinute` (`float64`) — tag ``json:"messages_per_minute,omitempty"``: MessagesPerMinute is the current throughput rate.
- `NextSendAt` (`*time.Time`) — tag ``json:"next_send_at,omitempty"``: NextSendAt is the UTC timestamp of the next scheduled send.

#### `type CampaignUpdateParams` (struct)

```go
type CampaignUpdateParams struct {
	// CampaignID identifies the campaign to update (sent in the JSON body).
	CampaignID string `json:"campaign_id"`
	// Status pauses or resumes the campaign when non-nil.
	Status *string `json:"status,omitempty"`
	// ScheduledAt reschedules the campaign when non-nil.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}
```

CampaignUpdateParams configures [CampaignsService.Update] (PATCH /campaigns).

**Campos:**

- `CampaignID` (`string`) — tag ``json:"campaign_id"``: CampaignID identifies the campaign to update (sent in the JSON body).
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status pauses or resumes the campaign when non-nil.
- `ScheduledAt` (`*time.Time`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt reschedules the campaign when non-nil.

#### `type CampaignUpdatedEventData` (struct)

```go
type CampaignUpdatedEventData struct {
	// Campaign is the updated campaign.
	Campaign Campaign `json:"campaign"`
}
```

CampaignUpdatedEventData is the payload for [EventCampaignUpdated].

**Campos:**

- `Campaign` (`Campaign`) — tag ``json:"campaign"``: Campaign is the updated campaign.

#### `type CampaignsService` (struct)

```go
type CampaignsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

CampaignsService manages bulk messaging campaigns (/campaigns).

**Métodos:**

```go
func (s *CampaignsService) All(ctx context.Context, params CampaignListParams) iter.Seq2[Campaign, error]
```

- **Parâmetros:** `ctx context.Context`, `params CampaignListParams`
- **Retornos:** `iter.Seq2[Campaign, error]`

All returns an iterator over all campaigns matching params (GET /campaigns).

```go
func (s *CampaignsService) AllMessages(ctx context.Context, campaignID string, params CampaignMessagesParams) iter.Seq2[Message, error]
```

- **Parâmetros:** `ctx context.Context`, `campaignID string`, `params CampaignMessagesParams`
- **Retornos:** `iter.Seq2[Message, error]`

AllMessages returns an iterator over all messages of a campaign.

```go
func (s *CampaignsService) Create(ctx context.Context, params CampaignCreateParams) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CampaignCreateParams`
- **Retornos:** `Campaign`, `*Response`, `error`

Create creates and schedules a bulk messaging campaign (POST /campaigns).

Warning: schedules messages to real people on WhatsApp and is never retried
automatically after a failure.

```go
func (s *CampaignsService) Delete(ctx context.Context, campaignID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `campaignID string`
- **Retornos:** `*Response`, `error`

Delete removes a single campaign (DELETE /campaigns/{campaign_id}).
Warning: permanently deletes the campaign and is never retried automatically.

```go
func (s *CampaignsService) DeleteMany(ctx context.Context, params CampaignDeleteManyParams) (CampaignDeleteManyResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CampaignDeleteManyParams`
- **Retornos:** `CampaignDeleteManyResult`, `*Response`, `error`

DeleteMany clears multiple campaigns matching params (DELETE /campaigns).
Warning: permanently deletes campaign records and is never retried
automatically.

```go
func (s *CampaignsService) Get(ctx context.Context, campaignID string) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `campaignID string`
- **Retornos:** `Campaign`, `*Response`, `error`

Get returns details for a single campaign (GET /campaigns/{campaign_id}).

```go
func (s *CampaignsService) List(ctx context.Context, params CampaignListParams) (Page[Campaign], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CampaignListParams`
- **Retornos:** `Page[Campaign]`, `*Response`, `error`

List returns a cursor-paginated page of campaigns (GET /campaigns).

```go
func (s *CampaignsService) ListMessages(ctx context.Context, campaignID string, params CampaignMessagesParams) (Page[Message], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `campaignID string`, `params CampaignMessagesParams`
- **Retornos:** `Page[Message]`, `*Response`, `error`

ListMessages returns a cursor-paginated page of messages belonging to a
campaign (GET /campaigns/{campaign_id}/messages).

```go
func (s *CampaignsService) Stats(ctx context.Context) (CampaignStats, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `CampaignStats`, `*Response`, `error`

Stats returns statistics for the inbox campaign processor
(GET /campaigns/stats).

```go
func (s *CampaignsService) Update(ctx context.Context, params CampaignUpdateParams) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CampaignUpdateParams`
- **Retornos:** `Campaign`, `*Response`, `error`

Update pauses, resumes, or reschedules a campaign (PATCH /campaigns). The
campaign_id is sent in the JSON body. This operation is never retried
automatically.

#### `type CarouselCard` (struct)

```go
type CarouselCard struct {
	// Type is the card header media type ("image", "video", or "document").
	Type string `json:"type,omitempty"`
	// MimeType is the card header media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// URL is the card header media URL.
	URL string `json:"url,omitempty"`
	// Filename is the document filename when Type is "document".
	Filename string `json:"filename,omitempty"`
	// Text is the card body text.
	Text string `json:"text,omitempty"`
	// Choices lists the action buttons on the card.
	Choices []MessageChoice `json:"choices,omitempty"`
}
```

CarouselCard represents a received card in a "carousel" [Message].

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the card header media type ("image", "video", or "document").
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType is the card header media MIME type.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the card header media URL.
- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename is the document filename when Type is "document".
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the card body text.
- `Choices` (`[]MessageChoice`) — tag ``json:"choices,omitempty"``: Choices lists the action buttons on the card.

#### `type CatalogCollection` (struct)

```go
type CatalogCollection struct {
	// ID is the collection identifier.
	ID string `json:"id"`
	// Name is the collection display name.
	Name string `json:"name,omitempty"`
	// ReviewStatus holds the collection review status.
	ReviewStatus string `json:"review_status,omitempty"`
	// StatusInfo holds WhatsApp collection review status metadata.
	StatusInfo *CatalogCollectionStatusInfo `json:"status_info,omitempty"`
	// Products holds the catalog products in the collection.
	Products []CatalogProduct `json:"products,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CatalogCollection represents a WhatsApp Business catalog collection.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the collection identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the collection display name.
- `ReviewStatus` (`string`) — tag ``json:"review_status,omitempty"``: ReviewStatus holds the collection review status.
- `StatusInfo` (`*CatalogCollectionStatusInfo`) — tag ``json:"status_info,omitempty"``: StatusInfo holds WhatsApp collection review status metadata.
- `Products` (`[]CatalogProduct`) — tag ``json:"products,omitempty"``: Products holds the catalog products in the collection.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c CatalogCollection) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [CatalogCollection] fields merged with unknown fields preserved in Extra.

```go
func (c *CatalogCollection) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [CatalogCollection] fields and preserves unknown JSON keys in Extra.

#### `type CatalogCollectionCreateParams` (struct)

```go
type CatalogCollectionCreateParams struct {
	// Name is the collection name.
	Name string `json:"name"`
	// ProductIDs lists product IDs to include in the collection.
	ProductIDs []string `json:"product_ids"`
}
```

CatalogCollectionCreateParams configures [BusinessService.CreateCollection].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the collection name.
- `ProductIDs` (`[]string`) — tag ``json:"product_ids"``: ProductIDs lists product IDs to include in the collection.

#### `type CatalogCollectionStatusInfo` (struct)

```go
type CatalogCollectionStatusInfo struct {
	// Status is the review status string.
	Status string `json:"status,omitempty"`
	// CanAppeal reports whether the merchant can appeal a rejection.
	CanAppeal bool `json:"can_appeal,omitempty"`
	// CommerceURL is the commerce review URL, when provided.
	CommerceURL string `json:"commerce_url,omitempty"`
	// RejectReason explains why the collection was rejected, when applicable.
	RejectReason string `json:"reject_reason,omitempty"`
}
```

CatalogCollectionStatusInfo holds WhatsApp review status metadata for a
[CatalogCollection].

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the review status string.
- `CanAppeal` (`bool`) — tag ``json:"can_appeal,omitempty"``: CanAppeal reports whether the merchant can appeal a rejection.
- `CommerceURL` (`string`) — tag ``json:"commerce_url,omitempty"``: CommerceURL is the commerce review URL, when provided.
- `RejectReason` (`string`) — tag ``json:"reject_reason,omitempty"``: RejectReason explains why the collection was rejected, when applicable.

#### `type CatalogCollectionUpdateParams` (struct)

```go
type CatalogCollectionUpdateParams struct {
	// CollectionID identifies the collection to edit (sent in the JSON body).
	CollectionID string `json:"collection_id"`
	// Name updates the collection name when non-nil.
	Name *string `json:"name,omitempty"`
	// AddProductIDs lists product IDs to add.
	AddProductIDs []string `json:"add_product_ids,omitempty"`
	// RemoveProductIDs lists product IDs to remove.
	RemoveProductIDs []string `json:"remove_product_ids,omitempty"`
}
```

CatalogCollectionUpdateParams configures [BusinessService.UpdateCollection]
(PATCH /catalog/collections).

**Campos:**

- `CollectionID` (`string`) — tag ``json:"collection_id"``: CollectionID identifies the collection to edit (sent in the JSON body).
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the collection name when non-nil.
- `AddProductIDs` (`[]string`) — tag ``json:"add_product_ids,omitempty"``: AddProductIDs lists product IDs to add.
- `RemoveProductIDs` (`[]string`) — tag ``json:"remove_product_ids,omitempty"``: RemoveProductIDs lists product IDs to remove.

#### `type CatalogProduct` (struct)

```go
type CatalogProduct struct {
	// ID is the product identifier in the WhatsApp catalog.
	ID string `json:"id"`
	// RetailerID is the merchant SKU, when set.
	RetailerID string `json:"retailer_id,omitempty"`
	// BelongsTo identifies the owning catalog account.
	BelongsTo string `json:"belongs_to,omitempty"`
	// Name is the product name.
	Name string `json:"name"`
	// Description is the product description.
	Description string `json:"description,omitempty"`
	// Price is the product price in thousandths of the currency unit.
	Price *Millies `json:"price,omitempty"`
	// SalePrice holds promotional pricing metadata returned by WhatsApp.
	SalePrice *CatalogSalePrice `json:"sale_price,omitempty"`
	// Currency is the ISO 4217 currency code (for example, "BRL").
	Currency string `json:"currency,omitempty"`
	// URL is the merchant product page URL.
	URL string `json:"url,omitempty"`
	// ShimmedURL is the WhatsApp-redirected product URL.
	ShimmedURL string `json:"shimmed_url,omitempty"`
	// IsHidden reports whether the product is hidden from customers.
	IsHidden bool `json:"is_hidden,omitempty"`
	// IsSanctioned reports whether WhatsApp flagged the product.
	IsSanctioned bool `json:"is_sanctioned,omitempty"`
	// MaxAvailable is the maximum orderable quantity, when specified.
	MaxAvailable *int `json:"max_available,omitempty"`
	// ProductAvailability is the stock availability string.
	ProductAvailability string `json:"product_availability,omitempty"`
	// ComplianceCategory is the regulatory compliance category.
	ComplianceCategory string `json:"compliance_category,omitempty"`
	// ComplianceInfo holds regulatory compliance metadata.
	ComplianceInfo *BusinessComplianceInfo `json:"compliance_info,omitempty"`
	// Media holds product image and video metadata.
	Media *CatalogProductMedia `json:"media,omitempty"`
	// StatusInfo holds WhatsApp review status metadata.
	StatusInfo *CatalogProductStatusInfo `json:"status_info,omitempty"`
	// VariantInfo holds product variant metadata.
	VariantInfo *CatalogProductVariantInfo `json:"variant_info,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CatalogProduct represents a WhatsApp Business catalog product. Prices are
represented in [Millies] (thousandths of the currency unit, serialized as a
digit string, without float64).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the product identifier in the WhatsApp catalog.
- `RetailerID` (`string`) — tag ``json:"retailer_id,omitempty"``: RetailerID is the merchant SKU, when set.
- `BelongsTo` (`string`) — tag ``json:"belongs_to,omitempty"``: BelongsTo identifies the owning catalog account.
- `Name` (`string`) — tag ``json:"name"``: Name is the product name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the product description.
- `Price` (`*Millies`) — tag ``json:"price,omitempty"``: Price is the product price in thousandths of the currency unit.
- `SalePrice` (`*CatalogSalePrice`) — tag ``json:"sale_price,omitempty"``: SalePrice holds promotional pricing metadata returned by WhatsApp.
- `Currency` (`string`) — tag ``json:"currency,omitempty"``: Currency is the ISO 4217 currency code (for example, "BRL").
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the merchant product page URL.
- `ShimmedURL` (`string`) — tag ``json:"shimmed_url,omitempty"``: ShimmedURL is the WhatsApp-redirected product URL.
- `IsHidden` (`bool`) — tag ``json:"is_hidden,omitempty"``: IsHidden reports whether the product is hidden from customers.
- `IsSanctioned` (`bool`) — tag ``json:"is_sanctioned,omitempty"``: IsSanctioned reports whether WhatsApp flagged the product.
- `MaxAvailable` (`*int`) — tag ``json:"max_available,omitempty"``: MaxAvailable is the maximum orderable quantity, when specified.
- `ProductAvailability` (`string`) — tag ``json:"product_availability,omitempty"``: ProductAvailability is the stock availability string.
- `ComplianceCategory` (`string`) — tag ``json:"compliance_category,omitempty"``: ComplianceCategory is the regulatory compliance category.
- `ComplianceInfo` (`*BusinessComplianceInfo`) — tag ``json:"compliance_info,omitempty"``: ComplianceInfo holds regulatory compliance metadata.
- `Media` (`*CatalogProductMedia`) — tag ``json:"media,omitempty"``: Media holds product image and video metadata.
- `StatusInfo` (`*CatalogProductStatusInfo`) — tag ``json:"status_info,omitempty"``: StatusInfo holds WhatsApp review status metadata.
- `VariantInfo` (`*CatalogProductVariantInfo`) — tag ``json:"variant_info,omitempty"``: VariantInfo holds product variant metadata.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c CatalogProduct) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [CatalogProduct] fields merged with unknown fields preserved in Extra.

```go
func (c *CatalogProduct) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [CatalogProduct] fields and preserves unknown JSON keys in Extra.

#### `type CatalogProductCreateParams` (struct)

```go
type CatalogProductCreateParams struct {
	// Name is the product name (required).
	Name string `json:"name"`
	// Description is the product description.
	Description string `json:"description,omitempty"`
	// Currency is the ISO 4217 currency code (required when Price is set).
	Currency string `json:"currency,omitempty"`
	// Price is the product price in thousandths of the currency unit.
	Price *Millies `json:"price,omitempty"`
	// SalePrice is the optional promotional price in thousandths.
	SalePrice *Millies `json:"sale_price,omitempty"`
	// URL is the HTTPS product link on the merchant site.
	URL string `json:"url,omitempty"`
	// RetailerID is the merchant SKU.
	RetailerID string `json:"retailer_id,omitempty"`
	// IsHidden creates the product hidden when true.
	IsHidden *bool `json:"is_hidden,omitempty"`
	// ImageURLs lists 1 to 10 public image URLs.
	ImageURLs []string `json:"image_urls,omitempty"`
	// VideoURLs lists public video URLs for the product.
	VideoURLs []string `json:"video_urls,omitempty"`
	// ImageData supplies a base64-encoded product image.
	ImageData string `json:"image_data,omitempty"`
	// ImageURL supplies a single public product image URL.
	ImageURL string `json:"image_url,omitempty"`
	// ComplianceCategory sets the regulatory compliance category.
	ComplianceCategory string `json:"compliance_category,omitempty"`
	// ComplianceInfo sets regulatory compliance metadata.
	ComplianceInfo *BusinessComplianceInfo `json:"compliance_info,omitempty"`
	// Width sets the image width in pixels when uploading ImageData.
	Width *int `json:"width,omitempty"`
	// Height sets the image height in pixels when uploading ImageData.
	Height *int `json:"height,omitempty"`
}
```

CatalogProductCreateParams configures [BusinessService.CreateProduct].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the product name (required).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the product description.
- `Currency` (`string`) — tag ``json:"currency,omitempty"``: Currency is the ISO 4217 currency code (required when Price is set).
- `Price` (`*Millies`) — tag ``json:"price,omitempty"``: Price is the product price in thousandths of the currency unit.
- `SalePrice` (`*Millies`) — tag ``json:"sale_price,omitempty"``: SalePrice is the optional promotional price in thousandths.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the HTTPS product link on the merchant site.
- `RetailerID` (`string`) — tag ``json:"retailer_id,omitempty"``: RetailerID is the merchant SKU.
- `IsHidden` (`*bool`) — tag ``json:"is_hidden,omitempty"``: IsHidden creates the product hidden when true.
- `ImageURLs` (`[]string`) — tag ``json:"image_urls,omitempty"``: ImageURLs lists 1 to 10 public image URLs.
- `VideoURLs` (`[]string`) — tag ``json:"video_urls,omitempty"``: VideoURLs lists public video URLs for the product.
- `ImageData` (`string`) — tag ``json:"image_data,omitempty"``: ImageData supplies a base64-encoded product image.
- `ImageURL` (`string`) — tag ``json:"image_url,omitempty"``: ImageURL supplies a single public product image URL.
- `ComplianceCategory` (`string`) — tag ``json:"compliance_category,omitempty"``: ComplianceCategory sets the regulatory compliance category.
- `ComplianceInfo` (`*BusinessComplianceInfo`) — tag ``json:"compliance_info,omitempty"``: ComplianceInfo sets regulatory compliance metadata.
- `Width` (`*int`) — tag ``json:"width,omitempty"``: Width sets the image width in pixels when uploading ImageData.
- `Height` (`*int`) — tag ``json:"height,omitempty"``: Height sets the image height in pixels when uploading ImageData.

#### `type CatalogProductImage` (struct)

```go
type CatalogProductImage struct {
	// ID is the image identifier on WhatsApp.
	ID string `json:"id,omitempty"`
	// OriginalImageURL is the full-size image URL.
	OriginalImageURL string `json:"original_image_url,omitempty"`
	// RequestImageURL is the resized thumbnail image URL.
	RequestImageURL string `json:"request_image_url,omitempty"`
}
```

CatalogProductImage describes one image attached to a [CatalogProduct].

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the image identifier on WhatsApp.
- `OriginalImageURL` (`string`) — tag ``json:"original_image_url,omitempty"``: OriginalImageURL is the full-size image URL.
- `RequestImageURL` (`string`) — tag ``json:"request_image_url,omitempty"``: RequestImageURL is the resized thumbnail image URL.

#### `type CatalogProductMedia` (struct)

```go
type CatalogProductMedia struct {
	// Images lists the product images.
	Images []CatalogProductImage `json:"images,omitempty"`
	// Videos lists the product videos.
	Videos []CatalogProductVideo `json:"videos,omitempty"`
}
```

CatalogProductMedia holds images and videos attached to a [CatalogProduct].

**Campos:**

- `Images` (`[]CatalogProductImage`) — tag ``json:"images,omitempty"``: Images lists the product images.
- `Videos` (`[]CatalogProductVideo`) — tag ``json:"videos,omitempty"``: Videos lists the product videos.

#### `type CatalogProductStatusInfo` (struct)

```go
type CatalogProductStatusInfo struct {
	// Status is the WhatsApp review status string.
	Status string `json:"status,omitempty"`
	// CanAppeal reports whether the merchant can appeal a rejection.
	CanAppeal bool `json:"can_appeal,omitempty"`
}
```

CatalogProductStatusInfo holds WhatsApp review status metadata for a product.

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the WhatsApp review status string.
- `CanAppeal` (`bool`) — tag ``json:"can_appeal,omitempty"``: CanAppeal reports whether the merchant can appeal a rejection.

#### `type CatalogProductUpdateParams` (struct)

```go
type CatalogProductUpdateParams struct {
	// ProductID identifies the product to edit (sent in the JSON body).
	ProductID string `json:"product_id"`
	// Name updates the product name when non-nil.
	Name *string `json:"name,omitempty"`
	// Description updates the product description when non-nil.
	Description *string `json:"description,omitempty"`
	// Currency updates the ISO 4217 currency code when non-nil.
	Currency *string `json:"currency,omitempty"`
	// Price updates the product price in thousandths when non-nil.
	Price *Millies `json:"price,omitempty"`
	// SalePrice updates the promotional price in thousandths when non-nil.
	SalePrice *Millies `json:"sale_price,omitempty"`
	// URL updates the product URL when non-nil.
	URL *string `json:"url,omitempty"`
	// RetailerID updates the merchant SKU when non-nil.
	RetailerID *string `json:"retailer_id,omitempty"`
	// IsHidden hides or shows the product when non-nil.
	IsHidden *bool `json:"is_hidden,omitempty"`
	// ImageURLs replaces product images when non-nil.
	ImageURLs []string `json:"image_urls,omitempty"`
	// VideoURLs replaces product videos when non-nil.
	VideoURLs []string `json:"video_urls,omitempty"`
	// ImageData replaces product image with base64 data when non-nil.
	ImageData *string `json:"image_data,omitempty"`
	// ImageURL replaces product image with a single URL when non-nil.
	ImageURL *string `json:"image_url,omitempty"`
	// ComplianceCategory updates regulatory compliance category when non-nil.
	ComplianceCategory *string `json:"compliance_category,omitempty"`
	// ComplianceInfo updates regulatory compliance metadata when non-nil.
	ComplianceInfo *BusinessComplianceInfo `json:"compliance_info,omitempty"`
	// Width sets the image width in pixels when non-nil.
	Width *int `json:"width,omitempty"`
	// Height sets the image height in pixels when non-nil.
	Height *int `json:"height,omitempty"`
}
```

CatalogProductUpdateParams configures [BusinessService.UpdateProduct]
(PATCH /catalog/products).

**Campos:**

- `ProductID` (`string`) — tag ``json:"product_id"``: ProductID identifies the product to edit (sent in the JSON body).
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the product name when non-nil.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the product description when non-nil.
- `Currency` (`*string`) — tag ``json:"currency,omitempty"``: Currency updates the ISO 4217 currency code when non-nil.
- `Price` (`*Millies`) — tag ``json:"price,omitempty"``: Price updates the product price in thousandths when non-nil.
- `SalePrice` (`*Millies`) — tag ``json:"sale_price,omitempty"``: SalePrice updates the promotional price in thousandths when non-nil.
- `URL` (`*string`) — tag ``json:"url,omitempty"``: URL updates the product URL when non-nil.
- `RetailerID` (`*string`) — tag ``json:"retailer_id,omitempty"``: RetailerID updates the merchant SKU when non-nil.
- `IsHidden` (`*bool`) — tag ``json:"is_hidden,omitempty"``: IsHidden hides or shows the product when non-nil.
- `ImageURLs` (`[]string`) — tag ``json:"image_urls,omitempty"``: ImageURLs replaces product images when non-nil.
- `VideoURLs` (`[]string`) — tag ``json:"video_urls,omitempty"``: VideoURLs replaces product videos when non-nil.
- `ImageData` (`*string`) — tag ``json:"image_data,omitempty"``: ImageData replaces product image with base64 data when non-nil.
- `ImageURL` (`*string`) — tag ``json:"image_url,omitempty"``: ImageURL replaces product image with a single URL when non-nil.
- `ComplianceCategory` (`*string`) — tag ``json:"compliance_category,omitempty"``: ComplianceCategory updates regulatory compliance category when non-nil.
- `ComplianceInfo` (`*BusinessComplianceInfo`) — tag ``json:"compliance_info,omitempty"``: ComplianceInfo updates regulatory compliance metadata when non-nil.
- `Width` (`*int`) — tag ``json:"width,omitempty"``: Width sets the image width in pixels when non-nil.
- `Height` (`*int`) — tag ``json:"height,omitempty"``: Height sets the image height in pixels when non-nil.

#### `type CatalogProductVariantInfo` (struct)

```go
type CatalogProductVariantInfo struct {
	// ListingDetails holds variant listing price summaries.
	ListingDetails *CatalogVariantListingDetails `json:"listing_details,omitempty"`
	// Availability holds free-form availability metadata returned by WhatsApp.
	Availability map[string]any `json:"availability,omitempty"`
	// Types holds free-form variant type descriptors returned by WhatsApp.
	Types []map[string]any `json:"types,omitempty"`
	// VariantProperties lists the concrete variant attributes for this product.
	VariantProperties []CatalogVariantProperty `json:"variant_properties,omitempty"`
}
```

CatalogProductVariantInfo holds variant metadata for a [CatalogProduct].

**Campos:**

- `ListingDetails` (`*CatalogVariantListingDetails`) — tag ``json:"listing_details,omitempty"``: ListingDetails holds variant listing price summaries.
- `Availability` (`map[string]any`) — tag ``json:"availability,omitempty"``: Availability holds free-form availability metadata returned by WhatsApp.
- `Types` (`[]map[string]any`) — tag ``json:"types,omitempty"``: Types holds free-form variant type descriptors returned by WhatsApp.
- `VariantProperties` (`[]CatalogVariantProperty`) — tag ``json:"variant_properties,omitempty"``: VariantProperties lists the concrete variant attributes for this product.

#### `type CatalogProductVideo` (struct)

```go
type CatalogProductVideo struct {
	// ID is the video identifier on WhatsApp.
	ID string `json:"id,omitempty"`
	// OriginalVideoURL is the video URL.
	OriginalVideoURL string `json:"original_video_url,omitempty"`
	// ThumbnailURL is the video thumbnail URL.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
}
```

CatalogProductVideo describes one video attached to a [CatalogProduct].

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the video identifier on WhatsApp.
- `OriginalVideoURL` (`string`) — tag ``json:"original_video_url,omitempty"``: OriginalVideoURL is the video URL.
- `ThumbnailURL` (`string`) — tag ``json:"thumbnail_url,omitempty"``: ThumbnailURL is the video thumbnail URL.

#### `type CatalogProductsListParams` (struct)

```go
type CatalogProductsListParams struct {
	// ListOptions configures cursor pagination (WhatsApp controls page size).
	ListOptions
	// ChatID optionally reads another business account's catalog.
	ChatID string
}
```

CatalogProductsListParams configures [BusinessService.ListProducts] and
[BusinessService.AllProducts].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures cursor pagination (WhatsApp controls page size).
- `ChatID` (`string`): ChatID optionally reads another business account's catalog.

#### `type CatalogSalePrice` (struct)

```go
type CatalogSalePrice struct {
	// Price is the promotional price in thousandths of the currency unit.
	Price *Millies `json:"price,omitempty"`
	// StartDate is the promotion start date string.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the promotion end date string.
	EndDate string `json:"end_date,omitempty"`
}
```

CatalogSalePrice holds promotional pricing metadata on [CatalogProduct].

**Campos:**

- `Price` (`*Millies`) — tag ``json:"price,omitempty"``: Price is the promotional price in thousandths of the currency unit.
- `StartDate` (`string`) — tag ``json:"start_date,omitempty"``: StartDate is the promotion start date string.
- `EndDate` (`string`) — tag ``json:"end_date,omitempty"``: EndDate is the promotion end date string.

#### `type CatalogVariantListingDetails` (struct)

```go
type CatalogVariantListingDetails struct {
	// Description is the variant listing description, when provided.
	Description string `json:"description,omitempty"`
	// LowestPrice is the lowest variant price string.
	LowestPrice string `json:"lowest_price,omitempty"`
	// MultiPrice indicates multiple variant pricing when present.
	MultiPrice string `json:"multi_price,omitempty"`
}
```

CatalogVariantListingDetails holds price summary strings for product variants.

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the variant listing description, when provided.
- `LowestPrice` (`string`) — tag ``json:"lowest_price,omitempty"``: LowestPrice is the lowest variant price string.
- `MultiPrice` (`string`) — tag ``json:"multi_price,omitempty"``: MultiPrice indicates multiple variant pricing when present.

#### `type CatalogVariantProperty` (struct)

```go
type CatalogVariantProperty struct {
	// Name is the variant dimension name.
	Name string `json:"name,omitempty"`
	// Value is the variant option value for this product.
	Value string `json:"value,omitempty"`
}
```

CatalogVariantProperty represents one variant attribute (for example, Color=Blue).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the variant dimension name.
- `Value` (`string`) — tag ``json:"value,omitempty"``: Value is the variant option value for this product.

#### `type Chat` (struct)

```go
type Chat struct {
	// ID is the opaque conversation identifier (e.g., "5511999999999@s.whatsapp.net" or "...@g.us").
	ID string `json:"id"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Type is the conversation type ("direct", "group", "newsletter", "broadcast", "status", "channel").
	Type string `json:"type,omitempty"`
	// Name is the conversation display name.
	Name string `json:"name,omitempty"`
	// ContactName is the address-book contact name (WhatsApp only).
	ContactName string `json:"contact_name,omitempty"`
	// PushName is the contact's WhatsApp push name.
	PushName string `json:"push_name,omitempty"`
	// Username is the contact's WhatsApp @username, when available.
	Username string `json:"username,omitempty"`
	// Phone is the contact's phone number, when available.
	Phone string `json:"phone,omitempty"`
	// LeadID is the opaque CRM lead identifier for direct conversations.
	LeadID string `json:"lead_id,omitempty"`
	// Lead holds the embedded CRM lead when returned alongside the chat.
	Lead *Lead `json:"lead,omitempty"`
	// AssignedTo is the assigned agent identifier.
	AssignedTo string `json:"assigned_to,omitempty"`
	// AssignedUser holds details of the assigned user, when present.
	AssignedUser *AssignedUser `json:"assigned_user,omitempty"`
	// TicketOpen reports whether the support ticket is open.
	TicketOpen bool `json:"ticket_open,omitempty"`
	// AwaitingReply reports whether the conversation is awaiting a reply.
	AwaitingReply bool `json:"awaiting_reply,omitempty"`
	// ReplyWindowUntil is the reply window expiration timestamp, when applicable.
	ReplyWindowUntil string `json:"reply_window_until,omitempty"`
	// Archived reports whether the chat is archived.
	Archived bool `json:"archived,omitempty"`
	// Pinned reports whether the chat is pinned.
	Pinned bool `json:"pinned,omitempty"`
	// MutedUntil is the mute expiration timestamp, when muted.
	MutedUntil string `json:"muted_until,omitempty"`
	// UnreadCount is the number of unread messages.
	UnreadCount int `json:"unread_count,omitempty"`
	// Blocked reports whether the contact is blocked.
	Blocked bool `json:"blocked,omitempty"`
	// EphemeralSeconds is the disappearing messages duration in seconds.
	EphemeralSeconds int `json:"ephemeral_seconds,omitempty"`
	// Labels lists WhatsApp Business label IDs (WhatsApp only).
	Labels []string `json:"labels,omitempty"`
	// PictureURL is the chat profile picture URL.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the chat preview picture URL.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// LastMessageAt is the UTC timestamp of the latest message.
	LastMessageAt *time.Time `json:"last_message_at,omitempty"`
	// LastMessageID is the ID of the latest message.
	LastMessageID string `json:"last_message_id,omitempty"`
	// LastMessagePreview is the preview text of the latest message.
	LastMessagePreview string `json:"last_message_preview,omitempty"`
	// LastMessageType is the content type of the latest message.
	LastMessageType string `json:"last_message_type,omitempty"`
	// LastMessageDirection is "in" or "out" for the latest message.
	LastMessageDirection string `json:"last_message_direction,omitempty"`
	// LastMessageAuthor identifies the author of the latest message.
	LastMessageAuthor *Participant `json:"last_message_author,omitempty"`
	// Group holds embedded group metadata for group conversations.
	Group *ChatGroupInfo `json:"group,omitempty"`
	// IsBusiness reports whether the contact is a WhatsApp Business account.
	IsBusiness bool `json:"is_business,omitempty"`
	// BusinessName is the contact's verified business name, when present.
	BusinessName string `json:"business_name,omitempty"`
	// CommonGroups lists groups shared with this contact.
	CommonGroups []ChatCommonGroup `json:"common_groups,omitempty"`
	// Notes holds WhatsApp Business notes for the conversation.
	Notes string `json:"notes,omitempty"`
	// Ad holds Click-to-WhatsApp ad referral metadata, when present.
	Ad *ChatAdReferral `json:"ad,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Chat represents a WhatsApp conversation in Orkesio.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the opaque conversation identifier (e.g., "5511999999999@s.whatsapp.net" or "...@g.us").
- `LID` (`string`) — tag ``json:"lid,omitempty"``: LID is the WhatsApp linked identifier, when available.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the conversation type ("direct", "group", "newsletter", "broadcast", "status", "channel").
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the conversation display name.
- `ContactName` (`string`) — tag ``json:"contact_name,omitempty"``: ContactName is the address-book contact name (WhatsApp only).
- `PushName` (`string`) — tag ``json:"push_name,omitempty"``: PushName is the contact's WhatsApp push name.
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the contact's WhatsApp @username, when available.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the contact's phone number, when available.
- `LeadID` (`string`) — tag ``json:"lead_id,omitempty"``: LeadID is the opaque CRM lead identifier for direct conversations.
- `Lead` (`*Lead`) — tag ``json:"lead,omitempty"``: Lead holds the embedded CRM lead when returned alongside the chat.
- `AssignedTo` (`string`) — tag ``json:"assigned_to,omitempty"``: AssignedTo is the assigned agent identifier.
- `AssignedUser` (`*AssignedUser`) — tag ``json:"assigned_user,omitempty"``: AssignedUser holds details of the assigned user, when present.
- `TicketOpen` (`bool`) — tag ``json:"ticket_open,omitempty"``: TicketOpen reports whether the support ticket is open.
- `AwaitingReply` (`bool`) — tag ``json:"awaiting_reply,omitempty"``: AwaitingReply reports whether the conversation is awaiting a reply.
- `ReplyWindowUntil` (`string`) — tag ``json:"reply_window_until,omitempty"``: ReplyWindowUntil is the reply window expiration timestamp, when applicable.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the chat is archived.
- `Pinned` (`bool`) — tag ``json:"pinned,omitempty"``: Pinned reports whether the chat is pinned.
- `MutedUntil` (`string`) — tag ``json:"muted_until,omitempty"``: MutedUntil is the mute expiration timestamp, when muted.
- `UnreadCount` (`int`) — tag ``json:"unread_count,omitempty"``: UnreadCount is the number of unread messages.
- `Blocked` (`bool`) — tag ``json:"blocked,omitempty"``: Blocked reports whether the contact is blocked.
- `EphemeralSeconds` (`int`) — tag ``json:"ephemeral_seconds,omitempty"``: EphemeralSeconds is the disappearing messages duration in seconds.
- `Labels` (`[]string`) — tag ``json:"labels,omitempty"``: Labels lists WhatsApp Business label IDs (WhatsApp only).
- `PictureURL` (`string`) — tag ``json:"picture_url,omitempty"``: PictureURL is the chat profile picture URL.
- `PicturePreviewURL` (`string`) — tag ``json:"picture_preview_url,omitempty"``: PicturePreviewURL is the chat preview picture URL.
- `LastMessageAt` (`*time.Time`) — tag ``json:"last_message_at,omitempty"``: LastMessageAt is the UTC timestamp of the latest message.
- `LastMessageID` (`string`) — tag ``json:"last_message_id,omitempty"``: LastMessageID is the ID of the latest message.
- `LastMessagePreview` (`string`) — tag ``json:"last_message_preview,omitempty"``: LastMessagePreview is the preview text of the latest message.
- `LastMessageType` (`string`) — tag ``json:"last_message_type,omitempty"``: LastMessageType is the content type of the latest message.
- `LastMessageDirection` (`string`) — tag ``json:"last_message_direction,omitempty"``: LastMessageDirection is "in" or "out" for the latest message.
- `LastMessageAuthor` (`*Participant`) — tag ``json:"last_message_author,omitempty"``: LastMessageAuthor identifies the author of the latest message.
- `Group` (`*ChatGroupInfo`) — tag ``json:"group,omitempty"``: Group holds embedded group metadata for group conversations.
- `IsBusiness` (`bool`) — tag ``json:"is_business,omitempty"``: IsBusiness reports whether the contact is a WhatsApp Business account.
- `BusinessName` (`string`) — tag ``json:"business_name,omitempty"``: BusinessName is the contact's verified business name, when present.
- `CommonGroups` (`[]ChatCommonGroup`) — tag ``json:"common_groups,omitempty"``: CommonGroups lists groups shared with this contact.
- `Notes` (`string`) — tag ``json:"notes,omitempty"``: Notes holds WhatsApp Business notes for the conversation.
- `Ad` (`*ChatAdReferral`) — tag ``json:"ad,omitempty"``: Ad holds Click-to-WhatsApp ad referral metadata, when present.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c Chat) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Chat] fields merged with unknown fields preserved in Extra.

```go
func (c *Chat) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Chat] fields and preserves unknown JSON keys in Extra.

#### `type ChatAdReferral` (struct)

```go
type ChatAdReferral struct {
	// SourceType is "ad" or "post".
	SourceType string `json:"source_type,omitempty"`
	// SourceID is the Meta ad or post identifier.
	SourceID string `json:"source_id,omitempty"`
	// SourceURL is the ad or post URL.
	SourceURL string `json:"source_url,omitempty"`
	// Headline is the ad headline text.
	Headline string `json:"headline,omitempty"`
	// Body is the ad body text.
	Body string `json:"body,omitempty"`
	// MediaType is "image" or "video".
	MediaType string `json:"media_type,omitempty"`
	// MediaURL is the ad media URL.
	MediaURL string `json:"media_url,omitempty"`
	// ThumbnailURL is the ad thumbnail URL.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// CTWAClID is the Click-to-WhatsApp click identifier.
	CTWAClID string `json:"ctwa_clid,omitempty"`
	// WelcomeMessage is the prefilled welcome message configured on the ad.
	WelcomeMessage string `json:"welcome_message,omitempty"`
	// ClickedAt is the UTC timestamp when the user clicked the ad.
	ClickedAt string `json:"clicked_at,omitempty"`
}
```

ChatAdReferral holds Click-to-WhatsApp ad referral metadata on [Chat].

**Campos:**

- `SourceType` (`string`) — tag ``json:"source_type,omitempty"``: SourceType is "ad" or "post".
- `SourceID` (`string`) — tag ``json:"source_id,omitempty"``: SourceID is the Meta ad or post identifier.
- `SourceURL` (`string`) — tag ``json:"source_url,omitempty"``: SourceURL is the ad or post URL.
- `Headline` (`string`) — tag ``json:"headline,omitempty"``: Headline is the ad headline text.
- `Body` (`string`) — tag ``json:"body,omitempty"``: Body is the ad body text.
- `MediaType` (`string`) — tag ``json:"media_type,omitempty"``: MediaType is "image" or "video".
- `MediaURL` (`string`) — tag ``json:"media_url,omitempty"``: MediaURL is the ad media URL.
- `ThumbnailURL` (`string`) — tag ``json:"thumbnail_url,omitempty"``: ThumbnailURL is the ad thumbnail URL.
- `CTWAClID` (`string`) — tag ``json:"ctwa_clid,omitempty"``: CTWAClID is the Click-to-WhatsApp click identifier.
- `WelcomeMessage` (`string`) — tag ``json:"welcome_message,omitempty"``: WelcomeMessage is the prefilled welcome message configured on the ad.
- `ClickedAt` (`string`) — tag ``json:"clicked_at,omitempty"``: ClickedAt is the UTC timestamp when the user clicked the ad.

#### `type ChatCommonGroup` (struct)

```go
type ChatCommonGroup struct {
	// ID is the shared group identifier.
	ID string `json:"id,omitempty"`
	// Name is the shared group subject.
	Name string `json:"name,omitempty"`
	// Community reports whether the shared group is a WhatsApp Community.
	Community bool `json:"community,omitempty"`
	// ParentCommunity summarizes the parent community if this is a subgroup.
	ParentCommunity *CommunitySummary `json:"parent_community,omitempty"`
}
```

ChatCommonGroup summarizes a group shared with a direct contact on [Chat].

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the shared group identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the shared group subject.
- `Community` (`bool`) — tag ``json:"community,omitempty"``: Community reports whether the shared group is a WhatsApp Community.
- `ParentCommunity` (`*CommunitySummary`) — tag ``json:"parent_community,omitempty"``: ParentCommunity summarizes the parent community if this is a subgroup.

#### `type ChatCount` (struct)

```go
type ChatCount struct {
	// TotalChats holds total conversation count breakdown.
	TotalChats *ChatCountBucket `json:"total_chats,omitempty"`
	// OpenChats holds open conversation count breakdown.
	OpenChats *ChatCountBucket `json:"open_chats,omitempty"`
	// ArchivedChats holds archived conversation count breakdown.
	ArchivedChats *ChatCountBucket `json:"archived_chats,omitempty"`
	// GroupChats holds group conversation count breakdown.
	GroupChats *ChatCountBucket `json:"group_chats,omitempty"`
	// BlockedChats holds blocked conversation count breakdown.
	BlockedChats *ChatCountBucket `json:"blocked_chats,omitempty"`
	// LabelCounts holds per-label chat counts.
	LabelCounts []ChatNamedCount `json:"label_counts,omitempty"`
	// AttendantCounts holds per-attendant chat counts.
	AttendantCounts []ChatNamedCount `json:"attendant_counts,omitempty"`
	// TagCounts holds per-CRM-tag chat counts.
	TagCounts []ChatTagCount `json:"tag_counts,omitempty"`
}
```

ChatCount represents the response of GET /chats/count.

**Campos:**

- `TotalChats` (`*ChatCountBucket`) — tag ``json:"total_chats,omitempty"``: TotalChats holds total conversation count breakdown.
- `OpenChats` (`*ChatCountBucket`) — tag ``json:"open_chats,omitempty"``: OpenChats holds open conversation count breakdown.
- `ArchivedChats` (`*ChatCountBucket`) — tag ``json:"archived_chats,omitempty"``: ArchivedChats holds archived conversation count breakdown.
- `GroupChats` (`*ChatCountBucket`) — tag ``json:"group_chats,omitempty"``: GroupChats holds group conversation count breakdown.
- `BlockedChats` (`*ChatCountBucket`) — tag ``json:"blocked_chats,omitempty"``: BlockedChats holds blocked conversation count breakdown.
- `LabelCounts` (`[]ChatNamedCount`) — tag ``json:"label_counts,omitempty"``: LabelCounts holds per-label chat counts.
- `AttendantCounts` (`[]ChatNamedCount`) — tag ``json:"attendant_counts,omitempty"``: AttendantCounts holds per-attendant chat counts.
- `TagCounts` (`[]ChatTagCount`) — tag ``json:"tag_counts,omitempty"``: TagCounts holds per-CRM-tag chat counts.

#### `type ChatCountBucket` (struct)

```go
type ChatCountBucket struct {
	// Total is the total number of conversations in the bucket.
	Total int64 `json:"total,omitempty"`
	// Unread is the number of unread conversations in the bucket.
	Unread int64 `json:"unread,omitempty"`
}
```

ChatCountBucket holds total and unread conversation counts for a category.

**Campos:**

- `Total` (`int64`) — tag ``json:"total,omitempty"``: Total is the total number of conversations in the bucket.
- `Unread` (`int64`) — tag ``json:"unread,omitempty"``: Unread is the number of unread conversations in the bucket.

#### `type ChatDeleteParams` (struct)

```go
type ChatDeleteParams struct {
	// WhatsApp deletes the conversation on WhatsApp when non-nil.
	WhatsApp *bool
	// Local deletes the conversation from Orkesio storage when non-nil.
	Local *bool
}
```

ChatDeleteParams configures [ChatsService.Delete].

**Campos:**

- `WhatsApp` (`*bool`): WhatsApp deletes the conversation on WhatsApp when non-nil.
- `Local` (`*bool`): Local deletes the conversation from Orkesio storage when non-nil.

#### `type ChatDeletedEventData` (struct)

```go
type ChatDeletedEventData struct {
	// Chat identifies the deleted conversation.
	Chat Chat `json:"chat"`
}
```

ChatDeletedEventData is the payload for [EventChatDeleted].

**Campos:**

- `Chat` (`Chat`) — tag ``json:"chat"``: Chat identifies the deleted conversation.

#### `type ChatGroupInfo` (struct)

```go
type ChatGroupInfo struct {
	// IsAdmin reports whether the inbox is a group administrator.
	IsAdmin bool `json:"is_admin,omitempty"`
	// IsMember reports whether the inbox is currently a group member.
	IsMember bool `json:"is_member,omitempty"`
	// Announce reports whether only admins can send messages.
	Announce bool `json:"announce,omitempty"`
	// Community reports whether this group is a WhatsApp Community.
	Community bool `json:"community,omitempty"`
	// ParentCommunity summarizes the parent community if this is a subgroup.
	ParentCommunity *CommunitySummary `json:"parent_community,omitempty"`
}
```

ChatGroupInfo holds compact group metadata embedded on [Chat].

**Campos:**

- `IsAdmin` (`bool`) — tag ``json:"is_admin,omitempty"``: IsAdmin reports whether the inbox is a group administrator.
- `IsMember` (`bool`) — tag ``json:"is_member,omitempty"``: IsMember reports whether the inbox is currently a group member.
- `Announce` (`bool`) — tag ``json:"announce,omitempty"``: Announce reports whether only admins can send messages.
- `Community` (`bool`) — tag ``json:"community,omitempty"``: Community reports whether this group is a WhatsApp Community.
- `ParentCommunity` (`*CommunitySummary`) — tag ``json:"parent_community,omitempty"``: ParentCommunity summarizes the parent community if this is a subgroup.

#### `type ChatHistorySyncParams` (struct)

```go
type ChatHistorySyncParams struct {
	// ChatID identifies the conversation to fetch older messages for.
	ChatID string `json:"chat_id"`
	// Count is the requested number of older messages.
	Count *int `json:"count,omitempty"`
	// BeforeID requests messages older than this message ID.
	BeforeID string `json:"before_id,omitempty"`
	// BeforeAt requests messages older than this UTC timestamp.
	BeforeAt string `json:"before_at,omitempty"`
	// BeforeDirection specifies the direction of the anchor message ("in" or "out").
	BeforeDirection string `json:"before_direction,omitempty"`
	// RequestID continues an existing history sync request.
	RequestID string `json:"request_id,omitempty"`
	// Mode selects the sync mode.
	Mode string `json:"mode,omitempty"`
	// Wait waits for messages in the response when true.
	Wait *bool `json:"wait,omitempty"`
	// TimeoutMS caps how long to wait when Wait is true.
	TimeoutMS *int `json:"timeout_ms,omitempty"`
}
```

ChatHistorySyncParams configures [ChatsService.RequestHistory].

**Campos:**

- `ChatID` (`string`) — tag ``json:"chat_id"``: ChatID identifies the conversation to fetch older messages for.
- `Count` (`*int`) — tag ``json:"count,omitempty"``: Count is the requested number of older messages.
- `BeforeID` (`string`) — tag ``json:"before_id,omitempty"``: BeforeID requests messages older than this message ID.
- `BeforeAt` (`string`) — tag ``json:"before_at,omitempty"``: BeforeAt requests messages older than this UTC timestamp.
- `BeforeDirection` (`string`) — tag ``json:"before_direction,omitempty"``: BeforeDirection specifies the direction of the anchor message ("in" or "out").
- `RequestID` (`string`) — tag ``json:"request_id,omitempty"``: RequestID continues an existing history sync request.
- `Mode` (`string`) — tag ``json:"mode,omitempty"``: Mode selects the sync mode.
- `Wait` (`*bool`) — tag ``json:"wait,omitempty"``: Wait waits for messages in the response when true.
- `TimeoutMS` (`*int`) — tag ``json:"timeout_ms,omitempty"``: TimeoutMS caps how long to wait when Wait is true.

#### `type ChatHistorySyncResult` (struct)

```go
type ChatHistorySyncResult struct {
	// RequestID identifies the history sync request.
	RequestID string `json:"request_id,omitempty"`
	// Status is the sync status.
	Status string `json:"status,omitempty"`
	// HasMore reports whether older messages remain.
	HasMore *bool `json:"has_more,omitempty"`
	// HistoryAccess reports history access state.
	HistoryAccess string `json:"history_access,omitempty"`
	// ReceivedMessages is the number of messages received.
	ReceivedMessages int `json:"received_messages,omitempty"`
	// Messages holds returned messages when Wait is true.
	Messages []Message `json:"messages,omitempty"`
	// NextRequest holds parameters to request the next history batch.
	NextRequest json.RawMessage `json:"next_request,omitempty"`
	// Error holds an error message if history sync failed.
	Error string `json:"error,omitempty"`
}
```

ChatHistorySyncResult represents the response of POST /chats/history-sync.

**Campos:**

- `RequestID` (`string`) — tag ``json:"request_id,omitempty"``: RequestID identifies the history sync request.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the sync status.
- `HasMore` (`*bool`) — tag ``json:"has_more,omitempty"``: HasMore reports whether older messages remain.
- `HistoryAccess` (`string`) — tag ``json:"history_access,omitempty"``: HistoryAccess reports history access state.
- `ReceivedMessages` (`int`) — tag ``json:"received_messages,omitempty"``: ReceivedMessages is the number of messages received.
- `Messages` (`[]Message`) — tag ``json:"messages,omitempty"``: Messages holds returned messages when Wait is true.
- `NextRequest` (`json.RawMessage`) — tag ``json:"next_request,omitempty"``: NextRequest holds parameters to request the next history batch.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error holds an error message if history sync failed.

#### `type ChatListParams` (struct)

```go
type ChatListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search filters chats by text query.
	Search string
	// Type filters by chat type ("direct", "group", etc.).
	Type string
	// Archived filters archived chats when non-nil.
	Archived *bool
	// Pinned filters pinned chats when non-nil.
	Pinned *bool
	// Unread filters unread chats when non-nil.
	Unread *bool
	// Blocked filters blocked chats when non-nil.
	Blocked *bool
	// LabelID filters by WhatsApp Business label ID.
	LabelID string
	// AwaitingReply filters chats awaiting reply when non-nil.
	AwaitingReply *bool
	// LeadStatus filters by CRM lead status.
	LeadStatus string
	// AssignedTo filters by assigned agent.
	AssignedTo string
	// TicketOpen filters by open ticket state when non-nil.
	TicketOpen *bool
	// Tag filters by CRM lead tag.
	Tag string
	// Sort sets the sort order.
	Sort string
	// Filter sets an advanced filter expression.
	Filter string
	// Match sets the filter match mode.
	Match string
	// Total requests total count calculation when true.
	Total *bool
}
```

ChatListParams configures [ChatsService.List] and [ChatsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Search` (`string`): Search filters chats by text query.
- `Type` (`string`): Type filters by chat type ("direct", "group", etc.).
- `Archived` (`*bool`): Archived filters archived chats when non-nil.
- `Pinned` (`*bool`): Pinned filters pinned chats when non-nil.
- `Unread` (`*bool`): Unread filters unread chats when non-nil.
- `Blocked` (`*bool`): Blocked filters blocked chats when non-nil.
- `LabelID` (`string`): LabelID filters by WhatsApp Business label ID.
- `AwaitingReply` (`*bool`): AwaitingReply filters chats awaiting reply when non-nil.
- `LeadStatus` (`string`): LeadStatus filters by CRM lead status.
- `AssignedTo` (`string`): AssignedTo filters by assigned agent.
- `TicketOpen` (`*bool`): TicketOpen filters by open ticket state when non-nil.
- `Tag` (`string`): Tag filters by CRM lead tag.
- `Sort` (`string`): Sort sets the sort order.
- `Filter` (`string`): Filter sets an advanced filter expression.
- `Match` (`string`): Match sets the filter match mode.
- `Total` (`*bool`): Total requests total count calculation when true.

#### `type ChatNamedCount` (struct)

```go
type ChatNamedCount struct {
	// ID is the label or attendant identifier.
	ID string `json:"id,omitempty"`
	// Name is the label or attendant display name.
	Name string `json:"name,omitempty"`
	// Total is the total number of matching conversations.
	Total int64 `json:"total,omitempty"`
	// Unread is the number of unread matching conversations.
	Unread int64 `json:"unread,omitempty"`
}
```

ChatNamedCount holds total and unread counts for a named label or attendant.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the label or attendant identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the label or attendant display name.
- `Total` (`int64`) — tag ``json:"total,omitempty"``: Total is the total number of matching conversations.
- `Unread` (`int64`) — tag ``json:"unread,omitempty"``: Unread is the number of unread matching conversations.

#### `type ChatNotes` (struct)

```go
type ChatNotes struct {
	// Notes holds the refreshed WhatsApp Business notes text.
	Notes string `json:"notes,omitempty"`
	// Source identifies the source of the notes (for example, "whatsapp").
	Source string `json:"source,omitempty"`
}
```

ChatNotes represents the response of POST /chats/notes/refresh.

**Campos:**

- `Notes` (`string`) — tag ``json:"notes,omitempty"``: Notes holds the refreshed WhatsApp Business notes text.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source identifies the source of the notes (for example, "whatsapp").

#### `type ChatPicture` (struct)

```go
type ChatPicture struct {
	// URL is the profile picture URL.
	URL string `json:"url,omitempty"`
}
```

ChatPicture represents the response of GET /chats/{chat_id}/picture.

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the profile picture URL.

#### `type ChatPictureParams` (struct)

```go
type ChatPictureParams struct {
	// Size selects picture size ("preview" or "full").
	Size string
	// Force bypasses cached picture when true.
	Force *bool
}
```

ChatPictureParams configures [ChatsService.Picture].

**Campos:**

- `Size` (`string`): Size selects picture size ("preview" or "full").
- `Force` (`*bool`): Force bypasses cached picture when true.

#### `type ChatPresenceEventData` (struct)

```go
type ChatPresenceEventData struct {
	// Chat identifies the conversation.
	Chat *Chat `json:"chat,omitempty"`
	// State is the presence state (for example, "composing", "recording", "available", "unavailable").
	State string `json:"state"`
	// Participant identifies the group participant, when applicable.
	Participant string `json:"participant,omitempty"`
	// LastSeenAt is the last-seen timestamp when offline and visible.
	LastSeenAt *time.Time `json:"last_seen_at,omitempty"`
}
```

ChatPresenceEventData is the payload for [EventChatPresence].

**Campos:**

- `Chat` (`*Chat`) — tag ``json:"chat,omitempty"``: Chat identifies the conversation.
- `State` (`string`) — tag ``json:"state"``: State is the presence state (for example, "composing", "recording", "available", "unavailable").
- `Participant` (`string`) — tag ``json:"participant,omitempty"``: Participant identifies the group participant, when applicable.
- `LastSeenAt` (`*time.Time`) — tag ``json:"last_seen_at,omitempty"``: LastSeenAt is the last-seen timestamp when offline and visible.

#### `type ChatPresenceParams` (struct)

```go
type ChatPresenceParams struct {
	// ChatID identifies the target conversation.
	ChatID string `json:"chat_id"`
	// State is the presence indicator ("composing", "recording", "paused").
	State string `json:"state"`
	// DurationMS optionally specifies how long to display presence in milliseconds.
	DurationMS *int `json:"duration_ms,omitempty"`
}
```

ChatPresenceParams configures [ChatsService.SendPresence].

**Campos:**

- `ChatID` (`string`) — tag ``json:"chat_id"``: ChatID identifies the target conversation.
- `State` (`string`) — tag ``json:"state"``: State is the presence indicator ("composing", "recording", "paused").
- `DurationMS` (`*int`) — tag ``json:"duration_ms,omitempty"``: DurationMS optionally specifies how long to display presence in milliseconds.

#### `type ChatRefreshNotesParams` (struct)

```go
type ChatRefreshNotesParams struct {
	// ChatID identifies the chat whose WhatsApp Business notes should be refreshed.
	ChatID string `json:"chat_id"`
	// Force forces a fresh fetch from WhatsApp when true.
	Force *bool `json:"force,omitempty"`
}
```

ChatRefreshNotesParams configures [ChatsService.RefreshNotes].

**Campos:**

- `ChatID` (`string`) — tag ``json:"chat_id"``: ChatID identifies the chat whose WhatsApp Business notes should be refreshed.
- `Force` (`*bool`) — tag ``json:"force,omitempty"``: Force forces a fresh fetch from WhatsApp when true.

#### `type ChatResolveItem` (struct)

```go
type ChatResolveItem struct {
	// ChatID is the conversation identifier.
	ChatID string `json:"chat_id"`
	// LastMessageAt optionally scopes resolution to messages up to this UTC timestamp.
	LastMessageAt string `json:"last_message_at,omitempty"`
}
```

ChatResolveItem identifies one conversation to mark as resolved in
[ChatResolveParams].

**Campos:**

- `ChatID` (`string`) — tag ``json:"chat_id"``: ChatID is the conversation identifier.
- `LastMessageAt` (`string`) — tag ``json:"last_message_at,omitempty"``: LastMessageAt optionally scopes resolution to messages up to this UTC timestamp.

#### `type ChatResolveParams` (struct)

```go
type ChatResolveParams struct {
	// Chats lists the conversations to mark as resolved.
	Chats []ChatResolveItem `json:"chats"`
}
```

ChatResolveParams configures [ChatsService.Resolve].

**Campos:**

- `Chats` (`[]ChatResolveItem`) — tag ``json:"chats"``: Chats lists the conversations to mark as resolved.

#### `type ChatResolveResult` (struct)

```go
type ChatResolveResult struct {
	// Resolved is the number of resolved conversations.
	Resolved int `json:"resolved,omitempty"`
}
```

ChatResolveResult represents the response of POST /chats/resolve.

**Campos:**

- `Resolved` (`int`) — tag ``json:"resolved,omitempty"``: Resolved is the number of resolved conversations.

#### `type ChatTagCount` (struct)

```go
type ChatTagCount struct {
	// Name is the CRM tag name.
	Name string `json:"name,omitempty"`
	// Total is the total number of matching conversations.
	Total int64 `json:"total,omitempty"`
	// Unread is the number of unread matching conversations.
	Unread int64 `json:"unread,omitempty"`
}
```

ChatTagCount holds total and unread counts for a CRM tag.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the CRM tag name.
- `Total` (`int64`) — tag ``json:"total,omitempty"``: Total is the total number of matching conversations.
- `Unread` (`int64`) — tag ``json:"unread,omitempty"``: Unread is the number of unread matching conversations.

#### `type ChatUpdateParams` (struct)

```go
type ChatUpdateParams struct {
	// ChatID identifies the conversation to update (sent in the JSON body).
	ChatID string `json:"chat_id"`
	// AssignedTo updates the assigned agent when non-nil.
	AssignedTo *string `json:"assigned_to,omitempty"`
	// TicketOpen opens or closes the ticket when non-nil.
	TicketOpen *bool `json:"ticket_open,omitempty"`
	// Archived archives or unarchives the chat when non-nil.
	Archived *bool `json:"archived,omitempty"`
	// Pinned pins or unpins the chat when non-nil.
	Pinned *bool `json:"pinned,omitempty"`
	// MutedUntil sets or clears mute expiration when non-nil.
	MutedUntil *string `json:"muted_until,omitempty"`
	// Unread marks the chat unread or read when non-nil.
	Unread *bool `json:"unread,omitempty"`
	// EphemeralSeconds configures disappearing messages duration when non-nil.
	EphemeralSeconds *int `json:"ephemeral_seconds,omitempty"`
	// Labels replaces WhatsApp Business label IDs when non-nil.
	Labels []string `json:"labels,omitempty"`
	// AddLabels appends WhatsApp Business label IDs without replacing existing ones.
	AddLabels []string `json:"add_labels,omitempty"`
	// RemoveLabels removes specific WhatsApp Business label IDs.
	RemoveLabels []string `json:"remove_labels,omitempty"`
	// Notes updates WhatsApp Business chat notes when non-nil.
	Notes *string `json:"notes,omitempty"`
}
```

ChatUpdateParams configures [ChatsService.Update] (PATCH /chats). Multiple
fields may be updated in one request.

**Campos:**

- `ChatID` (`string`) — tag ``json:"chat_id"``: ChatID identifies the conversation to update (sent in the JSON body).
- `AssignedTo` (`*string`) — tag ``json:"assigned_to,omitempty"``: AssignedTo updates the assigned agent when non-nil.
- `TicketOpen` (`*bool`) — tag ``json:"ticket_open,omitempty"``: TicketOpen opens or closes the ticket when non-nil.
- `Archived` (`*bool`) — tag ``json:"archived,omitempty"``: Archived archives or unarchives the chat when non-nil.
- `Pinned` (`*bool`) — tag ``json:"pinned,omitempty"``: Pinned pins or unpins the chat when non-nil.
- `MutedUntil` (`*string`) — tag ``json:"muted_until,omitempty"``: MutedUntil sets or clears mute expiration when non-nil.
- `Unread` (`*bool`) — tag ``json:"unread,omitempty"``: Unread marks the chat unread or read when non-nil.
- `EphemeralSeconds` (`*int`) — tag ``json:"ephemeral_seconds,omitempty"``: EphemeralSeconds configures disappearing messages duration when non-nil.
- `Labels` (`[]string`) — tag ``json:"labels,omitempty"``: Labels replaces WhatsApp Business label IDs when non-nil.
- `AddLabels` (`[]string`) — tag ``json:"add_labels,omitempty"``: AddLabels appends WhatsApp Business label IDs without replacing existing ones.
- `RemoveLabels` (`[]string`) — tag ``json:"remove_labels,omitempty"``: RemoveLabels removes specific WhatsApp Business label IDs.
- `Notes` (`*string`) — tag ``json:"notes,omitempty"``: Notes updates WhatsApp Business chat notes when non-nil.

#### `type ChatUpdatedEventData` (struct)

```go
type ChatUpdatedEventData struct {
	// Chat is the updated conversation state.
	Chat Chat `json:"chat"`
	// Changes lists the field names that changed.
	Changes []string `json:"changes,omitempty"`
}
```

ChatUpdatedEventData is the payload for [EventChatUpdated].

**Campos:**

- `Chat` (`Chat`) — tag ``json:"chat"``: Chat is the updated conversation state.
- `Changes` (`[]string`) — tag ``json:"changes,omitempty"``: Changes lists the field names that changed.

#### `type ChatsService` (struct)

```go
type ChatsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ChatsService provides conversation listing, updates, counts, presence,
pictures, notes, and history sync operations.

**Métodos:**

```go
func (s *ChatsService) All(ctx context.Context, params ChatListParams) iter.Seq2[Chat, error]
```

- **Parâmetros:** `ctx context.Context`, `params ChatListParams`
- **Retornos:** `iter.Seq2[Chat, error]`

All returns an iterator over all conversations matching params (GET /chats).

```go
func (s *ChatsService) Count(ctx context.Context) (ChatCount, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ChatCount`, `*Response`, `error`

Count returns aggregate conversation counts (GET /chats/count).

```go
func (s *ChatsService) Delete(ctx context.Context, chatID string, params ChatDeleteParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `chatID string`, `params ChatDeleteParams`
- **Retornos:** `*Response`, `error`

Delete deletes a conversation and its messages (DELETE /chats/{chat_id}).
Warning: permanently deletes chat history and is never retried automatically.

```go
func (s *ChatsService) Get(ctx context.Context, chatID string, includePicture bool) (Chat, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `chatID string`, `includePicture bool`
- **Retornos:** `Chat`, `*Response`, `error`

Get returns details for a single conversation (GET /chats/{chat_id}).

```go
func (s *ChatsService) List(ctx context.Context, params ChatListParams) (Page[Chat], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ChatListParams`
- **Retornos:** `Page[Chat]`, `*Response`, `error`

List returns a cursor-paginated page of conversations (GET /chats).

```go
func (s *ChatsService) Picture(ctx context.Context, chatID string, params ChatPictureParams) (ChatPicture, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `chatID string`, `params ChatPictureParams`
- **Retornos:** `ChatPicture`, `*Response`, `error`

Picture returns the profile picture URL of a conversation
(GET /chats/{chat_id}/picture).

```go
func (s *ChatsService) RefreshNotes(ctx context.Context, params ChatRefreshNotesParams) (ChatNotes, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ChatRefreshNotesParams`
- **Retornos:** `ChatNotes`, `*Response`, `error`

RefreshNotes reloads WhatsApp Business notes for a conversation
(POST /chats/notes/refresh). This operation is never retried automatically.

```go
func (s *ChatsService) RequestHistory(ctx context.Context, params ChatHistorySyncParams) (ChatHistorySyncResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ChatHistorySyncParams`
- **Retornos:** `ChatHistorySyncResult`, `*Response`, `error`

RequestHistory requests older messages for a conversation from the linked
phone (POST /chats/history-sync). This operation is never retried automatically.

```go
func (s *ChatsService) Resolve(ctx context.Context, params ChatResolveParams) (ChatResolveResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ChatResolveParams`
- **Retornos:** `ChatResolveResult`, `*Response`, `error`

Resolve marks conversations awaiting reply as resolved (POST /chats/resolve).
This operation is never retried automatically.

```go
func (s *ChatsService) SendPresence(ctx context.Context, params ChatPresenceParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ChatPresenceParams`
- **Retornos:** `*Response`, `error`

SendPresence sends a typing or recording presence indicator to a chat
(POST /chats/presence). Warning: visible to real recipients and never retried
automatically.

```go
func (s *ChatsService) Update(ctx context.Context, params ChatUpdateParams) (Chat, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ChatUpdateParams`
- **Retornos:** `Chat`, `*Response`, `error`

Update updates conversation metadata and assignment (PATCH /chats). The
chat_id is sent in the JSON body. This operation is never retried automatically.

#### `type ChatwootConfig` (struct)

```go
type ChatwootConfig struct {
	// Enabled reports whether the Chatwoot integration is active.
	Enabled bool `json:"enabled"`
	// URL is the base URL of the Chatwoot instance.
	URL string `json:"url,omitempty"`
	// AccountID is the Chatwoot account identifier.
	AccountID int `json:"account_id,omitempty"`
	// ChatwootInboxID is the Chatwoot inbox identifier.
	ChatwootInboxID int `json:"chatwoot_inbox_id,omitempty"`
	// AccessToken is the Chatwoot API token (masked for non-owner tokens).
	AccessToken Secret `json:"access_token,omitzero"`
	// IgnoreGroups skips syncing group conversations when true.
	IgnoreGroups bool `json:"ignore_groups,omitempty"`
	// SignMessages prefixes outgoing messages with the agent name when true.
	SignMessages bool `json:"sign_messages,omitempty"`
	// CreateNewConversation opens a new conversation when previous is resolved.
	CreateNewConversation bool `json:"create_new_conversation,omitempty"`
	// ChatwootInboxName is the Chatwoot inbox name.
	ChatwootInboxName string `json:"chatwoot_inbox_name,omitempty"`
	// IntegrationStatus holds runtime Chatwoot integration health details.
	IntegrationStatus *ChatwootIntegrationStatus `json:"integration_status,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ChatwootConfig represents the Chatwoot integration configuration
(GET/PUT /integrations/chatwoot).

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled reports whether the Chatwoot integration is active.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the base URL of the Chatwoot instance.
- `AccountID` (`int`) — tag ``json:"account_id,omitempty"``: AccountID is the Chatwoot account identifier.
- `ChatwootInboxID` (`int`) — tag ``json:"chatwoot_inbox_id,omitempty"``: ChatwootInboxID is the Chatwoot inbox identifier.
- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken is the Chatwoot API token (masked for non-owner tokens).
- `IgnoreGroups` (`bool`) — tag ``json:"ignore_groups,omitempty"``: IgnoreGroups skips syncing group conversations when true.
- `SignMessages` (`bool`) — tag ``json:"sign_messages,omitempty"``: SignMessages prefixes outgoing messages with the agent name when true.
- `CreateNewConversation` (`bool`) — tag ``json:"create_new_conversation,omitempty"``: CreateNewConversation opens a new conversation when previous is resolved.
- `ChatwootInboxName` (`string`) — tag ``json:"chatwoot_inbox_name,omitempty"``: ChatwootInboxName is the Chatwoot inbox name.
- `IntegrationStatus` (`*ChatwootIntegrationStatus`) — tag ``json:"integration_status,omitempty"``: IntegrationStatus holds runtime Chatwoot integration health details.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c ChatwootConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ChatwootConfig] fields merged with unknown fields preserved in Extra.

```go
func (c *ChatwootConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ChatwootConfig] fields and preserves unknown JSON keys in Extra.

#### `type ChatwootIntegrationStatus` (struct)

```go
type ChatwootIntegrationStatus struct {
	// Status is the overall check state ("ok", "warning", "error", "timeout", or "disabled").
	Status string `json:"status,omitempty"`
	// ConnectionOK reports whether the Chatwoot server is reachable.
	ConnectionOK bool `json:"connection_ok,omitempty"`
	// CredentialsOK reports whether the Chatwoot API credentials are valid.
	CredentialsOK bool `json:"credentials_ok,omitempty"`
	// ChatwootInboxExists reports whether the configured Chatwoot inbox exists.
	ChatwootInboxExists bool `json:"chatwoot_inbox_exists,omitempty"`
	// ChatwootInboxName is the Chatwoot inbox name observed on the remote server.
	ChatwootInboxName string `json:"chatwoot_inbox_name,omitempty"`
	// WebhookConfigured reports whether the Chatwoot webhook is configured.
	WebhookConfigured bool `json:"webhook_configured,omitempty"`
	// WebhookURL is the currently configured Chatwoot webhook URL.
	WebhookURL string `json:"webhook_url,omitempty"`
	// ExpectedWebhookURL is the webhook URL Orkesio expects on Chatwoot.
	ExpectedWebhookURL string `json:"expected_webhook_url,omitempty"`
	// ErrorMessage holds the error returned during health check, when any.
	ErrorMessage string `json:"error_message,omitempty"`
	// Details lists diagnostic messages from the integration check.
	Details []string `json:"details,omitempty"`
	// Message is a human-readable health summary.
	Message string `json:"message,omitempty"`
}
```

ChatwootIntegrationStatus describes the runtime health of the Chatwoot
integration returned on [ChatwootConfig].

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the overall check state ("ok", "warning", "error", "timeout", or "disabled").
- `ConnectionOK` (`bool`) — tag ``json:"connection_ok,omitempty"``: ConnectionOK reports whether the Chatwoot server is reachable.
- `CredentialsOK` (`bool`) — tag ``json:"credentials_ok,omitempty"``: CredentialsOK reports whether the Chatwoot API credentials are valid.
- `ChatwootInboxExists` (`bool`) — tag ``json:"chatwoot_inbox_exists,omitempty"``: ChatwootInboxExists reports whether the configured Chatwoot inbox exists.
- `ChatwootInboxName` (`string`) — tag ``json:"chatwoot_inbox_name,omitempty"``: ChatwootInboxName is the Chatwoot inbox name observed on the remote server.
- `WebhookConfigured` (`bool`) — tag ``json:"webhook_configured,omitempty"``: WebhookConfigured reports whether the Chatwoot webhook is configured.
- `WebhookURL` (`string`) — tag ``json:"webhook_url,omitempty"``: WebhookURL is the currently configured Chatwoot webhook URL.
- `ExpectedWebhookURL` (`string`) — tag ``json:"expected_webhook_url,omitempty"``: ExpectedWebhookURL is the webhook URL Orkesio expects on Chatwoot.
- `ErrorMessage` (`string`) — tag ``json:"error_message,omitempty"``: ErrorMessage holds the error returned during health check, when any.
- `Details` (`[]string`) — tag ``json:"details,omitempty"``: Details lists diagnostic messages from the integration check.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is a human-readable health summary.

#### `type ChatwootService` (struct)

```go
type ChatwootService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ChatwootService manages the native Chatwoot integration for an inbox.

**Métodos:**

```go
func (s *ChatwootService) Get(ctx context.Context) (ChatwootConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ChatwootConfig`, `*Response`, `error`

Get returns the current Chatwoot integration configuration
(GET /integrations/chatwoot).

```go
func (s *ChatwootService) Update(ctx context.Context, cfg ChatwootConfig) (ChatwootConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `cfg ChatwootConfig`
- **Retornos:** `ChatwootConfig`, `*Response`, `error`

Update replaces the Chatwoot integration configuration
(PUT /integrations/chatwoot). This operation is never retried automatically.

#### `type Client` (struct)

```go
type Client struct {
	// Server provides server health and administrative control operations.
	Server *ServerService
	// Inboxes provides server-level inbox administration operations (admintoken).
	Inboxes *InboxesService
	// Inbox provides inbox lifecycle, connection, and inbox-group operations.
	Inbox *InboxService
	// Accesses provides scoped access token management operations (preview).
	Accesses *AccessesService
	// Account provides WhatsApp account privacy, devices, sync, and limit operations.
	Account *AccountService
	// Proxy provides inbox proxy configuration and region listing operations.
	Proxy *ProxyService
	// Profile provides WhatsApp profile update operations.
	Profile *ProfileService
	// Chatwoot provides native Chatwoot integration configuration operations.
	Chatwoot *ChatwootService
	// Messages provides message sending, listing, actions, media, and receipts.
	Messages *MessagesService
	// Queue provides send queue inspection, clearing, and delay configuration.
	Queue *QueueService
	// Events provides real-time SSE event streaming (GET /events).
	Events *EventsService
	// Webhooks provides inbox and global server webhook management operations.
	Webhooks *WebhooksService
	// Chats provides conversation listing, updates, presence, and history sync.
	Chats *ChatsService
	// Blocks provides contact blocking and unblocking operations.
	Blocks *BlocksService
	// Contacts provides address-book contact listing, saving, and removal.
	Contacts *ContactsService
	// Numbers provides WhatsApp number verification operations.
	Numbers *NumbersService
	// Leads provides Orkesio CRM leads, custom fields, and tags operations.
	Leads *LeadsService
	// Labels provides WhatsApp Business label management and synchronization.
	Labels *LabelsService
	// Groups provides WhatsApp group and community management operations.
	Groups *GroupsService
	// StatusPosts provides WhatsApp Status listing and publishing operations.
	StatusPosts *StatusPostsService
	// Calls provides WhatsApp voice/video call REST operations.
	Calls *CallsService
	// Replies provides Orkesio quick-reply management operations.
	Replies *RepliesService
	// Campaigns provides bulk messaging campaign management operations.
	Campaigns *CampaignsService
	// Newsletters provides WhatsApp Channels (newsletters) operations.
	Newsletters *NewslettersService
	// Business provides WhatsApp Business profile and catalog operations.
	Business *BusinessService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// token is the inbox main token or scoped access token.
	token Secret
	// inboxID is the target inbox identifier sent in the "inboxid" header.
	inboxID string
	// adminToken is the server administrator token sent only in "admintoken".
	adminToken Secret
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every request.
	headers http.Header
	// retry controls automatic retries for transient failures on safe methods.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}
```

Client is a safe-for-concurrent-use HTTP client for the Orkesio API.

**Campos:**

- `Server` (`*ServerService`): Server provides server health and administrative control operations.
- `Inboxes` (`*InboxesService`): Inboxes provides server-level inbox administration operations (admintoken).
- `Inbox` (`*InboxService`): Inbox provides inbox lifecycle, connection, and inbox-group operations.
- `Accesses` (`*AccessesService`): Accesses provides scoped access token management operations (preview).
- `Account` (`*AccountService`): Account provides WhatsApp account privacy, devices, sync, and limit operations.
- `Proxy` (`*ProxyService`): Proxy provides inbox proxy configuration and region listing operations.
- `Profile` (`*ProfileService`): Profile provides WhatsApp profile update operations.
- `Chatwoot` (`*ChatwootService`): Chatwoot provides native Chatwoot integration configuration operations.
- `Messages` (`*MessagesService`): Messages provides message sending, listing, actions, media, and receipts.
- `Queue` (`*QueueService`): Queue provides send queue inspection, clearing, and delay configuration.
- `Events` (`*EventsService`): Events provides real-time SSE event streaming (GET /events).
- `Webhooks` (`*WebhooksService`): Webhooks provides inbox and global server webhook management operations.
- `Chats` (`*ChatsService`): Chats provides conversation listing, updates, presence, and history sync.
- `Blocks` (`*BlocksService`): Blocks provides contact blocking and unblocking operations.
- `Contacts` (`*ContactsService`): Contacts provides address-book contact listing, saving, and removal.
- `Numbers` (`*NumbersService`): Numbers provides WhatsApp number verification operations.
- `Leads` (`*LeadsService`): Leads provides Orkesio CRM leads, custom fields, and tags operations.
- `Labels` (`*LabelsService`): Labels provides WhatsApp Business label management and synchronization.
- `Groups` (`*GroupsService`): Groups provides WhatsApp group and community management operations.
- `StatusPosts` (`*StatusPostsService`): StatusPosts provides WhatsApp Status listing and publishing operations.
- `Calls` (`*CallsService`): Calls provides WhatsApp voice/video call REST operations.
- `Replies` (`*RepliesService`): Replies provides Orkesio quick-reply management operations.
- `Campaigns` (`*CampaignsService`): Campaigns provides bulk messaging campaign management operations.
- `Newsletters` (`*NewslettersService`): Newsletters provides WhatsApp Channels (newsletters) operations.
- `Business` (`*BusinessService`): Business provides WhatsApp Business profile and catalog operations.

**Construtores:**

```go
func NewClient(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a new [Client] configured with opts. A base URL must be
supplied via [WithBaseURL]; otherwise [ErrMissingBaseURL] is returned. It
never mutates any [*http.Client] supplied via [WithHTTPClient] and never uses
[http.DefaultClient].

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv constructs a [Client] configured from ORKESIO_BASE_URL,
ORKESIO_TOKEN, ORKESIO_INBOX_ID, ORKESIO_ADMIN_TOKEN, and ORKESIO_TIMEOUT.
Explicit [Option] values passed in opts take precedence over environment
variables. It returns [ErrMissingBaseURL] if no base URL is configured, and
[ErrMissingCredentials] if neither a token nor an admin token is configured.

**Métodos:**

```go
func (c *Client) DownloadMediaTo(ctx context.Context, rawURL string, dst io.Writer, maxBytes int64) (int64, string, error)
```

- **Parâmetros:** `ctx context.Context`, `rawURL string`, `dst io.Writer`, `maxBytes int64`
- **Retornos:** `int64`, `string`, `error`

DownloadMediaTo streams the binary content of a temporary media URL returned
by [MessagesService.DownloadMedia] directly into dst without buffering the
entire file in memory.

The client's [WithTimeout] bounds receiving the HTTP response headers and
serves as an inactivity timeout renewed on every received byte during the
transfer, allowing large files (up to 500 MB) to complete as long as data
keeps flowing and ctx remains active. It enforces HTTPS (except loopback in
tests) across redirects, never sends any authentication headers, and stops
with [ErrResponseTooLarge] if the body exceeds maxBytes (defaulting to the
client's maxResponseBytes when maxBytes <= 0).

```go
func (c *Client) DownloadMediaURL(ctx context.Context, rawURL string, maxBytes int64) ([]byte, string, error)
```

- **Parâmetros:** `ctx context.Context`, `rawURL string`, `maxBytes int64`
- **Retornos:** `[]byte`, `string`, `error`

DownloadMediaURL fetches the binary content of a temporary media URL returned
by [MessagesService.DownloadMedia] (POST /messages/media) into memory. For
large files (Orkesio supports media up to 500 MB), prefer [Client.DownloadMediaTo].

Temporary media URLs open without authentication; this method never sends
token, inboxid, admintoken, or Authorization headers (including across
redirects), allows cross-origin HTTPS redirects (or loopback HTTP in tests),
and caps the download size at maxBytes (defaulting to the client's
maxResponseBytes when maxBytes <= 0).

```go
func (c *Client) ForInbox(inboxID string) (*Client, error)
```

- **Parâmetros:** `inboxID string`
- **Retornos:** `*Client`, `error`

ForInbox returns a shallow copy of c targeting inboxID, sharing the
underlying HTTP transport and credentials without mutating c.

#### `type CommunitySubgroupResult` (struct)

```go
type CommunitySubgroupResult struct {
	// GroupID is the requested subgroup identifier.
	GroupID string `json:"group_id,omitempty"`
	// OK reports whether linking or unlinking succeeded.
	OK bool `json:"ok,omitempty"`
	// Error describes the failure reason when OK is false.
	Error string `json:"error,omitempty"`
}
```

CommunitySubgroupResult describes the outcome for one subgroup in
[CommunitySubgroupsResult].

**Campos:**

- `GroupID` (`string`) — tag ``json:"group_id,omitempty"``: GroupID is the requested subgroup identifier.
- `OK` (`bool`) — tag ``json:"ok,omitempty"``: OK reports whether linking or unlinking succeeded.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error describes the failure reason when OK is false.

#### `type CommunitySubgroupsParams` (struct)

```go
type CommunitySubgroupsParams struct {
	// GroupID identifies the community group (sent in the JSON body).
	GroupID string `json:"group_id"`
	// Action is "add" or "remove".
	Action string `json:"action"`
	// GroupIDs lists subgroup IDs to link or unlink.
	GroupIDs []string `json:"group_ids"`
}
```

CommunitySubgroupsParams configures [GroupsService.UpdateSubgroups].

**Campos:**

- `GroupID` (`string`) — tag ``json:"group_id"``: GroupID identifies the community group (sent in the JSON body).
- `Action` (`string`) — tag ``json:"action"``: Action is "add" or "remove".
- `GroupIDs` (`[]string`) — tag ``json:"group_ids"``: GroupIDs lists subgroup IDs to link or unlink.

#### `type CommunitySubgroupsResult` (struct)

```go
type CommunitySubgroupsResult struct {
	// Results holds per-subgroup operation results.
	Results []CommunitySubgroupResult `json:"results,omitempty"`
}
```

CommunitySubgroupsResult represents the response of POST /groups/subgroups.

**Campos:**

- `Results` (`[]CommunitySubgroupResult`) — tag ``json:"results,omitempty"``: Results holds per-subgroup operation results.

#### `type CommunitySummary` (struct)

```go
type CommunitySummary struct {
	// ID is the community identifier ("<id>@g.us").
	ID string `json:"id,omitempty"`
	// Name is the community name, when known.
	Name string `json:"name,omitempty"`
	// PictureURL is the full community picture URL, when known.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the thumbnail community picture URL, when known.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// DefaultSubgroupID is the announcement subgroup identifier, when known.
	DefaultSubgroupID string `json:"default_subgroup_id,omitempty"`
}
```

CommunitySummary summarizes a parent WhatsApp Community.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the community identifier ("<id>@g.us").
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the community name, when known.
- `PictureURL` (`string`) — tag ``json:"picture_url,omitempty"``: PictureURL is the full community picture URL, when known.
- `PicturePreviewURL` (`string`) — tag ``json:"picture_preview_url,omitempty"``: PicturePreviewURL is the thumbnail community picture URL, when known.
- `DefaultSubgroupID` (`string`) — tag ``json:"default_subgroup_id,omitempty"``: DefaultSubgroupID is the announcement subgroup identifier, when known.

#### `type Contact` (struct)

```go
type Contact struct {
	// ID is the contact identifier (JID).
	ID string `json:"id"`
	// Phone is the contact phone number, when available.
	Phone string `json:"phone,omitempty"`
	// Name is the saved address-book name.
	Name string `json:"name,omitempty"`
	// FirstName is the contact's first name from the address book.
	FirstName string `json:"first_name,omitempty"`
	// PushName is the contact's WhatsApp push name.
	PushName string `json:"push_name,omitempty"`
	// PicturePreviewURL is the temporary thumbnail URL of the contact photo, when known.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Contact represents a contact in the inbox address book.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the contact identifier (JID).
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the contact phone number, when available.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the saved address-book name.
- `FirstName` (`string`) — tag ``json:"first_name,omitempty"``: FirstName is the contact's first name from the address book.
- `PushName` (`string`) — tag ``json:"push_name,omitempty"``: PushName is the contact's WhatsApp push name.
- `PicturePreviewURL` (`string`) — tag ``json:"picture_preview_url,omitempty"``: PicturePreviewURL is the temporary thumbnail URL of the contact photo, when known.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c Contact) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Contact] fields merged with unknown fields preserved in Extra.

```go
func (c *Contact) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Contact] fields and preserves unknown JSON keys in Extra.

#### `type ContactCard` (struct)

```go
type ContactCard struct {
	// Name is the contact display name.
	Name string `json:"name"`
	// Phones lists the contact's phone numbers.
	Phones []ContactPhone `json:"phones,omitempty"`
	// VCard is the raw vCard string when provided by WhatsApp.
	VCard string `json:"vcard,omitempty"`
}
```

ContactCard represents a received contact vCard entry on [Message.Contacts].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the contact display name.
- `Phones` (`[]ContactPhone`) — tag ``json:"phones,omitempty"``: Phones lists the contact's phone numbers.
- `VCard` (`string`) — tag ``json:"vcard,omitempty"``: VCard is the raw vCard string when provided by WhatsApp.

#### `type ContactListParams` (struct)

```go
type ContactListParams struct {
	// ListOptions configures limit (up to 1000) and cursor pagination.
	ListOptions
	// Scope filters the contact scope when specified.
	Scope string
	// Total requests total count calculation when true.
	Total *bool
}
```

ContactListParams configures [ContactsService.List] and [ContactsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit (up to 1000) and cursor pagination.
- `Scope` (`string`): Scope filters the contact scope when specified.
- `Total` (`*bool`): Total requests total count calculation when true.

#### `type ContactPhone` (struct)

```go
type ContactPhone struct {
	// Number is the phone number with country code.
	Number string `json:"number"`
	// WAID is the WhatsApp account identifier on received contact cards.
	WAID string `json:"wa_id,omitempty"`
}
```

ContactPhone represents one phone entry in a [ContactCard] or [SendContactCard].
When unmarshaling, it accepts either an object {"number": "...", "wa_id": "..."},
a plain JSON phone string, or JSON null.

**Campos:**

- `Number` (`string`) — tag ``json:"number"``: Number is the phone number with country code.
- `WAID` (`string`) — tag ``json:"wa_id,omitempty"``: WAID is the WhatsApp account identifier on received contact cards.

**Métodos:**

```go
func (p *ContactPhone) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes either a JSON object, a JSON string, or null into p.

#### `type ContactSaveParams` (struct)

```go
type ContactSaveParams struct {
	// ContactID is the phone number or JID of the contact.
	ContactID string `json:"contact_id"`
	// Name is the name to save in the address book.
	Name string `json:"name"`
}
```

ContactSaveParams configures [ContactsService.Save].

**Campos:**

- `ContactID` (`string`) — tag ``json:"contact_id"``: ContactID is the phone number or JID of the contact.
- `Name` (`string`) — tag ``json:"name"``: Name is the name to save in the address book.

#### `type ContactUpdatedEventData` (struct)

```go
type ContactUpdatedEventData struct {
	// Contact is the updated contact.
	Contact Contact `json:"contact"`
}
```

ContactUpdatedEventData is the payload for [EventContactUpdated].

**Campos:**

- `Contact` (`Contact`) — tag ``json:"contact"``: Contact is the updated contact.

#### `type ContactsService` (struct)

```go
type ContactsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ContactsService manages address-book contacts on the inbox.

**Métodos:**

```go
func (s *ContactsService) All(ctx context.Context, params ContactListParams) iter.Seq2[Contact, error]
```

- **Parâmetros:** `ctx context.Context`, `params ContactListParams`
- **Retornos:** `iter.Seq2[Contact, error]`

All returns an iterator over all contacts matching params (GET /contacts/list).

```go
func (s *ContactsService) Delete(ctx context.Context, contactID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `contactID string`
- **Retornos:** `*Response`, `error`

Delete removes a contact from the address book (DELETE /contacts/{contact_id}).
Warning: deletes the contact and is never retried automatically.

```go
func (s *ContactsService) List(ctx context.Context, params ContactListParams) (Page[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ContactListParams`
- **Retornos:** `Page[Contact]`, `*Response`, `error`

List returns a cursor-paginated page of contacts (GET /contacts/list).

```go
func (s *ContactsService) Save(ctx context.Context, params ContactSaveParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ContactSaveParams`
- **Retornos:** `*Response`, `error`

Save saves or updates a contact in the address book (PUT /contacts).
This operation is never retried automatically.

#### `type DecimalAmount` (named)

```go
type DecimalAmount string
```

DecimalAmount represents a non-negative decimal payment amount serialized as
a valid RFC 8259 JSON number (without leading zeros or float64 precision
loss), used in payment messages separately from catalog [Millies].

**Construtores:**

```go
func ParseDecimalAmount(s string) (DecimalAmount, error)
```

- **Parâmetros:** `s string`
- **Retornos:** `DecimalAmount`, `error`

ParseDecimalAmount validates s as a non-negative JSON number string (for
example, "0", "0.50", "49.90", or "100"; leading zeros such as "007.5" are
rejected) and returns a [DecimalAmount].

**Métodos:**

```go
func (d DecimalAmount) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether d is empty or numerically equal to zero (such as "0"
or "0.00").

```go
func (d DecimalAmount) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d as a JSON number token without converting through
float64.

```go
func (d DecimalAmount) String() string
```

- **Retornos:** `string`

String returns the decimal representation of d.

```go
func (d *DecimalAmount) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON number or numeric string into d without using
float64. Per encoding/json conventions, JSON null is a no-op and leaves the
existing value of *d unchanged.

#### `type DownloadMediaParams` (struct)

```go
type DownloadMediaParams struct {
	// MessageID identifies the message whose media should be downloaded.
	MessageID string `json:"message_id"`
	// Item selects secondary media ("header", "cards.0", "audio").
	Item string `json:"item,omitempty"`
	// Base64 requests inline base64 data when true.
	Base64 *bool `json:"base64,omitempty"`
	// AudioFormat converts audio output format when supported.
	AudioFormat string `json:"audio_format,omitempty"`
	// Transcribe requests audio transcription when true.
	Transcribe *bool `json:"transcribe,omitempty"`
	// OpenAIAPIKey supplies an optional OpenAI key for transcription.
	OpenAIAPIKey *Secret `json:"-"`
	// Quoted downloads media from the quoted message when true.
	Quoted *bool `json:"quoted,omitempty"`
}
```

DownloadMediaParams configures [MessagesService.DownloadMedia].

**Campos:**

- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID identifies the message whose media should be downloaded.
- `Item` (`string`) — tag ``json:"item,omitempty"``: Item selects secondary media ("header", "cards.0", "audio").
- `Base64` (`*bool`) — tag ``json:"base64,omitempty"``: Base64 requests inline base64 data when true.
- `AudioFormat` (`string`) — tag ``json:"audio_format,omitempty"``: AudioFormat converts audio output format when supported.
- `Transcribe` (`*bool`) — tag ``json:"transcribe,omitempty"``: Transcribe requests audio transcription when true.
- `OpenAIAPIKey` (`*Secret`) — tag ``json:"-"``: OpenAIAPIKey supplies an optional OpenAI key for transcription.
- `Quoted` (`*bool`) — tag ``json:"quoted,omitempty"``: Quoted downloads media from the quoted message when true.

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

#### `type Event` (struct)

```go
type Event struct {
	// ID is the unique event identifier (for example, "evt_01JAB3K9...").
	ID string `json:"id"`
	// Type is the event type name (for example, "message.received").
	Type EventType `json:"type"`
	// CreatedAt is the UTC timestamp when the event occurred.
	CreatedAt time.Time `json:"created_at"`
	// Inbox identifies the inbox that produced the event.
	Inbox EventInbox `json:"inbox"`
	// Data holds the raw JSON object associated with the event.
	Data json.RawMessage `json:"data"`
}
```

Event represents a verified webhook or SSE event envelope delivered by the
Orkesio API. For unknown future event types, [Event.Data] preserves the raw
JSON payload without failing to decode.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique event identifier (for example, "evt_01JAB3K9...").
- `Type` (`EventType`) — tag ``json:"type"``: Type is the event type name (for example, "message.received").
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``: CreatedAt is the UTC timestamp when the event occurred.
- `Inbox` (`EventInbox`) — tag ``json:"inbox"``: Inbox identifies the inbox that produced the event.
- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data holds the raw JSON object associated with the event.

**Construtores:**

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (Event, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `Event`, `error`

ParseWebhook verifies the Standard Webhooks signature using [VerifyWebhook]
and decodes payload into an [Event]. Unknown event types are preserved with
their raw JSON in [Event.Data].

**Métodos:**

```go
func (e Event) DecodeData(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

DecodeData unmarshals [Event.Data] into dst.

#### `type EventDecodeError` (struct)

```go
type EventDecodeError struct {
	// EventID is the SSE id: header of the malformed event, if any.
	EventID string
	// Err is the underlying JSON decoding error.
	Err error
}
```

EventDecodeError reports that a complete SSE event could not be decoded as
JSON. Its Error string never includes raw payload content. Callers may
continue ranging over [EventsService.Stream] after receiving this error.

**Campos:**

- `EventID` (`string`): EventID is the SSE id: header of the malformed event, if any.
- `Err` (`error`): Err is the underlying JSON decoding error.

**Métodos:**

```go
func (e *EventDecodeError) Error() string
```

- **Retornos:** `string`

Error implements the error interface without exposing raw event data.

```go
func (e *EventDecodeError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is allows matching [*EventDecodeError] with [ErrInvalidEvent].

```go
func (e *EventDecodeError) Unwrap() error
```

- **Retornos:** `error`

Unwrap exposes the underlying decode error.

#### `type EventInbox` (struct)

```go
type EventInbox struct {
	// ID is the opaque inbox identifier.
	ID string `json:"id"`
	// Name is the inbox display name.
	Name string `json:"name,omitempty"`
	// Phone is the connected phone number, when available.
	Phone string `json:"phone,omitempty"`
	// Channel is the channel type (for example, "whatsapp_web").
	Channel string `json:"channel,omitempty"`
}
```

EventInbox identifies the inbox that emitted an [Event].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the opaque inbox identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the inbox display name.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the connected phone number, when available.
- `Channel` (`string`) — tag ``json:"channel,omitempty"``: Channel is the channel type (for example, "whatsapp_web").

#### `type EventType` (named)

```go
type EventType string
```

EventType identifies an Orkesio webhook or SSE event type. Unknown values
returned by future API versions are preserved without error.

#### `type EventsService` (struct)

```go
type EventsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

EventsService provides real-time event streaming over Server-Sent Events
(GET /events).

**Métodos:**

```go
func (s *EventsService) Stream(ctx context.Context, opts StreamOptions) iter.Seq2[StreamEvent, error]
```

- **Parâmetros:** `ctx context.Context`, `opts StreamOptions`
- **Retornos:** `iter.Seq2[StreamEvent, error]`

Stream opens a Server-Sent Events connection to GET /events and yields each
decoded [StreamEvent] through an [iter.Seq2] iterator.

Authentication is always sent in HTTP headers ("token" and "inboxid"), never
in the URL query string. Comment lines starting with ":" (such as
": connected" and ": ping") are ignored and renew the idle timeout. Repeated
event IDs are deduplicated in an O(1) circular buffer.

When ctx is canceled, Stream stops cleanly without yielding an error. When
the server closes the connection and Reconnect is false, Stream yields
[ErrStreamClosed]. Complete events with invalid JSON yield
[*EventDecodeError] (matching [ErrInvalidEvent]) and reading continues as
long as the caller keeps ranging. Partial events truncated before a blank
line are discarded per the SSE specification.

#### `type FlowActionPayload` (struct)

```go
type FlowActionPayload struct {
	// Screen is the initial WhatsApp Flow screen identifier.
	Screen string `json:"screen,omitempty"`
	// Data holds free-form screen parameters passed to the Flow.
	Data map[string]any `json:"data,omitempty"`
}
```

FlowActionPayload holds the screen and free-form data payload of a WhatsApp
Flow message.

**Campos:**

- `Screen` (`string`) — tag ``json:"screen,omitempty"``: Screen is the initial WhatsApp Flow screen identifier.
- `Data` (`map[string]any`) — tag ``json:"data,omitempty"``: Data holds free-form screen parameters passed to the Flow.

#### `type Group` (struct)

```go
type Group struct {
	// ID is the group identifier (for example, "120363028782550019@g.us").
	ID string `json:"id"`
	// Name is the group subject.
	Name string `json:"name,omitempty"`
	// NameSetAt is when the group name was last changed.
	NameSetAt *time.Time `json:"name_set_at,omitempty"`
	// NameSetBy identifies who last changed the group name.
	NameSetBy *Participant `json:"name_set_by,omitempty"`
	// IsAdmin reports whether the inbox is a group administrator.
	IsAdmin bool `json:"is_admin,omitempty"`
	// IsMember reports whether the inbox is currently a member.
	IsMember bool `json:"is_member,omitempty"`
	// CanSend reports whether the inbox is allowed to send messages in the group.
	CanSend bool `json:"can_send,omitempty"`
	// Description is the group description.
	Description string `json:"description,omitempty"`
	// DescriptionSetAt is when the group description was last changed.
	DescriptionSetAt *time.Time `json:"description_set_at,omitempty"`
	// DescriptionSetBy identifies who last changed the group description.
	DescriptionSetBy *Participant `json:"description_set_by,omitempty"`
	// Announce reports whether only admins can send messages.
	Announce bool `json:"announce,omitempty"`
	// Locked reports whether only admins can edit group info.
	Locked bool `json:"locked,omitempty"`
	// Community reports whether this group is a WhatsApp Community.
	Community bool `json:"community,omitempty"`
	// PictureURL is the group profile picture URL.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the group preview picture URL.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// Owner identifies the group creator/owner.
	Owner *Participant `json:"owner,omitempty"`
	// CreatedAt is the group creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// JoinApproval reports whether admin approval is required to join.
	JoinApproval bool `json:"join_approval,omitempty"`
	// MemberAddMode controls who can add new participants.
	MemberAddMode string `json:"member_add_mode,omitempty"`
	// EphemeralSeconds is the disappearing messages duration in seconds.
	EphemeralSeconds int `json:"ephemeral_seconds,omitempty"`
	// ParentCommunity identifies the parent community if this is a subgroup.
	ParentCommunity *CommunitySummary `json:"parent_community,omitempty"`
	// DefaultSubgroup reports whether this is a community's default announcement group.
	DefaultSubgroup bool `json:"default_subgroup,omitempty"`
	// DefaultSubgroupID is the default subgroup ID when this is a community.
	DefaultSubgroupID string `json:"default_subgroup_id,omitempty"`
	// ParticipantCount is the total number of group participants.
	ParticipantCount int `json:"participant_count,omitempty"`
	// Participants holds participant entries when requested.
	Participants []GroupParticipant `json:"participants,omitempty"`
	// InviteLink is the active group invite URL, when included.
	InviteLink string `json:"invite_link,omitempty"`
	// PendingRequests holds pending join approval requests, when included.
	PendingRequests []GroupPendingRequest `json:"pending_requests,omitempty"`
	// NeedsRefresh advises refreshing group metadata when true.
	NeedsRefresh bool `json:"needs_refresh,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Group represents a WhatsApp group or community.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the group identifier (for example, "120363028782550019@g.us").
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the group subject.
- `NameSetAt` (`*time.Time`) — tag ``json:"name_set_at,omitempty"``: NameSetAt is when the group name was last changed.
- `NameSetBy` (`*Participant`) — tag ``json:"name_set_by,omitempty"``: NameSetBy identifies who last changed the group name.
- `IsAdmin` (`bool`) — tag ``json:"is_admin,omitempty"``: IsAdmin reports whether the inbox is a group administrator.
- `IsMember` (`bool`) — tag ``json:"is_member,omitempty"``: IsMember reports whether the inbox is currently a member.
- `CanSend` (`bool`) — tag ``json:"can_send,omitempty"``: CanSend reports whether the inbox is allowed to send messages in the group.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the group description.
- `DescriptionSetAt` (`*time.Time`) — tag ``json:"description_set_at,omitempty"``: DescriptionSetAt is when the group description was last changed.
- `DescriptionSetBy` (`*Participant`) — tag ``json:"description_set_by,omitempty"``: DescriptionSetBy identifies who last changed the group description.
- `Announce` (`bool`) — tag ``json:"announce,omitempty"``: Announce reports whether only admins can send messages.
- `Locked` (`bool`) — tag ``json:"locked,omitempty"``: Locked reports whether only admins can edit group info.
- `Community` (`bool`) — tag ``json:"community,omitempty"``: Community reports whether this group is a WhatsApp Community.
- `PictureURL` (`string`) — tag ``json:"picture_url,omitempty"``: PictureURL is the group profile picture URL.
- `PicturePreviewURL` (`string`) — tag ``json:"picture_preview_url,omitempty"``: PicturePreviewURL is the group preview picture URL.
- `Owner` (`*Participant`) — tag ``json:"owner,omitempty"``: Owner identifies the group creator/owner.
- `CreatedAt` (`*time.Time`) — tag ``json:"created_at,omitempty"``: CreatedAt is the group creation timestamp.
- `JoinApproval` (`bool`) — tag ``json:"join_approval,omitempty"``: JoinApproval reports whether admin approval is required to join.
- `MemberAddMode` (`string`) — tag ``json:"member_add_mode,omitempty"``: MemberAddMode controls who can add new participants.
- `EphemeralSeconds` (`int`) — tag ``json:"ephemeral_seconds,omitempty"``: EphemeralSeconds is the disappearing messages duration in seconds.
- `ParentCommunity` (`*CommunitySummary`) — tag ``json:"parent_community,omitempty"``: ParentCommunity identifies the parent community if this is a subgroup.
- `DefaultSubgroup` (`bool`) — tag ``json:"default_subgroup,omitempty"``: DefaultSubgroup reports whether this is a community's default announcement group.
- `DefaultSubgroupID` (`string`) — tag ``json:"default_subgroup_id,omitempty"``: DefaultSubgroupID is the default subgroup ID when this is a community.
- `ParticipantCount` (`int`) — tag ``json:"participant_count,omitempty"``: ParticipantCount is the total number of group participants.
- `Participants` (`[]GroupParticipant`) — tag ``json:"participants,omitempty"``: Participants holds participant entries when requested.
- `InviteLink` (`string`) — tag ``json:"invite_link,omitempty"``: InviteLink is the active group invite URL, when included.
- `PendingRequests` (`[]GroupPendingRequest`) — tag ``json:"pending_requests,omitempty"``: PendingRequests holds pending join approval requests, when included.
- `NeedsRefresh` (`bool`) — tag ``json:"needs_refresh,omitempty"``: NeedsRefresh advises refreshing group metadata when true.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (g Group) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Group] fields merged with unknown fields preserved in Extra.

```go
func (g *Group) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Group] fields and preserves unknown JSON keys in Extra.

#### `type GroupAcceptInviteParams` (struct)

```go
type GroupAcceptInviteParams struct {
	// Code is the group invitation code or full invite URL.
	Code string `json:"code"`
}
```

GroupAcceptInviteParams configures [GroupsService.AcceptInvite].

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the group invitation code or full invite URL.

#### `type GroupCreateParams` (struct)

```go
type GroupCreateParams struct {
	// Name is the group or community name.
	Name string `json:"name"`
	// Participants lists initial participant phone numbers or JIDs.
	Participants []string `json:"participants,omitempty"`
	// Community creates a WhatsApp Community when true.
	Community *bool `json:"community,omitempty"`
}
```

GroupCreateParams configures [GroupsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the group or community name.
- `Participants` (`[]string`) — tag ``json:"participants,omitempty"``: Participants lists initial participant phone numbers or JIDs.
- `Community` (`*bool`) — tag ``json:"community,omitempty"``: Community creates a WhatsApp Community when true.

#### `type GroupCreateResult` (struct)

```go
type GroupCreateResult struct {
	// Group is the newly created group.
	Group Group `json:"group"`
	// Failed lists participants that could not be added.
	Failed []GroupParticipantFailure `json:"failed,omitempty"`
}
```

GroupCreateResult represents the response of POST /groups.

**Campos:**

- `Group` (`Group`) — tag ``json:"group"``: Group is the newly created group.
- `Failed` (`[]GroupParticipantFailure`) — tag ``json:"failed,omitempty"``: Failed lists participants that could not be added.

#### `type GroupGetParams` (struct)

```go
type GroupGetParams struct {
	// Participants includes participants when true.
	Participants *bool
	// Include requests additional fields.
	Include string
	// Refresh refreshes metadata from WhatsApp when true.
	Refresh *bool
}
```

GroupGetParams configures [GroupsService.Get].

**Campos:**

- `Participants` (`*bool`): Participants includes participants when true.
- `Include` (`string`): Include requests additional fields.
- `Refresh` (`*bool`): Refresh refreshes metadata from WhatsApp when true.

#### `type GroupHistoryShareResult` (struct)

```go
type GroupHistoryShareResult struct {
	// Sent reports whether history was sent.
	Sent bool `json:"sent,omitempty"`
	// MessageCount is the number of historical messages shared.
	MessageCount int `json:"message_count,omitempty"`
	// Error describes why history sharing failed, when applicable.
	Error string `json:"error,omitempty"`
	// Message provides human-readable detail about the history share outcome.
	Message string `json:"message,omitempty"`
}
```

GroupHistoryShareResult describes the outcome of sharing recent group history
with newly added participants.

**Campos:**

- `Sent` (`bool`) — tag ``json:"sent,omitempty"``: Sent reports whether history was sent.
- `MessageCount` (`int`) — tag ``json:"message_count,omitempty"``: MessageCount is the number of historical messages shared.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error describes why history sharing failed, when applicable.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message provides human-readable detail about the history share outcome.

#### `type GroupIDParams` (struct)

```go
type GroupIDParams struct {
	// GroupID identifies the target group.
	GroupID string `json:"group_id"`
}
```

GroupIDParams carries a group_id in the JSON body.

**Campos:**

- `GroupID` (`string`) — tag ``json:"group_id"``: GroupID identifies the target group.

#### `type GroupInviteLink` (struct)

```go
type GroupInviteLink struct {
	// InviteLink is the new group invitation URL.
	InviteLink string `json:"invite_link,omitempty"`
}
```

GroupInviteLink represents the response of POST /groups/invite-link/reset.

**Campos:**

- `InviteLink` (`string`) — tag ``json:"invite_link,omitempty"``: InviteLink is the new group invitation URL.

#### `type GroupJoinedEventData` (struct)

```go
type GroupJoinedEventData struct {
	// Group is the joined group.
	Group Group `json:"group"`
	// Reason explains how the inbox joined the group.
	Reason string `json:"reason,omitempty"`
}
```

GroupJoinedEventData is the payload for [EventGroupJoined].

**Campos:**

- `Group` (`Group`) — tag ``json:"group"``: Group is the joined group.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason explains how the inbox joined the group.

#### `type GroupListParams` (struct)

```go
type GroupListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search filters groups by name.
	Search string
	// Participants includes participant lists when true.
	Participants *bool
	// Refresh refreshes group metadata from WhatsApp when true.
	Refresh *bool
}
```

GroupListParams configures [GroupsService.List] and [GroupsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Search` (`string`): Search filters groups by name.
- `Participants` (`*bool`): Participants includes participant lists when true.
- `Refresh` (`*bool`): Refresh refreshes group metadata from WhatsApp when true.

#### `type GroupParticipant` (struct)

```go
type GroupParticipant struct {
	// ID is the participant identifier.
	ID string `json:"id,omitempty"`
	// Phone is the participant phone number, when available.
	Phone string `json:"phone,omitempty"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Username is the participant @username, when available.
	Username string `json:"username,omitempty"`
	// Name is the participant name.
	Name string `json:"name,omitempty"`
	// DisplayName is the participant display name.
	DisplayName string `json:"display_name,omitempty"`
	// ContactName is the address-book contact name, when available.
	ContactName string `json:"contact_name,omitempty"`
	// PictureURL is the full profile picture URL.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the thumbnail profile picture URL.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// Role is "member", "admin", or "superadmin".
	Role string `json:"role,omitempty"`
}
```

GroupParticipant represents a member of a WhatsApp [Group].

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the participant identifier.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the participant phone number, when available.
- `LID` (`string`) — tag ``json:"lid,omitempty"``: LID is the WhatsApp linked identifier, when available.
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the participant @username, when available.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the participant name.
- `DisplayName` (`string`) — tag ``json:"display_name,omitempty"``: DisplayName is the participant display name.
- `ContactName` (`string`) — tag ``json:"contact_name,omitempty"``: ContactName is the address-book contact name, when available.
- `PictureURL` (`string`) — tag ``json:"picture_url,omitempty"``: PictureURL is the full profile picture URL.
- `PicturePreviewURL` (`string`) — tag ``json:"picture_preview_url,omitempty"``: PicturePreviewURL is the thumbnail profile picture URL.
- `Role` (`string`) — tag ``json:"role,omitempty"``: Role is "member", "admin", or "superadmin".

#### `type GroupParticipantAddRequest` (struct)

```go
type GroupParticipantAddRequest struct {
	// Code is the individual invitation code.
	Code string `json:"code,omitempty"`
	// ExpiresAt is the UTC timestamp when the invitation expires.
	ExpiresAt string `json:"expires_at,omitempty"`
}
```

GroupParticipantAddRequest holds an individual invite generated when a
participant's privacy settings prevent direct addition to a group.

**Campos:**

- `Code` (`string`) — tag ``json:"code,omitempty"``: Code is the individual invitation code.
- `ExpiresAt` (`string`) — tag ``json:"expires_at,omitempty"``: ExpiresAt is the UTC timestamp when the invitation expires.

#### `type GroupParticipantFailure` (struct)

```go
type GroupParticipantFailure struct {
	// Participant is the phone number or JID as requested.
	Participant string `json:"participant,omitempty"`
	// Error describes why adding the participant failed.
	Error string `json:"error,omitempty"`
}
```

GroupParticipantFailure describes a participant that failed to be added
during [GroupsService.Create].

**Campos:**

- `Participant` (`string`) — tag ``json:"participant,omitempty"``: Participant is the phone number or JID as requested.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error describes why adding the participant failed.

#### `type GroupParticipantResult` (struct)

```go
type GroupParticipantResult struct {
	// Participant is the participant as requested.
	Participant string `json:"participant,omitempty"`
	// OK reports whether the action succeeded for this participant.
	OK bool `json:"ok,omitempty"`
	// Error describes the failure reason when OK is false.
	Error string `json:"error,omitempty"`
	// AddRequest holds an individual invite when privacy blocked direct add.
	AddRequest *GroupParticipantAddRequest `json:"add_request,omitempty"`
}
```

GroupParticipantResult describes the outcome for one participant in
[GroupParticipantsResult].

**Campos:**

- `Participant` (`string`) — tag ``json:"participant,omitempty"``: Participant is the participant as requested.
- `OK` (`bool`) — tag ``json:"ok,omitempty"``: OK reports whether the action succeeded for this participant.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error describes the failure reason when OK is false.
- `AddRequest` (`*GroupParticipantAddRequest`) — tag ``json:"add_request,omitempty"``: AddRequest holds an individual invite when privacy blocked direct add.

#### `type GroupParticipantsEventData` (struct)

```go
type GroupParticipantsEventData struct {
	// Group is the group reference.
	Group *Group `json:"group,omitempty"`
	// Action is the participant action (for example, "add", "remove", "promote", "demote").
	Action string `json:"action,omitempty"`
	// Participants lists the affected participants.
	Participants []Participant `json:"participants,omitempty"`
	// By identifies who performed the action, when known.
	By *Participant `json:"by,omitempty"`
	// At is the UTC timestamp when the participant change occurred.
	At *time.Time `json:"at,omitempty"`
}
```

GroupParticipantsEventData is the payload for [EventGroupParticipants].

**Campos:**

- `Group` (`*Group`) — tag ``json:"group,omitempty"``: Group is the group reference.
- `Action` (`string`) — tag ``json:"action,omitempty"``: Action is the participant action (for example, "add", "remove", "promote", "demote").
- `Participants` (`[]Participant`) — tag ``json:"participants,omitempty"``: Participants lists the affected participants.
- `By` (`*Participant`) — tag ``json:"by,omitempty"``: By identifies who performed the action, when known.
- `At` (`*time.Time`) — tag ``json:"at,omitempty"``: At is the UTC timestamp when the participant change occurred.

#### `type GroupParticipantsParams` (struct)

```go
type GroupParticipantsParams struct {
	// GroupID identifies the target group (sent in the JSON body).
	GroupID string `json:"group_id"`
	// Action is "add", "remove", "promote", or "demote".
	Action string `json:"action"`
	// Participants lists the target participant numbers or JIDs.
	Participants []string `json:"participants"`
	// ShareHistory shares recent chat history when adding participants.
	ShareHistory *bool `json:"share_history,omitempty"`
}
```

GroupParticipantsParams configures [GroupsService.UpdateParticipants].

**Campos:**

- `GroupID` (`string`) — tag ``json:"group_id"``: GroupID identifies the target group (sent in the JSON body).
- `Action` (`string`) — tag ``json:"action"``: Action is "add", "remove", "promote", or "demote".
- `Participants` (`[]string`) — tag ``json:"participants"``: Participants lists the target participant numbers or JIDs.
- `ShareHistory` (`*bool`) — tag ``json:"share_history,omitempty"``: ShareHistory shares recent chat history when adding participants.

#### `type GroupParticipantsResult` (struct)

```go
type GroupParticipantsResult struct {
	// Results holds per-participant operation results.
	Results []GroupParticipantResult `json:"results,omitempty"`
	// Group holds updated group metadata, when returned.
	Group *Group `json:"group,omitempty"`
	// NeedsRefresh advises refreshing group metadata when true.
	NeedsRefresh bool `json:"needs_refresh,omitempty"`
	// History holds history sharing results, when applicable.
	History *GroupHistoryShareResult `json:"history,omitempty"`
}
```

GroupParticipantsResult represents the response of POST /groups/participants.

**Campos:**

- `Results` (`[]GroupParticipantResult`) — tag ``json:"results,omitempty"``: Results holds per-participant operation results.
- `Group` (`*Group`) — tag ``json:"group,omitempty"``: Group holds updated group metadata, when returned.
- `NeedsRefresh` (`bool`) — tag ``json:"needs_refresh,omitempty"``: NeedsRefresh advises refreshing group metadata when true.
- `History` (`*GroupHistoryShareResult`) — tag ``json:"history,omitempty"``: History holds history sharing results, when applicable.

#### `type GroupPendingRequest` (struct)

```go
type GroupPendingRequest struct {
	// ID is the requester identifier.
	ID string `json:"id,omitempty"`
	// Phone is the requester phone number, when available.
	Phone string `json:"phone,omitempty"`
	// LID is the requester WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// RequestedAt is the UTC timestamp when the join request was made.
	RequestedAt string `json:"requested_at,omitempty"`
}
```

GroupPendingRequest represents a pending join approval request on a [Group].

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the requester identifier.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the requester phone number, when available.
- `LID` (`string`) — tag ``json:"lid,omitempty"``: LID is the requester WhatsApp linked identifier, when available.
- `RequestedAt` (`string`) — tag ``json:"requested_at,omitempty"``: RequestedAt is the UTC timestamp when the join request was made.

#### `type GroupReceipt` (struct)

```go
type GroupReceipt struct {
	// Participant identifies the group member.
	Participant *Participant `json:"participant,omitempty"`
	// Status is "delivered", "read", or "played".
	Status string `json:"status,omitempty"`
	// At is the UTC timestamp of the receipt.
	At string `json:"at,omitempty"`
}
```

GroupReceipt represents one participant's delivery/read/played receipt for a
group message.

**Campos:**

- `Participant` (`*Participant`) — tag ``json:"participant,omitempty"``: Participant identifies the group member.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is "delivered", "read", or "played".
- `At` (`string`) — tag ``json:"at,omitempty"``: At is the UTC timestamp of the receipt.

#### `type GroupReceiptsEventData` (struct)

```go
type GroupReceiptsEventData struct {
	// Chat is the group chat reference.
	Chat *Chat `json:"chat,omitempty"`
	// Message is the message reference.
	Message *MessageRef `json:"message,omitempty"`
	// Receipts lists per-participant delivery/read records.
	Receipts []GroupReceipt `json:"receipts,omitempty"`
}
```

GroupReceiptsEventData is the payload for [EventGroupReceipts].

**Campos:**

- `Chat` (`*Chat`) — tag ``json:"chat,omitempty"``: Chat is the group chat reference.
- `Message` (`*MessageRef`) — tag ``json:"message,omitempty"``: Message is the message reference.
- `Receipts` (`[]GroupReceipt`) — tag ``json:"receipts,omitempty"``: Receipts lists per-participant delivery/read records.

#### `type GroupUpdateParams` (struct)

```go
type GroupUpdateParams struct {
	// GroupID identifies the group to update (sent in the JSON body).
	GroupID string `json:"group_id"`
	// Name updates the group name when non-nil.
	Name *string `json:"name,omitempty"`
	// Description updates the group description when non-nil.
	Description *string `json:"description,omitempty"`
	// Picture updates the group picture (URL, base64, or "remove") when non-nil.
	Picture *string `json:"picture,omitempty"`
	// Announce restricts sending messages to admins when non-nil.
	Announce *bool `json:"announce,omitempty"`
	// Locked restricts editing group info to admins when non-nil.
	Locked *bool `json:"locked,omitempty"`
	// JoinApproval requires admin approval to join when non-nil.
	JoinApproval *bool `json:"join_approval,omitempty"`
	// MemberAddMode controls who can add members when non-nil.
	MemberAddMode *string `json:"member_add_mode,omitempty"`
	// EphemeralSeconds configures disappearing messages duration when non-nil.
	EphemeralSeconds *int `json:"ephemeral_seconds,omitempty"`
}
```

GroupUpdateParams configures [GroupsService.Update] (PATCH /groups).

Orkesio enforces one_change_per_request on PATCH /groups: exactly ONE
mutable field (Name, Description, Picture, Announce, Locked, JoinApproval,
MemberAddMode, or EphemeralSeconds) may be set per call. Setting zero or
multiple fields is rejected locally with [ErrOneChangePerRequest].

**Campos:**

- `GroupID` (`string`) — tag ``json:"group_id"``: GroupID identifies the group to update (sent in the JSON body).
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the group name when non-nil.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the group description when non-nil.
- `Picture` (`*string`) — tag ``json:"picture,omitempty"``: Picture updates the group picture (URL, base64, or "remove") when non-nil.
- `Announce` (`*bool`) — tag ``json:"announce,omitempty"``: Announce restricts sending messages to admins when non-nil.
- `Locked` (`*bool`) — tag ``json:"locked,omitempty"``: Locked restricts editing group info to admins when non-nil.
- `JoinApproval` (`*bool`) — tag ``json:"join_approval,omitempty"``: JoinApproval requires admin approval to join when non-nil.
- `MemberAddMode` (`*string`) — tag ``json:"member_add_mode,omitempty"``: MemberAddMode controls who can add members when non-nil.
- `EphemeralSeconds` (`*int`) — tag ``json:"ephemeral_seconds,omitempty"``: EphemeralSeconds configures disappearing messages duration when non-nil.

#### `type GroupUpdatedEventData` (struct)

```go
type GroupUpdatedEventData struct {
	// Group is the updated group.
	Group Group `json:"group"`
	// Changes lists the changed fields, when provided.
	Changes []string `json:"changes,omitempty"`
}
```

GroupUpdatedEventData is the payload for [EventGroupUpdated].

**Campos:**

- `Group` (`Group`) — tag ``json:"group"``: Group is the updated group.
- `Changes` (`[]string`) — tag ``json:"changes,omitempty"``: Changes lists the changed fields, when provided.

#### `type GroupsService` (struct)

```go
type GroupsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

GroupsService manages WhatsApp groups and communities.

**Métodos:**

```go
func (s *GroupsService) AcceptInvite(ctx context.Context, code string) (Group, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `code string`
- **Retornos:** `Group`, `*Response`, `error`

AcceptInvite joins a group using an invitation code
(POST /group-invites/accept). This operation is never retried automatically.

```go
func (s *GroupsService) All(ctx context.Context, params GroupListParams) iter.Seq2[Group, error]
```

- **Parâmetros:** `ctx context.Context`, `params GroupListParams`
- **Retornos:** `iter.Seq2[Group, error]`

All returns an iterator over all groups matching params (GET /groups).

```go
func (s *GroupsService) Create(ctx context.Context, params GroupCreateParams) (GroupCreateResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params GroupCreateParams`
- **Retornos:** `GroupCreateResult`, `*Response`, `error`

Create creates a WhatsApp group or community (POST /groups).
Warning: notifies added real participants and is never retried automatically.

```go
func (s *GroupsService) Get(ctx context.Context, groupID string, params GroupGetParams) (Group, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `groupID string`, `params GroupGetParams`
- **Retornos:** `Group`, `*Response`, `error`

Get returns details for a single group (GET /groups/{group_id}).

```go
func (s *GroupsService) GetInvite(ctx context.Context, code string) (Group, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `code string`
- **Retornos:** `Group`, `*Response`, `error`

GetInvite previews group information from an invitation code
(GET /group-invites/{code}).

```go
func (s *GroupsService) Leave(ctx context.Context, groupID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `groupID string`
- **Retornos:** `*Response`, `error`

Leave leaves a WhatsApp group (POST /groups/leave).
Warning: removes the inbox from the group and is never retried automatically.

```go
func (s *GroupsService) List(ctx context.Context, params GroupListParams) (Page[Group], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params GroupListParams`
- **Retornos:** `Page[Group]`, `*Response`, `error`

List returns a cursor-paginated page of groups (GET /groups).

```go
func (s *GroupsService) ResetInviteLink(ctx context.Context, groupID string) (GroupInviteLink, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `groupID string`
- **Retornos:** `GroupInviteLink`, `*Response`, `error`

ResetInviteLink resets and returns a new invite link for a group
(POST /groups/invite-link/reset). This operation is never retried automatically.

```go
func (s *GroupsService) Update(ctx context.Context, params GroupUpdateParams) (Group, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params GroupUpdateParams`
- **Retornos:** `Group`, `*Response`, `error`

Update updates a single field of a WhatsApp group (PATCH /groups). The
group_id is sent in the JSON body. Setting zero or more than one mutable
field fails locally with [ErrOneChangePerRequest] before any HTTP call.
This operation is never retried automatically.

```go
func (s *GroupsService) UpdateParticipants(ctx context.Context, params GroupParticipantsParams) (GroupParticipantsResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params GroupParticipantsParams`
- **Retornos:** `GroupParticipantsResult`, `*Response`, `error`

UpdateParticipants adds, removes, promotes, or demotes group participants
(POST /groups/participants). Warning: affects real participants and is never
retried automatically.

```go
func (s *GroupsService) UpdateSubgroups(ctx context.Context, params CommunitySubgroupsParams) (CommunitySubgroupsResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params CommunitySubgroupsParams`
- **Retornos:** `CommunitySubgroupsResult`, `*Response`, `error`

UpdateSubgroups adds or removes subgroups of a WhatsApp Community
(POST /groups/subgroups). This operation is never retried automatically.

#### `type HistoryBatchEventData` (struct)

```go
type HistoryBatchEventData struct {
	// Messages holds the historical messages in this batch.
	Messages []Message `json:"messages,omitempty"`
	// Chats holds historical chats in this batch, when present.
	Chats []Chat `json:"chats,omitempty"`
	// Progress reports sync progress percentage, when present.
	Progress *int `json:"progress,omitempty"`
}
```

HistoryBatchEventData is the payload for [EventHistoryBatch].

**Campos:**

- `Messages` (`[]Message`) — tag ``json:"messages,omitempty"``: Messages holds the historical messages in this batch.
- `Chats` (`[]Chat`) — tag ``json:"chats,omitempty"``: Chats holds historical chats in this batch, when present.
- `Progress` (`*int`) — tag ``json:"progress,omitempty"``: Progress reports sync progress percentage, when present.

#### `type HistoryCompletedEventData` (struct)

```go
type HistoryCompletedEventData struct {
	// CompletedAt is the UTC timestamp when history sync finished.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// TotalMessages is the count of synced messages, when reported.
	TotalMessages *int `json:"total_messages,omitempty"`
}
```

HistoryCompletedEventData is the payload for [EventHistoryCompleted].

**Campos:**

- `CompletedAt` (`*time.Time`) — tag ``json:"completed_at,omitempty"``: CompletedAt is the UTC timestamp when history sync finished.
- `TotalMessages` (`*int`) — tag ``json:"total_messages,omitempty"``: TotalMessages is the count of synced messages, when reported.

#### `type HistorySyncEmittedCount` (struct)

```go
type HistorySyncEmittedCount struct {
	// Batches is the number of batches emitted.
	Batches int `json:"batches,omitempty"`
	// Items is the total number of items emitted across all batches.
	Items int `json:"items,omitempty"`
}
```

HistorySyncEmittedCount holds batch and item totals emitted per history event type.

**Campos:**

- `Batches` (`int`) — tag ``json:"batches,omitempty"``: Batches is the number of batches emitted.
- `Items` (`int`) — tag ``json:"items,omitempty"``: Items is the total number of items emitted across all batches.

#### `type HistorySyncEvent` (struct)

```go
type HistorySyncEvent struct {
	// At is the UTC timestamp of the event.
	At string `json:"at,omitempty"`
	// Stage identifies the synchronization stage.
	Stage string `json:"stage,omitempty"`
	// Status is the stage outcome status.
	Status string `json:"status,omitempty"`
	// Detail provides human-readable diagnostic detail.
	Detail string `json:"detail,omitempty"`
}
```

HistorySyncEvent represents one diagnostic event in [HistorySyncStatus].

**Campos:**

- `At` (`string`) — tag ``json:"at,omitempty"``: At is the UTC timestamp of the event.
- `Stage` (`string`) — tag ``json:"stage,omitempty"``: Stage identifies the synchronization stage.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the stage outcome status.
- `Detail` (`string`) — tag ``json:"detail,omitempty"``: Detail provides human-readable diagnostic detail.

#### `type HistorySyncReceived` (struct)

```go
type HistorySyncReceived struct {
	// Contacts is the count of received contacts.
	Contacts int `json:"contacts,omitempty"`
	// InlineContacts is the count of contacts extracted inline from messages.
	InlineContacts int `json:"inline_contacts,omitempty"`
	// Labels is the count of received labels.
	Labels int `json:"labels,omitempty"`
	// Notifications is the count of received sync notifications.
	Notifications int `json:"notifications,omitempty"`
	// Chunks maps history sync chunk types to received counts.
	Chunks map[string]int `json:"chunks,omitempty"`
	// ChunksOK is the count of successfully processed history chunks.
	ChunksOK int `json:"chunks_ok,omitempty"`
	// ChunksAborted is the count of aborted history chunks.
	ChunksAborted int `json:"chunks_aborted,omitempty"`
	// Conversations is the count of received conversations.
	Conversations int `json:"conversations,omitempty"`
	// Messages is the count of received historical messages.
	Messages int `json:"messages,omitempty"`
	// Pushnames is the count of received pushnames.
	Pushnames int `json:"pushnames,omitempty"`
	// Calls is the count of received call records.
	Calls int `json:"calls,omitempty"`
	// SkippedFiltered is the count of records skipped by filters.
	SkippedFiltered int `json:"skipped_filtered,omitempty"`
	// SkippedMalformed is the count of malformed records skipped.
	SkippedMalformed int `json:"skipped_malformed,omitempty"`
}
```

HistorySyncReceived holds counts of records received during initial history sync.

**Campos:**

- `Contacts` (`int`) — tag ``json:"contacts,omitempty"``: Contacts is the count of received contacts.
- `InlineContacts` (`int`) — tag ``json:"inline_contacts,omitempty"``: InlineContacts is the count of contacts extracted inline from messages.
- `Labels` (`int`) — tag ``json:"labels,omitempty"``: Labels is the count of received labels.
- `Notifications` (`int`) — tag ``json:"notifications,omitempty"``: Notifications is the count of received sync notifications.
- `Chunks` (`map[string]int`) — tag ``json:"chunks,omitempty"``: Chunks maps history sync chunk types to received counts.
- `ChunksOK` (`int`) — tag ``json:"chunks_ok,omitempty"``: ChunksOK is the count of successfully processed history chunks.
- `ChunksAborted` (`int`) — tag ``json:"chunks_aborted,omitempty"``: ChunksAborted is the count of aborted history chunks.
- `Conversations` (`int`) — tag ``json:"conversations,omitempty"``: Conversations is the count of received conversations.
- `Messages` (`int`) — tag ``json:"messages,omitempty"``: Messages is the count of received historical messages.
- `Pushnames` (`int`) — tag ``json:"pushnames,omitempty"``: Pushnames is the count of received pushnames.
- `Calls` (`int`) — tag ``json:"calls,omitempty"``: Calls is the count of received call records.
- `SkippedFiltered` (`int`) — tag ``json:"skipped_filtered,omitempty"``: SkippedFiltered is the count of records skipped by filters.
- `SkippedMalformed` (`int`) — tag ``json:"skipped_malformed,omitempty"``: SkippedMalformed is the count of malformed records skipped.

#### `type HistorySyncStatus` (struct)

```go
type HistorySyncStatus struct {
	// RequestID identifies the active sync request, if any.
	RequestID string `json:"request_id,omitempty"`
	// Progress reports sync completion percentage.
	Progress int `json:"progress,omitempty"`
	// ProcessingStopped reports whether sync processing stopped.
	ProcessingStopped bool `json:"processing_stopped,omitempty"`
	// ProcessingComplete reports whether sync processing finished.
	ProcessingComplete bool `json:"processing_complete,omitempty"`
	// PendingEmissions is the count of queued history batches.
	PendingEmissions int `json:"pending_emissions,omitempty"`
	// TotalBatches is the total number of history batches.
	TotalBatches int `json:"total_batches,omitempty"`
	// DeliveryStatus reports the overall history delivery state.
	DeliveryStatus string `json:"delivery_status,omitempty"`
	// PairedAt is the UTC timestamp when the inbox was paired, if known.
	PairedAt *string `json:"paired_at,omitempty"`
	// Diagnosis holds diagnostic messages about sync progress.
	Diagnosis []string `json:"diagnosis,omitempty"`
	// NoWebhookConfigured reports whether no webhook is configured for history events.
	NoWebhookConfigured bool `json:"no_webhook_configured,omitempty"`
	// SerializationFailures is the count of history serialization errors.
	SerializationFailures int `json:"serialization_failures,omitempty"`
	// Received holds counts of received history records.
	Received *HistorySyncReceived `json:"received,omitempty"`
	// Emitted holds counts of emitted history events keyed by event type.
	Emitted map[string]HistorySyncEmittedCount `json:"emitted,omitempty"`
	// Webhooks holds webhook delivery status summaries for history sync.
	Webhooks []HistorySyncWebhookSummary `json:"webhooks,omitempty"`
	// Events holds recent sync event entries.
	Events []HistorySyncEvent `json:"events,omitempty"`
}
```

HistorySyncStatus represents the response of GET /inbox/history-sync.

**Campos:**

- `RequestID` (`string`) — tag ``json:"request_id,omitempty"``: RequestID identifies the active sync request, if any.
- `Progress` (`int`) — tag ``json:"progress,omitempty"``: Progress reports sync completion percentage.
- `ProcessingStopped` (`bool`) — tag ``json:"processing_stopped,omitempty"``: ProcessingStopped reports whether sync processing stopped.
- `ProcessingComplete` (`bool`) — tag ``json:"processing_complete,omitempty"``: ProcessingComplete reports whether sync processing finished.
- `PendingEmissions` (`int`) — tag ``json:"pending_emissions,omitempty"``: PendingEmissions is the count of queued history batches.
- `TotalBatches` (`int`) — tag ``json:"total_batches,omitempty"``: TotalBatches is the total number of history batches.
- `DeliveryStatus` (`string`) — tag ``json:"delivery_status,omitempty"``: DeliveryStatus reports the overall history delivery state.
- `PairedAt` (`*string`) — tag ``json:"paired_at,omitempty"``: PairedAt is the UTC timestamp when the inbox was paired, if known.
- `Diagnosis` (`[]string`) — tag ``json:"diagnosis,omitempty"``: Diagnosis holds diagnostic messages about sync progress.
- `NoWebhookConfigured` (`bool`) — tag ``json:"no_webhook_configured,omitempty"``: NoWebhookConfigured reports whether no webhook is configured for history events.
- `SerializationFailures` (`int`) — tag ``json:"serialization_failures,omitempty"``: SerializationFailures is the count of history serialization errors.
- `Received` (`*HistorySyncReceived`) — tag ``json:"received,omitempty"``: Received holds counts of received history records.
- `Emitted` (`map[string]HistorySyncEmittedCount`) — tag ``json:"emitted,omitempty"``: Emitted holds counts of emitted history events keyed by event type.
- `Webhooks` (`[]HistorySyncWebhookSummary`) — tag ``json:"webhooks,omitempty"``: Webhooks holds webhook delivery status summaries for history sync.
- `Events` (`[]HistorySyncEvent`) — tag ``json:"events,omitempty"``: Events holds recent sync event entries.

#### `type HistorySyncWebhookEventStats` (struct)

```go
type HistorySyncWebhookEventStats struct {
	// Pending is the count of deliveries still pending.
	Pending int `json:"pending,omitempty"`
	// Delivered is the count of successful deliveries.
	Delivered int `json:"delivered,omitempty"`
	// Failed is the count of failed deliveries.
	Failed int `json:"failed,omitempty"`
	// NotSubscribed is the count of events not subscribed by the webhook.
	NotSubscribed int `json:"not_subscribed,omitempty"`
	// QueueDropped is the count of deliveries dropped from the queue.
	QueueDropped int `json:"queue_dropped,omitempty"`
	// Skipped is the count of skipped deliveries.
	Skipped int `json:"skipped,omitempty"`
}
```

HistorySyncWebhookEventStats holds per-event delivery counters for a webhook.

**Campos:**

- `Pending` (`int`) — tag ``json:"pending,omitempty"``: Pending is the count of deliveries still pending.
- `Delivered` (`int`) — tag ``json:"delivered,omitempty"``: Delivered is the count of successful deliveries.
- `Failed` (`int`) — tag ``json:"failed,omitempty"``: Failed is the count of failed deliveries.
- `NotSubscribed` (`int`) — tag ``json:"not_subscribed,omitempty"``: NotSubscribed is the count of events not subscribed by the webhook.
- `QueueDropped` (`int`) — tag ``json:"queue_dropped,omitempty"``: QueueDropped is the count of deliveries dropped from the queue.
- `Skipped` (`int`) — tag ``json:"skipped,omitempty"``: Skipped is the count of skipped deliveries.

#### `type HistorySyncWebhookSummary` (struct)

```go
type HistorySyncWebhookSummary struct {
	// URL is the webhook destination URL.
	URL string `json:"url,omitempty"`
	// Pending is the total count of pending deliveries.
	Pending int `json:"pending,omitempty"`
	// Delivered is the total count of successful deliveries.
	Delivered int `json:"delivered,omitempty"`
	// Failed is the total count of failed deliveries.
	Failed int `json:"failed,omitempty"`
	// NotSubscribed is the total count of unsubscribed events.
	NotSubscribed int `json:"not_subscribed,omitempty"`
	// QueueDropped is the total count of queue-dropped deliveries.
	QueueDropped int `json:"queue_dropped,omitempty"`
	// Skipped is the total count of skipped deliveries.
	Skipped int `json:"skipped,omitempty"`
	// ByEvent breaks down delivery counters by event type.
	ByEvent map[string]HistorySyncWebhookEventStats `json:"by_event,omitempty"`
	// LastStatusCode is the last HTTP status returned by the destination.
	LastStatusCode int `json:"last_status_code,omitempty"`
	// LastError is the most recent delivery error message.
	LastError string `json:"last_error,omitempty"`
}
```

HistorySyncWebhookSummary holds history sync delivery statistics for one webhook.

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the webhook destination URL.
- `Pending` (`int`) — tag ``json:"pending,omitempty"``: Pending is the total count of pending deliveries.
- `Delivered` (`int`) — tag ``json:"delivered,omitempty"``: Delivered is the total count of successful deliveries.
- `Failed` (`int`) — tag ``json:"failed,omitempty"``: Failed is the total count of failed deliveries.
- `NotSubscribed` (`int`) — tag ``json:"not_subscribed,omitempty"``: NotSubscribed is the total count of unsubscribed events.
- `QueueDropped` (`int`) — tag ``json:"queue_dropped,omitempty"``: QueueDropped is the total count of queue-dropped deliveries.
- `Skipped` (`int`) — tag ``json:"skipped,omitempty"``: Skipped is the total count of skipped deliveries.
- `ByEvent` (`map[string]HistorySyncWebhookEventStats`) — tag ``json:"by_event,omitempty"``: ByEvent breaks down delivery counters by event type.
- `LastStatusCode` (`int`) — tag ``json:"last_status_code,omitempty"``: LastStatusCode is the last HTTP status returned by the destination.
- `LastError` (`string`) — tag ``json:"last_error,omitempty"``: LastError is the most recent delivery error message.

#### `type Inbox` (struct)

```go
type Inbox struct {
	// ID is the opaque inbox identifier used in the "inboxid" header.
	ID string `json:"id"`
	// Name is the inbox display name.
	Name string `json:"name,omitempty"`
	// Token is the inbox main token (present on creation and admin listing).
	Token Secret `json:"token,omitzero"`
	// Status is the current connection state (for example, "connected", "connecting", "disconnected").
	Status string `json:"status,omitempty"`
	// Channel is the channel type (for example, "whatsapp_web").
	Channel string `json:"channel,omitempty"`
	// Phone is the connected phone number, when paired.
	Phone string `json:"phone,omitempty"`
	// AccountID is the WhatsApp account identifier, when paired.
	AccountID string `json:"account_id,omitempty"`
	// ProfileName is the WhatsApp profile display name.
	ProfileName string `json:"profile_name,omitempty"`
	// ProfilePictureURL is the WhatsApp profile picture URL.
	ProfilePictureURL string `json:"profile_picture_url,omitempty"`
	// IsBusiness reports whether the paired account is WhatsApp Business.
	IsBusiness bool `json:"is_business,omitempty"`
	// Platform reports the paired device platform.
	Platform string `json:"platform,omitempty"`
	// SystemName is the configured system/device label.
	SystemName string `json:"system_name,omitempty"`
	// AdminField01 is an optional administrator-managed custom field.
	AdminField01 string `json:"admin_field_01,omitempty"`
	// AdminField02 is an optional administrator-managed custom field.
	AdminField02 string `json:"admin_field_02,omitempty"`
	// LastDisconnectAt is the UTC timestamp of the last disconnect.
	LastDisconnectAt string `json:"last_disconnect_at,omitempty"`
	// LastDisconnectReason explains the last disconnect.
	LastDisconnectReason string `json:"last_disconnect_reason,omitempty"`
	// CreatedAt is the inbox creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt is the inbox last-update timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Presence is the configured inbox presence ("available" or "unavailable").
	Presence string `json:"presence,omitempty"`
	// Reason describes the current connection/disconnect reason.
	Reason string `json:"reason,omitempty"`
	// BannedUntil holds a temporary ban expiration timestamp, when present.
	BannedUntil string `json:"banned_until,omitempty"`
	// QRCode is the current QR code string when waiting for scan.
	QRCode string `json:"qr_code,omitempty"`
	// PairCode is the current pairing code when connecting by phone number.
	PairCode string `json:"pair_code,omitempty"`
	// HistoryRequestID identifies the latest initial history sync request.
	HistoryRequestID string `json:"history_request_id,omitempty"`
	// WebhookURL is the configured webhook URL when exposed by the server.
	WebhookURL string `json:"webhook_url,omitempty"`
	// VerifyToken is the webhook verification token when exposed by the server.
	VerifyToken Secret `json:"verify_token,omitzero"`
	// Resetting reports whether a connection reset is currently in progress.
	Resetting bool `json:"resetting,omitempty"`
	// Queue holds the embedded send queue delay settings, when returned.
	Queue *QueueSettings `json:"queue,omitempty"`
	// LeadFields holds custom CRM lead field definitions, when returned.
	LeadFields []LeadFieldDefinition `json:"lead_fields,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Inbox represents an Orkesio inbox (connected WhatsApp number).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the opaque inbox identifier used in the "inboxid" header.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the inbox display name.
- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token is the inbox main token (present on creation and admin listing).
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the current connection state (for example, "connected", "connecting", "disconnected").
- `Channel` (`string`) — tag ``json:"channel,omitempty"``: Channel is the channel type (for example, "whatsapp_web").
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the connected phone number, when paired.
- `AccountID` (`string`) — tag ``json:"account_id,omitempty"``: AccountID is the WhatsApp account identifier, when paired.
- `ProfileName` (`string`) — tag ``json:"profile_name,omitempty"``: ProfileName is the WhatsApp profile display name.
- `ProfilePictureURL` (`string`) — tag ``json:"profile_picture_url,omitempty"``: ProfilePictureURL is the WhatsApp profile picture URL.
- `IsBusiness` (`bool`) — tag ``json:"is_business,omitempty"``: IsBusiness reports whether the paired account is WhatsApp Business.
- `Platform` (`string`) — tag ``json:"platform,omitempty"``: Platform reports the paired device platform.
- `SystemName` (`string`) — tag ``json:"system_name,omitempty"``: SystemName is the configured system/device label.
- `AdminField01` (`string`) — tag ``json:"admin_field_01,omitempty"``: AdminField01 is an optional administrator-managed custom field.
- `AdminField02` (`string`) — tag ``json:"admin_field_02,omitempty"``: AdminField02 is an optional administrator-managed custom field.
- `LastDisconnectAt` (`string`) — tag ``json:"last_disconnect_at,omitempty"``: LastDisconnectAt is the UTC timestamp of the last disconnect.
- `LastDisconnectReason` (`string`) — tag ``json:"last_disconnect_reason,omitempty"``: LastDisconnectReason explains the last disconnect.
- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt is the inbox creation timestamp.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt is the inbox last-update timestamp.
- `Presence` (`string`) — tag ``json:"presence,omitempty"``: Presence is the configured inbox presence ("available" or "unavailable").
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason describes the current connection/disconnect reason.
- `BannedUntil` (`string`) — tag ``json:"banned_until,omitempty"``: BannedUntil holds a temporary ban expiration timestamp, when present.
- `QRCode` (`string`) — tag ``json:"qr_code,omitempty"``: QRCode is the current QR code string when waiting for scan.
- `PairCode` (`string`) — tag ``json:"pair_code,omitempty"``: PairCode is the current pairing code when connecting by phone number.
- `HistoryRequestID` (`string`) — tag ``json:"history_request_id,omitempty"``: HistoryRequestID identifies the latest initial history sync request.
- `WebhookURL` (`string`) — tag ``json:"webhook_url,omitempty"``: WebhookURL is the configured webhook URL when exposed by the server.
- `VerifyToken` (`Secret`) — tag ``json:"verify_token,omitzero"``: VerifyToken is the webhook verification token when exposed by the server.
- `Resetting` (`bool`) — tag ``json:"resetting,omitempty"``: Resetting reports whether a connection reset is currently in progress.
- `Queue` (`*QueueSettings`) — tag ``json:"queue,omitempty"``: Queue holds the embedded send queue delay settings, when returned.
- `LeadFields` (`[]LeadFieldDefinition`) — tag ``json:"lead_fields,omitempty"``: LeadFields holds custom CRM lead field definitions, when returned.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (i Inbox) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Inbox] fields merged with unknown fields preserved in Extra.

```go
func (i *Inbox) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Inbox] fields and preserves unknown JSON keys in Extra.

#### `type InboxAccess` (struct)

```go
type InboxAccess struct {
	// ID is the access identifier.
	ID string `json:"id"`
	// Name is the human-readable access name.
	Name string `json:"name,omitempty"`
	// Level is the hierarchical permission level.
	Level AccessLevel `json:"level,omitempty"`
	// Token is the raw secret token, returned only on creation and rotation.
	Token Secret `json:"token,omitzero"`
	// TokenLast4 holds the last four characters of the token.
	TokenLast4 string `json:"token_last4,omitempty"`
	// InboxID is the inbox where this access was created.
	InboxID string `json:"inbox_id,omitempty"`
	// LastUsedAt is the UTC timestamp when this access token was last used.
	LastUsedAt string `json:"last_used_at,omitempty"`
	// CreatedAt is the access creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// Principal reports whether this entry represents the inbox main token.
	Principal bool `json:"principal,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

InboxAccess represents a scoped access token (preview).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the access identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the human-readable access name.
- `Level` (`AccessLevel`) — tag ``json:"level,omitempty"``: Level is the hierarchical permission level.
- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token is the raw secret token, returned only on creation and rotation.
- `TokenLast4` (`string`) — tag ``json:"token_last4,omitempty"``: TokenLast4 holds the last four characters of the token.
- `InboxID` (`string`) — tag ``json:"inbox_id,omitempty"``: InboxID is the inbox where this access was created.
- `LastUsedAt` (`string`) — tag ``json:"last_used_at,omitempty"``: LastUsedAt is the UTC timestamp when this access token was last used.
- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt is the access creation timestamp.
- `Principal` (`bool`) — tag ``json:"principal,omitempty"``: Principal reports whether this entry represents the inbox main token.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (i InboxAccess) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [InboxAccess] fields merged with unknown fields preserved in Extra.

```go
func (i *InboxAccess) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [InboxAccess] fields and preserves unknown JSON keys in Extra.

#### `type InboxAdminFieldsParams` (struct)

```go
type InboxAdminFieldsParams struct {
	// InboxID identifies the inbox to update (sent in the JSON body).
	InboxID string `json:"inbox_id"`
	// AdminField01 updates the first administrator metadata field when non-nil.
	AdminField01 *string `json:"admin_field_01,omitempty"`
	// AdminField02 updates the second administrator metadata field when non-nil.
	AdminField02 *string `json:"admin_field_02,omitempty"`
}
```

InboxAdminFieldsParams configures [InboxesService.UpdateAdminFields].

**Campos:**

- `InboxID` (`string`) — tag ``json:"inbox_id"``: InboxID identifies the inbox to update (sent in the JSON body).
- `AdminField01` (`*string`) — tag ``json:"admin_field_01,omitempty"``: AdminField01 updates the first administrator metadata field when non-nil.
- `AdminField02` (`*string`) — tag ``json:"admin_field_02,omitempty"``: AdminField02 updates the second administrator metadata field when non-nil.

#### `type InboxConnectParams` (struct)

```go
type InboxConnectParams struct {
	// Phone requests a pairing code for this phone number instead of a QR code.
	Phone string `json:"phone,omitempty"`
	// Browser customizes the WhatsApp Web browser label.
	Browser string `json:"browser,omitempty"`
	// SystemName customizes the linked device name.
	SystemName string `json:"system_name,omitempty"`
	// Proxy selects an optional residential proxy region for this connection.
	Proxy *ProxyRegionParams `json:"proxy,omitempty"`
	// HistoryDays limits initial history sync days when supported.
	HistoryDays *int `json:"history_days,omitempty"`
}
```

InboxConnectParams configures [InboxService.Connect].

**Campos:**

- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone requests a pairing code for this phone number instead of a QR code.
- `Browser` (`string`) — tag ``json:"browser,omitempty"``: Browser customizes the WhatsApp Web browser label.
- `SystemName` (`string`) — tag ``json:"system_name,omitempty"``: SystemName customizes the linked device name.
- `Proxy` (`*ProxyRegionParams`) — tag ``json:"proxy,omitempty"``: Proxy selects an optional residential proxy region for this connection.
- `HistoryDays` (`*int`) — tag ``json:"history_days,omitempty"``: HistoryDays limits initial history sync days when supported.

#### `type InboxCreateParams` (struct)

```go
type InboxCreateParams struct {
	// Name is the display name for the new inbox.
	Name string `json:"name"`
	// SystemName is an optional system/device identifier.
	SystemName string `json:"system_name,omitempty"`
	// AdminField01 is an optional administrator-managed metadata field.
	AdminField01 string `json:"admin_field_01,omitempty"`
	// AdminField02 is an optional administrator-managed metadata field.
	AdminField02 string `json:"admin_field_02,omitempty"`
	// Proxy selects an optional residential proxy region for the new inbox.
	Proxy *ProxyRegionParams `json:"proxy,omitempty"`
}
```

InboxCreateParams configures [InboxesService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the display name for the new inbox.
- `SystemName` (`string`) — tag ``json:"system_name,omitempty"``: SystemName is an optional system/device identifier.
- `AdminField01` (`string`) — tag ``json:"admin_field_01,omitempty"``: AdminField01 is an optional administrator-managed metadata field.
- `AdminField02` (`string`) — tag ``json:"admin_field_02,omitempty"``: AdminField02 is an optional administrator-managed metadata field.
- `Proxy` (`*ProxyRegionParams`) — tag ``json:"proxy,omitempty"``: Proxy selects an optional residential proxy region for the new inbox.

#### `type InboxDeleteResult` (struct)

```go
type InboxDeleteResult struct {
	// Status is the deletion confirmation status.
	Status string `json:"status,omitempty"`
}
```

InboxDeleteResult represents the response of DELETE /inbox.

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the deletion confirmation status.

#### `type InboxDevices` (struct)

```go
type InboxDevices struct {
	// AccountID is the WhatsApp account identifier.
	AccountID string `json:"account_id,omitempty"`
	// SelfDevice is the numeric device identifier of the current session.
	SelfDevice int `json:"self_device,omitempty"`
	// Devices lists all linked devices on the account.
	Devices []LinkedDevice `json:"devices,omitempty"`
}
```

InboxDevices represents the response of GET /inbox/devices.

**Campos:**

- `AccountID` (`string`) — tag ``json:"account_id,omitempty"``: AccountID is the WhatsApp account identifier.
- `SelfDevice` (`int`) — tag ``json:"self_device,omitempty"``: SelfDevice is the numeric device identifier of the current session.
- `Devices` (`[]LinkedDevice`) — tag ``json:"devices,omitempty"``: Devices lists all linked devices on the account.

#### `type InboxGroup` (struct)

```go
type InboxGroup struct {
	// ID is the inbox group identifier.
	ID string `json:"id,omitempty"`
	// Members lists the linked accounts/inboxes in the group.
	Members []InboxGroupMember `json:"members,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

InboxGroup represents a group of inboxes sharing CRM data (preview).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the inbox group identifier.
- `Members` (`[]InboxGroupMember`) — tag ``json:"members,omitempty"``: Members lists the linked accounts/inboxes in the group.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (i InboxGroup) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [InboxGroup] fields merged with unknown fields preserved in Extra.

```go
func (i *InboxGroup) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [InboxGroup] fields and preserves unknown JSON keys in Extra.

#### `type InboxGroupEventData` (struct)

```go
type InboxGroupEventData struct {
	// Action is the group membership change.
	Action string `json:"action,omitempty"`
	// Group is the updated inbox group state.
	Group *InboxGroup `json:"group,omitempty"`
}
```

InboxGroupEventData is the payload for [EventInboxGroup].

**Campos:**

- `Action` (`string`) — tag ``json:"action,omitempty"``: Action is the group membership change.
- `Group` (`*InboxGroup`) — tag ``json:"group,omitempty"``: Group is the updated inbox group state.

#### `type InboxGroupJoinParams` (struct)

```go
type InboxGroupJoinParams struct {
	// Token is the main token of the other inbox to link into the group.
	Token Secret `json:"token,omitzero"`
}
```

InboxGroupJoinParams configures [InboxService.JoinGroup].

**Campos:**

- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token is the main token of the other inbox to link into the group.

#### `type InboxGroupMember` (struct)

```go
type InboxGroupMember struct {
	// Account is the WhatsApp account identifier.
	Account string `json:"account,omitempty"`
	// InboxID is the member inbox identifier, or empty when no inbox holds the account.
	InboxID string `json:"inbox_id,omitempty"`
	// Channel is the member inbox channel (for example, "whatsapp_web").
	Channel string `json:"channel,omitempty"`
	// JoinedAt is the UTC timestamp when the account joined the group.
	JoinedAt string `json:"joined_at,omitempty"`
	// Name is the member inbox name.
	Name string `json:"name,omitempty"`
	// Phone is the member phone number.
	Phone string `json:"phone,omitempty"`
}
```

InboxGroupMember represents one member of an [InboxGroup] (preview).

**Campos:**

- `Account` (`string`) — tag ``json:"account,omitempty"``: Account is the WhatsApp account identifier.
- `InboxID` (`string`) — tag ``json:"inbox_id,omitempty"``: InboxID is the member inbox identifier, or empty when no inbox holds the account.
- `Channel` (`string`) — tag ``json:"channel,omitempty"``: Channel is the member inbox channel (for example, "whatsapp_web").
- `JoinedAt` (`string`) — tag ``json:"joined_at,omitempty"``: JoinedAt is the UTC timestamp when the account joined the group.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the member inbox name.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the member phone number.

#### `type InboxPrivacy` (struct)

```go
type InboxPrivacy struct {
	// GroupAdd controls who can add the account to groups.
	GroupAdd string `json:"group_add,omitempty"`
	// LastSeen controls who can see last-seen timestamps.
	LastSeen string `json:"last_seen,omitempty"`
	// Status controls who can see status updates.
	Status string `json:"status,omitempty"`
	// ProfilePicture controls who can see the profile picture.
	ProfilePicture string `json:"profile_picture,omitempty"`
	// ReadReceipts controls read receipts ("all" or "none").
	ReadReceipts string `json:"read_receipts,omitempty"`
	// Online controls online visibility ("all" or "match_last_seen").
	Online string `json:"online,omitempty"`
	// CallAdd controls who can call the account.
	CallAdd string `json:"call_add,omitempty"`
	// DefaultEphemeralSeconds sets default disappearing messages duration.
	DefaultEphemeralSeconds *int `json:"default_ephemeral_seconds,omitempty"`
	// LinkPreviews controls whether link previews are enabled.
	LinkPreviews string `json:"link_previews,omitempty"`
	// Messages controls who can message the account.
	Messages string `json:"messages,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

InboxPrivacy represents WhatsApp account privacy settings
(GET/PATCH /inbox/privacy).

**Campos:**

- `GroupAdd` (`string`) — tag ``json:"group_add,omitempty"``: GroupAdd controls who can add the account to groups.
- `LastSeen` (`string`) — tag ``json:"last_seen,omitempty"``: LastSeen controls who can see last-seen timestamps.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status controls who can see status updates.
- `ProfilePicture` (`string`) — tag ``json:"profile_picture,omitempty"``: ProfilePicture controls who can see the profile picture.
- `ReadReceipts` (`string`) — tag ``json:"read_receipts,omitempty"``: ReadReceipts controls read receipts ("all" or "none").
- `Online` (`string`) — tag ``json:"online,omitempty"``: Online controls online visibility ("all" or "match_last_seen").
- `CallAdd` (`string`) — tag ``json:"call_add,omitempty"``: CallAdd controls who can call the account.
- `DefaultEphemeralSeconds` (`*int`) — tag ``json:"default_ephemeral_seconds,omitempty"``: DefaultEphemeralSeconds sets default disappearing messages duration.
- `LinkPreviews` (`string`) — tag ``json:"link_previews,omitempty"``: LinkPreviews controls whether link previews are enabled.
- `Messages` (`string`) — tag ``json:"messages,omitempty"``: Messages controls who can message the account.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (i InboxPrivacy) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [InboxPrivacy] fields merged with unknown fields preserved in Extra.

```go
func (i *InboxPrivacy) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [InboxPrivacy] fields and preserves unknown JSON keys in Extra.

#### `type InboxPrivacyUpdateParams` (struct)

```go
type InboxPrivacyUpdateParams struct {
	// GroupAdd updates who can add the account to groups when non-nil.
	GroupAdd *string `json:"group_add,omitempty"`
	// LastSeen updates last-seen visibility when non-nil.
	LastSeen *string `json:"last_seen,omitempty"`
	// Status updates status visibility when non-nil.
	Status *string `json:"status,omitempty"`
	// ProfilePicture updates profile picture visibility when non-nil.
	ProfilePicture *string `json:"profile_picture,omitempty"`
	// ReadReceipts updates read receipt visibility when non-nil.
	ReadReceipts *string `json:"read_receipts,omitempty"`
	// Online updates online visibility when non-nil.
	Online *string `json:"online,omitempty"`
	// CallAdd updates call privacy when non-nil.
	CallAdd *string `json:"call_add,omitempty"`
	// DefaultEphemeralSeconds updates default disappearing message timer when non-nil.
	DefaultEphemeralSeconds *int `json:"default_ephemeral_seconds,omitempty"`
	// LinkPreviews updates link preview privacy when non-nil.
	LinkPreviews *string `json:"link_previews,omitempty"`
	// Messages updates message privacy when non-nil.
	Messages *string `json:"messages,omitempty"`
}
```

InboxPrivacyUpdateParams configures [AccountService.UpdatePrivacy].

**Campos:**

- `GroupAdd` (`*string`) — tag ``json:"group_add,omitempty"``: GroupAdd updates who can add the account to groups when non-nil.
- `LastSeen` (`*string`) — tag ``json:"last_seen,omitempty"``: LastSeen updates last-seen visibility when non-nil.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status updates status visibility when non-nil.
- `ProfilePicture` (`*string`) — tag ``json:"profile_picture,omitempty"``: ProfilePicture updates profile picture visibility when non-nil.
- `ReadReceipts` (`*string`) — tag ``json:"read_receipts,omitempty"``: ReadReceipts updates read receipt visibility when non-nil.
- `Online` (`*string`) — tag ``json:"online,omitempty"``: Online updates online visibility when non-nil.
- `CallAdd` (`*string`) — tag ``json:"call_add,omitempty"``: CallAdd updates call privacy when non-nil.
- `DefaultEphemeralSeconds` (`*int`) — tag ``json:"default_ephemeral_seconds,omitempty"``: DefaultEphemeralSeconds updates default disappearing message timer when non-nil.
- `LinkPreviews` (`*string`) — tag ``json:"link_previews,omitempty"``: LinkPreviews updates link preview privacy when non-nil.
- `Messages` (`*string`) — tag ``json:"messages,omitempty"``: Messages updates message privacy when non-nil.

#### `type InboxProfileUpdateParams` (struct)

```go
type InboxProfileUpdateParams struct {
	// Name updates the WhatsApp display name when non-nil.
	Name *string `json:"name,omitempty"`
	// Picture updates or removes the profile picture when non-nil (omitted when nil).
	Picture *ProfilePicture `json:"picture,omitempty"`
	// About updates the profile status/about text when non-nil.
	About *string `json:"about,omitempty"`
	// Username updates the WhatsApp @username when non-nil.
	Username *string `json:"username,omitempty"`
	// UsernameKey sets the username confirmation key when non-nil.
	UsernameKey *string `json:"username_key,omitempty"`
}
```

InboxProfileUpdateParams configures [ProfileService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the WhatsApp display name when non-nil.
- `Picture` (`*ProfilePicture`) — tag ``json:"picture,omitempty"``: Picture updates or removes the profile picture when non-nil (omitted when nil).
- `About` (`*string`) — tag ``json:"about,omitempty"``: About updates the profile status/about text when non-nil.
- `Username` (`*string`) — tag ``json:"username,omitempty"``: Username updates the WhatsApp @username when non-nil.
- `UsernameKey` (`*string`) — tag ``json:"username_key,omitempty"``: UsernameKey sets the username confirmation key when non-nil.

#### `type InboxResetResult` (struct)

```go
type InboxResetResult struct {
	// Status is the reset confirmation status.
	Status string `json:"status,omitempty"`
	// RetryAfterSeconds advises how many seconds to wait before reconnecting.
	RetryAfterSeconds int `json:"retry_after_seconds,omitempty"`
}
```

InboxResetResult represents the response of POST /inbox/reset.

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the reset confirmation status.
- `RetryAfterSeconds` (`int`) — tag ``json:"retry_after_seconds,omitempty"``: RetryAfterSeconds advises how many seconds to wait before reconnecting.

#### `type InboxService` (struct)

```go
type InboxService struct {
	// client is the parent HTTP client.
	client *Client
}
```

InboxService provides inbox status, connection, lifecycle, and inbox-group
operations.

**Métodos:**

```go
func (s *InboxService) Connect(ctx context.Context, params InboxConnectParams) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params InboxConnectParams`
- **Retornos:** `Inbox`, `*Response`, `error`

Connect starts pairing the inbox with WhatsApp Web via QR code or pairing
code (POST /inbox/connect). This operation is never retried automatically.

```go
func (s *InboxService) Delete(ctx context.Context) (InboxDeleteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `InboxDeleteResult`, `*Response`, `error`

Delete permanently deletes the target inbox (DELETE /inbox).
Warning: this permanently removes inbox data and is never retried automatically.

```go
func (s *InboxService) Disconnect(ctx context.Context) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Inbox`, `*Response`, `error`

Disconnect logs the inbox out of WhatsApp Web (POST /inbox/disconnect).
This operation is never retried automatically.

```go
func (s *InboxService) Group(ctx context.Context) (InboxGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `InboxGroup`, `*Response`, `error`

Group returns the inbox group for the current token (GET /inbox/group).

Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
and its contract may change. Requires token only (inboxid is not required).

```go
func (s *InboxService) JoinGroup(ctx context.Context, params InboxGroupJoinParams) (InboxGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params InboxGroupJoinParams`
- **Retornos:** `InboxGroup`, `*Response`, `error`

JoinGroup links the current inbox with another inbox into a shared CRM group
(POST /inbox/group).

Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
and its contract may change. This operation is never retried automatically.

```go
func (s *InboxService) LeaveGroup(ctx context.Context) (InboxGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `InboxGroup`, `*Response`, `error`

LeaveGroup removes the current inbox from its inbox group (DELETE /inbox/group).

Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
and its contract may change. This operation is never retried automatically.

```go
func (s *InboxService) RemoveGroupMember(ctx context.Context, account string) (InboxGroup, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `account string`
- **Retornos:** `InboxGroup`, `*Response`, `error`

RemoveGroupMember removes an account from the inbox group
(DELETE /inbox/group/members/{account}).

Preview: this endpoint is marked as preview (unstable) in Orkesio API 3.1.8
and its contract may change. Warning: removes group membership and is never
retried automatically.

```go
func (s *InboxService) Reset(ctx context.Context) (InboxResetResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `InboxResetResult`, `*Response`, `error`

Reset restarts the inbox WhatsApp connection (POST /inbox/reset).
This operation is never retried automatically.

```go
func (s *InboxService) Status(ctx context.Context) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Inbox`, `*Response`, `error`

Status returns the current inbox state, QR code, and pairing code
(GET /inbox/status).

```go
func (s *InboxService) Update(ctx context.Context, params InboxUpdateParams) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params InboxUpdateParams`
- **Retornos:** `Inbox`, `*Response`, `error`

Update updates the inbox name and/or presence (PATCH /inbox).
This operation is never retried automatically.

#### `type InboxStatusEventData` (struct)

```go
type InboxStatusEventData struct {
	// Status is the connection state (for example, "connecting", "connected", "disconnected").
	Status string `json:"status"`
	// QRCode holds the QR code payload when waiting for scan.
	QRCode string `json:"qr_code,omitempty"`
	// PairCode holds the pairing code when connecting by phone number.
	PairCode string `json:"pair_code,omitempty"`
	// Reason explains a disconnect or logout.
	Reason string `json:"reason,omitempty"`
	// BannedUntil indicates a temporary ban end time, when reported.
	BannedUntil *time.Time `json:"banned_until,omitempty"`
}
```

InboxStatusEventData is the payload for [EventInboxStatus].

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the connection state (for example, "connecting", "connected", "disconnected").
- `QRCode` (`string`) — tag ``json:"qr_code,omitempty"``: QRCode holds the QR code payload when waiting for scan.
- `PairCode` (`string`) — tag ``json:"pair_code,omitempty"``: PairCode holds the pairing code when connecting by phone number.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason explains a disconnect or logout.
- `BannedUntil` (`*time.Time`) — tag ``json:"banned_until,omitempty"``: BannedUntil indicates a temporary ban end time, when reported.

#### `type InboxTokenRotateImpacts` (struct)

```go
type InboxTokenRotateImpacts struct {
	// ChatwootReconfigureRequested reports whether Chatwoot must be reconfigured.
	ChatwootReconfigureRequested bool `json:"chatwoot_reconfigure_requested,omitempty"`
	// ProxyRelayReconnectRequired reports whether a phone proxy relay must reconnect.
	ProxyRelayReconnectRequired bool `json:"proxy_relay_reconnect_required,omitempty"`
	// LongLivedClientsClosed reports whether active SSE or long-lived clients were closed.
	LongLivedClientsClosed bool `json:"long_lived_clients_closed,omitempty"`
}
```

InboxTokenRotateImpacts describes side effects triggered by rotating an
inbox main token.

**Campos:**

- `ChatwootReconfigureRequested` (`bool`) — tag ``json:"chatwoot_reconfigure_requested,omitempty"``: ChatwootReconfigureRequested reports whether Chatwoot must be reconfigured.
- `ProxyRelayReconnectRequired` (`bool`) — tag ``json:"proxy_relay_reconnect_required,omitempty"``: ProxyRelayReconnectRequired reports whether a phone proxy relay must reconnect.
- `LongLivedClientsClosed` (`bool`) — tag ``json:"long_lived_clients_closed,omitempty"``: LongLivedClientsClosed reports whether active SSE or long-lived clients were closed.

#### `type InboxTokenRotateParams` (struct)

```go
type InboxTokenRotateParams struct {
	// InboxID identifies the inbox whose main token will be rotated.
	InboxID string `json:"inbox_id"`
	// ConfirmImpacts confirms rotation when active integrations will be affected.
	ConfirmImpacts *bool `json:"confirm_impacts,omitempty"`
}
```

InboxTokenRotateParams configures [InboxesService.RotateToken].

**Campos:**

- `InboxID` (`string`) — tag ``json:"inbox_id"``: InboxID identifies the inbox whose main token will be rotated.
- `ConfirmImpacts` (`*bool`) — tag ``json:"confirm_impacts,omitempty"``: ConfirmImpacts confirms rotation when active integrations will be affected.

#### `type InboxTokenRotation` (struct)

```go
type InboxTokenRotation struct {
	// Token is the newly issued inbox main token.
	Token Secret `json:"token,omitzero"`
	// RotatedAt is the rotation timestamp string.
	RotatedAt string `json:"rotated_at,omitempty"`
	// Impacts describes integrations affected by the rotation.
	Impacts *InboxTokenRotateImpacts `json:"impacts,omitempty"`
	// Warnings lists non-blocking warnings from the server.
	Warnings []string `json:"warnings,omitempty"`
}
```

InboxTokenRotation represents the response of POST /inbox/token/rotate.

**Campos:**

- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token is the newly issued inbox main token.
- `RotatedAt` (`string`) — tag ``json:"rotated_at,omitempty"``: RotatedAt is the rotation timestamp string.
- `Impacts` (`*InboxTokenRotateImpacts`) — tag ``json:"impacts,omitempty"``: Impacts describes integrations affected by the rotation.
- `Warnings` (`[]string`) — tag ``json:"warnings,omitempty"``: Warnings lists non-blocking warnings from the server.

#### `type InboxUpdateParams` (struct)

```go
type InboxUpdateParams struct {
	// Name updates the inbox display name when non-nil.
	Name *string `json:"name,omitempty"`
	// Presence updates the inbox presence ("available" or "unavailable") when non-nil.
	Presence *string `json:"presence,omitempty"`
}
```

InboxUpdateParams configures [InboxService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the inbox display name when non-nil.
- `Presence` (`*string`) — tag ``json:"presence,omitempty"``: Presence updates the inbox presence ("available" or "unavailable") when non-nil.

#### `type InboxesService` (struct)

```go
type InboxesService struct {
	// client is the parent HTTP client.
	client *Client
}
```

InboxesService provides server-level inbox administration operations. All
methods require admintoken and never send token or inboxid headers.

**Métodos:**

```go
func (s *InboxesService) Create(ctx context.Context, params InboxCreateParams) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params InboxCreateParams`
- **Retornos:** `Inbox`, `*Response`, `error`

Create provisions a new inbox on the server (POST /inbox/create).
Requires admintoken. This operation is never retried automatically.

```go
func (s *InboxesService) List(ctx context.Context) ([]Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Inbox`, `*Response`, `error`

List returns all inboxes on the server (GET /inbox/all). Requires admintoken.

```go
func (s *InboxesService) RotateToken(ctx context.Context, params InboxTokenRotateParams) (InboxTokenRotation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params InboxTokenRotateParams`
- **Retornos:** `InboxTokenRotation`, `*Response`, `error`

RotateToken rotates the main token of an inbox (POST /inbox/token/rotate).
The previous token is invalidated immediately. Requires admintoken. This
operation is never retried automatically.

```go
func (s *InboxesService) UpdateAdminFields(ctx context.Context, params InboxAdminFieldsParams) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params InboxAdminFieldsParams`
- **Retornos:** `Inbox`, `*Response`, `error`

UpdateAdminFields updates administrator metadata fields on an inbox
(PATCH /inbox/admin-fields). The inbox_id is sent in the JSON body.
Requires admintoken. This operation is never retried automatically.

#### `type Label` (struct)

```go
type Label struct {
	// ID is the label identifier.
	ID string `json:"id"`
	// Name is the label display name.
	Name string `json:"name"`
	// Color is the WhatsApp color index.
	Color int `json:"color,omitempty"`
	// ColorHex is the hex color code.
	ColorHex string `json:"color_hex,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Label represents a WhatsApp Business label.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the label identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the label display name.
- `Color` (`int`) — tag ``json:"color,omitempty"``: Color is the WhatsApp color index.
- `ColorHex` (`string`) — tag ``json:"color_hex,omitempty"``: ColorHex is the hex color code.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (l Label) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Label] fields merged with unknown fields preserved in Extra.

```go
func (l *Label) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Label] fields and preserves unknown JSON keys in Extra.

#### `type LabelCreateParams` (struct)

```go
type LabelCreateParams struct {
	// Name is the label name.
	Name string `json:"name"`
	// Color is the WhatsApp label color index.
	Color *int `json:"color,omitempty"`
}
```

LabelCreateParams configures [LabelsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the label name.
- `Color` (`*int`) — tag ``json:"color,omitempty"``: Color is the WhatsApp label color index.

#### `type LabelSyncParams` (struct)

```go
type LabelSyncParams struct {
	// Full triggers a full resync when true.
	Full *bool `json:"full,omitempty"`
}
```

LabelSyncParams configures [LabelsService.Sync].

**Campos:**

- `Full` (`*bool`) — tag ``json:"full,omitempty"``: Full triggers a full resync when true.

#### `type LabelSyncResult` (struct)

```go
type LabelSyncResult struct {
	// Status is the sync confirmation status.
	Status string `json:"status,omitempty"`
	// Full reports whether a full sync was triggered.
	Full bool `json:"full,omitempty"`
}
```

LabelSyncResult represents the response of POST /labels/sync.

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the sync confirmation status.
- `Full` (`bool`) — tag ``json:"full,omitempty"``: Full reports whether a full sync was triggered.

#### `type LabelUpdateParams` (struct)

```go
type LabelUpdateParams struct {
	// LabelID identifies the label to edit (sent in the JSON body).
	LabelID string `json:"label_id"`
	// Name updates the label name.
	Name string `json:"name,omitempty"`
	// Color updates the color index when non-nil.
	Color *int `json:"color,omitempty"`
}
```

LabelUpdateParams configures [LabelsService.Update] (PUT /labels).

**Campos:**

- `LabelID` (`string`) — tag ``json:"label_id"``: LabelID identifies the label to edit (sent in the JSON body).
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name updates the label name.
- `Color` (`*int`) — tag ``json:"color,omitempty"``: Color updates the color index when non-nil.

#### `type LabelUpdatedEventData` (struct)

```go
type LabelUpdatedEventData struct {
	// Action is the label mutation ("created", "updated", "deleted").
	Action string `json:"action"`
	// ID is the label identifier.
	ID string `json:"id"`
	// Name is the label name, omitted on delete.
	Name string `json:"name,omitempty"`
	// Color is the WhatsApp Business palette color index, omitted on delete.
	Color *int `json:"color,omitempty"`
}
```

LabelUpdatedEventData is the payload for [EventLabelUpdated].

**Campos:**

- `Action` (`string`) — tag ``json:"action"``: Action is the label mutation ("created", "updated", "deleted").
- `ID` (`string`) — tag ``json:"id"``: ID is the label identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the label name, omitted on delete.
- `Color` (`*int`) — tag ``json:"color,omitempty"``: Color is the WhatsApp Business palette color index, omitted on delete.

#### `type LabelsService` (struct)

```go
type LabelsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

LabelsService manages WhatsApp Business labels on the inbox.

**Métodos:**

```go
func (s *LabelsService) Create(ctx context.Context, params LabelCreateParams) (Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LabelCreateParams`
- **Retornos:** `Label`, `*Response`, `error`

Create creates a WhatsApp Business label (POST /labels).
This operation is never retried automatically.

```go
func (s *LabelsService) Delete(ctx context.Context, labelID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `labelID string`
- **Retornos:** `*Response`, `error`

Delete deletes a WhatsApp Business label (DELETE /labels/{label_id}).
Warning: deletes the label and is never retried automatically.

```go
func (s *LabelsService) List(ctx context.Context) ([]Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Label`, `*Response`, `error`

List returns all WhatsApp Business labels (GET /labels/list).

```go
func (s *LabelsService) Sync(ctx context.Context, params LabelSyncParams) (LabelSyncResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LabelSyncParams`
- **Retornos:** `LabelSyncResult`, `*Response`, `error`

Sync synchronizes labels with WhatsApp (POST /labels/sync).
This operation is never retried automatically.

```go
func (s *LabelsService) Update(ctx context.Context, params LabelUpdateParams) (Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LabelUpdateParams`
- **Retornos:** `Label`, `*Response`, `error`

Update edits a WhatsApp Business label (PUT /labels). The label_id is sent in
the JSON body. This operation is never retried automatically.

#### `type Lead` (struct)

```go
type Lead struct {
	// ID is the opaque CRM lead identifier.
	ID string `json:"id"`
	// Phone is the lead phone number.
	Phone string `json:"phone,omitempty"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Name is the short display name.
	Name string `json:"name,omitempty"`
	// FullName is the full name.
	FullName string `json:"full_name,omitempty"`
	// Email is the email address.
	Email string `json:"email,omitempty"`
	// Document is the tax/identity document string.
	Document string `json:"document,omitempty"`
	// Status is the CRM funnel stage.
	Status string `json:"status,omitempty"`
	// Tags lists CRM tag names or IDs.
	Tags []string `json:"tags,omitempty"`
	// Notes holds Orkesio CRM notes.
	Notes string `json:"notes,omitempty"`
	// Fields holds custom CRM field values keyed by field key.
	Fields map[string]string `json:"fields,omitempty"`
	// KanbanOrder is the lead's ordering position inside its kanban column.
	KanbanOrder int `json:"kanban_order,omitempty"`
	// Identities lists linked contact identities across channels/inboxes.
	Identities []LeadIdentity `json:"identities,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Lead represents a CRM lead in Orkesio.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the opaque CRM lead identifier.
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the lead phone number.
- `LID` (`string`) — tag ``json:"lid,omitempty"``: LID is the WhatsApp linked identifier, when available.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the short display name.
- `FullName` (`string`) — tag ``json:"full_name,omitempty"``: FullName is the full name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the email address.
- `Document` (`string`) — tag ``json:"document,omitempty"``: Document is the tax/identity document string.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the CRM funnel stage.
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``: Tags lists CRM tag names or IDs.
- `Notes` (`string`) — tag ``json:"notes,omitempty"``: Notes holds Orkesio CRM notes.
- `Fields` (`map[string]string`) — tag ``json:"fields,omitempty"``: Fields holds custom CRM field values keyed by field key.
- `KanbanOrder` (`int`) — tag ``json:"kanban_order,omitempty"``: KanbanOrder is the lead's ordering position inside its kanban column.
- `Identities` (`[]LeadIdentity`) — tag ``json:"identities,omitempty"``: Identities lists linked contact identities across channels/inboxes.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (l Lead) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Lead] fields merged with unknown fields preserved in Extra.

```go
func (l *Lead) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Lead] fields and preserves unknown JSON keys in Extra.

#### `type LeadFieldDefinition` (struct)

```go
type LeadFieldDefinition struct {
	// Key is the fixed slot key ("field01" through "field20").
	Key string `json:"key"`
	// Name is the human-readable display name assigned to the slot.
	Name string `json:"name,omitempty"`
}
```

LeadFieldDefinition describes a custom CRM lead field (field01..field20).

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key is the fixed slot key ("field01" through "field20").
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the human-readable display name assigned to the slot.

#### `type LeadIdentity` (struct)

```go
type LeadIdentity struct {
	// Channel identifies the messaging channel (for example, "whatsapp").
	Channel string `json:"channel,omitempty"`
	// ID is the channel-specific contact identifier.
	ID string `json:"id,omitempty"`
	// Username is the channel username, when available.
	Username string `json:"username,omitempty"`
}
```

LeadIdentity links a [Lead] to a channel-specific contact identifier.

**Campos:**

- `Channel` (`string`) — tag ``json:"channel,omitempty"``: Channel identifies the messaging channel (for example, "whatsapp").
- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the channel-specific contact identifier.
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the channel username, when available.

#### `type LeadListParams` (struct)

```go
type LeadListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search filters leads by text query.
	Search string
	// Status filters by funnel status.
	Status string
	// Tag filters by tag.
	Tag string
	// Board filters by kanban board.
	Board string
	// Sort sets sort order.
	Sort string
	// Filter sets an advanced filter expression.
	Filter string
	// Match sets the filter match mode.
	Match string
	// Total requests total count calculation when true.
	Total *bool
}
```

LeadListParams configures [LeadsService.List] and [LeadsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Search` (`string`): Search filters leads by text query.
- `Status` (`string`): Status filters by funnel status.
- `Tag` (`string`): Tag filters by tag.
- `Board` (`string`): Board filters by kanban board.
- `Sort` (`string`): Sort sets sort order.
- `Filter` (`string`): Filter sets an advanced filter expression.
- `Match` (`string`): Match sets the filter match mode.
- `Total` (`*bool`): Total requests total count calculation when true.

#### `type LeadTag` (struct)

```go
type LeadTag struct {
	// ID is the tag identifier.
	ID string `json:"id"`
	// Name is the tag display name.
	Name string `json:"name"`
	// Kanban reports whether the tag is a kanban column.
	Kanban bool `json:"kanban,omitempty"`
	// KanbanOrder is the column display order.
	KanbanOrder int `json:"kanban_order,omitempty"`
	// Board is the kanban board name.
	Board string `json:"board,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the last-update timestamp.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

LeadTag represents a CRM tag or kanban column.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the tag identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the tag display name.
- `Kanban` (`bool`) — tag ``json:"kanban,omitempty"``: Kanban reports whether the tag is a kanban column.
- `KanbanOrder` (`int`) — tag ``json:"kanban_order,omitempty"``: KanbanOrder is the column display order.
- `Board` (`string`) — tag ``json:"board,omitempty"``: Board is the kanban board name.
- `CreatedAt` (`*time.Time`) — tag ``json:"created_at,omitempty"``: CreatedAt is the creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updated_at,omitempty"``: UpdatedAt is the last-update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (l LeadTag) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [LeadTag] fields merged with unknown fields preserved in Extra.

```go
func (l *LeadTag) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [LeadTag] fields and preserves unknown JSON keys in Extra.

#### `type LeadTagCreateParams` (struct)

```go
type LeadTagCreateParams struct {
	// Name is the tag display name.
	Name string `json:"name"`
	// Kanban marks the tag as a kanban column when non-nil.
	Kanban *bool `json:"kanban,omitempty"`
	// KanbanOrder sets the column order when non-nil.
	KanbanOrder *int `json:"kanban_order,omitempty"`
	// Board sets the kanban board name.
	Board string `json:"board,omitempty"`
}
```

LeadTagCreateParams configures [LeadsService.CreateTag].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the tag display name.
- `Kanban` (`*bool`) — tag ``json:"kanban,omitempty"``: Kanban marks the tag as a kanban column when non-nil.
- `KanbanOrder` (`*int`) — tag ``json:"kanban_order,omitempty"``: KanbanOrder sets the column order when non-nil.
- `Board` (`string`) — tag ``json:"board,omitempty"``: Board sets the kanban board name.

#### `type LeadTagUpdateParams` (struct)

```go
type LeadTagUpdateParams struct {
	// TagID identifies the tag to update (sent in the JSON body).
	TagID string `json:"tag_id"`
	// Name updates the tag display name when non-nil.
	Name *string `json:"name,omitempty"`
	// Kanban updates kanban visibility when non-nil.
	Kanban *bool `json:"kanban,omitempty"`
	// KanbanOrder updates the column order when non-nil.
	KanbanOrder *int `json:"kanban_order,omitempty"`
	// Board updates the board name when non-nil.
	Board *string `json:"board,omitempty"`
}
```

LeadTagUpdateParams configures [LeadsService.UpdateTag] (PATCH /leads/tags).

**Campos:**

- `TagID` (`string`) — tag ``json:"tag_id"``: TagID identifies the tag to update (sent in the JSON body).
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the tag display name when non-nil.
- `Kanban` (`*bool`) — tag ``json:"kanban,omitempty"``: Kanban updates kanban visibility when non-nil.
- `KanbanOrder` (`*int`) — tag ``json:"kanban_order,omitempty"``: KanbanOrder updates the column order when non-nil.
- `Board` (`*string`) — tag ``json:"board,omitempty"``: Board updates the board name when non-nil.

#### `type LeadUpdateParams` (struct)

```go
type LeadUpdateParams struct {
	// LeadID identifies the lead to update (sent in the JSON body).
	LeadID string `json:"lead_id,omitempty"`
	// ChatID alternatively identifies the lead by direct chat_id.
	ChatID string `json:"chat_id,omitempty"`
	// Name updates the short name when non-nil.
	Name *string `json:"name,omitempty"`
	// FullName updates the full name when non-nil.
	FullName *string `json:"full_name,omitempty"`
	// Email updates the email address when non-nil.
	Email *string `json:"email,omitempty"`
	// Document updates the document string when non-nil.
	Document *string `json:"document,omitempty"`
	// Status updates the funnel stage when non-nil.
	Status *string `json:"status,omitempty"`
	// Tags replaces CRM tags when non-nil.
	Tags []string `json:"tags,omitempty"`
	// Notes updates CRM notes when non-nil.
	Notes *string `json:"notes,omitempty"`
	// Fields updates custom CRM field values keyed by field key (field01..field20).
	Fields map[string]string `json:"fields,omitempty"`
	// KanbanOrder updates the lead's ordering position when non-nil.
	KanbanOrder *int `json:"kanban_order,omitempty"`
}
```

LeadUpdateParams configures [LeadsService.Update] (PATCH /leads).

**Campos:**

- `LeadID` (`string`) — tag ``json:"lead_id,omitempty"``: LeadID identifies the lead to update (sent in the JSON body).
- `ChatID` (`string`) — tag ``json:"chat_id,omitempty"``: ChatID alternatively identifies the lead by direct chat_id.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the short name when non-nil.
- `FullName` (`*string`) — tag ``json:"full_name,omitempty"``: FullName updates the full name when non-nil.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email updates the email address when non-nil.
- `Document` (`*string`) — tag ``json:"document,omitempty"``: Document updates the document string when non-nil.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status updates the funnel stage when non-nil.
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``: Tags replaces CRM tags when non-nil.
- `Notes` (`*string`) — tag ``json:"notes,omitempty"``: Notes updates CRM notes when non-nil.
- `Fields` (`map[string]string`) — tag ``json:"fields,omitempty"``: Fields updates custom CRM field values keyed by field key (field01..field20).
- `KanbanOrder` (`*int`) — tag ``json:"kanban_order,omitempty"``: KanbanOrder updates the lead's ordering position when non-nil.

#### `type LeadUpdatedEventData` (struct)

```go
type LeadUpdatedEventData struct {
	// Lead is the updated CRM lead.
	Lead Lead `json:"lead"`
}
```

LeadUpdatedEventData is the payload for [EventLeadUpdated].

**Campos:**

- `Lead` (`Lead`) — tag ``json:"lead"``: Lead is the updated CRM lead.

#### `type LeadsService` (struct)

```go
type LeadsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

LeadsService manages Orkesio CRM leads, custom lead fields, and lead tags.

**Métodos:**

```go
func (s *LeadsService) All(ctx context.Context, params LeadListParams) iter.Seq2[Lead, error]
```

- **Parâmetros:** `ctx context.Context`, `params LeadListParams`
- **Retornos:** `iter.Seq2[Lead, error]`

All returns an iterator over all CRM leads matching params (GET /leads).

```go
func (s *LeadsService) CreateTag(ctx context.Context, params LeadTagCreateParams) (LeadTag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LeadTagCreateParams`
- **Retornos:** `LeadTag`, `*Response`, `error`

CreateTag creates a new CRM lead tag (POST /leads/tags).
This operation is never retried automatically.

```go
func (s *LeadsService) DeleteTag(ctx context.Context, tagID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `tagID string`
- **Retornos:** `*Response`, `error`

DeleteTag deletes a CRM lead tag (DELETE /leads/tags/{tag_id}).
Warning: deletes the tag and is never retried automatically.

```go
func (s *LeadsService) Get(ctx context.Context, leadID string) (Lead, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `leadID string`
- **Retornos:** `Lead`, `*Response`, `error`

Get returns a single CRM lead by ID (GET /leads/{lead_id}).

```go
func (s *LeadsService) GetFields(ctx context.Context) ([]LeadFieldDefinition, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]LeadFieldDefinition`, `*Response`, `error`

GetFields returns custom CRM lead field names (GET /leads/fields).

```go
func (s *LeadsService) List(ctx context.Context, params LeadListParams) (Page[Lead], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LeadListParams`
- **Retornos:** `Page[Lead]`, `*Response`, `error`

List returns a cursor-paginated page of CRM leads (GET /leads).

```go
func (s *LeadsService) ListTags(ctx context.Context) ([]LeadTag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]LeadTag`, `*Response`, `error`

ListTags returns all CRM lead tags (GET /leads/tags).

```go
func (s *LeadsService) Update(ctx context.Context, params LeadUpdateParams) (Lead, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LeadUpdateParams`
- **Retornos:** `Lead`, `*Response`, `error`

Update updates a CRM lead (PATCH /leads). The lead_id or chat_id is sent in
the JSON body. This operation is never retried automatically.

```go
func (s *LeadsService) UpdateFields(ctx context.Context, fields map[string]string) ([]LeadFieldDefinition, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `fields map[string]string`
- **Retornos:** `[]LeadFieldDefinition`, `*Response`, `error`

UpdateFields updates custom CRM lead field names (PATCH /leads/fields).
This operation is never retried automatically.

```go
func (s *LeadsService) UpdateTag(ctx context.Context, params LeadTagUpdateParams) (LeadTag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params LeadTagUpdateParams`
- **Retornos:** `LeadTag`, `*Response`, `error`

UpdateTag updates a CRM lead tag (PATCH /leads/tags). The tag_id is sent in
the JSON body. This operation is never retried automatically.

#### `type LinkedDevice` (struct)

```go
type LinkedDevice struct {
	// Device is the numeric WhatsApp device identifier.
	Device int `json:"device,omitempty"`
	// Primary reports whether this is the primary phone device.
	Primary bool `json:"primary,omitempty"`
	// Hosted reports whether this device is hosted by Orkesio.
	Hosted bool `json:"hosted,omitempty"`
}
```

LinkedDevice describes a single WhatsApp linked device on [InboxDevices].

**Campos:**

- `Device` (`int`) — tag ``json:"device,omitempty"``: Device is the numeric WhatsApp device identifier.
- `Primary` (`bool`) — tag ``json:"primary,omitempty"``: Primary reports whether this is the primary phone device.
- `Hosted` (`bool`) — tag ``json:"hosted,omitempty"``: Hosted reports whether this device is hosted by Orkesio.

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// Limit is the maximum number of items requested per page. Zero uses the
	// server default.
	Limit int
	// Cursor is the opaque pagination cursor from a previous [Page.NextCursor].
	Cursor string
}
```

ListOptions configures cursor pagination for list endpoints.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of items requested per page. Zero uses the
- `Cursor` (`string`): Cursor is the opaque pagination cursor from a previous [Page.NextCursor].

#### `type MediaDownload` (struct)

```go
type MediaDownload struct {
	// URL is the temporary public download URL (valid for 48 hours, opens without token).
	URL string `json:"url,omitempty"`
	// MimeType is the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Base64 holds inline base64 content when requested.
	Base64 string `json:"base64,omitempty"`
	// Transcription holds audio transcription text when requested.
	Transcription string `json:"transcription,omitempty"`
}
```

MediaDownload represents the response of POST /messages/media.

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the temporary public download URL (valid for 48 hours, opens without token).
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType is the media MIME type.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 holds inline base64 content when requested.
- `Transcription` (`string`) — tag ``json:"transcription,omitempty"``: Transcription holds audio transcription text when requested.

#### `type Message` (struct)

```go
type Message struct {
	// ID is the channel message identifier, unique within an inbox.
	ID string `json:"id"`
	// ChatID is the conversation identifier.
	ChatID string `json:"chat_id,omitempty"`
	// Author identifies who wrote the message.
	Author *Author `json:"author,omitempty"`
	// Direction is "in" (from contact) or "out" (from inbox).
	Direction string `json:"direction,omitempty"`
	// SentBy identifies the sender source ("api", "automation", "campaign", "phone", "web").
	SentBy string `json:"sent_by,omitempty"`
	// User identifies the scoped access that sent the message, when applicable.
	User *MessageUser `json:"user,omitempty"`
	// SentAt is the UTC timestamp when the message was sent.
	SentAt *time.Time `json:"sent_at,omitempty"`
	// ScheduledAt is the scheduled UTC send time for scheduled messages.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// Category is "conversation", "unsent", or "event".
	Category string `json:"category,omitempty"`
	// Type is the message content type ("text", "image", "video", "payment", etc.).
	Type string `json:"type,omitempty"`
	// Text is the main text or caption.
	Text string `json:"text,omitempty"`
	// DisplayText is the rendered single-text summary.
	DisplayText string `json:"display_text,omitempty"`
	// Status is the outgoing delivery state ("queued", "pending", "delivered", "read", "played", "failed", "scheduled").
	// Note: "queued" means accepted into the inbox send queue, NOT yet sent or delivered.
	Status string `json:"status,omitempty"`
	// Error describes a send failure when Status is "failed".
	Error *MessageError `json:"error,omitempty"`
	// ReplyTo is the ID of the replied message, when present.
	ReplyTo string `json:"reply_to,omitempty"`
	// Quoted summarizes the replied message, when present.
	Quoted *QuotedMessage `json:"quoted,omitempty"`
	// CampaignID identifies the campaign that sent this message, when applicable.
	CampaignID string `json:"campaign_id,omitempty"`
	// TrackSource is the caller-provided tracking source echoed back.
	TrackSource string `json:"track_source,omitempty"`
	// TrackID is the caller-provided tracking ID echoed back (not an idempotency key).
	TrackID string `json:"track_id,omitempty"`
	// URL is the media URL when present.
	URL string `json:"url,omitempty"`
	// MimeType is the media MIME type when present.
	MimeType string `json:"mime_type,omitempty"`
	// Filename is the document filename when present.
	Filename string `json:"filename,omitempty"`
	// Size is the media byte size when present.
	Size int64 `json:"size,omitempty"`
	// Width is the image/video width in pixels when present.
	Width int `json:"width,omitempty"`
	// Height is the image/video height in pixels when present.
	Height int `json:"height,omitempty"`
	// Edited is the original message ID when edited.
	Edited string `json:"edited,omitempty"`
	// Deleted reports whether the message was deleted for everyone.
	Deleted bool `json:"deleted,omitempty"`
	// Pinned reports whether the message is pinned.
	Pinned bool `json:"pinned,omitempty"`
	// PinnedUntil is the pin expiration time, when known.
	PinnedUntil *time.Time `json:"pinned_until,omitempty"`
	// Device identifies the sending device platform, when known.
	Device string `json:"device,omitempty"`
	// Forwarded reports whether the message was forwarded.
	Forwarded bool `json:"forwarded,omitempty"`
	// ForwardedFrom holds metadata about the original forwarded source.
	ForwardedFrom *MessageForwardedFrom `json:"forwarded_from,omitempty"`
	// AlbumID groups messages belonging to the same media album.
	AlbumID string `json:"album_id,omitempty"`
	// Reactions lists reactions attached to the message.
	Reactions []MessageReactionSummary `json:"reactions,omitempty"`
	// Mentions lists mentioned JIDs in the message.
	Mentions []string `json:"mentions,omitempty"`
	// Referral holds Click-to-WhatsApp ad referral metadata.
	Referral *MessageReferral `json:"referral,omitempty"`
	// SendRequest holds the original free-form send request metadata when available.
	SendRequest json.RawMessage `json:"send_request,omitempty"`
	// Warning holds non-fatal delivery warnings.
	Warning *MessageWarning `json:"warning,omitempty"`
	// Starred reports whether the message is starred.
	Starred bool `json:"starred,omitempty"`
	// Footer is the interactive message footer text.
	Footer string `json:"footer,omitempty"`
	// LinkPreview reports whether a link preview was generated.
	LinkPreview bool `json:"link_preview,omitempty"`
	// BackgroundARGB is the background color for text status posts.
	BackgroundARGB string `json:"background_argb,omitempty"`
	// TextARGB is the text color for text status posts.
	TextARGB string `json:"text_argb,omitempty"`
	// Font is the font style index.
	Font int `json:"font,omitempty"`
	// LinkPreviewURL is the previewed URL.
	LinkPreviewURL string `json:"link_preview_url,omitempty"`
	// LinkPreviewTitle is the link preview title.
	LinkPreviewTitle string `json:"link_preview_title,omitempty"`
	// LinkPreviewDescription is the link preview description.
	LinkPreviewDescription string `json:"link_preview_description,omitempty"`
	// LinkPreviewThumbnail is the base64 link preview thumbnail.
	LinkPreviewThumbnail string `json:"link_preview_thumbnail,omitempty"`
	// SHA256 is the media SHA-256 hash.
	SHA256 string `json:"sha256,omitempty"`
	// DurationSeconds is the audio/video/call duration in seconds.
	DurationSeconds int `json:"duration_seconds,omitempty"`
	// ViewOnce reports whether the media is view-once.
	ViewOnce bool `json:"view_once,omitempty"`
	// Animated reports whether the video/sticker is animated.
	Animated bool `json:"animated,omitempty"`
	// Thumbnail is the base64 media thumbnail.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Transcription is the audio transcription text, when available.
	Transcription string `json:"transcription,omitempty"`
	// AudioURL is the audio URL for stickers with sound.
	AudioURL string `json:"audio_url,omitempty"`
	// AudioMimeType is the audio MIME type for stickers with sound.
	AudioMimeType string `json:"audio_mime_type,omitempty"`
	// AudioSize is the audio byte size for stickers with sound.
	AudioSize int64 `json:"audio_size,omitempty"`
	// AudioDurationSeconds is the audio duration for stickers with sound.
	AudioDurationSeconds int `json:"audio_duration_seconds,omitempty"`
	// Latitude is the location latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude is the location longitude.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name is the location, contact, or sticker-pack name.
	Name string `json:"name,omitempty"`
	// Address is the location address.
	Address string `json:"address,omitempty"`
	// Contacts holds contact vCard entries.
	Contacts []ContactCard `json:"contacts,omitempty"`
	// Choices holds poll, button, or list choices.
	Choices []MessageChoice `json:"choices,omitempty"`
	// SelectableCount is the maximum selectable poll options.
	SelectableCount int `json:"selectable_count,omitempty"`
	// Results holds poll vote tally results.
	Results *PollResults `json:"results,omitempty"`
	// Poll holds poll reference metadata on vote messages.
	Poll *MessageRef `json:"poll,omitempty"`
	// ButtonText is the list button label.
	ButtonText string `json:"button_text,omitempty"`
	// Cards holds carousel cards.
	Cards []CarouselCard `json:"cards,omitempty"`
	// FlowID is the WhatsApp Flow identifier.
	FlowID string `json:"flow_id,omitempty"`
	// FlowName is the WhatsApp Flow name.
	FlowName string `json:"flow_name,omitempty"`
	// FlowToken is the WhatsApp Flow token.
	FlowToken Secret `json:"flow_token,omitzero"`
	// FlowAction is the WhatsApp Flow action.
	FlowAction string `json:"flow_action,omitempty"`
	// FlowActionPayload holds the WhatsApp Flow action payload.
	FlowActionPayload *FlowActionPayload `json:"flow_action_payload,omitempty"`
	// Mode is the interactive or flow mode.
	Mode string `json:"mode,omitempty"`
	// Kind is the interactive reply kind.
	Kind string `json:"kind,omitempty"`
	// OptionID is the selected option ID in an interactive reply.
	OptionID string `json:"option_id,omitempty"`
	// Description is the event, order, or product description.
	Description string `json:"description,omitempty"`
	// Response is the event RSVP or interactive response string.
	Response string `json:"response,omitempty"`
	// ItemCount is the number of items in an order message.
	ItemCount int `json:"item_count,omitempty"`
	// Total is the order total amount.
	Total *DecimalAmount `json:"total,omitempty"`
	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency,omitempty"`
	// ProductID is the catalog product ID in product messages.
	ProductID string `json:"product_id,omitempty"`
	// Price is the product price in product messages.
	Price *DecimalAmount `json:"price,omitempty"`
	// SalePrice is the product sale price in product messages.
	SalePrice *DecimalAmount `json:"sale_price,omitempty"`
	// ImageURL is the preview image URL on order/product messages.
	ImageURL string `json:"image_url,omitempty"`
	// ImageMimeType is the preview image MIME type.
	ImageMimeType string `json:"image_mime_type,omitempty"`
	// ImageSize is the preview image byte size.
	ImageSize int64 `json:"image_size,omitempty"`
	// ImageSHA256 is the preview image SHA-256 hash.
	ImageSHA256 string `json:"image_sha256,omitempty"`
	// ImageWidth is the preview image width in pixels.
	ImageWidth int `json:"image_width,omitempty"`
	// ImageHeight is the preview image height in pixels.
	ImageHeight int `json:"image_height,omitempty"`
	// ImageThumbnail is the base64 preview image thumbnail.
	ImageThumbnail string `json:"image_thumbnail,omitempty"`
	// ReferenceID is the payment reference ID.
	ReferenceID string `json:"reference_id,omitempty"`
	// Amount is the payment amount.
	Amount *DecimalAmount `json:"amount,omitempty"`
	// Items holds raw JSON for polymorphic payment line items or album child
	// messages; decode with [Message.PaymentItems] or [Message.AlbumItems].
	Items json.RawMessage `json:"items,omitempty"`
	// Boleto is the boleto digitable line.
	Boleto string `json:"boleto,omitempty"`
	// Link is the payment link.
	Link string `json:"link,omitempty"`
	// Card reports whether card payment is enabled.
	Card bool `json:"card,omitempty"`
	// PaymentStatus is the payment status string.
	PaymentStatus string `json:"payment_status,omitempty"`
	// PixKey is the Pix key or copia-e-cola code.
	PixKey string `json:"pix_key,omitempty"`
	// PixKeyType is the Pix key type.
	PixKeyType string `json:"pix_key_type,omitempty"`
	// PixMerchantName is the Pix recipient name.
	PixMerchantName string `json:"pix_merchant_name,omitempty"`
	// GroupID is the invited group ID on group invite messages.
	GroupID string `json:"group_id,omitempty"`
	// Code is the group invite code.
	Code string `json:"code,omitempty"`
	// ExpiresAt is the invite expiration timestamp.
	ExpiresAt string `json:"expires_at,omitempty"`
	// NewsletterID is the newsletter ID on newsletter invite messages.
	NewsletterID string `json:"newsletter_id,omitempty"`
	// Role is the invited newsletter admin role.
	Role string `json:"role,omitempty"`
	// Event holds event metadata on event response messages.
	Event *MessageRef `json:"event,omitempty"`
	// Publisher is the sticker pack publisher.
	Publisher string `json:"publisher,omitempty"`
	// Count is the sticker count in a sticker pack.
	Count int `json:"count,omitempty"`
	// Accuracy is the live location accuracy in meters.
	Accuracy int `json:"accuracy,omitempty"`
	// Sequence is the live location update sequence number.
	Sequence int `json:"sequence,omitempty"`
	// StartAt is the event start timestamp.
	StartAt string `json:"start_at,omitempty"`
	// EndAt is the event end timestamp.
	EndAt string `json:"end_at,omitempty"`
	// Video reports whether a call log message was a video call.
	Video bool `json:"video,omitempty"`
	// Images is the image count in an album.
	Images int `json:"images,omitempty"`
	// Videos is the video count in an album.
	Videos int `json:"videos,omitempty"`
	// Title is the payment or event title.
	Title string `json:"title,omitempty"`
	// JoinLink is the event meeting join link.
	JoinLink string `json:"join_link,omitempty"`
	// Canceled reports whether an event was canceled.
	Canceled bool `json:"canceled,omitempty"`
	// LocationName is the event location name.
	LocationName string `json:"location_name,omitempty"`
	// LocationAddress is the event location address.
	LocationAddress string `json:"location_address,omitempty"`
	// Action is the system/group event action.
	Action string `json:"action,omitempty"`
	// Emoji is the reaction emoji.
	Emoji string `json:"emoji,omitempty"`
	// Target holds the target message reference for reactions/events.
	Target *MessageRef `json:"target,omitempty"`
	// Result is the call or event result string.
	Result string `json:"result,omitempty"`
	// Participants lists affected participants on group events.
	Participants []Participant `json:"participants,omitempty"`
	// By identifies who triggered a system/group event.
	By *Participant `json:"by,omitempty"`
	// Reason describes why a system/group event occurred.
	Reason string `json:"reason,omitempty"`
	// MediaType is the media type on media-related events.
	MediaType string `json:"media_type,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Message represents the unified Orkesio message object returned by sending,
searching, and webhook/SSE events.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the channel message identifier, unique within an inbox.
- `ChatID` (`string`) — tag ``json:"chat_id,omitempty"``: ChatID is the conversation identifier.
- `Author` (`*Author`) — tag ``json:"author,omitempty"``: Author identifies who wrote the message.
- `Direction` (`string`) — tag ``json:"direction,omitempty"``: Direction is "in" (from contact) or "out" (from inbox).
- `SentBy` (`string`) — tag ``json:"sent_by,omitempty"``: SentBy identifies the sender source ("api", "automation", "campaign", "phone", "web").
- `User` (`*MessageUser`) — tag ``json:"user,omitempty"``: User identifies the scoped access that sent the message, when applicable.
- `SentAt` (`*time.Time`) — tag ``json:"sent_at,omitempty"``: SentAt is the UTC timestamp when the message was sent.
- `ScheduledAt` (`*time.Time`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt is the scheduled UTC send time for scheduled messages.
- `Category` (`string`) — tag ``json:"category,omitempty"``: Category is "conversation", "unsent", or "event".
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the message content type ("text", "image", "video", "payment", etc.).
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the main text or caption.
- `DisplayText` (`string`) — tag ``json:"display_text,omitempty"``: DisplayText is the rendered single-text summary.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the outgoing delivery state ("queued", "pending", "delivered", "read", "played", "failed", "scheduled").
- `Error` (`*MessageError`) — tag ``json:"error,omitempty"``: Error describes a send failure when Status is "failed".
- `ReplyTo` (`string`) — tag ``json:"reply_to,omitempty"``: ReplyTo is the ID of the replied message, when present.
- `Quoted` (`*QuotedMessage`) — tag ``json:"quoted,omitempty"``: Quoted summarizes the replied message, when present.
- `CampaignID` (`string`) — tag ``json:"campaign_id,omitempty"``: CampaignID identifies the campaign that sent this message, when applicable.
- `TrackSource` (`string`) — tag ``json:"track_source,omitempty"``: TrackSource is the caller-provided tracking source echoed back.
- `TrackID` (`string`) — tag ``json:"track_id,omitempty"``: TrackID is the caller-provided tracking ID echoed back (not an idempotency key).
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the media URL when present.
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType is the media MIME type when present.
- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename is the document filename when present.
- `Size` (`int64`) — tag ``json:"size,omitempty"``: Size is the media byte size when present.
- `Width` (`int`) — tag ``json:"width,omitempty"``: Width is the image/video width in pixels when present.
- `Height` (`int`) — tag ``json:"height,omitempty"``: Height is the image/video height in pixels when present.
- `Edited` (`string`) — tag ``json:"edited,omitempty"``: Edited is the original message ID when edited.
- `Deleted` (`bool`) — tag ``json:"deleted,omitempty"``: Deleted reports whether the message was deleted for everyone.
- `Pinned` (`bool`) — tag ``json:"pinned,omitempty"``: Pinned reports whether the message is pinned.
- `PinnedUntil` (`*time.Time`) — tag ``json:"pinned_until,omitempty"``: PinnedUntil is the pin expiration time, when known.
- `Device` (`string`) — tag ``json:"device,omitempty"``: Device identifies the sending device platform, when known.
- `Forwarded` (`bool`) — tag ``json:"forwarded,omitempty"``: Forwarded reports whether the message was forwarded.
- `ForwardedFrom` (`*MessageForwardedFrom`) — tag ``json:"forwarded_from,omitempty"``: ForwardedFrom holds metadata about the original forwarded source.
- `AlbumID` (`string`) — tag ``json:"album_id,omitempty"``: AlbumID groups messages belonging to the same media album.
- `Reactions` (`[]MessageReactionSummary`) — tag ``json:"reactions,omitempty"``: Reactions lists reactions attached to the message.
- `Mentions` (`[]string`) — tag ``json:"mentions,omitempty"``: Mentions lists mentioned JIDs in the message.
- `Referral` (`*MessageReferral`) — tag ``json:"referral,omitempty"``: Referral holds Click-to-WhatsApp ad referral metadata.
- `SendRequest` (`json.RawMessage`) — tag ``json:"send_request,omitempty"``: SendRequest holds the original free-form send request metadata when available.
- `Warning` (`*MessageWarning`) — tag ``json:"warning,omitempty"``: Warning holds non-fatal delivery warnings.
- `Starred` (`bool`) — tag ``json:"starred,omitempty"``: Starred reports whether the message is starred.
- `Footer` (`string`) — tag ``json:"footer,omitempty"``: Footer is the interactive message footer text.
- `LinkPreview` (`bool`) — tag ``json:"link_preview,omitempty"``: LinkPreview reports whether a link preview was generated.
- `BackgroundARGB` (`string`) — tag ``json:"background_argb,omitempty"``: BackgroundARGB is the background color for text status posts.
- `TextARGB` (`string`) — tag ``json:"text_argb,omitempty"``: TextARGB is the text color for text status posts.
- `Font` (`int`) — tag ``json:"font,omitempty"``: Font is the font style index.
- `LinkPreviewURL` (`string`) — tag ``json:"link_preview_url,omitempty"``: LinkPreviewURL is the previewed URL.
- `LinkPreviewTitle` (`string`) — tag ``json:"link_preview_title,omitempty"``: LinkPreviewTitle is the link preview title.
- `LinkPreviewDescription` (`string`) — tag ``json:"link_preview_description,omitempty"``: LinkPreviewDescription is the link preview description.
- `LinkPreviewThumbnail` (`string`) — tag ``json:"link_preview_thumbnail,omitempty"``: LinkPreviewThumbnail is the base64 link preview thumbnail.
- `SHA256` (`string`) — tag ``json:"sha256,omitempty"``: SHA256 is the media SHA-256 hash.
- `DurationSeconds` (`int`) — tag ``json:"duration_seconds,omitempty"``: DurationSeconds is the audio/video/call duration in seconds.
- `ViewOnce` (`bool`) — tag ``json:"view_once,omitempty"``: ViewOnce reports whether the media is view-once.
- `Animated` (`bool`) — tag ``json:"animated,omitempty"``: Animated reports whether the video/sticker is animated.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail is the base64 media thumbnail.
- `Transcription` (`string`) — tag ``json:"transcription,omitempty"``: Transcription is the audio transcription text, when available.
- `AudioURL` (`string`) — tag ``json:"audio_url,omitempty"``: AudioURL is the audio URL for stickers with sound.
- `AudioMimeType` (`string`) — tag ``json:"audio_mime_type,omitempty"``: AudioMimeType is the audio MIME type for stickers with sound.
- `AudioSize` (`int64`) — tag ``json:"audio_size,omitempty"``: AudioSize is the audio byte size for stickers with sound.
- `AudioDurationSeconds` (`int`) — tag ``json:"audio_duration_seconds,omitempty"``: AudioDurationSeconds is the audio duration for stickers with sound.
- `Latitude` (`*float64`) — tag ``json:"latitude,omitempty"``: Latitude is the location latitude.
- `Longitude` (`*float64`) — tag ``json:"longitude,omitempty"``: Longitude is the location longitude.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the location, contact, or sticker-pack name.
- `Address` (`string`) — tag ``json:"address,omitempty"``: Address is the location address.
- `Contacts` (`[]ContactCard`) — tag ``json:"contacts,omitempty"``: Contacts holds contact vCard entries.
- `Choices` (`[]MessageChoice`) — tag ``json:"choices,omitempty"``: Choices holds poll, button, or list choices.
- `SelectableCount` (`int`) — tag ``json:"selectable_count,omitempty"``: SelectableCount is the maximum selectable poll options.
- `Results` (`*PollResults`) — tag ``json:"results,omitempty"``: Results holds poll vote tally results.
- `Poll` (`*MessageRef`) — tag ``json:"poll,omitempty"``: Poll holds poll reference metadata on vote messages.
- `ButtonText` (`string`) — tag ``json:"button_text,omitempty"``: ButtonText is the list button label.
- `Cards` (`[]CarouselCard`) — tag ``json:"cards,omitempty"``: Cards holds carousel cards.
- `FlowID` (`string`) — tag ``json:"flow_id,omitempty"``: FlowID is the WhatsApp Flow identifier.
- `FlowName` (`string`) — tag ``json:"flow_name,omitempty"``: FlowName is the WhatsApp Flow name.
- `FlowToken` (`Secret`) — tag ``json:"flow_token,omitzero"``: FlowToken is the WhatsApp Flow token.
- `FlowAction` (`string`) — tag ``json:"flow_action,omitempty"``: FlowAction is the WhatsApp Flow action.
- `FlowActionPayload` (`*FlowActionPayload`) — tag ``json:"flow_action_payload,omitempty"``: FlowActionPayload holds the WhatsApp Flow action payload.
- `Mode` (`string`) — tag ``json:"mode,omitempty"``: Mode is the interactive or flow mode.
- `Kind` (`string`) — tag ``json:"kind,omitempty"``: Kind is the interactive reply kind.
- `OptionID` (`string`) — tag ``json:"option_id,omitempty"``: OptionID is the selected option ID in an interactive reply.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the event, order, or product description.
- `Response` (`string`) — tag ``json:"response,omitempty"``: Response is the event RSVP or interactive response string.
- `ItemCount` (`int`) — tag ``json:"item_count,omitempty"``: ItemCount is the number of items in an order message.
- `Total` (`*DecimalAmount`) — tag ``json:"total,omitempty"``: Total is the order total amount.
- `Currency` (`string`) — tag ``json:"currency,omitempty"``: Currency is the ISO 4217 currency code.
- `ProductID` (`string`) — tag ``json:"product_id,omitempty"``: ProductID is the catalog product ID in product messages.
- `Price` (`*DecimalAmount`) — tag ``json:"price,omitempty"``: Price is the product price in product messages.
- `SalePrice` (`*DecimalAmount`) — tag ``json:"sale_price,omitempty"``: SalePrice is the product sale price in product messages.
- `ImageURL` (`string`) — tag ``json:"image_url,omitempty"``: ImageURL is the preview image URL on order/product messages.
- `ImageMimeType` (`string`) — tag ``json:"image_mime_type,omitempty"``: ImageMimeType is the preview image MIME type.
- `ImageSize` (`int64`) — tag ``json:"image_size,omitempty"``: ImageSize is the preview image byte size.
- `ImageSHA256` (`string`) — tag ``json:"image_sha256,omitempty"``: ImageSHA256 is the preview image SHA-256 hash.
- `ImageWidth` (`int`) — tag ``json:"image_width,omitempty"``: ImageWidth is the preview image width in pixels.
- `ImageHeight` (`int`) — tag ``json:"image_height,omitempty"``: ImageHeight is the preview image height in pixels.
- `ImageThumbnail` (`string`) — tag ``json:"image_thumbnail,omitempty"``: ImageThumbnail is the base64 preview image thumbnail.
- `ReferenceID` (`string`) — tag ``json:"reference_id,omitempty"``: ReferenceID is the payment reference ID.
- `Amount` (`*DecimalAmount`) — tag ``json:"amount,omitempty"``: Amount is the payment amount.
- `Items` (`json.RawMessage`) — tag ``json:"items,omitempty"``: Items holds raw JSON for polymorphic payment line items or album child
- `Boleto` (`string`) — tag ``json:"boleto,omitempty"``: Boleto is the boleto digitable line.
- `Link` (`string`) — tag ``json:"link,omitempty"``: Link is the payment link.
- `Card` (`bool`) — tag ``json:"card,omitempty"``: Card reports whether card payment is enabled.
- `PaymentStatus` (`string`) — tag ``json:"payment_status,omitempty"``: PaymentStatus is the payment status string.
- `PixKey` (`string`) — tag ``json:"pix_key,omitempty"``: PixKey is the Pix key or copia-e-cola code.
- `PixKeyType` (`string`) — tag ``json:"pix_key_type,omitempty"``: PixKeyType is the Pix key type.
- `PixMerchantName` (`string`) — tag ``json:"pix_merchant_name,omitempty"``: PixMerchantName is the Pix recipient name.
- `GroupID` (`string`) — tag ``json:"group_id,omitempty"``: GroupID is the invited group ID on group invite messages.
- `Code` (`string`) — tag ``json:"code,omitempty"``: Code is the group invite code.
- `ExpiresAt` (`string`) — tag ``json:"expires_at,omitempty"``: ExpiresAt is the invite expiration timestamp.
- `NewsletterID` (`string`) — tag ``json:"newsletter_id,omitempty"``: NewsletterID is the newsletter ID on newsletter invite messages.
- `Role` (`string`) — tag ``json:"role,omitempty"``: Role is the invited newsletter admin role.
- `Event` (`*MessageRef`) — tag ``json:"event,omitempty"``: Event holds event metadata on event response messages.
- `Publisher` (`string`) — tag ``json:"publisher,omitempty"``: Publisher is the sticker pack publisher.
- `Count` (`int`) — tag ``json:"count,omitempty"``: Count is the sticker count in a sticker pack.
- `Accuracy` (`int`) — tag ``json:"accuracy,omitempty"``: Accuracy is the live location accuracy in meters.
- `Sequence` (`int`) — tag ``json:"sequence,omitempty"``: Sequence is the live location update sequence number.
- `StartAt` (`string`) — tag ``json:"start_at,omitempty"``: StartAt is the event start timestamp.
- `EndAt` (`string`) — tag ``json:"end_at,omitempty"``: EndAt is the event end timestamp.
- `Video` (`bool`) — tag ``json:"video,omitempty"``: Video reports whether a call log message was a video call.
- `Images` (`int`) — tag ``json:"images,omitempty"``: Images is the image count in an album.
- `Videos` (`int`) — tag ``json:"videos,omitempty"``: Videos is the video count in an album.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the payment or event title.
- `JoinLink` (`string`) — tag ``json:"join_link,omitempty"``: JoinLink is the event meeting join link.
- `Canceled` (`bool`) — tag ``json:"canceled,omitempty"``: Canceled reports whether an event was canceled.
- `LocationName` (`string`) — tag ``json:"location_name,omitempty"``: LocationName is the event location name.
- `LocationAddress` (`string`) — tag ``json:"location_address,omitempty"``: LocationAddress is the event location address.
- `Action` (`string`) — tag ``json:"action,omitempty"``: Action is the system/group event action.
- `Emoji` (`string`) — tag ``json:"emoji,omitempty"``: Emoji is the reaction emoji.
- `Target` (`*MessageRef`) — tag ``json:"target,omitempty"``: Target holds the target message reference for reactions/events.
- `Result` (`string`) — tag ``json:"result,omitempty"``: Result is the call or event result string.
- `Participants` (`[]Participant`) — tag ``json:"participants,omitempty"``: Participants lists affected participants on group events.
- `By` (`*Participant`) — tag ``json:"by,omitempty"``: By identifies who triggered a system/group event.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason describes why a system/group event occurred.
- `MediaType` (`string`) — tag ``json:"media_type,omitempty"``: MediaType is the media type on media-related events.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (m Message) AlbumItems() ([]Message, error)
```

- **Retornos:** `[]Message`, `error`

AlbumItems decodes [Message.Items] as child album messages (for messages of
Type "album"). Returns nil, nil when Items is empty or null.

```go
func (m Message) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Message] fields merged with unknown fields preserved in Extra.

```go
func (m Message) PaymentItems() ([]MessagePaymentItem, error)
```

- **Retornos:** `[]MessagePaymentItem`, `error`

PaymentItems decodes [Message.Items] as payment line items (for messages of
Type "payment"). Returns nil, nil when Items is empty or null.

```go
func (m *Message) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Message] fields and preserves unknown JSON keys in Extra.

#### `type MessageActivity` (struct)

```go
type MessageActivity struct {
	// GeneratedAt is when the summary was generated.
	GeneratedAt string `json:"generated_at,omitempty"`
	// Coverage describes the activity window coverage ("available_local_records").
	Coverage string `json:"coverage,omitempty"`
	// SentAPI is the count of direct messages sent via API.
	SentAPI int64 `json:"sent_api,omitempty"`
	// SentOther is the count of direct messages sent from phone/web.
	SentOther int64 `json:"sent_other,omitempty"`
	// Received is the count of direct messages received.
	Received int64 `json:"received,omitempty"`
	// GroupSentAPI is the count of group messages sent via API.
	GroupSentAPI int64 `json:"group_sent_api,omitempty"`
	// GroupSentOther is the count of group messages sent from phone/web.
	GroupSentOther int64 `json:"group_sent_other,omitempty"`
	// GroupReceived is the count of group messages received.
	GroupReceived int64 `json:"group_received,omitempty"`
	// Buckets holds hourly/interval activity buckets.
	Buckets []MessageActivityBucket `json:"buckets,omitempty"`
	// Contacts holds contact activity summary, or nil when unavailable.
	Contacts *MessageActivityContacts `json:"contacts,omitempty"`
	// ContactsUnavailable explains why contact metrics are unavailable, if applicable.
	ContactsUnavailable string `json:"contacts_unavailable,omitempty"`
	// Inventory holds inbox inventory counts.
	Inventory *MessageActivityInventory `json:"inventory,omitempty"`
	// SessionReady reports whether the session was ready.
	SessionReady bool `json:"session_ready,omitempty"`
	// WebhookCaptureStartedAt is when webhook error capture started.
	WebhookCaptureStartedAt string `json:"webhook_capture_started_at,omitempty"`
	// WebhookErrors lists recent webhook delivery errors.
	WebhookErrors []MessageActivityWebhookError `json:"webhook_errors,omitempty"`
	// WindowStartAt is the UTC start of the 24h window.
	WindowStartAt string `json:"window_start_at,omitempty"`
	// WindowEndAt is the UTC end of the 24h window.
	WindowEndAt string `json:"window_end_at,omitempty"`
}
```

MessageActivity represents the response of GET /messages/activity.

**Campos:**

- `GeneratedAt` (`string`) — tag ``json:"generated_at,omitempty"``: GeneratedAt is when the summary was generated.
- `Coverage` (`string`) — tag ``json:"coverage,omitempty"``: Coverage describes the activity window coverage ("available_local_records").
- `SentAPI` (`int64`) — tag ``json:"sent_api,omitempty"``: SentAPI is the count of direct messages sent via API.
- `SentOther` (`int64`) — tag ``json:"sent_other,omitempty"``: SentOther is the count of direct messages sent from phone/web.
- `Received` (`int64`) — tag ``json:"received,omitempty"``: Received is the count of direct messages received.
- `GroupSentAPI` (`int64`) — tag ``json:"group_sent_api,omitempty"``: GroupSentAPI is the count of group messages sent via API.
- `GroupSentOther` (`int64`) — tag ``json:"group_sent_other,omitempty"``: GroupSentOther is the count of group messages sent from phone/web.
- `GroupReceived` (`int64`) — tag ``json:"group_received,omitempty"``: GroupReceived is the count of group messages received.
- `Buckets` (`[]MessageActivityBucket`) — tag ``json:"buckets,omitempty"``: Buckets holds hourly/interval activity buckets.
- `Contacts` (`*MessageActivityContacts`) — tag ``json:"contacts,omitempty"``: Contacts holds contact activity summary, or nil when unavailable.
- `ContactsUnavailable` (`string`) — tag ``json:"contacts_unavailable,omitempty"``: ContactsUnavailable explains why contact metrics are unavailable, if applicable.
- `Inventory` (`*MessageActivityInventory`) — tag ``json:"inventory,omitempty"``: Inventory holds inbox inventory counts.
- `SessionReady` (`bool`) — tag ``json:"session_ready,omitempty"``: SessionReady reports whether the session was ready.
- `WebhookCaptureStartedAt` (`string`) — tag ``json:"webhook_capture_started_at,omitempty"``: WebhookCaptureStartedAt is when webhook error capture started.
- `WebhookErrors` (`[]MessageActivityWebhookError`) — tag ``json:"webhook_errors,omitempty"``: WebhookErrors lists recent webhook delivery errors.
- `WindowStartAt` (`string`) — tag ``json:"window_start_at,omitempty"``: WindowStartAt is the UTC start of the 24h window.
- `WindowEndAt` (`string`) — tag ``json:"window_end_at,omitempty"``: WindowEndAt is the UTC end of the 24h window.

#### `type MessageActivityBucket` (struct)

```go
type MessageActivityBucket struct {
	// StartAt is the UTC start timestamp of the bucket.
	StartAt string `json:"start_at,omitempty"`
	// SentAPI is the count of direct messages sent via API.
	SentAPI int64 `json:"sent_api,omitempty"`
	// SentOther is the count of direct messages sent from phone or web.
	SentOther int64 `json:"sent_other,omitempty"`
	// Received is the count of direct messages received.
	Received int64 `json:"received,omitempty"`
	// GroupSentAPI is the count of group messages sent via API.
	GroupSentAPI int64 `json:"group_sent_api,omitempty"`
	// GroupSentOther is the count of group messages sent from phone or web.
	GroupSentOther int64 `json:"group_sent_other,omitempty"`
	// GroupReceived is the count of group messages received.
	GroupReceived int64 `json:"group_received,omitempty"`
}
```

MessageActivityBucket holds hourly message volume counters in [MessageActivity].

**Campos:**

- `StartAt` (`string`) — tag ``json:"start_at,omitempty"``: StartAt is the UTC start timestamp of the bucket.
- `SentAPI` (`int64`) — tag ``json:"sent_api,omitempty"``: SentAPI is the count of direct messages sent via API.
- `SentOther` (`int64`) — tag ``json:"sent_other,omitempty"``: SentOther is the count of direct messages sent from phone or web.
- `Received` (`int64`) — tag ``json:"received,omitempty"``: Received is the count of direct messages received.
- `GroupSentAPI` (`int64`) — tag ``json:"group_sent_api,omitempty"``: GroupSentAPI is the count of group messages sent via API.
- `GroupSentOther` (`int64`) — tag ``json:"group_sent_other,omitempty"``: GroupSentOther is the count of group messages sent from phone or web.
- `GroupReceived` (`int64`) — tag ``json:"group_received,omitempty"``: GroupReceived is the count of group messages received.

#### `type MessageActivityContacts` (struct)

```go
type MessageActivityContacts struct {
	// Contacted is the count of distinct contacts messaged in the window.
	Contacted int `json:"contacted,omitempty"`
	// Returned is the count of contacted users who replied.
	Returned int `json:"returned,omitempty"`
	// WithoutReturn is the count of contacted users who did not reply.
	WithoutReturn int `json:"without_return,omitempty"`
	// AliasesResolved reports whether phone/LID aliases were deduplicated.
	AliasesResolved bool `json:"aliases_resolved,omitempty"`
}
```

MessageActivityContacts holds contact outreach and reply totals in [MessageActivity].

**Campos:**

- `Contacted` (`int`) — tag ``json:"contacted,omitempty"``: Contacted is the count of distinct contacts messaged in the window.
- `Returned` (`int`) — tag ``json:"returned,omitempty"``: Returned is the count of contacted users who replied.
- `WithoutReturn` (`int`) — tag ``json:"without_return,omitempty"``: WithoutReturn is the count of contacted users who did not reply.
- `AliasesResolved` (`bool`) — tag ``json:"aliases_resolved,omitempty"``: AliasesResolved reports whether phone/LID aliases were deduplicated.

#### `type MessageActivityInventory` (struct)

```go
type MessageActivityInventory struct {
	// Chats is the total number of chats, or nil when unavailable.
	Chats *int64 `json:"chats,omitempty"`
	// AddressBookContacts is the total number of address-book contacts, or nil when unavailable.
	AddressBookContacts *int64 `json:"address_book_contacts,omitempty"`
	// Groups is the total number of groups, or nil when unavailable.
	Groups *int64 `json:"groups,omitempty"`
}
```

MessageActivityInventory holds inbox entity counts in [MessageActivity].

**Campos:**

- `Chats` (`*int64`) — tag ``json:"chats,omitempty"``: Chats is the total number of chats, or nil when unavailable.
- `AddressBookContacts` (`*int64`) — tag ``json:"address_book_contacts,omitempty"``: AddressBookContacts is the total number of address-book contacts, or nil when unavailable.
- `Groups` (`*int64`) — tag ``json:"groups,omitempty"``: Groups is the total number of groups, or nil when unavailable.

#### `type MessageActivityWebhookError` (struct)

```go
type MessageActivityWebhookError struct {
	// CreatedAt is the UTC timestamp of the failed delivery.
	CreatedAt string `json:"created_at,omitempty"`
	// Event is the event type name that failed delivery.
	Event string `json:"event,omitempty"`
	// StatusCode is the HTTP status returned by the destination (0 if unreachable).
	StatusCode int `json:"status_code,omitempty"`
	// Attempts is the number of delivery attempts made.
	Attempts int `json:"attempts,omitempty"`
	// Kind categorizes the error ("http", "timeout", "connection", or "rejected").
	Kind string `json:"kind,omitempty"`
}
```

MessageActivityWebhookError describes a recent webhook delivery failure in [MessageActivity].

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt is the UTC timestamp of the failed delivery.
- `Event` (`string`) — tag ``json:"event,omitempty"``: Event is the event type name that failed delivery.
- `StatusCode` (`int`) — tag ``json:"status_code,omitempty"``: StatusCode is the HTTP status returned by the destination (0 if unreachable).
- `Attempts` (`int`) — tag ``json:"attempts,omitempty"``: Attempts is the number of delivery attempts made.
- `Kind` (`string`) — tag ``json:"kind,omitempty"``: Kind categorizes the error ("http", "timeout", "connection", or "rejected").

#### `type MessageChoice` (struct)

```go
type MessageChoice struct {
	// ID is the option identifier.
	ID string `json:"id,omitempty"`
	// Title is the displayed choice text (or the poll option string).
	Title string `json:"title,omitempty"`
	// Description is the optional secondary description line on list rows.
	Description string `json:"description,omitempty"`
	// Action is the button action ("reply", "url", "call", or "copy").
	Action string `json:"action,omitempty"`
	// Value is the URL, phone number, or copyable text for Action.
	Value string `json:"value,omitempty"`
	// Section is the list section heading when grouping list rows.
	Section string `json:"section,omitempty"`
	// isString reports whether this choice serializes as a bare JSON string.
	isString bool
}
```

MessageChoice represents a choice entry on poll, poll_vote, buttons, list,
carousel, or location_request messages. For polls, Orkesio encodes choices
as plain JSON strings; for buttons/lists/carousels, it encodes structured
objects. Use [NewPollChoice] when constructing poll choices to send.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the option identifier.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the displayed choice text (or the poll option string).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional secondary description line on list rows.
- `Action` (`string`) — tag ``json:"action,omitempty"``: Action is the button action ("reply", "url", "call", or "copy").
- `Value` (`string`) — tag ``json:"value,omitempty"``: Value is the URL, phone number, or copyable text for Action.
- `Section` (`string`) — tag ``json:"section,omitempty"``: Section is the list section heading when grouping list rows.

**Construtores:**

```go
func NewPollChoice(title string) MessageChoice
```

- **Parâmetros:** `title string`
- **Retornos:** `MessageChoice`

NewPollChoice constructs a [MessageChoice] that marshals as a plain JSON
string, as required by "poll" and "poll_vote" messages.

**Métodos:**

```go
func (c MessageChoice) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c as a bare JSON string when created via [NewPollChoice]
(or decoded from a string), and as an option object otherwise.

```go
func (c *MessageChoice) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string, an option object, or null into c.

#### `type MessageEditParams` (struct)

```go
type MessageEditParams struct {
	// MessageID identifies the message to edit (sent in the JSON body).
	MessageID string `json:"message_id"`
	// Text is the replacement message text.
	Text string `json:"text,omitempty"`
	// ScheduledAt reschedules a scheduled message when non-nil.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}
```

MessageEditParams configures [MessagesService.Edit] (PATCH /messages).

**Campos:**

- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID identifies the message to edit (sent in the JSON body).
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the replacement message text.
- `ScheduledAt` (`*time.Time`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt reschedules a scheduled message when non-nil.

#### `type MessageError` (struct)

```go
type MessageError struct {
	// Error is the stable machine-readable error code (for example, "expired").
	Error string `json:"error,omitempty"`
	// Message is the human-readable error description.
	Message string `json:"message,omitempty"`
	// Field is the failing input field, when applicable.
	Field string `json:"field,omitempty"`
}
```

MessageError describes why an outgoing message failed.

**Campos:**

- `Error` (`string`) — tag ``json:"error,omitempty"``: Error is the stable machine-readable error code (for example, "expired").
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is the human-readable error description.
- `Field` (`string`) — tag ``json:"field,omitempty"``: Field is the failing input field, when applicable.

#### `type MessageEventData` (struct)

```go
type MessageEventData struct {
	// Message is the message object.
	Message Message `json:"message"`
	// Chat is the conversation summary.
	Chat *Chat `json:"chat,omitempty"`
	// Lead is the CRM lead for direct chats, when present.
	Lead *Lead `json:"lead,omitempty"`
}
```

MessageEventData is the payload for [EventMessageReceived],
[EventMessageSent], and [EventMessageReaction].

**Campos:**

- `Message` (`Message`) — tag ``json:"message"``: Message is the message object.
- `Chat` (`*Chat`) — tag ``json:"chat,omitempty"``: Chat is the conversation summary.
- `Lead` (`*Lead`) — tag ``json:"lead,omitempty"``: Lead is the CRM lead for direct chats, when present.

#### `type MessageFailedEventData` (struct)

```go
type MessageFailedEventData struct {
	// Message is the failed message including its Error field.
	Message Message `json:"message"`
	// Chat is the conversation summary.
	Chat *Chat `json:"chat,omitempty"`
}
```

MessageFailedEventData is the payload for [EventMessageFailed].

**Campos:**

- `Message` (`Message`) — tag ``json:"message"``: Message is the failed message including its Error field.
- `Chat` (`*Chat`) — tag ``json:"chat,omitempty"``: Chat is the conversation summary.

#### `type MessageForwardedFrom` (struct)

```go
type MessageForwardedFrom struct {
	// NewsletterID is the source newsletter identifier.
	NewsletterID string `json:"newsletter_id,omitempty"`
	// Name is the source newsletter display name.
	Name string `json:"name,omitempty"`
}
```

MessageForwardedFrom identifies the original WhatsApp Channel when a
message was forwarded from a newsletter.

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id,omitempty"``: NewsletterID is the source newsletter identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the source newsletter display name.

#### `type MessageLimitQuota` (struct)

```go
type MessageLimitQuota struct {
	// Used is the number of new chats started in the current window.
	Used int `json:"used,omitempty"`
	// Total is the maximum number of new chats allowed in the current window.
	Total int `json:"total,omitempty"`
	// ResetsAt is the UTC timestamp when the quota resets.
	ResetsAt string `json:"resets_at,omitempty"`
}
```

MessageLimitQuota describes the new-chat quota on [WhatsAppMessageLimits].

**Campos:**

- `Used` (`int`) — tag ``json:"used,omitempty"``: Used is the number of new chats started in the current window.
- `Total` (`int`) — tag ``json:"total,omitempty"``: Total is the maximum number of new chats allowed in the current window.
- `ResetsAt` (`string`) — tag ``json:"resets_at,omitempty"``: ResetsAt is the UTC timestamp when the quota resets.

#### `type MessageLimitRestriction` (struct)

```go
type MessageLimitRestriction struct {
	// Code identifies the restriction ("reachout_timelock" or "new_chat_limit").
	Code string `json:"code,omitempty"`
	// Message is a human-readable explanation of the restriction.
	Message string `json:"message,omitempty"`
	// Until is the UTC timestamp when the restriction expires, when known.
	Until string `json:"until,omitempty"`
}
```

MessageLimitRestriction describes an active WhatsApp restriction on starting
new chats.

**Campos:**

- `Code` (`string`) — tag ``json:"code,omitempty"``: Code identifies the restriction ("reachout_timelock" or "new_chat_limit").
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is a human-readable explanation of the restriction.
- `Until` (`string`) — tag ``json:"until,omitempty"``: Until is the UTC timestamp when the restriction expires, when known.

#### `type MessageListParams` (struct)

```go
type MessageListParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// ChatID filters messages by conversation identifier.
	ChatID string
	// Search filters messages by full-text search query.
	Search string
	// MessageID filters by a specific message ID.
	MessageID string
	// Category filters by message category ("conversation", "unsent", "event").
	Category string
	// Type filters by message content type.
	Type string
	// Direction filters by "in" or "out".
	Direction string
	// Referral filters by referral attribute.
	Referral string
	// ReferralSourceID filters by referral source ID.
	ReferralSourceID string
	// Starred filters starred messages when non-nil.
	Starred *bool
	// TrackSource filters by caller track_source.
	TrackSource string
	// TrackID filters by caller track_id.
	TrackID string
	// Status filters by outgoing delivery status.
	Status string
	// After filters messages sent after this UTC timestamp (RFC 3339).
	After string
	// Before filters messages sent before this UTC timestamp (RFC 3339).
	Before string
}
```

MessageListParams configures [MessagesService.List] and [MessagesService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `ChatID` (`string`): ChatID filters messages by conversation identifier.
- `Search` (`string`): Search filters messages by full-text search query.
- `MessageID` (`string`): MessageID filters by a specific message ID.
- `Category` (`string`): Category filters by message category ("conversation", "unsent", "event").
- `Type` (`string`): Type filters by message content type.
- `Direction` (`string`): Direction filters by "in" or "out".
- `Referral` (`string`): Referral filters by referral attribute.
- `ReferralSourceID` (`string`): ReferralSourceID filters by referral source ID.
- `Starred` (`*bool`): Starred filters starred messages when non-nil.
- `TrackSource` (`string`): TrackSource filters by caller track_source.
- `TrackID` (`string`): TrackID filters by caller track_id.
- `Status` (`string`): Status filters by outgoing delivery status.
- `After` (`string`): After filters messages sent after this UTC timestamp (RFC 3339).
- `Before` (`string`): Before filters messages sent before this UTC timestamp (RFC 3339).

#### `type MessagePaymentItem` (struct)

```go
type MessagePaymentItem struct {
	// Name is the line item label.
	Name string `json:"name"`
	// Quantity is the line item quantity.
	Quantity int `json:"quantity,omitempty"`
	// Amount is the line item amount as a decimal number without float64.
	Amount *DecimalAmount `json:"amount,omitempty"`
}
```

MessagePaymentItem represents one line item on a received "payment" [Message].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the line item label.
- `Quantity` (`int`) — tag ``json:"quantity,omitempty"``: Quantity is the line item quantity.
- `Amount` (`*DecimalAmount`) — tag ``json:"amount,omitempty"``: Amount is the line item amount as a decimal number without float64.

#### `type MessagePinParams` (struct)

```go
type MessagePinParams struct {
	// MessageID identifies the target message.
	MessageID string `json:"message_id"`
	// Pin pins the message when true or unpins when false.
	Pin bool `json:"pin"`
	// DurationDays sets the pin duration in days when pinning.
	DurationDays *int `json:"duration_days,omitempty"`
}
```

MessagePinParams configures [MessagesService.Pin].

**Campos:**

- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID identifies the target message.
- `Pin` (`bool`) — tag ``json:"pin"``: Pin pins the message when true or unpins when false.
- `DurationDays` (`*int`) — tag ``json:"duration_days,omitempty"``: DurationDays sets the pin duration in days when pinning.

#### `type MessageReactParams` (struct)

```go
type MessageReactParams struct {
	// MessageID identifies the target message.
	MessageID string `json:"message_id"`
	// Emoji is the reaction emoji, or empty string to remove the reaction.
	Emoji string `json:"emoji"`
}
```

MessageReactParams configures [MessagesService.React].

**Campos:**

- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID identifies the target message.
- `Emoji` (`string`) — tag ``json:"emoji"``: Emoji is the reaction emoji, or empty string to remove the reaction.

#### `type MessageReactionSummary` (struct)

```go
type MessageReactionSummary struct {
	// Emoji is the reaction emoji string.
	Emoji string `json:"emoji"`
	// Count is the number of participants who reacted with Emoji.
	Count int `json:"count"`
	// Mine reports whether the inbox account reacted with Emoji.
	Mine bool `json:"mine"`
}
```

MessageReactionSummary aggregates reactions for a single emoji on a [Message].

**Campos:**

- `Emoji` (`string`) — tag ``json:"emoji"``: Emoji is the reaction emoji string.
- `Count` (`int`) — tag ``json:"count"``: Count is the number of participants who reacted with Emoji.
- `Mine` (`bool`) — tag ``json:"mine"``: Mine reports whether the inbox account reacted with Emoji.

#### `type MessageReadItemResult` (struct)

```go
type MessageReadItemResult struct {
	// MessageID is the requested message identifier.
	MessageID string `json:"message_id"`
	// OK reports whether the message was marked as read/played.
	OK bool `json:"ok"`
	// Error describes why the operation failed when OK is false.
	Error string `json:"error,omitempty"`
}
```

MessageReadItemResult describes the outcome for one message in [MessageReadResult].

**Campos:**

- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID is the requested message identifier.
- `OK` (`bool`) — tag ``json:"ok"``: OK reports whether the message was marked as read/played.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error describes why the operation failed when OK is false.

#### `type MessageReadParams` (struct)

```go
type MessageReadParams struct {
	// MessageIDs lists the message identifiers to mark as read/played.
	MessageIDs []string `json:"message_ids"`
	// Played marks voice/audio messages as played when true.
	Played *bool `json:"played,omitempty"`
}
```

MessageReadParams configures [MessagesService.MarkRead].

**Campos:**

- `MessageIDs` (`[]string`) — tag ``json:"message_ids"``: MessageIDs lists the message identifiers to mark as read/played.
- `Played` (`*bool`) — tag ``json:"played,omitempty"``: Played marks voice/audio messages as played when true.

#### `type MessageReadResult` (struct)

```go
type MessageReadResult struct {
	// Results holds per-message read results.
	Results []MessageReadItemResult `json:"results,omitempty"`
}
```

MessageReadResult represents the response of POST /messages/read.

**Campos:**

- `Results` (`[]MessageReadItemResult`) — tag ``json:"results,omitempty"``: Results holds per-message read results.

#### `type MessageReceiptSummary` (struct)

```go
type MessageReceiptSummary struct {
	// Delivered is the number of participants who received the message.
	Delivered int `json:"delivered,omitempty"`
	// Read is the number of participants who read the message.
	Read int `json:"read,omitempty"`
}
```

MessageReceiptSummary holds aggregate delivery and read counts on [MessageReceipts].

**Campos:**

- `Delivered` (`int`) — tag ``json:"delivered,omitempty"``: Delivered is the number of participants who received the message.
- `Read` (`int`) — tag ``json:"read,omitempty"``: Read is the number of participants who read the message.

#### `type MessageReceipts` (struct)

```go
type MessageReceipts struct {
	// Summary holds aggregate receipt counts.
	Summary *MessageReceiptSummary `json:"summary,omitempty"`
	// Receipts lists per-participant receipt records.
	Receipts []GroupReceipt `json:"receipts,omitempty"`
	// Source identifies the receipt data source ("memory" or "phone").
	Source string `json:"source,omitempty"`
	// NextCursor is the opaque cursor for the next page, if any.
	NextCursor string `json:"next_cursor,omitempty"`
}
```

MessageReceipts represents the response of GET /messages/{message_id}/receipts.

**Campos:**

- `Summary` (`*MessageReceiptSummary`) — tag ``json:"summary,omitempty"``: Summary holds aggregate receipt counts.
- `Receipts` (`[]GroupReceipt`) — tag ``json:"receipts,omitempty"``: Receipts lists per-participant receipt records.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source identifies the receipt data source ("memory" or "phone").
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque cursor for the next page, if any.

#### `type MessageReceiptsParams` (struct)

```go
type MessageReceiptsParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Status filters receipts by status ("delivered", "read", "played").
	Status string
}
```

MessageReceiptsParams configures [MessagesService.Receipts].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Status` (`string`): Status filters receipts by status ("delivered", "read", "played").

#### `type MessageRef` (struct)

```go
type MessageRef struct {
	// ID is the referenced message identifier.
	ID string `json:"id,omitempty"`
	// Author identifies who sent the referenced message, when known.
	Author *Participant `json:"author,omitempty"`
	// Direction is "in" or "out", when known.
	Direction string `json:"direction,omitempty"`
	// Type is the referenced message content type, when known.
	Type string `json:"type,omitempty"`
	// Preview is a short text summary of the referenced message, when known.
	Preview string `json:"preview,omitempty"`
}
```

MessageRef is a compact reference to another message (poll, event, reaction
target, pin target, or status update).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the referenced message identifier.
- `Author` (`*Participant`) — tag ``json:"author,omitempty"``: Author identifies who sent the referenced message, when known.
- `Direction` (`string`) — tag ``json:"direction,omitempty"``: Direction is "in" or "out", when known.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the referenced message content type, when known.
- `Preview` (`string`) — tag ``json:"preview,omitempty"``: Preview is a short text summary of the referenced message, when known.

#### `type MessageReferral` (struct)

```go
type MessageReferral struct {
	// SourceType is "ad" or "post".
	SourceType string `json:"source_type,omitempty"`
	// SourceID is the Meta ad or post identifier.
	SourceID string `json:"source_id,omitempty"`
	// SourceURL is the ad or post URL.
	SourceURL string `json:"source_url,omitempty"`
	// Headline is the ad headline text.
	Headline string `json:"headline,omitempty"`
	// Body is the ad body text.
	Body string `json:"body,omitempty"`
	// MediaType is "image" or "video".
	MediaType string `json:"media_type,omitempty"`
	// MediaURL is the ad media URL.
	MediaURL string `json:"media_url,omitempty"`
	// ThumbnailURL is the ad thumbnail URL.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	// CTWAClID is the Click-to-WhatsApp click identifier.
	CTWAClID string `json:"ctwa_clid,omitempty"`
	// WelcomeMessage is the prefilled welcome message configured on the ad.
	WelcomeMessage string `json:"welcome_message,omitempty"`
}
```

MessageReferral holds Click-to-WhatsApp ad or post referral metadata on a [Message].

**Campos:**

- `SourceType` (`string`) — tag ``json:"source_type,omitempty"``: SourceType is "ad" or "post".
- `SourceID` (`string`) — tag ``json:"source_id,omitempty"``: SourceID is the Meta ad or post identifier.
- `SourceURL` (`string`) — tag ``json:"source_url,omitempty"``: SourceURL is the ad or post URL.
- `Headline` (`string`) — tag ``json:"headline,omitempty"``: Headline is the ad headline text.
- `Body` (`string`) — tag ``json:"body,omitempty"``: Body is the ad body text.
- `MediaType` (`string`) — tag ``json:"media_type,omitempty"``: MediaType is "image" or "video".
- `MediaURL` (`string`) — tag ``json:"media_url,omitempty"``: MediaURL is the ad media URL.
- `ThumbnailURL` (`string`) — tag ``json:"thumbnail_url,omitempty"``: ThumbnailURL is the ad thumbnail URL.
- `CTWAClID` (`string`) — tag ``json:"ctwa_clid,omitempty"``: CTWAClID is the Click-to-WhatsApp click identifier.
- `WelcomeMessage` (`string`) — tag ``json:"welcome_message,omitempty"``: WelcomeMessage is the prefilled welcome message configured on the ad.

#### `type MessageReloadParams` (struct)

```go
type MessageReloadParams struct {
	// MessageID identifies the message to request again from the phone.
	MessageID string `json:"message_id"`
}
```

MessageReloadParams configures [MessagesService.Reload].

**Campos:**

- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID identifies the message to request again from the phone.

#### `type MessageStatusEventData` (struct)

```go
type MessageStatusEventData struct {
	// Chat is the conversation reference.
	Chat *Chat `json:"chat,omitempty"`
	// Status is the new delivery status (for example, "delivered", "read", "played", "failed").
	Status string `json:"status"`
	// At is the UTC timestamp when the status changed.
	At *time.Time `json:"at,omitempty"`
	// Messages holds the affected message references.
	Messages []MessageRef `json:"messages,omitempty"`
	// Error describes the failure when Status is "failed".
	Error *MessageError `json:"error,omitempty"`
}
```

MessageStatusEventData is the payload for [EventMessageStatus].

**Campos:**

- `Chat` (`*Chat`) — tag ``json:"chat,omitempty"``: Chat is the conversation reference.
- `Status` (`string`) — tag ``json:"status"``: Status is the new delivery status (for example, "delivered", "read", "played", "failed").
- `At` (`*time.Time`) — tag ``json:"at,omitempty"``: At is the UTC timestamp when the status changed.
- `Messages` (`[]MessageRef`) — tag ``json:"messages,omitempty"``: Messages holds the affected message references.
- `Error` (`*MessageError`) — tag ``json:"error,omitempty"``: Error describes the failure when Status is "failed".

#### `type MessageUpdatedEventData` (struct)

```go
type MessageUpdatedEventData struct {
	// Change describes what changed (for example, "edited", "deleted", "media_ready").
	Change string `json:"change"`
	// Message is the updated message.
	Message Message `json:"message"`
	// Chat is the conversation summary.
	Chat *Chat `json:"chat,omitempty"`
}
```

MessageUpdatedEventData is the payload for [EventMessageUpdated].

**Campos:**

- `Change` (`string`) — tag ``json:"change"``: Change describes what changed (for example, "edited", "deleted", "media_ready").
- `Message` (`Message`) — tag ``json:"message"``: Message is the updated message.
- `Chat` (`*Chat`) — tag ``json:"chat,omitempty"``: Chat is the conversation summary.

#### `type MessageUser` (struct)

```go
type MessageUser struct {
	// ID is the access identifier.
	ID string `json:"id,omitempty"`
	// Name is the access display name.
	Name string `json:"name,omitempty"`
}
```

MessageUser identifies the scoped access that sent a message.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the access identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the access display name.

#### `type MessageWarning` (struct)

```go
type MessageWarning struct {
	// Error is the machine-readable warning code.
	Error string `json:"error,omitempty"`
	// Message is the human-readable warning explanation.
	Message string `json:"message,omitempty"`
}
```

MessageWarning holds a non-fatal delivery warning attached to a [Message].

**Campos:**

- `Error` (`string`) — tag ``json:"error,omitempty"``: Error is the machine-readable warning code.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is the human-readable warning explanation.

#### `type MessagesService` (struct)

```go
type MessagesService struct {
	// client is the parent HTTP client.
	client *Client
}
```

MessagesService provides message sending, listing, actions, media download,
delivery receipts, and payment status updates.

**Métodos:**

```go
func (s *MessagesService) Activity(ctx context.Context) (MessageActivity, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `MessageActivity`, `*Response`, `error`

Activity returns message volume activity over the last 24 hours
(GET /messages/activity).

```go
func (s *MessagesService) All(ctx context.Context, params MessageListParams) iter.Seq2[Message, error]
```

- **Parâmetros:** `ctx context.Context`, `params MessageListParams`
- **Retornos:** `iter.Seq2[Message, error]`

All returns an iterator over all messages matching params using cursor
pagination (GET /messages).

```go
func (s *MessagesService) Delete(ctx context.Context, messageID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `messageID string`
- **Retornos:** `*Response`, `error`

Delete deletes a message for everyone (DELETE /messages/{message_id}).

Warning: this permanently deletes a message for recipients and is never
retried automatically.

```go
func (s *MessagesService) DownloadMedia(ctx context.Context, params DownloadMediaParams) (MediaDownload, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params DownloadMediaParams`
- **Retornos:** `MediaDownload`, `*Response`, `error`

DownloadMedia generates a temporary public URL (valid for 48 hours, opening
without authentication) and optional transcription for a message's media
(POST /messages/media). Use [Client.DownloadMediaURL] to fetch the returned
URL without leaking credentials. This operation is never retried automatically.

```go
func (s *MessagesService) Edit(ctx context.Context, params MessageEditParams) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params MessageEditParams`
- **Retornos:** `Message`, `*Response`, `error`

Edit edits a previously sent or scheduled message (PATCH /messages). The
message_id is sent in the JSON body.

Warning: this alters a message visible to real people and is never retried
automatically.

```go
func (s *MessagesService) List(ctx context.Context, params MessageListParams) (Page[Message], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params MessageListParams`
- **Retornos:** `Page[Message]`, `*Response`, `error`

List returns a single cursor-paginated page of messages (GET /messages).

```go
func (s *MessagesService) MarkRead(ctx context.Context, params MessageReadParams) (MessageReadResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params MessageReadParams`
- **Retornos:** `MessageReadResult`, `*Response`, `error`

MarkRead marks one or more messages as read or played (POST /messages/read).
This operation is never retried automatically.

```go
func (s *MessagesService) Pin(ctx context.Context, params MessagePinParams) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params MessagePinParams`
- **Retornos:** `Message`, `*Response`, `error`

Pin pins or unpins a message in a chat (POST /messages/pin). Warning: visible
to real participants and never retried automatically.

```go
func (s *MessagesService) React(ctx context.Context, params MessageReactParams) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params MessageReactParams`
- **Retornos:** `Message`, `*Response`, `error`

React adds or removes an emoji reaction on a message
(POST /messages/reactions). Warning: sends a reaction to real recipients and
is never retried automatically.

```go
func (s *MessagesService) Receipts(ctx context.Context, messageID string, params MessageReceiptsParams) (MessageReceipts, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `messageID string`, `params MessageReceiptsParams`
- **Retornos:** `MessageReceipts`, `*Response`, `error`

Receipts returns per-participant delivery and read receipts for a message
(GET /messages/{message_id}/receipts).

```go
func (s *MessagesService) Reload(ctx context.Context, params MessageReloadParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params MessageReloadParams`
- **Retornos:** `*Response`, `error`

Reload requests a message again from the linked phone (POST /messages/reload).
This operation is never retried automatically.

```go
func (s *MessagesService) Send(ctx context.Context, params SendMessageParams) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params SendMessageParams`
- **Retornos:** `Message`, `*Response`, `error`

Send sends a message of any supported type (POST /messages).

Warning: this delivers messages to real people on WhatsApp and is never
retried automatically after a failure. By default the server queues the
message and returns status "queued"; "queued" does NOT mean sent or
delivered — watch message.sent / message.status events or query GET /messages
to confirm delivery.

```go
func (s *MessagesService) UpdatePaymentStatus(ctx context.Context, params PaymentStatusUpdateParams) (PaymentStatusUpdate, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params PaymentStatusUpdateParams`
- **Retornos:** `PaymentStatusUpdate`, `*Response`, `error`

UpdatePaymentStatus updates the status of a sent payment charge message
(PATCH /messages/payment). The message_id is sent in the JSON body.

Warning: sends a payment status update to real recipients and is never
retried automatically.

#### `type Millies` (named)

```go
type Millies int64
```

Millies represents a non-negative monetary amount expressed in thousandths
of the currency unit (for example, 19990 represents 19.99 BRL), matching the
Orkesio WhatsApp catalog contract where prices are encoded as digit strings.

**Construtores:**

```go
func NewMillies(thousandths int64) (Millies, error)
```

- **Parâmetros:** `thousandths int64`
- **Retornos:** `Millies`, `error`

NewMillies validates and returns a [Millies] value from an integer number of
thousandths. Negative values are rejected.

```go
func ParseMillies(s string) (Millies, error)
```

- **Parâmetros:** `s string`
- **Retornos:** `Millies`, `error`

ParseMillies parses a string of 1 to 18 ASCII digits representing thousandths
of a currency unit (for example, "19990" for 19.99).

**Métodos:**

```go
func (m Millies) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes m as a JSON digit string (for example, "19990").

```go
func (m Millies) String() string
```

- **Retornos:** `string`

String returns the canonical digit-string representation of m.

```go
func (m *Millies) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON digit string (or non-negative JSON integer) into
m without using floating-point arithmetic. Per encoding/json conventions,
JSON null is a no-op and leaves the existing value of *m unchanged.

#### `type Newsletter` (struct)

```go
type Newsletter struct {
	// ID is the newsletter identifier (for example, "120363198765432109@newsletter").
	ID string `json:"id"`
	// Name is the channel name.
	Name string `json:"name,omitempty"`
	// Description is the channel description.
	Description string `json:"description,omitempty"`
	// PictureURL is the channel profile picture URL.
	PictureURL string `json:"picture_url,omitempty"`
	// PicturePreviewURL is the channel preview picture URL.
	PicturePreviewURL string `json:"picture_preview_url,omitempty"`
	// SubscriberCount is the subscriber count, when reported.
	SubscriberCount int `json:"subscriber_count,omitempty"`
	// Verified reports whether the channel is verified by WhatsApp.
	Verified bool `json:"verified,omitempty"`
	// InviteCode is the public invite key for the channel.
	InviteCode string `json:"invite_code,omitempty"`
	// ReactionMode is the configured reaction policy.
	ReactionMode string `json:"reaction_mode,omitempty"`
	// State is the channel lifecycle state.
	State string `json:"state,omitempty"`
	// CreatedAt is the channel creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// Role is the inbox's role in the channel ("owner", "admin", "subscriber").
	Role string `json:"role,omitempty"`
	// Muted reports whether notifications are muted for this channel.
	Muted bool `json:"muted,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Newsletter represents a WhatsApp Channel (newsletter).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the newsletter identifier (for example, "120363198765432109@newsletter").
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the channel name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the channel description.
- `PictureURL` (`string`) — tag ``json:"picture_url,omitempty"``: PictureURL is the channel profile picture URL.
- `PicturePreviewURL` (`string`) — tag ``json:"picture_preview_url,omitempty"``: PicturePreviewURL is the channel preview picture URL.
- `SubscriberCount` (`int`) — tag ``json:"subscriber_count,omitempty"``: SubscriberCount is the subscriber count, when reported.
- `Verified` (`bool`) — tag ``json:"verified,omitempty"``: Verified reports whether the channel is verified by WhatsApp.
- `InviteCode` (`string`) — tag ``json:"invite_code,omitempty"``: InviteCode is the public invite key for the channel.
- `ReactionMode` (`string`) — tag ``json:"reaction_mode,omitempty"``: ReactionMode is the configured reaction policy.
- `State` (`string`) — tag ``json:"state,omitempty"``: State is the channel lifecycle state.
- `CreatedAt` (`*time.Time`) — tag ``json:"created_at,omitempty"``: CreatedAt is the channel creation timestamp.
- `Role` (`string`) — tag ``json:"role,omitempty"``: Role is the inbox's role in the channel ("owner", "admin", "subscriber").
- `Muted` (`bool`) — tag ``json:"muted,omitempty"``: Muted reports whether notifications are muted for this channel.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (n Newsletter) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Newsletter] fields merged with unknown fields preserved in Extra.

```go
func (n *Newsletter) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Newsletter] fields and preserves unknown JSON keys in Extra.

#### `type NewsletterAdminParams` (struct)

```go
type NewsletterAdminParams struct {
	// NewsletterID identifies the channel.
	NewsletterID string `json:"newsletter_id"`
	// UserID identifies the user JID or phone number.
	UserID string `json:"user_id"`
}
```

NewsletterAdminParams configures [NewslettersService.InviteAdmin].

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id"``: NewsletterID identifies the channel.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID identifies the user JID or phone number.

#### `type NewsletterCreateParams` (struct)

```go
type NewsletterCreateParams struct {
	// Name is the channel name.
	Name string `json:"name"`
	// Description is the optional channel description.
	Description string `json:"description,omitempty"`
	// Picture sets an optional channel picture via URL or base64.
	Picture *NewsletterPicture `json:"picture,omitempty"`
}
```

NewsletterCreateParams configures [NewslettersService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the channel name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional channel description.
- `Picture` (`*NewsletterPicture`) — tag ``json:"picture,omitempty"``: Picture sets an optional channel picture via URL or base64.

#### `type NewsletterEditPostParams` (struct)

```go
type NewsletterEditPostParams struct {
	// NewsletterID identifies the channel (sent in the JSON body).
	NewsletterID string `json:"newsletter_id"`
	// MessageID identifies the post to edit (sent in the JSON body).
	MessageID string `json:"message_id"`
	// Text replaces text post content.
	Text string `json:"text,omitempty"`
	// Caption replaces media post caption.
	Caption string `json:"caption,omitempty"`
}
```

NewsletterEditPostParams configures [NewslettersService.EditPost]
(PATCH /newsletters/messages).

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id"``: NewsletterID identifies the channel (sent in the JSON body).
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID identifies the post to edit (sent in the JSON body).
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text replaces text post content.
- `Caption` (`string`) — tag ``json:"caption,omitempty"``: Caption replaces media post caption.

#### `type NewsletterIDParams` (struct)

```go
type NewsletterIDParams struct {
	// NewsletterID identifies the target channel.
	NewsletterID string `json:"newsletter_id"`
}
```

NewsletterIDParams carries a newsletter_id in the JSON body.

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id"``: NewsletterID identifies the target channel.

#### `type NewsletterLiveUpdates` (struct)

```go
type NewsletterLiveUpdates struct {
	// ExpiresIn is the subscription lifetime in seconds.
	ExpiresIn int `json:"expires_in,omitempty"`
}
```

NewsletterLiveUpdates represents the response of
POST /newsletters/{newsletter_id}/live-updates.

**Campos:**

- `ExpiresIn` (`int`) — tag ``json:"expires_in,omitempty"``: ExpiresIn is the subscription lifetime in seconds.

#### `type NewsletterMarkViewedParams` (struct)

```go
type NewsletterMarkViewedParams struct {
	// NewsletterID identifies the channel.
	NewsletterID string `json:"newsletter_id"`
	// ServerIDs lists post server IDs to mark as viewed.
	ServerIDs []int `json:"server_ids"`
}
```

NewsletterMarkViewedParams configures [NewslettersService.MarkPostsViewed].

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id"``: NewsletterID identifies the channel.
- `ServerIDs` (`[]int`) — tag ``json:"server_ids"``: ServerIDs lists post server IDs to mark as viewed.

#### `type NewsletterMessageEventData` (struct)

```go
type NewsletterMessageEventData struct {
	// Message is the newsletter post message.
	Message Message `json:"message"`
	// NewsletterID is the newsletter identifier, when present.
	NewsletterID string `json:"newsletter_id,omitempty"`
}
```

NewsletterMessageEventData is the payload for [EventNewsletterMessage].

**Campos:**

- `Message` (`Message`) — tag ``json:"message"``: Message is the newsletter post message.
- `NewsletterID` (`string`) — tag ``json:"newsletter_id,omitempty"``: NewsletterID is the newsletter identifier, when present.

#### `type NewsletterPicture` (struct)

```go
type NewsletterPicture struct {
	// URL is a public image URL.
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded image payload.
	Base64 string `json:"base64,omitempty"`
}
```

NewsletterPicture supplies a WhatsApp Channel profile picture via URL or base64.

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is a public image URL.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is a base64-encoded image payload.

#### `type NewsletterPost` (struct)

```go
type NewsletterPost struct {
	// ID is the post identifier.
	ID string `json:"id,omitempty"`
	// ServerID is the WhatsApp server post sequence ID.
	ServerID int `json:"server_id,omitempty"`
	// SentAt is the UTC timestamp when the post was published.
	SentAt *time.Time `json:"sent_at,omitempty"`
	// Views is the view count.
	Views int `json:"views,omitempty"`
	// Reactions holds reaction counts keyed by emoji.
	Reactions map[string]int `json:"reactions,omitempty"`
	// Message holds the underlying message object.
	Message *Message `json:"message,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NewsletterPost represents a post in a WhatsApp Channel.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the post identifier.
- `ServerID` (`int`) — tag ``json:"server_id,omitempty"``: ServerID is the WhatsApp server post sequence ID.
- `SentAt` (`*time.Time`) — tag ``json:"sent_at,omitempty"``: SentAt is the UTC timestamp when the post was published.
- `Views` (`int`) — tag ``json:"views,omitempty"``: Views is the view count.
- `Reactions` (`map[string]int`) — tag ``json:"reactions,omitempty"``: Reactions holds reaction counts keyed by emoji.
- `Message` (`*Message`) — tag ``json:"message,omitempty"``: Message holds the underlying message object.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (n NewsletterPost) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [NewsletterPost] fields merged with unknown fields preserved in Extra.

```go
func (n *NewsletterPost) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [NewsletterPost] fields and preserves unknown JSON keys in Extra.

#### `type NewsletterReactPostParams` (struct)

```go
type NewsletterReactPostParams struct {
	// NewsletterID identifies the channel.
	NewsletterID string `json:"newsletter_id"`
	// MessageID identifies the post.
	MessageID string `json:"message_id"`
	// Emoji is the reaction emoji, or empty to remove reaction.
	Emoji string `json:"emoji"`
}
```

NewsletterReactPostParams configures [NewslettersService.ReactToPost].

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id"``: NewsletterID identifies the channel.
- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID identifies the post.
- `Emoji` (`string`) — tag ``json:"emoji"``: Emoji is the reaction emoji, or empty to remove reaction.

#### `type NewsletterSearchParams` (struct)

```go
type NewsletterSearchParams struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search is the required directory search query.
	Search string
}
```

NewsletterSearchParams configures [NewslettersService.Search] and
[NewslettersService.AllSearch].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Search` (`string`): Search is the required directory search query.

#### `type NewsletterTransferOwnerParams` (struct)

```go
type NewsletterTransferOwnerParams struct {
	// NewsletterID identifies the channel.
	NewsletterID string `json:"newsletter_id"`
	// UserID identifies the new owner JID or phone number.
	UserID string `json:"user_id"`
	// StayAdmin keeps the previous owner as an admin when true.
	StayAdmin *bool `json:"stay_admin,omitempty"`
}
```

NewsletterTransferOwnerParams configures [NewslettersService.TransferOwner].

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id"``: NewsletterID identifies the channel.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID identifies the new owner JID or phone number.
- `StayAdmin` (`*bool`) — tag ``json:"stay_admin,omitempty"``: StayAdmin keeps the previous owner as an admin when true.

#### `type NewsletterUpdateParams` (struct)

```go
type NewsletterUpdateParams struct {
	// NewsletterID identifies the channel to update (sent in the JSON body).
	NewsletterID string `json:"newsletter_id"`
	// Name updates the channel name when non-nil.
	Name *string `json:"name,omitempty"`
	// Description updates the channel description when non-nil.
	Description *string `json:"description,omitempty"`
	// Picture updates the channel picture when non-nil.
	Picture *NewsletterPicture `json:"picture,omitempty"`
	// ReactionMode updates allowed reaction mode when non-nil.
	ReactionMode *string `json:"reaction_mode,omitempty"`
	// Muted mutes or unmutes channel notifications when non-nil.
	Muted *bool `json:"muted,omitempty"`
}
```

NewsletterUpdateParams configures [NewslettersService.Update]
(PATCH /newsletters).

Orkesio enforces one_change_per_request on PATCH /newsletters: exactly ONE
mutable field (Name, Description, Picture, ReactionMode, or Muted) may be
set per call. Setting zero or multiple fields fails locally with
[ErrOneChangePerRequest].

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id"``: NewsletterID identifies the channel to update (sent in the JSON body).
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the channel name when non-nil.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the channel description when non-nil.
- `Picture` (`*NewsletterPicture`) — tag ``json:"picture,omitempty"``: Picture updates the channel picture when non-nil.
- `ReactionMode` (`*string`) — tag ``json:"reaction_mode,omitempty"``: ReactionMode updates allowed reaction mode when non-nil.
- `Muted` (`*bool`) — tag ``json:"muted,omitempty"``: Muted mutes or unmutes channel notifications when non-nil.

#### `type NewsletterUpdatedEventData` (struct)

```go
type NewsletterUpdatedEventData struct {
	// NewsletterID is the newsletter identifier.
	NewsletterID string `json:"newsletter_id"`
	// Posts holds updated post reaction/view counters.
	Posts []NewsletterPost `json:"posts,omitempty"`
}
```

NewsletterUpdatedEventData is the payload for [EventNewsletterUpdated].

**Campos:**

- `NewsletterID` (`string`) — tag ``json:"newsletter_id"``: NewsletterID is the newsletter identifier.
- `Posts` (`[]NewsletterPost`) — tag ``json:"posts,omitempty"``: Posts holds updated post reaction/view counters.

#### `type NewslettersService` (struct)

```go
type NewslettersService struct {
	// client is the parent HTTP client.
	client *Client
}
```

NewslettersService manages WhatsApp Channels (newsletters) and their posts
and administrators.

**Métodos:**

```go
func (s *NewslettersService) AcceptAdmin(ctx context.Context, newsletterID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`
- **Retornos:** `*Response`, `error`

AcceptAdmin accepts a newsletter administrator invitation
(POST /newsletters/admins/accept). This operation is never retried
automatically.

```go
func (s *NewslettersService) AllPosts(ctx context.Context, newsletterID string, opts ListOptions) iter.Seq2[NewsletterPost, error]
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`, `opts ListOptions`
- **Retornos:** `iter.Seq2[NewsletterPost, error]`

AllPosts returns an iterator over all posts in a newsletter.

```go
func (s *NewslettersService) AllSearch(ctx context.Context, params NewsletterSearchParams) iter.Seq2[Newsletter, error]
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterSearchParams`
- **Retornos:** `iter.Seq2[Newsletter, error]`

AllSearch returns an iterator over all public newsletters matching params.

```go
func (s *NewslettersService) Create(ctx context.Context, params NewsletterCreateParams) (Newsletter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterCreateParams`
- **Retornos:** `Newsletter`, `*Response`, `error`

Create creates a new WhatsApp Channel (POST /newsletters).
This operation is never retried automatically.

```go
func (s *NewslettersService) Delete(ctx context.Context, newsletterID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`
- **Retornos:** `*Response`, `error`

Delete permanently deletes an owned newsletter
(DELETE /newsletters/{newsletter_id}). Warning: permanently deletes the
channel and is never retried automatically.

```go
func (s *NewslettersService) DeletePost(ctx context.Context, newsletterID, messageID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`, `messageID string`
- **Retornos:** `*Response`, `error`

DeletePost permanently deletes a newsletter post
(DELETE /newsletters/{newsletter_id}/messages/{message_id}). Warning:
deletes the post for all subscribers and is never retried automatically.

```go
func (s *NewslettersService) EditPost(ctx context.Context, params NewsletterEditPostParams) (NewsletterPost, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterEditPostParams`
- **Retornos:** `NewsletterPost`, `*Response`, `error`

EditPost edits a published newsletter post (PATCH /newsletters/messages).
Both newsletter_id and message_id are sent in the JSON body. Warning: updates
content visible to real subscribers and is never retried automatically.

```go
func (s *NewslettersService) Follow(ctx context.Context, newsletterID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`
- **Retornos:** `*Response`, `error`

Follow follows a newsletter (POST /newsletters/follow).
This operation is never retried automatically.

```go
func (s *NewslettersService) Get(ctx context.Context, newsletterID string) (Newsletter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`
- **Retornos:** `Newsletter`, `*Response`, `error`

Get returns details for a single newsletter (GET /newsletters/{newsletter_id}).

```go
func (s *NewslettersService) GetInvite(ctx context.Context, key string) (Newsletter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `Newsletter`, `*Response`, `error`

GetInvite previews a newsletter from its invite key
(GET /newsletter-invites/{key}).

```go
func (s *NewslettersService) InviteAdmin(ctx context.Context, params NewsletterAdminParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterAdminParams`
- **Retornos:** `*Response`, `error`

InviteAdmin invites a user to administer a newsletter
(POST /newsletters/admins). This operation is never retried automatically.

```go
func (s *NewslettersService) List(ctx context.Context) ([]Newsletter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Newsletter`, `*Response`, `error`

List returns all followed and owned newsletters (GET /newsletters).

```go
func (s *NewslettersService) ListPosts(ctx context.Context, newsletterID string, opts ListOptions) (Page[NewsletterPost], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`, `opts ListOptions`
- **Retornos:** `Page[NewsletterPost]`, `*Response`, `error`

ListPosts returns a cursor-paginated page of posts in a newsletter
(GET /newsletters/{newsletter_id}/messages).

```go
func (s *NewslettersService) MarkPostsViewed(ctx context.Context, params NewsletterMarkViewedParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterMarkViewedParams`
- **Retornos:** `*Response`, `error`

MarkPostsViewed marks newsletter posts as viewed
(POST /newsletters/messages/viewed). This operation is never retried
automatically.

```go
func (s *NewslettersService) ReactToPost(ctx context.Context, params NewsletterReactPostParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterReactPostParams`
- **Retornos:** `*Response`, `error`

ReactToPost adds or removes a reaction on a newsletter post
(POST /newsletters/messages/reactions). This operation is never retried
automatically.

```go
func (s *NewslettersService) RemoveAdmin(ctx context.Context, newsletterID, userID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`, `userID string`
- **Retornos:** `*Response`, `error`

RemoveAdmin removes an administrator from a newsletter
(DELETE /newsletters/{newsletter_id}/admins/{user_id}). This operation is
never retried automatically.

```go
func (s *NewslettersService) RevokeAdminInvite(ctx context.Context, newsletterID, userID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`, `userID string`
- **Retornos:** `*Response`, `error`

RevokeAdminInvite cancels a pending administrator invitation
(DELETE /newsletters/{newsletter_id}/admin-invites/{user_id}). This operation
is never retried automatically.

```go
func (s *NewslettersService) Search(ctx context.Context, params NewsletterSearchParams) (Page[Newsletter], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterSearchParams`
- **Retornos:** `Page[Newsletter]`, `*Response`, `error`

Search searches public WhatsApp Channels (GET /newsletter-directory).

```go
func (s *NewslettersService) SubscribeLiveUpdates(ctx context.Context, newsletterID string) (NewsletterLiveUpdates, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`
- **Retornos:** `NewsletterLiveUpdates`, `*Response`, `error`

SubscribeLiveUpdates subscribes to live view/reaction count updates for a
newsletter (POST /newsletters/{newsletter_id}/live-updates). Note: this is
one of the three Orkesio POST/PATCH routes that place the ID in the URL path.
This operation is never retried automatically.

```go
func (s *NewslettersService) TransferOwner(ctx context.Context, params NewsletterTransferOwnerParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterTransferOwnerParams`
- **Retornos:** `*Response`, `error`

TransferOwner transfers newsletter ownership to another user
(POST /newsletters/owner). Warning: transfers channel ownership and is never
retried automatically.

```go
func (s *NewslettersService) Unfollow(ctx context.Context, newsletterID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `newsletterID string`
- **Retornos:** `*Response`, `error`

Unfollow stops following a newsletter
(DELETE /newsletters/{newsletter_id}/follow). This operation is never retried
automatically.

```go
func (s *NewslettersService) Update(ctx context.Context, params NewsletterUpdateParams) (Newsletter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NewsletterUpdateParams`
- **Retornos:** `Newsletter`, `*Response`, `error`

Update updates a single field of a newsletter (PATCH /newsletters). The
newsletter_id is sent in the JSON body. Setting zero or more than one
mutable field fails locally with [ErrOneChangePerRequest] before any HTTP
call. This operation is never retried automatically.

#### `type NumberCheckResult` (struct)

```go
type NumberCheckResult struct {
	// Query is the original queried phone number.
	Query string `json:"query,omitempty"`
	// ID is the resolved WhatsApp JID or group ID to use when sending.
	ID string `json:"id,omitempty"`
	// JID is an alias for the resolved WhatsApp JID when returned by older responses.
	JID string `json:"jid,omitempty"`
	// LID is the contact WhatsApp linked identifier, when known.
	LID string `json:"lid,omitempty"`
	// OnWhatsApp reports whether the number is registered on WhatsApp or the group exists.
	OnWhatsApp bool `json:"on_whatsapp"`
	// Exists reports whether the number is registered on WhatsApp (compatibility field).
	Exists bool `json:"exists,omitempty"`
	// VerifiedName is the verified WhatsApp Business name, when present.
	VerifiedName string `json:"verified_name,omitempty"`
	// GroupName is the group name for queried group IDs.
	GroupName string `json:"group_name,omitempty"`
	// Username is the WhatsApp @username, when available.
	Username string `json:"username,omitempty"`
	// About is the contact profile status text (only when include=["about"]).
	About string `json:"about,omitempty"`
	// Error explains why the number is not on WhatsApp or could not be checked.
	Error string `json:"error,omitempty"`
	// Raw preserves any extra fields returned for this number.
	Raw json.RawMessage `json:"-"`
}
```

NumberCheckResult represents one verified number entry from POST /numbers/check.

**Campos:**

- `Query` (`string`) — tag ``json:"query,omitempty"``: Query is the original queried phone number.
- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the resolved WhatsApp JID or group ID to use when sending.
- `JID` (`string`) — tag ``json:"jid,omitempty"``: JID is an alias for the resolved WhatsApp JID when returned by older responses.
- `LID` (`string`) — tag ``json:"lid,omitempty"``: LID is the contact WhatsApp linked identifier, when known.
- `OnWhatsApp` (`bool`) — tag ``json:"on_whatsapp"``: OnWhatsApp reports whether the number is registered on WhatsApp or the group exists.
- `Exists` (`bool`) — tag ``json:"exists,omitempty"``: Exists reports whether the number is registered on WhatsApp (compatibility field).
- `VerifiedName` (`string`) — tag ``json:"verified_name,omitempty"``: VerifiedName is the verified WhatsApp Business name, when present.
- `GroupName` (`string`) — tag ``json:"group_name,omitempty"``: GroupName is the group name for queried group IDs.
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the WhatsApp @username, when available.
- `About` (`string`) — tag ``json:"about,omitempty"``: About is the contact profile status text (only when include=["about"]).
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error explains why the number is not on WhatsApp or could not be checked.
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw preserves any extra fields returned for this number.

#### `type NumbersCheckParams` (struct)

```go
type NumbersCheckParams struct {
	// Numbers lists the phone numbers to verify.
	Numbers []string `json:"numbers"`
	// Include requests additional profile details when supported.
	Include []string `json:"include,omitempty"`
}
```

NumbersCheckParams configures [NumbersService.Check].

**Campos:**

- `Numbers` (`[]string`) — tag ``json:"numbers"``: Numbers lists the phone numbers to verify.
- `Include` (`[]string`) — tag ``json:"include,omitempty"``: Include requests additional profile details when supported.

#### `type NumbersService` (struct)

```go
type NumbersService struct {
	// client is the parent HTTP client.
	client *Client
}
```

NumbersService verifies phone numbers on WhatsApp.

**Métodos:**

```go
func (s *NumbersService) Check(ctx context.Context, params NumbersCheckParams) ([]NumberCheckResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params NumbersCheckParams`
- **Retornos:** `[]NumberCheckResult`, `*Response`, `error`

Check verifies whether the supplied phone numbers are registered on WhatsApp
(POST /numbers/check). This operation is never retried automatically.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client] created by [NewClient] or [NewClientFromEnv].

**Construtores:**

```go
func WithAdminToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithAdminToken sets the server administrator token sent exclusively in the
"admintoken" header on administrative endpoints.

```go
func WithBaseURL(rawURL string) Option
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `Option`

WithBaseURL sets the required Orkesio server URL (for example,
"https://example.orkesio.dev"). Only HTTPS URLs are accepted, except for
loopback addresses (localhost, 127.0.0.0/8, ::1), where HTTP is allowed for
local tests. Userinfo, query strings, and fragments are rejected.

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
invalid header names or values as well as Authentication and transport
headers (Authorization, token, inboxid, admintoken, Host, Content-Length).

```go
func WithInboxID(id string) Option
```

- **Parâmetros:** `id string`
- **Retornos:** `Option`

WithInboxID sets the target inbox identifier sent in the "inboxid" header on
inbox-scoped endpoints.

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

WithRetry configures the [RetryPolicy] used for transient failures on safe
read-only requests. Write methods (POST, PUT, PATCH, DELETE) never retry
automatically.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the per-attempt timeout covering request transmission and
response body reading.

```go
func WithToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithToken sets the inbox token (main token or scoped access token) sent in
the "token" header on inbox and token-scoped endpoints.

```go
func WithUserAgent(ua string) Option
```

- **Parâmetros:** `ua string`
- **Retornos:** `Option`

WithUserAgent overrides the default User-Agent header ("orkesio-go/<Version>").

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"next_cursor,omitempty"`
	// Total holds the total matching item count when returned by the endpoint
	// (for example, when total=true on GET /chats, GET /leads, GET /contacts/list,
	// or on GET /groups).
	Total *int `json:"total,omitempty"`
	// TotalCapped reports whether Total was capped at the server maximum.
	TotalCapped bool `json:"total_capped,omitempty"`
}
```

Page holds a single page of items returned by a cursor-paginated list
endpoint.

**Campos:**

- `Items` (`[]T`) — tag ``json:"items"``: Items contains the resources returned in this page.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitempty"``: NextCursor is the opaque cursor to request the next page, or empty when no
- `Total` (`*int`) — tag ``json:"total,omitempty"``: Total holds the total matching item count when returned by the endpoint
- `TotalCapped` (`bool`) — tag ``json:"total_capped,omitempty"``: TotalCapped reports whether Total was capped at the server maximum.

#### `type Participant` (struct)

```go
type Participant struct {
	// ID is the participant identifier (phone JID or LID).
	ID string `json:"id,omitempty"`
	// Phone is the participant phone number, when available.
	Phone string `json:"phone,omitempty"`
	// Username is the participant @username, when available.
	Username string `json:"username,omitempty"`
	// LID is the WhatsApp linked identifier, when available.
	LID string `json:"lid,omitempty"`
	// Name is the participant display name.
	Name string `json:"name,omitempty"`
	// PictureURL is the participant profile picture URL, when available.
	PictureURL string `json:"picture_url,omitempty"`
}
```

Participant identifies a WhatsApp participant (author, owner, or actor).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the participant identifier (phone JID or LID).
- `Phone` (`string`) — tag ``json:"phone,omitempty"``: Phone is the participant phone number, when available.
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the participant @username, when available.
- `LID` (`string`) — tag ``json:"lid,omitempty"``: LID is the WhatsApp linked identifier, when available.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the participant display name.
- `PictureURL` (`string`) — tag ``json:"picture_url,omitempty"``: PictureURL is the participant profile picture URL, when available.

#### `type PaymentStatusUpdate` (struct)

```go
type PaymentStatusUpdate struct {
	// MessageID is the updated payment message ID.
	MessageID string `json:"message_id,omitempty"`
	// Status is the new payment status.
	Status string `json:"status,omitempty"`
	// Paid reports whether the charge is marked paid.
	Paid bool `json:"paid,omitempty"`
	// ReferenceID is the payment reference ID.
	ReferenceID string `json:"reference_id,omitempty"`
	// UpdateMessageID is the ID of the status update message sent to the chat.
	UpdateMessageID string `json:"update_message_id,omitempty"`
}
```

PaymentStatusUpdate represents the response of PATCH /messages/payment.

**Campos:**

- `MessageID` (`string`) — tag ``json:"message_id,omitempty"``: MessageID is the updated payment message ID.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the new payment status.
- `Paid` (`bool`) — tag ``json:"paid,omitempty"``: Paid reports whether the charge is marked paid.
- `ReferenceID` (`string`) — tag ``json:"reference_id,omitempty"``: ReferenceID is the payment reference ID.
- `UpdateMessageID` (`string`) — tag ``json:"update_message_id,omitempty"``: UpdateMessageID is the ID of the status update message sent to the chat.

#### `type PaymentStatusUpdateParams` (struct)

```go
type PaymentStatusUpdateParams struct {
	// MessageID identifies the payment message (sent in the JSON body).
	MessageID string `json:"message_id"`
	// Status sets the updated payment status.
	Status string `json:"status,omitempty"`
	// Paid marks the charge as paid when non-nil.
	Paid *bool `json:"paid,omitempty"`
	// Note attaches an optional status note.
	Note string `json:"note,omitempty"`
}
```

PaymentStatusUpdateParams configures [MessagesService.UpdatePaymentStatus].

**Campos:**

- `MessageID` (`string`) — tag ``json:"message_id"``: MessageID identifies the payment message (sent in the JSON body).
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status sets the updated payment status.
- `Paid` (`*bool`) — tag ``json:"paid,omitempty"``: Paid marks the charge as paid when non-nil.
- `Note` (`string`) — tag ``json:"note,omitempty"``: Note attaches an optional status note.

#### `type PollResultOption` (struct)

```go
type PollResultOption struct {
	// Name is the poll option text.
	Name string `json:"name"`
	// Count is the number of votes for this option.
	Count int `json:"count"`
}
```

PollResultOption holds the vote count for one option in [PollResults].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the poll option text.
- `Count` (`int`) — tag ``json:"count"``: Count is the number of votes for this option.

#### `type PollResults` (struct)

```go
type PollResults struct {
	// Options lists each poll option with its current vote count.
	Options []PollResultOption `json:"options,omitempty"`
	// MyVote lists the option names selected by the inbox account.
	MyVote []string `json:"my_vote,omitempty"`
}
```

PollResults holds live poll vote tallies on [Message.Results].

**Campos:**

- `Options` (`[]PollResultOption`) — tag ``json:"options,omitempty"``: Options lists each poll option with its current vote count.
- `MyVote` (`[]string`) — tag ``json:"my_vote,omitempty"``: MyVote lists the option names selected by the inbox account.

#### `type ProfilePicture` (struct)

```go
type ProfilePicture struct {
	// URL is a public HTTP(S) image URL.
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded image payload (data URI is also accepted).
	Base64 string `json:"base64,omitempty"`
	// Remove encodes this field as JSON null to remove the profile picture.
	Remove bool `json:"-"`
}
```

ProfilePicture supplies a new WhatsApp profile picture (via URL or Base64)
or removes the current picture when Remove is true (encoded as JSON null).

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is a public HTTP(S) image URL.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is a base64-encoded image payload (data URI is also accepted).
- `Remove` (`bool`) — tag ``json:"-"``: Remove encodes this field as JSON null to remove the profile picture.

**Métodos:**

```go
func (p ProfilePicture) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes p as JSON null when Remove is true, or as an object with
url/base64 otherwise.

#### `type ProfileService` (struct)

```go
type ProfileService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ProfileService provides WhatsApp profile update operations.

**Métodos:**

```go
func (s *ProfileService) Update(ctx context.Context, params InboxProfileUpdateParams) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params InboxProfileUpdateParams`
- **Retornos:** `Inbox`, `*Response`, `error`

Update updates the WhatsApp profile name, picture, about text, or @username
(PATCH /inbox/profile). This operation is never retried automatically.

#### `type ProxyConfig` (struct)

```go
type ProxyConfig struct {
	// Mode is the configured proxy mode.
	Mode string `json:"mode,omitempty"`
	// EffectiveMode is the currently active proxy mode.
	EffectiveMode string `json:"effective_mode,omitempty"`
	// EffectiveDetail describes the active proxy route ("managed_pool", "internal_route", or "relay").
	EffectiveDetail string `json:"effective_detail,omitempty"`
	// URL is the custom proxy URL (may contain credentials), when configured.
	URL Secret `json:"url,omitzero"`
	// Fallback specifies what happens if a custom proxy fails ("internal", "never", or a fallback proxy URL).
	Fallback Secret `json:"fallback,omitzero"`
	// LastTestAt is the timestamp of the last proxy connectivity test.
	LastTestAt string `json:"last_test_at,omitempty"`
	// LastTestError holds the error from the last proxy test, if any.
	LastTestError string `json:"last_test_error,omitempty"`
	// Country is the configured residential proxy country code.
	Country string `json:"country,omitempty"`
	// State is the configured residential proxy state code.
	State string `json:"state,omitempty"`
	// City is the configured residential proxy city name.
	City string `json:"city,omitempty"`
	// Reconnecting reports whether the inbox is reconnecting after a proxy update.
	Reconnecting bool `json:"reconnecting,omitempty"`
	// FallbackState holds the runtime fallback state object.
	FallbackState *ProxyFallbackState `json:"fallback_state,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProxyConfig represents the inbox proxy configuration (GET/PATCH /inbox/proxy).

**Campos:**

- `Mode` (`string`) — tag ``json:"mode,omitempty"``: Mode is the configured proxy mode.
- `EffectiveMode` (`string`) — tag ``json:"effective_mode,omitempty"``: EffectiveMode is the currently active proxy mode.
- `EffectiveDetail` (`string`) — tag ``json:"effective_detail,omitempty"``: EffectiveDetail describes the active proxy route ("managed_pool", "internal_route", or "relay").
- `URL` (`Secret`) — tag ``json:"url,omitzero"``: URL is the custom proxy URL (may contain credentials), when configured.
- `Fallback` (`Secret`) — tag ``json:"fallback,omitzero"``: Fallback specifies what happens if a custom proxy fails ("internal", "never", or a fallback proxy URL).
- `LastTestAt` (`string`) — tag ``json:"last_test_at,omitempty"``: LastTestAt is the timestamp of the last proxy connectivity test.
- `LastTestError` (`string`) — tag ``json:"last_test_error,omitempty"``: LastTestError holds the error from the last proxy test, if any.
- `Country` (`string`) — tag ``json:"country,omitempty"``: Country is the configured residential proxy country code.
- `State` (`string`) — tag ``json:"state,omitempty"``: State is the configured residential proxy state code.
- `City` (`string`) — tag ``json:"city,omitempty"``: City is the configured residential proxy city name.
- `Reconnecting` (`bool`) — tag ``json:"reconnecting,omitempty"``: Reconnecting reports whether the inbox is reconnecting after a proxy update.
- `FallbackState` (`*ProxyFallbackState`) — tag ``json:"fallback_state,omitempty"``: FallbackState holds the runtime fallback state object.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p ProxyConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ProxyConfig] fields merged with unknown fields preserved in Extra.

```go
func (p *ProxyConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ProxyConfig] fields and preserves unknown JSON keys in Extra.

#### `type ProxyFallbackState` (struct)

```go
type ProxyFallbackState struct {
	// Active reports whether the inbox is currently operating in fallback mode.
	Active bool `json:"active,omitempty"`
	// Reason describes why fallback was activated.
	Reason string `json:"reason,omitempty"`
	// ActiveSince is the UTC timestamp when fallback became active.
	ActiveSince string `json:"active_since,omitempty"`
}
```

ProxyFallbackState describes an active proxy fallback state on [ProxyConfig].

**Campos:**

- `Active` (`bool`) — tag ``json:"active,omitempty"``: Active reports whether the inbox is currently operating in fallback mode.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason describes why fallback was activated.
- `ActiveSince` (`string`) — tag ``json:"active_since,omitempty"``: ActiveSince is the UTC timestamp when fallback became active.

#### `type ProxyRegionCities` (struct)

```go
type ProxyRegionCities struct {
	// Country is the queried country code.
	Country string `json:"country,omitempty"`
	// State is the queried state code.
	State string `json:"state,omitempty"`
	// Cities holds the list of available cities.
	Cities []ProxyRegionCity `json:"cities,omitempty"`
}
```

ProxyRegionCities represents the response of GET /proxy-regions/cities.

**Campos:**

- `Country` (`string`) — tag ``json:"country,omitempty"``: Country is the queried country code.
- `State` (`string`) — tag ``json:"state,omitempty"``: State is the queried state code.
- `Cities` (`[]ProxyRegionCity`) — tag ``json:"cities,omitempty"``: Cities holds the list of available cities.

#### `type ProxyRegionCitiesParams` (struct)

```go
type ProxyRegionCitiesParams struct {
	// Country filters cities by country code.
	Country string
	// State filters cities by state code.
	State string
	// Search filters cities by search term.
	Search string
}
```

ProxyRegionCitiesParams configures [ProxyService.ListCities].

**Campos:**

- `Country` (`string`): Country filters cities by country code.
- `State` (`string`): State filters cities by state code.
- `Search` (`string`): Search filters cities by search term.

#### `type ProxyRegionCity` (struct)

```go
type ProxyRegionCity struct {
	// Value is the city code sent in proxy.city.
	Value string `json:"value,omitempty"`
	// Label is the display name of the city.
	Label string `json:"label,omitempty"`
	// State is the optional state code sent in proxy.state.
	State string `json:"state,omitempty"`
	// StateLabel is the display name of the state, when available.
	StateLabel string `json:"state_label,omitempty"`
	// RawCity is the diagnostic raw city identifier (do not send; use Value).
	RawCity string `json:"raw_city,omitempty"`
}
```

ProxyRegionCity represents one available residential proxy city.

**Campos:**

- `Value` (`string`) — tag ``json:"value,omitempty"``: Value is the city code sent in proxy.city.
- `Label` (`string`) — tag ``json:"label,omitempty"``: Label is the display name of the city.
- `State` (`string`) — tag ``json:"state,omitempty"``: State is the optional state code sent in proxy.state.
- `StateLabel` (`string`) — tag ``json:"state_label,omitempty"``: StateLabel is the display name of the state, when available.
- `RawCity` (`string`) — tag ``json:"raw_city,omitempty"``: RawCity is the diagnostic raw city identifier (do not send; use Value).

#### `type ProxyRegionCountry` (struct)

```go
type ProxyRegionCountry struct {
	// Value is the lowercase ISO alpha-2 country code sent in proxy.country.
	Value string `json:"value,omitempty"`
	// Label is the display name of the country.
	Label string `json:"label,omitempty"`
}
```

ProxyRegionCountry represents one available residential proxy country.

**Campos:**

- `Value` (`string`) — tag ``json:"value,omitempty"``: Value is the lowercase ISO alpha-2 country code sent in proxy.country.
- `Label` (`string`) — tag ``json:"label,omitempty"``: Label is the display name of the country.

#### `type ProxyRegionParams` (struct)

```go
type ProxyRegionParams struct {
	// Country is the lowercase ISO alpha-2 country code.
	Country string `json:"country"`
	// State is the optional state code within Country.
	State string `json:"state,omitempty"`
	// City is the city identifier returned by [ProxyService.ListCities].
	City string `json:"city"`
}
```

ProxyRegionParams selects a residential proxy region when creating or
connecting an inbox.

**Campos:**

- `Country` (`string`) — tag ``json:"country"``: Country is the lowercase ISO alpha-2 country code.
- `State` (`string`) — tag ``json:"state,omitempty"``: State is the optional state code within Country.
- `City` (`string`) — tag ``json:"city"``: City is the city identifier returned by [ProxyService.ListCities].

#### `type ProxyService` (struct)

```go
type ProxyService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ProxyService provides inbox proxy configuration and public proxy region
listing operations.

**Métodos:**

```go
func (s *ProxyService) Get(ctx context.Context) (ProxyConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ProxyConfig`, `*Response`, `error`

Get returns the current proxy configuration for the inbox (GET /inbox/proxy).

```go
func (s *ProxyService) ListCities(ctx context.Context, params ProxyRegionCitiesParams) (ProxyRegionCities, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ProxyRegionCitiesParams`
- **Retornos:** `ProxyRegionCities`, `*Response`, `error`

ListCities lists available residential proxy cities
(GET /proxy-regions/cities). Public endpoint: no authentication headers are
sent. Rate limited to 120 requests/minute per IP.

```go
func (s *ProxyService) ListCountries(ctx context.Context) ([]ProxyRegionCountry, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]ProxyRegionCountry`, `*Response`, `error`

ListCountries lists available residential proxy countries
(GET /proxy-regions/countries). Public endpoint: no authentication headers
are sent. Rate limited to 120 requests/minute per IP.

```go
func (s *ProxyService) Update(ctx context.Context, params ProxyUpdateParams) (ProxyConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ProxyUpdateParams`
- **Retornos:** `ProxyConfig`, `*Response`, `error`

Update updates the inbox proxy configuration (PATCH /inbox/proxy).
This operation is never retried automatically.

#### `type ProxyUpdateParams` (struct)

```go
type ProxyUpdateParams struct {
	// Mode selects the proxy mode when non-nil.
	Mode *string `json:"mode,omitempty"`
	// URL sets a custom proxy URL (may contain credentials) when non-nil.
	URL *Secret `json:"url,omitzero"`
	// Fallback configures fallback behavior when non-nil.
	Fallback *bool `json:"fallback,omitempty"`
	// ConfirmNoProxy confirms disabling proxy protection when non-nil.
	ConfirmNoProxy *bool `json:"confirm_no_proxy,omitempty"`
	// RotateNow forces an immediate IP rotation when non-nil.
	RotateNow *bool `json:"rotate_now,omitempty"`
	// Country selects the residential proxy country code when non-nil.
	Country *string `json:"country,omitempty"`
	// State selects the residential proxy state code when non-nil.
	State *string `json:"state,omitempty"`
	// City selects the residential proxy city name when non-nil.
	City *string `json:"city,omitempty"`
}
```

ProxyUpdateParams configures [ProxyService.Update].

**Campos:**

- `Mode` (`*string`) — tag ``json:"mode,omitempty"``: Mode selects the proxy mode when non-nil.
- `URL` (`*Secret`) — tag ``json:"url,omitzero"``: URL sets a custom proxy URL (may contain credentials) when non-nil.
- `Fallback` (`*bool`) — tag ``json:"fallback,omitempty"``: Fallback configures fallback behavior when non-nil.
- `ConfirmNoProxy` (`*bool`) — tag ``json:"confirm_no_proxy,omitempty"``: ConfirmNoProxy confirms disabling proxy protection when non-nil.
- `RotateNow` (`*bool`) — tag ``json:"rotate_now,omitempty"``: RotateNow forces an immediate IP rotation when non-nil.
- `Country` (`*string`) — tag ``json:"country,omitempty"``: Country selects the residential proxy country code when non-nil.
- `State` (`*string`) — tag ``json:"state,omitempty"``: State selects the residential proxy state code when non-nil.
- `City` (`*string`) — tag ``json:"city,omitempty"``: City selects the residential proxy city name when non-nil.

#### `type QueueClearResult` (struct)

```go
type QueueClearResult struct {
	// Canceled is the number of queued messages canceled.
	Canceled int `json:"canceled,omitempty"`
}
```

QueueClearResult represents the response of DELETE /messages/queue.

**Campos:**

- `Canceled` (`int`) — tag ``json:"canceled,omitempty"``: Canceled is the number of queued messages canceled.

#### `type QueueService` (struct)

```go
type QueueService struct {
	// client is the parent HTTP client.
	client *Client
}
```

QueueService inspects, clears, and configures the per-inbox outgoing message
send queue.

**Métodos:**

```go
func (s *QueueService) Clear(ctx context.Context) (QueueClearResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `QueueClearResult`, `*Response`, `error`

Clear cancels all pending messages in the inbox send queue
(DELETE /messages/queue). Warning: discards queued messages and is never
retried automatically.

```go
func (s *QueueService) Get(ctx context.Context) (SendQueue, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `SendQueue`, `*Response`, `error`

Get returns the current state of the inbox send queue (GET /messages/queue).

```go
func (s *QueueService) Settings(ctx context.Context) (QueueSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `QueueSettings`, `*Response`, `error`

Settings returns the send queue delay interval settings
(GET /messages/queue/settings).

```go
func (s *QueueService) UpdateSettings(ctx context.Context, params QueueSettings) (QueueSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params QueueSettings`
- **Retornos:** `QueueSettings`, `*Response`, `error`

UpdateSettings updates the send queue delay interval settings
(PATCH /messages/queue/settings). This operation is never retried automatically.

#### `type QueueSettings` (struct)

```go
type QueueSettings struct {
	// DelayMinSeconds is the minimum wait between consecutive messages.
	DelayMinSeconds *int `json:"delay_min_seconds,omitempty"`
	// DelayMaxSeconds is the maximum wait between consecutive messages.
	DelayMaxSeconds *int `json:"delay_max_seconds,omitempty"`
}
```

QueueSettings represents the send delay interval settings
(GET/PATCH /messages/queue/settings).

**Campos:**

- `DelayMinSeconds` (`*int`) — tag ``json:"delay_min_seconds,omitempty"``: DelayMinSeconds is the minimum wait between consecutive messages.
- `DelayMaxSeconds` (`*int`) — tag ``json:"delay_max_seconds,omitempty"``: DelayMaxSeconds is the maximum wait between consecutive messages.

#### `type QuickReply` (struct)

```go
type QuickReply struct {
	// ID is the quick reply identifier.
	ID string `json:"id"`
	// Shortcut is the trigger shortcut text.
	Shortcut string `json:"shortcut"`
	// OnWhatsApp reports whether the reply is synced with WhatsApp Business.
	OnWhatsApp bool `json:"on_whatsapp,omitempty"`
	// Message holds the reply message payload.
	Message *ReplyMessage `json:"message,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

QuickReply represents a saved quick reply template.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the quick reply identifier.
- `Shortcut` (`string`) — tag ``json:"shortcut"``: Shortcut is the trigger shortcut text.
- `OnWhatsApp` (`bool`) — tag ``json:"on_whatsapp,omitempty"``: OnWhatsApp reports whether the reply is synced with WhatsApp Business.
- `Message` (`*ReplyMessage`) — tag ``json:"message,omitempty"``: Message holds the reply message payload.
- `CreatedAt` (`*time.Time`) — tag ``json:"created_at,omitempty"``: CreatedAt is the creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updated_at,omitempty"``: UpdatedAt is the last update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (q QuickReply) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [QuickReply] fields merged with unknown fields preserved in Extra.

```go
func (q *QuickReply) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [QuickReply] fields and preserves unknown JSON keys in Extra.

#### `type QuotedMessage` (struct)

```go
type QuotedMessage struct {
	// ID is the channel identifier of the quoted message.
	ID string `json:"id,omitempty"`
	// Author identifies who wrote the quoted message.
	Author *Author `json:"author,omitempty"`
	// Direction is "in" or "out".
	Direction string `json:"direction,omitempty"`
	// Type is the quoted message type.
	Type string `json:"type,omitempty"`
	// Preview is a short text summary of the quoted message.
	Preview string `json:"preview,omitempty"`
}
```

QuotedMessage summarizes the message replied to by a [Message].

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the channel identifier of the quoted message.
- `Author` (`*Author`) — tag ``json:"author,omitempty"``: Author identifies who wrote the quoted message.
- `Direction` (`string`) — tag ``json:"direction,omitempty"``: Direction is "in" or "out".
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the quoted message type.
- `Preview` (`string`) — tag ``json:"preview,omitempty"``: Preview is a short text summary of the quoted message.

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

#### `type RepliesService` (struct)

```go
type RepliesService struct {
	// client is the parent HTTP client.
	client *Client
}
```

RepliesService manages Orkesio quick replies (/replies).

**Métodos:**

```go
func (s *RepliesService) All(ctx context.Context, opts ListOptions) iter.Seq2[QuickReply, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[QuickReply, error]`

All returns an iterator over all quick replies (GET /replies).

```go
func (s *RepliesService) Create(ctx context.Context, params ReplyCreateParams) (QuickReply, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ReplyCreateParams`
- **Retornos:** `QuickReply`, `*Response`, `error`

Create creates a new quick reply (POST /replies).
This operation is never retried automatically.

```go
func (s *RepliesService) Delete(ctx context.Context, replyID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `replyID string`
- **Retornos:** `*Response`, `error`

Delete removes a quick reply (DELETE /replies/{reply_id}).
Warning: deletes the quick reply and is never retried automatically.

```go
func (s *RepliesService) Get(ctx context.Context, replyID string) (QuickReply, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `replyID string`
- **Retornos:** `QuickReply`, `*Response`, `error`

Get returns a single quick reply by ID (GET /replies/{reply_id}).

```go
func (s *RepliesService) List(ctx context.Context, opts ListOptions) (Page[QuickReply], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[QuickReply]`, `*Response`, `error`

List returns a cursor-paginated page of quick replies (GET /replies).

```go
func (s *RepliesService) Update(ctx context.Context, params ReplyUpdateParams) (QuickReply, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ReplyUpdateParams`
- **Retornos:** `QuickReply`, `*Response`, `error`

Update edits a quick reply (PATCH /replies). The reply_id is sent in the
JSON body. This operation is never retried automatically.

#### `type ReplyCreateParams` (struct)

```go
type ReplyCreateParams struct {
	// Shortcut is the trigger shortcut text.
	Shortcut string `json:"shortcut"`
	// OnWhatsApp syncs with WhatsApp Business when true.
	OnWhatsApp *bool `json:"on_whatsapp,omitempty"`
	// Message holds the reply message payload.
	Message *ReplyMessage `json:"message"`
}
```

ReplyCreateParams configures [RepliesService.Create].

**Campos:**

- `Shortcut` (`string`) — tag ``json:"shortcut"``: Shortcut is the trigger shortcut text.
- `OnWhatsApp` (`*bool`) — tag ``json:"on_whatsapp,omitempty"``: OnWhatsApp syncs with WhatsApp Business when true.
- `Message` (`*ReplyMessage`) — tag ``json:"message"``: Message holds the reply message payload.

#### `type ReplyMessage` (struct)

```go
type ReplyMessage struct {
	// Type is the message content type ("text", "image", "video", "audio",
	// "voice", "document", "location", "contacts", "poll", "buttons", "list",
	// or "payment").
	Type string `json:"type"`
	// Text is the message text, caption, or poll question.
	Text string `json:"text,omitempty"`
	// LinkPreview enables or disables automatic link previews on text messages.
	LinkPreview *bool `json:"link_preview,omitempty"`
	// LinkPreviewTitle sets a custom link preview title.
	LinkPreviewTitle string `json:"link_preview_title,omitempty"`
	// LinkPreviewDescription sets a custom link preview description.
	LinkPreviewDescription string `json:"link_preview_description,omitempty"`
	// LinkPreviewImageURL sets a custom link preview image URL.
	LinkPreviewImageURL string `json:"link_preview_image_url,omitempty"`
	// LinkPreviewLarge requests a large link preview card when true.
	LinkPreviewLarge *bool `json:"link_preview_large,omitempty"`
	// URL is a public media URL.
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded media payload.
	Base64 string `json:"base64,omitempty"`
	// MimeType specifies the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Filename specifies the filename for document replies.
	Filename string `json:"filename,omitempty"`
	// Thumbnail supplies a custom base64 thumbnail for media.
	Thumbnail string `json:"thumbnail,omitempty"`
	// ViewOnce sends image, video, or voice as view-once.
	ViewOnce *bool `json:"view_once,omitempty"`
	// HD sends image or video in high definition when true.
	HD *bool `json:"hd,omitempty"`
	// Animated sends video as an animated GIF when true.
	Animated *bool `json:"animated,omitempty"`
	// Latitude sets location latitude.
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude sets location longitude.
	Longitude *float64 `json:"longitude,omitempty"`
	// Name sets the location name.
	Name string `json:"name,omitempty"`
	// Address sets the location street address.
	Address string `json:"address,omitempty"`
	// Contacts holds contact card entries for "contacts" replies.
	Contacts []SendContactCard `json:"contacts,omitempty"`
	// Choices holds poll, button, or list choices.
	Choices []MessageChoice `json:"choices,omitempty"`
	// SelectableCount sets maximum selectable choices in a poll.
	SelectableCount *int `json:"selectable_count,omitempty"`
	// Footer sets the footer text for interactive replies.
	Footer string `json:"footer,omitempty"`
	// ButtonText sets the button label for list replies.
	ButtonText string `json:"button_text,omitempty"`
	// Legacy sends buttons/lists using legacy format when true.
	Legacy *bool `json:"legacy,omitempty"`
	// SendPayment holds flat billing fields when Type is "payment".
	*SendPayment
	// Items holds payment items when Type is "payment".
	Items []SendItem `json:"items,omitempty"`
}
```

ReplyMessage holds the typed message payload of a [QuickReply].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the message content type ("text", "image", "video", "audio",
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the message text, caption, or poll question.
- `LinkPreview` (`*bool`) — tag ``json:"link_preview,omitempty"``: LinkPreview enables or disables automatic link previews on text messages.
- `LinkPreviewTitle` (`string`) — tag ``json:"link_preview_title,omitempty"``: LinkPreviewTitle sets a custom link preview title.
- `LinkPreviewDescription` (`string`) — tag ``json:"link_preview_description,omitempty"``: LinkPreviewDescription sets a custom link preview description.
- `LinkPreviewImageURL` (`string`) — tag ``json:"link_preview_image_url,omitempty"``: LinkPreviewImageURL sets a custom link preview image URL.
- `LinkPreviewLarge` (`*bool`) — tag ``json:"link_preview_large,omitempty"``: LinkPreviewLarge requests a large link preview card when true.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is a public media URL.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is a base64-encoded media payload.
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType specifies the media MIME type.
- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename specifies the filename for document replies.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail supplies a custom base64 thumbnail for media.
- `ViewOnce` (`*bool`) — tag ``json:"view_once,omitempty"``: ViewOnce sends image, video, or voice as view-once.
- `HD` (`*bool`) — tag ``json:"hd,omitempty"``: HD sends image or video in high definition when true.
- `Animated` (`*bool`) — tag ``json:"animated,omitempty"``: Animated sends video as an animated GIF when true.
- `Latitude` (`*float64`) — tag ``json:"latitude,omitempty"``: Latitude sets location latitude.
- `Longitude` (`*float64`) — tag ``json:"longitude,omitempty"``: Longitude sets location longitude.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name sets the location name.
- `Address` (`string`) — tag ``json:"address,omitempty"``: Address sets the location street address.
- `Contacts` (`[]SendContactCard`) — tag ``json:"contacts,omitempty"``: Contacts holds contact card entries for "contacts" replies.
- `Choices` (`[]MessageChoice`) — tag ``json:"choices,omitempty"``: Choices holds poll, button, or list choices.
- `SelectableCount` (`*int`) — tag ``json:"selectable_count,omitempty"``: SelectableCount sets maximum selectable choices in a poll.
- `Footer` (`string`) — tag ``json:"footer,omitempty"``: Footer sets the footer text for interactive replies.
- `ButtonText` (`string`) — tag ``json:"button_text,omitempty"``: ButtonText sets the button label for list replies.
- `Legacy` (`*bool`) — tag ``json:"legacy,omitempty"``: Legacy sends buttons/lists using legacy format when true.
- `SendPayment` (`*SendPayment`): SendPayment holds flat billing fields when Type is "payment".
- `Items` (`[]SendItem`) — tag ``json:"items,omitempty"``: Items holds payment items when Type is "payment".

#### `type ReplyUpdateParams` (struct)

```go
type ReplyUpdateParams struct {
	// ReplyID identifies the quick reply to update (sent in the JSON body).
	ReplyID string `json:"reply_id"`
	// Shortcut updates the trigger shortcut when non-nil.
	Shortcut *string `json:"shortcut,omitempty"`
	// Message updates the reply message payload when non-nil.
	Message *ReplyMessage `json:"message,omitempty"`
}
```

ReplyUpdateParams configures [RepliesService.Update] (PATCH /replies).

**Campos:**

- `ReplyID` (`string`) — tag ``json:"reply_id"``: ReplyID identifies the quick reply to update (sent in the JSON body).
- `Shortcut` (`*string`) — tag ``json:"shortcut,omitempty"``: Shortcut updates the trigger shortcut when non-nil.
- `Message` (`*ReplyMessage`) — tag ``json:"message,omitempty"``: Message updates the reply message payload when non-nil.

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

Response holds metadata returned by an HTTP call to the Orkesio API.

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
[Secret] so credentials returned by the API remain protected from formatting,
logging, and re-marshaling while staying readable via [Secret.Reveal]. JSON
null or an empty string decodes to the zero [Secret].

#### `type SendCarouselCard` (struct)

```go
type SendCarouselCard struct {
	// Type is the card header media type ("image", "video", or "document").
	Type string `json:"type,omitempty"`
	// URL is the public media URL for the card header.
	URL string `json:"url,omitempty"`
	// Base64 is the base64-encoded media payload for the card header.
	Base64 string `json:"base64,omitempty"`
	// MimeType specifies the header media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Filename specifies the filename when Type is "document".
	Filename string `json:"filename,omitempty"`
	// Thumbnail supplies a base64 thumbnail for the card header.
	Thumbnail string `json:"thumbnail,omitempty"`
	// ViewOnce sends card media as view-once when true.
	ViewOnce *bool `json:"view_once,omitempty"`
	// Text is the card body text.
	Text string `json:"text,omitempty"`
	// Choices lists the action buttons on the card.
	Choices []MessageChoice `json:"choices,omitempty"`
}
```

SendCarouselCard represents a card sent in a "carousel" message.

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the card header media type ("image", "video", or "document").
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the public media URL for the card header.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is the base64-encoded media payload for the card header.
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType specifies the header media MIME type.
- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename specifies the filename when Type is "document".
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail supplies a base64 thumbnail for the card header.
- `ViewOnce` (`*bool`) — tag ``json:"view_once,omitempty"``: ViewOnce sends card media as view-once when true.
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the card body text.
- `Choices` (`[]MessageChoice`) — tag ``json:"choices,omitempty"``: Choices lists the action buttons on the card.

#### `type SendContactCard` (struct)

```go
type SendContactCard struct {
	// Name is the contact display name.
	Name string `json:"name"`
	// Phones lists the contact's phone numbers.
	Phones []ContactPhone `json:"phones"`
	// Email is an optional contact email address.
	Email string `json:"email,omitempty"`
	// Organization is an optional company or organization name.
	Organization string `json:"organization,omitempty"`
	// URL is an optional contact website URL.
	URL string `json:"url,omitempty"`
}
```

SendContactCard represents a contact entry sent in "contacts" messages.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the contact display name.
- `Phones` (`[]ContactPhone`) — tag ``json:"phones"``: Phones lists the contact's phone numbers.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is an optional contact email address.
- `Organization` (`string`) — tag ``json:"organization,omitempty"``: Organization is an optional company or organization name.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is an optional contact website URL.

#### `type SendItem` (struct)

```go
type SendItem struct {
	// Name is the payment item label (for Type "payment").
	Name string `json:"name,omitempty"`
	// Quantity is the payment item quantity, integer >= 1 (for Type "payment").
	Quantity int `json:"quantity,omitempty"`
	// Type is the album media type: "image" or "video" (for Type "album").
	Type string `json:"type,omitempty"`
	// URL is the public media URL of an album item (for Type "album").
	URL string `json:"url,omitempty"`
	// Base64 is the base64-encoded media payload of an album item (for Type "album").
	Base64 string `json:"base64,omitempty"`
	// MimeType optionally specifies the MIME type of an album item (for Type "album").
	MimeType string `json:"mime_type,omitempty"`
	// Text is the caption of an album item (for Type "album").
	Text string `json:"text,omitempty"`
	// HD sends an album image in high definition when true (for Type "album", image only).
	HD *bool `json:"hd,omitempty"`
}
```

SendItem represents a single entry in [SendMessageParams.Items] for
"payment" messages (Name, Quantity) or "album" messages (Type, URL, Base64,
MimeType, Text, HD).

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the payment item label (for Type "payment").
- `Quantity` (`int`) — tag ``json:"quantity,omitempty"``: Quantity is the payment item quantity, integer >= 1 (for Type "payment").
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the album media type: "image" or "video" (for Type "album").
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the public media URL of an album item (for Type "album").
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is the base64-encoded media payload of an album item (for Type "album").
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType optionally specifies the MIME type of an album item (for Type "album").
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the caption of an album item (for Type "album").
- `HD` (`*bool`) — tag ``json:"hd,omitempty"``: HD sends an album image in high definition when true (for Type "album", image only).

#### `type SendMessageParams` (struct)

```go
type SendMessageParams struct {
	// To is the recipient phone number (digits with country code) or opaque chat_id.
	To string `json:"to"`
	// Type is the message type ("text", "image", "video", "document", "audio",
	// "voice", "sticker", "video_note", "location", "contacts", "poll",
	// "buttons", "list", "carousel", "location_request", "payment", "event",
	// "album", "sticker_pack", "poll_vote", "interactive_reply").
	Type string `json:"type"`
	// Text is the message text, caption, poll question, or event name.
	Text string `json:"text,omitempty"`
	// LinkPreview enables or disables automatic link previews on text messages.
	LinkPreview *bool `json:"link_preview,omitempty"`
	// LinkPreviewTitle sets a custom link preview title.
	LinkPreviewTitle string `json:"link_preview_title,omitempty"`
	// LinkPreviewDescription sets a custom link preview description.
	LinkPreviewDescription string `json:"link_preview_description,omitempty"`
	// LinkPreviewImageURL sets a custom link preview image URL.
	LinkPreviewImageURL string `json:"link_preview_image_url,omitempty"`
	// LinkPreviewLarge requests a large link preview card when true.
	LinkPreviewLarge *bool `json:"link_preview_large,omitempty"`
	// URL is a public media URL (up to 500 MB).
	URL string `json:"url,omitempty"`
	// Base64 is a base64-encoded media payload (total body up to 32 MB).
	Base64 string `json:"base64,omitempty"`
	// MimeType optionally specifies the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// Filename specifies the filename for document messages.
	Filename string `json:"filename,omitempty"`
	// Thumbnail supplies a custom base64 thumbnail for media.
	Thumbnail string `json:"thumbnail,omitempty"`
	// ViewOnce sends image, video, or voice as view-once (WhatsApp Web only).
	ViewOnce *bool `json:"view_once,omitempty"`
	// HD sends image or video in high definition when true.
	HD *bool `json:"hd,omitempty"`
	// Animated sends video as an animated GIF (WhatsApp Web only).
	Animated *bool `json:"animated,omitempty"`
	// AudioURL supplies audio for stickers with sound.
	AudioURL string `json:"audio_url,omitempty"`
	// Name sets the location or sticker-pack name.
	Name string `json:"name,omitempty"`
	// Publisher sets the sticker-pack publisher.
	Publisher string `json:"publisher,omitempty"`
	// IconURL sets the sticker-pack icon URL.
	IconURL string `json:"icon_url,omitempty"`
	// IconBase64 sets the sticker-pack icon in base64.
	IconBase64 string `json:"icon_base64,omitempty"`
	// Stickers holds sticker entries for sticker_pack messages.
	Stickers []SendStickerItem `json:"stickers,omitempty"`
	// Footer sets the footer text for interactive messages.
	Footer string `json:"footer,omitempty"`
	// ButtonText sets the button label for list messages.
	ButtonText string `json:"button_text,omitempty"`
	// Legacy sends buttons/lists using legacy format when true.
	Legacy *bool `json:"legacy,omitempty"`
	// ReplyTo is the ID of the message being replied to.
	ReplyTo string `json:"reply_to,omitempty"`
	// Mentions lists phone numbers or JIDs to mention in a group.
	Mentions []string `json:"mentions,omitempty"`
	// MentionAll mentions all group participants when true.
	MentionAll *bool `json:"mention_all,omitempty"`
	// Forwarded marks the message as forwarded when true.
	Forwarded *bool `json:"forwarded,omitempty"`
	// TrackSource attaches a caller tracking source.
	TrackSource string `json:"track_source,omitempty"`
	// TrackID attaches a caller tracking ID (accepted with duplicates; not an idempotency key).
	TrackID string `json:"track_id,omitempty"`
	// ScheduledAt schedules the message for future delivery (RFC 3339 UTC).
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// Latitude sets location latitude (only for Type "location").
	Latitude *float64 `json:"latitude,omitempty"`
	// Longitude sets location longitude (only for Type "location").
	Longitude *float64 `json:"longitude,omitempty"`
	// Address sets the location street address.
	Address string `json:"address,omitempty"`
	// SelectableCount sets maximum selectable choices in a poll.
	SelectableCount *int `json:"selectable_count,omitempty"`
	// Poll references the target poll on poll_vote messages.
	Poll *SendPollRef `json:"poll,omitempty"`
	// OptionID identifies the chosen option on interactive_reply messages.
	OptionID string `json:"option_id,omitempty"`
	// Description sets an event description.
	Description string `json:"description,omitempty"`
	// StartAt sets an event start time (RFC 3339 UTC).
	StartAt string `json:"start_at,omitempty"`
	// EndAt sets an event end time (RFC 3339 UTC).
	EndAt string `json:"end_at,omitempty"`
	// JoinLink sets an event meeting link.
	JoinLink string `json:"join_link,omitempty"`
	// ExtraGuestsAllowed allows guests to invite others on event messages.
	ExtraGuestsAllowed *bool `json:"extra_guests_allowed,omitempty"`
	// ReminderMinutes sets event reminder lead time in minutes.
	ReminderMinutes *int `json:"reminder_minutes,omitempty"`
	// Canceled marks an event as canceled when true.
	Canceled *bool `json:"canceled,omitempty"`
	// LocationName sets an event venue name.
	LocationName string `json:"location_name,omitempty"`
	// LocationAddress sets an event venue address.
	LocationAddress string `json:"location_address,omitempty"`
	// SendPayment holds flat billing fields when Type is "payment".
	*SendPayment
	// Items holds payment items (at most 1) or album media items (2 to 30).
	Items []SendItem `json:"items,omitempty"`
	// Choices holds poll, button, or list choices.
	Choices []MessageChoice `json:"choices,omitempty"`
	// Cards holds carousel cards.
	Cards []SendCarouselCard `json:"cards,omitempty"`
	// Contacts holds contact card entries.
	Contacts []SendContactCard `json:"contacts,omitempty"`
	// Options controls async queueing, typing delay, and read receipts.
	Options *SendOptions `json:"options,omitempty"`
}
```

SendMessageParams configures [MessagesService.Send] (POST /messages).

In Orkesio, type-specific fields are sent flat at the top level of the JSON
body. [SendPayment] is embedded inline so payment fields serialize flat while
remaining grouped in Go code.

**Campos:**

- `To` (`string`) — tag ``json:"to"``: To is the recipient phone number (digits with country code) or opaque chat_id.
- `Type` (`string`) — tag ``json:"type"``: Type is the message type ("text", "image", "video", "document", "audio",
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the message text, caption, poll question, or event name.
- `LinkPreview` (`*bool`) — tag ``json:"link_preview,omitempty"``: LinkPreview enables or disables automatic link previews on text messages.
- `LinkPreviewTitle` (`string`) — tag ``json:"link_preview_title,omitempty"``: LinkPreviewTitle sets a custom link preview title.
- `LinkPreviewDescription` (`string`) — tag ``json:"link_preview_description,omitempty"``: LinkPreviewDescription sets a custom link preview description.
- `LinkPreviewImageURL` (`string`) — tag ``json:"link_preview_image_url,omitempty"``: LinkPreviewImageURL sets a custom link preview image URL.
- `LinkPreviewLarge` (`*bool`) — tag ``json:"link_preview_large,omitempty"``: LinkPreviewLarge requests a large link preview card when true.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is a public media URL (up to 500 MB).
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is a base64-encoded media payload (total body up to 32 MB).
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType optionally specifies the media MIME type.
- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename specifies the filename for document messages.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail supplies a custom base64 thumbnail for media.
- `ViewOnce` (`*bool`) — tag ``json:"view_once,omitempty"``: ViewOnce sends image, video, or voice as view-once (WhatsApp Web only).
- `HD` (`*bool`) — tag ``json:"hd,omitempty"``: HD sends image or video in high definition when true.
- `Animated` (`*bool`) — tag ``json:"animated,omitempty"``: Animated sends video as an animated GIF (WhatsApp Web only).
- `AudioURL` (`string`) — tag ``json:"audio_url,omitempty"``: AudioURL supplies audio for stickers with sound.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name sets the location or sticker-pack name.
- `Publisher` (`string`) — tag ``json:"publisher,omitempty"``: Publisher sets the sticker-pack publisher.
- `IconURL` (`string`) — tag ``json:"icon_url,omitempty"``: IconURL sets the sticker-pack icon URL.
- `IconBase64` (`string`) — tag ``json:"icon_base64,omitempty"``: IconBase64 sets the sticker-pack icon in base64.
- `Stickers` (`[]SendStickerItem`) — tag ``json:"stickers,omitempty"``: Stickers holds sticker entries for sticker_pack messages.
- `Footer` (`string`) — tag ``json:"footer,omitempty"``: Footer sets the footer text for interactive messages.
- `ButtonText` (`string`) — tag ``json:"button_text,omitempty"``: ButtonText sets the button label for list messages.
- `Legacy` (`*bool`) — tag ``json:"legacy,omitempty"``: Legacy sends buttons/lists using legacy format when true.
- `ReplyTo` (`string`) — tag ``json:"reply_to,omitempty"``: ReplyTo is the ID of the message being replied to.
- `Mentions` (`[]string`) — tag ``json:"mentions,omitempty"``: Mentions lists phone numbers or JIDs to mention in a group.
- `MentionAll` (`*bool`) — tag ``json:"mention_all,omitempty"``: MentionAll mentions all group participants when true.
- `Forwarded` (`*bool`) — tag ``json:"forwarded,omitempty"``: Forwarded marks the message as forwarded when true.
- `TrackSource` (`string`) — tag ``json:"track_source,omitempty"``: TrackSource attaches a caller tracking source.
- `TrackID` (`string`) — tag ``json:"track_id,omitempty"``: TrackID attaches a caller tracking ID (accepted with duplicates; not an idempotency key).
- `ScheduledAt` (`*time.Time`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt schedules the message for future delivery (RFC 3339 UTC).
- `Latitude` (`*float64`) — tag ``json:"latitude,omitempty"``: Latitude sets location latitude (only for Type "location").
- `Longitude` (`*float64`) — tag ``json:"longitude,omitempty"``: Longitude sets location longitude (only for Type "location").
- `Address` (`string`) — tag ``json:"address,omitempty"``: Address sets the location street address.
- `SelectableCount` (`*int`) — tag ``json:"selectable_count,omitempty"``: SelectableCount sets maximum selectable choices in a poll.
- `Poll` (`*SendPollRef`) — tag ``json:"poll,omitempty"``: Poll references the target poll on poll_vote messages.
- `OptionID` (`string`) — tag ``json:"option_id,omitempty"``: OptionID identifies the chosen option on interactive_reply messages.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description sets an event description.
- `StartAt` (`string`) — tag ``json:"start_at,omitempty"``: StartAt sets an event start time (RFC 3339 UTC).
- `EndAt` (`string`) — tag ``json:"end_at,omitempty"``: EndAt sets an event end time (RFC 3339 UTC).
- `JoinLink` (`string`) — tag ``json:"join_link,omitempty"``: JoinLink sets an event meeting link.
- `ExtraGuestsAllowed` (`*bool`) — tag ``json:"extra_guests_allowed,omitempty"``: ExtraGuestsAllowed allows guests to invite others on event messages.
- `ReminderMinutes` (`*int`) — tag ``json:"reminder_minutes,omitempty"``: ReminderMinutes sets event reminder lead time in minutes.
- `Canceled` (`*bool`) — tag ``json:"canceled,omitempty"``: Canceled marks an event as canceled when true.
- `LocationName` (`string`) — tag ``json:"location_name,omitempty"``: LocationName sets an event venue name.
- `LocationAddress` (`string`) — tag ``json:"location_address,omitempty"``: LocationAddress sets an event venue address.
- `SendPayment` (`*SendPayment`): SendPayment holds flat billing fields when Type is "payment".
- `Items` (`[]SendItem`) — tag ``json:"items,omitempty"``: Items holds payment items (at most 1) or album media items (2 to 30).
- `Choices` (`[]MessageChoice`) — tag ``json:"choices,omitempty"``: Choices holds poll, button, or list choices.
- `Cards` (`[]SendCarouselCard`) — tag ``json:"cards,omitempty"``: Cards holds carousel cards.
- `Contacts` (`[]SendContactCard`) — tag ``json:"contacts,omitempty"``: Contacts holds contact card entries.
- `Options` (`*SendOptions`) — tag ``json:"options,omitempty"``: Options controls async queueing, typing delay, and read receipts.

#### `type SendOptions` (struct)

```go
type SendOptions struct {
	// DelayMS waits before sending while showing typing/recording presence.
	DelayMS *int `json:"delay_ms,omitempty"`
	// Async controls whether POST /messages returns immediately with "queued"
	// (default true) or waits for send completion (false). Even with false, a
	// paired but temporarily disconnected inbox returns "queued".
	Async *bool `json:"async,omitempty"`
	// ReadChat marks the chat as read after sending when true.
	ReadChat *bool `json:"read_chat,omitempty"`
	// ReadMessages marks incoming messages in the chat as read when true.
	ReadMessages *bool `json:"read_messages,omitempty"`
}
```

SendOptions configures per-message sending options in [SendMessageParams].

**Campos:**

- `DelayMS` (`*int`) — tag ``json:"delay_ms,omitempty"``: DelayMS waits before sending while showing typing/recording presence.
- `Async` (`*bool`) — tag ``json:"async,omitempty"``: Async controls whether POST /messages returns immediately with "queued"
- `ReadChat` (`*bool`) — tag ``json:"read_chat,omitempty"``: ReadChat marks the chat as read after sending when true.
- `ReadMessages` (`*bool`) — tag ``json:"read_messages,omitempty"``: ReadMessages marks incoming messages in the chat as read when true.

#### `type SendPayment` (struct)

```go
type SendPayment struct {
	// Amount is the billing amount as a decimal number (omit for copy-key-only Pix button).
	Amount *DecimalAmount `json:"amount,omitempty"`
	// Currency is the ISO 4217 currency code (default "BRL").
	Currency string `json:"currency,omitempty"`
	// ReferenceID is the order or invoice reference number.
	ReferenceID string `json:"reference_id,omitempty"`
	// OrderID links this charge to a received WhatsApp order message ID.
	OrderID string `json:"order_id,omitempty"`
	// Title is the charge title.
	Title string `json:"title,omitempty"`
	// Text is the charge note.
	Text string `json:"text,omitempty"`
	// Footer is the charge footer text.
	Footer string `json:"footer,omitempty"`
	// Boleto is the boleto digitable line.
	Boleto string `json:"boleto,omitempty"`
	// Link is a WhatsApp-approved payment link.
	Link string `json:"link,omitempty"`
	// PixKey is the Pix key or copia-e-cola code.
	PixKey string `json:"pix_key,omitempty"`
	// PixKeyType is the Pix key type ("cpf", "cnpj", "phone", "email", "evp").
	PixKeyType string `json:"pix_key_type,omitempty"`
	// PixMerchantName is the Pix recipient name.
	PixMerchantName string `json:"pix_merchant_name,omitempty"`
	// InvoiceURL is a public PDF invoice URL.
	InvoiceURL string `json:"invoice_url,omitempty"`
	// InvoiceFilename is the filename for the invoice PDF.
	InvoiceFilename string `json:"invoice_filename,omitempty"`
}
```

SendPayment holds payment/Pix billing fields for messages with Type "payment".
Amount uses [DecimalAmount] (JSON number without float64), separate from
catalog [Millies].

**Campos:**

- `Amount` (`*DecimalAmount`) — tag ``json:"amount,omitempty"``: Amount is the billing amount as a decimal number (omit for copy-key-only Pix button).
- `Currency` (`string`) — tag ``json:"currency,omitempty"``: Currency is the ISO 4217 currency code (default "BRL").
- `ReferenceID` (`string`) — tag ``json:"reference_id,omitempty"``: ReferenceID is the order or invoice reference number.
- `OrderID` (`string`) — tag ``json:"order_id,omitempty"``: OrderID links this charge to a received WhatsApp order message ID.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the charge title.
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the charge note.
- `Footer` (`string`) — tag ``json:"footer,omitempty"``: Footer is the charge footer text.
- `Boleto` (`string`) — tag ``json:"boleto,omitempty"``: Boleto is the boleto digitable line.
- `Link` (`string`) — tag ``json:"link,omitempty"``: Link is a WhatsApp-approved payment link.
- `PixKey` (`string`) — tag ``json:"pix_key,omitempty"``: PixKey is the Pix key or copia-e-cola code.
- `PixKeyType` (`string`) — tag ``json:"pix_key_type,omitempty"``: PixKeyType is the Pix key type ("cpf", "cnpj", "phone", "email", "evp").
- `PixMerchantName` (`string`) — tag ``json:"pix_merchant_name,omitempty"``: PixMerchantName is the Pix recipient name.
- `InvoiceURL` (`string`) — tag ``json:"invoice_url,omitempty"``: InvoiceURL is a public PDF invoice URL.
- `InvoiceFilename` (`string`) — tag ``json:"invoice_filename,omitempty"``: InvoiceFilename is the filename for the invoice PDF.

#### `type SendPollRef` (struct)

```go
type SendPollRef struct {
	// ID is the message ID of the poll being voted on.
	ID string `json:"id"`
}
```

SendPollRef identifies the target poll when sending a "poll_vote" message.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the message ID of the poll being voted on.

#### `type SendQueue` (struct)

```go
type SendQueue struct {
	// Status is the current queue state.
	Status string `json:"status,omitempty"`
	// Pending is the count of queued messages waiting to be sent.
	Pending int `json:"pending,omitempty"`
	// Processing is the count of messages currently being sent.
	Processing int `json:"processing,omitempty"`
	// Accepting reports whether the queue is accepting new messages.
	Accepting bool `json:"accepting,omitempty"`
	// SessionReady reports whether the WhatsApp session is ready.
	SessionReady bool `json:"session_ready,omitempty"`
	// HistoryReady reports whether initial history sync is ready.
	HistoryReady bool `json:"history_ready,omitempty"`
	// WarmupRemainingMS is the remaining connection warmup wait in milliseconds.
	WarmupRemainingMS int `json:"warmup_remaining_ms,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SendQueue represents the response of GET /messages/queue.

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the current queue state.
- `Pending` (`int`) — tag ``json:"pending,omitempty"``: Pending is the count of queued messages waiting to be sent.
- `Processing` (`int`) — tag ``json:"processing,omitempty"``: Processing is the count of messages currently being sent.
- `Accepting` (`bool`) — tag ``json:"accepting,omitempty"``: Accepting reports whether the queue is accepting new messages.
- `SessionReady` (`bool`) — tag ``json:"session_ready,omitempty"``: SessionReady reports whether the WhatsApp session is ready.
- `HistoryReady` (`bool`) — tag ``json:"history_ready,omitempty"``: HistoryReady reports whether initial history sync is ready.
- `WarmupRemainingMS` (`int`) — tag ``json:"warmup_remaining_ms,omitempty"``: WarmupRemainingMS is the remaining connection warmup wait in milliseconds.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s SendQueue) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [SendQueue] fields merged with unknown fields preserved in Extra.

```go
func (s *SendQueue) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [SendQueue] fields and preserves unknown JSON keys in Extra.

#### `type SendStickerItem` (struct)

```go
type SendStickerItem struct {
	// URL is the public sticker image URL.
	URL string `json:"url,omitempty"`
	// Base64 is the base64-encoded sticker image payload.
	Base64 string `json:"base64,omitempty"`
	// Emojis lists up to 3 representative emojis for the sticker.
	Emojis []string `json:"emojis,omitempty"`
}
```

SendStickerItem represents one sticker inside a "sticker_pack" message.

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the public sticker image URL.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is the base64-encoded sticker image payload.
- `Emojis` (`[]string`) — tag ``json:"emojis,omitempty"``: Emojis lists up to 3 representative emojis for the sticker.

#### `type ServerAPIUsage` (struct)

```go
type ServerAPIUsage struct {
	// Since is the UTC timestamp when counters started accumulating.
	Since string `json:"since,omitempty"`
	// InstancesV1 is the count of instances using the legacy v1 API.
	InstancesV1 int `json:"instances_v1,omitempty"`
	// InstancesV2 is the count of instances using the Orkesio v2 API.
	InstancesV2 int `json:"instances_v2,omitempty"`
	// WebhooksV1 is the count of legacy v1 webhook deliveries.
	WebhooksV1 int64 `json:"webhooks_v1,omitempty"`
	// WebhooksV2 is the count of Orkesio v2 webhook deliveries.
	WebhooksV2 int64 `json:"webhooks_v2,omitempty"`
}
```

ServerAPIUsage holds v1 vs v2 API usage counters returned by GET /status.

**Campos:**

- `Since` (`string`) — tag ``json:"since,omitempty"``: Since is the UTC timestamp when counters started accumulating.
- `InstancesV1` (`int`) — tag ``json:"instances_v1,omitempty"``: InstancesV1 is the count of instances using the legacy v1 API.
- `InstancesV2` (`int`) — tag ``json:"instances_v2,omitempty"``: InstancesV2 is the count of instances using the Orkesio v2 API.
- `WebhooksV1` (`int64`) — tag ``json:"webhooks_v1,omitempty"``: WebhooksV1 is the count of legacy v1 webhook deliveries.
- `WebhooksV2` (`int64`) — tag ``json:"webhooks_v2,omitempty"``: WebhooksV2 is the count of Orkesio v2 webhook deliveries.

#### `type ServerBuild` (struct)

```go
type ServerBuild struct {
	// Version is the running API version string.
	Version string `json:"version,omitempty"`
	// Revision is the Git commit revision of the build.
	Revision string `json:"revision,omitempty"`
	// Date is the build date string.
	Date string `json:"date,omitempty"`
}
```

ServerBuild holds the running Orkesio API build metadata returned by GET /status.

**Campos:**

- `Version` (`string`) — tag ``json:"version,omitempty"``: Version is the running API version string.
- `Revision` (`string`) — tag ``json:"revision,omitempty"``: Revision is the Git commit revision of the build.
- `Date` (`string`) — tag ``json:"date,omitempty"``: Date is the build date string.

#### `type ServerCheckedInstance` (struct)

```go
type ServerCheckedInstance struct {
	// ID is the checked inbox identifier.
	ID string `json:"id,omitempty"`
	// IsHealthy reports whether the inbox session is ready.
	IsHealthy bool `json:"is_healthy,omitempty"`
	// ConnectionStatus is the inbox connection status string.
	ConnectionStatus string `json:"connection_status,omitempty"`
	// Message provides human-readable diagnostic detail.
	Message string `json:"message,omitempty"`
}
```

ServerCheckedInstance describes the single inbox checked during a health probe.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the checked inbox identifier.
- `IsHealthy` (`bool`) — tag ``json:"is_healthy,omitempty"``: IsHealthy reports whether the inbox session is ready.
- `ConnectionStatus` (`string`) — tag ``json:"connection_status,omitempty"``: ConnectionStatus is the inbox connection status string.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message provides human-readable diagnostic detail.

#### `type ServerInstanceCounts` (struct)

```go
type ServerInstanceCounts struct {
	// Total is the total number of inboxes on the server.
	Total int64 `json:"total,omitempty"`
	// Connected is the count of inboxes connected to WhatsApp.
	Connected int64 `json:"connected,omitempty"`
	// Reconnecting is the count of inboxes automatically reconnecting.
	Reconnecting int64 `json:"reconnecting,omitempty"`
	// Connecting is the count of inboxes awaiting QR or pairing code scan.
	Connecting int64 `json:"connecting,omitempty"`
	// QueuedReconnect is the count of inboxes queued to reconnect.
	QueuedReconnect int64 `json:"queued_reconnect,omitempty"`
	// Disconnected is the count of disconnected inboxes.
	Disconnected int64 `json:"disconnected,omitempty"`
	// Hibernated is the count of server-paused inboxes.
	Hibernated int64 `json:"hibernated,omitempty"`
	// Other is the count of inboxes in any other state.
	Other int64 `json:"other,omitempty"`
	// ObservedAt is the UTC timestamp when the counts were observed.
	ObservedAt string `json:"observed_at,omitempty"`
}
```

ServerInstanceCounts holds the number of inboxes in each connection state.

**Campos:**

- `Total` (`int64`) — tag ``json:"total,omitempty"``: Total is the total number of inboxes on the server.
- `Connected` (`int64`) — tag ``json:"connected,omitempty"``: Connected is the count of inboxes connected to WhatsApp.
- `Reconnecting` (`int64`) — tag ``json:"reconnecting,omitempty"``: Reconnecting is the count of inboxes automatically reconnecting.
- `Connecting` (`int64`) — tag ``json:"connecting,omitempty"``: Connecting is the count of inboxes awaiting QR or pairing code scan.
- `QueuedReconnect` (`int64`) — tag ``json:"queued_reconnect,omitempty"``: QueuedReconnect is the count of inboxes queued to reconnect.
- `Disconnected` (`int64`) — tag ``json:"disconnected,omitempty"``: Disconnected is the count of disconnected inboxes.
- `Hibernated` (`int64`) — tag ``json:"hibernated,omitempty"``: Hibernated is the count of server-paused inboxes.
- `Other` (`int64`) — tag ``json:"other,omitempty"``: Other is the count of inboxes in any other state.
- `ObservedAt` (`string`) — tag ``json:"observed_at,omitempty"``: ObservedAt is the UTC timestamp when the counts were observed.

#### `type ServerService` (struct)

```go
type ServerService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ServerService provides server status and administrative control operations.

**Métodos:**

```go
func (s *ServerService) Restart(ctx context.Context, reason string) (AdminRestartResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `reason string`
- **Retornos:** `AdminRestartResult`, `*Response`, `error`

Restart restarts the Orkesio server application (POST /admin/restart).
Requires admintoken. Pending in-memory webhook retries are dropped on
restart. This operation is never retried automatically.

```go
func (s *ServerService) RotateAdminToken(ctx context.Context) (AdminTokenRotation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AdminTokenRotation`, `*Response`, `error`

RotateAdminToken rotates the server administrator token
(POST /admin/token/rotate). Requires admintoken. The previous admintoken is
invalidated immediately. This operation is never retried automatically.

```go
func (s *ServerService) Status(ctx context.Context) (ServerStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ServerStatus`, `*Response`, `error`

Status returns the public server health and build status (GET /status).
No authentication headers are sent.

#### `type ServerStatus` (struct)

```go
type ServerStatus struct {
	// Info is the human-readable health check summary string.
	Info string `json:"info,omitempty"`
	// Build holds the running API build metadata.
	Build *ServerBuild `json:"build,omitempty"`
	// InstanceCounts holds inbox counts broken down by connection state.
	InstanceCounts *ServerInstanceCounts `json:"instance_counts,omitempty"`
	// Status holds detailed server and database health metadata.
	Status *ServerStatusDetail `json:"status,omitempty"`
	// APIUsage holds API version usage counters.
	APIUsage *ServerAPIUsage `json:"api_usage,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ServerStatus represents the response of GET /status.

**Campos:**

- `Info` (`string`) — tag ``json:"info,omitempty"``: Info is the human-readable health check summary string.
- `Build` (`*ServerBuild`) — tag ``json:"build,omitempty"``: Build holds the running API build metadata.
- `InstanceCounts` (`*ServerInstanceCounts`) — tag ``json:"instance_counts,omitempty"``: InstanceCounts holds inbox counts broken down by connection state.
- `Status` (`*ServerStatusDetail`) — tag ``json:"status,omitempty"``: Status holds detailed server and database health metadata.
- `APIUsage` (`*ServerAPIUsage`) — tag ``json:"api_usage,omitempty"``: APIUsage holds API version usage counters.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s ServerStatus) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [ServerStatus] fields merged with unknown fields preserved in Extra.

```go
func (s *ServerStatus) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [ServerStatus] fields and preserves unknown JSON keys in Extra.

#### `type ServerStatusDetail` (struct)

```go
type ServerStatusDetail struct {
	// ServerStatus is the server process state (for example, "running").
	ServerStatus string `json:"server_status,omitempty"`
	// TotalInstances is the count of connected inboxes.
	TotalInstances int64 `json:"total_instances,omitempty"`
	// LastCheck is the UTC timestamp of the last health check.
	LastCheck string `json:"last_check,omitempty"`
	// DC is the datacenter identifier where the server runs.
	DC string `json:"dc,omitempty"`
	// Node is the host/node identifier where the server runs.
	Node string `json:"node,omitempty"`
	// DatabaseStatus reports database degradation when present.
	DatabaseStatus string `json:"database_status,omitempty"`
	// DatabaseError provides database error details when present.
	DatabaseError string `json:"database_error,omitempty"`
	// CheckedInstance describes the probed inbox when present.
	CheckedInstance *ServerCheckedInstance `json:"checked_instance,omitempty"`
	// ReconnectingInstances is the count of inboxes currently reconnecting.
	ReconnectingInstances int64 `json:"reconnecting_instances,omitempty"`
	// ReconnectingInstancesOldest is the timestamp of the oldest reconnecting inbox.
	ReconnectingInstancesOldest *string `json:"reconnecting_instances_oldest,omitempty"`
}
```

ServerStatusDetail holds the detailed server health block returned by GET /status.

**Campos:**

- `ServerStatus` (`string`) — tag ``json:"server_status,omitempty"``: ServerStatus is the server process state (for example, "running").
- `TotalInstances` (`int64`) — tag ``json:"total_instances,omitempty"``: TotalInstances is the count of connected inboxes.
- `LastCheck` (`string`) — tag ``json:"last_check,omitempty"``: LastCheck is the UTC timestamp of the last health check.
- `DC` (`string`) — tag ``json:"dc,omitempty"``: DC is the datacenter identifier where the server runs.
- `Node` (`string`) — tag ``json:"node,omitempty"``: Node is the host/node identifier where the server runs.
- `DatabaseStatus` (`string`) — tag ``json:"database_status,omitempty"``: DatabaseStatus reports database degradation when present.
- `DatabaseError` (`string`) — tag ``json:"database_error,omitempty"``: DatabaseError provides database error details when present.
- `CheckedInstance` (`*ServerCheckedInstance`) — tag ``json:"checked_instance,omitempty"``: CheckedInstance describes the probed inbox when present.
- `ReconnectingInstances` (`int64`) — tag ``json:"reconnecting_instances,omitempty"``: ReconnectingInstances is the count of inboxes currently reconnecting.
- `ReconnectingInstancesOldest` (`*string`) — tag ``json:"reconnecting_instances_oldest,omitempty"``: ReconnectingInstancesOldest is the timestamp of the oldest reconnecting inbox.

#### `type ServerWebhookSetParams` (struct)

```go
type ServerWebhookSetParams struct {
	// Name sets the global webhook label when non-nil.
	Name *string `json:"name,omitempty"`
	// URL sets the destination URL when non-nil.
	URL *string `json:"url,omitempty"`
	// Events sets subscribed event types.
	Events []EventType `json:"events,omitempty"`
	// Exclude sets excluded event categories.
	Exclude []string `json:"exclude,omitempty"`
	// URLAppend toggles URL suffixing when non-nil.
	URLAppend *bool `json:"url_append,omitempty"`
	// Enabled enables or disables the global webhook.
	Enabled *bool `json:"enabled,omitempty"`
	// Retries sets delivery retry count.
	Retries *int `json:"retries,omitempty"`
	// Headers sets custom delivery headers.
	Headers map[string]string `json:"headers,omitempty"`
	// RotateSecret rotates the signing secret when true.
	RotateSecret *bool `json:"rotate_secret,omitempty"`
}
```

ServerWebhookSetParams configures [WebhooksService.SetServer]
(PATCH /server/webhook).

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name sets the global webhook label when non-nil.
- `URL` (`*string`) — tag ``json:"url,omitempty"``: URL sets the destination URL when non-nil.
- `Events` (`[]EventType`) — tag ``json:"events,omitempty"``: Events sets subscribed event types.
- `Exclude` (`[]string`) — tag ``json:"exclude,omitempty"``: Exclude sets excluded event categories.
- `URLAppend` (`*bool`) — tag ``json:"url_append,omitempty"``: URLAppend toggles URL suffixing when non-nil.
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled enables or disables the global webhook.
- `Retries` (`*int`) — tag ``json:"retries,omitempty"``: Retries sets delivery retry count.
- `Headers` (`map[string]string`) — tag ``json:"headers,omitempty"``: Headers sets custom delivery headers.
- `RotateSecret` (`*bool`) — tag ``json:"rotate_secret,omitempty"``: RotateSecret rotates the signing secret when true.

#### `type StatusPostAudience` (struct)

```go
type StatusPostAudience struct {
	// Count is the number of contacts included in the status audience.
	Count int `json:"count,omitempty"`
	// Discarded lists requested recipients that could not be included.
	Discarded []StatusPostDiscardedRecipient `json:"discarded,omitempty"`
}
```

StatusPostAudience describes the resolved audience of a published status post.

**Campos:**

- `Count` (`int`) — tag ``json:"count,omitempty"``: Count is the number of contacts included in the status audience.
- `Discarded` (`[]StatusPostDiscardedRecipient`) — tag ``json:"discarded,omitempty"``: Discarded lists requested recipients that could not be included.

#### `type StatusPostCreateParams` (struct)

```go
type StatusPostCreateParams struct {
	// Type is the status post content type ("text", "image", "video", "audio").
	Type string `json:"type"`
	// Text is the status text or caption.
	Text string `json:"text,omitempty"`
	// URL is a public media URL for media status posts.
	URL string `json:"url,omitempty"`
	// Base64 is a base64 media payload for media status posts.
	Base64 string `json:"base64,omitempty"`
	// MimeType optionally specifies the media MIME type.
	MimeType string `json:"mime_type,omitempty"`
	// BackgroundColor sets the ARGB integer background color for text status posts.
	BackgroundColor *int `json:"background_color,omitempty"`
	// Font sets the font style index for text status posts.
	Font *int `json:"font,omitempty"`
	// Recipients limits visibility to specific phone numbers or JIDs.
	Recipients []string `json:"recipients,omitempty"`
	// MaxRecipients caps the recipient audience size when non-nil.
	MaxRecipients *int `json:"max_recipients,omitempty"`
	// GroupID restricts visibility to a group when set.
	GroupID string `json:"group_id,omitempty"`
}
```

StatusPostCreateParams configures [StatusPostsService.Post].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the status post content type ("text", "image", "video", "audio").
- `Text` (`string`) — tag ``json:"text,omitempty"``: Text is the status text or caption.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is a public media URL for media status posts.
- `Base64` (`string`) — tag ``json:"base64,omitempty"``: Base64 is a base64 media payload for media status posts.
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``: MimeType optionally specifies the media MIME type.
- `BackgroundColor` (`*int`) — tag ``json:"background_color,omitempty"``: BackgroundColor sets the ARGB integer background color for text status posts.
- `Font` (`*int`) — tag ``json:"font,omitempty"``: Font sets the font style index for text status posts.
- `Recipients` (`[]string`) — tag ``json:"recipients,omitempty"``: Recipients limits visibility to specific phone numbers or JIDs.
- `MaxRecipients` (`*int`) — tag ``json:"max_recipients,omitempty"``: MaxRecipients caps the recipient audience size when non-nil.
- `GroupID` (`string`) — tag ``json:"group_id,omitempty"``: GroupID restricts visibility to a group when set.

#### `type StatusPostDiscardedRecipient` (struct)

```go
type StatusPostDiscardedRecipient struct {
	// Input is the recipient identifier as requested.
	Input string `json:"input,omitempty"`
	// Reason explains why the recipient was discarded.
	Reason string `json:"reason,omitempty"`
}
```

StatusPostDiscardedRecipient explains why a requested status recipient was
excluded from the audience.

**Campos:**

- `Input` (`string`) — tag ``json:"input,omitempty"``: Input is the recipient identifier as requested.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason explains why the recipient was discarded.

#### `type StatusPostReceivedEventData` (struct)

```go
type StatusPostReceivedEventData struct {
	// Message is the Status post message.
	Message Message `json:"message"`
}
```

StatusPostReceivedEventData is the payload for [EventStatusPostReceived].

**Campos:**

- `Message` (`Message`) — tag ``json:"message"``: Message is the Status post message.

#### `type StatusPostResult` (struct)

```go
type StatusPostResult struct {
	// Message is the published status message.
	Message Message `json:"message"`
	// Audience holds audience metadata returned by the server.
	Audience *StatusPostAudience `json:"audience,omitempty"`
}
```

StatusPostResult represents the response of POST /status-posts.

**Campos:**

- `Message` (`Message`) — tag ``json:"message"``: Message is the published status message.
- `Audience` (`*StatusPostAudience`) — tag ``json:"audience,omitempty"``: Audience holds audience metadata returned by the server.

#### `type StatusPostsService` (struct)

```go
type StatusPostsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

StatusPostsService lists and publishes WhatsApp Status posts.

**Métodos:**

```go
func (s *StatusPostsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Message, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Message, error]`

All returns an iterator over all WhatsApp Status posts (GET /status-posts).

```go
func (s *StatusPostsService) List(ctx context.Context, opts ListOptions) (Page[Message], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Message]`, `*Response`, `error`

List returns a cursor-paginated page of WhatsApp Status posts
(GET /status-posts).

```go
func (s *StatusPostsService) Post(ctx context.Context, params StatusPostCreateParams) (StatusPostResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params StatusPostCreateParams`
- **Retornos:** `StatusPostResult`, `*Response`, `error`

Post publishes a new WhatsApp Status post (POST /status-posts).

Warning: publishes content visible to real contacts on WhatsApp and is never
retried automatically after a failure.

#### `type StreamEvent` (struct)

```go
type StreamEvent struct {
	// Event is the decoded Orkesio event envelope.
	Event Event
	// Reconnected is true on the first event received after a stream
	// reconnection, warning the caller that events emitted while disconnected
	// were not replayed and should be reconciled with GET /messages.
	Reconnected bool
}
```

StreamEvent wraps an [Event] yielded by [EventsService.Stream] along with
stream lifecycle metadata.

**Campos:**

- `Event` (`Event`): Event is the decoded Orkesio event envelope.
- `Reconnected` (`bool`): Reconnected is true on the first event received after a stream

#### `type StreamOptions` (struct)

```go
type StreamOptions struct {
	// Events filters the stream to specific event types (comma-separated on the
	// wire). Empty subscribes to the default server event set.
	Events []EventType
	// Exclude suppresses matching event categories (for example, "sent_by_api",
	// "groups", "not_groups"). Avoid "out" unless you also want to suppress
	// message.status, message.failed, and group.receipts.
	Exclude []string
	// Reconnect enables automatic reconnection after transient disconnects or
	// idle timeouts. Because Orkesio does not replay missed events on reconnect,
	// the first event delivered after a reconnection has
	// [StreamEvent.Reconnected] set to true.
	Reconnect bool
	// IdleTimeout caps silence between received bytes (including ": ping"
	// comments). Zero defaults to [DefaultSSEIdleTimeout] (90s).
	IdleTimeout time.Duration
	// MinReconnectDelay overrides the initial reconnection backoff delay.
	MinReconnectDelay time.Duration
	// MaxReconnectDelay overrides the maximum reconnection backoff delay.
	MaxReconnectDelay time.Duration
	// MinHealthyDuration overrides how long a connection must stay open without
	// events before resetting the reconnect backoff counter.
	MinHealthyDuration time.Duration
	// DedupWindow overrides the number of recent event IDs kept for deduplication.
	// Zero uses the default window (1024).
	DedupWindow int
	// MaxEventBytes caps the total buffered byte size of a single SSE event
	// across all data: lines. Zero defaults to 4 MiB.
	MaxEventBytes int
}
```

StreamOptions configures [EventsService.Stream].

**Campos:**

- `Events` (`[]EventType`): Events filters the stream to specific event types (comma-separated on the
- `Exclude` (`[]string`): Exclude suppresses matching event categories (for example, "sent_by_api",
- `Reconnect` (`bool`): Reconnect enables automatic reconnection after transient disconnects or
- `IdleTimeout` (`time.Duration`): IdleTimeout caps silence between received bytes (including ": ping"
- `MinReconnectDelay` (`time.Duration`): MinReconnectDelay overrides the initial reconnection backoff delay.
- `MaxReconnectDelay` (`time.Duration`): MaxReconnectDelay overrides the maximum reconnection backoff delay.
- `MinHealthyDuration` (`time.Duration`): MinHealthyDuration overrides how long a connection must stay open without
- `DedupWindow` (`int`): DedupWindow overrides the number of recent event IDs kept for deduplication.
- `MaxEventBytes` (`int`): MaxEventBytes caps the total buffered byte size of a single SSE event

#### `type Webhook` (struct)

```go
type Webhook struct {
	// ID is the webhook identifier.
	ID string `json:"id"`
	// Format is the webhook payload format ("v2" for Orkesio, "v1" for legacy).
	Format string `json:"format,omitempty"`
	// Name is the human-readable webhook label.
	Name string `json:"name,omitempty"`
	// URL is the public delivery destination URL.
	URL string `json:"url"`
	// Events lists subscribed Orkesio event types.
	Events []EventType `json:"events,omitempty"`
	// V1Events lists legacy event names for read-only visibility.
	V1Events []string `json:"v1_events,omitempty"`
	// Exclude lists excluded event categories (prefer "sent_by_api" over "out").
	Exclude []string `json:"exclude,omitempty"`
	// URLAppend reports whether the event type is appended to URL.
	URLAppend bool `json:"url_append,omitempty"`
	// Enabled reports whether deliveries are active.
	Enabled bool `json:"enabled"`
	// Retries is the configured delivery retry count.
	Retries int `json:"retries,omitempty"`
	// Secret is the Standard Webhooks signing secret ("whsec_..."), returned
	// unmasked only on creation (201) and rotation (rotate_secret: true).
	Secret Secret `json:"secret,omitzero"`
	// Headers holds custom headers (values returned masked as "***").
	Headers map[string]string `json:"headers,omitempty"`
	// Health holds delivery latency, failure counts, and auto-disable metadata.
	Health *WebhookHealth `json:"health,omitempty"`
	// CreatedAt is the webhook creation timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Webhook represents an Orkesio inbox or global webhook configuration.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the webhook identifier.
- `Format` (`string`) — tag ``json:"format,omitempty"``: Format is the webhook payload format ("v2" for Orkesio, "v1" for legacy).
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the human-readable webhook label.
- `URL` (`string`) — tag ``json:"url"``: URL is the public delivery destination URL.
- `Events` (`[]EventType`) — tag ``json:"events,omitempty"``: Events lists subscribed Orkesio event types.
- `V1Events` (`[]string`) — tag ``json:"v1_events,omitempty"``: V1Events lists legacy event names for read-only visibility.
- `Exclude` (`[]string`) — tag ``json:"exclude,omitempty"``: Exclude lists excluded event categories (prefer "sent_by_api" over "out").
- `URLAppend` (`bool`) — tag ``json:"url_append,omitempty"``: URLAppend reports whether the event type is appended to URL.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled reports whether deliveries are active.
- `Retries` (`int`) — tag ``json:"retries,omitempty"``: Retries is the configured delivery retry count.
- `Secret` (`Secret`) — tag ``json:"secret,omitzero"``: Secret is the Standard Webhooks signing secret ("whsec_..."), returned
- `Headers` (`map[string]string`) — tag ``json:"headers,omitempty"``: Headers holds custom headers (values returned masked as "***").
- `Health` (`*WebhookHealth`) — tag ``json:"health,omitempty"``: Health holds delivery latency, failure counts, and auto-disable metadata.
- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt is the webhook creation timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (w Webhook) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Webhook] fields merged with unknown fields preserved in Extra.

```go
func (w *Webhook) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Webhook] fields and preserves unknown JSON keys in Extra.

#### `type WebhookCreateParams` (struct)

```go
type WebhookCreateParams struct {
	// Name is the human-readable label.
	Name string `json:"name,omitempty"`
	// URL is the public HTTPS (recommended) or HTTP destination URL.
	URL string `json:"url"`
	// Events lists subscribed Orkesio event types.
	Events []EventType `json:"events,omitempty"`
	// Exclude lists excluded event categories.
	Exclude []string `json:"exclude,omitempty"`
	// URLAppend appends event type to URL when true.
	URLAppend *bool `json:"url_append,omitempty"`
	// Enabled activates or pauses the webhook (default true).
	Enabled *bool `json:"enabled,omitempty"`
	// Retries sets the number of delivery retry attempts.
	Retries *int `json:"retries,omitempty"`
	// Headers sets up to 5 custom headers sent on every delivery.
	Headers map[string]string `json:"headers,omitempty"`
}
```

WebhookCreateParams configures [WebhooksService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the human-readable label.
- `URL` (`string`) — tag ``json:"url"``: URL is the public HTTPS (recommended) or HTTP destination URL.
- `Events` (`[]EventType`) — tag ``json:"events,omitempty"``: Events lists subscribed Orkesio event types.
- `Exclude` (`[]string`) — tag ``json:"exclude,omitempty"``: Exclude lists excluded event categories.
- `URLAppend` (`*bool`) — tag ``json:"url_append,omitempty"``: URLAppend appends event type to URL when true.
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled activates or pauses the webhook (default true).
- `Retries` (`*int`) — tag ``json:"retries,omitempty"``: Retries sets the number of delivery retry attempts.
- `Headers` (`map[string]string`) — tag ``json:"headers,omitempty"``: Headers sets up to 5 custom headers sent on every delivery.

#### `type WebhookFailure` (struct)

```go
type WebhookFailure struct {
	// ID is the failure or event identifier.
	ID string `json:"id,omitempty"`
	// EventType is the failed event type.
	EventType EventType `json:"event_type,omitempty"`
	// MessageID is the Orkesio message identifier associated with the event, when applicable.
	MessageID string `json:"message_id,omitempty"`
	// InboxID identifies the source inbox (present on global webhook failures).
	InboxID string `json:"inbox_id,omitempty"`
	// StatusCode is the HTTP status returned by the destination, if any (0 when unreachable).
	StatusCode int `json:"status_code,omitempty"`
	// Attempts is the total delivery attempts made (initial plus retries).
	Attempts int `json:"attempts,omitempty"`
	// Error describes the delivery failure.
	Error string `json:"error,omitempty"`
	// Stage identifies where the delivery failed ("http", "request", "config", etc.).
	Stage string `json:"stage,omitempty"`
	// FailedAt is the failure timestamp string.
	FailedAt string `json:"failed_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookFailure represents a stored failed webhook delivery (retained for 24h).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the failure or event identifier.
- `EventType` (`EventType`) — tag ``json:"event_type,omitempty"``: EventType is the failed event type.
- `MessageID` (`string`) — tag ``json:"message_id,omitempty"``: MessageID is the Orkesio message identifier associated with the event, when applicable.
- `InboxID` (`string`) — tag ``json:"inbox_id,omitempty"``: InboxID identifies the source inbox (present on global webhook failures).
- `StatusCode` (`int`) — tag ``json:"status_code,omitempty"``: StatusCode is the HTTP status returned by the destination, if any (0 when unreachable).
- `Attempts` (`int`) — tag ``json:"attempts,omitempty"``: Attempts is the total delivery attempts made (initial plus retries).
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error describes the delivery failure.
- `Stage` (`string`) — tag ``json:"stage,omitempty"``: Stage identifies where the delivery failed ("http", "request", "config", etc.).
- `FailedAt` (`string`) — tag ``json:"failed_at,omitempty"``: FailedAt is the failure timestamp string.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (w WebhookFailure) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [WebhookFailure] fields merged with unknown fields preserved in Extra.

```go
func (w *WebhookFailure) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [WebhookFailure] fields and preserves unknown JSON keys in Extra.

#### `type WebhookHealth` (struct)

```go
type WebhookHealth struct {
	// Status is the computed health state ("unknown", "ok", "slow", "very_slow", "failing", or "disabled").
	Status string `json:"status,omitempty"`
	// AvgMS is the average delivery latency in milliseconds.
	AvgMS int `json:"avg_ms,omitempty"`
	// P95MS is the 95th percentile delivery latency in milliseconds.
	P95MS int `json:"p95_ms,omitempty"`
	// AvgQueueWaitMS is the average queue wait time before delivery in milliseconds.
	AvgQueueWaitMS int `json:"avg_queue_wait_ms,omitempty"`
	// Timeouts is the count of timed-out deliveries in the sample window.
	Timeouts int `json:"timeouts,omitempty"`
	// LastSuccessAt is the UTC timestamp of the last successful delivery.
	LastSuccessAt string `json:"last_success_at,omitempty"`
	// FailCount is the count of consecutive delivery failures.
	FailCount int `json:"fail_count,omitempty"`
	// FailingSince is the UTC timestamp when consecutive failures began.
	FailingSince string `json:"failing_since,omitempty"`
	// LastError is the most recent delivery error message.
	LastError string `json:"last_error,omitempty"`
	// DisabledAt is the UTC timestamp when the webhook was auto-disabled.
	DisabledAt string `json:"disabled_at,omitempty"`
	// Sample is the number of deliveries in the latency sample window.
	Sample int `json:"sample,omitempty"`
	// StatsSince is the UTC timestamp when statistics collection started.
	StatsSince string `json:"stats_since,omitempty"`
}
```

WebhookHealth represents delivery latency, failure counts, and auto-disable
status for a [Webhook].

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the computed health state ("unknown", "ok", "slow", "very_slow", "failing", or "disabled").
- `AvgMS` (`int`) — tag ``json:"avg_ms,omitempty"``: AvgMS is the average delivery latency in milliseconds.
- `P95MS` (`int`) — tag ``json:"p95_ms,omitempty"``: P95MS is the 95th percentile delivery latency in milliseconds.
- `AvgQueueWaitMS` (`int`) — tag ``json:"avg_queue_wait_ms,omitempty"``: AvgQueueWaitMS is the average queue wait time before delivery in milliseconds.
- `Timeouts` (`int`) — tag ``json:"timeouts,omitempty"``: Timeouts is the count of timed-out deliveries in the sample window.
- `LastSuccessAt` (`string`) — tag ``json:"last_success_at,omitempty"``: LastSuccessAt is the UTC timestamp of the last successful delivery.
- `FailCount` (`int`) — tag ``json:"fail_count,omitempty"``: FailCount is the count of consecutive delivery failures.
- `FailingSince` (`string`) — tag ``json:"failing_since,omitempty"``: FailingSince is the UTC timestamp when consecutive failures began.
- `LastError` (`string`) — tag ``json:"last_error,omitempty"``: LastError is the most recent delivery error message.
- `DisabledAt` (`string`) — tag ``json:"disabled_at,omitempty"``: DisabledAt is the UTC timestamp when the webhook was auto-disabled.
- `Sample` (`int`) — tag ``json:"sample,omitempty"``: Sample is the number of deliveries in the latency sample window.
- `StatsSince` (`string`) — tag ``json:"stats_since,omitempty"``: StatsSince is the UTC timestamp when statistics collection started.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures [VerifyWebhook] and [ParseWebhook].

**Construtores:**

```go
func WithWebhookClock(now func() time.Time) WebhookOption
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `WebhookOption`

WithWebhookClock injects a clock function used to validate webhook
timestamps.

```go
func WithWebhookTolerance(d time.Duration) WebhookOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `WebhookOption`

WithWebhookTolerance overrides the default 5-minute replay tolerance. A
non-positive duration keeps [DefaultWebhookTolerance], so an unset
configuration value never disables replay protection.

#### `type WebhookResendParams` (struct)

```go
type WebhookResendParams struct {
	// WebhookID identifies the webhook whose failed deliveries should be resent.
	WebhookID string `json:"webhook_id"`
}
```

WebhookResendParams configures [WebhooksService.ResendFailures].

**Campos:**

- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID identifies the webhook whose failed deliveries should be resent.

#### `type WebhookResendResult` (struct)

```go
type WebhookResendResult struct {
	// Pending is the number of failed deliveries queued for resend.
	Pending int `json:"pending,omitempty"`
}
```

WebhookResendResult represents the response of POST /webhooks/resends and
POST /server/webhook/resends.

**Campos:**

- `Pending` (`int`) — tag ``json:"pending,omitempty"``: Pending is the number of failed deliveries queued for resend.

#### `type WebhookUpdateParams` (struct)

```go
type WebhookUpdateParams struct {
	// WebhookID identifies the webhook to update (sent in the JSON body).
	WebhookID string `json:"webhook_id"`
	// Name updates the label when non-nil.
	Name *string `json:"name,omitempty"`
	// URL updates the destination URL when non-nil.
	URL *string `json:"url,omitempty"`
	// Events replaces the subscribed events list when non-nil.
	Events []EventType `json:"events,omitempty"`
	// Exclude replaces the excluded categories list when non-nil.
	Exclude []string `json:"exclude,omitempty"`
	// URLAppend toggles URL suffixing when non-nil.
	URLAppend *bool `json:"url_append,omitempty"`
	// Enabled enables or disables (and re-enables auto-disabled) webhooks.
	Enabled *bool `json:"enabled,omitempty"`
	// Retries updates the retry count when non-nil.
	Retries *int `json:"retries,omitempty"`
	// Headers replaces custom delivery headers when non-nil.
	Headers map[string]string `json:"headers,omitempty"`
	// RotateSecret rotates the Standard Webhooks secret when true.
	RotateSecret *bool `json:"rotate_secret,omitempty"`
}
```

WebhookUpdateParams configures [WebhooksService.Update] (PATCH /webhooks).

**Campos:**

- `WebhookID` (`string`) — tag ``json:"webhook_id"``: WebhookID identifies the webhook to update (sent in the JSON body).
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the label when non-nil.
- `URL` (`*string`) — tag ``json:"url,omitempty"``: URL updates the destination URL when non-nil.
- `Events` (`[]EventType`) — tag ``json:"events,omitempty"``: Events replaces the subscribed events list when non-nil.
- `Exclude` (`[]string`) — tag ``json:"exclude,omitempty"``: Exclude replaces the excluded categories list when non-nil.
- `URLAppend` (`*bool`) — tag ``json:"url_append,omitempty"``: URLAppend toggles URL suffixing when non-nil.
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled enables or disables (and re-enables auto-disabled) webhooks.
- `Retries` (`*int`) — tag ``json:"retries,omitempty"``: Retries updates the retry count when non-nil.
- `Headers` (`map[string]string`) — tag ``json:"headers,omitempty"``: Headers replaces custom delivery headers when non-nil.
- `RotateSecret` (`*bool`) — tag ``json:"rotate_secret,omitempty"``: RotateSecret rotates the Standard Webhooks secret when true.

#### `type WebhooksService` (struct)

```go
type WebhooksService struct {
	// client is the parent HTTP client.
	client *Client
}
```

WebhooksService manages inbox webhooks (/webhooks) and the global server
webhook (/server/webhook, requiring admintoken).

**Métodos:**

```go
func (s *WebhooksService) AllFailures(ctx context.Context, webhookID string, opts ListOptions) iter.Seq2[WebhookFailure, error]
```

- **Parâmetros:** `ctx context.Context`, `webhookID string`, `opts ListOptions`
- **Retornos:** `iter.Seq2[WebhookFailure, error]`

AllFailures returns an iterator over all stored failures for a webhook.

```go
func (s *WebhooksService) AllServerFailures(ctx context.Context, opts ListOptions) iter.Seq2[WebhookFailure, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[WebhookFailure, error]`

AllServerFailures returns an iterator over all stored failures for the global
server webhook. Requires admintoken.

```go
func (s *WebhooksService) Create(ctx context.Context, params WebhookCreateParams) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params WebhookCreateParams`
- **Retornos:** `Webhook`, `*Response`, `error`

Create creates a new inbox webhook (POST /webhooks) or updates an existing
webhook with the same URL. On HTTP 201, the returned [Webhook.Secret] is
unmasked and must be stored by the caller. This operation is never retried
automatically.

```go
func (s *WebhooksService) Delete(ctx context.Context, webhookID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `webhookID string`
- **Retornos:** `*Response`, `error`

Delete removes an inbox webhook (DELETE /webhooks/{webhook_id}).
Warning: deletes the webhook configuration and is never retried automatically.

```go
func (s *WebhooksService) DeleteServer(ctx context.Context) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*Response`, `error`

DeleteServer removes the global server webhook (DELETE /server/webhook).
Requires admintoken. Warning: removes the global webhook and is never retried
automatically.

```go
func (s *WebhooksService) Get(ctx context.Context, webhookID string) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `webhookID string`
- **Retornos:** `Webhook`, `*Response`, `error`

Get returns a single inbox webhook by ID (GET /webhooks/{webhook_id}).

```go
func (s *WebhooksService) GetServer(ctx context.Context) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Webhook`, `*Response`, `error`

GetServer returns the global server webhook configuration
(GET /server/webhook). Requires admintoken.

```go
func (s *WebhooksService) List(ctx context.Context) ([]Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Webhook`, `*Response`, `error`

List returns all webhooks configured on the inbox (GET /webhooks).

```go
func (s *WebhooksService) ListFailures(ctx context.Context, webhookID string, opts ListOptions) (Page[WebhookFailure], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `webhookID string`, `opts ListOptions`
- **Retornos:** `Page[WebhookFailure]`, `*Response`, `error`

ListFailures returns a cursor-paginated page of failed deliveries for a
webhook (GET /webhooks/{webhook_id}/failures).

```go
func (s *WebhooksService) ListServerFailures(ctx context.Context, opts ListOptions) (Page[WebhookFailure], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[WebhookFailure]`, `*Response`, `error`

ListServerFailures returns a cursor-paginated page of failed deliveries for
the global server webhook (GET /server/webhook/failures). Requires admintoken.

```go
func (s *WebhooksService) ResendFailures(ctx context.Context, params WebhookResendParams) (WebhookResendResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params WebhookResendParams`
- **Retornos:** `WebhookResendResult`, `*Response`, `error`

ResendFailures queues failed message webhook deliveries for redelivery
(POST /webhooks/resends). This operation is never retried automatically.

```go
func (s *WebhooksService) ResendServerFailures(ctx context.Context) (WebhookResendResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `WebhookResendResult`, `*Response`, `error`

ResendServerFailures queues failed deliveries for the global server webhook
(POST /server/webhook/resends). Requires admintoken. This operation is never
retried automatically.

```go
func (s *WebhooksService) SetServer(ctx context.Context, params ServerWebhookSetParams) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params ServerWebhookSetParams`
- **Retornos:** `Webhook`, `*Response`, `error`

SetServer creates or updates the global server webhook configuration
(PATCH /server/webhook). Requires admintoken. This operation is never retried
automatically.

```go
func (s *WebhooksService) Update(ctx context.Context, params WebhookUpdateParams) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params WebhookUpdateParams`
- **Retornos:** `Webhook`, `*Response`, `error`

Update updates an existing inbox webhook (PATCH /webhooks). The webhook_id
is sent in the JSON body. This operation is never retried automatically.

#### `type WhatsAppMessageLimits` (struct)

```go
type WhatsAppMessageLimits struct {
	// CanStartChats reports whether the account can initiate new conversations.
	CanStartChats bool `json:"can_start_chats,omitempty"`
	// Restriction holds active restriction details, when present.
	Restriction *MessageLimitRestriction `json:"restriction,omitempty"`
	// Quota holds quota usage details, when present.
	Quota *MessageLimitQuota `json:"quota,omitempty"`
}
```

WhatsAppMessageLimits represents the response of GET /inbox/limits.

**Campos:**

- `CanStartChats` (`bool`) — tag ``json:"can_start_chats,omitempty"``: CanStartChats reports whether the account can initiate new conversations.
- `Restriction` (`*MessageLimitRestriction`) — tag ``json:"restriction,omitempty"``: Restriction holds active restriction details, when present.
- `Quota` (`*MessageLimitQuota`) — tag ``json:"quota,omitempty"``: Quota holds quota usage details, when present.

#### `type WriteResponseError` (struct)

```go
type WriteResponseError struct {
	// Method is the HTTP write method (POST, PUT, PATCH, or DELETE).
	Method string
	// StatusCode is the 2xx HTTP status code returned by the server.
	StatusCode int
	// RequestID is the server request identifier from response headers, if any.
	RequestID string
	// Err is the underlying read, size-limit, empty-body, or JSON decode error.
	Err error
}
```

WriteResponseError reports that a mutating request (POST, PUT, PATCH,
DELETE) succeeded with a 2xx HTTP status, but reading or decoding the
response body failed. Callers must NOT retry automatically because the server
already accepted the operation. Use [errors.Is] with
[ErrWriteResponseUnreadable] to detect this condition and [errors.Unwrap] to
inspect the underlying cause.

**Campos:**

- `Method` (`string`): Method is the HTTP write method (POST, PUT, PATCH, or DELETE).
- `StatusCode` (`int`): StatusCode is the 2xx HTTP status code returned by the server.
- `RequestID` (`string`): RequestID is the server request identifier from response headers, if any.
- `Err` (`error`): Err is the underlying read, size-limit, empty-body, or JSON decode error.

**Métodos:**

```go
func (e *WriteResponseError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

```go
func (e *WriteResponseError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is allows matching [*WriteResponseError] with [ErrWriteResponseUnreadable].

```go
func (e *WriteResponseError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying read or decode error.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/orkesio/examples/basic"
```

Command example demonstrates using the Orkesio Go SDK.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/orkesio/examples/webhook"
```

Command example demonstrates using the Orkesio Go SDK.

## Pacote `orkesiotest`

```go
import "github.com/promovaweb/go-sdk/connectors/orkesio/orkesiotest"
```

Package orkesiotest provides an in-memory strict fake Orkesio API server and
Standard Webhooks signing helpers for deterministic tests without network
access.

### Constantes

- `DefaultAdminToken` = `"test-admin-token"`: DefaultAdminToken is the default admin token accepted by [Server].
- `DefaultInboxID` = `"inb_test_001"`: DefaultInboxID is the default inbox ID accepted by [Server].
- `DefaultToken` = `"test-inbox-token"`: DefaultToken is the default inbox token accepted by [Server].

### Funções

```go
func SignWebhook(payload []byte, webhookID string, ts time.Time, secret orkesio.Secret) http.Header
```

- **Parâmetros:** `payload []byte`, `webhookID string`, `ts time.Time`, `secret orkesio.Secret`
- **Retornos:** `http.Header`

SignWebhook returns HTTP headers containing a valid Standard Webhooks
signature (Webhook-Id, Webhook-Timestamp, Webhook-Signature) for payload,
using the base64-decoded key from secret (stripping any "whsec_" prefix).

```go
func SignWebhookMulti(payload []byte, webhookID string, ts time.Time, secrets ...orkesio.Secret) http.Header
```

- **Parâmetros:** `payload []byte`, `webhookID string`, `ts time.Time`, `secrets ...orkesio.Secret`
- **Retornos:** `http.Header`

SignWebhookMulti returns Standard Webhooks headers containing multiple
space-separated v1 signatures (one per secret) to test key rotation.

### Tipos

#### `type RecordedRequest` (struct)

```go
type RecordedRequest struct {
	// Method is the HTTP method.
	Method string
	// Path is the URL path.
	Path string
	// Query is the raw URL query string.
	Query string
	// Header is a clone of the incoming HTTP headers.
	Header http.Header
	// Body is the raw request body bytes.
	Body []byte
}
```

RecordedRequest stores a single HTTP request observed by [Server].

**Campos:**

- `Method` (`string`): Method is the HTTP method.
- `Path` (`string`): Path is the URL path.
- `Query` (`string`): Query is the raw URL query string.
- `Header` (`http.Header`): Header is a clone of the incoming HTTP headers.
- `Body` (`[]byte`): Body is the raw request body bytes.

#### `type Server` (struct)

```go
type Server struct {
	// httpServer is the underlying httptest.Server.
	httpServer *httptest.Server
	// token is the expected inbox token.
	token string
	// inboxID is the expected inbox ID.
	inboxID string
	// adminToken is the expected admin token.
	adminToken string
	// sseFrames are written on GET /events.
	sseFrames []string
	// mu guards recorded requests and custom handlers.
	mu sync.Mutex
	// requests records every handled request for test assertions.
	requests []RecordedRequest
}
```

Server is a strict in-memory fake Orkesio API server. It enforces Orkesio
authentication rules (rejecting Authorization: Bearer, query tokens, mixed
admintoken/token headers, and missing inboxid), one_change_per_request
constraints, and unknown paths.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...ServerOption) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...ServerOption`
- **Retornos:** `*Server`

NewServer starts a strict in-memory fake Orkesio API server registered for
automatic cleanup with t.Cleanup when t is non-nil.

**Métodos:**

```go
func (s *Server) Client(opts ...orkesio.Option) (*orkesio.Client, error)
```

- **Parâmetros:** `opts ...orkesio.Option`
- **Retornos:** `*orkesio.Client`, `error`

Client returns an [*orkesio.Client] preconfigured to talk to s with its
default inbox token, inbox ID, and admin token.

```go
func (s *Server) Close()
```

Close shuts down the fake server.

```go
func (s *Server) Requests() []RecordedRequest
```

- **Retornos:** `[]RecordedRequest`

Requests returns a snapshot of all HTTP requests received by s.

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server.

#### `type ServerOption` (named)

```go
type ServerOption func(*Server)
```

ServerOption configures a fake [Server] created by [NewServer].

**Construtores:**

```go
func WithAdminToken(token string) ServerOption
```

- **Parâmetros:** `token string`
- **Retornos:** `ServerOption`

WithAdminToken overrides the admin token expected by [Server].

```go
func WithInboxID(inboxID string) ServerOption
```

- **Parâmetros:** `inboxID string`
- **Retornos:** `ServerOption`

WithInboxID overrides the inbox ID expected by [Server].

```go
func WithSSEFrames(frames ...string) ServerOption
```

- **Parâmetros:** `frames ...string`
- **Retornos:** `ServerOption`

WithSSEFrames configures raw SSE chunks written by GET /events.

```go
func WithToken(token string) ServerOption
```

- **Parâmetros:** `token string`
- **Retornos:** `ServerOption`

WithToken overrides the inbox token expected by [Server].

