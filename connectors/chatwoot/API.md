# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/chatwoot`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 4 pacote(s), 213 tipo(s), 38 função(ões), 259 método(s), 11 constante(s), 15 variável(is)

## Pacote `chatwoot`

```go
import "github.com/promovaweb/go-sdk/connectors/chatwoot"
```

Package chatwoot provides a zero-dependency Go client for the
Chatwoot Application, Client, and Platform REST APIs, designed primarily for
self-hosted Chatwoot instances.

Three isolated client types prevent credentials from crossing API surfaces:

  - [Client] targets the Application API (/api/v1 and /api/v2) using a User
    API token or an Agent Bot token.
  - [PlatformClient] targets the Platform API (/platform/api/v1) using a
    Super Admin Platform App token.
  - [PublicClient] targets the Client API (/public/api/v1) using
    inbox_identifier and contact_identifier path parameters without any
    credential header.

The Chatwoot base URL is always explicitly supplied via [WithBaseURL] or
CHATWOOT_BASE_URL. Use [WithBearerToken] for Chatwoot v4.19.0+ or
[WithAPIKey] for legacy self-hosted instances expecting api_access_token.

Write requests (POST, PUT, PATCH, DELETE) never retry automatically and never
follow HTTP redirects, preventing duplicate messages or unintended deletions.

### Constantes

- `APIAccessTokenHeader` = `"api_access_token"`: APIAccessTokenHeader is the legacy HTTP header name accepted by Chatwoot
- `CloudBaseURL` = `"https://app.chatwoot.com"`: CloudBaseURL is the base URL of Chatwoot Cloud. Self-hosted users should pass
- `DefaultMaxWebhookBytes` (`int64`) = `1 << 20`: DefaultMaxWebhookBytes is the default maximum webhook payload size (1 MiB).
- `DefaultWebhookDeliveryHeader` = `"X-Chatwoot-Delivery"`: DefaultWebhookDeliveryHeader carries the unique delivery identifier when
- `DefaultWebhookSignatureHeader` = `"X-Chatwoot-Signature"`: DefaultWebhookSignatureHeader carries the HMAC-SHA256 signature in the
- `DefaultWebhookTimestampHeader` = `"X-Chatwoot-Timestamp"`: DefaultWebhookTimestampHeader carries the Unix timestamp in seconds when
- `DefaultWebhookTolerance` = `5 * time.Minute`: DefaultWebhookTolerance is the default maximum age or future skew allowed
- `Version` = `"0.2.3"`: Version is the semantic version of the chatwoot-sdk-go module.

### Variáveis e Erros

- `ErrAuthNotAllowed`: ErrAuthNotAllowed is returned when authentication options are supplied to
- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidSignature`: ErrInvalidSignature is returned when a webhook signature or timestamp is
- `ErrMissingBaseURL`: ErrMissingBaseURL is returned when no base URL is configured via
- `ErrMissingCredentials`: ErrMissingCredentials is returned when an authenticated client constructor
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrUnprocessableEntity`: ErrUnprocessableEntity matches HTTP 422 Unprocessable Entity responses.
- `ErrWebhookPayloadTooLarge`: ErrWebhookPayloadTooLarge is returned when a webhook payload exceeds the
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable matches errors where the server accepted a write

### Funções

```go
func ComputeIdentifierHash(identifier string, hmacToken Secret) (string, error)
```

- **Parâmetros:** `identifier string`, `hmacToken Secret`
- **Retornos:** `string`, `error`

ComputeIdentifierHash computes the Chatwoot HMAC-SHA256 identity validation
digest (lowercase hex) for a contact identifier using the inbox's HMAC token.
Pass the resulting hash as identifier_hash in Client API calls when HMAC
identity validation is enabled on the inbox.

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhook validates the Chatwoot HMAC-SHA256 signature over
"<timestamp>.<raw_body>" using constant-time comparison, enforces timestamp
replay tolerance, and rejects payloads larger than the configured byte limit.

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

APIError represents an HTTP error response returned by the Chatwoot API.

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
[APIError.StatusCode].

#### `type Account` (struct)

```go
type Account struct {
	// ID is the account identifier.
	ID int64 `json:"id"`
	// Name is the account name.
	Name string `json:"name"`
	// Locale is the account default locale (for example, "pt_BR" or "en").
	Locale string `json:"locale,omitempty"`
	// Domain is the optional account domain.
	Domain string `json:"domain,omitempty"`
	// SupportEmail is the account support email address.
	SupportEmail string `json:"support_email,omitempty"`
	// Status is the account lifecycle status.
	Status string `json:"status,omitempty"`
	// AutoResolveDuration is the auto-resolve inactivity duration in days, if set.
	AutoResolveDuration *int `json:"auto_resolve_duration,omitempty"`
	// Features holds free-form feature flags enabled on the account.
	Features json.RawMessage `json:"features,omitempty"`
	// Settings holds structured auto-resolve account settings.
	Settings *AccountSettings `json:"settings,omitempty"`
	// CustomAttributes holds structured account metadata and subscription fields.
	CustomAttributes *AccountCustomAttributes `json:"custom_attributes,omitempty"`
	// CacheKeys holds free-form cache invalidation timestamps returned by the server.
	CacheKeys json.RawMessage `json:"cache_keys,omitempty"`
	// LatestChatwootVersion is the latest available Chatwoot version string.
	LatestChatwootVersion string `json:"latest_chatwoot_version,omitempty"`
	// SubscribedFeatures lists enabled enterprise/plan features.
	SubscribedFeatures json.RawMessage `json:"subscribed_features,omitempty"`
	// CreatedAt is when the account was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the account was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Account represents a Chatwoot account returned by the Application API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the account identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the account name.
- `Locale` (`string`) — tag ``json:"locale,omitempty"``: Locale is the account default locale (for example, "pt_BR" or "en").
- `Domain` (`string`) — tag ``json:"domain,omitempty"``: Domain is the optional account domain.
- `SupportEmail` (`string`) — tag ``json:"support_email,omitempty"``: SupportEmail is the account support email address.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the account lifecycle status.
- `AutoResolveDuration` (`*int`) — tag ``json:"auto_resolve_duration,omitempty"``: AutoResolveDuration is the auto-resolve inactivity duration in days, if set.
- `Features` (`json.RawMessage`) — tag ``json:"features,omitempty"``: Features holds free-form feature flags enabled on the account.
- `Settings` (`*AccountSettings`) — tag ``json:"settings,omitempty"``: Settings holds structured auto-resolve account settings.
- `CustomAttributes` (`*AccountCustomAttributes`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes holds structured account metadata and subscription fields.
- `CacheKeys` (`json.RawMessage`) — tag ``json:"cache_keys,omitempty"``: CacheKeys holds free-form cache invalidation timestamps returned by the server.
- `LatestChatwootVersion` (`string`) — tag ``json:"latest_chatwoot_version,omitempty"``: LatestChatwootVersion is the latest available Chatwoot version string.
- `SubscribedFeatures` (`json.RawMessage`) — tag ``json:"subscribed_features,omitempty"``: SubscribedFeatures lists enabled enterprise/plan features.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the account was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the account was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (a Account) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Account] fields merged with unknown fields preserved in Extra.

```go
func (a *Account) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Account] fields and preserves unknown JSON keys in Extra.

#### `type AccountAgentBotsService` (struct)

```go
type AccountAgentBotsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

AccountAgentBotsService handles account-scoped Agent Bot endpoints
(/api/v1/accounts/{account_id}/agent_bots).

**Métodos:**

```go
func (s *AccountAgentBotsService) Create(ctx context.Context, accountID int64, in AgentBotCreate) (AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in AgentBotCreate`
- **Retornos:** `AgentBot`, `*Response`, `error`

Create creates an account-scoped agent bot
(POST /api/v1/accounts/{account_id}/agent_bots).
This write operation is never retried automatically on failure.

```go
func (s *AccountAgentBotsService) Delete(ctx context.Context, accountID, botID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `botID int64`
- **Retornos:** `*Response`, `error`

Delete removes botID (DELETE /api/v1/accounts/{account_id}/agent_bots/{id}).
WARNING: This destructive operation permanently removes the agent bot and is
never retried automatically on failure.

```go
func (s *AccountAgentBotsService) Get(ctx context.Context, accountID, botID int64) (AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `botID int64`
- **Retornos:** `AgentBot`, `*Response`, `error`

Get retrieves botID (GET /api/v1/accounts/{account_id}/agent_bots/{id}).

```go
func (s *AccountAgentBotsService) List(ctx context.Context, accountID int64) ([]AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]AgentBot`, `*Response`, `error`

List lists all account-scoped agent bots
(GET /api/v1/accounts/{account_id}/agent_bots).

```go
func (s *AccountAgentBotsService) Update(ctx context.Context, accountID, botID int64, in AgentBotUpdate) (AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `botID int64`, `in AgentBotUpdate`
- **Retornos:** `AgentBot`, `*Response`, `error`

Update modifies botID (PATCH /api/v1/accounts/{account_id}/agent_bots/{id}).
This write operation is never retried automatically on failure.

#### `type AccountCustomAttributes` (struct)

```go
type AccountCustomAttributes struct {
	// CompanySize is the reported company size bracket.
	CompanySize string `json:"company_size,omitempty"`
	// Industry is the account industry category.
	Industry string `json:"industry,omitempty"`
	// Logo is the account logo URL.
	Logo string `json:"logo,omitempty"`
	// MarkedForDeletionAt is when the account was scheduled for deletion.
	MarkedForDeletionAt Timestamp `json:"marked_for_deletion_at,omitzero"`
	// MarkedForDeletionReason is the reason recorded for scheduled deletion.
	MarkedForDeletionReason string `json:"marked_for_deletion_reason,omitempty"`
	// OnboardingStep is the current onboarding step name.
	OnboardingStep string `json:"onboarding_step,omitempty"`
	// PlanName is the subscription plan name when present.
	PlanName string `json:"plan_name,omitempty"`
	// SubscribedQuantity is the subscribed seat or unit quantity when present.
	SubscribedQuantity *int `json:"subscribed_quantity,omitempty"`
	// SubscriptionEndsOn is the subscription end date string when present.
	SubscriptionEndsOn string `json:"subscription_ends_on,omitempty"`
	// SubscriptionStatus is the subscription lifecycle status when present.
	SubscriptionStatus string `json:"subscription_status,omitempty"`
	// Timezone is the account timezone identifier.
	Timezone string `json:"timezone,omitempty"`
}
```

AccountCustomAttributes represents structured custom attributes returned on
an [Account].

**Campos:**

- `CompanySize` (`string`) — tag ``json:"company_size,omitempty"``: CompanySize is the reported company size bracket.
- `Industry` (`string`) — tag ``json:"industry,omitempty"``: Industry is the account industry category.
- `Logo` (`string`) — tag ``json:"logo,omitempty"``: Logo is the account logo URL.
- `MarkedForDeletionAt` (`Timestamp`) — tag ``json:"marked_for_deletion_at,omitzero"``: MarkedForDeletionAt is when the account was scheduled for deletion.
- `MarkedForDeletionReason` (`string`) — tag ``json:"marked_for_deletion_reason,omitempty"``: MarkedForDeletionReason is the reason recorded for scheduled deletion.
- `OnboardingStep` (`string`) — tag ``json:"onboarding_step,omitempty"``: OnboardingStep is the current onboarding step name.
- `PlanName` (`string`) — tag ``json:"plan_name,omitempty"``: PlanName is the subscription plan name when present.
- `SubscribedQuantity` (`*int`) — tag ``json:"subscribed_quantity,omitempty"``: SubscribedQuantity is the subscribed seat or unit quantity when present.
- `SubscriptionEndsOn` (`string`) — tag ``json:"subscription_ends_on,omitempty"``: SubscriptionEndsOn is the subscription end date string when present.
- `SubscriptionStatus` (`string`) — tag ``json:"subscription_status,omitempty"``: SubscriptionStatus is the subscription lifecycle status when present.
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the account timezone identifier.

#### `type AccountService` (struct)

```go
type AccountService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

AccountService handles Application API account endpoints
(/api/v1/accounts/{account_id}).

**Métodos:**

```go
func (s *AccountService) Get(ctx context.Context, accountID int64) (Account, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `Account`, `*Response`, `error`

Get retrieves details of accountID (GET /api/v1/accounts/{account_id}).

```go
func (s *AccountService) Update(ctx context.Context, accountID int64, in AccountUpdate) (Account, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in AccountUpdate`
- **Retornos:** `Account`, `*Response`, `error`

Update modifies accountID (PATCH /api/v1/accounts/{account_id}).
This write operation is never retried automatically on failure.

#### `type AccountSettings` (struct)

```go
type AccountSettings struct {
	// AutoResolveAfter is the auto-resolve inactivity duration in minutes.
	AutoResolveAfter *int `json:"auto_resolve_after,omitempty"`
	// AutoResolveIgnoreWaiting skips auto-resolve for waiting conversations when true.
	AutoResolveIgnoreWaiting bool `json:"auto_resolve_ignore_waiting,omitempty"`
	// AutoResolveMessage is the message sent when auto-resolving a conversation.
	AutoResolveMessage string `json:"auto_resolve_message,omitempty"`
}
```

AccountSettings represents structured auto-resolve settings on an [Account].

**Campos:**

- `AutoResolveAfter` (`*int`) — tag ``json:"auto_resolve_after,omitempty"``: AutoResolveAfter is the auto-resolve inactivity duration in minutes.
- `AutoResolveIgnoreWaiting` (`bool`) — tag ``json:"auto_resolve_ignore_waiting,omitempty"``: AutoResolveIgnoreWaiting skips auto-resolve for waiting conversations when true.
- `AutoResolveMessage` (`string`) — tag ``json:"auto_resolve_message,omitempty"``: AutoResolveMessage is the message sent when auto-resolving a conversation.

#### `type AccountUpdate` (struct)

```go
type AccountUpdate struct {
	// Name updates the account name.
	Name *string `json:"name,omitempty"`
	// Locale updates the default account locale.
	Locale *string `json:"locale,omitempty"`
	// Domain updates the account domain.
	Domain *string `json:"domain,omitempty"`
	// SupportEmail updates the account support email.
	SupportEmail *string `json:"support_email,omitempty"`
	// AutoResolveDuration updates the auto-resolve inactivity duration in days.
	AutoResolveDuration *int `json:"auto_resolve_duration,omitempty"`
	// AutoResolveAfter updates auto-resolve inactivity duration in minutes.
	AutoResolveAfter *int `json:"auto_resolve_after,omitempty"`
	// AutoResolveIgnoreWaiting skips auto-resolve for waiting conversations when true.
	AutoResolveIgnoreWaiting *bool `json:"auto_resolve_ignore_waiting,omitempty"`
	// AutoResolveMessage sets the message sent when auto-resolving a conversation.
	AutoResolveMessage *string `json:"auto_resolve_message,omitempty"`
	// CompanySize updates the company size metadata.
	CompanySize *string `json:"company_size,omitempty"`
	// Industry updates the account industry metadata.
	Industry *string `json:"industry,omitempty"`
	// Timezone updates the account timezone.
	Timezone *string `json:"timezone,omitempty"`
	// Settings updates account settings fields.
	Settings map[string]any `json:"settings,omitempty"`
}
```

AccountUpdate holds partial update fields for [AccountService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the account name.
- `Locale` (`*string`) — tag ``json:"locale,omitempty"``: Locale updates the default account locale.
- `Domain` (`*string`) — tag ``json:"domain,omitempty"``: Domain updates the account domain.
- `SupportEmail` (`*string`) — tag ``json:"support_email,omitempty"``: SupportEmail updates the account support email.
- `AutoResolveDuration` (`*int`) — tag ``json:"auto_resolve_duration,omitempty"``: AutoResolveDuration updates the auto-resolve inactivity duration in days.
- `AutoResolveAfter` (`*int`) — tag ``json:"auto_resolve_after,omitempty"``: AutoResolveAfter updates auto-resolve inactivity duration in minutes.
- `AutoResolveIgnoreWaiting` (`*bool`) — tag ``json:"auto_resolve_ignore_waiting,omitempty"``: AutoResolveIgnoreWaiting skips auto-resolve for waiting conversations when true.
- `AutoResolveMessage` (`*string`) — tag ``json:"auto_resolve_message,omitempty"``: AutoResolveMessage sets the message sent when auto-resolving a conversation.
- `CompanySize` (`*string`) — tag ``json:"company_size,omitempty"``: CompanySize updates the company size metadata.
- `Industry` (`*string`) — tag ``json:"industry,omitempty"``: Industry updates the account industry metadata.
- `Timezone` (`*string`) — tag ``json:"timezone,omitempty"``: Timezone updates the account timezone.
- `Settings` (`map[string]any`) — tag ``json:"settings,omitempty"``: Settings updates account settings fields.

#### `type Agent` (struct)

```go
type Agent struct {
	// ID is the user/agent identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the agent's full name.
	Name string `json:"name"`
	// AvailableName is the public display name.
	AvailableName string `json:"available_name,omitempty"`
	// Email is the agent's email address.
	Email string `json:"email,omitempty"`
	// Role is the agent's role ("agent" or "administrator").
	Role AgentRole `json:"role,omitempty"`
	// AvailabilityStatus is the current availability ("online", "busy", "offline").
	AvailabilityStatus AvailabilityStatus `json:"availability_status,omitempty"`
	// AutoOffline reports whether auto-offline is enabled.
	AutoOffline bool `json:"auto_offline,omitempty"`
	// Confirmed reports whether the agent confirmed their email.
	Confirmed bool `json:"confirmed,omitempty"`
	// Thumbnail is the avatar image URL.
	Thumbnail string `json:"thumbnail,omitempty"`
	// CustomRoleID is the assigned custom enterprise role identifier when present.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Agent represents a Chatwoot account agent.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the user/agent identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the agent's full name.
- `AvailableName` (`string`) — tag ``json:"available_name,omitempty"``: AvailableName is the public display name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the agent's email address.
- `Role` (`AgentRole`) — tag ``json:"role,omitempty"``: Role is the agent's role ("agent" or "administrator").
- `AvailabilityStatus` (`AvailabilityStatus`) — tag ``json:"availability_status,omitempty"``: AvailabilityStatus is the current availability ("online", "busy", "offline").
- `AutoOffline` (`bool`) — tag ``json:"auto_offline,omitempty"``: AutoOffline reports whether auto-offline is enabled.
- `Confirmed` (`bool`) — tag ``json:"confirmed,omitempty"``: Confirmed reports whether the agent confirmed their email.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail is the avatar image URL.
- `CustomRoleID` (`*int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID is the assigned custom enterprise role identifier when present.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (a Agent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Agent] fields merged with unknown fields preserved in Extra.

```go
func (a *Agent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Agent] fields and preserves unknown JSON keys in Extra.

#### `type AgentBot` (struct)

```go
type AgentBot struct {
	// ID is the agent bot identifier.
	ID int64 `json:"id"`
	// Name is the bot display name.
	Name string `json:"name"`
	// Description explains what the bot does.
	Description string `json:"description,omitempty"`
	// OutgoingURL is the webhook URL that receives bot events.
	OutgoingURL string `json:"outgoing_url,omitempty"`
	// AccountID is the owning account ID for account-scoped bots.
	AccountID *int64 `json:"account_id,omitempty"`
	// AccessToken is the bot API token when returned by the server.
	AccessToken Secret `json:"access_token,omitzero"`
	// BotType identifies the bot implementation type.
	BotType string `json:"bot_type,omitempty"`
	// BotConfig holds optional bot-specific configuration.
	BotConfig map[string]any `json:"bot_config,omitempty"`
	// Thumbnail is the bot avatar image URL.
	Thumbnail string `json:"thumbnail,omitempty"`
	// SystemBot reports whether this is a system-managed agent bot.
	SystemBot bool `json:"system_bot,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AgentBot represents a Chatwoot Agent Bot returned by either the Application
API or the Platform API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the agent bot identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the bot display name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains what the bot does.
- `OutgoingURL` (`string`) — tag ``json:"outgoing_url,omitempty"``: OutgoingURL is the webhook URL that receives bot events.
- `AccountID` (`*int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account ID for account-scoped bots.
- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken is the bot API token when returned by the server.
- `BotType` (`string`) — tag ``json:"bot_type,omitempty"``: BotType identifies the bot implementation type.
- `BotConfig` (`map[string]any`) — tag ``json:"bot_config,omitempty"``: BotConfig holds optional bot-specific configuration.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail is the bot avatar image URL.
- `SystemBot` (`bool`) — tag ``json:"system_bot,omitempty"``: SystemBot reports whether this is a system-managed agent bot.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (a AgentBot) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [AgentBot] fields merged with unknown fields preserved in Extra.

```go
func (a *AgentBot) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [AgentBot] fields and preserves unknown JSON keys in Extra.

#### `type AgentBotCreate` (struct)

```go
type AgentBotCreate struct {
	// Name is the bot display name.
	Name string `json:"name"`
	// Description describes the bot.
	Description *string `json:"description,omitempty"`
	// OutgoingURL is the webhook URL called by Chatwoot for bot events.
	OutgoingURL *string `json:"outgoing_url,omitempty"`
	// Avatar sets an optional avatar payload.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL sets an optional avatar image URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// BotType specifies the bot implementation type.
	BotType *string `json:"bot_type,omitempty"`
	// BotConfig configures bot-specific settings.
	BotConfig map[string]any `json:"bot_config,omitempty"`
	// AccountID optionally binds the bot to an account (Platform API).
	AccountID *int64 `json:"account_id,omitempty"`
}
```

AgentBotCreate holds input fields for creating an Agent Bot.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the bot display name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description describes the bot.
- `OutgoingURL` (`*string`) — tag ``json:"outgoing_url,omitempty"``: OutgoingURL is the webhook URL called by Chatwoot for bot events.
- `Avatar` (`*string`) — tag ``json:"avatar,omitempty"``: Avatar sets an optional avatar payload.
- `AvatarURL` (`*string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL sets an optional avatar image URL.
- `BotType` (`*string`) — tag ``json:"bot_type,omitempty"``: BotType specifies the bot implementation type.
- `BotConfig` (`map[string]any`) — tag ``json:"bot_config,omitempty"``: BotConfig configures bot-specific settings.
- `AccountID` (`*int64`) — tag ``json:"account_id,omitempty"``: AccountID optionally binds the bot to an account (Platform API).

#### `type AgentBotUpdate` (struct)

```go
type AgentBotUpdate struct {
	// Name updates the bot display name.
	Name *string `json:"name,omitempty"`
	// Description updates the bot description.
	Description *string `json:"description,omitempty"`
	// OutgoingURL updates the webhook URL.
	OutgoingURL *string `json:"outgoing_url,omitempty"`
	// Avatar updates the bot avatar payload.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL updates the bot avatar URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// BotType updates the bot implementation type.
	BotType *string `json:"bot_type,omitempty"`
	// BotConfig updates bot-specific settings.
	BotConfig map[string]any `json:"bot_config,omitempty"`
	// AccountID updates the bound account identifier (Platform API).
	AccountID *int64 `json:"account_id,omitempty"`
}
```

AgentBotUpdate holds partial update fields for updating an Agent Bot.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the bot display name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the bot description.
- `OutgoingURL` (`*string`) — tag ``json:"outgoing_url,omitempty"``: OutgoingURL updates the webhook URL.
- `Avatar` (`*string`) — tag ``json:"avatar,omitempty"``: Avatar updates the bot avatar payload.
- `AvatarURL` (`*string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL updates the bot avatar URL.
- `BotType` (`*string`) — tag ``json:"bot_type,omitempty"``: BotType updates the bot implementation type.
- `BotConfig` (`map[string]any`) — tag ``json:"bot_config,omitempty"``: BotConfig updates bot-specific settings.
- `AccountID` (`*int64`) — tag ``json:"account_id,omitempty"``: AccountID updates the bound account identifier (Platform API).

#### `type AgentConversationMetrics` (struct)

```go
type AgentConversationMetrics struct {
	// ID is the agent user identifier.
	ID int64 `json:"id"`
	// Name is the agent display name.
	Name string `json:"name"`
	// Email is the agent email address.
	Email string `json:"email,omitempty"`
	// Thumbnail is the agent avatar URL.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Availability is the agent availability status.
	Availability string `json:"availability,omitempty"`
	// Metric holds the agent's live open and unattended conversation counters.
	Metric ConversationMetrics `json:"metric"`
}
```

AgentConversationMetrics holds live conversation counters for a single agent
returned by GET /api/v2/accounts/{account_id}/reports/conversations/ with
type=agent.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the agent user identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the agent display name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the agent email address.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail is the agent avatar URL.
- `Availability` (`string`) — tag ``json:"availability,omitempty"``: Availability is the agent availability status.
- `Metric` (`ConversationMetrics`) — tag ``json:"metric"``: Metric holds the agent's live open and unattended conversation counters.

#### `type AgentCreate` (struct)

```go
type AgentCreate struct {
	// Name is the agent's full name.
	Name string `json:"name"`
	// Email is the agent's email address.
	Email string `json:"email"`
	// Role is "agent" or "administrator".
	Role AgentRole `json:"role"`
	// Availability sets the initial availability status ("available", "busy", "offline").
	Availability AvailabilityStatus `json:"availability,omitempty"`
	// AvailabilityStatus sets the initial availability status.
	AvailabilityStatus AvailabilityStatus `json:"availability_status,omitempty"`
	// AutoOffline enables or disables auto-offline.
	AutoOffline *bool `json:"auto_offline,omitempty"`
	// CustomRoleID assigns a custom enterprise role identifier when set.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}
```

AgentCreate holds input fields for [AgentsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the agent's full name.
- `Email` (`string`) — tag ``json:"email"``: Email is the agent's email address.
- `Role` (`AgentRole`) — tag ``json:"role"``: Role is "agent" or "administrator".
- `Availability` (`AvailabilityStatus`) — tag ``json:"availability,omitempty"``: Availability sets the initial availability status ("available", "busy", "offline").
- `AvailabilityStatus` (`AvailabilityStatus`) — tag ``json:"availability_status,omitempty"``: AvailabilityStatus sets the initial availability status.
- `AutoOffline` (`*bool`) — tag ``json:"auto_offline,omitempty"``: AutoOffline enables or disables auto-offline.
- `CustomRoleID` (`*int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID assigns a custom enterprise role identifier when set.

#### `type AgentRole` (named)

```go
type AgentRole string
```

AgentRole identifies the role assigned to a user in a Chatwoot account.

#### `type AgentUpdate` (struct)

```go
type AgentUpdate struct {
	// Role updates the agent's role.
	Role *AgentRole `json:"role,omitempty"`
	// Availability updates the agent's availability status.
	Availability *AvailabilityStatus `json:"availability,omitempty"`
	// AutoOffline updates the auto-offline setting.
	AutoOffline *bool `json:"auto_offline,omitempty"`
	// CustomRoleID updates the custom role identifier.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}
```

AgentUpdate holds partial update fields for [AgentsService.Update].

**Campos:**

- `Role` (`*AgentRole`) — tag ``json:"role,omitempty"``: Role updates the agent's role.
- `Availability` (`*AvailabilityStatus`) — tag ``json:"availability,omitempty"``: Availability updates the agent's availability status.
- `AutoOffline` (`*bool`) — tag ``json:"auto_offline,omitempty"``: AutoOffline updates the auto-offline setting.
- `CustomRoleID` (`*int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID updates the custom role identifier.

#### `type AgentsService` (struct)

```go
type AgentsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

AgentsService handles Application API agent endpoints
(/api/v1/accounts/{account_id}/agents).

**Métodos:**

```go
func (s *AgentsService) Create(ctx context.Context, accountID int64, in AgentCreate) (Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in AgentCreate`
- **Retornos:** `Agent`, `*Response`, `error`

Create adds a new agent to accountID (POST /api/v1/accounts/{account_id}/agents).
This write operation is never retried automatically on failure.

```go
func (s *AgentsService) Delete(ctx context.Context, accountID, agentID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `agentID int64`
- **Retornos:** `*Response`, `error`

Delete removes agentID from accountID (DELETE /api/v1/accounts/{account_id}/agents/{id}).
WARNING: This destructive operation revokes account membership for the agent
and is never retried automatically on failure.

```go
func (s *AgentsService) List(ctx context.Context, accountID int64) ([]Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]Agent`, `*Response`, `error`

List lists all agents in accountID (GET /api/v1/accounts/{account_id}/agents).

```go
func (s *AgentsService) Update(ctx context.Context, accountID, agentID int64, in AgentUpdate) (Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `agentID int64`, `in AgentUpdate`
- **Retornos:** `Agent`, `*Response`, `error`

Update modifies agentID in accountID (PATCH /api/v1/accounts/{account_id}/agents/{id}).
This write operation is never retried automatically on failure.

#### `type Article` (struct)

```go
type Article struct {
	// ID is the article identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Title is the article title.
	Title string `json:"title"`
	// Slug is the article URL slug.
	Slug string `json:"slug,omitempty"`
	// Content is the article body content.
	Content string `json:"content,omitempty"`
	// Description is the article summary.
	Description string `json:"description,omitempty"`
	// Status is the publication state (for example, "draft", "published").
	Status string `json:"status,omitempty"`
	// Position is the article display ordering position.
	Position int `json:"position,omitempty"`
	// CategoryID is the owning category identifier.
	CategoryID int64 `json:"category_id,omitempty"`
	// FolderID is the owning folder identifier when present.
	FolderID *int64 `json:"folder_id,omitempty"`
	// PortalID is the owning portal identifier.
	PortalID int64 `json:"portal_id,omitempty"`
	// AssociatedArticleID links translated or related articles.
	AssociatedArticleID *int64 `json:"associated_article_id,omitempty"`
	// AuthorID is the author agent identifier.
	AuthorID int64 `json:"author_id,omitempty"`
	// Views is the article view count.
	Views int64 `json:"views,omitempty"`
	// Meta holds raw SEO/article metadata.
	Meta json.RawMessage `json:"meta,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Article represents a Help Center article.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the article identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the article title.
- `Slug` (`string`) — tag ``json:"slug,omitempty"``: Slug is the article URL slug.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the article body content.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the article summary.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the publication state (for example, "draft", "published").
- `Position` (`int`) — tag ``json:"position,omitempty"``: Position is the article display ordering position.
- `CategoryID` (`int64`) — tag ``json:"category_id,omitempty"``: CategoryID is the owning category identifier.
- `FolderID` (`*int64`) — tag ``json:"folder_id,omitempty"``: FolderID is the owning folder identifier when present.
- `PortalID` (`int64`) — tag ``json:"portal_id,omitempty"``: PortalID is the owning portal identifier.
- `AssociatedArticleID` (`*int64`) — tag ``json:"associated_article_id,omitempty"``: AssociatedArticleID links translated or related articles.
- `AuthorID` (`int64`) — tag ``json:"author_id,omitempty"``: AuthorID is the author agent identifier.
- `Views` (`int64`) — tag ``json:"views,omitempty"``: Views is the article view count.
- `Meta` (`json.RawMessage`) — tag ``json:"meta,omitempty"``: Meta holds raw SEO/article metadata.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (a Article) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Article] fields merged with unknown fields preserved in Extra.

```go
func (a *Article) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Article] fields and preserves unknown JSON keys in Extra.

#### `type ArticleCreate` (struct)

```go
type ArticleCreate struct {
	// Title is the article title.
	Title string `json:"title"`
	// Slug is the URL slug.
	Slug string `json:"slug"`
	// Content is the article body.
	Content string `json:"content"`
	// Description is an optional article summary.
	Description *string `json:"description,omitempty"`
	// Locale sets the article locale (for example, "en" or "pt_BR").
	Locale *string `json:"locale,omitempty"`
	// CategoryID links the article to a category.
	CategoryID *int64 `json:"category_id,omitempty"`
	// AssociatedArticleID links the article to a sibling locale article.
	AssociatedArticleID *int64 `json:"associated_article_id,omitempty"`
	// AuthorID sets the article author.
	AuthorID *int64 `json:"author_id,omitempty"`
	// Status sets the initial status (0=draft, 1=published, or string).
	Status any `json:"status,omitempty"`
	// Position sets the sort order.
	Position *int `json:"position,omitempty"`
	// Meta sets optional SEO metadata.
	Meta map[string]any `json:"meta,omitempty"`
}
```

ArticleCreate holds input fields for [HelpCenterService.CreateArticle].

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the article title.
- `Slug` (`string`) — tag ``json:"slug"``: Slug is the URL slug.
- `Content` (`string`) — tag ``json:"content"``: Content is the article body.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is an optional article summary.
- `Locale` (`*string`) — tag ``json:"locale,omitempty"``: Locale sets the article locale (for example, "en" or "pt_BR").
- `CategoryID` (`*int64`) — tag ``json:"category_id,omitempty"``: CategoryID links the article to a category.
- `AssociatedArticleID` (`*int64`) — tag ``json:"associated_article_id,omitempty"``: AssociatedArticleID links the article to a sibling locale article.
- `AuthorID` (`*int64`) — tag ``json:"author_id,omitempty"``: AuthorID sets the article author.
- `Status` (`any`) — tag ``json:"status,omitempty"``: Status sets the initial status (0=draft, 1=published, or string).
- `Position` (`*int`) — tag ``json:"position,omitempty"``: Position sets the sort order.
- `Meta` (`map[string]any`) — tag ``json:"meta,omitempty"``: Meta sets optional SEO metadata.

#### `type Attachment` (struct)

```go
type Attachment struct {
	// Filename is the name reported in the multipart Content-Disposition header.
	// It must be non-empty and must not contain ASCII control characters.
	Filename string
	// ContentType is the optional MIME media type for the part (validated with
	// [mime.ParseMediaType]); defaults to application/octet-stream when empty.
	ContentType string
	// Reader streams the raw attachment bytes.
	Reader io.Reader
}
```

Attachment describes a file streamed in a multipart/form-data upload without
buffering the entire file in memory.

The SDK never closes Reader, even when it implements [io.Closer]; the caller
owns Reader's lifecycle. If the request context is canceled or times out
while streaming, callers must not reuse Reader afterwards.

**Campos:**

- `Filename` (`string`): Filename is the name reported in the multipart Content-Disposition header.
- `ContentType` (`string`): ContentType is the optional MIME media type for the part (validated with
- `Reader` (`io.Reader`): Reader streams the raw attachment bytes.

#### `type AuditLog` (struct)

```go
type AuditLog struct {
	// ID is the audit log entry identifier.
	ID int64 `json:"id"`
	// AuditableID is the affected record identifier.
	AuditableID int64 `json:"auditable_id,omitempty"`
	// AuditableType is the affected model class name.
	AuditableType string `json:"auditable_type,omitempty"`
	// Auditable holds the raw affected record summary when returned.
	Auditable json.RawMessage `json:"auditable,omitempty"`
	// AssociatedID is the optional associated parent record identifier.
	AssociatedID *int64 `json:"associated_id,omitempty"`
	// AssociatedType is the optional associated parent model class name.
	AssociatedType string `json:"associated_type,omitempty"`
	// Action is the performed operation (for example, "create", "update", "destroy").
	Action string `json:"action,omitempty"`
	// UserID is the acting user identifier.
	UserID int64 `json:"user_id,omitempty"`
	// UserType is the acting user class name.
	UserType string `json:"user_type,omitempty"`
	// Username is the acting user's name or email.
	Username string `json:"username,omitempty"`
	// Version is the sequential audit revision number.
	Version int `json:"version,omitempty"`
	// Comment is an optional audit annotation.
	Comment string `json:"comment,omitempty"`
	// RemoteAddress is the client IP address recorded for the action.
	RemoteAddress string `json:"remote_address,omitempty"`
	// Location is the optional geographic location derived from RemoteAddress.
	Location string `json:"location,omitempty"`
	// RequestUUID is the unique HTTP request correlation UUID.
	RequestUUID string `json:"request_uuid,omitempty"`
	// AuditedChanges holds the raw diff of changed attributes.
	AuditedChanges json.RawMessage `json:"audited_changes,omitempty"`
	// CreatedAt is when the audit entry was recorded.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuditLog represents a single account audit trail entry.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the audit log entry identifier.
- `AuditableID` (`int64`) — tag ``json:"auditable_id,omitempty"``: AuditableID is the affected record identifier.
- `AuditableType` (`string`) — tag ``json:"auditable_type,omitempty"``: AuditableType is the affected model class name.
- `Auditable` (`json.RawMessage`) — tag ``json:"auditable,omitempty"``: Auditable holds the raw affected record summary when returned.
- `AssociatedID` (`*int64`) — tag ``json:"associated_id,omitempty"``: AssociatedID is the optional associated parent record identifier.
- `AssociatedType` (`string`) — tag ``json:"associated_type,omitempty"``: AssociatedType is the optional associated parent model class name.
- `Action` (`string`) — tag ``json:"action,omitempty"``: Action is the performed operation (for example, "create", "update", "destroy").
- `UserID` (`int64`) — tag ``json:"user_id,omitempty"``: UserID is the acting user identifier.
- `UserType` (`string`) — tag ``json:"user_type,omitempty"``: UserType is the acting user class name.
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the acting user's name or email.
- `Version` (`int`) — tag ``json:"version,omitempty"``: Version is the sequential audit revision number.
- `Comment` (`string`) — tag ``json:"comment,omitempty"``: Comment is an optional audit annotation.
- `RemoteAddress` (`string`) — tag ``json:"remote_address,omitempty"``: RemoteAddress is the client IP address recorded for the action.
- `Location` (`string`) — tag ``json:"location,omitempty"``: Location is the optional geographic location derived from RemoteAddress.
- `RequestUUID` (`string`) — tag ``json:"request_uuid,omitempty"``: RequestUUID is the unique HTTP request correlation UUID.
- `AuditedChanges` (`json.RawMessage`) — tag ``json:"audited_changes,omitempty"``: AuditedChanges holds the raw diff of changed attributes.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the audit entry was recorded.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (a AuditLog) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [AuditLog] fields merged with unknown fields preserved in Extra.

```go
func (a *AuditLog) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [AuditLog] fields and preserves unknown JSON keys in Extra.

#### `type AuditLogListOptions` (struct)

```go
type AuditLogListOptions struct {
	// Page is the 1-based page number.
	Page int
	// Query filters audit logs by search text.
	Query string
	// Types filters by comma-separated auditable types.
	Types string
	// Since is the Unix start timestamp in seconds.
	Since int64
	// Until is the Unix end timestamp in seconds.
	Until int64
	// Sort orders returned audit logs.
	Sort string
}
```

AuditLogListOptions configures [AuditLogsService.List] and [AuditLogsService.All].

**Campos:**

- `Page` (`int`): Page is the 1-based page number.
- `Query` (`string`): Query filters audit logs by search text.
- `Types` (`string`): Types filters by comma-separated auditable types.
- `Since` (`int64`): Since is the Unix start timestamp in seconds.
- `Until` (`int64`): Until is the Unix end timestamp in seconds.
- `Sort` (`string`): Sort orders returned audit logs.

#### `type AuditLogsService` (struct)

```go
type AuditLogsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

AuditLogsService handles Application API audit log endpoints
(/api/v1/accounts/{account_id}/audit_logs).

**Métodos:**

```go
func (s *AuditLogsService) All(ctx context.Context, accountID int64, opts AuditLogListOptions) iter.Seq2[AuditLog, error]
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts AuditLogListOptions`
- **Retornos:** `iter.Seq2[AuditLog, error]`

All returns an iterator over all audit logs matching opts across pages.

```go
func (s *AuditLogsService) List(ctx context.Context, accountID int64, opts AuditLogListOptions) (Page[AuditLog], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts AuditLogListOptions`
- **Retornos:** `Page[AuditLog]`, `*Response`, `error`

List returns a page of audit logs in accountID
(GET /api/v1/accounts/{account_id}/audit_logs).

#### `type Authenticator` (interface)

```go
type Authenticator interface {
	// Authenticate mutates req to attach authentication material.
	Authenticate(ctx context.Context, req *http.Request) error
}
```

Authenticator applies authentication credentials to an outgoing HTTP request.
Implementations must be safe for concurrent use if shared by a client.

**Métodos da interface:**

- `Authenticate` (`func(ctx context.Context, req *http.Request) error`): Authenticate mutates req to attach authentication material.

**Construtores:**

```go
func APIKeyAuth(token Secret) Authenticator
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Authenticator`

APIKeyAuth returns an [Authenticator] that sends token in the legacy
"api_access_token" header for self-hosted Chatwoot instances running versions
prior to v4.19.0.

```go
func APIKeyHeader(name string, key Secret) Authenticator
```

- **Parâmetros:** `name string`, `key Secret`
- **Retornos:** `Authenticator`

APIKeyHeader returns an [Authenticator] that sends key in the named HTTP
request header.

```go
func BearerAuth(token Secret) Authenticator
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Authenticator`

BearerAuth returns an [Authenticator] that sets the Authorization header to
"Bearer <token>". This is the default authentication header supported by
Chatwoot v4.19.0 and later.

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

#### `type AutomationRule` (struct)

```go
type AutomationRule struct {
	// ID is the automation rule identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the display name of the rule.
	Name string `json:"name"`
	// Description explains what the rule automates.
	Description string `json:"description,omitempty"`
	// EventName is the triggering event (for example, "conversation_created").
	EventName string `json:"event_name"`
	// Conditions holds the rule trigger conditions.
	Conditions []AutomationRuleCondition `json:"conditions,omitempty"`
	// Actions holds the actions executed when Conditions match.
	Actions []AutomationRuleAction `json:"actions,omitempty"`
	// Active reports whether the rule is currently enabled.
	Active bool `json:"active"`
	// CreatedOn is the Unix/ISO creation timestamp returned by Chatwoot.
	CreatedOn Timestamp `json:"created_on,omitzero"`
	// CreatedAt is when the rule was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the rule was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AutomationRule represents an event-driven automation rule in Chatwoot.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the automation rule identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the display name of the rule.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains what the rule automates.
- `EventName` (`string`) — tag ``json:"event_name"``: EventName is the triggering event (for example, "conversation_created").
- `Conditions` (`[]AutomationRuleCondition`) — tag ``json:"conditions,omitempty"``: Conditions holds the rule trigger conditions.
- `Actions` (`[]AutomationRuleAction`) — tag ``json:"actions,omitempty"``: Actions holds the actions executed when Conditions match.
- `Active` (`bool`) — tag ``json:"active"``: Active reports whether the rule is currently enabled.
- `CreatedOn` (`Timestamp`) — tag ``json:"created_on,omitzero"``: CreatedOn is the Unix/ISO creation timestamp returned by Chatwoot.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the rule was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the rule was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (a AutomationRule) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [AutomationRule] fields merged with unknown fields preserved in Extra.

```go
func (a *AutomationRule) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [AutomationRule] fields and preserves unknown JSON keys in Extra.

#### `type AutomationRuleAction` (struct)

```go
type AutomationRuleAction struct {
	// ActionName is the action identifier (for example, "add_label").
	ActionName string `json:"action_name"`
	// ActionParams holds the parameters passed to the action.
	ActionParams []any `json:"action_params,omitempty"`
}
```

AutomationRuleAction describes one action executed when an [AutomationRule]
matches.

**Campos:**

- `ActionName` (`string`) — tag ``json:"action_name"``: ActionName is the action identifier (for example, "add_label").
- `ActionParams` (`[]any`) — tag ``json:"action_params,omitempty"``: ActionParams holds the parameters passed to the action.

#### `type AutomationRuleCondition` (struct)

```go
type AutomationRuleCondition struct {
	// AttributeKey is the attribute being evaluated (for example, "content").
	AttributeKey string `json:"attribute_key"`
	// FilterOperator is the comparison operator (for example, "contains").
	FilterOperator string `json:"filter_operator"`
	// QueryOperator combines this condition with the next ("and" or "or").
	QueryOperator string `json:"query_operator,omitempty"`
	// Values holds the comparison values.
	Values []any `json:"values,omitempty"`
}
```

AutomationRuleCondition describes one condition entry on an [AutomationRule].

**Campos:**

- `AttributeKey` (`string`) — tag ``json:"attribute_key"``: AttributeKey is the attribute being evaluated (for example, "content").
- `FilterOperator` (`string`) — tag ``json:"filter_operator"``: FilterOperator is the comparison operator (for example, "contains").
- `QueryOperator` (`string`) — tag ``json:"query_operator,omitempty"``: QueryOperator combines this condition with the next ("and" or "or").
- `Values` (`[]any`) — tag ``json:"values,omitempty"``: Values holds the comparison values.

#### `type AutomationRuleCreate` (struct)

```go
type AutomationRuleCreate struct {
	// Name is the display name of the rule.
	Name string `json:"name"`
	// Description is an optional description.
	Description *string `json:"description,omitempty"`
	// EventName is the triggering event name.
	EventName string `json:"event_name"`
	// Conditions defines the trigger conditions.
	Conditions []AutomationRuleCondition `json:"conditions"`
	// Actions defines the actions executed when Conditions match.
	Actions []AutomationRuleAction `json:"actions"`
	// Active enables or disables the rule on creation.
	Active *bool `json:"active,omitempty"`
}
```

AutomationRuleCreate holds input fields for [AutomationRulesService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the display name of the rule.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is an optional description.
- `EventName` (`string`) — tag ``json:"event_name"``: EventName is the triggering event name.
- `Conditions` (`[]AutomationRuleCondition`) — tag ``json:"conditions"``: Conditions defines the trigger conditions.
- `Actions` (`[]AutomationRuleAction`) — tag ``json:"actions"``: Actions defines the actions executed when Conditions match.
- `Active` (`*bool`) — tag ``json:"active,omitempty"``: Active enables or disables the rule on creation.

#### `type AutomationRuleUpdate` (struct)

```go
type AutomationRuleUpdate struct {
	// Name updates the rule display name.
	Name *string `json:"name,omitempty"`
	// Description updates the rule description.
	Description *string `json:"description,omitempty"`
	// EventName updates the triggering event name.
	EventName *string `json:"event_name,omitempty"`
	// Conditions replaces the trigger conditions.
	Conditions []AutomationRuleCondition `json:"conditions,omitempty"`
	// Actions replaces the rule actions.
	Actions []AutomationRuleAction `json:"actions,omitempty"`
	// Active toggles whether the rule is active.
	Active *bool `json:"active,omitempty"`
}
```

AutomationRuleUpdate holds partial update fields for [AutomationRulesService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the rule display name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the rule description.
- `EventName` (`*string`) — tag ``json:"event_name,omitempty"``: EventName updates the triggering event name.
- `Conditions` (`[]AutomationRuleCondition`) — tag ``json:"conditions,omitempty"``: Conditions replaces the trigger conditions.
- `Actions` (`[]AutomationRuleAction`) — tag ``json:"actions,omitempty"``: Actions replaces the rule actions.
- `Active` (`*bool`) — tag ``json:"active,omitempty"``: Active toggles whether the rule is active.

#### `type AutomationRulesService` (struct)

```go
type AutomationRulesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

AutomationRulesService handles Application API automation rule endpoints
(/api/v1/accounts/{account_id}/automation_rules).

**Métodos:**

```go
func (s *AutomationRulesService) Create(ctx context.Context, accountID int64, in AutomationRuleCreate) (AutomationRule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in AutomationRuleCreate`
- **Retornos:** `AutomationRule`, `*Response`, `error`

Create creates a new automation rule in accountID
(POST /api/v1/accounts/{account_id}/automation_rules).
This write operation is never retried automatically on failure.

```go
func (s *AutomationRulesService) Delete(ctx context.Context, accountID, ruleID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `ruleID int64`
- **Retornos:** `*Response`, `error`

Delete removes ruleID (DELETE /api/v1/accounts/{account_id}/automation_rules/{id}).
WARNING: This destructive operation deletes the automation rule and is never
retried automatically on failure.

```go
func (s *AutomationRulesService) Get(ctx context.Context, accountID, ruleID int64) (AutomationRule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `ruleID int64`
- **Retornos:** `AutomationRule`, `*Response`, `error`

Get retrieves ruleID (GET /api/v1/accounts/{account_id}/automation_rules/{id}).

```go
func (s *AutomationRulesService) List(ctx context.Context, accountID int64) ([]AutomationRule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]AutomationRule`, `*Response`, `error`

List lists all automation rules in accountID
(GET /api/v1/accounts/{account_id}/automation_rules).

```go
func (s *AutomationRulesService) Update(ctx context.Context, accountID, ruleID int64, in AutomationRuleUpdate) (AutomationRule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `ruleID int64`, `in AutomationRuleUpdate`
- **Retornos:** `AutomationRule`, `*Response`, `error`

Update modifies ruleID (PATCH /api/v1/accounts/{account_id}/automation_rules/{id}).
This write operation is never retried automatically on failure.

#### `type AvailabilityStatus` (named)

```go
type AvailabilityStatus string
```

AvailabilityStatus identifies an agent's availability state.

#### `type BrandedEmailLayout` (struct)

```go
type BrandedEmailLayout struct {
	// Raw holds the full JSON configuration returned by Chatwoot.
	Raw json.RawMessage `json:"-"`
	// BrandedEmailLayout holds the nested layout object when returned wrapped.
	BrandedEmailLayout json.RawMessage `json:"branded_email_layout,omitempty"`
	// Enabled reports whether branded email layout is enabled when present.
	Enabled *bool `json:"enabled,omitempty"`
	// LogoURL is the optional logo URL.
	LogoURL string `json:"logo_url,omitempty"`
	// BrandName is the optional brand name.
	BrandName string `json:"brand_name,omitempty"`
	// FooterText is the optional footer text.
	FooterText string `json:"footer_text,omitempty"`
}
```

BrandedEmailLayout represents the account branded email layout configuration.

**Campos:**

- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw holds the full JSON configuration returned by Chatwoot.
- `BrandedEmailLayout` (`json.RawMessage`) — tag ``json:"branded_email_layout,omitempty"``: BrandedEmailLayout holds the nested layout object when returned wrapped.
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled reports whether branded email layout is enabled when present.
- `LogoURL` (`string`) — tag ``json:"logo_url,omitempty"``: LogoURL is the optional logo URL.
- `BrandName` (`string`) — tag ``json:"brand_name,omitempty"``: BrandName is the optional brand name.
- `FooterText` (`string`) — tag ``json:"footer_text,omitempty"``: FooterText is the optional footer text.

#### `type CSATConfig` (struct)

```go
type CSATConfig struct {
	// DisplayType is the visual display style ("emoji" or "star").
	DisplayType string `json:"display_type,omitempty"`
	// Message is the prompt text displayed with the survey.
	Message string `json:"message,omitempty"`
	// ButtonText is the label shown on the survey action button.
	ButtonText string `json:"button_text,omitempty"`
	// Language is the language code for the survey.
	Language string `json:"language,omitempty"`
	// ResponseWindowDays is the number of days responses remain accepted.
	ResponseWindowDays *int `json:"response_window_days,omitempty"`
	// SurveyRules restricts which conversations receive CSAT surveys.
	SurveyRules *CSATSurveyRules `json:"survey_rules,omitempty"`
}
```

CSATConfig configures CSAT survey presentation and rules on an inbox.

**Campos:**

- `DisplayType` (`string`) — tag ``json:"display_type,omitempty"``: DisplayType is the visual display style ("emoji" or "star").
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is the prompt text displayed with the survey.
- `ButtonText` (`string`) — tag ``json:"button_text,omitempty"``: ButtonText is the label shown on the survey action button.
- `Language` (`string`) — tag ``json:"language,omitempty"``: Language is the language code for the survey.
- `ResponseWindowDays` (`*int`) — tag ``json:"response_window_days,omitempty"``: ResponseWindowDays is the number of days responses remain accepted.
- `SurveyRules` (`*CSATSurveyRules`) — tag ``json:"survey_rules,omitempty"``: SurveyRules restricts which conversations receive CSAT surveys.

#### `type CSATSurveyRules` (struct)

```go
type CSATSurveyRules struct {
	// Operator is the rule matching operator (for example, "contains").
	Operator string `json:"operator,omitempty"`
	// Values lists the label or rule values matched by Operator.
	Values []string `json:"values,omitempty"`
}
```

CSATSurveyRules defines label/filter rules controlling when CSAT surveys are
sent for an inbox.

**Campos:**

- `Operator` (`string`) — tag ``json:"operator,omitempty"``: Operator is the rule matching operator (for example, "contains").
- `Values` (`[]string`) — tag ``json:"values,omitempty"``: Values lists the label or rule values matched by Operator.

#### `type Campaign` (struct)

```go
type Campaign struct {
	// ID is the campaign identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Title is the campaign title.
	Title string `json:"title"`
	// Description explains the campaign goal.
	Description string `json:"description,omitempty"`
	// Message is the message content delivered to matching contacts.
	Message string `json:"message"`
	// Enabled reports whether the campaign is active.
	Enabled bool `json:"enabled"`
	// CampaignType is "ongoing" or "one_off".
	CampaignType string `json:"campaign_type,omitempty"`
	// CampaignStatus is "active" or "completed".
	CampaignStatus string `json:"campaign_status,omitempty"`
	// Inbox holds the linked inbox metadata for the campaign.
	Inbox *Inbox `json:"inbox,omitempty"`
	// Audience holds recipient audience filter entries.
	Audience []CampaignAudienceItem `json:"audience,omitempty"`
	// TriggerRules holds trigger rules for ongoing website campaigns.
	TriggerRules *CampaignTriggerRules `json:"trigger_rules,omitempty"`
	// Sender holds the sender agent metadata when present.
	Sender *Agent `json:"sender,omitempty"`
	// TemplateParams holds template parameters for WhatsApp campaigns.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
	// ScheduledAt is when a one-off campaign is scheduled to run.
	ScheduledAt Timestamp `json:"scheduled_at,omitzero"`
	// StartedAt is when the campaign started running.
	StartedAt Timestamp `json:"started_at,omitzero"`
	// CompletedAt is when a one-off campaign finished.
	CompletedAt Timestamp `json:"completed_at,omitzero"`
	// TriggerOnlyDuringBusinessHours restricts ongoing campaign triggers to business hours.
	TriggerOnlyDuringBusinessHours bool `json:"trigger_only_during_business_hours,omitempty"`
	// CreatedAt is when the campaign was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the campaign was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Campaign represents an outgoing or ongoing Chatwoot messaging campaign.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the campaign identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the campaign title.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains the campaign goal.
- `Message` (`string`) — tag ``json:"message"``: Message is the message content delivered to matching contacts.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled reports whether the campaign is active.
- `CampaignType` (`string`) — tag ``json:"campaign_type,omitempty"``: CampaignType is "ongoing" or "one_off".
- `CampaignStatus` (`string`) — tag ``json:"campaign_status,omitempty"``: CampaignStatus is "active" or "completed".
- `Inbox` (`*Inbox`) — tag ``json:"inbox,omitempty"``: Inbox holds the linked inbox metadata for the campaign.
- `Audience` (`[]CampaignAudienceItem`) — tag ``json:"audience,omitempty"``: Audience holds recipient audience filter entries.
- `TriggerRules` (`*CampaignTriggerRules`) — tag ``json:"trigger_rules,omitempty"``: TriggerRules holds trigger rules for ongoing website campaigns.
- `Sender` (`*Agent`) — tag ``json:"sender,omitempty"``: Sender holds the sender agent metadata when present.
- `TemplateParams` (`*TemplateParams`) — tag ``json:"template_params,omitempty"``: TemplateParams holds template parameters for WhatsApp campaigns.
- `ScheduledAt` (`Timestamp`) — tag ``json:"scheduled_at,omitzero"``: ScheduledAt is when a one-off campaign is scheduled to run.
- `StartedAt` (`Timestamp`) — tag ``json:"started_at,omitzero"``: StartedAt is when the campaign started running.
- `CompletedAt` (`Timestamp`) — tag ``json:"completed_at,omitzero"``: CompletedAt is when a one-off campaign finished.
- `TriggerOnlyDuringBusinessHours` (`bool`) — tag ``json:"trigger_only_during_business_hours,omitempty"``: TriggerOnlyDuringBusinessHours restricts ongoing campaign triggers to business hours.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the campaign was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the campaign was last updated.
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

#### `type CampaignAudienceItem` (struct)

```go
type CampaignAudienceItem struct {
	// ID is the label or segment identifier.
	ID int64 `json:"id"`
	// Type is the audience resource type (for example, "Label").
	Type string `json:"type"`
}
```

CampaignAudienceItem identifies a recipient audience label or segment on a
[Campaign].

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the label or segment identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is the audience resource type (for example, "Label").

#### `type CampaignCreate` (struct)

```go
type CampaignCreate struct {
	// Title is the campaign title.
	Title string `json:"title"`
	// Description is an optional campaign description.
	Description *string `json:"description,omitempty"`
	// Message is the message body delivered to recipients.
	Message string `json:"message"`
	// InboxID is the inbox used to deliver the campaign.
	InboxID int64 `json:"inbox_id"`
	// SenderID is the optional agent sender identifier.
	SenderID *int64 `json:"sender_id,omitempty"`
	// Enabled activates the campaign when true.
	Enabled *bool `json:"enabled,omitempty"`
	// ScheduledAt sets the Unix timestamp for one-off campaigns.
	ScheduledAt *int64 `json:"scheduled_at,omitempty"`
	// Audience defines recipient labels/segments.
	Audience []CampaignAudienceItem `json:"audience,omitempty"`
	// TriggerRules defines ongoing campaign trigger conditions.
	TriggerRules *CampaignTriggerRules `json:"trigger_rules,omitempty"`
	// TemplateParams holds WhatsApp Cloud template parameters for WhatsApp campaigns.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
	// TriggerOnlyDuringBusinessHours restricts triggers to business hours when true.
	TriggerOnlyDuringBusinessHours *bool `json:"trigger_only_during_business_hours,omitempty"`
}
```

CampaignCreate holds input fields for [CampaignsService.Create].

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the campaign title.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is an optional campaign description.
- `Message` (`string`) — tag ``json:"message"``: Message is the message body delivered to recipients.
- `InboxID` (`int64`) — tag ``json:"inbox_id"``: InboxID is the inbox used to deliver the campaign.
- `SenderID` (`*int64`) — tag ``json:"sender_id,omitempty"``: SenderID is the optional agent sender identifier.
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled activates the campaign when true.
- `ScheduledAt` (`*int64`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt sets the Unix timestamp for one-off campaigns.
- `Audience` (`[]CampaignAudienceItem`) — tag ``json:"audience,omitempty"``: Audience defines recipient labels/segments.
- `TriggerRules` (`*CampaignTriggerRules`) — tag ``json:"trigger_rules,omitempty"``: TriggerRules defines ongoing campaign trigger conditions.
- `TemplateParams` (`*TemplateParams`) — tag ``json:"template_params,omitempty"``: TemplateParams holds WhatsApp Cloud template parameters for WhatsApp campaigns.
- `TriggerOnlyDuringBusinessHours` (`*bool`) — tag ``json:"trigger_only_during_business_hours,omitempty"``: TriggerOnlyDuringBusinessHours restricts triggers to business hours when true.

#### `type CampaignTriggerRules` (struct)

```go
type CampaignTriggerRules struct {
	// URL is the website page URL that triggers the campaign.
	URL string `json:"url,omitempty"`
	// TimeOnPage is the delay in seconds before triggering the campaign.
	TimeOnPage int `json:"time_on_page,omitempty"`
}
```

CampaignTriggerRules configures trigger conditions for ongoing website
campaigns.

**Campos:**

- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the website page URL that triggers the campaign.
- `TimeOnPage` (`int`) — tag ``json:"time_on_page,omitempty"``: TimeOnPage is the delay in seconds before triggering the campaign.

#### `type CampaignUpdate` (struct)

```go
type CampaignUpdate struct {
	// Title updates the campaign title.
	Title *string `json:"title,omitempty"`
	// Description updates the campaign description.
	Description *string `json:"description,omitempty"`
	// Message updates the campaign message body.
	Message *string `json:"message,omitempty"`
	// InboxID updates the target inbox identifier.
	InboxID *int64 `json:"inbox_id,omitempty"`
	// SenderID updates the sender agent identifier.
	SenderID *int64 `json:"sender_id,omitempty"`
	// Enabled toggles campaign activation.
	Enabled *bool `json:"enabled,omitempty"`
	// ScheduledAt updates the scheduled Unix timestamp.
	ScheduledAt *int64 `json:"scheduled_at,omitempty"`
	// Audience updates the recipient audience.
	Audience []CampaignAudienceItem `json:"audience,omitempty"`
	// TriggerRules updates trigger conditions.
	TriggerRules *CampaignTriggerRules `json:"trigger_rules,omitempty"`
	// TemplateParams updates WhatsApp Cloud template parameters.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
	// TriggerOnlyDuringBusinessHours updates business-hours restriction.
	TriggerOnlyDuringBusinessHours *bool `json:"trigger_only_during_business_hours,omitempty"`
}
```

CampaignUpdate holds partial update fields for [CampaignsService.Update].

**Campos:**

- `Title` (`*string`) — tag ``json:"title,omitempty"``: Title updates the campaign title.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the campaign description.
- `Message` (`*string`) — tag ``json:"message,omitempty"``: Message updates the campaign message body.
- `InboxID` (`*int64`) — tag ``json:"inbox_id,omitempty"``: InboxID updates the target inbox identifier.
- `SenderID` (`*int64`) — tag ``json:"sender_id,omitempty"``: SenderID updates the sender agent identifier.
- `Enabled` (`*bool`) — tag ``json:"enabled,omitempty"``: Enabled toggles campaign activation.
- `ScheduledAt` (`*int64`) — tag ``json:"scheduled_at,omitempty"``: ScheduledAt updates the scheduled Unix timestamp.
- `Audience` (`[]CampaignAudienceItem`) — tag ``json:"audience,omitempty"``: Audience updates the recipient audience.
- `TriggerRules` (`*CampaignTriggerRules`) — tag ``json:"trigger_rules,omitempty"``: TriggerRules updates trigger conditions.
- `TemplateParams` (`*TemplateParams`) — tag ``json:"template_params,omitempty"``: TemplateParams updates WhatsApp Cloud template parameters.
- `TriggerOnlyDuringBusinessHours` (`*bool`) — tag ``json:"trigger_only_during_business_hours,omitempty"``: TriggerOnlyDuringBusinessHours updates business-hours restriction.

#### `type CampaignsService` (struct)

```go
type CampaignsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

CampaignsService handles Application API campaign endpoints
(/api/v1/accounts/{account_id}/campaigns).

**Métodos:**

```go
func (s *CampaignsService) Create(ctx context.Context, accountID int64, in CampaignCreate) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in CampaignCreate`
- **Retornos:** `Campaign`, `*Response`, `error`

Create creates a new campaign in accountID
(POST /api/v1/accounts/{account_id}/campaigns).
WARNING: Active campaigns send messages to external contacts. This operation
is never retried automatically on failure.

```go
func (s *CampaignsService) Delete(ctx context.Context, accountID, campaignID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `campaignID int64`
- **Retornos:** `*Response`, `error`

Delete removes campaignID (DELETE /api/v1/accounts/{account_id}/campaigns/{id}).
WARNING: This destructive operation deletes the campaign and is never
retried automatically on failure.

```go
func (s *CampaignsService) Get(ctx context.Context, accountID, campaignID int64) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `campaignID int64`
- **Retornos:** `Campaign`, `*Response`, `error`

Get retrieves campaignID (GET /api/v1/accounts/{account_id}/campaigns/{id}).

```go
func (s *CampaignsService) List(ctx context.Context, accountID int64) ([]Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]Campaign`, `*Response`, `error`

List lists all campaigns in accountID (GET /api/v1/accounts/{account_id}/campaigns).

```go
func (s *CampaignsService) Update(ctx context.Context, accountID, campaignID int64, in CampaignUpdate) (Campaign, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `campaignID int64`, `in CampaignUpdate`
- **Retornos:** `Campaign`, `*Response`, `error`

Update modifies campaignID (PATCH /api/v1/accounts/{account_id}/campaigns/{id}).
WARNING: Enabling or editing a campaign can dispatch messages to external
contacts. This operation is never retried automatically on failure.

#### `type CannedResponse` (struct)

```go
type CannedResponse struct {
	// ID is the canned response identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// ShortCode is the shortcut keyword typed by agents.
	ShortCode string `json:"short_code"`
	// Content is the expanded message text.
	Content string `json:"content"`
	// Visibility controls who can use the canned response (for example, "shared" or "personal").
	Visibility string `json:"visibility,omitempty"`
	// Files holds metadata for files attached to the canned response.
	Files []CannedResponseFile `json:"files,omitempty"`
	// CreatedAt is when the canned response was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the canned response was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CannedResponse represents a reusable reply shortcut in Chatwoot.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the canned response identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `ShortCode` (`string`) — tag ``json:"short_code"``: ShortCode is the shortcut keyword typed by agents.
- `Content` (`string`) — tag ``json:"content"``: Content is the expanded message text.
- `Visibility` (`string`) — tag ``json:"visibility,omitempty"``: Visibility controls who can use the canned response (for example, "shared" or "personal").
- `Files` (`[]CannedResponseFile`) — tag ``json:"files,omitempty"``: Files holds metadata for files attached to the canned response.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the canned response was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the canned response was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c CannedResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [CannedResponse] fields merged with unknown fields preserved in Extra.

```go
func (c *CannedResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [CannedResponse] fields and preserves unknown JSON keys in Extra.

#### `type CannedResponseCreate` (struct)

```go
type CannedResponseCreate struct {
	// ShortCode is the shortcut trigger keyword.
	ShortCode string `json:"short_code"`
	// Content is the expanded message content.
	Content string `json:"content"`
	// Visibility sets who can use the canned response.
	Visibility *string `json:"visibility,omitempty"`
	// Files lists signed IDs of uploaded files to attach (up to 15).
	Files []string `json:"files,omitempty"`
}
```

CannedResponseCreate holds input fields for [CannedResponsesService.Create].

**Campos:**

- `ShortCode` (`string`) — tag ``json:"short_code"``: ShortCode is the shortcut trigger keyword.
- `Content` (`string`) — tag ``json:"content"``: Content is the expanded message content.
- `Visibility` (`*string`) — tag ``json:"visibility,omitempty"``: Visibility sets who can use the canned response.
- `Files` (`[]string`) — tag ``json:"files,omitempty"``: Files lists signed IDs of uploaded files to attach (up to 15).

#### `type CannedResponseFile` (struct)

```go
type CannedResponseFile struct {
	// Filename is the original file name.
	Filename string `json:"filename,omitempty"`
	// ContentType is the MIME content type of the file.
	ContentType string `json:"content_type,omitempty"`
	// ByteSize is the file size in bytes.
	ByteSize int64 `json:"byte_size,omitempty"`
	// SignedID is the ActiveStorage signed blob identifier.
	SignedID string `json:"signed_id,omitempty"`
	// FileURL is the downloadable URL for the file.
	FileURL string `json:"file_url,omitempty"`
}
```

CannedResponseFile represents a file attachment on a [CannedResponse].

**Campos:**

- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename is the original file name.
- `ContentType` (`string`) — tag ``json:"content_type,omitempty"``: ContentType is the MIME content type of the file.
- `ByteSize` (`int64`) — tag ``json:"byte_size,omitempty"``: ByteSize is the file size in bytes.
- `SignedID` (`string`) — tag ``json:"signed_id,omitempty"``: SignedID is the ActiveStorage signed blob identifier.
- `FileURL` (`string`) — tag ``json:"file_url,omitempty"``: FileURL is the downloadable URL for the file.

#### `type CannedResponseUpdate` (struct)

```go
type CannedResponseUpdate struct {
	// ShortCode updates the shortcut trigger keyword.
	ShortCode *string `json:"short_code,omitempty"`
	// Content updates the expanded message content.
	Content *string `json:"content,omitempty"`
	// Visibility updates who can use the canned response.
	Visibility *string `json:"visibility,omitempty"`
	// Files replaces the list of attached file signed IDs.
	Files []string `json:"files,omitempty"`
}
```

CannedResponseUpdate holds partial update fields for [CannedResponsesService.Update].

**Campos:**

- `ShortCode` (`*string`) — tag ``json:"short_code,omitempty"``: ShortCode updates the shortcut trigger keyword.
- `Content` (`*string`) — tag ``json:"content,omitempty"``: Content updates the expanded message content.
- `Visibility` (`*string`) — tag ``json:"visibility,omitempty"``: Visibility updates who can use the canned response.
- `Files` (`[]string`) — tag ``json:"files,omitempty"``: Files replaces the list of attached file signed IDs.

#### `type CannedResponsesService` (struct)

```go
type CannedResponsesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

CannedResponsesService handles Application API canned response endpoints
(/api/v1/accounts/{account_id}/canned_responses).

**Métodos:**

```go
func (s *CannedResponsesService) Create(ctx context.Context, accountID int64, in CannedResponseCreate) (CannedResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in CannedResponseCreate`
- **Retornos:** `CannedResponse`, `*Response`, `error`

Create creates a canned response in accountID
(POST /api/v1/accounts/{account_id}/canned_responses).
This write operation is never retried automatically on failure.

```go
func (s *CannedResponsesService) Delete(ctx context.Context, accountID, cannedResponseID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `cannedResponseID int64`
- **Retornos:** `*Response`, `error`

Delete removes cannedResponseID
(DELETE /api/v1/accounts/{account_id}/canned_responses/{id}).
WARNING: This destructive operation deletes the canned response and is never
retried automatically on failure.

```go
func (s *CannedResponsesService) List(ctx context.Context, accountID int64) ([]CannedResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]CannedResponse`, `*Response`, `error`

List lists all canned responses in accountID
(GET /api/v1/accounts/{account_id}/canned_responses).

```go
func (s *CannedResponsesService) Update(ctx context.Context, accountID, cannedResponseID int64, in CannedResponseUpdate) (CannedResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `cannedResponseID int64`, `in CannedResponseUpdate`
- **Retornos:** `CannedResponse`, `*Response`, `error`

Update modifies cannedResponseID
(PATCH /api/v1/accounts/{account_id}/canned_responses/{id}).
This write operation is never retried automatically on failure.

#### `type Category` (struct)

```go
type Category struct {
	// ID is the category identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the category name.
	Name string `json:"name"`
	// Slug is the URL slug.
	Slug string `json:"slug,omitempty"`
	// Description explains the category topic.
	Description string `json:"description,omitempty"`
	// Icon is the optional category emoji or icon identifier.
	Icon string `json:"icon,omitempty"`
	// Locale is the category locale (for example, "en" or "pt_BR").
	Locale string `json:"locale,omitempty"`
	// Position is the display ordering position.
	Position int `json:"position,omitempty"`
	// PortalID is the owning portal identifier.
	PortalID int64 `json:"portal_id,omitempty"`
	// ParentCategoryID is the parent category identifier for nested categories.
	ParentCategoryID *int64 `json:"parent_category_id,omitempty"`
	// AssociatedCategoryID links translated sibling categories.
	AssociatedCategoryID *int64 `json:"associated_category_id,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Category represents a Help Center category.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the category identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the category name.
- `Slug` (`string`) — tag ``json:"slug,omitempty"``: Slug is the URL slug.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains the category topic.
- `Icon` (`string`) — tag ``json:"icon,omitempty"``: Icon is the optional category emoji or icon identifier.
- `Locale` (`string`) — tag ``json:"locale,omitempty"``: Locale is the category locale (for example, "en" or "pt_BR").
- `Position` (`int`) — tag ``json:"position,omitempty"``: Position is the display ordering position.
- `PortalID` (`int64`) — tag ``json:"portal_id,omitempty"``: PortalID is the owning portal identifier.
- `ParentCategoryID` (`*int64`) — tag ``json:"parent_category_id,omitempty"``: ParentCategoryID is the parent category identifier for nested categories.
- `AssociatedCategoryID` (`*int64`) — tag ``json:"associated_category_id,omitempty"``: AssociatedCategoryID links translated sibling categories.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c Category) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Category] fields merged with unknown fields preserved in Extra.

```go
func (c *Category) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Category] fields and preserves unknown JSON keys in Extra.

#### `type CategoryCreate` (struct)

```go
type CategoryCreate struct {
	// Name is the category name.
	Name string `json:"name"`
	// Slug is the URL slug.
	Slug string `json:"slug"`
	// Description is an optional category description.
	Description *string `json:"description,omitempty"`
	// Icon sets an optional category icon.
	Icon *string `json:"icon,omitempty"`
	// Locale is the category locale.
	Locale *string `json:"locale,omitempty"`
	// Position sets the display order.
	Position *int `json:"position,omitempty"`
	// ParentCategoryID nests this category under a parent category.
	ParentCategoryID *int64 `json:"parent_category_id,omitempty"`
	// AssociatedCategoryID links this category to a sibling locale category.
	AssociatedCategoryID *int64 `json:"associated_category_id,omitempty"`
}
```

CategoryCreate holds input fields for [HelpCenterService.CreateCategory].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the category name.
- `Slug` (`string`) — tag ``json:"slug"``: Slug is the URL slug.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is an optional category description.
- `Icon` (`*string`) — tag ``json:"icon,omitempty"``: Icon sets an optional category icon.
- `Locale` (`*string`) — tag ``json:"locale,omitempty"``: Locale is the category locale.
- `Position` (`*int`) — tag ``json:"position,omitempty"``: Position sets the display order.
- `ParentCategoryID` (`*int64`) — tag ``json:"parent_category_id,omitempty"``: ParentCategoryID nests this category under a parent category.
- `AssociatedCategoryID` (`*int64`) — tag ``json:"associated_category_id,omitempty"``: AssociatedCategoryID links this category to a sibling locale category.

#### `type Client` (struct)

```go
type Client struct {
	// Profile provides operations on the authenticated user's profile.
	Profile *ProfileService
	// Account provides operations on account details and settings.
	Account *AccountService
	// Contacts provides operations on contacts, labels, and contact exports.
	Contacts *ContactsService
	// Conversations provides operations on conversations, assignments, labels, and attributes.
	Conversations *ConversationsService
	// Messages provides operations on conversation messages and attachments.
	Messages *MessagesService
	// Inboxes provides operations on inboxes, members, bots, and WhatsApp templates.
	Inboxes *InboxesService
	// Agents provides operations on account agents.
	Agents *AgentsService
	// Teams provides operations on teams and team members.
	Teams *TeamsService
	// Labels provides operations on account labels.
	Labels *LabelsService
	// Webhooks provides operations on account webhook subscriptions.
	Webhooks *WebhooksService
	// AgentBots provides operations on account-scoped agent bots.
	AgentBots *AccountAgentBotsService
	// CannedResponses provides operations on canned responses.
	CannedResponses *CannedResponsesService
	// CustomAttributes provides operations on custom attribute definitions.
	CustomAttributes *CustomAttributesService
	// CustomFilters provides operations on saved custom filters.
	CustomFilters *CustomFiltersService
	// AutomationRules provides operations on account automation rules.
	AutomationRules *AutomationRulesService
	// Campaigns provides operations on account campaigns.
	Campaigns *CampaignsService
	// Integrations provides operations on integration apps and hooks.
	Integrations *IntegrationsService
	// Reports provides operations on v1 reporting events and v2 analytics reports.
	Reports *ReportsService
	// DataExports provides operations on contact and conversation data exports.
	DataExports *DataExportsService
	// HelpCenter provides operations on Help Center portals, categories, and articles.
	HelpCenter *HelpCenterService
	// AuditLogs provides read operations on account audit logs.
	AuditLogs *AuditLogsService

	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

Client is a safe-for-concurrent-use HTTP client for the Chatwoot Application
API (/api/v1 and /api/v2), authenticated with a User API token or an Agent
Bot token.

**Campos:**

- `Profile` (`*ProfileService`): Profile provides operations on the authenticated user's profile.
- `Account` (`*AccountService`): Account provides operations on account details and settings.
- `Contacts` (`*ContactsService`): Contacts provides operations on contacts, labels, and contact exports.
- `Conversations` (`*ConversationsService`): Conversations provides operations on conversations, assignments, labels, and attributes.
- `Messages` (`*MessagesService`): Messages provides operations on conversation messages and attachments.
- `Inboxes` (`*InboxesService`): Inboxes provides operations on inboxes, members, bots, and WhatsApp templates.
- `Agents` (`*AgentsService`): Agents provides operations on account agents.
- `Teams` (`*TeamsService`): Teams provides operations on teams and team members.
- `Labels` (`*LabelsService`): Labels provides operations on account labels.
- `Webhooks` (`*WebhooksService`): Webhooks provides operations on account webhook subscriptions.
- `AgentBots` (`*AccountAgentBotsService`): AgentBots provides operations on account-scoped agent bots.
- `CannedResponses` (`*CannedResponsesService`): CannedResponses provides operations on canned responses.
- `CustomAttributes` (`*CustomAttributesService`): CustomAttributes provides operations on custom attribute definitions.
- `CustomFilters` (`*CustomFiltersService`): CustomFilters provides operations on saved custom filters.
- `AutomationRules` (`*AutomationRulesService`): AutomationRules provides operations on account automation rules.
- `Campaigns` (`*CampaignsService`): Campaigns provides operations on account campaigns.
- `Integrations` (`*IntegrationsService`): Integrations provides operations on integration apps and hooks.
- `Reports` (`*ReportsService`): Reports provides operations on v1 reporting events and v2 analytics reports.
- `DataExports` (`*DataExportsService`): DataExports provides operations on contact and conversation data exports.
- `HelpCenter` (`*HelpCenterService`): HelpCenter provides operations on Help Center portals, categories, and articles.
- `AuditLogs` (`*AuditLogsService`): AuditLogs provides read operations on account audit logs.

**Construtores:**

```go
func NewClient(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a new Application API [*Client]. Both [WithBaseURL] and
an authentication option ([WithBearerToken], [WithAPIKey], or [WithAuth])
are required. It never mutates any caller-supplied [*http.Client].

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv constructs an Application API [*Client] from
CHATWOOT_BASE_URL, CHATWOOT_API_TOKEN, CHATWOOT_AUTH_HEADER,
CHATWOOT_TIMEOUT, and CHATWOOT_ALLOW_INSECURE_HTTP. Explicit options in opts
take precedence over environment variables.

#### `type Contact` (struct)

```go
type Contact struct {
	// ID is the numeric contact identifier.
	ID int64 `json:"id"`
	// Name is the contact's full name.
	Name string `json:"name,omitempty"`
	// Email is the contact's email address.
	Email string `json:"email,omitempty"`
	// PhoneNumber is the contact's E.164 phone number.
	PhoneNumber string `json:"phone_number,omitempty"`
	// Identifier is an optional external unique identifier for the contact.
	Identifier string `json:"identifier,omitempty"`
	// Thumbnail is the avatar image URL.
	Thumbnail string `json:"thumbnail,omitempty"`
	// Blocked reports whether the contact is blocked.
	Blocked bool `json:"blocked,omitempty"`
	// AvailabilityStatus is the contact's online status.
	AvailabilityStatus string `json:"availability_status,omitempty"`
	// Type is the contact resource type returned in message-list metadata (for example, "contact").
	Type string `json:"type,omitempty"`
	// AdditionalAttributes holds structured channel and geolocation metadata.
	AdditionalAttributes *ContactAdditionalAttributes `json:"additional_attributes,omitempty"`
	// CustomAttributes holds user-defined custom attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// ContactInboxes lists inbox associations for this contact.
	ContactInboxes []ContactInbox `json:"contact_inboxes,omitempty"`
	// CreatedAt is when the contact was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// LastActivityAt is when the contact was last active.
	LastActivityAt Timestamp `json:"last_activity_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Contact represents a Chatwoot contact record.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the numeric contact identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the contact's full name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the contact's email address.
- `PhoneNumber` (`string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber is the contact's E.164 phone number.
- `Identifier` (`string`) — tag ``json:"identifier,omitempty"``: Identifier is an optional external unique identifier for the contact.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail is the avatar image URL.
- `Blocked` (`bool`) — tag ``json:"blocked,omitempty"``: Blocked reports whether the contact is blocked.
- `AvailabilityStatus` (`string`) — tag ``json:"availability_status,omitempty"``: AvailabilityStatus is the contact's online status.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the contact resource type returned in message-list metadata (for example, "contact").
- `AdditionalAttributes` (`*ContactAdditionalAttributes`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes holds structured channel and geolocation metadata.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes holds user-defined custom attributes.
- `ContactInboxes` (`[]ContactInbox`) — tag ``json:"contact_inboxes,omitempty"``: ContactInboxes lists inbox associations for this contact.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the contact was created.
- `LastActivityAt` (`Timestamp`) — tag ``json:"last_activity_at,omitzero"``: LastActivityAt is when the contact was last active.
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

#### `type ContactAdditionalAttributes` (struct)

```go
type ContactAdditionalAttributes struct {
	// City is the contact's city name.
	City string `json:"city,omitempty"`
	// Country is the contact's country name.
	Country string `json:"country,omitempty"`
	// CountryCode is the ISO country code when present.
	CountryCode string `json:"country_code,omitempty"`
	// CreatedAtIP is the IP address recorded when the contact was created.
	CreatedAtIP string `json:"created_at_ip,omitempty"`
}
```

ContactAdditionalAttributes holds structured geolocation and profile
attributes returned on a [Contact].

**Campos:**

- `City` (`string`) — tag ``json:"city,omitempty"``: City is the contact's city name.
- `Country` (`string`) — tag ``json:"country,omitempty"``: Country is the contact's country name.
- `CountryCode` (`string`) — tag ``json:"country_code,omitempty"``: CountryCode is the ISO country code when present.
- `CreatedAtIP` (`string`) — tag ``json:"created_at_ip,omitempty"``: CreatedAtIP is the IP address recorded when the contact was created.

#### `type ContactCreate` (struct)

```go
type ContactCreate struct {
	// InboxID associates the new contact with an inbox (required by Chatwoot).
	InboxID int64 `json:"inbox_id"`
	// Name is the contact's display name.
	Name *string `json:"name,omitempty"`
	// Email is the contact's email address.
	Email *string `json:"email,omitempty"`
	// PhoneNumber is the contact's E.164 phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// Identifier is an optional external unique identifier.
	Identifier *string `json:"identifier,omitempty"`
	// Avatar sets an avatar payload or URL.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL sets an avatar image from a remote URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// Blocked marks the contact as blocked when true.
	Blocked *bool `json:"blocked,omitempty"`
	// AdditionalAttributes stores extra channel metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes stores custom attribute values.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

ContactCreate holds input fields for [ContactsService.Create].

**Campos:**

- `InboxID` (`int64`) — tag ``json:"inbox_id"``: InboxID associates the new contact with an inbox (required by Chatwoot).
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the contact's display name.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email is the contact's email address.
- `PhoneNumber` (`*string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber is the contact's E.164 phone number.
- `Identifier` (`*string`) — tag ``json:"identifier,omitempty"``: Identifier is an optional external unique identifier.
- `Avatar` (`*string`) — tag ``json:"avatar,omitempty"``: Avatar sets an avatar payload or URL.
- `AvatarURL` (`*string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL sets an avatar image from a remote URL.
- `Blocked` (`*bool`) — tag ``json:"blocked,omitempty"``: Blocked marks the contact as blocked when true.
- `AdditionalAttributes` (`map[string]any`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes stores extra channel metadata.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes stores custom attribute values.

#### `type ContactCreateInboxRequest` (struct)

```go
type ContactCreateInboxRequest struct {
	// InboxID is the target inbox identifier.
	InboxID int64 `json:"inbox_id"`
	// SourceID is an optional channel-specific source identifier.
	SourceID string `json:"source_id,omitempty"`
}
```

ContactCreateInboxRequest links a contact to an inbox.

**Campos:**

- `InboxID` (`int64`) — tag ``json:"inbox_id"``: InboxID is the target inbox identifier.
- `SourceID` (`string`) — tag ``json:"source_id,omitempty"``: SourceID is an optional channel-specific source identifier.

#### `type ContactExportRequest` (struct)

```go
type ContactExportRequest struct {
	// ColumnNames limits the exported CSV columns when non-empty.
	ColumnNames []string `json:"column_names,omitempty"`
	// Label filters exported contacts by label when non-empty.
	Label string `json:"label,omitempty"`
	// Payload applies advanced filter conditions when non-empty.
	Payload []FilterCondition `json:"payload,omitempty"`
	// DataType optionally specifies the export data type (for example, "contacts").
	DataType string `json:"data_type,omitempty"`
	// ScopeName optionally names the export scope.
	ScopeName string `json:"scope_name,omitempty"`
}
```

ContactExportRequest configures an asynchronous contact CSV export.

**Campos:**

- `ColumnNames` (`[]string`) — tag ``json:"column_names,omitempty"``: ColumnNames limits the exported CSV columns when non-empty.
- `Label` (`string`) — tag ``json:"label,omitempty"``: Label filters exported contacts by label when non-empty.
- `Payload` (`[]FilterCondition`) — tag ``json:"payload,omitempty"``: Payload applies advanced filter conditions when non-empty.
- `DataType` (`string`) — tag ``json:"data_type,omitempty"``: DataType optionally specifies the export data type (for example, "contacts").
- `ScopeName` (`string`) — tag ``json:"scope_name,omitempty"``: ScopeName optionally names the export scope.

#### `type ContactInbox` (struct)

```go
type ContactInbox struct {
	// SourceID is the channel-specific contact identifier (for example, phone or widget source_id).
	SourceID string `json:"source_id,omitempty"`
	// Inbox holds the inbox metadata associated with this link.
	Inbox *Inbox `json:"inbox,omitempty"`
}
```

ContactInbox links a [Contact] to an inbox via a channel-specific source_id.

**Campos:**

- `SourceID` (`string`) — tag ``json:"source_id,omitempty"``: SourceID is the channel-specific contact identifier (for example, phone or widget source_id).
- `Inbox` (`*Inbox`) — tag ``json:"inbox,omitempty"``: Inbox holds the inbox metadata associated with this link.

#### `type ContactListOptions` (struct)

```go
type ContactListOptions struct {
	// Page is the 1-based page number.
	Page int
	// Sort orders results (for example, "name", "-last_activity_at").
	Sort string
}
```

ContactListOptions configures [ContactsService.List] and [ContactsService.All].

**Campos:**

- `Page` (`int`): Page is the 1-based page number.
- `Sort` (`string`): Sort orders results (for example, "name", "-last_activity_at").

#### `type ContactMergeRequest` (struct)

```go
type ContactMergeRequest struct {
	// BaseContactID is the surviving contact that receives merged data.
	BaseContactID int64 `json:"base_contact_id"`
	// MergeContactID is the duplicate contact that is merged and removed.
	MergeContactID int64 `json:"mergee_contact_id"`
}
```

ContactMergeRequest merges MergeContactID into BaseContactID.

**Campos:**

- `BaseContactID` (`int64`) — tag ``json:"base_contact_id"``: BaseContactID is the surviving contact that receives merged data.
- `MergeContactID` (`int64`) — tag ``json:"mergee_contact_id"``: MergeContactID is the duplicate contact that is merged and removed.

#### `type ContactSearchOptions` (struct)

```go
type ContactSearchOptions struct {
	// Query is the search text matched against name, email, phone, and identifier.
	Query string
	// Page is the 1-based page number.
	Page int
	// Sort orders search results.
	Sort string
	// IncludeContactInboxes requests inbox details when true.
	IncludeContactInboxes bool
}
```

ContactSearchOptions configures [ContactsService.Search].

**Campos:**

- `Query` (`string`): Query is the search text matched against name, email, phone, and identifier.
- `Page` (`int`): Page is the 1-based page number.
- `Sort` (`string`): Sort orders search results.
- `IncludeContactInboxes` (`bool`): IncludeContactInboxes requests inbox details when true.

#### `type ContactUpdate` (struct)

```go
type ContactUpdate struct {
	// Name updates the contact's display name.
	Name *string `json:"name,omitempty"`
	// Email updates the contact's email address.
	Email *string `json:"email,omitempty"`
	// PhoneNumber updates the contact's E.164 phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// Identifier updates the external unique identifier.
	Identifier *string `json:"identifier,omitempty"`
	// Avatar updates the contact's avatar payload or URL.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL updates the contact's avatar image URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// Blocked updates the contact's blocked flag.
	Blocked *bool `json:"blocked,omitempty"`
	// AdditionalAttributes updates extra channel metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes updates custom attribute values.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

ContactUpdate holds partial update fields for [ContactsService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the contact's display name.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email updates the contact's email address.
- `PhoneNumber` (`*string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber updates the contact's E.164 phone number.
- `Identifier` (`*string`) — tag ``json:"identifier,omitempty"``: Identifier updates the external unique identifier.
- `Avatar` (`*string`) — tag ``json:"avatar,omitempty"``: Avatar updates the contact's avatar payload or URL.
- `AvatarURL` (`*string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL updates the contact's avatar image URL.
- `Blocked` (`*bool`) — tag ``json:"blocked,omitempty"``: Blocked updates the contact's blocked flag.
- `AdditionalAttributes` (`map[string]any`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes updates extra channel metadata.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes updates custom attribute values.

#### `type ContactsService` (struct)

```go
type ContactsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

ContactsService handles Application API contact endpoints
(/api/v1/accounts/{account_id}/contacts).

**Métodos:**

```go
func (s *ContactsService) All(ctx context.Context, accountID int64, opts ContactListOptions) iter.Seq2[Contact, error]
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ContactListOptions`
- **Retornos:** `iter.Seq2[Contact, error]`

All returns an iterator over all contacts in accountID across pages.

```go
func (s *ContactsService) ContactableInboxes(ctx context.Context, accountID, contactID int64) ([]ContactInbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `contactID int64`
- **Retornos:** `[]ContactInbox`, `*Response`, `error`

ContactableInboxes returns inboxes where contactID can be reached
(GET /api/v1/accounts/{account_id}/contacts/{id}/contactable_inboxes).

```go
func (s *ContactsService) Conversations(ctx context.Context, accountID, contactID int64) ([]Conversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `contactID int64`
- **Retornos:** `[]Conversation`, `*Response`, `error`

Conversations lists conversations belonging to contactID
(GET /api/v1/accounts/{account_id}/contacts/{id}/conversations).

```go
func (s *ContactsService) Create(ctx context.Context, accountID int64, in ContactCreate) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in ContactCreate`
- **Retornos:** `Contact`, `*Response`, `error`

Create creates a new contact in accountID (POST /api/v1/accounts/{account_id}/contacts).
This write operation is never retried automatically on failure.

```go
func (s *ContactsService) CreateInbox(ctx context.Context, accountID, contactID int64, in ContactCreateInboxRequest) (ContactInbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `contactID int64`, `in ContactCreateInboxRequest`
- **Retornos:** `ContactInbox`, `*Response`, `error`

CreateInbox associates contactID with an inbox
(POST /api/v1/accounts/{account_id}/contacts/{id}/contact_inboxes).
This write operation is never retried automatically on failure.

```go
func (s *ContactsService) Delete(ctx context.Context, accountID, contactID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `contactID int64`
- **Retornos:** `*Response`, `error`

Delete permanently removes a contact (DELETE /api/v1/accounts/{account_id}/contacts/{id}).
WARNING: This destructive operation permanently deletes data and is never
retried automatically on failure.

```go
func (s *ContactsService) Export(ctx context.Context, accountID int64, in ContactExportRequest) (DataExport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in ContactExportRequest`
- **Retornos:** `DataExport`, `*Response`, `error`

Export queues a contact export job
(POST /api/v1/accounts/{account_id}/contacts/export).
This write operation is never retried automatically on failure.

```go
func (s *ContactsService) Filter(ctx context.Context, accountID int64, req FilterRequest, opts PageOptions) (Page[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `req FilterRequest`, `opts PageOptions`
- **Retornos:** `Page[Contact]`, `*Response`, `error`

Filter queries contacts using structured filter conditions
(POST /api/v1/accounts/{account_id}/contacts/filter).

```go
func (s *ContactsService) FilterAll(ctx context.Context, accountID int64, req FilterRequest, opts PageOptions) iter.Seq2[Contact, error]
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `req FilterRequest`, `opts PageOptions`
- **Retornos:** `iter.Seq2[Contact, error]`

FilterAll returns an iterator over all contacts matching req across pages.

```go
func (s *ContactsService) Get(ctx context.Context, accountID, contactID int64) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `contactID int64`
- **Retornos:** `Contact`, `*Response`, `error`

Get retrieves a single contact by contactID (GET /api/v1/accounts/{account_id}/contacts/{id}).

```go
func (s *ContactsService) List(ctx context.Context, accountID int64, opts ContactListOptions) (Page[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ContactListOptions`
- **Retornos:** `Page[Contact]`, `*Response`, `error`

List returns a page of contacts in accountID (GET /api/v1/accounts/{account_id}/contacts).

```go
func (s *ContactsService) ListLabels(ctx context.Context, accountID, contactID int64) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `contactID int64`
- **Retornos:** `[]string`, `*Response`, `error`

ListLabels returns the label names assigned to contactID
(GET /api/v1/accounts/{account_id}/contacts/{id}/labels).

```go
func (s *ContactsService) Merge(ctx context.Context, accountID int64, in ContactMergeRequest) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in ContactMergeRequest`
- **Retornos:** `Contact`, `*Response`, `error`

Merge merges MergeContactID into BaseContactID
(POST /api/v1/accounts/{account_id}/actions/contact_merge).
WARNING: This destructive operation removes the merged duplicate contact and
is never retried automatically on failure.

```go
func (s *ContactsService) RerunExport(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `exportID int64`
- **Retornos:** `DataExport`, `*Response`, `error`

RerunExport queues a rerun of a previous contact export
(POST /api/v1/accounts/{account_id}/data_exports/{id}/rerun).
This write operation is never retried automatically on failure.

```go
func (s *ContactsService) Search(ctx context.Context, accountID int64, opts ContactSearchOptions) (Page[Contact], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ContactSearchOptions`
- **Retornos:** `Page[Contact]`, `*Response`, `error`

Search searches contacts by query string (GET /api/v1/accounts/{account_id}/contacts/search).

```go
func (s *ContactsService) SetLabels(ctx context.Context, accountID, contactID int64, labels []string) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `contactID int64`, `labels []string`
- **Retornos:** `[]string`, `*Response`, `error`

SetLabels overwrites the labels assigned to contactID
(POST /api/v1/accounts/{account_id}/contacts/{id}/labels).
This write operation is never retried automatically on failure.

```go
func (s *ContactsService) Update(ctx context.Context, accountID, contactID int64, in ContactUpdate) (Contact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `contactID int64`, `in ContactUpdate`
- **Retornos:** `Contact`, `*Response`, `error`

Update modifies a contact (PUT /api/v1/accounts/{account_id}/contacts/{id}).
Chatwoot may return either 200 with the updated contact or 204 with an empty
body; both are accepted. This write operation is never retried automatically.

#### `type Conversation` (struct)

```go
type Conversation struct {
	// ID is the conversation display ID used across REST paths.
	ID int64 `json:"id"`
	// UUID is the conversation UUID when returned by Chatwoot.
	UUID string `json:"uuid,omitempty"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// InboxID is the inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// Status is the conversation lifecycle status.
	Status ConversationStatus `json:"status,omitempty"`
	// Priority is the conversation priority level.
	Priority ConversationPriority `json:"priority,omitempty"`
	// UnreadCount is the number of unread messages.
	UnreadCount int `json:"unread_count,omitempty"`
	// CanReply reports whether an agent can currently reply to this conversation.
	CanReply *bool `json:"can_reply,omitempty"`
	// Muted reports whether notifications for this conversation are muted.
	Muted bool `json:"muted,omitempty"`
	// Labels lists label titles attached to this conversation.
	Labels []string `json:"labels,omitempty"`
	// AdditionalAttributes holds channel-specific metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes holds user-defined custom attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// Meta holds sender, assignee, and channel metadata returned by Chatwoot.
	Meta *ConversationMeta `json:"meta,omitempty"`
	// Messages holds recent messages when embedded in list/detail payloads.
	Messages []Message `json:"messages,omitempty"`
	// LastNonActivityMessage holds the latest non-activity message object when embedded.
	LastNonActivityMessage *Message `json:"last_non_activity_message,omitempty"`
	// AppliedSLA holds raw applied SLA details when present.
	AppliedSLA json.RawMessage `json:"applied_sla,omitempty"`
	// SLAPolicyID is the active SLA policy identifier when present.
	SLAPolicyID *int64 `json:"sla_policy_id,omitempty"`
	// SLAEvents holds raw SLA event entries when present.
	SLAEvents json.RawMessage `json:"sla_events,omitempty"`
	// SnoozedUntil is the timestamp until which the conversation is snoozed.
	SnoozedUntil Timestamp `json:"snoozed_until,omitzero"`
	// AgentLastSeenAt is when an agent last viewed the conversation.
	AgentLastSeenAt Timestamp `json:"agent_last_seen_at,omitzero"`
	// AssigneeLastSeenAt is when the assigned agent last viewed the conversation.
	AssigneeLastSeenAt Timestamp `json:"assignee_last_seen_at,omitzero"`
	// ContactLastSeenAt is when the contact last viewed the conversation.
	ContactLastSeenAt Timestamp `json:"contact_last_seen_at,omitzero"`
	// FirstReplyCreatedAt is when the first agent reply was sent.
	FirstReplyCreatedAt Timestamp `json:"first_reply_created_at,omitzero"`
	// LastMessageAt is when the most recent message was sent.
	LastMessageAt Timestamp `json:"last_message_at,omitzero"`
	// WaitingSince is when the contact started waiting for a reply.
	WaitingSince Timestamp `json:"waiting_since,omitzero"`
	// CreatedAt is when the conversation was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the conversation was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// LastActivityAt is when the conversation last had activity.
	LastActivityAt Timestamp `json:"last_activity_at,omitzero"`
	// Timestamp is the legacy activity timestamp field.
	Timestamp Timestamp `json:"timestamp,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Conversation represents a Chatwoot conversation.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the conversation display ID used across REST paths.
- `UUID` (`string`) — tag ``json:"uuid,omitempty"``: UUID is the conversation UUID when returned by Chatwoot.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `InboxID` (`int64`) — tag ``json:"inbox_id,omitempty"``: InboxID is the inbox identifier.
- `Status` (`ConversationStatus`) — tag ``json:"status,omitempty"``: Status is the conversation lifecycle status.
- `Priority` (`ConversationPriority`) — tag ``json:"priority,omitempty"``: Priority is the conversation priority level.
- `UnreadCount` (`int`) — tag ``json:"unread_count,omitempty"``: UnreadCount is the number of unread messages.
- `CanReply` (`*bool`) — tag ``json:"can_reply,omitempty"``: CanReply reports whether an agent can currently reply to this conversation.
- `Muted` (`bool`) — tag ``json:"muted,omitempty"``: Muted reports whether notifications for this conversation are muted.
- `Labels` (`[]string`) — tag ``json:"labels,omitempty"``: Labels lists label titles attached to this conversation.
- `AdditionalAttributes` (`map[string]any`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes holds channel-specific metadata.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes holds user-defined custom attributes.
- `Meta` (`*ConversationMeta`) — tag ``json:"meta,omitempty"``: Meta holds sender, assignee, and channel metadata returned by Chatwoot.
- `Messages` (`[]Message`) — tag ``json:"messages,omitempty"``: Messages holds recent messages when embedded in list/detail payloads.
- `LastNonActivityMessage` (`*Message`) — tag ``json:"last_non_activity_message,omitempty"``: LastNonActivityMessage holds the latest non-activity message object when embedded.
- `AppliedSLA` (`json.RawMessage`) — tag ``json:"applied_sla,omitempty"``: AppliedSLA holds raw applied SLA details when present.
- `SLAPolicyID` (`*int64`) — tag ``json:"sla_policy_id,omitempty"``: SLAPolicyID is the active SLA policy identifier when present.
- `SLAEvents` (`json.RawMessage`) — tag ``json:"sla_events,omitempty"``: SLAEvents holds raw SLA event entries when present.
- `SnoozedUntil` (`Timestamp`) — tag ``json:"snoozed_until,omitzero"``: SnoozedUntil is the timestamp until which the conversation is snoozed.
- `AgentLastSeenAt` (`Timestamp`) — tag ``json:"agent_last_seen_at,omitzero"``: AgentLastSeenAt is when an agent last viewed the conversation.
- `AssigneeLastSeenAt` (`Timestamp`) — tag ``json:"assignee_last_seen_at,omitzero"``: AssigneeLastSeenAt is when the assigned agent last viewed the conversation.
- `ContactLastSeenAt` (`Timestamp`) — tag ``json:"contact_last_seen_at,omitzero"``: ContactLastSeenAt is when the contact last viewed the conversation.
- `FirstReplyCreatedAt` (`Timestamp`) — tag ``json:"first_reply_created_at,omitzero"``: FirstReplyCreatedAt is when the first agent reply was sent.
- `LastMessageAt` (`Timestamp`) — tag ``json:"last_message_at,omitzero"``: LastMessageAt is when the most recent message was sent.
- `WaitingSince` (`Timestamp`) — tag ``json:"waiting_since,omitzero"``: WaitingSince is when the contact started waiting for a reply.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the conversation was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the conversation was last updated.
- `LastActivityAt` (`Timestamp`) — tag ``json:"last_activity_at,omitzero"``: LastActivityAt is when the conversation last had activity.
- `Timestamp` (`Timestamp`) — tag ``json:"timestamp,omitzero"``: Timestamp is the legacy activity timestamp field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c Conversation) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Conversation] fields merged with unknown fields preserved in Extra.

```go
func (c *Conversation) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Conversation] fields and preserves unknown JSON keys in Extra.

#### `type ConversationAdditionalAttributes` (struct)

```go
type ConversationAdditionalAttributes struct {
	// Browser holds client browser and platform details.
	Browser *ConversationBrowser `json:"browser,omitempty"`
	// BrowserLanguage is the browser Accept-Language value.
	BrowserLanguage string `json:"browser_language,omitempty"`
	// ConversationLanguage is the detected conversation language code.
	ConversationLanguage string `json:"conversation_language,omitempty"`
	// InitiatedAt records when the conversation was initiated.
	InitiatedAt *ConversationInitiatedAt `json:"initiated_at,omitempty"`
	// Referer is the referring page URL.
	Referer string `json:"referer,omitempty"`
}
```

ConversationAdditionalAttributes holds structured browser and locale metadata
attached to a conversation.

**Campos:**

- `Browser` (`*ConversationBrowser`) — tag ``json:"browser,omitempty"``: Browser holds client browser and platform details.
- `BrowserLanguage` (`string`) — tag ``json:"browser_language,omitempty"``: BrowserLanguage is the browser Accept-Language value.
- `ConversationLanguage` (`string`) — tag ``json:"conversation_language,omitempty"``: ConversationLanguage is the detected conversation language code.
- `InitiatedAt` (`*ConversationInitiatedAt`) — tag ``json:"initiated_at,omitempty"``: InitiatedAt records when the conversation was initiated.
- `Referer` (`string`) — tag ``json:"referer,omitempty"``: Referer is the referring page URL.

#### `type ConversationAssignment` (struct)

```go
type ConversationAssignment struct {
	// AssigneeID sets the assigned agent ID (0 or nil unassigns depending on server).
	AssigneeID *int64 `json:"assignee_id,omitempty"`
	// TeamID sets the assigned team ID.
	TeamID *int64 `json:"team_id,omitempty"`
}
```

ConversationAssignment holds agent and/or team assignment parameters.

**Campos:**

- `AssigneeID` (`*int64`) — tag ``json:"assignee_id,omitempty"``: AssigneeID sets the assigned agent ID (0 or nil unassigns depending on server).
- `TeamID` (`*int64`) — tag ``json:"team_id,omitempty"``: TeamID sets the assigned team ID.

#### `type ConversationBrowser` (struct)

```go
type ConversationBrowser struct {
	// BrowserName is the browser name (for example, "Chrome").
	BrowserName string `json:"browser_name,omitempty"`
	// BrowserVersion is the browser version string.
	BrowserVersion string `json:"browser_version,omitempty"`
	// DeviceName is the client device name.
	DeviceName string `json:"device_name,omitempty"`
	// PlatformName is the operating system or platform name.
	PlatformName string `json:"platform_name,omitempty"`
	// PlatformVersion is the operating system or platform version string.
	PlatformVersion string `json:"platform_version,omitempty"`
}
```

ConversationBrowser holds client browser and device metadata captured when a
conversation starts.

**Campos:**

- `BrowserName` (`string`) — tag ``json:"browser_name,omitempty"``: BrowserName is the browser name (for example, "Chrome").
- `BrowserVersion` (`string`) — tag ``json:"browser_version,omitempty"``: BrowserVersion is the browser version string.
- `DeviceName` (`string`) — tag ``json:"device_name,omitempty"``: DeviceName is the client device name.
- `PlatformName` (`string`) — tag ``json:"platform_name,omitempty"``: PlatformName is the operating system or platform name.
- `PlatformVersion` (`string`) — tag ``json:"platform_version,omitempty"``: PlatformVersion is the operating system or platform version string.

#### `type ConversationCounts` (struct)

```go
type ConversationCounts struct {
	// MineCount is the count of conversations assigned to the authenticated agent.
	MineCount int `json:"mine_count"`
	// AssignedCount is the count of assigned conversations.
	AssignedCount int `json:"assigned_count"`
	// UnassignedCount is the count of unassigned conversations.
	UnassignedCount int `json:"unassigned_count"`
	// AllCount is the total count of matching conversations.
	AllCount int `json:"all_count"`
}
```

ConversationCounts holds conversation counters returned by /conversations/meta.

**Campos:**

- `MineCount` (`int`) — tag ``json:"mine_count"``: MineCount is the count of conversations assigned to the authenticated agent.
- `AssignedCount` (`int`) — tag ``json:"assigned_count"``: AssignedCount is the count of assigned conversations.
- `UnassignedCount` (`int`) — tag ``json:"unassigned_count"``: UnassignedCount is the count of unassigned conversations.
- `AllCount` (`int`) — tag ``json:"all_count"``: AllCount is the total count of matching conversations.

#### `type ConversationCreate` (struct)

```go
type ConversationCreate struct {
	// SourceID is the contact inbox source identifier.
	SourceID string `json:"source_id,omitempty"`
	// InboxID is the target inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// ContactID is the existing contact identifier.
	ContactID int64 `json:"contact_id,omitempty"`
	// Status sets the initial conversation status.
	Status ConversationStatus `json:"status,omitempty"`
	// AssigneeID assigns the conversation to an agent.
	AssigneeID *int64 `json:"assignee_id,omitempty"`
	// TeamID assigns the conversation to a team.
	TeamID *int64 `json:"team_id,omitempty"`
	// SnoozedUntil sets the snooze end timestamp.
	SnoozedUntil *int64 `json:"snoozed_until,omitempty"`
	// AdditionalAttributes attaches channel metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes attaches custom attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// Message optionally sends an initial message when creating the conversation.
	Message *ConversationInitialMessage `json:"message,omitempty"`
}
```

ConversationCreate holds input fields for [ConversationsService.Create].

**Campos:**

- `SourceID` (`string`) — tag ``json:"source_id,omitempty"``: SourceID is the contact inbox source identifier.
- `InboxID` (`int64`) — tag ``json:"inbox_id,omitempty"``: InboxID is the target inbox identifier.
- `ContactID` (`int64`) — tag ``json:"contact_id,omitempty"``: ContactID is the existing contact identifier.
- `Status` (`ConversationStatus`) — tag ``json:"status,omitempty"``: Status sets the initial conversation status.
- `AssigneeID` (`*int64`) — tag ``json:"assignee_id,omitempty"``: AssigneeID assigns the conversation to an agent.
- `TeamID` (`*int64`) — tag ``json:"team_id,omitempty"``: TeamID assigns the conversation to a team.
- `SnoozedUntil` (`*int64`) — tag ``json:"snoozed_until,omitempty"``: SnoozedUntil sets the snooze end timestamp.
- `AdditionalAttributes` (`map[string]any`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes attaches channel metadata.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes attaches custom attributes.
- `Message` (`*ConversationInitialMessage`) — tag ``json:"message,omitempty"``: Message optionally sends an initial message when creating the conversation.

#### `type ConversationCustomAttributesRequest` (struct)

```go
type ConversationCustomAttributesRequest struct {
	// CustomAttributes holds the attributes to set or merge.
	CustomAttributes map[string]any `json:"custom_attributes"`
	// Merge merges keys into existing attributes when true, or replaces all when false.
	Merge *bool `json:"merge,omitempty"`
}
```

ConversationCustomAttributesRequest configures [ConversationsService.SetCustomAttributes].

**Campos:**

- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes"``: CustomAttributes holds the attributes to set or merge.
- `Merge` (`*bool`) — tag ``json:"merge,omitempty"``: Merge merges keys into existing attributes when true, or replaces all when false.

#### `type ConversationFilterOptions` (struct)

```go
type ConversationFilterOptions struct {
	// Page is the 1-based page number.
	Page int
	// SortBy orders filtered results.
	SortBy string
}
```

ConversationFilterOptions configures query parameters for
[ConversationsService.Filter] and [ConversationsService.FilterAll].

**Campos:**

- `Page` (`int`): Page is the 1-based page number.
- `SortBy` (`string`): SortBy orders filtered results.

#### `type ConversationInitialMessage` (struct)

```go
type ConversationInitialMessage struct {
	// Content is the message text.
	Content string `json:"content"`
	// TemplateParams holds template parameters for template-based channels.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
}
```

ConversationInitialMessage is an optional initial message sent during
[ConversationsService.Create].

**Campos:**

- `Content` (`string`) — tag ``json:"content"``: Content is the message text.
- `TemplateParams` (`*TemplateParams`) — tag ``json:"template_params,omitempty"``: TemplateParams holds template parameters for template-based channels.

#### `type ConversationInitiatedAt` (struct)

```go
type ConversationInitiatedAt struct {
	// Timestamp is when the conversation was initiated.
	Timestamp Timestamp `json:"timestamp,omitzero"`
}
```

ConversationInitiatedAt holds the timestamp recorded when a conversation was
initiated.

**Campos:**

- `Timestamp` (`Timestamp`) — tag ``json:"timestamp,omitzero"``: Timestamp is when the conversation was initiated.

#### `type ConversationListOptions` (struct)

```go
type ConversationListOptions struct {
	// AssigneeType filters by assignment ("me", "unassigned", "all", "assigned").
	AssigneeType string
	// Status filters by conversation status ("open", "resolved", "pending", "snoozed", "all").
	Status ConversationStatus
	// Query filters conversations matching a search term.
	Query string
	// InboxID filters by inbox identifier.
	InboxID int64
	// TeamID filters by team identifier.
	TeamID int64
	// Labels filters by one or more label names.
	Labels []string
	// SortBy orders results (for example, "last_activity_at_desc", "created_at_asc").
	SortBy string
	// Page is the 1-based page number.
	Page int
}
```

ConversationListOptions configures [ConversationsService.List] and
[ConversationsService.All].

**Campos:**

- `AssigneeType` (`string`): AssigneeType filters by assignment ("me", "unassigned", "all", "assigned").
- `Status` (`ConversationStatus`): Status filters by conversation status ("open", "resolved", "pending", "snoozed", "all").
- `Query` (`string`): Query filters conversations matching a search term.
- `InboxID` (`int64`): InboxID filters by inbox identifier.
- `TeamID` (`int64`): TeamID filters by team identifier.
- `Labels` (`[]string`): Labels filters by one or more label names.
- `SortBy` (`string`): SortBy orders results (for example, "last_activity_at_desc", "created_at_asc").
- `Page` (`int`): Page is the 1-based page number.

#### `type ConversationMeta` (struct)

```go
type ConversationMeta struct {
	// Sender is the contact who initiated the conversation.
	Sender *Contact `json:"sender,omitempty"`
	// Contact is the contact details returned on message-list metadata.
	Contact *Contact `json:"contact,omitempty"`
	// Assignee is the assigned agent profile when present.
	Assignee *Profile `json:"assignee,omitempty"`
	// Channel is the channel class name (for example, "Channel::WebWidget").
	Channel string `json:"channel,omitempty"`
	// HMACVerified reports whether the contact identity hash was verified.
	HMACVerified bool `json:"hmac_verified,omitempty"`
	// ParticipantIDs lists participating agent user IDs.
	ParticipantIDs []int64 `json:"participant_ids,omitempty"`
	// Labels lists conversation labels returned in message-list metadata.
	Labels []string `json:"labels,omitempty"`
	// AdditionalAttributes holds browser and locale metadata for the conversation.
	AdditionalAttributes *ConversationAdditionalAttributes `json:"additional_attributes,omitempty"`
	// AgentLastSeenAt is when an agent last viewed the conversation.
	AgentLastSeenAt Timestamp `json:"agent_last_seen_at,omitzero"`
	// AssigneeLastSeenAt is when the assignee last viewed the conversation.
	AssigneeLastSeenAt Timestamp `json:"assignee_last_seen_at,omitzero"`
}
```

ConversationMeta holds structured sender, assignee, and channel metadata
returned on [Conversation] and [MessageListResult].

**Campos:**

- `Sender` (`*Contact`) — tag ``json:"sender,omitempty"``: Sender is the contact who initiated the conversation.
- `Contact` (`*Contact`) — tag ``json:"contact,omitempty"``: Contact is the contact details returned on message-list metadata.
- `Assignee` (`*Profile`) — tag ``json:"assignee,omitempty"``: Assignee is the assigned agent profile when present.
- `Channel` (`string`) — tag ``json:"channel,omitempty"``: Channel is the channel class name (for example, "Channel::WebWidget").
- `HMACVerified` (`bool`) — tag ``json:"hmac_verified,omitempty"``: HMACVerified reports whether the contact identity hash was verified.
- `ParticipantIDs` (`[]int64`) — tag ``json:"participant_ids,omitempty"``: ParticipantIDs lists participating agent user IDs.
- `Labels` (`[]string`) — tag ``json:"labels,omitempty"``: Labels lists conversation labels returned in message-list metadata.
- `AdditionalAttributes` (`*ConversationAdditionalAttributes`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes holds browser and locale metadata for the conversation.
- `AgentLastSeenAt` (`Timestamp`) — tag ``json:"agent_last_seen_at,omitzero"``: AgentLastSeenAt is when an agent last viewed the conversation.
- `AssigneeLastSeenAt` (`Timestamp`) — tag ``json:"assignee_last_seen_at,omitzero"``: AssigneeLastSeenAt is when the assignee last viewed the conversation.

#### `type ConversationMetrics` (struct)

```go
type ConversationMetrics struct {
	// Open is the number of currently open conversations.
	Open int `json:"open"`
	// Unattended is the number of unattended conversations.
	Unattended int `json:"unattended"`
	// Unassigned is the number of unassigned conversations.
	Unassigned int `json:"unassigned"`
	// Agents holds per-agent live metrics when querying with type=agent.
	Agents []AgentConversationMetrics `json:"-"`
	// Raw preserves the raw JSON payload for account or per-agent metrics.
	Raw json.RawMessage `json:"-"`
}
```

ConversationMetrics holds live conversation counters returned by
/api/v2/accounts/{account_id}/reports/conversations.

**Campos:**

- `Open` (`int`) — tag ``json:"open"``: Open is the number of currently open conversations.
- `Unattended` (`int`) — tag ``json:"unattended"``: Unattended is the number of unattended conversations.
- `Unassigned` (`int`) — tag ``json:"unassigned"``: Unassigned is the number of unassigned conversations.
- `Agents` (`[]AgentConversationMetrics`) — tag ``json:"-"``: Agents holds per-agent live metrics when querying with type=agent.
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw preserves the raw JSON payload for account or per-agent metrics.

#### `type ConversationPriority` (named)

```go
type ConversationPriority string
```

ConversationPriority identifies the urgency level of a conversation.

#### `type ConversationStatus` (named)

```go
type ConversationStatus string
```

ConversationStatus identifies the lifecycle state of a conversation.

#### `type ConversationToggleStatusRequest` (struct)

```go
type ConversationToggleStatusRequest struct {
	// Status is the target conversation status.
	Status ConversationStatus `json:"status"`
	// SnoozedUntil is the Unix timestamp until which the conversation is snoozed.
	SnoozedUntil *int64 `json:"snoozed_until,omitempty"`
}
```

ConversationToggleStatusRequest updates conversation status and optional snooze.

**Campos:**

- `Status` (`ConversationStatus`) — tag ``json:"status"``: Status is the target conversation status.
- `SnoozedUntil` (`*int64`) — tag ``json:"snoozed_until,omitempty"``: SnoozedUntil is the Unix timestamp until which the conversation is snoozed.

#### `type ConversationToggleStatusResponse` (struct)

```go
type ConversationToggleStatusResponse struct {
	// Meta holds extra response metadata.
	Meta json.RawMessage `json:"meta,omitempty"`
	// Payload holds the updated status details.
	Payload struct {
		// Success reports whether the status transition succeeded.
		Success bool `json:"success"`
		// CurrentStatus is the new conversation status.
		CurrentStatus ConversationStatus `json:"current_status"`
		// ConversationID is the updated conversation identifier.
		ConversationID int64 `json:"conversation_id"`
		// AccountID is the owning account identifier.
		AccountID int64 `json:"account_id"`
	} `json:"payload"`
}
```

ConversationToggleStatusResponse is returned by ToggleStatus.

**Campos:**

- `Meta` (`json.RawMessage`) — tag ``json:"meta,omitempty"``: Meta holds extra response metadata.
- `Payload` (`struct {
	// Success reports whether the status transition succeeded.
	Success bool `json:"success"`
	// CurrentStatus is the new conversation status.
	CurrentStatus ConversationStatus `json:"current_status"`
	// ConversationID is the updated conversation identifier.
	ConversationID int64 `json:"conversation_id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id"`
}`) — tag ``json:"payload"``: Payload holds the updated status details.

#### `type ConversationToggleTypingRequest` (struct)

```go
type ConversationToggleTypingRequest struct {
	// TypingStatus is "on" or "off".
	TypingStatus TypingStatus `json:"typing_status"`
	// IsPrivate indicates typing a private internal note.
	IsPrivate bool `json:"is_private,omitempty"`
}
```

ConversationToggleTypingRequest toggles the typing indicator state.

**Campos:**

- `TypingStatus` (`TypingStatus`) — tag ``json:"typing_status"``: TypingStatus is "on" or "off".
- `IsPrivate` (`bool`) — tag ``json:"is_private,omitempty"``: IsPrivate indicates typing a private internal note.

#### `type ConversationUpdate` (struct)

```go
type ConversationUpdate struct {
	// Priority updates the conversation priority.
	Priority *ConversationPriority `json:"priority,omitempty"`
	// SLAPolicyID updates the SLA policy identifier.
	SLAPolicyID *int64 `json:"sla_policy_id,omitempty"`
}
```

ConversationUpdate holds partial update fields for [ConversationsService.Update].

**Campos:**

- `Priority` (`*ConversationPriority`) — tag ``json:"priority,omitempty"``: Priority updates the conversation priority.
- `SLAPolicyID` (`*int64`) — tag ``json:"sla_policy_id,omitempty"``: SLAPolicyID updates the SLA policy identifier.

#### `type ConversationsService` (struct)

```go
type ConversationsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

ConversationsService handles Application API conversation endpoints
(/api/v1/accounts/{account_id}/conversations).

**Métodos:**

```go
func (s *ConversationsService) All(ctx context.Context, accountID int64, opts ConversationListOptions) iter.Seq2[Conversation, error]
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ConversationListOptions`
- **Retornos:** `iter.Seq2[Conversation, error]`

All returns an iterator over all conversations matching opts across pages.

```go
func (s *ConversationsService) Assign(ctx context.Context, accountID, conversationID int64, in ConversationAssignment) (json.RawMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `in ConversationAssignment`
- **Retornos:** `json.RawMessage`, `*Response`, `error`

Assign assigns conversationID to an agent and/or team
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/assignments).
This write operation is never retried automatically on failure.

```go
func (s *ConversationsService) Create(ctx context.Context, accountID int64, in ConversationCreate) (Conversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in ConversationCreate`
- **Retornos:** `Conversation`, `*Response`, `error`

Create creates a new conversation (POST /api/v1/accounts/{account_id}/conversations).
WARNING: When Message is set, this operation sends an external message to a
contact. It is never retried automatically on failure.

```go
func (s *ConversationsService) DestroyCustomAttributes(ctx context.Context, accountID, conversationID int64, keys []string) (map[string]any, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `keys []string`
- **Retornos:** `map[string]any`, `*Response`, `error`

DestroyCustomAttributes deletes the named custom attribute keys from conversationID
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/destroy_custom_attributes).
WARNING: This destructive operation removes stored attribute data and is
never retried automatically on failure.

```go
func (s *ConversationsService) Filter(ctx context.Context, accountID int64, req FilterRequest, opts ConversationFilterOptions) (Page[Conversation], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `req FilterRequest`, `opts ConversationFilterOptions`
- **Retornos:** `Page[Conversation]`, `*Response`, `error`

Filter queries conversations using structured filter predicates
(POST /api/v1/accounts/{account_id}/conversations/filter).

```go
func (s *ConversationsService) FilterAll(ctx context.Context, accountID int64, req FilterRequest, opts ConversationFilterOptions) iter.Seq2[Conversation, error]
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `req FilterRequest`, `opts ConversationFilterOptions`
- **Retornos:** `iter.Seq2[Conversation, error]`

FilterAll returns an iterator over all conversations matching req across pages.

```go
func (s *ConversationsService) Get(ctx context.Context, accountID, conversationID int64) (Conversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`
- **Retornos:** `Conversation`, `*Response`, `error`

Get retrieves details of conversationID
(GET /api/v1/accounts/{account_id}/conversations/{conversation_id}).

```go
func (s *ConversationsService) List(ctx context.Context, accountID int64, opts ConversationListOptions) (Page[Conversation], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ConversationListOptions`
- **Retornos:** `Page[Conversation]`, `*Response`, `error`

List returns a page of conversations in accountID
(GET /api/v1/accounts/{account_id}/conversations).

```go
func (s *ConversationsService) ListLabels(ctx context.Context, accountID, conversationID int64) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`
- **Retornos:** `[]string`, `*Response`, `error`

ListLabels lists labels attached to conversationID
(GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/labels).

```go
func (s *ConversationsService) Meta(ctx context.Context, accountID int64, opts ConversationListOptions) (ConversationCounts, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ConversationListOptions`
- **Retornos:** `ConversationCounts`, `*Response`, `error`

Meta returns conversation counters matching opts
(GET /api/v1/accounts/{account_id}/conversations/meta).

```go
func (s *ConversationsService) ReportingEvents(ctx context.Context, accountID, conversationID int64) ([]ReportingEvent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`
- **Retornos:** `[]ReportingEvent`, `*Response`, `error`

ReportingEvents lists reporting events for conversationID
(GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/reporting_events).

```go
func (s *ConversationsService) SetCustomAttributes(ctx context.Context, accountID, conversationID int64, in ConversationCustomAttributesRequest) (map[string]any, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `in ConversationCustomAttributesRequest`
- **Retornos:** `map[string]any`, `*Response`, `error`

SetCustomAttributes updates or merges custom attributes on conversationID
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/custom_attributes).
This write operation is never retried automatically on failure.

```go
func (s *ConversationsService) SetLabels(ctx context.Context, accountID, conversationID int64, labels []string) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `labels []string`
- **Retornos:** `[]string`, `*Response`, `error`

SetLabels replaces the labels attached to conversationID
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/labels).
This write operation is never retried automatically on failure.

```go
func (s *ConversationsService) TogglePriority(ctx context.Context, accountID, conversationID int64, priority ConversationPriority) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `priority ConversationPriority`
- **Retornos:** `*Response`, `error`

TogglePriority sets the priority of conversationID
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_priority).
This write operation is never retried automatically on failure.

```go
func (s *ConversationsService) ToggleStatus(ctx context.Context, accountID, conversationID int64, in ConversationToggleStatusRequest) (ConversationToggleStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `in ConversationToggleStatusRequest`
- **Retornos:** `ConversationToggleStatusResponse`, `*Response`, `error`

ToggleStatus changes the status of conversationID
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_status).
This write operation is never retried automatically on failure.

```go
func (s *ConversationsService) ToggleTyping(ctx context.Context, accountID, conversationID int64, in ConversationToggleTypingRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `in ConversationToggleTypingRequest`
- **Retornos:** `*Response`, `error`

ToggleTyping sets the typing indicator for conversationID
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/toggle_typing_status).
This write operation is never retried automatically on failure.

```go
func (s *ConversationsService) Update(ctx context.Context, accountID, conversationID int64, in ConversationUpdate) (Conversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `in ConversationUpdate`
- **Retornos:** `Conversation`, `*Response`, `error`

Update modifies conversationID
(PATCH /api/v1/accounts/{account_id}/conversations/{conversation_id}).
This write operation is never retried automatically on failure.

```go
func (s *ConversationsService) UpdateLastSeen(ctx context.Context, accountID, conversationID int64) (Conversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`
- **Retornos:** `Conversation`, `*Response`, `error`

UpdateLastSeen marks conversationID as seen by the agent and returns the
updated conversation when present
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/update_last_seen).
This write operation is never retried automatically on failure.

#### `type CustomAttribute` (struct)

```go
type CustomAttribute struct {
	// ID is the definition identifier.
	ID int64 `json:"id"`
	// AttributeDisplayName is the label shown in the UI.
	AttributeDisplayName string `json:"attribute_display_name"`
	// AttributeDisplayType is the value type (for example, "text", "number", "list").
	AttributeDisplayType string `json:"attribute_display_type"`
	// AttributeDescription explains the attribute purpose.
	AttributeDescription string `json:"attribute_description,omitempty"`
	// AttributeKey is the machine key stored in custom_attributes maps.
	AttributeKey string `json:"attribute_key"`
	// AttributeModel is the owning model ("conversation_attribute" or "contact_attribute").
	AttributeModel string `json:"attribute_model"`
	// DefaultValue holds the optional default value.
	DefaultValue any `json:"default_value,omitempty"`
	// AttributeValues holds allowed values for list-type attributes.
	AttributeValues []string `json:"attribute_values,omitempty"`
	// RegexPattern is an optional validation regex.
	RegexPattern string `json:"regex_pattern,omitempty"`
	// RegexCue is an optional validation hint shown to agents.
	RegexCue string `json:"regex_cue,omitempty"`
	// CreatedAt is when the definition was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the definition was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomAttribute represents a custom attribute schema definition in Chatwoot.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the definition identifier.
- `AttributeDisplayName` (`string`) — tag ``json:"attribute_display_name"``: AttributeDisplayName is the label shown in the UI.
- `AttributeDisplayType` (`string`) — tag ``json:"attribute_display_type"``: AttributeDisplayType is the value type (for example, "text", "number", "list").
- `AttributeDescription` (`string`) — tag ``json:"attribute_description,omitempty"``: AttributeDescription explains the attribute purpose.
- `AttributeKey` (`string`) — tag ``json:"attribute_key"``: AttributeKey is the machine key stored in custom_attributes maps.
- `AttributeModel` (`string`) — tag ``json:"attribute_model"``: AttributeModel is the owning model ("conversation_attribute" or "contact_attribute").
- `DefaultValue` (`any`) — tag ``json:"default_value,omitempty"``: DefaultValue holds the optional default value.
- `AttributeValues` (`[]string`) — tag ``json:"attribute_values,omitempty"``: AttributeValues holds allowed values for list-type attributes.
- `RegexPattern` (`string`) — tag ``json:"regex_pattern,omitempty"``: RegexPattern is an optional validation regex.
- `RegexCue` (`string`) — tag ``json:"regex_cue,omitempty"``: RegexCue is an optional validation hint shown to agents.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the definition was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the definition was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c CustomAttribute) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [CustomAttribute] fields merged with unknown fields preserved in Extra.

```go
func (c *CustomAttribute) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [CustomAttribute] fields and preserves unknown JSON keys in Extra.

#### `type CustomAttributeCreate` (struct)

```go
type CustomAttributeCreate struct {
	// AttributeDisplayName is the human-readable name.
	AttributeDisplayName string `json:"attribute_display_name"`
	// AttributeDisplayType is the value type (for example, "text", "number", "list").
	AttributeDisplayType string `json:"attribute_display_type"`
	// AttributeDescription is an optional description.
	AttributeDescription *string `json:"attribute_description,omitempty"`
	// AttributeKey is the unique key name.
	AttributeKey string `json:"attribute_key"`
	// AttributeModel is "conversation_attribute" or "contact_attribute" (or 0/1).
	AttributeModel string `json:"attribute_model"`
	// AttributeValues lists options when AttributeDisplayType is "list".
	AttributeValues []string `json:"attribute_values,omitempty"`
	// RegexPattern sets an optional validation pattern.
	RegexPattern *string `json:"regex_pattern,omitempty"`
	// RegexCue sets an optional regex validation hint.
	RegexCue *string `json:"regex_cue,omitempty"`
}
```

CustomAttributeCreate holds input fields for [CustomAttributesService.Create].

**Campos:**

- `AttributeDisplayName` (`string`) — tag ``json:"attribute_display_name"``: AttributeDisplayName is the human-readable name.
- `AttributeDisplayType` (`string`) — tag ``json:"attribute_display_type"``: AttributeDisplayType is the value type (for example, "text", "number", "list").
- `AttributeDescription` (`*string`) — tag ``json:"attribute_description,omitempty"``: AttributeDescription is an optional description.
- `AttributeKey` (`string`) — tag ``json:"attribute_key"``: AttributeKey is the unique key name.
- `AttributeModel` (`string`) — tag ``json:"attribute_model"``: AttributeModel is "conversation_attribute" or "contact_attribute" (or 0/1).
- `AttributeValues` (`[]string`) — tag ``json:"attribute_values,omitempty"``: AttributeValues lists options when AttributeDisplayType is "list".
- `RegexPattern` (`*string`) — tag ``json:"regex_pattern,omitempty"``: RegexPattern sets an optional validation pattern.
- `RegexCue` (`*string`) — tag ``json:"regex_cue,omitempty"``: RegexCue sets an optional regex validation hint.

#### `type CustomAttributeUpdate` (struct)

```go
type CustomAttributeUpdate struct {
	// AttributeDisplayName updates the human-readable name.
	AttributeDisplayName *string `json:"attribute_display_name,omitempty"`
	// AttributeDisplayType updates the attribute value type.
	AttributeDisplayType *string `json:"attribute_display_type,omitempty"`
	// AttributeDescription updates the description.
	AttributeDescription *string `json:"attribute_description,omitempty"`
	// AttributeKey updates the unique attribute key.
	AttributeKey *string `json:"attribute_key,omitempty"`
	// AttributeModel updates the target attribute model.
	AttributeModel *string `json:"attribute_model,omitempty"`
	// AttributeValues updates allowed list values.
	AttributeValues []string `json:"attribute_values,omitempty"`
	// RegexPattern updates the validation pattern.
	RegexPattern *string `json:"regex_pattern,omitempty"`
	// RegexCue updates the validation hint.
	RegexCue *string `json:"regex_cue,omitempty"`
}
```

CustomAttributeUpdate holds partial update fields for [CustomAttributesService.Update].

**Campos:**

- `AttributeDisplayName` (`*string`) — tag ``json:"attribute_display_name,omitempty"``: AttributeDisplayName updates the human-readable name.
- `AttributeDisplayType` (`*string`) — tag ``json:"attribute_display_type,omitempty"``: AttributeDisplayType updates the attribute value type.
- `AttributeDescription` (`*string`) — tag ``json:"attribute_description,omitempty"``: AttributeDescription updates the description.
- `AttributeKey` (`*string`) — tag ``json:"attribute_key,omitempty"``: AttributeKey updates the unique attribute key.
- `AttributeModel` (`*string`) — tag ``json:"attribute_model,omitempty"``: AttributeModel updates the target attribute model.
- `AttributeValues` (`[]string`) — tag ``json:"attribute_values,omitempty"``: AttributeValues updates allowed list values.
- `RegexPattern` (`*string`) — tag ``json:"regex_pattern,omitempty"``: RegexPattern updates the validation pattern.
- `RegexCue` (`*string`) — tag ``json:"regex_cue,omitempty"``: RegexCue updates the validation hint.

#### `type CustomAttributesService` (struct)

```go
type CustomAttributesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

CustomAttributesService handles custom attribute definition endpoints
(/api/v1/accounts/{account_id}/custom_attribute_definitions).

**Métodos:**

```go
func (s *CustomAttributesService) Create(ctx context.Context, accountID int64, in CustomAttributeCreate) (CustomAttribute, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in CustomAttributeCreate`
- **Retornos:** `CustomAttribute`, `*Response`, `error`

Create creates a custom attribute definition
(POST /api/v1/accounts/{account_id}/custom_attribute_definitions).
This write operation is never retried automatically on failure.

```go
func (s *CustomAttributesService) Delete(ctx context.Context, accountID, attributeID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `attributeID int64`
- **Retornos:** `*Response`, `error`

Delete removes attributeID
(DELETE /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}).
WARNING: This destructive operation permanently removes the attribute
definition and is never retried automatically on failure.

```go
func (s *CustomAttributesService) Get(ctx context.Context, accountID, attributeID int64) (CustomAttribute, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `attributeID int64`
- **Retornos:** `CustomAttribute`, `*Response`, `error`

Get retrieves attributeID
(GET /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}).

```go
func (s *CustomAttributesService) List(ctx context.Context, accountID int64, attributeModel string) ([]CustomAttribute, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `attributeModel string`
- **Retornos:** `[]CustomAttribute`, `*Response`, `error`

List lists custom attribute definitions in accountID, optionally filtered by
attributeModel ("conversation_attribute" or "contact_attribute")
(GET /api/v1/accounts/{account_id}/custom_attribute_definitions).

```go
func (s *CustomAttributesService) Update(ctx context.Context, accountID, attributeID int64, in CustomAttributeUpdate) (CustomAttribute, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `attributeID int64`, `in CustomAttributeUpdate`
- **Retornos:** `CustomAttribute`, `*Response`, `error`

Update modifies attributeID
(PATCH /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}).
This write operation is never retried automatically on failure.

#### `type CustomFilter` (struct)

```go
type CustomFilter struct {
	// ID is the filter identifier.
	ID int64 `json:"id"`
	// Name is the display name of the filter.
	Name string `json:"name"`
	// FilterType is "conversation" or "contact".
	FilterType string `json:"filter_type,omitempty"`
	// Type is the filter type field returned by Chatwoot responses.
	Type string `json:"type,omitempty"`
	// Query holds the raw filter query definition.
	Query json.RawMessage `json:"query,omitempty"`
	// CreatedAt is when the filter was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the filter was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomFilter represents a saved conversation or contact filter view.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the filter identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the display name of the filter.
- `FilterType` (`string`) — tag ``json:"filter_type,omitempty"``: FilterType is "conversation" or "contact".
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the filter type field returned by Chatwoot responses.
- `Query` (`json.RawMessage`) — tag ``json:"query,omitempty"``: Query holds the raw filter query definition.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the filter was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the filter was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (c CustomFilter) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [CustomFilter] fields merged with unknown fields preserved in Extra.

```go
func (c *CustomFilter) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [CustomFilter] fields and preserves unknown JSON keys in Extra.

#### `type CustomFilterCreate` (struct)

```go
type CustomFilterCreate struct {
	// Name is the display name of the filter.
	Name string `json:"name"`
	// FilterType is "conversation" or "contact".
	FilterType string `json:"filter_type,omitempty"`
	// Type is the filter type field returned by Chatwoot responses.
	Type string `json:"type,omitempty"`
	// Query defines the filter conditions.
	Query map[string]any `json:"query"`
}
```

CustomFilterCreate holds input fields for [CustomFiltersService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the display name of the filter.
- `FilterType` (`string`) — tag ``json:"filter_type,omitempty"``: FilterType is "conversation" or "contact".
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the filter type field returned by Chatwoot responses.
- `Query` (`map[string]any`) — tag ``json:"query"``: Query defines the filter conditions.

#### `type CustomFilterUpdate` (struct)

```go
type CustomFilterUpdate struct {
	// Name updates the filter display name.
	Name *string `json:"name,omitempty"`
	// FilterType updates the filter type.
	FilterType *string `json:"filter_type,omitempty"`
	// Type updates the filter type using the alias field accepted by Chatwoot.
	Type *string `json:"type,omitempty"`
	// Query replaces the filter query definition.
	Query map[string]any `json:"query,omitempty"`
}
```

CustomFilterUpdate holds partial update fields for [CustomFiltersService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the filter display name.
- `FilterType` (`*string`) — tag ``json:"filter_type,omitempty"``: FilterType updates the filter type.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type updates the filter type using the alias field accepted by Chatwoot.
- `Query` (`map[string]any`) — tag ``json:"query,omitempty"``: Query replaces the filter query definition.

#### `type CustomFiltersService` (struct)

```go
type CustomFiltersService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

CustomFiltersService handles saved custom filter endpoints
(/api/v1/accounts/{account_id}/custom_filters).

**Métodos:**

```go
func (s *CustomFiltersService) Create(ctx context.Context, accountID int64, in CustomFilterCreate) (CustomFilter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in CustomFilterCreate`
- **Retornos:** `CustomFilter`, `*Response`, `error`

Create creates a saved custom filter
(POST /api/v1/accounts/{account_id}/custom_filters).
This write operation is never retried automatically on failure.

```go
func (s *CustomFiltersService) Delete(ctx context.Context, accountID, customFilterID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `customFilterID int64`
- **Retornos:** `*Response`, `error`

Delete removes customFilterID
(DELETE /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}).
WARNING: This destructive operation deletes the custom filter and is never
retried automatically on failure.

```go
func (s *CustomFiltersService) Get(ctx context.Context, accountID, customFilterID int64) (CustomFilter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `customFilterID int64`
- **Retornos:** `CustomFilter`, `*Response`, `error`

Get retrieves customFilterID
(GET /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}).

```go
func (s *CustomFiltersService) List(ctx context.Context, accountID int64, filterType string) ([]CustomFilter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `filterType string`
- **Retornos:** `[]CustomFilter`, `*Response`, `error`

List lists saved custom filters in accountID, optionally filtered by
filterType ("conversation" or "contact")
(GET /api/v1/accounts/{account_id}/custom_filters).

```go
func (s *CustomFiltersService) Update(ctx context.Context, accountID, customFilterID int64, in CustomFilterUpdate) (CustomFilter, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `customFilterID int64`, `in CustomFilterUpdate`
- **Retornos:** `CustomFilter`, `*Response`, `error`

Update modifies customFilterID
(PATCH /api/v1/accounts/{account_id}/custom_filters/{custom_filter_id}).
This write operation is never retried automatically on failure.

#### `type DataExport` (struct)

```go
type DataExport struct {
	// ID is the data export identifier.
	ID int64 `json:"id"`
	// Name is the optional display name of the export job.
	Name string `json:"name,omitempty"`
	// Status is the job state (for example, "queued", "completed", "failed").
	Status string `json:"status,omitempty"`
	// DataType identifies the exported dataset ("contacts" or "conversations").
	DataType string `json:"data_type,omitempty"`
	// ExportType identifies the exported resource type when present.
	ExportType string `json:"export_type,omitempty"`
	// FileFormat is the output file format ("csv" or "zip").
	FileFormat string `json:"file_format,omitempty"`
	// FileURL is the download URL when present.
	FileURL string `json:"file_url,omitempty"`
	// Downloadable reports whether the export artifact is ready to download.
	Downloadable bool `json:"downloadable,omitempty"`
	// CanRetry reports whether a failed or stalled export can be retried.
	CanRetry bool `json:"can_retry,omitempty"`
	// CanRerun reports whether the legacy rerun endpoint is available.
	CanRerun bool `json:"can_rerun,omitempty"`
	// Stalled reports whether the export job is stalled.
	Stalled bool `json:"stalled,omitempty"`
	// ProcessedRecords is the number of processed records so far.
	ProcessedRecords int `json:"processed_records,omitempty"`
	// TotalRecords is the total number of records to export.
	TotalRecords int `json:"total_records,omitempty"`
	// ErrorMessage holds the failure reason when the job failed.
	ErrorMessage string `json:"error_message,omitempty"`
	// InitiatedBy holds metadata about the user who started the export.
	InitiatedBy *DataExportInitiatedBy `json:"initiated_by,omitempty"`
	// ExportOptions holds raw options applied to the export.
	ExportOptions json.RawMessage `json:"export_options,omitempty"`
	// StartedAt is when processing began.
	StartedAt Timestamp `json:"started_at,omitzero"`
	// CompletedAt is when processing finished.
	CompletedAt Timestamp `json:"completed_at,omitzero"`
	// ExpiresAt is when the artifact download expires.
	ExpiresAt Timestamp `json:"expires_at,omitzero"`
	// ArtifactsExpiredAt is when expired artifacts were purged.
	ArtifactsExpiredAt Timestamp `json:"artifacts_expired_at,omitzero"`
	// CreatedAt is when the export job was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the export job was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Raw preserves additional fields returned by the server.
	Raw json.RawMessage `json:"-"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DataExport represents an asynchronous contact or conversation data export.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the data export identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the optional display name of the export job.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the job state (for example, "queued", "completed", "failed").
- `DataType` (`string`) — tag ``json:"data_type,omitempty"``: DataType identifies the exported dataset ("contacts" or "conversations").
- `ExportType` (`string`) — tag ``json:"export_type,omitempty"``: ExportType identifies the exported resource type when present.
- `FileFormat` (`string`) — tag ``json:"file_format,omitempty"``: FileFormat is the output file format ("csv" or "zip").
- `FileURL` (`string`) — tag ``json:"file_url,omitempty"``: FileURL is the download URL when present.
- `Downloadable` (`bool`) — tag ``json:"downloadable,omitempty"``: Downloadable reports whether the export artifact is ready to download.
- `CanRetry` (`bool`) — tag ``json:"can_retry,omitempty"``: CanRetry reports whether a failed or stalled export can be retried.
- `CanRerun` (`bool`) — tag ``json:"can_rerun,omitempty"``: CanRerun reports whether the legacy rerun endpoint is available.
- `Stalled` (`bool`) — tag ``json:"stalled,omitempty"``: Stalled reports whether the export job is stalled.
- `ProcessedRecords` (`int`) — tag ``json:"processed_records,omitempty"``: ProcessedRecords is the number of processed records so far.
- `TotalRecords` (`int`) — tag ``json:"total_records,omitempty"``: TotalRecords is the total number of records to export.
- `ErrorMessage` (`string`) — tag ``json:"error_message,omitempty"``: ErrorMessage holds the failure reason when the job failed.
- `InitiatedBy` (`*DataExportInitiatedBy`) — tag ``json:"initiated_by,omitempty"``: InitiatedBy holds metadata about the user who started the export.
- `ExportOptions` (`json.RawMessage`) — tag ``json:"export_options,omitempty"``: ExportOptions holds raw options applied to the export.
- `StartedAt` (`Timestamp`) — tag ``json:"started_at,omitzero"``: StartedAt is when processing began.
- `CompletedAt` (`Timestamp`) — tag ``json:"completed_at,omitzero"``: CompletedAt is when processing finished.
- `ExpiresAt` (`Timestamp`) — tag ``json:"expires_at,omitzero"``: ExpiresAt is when the artifact download expires.
- `ArtifactsExpiredAt` (`Timestamp`) — tag ``json:"artifacts_expired_at,omitzero"``: ArtifactsExpiredAt is when expired artifacts were purged.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the export job was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the export job was last updated.
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw preserves additional fields returned by the server.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (d DataExport) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [DataExport] fields merged with unknown fields preserved in Extra.

```go
func (d *DataExport) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [DataExport] fields and preserves unknown JSON keys in Extra.

#### `type DataExportCapacity` (struct)

```go
type DataExportCapacity struct {
	// Limit is the maximum number of concurrent or allowed data exports.
	Limit int `json:"limit"`
	// InUse is the number of data export slots currently in use.
	InUse int `json:"in_use"`
}
```

DataExportCapacity holds concurrency and quota capacity counters returned by
[DataExportsService.List].

**Campos:**

- `Limit` (`int`) — tag ``json:"limit"``: Limit is the maximum number of concurrent or allowed data exports.
- `InUse` (`int`) — tag ``json:"in_use"``: InUse is the number of data export slots currently in use.

#### `type DataExportCreate` (struct)

```go
type DataExportCreate struct {
	// DataType selects "contacts" or "conversations".
	DataType string `json:"data_type"`
	// ScopeName optionally names the contact export scope.
	ScopeName *string `json:"scope_name,omitempty"`
	// Columns selects the ordered columns to export (conversation exports).
	Columns []string `json:"columns,omitempty"`
	// ColumnNames selects the ordered columns to export (contact exports).
	ColumnNames []string `json:"column_names,omitempty"`
	// Label filters contact exports by label.
	Label *string `json:"label,omitempty"`
	// Payload applies legacy contact filter predicates.
	Payload []FilterCondition `json:"payload,omitempty"`
	// Filters applies structured export filter criteria.
	Filters *DataExportFilters `json:"filters,omitempty"`
	// IncludeMessageHistory includes full conversation transcripts when true.
	IncludeMessageHistory *bool `json:"include_message_history,omitempty"`
}
```

DataExportCreate holds input fields for [DataExportsService.Create].

**Campos:**

- `DataType` (`string`) — tag ``json:"data_type"``: DataType selects "contacts" or "conversations".
- `ScopeName` (`*string`) — tag ``json:"scope_name,omitempty"``: ScopeName optionally names the contact export scope.
- `Columns` (`[]string`) — tag ``json:"columns,omitempty"``: Columns selects the ordered columns to export (conversation exports).
- `ColumnNames` (`[]string`) — tag ``json:"column_names,omitempty"``: ColumnNames selects the ordered columns to export (contact exports).
- `Label` (`*string`) — tag ``json:"label,omitempty"``: Label filters contact exports by label.
- `Payload` (`[]FilterCondition`) — tag ``json:"payload,omitempty"``: Payload applies legacy contact filter predicates.
- `Filters` (`*DataExportFilters`) — tag ``json:"filters,omitempty"``: Filters applies structured export filter criteria.
- `IncludeMessageHistory` (`*bool`) — tag ``json:"include_message_history,omitempty"``: IncludeMessageHistory includes full conversation transcripts when true.

#### `type DataExportDateRange` (struct)

```go
type DataExportDateRange struct {
	// GTE is the inclusive lower bound timestamp (RFC 3339 or date string).
	GTE string `json:"gte,omitempty"`
	// LT is the exclusive upper bound timestamp (RFC 3339 or date string).
	LT string `json:"lt,omitempty"`
}
```

DataExportDateRange bounds a timestamp filter on [DataExportFilters].

**Campos:**

- `GTE` (`string`) — tag ``json:"gte,omitempty"``: GTE is the inclusive lower bound timestamp (RFC 3339 or date string).
- `LT` (`string`) — tag ``json:"lt,omitempty"``: LT is the exclusive upper bound timestamp (RFC 3339 or date string).

#### `type DataExportDownload` (struct)

```go
type DataExportDownload struct {
	// DownloadURL is the temporary URL to download the export artifact.
	DownloadURL string `json:"download_url"`
}
```

DataExportDownload holds the signed download URL returned by
[DataExportsService.Download].

**Campos:**

- `DownloadURL` (`string`) — tag ``json:"download_url"``: DownloadURL is the temporary URL to download the export artifact.

#### `type DataExportFilters` (struct)

```go
type DataExportFilters struct {
	// AssigneeIDs filters conversations by assigned agent IDs.
	AssigneeIDs []int64 `json:"assignee_ids,omitempty"`
	// CreatedAt filters records by creation date range.
	CreatedAt *DataExportDateRange `json:"created_at,omitempty"`
	// InboxIDs filters records by inbox IDs.
	InboxIDs []int64 `json:"inbox_ids,omitempty"`
	// LabelIDs filters records by label IDs.
	LabelIDs []int64 `json:"label_ids,omitempty"`
	// Priorities filters conversations by priority values.
	Priorities []string `json:"priorities,omitempty"`
	// Statuses filters conversations by status values.
	Statuses []string `json:"statuses,omitempty"`
	// TeamIDs filters conversations by team IDs.
	TeamIDs []int64 `json:"team_ids,omitempty"`
}
```

DataExportFilters configures structured filter criteria for
[DataExportsService.Create] and [DataExportsService.Preview].

**Campos:**

- `AssigneeIDs` (`[]int64`) — tag ``json:"assignee_ids,omitempty"``: AssigneeIDs filters conversations by assigned agent IDs.
- `CreatedAt` (`*DataExportDateRange`) — tag ``json:"created_at,omitempty"``: CreatedAt filters records by creation date range.
- `InboxIDs` (`[]int64`) — tag ``json:"inbox_ids,omitempty"``: InboxIDs filters records by inbox IDs.
- `LabelIDs` (`[]int64`) — tag ``json:"label_ids,omitempty"``: LabelIDs filters records by label IDs.
- `Priorities` (`[]string`) — tag ``json:"priorities,omitempty"``: Priorities filters conversations by priority values.
- `Statuses` (`[]string`) — tag ``json:"statuses,omitempty"``: Statuses filters conversations by status values.
- `TeamIDs` (`[]int64`) — tag ``json:"team_ids,omitempty"``: TeamIDs filters conversations by team IDs.

#### `type DataExportInitiatedBy` (struct)

```go
type DataExportInitiatedBy struct {
	// ID is the initiating user identifier.
	ID int64 `json:"id,omitempty"`
	// Name is the initiating user's display name.
	Name string `json:"name,omitempty"`
	// Email is the initiating user's email address.
	Email string `json:"email,omitempty"`
}
```

DataExportInitiatedBy identifies the user who initiated a [DataExport].

**Campos:**

- `ID` (`int64`) — tag ``json:"id,omitempty"``: ID is the initiating user identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the initiating user's display name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the initiating user's email address.

#### `type DataExportListOptions` (struct)

```go
type DataExportListOptions struct {
	// Status filters exports by job status.
	Status string
	// BeforeID paginates exports older than this export ID.
	BeforeID int64
}
```

DataExportListOptions configures [DataExportsService.List].

**Campos:**

- `Status` (`string`): Status filters exports by job status.
- `BeforeID` (`int64`): BeforeID paginates exports older than this export ID.

#### `type DataExportListResult` (struct)

```go
type DataExportListResult struct {
	// Payload contains the returned export jobs.
	Payload []DataExport `json:"payload"`
	// HasMore reports whether older exports exist before the last item.
	HasMore bool `json:"has_more,omitempty"`
	// Capacity holds concurrency/quota capacity counters returned by Chatwoot.
	Capacity *DataExportCapacity `json:"capacity,omitempty"`
}
```

DataExportListResult holds the list of data exports and account capacity
metadata returned by [DataExportsService.List].

**Campos:**

- `Payload` (`[]DataExport`) — tag ``json:"payload"``: Payload contains the returned export jobs.
- `HasMore` (`bool`) — tag ``json:"has_more,omitempty"``: HasMore reports whether older exports exist before the last item.
- `Capacity` (`*DataExportCapacity`) — tag ``json:"capacity,omitempty"``: Capacity holds concurrency/quota capacity counters returned by Chatwoot.

#### `type DataExportPreviewRequest` (struct)

```go
type DataExportPreviewRequest struct {
	// DataType selects "conversations" or "contacts".
	DataType string `json:"data_type,omitempty"`
	// Columns selects the ordered preview columns.
	Columns []string `json:"columns,omitempty"`
	// Filters applies structured export filter criteria.
	Filters *DataExportFilters `json:"filters,omitempty"`
	// IncludeMessageHistory includes message history when true.
	IncludeMessageHistory *bool `json:"include_message_history,omitempty"`
}
```

DataExportPreviewRequest holds input fields for [DataExportsService.Preview].

**Campos:**

- `DataType` (`string`) — tag ``json:"data_type,omitempty"``: DataType selects "conversations" or "contacts".
- `Columns` (`[]string`) — tag ``json:"columns,omitempty"``: Columns selects the ordered preview columns.
- `Filters` (`*DataExportFilters`) — tag ``json:"filters,omitempty"``: Filters applies structured export filter criteria.
- `IncludeMessageHistory` (`*bool`) — tag ``json:"include_message_history,omitempty"``: IncludeMessageHistory includes message history when true.

#### `type DataExportPreviewResult` (struct)

```go
type DataExportPreviewResult struct {
	// FileFormat is the resulting archive format ("csv" or "zip").
	FileFormat string `json:"file_format"`
	// Rows holds up to 5 preview rows as raw JSON objects.
	Rows []json.RawMessage `json:"rows"`
}
```

DataExportPreviewResult holds the preview response returned by
[DataExportsService.Preview].

**Campos:**

- `FileFormat` (`string`) — tag ``json:"file_format"``: FileFormat is the resulting archive format ("csv" or "zip").
- `Rows` (`[]json.RawMessage`) — tag ``json:"rows"``: Rows holds up to 5 preview rows as raw JSON objects.

#### `type DataExportsService` (struct)

```go
type DataExportsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

DataExportsService handles Application API data export endpoints
(/api/v1/accounts/{account_id}/data_exports).

**Métodos:**

```go
func (s *DataExportsService) Create(ctx context.Context, accountID int64, in DataExportCreate) (DataExport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in DataExportCreate`
- **Retornos:** `DataExport`, `*Response`, `error`

Create queues a new data export job
(POST /api/v1/accounts/{account_id}/data_exports).
This write operation is never retried automatically on failure.

```go
func (s *DataExportsService) Download(ctx context.Context, accountID, exportID int64) (DataExportDownload, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `exportID int64`
- **Retornos:** `DataExportDownload`, `*Response`, `error`

Download retrieves the signed download URL for a completed export
(GET /api/v1/accounts/{account_id}/data_exports/{id}/download).

```go
func (s *DataExportsService) Get(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `exportID int64`
- **Retornos:** `DataExport`, `*Response`, `error`

Get retrieves exportID details
(GET /api/v1/accounts/{account_id}/data_exports/{id}).

```go
func (s *DataExportsService) List(ctx context.Context, accountID int64, opts DataExportListOptions) (DataExportListResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts DataExportListOptions`
- **Retornos:** `DataExportListResult`, `*Response`, `error`

List lists data export jobs and capacity metadata in accountID
(GET /api/v1/accounts/{account_id}/data_exports).

```go
func (s *DataExportsService) Preview(ctx context.Context, accountID int64, in DataExportPreviewRequest) (DataExportPreviewResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in DataExportPreviewRequest`
- **Retornos:** `DataExportPreviewResult`, `*Response`, `error`

Preview returns sample rows and expected file format for a conversation export
(POST /api/v1/accounts/{account_id}/data_exports/preview).

```go
func (s *DataExportsService) Retry(ctx context.Context, accountID, exportID int64) (DataExport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `exportID int64`
- **Retornos:** `DataExport`, `*Response`, `error`

Retry retries a failed or stalled export job
(POST /api/v1/accounts/{account_id}/data_exports/{id}/retry).
This write operation is never retried automatically on failure.

#### `type DownloadOptions` (struct)

```go
type DownloadOptions struct {
	// MaxBytes caps the maximum number of bytes written for this download.
	// When <= 0, the client's configured maxResponseBytes is used.
	MaxBytes int64
}
```

DownloadOptions configures per-call limits for streaming file downloads.

**Campos:**

- `MaxBytes` (`int64`): MaxBytes caps the maximum number of bytes written for this download.

#### `type EntitySummaryReport` (struct)

```go
type EntitySummaryReport struct {
	// ID is the agent, inbox, or team identifier.
	ID int64 `json:"id"`
	// ConversationsCount is the number of conversations in the date range.
	ConversationsCount int `json:"conversations_count,omitempty"`
	// ResolvedConversationsCount is the number of resolved conversations in the date range.
	ResolvedConversationsCount int `json:"resolved_conversations_count,omitempty"`
	// AvgFirstResponseTime is the average first response time in seconds, or nil when unavailable.
	AvgFirstResponseTime *float64 `json:"avg_first_response_time,omitempty"`
	// AvgReplyTime is the average time between replies in seconds, or nil when unavailable.
	AvgReplyTime *float64 `json:"avg_reply_time,omitempty"`
	// AvgResolutionTime is the average resolution time in seconds, or nil when unavailable.
	AvgResolutionTime *float64 `json:"avg_resolution_time,omitempty"`
}
```

EntitySummaryReport represents one entity's aggregate conversation metrics
returned by /api/v2/accounts/{account_id}/summary_reports/{agent,inbox,team}.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the agent, inbox, or team identifier.
- `ConversationsCount` (`int`) — tag ``json:"conversations_count,omitempty"``: ConversationsCount is the number of conversations in the date range.
- `ResolvedConversationsCount` (`int`) — tag ``json:"resolved_conversations_count,omitempty"``: ResolvedConversationsCount is the number of resolved conversations in the date range.
- `AvgFirstResponseTime` (`*float64`) — tag ``json:"avg_first_response_time,omitempty"``: AvgFirstResponseTime is the average first response time in seconds, or nil when unavailable.
- `AvgReplyTime` (`*float64`) — tag ``json:"avg_reply_time,omitempty"``: AvgReplyTime is the average time between replies in seconds, or nil when unavailable.
- `AvgResolutionTime` (`*float64`) — tag ``json:"avg_resolution_time,omitempty"``: AvgResolutionTime is the average resolution time in seconds, or nil when unavailable.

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

#### `type FilterCondition` (struct)

```go
type FilterCondition struct {
	// AttributeKey is the attribute being filtered (for example, "email" or "status").
	AttributeKey string `json:"attribute_key"`
	// AttributeModel optionally identifies the attribute model (for example, "standard" or "custom").
	AttributeModel *string `json:"attribute_model,omitempty"`
	// CustomAttributeType optionally identifies the custom attribute value type.
	CustomAttributeType *string `json:"custom_attribute_type,omitempty"`
	// FilterOperator is the comparison operator (for example, "equal_to", "contains").
	FilterOperator string `json:"filter_operator"`
	// Values holds the comparison values.
	Values []any `json:"values"`
	// QueryOperator combines this condition with the next ("AND" or "OR").
	QueryOperator string `json:"query_operator,omitempty"`
	// Timezone is an optional IANA timezone for date filters (defaults to UTC).
	Timezone string `json:"timezone,omitempty"`
}
```

FilterCondition describes a single filter predicate used by Chatwoot filter
endpoints for contacts and conversations.

**Campos:**

- `AttributeKey` (`string`) — tag ``json:"attribute_key"``: AttributeKey is the attribute being filtered (for example, "email" or "status").
- `AttributeModel` (`*string`) — tag ``json:"attribute_model,omitempty"``: AttributeModel optionally identifies the attribute model (for example, "standard" or "custom").
- `CustomAttributeType` (`*string`) — tag ``json:"custom_attribute_type,omitempty"``: CustomAttributeType optionally identifies the custom attribute value type.
- `FilterOperator` (`string`) — tag ``json:"filter_operator"``: FilterOperator is the comparison operator (for example, "equal_to", "contains").
- `Values` (`[]any`) — tag ``json:"values"``: Values holds the comparison values.
- `QueryOperator` (`string`) — tag ``json:"query_operator,omitempty"``: QueryOperator combines this condition with the next ("AND" or "OR").
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is an optional IANA timezone for date filters (defaults to UTC).

#### `type FilterRequest` (struct)

```go
type FilterRequest struct {
	// Payload is the ordered list of filter conditions.
	Payload []FilterCondition `json:"payload"`
}
```

FilterRequest wraps filter predicates for POST .../filter endpoints.

**Campos:**

- `Payload` (`[]FilterCondition`) — tag ``json:"payload"``: Payload is the ordered list of filter conditions.

#### `type HelpCenterService` (struct)

```go
type HelpCenterService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

HelpCenterService handles Application API Help Center portal, category, and
article endpoints (/api/v1/accounts/{account_id}/portals).

**Métodos:**

```go
func (s *HelpCenterService) CreateArticle(ctx context.Context, accountID int64, portalSlug string, in ArticleCreate) (Article, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `portalSlug string`, `in ArticleCreate`
- **Retornos:** `Article`, `*Response`, `error`

CreateArticle adds a new article to portalSlug
(POST /api/v1/accounts/{account_id}/portals/{portal_slug}/articles).
This write operation is never retried automatically on failure.

```go
func (s *HelpCenterService) CreateCategory(ctx context.Context, accountID int64, portalSlug string, in CategoryCreate) (Category, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `portalSlug string`, `in CategoryCreate`
- **Retornos:** `Category`, `*Response`, `error`

CreateCategory adds a new category to portalSlug
(POST /api/v1/accounts/{account_id}/portals/{portal_slug}/categories).
This write operation is never retried automatically on failure.

```go
func (s *HelpCenterService) CreatePortal(ctx context.Context, accountID int64, in PortalCreate) (Portal, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in PortalCreate`
- **Retornos:** `Portal`, `*Response`, `error`

CreatePortal creates a new Help Center portal
(POST /api/v1/accounts/{account_id}/portals).
This write operation is never retried automatically on failure.

```go
func (s *HelpCenterService) GetPortal(ctx context.Context, accountID int64, portalSlug string) (Portal, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `portalSlug string`
- **Retornos:** `Portal`, `*Response`, `error`

GetPortal retrieves a portal by portalSlug
(GET /api/v1/accounts/{account_id}/portals/{portal_slug}).

```go
func (s *HelpCenterService) ListPortals(ctx context.Context, accountID int64) ([]Portal, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]Portal`, `*Response`, `error`

ListPortals lists all Help Center portals in accountID
(GET /api/v1/accounts/{account_id}/portals).

```go
func (s *HelpCenterService) UpdatePortal(ctx context.Context, accountID int64, portalSlug string, in PortalUpdate) (Portal, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `portalSlug string`, `in PortalUpdate`
- **Retornos:** `Portal`, `*Response`, `error`

UpdatePortal modifies a portal by portalSlug
(PATCH /api/v1/accounts/{account_id}/portals/{portal_slug}).
This write operation is never retried automatically on failure.

#### `type Inbox` (struct)

```go
type Inbox struct {
	// ID is the inbox identifier.
	ID int64 `json:"id"`
	// Name is the inbox display name.
	Name string `json:"name"`
	// ChannelID is the underlying channel identifier.
	ChannelID int64 `json:"channel_id,omitempty"`
	// ChannelType is the channel class (for example, "Channel::Whatsapp", "Channel::Api").
	ChannelType string `json:"channel_type,omitempty"`
	// AvatarURL is the inbox avatar URL.
	AvatarURL string `json:"avatar_url,omitempty"`
	// GreetingEnabled reports whether a greeting message is active.
	GreetingEnabled bool `json:"greeting_enabled,omitempty"`
	// GreetingMessage is the automatic greeting text.
	GreetingMessage string `json:"greeting_message,omitempty"`
	// WorkingHoursEnabled reports whether working hours are configured.
	WorkingHoursEnabled bool `json:"working_hours_enabled,omitempty"`
	// WorkingHours holds the structured working hours schedule entries.
	WorkingHours []WorkingHour `json:"working_hours,omitempty"`
	// Timezone is the inbox timezone (for example, "America/Sao_Paulo").
	Timezone string `json:"timezone,omitempty"`
	// EnableEmailCollect reports whether pre-chat email collection is enabled.
	EnableEmailCollect bool `json:"enable_email_collect,omitempty"`
	// CSATSurveyEnabled reports whether CSAT surveys are enabled.
	CSATSurveyEnabled bool `json:"csat_survey_enabled,omitempty"`
	// Email is the email address for email channel inboxes.
	Email string `json:"email,omitempty"`
	// PhoneNumber is the phone number for WhatsApp/SMS/Twilio inboxes.
	PhoneNumber string `json:"phone_number,omitempty"`
	// Provider is the channel provider identifier (for example, "whatsapp_cloud").
	Provider string `json:"provider,omitempty"`
	// EnableAutoAssignment reports whether automatic agent assignment is active.
	EnableAutoAssignment bool `json:"enable_auto_assignment,omitempty"`
	// AutoAssignmentConfig holds raw auto-assignment settings.
	AutoAssignmentConfig json.RawMessage `json:"auto_assignment_config,omitempty"`
	// AllowMessagesAfterResolved reports whether contacts can reply after resolution.
	AllowMessagesAfterResolved bool `json:"allow_messages_after_resolved,omitempty"`
	// LockToSingleConversation restricts contacts to a single open conversation.
	LockToSingleConversation bool `json:"lock_to_single_conversation,omitempty"`
	// OutOfOfficeMessage is the message sent outside working hours.
	OutOfOfficeMessage string `json:"out_of_office_message,omitempty"`
	// SenderNameType controls whether friendly or professional sender names are shown.
	SenderNameType string `json:"sender_name_type,omitempty"`
	// BusinessName is the business display name for this inbox.
	BusinessName string `json:"business_name,omitempty"`
	// BusinessID is the external business identifier (for example, WhatsApp/Meta).
	BusinessID string `json:"business_id,omitempty"`
	// BotName is the configured bot display name when present.
	BotName string `json:"bot_name,omitempty"`
	// BrandedEmailLayout holds the branded email layout identifier or object.
	BrandedEmailLayout json.RawMessage `json:"branded_email_layout,omitempty"`
	// CallbackWebhookURL is the callback URL for API/channel webhooks.
	CallbackWebhookURL string `json:"callback_webhook_url,omitempty"`
	// WebhookURL is the callback URL configured for API inboxes.
	WebhookURL string `json:"webhook_url,omitempty"`
	// InboxIdentifier is the public identifier used with the Client API.
	InboxIdentifier string `json:"inbox_identifier,omitempty"`
	// HMACTokens / identity validation fields.
	// HMACMandatory reports whether HMAC identity validation is enforced.
	HMACMandatory bool `json:"hmac_mandatory,omitempty"`
	// HMACToken is the secret key used to compute Client API identifier_hash values.
	HMACToken Secret `json:"hmac_token,omitzero"`
	// WebsiteToken is the public web widget token embedded in client-side scripts
	// for website inboxes (intentionally public, not a secret credential).
	WebsiteToken string `json:"website_token,omitempty"`
	// WebsiteURL is the website URL configured for web widget inboxes.
	WebsiteURL string `json:"website_url,omitempty"`
	// WebWidgetScript is the HTML snippet for embedding the website widget.
	WebWidgetScript string `json:"web_widget_script,omitempty"`
	// WelcomeTitle is the web widget welcome title.
	WelcomeTitle string `json:"welcome_title,omitempty"`
	// WelcomeTagline is the web widget welcome tagline.
	WelcomeTagline string `json:"welcome_tagline,omitempty"`
	// WidgetColor is the hex color configured for the web widget.
	WidgetColor string `json:"widget_color,omitempty"`
	// ReplyTime is the advertised reply time label for the web widget.
	ReplyTime string `json:"reply_time,omitempty"`
	// SelectedFeatureFlags lists enabled feature flags on the website inbox.
	SelectedFeatureFlags []string `json:"selected_feature_flags,omitempty"`
	// InstagramID is the linked Instagram account identifier.
	InstagramID string `json:"instagram_id,omitempty"`
	// LineChannelID is the linked LINE channel identifier.
	LineChannelID string `json:"line_channel_id,omitempty"`
	// Medium is the Twilio channel medium ("sms" or "whatsapp").
	Medium string `json:"medium,omitempty"`
	// MessagingServiceSID is the Twilio Messaging Service SID.
	MessagingServiceSID string `json:"messaging_service_sid,omitempty"`
	// PageID is the linked Facebook Page identifier.
	PageID string `json:"page_id,omitempty"`
	// ProfileID is the linked Twitter/X profile identifier.
	ProfileID string `json:"profile_id,omitempty"`
	// ProviderName is the external channel provider name.
	ProviderName string `json:"provider_name,omitempty"`
	// PortalID is the linked Help Center portal identifier.
	PortalID *int64 `json:"portal_id,omitempty"`
	// CSATConfig holds structured CSAT survey configuration.
	CSATConfig *CSATConfig `json:"csat_config,omitempty"`
	// AdditionalAttributes holds channel-specific configuration.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Inbox represents a Chatwoot channel inbox.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the inbox identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the inbox display name.
- `ChannelID` (`int64`) — tag ``json:"channel_id,omitempty"``: ChannelID is the underlying channel identifier.
- `ChannelType` (`string`) — tag ``json:"channel_type,omitempty"``: ChannelType is the channel class (for example, "Channel::Whatsapp", "Channel::Api").
- `AvatarURL` (`string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL is the inbox avatar URL.
- `GreetingEnabled` (`bool`) — tag ``json:"greeting_enabled,omitempty"``: GreetingEnabled reports whether a greeting message is active.
- `GreetingMessage` (`string`) — tag ``json:"greeting_message,omitempty"``: GreetingMessage is the automatic greeting text.
- `WorkingHoursEnabled` (`bool`) — tag ``json:"working_hours_enabled,omitempty"``: WorkingHoursEnabled reports whether working hours are configured.
- `WorkingHours` (`[]WorkingHour`) — tag ``json:"working_hours,omitempty"``: WorkingHours holds the structured working hours schedule entries.
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the inbox timezone (for example, "America/Sao_Paulo").
- `EnableEmailCollect` (`bool`) — tag ``json:"enable_email_collect,omitempty"``: EnableEmailCollect reports whether pre-chat email collection is enabled.
- `CSATSurveyEnabled` (`bool`) — tag ``json:"csat_survey_enabled,omitempty"``: CSATSurveyEnabled reports whether CSAT surveys are enabled.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the email address for email channel inboxes.
- `PhoneNumber` (`string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber is the phone number for WhatsApp/SMS/Twilio inboxes.
- `Provider` (`string`) — tag ``json:"provider,omitempty"``: Provider is the channel provider identifier (for example, "whatsapp_cloud").
- `EnableAutoAssignment` (`bool`) — tag ``json:"enable_auto_assignment,omitempty"``: EnableAutoAssignment reports whether automatic agent assignment is active.
- `AutoAssignmentConfig` (`json.RawMessage`) — tag ``json:"auto_assignment_config,omitempty"``: AutoAssignmentConfig holds raw auto-assignment settings.
- `AllowMessagesAfterResolved` (`bool`) — tag ``json:"allow_messages_after_resolved,omitempty"``: AllowMessagesAfterResolved reports whether contacts can reply after resolution.
- `LockToSingleConversation` (`bool`) — tag ``json:"lock_to_single_conversation,omitempty"``: LockToSingleConversation restricts contacts to a single open conversation.
- `OutOfOfficeMessage` (`string`) — tag ``json:"out_of_office_message,omitempty"``: OutOfOfficeMessage is the message sent outside working hours.
- `SenderNameType` (`string`) — tag ``json:"sender_name_type,omitempty"``: SenderNameType controls whether friendly or professional sender names are shown.
- `BusinessName` (`string`) — tag ``json:"business_name,omitempty"``: BusinessName is the business display name for this inbox.
- `BusinessID` (`string`) — tag ``json:"business_id,omitempty"``: BusinessID is the external business identifier (for example, WhatsApp/Meta).
- `BotName` (`string`) — tag ``json:"bot_name,omitempty"``: BotName is the configured bot display name when present.
- `BrandedEmailLayout` (`json.RawMessage`) — tag ``json:"branded_email_layout,omitempty"``: BrandedEmailLayout holds the branded email layout identifier or object.
- `CallbackWebhookURL` (`string`) — tag ``json:"callback_webhook_url,omitempty"``: CallbackWebhookURL is the callback URL for API/channel webhooks.
- `WebhookURL` (`string`) — tag ``json:"webhook_url,omitempty"``: WebhookURL is the callback URL configured for API inboxes.
- `InboxIdentifier` (`string`) — tag ``json:"inbox_identifier,omitempty"``: InboxIdentifier is the public identifier used with the Client API.
- `HMACMandatory` (`bool`) — tag ``json:"hmac_mandatory,omitempty"``: HMACTokens / identity validation fields.
- `HMACToken` (`Secret`) — tag ``json:"hmac_token,omitzero"``: HMACToken is the secret key used to compute Client API identifier_hash values.
- `WebsiteToken` (`string`) — tag ``json:"website_token,omitempty"``: WebsiteToken is the public web widget token embedded in client-side scripts
- `WebsiteURL` (`string`) — tag ``json:"website_url,omitempty"``: WebsiteURL is the website URL configured for web widget inboxes.
- `WebWidgetScript` (`string`) — tag ``json:"web_widget_script,omitempty"``: WebWidgetScript is the HTML snippet for embedding the website widget.
- `WelcomeTitle` (`string`) — tag ``json:"welcome_title,omitempty"``: WelcomeTitle is the web widget welcome title.
- `WelcomeTagline` (`string`) — tag ``json:"welcome_tagline,omitempty"``: WelcomeTagline is the web widget welcome tagline.
- `WidgetColor` (`string`) — tag ``json:"widget_color,omitempty"``: WidgetColor is the hex color configured for the web widget.
- `ReplyTime` (`string`) — tag ``json:"reply_time,omitempty"``: ReplyTime is the advertised reply time label for the web widget.
- `SelectedFeatureFlags` (`[]string`) — tag ``json:"selected_feature_flags,omitempty"``: SelectedFeatureFlags lists enabled feature flags on the website inbox.
- `InstagramID` (`string`) — tag ``json:"instagram_id,omitempty"``: InstagramID is the linked Instagram account identifier.
- `LineChannelID` (`string`) — tag ``json:"line_channel_id,omitempty"``: LineChannelID is the linked LINE channel identifier.
- `Medium` (`string`) — tag ``json:"medium,omitempty"``: Medium is the Twilio channel medium ("sms" or "whatsapp").
- `MessagingServiceSID` (`string`) — tag ``json:"messaging_service_sid,omitempty"``: MessagingServiceSID is the Twilio Messaging Service SID.
- `PageID` (`string`) — tag ``json:"page_id,omitempty"``: PageID is the linked Facebook Page identifier.
- `ProfileID` (`string`) — tag ``json:"profile_id,omitempty"``: ProfileID is the linked Twitter/X profile identifier.
- `ProviderName` (`string`) — tag ``json:"provider_name,omitempty"``: ProviderName is the external channel provider name.
- `PortalID` (`*int64`) — tag ``json:"portal_id,omitempty"``: PortalID is the linked Help Center portal identifier.
- `CSATConfig` (`*CSATConfig`) — tag ``json:"csat_config,omitempty"``: CSATConfig holds structured CSAT survey configuration.
- `AdditionalAttributes` (`map[string]any`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes holds channel-specific configuration.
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

#### `type InboxChannelConfig` (struct)

```go
type InboxChannelConfig struct {
	// Type selects the channel type ("web_widget", "api", "email", "line", "telegram", "whatsapp", "sms").
	Type string `json:"type,omitempty"`
	// WebsiteURL is the website URL for web_widget channels.
	WebsiteURL *string `json:"website_url,omitempty"`
	// WelcomeTitle is the widget welcome title for web_widget channels.
	WelcomeTitle *string `json:"welcome_title,omitempty"`
	// WelcomeTagline is the widget welcome tagline for web_widget channels.
	WelcomeTagline *string `json:"welcome_tagline,omitempty"`
	// WidgetColor is the hex color for web_widget channels.
	WidgetColor *string `json:"widget_color,omitempty"`
	// AllowedDomains lists allowed domains for web_widget channels.
	AllowedDomains *string `json:"allowed_domains,omitempty"`
	// ContinuityViaEmail enables email continuity for web_widget channels.
	ContinuityViaEmail *bool `json:"continuity_via_email,omitempty"`
	// PreChatFormEnabled enables the pre-chat form on web_widget channels.
	PreChatFormEnabled *bool `json:"pre_chat_form_enabled,omitempty"`
	// PreChatFormOptions holds free-form pre-chat form field configuration.
	PreChatFormOptions map[string]any `json:"pre_chat_form_options,omitempty"`
	// ReplyTime sets the advertised reply time for web_widget channels.
	ReplyTime *string `json:"reply_time,omitempty"`
	// SelectedFeatureFlags lists enabled widget feature flags.
	SelectedFeatureFlags []string `json:"selected_feature_flags,omitempty"`
	// HMACMandatory enforces HMAC identity validation on web_widget/api channels.
	HMACMandatory *bool `json:"hmac_mandatory,omitempty"`
	// WebhookURL is the callback webhook URL for api channels.
	WebhookURL *string `json:"webhook_url,omitempty"`
	// AdditionalAttributes holds extra channel-specific attributes.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// Email is the email address for email channels.
	Email *string `json:"email,omitempty"`
	// Provider selects the channel provider (for example, "whatsapp_cloud" or "microsoft").
	Provider *string `json:"provider,omitempty"`
	// IMAPEnabled enables IMAP polling on email channels.
	IMAPEnabled *bool `json:"imap_enabled,omitempty"`
	// IMAPAddress is the IMAP server hostname.
	IMAPAddress *string `json:"imap_address,omitempty"`
	// IMAPPort is the IMAP server port.
	IMAPPort *int `json:"imap_port,omitempty"`
	// IMAPLogin is the IMAP username.
	IMAPLogin *string `json:"imap_login,omitempty"`
	// IMAPPassword is the IMAP account password.
	IMAPPassword Secret `json:"imap_password,omitzero"`
	// IMAPEnableSSL enables SSL/TLS for IMAP connections.
	IMAPEnableSSL *bool `json:"imap_enable_ssl,omitempty"`
	// IMAPAuthentication specifies the IMAP authentication mechanism.
	IMAPAuthentication *string `json:"imap_authentication,omitempty"`
	// SMTPEnabled enables SMTP delivery on email channels.
	SMTPEnabled *bool `json:"smtp_enabled,omitempty"`
	// SMTPAddress is the SMTP server hostname.
	SMTPAddress *string `json:"smtp_address,omitempty"`
	// SMTPPort is the SMTP server port.
	SMTPPort *int `json:"smtp_port,omitempty"`
	// SMTPLogin is the SMTP username.
	SMTPLogin *string `json:"smtp_login,omitempty"`
	// SMTPPassword is the SMTP account password.
	SMTPPassword Secret `json:"smtp_password,omitzero"`
	// SMTPDomain is the SMTP HELO/EHLO domain.
	SMTPDomain *string `json:"smtp_domain,omitempty"`
	// SMTPEnableStartTLSAuto enables opportunistic STARTTLS on SMTP.
	SMTPEnableStartTLSAuto *bool `json:"smtp_enable_starttls_auto,omitempty"`
	// SMTPEnableSSLTLS enables implicit SSL/TLS on SMTP.
	SMTPEnableSSLTLS *bool `json:"smtp_enable_ssl_tls,omitempty"`
	// SMTPOpenSSLVerifyMode sets the OpenSSL certificate verification mode.
	SMTPOpenSSLVerifyMode *string `json:"smtp_openssl_verify_mode,omitempty"`
	// SMTPAuthentication specifies the SMTP authentication mechanism.
	SMTPAuthentication *string `json:"smtp_authentication,omitempty"`
	// VerifiedForSending indicates whether the email channel is verified for sending.
	VerifiedForSending *bool `json:"verified_for_sending,omitempty"`
	// LineChannelID is the LINE channel identifier.
	LineChannelID *string `json:"line_channel_id,omitempty"`
	// LineChannelSecret is the LINE channel secret.
	LineChannelSecret Secret `json:"line_channel_secret,omitzero"`
	// LineChannelToken is the LINE channel access token.
	LineChannelToken Secret `json:"line_channel_token,omitzero"`
	// BotToken is the Telegram bot API token.
	BotToken Secret `json:"bot_token,omitzero"`
	// PhoneNumber is the E.164 phone number for WhatsApp or SMS channels.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// ProviderConfig holds provider-specific credentials for WhatsApp or SMS channels.
	ProviderConfig *InboxProviderConfig `json:"provider_config,omitempty"`
}
```

InboxChannelConfig holds channel-specific creation or update parameters for
[InboxCreate] and [InboxUpdate] across Web Widget, API, Email, LINE,
Telegram, WhatsApp, and SMS channels. Passwords, secrets, and bot tokens use
[Secret] so they are redacted in logs and fmt output.

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitempty"``: Type selects the channel type ("web_widget", "api", "email", "line", "telegram", "whatsapp", "sms").
- `WebsiteURL` (`*string`) — tag ``json:"website_url,omitempty"``: WebsiteURL is the website URL for web_widget channels.
- `WelcomeTitle` (`*string`) — tag ``json:"welcome_title,omitempty"``: WelcomeTitle is the widget welcome title for web_widget channels.
- `WelcomeTagline` (`*string`) — tag ``json:"welcome_tagline,omitempty"``: WelcomeTagline is the widget welcome tagline for web_widget channels.
- `WidgetColor` (`*string`) — tag ``json:"widget_color,omitempty"``: WidgetColor is the hex color for web_widget channels.
- `AllowedDomains` (`*string`) — tag ``json:"allowed_domains,omitempty"``: AllowedDomains lists allowed domains for web_widget channels.
- `ContinuityViaEmail` (`*bool`) — tag ``json:"continuity_via_email,omitempty"``: ContinuityViaEmail enables email continuity for web_widget channels.
- `PreChatFormEnabled` (`*bool`) — tag ``json:"pre_chat_form_enabled,omitempty"``: PreChatFormEnabled enables the pre-chat form on web_widget channels.
- `PreChatFormOptions` (`map[string]any`) — tag ``json:"pre_chat_form_options,omitempty"``: PreChatFormOptions holds free-form pre-chat form field configuration.
- `ReplyTime` (`*string`) — tag ``json:"reply_time,omitempty"``: ReplyTime sets the advertised reply time for web_widget channels.
- `SelectedFeatureFlags` (`[]string`) — tag ``json:"selected_feature_flags,omitempty"``: SelectedFeatureFlags lists enabled widget feature flags.
- `HMACMandatory` (`*bool`) — tag ``json:"hmac_mandatory,omitempty"``: HMACMandatory enforces HMAC identity validation on web_widget/api channels.
- `WebhookURL` (`*string`) — tag ``json:"webhook_url,omitempty"``: WebhookURL is the callback webhook URL for api channels.
- `AdditionalAttributes` (`map[string]any`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes holds extra channel-specific attributes.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email is the email address for email channels.
- `Provider` (`*string`) — tag ``json:"provider,omitempty"``: Provider selects the channel provider (for example, "whatsapp_cloud" or "microsoft").
- `IMAPEnabled` (`*bool`) — tag ``json:"imap_enabled,omitempty"``: IMAPEnabled enables IMAP polling on email channels.
- `IMAPAddress` (`*string`) — tag ``json:"imap_address,omitempty"``: IMAPAddress is the IMAP server hostname.
- `IMAPPort` (`*int`) — tag ``json:"imap_port,omitempty"``: IMAPPort is the IMAP server port.
- `IMAPLogin` (`*string`) — tag ``json:"imap_login,omitempty"``: IMAPLogin is the IMAP username.
- `IMAPPassword` (`Secret`) — tag ``json:"imap_password,omitzero"``: IMAPPassword is the IMAP account password.
- `IMAPEnableSSL` (`*bool`) — tag ``json:"imap_enable_ssl,omitempty"``: IMAPEnableSSL enables SSL/TLS for IMAP connections.
- `IMAPAuthentication` (`*string`) — tag ``json:"imap_authentication,omitempty"``: IMAPAuthentication specifies the IMAP authentication mechanism.
- `SMTPEnabled` (`*bool`) — tag ``json:"smtp_enabled,omitempty"``: SMTPEnabled enables SMTP delivery on email channels.
- `SMTPAddress` (`*string`) — tag ``json:"smtp_address,omitempty"``: SMTPAddress is the SMTP server hostname.
- `SMTPPort` (`*int`) — tag ``json:"smtp_port,omitempty"``: SMTPPort is the SMTP server port.
- `SMTPLogin` (`*string`) — tag ``json:"smtp_login,omitempty"``: SMTPLogin is the SMTP username.
- `SMTPPassword` (`Secret`) — tag ``json:"smtp_password,omitzero"``: SMTPPassword is the SMTP account password.
- `SMTPDomain` (`*string`) — tag ``json:"smtp_domain,omitempty"``: SMTPDomain is the SMTP HELO/EHLO domain.
- `SMTPEnableStartTLSAuto` (`*bool`) — tag ``json:"smtp_enable_starttls_auto,omitempty"``: SMTPEnableStartTLSAuto enables opportunistic STARTTLS on SMTP.
- `SMTPEnableSSLTLS` (`*bool`) — tag ``json:"smtp_enable_ssl_tls,omitempty"``: SMTPEnableSSLTLS enables implicit SSL/TLS on SMTP.
- `SMTPOpenSSLVerifyMode` (`*string`) — tag ``json:"smtp_openssl_verify_mode,omitempty"``: SMTPOpenSSLVerifyMode sets the OpenSSL certificate verification mode.
- `SMTPAuthentication` (`*string`) — tag ``json:"smtp_authentication,omitempty"``: SMTPAuthentication specifies the SMTP authentication mechanism.
- `VerifiedForSending` (`*bool`) — tag ``json:"verified_for_sending,omitempty"``: VerifiedForSending indicates whether the email channel is verified for sending.
- `LineChannelID` (`*string`) — tag ``json:"line_channel_id,omitempty"``: LineChannelID is the LINE channel identifier.
- `LineChannelSecret` (`Secret`) — tag ``json:"line_channel_secret,omitzero"``: LineChannelSecret is the LINE channel secret.
- `LineChannelToken` (`Secret`) — tag ``json:"line_channel_token,omitzero"``: LineChannelToken is the LINE channel access token.
- `BotToken` (`Secret`) — tag ``json:"bot_token,omitzero"``: BotToken is the Telegram bot API token.
- `PhoneNumber` (`*string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber is the E.164 phone number for WhatsApp or SMS channels.
- `ProviderConfig` (`*InboxProviderConfig`) — tag ``json:"provider_config,omitempty"``: ProviderConfig holds provider-specific credentials for WhatsApp or SMS channels.

#### `type InboxCreate` (struct)

```go
type InboxCreate struct {
	// Name is the display name of the new inbox.
	Name string `json:"name"`
	// Avatar is an optional avatar URL or base64 payload.
	Avatar *string `json:"avatar,omitempty"`
	// GreetingEnabled enables the greeting message when true.
	GreetingEnabled *bool `json:"greeting_enabled,omitempty"`
	// GreetingMessage sets the greeting text.
	GreetingMessage *string `json:"greeting_message,omitempty"`
	// WorkingHoursEnabled toggles working hours enforcement on creation.
	WorkingHoursEnabled *bool `json:"working_hours_enabled,omitempty"`
	// EnableEmailCollect enables pre-chat email collection.
	EnableEmailCollect *bool `json:"enable_email_collect,omitempty"`
	// CSATSurveyEnabled enables CSAT surveys on conversation resolution.
	CSATSurveyEnabled *bool `json:"csat_survey_enabled,omitempty"`
	// CSATConfig configures custom CSAT survey rules.
	CSATConfig *CSATConfig `json:"csat_config,omitempty"`
	// EnableAutoAssignment enables automatic round-robin assignment.
	EnableAutoAssignment *bool `json:"enable_auto_assignment,omitempty"`
	// AllowMessagesAfterResolved allows contacts to reply after resolution.
	AllowMessagesAfterResolved *bool `json:"allow_messages_after_resolved,omitempty"`
	// LockToSingleConversation restricts contacts to a single open conversation.
	LockToSingleConversation *bool `json:"lock_to_single_conversation,omitempty"`
	// OutOfOfficeMessage sets the out-of-office reply text.
	OutOfOfficeMessage *string `json:"out_of_office_message,omitempty"`
	// BusinessName sets the business display name.
	BusinessName *string `json:"business_name,omitempty"`
	// SenderNameType sets "friendly" or "professional" sender display mode.
	SenderNameType *string `json:"sender_name_type,omitempty"`
	// PortalID links a Help Center portal to the inbox.
	PortalID *int64 `json:"portal_id,omitempty"`
	// Timezone sets the inbox timezone.
	Timezone *string `json:"timezone,omitempty"`
	// Channel holds typed channel-specific creation parameters.
	Channel *InboxChannelConfig `json:"channel,omitempty"`
}
```

InboxCreate holds parameters for [InboxesService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the display name of the new inbox.
- `Avatar` (`*string`) — tag ``json:"avatar,omitempty"``: Avatar is an optional avatar URL or base64 payload.
- `GreetingEnabled` (`*bool`) — tag ``json:"greeting_enabled,omitempty"``: GreetingEnabled enables the greeting message when true.
- `GreetingMessage` (`*string`) — tag ``json:"greeting_message,omitempty"``: GreetingMessage sets the greeting text.
- `WorkingHoursEnabled` (`*bool`) — tag ``json:"working_hours_enabled,omitempty"``: WorkingHoursEnabled toggles working hours enforcement on creation.
- `EnableEmailCollect` (`*bool`) — tag ``json:"enable_email_collect,omitempty"``: EnableEmailCollect enables pre-chat email collection.
- `CSATSurveyEnabled` (`*bool`) — tag ``json:"csat_survey_enabled,omitempty"``: CSATSurveyEnabled enables CSAT surveys on conversation resolution.
- `CSATConfig` (`*CSATConfig`) — tag ``json:"csat_config,omitempty"``: CSATConfig configures custom CSAT survey rules.
- `EnableAutoAssignment` (`*bool`) — tag ``json:"enable_auto_assignment,omitempty"``: EnableAutoAssignment enables automatic round-robin assignment.
- `AllowMessagesAfterResolved` (`*bool`) — tag ``json:"allow_messages_after_resolved,omitempty"``: AllowMessagesAfterResolved allows contacts to reply after resolution.
- `LockToSingleConversation` (`*bool`) — tag ``json:"lock_to_single_conversation,omitempty"``: LockToSingleConversation restricts contacts to a single open conversation.
- `OutOfOfficeMessage` (`*string`) — tag ``json:"out_of_office_message,omitempty"``: OutOfOfficeMessage sets the out-of-office reply text.
- `BusinessName` (`*string`) — tag ``json:"business_name,omitempty"``: BusinessName sets the business display name.
- `SenderNameType` (`*string`) — tag ``json:"sender_name_type,omitempty"``: SenderNameType sets "friendly" or "professional" sender display mode.
- `PortalID` (`*int64`) — tag ``json:"portal_id,omitempty"``: PortalID links a Help Center portal to the inbox.
- `Timezone` (`*string`) — tag ``json:"timezone,omitempty"``: Timezone sets the inbox timezone.
- `Channel` (`*InboxChannelConfig`) — tag ``json:"channel,omitempty"``: Channel holds typed channel-specific creation parameters.

#### `type InboxLabelMatrixResult` (struct)

```go
type InboxLabelMatrixResult struct {
	// Inboxes lists the inboxes forming the matrix rows.
	Inboxes []Inbox `json:"inboxes"`
	// Labels lists the labels forming the matrix columns.
	Labels []Label `json:"labels"`
	// Matrix holds conversation counts indexed by [inbox][label].
	Matrix [][]int `json:"matrix"`
}
```

InboxLabelMatrixResult holds the inbox-label matrix report returned by
[ReportsService.InboxLabelMatrix].

**Campos:**

- `Inboxes` (`[]Inbox`) — tag ``json:"inboxes"``: Inboxes lists the inboxes forming the matrix rows.
- `Labels` (`[]Label`) — tag ``json:"labels"``: Labels lists the labels forming the matrix columns.
- `Matrix` (`[][]int`) — tag ``json:"matrix"``: Matrix holds conversation counts indexed by [inbox][label].

#### `type InboxMembersRequest` (struct)

```go
type InboxMembersRequest struct {
	// InboxID is the target inbox identifier.
	InboxID int64 `json:"inbox_id"`
	// UserIDs lists the agent user identifiers to add, set, or remove.
	UserIDs []int64 `json:"user_ids"`
}
```

InboxMembersRequest configures add/update/remove operations on inbox members.

**Campos:**

- `InboxID` (`int64`) — tag ``json:"inbox_id"``: InboxID is the target inbox identifier.
- `UserIDs` (`[]int64`) — tag ``json:"user_ids"``: UserIDs lists the agent user identifiers to add, set, or remove.

#### `type InboxProviderConfig` (struct)

```go
type InboxProviderConfig struct {
	// APIKey is the WhatsApp Cloud or 360dialog API key.
	APIKey Secret `json:"api_key,omitzero"`
	// AppSecret is the Meta app secret used to verify webhook signatures.
	AppSecret Secret `json:"app_secret,omitzero"`
	// BusinessAccountID is the WhatsApp Business Account identifier.
	BusinessAccountID string `json:"business_account_id,omitempty"`
	// PhoneNumberID is the WhatsApp Cloud phone number identifier.
	PhoneNumberID string `json:"phone_number_id,omitempty"`
	// AccountID is the Bandwidth SMS account identifier.
	AccountID string `json:"account_id,omitempty"`
	// ApplicationID is the Bandwidth SMS application identifier.
	ApplicationID string `json:"application_id,omitempty"`
	// ClientID is the Bandwidth SMS OAuth client identifier.
	ClientID string `json:"client_id,omitempty"`
	// ClientSecret is the Bandwidth SMS OAuth client secret.
	ClientSecret Secret `json:"client_secret,omitzero"`
}
```

InboxProviderConfig holds provider-specific credentials and identifiers for
WhatsApp Cloud, 360dialog, or Bandwidth SMS channels. Sensitive credentials
use [Secret] so they are never leaked in logs or fmt output.

**Campos:**

- `APIKey` (`Secret`) — tag ``json:"api_key,omitzero"``: APIKey is the WhatsApp Cloud or 360dialog API key.
- `AppSecret` (`Secret`) — tag ``json:"app_secret,omitzero"``: AppSecret is the Meta app secret used to verify webhook signatures.
- `BusinessAccountID` (`string`) — tag ``json:"business_account_id,omitempty"``: BusinessAccountID is the WhatsApp Business Account identifier.
- `PhoneNumberID` (`string`) — tag ``json:"phone_number_id,omitempty"``: PhoneNumberID is the WhatsApp Cloud phone number identifier.
- `AccountID` (`string`) — tag ``json:"account_id,omitempty"``: AccountID is the Bandwidth SMS account identifier.
- `ApplicationID` (`string`) — tag ``json:"application_id,omitempty"``: ApplicationID is the Bandwidth SMS application identifier.
- `ClientID` (`string`) — tag ``json:"client_id,omitempty"``: ClientID is the Bandwidth SMS OAuth client identifier.
- `ClientSecret` (`Secret`) — tag ``json:"client_secret,omitzero"``: ClientSecret is the Bandwidth SMS OAuth client secret.

#### `type InboxUpdate` (struct)

```go
type InboxUpdate struct {
	// Name updates the inbox display name.
	Name *string `json:"name,omitempty"`
	// Avatar updates the inbox avatar payload or URL.
	Avatar *string `json:"avatar,omitempty"`
	// EnableAutoAssignment updates automatic assignment.
	EnableAutoAssignment *bool `json:"enable_auto_assignment,omitempty"`
	// EnableEmailCollect updates pre-chat email collection.
	EnableEmailCollect *bool `json:"enable_email_collect,omitempty"`
	// CSATSurveyEnabled toggles CSAT surveys on conversation resolution.
	CSATSurveyEnabled *bool `json:"csat_survey_enabled,omitempty"`
	// GreetingEnabled toggles the greeting message.
	GreetingEnabled *bool `json:"greeting_enabled,omitempty"`
	// GreetingMessage updates the greeting message text.
	GreetingMessage *string `json:"greeting_message,omitempty"`
	// WorkingHoursEnabled toggles working hours enforcement.
	WorkingHoursEnabled *bool `json:"working_hours_enabled,omitempty"`
	// Timezone updates the inbox timezone.
	Timezone *string `json:"timezone,omitempty"`
	// BrandedEmailLayout updates the branded email layout setting.
	BrandedEmailLayout *string `json:"branded_email_layout,omitempty"`
	// AllowMessagesAfterResolved updates post-resolution messaging.
	AllowMessagesAfterResolved *bool `json:"allow_messages_after_resolved,omitempty"`
	// LockToSingleConversation updates single-conversation locking.
	LockToSingleConversation *bool `json:"lock_to_single_conversation,omitempty"`
	// OutOfOfficeMessage updates the out-of-office message.
	OutOfOfficeMessage *string `json:"out_of_office_message,omitempty"`
	// BusinessName updates the business display name.
	BusinessName *string `json:"business_name,omitempty"`
	// SenderNameType updates the sender name display mode.
	SenderNameType *string `json:"sender_name_type,omitempty"`
	// PortalID updates the linked Help Center portal.
	PortalID *int64 `json:"portal_id,omitempty"`
	// CSATConfig updates CSAT survey configuration.
	CSATConfig *CSATConfig `json:"csat_config,omitempty"`
	// Channel updates typed channel-specific settings.
	Channel *InboxChannelConfig `json:"channel,omitempty"`
}
```

InboxUpdate holds partial update fields for [InboxesService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the inbox display name.
- `Avatar` (`*string`) — tag ``json:"avatar,omitempty"``: Avatar updates the inbox avatar payload or URL.
- `EnableAutoAssignment` (`*bool`) — tag ``json:"enable_auto_assignment,omitempty"``: EnableAutoAssignment updates automatic assignment.
- `EnableEmailCollect` (`*bool`) — tag ``json:"enable_email_collect,omitempty"``: EnableEmailCollect updates pre-chat email collection.
- `CSATSurveyEnabled` (`*bool`) — tag ``json:"csat_survey_enabled,omitempty"``: CSATSurveyEnabled toggles CSAT surveys on conversation resolution.
- `GreetingEnabled` (`*bool`) — tag ``json:"greeting_enabled,omitempty"``: GreetingEnabled toggles the greeting message.
- `GreetingMessage` (`*string`) — tag ``json:"greeting_message,omitempty"``: GreetingMessage updates the greeting message text.
- `WorkingHoursEnabled` (`*bool`) — tag ``json:"working_hours_enabled,omitempty"``: WorkingHoursEnabled toggles working hours enforcement.
- `Timezone` (`*string`) — tag ``json:"timezone,omitempty"``: Timezone updates the inbox timezone.
- `BrandedEmailLayout` (`*string`) — tag ``json:"branded_email_layout,omitempty"``: BrandedEmailLayout updates the branded email layout setting.
- `AllowMessagesAfterResolved` (`*bool`) — tag ``json:"allow_messages_after_resolved,omitempty"``: AllowMessagesAfterResolved updates post-resolution messaging.
- `LockToSingleConversation` (`*bool`) — tag ``json:"lock_to_single_conversation,omitempty"``: LockToSingleConversation updates single-conversation locking.
- `OutOfOfficeMessage` (`*string`) — tag ``json:"out_of_office_message,omitempty"``: OutOfOfficeMessage updates the out-of-office message.
- `BusinessName` (`*string`) — tag ``json:"business_name,omitempty"``: BusinessName updates the business display name.
- `SenderNameType` (`*string`) — tag ``json:"sender_name_type,omitempty"``: SenderNameType updates the sender name display mode.
- `PortalID` (`*int64`) — tag ``json:"portal_id,omitempty"``: PortalID updates the linked Help Center portal.
- `CSATConfig` (`*CSATConfig`) — tag ``json:"csat_config,omitempty"``: CSATConfig updates CSAT survey configuration.
- `Channel` (`*InboxChannelConfig`) — tag ``json:"channel,omitempty"``: Channel updates typed channel-specific settings.

#### `type InboxesService` (struct)

```go
type InboxesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

InboxesService handles Application API inbox endpoints
(/api/v1/accounts/{account_id}/inboxes and inbox_members).

**Métodos:**

```go
func (s *InboxesService) AddMembers(ctx context.Context, accountID int64, in InboxMembersRequest) ([]Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in InboxMembersRequest`
- **Retornos:** `[]Agent`, `*Response`, `error`

AddMembers adds agents to an inbox
(POST /api/v1/accounts/{account_id}/inbox_members).
This write operation is never retried automatically on failure.

```go
func (s *InboxesService) Create(ctx context.Context, accountID int64, in InboxCreate) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in InboxCreate`
- **Retornos:** `Inbox`, `*Response`, `error`

Create creates a new inbox in accountID (POST /api/v1/accounts/{account_id}/inboxes).
This write operation is never retried automatically on failure.

```go
func (s *InboxesService) Get(ctx context.Context, accountID, inboxID int64) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `inboxID int64`
- **Retornos:** `Inbox`, `*Response`, `error`

Get retrieves details of inboxID (GET /api/v1/accounts/{account_id}/inboxes/{id}).

```go
func (s *InboxesService) GetAgentBot(ctx context.Context, accountID, inboxID int64) (*AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `inboxID int64`
- **Retornos:** `*AgentBot`, `*Response`, `error`

GetAgentBot returns the agent bot linked to inboxID, if any
(GET /api/v1/accounts/{account_id}/inboxes/{id}/agent_bot).

```go
func (s *InboxesService) GetBrandedEmailLayout(ctx context.Context, accountID int64) (BrandedEmailLayout, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `BrandedEmailLayout`, `*Response`, `error`

GetBrandedEmailLayout retrieves the account's branded email layout
(GET /api/v1/accounts/{account_id}/branded_email_layout).

```go
func (s *InboxesService) List(ctx context.Context, accountID int64) ([]Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]Inbox`, `*Response`, `error`

List returns all inboxes in accountID (GET /api/v1/accounts/{account_id}/inboxes).

```go
func (s *InboxesService) ListMembers(ctx context.Context, accountID, inboxID int64) ([]Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `inboxID int64`
- **Retornos:** `[]Agent`, `*Response`, `error`

ListMembers lists agents assigned to inboxID
(GET /api/v1/accounts/{account_id}/inbox_members/{inbox_id}).

```go
func (s *InboxesService) ListMessageTemplates(ctx context.Context, accountID, inboxID int64, nameFilter string) (MessageTemplatesResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `inboxID int64`, `nameFilter string`
- **Retornos:** `MessageTemplatesResult`, `*Response`, `error`

ListMessageTemplates lists WhatsApp message templates and sync metadata
configured on inboxID
(GET /api/v1/accounts/{account_id}/inboxes/{id}/message_templates).

```go
func (s *InboxesService) RemoveMembers(ctx context.Context, accountID int64, in InboxMembersRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in InboxMembersRequest`
- **Retornos:** `*Response`, `error`

RemoveMembers removes agents from an inbox
(DELETE /api/v1/accounts/{account_id}/inbox_members).
WARNING: This destructive operation revokes inbox access for the listed
agents and is never retried automatically on failure.

```go
func (s *InboxesService) SetAgentBot(ctx context.Context, accountID, inboxID int64, agentBotID *int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `inboxID int64`, `agentBotID *int64`
- **Retornos:** `*Response`, `error`

SetAgentBot attaches agentBotID to inboxID, or detaches the current bot when
agentBotID is nil (POST /api/v1/accounts/{account_id}/inboxes/{id}/set_agent_bot).
This write operation is never retried automatically on failure.

```go
func (s *InboxesService) Update(ctx context.Context, accountID, inboxID int64, in InboxUpdate) (Inbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `inboxID int64`, `in InboxUpdate`
- **Retornos:** `Inbox`, `*Response`, `error`

Update modifies inboxID (PATCH /api/v1/accounts/{account_id}/inboxes/{id}).
This write operation is never retried automatically on failure.

```go
func (s *InboxesService) UpdateBrandedEmailLayout(ctx context.Context, accountID int64, in map[string]any) (BrandedEmailLayout, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in map[string]any`
- **Retornos:** `BrandedEmailLayout`, `*Response`, `error`

UpdateBrandedEmailLayout updates the account's branded email layout
(PATCH /api/v1/accounts/{account_id}/branded_email_layout).
This write operation is never retried automatically on failure.

```go
func (s *InboxesService) UpdateMembers(ctx context.Context, accountID int64, in InboxMembersRequest) ([]Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in InboxMembersRequest`
- **Retornos:** `[]Agent`, `*Response`, `error`

UpdateMembers replaces the agents assigned to an inbox
(PATCH /api/v1/accounts/{account_id}/inbox_members).
This write operation is never retried automatically on failure.

#### `type IntegrationApp` (struct)

```go
type IntegrationApp struct {
	// ID is the integration app slug (for example, "slack", "dialogflow").
	ID string `json:"id"`
	// Name is the human-readable integration name.
	Name string `json:"name"`
	// Description summarizes the integration.
	Description string `json:"description,omitempty"`
	// HookType indicates whether the hook is account-scoped or inbox-scoped.
	HookType string `json:"hook_type,omitempty"`
	// Enabled reports whether the integration is enabled for the account.
	Enabled bool `json:"enabled"`
	// AllowMultipleHooks reports whether multiple hooks can be configured for this app.
	AllowMultipleHooks bool `json:"allow_multiple_hooks,omitempty"`
	// Hooks lists configured hooks for this integration.
	Hooks []IntegrationHook `json:"hooks,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

IntegrationApp represents an available Chatwoot integration application.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the integration app slug (for example, "slack", "dialogflow").
- `Name` (`string`) — tag ``json:"name"``: Name is the human-readable integration name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description summarizes the integration.
- `HookType` (`string`) — tag ``json:"hook_type,omitempty"``: HookType indicates whether the hook is account-scoped or inbox-scoped.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled reports whether the integration is enabled for the account.
- `AllowMultipleHooks` (`bool`) — tag ``json:"allow_multiple_hooks,omitempty"``: AllowMultipleHooks reports whether multiple hooks can be configured for this app.
- `Hooks` (`[]IntegrationHook`) — tag ``json:"hooks,omitempty"``: Hooks lists configured hooks for this integration.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (i IntegrationApp) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [IntegrationApp] fields merged with unknown fields preserved in Extra.

```go
func (i *IntegrationApp) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [IntegrationApp] fields and preserves unknown JSON keys in Extra.

#### `type IntegrationHook` (struct)

```go
type IntegrationHook struct {
	// ID is the hook identifier.
	ID int64 `json:"id"`
	// AppID is the parent integration app slug.
	AppID string `json:"app_id,omitempty"`
	// InboxID is the inbox ID for inbox-scoped hooks.
	InboxID *int64 `json:"inbox_id,omitempty"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Status reports whether the hook is enabled or disabled.
	Status any `json:"status,omitempty"`
	// HookType is "account" or "inbox".
	HookType string `json:"hook_type,omitempty"`
	// Settings holds raw integration-specific settings.
	Settings json.RawMessage `json:"settings,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

IntegrationHook represents a configured integration hook instance.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the hook identifier.
- `AppID` (`string`) — tag ``json:"app_id,omitempty"``: AppID is the parent integration app slug.
- `InboxID` (`*int64`) — tag ``json:"inbox_id,omitempty"``: InboxID is the inbox ID for inbox-scoped hooks.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Status` (`any`) — tag ``json:"status,omitempty"``: Status reports whether the hook is enabled or disabled.
- `HookType` (`string`) — tag ``json:"hook_type,omitempty"``: HookType is "account" or "inbox".
- `Settings` (`json.RawMessage`) — tag ``json:"settings,omitempty"``: Settings holds raw integration-specific settings.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (i IntegrationHook) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [IntegrationHook] fields merged with unknown fields preserved in Extra.

```go
func (i *IntegrationHook) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [IntegrationHook] fields and preserves unknown JSON keys in Extra.

#### `type IntegrationHookCreate` (struct)

```go
type IntegrationHookCreate struct {
	// AppID is the integration app identifier (for example, "dialogflow").
	AppID string `json:"app_id"`
	// InboxID is required for inbox-scoped integration apps.
	InboxID *int64 `json:"inbox_id,omitempty"`
	// Status optionally enables or disables the hook on creation.
	Status *bool `json:"status,omitempty"`
	// Settings holds integration-specific configuration fields.
	Settings map[string]any `json:"settings"`
}
```

IntegrationHookCreate holds input fields for [IntegrationsService.CreateHook].

**Campos:**

- `AppID` (`string`) — tag ``json:"app_id"``: AppID is the integration app identifier (for example, "dialogflow").
- `InboxID` (`*int64`) — tag ``json:"inbox_id,omitempty"``: InboxID is required for inbox-scoped integration apps.
- `Status` (`*bool`) — tag ``json:"status,omitempty"``: Status optionally enables or disables the hook on creation.
- `Settings` (`map[string]any`) — tag ``json:"settings"``: Settings holds integration-specific configuration fields.

#### `type IntegrationHookUpdate` (struct)

```go
type IntegrationHookUpdate struct {
	// Status optionally enables or disables the hook.
	Status *bool `json:"status,omitempty"`
	// Settings updates integration-specific configuration fields.
	Settings map[string]any `json:"settings"`
}
```

IntegrationHookUpdate holds partial update fields for [IntegrationsService.UpdateHook].

**Campos:**

- `Status` (`*bool`) — tag ``json:"status,omitempty"``: Status optionally enables or disables the hook.
- `Settings` (`map[string]any`) — tag ``json:"settings"``: Settings updates integration-specific configuration fields.

#### `type IntegrationsService` (struct)

```go
type IntegrationsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

IntegrationsService handles Application API integration app and hook
endpoints (/api/v1/accounts/{account_id}/integrations/...).

**Métodos:**

```go
func (s *IntegrationsService) CreateHook(ctx context.Context, accountID int64, in IntegrationHookCreate) (IntegrationHook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in IntegrationHookCreate`
- **Retornos:** `IntegrationHook`, `*Response`, `error`

CreateHook creates a new integration hook
(POST /api/v1/accounts/{account_id}/integrations/hooks).
This write operation is never retried automatically on failure.

```go
func (s *IntegrationsService) DeleteHook(ctx context.Context, accountID, hookID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `hookID int64`
- **Retornos:** `*Response`, `error`

DeleteHook removes hookID
(DELETE /api/v1/accounts/{account_id}/integrations/hooks/{hook_id}).
WARNING: This destructive operation deletes the integration hook and is never
retried automatically on failure.

```go
func (s *IntegrationsService) ListApps(ctx context.Context, accountID int64) ([]IntegrationApp, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]IntegrationApp`, `*Response`, `error`

ListApps lists all available integration apps and their hooks
(GET /api/v1/accounts/{account_id}/integrations/apps).

```go
func (s *IntegrationsService) UpdateHook(ctx context.Context, accountID, hookID int64, in IntegrationHookUpdate) (IntegrationHook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `hookID int64`, `in IntegrationHookUpdate`
- **Retornos:** `IntegrationHook`, `*Response`, `error`

UpdateHook modifies hookID
(PATCH /api/v1/accounts/{account_id}/integrations/hooks/{hook_id}).
This write operation is never retried automatically on failure.

#### `type Label` (struct)

```go
type Label struct {
	// ID is the label identifier.
	ID int64 `json:"id"`
	// Title is the label name (slug-style identifier).
	Title string `json:"title"`
	// Description explains when to apply the label.
	Description string `json:"description,omitempty"`
	// Color is the hex color code (for example, "#1f93ff").
	Color string `json:"color,omitempty"`
	// ShowOnSidebar reports whether the label appears in the dashboard sidebar.
	ShowOnSidebar bool `json:"show_on_sidebar,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Label represents a Chatwoot account label.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the label identifier.
- `Title` (`string`) — tag ``json:"title"``: Title is the label name (slug-style identifier).
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description explains when to apply the label.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the hex color code (for example, "#1f93ff").
- `ShowOnSidebar` (`bool`) — tag ``json:"show_on_sidebar,omitempty"``: ShowOnSidebar reports whether the label appears in the dashboard sidebar.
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

#### `type LabelCreate` (struct)

```go
type LabelCreate struct {
	// Title is the label name.
	Title string `json:"title"`
	// Description is an optional label description.
	Description *string `json:"description,omitempty"`
	// Color is the hex color code.
	Color *string `json:"color,omitempty"`
	// ShowOnSidebar controls sidebar visibility.
	ShowOnSidebar *bool `json:"show_on_sidebar,omitempty"`
}
```

LabelCreate holds input fields for [LabelsService.Create].

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the label name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is an optional label description.
- `Color` (`*string`) — tag ``json:"color,omitempty"``: Color is the hex color code.
- `ShowOnSidebar` (`*bool`) — tag ``json:"show_on_sidebar,omitempty"``: ShowOnSidebar controls sidebar visibility.

#### `type LabelUpdate` (struct)

```go
type LabelUpdate struct {
	// Title updates the label name.
	Title *string `json:"title,omitempty"`
	// Description updates the label description.
	Description *string `json:"description,omitempty"`
	// Color updates the hex color code.
	Color *string `json:"color,omitempty"`
	// ShowOnSidebar updates sidebar visibility.
	ShowOnSidebar *bool `json:"show_on_sidebar,omitempty"`
}
```

LabelUpdate holds partial update fields for [LabelsService.Update].

**Campos:**

- `Title` (`*string`) — tag ``json:"title,omitempty"``: Title updates the label name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the label description.
- `Color` (`*string`) — tag ``json:"color,omitempty"``: Color updates the hex color code.
- `ShowOnSidebar` (`*bool`) — tag ``json:"show_on_sidebar,omitempty"``: ShowOnSidebar updates sidebar visibility.

#### `type LabelsService` (struct)

```go
type LabelsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

LabelsService handles Application API label endpoints
(/api/v1/accounts/{account_id}/labels).

**Métodos:**

```go
func (s *LabelsService) Create(ctx context.Context, accountID int64, in LabelCreate) (Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in LabelCreate`
- **Retornos:** `Label`, `*Response`, `error`

Create creates a new label in accountID (POST /api/v1/accounts/{account_id}/labels).
This write operation is never retried automatically on failure.

```go
func (s *LabelsService) Delete(ctx context.Context, accountID, labelID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `labelID int64`
- **Retornos:** `*Response`, `error`

Delete permanently removes labelID (DELETE /api/v1/accounts/{account_id}/labels/{id}).
WARNING: This destructive operation deletes the label and is never retried
automatically on failure.

```go
func (s *LabelsService) Get(ctx context.Context, accountID, labelID int64) (Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `labelID int64`
- **Retornos:** `Label`, `*Response`, `error`

Get retrieves labelID (GET /api/v1/accounts/{account_id}/labels/{id}).

```go
func (s *LabelsService) List(ctx context.Context, accountID int64) ([]Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]Label`, `*Response`, `error`

List lists all labels in accountID (GET /api/v1/accounts/{account_id}/labels).

```go
func (s *LabelsService) Update(ctx context.Context, accountID, labelID int64, in LabelUpdate) (Label, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `labelID int64`, `in LabelUpdate`
- **Retornos:** `Label`, `*Response`, `error`

Update modifies labelID (PATCH /api/v1/accounts/{account_id}/labels/{id}).
This write operation is never retried automatically on failure.

#### `type Message` (struct)

```go
type Message struct {
	// ID is the message identifier.
	ID int64 `json:"id"`
	// Content is the textual body of the message.
	Content string `json:"content,omitempty"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// InboxID is the owning inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// ConversationID is the owning conversation identifier.
	ConversationID int64 `json:"conversation_id,omitempty"`
	// MessageType is the direction/type (tolerates both integer and string encodings).
	MessageType MessageType `json:"message_type,omitempty"`
	// ContentType is the message rendering type (for example, "text", "input_select").
	ContentType string `json:"content_type,omitempty"`
	// ContentAttributes holds structured message attributes such as reply links.
	ContentAttributes *MessageContentAttributes `json:"content_attributes,omitempty"`
	// Private reports whether this message is an internal note invisible to contacts.
	Private bool `json:"private,omitempty"`
	// Status is the delivery status (for example, "sent", "delivered", "read", "failed").
	Status string `json:"status,omitempty"`
	// SourceID is the channel-specific external message identifier.
	SourceID string `json:"source_id,omitempty"`
	// EchoID is the client correlation identifier echoed back in real-time events.
	EchoID string `json:"echo_id,omitempty"`
	// ProcessedMessageContent holds the processed/rendered message content.
	ProcessedMessageContent string `json:"processed_message_content,omitempty"`
	// SenderType identifies the sender class (for example, "User", "Contact", "AgentBot").
	SenderType string `json:"sender_type,omitempty"`
	// SenderID is the numeric identifier of the sender when present.
	SenderID *int64 `json:"sender_id,omitempty"`
	// AdditionalAttributes holds additional message metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// Conversation holds raw conversation summary when embedded on message responses.
	Conversation json.RawMessage `json:"conversation,omitempty"`
	// ExternalSourceIDs holds raw external provider message identifiers.
	ExternalSourceIDs json.RawMessage `json:"external_source_ids,omitempty"`
	// Sentiment holds raw message sentiment analysis metadata.
	Sentiment json.RawMessage `json:"sentiment,omitempty"`
	// Attachment holds a single attachment object when returned by certain endpoints.
	Attachment json.RawMessage `json:"attachment,omitempty"`
	// Sender holds raw polymorphic sender metadata (contact, agent, or bot).
	// Use [Message.DecodeSenderContact], [Message.DecodeSenderAgent], or
	// [Message.DecodeSenderBot] to decode the concrete sender variant.
	Sender json.RawMessage `json:"sender,omitempty"`
	// Attachments lists media attachments associated with this message.
	Attachments []MessageAttachment `json:"attachments,omitempty"`
	// CreatedAt is when the message was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the message was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Message represents a single Chatwoot message.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the message identifier.
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the textual body of the message.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `InboxID` (`int64`) — tag ``json:"inbox_id,omitempty"``: InboxID is the owning inbox identifier.
- `ConversationID` (`int64`) — tag ``json:"conversation_id,omitempty"``: ConversationID is the owning conversation identifier.
- `MessageType` (`MessageType`) — tag ``json:"message_type,omitempty"``: MessageType is the direction/type (tolerates both integer and string encodings).
- `ContentType` (`string`) — tag ``json:"content_type,omitempty"``: ContentType is the message rendering type (for example, "text", "input_select").
- `ContentAttributes` (`*MessageContentAttributes`) — tag ``json:"content_attributes,omitempty"``: ContentAttributes holds structured message attributes such as reply links.
- `Private` (`bool`) — tag ``json:"private,omitempty"``: Private reports whether this message is an internal note invisible to contacts.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the delivery status (for example, "sent", "delivered", "read", "failed").
- `SourceID` (`string`) — tag ``json:"source_id,omitempty"``: SourceID is the channel-specific external message identifier.
- `EchoID` (`string`) — tag ``json:"echo_id,omitempty"``: EchoID is the client correlation identifier echoed back in real-time events.
- `ProcessedMessageContent` (`string`) — tag ``json:"processed_message_content,omitempty"``: ProcessedMessageContent holds the processed/rendered message content.
- `SenderType` (`string`) — tag ``json:"sender_type,omitempty"``: SenderType identifies the sender class (for example, "User", "Contact", "AgentBot").
- `SenderID` (`*int64`) — tag ``json:"sender_id,omitempty"``: SenderID is the numeric identifier of the sender when present.
- `AdditionalAttributes` (`map[string]any`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes holds additional message metadata.
- `Conversation` (`json.RawMessage`) — tag ``json:"conversation,omitempty"``: Conversation holds raw conversation summary when embedded on message responses.
- `ExternalSourceIDs` (`json.RawMessage`) — tag ``json:"external_source_ids,omitempty"``: ExternalSourceIDs holds raw external provider message identifiers.
- `Sentiment` (`json.RawMessage`) — tag ``json:"sentiment,omitempty"``: Sentiment holds raw message sentiment analysis metadata.
- `Attachment` (`json.RawMessage`) — tag ``json:"attachment,omitempty"``: Attachment holds a single attachment object when returned by certain endpoints.
- `Sender` (`json.RawMessage`) — tag ``json:"sender,omitempty"``: Sender holds raw polymorphic sender metadata (contact, agent, or bot).
- `Attachments` (`[]MessageAttachment`) — tag ``json:"attachments,omitempty"``: Attachments lists media attachments associated with this message.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the message was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the message was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (m Message) DecodeSenderAgent() (Agent, error)
```

- **Retornos:** `Agent`, `error`

DecodeSenderAgent decodes the polymorphic [Message.Sender] payload as an
[Agent].

```go
func (m Message) DecodeSenderBot() (AgentBot, error)
```

- **Retornos:** `AgentBot`, `error`

DecodeSenderBot decodes the polymorphic [Message.Sender] payload as an
[AgentBot].

```go
func (m Message) DecodeSenderContact() (Contact, error)
```

- **Retornos:** `Contact`, `error`

DecodeSenderContact decodes the polymorphic [Message.Sender] payload as a
[Contact].

```go
func (m Message) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Message] fields merged with unknown fields preserved in Extra.

```go
func (m *Message) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Message] fields and preserves unknown JSON keys in Extra.

#### `type MessageAttachment` (struct)

```go
type MessageAttachment struct {
	// ID is the attachment identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// MessageID is the owning message identifier.
	MessageID int64 `json:"message_id,omitempty"`
	// FileType is the media category (for example, "image", "file", "audio").
	FileType string `json:"file_type,omitempty"`
	// DataURL is the downloadable URL for the attachment.
	DataURL string `json:"data_url,omitempty"`
	// ThumbURL is an optional thumbnail URL.
	ThumbURL string `json:"thumb_url,omitempty"`
	// Extension is the file extension when provided.
	Extension string `json:"extension,omitempty"`
	// FallbackTitle is the fallback title for link/location attachments.
	FallbackTitle string `json:"fallback_title,omitempty"`
	// FileSize is the file size in bytes.
	FileSize int64 `json:"file_size,omitempty"`
	// Width is the image/video width in pixels when applicable.
	Width *int `json:"width,omitempty"`
	// Height is the image/video height in pixels when applicable.
	Height *int `json:"height,omitempty"`
	// CoordinatesLat is the latitude for location attachments.
	CoordinatesLat *float64 `json:"coordinates_lat,omitempty"`
	// CoordinatesLong is the longitude for location attachments.
	CoordinatesLong *float64 `json:"coordinates_long,omitempty"`
	// TranscribedText holds audio transcription text when available.
	TranscribedText string `json:"transcribed_text,omitempty"`
	// Meta holds raw attachment metadata.
	Meta json.RawMessage `json:"meta,omitempty"`
}
```

MessageAttachment represents a media attachment returned on a [Message].

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the attachment identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `MessageID` (`int64`) — tag ``json:"message_id,omitempty"``: MessageID is the owning message identifier.
- `FileType` (`string`) — tag ``json:"file_type,omitempty"``: FileType is the media category (for example, "image", "file", "audio").
- `DataURL` (`string`) — tag ``json:"data_url,omitempty"``: DataURL is the downloadable URL for the attachment.
- `ThumbURL` (`string`) — tag ``json:"thumb_url,omitempty"``: ThumbURL is an optional thumbnail URL.
- `Extension` (`string`) — tag ``json:"extension,omitempty"``: Extension is the file extension when provided.
- `FallbackTitle` (`string`) — tag ``json:"fallback_title,omitempty"``: FallbackTitle is the fallback title for link/location attachments.
- `FileSize` (`int64`) — tag ``json:"file_size,omitempty"``: FileSize is the file size in bytes.
- `Width` (`*int`) — tag ``json:"width,omitempty"``: Width is the image/video width in pixels when applicable.
- `Height` (`*int`) — tag ``json:"height,omitempty"``: Height is the image/video height in pixels when applicable.
- `CoordinatesLat` (`*float64`) — tag ``json:"coordinates_lat,omitempty"``: CoordinatesLat is the latitude for location attachments.
- `CoordinatesLong` (`*float64`) — tag ``json:"coordinates_long,omitempty"``: CoordinatesLong is the longitude for location attachments.
- `TranscribedText` (`string`) — tag ``json:"transcribed_text,omitempty"``: TranscribedText holds audio transcription text when available.
- `Meta` (`json.RawMessage`) — tag ``json:"meta,omitempty"``: Meta holds raw attachment metadata.

#### `type MessageContentAttributes` (struct)

```go
type MessageContentAttributes struct {
	// InReplyTo is the replied-to message identifier when present.
	InReplyTo *string `json:"in_reply_to,omitempty"`
	// InReplyToExternalID is the external provider message ID being replied to.
	InReplyToExternalID *string `json:"in_reply_to_external_id,omitempty"`
	// Deleted reports whether the message was soft-deleted.
	Deleted bool `json:"deleted,omitempty"`
}
```

MessageContentAttributes holds structured attributes on a [Message] such as
reply correlation.

**Campos:**

- `InReplyTo` (`*string`) — tag ``json:"in_reply_to,omitempty"``: InReplyTo is the replied-to message identifier when present.
- `InReplyToExternalID` (`*string`) — tag ``json:"in_reply_to_external_id,omitempty"``: InReplyToExternalID is the external provider message ID being replied to.
- `Deleted` (`bool`) — tag ``json:"deleted,omitempty"``: Deleted reports whether the message was soft-deleted.

#### `type MessageCreate` (struct)

```go
type MessageCreate struct {
	// Content is the message text.
	Content string `json:"content"`
	// MessageType is typically [MessageTypeOutgoing] or [MessageTypeIncoming].
	MessageType MessageType `json:"message_type,omitempty"`
	// Private marks the message as an internal note when true.
	Private bool `json:"private,omitempty"`
	// ContentType specifies the message content type (for example, "text").
	ContentType string `json:"content_type,omitempty"`
	// ContentMode optionally selects the rendering mode for the message content.
	ContentMode *string `json:"content_mode,omitempty"`
	// ContentAttributes holds interactive or template attributes.
	ContentAttributes map[string]any `json:"content_attributes,omitempty"`
	// TemplateParams holds WhatsApp/channel template parameters.
	TemplateParams *TemplateParams `json:"template_params,omitempty"`
	// SenderType optionally specifies the sender type (for example, "User" or "AgentBot").
	SenderType string `json:"sender_type,omitempty"`
	// SenderID optionally overrides the sender user ID when permitted.
	SenderID *int64 `json:"sender_id,omitempty"`
	// CampaignID optionally links the message to a campaign.
	CampaignID *int64 `json:"campaign_id,omitempty"`
	// SourceID optionally sets an external channel source identifier.
	SourceID string `json:"source_id,omitempty"`
	// EchoID is an optional client correlation ID.
	EchoID string `json:"echo_id,omitempty"`
}
```

MessageCreate holds JSON parameters for [MessagesService.Create].

**Campos:**

- `Content` (`string`) — tag ``json:"content"``: Content is the message text.
- `MessageType` (`MessageType`) — tag ``json:"message_type,omitempty"``: MessageType is typically [MessageTypeOutgoing] or [MessageTypeIncoming].
- `Private` (`bool`) — tag ``json:"private,omitempty"``: Private marks the message as an internal note when true.
- `ContentType` (`string`) — tag ``json:"content_type,omitempty"``: ContentType specifies the message content type (for example, "text").
- `ContentMode` (`*string`) — tag ``json:"content_mode,omitempty"``: ContentMode optionally selects the rendering mode for the message content.
- `ContentAttributes` (`map[string]any`) — tag ``json:"content_attributes,omitempty"``: ContentAttributes holds interactive or template attributes.
- `TemplateParams` (`*TemplateParams`) — tag ``json:"template_params,omitempty"``: TemplateParams holds WhatsApp/channel template parameters.
- `SenderType` (`string`) — tag ``json:"sender_type,omitempty"``: SenderType optionally specifies the sender type (for example, "User" or "AgentBot").
- `SenderID` (`*int64`) — tag ``json:"sender_id,omitempty"``: SenderID optionally overrides the sender user ID when permitted.
- `CampaignID` (`*int64`) — tag ``json:"campaign_id,omitempty"``: CampaignID optionally links the message to a campaign.
- `SourceID` (`string`) — tag ``json:"source_id,omitempty"``: SourceID optionally sets an external channel source identifier.
- `EchoID` (`string`) — tag ``json:"echo_id,omitempty"``: EchoID is an optional client correlation ID.

#### `type MessageListOptions` (struct)

```go
type MessageListOptions struct {
	// Before returns messages older than this message ID.
	Before int64
	// After returns messages newer than this message ID.
	After int64
}
```

MessageListOptions configures cursor pagination for [MessagesService.List].

**Campos:**

- `Before` (`int64`): Before returns messages older than this message ID.
- `After` (`int64`): After returns messages newer than this message ID.

#### `type MessageListResult` (struct)

```go
type MessageListResult struct {
	// Meta holds conversation, contact, and assignee metadata returned alongside messages.
	Meta *ConversationMeta `json:"meta,omitempty"`
	// Payload contains the returned messages.
	Payload []Message `json:"payload"`
}
```

MessageListResult holds the messages and metadata returned by [MessagesService.List].

**Campos:**

- `Meta` (`*ConversationMeta`) — tag ``json:"meta,omitempty"``: Meta holds conversation, contact, and assignee metadata returned alongside messages.
- `Payload` (`[]Message`) — tag ``json:"payload"``: Payload contains the returned messages.

#### `type MessageTemplatesMeta` (struct)

```go
type MessageTemplatesMeta struct {
	// LastSyncAttemptAt is when template synchronization was last attempted.
	LastSyncAttemptAt Timestamp `json:"last_sync_attempt_at,omitzero"`
}
```

MessageTemplatesMeta holds synchronization metadata returned by
[InboxesService.ListMessageTemplates].

**Campos:**

- `LastSyncAttemptAt` (`Timestamp`) — tag ``json:"last_sync_attempt_at,omitzero"``: LastSyncAttemptAt is when template synchronization was last attempted.

#### `type MessageTemplatesResult` (struct)

```go
type MessageTemplatesResult struct {
	// Meta holds template synchronization metadata.
	Meta MessageTemplatesMeta `json:"meta"`
	// Payload contains the raw WhatsApp/Twilio template objects.
	Payload []json.RawMessage `json:"payload"`
}
```

MessageTemplatesResult holds the templates and sync metadata returned by
[InboxesService.ListMessageTemplates].

**Campos:**

- `Meta` (`MessageTemplatesMeta`) — tag ``json:"meta"``: Meta holds template synchronization metadata.
- `Payload` (`[]json.RawMessage`) — tag ``json:"payload"``: Payload contains the raw WhatsApp/Twilio template objects.

#### `type MessageType` (named)

```go
type MessageType string
```

MessageType identifies the direction or category of a Chatwoot message.
It tolerantly unmarshals both textual values ("incoming", "outgoing",
"activity", "template") and numeric enum values (0, 1, 2, 3) used by
different Chatwoot endpoints and webhook payloads.

**Métodos:**

```go
func (m *MessageType) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a Chatwoot message_type encoded as either a JSON string
or a JSON integer (0=incoming, 1=outgoing, 2=activity, 3=template). Unknown
string or numeric values are preserved as strings without error.

#### `type MessageUpdate` (struct)

```go
type MessageUpdate struct {
	// Status updates the message delivery status (for example, "failed" or "delivered").
	Status string `json:"status,omitempty"`
	// ExternalError records an optional delivery failure reason.
	ExternalError string `json:"external_error,omitempty"`
}
```

MessageUpdate holds parameters for [MessagesService.Update].

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status updates the message delivery status (for example, "failed" or "delivered").
- `ExternalError` (`string`) — tag ``json:"external_error,omitempty"``: ExternalError records an optional delivery failure reason.

#### `type MessagesService` (struct)

```go
type MessagesService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

MessagesService handles Application API message endpoints
(/api/v1/accounts/{account_id}/conversations/{conversation_id}/messages).

**Métodos:**

```go
func (s *MessagesService) Create(ctx context.Context, accountID, conversationID int64, in MessageCreate) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `in MessageCreate`
- **Retornos:** `Message`, `*Response`, `error`

Create sends a new JSON message in conversationID
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages).
WARNING: When Private is false, this operation sends a message to external
contacts. It is never retried automatically on failure.

```go
func (s *MessagesService) CreateWithAttachments(ctx context.Context, accountID, conversationID int64, in MessageCreate, attachments []Attachment) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `in MessageCreate`, `attachments []Attachment`
- **Retornos:** `Message`, `*Response`, `error`

CreateWithAttachments streams a message with one or more file attachments
using multipart/form-data
(POST /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages).
WARNING: When Private is false, this operation sends a message and files to
external contacts. It is never retried automatically on failure.

```go
func (s *MessagesService) Delete(ctx context.Context, accountID, conversationID, messageID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `messageID int64`
- **Retornos:** `*Response`, `error`

Delete removes messageID from conversationID
(DELETE /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages/{message_id}).
WARNING: This destructive operation deletes message content and is never
retried automatically on failure.

```go
func (s *MessagesService) List(ctx context.Context, accountID, conversationID int64, opts MessageListOptions) (MessageListResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `opts MessageListOptions`
- **Retornos:** `MessageListResult`, `*Response`, `error`

List retrieves messages in conversationID using optional before/after cursors
(GET /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages).

```go
func (s *MessagesService) Update(ctx context.Context, accountID, conversationID, messageID int64, in MessageUpdate) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `conversationID int64`, `messageID int64`, `in MessageUpdate`
- **Retornos:** `Message`, `*Response`, `error`

Update updates a message's status
(PATCH /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages/{message_id}).
This write operation is never retried automatically on failure.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client], [PlatformClient], or [PublicClient].

**Construtores:**

```go
func WithAPIKey(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithAPIKey configures authentication using the legacy "api_access_token"
header for self-hosted Chatwoot versions prior to v4.19.0.

```go
func WithAllowInsecureHTTP() Option
```

- **Retornos:** `Option`

WithAllowInsecureHTTP allows plain HTTP base URLs for non-loopback hosts
(for example, internal Docker or private network Chatwoot instances). Loopback
hosts (localhost, 127.0.0.0/8, ::1) always allow HTTP without this option.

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

WithBaseURL sets the Chatwoot instance base URL (for example,
"https://chat.example.com" or [CloudBaseURL]). HTTPS is required unless the
host is a loopback address or [WithAllowInsecureHTTP] is explicitly enabled.
Userinfo, query strings, and fragments are rejected.

```go
func WithBearerToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithBearerToken configures authentication using "Authorization: Bearer <token>".
Supported by Chatwoot v4.19.0 and later.

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient sets the [*http.Client] used as the base for API requests.
Constructors copy the struct so the caller's [*http.Client] is never mutated.
The copy keeps Transport and Jar, but its Timeout and CheckRedirect are
replaced: use [WithTimeout] to change the time limit.

```go
func WithHeader(name, value string) Option
```

- **Parâmetros:** `name string`, `value string`
- **Retornos:** `Option`

WithHeader adds a default header sent on every outgoing request. It rejects
invalid header names or values as well as Authorization, api_access_token,
Host, and Content-Length.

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
read-only requests.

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

WithUserAgent overrides the default User-Agent header ("chatwoot-go/<Version>").

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
	// Page is the 1-based page number of this result.
	Page int `json:"page"`
	// TotalCount is the total number of matching items reported by the server,
	// when available.
	TotalCount int `json:"total_count,omitempty"`
	// HasMore reports whether another page may exist after this one.
	HasMore bool `json:"has_more"`
}
```

Page holds a single page of items returned by a page-numbered list endpoint.

**Campos:**

- `Items` (`[]T`) — tag ``json:"items"``: Items contains the resources returned in this page.
- `Page` (`int`) — tag ``json:"page"``: Page is the 1-based page number of this result.
- `TotalCount` (`int`) — tag ``json:"total_count,omitempty"``: TotalCount is the total number of matching items reported by the server,
- `HasMore` (`bool`) — tag ``json:"has_more"``: HasMore reports whether another page may exist after this one.

#### `type PageOptions` (struct)

```go
type PageOptions struct {
	// Page is the 1-based page number to request. Values <= 0 request page 1.
	Page int
}
```

PageOptions configures 1-based page pagination for list endpoints.

**Campos:**

- `Page` (`int`): Page is the 1-based page number to request. Values <= 0 request page 1.

#### `type PlatformAccount` (struct)

```go
type PlatformAccount struct {
	// ID is the account identifier.
	ID int64 `json:"id"`
	// Name is the account name.
	Name string `json:"name"`
	// Locale is the account default locale.
	Locale string `json:"locale,omitempty"`
	// Domain is the optional custom domain.
	Domain string `json:"domain,omitempty"`
	// SupportEmail is the account support email address.
	SupportEmail string `json:"support_email,omitempty"`
	// Status is the account status ("active" or "suspended").
	Status string `json:"status,omitempty"`
	// Limits holds optional account resource limits.
	Limits map[string]any `json:"limits,omitempty"`
	// CustomAttributes holds custom metadata attached to the account.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PlatformAccount represents a Chatwoot account managed via the Platform API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the account identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the account name.
- `Locale` (`string`) — tag ``json:"locale,omitempty"``: Locale is the account default locale.
- `Domain` (`string`) — tag ``json:"domain,omitempty"``: Domain is the optional custom domain.
- `SupportEmail` (`string`) — tag ``json:"support_email,omitempty"``: SupportEmail is the account support email address.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the account status ("active" or "suspended").
- `Limits` (`map[string]any`) — tag ``json:"limits,omitempty"``: Limits holds optional account resource limits.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes holds custom metadata attached to the account.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PlatformAccount) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [PlatformAccount] fields merged with unknown fields preserved in Extra.

```go
func (p *PlatformAccount) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [PlatformAccount] fields and preserves unknown JSON keys in Extra.

#### `type PlatformAccountCreate` (struct)

```go
type PlatformAccountCreate struct {
	// Name is the account name.
	Name string `json:"name"`
	// Locale sets the account default locale.
	Locale *string `json:"locale,omitempty"`
	// Domain sets the optional domain.
	Domain *string `json:"domain,omitempty"`
	// SupportEmail sets the support email address.
	SupportEmail *string `json:"support_email,omitempty"`
	// Status sets the initial status.
	Status *string `json:"status,omitempty"`
	// Limits configures resource limits.
	Limits map[string]any `json:"limits,omitempty"`
	// CustomAttributes attaches custom metadata.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

PlatformAccountCreate holds input fields for [PlatformAccountsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the account name.
- `Locale` (`*string`) — tag ``json:"locale,omitempty"``: Locale sets the account default locale.
- `Domain` (`*string`) — tag ``json:"domain,omitempty"``: Domain sets the optional domain.
- `SupportEmail` (`*string`) — tag ``json:"support_email,omitempty"``: SupportEmail sets the support email address.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status sets the initial status.
- `Limits` (`map[string]any`) — tag ``json:"limits,omitempty"``: Limits configures resource limits.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes attaches custom metadata.

#### `type PlatformAccountUpdate` (struct)

```go
type PlatformAccountUpdate struct {
	// Name updates the account name.
	Name *string `json:"name,omitempty"`
	// Locale updates the default locale.
	Locale *string `json:"locale,omitempty"`
	// Domain updates the domain.
	Domain *string `json:"domain,omitempty"`
	// SupportEmail updates the support email.
	SupportEmail *string `json:"support_email,omitempty"`
	// Status updates the account status.
	Status *string `json:"status,omitempty"`
	// Limits updates resource limits.
	Limits map[string]any `json:"limits,omitempty"`
	// CustomAttributes updates custom metadata.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

PlatformAccountUpdate holds partial update fields for [PlatformAccountsService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the account name.
- `Locale` (`*string`) — tag ``json:"locale,omitempty"``: Locale updates the default locale.
- `Domain` (`*string`) — tag ``json:"domain,omitempty"``: Domain updates the domain.
- `SupportEmail` (`*string`) — tag ``json:"support_email,omitempty"``: SupportEmail updates the support email.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status updates the account status.
- `Limits` (`map[string]any`) — tag ``json:"limits,omitempty"``: Limits updates resource limits.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes updates custom metadata.

#### `type PlatformAccountUser` (struct)

```go
type PlatformAccountUser struct {
	// AccountID is the account identifier.
	AccountID int64 `json:"account_id"`
	// UserID is the user identifier.
	UserID int64 `json:"user_id"`
	// Role is "agent" or "administrator".
	Role AgentRole `json:"role"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PlatformAccountUser represents a user's membership and role in an account.

**Campos:**

- `AccountID` (`int64`) — tag ``json:"account_id"``: AccountID is the account identifier.
- `UserID` (`int64`) — tag ``json:"user_id"``: UserID is the user identifier.
- `Role` (`AgentRole`) — tag ``json:"role"``: Role is "agent" or "administrator".
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PlatformAccountUser) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [PlatformAccountUser] fields merged with unknown fields preserved in Extra.

```go
func (p *PlatformAccountUser) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [PlatformAccountUser] fields and preserves unknown JSON keys in Extra.

#### `type PlatformAccountUserCreate` (struct)

```go
type PlatformAccountUserCreate struct {
	// UserID is the user identifier to attach to the account.
	UserID int64 `json:"user_id"`
	// Role is "agent" or "administrator".
	Role AgentRole `json:"role"`
}
```

PlatformAccountUserCreate links a user to an account with a role.

**Campos:**

- `UserID` (`int64`) — tag ``json:"user_id"``: UserID is the user identifier to attach to the account.
- `Role` (`AgentRole`) — tag ``json:"role"``: Role is "agent" or "administrator".

#### `type PlatformAccountUsersService` (struct)

```go
type PlatformAccountUsersService struct {
	// transport executes Platform App authenticated HTTP requests.
	transport *transport
}
```

PlatformAccountUsersService handles Platform API account-user membership
endpoints (/platform/api/v1/accounts/{account_id}/account_users).

**Métodos:**

```go
func (s *PlatformAccountUsersService) Create(ctx context.Context, accountID int64, in PlatformAccountUserCreate) (PlatformAccountUser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in PlatformAccountUserCreate`
- **Retornos:** `PlatformAccountUser`, `*Response`, `error`

Create attaches a user to accountID
(POST /platform/api/v1/accounts/{account_id}/account_users).
This write operation is never retried automatically on failure.

```go
func (s *PlatformAccountUsersService) Delete(ctx context.Context, accountID, userID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `userID int64`
- **Retornos:** `*Response`, `error`

Delete removes userID from accountID
(DELETE /platform/api/v1/accounts/{account_id}/account_users).
WARNING: This destructive operation revokes account membership and is never
retried automatically on failure.

```go
func (s *PlatformAccountUsersService) List(ctx context.Context, accountID int64) ([]PlatformAccountUser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]PlatformAccountUser`, `*Response`, `error`

List lists all account-user memberships for accountID
(GET /platform/api/v1/accounts/{account_id}/account_users).

#### `type PlatformAccountsService` (struct)

```go
type PlatformAccountsService struct {
	// transport executes Platform App authenticated HTTP requests.
	transport *transport
}
```

PlatformAccountsService handles Platform API account provisioning endpoints
(/platform/api/v1/accounts).

**Métodos:**

```go
func (s *PlatformAccountsService) Create(ctx context.Context, in PlatformAccountCreate) (PlatformAccount, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PlatformAccountCreate`
- **Retornos:** `PlatformAccount`, `*Response`, `error`

Create provisions a new account (POST /platform/api/v1/accounts).
This write operation is never retried automatically on failure.

```go
func (s *PlatformAccountsService) Delete(ctx context.Context, accountID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `*Response`, `error`

Delete permanently removes accountID (DELETE /platform/api/v1/accounts/{account_id}).
WARNING: This destructive operation deletes the entire account and its data.
It is never retried automatically on failure.

```go
func (s *PlatformAccountsService) Get(ctx context.Context, accountID int64) (PlatformAccount, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `PlatformAccount`, `*Response`, `error`

Get retrieves accountID (GET /platform/api/v1/accounts/{account_id}).

```go
func (s *PlatformAccountsService) Update(ctx context.Context, accountID int64, in PlatformAccountUpdate) (PlatformAccount, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in PlatformAccountUpdate`
- **Retornos:** `PlatformAccount`, `*Response`, `error`

Update modifies accountID (PATCH /platform/api/v1/accounts/{account_id}).
This write operation is never retried automatically on failure.

#### `type PlatformAgentBotsService` (struct)

```go
type PlatformAgentBotsService struct {
	// transport executes Platform App authenticated HTTP requests.
	transport *transport
}
```

PlatformAgentBotsService handles Platform API global agent bot endpoints
(/platform/api/v1/agent_bots).

**Métodos:**

```go
func (s *PlatformAgentBotsService) Create(ctx context.Context, in AgentBotCreate) (AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AgentBotCreate`
- **Retornos:** `AgentBot`, `*Response`, `error`

Create creates a new Platform-level agent bot (POST /platform/api/v1/agent_bots).
This write operation is never retried automatically on failure.

```go
func (s *PlatformAgentBotsService) Delete(ctx context.Context, botID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `botID int64`
- **Retornos:** `*Response`, `error`

Delete removes botID (DELETE /platform/api/v1/agent_bots/{id}).
WARNING: This destructive operation deletes the agent bot and is never
retried automatically on failure.

```go
func (s *PlatformAgentBotsService) Get(ctx context.Context, botID int64) (AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `botID int64`
- **Retornos:** `AgentBot`, `*Response`, `error`

Get retrieves botID (GET /platform/api/v1/agent_bots/{id}).

```go
func (s *PlatformAgentBotsService) List(ctx context.Context) ([]AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]AgentBot`, `*Response`, `error`

List lists all agent bots accessible to the Platform App
(GET /platform/api/v1/agent_bots).

```go
func (s *PlatformAgentBotsService) Update(ctx context.Context, botID int64, in AgentBotUpdate) (AgentBot, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `botID int64`, `in AgentBotUpdate`
- **Retornos:** `AgentBot`, `*Response`, `error`

Update modifies botID (PATCH /platform/api/v1/agent_bots/{id}).
This write operation is never retried automatically on failure.

#### `type PlatformClient` (struct)

```go
type PlatformClient struct {
	// Accounts provides Platform API account management operations.
	Accounts *PlatformAccountsService
	// AccountUsers provides Platform API account-user association operations.
	AccountUsers *PlatformAccountUsersService
	// Users provides Platform API user management, SSO link, and token operations.
	Users *PlatformUsersService
	// AgentBots provides Platform API global agent bot operations.
	AgentBots *PlatformAgentBotsService

	// transport executes authenticated Platform API HTTP requests.
	transport *transport
}
```

PlatformClient is a safe-for-concurrent-use HTTP client for the Chatwoot
Platform API (/platform/api/v1), authenticated exclusively with a Super Admin
Platform App token.

**Campos:**

- `Accounts` (`*PlatformAccountsService`): Accounts provides Platform API account management operations.
- `AccountUsers` (`*PlatformAccountUsersService`): AccountUsers provides Platform API account-user association operations.
- `Users` (`*PlatformUsersService`): Users provides Platform API user management, SSO link, and token operations.
- `AgentBots` (`*PlatformAgentBotsService`): AgentBots provides Platform API global agent bot operations.

**Construtores:**

```go
func NewPlatformClient(opts ...Option) (*PlatformClient, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*PlatformClient`, `error`

NewPlatformClient constructs a new Platform API [*PlatformClient]. Both
[WithBaseURL] and an authentication option ([WithBearerToken], [WithAPIKey],
or [WithAuth]) are required.

```go
func NewPlatformClientFromEnv(opts ...Option) (*PlatformClient, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*PlatformClient`, `error`

NewPlatformClientFromEnv constructs a Platform API [*PlatformClient] from
CHATWOOT_BASE_URL, CHATWOOT_PLATFORM_TOKEN, CHATWOOT_AUTH_HEADER,
CHATWOOT_TIMEOUT, and CHATWOOT_ALLOW_INSECURE_HTTP. Explicit options in opts
take precedence over environment variables.

#### `type PlatformUser` (struct)

```go
type PlatformUser struct {
	// ID is the user identifier.
	ID int64 `json:"id"`
	// AccessToken is the user's Application API token when returned by the server.
	AccessToken Secret `json:"access_token,omitzero"`
	// AccountID is the primary account identifier, if present.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the user's full name.
	Name string `json:"name"`
	// DisplayName is the user's public display name.
	DisplayName string `json:"display_name,omitempty"`
	// AvailableName is the user's public available display name.
	AvailableName string `json:"available_name,omitempty"`
	// AvatarURL is the user's avatar image URL.
	AvatarURL string `json:"avatar_url,omitempty"`
	// Email is the user's email address.
	Email string `json:"email"`
	// UID is the unique user identifier (typically the email address).
	UID string `json:"uid,omitempty"`
	// Provider is the authentication provider (for example, "email").
	Provider string `json:"provider,omitempty"`
	// Role is the user's role in the primary account.
	Role AgentRole `json:"role,omitempty"`
	// MessageSignature is the user's outgoing message signature.
	MessageSignature string `json:"message_signature,omitempty"`
	// PubSubToken is the user's Action Cable pubsub token (protected as Secret).
	PubSubToken Secret `json:"pubsub_token,omitzero"`
	// UISettings holds raw UI preference settings.
	UISettings json.RawMessage `json:"ui_settings,omitempty"`
	// Confirmed reports whether the user's email is confirmed.
	Confirmed bool `json:"confirmed,omitempty"`
	// HMACIdentifier is the user HMAC identifier (protected as Secret).
	HMACIdentifier Secret `json:"hmac_identifier,omitzero"`
	// InviterID is the identifier of the inviting user when present.
	InviterID *int64 `json:"inviter_id,omitempty"`
	// Type is the Chatwoot user type (for example, "User" or "SuperAdmin").
	Type string `json:"type,omitempty"`
	// CustomAttributes holds custom user attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// Accounts holds account memberships returned by the server.
	Accounts []ProfileAccount `json:"accounts,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PlatformUser represents a Chatwoot user managed via the Platform API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the user identifier.
- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken is the user's Application API token when returned by the server.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the primary account identifier, if present.
- `Name` (`string`) — tag ``json:"name"``: Name is the user's full name.
- `DisplayName` (`string`) — tag ``json:"display_name,omitempty"``: DisplayName is the user's public display name.
- `AvailableName` (`string`) — tag ``json:"available_name,omitempty"``: AvailableName is the user's public available display name.
- `AvatarURL` (`string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL is the user's avatar image URL.
- `Email` (`string`) — tag ``json:"email"``: Email is the user's email address.
- `UID` (`string`) — tag ``json:"uid,omitempty"``: UID is the unique user identifier (typically the email address).
- `Provider` (`string`) — tag ``json:"provider,omitempty"``: Provider is the authentication provider (for example, "email").
- `Role` (`AgentRole`) — tag ``json:"role,omitempty"``: Role is the user's role in the primary account.
- `MessageSignature` (`string`) — tag ``json:"message_signature,omitempty"``: MessageSignature is the user's outgoing message signature.
- `PubSubToken` (`Secret`) — tag ``json:"pubsub_token,omitzero"``: PubSubToken is the user's Action Cable pubsub token (protected as Secret).
- `UISettings` (`json.RawMessage`) — tag ``json:"ui_settings,omitempty"``: UISettings holds raw UI preference settings.
- `Confirmed` (`bool`) — tag ``json:"confirmed,omitempty"``: Confirmed reports whether the user's email is confirmed.
- `HMACIdentifier` (`Secret`) — tag ``json:"hmac_identifier,omitzero"``: HMACIdentifier is the user HMAC identifier (protected as Secret).
- `InviterID` (`*int64`) — tag ``json:"inviter_id,omitempty"``: InviterID is the identifier of the inviting user when present.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the Chatwoot user type (for example, "User" or "SuperAdmin").
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes holds custom user attributes.
- `Accounts` (`[]ProfileAccount`) — tag ``json:"accounts,omitempty"``: Accounts holds account memberships returned by the server.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PlatformUser) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [PlatformUser] fields merged with unknown fields preserved in Extra.

```go
func (p *PlatformUser) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [PlatformUser] fields and preserves unknown JSON keys in Extra.

#### `type PlatformUserCreate` (struct)

```go
type PlatformUserCreate struct {
	// Name is the user's full name.
	Name string `json:"name"`
	// DisplayName is the optional public display name.
	DisplayName *string `json:"display_name,omitempty"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Password is the user's password (wrapped in Secret so it never leaks in logs).
	Password Secret `json:"password"`
	// CustomAttributes attaches custom metadata to the user.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

PlatformUserCreate holds input fields for [PlatformUsersService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the user's full name.
- `DisplayName` (`*string`) — tag ``json:"display_name,omitempty"``: DisplayName is the optional public display name.
- `Email` (`string`) — tag ``json:"email"``: Email is the user's email address.
- `Password` (`Secret`) — tag ``json:"password"``: Password is the user's password (wrapped in Secret so it never leaks in logs).
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes attaches custom metadata to the user.

#### `type PlatformUserLogin` (struct)

```go
type PlatformUserLogin struct {
	// URL is the time-limited SSO sign-in link (treated as Secret because it
	// carries a single-use login token).
	URL Secret `json:"url"`
}
```

PlatformUserLogin holds the SSO login URL returned by [PlatformUsersService.LoginURL].

**Campos:**

- `URL` (`Secret`) — tag ``json:"url"``: URL is the time-limited SSO sign-in link (treated as Secret because it

#### `type PlatformUserToken` (struct)

```go
type PlatformUserToken struct {
	// AccessToken is the generated or retrieved user API token.
	AccessToken Secret `json:"access_token"`
	// Expiry is the optional token expiration timestamp.
	Expiry Timestamp `json:"expiry,omitzero"`
	// User holds the user details returned alongside the token.
	User *PlatformUserTokenUser `json:"user,omitempty"`
}
```

PlatformUserToken holds the user access token returned by [PlatformUsersService.CreateToken].

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token"``: AccessToken is the generated or retrieved user API token.
- `Expiry` (`Timestamp`) — tag ``json:"expiry,omitzero"``: Expiry is the optional token expiration timestamp.
- `User` (`*PlatformUserTokenUser`) — tag ``json:"user,omitempty"``: User holds the user details returned alongside the token.

#### `type PlatformUserTokenUser` (struct)

```go
type PlatformUserTokenUser struct {
	// ID is the user identifier.
	ID int64 `json:"id"`
	// Name is the user's full name.
	Name string `json:"name,omitempty"`
	// DisplayName is the user's public display name.
	DisplayName string `json:"display_name,omitempty"`
	// Email is the user's email address.
	Email string `json:"email,omitempty"`
	// PubSubToken is the user's Action Cable pubsub token (protected as Secret).
	PubSubToken Secret `json:"pubsub_token,omitzero"`
}
```

PlatformUserTokenUser represents the user summary returned inside [PlatformUserToken].

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the user identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the user's full name.
- `DisplayName` (`string`) — tag ``json:"display_name,omitempty"``: DisplayName is the user's public display name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the user's email address.
- `PubSubToken` (`Secret`) — tag ``json:"pubsub_token,omitzero"``: PubSubToken is the user's Action Cable pubsub token (protected as Secret).

#### `type PlatformUserUpdate` (struct)

```go
type PlatformUserUpdate struct {
	// Name updates the user's full name.
	Name *string `json:"name,omitempty"`
	// DisplayName updates the public display name.
	DisplayName *string `json:"display_name,omitempty"`
	// Email updates the email address.
	Email *string `json:"email,omitempty"`
	// Password updates the user's password when non-nil.
	Password *Secret `json:"password,omitempty"`
	// CustomAttributes updates custom user metadata.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

PlatformUserUpdate holds partial update fields for [PlatformUsersService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the user's full name.
- `DisplayName` (`*string`) — tag ``json:"display_name,omitempty"``: DisplayName updates the public display name.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email updates the email address.
- `Password` (`*Secret`) — tag ``json:"password,omitempty"``: Password updates the user's password when non-nil.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes updates custom user metadata.

#### `type PlatformUsersService` (struct)

```go
type PlatformUsersService struct {
	// transport executes Platform App authenticated HTTP requests.
	transport *transport
}
```

PlatformUsersService handles Platform API user provisioning endpoints
(/platform/api/v1/users).

**Métodos:**

```go
func (s *PlatformUsersService) Create(ctx context.Context, in PlatformUserCreate) (PlatformUser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PlatformUserCreate`
- **Retornos:** `PlatformUser`, `*Response`, `error`

Create creates a new user (POST /platform/api/v1/users).
This write operation is never retried automatically on failure.

```go
func (s *PlatformUsersService) CreateToken(ctx context.Context, userID int64) (PlatformUserToken, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID int64`
- **Retornos:** `PlatformUserToken`, `*Response`, `error`

CreateToken retrieves or rotates the Application API access token for userID
(POST /platform/api/v1/users/{id}/token).
This write operation is never retried automatically on failure.

```go
func (s *PlatformUsersService) Delete(ctx context.Context, userID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID int64`
- **Retornos:** `*Response`, `error`

Delete permanently removes userID (DELETE /platform/api/v1/users/{id}).
WARNING: This destructive operation deletes the user record and is never
retried automatically on failure.

```go
func (s *PlatformUsersService) Get(ctx context.Context, userID int64) (PlatformUser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID int64`
- **Retornos:** `PlatformUser`, `*Response`, `error`

Get retrieves userID (GET /platform/api/v1/users/{id}).

```go
func (s *PlatformUsersService) LoginURL(ctx context.Context, userID int64) (PlatformUserLogin, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID int64`
- **Retornos:** `PlatformUserLogin`, `*Response`, `error`

LoginURL generates an SSO login link for userID
(GET /platform/api/v1/users/{id}/login).

```go
func (s *PlatformUsersService) Update(ctx context.Context, userID int64, in PlatformUserUpdate) (PlatformUser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID int64`, `in PlatformUserUpdate`
- **Retornos:** `PlatformUser`, `*Response`, `error`

Update modifies userID (PATCH /platform/api/v1/users/{id}).
This write operation is never retried automatically on failure.

#### `type Portal` (struct)

```go
type Portal struct {
	// ID is the portal identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the portal display name.
	Name string `json:"name"`
	// Slug is the URL slug used in portal paths.
	Slug string `json:"slug"`
	// Archived reports whether the portal is archived.
	Archived bool `json:"archived,omitempty"`
	// Color is the primary portal hex color.
	Color string `json:"color,omitempty"`
	// CustomDomain is the optional custom domain for the portal.
	CustomDomain string `json:"custom_domain,omitempty"`
	// HeaderText is the portal header text.
	HeaderText string `json:"header_text,omitempty"`
	// HomepageLink is the link back to the main website.
	HomepageLink string `json:"homepage_link,omitempty"`
	// PageTitle is the HTML page title.
	PageTitle string `json:"page_title,omitempty"`
	// Logo holds portal logo metadata when present.
	Logo *PortalLogo `json:"logo,omitempty"`
	// Inbox holds the linked inbox metadata when present.
	Inbox *Inbox `json:"inbox,omitempty"`
	// Meta holds portal counters and default locale metadata.
	Meta *PortalMeta `json:"meta,omitempty"`
	// Config holds portal locale configuration metadata.
	Config *PortalConfig `json:"config,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Portal represents a Chatwoot Help Center portal.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the portal identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the portal display name.
- `Slug` (`string`) — tag ``json:"slug"``: Slug is the URL slug used in portal paths.
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``: Archived reports whether the portal is archived.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is the primary portal hex color.
- `CustomDomain` (`string`) — tag ``json:"custom_domain,omitempty"``: CustomDomain is the optional custom domain for the portal.
- `HeaderText` (`string`) — tag ``json:"header_text,omitempty"``: HeaderText is the portal header text.
- `HomepageLink` (`string`) — tag ``json:"homepage_link,omitempty"``: HomepageLink is the link back to the main website.
- `PageTitle` (`string`) — tag ``json:"page_title,omitempty"``: PageTitle is the HTML page title.
- `Logo` (`*PortalLogo`) — tag ``json:"logo,omitempty"``: Logo holds portal logo metadata when present.
- `Inbox` (`*Inbox`) — tag ``json:"inbox,omitempty"``: Inbox holds the linked inbox metadata when present.
- `Meta` (`*PortalMeta`) — tag ``json:"meta,omitempty"``: Meta holds portal counters and default locale metadata.
- `Config` (`*PortalConfig`) — tag ``json:"config,omitempty"``: Config holds portal locale configuration metadata.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p Portal) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Portal] fields merged with unknown fields preserved in Extra.

```go
func (p *Portal) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Portal] fields and preserves unknown JSON keys in Extra.

#### `type PortalConfig` (struct)

```go
type PortalConfig struct {
	// AllowedLocales lists enabled locales and their article/category counts.
	AllowedLocales []PortalLocale `json:"allowed_locales,omitempty"`
}
```

PortalConfig holds locale configuration on a [Portal].

**Campos:**

- `AllowedLocales` (`[]PortalLocale`) — tag ``json:"allowed_locales,omitempty"``: AllowedLocales lists enabled locales and their article/category counts.

#### `type PortalCreate` (struct)

```go
type PortalCreate struct {
	// Name is the portal display name.
	Name string `json:"name"`
	// Slug is the URL slug for the portal.
	Slug string `json:"slug"`
	// Color is the optional hex color.
	Color *string `json:"color,omitempty"`
	// CustomDomain is the optional custom domain.
	CustomDomain *string `json:"custom_domain,omitempty"`
	// HeaderText is the optional header text.
	HeaderText *string `json:"header_text,omitempty"`
	// HomepageLink is the optional website link.
	HomepageLink *string `json:"homepage_link,omitempty"`
	// PageTitle is the optional page title.
	PageTitle *string `json:"page_title,omitempty"`
	// Archived marks the portal as archived when true.
	Archived *bool `json:"archived,omitempty"`
	// Config holds optional portal locale and display configuration.
	Config map[string]any `json:"config,omitempty"`
}
```

PortalCreate holds input fields for [HelpCenterService.CreatePortal].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the portal display name.
- `Slug` (`string`) — tag ``json:"slug"``: Slug is the URL slug for the portal.
- `Color` (`*string`) — tag ``json:"color,omitempty"``: Color is the optional hex color.
- `CustomDomain` (`*string`) — tag ``json:"custom_domain,omitempty"``: CustomDomain is the optional custom domain.
- `HeaderText` (`*string`) — tag ``json:"header_text,omitempty"``: HeaderText is the optional header text.
- `HomepageLink` (`*string`) — tag ``json:"homepage_link,omitempty"``: HomepageLink is the optional website link.
- `PageTitle` (`*string`) — tag ``json:"page_title,omitempty"``: PageTitle is the optional page title.
- `Archived` (`*bool`) — tag ``json:"archived,omitempty"``: Archived marks the portal as archived when true.
- `Config` (`map[string]any`) — tag ``json:"config,omitempty"``: Config holds optional portal locale and display configuration.

#### `type PortalLocale` (struct)

```go
type PortalLocale struct {
	// Code is the locale language code (for example, "en" or "pt_BR").
	Code string `json:"code,omitempty"`
	// ArticlesCount is the number of articles in this locale.
	ArticlesCount int `json:"articles_count,omitempty"`
	// CategoriesCount is the number of categories in this locale.
	CategoriesCount int `json:"categories_count,omitempty"`
}
```

PortalLocale represents one enabled locale summary inside [PortalConfig].

**Campos:**

- `Code` (`string`) — tag ``json:"code,omitempty"``: Code is the locale language code (for example, "en" or "pt_BR").
- `ArticlesCount` (`int`) — tag ``json:"articles_count,omitempty"``: ArticlesCount is the number of articles in this locale.
- `CategoriesCount` (`int`) — tag ``json:"categories_count,omitempty"``: CategoriesCount is the number of categories in this locale.

#### `type PortalLogo` (struct)

```go
type PortalLogo struct {
	// ID is the logo attachment identifier.
	ID int64 `json:"id,omitempty"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// PortalID is the owning portal identifier.
	PortalID int64 `json:"portal_id,omitempty"`
	// BlobID is the ActiveStorage blob identifier.
	BlobID int64 `json:"blob_id,omitempty"`
	// Filename is the original logo file name.
	Filename string `json:"filename,omitempty"`
	// FileType is the MIME content type of the logo.
	FileType string `json:"file_type,omitempty"`
	// FileURL is the downloadable logo URL.
	FileURL string `json:"file_url,omitempty"`
}
```

PortalLogo holds logo attachment metadata on a [Portal].

**Campos:**

- `ID` (`int64`) — tag ``json:"id,omitempty"``: ID is the logo attachment identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `PortalID` (`int64`) — tag ``json:"portal_id,omitempty"``: PortalID is the owning portal identifier.
- `BlobID` (`int64`) — tag ``json:"blob_id,omitempty"``: BlobID is the ActiveStorage blob identifier.
- `Filename` (`string`) — tag ``json:"filename,omitempty"``: Filename is the original logo file name.
- `FileType` (`string`) — tag ``json:"file_type,omitempty"``: FileType is the MIME content type of the logo.
- `FileURL` (`string`) — tag ``json:"file_url,omitempty"``: FileURL is the downloadable logo URL.

#### `type PortalMeta` (struct)

```go
type PortalMeta struct {
	// AllArticlesCount is the total number of articles in the portal.
	AllArticlesCount int `json:"all_articles_count,omitempty"`
	// ArchivedArticlesCount is the number of archived articles.
	ArchivedArticlesCount *int `json:"archived_articles_count,omitempty"`
	// CategoriesCount is the total number of categories in the portal.
	CategoriesCount int `json:"categories_count,omitempty"`
	// DefaultLocale is the default locale code for the portal.
	DefaultLocale string `json:"default_locale,omitempty"`
	// DraftArticlesCount is the number of draft articles.
	DraftArticlesCount *int `json:"draft_articles_count,omitempty"`
	// PublishedCount is the number of published articles.
	PublishedCount *int `json:"published_count,omitempty"`
}
```

PortalMeta holds article and category counters on a [Portal].

**Campos:**

- `AllArticlesCount` (`int`) — tag ``json:"all_articles_count,omitempty"``: AllArticlesCount is the total number of articles in the portal.
- `ArchivedArticlesCount` (`*int`) — tag ``json:"archived_articles_count,omitempty"``: ArchivedArticlesCount is the number of archived articles.
- `CategoriesCount` (`int`) — tag ``json:"categories_count,omitempty"``: CategoriesCount is the total number of categories in the portal.
- `DefaultLocale` (`string`) — tag ``json:"default_locale,omitempty"``: DefaultLocale is the default locale code for the portal.
- `DraftArticlesCount` (`*int`) — tag ``json:"draft_articles_count,omitempty"``: DraftArticlesCount is the number of draft articles.
- `PublishedCount` (`*int`) — tag ``json:"published_count,omitempty"``: PublishedCount is the number of published articles.

#### `type PortalUpdate` (struct)

```go
type PortalUpdate struct {
	// Name updates the portal name.
	Name *string `json:"name,omitempty"`
	// Slug updates the portal URL slug.
	Slug *string `json:"slug,omitempty"`
	// Color updates the portal hex color.
	Color *string `json:"color,omitempty"`
	// CustomDomain updates the custom domain.
	CustomDomain *string `json:"custom_domain,omitempty"`
	// HeaderText updates the header text.
	HeaderText *string `json:"header_text,omitempty"`
	// HomepageLink updates the homepage link.
	HomepageLink *string `json:"homepage_link,omitempty"`
	// PageTitle updates the page title.
	PageTitle *string `json:"page_title,omitempty"`
	// Archived toggles archive status.
	Archived *bool `json:"archived,omitempty"`
	// Config updates optional portal locale and display configuration.
	Config map[string]any `json:"config,omitempty"`
}
```

PortalUpdate holds partial update fields for [HelpCenterService.UpdatePortal].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the portal name.
- `Slug` (`*string`) — tag ``json:"slug,omitempty"``: Slug updates the portal URL slug.
- `Color` (`*string`) — tag ``json:"color,omitempty"``: Color updates the portal hex color.
- `CustomDomain` (`*string`) — tag ``json:"custom_domain,omitempty"``: CustomDomain updates the custom domain.
- `HeaderText` (`*string`) — tag ``json:"header_text,omitempty"``: HeaderText updates the header text.
- `HomepageLink` (`*string`) — tag ``json:"homepage_link,omitempty"``: HomepageLink updates the homepage link.
- `PageTitle` (`*string`) — tag ``json:"page_title,omitempty"``: PageTitle updates the page title.
- `Archived` (`*bool`) — tag ``json:"archived,omitempty"``: Archived toggles archive status.
- `Config` (`map[string]any`) — tag ``json:"config,omitempty"``: Config updates optional portal locale and display configuration.

#### `type Profile` (struct)

```go
type Profile struct {
	// ID is the user identifier.
	ID int64 `json:"id"`
	// AccessToken is the user's API token when included by the server.
	AccessToken Secret `json:"access_token,omitzero"`
	// AccountID is the active account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// AvailableName is the public display name shown to contacts.
	AvailableName string `json:"available_name,omitempty"`
	// AvatarURL is the URL of the user's avatar image.
	AvatarURL string `json:"avatar_url,omitempty"`
	// Thumbnail is the user's thumbnail image URL when returned in conversation metadata.
	Thumbnail string `json:"thumbnail,omitempty"`
	// AutoOffline reports whether the agent automatically goes offline.
	AutoOffline bool `json:"auto_offline,omitempty"`
	// AvailabilityStatus is the agent's current availability status.
	AvailabilityStatus string `json:"availability_status,omitempty"`
	// CustomRoleID is the optional custom role identifier.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
	// Confirmed reports whether the user's email address is confirmed.
	Confirmed bool `json:"confirmed,omitempty"`
	// DisplayName is the optional display name.
	DisplayName string `json:"display_name,omitempty"`
	// Email is the user's email address.
	Email string `json:"email,omitempty"`
	// MessageSignature is the optional signature appended to outgoing messages.
	MessageSignature string `json:"message_signature,omitempty"`
	// Name is the user's full name.
	Name string `json:"name,omitempty"`
	// Provider is the authentication provider (for example, "email").
	Provider string `json:"provider,omitempty"`
	// PubSubToken is the token used to subscribe to Action Cable real-time events.
	PubSubToken Secret `json:"pubsub_token,omitzero"`
	// HMACIdentifier is the user HMAC identifier returned by Chatwoot (protected as Secret).
	HMACIdentifier Secret `json:"hmac_identifier,omitzero"`
	// InviterID is the identifier of the user who invited this user, if any.
	InviterID *int64 `json:"inviter_id,omitempty"`
	// Type is the Chatwoot user class/type (for example, "User" or "SuperAdmin").
	Type string `json:"type,omitempty"`
	// Role is the user's role in the current account.
	Role AgentRole `json:"role,omitempty"`
	// UIFlags holds raw UI preference flags returned by the server.
	UIFlags json.RawMessage `json:"ui_settings,omitempty"`
	// CustomAttributes holds custom user attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// UID is the unique user identifier (typically the email address).
	UID string `json:"uid,omitempty"`
	// Accounts lists all accounts accessible by this user.
	Accounts []ProfileAccount `json:"accounts,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Profile represents the authenticated Chatwoot user profile.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the user identifier.
- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken is the user's API token when included by the server.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the active account identifier.
- `AvailableName` (`string`) — tag ``json:"available_name,omitempty"``: AvailableName is the public display name shown to contacts.
- `AvatarURL` (`string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL is the URL of the user's avatar image.
- `Thumbnail` (`string`) — tag ``json:"thumbnail,omitempty"``: Thumbnail is the user's thumbnail image URL when returned in conversation metadata.
- `AutoOffline` (`bool`) — tag ``json:"auto_offline,omitempty"``: AutoOffline reports whether the agent automatically goes offline.
- `AvailabilityStatus` (`string`) — tag ``json:"availability_status,omitempty"``: AvailabilityStatus is the agent's current availability status.
- `CustomRoleID` (`*int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID is the optional custom role identifier.
- `Confirmed` (`bool`) — tag ``json:"confirmed,omitempty"``: Confirmed reports whether the user's email address is confirmed.
- `DisplayName` (`string`) — tag ``json:"display_name,omitempty"``: DisplayName is the optional display name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the user's email address.
- `MessageSignature` (`string`) — tag ``json:"message_signature,omitempty"``: MessageSignature is the optional signature appended to outgoing messages.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the user's full name.
- `Provider` (`string`) — tag ``json:"provider,omitempty"``: Provider is the authentication provider (for example, "email").
- `PubSubToken` (`Secret`) — tag ``json:"pubsub_token,omitzero"``: PubSubToken is the token used to subscribe to Action Cable real-time events.
- `HMACIdentifier` (`Secret`) — tag ``json:"hmac_identifier,omitzero"``: HMACIdentifier is the user HMAC identifier returned by Chatwoot (protected as Secret).
- `InviterID` (`*int64`) — tag ``json:"inviter_id,omitempty"``: InviterID is the identifier of the user who invited this user, if any.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the Chatwoot user class/type (for example, "User" or "SuperAdmin").
- `Role` (`AgentRole`) — tag ``json:"role,omitempty"``: Role is the user's role in the current account.
- `UIFlags` (`json.RawMessage`) — tag ``json:"ui_settings,omitempty"``: UIFlags holds raw UI preference flags returned by the server.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes holds custom user attributes.
- `UID` (`string`) — tag ``json:"uid,omitempty"``: UID is the unique user identifier (typically the email address).
- `Accounts` (`[]ProfileAccount`) — tag ``json:"accounts,omitempty"``: Accounts lists all accounts accessible by this user.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p Profile) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Profile] fields merged with unknown fields preserved in Extra.

```go
func (p *Profile) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Profile] fields and preserves unknown JSON keys in Extra.

#### `type ProfileAccount` (struct)

```go
type ProfileAccount struct {
	// ID is the Chatwoot account identifier.
	ID int64 `json:"id"`
	// Name is the account display name.
	Name string `json:"name"`
	// Role is the user's role in this account.
	Role AgentRole `json:"role,omitempty"`
	// Availability is the user's availability status in this account.
	Availability AvailabilityStatus `json:"availability,omitempty"`
	// AvailabilityStatus is the current availability status field.
	AvailabilityStatus AvailabilityStatus `json:"availability_status,omitempty"`
	// AutoOffline reports whether auto-offline is enabled for this user.
	AutoOffline bool `json:"auto_offline,omitempty"`
	// Status is the account status (for example, "active").
	Status string `json:"status,omitempty"`
	// ActiveAt is when the user was last active in this account.
	ActiveAt Timestamp `json:"active_at,omitzero"`
	// CustomRoleID is the assigned custom role identifier when present.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
	// CustomRole holds raw custom role details when present.
	CustomRole json.RawMessage `json:"custom_role,omitempty"`
	// Permissions lists granted permission keys for this account.
	Permissions []string `json:"permissions,omitempty"`
}
```

ProfileAccount represents an account membership returned inside [Profile].

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the Chatwoot account identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the account display name.
- `Role` (`AgentRole`) — tag ``json:"role,omitempty"``: Role is the user's role in this account.
- `Availability` (`AvailabilityStatus`) — tag ``json:"availability,omitempty"``: Availability is the user's availability status in this account.
- `AvailabilityStatus` (`AvailabilityStatus`) — tag ``json:"availability_status,omitempty"``: AvailabilityStatus is the current availability status field.
- `AutoOffline` (`bool`) — tag ``json:"auto_offline,omitempty"``: AutoOffline reports whether auto-offline is enabled for this user.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the account status (for example, "active").
- `ActiveAt` (`Timestamp`) — tag ``json:"active_at,omitzero"``: ActiveAt is when the user was last active in this account.
- `CustomRoleID` (`*int64`) — tag ``json:"custom_role_id,omitempty"``: CustomRoleID is the assigned custom role identifier when present.
- `CustomRole` (`json.RawMessage`) — tag ``json:"custom_role,omitempty"``: CustomRole holds raw custom role details when present.
- `Permissions` (`[]string`) — tag ``json:"permissions,omitempty"``: Permissions lists granted permission keys for this account.

#### `type ProfileService` (struct)

```go
type ProfileService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

ProfileService handles Chatwoot user profile endpoints (/api/v1/profile).

**Métodos:**

```go
func (s *ProfileService) Get(ctx context.Context) (Profile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Profile`, `*Response`, `error`

Get retrieves the authenticated user's profile (GET /api/v1/profile).

```go
func (s *ProfileService) Update(ctx context.Context, in ProfileUpdate) (Profile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ProfileUpdate`
- **Retornos:** `Profile`, `*Response`, `error`

Update modifies the authenticated user's profile (PUT /api/v1/profile).
This write operation is never retried automatically on failure.

```go
func (s *ProfileService) UpdateAvatar(ctx context.Context, avatar Attachment, fields map[string]string) (Profile, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `avatar Attachment`, `fields map[string]string`
- **Retornos:** `Profile`, `*Response`, `error`

UpdateAvatar streams a new avatar image for the authenticated user using
multipart/form-data (PUT /api/v1/profile).
This write operation is never retried automatically on failure.

#### `type ProfileUpdate` (struct)

```go
type ProfileUpdate struct {
	// Name updates the user's full name.
	Name *string `json:"name,omitempty"`
	// DisplayName updates the public display name.
	DisplayName *string `json:"display_name,omitempty"`
	// Email updates the user's email address.
	Email *string `json:"email,omitempty"`
	// PhoneNumber updates the user's phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// MessageSignature updates the outgoing message signature.
	MessageSignature *string `json:"message_signature,omitempty"`
	// UISettings updates user interface preference flags.
	UISettings map[string]any `json:"ui_settings,omitempty"`
	// Password updates the user's password (wrapped in [Secret] so it is never
	// leaked in logs, fmt output, or local JSON marshaling).
	Password Secret `json:"password,omitzero"`
	// PasswordConfirmation confirms Password when changing passwords (wrapped in
	// [Secret] so it is never leaked in logs, fmt output, or local JSON marshaling).
	PasswordConfirmation Secret `json:"password_confirmation,omitzero"`
	// CurrentPassword is required when changing Password (wrapped in [Secret] so
	// it is never leaked in logs, fmt output, or local JSON marshaling).
	CurrentPassword Secret `json:"current_password,omitzero"`
	// Profile optionally wraps nested profile fields when required by Chatwoot.
	Profile *ProfileUpdate `json:"profile,omitempty"`
}
```

ProfileUpdate holds partial update fields for [ProfileService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the user's full name.
- `DisplayName` (`*string`) — tag ``json:"display_name,omitempty"``: DisplayName updates the public display name.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email updates the user's email address.
- `PhoneNumber` (`*string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber updates the user's phone number.
- `MessageSignature` (`*string`) — tag ``json:"message_signature,omitempty"``: MessageSignature updates the outgoing message signature.
- `UISettings` (`map[string]any`) — tag ``json:"ui_settings,omitempty"``: UISettings updates user interface preference flags.
- `Password` (`Secret`) — tag ``json:"password,omitzero"``: Password updates the user's password (wrapped in [Secret] so it is never
- `PasswordConfirmation` (`Secret`) — tag ``json:"password_confirmation,omitzero"``: PasswordConfirmation confirms Password when changing passwords (wrapped in
- `CurrentPassword` (`Secret`) — tag ``json:"current_password,omitzero"``: CurrentPassword is required when changing Password (wrapped in [Secret] so
- `Profile` (`*ProfileUpdate`) — tag ``json:"profile,omitempty"``: Profile optionally wraps nested profile fields when required by Chatwoot.

#### `type PublicCSATSurveyResponse` (struct)

```go
type PublicCSATSurveyResponse struct {
	// Rating is the numeric CSAT rating (typically 1-5).
	Rating int `json:"rating"`
	// FeedbackMessage is the optional free-text feedback from the contact.
	FeedbackMessage string `json:"feedback_message,omitempty"`
}
```

PublicCSATSurveyResponse holds a contact's CSAT rating and feedback submitted
via [PublicMessagesService.Update].

**Campos:**

- `Rating` (`int`) — tag ``json:"rating"``: Rating is the numeric CSAT rating (typically 1-5).
- `FeedbackMessage` (`string`) — tag ``json:"feedback_message,omitempty"``: FeedbackMessage is the optional free-text feedback from the contact.

#### `type PublicCallOptions` (struct)

```go
type PublicCallOptions struct {
	// IdentifierHash is the HMAC-SHA256 digest computed via [ComputeIdentifierHash].
	IdentifierHash string
}
```

PublicCallOptions holds optional query parameters accepted by Client API
endpoints, such as the HMAC identifier_hash when identity validation is
enabled on the inbox.

**Campos:**

- `IdentifierHash` (`string`): IdentifierHash is the HMAC-SHA256 digest computed via [ComputeIdentifierHash].

#### `type PublicClient` (struct)

```go
type PublicClient struct {
	// Inboxes provides Client API inbox metadata operations.
	Inboxes *PublicInboxesService
	// Contacts provides Client API contact operations.
	Contacts *PublicContactsService
	// Conversations provides Client API conversation operations.
	Conversations *PublicConversationsService
	// Messages provides Client API message operations.
	Messages *PublicMessagesService

	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}
```

PublicClient is a safe-for-concurrent-use HTTP client for the Chatwoot Client
API (/public/api/v1), which authenticates via inbox_identifier and
contact_identifier path parameters and never sends API token headers.

**Campos:**

- `Inboxes` (`*PublicInboxesService`): Inboxes provides Client API inbox metadata operations.
- `Contacts` (`*PublicContactsService`): Contacts provides Client API contact operations.
- `Conversations` (`*PublicConversationsService`): Conversations provides Client API conversation operations.
- `Messages` (`*PublicMessagesService`): Messages provides Client API message operations.

**Construtores:**

```go
func NewPublicClient(opts ...Option) (*PublicClient, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*PublicClient`, `error`

NewPublicClient constructs a new Client API [*PublicClient]. [WithBaseURL] is
required and any authentication option is rejected with [ErrAuthNotAllowed].

```go
func NewPublicClientFromEnv(opts ...Option) (*PublicClient, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*PublicClient`, `error`

NewPublicClientFromEnv constructs a Client API [*PublicClient] from
CHATWOOT_BASE_URL, CHATWOOT_TIMEOUT, and CHATWOOT_ALLOW_INSECURE_HTTP. It
never reads authentication tokens and rejects any authentication options.

#### `type PublicContact` (struct)

```go
type PublicContact struct {
	// ID is the numeric contact identifier.
	ID int64 `json:"id,omitempty"`
	// AccountID is the owning account identifier when returned.
	AccountID int64 `json:"account_id,omitempty"`
	// SourceID is the contact_identifier used in subsequent Client API paths.
	SourceID string `json:"source_id,omitempty"`
	// Identifier is the external unique identifier for the contact.
	Identifier string `json:"identifier,omitempty"`
	// Name is the contact's name.
	Name string `json:"name,omitempty"`
	// MiddleName is the contact's middle name.
	MiddleName string `json:"middle_name,omitempty"`
	// LastName is the contact's last name.
	LastName string `json:"last_name,omitempty"`
	// Email is the contact's email address.
	Email string `json:"email,omitempty"`
	// PhoneNumber is the contact's phone number.
	PhoneNumber string `json:"phone_number,omitempty"`
	// Blocked reports whether the contact is blocked.
	Blocked bool `json:"blocked,omitempty"`
	// ContactType identifies the contact category (for example, "visitor", "lead", "customer").
	ContactType string `json:"contact_type,omitempty"`
	// CompanyID is the associated company identifier when present.
	CompanyID *int64 `json:"company_id,omitempty"`
	// CountryCode is the ISO country code for the contact.
	CountryCode string `json:"country_code,omitempty"`
	// Location is the contact's geographic location string.
	Location string `json:"location,omitempty"`
	// LabelList lists label titles attached to the contact.
	LabelList []string `json:"label_list,omitempty"`
	// PubSubToken is the Action Cable token for this contact's live events.
	PubSubToken Secret `json:"pubsub_token,omitzero"`
	// AdditionalAttributes holds extra channel metadata.
	AdditionalAttributes map[string]any `json:"additional_attributes,omitempty"`
	// CustomAttributes holds custom attribute values.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// CreatedAt is when the contact was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the contact was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// LastActivityAt is when the contact was last active.
	LastActivityAt Timestamp `json:"last_activity_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PublicContact represents a contact in the Chatwoot Client API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id,omitempty"``: ID is the numeric contact identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier when returned.
- `SourceID` (`string`) — tag ``json:"source_id,omitempty"``: SourceID is the contact_identifier used in subsequent Client API paths.
- `Identifier` (`string`) — tag ``json:"identifier,omitempty"``: Identifier is the external unique identifier for the contact.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the contact's name.
- `MiddleName` (`string`) — tag ``json:"middle_name,omitempty"``: MiddleName is the contact's middle name.
- `LastName` (`string`) — tag ``json:"last_name,omitempty"``: LastName is the contact's last name.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the contact's email address.
- `PhoneNumber` (`string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber is the contact's phone number.
- `Blocked` (`bool`) — tag ``json:"blocked,omitempty"``: Blocked reports whether the contact is blocked.
- `ContactType` (`string`) — tag ``json:"contact_type,omitempty"``: ContactType identifies the contact category (for example, "visitor", "lead", "customer").
- `CompanyID` (`*int64`) — tag ``json:"company_id,omitempty"``: CompanyID is the associated company identifier when present.
- `CountryCode` (`string`) — tag ``json:"country_code,omitempty"``: CountryCode is the ISO country code for the contact.
- `Location` (`string`) — tag ``json:"location,omitempty"``: Location is the contact's geographic location string.
- `LabelList` (`[]string`) — tag ``json:"label_list,omitempty"``: LabelList lists label titles attached to the contact.
- `PubSubToken` (`Secret`) — tag ``json:"pubsub_token,omitzero"``: PubSubToken is the Action Cable token for this contact's live events.
- `AdditionalAttributes` (`map[string]any`) — tag ``json:"additional_attributes,omitempty"``: AdditionalAttributes holds extra channel metadata.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes holds custom attribute values.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the contact was created.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the contact was last updated.
- `LastActivityAt` (`Timestamp`) — tag ``json:"last_activity_at,omitzero"``: LastActivityAt is when the contact was last active.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PublicContact) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [PublicContact] fields merged with unknown fields preserved in Extra.

```go
func (p *PublicContact) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [PublicContact] fields and preserves unknown JSON keys in Extra.

#### `type PublicContactCreate` (struct)

```go
type PublicContactCreate struct {
	// Identifier is an optional external identifier for the contact.
	Identifier *string `json:"identifier,omitempty"`
	// IdentifierHash is the HMAC hash when identity validation is enabled on the inbox.
	IdentifierHash *string `json:"identifier_hash,omitempty"`
	// Email is the contact's email address.
	Email *string `json:"email,omitempty"`
	// Name is the contact's display name.
	Name *string `json:"name,omitempty"`
	// Avatar sets an optional avatar payload or URL.
	Avatar *string `json:"avatar,omitempty"`
	// PhoneNumber is the contact's phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// AvatarURL sets an avatar image URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// CustomAttributes attaches custom attributes to the contact.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

PublicContactCreate holds input fields for [PublicContactsService.Create].

**Campos:**

- `Identifier` (`*string`) — tag ``json:"identifier,omitempty"``: Identifier is an optional external identifier for the contact.
- `IdentifierHash` (`*string`) — tag ``json:"identifier_hash,omitempty"``: IdentifierHash is the HMAC hash when identity validation is enabled on the inbox.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email is the contact's email address.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the contact's display name.
- `Avatar` (`*string`) — tag ``json:"avatar,omitempty"``: Avatar sets an optional avatar payload or URL.
- `PhoneNumber` (`*string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber is the contact's phone number.
- `AvatarURL` (`*string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL sets an avatar image URL.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes attaches custom attributes to the contact.

#### `type PublicContactUpdate` (struct)

```go
type PublicContactUpdate struct {
	// Identifier updates the external identifier.
	Identifier *string `json:"identifier,omitempty"`
	// IdentifierHash provides the HMAC hash for identity validation.
	IdentifierHash *string `json:"identifier_hash,omitempty"`
	// Email updates the contact's email address.
	Email *string `json:"email,omitempty"`
	// Name updates the contact's display name.
	Name *string `json:"name,omitempty"`
	// PhoneNumber updates the contact's phone number.
	PhoneNumber *string `json:"phone_number,omitempty"`
	// Avatar sets an avatar payload or URL on contact update.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL updates the avatar image URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// CustomAttributes updates custom attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

PublicContactUpdate holds partial update fields for [PublicContactsService.Update].

**Campos:**

- `Identifier` (`*string`) — tag ``json:"identifier,omitempty"``: Identifier updates the external identifier.
- `IdentifierHash` (`*string`) — tag ``json:"identifier_hash,omitempty"``: IdentifierHash provides the HMAC hash for identity validation.
- `Email` (`*string`) — tag ``json:"email,omitempty"``: Email updates the contact's email address.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the contact's display name.
- `PhoneNumber` (`*string`) — tag ``json:"phone_number,omitempty"``: PhoneNumber updates the contact's phone number.
- `Avatar` (`*string`) — tag ``json:"avatar,omitempty"``: Avatar sets an avatar payload or URL on contact update.
- `AvatarURL` (`*string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL updates the avatar image URL.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes updates custom attributes.

#### `type PublicContactsService` (struct)

```go
type PublicContactsService struct {
	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}
```

PublicContactsService handles Client API contact endpoints
(/public/api/v1/inboxes/{inbox_identifier}/contacts).

**Métodos:**

```go
func (s *PublicContactsService) Create(ctx context.Context, inboxIdentifier string, in PublicContactCreate) (PublicContact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `in PublicContactCreate`
- **Retornos:** `PublicContact`, `*Response`, `error`

Create creates a new Client API contact in inboxIdentifier
(POST /public/api/v1/inboxes/{inbox_identifier}/contacts).
This write operation is never retried automatically on failure.

```go
func (s *PublicContactsService) Get(ctx context.Context, inboxIdentifier, contactIdentifier string) (PublicContact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`
- **Retornos:** `PublicContact`, `*Response`, `error`

Get retrieves contactIdentifier in inboxIdentifier
(GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}).

```go
func (s *PublicContactsService) Update(ctx context.Context, inboxIdentifier, contactIdentifier string, in PublicContactUpdate) (PublicContact, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `in PublicContactUpdate`
- **Retornos:** `PublicContact`, `*Response`, `error`

Update modifies contactIdentifier in inboxIdentifier
(PATCH /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}).
This write operation is never retried automatically on failure.

#### `type PublicConversation` (struct)

```go
type PublicConversation struct {
	// ID is the conversation identifier.
	ID int64 `json:"id"`
	// UUID is the conversation UUID.
	UUID string `json:"uuid,omitempty"`
	// InboxID is the owning inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// Status is the conversation status.
	Status ConversationStatus `json:"status,omitempty"`
	// Messages lists messages embedded in the conversation payload.
	Messages []Message `json:"messages,omitempty"`
	// Contact holds the contact details returned by the Client API.
	Contact *PublicContact `json:"contact,omitempty"`
	// CustomAttributes holds custom attributes attached to the conversation.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// AgentLastSeenAt is when an agent last viewed the conversation.
	AgentLastSeenAt Timestamp `json:"agent_last_seen_at,omitzero"`
	// ContactLastSeenAt is when the contact last viewed the conversation.
	ContactLastSeenAt Timestamp `json:"contact_last_seen_at,omitzero"`
	// CreatedAt is when the conversation was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PublicConversation represents a conversation returned by the Client API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the conversation identifier.
- `UUID` (`string`) — tag ``json:"uuid,omitempty"``: UUID is the conversation UUID.
- `InboxID` (`int64`) — tag ``json:"inbox_id,omitempty"``: InboxID is the owning inbox identifier.
- `Status` (`ConversationStatus`) — tag ``json:"status,omitempty"``: Status is the conversation status.
- `Messages` (`[]Message`) — tag ``json:"messages,omitempty"``: Messages lists messages embedded in the conversation payload.
- `Contact` (`*PublicContact`) — tag ``json:"contact,omitempty"``: Contact holds the contact details returned by the Client API.
- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes holds custom attributes attached to the conversation.
- `AgentLastSeenAt` (`Timestamp`) — tag ``json:"agent_last_seen_at,omitzero"``: AgentLastSeenAt is when an agent last viewed the conversation.
- `ContactLastSeenAt` (`Timestamp`) — tag ``json:"contact_last_seen_at,omitzero"``: ContactLastSeenAt is when the contact last viewed the conversation.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the conversation was created.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PublicConversation) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [PublicConversation] fields merged with unknown fields preserved in Extra.

```go
func (p *PublicConversation) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [PublicConversation] fields and preserves unknown JSON keys in Extra.

#### `type PublicConversationCreate` (struct)

```go
type PublicConversationCreate struct {
	// CustomAttributes attaches custom attributes to the new conversation.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}
```

PublicConversationCreate holds optional fields for [PublicConversationsService.Create].

**Campos:**

- `CustomAttributes` (`map[string]any`) — tag ``json:"custom_attributes,omitempty"``: CustomAttributes attaches custom attributes to the new conversation.

#### `type PublicConversationsService` (struct)

```go
type PublicConversationsService struct {
	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}
```

PublicConversationsService handles Client API conversation endpoints
(/public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations).

**Métodos:**

```go
func (s *PublicConversationsService) Create(ctx context.Context, inboxIdentifier, contactIdentifier string, in PublicConversationCreate, opts ...PublicCallOptions) (PublicConversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `in PublicConversationCreate`, `opts ...PublicCallOptions`
- **Retornos:** `PublicConversation`, `*Response`, `error`

Create creates a new conversation for contactIdentifier
(POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations).
WARNING: Starting a conversation notifies agents and triggers automations.
This operation is never retried automatically on failure.

```go
func (s *PublicConversationsService) Get(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (PublicConversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `conversationID int64`, `opts ...PublicCallOptions`
- **Retornos:** `PublicConversation`, `*Response`, `error`

Get retrieves a single conversation for contactIdentifier
(GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}).

```go
func (s *PublicConversationsService) List(ctx context.Context, inboxIdentifier, contactIdentifier string, opts ...PublicCallOptions) ([]PublicConversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `opts ...PublicCallOptions`
- **Retornos:** `[]PublicConversation`, `*Response`, `error`

List lists all conversations for contactIdentifier
(GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations).

```go
func (s *PublicConversationsService) ToggleStatus(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (PublicConversation, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `conversationID int64`, `opts ...PublicCallOptions`
- **Retornos:** `PublicConversation`, `*Response`, `error`

ToggleStatus resolves or toggles the status of conversationID
(POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_status).
This write operation is never retried automatically on failure.

```go
func (s *PublicConversationsService) ToggleTyping(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, status TypingStatus, opts ...PublicCallOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `conversationID int64`, `status TypingStatus`, `opts ...PublicCallOptions`
- **Retornos:** `*Response`, `error`

ToggleTyping sets the typing indicator for conversationID
(POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/toggle_typing).
This write operation is never retried automatically on failure.

```go
func (s *PublicConversationsService) UpdateLastSeen(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `conversationID int64`, `opts ...PublicCallOptions`
- **Retornos:** `*Response`, `error`

UpdateLastSeen marks messages in conversationID as read by the contact
(POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/update_last_seen).
This write operation is never retried automatically on failure.

#### `type PublicInbox` (struct)

```go
type PublicInbox struct {
	// Identifier is the public inbox identifier.
	Identifier string `json:"identifier,omitempty"`
	// Name is the inbox display name.
	Name string `json:"name,omitempty"`
	// Timezone is the configured inbox timezone.
	Timezone string `json:"timezone,omitempty"`
	// WorkingHours holds the structured working hours schedule entries.
	WorkingHours []WorkingHour `json:"working_hours,omitempty"`
	// WorkingHoursEnabled reports whether working hours are enabled.
	WorkingHoursEnabled bool `json:"working_hours_enabled,omitempty"`
	// CSATSurveyEnabled reports whether CSAT surveys are enabled.
	CSATSurveyEnabled bool `json:"csat_survey_enabled,omitempty"`
	// GreetingEnabled reports whether a greeting message is active.
	GreetingEnabled bool `json:"greeting_enabled,omitempty"`
	// IdentityValidationEnabled reports whether HMAC identity validation is required.
	IdentityValidationEnabled bool `json:"identity_validation_enabled,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PublicInbox represents public inbox metadata returned by the Client API.

**Campos:**

- `Identifier` (`string`) — tag ``json:"identifier,omitempty"``: Identifier is the public inbox identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the inbox display name.
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the configured inbox timezone.
- `WorkingHours` (`[]WorkingHour`) — tag ``json:"working_hours,omitempty"``: WorkingHours holds the structured working hours schedule entries.
- `WorkingHoursEnabled` (`bool`) — tag ``json:"working_hours_enabled,omitempty"``: WorkingHoursEnabled reports whether working hours are enabled.
- `CSATSurveyEnabled` (`bool`) — tag ``json:"csat_survey_enabled,omitempty"``: CSATSurveyEnabled reports whether CSAT surveys are enabled.
- `GreetingEnabled` (`bool`) — tag ``json:"greeting_enabled,omitempty"``: GreetingEnabled reports whether a greeting message is active.
- `IdentityValidationEnabled` (`bool`) — tag ``json:"identity_validation_enabled,omitempty"``: IdentityValidationEnabled reports whether HMAC identity validation is required.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PublicInbox) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [PublicInbox] fields merged with unknown fields preserved in Extra.

```go
func (p *PublicInbox) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [PublicInbox] fields and preserves unknown JSON keys in Extra.

#### `type PublicInboxesService` (struct)

```go
type PublicInboxesService struct {
	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}
```

PublicInboxesService handles Client API inbox endpoints
(/public/api/v1/inboxes/{inbox_identifier}).

**Métodos:**

```go
func (s *PublicInboxesService) Get(ctx context.Context, inboxIdentifier string) (PublicInbox, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`
- **Retornos:** `PublicInbox`, `*Response`, `error`

Get retrieves public inbox details
(GET /public/api/v1/inboxes/{inbox_identifier}).

#### `type PublicMessageCreate` (struct)

```go
type PublicMessageCreate struct {
	// Content is the message text sent by the contact.
	Content string `json:"content"`
	// EchoID is an optional client correlation identifier.
	EchoID string `json:"echo_id,omitempty"`
}
```

PublicMessageCreate holds input fields for [PublicMessagesService.Create].

**Campos:**

- `Content` (`string`) — tag ``json:"content"``: Content is the message text sent by the contact.
- `EchoID` (`string`) — tag ``json:"echo_id,omitempty"``: EchoID is an optional client correlation identifier.

#### `type PublicMessageUpdate` (struct)

```go
type PublicMessageUpdate struct {
	// SubmittedValues stores responses submitted for interactive message cards or CSAT surveys.
	SubmittedValues *PublicSubmittedValues `json:"submitted_values,omitempty"`
}
```

PublicMessageUpdate holds input fields for [PublicMessagesService.Update].

**Campos:**

- `SubmittedValues` (`*PublicSubmittedValues`) — tag ``json:"submitted_values,omitempty"``: SubmittedValues stores responses submitted for interactive message cards or CSAT surveys.

#### `type PublicMessagesService` (struct)

```go
type PublicMessagesService struct {
	// transport executes unauthenticated Client API HTTP requests.
	transport *transport
}
```

PublicMessagesService handles Client API message endpoints
(/public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages).

**Métodos:**

```go
func (s *PublicMessagesService) Create(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, in PublicMessageCreate, opts ...PublicCallOptions) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `conversationID int64`, `in PublicMessageCreate`, `opts ...PublicCallOptions`
- **Retornos:** `Message`, `*Response`, `error`

Create sends a message from contactIdentifier into conversationID
(POST /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages).
WARNING: This operation delivers a message into the live conversation and is
never retried automatically on failure.

```go
func (s *PublicMessagesService) List(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID int64, opts ...PublicCallOptions) ([]Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `conversationID int64`, `opts ...PublicCallOptions`
- **Retornos:** `[]Message`, `*Response`, `error`

List lists all messages in conversationID
(GET /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages).

```go
func (s *PublicMessagesService) Update(ctx context.Context, inboxIdentifier, contactIdentifier string, conversationID, messageID int64, in PublicMessageUpdate, opts ...PublicCallOptions) (Message, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxIdentifier string`, `contactIdentifier string`, `conversationID int64`, `messageID int64`, `in PublicMessageUpdate`, `opts ...PublicCallOptions`
- **Retornos:** `Message`, `*Response`, `error`

Update updates a message (for example, submitting interactive form values)
(PATCH /public/api/v1/inboxes/{inbox_identifier}/contacts/{contact_identifier}/conversations/{conversation_id}/messages/{message_id}).
This write operation is never retried automatically on failure.

#### `type PublicSubmittedValues` (struct)

```go
type PublicSubmittedValues struct {
	// Name is the submitted field name.
	Name string `json:"name,omitempty"`
	// Title is the submitted option title.
	Title string `json:"title,omitempty"`
	// Value is the submitted option value.
	Value string `json:"value,omitempty"`
	// CSATSurveyResponse holds CSAT rating and feedback when answering a CSAT card.
	CSATSurveyResponse *PublicCSATSurveyResponse `json:"csat_survey_response,omitempty"`
}
```

PublicSubmittedValues holds interactive card or CSAT survey replies submitted
via [PublicMessagesService.Update].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the submitted field name.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the submitted option title.
- `Value` (`string`) — tag ``json:"value,omitempty"``: Value is the submitted option value.
- `CSATSurveyResponse` (`*PublicCSATSurveyResponse`) — tag ``json:"csat_survey_response,omitempty"``: CSATSurveyResponse holds CSAT rating and feedback when answering a CSAT card.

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

#### `type ReportPoint` (struct)

```go
type ReportPoint struct {
	// Value is the metric value for this bucket.
	Value json.RawMessage `json:"value"`
	// Timestamp is the bucket Unix timestamp.
	Timestamp Timestamp `json:"timestamp,omitzero"`
	// Count is an optional event count for average metrics.
	Count int `json:"count,omitempty"`
}
```

ReportPoint represents one time-series datapoint returned by /api/v2/.../reports.

**Campos:**

- `Value` (`json.RawMessage`) — tag ``json:"value"``: Value is the metric value for this bucket.
- `Timestamp` (`Timestamp`) — tag ``json:"timestamp,omitzero"``: Timestamp is the bucket Unix timestamp.
- `Count` (`int`) — tag ``json:"count,omitempty"``: Count is an optional event count for average metrics.

#### `type ReportQueryOptions` (struct)

```go
type ReportQueryOptions struct {
	// Metric selects the report metric (for example, "conversations_count").
	Metric string
	// Type selects the entity type ("account", "agent", "inbox", "label", "team").
	Type string
	// ID is the target entity identifier when Type is not "account".
	ID string
	// Since is the Unix start timestamp in seconds.
	Since int64
	// Until is the Unix end timestamp in seconds.
	Until int64
	// GroupBy groups time-series points (for example, "day", "week", "month").
	GroupBy string
	// BusinessHours restricts metrics to business hours when non-nil.
	BusinessHours *bool
	// TimezoneOffset is the client timezone offset in hours.
	TimezoneOffset string
	// InboxIDs filters inbox-label matrix reports by inbox IDs.
	InboxIDs []int64
	// LabelIDs filters inbox-label matrix reports by label IDs.
	LabelIDs []int64
	// Page is the 1-based page number when paginated.
	Page int
}
```

ReportQueryOptions configures v2 report endpoints.

**Campos:**

- `Metric` (`string`): Metric selects the report metric (for example, "conversations_count").
- `Type` (`string`): Type selects the entity type ("account", "agent", "inbox", "label", "team").
- `ID` (`string`): ID is the target entity identifier when Type is not "account".
- `Since` (`int64`): Since is the Unix start timestamp in seconds.
- `Until` (`int64`): Until is the Unix end timestamp in seconds.
- `GroupBy` (`string`): GroupBy groups time-series points (for example, "day", "week", "month").
- `BusinessHours` (`*bool`): BusinessHours restricts metrics to business hours when non-nil.
- `TimezoneOffset` (`string`): TimezoneOffset is the client timezone offset in hours.
- `InboxIDs` (`[]int64`): InboxIDs filters inbox-label matrix reports by inbox IDs.
- `LabelIDs` (`[]int64`): LabelIDs filters inbox-label matrix reports by label IDs.
- `Page` (`int`): Page is the 1-based page number when paginated.

#### `type ReportSummary` (struct)

```go
type ReportSummary struct {
	// AvgFirstResponseTime is the average first response time string/number.
	AvgFirstResponseTime json.RawMessage `json:"avg_first_response_time,omitempty"`
	// AvgResolutionTime is the average resolution time string/number.
	AvgResolutionTime json.RawMessage `json:"avg_resolution_time,omitempty"`
	// ConversationsCount is the total number of conversations.
	ConversationsCount int `json:"conversations_count,omitempty"`
	// IncomingMessagesCount is the count of incoming messages.
	IncomingMessagesCount int `json:"incoming_messages_count,omitempty"`
	// OutgoingMessagesCount is the count of outgoing messages.
	OutgoingMessagesCount int `json:"outgoing_messages_count,omitempty"`
	// ResolutionsCount is the count of resolved conversations.
	ResolutionsCount int `json:"resolutions_count,omitempty"`
	// Previous holds the previous period summary for comparison.
	Previous *ReportSummary `json:"previous,omitempty"`
}
```

ReportSummary represents aggregate KPIs returned by /api/v2/.../reports/summary.

**Campos:**

- `AvgFirstResponseTime` (`json.RawMessage`) — tag ``json:"avg_first_response_time,omitempty"``: AvgFirstResponseTime is the average first response time string/number.
- `AvgResolutionTime` (`json.RawMessage`) — tag ``json:"avg_resolution_time,omitempty"``: AvgResolutionTime is the average resolution time string/number.
- `ConversationsCount` (`int`) — tag ``json:"conversations_count,omitempty"``: ConversationsCount is the total number of conversations.
- `IncomingMessagesCount` (`int`) — tag ``json:"incoming_messages_count,omitempty"``: IncomingMessagesCount is the count of incoming messages.
- `OutgoingMessagesCount` (`int`) — tag ``json:"outgoing_messages_count,omitempty"``: OutgoingMessagesCount is the count of outgoing messages.
- `ResolutionsCount` (`int`) — tag ``json:"resolutions_count,omitempty"``: ResolutionsCount is the count of resolved conversations.
- `Previous` (`*ReportSummary`) — tag ``json:"previous,omitempty"``: Previous holds the previous period summary for comparison.

#### `type ReportingEvent` (struct)

```go
type ReportingEvent struct {
	// ID is the reporting event identifier.
	ID int64 `json:"id"`
	// Name is the event name (for example, "first_response", "conversation_resolved").
	Name string `json:"name"`
	// Value is the measured numeric value (typically seconds).
	Value float64 `json:"value"`
	// ValueInBusinessHours is the measured value within business hours.
	ValueInBusinessHours float64 `json:"value_in_business_hours,omitempty"`
	// AccountID is the account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// InboxID is the inbox identifier.
	InboxID int64 `json:"inbox_id,omitempty"`
	// UserID is the agent identifier.
	UserID int64 `json:"user_id,omitempty"`
	// ConversationID is the conversation identifier.
	ConversationID int64 `json:"conversation_id,omitempty"`
	// EventStartTime is when the measured event started.
	EventStartTime Timestamp `json:"event_start_time,omitzero"`
	// EventEndTime is when the measured event ended.
	EventEndTime Timestamp `json:"event_end_time,omitzero"`
	// CreatedAt is when the event occurred.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the event was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
}
```

ReportingEvent represents a conversation or account reporting event.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the reporting event identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the event name (for example, "first_response", "conversation_resolved").
- `Value` (`float64`) — tag ``json:"value"``: Value is the measured numeric value (typically seconds).
- `ValueInBusinessHours` (`float64`) — tag ``json:"value_in_business_hours,omitempty"``: ValueInBusinessHours is the measured value within business hours.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the account identifier.
- `InboxID` (`int64`) — tag ``json:"inbox_id,omitempty"``: InboxID is the inbox identifier.
- `UserID` (`int64`) — tag ``json:"user_id,omitempty"``: UserID is the agent identifier.
- `ConversationID` (`int64`) — tag ``json:"conversation_id,omitempty"``: ConversationID is the conversation identifier.
- `EventStartTime` (`Timestamp`) — tag ``json:"event_start_time,omitzero"``: EventStartTime is when the measured event started.
- `EventEndTime` (`Timestamp`) — tag ``json:"event_end_time,omitzero"``: EventEndTime is when the measured event ended.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is when the event occurred.
- `UpdatedAt` (`Timestamp`) — tag ``json:"updated_at,omitzero"``: UpdatedAt is when the event was last updated.

#### `type ReportingEventMeta` (struct)

```go
type ReportingEventMeta struct {
	// Count is the total number of matching reporting events.
	Count int `json:"count,omitempty"`
	// CurrentPage is the current 1-based page number.
	CurrentPage int `json:"current_page,omitempty"`
	// TotalPages is the total number of available pages.
	TotalPages int `json:"total_pages,omitempty"`
}
```

ReportingEventMeta holds pagination metadata returned by
[ReportsService.ReportingEvents].

**Campos:**

- `Count` (`int`) — tag ``json:"count,omitempty"``: Count is the total number of matching reporting events.
- `CurrentPage` (`int`) — tag ``json:"current_page,omitempty"``: CurrentPage is the current 1-based page number.
- `TotalPages` (`int`) — tag ``json:"total_pages,omitempty"``: TotalPages is the total number of available pages.

#### `type ReportingEventsOptions` (struct)

```go
type ReportingEventsOptions struct {
	// Since is the Unix start timestamp in seconds.
	Since int64
	// Until is the Unix end timestamp in seconds.
	Until int64
	// InboxID filters events by inbox.
	InboxID int64
	// UserID filters events by agent user.
	UserID int64
	// Name filters by event name (for example, "first_response").
	Name string
	// Page is the 1-based page number.
	Page int
}
```

ReportingEventsOptions configures [ReportsService.ReportingEvents].

**Campos:**

- `Since` (`int64`): Since is the Unix start timestamp in seconds.
- `Until` (`int64`): Until is the Unix end timestamp in seconds.
- `InboxID` (`int64`): InboxID filters events by inbox.
- `UserID` (`int64`): UserID filters events by agent user.
- `Name` (`string`): Name filters by event name (for example, "first_response").
- `Page` (`int`): Page is the 1-based page number.

#### `type ReportingEventsResult` (struct)

```go
type ReportingEventsResult struct {
	// Meta holds total count and page counters.
	Meta ReportingEventMeta `json:"meta"`
	// Payload contains the reporting events for this page.
	Payload []ReportingEvent `json:"payload"`
}
```

ReportingEventsResult holds the paginated reporting events and metadata
returned by [ReportsService.ReportingEvents].

**Campos:**

- `Meta` (`ReportingEventMeta`) — tag ``json:"meta"``: Meta holds total count and page counters.
- `Payload` (`[]ReportingEvent`) — tag ``json:"payload"``: Payload contains the reporting events for this page.

#### `type ReportsService` (struct)

```go
type ReportsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

ReportsService handles Application API v1 reporting events and v2 analytics
report endpoints (/api/v1/accounts/{account_id}/reporting_events and
/api/v2/accounts/{account_id}/reports...).

**Métodos:**

```go
func (s *ReportsService) AgentSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `[]EntitySummaryReport`, `*Response`, `error`

AgentSummary retrieves conversation statistics grouped by agent
(GET /api/v2/accounts/{account_id}/summary_reports/agent).

```go
func (s *ReportsService) ChannelSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `json.RawMessage`, `*Response`, `error`

ChannelSummary retrieves conversation statistics grouped by channel type
(GET /api/v2/accounts/{account_id}/summary_reports/channel).

```go
func (s *ReportsService) ConversationMetrics(ctx context.Context, accountID int64, opts ReportQueryOptions) (ConversationMetrics, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `ConversationMetrics`, `*Response`, `error`

ConversationMetrics retrieves live conversation metrics for the account or
per-agent when opts.Type is "agent"
(GET /api/v2/accounts/{account_id}/reports/conversations).

```go
func (s *ReportsService) DownloadConversationsSummary(ctx context.Context, accountID int64, opts ReportQueryOptions, dst io.Writer, dlOpts ...DownloadOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`, `dst io.Writer`, `dlOpts ...DownloadOptions`
- **Retornos:** `*Response`, `error`

DownloadConversationsSummary streams aggregate conversation metrics as CSV
into dst without buffering the full file in memory
(GET /api/v2/accounts/{account_id}/reports/conversations_summary).
Pass [DownloadOptions] to override the per-call maximum byte limit.

```go
func (s *ReportsService) FirstResponseTimeDistribution(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `json.RawMessage`, `*Response`, `error`

FirstResponseTimeDistribution retrieves first response time distribution by
channel (GET /api/v2/accounts/{account_id}/reports/first_response_time_distribution).

```go
func (s *ReportsService) Get(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]ReportPoint, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `[]ReportPoint`, `*Response`, `error`

Get retrieves time-series report points
(GET /api/v2/accounts/{account_id}/reports).

```go
func (s *ReportsService) InboxLabelMatrix(ctx context.Context, accountID int64, opts ReportQueryOptions) (InboxLabelMatrixResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `InboxLabelMatrixResult`, `*Response`, `error`

InboxLabelMatrix retrieves the inbox-label matrix report
(GET /api/v2/accounts/{account_id}/reports/inbox_label_matrix).

```go
func (s *ReportsService) InboxSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `[]EntitySummaryReport`, `*Response`, `error`

InboxSummary retrieves conversation statistics grouped by inbox
(GET /api/v2/accounts/{account_id}/summary_reports/inbox).

```go
func (s *ReportsService) OutgoingMessagesCount(ctx context.Context, accountID int64, opts ReportQueryOptions) (json.RawMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `json.RawMessage`, `*Response`, `error`

OutgoingMessagesCount retrieves outgoing message counts grouped by entity
(GET /api/v2/accounts/{account_id}/reports/outgoing_messages_count).

```go
func (s *ReportsService) ReportingEvents(ctx context.Context, accountID int64, opts ReportingEventsOptions) (ReportingEventsResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportingEventsOptions`
- **Retornos:** `ReportingEventsResult`, `*Response`, `error`

ReportingEvents lists account reporting events
(GET /api/v1/accounts/{account_id}/reporting_events).

```go
func (s *ReportsService) Summary(ctx context.Context, accountID int64, opts ReportQueryOptions) (ReportSummary, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `ReportSummary`, `*Response`, `error`

Summary retrieves aggregate KPI metrics
(GET /api/v2/accounts/{account_id}/reports/summary).

```go
func (s *ReportsService) TeamSummary(ctx context.Context, accountID int64, opts ReportQueryOptions) ([]EntitySummaryReport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `opts ReportQueryOptions`
- **Retornos:** `[]EntitySummaryReport`, `*Response`, `error`

TeamSummary retrieves conversation statistics grouped by team
(GET /api/v2/accounts/{account_id}/summary_reports/team).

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

Response holds metadata returned by an HTTP call to the Chatwoot API.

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

UnmarshalJSON implements [json.Unmarshaler] so credential fields returned by
API responses (such as access_token, pubsub_token, or webhook secret) decode
directly into a protected [Secret] without exposing the value on marshaling
or logging.

#### `type Team` (struct)

```go
type Team struct {
	// ID is the team identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the team name.
	Name string `json:"name"`
	// Description describes the team's responsibility.
	Description string `json:"description,omitempty"`
	// AllowAutoAssign reports whether conversations auto-assign within the team.
	AllowAutoAssign bool `json:"allow_auto_assign,omitempty"`
	// Icon is the optional team icon identifier.
	Icon string `json:"icon,omitempty"`
	// IconColor is the optional hex color for the team icon.
	IconColor string `json:"icon_color,omitempty"`
	// IsMember reports whether the authenticated user belongs to this team.
	IsMember bool `json:"is_member,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Team represents a Chatwoot support or sales team.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the team identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the team name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description describes the team's responsibility.
- `AllowAutoAssign` (`bool`) — tag ``json:"allow_auto_assign,omitempty"``: AllowAutoAssign reports whether conversations auto-assign within the team.
- `Icon` (`string`) — tag ``json:"icon,omitempty"``: Icon is the optional team icon identifier.
- `IconColor` (`string`) — tag ``json:"icon_color,omitempty"``: IconColor is the optional hex color for the team icon.
- `IsMember` (`bool`) — tag ``json:"is_member,omitempty"``: IsMember reports whether the authenticated user belongs to this team.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (t Team) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes known [Team] fields merged with unknown fields preserved in Extra.

```go
func (t *Team) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes known [Team] fields and preserves unknown JSON keys in Extra.

#### `type TeamCreate` (struct)

```go
type TeamCreate struct {
	// Name is the team name.
	Name string `json:"name"`
	// Description is an optional description.
	Description *string `json:"description,omitempty"`
	// AllowAutoAssign enables auto-assignment within the team.
	AllowAutoAssign *bool `json:"allow_auto_assign,omitempty"`
	// Icon sets an optional team icon.
	Icon *string `json:"icon,omitempty"`
	// IconColor sets an optional team icon hex color.
	IconColor *string `json:"icon_color,omitempty"`
}
```

TeamCreate holds input fields for [TeamsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the team name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description is an optional description.
- `AllowAutoAssign` (`*bool`) — tag ``json:"allow_auto_assign,omitempty"``: AllowAutoAssign enables auto-assignment within the team.
- `Icon` (`*string`) — tag ``json:"icon,omitempty"``: Icon sets an optional team icon.
- `IconColor` (`*string`) — tag ``json:"icon_color,omitempty"``: IconColor sets an optional team icon hex color.

#### `type TeamUpdate` (struct)

```go
type TeamUpdate struct {
	// Name updates the team name.
	Name *string `json:"name,omitempty"`
	// Description updates the team description.
	Description *string `json:"description,omitempty"`
	// AllowAutoAssign updates auto-assignment behavior.
	AllowAutoAssign *bool `json:"allow_auto_assign,omitempty"`
	// Icon updates the team icon.
	Icon *string `json:"icon,omitempty"`
	// IconColor updates the team icon hex color.
	IconColor *string `json:"icon_color,omitempty"`
}
```

TeamUpdate holds partial update fields for [TeamsService.Update].

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the team name.
- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description updates the team description.
- `AllowAutoAssign` (`*bool`) — tag ``json:"allow_auto_assign,omitempty"``: AllowAutoAssign updates auto-assignment behavior.
- `Icon` (`*string`) — tag ``json:"icon,omitempty"``: Icon updates the team icon.
- `IconColor` (`*string`) — tag ``json:"icon_color,omitempty"``: IconColor updates the team icon hex color.

#### `type TeamsService` (struct)

```go
type TeamsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

TeamsService handles Application API team and team member endpoints
(/api/v1/accounts/{account_id}/teams).

**Métodos:**

```go
func (s *TeamsService) AddMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) ([]Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `teamID int64`, `userIDs []int64`
- **Retornos:** `[]Agent`, `*Response`, `error`

AddMembers adds agents to teamID
(POST /api/v1/accounts/{account_id}/teams/{team_id}/team_members).
This write operation is never retried automatically on failure.

```go
func (s *TeamsService) Create(ctx context.Context, accountID int64, in TeamCreate) (Team, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in TeamCreate`
- **Retornos:** `Team`, `*Response`, `error`

Create creates a new team in accountID (POST /api/v1/accounts/{account_id}/teams).
This write operation is never retried automatically on failure.

```go
func (s *TeamsService) Delete(ctx context.Context, accountID, teamID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `teamID int64`
- **Retornos:** `*Response`, `error`

Delete removes teamID from accountID (DELETE /api/v1/accounts/{account_id}/teams/{team_id}).
WARNING: This destructive operation permanently removes the team and is never
retried automatically on failure.

```go
func (s *TeamsService) Get(ctx context.Context, accountID, teamID int64) (Team, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `teamID int64`
- **Retornos:** `Team`, `*Response`, `error`

Get retrieves details of teamID (GET /api/v1/accounts/{account_id}/teams/{team_id}).

```go
func (s *TeamsService) List(ctx context.Context, accountID int64) ([]Team, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]Team`, `*Response`, `error`

List lists all teams in accountID (GET /api/v1/accounts/{account_id}/teams).

```go
func (s *TeamsService) ListMembers(ctx context.Context, accountID, teamID int64) ([]Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `teamID int64`
- **Retornos:** `[]Agent`, `*Response`, `error`

ListMembers lists agents belonging to teamID
(GET /api/v1/accounts/{account_id}/teams/{team_id}/team_members).

```go
func (s *TeamsService) RemoveMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `teamID int64`, `userIDs []int64`
- **Retornos:** `*Response`, `error`

RemoveMembers removes agents from teamID
(DELETE /api/v1/accounts/{account_id}/teams/{team_id}/team_members).
WARNING: This destructive operation removes team memberships and is never
retried automatically on failure.

```go
func (s *TeamsService) Update(ctx context.Context, accountID, teamID int64, in TeamUpdate) (Team, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `teamID int64`, `in TeamUpdate`
- **Retornos:** `Team`, `*Response`, `error`

Update modifies teamID (PATCH /api/v1/accounts/{account_id}/teams/{team_id}).
This write operation is never retried automatically on failure.

```go
func (s *TeamsService) UpdateMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) ([]Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `teamID int64`, `userIDs []int64`
- **Retornos:** `[]Agent`, `*Response`, `error`

UpdateMembers replaces the agents belonging to teamID
(PATCH /api/v1/accounts/{account_id}/teams/{team_id}/team_members).
This write operation is never retried automatically on failure.

#### `type TemplateButtonParam` (struct)

```go
type TemplateButtonParam struct {
	// Type is the button parameter type (for example, "url" or "copy_code").
	Type string `json:"type,omitempty"`
	// Parameter is the dynamic parameter value for the button.
	Parameter string `json:"parameter,omitempty"`
}
```

TemplateButtonParam describes one interactive button parameter in a WhatsApp
template message.

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the button parameter type (for example, "url" or "copy_code").
- `Parameter` (`string`) — tag ``json:"parameter,omitempty"``: Parameter is the dynamic parameter value for the button.

#### `type TemplateHeaderParams` (struct)

```go
type TemplateHeaderParams struct {
	// MediaType is the media category ("image", "video", or "document").
	MediaType string `json:"media_type,omitempty"`
	// MediaURL is the publicly accessible media URL.
	MediaURL string `json:"media_url,omitempty"`
}
```

TemplateHeaderParams describes media header parameters for a WhatsApp
template message.

**Campos:**

- `MediaType` (`string`) — tag ``json:"media_type,omitempty"``: MediaType is the media category ("image", "video", or "document").
- `MediaURL` (`string`) — tag ``json:"media_url,omitempty"``: MediaURL is the publicly accessible media URL.

#### `type TemplateParams` (struct)

```go
type TemplateParams struct {
	// Name is the approved WhatsApp template name.
	Name string `json:"name"`
	// Category is the template category (for example, "UTILITY", "MARKETING").
	Category string `json:"category,omitempty"`
	// Language is the template BCP-47 language code (for example, "pt_BR").
	Language string `json:"language"`
	// Namespace is the optional WhatsApp template namespace.
	Namespace string `json:"namespace,omitempty"`
	// ContentMode optionally selects the template content rendering mode.
	ContentMode *string `json:"content_mode,omitempty"`
	// ProcessedParams holds variable values organized by template component.
	ProcessedParams *TemplateProcessedParams `json:"processed_params,omitempty"`
}
```

TemplateParams configures a WhatsApp template on [MessageCreate],
[ConversationInitialMessage], [CampaignCreate], and [CampaignUpdate].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the approved WhatsApp template name.
- `Category` (`string`) — tag ``json:"category,omitempty"``: Category is the template category (for example, "UTILITY", "MARKETING").
- `Language` (`string`) — tag ``json:"language"``: Language is the template BCP-47 language code (for example, "pt_BR").
- `Namespace` (`string`) — tag ``json:"namespace,omitempty"``: Namespace is the optional WhatsApp template namespace.
- `ContentMode` (`*string`) — tag ``json:"content_mode,omitempty"``: ContentMode optionally selects the template content rendering mode.
- `ProcessedParams` (`*TemplateProcessedParams`) — tag ``json:"processed_params,omitempty"``: ProcessedParams holds variable values organized by template component.

#### `type TemplateProcessedParams` (struct)

```go
type TemplateProcessedParams struct {
	// Body maps placeholder keys (for example, "1", "2") to string values.
	Body map[string]string `json:"body,omitempty"`
	// Header holds optional media header parameters.
	Header *TemplateHeaderParams `json:"header,omitempty"`
	// Buttons holds optional interactive button parameters.
	Buttons []TemplateButtonParam `json:"buttons,omitempty"`
	// Footer maps optional footer placeholder keys to string values.
	Footer map[string]string `json:"footer,omitempty"`
}
```

TemplateProcessedParams holds component variable values for a WhatsApp
template message or campaign.

**Campos:**

- `Body` (`map[string]string`) — tag ``json:"body,omitempty"``: Body maps placeholder keys (for example, "1", "2") to string values.
- `Header` (`*TemplateHeaderParams`) — tag ``json:"header,omitempty"``: Header holds optional media header parameters.
- `Buttons` (`[]TemplateButtonParam`) — tag ``json:"buttons,omitempty"``: Buttons holds optional interactive button parameters.
- `Footer` (`map[string]string`) — tag ``json:"footer,omitempty"``: Footer maps optional footer placeholder keys to string values.

#### `type Timestamp` (struct)

```go
type Timestamp struct {
	// Time is the parsed UTC timestamp value.
	Time time.Time
}
```

Timestamp wraps [time.Time] and tolerantly unmarshals both Unix epoch
timestamps (seconds as integer, float, or numeric string) and RFC 3339
strings returned across different Chatwoot API endpoints.

**Campos:**

- `Time` (`time.Time`): Time is the parsed UTC timestamp value.

**Construtores:**

```go
func NewTimestamp(t time.Time) Timestamp
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `Timestamp`

NewTimestamp returns a [Timestamp] wrapping t in UTC.

**Métodos:**

```go
func (t Timestamp) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether t represents the zero time instant.

```go
func (t Timestamp) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes t as an RFC 3339 string, or null when zero.

```go
func (t *Timestamp) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON parses a JSON number (Unix seconds), numeric string, or
RFC 3339 timestamp string into t. Null and empty strings yield the zero
value.

#### `type TypingStatus` (named)

```go
type TypingStatus string
```

TypingStatus identifies the typing indicator state for a conversation.

#### `type Webhook` (struct)

```go
type Webhook struct {
	// ID is the webhook identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the optional display name of the webhook.
	Name string `json:"name,omitempty"`
	// URL is the HTTPS endpoint receiving webhook deliveries.
	URL string `json:"url"`
	// Subscriptions lists subscribed [WebhookEventType] values.
	Subscriptions []WebhookEventType `json:"subscriptions,omitempty"`
	// Secret holds the signing secret when returned by the server.
	Secret Secret `json:"secret,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Webhook represents a Chatwoot webhook subscription.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the webhook identifier.
- `AccountID` (`int64`) — tag ``json:"account_id,omitempty"``: AccountID is the owning account identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the optional display name of the webhook.
- `URL` (`string`) — tag ``json:"url"``: URL is the HTTPS endpoint receiving webhook deliveries.
- `Subscriptions` (`[]WebhookEventType`) — tag ``json:"subscriptions,omitempty"``: Subscriptions lists subscribed [WebhookEventType] values.
- `Secret` (`Secret`) — tag ``json:"secret,omitzero"``: Secret holds the signing secret when returned by the server.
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

#### `type WebhookCreate` (struct)

```go
type WebhookCreate struct {
	// URL is the destination endpoint receiving webhook POST requests.
	URL string `json:"url"`
	// Name is an optional label for the webhook.
	Name *string `json:"name,omitempty"`
	// Subscriptions lists event types to subscribe to.
	Subscriptions []WebhookEventType `json:"subscriptions"`
}
```

WebhookCreate holds input fields for [WebhooksService.Create].

**Campos:**

- `URL` (`string`) — tag ``json:"url"``: URL is the destination endpoint receiving webhook POST requests.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is an optional label for the webhook.
- `Subscriptions` (`[]WebhookEventType`) — tag ``json:"subscriptions"``: Subscriptions lists event types to subscribe to.

#### `type WebhookEvent` (struct)

```go
type WebhookEvent struct {
	// Event is the Chatwoot webhook event name (for example, "message_created").
	Event WebhookEventType `json:"event"`
	// DeliveryID is extracted from the X-Chatwoot-Delivery header when present.
	DeliveryID string `json:"-"`
	// ID is the top-level resource identifier when present (for example, message ID).
	ID int64 `json:"id,omitempty"`
	// Content is the message text for message_* events.
	Content string `json:"content,omitempty"`
	// MessageType is the message direction for message_* events (tolerates int or string).
	MessageType MessageType `json:"message_type,omitempty"`
	// Private reports whether a message is a private internal note.
	Private bool `json:"private,omitempty"`
	// CreatedAt is the event or resource creation time when present.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// Account holds the raw account object included in the event payload.
	Account json.RawMessage `json:"account,omitempty"`
	// Conversation holds the raw conversation object included in the event payload.
	Conversation json.RawMessage `json:"conversation,omitempty"`
	// Inbox holds the raw inbox object included in the event payload.
	Inbox json.RawMessage `json:"inbox,omitempty"`
	// Sender holds the raw sender object included in the event payload.
	Sender json.RawMessage `json:"sender,omitempty"`
	// Raw holds a copy of the full verified JSON payload.
	Raw json.RawMessage `json:"-"`
}
```

WebhookEvent represents a verified Chatwoot webhook delivery. Common top-level
fields are decoded alongside the original Raw JSON payload so event-specific
attributes remain accessible.

**Campos:**

- `Event` (`WebhookEventType`) — tag ``json:"event"``: Event is the Chatwoot webhook event name (for example, "message_created").
- `DeliveryID` (`string`) — tag ``json:"-"``: DeliveryID is extracted from the X-Chatwoot-Delivery header when present.
- `ID` (`int64`) — tag ``json:"id,omitempty"``: ID is the top-level resource identifier when present (for example, message ID).
- `Content` (`string`) — tag ``json:"content,omitempty"``: Content is the message text for message_* events.
- `MessageType` (`MessageType`) — tag ``json:"message_type,omitempty"``: MessageType is the message direction for message_* events (tolerates int or string).
- `Private` (`bool`) — tag ``json:"private,omitempty"``: Private reports whether a message is a private internal note.
- `CreatedAt` (`Timestamp`) — tag ``json:"created_at,omitzero"``: CreatedAt is the event or resource creation time when present.
- `Account` (`json.RawMessage`) — tag ``json:"account,omitempty"``: Account holds the raw account object included in the event payload.
- `Conversation` (`json.RawMessage`) — tag ``json:"conversation,omitempty"``: Conversation holds the raw conversation object included in the event payload.
- `Inbox` (`json.RawMessage`) — tag ``json:"inbox,omitempty"``: Inbox holds the raw inbox object included in the event payload.
- `Sender` (`json.RawMessage`) — tag ``json:"sender,omitempty"``: Sender holds the raw sender object included in the event payload.
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw holds a copy of the full verified JSON payload.

**Construtores:**

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhook verifies payload with [VerifyWebhook] and decodes the verified
JSON body into a [WebhookEvent].

```go
func ReadAndParseWebhook(r io.Reader, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `r io.Reader`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ReadAndParseWebhook reads up to the configured maximum webhook body size
from r, verifies the signature, and decodes the event. It returns
[ErrWebhookPayloadTooLarge] if r contains more bytes than allowed.

#### `type WebhookEventType` (named)

```go
type WebhookEventType string
```

WebhookEventType identifies one of the webhook event types emitted by
Chatwoot. Unknown event types from newer Chatwoot versions are preserved.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures [VerifyWebhook], [ParseWebhook], and
[ReadAndParseWebhook].

**Construtores:**

```go
func WithWebhookClock(now func() time.Time) WebhookOption
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `WebhookOption`

WithWebhookClock injects a clock function used to validate webhook
timestamps.

```go
func WithWebhookHeaders(signatureHeader, timestampHeader string) WebhookOption
```

- **Parâmetros:** `signatureHeader string`, `timestampHeader string`
- **Retornos:** `WebhookOption`

WithWebhookHeaders overrides the signature and timestamp header names
inspected during verification. Empty names keep their defaults.

```go
func WithWebhookMaxBytes(n int64) WebhookOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `WebhookOption`

WithWebhookMaxBytes overrides the maximum webhook body size in bytes. A
non-positive value keeps [DefaultMaxWebhookBytes].

```go
func WithWebhookTolerance(d time.Duration) WebhookOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `WebhookOption`

WithWebhookTolerance overrides the default 5-minute replay tolerance. A
non-positive duration keeps [DefaultWebhookTolerance].

#### `type WebhookUpdate` (struct)

```go
type WebhookUpdate struct {
	// URL updates the destination endpoint.
	URL *string `json:"url,omitempty"`
	// Name updates the webhook display name.
	Name *string `json:"name,omitempty"`
	// Subscriptions replaces the subscribed event list.
	Subscriptions []WebhookEventType `json:"subscriptions,omitempty"`
}
```

WebhookUpdate holds partial update fields for [WebhooksService.Update].

**Campos:**

- `URL` (`*string`) — tag ``json:"url,omitempty"``: URL updates the destination endpoint.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name updates the webhook display name.
- `Subscriptions` (`[]WebhookEventType`) — tag ``json:"subscriptions,omitempty"``: Subscriptions replaces the subscribed event list.

#### `type WebhooksService` (struct)

```go
type WebhooksService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}
```

WebhooksService handles Application API webhook subscription endpoints
(/api/v1/accounts/{account_id}/webhooks).

**Métodos:**

```go
func (s *WebhooksService) Create(ctx context.Context, accountID int64, in WebhookCreate) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `in WebhookCreate`
- **Retornos:** `Webhook`, `*Response`, `error`

Create registers a new webhook in accountID (POST /api/v1/accounts/{account_id}/webhooks).
This write operation is never retried automatically on failure.

```go
func (s *WebhooksService) Delete(ctx context.Context, accountID, webhookID int64) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `webhookID int64`
- **Retornos:** `*Response`, `error`

Delete permanently removes webhookID
(DELETE /api/v1/accounts/{account_id}/webhooks/{webhook_id}).
WARNING: This destructive operation deletes the webhook subscription and is
never retried automatically on failure.

```go
func (s *WebhooksService) List(ctx context.Context, accountID int64) ([]Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`
- **Retornos:** `[]Webhook`, `*Response`, `error`

List lists all webhooks in accountID (GET /api/v1/accounts/{account_id}/webhooks).

```go
func (s *WebhooksService) Update(ctx context.Context, accountID, webhookID int64, in WebhookUpdate) (Webhook, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID int64`, `webhookID int64`, `in WebhookUpdate`
- **Retornos:** `Webhook`, `*Response`, `error`

Update modifies webhookID (PATCH /api/v1/accounts/{account_id}/webhooks/{webhook_id}).
This write operation is never retried automatically on failure.

#### `type WorkingHour` (struct)

```go
type WorkingHour struct {
	// DayOfWeek is the day index (0-6, where 0 is Sunday).
	DayOfWeek int `json:"day_of_week"`
	// ClosedAllDay reports whether the inbox is closed for the entire day.
	ClosedAllDay bool `json:"closed_all_day,omitempty"`
	// OpenAllDay reports whether the inbox is open for the entire day.
	OpenAllDay bool `json:"open_all_day,omitempty"`
	// OpenHour is the opening hour (0-23) when not open/closed all day.
	OpenHour *int `json:"open_hour,omitempty"`
	// OpenMinutes is the opening minute (0-59) when not open/closed all day.
	OpenMinutes *int `json:"open_minutes,omitempty"`
	// CloseHour is the closing hour (0-23) when not open/closed all day.
	CloseHour *int `json:"close_hour,omitempty"`
	// CloseMinutes is the closing minute (0-59) when not open/closed all day.
	CloseMinutes *int `json:"close_minutes,omitempty"`
}
```

WorkingHour represents one day's working hours configuration on an [Inbox]
or [PublicInbox].

**Campos:**

- `DayOfWeek` (`int`) — tag ``json:"day_of_week"``: DayOfWeek is the day index (0-6, where 0 is Sunday).
- `ClosedAllDay` (`bool`) — tag ``json:"closed_all_day,omitempty"``: ClosedAllDay reports whether the inbox is closed for the entire day.
- `OpenAllDay` (`bool`) — tag ``json:"open_all_day,omitempty"``: OpenAllDay reports whether the inbox is open for the entire day.
- `OpenHour` (`*int`) — tag ``json:"open_hour,omitempty"``: OpenHour is the opening hour (0-23) when not open/closed all day.
- `OpenMinutes` (`*int`) — tag ``json:"open_minutes,omitempty"``: OpenMinutes is the opening minute (0-59) when not open/closed all day.
- `CloseHour` (`*int`) — tag ``json:"close_hour,omitempty"``: CloseHour is the closing hour (0-23) when not open/closed all day.
- `CloseMinutes` (`*int`) — tag ``json:"close_minutes,omitempty"``: CloseMinutes is the closing minute (0-59) when not open/closed all day.

#### `type WriteResponseError` (struct)

```go
type WriteResponseError struct {
	// StatusCode is the 2xx HTTP status code returned by the server.
	StatusCode int
	// RequestID is the server request identifier when present.
	RequestID string
	// Err is the underlying read or JSON decode failure.
	Err error
}
```

WriteResponseError is returned when a write request (POST, PUT, PATCH,
DELETE) succeeded with a 2xx HTTP status, but reading or decoding its
response body failed. It matches [ErrWriteResponseUnreadable] via [errors.Is]
and preserves the underlying cause via [WriteResponseError.Unwrap].

**Campos:**

- `StatusCode` (`int`): StatusCode is the 2xx HTTP status code returned by the server.
- `RequestID` (`string`): RequestID is the server request identifier when present.
- `Err` (`error`): Err is the underlying read or JSON decode failure.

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

Is reports whether target matches [ErrWriteResponseUnreadable].

```go
func (e *WriteResponseError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the underlying read or decode error.

## Pacote `chatwoottest`

```go
import "github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
```

Package chatwoottest provides a strict in-memory fake Chatwoot server for
deterministic unit and contract testing without network access or real
credentials.

The fake server enforces Chatwoot API surface separation (Application,
Platform, and Client APIs), validates paths, HTTP methods, authentication
headers, and required request fields, and offers helpers for signing
Chatwoot webhooks and injecting transient errors.

### Constantes

- `DefaultAPIToken` = `"cw_app_test_token"`: DefaultAPIToken is the default Application API token accepted by [Server].
- `DefaultInboxIdentifier` = `"inbox_pub_test"`: DefaultInboxIdentifier is the default Client API inbox_identifier accepted by [Server].
- `DefaultPlatformToken` = `"cw_platform_test_token"`: DefaultPlatformToken is the default Platform API token accepted by [Server].

### Funções

```go
func SignWebhook(payload []byte, secret chatwoot.Secret, ts time.Time, deliveryID string) http.Header
```

- **Parâmetros:** `payload []byte`, `secret chatwoot.Secret`, `ts time.Time`, `deliveryID string`
- **Retornos:** `http.Header`

SignWebhook constructs HTTP headers containing a valid Chatwoot HMAC-SHA256
webhook signature ("X-Chatwoot-Signature: sha256=<hex>"), Unix timestamp
("X-Chatwoot-Timestamp"), and optional delivery ID ("X-Chatwoot-Delivery").

### Tipos

#### `type RecordedRequest` (struct)

```go
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the request URL path.
	Path string
	// Query is the raw URL query string.
	Query string
	// ContentType is the request Content-Type header.
	ContentType string
	// AuthScheme is "bearer", "api_key", or "" depending on the auth header sent.
	AuthScheme string
}
```

RecordedRequest captures a sanitized summary of an HTTP request received by
[Server].

**Campos:**

- `Method` (`string`): Method is the HTTP request method.
- `Path` (`string`): Path is the request URL path.
- `Query` (`string`): Query is the raw URL query string.
- `ContentType` (`string`): ContentType is the request Content-Type header.
- `AuthScheme` (`string`): AuthScheme is "bearer", "api_key", or "" depending on the auth header sent.

#### `type Server` (struct)

```go
type Server struct {
	// srv is the underlying httptest HTTP server.
	srv *httptest.Server
	// apiToken is the expected Application API token.
	apiToken string
	// platformToken is the expected Platform API token.
	platformToken string
	// inboxIdentifier is the expected Client API inbox_identifier.
	inboxIdentifier string

	// mu guards recorded requests and queued synthetic responses.
	mu sync.Mutex
	// requests records every request handled by the server.
	requests []RecordedRequest
	// queue holds one-shot synthetic responses consumed in FIFO order.
	queue []queuedResponse
}
```

Server is a strict in-memory fake Chatwoot API server supporting Application,
Client, and Platform APIs with surface-level credential isolation.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...ServerOption) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...ServerOption`
- **Retornos:** `*Server`

NewServer starts a strict in-memory fake Chatwoot server and registers
automatic cleanup with t.Cleanup.

**Métodos:**

```go
func (s *Server) Client(opts ...chatwoot.Option) (*chatwoot.Client, error)
```

- **Parâmetros:** `opts ...chatwoot.Option`
- **Retornos:** `*chatwoot.Client`, `error`

Client returns an Application API [*chatwoot.Client] pointed at s with
Bearer authentication using s's Application API token.

```go
func (s *Server) NextError(status int, message string)
```

- **Parâmetros:** `status int`, `message string`

NextError queues a one-shot JSON error response {"error": message}.

```go
func (s *Server) NextMultiError(status int, description string, items []chatwoot.ErrorItem)
```

- **Parâmetros:** `status int`, `description string`, `items []chatwoot.ErrorItem`

NextMultiError queues a one-shot Chatwoot validation error response with
description and errors[].

```go
func (s *Server) NextRateLimit(retryAfterSeconds int)
```

- **Parâmetros:** `retryAfterSeconds int`

NextRateLimit queues a one-shot 429 Too Many Requests response with
Retry-After and JSON retry_after matching Chatwoot's Rack::Attack responder.

```go
func (s *Server) PlatformClient(opts ...chatwoot.Option) (*chatwoot.PlatformClient, error)
```

- **Parâmetros:** `opts ...chatwoot.Option`
- **Retornos:** `*chatwoot.PlatformClient`, `error`

PlatformClient returns a Platform API [*chatwoot.PlatformClient] pointed at s
with Bearer authentication using s's Platform App token.

```go
func (s *Server) PublicClient(opts ...chatwoot.Option) (*chatwoot.PublicClient, error)
```

- **Parâmetros:** `opts ...chatwoot.Option`
- **Retornos:** `*chatwoot.PublicClient`, `error`

PublicClient returns a Client API [*chatwoot.PublicClient] pointed at s with
no credential headers.

```go
func (s *Server) Requests() []RecordedRequest
```

- **Retornos:** `[]RecordedRequest`

Requests returns a snapshot of all requests received by the server so far.

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server (for example, "http://127.0.0.1:xxxxx").

#### `type ServerOption` (named)

```go
type ServerOption func(*Server)
```

ServerOption configures a fake [Server] created by [NewServer].

**Construtores:**

```go
func WithAPIToken(token string) ServerOption
```

- **Parâmetros:** `token string`
- **Retornos:** `ServerOption`

WithAPIToken overrides the Application API token expected by [Server].

```go
func WithInboxIdentifier(id string) ServerOption
```

- **Parâmetros:** `id string`
- **Retornos:** `ServerOption`

WithInboxIdentifier overrides the Client API inbox_identifier accepted by [Server].

```go
func WithPlatformToken(token string) ServerOption
```

- **Parâmetros:** `token string`
- **Retornos:** `ServerOption`

WithPlatformToken overrides the Platform API token expected by [Server].

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/chatwoot/examples/basic"
```

Command basic demonstrates connecting to a self-hosted Chatwoot instance,
listing conversations, and sending a reply.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/chatwoot/examples/webhook"
```

Command webhook demonstrates verifying and handling Chatwoot webhook events
using X-Chatwoot-Signature and X-Chatwoot-Timestamp.

