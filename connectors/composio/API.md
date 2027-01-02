# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 4 pacote(s), 382 tipo(s), 33 função(ões), 387 método(s), 8 constante(s), 13 variável(is)

## Pacote `composio`

```go
import "github.com/promovaweb/go-sdk/connectors/composio"
```

Package composio provides a Go client for the Composio Platform
API v3.1 (https://backend.composio.dev/api/v3.1).

# Client and Authentication

Construct a [Client] with [NewClient] or [NewClientFromEnv]. Composio
Platform API v3.1 uses three distinct API key headers:

  - [WithAPIKey]: sends x-api-key on project-scoped routes.
  - [WithOrgAPIKey]: sends x-org-api-key on organization-scoped routes.
  - [WithUserAPIKey]: sends x-user-api-key on user-scoped routes.

Each key is attached only to routes whose OpenAPI specification accepts that
scheme. Presigned upload requests never send any Composio API key and never
include the presigned URL in errors or logs.

# Tool Execution

Use [ToolsService.Execute] to invoke any toolkit action. When the server
responds with HTTP 200 and successful=false, the SDK returns a
[*ToolExecutionError] distinguishing upstream provider failures
([ToolErrorSourceProvider] / [ErrProviderError]) from Composio platform
errors ([ToolErrorSourceComposio]).

# Retries and Safety

Only read-only requests (GET, HEAD, OPTIONS) are retried automatically or
allowed to follow same-origin redirects. Write, delete, and tool-execution
requests never retry automatically. If a write succeeds with HTTP 2xx but
the response body is unreadable, the client returns
[ErrWriteResponseUnreadable] so callers inspect state before retrying.

### Constantes

- `DefaultWebhookTolerance` = `5 * time.Minute`: DefaultWebhookTolerance is the default maximum age or future skew allowed for
- `HeaderAPIKey` = `"x-api-key"`: HeaderAPIKey is the HTTP header carrying the project API key.
- `HeaderOrgAPIKey` = `"x-org-api-key"`: HeaderOrgAPIKey is the HTTP header carrying the organization API key.
- `HeaderUserAPIKey` = `"x-user-api-key"`: HeaderUserAPIKey is the HTTP header carrying the user API key.
- `Version` = `"0.3.3"`: Version is the semantic version of the composio-sdk-go module.
- `WebhookHeaderID` = `"webhook-id"`: WebhookHeaderID is the Standard Webhooks header carrying the unique message ID.
- `WebhookHeaderSignature` = `"webhook-signature"`: WebhookHeaderSignature is the Standard Webhooks header carrying one or more
- `WebhookHeaderTimestamp` = `"webhook-timestamp"`: WebhookHeaderTimestamp is the Standard Webhooks header carrying the Unix

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrInvalidSignature`: ErrInvalidSignature is returned by [VerifyWebhook] and [ParseWebhook] when
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when no API key or
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrProviderError`: ErrProviderError matches any [*ToolExecutionError] whose failure originated
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrToolExecution`: ErrToolExecution matches any [*ToolExecutionError] returned when a tool
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable is returned when a write or side-effecting

### Funções

```go
func VerifyWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) error
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `error`

VerifyWebhook validates a Composio webhook delivery according to the Standard
Webhooks specification (HMAC-SHA256 over "<webhook-id>.<webhook-timestamp>.<payload>").

The signing secret may carry the Standard Webhooks "whsec_" prefix (whose
suffix is standard base64-encoded key material) or be raw secret bytes.
Multiple space-separated "v1,<base64>" signatures in webhook-signature are
supported for seamless key rotation. Comparison is performed in constant
time and timestamp replay tolerance is enforced.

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

APIError represents an HTTP error response returned by the Composio API.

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

#### `type AccountRefreshOptions` (struct)

```go
type AccountRefreshOptions struct {
	// RedirectURL sets the "redirect_url" query parameter.
	RedirectURL string
}
```

AccountRefreshOptions holds URL query filters for [ConnectedAccountsService.Refresh].

**Campos:**

- `RedirectURL` (`string`): RedirectURL sets the "redirect_url" query parameter.

#### `type AccountRefreshRequest` (struct)

```go
type AccountRefreshRequest struct {
	// RedirectURL: RedirectURL stores the "redirect_url" field value.
	RedirectURL string `json:"redirect_url,omitzero"`
}
```

AccountRefreshRequest carries JSON request parameters sent to the Composio API (redirect_url).

**Campos:**

- `RedirectURL` (`string`) — tag ``json:"redirect_url,omitzero"``: RedirectURL: RedirectURL stores the "redirect_url" field value.

#### `type AccountRefreshResponse` (struct)

```go
type AccountRefreshResponse struct {
	// ID: The unique identifier of the connected account.
	ID string `json:"id"`
	// RedirectURL: The URL to which the user should be redirected to complete the authentication process (null for auth schemes that do not require redirection).
	RedirectURL string `json:"redirect_url"`
	// Status: The current status of the connected account (e.g., active, pending, failed).
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AccountRefreshResponse holds structured response data returned by the Composio API (id, redirect_url, status).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier of the connected account.
- `RedirectURL` (`string`) — tag ``json:"redirect_url"``: RedirectURL: The URL to which the user should be redirected to complete the authentication process (null for auth schemes that do not require redirection).
- `Status` (`string`) — tag ``json:"status"``: Status: The current status of the connected account (e.g., active, pending, failed).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AccountRefreshResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AccountRefreshResponse, merging preserved Extra fields.

```go
func (v *AccountRefreshResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AccountRefreshResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AccountRevokeResponse` (struct)

```go
type AccountRevokeResponse struct {
	// ConnectedAccount: ConnectedAccount stores the "connected_account" field value.
	ConnectedAccount *AccountRevokeResponseConnectedAccount `json:"connected_account"`
	// RevokedTokens: Tokens revoked at the provider on this call.
	RevokedTokens []string `json:"revoked_tokens"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AccountRevokeResponse holds structured response data returned by the Composio API (connected_account, revoked_tokens).

**Campos:**

- `ConnectedAccount` (`*AccountRevokeResponseConnectedAccount`) — tag ``json:"connected_account"``: ConnectedAccount: ConnectedAccount stores the "connected_account" field value.
- `RevokedTokens` (`[]string`) — tag ``json:"revoked_tokens"``: RevokedTokens: Tokens revoked at the provider on this call.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AccountRevokeResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AccountRevokeResponse, merging preserved Extra fields.

```go
func (v *AccountRevokeResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AccountRevokeResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AccountRevokeResponseConnectedAccount` (struct)

```go
type AccountRevokeResponseConnectedAccount struct {
	// ID: The unique identifier of the connected account.
	ID string `json:"id"`
	// Status: The connection status after this call (REVOKED on success).
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AccountRevokeResponseConnectedAccount holds structured response data returned by the Composio API (id, status).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier of the connected account.
- `Status` (`string`) — tag ``json:"status"``: Status: The connection status after this call (REVOKED on success).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AccountRevokeResponseConnectedAccount) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AccountRevokeResponseConnectedAccount, merging preserved Extra fields.

```go
func (v *AccountRevokeResponseConnectedAccount) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AccountRevokeResponseConnectedAccount, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AccountStatusRequest` (struct)

```go
type AccountStatusRequest struct {
	// Enabled: Set to true to enable the account or false to disable it.
	Enabled bool `json:"enabled"`
}
```

AccountStatusRequest carries JSON request parameters sent to the Composio API (enabled).

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled: Set to true to enable the account or false to disable it.

#### `type ActiveTriggerListOptions` (struct)

```go
type ActiveTriggerListOptions struct {
	// UserIDs sets the "user_ids" query parameter.
	UserIDs []string
	// ConnectedAccountIDs sets the "connected_account_ids" query parameter.
	ConnectedAccountIDs []string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs []string
	// TriggerIDs sets the "trigger_ids" query parameter.
	TriggerIDs []string
	// TriggerNames sets the "trigger_names" query parameter.
	TriggerNames []string
	// ConnectedAccountIDsAlt sets the "connectedAccountIds" query parameter.
	ConnectedAccountIDsAlt []string
	// AuthConfigIDsAlt sets the "authConfigIds" query parameter.
	AuthConfigIDsAlt []string
	// TriggerIDsAlt sets the "triggerIds" query parameter.
	TriggerIDsAlt []string
	// ShowDisabled sets the "show_disabled" query parameter.
	ShowDisabled *bool
	// TriggerNamesAlt sets the "triggerNames" query parameter.
	TriggerNamesAlt []string
	// ShowDisabledAlt sets the "showDisabled" query parameter.
	ShowDisabledAlt *bool
	// DeprecatedConnectedAccountUUIDs sets the "deprecatedConnectedAccountUuids" query parameter.
	DeprecatedConnectedAccountUUIDs []string
	// DeprecatedAuthConfigUUIDs sets the "deprecatedAuthConfigUuids" query parameter.
	DeprecatedAuthConfigUUIDs []string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

ActiveTriggerListOptions holds URL query filters for [TriggersService.ListActive].

**Campos:**

- `UserIDs` (`[]string`): UserIDs sets the "user_ids" query parameter.
- `ConnectedAccountIDs` (`[]string`): ConnectedAccountIDs sets the "connected_account_ids" query parameter.
- `AuthConfigIDs` (`[]string`): AuthConfigIDs sets the "auth_config_ids" query parameter.
- `TriggerIDs` (`[]string`): TriggerIDs sets the "trigger_ids" query parameter.
- `TriggerNames` (`[]string`): TriggerNames sets the "trigger_names" query parameter.
- `ConnectedAccountIDsAlt` (`[]string`): ConnectedAccountIDsAlt sets the "connectedAccountIds" query parameter.
- `AuthConfigIDsAlt` (`[]string`): AuthConfigIDsAlt sets the "authConfigIds" query parameter.
- `TriggerIDsAlt` (`[]string`): TriggerIDsAlt sets the "triggerIds" query parameter.
- `ShowDisabled` (`*bool`): ShowDisabled sets the "show_disabled" query parameter.
- `TriggerNamesAlt` (`[]string`): TriggerNamesAlt sets the "triggerNames" query parameter.
- `ShowDisabledAlt` (`*bool`): ShowDisabledAlt sets the "showDisabled" query parameter.
- `DeprecatedConnectedAccountUUIDs` (`[]string`): DeprecatedConnectedAccountUUIDs sets the "deprecatedConnectedAccountUuids" query parameter.
- `DeprecatedAuthConfigUUIDs` (`[]string`): DeprecatedAuthConfigUUIDs sets the "deprecatedAuthConfigUuids" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type AuthConfig` (struct)

```go
type AuthConfig struct {
	// AuthScheme: The authentication scheme used (e.g., OAuth2, API Key, etc.).
	AuthScheme string `json:"auth_scheme,omitzero"`
	// CreatedAt: ISO 8601 date-time when the auth config was created.
	CreatedAt string `json:"created_at,omitzero"`
	// CreatedBy: The identifier of the user who created the auth config.
	CreatedBy string `json:"created_by,omitzero"`
	// Credentials: The authentication credentials (tokens, keys, etc.) - may be partially hidden for security.
	Credentials json.RawMessage `json:"credentials,omitzero"`
	// ExpectedInputFields: Fields expected during connection initialization.
	ExpectedInputFields []AuthConfigSummaryExpectedInputFieldsItem `json:"expected_input_fields,omitzero"`
	// ID: The unique ID of the authentication configuration.
	ID string `json:"id"`
	// IsComposioManaged: Whether this authentication configuration is managed by Composio or the user.
	IsComposioManaged bool `json:"is_composio_managed,omitzero"`
	// IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
	IsEnabledForToolRouter bool `json:"is_enabled_for_tool_router,omitzero"`
	// KeyringRouted: [EXPERIMENTAL] Whether the auth config is bound to a keyring encryption key, customer-hosted or Composio-operated.
	KeyringRouted bool `json:"keyring_routed"`
	// LastUpdatedAt: ISO 8601 date-time when the auth config was last updated.
	LastUpdatedAt string `json:"last_updated_at,omitzero"`
	// ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
	ManagedAppID string `json:"managed_app_id"`
	// Name: The display name of the authentication configuration.
	Name string `json:"name"`
	// NoOfConnections: The number of active connections using this auth config.
	NoOfConnections float64 `json:"no_of_connections"`
	// ProxyConfig: ProxyConfig stores the "proxy_config" field value.
	ProxyConfig *AuthConfigSummaryProxyConfig `json:"proxy_config,omitzero"`
	// RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
	SharedConnectionFields json.RawMessage `json:"shared_connection_fields,omitzero"`
	// SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
	SharedCredentials json.RawMessage `json:"shared_credentials,omitzero"`
	// Status: Current status of the authentication configuration.
	Status string `json:"status"`
	// ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
	ToolAccessConfig *AuthConfigSummaryToolAccessConfig `json:"tool_access_config"`
	// Toolkit: Information about the associated integration.
	Toolkit *AuthConfigSummaryToolkit `json:"toolkit"`
	// Type: The type of the authentication configuration (custom or default).
	Type string `json:"type"`
	// UUID: The UUID of the authentication configuration (for backward compatibility).
	UUID string `json:"uuid"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuthConfig holds structured response data returned by the Composio API (auth_scheme, created_at, created_by, credentials, and more).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme,omitzero"``: AuthScheme: The authentication scheme used (e.g., OAuth2, API Key, etc.).
- `CreatedAt` (`string`) — tag ``json:"created_at,omitzero"``: CreatedAt: ISO 8601 date-time when the auth config was created.
- `CreatedBy` (`string`) — tag ``json:"created_by,omitzero"``: CreatedBy: The identifier of the user who created the auth config.
- `Credentials` (`json.RawMessage`) — tag ``json:"credentials,omitzero"``: Credentials: The authentication credentials (tokens, keys, etc.) - may be partially hidden for security.
- `ExpectedInputFields` (`[]AuthConfigSummaryExpectedInputFieldsItem`) — tag ``json:"expected_input_fields,omitzero"``: ExpectedInputFields: Fields expected during connection initialization.
- `ID` (`string`) — tag ``json:"id"``: ID: The unique ID of the authentication configuration.
- `IsComposioManaged` (`bool`) — tag ``json:"is_composio_managed,omitzero"``: IsComposioManaged: Whether this authentication configuration is managed by Composio or the user.
- `IsEnabledForToolRouter` (`bool`) — tag ``json:"is_enabled_for_tool_router,omitzero"``: IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
- `KeyringRouted` (`bool`) — tag ``json:"keyring_routed"``: KeyringRouted: [EXPERIMENTAL] Whether the auth config is bound to a keyring encryption key, customer-hosted or Composio-operated.
- `LastUpdatedAt` (`string`) — tag ``json:"last_updated_at,omitzero"``: LastUpdatedAt: ISO 8601 date-time when the auth config was last updated.
- `ManagedAppID` (`string`) — tag ``json:"managed_app_id"``: ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
- `Name` (`string`) — tag ``json:"name"``: Name: The display name of the authentication configuration.
- `NoOfConnections` (`float64`) — tag ``json:"no_of_connections"``: NoOfConnections: The number of active connections using this auth config.
- `ProxyConfig` (`*AuthConfigSummaryProxyConfig`) — tag ``json:"proxy_config,omitzero"``: ProxyConfig: ProxyConfig stores the "proxy_config" field value.
- `RestrictToFollowingTools` (`[]string`) — tag ``json:"restrict_to_following_tools,omitzero"``: RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
- `SharedConnectionFields` (`json.RawMessage`) — tag ``json:"shared_connection_fields,omitzero"``: SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
- `SharedCredentials` (`json.RawMessage`) — tag ``json:"shared_credentials,omitzero"``: SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
- `Status` (`string`) — tag ``json:"status"``: Status: Current status of the authentication configuration.
- `ToolAccessConfig` (`*AuthConfigSummaryToolAccessConfig`) — tag ``json:"tool_access_config"``: ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
- `Toolkit` (`*AuthConfigSummaryToolkit`) — tag ``json:"toolkit"``: Toolkit: Information about the associated integration.
- `Type` (`string`) — tag ``json:"type"``: Type: The type of the authentication configuration (custom or default).
- `UUID` (`string`) — tag ``json:"uuid"``: UUID: The UUID of the authentication configuration (for backward compatibility).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AuthConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthConfig, merging preserved Extra fields.

```go
func (v *AuthConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AuthConfig, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AuthConfigCreateRequest` (struct)

```go
type AuthConfigCreateRequest struct {
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *AuthConfigCreateRequestAuthConfig `json:"auth_config,omitzero"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *AuthConfigCreateRequestToolkit `json:"toolkit"`
}
```

AuthConfigCreateRequest carries JSON request parameters sent to the Composio API (auth_config, toolkit).

**Campos:**

- `AuthConfig` (`*AuthConfigCreateRequestAuthConfig`) — tag ``json:"auth_config,omitzero"``: AuthConfig: AuthConfig stores the "auth_config" field value.
- `Toolkit` (`*AuthConfigCreateRequestToolkit`) — tag ``json:"toolkit"``: Toolkit: Toolkit stores the "toolkit" field value.

#### `type AuthConfigCreateRequestAccessConfig` (struct)

```go
type AuthConfigCreateRequestAccessConfig struct {
	// ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).
	ToolsForConnectedAccountCreation []string `json:"tools_for_connected_account_creation,omitzero"`
}
```

AuthConfigCreateRequestAccessConfig carries JSON request parameters sent to the Composio API (tools_for_connected_account_creation).

**Campos:**

- `ToolsForConnectedAccountCreation` (`[]string`) — tag ``json:"tools_for_connected_account_creation,omitzero"``: ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).

#### `type AuthConfigCreateRequestAuthConfig` (struct)

```go
type AuthConfigCreateRequestAuthConfig struct {
	// AuthScheme: AuthScheme stores the "authScheme" field value.
	AuthScheme string `json:"authScheme"`
	// Credentials: Credentials stores the "credentials" field value.
	Credentials *AuthConfigCreateRequestAuthConfigCredentials `json:"credentials,omitzero"`
	// IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
	IsEnabledForToolRouter *bool `json:"is_enabled_for_tool_router,omitzero"`
	// ManagedAppID: The Composio-managed app to use, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Omit to use the toolkit's.
	ManagedAppID string `json:"managed_app_id,omitzero"`
	// Name: The name of the integration.
	Name string `json:"name,omitzero"`
	// ProxyConfig: ProxyConfig stores the "proxy_config" field value.
	ProxyConfig *AuthConfigCreateRequestAuthConfigProxyConfig `json:"proxy_config,omitzero"`
	// RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// SealedCredentials: [EXPERIMENTAL] Client-sealed secret fields to redeem through the organization keyring instance (GET /api/v3.1/keyring/transfer_keys). The.
	SealedCredentials json.RawMessage `json:"sealed_credentials,omitzero"`
	// SharedConnectionFields: Connection field values inherited by every connected account created under this auth config (for example a region or subdomain).
	SharedConnectionFields json.RawMessage `json:"shared_connection_fields,omitzero"`
	// SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
	SharedCredentials json.RawMessage `json:"shared_credentials,omitzero"`
	// ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
	ToolAccessConfig *AuthConfigCreateRequestAccessConfig `json:"tool_access_config,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}
```

AuthConfigCreateRequestAuthConfig carries JSON request parameters sent to the Composio API (authScheme, credentials, is_enabled_for_tool_router, managed_app_id, and more).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"authScheme"``: AuthScheme: AuthScheme stores the "authScheme" field value.
- `Credentials` (`*AuthConfigCreateRequestAuthConfigCredentials`) — tag ``json:"credentials,omitzero"``: Credentials: Credentials stores the "credentials" field value.
- `IsEnabledForToolRouter` (`*bool`) — tag ``json:"is_enabled_for_tool_router,omitzero"``: IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
- `ManagedAppID` (`string`) — tag ``json:"managed_app_id,omitzero"``: ManagedAppID: The Composio-managed app to use, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Omit to use the toolkit's.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The name of the integration.
- `ProxyConfig` (`*AuthConfigCreateRequestAuthConfigProxyConfig`) — tag ``json:"proxy_config,omitzero"``: ProxyConfig: ProxyConfig stores the "proxy_config" field value.
- `RestrictToFollowingTools` (`[]string`) — tag ``json:"restrict_to_following_tools,omitzero"``: RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
- `SealedCredentials` (`json.RawMessage`) — tag ``json:"sealed_credentials,omitzero"``: SealedCredentials: [EXPERIMENTAL] Client-sealed secret fields to redeem through the organization keyring instance (GET /api/v3.1/keyring/transfer_keys). The.
- `SharedConnectionFields` (`json.RawMessage`) — tag ``json:"shared_connection_fields,omitzero"``: SharedConnectionFields: Connection field values inherited by every connected account created under this auth config (for example a region or subdomain).
- `SharedCredentials` (`json.RawMessage`) — tag ``json:"shared_credentials,omitzero"``: SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
- `ToolAccessConfig` (`*AuthConfigCreateRequestAccessConfig`) — tag ``json:"tool_access_config,omitzero"``: ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
- `Type` (`string`) — tag ``json:"type"``: Type: Type stores the "type" field value.

#### `type AuthConfigCreateRequestAuthConfigCredentials` (struct)

```go
type AuthConfigCreateRequestAuthConfigCredentials struct {
	// Scopes: OAuth scopes requested for the managed auth config.
	Scopes json.RawMessage `json:"scopes,omitzero"`
	// UserScopes: OAuth user-token scopes requested for the managed auth config.
	UserScopes json.RawMessage `json:"user_scopes,omitzero"`
}
```

AuthConfigCreateRequestAuthConfigCredentials carries JSON request parameters sent to the Composio API (scopes, user_scopes).

**Campos:**

- `Scopes` (`json.RawMessage`) — tag ``json:"scopes,omitzero"``: Scopes: OAuth scopes requested for the managed auth config.
- `UserScopes` (`json.RawMessage`) — tag ``json:"user_scopes,omitzero"``: UserScopes: OAuth user-token scopes requested for the managed auth config.

#### `type AuthConfigCreateRequestAuthConfigProxyConfig` (struct)

```go
type AuthConfigCreateRequestAuthConfigProxyConfig struct {
	// ProxyAuthKey: The auth key for the auth proxy.
	ProxyAuthKey Secret `json:"proxy_auth_key,omitzero"`
	// ProxyURL: The url of the auth proxy.
	ProxyURL string `json:"proxy_url"`
}
```

AuthConfigCreateRequestAuthConfigProxyConfig carries JSON request parameters sent to the Composio API (proxy_auth_key, proxy_url).

**Campos:**

- `ProxyAuthKey` (`Secret`) — tag ``json:"proxy_auth_key,omitzero"``: ProxyAuthKey: The auth key for the auth proxy.
- `ProxyURL` (`string`) — tag ``json:"proxy_url"``: ProxyURL: The url of the auth proxy.

#### `type AuthConfigCreateRequestToolkit` (struct)

```go
type AuthConfigCreateRequestToolkit struct {
	// Slug: Toolkit slug to create auth config for.
	Slug string `json:"slug"`
}
```

AuthConfigCreateRequestToolkit carries JSON request parameters sent to the Composio API (slug).

**Campos:**

- `Slug` (`string`) — tag ``json:"slug"``: Slug: Toolkit slug to create auth config for.

#### `type AuthConfigCreateResponse` (struct)

```go
type AuthConfigCreateResponse struct {
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *AuthConfigCreateResponseAuthConfig `json:"auth_config"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *AuthConfigCreateResponseToolkit `json:"toolkit"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuthConfigCreateResponse holds structured response data returned by the Composio API (auth_config, toolkit).

**Campos:**

- `AuthConfig` (`*AuthConfigCreateResponseAuthConfig`) — tag ``json:"auth_config"``: AuthConfig: AuthConfig stores the "auth_config" field value.
- `Toolkit` (`*AuthConfigCreateResponseToolkit`) — tag ``json:"toolkit"``: Toolkit: Toolkit stores the "toolkit" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AuthConfigCreateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthConfigCreateResponse, merging preserved Extra fields.

```go
func (v *AuthConfigCreateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AuthConfigCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AuthConfigCreateResponseAuthConfig` (struct)

```go
type AuthConfigCreateResponseAuthConfig struct {
	// AuthScheme: The authentication mode of the toolkit.
	AuthScheme string `json:"auth_scheme"`
	// ID: The auth config id of the toolkit (must be a valid auth config id).
	ID string `json:"id"`
	// IsComposioManaged: Whether the auth config is managed by Composio.
	IsComposioManaged bool `json:"is_composio_managed"`
	// ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
	ManagedAppID string `json:"managed_app_id"`
	// RestrictToFollowingTools: The tools that the user can use with the auth config.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuthConfigCreateResponseAuthConfig holds structured response data returned by the Composio API (auth_scheme, id, is_composio_managed, managed_app_id, and more).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme"``: AuthScheme: The authentication mode of the toolkit.
- `ID` (`string`) — tag ``json:"id"``: ID: The auth config id of the toolkit (must be a valid auth config id).
- `IsComposioManaged` (`bool`) — tag ``json:"is_composio_managed"``: IsComposioManaged: Whether the auth config is managed by Composio.
- `ManagedAppID` (`string`) — tag ``json:"managed_app_id"``: ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
- `RestrictToFollowingTools` (`[]string`) — tag ``json:"restrict_to_following_tools,omitzero"``: RestrictToFollowingTools: The tools that the user can use with the auth config.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AuthConfigCreateResponseAuthConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthConfigCreateResponseAuthConfig, merging preserved Extra fields.

```go
func (v *AuthConfigCreateResponseAuthConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AuthConfigCreateResponseAuthConfig, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AuthConfigCreateResponseToolkit` (struct)

```go
type AuthConfigCreateResponseToolkit struct {
	// Slug: The unique key of the toolkit.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuthConfigCreateResponseToolkit holds structured response data returned by the Composio API (slug).

**Campos:**

- `Slug` (`string`) — tag ``json:"slug"``: Slug: The unique key of the toolkit.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AuthConfigCreateResponseToolkit) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthConfigCreateResponseToolkit, merging preserved Extra fields.

```go
func (v *AuthConfigCreateResponseToolkit) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AuthConfigCreateResponseToolkit, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AuthConfigDeleteOptions` (struct)

```go
type AuthConfigDeleteOptions struct {
	// RevokeOnDelete sets the "revoke_on_delete" query parameter.
	RevokeOnDelete *bool
}
```

AuthConfigDeleteOptions holds URL query filters for [AuthConfigsService.Delete].

**Campos:**

- `RevokeOnDelete` (`*bool`): RevokeOnDelete sets the "revoke_on_delete" query parameter.

#### `type AuthConfigDeleteResponse` (struct)

```go
type AuthConfigDeleteResponse struct {
	// Message: A human-readable result message.
	Message string `json:"message"`
	// RevokeJobID: Identifier of the background revoke job started for this delete.
	RevokeJobID string `json:"revoke_job_id,omitzero"`
	// Success: Whether the auth config was deleted.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuthConfigDeleteResponse holds structured response data returned by the Composio API (message, revoke_job_id, success).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: A human-readable result message.
- `RevokeJobID` (`string`) — tag ``json:"revoke_job_id,omitzero"``: RevokeJobID: Identifier of the background revoke job started for this delete.
- `Success` (`bool`) — tag ``json:"success"``: Success: Whether the auth config was deleted.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AuthConfigDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthConfigDeleteResponse, merging preserved Extra fields.

```go
func (v *AuthConfigDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AuthConfigDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AuthConfigListOptions` (struct)

```go
type AuthConfigListOptions struct {
	// IsComposioManaged sets the "is_composio_managed" query parameter.
	IsComposioManaged string
	// ToolkitSlug sets the "toolkit_slug" query parameter.
	ToolkitSlug string
	// DeprecatedAppID sets the "deprecated_app_id" query parameter.
	DeprecatedAppID string
	// DeprecatedStatus sets the "deprecated_status" query parameter.
	DeprecatedStatus string
	// ShowDisabled sets the "show_disabled" query parameter.
	ShowDisabled *bool
	// Search sets the "search" query parameter.
	Search string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

AuthConfigListOptions holds URL query filters for [AuthConfigsService.List].

**Campos:**

- `IsComposioManaged` (`string`): IsComposioManaged sets the "is_composio_managed" query parameter.
- `ToolkitSlug` (`string`): ToolkitSlug sets the "toolkit_slug" query parameter.
- `DeprecatedAppID` (`string`): DeprecatedAppID sets the "deprecated_app_id" query parameter.
- `DeprecatedStatus` (`string`): DeprecatedStatus sets the "deprecated_status" query parameter.
- `ShowDisabled` (`*bool`): ShowDisabled sets the "show_disabled" query parameter.
- `Search` (`string`): Search sets the "search" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type AuthConfigSummary` (struct)

```go
type AuthConfigSummary struct {
	// AuthScheme: The authentication scheme used (e.g., OAuth2, API Key, etc.).
	AuthScheme string `json:"auth_scheme,omitzero"`
	// CreatedAt: ISO 8601 date-time when the auth config was created.
	CreatedAt string `json:"created_at,omitzero"`
	// CreatedBy: The identifier of the user who created the auth config.
	CreatedBy string `json:"created_by,omitzero"`
	// Credentials: The authentication credentials (tokens, keys, etc.) - may be partially hidden for security.
	Credentials json.RawMessage `json:"credentials,omitzero"`
	// ExpectedInputFields: Fields expected during connection initialization.
	ExpectedInputFields []AuthConfigSummaryExpectedInputFieldsItem `json:"expected_input_fields,omitzero"`
	// ID: The unique ID of the authentication configuration.
	ID string `json:"id"`
	// IsComposioManaged: Whether this authentication configuration is managed by Composio or the user.
	IsComposioManaged bool `json:"is_composio_managed,omitzero"`
	// IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
	IsEnabledForToolRouter bool `json:"is_enabled_for_tool_router,omitzero"`
	// LastUpdatedAt: ISO 8601 date-time when the auth config was last updated.
	LastUpdatedAt string `json:"last_updated_at,omitzero"`
	// ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
	ManagedAppID string `json:"managed_app_id"`
	// Name: The display name of the authentication configuration.
	Name string `json:"name"`
	// NoOfConnections: The number of active connections using this auth config.
	NoOfConnections float64 `json:"no_of_connections"`
	// ProxyConfig: ProxyConfig stores the "proxy_config" field value.
	ProxyConfig *AuthConfigSummaryProxyConfig `json:"proxy_config,omitzero"`
	// RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
	SharedConnectionFields json.RawMessage `json:"shared_connection_fields,omitzero"`
	// SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
	SharedCredentials json.RawMessage `json:"shared_credentials,omitzero"`
	// Status: Current status of the authentication configuration.
	Status string `json:"status"`
	// ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
	ToolAccessConfig *AuthConfigSummaryToolAccessConfig `json:"tool_access_config"`
	// Toolkit: Information about the associated integration.
	Toolkit *AuthConfigSummaryToolkit `json:"toolkit"`
	// Type: The type of the authentication configuration (custom or default).
	Type string `json:"type"`
	// UUID: The UUID of the authentication configuration (for backward compatibility).
	UUID string `json:"uuid"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuthConfigSummary holds structured response data returned by the Composio API (auth_scheme, created_at, created_by, credentials, and more).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme,omitzero"``: AuthScheme: The authentication scheme used (e.g., OAuth2, API Key, etc.).
- `CreatedAt` (`string`) — tag ``json:"created_at,omitzero"``: CreatedAt: ISO 8601 date-time when the auth config was created.
- `CreatedBy` (`string`) — tag ``json:"created_by,omitzero"``: CreatedBy: The identifier of the user who created the auth config.
- `Credentials` (`json.RawMessage`) — tag ``json:"credentials,omitzero"``: Credentials: The authentication credentials (tokens, keys, etc.) - may be partially hidden for security.
- `ExpectedInputFields` (`[]AuthConfigSummaryExpectedInputFieldsItem`) — tag ``json:"expected_input_fields,omitzero"``: ExpectedInputFields: Fields expected during connection initialization.
- `ID` (`string`) — tag ``json:"id"``: ID: The unique ID of the authentication configuration.
- `IsComposioManaged` (`bool`) — tag ``json:"is_composio_managed,omitzero"``: IsComposioManaged: Whether this authentication configuration is managed by Composio or the user.
- `IsEnabledForToolRouter` (`bool`) — tag ``json:"is_enabled_for_tool_router,omitzero"``: IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
- `LastUpdatedAt` (`string`) — tag ``json:"last_updated_at,omitzero"``: LastUpdatedAt: ISO 8601 date-time when the auth config was last updated.
- `ManagedAppID` (`string`) — tag ``json:"managed_app_id"``: ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
- `Name` (`string`) — tag ``json:"name"``: Name: The display name of the authentication configuration.
- `NoOfConnections` (`float64`) — tag ``json:"no_of_connections"``: NoOfConnections: The number of active connections using this auth config.
- `ProxyConfig` (`*AuthConfigSummaryProxyConfig`) — tag ``json:"proxy_config,omitzero"``: ProxyConfig: ProxyConfig stores the "proxy_config" field value.
- `RestrictToFollowingTools` (`[]string`) — tag ``json:"restrict_to_following_tools,omitzero"``: RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
- `SharedConnectionFields` (`json.RawMessage`) — tag ``json:"shared_connection_fields,omitzero"``: SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
- `SharedCredentials` (`json.RawMessage`) — tag ``json:"shared_credentials,omitzero"``: SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
- `Status` (`string`) — tag ``json:"status"``: Status: Current status of the authentication configuration.
- `ToolAccessConfig` (`*AuthConfigSummaryToolAccessConfig`) — tag ``json:"tool_access_config"``: ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
- `Toolkit` (`*AuthConfigSummaryToolkit`) — tag ``json:"toolkit"``: Toolkit: Information about the associated integration.
- `Type` (`string`) — tag ``json:"type"``: Type: The type of the authentication configuration (custom or default).
- `UUID` (`string`) — tag ``json:"uuid"``: UUID: The UUID of the authentication configuration (for backward compatibility).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AuthConfigSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthConfigSummary, merging preserved Extra fields.

```go
func (v *AuthConfigSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AuthConfigSummary, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AuthConfigSummaryExpectedInputFieldsItem` (struct)

```go
type AuthConfigSummaryExpectedInputFieldsItem struct {
	// Default: Default stores the "default" field value.
	Default string `json:"default,omitzero"`
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName"`
	// IsAvailableAsSharedCredentials: IsAvailableAsSharedCredentials stores the "is_available_as_shared_credentials" field value.
	IsAvailableAsSharedCredentials bool `json:"is_available_as_shared_credentials,omitzero"`
	// IsSecret: Whether this field holds a secret/credential value.
	IsSecret bool `json:"is_secret,omitzero"`
	// LegacyTemplateName: LegacyTemplateName stores the "legacy_template_name" field value.
	LegacyTemplateName string `json:"legacy_template_name,omitzero"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// Required: Required stores the "required" field value.
	Required bool `json:"required"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
	// UserVisible: Whether this field is shown to the end user in the hosted connect flow.
	UserVisible bool `json:"user_visible"`
}
```

AuthConfigSummaryExpectedInputFieldsItem holds structured response data returned by the Composio API (default, description, displayName, is_available_as_shared_credentials, and more).

**Campos:**

- `Default` (`string`) — tag ``json:"default,omitzero"``: Default: Default stores the "default" field value.
- `Description` (`string`) — tag ``json:"description"``: Description: Description stores the "description" field value.
- `DisplayName` (`string`) — tag ``json:"displayName"``: DisplayName: DisplayName stores the "displayName" field value.
- `IsAvailableAsSharedCredentials` (`bool`) — tag ``json:"is_available_as_shared_credentials,omitzero"``: IsAvailableAsSharedCredentials: IsAvailableAsSharedCredentials stores the "is_available_as_shared_credentials" field value.
- `IsSecret` (`bool`) — tag ``json:"is_secret,omitzero"``: IsSecret: Whether this field holds a secret/credential value.
- `LegacyTemplateName` (`string`) — tag ``json:"legacy_template_name,omitzero"``: LegacyTemplateName: LegacyTemplateName stores the "legacy_template_name" field value.
- `Name` (`string`) — tag ``json:"name"``: Name: Name stores the "name" field value.
- `Required` (`bool`) — tag ``json:"required"``: Required: Required stores the "required" field value.
- `Type` (`string`) — tag ``json:"type"``: Type: Type stores the "type" field value.
- `UserVisible` (`bool`) — tag ``json:"user_visible"``: UserVisible: Whether this field is shown to the end user in the hosted connect flow.

#### `type AuthConfigSummaryProxyConfig` (struct)

```go
type AuthConfigSummaryProxyConfig struct {
	// ProxyAuthKey: The auth key for the auth proxy.
	ProxyAuthKey Secret `json:"proxy_auth_key,omitzero"`
	// ProxyURL: The url of the auth proxy.
	ProxyURL string `json:"proxy_url"`
}
```

AuthConfigSummaryProxyConfig holds structured response data returned by the Composio API (proxy_auth_key, proxy_url).

**Campos:**

- `ProxyAuthKey` (`Secret`) — tag ``json:"proxy_auth_key,omitzero"``: ProxyAuthKey: The auth key for the auth proxy.
- `ProxyURL` (`string`) — tag ``json:"proxy_url"``: ProxyURL: The url of the auth proxy.

#### `type AuthConfigSummaryToolAccessConfig` (struct)

```go
type AuthConfigSummaryToolAccessConfig struct {
	// ToolsAvailableForExecution: The actions that the user can perform on the auth config.
	ToolsAvailableForExecution []string `json:"tools_available_for_execution,omitzero"`
	// ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).
	ToolsForConnectedAccountCreation []string `json:"tools_for_connected_account_creation,omitzero"`
}
```

AuthConfigSummaryToolAccessConfig holds structured response data returned by the Composio API (tools_available_for_execution, tools_for_connected_account_creation).

**Campos:**

- `ToolsAvailableForExecution` (`[]string`) — tag ``json:"tools_available_for_execution,omitzero"``: ToolsAvailableForExecution: The actions that the user can perform on the auth config.
- `ToolsForConnectedAccountCreation` (`[]string`) — tag ``json:"tools_for_connected_account_creation,omitzero"``: ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).

#### `type AuthConfigSummaryToolkit` (struct)

```go
type AuthConfigSummaryToolkit struct {
	// AuthGuideURL: URL to a guide page with authentication setup instructions.
	AuthGuideURL string `json:"auth_guide_url,omitzero"`
	// AuthHintURL: URL to a page where users can obtain or configure credentials.
	AuthHintURL string `json:"auth_hint_url,omitzero"`
	// Logo: The URL to the integration app's logo image.
	Logo string `json:"logo"`
	// Slug: The unique identifier of the integration app.
	Slug string `json:"slug"`
}
```

AuthConfigSummaryToolkit holds structured response data returned by the Composio API (auth_guide_url, auth_hint_url, logo, slug).

**Campos:**

- `AuthGuideURL` (`string`) — tag ``json:"auth_guide_url,omitzero"``: AuthGuideURL: URL to a guide page with authentication setup instructions.
- `AuthHintURL` (`string`) — tag ``json:"auth_hint_url,omitzero"``: AuthHintURL: URL to a page where users can obtain or configure credentials.
- `Logo` (`string`) — tag ``json:"logo"``: Logo: The URL to the integration app's logo image.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: The unique identifier of the integration app.

#### `type AuthConfigUpdateRequest` (struct)

```go
type AuthConfigUpdateRequest struct {
	// Credentials: Credentials stores the "credentials" field value.
	Credentials *AuthConfigCreateRequestAuthConfigCredentials `json:"credentials,omitzero"`
	// IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
	IsEnabledForToolRouter *bool `json:"is_enabled_for_tool_router,omitzero"`
	// Name: The display name of the authentication configuration.
	Name string `json:"name,omitzero"`
	// ProxyConfig: ProxyConfig stores the "proxy_config" field value.
	ProxyConfig *AuthConfigCreateRequestAuthConfigProxyConfig `json:"proxy_config,omitzero"`
	// RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// Scopes: OAuth scopes requested for the auth config.
	Scopes json.RawMessage `json:"scopes,omitzero"`
	// SealedCredentials: [EXPERIMENTAL] Client-sealed secret fields to redeem through the organization keyring instance (GET /api/v3.1/keyring/transfer_keys). The.
	SealedCredentials json.RawMessage `json:"sealed_credentials,omitzero"`
	// SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
	SharedConnectionFields json.RawMessage `json:"shared_connection_fields,omitzero"`
	// SharedCredentials: Shared credentials inherited by all connected accounts using this auth config.
	SharedCredentials json.RawMessage `json:"shared_credentials,omitzero"`
	// ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
	ToolAccessConfig *AuthConfigUpdateRequestToolAccessConfig `json:"tool_access_config,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
	// UserScopes: OAuth user-token scopes requested for the auth config.
	UserScopes json.RawMessage `json:"user_scopes,omitzero"`
}
```

AuthConfigUpdateRequest carries JSON request parameters sent to the Composio API (credentials, is_enabled_for_tool_router, name, proxy_config, and more).

**Campos:**

- `Credentials` (`*AuthConfigCreateRequestAuthConfigCredentials`) — tag ``json:"credentials,omitzero"``: Credentials: Credentials stores the "credentials" field value.
- `IsEnabledForToolRouter` (`*bool`) — tag ``json:"is_enabled_for_tool_router,omitzero"``: IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: The display name of the authentication configuration.
- `ProxyConfig` (`*AuthConfigCreateRequestAuthConfigProxyConfig`) — tag ``json:"proxy_config,omitzero"``: ProxyConfig: ProxyConfig stores the "proxy_config" field value.
- `RestrictToFollowingTools` (`[]string`) — tag ``json:"restrict_to_following_tools,omitzero"``: RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
- `Scopes` (`json.RawMessage`) — tag ``json:"scopes,omitzero"``: Scopes: OAuth scopes requested for the auth config.
- `SealedCredentials` (`json.RawMessage`) — tag ``json:"sealed_credentials,omitzero"``: SealedCredentials: [EXPERIMENTAL] Client-sealed secret fields to redeem through the organization keyring instance (GET /api/v3.1/keyring/transfer_keys). The.
- `SharedConnectionFields` (`json.RawMessage`) — tag ``json:"shared_connection_fields,omitzero"``: SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
- `SharedCredentials` (`json.RawMessage`) — tag ``json:"shared_credentials,omitzero"``: SharedCredentials: Shared credentials inherited by all connected accounts using this auth config.
- `ToolAccessConfig` (`*AuthConfigUpdateRequestToolAccessConfig`) — tag ``json:"tool_access_config,omitzero"``: ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
- `Type` (`string`) — tag ``json:"type"``: Type: Type stores the "type" field value.
- `UserScopes` (`json.RawMessage`) — tag ``json:"user_scopes,omitzero"``: UserScopes: OAuth user-token scopes requested for the auth config.

#### `type AuthConfigUpdateRequestToolAccessConfig` (struct)

```go
type AuthConfigUpdateRequestToolAccessConfig struct {
	// ToolsAvailableForExecution: The actions that the user can perform on the auth config.
	ToolsAvailableForExecution []string `json:"tools_available_for_execution,omitzero"`
	// ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).
	ToolsForConnectedAccountCreation []string `json:"tools_for_connected_account_creation,omitzero"`
}
```

AuthConfigUpdateRequestToolAccessConfig carries JSON request parameters sent to the Composio API (tools_available_for_execution, tools_for_connected_account_creation).

**Campos:**

- `ToolsAvailableForExecution` (`[]string`) — tag ``json:"tools_available_for_execution,omitzero"``: ToolsAvailableForExecution: The actions that the user can perform on the auth config.
- `ToolsForConnectedAccountCreation` (`[]string`) — tag ``json:"tools_for_connected_account_creation,omitzero"``: ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).

#### `type AuthConfigUpdateResponse` (struct)

```go
type AuthConfigUpdateResponse struct {
	// Message: A human-readable result message.
	Message string `json:"message"`
	// Success: Whether the auth config was updated.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuthConfigUpdateResponse holds structured response data returned by the Composio API (message, success).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: A human-readable result message.
- `Success` (`bool`) — tag ``json:"success"``: Success: Whether the auth config was updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v AuthConfigUpdateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthConfigUpdateResponse, merging preserved Extra fields.

```go
func (v *AuthConfigUpdateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AuthConfigUpdateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type AuthConfigsService` (struct)

```go
type AuthConfigsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

AuthConfigsService exposes Composio Platform API v3.1 endpoints for AuthConfigs.

**Métodos:**

```go
func (s *AuthConfigsService) All(ctx context.Context, opts *AuthConfigListOptions) iter.Seq2[AuthConfigSummary, error]
```

- **Parâmetros:** `ctx context.Context`, `opts *AuthConfigListOptions`
- **Retornos:** `iter.Seq2[AuthConfigSummary, error]`

All iterates over all items from [AuthConfigsService.List] across cursor pages.

```go
func (s *AuthConfigsService) Create(ctx context.Context, in AuthConfigCreateRequest) (AuthConfigCreateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AuthConfigCreateRequest`
- **Retornos:** `AuthConfigCreateResponse`, `*Response`, `error`

Create calls POST /api/v3.1/auth_configs.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *AuthConfigsService) Delete(ctx context.Context, nanoID string, opts *AuthConfigDeleteOptions) (AuthConfigDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `opts *AuthConfigDeleteOptions`
- **Retornos:** `AuthConfigDeleteResponse`, `*Response`, `error`

Delete calls DELETE /api/v3.1/auth_configs/{nanoid}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *AuthConfigsService) Get(ctx context.Context, nanoID string) (AuthConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`
- **Retornos:** `AuthConfig`, `*Response`, `error`

Get calls GET /api/v3.1/auth_configs/{nanoid}.

```go
func (s *AuthConfigsService) List(ctx context.Context, opts *AuthConfigListOptions) (Page[AuthConfigSummary], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *AuthConfigListOptions`
- **Retornos:** `Page[AuthConfigSummary]`, `*Response`, `error`

List calls GET /api/v3.1/auth_configs.

```go
func (s *AuthConfigsService) Update(ctx context.Context, nanoID string, in AuthConfigUpdateRequest) (AuthConfigUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `in AuthConfigUpdateRequest`
- **Retornos:** `AuthConfigUpdateResponse`, `*Response`, `error`

Update calls PATCH /api/v3.1/auth_configs/{nanoid}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *AuthConfigsService) UpdateStatus(ctx context.Context, nanoID string, status string) (AuthConfigUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `status string`
- **Retornos:** `AuthConfigUpdateResponse`, `*Response`, `error`

UpdateStatus calls PATCH /api/v3.1/auth_configs/{nanoid}/{status}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

#### `type AuthService` (struct)

```go
type AuthService struct {
	// client is the parent HTTP client.
	client *Client
}
```

AuthService exposes Composio Platform API v3.1 endpoints for Auth.

**Métodos:**

```go
func (s *AuthService) KeyringTransferKeys(ctx context.Context) (KeyringTransferKeysResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `KeyringTransferKeysResponse`, `*Response`, `error`

KeyringTransferKeys calls GET /api/v3.1/keyring/transfer_keys.

```go
func (s *AuthService) RevokeAPIKey(ctx context.Context, in RevokeAPIKeyRequest) (RevokeAPIKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RevokeAPIKeyRequest`
- **Retornos:** `RevokeAPIKeyResponse`, `*Response`, `error`

RevokeAPIKey calls POST /api/v3.1/api_key_revocation.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *AuthService) SessionInfo(ctx context.Context) (SessionInfoResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `SessionInfoResponse`, `*Response`, `error`

SessionInfo calls GET /api/v3.1/auth/session/info.

#### `type Authenticator` (interface)

```go
type Authenticator interface {
	// Authenticate mutates req to attach authentication material.
	Authenticate(ctx context.Context, req *http.Request) error
}
```

Authenticator applies custom authentication credentials to an outgoing HTTP
request. Implementations must be safe for concurrent use if shared by a
[Client].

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

#### `type Client` (struct)

```go
type Client struct {
	// Tools provides tool discovery, schema inspection, and execution operations.
	Tools *ToolsService
	// ConnectedAccounts manages end-user OAuth and API-key connections.
	ConnectedAccounts *ConnectedAccountsService
	// AuthConfigs manages toolkit authentication configurations.
	AuthConfigs *AuthConfigsService
	// Toolkits provides toolkit discovery, scopes, and custom toolkit management.
	Toolkits *ToolkitsService
	// Files manages presigned upload requests, streaming uploads, and file listings.
	Files *FilesService
	// Logs queries tool execution logs.
	Logs *LogsService
	// Triggers manages trigger types and active trigger instances.
	Triggers *TriggersService
	// WebhookSubscriptions manages Composio webhook subscriptions and signing secrets.
	WebhookSubscriptions *WebhookSubscriptionsService
	// WebhookEndpoints manages provider webhook endpoints.
	WebhookEndpoints *WebhookEndpointsService
	// ToolRouter manages session configs, tool router sessions, and file mounts.
	ToolRouter *ToolRouterService
	// MCP provides deprecated MCP server and instance management endpoints.
	MCP *MCPService
	// Projects manages organization projects, project API keys, and project usage.
	Projects *ProjectsService
	// Org manages organization listing and organization-wide usage analytics.
	Org *OrgService
	// Auth provides session info, keyring transfer keys, and API key revocation.
	Auth *AuthService

	// baseURL is the validated base URL including any path prefix.
	baseURL *url.URL
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// apiKey is the project API key sent in x-api-key on ApiKeyAuth routes.
	apiKey Secret
	// orgAPIKey is the organization API key sent in x-org-api-key on OrgApiKeyAuth routes.
	orgAPIKey Secret
	// userAPIKey is the user API key sent in x-user-api-key on UserApiKeyAuth routes.
	userAPIKey Secret
	// auth is an optional custom fallback authenticator.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// idleTimeout is the inactivity timeout used for streaming uploads.
	idleTimeout time.Duration
	// userAgent is sent in the User-Agent header on every API request.
	userAgent string
	// headers holds extra static headers sent on every Composio API request.
	headers http.Header
	// retry controls automatic retries for transient read-only failures.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}
```

Client is a safe-for-concurrent-use HTTP client for the Composio Platform
API v3.1.

**Campos:**

- `Tools` (`*ToolsService`): Tools provides tool discovery, schema inspection, and execution operations.
- `ConnectedAccounts` (`*ConnectedAccountsService`): ConnectedAccounts manages end-user OAuth and API-key connections.
- `AuthConfigs` (`*AuthConfigsService`): AuthConfigs manages toolkit authentication configurations.
- `Toolkits` (`*ToolkitsService`): Toolkits provides toolkit discovery, scopes, and custom toolkit management.
- `Files` (`*FilesService`): Files manages presigned upload requests, streaming uploads, and file listings.
- `Logs` (`*LogsService`): Logs queries tool execution logs.
- `Triggers` (`*TriggersService`): Triggers manages trigger types and active trigger instances.
- `WebhookSubscriptions` (`*WebhookSubscriptionsService`): WebhookSubscriptions manages Composio webhook subscriptions and signing secrets.
- `WebhookEndpoints` (`*WebhookEndpointsService`): WebhookEndpoints manages provider webhook endpoints.
- `ToolRouter` (`*ToolRouterService`): ToolRouter manages session configs, tool router sessions, and file mounts.
- `MCP` (`*MCPService`): MCP provides deprecated MCP server and instance management endpoints.
- `Projects` (`*ProjectsService`): Projects manages organization projects, project API keys, and project usage.
- `Org` (`*OrgService`): Org manages organization listing and organization-wide usage analytics.
- `Auth` (`*AuthService`): Auth provides session info, keyring transfer keys, and API key revocation.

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

NewClientFromEnv constructs a [Client] configured from COMPOSIO_API_KEY,
COMPOSIO_ORG_API_KEY, COMPOSIO_USER_API_KEY, COMPOSIO_BASE_URL, and
COMPOSIO_TIMEOUT. Explicit [Option] values passed in opts take precedence
over environment variables. It returns [ErrMissingCredentials] if no key or
[WithAuth] option is configured by either the environment or opts.

**Métodos:**

```go
func (c *Client) PutPresigned(ctx context.Context, presignedURL string, body io.Reader, opts *PutPresignedOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `presignedURL string`, `body io.Reader`, `opts *PutPresignedOptions`
- **Retornos:** `*Response`, `error`

PutPresigned streams body via HTTP PUT to a presigned upload URL (such as an
S3 URL returned by [FilesService.RequestUpload] or an external provider upload URL).

Security and reliability guarantees:
  - No Composio API keys (x-api-key, x-org-api-key, x-user-api-key), custom
    client headers, or Authorization headers are ever sent to presignedURL.
  - The presigned URL never appears in returned errors or debug logs.
  - Redirects are disabled and the request is never retried automatically.
  - An inactivity timeout (renewed on each read chunk) bounds stalled
    streams without cutting off large active uploads.
  - Canceling ctx returns promptly even if body blocks on Read; callers must
    not reuse body after cancellation, and closing body (if it implements
    io.Closer) remains the caller's responsibility.

#### `type CompleteAuthRequest` (struct)

```go
type CompleteAuthRequest struct {
	// SessionURI: The opaque session URI received on the verifier redirect.
	SessionURI string `json:"session_uri"`
	// UserID: The user this connection was initiated for.
	UserID string `json:"user_id"`
}
```

CompleteAuthRequest carries JSON request parameters sent to the Composio API (session_uri, user_id).

**Campos:**

- `SessionURI` (`string`) — tag ``json:"session_uri"``: SessionURI: The opaque session URI received on the verifier redirect.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The user this connection was initiated for.

#### `type CompleteAuthResponse` (struct)

```go
type CompleteAuthResponse struct {
	// ConnectedAccountID: The connection that was completed.
	ConnectedAccountID string `json:"connected_account_id"`
	// ToolkitSlug: The toolkit the connection belongs to.
	ToolkitSlug string `json:"toolkit_slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CompleteAuthResponse holds structured response data returned by the Composio API (connected_account_id, toolkit_slug).

**Campos:**

- `ConnectedAccountID` (`string`) — tag ``json:"connected_account_id"``: ConnectedAccountID: The connection that was completed.
- `ToolkitSlug` (`string`) — tag ``json:"toolkit_slug"``: ToolkitSlug: The toolkit the connection belongs to.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v CompleteAuthResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CompleteAuthResponse, merging preserved Extra fields.

```go
func (v *CompleteAuthResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CompleteAuthResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ConnectLinkRequest` (struct)

```go
type ConnectLinkRequest struct {
	// Alias: A human-readable alias for this connected account.
	Alias string `json:"alias,omitzero"`
	// AuthConfigID: The auth config id to create a link for.
	AuthConfigID string `json:"auth_config_id"`
	// CallbackURL: The callback url to create a link for.
	CallbackURL string `json:"callback_url,omitzero"`
	// ConnectionData: Optional data to pre-fill connection fields with default values.
	ConnectionData *ConnectLinkRequestConnectionData `json:"connection_data,omitzero"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountCreateRequestExperimental `json:"experimental,omitzero"`
	// UserID: The user id to create a link for.
	UserID string `json:"user_id"`
}
```

ConnectLinkRequest carries JSON request parameters sent to the Composio API (alias, auth_config_id, callback_url, connection_data, and more).

**Campos:**

- `Alias` (`string`) — tag ``json:"alias,omitzero"``: Alias: A human-readable alias for this connected account.
- `AuthConfigID` (`string`) — tag ``json:"auth_config_id"``: AuthConfigID: The auth config id to create a link for.
- `CallbackURL` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURL: The callback url to create a link for.
- `ConnectionData` (`*ConnectLinkRequestConnectionData`) — tag ``json:"connection_data,omitzero"``: ConnectionData: Optional data to pre-fill connection fields with default values.
- `Experimental` (`*ConnectedAccountCreateRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The user id to create a link for.

#### `type ConnectLinkRequestConnectionData` (struct)

```go
type ConnectLinkRequestConnectionData struct {
	// Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
	Companydomain string `json:"COMPANYDOMAIN,omitzero"`
	// AccessToken: AccessToken stores the "access_token" field value.
	AccessToken Secret `json:"access_token,omitzero"`
	// AccountID: AccountID stores the "account_id" field value.
	AccountID string `json:"account_id,omitzero"`
	// AccountURL: AccountURL stores the "account_url" field value.
	AccountURL string `json:"account_url,omitzero"`
	// APIKey: APIKey stores the "api_key" field value.
	APIKey Secret `json:"api_key,omitzero"`
	// APIURL: APIURL stores the "api_url" field value.
	APIURL string `json:"api_url,omitzero"`
	// ApplicationID: ApplicationID stores the "application_id" field value.
	ApplicationID string `json:"application_id,omitzero"`
	// AuthURI: AuthURI stores the "authUri" field value.
	AuthURI string `json:"authUri,omitzero"`
	// AuthedUser: for slack user scopes.
	AuthedUser *ConnectLinkRequestConnectionDataAuthedUser `json:"authed_user,omitzero"`
	// BaseURL: BaseURL stores the "base_url" field value.
	BaseURL string `json:"base_url,omitzero"`
	// BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
	BasicEncoded string `json:"basic_encoded,omitzero"`
	// BearerToken: BearerToken stores the "bearer_token" field value.
	BearerToken Secret `json:"bearer_token,omitzero"`
	// BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
	BorneoDashboardURL string `json:"borneo_dashboard_url,omitzero"`
	// CallbackURL: CallbackURL stores the "callbackUrl" field value.
	CallbackURL string `json:"callbackUrl,omitzero"`
	// CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
	CallbackURLAlt string `json:"callback_url,omitzero"`
	// ClientID: Dynamically registered client ID.
	ClientID string `json:"client_id,omitzero"`
	// ClientIDIssuedAt: ClientIDIssuedAt stores the "client_id_issued_at" field value.
	ClientIDIssuedAt *float64 `json:"client_id_issued_at,omitzero"`
	// ClientSecret: Dynamically registered client secret.
	ClientSecret Secret `json:"client_secret,omitzero"`
	// ClientSecretExpiresAt: ClientSecretExpiresAt stores the "client_secret_expires_at" field value.
	ClientSecretExpiresAt *float64 `json:"client_secret_expires_at,omitzero"`
	// CodeVerifier: CodeVerifier stores the "code_verifier" field value.
	CodeVerifier string `json:"code_verifier,omitzero"`
	// ComposioLinkRedirectURL: ComposioLinkRedirectURL stores the "composio_link_redirect_url" field value.
	ComposioLinkRedirectURL string `json:"composio_link_redirect_url,omitzero"`
	// ConsumerKey: ConsumerKey stores the "consumer_key" field value.
	ConsumerKey string `json:"consumer_key,omitzero"`
	// CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
	CredentialsJSON string `json:"credentials_json,omitzero"`
	// Dc: Dc stores the "dc" field value.
	Dc string `json:"dc,omitzero"`
	// DevKey: DevKey stores the "devKey" field value.
	DevKey string `json:"devKey,omitzero"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName,omitzero"`
	// Domain: Domain stores the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// Error: Error stores the "error" field value.
	Error string `json:"error,omitzero"`
	// ErrorDescription: ErrorDescription stores the "error_description" field value.
	ErrorDescription string `json:"error_description,omitzero"`
	// ExpiredAt: ExpiredAt stores the "expired_at" field value.
	ExpiredAt string `json:"expired_at,omitzero"`
	// ExpiresAt: ExpiresAt stores the "expires_at" field value.
	ExpiresAt string `json:"expires_at,omitzero"`
	// ExpiresIn: ExpiresIn stores the "expires_in" field value.
	ExpiresIn json.RawMessage `json:"expires_in,omitzero"`
	// Extension: Extension stores the "extension" field value.
	Extension string `json:"extension,omitzero"`
	// ExtraTokenData: ExtraTokenData stores the "extra_token_data" field value.
	ExtraTokenData json.RawMessage `json:"extra_token_data,omitzero"`
	// FinalRedirectURI: FinalRedirectURI stores the "finalRedirectUri" field value.
	FinalRedirectURI string `json:"finalRedirectUri,omitzero"`
	// FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
	FormAPIBaseURL string `json:"form_api_base_url,omitzero"`
	// GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
	GenericAPIKey Secret `json:"generic_api_key,omitzero"`
	// IDToken: IDToken stores the "id_token" field value.
	IDToken Secret `json:"id_token,omitzero"`
	// InstallationID: InstallationID stores the "installation_id" field value.
	InstallationID string `json:"installation_id,omitzero"`
	// InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
	InstanceEndpoint string `json:"instanceEndpoint,omitzero"`
	// InstanceName: InstanceName stores the "instanceName" field value.
	InstanceName string `json:"instanceName,omitzero"`
	// LongRedirectURL: Whether to return the redirect url without shortening.
	LongRedirectURL *bool `json:"long_redirect_url,omitzero"`
	// OAuthToken: OAuthToken stores the "oauth_token" field value.
	OAuthToken Secret `json:"oauth_token,omitzero"`
	// OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
	OAuthTokenSecret Secret `json:"oauth_token_secret,omitzero"`
	// OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
	OAuthVerifier string `json:"oauth_verifier,omitzero"`
	// Password: Password stores the "password" field value.
	Password Secret `json:"password,omitzero"`
	// PrivateKey: PrivateKey stores the "private_key" field value.
	PrivateKey Secret `json:"private_key,omitzero"`
	// ProxyPassword: ProxyPassword stores the "proxy_password" field value.
	ProxyPassword Secret `json:"proxy_password,omitzero"`
	// ProxyUsername: ProxyUsername stores the "proxy_username" field value.
	ProxyUsername string `json:"proxy_username,omitzero"`
	// RedirectURL: RedirectURL stores the "redirectUrl" field value.
	RedirectURL string `json:"redirectUrl,omitzero"`
	// RefreshToken: RefreshToken stores the "refresh_token" field value.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// Region: Region stores the "region" field value.
	Region string `json:"region,omitzero"`
	// RevokedAt: RevokedAt stores the "revoked_at" field value.
	RevokedAt string `json:"revoked_at,omitzero"`
	// Scope: Scope stores the "scope" field value.
	Scope json.RawMessage `json:"scope,omitzero"`
	// ServerLocation: ServerLocation stores the "server_location" field value.
	ServerLocation string `json:"server_location,omitzero"`
	// SessionID: SessionID stores the "sessionId" field value.
	SessionID string `json:"sessionId,omitzero"`
	// Shop: Shop stores the "shop" field value.
	Shop string `json:"shop,omitzero"`
	// SiteName: SiteName stores the "site_name" field value.
	SiteName string `json:"site_name,omitzero"`
	// StatePrefix: The oauth2 state prefix for the connection.
	StatePrefix string `json:"state_prefix,omitzero"`
	// Subdomain: Subdomain stores the "subdomain" field value.
	Subdomain string `json:"subdomain,omitzero"`
	// Token: Token stores the "token" field value.
	Token Secret `json:"token,omitzero"`
	// TokenType: TokenType stores the "token_type" field value.
	TokenType string `json:"token_type,omitzero"`
	// Username: Username stores the "username" field value.
	Username string `json:"username,omitzero"`
	// Version: Version stores the "version" field value.
	Version string `json:"version,omitzero"`
	// WebhookSignature: WebhookSignature stores the "webhook_signature" field value.
	WebhookSignature string `json:"webhook_signature,omitzero"`
	// YourDomain: YourDomain stores the "your-domain" field value.
	YourDomain string `json:"your-domain,omitzero"`
	// YourServer: YourServer stores the "your_server" field value.
	YourServer string `json:"your_server,omitzero"`
}
```

ConnectLinkRequestConnectionData carries JSON request parameters sent to the Composio API (COMPANYDOMAIN, access_token, account_id, account_url, and more).

**Campos:**

- `Companydomain` (`string`) — tag ``json:"COMPANYDOMAIN,omitzero"``: Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken: AccessToken stores the "access_token" field value.
- `AccountID` (`string`) — tag ``json:"account_id,omitzero"``: AccountID: AccountID stores the "account_id" field value.
- `AccountURL` (`string`) — tag ``json:"account_url,omitzero"``: AccountURL: AccountURL stores the "account_url" field value.
- `APIKey` (`Secret`) — tag ``json:"api_key,omitzero"``: APIKey: APIKey stores the "api_key" field value.
- `APIURL` (`string`) — tag ``json:"api_url,omitzero"``: APIURL: APIURL stores the "api_url" field value.
- `ApplicationID` (`string`) — tag ``json:"application_id,omitzero"``: ApplicationID: ApplicationID stores the "application_id" field value.
- `AuthURI` (`string`) — tag ``json:"authUri,omitzero"``: AuthURI: AuthURI stores the "authUri" field value.
- `AuthedUser` (`*ConnectLinkRequestConnectionDataAuthedUser`) — tag ``json:"authed_user,omitzero"``: AuthedUser: for slack user scopes.
- `BaseURL` (`string`) — tag ``json:"base_url,omitzero"``: BaseURL: BaseURL stores the "base_url" field value.
- `BasicEncoded` (`string`) — tag ``json:"basic_encoded,omitzero"``: BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
- `BearerToken` (`Secret`) — tag ``json:"bearer_token,omitzero"``: BearerToken: BearerToken stores the "bearer_token" field value.
- `BorneoDashboardURL` (`string`) — tag ``json:"borneo_dashboard_url,omitzero"``: BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
- `CallbackURL` (`string`) — tag ``json:"callbackUrl,omitzero"``: CallbackURL: CallbackURL stores the "callbackUrl" field value.
- `CallbackURLAlt` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
- `ClientID` (`string`) — tag ``json:"client_id,omitzero"``: ClientID: Dynamically registered client ID.
- `ClientIDIssuedAt` (`*float64`) — tag ``json:"client_id_issued_at,omitzero"``: ClientIDIssuedAt: ClientIDIssuedAt stores the "client_id_issued_at" field value.
- `ClientSecret` (`Secret`) — tag ``json:"client_secret,omitzero"``: ClientSecret: Dynamically registered client secret.
- `ClientSecretExpiresAt` (`*float64`) — tag ``json:"client_secret_expires_at,omitzero"``: ClientSecretExpiresAt: ClientSecretExpiresAt stores the "client_secret_expires_at" field value.
- `CodeVerifier` (`string`) — tag ``json:"code_verifier,omitzero"``: CodeVerifier: CodeVerifier stores the "code_verifier" field value.
- `ComposioLinkRedirectURL` (`string`) — tag ``json:"composio_link_redirect_url,omitzero"``: ComposioLinkRedirectURL: ComposioLinkRedirectURL stores the "composio_link_redirect_url" field value.
- `ConsumerKey` (`string`) — tag ``json:"consumer_key,omitzero"``: ConsumerKey: ConsumerKey stores the "consumer_key" field value.
- `CredentialsJSON` (`string`) — tag ``json:"credentials_json,omitzero"``: CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
- `Dc` (`string`) — tag ``json:"dc,omitzero"``: Dc: Dc stores the "dc" field value.
- `DevKey` (`string`) — tag ``json:"devKey,omitzero"``: DevKey: DevKey stores the "devKey" field value.
- `DisplayName` (`string`) — tag ``json:"displayName,omitzero"``: DisplayName: DisplayName stores the "displayName" field value.
- `Domain` (`string`) — tag ``json:"domain,omitzero"``: Domain: Domain stores the "domain" field value.
- `Error` (`string`) — tag ``json:"error,omitzero"``: Error: Error stores the "error" field value.
- `ErrorDescription` (`string`) — tag ``json:"error_description,omitzero"``: ErrorDescription: ErrorDescription stores the "error_description" field value.
- `ExpiredAt` (`string`) — tag ``json:"expired_at,omitzero"``: ExpiredAt: ExpiredAt stores the "expired_at" field value.
- `ExpiresAt` (`string`) — tag ``json:"expires_at,omitzero"``: ExpiresAt: ExpiresAt stores the "expires_at" field value.
- `ExpiresIn` (`json.RawMessage`) — tag ``json:"expires_in,omitzero"``: ExpiresIn: ExpiresIn stores the "expires_in" field value.
- `Extension` (`string`) — tag ``json:"extension,omitzero"``: Extension: Extension stores the "extension" field value.
- `ExtraTokenData` (`json.RawMessage`) — tag ``json:"extra_token_data,omitzero"``: ExtraTokenData: ExtraTokenData stores the "extra_token_data" field value.
- `FinalRedirectURI` (`string`) — tag ``json:"finalRedirectUri,omitzero"``: FinalRedirectURI: FinalRedirectURI stores the "finalRedirectUri" field value.
- `FormAPIBaseURL` (`string`) — tag ``json:"form_api_base_url,omitzero"``: FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
- `GenericAPIKey` (`Secret`) — tag ``json:"generic_api_key,omitzero"``: GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
- `IDToken` (`Secret`) — tag ``json:"id_token,omitzero"``: IDToken: IDToken stores the "id_token" field value.
- `InstallationID` (`string`) — tag ``json:"installation_id,omitzero"``: InstallationID: InstallationID stores the "installation_id" field value.
- `InstanceEndpoint` (`string`) — tag ``json:"instanceEndpoint,omitzero"``: InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
- `InstanceName` (`string`) — tag ``json:"instanceName,omitzero"``: InstanceName: InstanceName stores the "instanceName" field value.
- `LongRedirectURL` (`*bool`) — tag ``json:"long_redirect_url,omitzero"``: LongRedirectURL: Whether to return the redirect url without shortening.
- `OAuthToken` (`Secret`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuthToken stores the "oauth_token" field value.
- `OAuthTokenSecret` (`Secret`) — tag ``json:"oauth_token_secret,omitzero"``: OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
- `OAuthVerifier` (`string`) — tag ``json:"oauth_verifier,omitzero"``: OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
- `Password` (`Secret`) — tag ``json:"password,omitzero"``: Password: Password stores the "password" field value.
- `PrivateKey` (`Secret`) — tag ``json:"private_key,omitzero"``: PrivateKey: PrivateKey stores the "private_key" field value.
- `ProxyPassword` (`Secret`) — tag ``json:"proxy_password,omitzero"``: ProxyPassword: ProxyPassword stores the "proxy_password" field value.
- `ProxyUsername` (`string`) — tag ``json:"proxy_username,omitzero"``: ProxyUsername: ProxyUsername stores the "proxy_username" field value.
- `RedirectURL` (`string`) — tag ``json:"redirectUrl,omitzero"``: RedirectURL: RedirectURL stores the "redirectUrl" field value.
- `RefreshToken` (`Secret`) — tag ``json:"refresh_token,omitzero"``: RefreshToken: RefreshToken stores the "refresh_token" field value.
- `Region` (`string`) — tag ``json:"region,omitzero"``: Region: Region stores the "region" field value.
- `RevokedAt` (`string`) — tag ``json:"revoked_at,omitzero"``: RevokedAt: RevokedAt stores the "revoked_at" field value.
- `Scope` (`json.RawMessage`) — tag ``json:"scope,omitzero"``: Scope: Scope stores the "scope" field value.
- `ServerLocation` (`string`) — tag ``json:"server_location,omitzero"``: ServerLocation: ServerLocation stores the "server_location" field value.
- `SessionID` (`string`) — tag ``json:"sessionId,omitzero"``: SessionID: SessionID stores the "sessionId" field value.
- `Shop` (`string`) — tag ``json:"shop,omitzero"``: Shop: Shop stores the "shop" field value.
- `SiteName` (`string`) — tag ``json:"site_name,omitzero"``: SiteName: SiteName stores the "site_name" field value.
- `StatePrefix` (`string`) — tag ``json:"state_prefix,omitzero"``: StatePrefix: The oauth2 state prefix for the connection.
- `Subdomain` (`string`) — tag ``json:"subdomain,omitzero"``: Subdomain: Subdomain stores the "subdomain" field value.
- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token: Token stores the "token" field value.
- `TokenType` (`string`) — tag ``json:"token_type,omitzero"``: TokenType: TokenType stores the "token_type" field value.
- `Username` (`string`) — tag ``json:"username,omitzero"``: Username: Username stores the "username" field value.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Version stores the "version" field value.
- `WebhookSignature` (`string`) — tag ``json:"webhook_signature,omitzero"``: WebhookSignature: WebhookSignature stores the "webhook_signature" field value.
- `YourDomain` (`string`) — tag ``json:"your-domain,omitzero"``: YourDomain: YourDomain stores the "your-domain" field value.
- `YourServer` (`string`) — tag ``json:"your_server,omitzero"``: YourServer: YourServer stores the "your_server" field value.

#### `type ConnectLinkRequestConnectionDataAuthedUser` (struct)

```go
type ConnectLinkRequestConnectionDataAuthedUser struct {
	// AccessToken: AccessToken stores the "access_token" field value.
	AccessToken Secret `json:"access_token,omitzero"`
	// Scope: Scope stores the "scope" field value.
	Scope string `json:"scope,omitzero"`
}
```

ConnectLinkRequestConnectionDataAuthedUser carries JSON request parameters sent to the Composio API (access_token, scope).

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token,omitzero"``: AccessToken: AccessToken stores the "access_token" field value.
- `Scope` (`string`) — tag ``json:"scope,omitzero"``: Scope: Scope stores the "scope" field value.

#### `type ConnectLinkResponse` (struct)

```go
type ConnectLinkResponse struct {
	// ConnectedAccountID: The connected account ID that was created.
	ConnectedAccountID string `json:"connected_account_id"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// ExpiresAt: ISO timestamp when the link expires.
	ExpiresAt string `json:"expires_at"`
	// LinkToken: The generated link token for the auth session.
	LinkToken Secret `json:"link_token"`
	// RedirectURL: The redirect URI to send users to for authentication.
	RedirectURL string `json:"redirect_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ConnectLinkResponse holds structured response data returned by the Composio API (connected_account_id, experimental, expires_at, link_token, and more).

**Campos:**

- `ConnectedAccountID` (`string`) — tag ``json:"connected_account_id"``: ConnectedAccountID: The connected account ID that was created.
- `Experimental` (`*ConnectedAccountSummaryExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.
- `ExpiresAt` (`string`) — tag ``json:"expires_at"``: ExpiresAt: ISO timestamp when the link expires.
- `LinkToken` (`Secret`) — tag ``json:"link_token"``: LinkToken: The generated link token for the auth session.
- `RedirectURL` (`string`) — tag ``json:"redirect_url"``: RedirectURL: The redirect URI to send users to for authentication.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ConnectLinkResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ConnectLinkResponse, merging preserved Extra fields.

```go
func (v *ConnectLinkResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ConnectLinkResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ConnectedAccount` (struct)

```go
type ConnectedAccount struct {
	// Alias: A user-defined alias for the connected account.
	Alias string `json:"alias"`
	// AuthScheme: Duplicates state.authScheme. Kept for backward compatibility with existing readers; use state.authScheme instead.
	AuthScheme string `json:"authScheme,omitzero"`
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *ConnectedAccountSummaryAuthConfig `json:"auth_config"`
	// CreatedAt: The created at of the connection.
	CreatedAt string `json:"created_at"`
	// Data: This is deprecated, use `state` instead.
	Data json.RawMessage `json:"data"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// ID: The id of the connection.
	ID string `json:"id"`
	// IsDisabled: Whether the connection is disabled.
	IsDisabled bool `json:"is_disabled"`
	// Params: The initialization data of the connection, including configuration parameters.
	Params json.RawMessage `json:"params"`
	// RequestedScopes: OAuth scopes requested when this connection was most recently initiated (create or refresh).
	RequestedScopes []string `json:"requested_scopes,omitzero"`
	// RequestedUserScopes: OAuth user-token scopes requested at the most recent initiation.
	RequestedUserScopes []string `json:"requested_user_scopes,omitzero"`
	// State: The state of the connection.
	State *ConnectedAccountSummaryState `json:"state"`
	// Status: The status of the connection.
	Status string `json:"status"`
	// StatusReason: The reason the connection status changed.
	StatusReason string `json:"status_reason"`
	// TestRequestEndpoint: The endpoint to make test request for verification.
	TestRequestEndpoint string `json:"test_request_endpoint,omitzero"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *AuthConfigCreateResponseToolkit `json:"toolkit"`
	// UpdatedAt: The updated at of the connection.
	UpdatedAt string `json:"updated_at"`
	// UserID: This is deprecated, we will not be providing userId from this api anymore, you will only be able to read via userId not get it back.
	UserID string `json:"user_id,omitzero"`
	// WordID: A short, token-friendly identifier for multi-account disambiguation, typically toolkit-prefixed with 1-2 words (e.g., "gmail_red-castle").
	WordID string `json:"word_id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ConnectedAccount holds structured response data returned by the Composio API (alias, authScheme, auth_config, created_at, and more).

**Campos:**

- `Alias` (`string`) — tag ``json:"alias"``: Alias: A user-defined alias for the connected account.
- `AuthScheme` (`string`) — tag ``json:"authScheme,omitzero"``: AuthScheme: Duplicates state.authScheme. Kept for backward compatibility with existing readers; use state.authScheme instead.
- `AuthConfig` (`*ConnectedAccountSummaryAuthConfig`) — tag ``json:"auth_config"``: AuthConfig: AuthConfig stores the "auth_config" field value.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: The created at of the connection.
- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data: This is deprecated, use `state` instead.
- `Experimental` (`*ConnectedAccountSummaryExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.
- `ID` (`string`) — tag ``json:"id"``: ID: The id of the connection.
- `IsDisabled` (`bool`) — tag ``json:"is_disabled"``: IsDisabled: Whether the connection is disabled.
- `Params` (`json.RawMessage`) — tag ``json:"params"``: Params: The initialization data of the connection, including configuration parameters.
- `RequestedScopes` (`[]string`) — tag ``json:"requested_scopes,omitzero"``: RequestedScopes: OAuth scopes requested when this connection was most recently initiated (create or refresh).
- `RequestedUserScopes` (`[]string`) — tag ``json:"requested_user_scopes,omitzero"``: RequestedUserScopes: OAuth user-token scopes requested at the most recent initiation.
- `State` (`*ConnectedAccountSummaryState`) — tag ``json:"state"``: State: The state of the connection.
- `Status` (`string`) — tag ``json:"status"``: Status: The status of the connection.
- `StatusReason` (`string`) — tag ``json:"status_reason"``: StatusReason: The reason the connection status changed.
- `TestRequestEndpoint` (`string`) — tag ``json:"test_request_endpoint,omitzero"``: TestRequestEndpoint: The endpoint to make test request for verification.
- `Toolkit` (`*AuthConfigCreateResponseToolkit`) — tag ``json:"toolkit"``: Toolkit: Toolkit stores the "toolkit" field value.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: The updated at of the connection.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: This is deprecated, we will not be providing userId from this api anymore, you will only be able to read via userId not get it back.
- `WordID` (`string`) — tag ``json:"word_id"``: WordID: A short, token-friendly identifier for multi-account disambiguation, typically toolkit-prefixed with 1-2 words (e.g., "gmail_red-castle").
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ConnectedAccount) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ConnectedAccount, merging preserved Extra fields.

```go
func (v *ConnectedAccount) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ConnectedAccount, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ConnectedAccountCreateRequest` (struct)

```go
type ConnectedAccountCreateRequest struct {
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *ConnectedAccountCreateRequestAuthConfig `json:"auth_config"`
	// Connection: Connection stores the "connection" field value.
	Connection *ConnectedAccountCreateRequestConnection `json:"connection"`
}
```

ConnectedAccountCreateRequest carries JSON request parameters sent to the Composio API (auth_config, connection).

**Campos:**

- `AuthConfig` (`*ConnectedAccountCreateRequestAuthConfig`) — tag ``json:"auth_config"``: AuthConfig: AuthConfig stores the "auth_config" field value.
- `Connection` (`*ConnectedAccountCreateRequestConnection`) — tag ``json:"connection"``: Connection: Connection stores the "connection" field value.

#### `type ConnectedAccountCreateRequestAuthConfig` (struct)

```go
type ConnectedAccountCreateRequestAuthConfig struct {
	// ID: The auth config id of the app (must be a valid auth config id).
	ID string `json:"id"`
}
```

ConnectedAccountCreateRequestAuthConfig carries JSON request parameters sent to the Composio API (id).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The auth config id of the app (must be a valid auth config id).

#### `type ConnectedAccountCreateRequestConnection` (struct)

```go
type ConnectedAccountCreateRequestConnection struct {
	// Alias: A human-readable alias for this connected account.
	Alias string `json:"alias,omitzero"`
	// CallbackURL: The URL to redirect to after connection completion.
	CallbackURL string `json:"callback_url,omitzero"`
	// Data: DEPRECATED: This parameter will be removed in a future version.
	Data json.RawMessage `json:"data,omitzero"`
	// DeprecatedIsV1Rerouted: DEPRECATED: This parameter will be removed in a future version.
	DeprecatedIsV1Rerouted *bool `json:"deprecated_is_v1_rerouted,omitzero"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountCreateRequestExperimental `json:"experimental,omitzero"`
	// RedirectURI: DEPRECATED: This parameter will be removed in a future version.
	RedirectURI string `json:"redirect_uri,omitzero"`
	// State: The state of the connected account.
	State *ConnectedAccountCreateRequestConnectionState `json:"state,omitzero"`
	// UserID: The user id of the connected account.
	UserID string `json:"user_id,omitzero"`
}
```

ConnectedAccountCreateRequestConnection carries JSON request parameters sent to the Composio API (alias, callback_url, data, deprecated_is_v1_rerouted, and more).

**Campos:**

- `Alias` (`string`) — tag ``json:"alias,omitzero"``: Alias: A human-readable alias for this connected account.
- `CallbackURL` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURL: The URL to redirect to after connection completion.
- `Data` (`json.RawMessage`) — tag ``json:"data,omitzero"``: Data: DEPRECATED: This parameter will be removed in a future version.
- `DeprecatedIsV1Rerouted` (`*bool`) — tag ``json:"deprecated_is_v1_rerouted,omitzero"``: DeprecatedIsV1Rerouted: DEPRECATED: This parameter will be removed in a future version.
- `Experimental` (`*ConnectedAccountCreateRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.
- `RedirectURI` (`string`) — tag ``json:"redirect_uri,omitzero"``: RedirectURI: DEPRECATED: This parameter will be removed in a future version.
- `State` (`*ConnectedAccountCreateRequestConnectionState`) — tag ``json:"state,omitzero"``: State: The state of the connected account.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user id of the connected account.

#### `type ConnectedAccountCreateRequestConnectionState` (struct)

```go
type ConnectedAccountCreateRequestConnectionState struct {
	// AuthScheme: AuthScheme stores the "authScheme" field value.
	AuthScheme string `json:"authScheme"`
	// Val: Val stores the "val" field value.
	Val *ConnectedAccountCreateRequestStateVal `json:"val"`
}
```

ConnectedAccountCreateRequestConnectionState carries JSON request parameters sent to the Composio API (authScheme, val).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"authScheme"``: AuthScheme: AuthScheme stores the "authScheme" field value.
- `Val` (`*ConnectedAccountCreateRequestStateVal`) — tag ``json:"val"``: Val: Val stores the "val" field value.

#### `type ConnectedAccountCreateRequestExperimental` (struct)

```go
type ConnectedAccountCreateRequestExperimental struct {
	// AccountType: Sharing model for this connected account.
	AccountType string `json:"account_type,omitzero"`
	// ACLConfigForShared: Access control for SHARED connections.
	ACLConfigForShared *ConnectedAccountCreateRequestForShared `json:"acl_config_for_shared,omitzero"`
}
```

ConnectedAccountCreateRequestExperimental carries JSON request parameters sent to the Composio API (account_type, acl_config_for_shared).

**Campos:**

- `AccountType` (`string`) — tag ``json:"account_type,omitzero"``: AccountType: Sharing model for this connected account.
- `ACLConfigForShared` (`*ConnectedAccountCreateRequestForShared`) — tag ``json:"acl_config_for_shared,omitzero"``: ACLConfigForShared: Access control for SHARED connections.

#### `type ConnectedAccountCreateRequestForShared` (struct)

```go
type ConnectedAccountCreateRequestForShared struct {
	// AllowAllUsers: Wildcard "any user_id in the project" allow toggle.
	AllowAllUsers *bool `json:"allow_all_users,omitzero"`
	// AllowedUserIDs: Explicit allow list of user_ids who can use this SHARED connection.
	AllowedUserIDs []string `json:"allowed_user_ids,omitzero"`
	// NotAllowedUserIDs: Explicit deny list.
	NotAllowedUserIDs []string `json:"not_allowed_user_ids,omitzero"`
}
```

ConnectedAccountCreateRequestForShared carries JSON request parameters sent to the Composio API (allow_all_users, allowed_user_ids, not_allowed_user_ids).

**Campos:**

- `AllowAllUsers` (`*bool`) — tag ``json:"allow_all_users,omitzero"``: AllowAllUsers: Wildcard "any user_id in the project" allow toggle.
- `AllowedUserIDs` (`[]string`) — tag ``json:"allowed_user_ids,omitzero"``: AllowedUserIDs: Explicit allow list of user_ids who can use this SHARED connection.
- `NotAllowedUserIDs` (`[]string`) — tag ``json:"not_allowed_user_ids,omitzero"``: NotAllowedUserIDs: Explicit deny list.

#### `type ConnectedAccountCreateRequestStateVal` (struct)

```go
type ConnectedAccountCreateRequestStateVal struct {
	// Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
	Companydomain string `json:"COMPANYDOMAIN,omitzero"`
	// AccountID: AccountID stores the "account_id" field value.
	AccountID string `json:"account_id,omitzero"`
	// AccountURL: AccountURL stores the "account_url" field value.
	AccountURL string `json:"account_url,omitzero"`
	// APIURL: APIURL stores the "api_url" field value.
	APIURL string `json:"api_url,omitzero"`
	// AuthURI: AuthURI stores the "authUri" field value.
	AuthURI string `json:"authUri,omitzero"`
	// BaseURL: BaseURL stores the "base_url" field value.
	BaseURL string `json:"base_url,omitzero"`
	// BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
	BorneoDashboardURL string `json:"borneo_dashboard_url,omitzero"`
	// CallbackURL: CallbackURL stores the "callbackUrl" field value.
	CallbackURL string `json:"callbackUrl,omitzero"`
	// CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
	CallbackURLAlt string `json:"callback_url,omitzero"`
	// ConsumerKey: ConsumerKey stores the "consumer_key" field value.
	ConsumerKey string `json:"consumer_key,omitzero"`
	// Dc: Dc stores the "dc" field value.
	Dc string `json:"dc,omitzero"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName,omitzero"`
	// Domain: Domain stores the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// Error: Error stores the "error" field value.
	Error string `json:"error,omitzero"`
	// ErrorDescription: ErrorDescription stores the "error_description" field value.
	ErrorDescription string `json:"error_description,omitzero"`
	// ExpiredAt: ExpiredAt stores the "expired_at" field value.
	ExpiredAt string `json:"expired_at,omitzero"`
	// Extension: Extension stores the "extension" field value.
	Extension string `json:"extension,omitzero"`
	// FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
	FormAPIBaseURL string `json:"form_api_base_url,omitzero"`
	// InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
	InstanceEndpoint string `json:"instanceEndpoint,omitzero"`
	// InstanceName: InstanceName stores the "instanceName" field value.
	InstanceName string `json:"instanceName,omitzero"`
	// OAuthToken: OAuthToken stores the "oauth_token" field value.
	OAuthToken Secret `json:"oauth_token,omitzero"`
	// OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
	OAuthTokenSecret Secret `json:"oauth_token_secret,omitzero"`
	// OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
	OAuthVerifier string `json:"oauth_verifier,omitzero"`
	// ProxyPassword: ProxyPassword stores the "proxy_password" field value.
	ProxyPassword Secret `json:"proxy_password,omitzero"`
	// ProxyUsername: ProxyUsername stores the "proxy_username" field value.
	ProxyUsername string `json:"proxy_username,omitzero"`
	// RedirectURL: RedirectURL stores the "redirectUrl" field value.
	RedirectURL string `json:"redirectUrl,omitzero"`
	// Region: Region stores the "region" field value.
	Region string `json:"region,omitzero"`
	// ServerLocation: ServerLocation stores the "server_location" field value.
	ServerLocation string `json:"server_location,omitzero"`
	// Shop: Shop stores the "shop" field value.
	Shop string `json:"shop,omitzero"`
	// SiteName: SiteName stores the "site_name" field value.
	SiteName string `json:"site_name,omitzero"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
	// Subdomain: Subdomain stores the "subdomain" field value.
	Subdomain string `json:"subdomain,omitzero"`
	// Version: Version stores the "version" field value.
	Version string `json:"version,omitzero"`
	// YourDomain: YourDomain stores the "your-domain" field value.
	YourDomain string `json:"your-domain,omitzero"`
	// YourServer: YourServer stores the "your_server" field value.
	YourServer string `json:"your_server,omitzero"`
}
```

ConnectedAccountCreateRequestStateVal carries JSON request parameters sent to the Composio API (COMPANYDOMAIN, account_id, account_url, api_url, and more).

**Campos:**

- `Companydomain` (`string`) — tag ``json:"COMPANYDOMAIN,omitzero"``: Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
- `AccountID` (`string`) — tag ``json:"account_id,omitzero"``: AccountID: AccountID stores the "account_id" field value.
- `AccountURL` (`string`) — tag ``json:"account_url,omitzero"``: AccountURL: AccountURL stores the "account_url" field value.
- `APIURL` (`string`) — tag ``json:"api_url,omitzero"``: APIURL: APIURL stores the "api_url" field value.
- `AuthURI` (`string`) — tag ``json:"authUri,omitzero"``: AuthURI: AuthURI stores the "authUri" field value.
- `BaseURL` (`string`) — tag ``json:"base_url,omitzero"``: BaseURL: BaseURL stores the "base_url" field value.
- `BorneoDashboardURL` (`string`) — tag ``json:"borneo_dashboard_url,omitzero"``: BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
- `CallbackURL` (`string`) — tag ``json:"callbackUrl,omitzero"``: CallbackURL: CallbackURL stores the "callbackUrl" field value.
- `CallbackURLAlt` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
- `ConsumerKey` (`string`) — tag ``json:"consumer_key,omitzero"``: ConsumerKey: ConsumerKey stores the "consumer_key" field value.
- `Dc` (`string`) — tag ``json:"dc,omitzero"``: Dc: Dc stores the "dc" field value.
- `DisplayName` (`string`) — tag ``json:"displayName,omitzero"``: DisplayName: DisplayName stores the "displayName" field value.
- `Domain` (`string`) — tag ``json:"domain,omitzero"``: Domain: Domain stores the "domain" field value.
- `Error` (`string`) — tag ``json:"error,omitzero"``: Error: Error stores the "error" field value.
- `ErrorDescription` (`string`) — tag ``json:"error_description,omitzero"``: ErrorDescription: ErrorDescription stores the "error_description" field value.
- `ExpiredAt` (`string`) — tag ``json:"expired_at,omitzero"``: ExpiredAt: ExpiredAt stores the "expired_at" field value.
- `Extension` (`string`) — tag ``json:"extension,omitzero"``: Extension: Extension stores the "extension" field value.
- `FormAPIBaseURL` (`string`) — tag ``json:"form_api_base_url,omitzero"``: FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
- `InstanceEndpoint` (`string`) — tag ``json:"instanceEndpoint,omitzero"``: InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
- `InstanceName` (`string`) — tag ``json:"instanceName,omitzero"``: InstanceName: InstanceName stores the "instanceName" field value.
- `OAuthToken` (`Secret`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuthToken stores the "oauth_token" field value.
- `OAuthTokenSecret` (`Secret`) — tag ``json:"oauth_token_secret,omitzero"``: OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
- `OAuthVerifier` (`string`) — tag ``json:"oauth_verifier,omitzero"``: OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
- `ProxyPassword` (`Secret`) — tag ``json:"proxy_password,omitzero"``: ProxyPassword: ProxyPassword stores the "proxy_password" field value.
- `ProxyUsername` (`string`) — tag ``json:"proxy_username,omitzero"``: ProxyUsername: ProxyUsername stores the "proxy_username" field value.
- `RedirectURL` (`string`) — tag ``json:"redirectUrl,omitzero"``: RedirectURL: RedirectURL stores the "redirectUrl" field value.
- `Region` (`string`) — tag ``json:"region,omitzero"``: Region: Region stores the "region" field value.
- `ServerLocation` (`string`) — tag ``json:"server_location,omitzero"``: ServerLocation: ServerLocation stores the "server_location" field value.
- `Shop` (`string`) — tag ``json:"shop,omitzero"``: Shop: Shop stores the "shop" field value.
- `SiteName` (`string`) — tag ``json:"site_name,omitzero"``: SiteName: SiteName stores the "site_name" field value.
- `Status` (`string`) — tag ``json:"status"``: Status: Status stores the "status" field value.
- `Subdomain` (`string`) — tag ``json:"subdomain,omitzero"``: Subdomain: Subdomain stores the "subdomain" field value.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Version stores the "version" field value.
- `YourDomain` (`string`) — tag ``json:"your-domain,omitzero"``: YourDomain: YourDomain stores the "your-domain" field value.
- `YourServer` (`string`) — tag ``json:"your_server,omitzero"``: YourServer: YourServer stores the "your_server" field value.

#### `type ConnectedAccountCreateResponse` (struct)

```go
type ConnectedAccountCreateResponse struct {
	// ConnectionData: The connection data of the connected account.
	ConnectionData *ConnectedAccountSummaryState `json:"connectionData"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// ID: The id of the connected account.
	ID string `json:"id"`
	// RedirectURI: DEPRECATED: This field will be removed in a future version.
	RedirectURI string `json:"redirect_uri"`
	// RedirectURL: DEPRECATED: This field will be removed in a future version.
	RedirectURL string `json:"redirect_url"`
	// Status: DEPRECATED: This field will be removed in a future version.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ConnectedAccountCreateResponse holds structured response data returned by the Composio API (connectionData, experimental, id, redirect_uri, and more).

**Campos:**

- `ConnectionData` (`*ConnectedAccountSummaryState`) — tag ``json:"connectionData"``: ConnectionData: The connection data of the connected account.
- `Experimental` (`*ConnectedAccountSummaryExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.
- `ID` (`string`) — tag ``json:"id"``: ID: The id of the connected account.
- `RedirectURI` (`string`) — tag ``json:"redirect_uri"``: RedirectURI: DEPRECATED: This field will be removed in a future version.
- `RedirectURL` (`string`) — tag ``json:"redirect_url"``: RedirectURL: DEPRECATED: This field will be removed in a future version.
- `Status` (`string`) — tag ``json:"status"``: Status: DEPRECATED: This field will be removed in a future version.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ConnectedAccountCreateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ConnectedAccountCreateResponse, merging preserved Extra fields.

```go
func (v *ConnectedAccountCreateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ConnectedAccountCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ConnectedAccountDeleteOptions` (struct)

```go
type ConnectedAccountDeleteOptions struct {
	// RevokeOnDelete sets the "revoke_on_delete" query parameter.
	RevokeOnDelete *bool
}
```

ConnectedAccountDeleteOptions holds URL query filters for [ConnectedAccountsService.Delete].

**Campos:**

- `RevokeOnDelete` (`*bool`): RevokeOnDelete sets the "revoke_on_delete" query parameter.

#### `type ConnectedAccountDeleteResponse` (struct)

```go
type ConnectedAccountDeleteResponse struct {
	// RevokeJobID: Identifier of the background revoke job started for this delete.
	RevokeJobID string `json:"revoke_job_id,omitzero"`
	// Success: Indicates whether the connected account was successfully deleted.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ConnectedAccountDeleteResponse holds structured response data returned by the Composio API (revoke_job_id, success).

**Campos:**

- `RevokeJobID` (`string`) — tag ``json:"revoke_job_id,omitzero"``: RevokeJobID: Identifier of the background revoke job started for this delete.
- `Success` (`bool`) — tag ``json:"success"``: Success: Indicates whether the connected account was successfully deleted.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ConnectedAccountDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ConnectedAccountDeleteResponse, merging preserved Extra fields.

```go
func (v *ConnectedAccountDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ConnectedAccountDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ConnectedAccountListOptions` (struct)

```go
type ConnectedAccountListOptions struct {
	// ToolkitSlugs sets the "toolkit_slugs" query parameter.
	ToolkitSlugs []string
	// Statuses sets the "statuses" query parameter.
	Statuses []string
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit float64
	// UserIDs sets the "user_ids" query parameter.
	UserIDs []string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs []string
	// ConnectedAccountIDs sets the "connected_account_ids" query parameter.
	ConnectedAccountIDs []string
	// OrderBy sets the "order_by" query parameter.
	OrderBy string
	// OrderDirection sets the "order_direction" query parameter.
	OrderDirection string
	// AccountType sets the "account_type" query parameter.
	AccountType string
}
```

ConnectedAccountListOptions holds URL query filters for [ConnectedAccountsService.List].

**Campos:**

- `ToolkitSlugs` (`[]string`): ToolkitSlugs sets the "toolkit_slugs" query parameter.
- `Statuses` (`[]string`): Statuses sets the "statuses" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `UserIDs` (`[]string`): UserIDs sets the "user_ids" query parameter.
- `AuthConfigIDs` (`[]string`): AuthConfigIDs sets the "auth_config_ids" query parameter.
- `ConnectedAccountIDs` (`[]string`): ConnectedAccountIDs sets the "connected_account_ids" query parameter.
- `OrderBy` (`string`): OrderBy sets the "order_by" query parameter.
- `OrderDirection` (`string`): OrderDirection sets the "order_direction" query parameter.
- `AccountType` (`string`): AccountType sets the "account_type" query parameter.

#### `type ConnectedAccountSummary` (struct)

```go
type ConnectedAccountSummary struct {
	// Alias: A user-defined alias for the connected account.
	Alias string `json:"alias"`
	// AuthScheme: Duplicates state.authScheme. Kept for backward compatibility with existing readers; use state.authScheme instead.
	AuthScheme string `json:"authScheme,omitzero"`
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *ConnectedAccountSummaryAuthConfig `json:"auth_config"`
	// CreatedAt: The created at of the connection.
	CreatedAt string `json:"created_at"`
	// Data: This is deprecated, use `state` instead.
	Data json.RawMessage `json:"data"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// ID: The id of the connection.
	ID string `json:"id"`
	// IsDisabled: Whether the connection is disabled.
	IsDisabled bool `json:"is_disabled"`
	// State: The state of the connection.
	State *ConnectedAccountSummaryState `json:"state"`
	// Status: The status of the connection.
	Status string `json:"status"`
	// StatusReason: The reason the connection status changed.
	StatusReason string `json:"status_reason"`
	// TestRequestEndpoint: The endpoint to make test request for verification.
	TestRequestEndpoint string `json:"test_request_endpoint,omitzero"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *AuthConfigCreateResponseToolkit `json:"toolkit"`
	// UpdatedAt: The updated at of the connection.
	UpdatedAt string `json:"updated_at"`
	// UserID: This is deprecated, we will not be providing userId from this api anymore, you will only be able to read via userId not get it back.
	UserID string `json:"user_id,omitzero"`
	// WordID: A short, token-friendly identifier for multi-account disambiguation, typically toolkit-prefixed with 1-2 words (e.g., "gmail_red-castle").
	WordID string `json:"word_id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ConnectedAccountSummary holds structured response data returned by the Composio API (alias, authScheme, auth_config, created_at, and more).

**Campos:**

- `Alias` (`string`) — tag ``json:"alias"``: Alias: A user-defined alias for the connected account.
- `AuthScheme` (`string`) — tag ``json:"authScheme,omitzero"``: AuthScheme: Duplicates state.authScheme. Kept for backward compatibility with existing readers; use state.authScheme instead.
- `AuthConfig` (`*ConnectedAccountSummaryAuthConfig`) — tag ``json:"auth_config"``: AuthConfig: AuthConfig stores the "auth_config" field value.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: The created at of the connection.
- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data: This is deprecated, use `state` instead.
- `Experimental` (`*ConnectedAccountSummaryExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.
- `ID` (`string`) — tag ``json:"id"``: ID: The id of the connection.
- `IsDisabled` (`bool`) — tag ``json:"is_disabled"``: IsDisabled: Whether the connection is disabled.
- `State` (`*ConnectedAccountSummaryState`) — tag ``json:"state"``: State: The state of the connection.
- `Status` (`string`) — tag ``json:"status"``: Status: The status of the connection.
- `StatusReason` (`string`) — tag ``json:"status_reason"``: StatusReason: The reason the connection status changed.
- `TestRequestEndpoint` (`string`) — tag ``json:"test_request_endpoint,omitzero"``: TestRequestEndpoint: The endpoint to make test request for verification.
- `Toolkit` (`*AuthConfigCreateResponseToolkit`) — tag ``json:"toolkit"``: Toolkit: Toolkit stores the "toolkit" field value.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: The updated at of the connection.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: This is deprecated, we will not be providing userId from this api anymore, you will only be able to read via userId not get it back.
- `WordID` (`string`) — tag ``json:"word_id"``: WordID: A short, token-friendly identifier for multi-account disambiguation, typically toolkit-prefixed with 1-2 words (e.g., "gmail_red-castle").
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ConnectedAccountSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ConnectedAccountSummary, merging preserved Extra fields.

```go
func (v *ConnectedAccountSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ConnectedAccountSummary, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ConnectedAccountSummaryAuthConfig` (struct)

```go
type ConnectedAccountSummaryAuthConfig struct {
	// AuthScheme: the authScheme is part of the connection state use it there.
	AuthScheme string `json:"auth_scheme"`
	// ID: The id of the auth config.
	ID string `json:"id"`
	// IsComposioManaged: Whether the auth config is managed by Composio.
	IsComposioManaged bool `json:"is_composio_managed"`
	// IsDisabled: Whether the auth config is disabled.
	IsDisabled bool `json:"is_disabled"`
}
```

ConnectedAccountSummaryAuthConfig holds structured response data returned by the Composio API (auth_scheme, id, is_composio_managed, is_disabled).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme"``: AuthScheme: the authScheme is part of the connection state use it there.
- `ID` (`string`) — tag ``json:"id"``: ID: The id of the auth config.
- `IsComposioManaged` (`bool`) — tag ``json:"is_composio_managed"``: IsComposioManaged: Whether the auth config is managed by Composio.
- `IsDisabled` (`bool`) — tag ``json:"is_disabled"``: IsDisabled: Whether the auth config is disabled.

#### `type ConnectedAccountSummaryExperimental` (struct)

```go
type ConnectedAccountSummaryExperimental struct {
	// AccountType: Sharing model for this connected account.
	AccountType string `json:"account_type"`
	// ACLConfigForShared: Access control for SHARED connections.
	ACLConfigForShared *ConnectedAccountSummaryForShared `json:"acl_config_for_shared,omitzero"`
}
```

ConnectedAccountSummaryExperimental holds structured response data returned by the Composio API (account_type, acl_config_for_shared).

**Campos:**

- `AccountType` (`string`) — tag ``json:"account_type"``: AccountType: Sharing model for this connected account.
- `ACLConfigForShared` (`*ConnectedAccountSummaryForShared`) — tag ``json:"acl_config_for_shared,omitzero"``: ACLConfigForShared: Access control for SHARED connections.

#### `type ConnectedAccountSummaryForShared` (struct)

```go
type ConnectedAccountSummaryForShared struct {
	// AllowAllUsers: AllowAllUsers stores the "allow_all_users" field value.
	AllowAllUsers bool `json:"allow_all_users"`
	// AllowedUserIDs: Deprecated: this list will no longer be returned in responses.
	AllowedUserIDs []string `json:"allowed_user_ids,omitzero"`
	// NotAllowedUserIDs: Deprecated: this list will no longer be returned in responses.
	NotAllowedUserIDs []string `json:"not_allowed_user_ids,omitzero"`
}
```

ConnectedAccountSummaryForShared holds structured response data returned by the Composio API (allow_all_users, allowed_user_ids, not_allowed_user_ids).

**Campos:**

- `AllowAllUsers` (`bool`) — tag ``json:"allow_all_users"``: AllowAllUsers: AllowAllUsers stores the "allow_all_users" field value.
- `AllowedUserIDs` (`[]string`) — tag ``json:"allowed_user_ids,omitzero"``: AllowedUserIDs: Deprecated: this list will no longer be returned in responses.
- `NotAllowedUserIDs` (`[]string`) — tag ``json:"not_allowed_user_ids,omitzero"``: NotAllowedUserIDs: Deprecated: this list will no longer be returned in responses.

#### `type ConnectedAccountSummaryState` (struct)

```go
type ConnectedAccountSummaryState struct {
	// AuthScheme: AuthScheme stores the "authScheme" field value.
	AuthScheme string `json:"authScheme"`
	// Val: Val stores the "val" field value.
	Val *ConnectedAccountSummaryStateVal `json:"val"`
}
```

ConnectedAccountSummaryState holds structured response data returned by the Composio API (authScheme, val).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"authScheme"``: AuthScheme: AuthScheme stores the "authScheme" field value.
- `Val` (`*ConnectedAccountSummaryStateVal`) — tag ``json:"val"``: Val: Val stores the "val" field value.

#### `type ConnectedAccountSummaryStateVal` (struct)

```go
type ConnectedAccountSummaryStateVal struct {
	// Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
	Companydomain string `json:"COMPANYDOMAIN,omitzero"`
	// AccountID: AccountID stores the "account_id" field value.
	AccountID string `json:"account_id,omitzero"`
	// AccountURL: AccountURL stores the "account_url" field value.
	AccountURL string `json:"account_url,omitzero"`
	// APIURL: APIURL stores the "api_url" field value.
	APIURL string `json:"api_url,omitzero"`
	// AuthURI: AuthURI stores the "authUri" field value.
	AuthURI string `json:"authUri,omitzero"`
	// BaseURL: BaseURL stores the "base_url" field value.
	BaseURL string `json:"base_url,omitzero"`
	// BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
	BorneoDashboardURL string `json:"borneo_dashboard_url,omitzero"`
	// CallbackURL: CallbackURL stores the "callbackUrl" field value.
	CallbackURL string `json:"callbackUrl,omitzero"`
	// CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
	CallbackURLAlt string `json:"callback_url,omitzero"`
	// ConsumerKey: ConsumerKey stores the "consumer_key" field value.
	ConsumerKey string `json:"consumer_key,omitzero"`
	// Dc: Dc stores the "dc" field value.
	Dc string `json:"dc,omitzero"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName,omitzero"`
	// Domain: Domain stores the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// Error: Error stores the "error" field value.
	Error string `json:"error,omitzero"`
	// ErrorDescription: ErrorDescription stores the "error_description" field value.
	ErrorDescription string `json:"error_description,omitzero"`
	// ExpiredAt: ExpiredAt stores the "expired_at" field value.
	ExpiredAt string `json:"expired_at,omitzero"`
	// Extension: Extension stores the "extension" field value.
	Extension string `json:"extension,omitzero"`
	// FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
	FormAPIBaseURL string `json:"form_api_base_url,omitzero"`
	// InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
	InstanceEndpoint string `json:"instanceEndpoint,omitzero"`
	// InstanceName: InstanceName stores the "instanceName" field value.
	InstanceName string `json:"instanceName,omitzero"`
	// OAuthToken: OAuthToken stores the "oauth_token" field value.
	OAuthToken Secret `json:"oauth_token,omitzero"`
	// OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
	OAuthTokenSecret Secret `json:"oauth_token_secret,omitzero"`
	// OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
	OAuthVerifier string `json:"oauth_verifier,omitzero"`
	// ProxyPassword: ProxyPassword stores the "proxy_password" field value.
	ProxyPassword Secret `json:"proxy_password,omitzero"`
	// ProxyUsername: ProxyUsername stores the "proxy_username" field value.
	ProxyUsername string `json:"proxy_username,omitzero"`
	// RedirectURL: RedirectURL stores the "redirectUrl" field value.
	RedirectURL string `json:"redirectUrl,omitzero"`
	// Region: Region stores the "region" field value.
	Region string `json:"region,omitzero"`
	// ServerLocation: ServerLocation stores the "server_location" field value.
	ServerLocation string `json:"server_location,omitzero"`
	// Shop: Shop stores the "shop" field value.
	Shop string `json:"shop,omitzero"`
	// SiteName: SiteName stores the "site_name" field value.
	SiteName string `json:"site_name,omitzero"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
	// Subdomain: Subdomain stores the "subdomain" field value.
	Subdomain string `json:"subdomain,omitzero"`
	// Version: Version stores the "version" field value.
	Version string `json:"version,omitzero"`
	// YourDomain: YourDomain stores the "your-domain" field value.
	YourDomain string `json:"your-domain,omitzero"`
	// YourServer: YourServer stores the "your_server" field value.
	YourServer string `json:"your_server,omitzero"`
}
```

ConnectedAccountSummaryStateVal holds structured response data returned by the Composio API (COMPANYDOMAIN, account_id, account_url, api_url, and more).

**Campos:**

- `Companydomain` (`string`) — tag ``json:"COMPANYDOMAIN,omitzero"``: Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
- `AccountID` (`string`) — tag ``json:"account_id,omitzero"``: AccountID: AccountID stores the "account_id" field value.
- `AccountURL` (`string`) — tag ``json:"account_url,omitzero"``: AccountURL: AccountURL stores the "account_url" field value.
- `APIURL` (`string`) — tag ``json:"api_url,omitzero"``: APIURL: APIURL stores the "api_url" field value.
- `AuthURI` (`string`) — tag ``json:"authUri,omitzero"``: AuthURI: AuthURI stores the "authUri" field value.
- `BaseURL` (`string`) — tag ``json:"base_url,omitzero"``: BaseURL: BaseURL stores the "base_url" field value.
- `BorneoDashboardURL` (`string`) — tag ``json:"borneo_dashboard_url,omitzero"``: BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
- `CallbackURL` (`string`) — tag ``json:"callbackUrl,omitzero"``: CallbackURL: CallbackURL stores the "callbackUrl" field value.
- `CallbackURLAlt` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
- `ConsumerKey` (`string`) — tag ``json:"consumer_key,omitzero"``: ConsumerKey: ConsumerKey stores the "consumer_key" field value.
- `Dc` (`string`) — tag ``json:"dc,omitzero"``: Dc: Dc stores the "dc" field value.
- `DisplayName` (`string`) — tag ``json:"displayName,omitzero"``: DisplayName: DisplayName stores the "displayName" field value.
- `Domain` (`string`) — tag ``json:"domain,omitzero"``: Domain: Domain stores the "domain" field value.
- `Error` (`string`) — tag ``json:"error,omitzero"``: Error: Error stores the "error" field value.
- `ErrorDescription` (`string`) — tag ``json:"error_description,omitzero"``: ErrorDescription: ErrorDescription stores the "error_description" field value.
- `ExpiredAt` (`string`) — tag ``json:"expired_at,omitzero"``: ExpiredAt: ExpiredAt stores the "expired_at" field value.
- `Extension` (`string`) — tag ``json:"extension,omitzero"``: Extension: Extension stores the "extension" field value.
- `FormAPIBaseURL` (`string`) — tag ``json:"form_api_base_url,omitzero"``: FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
- `InstanceEndpoint` (`string`) — tag ``json:"instanceEndpoint,omitzero"``: InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
- `InstanceName` (`string`) — tag ``json:"instanceName,omitzero"``: InstanceName: InstanceName stores the "instanceName" field value.
- `OAuthToken` (`Secret`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuthToken stores the "oauth_token" field value.
- `OAuthTokenSecret` (`Secret`) — tag ``json:"oauth_token_secret,omitzero"``: OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
- `OAuthVerifier` (`string`) — tag ``json:"oauth_verifier,omitzero"``: OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
- `ProxyPassword` (`Secret`) — tag ``json:"proxy_password,omitzero"``: ProxyPassword: ProxyPassword stores the "proxy_password" field value.
- `ProxyUsername` (`string`) — tag ``json:"proxy_username,omitzero"``: ProxyUsername: ProxyUsername stores the "proxy_username" field value.
- `RedirectURL` (`string`) — tag ``json:"redirectUrl,omitzero"``: RedirectURL: RedirectURL stores the "redirectUrl" field value.
- `Region` (`string`) — tag ``json:"region,omitzero"``: Region: Region stores the "region" field value.
- `ServerLocation` (`string`) — tag ``json:"server_location,omitzero"``: ServerLocation: ServerLocation stores the "server_location" field value.
- `Shop` (`string`) — tag ``json:"shop,omitzero"``: Shop: Shop stores the "shop" field value.
- `SiteName` (`string`) — tag ``json:"site_name,omitzero"``: SiteName: SiteName stores the "site_name" field value.
- `Status` (`string`) — tag ``json:"status"``: Status: Status stores the "status" field value.
- `Subdomain` (`string`) — tag ``json:"subdomain,omitzero"``: Subdomain: Subdomain stores the "subdomain" field value.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Version stores the "version" field value.
- `YourDomain` (`string`) — tag ``json:"your-domain,omitzero"``: YourDomain: YourDomain stores the "your-domain" field value.
- `YourServer` (`string`) — tag ``json:"your_server,omitzero"``: YourServer: YourServer stores the "your_server" field value.

#### `type ConnectedAccountUpdateRequest` (struct)

```go
type ConnectedAccountUpdateRequest struct {
	// Alias: A human-readable alias for this connected account.
	Alias string `json:"alias,omitzero"`
	// Connection: Connection stores the "connection" field value.
	Connection *ConnectedAccountUpdateRequestConnection `json:"connection,omitzero"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountUpdateRequestExperimental `json:"experimental,omitzero"`
}
```

ConnectedAccountUpdateRequest carries JSON request parameters sent to the Composio API (alias, connection, experimental).

**Campos:**

- `Alias` (`string`) — tag ``json:"alias,omitzero"``: Alias: A human-readable alias for this connected account.
- `Connection` (`*ConnectedAccountUpdateRequestConnection`) — tag ``json:"connection,omitzero"``: Connection: Connection stores the "connection" field value.
- `Experimental` (`*ConnectedAccountUpdateRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.

#### `type ConnectedAccountUpdateRequestConnection` (struct)

```go
type ConnectedAccountUpdateRequestConnection struct {
	// State: State stores the "state" field value.
	State *ConnectedAccountUpdateRequestConnectionState `json:"state"`
}
```

ConnectedAccountUpdateRequestConnection carries JSON request parameters sent to the Composio API (state).

**Campos:**

- `State` (`*ConnectedAccountUpdateRequestConnectionState`) — tag ``json:"state"``: State: State stores the "state" field value.

#### `type ConnectedAccountUpdateRequestConnectionState` (struct)

```go
type ConnectedAccountUpdateRequestConnectionState struct {
	// AuthScheme: The auth scheme of the connected account.
	AuthScheme string `json:"authScheme"`
	// Val: Credential fields to update.
	Val *ConnectedAccountUpdateRequestStateVal `json:"val"`
}
```

ConnectedAccountUpdateRequestConnectionState carries JSON request parameters sent to the Composio API (authScheme, val).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"authScheme"``: AuthScheme: The auth scheme of the connected account.
- `Val` (`*ConnectedAccountUpdateRequestStateVal`) — tag ``json:"val"``: Val: Credential fields to update.

#### `type ConnectedAccountUpdateRequestExperimental` (struct)

```go
type ConnectedAccountUpdateRequestExperimental struct {
	// ACLConfigForShared: Access control for SHARED connections.
	ACLConfigForShared *ConnectedAccountCreateRequestForShared `json:"acl_config_for_shared,omitzero"`
}
```

ConnectedAccountUpdateRequestExperimental carries JSON request parameters sent to the Composio API (acl_config_for_shared).

**Campos:**

- `ACLConfigForShared` (`*ConnectedAccountCreateRequestForShared`) — tag ``json:"acl_config_for_shared,omitzero"``: ACLConfigForShared: Access control for SHARED connections.

#### `type ConnectedAccountUpdateRequestStateVal` (struct)

```go
type ConnectedAccountUpdateRequestStateVal struct {
	// APIKey: APIKey stores the "api_key" field value.
	APIKey Secret `json:"api_key,omitzero"`
	// APIKeyPrefix: APIKeyPrefix stores the "api_key_prefix" field value.
	APIKeyPrefix string `json:"api_key_prefix,omitzero"`
	// ApplicationID: ApplicationID stores the "application_id" field value.
	ApplicationID string `json:"application_id,omitzero"`
	// BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
	BasicEncoded string `json:"basic_encoded,omitzero"`
	// BearerToken: BearerToken stores the "bearer_token" field value.
	BearerToken Secret `json:"bearer_token,omitzero"`
	// CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
	CredentialsJSON string `json:"credentials_json,omitzero"`
	// GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
	GenericAPIKey Secret `json:"generic_api_key,omitzero"`
	// GenericID: GenericID stores the "generic_id" field value.
	GenericID string `json:"generic_id,omitzero"`
	// GenericSecret: GenericSecret stores the "generic_secret" field value.
	GenericSecret Secret `json:"generic_secret,omitzero"`
	// GenericToken: GenericToken stores the "generic_token" field value.
	GenericToken Secret `json:"generic_token,omitzero"`
	// InstallationID: InstallationID stores the "installation_id" field value.
	InstallationID string `json:"installation_id,omitzero"`
	// Password: Password stores the "password" field value.
	Password Secret `json:"password,omitzero"`
	// PrivateKey: PrivateKey stores the "private_key" field value.
	PrivateKey Secret `json:"private_key,omitzero"`
	// Token: Token stores the "token" field value.
	Token Secret `json:"token,omitzero"`
	// UserAgent: UserAgent stores the "user_agent" field value.
	UserAgent string `json:"user_agent,omitzero"`
	// Username: Username stores the "username" field value.
	Username string `json:"username,omitzero"`
}
```

ConnectedAccountUpdateRequestStateVal carries JSON request parameters sent to the Composio API (api_key, api_key_prefix, application_id, basic_encoded, and more).

**Campos:**

- `APIKey` (`Secret`) — tag ``json:"api_key,omitzero"``: APIKey: APIKey stores the "api_key" field value.
- `APIKeyPrefix` (`string`) — tag ``json:"api_key_prefix,omitzero"``: APIKeyPrefix: APIKeyPrefix stores the "api_key_prefix" field value.
- `ApplicationID` (`string`) — tag ``json:"application_id,omitzero"``: ApplicationID: ApplicationID stores the "application_id" field value.
- `BasicEncoded` (`string`) — tag ``json:"basic_encoded,omitzero"``: BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
- `BearerToken` (`Secret`) — tag ``json:"bearer_token,omitzero"``: BearerToken: BearerToken stores the "bearer_token" field value.
- `CredentialsJSON` (`string`) — tag ``json:"credentials_json,omitzero"``: CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
- `GenericAPIKey` (`Secret`) — tag ``json:"generic_api_key,omitzero"``: GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
- `GenericID` (`string`) — tag ``json:"generic_id,omitzero"``: GenericID: GenericID stores the "generic_id" field value.
- `GenericSecret` (`Secret`) — tag ``json:"generic_secret,omitzero"``: GenericSecret: GenericSecret stores the "generic_secret" field value.
- `GenericToken` (`Secret`) — tag ``json:"generic_token,omitzero"``: GenericToken: GenericToken stores the "generic_token" field value.
- `InstallationID` (`string`) — tag ``json:"installation_id,omitzero"``: InstallationID: InstallationID stores the "installation_id" field value.
- `Password` (`Secret`) — tag ``json:"password,omitzero"``: Password: Password stores the "password" field value.
- `PrivateKey` (`Secret`) — tag ``json:"private_key,omitzero"``: PrivateKey: PrivateKey stores the "private_key" field value.
- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token: Token stores the "token" field value.
- `UserAgent` (`string`) — tag ``json:"user_agent,omitzero"``: UserAgent: UserAgent stores the "user_agent" field value.
- `Username` (`string`) — tag ``json:"username,omitzero"``: Username: Username stores the "username" field value.

#### `type ConnectedAccountUpdateResponse` (struct)

```go
type ConnectedAccountUpdateResponse struct {
	// ID: The unique identifier of the updated connected account.
	ID string `json:"id"`
	// Status: The current status of the connected account after the update (ACTIVE, EXPIRED, INACTIVE, etc.).
	Status string `json:"status"`
	// Success: Whether the update was successful.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ConnectedAccountUpdateResponse holds structured response data returned by the Composio API (id, status, success).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: The unique identifier of the updated connected account.
- `Status` (`string`) — tag ``json:"status"``: Status: The current status of the connected account after the update (ACTIVE, EXPIRED, INACTIVE, etc.).
- `Success` (`bool`) — tag ``json:"success"``: Success: Whether the update was successful.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ConnectedAccountUpdateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ConnectedAccountUpdateResponse, merging preserved Extra fields.

```go
func (v *ConnectedAccountUpdateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ConnectedAccountUpdateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ConnectedAccountsService` (struct)

```go
type ConnectedAccountsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ConnectedAccountsService exposes Composio Platform API v3.1 endpoints for ConnectedAccounts.

**Métodos:**

```go
func (s *ConnectedAccountsService) All(ctx context.Context, opts *ConnectedAccountListOptions) iter.Seq2[ConnectedAccountSummary, error]
```

- **Parâmetros:** `ctx context.Context`, `opts *ConnectedAccountListOptions`
- **Retornos:** `iter.Seq2[ConnectedAccountSummary, error]`

All iterates over all items from [ConnectedAccountsService.List] across cursor pages.

```go
func (s *ConnectedAccountsService) CompleteAuth(ctx context.Context, in CompleteAuthRequest) (CompleteAuthResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CompleteAuthRequest`
- **Retornos:** `CompleteAuthResponse`, `*Response`, `error`

CompleteAuth calls POST /api/v3.1/connected_accounts/complete_auth.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ConnectedAccountsService) Create(ctx context.Context, in ConnectedAccountCreateRequest) (ConnectedAccountCreateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ConnectedAccountCreateRequest`
- **Retornos:** `ConnectedAccountCreateResponse`, `*Response`, `error`

Create calls POST /api/v3.1/connected_accounts.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ConnectedAccountsService) Delete(ctx context.Context, nanoID string, opts *ConnectedAccountDeleteOptions) (ConnectedAccountDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `opts *ConnectedAccountDeleteOptions`
- **Retornos:** `ConnectedAccountDeleteResponse`, `*Response`, `error`

Delete calls DELETE /api/v3.1/connected_accounts/{nanoid}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ConnectedAccountsService) Get(ctx context.Context, nanoID string) (ConnectedAccount, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`
- **Retornos:** `ConnectedAccount`, `*Response`, `error`

Get calls GET /api/v3.1/connected_accounts/{nanoid}.

```go
func (s *ConnectedAccountsService) Link(ctx context.Context, in ConnectLinkRequest) (ConnectLinkResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ConnectLinkRequest`
- **Retornos:** `ConnectLinkResponse`, `*Response`, `error`

Link calls POST /api/v3.1/connected_accounts/link.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ConnectedAccountsService) List(ctx context.Context, opts *ConnectedAccountListOptions) (Page[ConnectedAccountSummary], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *ConnectedAccountListOptions`
- **Retornos:** `Page[ConnectedAccountSummary]`, `*Response`, `error`

List calls GET /api/v3.1/connected_accounts.

```go
func (s *ConnectedAccountsService) Refresh(ctx context.Context, nanoID string, in AccountRefreshRequest, opts *AccountRefreshOptions) (AccountRefreshResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `in AccountRefreshRequest`, `opts *AccountRefreshOptions`
- **Retornos:** `AccountRefreshResponse`, `*Response`, `error`

Refresh calls POST /api/v3.1/connected_accounts/{nanoid}/refresh.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *ConnectedAccountsService) Revoke(ctx context.Context, nanoID string) (AccountRevokeResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`
- **Retornos:** `AccountRevokeResponse`, `*Response`, `error`

Revoke calls POST /api/v3.1/connected_accounts/{nanoid}/revoke.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ConnectedAccountsService) Update(ctx context.Context, nanoID string, in ConnectedAccountUpdateRequest) (ConnectedAccountUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `in ConnectedAccountUpdateRequest`
- **Retornos:** `ConnectedAccountUpdateResponse`, `*Response`, `error`

Update calls PATCH /api/v3.1/connected_accounts/{nanoid}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ConnectedAccountsService) UpdateStatus(ctx context.Context, nanoID string, in AccountStatusRequest) (SuccessResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `in AccountStatusRequest`
- **Retornos:** `SuccessResult`, `*Response`, `error`

UpdateStatus calls PATCH /api/v3.1/connected_accounts/{nanoId}/status.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

#### `type CustomToolkitCreateRequest` (struct)

```go
type CustomToolkitCreateRequest struct {
	// AuthSchemes: How users authenticate to the MCP server.
	AuthSchemes []CustomToolkitCreateRequestAuthSchemesItem `json:"auth_schemes"`
	// CallbackURL: URL to send the user to after they connect.
	CallbackURL string `json:"callback_url,omitzero"`
	// LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
	LogoFile *CustomToolkitCreateRequestLogoFile `json:"logo_file,omitzero"`
	// MCPURL: MCP server URL.
	MCPURL string `json:"mcp_url"`
	// Name: Display name of the toolkit.
	Name string `json:"name"`
	// UserID: "all" to share the toolkit with every user in the project, or a user ID to make it private to that user.
	UserID string `json:"user_id"`
}
```

CustomToolkitCreateRequest carries JSON request parameters sent to the Composio API (auth_schemes, callback_url, logo_file, mcp_url, and more).

**Campos:**

- `AuthSchemes` (`[]CustomToolkitCreateRequestAuthSchemesItem`) — tag ``json:"auth_schemes"``: AuthSchemes: How users authenticate to the MCP server.
- `CallbackURL` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURL: URL to send the user to after they connect.
- `LogoFile` (`*CustomToolkitCreateRequestLogoFile`) — tag ``json:"logo_file,omitzero"``: LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
- `MCPURL` (`string`) — tag ``json:"mcp_url"``: MCPURL: MCP server URL.
- `Name` (`string`) — tag ``json:"name"``: Name: Display name of the toolkit.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: "all" to share the toolkit with every user in the project, or a user ID to make it private to that user.

**Métodos:**

```go
func (v CustomToolkitCreateRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CustomToolkitCreateRequest ensuring required AuthSchemes
never serializes as JSON null without mutating the caller's value.

#### `type CustomToolkitCreateRequestAdditionalFields` (struct)

```go
type CustomToolkitCreateRequestAdditionalFields struct {
	// GenericID: GenericID stores the "generic_id" field value.
	GenericID *CustomToolkitCreateRequestGenericID `json:"generic_id"`
}
```

CustomToolkitCreateRequestAdditionalFields carries JSON request parameters sent to the Composio API (generic_id).

**Campos:**

- `GenericID` (`*CustomToolkitCreateRequestGenericID`) — tag ``json:"generic_id"``: GenericID: GenericID stores the "generic_id" field value.

#### `type CustomToolkitCreateRequestAuthSchemesItem` (struct)

```go
type CustomToolkitCreateRequestAuthSchemesItem struct {
	// AdditionalFields: Additional values each user enters when connecting.
	AdditionalFields *CustomToolkitCreateRequestAdditionalFields `json:"additional_fields,omitzero"`
	// APIKeyField: Label and help text for the API key input on the connect page.
	APIKeyField *CustomToolkitCreateRequestGenericID `json:"api_key_field,omitzero"`
	// DiscoveryURL: OAuth authorization server metadata URL, for example https://<auth server host>/.well-known/oauth-authorization-server. Use the URL your.
	DiscoveryURL string `json:"discovery_url"`
	// Headers: Headers sent to the MCP server.
	Headers json.RawMessage `json:"headers"`
	// Mode: Mode stores the "mode" field value.
	Mode string `json:"mode"`
}
```

CustomToolkitCreateRequestAuthSchemesItem carries JSON request parameters sent to the Composio API (additional_fields, api_key_field, discovery_url, headers, and more).

**Campos:**

- `AdditionalFields` (`*CustomToolkitCreateRequestAdditionalFields`) — tag ``json:"additional_fields,omitzero"``: AdditionalFields: Additional values each user enters when connecting.
- `APIKeyField` (`*CustomToolkitCreateRequestGenericID`) — tag ``json:"api_key_field,omitzero"``: APIKeyField: Label and help text for the API key input on the connect page.
- `DiscoveryURL` (`string`) — tag ``json:"discovery_url"``: DiscoveryURL: OAuth authorization server metadata URL, for example https://<auth server host>/.well-known/oauth-authorization-server. Use the URL your.
- `Headers` (`json.RawMessage`) — tag ``json:"headers"``: Headers: Headers sent to the MCP server.
- `Mode` (`string`) — tag ``json:"mode"``: Mode: Mode stores the "mode" field value.

#### `type CustomToolkitCreateRequestGenericID` (struct)

```go
type CustomToolkitCreateRequestGenericID struct {
	// Description: Help text below the input.
	Description string `json:"description,omitzero"`
	// DisplayName: Label shown to the user connecting their account.
	DisplayName string `json:"display_name"`
}
```

CustomToolkitCreateRequestGenericID carries JSON request parameters sent to the Composio API (description, display_name).

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Help text below the input.
- `DisplayName` (`string`) — tag ``json:"display_name"``: DisplayName: Label shown to the user connecting their account.

#### `type CustomToolkitCreateRequestLogoFile` (struct)

```go
type CustomToolkitCreateRequestLogoFile struct {
	// Content: Base64-encoded image, max 3MB decoded.
	Content string `json:"content"`
	// MIMEType: Image MIME type.
	MIMEType string `json:"mime_type"`
}
```

CustomToolkitCreateRequestLogoFile carries JSON request parameters sent to the Composio API (content, mime_type).

**Campos:**

- `Content` (`string`) — tag ``json:"content"``: Content: Base64-encoded image, max 3MB decoded.
- `MIMEType` (`string`) — tag ``json:"mime_type"``: MIMEType: Image MIME type.

#### `type CustomToolkitCreateResponse` (struct)

```go
type CustomToolkitCreateResponse struct {
	// ConnectLink: Link for a private toolkit's user to connect.
	ConnectLink *CustomToolkitCreateResponseConnectLink `json:"connect_link"`
	// Slug: Slug of the created toolkit.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomToolkitCreateResponse holds structured response data returned by the Composio API (connect_link, slug).

**Campos:**

- `ConnectLink` (`*CustomToolkitCreateResponseConnectLink`) — tag ``json:"connect_link"``: ConnectLink: Link for a private toolkit's user to connect.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Slug of the created toolkit.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v CustomToolkitCreateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CustomToolkitCreateResponse, merging preserved Extra fields.

```go
func (v *CustomToolkitCreateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CustomToolkitCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type CustomToolkitCreateResponseConnectLink` (struct)

```go
type CustomToolkitCreateResponseConnectLink struct {
	// ConnectedAccountID: Connected account for the user.
	ConnectedAccountID string `json:"connected_account_id"`
	// ExpiresAt: When the link expires (ISO 8601).
	ExpiresAt string `json:"expires_at"`
	// RedirectURL: Hosted connect page.
	RedirectURL string `json:"redirect_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomToolkitCreateResponseConnectLink holds structured response data returned by the Composio API (connected_account_id, expires_at, redirect_url).

**Campos:**

- `ConnectedAccountID` (`string`) — tag ``json:"connected_account_id"``: ConnectedAccountID: Connected account for the user.
- `ExpiresAt` (`string`) — tag ``json:"expires_at"``: ExpiresAt: When the link expires (ISO 8601).
- `RedirectURL` (`string`) — tag ``json:"redirect_url"``: RedirectURL: Hosted connect page.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v CustomToolkitCreateResponseConnectLink) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CustomToolkitCreateResponseConnectLink, merging preserved Extra fields.

```go
func (v *CustomToolkitCreateResponseConnectLink) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CustomToolkitCreateResponseConnectLink, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type CustomToolkitDeleteOptions` (struct)

```go
type CustomToolkitDeleteOptions struct {
	// RevokeOnDelete sets the "revoke_on_delete" query parameter.
	RevokeOnDelete *bool
}
```

CustomToolkitDeleteOptions holds URL query filters for [ToolkitsService.DeleteCustom].

**Campos:**

- `RevokeOnDelete` (`*bool`): RevokeOnDelete sets the "revoke_on_delete" query parameter.

#### `type CustomToolkitDeleteResponse` (struct)

```go
type CustomToolkitDeleteResponse struct {
	// AuthConfigsDeleted: Number of auth configs deleted.
	AuthConfigsDeleted float64 `json:"auth_configs_deleted"`
	// ConnectedAccountsDeleted: Number of connected accounts deleted.
	ConnectedAccountsDeleted float64 `json:"connected_accounts_deleted"`
	// Deleted: Whether the toolkit was deleted.
	Deleted bool `json:"deleted"`
	// RevokeJobIDs: Background revoke jobs started for this delete, one per auth config.
	RevokeJobIDs []string `json:"revoke_job_ids"`
	// Slug: Slug of the deleted toolkit.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomToolkitDeleteResponse holds structured response data returned by the Composio API (auth_configs_deleted, connected_accounts_deleted, deleted, revoke_job_ids, and more).

**Campos:**

- `AuthConfigsDeleted` (`float64`) — tag ``json:"auth_configs_deleted"``: AuthConfigsDeleted: Number of auth configs deleted.
- `ConnectedAccountsDeleted` (`float64`) — tag ``json:"connected_accounts_deleted"``: ConnectedAccountsDeleted: Number of connected accounts deleted.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted: Whether the toolkit was deleted.
- `RevokeJobIDs` (`[]string`) — tag ``json:"revoke_job_ids"``: RevokeJobIDs: Background revoke jobs started for this delete, one per auth config.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Slug of the deleted toolkit.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v CustomToolkitDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CustomToolkitDeleteResponse, merging preserved Extra fields.

```go
func (v *CustomToolkitDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CustomToolkitDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type CustomToolkitSyncRequest` (struct)

```go
type CustomToolkitSyncRequest struct {
	// ConnectedAccountID: The unique identifier for the connected account.
	ConnectedAccountID string `json:"connected_account_id,omitzero"`
	// Slug: Toolkit slug to sync.
	Slug string `json:"slug"`
}
```

CustomToolkitSyncRequest carries JSON request parameters sent to the Composio API (connected_account_id, slug).

**Campos:**

- `ConnectedAccountID` (`string`) — tag ``json:"connected_account_id,omitzero"``: ConnectedAccountID: The unique identifier for the connected account.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Toolkit slug to sync.

#### `type CustomToolkitSyncResponse` (struct)

```go
type CustomToolkitSyncResponse struct {
	// Slug: Synced toolkit slug.
	Slug string `json:"slug"`
	// SyncedCount: Number of tools synced for toolkit.
	SyncedCount float64 `json:"synced_count"`
	// Version: Version of the toolkit created after sync.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomToolkitSyncResponse holds structured response data returned by the Composio API (slug, synced_count, version).

**Campos:**

- `Slug` (`string`) — tag ``json:"slug"``: Slug: Synced toolkit slug.
- `SyncedCount` (`float64`) — tag ``json:"synced_count"``: SyncedCount: Number of tools synced for toolkit.
- `Version` (`string`) — tag ``json:"version"``: Version: Version of the toolkit created after sync.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v CustomToolkitSyncResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CustomToolkitSyncResponse, merging preserved Extra fields.

```go
func (v *CustomToolkitSyncResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CustomToolkitSyncResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type CustomToolkitUpdateRequest` (struct)

```go
type CustomToolkitUpdateRequest struct {
	// APIKeyField: Label and help text for the API key input on the connect page.
	APIKeyField *CustomToolkitCreateRequestGenericID `json:"api_key_field,omitzero"`
	// LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
	LogoFile *CustomToolkitCreateRequestLogoFile `json:"logo_file,omitzero"`
	// Name: Display name of the toolkit.
	Name string `json:"name,omitzero"`
	// UserID: The user the toolkit is private to.
	UserID string `json:"user_id,omitzero"`
}
```

CustomToolkitUpdateRequest carries JSON request parameters sent to the Composio API (api_key_field, logo_file, name, user_id).

**Campos:**

- `APIKeyField` (`*CustomToolkitCreateRequestGenericID`) — tag ``json:"api_key_field,omitzero"``: APIKeyField: Label and help text for the API key input on the connect page.
- `LogoFile` (`*CustomToolkitCreateRequestLogoFile`) — tag ``json:"logo_file,omitzero"``: LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Display name of the toolkit.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user the toolkit is private to.

#### `type CustomToolkitUpsertRequest` (struct)

```go
type CustomToolkitUpsertRequest struct {
	// Slug: Unique slug identifier for the toolkit.
	Slug string `json:"slug"`
	// ToolkitConfig: ToolkitConfig stores the "toolkit_config" field value.
	ToolkitConfig *CustomToolkitUpsertRequestToolkitConfig `json:"toolkit_config"`
}
```

CustomToolkitUpsertRequest carries JSON request parameters sent to the Composio API (slug, toolkit_config).

**Campos:**

- `Slug` (`string`) — tag ``json:"slug"``: Slug: Unique slug identifier for the toolkit.
- `ToolkitConfig` (`*CustomToolkitUpsertRequestToolkitConfig`) — tag ``json:"toolkit_config"``: ToolkitConfig: ToolkitConfig stores the "toolkit_config" field value.

#### `type CustomToolkitUpsertRequestToolkitConfig` (struct)

```go
type CustomToolkitUpsertRequestToolkitConfig struct {
	// AuthSchemes: How users authenticate to the MCP server.
	AuthSchemes []CustomToolkitCreateRequestAuthSchemesItem `json:"auth_schemes"`
	// LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
	LogoFile *CustomToolkitCreateRequestLogoFile `json:"logo_file,omitzero"`
	// MCPURL: MCP server URL.
	MCPURL string `json:"mcp_url"`
	// Name: Display name of the toolkit.
	Name string `json:"name"`
}
```

CustomToolkitUpsertRequestToolkitConfig carries JSON request parameters sent to the Composio API (auth_schemes, logo_file, mcp_url, name).

**Campos:**

- `AuthSchemes` (`[]CustomToolkitCreateRequestAuthSchemesItem`) — tag ``json:"auth_schemes"``: AuthSchemes: How users authenticate to the MCP server.
- `LogoFile` (`*CustomToolkitCreateRequestLogoFile`) — tag ``json:"logo_file,omitzero"``: LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
- `MCPURL` (`string`) — tag ``json:"mcp_url"``: MCPURL: MCP server URL.
- `Name` (`string`) — tag ``json:"name"``: Name: Display name of the toolkit.

#### `type CustomToolkitUpsertResponse` (struct)

```go
type CustomToolkitUpsertResponse struct {
	// Slug: The unique key of the upserted custom toolkit.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CustomToolkitUpsertResponse holds the result returned after upserting a custom toolkit.

**Campos:**

- `Slug` (`string`) — tag ``json:"slug"``: Slug: The unique key of the upserted custom toolkit.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v CustomToolkitUpsertResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CustomToolkitUpsertResponse, merging preserved Extra fields.

```go
func (v *CustomToolkitUpsertResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CustomToolkitUpsertResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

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

#### `type ExecutionLog` (struct)

```go
type ExecutionLog struct {
	// Context: Context stores the "context" field value.
	Context *ExecutionLogContext `json:"context"`
	// Data: Data stores the "data" field value.
	Data json.RawMessage `json:"data"`
	// ID: ID stores the "id" field value.
	ID string `json:"id"`
	// Level: Level stores the "level" field value.
	Level string `json:"level"`
	// Message: Message stores the "message" field value.
	Message string `json:"message,omitzero"`
	// Metadata: Metadata stores the "metadata" field value.
	Metadata *ExecutionLogQueryResponseLogsItemMetadata `json:"metadata"`
	// Metrics: Metrics stores the "metrics" field value.
	Metrics json.RawMessage `json:"metrics"`
	// Parent: Parent stores the "parent" field value.
	Parent *ExecutionLogQueryResponseLogsItemParent `json:"parent"`
	// Source: Source stores the "source" field value.
	Source *ExecutionLogSource `json:"source"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
	// Timestamp: ISO 8601 timestamp.
	Timestamp string `json:"timestamp"`
	// Timings: Timings stores the "timings" field value.
	Timings *ExecutionLogTimings `json:"timings,omitzero"`
	// Type: Log event type, e.g. tool.execution, trigger.message, connected_account.activated.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ExecutionLog holds structured response data returned by the Composio API (context, data, id, level, and more).

**Campos:**

- `Context` (`*ExecutionLogContext`) — tag ``json:"context"``: Context: Context stores the "context" field value.
- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data: Data stores the "data" field value.
- `ID` (`string`) — tag ``json:"id"``: ID: ID stores the "id" field value.
- `Level` (`string`) — tag ``json:"level"``: Level: Level stores the "level" field value.
- `Message` (`string`) — tag ``json:"message,omitzero"``: Message: Message stores the "message" field value.
- `Metadata` (`*ExecutionLogQueryResponseLogsItemMetadata`) — tag ``json:"metadata"``: Metadata: Metadata stores the "metadata" field value.
- `Metrics` (`json.RawMessage`) — tag ``json:"metrics"``: Metrics: Metrics stores the "metrics" field value.
- `Parent` (`*ExecutionLogQueryResponseLogsItemParent`) — tag ``json:"parent"``: Parent: Parent stores the "parent" field value.
- `Source` (`*ExecutionLogSource`) — tag ``json:"source"``: Source: Source stores the "source" field value.
- `Status` (`string`) — tag ``json:"status"``: Status: Status stores the "status" field value.
- `Timestamp` (`string`) — tag ``json:"timestamp"``: Timestamp: ISO 8601 timestamp.
- `Timings` (`*ExecutionLogTimings`) — tag ``json:"timings,omitzero"``: Timings: Timings stores the "timings" field value.
- `Type` (`string`) — tag ``json:"type"``: Type: Log event type, e.g. tool.execution, trigger.message, connected_account.activated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ExecutionLog) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ExecutionLog, merging preserved Extra fields.

```go
func (v *ExecutionLog) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ExecutionLog, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ExecutionLogContext` (struct)

```go
type ExecutionLogContext struct {
	// RequestID: RequestID stores the "request_id" field value.
	RequestID string `json:"request_id,omitzero"`
	// SessionID: SessionID stores the "session_id" field value.
	SessionID string `json:"session_id,omitzero"`
	// TraceID: TraceID stores the "trace_id" field value.
	TraceID string `json:"trace_id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ExecutionLogContext holds structured response data returned by the Composio API (request_id, session_id, trace_id).

**Campos:**

- `RequestID` (`string`) — tag ``json:"request_id,omitzero"``: RequestID: RequestID stores the "request_id" field value.
- `SessionID` (`string`) — tag ``json:"session_id,omitzero"``: SessionID: SessionID stores the "session_id" field value.
- `TraceID` (`string`) — tag ``json:"trace_id,omitzero"``: TraceID: TraceID stores the "trace_id" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ExecutionLogContext) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ExecutionLogContext, merging preserved Extra fields.

```go
func (v *ExecutionLogContext) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ExecutionLogContext, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ExecutionLogQueryRequest` (struct)

```go
type ExecutionLogQueryRequest struct {
	// Cursor: The `next_cursor` from the previous page.
	Cursor string `json:"cursor,omitzero"`
	// Filters: Filters stores the "filters" field value.
	Filters []ExecutionLogQueryRequestFiltersItem `json:"filters,omitzero"`
	// Limit: Limit stores the "limit" field value.
	Limit *float64 `json:"limit,omitzero"`
	// OrderDirection: Order by when each log was written: `desc` newest first, `asc` oldest first.
	OrderDirection string `json:"order_direction,omitzero"`
	// TimeRange: TimeRange stores the "time_range" field value.
	TimeRange *ExecutionLogQueryRequestTimeRange `json:"time_range,omitzero"`
}
```

ExecutionLogQueryRequest carries JSON request parameters sent to the Composio API (cursor, filters, limit, order_direction, and more).

**Campos:**

- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: The `next_cursor` from the previous page.
- `Filters` (`[]ExecutionLogQueryRequestFiltersItem`) — tag ``json:"filters,omitzero"``: Filters: Filters stores the "filters" field value.
- `Limit` (`*float64`) — tag ``json:"limit,omitzero"``: Limit: Limit stores the "limit" field value.
- `OrderDirection` (`string`) — tag ``json:"order_direction,omitzero"``: OrderDirection: Order by when each log was written: `desc` newest first, `asc` oldest first.
- `TimeRange` (`*ExecutionLogQueryRequestTimeRange`) — tag ``json:"time_range,omitzero"``: TimeRange: TimeRange stores the "time_range" field value.

#### `type ExecutionLogQueryRequestFiltersItem` (struct)

```go
type ExecutionLogQueryRequestFiltersItem struct {
	// Field: Field stores the "field" field value.
	Field string `json:"field"`
	// Operator: Operator stores the "operator" field value.
	Operator string `json:"operator"`
	// Value: Value stores the "value" field value.
	Value string `json:"value"`
}
```

ExecutionLogQueryRequestFiltersItem carries JSON request parameters sent to the Composio API (field, operator, value).

**Campos:**

- `Field` (`string`) — tag ``json:"field"``: Field: Field stores the "field" field value.
- `Operator` (`string`) — tag ``json:"operator"``: Operator: Operator stores the "operator" field value.
- `Value` (`string`) — tag ``json:"value"``: Value: Value stores the "value" field value.

#### `type ExecutionLogQueryRequestTimeRange` (struct)

```go
type ExecutionLogQueryRequestTimeRange struct {
	// From: Start time in epoch milliseconds.
	From float64 `json:"from"`
	// To: End time in epoch milliseconds.
	To float64 `json:"to"`
}
```

ExecutionLogQueryRequestTimeRange carries JSON request parameters sent to the Composio API (from, to).

**Campos:**

- `From` (`float64`) — tag ``json:"from"``: From: Start time in epoch milliseconds.
- `To` (`float64`) — tag ``json:"to"``: To: End time in epoch milliseconds.

#### `type ExecutionLogQueryResponse` (struct)

```go
type ExecutionLogQueryResponse struct {
	// Logs: Logs stores the "logs" field value.
	Logs []ExecutionLogQueryResponseLogsItem `json:"logs"`
	// NextCursor: Opaque cursor for the next page; pass it back as `cursor`.
	NextCursor string `json:"next_cursor"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ExecutionLogQueryResponse holds structured response data returned by the Composio API (logs, next_cursor).

**Campos:**

- `Logs` (`[]ExecutionLogQueryResponseLogsItem`) — tag ``json:"logs"``: Logs: Logs stores the "logs" field value.
- `NextCursor` (`string`) — tag ``json:"next_cursor"``: NextCursor: Opaque cursor for the next page; pass it back as `cursor`.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ExecutionLogQueryResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ExecutionLogQueryResponse, merging preserved Extra fields.

```go
func (v *ExecutionLogQueryResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ExecutionLogQueryResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ExecutionLogQueryResponseLogsItem` (struct)

```go
type ExecutionLogQueryResponseLogsItem struct {
	// ID: ID stores the "id" field value.
	ID string `json:"id"`
	// Level: Level stores the "level" field value.
	Level string `json:"level"`
	// Message: Message stores the "message" field value.
	Message string `json:"message,omitzero"`
	// Metadata: Metadata stores the "metadata" field value.
	Metadata *ExecutionLogQueryResponseLogsItemMetadata `json:"metadata"`
	// Metrics: Metrics stores the "metrics" field value.
	Metrics json.RawMessage `json:"metrics"`
	// Parent: Parent stores the "parent" field value.
	Parent *ExecutionLogQueryResponseLogsItemParent `json:"parent"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
	// Timestamp: ISO 8601 timestamp.
	Timestamp string `json:"timestamp"`
	// Timings: Timings stores the "timings" field value.
	Timings *ExecutionLogQueryResponseLogsItemTimings `json:"timings,omitzero"`
	// Type: Log event type, e.g. tool.execution, trigger.message, connected_account.activated.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ExecutionLogQueryResponseLogsItem holds structured response data returned by the Composio API (id, level, message, metadata, and more).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID stores the "id" field value.
- `Level` (`string`) — tag ``json:"level"``: Level: Level stores the "level" field value.
- `Message` (`string`) — tag ``json:"message,omitzero"``: Message: Message stores the "message" field value.
- `Metadata` (`*ExecutionLogQueryResponseLogsItemMetadata`) — tag ``json:"metadata"``: Metadata: Metadata stores the "metadata" field value.
- `Metrics` (`json.RawMessage`) — tag ``json:"metrics"``: Metrics: Metrics stores the "metrics" field value.
- `Parent` (`*ExecutionLogQueryResponseLogsItemParent`) — tag ``json:"parent"``: Parent: Parent stores the "parent" field value.
- `Status` (`string`) — tag ``json:"status"``: Status: Status stores the "status" field value.
- `Timestamp` (`string`) — tag ``json:"timestamp"``: Timestamp: ISO 8601 timestamp.
- `Timings` (`*ExecutionLogQueryResponseLogsItemTimings`) — tag ``json:"timings,omitzero"``: Timings: Timings stores the "timings" field value.
- `Type` (`string`) — tag ``json:"type"``: Type: Log event type, e.g. tool.execution, trigger.message, connected_account.activated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ExecutionLogQueryResponseLogsItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ExecutionLogQueryResponseLogsItem, merging preserved Extra fields.

```go
func (v *ExecutionLogQueryResponseLogsItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ExecutionLogQueryResponseLogsItem, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ExecutionLogQueryResponseLogsItemMetadata` (struct)

```go
type ExecutionLogQueryResponseLogsItemMetadata struct {
	// AuthConfigID: Auth config of the connected account the execution used.
	AuthConfigID string `json:"auth_config_id,omitzero"`
	// CredentialSource: Credential used for this execution.
	CredentialSource string `json:"credential_source,omitzero"`
	// InstantCharge: Instant charge in USD for this tool, as an exact decimal string.
	InstantCharge string `json:"instant_charge,omitzero"`
	// SessionID: Tool router session the execution ran in.
	SessionID string `json:"session_id,omitzero"`
}
```

ExecutionLogQueryResponseLogsItemMetadata holds structured response data returned by the Composio API (auth_config_id, credential_source, instant_charge, session_id).

**Campos:**

- `AuthConfigID` (`string`) — tag ``json:"auth_config_id,omitzero"``: AuthConfigID: Auth config of the connected account the execution used.
- `CredentialSource` (`string`) — tag ``json:"credential_source,omitzero"``: CredentialSource: Credential used for this execution.
- `InstantCharge` (`string`) — tag ``json:"instant_charge,omitzero"``: InstantCharge: Instant charge in USD for this tool, as an exact decimal string.
- `SessionID` (`string`) — tag ``json:"session_id,omitzero"``: SessionID: Tool router session the execution ran in.

#### `type ExecutionLogQueryResponseLogsItemParent` (struct)

```go
type ExecutionLogQueryResponseLogsItemParent struct {
	// LogID: LogID stores the "log_id" field value.
	LogID string `json:"log_id"`
	// ToolSlug: ToolSlug stores the "tool_slug" field value.
	ToolSlug string `json:"tool_slug"`
}
```

ExecutionLogQueryResponseLogsItemParent holds structured response data returned by the Composio API (log_id, tool_slug).

**Campos:**

- `LogID` (`string`) — tag ``json:"log_id"``: LogID: LogID stores the "log_id" field value.
- `ToolSlug` (`string`) — tag ``json:"tool_slug"``: ToolSlug: ToolSlug stores the "tool_slug" field value.

#### `type ExecutionLogQueryResponseLogsItemTimings` (struct)

```go
type ExecutionLogQueryResponseLogsItemTimings struct {
	// StartTime: When the execution began, in epoch milliseconds.
	StartTime float64 `json:"start_time"`
}
```

ExecutionLogQueryResponseLogsItemTimings holds structured response data returned by the Composio API (start_time).

**Campos:**

- `StartTime` (`float64`) — tag ``json:"start_time"``: StartTime: When the execution began, in epoch milliseconds.

#### `type ExecutionLogSource` (struct)

```go
type ExecutionLogSource struct {
	// Framework: Framework stores the "framework" field value.
	Framework string `json:"framework,omitzero"`
	// Host: Host stores the "host" field value.
	Host string `json:"host,omitzero"`
	// Language: Language stores the "language" field value.
	Language string `json:"language,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ExecutionLogSource holds structured response data returned by the Composio API (framework, host, language).

**Campos:**

- `Framework` (`string`) — tag ``json:"framework,omitzero"``: Framework: Framework stores the "framework" field value.
- `Host` (`string`) — tag ``json:"host,omitzero"``: Host: Host stores the "host" field value.
- `Language` (`string`) — tag ``json:"language,omitzero"``: Language: Language stores the "language" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ExecutionLogSource) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ExecutionLogSource, merging preserved Extra fields.

```go
func (v *ExecutionLogSource) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ExecutionLogSource, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ExecutionLogTimings` (struct)

```go
type ExecutionLogTimings struct {
	// EndTime: Epoch milliseconds.
	EndTime float64 `json:"end_time"`
	// StartTime: Epoch milliseconds.
	StartTime float64 `json:"start_time"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ExecutionLogTimings holds structured response data returned by the Composio API (end_time, start_time).

**Campos:**

- `EndTime` (`float64`) — tag ``json:"end_time"``: EndTime: Epoch milliseconds.
- `StartTime` (`float64`) — tag ``json:"start_time"``: StartTime: Epoch milliseconds.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ExecutionLogTimings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ExecutionLogTimings, merging preserved Extra fields.

```go
func (v *ExecutionLogTimings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ExecutionLogTimings, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type FileEntry` (struct)

```go
type FileEntry struct {
	// Filename: Name of the original file.
	Filename string `json:"filename"`
	// MD5: MD5 hash of the file for integrity verification.
	MD5 string `json:"md5"`
	// Mimetype: Mime type of the original file.
	Mimetype string `json:"mimetype"`
	// ToolSlug: Slug of the action where this file belongs to.
	ToolSlug string `json:"tool_slug"`
	// ToolkitSlug: Slug of the app where this file belongs to.
	ToolkitSlug string `json:"toolkit_slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FileEntry holds structured response data returned by the Composio API (filename, md5, mimetype, tool_slug, and more).

**Campos:**

- `Filename` (`string`) — tag ``json:"filename"``: Filename: Name of the original file.
- `MD5` (`string`) — tag ``json:"md5"``: MD5: MD5 hash of the file for integrity verification.
- `Mimetype` (`string`) — tag ``json:"mimetype"``: Mimetype: Mime type of the original file.
- `ToolSlug` (`string`) — tag ``json:"tool_slug"``: ToolSlug: Slug of the action where this file belongs to.
- `ToolkitSlug` (`string`) — tag ``json:"toolkit_slug"``: ToolkitSlug: Slug of the app where this file belongs to.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v FileEntry) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes FileEntry, merging preserved Extra fields.

```go
func (v *FileEntry) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes FileEntry, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type FileListOptions` (struct)

```go
type FileListOptions struct {
	// ToolkitSlug sets the "toolkit_slug" query parameter.
	ToolkitSlug string
	// ToolSlug sets the "tool_slug" query parameter.
	ToolSlug string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

FileListOptions holds URL query filters for [FilesService.List].

**Campos:**

- `ToolkitSlug` (`string`): ToolkitSlug sets the "toolkit_slug" query parameter.
- `ToolSlug` (`string`): ToolSlug sets the "tool_slug" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type FileUploadRequest` (struct)

```go
type FileUploadRequest struct {
	// Filename: Name of the original file.
	Filename string `json:"filename"`
	// MD5: MD5 hash of the file for integrity verification.
	MD5 string `json:"md5"`
	// Mimetype: Mime type of the original file.
	Mimetype string `json:"mimetype"`
	// ToolSlug: Slug of the action where this file belongs to.
	ToolSlug string `json:"tool_slug"`
	// ToolkitSlug: Slug of the app where this file belongs to.
	ToolkitSlug string `json:"toolkit_slug"`
}
```

FileUploadRequest carries JSON request parameters sent to the Composio API (filename, md5, mimetype, tool_slug, and more).

**Campos:**

- `Filename` (`string`) — tag ``json:"filename"``: Filename: Name of the original file.
- `MD5` (`string`) — tag ``json:"md5"``: MD5: MD5 hash of the file for integrity verification.
- `Mimetype` (`string`) — tag ``json:"mimetype"``: Mimetype: Mime type of the original file.
- `ToolSlug` (`string`) — tag ``json:"tool_slug"``: ToolSlug: Slug of the action where this file belongs to.
- `ToolkitSlug` (`string`) — tag ``json:"toolkit_slug"``: ToolkitSlug: Slug of the app where this file belongs to.

#### `type FileUploadResponse` (struct)

```go
type FileUploadResponse struct {
	// ID: ID of the request file.
	ID string `json:"id"`
	// Key: Object storage upload location.
	Key string `json:"key"`
	// Metadata: Metadata stores the "metadata" field value.
	Metadata *FileUploadResponseMetadata `json:"metadata"`
	// NewPresignedURL: [DEPRECATED] Use new_presigned_url instead.
	NewPresignedURL string `json:"newPresignedUrl"`
	// NewPresignedURLAlt: Presigned URL for upload.
	NewPresignedURLAlt string `json:"new_presigned_url"`
	// Type: [DEPRECATED] Indicates this is a new file that needs to be uploaded.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FileUploadResponse holds structured response data returned by the Composio API (id, key, metadata, newPresignedUrl, and more).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID of the request file.
- `Key` (`string`) — tag ``json:"key"``: Key: Object storage upload location.
- `Metadata` (`*FileUploadResponseMetadata`) — tag ``json:"metadata"``: Metadata: Metadata stores the "metadata" field value.
- `NewPresignedURL` (`string`) — tag ``json:"newPresignedUrl"``: NewPresignedURL: [DEPRECATED] Use new_presigned_url instead.
- `NewPresignedURLAlt` (`string`) — tag ``json:"new_presigned_url"``: NewPresignedURLAlt: Presigned URL for upload.
- `Type` (`string`) — tag ``json:"type"``: Type: [DEPRECATED] Indicates this is a new file that needs to be uploaded.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v FileUploadResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes FileUploadResponse, merging preserved Extra fields.

```go
func (v *FileUploadResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes FileUploadResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type FileUploadResponseMetadata` (struct)

```go
type FileUploadResponseMetadata struct {
	// StorageBackend: Storage backend used for the file.
	StorageBackend string `json:"storage_backend"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FileUploadResponseMetadata holds structured response data returned by the Composio API (storage_backend).

**Campos:**

- `StorageBackend` (`string`) — tag ``json:"storage_backend"``: StorageBackend: Storage backend used for the file.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v FileUploadResponseMetadata) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes FileUploadResponseMetadata, merging preserved Extra fields.

```go
func (v *FileUploadResponseMetadata) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes FileUploadResponseMetadata, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type FilesService` (struct)

```go
type FilesService struct {
	// client is the parent HTTP client.
	client *Client
}
```

FilesService exposes Composio Platform API v3.1 endpoints for Files.

**Métodos:**

```go
func (s *FilesService) All(ctx context.Context, opts *FileListOptions) iter.Seq2[FileEntry, error]
```

- **Parâmetros:** `ctx context.Context`, `opts *FileListOptions`
- **Retornos:** `iter.Seq2[FileEntry, error]`

All iterates over all items from [FilesService.List] across cursor pages.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *FilesService) List(ctx context.Context, opts *FileListOptions) (Page[FileEntry], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *FileListOptions`
- **Retornos:** `Page[FileEntry]`, `*Response`, `error`

List calls GET /api/v3.1/files/list.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *FilesService) PutPresigned(ctx context.Context, presignedURL string, body io.Reader, opts *PutPresignedOptions) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `presignedURL string`, `body io.Reader`, `opts *PutPresignedOptions`
- **Retornos:** `*Response`, `error`

PutPresigned streams body via HTTP PUT to a presigned upload URL without
sending any Composio API key or exposing the presigned URL in errors or logs.

```go
func (s *FilesService) RequestUpload(ctx context.Context, in FileUploadRequest) (FileUploadResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in FileUploadRequest`
- **Retornos:** `FileUploadResponse`, `*Response`, `error`

RequestUpload calls POST /api/v3.1/files/upload/request.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

#### `type HookAppliesTo` (struct)

```go
type HookAppliesTo struct {
	// All, when true, encodes as the JSON string "all".
	All bool `json:"-"`
	// Toolkits restricts the hook to the listed toolkit slugs.
	Toolkits []string `json:"toolkits,omitzero"`
}
```

HookAppliesTo defines which tools a Tool Router session hook targets: either
the literal string "all" or an object listing specific toolkit slugs.

**Campos:**

- `All` (`bool`) — tag ``json:"-"``: All, when true, encodes as the JSON string "all".
- `Toolkits` (`[]string`) — tag ``json:"toolkits,omitzero"``: Toolkits restricts the hook to the listed toolkit slugs.

**Métodos:**

```go
func (h HookAppliesTo) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes h as "all" when All is true, or as an object otherwise.

```go
func (h *HookAppliesTo) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes "all", an object with toolkits, or null into h.

#### `type InstantConfig` (struct)

```go
type InstantConfig struct {
	// Enabled, when non-nil, encodes InstantConfig as a JSON boolean.
	Enabled *bool `json:"-"`
	// ReturnInstantCharge reports whether instant charge details are returned on
	// tool execution responses.
	ReturnInstantCharge *bool `json:"return_instant_charge,omitzero"`
	// ReturnPricesInSearch reports whether tool search responses include instant
	// pricing metadata.
	ReturnPricesInSearch *bool `json:"return_prices_in_search,omitzero"`
	// Toolkits restricts instant usage to specific toolkit allow/deny rules.
	Toolkits *InstantToolkitFilter `json:"toolkits,omitzero"`
	// Tools restricts instant usage to specific per-toolkit tool rules.
	Tools map[string]InstantToolkitFilter `json:"tools,omitzero"`
	// Supported reports whether a tool supports instant accounts.
	Supported *bool `json:"supported,omitzero"`
	// Price holds the instant pricing metadata when supported.
	Price *InstantPrice `json:"price,omitzero"`
	// Extra preserves unknown fields when decoded from a JSON object.
	Extra map[string]json.RawMessage `json:"-"`
}
```

InstantConfig controls Composio Instant usage on a Tool Router session.
In the API JSON schema it accepts either a boolean (for example, false to
disable instant usage) or a configuration object with fine-grained rules.

**Campos:**

- `Enabled` (`*bool`) — tag ``json:"-"``: Enabled, when non-nil, encodes InstantConfig as a JSON boolean.
- `ReturnInstantCharge` (`*bool`) — tag ``json:"return_instant_charge,omitzero"``: ReturnInstantCharge reports whether instant charge details are returned on
- `ReturnPricesInSearch` (`*bool`) — tag ``json:"return_prices_in_search,omitzero"``: ReturnPricesInSearch reports whether tool search responses include instant
- `Toolkits` (`*InstantToolkitFilter`) — tag ``json:"toolkits,omitzero"``: Toolkits restricts instant usage to specific toolkit allow/deny rules.
- `Tools` (`map[string]InstantToolkitFilter`) — tag ``json:"tools,omitzero"``: Tools restricts instant usage to specific per-toolkit tool rules.
- `Supported` (`*bool`) — tag ``json:"supported,omitzero"``: Supported reports whether a tool supports instant accounts.
- `Price` (`*InstantPrice`) — tag ``json:"price,omitzero"``: Price holds the instant pricing metadata when supported.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown fields when decoded from a JSON object.

**Métodos:**

```go
func (c InstantConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes c as a JSON boolean when Enabled is non-nil, or as a
JSON object otherwise.

```go
func (c *InstantConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON boolean, object, or null into c.

#### `type InstantPrice` (struct)

```go
type InstantPrice struct {
	// Amount is the decimal price string.
	Amount string `json:"amount,omitzero"`
	// Currency is the currency code (for example, "USD").
	Currency string `json:"currency,omitzero"`
	// Description explains the pricing tier or calculation.
	Description string `json:"description,omitzero"`
	// Discount holds any discount amount or descriptor applied to the price.
	Discount string `json:"discount,omitzero"`
}
```

InstantPrice holds the USD pricing metadata for an instant-capable tool.

**Campos:**

- `Amount` (`string`) — tag ``json:"amount,omitzero"``: Amount is the decimal price string.
- `Currency` (`string`) — tag ``json:"currency,omitzero"``: Currency is the currency code (for example, "USD").
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description explains the pricing tier or calculation.
- `Discount` (`string`) — tag ``json:"discount,omitzero"``: Discount holds any discount amount or descriptor applied to the price.

#### `type InstantToolkitFilter` (struct)

```go
type InstantToolkitFilter struct {
	// Enable lists the only toolkits allowed for instant usage (request shape).
	Enable []string `json:"enable,omitzero"`
	// Disable lists toolkits excluded from instant usage (request shape).
	Disable []string `json:"disable,omitzero"`
	// Enabled lists the enabled toolkits returned in session config responses.
	Enabled []string `json:"enabled,omitzero"`
	// Disabled lists the disabled toolkits returned in session config responses.
	Disabled []string `json:"disabled,omitzero"`
}
```

InstantToolkitFilter configures toolkit allowlist or denylist rules inside
[InstantConfig].

**Campos:**

- `Enable` (`[]string`) — tag ``json:"enable,omitzero"``: Enable lists the only toolkits allowed for instant usage (request shape).
- `Disable` (`[]string`) — tag ``json:"disable,omitzero"``: Disable lists toolkits excluded from instant usage (request shape).
- `Enabled` (`[]string`) — tag ``json:"enabled,omitzero"``: Enabled lists the enabled toolkits returned in session config responses.
- `Disabled` (`[]string`) — tag ``json:"disabled,omitzero"``: Disabled lists the disabled toolkits returned in session config responses.

#### `type KeyringTransferKeysResponse` (struct)

```go
type KeyringTransferKeysResponse struct {
	// ActiveKid: The `kid` of the key to seal new secrets to.
	ActiveKid string `json:"active_kid"`
	// Keys: Every currently accepted transfer key, newest first.
	Keys []KeyringTransferKeysResponseKeysItem `json:"keys"`
	// Success: Success stores the "success" field value.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

KeyringTransferKeysResponse holds structured response data returned by the Composio API (active_kid, keys, success).

**Campos:**

- `ActiveKid` (`string`) — tag ``json:"active_kid"``: ActiveKid: The `kid` of the key to seal new secrets to.
- `Keys` (`[]KeyringTransferKeysResponseKeysItem`) — tag ``json:"keys"``: Keys: Every currently accepted transfer key, newest first.
- `Success` (`bool`) — tag ``json:"success"``: Success: Success stores the "success" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v KeyringTransferKeysResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes KeyringTransferKeysResponse, merging preserved Extra fields.

```go
func (v *KeyringTransferKeysResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes KeyringTransferKeysResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type KeyringTransferKeysResponseKeysItem` (struct)

```go
type KeyringTransferKeysResponseKeysItem struct {
	// Alg: Key-management algorithm for the JWE.
	Alg string `json:"alg"`
	// E: RSA public exponent, base64url-encoded.
	E string `json:"e"`
	// Kid: Key identifier.
	Kid string `json:"kid"`
	// Kty: Key type.
	Kty string `json:"kty"`
	// N: RSA modulus, base64url-encoded.
	N string `json:"n"`
	// Pub: ML-KEM-1024 public key, base64url-encoded.
	Pub string `json:"pub"`
	// Use: Key use.
	Use string `json:"use"`
}
```

KeyringTransferKeysResponseKeysItem holds structured response data returned by the Composio API (alg, e, kid, kty, and more).

**Campos:**

- `Alg` (`string`) — tag ``json:"alg"``: Alg: Key-management algorithm for the JWE.
- `E` (`string`) — tag ``json:"e"``: E: RSA public exponent, base64url-encoded.
- `Kid` (`string`) — tag ``json:"kid"``: Kid: Key identifier.
- `Kty` (`string`) — tag ``json:"kty"``: Kty: Key type.
- `N` (`string`) — tag ``json:"n"``: N: RSA modulus, base64url-encoded.
- `Pub` (`string`) — tag ``json:"pub"``: Pub: ML-KEM-1024 public key, base64url-encoded.
- `Use` (`string`) — tag ``json:"use"``: Use: Key use.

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

#### `type LogsService` (struct)

```go
type LogsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

LogsService exposes Composio Platform API v3.1 endpoints for Logs.

**Métodos:**

```go
func (s *LogsService) GetExecution(ctx context.Context, id string) (ExecutionLog, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `ExecutionLog`, `*Response`, `error`

GetExecution calls GET /api/v3.1/logs/tool_execution/{id}.

```go
func (s *LogsService) QueryExecutions(ctx context.Context, in ExecutionLogQueryRequest) (ExecutionLogQueryResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExecutionLogQueryRequest`
- **Retornos:** `ExecutionLogQueryResponse`, `*Response`, `error`

QueryExecutions calls POST /api/v3.1/logs/tool_execution.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

#### `type MCPAppListOptions` (struct)

```go
type MCPAppListOptions struct {
	// Name sets the "name" query parameter.
	Name string
	// Toolkits sets the "toolkits" query parameter.
	Toolkits string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs string
	// OrderBy sets the "order_by" query parameter.
	OrderBy string
	// OrderDirection sets the "order_direction" query parameter.
	OrderDirection string
	// PageNo sets the "page_no" query parameter.
	PageNo int
	// Limit sets the "limit" query parameter.
	Limit int
}
```

MCPAppListOptions holds URL query filters for [MCPService.ListByApp].

**Campos:**

- `Name` (`string`): Name sets the "name" query parameter.
- `Toolkits` (`string`): Toolkits sets the "toolkits" query parameter.
- `AuthConfigIDs` (`string`): AuthConfigIDs sets the "auth_config_ids" query parameter.
- `OrderBy` (`string`): OrderBy sets the "order_by" query parameter.
- `OrderDirection` (`string`): OrderDirection sets the "order_direction" query parameter.
- `PageNo` (`int`): PageNo sets the "page_no" query parameter.
- `Limit` (`int`): Limit sets the "limit" query parameter.

#### `type MCPAppListResponse` (struct)

```go
type MCPAppListResponse struct {
	// CurrentPage: Current page number being returned.
	CurrentPage float64 `json:"current_page"`
	// Items: Array of MCP server configurations.
	Items []MCPServer `json:"items"`
	// TotalPages: Total number of pages in the paginated response.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MCPAppListResponse holds a paginated list of MCP servers associated with an app.

**Campos:**

- `CurrentPage` (`float64`) — tag ``json:"current_page"``: CurrentPage: Current page number being returned.
- `Items` (`[]MCPServer`) — tag ``json:"items"``: Items: Array of MCP server configurations.
- `TotalPages` (`float64`) — tag ``json:"total_pages"``: TotalPages: Total number of pages in the paginated response.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MCPAppListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPAppListResponse, merging preserved Extra fields.

```go
func (v *MCPAppListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MCPAppListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MCPCustomCreateRequest` (struct)

```go
type MCPCustomCreateRequest struct {
	// AllowedTools: Tool identifiers to enable that aren't part of standard toolkits.
	AllowedTools []string `json:"allowed_tools,omitzero"`
	// AuthConfigIDs: ID references to existing authentication configurations.
	AuthConfigIDs []string `json:"auth_config_ids,omitzero"`
	// CustomTools: DEPRECATED: Use allowed_tools instead.
	CustomTools []string `json:"custom_tools,omitzero"`
	// ManagedAuthViaComposio: Whether to manage authentication via Composio.
	ManagedAuthViaComposio *bool `json:"managed_auth_via_composio,omitzero"`
	// Name: Human-readable name to identify this custom MCP server (4-30 characters, alphanumeric, spaces, and hyphens only).
	Name string `json:"name"`
	// Toolkits: List of application/toolkit identifiers to enable for this server.
	Toolkits []string `json:"toolkits,omitzero"`
}
```

MCPCustomCreateRequest carries JSON request parameters sent to the Composio API (allowed_tools, auth_config_ids, custom_tools, managed_auth_via_composio, and more).

**Campos:**

- `AllowedTools` (`[]string`) — tag ``json:"allowed_tools,omitzero"``: AllowedTools: Tool identifiers to enable that aren't part of standard toolkits.
- `AuthConfigIDs` (`[]string`) — tag ``json:"auth_config_ids,omitzero"``: AuthConfigIDs: ID references to existing authentication configurations.
- `CustomTools` (`[]string`) — tag ``json:"custom_tools,omitzero"``: CustomTools: DEPRECATED: Use allowed_tools instead.
- `ManagedAuthViaComposio` (`*bool`) — tag ``json:"managed_auth_via_composio,omitzero"``: ManagedAuthViaComposio: Whether to manage authentication via Composio.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable name to identify this custom MCP server (4-30 characters, alphanumeric, spaces, and hyphens only).
- `Toolkits` (`[]string`) — tag ``json:"toolkits,omitzero"``: Toolkits: List of application/toolkit identifiers to enable for this server.

#### `type MCPCustomCreateResponse` (struct)

```go
type MCPCustomCreateResponse struct {
	// AllowedTools: List of tool identifiers that are enabled for this server.
	AllowedTools []string `json:"allowed_tools"`
	// AuthConfigIDs: ID references to the auth configurations used by this server.
	AuthConfigIDs []string `json:"auth_config_ids"`
	// Commands: Set of command line instructions for connecting various clients to this MCP server.
	Commands *MCPServerCommands `json:"commands"`
	// ID: Unique identifier for the newly created custom MCP server.
	ID string `json:"id"`
	// MCPURL: URL endpoint for establishing connection to this MCP server.
	MCPURL string `json:"mcp_url"`
	// Name: Human-readable name of the custom MCP server.
	Name string `json:"name"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MCPCustomCreateResponse holds structured response data returned by the Composio API (allowed_tools, auth_config_ids, commands, id, and more).

**Campos:**

- `AllowedTools` (`[]string`) — tag ``json:"allowed_tools"``: AllowedTools: List of tool identifiers that are enabled for this server.
- `AuthConfigIDs` (`[]string`) — tag ``json:"auth_config_ids"``: AuthConfigIDs: ID references to the auth configurations used by this server.
- `Commands` (`*MCPServerCommands`) — tag ``json:"commands"``: Commands: Set of command line instructions for connecting various clients to this MCP server.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier for the newly created custom MCP server.
- `MCPURL` (`string`) — tag ``json:"mcp_url"``: MCPURL: URL endpoint for establishing connection to this MCP server.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable name of the custom MCP server.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MCPCustomCreateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPCustomCreateResponse, merging preserved Extra fields.

```go
func (v *MCPCustomCreateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MCPCustomCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MCPGenerateRequest` (struct)

```go
type MCPGenerateRequest struct {
	// ConnectedAccountIDs: List of connected account identifiers.
	ConnectedAccountIDs []string `json:"connected_account_ids,omitzero"`
	// ManagedAuthByComposio: Flag indicating if Composio manages authentication.
	ManagedAuthByComposio *bool `json:"managed_auth_by_composio,omitzero"`
	// MCPServerID: Unique identifier of the MCP server to generate URL for.
	MCPServerID string `json:"mcp_server_id"`
	// UserIDs: List of user identifiers for whom the URL is generated.
	UserIDs []string `json:"user_ids,omitzero"`
}
```

MCPGenerateRequest carries JSON request parameters sent to the Composio API (connected_account_ids, managed_auth_by_composio, mcp_server_id, user_ids).

**Campos:**

- `ConnectedAccountIDs` (`[]string`) — tag ``json:"connected_account_ids,omitzero"``: ConnectedAccountIDs: List of connected account identifiers.
- `ManagedAuthByComposio` (`*bool`) — tag ``json:"managed_auth_by_composio,omitzero"``: ManagedAuthByComposio: Flag indicating if Composio manages authentication.
- `MCPServerID` (`string`) — tag ``json:"mcp_server_id"``: MCPServerID: Unique identifier of the MCP server to generate URL for.
- `UserIDs` (`[]string`) — tag ``json:"user_ids,omitzero"``: UserIDs: List of user identifiers for whom the URL is generated.

#### `type MCPGenerateResponse` (struct)

```go
type MCPGenerateResponse struct {
	// ConnectedAccountURLs: List of URLs generated for each connected account ID.
	ConnectedAccountURLs []string `json:"connected_account_urls"`
	// MCPURL: Base MCP URL without any query parameters.
	MCPURL string `json:"mcp_url"`
	// UserIDsURL: List of URLs generated for each user ID.
	UserIDsURL []string `json:"user_ids_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MCPGenerateResponse holds structured response data returned by the Composio API (connected_account_urls, mcp_url, user_ids_url).

**Campos:**

- `ConnectedAccountURLs` (`[]string`) — tag ``json:"connected_account_urls"``: ConnectedAccountURLs: List of URLs generated for each connected account ID.
- `MCPURL` (`string`) — tag ``json:"mcp_url"``: MCPURL: Base MCP URL without any query parameters.
- `UserIDsURL` (`[]string`) — tag ``json:"user_ids_url"``: UserIDsURL: List of URLs generated for each user ID.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MCPGenerateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPGenerateResponse, merging preserved Extra fields.

```go
func (v *MCPGenerateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MCPGenerateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MCPInstance` (struct)

```go
type MCPInstance struct {
	// CreatedAt: Date and time when this instance was created.
	CreatedAt string `json:"created_at"`
	// ID: UUID of the instance record.
	ID string `json:"id"`
	// InstanceID: The instance identifier (same as the user_id).
	InstanceID string `json:"instance_id"`
	// MCPServerID: UUID of the parent MCP server.
	MCPServerID string `json:"mcp_server_id"`
	// UpdatedAt: Date and time when this instance was last modified.
	UpdatedAt string `json:"updated_at"`
}
```

MCPInstance holds structured response data returned by the Composio API (created_at, id, instance_id, mcp_server_id, and more).

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Date and time when this instance was created.
- `ID` (`string`) — tag ``json:"id"``: ID: UUID of the instance record.
- `InstanceID` (`string`) — tag ``json:"instance_id"``: InstanceID: The instance identifier (same as the user_id).
- `MCPServerID` (`string`) — tag ``json:"mcp_server_id"``: MCPServerID: UUID of the parent MCP server.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: Date and time when this instance was last modified.

#### `type MCPInstanceCreateRequest` (struct)

```go
type MCPInstanceCreateRequest struct {
	// UserID: The user ID (entity ID) that will be used as both the user identifier and instance ID.
	UserID string `json:"user_id"`
}
```

MCPInstanceCreateRequest carries JSON request parameters sent to the Composio API (user_id).

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The user ID (entity ID) that will be used as both the user identifier and instance ID.

#### `type MCPInstanceDeleteResponse` (struct)

```go
type MCPInstanceDeleteResponse struct {
	// DeletedConnectedAccounts: DeletedConnectedAccounts stores the "deleted_connected_accounts" field value.
	DeletedConnectedAccounts float64 `json:"deleted_connected_accounts"`
	// Message: Message stores the "message" field value.
	Message string `json:"message"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MCPInstanceDeleteResponse holds structured response data returned by the Composio API (deleted_connected_accounts, message).

**Campos:**

- `DeletedConnectedAccounts` (`float64`) — tag ``json:"deleted_connected_accounts"``: DeletedConnectedAccounts: DeletedConnectedAccounts stores the "deleted_connected_accounts" field value.
- `Message` (`string`) — tag ``json:"message"``: Message: Message stores the "message" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MCPInstanceDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPInstanceDeleteResponse, merging preserved Extra fields.

```go
func (v *MCPInstanceDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MCPInstanceDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MCPInstanceListOptions` (struct)

```go
type MCPInstanceListOptions struct {
	// PageNo sets the "page_no" query parameter.
	PageNo float64
	// Limit sets the "limit" query parameter.
	Limit float64
	// Search sets the "search" query parameter.
	Search string
	// OrderBy sets the "order_by" query parameter.
	OrderBy string
	// OrderDirection sets the "order_direction" query parameter.
	OrderDirection string
}
```

MCPInstanceListOptions holds URL query filters for [MCPService.ListInstances].

**Campos:**

- `PageNo` (`float64`): PageNo sets the "page_no" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Search` (`string`): Search sets the "search" query parameter.
- `OrderBy` (`string`): OrderBy sets the "order_by" query parameter.
- `OrderDirection` (`string`): OrderDirection sets the "order_direction" query parameter.

#### `type MCPInstanceListResponse` (struct)

```go
type MCPInstanceListResponse struct {
	// CurrentPage: Current page number being returned.
	CurrentPage float64 `json:"current_page"`
	// Instances: List of instance objects associated with this MCP server for the current page.
	Instances []MCPInstance `json:"instances"`
	// ServerID: UUID of the MCP server.
	ServerID string `json:"server_id"`
	// ServerName: Name of the MCP server.
	ServerName string `json:"server_name"`
	// TotalPages: Total number of pages in the paginated response.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MCPInstanceListResponse holds structured response data returned by the Composio API (current_page, instances, server_id, server_name, and more).

**Campos:**

- `CurrentPage` (`float64`) — tag ``json:"current_page"``: CurrentPage: Current page number being returned.
- `Instances` (`[]MCPInstance`) — tag ``json:"instances"``: Instances: List of instance objects associated with this MCP server for the current page.
- `ServerID` (`string`) — tag ``json:"server_id"``: ServerID: UUID of the MCP server.
- `ServerName` (`string`) — tag ``json:"server_name"``: ServerName: Name of the MCP server.
- `TotalPages` (`float64`) — tag ``json:"total_pages"``: TotalPages: Total number of pages in the paginated response.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MCPInstanceListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPInstanceListResponse, merging preserved Extra fields.

```go
func (v *MCPInstanceListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MCPInstanceListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MCPServer` (struct)

```go
type MCPServer struct {
	// AllowedTools: Array of tool slugs that this MCP server is allowed to use.
	AllowedTools []string `json:"allowed_tools"`
	// AuthConfigIDs: ID references to the auth configurations used by this server.
	AuthConfigIDs []string `json:"auth_config_ids"`
	// Commands: Set of command line instructions for connecting various clients to this MCP server.
	Commands *MCPServerCommands `json:"commands"`
	// CreatedAt: Date and time when this server was initially created.
	CreatedAt string `json:"created_at"`
	// Deleted: Whether the MCP server is deleted.
	Deleted bool `json:"deleted"`
	// ID: UUID of the MCP server instance.
	ID string `json:"id"`
	// ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
	ManagedAuthViaComposio bool `json:"managed_auth_via_composio"`
	// MCPURL: [DEPRECATED] Please use the URL with user_id or connected_account_id query param.
	MCPURL string `json:"mcp_url"`
	// Name: User-defined descriptive name for this MCP server.
	Name string `json:"name"`
	// ServerInstanceCount: Total count of active user instances connected to this server.
	ServerInstanceCount float64 `json:"server_instance_count"`
	// ToolkitIcons: Object mapping each toolkit slug to its icon/logo URL for display purposes.
	ToolkitIcons json.RawMessage `json:"toolkit_icons"`
	// Toolkits: Array of toolkit slugs that this MCP server is allowed to use.
	Toolkits []string `json:"toolkits"`
	// UpdatedAt: Date and time when this server configuration was last modified.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MCPServer holds structured response data returned by the Composio API (allowed_tools, auth_config_ids, commands, created_at, and more).

**Campos:**

- `AllowedTools` (`[]string`) — tag ``json:"allowed_tools"``: AllowedTools: Array of tool slugs that this MCP server is allowed to use.
- `AuthConfigIDs` (`[]string`) — tag ``json:"auth_config_ids"``: AuthConfigIDs: ID references to the auth configurations used by this server.
- `Commands` (`*MCPServerCommands`) — tag ``json:"commands"``: Commands: Set of command line instructions for connecting various clients to this MCP server.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Date and time when this server was initially created.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted: Whether the MCP server is deleted.
- `ID` (`string`) — tag ``json:"id"``: ID: UUID of the MCP server instance.
- `ManagedAuthViaComposio` (`bool`) — tag ``json:"managed_auth_via_composio"``: ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
- `MCPURL` (`string`) — tag ``json:"mcp_url"``: MCPURL: [DEPRECATED] Please use the URL with user_id or connected_account_id query param.
- `Name` (`string`) — tag ``json:"name"``: Name: User-defined descriptive name for this MCP server.
- `ServerInstanceCount` (`float64`) — tag ``json:"server_instance_count"``: ServerInstanceCount: Total count of active user instances connected to this server.
- `ToolkitIcons` (`json.RawMessage`) — tag ``json:"toolkit_icons"``: ToolkitIcons: Object mapping each toolkit slug to its icon/logo URL for display purposes.
- `Toolkits` (`[]string`) — tag ``json:"toolkits"``: Toolkits: Array of toolkit slugs that this MCP server is allowed to use.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: Date and time when this server configuration was last modified.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MCPServer) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPServer, merging preserved Extra fields.

```go
func (v *MCPServer) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MCPServer, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MCPServerCommands` (struct)

```go
type MCPServerCommands struct {
	// Claude: Command line instruction for Claude client setup.
	Claude string `json:"claude"`
	// Cursor: Command line instruction for Cursor client setup.
	Cursor string `json:"cursor"`
	// Windsurf: Command line instruction for Windsurf client setup.
	Windsurf string `json:"windsurf"`
}
```

MCPServerCommands holds structured response data returned by the Composio API (claude, cursor, windsurf).

**Campos:**

- `Claude` (`string`) — tag ``json:"claude"``: Claude: Command line instruction for Claude client setup.
- `Cursor` (`string`) — tag ``json:"cursor"``: Cursor: Command line instruction for Cursor client setup.
- `Windsurf` (`string`) — tag ``json:"windsurf"``: Windsurf: Command line instruction for Windsurf client setup.

#### `type MCPServerCreateRequest` (struct)

```go
type MCPServerCreateRequest struct {
	// AllowedTools: List of tool slugs that should be allowed for this server.
	AllowedTools []string `json:"allowed_tools,omitzero"`
	// AuthConfigIDs: ID references to existing authentication configurations.
	AuthConfigIDs []string `json:"auth_config_ids"`
	// ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
	ManagedAuthViaComposio *bool `json:"managed_auth_via_composio,omitzero"`
	// Name: Human-readable name to identify this MCP server instance (4-30 characters, alphanumeric, spaces, and hyphens only).
	Name string `json:"name"`
	// NoAuthApps: List of NO_AUTH apps to enable for this MCP server.
	NoAuthApps []string `json:"no_auth_apps,omitzero"`
}
```

MCPServerCreateRequest carries JSON request parameters sent to the Composio API (allowed_tools, auth_config_ids, managed_auth_via_composio, name, and more).

**Campos:**

- `AllowedTools` (`[]string`) — tag ``json:"allowed_tools,omitzero"``: AllowedTools: List of tool slugs that should be allowed for this server.
- `AuthConfigIDs` (`[]string`) — tag ``json:"auth_config_ids"``: AuthConfigIDs: ID references to existing authentication configurations.
- `ManagedAuthViaComposio` (`*bool`) — tag ``json:"managed_auth_via_composio,omitzero"``: ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable name to identify this MCP server instance (4-30 characters, alphanumeric, spaces, and hyphens only).
- `NoAuthApps` (`[]string`) — tag ``json:"no_auth_apps,omitzero"``: NoAuthApps: List of NO_AUTH apps to enable for this MCP server.

**Métodos:**

```go
func (v MCPServerCreateRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPServerCreateRequest ensuring required AuthConfigIDs
never serializes as JSON null without mutating the caller's value.

#### `type MCPServerDeleteResponse` (struct)

```go
type MCPServerDeleteResponse struct {
	// Deleted: Indicates whether the MCP server was successfully deleted.
	Deleted bool `json:"deleted"`
	// ID: Unique identifier of the MCP server to retrieve, update, or delete.
	ID string `json:"id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MCPServerDeleteResponse holds structured response data returned by the Composio API (deleted, id).

**Campos:**

- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted: Indicates whether the MCP server was successfully deleted.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier of the MCP server to retrieve, update, or delete.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MCPServerDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPServerDeleteResponse, merging preserved Extra fields.

```go
func (v *MCPServerDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MCPServerDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MCPServerListOptions` (struct)

```go
type MCPServerListOptions struct {
	// Name sets the "name" query parameter.
	Name string
	// Toolkits sets the "toolkits" query parameter.
	Toolkits string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs string
	// OrderBy sets the "order_by" query parameter.
	OrderBy string
	// OrderDirection sets the "order_direction" query parameter.
	OrderDirection string
	// PageNo sets the "page_no" query parameter.
	PageNo int
	// Limit sets the "limit" query parameter.
	Limit int
}
```

MCPServerListOptions holds URL query filters for [MCPService.List].

**Campos:**

- `Name` (`string`): Name sets the "name" query parameter.
- `Toolkits` (`string`): Toolkits sets the "toolkits" query parameter.
- `AuthConfigIDs` (`string`): AuthConfigIDs sets the "auth_config_ids" query parameter.
- `OrderBy` (`string`): OrderBy sets the "order_by" query parameter.
- `OrderDirection` (`string`): OrderDirection sets the "order_direction" query parameter.
- `PageNo` (`int`): PageNo sets the "page_no" query parameter.
- `Limit` (`int`): Limit sets the "limit" query parameter.

#### `type MCPServerListResponse` (struct)

```go
type MCPServerListResponse struct {
	// CurrentPage: Current page number being returned.
	CurrentPage float64 `json:"current_page"`
	// Items: Array of MCP server configurations.
	Items []MCPServer `json:"items"`
	// TotalPages: Total number of pages in the paginated response.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MCPServerListResponse holds a paginated list of MCP servers in the project.

**Campos:**

- `CurrentPage` (`float64`) — tag ``json:"current_page"``: CurrentPage: Current page number being returned.
- `Items` (`[]MCPServer`) — tag ``json:"items"``: Items: Array of MCP server configurations.
- `TotalPages` (`float64`) — tag ``json:"total_pages"``: TotalPages: Total number of pages in the paginated response.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MCPServerListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MCPServerListResponse, merging preserved Extra fields.

```go
func (v *MCPServerListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MCPServerListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MCPServerUpdateRequest` (struct)

```go
type MCPServerUpdateRequest struct {
	// AllowedTools: List of action identifiers that should be enabled for this server.
	AllowedTools []string `json:"allowed_tools,omitzero"`
	// AuthConfigIDs: List of auth config IDs to use for this MCP server.
	AuthConfigIDs []string `json:"auth_config_ids,omitzero"`
	// ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
	ManagedAuthViaComposio *bool `json:"managed_auth_via_composio,omitzero"`
	// Name: Human-readable name to identify this MCP server instance (4-30 characters, alphanumeric, spaces, and hyphens only).
	Name string `json:"name,omitzero"`
	// Toolkits: List of toolkit slugs this server should be configured to work with.
	Toolkits []string `json:"toolkits,omitzero"`
}
```

MCPServerUpdateRequest carries JSON request parameters sent to the Composio API (allowed_tools, auth_config_ids, managed_auth_via_composio, name, and more).

**Campos:**

- `AllowedTools` (`[]string`) — tag ``json:"allowed_tools,omitzero"``: AllowedTools: List of action identifiers that should be enabled for this server.
- `AuthConfigIDs` (`[]string`) — tag ``json:"auth_config_ids,omitzero"``: AuthConfigIDs: List of auth config IDs to use for this MCP server.
- `ManagedAuthViaComposio` (`*bool`) — tag ``json:"managed_auth_via_composio,omitzero"``: ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Human-readable name to identify this MCP server instance (4-30 characters, alphanumeric, spaces, and hyphens only).
- `Toolkits` (`[]string`) — tag ``json:"toolkits,omitzero"``: Toolkits: List of toolkit slugs this server should be configured to work with.

#### `type MCPService` (struct)

```go
type MCPService struct {
	// client is the parent HTTP client.
	client *Client
}
```

MCPService exposes Composio Platform API v3.1 endpoints for MCP.

**Métodos:**

```go
func (s *MCPService) Create(ctx context.Context, in MCPServerCreateRequest) (MCPServer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MCPServerCreateRequest`
- **Retornos:** `MCPServer`, `*Response`, `error`

Create calls POST /api/v3.1/mcp/servers.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) CreateCustom(ctx context.Context, in MCPCustomCreateRequest) (MCPCustomCreateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MCPCustomCreateRequest`
- **Retornos:** `MCPCustomCreateResponse`, `*Response`, `error`

CreateCustom calls POST /api/v3.1/mcp/servers/custom.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) CreateInstance(ctx context.Context, serverID string, in MCPInstanceCreateRequest) (MCPInstance, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `serverID string`, `in MCPInstanceCreateRequest`
- **Retornos:** `MCPInstance`, `*Response`, `error`

CreateInstance calls POST /api/v3.1/mcp/servers/{serverId}/instances.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) Delete(ctx context.Context, id string) (MCPServerDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `MCPServerDeleteResponse`, `*Response`, `error`

Delete calls DELETE /api/v3.1/mcp/{id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) DeleteInstance(ctx context.Context, serverID string, instanceID string) (MCPInstanceDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `serverID string`, `instanceID string`
- **Retornos:** `MCPInstanceDeleteResponse`, `*Response`, `error`

DeleteInstance calls DELETE /api/v3.1/mcp/servers/{serverId}/instances/{instanceId}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) Generate(ctx context.Context, in MCPGenerateRequest) (MCPGenerateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in MCPGenerateRequest`
- **Retornos:** `MCPGenerateResponse`, `*Response`, `error`

Generate calls POST /api/v3.1/mcp/servers/generate.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) Get(ctx context.Context, id string) (MCPServer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `MCPServer`, `*Response`, `error`

Get calls GET /api/v3.1/mcp/{id}.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) List(ctx context.Context, opts *MCPServerListOptions) (MCPServerListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *MCPServerListOptions`
- **Retornos:** `MCPServerListResponse`, `*Response`, `error`

List calls GET /api/v3.1/mcp/servers.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) ListByApp(ctx context.Context, appKey string, opts *MCPAppListOptions) (MCPAppListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `appKey string`, `opts *MCPAppListOptions`
- **Retornos:** `MCPAppListResponse`, `*Response`, `error`

ListByApp calls GET /api/v3.1/mcp/app/{appKey}.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) ListInstances(ctx context.Context, serverID string, opts *MCPInstanceListOptions) (MCPInstanceListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `serverID string`, `opts *MCPInstanceListOptions`
- **Retornos:** `MCPInstanceListResponse`, `*Response`, `error`

ListInstances calls GET /api/v3.1/mcp/servers/{serverId}/instances.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *MCPService) Update(ctx context.Context, id string, in MCPServerUpdateRequest) (MCPServer, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in MCPServerUpdateRequest`
- **Retornos:** `MCPServer`, `*Response`, `error`

Update calls PATCH /api/v3.1/mcp/{id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

#### `type MountDeleteRequest` (struct)

```go
type MountDeleteRequest struct {
	// MountRelativePath: Relative file path within the mount.
	MountRelativePath string `json:"mount_relative_path"`
}
```

MountDeleteRequest carries JSON request parameters sent to the Composio API (mount_relative_path).

**Campos:**

- `MountRelativePath` (`string`) — tag ``json:"mount_relative_path"``: MountRelativePath: Relative file path within the mount.

#### `type MountDeleteResponse` (struct)

```go
type MountDeleteResponse struct {
	// MountRelativePath: Relative file path that was deleted.
	MountRelativePath string `json:"mount_relative_path"`
	// SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
	SandboxMountPrefix string `json:"sandbox_mount_prefix"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MountDeleteResponse holds structured response data returned by the Composio API (mount_relative_path, sandbox_mount_prefix).

**Campos:**

- `MountRelativePath` (`string`) — tag ``json:"mount_relative_path"``: MountRelativePath: Relative file path that was deleted.
- `SandboxMountPrefix` (`string`) — tag ``json:"sandbox_mount_prefix"``: SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MountDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MountDeleteResponse, merging preserved Extra fields.

```go
func (v *MountDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MountDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MountDownloadRequest` (struct)

```go
type MountDownloadRequest struct {
	// MountRelativePath: Relative file path within the mount to download.
	MountRelativePath string `json:"mount_relative_path"`
}
```

MountDownloadRequest carries JSON request parameters for [ToolRouterService.MountDownloadURL].

**Campos:**

- `MountRelativePath` (`string`) — tag ``json:"mount_relative_path"``: MountRelativePath: Relative file path within the mount to download.

#### `type MountDownloadResponse` (struct)

```go
type MountDownloadResponse struct {
	// DownloadURL: Presigned download URL for the file.
	DownloadURL string `json:"download_url"`
	// ExpiresAt: ISO 8601 timestamp when the download URL expires.
	ExpiresAt string `json:"expires_at"`
	// MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
	MountRelativePath string `json:"mount_relative_path"`
	// SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
	SandboxMountPrefix string `json:"sandbox_mount_prefix"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MountDownloadResponse holds structured response data returned by the Composio API (download_url, expires_at, mount_relative_path, sandbox_mount_prefix).

**Campos:**

- `DownloadURL` (`string`) — tag ``json:"download_url"``: DownloadURL: Presigned download URL for the file.
- `ExpiresAt` (`string`) — tag ``json:"expires_at"``: ExpiresAt: ISO 8601 timestamp when the download URL expires.
- `MountRelativePath` (`string`) — tag ``json:"mount_relative_path"``: MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
- `SandboxMountPrefix` (`string`) — tag ``json:"sandbox_mount_prefix"``: SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MountDownloadResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MountDownloadResponse, merging preserved Extra fields.

```go
func (v *MountDownloadResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MountDownloadResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MountItemListOptions` (struct)

```go
type MountItemListOptions struct {
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit float64
	// MountRelativePrefix sets the "mount_relative_prefix" query parameter.
	MountRelativePrefix string
}
```

MountItemListOptions holds URL query filters for [ToolRouterService.ListMountItems].

**Campos:**

- `Cursor` (`string`): Cursor sets the "cursor" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `MountRelativePrefix` (`string`): MountRelativePrefix sets the "mount_relative_prefix" query parameter.

#### `type MountItemListResponse` (struct)

```go
type MountItemListResponse struct {
	// Items: List of files in the mount.
	Items []MountItemListResponseItemsItem `json:"items"`
	// NextCursor: Cursor for the next page of results.
	NextCursor string `json:"next_cursor,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MountItemListResponse holds structured response data returned by the Composio API (items, next_cursor).

**Campos:**

- `Items` (`[]MountItemListResponseItemsItem`) — tag ``json:"items"``: Items: List of files in the mount.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitzero"``: NextCursor: Cursor for the next page of results.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MountItemListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MountItemListResponse, merging preserved Extra fields.

```go
func (v *MountItemListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MountItemListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type MountItemListResponseItemsItem` (struct)

```go
type MountItemListResponseItemsItem struct {
	// LastModified: ISO 8601 timestamp of last modification.
	LastModified string `json:"last_modified"`
	// MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
	MountRelativePath string `json:"mount_relative_path"`
	// SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
	SandboxMountPrefix string `json:"sandbox_mount_prefix"`
	// Size: File size in bytes.
	Size float64 `json:"size"`
}
```

MountItemListResponseItemsItem holds structured response data returned by the Composio API (last_modified, mount_relative_path, sandbox_mount_prefix, size).

**Campos:**

- `LastModified` (`string`) — tag ``json:"last_modified"``: LastModified: ISO 8601 timestamp of last modification.
- `MountRelativePath` (`string`) — tag ``json:"mount_relative_path"``: MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
- `SandboxMountPrefix` (`string`) — tag ``json:"sandbox_mount_prefix"``: SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
- `Size` (`float64`) — tag ``json:"size"``: Size: File size in bytes.

#### `type MountUploadRequest` (struct)

```go
type MountUploadRequest struct {
	// Mimetype: MIME type of the file being uploaded.
	Mimetype string `json:"mimetype,omitzero"`
	// MountRelativePath: Supports subdirectories (e.g. "data/output.csv", "images/charts/chart.png").
	MountRelativePath string `json:"mount_relative_path"`
}
```

MountUploadRequest carries JSON request parameters sent to the Composio API (mimetype, mount_relative_path).

**Campos:**

- `Mimetype` (`string`) — tag ``json:"mimetype,omitzero"``: Mimetype: MIME type of the file being uploaded.
- `MountRelativePath` (`string`) — tag ``json:"mount_relative_path"``: MountRelativePath: Supports subdirectories (e.g. "data/output.csv", "images/charts/chart.png").

#### `type MountUploadResponse` (struct)

```go
type MountUploadResponse struct {
	// ExpiresAt: ISO 8601 timestamp when the upload URL expires.
	ExpiresAt string `json:"expires_at"`
	// MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
	MountRelativePath string `json:"mount_relative_path"`
	// SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
	SandboxMountPrefix string `json:"sandbox_mount_prefix"`
	// UploadURL: Presigned upload URL — PUT the file content here.
	UploadURL string `json:"upload_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

MountUploadResponse holds structured response data returned by the Composio API (expires_at, mount_relative_path, sandbox_mount_prefix, upload_url).

**Campos:**

- `ExpiresAt` (`string`) — tag ``json:"expires_at"``: ExpiresAt: ISO 8601 timestamp when the upload URL expires.
- `MountRelativePath` (`string`) — tag ``json:"mount_relative_path"``: MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
- `SandboxMountPrefix` (`string`) — tag ``json:"sandbox_mount_prefix"``: SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
- `UploadURL` (`string`) — tag ``json:"upload_url"``: UploadURL: Presigned upload URL — PUT the file content here.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v MountUploadResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes MountUploadResponse, merging preserved Extra fields.

```go
func (v *MountUploadResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes MountUploadResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type Nullable` (struct)

```go
type Nullable[T any] struct {
	// Value holds the decoded or assigned value when Set is true and Null is false.
	Value T
	// Set reports whether the field was explicitly provided.
	Set bool
	// Null reports whether the field was explicitly set to JSON null.
	Null bool
}
```

Nullable represents an optional JSON field with three distinct states:
omitted (Set is false), explicit JSON null (Set is true, Null is true), or
a concrete value (Set is true, Null is false).

Struct fields of type Nullable[T] should use the json:"...,omitzero" tag so
unset values are omitted while explicit null values serialize as JSON null.

**Campos:**

- `Value` (`T`): Value holds the decoded or assigned value when Set is true and Null is false.
- `Set` (`bool`): Set reports whether the field was explicitly provided.
- `Null` (`bool`): Null reports whether the field was explicitly set to JSON null.

**Construtores:**

```go
func Null[T any]() Nullable[T]
```

- **Retornos:** `Nullable[T]`

Null returns a [Nullable] representing an explicit JSON null.

```go
func Some[T any](v T) Nullable[T]
```

- **Parâmetros:** `v T`
- **Retornos:** `Nullable[T]`

Some returns a [Nullable] holding value v.

**Métodos:**

```go
func (n Nullable[T]) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether n is unset, enabling json:",omitzero" to omit unset
fields while preserving explicit null values.

```go
func (n Nullable[T]) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes n as JSON null when n.Null is true or n.Set is false,
and otherwise marshals n.Value.

```go
func (n *Nullable[T]) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON value or null into n, distinguishing explicit
null from a concrete value.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client] created by [NewClient] or [NewClientFromEnv].

**Construtores:**

```go
func WithAPIKey(key Secret) Option
```

- **Parâmetros:** `key Secret`
- **Retornos:** `Option`

WithAPIKey configures the project API key sent in the x-api-key header on
routes that accept ApiKeyAuth.

```go
func WithAuth(auth Authenticator) Option
```

- **Parâmetros:** `auth Authenticator`
- **Retornos:** `Option`

WithAuth sets a custom fallback [Authenticator] used on authenticated routes
when no matching API key was configured via [WithAPIKey], [WithOrgAPIKey], or
[WithUserAPIKey]. It is never invoked on unauthenticated routes or presigned
upload URLs.

```go
func WithBaseURL(rawURL string) Option
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `Option`

WithBaseURL overrides the API base URL (default
"https://backend.composio.dev"). Only HTTPS URLs are accepted, except for
loopback addresses (localhost, 127.0.0.0/8, ::1), where HTTP is allowed.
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

WithHeader adds a default header sent on every Composio API request (never
on presigned upload URLs). It rejects invalid header names or values as well
as Authorization, Host, Content-Length, x-api-key, x-org-api-key, and
x-user-api-key.

```go
func WithIdleTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithIdleTimeout sets the inactivity timeout renewed on every read chunk
during streaming uploads (such as [FilesService.PutPresigned]).

```go
func WithLogger(logger *slog.Logger) Option
```

- **Parâmetros:** `logger *slog.Logger`
- **Retornos:** `Option`

WithLogger configures an [*slog.Logger] that receives Debug-level request
summaries without headers, bodies, query strings, or presigned URLs.

```go
func WithMaxResponseBytes(n int64) Option
```

- **Parâmetros:** `n int64`
- **Retornos:** `Option`

WithMaxResponseBytes sets the maximum number of bytes read from an HTTP
response body before returning [ErrResponseTooLarge].

```go
func WithOrgAPIKey(key Secret) Option
```

- **Parâmetros:** `key Secret`
- **Retornos:** `Option`

WithOrgAPIKey configures the organization API key sent in the x-org-api-key
header on routes that accept OrgApiKeyAuth.

```go
func WithRetry(policy RetryPolicy) Option
```

- **Parâmetros:** `policy RetryPolicy`
- **Retornos:** `Option`

WithRetry configures the [RetryPolicy] used for transient failures on
read-only requests.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the per-attempt timeout covering request transmission and
response body reading for standard API calls.

```go
func WithUserAPIKey(key Secret) Option
```

- **Parâmetros:** `key Secret`
- **Retornos:** `Option`

WithUserAPIKey configures the user API key sent in the x-user-api-key header
on routes that accept UserApiKeyAuth.

```go
func WithUserAgent(ua string) Option
```

- **Parâmetros:** `ua string`
- **Retornos:** `Option`

WithUserAgent overrides the default User-Agent header
("composio-sdk-go/<Version>").

#### `type OrgListOptions` (struct)

```go
type OrgListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

OrgListOptions holds URL query filters for [OrgService.List].

**Campos:**

- `Limit` (`int`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type OrgListResponse` (struct)

```go
type OrgListResponse struct {
	// CurrentPage: CurrentPage stores the "current_page" field value.
	CurrentPage float64 `json:"current_page"`
	// NextCursor: NextCursor stores the "next_cursor" field value.
	NextCursor string `json:"next_cursor,omitzero"`
	// Organizations: Organizations stores the "organizations" field value.
	Organizations []OrgListResponseOrganizationsItem `json:"organizations"`
	// TotalItems: TotalItems stores the "total_items" field value.
	TotalItems float64 `json:"total_items"`
	// TotalPages: TotalPages stores the "total_pages" field value.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

OrgListResponse holds structured response data returned by the Composio API (current_page, next_cursor, organizations, total_items, and more).

**Campos:**

- `CurrentPage` (`float64`) — tag ``json:"current_page"``: CurrentPage: CurrentPage stores the "current_page" field value.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitzero"``: NextCursor: NextCursor stores the "next_cursor" field value.
- `Organizations` (`[]OrgListResponseOrganizationsItem`) — tag ``json:"organizations"``: Organizations: Organizations stores the "organizations" field value.
- `TotalItems` (`float64`) — tag ``json:"total_items"``: TotalItems: TotalItems stores the "total_items" field value.
- `TotalPages` (`float64`) — tag ``json:"total_pages"``: TotalPages: TotalPages stores the "total_pages" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v OrgListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes OrgListResponse, merging preserved Extra fields.

```go
func (v *OrgListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes OrgListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type OrgListResponseOrganizationsItem` (struct)

```go
type OrgListResponseOrganizationsItem struct {
	// CreatedAt: When the organization was created.
	CreatedAt string `json:"created_at"`
	// ID: Unique identifier for the organization.
	ID string `json:"id"`
	// Name: Name of the organization.
	Name string `json:"name"`
	// UpdatedAt: When the organization was last updated.
	UpdatedAt string `json:"updated_at"`
}
```

OrgListResponseOrganizationsItem holds structured response data returned by the Composio API (created_at, id, name, updated_at).

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: When the organization was created.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier for the organization.
- `Name` (`string`) — tag ``json:"name"``: Name: Name of the organization.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: When the organization was last updated.

#### `type OrgService` (struct)

```go
type OrgService struct {
	// client is the parent HTTP client.
	client *Client
}
```

OrgService exposes Composio Platform API v3.1 endpoints for Org.

**Métodos:**

```go
func (s *OrgService) List(ctx context.Context, opts *OrgListOptions) (OrgListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *OrgListOptions`
- **Retornos:** `OrgListResponse`, `*Response`, `error`

List calls GET /api/v3.1/org/list.

```go
func (s *OrgService) UsageByEntity(ctx context.Context, entityType string, in OrgUsageEntityRequest) (UsageByEntity, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `in OrgUsageEntityRequest`
- **Retornos:** `UsageByEntity`, `*Response`, `error`

UsageByEntity calls POST /api/v3.1/org/usage/{entity_type}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *OrgService) UsageSummary(ctx context.Context, in OrgUsageSummaryRequest) (UsageSummary, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in OrgUsageSummaryRequest`
- **Retornos:** `UsageSummary`, `*Response`, `error`

UsageSummary calls POST /api/v3.1/org/usage/summary.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

#### `type OrgUsageEntityRequest` (struct)

```go
type OrgUsageEntityRequest struct {
	// Filters: Filters stores the "filters" field value.
	Filters *OrgUsageSummaryRequestFilters `json:"filters,omitzero"`
	// From: Inclusive range start (Unix epoch milliseconds).
	From *float64 `json:"from,omitzero"`
	// GroupBy: Dimension or column to group results by.
	GroupBy string `json:"group_by,omitzero"`
	// Limit: Maximum number of groups to return.
	Limit *int64 `json:"limit,omitzero"`
	// OrderBy: Field to order groups by.
	OrderBy string `json:"order_by,omitzero"`
	// OrderDirection: Sort direction.
	OrderDirection string `json:"order_direction,omitzero"`
	// To: Exclusive range end (Unix epoch milliseconds).
	To *float64 `json:"to,omitzero"`
}
```

OrgUsageEntityRequest carries JSON request parameters sent to the Composio API (filters, from, group_by, limit, and more).

**Campos:**

- `Filters` (`*OrgUsageSummaryRequestFilters`) — tag ``json:"filters,omitzero"``: Filters: Filters stores the "filters" field value.
- `From` (`*float64`) — tag ``json:"from,omitzero"``: From: Inclusive range start (Unix epoch milliseconds).
- `GroupBy` (`string`) — tag ``json:"group_by,omitzero"``: GroupBy: Dimension or column to group results by.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of groups to return.
- `OrderBy` (`string`) — tag ``json:"order_by,omitzero"``: OrderBy: Field to order groups by.
- `OrderDirection` (`string`) — tag ``json:"order_direction,omitzero"``: OrderDirection: Sort direction.
- `To` (`*float64`) — tag ``json:"to,omitzero"``: To: Exclusive range end (Unix epoch milliseconds).

#### `type OrgUsageSummaryRequest` (struct)

```go
type OrgUsageSummaryRequest struct {
	// EntityTypes: Filter to these metering entity types.
	EntityTypes []string `json:"entity_types,omitzero"`
	// Filters: Filters stores the "filters" field value.
	Filters *OrgUsageSummaryRequestFilters `json:"filters,omitzero"`
	// From: Inclusive range start (Unix epoch milliseconds).
	From *float64 `json:"from,omitzero"`
	// To: Exclusive range end (Unix epoch milliseconds).
	To *float64 `json:"to,omitzero"`
}
```

OrgUsageSummaryRequest carries JSON request parameters sent to the Composio API (entity_types, filters, from, to).

**Campos:**

- `EntityTypes` (`[]string`) — tag ``json:"entity_types,omitzero"``: EntityTypes: Filter to these metering entity types.
- `Filters` (`*OrgUsageSummaryRequestFilters`) — tag ``json:"filters,omitzero"``: Filters: Filters stores the "filters" field value.
- `From` (`*float64`) — tag ``json:"from,omitzero"``: From: Inclusive range start (Unix epoch milliseconds).
- `To` (`*float64`) — tag ``json:"to,omitzero"``: To: Exclusive range end (Unix epoch milliseconds).

#### `type OrgUsageSummaryRequestFilters` (struct)

```go
type OrgUsageSummaryRequestFilters struct {
	// ProjectID: Restrict aggregates to one or more projects (must belong to the authenticated organization).
	ProjectID []string `json:"project_id,omitzero"`
	// SessionID: Filter to events matching these session IDs.
	SessionID []string `json:"session_id,omitzero"`
	// UserID: Filter to events matching these external end-user IDs.
	UserID []string `json:"user_id,omitzero"`
}
```

OrgUsageSummaryRequestFilters carries JSON request parameters sent to the Composio API (project_id, session_id, user_id).

**Campos:**

- `ProjectID` (`[]string`) — tag ``json:"project_id,omitzero"``: ProjectID: Restrict aggregates to one or more projects (must belong to the authenticated organization).
- `SessionID` (`[]string`) — tag ``json:"session_id,omitzero"``: SessionID: Filter to events matching these session IDs.
- `UserID` (`[]string`) — tag ``json:"user_id,omitzero"``: UserID: Filter to events matching these external end-user IDs.

#### `type OwnedProjectListOptions` (struct)

```go
type OwnedProjectListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

OwnedProjectListOptions holds URL query filters for [ProjectsService.ListOwned].

**Campos:**

- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type OwnedProjectListResponse` (struct)

```go
type OwnedProjectListResponse struct {
	// CurrentPage: CurrentPage stores the "current_page" field value.
	CurrentPage float64 `json:"current_page"`
	// Data: Data stores the "data" field value.
	Data []ProjectSummary `json:"data"`
	// NextCursor: NextCursor stores the "next_cursor" field value.
	NextCursor string `json:"next_cursor,omitzero"`
	// TotalItems: TotalItems stores the "total_items" field value.
	TotalItems float64 `json:"total_items"`
	// TotalPages: TotalPages stores the "total_pages" field value.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

OwnedProjectListResponse holds structured response data returned by the Composio API (current_page, data, next_cursor, total_items, and more).

**Campos:**

- `CurrentPage` (`float64`) — tag ``json:"current_page"``: CurrentPage: CurrentPage stores the "current_page" field value.
- `Data` (`[]ProjectSummary`) — tag ``json:"data"``: Data: Data stores the "data" field value.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitzero"``: NextCursor: NextCursor stores the "next_cursor" field value.
- `TotalItems` (`float64`) — tag ``json:"total_items"``: TotalItems: TotalItems stores the "total_items" field value.
- `TotalPages` (`float64`) — tag ``json:"total_pages"``: TotalPages: TotalPages stores the "total_pages" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v OwnedProjectListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes OwnedProjectListResponse, merging preserved Extra fields.

```go
func (v *OwnedProjectListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes OwnedProjectListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Items contains the resources returned in this page.
	Items []T `json:"items"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"next_cursor,omitzero"`
	// CurrentPage is the 1-based page number returned by the server, if present.
	CurrentPage int `json:"current_page,omitzero"`
	// TotalItems is the total number of matching items reported by the server.
	TotalItems int `json:"total_items,omitzero"`
	// TotalPages is the total number of pages reported by the server.
	TotalPages int `json:"total_pages,omitzero"`
}
```

Page holds a single page of items returned by a cursor-paginated Composio
list endpoint.

**Campos:**

- `Items` (`[]T`) — tag ``json:"items"``: Items contains the resources returned in this page.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitzero"``: NextCursor is the opaque cursor to request the next page, or empty when no
- `CurrentPage` (`int`) — tag ``json:"current_page,omitzero"``: CurrentPage is the 1-based page number returned by the server, if present.
- `TotalItems` (`int`) — tag ``json:"total_items,omitzero"``: TotalItems is the total number of matching items reported by the server.
- `TotalPages` (`int`) — tag ``json:"total_pages,omitzero"``: TotalPages is the total number of pages reported by the server.

#### `type Project` (struct)

```go
type Project struct {
	// APIKeys: Array of API keys for the project, including their properties.
	APIKeys []ProjectAPIKeysItem `json:"api_keys"`
	// Config: Config stores the "config" field value.
	Config *ProjectConfig `json:"config"`
	// CreatedAt: ISO timestamp when the project was created.
	CreatedAt string `json:"created_at"`
	// Deleted: Whether this project has been deleted.
	Deleted bool `json:"deleted"`
	// Email: Email address associated with the project.
	Email string `json:"email"`
	// EventWebhookURL: DEPRECATED: No longer used.
	EventWebhookURL string `json:"event_webhook_url"`
	// ID: Unique identifier for the project.
	ID string `json:"id"`
	// IsNewWebhook: Deprecated: Please refer to webhook_version instead.
	IsNewWebhook bool `json:"is_new_webhook,omitzero"`
	// LastSubscribedAt: ISO timestamp when the project last subscribed to updates.
	LastSubscribedAt string `json:"last_subscribed_at,omitzero"`
	// Name: Name of the project.
	Name string `json:"name"`
	// OrgID: Identifier of the organization that owns this project.
	OrgID string `json:"org_id"`
	// TriggersEnabled: Whether triggers are enabled for this project.
	TriggersEnabled bool `json:"triggers_enabled,omitzero"`
	// UpdatedAt: ISO timestamp when the project was last updated.
	UpdatedAt string `json:"updated_at"`
	// WebhookSecret: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
	WebhookSecret Secret `json:"webhook_secret"`
	// WebhookURL: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
	WebhookURL string `json:"webhook_url"`
	// WebhookVersion: Payload format version for Pusher real-time events only.
	WebhookVersion string `json:"webhook_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Project holds structured response data returned by the Composio API (api_keys, config, created_at, deleted, and more).

**Campos:**

- `APIKeys` (`[]ProjectAPIKeysItem`) — tag ``json:"api_keys"``: APIKeys: Array of API keys for the project, including their properties.
- `Config` (`*ProjectConfig`) — tag ``json:"config"``: Config: Config stores the "config" field value.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: ISO timestamp when the project was created.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted: Whether this project has been deleted.
- `Email` (`string`) — tag ``json:"email"``: Email: Email address associated with the project.
- `EventWebhookURL` (`string`) — tag ``json:"event_webhook_url"``: EventWebhookURL: DEPRECATED: No longer used.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier for the project.
- `IsNewWebhook` (`bool`) — tag ``json:"is_new_webhook,omitzero"``: IsNewWebhook: Deprecated: Please refer to webhook_version instead.
- `LastSubscribedAt` (`string`) — tag ``json:"last_subscribed_at,omitzero"``: LastSubscribedAt: ISO timestamp when the project last subscribed to updates.
- `Name` (`string`) — tag ``json:"name"``: Name: Name of the project.
- `OrgID` (`string`) — tag ``json:"org_id"``: OrgID: Identifier of the organization that owns this project.
- `TriggersEnabled` (`bool`) — tag ``json:"triggers_enabled,omitzero"``: TriggersEnabled: Whether triggers are enabled for this project.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: ISO timestamp when the project was last updated.
- `WebhookSecret` (`Secret`) — tag ``json:"webhook_secret"``: WebhookSecret: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
- `WebhookURL` (`string`) — tag ``json:"webhook_url"``: WebhookURL: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
- `WebhookVersion` (`string`) — tag ``json:"webhook_version"``: WebhookVersion: Payload format version for Pusher real-time events only.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v Project) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Project, merging preserved Extra fields.

```go
func (v *Project) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Project, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectAPIKey` (struct)

```go
type ProjectAPIKey struct {
	// AllowedIPs: The addresses the key may be used from; empty means any address.
	AllowedIPs []string `json:"allowed_ips"`
	// CreatedAt: When the key was created, ISO 8601.
	CreatedAt string `json:"created_at"`
	// CreatedBy: The email of the organization member who created the key.
	CreatedBy string `json:"created_by"`
	// ID: The API key id.
	ID string `json:"id"`
	// KeyPreview: The masked key, for example `ak_**xyz1`.
	KeyPreview string `json:"key_preview"`
	// Name: The name of the key.
	Name string `json:"name"`
	// Policy: What the key may do.
	Policy *ProjectAPIKeyPolicy `json:"policy"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectAPIKey holds structured response data returned by the Composio API (allowed_ips, created_at, created_by, id, and more).

**Campos:**

- `AllowedIPs` (`[]string`) — tag ``json:"allowed_ips"``: AllowedIPs: The addresses the key may be used from; empty means any address.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: When the key was created, ISO 8601.
- `CreatedBy` (`string`) — tag ``json:"created_by"``: CreatedBy: The email of the organization member who created the key.
- `ID` (`string`) — tag ``json:"id"``: ID: The API key id.
- `KeyPreview` (`string`) — tag ``json:"key_preview"``: KeyPreview: The masked key, for example `ak_**xyz1`.
- `Name` (`string`) — tag ``json:"name"``: Name: The name of the key.
- `Policy` (`*ProjectAPIKeyPolicy`) — tag ``json:"policy"``: Policy: What the key may do.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectAPIKey) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectAPIKey, merging preserved Extra fields.

```go
func (v *ProjectAPIKey) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectAPIKey, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectAPIKeyPolicy` (struct)

```go
type ProjectAPIKeyPolicy struct {
	// Mode: Mode stores the "mode" field value.
	Mode string `json:"mode"`
	// Permissions: Permissions stores the "permissions" field value.
	Permissions []ProjectAPIKeyPolicyPermissionsItem `json:"permissions"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectAPIKeyPolicy holds structured response data returned by the Composio API (mode, permissions).

**Campos:**

- `Mode` (`string`) — tag ``json:"mode"``: Mode: Mode stores the "mode" field value.
- `Permissions` (`[]ProjectAPIKeyPolicyPermissionsItem`) — tag ``json:"permissions"``: Permissions: Permissions stores the "permissions" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectAPIKeyPolicy) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectAPIKeyPolicy, merging preserved Extra fields.

```go
func (v *ProjectAPIKeyPolicy) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectAPIKeyPolicy, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectAPIKeyPolicyPermissionsItem` (struct)

```go
type ProjectAPIKeyPolicyPermissionsItem struct {
	// Access: Access stores the "access" field value.
	Access string `json:"access"`
	// Preset: Preset stores the "preset" field value.
	Preset string `json:"preset"`
}
```

ProjectAPIKeyPolicyPermissionsItem holds structured response data returned by the Composio API (access, preset).

**Campos:**

- `Access` (`string`) — tag ``json:"access"``: Access: Access stores the "access" field value.
- `Preset` (`string`) — tag ``json:"preset"``: Preset: Preset stores the "preset" field value.

#### `type ProjectAPIKeysItem` (struct)

```go
type ProjectAPIKeysItem struct {
	// CreatedAt: ISO 8601 timestamp when the API key was created.
	CreatedAt string `json:"created_at"`
	// ID: Unique identifier for the API key.
	ID string `json:"id"`
	// Key: Masked API key value.
	Key string `json:"key"`
	// Name: User-defined name for the API key.
	Name string `json:"name"`
}
```

ProjectAPIKeysItem holds structured response data returned by the Composio API (created_at, id, key, name).

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: ISO 8601 timestamp when the API key was created.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier for the API key.
- `Key` (`string`) — tag ``json:"key"``: Key: Masked API key value.
- `Name` (`string`) — tag ``json:"name"``: Name: User-defined name for the API key.

#### `type ProjectConfig` (struct)

```go
type ProjectConfig struct {
	// DisplayName: App name shown to end users on the hosted Connect Link page, or null when Composio is shown.
	DisplayName string `json:"display_name"`
	// EnableInstant: Whether Instant Toolkits are enabled for this project.
	EnableInstant bool `json:"enable_instant"`
	// Is2FaEnabled: Whether connecting an account asks the user for a second factor.
	Is2FaEnabled bool `json:"is_2FA_enabled"`
	// LogoURL: Logo shown to end users on the hosted Connect Link page, or null when the Composio logo is shown.
	LogoURL string `json:"logo_url"`
	// SignedURLFileExpiryInSeconds: How long presigned download URLs for tool-execution files stay valid, in seconds.
	SignedURLFileExpiryInSeconds float64 `json:"signed_url_file_expiry_in_seconds"`
	// Theme: Theme of the hosted Connect Link page.
	Theme json.RawMessage `json:"theme"`
	// ZdrEnabled: Whether Zero Data Retention is enabled for this project.
	ZdrEnabled bool `json:"zdr_enabled"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectConfig holds structured response data returned by the Composio API (display_name, enable_instant, is_2FA_enabled, logo_url, and more).

**Campos:**

- `DisplayName` (`string`) — tag ``json:"display_name"``: DisplayName: App name shown to end users on the hosted Connect Link page, or null when Composio is shown.
- `EnableInstant` (`bool`) — tag ``json:"enable_instant"``: EnableInstant: Whether Instant Toolkits are enabled for this project.
- `Is2FaEnabled` (`bool`) — tag ``json:"is_2FA_enabled"``: Is2FaEnabled: Whether connecting an account asks the user for a second factor.
- `LogoURL` (`string`) — tag ``json:"logo_url"``: LogoURL: Logo shown to end users on the hosted Connect Link page, or null when the Composio logo is shown.
- `SignedURLFileExpiryInSeconds` (`float64`) — tag ``json:"signed_url_file_expiry_in_seconds"``: SignedURLFileExpiryInSeconds: How long presigned download URLs for tool-execution files stay valid, in seconds.
- `Theme` (`json.RawMessage`) — tag ``json:"theme"``: Theme: Theme of the hosted Connect Link page.
- `ZdrEnabled` (`bool`) — tag ``json:"zdr_enabled"``: ZdrEnabled: Whether Zero Data Retention is enabled for this project.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectConfig, merging preserved Extra fields.

```go
func (v *ProjectConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectConfig, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectCreateRequest` (struct)

```go
type ProjectCreateRequest struct {
	// APIKeyAllowedIPs: IPv4 or IPv6 addresses allowed to use the project API key, at most 1024.
	APIKeyAllowedIPs []string `json:"api_key_allowed_ips,omitzero"`
	// APIKeyPermissions: Permission levels for the project API key.
	APIKeyPermissions []ProjectCreateRequestAPIKeyPermissionsItem `json:"api_key_permissions,omitzero"`
	// Config: Configuration for the project.
	Config *ProjectCreateRequestConfig `json:"config,omitzero"`
	// Name: A unique name for your project that follows the required format rules.
	Name string `json:"name"`
	// ShouldCreateAPIKey: Whether to create an API key for the project.
	ShouldCreateAPIKey *bool `json:"should_create_api_key,omitzero"`
}
```

ProjectCreateRequest carries JSON request parameters sent to the Composio API (api_key_allowed_ips, api_key_permissions, config, name, and more).

**Campos:**

- `APIKeyAllowedIPs` (`[]string`) — tag ``json:"api_key_allowed_ips,omitzero"``: APIKeyAllowedIPs: IPv4 or IPv6 addresses allowed to use the project API key, at most 1024.
- `APIKeyPermissions` (`[]ProjectCreateRequestAPIKeyPermissionsItem`) — tag ``json:"api_key_permissions,omitzero"``: APIKeyPermissions: Permission levels for the project API key.
- `Config` (`*ProjectCreateRequestConfig`) — tag ``json:"config,omitzero"``: Config: Configuration for the project.
- `Name` (`string`) — tag ``json:"name"``: Name: A unique name for your project that follows the required format rules.
- `ShouldCreateAPIKey` (`*bool`) — tag ``json:"should_create_api_key,omitzero"``: ShouldCreateAPIKey: Whether to create an API key for the project.

#### `type ProjectCreateRequestAPIKeyPermissionsItem` (struct)

```go
type ProjectCreateRequestAPIKeyPermissionsItem struct {
	// Access: Access stores the "access" field value.
	Access string `json:"access"`
	// Preset: Preset stores the "preset" field value.
	Preset string `json:"preset"`
}
```

ProjectCreateRequestAPIKeyPermissionsItem carries JSON request parameters sent to the Composio API (access, preset).

**Campos:**

- `Access` (`string`) — tag ``json:"access"``: Access: Access stores the "access" field value.
- `Preset` (`string`) — tag ``json:"preset"``: Preset: Preset stores the "preset" field value.

#### `type ProjectCreateRequestConfig` (struct)

```go
type ProjectCreateRequestConfig struct {
	// DisplayName: App name shown to end users on the hosted Connect Link page, up to 75 characters.
	DisplayName string `json:"display_name,omitzero"`
	// EnableInstant: Enable Instant Toolkits for this project.
	EnableInstant *bool `json:"enable_instant,omitzero"`
	// Is2FaEnabled: Is2FaEnabled stores the "is_2FA_enabled" field value.
	Is2FaEnabled *bool `json:"is_2FA_enabled,omitzero"`
	// IsComposioLinkEnabledForManagedAuth: Whether to enable composio link for managed authentication.
	IsComposioLinkEnabledForManagedAuth *bool `json:"is_composio_link_enabled_for_managed_auth,omitzero"`
	// LogVisibilitySetting: LogVisibilitySetting stores the "log_visibility_setting" field value.
	LogVisibilitySetting string `json:"log_visibility_setting,omitzero"`
	// LogoURL: URL of the logo shown to end users on the hosted Connect Link page.
	LogoURL string `json:"logo_url,omitzero"`
	// OAuthCallbackVerifierURL: Developer-hosted OAuth callback verifier URL.
	OAuthCallbackVerifierURL string `json:"oauth_callback_verifier_url,omitzero"`
	// SignedURLFileExpiryInSeconds: SignedURLFileExpiryInSeconds stores the "signed_url_file_expiry_in_seconds" field value.
	SignedURLFileExpiryInSeconds *float64 `json:"signed_url_file_expiry_in_seconds,omitzero"`
	// Theme: Theme of the hosted Connect Link page.
	Theme json.RawMessage `json:"theme,omitzero"`
	// ZdrEnabled: Enable Zero Data Retention for the new project.
	ZdrEnabled *bool `json:"zdr_enabled,omitzero"`
}
```

ProjectCreateRequestConfig carries JSON request parameters sent to the Composio API (display_name, enable_instant, is_2FA_enabled, is_composio_link_enabled_for_managed_auth, and more).

**Campos:**

- `DisplayName` (`string`) — tag ``json:"display_name,omitzero"``: DisplayName: App name shown to end users on the hosted Connect Link page, up to 75 characters.
- `EnableInstant` (`*bool`) — tag ``json:"enable_instant,omitzero"``: EnableInstant: Enable Instant Toolkits for this project.
- `Is2FaEnabled` (`*bool`) — tag ``json:"is_2FA_enabled,omitzero"``: Is2FaEnabled: Is2FaEnabled stores the "is_2FA_enabled" field value.
- `IsComposioLinkEnabledForManagedAuth` (`*bool`) — tag ``json:"is_composio_link_enabled_for_managed_auth,omitzero"``: IsComposioLinkEnabledForManagedAuth: Whether to enable composio link for managed authentication.
- `LogVisibilitySetting` (`string`) — tag ``json:"log_visibility_setting,omitzero"``: LogVisibilitySetting: LogVisibilitySetting stores the "log_visibility_setting" field value.
- `LogoURL` (`string`) — tag ``json:"logo_url,omitzero"``: LogoURL: URL of the logo shown to end users on the hosted Connect Link page.
- `OAuthCallbackVerifierURL` (`string`) — tag ``json:"oauth_callback_verifier_url,omitzero"``: OAuthCallbackVerifierURL: Developer-hosted OAuth callback verifier URL.
- `SignedURLFileExpiryInSeconds` (`*float64`) — tag ``json:"signed_url_file_expiry_in_seconds,omitzero"``: SignedURLFileExpiryInSeconds: SignedURLFileExpiryInSeconds stores the "signed_url_file_expiry_in_seconds" field value.
- `Theme` (`json.RawMessage`) — tag ``json:"theme,omitzero"``: Theme: Theme of the hosted Connect Link page.
- `ZdrEnabled` (`*bool`) — tag ``json:"zdr_enabled,omitzero"``: ZdrEnabled: Enable Zero Data Retention for the new project.

#### `type ProjectCreateResponse` (struct)

```go
type ProjectCreateResponse struct {
	// APIKey: API key for the project.
	APIKey Secret `json:"api_key"`
	// ID: Unique identifier for the project.
	ID string `json:"id"`
	// Name: Name of the project.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectCreateResponse holds structured response data returned by the Composio API (api_key, id, name).

**Campos:**

- `APIKey` (`Secret`) — tag ``json:"api_key"``: APIKey: API key for the project.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier for the project.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: Name of the project.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectCreateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectCreateResponse, merging preserved Extra fields.

```go
func (v *ProjectCreateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectDeleteOptions` (struct)

```go
type ProjectDeleteOptions struct {
	// RevokeOnDelete sets the "revoke_on_delete" query parameter.
	RevokeOnDelete *bool
}
```

ProjectDeleteOptions holds URL query filters for [ProjectsService.Delete].

**Campos:**

- `RevokeOnDelete` (`*bool`): RevokeOnDelete sets the "revoke_on_delete" query parameter.

#### `type ProjectDeleteResponse` (struct)

```go
type ProjectDeleteResponse struct {
	// RevokeJobID: Identifier of the background revoke job started for this delete.
	RevokeJobID string `json:"revoke_job_id,omitzero"`
	// Status: Status indicating successful deletion.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectDeleteResponse holds structured response data returned by the Composio API (revoke_job_id, status).

**Campos:**

- `RevokeJobID` (`string`) — tag ``json:"revoke_job_id,omitzero"``: RevokeJobID: Identifier of the background revoke job started for this delete.
- `Status` (`string`) — tag ``json:"status"``: Status: Status indicating successful deletion.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectDeleteResponse, merging preserved Extra fields.

```go
func (v *ProjectDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectKeyListOptions` (struct)

```go
type ProjectKeyListOptions struct {
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit int
}
```

ProjectKeyListOptions holds URL query filters for [ProjectsService.ListAPIKeys].

**Campos:**

- `Cursor` (`string`): Cursor sets the "cursor" query parameter.
- `Limit` (`int`): Limit sets the "limit" query parameter.

#### `type ProjectKeyListResponse` (struct)

```go
type ProjectKeyListResponse struct {
	// Items: Items stores the "items" field value.
	Items []ProjectKeyListResponseItemsItem `json:"items"`
	// NextCursor: Pass as `cursor` to read the next page; null on the last page.
	NextCursor string `json:"next_cursor"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectKeyListResponse holds structured response data returned by the Composio API (items, next_cursor).

**Campos:**

- `Items` (`[]ProjectKeyListResponseItemsItem`) — tag ``json:"items"``: Items: Items stores the "items" field value.
- `NextCursor` (`string`) — tag ``json:"next_cursor"``: NextCursor: Pass as `cursor` to read the next page; null on the last page.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectKeyListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectKeyListResponse, merging preserved Extra fields.

```go
func (v *ProjectKeyListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectKeyListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectKeyListResponseItemsItem` (struct)

```go
type ProjectKeyListResponseItemsItem struct {
	// AllowedIPCount: How many addresses the key may be used from; 0 means any address.
	AllowedIPCount int64 `json:"allowed_ip_count"`
	// CreatedAt: When the key was created, ISO 8601.
	CreatedAt string `json:"created_at"`
	// CreatedBy: The email of the organization member who created the key.
	CreatedBy string `json:"created_by"`
	// ID: The API key id.
	ID string `json:"id"`
	// KeyPreview: The masked key, for example `ak_**xyz1`.
	KeyPreview string `json:"key_preview"`
	// Name: The name of the key.
	Name string `json:"name"`
	// PolicyMode: What the key may do: `full`, `scoped` or `legacy_proxy_execute`.
	PolicyMode string `json:"policy_mode"`
}
```

ProjectKeyListResponseItemsItem holds structured response data returned by the Composio API (allowed_ip_count, created_at, created_by, id, and more).

**Campos:**

- `AllowedIPCount` (`int64`) — tag ``json:"allowed_ip_count"``: AllowedIPCount: How many addresses the key may be used from; 0 means any address.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: When the key was created, ISO 8601.
- `CreatedBy` (`string`) — tag ``json:"created_by"``: CreatedBy: The email of the organization member who created the key.
- `ID` (`string`) — tag ``json:"id"``: ID: The API key id.
- `KeyPreview` (`string`) — tag ``json:"key_preview"``: KeyPreview: The masked key, for example `ak_**xyz1`.
- `Name` (`string`) — tag ``json:"name"``: Name: The name of the key.
- `PolicyMode` (`string`) — tag ``json:"policy_mode"``: PolicyMode: What the key may do: `full`, `scoped` or `legacy_proxy_execute`.

#### `type ProjectKeyRegenResponse` (struct)

```go
type ProjectKeyRegenResponse struct {
	// APIKey: The newly generated API key for this project.
	APIKey *ProjectAPIKeysItem `json:"api_key"`
	// Message: Success message.
	Message string `json:"message"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectKeyRegenResponse holds structured response data returned by the Composio API (api_key, message).

**Campos:**

- `APIKey` (`*ProjectAPIKeysItem`) — tag ``json:"api_key"``: APIKey: The newly generated API key for this project.
- `Message` (`string`) — tag ``json:"message"``: Message: Success message.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectKeyRegenResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectKeyRegenResponse, merging preserved Extra fields.

```go
func (v *ProjectKeyRegenResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectKeyRegenResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectKeyUpdateRequest` (struct)

```go
type ProjectKeyUpdateRequest struct {
	// AllowedIPs: The IPv4 and IPv6 addresses the key may be used from, at most 1024.
	AllowedIPs []string `json:"allowed_ips,omitzero"`
	// Name: A new name for the key.
	Name string `json:"name,omitzero"`
	// Policy: What the key may do: `{ "mode": "full" }`, or `{ "mode": "scoped", "permissions": [...] }`. Presets left out of `permissions` are set to `none`..
	Policy *ProjectKeyUpdateRequestPolicy `json:"policy,omitzero"`
}
```

ProjectKeyUpdateRequest carries JSON request parameters sent to the Composio API (allowed_ips, name, policy).

**Campos:**

- `AllowedIPs` (`[]string`) — tag ``json:"allowed_ips,omitzero"``: AllowedIPs: The IPv4 and IPv6 addresses the key may be used from, at most 1024.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: A new name for the key.
- `Policy` (`*ProjectKeyUpdateRequestPolicy`) — tag ``json:"policy,omitzero"``: Policy: What the key may do: `{ "mode": "full" }`, or `{ "mode": "scoped", "permissions": [...] }`. Presets left out of `permissions` are set to `none`..

#### `type ProjectKeyUpdateRequestPolicy` (struct)

```go
type ProjectKeyUpdateRequestPolicy struct {
	// Mode: Mode stores the "mode" field value.
	Mode string `json:"mode"`
	// Permissions: Permissions stores the "permissions" field value.
	Permissions []ProjectCreateRequestAPIKeyPermissionsItem `json:"permissions"`
}
```

ProjectKeyUpdateRequestPolicy carries JSON request parameters sent to the Composio API (mode, permissions).

**Campos:**

- `Mode` (`string`) — tag ``json:"mode"``: Mode: Mode stores the "mode" field value.
- `Permissions` (`[]ProjectCreateRequestAPIKeyPermissionsItem`) — tag ``json:"permissions"``: Permissions: Permissions stores the "permissions" field value.

**Métodos:**

```go
func (v ProjectKeyUpdateRequestPolicy) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectKeyUpdateRequestPolicy. When Mode is "full" and
Permissions is nil, "permissions" is omitted; otherwise Permissions is
preserved as provided (including an explicit empty slice []).

#### `type ProjectListOptions` (struct)

```go
type ProjectListOptions struct {
	// ListAllOrgProjects sets the "list_all_org_projects" query parameter.
	ListAllOrgProjects *bool
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

ProjectListOptions holds URL query filters for [ProjectsService.List].

**Campos:**

- `ListAllOrgProjects` (`*bool`): ListAllOrgProjects sets the "list_all_org_projects" query parameter.
- `Limit` (`int`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type ProjectListResponse` (struct)

```go
type ProjectListResponse struct {
	// CurrentPage: CurrentPage stores the "current_page" field value.
	CurrentPage float64 `json:"current_page"`
	// Data: Data stores the "data" field value.
	Data []ProjectSummary `json:"data"`
	// NextCursor: NextCursor stores the "next_cursor" field value.
	NextCursor string `json:"next_cursor,omitzero"`
	// TotalItems: TotalItems stores the "total_items" field value.
	TotalItems float64 `json:"total_items"`
	// TotalPages: TotalPages stores the "total_pages" field value.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectListResponse holds a paginated list of projects returned by [ProjectsService.List].

**Campos:**

- `CurrentPage` (`float64`) — tag ``json:"current_page"``: CurrentPage: CurrentPage stores the "current_page" field value.
- `Data` (`[]ProjectSummary`) — tag ``json:"data"``: Data: Data stores the "data" field value.
- `NextCursor` (`string`) — tag ``json:"next_cursor,omitzero"``: NextCursor: NextCursor stores the "next_cursor" field value.
- `TotalItems` (`float64`) — tag ``json:"total_items"``: TotalItems: TotalItems stores the "total_items" field value.
- `TotalPages` (`float64`) — tag ``json:"total_pages"``: TotalPages: TotalPages stores the "total_pages" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectListResponse, merging preserved Extra fields.

```go
func (v *ProjectListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectSummary` (struct)

```go
type ProjectSummary struct {
	// CreatedAt: ISO timestamp when the project was created.
	CreatedAt string `json:"created_at"`
	// Deleted: Whether this project has been deleted.
	Deleted bool `json:"deleted"`
	// Email: Email address associated with the project.
	Email string `json:"email"`
	// EventWebhookURL: DEPRECATED: No longer used.
	EventWebhookURL string `json:"event_webhook_url"`
	// ID: Unique identifier for the project.
	ID string `json:"id"`
	// IsNewWebhook: Deprecated: Please refer to webhook_version instead.
	IsNewWebhook bool `json:"is_new_webhook,omitzero"`
	// LastSubscribedAt: ISO timestamp when the project last subscribed to updates.
	LastSubscribedAt string `json:"last_subscribed_at,omitzero"`
	// Name: Name of the project.
	Name string `json:"name"`
	// OrgID: Identifier of the organization that owns this project.
	OrgID string `json:"org_id"`
	// TriggersEnabled: Whether triggers are enabled for this project.
	TriggersEnabled bool `json:"triggers_enabled,omitzero"`
	// UpdatedAt: ISO timestamp when the project was last updated.
	UpdatedAt string `json:"updated_at"`
	// WebhookSecret: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
	WebhookSecret Secret `json:"webhook_secret"`
	// WebhookURL: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
	WebhookURL string `json:"webhook_url"`
	// WebhookVersion: Payload format version for Pusher real-time events only.
	WebhookVersion string `json:"webhook_version"`
}
```

ProjectSummary holds structured response data returned by the Composio API (created_at, deleted, email, event_webhook_url, and more).

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: ISO timestamp when the project was created.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted: Whether this project has been deleted.
- `Email` (`string`) — tag ``json:"email"``: Email: Email address associated with the project.
- `EventWebhookURL` (`string`) — tag ``json:"event_webhook_url"``: EventWebhookURL: DEPRECATED: No longer used.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier for the project.
- `IsNewWebhook` (`bool`) — tag ``json:"is_new_webhook,omitzero"``: IsNewWebhook: Deprecated: Please refer to webhook_version instead.
- `LastSubscribedAt` (`string`) — tag ``json:"last_subscribed_at,omitzero"``: LastSubscribedAt: ISO timestamp when the project last subscribed to updates.
- `Name` (`string`) — tag ``json:"name"``: Name: Name of the project.
- `OrgID` (`string`) — tag ``json:"org_id"``: OrgID: Identifier of the organization that owns this project.
- `TriggersEnabled` (`bool`) — tag ``json:"triggers_enabled,omitzero"``: TriggersEnabled: Whether triggers are enabled for this project.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: ISO timestamp when the project was last updated.
- `WebhookSecret` (`Secret`) — tag ``json:"webhook_secret"``: WebhookSecret: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
- `WebhookURL` (`string`) — tag ``json:"webhook_url"``: WebhookURL: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
- `WebhookVersion` (`string`) — tag ``json:"webhook_version"``: WebhookVersion: Payload format version for Pusher real-time events only.

#### `type ProjectUpdateRequest` (struct)

```go
type ProjectUpdateRequest struct {
	// Config: Config stores the "config" field value.
	Config *ProjectUpdateRequestConfig `json:"config"`
}
```

ProjectUpdateRequest carries JSON request parameters sent to the Composio API (config).

**Campos:**

- `Config` (`*ProjectUpdateRequestConfig`) — tag ``json:"config"``: Config: Config stores the "config" field value.

#### `type ProjectUpdateRequestConfig` (struct)

```go
type ProjectUpdateRequestConfig struct {
	// CustomerFileStorage: Experimental, paid plans only.
	CustomerFileStorage *ProjectUpdateRequestFileStorage `json:"customer_file_storage,omitzero"`
	// DisplayName: App name shown to end users on the hosted Connect Link page, up to 75 characters.
	DisplayName string `json:"display_name,omitzero"`
	// EnableInstant: Whether tools may use Composio instant accounts when the user has no connection of their own.
	EnableInstant *bool `json:"enable_instant,omitzero"`
	// LogoURL: Publicly reachable https URL of the logo shown to end users on the hosted Connect Link page.
	LogoURL json.RawMessage `json:"logo_url,omitzero"`
	// SignedURLFileExpiryInSeconds: How long presigned download URLs for tool-execution files stay valid, in seconds.
	SignedURLFileExpiryInSeconds *float64 `json:"signed_url_file_expiry_in_seconds,omitzero"`
	// Theme: Theme of the hosted Connect Link page.
	Theme json.RawMessage `json:"theme,omitzero"`
}
```

ProjectUpdateRequestConfig carries JSON request parameters sent to the Composio API (customer_file_storage, display_name, enable_instant, logo_url, and more).

**Campos:**

- `CustomerFileStorage` (`*ProjectUpdateRequestFileStorage`) — tag ``json:"customer_file_storage,omitzero"``: CustomerFileStorage: Experimental, paid plans only.
- `DisplayName` (`string`) — tag ``json:"display_name,omitzero"``: DisplayName: App name shown to end users on the hosted Connect Link page, up to 75 characters.
- `EnableInstant` (`*bool`) — tag ``json:"enable_instant,omitzero"``: EnableInstant: Whether tools may use Composio instant accounts when the user has no connection of their own.
- `LogoURL` (`json.RawMessage`) — tag ``json:"logo_url,omitzero"``: LogoURL: Publicly reachable https URL of the logo shown to end users on the hosted Connect Link page.
- `SignedURLFileExpiryInSeconds` (`*float64`) — tag ``json:"signed_url_file_expiry_in_seconds,omitzero"``: SignedURLFileExpiryInSeconds: How long presigned download URLs for tool-execution files stay valid, in seconds.
- `Theme` (`json.RawMessage`) — tag ``json:"theme,omitzero"``: Theme: Theme of the hosted Connect Link page.

#### `type ProjectUpdateRequestFileStorage` (struct)

```go
type ProjectUpdateRequestFileStorage struct {
	// Bucket: Name of the S3 bucket, without dots.
	Bucket string `json:"bucket"`
	// Provider: Provider stores the "provider" field value.
	Provider string `json:"provider"`
	// Region: AWS region of the bucket, such as us-east-1.
	Region string `json:"region"`
	// RoleArn: ARN of a role named composio-customer-* (without a path) in the bucket owner's account.
	RoleArn string `json:"role_arn"`
}
```

ProjectUpdateRequestFileStorage carries JSON request parameters sent to the Composio API (bucket, provider, region, role_arn).

**Campos:**

- `Bucket` (`string`) — tag ``json:"bucket"``: Bucket: Name of the S3 bucket, without dots.
- `Provider` (`string`) — tag ``json:"provider"``: Provider: Provider stores the "provider" field value.
- `Region` (`string`) — tag ``json:"region"``: Region: AWS region of the bucket, such as us-east-1.
- `RoleArn` (`string`) — tag ``json:"role_arn"``: RoleArn: ARN of a role named composio-customer-* (without a path) in the bucket owner's account.

#### `type ProjectUpdateResponse` (struct)

```go
type ProjectUpdateResponse struct {
	// Config: Config stores the "config" field value.
	Config *ProjectConfig `json:"config"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectUpdateResponse holds structured response data returned by the Composio API (config).

**Campos:**

- `Config` (`*ProjectConfig`) — tag ``json:"config"``: Config: Config stores the "config" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ProjectUpdateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectUpdateResponse, merging preserved Extra fields.

```go
func (v *ProjectUpdateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectUpdateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ProjectUsageEntityRequest` (struct)

```go
type ProjectUsageEntityRequest struct {
	// Filters: Filters stores the "filters" field value.
	Filters *ProjectUsageSummaryRequestFilters `json:"filters,omitzero"`
	// From: Inclusive range start (Unix epoch milliseconds).
	From *float64 `json:"from,omitzero"`
	// GroupBy: Dimension or column to group results by.
	GroupBy string `json:"group_by,omitzero"`
	// Limit: Maximum number of groups to return.
	Limit *int64 `json:"limit,omitzero"`
	// OrderBy: Field to order groups by.
	OrderBy string `json:"order_by,omitzero"`
	// OrderDirection: Sort direction.
	OrderDirection string `json:"order_direction,omitzero"`
	// To: Exclusive range end (Unix epoch milliseconds).
	To *float64 `json:"to,omitzero"`
}
```

ProjectUsageEntityRequest carries JSON request parameters sent to the Composio API (filters, from, group_by, limit, and more).

**Campos:**

- `Filters` (`*ProjectUsageSummaryRequestFilters`) — tag ``json:"filters,omitzero"``: Filters: Filters stores the "filters" field value.
- `From` (`*float64`) — tag ``json:"from,omitzero"``: From: Inclusive range start (Unix epoch milliseconds).
- `GroupBy` (`string`) — tag ``json:"group_by,omitzero"``: GroupBy: Dimension or column to group results by.
- `Limit` (`*int64`) — tag ``json:"limit,omitzero"``: Limit: Maximum number of groups to return.
- `OrderBy` (`string`) — tag ``json:"order_by,omitzero"``: OrderBy: Field to order groups by.
- `OrderDirection` (`string`) — tag ``json:"order_direction,omitzero"``: OrderDirection: Sort direction.
- `To` (`*float64`) — tag ``json:"to,omitzero"``: To: Exclusive range end (Unix epoch milliseconds).

#### `type ProjectUsageSummaryRequest` (struct)

```go
type ProjectUsageSummaryRequest struct {
	// EntityTypes: Filter to these metering entity types.
	EntityTypes []string `json:"entity_types,omitzero"`
	// Filters: Filters stores the "filters" field value.
	Filters *ProjectUsageSummaryRequestFilters `json:"filters,omitzero"`
	// From: Inclusive range start (Unix epoch milliseconds).
	From *float64 `json:"from,omitzero"`
	// To: Exclusive range end (Unix epoch milliseconds).
	To *float64 `json:"to,omitzero"`
}
```

ProjectUsageSummaryRequest carries JSON request parameters sent to the Composio API (entity_types, filters, from, to).

**Campos:**

- `EntityTypes` (`[]string`) — tag ``json:"entity_types,omitzero"``: EntityTypes: Filter to these metering entity types.
- `Filters` (`*ProjectUsageSummaryRequestFilters`) — tag ``json:"filters,omitzero"``: Filters: Filters stores the "filters" field value.
- `From` (`*float64`) — tag ``json:"from,omitzero"``: From: Inclusive range start (Unix epoch milliseconds).
- `To` (`*float64`) — tag ``json:"to,omitzero"``: To: Exclusive range end (Unix epoch milliseconds).

#### `type ProjectUsageSummaryRequestFilters` (struct)

```go
type ProjectUsageSummaryRequestFilters struct {
	// SessionID: Filter to events matching these session IDs.
	SessionID []string `json:"session_id,omitzero"`
	// UserID: Filter to events matching these external end-user IDs.
	UserID []string `json:"user_id,omitzero"`
}
```

ProjectUsageSummaryRequestFilters carries JSON request parameters sent to the Composio API (session_id, user_id).

**Campos:**

- `SessionID` (`[]string`) — tag ``json:"session_id,omitzero"``: SessionID: Filter to events matching these session IDs.
- `UserID` (`[]string`) — tag ``json:"user_id,omitzero"``: UserID: Filter to events matching these external end-user IDs.

#### `type ProjectsService` (struct)

```go
type ProjectsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ProjectsService exposes Composio Platform API v3.1 endpoints for Projects.

**Métodos:**

```go
func (s *ProjectsService) Create(ctx context.Context, in ProjectCreateRequest) (ProjectCreateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ProjectCreateRequest`
- **Retornos:** `ProjectCreateResponse`, `*Response`, `error`

Create calls POST /api/v3.1/org/owner/project/new.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ProjectsService) Delete(ctx context.Context, nanoID string, opts *ProjectDeleteOptions) (ProjectDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `opts *ProjectDeleteOptions`
- **Retornos:** `ProjectDeleteResponse`, `*Response`, `error`

Delete calls DELETE /api/v3.1/org/owner/project/{nano_id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ProjectsService) Get(ctx context.Context, nanoID string) (Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`
- **Retornos:** `Project`, `*Response`, `error`

Get calls GET /api/v3.1/org/owner/project/{nano_id}.

```go
func (s *ProjectsService) GetAPIKey(ctx context.Context, id string, keyID string) (ProjectAPIKey, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `keyID string`
- **Retornos:** `ProjectAPIKey`, `*Response`, `error`

GetAPIKey calls GET /api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}.

```go
func (s *ProjectsService) List(ctx context.Context, opts *ProjectListOptions) (ProjectListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *ProjectListOptions`
- **Retornos:** `ProjectListResponse`, `*Response`, `error`

List calls GET /api/v3.1/org/project/list.

```go
func (s *ProjectsService) ListAPIKeys(ctx context.Context, id string, opts *ProjectKeyListOptions) (ProjectKeyListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts *ProjectKeyListOptions`
- **Retornos:** `ProjectKeyListResponse`, `*Response`, `error`

ListAPIKeys calls GET /api/v3.1/org/owner/project/{id}/api_keys.

```go
func (s *ProjectsService) ListOwned(ctx context.Context, opts *OwnedProjectListOptions) (OwnedProjectListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *OwnedProjectListOptions`
- **Retornos:** `OwnedProjectListResponse`, `*Response`, `error`

ListOwned calls GET /api/v3.1/org/owner/project/list.

```go
func (s *ProjectsService) RegenerateAPIKey(ctx context.Context, nanoID string) (ProjectKeyRegenResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`
- **Retornos:** `ProjectKeyRegenResponse`, `*Response`, `error`

RegenerateAPIKey calls POST /api/v3.1/org/owner/project/{nano_id}/regenerate_api_key.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ProjectsService) Update(ctx context.Context, nanoID string, in ProjectUpdateRequest) (ProjectUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `in ProjectUpdateRequest`
- **Retornos:** `ProjectUpdateResponse`, `*Response`, `error`

Update calls PATCH /api/v3.1/org/owner/project/{nano_id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ProjectsService) UpdateAPIKey(ctx context.Context, id string, keyID string, in ProjectKeyUpdateRequest) (ProjectAPIKey, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `keyID string`, `in ProjectKeyUpdateRequest`
- **Retornos:** `ProjectAPIKey`, `*Response`, `error`

UpdateAPIKey calls PATCH /api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ProjectsService) UsageByEntity(ctx context.Context, entityType string, in ProjectUsageEntityRequest) (UsageByEntity, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `in ProjectUsageEntityRequest`
- **Retornos:** `UsageByEntity`, `*Response`, `error`

UsageByEntity calls POST /api/v3.1/project/usage/{entity_type}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ProjectsService) UsageSummary(ctx context.Context, in ProjectUsageSummaryRequest) (UsageSummary, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ProjectUsageSummaryRequest`
- **Retornos:** `UsageSummary`, `*Response`, `error`

UsageSummary calls POST /api/v3.1/project/usage/summary.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

#### `type PutPresignedOptions` (struct)

```go
type PutPresignedOptions struct {
	// ContentType is the MIME media type sent in the Content-Type header (for
	// example, "application/pdf" or "image/jpeg"). It is validated with
	// [mime.ParseMediaType] and must not contain control characters.
	ContentType string
	// ContentLength is the exact byte length of the upload body when known
	// (positive value). Zero or negative sends a chunked streaming upload.
	ContentLength int64
	// IdleTimeout overrides the client's idle timeout for this streaming upload.
	// The deadline resets on every chunk read from the body.
	IdleTimeout time.Duration
}
```

PutPresignedOptions configures [Client.PutPresigned] (and
[FilesService.PutPresigned]).

**Campos:**

- `ContentType` (`string`): ContentType is the MIME media type sent in the Content-Type header (for
- `ContentLength` (`int64`): ContentLength is the exact byte length of the upload body when known
- `IdleTimeout` (`time.Duration`): IdleTimeout overrides the client's idle timeout for this streaming upload.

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

#### `type RecommendScopesRequest` (struct)

```go
type RecommendScopesRequest struct {
	// AuthScheme: Auth scheme the connection will use.
	AuthScheme string `json:"auth_scheme,omitzero"`
	// AvailableScopes: Scopes your OAuth app can request.
	AvailableScopes []string `json:"available_scopes,omitzero"`
	// Exclude: Scopes the recommendation must not include; the solver picks documented alternatives and fails when none exist.
	Exclude []string `json:"exclude,omitzero"`
	// GrantContext: Context in which you want to grant scopes to your user.
	GrantContext json.RawMessage `json:"grant_context,omitzero"`
	// Include: Scopes the recommendation must include, irrespective of usage.
	Include []string `json:"include,omitzero"`
	// ToolkitVersion: Toolkit version to compute from; defaults to the latest published version.
	ToolkitVersion string `json:"toolkit_version,omitzero"`
	// Tools: Tool slugs to recommend scopes for; an empty list computes the recommendation across all of the toolkit’s tools.
	Tools []string `json:"tools"`
}
```

RecommendScopesRequest carries JSON request parameters sent to the Composio API (auth_scheme, available_scopes, exclude, grant_context, and more).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme,omitzero"``: AuthScheme: Auth scheme the connection will use.
- `AvailableScopes` (`[]string`) — tag ``json:"available_scopes,omitzero"``: AvailableScopes: Scopes your OAuth app can request.
- `Exclude` (`[]string`) — tag ``json:"exclude,omitzero"``: Exclude: Scopes the recommendation must not include; the solver picks documented alternatives and fails when none exist.
- `GrantContext` (`json.RawMessage`) — tag ``json:"grant_context,omitzero"``: GrantContext: Context in which you want to grant scopes to your user.
- `Include` (`[]string`) — tag ``json:"include,omitzero"``: Include: Scopes the recommendation must include, irrespective of usage.
- `ToolkitVersion` (`string`) — tag ``json:"toolkit_version,omitzero"``: ToolkitVersion: Toolkit version to compute from; defaults to the latest published version.
- `Tools` (`[]string`) — tag ``json:"tools"``: Tools: Tool slugs to recommend scopes for; an empty list computes the recommendation across all of the toolkit’s tools.

**Métodos:**

```go
func (v RecommendScopesRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RecommendScopesRequest ensuring required Tools never
serializes as JSON null without mutating the caller's value.

#### `type RecommendScopesResponse` (struct)

```go
type RecommendScopesResponse struct {
	// AuthScheme: Auth scheme the recommendation was computed under.
	AuthScheme string `json:"auth_scheme"`
	// GrantContext: The effective grant_context the recommendation was computed with - the toolkit default overlaid with your overrides; {} when none applies.
	GrantContext json.RawMessage `json:"grant_context"`
	// Scopes: Scopes stores the "scopes" field value.
	Scopes *RecommendScopesResponseScopes `json:"scopes"`
	// ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
	ToolkitVersion string `json:"toolkit_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RecommendScopesResponse holds structured response data returned by the Composio API (auth_scheme, grant_context, scopes, toolkit_version).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme"``: AuthScheme: Auth scheme the recommendation was computed under.
- `GrantContext` (`json.RawMessage`) — tag ``json:"grant_context"``: GrantContext: The effective grant_context the recommendation was computed with - the toolkit default overlaid with your overrides; {} when none applies.
- `Scopes` (`*RecommendScopesResponseScopes`) — tag ``json:"scopes"``: Scopes: Scopes stores the "scopes" field value.
- `ToolkitVersion` (`string`) — tag ``json:"toolkit_version"``: ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RecommendScopesResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RecommendScopesResponse, merging preserved Extra fields.

```go
func (v *RecommendScopesResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RecommendScopesResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RecommendScopesResponseScopes` (struct)

```go
type RecommendScopesResponseScopes struct {
	// Conditional: Scopes needed only for particular call-time inputs; the lists above already include them worst-case, so a caller that knows its inputs may subtract the rest.
	Conditional []RecommendScopesResponseScopesConditionalItem `json:"conditional"`
	// Fewest: Smallest scope set covering all requirements.
	Fewest []string `json:"fewest"`
	// LeastPrivilege: Narrowest documented option per requirement.
	LeastPrivilege []string `json:"least_privilege"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RecommendScopesResponseScopes holds structured response data returned by the Composio API (conditional, fewest, least_privilege).

**Campos:**

- `Conditional` (`[]RecommendScopesResponseScopesConditionalItem`) — tag ``json:"conditional"``: Conditional: Scopes needed only for particular call-time inputs; the lists above already include them worst-case, so a caller that knows its inputs may subtract the rest.
- `Fewest` (`[]string`) — tag ``json:"fewest"``: Fewest: Smallest scope set covering all requirements.
- `LeastPrivilege` (`[]string`) — tag ``json:"least_privilege"``: LeastPrivilege: Narrowest documented option per requirement.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RecommendScopesResponseScopes) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RecommendScopesResponseScopes, merging preserved Extra fields.

```go
func (v *RecommendScopesResponseScopes) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RecommendScopesResponseScopes, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RecommendScopesResponseScopesConditionalItem` (struct)

```go
type RecommendScopesResponseScopesConditionalItem struct {
	// For: Tool slugs that need this scope under the guard.
	For []string `json:"for"`
	// Scope: The scope needed only under the `when` guard.
	Scope string `json:"scope"`
	// When: Condition for when this scope is needed: input field name to qualifying values (any value matches within a field; all fields must match).
	When json.RawMessage `json:"when"`
}
```

RecommendScopesResponseScopesConditionalItem holds structured response data returned by the Composio API (for, scope, when).

**Campos:**

- `For` (`[]string`) — tag ``json:"for"``: For: Tool slugs that need this scope under the guard.
- `Scope` (`string`) — tag ``json:"scope"``: Scope: The scope needed only under the `when` guard.
- `When` (`json.RawMessage`) — tag ``json:"when"``: When: Condition for when this scope is needed: input field name to qualifying values (any value matches within a field; all fields must match).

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

Response holds metadata returned by an HTTP call to the Composio API.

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

RetryPolicy configures automatic retries for transient failures on read-only
requests. Write, publish, comment, message, delete, and tool-execution
operations are never retried automatically.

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
up to 3 total attempts with exponential backoff from 200ms to 5s for read-only
requests.

```go
func NoRetry() RetryPolicy
```

- **Retornos:** `RetryPolicy`

NoRetry returns a [RetryPolicy] that performs only a single attempt with no
retries.

#### `type RevokeAPIKeyRequest` (struct)

```go
type RevokeAPIKeyRequest struct {
	// APIKeys: Composio API keys to revoke.
	APIKeys []string `json:"api_keys"`
}
```

RevokeAPIKeyRequest carries JSON request parameters sent to the Composio API (api_keys).

**Campos:**

- `APIKeys` (`[]string`) — tag ``json:"api_keys"``: APIKeys: Composio API keys to revoke.

**Métodos:**

```go
func (v RevokeAPIKeyRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RevokeAPIKeyRequest ensuring required APIKeys never
serializes as JSON null without mutating the caller's value.

#### `type RevokeAPIKeyResponse` (struct)

```go
type RevokeAPIKeyResponse struct {
	// Received: Always true when the request body is valid.
	Received bool `json:"received"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RevokeAPIKeyResponse holds structured response data returned by the Composio API (received).

**Campos:**

- `Received` (`bool`) — tag ``json:"received"``: Received: Always true when the request body is valid.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RevokeAPIKeyResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RevokeAPIKeyResponse, merging preserved Extra fields.

```go
func (v *RevokeAPIKeyResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RevokeAPIKeyResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterAttachRequest` (struct)

```go
type RouterAttachRequest struct {
	// Experimental: Inline custom tools and toolkits for this request.
	Experimental *RouterAttachRequestExperimental `json:"experimental,omitzero"`
}
```

RouterAttachRequest carries JSON request parameters sent to the Composio API (experimental).

**Campos:**

- `Experimental` (`*RouterAttachRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Inline custom tools and toolkits for this request.

#### `type RouterAttachRequestExperimental` (struct)

```go
type RouterAttachRequestExperimental struct {
	// CustomToolkits: Custom toolkits with grouped tools.
	CustomToolkits []RouterSessionCreateRequestToolkitsItem `json:"custom_toolkits,omitzero"`
	// CustomTools: Custom tools to include in search.
	CustomTools []RouterSessionCreateRequestToolsItem2 `json:"custom_tools,omitzero"`
}
```

RouterAttachRequestExperimental carries JSON request parameters sent to the Composio API (custom_toolkits, custom_tools).

**Campos:**

- `CustomToolkits` (`[]RouterSessionCreateRequestToolkitsItem`) — tag ``json:"custom_toolkits,omitzero"``: CustomToolkits: Custom toolkits with grouped tools.
- `CustomTools` (`[]RouterSessionCreateRequestToolsItem2`) — tag ``json:"custom_tools,omitzero"``: CustomTools: Custom tools to include in search.

#### `type RouterExecuteMetaRequest` (struct)

```go
type RouterExecuteMetaRequest struct {
	// Arguments: The arguments required by the meta tool.
	Arguments json.RawMessage `json:"arguments,omitzero"`
	// Experimental: Inline custom tools and toolkits for this request.
	Experimental *RouterAttachRequestExperimental `json:"experimental,omitzero"`
	// InputResponses: The user's answers to an `input_required` response, keyed by the ids in its `input_requests`.
	InputResponses map[string]RouterExecuteRequestInputResponsesEntry `json:"input_responses,omitzero"`
	// RequestState: The `request_state` from the `input_required` response, sent back unchanged with `input_responses`.
	RequestState string `json:"request_state,omitzero"`
	// Slug: The unique slug identifier of the meta tool to execute.
	Slug string `json:"slug"`
}
```

RouterExecuteMetaRequest carries JSON request parameters sent to the Composio API (arguments, experimental, input_responses, request_state, and more).

**Campos:**

- `Arguments` (`json.RawMessage`) — tag ``json:"arguments,omitzero"``: Arguments: The arguments required by the meta tool.
- `Experimental` (`*RouterAttachRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Inline custom tools and toolkits for this request.
- `InputResponses` (`map[string]RouterExecuteRequestInputResponsesEntry`) — tag ``json:"input_responses,omitzero"``: InputResponses: The user's answers to an `input_required` response, keyed by the ids in its `input_requests`.
- `RequestState` (`string`) — tag ``json:"request_state,omitzero"``: RequestState: The `request_state` from the `input_required` response, sent back unchanged with `input_responses`.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: The unique slug identifier of the meta tool to execute.

#### `type RouterExecuteRequest` (struct)

```go
type RouterExecuteRequest struct {
	// Account: Account identifier to specify which connected account to use for direct tool execution.
	Account string `json:"account,omitzero"`
	// Arguments: The arguments required by the tool.
	Arguments json.RawMessage `json:"arguments,omitzero"`
	// EnableAutoWorkbenchOffload: When true, direct non-meta tool execution may return a workbench offload preview if the response exceeds the configured threshold and the.
	EnableAutoWorkbenchOffload *bool `json:"enable_auto_workbench_offload,omitzero"`
	// Experimental: Inline custom tools and toolkits for this request.
	Experimental *RouterAttachRequestExperimental `json:"experimental,omitzero"`
	// InputResponses: The user's answers to an `input_required` response, keyed by the ids in its `input_requests`.
	InputResponses map[string]RouterExecuteRequestInputResponsesEntry `json:"input_responses,omitzero"`
	// RequestState: The `request_state` from the `input_required` response, sent back unchanged with `input_responses`.
	RequestState string `json:"request_state,omitzero"`
	// ToolSlug: The unique slug identifier of the tool to execute.
	ToolSlug string `json:"tool_slug"`
}
```

RouterExecuteRequest carries JSON request parameters sent to the Composio API (account, arguments, enable_auto_workbench_offload, experimental, and more).

**Campos:**

- `Account` (`string`) — tag ``json:"account,omitzero"``: Account: Account identifier to specify which connected account to use for direct tool execution.
- `Arguments` (`json.RawMessage`) — tag ``json:"arguments,omitzero"``: Arguments: The arguments required by the tool.
- `EnableAutoWorkbenchOffload` (`*bool`) — tag ``json:"enable_auto_workbench_offload,omitzero"``: EnableAutoWorkbenchOffload: When true, direct non-meta tool execution may return a workbench offload preview if the response exceeds the configured threshold and the.
- `Experimental` (`*RouterAttachRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Inline custom tools and toolkits for this request.
- `InputResponses` (`map[string]RouterExecuteRequestInputResponsesEntry`) — tag ``json:"input_responses,omitzero"``: InputResponses: The user's answers to an `input_required` response, keyed by the ids in its `input_requests`.
- `RequestState` (`string`) — tag ``json:"request_state,omitzero"``: RequestState: The `request_state` from the `input_required` response, sent back unchanged with `input_responses`.
- `ToolSlug` (`string`) — tag ``json:"tool_slug"``: ToolSlug: The unique slug identifier of the tool to execute.

#### `type RouterExecuteRequestInputResponsesEntry` (struct)

```go
type RouterExecuteRequestInputResponsesEntry struct {
	// Action: `accept` when the user submitted the form, `decline` when they said no, `cancel` when they dismissed it.
	Action string `json:"action"`
	// Content: With `accept`, the user's answer: fields matching the question's `requested_schema`.
	Content json.RawMessage `json:"content,omitzero"`
}
```

RouterExecuteRequestInputResponsesEntry carries JSON request parameters sent to the Composio API (action, content).

**Campos:**

- `Action` (`string`) — tag ``json:"action"``: Action: `accept` when the user submitted the form, `decline` when they said no, `cancel` when they dismissed it.
- `Content` (`json.RawMessage`) — tag ``json:"content,omitzero"``: Content: With `accept`, the user's answer: fields matching the question's `requested_schema`.

#### `type RouterExecuteResponse` (struct)

```go
type RouterExecuteResponse struct {
	// Data: The data returned by the tool execution.
	Data json.RawMessage `json:"data"`
	// Error: Error message if the execution failed, null otherwise.
	Error string `json:"error"`
	// HookResults: The session hooks that ran on this call, each with its result.
	HookResults []RouterExecuteResponseHookResultsItem `json:"hook_results,omitzero"`
	// InputRequests: Questions for the user, keyed by an ID the answers must reuse.
	InputRequests map[string]RouterExecuteResponseInputRequestsEntry `json:"input_requests"`
	// InstantCharge: Returned only when the session enables instant.return_instant_charge and a charge is available. Failed individual tool calls omit it..
	InstantCharge *RouterExecuteResponseInstantCharge `json:"instant_charge,omitzero"`
	// LogID: Unique identifier for the execution log.
	LogID string `json:"log_id"`
	// Message: A message for the agent.
	Message string `json:"message"`
	// Reason: Reason stores the "reason" field value.
	Reason *RouterExecuteResponseReason `json:"reason"`
	// RequestState: Send this back unchanged in `request_state` with the answers.
	RequestState string `json:"request_state,omitzero"`
	// ResultType: The tool ran and succeeded.
	ResultType string `json:"result_type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterExecuteResponse holds structured response data returned by the Composio API (data, error, hook_results, input_requests, and more).

**Campos:**

- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data: The data returned by the tool execution.
- `Error` (`string`) — tag ``json:"error"``: Error: Error message if the execution failed, null otherwise.
- `HookResults` (`[]RouterExecuteResponseHookResultsItem`) — tag ``json:"hook_results,omitzero"``: HookResults: The session hooks that ran on this call, each with its result.
- `InputRequests` (`map[string]RouterExecuteResponseInputRequestsEntry`) — tag ``json:"input_requests"``: InputRequests: Questions for the user, keyed by an ID the answers must reuse.
- `InstantCharge` (`*RouterExecuteResponseInstantCharge`) — tag ``json:"instant_charge,omitzero"``: InstantCharge: Returned only when the session enables instant.return_instant_charge and a charge is available. Failed individual tool calls omit it..
- `LogID` (`string`) — tag ``json:"log_id"``: LogID: Unique identifier for the execution log.
- `Message` (`string`) — tag ``json:"message"``: Message: A message for the agent.
- `Reason` (`*RouterExecuteResponseReason`) — tag ``json:"reason"``: Reason: Reason stores the "reason" field value.
- `RequestState` (`string`) — tag ``json:"request_state,omitzero"``: RequestState: Send this back unchanged in `request_state` with the answers.
- `ResultType` (`string`) — tag ``json:"result_type"``: ResultType: The tool ran and succeeded.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterExecuteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterExecuteResponse, merging preserved Extra fields.

```go
func (v *RouterExecuteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterExecuteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterExecuteResponseHookResultsItem` (struct)

```go
type RouterExecuteResponseHookResultsItem struct {
	// Detail: The reason the hook is unavailable, for example `The webhook endpoint timed out`.
	Detail string `json:"detail,omitzero"`
	// ID: The hook id.
	ID string `json:"id"`
	// Outcome: What the hook decided.
	Outcome string `json:"outcome"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
}
```

RouterExecuteResponseHookResultsItem holds structured response data returned by the Composio API (detail, id, outcome, status).

**Campos:**

- `Detail` (`string`) — tag ``json:"detail,omitzero"``: Detail: The reason the hook is unavailable, for example `The webhook endpoint timed out`.
- `ID` (`string`) — tag ``json:"id"``: ID: The hook id.
- `Outcome` (`string`) — tag ``json:"outcome"``: Outcome: What the hook decided.
- `Status` (`string`) — tag ``json:"status"``: Status: Status stores the "status" field value.

#### `type RouterExecuteResponseInputRequestsEntry` (struct)

```go
type RouterExecuteResponseInputRequestsEntry struct {
	// Message: Text to show the user.
	Message string `json:"message"`
	// Mode: Always `form`: collect the answer with a form built from `requested_schema`.
	Mode string `json:"mode"`
	// RequestedSchema: JSON Schema for the answer.
	RequestedSchema json.RawMessage `json:"requested_schema"`
	// Type: Always `elicitation`.
	Type string `json:"type"`
}
```

RouterExecuteResponseInputRequestsEntry holds structured response data returned by the Composio API (message, mode, requested_schema, type).

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message: Text to show the user.
- `Mode` (`string`) — tag ``json:"mode"``: Mode: Always `form`: collect the answer with a form built from `requested_schema`.
- `RequestedSchema` (`json.RawMessage`) — tag ``json:"requested_schema"``: RequestedSchema: JSON Schema for the answer.
- `Type` (`string`) — tag ``json:"type"``: Type: Always `elicitation`.

#### `type RouterExecuteResponseInstantCharge` (struct)

```go
type RouterExecuteResponseInstantCharge struct {
	// Amount: Instant charge in USD as an exact non-negative decimal string, with up to 12 fractional digits.
	Amount string `json:"amount"`
	// ChargedBy: Entity charging for instant usage.
	ChargedBy string `json:"charged_by"`
	// Currency: Currency of the instant charge.
	Currency string `json:"currency"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterExecuteResponseInstantCharge holds structured response data returned by the Composio API (amount, charged_by, currency).

**Campos:**

- `Amount` (`string`) — tag ``json:"amount"``: Amount: Instant charge in USD as an exact non-negative decimal string, with up to 12 fractional digits.
- `ChargedBy` (`string`) — tag ``json:"charged_by"``: ChargedBy: Entity charging for instant usage.
- `Currency` (`string`) — tag ``json:"currency"``: Currency: Currency of the instant charge.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterExecuteResponseInstantCharge) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterExecuteResponseInstantCharge, merging preserved Extra fields.

```go
func (v *RouterExecuteResponseInstantCharge) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterExecuteResponseInstantCharge, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterExecuteResponseReason` (struct)

```go
type RouterExecuteResponseReason struct {
	// HookID: HookID stores the "hook_id" field value.
	HookID string `json:"hook_id"`
	// Type: A before_execute hook stopped the call.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterExecuteResponseReason holds structured response data returned by the Composio API (hook_id, type).

**Campos:**

- `HookID` (`string`) — tag ``json:"hook_id"``: HookID: HookID stores the "hook_id" field value.
- `Type` (`string`) — tag ``json:"type"``: Type: A before_execute hook stopped the call.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterExecuteResponseReason) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterExecuteResponseReason, merging preserved Extra fields.

```go
func (v *RouterExecuteResponseReason) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterExecuteResponseReason, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterHistoryItem` (struct)

```go
type RouterHistoryItem struct {
	// Config: The session configuration at this version.
	Config *RouterSessionConfig `json:"config"`
	// CreatedAt: ISO timestamp.
	CreatedAt string `json:"created_at"`
	// IsCurrent: True only for the live (current) session config, present on the first page.
	IsCurrent bool `json:"is_current"`
	// Version: The config version this entry represents.
	Version int64 `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterHistoryItem holds structured response data returned by the Composio API (config, created_at, is_current, version).

**Campos:**

- `Config` (`*RouterSessionConfig`) — tag ``json:"config"``: Config: The session configuration at this version.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: ISO timestamp.
- `IsCurrent` (`bool`) — tag ``json:"is_current"``: IsCurrent: True only for the live (current) session config, present on the first page.
- `Version` (`int64`) — tag ``json:"version"``: Version: The config version this entry represents.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterHistoryItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterHistoryItem, merging preserved Extra fields.

```go
func (v *RouterHistoryItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterHistoryItem, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterHistoryOptions` (struct)

```go
type RouterHistoryOptions struct {
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

RouterHistoryOptions holds URL query filters for [ToolRouterService.ConfigHistory].

**Campos:**

- `Limit` (`int`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type RouterLinkRequest` (struct)

```go
type RouterLinkRequest struct {
	// Alias: A human-readable alias for this connected account.
	Alias string `json:"alias,omitzero"`
	// CallbackURL: URL where users will be redirected after completing auth.
	CallbackURL string `json:"callback_url,omitzero"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountCreateRequestExperimental `json:"experimental,omitzero"`
	// Toolkit: The unique slug identifier of the toolkit to connect.
	Toolkit string `json:"toolkit"`
}
```

RouterLinkRequest carries JSON request parameters sent to the Composio API (alias, callback_url, experimental, toolkit).

**Campos:**

- `Alias` (`string`) — tag ``json:"alias,omitzero"``: Alias: A human-readable alias for this connected account.
- `CallbackURL` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURL: URL where users will be redirected after completing auth.
- `Experimental` (`*ConnectedAccountCreateRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.
- `Toolkit` (`string`) — tag ``json:"toolkit"``: Toolkit: The unique slug identifier of the toolkit to connect.

#### `type RouterLinkResponse` (struct)

```go
type RouterLinkResponse struct {
	// ConnectedAccountID: The unique identifier for the connected account.
	ConnectedAccountID string `json:"connected_account_id"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// LinkToken: Token used to complete the authentication flow.
	LinkToken Secret `json:"link_token"`
	// RedirectURL: The URL where users should be redirected to complete OAuth.
	RedirectURL string `json:"redirect_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterLinkResponse holds structured response data returned by the Composio API (connected_account_id, experimental, link_token, redirect_url).

**Campos:**

- `ConnectedAccountID` (`string`) — tag ``json:"connected_account_id"``: ConnectedAccountID: The unique identifier for the connected account.
- `Experimental` (`*ConnectedAccountSummaryExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental features - not stable, may be modified or removed in future versions.
- `LinkToken` (`Secret`) — tag ``json:"link_token"``: LinkToken: Token used to complete the authentication flow.
- `RedirectURL` (`string`) — tag ``json:"redirect_url"``: RedirectURL: The URL where users should be redirected to complete OAuth.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterLinkResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterLinkResponse, merging preserved Extra fields.

```go
func (v *RouterLinkResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterLinkResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterProxyRequest` (struct)

```go
type RouterProxyRequest struct {
	// BinaryBody: Binary body to send.
	BinaryBody *RouterProxyRequestBinaryBody `json:"binary_body,omitzero"`
	// Body: The request body (for POST, PUT, and PATCH requests).
	Body json.RawMessage `json:"body,omitzero"`
	// CustomConnectionData: CustomConnectionData stores the "custom_connection_data" field value.
	CustomConnectionData *RouterProxyRequestCustomConnectionData `json:"custom_connection_data,omitzero"`
	// Endpoint: The API endpoint to call (absolute URL or path relative to base URL of the connected account).
	Endpoint string `json:"endpoint"`
	// Method: The HTTP method to use for the request.
	Method string `json:"method"`
	// Parameters: Additional HTTP headers or query parameters to include in the request.
	Parameters []RouterProxyRequestParametersItem `json:"parameters,omitzero"`
	// ToolkitSlug: The slug of the toolkit to use for the request.
	ToolkitSlug string `json:"toolkit_slug"`
}
```

RouterProxyRequest carries JSON request parameters sent to the Composio API (binary_body, body, custom_connection_data, endpoint, and more).

**Campos:**

- `BinaryBody` (`*RouterProxyRequestBinaryBody`) — tag ``json:"binary_body,omitzero"``: BinaryBody: Binary body to send.
- `Body` (`json.RawMessage`) — tag ``json:"body,omitzero"``: Body: The request body (for POST, PUT, and PATCH requests).
- `CustomConnectionData` (`*RouterProxyRequestCustomConnectionData`) — tag ``json:"custom_connection_data,omitzero"``: CustomConnectionData: CustomConnectionData stores the "custom_connection_data" field value.
- `Endpoint` (`string`) — tag ``json:"endpoint"``: Endpoint: The API endpoint to call (absolute URL or path relative to base URL of the connected account).
- `Method` (`string`) — tag ``json:"method"``: Method: The HTTP method to use for the request.
- `Parameters` (`[]RouterProxyRequestParametersItem`) — tag ``json:"parameters,omitzero"``: Parameters: Additional HTTP headers or query parameters to include in the request.
- `ToolkitSlug` (`string`) — tag ``json:"toolkit_slug"``: ToolkitSlug: The slug of the toolkit to use for the request.

#### `type RouterProxyRequestBinaryBody` (struct)

```go
type RouterProxyRequestBinaryBody struct {
	// Base64: Base64-encoded binary data.
	Base64 string `json:"base64"`
	// ContentType: Content-Type header to use for the request.
	ContentType string `json:"content_type,omitzero"`
	// URL: URL to fetch binary content from.
	URL string `json:"url"`
}
```

RouterProxyRequestBinaryBody carries JSON request parameters sent to the Composio API (base64, content_type, url).

**Campos:**

- `Base64` (`string`) — tag ``json:"base64"``: Base64: Base64-encoded binary data.
- `ContentType` (`string`) — tag ``json:"content_type,omitzero"``: ContentType: Content-Type header to use for the request.
- `URL` (`string`) — tag ``json:"url"``: URL: URL to fetch binary content from.

#### `type RouterProxyRequestCustomConnectionData` (struct)

```go
type RouterProxyRequestCustomConnectionData struct {
	// AuthScheme: AuthScheme stores the "authScheme" field value.
	AuthScheme string `json:"authScheme"`
	// ToolkitSlug: ToolkitSlug stores the "toolkitSlug" field value.
	ToolkitSlug string `json:"toolkitSlug"`
	// Val: Val stores the "val" field value.
	Val *RouterProxyRequestCustomConnectionDataVal `json:"val"`
}
```

RouterProxyRequestCustomConnectionData carries JSON request parameters sent to the Composio API (authScheme, toolkitSlug, val).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"authScheme"``: AuthScheme: AuthScheme stores the "authScheme" field value.
- `ToolkitSlug` (`string`) — tag ``json:"toolkitSlug"``: ToolkitSlug: ToolkitSlug stores the "toolkitSlug" field value.
- `Val` (`*RouterProxyRequestCustomConnectionDataVal`) — tag ``json:"val"``: Val: Val stores the "val" field value.

#### `type RouterProxyRequestCustomConnectionDataVal` (struct)

```go
type RouterProxyRequestCustomConnectionDataVal struct {
	// Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
	Companydomain string `json:"COMPANYDOMAIN,omitzero"`
	// AccessToken: AccessToken stores the "access_token" field value.
	AccessToken Secret `json:"access_token"`
	// AccountID: AccountID stores the "account_id" field value.
	AccountID string `json:"account_id,omitzero"`
	// AccountURL: AccountURL stores the "account_url" field value.
	AccountURL string `json:"account_url,omitzero"`
	// APIKey: APIKey stores the "api_key" field value.
	APIKey Secret `json:"api_key,omitzero"`
	// APIURL: APIURL stores the "api_url" field value.
	APIURL string `json:"api_url,omitzero"`
	// ApplicationID: ApplicationID stores the "application_id" field value.
	ApplicationID string `json:"application_id,omitzero"`
	// AuthedUser: for slack user scopes.
	AuthedUser *ConnectLinkRequestConnectionDataAuthedUser `json:"authed_user,omitzero"`
	// BaseURL: BaseURL stores the "base_url" field value.
	BaseURL string `json:"base_url,omitzero"`
	// BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
	BasicEncoded string `json:"basic_encoded,omitzero"`
	// BearerToken: BearerToken stores the "bearer_token" field value.
	BearerToken Secret `json:"bearer_token,omitzero"`
	// BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
	BorneoDashboardURL string `json:"borneo_dashboard_url,omitzero"`
	// CallbackURL: CallbackURL stores the "callback_url" field value.
	CallbackURL string `json:"callback_url,omitzero"`
	// ClientID: Dynamically registered client ID.
	ClientID string `json:"client_id,omitzero"`
	// ClientIDIssuedAt: ClientIDIssuedAt stores the "client_id_issued_at" field value.
	ClientIDIssuedAt *float64 `json:"client_id_issued_at,omitzero"`
	// ClientSecret: Dynamically registered client secret.
	ClientSecret Secret `json:"client_secret,omitzero"`
	// ClientSecretExpiresAt: ClientSecretExpiresAt stores the "client_secret_expires_at" field value.
	ClientSecretExpiresAt *float64 `json:"client_secret_expires_at,omitzero"`
	// ConsumerKey: ConsumerKey stores the "consumer_key" field value.
	ConsumerKey string `json:"consumer_key,omitzero"`
	// CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
	CredentialsJSON string `json:"credentials_json,omitzero"`
	// Dc: Dc stores the "dc" field value.
	Dc string `json:"dc,omitzero"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName,omitzero"`
	// Domain: Domain stores the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// ExpiresAt: ExpiresAt stores the "expires_at" field value.
	ExpiresAt string `json:"expires_at,omitzero"`
	// ExpiresIn: ExpiresIn stores the "expires_in" field value.
	ExpiresIn json.RawMessage `json:"expires_in,omitzero"`
	// Extension: Extension stores the "extension" field value.
	Extension string `json:"extension,omitzero"`
	// ExtraTokenData: ExtraTokenData stores the "extra_token_data" field value.
	ExtraTokenData json.RawMessage `json:"extra_token_data,omitzero"`
	// FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
	FormAPIBaseURL string `json:"form_api_base_url,omitzero"`
	// GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
	GenericAPIKey Secret `json:"generic_api_key,omitzero"`
	// IDToken: IDToken stores the "id_token" field value.
	IDToken Secret `json:"id_token,omitzero"`
	// InstallationID: InstallationID stores the "installation_id" field value.
	InstallationID string `json:"installation_id,omitzero"`
	// InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
	InstanceEndpoint string `json:"instanceEndpoint,omitzero"`
	// InstanceName: InstanceName stores the "instanceName" field value.
	InstanceName string `json:"instanceName,omitzero"`
	// LongRedirectURL: Whether to return the redirect url without shortening.
	LongRedirectURL *bool `json:"long_redirect_url,omitzero"`
	// OAuthToken: OAuthToken stores the "oauth_token" field value.
	OAuthToken Secret `json:"oauth_token,omitzero"`
	// OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
	OAuthTokenSecret Secret `json:"oauth_token_secret,omitzero"`
	// OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
	OAuthVerifier string `json:"oauth_verifier,omitzero"`
	// Password: Password stores the "password" field value.
	Password Secret `json:"password,omitzero"`
	// PrivateKey: PrivateKey stores the "private_key" field value.
	PrivateKey Secret `json:"private_key,omitzero"`
	// ProxyPassword: ProxyPassword stores the "proxy_password" field value.
	ProxyPassword Secret `json:"proxy_password,omitzero"`
	// ProxyUsername: ProxyUsername stores the "proxy_username" field value.
	ProxyUsername string `json:"proxy_username,omitzero"`
	// RedirectURL: RedirectURL stores the "redirectUrl" field value.
	RedirectURL string `json:"redirectUrl,omitzero"`
	// RefreshToken: RefreshToken stores the "refresh_token" field value.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// Region: Region stores the "region" field value.
	Region string `json:"region,omitzero"`
	// Scope: Scope stores the "scope" field value.
	Scope json.RawMessage `json:"scope,omitzero"`
	// ServerLocation: ServerLocation stores the "server_location" field value.
	ServerLocation string `json:"server_location,omitzero"`
	// Shop: Shop stores the "shop" field value.
	Shop string `json:"shop,omitzero"`
	// SiteName: SiteName stores the "site_name" field value.
	SiteName string `json:"site_name,omitzero"`
	// StatePrefix: The oauth2 state prefix for the connection.
	StatePrefix string `json:"state_prefix,omitzero"`
	// Subdomain: Subdomain stores the "subdomain" field value.
	Subdomain string `json:"subdomain,omitzero"`
	// Token: Token stores the "token" field value.
	Token Secret `json:"token,omitzero"`
	// TokenType: TokenType stores the "token_type" field value.
	TokenType string `json:"token_type,omitzero"`
	// Username: Username stores the "username" field value.
	Username string `json:"username,omitzero"`
	// Version: Version stores the "version" field value.
	Version string `json:"version,omitzero"`
	// WebhookSignature: WebhookSignature stores the "webhook_signature" field value.
	WebhookSignature string `json:"webhook_signature,omitzero"`
	// YourDomain: YourDomain stores the "your-domain" field value.
	YourDomain string `json:"your-domain,omitzero"`
	// YourServer: YourServer stores the "your_server" field value.
	YourServer string `json:"your_server,omitzero"`
}
```

RouterProxyRequestCustomConnectionDataVal carries JSON request parameters sent to the Composio API (COMPANYDOMAIN, access_token, account_id, account_url, and more).

**Campos:**

- `Companydomain` (`string`) — tag ``json:"COMPANYDOMAIN,omitzero"``: Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
- `AccessToken` (`Secret`) — tag ``json:"access_token"``: AccessToken: AccessToken stores the "access_token" field value.
- `AccountID` (`string`) — tag ``json:"account_id,omitzero"``: AccountID: AccountID stores the "account_id" field value.
- `AccountURL` (`string`) — tag ``json:"account_url,omitzero"``: AccountURL: AccountURL stores the "account_url" field value.
- `APIKey` (`Secret`) — tag ``json:"api_key,omitzero"``: APIKey: APIKey stores the "api_key" field value.
- `APIURL` (`string`) — tag ``json:"api_url,omitzero"``: APIURL: APIURL stores the "api_url" field value.
- `ApplicationID` (`string`) — tag ``json:"application_id,omitzero"``: ApplicationID: ApplicationID stores the "application_id" field value.
- `AuthedUser` (`*ConnectLinkRequestConnectionDataAuthedUser`) — tag ``json:"authed_user,omitzero"``: AuthedUser: for slack user scopes.
- `BaseURL` (`string`) — tag ``json:"base_url,omitzero"``: BaseURL: BaseURL stores the "base_url" field value.
- `BasicEncoded` (`string`) — tag ``json:"basic_encoded,omitzero"``: BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
- `BearerToken` (`Secret`) — tag ``json:"bearer_token,omitzero"``: BearerToken: BearerToken stores the "bearer_token" field value.
- `BorneoDashboardURL` (`string`) — tag ``json:"borneo_dashboard_url,omitzero"``: BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
- `CallbackURL` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURL: CallbackURL stores the "callback_url" field value.
- `ClientID` (`string`) — tag ``json:"client_id,omitzero"``: ClientID: Dynamically registered client ID.
- `ClientIDIssuedAt` (`*float64`) — tag ``json:"client_id_issued_at,omitzero"``: ClientIDIssuedAt: ClientIDIssuedAt stores the "client_id_issued_at" field value.
- `ClientSecret` (`Secret`) — tag ``json:"client_secret,omitzero"``: ClientSecret: Dynamically registered client secret.
- `ClientSecretExpiresAt` (`*float64`) — tag ``json:"client_secret_expires_at,omitzero"``: ClientSecretExpiresAt: ClientSecretExpiresAt stores the "client_secret_expires_at" field value.
- `ConsumerKey` (`string`) — tag ``json:"consumer_key,omitzero"``: ConsumerKey: ConsumerKey stores the "consumer_key" field value.
- `CredentialsJSON` (`string`) — tag ``json:"credentials_json,omitzero"``: CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
- `Dc` (`string`) — tag ``json:"dc,omitzero"``: Dc: Dc stores the "dc" field value.
- `DisplayName` (`string`) — tag ``json:"displayName,omitzero"``: DisplayName: DisplayName stores the "displayName" field value.
- `Domain` (`string`) — tag ``json:"domain,omitzero"``: Domain: Domain stores the "domain" field value.
- `ExpiresAt` (`string`) — tag ``json:"expires_at,omitzero"``: ExpiresAt: ExpiresAt stores the "expires_at" field value.
- `ExpiresIn` (`json.RawMessage`) — tag ``json:"expires_in,omitzero"``: ExpiresIn: ExpiresIn stores the "expires_in" field value.
- `Extension` (`string`) — tag ``json:"extension,omitzero"``: Extension: Extension stores the "extension" field value.
- `ExtraTokenData` (`json.RawMessage`) — tag ``json:"extra_token_data,omitzero"``: ExtraTokenData: ExtraTokenData stores the "extra_token_data" field value.
- `FormAPIBaseURL` (`string`) — tag ``json:"form_api_base_url,omitzero"``: FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
- `GenericAPIKey` (`Secret`) — tag ``json:"generic_api_key,omitzero"``: GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
- `IDToken` (`Secret`) — tag ``json:"id_token,omitzero"``: IDToken: IDToken stores the "id_token" field value.
- `InstallationID` (`string`) — tag ``json:"installation_id,omitzero"``: InstallationID: InstallationID stores the "installation_id" field value.
- `InstanceEndpoint` (`string`) — tag ``json:"instanceEndpoint,omitzero"``: InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
- `InstanceName` (`string`) — tag ``json:"instanceName,omitzero"``: InstanceName: InstanceName stores the "instanceName" field value.
- `LongRedirectURL` (`*bool`) — tag ``json:"long_redirect_url,omitzero"``: LongRedirectURL: Whether to return the redirect url without shortening.
- `OAuthToken` (`Secret`) — tag ``json:"oauth_token,omitzero"``: OAuthToken: OAuthToken stores the "oauth_token" field value.
- `OAuthTokenSecret` (`Secret`) — tag ``json:"oauth_token_secret,omitzero"``: OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
- `OAuthVerifier` (`string`) — tag ``json:"oauth_verifier,omitzero"``: OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
- `Password` (`Secret`) — tag ``json:"password,omitzero"``: Password: Password stores the "password" field value.
- `PrivateKey` (`Secret`) — tag ``json:"private_key,omitzero"``: PrivateKey: PrivateKey stores the "private_key" field value.
- `ProxyPassword` (`Secret`) — tag ``json:"proxy_password,omitzero"``: ProxyPassword: ProxyPassword stores the "proxy_password" field value.
- `ProxyUsername` (`string`) — tag ``json:"proxy_username,omitzero"``: ProxyUsername: ProxyUsername stores the "proxy_username" field value.
- `RedirectURL` (`string`) — tag ``json:"redirectUrl,omitzero"``: RedirectURL: RedirectURL stores the "redirectUrl" field value.
- `RefreshToken` (`Secret`) — tag ``json:"refresh_token,omitzero"``: RefreshToken: RefreshToken stores the "refresh_token" field value.
- `Region` (`string`) — tag ``json:"region,omitzero"``: Region: Region stores the "region" field value.
- `Scope` (`json.RawMessage`) — tag ``json:"scope,omitzero"``: Scope: Scope stores the "scope" field value.
- `ServerLocation` (`string`) — tag ``json:"server_location,omitzero"``: ServerLocation: ServerLocation stores the "server_location" field value.
- `Shop` (`string`) — tag ``json:"shop,omitzero"``: Shop: Shop stores the "shop" field value.
- `SiteName` (`string`) — tag ``json:"site_name,omitzero"``: SiteName: SiteName stores the "site_name" field value.
- `StatePrefix` (`string`) — tag ``json:"state_prefix,omitzero"``: StatePrefix: The oauth2 state prefix for the connection.
- `Subdomain` (`string`) — tag ``json:"subdomain,omitzero"``: Subdomain: Subdomain stores the "subdomain" field value.
- `Token` (`Secret`) — tag ``json:"token,omitzero"``: Token: Token stores the "token" field value.
- `TokenType` (`string`) — tag ``json:"token_type,omitzero"``: TokenType: TokenType stores the "token_type" field value.
- `Username` (`string`) — tag ``json:"username,omitzero"``: Username: Username stores the "username" field value.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Version stores the "version" field value.
- `WebhookSignature` (`string`) — tag ``json:"webhook_signature,omitzero"``: WebhookSignature: WebhookSignature stores the "webhook_signature" field value.
- `YourDomain` (`string`) — tag ``json:"your-domain,omitzero"``: YourDomain: YourDomain stores the "your-domain" field value.
- `YourServer` (`string`) — tag ``json:"your_server,omitzero"``: YourServer: YourServer stores the "your_server" field value.

#### `type RouterProxyRequestParametersItem` (struct)

```go
type RouterProxyRequestParametersItem struct {
	// Name: Parameter name.
	Name string `json:"name"`
	// Type: Parameter type (header or query).
	Type string `json:"type"`
	// Value: Parameter value.
	Value string `json:"value"`
}
```

RouterProxyRequestParametersItem carries JSON request parameters sent to the Composio API (name, type, value).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Parameter name.
- `Type` (`string`) — tag ``json:"type"``: Type: Parameter type (header or query).
- `Value` (`string`) — tag ``json:"value"``: Value: Parameter value.

#### `type RouterProxyResponse` (struct)

```go
type RouterProxyResponse struct {
	// BinaryData: Binary body response data.
	BinaryData *RouterProxyResponseBinaryData `json:"binary_data,omitzero"`
	// Data: The response data returned from the proxied API.
	Data json.RawMessage `json:"data,omitzero"`
	// Headers: The HTTP headers returned from the proxied API.
	Headers json.RawMessage `json:"headers,omitzero"`
	// HookResults: The session hooks that ran on this request, each with its result.
	HookResults []RouterExecuteResponseHookResultsItem `json:"hook_results,omitzero"`
	// InputRequests: Questions for the user, keyed by an ID the answers must reuse.
	InputRequests map[string]RouterExecuteResponseInputRequestsEntry `json:"input_requests"`
	// Message: A message for the agent.
	Message string `json:"message"`
	// Reason: Reason stores the "reason" field value.
	Reason *RouterExecuteResponseReason `json:"reason"`
	// RequestState: Send this back unchanged in `request_state` with the answers.
	RequestState string `json:"request_state,omitzero"`
	// ResultType: The request was sent and the proxied API responded.
	ResultType string `json:"result_type"`
	// Status: The HTTP status code returned from the proxied API.
	Status float64 `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterProxyResponse holds structured response data returned by the Composio API (binary_data, data, headers, hook_results, and more).

**Campos:**

- `BinaryData` (`*RouterProxyResponseBinaryData`) — tag ``json:"binary_data,omitzero"``: BinaryData: Binary body response data.
- `Data` (`json.RawMessage`) — tag ``json:"data,omitzero"``: Data: The response data returned from the proxied API.
- `Headers` (`json.RawMessage`) — tag ``json:"headers,omitzero"``: Headers: The HTTP headers returned from the proxied API.
- `HookResults` (`[]RouterExecuteResponseHookResultsItem`) — tag ``json:"hook_results,omitzero"``: HookResults: The session hooks that ran on this request, each with its result.
- `InputRequests` (`map[string]RouterExecuteResponseInputRequestsEntry`) — tag ``json:"input_requests"``: InputRequests: Questions for the user, keyed by an ID the answers must reuse.
- `Message` (`string`) — tag ``json:"message"``: Message: A message for the agent.
- `Reason` (`*RouterExecuteResponseReason`) — tag ``json:"reason"``: Reason: Reason stores the "reason" field value.
- `RequestState` (`string`) — tag ``json:"request_state,omitzero"``: RequestState: Send this back unchanged in `request_state` with the answers.
- `ResultType` (`string`) — tag ``json:"result_type"``: ResultType: The request was sent and the proxied API responded.
- `Status` (`float64`) — tag ``json:"status"``: Status: The HTTP status code returned from the proxied API.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterProxyResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterProxyResponse, merging preserved Extra fields.

```go
func (v *RouterProxyResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterProxyResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterProxyResponseBinaryData` (struct)

```go
type RouterProxyResponseBinaryData struct {
	// ContentType: Content-Type of the binary data.
	ContentType string `json:"content_type"`
	// ExpiresAt: ISO 8601 timestamp when the URL expires.
	ExpiresAt string `json:"expires_at,omitzero"`
	// Size: File size in bytes.
	Size float64 `json:"size"`
	// URL: URL to download binary content.
	URL string `json:"url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterProxyResponseBinaryData holds structured response data returned by the Composio API (content_type, expires_at, size, url).

**Campos:**

- `ContentType` (`string`) — tag ``json:"content_type"``: ContentType: Content-Type of the binary data.
- `ExpiresAt` (`string`) — tag ``json:"expires_at,omitzero"``: ExpiresAt: ISO 8601 timestamp when the URL expires.
- `Size` (`float64`) — tag ``json:"size"``: Size: File size in bytes.
- `URL` (`string`) — tag ``json:"url"``: URL: URL to download binary content.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterProxyResponseBinaryData) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterProxyResponseBinaryData, merging preserved Extra fields.

```go
func (v *RouterProxyResponseBinaryData) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterProxyResponseBinaryData, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSearchRequest` (struct)

```go
type RouterSearchRequest struct {
	// Experimental: Inline custom tools and toolkits for this request.
	Experimental *RouterAttachRequestExperimental `json:"experimental,omitzero"`
	// Model: Optional model hint for search/planning behavior (e.g., "gpt-4o").
	Model string `json:"model,omitzero"`
	// Queries: List of search queries to execute in parallel.
	Queries []RouterSearchRequestQueriesItem `json:"queries"`
	// SearchStrategy: Search path to use.
	SearchStrategy string `json:"search_strategy,omitzero"`
}
```

RouterSearchRequest carries JSON request parameters sent to the Composio API (experimental, model, queries, search_strategy).

**Campos:**

- `Experimental` (`*RouterAttachRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Inline custom tools and toolkits for this request.
- `Model` (`string`) — tag ``json:"model,omitzero"``: Model: Optional model hint for search/planning behavior (e.g., "gpt-4o").
- `Queries` (`[]RouterSearchRequestQueriesItem`) — tag ``json:"queries"``: Queries: List of search queries to execute in parallel.
- `SearchStrategy` (`string`) — tag ``json:"search_strategy,omitzero"``: SearchStrategy: Search path to use.

**Métodos:**

```go
func (v RouterSearchRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSearchRequest ensuring required Queries never
serializes as JSON null without mutating the caller's value.

#### `type RouterSearchRequestQueriesItem` (struct)

```go
type RouterSearchRequestQueriesItem struct {
	// KnownFields: Known field hints as key:value pairs (e.g., "channel_name:general, user_email:john@example.com"). Max 500 characters.
	KnownFields string `json:"known_fields,omitzero"`
	// UseCase: The task or use case to search tools for.
	UseCase string `json:"use_case"`
}
```

RouterSearchRequestQueriesItem carries JSON request parameters sent to the Composio API (known_fields, use_case).

**Campos:**

- `KnownFields` (`string`) — tag ``json:"known_fields,omitzero"``: KnownFields: Known field hints as key:value pairs (e.g., "channel_name:general, user_email:john@example.com"). Max 500 characters.
- `UseCase` (`string`) — tag ``json:"use_case"``: UseCase: The task or use case to search tools for.

#### `type RouterSearchResponse` (struct)

```go
type RouterSearchResponse struct {
	// Error: Error message if any searches failed, null if all succeeded.
	Error string `json:"error"`
	// NextStepsGuidance: Combined workflow guidance covering connections, planner, and memory usage.
	NextStepsGuidance []string `json:"next_steps_guidance"`
	// Results: Per-query search results with tools, reasoning, and memory.
	Results []RouterSearchResponseResultsItem `json:"results"`
	// Session: Session info for correlating meta tool calls.
	Session *RouterSearchResponseSession `json:"session"`
	// Success: Whether all searches completed successfully.
	Success bool `json:"success"`
	// TimeInfo: Time information for the query.
	TimeInfo *RouterSearchResponseTimeInfo `json:"time_info"`
	// ToolSchemas: Deduplicated tool definitions keyed by tool_slug for O(1) lookup.
	ToolSchemas map[string]RouterSearchResponseToolSchemasEntry `json:"tool_schemas"`
	// ToolkitConnectionStatuses: Connection status for all toolkits mentioned across all queries, with descriptions merged in.
	ToolkitConnectionStatuses []RouterSearchResponseStatusesItem `json:"toolkit_connection_statuses"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterSearchResponse holds structured response data returned by the Composio API (error, next_steps_guidance, results, session, and more).

**Campos:**

- `Error` (`string`) — tag ``json:"error"``: Error: Error message if any searches failed, null if all succeeded.
- `NextStepsGuidance` (`[]string`) — tag ``json:"next_steps_guidance"``: NextStepsGuidance: Combined workflow guidance covering connections, planner, and memory usage.
- `Results` (`[]RouterSearchResponseResultsItem`) — tag ``json:"results"``: Results: Per-query search results with tools, reasoning, and memory.
- `Session` (`*RouterSearchResponseSession`) — tag ``json:"session"``: Session: Session info for correlating meta tool calls.
- `Success` (`bool`) — tag ``json:"success"``: Success: Whether all searches completed successfully.
- `TimeInfo` (`*RouterSearchResponseTimeInfo`) — tag ``json:"time_info"``: TimeInfo: Time information for the query.
- `ToolSchemas` (`map[string]RouterSearchResponseToolSchemasEntry`) — tag ``json:"tool_schemas"``: ToolSchemas: Deduplicated tool definitions keyed by tool_slug for O(1) lookup.
- `ToolkitConnectionStatuses` (`[]RouterSearchResponseStatusesItem`) — tag ``json:"toolkit_connection_statuses"``: ToolkitConnectionStatuses: Connection status for all toolkits mentioned across all queries, with descriptions merged in.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterSearchResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSearchResponse, merging preserved Extra fields.

```go
func (v *RouterSearchResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterSearchResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSearchResponseAccountsItem` (struct)

```go
type RouterSearchResponseAccountsItem struct {
	// AccountType: Sharing model for this connected account.
	AccountType string `json:"account_type,omitzero"`
	// Alias: User-assigned alias for this account.
	Alias string `json:"alias,omitzero"`
	// CreatedAt: ISO 8601 timestamp of when the account was connected.
	CreatedAt string `json:"created_at"`
	// ID: Unique identifier for this account.
	ID string `json:"id"`
	// IsDefault: Whether this is the default account for the toolkit.
	IsDefault bool `json:"is_default"`
	// Status: Connection status (e.g., "active").
	Status string `json:"status"`
	// UserInfo: Information about the connected user (email, name, etc.).
	UserInfo json.RawMessage `json:"user_info,omitzero"`
}
```

RouterSearchResponseAccountsItem holds structured response data returned by the Composio API (account_type, alias, created_at, id, and more).

**Campos:**

- `AccountType` (`string`) — tag ``json:"account_type,omitzero"``: AccountType: Sharing model for this connected account.
- `Alias` (`string`) — tag ``json:"alias,omitzero"``: Alias: User-assigned alias for this account.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: ISO 8601 timestamp of when the account was connected.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique identifier for this account.
- `IsDefault` (`bool`) — tag ``json:"is_default"``: IsDefault: Whether this is the default account for the toolkit.
- `Status` (`string`) — tag ``json:"status"``: Status: Connection status (e.g., "active").
- `UserInfo` (`json.RawMessage`) — tag ``json:"user_info,omitzero"``: UserInfo: Information about the connected user (email, name, etc.).

#### `type RouterSearchResponseEntrySchemaRef` (struct)

```go
type RouterSearchResponseEntrySchemaRef struct {
	// Args: Arguments to pass to the tool.
	Args *RouterSearchResponseSchemaRefArgs `json:"args"`
	// Message: Instruction message for the LLM.
	Message string `json:"message,omitzero"`
	// Tool: Tool to call.
	Tool string `json:"tool"`
}
```

RouterSearchResponseEntrySchemaRef holds structured response data returned by the Composio API (args, message, tool).

**Campos:**

- `Args` (`*RouterSearchResponseSchemaRefArgs`) — tag ``json:"args"``: Args: Arguments to pass to the tool.
- `Message` (`string`) — tag ``json:"message,omitzero"``: Message: Instruction message for the LLM.
- `Tool` (`string`) — tag ``json:"tool"``: Tool: Tool to call.

#### `type RouterSearchResponseInstantAccount` (struct)

```go
type RouterSearchResponseInstantAccount struct {
	// AllowedToolSlugs: Tools of this toolkit that run on the Composio instant account.
	AllowedToolSlugs []string `json:"allowed_tool_slugs"`
	// Prices: Price of each tool, keyed by tool slug.
	Prices map[string]RouterSearchResponsePricesEntry `json:"prices,omitzero"`
}
```

RouterSearchResponseInstantAccount holds structured response data returned by the Composio API (allowed_tool_slugs, prices).

**Campos:**

- `AllowedToolSlugs` (`[]string`) — tag ``json:"allowed_tool_slugs"``: AllowedToolSlugs: Tools of this toolkit that run on the Composio instant account.
- `Prices` (`map[string]RouterSearchResponsePricesEntry`) — tag ``json:"prices,omitzero"``: Prices: Price of each tool, keyed by tool slug.

#### `type RouterSearchResponsePricesEntry` (struct)

```go
type RouterSearchResponsePricesEntry struct {
	// Description: Human-readable pricing description.
	Description string `json:"description,omitzero"`
	// Discount: Discount on top of provider charges.
	Discount string `json:"discount,omitzero"`
}
```

RouterSearchResponsePricesEntry holds structured response data returned by the Composio API (description, discount).

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Human-readable pricing description.
- `Discount` (`string`) — tag ``json:"discount,omitzero"``: Discount: Discount on top of provider charges.

#### `type RouterSearchResponseResultsItem` (struct)

```go
type RouterSearchResponseResultsItem struct {
	// CachedPlanUsecase: Use case the cached plan was originally built for, if a cached plan is available.
	CachedPlanUsecase string `json:"cached_plan_usecase,omitzero"`
	// Difficulty: Task difficulty assessment (e.g., "easy - Simple single-tool operation with known parameters").
	Difficulty string `json:"difficulty,omitzero"`
	// Error: Error message if the search for this query failed, null otherwise.
	Error string `json:"error,omitzero"`
	// ExecutionGuidance: Guidance message about the search results, particularly when a cached plan is available.
	ExecutionGuidance string `json:"execution_guidance,omitzero"`
	// Index: 1-based index of the query in the request.
	Index float64 `json:"index"`
	// KnownPitfalls: Common pitfalls and considerations (only present when cached plan is available).
	KnownPitfalls []string `json:"known_pitfalls,omitzero"`
	// Memory: Memory data relevant to this query, grouped by app.
	Memory json.RawMessage `json:"memory,omitzero"`
	// PlanID: ID of cached plan if available.
	PlanID string `json:"plan_id,omitzero"`
	// PrimaryToolSlugs: List of main tool slugs matching the search criteria.
	PrimaryToolSlugs []string `json:"primary_tool_slugs"`
	// RecommendedPlanSteps: Workflow steps from cached plan (only present when cached plan is available).
	RecommendedPlanSteps []string `json:"recommended_plan_steps,omitzero"`
	// ReferenceWorkbenchSnippets: Reference Python code snippets for processing tool responses in the workbench (only present when cached plan is available).
	ReferenceWorkbenchSnippets []RouterSearchResponseSnippetsItem `json:"reference_workbench_snippets,omitzero"`
	// RelatedToolSlugs: List of related tool slugs that might be useful.
	RelatedToolSlugs []string `json:"related_tool_slugs"`
	// Toolkits: List of unique toolkit slugs used by tools in this query.
	Toolkits []string `json:"toolkits"`
	// UseCase: The use case that was searched.
	UseCase string `json:"use_case"`
}
```

RouterSearchResponseResultsItem holds structured response data returned by the Composio API (cached_plan_usecase, difficulty, error, execution_guidance, and more).

**Campos:**

- `CachedPlanUsecase` (`string`) — tag ``json:"cached_plan_usecase,omitzero"``: CachedPlanUsecase: Use case the cached plan was originally built for, if a cached plan is available.
- `Difficulty` (`string`) — tag ``json:"difficulty,omitzero"``: Difficulty: Task difficulty assessment (e.g., "easy - Simple single-tool operation with known parameters").
- `Error` (`string`) — tag ``json:"error,omitzero"``: Error: Error message if the search for this query failed, null otherwise.
- `ExecutionGuidance` (`string`) — tag ``json:"execution_guidance,omitzero"``: ExecutionGuidance: Guidance message about the search results, particularly when a cached plan is available.
- `Index` (`float64`) — tag ``json:"index"``: Index: 1-based index of the query in the request.
- `KnownPitfalls` (`[]string`) — tag ``json:"known_pitfalls,omitzero"``: KnownPitfalls: Common pitfalls and considerations (only present when cached plan is available).
- `Memory` (`json.RawMessage`) — tag ``json:"memory,omitzero"``: Memory: Memory data relevant to this query, grouped by app.
- `PlanID` (`string`) — tag ``json:"plan_id,omitzero"``: PlanID: ID of cached plan if available.
- `PrimaryToolSlugs` (`[]string`) — tag ``json:"primary_tool_slugs"``: PrimaryToolSlugs: List of main tool slugs matching the search criteria.
- `RecommendedPlanSteps` (`[]string`) — tag ``json:"recommended_plan_steps,omitzero"``: RecommendedPlanSteps: Workflow steps from cached plan (only present when cached plan is available).
- `ReferenceWorkbenchSnippets` (`[]RouterSearchResponseSnippetsItem`) — tag ``json:"reference_workbench_snippets,omitzero"``: ReferenceWorkbenchSnippets: Reference Python code snippets for processing tool responses in the workbench (only present when cached plan is available).
- `RelatedToolSlugs` (`[]string`) — tag ``json:"related_tool_slugs"``: RelatedToolSlugs: List of related tool slugs that might be useful.
- `Toolkits` (`[]string`) — tag ``json:"toolkits"``: Toolkits: List of unique toolkit slugs used by tools in this query.
- `UseCase` (`string`) — tag ``json:"use_case"``: UseCase: The use case that was searched.

#### `type RouterSearchResponseSchemaRefArgs` (struct)

```go
type RouterSearchResponseSchemaRefArgs struct {
	// ToolSlugs: Tool slugs to fetch schemas for.
	ToolSlugs []string `json:"tool_slugs"`
}
```

RouterSearchResponseSchemaRefArgs holds structured response data returned by the Composio API (tool_slugs).

**Campos:**

- `ToolSlugs` (`[]string`) — tag ``json:"tool_slugs"``: ToolSlugs: Tool slugs to fetch schemas for.

#### `type RouterSearchResponseSession` (struct)

```go
type RouterSearchResponseSession struct {
	// GenerateID: Whether a fresh session id was generated in this call.
	GenerateID bool `json:"generate_id"`
	// ID: Session identifier to be passed to subsequent meta tool calls as session_id.
	ID string `json:"id"`
	// Instructions: LLM-facing guidance on how to reuse this session id.
	Instructions string `json:"instructions"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterSearchResponseSession holds structured response data returned by the Composio API (generate_id, id, instructions).

**Campos:**

- `GenerateID` (`bool`) — tag ``json:"generate_id"``: GenerateID: Whether a fresh session id was generated in this call.
- `ID` (`string`) — tag ``json:"id"``: ID: Session identifier to be passed to subsequent meta tool calls as session_id.
- `Instructions` (`string`) — tag ``json:"instructions"``: Instructions: LLM-facing guidance on how to reuse this session id.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterSearchResponseSession) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSearchResponseSession, merging preserved Extra fields.

```go
func (v *RouterSearchResponseSession) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterSearchResponseSession, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSearchResponseSnippetsItem` (struct)

```go
type RouterSearchResponseSnippetsItem struct {
	// Code: Python code snippet for the workbench.
	Code string `json:"code"`
	// Description: Description of what the code snippet does.
	Description string `json:"description"`
}
```

RouterSearchResponseSnippetsItem holds structured response data returned by the Composio API (code, description).

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code: Python code snippet for the workbench.
- `Description` (`string`) — tag ``json:"description"``: Description: Description of what the code snippet does.

#### `type RouterSearchResponseStatusesItem` (struct)

```go
type RouterSearchResponseStatusesItem struct {
	// AccountSelection: When "required", the agent must specify which account to use.
	AccountSelection string `json:"account_selection,omitzero"`
	// AccountType: Sharing model for the connected account when has_active_connection is true.
	AccountType string `json:"account_type,omitzero"`
	// Accounts: List of connected accounts for this toolkit.
	Accounts []RouterSearchResponseAccountsItem `json:"accounts,omitzero"`
	// ConnectionDetails: Connection details including auth config and connected account IDs.
	ConnectionDetails json.RawMessage `json:"connection_details,omitzero"`
	// CurrentUserInfo: Information about the currently connected user (email, name, etc.).
	CurrentUserInfo json.RawMessage `json:"current_user_info,omitzero"`
	// Description: Description of what the toolkit does and its capabilities.
	Description string `json:"description"`
	// HasActiveConnection: Whether an active connection exists for this toolkit.
	HasActiveConnection bool `json:"has_active_connection"`
	// InstantAccount: Present when the toolkit is connected through the Composio instant account rather than a connected account of the user.
	InstantAccount *RouterSearchResponseInstantAccount `json:"instant_account,omitzero"`
	// StatusMessage: Human-readable message about the connection status and next steps.
	StatusMessage string `json:"status_message"`
	// Toolkit: The toolkit slug identifier (e.g., "gmail", "slack").
	Toolkit string `json:"toolkit"`
}
```

RouterSearchResponseStatusesItem holds structured response data returned by the Composio API (account_selection, account_type, accounts, connection_details, and more).

**Campos:**

- `AccountSelection` (`string`) — tag ``json:"account_selection,omitzero"``: AccountSelection: When "required", the agent must specify which account to use.
- `AccountType` (`string`) — tag ``json:"account_type,omitzero"``: AccountType: Sharing model for the connected account when has_active_connection is true.
- `Accounts` (`[]RouterSearchResponseAccountsItem`) — tag ``json:"accounts,omitzero"``: Accounts: List of connected accounts for this toolkit.
- `ConnectionDetails` (`json.RawMessage`) — tag ``json:"connection_details,omitzero"``: ConnectionDetails: Connection details including auth config and connected account IDs.
- `CurrentUserInfo` (`json.RawMessage`) — tag ``json:"current_user_info,omitzero"``: CurrentUserInfo: Information about the currently connected user (email, name, etc.).
- `Description` (`string`) — tag ``json:"description"``: Description: Description of what the toolkit does and its capabilities.
- `HasActiveConnection` (`bool`) — tag ``json:"has_active_connection"``: HasActiveConnection: Whether an active connection exists for this toolkit.
- `InstantAccount` (`*RouterSearchResponseInstantAccount`) — tag ``json:"instant_account,omitzero"``: InstantAccount: Present when the toolkit is connected through the Composio instant account rather than a connected account of the user.
- `StatusMessage` (`string`) — tag ``json:"status_message"``: StatusMessage: Human-readable message about the connection status and next steps.
- `Toolkit` (`string`) — tag ``json:"toolkit"``: Toolkit: The toolkit slug identifier (e.g., "gmail", "slack").

#### `type RouterSearchResponseTimeInfo` (struct)

```go
type RouterSearchResponseTimeInfo struct {
	// CurrentTimeUTC: Current time in ISO format (UTC).
	CurrentTimeUTC string `json:"current_time_utc"`
	// CurrentTimeUTCEpochSeconds: Current time as Unix epoch timestamp in seconds.
	CurrentTimeUTCEpochSeconds float64 `json:"current_time_utc_epoch_seconds"`
	// Message: Important message about time handling and timezone considerations.
	Message string `json:"message"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterSearchResponseTimeInfo holds structured response data returned by the Composio API (current_time_utc, current_time_utc_epoch_seconds, message).

**Campos:**

- `CurrentTimeUTC` (`string`) — tag ``json:"current_time_utc"``: CurrentTimeUTC: Current time in ISO format (UTC).
- `CurrentTimeUTCEpochSeconds` (`float64`) — tag ``json:"current_time_utc_epoch_seconds"``: CurrentTimeUTCEpochSeconds: Current time as Unix epoch timestamp in seconds.
- `Message` (`string`) — tag ``json:"message"``: Message: Important message about time handling and timezone considerations.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterSearchResponseTimeInfo) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSearchResponseTimeInfo, merging preserved Extra fields.

```go
func (v *RouterSearchResponseTimeInfo) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterSearchResponseTimeInfo, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSearchResponseToolSchemasEntry` (struct)

```go
type RouterSearchResponseToolSchemasEntry struct {
	// Description: Description of the tool.
	Description string `json:"description,omitzero"`
	// HasFullSchema: Whether the full input_schema is included in this response.
	HasFullSchema bool `json:"hasFullSchema,omitzero"`
	// InputSchema: Input schema for the tool (only present when hasFullSchema is true).
	InputSchema json.RawMessage `json:"input_schema,omitzero"`
	// OutputSchema: Output/response schema for the tool.
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// SchemaRef: Reference to fetch full schema when hasFullSchema is false.
	SchemaRef *RouterSearchResponseEntrySchemaRef `json:"schemaRef,omitzero"`
	// ToolSlug: The slug of the tool.
	ToolSlug string `json:"tool_slug"`
	// Toolkit: The slug of the toolkit that provides this tool.
	Toolkit string `json:"toolkit"`
}
```

RouterSearchResponseToolSchemasEntry holds structured response data returned by the Composio API (description, hasFullSchema, input_schema, output_schema, and more).

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Description of the tool.
- `HasFullSchema` (`bool`) — tag ``json:"hasFullSchema,omitzero"``: HasFullSchema: Whether the full input_schema is included in this response.
- `InputSchema` (`json.RawMessage`) — tag ``json:"input_schema,omitzero"``: InputSchema: Input schema for the tool (only present when hasFullSchema is true).
- `OutputSchema` (`json.RawMessage`) — tag ``json:"output_schema,omitzero"``: OutputSchema: Output/response schema for the tool.
- `SchemaRef` (`*RouterSearchResponseEntrySchemaRef`) — tag ``json:"schemaRef,omitzero"``: SchemaRef: Reference to fetch full schema when hasFullSchema is false.
- `ToolSlug` (`string`) — tag ``json:"tool_slug"``: ToolSlug: The slug of the tool.
- `Toolkit` (`string`) — tag ``json:"toolkit"``: Toolkit: The slug of the toolkit that provides this tool.

#### `type RouterSession` (struct)

```go
type RouterSession struct {
	// Config: The configuration used to create this session.
	Config *RouterSessionConfig `json:"config"`
	// ConfigVersion: Monotonic version of the config.
	ConfigVersion int64 `json:"config_version"`
	// Experimental: Experimental v3.1 features - may change without notice.
	Experimental *RouterSessionExperimental `json:"experimental,omitzero"`
	// MCP: MCP stores the "mcp" field value.
	MCP *RouterSessionMCP `json:"mcp"`
	// SessionID: The identifier of the session.
	SessionID string `json:"session_id"`
	// ToolRouterTools: List of available tools in this session.
	ToolRouterTools []string `json:"tool_router_tools"`
	// Warnings: Advisory list — the session exists and is usable, but the listed issues may warrant attention.
	Warnings []RouterSessionWarningsItem `json:"warnings,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterSession holds structured response data returned by the Composio API (config, config_version, experimental, mcp, and more).

**Campos:**

- `Config` (`*RouterSessionConfig`) — tag ``json:"config"``: Config: The configuration used to create this session.
- `ConfigVersion` (`int64`) — tag ``json:"config_version"``: ConfigVersion: Monotonic version of the config.
- `Experimental` (`*RouterSessionExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental v3.1 features - may change without notice.
- `MCP` (`*RouterSessionMCP`) — tag ``json:"mcp"``: MCP: MCP stores the "mcp" field value.
- `SessionID` (`string`) — tag ``json:"session_id"``: SessionID: The identifier of the session.
- `ToolRouterTools` (`[]string`) — tag ``json:"tool_router_tools"``: ToolRouterTools: List of available tools in this session.
- `Warnings` (`[]RouterSessionWarningsItem`) — tag ``json:"warnings,omitzero"``: Warnings: Advisory list — the session exists and is usable, but the listed issues may warrant attention.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterSession) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSession, merging preserved Extra fields.

```go
func (v *RouterSession) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterSession, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSessionConfig` (struct)

```go
type RouterSessionConfig struct {
	// AuthConfigs: Auth config overrides per toolkit.
	AuthConfigs json.RawMessage `json:"auth_configs,omitzero"`
	// ConnectedAccounts: All toolkits use the same format, either pinned ID arrays or account config objects with private or shared selections.
	ConnectedAccounts json.RawMessage `json:"connected_accounts,omitzero"`
	// Execute: Execute helper configuration.
	Execute *RouterSessionConfigExecute `json:"execute"`
	// Hooks: Hooks that run on this session's tool calls.
	Hooks []RouterSessionConfigHooksItem `json:"hooks,omitzero"`
	// Instant: Instant usage settings.
	Instant *InstantConfig `json:"instant"`
	// ManageConnections: Manage connections configuration.
	ManageConnections *RouterSessionManageConnections `json:"manage_connections,omitzero"`
	// MultiAccount: Multi-account configuration for this session.
	MultiAccount *RouterSessionMultiAccount `json:"multi_account,omitzero"`
	// Preload: Preload configuration.
	Preload *RouterSessionConfigPreload `json:"preload"`
	// ProxyExecute: Proxy execute configuration for this session.
	ProxyExecute *RouterSessionProxyExecute `json:"proxy_execute,omitzero"`
	// Search: Search helper configuration.
	Search *RouterSessionProxyExecute `json:"search"`
	// Tags: MCP tool annotation hints for filtering tools with enabled/disabled support, and experimentally the tags whose tools need approval.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkit configuration - either enabled list or disabled list, or toolkits whose tools need approval.
	Toolkits *RouterSessionConfigToolkits `json:"toolkits,omitzero"`
	// Tools: Tool-level configuration per toolkit: tools to enable or disable, or tools that need approval.
	Tools json.RawMessage `json:"tools,omitzero"`
	// UserID: User identifier for this session.
	UserID string `json:"user_id"`
	// Workbench: Workbench configuration.
	Workbench *RouterSessionConfigWorkbench `json:"workbench,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterSessionConfig holds structured response data returned by the Composio API (auth_configs, connected_accounts, execute, hooks, and more).

**Campos:**

- `AuthConfigs` (`json.RawMessage`) — tag ``json:"auth_configs,omitzero"``: AuthConfigs: Auth config overrides per toolkit.
- `ConnectedAccounts` (`json.RawMessage`) — tag ``json:"connected_accounts,omitzero"``: ConnectedAccounts: All toolkits use the same format, either pinned ID arrays or account config objects with private or shared selections.
- `Execute` (`*RouterSessionConfigExecute`) — tag ``json:"execute"``: Execute: Execute helper configuration.
- `Hooks` (`[]RouterSessionConfigHooksItem`) — tag ``json:"hooks,omitzero"``: Hooks: Hooks that run on this session's tool calls.
- `Instant` (`*InstantConfig`) — tag ``json:"instant"``: Instant: Instant usage settings.
- `ManageConnections` (`*RouterSessionManageConnections`) — tag ``json:"manage_connections,omitzero"``: ManageConnections: Manage connections configuration.
- `MultiAccount` (`*RouterSessionMultiAccount`) — tag ``json:"multi_account,omitzero"``: MultiAccount: Multi-account configuration for this session.
- `Preload` (`*RouterSessionConfigPreload`) — tag ``json:"preload"``: Preload: Preload configuration.
- `ProxyExecute` (`*RouterSessionProxyExecute`) — tag ``json:"proxy_execute,omitzero"``: ProxyExecute: Proxy execute configuration for this session.
- `Search` (`*RouterSessionProxyExecute`) — tag ``json:"search"``: Search: Search helper configuration.
- `Tags` (`*TagsFilter`) — tag ``json:"tags,omitzero"``: Tags: MCP tool annotation hints for filtering tools with enabled/disabled support, and experimentally the tags whose tools need approval.
- `Toolkits` (`*RouterSessionConfigToolkits`) — tag ``json:"toolkits,omitzero"``: Toolkits: Toolkit configuration - either enabled list or disabled list, or toolkits whose tools need approval.
- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitzero"``: Tools: Tool-level configuration per toolkit: tools to enable or disable, or tools that need approval.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: User identifier for this session.
- `Workbench` (`*RouterSessionConfigWorkbench`) — tag ``json:"workbench,omitzero"``: Workbench: Workbench configuration.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterSessionConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSessionConfig, merging preserved Extra fields.

```go
func (v *RouterSessionConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterSessionConfig, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSessionConfigExecute` (struct)

```go
type RouterSessionConfigExecute struct {
	// EnableMultiExecute: EnableMultiExecute stores the "enable_multi_execute" field value.
	EnableMultiExecute bool `json:"enable_multi_execute,omitzero"`
}
```

RouterSessionConfigExecute holds structured response data returned by the Composio API (enable_multi_execute).

**Campos:**

- `EnableMultiExecute` (`bool`) — tag ``json:"enable_multi_execute,omitzero"``: EnableMultiExecute: EnableMultiExecute stores the "enable_multi_execute" field value.

#### `type RouterSessionConfigHooksItem` (struct)

```go
type RouterSessionConfigHooksItem struct {
	// AppliesTo: Which tools the hook covers: "all" for all of them, or only the listed toolkits.
	AppliesTo *HookAppliesTo `json:"applies_to"`
	// Handler: Handler stores the "handler" field value.
	Handler *RouterSessionItemHandler `json:"handler"`
	// ID: Unique within the session.
	ID string `json:"id"`
	// Name: A readable name.
	Name string `json:"name,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}
```

RouterSessionConfigHooksItem holds structured response data returned by the Composio API (applies_to, handler, id, name, and more).

**Campos:**

- `AppliesTo` (`*HookAppliesTo`) — tag ``json:"applies_to"``: AppliesTo: Which tools the hook covers: "all" for all of them, or only the listed toolkits.
- `Handler` (`*RouterSessionItemHandler`) — tag ``json:"handler"``: Handler: Handler stores the "handler" field value.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique within the session.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: A readable name.
- `Type` (`string`) — tag ``json:"type"``: Type: Type stores the "type" field value.

#### `type RouterSessionConfigPreload` (struct)

```go
type RouterSessionConfigPreload struct {
	// Tools: Explicit preloaded tool slugs, or "all" when the session dynamically exposes all app tools allowed by its filters.
	Tools json.RawMessage `json:"tools"`
}
```

RouterSessionConfigPreload holds structured response data returned by the Composio API (tools).

**Campos:**

- `Tools` (`json.RawMessage`) — tag ``json:"tools"``: Tools: Explicit preloaded tool slugs, or "all" when the session dynamically exposes all app tools allowed by its filters.

#### `type RouterSessionConfigRef` (struct)

```go
type RouterSessionConfigRef struct {
	// ID: ID stores the "id" field value.
	ID string `json:"id"`
}
```

RouterSessionConfigRef holds structured response data returned by the Composio API (id).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: ID stores the "id" field value.

#### `type RouterSessionConfigToolkits` (struct)

```go
type RouterSessionConfigToolkits struct {
	// Disabled: Disabled stores the "disabled" field value.
	Disabled []string `json:"disabled"`
	// Enabled: Enabled stores the "enabled" field value.
	Enabled []string `json:"enabled"`
	// RequireApproval: Tool calls matched here pause until the user approves them.
	RequireApproval []string `json:"require_approval"`
}
```

RouterSessionConfigToolkits holds structured response data returned by the Composio API (disabled, enabled, require_approval).

**Campos:**

- `Disabled` (`[]string`) — tag ``json:"disabled"``: Disabled: Disabled stores the "disabled" field value.
- `Enabled` (`[]string`) — tag ``json:"enabled"``: Enabled: Enabled stores the "enabled" field value.
- `RequireApproval` (`[]string`) — tag ``json:"require_approval"``: RequireApproval: Tool calls matched here pause until the user approves them.

#### `type RouterSessionConfigWorkbench` (struct)

```go
type RouterSessionConfigWorkbench struct {
	// AutoOffloadThreshold: Character threshold after which tool execution response are saved to a file in workbench.
	AutoOffloadThreshold float64 `json:"auto_offload_threshold,omitzero"`
	// Enable: Whether the workbench (code execution sandbox) is enabled.
	Enable bool `json:"enable,omitzero"`
	// ProxyExecutionEnabled: Whether proxy execution is enabled in the workbench.
	ProxyExecutionEnabled bool `json:"proxy_execution_enabled,omitzero"`
	// SandboxSize: Sandbox compute tier: standard (1 vCPU / 1 GB), medium (2 vCPU / 2 GB), large (4 vCPU / 4 GB), xlarge (8 vCPU / 8 GB).
	SandboxSize string `json:"sandbox_size,omitzero"`
	// ToolExecutionEnabled: Whether tool execution is enabled in the workbench.
	ToolExecutionEnabled bool `json:"tool_execution_enabled,omitzero"`
}
```

RouterSessionConfigWorkbench holds structured response data returned by the Composio API (auto_offload_threshold, enable, proxy_execution_enabled, sandbox_size, and more).

**Campos:**

- `AutoOffloadThreshold` (`float64`) — tag ``json:"auto_offload_threshold,omitzero"``: AutoOffloadThreshold: Character threshold after which tool execution response are saved to a file in workbench.
- `Enable` (`bool`) — tag ``json:"enable,omitzero"``: Enable: Whether the workbench (code execution sandbox) is enabled.
- `ProxyExecutionEnabled` (`bool`) — tag ``json:"proxy_execution_enabled,omitzero"``: ProxyExecutionEnabled: Whether proxy execution is enabled in the workbench.
- `SandboxSize` (`string`) — tag ``json:"sandbox_size,omitzero"``: SandboxSize: Sandbox compute tier: standard (1 vCPU / 1 GB), medium (2 vCPU / 2 GB), large (4 vCPU / 4 GB), xlarge (8 vCPU / 8 GB).
- `ToolExecutionEnabled` (`bool`) — tag ``json:"tool_execution_enabled,omitzero"``: ToolExecutionEnabled: Whether tool execution is enabled in the workbench.

#### `type RouterSessionCreateRequest` (struct)

```go
type RouterSessionCreateRequest struct {
	// AuthConfigs: The auth configs to use for the session.
	AuthConfigs json.RawMessage `json:"auth_configs,omitzero"`
	// ConnectedAccounts: Use one format for the entire session.
	ConnectedAccounts json.RawMessage `json:"connected_accounts,omitzero"`
	// Execute: Execute stores the "execute" field value.
	Execute *RouterSessionCreateRequestExecute `json:"execute,omitzero"`
	// Experimental: Experimental stores the "experimental" field value.
	Experimental *RouterSessionCreateRequestExperimental `json:"experimental,omitzero"`
	// Hooks: Hooks that run on this session's tool calls.
	Hooks []RouterSessionCreateRequestHooksItem `json:"hooks,omitzero"`
	// Instant: Controls instant usage, subject to project permission and session toolkit and tool restrictions.
	Instant *InstantConfig `json:"instant,omitzero"`
	// ManageConnections: Configuration for connection management settings.
	ManageConnections *RouterSessionCreateRequestManageConnections `json:"manage_connections,omitzero"`
	// MultiAccount: Configure multi-account behavior.
	MultiAccount *RouterSessionCreateRequestMultiAccount `json:"multi_account,omitzero"`
	// Preload: Preload configuration.
	Preload *RouterSessionCreateRequestPreload `json:"preload,omitzero"`
	// ProxyExecute: Configure proxy execute.
	ProxyExecute *RouterSessionCreateRequestProxyExecute `json:"proxy_execute,omitzero"`
	// Search: Search stores the "search" field value.
	Search *RouterSessionCreateRequestSubmitFeedback `json:"search,omitzero"`
	// Tags: Session-wide tags for filtering tools.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
	Toolkits *SessionConfigSpecToolkits `json:"toolkits,omitzero"`
	// Tools: Tool-level configuration per toolkit.
	Tools json.RawMessage `json:"tools,omitzero"`
	// UserID: The identifier of the user who is initiating the session, ideally a unique identifier from your database like a user ID or email address.
	UserID string `json:"user_id"`
	// Workbench: Configuration for workbench behavior.
	Workbench *RouterSessionCreateRequestWorkbench `json:"workbench,omitzero"`
}
```

RouterSessionCreateRequest carries JSON request parameters sent to the Composio API (auth_configs, connected_accounts, execute, experimental, and more).

**Campos:**

- `AuthConfigs` (`json.RawMessage`) — tag ``json:"auth_configs,omitzero"``: AuthConfigs: The auth configs to use for the session.
- `ConnectedAccounts` (`json.RawMessage`) — tag ``json:"connected_accounts,omitzero"``: ConnectedAccounts: Use one format for the entire session.
- `Execute` (`*RouterSessionCreateRequestExecute`) — tag ``json:"execute,omitzero"``: Execute: Execute stores the "execute" field value.
- `Experimental` (`*RouterSessionCreateRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental stores the "experimental" field value.
- `Hooks` (`[]RouterSessionCreateRequestHooksItem`) — tag ``json:"hooks,omitzero"``: Hooks: Hooks that run on this session's tool calls.
- `Instant` (`*InstantConfig`) — tag ``json:"instant,omitzero"``: Instant: Controls instant usage, subject to project permission and session toolkit and tool restrictions.
- `ManageConnections` (`*RouterSessionCreateRequestManageConnections`) — tag ``json:"manage_connections,omitzero"``: ManageConnections: Configuration for connection management settings.
- `MultiAccount` (`*RouterSessionCreateRequestMultiAccount`) — tag ``json:"multi_account,omitzero"``: MultiAccount: Configure multi-account behavior.
- `Preload` (`*RouterSessionCreateRequestPreload`) — tag ``json:"preload,omitzero"``: Preload: Preload configuration.
- `ProxyExecute` (`*RouterSessionCreateRequestProxyExecute`) — tag ``json:"proxy_execute,omitzero"``: ProxyExecute: Configure proxy execute.
- `Search` (`*RouterSessionCreateRequestSubmitFeedback`) — tag ``json:"search,omitzero"``: Search: Search stores the "search" field value.
- `Tags` (`*TagsFilter`) — tag ``json:"tags,omitzero"``: Tags: Session-wide tags for filtering tools.
- `Toolkits` (`*SessionConfigSpecToolkits`) — tag ``json:"toolkits,omitzero"``: Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitzero"``: Tools: Tool-level configuration per toolkit.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: The identifier of the user who is initiating the session, ideally a unique identifier from your database like a user ID or email address.
- `Workbench` (`*RouterSessionCreateRequestWorkbench`) — tag ``json:"workbench,omitzero"``: Workbench: Configuration for workbench behavior.

#### `type RouterSessionCreateRequestExecute` (struct)

```go
type RouterSessionCreateRequestExecute struct {
	// EnableMultiExecute: EnableMultiExecute stores the "enable_multi_execute" field value.
	EnableMultiExecute *bool `json:"enable_multi_execute,omitzero"`
}
```

RouterSessionCreateRequestExecute carries JSON request parameters sent to the Composio API (enable_multi_execute).

**Campos:**

- `EnableMultiExecute` (`*bool`) — tag ``json:"enable_multi_execute,omitzero"``: EnableMultiExecute: EnableMultiExecute stores the "enable_multi_execute" field value.

#### `type RouterSessionCreateRequestExperimental` (struct)

```go
type RouterSessionCreateRequestExperimental struct {
	// AssistivePromptConfig: Customize assistive prompt generation (e.g., timezone).
	AssistivePromptConfig *RouterSessionCreateRequestPromptConfig `json:"assistive_prompt_config,omitzero"`
	// CustomToolkits: Custom toolkits with grouped tools.
	CustomToolkits []RouterSessionCreateRequestToolkitsItem `json:"custom_toolkits,omitzero"`
	// CustomTools: Custom tools to include in search.
	CustomTools []RouterSessionCreateRequestToolsItem2 `json:"custom_tools,omitzero"`
	// DisablePlanSearch: Set to true to stop tool search from returning cached plans (recommended_plan_steps, known_pitfalls, reference_workbench_snippets) in this session.
	DisablePlanSearch *bool `json:"disable_plan_search,omitzero"`
	// FastMode: Fast mode reduces search latency.
	FastMode *bool `json:"fast_mode,omitzero"`
	// LinkURLOverwrite: Experimental base URL override for connection link redirects created from this tool-router session.
	LinkURLOverwrite string `json:"link_url_overwrite,omitzero"`
	// NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
	NoElicitationSupportFallback string `json:"no_elicitation_support_fallback,omitzero"`
	// Permissions: Per-tool elicitation permission config.
	Permissions *RouterSessionCreateRequestPermissions `json:"permissions,omitzero"`
	// RestrictEgressToComposio: Set to true to confine the workbench sandbox to Composio: code running in it can reach the Composio API and its own storage volume, and no other.
	RestrictEgressToComposio *bool `json:"restrict_egress_to_composio,omitzero"`
	// SessionConfigID: Session config to use for this new Session.
	SessionConfigID string `json:"session_config_id,omitzero"`
	// SubmitFeedback: Exposes the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session so the agent can report tool executions with empty, incorrect, or failed results.
	SubmitFeedback *RouterSessionCreateRequestSubmitFeedback `json:"submit_feedback,omitzero"`
}
```

RouterSessionCreateRequestExperimental carries JSON request parameters sent to the Composio API (assistive_prompt_config, custom_toolkits, custom_tools, disable_plan_search, and more).

**Campos:**

- `AssistivePromptConfig` (`*RouterSessionCreateRequestPromptConfig`) — tag ``json:"assistive_prompt_config,omitzero"``: AssistivePromptConfig: Customize assistive prompt generation (e.g., timezone).
- `CustomToolkits` (`[]RouterSessionCreateRequestToolkitsItem`) — tag ``json:"custom_toolkits,omitzero"``: CustomToolkits: Custom toolkits with grouped tools.
- `CustomTools` (`[]RouterSessionCreateRequestToolsItem2`) — tag ``json:"custom_tools,omitzero"``: CustomTools: Custom tools to include in search.
- `DisablePlanSearch` (`*bool`) — tag ``json:"disable_plan_search,omitzero"``: DisablePlanSearch: Set to true to stop tool search from returning cached plans (recommended_plan_steps, known_pitfalls, reference_workbench_snippets) in this session.
- `FastMode` (`*bool`) — tag ``json:"fast_mode,omitzero"``: FastMode: Fast mode reduces search latency.
- `LinkURLOverwrite` (`string`) — tag ``json:"link_url_overwrite,omitzero"``: LinkURLOverwrite: Experimental base URL override for connection link redirects created from this tool-router session.
- `NoElicitationSupportFallback` (`string`) — tag ``json:"no_elicitation_support_fallback,omitzero"``: NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
- `Permissions` (`*RouterSessionCreateRequestPermissions`) — tag ``json:"permissions,omitzero"``: Permissions: Per-tool elicitation permission config.
- `RestrictEgressToComposio` (`*bool`) — tag ``json:"restrict_egress_to_composio,omitzero"``: RestrictEgressToComposio: Set to true to confine the workbench sandbox to Composio: code running in it can reach the Composio API and its own storage volume, and no other.
- `SessionConfigID` (`string`) — tag ``json:"session_config_id,omitzero"``: SessionConfigID: Session config to use for this new Session.
- `SubmitFeedback` (`*RouterSessionCreateRequestSubmitFeedback`) — tag ``json:"submit_feedback,omitzero"``: SubmitFeedback: Exposes the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session so the agent can report tool executions with empty, incorrect, or failed results.

#### `type RouterSessionCreateRequestHooksItem` (struct)

```go
type RouterSessionCreateRequestHooksItem struct {
	// AppliesTo: Which tools the hook covers: "all" for all of them, or only the listed toolkits.
	AppliesTo *HookAppliesTo `json:"applies_to"`
	// Handler: Handler stores the "handler" field value.
	Handler *RouterSessionCreateRequestHooksItemHandler `json:"handler"`
	// ID: Unique within the session.
	ID string `json:"id"`
	// Name: A readable name.
	Name string `json:"name,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}
```

RouterSessionCreateRequestHooksItem carries JSON request parameters sent to the Composio API (applies_to, handler, id, name, and more).

**Campos:**

- `AppliesTo` (`*HookAppliesTo`) — tag ``json:"applies_to"``: AppliesTo: Which tools the hook covers: "all" for all of them, or only the listed toolkits.
- `Handler` (`*RouterSessionCreateRequestHooksItemHandler`) — tag ``json:"handler"``: Handler: Handler stores the "handler" field value.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique within the session.
- `Name` (`string`) — tag ``json:"name,omitzero"``: Name: A readable name.
- `Type` (`string`) — tag ``json:"type"``: Type: Type stores the "type" field value.

#### `type RouterSessionCreateRequestHooksItemHandler` (struct)

```go
type RouterSessionCreateRequestHooksItemHandler struct {
	// Action: Action stores the "action" field value.
	Action string `json:"action"`
	// Condition: What to block, written as a plain sentence.
	Condition string `json:"condition"`
	// FallbackAction: What happens to the call when your endpoint times out, can't be reached, or sends an answer that can't be read.
	FallbackAction string `json:"fallback_action"`
	// TimeoutMs: How long to wait for your endpoint to answer, in milliseconds.
	TimeoutMs *int64 `json:"timeout_ms,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}
```

RouterSessionCreateRequestHooksItemHandler carries JSON request parameters sent to the Composio API (action, condition, fallback_action, timeout_ms, and more).

**Campos:**

- `Action` (`string`) — tag ``json:"action"``: Action: Action stores the "action" field value.
- `Condition` (`string`) — tag ``json:"condition"``: Condition: What to block, written as a plain sentence.
- `FallbackAction` (`string`) — tag ``json:"fallback_action"``: FallbackAction: What happens to the call when your endpoint times out, can't be reached, or sends an answer that can't be read.
- `TimeoutMs` (`*int64`) — tag ``json:"timeout_ms,omitzero"``: TimeoutMs: How long to wait for your endpoint to answer, in milliseconds.
- `Type` (`string`) — tag ``json:"type"``: Type: Type stores the "type" field value.

#### `type RouterSessionCreateRequestManageConnections` (struct)

```go
type RouterSessionCreateRequestManageConnections struct {
	// CallbackURL: The URL to redirect to after a user completes authentication for a connected account.
	CallbackURL string `json:"callback_url,omitzero"`
	// Enable: Whether to enable the connection manager for automatic connection handling.
	Enable *bool `json:"enable,omitzero"`
	// EnableConnectionRemoval: Enable the "remove" action in COMPOSIO_MANAGE_CONNECTIONS to allow deleting connected accounts.
	EnableConnectionRemoval *bool `json:"enable_connection_removal,omitzero"`
	// EnableWaitForConnections: When true, the COMPOSIO_WAIT_FOR_CONNECTIONS tool is available for agents to poll connection status after sharing auth URLs.
	EnableWaitForConnections *bool `json:"enable_wait_for_connections,omitzero"`
}
```

RouterSessionCreateRequestManageConnections carries JSON request parameters sent to the Composio API (callback_url, enable, enable_connection_removal, enable_wait_for_connections).

**Campos:**

- `CallbackURL` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURL: The URL to redirect to after a user completes authentication for a connected account.
- `Enable` (`*bool`) — tag ``json:"enable,omitzero"``: Enable: Whether to enable the connection manager for automatic connection handling.
- `EnableConnectionRemoval` (`*bool`) — tag ``json:"enable_connection_removal,omitzero"``: EnableConnectionRemoval: Enable the "remove" action in COMPOSIO_MANAGE_CONNECTIONS to allow deleting connected accounts.
- `EnableWaitForConnections` (`*bool`) — tag ``json:"enable_wait_for_connections,omitzero"``: EnableWaitForConnections: When true, the COMPOSIO_WAIT_FOR_CONNECTIONS tool is available for agents to poll connection status after sharing auth URLs.

#### `type RouterSessionCreateRequestMultiAccount` (struct)

```go
type RouterSessionCreateRequestMultiAccount struct {
	// Enable: When true, enables multi-account mode for this session.
	Enable *bool `json:"enable,omitzero"`
	// MaxAccountsPerToolkit: Maximum number of connected accounts allowed per toolkit.
	MaxAccountsPerToolkit *int64 `json:"max_accounts_per_toolkit,omitzero"`
	// RequireExplicitSelection: When true, the agent must explicitly select which account to use.
	RequireExplicitSelection *bool `json:"require_explicit_selection,omitzero"`
}
```

RouterSessionCreateRequestMultiAccount carries JSON request parameters sent to the Composio API (enable, max_accounts_per_toolkit, require_explicit_selection).

**Campos:**

- `Enable` (`*bool`) — tag ``json:"enable,omitzero"``: Enable: When true, enables multi-account mode for this session.
- `MaxAccountsPerToolkit` (`*int64`) — tag ``json:"max_accounts_per_toolkit,omitzero"``: MaxAccountsPerToolkit: Maximum number of connected accounts allowed per toolkit.
- `RequireExplicitSelection` (`*bool`) — tag ``json:"require_explicit_selection,omitzero"``: RequireExplicitSelection: When true, the agent must explicitly select which account to use.

#### `type RouterSessionCreateRequestPermissions` (struct)

```go
type RouterSessionCreateRequestPermissions struct {
	// Default: Default elicitation behavior when no override matches.
	Default string `json:"default"`
	// Overrides: Per-tool overrides keyed by `${toolSlug}:${connectedAccountId ?? "__none__"}`, plus account-wide overrides keyed by `*:${connectedAccountId ??.
	Overrides json.RawMessage `json:"overrides,omitzero"`
}
```

RouterSessionCreateRequestPermissions carries JSON request parameters sent to the Composio API (default, overrides).

**Campos:**

- `Default` (`string`) — tag ``json:"default"``: Default: Default elicitation behavior when no override matches.
- `Overrides` (`json.RawMessage`) — tag ``json:"overrides,omitzero"``: Overrides: Per-tool overrides keyed by `${toolSlug}:${connectedAccountId ?? "__none__"}`, plus account-wide overrides keyed by `*:${connectedAccountId ??.

#### `type RouterSessionCreateRequestPreload` (struct)

```go
type RouterSessionCreateRequestPreload struct {
	// Tools: Explicit tool slugs to preload, or "all" to dynamically expose all current and future app tools allowed by the positive session filters.
	Tools json.RawMessage `json:"tools,omitzero"`
}
```

RouterSessionCreateRequestPreload carries JSON request parameters sent to the Composio API (tools).

**Campos:**

- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitzero"``: Tools: Explicit tool slugs to preload, or "all" to dynamically expose all current and future app tools allowed by the positive session filters.

#### `type RouterSessionCreateRequestPromptConfig` (struct)

```go
type RouterSessionCreateRequestPromptConfig struct {
	// UserTimezone: IANA timezone identifier (e.g., 'America/New_York', 'Europe/London'). Used to customize the system prompt with timezone-aware instructions.
	UserTimezone string `json:"user_timezone,omitzero"`
}
```

RouterSessionCreateRequestPromptConfig carries JSON request parameters sent to the Composio API (user_timezone).

**Campos:**

- `UserTimezone` (`string`) — tag ``json:"user_timezone,omitzero"``: UserTimezone: IANA timezone identifier (e.g., 'America/New_York', 'Europe/London'). Used to customize the system prompt with timezone-aware instructions.

#### `type RouterSessionCreateRequestProxyExecute` (struct)

```go
type RouterSessionCreateRequestProxyExecute struct {
	// Enable: When true, the agent can make authenticated HTTP requests to connected app APIs outside the workbench.
	Enable bool `json:"enable"`
}
```

RouterSessionCreateRequestProxyExecute carries JSON request parameters sent to the Composio API (enable).

**Campos:**

- `Enable` (`bool`) — tag ``json:"enable"``: Enable: When true, the agent can make authenticated HTTP requests to connected app APIs outside the workbench.

#### `type RouterSessionCreateRequestSubmitFeedback` (struct)

```go
type RouterSessionCreateRequestSubmitFeedback struct {
	// Enable: Set to true to expose the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session.
	Enable *bool `json:"enable,omitzero"`
}
```

RouterSessionCreateRequestSubmitFeedback carries JSON request parameters sent to the Composio API (enable).

**Campos:**

- `Enable` (`*bool`) — tag ``json:"enable,omitzero"``: Enable: Set to true to expose the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session.

#### `type RouterSessionCreateRequestToolkitsItem` (struct)

```go
type RouterSessionCreateRequestToolkitsItem struct {
	// Description: Used for BM25 search matching and shown in toolkit connection statuses.
	Description string `json:"description"`
	// Name: Display name shown to the LLM and in search results.
	Name string `json:"name"`
	// Preload: SDK hint for direct custom-tool exposure.
	Preload *bool `json:"preload,omitzero"`
	// Slug: Unique slug for the toolkit.
	Slug string `json:"slug"`
	// Tools: Tools in this custom toolkit.
	Tools []RouterSessionCreateRequestToolsItem `json:"tools"`
}
```

RouterSessionCreateRequestToolkitsItem carries JSON request parameters sent to the Composio API (description, name, preload, slug, and more).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: Used for BM25 search matching and shown in toolkit connection statuses.
- `Name` (`string`) — tag ``json:"name"``: Name: Display name shown to the LLM and in search results.
- `Preload` (`*bool`) — tag ``json:"preload,omitzero"``: Preload: SDK hint for direct custom-tool exposure.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Unique slug for the toolkit.
- `Tools` (`[]RouterSessionCreateRequestToolsItem`) — tag ``json:"tools"``: Tools: Tools in this custom toolkit.

**Métodos:**

```go
func (v RouterSessionCreateRequestToolkitsItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSessionCreateRequestToolkitsItem ensuring required
Tools never serializes as JSON null without mutating the caller's value.

#### `type RouterSessionCreateRequestToolsItem` (struct)

```go
type RouterSessionCreateRequestToolsItem struct {
	// Description: Used for BM25 search matching and shown to the LLM.
	Description string `json:"description"`
	// InputSchema: Must have type: "object" and a properties field.
	InputSchema json.RawMessage `json:"input_schema"`
	// Name: Human-readable display name.
	Name string `json:"name"`
	// OutputSchema: Optional output schema for the tool response.
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// Preload: SDK hint for direct custom-tool exposure.
	Preload *bool `json:"preload,omitzero"`
	// Slug: Tool slug.
	Slug string `json:"slug"`
}
```

RouterSessionCreateRequestToolsItem carries JSON request parameters sent to the Composio API (description, input_schema, name, output_schema, and more).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: Used for BM25 search matching and shown to the LLM.
- `InputSchema` (`json.RawMessage`) — tag ``json:"input_schema"``: InputSchema: Must have type: "object" and a properties field.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable display name.
- `OutputSchema` (`json.RawMessage`) — tag ``json:"output_schema,omitzero"``: OutputSchema: Optional output schema for the tool response.
- `Preload` (`*bool`) — tag ``json:"preload,omitzero"``: Preload: SDK hint for direct custom-tool exposure.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Tool slug.

#### `type RouterSessionCreateRequestToolsItem2` (struct)

```go
type RouterSessionCreateRequestToolsItem2 struct {
	// Description: Used for BM25 search matching and shown to the LLM.
	Description string `json:"description"`
	// ExtendsToolkit: If set, must be a valid Composio toolkit slug.
	ExtendsToolkit string `json:"extends_toolkit,omitzero"`
	// InputSchema: Must have type: "object" and a properties field.
	InputSchema json.RawMessage `json:"input_schema"`
	// Name: Human-readable display name.
	Name string `json:"name"`
	// OutputSchema: JSON Schema describing tool output (optional).
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// Preload: SDK hint for direct custom-tool exposure.
	Preload *bool `json:"preload,omitzero"`
	// Slug: Tool slug.
	Slug string `json:"slug"`
}
```

RouterSessionCreateRequestToolsItem2 carries JSON request parameters sent to the Composio API (description, extends_toolkit, input_schema, name, and more).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: Used for BM25 search matching and shown to the LLM.
- `ExtendsToolkit` (`string`) — tag ``json:"extends_toolkit,omitzero"``: ExtendsToolkit: If set, must be a valid Composio toolkit slug.
- `InputSchema` (`json.RawMessage`) — tag ``json:"input_schema"``: InputSchema: Must have type: "object" and a properties field.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable display name.
- `OutputSchema` (`json.RawMessage`) — tag ``json:"output_schema,omitzero"``: OutputSchema: JSON Schema describing tool output (optional).
- `Preload` (`*bool`) — tag ``json:"preload,omitzero"``: Preload: SDK hint for direct custom-tool exposure.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Tool slug.

#### `type RouterSessionCreateRequestWorkbench` (struct)

```go
type RouterSessionCreateRequestWorkbench struct {
	// AutoOffloadThreshold: Character threshold for automatic offloading.
	AutoOffloadThreshold *float64 `json:"auto_offload_threshold,omitzero"`
	// Enable: Set to false to disable the workbench entirely.
	Enable *bool `json:"enable,omitzero"`
	// EnableProxyExecution: Whether proxy execution is enabled.
	EnableProxyExecution *bool `json:"enable_proxy_execution,omitzero"`
	// EnableToolExecution: Whether Composio tool execution is enabled inside the workbench.
	EnableToolExecution *bool `json:"enable_tool_execution,omitzero"`
	// SandboxSize: Sandbox compute tier: standard (1 vCPU / 1 GB), medium (2 vCPU / 2 GB), large (4 vCPU / 4 GB), xlarge (8 vCPU / 8 GB).
	SandboxSize string `json:"sandbox_size,omitzero"`
}
```

RouterSessionCreateRequestWorkbench carries JSON request parameters sent to the Composio API (auto_offload_threshold, enable, enable_proxy_execution, enable_tool_execution, and more).

**Campos:**

- `AutoOffloadThreshold` (`*float64`) — tag ``json:"auto_offload_threshold,omitzero"``: AutoOffloadThreshold: Character threshold for automatic offloading.
- `Enable` (`*bool`) — tag ``json:"enable,omitzero"``: Enable: Set to false to disable the workbench entirely.
- `EnableProxyExecution` (`*bool`) — tag ``json:"enable_proxy_execution,omitzero"``: EnableProxyExecution: Whether proxy execution is enabled.
- `EnableToolExecution` (`*bool`) — tag ``json:"enable_tool_execution,omitzero"``: EnableToolExecution: Whether Composio tool execution is enabled inside the workbench.
- `SandboxSize` (`string`) — tag ``json:"sandbox_size,omitzero"``: SandboxSize: Sandbox compute tier: standard (1 vCPU / 1 GB), medium (2 vCPU / 2 GB), large (4 vCPU / 4 GB), xlarge (8 vCPU / 8 GB).

#### `type RouterSessionDeleteResponse` (struct)

```go
type RouterSessionDeleteResponse struct {
	// Deleted: Always true — present to make the outcome explicit.
	Deleted bool `json:"deleted"`
	// SessionID: The unique identifier of the deleted tool router session.
	SessionID string `json:"session_id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterSessionDeleteResponse holds structured response data returned by the Composio API (deleted, session_id).

**Campos:**

- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted: Always true — present to make the outcome explicit.
- `SessionID` (`string`) — tag ``json:"session_id"``: SessionID: The unique identifier of the deleted tool router session.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterSessionDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSessionDeleteResponse, merging preserved Extra fields.

```go
func (v *RouterSessionDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterSessionDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSessionExperimental` (struct)

```go
type RouterSessionExperimental struct {
	// AssistivePrompt: The assistive system prompt for the tool router session.
	AssistivePrompt string `json:"assistive_prompt,omitzero"`
	// CustomToolkits: User-defined custom toolkits with grouped tools (no-auth).
	CustomToolkits []RouterSessionToolkitsItem `json:"custom_toolkits,omitzero"`
	// CustomTools: Custom tools — standalone or extending Composio toolkits.
	CustomTools []RouterSessionToolsItem2 `json:"custom_tools,omitzero"`
	// NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
	NoElicitationSupportFallback string `json:"no_elicitation_support_fallback,omitzero"`
	// SourceSessionConfig: Experimental provenance for the reusable Session config most recently applied to this Session.
	SourceSessionConfig *RouterSessionConfigRef `json:"source_session_config,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterSessionExperimental holds structured response data returned by the Composio API (assistive_prompt, custom_toolkits, custom_tools, no_elicitation_support_fallback, and more).

**Campos:**

- `AssistivePrompt` (`string`) — tag ``json:"assistive_prompt,omitzero"``: AssistivePrompt: The assistive system prompt for the tool router session.
- `CustomToolkits` (`[]RouterSessionToolkitsItem`) — tag ``json:"custom_toolkits,omitzero"``: CustomToolkits: User-defined custom toolkits with grouped tools (no-auth).
- `CustomTools` (`[]RouterSessionToolsItem2`) — tag ``json:"custom_tools,omitzero"``: CustomTools: Custom tools — standalone or extending Composio toolkits.
- `NoElicitationSupportFallback` (`string`) — tag ``json:"no_elicitation_support_fallback,omitzero"``: NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
- `SourceSessionConfig` (`*RouterSessionConfigRef`) — tag ``json:"source_session_config,omitzero"``: SourceSessionConfig: Experimental provenance for the reusable Session config most recently applied to this Session.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterSessionExperimental) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSessionExperimental, merging preserved Extra fields.

```go
func (v *RouterSessionExperimental) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterSessionExperimental, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSessionItemHandler` (struct)

```go
type RouterSessionItemHandler struct {
	// Action: Action stores the "action" field value.
	Action string `json:"action"`
	// Condition: What to block, written as a plain sentence.
	Condition string `json:"condition"`
	// FallbackAction: What happens to the call when your endpoint times out, can't be reached, or sends an answer that can't be read.
	FallbackAction string `json:"fallback_action"`
	// TimeoutMs: How long to wait for your endpoint to answer, in milliseconds.
	TimeoutMs int64 `json:"timeout_ms,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}
```

RouterSessionItemHandler holds structured response data returned by the Composio API (action, condition, fallback_action, timeout_ms, and more).

**Campos:**

- `Action` (`string`) — tag ``json:"action"``: Action: Action stores the "action" field value.
- `Condition` (`string`) — tag ``json:"condition"``: Condition: What to block, written as a plain sentence.
- `FallbackAction` (`string`) — tag ``json:"fallback_action"``: FallbackAction: What happens to the call when your endpoint times out, can't be reached, or sends an answer that can't be read.
- `TimeoutMs` (`int64`) — tag ``json:"timeout_ms,omitzero"``: TimeoutMs: How long to wait for your endpoint to answer, in milliseconds.
- `Type` (`string`) — tag ``json:"type"``: Type: Type stores the "type" field value.

#### `type RouterSessionMCP` (struct)

```go
type RouterSessionMCP struct {
	// Type: The type of the MCP server.
	Type string `json:"type"`
	// URL: The URL of the MCP server.
	URL string `json:"url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterSessionMCP holds structured response data returned by the Composio API (type, url).

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type: The type of the MCP server.
- `URL` (`string`) — tag ``json:"url"``: URL: The URL of the MCP server.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterSessionMCP) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterSessionMCP, merging preserved Extra fields.

```go
func (v *RouterSessionMCP) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterSessionMCP, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterSessionManageConnections` (struct)

```go
type RouterSessionManageConnections struct {
	// CallbackURL: Custom callback URL for connected account auth flows.
	CallbackURL string `json:"callback_url,omitzero"`
	// EnableConnectionRemoval: Enable the "remove" action in COMPOSIO_MANAGE_CONNECTIONS.
	EnableConnectionRemoval bool `json:"enable_connection_removal,omitzero"`
	// EnableWaitForConnections: Enable the COMPOSIO_WAIT_FOR_CONNECTIONS tool for polling connection status.
	EnableWaitForConnections bool `json:"enable_wait_for_connections,omitzero"`
	// Enabled: Whether to enable the connection manager for automatic connection handling.
	Enabled bool `json:"enabled,omitzero"`
}
```

RouterSessionManageConnections holds structured response data returned by the Composio API (callback_url, enable_connection_removal, enable_wait_for_connections, enabled).

**Campos:**

- `CallbackURL` (`string`) — tag ``json:"callback_url,omitzero"``: CallbackURL: Custom callback URL for connected account auth flows.
- `EnableConnectionRemoval` (`bool`) — tag ``json:"enable_connection_removal,omitzero"``: EnableConnectionRemoval: Enable the "remove" action in COMPOSIO_MANAGE_CONNECTIONS.
- `EnableWaitForConnections` (`bool`) — tag ``json:"enable_wait_for_connections,omitzero"``: EnableWaitForConnections: Enable the COMPOSIO_WAIT_FOR_CONNECTIONS tool for polling connection status.
- `Enabled` (`bool`) — tag ``json:"enabled,omitzero"``: Enabled: Whether to enable the connection manager for automatic connection handling.

#### `type RouterSessionMultiAccount` (struct)

```go
type RouterSessionMultiAccount struct {
	// Enable: When true, enables multi-account mode for this session.
	Enable bool `json:"enable,omitzero"`
	// MaxAccountsPerToolkit: Maximum number of connected accounts allowed per toolkit.
	MaxAccountsPerToolkit int64 `json:"max_accounts_per_toolkit,omitzero"`
	// RequireExplicitSelection: When true, require explicit account selection when multiple accounts are connected.
	RequireExplicitSelection bool `json:"require_explicit_selection,omitzero"`
}
```

RouterSessionMultiAccount holds structured response data returned by the Composio API (enable, max_accounts_per_toolkit, require_explicit_selection).

**Campos:**

- `Enable` (`bool`) — tag ``json:"enable,omitzero"``: Enable: When true, enables multi-account mode for this session.
- `MaxAccountsPerToolkit` (`int64`) — tag ``json:"max_accounts_per_toolkit,omitzero"``: MaxAccountsPerToolkit: Maximum number of connected accounts allowed per toolkit.
- `RequireExplicitSelection` (`bool`) — tag ``json:"require_explicit_selection,omitzero"``: RequireExplicitSelection: When true, require explicit account selection when multiple accounts are connected.

#### `type RouterSessionProxyExecute` (struct)

```go
type RouterSessionProxyExecute struct {
	// Enable: When true, enables proxy execute outside the workbench.
	Enable bool `json:"enable"`
}
```

RouterSessionProxyExecute holds structured response data returned by the Composio API (enable).

**Campos:**

- `Enable` (`bool`) — tag ``json:"enable"``: Enable: When true, enables proxy execute outside the workbench.

#### `type RouterSessionToolkitsItem` (struct)

```go
type RouterSessionToolkitsItem struct {
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// Preload: Echoes the SDK-local preload hint provided for this toolkit.
	Preload bool `json:"preload,omitzero"`
	// Slug: Slug stores the "slug" field value.
	Slug string `json:"slug"`
	// Tools: Tools stores the "tools" field value.
	Tools []RouterSessionToolsItem `json:"tools"`
}
```

RouterSessionToolkitsItem holds structured response data returned by the Composio API (description, name, preload, slug, and more).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: Description stores the "description" field value.
- `Name` (`string`) — tag ``json:"name"``: Name: Name stores the "name" field value.
- `Preload` (`bool`) — tag ``json:"preload,omitzero"``: Preload: Echoes the SDK-local preload hint provided for this toolkit.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Slug stores the "slug" field value.
- `Tools` (`[]RouterSessionToolsItem`) — tag ``json:"tools"``: Tools: Tools stores the "tools" field value.

#### `type RouterSessionToolsItem` (struct)

```go
type RouterSessionToolsItem struct {
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// InputSchema: InputSchema stores the "input_schema" field value.
	InputSchema json.RawMessage `json:"input_schema"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// OriginalSlug: Original tool slug as provided by the user.
	OriginalSlug string `json:"original_slug"`
	// OutputSchema: OutputSchema stores the "output_schema" field value.
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// Preload: Echoes the SDK-local preload hint provided for this tool.
	Preload bool `json:"preload,omitzero"`
	// Slug: Prefixed tool slug (e.g. LOCAL_CRM_FIND_CUSTOMER).
	Slug string `json:"slug"`
}
```

RouterSessionToolsItem holds structured response data returned by the Composio API (description, input_schema, name, original_slug, and more).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: Description stores the "description" field value.
- `InputSchema` (`json.RawMessage`) — tag ``json:"input_schema"``: InputSchema: InputSchema stores the "input_schema" field value.
- `Name` (`string`) — tag ``json:"name"``: Name: Name stores the "name" field value.
- `OriginalSlug` (`string`) — tag ``json:"original_slug"``: OriginalSlug: Original tool slug as provided by the user.
- `OutputSchema` (`json.RawMessage`) — tag ``json:"output_schema,omitzero"``: OutputSchema: OutputSchema stores the "output_schema" field value.
- `Preload` (`bool`) — tag ``json:"preload,omitzero"``: Preload: Echoes the SDK-local preload hint provided for this tool.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Prefixed tool slug (e.g. LOCAL_CRM_FIND_CUSTOMER).

#### `type RouterSessionToolsItem2` (struct)

```go
type RouterSessionToolsItem2 struct {
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// ExtendsToolkit: ExtendsToolkit stores the "extends_toolkit" field value.
	ExtendsToolkit string `json:"extends_toolkit,omitzero"`
	// InputSchema: InputSchema stores the "input_schema" field value.
	InputSchema json.RawMessage `json:"input_schema"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// OriginalSlug: Original tool slug as provided by the user.
	OriginalSlug string `json:"original_slug"`
	// OutputSchema: OutputSchema stores the "output_schema" field value.
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// Preload: Echoes the SDK-local preload hint provided for this tool.
	Preload bool `json:"preload,omitzero"`
	// Slug: Prefixed tool slug (e.g. LOCAL_GMAIL_GET_IMPORTANT_EMAILS).
	Slug string `json:"slug"`
}
```

RouterSessionToolsItem2 holds structured response data returned by the Composio API (description, extends_toolkit, input_schema, name, and more).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: Description stores the "description" field value.
- `ExtendsToolkit` (`string`) — tag ``json:"extends_toolkit,omitzero"``: ExtendsToolkit: ExtendsToolkit stores the "extends_toolkit" field value.
- `InputSchema` (`json.RawMessage`) — tag ``json:"input_schema"``: InputSchema: InputSchema stores the "input_schema" field value.
- `Name` (`string`) — tag ``json:"name"``: Name: Name stores the "name" field value.
- `OriginalSlug` (`string`) — tag ``json:"original_slug"``: OriginalSlug: Original tool slug as provided by the user.
- `OutputSchema` (`json.RawMessage`) — tag ``json:"output_schema,omitzero"``: OutputSchema: OutputSchema stores the "output_schema" field value.
- `Preload` (`bool`) — tag ``json:"preload,omitzero"``: Preload: Echoes the SDK-local preload hint provided for this tool.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Prefixed tool slug (e.g. LOCAL_GMAIL_GET_IMPORTANT_EMAILS).

#### `type RouterSessionUpdateRequest` (struct)

```go
type RouterSessionUpdateRequest struct {
	// AuthConfigs: The auth configs to use for the session.
	AuthConfigs json.RawMessage `json:"auth_configs,omitzero"`
	// ConnectedAccounts: Replace the entire map using one format for all toolkits.
	ConnectedAccounts json.RawMessage `json:"connected_accounts,omitzero"`
	// Execute: Execute stores the "execute" field value.
	Execute *RouterSessionCreateRequestExecute `json:"execute,omitzero"`
	// ExpectedConfigVersion: Apply the patch only if the session's current config_version equals this value.
	ExpectedConfigVersion *int64 `json:"expected_config_version,omitzero"`
	// Experimental: Experimental stores the "experimental" field value.
	Experimental *RouterSessionUpdateRequestExperimental `json:"experimental,omitzero"`
	// Hooks: Hooks that run on this session's tool calls.
	Hooks []RouterSessionCreateRequestHooksItem `json:"hooks,omitzero"`
	// Instant: Controls instant usage, subject to project permission and session toolkit and tool restrictions.
	Instant *InstantConfig `json:"instant,omitzero"`
	// ManageConnections: ManageConnections stores the "manage_connections" field value.
	ManageConnections *RouterSessionCreateRequestManageConnections `json:"manage_connections,omitzero"`
	// MultiAccount: MultiAccount stores the "multi_account" field value.
	MultiAccount *RouterSessionCreateRequestMultiAccount `json:"multi_account,omitzero"`
	// Preload: Preload configuration.
	Preload *RouterSessionCreateRequestPreload `json:"preload,omitzero"`
	// ProxyExecute: ProxyExecute stores the "proxy_execute" field value.
	ProxyExecute *RouterSessionCreateRequestProxyExecute `json:"proxy_execute,omitzero"`
	// Search: Search stores the "search" field value.
	Search *RouterSessionCreateRequestSubmitFeedback `json:"search,omitzero"`
	// Tags: Session-wide tags for filtering tools.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
	Toolkits *SessionConfigSpecToolkits `json:"toolkits,omitzero"`
	// Tools: Tool-level configuration per toolkit.
	Tools json.RawMessage `json:"tools,omitzero"`
	// Workbench: Workbench stores the "workbench" field value.
	Workbench *RouterSessionCreateRequestWorkbench `json:"workbench,omitzero"`
}
```

RouterSessionUpdateRequest carries JSON request parameters sent to the Composio API (auth_configs, connected_accounts, execute, expected_config_version, and more).

**Campos:**

- `AuthConfigs` (`json.RawMessage`) — tag ``json:"auth_configs,omitzero"``: AuthConfigs: The auth configs to use for the session.
- `ConnectedAccounts` (`json.RawMessage`) — tag ``json:"connected_accounts,omitzero"``: ConnectedAccounts: Replace the entire map using one format for all toolkits.
- `Execute` (`*RouterSessionCreateRequestExecute`) — tag ``json:"execute,omitzero"``: Execute: Execute stores the "execute" field value.
- `ExpectedConfigVersion` (`*int64`) — tag ``json:"expected_config_version,omitzero"``: ExpectedConfigVersion: Apply the patch only if the session's current config_version equals this value.
- `Experimental` (`*RouterSessionUpdateRequestExperimental`) — tag ``json:"experimental,omitzero"``: Experimental: Experimental stores the "experimental" field value.
- `Hooks` (`[]RouterSessionCreateRequestHooksItem`) — tag ``json:"hooks,omitzero"``: Hooks: Hooks that run on this session's tool calls.
- `Instant` (`*InstantConfig`) — tag ``json:"instant,omitzero"``: Instant: Controls instant usage, subject to project permission and session toolkit and tool restrictions.
- `ManageConnections` (`*RouterSessionCreateRequestManageConnections`) — tag ``json:"manage_connections,omitzero"``: ManageConnections: ManageConnections stores the "manage_connections" field value.
- `MultiAccount` (`*RouterSessionCreateRequestMultiAccount`) — tag ``json:"multi_account,omitzero"``: MultiAccount: MultiAccount stores the "multi_account" field value.
- `Preload` (`*RouterSessionCreateRequestPreload`) — tag ``json:"preload,omitzero"``: Preload: Preload configuration.
- `ProxyExecute` (`*RouterSessionCreateRequestProxyExecute`) — tag ``json:"proxy_execute,omitzero"``: ProxyExecute: ProxyExecute stores the "proxy_execute" field value.
- `Search` (`*RouterSessionCreateRequestSubmitFeedback`) — tag ``json:"search,omitzero"``: Search: Search stores the "search" field value.
- `Tags` (`*TagsFilter`) — tag ``json:"tags,omitzero"``: Tags: Session-wide tags for filtering tools.
- `Toolkits` (`*SessionConfigSpecToolkits`) — tag ``json:"toolkits,omitzero"``: Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitzero"``: Tools: Tool-level configuration per toolkit.
- `Workbench` (`*RouterSessionCreateRequestWorkbench`) — tag ``json:"workbench,omitzero"``: Workbench: Workbench stores the "workbench" field value.

#### `type RouterSessionUpdateRequestExperimental` (struct)

```go
type RouterSessionUpdateRequestExperimental struct {
	// DisablePlanSearch: Set to true to stop tool search from returning cached plans (recommended_plan_steps, known_pitfalls, reference_workbench_snippets) in this.
	DisablePlanSearch *bool `json:"disable_plan_search,omitzero"`
	// FastMode: Fast mode reduces search latency.
	FastMode *bool `json:"fast_mode,omitzero"`
	// LinkURLOverwrite: Experimental base URL override for connection link redirects created from this tool-router session.
	LinkURLOverwrite string `json:"link_url_overwrite,omitzero"`
	// NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
	NoElicitationSupportFallback string `json:"no_elicitation_support_fallback,omitzero"`
	// Permissions: Per-tool elicitation permission config.
	Permissions *RouterSessionCreateRequestPermissions `json:"permissions,omitzero"`
	// SessionConfigID: Session config to apply to this Session, or null to detach it.
	SessionConfigID string `json:"session_config_id,omitzero"`
	// SubmitFeedback: Exposes the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session so the agent can report tool executions with empty, incorrect, or failed results.
	SubmitFeedback *RouterSessionCreateRequestProxyExecute `json:"submit_feedback,omitzero"`
}
```

RouterSessionUpdateRequestExperimental carries JSON request parameters sent to the Composio API (disable_plan_search, fast_mode, link_url_overwrite, no_elicitation_support_fallback, and more).

**Campos:**

- `DisablePlanSearch` (`*bool`) — tag ``json:"disable_plan_search,omitzero"``: DisablePlanSearch: Set to true to stop tool search from returning cached plans (recommended_plan_steps, known_pitfalls, reference_workbench_snippets) in this.
- `FastMode` (`*bool`) — tag ``json:"fast_mode,omitzero"``: FastMode: Fast mode reduces search latency.
- `LinkURLOverwrite` (`string`) — tag ``json:"link_url_overwrite,omitzero"``: LinkURLOverwrite: Experimental base URL override for connection link redirects created from this tool-router session.
- `NoElicitationSupportFallback` (`string`) — tag ``json:"no_elicitation_support_fallback,omitzero"``: NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
- `Permissions` (`*RouterSessionCreateRequestPermissions`) — tag ``json:"permissions,omitzero"``: Permissions: Per-tool elicitation permission config.
- `SessionConfigID` (`string`) — tag ``json:"session_config_id,omitzero"``: SessionConfigID: Session config to apply to this Session, or null to detach it.
- `SubmitFeedback` (`*RouterSessionCreateRequestProxyExecute`) — tag ``json:"submit_feedback,omitzero"``: SubmitFeedback: Exposes the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session so the agent can report tool executions with empty, incorrect, or failed results.

#### `type RouterSessionWarningsItem` (struct)

```go
type RouterSessionWarningsItem struct {
	// Code: Stable machine code identifying the advisory.
	Code string `json:"code"`
	// Message: Human-readable description of the advisory.
	Message string `json:"message"`
}
```

RouterSessionWarningsItem holds structured response data returned by the Composio API (code, message).

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code: Stable machine code identifying the advisory.
- `Message` (`string`) — tag ``json:"message"``: Message: Human-readable description of the advisory.

#### `type RouterTool` (struct)

```go
type RouterTool struct {
	// AvailableVersions: List of all available versions for this tool.
	AvailableVersions []string `json:"available_versions"`
	// Deprecated: Deprecated stores the "deprecated" field value.
	Deprecated *RouterToolDeprecated `json:"deprecated"`
	// Description: Detailed explanation of the tool's functionality and purpose.
	Description string `json:"description"`
	// HumanDescription: Human-friendly description of the tool, if available.
	HumanDescription string `json:"human_description,omitzero"`
	// InputParameters: Schema definition of required input parameters for the tool.
	InputParameters json.RawMessage `json:"input_parameters"`
	// Instant: Present only when the tool supports an Instant account and its selected toolkit version is the latest.
	Instant *InstantConfig `json:"instant,omitzero"`
	// IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
	IsDeprecated bool `json:"is_deprecated"`
	// Name: Human-readable display name of the tool.
	Name string `json:"name"`
	// NoAuth: Indicates if the tool can be used without authentication.
	NoAuth bool `json:"no_auth"`
	// OutputParameters: Schema definition of return values from the tool.
	OutputParameters json.RawMessage `json:"output_parameters"`
	// ScopeRequirements: Structured scope requirements for the tool.
	ScopeRequirements *RouterToolScopeRequirements `json:"scope_requirements"`
	// Scopes: List of scopes associated with the tool.
	Scopes []string `json:"scopes"`
	// Slug: Unique identifier for the tool.
	Slug string `json:"slug"`
	// Tags: List of tags associated with the tool for categorization and filtering.
	Tags *TagsFilter `json:"tags"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *RouterToolToolkit `json:"toolkit"`
	// Version: Current version of the tool.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterTool holds structured response data returned by the Composio API (available_versions, deprecated, description, human_description, and more).

**Campos:**

- `AvailableVersions` (`[]string`) — tag ``json:"available_versions"``: AvailableVersions: List of all available versions for this tool.
- `Deprecated` (`*RouterToolDeprecated`) — tag ``json:"deprecated"``: Deprecated: Deprecated stores the "deprecated" field value.
- `Description` (`string`) — tag ``json:"description"``: Description: Detailed explanation of the tool's functionality and purpose.
- `HumanDescription` (`string`) — tag ``json:"human_description,omitzero"``: HumanDescription: Human-friendly description of the tool, if available.
- `InputParameters` (`json.RawMessage`) — tag ``json:"input_parameters"``: InputParameters: Schema definition of required input parameters for the tool.
- `Instant` (`*InstantConfig`) — tag ``json:"instant,omitzero"``: Instant: Present only when the tool supports an Instant account and its selected toolkit version is the latest.
- `IsDeprecated` (`bool`) — tag ``json:"is_deprecated"``: IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable display name of the tool.
- `NoAuth` (`bool`) — tag ``json:"no_auth"``: NoAuth: Indicates if the tool can be used without authentication.
- `OutputParameters` (`json.RawMessage`) — tag ``json:"output_parameters"``: OutputParameters: Schema definition of return values from the tool.
- `ScopeRequirements` (`*RouterToolScopeRequirements`) — tag ``json:"scope_requirements"``: ScopeRequirements: Structured scope requirements for the tool.
- `Scopes` (`[]string`) — tag ``json:"scopes"``: Scopes: List of scopes associated with the tool.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Unique identifier for the tool.
- `Tags` (`*TagsFilter`) — tag ``json:"tags"``: Tags: List of tags associated with the tool for categorization and filtering.
- `Toolkit` (`*RouterToolToolkit`) — tag ``json:"toolkit"``: Toolkit: Toolkit stores the "toolkit" field value.
- `Version` (`string`) — tag ``json:"version"``: Version: Current version of the tool.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterTool) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterTool, merging preserved Extra fields.

```go
func (v *RouterTool) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterTool, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterToolDeprecated` (struct)

```go
type RouterToolDeprecated struct {
	// AvailableVersions: List of all available versions for this tool.
	AvailableVersions []string `json:"available_versions"`
	// DisplayName: The display name of the tool.
	DisplayName string `json:"displayName"`
	// IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
	IsDeprecated bool `json:"is_deprecated"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *RouterToolDeprecatedToolkit `json:"toolkit"`
	// Version: Current version identifier of the tool.
	Version string `json:"version"`
}
```

RouterToolDeprecated holds structured response data returned by the Composio API (available_versions, displayName, is_deprecated, toolkit, and more).

**Campos:**

- `AvailableVersions` (`[]string`) — tag ``json:"available_versions"``: AvailableVersions: List of all available versions for this tool.
- `DisplayName` (`string`) — tag ``json:"displayName"``: DisplayName: The display name of the tool.
- `IsDeprecated` (`bool`) — tag ``json:"is_deprecated"``: IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
- `Toolkit` (`*RouterToolDeprecatedToolkit`) — tag ``json:"toolkit"``: Toolkit: Toolkit stores the "toolkit" field value.
- `Version` (`string`) — tag ``json:"version"``: Version: Current version identifier of the tool.

#### `type RouterToolDeprecatedToolkit` (struct)

```go
type RouterToolDeprecatedToolkit struct {
	// Logo: URL to the toolkit logo image.
	Logo string `json:"logo"`
}
```

RouterToolDeprecatedToolkit holds structured response data returned by the Composio API (logo).

**Campos:**

- `Logo` (`string`) — tag ``json:"logo"``: Logo: URL to the toolkit logo image.

#### `type RouterToolListOptions` (struct)

```go
type RouterToolListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

RouterToolListOptions holds URL query filters for [ToolRouterService.ListTools].

**Campos:**

- `Limit` (`int`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type RouterToolScopeRequirements` (struct)

```go
type RouterToolScopeRequirements struct {
	// AllOf: AllOf stores the "all_of" field value.
	AllOf []ScopeRequirementItem `json:"all_of"`
	// Source: Source stores the "source" field value.
	Source []string `json:"source,omitzero"`
}
```

RouterToolScopeRequirements holds structured response data returned by the Composio API (all_of, source).

**Campos:**

- `AllOf` (`[]ScopeRequirementItem`) — tag ``json:"all_of"``: AllOf: AllOf stores the "all_of" field value.
- `Source` (`[]string`) — tag ``json:"source,omitzero"``: Source: Source stores the "source" field value.

#### `type RouterToolToolkit` (struct)

```go
type RouterToolToolkit struct {
	// Logo: URL to the toolkit logo image.
	Logo string `json:"logo"`
	// Name: Human-readable name of the parent toolkit.
	Name string `json:"name"`
	// Slug: Unique identifier of the parent toolkit.
	Slug string `json:"slug"`
}
```

RouterToolToolkit holds structured response data returned by the Composio API (logo, name, slug).

**Campos:**

- `Logo` (`string`) — tag ``json:"logo"``: Logo: URL to the toolkit logo image.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable name of the parent toolkit.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Unique identifier of the parent toolkit.

#### `type RouterToolkit` (struct)

```go
type RouterToolkit struct {
	// ComposioManagedAuthSchemes: Available Composio-managed auth schemes.
	ComposioManagedAuthSchemes []string `json:"composio_managed_auth_schemes"`
	// ConnectedAccount: Connected account if available.
	ConnectedAccount *RouterToolkitConnectedAccount `json:"connected_account"`
	// Enabled: Whether the toolkit is enabled.
	Enabled bool `json:"enabled"`
	// IsNoAuth: Whether the toolkit is no-auth.
	IsNoAuth bool `json:"is_no_auth"`
	// Meta: Toolkit metadata.
	Meta *RouterToolkitMeta `json:"meta"`
	// Name: Display name of the toolkit.
	Name string `json:"name"`
	// Slug: Unique slug identifier.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RouterToolkit holds structured response data returned by the Composio API (composio_managed_auth_schemes, connected_account, enabled, is_no_auth, and more).

**Campos:**

- `ComposioManagedAuthSchemes` (`[]string`) — tag ``json:"composio_managed_auth_schemes"``: ComposioManagedAuthSchemes: Available Composio-managed auth schemes.
- `ConnectedAccount` (`*RouterToolkitConnectedAccount`) — tag ``json:"connected_account"``: ConnectedAccount: Connected account if available.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled: Whether the toolkit is enabled.
- `IsNoAuth` (`bool`) — tag ``json:"is_no_auth"``: IsNoAuth: Whether the toolkit is no-auth.
- `Meta` (`*RouterToolkitMeta`) — tag ``json:"meta"``: Meta: Toolkit metadata.
- `Name` (`string`) — tag ``json:"name"``: Name: Display name of the toolkit.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Unique slug identifier.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v RouterToolkit) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RouterToolkit, merging preserved Extra fields.

```go
func (v *RouterToolkit) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RouterToolkit, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type RouterToolkitConnectedAccount` (struct)

```go
type RouterToolkitConnectedAccount struct {
	// AuthConfig: Auth config details.
	AuthConfig *RouterToolkitConnectedAccountAuthConfig `json:"auth_config"`
	// CreatedAt: Creation timestamp.
	CreatedAt string `json:"created_at"`
	// ID: Connected account identifier.
	ID string `json:"id"`
	// Status: Connection status.
	Status string `json:"status"`
	// UserID: User identifier.
	UserID string `json:"user_id"`
}
```

RouterToolkitConnectedAccount holds structured response data returned by the Composio API (auth_config, created_at, id, status, and more).

**Campos:**

- `AuthConfig` (`*RouterToolkitConnectedAccountAuthConfig`) — tag ``json:"auth_config"``: AuthConfig: Auth config details.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Creation timestamp.
- `ID` (`string`) — tag ``json:"id"``: ID: Connected account identifier.
- `Status` (`string`) — tag ``json:"status"``: Status: Connection status.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: User identifier.

#### `type RouterToolkitConnectedAccountAuthConfig` (struct)

```go
type RouterToolkitConnectedAccountAuthConfig struct {
	// AuthScheme: Authentication scheme type.
	AuthScheme string `json:"auth_scheme"`
	// ID: Auth config identifier.
	ID string `json:"id"`
	// IsComposioManaged: Whether this is a Composio-managed auth config.
	IsComposioManaged bool `json:"is_composio_managed"`
}
```

RouterToolkitConnectedAccountAuthConfig holds structured response data returned by the Composio API (auth_scheme, id, is_composio_managed).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme"``: AuthScheme: Authentication scheme type.
- `ID` (`string`) — tag ``json:"id"``: ID: Auth config identifier.
- `IsComposioManaged` (`bool`) — tag ``json:"is_composio_managed"``: IsComposioManaged: Whether this is a Composio-managed auth config.

#### `type RouterToolkitListOptions` (struct)

```go
type RouterToolkitListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit int
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Toolkits sets the "toolkits" query parameter.
	Toolkits []string
	// IsConnected sets the "is_connected" query parameter.
	IsConnected *bool
	// Search sets the "search" query parameter.
	Search string
}
```

RouterToolkitListOptions holds URL query filters for [ToolRouterService.ListToolkits].

**Campos:**

- `Limit` (`int`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.
- `Toolkits` (`[]string`): Toolkits sets the "toolkits" query parameter.
- `IsConnected` (`*bool`): IsConnected sets the "is_connected" query parameter.
- `Search` (`string`): Search sets the "search" query parameter.

#### `type RouterToolkitMeta` (struct)

```go
type RouterToolkitMeta struct {
	// Description: Description of the toolkit.
	Description string `json:"description"`
	// IsNoAuth: Duplicates the top-level is_no_auth field.
	IsNoAuth bool `json:"isNoAuth,omitzero"`
	// Logo: URL to the toolkit logo.
	Logo string `json:"logo"`
}
```

RouterToolkitMeta holds structured response data returned by the Composio API (description, isNoAuth, logo).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: Description of the toolkit.
- `IsNoAuth` (`bool`) — tag ``json:"isNoAuth,omitzero"``: IsNoAuth: Duplicates the top-level is_no_auth field.
- `Logo` (`string`) — tag ``json:"logo"``: Logo: URL to the toolkit logo.

#### `type ScopeCoverageRequest` (struct)

```go
type ScopeCoverageRequest struct {
	// AuthScheme: Auth scheme the connection will use.
	AuthScheme string `json:"auth_scheme,omitzero"`
	// Scopes: Scopes to evaluate, matched exactly by name: a scope the toolkit does not define unlocks nothing.
	Scopes []string `json:"scopes"`
	// ToolkitVersion: Toolkit version to compute from; defaults to the latest published version.
	ToolkitVersion string `json:"toolkit_version,omitzero"`
}
```

ScopeCoverageRequest carries JSON request parameters sent to the Composio API (auth_scheme, scopes, toolkit_version).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme,omitzero"``: AuthScheme: Auth scheme the connection will use.
- `Scopes` (`[]string`) — tag ``json:"scopes"``: Scopes: Scopes to evaluate, matched exactly by name: a scope the toolkit does not define unlocks nothing.
- `ToolkitVersion` (`string`) — tag ``json:"toolkit_version,omitzero"``: ToolkitVersion: Toolkit version to compute from; defaults to the latest published version.

**Métodos:**

```go
func (v ScopeCoverageRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ScopeCoverageRequest ensuring required Scopes never
serializes as JSON null without mutating the caller's value.

#### `type ScopeCoverageResponse` (struct)

```go
type ScopeCoverageResponse struct {
	// AuthScheme: Auth scheme the coverage was computed under.
	AuthScheme string `json:"auth_scheme"`
	// CoveredTools: Tools that work with the given scopes for every input.
	CoveredTools []string `json:"covered_tools"`
	// PartiallyCoveredTools: Tools that work with the given scopes except for some inputs, listed in limitations.
	PartiallyCoveredTools []ScopeCoverageResponseToolsItem `json:"partially_covered_tools"`
	// ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
	ToolkitVersion string `json:"toolkit_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ScopeCoverageResponse holds structured response data returned by the Composio API (auth_scheme, covered_tools, partially_covered_tools, toolkit_version).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme"``: AuthScheme: Auth scheme the coverage was computed under.
- `CoveredTools` (`[]string`) — tag ``json:"covered_tools"``: CoveredTools: Tools that work with the given scopes for every input.
- `PartiallyCoveredTools` (`[]ScopeCoverageResponseToolsItem`) — tag ``json:"partially_covered_tools"``: PartiallyCoveredTools: Tools that work with the given scopes except for some inputs, listed in limitations.
- `ToolkitVersion` (`string`) — tag ``json:"toolkit_version"``: ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ScopeCoverageResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ScopeCoverageResponse, merging preserved Extra fields.

```go
func (v *ScopeCoverageResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ScopeCoverageResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ScopeCoverageResponseLimitationsItem` (struct)

```go
type ScopeCoverageResponseLimitationsItem struct {
	// Missing: Requirements the given scopes leave unmet under this condition; each needs one of its scopes.
	Missing []ScopeCoverageResponseMissingItem `json:"missing"`
	// When: Condition under which the tool still needs more scopes: input field name to qualifying values.
	When json.RawMessage `json:"when"`
}
```

ScopeCoverageResponseLimitationsItem holds structured response data returned by the Composio API (missing, when).

**Campos:**

- `Missing` (`[]ScopeCoverageResponseMissingItem`) — tag ``json:"missing"``: Missing: Requirements the given scopes leave unmet under this condition; each needs one of its scopes.
- `When` (`json.RawMessage`) — tag ``json:"when"``: When: Condition under which the tool still needs more scopes: input field name to qualifying values.

#### `type ScopeCoverageResponseMissingItem` (struct)

```go
type ScopeCoverageResponseMissingItem struct {
	// AnyOf: Scopes that each satisfy this requirement; adding any one of them removes it.
	AnyOf []string `json:"any_of"`
}
```

ScopeCoverageResponseMissingItem holds structured response data returned by the Composio API (any_of).

**Campos:**

- `AnyOf` (`[]string`) — tag ``json:"any_of"``: AnyOf: Scopes that each satisfy this requirement; adding any one of them removes it.

#### `type ScopeCoverageResponseToolsItem` (struct)

```go
type ScopeCoverageResponseToolsItem struct {
	// Limitations: Conditions under which the tool does not work with the given scopes, and what each needs.
	Limitations []ScopeCoverageResponseLimitationsItem `json:"limitations"`
	// Slug: Tool slug.
	Slug string `json:"slug"`
}
```

ScopeCoverageResponseToolsItem holds structured response data returned by the Composio API (limitations, slug).

**Campos:**

- `Limitations` (`[]ScopeCoverageResponseLimitationsItem`) — tag ``json:"limitations"``: Limitations: Conditions under which the tool does not work with the given scopes, and what each needs.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Tool slug.

#### `type ScopeGrantContextOptions` (struct)

```go
type ScopeGrantContextOptions struct {
	// AuthScheme sets the "auth_scheme" query parameter.
	AuthScheme string
	// ToolkitVersion sets the "toolkit_version" query parameter.
	ToolkitVersion string
}
```

ScopeGrantContextOptions holds URL query filters for [ToolkitsService.ScopeGrantContext].

**Campos:**

- `AuthScheme` (`string`): AuthScheme sets the "auth_scheme" query parameter.
- `ToolkitVersion` (`string`): ToolkitVersion sets the "toolkit_version" query parameter.

#### `type ScopeGrantContextResponse` (struct)

```go
type ScopeGrantContextResponse struct {
	// AuthScheme: Auth scheme whose scope catalog the vocabulary was read from.
	AuthScheme string `json:"auth_scheme"`
	// DefaultGrantContext: The grant_context assumed when you pass none — pass a dimension and its selected value only to override or extend it.
	DefaultGrantContext json.RawMessage `json:"default_grant_context"`
	// GrantContextDimensions: Dimensions this toolkit accepts in grant_context under the auth scheme; [] when no scope depends on grant_context.
	GrantContextDimensions []ScopeGrantContextResponseDimensionsItem `json:"grant_context_dimensions"`
	// ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
	ToolkitVersion string `json:"toolkit_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ScopeGrantContextResponse holds structured response data returned by the Composio API (auth_scheme, default_grant_context, grant_context_dimensions, toolkit_version).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme"``: AuthScheme: Auth scheme whose scope catalog the vocabulary was read from.
- `DefaultGrantContext` (`json.RawMessage`) — tag ``json:"default_grant_context"``: DefaultGrantContext: The grant_context assumed when you pass none — pass a dimension and its selected value only to override or extend it.
- `GrantContextDimensions` (`[]ScopeGrantContextResponseDimensionsItem`) — tag ``json:"grant_context_dimensions"``: GrantContextDimensions: Dimensions this toolkit accepts in grant_context under the auth scheme; [] when no scope depends on grant_context.
- `ToolkitVersion` (`string`) — tag ``json:"toolkit_version"``: ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ScopeGrantContextResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ScopeGrantContextResponse, merging preserved Extra fields.

```go
func (v *ScopeGrantContextResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ScopeGrantContextResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ScopeGrantContextResponseDimensionsItem` (struct)

```go
type ScopeGrantContextResponseDimensionsItem struct {
	// Description: What this dimension means and when to pass it.
	Description string `json:"description"`
	// Dimension: Context in which you could grant scopes to your user.
	Dimension string `json:"dimension"`
	// Values: Values that this dimension can take.
	Values []string `json:"values"`
}
```

ScopeGrantContextResponseDimensionsItem holds structured response data returned by the Composio API (description, dimension, values).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: What this dimension means and when to pass it.
- `Dimension` (`string`) — tag ``json:"dimension"``: Dimension: Context in which you could grant scopes to your user.
- `Values` (`[]string`) — tag ``json:"values"``: Values: Values that this dimension can take.

#### `type ScopeRequirementItem` (struct)

```go
type ScopeRequirementItem struct {
	// Scope holds a single required OAuth scope string.
	Scope string `json:"-"`
	// AnyOf holds alternative scope requirements when any listed option suffices.
	AnyOf []ScopeRequirementItem `json:"any_of,omitzero"`
	// AllOf holds conjunctive nested scope requirements.
	AllOf []ScopeRequirementItem `json:"all_of,omitzero"`
	// Source identifies the provenance of this scope requirement.
	Source string `json:"source,omitzero"`
	// When describes the condition under which this scope requirement applies.
	When string `json:"when,omitzero"`
}
```

ScopeRequirementItem represents one entry in a tool's scope_requirements
all_of list: either a single OAuth scope string or an object requiring any_of
several alternative scope expressions.

**Campos:**

- `Scope` (`string`) — tag ``json:"-"``: Scope holds a single required OAuth scope string.
- `AnyOf` (`[]ScopeRequirementItem`) — tag ``json:"any_of,omitzero"``: AnyOf holds alternative scope requirements when any listed option suffices.
- `AllOf` (`[]ScopeRequirementItem`) — tag ``json:"all_of,omitzero"``: AllOf holds conjunctive nested scope requirements.
- `Source` (`string`) — tag ``json:"source,omitzero"``: Source identifies the provenance of this scope requirement.
- `When` (`string`) — tag ``json:"when,omitzero"``: When describes the condition under which this scope requirement applies.

**Métodos:**

```go
func (s ScopeRequirementItem) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes s as a JSON string when Scope is non-empty, or as an
object otherwise.

```go
func (s *ScopeRequirementItem) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a scope string, an object with any_of, or null into s.

#### `type Secret` (struct)

```go
type Secret struct {
	// value points to the raw credential. fmt cannot call methods on values held
	// in unexported fields, so it prints them by reflection; behind a pointer it
	// prints an address instead of the credential.
	value *string
	// wire enables MarshalJSON and MarshalText to emit the raw credential on
	// internal wire copies created by marshalRequestBody. String, GoString,
	// Format, and LogValue always redact regardless of wire.
	wire bool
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

MarshalJSON implements [json.Marshaler] and encodes the redacted placeholder
unless s is an internal wire copy created for HTTP transmission.

```go
func (s Secret) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implements [encoding.TextMarshaler] and emits the redacted
placeholder unless s is an internal wire copy created for HTTP transmission.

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

#### `type SessionConfig` (struct)

```go
type SessionConfig struct {
	// Archived: Whether the config is archived.
	Archived bool `json:"archived"`
	// Config: Stored Session access policy using the same enable/disable wire shape accepted on create and update, with any require_approval lists.
	Config *SessionConfigSettings `json:"config"`
	// CreatedAt: Creation time in ISO 8601.
	CreatedAt string `json:"created_at"`
	// Description: Optional description of when the config should be used.
	Description string `json:"description"`
	// ID: Stable public identifier of the Session config.
	ID string `json:"id"`
	// Name: Project-unique display name.
	Name string `json:"name"`
	// UpdatedAt: Last update time in ISO 8601.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SessionConfig holds structured response data returned by the Composio API (archived, config, created_at, description, and more).

**Campos:**

- `Archived` (`bool`) — tag ``json:"archived"``: Archived: Whether the config is archived.
- `Config` (`*SessionConfigSettings`) — tag ``json:"config"``: Config: Stored Session access policy using the same enable/disable wire shape accepted on create and update, with any require_approval lists.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Creation time in ISO 8601.
- `Description` (`string`) — tag ``json:"description"``: Description: Optional description of when the config should be used.
- `ID` (`string`) — tag ``json:"id"``: ID: Stable public identifier of the Session config.
- `Name` (`string`) — tag ``json:"name"``: Name: Project-unique display name.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: Last update time in ISO 8601.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v SessionConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SessionConfig, merging preserved Extra fields.

```go
func (v *SessionConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SessionConfig, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type SessionConfigCreateRequest` (struct)

```go
type SessionConfigCreateRequest struct {
	// Config: Toolkits, tools, and tags the Session config allows.
	Config *SessionConfigSpec `json:"config"`
	// Description: Optional description of when this config should be used.
	Description string `json:"description,omitzero"`
	// Name: Project-unique display name for the Session config.
	Name string `json:"name"`
}
```

SessionConfigCreateRequest carries JSON request parameters sent to the Composio API (config, description, name).

**Campos:**

- `Config` (`*SessionConfigSpec`) — tag ``json:"config"``: Config: Toolkits, tools, and tags the Session config allows.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description of when this config should be used.
- `Name` (`string`) — tag ``json:"name"``: Name: Project-unique display name for the Session config.

#### `type SessionConfigListOptions` (struct)

```go
type SessionConfigListOptions struct {
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit int
	// Archived sets the "archived" query parameter.
	Archived *bool
	// IncludeArchived sets the "include_archived" query parameter.
	IncludeArchived *bool
	// IncludeSummary sets the "include_summary" query parameter.
	IncludeSummary *bool
}
```

SessionConfigListOptions holds URL query filters for [ToolRouterService.ListSessionConfigs].

**Campos:**

- `Cursor` (`string`): Cursor sets the "cursor" query parameter.
- `Limit` (`int`): Limit sets the "limit" query parameter.
- `Archived` (`*bool`): Archived sets the "archived" query parameter.
- `IncludeArchived` (`*bool`): IncludeArchived sets the "include_archived" query parameter.
- `IncludeSummary` (`*bool`): IncludeSummary sets the "include_summary" query parameter.

#### `type SessionConfigListResponse` (struct)

```go
type SessionConfigListResponse struct {
	// Items: Configs, newest updated first.
	Items []SessionConfigListResponseItemsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more results.
	NextCursor string `json:"next_cursor"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SessionConfigListResponse holds structured response data returned by the Composio API (items, next_cursor).

**Campos:**

- `Items` (`[]SessionConfigListResponseItemsItem`) — tag ``json:"items"``: Items: Configs, newest updated first.
- `NextCursor` (`string`) — tag ``json:"next_cursor"``: NextCursor: Opaque cursor for the next page, or null when there are no more results.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v SessionConfigListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SessionConfigListResponse, merging preserved Extra fields.

```go
func (v *SessionConfigListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SessionConfigListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type SessionConfigListResponseItemsItem` (struct)

```go
type SessionConfigListResponseItemsItem struct {
	// Archived: Whether the config is archived.
	Archived bool `json:"archived"`
	// CreatedAt: Creation time in ISO 8601.
	CreatedAt string `json:"created_at"`
	// DefaultAccess: Default access level applied across the toolkit scope.
	DefaultAccess string `json:"default_access,omitzero"`
	// Description: Optional description of when the config should be used.
	Description string `json:"description,omitzero"`
	// ExceptionCount: Number of toolkit-specific access overrides.
	ExceptionCount int64 `json:"exception_count,omitzero"`
	// ID: Stable public identifier of the Session config.
	ID string `json:"id"`
	// Name: Project-unique display name.
	Name string `json:"name"`
	// ToolkitScope: Compact toolkit scope for list rendering.
	ToolkitScope *SessionConfigListResponseToolkitScope `json:"toolkit_scope,omitzero"`
	// UpdatedAt: Last update time in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}
```

SessionConfigListResponseItemsItem holds structured response data returned by the Composio API (archived, created_at, default_access, description, and more).

**Campos:**

- `Archived` (`bool`) — tag ``json:"archived"``: Archived: Whether the config is archived.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Creation time in ISO 8601.
- `DefaultAccess` (`string`) — tag ``json:"default_access,omitzero"``: DefaultAccess: Default access level applied across the toolkit scope.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description of when the config should be used.
- `ExceptionCount` (`int64`) — tag ``json:"exception_count,omitzero"``: ExceptionCount: Number of toolkit-specific access overrides.
- `ID` (`string`) — tag ``json:"id"``: ID: Stable public identifier of the Session config.
- `Name` (`string`) — tag ``json:"name"``: Name: Project-unique display name.
- `ToolkitScope` (`*SessionConfigListResponseToolkitScope`) — tag ``json:"toolkit_scope,omitzero"``: ToolkitScope: Compact toolkit scope for list rendering.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: Last update time in ISO 8601.

#### `type SessionConfigListResponseToolkitScope` (struct)

```go
type SessionConfigListResponseToolkitScope struct {
	// Mode: How the toolkit list defines the effective scope.
	Mode string `json:"mode"`
	// Toolkits: Selected or excluded toolkit slugs for this scope.
	Toolkits []string `json:"toolkits"`
}
```

SessionConfigListResponseToolkitScope holds structured response data returned by the Composio API (mode, toolkits).

**Campos:**

- `Mode` (`string`) — tag ``json:"mode"``: Mode: How the toolkit list defines the effective scope.
- `Toolkits` (`[]string`) — tag ``json:"toolkits"``: Toolkits: Selected or excluded toolkit slugs for this scope.

#### `type SessionConfigSettings` (struct)

```go
type SessionConfigSettings struct {
	// Tags: Tags stores the "tags" field value.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkits stores the "toolkits" field value.
	Toolkits *SessionConfigToolkits `json:"toolkits,omitzero"`
	// Tools: Tools stores the "tools" field value.
	Tools json.RawMessage `json:"tools,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SessionConfigSettings holds structured response data returned by the Composio API (tags, toolkits, tools).

**Campos:**

- `Tags` (`*TagsFilter`) — tag ``json:"tags,omitzero"``: Tags: Tags stores the "tags" field value.
- `Toolkits` (`*SessionConfigToolkits`) — tag ``json:"toolkits,omitzero"``: Toolkits: Toolkits stores the "toolkits" field value.
- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitzero"``: Tools: Tools stores the "tools" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v SessionConfigSettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SessionConfigSettings, merging preserved Extra fields.

```go
func (v *SessionConfigSettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SessionConfigSettings, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type SessionConfigSpec` (struct)

```go
type SessionConfigSpec struct {
	// Tags: Session-wide tags for filtering tools.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
	Toolkits *SessionConfigSpecToolkits `json:"toolkits,omitzero"`
	// Tools: Tool-level configuration per toolkit: an exact list of enabled tools or a tag filter, and experimentally the tools or tags that need approval.
	Tools json.RawMessage `json:"tools,omitzero"`
}
```

SessionConfigSpec carries JSON request parameters sent to the Composio API (tags, toolkits, tools).

**Campos:**

- `Tags` (`*TagsFilter`) — tag ``json:"tags,omitzero"``: Tags: Session-wide tags for filtering tools.
- `Toolkits` (`*SessionConfigSpecToolkits`) — tag ``json:"toolkits,omitzero"``: Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitzero"``: Tools: Tool-level configuration per toolkit: an exact list of enabled tools or a tag filter, and experimentally the tools or tags that need approval.

#### `type SessionConfigSpecToolkits` (struct)

```go
type SessionConfigSpecToolkits struct {
	// Disable: These specific toolkits will be disabled.
	Disable []string `json:"disable"`
	// Enable: Only these specific toolkits will be enabled.
	Enable []string `json:"enable"`
	// RequireApproval: Tool calls matched here pause until the user approves them.
	RequireApproval []string `json:"require_approval"`
}
```

SessionConfigSpecToolkits carries JSON request parameters sent to the Composio API (disable, enable, require_approval).

**Campos:**

- `Disable` (`[]string`) — tag ``json:"disable"``: Disable: These specific toolkits will be disabled.
- `Enable` (`[]string`) — tag ``json:"enable"``: Enable: Only these specific toolkits will be enabled.
- `RequireApproval` (`[]string`) — tag ``json:"require_approval"``: RequireApproval: Tool calls matched here pause until the user approves them.

#### `type SessionConfigToolkits` (struct)

```go
type SessionConfigToolkits struct {
	// Disable: Disable stores the "disable" field value.
	Disable []string `json:"disable"`
	// Enable: Enable stores the "enable" field value.
	Enable []string `json:"enable"`
	// RequireApproval: What in this entry needs the user's approval before it runs.
	RequireApproval []string `json:"require_approval"`
}
```

SessionConfigToolkits holds structured response data returned by the Composio API (disable, enable, require_approval).

**Campos:**

- `Disable` (`[]string`) — tag ``json:"disable"``: Disable: Disable stores the "disable" field value.
- `Enable` (`[]string`) — tag ``json:"enable"``: Enable: Enable stores the "enable" field value.
- `RequireApproval` (`[]string`) — tag ``json:"require_approval"``: RequireApproval: What in this entry needs the user's approval before it runs.

#### `type SessionConfigUpdateRequest` (struct)

```go
type SessionConfigUpdateRequest struct {
	// Config: Toolkits, tools, and tags the Session config allows.
	Config *SessionConfigSpec `json:"config"`
	// Description: Optional description of when this config should be used.
	Description string `json:"description,omitzero"`
	// Name: Project-unique display name for the Session config.
	Name string `json:"name"`
}
```

SessionConfigUpdateRequest carries JSON request parameters for [ToolRouterService.UpdateSessionConfig].

**Campos:**

- `Config` (`*SessionConfigSpec`) — tag ``json:"config"``: Config: Toolkits, tools, and tags the Session config allows.
- `Description` (`string`) — tag ``json:"description,omitzero"``: Description: Optional description of when this config should be used.
- `Name` (`string`) — tag ``json:"name"``: Name: Project-unique display name for the Session config.

#### `type SessionInfoResponse` (struct)

```go
type SessionInfoResponse struct {
	// APIKey: Details of the API key used for authentication (null if using session auth).
	APIKey *SessionInfoResponseAPIKey `json:"api_key"`
	// OrgMember: Information about the authenticated user.
	OrgMember *SessionInfoResponseOrgMember `json:"org_member"`
	// Project: Details of the current active project (null if accessing with org-level credentials).
	Project *SessionInfoResponseProject `json:"project"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SessionInfoResponse holds structured response data returned by the Composio API (api_key, org_member, project).

**Campos:**

- `APIKey` (`*SessionInfoResponseAPIKey`) — tag ``json:"api_key"``: APIKey: Details of the API key used for authentication (null if using session auth).
- `OrgMember` (`*SessionInfoResponseOrgMember`) — tag ``json:"org_member"``: OrgMember: Information about the authenticated user.
- `Project` (`*SessionInfoResponseProject`) — tag ``json:"project"``: Project: Details of the current active project (null if accessing with org-level credentials).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v SessionInfoResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SessionInfoResponse, merging preserved Extra fields.

```go
func (v *SessionInfoResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SessionInfoResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type SessionInfoResponseAPIKey` (struct)

```go
type SessionInfoResponseAPIKey struct {
	// AutoID: Internal auto-incrementing ID for the API key.
	AutoID float64 `json:"auto_id"`
	// CreatedAt: Date and time when the API key was created.
	CreatedAt string `json:"created_at"`
	// Deleted: Flag indicating if the API key has been deleted.
	Deleted bool `json:"deleted"`
	// DeletedAt: Date and time when the API key was deleted (if applicable).
	DeletedAt string `json:"deleted_at"`
	// ID: UUID identifier for the API key.
	ID string `json:"id"`
	// Key: The actual API key value (usually only shown once during creation).
	Key string `json:"key"`
	// Name: User-defined name for the API key.
	Name string `json:"name"`
	// OrgMemberID: UUID identifier for the organization member who owns this API key.
	OrgMemberID string `json:"org_member_id"`
	// ProjectID: Short, URL-friendly unique identifier for the associated project.
	ProjectID string `json:"project_id"`
	// UpdatedAt: Date and time when the API key was last modified.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SessionInfoResponseAPIKey holds structured response data returned by the Composio API (auto_id, created_at, deleted, deleted_at, and more).

**Campos:**

- `AutoID` (`float64`) — tag ``json:"auto_id"``: AutoID: Internal auto-incrementing ID for the API key.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Date and time when the API key was created.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted: Flag indicating if the API key has been deleted.
- `DeletedAt` (`string`) — tag ``json:"deleted_at"``: DeletedAt: Date and time when the API key was deleted (if applicable).
- `ID` (`string`) — tag ``json:"id"``: ID: UUID identifier for the API key.
- `Key` (`string`) — tag ``json:"key"``: Key: The actual API key value (usually only shown once during creation).
- `Name` (`string`) — tag ``json:"name"``: Name: User-defined name for the API key.
- `OrgMemberID` (`string`) — tag ``json:"org_member_id"``: OrgMemberID: UUID identifier for the organization member who owns this API key.
- `ProjectID` (`string`) — tag ``json:"project_id"``: ProjectID: Short, URL-friendly unique identifier for the associated project.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: Date and time when the API key was last modified.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v SessionInfoResponseAPIKey) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SessionInfoResponseAPIKey, merging preserved Extra fields.

```go
func (v *SessionInfoResponseAPIKey) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SessionInfoResponseAPIKey, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type SessionInfoResponseOrgMember` (struct)

```go
type SessionInfoResponseOrgMember struct {
	// Email: Email address of the authenticated user.
	Email string `json:"email"`
	// ID: UUID identifier for the organization member.
	ID string `json:"id"`
	// Metadata: User metadata (JSONB).
	Metadata *SessionInfoResponseOrgMemberMetadata `json:"metadata"`
	// Name: Display name of the authenticated user.
	Name string `json:"name"`
	// Role: Access role of the authenticated user within the organization.
	Role string `json:"role"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SessionInfoResponseOrgMember holds structured response data returned by the Composio API (email, id, metadata, name, and more).

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email: Email address of the authenticated user.
- `ID` (`string`) — tag ``json:"id"``: ID: UUID identifier for the organization member.
- `Metadata` (`*SessionInfoResponseOrgMemberMetadata`) — tag ``json:"metadata"``: Metadata: User metadata (JSONB).
- `Name` (`string`) — tag ``json:"name"``: Name: Display name of the authenticated user.
- `Role` (`string`) — tag ``json:"role"``: Role: Access role of the authenticated user within the organization.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v SessionInfoResponseOrgMember) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SessionInfoResponseOrgMember, merging preserved Extra fields.

```go
func (v *SessionInfoResponseOrgMember) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SessionInfoResponseOrgMember, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type SessionInfoResponseOrgMemberMetadata` (struct)

```go
type SessionInfoResponseOrgMemberMetadata struct {
	// OnboardingPlatform: Platform the user onboarded on.
	OnboardingPlatform string `json:"onboarding_platform,omitzero"`
	// OnboardingSource: What the user answered to "How did you find Composio?" during onboarding.
	OnboardingSource string `json:"onboarding_source,omitzero"`
	// OnboardingSourceSubmittedAt: When `onboarding_source` was saved, as an ISO 8601 timestamp.
	OnboardingSourceSubmittedAt string `json:"onboarding_source_submitted_at,omitzero"`
	// PrefersOldDashboard: If true, the user will be redirected to the legacy dashboard at platform.composio.dev.
	PrefersOldDashboard bool `json:"prefers_old_dashboard,omitzero"`
	// RestoredAuthSource: Auth source of the session that recreated the user during a marketplace install resume.
	RestoredAuthSource string `json:"restoredAuthSource,omitzero"`
	// RestoredFromMarketplaceInstall: True when the user row was recreated while resuming a marketplace OAuth install.
	RestoredFromMarketplaceInstall bool `json:"restoredFromMarketplaceInstall,omitzero"`
	// SeenConnectAnnouncement: True once the user has dismissed the Composio For You announcement modal in the developer dashboard.
	SeenConnectAnnouncement bool `json:"seen_connect_announcement,omitzero"`
	// SeenFlowCLI: True once the user has completed the CLI onboarding flow.
	SeenFlowCLI bool `json:"seen_flow_cli,omitzero"`
	// SeenFlowConsumer: True once the user has completed the consumer onboarding flow.
	SeenFlowConsumer bool `json:"seen_flow_consumer,omitzero"`
	// SeenFlowDeveloper: True once the user has completed the developer onboarding flow.
	SeenFlowDeveloper bool `json:"seen_flow_developer,omitzero"`
	// Source: Channel that provisioned the user, set when the user is created (e.g. `stripe_projects`).
	Source string `json:"source,omitzero"`
}
```

SessionInfoResponseOrgMemberMetadata holds structured response data returned by the Composio API (onboarding_platform, onboarding_source, onboarding_source_submitted_at, prefers_old_dashboard, and more).

**Campos:**

- `OnboardingPlatform` (`string`) — tag ``json:"onboarding_platform,omitzero"``: OnboardingPlatform: Platform the user onboarded on.
- `OnboardingSource` (`string`) — tag ``json:"onboarding_source,omitzero"``: OnboardingSource: What the user answered to "How did you find Composio?" during onboarding.
- `OnboardingSourceSubmittedAt` (`string`) — tag ``json:"onboarding_source_submitted_at,omitzero"``: OnboardingSourceSubmittedAt: When `onboarding_source` was saved, as an ISO 8601 timestamp.
- `PrefersOldDashboard` (`bool`) — tag ``json:"prefers_old_dashboard,omitzero"``: PrefersOldDashboard: If true, the user will be redirected to the legacy dashboard at platform.composio.dev.
- `RestoredAuthSource` (`string`) — tag ``json:"restoredAuthSource,omitzero"``: RestoredAuthSource: Auth source of the session that recreated the user during a marketplace install resume.
- `RestoredFromMarketplaceInstall` (`bool`) — tag ``json:"restoredFromMarketplaceInstall,omitzero"``: RestoredFromMarketplaceInstall: True when the user row was recreated while resuming a marketplace OAuth install.
- `SeenConnectAnnouncement` (`bool`) — tag ``json:"seen_connect_announcement,omitzero"``: SeenConnectAnnouncement: True once the user has dismissed the Composio For You announcement modal in the developer dashboard.
- `SeenFlowCLI` (`bool`) — tag ``json:"seen_flow_cli,omitzero"``: SeenFlowCLI: True once the user has completed the CLI onboarding flow.
- `SeenFlowConsumer` (`bool`) — tag ``json:"seen_flow_consumer,omitzero"``: SeenFlowConsumer: True once the user has completed the consumer onboarding flow.
- `SeenFlowDeveloper` (`bool`) — tag ``json:"seen_flow_developer,omitzero"``: SeenFlowDeveloper: True once the user has completed the developer onboarding flow.
- `Source` (`string`) — tag ``json:"source,omitzero"``: Source: Channel that provisioned the user, set when the user is created (e.g. `stripe_projects`).

#### `type SessionInfoResponseProject` (struct)

```go
type SessionInfoResponseProject struct {
	// AutoID: Internal auto-incrementing ID for the project.
	AutoID float64 `json:"auto_id"`
	// CreatedAt: Date and time when the project was created.
	CreatedAt string `json:"created_at"`
	// Deleted: Flag indicating if the project has been deleted.
	Deleted bool `json:"deleted"`
	// Email: Email address used for project notifications.
	Email string `json:"email"`
	// EventWebhookURL: Endpoint URL for event webhook notifications.
	EventWebhookURL string `json:"event_webhook_url"`
	// ID: UUID identifier for the project.
	ID string `json:"id"`
	// IsNewWebhook: Deprecated: Please refer to webhook_version instead.
	IsNewWebhook bool `json:"is_new_webhook"`
	// LastSubscribedAt: Date and time when the project last subscribed to updates.
	LastSubscribedAt string `json:"last_subscribed_at"`
	// Name: User-defined name for the project.
	Name string `json:"name"`
	// NanoID: Short, URL-friendly unique identifier for the project.
	NanoID string `json:"nano_id"`
	// Org: Organization details.
	Org *SessionInfoResponseProjectOrg `json:"org"`
	// OrgID: Organization UUID that this project belongs to.
	OrgID string `json:"org_id"`
	// TriggersEnabled: Flag indicating if triggers are enabled for this project.
	TriggersEnabled bool `json:"triggers_enabled"`
	// UpdatedAt: Date and time when the project was last modified.
	UpdatedAt string `json:"updated_at"`
	// WebhookSecret: Secret used to verify webhook signatures.
	WebhookSecret Secret `json:"webhook_secret"`
	// WebhookURL: Endpoint URL for trigger webhook notifications.
	WebhookURL string `json:"webhook_url"`
	// WebhookVersion: Version of the webhook configuration.
	WebhookVersion string `json:"webhook_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SessionInfoResponseProject holds structured response data returned by the Composio API (auto_id, created_at, deleted, email, and more).

**Campos:**

- `AutoID` (`float64`) — tag ``json:"auto_id"``: AutoID: Internal auto-incrementing ID for the project.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Date and time when the project was created.
- `Deleted` (`bool`) — tag ``json:"deleted"``: Deleted: Flag indicating if the project has been deleted.
- `Email` (`string`) — tag ``json:"email"``: Email: Email address used for project notifications.
- `EventWebhookURL` (`string`) — tag ``json:"event_webhook_url"``: EventWebhookURL: Endpoint URL for event webhook notifications.
- `ID` (`string`) — tag ``json:"id"``: ID: UUID identifier for the project.
- `IsNewWebhook` (`bool`) — tag ``json:"is_new_webhook"``: IsNewWebhook: Deprecated: Please refer to webhook_version instead.
- `LastSubscribedAt` (`string`) — tag ``json:"last_subscribed_at"``: LastSubscribedAt: Date and time when the project last subscribed to updates.
- `Name` (`string`) — tag ``json:"name"``: Name: User-defined name for the project.
- `NanoID` (`string`) — tag ``json:"nano_id"``: NanoID: Short, URL-friendly unique identifier for the project.
- `Org` (`*SessionInfoResponseProjectOrg`) — tag ``json:"org"``: Org: Organization details.
- `OrgID` (`string`) — tag ``json:"org_id"``: OrgID: Organization UUID that this project belongs to.
- `TriggersEnabled` (`bool`) — tag ``json:"triggers_enabled"``: TriggersEnabled: Flag indicating if triggers are enabled for this project.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: Date and time when the project was last modified.
- `WebhookSecret` (`Secret`) — tag ``json:"webhook_secret"``: WebhookSecret: Secret used to verify webhook signatures.
- `WebhookURL` (`string`) — tag ``json:"webhook_url"``: WebhookURL: Endpoint URL for trigger webhook notifications.
- `WebhookVersion` (`string`) — tag ``json:"webhook_version"``: WebhookVersion: Version of the webhook configuration.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v SessionInfoResponseProject) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SessionInfoResponseProject, merging preserved Extra fields.

```go
func (v *SessionInfoResponseProject) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SessionInfoResponseProject, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type SessionInfoResponseProjectOrg` (struct)

```go
type SessionInfoResponseProjectOrg struct {
	// ID: Short, URL-friendly unique identifier for the organization.
	ID string `json:"id"`
	// Name: User-defined name for the organization.
	Name string `json:"name"`
	// Plan: Current subscription plan level.
	Plan string `json:"plan"`
}
```

SessionInfoResponseProjectOrg holds structured response data returned by the Composio API (id, name, plan).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Short, URL-friendly unique identifier for the organization.
- `Name` (`string`) — tag ``json:"name"``: Name: User-defined name for the organization.
- `Plan` (`string`) — tag ``json:"plan"``: Plan: Current subscription plan level.

#### `type SuccessResult` (struct)

```go
type SuccessResult struct {
	// Success: Indicates whether the operation succeeded.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SuccessResult holds a minimal success-flag response returned by the Composio API.

**Campos:**

- `Success` (`bool`) — tag ``json:"success"``: Success: Indicates whether the operation succeeded.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v SuccessResult) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SuccessResult, merging preserved Extra fields.

```go
func (v *SuccessResult) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SuccessResult, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type TagsFilter` (struct)

```go
type TagsFilter struct {
	// List, when non-empty and all object fields are empty, marshals as a flat
	// JSON array of tag names.
	List []string `json:"-"`
	// Enable requires matched tools to carry at least one listed tag (request shape).
	Enable []string `json:"enable,omitzero"`
	// Disable excludes tools carrying any listed tag (request shape).
	Disable []string `json:"disable,omitzero"`
	// Enabled lists enabled tags returned in session config responses.
	Enabled []string `json:"enabled,omitzero"`
	// Disabled lists disabled tags returned in session config responses.
	Disabled []string `json:"disabled,omitzero"`
	// RequireApproval pauses tool calls carrying any listed tag until approved.
	RequireApproval []string `json:"require_approval,omitzero"`
}
```

TagsFilter configures session-wide tool tag filters. It decodes and encodes
either a flat array of enabled tags or an object with enable, disable, and
require_approval lists.

**Campos:**

- `List` (`[]string`) — tag ``json:"-"``: List, when non-empty and all object fields are empty, marshals as a flat
- `Enable` (`[]string`) — tag ``json:"enable,omitzero"``: Enable requires matched tools to carry at least one listed tag (request shape).
- `Disable` (`[]string`) — tag ``json:"disable,omitzero"``: Disable excludes tools carrying any listed tag (request shape).
- `Enabled` (`[]string`) — tag ``json:"enabled,omitzero"``: Enabled lists enabled tags returned in session config responses.
- `Disabled` (`[]string`) — tag ``json:"disabled,omitzero"``: Disabled lists disabled tags returned in session config responses.
- `RequireApproval` (`[]string`) — tag ``json:"require_approval,omitzero"``: RequireApproval pauses tool calls carrying any listed tag until approved.

**Métodos:**

```go
func (f TagsFilter) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes f as a JSON array when List is set and object lists are
empty, or as a JSON object otherwise.

```go
func (f *TagsFilter) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON array, object, or null into f.

#### `type ToolErrorSource` (named)

```go
type ToolErrorSource string
```

ToolErrorSource identifies whether a logical tool execution failure came from
the Composio platform or from an upstream provider.

#### `type ToolExecuteRequest` (struct)

```go
type ToolExecuteRequest struct {
	// AllowTracing: Deprecated.
	AllowTracing *bool `json:"allow_tracing,omitzero"`
	// Arguments: Key-value pairs of arguments required by the tool (mutually exclusive with text).
	Arguments json.RawMessage `json:"arguments,omitzero"`
	// ConnectedAccountID: Unique identifier for the connected account to use for authentication.
	ConnectedAccountID string `json:"connected_account_id,omitzero"`
	// CustomAuthParams: Custom authentication parameters for tools that support parameterized authentication.
	CustomAuthParams *ToolExecuteRequestCustomAuthParams `json:"custom_auth_params,omitzero"`
	// CustomConnectionData: Custom connection data for tools that support custom connection data.
	CustomConnectionData *RouterProxyRequestCustomConnectionData `json:"custom_connection_data,omitzero"`
	// EntityID: Deprecated: please use user_id instead.
	EntityID string `json:"entity_id,omitzero"`
	// Text: Natural language description of the task to perform (mutually exclusive with arguments).
	Text string `json:"text,omitzero"`
	// UserID: User id for multi-user connected accounts (e.g. multiple users, organizations).
	UserID string `json:"user_id,omitzero"`
	// Version: Tool version to execute.
	Version string `json:"version,omitzero"`
}
```

ToolExecuteRequest carries JSON request parameters sent to the Composio API (allow_tracing, arguments, connected_account_id, custom_auth_params, and more).

**Campos:**

- `AllowTracing` (`*bool`) — tag ``json:"allow_tracing,omitzero"``: AllowTracing: Deprecated.
- `Arguments` (`json.RawMessage`) — tag ``json:"arguments,omitzero"``: Arguments: Key-value pairs of arguments required by the tool (mutually exclusive with text).
- `ConnectedAccountID` (`string`) — tag ``json:"connected_account_id,omitzero"``: ConnectedAccountID: Unique identifier for the connected account to use for authentication.
- `CustomAuthParams` (`*ToolExecuteRequestCustomAuthParams`) — tag ``json:"custom_auth_params,omitzero"``: CustomAuthParams: Custom authentication parameters for tools that support parameterized authentication.
- `CustomConnectionData` (`*RouterProxyRequestCustomConnectionData`) — tag ``json:"custom_connection_data,omitzero"``: CustomConnectionData: Custom connection data for tools that support custom connection data.
- `EntityID` (`string`) — tag ``json:"entity_id,omitzero"``: EntityID: Deprecated: please use user_id instead.
- `Text` (`string`) — tag ``json:"text,omitzero"``: Text: Natural language description of the task to perform (mutually exclusive with arguments).
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: User id for multi-user connected accounts (e.g. multiple users, organizations).
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Tool version to execute.

#### `type ToolExecuteRequestCustomAuthParams` (struct)

```go
type ToolExecuteRequestCustomAuthParams struct {
	// BaseURL: The base URL (root address) what you should use while making http requests to the connected account.
	BaseURL string `json:"base_url,omitzero"`
	// Body: The body to be sent to the endpoint for authentication.
	Body json.RawMessage `json:"body,omitzero"`
	// Parameters: Parameters stores the "parameters" field value.
	Parameters []ToolExecuteRequestParametersItem `json:"parameters,omitzero"`
}
```

ToolExecuteRequestCustomAuthParams carries JSON request parameters sent to the Composio API (base_url, body, parameters).

**Campos:**

- `BaseURL` (`string`) — tag ``json:"base_url,omitzero"``: BaseURL: The base URL (root address) what you should use while making http requests to the connected account.
- `Body` (`json.RawMessage`) — tag ``json:"body,omitzero"``: Body: The body to be sent to the endpoint for authentication.
- `Parameters` (`[]ToolExecuteRequestParametersItem`) — tag ``json:"parameters,omitzero"``: Parameters: Parameters stores the "parameters" field value.

#### `type ToolExecuteRequestParametersItem` (struct)

```go
type ToolExecuteRequestParametersItem struct {
	// In: The location of the parameter.
	In string `json:"in"`
	// Name: The name of the parameter.
	Name string `json:"name"`
	// Value: The value of the parameter.
	Value json.RawMessage `json:"value"`
}
```

ToolExecuteRequestParametersItem carries JSON request parameters sent to the Composio API (in, name, value).

**Campos:**

- `In` (`string`) — tag ``json:"in"``: In: The location of the parameter.
- `Name` (`string`) — tag ``json:"name"``: Name: The name of the parameter.
- `Value` (`json.RawMessage`) — tag ``json:"value"``: Value: The value of the parameter.

#### `type ToolExecuteResponse` (struct)

```go
type ToolExecuteResponse struct {
	// Data: Tool execution output data that varies based on the specific tool.
	Data json.RawMessage `json:"data"`
	// Error: Error message if the tool execution was not successful (null if successful).
	Error string `json:"error"`
	// LogID: Unique identifier for the execution log (useful for debugging and support).
	LogID string `json:"log_id,omitzero"`
	// SessionInfo: Optional session information for tools that return session context.
	SessionInfo json.RawMessage `json:"session_info,omitzero"`
	// Successful: Indicates if the tool execution was successful.
	Successful bool `json:"successful"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolExecuteResponse holds structured response data returned by the Composio API (data, error, log_id, session_info, and more).

**Campos:**

- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data: Tool execution output data that varies based on the specific tool.
- `Error` (`string`) — tag ``json:"error"``: Error: Error message if the tool execution was not successful (null if successful).
- `LogID` (`string`) — tag ``json:"log_id,omitzero"``: LogID: Unique identifier for the execution log (useful for debugging and support).
- `SessionInfo` (`json.RawMessage`) — tag ``json:"session_info,omitzero"``: SessionInfo: Optional session information for tools that return session context.
- `Successful` (`bool`) — tag ``json:"successful"``: Successful: Indicates if the tool execution was successful.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolExecuteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolExecuteResponse, merging preserved Extra fields.

```go
func (v *ToolExecuteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolExecuteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolExecutionError` (struct)

```go
type ToolExecutionError struct {
	// ToolSlug is the executed tool slug (for example, GMAIL_FETCH_EMAILS).
	ToolSlug string
	// LogID is the Composio execution log identifier for debugging.
	LogID string
	// Message is the sanitized error message reported by the execution.
	Message string
	// Source identifies whether the failure originated in Composio or in an
	// upstream third-party provider.
	Source ToolErrorSource
	// ProviderCode is the upstream provider error code when extracted from
	// structured error data.
	ProviderCode string
	// ProviderSubcode is the upstream provider error subcode when extracted from
	// structured error data.
	ProviderSubcode string
	// ProviderStatus is the upstream provider HTTP status code when reported.
	ProviderStatus int
	// Data holds the raw JSON data payload returned alongside the failure,
	// redacted of any request secrets and PII.
	Data json.RawMessage
}
```

ToolExecutionError represents a logical failure returned by Composio tool
execution endpoints with HTTP 200 and successful=false.

All text fields and [ToolExecutionError.Data] are scrubbed of request secrets
and PII before the error is returned, so downstream toolkit packages can
safely inspect ToolSlug, ProviderCode, ProviderSubcode, ProviderStatus,
Message, and Data to apply provider-specific classification.

**Campos:**

- `ToolSlug` (`string`): ToolSlug is the executed tool slug (for example, GMAIL_FETCH_EMAILS).
- `LogID` (`string`): LogID is the Composio execution log identifier for debugging.
- `Message` (`string`): Message is the sanitized error message reported by the execution.
- `Source` (`ToolErrorSource`): Source identifies whether the failure originated in Composio or in an
- `ProviderCode` (`string`): ProviderCode is the upstream provider error code when extracted from
- `ProviderSubcode` (`string`): ProviderSubcode is the upstream provider error subcode when extracted from
- `ProviderStatus` (`int`): ProviderStatus is the upstream provider HTTP status code when reported.
- `Data` (`json.RawMessage`): Data holds the raw JSON data payload returned alongside the failure,

**Métodos:**

```go
func (e *ToolExecutionError) Error() string
```

- **Retornos:** `string`

Error implements the error interface with bounded length and without exposing
credentials.

```go
func (e *ToolExecutionError) Is(target error) bool
```

- **Parâmetros:** `target error`
- **Retornos:** `bool`

Is reports whether target matches [ErrToolExecution], or [ErrProviderError]
when the error originated in an upstream provider.

```go
func (e *ToolExecutionError) IsProviderError() bool
```

- **Retornos:** `bool`

IsProviderError reports whether e originated in an upstream third-party
provider rather than the Composio platform.

#### `type ToolInputRequest` (struct)

```go
type ToolInputRequest struct {
	// CustomDescription: Custom description of the tool to help guide the LLM in generating more accurate inputs.
	CustomDescription string `json:"custom_description,omitzero"`
	// SystemPrompt: System prompt to control and guide the behavior of the LLM when generating inputs.
	SystemPrompt string `json:"system_prompt,omitzero"`
	// Text: Natural language description of what you want to accomplish with this tool.
	Text string `json:"text"`
	// Version: Tool version to use when generating inputs.
	Version string `json:"version,omitzero"`
}
```

ToolInputRequest carries JSON request parameters sent to the Composio API (custom_description, system_prompt, text, version).

**Campos:**

- `CustomDescription` (`string`) — tag ``json:"custom_description,omitzero"``: CustomDescription: Custom description of the tool to help guide the LLM in generating more accurate inputs.
- `SystemPrompt` (`string`) — tag ``json:"system_prompt,omitzero"``: SystemPrompt: System prompt to control and guide the behavior of the LLM when generating inputs.
- `Text` (`string`) — tag ``json:"text"``: Text: Natural language description of what you want to accomplish with this tool.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Tool version to use when generating inputs.

#### `type ToolInputResponse` (struct)

```go
type ToolInputResponse struct {
	// Arguments: Key-value pairs of arguments required by the tool to accomplish the described task.
	Arguments json.RawMessage `json:"arguments,omitzero"`
	// Error: Error message if the arguments could not be generated (null if successful).
	Error string `json:"error,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolInputResponse holds structured response data returned by the Composio API (arguments, error).

**Campos:**

- `Arguments` (`json.RawMessage`) — tag ``json:"arguments,omitzero"``: Arguments: Key-value pairs of arguments required by the tool to accomplish the described task.
- `Error` (`string`) — tag ``json:"error,omitzero"``: Error: Error message if the arguments could not be generated (null if successful).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolInputResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolInputResponse, merging preserved Extra fields.

```go
func (v *ToolInputResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolInputResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolListOptions` (struct)

```go
type ToolListOptions struct {
	// ToolkitSlug sets the "toolkit_slug" query parameter.
	ToolkitSlug string
	// ToolSlugs sets the "tool_slugs" query parameter.
	ToolSlugs string
	// AuthConfigIDs sets the "auth_config_ids" query parameter.
	AuthConfigIDs string
	// Important sets the "important" query parameter.
	Important string
	// Tags sets the "tags" query parameter.
	Tags []string
	// Scopes sets the "scopes" query parameter.
	Scopes []string
	// Query sets the "query" query parameter.
	Query string
	// Search sets the "search" query parameter.
	Search string
	// IncludeDeprecated sets the "include_deprecated" query parameter.
	IncludeDeprecated *bool
	// IncludePricing sets the "include_pricing" query parameter.
	IncludePricing *bool
	// ToolkitVersions sets the "toolkit_versions" query parameter.
	ToolkitVersions string
	// UserID sets the "user_id" query parameter.
	UserID string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

ToolListOptions holds URL query filters for [ToolsService.List].

**Campos:**

- `ToolkitSlug` (`string`): ToolkitSlug sets the "toolkit_slug" query parameter.
- `ToolSlugs` (`string`): ToolSlugs sets the "tool_slugs" query parameter.
- `AuthConfigIDs` (`string`): AuthConfigIDs sets the "auth_config_ids" query parameter.
- `Important` (`string`): Important sets the "important" query parameter.
- `Tags` (`[]string`): Tags sets the "tags" query parameter.
- `Scopes` (`[]string`): Scopes sets the "scopes" query parameter.
- `Query` (`string`): Query sets the "query" query parameter.
- `Search` (`string`): Search sets the "search" query parameter.
- `IncludeDeprecated` (`*bool`): IncludeDeprecated sets the "include_deprecated" query parameter.
- `IncludePricing` (`*bool`): IncludePricing sets the "include_pricing" query parameter.
- `ToolkitVersions` (`string`): ToolkitVersions sets the "toolkit_versions" query parameter.
- `UserID` (`string`): UserID sets the "user_id" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type ToolOptions` (struct)

```go
type ToolOptions struct {
	// IncludePricing sets the "include_pricing" query parameter.
	IncludePricing *bool
	// Version sets the "version" query parameter.
	Version string
	// ToolkitVersions sets the "toolkit_versions" query parameter.
	ToolkitVersions string
}
```

ToolOptions holds URL query filters for [ToolsService.Get].

**Campos:**

- `IncludePricing` (`*bool`): IncludePricing sets the "include_pricing" query parameter.
- `Version` (`string`): Version sets the "version" query parameter.
- `ToolkitVersions` (`string`): ToolkitVersions sets the "toolkit_versions" query parameter.

#### `type ToolProxyRequest` (struct)

```go
type ToolProxyRequest struct {
	// BinaryBody: Binary body to send.
	BinaryBody *RouterProxyRequestBinaryBody `json:"binary_body,omitzero"`
	// Body: The request body (for POST, PUT, and PATCH requests).
	Body json.RawMessage `json:"body,omitzero"`
	// ConnectedAccountID: The ID of the connected account to use for authentication (if not provided, will use the default account for the project).
	ConnectedAccountID string `json:"connected_account_id,omitzero"`
	// CustomConnectionData: CustomConnectionData stores the "custom_connection_data" field value.
	CustomConnectionData *RouterProxyRequestCustomConnectionData `json:"custom_connection_data,omitzero"`
	// Endpoint: The API endpoint to call (absolute URL or path relative to base URL of the connected account).
	Endpoint string `json:"endpoint"`
	// Method: The HTTP method to use for the request.
	Method string `json:"method"`
	// Parameters: Additional HTTP headers or query parameters to include in the request.
	Parameters []RouterProxyRequestParametersItem `json:"parameters,omitzero"`
	// UserID: The user id (entity id) acting on connected_account_id.
	UserID string `json:"user_id,omitzero"`
}
```

ToolProxyRequest carries JSON request parameters sent to the Composio API (binary_body, body, connected_account_id, custom_connection_data, and more).

**Campos:**

- `BinaryBody` (`*RouterProxyRequestBinaryBody`) — tag ``json:"binary_body,omitzero"``: BinaryBody: Binary body to send.
- `Body` (`json.RawMessage`) — tag ``json:"body,omitzero"``: Body: The request body (for POST, PUT, and PATCH requests).
- `ConnectedAccountID` (`string`) — tag ``json:"connected_account_id,omitzero"``: ConnectedAccountID: The ID of the connected account to use for authentication (if not provided, will use the default account for the project).
- `CustomConnectionData` (`*RouterProxyRequestCustomConnectionData`) — tag ``json:"custom_connection_data,omitzero"``: CustomConnectionData: CustomConnectionData stores the "custom_connection_data" field value.
- `Endpoint` (`string`) — tag ``json:"endpoint"``: Endpoint: The API endpoint to call (absolute URL or path relative to base URL of the connected account).
- `Method` (`string`) — tag ``json:"method"``: Method: The HTTP method to use for the request.
- `Parameters` (`[]RouterProxyRequestParametersItem`) — tag ``json:"parameters,omitzero"``: Parameters: Additional HTTP headers or query parameters to include in the request.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user id (entity id) acting on connected_account_id.

#### `type ToolProxyResponse` (struct)

```go
type ToolProxyResponse struct {
	// BinaryData: Binary body response data.
	BinaryData *RouterProxyResponseBinaryData `json:"binary_data,omitzero"`
	// Data: The response data returned from the proxied API.
	Data json.RawMessage `json:"data,omitzero"`
	// Headers: The HTTP headers returned from the proxied API.
	Headers json.RawMessage `json:"headers,omitzero"`
	// Status: The HTTP status code returned from the proxied API.
	Status float64 `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolProxyResponse holds structured response data returned by the Composio API (binary_data, data, headers, status).

**Campos:**

- `BinaryData` (`*RouterProxyResponseBinaryData`) — tag ``json:"binary_data,omitzero"``: BinaryData: Binary body response data.
- `Data` (`json.RawMessage`) — tag ``json:"data,omitzero"``: Data: The response data returned from the proxied API.
- `Headers` (`json.RawMessage`) — tag ``json:"headers,omitzero"``: Headers: The HTTP headers returned from the proxied API.
- `Status` (`float64`) — tag ``json:"status"``: Status: The HTTP status code returned from the proxied API.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolProxyResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolProxyResponse, merging preserved Extra fields.

```go
func (v *ToolProxyResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolProxyResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolRouterService` (struct)

```go
type ToolRouterService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ToolRouterService exposes Composio Platform API v3.1 endpoints for ToolRouter.

**Métodos:**

```go
func (s *ToolRouterService) AttachSession(ctx context.Context, sessionID string, in RouterAttachRequest) (RouterSession, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `in RouterAttachRequest`
- **Retornos:** `RouterSession`, `*Response`, `error`

AttachSession calls POST /api/v3.1/tool_router/session/{session_id}/attach.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) ConfigHistory(ctx context.Context, sessionID string, opts *RouterHistoryOptions) (Page[RouterHistoryItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `opts *RouterHistoryOptions`
- **Retornos:** `Page[RouterHistoryItem]`, `*Response`, `error`

ConfigHistory calls GET /api/v3.1/tool_router/session/{session_id}/config_history.

```go
func (s *ToolRouterService) CreateSession(ctx context.Context, in RouterSessionCreateRequest) (RouterSession, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RouterSessionCreateRequest`
- **Retornos:** `RouterSession`, `*Response`, `error`

CreateSession calls POST /api/v3.1/tool_router/session.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) CreateSessionConfig(ctx context.Context, in SessionConfigCreateRequest) (SessionConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SessionConfigCreateRequest`
- **Retornos:** `SessionConfig`, `*Response`, `error`

CreateSessionConfig calls POST /api/v3.1/session_configs.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) DeleteMountItem(ctx context.Context, sessionID string, mountID string, in MountDeleteRequest) (MountDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `mountID string`, `in MountDeleteRequest`
- **Retornos:** `MountDeleteResponse`, `*Response`, `error`

DeleteMountItem calls POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/delete.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) DeleteSession(ctx context.Context, sessionID string) (RouterSessionDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`
- **Retornos:** `RouterSessionDeleteResponse`, `*Response`, `error`

DeleteSession calls DELETE /api/v3.1/tool_router/session/{session_id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) Execute(ctx context.Context, sessionID string, in RouterExecuteRequest) (RouterExecuteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `in RouterExecuteRequest`
- **Retornos:** `RouterExecuteResponse`, `*Response`, `error`

Execute calls POST /api/v3.1/tool_router/session/{session_id}/execute.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) ExecuteMeta(ctx context.Context, sessionID string, in RouterExecuteMetaRequest) (RouterExecuteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `in RouterExecuteMetaRequest`
- **Retornos:** `RouterExecuteResponse`, `*Response`, `error`

ExecuteMeta calls POST /api/v3.1/tool_router/session/{session_id}/execute_meta.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) GetSession(ctx context.Context, sessionID string) (RouterSession, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`
- **Retornos:** `RouterSession`, `*Response`, `error`

GetSession calls GET /api/v3.1/tool_router/session/{session_id}.

```go
func (s *ToolRouterService) GetSessionConfig(ctx context.Context, sessionConfigID string) (SessionConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionConfigID string`
- **Retornos:** `SessionConfig`, `*Response`, `error`

GetSessionConfig calls GET /api/v3.1/session_configs/{session_config_id}.

```go
func (s *ToolRouterService) LinkAccount(ctx context.Context, sessionID string, in RouterLinkRequest) (RouterLinkResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `in RouterLinkRequest`
- **Retornos:** `RouterLinkResponse`, `*Response`, `error`

LinkAccount calls POST /api/v3.1/tool_router/session/{session_id}/link.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) ListMountItems(ctx context.Context, sessionID string, mountID string, opts *MountItemListOptions) (MountItemListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `mountID string`, `opts *MountItemListOptions`
- **Retornos:** `MountItemListResponse`, `*Response`, `error`

ListMountItems calls GET /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/items.

```go
func (s *ToolRouterService) ListSessionConfigs(ctx context.Context, opts *SessionConfigListOptions) (SessionConfigListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *SessionConfigListOptions`
- **Retornos:** `SessionConfigListResponse`, `*Response`, `error`

ListSessionConfigs calls GET /api/v3.1/session_configs.

```go
func (s *ToolRouterService) ListToolkits(ctx context.Context, sessionID string, opts *RouterToolkitListOptions) (Page[RouterToolkit], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `opts *RouterToolkitListOptions`
- **Retornos:** `Page[RouterToolkit]`, `*Response`, `error`

ListToolkits calls GET /api/v3.1/tool_router/session/{session_id}/toolkits.

```go
func (s *ToolRouterService) ListTools(ctx context.Context, sessionID string, opts *RouterToolListOptions) (Page[RouterTool], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `opts *RouterToolListOptions`
- **Retornos:** `Page[RouterTool]`, `*Response`, `error`

ListTools calls GET /api/v3.1/tool_router/session/{session_id}/tools.

```go
func (s *ToolRouterService) MountDownloadURL(ctx context.Context, sessionID string, mountID string, in MountDownloadRequest) (MountDownloadResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `mountID string`, `in MountDownloadRequest`
- **Retornos:** `MountDownloadResponse`, `*Response`, `error`

MountDownloadURL calls POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/download_url.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) MountUploadURL(ctx context.Context, sessionID string, mountID string, in MountUploadRequest) (MountUploadResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `mountID string`, `in MountUploadRequest`
- **Retornos:** `MountUploadResponse`, `*Response`, `error`

MountUploadURL calls POST /api/v3.1/tool_router/session/{session_id}/mounts/{mount_id}/upload_url.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) ProxyExecute(ctx context.Context, sessionID string, in RouterProxyRequest) (RouterProxyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `in RouterProxyRequest`
- **Retornos:** `RouterProxyResponse`, `*Response`, `error`

ProxyExecute calls POST /api/v3.1/tool_router/session/{session_id}/proxy_execute.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) SearchTools(ctx context.Context, sessionID string, in RouterSearchRequest) (RouterSearchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `in RouterSearchRequest`
- **Retornos:** `RouterSearchResponse`, `*Response`, `error`

SearchTools calls POST /api/v3.1/tool_router/session/{session_id}/search.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) UpdateSession(ctx context.Context, sessionID string, in RouterSessionUpdateRequest) (RouterSession, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionID string`, `in RouterSessionUpdateRequest`
- **Retornos:** `RouterSession`, `*Response`, `error`

UpdateSession calls PATCH /api/v3.1/tool_router/session/{session_id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolRouterService) UpdateSessionConfig(ctx context.Context, sessionConfigID string, in SessionConfigUpdateRequest) (SessionConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `sessionConfigID string`, `in SessionConfigUpdateRequest`
- **Retornos:** `SessionConfig`, `*Response`, `error`

UpdateSessionConfig calls PATCH /api/v3.1/session_configs/{session_config_id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

#### `type ToolScopesRequest` (struct)

```go
type ToolScopesRequest struct {
	// Tools: Tool slugs to resolve scopes for.
	Tools []string `json:"tools"`
	// Version: Toolkit version to resolve scopes against for the requested toolkit.
	Version string `json:"version,omitzero"`
}
```

ToolScopesRequest carries JSON request parameters sent to the Composio API (tools, version).

**Campos:**

- `Tools` (`[]string`) — tag ``json:"tools"``: Tools: Tool slugs to resolve scopes for.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Toolkit version to resolve scopes against for the requested toolkit.

**Métodos:**

```go
func (v ToolScopesRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolScopesRequest ensuring required Tools never
serializes as JSON null without mutating the caller's value.

#### `type ToolScopesResponse` (struct)

```go
type ToolScopesResponse struct {
	// PerToolRequirements: Per-tool structured scope requirements.
	PerToolRequirements []ToolScopesResponsePerToolRequirementsItem `json:"per_tool_requirements"`
	// ScopesRequired: A combined list of all unique scopes required by the specified tools.
	ScopesRequired []string `json:"scopes_required"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolScopesResponse holds structured response data returned by the Composio API (per_tool_requirements, scopes_required).

**Campos:**

- `PerToolRequirements` (`[]ToolScopesResponsePerToolRequirementsItem`) — tag ``json:"per_tool_requirements"``: PerToolRequirements: Per-tool structured scope requirements.
- `ScopesRequired` (`[]string`) — tag ``json:"scopes_required"``: ScopesRequired: A combined list of all unique scopes required by the specified tools.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolScopesResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolScopesResponse, merging preserved Extra fields.

```go
func (v *ToolScopesResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolScopesResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolScopesResponsePerToolRequirementsItem` (struct)

```go
type ToolScopesResponsePerToolRequirementsItem struct {
	// ScopeRequirements: ScopeRequirements stores the "scope_requirements" field value.
	ScopeRequirements *RouterToolScopeRequirements `json:"scope_requirements"`
	// Tool: Tool stores the "tool" field value.
	Tool string `json:"tool"`
}
```

ToolScopesResponsePerToolRequirementsItem holds structured response data returned by the Composio API (scope_requirements, tool).

**Campos:**

- `ScopeRequirements` (`*RouterToolScopeRequirements`) — tag ``json:"scope_requirements"``: ScopeRequirements: ScopeRequirements stores the "scope_requirements" field value.
- `Tool` (`string`) — tag ``json:"tool"``: Tool: Tool stores the "tool" field value.

#### `type ToolSummary` (struct)

```go
type ToolSummary struct {
	// AvailableVersions: List of all available versions for this tool.
	AvailableVersions []string `json:"available_versions"`
	// Deprecated: Deprecated stores the "deprecated" field value.
	Deprecated *RouterToolDeprecated `json:"deprecated"`
	// Description: Detailed explanation of the tool's functionality and purpose.
	Description string `json:"description"`
	// HumanDescription: Human-friendly description of the tool, if available.
	HumanDescription string `json:"human_description,omitzero"`
	// InputParameters: Schema definition of required input parameters for the tool.
	InputParameters json.RawMessage `json:"input_parameters"`
	// Instant: Present only when the tool supports an Instant account and its selected toolkit version is the latest.
	Instant *ToolSummaryInstant `json:"instant,omitzero"`
	// IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
	IsDeprecated bool `json:"is_deprecated"`
	// Name: Human-readable display name of the tool.
	Name string `json:"name"`
	// NoAuth: Indicates if the tool can be used without authentication.
	NoAuth bool `json:"no_auth"`
	// OutputParameters: Schema definition of return values from the tool.
	OutputParameters json.RawMessage `json:"output_parameters"`
	// ScopeRequirements: Structured scope requirements for the tool.
	ScopeRequirements *RouterToolScopeRequirements `json:"scope_requirements"`
	// Scopes: List of scopes associated with the tool.
	Scopes []string `json:"scopes"`
	// Slug: Unique identifier for the tool.
	Slug string `json:"slug"`
	// Tags: List of tags associated with the tool for categorization and filtering.
	Tags []string `json:"tags"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *RouterToolToolkit `json:"toolkit"`
	// Version: Current version of the tool.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolSummary holds structured response data returned by the Composio API (available_versions, deprecated, description, human_description, and more).

**Campos:**

- `AvailableVersions` (`[]string`) — tag ``json:"available_versions"``: AvailableVersions: List of all available versions for this tool.
- `Deprecated` (`*RouterToolDeprecated`) — tag ``json:"deprecated"``: Deprecated: Deprecated stores the "deprecated" field value.
- `Description` (`string`) — tag ``json:"description"``: Description: Detailed explanation of the tool's functionality and purpose.
- `HumanDescription` (`string`) — tag ``json:"human_description,omitzero"``: HumanDescription: Human-friendly description of the tool, if available.
- `InputParameters` (`json.RawMessage`) — tag ``json:"input_parameters"``: InputParameters: Schema definition of required input parameters for the tool.
- `Instant` (`*ToolSummaryInstant`) — tag ``json:"instant,omitzero"``: Instant: Present only when the tool supports an Instant account and its selected toolkit version is the latest.
- `IsDeprecated` (`bool`) — tag ``json:"is_deprecated"``: IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable display name of the tool.
- `NoAuth` (`bool`) — tag ``json:"no_auth"``: NoAuth: Indicates if the tool can be used without authentication.
- `OutputParameters` (`json.RawMessage`) — tag ``json:"output_parameters"``: OutputParameters: Schema definition of return values from the tool.
- `ScopeRequirements` (`*RouterToolScopeRequirements`) — tag ``json:"scope_requirements"``: ScopeRequirements: Structured scope requirements for the tool.
- `Scopes` (`[]string`) — tag ``json:"scopes"``: Scopes: List of scopes associated with the tool.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Unique identifier for the tool.
- `Tags` (`[]string`) — tag ``json:"tags"``: Tags: List of tags associated with the tool for categorization and filtering.
- `Toolkit` (`*RouterToolToolkit`) — tag ``json:"toolkit"``: Toolkit: Toolkit stores the "toolkit" field value.
- `Version` (`string`) — tag ``json:"version"``: Version: Current version of the tool.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolSummary, merging preserved Extra fields.

```go
func (v *ToolSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolSummary, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolSummaryInstant` (struct)

```go
type ToolSummaryInstant struct {
	// Price: Published pricing for the tool.
	Price *RouterSearchResponsePricesEntry `json:"price,omitzero"`
	// Supported: Supported stores the "supported" field value.
	Supported bool `json:"supported"`
}
```

ToolSummaryInstant holds structured response data returned by the Composio API (price, supported).

**Campos:**

- `Price` (`*RouterSearchResponsePricesEntry`) — tag ``json:"price,omitzero"``: Price: Published pricing for the tool.
- `Supported` (`bool`) — tag ``json:"supported"``: Supported: Supported stores the "supported" field value.

#### `type Toolkit` (struct)

```go
type Toolkit struct {
	// Access: Custom toolkits only.
	Access string `json:"access,omitzero"`
	// AuthConfigDetails: Complete authentication configuration details for each supported auth method.
	AuthConfigDetails []ToolkitAuthConfigDetailsItem `json:"auth_config_details,omitzero"`
	// AuthGuideURL: URL to a guide page with authentication setup instructions for this toolkit.
	AuthGuideURL string `json:"auth_guide_url,omitzero"`
	// BaseURL: If evaluation of base URL needs some connection info (like shopify), please create the connection and get the base URL from there.
	BaseURL string `json:"base_url,omitzero"`
	// ComposioManagedAuth: One entry per Composio-managed app, the default first, each with its supported OAuth scope ceiling.
	ComposioManagedAuth []ToolkitComposioManagedAuthItem `json:"composio_managed_auth"`
	// ComposioManagedAuthSchemes: List of authentication methods that Composio manages for this toolkit.
	ComposioManagedAuthSchemes []string `json:"composio_managed_auth_schemes,omitzero"`
	// Deprecated: Deprecated stores the "deprecated" field value.
	Deprecated *ToolkitDeprecated `json:"deprecated"`
	// DocsURL: The provider's own documentation URL for this toolkit, or null when it has none.
	DocsURL string `json:"docs_url"`
	// Enabled: Indicates if this toolkit is currently enabled and available for use.
	Enabled bool `json:"enabled"`
	// GetCurrentUserEndpoint: Endpoint to get the current user.
	GetCurrentUserEndpoint string `json:"get_current_user_endpoint,omitzero"`
	// GetCurrentUserEndpointMethod: HTTP method to use when calling the get current user endpoint (e.g., GET, POST).
	GetCurrentUserEndpointMethod string `json:"get_current_user_endpoint_method,omitzero"`
	// Instant: Present when the latest version of this toolkit supports Instant accounts.
	Instant *ToolkitSummaryInstant `json:"instant,omitzero"`
	// IsLocalToolkit: DEPRECATED: This field is no longer meaningful and will always return false.
	IsLocalToolkit bool `json:"is_local_toolkit"`
	// Meta: Comprehensive metadata for the toolkit including dates, descriptions, and statistics.
	Meta *ToolkitMeta `json:"meta"`
	// Name: Human-readable name of the toolkit.
	Name string `json:"name"`
	// Slug: URL-friendly unique identifier for the toolkit.
	Slug string `json:"slug"`
	// ToolkitType: How the toolkit is implemented: "api" for an API integration, "mcp" for an MCP server.
	ToolkitType string `json:"toolkit_type"`
	// Type: Toolkit provenance: "native" for Composio-managed toolkits, "custom" for a project-registered custom (MCP) toolkit.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Toolkit holds structured response data returned by the Composio API (access, auth_config_details, auth_guide_url, base_url, and more).

**Campos:**

- `Access` (`string`) — tag ``json:"access,omitzero"``: Access: Custom toolkits only.
- `AuthConfigDetails` (`[]ToolkitAuthConfigDetailsItem`) — tag ``json:"auth_config_details,omitzero"``: AuthConfigDetails: Complete authentication configuration details for each supported auth method.
- `AuthGuideURL` (`string`) — tag ``json:"auth_guide_url,omitzero"``: AuthGuideURL: URL to a guide page with authentication setup instructions for this toolkit.
- `BaseURL` (`string`) — tag ``json:"base_url,omitzero"``: BaseURL: If evaluation of base URL needs some connection info (like shopify), please create the connection and get the base URL from there.
- `ComposioManagedAuth` (`[]ToolkitComposioManagedAuthItem`) — tag ``json:"composio_managed_auth"``: ComposioManagedAuth: One entry per Composio-managed app, the default first, each with its supported OAuth scope ceiling.
- `ComposioManagedAuthSchemes` (`[]string`) — tag ``json:"composio_managed_auth_schemes,omitzero"``: ComposioManagedAuthSchemes: List of authentication methods that Composio manages for this toolkit.
- `Deprecated` (`*ToolkitDeprecated`) — tag ``json:"deprecated"``: Deprecated: Deprecated stores the "deprecated" field value.
- `DocsURL` (`string`) — tag ``json:"docs_url"``: DocsURL: The provider's own documentation URL for this toolkit, or null when it has none.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled: Indicates if this toolkit is currently enabled and available for use.
- `GetCurrentUserEndpoint` (`string`) — tag ``json:"get_current_user_endpoint,omitzero"``: GetCurrentUserEndpoint: Endpoint to get the current user.
- `GetCurrentUserEndpointMethod` (`string`) — tag ``json:"get_current_user_endpoint_method,omitzero"``: GetCurrentUserEndpointMethod: HTTP method to use when calling the get current user endpoint (e.g., GET, POST).
- `Instant` (`*ToolkitSummaryInstant`) — tag ``json:"instant,omitzero"``: Instant: Present when the latest version of this toolkit supports Instant accounts.
- `IsLocalToolkit` (`bool`) — tag ``json:"is_local_toolkit"``: IsLocalToolkit: DEPRECATED: This field is no longer meaningful and will always return false.
- `Meta` (`*ToolkitMeta`) — tag ``json:"meta"``: Meta: Comprehensive metadata for the toolkit including dates, descriptions, and statistics.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable name of the toolkit.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: URL-friendly unique identifier for the toolkit.
- `ToolkitType` (`string`) — tag ``json:"toolkit_type"``: ToolkitType: How the toolkit is implemented: "api" for an API integration, "mcp" for an MCP server.
- `Type` (`string`) — tag ``json:"type"``: Type: Toolkit provenance: "native" for Composio-managed toolkits, "custom" for a project-registered custom (MCP) toolkit.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v Toolkit) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Toolkit, merging preserved Extra fields.

```go
func (v *Toolkit) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Toolkit, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolkitAuthConfigDetailsItem` (struct)

```go
type ToolkitAuthConfigDetailsItem struct {
	// AllScopes: Every scope in this auth scheme's scope catalog.
	AllScopes []string `json:"all_scopes"`
	// AuthHintURL: URL to a page where users can obtain or configure credentials for this authentication method.
	AuthHintURL string `json:"auth_hint_url,omitzero"`
	// DeprecatedAuthProviderDetails: Authentication URL fields for OAuth 2.0 and OAuth 1.0. We don't recommend using this field for authentication and might break post Aug 31 2025.
	DeprecatedAuthProviderDetails *ToolkitProviderDetails `json:"deprecated_auth_provider_details,omitzero"`
	// Fields: Field groups required for different authentication stages.
	Fields *ToolkitAuthConfigDetailsItemFields `json:"fields"`
	// IsConnectionRevokeSupported: Whether a connection made with this authentication method can be revoked at the provider.
	IsConnectionRevokeSupported bool `json:"is_connection_revoke_supported"`
	// Mode: The type of authentication mode (e.g., OAUTH2, BASIC, API_KEY).
	Mode string `json:"mode"`
	// Name: Display name for this authentication method.
	Name string `json:"name"`
	// Proxy: Configuration for proxying authentication requests to external services.
	Proxy *ToolkitAuthConfigDetailsItemProxy `json:"proxy,omitzero"`
	// RequiredScopes: OAuth scopes that are always requested for this authentication method regardless of the tool-specific scopes selected, such as token-refresh.
	RequiredScopes []string `json:"required_scopes"`
}
```

ToolkitAuthConfigDetailsItem holds structured response data returned by the Composio API (all_scopes, auth_hint_url, deprecated_auth_provider_details, fields, and more).

**Campos:**

- `AllScopes` (`[]string`) — tag ``json:"all_scopes"``: AllScopes: Every scope in this auth scheme's scope catalog.
- `AuthHintURL` (`string`) — tag ``json:"auth_hint_url,omitzero"``: AuthHintURL: URL to a page where users can obtain or configure credentials for this authentication method.
- `DeprecatedAuthProviderDetails` (`*ToolkitProviderDetails`) — tag ``json:"deprecated_auth_provider_details,omitzero"``: DeprecatedAuthProviderDetails: Authentication URL fields for OAuth 2.0 and OAuth 1.0. We don't recommend using this field for authentication and might break post Aug 31 2025.
- `Fields` (`*ToolkitAuthConfigDetailsItemFields`) — tag ``json:"fields"``: Fields: Field groups required for different authentication stages.
- `IsConnectionRevokeSupported` (`bool`) — tag ``json:"is_connection_revoke_supported"``: IsConnectionRevokeSupported: Whether a connection made with this authentication method can be revoked at the provider.
- `Mode` (`string`) — tag ``json:"mode"``: Mode: The type of authentication mode (e.g., OAUTH2, BASIC, API_KEY).
- `Name` (`string`) — tag ``json:"name"``: Name: Display name for this authentication method.
- `Proxy` (`*ToolkitAuthConfigDetailsItemProxy`) — tag ``json:"proxy,omitzero"``: Proxy: Configuration for proxying authentication requests to external services.
- `RequiredScopes` (`[]string`) — tag ``json:"required_scopes"``: RequiredScopes: OAuth scopes that are always requested for this authentication method regardless of the tool-specific scopes selected, such as token-refresh.

#### `type ToolkitAuthConfigDetailsItemFields` (struct)

```go
type ToolkitAuthConfigDetailsItemFields struct {
	// AuthConfigCreation: Form fields needed when creating an authentication configuration.
	AuthConfigCreation *ToolkitConfigCreation `json:"auth_config_creation"`
	// ConnectedAccountInitiation: Form fields needed when connecting a user account with this authentication method.
	ConnectedAccountInitiation *ToolkitConfigCreation `json:"connected_account_initiation"`
}
```

ToolkitAuthConfigDetailsItemFields holds structured response data returned by the Composio API (auth_config_creation, connected_account_initiation).

**Campos:**

- `AuthConfigCreation` (`*ToolkitConfigCreation`) — tag ``json:"auth_config_creation"``: AuthConfigCreation: Form fields needed when creating an authentication configuration.
- `ConnectedAccountInitiation` (`*ToolkitConfigCreation`) — tag ``json:"connected_account_initiation"``: ConnectedAccountInitiation: Form fields needed when connecting a user account with this authentication method.

#### `type ToolkitAuthConfigDetailsItemProxy` (struct)

```go
type ToolkitAuthConfigDetailsItemProxy struct {
	// BaseURL: URL to which authentication requests will be proxied.
	BaseURL string `json:"base_url"`
}
```

ToolkitAuthConfigDetailsItemProxy holds structured response data returned by the Composio API (base_url).

**Campos:**

- `BaseURL` (`string`) — tag ``json:"base_url"``: BaseURL: URL to which authentication requests will be proxied.

#### `type ToolkitChangelogOptions` (struct)

```go
type ToolkitChangelogOptions struct {
	// UserID sets the "user_id" query parameter.
	UserID string
}
```

ToolkitChangelogOptions holds URL query filters for [ToolkitsService.Changelog].

**Campos:**

- `UserID` (`string`): UserID sets the "user_id" query parameter.

#### `type ToolkitChangelogResponse` (struct)

```go
type ToolkitChangelogResponse struct {
	// Items: List of toolkits with their changelogs.
	Items []ToolkitChangelogResponseItemsItem `json:"items"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolkitChangelogResponse holds structured response data returned by the Composio API (items).

**Campos:**

- `Items` (`[]ToolkitChangelogResponseItemsItem`) — tag ``json:"items"``: Items: List of toolkits with their changelogs.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolkitChangelogResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolkitChangelogResponse, merging preserved Extra fields.

```go
func (v *ToolkitChangelogResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolkitChangelogResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolkitChangelogResponseItemsItem` (struct)

```go
type ToolkitChangelogResponseItemsItem struct {
	// DisplayName: Toolkit display name.
	DisplayName string `json:"display_name"`
	// Name: Toolkit name.
	Name string `json:"name"`
	// Slug: Toolkit slug.
	Slug string `json:"slug"`
	// Versions: Array of version changelogs.
	Versions []ToolkitChangelogResponseVersionsItem `json:"versions"`
}
```

ToolkitChangelogResponseItemsItem holds structured response data returned by the Composio API (display_name, name, slug, versions).

**Campos:**

- `DisplayName` (`string`) — tag ``json:"display_name"``: DisplayName: Toolkit display name.
- `Name` (`string`) — tag ``json:"name"``: Name: Toolkit name.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Toolkit slug.
- `Versions` (`[]ToolkitChangelogResponseVersionsItem`) — tag ``json:"versions"``: Versions: Array of version changelogs.

#### `type ToolkitChangelogResponseVersionsItem` (struct)

```go
type ToolkitChangelogResponseVersionsItem struct {
	// Changelog: Changelog for this version.
	Changelog string `json:"changelog"`
	// Version: Version identifier.
	Version string `json:"version"`
}
```

ToolkitChangelogResponseVersionsItem holds structured response data returned by the Composio API (changelog, version).

**Campos:**

- `Changelog` (`string`) — tag ``json:"changelog"``: Changelog: Changelog for this version.
- `Version` (`string`) — tag ``json:"version"``: Version: Version identifier.

#### `type ToolkitComposioManagedAuthItem` (struct)

```go
type ToolkitComposioManagedAuthItem struct {
	// IsDefault: Whether this is the toolkit's default Composio-managed app.
	IsDefault bool `json:"is_default"`
	// ManagedAppID: Unique id of this Composio-managed app.
	ManagedAppID string `json:"managed_app_id"`
	// Mode: Authentication mode for the Composio-managed auth config.
	Mode string `json:"mode"`
	// Scopes: OAuth scopes available in the Composio-managed auth config for this auth mode.
	Scopes *ToolkitComposioManagedAuthItemScopes `json:"scopes"`
	// UserScopes: OAuth user scopes available in the Composio-managed auth config for this auth mode.
	UserScopes *ToolkitComposioManagedAuthItemScopes `json:"user_scopes,omitzero"`
}
```

ToolkitComposioManagedAuthItem holds structured response data returned by the Composio API (is_default, managed_app_id, mode, scopes, and more).

**Campos:**

- `IsDefault` (`bool`) — tag ``json:"is_default"``: IsDefault: Whether this is the toolkit's default Composio-managed app.
- `ManagedAppID` (`string`) — tag ``json:"managed_app_id"``: ManagedAppID: Unique id of this Composio-managed app.
- `Mode` (`string`) — tag ``json:"mode"``: Mode: Authentication mode for the Composio-managed auth config.
- `Scopes` (`*ToolkitComposioManagedAuthItemScopes`) — tag ``json:"scopes"``: Scopes: OAuth scopes available in the Composio-managed auth config for this auth mode.
- `UserScopes` (`*ToolkitComposioManagedAuthItemScopes`) — tag ``json:"user_scopes,omitzero"``: UserScopes: OAuth user scopes available in the Composio-managed auth config for this auth mode.

#### `type ToolkitComposioManagedAuthItemScopes` (struct)

```go
type ToolkitComposioManagedAuthItemScopes struct {
	// Available: Available OAuth scopes.
	Available []string `json:"available"`
}
```

ToolkitComposioManagedAuthItemScopes holds structured response data returned by the Composio API (available).

**Campos:**

- `Available` (`[]string`) — tag ``json:"available"``: Available: Available OAuth scopes.

#### `type ToolkitConfigCreation` (struct)

```go
type ToolkitConfigCreation struct {
	// Optional: Optional stores the "optional" field value.
	Optional []ToolkitOptionalItem `json:"optional"`
	// Required: Required stores the "required" field value.
	Required []ToolkitOptionalItem `json:"required"`
}
```

ToolkitConfigCreation holds structured response data returned by the Composio API (optional, required).

**Campos:**

- `Optional` (`[]ToolkitOptionalItem`) — tag ``json:"optional"``: Optional: Optional stores the "optional" field value.
- `Required` (`[]ToolkitOptionalItem`) — tag ``json:"required"``: Required: Required stores the "required" field value.

#### `type ToolkitDeprecated` (struct)

```go
type ToolkitDeprecated struct {
	// GetCurrentUserEndpoint: GetCurrentUserEndpoint stores the "getCurrentUserEndpoint" field value.
	GetCurrentUserEndpoint string `json:"getCurrentUserEndpoint,omitzero"`
	// RawProxyInfoByAuthSchemes: RawProxyInfoByAuthSchemes stores the "rawProxyInfoByAuthSchemes" field value.
	RawProxyInfoByAuthSchemes []json.RawMessage `json:"rawProxyInfoByAuthSchemes"`
	// ToolkitID: ToolkitID stores the "toolkitId" field value.
	ToolkitID string `json:"toolkitId"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolkitDeprecated holds structured response data returned by the Composio API (getCurrentUserEndpoint, rawProxyInfoByAuthSchemes, toolkitId).

**Campos:**

- `GetCurrentUserEndpoint` (`string`) — tag ``json:"getCurrentUserEndpoint,omitzero"``: GetCurrentUserEndpoint: GetCurrentUserEndpoint stores the "getCurrentUserEndpoint" field value.
- `RawProxyInfoByAuthSchemes` (`[]json.RawMessage`) — tag ``json:"rawProxyInfoByAuthSchemes"``: RawProxyInfoByAuthSchemes: RawProxyInfoByAuthSchemes stores the "rawProxyInfoByAuthSchemes" field value.
- `ToolkitID` (`string`) — tag ``json:"toolkitId"``: ToolkitID: ToolkitID stores the "toolkitId" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolkitDeprecated) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolkitDeprecated, merging preserved Extra fields.

```go
func (v *ToolkitDeprecated) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolkitDeprecated, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolkitListOptions` (struct)

```go
type ToolkitListOptions struct {
	// Category sets the "category" query parameter.
	Category string
	// ManagedBy sets the "managed_by" query parameter.
	ManagedBy string
	// Type sets the "type" query parameter.
	Type string
	// SortBy sets the "sort_by" query parameter.
	SortBy string
	// IncludeDeprecated sets the "include_deprecated" query parameter.
	IncludeDeprecated *bool
	// Search sets the "search" query parameter.
	Search string
	// UserID sets the "user_id" query parameter.
	UserID string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

ToolkitListOptions holds URL query filters for [ToolkitsService.List].

**Campos:**

- `Category` (`string`): Category sets the "category" query parameter.
- `ManagedBy` (`string`): ManagedBy sets the "managed_by" query parameter.
- `Type` (`string`): Type sets the "type" query parameter.
- `SortBy` (`string`): SortBy sets the "sort_by" query parameter.
- `IncludeDeprecated` (`*bool`): IncludeDeprecated sets the "include_deprecated" query parameter.
- `Search` (`string`): Search sets the "search" query parameter.
- `UserID` (`string`): UserID sets the "user_id" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type ToolkitMeta` (struct)

```go
type ToolkitMeta struct {
	// AppURL: Link to the toolkit's main application or service website.
	AppURL string `json:"app_url,omitzero"`
	// AvailableVersions: Available versions of the toolkit.
	AvailableVersions []string `json:"available_versions"`
	// Categories: List of categories associated with this toolkit.
	Categories []ToolkitMetaCategoriesItem `json:"categories"`
	// CreatedAt: Creation date and time of the toolkit.
	CreatedAt string `json:"created_at"`
	// Description: Human-readable description explaining the toolkit's purpose and functionality.
	Description string `json:"description"`
	// Logo: Image URL for the toolkit's branding.
	Logo string `json:"logo"`
	// ToolsCount: Count of available tools in this toolkit.
	ToolsCount float64 `json:"tools_count"`
	// TriggersCount: Count of available triggers in this toolkit.
	TriggersCount float64 `json:"triggers_count"`
	// UpdatedAt: Last modification date and time of the toolkit.
	UpdatedAt string `json:"updated_at"`
	// Version: Version of the toolkit.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolkitMeta holds structured response data returned by the Composio API (app_url, available_versions, categories, created_at, and more).

**Campos:**

- `AppURL` (`string`) — tag ``json:"app_url,omitzero"``: AppURL: Link to the toolkit's main application or service website.
- `AvailableVersions` (`[]string`) — tag ``json:"available_versions"``: AvailableVersions: Available versions of the toolkit.
- `Categories` (`[]ToolkitMetaCategoriesItem`) — tag ``json:"categories"``: Categories: List of categories associated with this toolkit.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Creation date and time of the toolkit.
- `Description` (`string`) — tag ``json:"description"``: Description: Human-readable description explaining the toolkit's purpose and functionality.
- `Logo` (`string`) — tag ``json:"logo"``: Logo: Image URL for the toolkit's branding.
- `ToolsCount` (`float64`) — tag ``json:"tools_count"``: ToolsCount: Count of available tools in this toolkit.
- `TriggersCount` (`float64`) — tag ``json:"triggers_count"``: TriggersCount: Count of available triggers in this toolkit.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: Last modification date and time of the toolkit.
- `Version` (`string`) — tag ``json:"version"``: Version: Version of the toolkit.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolkitMeta) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolkitMeta, merging preserved Extra fields.

```go
func (v *ToolkitMeta) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolkitMeta, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolkitMetaCategoriesItem` (struct)

```go
type ToolkitMetaCategoriesItem struct {
	// Name: Human-readable category name.
	Name string `json:"name"`
	// Slug: URL-friendly identifier for the category.
	Slug string `json:"slug"`
}
```

ToolkitMetaCategoriesItem holds structured response data returned by the Composio API (name, slug).

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable category name.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: URL-friendly identifier for the category.

#### `type ToolkitMultiRequest` (struct)

```go
type ToolkitMultiRequest struct {
	// Category: Category ID or name to filter toolkits by.
	Category string `json:"category,omitzero"`
	// Cursor: Cursor stores the "cursor" field value.
	Cursor string `json:"cursor,omitzero"`
	// Limit: Limit stores the "limit" field value.
	Limit *float64 `json:"limit,omitzero"`
	// ManagedBy: Entity responsible for managing the toolkits.
	ManagedBy string `json:"managed_by,omitzero"`
	// SortBy: Determines how toolkits should be sorted in the response.
	SortBy string `json:"sort_by,omitzero"`
	// Toolkits: Array of toolkit slug identifiers to retrieve.
	Toolkits []string `json:"toolkits,omitzero"`
}
```

ToolkitMultiRequest carries JSON request parameters sent to the Composio API (category, cursor, limit, managed_by, and more).

**Campos:**

- `Category` (`string`) — tag ``json:"category,omitzero"``: Category: Category ID or name to filter toolkits by.
- `Cursor` (`string`) — tag ``json:"cursor,omitzero"``: Cursor: Cursor stores the "cursor" field value.
- `Limit` (`*float64`) — tag ``json:"limit,omitzero"``: Limit: Limit stores the "limit" field value.
- `ManagedBy` (`string`) — tag ``json:"managed_by,omitzero"``: ManagedBy: Entity responsible for managing the toolkits.
- `SortBy` (`string`) — tag ``json:"sort_by,omitzero"``: SortBy: Determines how toolkits should be sorted in the response.
- `Toolkits` (`[]string`) — tag ``json:"toolkits,omitzero"``: Toolkits: Array of toolkit slug identifiers to retrieve.

#### `type ToolkitOptionalItem` (struct)

```go
type ToolkitOptionalItem struct {
	// Default: Default stores the "default" field value.
	Default string `json:"default,omitzero"`
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName"`
	// IsSecret: Whether this field holds a secret/credential value.
	IsSecret bool `json:"is_secret,omitzero"`
	// LegacyTemplateName: LegacyTemplateName stores the "legacy_template_name" field value.
	LegacyTemplateName string `json:"legacy_template_name,omitzero"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// Required: Required stores the "required" field value.
	Required bool `json:"required"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
	// UserVisible: Whether this field is shown to the end user in the hosted connect flow.
	UserVisible bool `json:"user_visible"`
}
```

ToolkitOptionalItem holds structured response data returned by the Composio API (default, description, displayName, is_secret, and more).

**Campos:**

- `Default` (`string`) — tag ``json:"default,omitzero"``: Default: Default stores the "default" field value.
- `Description` (`string`) — tag ``json:"description"``: Description: Description stores the "description" field value.
- `DisplayName` (`string`) — tag ``json:"displayName"``: DisplayName: DisplayName stores the "displayName" field value.
- `IsSecret` (`bool`) — tag ``json:"is_secret,omitzero"``: IsSecret: Whether this field holds a secret/credential value.
- `LegacyTemplateName` (`string`) — tag ``json:"legacy_template_name,omitzero"``: LegacyTemplateName: LegacyTemplateName stores the "legacy_template_name" field value.
- `Name` (`string`) — tag ``json:"name"``: Name: Name stores the "name" field value.
- `Required` (`bool`) — tag ``json:"required"``: Required: Required stores the "required" field value.
- `Type` (`string`) — tag ``json:"type"``: Type: Type stores the "type" field value.
- `UserVisible` (`bool`) — tag ``json:"user_visible"``: UserVisible: Whether this field is shown to the end user in the hosted connect flow.

#### `type ToolkitOptions` (struct)

```go
type ToolkitOptions struct {
	// Version sets the "version" query parameter.
	Version string
}
```

ToolkitOptions holds URL query filters for [ToolkitsService.Get].

**Campos:**

- `Version` (`string`): Version sets the "version" query parameter.

#### `type ToolkitProviderDetails` (struct)

```go
type ToolkitProviderDetails struct {
	// AuthorizationURL: AuthorizationURL stores the "authorization_url" field value.
	AuthorizationURL string `json:"authorization_url,omitzero"`
	// TokenURL: TokenURL stores the "token_url" field value.
	TokenURL string `json:"token_url,omitzero"`
}
```

ToolkitProviderDetails holds structured response data returned by the Composio API (authorization_url, token_url).

**Campos:**

- `AuthorizationURL` (`string`) — tag ``json:"authorization_url,omitzero"``: AuthorizationURL: AuthorizationURL stores the "authorization_url" field value.
- `TokenURL` (`string`) — tag ``json:"token_url,omitzero"``: TokenURL: TokenURL stores the "token_url" field value.

#### `type ToolkitScopesOptions` (struct)

```go
type ToolkitScopesOptions struct {
	// AuthScheme sets the "auth_scheme" query parameter.
	AuthScheme string
	// ToolkitVersion sets the "toolkit_version" query parameter.
	ToolkitVersion string
}
```

ToolkitScopesOptions holds URL query filters for [ToolkitsService.ListScopes].

**Campos:**

- `AuthScheme` (`string`): AuthScheme sets the "auth_scheme" query parameter.
- `ToolkitVersion` (`string`): ToolkitVersion sets the "toolkit_version" query parameter.

#### `type ToolkitScopesResponse` (struct)

```go
type ToolkitScopesResponse struct {
	// AuthScheme: Auth scheme whose scope catalog is listed.
	AuthScheme string `json:"auth_scheme"`
	// Scopes: Every scope in the auth scheme's catalog, in catalog order; [] only when the catalog has no scopes.
	Scopes []ToolkitScopesResponseScopesItem `json:"scopes"`
	// ToolkitVersion: Concrete toolkit version the catalog was read from; pass it back as toolkit_version to pin.
	ToolkitVersion string `json:"toolkit_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolkitScopesResponse holds structured response data returned by the Composio API (auth_scheme, scopes, toolkit_version).

**Campos:**

- `AuthScheme` (`string`) — tag ``json:"auth_scheme"``: AuthScheme: Auth scheme whose scope catalog is listed.
- `Scopes` (`[]ToolkitScopesResponseScopesItem`) — tag ``json:"scopes"``: Scopes: Every scope in the auth scheme's catalog, in catalog order; [] only when the catalog has no scopes.
- `ToolkitVersion` (`string`) — tag ``json:"toolkit_version"``: ToolkitVersion: Concrete toolkit version the catalog was read from; pass it back as toolkit_version to pin.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolkitScopesResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolkitScopesResponse, merging preserved Extra fields.

```go
func (v *ToolkitScopesResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolkitScopesResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolkitScopesResponseScopesItem` (struct)

```go
type ToolkitScopesResponseScopesItem struct {
	// Deprecated: Whether the provider has deprecated this scope.
	Deprecated bool `json:"deprecated"`
	// Description: What the scope grants, in the provider's wording.
	Description string `json:"description"`
	// GrantableWhen: Grant contexts in which the provider grants this scope: dimension to its allowed values, using the dimensions listed by GET.
	GrantableWhen json.RawMessage `json:"grantable_when"`
	// ImpliedBy: Scopes that directly imply this one: granting any of them also grants this scope.
	ImpliedBy []string `json:"implied_by"`
	// Scope: Scope name exactly as the provider spells it.
	Scope string `json:"scope"`
}
```

ToolkitScopesResponseScopesItem holds structured response data returned by the Composio API (deprecated, description, grantable_when, implied_by, and more).

**Campos:**

- `Deprecated` (`bool`) — tag ``json:"deprecated"``: Deprecated: Whether the provider has deprecated this scope.
- `Description` (`string`) — tag ``json:"description"``: Description: What the scope grants, in the provider's wording.
- `GrantableWhen` (`json.RawMessage`) — tag ``json:"grantable_when"``: GrantableWhen: Grant contexts in which the provider grants this scope: dimension to its allowed values, using the dimensions listed by GET.
- `ImpliedBy` (`[]string`) — tag ``json:"implied_by"``: ImpliedBy: Scopes that directly imply this one: granting any of them also grants this scope.
- `Scope` (`string`) — tag ``json:"scope"``: Scope: Scope name exactly as the provider spells it.

#### `type ToolkitSummary` (struct)

```go
type ToolkitSummary struct {
	// Access: Custom toolkits only.
	Access string `json:"access,omitzero"`
	// App: Name used to group related toolkits.
	App string `json:"app"`
	// AuthGuideURL: URL to a guide page with authentication setup instructions for this toolkit.
	AuthGuideURL string `json:"auth_guide_url,omitzero"`
	// AuthSchemes: List of authentication methods supported by this toolkit.
	AuthSchemes []string `json:"auth_schemes,omitzero"`
	// ComposioManagedAuthSchemes: List of authentication methods that Composio manages for this toolkit.
	ComposioManagedAuthSchemes []string `json:"composio_managed_auth_schemes,omitzero"`
	// Deprecated: Deprecated toolkit ID.
	Deprecated *ToolkitSummaryDeprecated `json:"deprecated"`
	// Instant: Present when the latest version of this toolkit supports Instant accounts.
	Instant *ToolkitSummaryInstant `json:"instant,omitzero"`
	// IsLocalToolkit: DEPRECATED: This field is no longer meaningful and will always return false.
	IsLocalToolkit bool `json:"is_local_toolkit"`
	// Meta: Additional metadata about the toolkit.
	Meta *ToolkitSummaryMeta `json:"meta"`
	// Name: Human-readable name of the toolkit.
	Name string `json:"name"`
	// NoAuth: When true, this toolkit can be used without authentication.
	NoAuth bool `json:"no_auth,omitzero"`
	// Slug: URL-friendly unique identifier for the toolkit.
	Slug string `json:"slug"`
	// ToolkitType: How the toolkit is implemented: "api" for an API integration, "mcp" for an MCP server.
	ToolkitType string `json:"toolkit_type"`
	// Type: Toolkit provenance: "native" for Composio-managed toolkits, "custom" for a project-registered custom (MCP) toolkit.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ToolkitSummary holds structured response data returned by the Composio API (access, app, auth_guide_url, auth_schemes, and more).

**Campos:**

- `Access` (`string`) — tag ``json:"access,omitzero"``: Access: Custom toolkits only.
- `App` (`string`) — tag ``json:"app"``: App: Name used to group related toolkits.
- `AuthGuideURL` (`string`) — tag ``json:"auth_guide_url,omitzero"``: AuthGuideURL: URL to a guide page with authentication setup instructions for this toolkit.
- `AuthSchemes` (`[]string`) — tag ``json:"auth_schemes,omitzero"``: AuthSchemes: List of authentication methods supported by this toolkit.
- `ComposioManagedAuthSchemes` (`[]string`) — tag ``json:"composio_managed_auth_schemes,omitzero"``: ComposioManagedAuthSchemes: List of authentication methods that Composio manages for this toolkit.
- `Deprecated` (`*ToolkitSummaryDeprecated`) — tag ``json:"deprecated"``: Deprecated: Deprecated toolkit ID.
- `Instant` (`*ToolkitSummaryInstant`) — tag ``json:"instant,omitzero"``: Instant: Present when the latest version of this toolkit supports Instant accounts.
- `IsLocalToolkit` (`bool`) — tag ``json:"is_local_toolkit"``: IsLocalToolkit: DEPRECATED: This field is no longer meaningful and will always return false.
- `Meta` (`*ToolkitSummaryMeta`) — tag ``json:"meta"``: Meta: Additional metadata about the toolkit.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable name of the toolkit.
- `NoAuth` (`bool`) — tag ``json:"no_auth,omitzero"``: NoAuth: When true, this toolkit can be used without authentication.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: URL-friendly unique identifier for the toolkit.
- `ToolkitType` (`string`) — tag ``json:"toolkit_type"``: ToolkitType: How the toolkit is implemented: "api" for an API integration, "mcp" for an MCP server.
- `Type` (`string`) — tag ``json:"type"``: Type: Toolkit provenance: "native" for Composio-managed toolkits, "custom" for a project-registered custom (MCP) toolkit.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v ToolkitSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ToolkitSummary, merging preserved Extra fields.

```go
func (v *ToolkitSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ToolkitSummary, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type ToolkitSummaryDeprecated` (struct)

```go
type ToolkitSummaryDeprecated struct {
	// ToolkitID: ToolkitID stores the "toolkitId" field value.
	ToolkitID string `json:"toolkitId"`
}
```

ToolkitSummaryDeprecated holds structured response data returned by the Composio API (toolkitId).

**Campos:**

- `ToolkitID` (`string`) — tag ``json:"toolkitId"``: ToolkitID: ToolkitID stores the "toolkitId" field value.

#### `type ToolkitSummaryInstant` (struct)

```go
type ToolkitSummaryInstant struct {
	// Supported: Supported stores the "supported" field value.
	Supported bool `json:"supported"`
}
```

ToolkitSummaryInstant holds structured response data returned by the Composio API (supported).

**Campos:**

- `Supported` (`bool`) — tag ``json:"supported"``: Supported: Supported stores the "supported" field value.

#### `type ToolkitSummaryMeta` (struct)

```go
type ToolkitSummaryMeta struct {
	// AppURL: Link to the toolkit's main application or service website.
	AppURL string `json:"app_url,omitzero"`
	// Categories: List of categories associated with this toolkit.
	Categories []ToolkitSummaryMetaCategoriesItem `json:"categories"`
	// CreatedAt: Creation date and time of the toolkit.
	CreatedAt string `json:"created_at"`
	// Description: Human-readable description explaining the toolkit's purpose and functionality.
	Description string `json:"description"`
	// Logo: Image URL for the toolkit's branding.
	Logo string `json:"logo"`
	// ToolsCount: Count of available tools in this toolkit.
	ToolsCount float64 `json:"tools_count"`
	// TriggersCount: Count of available triggers in this toolkit.
	TriggersCount float64 `json:"triggers_count"`
	// UpdatedAt: Last modification date and time of the toolkit.
	UpdatedAt string `json:"updated_at"`
	// Version: Version of the toolkit.
	Version string `json:"version"`
}
```

ToolkitSummaryMeta holds structured response data returned by the Composio API (app_url, categories, created_at, description, and more).

**Campos:**

- `AppURL` (`string`) — tag ``json:"app_url,omitzero"``: AppURL: Link to the toolkit's main application or service website.
- `Categories` (`[]ToolkitSummaryMetaCategoriesItem`) — tag ``json:"categories"``: Categories: List of categories associated with this toolkit.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: Creation date and time of the toolkit.
- `Description` (`string`) — tag ``json:"description"``: Description: Human-readable description explaining the toolkit's purpose and functionality.
- `Logo` (`string`) — tag ``json:"logo"``: Logo: Image URL for the toolkit's branding.
- `ToolsCount` (`float64`) — tag ``json:"tools_count"``: ToolsCount: Count of available tools in this toolkit.
- `TriggersCount` (`float64`) — tag ``json:"triggers_count"``: TriggersCount: Count of available triggers in this toolkit.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: Last modification date and time of the toolkit.
- `Version` (`string`) — tag ``json:"version"``: Version: Version of the toolkit.

#### `type ToolkitSummaryMetaCategoriesItem` (struct)

```go
type ToolkitSummaryMetaCategoriesItem struct {
	// ID: Category identifier.
	ID string `json:"id"`
	// Name: Human-readable category name.
	Name string `json:"name"`
}
```

ToolkitSummaryMetaCategoriesItem holds structured response data returned by the Composio API (id, name).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Category identifier.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable category name.

#### `type ToolkitsService` (struct)

```go
type ToolkitsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ToolkitsService exposes Composio Platform API v3.1 endpoints for Toolkits.

**Métodos:**

```go
func (s *ToolkitsService) All(ctx context.Context, opts *ToolkitListOptions) iter.Seq2[ToolkitSummary, error]
```

- **Parâmetros:** `ctx context.Context`, `opts *ToolkitListOptions`
- **Retornos:** `iter.Seq2[ToolkitSummary, error]`

All iterates over all items from [ToolkitsService.List] across cursor pages.

```go
func (s *ToolkitsService) Categories(ctx context.Context) (Page[ToolkitSummaryMetaCategoriesItem], *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Page[ToolkitSummaryMetaCategoriesItem]`, `*Response`, `error`

Categories calls GET /api/v3.1/toolkits/categories.

```go
func (s *ToolkitsService) Changelog(ctx context.Context, opts *ToolkitChangelogOptions) (ToolkitChangelogResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *ToolkitChangelogOptions`
- **Retornos:** `ToolkitChangelogResponse`, `*Response`, `error`

Changelog calls GET /api/v3.1/toolkits/changelog.

```go
func (s *ToolkitsService) CreateCustom(ctx context.Context, in CustomToolkitCreateRequest) (CustomToolkitCreateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CustomToolkitCreateRequest`
- **Retornos:** `CustomToolkitCreateResponse`, `*Response`, `error`

CreateCustom calls POST /api/v3.1/custom/toolkits.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolkitsService) DeleteCustom(ctx context.Context, slug string, opts *CustomToolkitDeleteOptions) (CustomToolkitDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `opts *CustomToolkitDeleteOptions`
- **Retornos:** `CustomToolkitDeleteResponse`, `*Response`, `error`

DeleteCustom calls DELETE /api/v3.1/custom/toolkits/{slug}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolkitsService) Get(ctx context.Context, slug string, opts *ToolkitOptions) (Toolkit, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `opts *ToolkitOptions`
- **Retornos:** `Toolkit`, `*Response`, `error`

Get calls GET /api/v3.1/toolkits/{slug}.

```go
func (s *ToolkitsService) List(ctx context.Context, opts *ToolkitListOptions) (Page[ToolkitSummary], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *ToolkitListOptions`
- **Retornos:** `Page[ToolkitSummary]`, `*Response`, `error`

List calls GET /api/v3.1/toolkits.

```go
func (s *ToolkitsService) ListMulti(ctx context.Context, in ToolkitMultiRequest) (Page[ToolkitSummary], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ToolkitMultiRequest`
- **Retornos:** `Page[ToolkitSummary]`, `*Response`, `error`

ListMulti calls POST /api/v3.1/toolkits/multi.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolkitsService) ListScopes(ctx context.Context, toolkitSlug string, opts *ToolkitScopesOptions) (ToolkitScopesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `toolkitSlug string`, `opts *ToolkitScopesOptions`
- **Retornos:** `ToolkitScopesResponse`, `*Response`, `error`

ListScopes calls GET /api/v3.1/toolkits/{toolkit_slug}/scopes.

```go
func (s *ToolkitsService) RecommendScopes(ctx context.Context, toolkitSlug string, in RecommendScopesRequest) (RecommendScopesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `toolkitSlug string`, `in RecommendScopesRequest`
- **Retornos:** `RecommendScopesResponse`, `*Response`, `error`

RecommendScopes calls POST /api/v3.1/toolkits/{toolkit_slug}/scopes/recommended.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolkitsService) ScopeCoverage(ctx context.Context, toolkitSlug string, in ScopeCoverageRequest) (ScopeCoverageResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `toolkitSlug string`, `in ScopeCoverageRequest`
- **Retornos:** `ScopeCoverageResponse`, `*Response`, `error`

ScopeCoverage calls POST /api/v3.1/toolkits/{toolkit_slug}/scopes/coverage.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolkitsService) ScopeGrantContext(ctx context.Context, toolkitSlug string, opts *ScopeGrantContextOptions) (ScopeGrantContextResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `toolkitSlug string`, `opts *ScopeGrantContextOptions`
- **Retornos:** `ScopeGrantContextResponse`, `*Response`, `error`

ScopeGrantContext calls GET /api/v3.1/toolkits/{toolkit_slug}/scopes/grant_context.

```go
func (s *ToolkitsService) SyncCustom(ctx context.Context, in CustomToolkitSyncRequest) (CustomToolkitSyncResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CustomToolkitSyncRequest`
- **Retornos:** `CustomToolkitSyncResponse`, `*Response`, `error`

SyncCustom calls POST /api/v3.1/custom/toolkits/sync.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolkitsService) UpdateCustom(ctx context.Context, slug string, in CustomToolkitUpdateRequest) (SuccessResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `in CustomToolkitUpdateRequest`
- **Retornos:** `SuccessResult`, `*Response`, `error`

UpdateCustom calls PATCH /api/v3.1/custom/toolkits/{slug}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolkitsService) UpsertCustom(ctx context.Context, in CustomToolkitUpsertRequest) (CustomToolkitUpsertResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CustomToolkitUpsertRequest`
- **Retornos:** `CustomToolkitUpsertResponse`, `*Response`, `error`

UpsertCustom calls POST /api/v3.1/custom/toolkits/upsert.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

#### `type ToolsService` (struct)

```go
type ToolsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

ToolsService exposes Composio Platform API v3.1 endpoints for Tools.

**Métodos:**

```go
func (s *ToolsService) All(ctx context.Context, opts *ToolListOptions) iter.Seq2[ToolSummary, error]
```

- **Parâmetros:** `ctx context.Context`, `opts *ToolListOptions`
- **Retornos:** `iter.Seq2[ToolSummary, error]`

All iterates over all items from [ToolsService.List] across cursor pages.

```go
func (s *ToolsService) Enum(ctx context.Context) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]string`, `*Response`, `error`

Enum calls GET /api/v3.1/tools/enum.

```go
func (s *ToolsService) Execute(ctx context.Context, toolSlug string, in ToolExecuteRequest) (ToolExecuteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `toolSlug string`, `in ToolExecuteRequest`
- **Retornos:** `ToolExecuteResponse`, `*Response`, `error`

Execute calls POST /api/v3.1/tools/execute/{tool_slug}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolsService) GenerateInput(ctx context.Context, toolSlug string, in ToolInputRequest) (ToolInputResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `toolSlug string`, `in ToolInputRequest`
- **Retornos:** `ToolInputResponse`, `*Response`, `error`

GenerateInput calls POST /api/v3.1/tools/execute/{tool_slug}/input.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

```go
func (s *ToolsService) Get(ctx context.Context, toolSlug string, opts *ToolOptions) (ToolSummary, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `toolSlug string`, `opts *ToolOptions`
- **Retornos:** `ToolSummary`, `*Response`, `error`

Get calls GET /api/v3.1/tools/{tool_slug}.

```go
func (s *ToolsService) List(ctx context.Context, opts *ToolListOptions) (Page[ToolSummary], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *ToolListOptions`
- **Retornos:** `Page[ToolSummary]`, `*Response`, `error`

List calls GET /api/v3.1/tools.

```go
func (s *ToolsService) ProxyExecute(ctx context.Context, in ToolProxyRequest) (ToolProxyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ToolProxyRequest`
- **Retornos:** `ToolProxyResponse`, `*Response`, `error`

ProxyExecute calls POST /api/v3.1/tools/execute/proxy.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *ToolsService) RequiredScopes(ctx context.Context, in ToolScopesRequest) (ToolScopesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ToolScopesRequest`
- **Retornos:** `ToolScopesResponse`, `*Response`, `error`

RequiredScopes calls POST /api/v3.1/tools/scopes/required.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

Deprecated: Marked deprecated in the Composio Platform API v3.1 OpenAPI specification.

#### `type TriggerDeleteResponse` (struct)

```go
type TriggerDeleteResponse struct {
	// TriggerID: The ID of the deleted trigger instance.
	TriggerID string `json:"trigger_id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TriggerDeleteResponse holds structured response data returned by the Composio API (trigger_id).

**Campos:**

- `TriggerID` (`string`) — tag ``json:"trigger_id"``: TriggerID: The ID of the deleted trigger instance.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v TriggerDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TriggerDeleteResponse, merging preserved Extra fields.

```go
func (v *TriggerDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TriggerDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type TriggerInstance` (struct)

```go
type TriggerInstance struct {
	// ConnectedAccountID: DEPRECATED: This parameter will be removed in a future version.
	ConnectedAccountID string `json:"connectedAccountId"`
	// ConnectedAccountIDAlt: ID of the connected account this trigger is associated with.
	ConnectedAccountIDAlt string `json:"connected_account_id"`
	// ConnectedAccountUUID: UUID of the connected account this trigger is associated with.
	ConnectedAccountUUID string `json:"connected_account_uuid"`
	// Deprecated: Deprecated fields for the trigger instance.
	Deprecated *TriggerInstanceDeprecated `json:"deprecated,omitzero"`
	// DisabledAt: DEPRECATED: This parameter will be removed in a future version.
	DisabledAt string `json:"disabledAt"`
	// DisabledAtAlt: ISO 8601 timestamp when the trigger instance was disabled, if applicable.
	DisabledAtAlt string `json:"disabled_at"`
	// DisabledReason: Human-readable reason the trigger instance was disabled, if applicable.
	DisabledReason string `json:"disabled_reason"`
	// EgressURL: Delivery URL override for this trigger instance: its events are sent here instead of the project webhook URL, while signing, the payload version.
	EgressURL string `json:"egress_url"`
	// FallbackReason: Set when Composio downgraded to a poll-based mechanism instead of webhooks for this trigger.
	FallbackReason string `json:"fallback_reason"`
	// ID: Nano ID of the trigger instance.
	ID string `json:"id"`
	// PollingInterval: Minutes between scheduled polls for a poll instance.
	PollingInterval int64 `json:"polling_interval"`
	// State: DEPRECATED: This field exposes internal state and will be removed in a future version.
	State json.RawMessage `json:"state"`
	// TriggerConfig: DEPRECATED: This parameter will be removed in a future version.
	TriggerConfig json.RawMessage `json:"triggerConfig"`
	// TriggerName: DEPRECATED: This parameter will be removed in a future version.
	TriggerName string `json:"triggerName"`
	// TriggerConfigAlt: Configuration for the trigger.
	TriggerConfigAlt json.RawMessage `json:"trigger_config"`
	// TriggerData: Additional data associated with the trigger instance.
	TriggerData string `json:"trigger_data,omitzero"`
	// TriggerNameAlt: Name of the trigger.
	TriggerNameAlt string `json:"trigger_name"`
	// Type: How this trigger instance gets events: webhook (the provider notifies) or poll (a scheduled check).
	Type string `json:"type"`
	// UpdatedAt: DEPRECATED: This parameter will be removed in a future version.
	UpdatedAt string `json:"updatedAt"`
	// UpdatedAtAlt: ISO 8601 timestamp when the trigger instance was updated.
	UpdatedAtAlt string `json:"updated_at"`
	// UserID: ID of the user this trigger is associated with.
	UserID string `json:"user_id"`
	// UUID: Unique identifier of the trigger instance.
	UUID string `json:"uuid,omitzero"`
	// Version: Version of the trigger instance.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TriggerInstance holds structured response data returned by the Composio API (connectedAccountId, connected_account_id, connected_account_uuid, deprecated, and more).

**Campos:**

- `ConnectedAccountID` (`string`) — tag ``json:"connectedAccountId"``: ConnectedAccountID: DEPRECATED: This parameter will be removed in a future version.
- `ConnectedAccountIDAlt` (`string`) — tag ``json:"connected_account_id"``: ConnectedAccountIDAlt: ID of the connected account this trigger is associated with.
- `ConnectedAccountUUID` (`string`) — tag ``json:"connected_account_uuid"``: ConnectedAccountUUID: UUID of the connected account this trigger is associated with.
- `Deprecated` (`*TriggerInstanceDeprecated`) — tag ``json:"deprecated,omitzero"``: Deprecated: Deprecated fields for the trigger instance.
- `DisabledAt` (`string`) — tag ``json:"disabledAt"``: DisabledAt: DEPRECATED: This parameter will be removed in a future version.
- `DisabledAtAlt` (`string`) — tag ``json:"disabled_at"``: DisabledAtAlt: ISO 8601 timestamp when the trigger instance was disabled, if applicable.
- `DisabledReason` (`string`) — tag ``json:"disabled_reason"``: DisabledReason: Human-readable reason the trigger instance was disabled, if applicable.
- `EgressURL` (`string`) — tag ``json:"egress_url"``: EgressURL: Delivery URL override for this trigger instance: its events are sent here instead of the project webhook URL, while signing, the payload version.
- `FallbackReason` (`string`) — tag ``json:"fallback_reason"``: FallbackReason: Set when Composio downgraded to a poll-based mechanism instead of webhooks for this trigger.
- `ID` (`string`) — tag ``json:"id"``: ID: Nano ID of the trigger instance.
- `PollingInterval` (`int64`) — tag ``json:"polling_interval"``: PollingInterval: Minutes between scheduled polls for a poll instance.
- `State` (`json.RawMessage`) — tag ``json:"state"``: State: DEPRECATED: This field exposes internal state and will be removed in a future version.
- `TriggerConfig` (`json.RawMessage`) — tag ``json:"triggerConfig"``: TriggerConfig: DEPRECATED: This parameter will be removed in a future version.
- `TriggerName` (`string`) — tag ``json:"triggerName"``: TriggerName: DEPRECATED: This parameter will be removed in a future version.
- `TriggerConfigAlt` (`json.RawMessage`) — tag ``json:"trigger_config"``: TriggerConfigAlt: Configuration for the trigger.
- `TriggerData` (`string`) — tag ``json:"trigger_data,omitzero"``: TriggerData: Additional data associated with the trigger instance.
- `TriggerNameAlt` (`string`) — tag ``json:"trigger_name"``: TriggerNameAlt: Name of the trigger.
- `Type` (`string`) — tag ``json:"type"``: Type: How this trigger instance gets events: webhook (the provider notifies) or poll (a scheduled check).
- `UpdatedAt` (`string`) — tag ``json:"updatedAt"``: UpdatedAt: DEPRECATED: This parameter will be removed in a future version.
- `UpdatedAtAlt` (`string`) — tag ``json:"updated_at"``: UpdatedAtAlt: ISO 8601 timestamp when the trigger instance was updated.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID: ID of the user this trigger is associated with.
- `UUID` (`string`) — tag ``json:"uuid,omitzero"``: UUID: Unique identifier of the trigger instance.
- `Version` (`string`) — tag ``json:"version"``: Version: Version of the trigger instance.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v TriggerInstance) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TriggerInstance, merging preserved Extra fields.

```go
func (v *TriggerInstance) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TriggerInstance, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type TriggerInstanceDeprecated` (struct)

```go
type TriggerInstanceDeprecated struct {
	// CreatedAt: Deprecated created_at for the trigger instance.
	CreatedAt string `json:"createdAt"`
}
```

TriggerInstanceDeprecated holds structured response data returned by the Composio API (createdAt).

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt: Deprecated created_at for the trigger instance.

#### `type TriggerTypeListOptions` (struct)

```go
type TriggerTypeListOptions struct {
	// ToolkitSlugs sets the "toolkit_slugs" query parameter.
	ToolkitSlugs []string
	// ToolkitVersions sets the "toolkit_versions" query parameter.
	ToolkitVersions string
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

TriggerTypeListOptions holds URL query filters for [TriggersService.ListTypes].

**Campos:**

- `ToolkitSlugs` (`[]string`): ToolkitSlugs sets the "toolkit_slugs" query parameter.
- `ToolkitVersions` (`string`): ToolkitVersions sets the "toolkit_versions" query parameter.
- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type TriggerTypeOptions` (struct)

```go
type TriggerTypeOptions struct {
	// ToolkitVersions sets the "toolkit_versions" query parameter.
	ToolkitVersions string
}
```

TriggerTypeOptions holds URL query filters for [TriggersService.GetType].

**Campos:**

- `ToolkitVersions` (`string`): ToolkitVersions sets the "toolkit_versions" query parameter.

#### `type TriggerTypeSummary` (struct)

```go
type TriggerTypeSummary struct {
	// Config: Configuration schema required to set up this trigger.
	Config json.RawMessage `json:"config"`
	// Description: Detailed description of what the trigger does.
	Description string `json:"description"`
	// Instructions: Step-by-step instructions on how to set up and use this trigger.
	Instructions string `json:"instructions"`
	// Name: Human-readable name of the trigger.
	Name string `json:"name"`
	// Payload: Schema of the data payload this trigger will deliver when it fires.
	Payload json.RawMessage `json:"payload"`
	// RequiresWebhookEndpointSetup: True when the developer must register a Composio-issued webhook URL with the upstream provider (e.g. Slack Event Subscriptions, Notion.
	RequiresWebhookEndpointSetup bool `json:"requires_webhook_endpoint_setup,omitzero"`
	// Slug: Unique identifier for the trigger type.
	Slug string `json:"slug"`
	// Toolkit: Information about the toolkit that provides this trigger.
	Toolkit *RouterToolToolkit `json:"toolkit"`
	// Type: Deprecated: use types.
	Type string `json:"type"`
	// Types: The trigger mechanisms this trigger supports, in order of preference: webhook (event-based) before poll (scheduled check).
	Types []string `json:"types"`
	// Version: Version of the trigger type.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TriggerTypeSummary holds structured response data returned by the Composio API (config, description, instructions, name, and more).

**Campos:**

- `Config` (`json.RawMessage`) — tag ``json:"config"``: Config: Configuration schema required to set up this trigger.
- `Description` (`string`) — tag ``json:"description"``: Description: Detailed description of what the trigger does.
- `Instructions` (`string`) — tag ``json:"instructions"``: Instructions: Step-by-step instructions on how to set up and use this trigger.
- `Name` (`string`) — tag ``json:"name"``: Name: Human-readable name of the trigger.
- `Payload` (`json.RawMessage`) — tag ``json:"payload"``: Payload: Schema of the data payload this trigger will deliver when it fires.
- `RequiresWebhookEndpointSetup` (`bool`) — tag ``json:"requires_webhook_endpoint_setup,omitzero"``: RequiresWebhookEndpointSetup: True when the developer must register a Composio-issued webhook URL with the upstream provider (e.g. Slack Event Subscriptions, Notion.
- `Slug` (`string`) — tag ``json:"slug"``: Slug: Unique identifier for the trigger type.
- `Toolkit` (`*RouterToolToolkit`) — tag ``json:"toolkit"``: Toolkit: Information about the toolkit that provides this trigger.
- `Type` (`string`) — tag ``json:"type"``: Type: Deprecated: use types.
- `Types` (`[]string`) — tag ``json:"types"``: Types: The trigger mechanisms this trigger supports, in order of preference: webhook (event-based) before poll (scheduled check).
- `Version` (`string`) — tag ``json:"version"``: Version: Version of the trigger type.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v TriggerTypeSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TriggerTypeSummary, merging preserved Extra fields.

```go
func (v *TriggerTypeSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TriggerTypeSummary, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type TriggerUpdateRequest` (struct)

```go
type TriggerUpdateRequest struct {
	// EgressURL: Overrides the delivery URL for this trigger instance only: its events are sent to this HTTPS URL instead of the project webhook URL.
	EgressURL string `json:"egress_url,omitzero"`
	// Status: Enable or disable the trigger instance.
	Status string `json:"status,omitzero"`
	// UserID: The user id acting on the connected account behind this trigger.
	UserID string `json:"user_id,omitzero"`
}
```

TriggerUpdateRequest carries JSON request parameters sent to the Composio API (egress_url, status, user_id).

**Campos:**

- `EgressURL` (`string`) — tag ``json:"egress_url,omitzero"``: EgressURL: Overrides the delivery URL for this trigger instance only: its events are sent to this HTTPS URL instead of the project webhook URL.
- `Status` (`string`) — tag ``json:"status,omitzero"``: Status: Enable or disable the trigger instance.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user id acting on the connected account behind this trigger.

#### `type TriggerUpdateResponse` (struct)

```go
type TriggerUpdateResponse struct {
	// Status: Status of the operation.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TriggerUpdateResponse holds structured response data returned by the Composio API (status).

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status: Status of the operation.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v TriggerUpdateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TriggerUpdateResponse, merging preserved Extra fields.

```go
func (v *TriggerUpdateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TriggerUpdateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type TriggerUpsertRequest` (struct)

```go
type TriggerUpsertRequest struct {
	// ConnectedAuthID: DEPRECATED: This parameter will be removed in a future version.
	ConnectedAuthID string `json:"connectedAuthId,omitzero"`
	// ConnectedAccountID: Connected account nanoid.
	ConnectedAccountID string `json:"connected_account_id,omitzero"`
	// EgressURL: Overrides the delivery URL for this trigger instance only: its events are sent to this HTTPS URL instead of the project webhook URL.
	EgressURL string `json:"egress_url,omitzero"`
	// PollingInterval: Minutes between polls, for an instance that polls for its events.
	PollingInterval *int64 `json:"polling_interval,omitzero"`
	// ToolkitVersions: Toolkit version specification.
	ToolkitVersions json.RawMessage `json:"toolkit_versions,omitzero"`
	// TriggerConfig: DEPRECATED: This parameter will be removed in a future version.
	TriggerConfig json.RawMessage `json:"triggerConfig,omitzero"`
	// TriggerConfigAlt: Trigger configuration.
	TriggerConfigAlt json.RawMessage `json:"trigger_config,omitzero"`
	// Type: Whether this instance receives events by webhook or by polling, for a trigger that supports both.
	Type string `json:"type,omitzero"`
	// UserID: The user id (entity id) that owns the connection.
	UserID string `json:"user_id,omitzero"`
	// Version: DEPRECATED: This parameter will be removed in a future version.
	Version string `json:"version,omitzero"`
}
```

TriggerUpsertRequest carries JSON request parameters sent to the Composio API (connectedAuthId, connected_account_id, egress_url, polling_interval, and more).

**Campos:**

- `ConnectedAuthID` (`string`) — tag ``json:"connectedAuthId,omitzero"``: ConnectedAuthID: DEPRECATED: This parameter will be removed in a future version.
- `ConnectedAccountID` (`string`) — tag ``json:"connected_account_id,omitzero"``: ConnectedAccountID: Connected account nanoid.
- `EgressURL` (`string`) — tag ``json:"egress_url,omitzero"``: EgressURL: Overrides the delivery URL for this trigger instance only: its events are sent to this HTTPS URL instead of the project webhook URL.
- `PollingInterval` (`*int64`) — tag ``json:"polling_interval,omitzero"``: PollingInterval: Minutes between polls, for an instance that polls for its events.
- `ToolkitVersions` (`json.RawMessage`) — tag ``json:"toolkit_versions,omitzero"``: ToolkitVersions: Toolkit version specification.
- `TriggerConfig` (`json.RawMessage`) — tag ``json:"triggerConfig,omitzero"``: TriggerConfig: DEPRECATED: This parameter will be removed in a future version.
- `TriggerConfigAlt` (`json.RawMessage`) — tag ``json:"trigger_config,omitzero"``: TriggerConfigAlt: Trigger configuration.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type: Whether this instance receives events by webhook or by polling, for a trigger that supports both.
- `UserID` (`string`) — tag ``json:"user_id,omitzero"``: UserID: The user id (entity id) that owns the connection.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: DEPRECATED: This parameter will be removed in a future version.

#### `type TriggerUpsertResponse` (struct)

```go
type TriggerUpsertResponse struct {
	// FallbackReason: Set when Composio downgraded to a poll-based mechanism instead of webhooks for this trigger.
	FallbackReason string `json:"fallback_reason"`
	// PollingInterval: Minutes between scheduled polls for a poll instance.
	PollingInterval int64 `json:"polling_interval"`
	// TriggerID: ID of the updated trigger.
	TriggerID string `json:"trigger_id"`
	// Type: How this trigger instance gets events: webhook (the provider notifies) or poll (a scheduled check).
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TriggerUpsertResponse holds structured response data returned by the Composio API (fallback_reason, polling_interval, trigger_id, type).

**Campos:**

- `FallbackReason` (`string`) — tag ``json:"fallback_reason"``: FallbackReason: Set when Composio downgraded to a poll-based mechanism instead of webhooks for this trigger.
- `PollingInterval` (`int64`) — tag ``json:"polling_interval"``: PollingInterval: Minutes between scheduled polls for a poll instance.
- `TriggerID` (`string`) — tag ``json:"trigger_id"``: TriggerID: ID of the updated trigger.
- `Type` (`string`) — tag ``json:"type"``: Type: How this trigger instance gets events: webhook (the provider notifies) or poll (a scheduled check).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v TriggerUpsertResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TriggerUpsertResponse, merging preserved Extra fields.

```go
func (v *TriggerUpsertResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TriggerUpsertResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type TriggersService` (struct)

```go
type TriggersService struct {
	// client is the parent HTTP client.
	client *Client
}
```

TriggersService exposes Composio Platform API v3.1 endpoints for Triggers.

**Métodos:**

```go
func (s *TriggersService) AllActive(ctx context.Context, opts *ActiveTriggerListOptions) iter.Seq2[TriggerInstance, error]
```

- **Parâmetros:** `ctx context.Context`, `opts *ActiveTriggerListOptions`
- **Retornos:** `iter.Seq2[TriggerInstance, error]`

AllActive iterates over all items from [TriggersService.ListActive] across cursor pages.

```go
func (s *TriggersService) AllTypes(ctx context.Context, opts *TriggerTypeListOptions) iter.Seq2[TriggerTypeSummary, error]
```

- **Parâmetros:** `ctx context.Context`, `opts *TriggerTypeListOptions`
- **Retornos:** `iter.Seq2[TriggerTypeSummary, error]`

AllTypes iterates over all items from [TriggersService.ListTypes] across cursor pages.

```go
func (s *TriggersService) DeleteInstance(ctx context.Context, triggerID string) (TriggerDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `triggerID string`
- **Retornos:** `TriggerDeleteResponse`, `*Response`, `error`

DeleteInstance calls DELETE /api/v3.1/trigger_instances/manage/{triggerId}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *TriggersService) EnumTypes(ctx context.Context) ([]string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]string`, `*Response`, `error`

EnumTypes calls GET /api/v3.1/triggers_types/list/enum.

```go
func (s *TriggersService) GetType(ctx context.Context, slug string, opts *TriggerTypeOptions) (TriggerTypeSummary, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `opts *TriggerTypeOptions`
- **Retornos:** `TriggerTypeSummary`, `*Response`, `error`

GetType calls GET /api/v3.1/triggers_types/{slug}.

```go
func (s *TriggersService) ListActive(ctx context.Context, opts *ActiveTriggerListOptions) (Page[TriggerInstance], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *ActiveTriggerListOptions`
- **Retornos:** `Page[TriggerInstance]`, `*Response`, `error`

ListActive calls GET /api/v3.1/trigger_instances/active.

```go
func (s *TriggersService) ListTypes(ctx context.Context, opts *TriggerTypeListOptions) (Page[TriggerTypeSummary], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *TriggerTypeListOptions`
- **Retornos:** `Page[TriggerTypeSummary]`, `*Response`, `error`

ListTypes calls GET /api/v3.1/triggers_types.

```go
func (s *TriggersService) UpdateInstance(ctx context.Context, triggerID string, in TriggerUpdateRequest) (TriggerUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `triggerID string`, `in TriggerUpdateRequest`
- **Retornos:** `TriggerUpdateResponse`, `*Response`, `error`

UpdateInstance calls PATCH /api/v3.1/trigger_instances/manage/{triggerId}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *TriggersService) UpsertInstance(ctx context.Context, slug string, in TriggerUpsertRequest) (TriggerUpsertResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `in TriggerUpsertRequest`
- **Retornos:** `TriggerUpsertResponse`, `*Response`, `error`

UpsertInstance calls POST /api/v3.1/trigger_instances/{slug}/upsert.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

#### `type UsageByEntity` (struct)

```go
type UsageByEntity struct {
	// EntityType: EntityType stores the "entity_type" field value.
	EntityType string `json:"entity_type"`
	// EventCount: EventCount stores the "event_count" field value.
	EventCount int64 `json:"event_count"`
	// Groups: Groups stores the "groups" field value.
	Groups []UsageEntityGroup `json:"groups"`
	// TotalQuantity: TotalQuantity stores the "total_quantity" field value.
	TotalQuantity string `json:"total_quantity"`
	// Unit: Unit stores the "unit" field value.
	Unit string `json:"unit"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UsageByEntity holds entity-level usage metrics and optional group breakdowns for an organization or project.

**Campos:**

- `EntityType` (`string`) — tag ``json:"entity_type"``: EntityType: EntityType stores the "entity_type" field value.
- `EventCount` (`int64`) — tag ``json:"event_count"``: EventCount: EventCount stores the "event_count" field value.
- `Groups` (`[]UsageEntityGroup`) — tag ``json:"groups"``: Groups: Groups stores the "groups" field value.
- `TotalQuantity` (`string`) — tag ``json:"total_quantity"``: TotalQuantity: TotalQuantity stores the "total_quantity" field value.
- `Unit` (`string`) — tag ``json:"unit"``: Unit: Unit stores the "unit" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v UsageByEntity) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes UsageByEntity, merging preserved Extra fields.

```go
func (v *UsageByEntity) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes UsageByEntity, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type UsageEntityGroup` (struct)

```go
type UsageEntityGroup struct {
	// EventCount: EventCount stores the "event_count" field value.
	EventCount int64 `json:"event_count"`
	// Key: Key stores the "key" field value.
	Key string `json:"key"`
	// TotalQuantity: TotalQuantity stores the "total_quantity" field value.
	TotalQuantity string `json:"total_quantity"`
}
```

UsageEntityGroup holds a single grouped breakdown bucket returned in [UsageByEntity].

**Campos:**

- `EventCount` (`int64`) — tag ``json:"event_count"``: EventCount: EventCount stores the "event_count" field value.
- `Key` (`string`) — tag ``json:"key"``: Key: Key stores the "key" field value.
- `TotalQuantity` (`string`) — tag ``json:"total_quantity"``: TotalQuantity: TotalQuantity stores the "total_quantity" field value.

#### `type UsageSummary` (struct)

```go
type UsageSummary struct {
	// Entities: Entities stores the "entities" field value.
	Entities map[string]UsageSummaryEntity `json:"entities"`
	// InstantCharge: Total Instant charge over this window, as an exact USD amount.
	InstantCharge string `json:"instant_charge"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UsageSummary holds aggregated usage summary metrics for an organization or project.

**Campos:**

- `Entities` (`map[string]UsageSummaryEntity`) — tag ``json:"entities"``: Entities: Entities stores the "entities" field value.
- `InstantCharge` (`string`) — tag ``json:"instant_charge"``: InstantCharge: Total Instant charge over this window, as an exact USD amount.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v UsageSummary) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes UsageSummary, merging preserved Extra fields.

```go
func (v *UsageSummary) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes UsageSummary, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type UsageSummaryEntity` (struct)

```go
type UsageSummaryEntity struct {
	// EventCount: EventCount stores the "event_count" field value.
	EventCount int64 `json:"event_count"`
	// TotalQuantity: TotalQuantity stores the "total_quantity" field value.
	TotalQuantity string `json:"total_quantity"`
	// Unit: Unit stores the "unit" field value.
	Unit string `json:"unit"`
}
```

UsageSummaryEntity holds per-entity usage totals returned in [UsageSummary].

**Campos:**

- `EventCount` (`int64`) — tag ``json:"event_count"``: EventCount: EventCount stores the "event_count" field value.
- `TotalQuantity` (`string`) — tag ``json:"total_quantity"``: TotalQuantity: TotalQuantity stores the "total_quantity" field value.
- `Unit` (`string`) — tag ``json:"unit"``: Unit: Unit stores the "unit" field value.

#### `type WebhookEndpoint` (struct)

```go
type WebhookEndpoint struct {
	// ClientID: OAuth app client ID.
	ClientID string `json:"client_id"`
	// CreatedAt: ISO 8601 timestamp.
	CreatedAt string `json:"created_at"`
	// Data: Configured fields with secret values masked.
	Data json.RawMessage `json:"data"`
	// ID: Webhook endpoint nano ID.
	ID string `json:"id"`
	// ToolkitSlug: Toolkit this endpoint is for.
	ToolkitSlug string `json:"toolkit_slug"`
	// WebhookURL: The webhook URL to register with the provider.
	WebhookURL string `json:"webhook_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookEndpoint holds structured response data returned by the Composio API (client_id, created_at, data, id, and more).

**Campos:**

- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID: OAuth app client ID.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: ISO 8601 timestamp.
- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data: Configured fields with secret values masked.
- `ID` (`string`) — tag ``json:"id"``: ID: Webhook endpoint nano ID.
- `ToolkitSlug` (`string`) — tag ``json:"toolkit_slug"``: ToolkitSlug: Toolkit this endpoint is for.
- `WebhookURL` (`string`) — tag ``json:"webhook_url"``: WebhookURL: The webhook URL to register with the provider.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookEndpoint) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes WebhookEndpoint, merging preserved Extra fields.

```go
func (v *WebhookEndpoint) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes WebhookEndpoint, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type WebhookEndpointCreateRequest` (struct)

```go
type WebhookEndpointCreateRequest struct {
	// ClientID: OAuth app client ID — identifies which app this endpoint is for.
	ClientID string `json:"client_id"`
	// ToolkitSlug: Toolkit identifier (e.g., slack, discord).
	ToolkitSlug string `json:"toolkit_slug"`
}
```

WebhookEndpointCreateRequest carries JSON request parameters sent to the Composio API (client_id, toolkit_slug).

**Campos:**

- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID: OAuth app client ID — identifies which app this endpoint is for.
- `ToolkitSlug` (`string`) — tag ``json:"toolkit_slug"``: ToolkitSlug: Toolkit identifier (e.g., slack, discord).

#### `type WebhookEndpointListOptions` (struct)

```go
type WebhookEndpointListOptions struct {
	// ToolkitSlug sets the "toolkit_slug" query parameter.
	ToolkitSlug string
}
```

WebhookEndpointListOptions holds URL query filters for [WebhookEndpointsService.List].

**Campos:**

- `ToolkitSlug` (`string`): ToolkitSlug sets the "toolkit_slug" query parameter.

#### `type WebhookEndpointListResponse` (struct)

```go
type WebhookEndpointListResponse struct {
	// Items: Items stores the "items" field value.
	Items []WebhookEndpointListResponseItemsItem `json:"items"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookEndpointListResponse holds structured response data returned by the Composio API (items).

**Campos:**

- `Items` (`[]WebhookEndpointListResponseItemsItem`) — tag ``json:"items"``: Items: Items stores the "items" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookEndpointListResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes WebhookEndpointListResponse, merging preserved Extra fields.

```go
func (v *WebhookEndpointListResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes WebhookEndpointListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type WebhookEndpointListResponseItemsItem` (struct)

```go
type WebhookEndpointListResponseItemsItem struct {
	// ClientID: OAuth app client ID.
	ClientID string `json:"client_id"`
	// ID: Webhook endpoint nano ID.
	ID string `json:"id"`
	// ToolkitSlug: Toolkit this endpoint is for.
	ToolkitSlug string `json:"toolkit_slug"`
}
```

WebhookEndpointListResponseItemsItem holds structured response data returned by the Composio API (client_id, id, toolkit_slug).

**Campos:**

- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID: OAuth app client ID.
- `ID` (`string`) — tag ``json:"id"``: ID: Webhook endpoint nano ID.
- `ToolkitSlug` (`string`) — tag ``json:"toolkit_slug"``: ToolkitSlug: Toolkit this endpoint is for.

#### `type WebhookEndpointRotateRequest` (struct)

```go
type WebhookEndpointRotateRequest struct {
	// Data: Key-value pairs matching the toolkit's setup_fields.
	Data json.RawMessage `json:"data"`
}
```

WebhookEndpointRotateRequest carries JSON request parameters for [WebhookEndpointsService.Rotate].

**Campos:**

- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data: Key-value pairs matching the toolkit's setup_fields.

#### `type WebhookEndpointUpdateRequest` (struct)

```go
type WebhookEndpointUpdateRequest struct {
	// Data: Key-value pairs matching the toolkit's setup_fields.
	Data json.RawMessage `json:"data"`
}
```

WebhookEndpointUpdateRequest carries JSON request parameters sent to the Composio API (data).

**Campos:**

- `Data` (`json.RawMessage`) — tag ``json:"data"``: Data: Key-value pairs matching the toolkit's setup_fields.

#### `type WebhookEndpointsService` (struct)

```go
type WebhookEndpointsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

WebhookEndpointsService exposes Composio Platform API v3.1 endpoints for WebhookEndpoints.

**Métodos:**

```go
func (s *WebhookEndpointsService) Create(ctx context.Context, in WebhookEndpointCreateRequest) (WebhookEndpoint, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WebhookEndpointCreateRequest`
- **Retornos:** `WebhookEndpoint`, `*Response`, `error`

Create calls POST /api/v3.1/webhook_endpoints.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *WebhookEndpointsService) Get(ctx context.Context, nanoID string) (WebhookEndpoint, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`
- **Retornos:** `WebhookEndpoint`, `*Response`, `error`

Get calls GET /api/v3.1/webhook_endpoints/{nano_id}.

```go
func (s *WebhookEndpointsService) List(ctx context.Context, opts *WebhookEndpointListOptions) (WebhookEndpointListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *WebhookEndpointListOptions`
- **Retornos:** `WebhookEndpointListResponse`, `*Response`, `error`

List calls GET /api/v3.1/webhook_endpoints.

```go
func (s *WebhookEndpointsService) Rotate(ctx context.Context, nanoID string, in WebhookEndpointRotateRequest) (WebhookEndpoint, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `in WebhookEndpointRotateRequest`
- **Retornos:** `WebhookEndpoint`, `*Response`, `error`

Rotate calls POST /api/v3.1/webhook_endpoints/{nano_id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *WebhookEndpointsService) Update(ctx context.Context, nanoID string, in WebhookEndpointUpdateRequest) (WebhookEndpoint, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `nanoID string`, `in WebhookEndpointUpdateRequest`
- **Retornos:** `WebhookEndpoint`, `*Response`, `error`

Update calls PATCH /api/v3.1/webhook_endpoints/{nano_id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

#### `type WebhookEvent` (struct)

```go
type WebhookEvent struct {
	// ID is the unique event or message identifier.
	ID string `json:"id,omitzero"`
	// Type is the event type name (for example, "composio.trigger.message").
	Type string `json:"type,omitzero"`
	// Timestamp is the event creation timestamp, when included in the payload.
	Timestamp time.Time `json:"timestamp,omitzero"`
	// Data holds the raw JSON payload associated with the event.
	Data json.RawMessage `json:"data,omitzero"`
	// Extra preserves any additional top-level fields delivered by Composio.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookEvent represents a verified Composio webhook payload delivered using
the Standard Webhooks specification.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitzero"``: ID is the unique event or message identifier.
- `Type` (`string`) — tag ``json:"type,omitzero"``: Type is the event type name (for example, "composio.trigger.message").
- `Timestamp` (`time.Time`) — tag ``json:"timestamp,omitzero"``: Timestamp is the event creation timestamp, when included in the payload.
- `Data` (`json.RawMessage`) — tag ``json:"data,omitzero"``: Data holds the raw JSON payload associated with the event.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves any additional top-level fields delivered by Composio.

**Construtores:**

```go
func ParseWebhook(payload []byte, header http.Header, secret Secret, opts ...WebhookOption) (WebhookEvent, error)
```

- **Parâmetros:** `payload []byte`, `header http.Header`, `secret Secret`, `opts ...WebhookOption`
- **Retornos:** `WebhookEvent`, `error`

ParseWebhook verifies the Standard Webhooks signature using [VerifyWebhook]
and decodes payload into a [WebhookEvent]. If the JSON payload omits id,
WebhookEvent.ID is populated from the webhook-id header.

**Métodos:**

```go
func (e WebhookEvent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [WebhookEvent], merging preserved Extra fields.

```go
func (e *WebhookEvent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WebhookEvent], preserving unknown fields in Extra
and treating JSON null as a no-op.

#### `type WebhookEventTypesResponse` (struct)

```go
type WebhookEventTypesResponse struct {
	// Items: Items stores the "items" field value.
	Items []WebhookEventTypesResponseItemsItem `json:"items"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookEventTypesResponse holds structured response data returned by the Composio API (items).

**Campos:**

- `Items` (`[]WebhookEventTypesResponseItemsItem`) — tag ``json:"items"``: Items: Items stores the "items" field value.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookEventTypesResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes WebhookEventTypesResponse, merging preserved Extra fields.

```go
func (v *WebhookEventTypesResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes WebhookEventTypesResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type WebhookEventTypesResponseItemsItem` (struct)

```go
type WebhookEventTypesResponseItemsItem struct {
	// Description: Human-readable description of the event.
	Description string `json:"description"`
	// EventType: Event type identifier.
	EventType string `json:"event_type"`
	// SupportedVersions: Webhook versions that support this event.
	SupportedVersions []string `json:"supported_versions"`
}
```

WebhookEventTypesResponseItemsItem holds structured response data returned by the Composio API (description, event_type, supported_versions).

**Campos:**

- `Description` (`string`) — tag ``json:"description"``: Description: Human-readable description of the event.
- `EventType` (`string`) — tag ``json:"event_type"``: EventType: Event type identifier.
- `SupportedVersions` (`[]string`) — tag ``json:"supported_versions"``: SupportedVersions: Webhook versions that support this event.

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

#### `type WebhookRotateSecretResponse` (struct)

```go
type WebhookRotateSecretResponse struct {
	// ID: Subscription ID.
	ID string `json:"id"`
	// Secret: New signing secret.
	Secret Secret `json:"secret"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookRotateSecretResponse holds structured response data returned by the Composio API (id, secret).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID: Subscription ID.
- `Secret` (`Secret`) — tag ``json:"secret"``: Secret: New signing secret.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookRotateSecretResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes WebhookRotateSecretResponse, merging preserved Extra fields.

```go
func (v *WebhookRotateSecretResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes WebhookRotateSecretResponse, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type WebhookSubCreateRequest` (struct)

```go
type WebhookSubCreateRequest struct {
	// EnabledEvents: Array of event types to subscribe to.
	EnabledEvents []string `json:"enabled_events"`
	// Version: Webhook payload version.
	Version string `json:"version,omitzero"`
	// WebhookURL: HTTPS URL to receive webhook events.
	WebhookURL string `json:"webhook_url"`
}
```

WebhookSubCreateRequest carries JSON request parameters sent to the Composio API (enabled_events, version, webhook_url).

**Campos:**

- `EnabledEvents` (`[]string`) — tag ``json:"enabled_events"``: EnabledEvents: Array of event types to subscribe to.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Webhook payload version.
- `WebhookURL` (`string`) — tag ``json:"webhook_url"``: WebhookURL: HTTPS URL to receive webhook events.

**Métodos:**

```go
func (v WebhookSubCreateRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes WebhookSubCreateRequest ensuring required EnabledEvents
never serializes as JSON null without mutating the caller's value.

#### `type WebhookSubListOptions` (struct)

```go
type WebhookSubListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit float64
	// Cursor sets the "cursor" query parameter.
	Cursor string
}
```

WebhookSubListOptions holds URL query filters for [WebhookSubscriptionsService.List].

**Campos:**

- `Limit` (`float64`): Limit sets the "limit" query parameter.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.

#### `type WebhookSubUpdateRequest` (struct)

```go
type WebhookSubUpdateRequest struct {
	// EnabledEvents: Array of event types to subscribe to.
	EnabledEvents []string `json:"enabled_events"`
	// Version: Webhook payload version.
	Version string `json:"version,omitzero"`
	// WebhookURL: HTTPS URL to receive webhook events.
	WebhookURL string `json:"webhook_url"`
}
```

WebhookSubUpdateRequest carries JSON request parameters for [WebhookSubscriptionsService.Update].

**Campos:**

- `EnabledEvents` (`[]string`) — tag ``json:"enabled_events"``: EnabledEvents: Array of event types to subscribe to.
- `Version` (`string`) — tag ``json:"version,omitzero"``: Version: Webhook payload version.
- `WebhookURL` (`string`) — tag ``json:"webhook_url"``: WebhookURL: HTTPS URL to receive webhook events.

#### `type WebhookSubscription` (struct)

```go
type WebhookSubscription struct {
	// CreatedAt: ISO 8601 timestamp.
	CreatedAt string `json:"created_at"`
	// EnabledEvents: Subscribed event types.
	EnabledEvents []string `json:"enabled_events"`
	// ID: Unique subscription ID.
	ID string `json:"id"`
	// Secret: Signing secret for HMAC verification.
	Secret Secret `json:"secret"`
	// UpdatedAt: ISO 8601 timestamp.
	UpdatedAt string `json:"updated_at"`
	// Version: Webhook payload version.
	Version string `json:"version"`
	// WebhookURL: Webhook destination URL.
	WebhookURL string `json:"webhook_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}
```

WebhookSubscription holds structured response data returned by the Composio API (created_at, enabled_events, id, secret, and more).

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt: ISO 8601 timestamp.
- `EnabledEvents` (`[]string`) — tag ``json:"enabled_events"``: EnabledEvents: Subscribed event types.
- `ID` (`string`) — tag ``json:"id"``: ID: Unique subscription ID.
- `Secret` (`Secret`) — tag ``json:"secret"``: Secret: Signing secret for HMAC verification.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt: ISO 8601 timestamp.
- `Version` (`string`) — tag ``json:"version"``: Version: Webhook payload version.
- `WebhookURL` (`string`) — tag ``json:"webhook_url"``: WebhookURL: Webhook destination URL.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (v WebhookSubscription) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes WebhookSubscription, merging preserved Extra fields.

```go
func (v *WebhookSubscription) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes WebhookSubscription, preserving unknown fields in Extra and treating JSON null as a no-op.

#### `type WebhookSubscriptionsService` (struct)

```go
type WebhookSubscriptionsService struct {
	// client is the parent HTTP client.
	client *Client
}
```

WebhookSubscriptionsService exposes Composio Platform API v3.1 endpoints for WebhookSubscriptions.

**Métodos:**

```go
func (s *WebhookSubscriptionsService) All(ctx context.Context, opts *WebhookSubListOptions) iter.Seq2[WebhookSubscription, error]
```

- **Parâmetros:** `ctx context.Context`, `opts *WebhookSubListOptions`
- **Retornos:** `iter.Seq2[WebhookSubscription, error]`

All iterates over all items from [WebhookSubscriptionsService.List] across cursor pages.

```go
func (s *WebhookSubscriptionsService) Create(ctx context.Context, in WebhookSubCreateRequest) (WebhookSubscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in WebhookSubCreateRequest`
- **Retornos:** `WebhookSubscription`, `*Response`, `error`

Create calls POST /api/v3.1/webhook_subscriptions.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *WebhookSubscriptionsService) Delete(ctx context.Context, id string) (SuccessResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `SuccessResult`, `*Response`, `error`

Delete calls DELETE /api/v3.1/webhook_subscriptions/{id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *WebhookSubscriptionsService) EventTypes(ctx context.Context) (WebhookEventTypesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `WebhookEventTypesResponse`, `*Response`, `error`

EventTypes calls GET /api/v3.1/webhook_subscriptions/event_types.

```go
func (s *WebhookSubscriptionsService) Get(ctx context.Context, id string) (WebhookSubscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `WebhookSubscription`, `*Response`, `error`

Get calls GET /api/v3.1/webhook_subscriptions/{id}.

```go
func (s *WebhookSubscriptionsService) List(ctx context.Context, opts *WebhookSubListOptions) (Page[WebhookSubscription], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *WebhookSubListOptions`
- **Retornos:** `Page[WebhookSubscription]`, `*Response`, `error`

List calls GET /api/v3.1/webhook_subscriptions.

```go
func (s *WebhookSubscriptionsService) RotateSecret(ctx context.Context, id string) (WebhookRotateSecretResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `WebhookRotateSecretResponse`, `*Response`, `error`

RotateSecret calls POST /api/v3.1/webhook_subscriptions/{id}/rotate_secret.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

```go
func (s *WebhookSubscriptionsService) Update(ctx context.Context, id string, in WebhookSubUpdateRequest) (WebhookSubscription, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in WebhookSubUpdateRequest`
- **Retornos:** `WebhookSubscription`, `*Response`, `error`

Update calls PATCH /api/v3.1/webhook_subscriptions/{id}.

This operation mutates server state or executes external actions and is
never retried automatically. If it returns [ErrWriteResponseUnreadable],
verify the resulting state before retrying.

## Pacote `composiotest`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/composiotest"
```

Package composiotest provides an in-memory fake Composio API server and webhook
signing helpers for testing code that uses package [composio] without network
access.

Create a [Server] with [NewServer] inside a test; it is closed automatically
via [testing.TB.Cleanup]. Obtain a configured [*composio.Client] with
[Server.Client], inspect recorded HTTP calls with [Server.Requests], or
override individual routes with [Server.Handle].

### Funções

```go
func SignWebhook(msgID string, payload []byte, secret composio.Secret, ts time.Time) http.Header
```

- **Parâmetros:** `msgID string`, `payload []byte`, `secret composio.Secret`, `ts time.Time`
- **Retornos:** `http.Header`

SignWebhook computes Standard Webhooks headers (webhook-id,
webhook-timestamp, webhook-signature) for payload using msgID, secret, and
timestamp ts. If msgID is empty, "msg_test_1" is used. If ts is zero,
[time.Now] is used. When secret starts with "whsec_", its suffix is
base64-decoded as key material per Standard Webhooks.

```go
func WriteErrors(w http.ResponseWriter, status int, items ...composio.ErrorItem)
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `items ...composio.ErrorItem`

WriteErrors writes a JSON multi-error response with HTTP status and items
compatible with [*composio.APIError.Errors].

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
func WithAPIKey(key composio.Secret) Option
```

- **Parâmetros:** `key composio.Secret`
- **Retornos:** `Option`

WithAPIKey configures [Server] to require x-api-key on built-in API routes
and configures [Server.Client] with the same key.

```go
func WithOrgAPIKey(key composio.Secret) Option
```

- **Parâmetros:** `key composio.Secret`
- **Retornos:** `Option`

WithOrgAPIKey configures [Server] to require x-org-api-key on organization
routes and configures [Server.Client] with the same key.

```go
func WithRateLimit(limit, remaining int, reset time.Duration) Option
```

- **Parâmetros:** `limit int`, `remaining int`, `reset time.Duration`
- **Retornos:** `Option`

WithRateLimit configures [Server] to attach RateLimit-Limit,
RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.

```go
func WithUserAPIKey(key composio.Secret) Option
```

- **Parâmetros:** `key composio.Secret`
- **Retornos:** `Option`

WithUserAPIKey configures [Server] to require x-user-api-key on user routes
and configures [Server.Client] with the same key.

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
	// apiKey is the optional project API key required on built-in routes.
	apiKey composio.Secret
	// orgAPIKey is the optional organization API key.
	orgAPIKey composio.Secret
	// userAPIKey is the optional user API key.
	userAPIKey composio.Secret
	// rateLimit, when Present, is written as RateLimit-* headers on built-in responses.
	rateLimit composio.RateLimit
	// reqSeq generates unique X-Request-Id values for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, toolHandlers, requests, and uploadedBytes.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// toolHandlers maps tool slug to its simulated [ToolHandler].
	toolHandlers map[string]ToolHandler
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// uploadedBytes records bytes received at the built-in presigned upload route.
	uploadedBytes map[string][]byte
}
```

Server is an in-memory fake Composio Platform API v3.1 server backed by
[httptest.Server]. All methods are safe for concurrent use.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...Option) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...Option`
- **Retornos:** `*Server`

NewServer starts a local fake Composio API [Server] and registers
[Server.Close] with t.Cleanup.

**Métodos:**

```go
func (s *Server) Client(opts ...composio.Option) *composio.Client
```

- **Parâmetros:** `opts ...composio.Option`
- **Retornos:** `*composio.Client`

Client constructs a [*composio.Client] pointed at this [Server] with retries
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
Registered handlers take precedence over built-in fake API routes.

```go
func (s *Server) HandleFunc(pattern string, fn http.HandlerFunc)
```

- **Parâmetros:** `pattern string`, `fn http.HandlerFunc`

HandleFunc registers fn for pattern using [http.ServeMux] pattern syntax.

```go
func (s *Server) HandleTool(slug string, fn ToolHandler)
```

- **Parâmetros:** `slug string`, `fn ToolHandler`

HandleTool registers fn to handle POST /api/v3.1/tools/execute/{slug}.

```go
func (s *Server) PresignedURL(key string) string
```

- **Parâmetros:** `key string`
- **Retornos:** `string`

PresignedURL returns a synthetic presigned upload URL served by this [Server]
that rejects any request carrying Composio API key headers.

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

```go
func (s *Server) Uploaded(key string) ([]byte, bool)
```

- **Parâmetros:** `key string`
- **Retornos:** `[]byte`, `bool`

Uploaded returns the bytes uploaded to the presigned route for key.

#### `type ToolHandler` (named)

```go
type ToolHandler func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse
```

ToolHandler handles a simulated POST /api/v3.1/tools/execute/{tool_slug}
call on [Server].

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/examples/basic"
```

Command basic demonstrates connecting to the Composio Platform API v3.1
and executing a read-only tool call.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/examples/webhook"
```

Command webhook demonstrates receiving and verifying signed Composio webhook
events with bounded request bodies, header timeouts, and graceful shutdown.

